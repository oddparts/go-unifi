// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type IgmpSnooping struct {
	BaseSetting

	AutoUnknownTrafficHandling         *bool                                 `json:"auto_unknown_traffic_handling"`
	Enabled                            *bool                                 `json:"enabled"`
	FailoverQuerier                    *string                               `json:"failover_querier,omitempty"`
	FastleaveForNetworkIDs             []string                              `json:"fastleave_for_network_ids,omitempty"`
	FloodKnownProtocols                *bool                                 `json:"flood_known_protocols"`
	FloodUnknownMulticastForNetworkIDs []string                              `json:"flood_unknown_multicast_for_network_ids,omitempty"`
	ForwardUnknownMcastRouterPorts     *bool                                 `json:"forward_unknown_mcast_router_ports"`
	NetworkIDs                         []string                              `json:"network_ids,omitempty"`
	PrimaryQuerier                     *string                               `json:"primary_querier,omitempty"`
	QuerierAddresses                   []SettingIgmpSnoopingQuerierAddresses `json:"querier_addresses,omitempty"`
	QuerierMode                        *string                               `json:"querier_mode,omitempty"`              // PRIMARY_AND_FAILOVER|CUSTOM|OFF
	QuerierSubscriptionMode            *string                               `json:"querier_subscription_mode,omitempty"` // ALL|CUSTOM
	QuerierSwitches                    []string                              `json:"querier_switches,omitempty"`
	SubscriptionMode                   *string                               `json:"subscription_mode,omitempty"` // ALL|CUSTOM
	Switches                           []string                              `json:"switches,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src IgmpSnooping) MarshalJSON() ([]byte, error) {
	type Alias IgmpSnooping
	src.AutoUnknownTrafficHandling = orZero(src.AutoUnknownTrafficHandling)
	src.Enabled = orZero(src.Enabled)
	src.FailoverQuerier = nonZero(src.FailoverQuerier)
	src.FloodKnownProtocols = orZero(src.FloodKnownProtocols)
	src.ForwardUnknownMcastRouterPorts = orZero(src.ForwardUnknownMcastRouterPorts)
	src.PrimaryQuerier = nonZero(src.PrimaryQuerier)
	src.QuerierMode = nonZero(src.QuerierMode)
	src.QuerierSubscriptionMode = nonZero(src.QuerierSubscriptionMode)
	src.SubscriptionMode = nonZero(src.SubscriptionMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *IgmpSnooping) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias IgmpSnooping
	aux := &struct {
		QuerierAddresses []json.RawMessage `json:"querier_addresses"`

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
	dst.QuerierAddresses = querierAddressesFromRaw(aux.QuerierAddresses)

	return nil
}

type SettingIgmpSnoopingQuerierAddresses struct {
	MAC            *string `json:"mac,omitempty"`
	NetworkID      *string `json:"network_id,omitempty"`
	QuerierAddress *string `json:"querier_address,omitempty"`
	QueryInterval  *int64  `json:"query_interval,omitempty"` // [3-9][0-9]|1[0-7][0-9]|180
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingIgmpSnoopingQuerierAddresses) MarshalJSON() ([]byte, error) {
	type Alias SettingIgmpSnoopingQuerierAddresses
	src.MAC = nonZero(src.MAC)
	src.NetworkID = nonZero(src.NetworkID)
	src.QuerierAddress = nonZero(src.QuerierAddress)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingIgmpSnoopingQuerierAddresses) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingIgmpSnoopingQuerierAddresses")
	}
	type Alias SettingIgmpSnoopingQuerierAddresses
	aux := &struct {
		QueryInterval *types.Number `json:"query_interval"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.QueryInterval != nil {
		if val, err := aux.QueryInterval.Int64(); err == nil {
			dst.QueryInterval = &val
		} else if string(*aux.QueryInterval) == "" {
			dst.QueryInterval = new(int64)
		}
	}

	return nil
}

// IgmpSnoopingPatch is a partial write of IgmpSnooping: unset fields are not sent.
type IgmpSnoopingPatch struct {
	AutoUnknownTrafficHandling         types.Opt[bool]                                     `json:"auto_unknown_traffic_handling,omitzero"`
	Enabled                            types.Opt[bool]                                     `json:"enabled,omitzero"`
	FailoverQuerier                    types.Opt[string]                                   `json:"failover_querier,omitzero"`
	FastleaveForNetworkIDs             types.OptSlice[string]                              `json:"fastleave_for_network_ids,omitzero"`
	FloodKnownProtocols                types.Opt[bool]                                     `json:"flood_known_protocols,omitzero"`
	FloodUnknownMulticastForNetworkIDs types.OptSlice[string]                              `json:"flood_unknown_multicast_for_network_ids,omitzero"`
	ForwardUnknownMcastRouterPorts     types.Opt[bool]                                     `json:"forward_unknown_mcast_router_ports,omitzero"`
	NetworkIDs                         types.OptSlice[string]                              `json:"network_ids,omitzero"`
	PrimaryQuerier                     types.Opt[string]                                   `json:"primary_querier,omitzero"`
	QuerierAddresses                   types.OptSlice[SettingIgmpSnoopingQuerierAddresses] `json:"querier_addresses,omitzero"`
	QuerierMode                        types.Opt[string]                                   `json:"querier_mode,omitzero"`              // PRIMARY_AND_FAILOVER|CUSTOM|OFF
	QuerierSubscriptionMode            types.Opt[string]                                   `json:"querier_subscription_mode,omitzero"` // ALL|CUSTOM
	QuerierSwitches                    types.OptSlice[string]                              `json:"querier_switches,omitzero"`
	SubscriptionMode                   types.Opt[string]                                   `json:"subscription_mode,omitzero"` // ALL|CUSTOM
	Switches                           types.OptSlice[string]                              `json:"switches,omitzero"`
}

// SettingKey implements Patch.
func (*IgmpSnoopingPatch) SettingKey() string { return "igmp_snooping" }
