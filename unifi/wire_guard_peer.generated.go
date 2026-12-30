// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"
)

type WireGuardPeer struct {
	ID string `json:"_id,omitempty"`

	AllowedIPs    []string `json:"allowed_ips"`
	InterfaceIP   *string  `json:"interface_ip"`
	InterfaceIPV6 *string  `json:"interface_ipv6,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	LegacyID     *string `json:"legacy_id,omitempty"`
	Name         *string `json:"name"`
	NetworkID    *string `json:"network_id,omitempty"`
	PresharedKey *string `json:"preshared_key,omitempty"`
	PublicKey    *string `json:"public_key"`
	UlpUserID    *string `json:"ulp_user_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WireGuardPeer) MarshalJSON() ([]byte, error) {
	type Alias WireGuardPeer
	src.InterfaceIP = orZero(src.InterfaceIP)
	src.InterfaceIPV6 = nonZero(src.InterfaceIPV6)
	src.LegacyID = nonZero(src.LegacyID)
	src.Name = orZero(src.Name)
	src.NetworkID = nonZero(src.NetworkID)
	src.PublicKey = orZero(src.PublicKey)
	src.UlpUserID = nonZero(src.UlpUserID)
	return json.Marshal((*Alias)(&src))
}

func (dst *WireGuardPeer) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WireGuardPeer")
	}
	type Alias WireGuardPeer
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

// WireGuardPeerPatch is a partial write of WireGuardPeer: unset fields are not sent.
type WireGuardPeerPatch struct {
	AllowedIPs    OptSlice[string] `json:"allowed_ips,omitzero"`
	InterfaceIP   Opt[string]      `json:"interface_ip,omitzero"`
	InterfaceIPV6 Opt[string]      `json:"interface_ipv6,omitzero"`
	Name          Opt[string]      `json:"name,omitzero"`
	NetworkID     Opt[string]      `json:"network_id,omitzero"`
	PresharedKey  Opt[string]      `json:"preshared_key,omitzero"`
	PublicKey     Opt[string]      `json:"public_key,omitzero"`
	UlpUserID     Opt[string]      `json:"ulp_user_id,omitzero"`
}
