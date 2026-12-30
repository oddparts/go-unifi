// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type IpsSuppression struct {
	BaseSetting

	Alerts    []SettingIpsSuppressionAlerts    `json:"alerts,omitempty"`
	Whitelist []SettingIpsSuppressionWhitelist `json:"whitelist,omitempty"`
}

func (dst *IpsSuppression) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias IpsSuppression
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

type SettingIpsSuppressionAlerts struct {
	Category  *string                         `json:"category,omitempty"`
	Gid       *int64                          `json:"gid,omitempty"`
	ID        *int64                          `json:"id,omitempty"`
	Signature *string                         `json:"signature,omitempty"`
	Tracking  []SettingIpsSuppressionTracking `json:"tracking,omitempty"`
	Type      *string                         `json:"type,omitempty"` // all|track
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingIpsSuppressionAlerts) MarshalJSON() ([]byte, error) {
	type Alias SettingIpsSuppressionAlerts
	src.Category = nonZero(src.Category)
	src.Signature = nonZero(src.Signature)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingIpsSuppressionAlerts) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingIpsSuppressionAlerts")
	}
	type Alias SettingIpsSuppressionAlerts
	aux := &struct {
		Gid *types.Number `json:"gid"`
		ID  *types.Number `json:"id"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Gid != nil {
		if val, err := aux.Gid.Int64(); err == nil {
			dst.Gid = &val
		} else if string(*aux.Gid) == "" {
			dst.Gid = new(int64)
		}
	}
	if aux.ID != nil {
		if val, err := aux.ID.Int64(); err == nil {
			dst.ID = &val
		} else if string(*aux.ID) == "" {
			dst.ID = new(int64)
		}
	}

	return nil
}

type SettingIpsSuppressionTracking struct {
	Direction *string `json:"direction,omitempty"` // both|src|dest
	Mode      *string `json:"mode,omitempty"`      // ip|subnet|network
	Value     *string `json:"value,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingIpsSuppressionTracking) MarshalJSON() ([]byte, error) {
	type Alias SettingIpsSuppressionTracking
	src.Direction = nonZero(src.Direction)
	src.Mode = nonZero(src.Mode)
	src.Value = nonZero(src.Value)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingIpsSuppressionTracking) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingIpsSuppressionTracking")
	}
	type Alias SettingIpsSuppressionTracking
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

type SettingIpsSuppressionWhitelist struct {
	Direction *string `json:"direction,omitempty"` // both|src|dest
	Mode      *string `json:"mode,omitempty"`      // ip|subnet|network
	Value     *string `json:"value,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingIpsSuppressionWhitelist) MarshalJSON() ([]byte, error) {
	type Alias SettingIpsSuppressionWhitelist
	src.Direction = nonZero(src.Direction)
	src.Mode = nonZero(src.Mode)
	src.Value = nonZero(src.Value)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingIpsSuppressionWhitelist) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingIpsSuppressionWhitelist")
	}
	type Alias SettingIpsSuppressionWhitelist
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

// IpsSuppressionPatch is a partial write of IpsSuppression: unset fields are not sent.
type IpsSuppressionPatch struct {
	Alerts    types.OptSlice[SettingIpsSuppressionAlerts]    `json:"alerts,omitzero"`
	Whitelist types.OptSlice[SettingIpsSuppressionWhitelist] `json:"whitelist,omitzero"`
}

// SettingKey implements Patch.
func (*IpsSuppressionPatch) SettingKey() string { return "ips_suppression" }
