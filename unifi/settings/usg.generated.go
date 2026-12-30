// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Usg struct {
	BaseSetting

	ArpCacheBaseReachable    *int64                     `json:"arp_cache_base_reachable,omitempty"` // ^$|^[1-9]{1}[0-9]{0,4}$
	ArpCacheTimeout          *string                    `json:"arp_cache_timeout,omitempty"`        // normal|min-dhcp-lease|custom
	BroadcastPing            *bool                      `json:"broadcast_ping"`
	DHCPDHostfileUpdate      *bool                      `json:"dhcpd_hostfile_update"`
	DHCPDUseDNSmasq          *bool                      `json:"dhcpd_use_dnsmasq"`
	DHCPRelayAgentsPackets   *string                    `json:"dhcp_relay_agents_packets"`      // append|discard|forward|replace|^$
	DHCPRelayHopCount        *int64                     `json:"dhcp_relay_hop_count,omitempty"` // ([1-9]|[1-8][0-9]|9[0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|^$
	DHCPRelayMaxSize         *int64                     `json:"dhcp_relay_max_size,omitempty"`  // (6[4-9]|[7-9][0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|1[0-3][0-9]{2}|1400)|^$
	DHCPRelayPort            *int64                     `json:"dhcp_relay_port,omitempty"`      // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]|^$
	DNSVerification          *SettingUsgDNSVerification `json:"dns_verification,omitempty"`
	DNSmasqAllServers        *bool                      `json:"dnsmasq_all_servers"`
	EchoServer               *string                    `json:"echo_server,omitempty"` // [^\"\' ]{1,255}
	FtpModule                *bool                      `json:"ftp_module"`
	GreModule                *bool                      `json:"gre_module"`
	H323Module               *bool                      `json:"h323_module"`
	ICMPTimeout              *int64                     `json:"icmp_timeout,omitempty"`
	LldpEnableAll            *bool                      `json:"lldp_enable_all"`
	MssClamp                 *string                    `json:"mss_clamp,omitempty"`     // auto|custom|disabled
	MssClampMss              *int64                     `json:"mss_clamp_mss,omitempty"` // [1-9][0-9]{2,3}
	OffloadAccounting        *bool                      `json:"offload_accounting"`
	OffloadL2Blocking        *bool                      `json:"offload_l2_blocking"`
	OffloadSch               *bool                      `json:"offload_sch"`
	OtherTimeout             *int64                     `json:"other_timeout,omitempty"`
	PptpModule               *bool                      `json:"pptp_module"`
	ReceiveRedirects         *bool                      `json:"receive_redirects"`
	SendRedirects            *bool                      `json:"send_redirects"`
	SipModule                *bool                      `json:"sip_module"`
	SynCookies               *bool                      `json:"syn_cookies"`
	TCPCloseTimeout          *int64                     `json:"tcp_close_timeout,omitempty"`
	TCPCloseWaitTimeout      *int64                     `json:"tcp_close_wait_timeout,omitempty"`
	TCPEstablishedTimeout    *int64                     `json:"tcp_established_timeout,omitempty"`
	TCPFinWaitTimeout        *int64                     `json:"tcp_fin_wait_timeout,omitempty"`
	TCPLastAckTimeout        *int64                     `json:"tcp_last_ack_timeout,omitempty"`
	TCPSynRecvTimeout        *int64                     `json:"tcp_syn_recv_timeout,omitempty"`
	TCPSynSentTimeout        *int64                     `json:"tcp_syn_sent_timeout,omitempty"`
	TCPTimeWaitTimeout       *int64                     `json:"tcp_time_wait_timeout,omitempty"`
	TFTPModule               *bool                      `json:"tftp_module"`
	TimeoutSettingPreference *string                    `json:"timeout_setting_preference,omitempty"` // auto|reduced|manual
	UDPOtherTimeout          *int64                     `json:"udp_other_timeout,omitempty"`
	UDPStreamTimeout         *int64                     `json:"udp_stream_timeout,omitempty"`
	UPnPEnabled              *bool                      `json:"upnp_enabled"`
	UPnPNATPmpEnabled        *bool                      `json:"upnp_nat_pmp_enabled"`
	UPnPSecureMode           *bool                      `json:"upnp_secure_mode"`
	UPnPWANInterface         *string                    `json:"upnp_wan_interface,omitempty"` // WAN[2-9]?
	UnbindWANMonitors        *bool                      `json:"unbind_wan_monitors"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Usg) MarshalJSON() ([]byte, error) {
	type Alias Usg
	src.ArpCacheTimeout = nonZero(src.ArpCacheTimeout)
	src.BroadcastPing = orZero(src.BroadcastPing)
	src.DHCPDHostfileUpdate = orZero(src.DHCPDHostfileUpdate)
	src.DHCPDUseDNSmasq = orZero(src.DHCPDUseDNSmasq)
	src.DHCPRelayAgentsPackets = orZero(src.DHCPRelayAgentsPackets)
	src.DNSmasqAllServers = orZero(src.DNSmasqAllServers)
	src.EchoServer = nonZero(src.EchoServer)
	src.FtpModule = orZero(src.FtpModule)
	src.GreModule = orZero(src.GreModule)
	src.H323Module = orZero(src.H323Module)
	src.ICMPTimeout = nonZero(src.ICMPTimeout)
	src.LldpEnableAll = orZero(src.LldpEnableAll)
	src.MssClamp = nonZero(src.MssClamp)
	src.OffloadAccounting = orZero(src.OffloadAccounting)
	src.OffloadL2Blocking = orZero(src.OffloadL2Blocking)
	src.OffloadSch = orZero(src.OffloadSch)
	src.OtherTimeout = nonZero(src.OtherTimeout)
	src.PptpModule = orZero(src.PptpModule)
	src.ReceiveRedirects = orZero(src.ReceiveRedirects)
	src.SendRedirects = orZero(src.SendRedirects)
	src.SipModule = orZero(src.SipModule)
	src.SynCookies = orZero(src.SynCookies)
	src.TCPCloseTimeout = nonZero(src.TCPCloseTimeout)
	src.TCPCloseWaitTimeout = nonZero(src.TCPCloseWaitTimeout)
	src.TCPEstablishedTimeout = nonZero(src.TCPEstablishedTimeout)
	src.TCPFinWaitTimeout = nonZero(src.TCPFinWaitTimeout)
	src.TCPLastAckTimeout = nonZero(src.TCPLastAckTimeout)
	src.TCPSynRecvTimeout = nonZero(src.TCPSynRecvTimeout)
	src.TCPSynSentTimeout = nonZero(src.TCPSynSentTimeout)
	src.TCPTimeWaitTimeout = nonZero(src.TCPTimeWaitTimeout)
	src.TFTPModule = orZero(src.TFTPModule)
	src.TimeoutSettingPreference = nonZero(src.TimeoutSettingPreference)
	src.UDPOtherTimeout = nonZero(src.UDPOtherTimeout)
	src.UDPStreamTimeout = nonZero(src.UDPStreamTimeout)
	src.UPnPEnabled = orZero(src.UPnPEnabled)
	src.UPnPNATPmpEnabled = orZero(src.UPnPNATPmpEnabled)
	src.UPnPSecureMode = orZero(src.UPnPSecureMode)
	src.UPnPWANInterface = nonZero(src.UPnPWANInterface)
	src.UnbindWANMonitors = orZero(src.UnbindWANMonitors)
	return json.Marshal((*Alias)(&src))
}

func (dst *Usg) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Usg
	aux := &struct {
		ArpCacheBaseReachable *types.Number `json:"arp_cache_base_reachable"`
		DHCPRelayHopCount     *types.Number `json:"dhcp_relay_hop_count"`
		DHCPRelayMaxSize      *types.Number `json:"dhcp_relay_max_size"`
		DHCPRelayPort         *types.Number `json:"dhcp_relay_port"`
		ICMPTimeout           *types.Number `json:"icmp_timeout"`
		MssClampMss           *types.Number `json:"mss_clamp_mss"`
		OtherTimeout          *types.Number `json:"other_timeout"`
		TCPCloseTimeout       *types.Number `json:"tcp_close_timeout"`
		TCPCloseWaitTimeout   *types.Number `json:"tcp_close_wait_timeout"`
		TCPEstablishedTimeout *types.Number `json:"tcp_established_timeout"`
		TCPFinWaitTimeout     *types.Number `json:"tcp_fin_wait_timeout"`
		TCPLastAckTimeout     *types.Number `json:"tcp_last_ack_timeout"`
		TCPSynRecvTimeout     *types.Number `json:"tcp_syn_recv_timeout"`
		TCPSynSentTimeout     *types.Number `json:"tcp_syn_sent_timeout"`
		TCPTimeWaitTimeout    *types.Number `json:"tcp_time_wait_timeout"`
		UDPOtherTimeout       *types.Number `json:"udp_other_timeout"`
		UDPStreamTimeout      *types.Number `json:"udp_stream_timeout"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	// First unmarshal base setting
	if err := json.Unmarshal(b, &dst.BaseSetting); err != nil {
		return fmt.Errorf("unable to unmarshal base setting: %w", err)
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ArpCacheBaseReachable != nil {
		if val, err := aux.ArpCacheBaseReachable.Int64(); err == nil {
			dst.ArpCacheBaseReachable = &val
		} else if string(*aux.ArpCacheBaseReachable) == "" {
			dst.ArpCacheBaseReachable = new(int64)
		}
	}
	if aux.DHCPRelayHopCount != nil {
		if val, err := aux.DHCPRelayHopCount.Int64(); err == nil {
			dst.DHCPRelayHopCount = &val
		} else if string(*aux.DHCPRelayHopCount) == "" {
			dst.DHCPRelayHopCount = new(int64)
		}
	}
	if aux.DHCPRelayMaxSize != nil {
		if val, err := aux.DHCPRelayMaxSize.Int64(); err == nil {
			dst.DHCPRelayMaxSize = &val
		} else if string(*aux.DHCPRelayMaxSize) == "" {
			dst.DHCPRelayMaxSize = new(int64)
		}
	}
	if aux.DHCPRelayPort != nil {
		if val, err := aux.DHCPRelayPort.Int64(); err == nil {
			dst.DHCPRelayPort = &val
		} else if string(*aux.DHCPRelayPort) == "" {
			dst.DHCPRelayPort = new(int64)
		}
	}
	if aux.ICMPTimeout != nil {
		if val, err := aux.ICMPTimeout.Int64(); err == nil {
			dst.ICMPTimeout = &val
		} else if string(*aux.ICMPTimeout) == "" {
			dst.ICMPTimeout = new(int64)
		}
	}
	if aux.MssClampMss != nil {
		if val, err := aux.MssClampMss.Int64(); err == nil {
			dst.MssClampMss = &val
		} else if string(*aux.MssClampMss) == "" {
			dst.MssClampMss = new(int64)
		}
	}
	if aux.OtherTimeout != nil {
		if val, err := aux.OtherTimeout.Int64(); err == nil {
			dst.OtherTimeout = &val
		} else if string(*aux.OtherTimeout) == "" {
			dst.OtherTimeout = new(int64)
		}
	}
	if aux.TCPCloseTimeout != nil {
		if val, err := aux.TCPCloseTimeout.Int64(); err == nil {
			dst.TCPCloseTimeout = &val
		} else if string(*aux.TCPCloseTimeout) == "" {
			dst.TCPCloseTimeout = new(int64)
		}
	}
	if aux.TCPCloseWaitTimeout != nil {
		if val, err := aux.TCPCloseWaitTimeout.Int64(); err == nil {
			dst.TCPCloseWaitTimeout = &val
		} else if string(*aux.TCPCloseWaitTimeout) == "" {
			dst.TCPCloseWaitTimeout = new(int64)
		}
	}
	if aux.TCPEstablishedTimeout != nil {
		if val, err := aux.TCPEstablishedTimeout.Int64(); err == nil {
			dst.TCPEstablishedTimeout = &val
		} else if string(*aux.TCPEstablishedTimeout) == "" {
			dst.TCPEstablishedTimeout = new(int64)
		}
	}
	if aux.TCPFinWaitTimeout != nil {
		if val, err := aux.TCPFinWaitTimeout.Int64(); err == nil {
			dst.TCPFinWaitTimeout = &val
		} else if string(*aux.TCPFinWaitTimeout) == "" {
			dst.TCPFinWaitTimeout = new(int64)
		}
	}
	if aux.TCPLastAckTimeout != nil {
		if val, err := aux.TCPLastAckTimeout.Int64(); err == nil {
			dst.TCPLastAckTimeout = &val
		} else if string(*aux.TCPLastAckTimeout) == "" {
			dst.TCPLastAckTimeout = new(int64)
		}
	}
	if aux.TCPSynRecvTimeout != nil {
		if val, err := aux.TCPSynRecvTimeout.Int64(); err == nil {
			dst.TCPSynRecvTimeout = &val
		} else if string(*aux.TCPSynRecvTimeout) == "" {
			dst.TCPSynRecvTimeout = new(int64)
		}
	}
	if aux.TCPSynSentTimeout != nil {
		if val, err := aux.TCPSynSentTimeout.Int64(); err == nil {
			dst.TCPSynSentTimeout = &val
		} else if string(*aux.TCPSynSentTimeout) == "" {
			dst.TCPSynSentTimeout = new(int64)
		}
	}
	if aux.TCPTimeWaitTimeout != nil {
		if val, err := aux.TCPTimeWaitTimeout.Int64(); err == nil {
			dst.TCPTimeWaitTimeout = &val
		} else if string(*aux.TCPTimeWaitTimeout) == "" {
			dst.TCPTimeWaitTimeout = new(int64)
		}
	}
	if aux.UDPOtherTimeout != nil {
		if val, err := aux.UDPOtherTimeout.Int64(); err == nil {
			dst.UDPOtherTimeout = &val
		} else if string(*aux.UDPOtherTimeout) == "" {
			dst.UDPOtherTimeout = new(int64)
		}
	}
	if aux.UDPStreamTimeout != nil {
		if val, err := aux.UDPStreamTimeout.Int64(); err == nil {
			dst.UDPStreamTimeout = &val
		} else if string(*aux.UDPStreamTimeout) == "" {
			dst.UDPStreamTimeout = new(int64)
		}
	}

	return nil
}

type SettingUsgDNSVerification struct {
	Domain             *string `json:"domain,omitempty"`
	PrimaryDNSServer   *string `json:"primary_dns_server,omitempty"`
	SecondaryDNSServer *string `json:"secondary_dns_server,omitempty"`
	SettingPreference  *string `json:"setting_preference,omitempty"` // auto|manual
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingUsgDNSVerification) MarshalJSON() ([]byte, error) {
	type Alias SettingUsgDNSVerification
	src.Domain = nonZero(src.Domain)
	src.PrimaryDNSServer = nonZero(src.PrimaryDNSServer)
	src.SecondaryDNSServer = nonZero(src.SecondaryDNSServer)
	src.SettingPreference = nonZero(src.SettingPreference)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingUsgDNSVerification) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias SettingUsgDNSVerification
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

// UsgPatch is a partial write of Usg: unset fields are not sent.
type UsgPatch struct {
	ArpCacheBaseReachable    types.Opt[int64]                     `json:"arp_cache_base_reachable,omitzero"` // ^$|^[1-9]{1}[0-9]{0,4}$
	ArpCacheTimeout          types.Opt[string]                    `json:"arp_cache_timeout,omitzero"`        // normal|min-dhcp-lease|custom
	BroadcastPing            types.Opt[bool]                      `json:"broadcast_ping,omitzero"`
	DHCPDHostfileUpdate      types.Opt[bool]                      `json:"dhcpd_hostfile_update,omitzero"`
	DHCPDUseDNSmasq          types.Opt[bool]                      `json:"dhcpd_use_dnsmasq,omitzero"`
	DHCPRelayAgentsPackets   types.Opt[string]                    `json:"dhcp_relay_agents_packets,omitzero"` // append|discard|forward|replace|^$
	DHCPRelayHopCount        types.Opt[int64]                     `json:"dhcp_relay_hop_count,omitzero"`      // ([1-9]|[1-8][0-9]|9[0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|^$
	DHCPRelayMaxSize         types.Opt[int64]                     `json:"dhcp_relay_max_size,omitzero"`       // (6[4-9]|[7-9][0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|1[0-3][0-9]{2}|1400)|^$
	DHCPRelayPort            types.Opt[int64]                     `json:"dhcp_relay_port,omitzero"`           // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]|^$
	DNSVerification          types.Opt[SettingUsgDNSVerification] `json:"dns_verification,omitzero"`
	DNSmasqAllServers        types.Opt[bool]                      `json:"dnsmasq_all_servers,omitzero"`
	EchoServer               types.Opt[string]                    `json:"echo_server,omitzero"` // [^\"\' ]{1,255}
	FtpModule                types.Opt[bool]                      `json:"ftp_module,omitzero"`
	GreModule                types.Opt[bool]                      `json:"gre_module,omitzero"`
	H323Module               types.Opt[bool]                      `json:"h323_module,omitzero"`
	ICMPTimeout              types.Opt[int64]                     `json:"icmp_timeout,omitzero"`
	LldpEnableAll            types.Opt[bool]                      `json:"lldp_enable_all,omitzero"`
	MssClamp                 types.Opt[string]                    `json:"mss_clamp,omitzero"`     // auto|custom|disabled
	MssClampMss              types.Opt[int64]                     `json:"mss_clamp_mss,omitzero"` // [1-9][0-9]{2,3}
	OffloadAccounting        types.Opt[bool]                      `json:"offload_accounting,omitzero"`
	OffloadL2Blocking        types.Opt[bool]                      `json:"offload_l2_blocking,omitzero"`
	OffloadSch               types.Opt[bool]                      `json:"offload_sch,omitzero"`
	OtherTimeout             types.Opt[int64]                     `json:"other_timeout,omitzero"`
	PptpModule               types.Opt[bool]                      `json:"pptp_module,omitzero"`
	ReceiveRedirects         types.Opt[bool]                      `json:"receive_redirects,omitzero"`
	SendRedirects            types.Opt[bool]                      `json:"send_redirects,omitzero"`
	SipModule                types.Opt[bool]                      `json:"sip_module,omitzero"`
	SynCookies               types.Opt[bool]                      `json:"syn_cookies,omitzero"`
	TCPCloseTimeout          types.Opt[int64]                     `json:"tcp_close_timeout,omitzero"`
	TCPCloseWaitTimeout      types.Opt[int64]                     `json:"tcp_close_wait_timeout,omitzero"`
	TCPEstablishedTimeout    types.Opt[int64]                     `json:"tcp_established_timeout,omitzero"`
	TCPFinWaitTimeout        types.Opt[int64]                     `json:"tcp_fin_wait_timeout,omitzero"`
	TCPLastAckTimeout        types.Opt[int64]                     `json:"tcp_last_ack_timeout,omitzero"`
	TCPSynRecvTimeout        types.Opt[int64]                     `json:"tcp_syn_recv_timeout,omitzero"`
	TCPSynSentTimeout        types.Opt[int64]                     `json:"tcp_syn_sent_timeout,omitzero"`
	TCPTimeWaitTimeout       types.Opt[int64]                     `json:"tcp_time_wait_timeout,omitzero"`
	TFTPModule               types.Opt[bool]                      `json:"tftp_module,omitzero"`
	TimeoutSettingPreference types.Opt[string]                    `json:"timeout_setting_preference,omitzero"` // auto|reduced|manual
	UDPOtherTimeout          types.Opt[int64]                     `json:"udp_other_timeout,omitzero"`
	UDPStreamTimeout         types.Opt[int64]                     `json:"udp_stream_timeout,omitzero"`
	UPnPEnabled              types.Opt[bool]                      `json:"upnp_enabled,omitzero"`
	UPnPNATPmpEnabled        types.Opt[bool]                      `json:"upnp_nat_pmp_enabled,omitzero"`
	UPnPSecureMode           types.Opt[bool]                      `json:"upnp_secure_mode,omitzero"`
	UPnPWANInterface         types.Opt[string]                    `json:"upnp_wan_interface,omitzero"` // WAN[2-9]?
	UnbindWANMonitors        types.Opt[bool]                      `json:"unbind_wan_monitors,omitzero"`
}

// SettingKey implements Patch.
func (*UsgPatch) SettingKey() string { return "usg" }
