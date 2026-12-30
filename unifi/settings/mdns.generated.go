// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Mdns struct {
	BaseSetting

	CustomServices     []SettingMdnsCustomServices     `json:"custom_services,omitempty"`
	Mode               *string                         `json:"mode,omitempty"` // all|auto|custom
	PredefinedServices []SettingMdnsPredefinedServices `json:"predefined_services,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Mdns) MarshalJSON() ([]byte, error) {
	type Alias Mdns
	src.Mode = nonZero(src.Mode)
	return json.Marshal((*Alias)(&src))
}

func (dst *Mdns) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Mdns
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

type SettingMdnsCustomServices struct {
	Address *string `json:"address,omitempty"` // ^_[a-zA-Z0-9._-]+\._(tcp|udp)(\.local)?$
	Name    *string `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingMdnsCustomServices) MarshalJSON() ([]byte, error) {
	type Alias SettingMdnsCustomServices
	src.Address = nonZero(src.Address)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingMdnsCustomServices) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingMdnsCustomServices")
	}
	type Alias SettingMdnsCustomServices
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

type SettingMdnsPredefinedServices struct {
	Code *string `json:"code,omitempty"` // amazon_devices|android_tv_remote|apple_airDrop|apple_airPlay|apple_file_sharing|apple_iChat|apple_iTunes|aqara|bose|dns_service_discovery|ftp_servers|google_chromecast|homeKit|matter_network|philips_hue|printers|roku|scanners|shelly|sonos|spotify_connect|ssh_servers|time_capsule|web_servers|windows_file_sharing_samba
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingMdnsPredefinedServices) MarshalJSON() ([]byte, error) {
	type Alias SettingMdnsPredefinedServices
	src.Code = nonZero(src.Code)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingMdnsPredefinedServices) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingMdnsPredefinedServices")
	}
	type Alias SettingMdnsPredefinedServices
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

// MdnsPatch is a partial write of Mdns: unset fields are not sent.
type MdnsPatch struct {
	CustomServices     types.OptSlice[SettingMdnsCustomServices]     `json:"custom_services,omitzero"`
	Mode               types.Opt[string]                             `json:"mode,omitzero"` // all|auto|custom
	PredefinedServices types.OptSlice[SettingMdnsPredefinedServices] `json:"predefined_services,omitzero"`
}

// SettingKey implements Patch.
func (*MdnsPatch) SettingKey() string { return "mdns" }
