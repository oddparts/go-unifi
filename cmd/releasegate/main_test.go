package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The fixtures are the forge's own answers for one commit, cut down to the
// fields the gate reads: its required checks passed, its live runs failed.
const recorded = "af0b81495993610d810277e48fb024a4e521759c"

func fixtures(t *testing.T) ([]status, []actionRun) {
	t.Helper()
	var statuses []status
	var runs struct {
		Runs []actionRun `json:"workflow_runs"`
	}
	for file, into := range map[string]any{"testdata/statuses.json": &statuses, "testdata/runs.json": &runs} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, into); err != nil {
			t.Fatal(err)
		}
	}
	return statuses, runs.Runs
}

// forge serves one page of each, then empty pages.
func forge(t *testing.T, statuses []status, runs []actionRun) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, a := statuses, runs
		if r.URL.Query().Get("page") != "1" {
			s, a = []status{}, nil
		}
		var body any = s
		if strings.HasSuffix(r.URL.Path, "/actions/runs") {
			body = map[string]any{"workflow_runs": a}
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	t.Setenv("GITHUB_API_URL", server.URL)
	t.Setenv("GITHUB_REPOSITORY", "owner/repo")
}

func liveRun(id int64, state, sha, payload string) actionRun {
	return actionRun{ID: id, TriggerEvent: "workflow_dispatch", Status: state, CommitSHA: sha, EventPayload: payload}
}

func TestMissingChecks(t *testing.T) {
	statuses, runs := fixtures(t)
	full := `{"inputs":{"record":"false","run":"TestIntegration"}}`
	red := "full run of " + liveWorkflow + ": failure"
	later := func(context, state string) []status {
		return append(slices.Clone(statuses), status{ID: 1 << 40, Context: context, Status: state})
	}
	withRun := func(r actionRun) []actionRun { return append(slices.Clone(runs), r) }

	for _, tc := range []struct {
		name     string
		statuses []status
		runs     []actionRun
		want     []string
	}{
		{"failed live suite", statuses, runs, []string{red}},
		{"newer full run passed", statuses, withRun(liveRun(1<<40, "success", recorded, full)), nil},
		{"narrowed run is no evidence", statuses, withRun(liveRun(1<<40, "success", recorded,
			`{"inputs":{"record":"false","run":"TestIntegrationDNS"}}`)), []string{red}},
		{"record run is no evidence", statuses, withRun(liveRun(1<<40, "success", recorded,
			`{"inputs":{"record":"true","run":"TestIntegration"}}`)), []string{red}},
		{"another commit's run", statuses, withRun(liveRun(1<<40, "success", strings.Repeat("0", 40), full)), []string{red}},
		{"newer run still going", statuses, []actionRun{
			liveRun(1, "success", recorded, full), liveRun(2, "running", recorded, full),
		}, []string{"full run of " + liveWorkflow + ": running"}},
		{"nothing at all", []status{}, nil, append(suffixed(requiredChecks, ": none"), "full run of "+liveWorkflow+": none")},
		{
			"newest status wins", later("CI/CD Checks / Test (push)", "skipped"),
			withRun(liveRun(1<<40, "success", recorded, full)),
			[]string{"CI/CD Checks / Test: skipped"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forge(t, tc.statuses, tc.runs)
			got, err := missingChecks(recorded)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("missing %q, want %q", got, tc.want)
			}
		})
	}
}

func suffixed(names []string, suffix string) (out []string) {
	for _, n := range names {
		out = append(out, n+suffix)
	}
	return out
}

func mustGit(t *testing.T, args ...string) string {
	t.Helper()
	out, err := git(args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// repository leaves the test in a clone whose main has one pushed commit.
func repository(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "test")
		t.Setenv("GIT_"+who+"_EMAIL", "test@example.invalid")
	}
	origin, clone := t.TempDir(), t.TempDir()
	mustGit(t, "init", "-q", "--bare", "-b", "main", origin)
	mustGit(t, "clone", "-q", origin, clone)
	t.Chdir(clone)
	return commitGate(t, "one")
}

// commitGate pushes a commit to main that has text for each of gateFiles.
func commitGate(t *testing.T, text string) string {
	t.Helper()
	for _, file := range gateFiles {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, "add", "-A")
	mustGit(t, "commit", "-q", "-m", text)
	mustGit(t, "push", "-q", "origin", "HEAD:main")
	return mustGit(t, "rev-parse", "HEAD")
}

func TestCutRefusesACommitWithAnOlderGate(t *testing.T) {
	statuses, _ := fixtures(t)
	old := repository(t)
	current := commitGate(t, "two")
	forge(t, statuses, []actionRun{liveRun(1, "success", old, `{}`)})
	if err := cut("v1.2.3", old); err == nil || !strings.Contains(err.Error(), "older gate") {
		t.Errorf("a commit with an older gate: %v", err)
	}
	forge(t, statuses, []actionRun{liveRun(1, "success", current, `{}`)})
	if err := cut("v1.2.3", current); err != nil {
		t.Error(err)
	}
}

func TestCut(t *testing.T) {
	statuses, _ := fixtures(t)
	sha := repository(t)
	for i := range statuses {
		statuses[i].Context = strings.ReplaceAll(statuses[i].Context, "(push)", "(pull_request)")
	}

	forge(t, statuses, nil)
	if err := cut("v1.2.3", sha); err == nil || !strings.Contains(err.Error(), liveWorkflow) {
		t.Fatalf("cut without a live run: %v", err)
	}
	if err := run([]string{"check", sha}); err == nil || !strings.Contains(err.Error(), liveWorkflow) {
		t.Fatalf("check without a live run: %v", err)
	}
	if tags := mustGit(t, "ls-remote", "--tags", "origin"); tags != "" {
		t.Fatalf("a refused cut pushed %s", tags)
	}

	forge(t, statuses, []actionRun{liveRun(1, "success", sha, `{}`)})
	if err := run([]string{"check", sha}); err != nil {
		t.Fatal(err)
	}
	if tags := mustGit(t, "ls-remote", "--tags", "origin"); tags != "" {
		t.Fatalf("check pushed %s", tags)
	}
	for _, bad := range [][2]string{{"1.2.3", sha}, {"v1.2.3", sha[:12]}} {
		if err := cut(bad[0], bad[1]); err == nil {
			t.Errorf("cut %v passed", bad)
		}
	}
	if err := cut("v1.2.3", sha); err != nil {
		t.Fatal(err)
	}
	if tags := mustGit(t, "ls-remote", "--tags", "origin"); !strings.Contains(tags, "refs/tags/v1.2.3") {
		t.Fatalf("tag not pushed: %q", tags)
	}
	checks(t, sha, checkRun{1, "push", "completed", "success"})
	if err := verify("v1.2.3"); err != nil {
		t.Fatal(err)
	}
}

type checkRun struct {
	ID         int64  `json:"id"`
	Event      string `json:"event"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// checks answers for the CI runs of sha: all of them but the last, then all.
func checks(t *testing.T, sha string, runs ...checkRun) {
	t.Helper()
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/actions/workflows/ci.yaml/runs" || r.URL.Query().Get("head_sha") != sha {
			http.NotFound(w, r)
			return
		}
		answer := runs
		if asked++; asked == 1 && len(runs) > 1 {
			answer = runs[:len(runs)-1]
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"workflow_runs": answer})
	}))
	t.Cleanup(server.Close)
	t.Setenv("GITHUB_API_URL", server.URL)
	t.Setenv("GITHUB_REPOSITORY", "owner/repo")
}

func TestVerifyAsksForTheChecks(t *testing.T) {
	sha := repository(t)
	mustGit(t, "tag", "-a", "v1.0.0", "-m", "Checked-commit: "+sha)
	mustGit(t, "push", "-q", "origin", "--tags")
	wait, poll := checksWait, checksPoll
	t.Cleanup(func() { checksWait, checksPoll = wait, poll })
	checksWait, checksPoll = 50*time.Millisecond, time.Millisecond

	for name, tc := range map[string]struct {
		runs []checkRun
		want string
	}{
		"nothing ran":           {nil, "(none)"},
		"failed":                {[]checkRun{{1, "push", "completed", "failure"}}, "(failure)"},
		"only a pull request's": {[]checkRun{{1, "pull_request", "completed", "success"}}, "(none)"},
		"passed":                {[]checkRun{{1, "push", "completed", "success"}}, ""},
		"never ends":            {[]checkRun{{1, "push", "in_progress", ""}}, "(in_progress)"},
		"ends while waiting":    {[]checkRun{{1, "push", "in_progress", ""}, {2, "push", "completed", "success"}}, ""},
		"newest failed": {[]checkRun{
			{2, "workflow_dispatch", "completed", "failure"}, {1, "push", "completed", "success"}, {0, "push", "completed", "success"},
		}, "(failure)"},
	} {
		checks(t, sha, tc.runs...)
		err := verify("v1.0.0")
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}

func TestVerifyRefuses(t *testing.T) {
	sha := repository(t)
	checked := "Checked-commit: " + sha
	mustGit(t, "tag", "v1.0.0")
	mustGit(t, "tag", "-a", "v1.0.1", "-m", "by hand")
	mustGit(t, "tag", "-a", "v1.0.2", "-m", "Checked-commit: "+strings.Repeat("0", 40))
	mustGit(t, "tag", "-a", "v1.0.3", "-m", checked)
	mustGit(t, "update-ref", "refs/tags/v2.0.0", "refs/tags/v1.0.3")
	mustGit(t, "checkout", "-q", "-b", "side")
	mustGit(t, "commit", "-q", "--allow-empty", "-m", "off main")
	mustGit(t, "tag", "-a", "v1.0.4", "-m", "Checked-commit: "+mustGit(t, "rev-parse", "HEAD"))
	mustGit(t, "push", "-q", "origin", "--tags")

	for tag, want := range map[string]string{
		"v1.0.0": "not an annotated tag",
		"v1.0.1": "no Checked-commit line",
		"v1.0.2": "but says Checked-commit",
		"v2.0.0": "made for another name",
		"v1.0.3": "checked out",
		"v1.0.4": "not on main",
	} {
		if err := verify(tag); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("verify %s: %v, want %q", tag, err, want)
		}
	}
}
