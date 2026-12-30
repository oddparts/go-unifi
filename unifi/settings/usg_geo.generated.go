// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type UsgGeo struct {
	BaseSetting

	IPFiltering *SettingUsgGeoIPFiltering `json:"ip_filtering,omitempty"`
}

func (dst *UsgGeo) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias UsgGeo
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

type SettingUsgGeoIPFiltering struct {
	Action           *string `json:"action,omitempty"`    // block|allow
	Countries        *string `json:"countries,omitempty"` // ^([A-Z]{2})?(,[A-Z]{2}){0,149}$
	Enabled          *bool   `json:"enabled"`
	TrafficDirection *string `json:"traffic_direction,omitempty"` // ^(both|ingress|egress)$
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingUsgGeoIPFiltering) MarshalJSON() ([]byte, error) {
	type Alias SettingUsgGeoIPFiltering
	src.Action = nonZero(src.Action)
	src.Countries = nonZero(src.Countries)
	src.Enabled = orZero(src.Enabled)
	src.TrafficDirection = nonZero(src.TrafficDirection)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingUsgGeoIPFiltering) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias SettingUsgGeoIPFiltering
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

// UsgGeoPatch is a partial write of UsgGeo: unset fields are not sent.
type UsgGeoPatch struct {
	IPFiltering types.Opt[SettingUsgGeoIPFiltering] `json:"ip_filtering,omitzero"`
}

// SettingKey implements Patch.
func (*UsgGeoPatch) SettingKey() string { return "usg_geo" }
