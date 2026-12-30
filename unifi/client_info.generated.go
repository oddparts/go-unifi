// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type ClientInfo struct {

	// Only on UniFi Network 11.1.61 and later.
	AiIcon       *ClientInfoAiIcon       `json:"ai_icon,omitempty"`
	Anomalies    *int64                  `json:"anomalies,omitempty"`
	ApMac        *string                 `json:"ap_mac,omitempty"`
	AssignedUser *ClientInfoAssignedUser `json:"assigned_user,omitempty"`
	AssocTime    *int64                  `json:"assoc_time,omitempty"`
	Authorized   *bool                   `json:"authorized,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	AverageRssi    *int64                   `json:"average_rssi,omitempty"`
	Blocked        *bool                    `json:"blocked,omitempty"`
	Bssid          *string                  `json:"bssid,omitempty"`
	Ccq            *int64                   `json:"ccq,omitempty"`
	Channel        *int64                   `json:"channel,omitempty"`
	ChannelWidth   *string                  `json:"channel_width,omitempty"`
	DetailedStates ClientInfoDetailedStates `json:"detailed_states"`
	// Only on UniFi Network 11.1.61 and later.
	DeviceSupervisor *ClientInfoDeviceSupervisor `json:"device_supervisor,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	DeviceTypeID      *int64  `json:"device_type_id,omitempty"`
	DhcpendTime       *int64  `json:"dhcpend_time,omitempty"`
	DisplayName       *string `json:"display_name,omitempty"`
	Dot1XIdentity     *string `json:"1x_identity,omitempty"`
	EagerlyDiscovered *bool   `json:"eagerly_discovered"`
	Essid             *string `json:"essid,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalClientID            *string               `json:"external_client_id,omitempty"`
	Fingerprint                 ClientInfoFingerprint `json:"fingerprint"`
	FirstSeen                   *int64                `json:"first_seen,omitempty"`
	FixedApEnabled              *bool                 `json:"fixed_ap_enabled,omitempty"`
	FixedApMAC                  *string               `json:"fixed_ap_mac,omitempty"`
	FixedIP                     *string               `json:"fixed_ip,omitempty"`
	GracefulShutdownTriggeredAt *int64                `json:"graceful_shutdown_triggered_at,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDetails                        *ClientInfoGuestDetails `json:"guest_details,omitempty"`
	GwMac                               *string                 `json:"gw_mac,omitempty"`
	Hostname                            *string                 `json:"hostname,omitempty"`
	IP                                  *string                 `json:"ip,omitempty"`
	Id                                  string                  `json:"id,omitempty"`
	Idletime                            *int64                  `json:"idletime,omitempty"`
	Ipv4LeaseExpirationTimestampSeconds *int64                  `json:"ipv4_lease_expiration_timestamp_seconds,omitempty"`
	Ipv6Address                         []string                `json:"ipv6_address,omitempty"`
	IsAllowedInVisualProgramming        *bool                   `json:"is_allowed_in_visual_programming,omitempty"`
	IsGuest                             *bool                   `json:"is_guest,omitempty"`
	IsMlo                               *bool                   `json:"is_mlo,omitempty"`
	IsWired                             *bool                   `json:"is_wired,omitempty"`
	LastConnectionNetworkId             *string                 `json:"last_connection_network_id,omitempty"`
	LastConnectionNetworkName           *string                 `json:"last_connection_network_name,omitempty"`
	LastIP                              *string                 `json:"last_ip,omitempty"`
	LastIpv6                            []string                `json:"last_ipv6,omitempty"`
	LastRadio                           *string                 `json:"last_radio,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	LastRssi               *int64  `json:"last_rssi,omitempty"`
	LastSeen               *int64  `json:"last_seen,omitempty"`
	LastUplinkMac          *string `json:"last_uplink_mac,omitempty"`
	LastUplinkName         *string `json:"last_uplink_name,omitempty"`
	LastUplinkRemotePort   *int64  `json:"last_uplink_remote_port,omitempty"`
	LastUplinkRemoteUnitID *int64  `json:"last_uplink_remote_unit_id,omitempty"`
	LatestAssocTime        *int64  `json:"latest_assoc_time,omitempty"`
	LocalDNSRecord         *string `json:"local_dns_record,omitempty"`
	LocalDNSRecordEnabled  *bool   `json:"local_dns_record_enabled,omitempty"`
	Mac                    *string `json:"mac,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	Matter                 *ClientInfoMatter      `json:"matter,omitempty"`
	Mimo                   *string                `json:"mimo,omitempty"`
	MldMAC                 *string                `json:"mld_mac,omitempty"`
	MloDetails             []ClientInfoMloDetails `json:"mlo_details,omitempty"`
	ModelName              *string                `json:"model_name,omitempty"`
	Name                   *string                `json:"name,omitempty"`
	NetworkId              *string                `json:"network_id,omitempty"`
	NetworkMembersGroupIDs []string               `json:"network_members_group_ids,omitempty"`
	NetworkName            *string                `json:"network_name,omitempty"`
	Noise                  *int64                 `json:"noise,omitempty"`
	Note                   *string                `json:"note,omitempty"`
	Noted                  *bool                  `json:"noted,omitempty"`
	Oui                    *string                `json:"oui,omitempty"`
	PeerID                 *string                `json:"peer_id,omitempty"`
	PowersaveEnabled       *bool                  `json:"powersave_enabled,omitempty"`
	Radio                  *string                `json:"radio,omitempty"`
	RadioName              *string                `json:"radio_name,omitempty"`
	RadioProto             *string                `json:"radio_proto,omitempty"`
	RateImbalance          *int64                 `json:"rate_imbalance,omitempty"`
	RemoteIP               *string                `json:"remote_ip,omitempty"`
	RoamCount              *int64                 `json:"roam_count,omitempty"`
	Rssi                   *int64                 `json:"rssi,omitempty"`
	RxBytes                *int64                 `json:"rx_bytes,omitempty"`
	RxBytesR               *int64                 `json:"rx_bytes-r,omitempty"`
	RxPackets              *int64                 `json:"rx_packets,omitempty"`
	RxRate                 *int64                 `json:"rx_rate,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	SharedUsageBytes *float64 `json:"shared_usage_bytes,omitempty"`
	Signal           *int64   `json:"signal,omitempty"`
	SiteId           string   `json:"site_id,omitempty"`
	Status           *string  `json:"status,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	SupportWol   *bool    `json:"support_wol"`
	SwPort       *int64   `json:"sw_port,omitempty"`
	SwPortUnitID *int64   `json:"sw_port_unit_id,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	TokenID *string `json:"token_id,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	TrafficShares   *int64                     `json:"traffic_shares,omitempty"`
	TxBytes         *int64                     `json:"tx_bytes,omitempty"`
	TxBytesR        *int64                     `json:"tx_bytes-r,omitempty"`
	TxMcsIndex      *int64                     `json:"tx_mcs_index,omitempty"`
	TxPackets       *int64                     `json:"tx_packets,omitempty"`
	TxRate          *int64                     `json:"tx_rate,omitempty"`
	Type            *string                    `json:"type,omitempty"`
	UnifiDevice     *bool                      `json:"unifi_device,omitempty"`
	UnifiDeviceInfo *ClientInfoUnifiDeviceInfo `json:"unifi_device_info,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	UplinkConfident *bool `json:"uplink_confident"`
	// Only on UniFi Network 11.1.61 and later.
	UplinkID  *string `json:"uplink_id,omitempty"`
	UplinkMac *string `json:"uplink_mac,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	UplinkName *string `json:"uplink_name,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	UplinkTbrMAC *string `json:"uplink_tbr_mac,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	UplinkTbrName                 *string              `json:"uplink_tbr_name,omitempty"`
	UpsDevice                     *ClientInfoUpsDevice `json:"ups_device,omitempty"`
	Uptime                        *int64               `json:"uptime,omitempty"`
	UsageBytes                    *float64             `json:"usage_bytes,omitempty"`
	UseFixedip                    *bool                `json:"use_fixedip,omitempty"`
	UserId                        *string              `json:"user_id,omitempty"`
	UsergroupId                   *string              `json:"usergroup_id,omitempty"`
	VLAN                          *int64               `json:"vlan,omitempty"`
	VPNInterface                  *string              `json:"vpn_interface,omitempty"`
	VPNType                       *string              `json:"vpn_type,omitempty"`
	VirtualNetworkOverrideEnabled *bool                `json:"virtual_network_override_enabled,omitempty"`
	VirtualNetworkOverrideId      *string              `json:"virtual_network_override_id,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	WANUsageBytes           *float64 `json:"wan_usage_bytes,omitempty"`
	WifiExperienceAverage   *int64   `json:"wifi_experience_average,omitempty"`
	WifiExperienceScore     *int64   `json:"wifi_experience_score,omitempty"`
	WifiTxAttempts          *int64   `json:"wifi_tx_attempts,omitempty"`
	WifiTxRetriesPercentage *float64 `json:"wifi_tx_retries_percentage,omitempty"`
	WiredRateMbps           *int64   `json:"wired_rate_mbps,omitempty"`
	WlanconfId              *string  `json:"wlanconf_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfo) MarshalJSON() ([]byte, error) {
	type Alias ClientInfo
	src.ApMac = nonZero(src.ApMac)
	src.Authorized = nonZero(src.Authorized)
	src.Blocked = nonZero(src.Blocked)
	src.Bssid = nonZero(src.Bssid)
	src.ChannelWidth = nonZero(src.ChannelWidth)
	src.DisplayName = nonZero(src.DisplayName)
	src.Dot1XIdentity = nonZero(src.Dot1XIdentity)
	src.EagerlyDiscovered = orZero(src.EagerlyDiscovered)
	src.Essid = nonZero(src.Essid)
	src.ExternalClientID = nonZero(src.ExternalClientID)
	src.FixedApEnabled = nonZero(src.FixedApEnabled)
	src.FixedApMAC = nonZero(src.FixedApMAC)
	src.FixedIP = nonZero(src.FixedIP)
	src.GwMac = nonZero(src.GwMac)
	src.Hostname = nonZero(src.Hostname)
	src.IP = nonZero(src.IP)
	src.IsAllowedInVisualProgramming = nonZero(src.IsAllowedInVisualProgramming)
	src.IsGuest = nonZero(src.IsGuest)
	src.IsMlo = nonZero(src.IsMlo)
	src.IsWired = nonZero(src.IsWired)
	src.LastConnectionNetworkId = nonZero(src.LastConnectionNetworkId)
	src.LastConnectionNetworkName = nonZero(src.LastConnectionNetworkName)
	src.LastIP = nonZero(src.LastIP)
	src.LastRadio = nonZero(src.LastRadio)
	src.LastUplinkMac = nonZero(src.LastUplinkMac)
	src.LastUplinkName = nonZero(src.LastUplinkName)
	src.LocalDNSRecord = nonZero(src.LocalDNSRecord)
	src.LocalDNSRecordEnabled = nonZero(src.LocalDNSRecordEnabled)
	src.Mac = nonZero(src.Mac)
	src.Mimo = nonZero(src.Mimo)
	src.MldMAC = nonZero(src.MldMAC)
	src.ModelName = nonZero(src.ModelName)
	src.Name = nonZero(src.Name)
	src.NetworkId = nonZero(src.NetworkId)
	src.NetworkName = nonZero(src.NetworkName)
	src.Note = nonZero(src.Note)
	src.Noted = nonZero(src.Noted)
	src.Oui = nonZero(src.Oui)
	src.PeerID = nonZero(src.PeerID)
	src.PowersaveEnabled = nonZero(src.PowersaveEnabled)
	src.Radio = nonZero(src.Radio)
	src.RadioName = nonZero(src.RadioName)
	src.RadioProto = nonZero(src.RadioProto)
	src.RemoteIP = nonZero(src.RemoteIP)
	src.SharedUsageBytes = nonZero(src.SharedUsageBytes)
	src.Status = nonZero(src.Status)
	src.SupportWol = orZero(src.SupportWol)
	src.TokenID = nonZero(src.TokenID)
	src.Type = nonZero(src.Type)
	src.UnifiDevice = nonZero(src.UnifiDevice)
	src.UplinkConfident = orZero(src.UplinkConfident)
	src.UplinkID = nonZero(src.UplinkID)
	src.UplinkMac = nonZero(src.UplinkMac)
	src.UplinkName = nonZero(src.UplinkName)
	src.UplinkTbrMAC = nonZero(src.UplinkTbrMAC)
	src.UplinkTbrName = nonZero(src.UplinkTbrName)
	src.UsageBytes = nonZero(src.UsageBytes)
	src.UseFixedip = nonZero(src.UseFixedip)
	src.UserId = nonZero(src.UserId)
	src.UsergroupId = nonZero(src.UsergroupId)
	src.VPNInterface = nonZero(src.VPNInterface)
	src.VPNType = nonZero(src.VPNType)
	src.VirtualNetworkOverrideEnabled = nonZero(src.VirtualNetworkOverrideEnabled)
	src.VirtualNetworkOverrideId = nonZero(src.VirtualNetworkOverrideId)
	src.WANUsageBytes = nonZero(src.WANUsageBytes)
	src.WifiTxRetriesPercentage = nonZero(src.WifiTxRetriesPercentage)
	src.WlanconfId = nonZero(src.WlanconfId)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfo")
	}
	type Alias ClientInfo
	aux := &struct {
		Anomalies                           *types.Number `json:"anomalies"`
		AssocTime                           *types.Number `json:"assoc_time"`
		AverageRssi                         *types.Number `json:"average_rssi"`
		Ccq                                 *types.Number `json:"ccq"`
		Channel                             *types.Number `json:"channel"`
		DeviceTypeID                        *types.Number `json:"device_type_id"`
		DhcpendTime                         *types.Number `json:"dhcpend_time"`
		FirstSeen                           *types.Number `json:"first_seen"`
		GracefulShutdownTriggeredAt         *types.Number `json:"graceful_shutdown_triggered_at"`
		Idletime                            *types.Number `json:"idletime"`
		Ipv4LeaseExpirationTimestampSeconds *types.Number `json:"ipv4_lease_expiration_timestamp_seconds"`
		LastRssi                            *types.Number `json:"last_rssi"`
		LastSeen                            *types.Number `json:"last_seen"`
		LastUplinkRemotePort                *types.Number `json:"last_uplink_remote_port"`
		LastUplinkRemoteUnitID              *types.Number `json:"last_uplink_remote_unit_id"`
		LatestAssocTime                     *types.Number `json:"latest_assoc_time"`
		Noise                               *types.Number `json:"noise"`
		RateImbalance                       *types.Number `json:"rate_imbalance"`
		RoamCount                           *types.Number `json:"roam_count"`
		Rssi                                *types.Number `json:"rssi"`
		RxBytes                             *types.Number `json:"rx_bytes"`
		RxBytesR                            *types.Number `json:"rx_bytes-r"`
		RxPackets                           *types.Number `json:"rx_packets"`
		RxRate                              *types.Number `json:"rx_rate"`
		SharedUsageBytes                    *types.Number `json:"shared_usage_bytes"`
		Signal                              *types.Number `json:"signal"`
		SwPort                              *types.Number `json:"sw_port"`
		SwPortUnitID                        *types.Number `json:"sw_port_unit_id"`
		TrafficShares                       *types.Number `json:"traffic_shares"`
		TxBytes                             *types.Number `json:"tx_bytes"`
		TxBytesR                            *types.Number `json:"tx_bytes-r"`
		TxMcsIndex                          *types.Number `json:"tx_mcs_index"`
		TxPackets                           *types.Number `json:"tx_packets"`
		TxRate                              *types.Number `json:"tx_rate"`
		Uptime                              *types.Number `json:"uptime"`
		UsageBytes                          *types.Number `json:"usage_bytes"`
		VLAN                                *types.Number `json:"vlan"`
		WANUsageBytes                       *types.Number `json:"wan_usage_bytes"`
		WifiExperienceAverage               *types.Number `json:"wifi_experience_average"`
		WifiExperienceScore                 *types.Number `json:"wifi_experience_score"`
		WifiTxAttempts                      *types.Number `json:"wifi_tx_attempts"`
		WifiTxRetriesPercentage             *types.Number `json:"wifi_tx_retries_percentage"`
		WiredRateMbps                       *types.Number `json:"wired_rate_mbps"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Anomalies != nil {
		if val, err := aux.Anomalies.Int64(); err == nil {
			dst.Anomalies = &val
		} else if string(*aux.Anomalies) == "" {
			dst.Anomalies = new(int64)
		}
	}
	if aux.AssocTime != nil {
		if val, err := aux.AssocTime.Int64(); err == nil {
			dst.AssocTime = &val
		} else if string(*aux.AssocTime) == "" {
			dst.AssocTime = new(int64)
		}
	}
	if aux.AverageRssi != nil {
		if val, err := aux.AverageRssi.Int64(); err == nil {
			dst.AverageRssi = &val
		} else if string(*aux.AverageRssi) == "" {
			dst.AverageRssi = new(int64)
		}
	}
	if aux.Ccq != nil {
		if val, err := aux.Ccq.Int64(); err == nil {
			dst.Ccq = &val
		} else if string(*aux.Ccq) == "" {
			dst.Ccq = new(int64)
		}
	}
	if aux.Channel != nil {
		if val, err := aux.Channel.Int64(); err == nil {
			dst.Channel = &val
		} else if string(*aux.Channel) == "" {
			dst.Channel = new(int64)
		}
	}
	if aux.DeviceTypeID != nil {
		if val, err := aux.DeviceTypeID.Int64(); err == nil {
			dst.DeviceTypeID = &val
		} else if string(*aux.DeviceTypeID) == "" {
			dst.DeviceTypeID = new(int64)
		}
	}
	if aux.DhcpendTime != nil {
		if val, err := aux.DhcpendTime.Int64(); err == nil {
			dst.DhcpendTime = &val
		} else if string(*aux.DhcpendTime) == "" {
			dst.DhcpendTime = new(int64)
		}
	}
	if aux.FirstSeen != nil {
		if val, err := aux.FirstSeen.Int64(); err == nil {
			dst.FirstSeen = &val
		} else if string(*aux.FirstSeen) == "" {
			dst.FirstSeen = new(int64)
		}
	}
	if aux.GracefulShutdownTriggeredAt != nil {
		if val, err := aux.GracefulShutdownTriggeredAt.Int64(); err == nil {
			dst.GracefulShutdownTriggeredAt = &val
		} else if string(*aux.GracefulShutdownTriggeredAt) == "" {
			dst.GracefulShutdownTriggeredAt = new(int64)
		}
	}
	if aux.Idletime != nil {
		if val, err := aux.Idletime.Int64(); err == nil {
			dst.Idletime = &val
		} else if string(*aux.Idletime) == "" {
			dst.Idletime = new(int64)
		}
	}
	if aux.Ipv4LeaseExpirationTimestampSeconds != nil {
		if val, err := aux.Ipv4LeaseExpirationTimestampSeconds.Int64(); err == nil {
			dst.Ipv4LeaseExpirationTimestampSeconds = &val
		} else if string(*aux.Ipv4LeaseExpirationTimestampSeconds) == "" {
			dst.Ipv4LeaseExpirationTimestampSeconds = new(int64)
		}
	}
	if aux.LastRssi != nil {
		if val, err := aux.LastRssi.Int64(); err == nil {
			dst.LastRssi = &val
		} else if string(*aux.LastRssi) == "" {
			dst.LastRssi = new(int64)
		}
	}
	if aux.LastSeen != nil {
		if val, err := aux.LastSeen.Int64(); err == nil {
			dst.LastSeen = &val
		} else if string(*aux.LastSeen) == "" {
			dst.LastSeen = new(int64)
		}
	}
	if aux.LastUplinkRemotePort != nil {
		if val, err := aux.LastUplinkRemotePort.Int64(); err == nil {
			dst.LastUplinkRemotePort = &val
		} else if string(*aux.LastUplinkRemotePort) == "" {
			dst.LastUplinkRemotePort = new(int64)
		}
	}
	if aux.LastUplinkRemoteUnitID != nil {
		if val, err := aux.LastUplinkRemoteUnitID.Int64(); err == nil {
			dst.LastUplinkRemoteUnitID = &val
		} else if string(*aux.LastUplinkRemoteUnitID) == "" {
			dst.LastUplinkRemoteUnitID = new(int64)
		}
	}
	if aux.LatestAssocTime != nil {
		if val, err := aux.LatestAssocTime.Int64(); err == nil {
			dst.LatestAssocTime = &val
		} else if string(*aux.LatestAssocTime) == "" {
			dst.LatestAssocTime = new(int64)
		}
	}
	if aux.Noise != nil {
		if val, err := aux.Noise.Int64(); err == nil {
			dst.Noise = &val
		} else if string(*aux.Noise) == "" {
			dst.Noise = new(int64)
		}
	}
	if aux.RateImbalance != nil {
		if val, err := aux.RateImbalance.Int64(); err == nil {
			dst.RateImbalance = &val
		} else if string(*aux.RateImbalance) == "" {
			dst.RateImbalance = new(int64)
		}
	}
	if aux.RoamCount != nil {
		if val, err := aux.RoamCount.Int64(); err == nil {
			dst.RoamCount = &val
		} else if string(*aux.RoamCount) == "" {
			dst.RoamCount = new(int64)
		}
	}
	if aux.Rssi != nil {
		if val, err := aux.Rssi.Int64(); err == nil {
			dst.Rssi = &val
		} else if string(*aux.Rssi) == "" {
			dst.Rssi = new(int64)
		}
	}
	if aux.RxBytes != nil {
		if val, err := aux.RxBytes.Int64(); err == nil {
			dst.RxBytes = &val
		} else if string(*aux.RxBytes) == "" {
			dst.RxBytes = new(int64)
		}
	}
	if aux.RxBytesR != nil {
		if val, err := aux.RxBytesR.Int64(); err == nil {
			dst.RxBytesR = &val
		} else if string(*aux.RxBytesR) == "" {
			dst.RxBytesR = new(int64)
		}
	}
	if aux.RxPackets != nil {
		if val, err := aux.RxPackets.Int64(); err == nil {
			dst.RxPackets = &val
		} else if string(*aux.RxPackets) == "" {
			dst.RxPackets = new(int64)
		}
	}
	if aux.RxRate != nil {
		if val, err := aux.RxRate.Int64(); err == nil {
			dst.RxRate = &val
		} else if string(*aux.RxRate) == "" {
			dst.RxRate = new(int64)
		}
	}
	if aux.SharedUsageBytes != nil {
		if val, err := aux.SharedUsageBytes.Float64(); err == nil {
			dst.SharedUsageBytes = &val
		} else if string(*aux.SharedUsageBytes) == "" {
			dst.SharedUsageBytes = new(float64)
		}
	}
	if aux.Signal != nil {
		if val, err := aux.Signal.Int64(); err == nil {
			dst.Signal = &val
		} else if string(*aux.Signal) == "" {
			dst.Signal = new(int64)
		}
	}
	if aux.SwPort != nil {
		if val, err := aux.SwPort.Int64(); err == nil {
			dst.SwPort = &val
		} else if string(*aux.SwPort) == "" {
			dst.SwPort = new(int64)
		}
	}
	if aux.SwPortUnitID != nil {
		if val, err := aux.SwPortUnitID.Int64(); err == nil {
			dst.SwPortUnitID = &val
		} else if string(*aux.SwPortUnitID) == "" {
			dst.SwPortUnitID = new(int64)
		}
	}
	if aux.TrafficShares != nil {
		if val, err := aux.TrafficShares.Int64(); err == nil {
			dst.TrafficShares = &val
		} else if string(*aux.TrafficShares) == "" {
			dst.TrafficShares = new(int64)
		}
	}
	if aux.TxBytes != nil {
		if val, err := aux.TxBytes.Int64(); err == nil {
			dst.TxBytes = &val
		} else if string(*aux.TxBytes) == "" {
			dst.TxBytes = new(int64)
		}
	}
	if aux.TxBytesR != nil {
		if val, err := aux.TxBytesR.Int64(); err == nil {
			dst.TxBytesR = &val
		} else if string(*aux.TxBytesR) == "" {
			dst.TxBytesR = new(int64)
		}
	}
	if aux.TxMcsIndex != nil {
		if val, err := aux.TxMcsIndex.Int64(); err == nil {
			dst.TxMcsIndex = &val
		} else if string(*aux.TxMcsIndex) == "" {
			dst.TxMcsIndex = new(int64)
		}
	}
	if aux.TxPackets != nil {
		if val, err := aux.TxPackets.Int64(); err == nil {
			dst.TxPackets = &val
		} else if string(*aux.TxPackets) == "" {
			dst.TxPackets = new(int64)
		}
	}
	if aux.TxRate != nil {
		if val, err := aux.TxRate.Int64(); err == nil {
			dst.TxRate = &val
		} else if string(*aux.TxRate) == "" {
			dst.TxRate = new(int64)
		}
	}
	if aux.Uptime != nil {
		if val, err := aux.Uptime.Int64(); err == nil {
			dst.Uptime = &val
		} else if string(*aux.Uptime) == "" {
			dst.Uptime = new(int64)
		}
	}
	if aux.UsageBytes != nil {
		if val, err := aux.UsageBytes.Float64(); err == nil {
			dst.UsageBytes = &val
		} else if string(*aux.UsageBytes) == "" {
			dst.UsageBytes = new(float64)
		}
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			dst.VLAN = new(int64)
		}
	}
	if aux.WANUsageBytes != nil {
		if val, err := aux.WANUsageBytes.Float64(); err == nil {
			dst.WANUsageBytes = &val
		} else if string(*aux.WANUsageBytes) == "" {
			dst.WANUsageBytes = new(float64)
		}
	}
	if aux.WifiExperienceAverage != nil {
		if val, err := aux.WifiExperienceAverage.Int64(); err == nil {
			dst.WifiExperienceAverage = &val
		} else if string(*aux.WifiExperienceAverage) == "" {
			dst.WifiExperienceAverage = new(int64)
		}
	}
	if aux.WifiExperienceScore != nil {
		if val, err := aux.WifiExperienceScore.Int64(); err == nil {
			dst.WifiExperienceScore = &val
		} else if string(*aux.WifiExperienceScore) == "" {
			dst.WifiExperienceScore = new(int64)
		}
	}
	if aux.WifiTxAttempts != nil {
		if val, err := aux.WifiTxAttempts.Int64(); err == nil {
			dst.WifiTxAttempts = &val
		} else if string(*aux.WifiTxAttempts) == "" {
			dst.WifiTxAttempts = new(int64)
		}
	}
	if aux.WifiTxRetriesPercentage != nil {
		if val, err := aux.WifiTxRetriesPercentage.Float64(); err == nil {
			dst.WifiTxRetriesPercentage = &val
		} else if string(*aux.WifiTxRetriesPercentage) == "" {
			dst.WifiTxRetriesPercentage = new(float64)
		}
	}
	if aux.WiredRateMbps != nil {
		if val, err := aux.WiredRateMbps.Int64(); err == nil {
			dst.WiredRateMbps = &val
		} else if string(*aux.WiredRateMbps) == "" {
			dst.WiredRateMbps = new(int64)
		}
	}

	return nil
}

type ClientInfoAiIcon struct {
	Assets       []ClientInfoAssets `json:"assets,omitempty"`
	IconID       *string            `json:"icon_id,omitempty"`
	Manufacturer *string            `json:"manufacturer,omitempty"`
	Model        *string            `json:"model,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoAiIcon) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoAiIcon
	src.IconID = nonZero(src.IconID)
	src.Manufacturer = nonZero(src.Manufacturer)
	src.Model = nonZero(src.Model)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoAiIcon) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoAiIcon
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

type ClientInfoAssets struct {
	Height *int64  `json:"height,omitempty"`
	Url    *string `json:"url,omitempty"` // .{0,512}
	Width  *int64  `json:"width,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoAssets) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoAssets
	src.Url = nonZero(src.Url)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoAssets) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfoAssets")
	}
	type Alias ClientInfoAssets
	aux := &struct {
		Height *types.Number `json:"height"`
		Width  *types.Number `json:"width"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Height != nil {
		if val, err := aux.Height.Int64(); err == nil {
			dst.Height = &val
		} else if string(*aux.Height) == "" {
			dst.Height = new(int64)
		}
	}
	if aux.Width != nil {
		if val, err := aux.Width.Int64(); err == nil {
			dst.Width = &val
		} else if string(*aux.Width) == "" {
			dst.Width = new(int64)
		}
	}

	return nil
}

type ClientInfoAssignedUser struct {
	AvatarUrl *string `json:"avatar_url,omitempty"`
	Name      *string `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoAssignedUser) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoAssignedUser
	src.AvatarUrl = nonZero(src.AvatarUrl)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoAssignedUser) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoAssignedUser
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

type ClientInfoBasicInfo struct {
	HardwareVersion       *int64  `json:"hardware_version,omitempty"`
	HardwareVersionString *string `json:"hardware_version_string,omitempty"`
	NodeLabel             *string `json:"node_label,omitempty"`
	ProductID             *int64  `json:"product_id,omitempty"`
	ProductName           *string `json:"product_name,omitempty"`
	SerialNumber          *string `json:"serial_number,omitempty"`
	SoftwareVersion       *int64  `json:"software_version,omitempty"`
	SoftwareVersionString *string `json:"software_version_string,omitempty"`
	UniqueID              *string `json:"unique_id,omitempty"`
	VendorID              *int64  `json:"vendor_id,omitempty"`
	VendorName            *string `json:"vendor_name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoBasicInfo) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoBasicInfo
	src.HardwareVersionString = nonZero(src.HardwareVersionString)
	src.NodeLabel = nonZero(src.NodeLabel)
	src.ProductName = nonZero(src.ProductName)
	src.SerialNumber = nonZero(src.SerialNumber)
	src.SoftwareVersionString = nonZero(src.SoftwareVersionString)
	src.UniqueID = nonZero(src.UniqueID)
	src.VendorName = nonZero(src.VendorName)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoBasicInfo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoBasicInfo
	aux := &struct {
		HardwareVersion *types.Number `json:"hardware_version"`
		ProductID       *types.Number `json:"product_id"`
		SoftwareVersion *types.Number `json:"software_version"`
		VendorID        *types.Number `json:"vendor_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.HardwareVersion != nil {
		if val, err := aux.HardwareVersion.Int64(); err == nil {
			dst.HardwareVersion = &val
		} else if string(*aux.HardwareVersion) == "" {
			dst.HardwareVersion = new(int64)
		}
	}
	if aux.ProductID != nil {
		if val, err := aux.ProductID.Int64(); err == nil {
			dst.ProductID = &val
		} else if string(*aux.ProductID) == "" {
			dst.ProductID = new(int64)
		}
	}
	if aux.SoftwareVersion != nil {
		if val, err := aux.SoftwareVersion.Int64(); err == nil {
			dst.SoftwareVersion = &val
		} else if string(*aux.SoftwareVersion) == "" {
			dst.SoftwareVersion = new(int64)
		}
	}
	if aux.VendorID != nil {
		if val, err := aux.VendorID.Int64(); err == nil {
			dst.VendorID = &val
		} else if string(*aux.VendorID) == "" {
			dst.VendorID = new(int64)
		}
	}

	return nil
}

type ClientInfoBattery struct {
	ChargeLevel      *string `json:"charge_level,omitempty"`
	PercentRemaining *int64  `json:"percent_remaining,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoBattery) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoBattery
	src.ChargeLevel = nonZero(src.ChargeLevel)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoBattery) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoBattery
	aux := &struct {
		PercentRemaining *types.Number `json:"percent_remaining"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.PercentRemaining != nil {
		if val, err := aux.PercentRemaining.Int64(); err == nil {
			dst.PercentRemaining = &val
		} else if string(*aux.PercentRemaining) == "" {
			dst.PercentRemaining = new(int64)
		}
	}

	return nil
}

type ClientInfoDetailedStates struct {
	UplinkNearPowerLimit *bool `json:"uplink_near_power_limit,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoDetailedStates) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoDetailedStates
	src.UplinkNearPowerLimit = nonZero(src.UplinkNearPowerLimit)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoDetailedStates) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoDetailedStates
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

type ClientInfoDeviceSupervisor struct {
	ConsecutiveFailures        *int64                   `json:"consecutive_failures,omitempty"`
	ControlMode                *string                  `json:"control_mode,omitempty"`
	LastActionTimestamp        *int64                   `json:"last_action_timestamp,omitempty"`
	LastCheckTimestamp         *int64                   `json:"last_check_timestamp,omitempty"`
	NextAllowedActionTimestamp *int64                   `json:"next_allowed_action_timestamp,omitempty"`
	PowerSources               []ClientInfoPowerSources `json:"power_sources,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoDeviceSupervisor) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoDeviceSupervisor
	src.ControlMode = nonZero(src.ControlMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoDeviceSupervisor) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoDeviceSupervisor
	aux := &struct {
		ConsecutiveFailures        *types.Number `json:"consecutive_failures"`
		LastActionTimestamp        *types.Number `json:"last_action_timestamp"`
		LastCheckTimestamp         *types.Number `json:"last_check_timestamp"`
		NextAllowedActionTimestamp *types.Number `json:"next_allowed_action_timestamp"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ConsecutiveFailures != nil {
		if val, err := aux.ConsecutiveFailures.Int64(); err == nil {
			dst.ConsecutiveFailures = &val
		} else if string(*aux.ConsecutiveFailures) == "" {
			dst.ConsecutiveFailures = new(int64)
		}
	}
	if aux.LastActionTimestamp != nil {
		if val, err := aux.LastActionTimestamp.Int64(); err == nil {
			dst.LastActionTimestamp = &val
		} else if string(*aux.LastActionTimestamp) == "" {
			dst.LastActionTimestamp = new(int64)
		}
	}
	if aux.LastCheckTimestamp != nil {
		if val, err := aux.LastCheckTimestamp.Int64(); err == nil {
			dst.LastCheckTimestamp = &val
		} else if string(*aux.LastCheckTimestamp) == "" {
			dst.LastCheckTimestamp = new(int64)
		}
	}
	if aux.NextAllowedActionTimestamp != nil {
		if val, err := aux.NextAllowedActionTimestamp.Int64(); err == nil {
			dst.NextAllowedActionTimestamp = &val
		} else if string(*aux.NextAllowedActionTimestamp) == "" {
			dst.NextAllowedActionTimestamp = new(int64)
		}
	}

	return nil
}

type ClientInfoEndpoints struct {
	Battery        *ClientInfoBattery `json:"battery,omitempty"`
	Clusters       []string           `json:"clusters,omitempty"`
	DeviceTypeName *string            `json:"device_type_name,omitempty"`
	EndpointID     *int64             `json:"endpoint_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoEndpoints) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoEndpoints
	src.DeviceTypeName = nonZero(src.DeviceTypeName)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoEndpoints) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfoEndpoints")
	}
	type Alias ClientInfoEndpoints
	aux := &struct {
		EndpointID *types.Number `json:"endpoint_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.EndpointID != nil {
		if val, err := aux.EndpointID.Int64(); err == nil {
			dst.EndpointID = &val
		} else if string(*aux.EndpointID) == "" {
			dst.EndpointID = new(int64)
		}
	}

	return nil
}

type ClientInfoFabrics struct {
	Label      *string `json:"label,omitempty"`
	VendorID   *int64  `json:"vendor_id,omitempty"`
	VendorName *string `json:"vendor_name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoFabrics) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoFabrics
	src.Label = nonZero(src.Label)
	src.VendorName = nonZero(src.VendorName)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoFabrics) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfoFabrics")
	}
	type Alias ClientInfoFabrics
	aux := &struct {
		VendorID *types.Number `json:"vendor_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.VendorID != nil {
		if val, err := aux.VendorID.Int64(); err == nil {
			dst.VendorID = &val
		} else if string(*aux.VendorID) == "" {
			dst.VendorID = new(int64)
		}
	}

	return nil
}

type ClientInfoFingerprint struct {
	ComputedDevId  *int64 `json:"computed_dev_id,omitempty"`
	ComputedEngine *int64 `json:"computed_engine,omitempty"`
	Confidence     *int64 `json:"confidence,omitempty"`
	DevCat         *int64 `json:"dev_cat,omitempty"`
	DevFamily      *int64 `json:"dev_family,omitempty"`
	DevId          *int64 `json:"dev_id,omitempty"`
	DevIdOverride  *int64 `json:"dev_id_override,omitempty"`
	DevVendor      *int64 `json:"dev_vendor,omitempty"`
	HasOverride    *bool  `json:"has_override,omitempty"`
	OsClass        *int64 `json:"os_class,omitempty"`
	OsName         *int64 `json:"os_name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoFingerprint) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoFingerprint
	src.HasOverride = nonZero(src.HasOverride)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoFingerprint) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoFingerprint
	aux := &struct {
		ComputedDevId  *types.Number `json:"computed_dev_id"`
		ComputedEngine *types.Number `json:"computed_engine"`
		Confidence     *types.Number `json:"confidence"`
		DevCat         *types.Number `json:"dev_cat"`
		DevFamily      *types.Number `json:"dev_family"`
		DevId          *types.Number `json:"dev_id"`
		DevIdOverride  *types.Number `json:"dev_id_override"`
		DevVendor      *types.Number `json:"dev_vendor"`
		OsClass        *types.Number `json:"os_class"`
		OsName         *types.Number `json:"os_name"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ComputedDevId != nil {
		if val, err := aux.ComputedDevId.Int64(); err == nil {
			dst.ComputedDevId = &val
		} else if string(*aux.ComputedDevId) == "" {
			dst.ComputedDevId = new(int64)
		}
	}
	if aux.ComputedEngine != nil {
		if val, err := aux.ComputedEngine.Int64(); err == nil {
			dst.ComputedEngine = &val
		} else if string(*aux.ComputedEngine) == "" {
			dst.ComputedEngine = new(int64)
		}
	}
	if aux.Confidence != nil {
		if val, err := aux.Confidence.Int64(); err == nil {
			dst.Confidence = &val
		} else if string(*aux.Confidence) == "" {
			dst.Confidence = new(int64)
		}
	}
	if aux.DevCat != nil {
		if val, err := aux.DevCat.Int64(); err == nil {
			dst.DevCat = &val
		} else if string(*aux.DevCat) == "" {
			dst.DevCat = new(int64)
		}
	}
	if aux.DevFamily != nil {
		if val, err := aux.DevFamily.Int64(); err == nil {
			dst.DevFamily = &val
		} else if string(*aux.DevFamily) == "" {
			dst.DevFamily = new(int64)
		}
	}
	if aux.DevId != nil {
		if val, err := aux.DevId.Int64(); err == nil {
			dst.DevId = &val
		} else if string(*aux.DevId) == "" {
			dst.DevId = new(int64)
		}
	}
	if aux.DevIdOverride != nil {
		if val, err := aux.DevIdOverride.Int64(); err == nil {
			dst.DevIdOverride = &val
		} else if string(*aux.DevIdOverride) == "" {
			dst.DevIdOverride = new(int64)
		}
	}
	if aux.DevVendor != nil {
		if val, err := aux.DevVendor.Int64(); err == nil {
			dst.DevVendor = &val
		} else if string(*aux.DevVendor) == "" {
			dst.DevVendor = new(int64)
		}
	}
	if aux.OsClass != nil {
		if val, err := aux.OsClass.Int64(); err == nil {
			dst.OsClass = &val
		} else if string(*aux.OsClass) == "" {
			dst.OsClass = new(int64)
		}
	}
	if aux.OsName != nil {
		if val, err := aux.OsName.Int64(); err == nil {
			dst.OsName = &val
		} else if string(*aux.OsName) == "" {
			dst.OsName = new(int64)
		}
	}

	return nil
}

type ClientInfoGuestDetails struct {
	CustomFields         map[string]string               `json:"custom_fields,omitempty"`
	Email                *string                         `json:"email,omitempty"`
	FirstName            *string                         `json:"first_name,omitempty"`
	LastName             *string                         `json:"last_name,omitempty"`
	PersonalWifiPassword *ClientInfoPersonalWifiPassword `json:"personal_wifi_password,omitempty"`
	RoomNumber           *string                         `json:"room_number,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoGuestDetails) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoGuestDetails
	src.Email = nonZero(src.Email)
	src.FirstName = nonZero(src.FirstName)
	src.LastName = nonZero(src.LastName)
	src.RoomNumber = nonZero(src.RoomNumber)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoGuestDetails) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoGuestDetails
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

type ClientInfoMatter struct {
	BasicInfo  *ClientInfoBasicInfo  `json:"basic_info,omitempty"`
	Connection *string               `json:"connection,omitempty"`
	DeviceName *string               `json:"device_name,omitempty"`
	Endpoints  []ClientInfoEndpoints `json:"endpoints,omitempty"`
	Fabrics    []ClientInfoFabrics   `json:"fabrics,omitempty"`
	NodeID     *int64                `json:"node_id,omitempty"`
	Status     *string               `json:"status,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoMatter) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoMatter
	src.Connection = nonZero(src.Connection)
	src.DeviceName = nonZero(src.DeviceName)
	src.Status = nonZero(src.Status)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoMatter) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoMatter
	aux := &struct {
		NodeID *types.Number `json:"node_id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.NodeID != nil {
		if val, err := aux.NodeID.Int64(); err == nil {
			dst.NodeID = &val
		} else if string(*aux.NodeID) == "" {
			dst.NodeID = new(int64)
		}
	}

	return nil
}

type ClientInfoMloDetails struct {
	Channel       *int64  `json:"channel,omitempty"`
	ChannelWidth  *string `json:"channel_width,omitempty"`
	MAC           *string `json:"mac,omitempty"`
	Mimo          *string `json:"mimo,omitempty"`
	Noise         *int64  `json:"noise,omitempty"`
	Radio         *string `json:"radio,omitempty"`
	RadioName     *string `json:"radio_name,omitempty"`
	RadioProto    *string `json:"radio_proto,omitempty"`
	RateImbalance *int64  `json:"rate_imbalance,omitempty"`
	Rssi          *int64  `json:"rssi,omitempty"`
	RxBytes       *int64  `json:"rx_bytes,omitempty"`
	RxBytesR      *int64  `json:"rx_bytes-r,omitempty"`
	RxPackets     *int64  `json:"rx_packets,omitempty"`
	RxRate        *int64  `json:"rx_rate,omitempty"`
	Signal        *int64  `json:"signal,omitempty"`
	TxBytes       *int64  `json:"tx_bytes,omitempty"`
	TxBytesR      *int64  `json:"tx_bytes-r,omitempty"`
	TxMcsIndex    *int64  `json:"tx_mcs_index,omitempty"`
	TxPackets     *int64  `json:"tx_packets,omitempty"`
	TxRate        *int64  `json:"tx_rate,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoMloDetails) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoMloDetails
	src.ChannelWidth = nonZero(src.ChannelWidth)
	src.MAC = nonZero(src.MAC)
	src.Mimo = nonZero(src.Mimo)
	src.Radio = nonZero(src.Radio)
	src.RadioName = nonZero(src.RadioName)
	src.RadioProto = nonZero(src.RadioProto)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoMloDetails) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfoMloDetails")
	}
	type Alias ClientInfoMloDetails
	aux := &struct {
		Channel       *types.Number `json:"channel"`
		Noise         *types.Number `json:"noise"`
		RateImbalance *types.Number `json:"rate_imbalance"`
		Rssi          *types.Number `json:"rssi"`
		RxBytes       *types.Number `json:"rx_bytes"`
		RxBytesR      *types.Number `json:"rx_bytes-r"`
		RxPackets     *types.Number `json:"rx_packets"`
		RxRate        *types.Number `json:"rx_rate"`
		Signal        *types.Number `json:"signal"`
		TxBytes       *types.Number `json:"tx_bytes"`
		TxBytesR      *types.Number `json:"tx_bytes-r"`
		TxMcsIndex    *types.Number `json:"tx_mcs_index"`
		TxPackets     *types.Number `json:"tx_packets"`
		TxRate        *types.Number `json:"tx_rate"`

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
	if aux.Noise != nil {
		if val, err := aux.Noise.Int64(); err == nil {
			dst.Noise = &val
		} else if string(*aux.Noise) == "" {
			dst.Noise = new(int64)
		}
	}
	if aux.RateImbalance != nil {
		if val, err := aux.RateImbalance.Int64(); err == nil {
			dst.RateImbalance = &val
		} else if string(*aux.RateImbalance) == "" {
			dst.RateImbalance = new(int64)
		}
	}
	if aux.Rssi != nil {
		if val, err := aux.Rssi.Int64(); err == nil {
			dst.Rssi = &val
		} else if string(*aux.Rssi) == "" {
			dst.Rssi = new(int64)
		}
	}
	if aux.RxBytes != nil {
		if val, err := aux.RxBytes.Int64(); err == nil {
			dst.RxBytes = &val
		} else if string(*aux.RxBytes) == "" {
			dst.RxBytes = new(int64)
		}
	}
	if aux.RxBytesR != nil {
		if val, err := aux.RxBytesR.Int64(); err == nil {
			dst.RxBytesR = &val
		} else if string(*aux.RxBytesR) == "" {
			dst.RxBytesR = new(int64)
		}
	}
	if aux.RxPackets != nil {
		if val, err := aux.RxPackets.Int64(); err == nil {
			dst.RxPackets = &val
		} else if string(*aux.RxPackets) == "" {
			dst.RxPackets = new(int64)
		}
	}
	if aux.RxRate != nil {
		if val, err := aux.RxRate.Int64(); err == nil {
			dst.RxRate = &val
		} else if string(*aux.RxRate) == "" {
			dst.RxRate = new(int64)
		}
	}
	if aux.Signal != nil {
		if val, err := aux.Signal.Int64(); err == nil {
			dst.Signal = &val
		} else if string(*aux.Signal) == "" {
			dst.Signal = new(int64)
		}
	}
	if aux.TxBytes != nil {
		if val, err := aux.TxBytes.Int64(); err == nil {
			dst.TxBytes = &val
		} else if string(*aux.TxBytes) == "" {
			dst.TxBytes = new(int64)
		}
	}
	if aux.TxBytesR != nil {
		if val, err := aux.TxBytesR.Int64(); err == nil {
			dst.TxBytesR = &val
		} else if string(*aux.TxBytesR) == "" {
			dst.TxBytesR = new(int64)
		}
	}
	if aux.TxMcsIndex != nil {
		if val, err := aux.TxMcsIndex.Int64(); err == nil {
			dst.TxMcsIndex = &val
		} else if string(*aux.TxMcsIndex) == "" {
			dst.TxMcsIndex = new(int64)
		}
	}
	if aux.TxPackets != nil {
		if val, err := aux.TxPackets.Int64(); err == nil {
			dst.TxPackets = &val
		} else if string(*aux.TxPackets) == "" {
			dst.TxPackets = new(int64)
		}
	}
	if aux.TxRate != nil {
		if val, err := aux.TxRate.Int64(); err == nil {
			dst.TxRate = &val
		} else if string(*aux.TxRate) == "" {
			dst.TxRate = new(int64)
		}
	}

	return nil
}

type ClientInfoPersonalWifiPassword struct {
	ChosenByGuest *bool   `json:"chosen_by_guest"`
	Password      *string `json:"password,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoPersonalWifiPassword) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoPersonalWifiPassword
	src.ChosenByGuest = orZero(src.ChosenByGuest)
	src.Password = nonZero(src.Password)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoPersonalWifiPassword) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoPersonalWifiPassword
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

type ClientInfoPowerSources struct {
	ClientPsuIndex   *int64  `json:"client_psu_index,omitempty"`
	PowerSourceIndex *int64  `json:"power_source_index,omitempty"`
	PowerSourceMAC   *string `json:"power_source_mac,omitempty"`
	PowerSourceType  *string `json:"power_source_type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoPowerSources) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoPowerSources
	src.PowerSourceMAC = nonZero(src.PowerSourceMAC)
	src.PowerSourceType = nonZero(src.PowerSourceType)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoPowerSources) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientInfoPowerSources")
	}
	type Alias ClientInfoPowerSources
	aux := &struct {
		ClientPsuIndex   *types.Number `json:"client_psu_index"`
		PowerSourceIndex *types.Number `json:"power_source_index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ClientPsuIndex != nil {
		if val, err := aux.ClientPsuIndex.Int64(); err == nil {
			dst.ClientPsuIndex = &val
		} else if string(*aux.ClientPsuIndex) == "" {
			dst.ClientPsuIndex = new(int64)
		}
	}
	if aux.PowerSourceIndex != nil {
		if val, err := aux.PowerSourceIndex.Int64(); err == nil {
			dst.PowerSourceIndex = &val
		} else if string(*aux.PowerSourceIndex) == "" {
			dst.PowerSourceIndex = new(int64)
		}
	}

	return nil
}

type ClientInfoUnifiDeviceInfo struct {
	IconFilename      *string    `json:"icon_filename,omitempty"`
	IconResolutions   [][]*int64 `json:"icon_resolutions,omitempty"`
	ViewInApplication *bool      `json:"view_in_application,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoUnifiDeviceInfo) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoUnifiDeviceInfo
	src.IconFilename = nonZero(src.IconFilename)
	src.ViewInApplication = nonZero(src.ViewInApplication)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoUnifiDeviceInfo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoUnifiDeviceInfo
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

type ClientInfoUpsDevice struct {
	MAC  *string `json:"mac,omitempty"`
	Name *string `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientInfoUpsDevice) MarshalJSON() ([]byte, error) {
	type Alias ClientInfoUpsDevice
	src.MAC = nonZero(src.MAC)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientInfoUpsDevice) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ClientInfoUpsDevice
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
