// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Ips struct {
	BaseSetting

	AdvancedFilteringPreference         *string              `json:"advanced_filtering_preference,omitempty"` // |manual|disabled
	ContentFilteringBlockingPageEnabled *bool                `json:"content_filtering_blocking_page_enabled"`
	EnabledCategories                   []string             `json:"enabled_categories,omitempty"` // emerging-activex|emerging-attackresponse|botcc|emerging-chat|ciarmy|compromised|emerging-dns|emerging-dos|dshield|emerging-exploit|emerging-ftp|emerging-games|emerging-icmp|emerging-icmpinfo|emerging-imap|emerging-inappropriate|emerging-info|emerging-malware|emerging-misc|emerging-mobile|emerging-netbios|emerging-p2p|emerging-policy|emerging-pop3|emerging-rpc|emerging-scada|emerging-scan|emerging-shellcode|emerging-smtp|emerging-snmp|emerging-sql|emerging-telnet|emerging-tftp|tor|emerging-useragent|emerging-voip|emerging-webapps|emerging-webclient|emerging-webserver|emerging-worm|exploit-kit|adware-pup|botcc-portgrouped|phishing|threatview-cs-c2|3coresec|chat|coinminer|current-events|drop|hunting|icmp-info|inappropriate|info|ja3|policy|scada|dark-web-blocker-list|malicious-hosts|dyn_dns|file_sharing|remote_access|ta_abused_services
	EnabledNetworks                     []string             `json:"enabled_networks,omitempty"`
	Honeypot                            []SettingIpsHoneypot `json:"honeypot,omitempty"`
	HoneypotEnabled                     *bool                `json:"honeypot_enabled"`
	IPsMode                             *string              `json:"ips_mode,omitempty"` // ids|ips|ipsInline|disabled
	MemoryOptimized                     *bool                `json:"memory_optimized"`
	RestrictTorrents                    *bool                `json:"restrict_torrents"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Ips) MarshalJSON() ([]byte, error) {
	type Alias Ips
	src.AdvancedFilteringPreference = nonZero(src.AdvancedFilteringPreference)
	src.ContentFilteringBlockingPageEnabled = orZero(src.ContentFilteringBlockingPageEnabled)
	src.HoneypotEnabled = orZero(src.HoneypotEnabled)
	src.IPsMode = nonZero(src.IPsMode)
	src.MemoryOptimized = orZero(src.MemoryOptimized)
	src.RestrictTorrents = orZero(src.RestrictTorrents)
	return json.Marshal((*Alias)(&src))
}

func (dst *Ips) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Ips
	aux := &struct {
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

	return nil
}

type SettingIpsHoneypot struct {
	IPAddress *string `json:"ip_address,omitempty"`
	NetworkID *string `json:"network_id,omitempty"`
	Version   *string `json:"version,omitempty"` // v4|v6
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingIpsHoneypot) MarshalJSON() ([]byte, error) {
	type Alias SettingIpsHoneypot
	src.IPAddress = nonZero(src.IPAddress)
	src.NetworkID = nonZero(src.NetworkID)
	src.Version = nonZero(src.Version)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingIpsHoneypot) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingIpsHoneypot")
	}
	type Alias SettingIpsHoneypot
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

// IpsPatch is a partial write of Ips: unset fields are not sent.
type IpsPatch struct {
	AdvancedFilteringPreference         types.Opt[string]                  `json:"advanced_filtering_preference,omitzero"` // |manual|disabled
	ContentFilteringBlockingPageEnabled types.Opt[bool]                    `json:"content_filtering_blocking_page_enabled,omitzero"`
	EnabledCategories                   types.OptSlice[string]             `json:"enabled_categories,omitzero"` // emerging-activex|emerging-attackresponse|botcc|emerging-chat|ciarmy|compromised|emerging-dns|emerging-dos|dshield|emerging-exploit|emerging-ftp|emerging-games|emerging-icmp|emerging-icmpinfo|emerging-imap|emerging-inappropriate|emerging-info|emerging-malware|emerging-misc|emerging-mobile|emerging-netbios|emerging-p2p|emerging-policy|emerging-pop3|emerging-rpc|emerging-scada|emerging-scan|emerging-shellcode|emerging-smtp|emerging-snmp|emerging-sql|emerging-telnet|emerging-tftp|tor|emerging-useragent|emerging-voip|emerging-webapps|emerging-webclient|emerging-webserver|emerging-worm|exploit-kit|adware-pup|botcc-portgrouped|phishing|threatview-cs-c2|3coresec|chat|coinminer|current-events|drop|hunting|icmp-info|inappropriate|info|ja3|policy|scada|dark-web-blocker-list|malicious-hosts|dyn_dns|file_sharing|remote_access|ta_abused_services
	EnabledNetworks                     types.OptSlice[string]             `json:"enabled_networks,omitzero"`
	Honeypot                            types.OptSlice[SettingIpsHoneypot] `json:"honeypot,omitzero"`
	HoneypotEnabled                     types.Opt[bool]                    `json:"honeypot_enabled,omitzero"`
	IPsMode                             types.Opt[string]                  `json:"ips_mode,omitzero"` // ids|ips|ipsInline|disabled
	MemoryOptimized                     types.Opt[bool]                    `json:"memory_optimized,omitzero"`
	RestrictTorrents                    types.Opt[bool]                    `json:"restrict_torrents,omitzero"`
}

// SettingKey implements Patch.
func (*IpsPatch) SettingKey() string { return "ips" }
