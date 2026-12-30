// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type Device struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	MAC *string `json:"mac,omitempty"`

	Adopted    *bool `json:"adopted"`
	AfcEnabled *bool `json:"afc_enabled,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	AlarmRelayConfig                      *DeviceAlarmRelayConfig            `json:"alarm_relay_config,omitempty"`
	AtfEnabled                            *bool                              `json:"atf_enabled,omitempty"`
	AudioInfo                             *DeviceAudioInfo                   `json:"audio_info,omitempty"`
	BandsteeringMode                      *string                            `json:"bandsteering_mode,omitempty"` // off|equal|prefer_5g
	BaresipAuthUser                       *string                            `json:"baresip_auth_user,omitempty"` // ^\+?[a-zA-Z0-9_.\-!~*'()]*
	BaresipEnabled                        *bool                              `json:"baresip_enabled,omitempty"`
	BaresipExtension                      *string                            `json:"baresip_extension,omitempty"`  // ^\+?[a-zA-Z0-9_.\-!~*'()]*
	BaresipPassword                       *string                            `json:"x_baresip_password,omitempty"` // ^[a-zA-Z0-9_.\-!~*'()]*
	BeepEnabled                           *bool                              `json:"beep_enabled,omitempty"`
	ConfigNetwork                         *DeviceConfigNetwork               `json:"config_network,omitempty"`
	DPIEnabled                            *bool                              `json:"dpi_enabled,omitempty"`
	Disabled                              *bool                              `json:"disabled,omitempty"`
	Dot1XFallbackNetworkID                *string                            `json:"dot1x_fallback_networkconf_id,omitempty"` // [\d\w-]+|
	Dot1XPortctrlEnabled                  *bool                              `json:"dot1x_portctrl_enabled,omitempty"`
	EavBridgeRole                         *string                            `json:"eav_bridge_role,omitempty"` // host|client
	EtherLighting                         *DeviceEtherLighting               `json:"ether_lighting,omitempty"`
	EthernetOverrides                     []DeviceEthernetOverrides          `json:"ethernet_overrides,omitempty"`
	FanModeOverride                       *string                            `json:"fan_mode_override,omitempty"` // default|quiet
	FlowctrlEnabled                       *bool                              `json:"flowctrl_enabled,omitempty"`
	GatewayVrrpMode                       *string                            `json:"gateway_vrrp_mode,omitempty"`     // primary|secondary
	GatewayVrrpPriority                   *int64                             `json:"gateway_vrrp_priority,omitempty"` // [1-9][0-9]|[1-9][0-9][0-9]
	GreenApEnabled                        *bool                              `json:"green_ap_enabled,omitempty"`
	HardwareOffload                       *bool                              `json:"hardware_offload,omitempty"`
	HdmiPorts                             *DeviceHdmiPorts                   `json:"hdmi_ports,omitempty"`
	Hostname                              *string                            `json:"hostname,omitempty"` // .{1,128}
	IP                                    *string                            `json:"ip,omitempty"`
	InformIP                              *string                            `json:"inform_ip,omitempty"`
	JumboframeEnabled                     *bool                              `json:"jumboframe_enabled,omitempty"`
	LcmBrightness                         *int64                             `json:"lcm_brightness,omitempty"` // [1-9]|[1-9][0-9]|100
	LcmBrightnessOverride                 *bool                              `json:"lcm_brightness_override,omitempty"`
	LcmIDleTimeout                        *int64                             `json:"lcm_idle_timeout,omitempty"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	LcmIDleTimeoutOverride                *bool                              `json:"lcm_idle_timeout_override,omitempty"`
	LcmNightModeBegins                    *string                            `json:"lcm_night_mode_begins,omitempty"`    // (^$)|(^(0[0-9])|(1[0-9])|(2[0-3])):([0-5][0-9]$)
	LcmNightModeEnds                      *string                            `json:"lcm_night_mode_ends,omitempty"`      // (^$)|(^(0[0-9])|(1[0-9])|(2[0-3])):([0-5][0-9]$)
	LcmOrientationOverride                *int64                             `json:"lcm_orientation_override,omitempty"` // 0|90|180|270
	LcmSettingsRestrictedAccess           *bool                              `json:"lcm_settings_restricted_access,omitempty"`
	LcmStatus                             *bool                              `json:"lcm_status,omitempty"`
	LcmTrackerEnabled                     *bool                              `json:"lcm_tracker_enabled,omitempty"`
	LcmTrackerSeed                        *string                            `json:"lcm_tracker_seed,omitempty"`              // .{0,50}
	LedOverride                           *string                            `json:"led_override,omitempty"`                  // default|on|off
	LedOverrideColor                      *string                            `json:"led_override_color,omitempty"`            // ^#(?:[0-9a-fA-F]{3}){1,2}$
	LedOverrideColorBrightness            *int64                             `json:"led_override_color_brightness,omitempty"` // ^[0-9][0-9]?$|^100$
	Locked                                *bool                              `json:"locked,omitempty"`
	LoopbackOverride                      *bool                              `json:"loopback_override,omitempty"`
	LowpfmodeOverride                     *bool                              `json:"lowpfmode_override,omitempty"`
	LteApn                                *string                            `json:"lte_apn,omitempty"`       // .{1,128}
	LteAuthType                           *string                            `json:"lte_auth_type,omitempty"` // PAP|CHAP|PAP-CHAP|NONE
	LteDataLimitEnabled                   *bool                              `json:"lte_data_limit_enabled,omitempty"`
	LteDataWarningEnabled                 *bool                              `json:"lte_data_warning_enabled,omitempty"`
	LteExtAnt                             *bool                              `json:"lte_ext_ant,omitempty"`
	LteHardLimit                          *int64                             `json:"lte_hard_limit,omitempty"`
	LtePassword                           *string                            `json:"lte_password,omitempty"`
	LtePoe                                *bool                              `json:"lte_poe,omitempty"`
	LteRoamingAllowed                     *bool                              `json:"lte_roaming_allowed,omitempty"`
	LteSimPin                             *int64                             `json:"lte_sim_pin,omitempty"`
	LteSoftLimit                          *int64                             `json:"lte_soft_limit,omitempty"`
	LteUsername                           *string                            `json:"lte_username,omitempty"`
	MbbOverrides                          *DeviceMbbOverrides                `json:"mbb_overrides,omitempty"`
	MeshMloEnabled                        *bool                              `json:"mesh_mlo_enabled,omitempty"`
	MeshStaVapEnabled                     *bool                              `json:"mesh_sta_vap_enabled,omitempty"`
	MgmtNetworkID                         *string                            `json:"mgmt_network_id,omitempty"` // [\d\w-]+
	Model                                 *string                            `json:"model,omitempty"`
	Name                                  *string                            `json:"name,omitempty"` // .{0,128}
	NutServer                             *DeviceNutServer                   `json:"nut_server,omitempty"`
	OobPortConfig                         []DeviceOobPortConfig              `json:"oob_port_config,omitempty"`
	OutdoorModeOverride                   *string                            `json:"outdoor_mode_override,omitempty"` // default|on|off
	OutletEnabled                         *bool                              `json:"outlet_enabled,omitempty"`
	OutletOverrides                       []DeviceOutletOverrides            `json:"outlet_overrides,omitempty"`
	OutletPowerCycleEnabled               *bool                              `json:"outlet_power_cycle_enabled,omitempty"`
	OutletPowerCycleOnAcRecoveryEnabled   *bool                              `json:"outlet_power_cycle_on_ac_recovery_enabled,omitempty"`
	OutletPowerCycleOnAcRecoverySeconds   *int64                             `json:"outlet_power_cycle_on_ac_recovery_seconds,omitempty"`   // [6-9][0-9]|[1-5][0-9]{2}|600
	OutletPowerCycleOnInternetLossSeconds *int64                             `json:"outlet_power_cycle_on_internet_loss_seconds,omitempty"` // [5-9]|[1-9][0-9]|[1-8][0-9]{2}|900
	PeerToPeerMode                        *string                            `json:"peer_to_peer_mode,omitempty"`                           // ap|sta
	PoeMode                               *string                            `json:"poe_mode,omitempty"`                                    // auto|pasv24|passthrough|off
	PortOverrides                         []DevicePortOverrides              `json:"port_overrides"`
	PortTable                             []DevicePortTable                  `json:"port_table,omitempty"`
	PowerSourceCtrl                       *string                            `json:"power_source_ctrl,omitempty"`        // auto|8023af|8023at|8023bt-type3|8023bt-type4|pasv24|poe-injector|ac|adapter|dc|rps
	PowerSourceCtrlBudget                 *int64                             `json:"power_source_ctrl_budget,omitempty"` // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-9][0-9][0-9][0-9][0-9]|[1-9][0-9][0-9][0-9][0-9][0-9]
	PowerSourceCtrlEnabled                *bool                              `json:"power_source_ctrl_enabled,omitempty"`
	PrecisionTimeProtocolConfig           *DevicePrecisionTimeProtocolConfig `json:"precision_time_protocol_config,omitempty"`
	PtmpApMAC                             *string                            `json:"ptmp_ap_mac,omitempty"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PtpApMAC                              *string                            `json:"ptp_ap_mac,omitempty"`  // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	RADIUSProfileID                       *string                            `json:"radiusprofile_id,omitempty"`
	RadioTable                            []DeviceRadioTable                 `json:"radio_table,omitempty"`
	ResetbtnEnabled                       *string                            `json:"resetbtn_enabled,omitempty"` // on|off
	RpsOverride                           *DeviceRpsOverride                 `json:"rps_override,omitempty"`
	SmaPortConfig                         *DeviceSmaPortConfig               `json:"sma_port_config,omitempty"`
	SnmpContact                           *string                            `json:"snmp_contact,omitempty"`  // .{0,255}
	SnmpLocation                          *string                            `json:"snmp_location,omitempty"` // .{0,255}
	State                                 *DeviceState                       `json:"state"`
	StationMode                           *string                            `json:"station_mode,omitempty"` // ptp|ptmp|wifi
	StpPriority                           *int64                             `json:"stp_priority,omitempty"` // 0|4096|8192|12288|16384|20480|24576|28672|32768|36864|40960|45056|49152|53248|57344|61440
	StpVersion                            *string                            `json:"stp_version,omitempty"`  // stp|rstp|disabled
	SwitchVLANEnabled                     *bool                              `json:"switch_vlan_enabled,omitempty"`
	Type                                  *string                            `json:"type,omitempty"`
	UbbPairName                           *string                            `json:"ubb_pair_name,omitempty"`                  // .{1,128}
	UpsShutdownRemainingMinutes           *int64                             `json:"ups_shutdown_remaining_minutes,omitempty"` // [1-9]|1[0-5]
	// Only on UniFi Network 11.1.61 and later.
	UsbEnabled *bool `json:"usb_enabled,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	UsbOverIPClientMAC *string             `json:"usb_over_ip_client_mac,omitempty"` // (^$|^([0-9a-f]{2}[:]){5}([0-9a-f]{2})$)
	VbmsOverride       *DeviceVbmsOverride `json:"vbms_override,omitempty"`
	VideoInfo          *DeviceVideoInfo    `json:"video_info,omitempty"`
	Volume             *int64              `json:"volume,omitempty"` // [0-9]|[1-9][0-9]|100
}

// MarshalJSON fixes up the write shape of this type.
//
// Slices marked nil-as-empty are sent as [] rather than null. They serialize
// unconditionally by design -- an empty list has to reach the wire to clear
// the value -- but a caller that never touched the field holds nil, and the
// controller rejects null where it expects an array.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Device) MarshalJSON() ([]byte, error) {
	type Alias Device
	src.MAC = nonZero(src.MAC)
	src.Adopted = orZero(src.Adopted)
	src.AfcEnabled = nonZero(src.AfcEnabled)
	src.AtfEnabled = nonZero(src.AtfEnabled)
	src.BandsteeringMode = nonZero(src.BandsteeringMode)
	src.BaresipAuthUser = nonZero(src.BaresipAuthUser)
	src.BaresipEnabled = nonZero(src.BaresipEnabled)
	src.BaresipExtension = nonZero(src.BaresipExtension)
	src.BaresipPassword = nonZero(src.BaresipPassword)
	src.BeepEnabled = nonZero(src.BeepEnabled)
	src.DPIEnabled = nonZero(src.DPIEnabled)
	src.Disabled = nonZero(src.Disabled)
	src.Dot1XFallbackNetworkID = nonZero(src.Dot1XFallbackNetworkID)
	src.Dot1XPortctrlEnabled = nonZero(src.Dot1XPortctrlEnabled)
	src.EavBridgeRole = nonZero(src.EavBridgeRole)
	src.FanModeOverride = nonZero(src.FanModeOverride)
	src.FlowctrlEnabled = nonZero(src.FlowctrlEnabled)
	src.GatewayVrrpMode = nonZero(src.GatewayVrrpMode)
	src.GreenApEnabled = nonZero(src.GreenApEnabled)
	src.HardwareOffload = nonZero(src.HardwareOffload)
	src.Hostname = nonZero(src.Hostname)
	src.IP = nonZero(src.IP)
	src.InformIP = nonZero(src.InformIP)
	src.JumboframeEnabled = nonZero(src.JumboframeEnabled)
	src.LcmBrightnessOverride = nonZero(src.LcmBrightnessOverride)
	src.LcmIDleTimeoutOverride = nonZero(src.LcmIDleTimeoutOverride)
	src.LcmNightModeBegins = nonZero(src.LcmNightModeBegins)
	src.LcmNightModeEnds = nonZero(src.LcmNightModeEnds)
	src.LcmSettingsRestrictedAccess = nonZero(src.LcmSettingsRestrictedAccess)
	src.LcmStatus = nonZero(src.LcmStatus)
	src.LcmTrackerEnabled = nonZero(src.LcmTrackerEnabled)
	src.LcmTrackerSeed = nonZero(src.LcmTrackerSeed)
	src.LedOverride = nonZero(src.LedOverride)
	src.LedOverrideColor = nonZero(src.LedOverrideColor)
	src.Locked = nonZero(src.Locked)
	src.LoopbackOverride = nonZero(src.LoopbackOverride)
	src.LowpfmodeOverride = nonZero(src.LowpfmodeOverride)
	src.LteApn = nonZero(src.LteApn)
	src.LteAuthType = nonZero(src.LteAuthType)
	src.LteDataLimitEnabled = nonZero(src.LteDataLimitEnabled)
	src.LteDataWarningEnabled = nonZero(src.LteDataWarningEnabled)
	src.LteExtAnt = nonZero(src.LteExtAnt)
	src.LtePassword = nonZero(src.LtePassword)
	src.LtePoe = nonZero(src.LtePoe)
	src.LteRoamingAllowed = nonZero(src.LteRoamingAllowed)
	src.LteUsername = nonZero(src.LteUsername)
	src.MeshMloEnabled = nonZero(src.MeshMloEnabled)
	src.MeshStaVapEnabled = nonZero(src.MeshStaVapEnabled)
	src.MgmtNetworkID = nonZero(src.MgmtNetworkID)
	src.Model = nonZero(src.Model)
	src.Name = nonZero(src.Name)
	src.OutdoorModeOverride = nonZero(src.OutdoorModeOverride)
	src.OutletEnabled = nonZero(src.OutletEnabled)
	src.OutletPowerCycleEnabled = nonZero(src.OutletPowerCycleEnabled)
	src.OutletPowerCycleOnAcRecoveryEnabled = nonZero(src.OutletPowerCycleOnAcRecoveryEnabled)
	src.PeerToPeerMode = nonZero(src.PeerToPeerMode)
	src.PoeMode = nonZero(src.PoeMode)
	src.PowerSourceCtrl = nonZero(src.PowerSourceCtrl)
	src.PowerSourceCtrlEnabled = nonZero(src.PowerSourceCtrlEnabled)
	src.PtmpApMAC = nonZero(src.PtmpApMAC)
	src.PtpApMAC = nonZero(src.PtpApMAC)
	src.RADIUSProfileID = nonZero(src.RADIUSProfileID)
	src.ResetbtnEnabled = nonZero(src.ResetbtnEnabled)
	src.SnmpContact = nonZero(src.SnmpContact)
	src.SnmpLocation = nonZero(src.SnmpLocation)
	src.State = orZero(src.State)
	src.StationMode = nonZero(src.StationMode)
	src.StpVersion = nonZero(src.StpVersion)
	src.SwitchVLANEnabled = nonZero(src.SwitchVLANEnabled)
	src.Type = nonZero(src.Type)
	src.UbbPairName = nonZero(src.UbbPairName)
	src.UsbEnabled = nonZero(src.UsbEnabled)
	src.UsbOverIPClientMAC = nonZero(src.UsbOverIPClientMAC)
	return json.Marshal(&struct {
		PortOverrides []DevicePortOverrides `json:"port_overrides"`
		*Alias
	}{
		PortOverrides: emptyIfNil(src.PortOverrides),
		Alias:         (*Alias)(&src),
	})
}

func (dst *Device) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Device")
	}
	type Alias Device
	aux := &struct {
		GatewayVrrpPriority                   *types.Number `json:"gateway_vrrp_priority"`
		LcmBrightness                         *types.Number `json:"lcm_brightness"`
		LcmIDleTimeout                        *types.Number `json:"lcm_idle_timeout"`
		LcmOrientationOverride                *types.Number `json:"lcm_orientation_override"`
		LedOverrideColorBrightness            *types.Number `json:"led_override_color_brightness"`
		LteHardLimit                          *types.Number `json:"lte_hard_limit"`
		LteSimPin                             *types.Number `json:"lte_sim_pin"`
		LteSoftLimit                          *types.Number `json:"lte_soft_limit"`
		OutletPowerCycleOnAcRecoverySeconds   *types.Number `json:"outlet_power_cycle_on_ac_recovery_seconds"`
		OutletPowerCycleOnInternetLossSeconds *types.Number `json:"outlet_power_cycle_on_internet_loss_seconds"`
		PowerSourceCtrlBudget                 *types.Number `json:"power_source_ctrl_budget"`
		StpPriority                           *types.Number `json:"stp_priority"`
		UpsShutdownRemainingMinutes           *types.Number `json:"ups_shutdown_remaining_minutes"`
		Volume                                *types.Number `json:"volume"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.GatewayVrrpPriority != nil {
		if val, err := aux.GatewayVrrpPriority.Int64(); err == nil {
			dst.GatewayVrrpPriority = &val
		} else if string(*aux.GatewayVrrpPriority) == "" {
			dst.GatewayVrrpPriority = new(int64)
		}
	}
	if aux.LcmBrightness != nil {
		if val, err := aux.LcmBrightness.Int64(); err == nil {
			dst.LcmBrightness = &val
		} else if string(*aux.LcmBrightness) == "" {
			dst.LcmBrightness = new(int64)
		}
	}
	if aux.LcmIDleTimeout != nil {
		if val, err := aux.LcmIDleTimeout.Int64(); err == nil {
			dst.LcmIDleTimeout = &val
		} else if string(*aux.LcmIDleTimeout) == "" {
			dst.LcmIDleTimeout = new(int64)
		}
	}
	if aux.LcmOrientationOverride != nil {
		if val, err := aux.LcmOrientationOverride.Int64(); err == nil {
			dst.LcmOrientationOverride = &val
		} else if string(*aux.LcmOrientationOverride) == "" {
			dst.LcmOrientationOverride = new(int64)
		}
	}
	if aux.LedOverrideColorBrightness != nil {
		if val, err := aux.LedOverrideColorBrightness.Int64(); err == nil {
			dst.LedOverrideColorBrightness = &val
		} else if string(*aux.LedOverrideColorBrightness) == "" {
			dst.LedOverrideColorBrightness = new(int64)
		}
	}
	if aux.LteHardLimit != nil {
		if val, err := aux.LteHardLimit.Int64(); err == nil {
			dst.LteHardLimit = &val
		} else if string(*aux.LteHardLimit) == "" {
			dst.LteHardLimit = new(int64)
		}
	}
	if aux.LteSimPin != nil {
		if val, err := aux.LteSimPin.Int64(); err == nil {
			dst.LteSimPin = &val
		} else if string(*aux.LteSimPin) == "" {
			dst.LteSimPin = new(int64)
		}
	}
	if aux.LteSoftLimit != nil {
		if val, err := aux.LteSoftLimit.Int64(); err == nil {
			dst.LteSoftLimit = &val
		} else if string(*aux.LteSoftLimit) == "" {
			dst.LteSoftLimit = new(int64)
		}
	}
	if aux.OutletPowerCycleOnAcRecoverySeconds != nil {
		if val, err := aux.OutletPowerCycleOnAcRecoverySeconds.Int64(); err == nil {
			dst.OutletPowerCycleOnAcRecoverySeconds = &val
		} else if string(*aux.OutletPowerCycleOnAcRecoverySeconds) == "" {
			dst.OutletPowerCycleOnAcRecoverySeconds = new(int64)
		}
	}
	if aux.OutletPowerCycleOnInternetLossSeconds != nil {
		if val, err := aux.OutletPowerCycleOnInternetLossSeconds.Int64(); err == nil {
			dst.OutletPowerCycleOnInternetLossSeconds = &val
		} else if string(*aux.OutletPowerCycleOnInternetLossSeconds) == "" {
			dst.OutletPowerCycleOnInternetLossSeconds = new(int64)
		}
	}
	if aux.PowerSourceCtrlBudget != nil {
		if val, err := aux.PowerSourceCtrlBudget.Int64(); err == nil {
			dst.PowerSourceCtrlBudget = &val
		} else if string(*aux.PowerSourceCtrlBudget) == "" {
			dst.PowerSourceCtrlBudget = new(int64)
		}
	}
	if aux.StpPriority != nil {
		if val, err := aux.StpPriority.Int64(); err == nil {
			dst.StpPriority = &val
		} else if string(*aux.StpPriority) == "" {
			dst.StpPriority = new(int64)
		}
	}
	if aux.UpsShutdownRemainingMinutes != nil {
		if val, err := aux.UpsShutdownRemainingMinutes.Int64(); err == nil {
			dst.UpsShutdownRemainingMinutes = &val
		} else if string(*aux.UpsShutdownRemainingMinutes) == "" {
			dst.UpsShutdownRemainingMinutes = new(int64)
		}
	}
	if aux.Volume != nil {
		if val, err := aux.Volume.Int64(); err == nil {
			dst.Volume = &val
		} else if string(*aux.Volume) == "" {
			dst.Volume = new(int64)
		}
	}

	return nil
}

type DeviceAlarmRelayConfig struct {
	OverheatEnabled               *bool  `json:"overheat_enabled,omitempty"`
	OverheatHysteresisCelsius     *int64 `json:"overheat_hysteresis_celsius,omitempty"`
	OverheatThresholdCelsius      *int64 `json:"overheat_threshold_celsius,omitempty"`
	PoeOvervoltageLockoutEnabled  *bool  `json:"poe_overvoltage_lockout_enabled,omitempty"`
	PoeUndervoltageLockoutEnabled *bool  `json:"poe_undervoltage_lockout_enabled,omitempty"`
	PowerStateEnabled             *bool  `json:"power_state_enabled,omitempty"`
	PulseTimeSeconds              *int64 `json:"pulse_time_seconds,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceAlarmRelayConfig) MarshalJSON() ([]byte, error) {
	type Alias DeviceAlarmRelayConfig
	src.OverheatEnabled = nonZero(src.OverheatEnabled)
	src.PoeOvervoltageLockoutEnabled = nonZero(src.PoeOvervoltageLockoutEnabled)
	src.PoeUndervoltageLockoutEnabled = nonZero(src.PoeUndervoltageLockoutEnabled)
	src.PowerStateEnabled = nonZero(src.PowerStateEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceAlarmRelayConfig) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceAlarmRelayConfig
	aux := &struct {
		OverheatHysteresisCelsius *types.Number `json:"overheat_hysteresis_celsius"`
		OverheatThresholdCelsius  *types.Number `json:"overheat_threshold_celsius"`
		PulseTimeSeconds          *types.Number `json:"pulse_time_seconds"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.OverheatHysteresisCelsius != nil {
		if val, err := aux.OverheatHysteresisCelsius.Int64(); err == nil {
			dst.OverheatHysteresisCelsius = &val
		} else if string(*aux.OverheatHysteresisCelsius) == "" {
			dst.OverheatHysteresisCelsius = new(int64)
		}
	}
	if aux.OverheatThresholdCelsius != nil {
		if val, err := aux.OverheatThresholdCelsius.Int64(); err == nil {
			dst.OverheatThresholdCelsius = &val
		} else if string(*aux.OverheatThresholdCelsius) == "" {
			dst.OverheatThresholdCelsius = new(int64)
		}
	}
	if aux.PulseTimeSeconds != nil {
		if val, err := aux.PulseTimeSeconds.Int64(); err == nil {
			dst.PulseTimeSeconds = &val
		} else if string(*aux.PulseTimeSeconds) == "" {
			dst.PulseTimeSeconds = new(int64)
		}
	}

	return nil
}

type DeviceAudioInfo struct {
	Channel *int64  `json:"channel,omitempty"` // [2-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]
	Role    *string `json:"role,omitempty"`    // host|client
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceAudioInfo) MarshalJSON() ([]byte, error) {
	type Alias DeviceAudioInfo
	src.Role = nonZero(src.Role)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceAudioInfo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceAudioInfo
	aux := &struct {
		Channel *types.Number `json:"channel"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Channel != nil {
		if val, err := aux.Channel.Int64(); err == nil {
			dst.Channel = &val
		} else if string(*aux.Channel) == "" {
			dst.Channel = new(int64)
		}
	}

	return nil
}

type DeviceConfigNetwork struct {
	BondingEnabled *bool   `json:"bonding_enabled,omitempty"`
	DNS1           *string `json:"dns1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	DNS2           *string `json:"dns2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	DNSsuffix      *string `json:"dnssuffix,omitempty"`
	Gateway        *string `json:"gateway,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	IP             *string `json:"ip,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Netmask        *string `json:"netmask,omitempty"` // ^((128|192|224|240|248|252|254)\.0\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0)|255\.(0|128|192|224|240|248|252|254)))))$
	Type           *string `json:"type,omitempty"`    // dhcp|static
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceConfigNetwork) MarshalJSON() ([]byte, error) {
	type Alias DeviceConfigNetwork
	src.BondingEnabled = nonZero(src.BondingEnabled)
	src.DNS1 = nonZero(src.DNS1)
	src.DNS2 = nonZero(src.DNS2)
	src.DNSsuffix = nonZero(src.DNSsuffix)
	src.Gateway = nonZero(src.Gateway)
	src.IP = nonZero(src.IP)
	src.Netmask = nonZero(src.Netmask)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceConfigNetwork) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceConfigNetwork
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceCurrentApn struct {
	Apn      *string `json:"apn,omitempty"`
	AuthType *string `json:"auth_type,omitempty"` // PAP|CHAP|PAP-CHAP|NONE
	PDpType  *string `json:"pdp_type,omitempty"`  // IPv4|IPv6|IPv4v6
	Password *string `json:"password,omitempty"`
	Roaming  *bool   `json:"roaming,omitempty"`
	Username *string `json:"username,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceCurrentApn) MarshalJSON() ([]byte, error) {
	type Alias DeviceCurrentApn
	src.Apn = nonZero(src.Apn)
	src.AuthType = nonZero(src.AuthType)
	src.PDpType = nonZero(src.PDpType)
	src.Password = nonZero(src.Password)
	src.Roaming = nonZero(src.Roaming)
	src.Username = nonZero(src.Username)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceCurrentApn) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceCurrentApn
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceEtherLighting struct {
	Behavior   *string `json:"behavior,omitempty"`   // breath|steady
	Brightness *int64  `json:"brightness,omitempty"` // [1-9]|[1-9][0-9]|100
	LedMode    *string `json:"led_mode,omitempty"`   // standard|etherlighting
	Mode       *string `json:"mode,omitempty"`       // speed|network
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceEtherLighting) MarshalJSON() ([]byte, error) {
	type Alias DeviceEtherLighting
	src.Behavior = nonZero(src.Behavior)
	src.LedMode = nonZero(src.LedMode)
	src.Mode = nonZero(src.Mode)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceEtherLighting) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceEtherLighting
	aux := &struct {
		Brightness *types.Number `json:"brightness"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Brightness != nil {
		if val, err := aux.Brightness.Int64(); err == nil {
			dst.Brightness = &val
		} else if string(*aux.Brightness) == "" {
			dst.Brightness = new(int64)
		}
	}

	return nil
}

type DeviceEthernetOverrides struct {
	Disabled     *bool   `json:"disabled,omitempty"`
	Ifname       *string `json:"ifname,omitempty"`       // eth[0-9]{1,2}
	NetworkGroup *string `json:"networkgroup,omitempty"` // LAN[2-8]?|WAN[2-9]?|MGMT
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceEthernetOverrides) MarshalJSON() ([]byte, error) {
	type Alias DeviceEthernetOverrides
	src.Disabled = nonZero(src.Disabled)
	src.Ifname = nonZero(src.Ifname)
	src.NetworkGroup = nonZero(src.NetworkGroup)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceEthernetOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceEthernetOverrides")
	}
	type Alias DeviceEthernetOverrides
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceHdmiPorts struct {
	ColorFormat *string `json:"color_format,omitempty"`
	Connected   *bool   `json:"connected,omitempty"`
	Latency     *string `json:"latency,omitempty"`
	PortIndex   *string `json:"port_index,omitempty"`
	RefreshRate *string `json:"refresh_rate,omitempty"`
	Resolution  *string `json:"resolution,omitempty"`
	State       *string `json:"state,omitempty"` // CLIENT_STATE_SUSPENDING|WAITING_HOST_MODE|OPERATING
	Type        *string `json:"type,omitempty"`  // in|out
	Up          *bool   `json:"up,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceHdmiPorts) MarshalJSON() ([]byte, error) {
	type Alias DeviceHdmiPorts
	src.ColorFormat = nonZero(src.ColorFormat)
	src.Connected = nonZero(src.Connected)
	src.Latency = nonZero(src.Latency)
	src.PortIndex = nonZero(src.PortIndex)
	src.RefreshRate = nonZero(src.RefreshRate)
	src.Resolution = nonZero(src.Resolution)
	src.State = nonZero(src.State)
	src.Type = nonZero(src.Type)
	src.Up = nonZero(src.Up)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceHdmiPorts) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceHdmiPorts
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceIPV6 struct {
	IP      *string `json:"ip,omitempty"`      // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	Netmask *int64  `json:"netmask,omitempty"` // ^(0|[1-9]|[1-8][0-9]|9[0-9]|1[01][0-9]|12[0-8])$|^$
	Type    *string `json:"type,omitempty"`    // slaac|dhcp|static|none
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceIPV6) MarshalJSON() ([]byte, error) {
	type Alias DeviceIPV6
	src.IP = nonZero(src.IP)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceIPV6) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceIPV6
	aux := &struct {
		Netmask *types.Number `json:"netmask"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Netmask != nil {
		if val, err := aux.Netmask.Int64(); err == nil {
			dst.Netmask = &val
		} else if string(*aux.Netmask) == "" {
			dst.Netmask = new(int64)
		}
	}

	return nil
}

type DeviceIPv4 struct {
	IP      *string `json:"ip,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Netmask *int64  `json:"netmask,omitempty"` // ^(0|[1-9]|1[0-9]|2[0-9]|3[0-2])$|^$
	Type    *string `json:"type,omitempty"`    // dhcp|static
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceIPv4) MarshalJSON() ([]byte, error) {
	type Alias DeviceIPv4
	src.IP = nonZero(src.IP)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceIPv4) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceIPv4
	aux := &struct {
		Netmask *types.Number `json:"netmask"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Netmask != nil {
		if val, err := aux.Netmask.Int64(); err == nil {
			dst.Netmask = &val
		} else if string(*aux.Netmask) == "" {
			dst.Netmask = new(int64)
		}
	}

	return nil
}

type DeviceMbbOverrides struct {
	PrimarySlot *int64      `json:"primary_slot,omitempty"` // 1|2
	Sim         []DeviceSim `json:"sim,omitempty"`
}

func (dst *DeviceMbbOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceMbbOverrides
	aux := &struct {
		PrimarySlot *types.Number `json:"primary_slot"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.PrimarySlot != nil {
		if val, err := aux.PrimarySlot.Int64(); err == nil {
			dst.PrimarySlot = &val
		} else if string(*aux.PrimarySlot) == "" {
			dst.PrimarySlot = new(int64)
		}
	}

	return nil
}

type DeviceNutServer struct {
	CredentialRequired *bool   `json:"credential_required,omitempty"`
	Enabled            *bool   `json:"enabled,omitempty"`
	ID                 *string `json:"id,omitempty"`
	Password           *string `json:"password,omitempty"`
	Port               *int64  `json:"port,omitempty"`
	Username           *string `json:"username,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceNutServer) MarshalJSON() ([]byte, error) {
	type Alias DeviceNutServer
	src.CredentialRequired = nonZero(src.CredentialRequired)
	src.Enabled = nonZero(src.Enabled)
	src.ID = nonZero(src.ID)
	src.Password = nonZero(src.Password)
	src.Username = nonZero(src.Username)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceNutServer) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceNutServer
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}

	return nil
}

type DeviceOobPortConfig struct {
	Enabled *bool       `json:"enabled,omitempty"`
	IPV6    *DeviceIPV6 `json:"ipv6,omitempty"`
	IPv4    *DeviceIPv4 `json:"ipv4,omitempty"`
	UnitID  *int64      `json:"unit_id,omitempty"` // [1-8]
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceOobPortConfig) MarshalJSON() ([]byte, error) {
	type Alias DeviceOobPortConfig
	src.Enabled = nonZero(src.Enabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceOobPortConfig) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceOobPortConfig")
	}
	type Alias DeviceOobPortConfig
	aux := &struct {
		UnitID *types.Number `json:"unit_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.UnitID != nil {
		if val, err := aux.UnitID.Int64(); err == nil {
			dst.UnitID = &val
		} else if string(*aux.UnitID) == "" {
			dst.UnitID = new(int64)
		}
	}

	return nil
}

type DeviceOutletOverrides struct {
	CycleEnabled *bool   `json:"cycle_enabled,omitempty"`
	Index        *int64  `json:"index,omitempty"`
	Name         *string `json:"name,omitempty"` // .{0,128}
	RelayState   *bool   `json:"relay_state,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceOutletOverrides) MarshalJSON() ([]byte, error) {
	type Alias DeviceOutletOverrides
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceOutletOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceOutletOverrides")
	}
	type Alias DeviceOutletOverrides
	aux := &struct {
		Index *types.Number `json:"index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Index != nil {
		if val, err := aux.Index.Int64(); err == nil {
			dst.Index = &val
		} else if string(*aux.Index) == "" {
			dst.Index = new(int64)
		}
	}

	return nil
}

type DevicePortOverrides struct {
	AggregateMembers             []int64           `json:"aggregate_members,omitempty"` // [1-9]|[1-4][0-9]|5[0-6]
	Autoneg                      *bool             `json:"autoneg,omitempty"`
	Dot1XCtrl                    *string           `json:"dot1x_ctrl,omitempty"`           // auto|force_authorized|force_unauthorized|mac_based|multi_host|identity
	Dot1XIDentityScope           *string           `json:"dot1x_identity_scope,omitempty"` // all|users|user_groups
	Dot1XIDentityUlpUserGroupIDs []string          `json:"dot1x_identity_ulp_user_group_ids,omitempty"`
	Dot1XIDentityUlpUserIDs      []string          `json:"dot1x_identity_ulp_user_ids,omitempty"`
	Dot1XIDleTimeout             *int64            `json:"dot1x_idle_timeout,omitempty"` // [0-9]|[1-9][0-9]{1,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]
	EeeEnabled                   *bool             `json:"eee_enabled,omitempty"`
	EgressRateLimitKbps          *int64            `json:"egress_rate_limit_kbps,omitempty"` // 6[4-9]|[7-9][0-9]|[1-9][0-9]{2,6}
	EgressRateLimitKbpsEnabled   *bool             `json:"egress_rate_limit_kbps_enabled,omitempty"`
	ExcludedNetworkIDs           []string          `json:"excluded_networkconf_ids,omitempty"`
	FecMode                      *string           `json:"fec_mode,omitempty"` // rs-fec|fc-fec|default|disabled
	FlowControlEnabled           *bool             `json:"flow_control_enabled,omitempty"`
	Forward                      *string           `json:"forward,omitempty"` // all|native|customize|disabled
	FullDuplex                   *bool             `json:"full_duplex,omitempty"`
	Isolation                    *bool             `json:"isolation,omitempty"`
	LdStatus                     *bool             `json:"ld_status,omitempty"`
	LinkDebounce                 *int64            `json:"link_debounce,omitempty"` // 0|[1-9]00|[1-4][0-9]00|5000
	LinkDebounceAuto             *bool             `json:"link_debounce_auto,omitempty"`
	LldpmedEnabled               *bool             `json:"lldpmed_enabled,omitempty"`
	LldpmedNotifyEnabled         *bool             `json:"lldpmed_notify_enabled,omitempty"`
	MirrorPortIDX                *int64            `json:"mirror_port_idx,omitempty"`       // [1-9]|[1-4][0-9]|5[0-6]
	MulticastRouterMode          *string           `json:"multicast_router_mode,omitempty"` // ALL|CUSTOM|NONE
	MulticastRouterNetworkIDs    []string          `json:"multicast_router_networkconf_ids,omitempty"`
	NATiveNetworkID              *string           `json:"native_networkconf_id,omitempty"`
	Name                         *string           `json:"name,omitempty"`     // .{0,128}
	OpMode                       *string           `json:"op_mode,omitempty"`  // switch|mirror|aggregate|routed|routed_aggregate
	PoeMode                      *string           `json:"poe_mode,omitempty"` // auto|pasv24|passthrough|off
	PortIDX                      *int64            `json:"port_idx,omitempty"` // [1-9]|[1-4][0-9]|5[0-6]
	PortKeepaliveEnabled         *bool             `json:"port_keepalive_enabled,omitempty"`
	PortProfileID                *string           `json:"portconf_id,omitempty"` // [\d\w-]+
	PortSecurityEnabled          *bool             `json:"port_security_enabled,omitempty"`
	PortSecurityMACAddress       []string          `json:"port_security_mac_address,omitempty"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PrecisionTimeProtocolEnabled *bool             `json:"precision_time_protocol_enabled,omitempty"`
	PriorityQueue1Level          *int64            `json:"priority_queue1_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue2Level          *int64            `json:"priority_queue2_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue3Level          *int64            `json:"priority_queue3_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue4Level          *int64            `json:"priority_queue4_level,omitempty"` // [0-9]|[1-9][0-9]|100
	QOSProfile                   *DeviceQOSProfile `json:"qos_profile,omitempty"`
	RoutedNetworkID              *string           `json:"routed_networkconf_id,omitempty"`
	SdWANUnderlayPort            *bool             `json:"sd_wan_underlay_port,omitempty"`
	SdWANUnderlayPortNetworkID   *string           `json:"sd_wan_underlay_port_networkconf_id,omitempty"`
	SettingPreference            *string           `json:"setting_preference,omitempty"` // auto|manual
	Speed                        *int64            `json:"speed,omitempty"`              // 10|100|1000|2500|5000|10000|20000|25000|40000|50000|100000
	StablePortEnabled            *bool             `json:"stable_port_enabled,omitempty"`
	StormctrlBroadcastastEnabled *bool             `json:"stormctrl_bcast_enabled,omitempty"`
	StormctrlBroadcastastLevel   *int64            `json:"stormctrl_bcast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlBroadcastastRate    *int64            `json:"stormctrl_bcast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlMcastEnabled        *bool             `json:"stormctrl_mcast_enabled,omitempty"`
	StormctrlMcastLevel          *int64            `json:"stormctrl_mcast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlMcastRate           *int64            `json:"stormctrl_mcast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlType                *string           `json:"stormctrl_type,omitempty"`        // level|rate
	StormctrlUcastEnabled        *bool             `json:"stormctrl_ucast_enabled,omitempty"`
	StormctrlUcastLevel          *int64            `json:"stormctrl_ucast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlUcastRate           *int64            `json:"stormctrl_ucast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StpBpduGuardEnabled          *bool             `json:"stp_bpdu_guard_enabled,omitempty"`
	StpEdgeState                 *string           `json:"stp_edge_state,omitempty"` // auto|enabled|disabled
	StpPortMode                  *bool             `json:"stp_port_mode,omitempty"`
	StpUplink                    *bool             `json:"stp_uplink,omitempty"`
	TaggedNetworkIDs             []string          `json:"tagged_networkconf_ids,omitempty"`
	TaggedVLANMgmt               *string           `json:"tagged_vlan_mgmt,omitempty"` // auto|block_all|custom
	TrustedPortMAC               *string           `json:"trusted_port_mac,omitempty"` // (^$|^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$)
	UnitID                       *int64            `json:"unit_id,omitempty"`          // [1-8]
	VoiceNetworkID               *string           `json:"voice_networkconf_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DevicePortOverrides) MarshalJSON() ([]byte, error) {
	type Alias DevicePortOverrides
	src.Autoneg = nonZero(src.Autoneg)
	src.Dot1XCtrl = nonZero(src.Dot1XCtrl)
	src.Dot1XIDentityScope = nonZero(src.Dot1XIDentityScope)
	src.EeeEnabled = nonZero(src.EeeEnabled)
	src.EgressRateLimitKbpsEnabled = nonZero(src.EgressRateLimitKbpsEnabled)
	src.FecMode = nonZero(src.FecMode)
	src.FlowControlEnabled = nonZero(src.FlowControlEnabled)
	src.Forward = nonZero(src.Forward)
	src.FullDuplex = nonZero(src.FullDuplex)
	src.Isolation = nonZero(src.Isolation)
	src.LdStatus = nonZero(src.LdStatus)
	src.LinkDebounceAuto = nonZero(src.LinkDebounceAuto)
	src.LldpmedEnabled = nonZero(src.LldpmedEnabled)
	src.LldpmedNotifyEnabled = nonZero(src.LldpmedNotifyEnabled)
	src.MulticastRouterMode = nonZero(src.MulticastRouterMode)
	src.NATiveNetworkID = nonZero(src.NATiveNetworkID)
	src.Name = nonZero(src.Name)
	src.OpMode = nonZero(src.OpMode)
	src.PoeMode = nonZero(src.PoeMode)
	src.PortKeepaliveEnabled = nonZero(src.PortKeepaliveEnabled)
	src.PortProfileID = nonZero(src.PortProfileID)
	src.PortSecurityEnabled = nonZero(src.PortSecurityEnabled)
	src.PrecisionTimeProtocolEnabled = nonZero(src.PrecisionTimeProtocolEnabled)
	src.RoutedNetworkID = nonZero(src.RoutedNetworkID)
	src.SdWANUnderlayPort = nonZero(src.SdWANUnderlayPort)
	src.SdWANUnderlayPortNetworkID = nonZero(src.SdWANUnderlayPortNetworkID)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.StablePortEnabled = nonZero(src.StablePortEnabled)
	src.StormctrlBroadcastastEnabled = nonZero(src.StormctrlBroadcastastEnabled)
	src.StormctrlMcastEnabled = nonZero(src.StormctrlMcastEnabled)
	src.StormctrlType = nonZero(src.StormctrlType)
	src.StormctrlUcastEnabled = nonZero(src.StormctrlUcastEnabled)
	src.StpBpduGuardEnabled = nonZero(src.StpBpduGuardEnabled)
	src.StpEdgeState = nonZero(src.StpEdgeState)
	src.StpPortMode = nonZero(src.StpPortMode)
	src.StpUplink = nonZero(src.StpUplink)
	src.TaggedVLANMgmt = nonZero(src.TaggedVLANMgmt)
	src.TrustedPortMAC = nonZero(src.TrustedPortMAC)
	src.VoiceNetworkID = nonZero(src.VoiceNetworkID)
	return json.Marshal((*Alias)(&src))
}

func (dst *DevicePortOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DevicePortOverrides")
	}
	type Alias DevicePortOverrides
	aux := &struct {
		AggregateMembers           []types.Number `json:"aggregate_members"`
		Dot1XIDleTimeout           *types.Number  `json:"dot1x_idle_timeout"`
		EgressRateLimitKbps        *types.Number  `json:"egress_rate_limit_kbps"`
		LinkDebounce               *types.Number  `json:"link_debounce"`
		MirrorPortIDX              *types.Number  `json:"mirror_port_idx"`
		PortIDX                    *types.Number  `json:"port_idx"`
		PriorityQueue1Level        *types.Number  `json:"priority_queue1_level"`
		PriorityQueue2Level        *types.Number  `json:"priority_queue2_level"`
		PriorityQueue3Level        *types.Number  `json:"priority_queue3_level"`
		PriorityQueue4Level        *types.Number  `json:"priority_queue4_level"`
		Speed                      *types.Number  `json:"speed"`
		StormctrlBroadcastastLevel *types.Number  `json:"stormctrl_bcast_level"`
		StormctrlBroadcastastRate  *types.Number  `json:"stormctrl_bcast_rate"`
		StormctrlMcastLevel        *types.Number  `json:"stormctrl_mcast_level"`
		StormctrlMcastRate         *types.Number  `json:"stormctrl_mcast_rate"`
		StormctrlUcastLevel        *types.Number  `json:"stormctrl_ucast_level"`
		StormctrlUcastRate         *types.Number  `json:"stormctrl_ucast_rate"`
		UnitID                     *types.Number  `json:"unit_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AggregateMembers != nil {
		dst.AggregateMembers = make([]int64, len(aux.AggregateMembers))
	}
	for i, v := range aux.AggregateMembers {
		if val, err := v.Int64(); err == nil {
			dst.AggregateMembers[i] = val
		}
	}
	if aux.Dot1XIDleTimeout != nil {
		if val, err := aux.Dot1XIDleTimeout.Int64(); err == nil {
			dst.Dot1XIDleTimeout = &val
		} else if string(*aux.Dot1XIDleTimeout) == "" {
			dst.Dot1XIDleTimeout = new(int64)
		}
	}
	if aux.EgressRateLimitKbps != nil {
		if val, err := aux.EgressRateLimitKbps.Int64(); err == nil {
			dst.EgressRateLimitKbps = &val
		} else if string(*aux.EgressRateLimitKbps) == "" {
			dst.EgressRateLimitKbps = new(int64)
		}
	}
	if aux.LinkDebounce != nil {
		if val, err := aux.LinkDebounce.Int64(); err == nil {
			dst.LinkDebounce = &val
		} else if string(*aux.LinkDebounce) == "" {
			dst.LinkDebounce = new(int64)
		}
	}
	if aux.MirrorPortIDX != nil {
		if val, err := aux.MirrorPortIDX.Int64(); err == nil {
			dst.MirrorPortIDX = &val
		} else if string(*aux.MirrorPortIDX) == "" {
			dst.MirrorPortIDX = new(int64)
		}
	}
	if aux.PortIDX != nil {
		if val, err := aux.PortIDX.Int64(); err == nil {
			dst.PortIDX = &val
		} else if string(*aux.PortIDX) == "" {
			dst.PortIDX = new(int64)
		}
	}
	if aux.PriorityQueue1Level != nil {
		if val, err := aux.PriorityQueue1Level.Int64(); err == nil {
			dst.PriorityQueue1Level = &val
		} else if string(*aux.PriorityQueue1Level) == "" {
			dst.PriorityQueue1Level = new(int64)
		}
	}
	if aux.PriorityQueue2Level != nil {
		if val, err := aux.PriorityQueue2Level.Int64(); err == nil {
			dst.PriorityQueue2Level = &val
		} else if string(*aux.PriorityQueue2Level) == "" {
			dst.PriorityQueue2Level = new(int64)
		}
	}
	if aux.PriorityQueue3Level != nil {
		if val, err := aux.PriorityQueue3Level.Int64(); err == nil {
			dst.PriorityQueue3Level = &val
		} else if string(*aux.PriorityQueue3Level) == "" {
			dst.PriorityQueue3Level = new(int64)
		}
	}
	if aux.PriorityQueue4Level != nil {
		if val, err := aux.PriorityQueue4Level.Int64(); err == nil {
			dst.PriorityQueue4Level = &val
		} else if string(*aux.PriorityQueue4Level) == "" {
			dst.PriorityQueue4Level = new(int64)
		}
	}
	if aux.Speed != nil {
		if val, err := aux.Speed.Int64(); err == nil {
			dst.Speed = &val
		} else if string(*aux.Speed) == "" {
			dst.Speed = new(int64)
		}
	}
	if aux.StormctrlBroadcastastLevel != nil {
		if val, err := aux.StormctrlBroadcastastLevel.Int64(); err == nil {
			dst.StormctrlBroadcastastLevel = &val
		} else if string(*aux.StormctrlBroadcastastLevel) == "" {
			dst.StormctrlBroadcastastLevel = new(int64)
		}
	}
	if aux.StormctrlBroadcastastRate != nil {
		if val, err := aux.StormctrlBroadcastastRate.Int64(); err == nil {
			dst.StormctrlBroadcastastRate = &val
		} else if string(*aux.StormctrlBroadcastastRate) == "" {
			dst.StormctrlBroadcastastRate = new(int64)
		}
	}
	if aux.StormctrlMcastLevel != nil {
		if val, err := aux.StormctrlMcastLevel.Int64(); err == nil {
			dst.StormctrlMcastLevel = &val
		} else if string(*aux.StormctrlMcastLevel) == "" {
			dst.StormctrlMcastLevel = new(int64)
		}
	}
	if aux.StormctrlMcastRate != nil {
		if val, err := aux.StormctrlMcastRate.Int64(); err == nil {
			dst.StormctrlMcastRate = &val
		} else if string(*aux.StormctrlMcastRate) == "" {
			dst.StormctrlMcastRate = new(int64)
		}
	}
	if aux.StormctrlUcastLevel != nil {
		if val, err := aux.StormctrlUcastLevel.Int64(); err == nil {
			dst.StormctrlUcastLevel = &val
		} else if string(*aux.StormctrlUcastLevel) == "" {
			dst.StormctrlUcastLevel = new(int64)
		}
	}
	if aux.StormctrlUcastRate != nil {
		if val, err := aux.StormctrlUcastRate.Int64(); err == nil {
			dst.StormctrlUcastRate = &val
		} else if string(*aux.StormctrlUcastRate) == "" {
			dst.StormctrlUcastRate = new(int64)
		}
	}
	if aux.UnitID != nil {
		if val, err := aux.UnitID.Int64(); err == nil {
			dst.UnitID = &val
		} else if string(*aux.UnitID) == "" {
			dst.UnitID = new(int64)
		}
	}

	return nil
}

type DevicePrecisionTimeProtocolConfig struct {
	ClockMode              *string `json:"clock_mode,omitempty"`                // boundary|sma|transparent
	CustomAnnounceInterval *int64  `json:"custom_announce_interval,omitempty"`  // ^(-[1-4]|[0-4])$
	CustomAnnounceTimeout  *int64  `json:"custom_announce_timeout,omitempty"`   // ^([2-9]|10)$
	CustomDelayReqInterval *int64  `json:"custom_delay_req_interval,omitempty"` // ^(-[1-7]|[0-4])$
	CustomDomain           *int64  `json:"custom_domain,omitempty"`             // ^([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])
	CustomSyncInterval     *int64  `json:"custom_sync_interval,omitempty"`      // ^(-[1-7]|[0-4])$
	Enabled                *bool   `json:"enabled,omitempty"`
	Priority1              *int64  `json:"priority1,omitempty"`      // ^([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])
	Priority2              *int64  `json:"priority2,omitempty"`      // ^([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])
	Profile                *string `json:"profile,omitempty"`        // smpte|ieee1588|aes67|aes_r16|custom
	TransportType          *string `json:"transport_type,omitempty"` // ipv4|layer2
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DevicePrecisionTimeProtocolConfig) MarshalJSON() ([]byte, error) {
	type Alias DevicePrecisionTimeProtocolConfig
	src.ClockMode = nonZero(src.ClockMode)
	src.Enabled = nonZero(src.Enabled)
	src.Profile = nonZero(src.Profile)
	src.TransportType = nonZero(src.TransportType)
	return json.Marshal((*Alias)(&src))
}

func (dst *DevicePrecisionTimeProtocolConfig) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DevicePrecisionTimeProtocolConfig
	aux := &struct {
		CustomAnnounceInterval *types.Number `json:"custom_announce_interval"`
		CustomAnnounceTimeout  *types.Number `json:"custom_announce_timeout"`
		CustomDelayReqInterval *types.Number `json:"custom_delay_req_interval"`
		CustomDomain           *types.Number `json:"custom_domain"`
		CustomSyncInterval     *types.Number `json:"custom_sync_interval"`
		Priority1              *types.Number `json:"priority1"`
		Priority2              *types.Number `json:"priority2"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CustomAnnounceInterval != nil {
		if val, err := aux.CustomAnnounceInterval.Int64(); err == nil {
			dst.CustomAnnounceInterval = &val
		} else if string(*aux.CustomAnnounceInterval) == "" {
			dst.CustomAnnounceInterval = new(int64)
		}
	}
	if aux.CustomAnnounceTimeout != nil {
		if val, err := aux.CustomAnnounceTimeout.Int64(); err == nil {
			dst.CustomAnnounceTimeout = &val
		} else if string(*aux.CustomAnnounceTimeout) == "" {
			dst.CustomAnnounceTimeout = new(int64)
		}
	}
	if aux.CustomDelayReqInterval != nil {
		if val, err := aux.CustomDelayReqInterval.Int64(); err == nil {
			dst.CustomDelayReqInterval = &val
		} else if string(*aux.CustomDelayReqInterval) == "" {
			dst.CustomDelayReqInterval = new(int64)
		}
	}
	if aux.CustomDomain != nil {
		if val, err := aux.CustomDomain.Int64(); err == nil {
			dst.CustomDomain = &val
		} else if string(*aux.CustomDomain) == "" {
			dst.CustomDomain = new(int64)
		}
	}
	if aux.CustomSyncInterval != nil {
		if val, err := aux.CustomSyncInterval.Int64(); err == nil {
			dst.CustomSyncInterval = &val
		} else if string(*aux.CustomSyncInterval) == "" {
			dst.CustomSyncInterval = new(int64)
		}
	}
	if aux.Priority1 != nil {
		if val, err := aux.Priority1.Int64(); err == nil {
			dst.Priority1 = &val
		} else if string(*aux.Priority1) == "" {
			dst.Priority1 = new(int64)
		}
	}
	if aux.Priority2 != nil {
		if val, err := aux.Priority2.Int64(); err == nil {
			dst.Priority2 = &val
		} else if string(*aux.Priority2) == "" {
			dst.Priority2 = new(int64)
		}
	}

	return nil
}

type DeviceQOSMarking struct {
	CosCode          *int64 `json:"cos_code,omitempty"`           // [0-7]
	DscpCode         *int64 `json:"dscp_code,omitempty"`          // 0|8|16|24|32|40|48|56|10|12|14|18|20|22|26|28|30|34|36|38|44|46
	IPPrecedenceCode *int64 `json:"ip_precedence_code,omitempty"` // [0-7]
	Queue            *int64 `json:"queue,omitempty"`              // [0-7]
}

func (dst *DeviceQOSMarking) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceQOSMarking
	aux := &struct {
		CosCode          *types.Number `json:"cos_code"`
		DscpCode         *types.Number `json:"dscp_code"`
		IPPrecedenceCode *types.Number `json:"ip_precedence_code"`
		Queue            *types.Number `json:"queue"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CosCode != nil {
		if val, err := aux.CosCode.Int64(); err == nil {
			dst.CosCode = &val
		} else if string(*aux.CosCode) == "" {
			dst.CosCode = new(int64)
		}
	}
	if aux.DscpCode != nil {
		if val, err := aux.DscpCode.Int64(); err == nil {
			dst.DscpCode = &val
		} else if string(*aux.DscpCode) == "" {
			dst.DscpCode = new(int64)
		}
	}
	if aux.IPPrecedenceCode != nil {
		if val, err := aux.IPPrecedenceCode.Int64(); err == nil {
			dst.IPPrecedenceCode = &val
		} else if string(*aux.IPPrecedenceCode) == "" {
			dst.IPPrecedenceCode = new(int64)
		}
	}
	if aux.Queue != nil {
		if val, err := aux.Queue.Int64(); err == nil {
			dst.Queue = &val
		} else if string(*aux.Queue) == "" {
			dst.Queue = new(int64)
		}
	}

	return nil
}

type DeviceQOSMatching struct {
	CosCode          *int64  `json:"cos_code,omitempty"`           // [0-7]
	DscpCode         *int64  `json:"dscp_code,omitempty"`          // [0-9]|[1-5][0-9]|6[0-3]
	DstPort          *int64  `json:"dst_port,omitempty"`           // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-5][0-9][0-9][0-9][0-9]|6[0-4][0-9][0-9][0-9]|65[0-4][0-9][0-9]|655[0-2][0-9]|6553[0-4]|65535
	IPPrecedenceCode *int64  `json:"ip_precedence_code,omitempty"` // [0-7]
	Protocol         *string `json:"protocol,omitempty"`           // ([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])|ah|ax.25|dccp|ddp|egp|eigrp|encap|esp|etherip|fc|ggp|gre|hip|hmp|icmp|idpr-cmtp|idrp|igmp|igp|ip|ipcomp|ipencap|ipip|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|iso-tp4|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|pup|rdp|rohc|rspf|rsvp|sctp|shim6|skip|st|tcp|udp|udplite|vmtp|vrrp|wesp|xns-idp|xtp
	SrcPort          *int64  `json:"src_port,omitempty"`           // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-5][0-9][0-9][0-9][0-9]|6[0-4][0-9][0-9][0-9]|65[0-4][0-9][0-9]|655[0-2][0-9]|6553[0-4]|65535
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceQOSMatching) MarshalJSON() ([]byte, error) {
	type Alias DeviceQOSMatching
	src.Protocol = nonZero(src.Protocol)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceQOSMatching) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceQOSMatching
	aux := &struct {
		CosCode          *types.Number `json:"cos_code"`
		DscpCode         *types.Number `json:"dscp_code"`
		DstPort          *types.Number `json:"dst_port"`
		IPPrecedenceCode *types.Number `json:"ip_precedence_code"`
		Protocol         *types.Number `json:"protocol"`
		SrcPort          *types.Number `json:"src_port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CosCode != nil {
		if val, err := aux.CosCode.Int64(); err == nil {
			dst.CosCode = &val
		} else if string(*aux.CosCode) == "" {
			dst.CosCode = new(int64)
		}
	}
	if aux.DscpCode != nil {
		if val, err := aux.DscpCode.Int64(); err == nil {
			dst.DscpCode = &val
		} else if string(*aux.DscpCode) == "" {
			dst.DscpCode = new(int64)
		}
	}
	if aux.DstPort != nil {
		if val, err := aux.DstPort.Int64(); err == nil {
			dst.DstPort = &val
		} else if string(*aux.DstPort) == "" {
			dst.DstPort = new(int64)
		}
	}
	if aux.IPPrecedenceCode != nil {
		if val, err := aux.IPPrecedenceCode.Int64(); err == nil {
			dst.IPPrecedenceCode = &val
		} else if string(*aux.IPPrecedenceCode) == "" {
			dst.IPPrecedenceCode = new(int64)
		}
	}
	if aux.Protocol != nil {
		dst.Protocol = new(aux.Protocol.String())
	}
	if aux.SrcPort != nil {
		if val, err := aux.SrcPort.Int64(); err == nil {
			dst.SrcPort = &val
		} else if string(*aux.SrcPort) == "" {
			dst.SrcPort = new(int64)
		}
	}

	return nil
}

type DeviceQOSPolicies struct {
	QOSMarking  *DeviceQOSMarking  `json:"qos_marking,omitempty"`
	QOSMatching *DeviceQOSMatching `json:"qos_matching,omitempty"`
}

func (dst *DeviceQOSPolicies) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceQOSPolicies")
	}
	type Alias DeviceQOSPolicies
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceQOSProfile struct {
	QOSPolicies    []DeviceQOSPolicies `json:"qos_policies,omitempty"`
	QOSProfileMode *string             `json:"qos_profile_mode,omitempty"` // custom|unifi_play|aes67_audio|crestron_audio_video|dante_audio|ndi_aes67_audio|ndi_dante_audio|qsys_audio_video|qsys_video_dante_audio|sdvoe_aes67_audio|sdvoe_dante_audio|shure_audio|smpte_st2110
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceQOSProfile) MarshalJSON() ([]byte, error) {
	type Alias DeviceQOSProfile
	src.QOSProfileMode = nonZero(src.QOSProfileMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceQOSProfile) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceQOSProfile
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceRadioIDentifiers struct {
	DeviceID  *string `json:"device_id,omitempty"`
	RadioName *string `json:"radio_name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceRadioIDentifiers) MarshalJSON() ([]byte, error) {
	type Alias DeviceRadioIDentifiers
	src.DeviceID = nonZero(src.DeviceID)
	src.RadioName = nonZero(src.RadioName)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceRadioIDentifiers) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceRadioIDentifiers")
	}
	type Alias DeviceRadioIDentifiers
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceRadioTable struct {
	AntennaGain           *int64                   `json:"antenna_gain,omitempty"` // ^-?([0-9]|[1-9][0-9])
	AntennaID             *int64                   `json:"antenna_id,omitempty"`   // -1|[0-9]
	Channel               *string                  `json:"channel,omitempty"`      // [0-9]|[1][0-4]|1.5|2.5|3.5|4.5|5.5|6.5|5|15|16|17|18|19|21|22|23|24|25|26|27|28|29|30|31|32|33|34|35|36|37|38|39|40|41|42|43|44|45|46|47|48|49|50|51|52|53|55|56|57|59|60|61|64|65|69|73|77|81|85|89|93|97|100|101|104|105|108|109|112|113|117|116|120|121|124|125|128|129|132|133|136|137|140|141|144|145|149|153|157|161|165|169|173|177|181|183|184|185|187|188|189|192|193|196|197|201|205|209|213|217|221|225|229|233|auto
	Dfs                   *bool                    `json:"dfs,omitempty"`
	HardNoiseFloorEnabled *bool                    `json:"hard_noise_floor_enabled,omitempty"`
	Ht                    *int64                   `json:"ht,omitempty"` // 20|40|80|160|240|320|1080|2160|4320|1|2|4|8
	LoadbalanceEnabled    *bool                    `json:"loadbalance_enabled,omitempty"`
	Maxsta                *int64                   `json:"maxsta,omitempty"`   // [1-9]|[1-9][0-9]|1[0-9]{2}|200|^$
	MinRssi               *int64                   `json:"min_rssi,omitempty"` // ^-(6[7-9]|[7-8][0-9]|90)$
	MinRssiEnabled        *bool                    `json:"min_rssi_enabled,omitempty"`
	Name                  *string                  `json:"name,omitempty"`
	Radio                 *string                  `json:"radio,omitempty"` // ng|na|ad|6e|ah
	RadioIDentifiers      []DeviceRadioIDentifiers `json:"radio_identifiers,omitempty"`
	SensLevel             *int64                   `json:"sens_level,omitempty"` // ^-([5-8][0-9]|90)$
	SensLevelEnabled      *bool                    `json:"sens_level_enabled,omitempty"`
	TxPower               *string                  `json:"tx_power,omitempty"`      // [\d]+|auto
	TxPowerMode           *string                  `json:"tx_power_mode,omitempty"` // auto|medium|high|low|custom|disabled
	VwireEnabled          *bool                    `json:"vwire_enabled,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceRadioTable) MarshalJSON() ([]byte, error) {
	type Alias DeviceRadioTable
	src.Channel = nonZero(src.Channel)
	src.Dfs = nonZero(src.Dfs)
	src.HardNoiseFloorEnabled = nonZero(src.HardNoiseFloorEnabled)
	src.LoadbalanceEnabled = nonZero(src.LoadbalanceEnabled)
	src.MinRssiEnabled = nonZero(src.MinRssiEnabled)
	src.Name = nonZero(src.Name)
	src.Radio = nonZero(src.Radio)
	src.SensLevelEnabled = nonZero(src.SensLevelEnabled)
	src.TxPower = nonZero(src.TxPower)
	src.TxPowerMode = nonZero(src.TxPowerMode)
	src.VwireEnabled = nonZero(src.VwireEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceRadioTable) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceRadioTable")
	}
	type Alias DeviceRadioTable
	aux := &struct {
		AntennaGain *types.Number `json:"antenna_gain"`
		AntennaID   *types.Number `json:"antenna_id"`
		Channel     *types.Number `json:"channel"`
		Ht          *types.Number `json:"ht"`
		Maxsta      *types.Number `json:"maxsta"`
		MinRssi     *types.Number `json:"min_rssi"`
		SensLevel   *types.Number `json:"sens_level"`
		TxPower     *types.Number `json:"tx_power"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AntennaGain != nil {
		if val, err := aux.AntennaGain.Int64(); err == nil {
			dst.AntennaGain = &val
		} else if string(*aux.AntennaGain) == "" {
			dst.AntennaGain = new(int64)
		}
	}
	if aux.AntennaID != nil {
		if val, err := aux.AntennaID.Int64(); err == nil {
			dst.AntennaID = &val
		} else if string(*aux.AntennaID) == "" {
			dst.AntennaID = new(int64)
		}
	}
	if aux.Channel != nil {
		dst.Channel = new(aux.Channel.String())
	}
	dst.Ht = types.ToInt64Pointer(aux.Ht)
	if aux.Maxsta != nil {
		if val, err := aux.Maxsta.Int64(); err == nil {
			dst.Maxsta = &val
		} else if string(*aux.Maxsta) == "" {
			dst.Maxsta = new(int64)
		}
	}
	if aux.MinRssi != nil {
		if val, err := aux.MinRssi.Int64(); err == nil {
			dst.MinRssi = &val
		} else if string(*aux.MinRssi) == "" {
			dst.MinRssi = new(int64)
		}
	}
	if aux.SensLevel != nil {
		if val, err := aux.SensLevel.Int64(); err == nil {
			dst.SensLevel = &val
		} else if string(*aux.SensLevel) == "" {
			dst.SensLevel = new(int64)
		}
	}
	if aux.TxPower != nil {
		dst.TxPower = new(aux.TxPower.String())
	}

	return nil
}

type DeviceRpsOverride struct {
	PowerManagementMode *string              `json:"power_management_mode,omitempty"` // dynamic|static
	RpsPortTable        []DeviceRpsPortTable `json:"rps_port_table,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceRpsOverride) MarshalJSON() ([]byte, error) {
	type Alias DeviceRpsOverride
	src.PowerManagementMode = nonZero(src.PowerManagementMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceRpsOverride) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceRpsOverride
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type DeviceRpsPortTable struct {
	Name     *string `json:"name,omitempty"`      // .{0,32}
	PortIDX  *int64  `json:"port_idx,omitempty"`  // [1-8]
	PortMode *string `json:"port_mode,omitempty"` // auto|force_active|manual|disabled
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceRpsPortTable) MarshalJSON() ([]byte, error) {
	type Alias DeviceRpsPortTable
	src.Name = nonZero(src.Name)
	src.PortMode = nonZero(src.PortMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceRpsPortTable) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceRpsPortTable")
	}
	type Alias DeviceRpsPortTable
	aux := &struct {
		PortIDX *types.Number `json:"port_idx"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.PortIDX != nil {
		if val, err := aux.PortIDX.Int64(); err == nil {
			dst.PortIDX = &val
		} else if string(*aux.PortIDX) == "" {
			dst.PortIDX = new(int64)
		}
	}

	return nil
}

type DeviceSim struct {
	CurrentApn               *DeviceCurrentApn `json:"current_apn,omitempty"`
	DataHardLimitBytes       *int64            `json:"data_hard_limit_bytes,omitempty"`
	DataLimitEnabled         *bool             `json:"data_limit_enabled,omitempty"`
	DataSoftLimitBytes       *int64            `json:"data_soft_limit_bytes,omitempty"`
	DataSoftLimitDisplayUnit *string           `json:"data_soft_limit_display_unit,omitempty"` // MB|GB
	DataWarningThreshold     *int64            `json:"data_warning_threshold,omitempty"`       // [0-9]|[1-9][0-9]|100
	ResetDate                *int64            `json:"reset_date,omitempty"`                   // [0-9]|[1-2][0-9]|3[0-1]
	ResetPolicy              *string           `json:"reset_policy,omitempty"`                 // day|week|month
	Slot                     *int64            `json:"slot,omitempty"`                         // 1|2
	UseCustomApn             *bool             `json:"use_custom_apn,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceSim) MarshalJSON() ([]byte, error) {
	type Alias DeviceSim
	src.DataLimitEnabled = nonZero(src.DataLimitEnabled)
	src.DataSoftLimitDisplayUnit = nonZero(src.DataSoftLimitDisplayUnit)
	src.ResetPolicy = nonZero(src.ResetPolicy)
	src.UseCustomApn = nonZero(src.UseCustomApn)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceSim) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceSim")
	}
	type Alias DeviceSim
	aux := &struct {
		DataHardLimitBytes   *types.Number `json:"data_hard_limit_bytes"`
		DataSoftLimitBytes   *types.Number `json:"data_soft_limit_bytes"`
		DataWarningThreshold *types.Number `json:"data_warning_threshold"`
		ResetDate            *types.Number `json:"reset_date"`
		Slot                 *types.Number `json:"slot"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DataHardLimitBytes != nil {
		if val, err := aux.DataHardLimitBytes.Int64(); err == nil {
			dst.DataHardLimitBytes = &val
		} else if string(*aux.DataHardLimitBytes) == "" {
			dst.DataHardLimitBytes = new(int64)
		}
	}
	if aux.DataSoftLimitBytes != nil {
		if val, err := aux.DataSoftLimitBytes.Int64(); err == nil {
			dst.DataSoftLimitBytes = &val
		} else if string(*aux.DataSoftLimitBytes) == "" {
			dst.DataSoftLimitBytes = new(int64)
		}
	}
	if aux.DataWarningThreshold != nil {
		if val, err := aux.DataWarningThreshold.Int64(); err == nil {
			dst.DataWarningThreshold = &val
		} else if string(*aux.DataWarningThreshold) == "" {
			dst.DataWarningThreshold = new(int64)
		}
	}
	if aux.ResetDate != nil {
		if val, err := aux.ResetDate.Int64(); err == nil {
			dst.ResetDate = &val
		} else if string(*aux.ResetDate) == "" {
			dst.ResetDate = new(int64)
		}
	}
	if aux.Slot != nil {
		if val, err := aux.Slot.Int64(); err == nil {
			dst.Slot = &val
		} else if string(*aux.Slot) == "" {
			dst.Slot = new(int64)
		}
	}

	return nil
}

type DeviceSmaPortConfig struct {
	ClockSource *string  `json:"clock_source,omitempty"` // gps|external
	DelayNs     *float64 `json:"delay_ns,omitempty"`
	Display     *string  `json:"display,omitempty"` // ns|m|ft
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceSmaPortConfig) MarshalJSON() ([]byte, error) {
	type Alias DeviceSmaPortConfig
	src.ClockSource = nonZero(src.ClockSource)
	src.DelayNs = nonZero(src.DelayNs)
	src.Display = nonZero(src.Display)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceSmaPortConfig) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceSmaPortConfig
	aux := &struct {
		DelayNs *types.Number `json:"delay_ns"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DelayNs != nil {
		if val, err := aux.DelayNs.Float64(); err == nil {
			dst.DelayNs = &val
		} else if string(*aux.DelayNs) == "" {
			dst.DelayNs = new(float64)
		}
	}

	return nil
}

type DeviceVbmsOverride struct {
	EpoEnabled       *bool  `json:"epo_enabled,omitempty"`
	InputThdLevel    *int64 `json:"input_thd_level,omitempty"`    // [0-2]
	RatedVoltage     *int64 `json:"rated_voltage,omitempty"`      // [1-9]|[1-9]\d|[12]\d{2}|300
	SelfTestInterval *int64 `json:"self_test_interval,omitempty"` // 0|[1-9]\d{0,5}|[1-6]\d{6}|7[0-6]\d{5}|77[0-6]\d{4}|777[0-5]\d{3}|7776000
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceVbmsOverride) MarshalJSON() ([]byte, error) {
	type Alias DeviceVbmsOverride
	src.EpoEnabled = nonZero(src.EpoEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceVbmsOverride) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceVbmsOverride
	aux := &struct {
		InputThdLevel    *types.Number `json:"input_thd_level"`
		RatedVoltage     *types.Number `json:"rated_voltage"`
		SelfTestInterval *types.Number `json:"self_test_interval"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.InputThdLevel != nil {
		if val, err := aux.InputThdLevel.Int64(); err == nil {
			dst.InputThdLevel = &val
		} else if string(*aux.InputThdLevel) == "" {
			dst.InputThdLevel = new(int64)
		}
	}
	if aux.RatedVoltage != nil {
		if val, err := aux.RatedVoltage.Int64(); err == nil {
			dst.RatedVoltage = &val
		} else if string(*aux.RatedVoltage) == "" {
			dst.RatedVoltage = new(int64)
		}
	}
	if aux.SelfTestInterval != nil {
		if val, err := aux.SelfTestInterval.Int64(); err == nil {
			dst.SelfTestInterval = &val
		} else if string(*aux.SelfTestInterval) == "" {
			dst.SelfTestInterval = new(int64)
		}
	}

	return nil
}

type DeviceVideoInfo struct {
	AudioEnabled  *bool   `json:"audio_enabled,omitempty"`
	AudioMode     *string `json:"audio_mode,omitempty"`   // auto|pcm
	Channel       *int64  `json:"channel,omitempty"`      // [2-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]
	ColorFormat   *string `json:"color_format,omitempty"` // rgb|ycbcr444|ycbcr422
	Mode          *string `json:"mode,omitempty"`         // unicast|multicast
	RefreshRate   *string `json:"refresh_rate,omitempty"`
	Resolution    *string `json:"resolution,omitempty"`      // auto|1080p|1440p|4k
	Role          *string `json:"role,omitempty"`            // host|client
	TvwallEndX    *int64  `json:"tvwall_end_x,omitempty"`    // [2-5]
	TvwallEndY    *int64  `json:"tvwall_end_y,omitempty"`    // [2-5]
	TvwallLayoutX *int64  `json:"tvwall_layout_x,omitempty"` // [1-4]
	TvwallLayoutY *int64  `json:"tvwall_layout_y,omitempty"` // [1-4]
	TvwallStartX  *int64  `json:"tvwall_start_x,omitempty"`  // [2-5]
	TvwallStartY  *int64  `json:"tvwall_start_y,omitempty"`  // [2-5]
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceVideoInfo) MarshalJSON() ([]byte, error) {
	type Alias DeviceVideoInfo
	src.AudioEnabled = nonZero(src.AudioEnabled)
	src.AudioMode = nonZero(src.AudioMode)
	src.ColorFormat = nonZero(src.ColorFormat)
	src.Mode = nonZero(src.Mode)
	src.RefreshRate = nonZero(src.RefreshRate)
	src.Resolution = nonZero(src.Resolution)
	src.Role = nonZero(src.Role)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceVideoInfo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias DeviceVideoInfo
	aux := &struct {
		Channel       *types.Number `json:"channel"`
		TvwallEndX    *types.Number `json:"tvwall_end_x"`
		TvwallEndY    *types.Number `json:"tvwall_end_y"`
		TvwallLayoutX *types.Number `json:"tvwall_layout_x"`
		TvwallLayoutY *types.Number `json:"tvwall_layout_y"`
		TvwallStartX  *types.Number `json:"tvwall_start_x"`
		TvwallStartY  *types.Number `json:"tvwall_start_y"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Channel != nil {
		if val, err := aux.Channel.Int64(); err == nil {
			dst.Channel = &val
		} else if string(*aux.Channel) == "" {
			dst.Channel = new(int64)
		}
	}
	if aux.TvwallEndX != nil {
		if val, err := aux.TvwallEndX.Int64(); err == nil {
			dst.TvwallEndX = &val
		} else if string(*aux.TvwallEndX) == "" {
			dst.TvwallEndX = new(int64)
		}
	}
	if aux.TvwallEndY != nil {
		if val, err := aux.TvwallEndY.Int64(); err == nil {
			dst.TvwallEndY = &val
		} else if string(*aux.TvwallEndY) == "" {
			dst.TvwallEndY = new(int64)
		}
	}
	if aux.TvwallLayoutX != nil {
		if val, err := aux.TvwallLayoutX.Int64(); err == nil {
			dst.TvwallLayoutX = &val
		} else if string(*aux.TvwallLayoutX) == "" {
			dst.TvwallLayoutX = new(int64)
		}
	}
	if aux.TvwallLayoutY != nil {
		if val, err := aux.TvwallLayoutY.Int64(); err == nil {
			dst.TvwallLayoutY = &val
		} else if string(*aux.TvwallLayoutY) == "" {
			dst.TvwallLayoutY = new(int64)
		}
	}
	if aux.TvwallStartX != nil {
		if val, err := aux.TvwallStartX.Int64(); err == nil {
			dst.TvwallStartX = &val
		} else if string(*aux.TvwallStartX) == "" {
			dst.TvwallStartX = new(int64)
		}
	}
	if aux.TvwallStartY != nil {
		if val, err := aux.TvwallStartY.Int64(); err == nil {
			dst.TvwallStartY = &val
		} else if string(*aux.TvwallStartY) == "" {
			dst.TvwallStartY = new(int64)
		}
	}

	return nil
}

func (c *ApiClient) ListDevice(ctx context.Context, site string) ([]Device, error) {
	return envelopeList[Device](ctx, c, fmt.Sprintf("api/s/%s/stat/device", site))
}

func (c *ApiClient) getDevice(ctx context.Context, site string, id string) (*Device, error) {
	return envelopeOne[Device](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/stat/device/%s", site, id), nil)
}

// DevicePatch is a partial write of Device: unset fields are not sent.
type DevicePatch struct {
	AfcEnabled Opt[bool] `json:"afc_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	AlarmRelayConfig                      Opt[DeviceAlarmRelayConfig]            `json:"alarm_relay_config,omitzero"`
	AtfEnabled                            Opt[bool]                              `json:"atf_enabled,omitzero"`
	AudioInfo                             Opt[DeviceAudioInfo]                   `json:"audio_info,omitzero"`
	BandsteeringMode                      Opt[string]                            `json:"bandsteering_mode,omitzero"` // off|equal|prefer_5g
	BaresipAuthUser                       Opt[string]                            `json:"baresip_auth_user,omitzero"` // ^\+?[a-zA-Z0-9_.\-!~*'()]*
	BaresipEnabled                        Opt[bool]                              `json:"baresip_enabled,omitzero"`
	BaresipExtension                      Opt[string]                            `json:"baresip_extension,omitzero"`  // ^\+?[a-zA-Z0-9_.\-!~*'()]*
	BaresipPassword                       Opt[string]                            `json:"x_baresip_password,omitzero"` // ^[a-zA-Z0-9_.\-!~*'()]*
	BeepEnabled                           Opt[bool]                              `json:"beep_enabled,omitzero"`
	ConfigNetwork                         Opt[DeviceConfigNetwork]               `json:"config_network,omitzero"`
	DPIEnabled                            Opt[bool]                              `json:"dpi_enabled,omitzero"`
	Disabled                              Opt[bool]                              `json:"disabled,omitzero"`
	Dot1XFallbackNetworkID                Opt[string]                            `json:"dot1x_fallback_networkconf_id,omitzero"` // [\d\w-]+|
	Dot1XPortctrlEnabled                  Opt[bool]                              `json:"dot1x_portctrl_enabled,omitzero"`
	EavBridgeRole                         Opt[string]                            `json:"eav_bridge_role,omitzero"` // host|client
	EtherLighting                         Opt[DeviceEtherLighting]               `json:"ether_lighting,omitzero"`
	EthernetOverrides                     OptSlice[DeviceEthernetOverrides]      `json:"ethernet_overrides,omitzero"`
	FanModeOverride                       Opt[string]                            `json:"fan_mode_override,omitzero"` // default|quiet
	FlowctrlEnabled                       Opt[bool]                              `json:"flowctrl_enabled,omitzero"`
	GatewayVrrpMode                       Opt[string]                            `json:"gateway_vrrp_mode,omitzero"`     // primary|secondary
	GatewayVrrpPriority                   Opt[int64]                             `json:"gateway_vrrp_priority,omitzero"` // [1-9][0-9]|[1-9][0-9][0-9]
	GreenApEnabled                        Opt[bool]                              `json:"green_ap_enabled,omitzero"`
	HardwareOffload                       Opt[bool]                              `json:"hardware_offload,omitzero"`
	HdmiPorts                             Opt[DeviceHdmiPorts]                   `json:"hdmi_ports,omitzero"`
	Hostname                              Opt[string]                            `json:"hostname,omitzero"` // .{1,128}
	JumboframeEnabled                     Opt[bool]                              `json:"jumboframe_enabled,omitzero"`
	LcmBrightness                         Opt[int64]                             `json:"lcm_brightness,omitzero"` // [1-9]|[1-9][0-9]|100
	LcmBrightnessOverride                 Opt[bool]                              `json:"lcm_brightness_override,omitzero"`
	LcmIDleTimeout                        Opt[int64]                             `json:"lcm_idle_timeout,omitzero"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	LcmIDleTimeoutOverride                Opt[bool]                              `json:"lcm_idle_timeout_override,omitzero"`
	LcmNightModeBegins                    Opt[string]                            `json:"lcm_night_mode_begins,omitzero"`    // (^$)|(^(0[0-9])|(1[0-9])|(2[0-3])):([0-5][0-9]$)
	LcmNightModeEnds                      Opt[string]                            `json:"lcm_night_mode_ends,omitzero"`      // (^$)|(^(0[0-9])|(1[0-9])|(2[0-3])):([0-5][0-9]$)
	LcmOrientationOverride                Opt[int64]                             `json:"lcm_orientation_override,omitzero"` // 0|90|180|270
	LcmSettingsRestrictedAccess           Opt[bool]                              `json:"lcm_settings_restricted_access,omitzero"`
	LcmStatus                             Opt[bool]                              `json:"lcm_status,omitzero"`
	LcmTrackerEnabled                     Opt[bool]                              `json:"lcm_tracker_enabled,omitzero"`
	LcmTrackerSeed                        Opt[string]                            `json:"lcm_tracker_seed,omitzero"`              // .{0,50}
	LedOverride                           Opt[string]                            `json:"led_override,omitzero"`                  // default|on|off
	LedOverrideColor                      Opt[string]                            `json:"led_override_color,omitzero"`            // ^#(?:[0-9a-fA-F]{3}){1,2}$
	LedOverrideColorBrightness            Opt[int64]                             `json:"led_override_color_brightness,omitzero"` // ^[0-9][0-9]?$|^100$
	Locked                                Opt[bool]                              `json:"locked,omitzero"`
	LoopbackOverride                      Opt[bool]                              `json:"loopback_override,omitzero"`
	LowpfmodeOverride                     Opt[bool]                              `json:"lowpfmode_override,omitzero"`
	LteApn                                Opt[string]                            `json:"lte_apn,omitzero"`       // .{1,128}
	LteAuthType                           Opt[string]                            `json:"lte_auth_type,omitzero"` // PAP|CHAP|PAP-CHAP|NONE
	LteDataLimitEnabled                   Opt[bool]                              `json:"lte_data_limit_enabled,omitzero"`
	LteDataWarningEnabled                 Opt[bool]                              `json:"lte_data_warning_enabled,omitzero"`
	LteExtAnt                             Opt[bool]                              `json:"lte_ext_ant,omitzero"`
	LteHardLimit                          Opt[int64]                             `json:"lte_hard_limit,omitzero"`
	LtePassword                           Opt[string]                            `json:"lte_password,omitzero"`
	LtePoe                                Opt[bool]                              `json:"lte_poe,omitzero"`
	LteRoamingAllowed                     Opt[bool]                              `json:"lte_roaming_allowed,omitzero"`
	LteSimPin                             Opt[int64]                             `json:"lte_sim_pin,omitzero"`
	LteSoftLimit                          Opt[int64]                             `json:"lte_soft_limit,omitzero"`
	LteUsername                           Opt[string]                            `json:"lte_username,omitzero"`
	MbbOverrides                          Opt[DeviceMbbOverrides]                `json:"mbb_overrides,omitzero"`
	MeshMloEnabled                        Opt[bool]                              `json:"mesh_mlo_enabled,omitzero"`
	MeshStaVapEnabled                     Opt[bool]                              `json:"mesh_sta_vap_enabled,omitzero"`
	MgmtNetworkID                         Opt[string]                            `json:"mgmt_network_id,omitzero"` // [\d\w-]+
	Name                                  Opt[string]                            `json:"name,omitzero"`            // .{0,128}
	NutServer                             Opt[DeviceNutServer]                   `json:"nut_server,omitzero"`
	OobPortConfig                         OptSlice[DeviceOobPortConfig]          `json:"oob_port_config,omitzero"`
	OutdoorModeOverride                   Opt[string]                            `json:"outdoor_mode_override,omitzero"` // default|on|off
	OutletEnabled                         Opt[bool]                              `json:"outlet_enabled,omitzero"`
	OutletOverrides                       OptSlice[DeviceOutletOverrides]        `json:"outlet_overrides,omitzero"`
	OutletPowerCycleEnabled               Opt[bool]                              `json:"outlet_power_cycle_enabled,omitzero"`
	OutletPowerCycleOnAcRecoveryEnabled   Opt[bool]                              `json:"outlet_power_cycle_on_ac_recovery_enabled,omitzero"`
	OutletPowerCycleOnAcRecoverySeconds   Opt[int64]                             `json:"outlet_power_cycle_on_ac_recovery_seconds,omitzero"`   // [6-9][0-9]|[1-5][0-9]{2}|600
	OutletPowerCycleOnInternetLossSeconds Opt[int64]                             `json:"outlet_power_cycle_on_internet_loss_seconds,omitzero"` // [5-9]|[1-9][0-9]|[1-8][0-9]{2}|900
	PeerToPeerMode                        Opt[string]                            `json:"peer_to_peer_mode,omitzero"`                           // ap|sta
	PoeMode                               Opt[string]                            `json:"poe_mode,omitzero"`                                    // auto|pasv24|passthrough|off
	PowerSourceCtrl                       Opt[string]                            `json:"power_source_ctrl,omitzero"`                           // auto|8023af|8023at|8023bt-type3|8023bt-type4|pasv24|poe-injector|ac|adapter|dc|rps
	PowerSourceCtrlBudget                 Opt[int64]                             `json:"power_source_ctrl_budget,omitzero"`                    // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-9][0-9][0-9][0-9][0-9]|[1-9][0-9][0-9][0-9][0-9][0-9]
	PowerSourceCtrlEnabled                Opt[bool]                              `json:"power_source_ctrl_enabled,omitzero"`
	PrecisionTimeProtocolConfig           Opt[DevicePrecisionTimeProtocolConfig] `json:"precision_time_protocol_config,omitzero"`
	PtmpApMAC                             Opt[string]                            `json:"ptmp_ap_mac,omitzero"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PtpApMAC                              Opt[string]                            `json:"ptp_ap_mac,omitzero"`  // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	RADIUSProfileID                       Opt[string]                            `json:"radiusprofile_id,omitzero"`
	ResetbtnEnabled                       Opt[string]                            `json:"resetbtn_enabled,omitzero"` // on|off
	RpsOverride                           Opt[DeviceRpsOverride]                 `json:"rps_override,omitzero"`
	SmaPortConfig                         Opt[DeviceSmaPortConfig]               `json:"sma_port_config,omitzero"`
	SnmpContact                           Opt[string]                            `json:"snmp_contact,omitzero"`  // .{0,255}
	SnmpLocation                          Opt[string]                            `json:"snmp_location,omitzero"` // .{0,255}
	StationMode                           Opt[string]                            `json:"station_mode,omitzero"`  // ptp|ptmp|wifi
	StpPriority                           Opt[int64]                             `json:"stp_priority,omitzero"`  // 0|4096|8192|12288|16384|20480|24576|28672|32768|36864|40960|45056|49152|53248|57344|61440
	StpVersion                            Opt[string]                            `json:"stp_version,omitzero"`   // stp|rstp|disabled
	SwitchVLANEnabled                     Opt[bool]                              `json:"switch_vlan_enabled,omitzero"`
	UbbPairName                           Opt[string]                            `json:"ubb_pair_name,omitzero"`                  // .{1,128}
	UpsShutdownRemainingMinutes           Opt[int64]                             `json:"ups_shutdown_remaining_minutes,omitzero"` // [1-9]|1[0-5]
	// Only on UniFi Network 11.1.61 and later.
	UsbEnabled Opt[bool] `json:"usb_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	UsbOverIPClientMAC Opt[string]             `json:"usb_over_ip_client_mac,omitzero"` // (^$|^([0-9a-f]{2}[:]){5}([0-9a-f]{2})$)
	VbmsOverride       Opt[DeviceVbmsOverride] `json:"vbms_override,omitzero"`
	VideoInfo          Opt[DeviceVideoInfo]    `json:"video_info,omitzero"`
	Volume             Opt[int64]              `json:"volume,omitzero"` // [0-9]|[1-9][0-9]|100
}

// DevicePortOverridesPatch is a partial write of DevicePortOverrides: unset fields are not sent.
type DevicePortOverridesPatch struct {
	AggregateMembers             OptSlice[int64]            `json:"aggregate_members,omitzero"` // [1-9]|[1-4][0-9]|5[0-6]
	Autoneg                      Opt[bool]                  `json:"autoneg,omitzero"`
	Dot1XCtrl                    Opt[string]                `json:"dot1x_ctrl,omitzero"`           // auto|force_authorized|force_unauthorized|mac_based|multi_host|identity
	Dot1XIDentityScope           Opt[string]                `json:"dot1x_identity_scope,omitzero"` // all|users|user_groups
	Dot1XIDentityUlpUserGroupIDs OptSlice[string]           `json:"dot1x_identity_ulp_user_group_ids,omitzero"`
	Dot1XIDentityUlpUserIDs      OptSlice[string]           `json:"dot1x_identity_ulp_user_ids,omitzero"`
	Dot1XIDleTimeout             Opt[int64]                 `json:"dot1x_idle_timeout,omitzero"` // [0-9]|[1-9][0-9]{1,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]
	EeeEnabled                   Opt[bool]                  `json:"eee_enabled,omitzero"`
	EgressRateLimitKbps          Opt[int64]                 `json:"egress_rate_limit_kbps,omitzero"` // 6[4-9]|[7-9][0-9]|[1-9][0-9]{2,6}
	EgressRateLimitKbpsEnabled   Opt[bool]                  `json:"egress_rate_limit_kbps_enabled,omitzero"`
	ExcludedNetworkIDs           OptSlice[string]           `json:"excluded_networkconf_ids,omitzero"`
	FecMode                      Opt[string]                `json:"fec_mode,omitzero"` // rs-fec|fc-fec|default|disabled
	FlowControlEnabled           Opt[bool]                  `json:"flow_control_enabled,omitzero"`
	Forward                      Opt[string]                `json:"forward,omitzero"` // all|native|customize|disabled
	FullDuplex                   Opt[bool]                  `json:"full_duplex,omitzero"`
	Isolation                    Opt[bool]                  `json:"isolation,omitzero"`
	LdStatus                     Opt[bool]                  `json:"ld_status,omitzero"`
	LinkDebounce                 Opt[int64]                 `json:"link_debounce,omitzero"` // 0|[1-9]00|[1-4][0-9]00|5000
	LinkDebounceAuto             Opt[bool]                  `json:"link_debounce_auto,omitzero"`
	LldpmedEnabled               Opt[bool]                  `json:"lldpmed_enabled,omitzero"`
	LldpmedNotifyEnabled         Opt[bool]                  `json:"lldpmed_notify_enabled,omitzero"`
	MirrorPortIDX                Opt[int64]                 `json:"mirror_port_idx,omitzero"`       // [1-9]|[1-4][0-9]|5[0-6]
	MulticastRouterMode          Opt[string]                `json:"multicast_router_mode,omitzero"` // ALL|CUSTOM|NONE
	MulticastRouterNetworkIDs    OptSlice[string]           `json:"multicast_router_networkconf_ids,omitzero"`
	NATiveNetworkID              Opt[string]                `json:"native_networkconf_id,omitzero"`
	Name                         Opt[string]                `json:"name,omitzero"`     // .{0,128}
	OpMode                       Opt[string]                `json:"op_mode,omitzero"`  // switch|mirror|aggregate|routed|routed_aggregate
	PoeMode                      Opt[string]                `json:"poe_mode,omitzero"` // auto|pasv24|passthrough|off
	PortIDX                      Opt[int64]                 `json:"port_idx,omitzero"` // [1-9]|[1-4][0-9]|5[0-6]
	PortKeepaliveEnabled         Opt[bool]                  `json:"port_keepalive_enabled,omitzero"`
	PortProfileID                Opt[string]                `json:"portconf_id,omitzero"` // [\d\w-]+
	PortSecurityEnabled          Opt[bool]                  `json:"port_security_enabled,omitzero"`
	PortSecurityMACAddress       OptSlice[string]           `json:"port_security_mac_address,omitzero"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PrecisionTimeProtocolEnabled Opt[bool]                  `json:"precision_time_protocol_enabled,omitzero"`
	PriorityQueue1Level          Opt[int64]                 `json:"priority_queue1_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue2Level          Opt[int64]                 `json:"priority_queue2_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue3Level          Opt[int64]                 `json:"priority_queue3_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue4Level          Opt[int64]                 `json:"priority_queue4_level,omitzero"` // [0-9]|[1-9][0-9]|100
	QOSProfile                   Opt[DeviceQOSProfilePatch] `json:"qos_profile,omitzero"`
	RoutedNetworkID              Opt[string]                `json:"routed_networkconf_id,omitzero"`
	SdWANUnderlayPort            Opt[bool]                  `json:"sd_wan_underlay_port,omitzero"`
	SdWANUnderlayPortNetworkID   Opt[string]                `json:"sd_wan_underlay_port_networkconf_id,omitzero"`
	SettingPreference            Opt[string]                `json:"setting_preference,omitzero"` // auto|manual
	Speed                        Opt[int64]                 `json:"speed,omitzero"`              // 10|100|1000|2500|5000|10000|20000|25000|40000|50000|100000
	StablePortEnabled            Opt[bool]                  `json:"stable_port_enabled,omitzero"`
	StormctrlBroadcastastEnabled Opt[bool]                  `json:"stormctrl_bcast_enabled,omitzero"`
	StormctrlBroadcastastLevel   Opt[int64]                 `json:"stormctrl_bcast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlBroadcastastRate    Opt[int64]                 `json:"stormctrl_bcast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlMcastEnabled        Opt[bool]                  `json:"stormctrl_mcast_enabled,omitzero"`
	StormctrlMcastLevel          Opt[int64]                 `json:"stormctrl_mcast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlMcastRate           Opt[int64]                 `json:"stormctrl_mcast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlType                Opt[string]                `json:"stormctrl_type,omitzero"`        // level|rate
	StormctrlUcastEnabled        Opt[bool]                  `json:"stormctrl_ucast_enabled,omitzero"`
	StormctrlUcastLevel          Opt[int64]                 `json:"stormctrl_ucast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlUcastRate           Opt[int64]                 `json:"stormctrl_ucast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StpBpduGuardEnabled          Opt[bool]                  `json:"stp_bpdu_guard_enabled,omitzero"`
	StpEdgeState                 Opt[string]                `json:"stp_edge_state,omitzero"` // auto|enabled|disabled
	StpPortMode                  Opt[bool]                  `json:"stp_port_mode,omitzero"`
	StpUplink                    Opt[bool]                  `json:"stp_uplink,omitzero"`
	TaggedNetworkIDs             OptSlice[string]           `json:"tagged_networkconf_ids,omitzero"`
	TaggedVLANMgmt               Opt[string]                `json:"tagged_vlan_mgmt,omitzero"` // auto|block_all|custom
	TrustedPortMAC               Opt[string]                `json:"trusted_port_mac,omitzero"` // (^$|^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$)
	UnitID                       Opt[int64]                 `json:"unit_id,omitzero"`          // [1-8]
	VoiceNetworkID               Opt[string]                `json:"voice_networkconf_id,omitzero"`
}

// DeviceQOSProfilePatch is a partial write of DeviceQOSProfile: unset fields are not sent.
type DeviceQOSProfilePatch struct {
	QOSPolicies    OptSlice[DeviceQOSPolicies] `json:"qos_policies,omitzero"`
	QOSProfileMode Opt[string]                 `json:"qos_profile_mode,omitzero"` // custom|unifi_play|aes67_audio|crestron_audio_video|dante_audio|ndi_aes67_audio|ndi_dante_audio|qsys_audio_video|qsys_video_dante_audio|sdvoe_aes67_audio|sdvoe_dante_audio|shure_audio|smpte_st2110
}

// DeviceRadioTablePatch is a partial write of DeviceRadioTable: unset fields are not sent.
type DeviceRadioTablePatch struct {
	AntennaGain           Opt[int64]                       `json:"antenna_gain,omitzero"` // ^-?([0-9]|[1-9][0-9])
	AntennaID             Opt[int64]                       `json:"antenna_id,omitzero"`   // -1|[0-9]
	Channel               Opt[string]                      `json:"channel,omitzero"`      // [0-9]|[1][0-4]|1.5|2.5|3.5|4.5|5.5|6.5|5|15|16|17|18|19|21|22|23|24|25|26|27|28|29|30|31|32|33|34|35|36|37|38|39|40|41|42|43|44|45|46|47|48|49|50|51|52|53|55|56|57|59|60|61|64|65|69|73|77|81|85|89|93|97|100|101|104|105|108|109|112|113|117|116|120|121|124|125|128|129|132|133|136|137|140|141|144|145|149|153|157|161|165|169|173|177|181|183|184|185|187|188|189|192|193|196|197|201|205|209|213|217|221|225|229|233|auto
	Dfs                   Opt[bool]                        `json:"dfs,omitzero"`
	HardNoiseFloorEnabled Opt[bool]                        `json:"hard_noise_floor_enabled,omitzero"`
	Ht                    Opt[int64]                       `json:"ht,omitzero"` // 20|40|80|160|240|320|1080|2160|4320|1|2|4|8
	LoadbalanceEnabled    Opt[bool]                        `json:"loadbalance_enabled,omitzero"`
	Maxsta                Opt[int64]                       `json:"maxsta,omitzero"`   // [1-9]|[1-9][0-9]|1[0-9]{2}|200|^$
	MinRssi               Opt[int64]                       `json:"min_rssi,omitzero"` // ^-(6[7-9]|[7-8][0-9]|90)$
	MinRssiEnabled        Opt[bool]                        `json:"min_rssi_enabled,omitzero"`
	Name                  Opt[string]                      `json:"name,omitzero"`
	Radio                 Opt[string]                      `json:"radio,omitzero"` // ng|na|ad|6e|ah
	RadioIDentifiers      OptSlice[DeviceRadioIDentifiers] `json:"radio_identifiers,omitzero"`
	SensLevel             Opt[int64]                       `json:"sens_level,omitzero"` // ^-([5-8][0-9]|90)$
	SensLevelEnabled      Opt[bool]                        `json:"sens_level_enabled,omitzero"`
	TxPower               Opt[string]                      `json:"tx_power,omitzero"`      // [\d]+|auto
	TxPowerMode           Opt[string]                      `json:"tx_power_mode,omitzero"` // auto|medium|high|low|custom|disabled
	VwireEnabled          Opt[bool]                        `json:"vwire_enabled,omitzero"`
}
