package livetest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"oddparts.dev/go-unifi/internal/capturelock"
	"oddparts.dev/go-unifi/internal/fields"
	"oddparts.dev/unifi-containers/testkit"
)

func TestRecordingNeedsTheCapturedBuild(t *testing.T) {
	root := fields.ModuleRoot()
	lock, err := capturelock.LoadFile(filepath.Join(root, "schemas", "capture.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, build, _ := strings.Cut(lock.Controller.Build, "+atag-")
	labels := map[string]string{
		"org.opencontainers.image.title":       "unifi-os-server",
		"org.opencontainers.image.version":     lock.Controller.UOSVersion,
		"org.unifi-containers.network-version": build + "-1",
	}
	t.Setenv("BEHAVIOR_WRITE", "1")
	if err := mayRecord(root, labels); err != nil {
		t.Errorf("the captured build: %v", err)
	}
	labels["org.unifi-containers.network-version"] = lock.Controller.NetworkVersion + "-1-1"
	if err := mayRecord(root, labels); err == nil {
		t.Error("another build of the captured version was accepted for recording")
	}
	t.Setenv("BEHAVIOR_WRITE", "")
	if err := mayRecord(root, labels); err != nil {
		t.Errorf("a run that records nothing: %v", err)
	}
}

// Each way to a seeded controller stops the test there, so each runs in a
// process of its own.
func TestEverySeededControllerIsCheckedBeforeRecording(t *testing.T) {
	const pathEnv = "LIVETEST_SEEDED_PATH"
	another := &Controller{Labels: map[string]string{}}
	switch os.Getenv(pathEnv) {
	case "private":
		bootSeeded = func(testing.TB) *Controller { return another }
		PrivateMutatingHarness(t, time.Minute)
		return
	case "shared":
		bootShared = func(*testing.T) *Controller { return another }
		MutatingHarness(t, time.Minute)
		return
	}
	for name, shared := range map[string]string{"private": "", "shared": "1"} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), pathEnv+"="+name, "BEHAVIOR_WRITE=1", "UNIFI_TEST_URL=",
			"UNIFI_TEST_HARNESS=uos-seeded", testkit.SharedEnv+"="+shared)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "not recording") {
			t.Errorf("%s: err = %v, output %s", name, err, out)
		}
	}
}
