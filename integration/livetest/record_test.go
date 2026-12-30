package livetest

import (
	"path/filepath"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/capturelock"
	"oddparts.dev/go-unifi/internal/fields"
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
