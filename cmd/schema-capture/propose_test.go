package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"oddparts.dev/go-unifi/internal/rebuild"
)

func mustGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := git(root, args...)
	require.NoError(t, err)
	return out
}

// captureClone is a clone of a repository whose main holds a capture of oldDigest.
func captureClone(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "test")
		t.Setenv("GIT_"+who+"_EMAIL", "test@example.invalid")
	}
	origin, clone := t.TempDir(), t.TempDir()
	mustGit(t, origin, "init", "-q", "--bare", "-b", "main")
	mustGit(t, clone, "clone", "-q", origin, ".")
	ignored, err := os.ReadFile("../../.gitignore")
	require.NoError(t, err)
	writeFile(t, clone, ".gitignore", string(ignored))
	writeCapture(t, clone, "11.0.0", oldDigest)
	mustGit(t, clone, "add", "-A")
	mustGit(t, clone, "commit", "-q", "-m", "one")
	mustGit(t, clone, "push", "-q", "origin", "HEAD:main")
	mustGit(t, clone, "fetch", "-q", "origin")
	return clone
}

var (
	oldDigest = "sha256:" + strings.Repeat("a", 64)
	newDigest = "sha256:" + strings.Repeat("b", 64)
)

func writeFile(t *testing.T, root, path, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(path))
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
}

func writeCapture(t *testing.T, root, version, digest string) {
	t.Helper()
	for path, content := range map[string]string{
		"schemas/VERSION": version + "\n", "schemas/ARTIFACT": "r.example/o/i@" + digest + "?platform=linux/amd64\n",
		"schemas/SOURCE": version, "schemas/capture.lock.json": "{}",
		"meta/meta.generated.go": "package meta", "unifi/a.generated.go": "package unifi",
	} {
		writeFile(t, root, path, content)
	}
	stamp(t, root)
}

// stamp records the generated files, as go generate does last.
func stamp(t *testing.T, root string) {
	t.Helper()
	generated, err := rebuild.OutputDigest(root)
	require.NoError(t, err)
	writeFile(t, root, "schemas/GENERATED_SHA256", generated+"\n")
}

// pullRequests answers status to every request and keeps what was sent.
func pullRequests(t *testing.T, root string, status int) (proposal, func() []map[string]string) {
	t.Helper()
	var (
		mu     sync.Mutex
		opened []map[string]string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sent map[string]string
		if r.Method != http.MethodPost || r.URL.Path != "/repos/o/r/pulls" || json.NewDecoder(r.Body).Decode(&sent) != nil {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		mu.Lock()
		opened = append(opened, sent)
		mu.Unlock()
		w.WriteHeader(status)
		io.WriteString(w, `{"message":"Validation Failed"}`) //nolint:errcheck
	}))
	t.Cleanup(server.Close)
	body := filepath.Join(t.TempDir(), "body.md")
	require.NoError(t, os.WriteFile(body, []byte("what changed"), 0o644))
	return proposal{Root: root, Base: "main", BodyPath: body, API: server.URL, Repository: "o/r", Token: "t"}, func() []map[string]string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(opened)
	}
}

func TestProposeOpensOneBranchPerRelease(t *testing.T) {
	root := captureClone(t)
	p, opened := pullRequests(t, root, http.StatusCreated)

	branch, err := propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)
	require.Empty(t, branch, "an unchanged tree is not a proposal")

	writeCapture(t, root, "12.0.1", newDigest)
	branch, err = propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)
	require.Equal(t, "schema-update-12.0.1-main", branch)
	require.Equal(t, []map[string]string{{
		"title": "Update to UniFi Network 12.0.1", "head": branch, "base": "main", "body": "what changed",
	}}, opened())
	require.Equal(t, "12.0.1", mustGit(t, root, "show", "origin/"+branch+":schemas/VERSION"))
}

func TestProposeRefusesChangesTheCaptureDidNotMake(t *testing.T) {
	for path, want := range map[string]string{
		"schemas/.env":                        "schemas/.env",
		"meta/status_string.go":               "meta/status_string.go",
		"unifi/testdata/example.generated.go": "unifi/testdata/example.generated.go",
		"unifi/x.generated.go":                "not as go generate left them",
	} {
		root := captureClone(t)
		p, opened := pullRequests(t, root, http.StatusCreated)
		writeCapture(t, root, "12.0.1", newDigest)
		writeFile(t, root, path, "TOKEN=synthetic\n")

		_, err := propose(t.Context(), http.DefaultClient, p)
		require.ErrorContains(t, err, want)
		require.NotContains(t, err.Error(), "schemas/VERSION")
		require.Empty(t, opened())
		require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
	}
}

// Generation removes a generated file it did not write, but not from the index.
func TestProposeRefusesStagedChanges(t *testing.T) {
	root := captureClone(t)
	p, opened := pullRequests(t, root, http.StatusCreated)
	writeFile(t, root, "unifi/local.generated.go", "private")
	mustGit(t, root, "add", "-A")
	require.NoError(t, os.Remove(filepath.Join(root, "unifi", "local.generated.go")))
	writeCapture(t, root, "12.0.1", newDigest)

	_, err := propose(t.Context(), http.DefaultClient, p)
	require.ErrorContains(t, err, "unifi/local.generated.go")
	require.Empty(t, opened())
	require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
}

func TestProposeRefusesACommitThatIsNotOnTheBase(t *testing.T) {
	root := captureClone(t)
	p, opened := pullRequests(t, root, http.StatusCreated)
	writeFile(t, root, "notes.txt", "private")
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "not pushed")
	writeCapture(t, root, "12.0.1", newDigest)

	_, err := propose(t.Context(), http.DefaultClient, p)
	require.ErrorContains(t, err, "capture on the branch as it is now")
	require.Empty(t, opened())
	require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
}

// Another process can stage a file after the look at the index.
func TestCommitCaptureTakesOnlyWhatChanged(t *testing.T) {
	for _, path := range []string{"notes.txt", "unifi/local.generated.go"} {
		root := captureClone(t)
		writeCapture(t, root, "12.0.1", newDigest)
		writeFile(t, root, path, "private")
		mustGit(t, root, "add", path)

		_, err := commitCapture(root, mustGit(t, root, "rev-parse", "HEAD"), []string{"schemas/VERSION"}, "-m", "x")
		require.ErrorContains(t, err, path)
	}
}

// A hook can change what is committed after the look at the tree.
func TestProposeChecksTheCommitBeforeThePush(t *testing.T) {
	for _, tc := range []struct{ hook, script, want string }{
		{"pre-commit", "echo private > unifi/local.generated.go && git add unifi/local.generated.go", "is not what was checked"},
		{"pre-commit", "echo private > notes.txt && git add notes.txt", "is not what was checked"},
		{"post-commit", "git -c core.hooksPath=/dev/null commit -q --allow-empty -m more", "is not directly on"},
	} {
		root := captureClone(t)
		p, opened := pullRequests(t, root, http.StatusCreated)
		writeCapture(t, root, "12.0.1", newDigest)
		file := filepath.Join(root, ".git", "hooks", tc.hook)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte("#!/bin/sh\n"+tc.script+"\n"), 0o755))

		_, err := propose(t.Context(), http.DefaultClient, p)
		require.ErrorContains(t, err, tc.want)
		require.Empty(t, opened())
		require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
	}
}

// Git ignores the extracted definitions, which are not redistributed.
func TestProposeCommitsEveryCaptureOutput(t *testing.T) {
	root := captureClone(t)
	p, _ := pullRequests(t, root, http.StatusCreated)
	writeCapture(t, root, "12.0.1", newDigest)
	outputs := []string{
		"integration/livetest/images.go", "meta/meta.generated.go", "schemas/ARTIFACT", "schemas/GENERATED_SHA256",
		"schemas/SOURCE", "schemas/VERSION", "schemas/behavior.json", "schemas/capture.lock.json",
		"unifi/devicestate_string.go", "unifi/settings/new.generated.go",
	}
	for _, path := range outputs {
		if path != "schemas/ARTIFACT" && path != "schemas/VERSION" {
			writeFile(t, root, path, "new")
		}
	}
	writeFile(t, root, "schemas/union/fields/New.json", "new")
	stamp(t, root)
	branch, err := propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)
	require.Equal(t, strings.Join(outputs, "\n"), mustGit(t, root, "diff", "--name-only", "origin/main", "origin/"+branch))
}

func TestProposeLeavesAnExistingBranchAlone(t *testing.T) {
	root := captureClone(t)
	p, opened := pullRequests(t, root, http.StatusCreated)
	writeCapture(t, root, "12.0.1", newDigest)
	branch, err := propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)

	// Somebody fixes something on the branch, then the release is rebuilt.
	mustGit(t, root, "commit", "-q", "--allow-empty", "-m", "a fix by hand")
	mustGit(t, root, "push", "-q", "origin", "HEAD:"+branch)
	fixed := mustGit(t, root, "rev-parse", "HEAD")
	mustGit(t, root, "checkout", "-q", "origin/main")
	writeCapture(t, root, "12.0.1", "sha256:"+strings.Repeat("c", 64))

	_, err = propose(t.Context(), http.DefaultClient, p)
	require.ErrorContains(t, err, branch+" already holds another capture")
	require.Contains(t, mustGit(t, root, "ls-remote", "origin", branch), fixed)
	require.Len(t, opened(), 1)
}

func TestProposeTakesItsBranchBackWithoutAPullRequest(t *testing.T) {
	root := captureClone(t)
	p, _ := pullRequests(t, root, http.StatusUnprocessableEntity)
	writeCapture(t, root, "12.0.1", newDigest)

	_, err := propose(t.Context(), http.DefaultClient, p)
	require.ErrorContains(t, err, "422")
	require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
}

func TestProposeKeepsABranchThatMayBeNeeded(t *testing.T) {
	const branch = "schema-update-12.0.1-main"
	for name, tc := range map[string]struct {
		status int    // the answer, or 0 to drop the connection
		body   string // what it says
		moved  bool   // somebody pushes to the branch before the answer
	}{
		"server error": {status: http.StatusBadGateway},
		"answer lost":  {},
		"already open on GitHub": {
			status: http.StatusUnprocessableEntity,
			body:   `{"message":"Validation Failed","errors":[{"message":"A pull request already exists for o:b."}]}`,
		},
		"already open on Forgejo":       {status: http.StatusConflict},
		"refused after a push":          {status: http.StatusUnprocessableEntity, moved: true},
		"unclear after somebody's push": {status: http.StatusBadGateway, moved: true},
	} {
		t.Run(name, func(t *testing.T) {
			root := captureClone(t)
			p, _ := pullRequests(t, root, http.StatusCreated)
			writeCapture(t, root, "12.0.1", newDigest)
			var (
				mu     sync.Mutex
				tip    string
				gitErr error
			)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				var err error
				if tc.moved {
					if _, err = git(root, "commit", "-q", "--allow-empty", "-m", "a fix by hand"); err == nil {
						_, err = git(root, "push", "-q", "origin", "HEAD:"+branch)
					}
				}
				var head string
				if err == nil {
					head, err = git(root, "rev-parse", "HEAD")
				}
				mu.Lock()
				tip, gitErr = head, err
				mu.Unlock()
				if tc.status == 0 {
					panic(http.ErrAbortHandler)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body) //nolint:errcheck
			}))
			t.Cleanup(server.Close)
			p.API = server.URL

			_, err := propose(t.Context(), http.DefaultClient, p)
			server.Close()
			mu.Lock()
			gotTip, gotErr := tip, gitErr
			mu.Unlock()
			require.NoError(t, gotErr)
			require.ErrorContains(t, err, branch+" stays")
			require.Contains(t, mustGit(t, root, "ls-remote", "origin", branch), gotTip)
		})
	}
}

// The branch can appear between the look for it and the push.
func TestProposeDoesNotPushOverABranchThatJustAppeared(t *testing.T) {
	root := captureClone(t)
	p, opened := pullRequests(t, root, http.StatusCreated)
	writeCapture(t, root, "12.0.1", newDigest)
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	require.NoError(t, os.MkdirAll(filepath.Dir(hook), 0o755))
	script := "#!/bin/sh\nexec git push -q origin origin/main:refs/heads/schema-update-12.0.1-main\n"
	require.NoError(t, os.WriteFile(hook, []byte(script), 0o755))

	_, err := propose(t.Context(), http.DefaultClient, p)
	require.ErrorContains(t, err, "git push")
	require.Empty(t, opened())
	require.Contains(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"), mustGit(t, root, "rev-parse", "origin/main"))
}

func TestHeldBy(t *testing.T) {
	root := captureClone(t)
	p, _ := pullRequests(t, root, http.StatusCreated)
	writeCapture(t, root, "12.0.1", newDigest)
	branch, err := propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)

	for digest, want := range map[string]string{
		oldDigest: "main", newDigest: branch, "sha256:" + strings.Repeat("c", 64): "",
	} {
		got, err := heldBy(root, digest)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}

// The measurement job's own push step, run against a branch that was deleted or
// moved while the job measured. Only a step that hands on a revision lets the
// next job start.
func TestMeasurementPushNeedsTheBranchItCheckedOut(t *testing.T) {
	raw, err := os.ReadFile("../../.forgejo/workflows/capture.yaml")
	require.NoError(t, err)
	_, step, found := strings.Cut(string(raw), "- name: Push the measurement\n")
	require.True(t, found)
	_, step, _ = strings.Cut(step, "        run: |\n")
	step, _, _ = strings.Cut(step, "\n\n")
	const branch = "schema-update-11.0.0"
	deleted, moved := []string{"push", "-q", "origin", ":" + branch}, []string{"push", "-q", "-f", "origin", "HEAD~:refs/heads/" + branch}
	for name, meanwhile := range map[string][]string{
		"unchanged": nil, "deleted": deleted, "moved": moved,
		"nothing new": nil, "nothing new, moved": moved,
	} {
		root := captureClone(t)
		require.NoError(t, os.WriteFile(filepath.Join(root, "schemas", "behavior.json"), []byte("{}"), 0o644))
		mustGit(t, root, "add", "-A")
		mustGit(t, root, "commit", "-q", "-m", "capture")
		mustGit(t, root, "push", "-q", "origin", "HEAD:refs/heads/"+branch)
		if !strings.HasPrefix(name, "nothing new") {
			require.NoError(t, os.WriteFile(filepath.Join(root, "schemas", "behavior.json"), []byte(`{"a":1}`), 0o644))
		}
		if meanwhile != nil {
			mustGit(t, root, meanwhile...)
		}
		before := mustGit(t, root, "ls-remote", "origin", branch)
		cmd := exec.Command("bash", "-c", step)
		cmd.Dir = root
		output := filepath.Join(t.TempDir(), "output")
		cmd.Env = append(os.Environ(), "BRANCH="+branch, "RUN=^TestX", "REVISION="+mustGit(t, root, "rev-parse", "HEAD"), "GITHUB_OUTPUT="+output)
		out, err := cmd.CombinedOutput()
		after := mustGit(t, root, "ls-remote", "origin", branch)
		if meanwhile == nil {
			require.NoError(t, err, string(out))
			require.Equal(t, name == "nothing new", before == after)
			handed, err := os.ReadFile(output)
			require.NoError(t, err)
			tip, _, _ := strings.Cut(after, "\t")
			require.Equal(t, "revision="+tip, strings.TrimSpace(string(handed)))
			continue
		}
		require.Error(t, err, name)
		require.Equal(t, before, after, name)
		require.NoFileExists(t, output)
	}
}

func TestMeasurementsBuildOnTheRevisionBefore(t *testing.T) {
	raw, err := os.ReadFile("../../.forgejo/workflows/capture.yaml")
	require.NoError(t, err)
	jobs := strings.Split(string(raw), "\n  measure-")
	require.Len(t, jobs, 5)
	require.Contains(t, jobs[1], "ref: ${{ env.REVISION }}")
	require.Contains(t, jobs[1], "REVISION: ${{ inputs.measure_only && github.sha || needs.capture.outputs.revision }}")
	for n, job := range jobs[2:] {
		before := fmt.Sprintf("needs.measure-%d.outputs.revision", n+1)
		require.Contains(t, job, "if: ${{ !cancelled() && "+before+" != '' }}")
		require.Contains(t, job, "REVISION: ${{ "+before+" }}")
	}
}
