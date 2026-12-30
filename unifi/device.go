package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"oddparts.dev/go-unifi/unifi/types"
)

//go:generate go tool golang.org/x/tools/cmd/stringer -trimprefix DeviceState -type DeviceState
type DeviceState int64

const (
	DeviceStateUnknown          DeviceState = 0
	DeviceStateConnected        DeviceState = 1
	DeviceStatePending          DeviceState = 2
	DeviceStateFirmwareMismatch DeviceState = 3
	DeviceStateUpgrading        DeviceState = 4
	DeviceStateProvisioning     DeviceState = 5
	DeviceStateHeartbeatMissed  DeviceState = 6
	DeviceStateAdopting         DeviceState = 7
	DeviceStateDeleting         DeviceState = 8
	DeviceStateInformError      DeviceState = 9
	DeviceStateAdoptFailed      DeviceState = 10
	DeviceStateIsolated         DeviceState = 11
)

type DeviceLastConnection struct {
	MAC      *string `json:"mac,omitempty"`
	LastSeen *int64  `json:"last_seen,omitempty"`
}
type DevicePortTable struct {
	PortIdx             *int64               `json:"port_idx,omitempty"`
	Media               *string              `json:"media,omitempty"`
	PortPoe             *bool                `json:"port_poe,omitempty"`
	PoeCaps             *int64               `json:"poe_caps,omitempty"`
	SpeedCaps           *int64               `json:"speed_caps,omitempty"`
	LastConnection      DeviceLastConnection `json:"last_connection,omitempty"`
	OpMode              *string              `json:"op_mode,omitempty"`
	Forward             *string              `json:"forward,omitempty"`
	PoeMode             *string              `json:"poe_mode,omitempty"`
	Anomalies           *int64               `json:"anomalies,omitempty"`
	Autoneg             *bool                `json:"autoneg,omitempty"`
	Dot1XMode           *string              `json:"dot1x_mode,omitempty"`
	Dot1XStatus         *string              `json:"dot1x_status,omitempty"`
	Enable              *bool                `json:"enable,omitempty"`
	FlowctrlRx          *bool                `json:"flowctrl_rx,omitempty"`
	FlowctrlTx          *bool                `json:"flowctrl_tx,omitempty"`
	FullDuplex          *bool                `json:"full_duplex,omitempty"`
	IsUplink            *bool                `json:"is_uplink,omitempty"`
	Jumbo               *bool                `json:"jumbo,omitempty"`
	MacTableCount       *int64               `json:"mac_table_count,omitempty"`
	PoeClass            *string              `json:"poe_class,omitempty"`
	PoeCurrent          *string              `json:"poe_current,omitempty"`
	PoeEnable           *bool                `json:"poe_enable,omitempty"`
	PoeGood             *bool                `json:"poe_good,omitempty"`
	PoePower            *string              `json:"poe_power,omitempty"`
	PoeVoltage          *string              `json:"poe_voltage,omitempty"`
	RxBroadcast         *int64               `json:"rx_broadcast,omitempty"`
	RxBytes             *int64               `json:"rx_bytes,omitempty"`
	RxDropped           *int64               `json:"rx_dropped,omitempty"`
	RxErrors            *int64               `json:"rx_errors,omitempty"`
	RxMulticast         *int64               `json:"rx_multicast,omitempty"`
	RxPackets           *int64               `json:"rx_packets,omitempty"`
	Satisfaction        *int64               `json:"satisfaction,omitempty"`
	SatisfactionReason  *int64               `json:"satisfaction_reason,omitempty"`
	Speed               *int64               `json:"speed,omitempty"`
	StpPathcost         *int64               `json:"stp_pathcost,omitempty"`
	StpState            *string              `json:"stp_state,omitempty"`
	TxBroadcast         *int64               `json:"tx_broadcast,omitempty"`
	TxBytes             *int64               `json:"tx_bytes,omitempty"`
	TxDropped           *int64               `json:"tx_dropped,omitempty"`
	TxErrors            *int64               `json:"tx_errors,omitempty"`
	TxMulticast         *int64               `json:"tx_multicast,omitempty"`
	TxPackets           *int64               `json:"tx_packets,omitempty"`
	Up                  *bool                `json:"up,omitempty"`
	TxBytesR            *float64             `json:"tx_bytes-r,omitempty"`
	RxBytesR            *float64             `json:"rx_bytes-r,omitempty"`
	BytesR              *float64             `json:"bytes-r,omitempty"`
	FlowControlEnabled  *bool                `json:"flow_control_enabled,omitempty"`
	NativeNetworkconfID *string              `json:"native_networkconf_id,omitempty"`
	Name                *string              `json:"name,omitempty"`
	SettingPreference   *string              `json:"setting_preference,omitempty"`
	StormctrlBcastRate  *int64               `json:"stormctrl_bcast_rate,omitempty"`
	StormctrlMcastRate  *int64               `json:"stormctrl_mcast_rate,omitempty"`
	StormctrlUcastRate  *int64               `json:"stormctrl_ucast_rate,omitempty"`
	TaggedVlanMgmt      *string              `json:"tagged_vlan_mgmt,omitempty"`
	Masked              *bool                `json:"masked,omitempty"`
	AggregatedBy        *types.NumberOrFalse `json:"aggregated_by,omitempty"`
}

// MarshalJSON leaves explicit zeros out, as the generated Device does.
func (src DeviceLastConnection) MarshalJSON() ([]byte, error) {
	type Alias DeviceLastConnection
	dropZeros(&src)
	return json.Marshal((*Alias)(&src))
}

// MarshalJSON leaves explicit zeros out, as the generated Device does.
func (src DevicePortTable) MarshalJSON() ([]byte, error) {
	type Alias DevicePortTable
	dropZeros(&src)
	return json.Marshal((*Alias)(&src))
}

// dropZeros unsets every pointer field of *v that points at a zero value.
func dropZeros(v any) {
	for _, f := range reflect.ValueOf(v).Elem().Fields() {
		if f.Kind() == reflect.Pointer && !f.IsNil() && f.Elem().IsZero() {
			f.SetZero()
		}
	}
}

func (dst *DevicePortTable) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DevicePortTable")
	}
	type Alias DevicePortTable
	aux := &struct {
		PortIdx            *types.Number `json:"port_idx,omitempty"`
		PoeCaps            *types.Number `json:"poe_caps,omitempty"`
		SpeedCaps          *types.Number `json:"speed_caps,omitempty"`
		Anomalies          *types.Number `json:"anomalies,omitempty"`
		MacTableCount      *types.Number `json:"mac_table_count,omitempty"`
		RxBroadcast        *types.Number `json:"rx_broadcast,omitempty"`
		RxBytes            *types.Number `json:"rx_bytes,omitempty"`
		RxDropped          *types.Number `json:"rx_dropped,omitempty"`
		RxErrors           *types.Number `json:"rx_errors,omitempty"`
		RxMulticast        *types.Number `json:"rx_multicast,omitempty"`
		RxPackets          *types.Number `json:"rx_packets,omitempty"`
		Satisfaction       *types.Number `json:"satisfaction,omitempty"`
		SatisfactionReason *types.Number `json:"satisfaction_reason,omitempty"`
		Speed              *types.Number `json:"speed,omitempty"`
		StpPathcost        *types.Number `json:"stp_pathcost,omitempty"`
		TxBroadcast        *types.Number `json:"tx_broadcast,omitempty"`
		TxBytes            *types.Number `json:"tx_bytes,omitempty"`
		TxDropped          *types.Number `json:"tx_dropped,omitempty"`
		TxErrors           *types.Number `json:"tx_errors,omitempty"`
		TxMulticast        *types.Number `json:"tx_multicast,omitempty"`
		TxPackets          *types.Number `json:"tx_packets,omitempty"`
		StormctrlBcastRate *types.Number `json:"stormctrl_bcast_rate,omitempty"`
		StormctrlMcastRate *types.Number `json:"stormctrl_mcast_rate,omitempty"`
		StormctrlUcastRate *types.Number `json:"stormctrl_ucast_rate,omitempty"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	// The controller mixes placeholder strings into these stats.
	dst.PortIdx = placeholderInt(aux.PortIdx)
	dst.PoeCaps = placeholderInt(aux.PoeCaps)
	dst.SpeedCaps = placeholderInt(aux.SpeedCaps)
	dst.Anomalies = placeholderInt(aux.Anomalies)
	dst.MacTableCount = placeholderInt(aux.MacTableCount)
	dst.RxBroadcast = placeholderInt(aux.RxBroadcast)
	dst.RxBytes = placeholderInt(aux.RxBytes)
	dst.RxDropped = placeholderInt(aux.RxDropped)
	dst.RxErrors = placeholderInt(aux.RxErrors)
	dst.RxMulticast = placeholderInt(aux.RxMulticast)
	dst.RxPackets = placeholderInt(aux.RxPackets)
	dst.Satisfaction = placeholderInt(aux.Satisfaction)
	dst.SatisfactionReason = placeholderInt(aux.SatisfactionReason)
	dst.Speed = placeholderInt(aux.Speed)
	dst.StpPathcost = placeholderInt(aux.StpPathcost)
	dst.TxBroadcast = placeholderInt(aux.TxBroadcast)
	dst.TxBytes = placeholderInt(aux.TxBytes)
	dst.TxDropped = placeholderInt(aux.TxDropped)
	dst.TxErrors = placeholderInt(aux.TxErrors)
	dst.TxMulticast = placeholderInt(aux.TxMulticast)
	dst.TxPackets = placeholderInt(aux.TxPackets)
	dst.StormctrlBcastRate = placeholderInt(aux.StormctrlBcastRate)
	dst.StormctrlMcastRate = placeholderInt(aux.StormctrlMcastRate)
	dst.StormctrlUcastRate = placeholderInt(aux.StormctrlUcastRate)

	return nil
}

func (c *ApiClient) GetDeviceByMAC(ctx context.Context, site, mac string) (*Device, error) {
	return c.getDevice(ctx, site, types.NormalizeMAC(mac))
}

// placeholderInt reads "" as 0 and any other text, such as "auto", as not
// reported, the way the generated number fields do.
func placeholderInt(n *types.Number) *int64 {
	if n != nil && *n == "" {
		return new(int64)
	}
	return types.ToInt64Pointer(n)
}

// PatchDevice writes the fields set in p, each object or array whole, and refuses
// Delete(). Ports and radios have PatchDevicePorts and PatchDeviceRadios.
func (c *ApiClient) PatchDevice(ctx context.Context, site, id string, p *DevicePatch) (*Device, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/device/%s", site, id), p, func(ctx context.Context) (*Device, error) {
		return c.GetDevice(ctx, site, id)
	})
}

func (c *ApiClient) GetDevice(ctx context.Context, site, id string) (*Device, error) {
	devices, err := notNull(c.ListDevice(ctx, site))
	if err != nil {
		return nil, err
	}

	return findByID(devices, id, func(d *Device) string { return d.ID })
}

func (c *ApiClient) AdoptDevice(ctx context.Context, site, mac string) error {
	reqBody := struct {
		Cmd string `json:"cmd"`
		MAC string `json:"mac"`
	}{
		Cmd: "adopt",
		MAC: types.NormalizeMAC(mac),
	}

	var respBody struct {
		Meta meta `json:"meta"`
	}

	err := c.siteCommand(ctx, site, "devmgr", reqBody, &respBody)
	if err != nil {
		return err
	}

	return nil
}

func (c *ApiClient) ForgetDevice(ctx context.Context, site, mac string) error {
	reqBody := struct {
		Cmd  string   `json:"cmd"`
		MACs []string `json:"macs"`
	}{
		Cmd:  "delete-device",
		MACs: []string{types.NormalizeMAC(mac)},
	}

	var respBody struct {
		Meta meta     `json:"meta"`
		Data []Device `json:"data"`
	}

	err := c.siteCommand(ctx, site, "sitemgr", reqBody, &respBody)
	if err != nil {
		return err
	}

	return nil
}
