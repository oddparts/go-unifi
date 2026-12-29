//go:build integration

package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
)

// TestIntegrationDeviceActions drives the device commands on an emulated switch.
// Upgrade and power-cycle answers are only logged: they depend on emulator state.
func TestIntegrationDeviceActions(t *testing.T) {
	ctx, c, _ := livetest.PrivateMutatingHarness(t, 25*time.Minute)

	emulated := livetest.StartDevices(ctx, t, c, livetest.DeviceRequest{Model: "USM8P"})
	if len(emulated) != 1 {
		t.Skip("no emulated switch available for this controller target")
	}
	mac := emulated[0].MAC
	client := harnessClient(ctx, t, c)

	if _, err := client.WaitForDevicePending(ctx, c.Site, mac); err != nil {
		t.Fatalf("WaitForDevicePending: %v", err)
	}
	if err := client.AdoptDeviceWithRetry(ctx, c.Site, mac); err != nil {
		t.Fatalf("AdoptDeviceWithRetry: %v", err)
	}
	if _, err := client.WaitForDeviceConnected(ctx, c.Site, mac); err != nil {
		t.Fatalf("WaitForDeviceConnected: %v", err)
	}

	if err := client.LocateDevice(ctx, c.Site, mac); err != nil {
		t.Errorf("LocateDevice: %v", err)
	}
	if err := client.StopLocatingDevice(ctx, c.Site, mac); err != nil {
		t.Errorf("StopLocatingDevice: %v", err)
	}
	if err := client.RestartDevice(ctx, c.Site, "02:00:00:00:00:01"); err == nil {
		t.Error("RestartDevice on an unknown MAC succeeded")
	}

	t.Logf("UpgradeDevice on current firmware: %v", client.UpgradeDevice(ctx, c.Site, mac))
	if _, err := client.WaitForDeviceConnected(ctx, c.Site, mac); err != nil {
		t.Fatalf("WaitForDeviceConnected after upgrade: %v", err)
	}
	t.Logf("PowerCyclePort 1: %v", client.PowerCyclePort(ctx, c.Site, mac, 1))
	t.Logf("PowerCyclePort 99: %v", client.PowerCyclePort(ctx, c.Site, mac, 99))

	if err := client.RestartDevice(ctx, c.Site, mac); err != nil {
		t.Errorf("RestartDevice: %v", err)
	}
}
