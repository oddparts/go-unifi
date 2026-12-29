//go:build integration

package livetest

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// TestIntegrationSeededUOSSurvivesRestart restarts a seeded console and
// checks it comes back writable and answering on the same API key.
//
// systemd's shutdown remounts / read-only unless it knows it is in a
// container, and with AppArmor unconfined the remount succeeds, so without
// container=docker the second boot fails with EROFS. A disposable harness
// never restarts on its own, which is why this needs a test of its own.
//
// It waits on the API rather than on the health status: after a restart
// Docker can attach a probe result that began during the stop to the new
// run, reporting unhealthy for a console that is coming up fine.
func TestIntegrationSeededUOSSurvivesRestart(t *testing.T) {
	if !strings.EqualFold(os.Getenv("UNIFI_TEST_HARNESS"), "uos-seeded") {
		t.Skip("restart contract is only measured on the uos-seeded lane")
	}
	// The console boots twice: once to start, then again after a stop of up
	// to two minutes, and the restart's health wait is the same as the
	// first boot's. The sysinfo poll below has ten minutes after that.
	stop := 2 * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), UOSBoot+stop+UOSBoot+10*time.Minute)
	defer cancel()

	c := StartUOSSeeded(ctx, t)
	key := c.APIKey
	if err := c.Container.Stop(ctx, &stop); err != nil {
		t.Fatalf("stop console: %v", err)
	}
	if err := c.Container.Start(ctx); err != nil {
		t.Logf("start console: %v (checking the API directly)", err)
	}
	// The host port is ephemeral and may move across a restart.
	if err := c.Refresh(ctx); err != nil {
		t.Fatalf("console after restart: %v", err)
	}
	s := NewSession(c.BaseURL)
	s.rootURL = c.RootURL
	s.apiKey = key

	deadline := time.Now().Add(10 * time.Minute)
	for {
		_, status, err := s.GetJSON(ctx, "/api/s/"+c.Site+"/stat/sysinfo")
		if err == nil && status == 200 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("console did not answer sysinfo after restart: HTTP %d: %v", status, err)
		}
		time.Sleep(5 * time.Second)
	}

	code, out, err := c.Container.Exec(ctx, []string{"touch", "/etc/.restart-rw-probe"})
	if err != nil || code != 0 {
		var msg []byte
		if out != nil {
			msg = make([]byte, 512)
			n, _ := out.Read(msg)
			msg = msg[:n]
		}
		t.Fatalf("root filesystem is not writable after restart (exit %d): %v %s", code, err, msg)
	}
}
