package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/capturelock"
)

// seededImagePath holds the digest-pinned image of the captured release that
// the live tests boot.
const seededImagePath = "integration/livetest/images.go"

var seededImageRe = regexp.MustCompile(`(uosSeededImage = ")([^"]+)(")`)

// completeConfig is what -complete takes. Without Image it only measures the
// release the lock already names.
type completeConfig struct {
	Root, Image, Platform, ContentStore string
	Measure                             bool
	Run, Skip, BodyPath                 string
	Timeout                             time.Duration
}

// commandRunner runs one command in the repository, env added to this
// process's, writing its output to out.
type commandRunner func(env []string, out io.Writer, argv ...string) error

// seededTag names the image of a release that runs with an owner seeded.
func seededTag(networkVersion, uosVersion string) string {
	base, _, _ := strings.Cut(uosVersion, "-")
	return networkVersion + "-uos" + base + "-seeded"
}

// resolveTimeout bounds asking the registry for a digest, two small requests.
const resolveTimeout = time.Minute

// pinImage turns name[:tag][@digest] into name@digest.
func pinImage(ctx context.Context, client *http.Client, image string) (imageRef, error) {
	name, digest, pinned := strings.Cut(image, "@")
	tag := ""
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		name, tag = name[:i], name[i+1:]
	}
	if pinned {
		return parseImageRef(name + "@" + digest)
	}
	registry, repository, ok := strings.Cut(name, "/")
	if !ok || tag == "" {
		return imageRef{}, fmt.Errorf("image %q must be registry/repository with a tag or a digest", image)
	}
	ctx, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()
	r := &registryClient{http: client, ref: imageRef{registry: registry, repository: repository}}
	if err := r.authenticate(ctx); err != nil {
		return imageRef{}, err
	}
	digest, err := r.resolve(ctx, tag)
	if err != nil {
		return imageRef{}, err
	}
	return parseImageRef(name + "@" + digest)
}

// maxImageConfig bounds what imageLabels reads into memory.
const maxImageConfig = 4 << 20

func imageLabels(ctx context.Context, client *http.Client, ref imageRef, platform string) (map[string]string, error) {
	r := &registryClient{http: client, ref: ref}
	if err := r.authenticate(ctx); err != nil {
		return nil, err
	}
	manifest, _, err := r.platformManifest(ctx, ref.digest, platform)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "go-unifi-image-config-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if manifest.Config.Size > maxImageConfig {
		return nil, fmt.Errorf("image config %s is %d bytes, over the %d a config may have",
			manifest.Config.Digest, manifest.Config.Size, maxImageConfig)
	}
	file, err := r.blob(ctx, manifest.Config, dir)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var config struct {
		Config struct {
			Labels map[string]string `json:"Labels"`
		} `json:"config"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, fmt.Errorf("decode image config: %w", err)
	}
	return config.Config.Labels, nil
}

// carriesCaptured fails unless the image holds the very build that was captured.
func carriesCaptured(ctx context.Context, client *http.Client, ref imageRef, platform string, lock capturelock.Lock) error {
	labels, err := imageLabels(ctx, client, ref, platform)
	if err != nil {
		return err
	}
	if err := lock.CarriedBy(labels); err != nil {
		return fmt.Errorf("%s: %w", ref.digest, err)
	}
	return nil
}

// repinSeeded points the live tests at the captured build's seeded image,
// leaving a pin that already carries it alone.
func repinSeeded(ctx context.Context, client *http.Client, root, platform string, lock capturelock.Lock) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(seededImagePath))
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	match := seededImageRe.FindSubmatch(src)
	if match == nil {
		return "", fmt.Errorf("%s declares no uosSeededImage", seededImagePath)
	}
	current := string(match[2])
	name, _, _ := strings.Cut(current, "@")
	repository := name[:strings.LastIndex(name, ":")]
	want := repository + ":" + seededTag(lock.Controller.NetworkVersion, lock.Controller.UOSVersion)
	if name == want {
		ref, err := pinImage(ctx, client, current)
		if err == nil && carriesCaptured(ctx, client, ref, platform, lock) == nil {
			return current, nil
		}
	}
	ref, err := pinImage(ctx, client, want)
	if err == nil {
		err = carriesCaptured(ctx, client, ref, platform, lock)
	}
	if err != nil {
		return "", fmt.Errorf("no seeded image to measure, %s: %w", want, err)
	}
	pinned := want + "@" + ref.digest
	src = seededImageRe.ReplaceAll(src, []byte("${1}"+pinned+"${3}"))
	return pinned, os.WriteFile(path, src, 0o644)
}

// wholeSuite is the -run pattern that leaves nothing unmeasured.
const wholeSuite = "^TestIntegration"

// startRun takes off the measured list what a recording run may change: its own
// part, or any for a run that is not one. It returns what to list if it passes.
func startRun(root, artifact, run, skip string) ([]string, error) {
	done, err := behavior.Measured(root, artifact)
	if err != nil {
		return nil, err
	}
	part := behavior.RecordingRun(run, skip)
	isPart := func(r string) bool { return r == part }
	left := slices.DeleteFunc(slices.Clone(done), isPart)
	if !slices.ContainsFunc(behavior.RecordingRuns, isPart) {
		left = nil
	}
	if part == behavior.RecordingRun(wholeSuite, "") {
		done = behavior.RecordingRuns
	}
	return append(done, part), behavior.WriteMeasured(root, artifact, left)
}

// measure boots the captured release and runs the tests in record mode, which
// writes what they see into schemas/behavior.json.
func measure(config completeConfig, lock capturelock.Lock, run commandRunner) error {
	env := []string{
		"UNIFI_TEST_HARNESS=uos-seeded", "UNIFI_TEST_REQUIRE=1",
		"UNIFI_UOS_SEEDED_IMAGE=", "UNIFI_TEST_SHARED_CONTROLLER=",
	}
	// The boot test waits this budget and ten minutes; the rest is for cleanup.
	bootTimeout := livetest.UOSBoot + 20*time.Minute
	if err := run(env, os.Stdout, "go", "test", "-count=1", "-tags", "integration", "-timeout", bootTimeout.String(), "-v",
		"./integration/livetest/", "-run", "^TestIntegrationControllerBoots$"); err != nil {
		return fmt.Errorf("the seeded image does not boot the captured release: %w", err)
	}
	args := []string{
		"go", "test", "-count=1", "-tags", "integration,probe", "-timeout", config.Timeout.String(), "-v",
		"./integration/", "-run", config.Run,
	}
	if config.Skip != "" {
		args = append(args, "-skip", config.Skip)
	}
	measured, err := startRun(config.Root, lock.MeasuredAs(), config.Run, config.Skip)
	if err != nil {
		return err
	}
	probes, err := recordingProbes(config.Root, config.Run, config.Skip)
	if err != nil {
		return err
	}
	var output strings.Builder
	runErr := run(append(env, "BEHAVIOR_WRITE=1"), io.MultiWriter(os.Stdout, &output), args...)
	// Whatever was recorded is kept, so generate from it either way.
	genErr := run(nil, os.Stdout, "go", "generate", "./...")
	if runErr != nil {
		runErr = fmt.Errorf("probes failed, so %s is only partly re-measured: %w", behavior.Path, runErr)
	} else if !strings.Contains(output.String(), "--- PASS") {
		// go test also exits zero when the pattern matches nothing.
		runErr = fmt.Errorf("no test passed for -run %q", config.Run)
	} else {
		runErr = ranToTheEnd(output.String(), probes)
	}
	recorded, _, loadErr := behavior.LoadAt(config.Root, behavior.Path)
	if loadErr == nil && recorded.ControllerVersion != lock.Controller.NetworkVersion {
		loadErr = fmt.Errorf("%s still records Network %s, not %s",
			behavior.Path, recorded.ControllerVersion, lock.Controller.NetworkVersion)
	}
	if err := errors.Join(runErr, genErr, loadErr); err != nil {
		return err
	}
	return behavior.WriteMeasured(config.Root, lock.MeasuredAs(), measured)
}

// completeCapture turns an image reference into the whole change: lock,
// seeded-image pin, regenerated code, measured behaviour and a description.
func completeCapture(ctx context.Context, client *http.Client, config completeConfig, run commandRunner) error {
	if config.ContentStore == "" {
		return errors.New("-content-store or GO_UNIFI_CONTENT_STORE is required")
	}
	store, err := filepath.Abs(config.ContentStore)
	if err != nil {
		return err
	}
	lockPath := filepath.Join(config.Root, "schemas", "capture.lock.json")
	captured := ""
	if config.Image != "" {
		ref, err := pinImage(ctx, client, config.Image)
		if err != nil {
			return err
		}
		captured = ref.registry + "/" + ref.repository + "@" + ref.digest
		labels, err := imageLabels(ctx, client, ref, config.Platform)
		if err != nil {
			return err
		}
		r, err := capturelock.ControllerFromLabels(labels)
		if err != nil {
			return err
		}
		if err := run(nil, os.Stdout, "go", "run", "./cmd/schema-capture",
			"-image", captured, "-platform", config.Platform, "-product", r.Product, "-build", r.Build,
			"-network-version", r.NetworkVersion, "-uos-version", r.UOSVersion, "-content-store", store); err != nil {
			return fmt.Errorf("capture: %w", err)
		}
	}
	lock, err := capturelock.LoadFile(lockPath)
	if err != nil {
		return err
	}
	seeded, seededErr := repinSeeded(ctx, client, config.Root, config.Platform, lock)

	if err := run(nil, os.Stdout, ".github/scripts/fetch-locked-artifacts.sh", store); err != nil {
		return fmt.Errorf("fetch the locked artifacts: %w", err)
	}
	if err := run([]string{"GO_UNIFI_CONTENT_STORE=" + store}, os.Stdout, "go", "generate", "./..."); err != nil {
		return fmt.Errorf("generate: %w", err)
	}

	measureErr := seededErr
	if config.Measure && seededErr == nil {
		storeRun := func(env []string, out io.Writer, argv ...string) error {
			return run(append(env, "GO_UNIFI_CONTENT_STORE="+store), out, argv...)
		}
		measureErr = measure(config, lock, storeRun)
	}

	if config.BodyPath != "" {
		var apidiff strings.Builder
		if err := run(nil, &apidiff, "go", "run", "./cmd/apidiff", "-markdown"); err != nil {
			return fmt.Errorf("apidiff: %w", err)
		}
		body := describe(lock, captured, seeded, config.Measure, measureErr, apidiff.String())
		if err := os.WriteFile(config.BodyPath, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return measureErr
}

// describe is the pull request's body.
func describe(lock capturelock.Lock, image, seeded string, measured bool, measureErr error, apidiff string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Capture of %s %s (UniFi Network %s).\n\n",
		lock.Controller.Product, lock.Controller.Build, lock.Controller.NetworkVersion)
	if image != "" {
		fmt.Fprintf(&b, "Image: `%s`\n", image)
	}
	if seeded != "" {
		fmt.Fprintf(&b, "Live tests boot: `%s`\n", seeded)
	}
	switch {
	case measureErr != nil:
		fmt.Fprintf(&b, "\n**Behaviour is not fully re-measured**: %v\n", measureErr)
	case measured:
		fmt.Fprintf(&b, "\n%s was re-measured on that image.\n", behavior.Path)
	default:
		fmt.Fprintf(&b, "\n%s was not measured by this capture: until `schemas: measure` commits follow, "+
			"it describes the previous release. CI fails until %s lists every run.\n",
			behavior.Path, behavior.MeasuredPath)
	}
	fmt.Fprintf(&b, "\nBefore merging, retain sha256:%s in the restricted store and run the integration suite on this branch.\n",
		lock.Source.SHA256)
	if apidiff = strings.TrimSpace(apidiff); apidiff != "" {
		fmt.Fprintf(&b, "\n%s\n", apidiff)
	}
	return b.String()
}
