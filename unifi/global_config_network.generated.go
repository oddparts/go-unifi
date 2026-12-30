// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"
)

type GlobalConfigNetwork struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	DefaultSecurityPosture             *string                                  `json:"default_security_posture,omitempty"`
	FloodUnknownMulticastForNetworkIDs []string                                 `json:"flood_unknown_multicast_for_network_ids,omitempty"`
	IGMPFastleaveForNetworkIDs         []string                                 `json:"igmp_fastleave_for_network_ids,omitempty"`
	IGMPQuerierSwitches                []GlobalConfigNetworkIGMPQuerierSwitches `json:"igmp_querier_switches,omitempty"`
	IGMPSnoopingFor                    *string                                  `json:"igmp_snooping_for,omitempty"`
	IGMPSnoopingForNetworkIDs          []string                                 `json:"igmp_snooping_for_network_ids,omitempty"`
	IPV6PDInterfaces                   []GlobalConfigNetworkIPV6PDInterfaces    `json:"ipv6_pd_interfaces,omitempty"`
	MdnsEnabledFor                     *string                                  `json:"mdns_enabled_for,omitempty"` // all|none|some
	MdnsEnabledForNetworkIDs           []string                                 `json:"mdns_enabled_for_network_ids,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src GlobalConfigNetwork) MarshalJSON() ([]byte, error) {
	type Alias GlobalConfigNetwork
	src.DefaultSecurityPosture = nonZero(src.DefaultSecurityPosture)
	src.IGMPSnoopingFor = nonZero(src.IGMPSnoopingFor)
	src.MdnsEnabledFor = nonZero(src.MdnsEnabledFor)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalConfigNetwork) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a GlobalConfigNetwork")
	}
	type Alias GlobalConfigNetwork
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

type GlobalConfigNetworkIGMPQuerierSwitches struct {
	MAC            *string `json:"mac,omitempty"`
	NetworkID      *string `json:"network_id,omitempty"`
	QuerierAddress *string `json:"querier_address,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src GlobalConfigNetworkIGMPQuerierSwitches) MarshalJSON() ([]byte, error) {
	type Alias GlobalConfigNetworkIGMPQuerierSwitches
	src.MAC = nonZero(src.MAC)
	src.NetworkID = nonZero(src.NetworkID)
	src.QuerierAddress = nonZero(src.QuerierAddress)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalConfigNetworkIGMPQuerierSwitches) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a GlobalConfigNetworkIGMPQuerierSwitches")
	}
	type Alias GlobalConfigNetworkIGMPQuerierSwitches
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

type GlobalConfigNetworkIPV6PDInterfaces struct {
	WANID           *string `json:"wan_id,omitempty"`
	WANNetworkGroup *string `json:"wan_networkgroup,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src GlobalConfigNetworkIPV6PDInterfaces) MarshalJSON() ([]byte, error) {
	type Alias GlobalConfigNetworkIPV6PDInterfaces
	src.WANID = nonZero(src.WANID)
	src.WANNetworkGroup = nonZero(src.WANNetworkGroup)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalConfigNetworkIPV6PDInterfaces) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a GlobalConfigNetworkIPV6PDInterfaces")
	}
	type Alias GlobalConfigNetworkIPV6PDInterfaces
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

// GlobalConfigNetworkPatch is a partial write of GlobalConfigNetwork: unset fields are not sent.
type GlobalConfigNetworkPatch struct {
	DefaultSecurityPosture             Opt[string]                                      `json:"default_security_posture,omitzero"`
	FloodUnknownMulticastForNetworkIDs OptSlice[string]                                 `json:"flood_unknown_multicast_for_network_ids,omitzero"`
	IGMPFastleaveForNetworkIDs         OptSlice[string]                                 `json:"igmp_fastleave_for_network_ids,omitzero"`
	IGMPQuerierSwitches                OptSlice[GlobalConfigNetworkIGMPQuerierSwitches] `json:"igmp_querier_switches,omitzero"`
	IGMPSnoopingFor                    Opt[string]                                      `json:"igmp_snooping_for,omitzero"`
	IGMPSnoopingForNetworkIDs          OptSlice[string]                                 `json:"igmp_snooping_for_network_ids,omitzero"`
	IPV6PDInterfaces                   OptSlice[GlobalConfigNetworkIPV6PDInterfaces]    `json:"ipv6_pd_interfaces,omitzero"`
	MdnsEnabledFor                     Opt[string]                                      `json:"mdns_enabled_for,omitzero"` // all|none|some
	MdnsEnabledForNetworkIDs           OptSlice[string]                                 `json:"mdns_enabled_for_network_ids,omitzero"`
}
