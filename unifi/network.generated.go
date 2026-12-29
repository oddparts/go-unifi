// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type Network struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AuthKey                       *string                      `json:"x_auth_key,omitempty"`
	AutoScaleEnabled              *bool                        `json:"auto_scale_enabled"`
	CaCrt                         *string                      `json:"x_ca_crt,omitempty"`
	CaKey                         *string                      `json:"x_ca_key,omitempty"`
	DHCPDBootEnabled              *bool                        `json:"dhcpd_boot_enabled"`
	DHCPDBootFilename             *string                      `json:"dhcpd_boot_filename,omitempty"` // .{1,256}
	DHCPDBootServer               *string                      `json:"dhcpd_boot_server"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|[a-zA-Z0-9-]{1,63}|^$
	DHCPDConflictChecking         *bool                        `json:"dhcpd_conflict_checking"`
	DHCPDDNS1                     *string                      `json:"dhcpd_dns_1,omitempty"`
	DHCPDDNS2                     *string                      `json:"dhcpd_dns_2,omitempty"`
	DHCPDDNS3                     *string                      `json:"dhcpd_dns_3,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                     *string                      `json:"dhcpd_dns_4,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled               *bool                        `json:"dhcpd_dns_enabled"`
	DHCPDEnabled                  *bool                        `json:"dhcpd_enabled"`
	DHCPDGateway                  *string                      `json:"dhcpd_gateway,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDGatewayEnabled           *bool                        `json:"dhcpd_gateway_enabled"`
	DHCPDIP1                      *string                      `json:"dhcpd_ip_1"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2                      *string                      `json:"dhcpd_ip_2"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3                      *string                      `json:"dhcpd_ip_3"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDLeaseTime                *int64                       `json:"dhcpd_leasetime,omitempty"`
	DHCPDMAC1                     *string                      `json:"dhcpd_mac_1"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2                     *string                      `json:"dhcpd_mac_2"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3                     *string                      `json:"dhcpd_mac_3"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDNtp1                     *string                      `json:"dhcpd_ntp_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtp2                     *string                      `json:"dhcpd_ntp_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtpEnabled               *bool                        `json:"dhcpd_ntp_enabled"`
	DHCPDStart                    *string                      `json:"dhcpd_start,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                     *string                      `json:"dhcpd_stop,omitempty"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDTFTPServer               *string                      `json:"dhcpd_tftp_server,omitempty"`
	DHCPDTimeOffset               *int64                       `json:"dhcpd_time_offset,omitempty"` // ^0$|^-?([1-9]([0-9]{1,3})?|[1-7][0-9]{4}|[8][0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	DHCPDTimeOffsetEnabled        *bool                        `json:"dhcpd_time_offset_enabled"`
	DHCPDUnifiController          *string                      `json:"dhcpd_unifi_controller,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDV6AllowSlaac             *bool                        `json:"dhcpdv6_allow_slaac"`
	DHCPDV6DNS1                   *string                      `json:"dhcpdv6_dns_1,omitempty"`
	DHCPDV6DNS2                   *string                      `json:"dhcpdv6_dns_2,omitempty"`
	DHCPDV6DNS3                   *string                      `json:"dhcpdv6_dns_3,omitempty"`
	DHCPDV6DNS4                   *string                      `json:"dhcpdv6_dns_4,omitempty"`
	DHCPDV6DNSAuto                *bool                        `json:"dhcpdv6_dns_auto"`
	DHCPDV6Enabled                *bool                        `json:"dhcpdv6_enabled"`
	DHCPDV6LeaseTime              *int64                       `json:"dhcpdv6_leasetime,omitempty"`
	DHCPDV6Start                  *string                      `json:"dhcpdv6_start,omitempty"`
	DHCPDV6Stop                   *string                      `json:"dhcpdv6_stop,omitempty"`
	DHCPDWPAdUrl                  *string                      `json:"dhcpd_wpad_url,omitempty"`
	DHCPDWins1                    *string                      `json:"dhcpd_wins_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWins2                    *string                      `json:"dhcpd_wins_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWinsEnabled              *bool                        `json:"dhcpd_wins_enabled"`
	DHCPRelayEnabled              *bool                        `json:"dhcp_relay_enabled"`
	DHCPRelayServers              []string                     `json:"dhcp_relay_servers,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPguardEnabled              *bool                        `json:"dhcpguard_enabled"`
	DPIEnabled                    *bool                        `json:"dpi_enabled"`
	DPIgroupID                    *string                      `json:"dpigroup_id"` // [\d\w-]+|^$
	DhKey                         *string                      `json:"x_dh_key,omitempty"`
	DomainName                    *string                      `json:"domain_name,omitempty"` // (?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^$|[a-zA-Z0-9-]{1,63}
	Enabled                       bool                         `json:"enabled"`
	ExposedToSiteVPN              *bool                        `json:"exposed_to_site_vpn"`
	FirewallZoneID                *string                      `json:"firewall_zone_id,omitempty"`
	GatewayDevice                 *string                      `json:"gateway_device"`         // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	GatewayType                   *string                      `json:"gateway_type,omitempty"` // default|switch
	IGMPFastleave                 *bool                        `json:"igmp_fastleave"`
	IGMPFloodUnknownMulticast     *bool                        `json:"igmp_flood_unknown_multicast"`
	IGMPGroupmembership           *int64                       `json:"igmp_groupmembership,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPMaxresponse               *int64                       `json:"igmp_maxresponse,omitempty"`     // [1-9]|1[0-9]|2[0-5]|^$
	IGMPMcrtrexpiretime           *int64                       `json:"igmp_mcrtrexpiretime,omitempty"` // [0-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPProxyDownstreamNetworkIDs []string                     `json:"igmp_proxy_downstream_networkconf_ids,omitempty"`
	IGMPProxyFor                  *string                      `json:"igmp_proxy_for,omitempty"` // all|some|none
	IGMPProxyUpstream             *bool                        `json:"igmp_proxy_upstream"`
	IGMPQuerierSwitches           []NetworkIGMPQuerierSwitches `json:"igmp_querier_switches,omitempty"`
	IGMPSnooping                  *bool                        `json:"igmp_snooping"`
	IGMPSuppression               *bool                        `json:"igmp_supression"`
	IPAliases                     []string                     `json:"ip_aliases,omitempty"`     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	IPSecDhGroup                  *int64                       `json:"ipsec_dh_group,omitempty"` // 2|5|14|15|16|19|20|21|25|26
	IPSecDynamicRouting           *bool                        `json:"ipsec_dynamic_routing"`
	IPSecEncryption               *string                      `json:"ipsec_encryption,omitempty"`     // aes128|aes192|aes256|3des
	IPSecEspDhGroup               *int64                       `json:"ipsec_esp_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecEspEncryption            *string                      `json:"ipsec_esp_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecEspHash                  *string                      `json:"ipsec_esp_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecEspLifetime              *int64                       `json:"ipsec_esp_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecHash                     *string                      `json:"ipsec_hash,omitempty"`           // sha1|md5|sha256|sha384|sha512
	IPSecIkeDhGroup               *int64                       `json:"ipsec_ike_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecIkeEncryption            *string                      `json:"ipsec_ike_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecIkeHash                  *string                      `json:"ipsec_ike_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecIkeLifetime              *int64                       `json:"ipsec_ike_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecInterface                *string                      `json:"ipsec_interface,omitempty"`      // wan[2-9]?
	IPSecKeyExchange              *string                      `json:"ipsec_key_exchange,omitempty"`   // ikev1|ikev2
	IPSecLocalIDentifier          *string                      `json:"ipsec_local_identifier,omitempty"`
	IPSecLocalIDentifierEnabled   *bool                        `json:"ipsec_local_identifier_enabled"`
	IPSecLocalIP                  *string                      `json:"ipsec_local_ip,omitempty"` // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	IPSecPeerIP                   *string                      `json:"ipsec_peer_ip,omitempty"`
	IPSecPfs                      *bool                        `json:"ipsec_pfs"`
	IPSecPreSharedKey             *string                      `json:"x_ipsec_pre_shared_key,omitempty"` // [^\"\' ]+
	IPSecProfile                  *string                      `json:"ipsec_profile,omitempty"`          // customized|azure_dynamic|azure_static
	IPSecRemoteIDentifier         *string                      `json:"ipsec_remote_identifier,omitempty"`
	IPSecRemoteIDentifierEnabled  *bool                        `json:"ipsec_remote_identifier_enabled"`
	IPSecSeparateIkev2Networks    *bool                        `json:"ipsec_separate_ikev2_networks"`
	IPSecTunnelIP                 *string                      `json:"ipsec_tunnel_ip,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPSecTunnelIPEnabled          *bool                        `json:"ipsec_tunnel_ip_enabled"`
	IPSubnet                      *string                      `json:"ip_subnet,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPV6Aliases                   []string                     `json:"ipv6_aliases,omitempty"`
	IPV6ClientAddressAssignment   *string                      `json:"ipv6_client_address_assignment,omitempty"` // slaac|dhcpv6
	IPV6InterfaceType             *string                      `json:"ipv6_interface_type,omitempty"`            // static|pd|single_network|none
	IPV6PDAutoPrefixidEnabled     *bool                        `json:"ipv6_pd_auto_prefixid_enabled"`
	IPV6PDInterface               *string                      `json:"ipv6_pd_interface,omitempty"` // wan[2-9]?
	IPV6PDPrefixid                *string                      `json:"ipv6_pd_prefixid"`            // ^$|[a-fA-F0-9]{1,4}
	IPV6PDStart                   *string                      `json:"ipv6_pd_start,omitempty"`
	IPV6PDStop                    *string                      `json:"ipv6_pd_stop,omitempty"`
	IPV6RaEnabled                 *bool                        `json:"ipv6_ra_enabled"`
	IPV6RaPreferredLifetime       *int64                       `json:"ipv6_ra_preferred_lifetime,omitempty"` // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6RaPriority                *string                      `json:"ipv6_ra_priority,omitempty"`           // high|medium|low
	IPV6RaValidLifetime           *int64                       `json:"ipv6_ra_valid_lifetime,omitempty"`     // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6SettingPreference         *string                      `json:"ipv6_setting_preference,omitempty"`    // auto|manual
	IPV6SingleNetworkInterface    *string                      `json:"ipv6_single_network_interface,omitempty"`
	IPV6Subnet                    *string                      `json:"ipv6_subnet,omitempty"`
	IPV6WANDelegationType         *string                      `json:"ipv6_wan_delegation_type,omitempty"` // pd|single_network|none
	InterfaceMtu                  *int64                       `json:"interface_mtu,omitempty"`            // ^(6[89]|[7-9][0-9]|[1-9][0-9]{2,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-6])$
	InterfaceMtuEnabled           *bool                        `json:"interface_mtu_enabled"`
	InternetAccessEnabled         *bool                        `json:"internet_access_enabled"`
	IsNAT                         *bool                        `json:"is_nat"`
	IsWifiTethering               *bool                        `json:"is_wifi_tethering"`
	L2TpAllowWeakCiphers          *bool                        `json:"l2tp_allow_weak_ciphers"`
	L2TpInterface                 *string                      `json:"l2tp_interface,omitempty"`            // wan[2-9]?
	L2TpLocalWANIP                *string                      `json:"l2tp_local_wan_ip,omitempty"`         // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	L3InterfaceType               *string                      `json:"l3_interface_type,omitempty"`         // vlan|port|lag
	LocalPort                     *int64                       `json:"local_port,omitempty"`                // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	LocalVPNNetworkIDs            []string                     `json:"local_vpn_networkconf_ids,omitempty"` // [\d\w-]+|^$
	LocalVPNSubnets               []string                     `json:"local_vpn_subnets,omitempty"`         // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	LocalVPNSubnetsMode           *string                      `json:"local_vpn_subnets_mode,omitempty"`    // all|selected_networks|custom
	LteLanEnabled                 *bool                        `json:"lte_lan_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	LteLanEnabledDevices []string `json:"lte_lan_enabled_devices,omitempty"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	MACOverride          *string  `json:"mac_override"`                      // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	MACOverrideEnabled   *bool    `json:"mac_override_enabled"`
	// Multicast DNS on this network. The controller stores and returns it (measured on 10.6.101) but publishes no schema for it, so it carries no validation.
	MdnsEnabled                    *bool                           `json:"mdns_enabled"`
	MssClamp                       *string                         `json:"mss_clamp,omitempty"`          // auto|custom|disabled
	MssClampIPV6                   *string                         `json:"mss_clamp_ipv6,omitempty"`     // auto|custom|disabled
	MssClampMss                    *int64                          `json:"mss_clamp_mss,omitempty"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6                *int64                          `json:"mss_clamp_mss_ipv6,omitempty"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	NATOutboundIPAddresses         []NetworkNATOutboundIPAddresses `json:"nat_outbound_ip_addresses,omitempty"`
	Name                           *string                         `json:"name,omitempty"`         // .{1,128}
	NetworkGroup                   *string                         `json:"networkgroup,omitempty"` // LAN[2-8]?
	NetworkIsolationEnabled        *bool                           `json:"network_isolation_enabled"`
	OpenVPNCompressionDisabled     *bool                           `json:"openvpn_compression_disabled"`
	OpenVPNConfiguration           *string                         `json:"openvpn_configuration,omitempty"`
	OpenVPNConfigurationFilename   *string                         `json:"openvpn_configuration_filename,omitempty"`
	OpenVPNEncryptionCipher        *string                         `json:"openvpn_encryption_cipher,omitempty"` // AES_256_CBC|AES_192_CBC|AES_128_CBC|BF_CBC
	OpenVPNInterface               *string                         `json:"openvpn_interface,omitempty"`         // wan[2-9]?
	OpenVPNLocalAddress            *string                         `json:"openvpn_local_address,omitempty"`     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNLocalPort               *int64                          `json:"openvpn_local_port,omitempty"`        // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	OpenVPNLocalWANIP              *string                         `json:"openvpn_local_wan_ip,omitempty"`      // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNMode                    *string                         `json:"openvpn_mode,omitempty"`              // site-to-site|client|server
	OpenVPNPassword                *string                         `json:"x_openvpn_password,omitempty"`
	OpenVPNRemoteAddress           *string                         `json:"openvpn_remote_address,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNRemoteHost              *string                         `json:"openvpn_remote_host,omitempty"`         // [^\"\' ]+|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNRemotePort              *int64                          `json:"openvpn_remote_port,omitempty"`         // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	OpenVPNSharedSecretKey         *string                         `json:"x_openvpn_shared_secret_key,omitempty"` // [0-9A-Fa-f]{512}
	OpenVPNUsername                *string                         `json:"openvpn_username,omitempty"`
	PptpcPassword                  *string                         `json:"x_pptpc_password,omitempty"` // [^\"\' ]+
	PptpcRequireMppe               *bool                           `json:"pptpc_require_mppe"`
	PptpcRouteDistance             *int64                          `json:"pptpc_route_distance,omitempty"` // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	PptpcServerIP                  *string                         `json:"pptpc_server_ip,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^[a-zA-Z0-9-]{1,63}$
	PptpcUsername                  *string                         `json:"pptpc_username,omitempty"`       // [^\"\' ]+
	Priority                       *int64                          `json:"priority,omitempty"`             // [1-4]
	Purpose                        *string                         `json:"purpose,omitempty"`              // corporate|guest|remote-user-vpn|site-vpn|vlan-only|vpn-client|wan
	RADIUSProfileID                *string                         `json:"radiusprofile_id,omitempty"`
	RemoteSiteID                   *string                         `json:"remote_site_id,omitempty"`
	RemoteSiteSubnets              []string                        `json:"remote_site_subnets,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$|^$
	RemoteVPNDynamicSubnetsEnabled *bool                           `json:"remote_vpn_dynamic_subnets_enabled"`
	RemoteVPNSubnets               []string                        `json:"remote_vpn_subnets,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	ReportWANEvent                 *bool                           `json:"report_wan_event"`
	RequireMschapv2                *bool                           `json:"require_mschapv2"`
	RouteDistance                  *int64                          `json:"route_distance,omitempty"`  // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	RoutedLagIDX                   *int64                          `json:"routed_lag_idx,omitempty"`  // ([0-9]|[1-9][0-9])
	RoutedPortIDX                  *int64                          `json:"routed_port_idx,omitempty"` // ([0-9]|[1-9][0-9])
	SdwanRemoteSiteID              *string                         `json:"sdwan_remote_site_id,omitempty"`
	SdwanUnderlay                  *bool                           `json:"sdwan_underlay"`
	ServerCrt                      *string                         `json:"x_server_crt,omitempty"`
	ServerKey                      *string                         `json:"x_server_key,omitempty"`
	SettingPreference              *string                         `json:"setting_preference,omitempty"` // auto|manual
	SharedClientCrt                *string                         `json:"x_shared_client_crt,omitempty"`
	SharedClientKey                *string                         `json:"x_shared_client_key,omitempty"`
	SingleNetworkLan               *string                         `json:"single_network_lan,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	TaggedNetworkIDs                              []string                  `json:"tagged_networkconf_ids,omitempty"` // [\d\w-]+
	UPnPEnabled                                   *bool                     `json:"upnp_enabled,omitempty"`
	UPnPLanEnabled                                *bool                     `json:"upnp_lan_enabled"`
	UPnPNatPMPEnabled                             *bool                     `json:"upnp_nat_pmp_enabled,omitempty"`
	UPnPSecureMode                                *bool                     `json:"upnp_secure_mode,omitempty"`
	UPnPWANInterface                              *string                   `json:"upnp_wan_interface,omitempty"`
	UidPolicyEnabled                              *bool                     `json:"uid_policy_enabled"`
	UidPolicyName                                 *string                   `json:"uid_policy_name,omitempty"`
	UidPublicGatewayPort                          *int64                    `json:"uid_public_gateway_port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	UidTrafficRulesAllowedIPsAndHostnames         []string                  `json:"uid_traffic_rules_allowed_ips_and_hostnames,omitempty"`
	UidTrafficRulesEnabled                        *bool                     `json:"uid_traffic_rules_enabled"`
	UidVPNCustomRouting                           []string                  `json:"uid_vpn_custom_routing,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	UidVPNDefaultDNSSuffix                        *string                   `json:"uid_vpn_default_dns_suffix,omitempty"`
	UidVPNMasqueradeEnabled                       *bool                     `json:"uid_vpn_masquerade_enabled"`
	UidVPNMaxConnectionTimeSeconds                *int64                    `json:"uid_vpn_max_connection_time_seconds,omitempty"` // ^[1-9][0-9]*$
	UidVPNSyncPublicIP                            *bool                     `json:"uid_vpn_sync_public_ip"`
	UidVPNType                                    *string                   `json:"uid_vpn_type,omitempty"` // openvpn|wireguard
	UidWorkspaceUrl                               *string                   `json:"uid_workspace_url,omitempty"`
	UplinkBand                                    *string                   `json:"uplink_band,omitempty"`       // ng|na|6e
	UplinkIDentity                                *string                   `json:"uplink_identity,omitempty"`   // ^.{0,128}$
	UplinkPassword                                *string                   `json:"x_uplink_password,omitempty"` // ^.{0,256}$
	UplinkSSID                                    *string                   `json:"uplink_ssid,omitempty"`       // ^.{0,32}$
	UplinkSecurity                                *string                   `json:"uplink_security,omitempty"`   // Open|Enhanced Open|WEP|WPA2-Personal|WPA3-Personal|WPA2-Enterprise|WPA3-Enterprise
	UserGroupID                                   *string                   `json:"usergroup_id,omitempty"`
	VLAN                                          *int64                    `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled                                   *bool                     `json:"vlan_enabled"`
	VPNBindingMode                                *string                   `json:"vpn_binding_mode,omitempty"` // static|interface|any
	VPNClientConfigurationRemoteIPOverride        *string                   `json:"vpn_client_configuration_remote_ip_override,omitempty"`
	VPNClientConfigurationRemoteIPOverrideEnabled *bool                     `json:"vpn_client_configuration_remote_ip_override_enabled"`
	VPNClientDefaultRoute                         *bool                     `json:"vpn_client_default_route"`
	VPNClientPullDNS                              *bool                     `json:"vpn_client_pull_dns"`
	VPNProtocol                                   *string                   `json:"vpn_protocol,omitempty"`       // TCP|UDP
	VPNType                                       *string                   `json:"vpn_type,omitempty"`           // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	VrrpIPSubnetGw1                               *string                   `json:"vrrp_ip_subnet_gw1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$
	VrrpIPSubnetGw2                               *string                   `json:"vrrp_ip_subnet_gw2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$
	VrrpVrid                                      *int64                    `json:"vrrp_vrid,omitempty"`          // [1-9]|[1-9][0-9]
	WANDHCPCos                                    *int64                    `json:"wan_dhcp_cos,omitempty"`       // [0-7]|^$
	WANDHCPOptions                                []NetworkWANDHCPOptions   `json:"wan_dhcp_options,omitempty"`
	WANDHCPv6Cos                                  *int64                    `json:"wan_dhcpv6_cos,omitempty"` // [0-7]|^$
	WANDHCPv6Options                              []NetworkWANDHCPv6Options `json:"wan_dhcpv6_options,omitempty"`
	WANDHCPv6PDSize                               *int64                    `json:"wan_dhcpv6_pd_size,omitempty"` // ^(4[89]|5[0-9]|6[0-4])$|^$
	WANDHCPv6PDSizeAuto                           *bool                     `json:"wan_dhcpv6_pd_size_auto"`
	WANDNS1                                       *string                   `json:"wan_dns1,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS2                                       *string                   `json:"wan_dns2,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS3                                       *string                   `json:"wan_dns3"`                     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS4                                       *string                   `json:"wan_dns4"`                     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNSPreference                              *string                   `json:"wan_dns_preference,omitempty"` // auto|manual
	WANDsliteRemoteHost                           *string                   `json:"wan_dslite_remote_host,omitempty"`
	WANDsliteRemoteHostAuto                       *bool                     `json:"wan_dslite_remote_host_auto"`
	WANEgressQOS                                  *int64                    `json:"wan_egress_qos,omitempty"` // [1-7]|^$
	WANEgressQOSEnabled                           *bool                     `json:"wan_egress_qos_enabled,omitempty"`
	WANFailoverPriority                           *int64                    `json:"wan_failover_priority,omitempty"`   // [1-9]
	WANGateway                                    *string                   `json:"wan_gateway,omitempty"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANGatewayV6                                  *string                   `json:"wan_gateway_v6"`                    // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIP                                         *string                   `json:"wan_ip,omitempty"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANIPAliases                                  []string                  `json:"wan_ip_aliases,omitempty"`          // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	WANIPV6                                       *string                   `json:"wan_ipv6"`                          // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS1                                   *string                   `json:"wan_ipv6_dns1,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS2                                   *string                   `json:"wan_ipv6_dns2,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNSPreference                          *string                   `json:"wan_ipv6_dns_preference,omitempty"` // auto|manual
	// Only on UniFi Network 11.1.61 and later.
	WANIPipIPV6Gateway *string `json:"wan_ipip_ipv6_gateway,omitempty"` // ^[A-Za-z0-9:._-]{0,253}$
	// Only on UniFi Network 11.1.61 and later.
	WANIPipIPV6IDentifier *string `json:"wan_ipip_ipv6_identifier,omitempty"` // ^[A-Fa-f0-9:]{0,45}$
	// Only on UniFi Network 11.1.61 and later.
	WANIPipPassword *string `json:"x_wan_ipip_password,omitempty"` // ^.{0,64}$
	// Only on UniFi Network 11.1.61 and later.
	WANIPipUsername         *string                         `json:"wan_ipip_username,omitempty"`       // ^[^"' ]{0,64}$
	WANLoadBalanceType      *string                         `json:"wan_load_balance_type,omitempty"`   // failover-only|weighted
	WANLoadBalanceWeight    *int64                          `json:"wan_load_balance_weight,omitempty"` // ^$|[1-9]|[1-9][0-9]
	WANNetmask              *string                         `json:"wan_netmask,omitempty"`             // ^((128|192|224|240|248|252|254)\.0\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0)|255\.(0|128|192|224|240|248|252|254|255)))))$
	WANNetworkGroup         *string                         `json:"wan_networkgroup,omitempty"`        // WAN[2-9]?|WAN_LTE_FAILOVER
	WANPassword             *string                         `json:"x_wan_password"`                    // [^"' ]+|^$
	WANPppoePasswordEnabled *bool                           `json:"wan_pppoe_password_enabled"`
	WANPppoeRfc4638Enabled  *bool                           `json:"wan_pppoe_rfc4638_enabled"`
	WANPppoeUsernameEnabled *bool                           `json:"wan_pppoe_username_enabled"`
	WANPrefixlen            *int64                          `json:"wan_prefixlen,omitempty"` // ^([1-9]|[1-8][0-9]|9[0-9]|1[01][0-9]|12[0-8])$|^$
	WANProviderCapabilities *NetworkWANProviderCapabilities `json:"wan_provider_capabilities,omitempty"`
	WANSla                  *string                         `json:"wan_sla,omitempty"`
	WANSmartQDownRate       *int64                          `json:"wan_smartq_down_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANSmartQEnabled        *bool                           `json:"wan_smartq_enabled"`
	WANSmartQUpRate         *int64                          `json:"wan_smartq_up_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANType                 *string                         `json:"wan_type,omitempty"`           // disabled|dhcp|static|pppoe|dslite|map-e,hubspoke|map-e,jpix|map-e,ntt|dslite-over-pppoe|ipip,asahi|ipip,jpix|ipip,multifeed|ipip,ntt
	WANTypeV6               *string                         `json:"wan_type_v6,omitempty"`        // disabled|slaac|dhcpv6|static
	WANUsername             *string                         `json:"wan_username"`                 // [^"' ]+|^$
	WANVLAN                 *int64                          `json:"wan_vlan,omitempty"`           // [0-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-4]|^$
	WANVLANEnabled          *bool                           `json:"wan_vlan_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	WANVLANNetworkID                       *string `json:"wan_vlan_networkconf_id"` // [\d\w-]+|^$
	WireguardClientConfigurationFile       *string `json:"wireguard_client_configuration_file,omitempty"`
	WireguardClientConfigurationFilename   *string `json:"wireguard_client_configuration_filename,omitempty"`
	WireguardClientMode                    *string `json:"wireguard_client_mode,omitempty"` // file|manual
	WireguardClientPeerIP                  *string `json:"wireguard_client_peer_ip,omitempty"`
	WireguardClientPeerPort                *int64  `json:"wireguard_client_peer_port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	WireguardClientPeerPublicKey           *string `json:"wireguard_client_peer_public_key,omitempty"`
	WireguardClientPresharedKey            *string `json:"wireguard_client_preshared_key,omitempty"`
	WireguardClientPresharedKeyEnabled     *bool   `json:"wireguard_client_preshared_key_enabled"`
	WireguardInterface                     *string `json:"wireguard_interface,omitempty"`                         // wan[2-9]?
	WireguardInterfaceBindingModeIPVersion *string `json:"wireguard_interface_binding_mode_ip_version,omitempty"` // ^(v4|v6)$
	WireguardLocalWANIP                    *string `json:"wireguard_local_wan_ip,omitempty"`
	WireguardPrivateKey                    *string `json:"x_wireguard_private_key,omitempty"`
	WireguardPublicKey                     *string `json:"wireguard_public_key,omitempty"`
}

func (dst *Network) UnmarshalJSON(b []byte) error {
	type Alias Network
	aux := &struct {
		DHCPDEnabled                   *types.Bool   `json:"dhcpd_enabled"`
		DHCPDLeaseTime                 *types.Number `json:"dhcpd_leasetime"`
		DHCPDTimeOffset                *types.Number `json:"dhcpd_time_offset"`
		DHCPDV6LeaseTime               *types.Number `json:"dhcpdv6_leasetime"`
		Enabled                        *bool         `json:"enabled"`
		IGMPGroupmembership            *types.Number `json:"igmp_groupmembership"`
		IGMPMaxresponse                *types.Number `json:"igmp_maxresponse"`
		IGMPMcrtrexpiretime            *types.Number `json:"igmp_mcrtrexpiretime"`
		IPSecDhGroup                   *types.Number `json:"ipsec_dh_group"`
		IPSecEspDhGroup                *types.Number `json:"ipsec_esp_dh_group"`
		IPSecIkeDhGroup                *types.Number `json:"ipsec_ike_dh_group"`
		IPV6RaPreferredLifetime        *types.Number `json:"ipv6_ra_preferred_lifetime"`
		IPV6RaValidLifetime            *types.Number `json:"ipv6_ra_valid_lifetime"`
		InterfaceMtu                   *types.Number `json:"interface_mtu"`
		LocalPort                      *types.Number `json:"local_port"`
		MssClampMss                    *types.Number `json:"mss_clamp_mss"`
		MssClampMssIPV6                *types.Number `json:"mss_clamp_mss_ipv6"`
		OpenVPNLocalPort               *types.Number `json:"openvpn_local_port"`
		OpenVPNRemotePort              *types.Number `json:"openvpn_remote_port"`
		PptpcRouteDistance             *types.Number `json:"pptpc_route_distance"`
		Priority                       *types.Number `json:"priority"`
		RouteDistance                  *types.Number `json:"route_distance"`
		RoutedLagIDX                   *types.Number `json:"routed_lag_idx"`
		RoutedPortIDX                  *types.Number `json:"routed_port_idx"`
		UidPublicGatewayPort           *types.Number `json:"uid_public_gateway_port"`
		UidVPNMaxConnectionTimeSeconds *types.Number `json:"uid_vpn_max_connection_time_seconds"`
		VLAN                           *types.Number `json:"vlan"`
		VrrpVrid                       *types.Number `json:"vrrp_vrid"`
		WANDHCPCos                     *types.Number `json:"wan_dhcp_cos"`
		WANDHCPv6Cos                   *types.Number `json:"wan_dhcpv6_cos"`
		WANDHCPv6PDSize                *types.Number `json:"wan_dhcpv6_pd_size"`
		WANEgressQOS                   *types.Number `json:"wan_egress_qos"`
		WANFailoverPriority            *types.Number `json:"wan_failover_priority"`
		WANLoadBalanceWeight           *types.Number `json:"wan_load_balance_weight"`
		WANPrefixlen                   *types.Number `json:"wan_prefixlen"`
		WANSmartQDownRate              *types.Number `json:"wan_smartq_down_rate"`
		WANSmartQUpRate                *types.Number `json:"wan_smartq_up_rate"`
		WANVLAN                        *types.Number `json:"wan_vlan"`
		WireguardClientPeerPort        *types.Number `json:"wireguard_client_peer_port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	dst.DHCPDEnabled = boolPtrValue(aux.DHCPDEnabled)
	if aux.DHCPDLeaseTime != nil {
		if val, err := aux.DHCPDLeaseTime.Int64(); err == nil {
			dst.DHCPDLeaseTime = &val
		} else if string(*aux.DHCPDLeaseTime) == "" {
			dst.DHCPDLeaseTime = new(int64)
		}
	}
	if aux.DHCPDTimeOffset != nil {
		if val, err := aux.DHCPDTimeOffset.Int64(); err == nil {
			dst.DHCPDTimeOffset = &val
		} else if string(*aux.DHCPDTimeOffset) == "" {
			dst.DHCPDTimeOffset = new(int64)
		}
	}
	if aux.DHCPDV6LeaseTime != nil {
		if val, err := aux.DHCPDV6LeaseTime.Int64(); err == nil {
			dst.DHCPDV6LeaseTime = &val
		} else if string(*aux.DHCPDV6LeaseTime) == "" {
			dst.DHCPDV6LeaseTime = new(int64)
		}
	}
	dst.Enabled = emptyBoolToTrue(aux.Enabled)
	if aux.IGMPGroupmembership != nil {
		if val, err := aux.IGMPGroupmembership.Int64(); err == nil {
			dst.IGMPGroupmembership = &val
		} else if string(*aux.IGMPGroupmembership) == "" {
			dst.IGMPGroupmembership = new(int64)
		}
	}
	if aux.IGMPMaxresponse != nil {
		if val, err := aux.IGMPMaxresponse.Int64(); err == nil {
			dst.IGMPMaxresponse = &val
		} else if string(*aux.IGMPMaxresponse) == "" {
			dst.IGMPMaxresponse = new(int64)
		}
	}
	if aux.IGMPMcrtrexpiretime != nil {
		if val, err := aux.IGMPMcrtrexpiretime.Int64(); err == nil {
			dst.IGMPMcrtrexpiretime = &val
		} else if string(*aux.IGMPMcrtrexpiretime) == "" {
			dst.IGMPMcrtrexpiretime = new(int64)
		}
	}
	if aux.IPSecDhGroup != nil {
		if val, err := aux.IPSecDhGroup.Int64(); err == nil {
			dst.IPSecDhGroup = &val
		} else if string(*aux.IPSecDhGroup) == "" {
			dst.IPSecDhGroup = new(int64)
		}
	}
	if aux.IPSecEspDhGroup != nil {
		if val, err := aux.IPSecEspDhGroup.Int64(); err == nil {
			dst.IPSecEspDhGroup = &val
		} else if string(*aux.IPSecEspDhGroup) == "" {
			dst.IPSecEspDhGroup = new(int64)
		}
	}
	if aux.IPSecIkeDhGroup != nil {
		if val, err := aux.IPSecIkeDhGroup.Int64(); err == nil {
			dst.IPSecIkeDhGroup = &val
		} else if string(*aux.IPSecIkeDhGroup) == "" {
			dst.IPSecIkeDhGroup = new(int64)
		}
	}
	if aux.IPV6RaPreferredLifetime != nil {
		if val, err := aux.IPV6RaPreferredLifetime.Int64(); err == nil {
			dst.IPV6RaPreferredLifetime = &val
		} else if string(*aux.IPV6RaPreferredLifetime) == "" {
			dst.IPV6RaPreferredLifetime = new(int64)
		}
	}
	if aux.IPV6RaValidLifetime != nil {
		if val, err := aux.IPV6RaValidLifetime.Int64(); err == nil {
			dst.IPV6RaValidLifetime = &val
		} else if string(*aux.IPV6RaValidLifetime) == "" {
			dst.IPV6RaValidLifetime = new(int64)
		}
	}
	if aux.InterfaceMtu != nil {
		if val, err := aux.InterfaceMtu.Int64(); err == nil {
			dst.InterfaceMtu = &val
		} else if string(*aux.InterfaceMtu) == "" {
			dst.InterfaceMtu = new(int64)
		}
	}
	if aux.LocalPort != nil {
		if val, err := aux.LocalPort.Int64(); err == nil {
			dst.LocalPort = &val
		} else if string(*aux.LocalPort) == "" {
			dst.LocalPort = new(int64)
		}
	}
	if aux.MssClampMss != nil {
		if val, err := aux.MssClampMss.Int64(); err == nil {
			dst.MssClampMss = &val
		} else if string(*aux.MssClampMss) == "" {
			dst.MssClampMss = new(int64)
		}
	}
	if aux.MssClampMssIPV6 != nil {
		if val, err := aux.MssClampMssIPV6.Int64(); err == nil {
			dst.MssClampMssIPV6 = &val
		} else if string(*aux.MssClampMssIPV6) == "" {
			dst.MssClampMssIPV6 = new(int64)
		}
	}
	if aux.OpenVPNLocalPort != nil {
		if val, err := aux.OpenVPNLocalPort.Int64(); err == nil {
			dst.OpenVPNLocalPort = &val
		} else if string(*aux.OpenVPNLocalPort) == "" {
			dst.OpenVPNLocalPort = new(int64)
		}
	}
	if aux.OpenVPNRemotePort != nil {
		if val, err := aux.OpenVPNRemotePort.Int64(); err == nil {
			dst.OpenVPNRemotePort = &val
		} else if string(*aux.OpenVPNRemotePort) == "" {
			dst.OpenVPNRemotePort = new(int64)
		}
	}
	if aux.PptpcRouteDistance != nil {
		if val, err := aux.PptpcRouteDistance.Int64(); err == nil {
			dst.PptpcRouteDistance = &val
		} else if string(*aux.PptpcRouteDistance) == "" {
			dst.PptpcRouteDistance = new(int64)
		}
	}
	if aux.Priority != nil {
		if val, err := aux.Priority.Int64(); err == nil {
			dst.Priority = &val
		} else if string(*aux.Priority) == "" {
			dst.Priority = new(int64)
		}
	}
	if aux.RouteDistance != nil {
		if val, err := aux.RouteDistance.Int64(); err == nil {
			dst.RouteDistance = &val
		} else if string(*aux.RouteDistance) == "" {
			dst.RouteDistance = new(int64)
		}
	}
	if aux.RoutedLagIDX != nil {
		if val, err := aux.RoutedLagIDX.Int64(); err == nil {
			dst.RoutedLagIDX = &val
		} else if string(*aux.RoutedLagIDX) == "" {
			dst.RoutedLagIDX = new(int64)
		}
	}
	if aux.RoutedPortIDX != nil {
		if val, err := aux.RoutedPortIDX.Int64(); err == nil {
			dst.RoutedPortIDX = &val
		} else if string(*aux.RoutedPortIDX) == "" {
			dst.RoutedPortIDX = new(int64)
		}
	}
	if aux.UidPublicGatewayPort != nil {
		if val, err := aux.UidPublicGatewayPort.Int64(); err == nil {
			dst.UidPublicGatewayPort = &val
		} else if string(*aux.UidPublicGatewayPort) == "" {
			dst.UidPublicGatewayPort = new(int64)
		}
	}
	if aux.UidVPNMaxConnectionTimeSeconds != nil {
		if val, err := aux.UidVPNMaxConnectionTimeSeconds.Int64(); err == nil {
			dst.UidVPNMaxConnectionTimeSeconds = &val
		} else if string(*aux.UidVPNMaxConnectionTimeSeconds) == "" {
			dst.UidVPNMaxConnectionTimeSeconds = new(int64)
		}
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			dst.VLAN = new(int64)
		}
	}
	if aux.VrrpVrid != nil {
		if val, err := aux.VrrpVrid.Int64(); err == nil {
			dst.VrrpVrid = &val
		} else if string(*aux.VrrpVrid) == "" {
			dst.VrrpVrid = new(int64)
		}
	}
	if aux.WANDHCPCos != nil {
		if val, err := aux.WANDHCPCos.Int64(); err == nil {
			dst.WANDHCPCos = &val
		} else if string(*aux.WANDHCPCos) == "" {
			dst.WANDHCPCos = new(int64)
		}
	}
	if aux.WANDHCPv6Cos != nil {
		if val, err := aux.WANDHCPv6Cos.Int64(); err == nil {
			dst.WANDHCPv6Cos = &val
		} else if string(*aux.WANDHCPv6Cos) == "" {
			dst.WANDHCPv6Cos = new(int64)
		}
	}
	if aux.WANDHCPv6PDSize != nil {
		if val, err := aux.WANDHCPv6PDSize.Int64(); err == nil {
			dst.WANDHCPv6PDSize = &val
		} else if string(*aux.WANDHCPv6PDSize) == "" {
			dst.WANDHCPv6PDSize = new(int64)
		}
	}
	if aux.WANEgressQOS != nil {
		if val, err := aux.WANEgressQOS.Int64(); err == nil {
			dst.WANEgressQOS = &val
		} else if string(*aux.WANEgressQOS) == "" {
			dst.WANEgressQOS = new(int64)
		}
	}
	if aux.WANFailoverPriority != nil {
		if val, err := aux.WANFailoverPriority.Int64(); err == nil {
			dst.WANFailoverPriority = &val
		} else if string(*aux.WANFailoverPriority) == "" {
			dst.WANFailoverPriority = new(int64)
		}
	}
	if aux.WANLoadBalanceWeight != nil {
		if val, err := aux.WANLoadBalanceWeight.Int64(); err == nil {
			dst.WANLoadBalanceWeight = &val
		} else if string(*aux.WANLoadBalanceWeight) == "" {
			dst.WANLoadBalanceWeight = new(int64)
		}
	}
	if aux.WANPrefixlen != nil {
		if val, err := aux.WANPrefixlen.Int64(); err == nil {
			dst.WANPrefixlen = &val
		} else if string(*aux.WANPrefixlen) == "" {
			dst.WANPrefixlen = new(int64)
		}
	}
	if aux.WANSmartQDownRate != nil {
		if val, err := aux.WANSmartQDownRate.Int64(); err == nil {
			dst.WANSmartQDownRate = &val
		} else if string(*aux.WANSmartQDownRate) == "" {
			dst.WANSmartQDownRate = new(int64)
		}
	}
	if aux.WANSmartQUpRate != nil {
		if val, err := aux.WANSmartQUpRate.Int64(); err == nil {
			dst.WANSmartQUpRate = &val
		} else if string(*aux.WANSmartQUpRate) == "" {
			dst.WANSmartQUpRate = new(int64)
		}
	}
	if aux.WANVLAN != nil {
		if val, err := aux.WANVLAN.Int64(); err == nil {
			dst.WANVLAN = &val
		} else if string(*aux.WANVLAN) == "" {
			dst.WANVLAN = new(int64)
		}
	}
	if aux.WireguardClientPeerPort != nil {
		if val, err := aux.WireguardClientPeerPort.Int64(); err == nil {
			dst.WireguardClientPeerPort = &val
		} else if string(*aux.WireguardClientPeerPort) == "" {
			dst.WireguardClientPeerPort = new(int64)
		}
	}

	return nil
}

type NetworkIGMPQuerierSwitches struct {
	QuerierAddress *string `json:"querier_address"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	SwitchMAC      *string `json:"switch_mac,omitempty"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src NetworkIGMPQuerierSwitches) MarshalJSON() ([]byte, error) {
	type Alias NetworkIGMPQuerierSwitches
	src.QuerierAddress = orZero(src.QuerierAddress)
	return json.Marshal((*Alias)(&src))
}

func (dst *NetworkIGMPQuerierSwitches) UnmarshalJSON(b []byte) error {
	type Alias NetworkIGMPQuerierSwitches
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

type NetworkNATOutboundIPAddresses struct {
	IPAddress       *string  `json:"ip_address"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	IPAddressPool   []string `json:"ip_address_pool,omitempty"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Mode            *string  `json:"mode,omitempty"`              // all|ip_address|ip_address_pool
	WANNetworkGroup *string  `json:"wan_network_group,omitempty"` // WAN[2-9]?
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src NetworkNATOutboundIPAddresses) MarshalJSON() ([]byte, error) {
	type Alias NetworkNATOutboundIPAddresses
	src.IPAddress = orZero(src.IPAddress)
	return json.Marshal((*Alias)(&src))
}

func (dst *NetworkNATOutboundIPAddresses) UnmarshalJSON(b []byte) error {
	type Alias NetworkNATOutboundIPAddresses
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

type NetworkWANDHCPOptions struct {
	OptionNumber *int64  `json:"optionNumber,omitempty"` // ([1-9]|[1-8][0-9]|9[0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-4])
	Value        *string `json:"value,omitempty"`
}

func (dst *NetworkWANDHCPOptions) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANDHCPOptions
	aux := &struct {
		OptionNumber *types.Number `json:"optionNumber"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.OptionNumber != nil {
		if val, err := aux.OptionNumber.Int64(); err == nil {
			dst.OptionNumber = &val
		} else if string(*aux.OptionNumber) == "" {
			dst.OptionNumber = new(int64)
		}
	}

	return nil
}

type NetworkWANDHCPv6Options struct {
	OptionNumber *int64  `json:"optionNumber,omitempty"` // (1|11|15|16|17)
	Value        *string `json:"value,omitempty"`
}

func (dst *NetworkWANDHCPv6Options) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANDHCPv6Options
	aux := &struct {
		OptionNumber *types.Number `json:"optionNumber"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.OptionNumber != nil {
		if val, err := aux.OptionNumber.Int64(); err == nil {
			dst.OptionNumber = &val
		} else if string(*aux.OptionNumber) == "" {
			dst.OptionNumber = new(int64)
		}
	}

	return nil
}

type NetworkWANProviderCapabilities struct {
	DownloadKilobitsPerSecond *int64 `json:"download_kilobits_per_second,omitempty"` // ^[1-9][0-9]*$
	UploadKilobitsPerSecond   *int64 `json:"upload_kilobits_per_second,omitempty"`   // ^[1-9][0-9]*$
}

func (dst *NetworkWANProviderCapabilities) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANProviderCapabilities
	aux := &struct {
		DownloadKilobitsPerSecond *types.Number `json:"download_kilobits_per_second"`
		UploadKilobitsPerSecond   *types.Number `json:"upload_kilobits_per_second"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DownloadKilobitsPerSecond != nil {
		if val, err := aux.DownloadKilobitsPerSecond.Int64(); err == nil {
			dst.DownloadKilobitsPerSecond = &val
		} else if string(*aux.DownloadKilobitsPerSecond) == "" {
			dst.DownloadKilobitsPerSecond = new(int64)
		}
	}
	if aux.UploadKilobitsPerSecond != nil {
		if val, err := aux.UploadKilobitsPerSecond.Int64(); err == nil {
			dst.UploadKilobitsPerSecond = &val
		} else if string(*aux.UploadKilobitsPerSecond) == "" {
			dst.UploadKilobitsPerSecond = new(int64)
		}
	}

	return nil
}

func (c *ApiClient) listNetwork(ctx context.Context, site string, query ...map[string]string) ([]Network, error) {
	return envelopeList[Network](ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf", site), query...)
}

func (c *ApiClient) GetNetwork(ctx context.Context, site string, id string) (*Network, error) {
	return envelopeOne[Network](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), nil)
}

func (c *ApiClient) CreateNetwork(ctx context.Context, site string, d *Network) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// UpdateNetworkFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateNetworkFields(ctx context.Context, site string, d *Network, fields ...string) (*Network, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, d.ID), d, fields, func() (*Network, error) { return c.GetNetwork(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateNetwork(ctx context.Context, site string, d *Network) (*Network, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, d.ID), d, func() (*Network, error) { return c.GetNetwork(ctx, site, d.ID) })
}

// The wire fields each purpose sends, in order, and the fields sent other
// than as declared. overrides/fields.toml records why.
var (
	networkPurposeFields = map[string][]string{
		PurposeCorporate: {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "networkgroup", "ip_subnet", "vlan", "vlan_enabled", "l3_interface_type", "routed_port_idx", "routed_lag_idx", "domain_name", "auto_scale_enabled", "gateway_type", "internet_access_enabled", "network_isolation_enabled", "setting_preference", "firewall_zone_id", "igmp_snooping", "igmp_fastleave", "igmp_flood_unknown_multicast", "igmp_groupmembership", "igmp_maxresponse", "igmp_mcrtrexpiretime", "igmp_querier_switches", "igmp_supression", "dhcpguard_enabled", "dhcpd_ip_1", "dhcpd_ip_2", "dhcpd_ip_3", "dhcpd_mac_1", "dhcpd_mac_2", "dhcpd_mac_3", "mdns_enabled", "lte_lan_enabled", "upnp_lan_enabled", "ip_aliases", "ipv6_aliases", "nat_outbound_ip_addresses", "mac_override", "mac_override_enabled", "dhcpd_enabled", "dhcpd_start", "dhcpd_stop", "dhcpd_leasetime", "dhcpd_dns_enabled", "dhcpd_dns_1", "dhcpd_dns_2", "dhcpd_dns_3", "dhcpd_dns_4", "dhcpd_gateway_enabled", "dhcpd_gateway", "dhcpd_ntp_enabled", "dhcpd_ntp_1", "dhcpd_ntp_2", "dhcpd_wins_enabled", "dhcpd_wins_1", "dhcpd_wins_2", "dhcpd_time_offset_enabled", "dhcpd_time_offset", "dhcpd_conflict_checking", "dhcpd_boot_enabled", "dhcpd_boot_server", "dhcpd_boot_filename", "dhcpd_tftp_server", "dhcpd_wpad_url", "dhcpd_unifi_controller", "dhcp_relay_enabled", "dhcp_relay_servers", "ipv6_interface_type", "ipv6_client_address_assignment", "ipv6_setting_preference", "ipv6_ra_priority", "ipv6_subnet", "ipv6_ra_enabled", "ipv6_ra_preferred_lifetime", "ipv6_ra_valid_lifetime", "ipv6_pd_interface", "ipv6_pd_prefixid", "ipv6_pd_start", "ipv6_pd_stop", "ipv6_pd_auto_prefixid_enabled", "ipv6_single_network_interface", "single_network_lan", "dhcpdv6_enabled", "dhcpdv6_dns_auto", "dhcpdv6_dns_1", "dhcpdv6_dns_2", "dhcpdv6_dns_3", "dhcpdv6_dns_4", "dhcpdv6_allow_slaac", "dhcpdv6_start", "dhcpdv6_stop", "dhcpdv6_leasetime"},
		PurposeGuest:     {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "networkgroup", "ip_subnet", "vlan", "vlan_enabled", "l3_interface_type", "routed_port_idx", "routed_lag_idx", "domain_name", "auto_scale_enabled", "gateway_type", "internet_access_enabled", "network_isolation_enabled", "setting_preference", "firewall_zone_id", "igmp_snooping", "igmp_fastleave", "igmp_flood_unknown_multicast", "igmp_groupmembership", "igmp_maxresponse", "igmp_mcrtrexpiretime", "igmp_querier_switches", "igmp_supression", "dhcpguard_enabled", "dhcpd_ip_1", "dhcpd_ip_2", "dhcpd_ip_3", "dhcpd_mac_1", "dhcpd_mac_2", "dhcpd_mac_3", "mdns_enabled", "lte_lan_enabled", "upnp_lan_enabled", "ip_aliases", "ipv6_aliases", "nat_outbound_ip_addresses", "mac_override", "mac_override_enabled", "dhcpd_enabled", "dhcpd_start", "dhcpd_stop", "dhcpd_leasetime", "dhcpd_dns_enabled", "dhcpd_dns_1", "dhcpd_dns_2", "dhcpd_dns_3", "dhcpd_dns_4", "dhcpd_gateway_enabled", "dhcpd_gateway", "dhcpd_ntp_enabled", "dhcpd_ntp_1", "dhcpd_ntp_2", "dhcpd_wins_enabled", "dhcpd_wins_1", "dhcpd_wins_2", "dhcpd_time_offset_enabled", "dhcpd_time_offset", "dhcpd_conflict_checking", "dhcpd_boot_enabled", "dhcpd_boot_server", "dhcpd_boot_filename", "dhcpd_tftp_server", "dhcpd_wpad_url", "dhcpd_unifi_controller", "dhcp_relay_enabled", "dhcp_relay_servers", "ipv6_interface_type", "ipv6_client_address_assignment", "ipv6_setting_preference", "ipv6_ra_priority", "ipv6_subnet", "ipv6_ra_enabled", "ipv6_ra_preferred_lifetime", "ipv6_ra_valid_lifetime", "ipv6_pd_interface", "ipv6_pd_prefixid", "ipv6_pd_start", "ipv6_pd_stop", "ipv6_pd_auto_prefixid_enabled", "dhcpdv6_enabled", "dhcpdv6_dns_auto", "dhcpdv6_dns_1", "dhcpdv6_dns_2", "dhcpdv6_dns_3", "dhcpdv6_dns_4", "dhcpdv6_allow_slaac", "dhcpdv6_start", "dhcpdv6_stop", "dhcpdv6_leasetime"},
		PurposeVLANOnly:  {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "networkgroup", "vlan", "vlan_enabled", "igmp_snooping", "network_isolation_enabled", "mdns_enabled", "dhcpguard_enabled", "dhcpd_ip_1", "dhcpd_ip_2", "dhcpd_ip_3", "dhcpd_mac_1", "dhcpd_mac_2", "dhcpd_mac_3"},
		PurposeWAN:       {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "setting_preference", "ipv6_setting_preference", "firewall_zone_id", "wan_type", "wan_type_v6", "wan_networkgroup", "wan_ip", "wan_netmask", "wan_gateway", "wan_ipv6", "wan_gateway_v6", "wan_prefixlen", "wan_username", "x_wan_password", "wan_pppoe_username_enabled", "wan_pppoe_password_enabled", "wan_dslite_remote_host", "wan_dslite_remote_host_auto", "interface_mtu", "interface_mtu_enabled", "wan_vlan_enabled", "wan_vlan", "wan_dhcp_cos", "wan_dhcpv6_cos", "wan_dns1", "wan_dns2", "wan_dns_preference", "wan_ipv6_dns1", "wan_ipv6_dns2", "wan_ipv6_dns_preference", "wan_dhcpv6_pd_size", "wan_dhcpv6_pd_size_auto", "wan_dhcpv6_options", "ipv6_wan_delegation_type", "ipv6_enabled", "wan_egress_qos_enabled", "wan_egress_qos", "wan_smartq_enabled", "wan_smartq_up_rate", "wan_smartq_down_rate", "mss_clamp", "mss_clamp_mss", "mss_clamp_ipv6", "mss_clamp_mss_ipv6", "upnp_enabled", "upnp_wan_interface", "upnp_nat_pmp_enabled", "upnp_secure_mode", "wan_load_balance_type", "wan_load_balance_weight", "wan_failover_priority", "wan_sla", "wan_pppoe_rfc4638_enabled", "sdwan_underlay", "igmp_proxy_for", "igmp_proxy_upstream", "report_wan_event", "wan_ip_aliases", "wan_dhcp_options", "wan_provider_capabilities"},
		PurposeSiteVPN:   {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "vpn_type", "ipsec_interface", "ipsec_peer_ip", "ipsec_local_ip", "ipsec_key_exchange", "x_ipsec_pre_shared_key", "ipsec_profile", "ipsec_encryption", "ipsec_hash", "ipsec_dh_group", "ipsec_ike_encryption", "ipsec_ike_hash", "ipsec_ike_dh_group", "ipsec_ike_lifetime", "ipsec_local_identifier", "ipsec_local_identifier_enabled", "ipsec_remote_identifier", "ipsec_remote_identifier_enabled", "ipsec_separate_ikev2_networks", "ipsec_esp_encryption", "ipsec_esp_hash", "ipsec_esp_dh_group", "ipsec_esp_lifetime", "ipsec_pfs", "ipsec_dynamic_routing", "remote_vpn_subnets", "remote_site_subnets", "route_distance", "ipsec_tunnel_ip", "ipsec_tunnel_ip_enabled", "remote_vpn_dynamic_subnets_enabled", "local_vpn_subnets_mode", "local_vpn_subnets", "local_vpn_networkconf_ids"},
		PurposeVPNClient: {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "ip_subnet", "vpn_type", "firewall_zone_id", "vpn_client_default_route", "vpn_client_pull_dns", "wireguard_client_mode", "wireguard_client_configuration_file", "wireguard_client_configuration_filename", "wireguard_client_peer_ip", "wireguard_client_peer_port", "wireguard_client_peer_public_key", "wireguard_client_preshared_key_enabled", "wireguard_client_preshared_key", "wireguard_interface", "x_wireguard_private_key", "dhcpd_dns_1", "dhcpd_dns_2", "dhcpd_dns_3", "dhcpd_dns_4", "dhcpd_dns_enabled"},
		PurposeUserVPN:   {"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "name", "purpose", "enabled", "setting_preference", "ip_subnet", "vpn_type", "firewall_zone_id", "vpn_binding_mode", "mss_clamp", "mss_clamp_mss", "mss_clamp_ipv6", "mss_clamp_mss_ipv6", "dhcpd_dns_1", "dhcpd_dns_2", "dhcpd_dns_3", "dhcpd_dns_4", "dhcpd_dns_enabled", "dhcpd_start", "dhcpd_stop", "radiusprofile_id", "wireguard_interface", "x_wireguard_private_key", "wireguard_local_wan_ip", "local_port", "wireguard_interface_binding_mode_ip_version", "vpn_client_configuration_remote_ip_override", "vpn_client_configuration_remote_ip_override_enabled", "l2tp_interface", "l2tp_local_wan_ip", "l2tp_allow_weak_ciphers", "x_ipsec_pre_shared_key", "require_mschapv2", "openvpn_interface", "openvpn_local_wan_ip", "openvpn_mode", "openvpn_encryption_cipher", "vpn_protocol", "openvpn_compression_disabled", "x_server_crt", "x_server_key", "x_dh_key", "x_shared_client_key", "x_shared_client_crt", "x_auth_key", "x_ca_crt", "x_ca_key"},
	}
	networkClearableSlots     = map[string]bool{"dhcpd_dns_1": true, "dhcpd_dns_2": true, "dhcpd_dns_3": true, "dhcpd_dns_4": true, "dhcpd_ntp_1": true, "dhcpd_ntp_2": true, "dhcpd_wins_1": true, "dhcpd_wins_2": true, "domain_name": true}
	networkEmptyStringOmitted = map[string]bool{"dhcpd_boot_server": true, "mac_override": true}
	networkAlwaysArrays       = map[string]bool{"dhcp_relay_servers": true, "ip_aliases": true, "ipv6_aliases": true, "nat_outbound_ip_addresses": true, "remote_site_subnets": true, "remote_vpn_subnets": true, "wan_dhcp_options": true, "wan_ip_aliases": true}
)

// LANCreate is a new PurposeCorporate or PurposeGuest network.
type LANCreate struct {
	AutoScaleEnabled            bool                         `json:"auto_scale_enabled"`
	DHCPDBootEnabled            bool                         `json:"dhcpd_boot_enabled"`
	DHCPDBootFilename           *string                      `json:"dhcpd_boot_filename,omitempty"` // .{1,256}
	DHCPDBootServer             string                       `json:"dhcpd_boot_server,omitempty"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|[a-zA-Z0-9-]{1,63}|^$
	DHCPDConflictChecking       bool                         `json:"dhcpd_conflict_checking"`
	DHCPDDNS1                   *string                      `json:"dhcpd_dns_1,omitempty"`
	DHCPDDNS2                   *string                      `json:"dhcpd_dns_2,omitempty"`
	DHCPDDNS3                   *string                      `json:"dhcpd_dns_3,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                   *string                      `json:"dhcpd_dns_4,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled             bool                         `json:"dhcpd_dns_enabled"`
	DHCPDEnabled                bool                         `json:"dhcpd_enabled"`
	DHCPDGateway                *string                      `json:"dhcpd_gateway,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDGatewayEnabled         bool                         `json:"dhcpd_gateway_enabled"`
	DHCPDIP1                    string                       `json:"dhcpd_ip_1"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2                    string                       `json:"dhcpd_ip_2"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3                    string                       `json:"dhcpd_ip_3"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDLeaseTime              *int64                       `json:"dhcpd_leasetime,omitempty"`
	DHCPDMAC1                   string                       `json:"dhcpd_mac_1"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2                   string                       `json:"dhcpd_mac_2"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3                   string                       `json:"dhcpd_mac_3"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDNtp1                   *string                      `json:"dhcpd_ntp_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtp2                   *string                      `json:"dhcpd_ntp_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtpEnabled             bool                         `json:"dhcpd_ntp_enabled"`
	DHCPDStart                  *string                      `json:"dhcpd_start,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                   *string                      `json:"dhcpd_stop,omitempty"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDTFTPServer             *string                      `json:"dhcpd_tftp_server,omitempty"`
	DHCPDTimeOffset             *int64                       `json:"dhcpd_time_offset,omitempty"` // ^0$|^-?([1-9]([0-9]{1,3})?|[1-7][0-9]{4}|[8][0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	DHCPDTimeOffsetEnabled      bool                         `json:"dhcpd_time_offset_enabled"`
	DHCPDUnifiController        *string                      `json:"dhcpd_unifi_controller,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDV6AllowSlaac           bool                         `json:"dhcpdv6_allow_slaac"`
	DHCPDV6DNS1                 *string                      `json:"dhcpdv6_dns_1,omitempty"`
	DHCPDV6DNS2                 *string                      `json:"dhcpdv6_dns_2,omitempty"`
	DHCPDV6DNS3                 *string                      `json:"dhcpdv6_dns_3,omitempty"`
	DHCPDV6DNS4                 *string                      `json:"dhcpdv6_dns_4,omitempty"`
	DHCPDV6DNSAuto              bool                         `json:"dhcpdv6_dns_auto"`
	DHCPDV6Enabled              bool                         `json:"dhcpdv6_enabled"`
	DHCPDV6LeaseTime            *int64                       `json:"dhcpdv6_leasetime,omitempty"`
	DHCPDV6Start                *string                      `json:"dhcpdv6_start,omitempty"`
	DHCPDV6Stop                 *string                      `json:"dhcpdv6_stop,omitempty"`
	DHCPDWPAdUrl                *string                      `json:"dhcpd_wpad_url,omitempty"`
	DHCPDWins1                  *string                      `json:"dhcpd_wins_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWins2                  *string                      `json:"dhcpd_wins_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWinsEnabled            bool                         `json:"dhcpd_wins_enabled"`
	DHCPRelayEnabled            bool                         `json:"dhcp_relay_enabled"`
	DHCPRelayServers            []string                     `json:"dhcp_relay_servers"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPguardEnabled            bool                         `json:"dhcpguard_enabled"`
	DomainName                  *string                      `json:"domain_name,omitempty"` // (?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^$|[a-zA-Z0-9-]{1,63}
	Enabled                     bool                         `json:"enabled"`
	FirewallZoneID              *string                      `json:"firewall_zone_id,omitempty"`
	GatewayType                 *string                      `json:"gateway_type,omitempty"` // default|switch
	IGMPFastleave               bool                         `json:"igmp_fastleave"`
	IGMPFloodUnknownMulticast   bool                         `json:"igmp_flood_unknown_multicast"`
	IGMPGroupmembership         *int64                       `json:"igmp_groupmembership,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPMaxresponse             *int64                       `json:"igmp_maxresponse,omitempty"`     // [1-9]|1[0-9]|2[0-5]|^$
	IGMPMcrtrexpiretime         *int64                       `json:"igmp_mcrtrexpiretime,omitempty"` // [0-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPQuerierSwitches         []NetworkIGMPQuerierSwitches `json:"igmp_querier_switches,omitempty"`
	IGMPSnooping                bool                         `json:"igmp_snooping"`
	IGMPSuppression             bool                         `json:"igmp_supression"`
	IPAliases                   []string                     `json:"ip_aliases"`          // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	IPSubnet                    *string                      `json:"ip_subnet,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPV6Aliases                 []string                     `json:"ipv6_aliases"`
	IPV6ClientAddressAssignment *string                      `json:"ipv6_client_address_assignment,omitempty"` // slaac|dhcpv6
	IPV6InterfaceType           *string                      `json:"ipv6_interface_type,omitempty"`            // static|pd|single_network|none
	IPV6PDAutoPrefixidEnabled   bool                         `json:"ipv6_pd_auto_prefixid_enabled"`
	IPV6PDInterface             *string                      `json:"ipv6_pd_interface,omitempty"` // wan[2-9]?
	IPV6PDPrefixid              string                       `json:"ipv6_pd_prefixid"`            // ^$|[a-fA-F0-9]{1,4}
	IPV6PDStart                 *string                      `json:"ipv6_pd_start,omitempty"`
	IPV6PDStop                  *string                      `json:"ipv6_pd_stop,omitempty"`
	IPV6RaEnabled               bool                         `json:"ipv6_ra_enabled"`
	IPV6RaPreferredLifetime     *int64                       `json:"ipv6_ra_preferred_lifetime,omitempty"` // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6RaPriority              *string                      `json:"ipv6_ra_priority,omitempty"`           // high|medium|low
	IPV6RaValidLifetime         *int64                       `json:"ipv6_ra_valid_lifetime,omitempty"`     // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6SettingPreference       *string                      `json:"ipv6_setting_preference,omitempty"`    // auto|manual
	IPV6SingleNetworkInterface  *string                      `json:"ipv6_single_network_interface,omitempty"`
	IPV6Subnet                  *string                      `json:"ipv6_subnet,omitempty"`
	InternetAccessEnabled       bool                         `json:"internet_access_enabled"`
	L3InterfaceType             *string                      `json:"l3_interface_type,omitempty"` // vlan|port|lag
	LteLanEnabled               bool                         `json:"lte_lan_enabled"`
	MACOverride                 string                       `json:"mac_override,omitempty"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	MACOverrideEnabled          bool                         `json:"mac_override_enabled"`
	// Multicast DNS on this network. The controller stores and returns it (measured on 10.6.101) but publishes no schema for it, so it carries no validation.
	MdnsEnabled             bool                            `json:"mdns_enabled"`
	NATOutboundIPAddresses  []NetworkNATOutboundIPAddresses `json:"nat_outbound_ip_addresses"`
	Name                    *string                         `json:"name,omitempty"`         // .{1,128}
	NetworkGroup            *string                         `json:"networkgroup,omitempty"` // LAN[2-8]?
	NetworkIsolationEnabled bool                            `json:"network_isolation_enabled"`
	RoutedLagIDX            *int64                          `json:"routed_lag_idx,omitempty"`     // ([0-9]|[1-9][0-9])
	RoutedPortIDX           *int64                          `json:"routed_port_idx,omitempty"`    // ([0-9]|[1-9][0-9])
	SettingPreference       *string                         `json:"setting_preference,omitempty"` // auto|manual
	SingleNetworkLan        *string                         `json:"single_network_lan,omitempty"`
	UPnPLanEnabled          bool                            `json:"upnp_lan_enabled"`
	VLAN                    *int64                          `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled             bool                            `json:"vlan_enabled"`
	// Purpose is PurposeCorporate or PurposeGuest; empty means the first.
	Purpose string `json:"-"`
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c LANCreate) MarshalJSON() ([]byte, error) {
	purpose := cmp.Or(c.Purpose, PurposeCorporate)
	switch purpose {
	case PurposeCorporate:
	case PurposeGuest:
		c.IPV6SingleNetworkInterface = nil
		c.SingleNetworkLan = nil
	default:
		return nil, fmt.Errorf("LANCreate cannot create a %q network", purpose)
	}
	c.derive()
	c.DHCPDBootFilename = nonEmpty(c.DHCPDBootFilename)
	c.DHCPDGateway = nonEmpty(c.DHCPDGateway)
	c.DHCPDStart = nonEmpty(c.DHCPDStart)
	c.DHCPDStop = nonEmpty(c.DHCPDStop)
	c.DHCPDTFTPServer = nonEmpty(c.DHCPDTFTPServer)
	c.DHCPDUnifiController = nonEmpty(c.DHCPDUnifiController)
	c.DHCPDV6DNS1 = nonEmpty(c.DHCPDV6DNS1)
	c.DHCPDV6DNS2 = nonEmpty(c.DHCPDV6DNS2)
	c.DHCPDV6DNS3 = nonEmpty(c.DHCPDV6DNS3)
	c.DHCPDV6DNS4 = nonEmpty(c.DHCPDV6DNS4)
	c.DHCPDV6Start = nonEmpty(c.DHCPDV6Start)
	c.DHCPDV6Stop = nonEmpty(c.DHCPDV6Stop)
	c.DHCPDWPAdUrl = nonEmpty(c.DHCPDWPAdUrl)
	c.FirewallZoneID = nonEmpty(c.FirewallZoneID)
	c.GatewayType = nonEmpty(c.GatewayType)
	c.IPSubnet = nonEmpty(c.IPSubnet)
	c.IPV6ClientAddressAssignment = nonEmpty(c.IPV6ClientAddressAssignment)
	c.IPV6InterfaceType = nonEmpty(c.IPV6InterfaceType)
	c.IPV6PDInterface = nonEmpty(c.IPV6PDInterface)
	c.IPV6PDStart = nonEmpty(c.IPV6PDStart)
	c.IPV6PDStop = nonEmpty(c.IPV6PDStop)
	c.IPV6RaPriority = nonEmpty(c.IPV6RaPriority)
	c.IPV6SettingPreference = nonEmpty(c.IPV6SettingPreference)
	c.IPV6SingleNetworkInterface = nonEmpty(c.IPV6SingleNetworkInterface)
	c.IPV6Subnet = nonEmpty(c.IPV6Subnet)
	c.L3InterfaceType = nonEmpty(c.L3InterfaceType)
	c.Name = nonEmpty(c.Name)
	c.NetworkGroup = nonEmpty(c.NetworkGroup)
	c.SettingPreference = nonEmpty(c.SettingPreference)
	c.SingleNetworkLan = nonEmpty(c.SingleNetworkLan)
	c.DHCPRelayServers = emptyIfNil(c.DHCPRelayServers)
	c.IPAliases = emptyIfNil(c.IPAliases)
	c.IPV6Aliases = emptyIfNil(c.IPV6Aliases)
	c.NATOutboundIPAddresses = emptyIfNil(c.NATOutboundIPAddresses)
	type alias LANCreate
	return json.Marshal(struct {
		Purpose string `json:"purpose"`
		alias
	}{
		Purpose: purpose,
		alias:   alias(c),
	})
}

// LANPatch is a partial write of LANCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type LANPatch struct {
	AutoScaleEnabled            Opt[bool]                            `json:"auto_scale_enabled,omitzero"`
	DHCPDBootEnabled            Opt[bool]                            `json:"dhcpd_boot_enabled,omitzero"`
	DHCPDBootFilename           Opt[string]                          `json:"dhcpd_boot_filename,omitzero"` // .{1,256}
	DHCPDBootServer             Opt[string]                          `json:"dhcpd_boot_server,omitzero"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|[a-zA-Z0-9-]{1,63}|^$
	DHCPDConflictChecking       Opt[bool]                            `json:"dhcpd_conflict_checking,omitzero"`
	DHCPDDNS1                   Opt[string]                          `json:"dhcpd_dns_1,omitzero"`
	DHCPDDNS2                   Opt[string]                          `json:"dhcpd_dns_2,omitzero"`
	DHCPDDNS3                   Opt[string]                          `json:"dhcpd_dns_3,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                   Opt[string]                          `json:"dhcpd_dns_4,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled             Opt[bool]                            `json:"dhcpd_dns_enabled,omitzero"`
	DHCPDEnabled                Opt[bool]                            `json:"dhcpd_enabled,omitzero"`
	DHCPDGateway                Opt[string]                          `json:"dhcpd_gateway,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDGatewayEnabled         Opt[bool]                            `json:"dhcpd_gateway_enabled,omitzero"`
	DHCPDIP1                    Opt[string]                          `json:"dhcpd_ip_1,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2                    Opt[string]                          `json:"dhcpd_ip_2,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3                    Opt[string]                          `json:"dhcpd_ip_3,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDLeaseTime              Opt[int64]                           `json:"dhcpd_leasetime,omitzero"`
	DHCPDMAC1                   Opt[string]                          `json:"dhcpd_mac_1,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2                   Opt[string]                          `json:"dhcpd_mac_2,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3                   Opt[string]                          `json:"dhcpd_mac_3,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDNtp1                   Opt[string]                          `json:"dhcpd_ntp_1,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtp2                   Opt[string]                          `json:"dhcpd_ntp_2,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtpEnabled             Opt[bool]                            `json:"dhcpd_ntp_enabled,omitzero"`
	DHCPDStart                  Opt[string]                          `json:"dhcpd_start,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                   Opt[string]                          `json:"dhcpd_stop,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDTFTPServer             Opt[string]                          `json:"dhcpd_tftp_server,omitzero"`
	DHCPDTimeOffset             Opt[int64]                           `json:"dhcpd_time_offset,omitzero"` // ^0$|^-?([1-9]([0-9]{1,3})?|[1-7][0-9]{4}|[8][0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	DHCPDTimeOffsetEnabled      Opt[bool]                            `json:"dhcpd_time_offset_enabled,omitzero"`
	DHCPDUnifiController        Opt[string]                          `json:"dhcpd_unifi_controller,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDV6AllowSlaac           Opt[bool]                            `json:"dhcpdv6_allow_slaac,omitzero"`
	DHCPDV6DNS1                 Opt[string]                          `json:"dhcpdv6_dns_1,omitzero"`
	DHCPDV6DNS2                 Opt[string]                          `json:"dhcpdv6_dns_2,omitzero"`
	DHCPDV6DNS3                 Opt[string]                          `json:"dhcpdv6_dns_3,omitzero"`
	DHCPDV6DNS4                 Opt[string]                          `json:"dhcpdv6_dns_4,omitzero"`
	DHCPDV6DNSAuto              Opt[bool]                            `json:"dhcpdv6_dns_auto,omitzero"`
	DHCPDV6Enabled              Opt[bool]                            `json:"dhcpdv6_enabled,omitzero"`
	DHCPDV6LeaseTime            Opt[int64]                           `json:"dhcpdv6_leasetime,omitzero"`
	DHCPDV6Start                Opt[string]                          `json:"dhcpdv6_start,omitzero"`
	DHCPDV6Stop                 Opt[string]                          `json:"dhcpdv6_stop,omitzero"`
	DHCPDWPAdUrl                Opt[string]                          `json:"dhcpd_wpad_url,omitzero"`
	DHCPDWins1                  Opt[string]                          `json:"dhcpd_wins_1,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWins2                  Opt[string]                          `json:"dhcpd_wins_2,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWinsEnabled            Opt[bool]                            `json:"dhcpd_wins_enabled,omitzero"`
	DHCPRelayEnabled            Opt[bool]                            `json:"dhcp_relay_enabled,omitzero"`
	DHCPRelayServers            OptSlice[string]                     `json:"dhcp_relay_servers,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPguardEnabled            Opt[bool]                            `json:"dhcpguard_enabled,omitzero"`
	DomainName                  Opt[string]                          `json:"domain_name,omitzero"` // (?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^$|[a-zA-Z0-9-]{1,63}
	Enabled                     Opt[bool]                            `json:"enabled,omitzero"`
	FirewallZoneID              Opt[string]                          `json:"firewall_zone_id,omitzero"`
	GatewayType                 Opt[string]                          `json:"gateway_type,omitzero"` // default|switch
	IGMPFastleave               Opt[bool]                            `json:"igmp_fastleave,omitzero"`
	IGMPFloodUnknownMulticast   Opt[bool]                            `json:"igmp_flood_unknown_multicast,omitzero"`
	IGMPGroupmembership         Opt[int64]                           `json:"igmp_groupmembership,omitzero"` // [2-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPMaxresponse             Opt[int64]                           `json:"igmp_maxresponse,omitzero"`     // [1-9]|1[0-9]|2[0-5]|^$
	IGMPMcrtrexpiretime         Opt[int64]                           `json:"igmp_mcrtrexpiretime,omitzero"` // [0-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPQuerierSwitches         OptSlice[NetworkIGMPQuerierSwitches] `json:"igmp_querier_switches,omitzero"`
	IGMPSnooping                Opt[bool]                            `json:"igmp_snooping,omitzero"`
	IGMPSuppression             Opt[bool]                            `json:"igmp_supression,omitzero"`
	IPAliases                   OptSlice[string]                     `json:"ip_aliases,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	IPSubnet                    Opt[string]                          `json:"ip_subnet,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPV6Aliases                 OptSlice[string]                     `json:"ipv6_aliases,omitzero"`
	IPV6ClientAddressAssignment Opt[string]                          `json:"ipv6_client_address_assignment,omitzero"` // slaac|dhcpv6
	IPV6InterfaceType           Opt[string]                          `json:"ipv6_interface_type,omitzero"`            // static|pd|single_network|none
	IPV6PDAutoPrefixidEnabled   Opt[bool]                            `json:"ipv6_pd_auto_prefixid_enabled,omitzero"`
	IPV6PDInterface             Opt[string]                          `json:"ipv6_pd_interface,omitzero"` // wan[2-9]?
	IPV6PDPrefixid              Opt[string]                          `json:"ipv6_pd_prefixid,omitzero"`  // ^$|[a-fA-F0-9]{1,4}
	IPV6PDStart                 Opt[string]                          `json:"ipv6_pd_start,omitzero"`
	IPV6PDStop                  Opt[string]                          `json:"ipv6_pd_stop,omitzero"`
	IPV6RaEnabled               Opt[bool]                            `json:"ipv6_ra_enabled,omitzero"`
	IPV6RaPreferredLifetime     Opt[int64]                           `json:"ipv6_ra_preferred_lifetime,omitzero"` // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6RaPriority              Opt[string]                          `json:"ipv6_ra_priority,omitzero"`           // high|medium|low
	IPV6RaValidLifetime         Opt[int64]                           `json:"ipv6_ra_valid_lifetime,omitzero"`     // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6SettingPreference       Opt[string]                          `json:"ipv6_setting_preference,omitzero"`    // auto|manual
	IPV6SingleNetworkInterface  Opt[string]                          `json:"ipv6_single_network_interface,omitzero"`
	IPV6Subnet                  Opt[string]                          `json:"ipv6_subnet,omitzero"`
	InternetAccessEnabled       Opt[bool]                            `json:"internet_access_enabled,omitzero"`
	L3InterfaceType             Opt[string]                          `json:"l3_interface_type,omitzero"` // vlan|port|lag
	LteLanEnabled               Opt[bool]                            `json:"lte_lan_enabled,omitzero"`
	MACOverride                 Opt[string]                          `json:"mac_override,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	MACOverrideEnabled          Opt[bool]                            `json:"mac_override_enabled,omitzero"`
	// Multicast DNS on this network. The controller stores and returns it (measured on 10.6.101) but publishes no schema for it, so it carries no validation.
	MdnsEnabled             Opt[bool]                               `json:"mdns_enabled,omitzero"`
	NATOutboundIPAddresses  OptSlice[NetworkNATOutboundIPAddresses] `json:"nat_outbound_ip_addresses,omitzero"`
	Name                    Opt[string]                             `json:"name,omitzero"`         // .{1,128}
	NetworkGroup            Opt[string]                             `json:"networkgroup,omitzero"` // LAN[2-8]?
	NetworkIsolationEnabled Opt[bool]                               `json:"network_isolation_enabled,omitzero"`
	Purpose                 Opt[string]                             `json:"purpose,omitzero"`            // corporate|guest|remote-user-vpn|site-vpn|vlan-only|vpn-client|wan
	RoutedLagIDX            Opt[int64]                              `json:"routed_lag_idx,omitzero"`     // ([0-9]|[1-9][0-9])
	RoutedPortIDX           Opt[int64]                              `json:"routed_port_idx,omitzero"`    // ([0-9]|[1-9][0-9])
	SettingPreference       Opt[string]                             `json:"setting_preference,omitzero"` // auto|manual
	SingleNetworkLan        Opt[string]                             `json:"single_network_lan,omitzero"`
	UPnPLanEnabled          Opt[bool]                               `json:"upnp_lan_enabled,omitzero"`
	VLAN                    Opt[int64]                              `json:"vlan,omitzero"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled             Opt[bool]                               `json:"vlan_enabled,omitzero"`
}

// CreateNetworkLAN creates a network from d.
func (c *ApiClient) CreateNetworkLAN(ctx context.Context, site string, d *LANCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkLAN writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
// Setting Purpose moves the network between corporate, guest and vlan-only.
func (c *ApiClient) PatchNetworkLAN(ctx context.Context, site, id string, p *LANPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}

// VLANCreate is a new PurposeVLANOnly network.
type VLANCreate struct {
	DHCPDIP1         string `json:"dhcpd_ip_1"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2         string `json:"dhcpd_ip_2"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3         string `json:"dhcpd_ip_3"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDMAC1        string `json:"dhcpd_mac_1"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2        string `json:"dhcpd_mac_2"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3        string `json:"dhcpd_mac_3"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPguardEnabled bool   `json:"dhcpguard_enabled"`
	Enabled          bool   `json:"enabled"`
	IGMPSnooping     bool   `json:"igmp_snooping"`
	// Multicast DNS on this network. The controller stores and returns it (measured on 10.6.101) but publishes no schema for it, so it carries no validation.
	MdnsEnabled             bool    `json:"mdns_enabled"`
	Name                    *string `json:"name,omitempty"`         // .{1,128}
	NetworkGroup            *string `json:"networkgroup,omitempty"` // LAN[2-8]?
	NetworkIsolationEnabled bool    `json:"network_isolation_enabled"`
	VLAN                    *int64  `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled             bool    `json:"vlan_enabled"`
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c VLANCreate) MarshalJSON() ([]byte, error) {
	c.derive()
	c.Name = nonEmpty(c.Name)
	c.NetworkGroup = nonEmpty(c.NetworkGroup)
	type alias VLANCreate
	return json.Marshal(struct {
		Purpose string `json:"purpose"`
		alias
	}{
		Purpose: PurposeVLANOnly,
		alias:   alias(c),
	})
}

// VLANPatch is a partial write of VLANCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type VLANPatch struct {
	DHCPDIP1         Opt[string] `json:"dhcpd_ip_1,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2         Opt[string] `json:"dhcpd_ip_2,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3         Opt[string] `json:"dhcpd_ip_3,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDMAC1        Opt[string] `json:"dhcpd_mac_1,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2        Opt[string] `json:"dhcpd_mac_2,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3        Opt[string] `json:"dhcpd_mac_3,omitzero"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPguardEnabled Opt[bool]   `json:"dhcpguard_enabled,omitzero"`
	Enabled          Opt[bool]   `json:"enabled,omitzero"`
	IGMPSnooping     Opt[bool]   `json:"igmp_snooping,omitzero"`
	// Multicast DNS on this network. The controller stores and returns it (measured on 10.6.101) but publishes no schema for it, so it carries no validation.
	MdnsEnabled             Opt[bool]   `json:"mdns_enabled,omitzero"`
	Name                    Opt[string] `json:"name,omitzero"`         // .{1,128}
	NetworkGroup            Opt[string] `json:"networkgroup,omitzero"` // LAN[2-8]?
	NetworkIsolationEnabled Opt[bool]   `json:"network_isolation_enabled,omitzero"`
	VLAN                    Opt[int64]  `json:"vlan,omitzero"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled             Opt[bool]   `json:"vlan_enabled,omitzero"`
}

// CreateNetworkVLAN creates a network from d.
func (c *ApiClient) CreateNetworkVLAN(ctx context.Context, site string, d *VLANCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkVLAN writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
func (c *ApiClient) PatchNetworkVLAN(ctx context.Context, site, id string, p *VLANPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}

// WANCreate is a new PurposeWAN network.
type WANCreate struct {
	Enabled                 bool                            `json:"enabled"`
	FirewallZoneID          *string                         `json:"firewall_zone_id,omitempty"`
	IGMPProxyFor            *string                         `json:"igmp_proxy_for,omitempty"` // all|some|none
	IGMPProxyUpstream       bool                            `json:"igmp_proxy_upstream"`
	IPV6SettingPreference   *string                         `json:"ipv6_setting_preference,omitempty"`  // auto|manual
	IPV6WANDelegationType   *string                         `json:"ipv6_wan_delegation_type,omitempty"` // pd|single_network|none
	InterfaceMtu            *int64                          `json:"interface_mtu,omitempty"`            // ^(6[89]|[7-9][0-9]|[1-9][0-9]{2,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-6])$
	InterfaceMtuEnabled     bool                            `json:"interface_mtu_enabled"`
	MssClamp                *string                         `json:"mss_clamp,omitempty"`          // auto|custom|disabled
	MssClampIPV6            *string                         `json:"mss_clamp_ipv6,omitempty"`     // auto|custom|disabled
	MssClampMss             *int64                          `json:"mss_clamp_mss,omitempty"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6         *int64                          `json:"mss_clamp_mss_ipv6,omitempty"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	Name                    *string                         `json:"name,omitempty"`               // .{1,128}
	ReportWANEvent          bool                            `json:"report_wan_event"`
	SdwanUnderlay           bool                            `json:"sdwan_underlay"`
	SettingPreference       *string                         `json:"setting_preference,omitempty"` // auto|manual
	UPnPEnabled             *bool                           `json:"upnp_enabled,omitempty"`
	UPnPNatPMPEnabled       *bool                           `json:"upnp_nat_pmp_enabled,omitempty"`
	UPnPSecureMode          *bool                           `json:"upnp_secure_mode,omitempty"`
	UPnPWANInterface        *string                         `json:"upnp_wan_interface,omitempty"`
	WANDHCPCos              *int64                          `json:"wan_dhcp_cos,omitempty"` // [0-7]|^$
	WANDHCPOptions          []NetworkWANDHCPOptions         `json:"wan_dhcp_options"`
	WANDHCPv6Cos            *int64                          `json:"wan_dhcpv6_cos,omitempty"` // [0-7]|^$
	WANDHCPv6Options        []NetworkWANDHCPv6Options       `json:"wan_dhcpv6_options,omitempty"`
	WANDHCPv6PDSize         *int64                          `json:"wan_dhcpv6_pd_size,omitempty"` // ^(4[89]|5[0-9]|6[0-4])$|^$
	WANDHCPv6PDSizeAuto     bool                            `json:"wan_dhcpv6_pd_size_auto"`
	WANDNS1                 *string                         `json:"wan_dns1,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS2                 *string                         `json:"wan_dns2,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNSPreference        *string                         `json:"wan_dns_preference,omitempty"` // auto|manual
	WANDsliteRemoteHost     *string                         `json:"wan_dslite_remote_host,omitempty"`
	WANDsliteRemoteHostAuto bool                            `json:"wan_dslite_remote_host_auto"`
	WANEgressQOS            *int64                          `json:"wan_egress_qos,omitempty"` // [1-7]|^$
	WANEgressQOSEnabled     *bool                           `json:"wan_egress_qos_enabled,omitempty"`
	WANFailoverPriority     *int64                          `json:"wan_failover_priority,omitempty"`   // [1-9]
	WANGateway              *string                         `json:"wan_gateway,omitempty"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANGatewayV6            string                          `json:"wan_gateway_v6"`                    // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIP                   *string                         `json:"wan_ip,omitempty"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANIPAliases            []string                        `json:"wan_ip_aliases"`                    // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	WANIPV6                 string                          `json:"wan_ipv6"`                          // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS1             *string                         `json:"wan_ipv6_dns1,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS2             *string                         `json:"wan_ipv6_dns2,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNSPreference    *string                         `json:"wan_ipv6_dns_preference,omitempty"` // auto|manual
	WANLoadBalanceType      *string                         `json:"wan_load_balance_type,omitempty"`   // failover-only|weighted
	WANLoadBalanceWeight    *int64                          `json:"wan_load_balance_weight,omitempty"` // ^$|[1-9]|[1-9][0-9]
	WANNetmask              *string                         `json:"wan_netmask,omitempty"`             // ^((128|192|224|240|248|252|254)\.0\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0)|255\.(0|128|192|224|240|248|252|254|255)))))$
	WANNetworkGroup         *string                         `json:"wan_networkgroup,omitempty"`        // WAN[2-9]?|WAN_LTE_FAILOVER
	WANPassword             string                          `json:"x_wan_password"`                    // [^"' ]+|^$
	WANPppoePasswordEnabled bool                            `json:"wan_pppoe_password_enabled"`
	WANPppoeRfc4638Enabled  bool                            `json:"wan_pppoe_rfc4638_enabled"`
	WANPppoeUsernameEnabled bool                            `json:"wan_pppoe_username_enabled"`
	WANPrefixlen            *int64                          `json:"wan_prefixlen,omitempty"` // ^([1-9]|[1-8][0-9]|9[0-9]|1[01][0-9]|12[0-8])$|^$
	WANProviderCapabilities *NetworkWANProviderCapabilities `json:"wan_provider_capabilities,omitempty"`
	WANSla                  *string                         `json:"wan_sla,omitempty"`
	WANSmartQDownRate       *int64                          `json:"wan_smartq_down_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANSmartQEnabled        bool                            `json:"wan_smartq_enabled"`
	WANSmartQUpRate         *int64                          `json:"wan_smartq_up_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANType                 *string                         `json:"wan_type,omitempty"`           // disabled|dhcp|static|pppoe|dslite|map-e,hubspoke|map-e,jpix|map-e,ntt|dslite-over-pppoe|ipip,asahi|ipip,jpix|ipip,multifeed|ipip,ntt
	WANTypeV6               *string                         `json:"wan_type_v6,omitempty"`        // disabled|slaac|dhcpv6|static
	WANUsername             string                          `json:"wan_username"`                 // [^"' ]+|^$
	WANVLAN                 *int64                          `json:"wan_vlan,omitempty"`           // [0-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-4]|^$
	WANVLANEnabled          bool                            `json:"wan_vlan_enabled"`
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c WANCreate) MarshalJSON() ([]byte, error) {
	c.FirewallZoneID = nonEmpty(c.FirewallZoneID)
	c.IGMPProxyFor = nonEmpty(c.IGMPProxyFor)
	c.IPV6SettingPreference = nonEmpty(c.IPV6SettingPreference)
	c.IPV6WANDelegationType = nonEmpty(c.IPV6WANDelegationType)
	c.MssClamp = nonEmpty(c.MssClamp)
	c.MssClampIPV6 = nonEmpty(c.MssClampIPV6)
	c.Name = nonEmpty(c.Name)
	c.SettingPreference = nonEmpty(c.SettingPreference)
	c.UPnPWANInterface = nonEmpty(c.UPnPWANInterface)
	c.WANDNS1 = nonEmpty(c.WANDNS1)
	c.WANDNS2 = nonEmpty(c.WANDNS2)
	c.WANDNSPreference = nonEmpty(c.WANDNSPreference)
	c.WANDsliteRemoteHost = nonEmpty(c.WANDsliteRemoteHost)
	c.WANGateway = nonEmpty(c.WANGateway)
	c.WANIP = nonEmpty(c.WANIP)
	c.WANIPV6DNS1 = nonEmpty(c.WANIPV6DNS1)
	c.WANIPV6DNS2 = nonEmpty(c.WANIPV6DNS2)
	c.WANIPV6DNSPreference = nonEmpty(c.WANIPV6DNSPreference)
	c.WANLoadBalanceType = nonEmpty(c.WANLoadBalanceType)
	c.WANNetmask = nonEmpty(c.WANNetmask)
	c.WANNetworkGroup = nonEmpty(c.WANNetworkGroup)
	c.WANSla = nonEmpty(c.WANSla)
	c.WANType = nonEmpty(c.WANType)
	c.WANTypeV6 = nonEmpty(c.WANTypeV6)
	c.WANDHCPOptions = emptyIfNil(c.WANDHCPOptions)
	c.WANIPAliases = emptyIfNil(c.WANIPAliases)
	type alias WANCreate
	return json.Marshal(struct {
		Purpose     string `json:"purpose"`
		IPV6Enabled bool   `json:"ipv6_enabled"`
		alias
	}{
		Purpose:     PurposeWAN,
		IPV6Enabled: c.ipv6Enabled(),
		alias:       alias(c),
	})
}

// WANPatch is a partial write of WANCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type WANPatch struct {
	Enabled                 Opt[bool]                           `json:"enabled,omitzero"`
	FirewallZoneID          Opt[string]                         `json:"firewall_zone_id,omitzero"`
	IGMPProxyFor            Opt[string]                         `json:"igmp_proxy_for,omitzero"` // all|some|none
	IGMPProxyUpstream       Opt[bool]                           `json:"igmp_proxy_upstream,omitzero"`
	IPV6Enabled             Opt[bool]                           `json:"ipv6_enabled,omitzero"`
	IPV6SettingPreference   Opt[string]                         `json:"ipv6_setting_preference,omitzero"`  // auto|manual
	IPV6WANDelegationType   Opt[string]                         `json:"ipv6_wan_delegation_type,omitzero"` // pd|single_network|none
	InterfaceMtu            Opt[int64]                          `json:"interface_mtu,omitzero"`            // ^(6[89]|[7-9][0-9]|[1-9][0-9]{2,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-6])$
	InterfaceMtuEnabled     Opt[bool]                           `json:"interface_mtu_enabled,omitzero"`
	MssClamp                Opt[string]                         `json:"mss_clamp,omitzero"`          // auto|custom|disabled
	MssClampIPV6            Opt[string]                         `json:"mss_clamp_ipv6,omitzero"`     // auto|custom|disabled
	MssClampMss             Opt[int64]                          `json:"mss_clamp_mss,omitzero"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6         Opt[int64]                          `json:"mss_clamp_mss_ipv6,omitzero"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	Name                    Opt[string]                         `json:"name,omitzero"`               // .{1,128}
	ReportWANEvent          Opt[bool]                           `json:"report_wan_event,omitzero"`
	SdwanUnderlay           Opt[bool]                           `json:"sdwan_underlay,omitzero"`
	SettingPreference       Opt[string]                         `json:"setting_preference,omitzero"` // auto|manual
	UPnPEnabled             Opt[bool]                           `json:"upnp_enabled,omitzero"`
	UPnPNatPMPEnabled       Opt[bool]                           `json:"upnp_nat_pmp_enabled,omitzero"`
	UPnPSecureMode          Opt[bool]                           `json:"upnp_secure_mode,omitzero"`
	UPnPWANInterface        Opt[string]                         `json:"upnp_wan_interface,omitzero"`
	WANDHCPCos              Opt[int64]                          `json:"wan_dhcp_cos,omitzero"` // [0-7]|^$
	WANDHCPOptions          OptSlice[NetworkWANDHCPOptions]     `json:"wan_dhcp_options,omitzero"`
	WANDHCPv6Cos            Opt[int64]                          `json:"wan_dhcpv6_cos,omitzero"` // [0-7]|^$
	WANDHCPv6Options        OptSlice[NetworkWANDHCPv6Options]   `json:"wan_dhcpv6_options,omitzero"`
	WANDHCPv6PDSize         Opt[int64]                          `json:"wan_dhcpv6_pd_size,omitzero"` // ^(4[89]|5[0-9]|6[0-4])$|^$
	WANDHCPv6PDSizeAuto     Opt[bool]                           `json:"wan_dhcpv6_pd_size_auto,omitzero"`
	WANDNS1                 Opt[string]                         `json:"wan_dns1,omitzero"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS2                 Opt[string]                         `json:"wan_dns2,omitzero"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNSPreference        Opt[string]                         `json:"wan_dns_preference,omitzero"` // auto|manual
	WANDsliteRemoteHost     Opt[string]                         `json:"wan_dslite_remote_host,omitzero"`
	WANDsliteRemoteHostAuto Opt[bool]                           `json:"wan_dslite_remote_host_auto,omitzero"`
	WANEgressQOS            Opt[int64]                          `json:"wan_egress_qos,omitzero"` // [1-7]|^$
	WANEgressQOSEnabled     Opt[bool]                           `json:"wan_egress_qos_enabled,omitzero"`
	WANFailoverPriority     Opt[int64]                          `json:"wan_failover_priority,omitzero"`   // [1-9]
	WANGateway              Opt[string]                         `json:"wan_gateway,omitzero"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANGatewayV6            Opt[string]                         `json:"wan_gateway_v6,omitzero"`          // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIP                   Opt[string]                         `json:"wan_ip,omitzero"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANIPAliases            OptSlice[string]                    `json:"wan_ip_aliases,omitzero"`          // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	WANIPV6                 Opt[string]                         `json:"wan_ipv6,omitzero"`                // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS1             Opt[string]                         `json:"wan_ipv6_dns1,omitzero"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS2             Opt[string]                         `json:"wan_ipv6_dns2,omitzero"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNSPreference    Opt[string]                         `json:"wan_ipv6_dns_preference,omitzero"` // auto|manual
	WANLoadBalanceType      Opt[string]                         `json:"wan_load_balance_type,omitzero"`   // failover-only|weighted
	WANLoadBalanceWeight    Opt[int64]                          `json:"wan_load_balance_weight,omitzero"` // ^$|[1-9]|[1-9][0-9]
	WANNetmask              Opt[string]                         `json:"wan_netmask,omitzero"`             // ^((128|192|224|240|248|252|254)\.0\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0)|255\.(0|128|192|224|240|248|252|254|255)))))$
	WANNetworkGroup         Opt[string]                         `json:"wan_networkgroup,omitzero"`        // WAN[2-9]?|WAN_LTE_FAILOVER
	WANPassword             Opt[string]                         `json:"x_wan_password,omitzero"`          // [^"' ]+|^$
	WANPppoePasswordEnabled Opt[bool]                           `json:"wan_pppoe_password_enabled,omitzero"`
	WANPppoeRfc4638Enabled  Opt[bool]                           `json:"wan_pppoe_rfc4638_enabled,omitzero"`
	WANPppoeUsernameEnabled Opt[bool]                           `json:"wan_pppoe_username_enabled,omitzero"`
	WANPrefixlen            Opt[int64]                          `json:"wan_prefixlen,omitzero"` // ^([1-9]|[1-8][0-9]|9[0-9]|1[01][0-9]|12[0-8])$|^$
	WANProviderCapabilities Opt[NetworkWANProviderCapabilities] `json:"wan_provider_capabilities,omitzero"`
	WANSla                  Opt[string]                         `json:"wan_sla,omitzero"`
	WANSmartQDownRate       Opt[int64]                          `json:"wan_smartq_down_rate,omitzero"` // [0-9]{1,9}|1000000000
	WANSmartQEnabled        Opt[bool]                           `json:"wan_smartq_enabled,omitzero"`
	WANSmartQUpRate         Opt[int64]                          `json:"wan_smartq_up_rate,omitzero"` // [0-9]{1,9}|1000000000
	WANType                 Opt[string]                         `json:"wan_type,omitzero"`           // disabled|dhcp|static|pppoe|dslite|map-e,hubspoke|map-e,jpix|map-e,ntt|dslite-over-pppoe|ipip,asahi|ipip,jpix|ipip,multifeed|ipip,ntt
	WANTypeV6               Opt[string]                         `json:"wan_type_v6,omitzero"`        // disabled|slaac|dhcpv6|static
	WANUsername             Opt[string]                         `json:"wan_username,omitzero"`       // [^"' ]+|^$
	WANVLAN                 Opt[int64]                          `json:"wan_vlan,omitzero"`           // [0-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-4]|^$
	WANVLANEnabled          Opt[bool]                           `json:"wan_vlan_enabled,omitzero"`
}

// CreateNetworkWAN creates a network from d.
func (c *ApiClient) CreateNetworkWAN(ctx context.Context, site string, d *WANCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkWAN writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
func (c *ApiClient) PatchNetworkWAN(ctx context.Context, site, id string, p *WANPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}

// SiteVPNCreate is a new PurposeSiteVPN network.
type SiteVPNCreate struct {
	Enabled                        bool     `json:"enabled"`
	IPSecDhGroup                   *int64   `json:"ipsec_dh_group,omitempty"` // 2|5|14|15|16|19|20|21|25|26
	IPSecDynamicRouting            bool     `json:"ipsec_dynamic_routing"`
	IPSecEncryption                *string  `json:"ipsec_encryption,omitempty"`     // aes128|aes192|aes256|3des
	IPSecEspDhGroup                *int64   `json:"ipsec_esp_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecEspEncryption             *string  `json:"ipsec_esp_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecEspHash                   *string  `json:"ipsec_esp_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecEspLifetime               *int64   `json:"ipsec_esp_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecHash                      *string  `json:"ipsec_hash,omitempty"`           // sha1|md5|sha256|sha384|sha512
	IPSecIkeDhGroup                *int64   `json:"ipsec_ike_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecIkeEncryption             *string  `json:"ipsec_ike_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecIkeHash                   *string  `json:"ipsec_ike_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecIkeLifetime               *int64   `json:"ipsec_ike_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecInterface                 *string  `json:"ipsec_interface,omitempty"`      // wan[2-9]?
	IPSecKeyExchange               *string  `json:"ipsec_key_exchange,omitempty"`   // ikev1|ikev2
	IPSecLocalIDentifier           *string  `json:"ipsec_local_identifier,omitempty"`
	IPSecLocalIDentifierEnabled    bool     `json:"ipsec_local_identifier_enabled"`
	IPSecLocalIP                   *string  `json:"ipsec_local_ip,omitempty"` // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	IPSecPeerIP                    *string  `json:"ipsec_peer_ip,omitempty"`
	IPSecPfs                       bool     `json:"ipsec_pfs"`
	IPSecPreSharedKey              *string  `json:"x_ipsec_pre_shared_key,omitempty"` // [^\"\' ]+
	IPSecProfile                   *string  `json:"ipsec_profile,omitempty"`          // customized|azure_dynamic|azure_static
	IPSecRemoteIDentifier          *string  `json:"ipsec_remote_identifier,omitempty"`
	IPSecRemoteIDentifierEnabled   bool     `json:"ipsec_remote_identifier_enabled"`
	IPSecSeparateIkev2Networks     bool     `json:"ipsec_separate_ikev2_networks"`
	IPSecTunnelIP                  *string  `json:"ipsec_tunnel_ip,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPSecTunnelIPEnabled           bool     `json:"ipsec_tunnel_ip_enabled"`
	LocalVPNNetworkIDs             []string `json:"local_vpn_networkconf_ids,omitempty"` // [\d\w-]+|^$
	LocalVPNSubnets                []string `json:"local_vpn_subnets,omitempty"`         // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	LocalVPNSubnetsMode            *string  `json:"local_vpn_subnets_mode,omitempty"`    // all|selected_networks|custom
	Name                           *string  `json:"name,omitempty"`                      // .{1,128}
	RemoteSiteSubnets              []string `json:"remote_site_subnets"`                 // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$|^$
	RemoteVPNDynamicSubnetsEnabled bool     `json:"remote_vpn_dynamic_subnets_enabled"`
	RemoteVPNSubnets               []string `json:"remote_vpn_subnets"`       // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	RouteDistance                  *int64   `json:"route_distance,omitempty"` // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	VPNType                        *string  `json:"vpn_type,omitempty"`       // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c SiteVPNCreate) MarshalJSON() ([]byte, error) {
	c.IPSecEncryption = nonEmpty(c.IPSecEncryption)
	c.IPSecEspEncryption = nonEmpty(c.IPSecEspEncryption)
	c.IPSecEspHash = nonEmpty(c.IPSecEspHash)
	c.IPSecHash = nonEmpty(c.IPSecHash)
	c.IPSecIkeEncryption = nonEmpty(c.IPSecIkeEncryption)
	c.IPSecIkeHash = nonEmpty(c.IPSecIkeHash)
	c.IPSecInterface = nonEmpty(c.IPSecInterface)
	c.IPSecKeyExchange = nonEmpty(c.IPSecKeyExchange)
	c.IPSecLocalIDentifier = nonEmpty(c.IPSecLocalIDentifier)
	c.IPSecLocalIP = nonEmpty(c.IPSecLocalIP)
	c.IPSecPeerIP = nonEmpty(c.IPSecPeerIP)
	c.IPSecPreSharedKey = nonEmpty(c.IPSecPreSharedKey)
	c.IPSecProfile = nonEmpty(c.IPSecProfile)
	c.IPSecRemoteIDentifier = nonEmpty(c.IPSecRemoteIDentifier)
	c.IPSecTunnelIP = nonEmpty(c.IPSecTunnelIP)
	c.LocalVPNSubnetsMode = nonEmpty(c.LocalVPNSubnetsMode)
	c.Name = nonEmpty(c.Name)
	c.VPNType = nonEmpty(c.VPNType)
	c.RemoteSiteSubnets = emptyIfNil(c.RemoteSiteSubnets)
	c.RemoteVPNSubnets = emptyIfNil(c.RemoteVPNSubnets)
	type alias SiteVPNCreate
	return json.Marshal(struct {
		Purpose string `json:"purpose"`
		alias
	}{
		Purpose: PurposeSiteVPN,
		alias:   alias(c),
	})
}

// SiteVPNPatch is a partial write of SiteVPNCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type SiteVPNPatch struct {
	Enabled                        Opt[bool]        `json:"enabled,omitzero"`
	IPSecDhGroup                   Opt[int64]       `json:"ipsec_dh_group,omitzero"` // 2|5|14|15|16|19|20|21|25|26
	IPSecDynamicRouting            Opt[bool]        `json:"ipsec_dynamic_routing,omitzero"`
	IPSecEncryption                Opt[string]      `json:"ipsec_encryption,omitzero"`     // aes128|aes192|aes256|3des
	IPSecEspDhGroup                Opt[int64]       `json:"ipsec_esp_dh_group,omitzero"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecEspEncryption             Opt[string]      `json:"ipsec_esp_encryption,omitzero"` // aes128|aes192|aes256|3des
	IPSecEspHash                   Opt[string]      `json:"ipsec_esp_hash,omitzero"`       // sha1|md5|sha256|sha384|sha512
	IPSecEspLifetime               Opt[int64]       `json:"ipsec_esp_lifetime,omitzero"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecHash                      Opt[string]      `json:"ipsec_hash,omitzero"`           // sha1|md5|sha256|sha384|sha512
	IPSecIkeDhGroup                Opt[int64]       `json:"ipsec_ike_dh_group,omitzero"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecIkeEncryption             Opt[string]      `json:"ipsec_ike_encryption,omitzero"` // aes128|aes192|aes256|3des
	IPSecIkeHash                   Opt[string]      `json:"ipsec_ike_hash,omitzero"`       // sha1|md5|sha256|sha384|sha512
	IPSecIkeLifetime               Opt[int64]       `json:"ipsec_ike_lifetime,omitzero"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecInterface                 Opt[string]      `json:"ipsec_interface,omitzero"`      // wan[2-9]?
	IPSecKeyExchange               Opt[string]      `json:"ipsec_key_exchange,omitzero"`   // ikev1|ikev2
	IPSecLocalIDentifier           Opt[string]      `json:"ipsec_local_identifier,omitzero"`
	IPSecLocalIDentifierEnabled    Opt[bool]        `json:"ipsec_local_identifier_enabled,omitzero"`
	IPSecLocalIP                   Opt[string]      `json:"ipsec_local_ip,omitzero"` // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	IPSecPeerIP                    Opt[string]      `json:"ipsec_peer_ip,omitzero"`
	IPSecPfs                       Opt[bool]        `json:"ipsec_pfs,omitzero"`
	IPSecPreSharedKey              Opt[string]      `json:"x_ipsec_pre_shared_key,omitzero"` // [^\"\' ]+
	IPSecProfile                   Opt[string]      `json:"ipsec_profile,omitzero"`          // customized|azure_dynamic|azure_static
	IPSecRemoteIDentifier          Opt[string]      `json:"ipsec_remote_identifier,omitzero"`
	IPSecRemoteIDentifierEnabled   Opt[bool]        `json:"ipsec_remote_identifier_enabled,omitzero"`
	IPSecSeparateIkev2Networks     Opt[bool]        `json:"ipsec_separate_ikev2_networks,omitzero"`
	IPSecTunnelIP                  Opt[string]      `json:"ipsec_tunnel_ip,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPSecTunnelIPEnabled           Opt[bool]        `json:"ipsec_tunnel_ip_enabled,omitzero"`
	LocalVPNNetworkIDs             OptSlice[string] `json:"local_vpn_networkconf_ids,omitzero"` // [\d\w-]+|^$
	LocalVPNSubnets                OptSlice[string] `json:"local_vpn_subnets,omitzero"`         // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	LocalVPNSubnetsMode            Opt[string]      `json:"local_vpn_subnets_mode,omitzero"`    // all|selected_networks|custom
	Name                           Opt[string]      `json:"name,omitzero"`                      // .{1,128}
	RemoteSiteSubnets              OptSlice[string] `json:"remote_site_subnets,omitzero"`       // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$|^$
	RemoteVPNDynamicSubnetsEnabled Opt[bool]        `json:"remote_vpn_dynamic_subnets_enabled,omitzero"`
	RemoteVPNSubnets               OptSlice[string] `json:"remote_vpn_subnets,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	RouteDistance                  Opt[int64]       `json:"route_distance,omitzero"`     // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	VPNType                        Opt[string]      `json:"vpn_type,omitzero"`           // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
}

// CreateNetworkSiteVPN creates a network from d.
func (c *ApiClient) CreateNetworkSiteVPN(ctx context.Context, site string, d *SiteVPNCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkSiteVPN writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
func (c *ApiClient) PatchNetworkSiteVPN(ctx context.Context, site, id string, p *SiteVPNPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}

// VPNClientCreate is a new PurposeVPNClient network.
type VPNClientCreate struct {
	DHCPDDNS1                            *string `json:"dhcpd_dns_1,omitempty"`
	DHCPDDNS2                            *string `json:"dhcpd_dns_2,omitempty"`
	DHCPDDNS3                            *string `json:"dhcpd_dns_3,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                            *string `json:"dhcpd_dns_4,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled                      bool    `json:"dhcpd_dns_enabled"`
	Enabled                              bool    `json:"enabled"`
	FirewallZoneID                       *string `json:"firewall_zone_id,omitempty"`
	IPSubnet                             *string `json:"ip_subnet,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	Name                                 *string `json:"name,omitempty"`      // .{1,128}
	VPNClientDefaultRoute                bool    `json:"vpn_client_default_route"`
	VPNClientPullDNS                     bool    `json:"vpn_client_pull_dns"`
	VPNType                              *string `json:"vpn_type,omitempty"` // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	WireguardClientConfigurationFile     *string `json:"wireguard_client_configuration_file,omitempty"`
	WireguardClientConfigurationFilename *string `json:"wireguard_client_configuration_filename,omitempty"`
	WireguardClientMode                  *string `json:"wireguard_client_mode,omitempty"` // file|manual
	WireguardClientPeerIP                *string `json:"wireguard_client_peer_ip,omitempty"`
	WireguardClientPeerPort              *int64  `json:"wireguard_client_peer_port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	WireguardClientPeerPublicKey         *string `json:"wireguard_client_peer_public_key,omitempty"`
	WireguardClientPresharedKey          *string `json:"wireguard_client_preshared_key,omitempty"`
	WireguardClientPresharedKeyEnabled   bool    `json:"wireguard_client_preshared_key_enabled"`
	WireguardInterface                   *string `json:"wireguard_interface,omitempty"` // wan[2-9]?
	WireguardPrivateKey                  *string `json:"x_wireguard_private_key,omitempty"`
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c VPNClientCreate) MarshalJSON() ([]byte, error) {
	c.FirewallZoneID = nonEmpty(c.FirewallZoneID)
	c.IPSubnet = nonEmpty(c.IPSubnet)
	c.Name = nonEmpty(c.Name)
	c.VPNType = nonEmpty(c.VPNType)
	c.WireguardClientConfigurationFile = nonEmpty(c.WireguardClientConfigurationFile)
	c.WireguardClientConfigurationFilename = nonEmpty(c.WireguardClientConfigurationFilename)
	c.WireguardClientMode = nonEmpty(c.WireguardClientMode)
	c.WireguardClientPeerIP = nonEmpty(c.WireguardClientPeerIP)
	c.WireguardClientPeerPublicKey = nonEmpty(c.WireguardClientPeerPublicKey)
	c.WireguardClientPresharedKey = nonEmpty(c.WireguardClientPresharedKey)
	c.WireguardInterface = nonEmpty(c.WireguardInterface)
	c.WireguardPrivateKey = nonEmpty(c.WireguardPrivateKey)
	type alias VPNClientCreate
	return json.Marshal(struct {
		Purpose string `json:"purpose"`
		alias
	}{
		Purpose: PurposeVPNClient,
		alias:   alias(c),
	})
}

// VPNClientPatch is a partial write of VPNClientCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type VPNClientPatch struct {
	DHCPDDNS1                            Opt[string] `json:"dhcpd_dns_1,omitzero"`
	DHCPDDNS2                            Opt[string] `json:"dhcpd_dns_2,omitzero"`
	DHCPDDNS3                            Opt[string] `json:"dhcpd_dns_3,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                            Opt[string] `json:"dhcpd_dns_4,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled                      Opt[bool]   `json:"dhcpd_dns_enabled,omitzero"`
	Enabled                              Opt[bool]   `json:"enabled,omitzero"`
	FirewallZoneID                       Opt[string] `json:"firewall_zone_id,omitzero"`
	IPSubnet                             Opt[string] `json:"ip_subnet,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	Name                                 Opt[string] `json:"name,omitzero"`      // .{1,128}
	VPNClientDefaultRoute                Opt[bool]   `json:"vpn_client_default_route,omitzero"`
	VPNClientPullDNS                     Opt[bool]   `json:"vpn_client_pull_dns,omitzero"`
	VPNType                              Opt[string] `json:"vpn_type,omitzero"` // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	WireguardClientConfigurationFile     Opt[string] `json:"wireguard_client_configuration_file,omitzero"`
	WireguardClientConfigurationFilename Opt[string] `json:"wireguard_client_configuration_filename,omitzero"`
	WireguardClientMode                  Opt[string] `json:"wireguard_client_mode,omitzero"` // file|manual
	WireguardClientPeerIP                Opt[string] `json:"wireguard_client_peer_ip,omitzero"`
	WireguardClientPeerPort              Opt[int64]  `json:"wireguard_client_peer_port,omitzero"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	WireguardClientPeerPublicKey         Opt[string] `json:"wireguard_client_peer_public_key,omitzero"`
	WireguardClientPresharedKey          Opt[string] `json:"wireguard_client_preshared_key,omitzero"`
	WireguardClientPresharedKeyEnabled   Opt[bool]   `json:"wireguard_client_preshared_key_enabled,omitzero"`
	WireguardInterface                   Opt[string] `json:"wireguard_interface,omitzero"` // wan[2-9]?
	WireguardPrivateKey                  Opt[string] `json:"x_wireguard_private_key,omitzero"`
}

// CreateNetworkVPNClient creates a network from d.
func (c *ApiClient) CreateNetworkVPNClient(ctx context.Context, site string, d *VPNClientCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkVPNClient writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
func (c *ApiClient) PatchNetworkVPNClient(ctx context.Context, site, id string, p *VPNClientPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}

// UserVPNCreate is a new PurposeUserVPN network.
type UserVPNCreate struct {
	AuthKey                                       *string `json:"x_auth_key,omitempty"`
	CaCrt                                         *string `json:"x_ca_crt,omitempty"`
	CaKey                                         *string `json:"x_ca_key,omitempty"`
	DHCPDDNS1                                     *string `json:"dhcpd_dns_1,omitempty"`
	DHCPDDNS2                                     *string `json:"dhcpd_dns_2,omitempty"`
	DHCPDDNS3                                     *string `json:"dhcpd_dns_3,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                                     *string `json:"dhcpd_dns_4,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled                               bool    `json:"dhcpd_dns_enabled"`
	DHCPDStart                                    *string `json:"dhcpd_start,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                                     *string `json:"dhcpd_stop,omitempty"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DhKey                                         *string `json:"x_dh_key,omitempty"`
	Enabled                                       bool    `json:"enabled"`
	FirewallZoneID                                *string `json:"firewall_zone_id,omitempty"`
	IPSecPreSharedKey                             *string `json:"x_ipsec_pre_shared_key,omitempty"` // [^\"\' ]+
	IPSubnet                                      *string `json:"ip_subnet,omitempty"`              // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	L2TpAllowWeakCiphers                          bool    `json:"l2tp_allow_weak_ciphers"`
	L2TpInterface                                 *string `json:"l2tp_interface,omitempty"`     // wan[2-9]?
	L2TpLocalWANIP                                *string `json:"l2tp_local_wan_ip,omitempty"`  // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	LocalPort                                     *int64  `json:"local_port,omitempty"`         // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	MssClamp                                      *string `json:"mss_clamp,omitempty"`          // auto|custom|disabled
	MssClampIPV6                                  *string `json:"mss_clamp_ipv6,omitempty"`     // auto|custom|disabled
	MssClampMss                                   *int64  `json:"mss_clamp_mss,omitempty"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6                               *int64  `json:"mss_clamp_mss_ipv6,omitempty"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	Name                                          *string `json:"name,omitempty"`               // .{1,128}
	OpenVPNCompressionDisabled                    bool    `json:"openvpn_compression_disabled"`
	OpenVPNEncryptionCipher                       *string `json:"openvpn_encryption_cipher,omitempty"` // AES_256_CBC|AES_192_CBC|AES_128_CBC|BF_CBC
	OpenVPNInterface                              *string `json:"openvpn_interface,omitempty"`         // wan[2-9]?
	OpenVPNLocalWANIP                             *string `json:"openvpn_local_wan_ip,omitempty"`      // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNMode                                   *string `json:"openvpn_mode,omitempty"`              // site-to-site|client|server
	RADIUSProfileID                               *string `json:"radiusprofile_id,omitempty"`
	RequireMschapv2                               bool    `json:"require_mschapv2"`
	ServerCrt                                     *string `json:"x_server_crt,omitempty"`
	ServerKey                                     *string `json:"x_server_key,omitempty"`
	SettingPreference                             *string `json:"setting_preference,omitempty"` // auto|manual
	SharedClientCrt                               *string `json:"x_shared_client_crt,omitempty"`
	SharedClientKey                               *string `json:"x_shared_client_key,omitempty"`
	VPNBindingMode                                *string `json:"vpn_binding_mode,omitempty"` // static|interface|any
	VPNClientConfigurationRemoteIPOverride        *string `json:"vpn_client_configuration_remote_ip_override,omitempty"`
	VPNClientConfigurationRemoteIPOverrideEnabled bool    `json:"vpn_client_configuration_remote_ip_override_enabled"`
	VPNProtocol                                   *string `json:"vpn_protocol,omitempty"`                                // TCP|UDP
	VPNType                                       *string `json:"vpn_type,omitempty"`                                    // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	WireguardInterface                            *string `json:"wireguard_interface,omitempty"`                         // wan[2-9]?
	WireguardInterfaceBindingModeIPVersion        *string `json:"wireguard_interface_binding_mode_ip_version,omitempty"` // ^(v4|v6)$
	WireguardLocalWANIP                           *string `json:"wireguard_local_wan_ip,omitempty"`
	WireguardPrivateKey                           *string `json:"x_wireguard_private_key,omitempty"`
}

// MarshalJSON encodes c as CreateNetwork encodes the same Network.
func (c UserVPNCreate) MarshalJSON() ([]byte, error) {
	c.AuthKey = nonEmpty(c.AuthKey)
	c.CaCrt = nonEmpty(c.CaCrt)
	c.CaKey = nonEmpty(c.CaKey)
	c.DHCPDStart = nonEmpty(c.DHCPDStart)
	c.DHCPDStop = nonEmpty(c.DHCPDStop)
	c.DhKey = nonEmpty(c.DhKey)
	c.FirewallZoneID = nonEmpty(c.FirewallZoneID)
	c.IPSecPreSharedKey = nonEmpty(c.IPSecPreSharedKey)
	c.IPSubnet = nonEmpty(c.IPSubnet)
	c.L2TpInterface = nonEmpty(c.L2TpInterface)
	c.L2TpLocalWANIP = nonEmpty(c.L2TpLocalWANIP)
	c.MssClamp = nonEmpty(c.MssClamp)
	c.MssClampIPV6 = nonEmpty(c.MssClampIPV6)
	c.Name = nonEmpty(c.Name)
	c.OpenVPNEncryptionCipher = nonEmpty(c.OpenVPNEncryptionCipher)
	c.OpenVPNInterface = nonEmpty(c.OpenVPNInterface)
	c.OpenVPNLocalWANIP = nonEmpty(c.OpenVPNLocalWANIP)
	c.OpenVPNMode = nonEmpty(c.OpenVPNMode)
	c.RADIUSProfileID = nonEmpty(c.RADIUSProfileID)
	c.ServerCrt = nonEmpty(c.ServerCrt)
	c.ServerKey = nonEmpty(c.ServerKey)
	c.SettingPreference = nonEmpty(c.SettingPreference)
	c.SharedClientCrt = nonEmpty(c.SharedClientCrt)
	c.SharedClientKey = nonEmpty(c.SharedClientKey)
	c.VPNBindingMode = nonEmpty(c.VPNBindingMode)
	c.VPNClientConfigurationRemoteIPOverride = nonEmpty(c.VPNClientConfigurationRemoteIPOverride)
	c.VPNProtocol = nonEmpty(c.VPNProtocol)
	c.VPNType = nonEmpty(c.VPNType)
	c.WireguardInterface = nonEmpty(c.WireguardInterface)
	c.WireguardInterfaceBindingModeIPVersion = nonEmpty(c.WireguardInterfaceBindingModeIPVersion)
	c.WireguardLocalWANIP = nonEmpty(c.WireguardLocalWANIP)
	c.WireguardPrivateKey = nonEmpty(c.WireguardPrivateKey)
	type alias UserVPNCreate
	return json.Marshal(struct {
		Purpose string `json:"purpose"`
		alias
	}{
		Purpose: PurposeUserVPN,
		alias:   alias(c),
	})
}

// UserVPNPatch is a partial write of UserVPNCreate's fields: unset
// fields are not sent, and nothing is derived from the set ones.
type UserVPNPatch struct {
	AuthKey                                       Opt[string] `json:"x_auth_key,omitzero"`
	CaCrt                                         Opt[string] `json:"x_ca_crt,omitzero"`
	CaKey                                         Opt[string] `json:"x_ca_key,omitzero"`
	DHCPDDNS1                                     Opt[string] `json:"dhcpd_dns_1,omitzero"`
	DHCPDDNS2                                     Opt[string] `json:"dhcpd_dns_2,omitzero"`
	DHCPDDNS3                                     Opt[string] `json:"dhcpd_dns_3,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                                     Opt[string] `json:"dhcpd_dns_4,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled                               Opt[bool]   `json:"dhcpd_dns_enabled,omitzero"`
	DHCPDStart                                    Opt[string] `json:"dhcpd_start,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                                     Opt[string] `json:"dhcpd_stop,omitzero"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DhKey                                         Opt[string] `json:"x_dh_key,omitzero"`
	Enabled                                       Opt[bool]   `json:"enabled,omitzero"`
	FirewallZoneID                                Opt[string] `json:"firewall_zone_id,omitzero"`
	IPSecPreSharedKey                             Opt[string] `json:"x_ipsec_pre_shared_key,omitzero"` // [^\"\' ]+
	IPSubnet                                      Opt[string] `json:"ip_subnet,omitzero"`              // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	L2TpAllowWeakCiphers                          Opt[bool]   `json:"l2tp_allow_weak_ciphers,omitzero"`
	L2TpInterface                                 Opt[string] `json:"l2tp_interface,omitzero"`     // wan[2-9]?
	L2TpLocalWANIP                                Opt[string] `json:"l2tp_local_wan_ip,omitzero"`  // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	LocalPort                                     Opt[int64]  `json:"local_port,omitzero"`         // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	MssClamp                                      Opt[string] `json:"mss_clamp,omitzero"`          // auto|custom|disabled
	MssClampIPV6                                  Opt[string] `json:"mss_clamp_ipv6,omitzero"`     // auto|custom|disabled
	MssClampMss                                   Opt[int64]  `json:"mss_clamp_mss,omitzero"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6                               Opt[int64]  `json:"mss_clamp_mss_ipv6,omitzero"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	Name                                          Opt[string] `json:"name,omitzero"`               // .{1,128}
	OpenVPNCompressionDisabled                    Opt[bool]   `json:"openvpn_compression_disabled,omitzero"`
	OpenVPNEncryptionCipher                       Opt[string] `json:"openvpn_encryption_cipher,omitzero"` // AES_256_CBC|AES_192_CBC|AES_128_CBC|BF_CBC
	OpenVPNInterface                              Opt[string] `json:"openvpn_interface,omitzero"`         // wan[2-9]?
	OpenVPNLocalWANIP                             Opt[string] `json:"openvpn_local_wan_ip,omitzero"`      // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNMode                                   Opt[string] `json:"openvpn_mode,omitzero"`              // site-to-site|client|server
	RADIUSProfileID                               Opt[string] `json:"radiusprofile_id,omitzero"`
	RequireMschapv2                               Opt[bool]   `json:"require_mschapv2,omitzero"`
	ServerCrt                                     Opt[string] `json:"x_server_crt,omitzero"`
	ServerKey                                     Opt[string] `json:"x_server_key,omitzero"`
	SettingPreference                             Opt[string] `json:"setting_preference,omitzero"` // auto|manual
	SharedClientCrt                               Opt[string] `json:"x_shared_client_crt,omitzero"`
	SharedClientKey                               Opt[string] `json:"x_shared_client_key,omitzero"`
	VPNBindingMode                                Opt[string] `json:"vpn_binding_mode,omitzero"` // static|interface|any
	VPNClientConfigurationRemoteIPOverride        Opt[string] `json:"vpn_client_configuration_remote_ip_override,omitzero"`
	VPNClientConfigurationRemoteIPOverrideEnabled Opt[bool]   `json:"vpn_client_configuration_remote_ip_override_enabled,omitzero"`
	VPNProtocol                                   Opt[string] `json:"vpn_protocol,omitzero"`                                // TCP|UDP
	VPNType                                       Opt[string] `json:"vpn_type,omitzero"`                                    // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	WireguardInterface                            Opt[string] `json:"wireguard_interface,omitzero"`                         // wan[2-9]?
	WireguardInterfaceBindingModeIPVersion        Opt[string] `json:"wireguard_interface_binding_mode_ip_version,omitzero"` // ^(v4|v6)$
	WireguardLocalWANIP                           Opt[string] `json:"wireguard_local_wan_ip,omitzero"`
	WireguardPrivateKey                           Opt[string] `json:"x_wireguard_private_key,omitzero"`
}

// CreateNetworkUserVPN creates a network from d.
func (c *ApiClient) CreateNetworkUserVPN(ctx context.Context, site string, d *UserVPNCreate) (*Network, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), d, func(v *Network) string { return v.ID })
}

// PatchNetworkUserVPN writes only the fields set in p; the controller keeps
// the rest. The caller must pass the id of a network of this type.
func (c *ApiClient) PatchNetworkUserVPN(ctx context.Context, site, id string, p *UserVPNPatch) (*Network, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id), p, func(ctx context.Context) (*Network, error) {
		return c.GetNetwork(ctx, site, id)
	})
}
