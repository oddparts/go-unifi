package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"oddparts.dev/go-unifi/integration/livetest"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/capturelock"
)

// fakeRegistry serves one unifi-os-server release: its tag, the seeded tag
// when published, and the labels of its config.
func fakeRegistry(t *testing.T, seededPublished bool) (*http.Client, string) {
	t.Helper()
	serve := map[string]string{"/token": `{"token":"t"}`}
	publish(serve, "12.0.1-uos6.1.0", "6.1.0-2", "12.0.1-40000-1")
	if seededPublished {
		publish(serve, "12.0.1-uos6.1.0-seeded", "6.1.0-2", "12.0.1-40000-1")
	}
	return registryOf(t, serve)
}

// publish adds an image with a release's labels, under its tag and digest.
func publish(serve map[string]string, tag, uos, network string) (digest string) {
	config := fmt.Sprintf(`{"config":{"Labels":{"org.opencontainers.image.title":"unifi-os-server",`+
		`"org.opencontainers.image.version":%q,"org.unifi-containers.network-version":%q}},"tag":%q}`, uos, network, tag)
	manifest := fmt.Sprintf(`{"config":{"digest":%q,"size":%d},"layers":[]}`, sha256Digest([]byte(config)), len(config))
	digest = sha256Digest([]byte(manifest))
	serve["/v2/o/unifi-os-server/manifests/"+tag] = manifest
	serve["/v2/o/unifi-os-server/manifests/"+digest] = manifest
	serve["/v2/o/unifi-os-server/blobs/"+sha256Digest([]byte(config))] = config
	return digest
}

func registryOf(t *testing.T, serve map[string]string) (*http.Client, string) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := serve[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body) //nolint:errcheck
	}))
	t.Cleanup(server.Close)
	return server.Client(), strings.TrimPrefix(server.URL, "https://")
}

// scratchRepo is the three files -complete reads, at the release before the
// one the fake registry serves.
func scratchRepo(t *testing.T, registry string) string {
	t.Helper()
	root := t.TempDir()
	lock, err := os.ReadFile("../../schemas/capture.lock.json")
	require.NoError(t, err)
	for name, content := range map[string]string{
		"schemas/capture.lock.json": string(lock),
		"schemas/behavior.json":     `{"controller_version":"11.0.0"}`,
		"integration/x_test.go":     probeSource,
		seededImagePath:             `const uosSeededImage = "` + registry + `/o/unifi-os-server:11.0.0-uos6.0.0-seeded@sha256:00"`,
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
	return root
}

// probeSource has a recording probe in every part, and a test that records nothing.
const probeSource = `package x

func TestIntegrationA(t *testing.T)             { record(t) }
func TestIntegrationB(t *testing.T)             {}
func TestIntegrationG(t *testing.T)             { record(t) }
func TestIntegrationS(t *testing.T)             { record(t) }
func TestIntegrationApplicability(t *testing.T) { record(t) }
func TestIntegrationUnsetSemantics(t *testing.T) { record(t) }
func record(t *testing.T)                       { mergeBehaviorArtifact(t) }
`

const everyProbePassed = `--- PASS: TestIntegrationA (1.00s)
--- PASS: TestIntegrationB (0.00s)
--- PASS: TestIntegrationG (0.00s)
--- PASS: TestIntegrationS (0.00s)
--- PASS: TestIntegrationApplicability (0.00s)
--- PASS: TestIntegrationUnsetSemantics (0.00s)
`

// fakeRun stands in for the commands: the capture writes the new lock, and
// the recording run writes the measured version.
func fakeRun(t *testing.T, root string, ran *[]string, probes error) commandRunner {
	t.Helper()
	return fakeRunPrinting(t, root, ran, everyProbePassed, probes)
}

func fakeRunPrinting(t *testing.T, root string, ran *[]string, output string, probes error) commandRunner {
	t.Helper()
	return func(env []string, out io.Writer, argv ...string) error {
		line := strings.Join(argv, " ")
		*ran = append(*ran, line)
		switch {
		case strings.Contains(line, "./cmd/schema-capture"):
			path := filepath.Join(root, "schemas", "capture.lock.json")
			lock, err := capturelock.LoadFile(path)
			require.NoError(t, err)
			lock.Controller.NetworkVersion, lock.Controller.UOSVersion = "12.0.1", "6.1.0-2"
			lock.Controller.Build = "v12.0.1+atag-12.0.1-40000"
			lock.Source.SHA256 = strings.Repeat("1", 64)
			lock.Source.ContentStoreLocator = "sha256/" + lock.Source.SHA256
			require.NoError(t, capturelock.WriteFile(path, lock))
		case strings.Contains(line, "integration,probe"):
			require.Contains(t, env, "BEHAVIOR_WRITE=1")
			require.Contains(t, env, "UNIFI_TEST_HARNESS=uos-seeded")
			require.NoError(t, os.WriteFile(filepath.Join(root, "schemas", "behavior.json"),
				[]byte(`{"controller_version":"12.0.1"}`), 0o644))
			io.WriteString(out, output) //nolint:errcheck
			return probes
		}
		return nil
	}
}

func complete(t *testing.T, seededPublished bool, probes error) (root string, ran []string, body string, err error) {
	t.Helper()
	client, registry := fakeRegistry(t, seededPublished)
	root = scratchRepo(t, registry)
	bodyPath := filepath.Join(t.TempDir(), "body.md")
	err = completeCapture(context.Background(), client, completeConfig{
		Root: root, Image: registry + "/o/unifi-os-server:12.0.1-uos6.1.0", Platform: "linux/amd64",
		ContentStore: t.TempDir(), Measure: true, Run: "^TestIntegration", BodyPath: bodyPath,
	}, fakeRun(t, root, &ran, probes))
	raw, readErr := os.ReadFile(bodyPath)
	require.NoError(t, readErr)
	return root, ran, string(raw), err
}

func TestCompleteCaptureMakesTheWholeChange(t *testing.T) {
	root, ran, body, err := complete(t, true, nil)
	require.NoError(t, err)

	all := strings.Join(ran, "\n")
	require.Contains(t, ran[0], "-build v12.0.1+atag-12.0.1-40000 -network-version 12.0.1 -uos-version 6.1.0-2")
	require.Less(t, strings.Index(all, "go generate"), strings.Index(all, "integration,probe"))
	require.Less(t, strings.Index(all, "integration,probe"), strings.LastIndex(all, "go generate"),
		"the measured artifact is a generator input")

	_, boot, _ := strings.Cut(all, "-tags integration -timeout ")
	boot, _, _ = strings.Cut(boot, " ")
	timeout, err := time.ParseDuration(boot)
	require.NoError(t, err)
	require.Greater(t, timeout, livetest.UOSBoot+10*time.Minute, "the boot test's own limit has to come first")

	images, err := os.ReadFile(filepath.Join(root, seededImagePath))
	require.NoError(t, err)
	seeded := publish(map[string]string{}, "12.0.1-uos6.1.0-seeded", "6.1.0-2", "12.0.1-40000-1")
	require.Contains(t, string(images), "/o/unifi-os-server:12.0.1-uos6.1.0-seeded@"+seeded)
	require.Contains(t, body, "was re-measured")
	require.Empty(t, unmeasured(t, root))
}

func TestCompleteCaptureWithNoSeededImageSaysSo(t *testing.T) {
	_, ran, body, err := complete(t, false, nil)
	require.ErrorContains(t, err, "no seeded image to measure")
	require.NotContains(t, strings.Join(ran, "\n"), "go test")
	require.Contains(t, strings.Join(ran, "\n"), "go generate")
	require.Contains(t, body, "not fully re-measured")
}

func TestCompleteCaptureKeepsAPartialMeasurement(t *testing.T) {
	root, ran, body, err := complete(t, true, context.DeadlineExceeded)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, "go run ./cmd/apidiff -markdown", ran[len(ran)-1])
	require.Equal(t, "go generate ./...", ran[len(ran)-2])
	require.Contains(t, body, "only partly re-measured")
	require.Equal(t, behavior.RecordingRuns, unmeasured(t, root))
}

// A seeded tag names neither the application build nor the image revision.
func TestRepinSeededWantsTheCapturedBuild(t *testing.T) {
	const tag = "12.0.1-uos6.1.0-seeded"
	lock := capturelock.Lock{Controller: capturelock.Controller{
		NetworkVersion: "12.0.1", UOSVersion: "6.1.0-2", Build: "v12.0.1+atag-12.0.1-40000",
	}}
	for name, tc := range map[string]struct {
		pinned, published [2]string // UniFi OS version, Network version
		want              string    // the pin that stays, or the error
	}{
		"the same build":    {[2]string{"6.1.0-2", "12.0.1-40000-1"}, [2]string{"6.1.0-3", "12.0.1-40000-1"}, "pinned"},
		"rebuilt since":     {[2]string{"6.1.0-1", "12.0.1-39000-1"}, [2]string{"6.1.0-2", "12.0.1-40000-1"}, "published"},
		"old application":   {[2]string{"6.1.0-2", "12.0.1-39000-1"}, [2]string{"6.1.0-2", "12.0.1-39000-1"}, "12.0.1-39000"},
		"another packaging": {[2]string{"6.1.0-1", "12.0.1-40000-1"}, [2]string{"6.1.0-1", "12.0.1-40000-1"}, "6.1.0-1"},
	} {
		serve := map[string]string{"/token": `{"token":"t"}`}
		pinned := publish(serve, tag, tc.pinned[0], tc.pinned[1])
		published := publish(serve, tag, tc.published[0], tc.published[1])
		client, registry := registryOf(t, serve)
		root := scratchRepo(t, registry)
		before := `const uosSeededImage = "` + registry + "/o/unifi-os-server:" + tag + "@" + pinned + `"`
		require.NoError(t, os.WriteFile(filepath.Join(root, seededImagePath), []byte(before), 0o644))

		got, err := repinSeeded(t.Context(), client, root, "linux/amd64", lock)
		switch tc.want {
		case "pinned":
			require.NoError(t, err, name)
			require.Contains(t, got, pinned, name)
		case "published":
			require.NoError(t, err, name)
			require.Contains(t, got, published, name)
		default:
			require.ErrorContains(t, err, tc.want, name)
			after, readErr := os.ReadFile(filepath.Join(root, seededImagePath))
			require.NoError(t, readErr)
			require.Equal(t, before, string(after), name)
		}
	}
}

func unmeasured(t *testing.T, root string) []string {
	t.Helper()
	lock, err := capturelock.LoadFile(filepath.Join(root, "schemas", "capture.lock.json"))
	require.NoError(t, err)
	runs, err := behavior.Unmeasured(root, lock.MeasuredAs())
	require.NoError(t, err)
	return runs
}

func TestEachPassingPartIsMeasured(t *testing.T) {
	client, registry := fakeRegistry(t, true)
	root := scratchRepo(t, registry)
	var ran []string
	part := func(image, run, skip string, probes error) error {
		return completeCapture(t.Context(), client, completeConfig{
			Root: root, Image: image, Platform: "linux/amd64", ContentStore: t.TempDir(),
			Measure: image == "", Run: run, Skip: skip,
		}, fakeRun(t, root, &ran, probes))
	}
	require.NoError(t, part(registry+"/o/unifi-os-server:12.0.1-uos6.1.0", "", "", nil))

	left := func() []string { return unmeasured(t, root) }
	require.Equal(t, behavior.RecordingRuns, left(), "a new artifact is measured from the start")
	const applicability = "^TestIntegrationApplicability"
	require.NoError(t, part("", "^TestIntegration[A-F]", applicability, nil))
	require.Error(t, part("", applicability, "", context.DeadlineExceeded))
	require.Equal(t, behavior.RecordingRuns[1:], left(), "a part that failed is still to be measured")
	require.NoError(t, part("", "^TestIntegrationUnsetSemantics$", "", nil))
	require.Equal(t, behavior.RecordingRuns[1:], left(), "one test is not a part")
	for _, run := range []string{"^TestIntegration[G-R]", "^TestIntegration[S-Z]"} {
		require.NoError(t, part("", run, applicability, nil))
	}
	require.NoError(t, part("", applicability, "", nil))
	require.Empty(t, left())

	require.Error(t, part("", "^TestIntegration[A-F]", applicability, context.DeadlineExceeded))
	require.Equal(t, behavior.RecordingRuns[:1], left(), "a repeat that broke off left some new facts and some old")
	require.NoError(t, part("", "^TestIntegration[A-F]", applicability, nil))
	require.Error(t, part("", "^TestIntegrationUnsetSemantics$", "", context.DeadlineExceeded))
	require.Equal(t, behavior.RecordingRuns, left(), "one test may write facts of any part")
}

func TestAPartNeedsItsRecordingProbes(t *testing.T) {
	const ordinary = "--- PASS: TestIntegrationB (0.00s)\n"
	for name, tc := range map[string]struct {
		output  string
		counted bool
	}{
		"probe skipped":             {ordinary + "--- SKIP: TestIntegrationA (0.00s)\n", false},
		"probe not run":             {ordinary, false},
		"part of the probe skipped": {"--- PASS: TestIntegrationA (0.00s)\n    --- SKIP: TestIntegrationA/device (0.00s)\n", false},
		"skip recorded":             {ordinary + "--- SKIP: TestIntegrationA (0.00s)\n    x_test.go:1: " + behavior.RecordedMarker + "TestIntegrationA\n", true},
		"every probe passed":        {ordinary + "--- PASS: TestIntegrationA (0.00s)\n", true},
	} {
		client, registry := fakeRegistry(t, true)
		root := scratchRepo(t, registry)
		var ran []string
		capture := completeConfig{Root: root, Image: registry + "/o/unifi-os-server:12.0.1-uos6.1.0", Platform: "linux/amd64", ContentStore: t.TempDir()}
		require.NoError(t, completeCapture(t.Context(), client, capture, fakeRun(t, root, &ran, nil)))
		capture.Image, capture.Measure, capture.Run, capture.Skip = "", true, "^TestIntegration[A-F]", "^TestIntegrationApplicability"
		err := completeCapture(t.Context(), client, capture, fakeRunPrinting(t, root, &ran, tc.output, nil))
		if tc.counted {
			require.NoError(t, err, name)
			require.Equal(t, behavior.RecordingRuns[1:], unmeasured(t, root), name)
			continue
		}
		require.ErrorContains(t, err, "TestIntegrationA", name)
		require.Equal(t, behavior.RecordingRuns, unmeasured(t, root), name)
	}
}

// Every part of the real suite has recording probes, found through the helpers
// they call.
func TestRecordingProbesOfTheSuite(t *testing.T) {
	seen := map[string]int{}
	for _, part := range behavior.RecordingRuns {
		run, skip, _ := strings.Cut(strings.TrimPrefix(part, "-run "), " -skip")
		probes, err := recordingProbes("../..", run, strings.TrimSpace(skip))
		require.NoError(t, err)
		require.NotEmpty(t, probes, part)
		for _, probe := range probes {
			seen[probe]++
			require.Equal(t, 1, seen[probe], "%s is in two parts", probe)
		}
	}
	for _, probe := range []string{"TestIntegrationDevicePortOverridePreference", "TestIntegrationAccountWriteContract", "TestIntegrationUnsetSemantics"} {
		require.Contains(t, seen, probe)
	}
	require.NotContains(t, seen, "TestIntegrationDeviceActions")
}

func TestRecordingRunsMatchTheWorkflow(t *testing.T) {
	raw, err := os.ReadFile("../../.forgejo/workflows/capture.yaml")
	require.NoError(t, err)
	var runs []string
	for _, m := range regexp.MustCompile(`unifi_run: (.*)\n +unifi_skip: (.*)\n`).FindAllStringSubmatch(string(raw), -1) {
		runs = append(runs, behavior.RecordingRun(m[1], strings.Trim(m[2], "'")))
	}
	require.Equal(t, behavior.RecordingRuns, runs)
}
