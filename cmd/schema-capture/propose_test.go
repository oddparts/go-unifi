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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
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

func writeCapture(t *testing.T, root, version, digest string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "schemas"), 0o755))
	for name, content := range map[string]string{
		"VERSION": version + "\n", "ARTIFACT": "r.example/o/i@" + digest + "?platform=linux/amd64\n",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(root, "schemas", name), []byte(content), 0o644))
	}
}

// pullRequests answers status to every request and keeps what was sent.
func pullRequests(t *testing.T, root string, status int) (proposal, *[]map[string]string) {
	t.Helper()
	var opened []map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sent map[string]string
		if r.Method != http.MethodPost || r.URL.Path != "/repos/o/r/pulls" || json.NewDecoder(r.Body).Decode(&sent) != nil {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		opened = append(opened, sent)
		w.WriteHeader(status)
		io.WriteString(w, `{"message":"Validation Failed"}`) //nolint:errcheck
	}))
	t.Cleanup(server.Close)
	body := filepath.Join(t.TempDir(), "body.md")
	require.NoError(t, os.WriteFile(body, []byte("what changed"), 0o644))
	return proposal{Root: root, Base: "main", BodyPath: body, API: server.URL, Repository: "o/r", Token: "t"}, &opened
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
	}}, *opened)
	require.Equal(t, "12.0.1", mustGit(t, root, "show", "origin/"+branch+":schemas/VERSION"))
}

func TestProposeRefusesChangesTheCaptureDidNotMake(t *testing.T) {
	for _, staged := range []bool{false, true} {
		root := captureClone(t)
		p, opened := pullRequests(t, root, http.StatusCreated)
		writeCapture(t, root, "12.0.1", newDigest)
		require.NoError(t, os.WriteFile(filepath.Join(root, "schemas", ".env"), []byte("TOKEN=synthetic\n"), 0o600))
		if staged {
			mustGit(t, root, "add", "-A")
		}

		_, err := propose(t.Context(), http.DefaultClient, p)
		require.ErrorContains(t, err, "schemas/.env")
		require.NotContains(t, err.Error(), "schemas/VERSION")
		require.Empty(t, *opened)
		require.Empty(t, mustGit(t, root, "ls-remote", "origin", "schema-update-*"))
	}
}

func TestProposeCommitsEveryCaptureOutput(t *testing.T) {
	root := captureClone(t)
	p, _ := pullRequests(t, root, http.StatusCreated)
	writeCapture(t, root, "12.0.1", newDigest)
	outputs := []string{
		"integration/livetest/images.go", "meta/meta.generated.go", "schemas/union/fields/New.json",
		"unifi/devicestate_string.go", "unifi/settings/new.generated.go",
	}
	for _, path := range outputs {
		file := filepath.Join(root, filepath.FromSlash(path))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte("new"), 0o644))
	}
	branch, err := propose(t.Context(), http.DefaultClient, p)
	require.NoError(t, err)
	require.Equal(t, strings.Join(append(outputs[:2:2], "schemas/ARTIFACT", "schemas/VERSION", outputs[2], outputs[3], outputs[4]), "\n"),
		mustGit(t, root, "diff", "--name-only", "origin/main", "origin/"+branch))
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
	require.Len(t, *opened, 1)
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
			tip := ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.moved {
					mustGit(t, root, "commit", "-q", "--allow-empty", "-m", "a fix by hand")
					mustGit(t, root, "push", "-q", "origin", "HEAD:"+branch)
				}
				tip = mustGit(t, root, "rev-parse", "HEAD")
				if tc.status == 0 {
					panic(http.ErrAbortHandler)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body) //nolint:errcheck
			}))
			t.Cleanup(server.Close)
			p.API = server.URL

			_, err := propose(t.Context(), http.DefaultClient, p)
			require.ErrorContains(t, err, branch+" stays")
			require.Contains(t, mustGit(t, root, "ls-remote", "origin", branch), tip)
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
	require.Empty(t, *opened)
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
	raw, err := os.ReadFile("../../.github/workflows/capture.yaml")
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
	raw, err := os.ReadFile("../../.github/workflows/capture.yaml")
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
