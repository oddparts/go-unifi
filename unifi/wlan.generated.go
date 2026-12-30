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

type WLAN struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AdvertiseDeviceNameInBeacon *bool                      `json:"advertise_device_name_in_beacon"`
	ApGroupIDs                  []string                   `json:"ap_group_ids,omitempty"`
	ApGroupMode                 *string                    `json:"ap_group_mode,omitempty"` // all|groups|devices
	AuthCache                   *bool                      `json:"auth_cache"`
	BSupported                  *bool                      `json:"b_supported"`
	BroadcastFilterEnabled      *bool                      `json:"bc_filter_enabled"`
	BroadcastFilterList         []string                   `json:"bc_filter_list,omitempty"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	BssTransition               *bool                      `json:"bss_transition"`
	CountryBeacon               *bool                      `json:"country_beacon"`
	DNSAssistanceMode           *string                    `json:"dns_assistance_mode,omitempty"`    // off|auto|manual
	DNSAssistanceServers        []string                   `json:"dns_assistance_servers,omitempty"` // ^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$
	DPIEnabled                  *bool                      `json:"dpi_enabled"`
	DPIgroupID                  *string                    `json:"dpigroup_id"`         // [\d\w-]+|^$
	DTIM6E                      *int64                     `json:"dtim_6e,omitempty"`   // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DTIMMode                    *string                    `json:"dtim_mode,omitempty"` // default|custom
	DTIMNa                      *int64                     `json:"dtim_na,omitempty"`   // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DTIMNg                      *int64                     `json:"dtim_ng,omitempty"`   // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	ElementAdopt                *bool                      `json:"element_adopt"`
	Enabled                     *bool                      `json:"enabled"`
	EnhancedIot                 *bool                      `json:"enhanced_iot"`
	FastRoamingEnabled          *bool                      `json:"fast_roaming_enabled"`
	GroupRekey                  *int64                     `json:"group_rekey,omitempty"` // ^(0|[6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	HideSSID                    *bool                      `json:"hide_ssid"`
	Hotspot2                    *WLANHotspot2              `json:"hotspot2,omitempty"`
	Hotspot2ConfEnabled         *bool                      `json:"hotspot2conf_enabled"`
	IappEnabled                 *bool                      `json:"iapp_enabled"`
	IappKey                     *string                    `json:"x_iapp_key,omitempty"` // [0-9A-Fa-f]{32}
	IotChannelLock              *bool                      `json:"iot_channel_lock"`
	IotDTIMLock                 *bool                      `json:"iot_dtim_lock"`
	IsGuest                     *bool                      `json:"is_guest"`
	L2Isolation                 *bool                      `json:"l2_isolation"`
	LogLevel                    *string                    `json:"log_level,omitempty"`
	MACFilterEnabled            *bool                      `json:"mac_filter_enabled"`
	MACFilterList               []string                   `json:"mac_filter_list,omitempty"`   // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	MACFilterPolicy             *string                    `json:"mac_filter_policy,omitempty"` // allow|deny
	MdnsProxyCustom             []WLANMdnsProxyCustom      `json:"mdns_proxy_custom,omitempty"`
	MdnsProxyMode               *string                    `json:"mdns_proxy_mode,omitempty"` // off|auto|custom
	MinrateNaAdvertisingRates   *bool                      `json:"minrate_na_advertising_rates"`
	MinrateNaDataRateKbps       *int64                     `json:"minrate_na_data_rate_kbps,omitempty"`
	MinrateNaEnabled            *bool                      `json:"minrate_na_enabled"`
	MinrateNgAdvertisingRates   *bool                      `json:"minrate_ng_advertising_rates"`
	MinrateNgDataRateKbps       *int64                     `json:"minrate_ng_data_rate_kbps,omitempty"`
	MinrateNgEnabled            *bool                      `json:"minrate_ng_enabled"`
	MinrateSettingPreference    *string                    `json:"minrate_setting_preference,omitempty"` // auto|manual
	MloEnabled                  *bool                      `json:"mlo_enabled"`
	MulticastEnhanceEnabled     *bool                      `json:"mcastenhance_enabled"`
	MulticastSuppressorMode     *string                    `json:"multicast_suppressor_mode,omitempty"` // off|conservative|aggressive
	Name                        *string                    `json:"name,omitempty"`                      // .{1,32}
	NameCombineEnabled          *bool                      `json:"name_combine_enabled"`
	NameCombineSuffix           *string                    `json:"name_combine_suffix,omitempty"` // .{0,8}
	NasIDentifier               *string                    `json:"nas_identifier,omitempty"`      // .{0,48}
	NasIDentifierType           *string                    `json:"nas_identifier_type,omitempty"` // ap_name|ap_mac|bssid|site_name|custom
	NetworkID                   *string                    `json:"networkconf_id,omitempty"`
	No2GhzOui                   *bool                      `json:"no2ghz_oui"`
	OptimizeIotWifiConnectivity *bool                      `json:"optimize_iot_wifi_connectivity"`
	P2P                         *bool                      `json:"p2p"`
	P2PCrossConnect             *bool                      `json:"p2p_cross_connect"`
	PMFCipher                   *string                    `json:"pmf_cipher,omitempty"`   // auto|aes-128-cmac|bip-gmac-256
	PMFMode                     *string                    `json:"pmf_mode,omitempty"`     // disabled|optional|required
	Passphrase                  *string                    `json:"x_passphrase,omitempty"` // [\x20-\x7E]{8,255}|[0-9a-fA-F]{64}
	Priority                    *string                    `json:"priority,omitempty"`     // medium|high|low
	PrivatePresharedKeys        []WLANPrivatePresharedKeys `json:"private_preshared_keys,omitempty"`
	PrivatePresharedKeysEnabled *bool                      `json:"private_preshared_keys_enabled"`
	ProxyArp                    *bool                      `json:"proxy_arp"`
	RADIUSDasEnabled            *bool                      `json:"radius_das_enabled"`
	RADIUSMACAuthEnabled        *bool                      `json:"radius_mac_auth_enabled"`
	RADIUSMACaclEmptyPassword   *bool                      `json:"radius_macacl_empty_password"`
	RADIUSMACaclFormat          *string                    `json:"radius_macacl_format,omitempty"` // none_lower|hyphen_lower|colon_lower|none_upper|hyphen_upper|colon_upper
	RADIUSProfileID             *string                    `json:"radiusprofile_id,omitempty"`
	RoamClusterID               *int64                     `json:"roam_cluster_id,omitempty"` // [0-9]|[1-2][0-9]|[3][0-1]|^$
	RoamingAssistant6EEnabled   *bool                      `json:"roaming_assistant_6e_enabled"`
	RoamingAssistant6ERssi      *int64                     `json:"roaming_assistant_6e_rssi,omitempty"` // ^-([7-8][0-9]|90)$
	RoamingAssistantNaEnabled   *bool                      `json:"roaming_assistant_na_enabled"`
	RoamingAssistantNaRssi      *int64                     `json:"roaming_assistant_na_rssi,omitempty"` // ^-([6-7][0-9]|80)$
	RrmEnabled                  *bool                      `json:"rrm_enabled"`
	SaeAntiClogging             *int64                     `json:"sae_anti_clogging,omitempty"`
	SaeGroups                   []int64                    `json:"sae_groups,omitempty"`
	SaePsk                      []WLANSaePsk               `json:"sae_psk,omitempty"`
	SaePskVLANRequired          *bool                      `json:"sae_psk_vlan_required"`
	SaeSync                     *int64                     `json:"sae_sync,omitempty"`
	Schedule                    []string                   `json:"schedule,omitempty"` // (sun|mon|tue|wed|thu|fri|sat)(\-(sun|mon|tue|wed|thu|fri|sat))?\|([0-2][0-9][0-5][0-9])\-([0-2][0-9][0-5][0-9])
	ScheduleEnabled             *bool                      `json:"schedule_enabled"`
	ScheduleReversed            *bool                      `json:"schedule_reversed"`
	ScheduleWithDuration        []WLANScheduleWithDuration `json:"schedule_with_duration,omitempty"`
	Security                    *string                    `json:"security,omitempty"`           // open|wpapsk|wep|wpaeap|osen
	SettingPreference           *string                    `json:"setting_preference,omitempty"` // auto|manual
	TdlsProhibit                *bool                      `json:"tdls_prohibit"`
	UapsdEnabled                *bool                      `json:"uapsd_enabled"`
	UidWorkspaceUrl             *string                    `json:"uid_workspace_url,omitempty"`
	UserGroupID                 *string                    `json:"usergroup_id,omitempty"`
	VLAN                        *int64                     `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-5]|^$
	VLANEnabled                 *bool                      `json:"vlan_enabled"`
	WEP                         *string                    `json:"x_wep,omitempty"`
	WEPIDX                      *int64                     `json:"wep_idx,omitempty"`    // [1-4]
	WLANBand                    *string                    `json:"wlan_band,omitempty"`  // 2g|5g|both
	WLANBands                   []string                   `json:"wlan_bands,omitempty"` // 2g|5g|6g
	WPA3Enhanced192             *bool                      `json:"wpa3_enhanced_192"`
	WPA3FastRoaming             *bool                      `json:"wpa3_fast_roaming"`
	WPA3Support                 *bool                      `json:"wpa3_support"`
	WPA3Transition              *bool                      `json:"wpa3_transition"`
	WPAEnc                      *string                    `json:"wpa_enc,omitempty"`        // auto|ccmp|gcmp|ccmp-256|gcmp-256
	WPAMode                     *string                    `json:"wpa_mode,omitempty"`       // auto|wpa1|wpa2
	WPAPskRADIUS                *string                    `json:"wpa_psk_radius,omitempty"` // disabled|optional|required
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLAN) MarshalJSON() ([]byte, error) {
	type Alias WLAN
	src.AdvertiseDeviceNameInBeacon = orZero(src.AdvertiseDeviceNameInBeacon)
	src.ApGroupMode = nonZero(src.ApGroupMode)
	src.AuthCache = orZero(src.AuthCache)
	src.BSupported = orZero(src.BSupported)
	src.BroadcastFilterEnabled = orZero(src.BroadcastFilterEnabled)
	src.BssTransition = orZero(src.BssTransition)
	src.CountryBeacon = orZero(src.CountryBeacon)
	src.DNSAssistanceMode = nonZero(src.DNSAssistanceMode)
	src.DPIEnabled = orZero(src.DPIEnabled)
	src.DPIgroupID = orZero(src.DPIgroupID)
	src.DTIMMode = nonZero(src.DTIMMode)
	src.ElementAdopt = orZero(src.ElementAdopt)
	src.Enabled = orZero(src.Enabled)
	src.EnhancedIot = orZero(src.EnhancedIot)
	src.FastRoamingEnabled = orZero(src.FastRoamingEnabled)
	src.HideSSID = orZero(src.HideSSID)
	src.Hotspot2ConfEnabled = orZero(src.Hotspot2ConfEnabled)
	src.IappEnabled = orZero(src.IappEnabled)
	src.IappKey = nonZero(src.IappKey)
	src.IotChannelLock = orZero(src.IotChannelLock)
	src.IotDTIMLock = orZero(src.IotDTIMLock)
	src.IsGuest = orZero(src.IsGuest)
	src.L2Isolation = orZero(src.L2Isolation)
	src.LogLevel = nonZero(src.LogLevel)
	src.MACFilterEnabled = orZero(src.MACFilterEnabled)
	src.MACFilterPolicy = nonZero(src.MACFilterPolicy)
	src.MdnsProxyMode = nonZero(src.MdnsProxyMode)
	src.MinrateNaAdvertisingRates = orZero(src.MinrateNaAdvertisingRates)
	src.MinrateNaEnabled = orZero(src.MinrateNaEnabled)
	src.MinrateNgAdvertisingRates = orZero(src.MinrateNgAdvertisingRates)
	src.MinrateNgEnabled = orZero(src.MinrateNgEnabled)
	src.MinrateSettingPreference = nonZero(src.MinrateSettingPreference)
	src.MloEnabled = orZero(src.MloEnabled)
	src.MulticastEnhanceEnabled = orZero(src.MulticastEnhanceEnabled)
	src.MulticastSuppressorMode = nonZero(src.MulticastSuppressorMode)
	src.Name = nonZero(src.Name)
	src.NameCombineEnabled = orZero(src.NameCombineEnabled)
	src.NameCombineSuffix = nonZero(src.NameCombineSuffix)
	src.NasIDentifier = nonZero(src.NasIDentifier)
	src.NasIDentifierType = nonZero(src.NasIDentifierType)
	src.NetworkID = nonZero(src.NetworkID)
	src.No2GhzOui = orZero(src.No2GhzOui)
	src.OptimizeIotWifiConnectivity = orZero(src.OptimizeIotWifiConnectivity)
	src.P2P = orZero(src.P2P)
	src.P2PCrossConnect = orZero(src.P2PCrossConnect)
	src.PMFCipher = nonZero(src.PMFCipher)
	src.PMFMode = nonZero(src.PMFMode)
	src.Passphrase = nonZero(src.Passphrase)
	src.Priority = nonZero(src.Priority)
	src.PrivatePresharedKeysEnabled = orZero(src.PrivatePresharedKeysEnabled)
	src.ProxyArp = orZero(src.ProxyArp)
	src.RADIUSDasEnabled = orZero(src.RADIUSDasEnabled)
	src.RADIUSMACAuthEnabled = orZero(src.RADIUSMACAuthEnabled)
	src.RADIUSMACaclEmptyPassword = orZero(src.RADIUSMACaclEmptyPassword)
	src.RADIUSMACaclFormat = nonZero(src.RADIUSMACaclFormat)
	src.RADIUSProfileID = nonZero(src.RADIUSProfileID)
	src.RoamingAssistant6EEnabled = orZero(src.RoamingAssistant6EEnabled)
	src.RoamingAssistantNaEnabled = orZero(src.RoamingAssistantNaEnabled)
	src.RrmEnabled = orZero(src.RrmEnabled)
	src.SaePskVLANRequired = orZero(src.SaePskVLANRequired)
	src.ScheduleEnabled = orZero(src.ScheduleEnabled)
	src.ScheduleReversed = orZero(src.ScheduleReversed)
	src.Security = nonZero(src.Security)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.TdlsProhibit = orZero(src.TdlsProhibit)
	src.UapsdEnabled = orZero(src.UapsdEnabled)
	src.UidWorkspaceUrl = nonZero(src.UidWorkspaceUrl)
	src.UserGroupID = nonZero(src.UserGroupID)
	src.VLANEnabled = orZero(src.VLANEnabled)
	src.WEP = nonZero(src.WEP)
	src.WLANBand = nonZero(src.WLANBand)
	src.WPA3Enhanced192 = orZero(src.WPA3Enhanced192)
	src.WPA3FastRoaming = orZero(src.WPA3FastRoaming)
	src.WPA3Support = orZero(src.WPA3Support)
	src.WPA3Transition = orZero(src.WPA3Transition)
	src.WPAEnc = nonZero(src.WPAEnc)
	src.WPAMode = nonZero(src.WPAMode)
	src.WPAPskRADIUS = nonZero(src.WPAPskRADIUS)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLAN) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLAN")
	}
	type Alias WLAN
	aux := &struct {
		DTIM6E                 *types.Number  `json:"dtim_6e"`
		DTIMNa                 *types.Number  `json:"dtim_na"`
		DTIMNg                 *types.Number  `json:"dtim_ng"`
		GroupRekey             *types.Number  `json:"group_rekey"`
		MinrateNaDataRateKbps  *types.Number  `json:"minrate_na_data_rate_kbps"`
		MinrateNgDataRateKbps  *types.Number  `json:"minrate_ng_data_rate_kbps"`
		RoamClusterID          *types.Number  `json:"roam_cluster_id"`
		RoamingAssistant6ERssi *types.Number  `json:"roaming_assistant_6e_rssi"`
		RoamingAssistantNaRssi *types.Number  `json:"roaming_assistant_na_rssi"`
		SaeAntiClogging        *types.Number  `json:"sae_anti_clogging"`
		SaeGroups              []types.Number `json:"sae_groups"`
		SaeSync                *types.Number  `json:"sae_sync"`
		VLAN                   *types.Number  `json:"vlan"`
		WEPIDX                 *types.Number  `json:"wep_idx"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DTIM6E != nil {
		if val, err := aux.DTIM6E.Int64(); err == nil {
			dst.DTIM6E = &val
		} else if string(*aux.DTIM6E) == "" {
			dst.DTIM6E = new(int64)
		}
	}
	if aux.DTIMNa != nil {
		if val, err := aux.DTIMNa.Int64(); err == nil {
			dst.DTIMNa = &val
		} else if string(*aux.DTIMNa) == "" {
			dst.DTIMNa = new(int64)
		}
	}
	if aux.DTIMNg != nil {
		if val, err := aux.DTIMNg.Int64(); err == nil {
			dst.DTIMNg = &val
		} else if string(*aux.DTIMNg) == "" {
			dst.DTIMNg = new(int64)
		}
	}
	if aux.GroupRekey != nil {
		if val, err := aux.GroupRekey.Int64(); err == nil {
			dst.GroupRekey = &val
		} else if string(*aux.GroupRekey) == "" {
			dst.GroupRekey = new(int64)
		}
	}
	if aux.MinrateNaDataRateKbps != nil {
		if val, err := aux.MinrateNaDataRateKbps.Int64(); err == nil {
			dst.MinrateNaDataRateKbps = &val
		} else if string(*aux.MinrateNaDataRateKbps) == "" {
			dst.MinrateNaDataRateKbps = new(int64)
		}
	}
	if aux.MinrateNgDataRateKbps != nil {
		if val, err := aux.MinrateNgDataRateKbps.Int64(); err == nil {
			dst.MinrateNgDataRateKbps = &val
		} else if string(*aux.MinrateNgDataRateKbps) == "" {
			dst.MinrateNgDataRateKbps = new(int64)
		}
	}
	if aux.RoamClusterID != nil {
		if val, err := aux.RoamClusterID.Int64(); err == nil {
			dst.RoamClusterID = &val
		} else if string(*aux.RoamClusterID) == "" {
			dst.RoamClusterID = new(int64)
		}
	}
	if aux.RoamingAssistant6ERssi != nil {
		if val, err := aux.RoamingAssistant6ERssi.Int64(); err == nil {
			dst.RoamingAssistant6ERssi = &val
		} else if string(*aux.RoamingAssistant6ERssi) == "" {
			dst.RoamingAssistant6ERssi = new(int64)
		}
	}
	if aux.RoamingAssistantNaRssi != nil {
		if val, err := aux.RoamingAssistantNaRssi.Int64(); err == nil {
			dst.RoamingAssistantNaRssi = &val
		} else if string(*aux.RoamingAssistantNaRssi) == "" {
			dst.RoamingAssistantNaRssi = new(int64)
		}
	}
	if aux.SaeAntiClogging != nil {
		if val, err := aux.SaeAntiClogging.Int64(); err == nil {
			dst.SaeAntiClogging = &val
		} else if string(*aux.SaeAntiClogging) == "" {
			dst.SaeAntiClogging = new(int64)
		}
	}
	if aux.SaeGroups != nil {
		dst.SaeGroups = make([]int64, len(aux.SaeGroups))
	}
	for i, v := range aux.SaeGroups {
		if val, err := v.Int64(); err == nil {
			dst.SaeGroups[i] = val
		}
	}
	if aux.SaeSync != nil {
		if val, err := aux.SaeSync.Int64(); err == nil {
			dst.SaeSync = &val
		} else if string(*aux.SaeSync) == "" {
			dst.SaeSync = new(int64)
		}
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			dst.VLAN = new(int64)
		}
	}
	if aux.WEPIDX != nil {
		if val, err := aux.WEPIDX.Int64(); err == nil {
			dst.WEPIDX = &val
		} else if string(*aux.WEPIDX) == "" {
			dst.WEPIDX = new(int64)
		}
	}

	return nil
}

type WLANCapab struct {
	Port     *int64  `json:"port,omitempty"`     // ^(0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])|$
	Protocol *string `json:"protocol,omitempty"` // icmp|tcp_udp|tcp|udp|esp
	Status   *string `json:"status,omitempty"`   // closed|open|unknown
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANCapab) MarshalJSON() ([]byte, error) {
	type Alias WLANCapab
	src.Protocol = nonZero(src.Protocol)
	src.Status = nonZero(src.Status)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANCapab) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANCapab")
	}
	type Alias WLANCapab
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

type WLANCellularNetworkList struct {
	CountryCode *int64  `json:"country_code,omitempty"` // [1-9]{1}[0-9]{0,3}
	Mcc         *int64  `json:"mcc,omitempty"`
	Mnc         *int64  `json:"mnc,omitempty"`
	Name        *string `json:"name,omitempty"` // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANCellularNetworkList) MarshalJSON() ([]byte, error) {
	type Alias WLANCellularNetworkList
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANCellularNetworkList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANCellularNetworkList")
	}
	type Alias WLANCellularNetworkList
	aux := &struct {
		CountryCode *types.Number `json:"country_code"`
		Mcc         *types.Number `json:"mcc"`
		Mnc         *types.Number `json:"mnc"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CountryCode != nil {
		if val, err := aux.CountryCode.Int64(); err == nil {
			dst.CountryCode = &val
		} else if string(*aux.CountryCode) == "" {
			dst.CountryCode = new(int64)
		}
	}
	if aux.Mcc != nil {
		if val, err := aux.Mcc.Int64(); err == nil {
			dst.Mcc = &val
		} else if string(*aux.Mcc) == "" {
			dst.Mcc = new(int64)
		}
	}
	if aux.Mnc != nil {
		if val, err := aux.Mnc.Int64(); err == nil {
			dst.Mnc = &val
		} else if string(*aux.Mnc) == "" {
			dst.Mnc = new(int64)
		}
	}

	return nil
}

type WLANCustomServices struct {
	Address *string `json:"address,omitempty"` // ^_[a-zA-Z0-9._-]+\._(tcp|udp)(\.local)?$
	Name    *string `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANCustomServices) MarshalJSON() ([]byte, error) {
	type Alias WLANCustomServices
	src.Address = nonZero(src.Address)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANCustomServices) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANCustomServices")
	}
	type Alias WLANCustomServices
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

type WLANFriendlyName struct {
	Language *string `json:"language,omitempty"` // [a-z]{3}
	Text     *string `json:"text,omitempty"`     // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANFriendlyName) MarshalJSON() ([]byte, error) {
	type Alias WLANFriendlyName
	src.Language = nonZero(src.Language)
	src.Text = nonZero(src.Text)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANFriendlyName) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANFriendlyName")
	}
	type Alias WLANFriendlyName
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

type WLANHotspot2 struct {
	Capab                   []WLANCapab                 `json:"capab,omitempty"`
	CellularNetworkList     []WLANCellularNetworkList   `json:"cellular_network_list,omitempty"`
	DomainNameList          []string                    `json:"domain_name_list,omitempty"` // .{1,128}
	FriendlyName            []WLANFriendlyName          `json:"friendly_name,omitempty"`
	IPaddrTypeAvailV4       *int64                      `json:"ipaddr_type_avail_v4,omitempty"` // 0|1|2|3|4|5|6|7
	IPaddrTypeAvailV6       *int64                      `json:"ipaddr_type_avail_v6,omitempty"` // 0|1|2
	MetricsDownlinkLoad     *int64                      `json:"metrics_downlink_load,omitempty"`
	MetricsDownlinkLoadSet  *bool                       `json:"metrics_downlink_load_set"`
	MetricsDownlinkSpeed    *int64                      `json:"metrics_downlink_speed,omitempty"`
	MetricsDownlinkSpeedSet *bool                       `json:"metrics_downlink_speed_set"`
	MetricsInfoAtCapacity   *bool                       `json:"metrics_info_at_capacity"`
	MetricsInfoLinkStatus   *string                     `json:"metrics_info_link_status,omitempty"` // up|down|test
	MetricsInfoSymmetric    *bool                       `json:"metrics_info_symmetric"`
	MetricsMeasurement      *int64                      `json:"metrics_measurement,omitempty"`
	MetricsMeasurementSet   *bool                       `json:"metrics_measurement_set"`
	MetricsStatus           *bool                       `json:"metrics_status"`
	MetricsUplinkLoad       *int64                      `json:"metrics_uplink_load,omitempty"`
	MetricsUplinkLoadSet    *bool                       `json:"metrics_uplink_load_set"`
	MetricsUplinkSpeed      *int64                      `json:"metrics_uplink_speed,omitempty"`
	MetricsUplinkSpeedSet   *bool                       `json:"metrics_uplink_speed_set"`
	NaiRealmList            []WLANNaiRealmList          `json:"nai_realm_list,omitempty"`
	NetworkType             *int64                      `json:"network_type,omitempty"` // 0|1|2|3|4|5|14|15
	RoamingConsortiumList   []WLANRoamingConsortiumList `json:"roaming_consortium_list,omitempty"`
	VenueGroup              *int64                      `json:"venue_group,omitempty"` // 0|1|2|3|4|5|6|7|8|9|10|11
	VenueName               []WLANVenueName             `json:"venue_name,omitempty"`
	VenueType               *int64                      `json:"venue_type,omitempty"` // 0|1|2|3|4|5|6|7|8|9|10|11|12|13|14|15
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANHotspot2) MarshalJSON() ([]byte, error) {
	type Alias WLANHotspot2
	src.MetricsDownlinkLoadSet = orZero(src.MetricsDownlinkLoadSet)
	src.MetricsDownlinkSpeedSet = orZero(src.MetricsDownlinkSpeedSet)
	src.MetricsInfoAtCapacity = orZero(src.MetricsInfoAtCapacity)
	src.MetricsInfoLinkStatus = nonZero(src.MetricsInfoLinkStatus)
	src.MetricsInfoSymmetric = orZero(src.MetricsInfoSymmetric)
	src.MetricsMeasurementSet = orZero(src.MetricsMeasurementSet)
	src.MetricsStatus = orZero(src.MetricsStatus)
	src.MetricsUplinkLoadSet = orZero(src.MetricsUplinkLoadSet)
	src.MetricsUplinkSpeedSet = orZero(src.MetricsUplinkSpeedSet)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANHotspot2) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias WLANHotspot2
	aux := &struct {
		IPaddrTypeAvailV4    *types.Number `json:"ipaddr_type_avail_v4"`
		IPaddrTypeAvailV6    *types.Number `json:"ipaddr_type_avail_v6"`
		MetricsDownlinkLoad  *types.Number `json:"metrics_downlink_load"`
		MetricsDownlinkSpeed *types.Number `json:"metrics_downlink_speed"`
		MetricsMeasurement   *types.Number `json:"metrics_measurement"`
		MetricsUplinkLoad    *types.Number `json:"metrics_uplink_load"`
		MetricsUplinkSpeed   *types.Number `json:"metrics_uplink_speed"`
		NetworkType          *types.Number `json:"network_type"`
		VenueGroup           *types.Number `json:"venue_group"`
		VenueType            *types.Number `json:"venue_type"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.IPaddrTypeAvailV4 != nil {
		if val, err := aux.IPaddrTypeAvailV4.Int64(); err == nil {
			dst.IPaddrTypeAvailV4 = &val
		} else if string(*aux.IPaddrTypeAvailV4) == "" {
			dst.IPaddrTypeAvailV4 = new(int64)
		}
	}
	if aux.IPaddrTypeAvailV6 != nil {
		if val, err := aux.IPaddrTypeAvailV6.Int64(); err == nil {
			dst.IPaddrTypeAvailV6 = &val
		} else if string(*aux.IPaddrTypeAvailV6) == "" {
			dst.IPaddrTypeAvailV6 = new(int64)
		}
	}
	if aux.MetricsDownlinkLoad != nil {
		if val, err := aux.MetricsDownlinkLoad.Int64(); err == nil {
			dst.MetricsDownlinkLoad = &val
		} else if string(*aux.MetricsDownlinkLoad) == "" {
			dst.MetricsDownlinkLoad = new(int64)
		}
	}
	if aux.MetricsDownlinkSpeed != nil {
		if val, err := aux.MetricsDownlinkSpeed.Int64(); err == nil {
			dst.MetricsDownlinkSpeed = &val
		} else if string(*aux.MetricsDownlinkSpeed) == "" {
			dst.MetricsDownlinkSpeed = new(int64)
		}
	}
	if aux.MetricsMeasurement != nil {
		if val, err := aux.MetricsMeasurement.Int64(); err == nil {
			dst.MetricsMeasurement = &val
		} else if string(*aux.MetricsMeasurement) == "" {
			dst.MetricsMeasurement = new(int64)
		}
	}
	if aux.MetricsUplinkLoad != nil {
		if val, err := aux.MetricsUplinkLoad.Int64(); err == nil {
			dst.MetricsUplinkLoad = &val
		} else if string(*aux.MetricsUplinkLoad) == "" {
			dst.MetricsUplinkLoad = new(int64)
		}
	}
	if aux.MetricsUplinkSpeed != nil {
		if val, err := aux.MetricsUplinkSpeed.Int64(); err == nil {
			dst.MetricsUplinkSpeed = &val
		} else if string(*aux.MetricsUplinkSpeed) == "" {
			dst.MetricsUplinkSpeed = new(int64)
		}
	}
	if aux.NetworkType != nil {
		if val, err := aux.NetworkType.Int64(); err == nil {
			dst.NetworkType = &val
		} else if string(*aux.NetworkType) == "" {
			dst.NetworkType = new(int64)
		}
	}
	if aux.VenueGroup != nil {
		if val, err := aux.VenueGroup.Int64(); err == nil {
			dst.VenueGroup = &val
		} else if string(*aux.VenueGroup) == "" {
			dst.VenueGroup = new(int64)
		}
	}
	if aux.VenueType != nil {
		if val, err := aux.VenueType.Int64(); err == nil {
			dst.VenueType = &val
		} else if string(*aux.VenueType) == "" {
			dst.VenueType = new(int64)
		}
	}

	return nil
}

type WLANMdnsProxyCustom struct {
	ApGroupIDs         []string                 `json:"ap_group_ids,omitempty"`
	ApMACs             []string                 `json:"ap_macs,omitempty"`       // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	ApScopeMode        *string                  `json:"ap_scope_mode,omitempty"` // all|specific|group
	CustomServices     []WLANCustomServices     `json:"custom_services,omitempty"`
	IsolationEnabled   *bool                    `json:"isolation_enabled"`
	NetworkIDs         []string                 `json:"networkconf_ids,omitempty"`
	PredefinedServices []WLANPredefinedServices `json:"predefined_services,omitempty"`
	ServicesMode       *string                  `json:"services_mode,omitempty"` // all|specific|none
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANMdnsProxyCustom) MarshalJSON() ([]byte, error) {
	type Alias WLANMdnsProxyCustom
	src.ApScopeMode = nonZero(src.ApScopeMode)
	src.IsolationEnabled = orZero(src.IsolationEnabled)
	src.ServicesMode = nonZero(src.ServicesMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANMdnsProxyCustom) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANMdnsProxyCustom")
	}
	type Alias WLANMdnsProxyCustom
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

type WLANNaiRealmList struct {
	AuthIDs   []int64 `json:"auth_ids,omitempty"`   // 0|1|2|3|4|5
	AuthVals  []int64 `json:"auth_vals,omitempty"`  // 0|1|2|3|4|5|6|7|8|9|10
	EapMethod *int64  `json:"eap_method,omitempty"` // 13|21|18|23|50
	Encoding  *int64  `json:"encoding,omitempty"`   // 0|1
	Name      *string `json:"name,omitempty"`       // .{1,128}
	Status    *bool   `json:"status"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANNaiRealmList) MarshalJSON() ([]byte, error) {
	type Alias WLANNaiRealmList
	src.Name = nonZero(src.Name)
	src.Status = orZero(src.Status)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANNaiRealmList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANNaiRealmList")
	}
	type Alias WLANNaiRealmList
	aux := &struct {
		AuthIDs   []types.Number `json:"auth_ids"`
		AuthVals  []types.Number `json:"auth_vals"`
		EapMethod *types.Number  `json:"eap_method"`
		Encoding  *types.Number  `json:"encoding"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AuthIDs != nil {
		dst.AuthIDs = make([]int64, len(aux.AuthIDs))
	}
	for i, v := range aux.AuthIDs {
		if val, err := v.Int64(); err == nil {
			dst.AuthIDs[i] = val
		}
	}
	if aux.AuthVals != nil {
		dst.AuthVals = make([]int64, len(aux.AuthVals))
	}
	for i, v := range aux.AuthVals {
		if val, err := v.Int64(); err == nil {
			dst.AuthVals[i] = val
		}
	}
	if aux.EapMethod != nil {
		if val, err := aux.EapMethod.Int64(); err == nil {
			dst.EapMethod = &val
		} else if string(*aux.EapMethod) == "" {
			dst.EapMethod = new(int64)
		}
	}
	if aux.Encoding != nil {
		if val, err := aux.Encoding.Int64(); err == nil {
			dst.Encoding = &val
		} else if string(*aux.Encoding) == "" {
			dst.Encoding = new(int64)
		}
	}

	return nil
}

type WLANPredefinedServices struct {
	Code *string `json:"code,omitempty"` // amazon_devices|android_tv_remote|apple_airDrop|apple_airPlay|apple_file_sharing|apple_iChat|apple_iTunes|aqara|bose|dns_service_discovery|ftp_servers|google_chromecast|homeKit|matter_network|philips_hue|printers|roku|scanners|shelly|sonos|spotify_connect|ssh_servers|time_capsule|web_servers|windows_file_sharing_samba
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANPredefinedServices) MarshalJSON() ([]byte, error) {
	type Alias WLANPredefinedServices
	src.Code = nonZero(src.Code)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANPredefinedServices) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANPredefinedServices")
	}
	type Alias WLANPredefinedServices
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

type WLANPrivatePresharedKeys struct {
	NetworkID *string `json:"networkconf_id,omitempty"`
	Password  *string `json:"password,omitempty"` // [\x20-\x7E]{8,255}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANPrivatePresharedKeys) MarshalJSON() ([]byte, error) {
	type Alias WLANPrivatePresharedKeys
	src.NetworkID = nonZero(src.NetworkID)
	src.Password = nonZero(src.Password)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANPrivatePresharedKeys) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANPrivatePresharedKeys")
	}
	type Alias WLANPrivatePresharedKeys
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

type WLANRoamingConsortiumList struct {
	Name *string `json:"name,omitempty"` // .{1,128}
	Oid  *string `json:"oid,omitempty"`  // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANRoamingConsortiumList) MarshalJSON() ([]byte, error) {
	type Alias WLANRoamingConsortiumList
	src.Name = nonZero(src.Name)
	src.Oid = nonZero(src.Oid)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANRoamingConsortiumList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANRoamingConsortiumList")
	}
	type Alias WLANRoamingConsortiumList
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

type WLANSaePsk struct {
	ID   *string `json:"id,omitempty"`   // .{0,128}
	MAC  *string `json:"mac,omitempty"`  // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	Psk  *string `json:"psk,omitempty"`  // [\x20-\x7E]{8,255}
	VLAN *int64  `json:"vlan,omitempty"` // [0-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-5]|^$
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANSaePsk) MarshalJSON() ([]byte, error) {
	type Alias WLANSaePsk
	src.ID = nonZero(src.ID)
	src.MAC = nonZero(src.MAC)
	src.Psk = nonZero(src.Psk)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANSaePsk) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANSaePsk")
	}
	type Alias WLANSaePsk
	aux := &struct {
		VLAN *types.Number `json:"vlan"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			dst.VLAN = new(int64)
		}
	}

	return nil
}

type WLANScheduleWithDuration struct {
	DurationMinutes *int64   `json:"duration_minutes,omitempty"`   // ^[1-9][0-9]*$
	Name            *string  `json:"name,omitempty"`               // .*
	StartDaysOfWeek []string `json:"start_days_of_week,omitempty"` // ^(sun|mon|tue|wed|thu|fri|sat)$
	StartHour       *int64   `json:"start_hour,omitempty"`         // ^(1?[0-9])|(2[0-3])$
	StartMinute     *int64   `json:"start_minute,omitempty"`       // ^[0-5]?[0-9]$
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANScheduleWithDuration) MarshalJSON() ([]byte, error) {
	type Alias WLANScheduleWithDuration
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANScheduleWithDuration) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANScheduleWithDuration")
	}
	type Alias WLANScheduleWithDuration
	aux := &struct {
		DurationMinutes *types.Number `json:"duration_minutes"`
		StartHour       *types.Number `json:"start_hour"`
		StartMinute     *types.Number `json:"start_minute"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DurationMinutes != nil {
		if val, err := aux.DurationMinutes.Int64(); err == nil {
			dst.DurationMinutes = &val
		} else if string(*aux.DurationMinutes) == "" {
			dst.DurationMinutes = new(int64)
		}
	}
	if aux.StartHour != nil {
		if val, err := aux.StartHour.Int64(); err == nil {
			dst.StartHour = &val
		} else if string(*aux.StartHour) == "" {
			dst.StartHour = new(int64)
		}
	}
	if aux.StartMinute != nil {
		if val, err := aux.StartMinute.Int64(); err == nil {
			dst.StartMinute = &val
		} else if string(*aux.StartMinute) == "" {
			dst.StartMinute = new(int64)
		}
	}

	return nil
}

type WLANVenueName struct {
	Language *string `json:"language,omitempty"` // [a-z]{0,3}
	Name     *string `json:"name,omitempty"`
	Url      *string `json:"url,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WLANVenueName) MarshalJSON() ([]byte, error) {
	type Alias WLANVenueName
	src.Language = nonZero(src.Language)
	src.Name = nonZero(src.Name)
	src.Url = nonZero(src.Url)
	return json.Marshal((*Alias)(&src))
}

func (dst *WLANVenueName) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WLANVenueName")
	}
	type Alias WLANVenueName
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

func (c *ApiClient) ListWLAN(ctx context.Context, site string) ([]WLAN, error) {
	return envelopeList[WLAN](ctx, c, fmt.Sprintf("api/s/%s/rest/wlanconf", site))
}

func (c *ApiClient) GetWLAN(ctx context.Context, site string, id string) (*WLAN, error) {
	return envelopeOne[WLAN](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/wlanconf/%s", site, id), nil)
}

func (c *ApiClient) DeleteWLAN(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/wlanconf/%s", site, id))
}

func (c *ApiClient) CreateWLAN(ctx context.Context, site string, d *WLAN) (*WLAN, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/wlanconf", site), d, func(v *WLAN) string { return v.ID })
}

// WLANPatch is a partial write of WLAN: unset fields are not sent.
type WLANPatch struct {
	AdvertiseDeviceNameInBeacon Opt[bool]                          `json:"advertise_device_name_in_beacon,omitzero"`
	ApGroupIDs                  OptSlice[string]                   `json:"ap_group_ids,omitzero"`
	ApGroupMode                 Opt[string]                        `json:"ap_group_mode,omitzero"` // all|groups|devices
	AuthCache                   Opt[bool]                          `json:"auth_cache,omitzero"`
	BSupported                  Opt[bool]                          `json:"b_supported,omitzero"`
	BroadcastFilterEnabled      Opt[bool]                          `json:"bc_filter_enabled,omitzero"`
	BroadcastFilterList         OptSlice[string]                   `json:"bc_filter_list,omitzero"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	BssTransition               Opt[bool]                          `json:"bss_transition,omitzero"`
	CountryBeacon               Opt[bool]                          `json:"country_beacon,omitzero"`
	DNSAssistanceMode           Opt[string]                        `json:"dns_assistance_mode,omitzero"`    // off|auto|manual
	DNSAssistanceServers        OptSlice[string]                   `json:"dns_assistance_servers,omitzero"` // ^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$
	DPIEnabled                  Opt[bool]                          `json:"dpi_enabled,omitzero"`
	DPIgroupID                  Opt[string]                        `json:"dpigroup_id,omitzero"` // [\d\w-]+|^$
	DTIM6E                      Opt[int64]                         `json:"dtim_6e,omitzero"`     // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DTIMMode                    Opt[string]                        `json:"dtim_mode,omitzero"`   // default|custom
	DTIMNa                      Opt[int64]                         `json:"dtim_na,omitzero"`     // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DTIMNg                      Opt[int64]                         `json:"dtim_ng,omitzero"`     // ^([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	ElementAdopt                Opt[bool]                          `json:"element_adopt,omitzero"`
	Enabled                     Opt[bool]                          `json:"enabled,omitzero"`
	EnhancedIot                 Opt[bool]                          `json:"enhanced_iot,omitzero"`
	FastRoamingEnabled          Opt[bool]                          `json:"fast_roaming_enabled,omitzero"`
	GroupRekey                  Opt[int64]                         `json:"group_rekey,omitzero"` // ^(0|[6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	HideSSID                    Opt[bool]                          `json:"hide_ssid,omitzero"`
	Hotspot2                    Opt[WLANHotspot2]                  `json:"hotspot2,omitzero"`
	Hotspot2ConfEnabled         Opt[bool]                          `json:"hotspot2conf_enabled,omitzero"`
	IappEnabled                 Opt[bool]                          `json:"iapp_enabled,omitzero"`
	IappKey                     Opt[string]                        `json:"x_iapp_key,omitzero"` // [0-9A-Fa-f]{32}
	IotChannelLock              Opt[bool]                          `json:"iot_channel_lock,omitzero"`
	IotDTIMLock                 Opt[bool]                          `json:"iot_dtim_lock,omitzero"`
	IsGuest                     Opt[bool]                          `json:"is_guest,omitzero"`
	L2Isolation                 Opt[bool]                          `json:"l2_isolation,omitzero"`
	LogLevel                    Opt[string]                        `json:"log_level,omitzero"`
	MACFilterEnabled            Opt[bool]                          `json:"mac_filter_enabled,omitzero"`
	MACFilterList               OptSlice[string]                   `json:"mac_filter_list,omitzero"`   // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	MACFilterPolicy             Opt[string]                        `json:"mac_filter_policy,omitzero"` // allow|deny
	MdnsProxyCustom             OptSlice[WLANMdnsProxyCustom]      `json:"mdns_proxy_custom,omitzero"`
	MdnsProxyMode               Opt[string]                        `json:"mdns_proxy_mode,omitzero"` // off|auto|custom
	MinrateNaAdvertisingRates   Opt[bool]                          `json:"minrate_na_advertising_rates,omitzero"`
	MinrateNaDataRateKbps       Opt[int64]                         `json:"minrate_na_data_rate_kbps,omitzero"`
	MinrateNaEnabled            Opt[bool]                          `json:"minrate_na_enabled,omitzero"`
	MinrateNgAdvertisingRates   Opt[bool]                          `json:"minrate_ng_advertising_rates,omitzero"`
	MinrateNgDataRateKbps       Opt[int64]                         `json:"minrate_ng_data_rate_kbps,omitzero"`
	MinrateNgEnabled            Opt[bool]                          `json:"minrate_ng_enabled,omitzero"`
	MinrateSettingPreference    Opt[string]                        `json:"minrate_setting_preference,omitzero"` // auto|manual
	MloEnabled                  Opt[bool]                          `json:"mlo_enabled,omitzero"`
	MulticastEnhanceEnabled     Opt[bool]                          `json:"mcastenhance_enabled,omitzero"`
	MulticastSuppressorMode     Opt[string]                        `json:"multicast_suppressor_mode,omitzero"` // off|conservative|aggressive
	Name                        Opt[string]                        `json:"name,omitzero"`                      // .{1,32}
	NameCombineEnabled          Opt[bool]                          `json:"name_combine_enabled,omitzero"`
	NameCombineSuffix           Opt[string]                        `json:"name_combine_suffix,omitzero"` // .{0,8}
	NasIDentifier               Opt[string]                        `json:"nas_identifier,omitzero"`      // .{0,48}
	NasIDentifierType           Opt[string]                        `json:"nas_identifier_type,omitzero"` // ap_name|ap_mac|bssid|site_name|custom
	NetworkID                   Opt[string]                        `json:"networkconf_id,omitzero"`
	No2GhzOui                   Opt[bool]                          `json:"no2ghz_oui,omitzero"`
	OptimizeIotWifiConnectivity Opt[bool]                          `json:"optimize_iot_wifi_connectivity,omitzero"`
	P2P                         Opt[bool]                          `json:"p2p,omitzero"`
	P2PCrossConnect             Opt[bool]                          `json:"p2p_cross_connect,omitzero"`
	PMFCipher                   Opt[string]                        `json:"pmf_cipher,omitzero"`   // auto|aes-128-cmac|bip-gmac-256
	PMFMode                     Opt[string]                        `json:"pmf_mode,omitzero"`     // disabled|optional|required
	Passphrase                  Opt[string]                        `json:"x_passphrase,omitzero"` // [\x20-\x7E]{8,255}|[0-9a-fA-F]{64}
	Priority                    Opt[string]                        `json:"priority,omitzero"`     // medium|high|low
	PrivatePresharedKeys        OptSlice[WLANPrivatePresharedKeys] `json:"private_preshared_keys,omitzero"`
	PrivatePresharedKeysEnabled Opt[bool]                          `json:"private_preshared_keys_enabled,omitzero"`
	ProxyArp                    Opt[bool]                          `json:"proxy_arp,omitzero"`
	RADIUSDasEnabled            Opt[bool]                          `json:"radius_das_enabled,omitzero"`
	RADIUSMACAuthEnabled        Opt[bool]                          `json:"radius_mac_auth_enabled,omitzero"`
	RADIUSMACaclEmptyPassword   Opt[bool]                          `json:"radius_macacl_empty_password,omitzero"`
	RADIUSMACaclFormat          Opt[string]                        `json:"radius_macacl_format,omitzero"` // none_lower|hyphen_lower|colon_lower|none_upper|hyphen_upper|colon_upper
	RADIUSProfileID             Opt[string]                        `json:"radiusprofile_id,omitzero"`
	RoamClusterID               Opt[int64]                         `json:"roam_cluster_id,omitzero"` // [0-9]|[1-2][0-9]|[3][0-1]|^$
	RoamingAssistant6EEnabled   Opt[bool]                          `json:"roaming_assistant_6e_enabled,omitzero"`
	RoamingAssistant6ERssi      Opt[int64]                         `json:"roaming_assistant_6e_rssi,omitzero"` // ^-([7-8][0-9]|90)$
	RoamingAssistantNaEnabled   Opt[bool]                          `json:"roaming_assistant_na_enabled,omitzero"`
	RoamingAssistantNaRssi      Opt[int64]                         `json:"roaming_assistant_na_rssi,omitzero"` // ^-([6-7][0-9]|80)$
	RrmEnabled                  Opt[bool]                          `json:"rrm_enabled,omitzero"`
	SaeAntiClogging             Opt[int64]                         `json:"sae_anti_clogging,omitzero"`
	SaeGroups                   OptSlice[int64]                    `json:"sae_groups,omitzero"`
	SaePsk                      OptSlice[WLANSaePsk]               `json:"sae_psk,omitzero"`
	SaePskVLANRequired          Opt[bool]                          `json:"sae_psk_vlan_required,omitzero"`
	SaeSync                     Opt[int64]                         `json:"sae_sync,omitzero"`
	Schedule                    OptSlice[string]                   `json:"schedule,omitzero"` // (sun|mon|tue|wed|thu|fri|sat)(\-(sun|mon|tue|wed|thu|fri|sat))?\|([0-2][0-9][0-5][0-9])\-([0-2][0-9][0-5][0-9])
	ScheduleEnabled             Opt[bool]                          `json:"schedule_enabled,omitzero"`
	ScheduleReversed            Opt[bool]                          `json:"schedule_reversed,omitzero"`
	ScheduleWithDuration        OptSlice[WLANScheduleWithDuration] `json:"schedule_with_duration,omitzero"`
	Security                    Opt[string]                        `json:"security,omitzero"`           // open|wpapsk|wep|wpaeap|osen
	SettingPreference           Opt[string]                        `json:"setting_preference,omitzero"` // auto|manual
	TdlsProhibit                Opt[bool]                          `json:"tdls_prohibit,omitzero"`
	UapsdEnabled                Opt[bool]                          `json:"uapsd_enabled,omitzero"`
	UidWorkspaceUrl             Opt[string]                        `json:"uid_workspace_url,omitzero"`
	UserGroupID                 Opt[string]                        `json:"usergroup_id,omitzero"`
	VLAN                        Opt[int64]                         `json:"vlan,omitzero"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-5]|^$
	VLANEnabled                 Opt[bool]                          `json:"vlan_enabled,omitzero"`
	WEP                         Opt[string]                        `json:"x_wep,omitzero"`
	WEPIDX                      Opt[int64]                         `json:"wep_idx,omitzero"`    // [1-4]
	WLANBand                    Opt[string]                        `json:"wlan_band,omitzero"`  // 2g|5g|both
	WLANBands                   OptSlice[string]                   `json:"wlan_bands,omitzero"` // 2g|5g|6g
	WPA3Enhanced192             Opt[bool]                          `json:"wpa3_enhanced_192,omitzero"`
	WPA3FastRoaming             Opt[bool]                          `json:"wpa3_fast_roaming,omitzero"`
	WPA3Support                 Opt[bool]                          `json:"wpa3_support,omitzero"`
	WPA3Transition              Opt[bool]                          `json:"wpa3_transition,omitzero"`
	WPAEnc                      Opt[string]                        `json:"wpa_enc,omitzero"`        // auto|ccmp|gcmp|ccmp-256|gcmp-256
	WPAMode                     Opt[string]                        `json:"wpa_mode,omitzero"`       // auto|wpa1|wpa2
	WPAPskRADIUS                Opt[string]                        `json:"wpa_psk_radius,omitzero"` // disabled|optional|required
}

// PatchWLAN writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchWLAN(ctx context.Context, site, id string, p *WLANPatch) (*WLAN, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/wlanconf/%s", site, id), p, func(ctx context.Context) (*WLAN, error) {
		return c.GetWLAN(ctx, site, id)
	})
}
