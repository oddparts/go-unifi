// Package livetest adds to testkit what go-unifi's live tests need: the images,
// a raw session, per-test sites, adoption and emulated devices.
package livetest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"oddparts.dev/go-unifi/internal/capturelock"
	"oddparts.dev/go-unifi/internal/fields"
	"oddparts.dev/unifi-containers/testkit"
	"oddparts.dev/unifi-emu/herder"
)

// Controller is a booted controller, or an external one named by
// UNIFI_TEST_URL, which has no Container.
type Controller = testkit.Controller

// A test's context holds every boot it waits on and then the test's own work:
// TestHarnessContextsHoldTheirBoots checks every call site.
const (
	// StandaloneBoot is what Start can take before it returns.
	StandaloneBoot = testkit.StandaloneBoot
	// UOSBoot is the same for StartUOS and StartUOSSeeded.
	UOSBoot = testkit.UOSBoot
)

// deviceBoot is what StartDevices, and AdoptGateway through it, wait for the
// herder's devices to come up. A test that starts devices needs at least this
// much work budget.
func deviceBoot() time.Duration { return herder.DefaultStartupBudget }

// HarnessBoot is the boot budget of the controller StartForHarness picks
// for this run's UNIFI_TEST_HARNESS.
func HarnessBoot() time.Duration {
	if harnessIs("uos") || harnessIs("uos-seeded") {
		return UOSBoot
	}
	return StandaloneBoot
}

func harnessIs(name string) bool {
	return strings.EqualFold(os.Getenv("UNIFI_TEST_HARNESS"), name)
}

// Start returns a standalone simulation controller, or the external one at
// UNIFI_TEST_URL.
func Start(ctx context.Context, t testing.TB) *Controller {
	t.Helper()

	target := os.Getenv("UNIFI_TEST_URL")
	if target == "" {
		return testkit.Start(t, standaloneOptions())
	}
	c := &Controller{BaseURL: strings.TrimRight(target, "/"), Username: "admin", Password: "admin", Site: "default"}
	// A URL target may still be booting, with nothing else gating on it.
	waitReady(ctx, t, c)
	t.Logf("controller: UNIFI_TEST_URL=%s (already running; generation not known from here)", c.BaseURL)
	return c
}

// StartUOS boots the UniFi OS Server simulation image.
func StartUOS(ctx context.Context, t testing.TB) *Controller {
	t.Helper()
	c := testkit.Start(t, uosOptions())
	withoutDevices(c)
	return c
}

// withoutDevices keeps emulated devices off the UniFi OS -sim, which seeds
// demo devices of its own.
func withoutDevices(c *Controller) { c.Network, c.InformURL = "", "" }

// StartUOSSeeded boots the seeded UniFi OS Server image: real mode, reached
// through the console with its minted API key.
func StartUOSSeeded(ctx context.Context, t testing.TB) *Controller {
	t.Helper()
	c := bootSeeded(t)
	mustMayRecord(t, c)
	logCoreStartup(c, t.Logf)
	return c
}

// bootSeeded and bootShared are variables for the tests to boot nothing.
var (
	bootSeeded = func(t testing.TB) *Controller { return testkit.Start(t, seededOptions()) }
	bootShared = func(t *testing.T) *Controller { return sharedController().Controller(t) }
)

func mustMayRecord(t testing.TB, c *Controller) {
	t.Helper()
	if err := mayRecord(fields.ModuleRoot(), c.Labels); err != nil {
		t.Fatal(err)
	}
}

// mayRecord refuses a recording run on an image of any build but the captured
// one: the running controller reports only its version, which rebuilds share.
func mayRecord(root string, labels map[string]string) error {
	if os.Getenv("BEHAVIOR_WRITE") != "1" {
		return nil
	}
	lock, err := capturelock.LoadFile(filepath.Join(root, "schemas", "capture.lock.json"))
	if err != nil {
		return err
	}
	if err := lock.CarriedBy(labels); err != nil {
		return fmt.Errorf("not recording: %w", err)
	}
	return nil
}

// StartForHarness boots what UNIFI_TEST_HARNESS names: "uos", "uos-seeded"
// (the only one that runs Network 11), or else the standalone -sim.
func StartForHarness(ctx context.Context, t testing.TB) *Controller {
	t.Helper()
	switch {
	case harnessIs("uos"):
		return StartUOS(ctx, t)
	case harnessIs("uos-seeded"):
		return StartUOSSeeded(ctx, t)
	}
	return Start(ctx, t)
}

// UOSVersion is a console's UniFi OS release without its packaging revision,
// empty for a standalone controller.
func UOSVersion(c *Controller) string {
	if c.Labels["org.unifi-containers.runtime"] == "" {
		return ""
	}
	v, _, _ := strings.Cut(c.Labels["org.opencontainers.image.version"], "-")
	return v
}

// readyPollInterval is a variable so unit tests can poll fast.
var readyPollInterval = 3 * time.Second

// waitReady login-polls an external controller, retrying through connection
// errors and the boot placeholder page; a real rejection fails at once.
func waitReady(ctx context.Context, t testing.TB, c *Controller) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Minute)
	s := NewSession(c.BaseURL)
	for {
		err := s.Login(ctx, c.Username, c.Password)
		if err == nil {
			return
		}
		var uerr *url.Error
		if !errors.Is(err, ErrNotJSON) && !errors.As(err, &uerr) {
			t.Fatalf("login to %s: %v", c.BaseURL, err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("controller at %s never became ready: %v", c.BaseURL, err)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("controller at %s never became ready: %v", c.BaseURL, ctx.Err())
		case <-time.After(readyPollInterval):
		}
	}
}

// uosCorePreStartLog is where the images record each unifi-core pre-start.
const uosCorePreStartLog = "/var/log/unifi-core-pre-start.log"

// logCoreStartup logs how unifi-core came up on a console that did come up, so
// a slow boot that passed still leaves a trace. Missing data is never fatal.
func logCoreStartup(c *Controller, logf func(string, ...any)) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if rc, err := c.Container.CopyFileFromContainer(ctx, uosCorePreStartLog); err != nil {
		logf("unifi-core pre-start record: none (%v)", err)
	} else {
		raw, err := io.ReadAll(io.LimitReader(rc, 16<<10))
		rc.Close()
		if err != nil {
			logf("unifi-core pre-start record: unreadable: %v", err)
		} else {
			logf("unifi-core pre-start record:\n%s", strings.TrimSpace(string(raw)))
		}
	}
	code, out, err := c.Container.Exec(ctx, []string{"systemctl", "show", "unifi-core", "-p", "NRestarts", "--value"}, tcexec.Multiplexed())
	if err != nil || code != 0 {
		logf("unifi-core restarts: unknown (exit %d, %v)", code, err)
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(out, 256))
	logf("unifi-core restarts: %s", strings.TrimSpace(string(raw)))
}
