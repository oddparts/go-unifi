// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SiteHealth struct {
	Drops                 *types.Number           `json:"drops,omitempty"`
	Gateways              []string                `json:"gateways,omitempty"`
	GwMac                 *string                 `json:"gw_mac,omitempty"`
	GwName                *string                 `json:"gw_name,omitempty"`
	GwSystemStats         SiteHealthGwSystemStats `json:"gw_system-stats"`
	GwVersion             *string                 `json:"gw_version,omitempty"`
	LanIP                 *string                 `json:"lan_ip,omitempty"`
	Latency               *types.Number           `json:"latency,omitempty"`
	Nameservers           []string                `json:"nameservers,omitempty"`
	Netmask               *string                 `json:"netmask,omitempty"`
	NumAdopted            *types.Number           `json:"num_adopted,omitempty"`
	NumAp                 *types.Number           `json:"num_ap,omitempty"`
	NumDisabled           *types.Number           `json:"num_disabled,omitempty"`
	NumDisconnected       *types.Number           `json:"num_disconnected,omitempty"`
	NumGuest              *types.Number           `json:"num_guest,omitempty"`
	NumGw                 *types.Number           `json:"num_gw,omitempty"`
	NumIot                *types.Number           `json:"num_iot,omitempty"`
	NumPending            *types.Number           `json:"num_pending,omitempty"`
	NumSta                *types.Number           `json:"num_sta,omitempty"`
	NumSw                 *types.Number           `json:"num_sw,omitempty"`
	NumUser               *types.Number           `json:"num_user,omitempty"`
	RemoteUserEnabled     *bool                   `json:"remote_user_enabled,omitempty"`
	RemoteUserNumActive   *types.Number           `json:"remote_user_num_active,omitempty"`
	RemoteUserNumInactive *types.Number           `json:"remote_user_num_inactive,omitempty"`
	RemoteUserRxBytes     *types.Number           `json:"remote_user_rx_bytes,omitempty"`
	RemoteUserRxPackets   *types.Number           `json:"remote_user_rx_packets,omitempty"`
	RemoteUserTxBytes     *types.Number           `json:"remote_user_tx_bytes,omitempty"`
	RemoteUserTxPackets   *types.Number           `json:"remote_user_tx_packets,omitempty"`
	RxBytesR              *types.Number           `json:"rx_bytes-r,omitempty"`
	SiteToSiteEnabled     *bool                   `json:"site_to_site_enabled,omitempty"`
	SiteToSiteNumActive   *types.Number           `json:"site_to_site_num_active,omitempty"`
	SiteToSiteNumInactive *types.Number           `json:"site_to_site_num_inactive,omitempty"`
	SiteToSiteRxBytes     *types.Number           `json:"site_to_site_rx_bytes,omitempty"`
	SiteToSiteRxPackets   *types.Number           `json:"site_to_site_rx_packets,omitempty"`
	SiteToSiteTxBytes     *types.Number           `json:"site_to_site_tx_bytes,omitempty"`
	SiteToSiteTxPackets   *types.Number           `json:"site_to_site_tx_packets,omitempty"`
	SpeedtestLastrun      *types.Number           `json:"speedtest_lastrun,omitempty"`
	SpeedtestPing         *types.Number           `json:"speedtest_ping,omitempty"`
	SpeedtestStatus       *string                 `json:"speedtest_status,omitempty"`
	Status                *string                 `json:"status"`
	Subsystem             *string                 `json:"subsystem"`
	TxBytesR              *types.Number           `json:"tx_bytes-r,omitempty"`
	Uptime                *types.Number           `json:"uptime,omitempty"`
	WanIP                 *string                 `json:"wan_ip,omitempty"`
	XputDown              *types.Number           `json:"xput_down,omitempty"`
	XputUp                *types.Number           `json:"xput_up,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SiteHealth) MarshalJSON() ([]byte, error) {
	type Alias SiteHealth
	src.GwMac = nonZero(src.GwMac)
	src.GwName = nonZero(src.GwName)
	src.GwVersion = nonZero(src.GwVersion)
	src.LanIP = nonZero(src.LanIP)
	src.Netmask = nonZero(src.Netmask)
	src.RemoteUserEnabled = nonZero(src.RemoteUserEnabled)
	src.SiteToSiteEnabled = nonZero(src.SiteToSiteEnabled)
	src.SpeedtestStatus = nonZero(src.SpeedtestStatus)
	src.Status = orZero(src.Status)
	src.Subsystem = orZero(src.Subsystem)
	src.WanIP = nonZero(src.WanIP)
	return json.Marshal((*Alias)(&src))
}

func (dst *SiteHealth) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SiteHealth")
	}
	type Alias SiteHealth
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

type SiteHealthGwSystemStats struct {
	CPU    *types.Number `json:"cpu,omitempty"`
	Mem    *types.Number `json:"mem,omitempty"`
	Uptime *types.Number `json:"uptime,omitempty"`
}

func (dst *SiteHealthGwSystemStats) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias SiteHealthGwSystemStats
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
