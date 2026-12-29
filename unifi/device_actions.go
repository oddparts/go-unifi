package unifi

import (
	"context"
	"errors"

	"oddparts.dev/go-unifi/unifi/types"
)

// The device actions send one POST each. The client replays a POST only when
// the controller never received or refused it, so none of them runs twice.

// RestartDevice reboots a connected device.
func (c *ApiClient) RestartDevice(ctx context.Context, site, mac string) error {
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "restart", MAC: mac})
}

// LocateDevice starts flashing a device's locate LED.
func (c *ApiClient) LocateDevice(ctx context.Context, site, mac string) error {
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "set-locate", MAC: mac})
}

// StopLocatingDevice stops the flashing LocateDevice started.
func (c *ApiClient) StopLocatingDevice(ctx context.Context, site, mac string) error {
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "unset-locate", MAC: mac})
}

// UpgradeDevice upgrades a device to the firmware the controller offers it.
func (c *ApiClient) UpgradeDevice(ctx context.Context, site, mac string) error {
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "upgrade", MAC: mac})
}

// UpgradeDeviceExternal upgrades a device from the firmware image at url.
func (c *ApiClient) UpgradeDeviceExternal(ctx context.Context, site, mac, url string) error {
	if url == "" {
		return errors.New("firmware url is required")
	}
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "upgrade-external", MAC: mac, URL: url})
}

// PowerCyclePort turns PoE off and on again on one switch port, counted from 1.
func (c *ApiClient) PowerCyclePort(ctx context.Context, site, mac string, portIdx int) error {
	return c.deviceCommand(ctx, site, deviceCommand{Cmd: "power-cycle", MAC: mac, PortIdx: &portIdx})
}

type deviceCommand struct {
	Cmd     string `json:"cmd"`
	MAC     string `json:"mac"`
	URL     string `json:"url,omitempty"`
	PortIdx *int   `json:"port_idx,omitempty"`
}

func (c *ApiClient) deviceCommand(ctx context.Context, site string, cmd deviceCommand) error {
	// Refuse here: what the controller does without a MAC is unmeasured.
	if cmd.MAC == "" {
		return errors.New("device MAC is required")
	}
	cmd.MAC = types.NormalizeMAC(cmd.MAC)

	var resp struct {
		Meta meta `json:"meta"`
	}
	if err := c.siteCommand(ctx, site, "devmgr", cmd, &resp); err != nil {
		return err
	}
	// The controller can refuse a command with HTTP 200.
	if resp.Meta.RC == "" {
		return nil
	}
	return resp.Meta.error()
}
