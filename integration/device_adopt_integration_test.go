//go:build integration

package unifi_test

import (
	"errors"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationAdoptDeviceWithRetry drives the client's adopt helpers
// against an emulated switch that really informs its way in: seen while
// pending, adopted by MAC through whatever CannotAdopt window the controller
// opens, then connected. It also pins the two checks that must not trip on
// the wrong side of an adoption: a connected device is still a seen one, and
// is no longer a pending one.
func TestIntegrationAdoptDeviceWithRetry(t *testing.T) {
	ctx, c, _ := livetest.PrivateMutatingHarness(t, 25*time.Minute)

	emulated := livetest.StartDevices(ctx, t, c, livetest.DeviceRequest{Model: "USM8P"})
	if len(emulated) != 1 {
		t.Skip("no emulated switch available for this controller target")
	}
	mac := emulated[0].MAC
	client := harnessClient(ctx, t, c)

	seen, err := client.WaitForDeviceSeen(ctx, c.Site, mac)
	if err != nil {
		t.Fatalf("WaitForDeviceSeen: %v", err)
	}
	t.Logf("seen: state %s, adopted=%t", valueOf(seen.State), valueOf(seen.Adopted))

	if _, err := client.WaitForDevicePending(ctx, c.Site, mac); err != nil {
		t.Fatalf("WaitForDevicePending: %v", err)
	}
	if err := client.AdoptDeviceWithRetry(ctx, c.Site, mac); err != nil {
		t.Fatalf("AdoptDeviceWithRetry: %v", err)
	}
	connected, err := client.WaitForDeviceConnected(ctx, c.Site, mac)
	if err != nil {
		t.Fatalf("WaitForDeviceConnected: %v", err)
	}
	if valueOf(connected.State) != DeviceStateConnected || !valueOf(connected.Adopted) {
		t.Fatalf("connected record: state %s, adopted=%t", valueOf(connected.State), valueOf(connected.Adopted))
	}

	if _, err := client.WaitForDeviceSeen(ctx, c.Site, mac); err != nil {
		t.Errorf("WaitForDeviceSeen on the connected device: %v", err)
	}
	var adopted *DeviceAlreadyAdoptedError
	if _, err := client.WaitForDevicePending(ctx, c.Site, mac); !errors.As(err, &adopted) {
		t.Errorf("WaitForDevicePending on the connected device = %v, want *DeviceAlreadyAdoptedError", err)
	}
}
