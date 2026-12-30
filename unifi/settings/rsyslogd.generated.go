// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Rsyslogd struct {
	BaseSetting

	Contents                    []string `json:"contents,omitempty"` // device|client|firewall_default_policy|triggers|updates|admin_activity|critical|security_detections|vpn|gateway|access_points|switches
	Debug                       *bool    `json:"debug"`
	Enabled                     *bool    `json:"enabled"`
	IP                          *string  `json:"ip,omitempty"`
	LogAllContents              *bool    `json:"log_all_contents"`
	NetconsoleEnabled           *bool    `json:"netconsole_enabled"`
	NetconsoleHost              *string  `json:"netconsole_host,omitempty"`
	NetconsolePort              *int64   `json:"netconsole_port,omitempty"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	Port                        *int64   `json:"port,omitempty"`            // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	ThisController              *bool    `json:"this_controller"`
	ThisControllerEncryptedOnly *bool    `json:"this_controller_encrypted_only"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Rsyslogd) MarshalJSON() ([]byte, error) {
	type Alias Rsyslogd
	src.Debug = orZero(src.Debug)
	src.Enabled = orZero(src.Enabled)
	src.IP = nonZero(src.IP)
	src.LogAllContents = orZero(src.LogAllContents)
	src.NetconsoleEnabled = orZero(src.NetconsoleEnabled)
	src.NetconsoleHost = nonZero(src.NetconsoleHost)
	src.ThisController = orZero(src.ThisController)
	src.ThisControllerEncryptedOnly = orZero(src.ThisControllerEncryptedOnly)
	return json.Marshal((*Alias)(&src))
}

func (dst *Rsyslogd) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Rsyslogd
	aux := &struct {
		NetconsolePort *types.Number `json:"netconsole_port"`
		Port           *types.Number `json:"port"`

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
	if aux.NetconsolePort != nil {
		if val, err := aux.NetconsolePort.Int64(); err == nil {
			dst.NetconsolePort = &val
		} else if string(*aux.NetconsolePort) == "" {
			dst.NetconsolePort = new(int64)
		}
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

// RsyslogdPatch is a partial write of Rsyslogd: unset fields are not sent.
type RsyslogdPatch struct {
	Contents                    types.OptSlice[string] `json:"contents,omitzero"` // device|client|firewall_default_policy|triggers|updates|admin_activity|critical|security_detections|vpn|gateway|access_points|switches
	Debug                       types.Opt[bool]        `json:"debug,omitzero"`
	Enabled                     types.Opt[bool]        `json:"enabled,omitzero"`
	IP                          types.Opt[string]      `json:"ip,omitzero"`
	LogAllContents              types.Opt[bool]        `json:"log_all_contents,omitzero"`
	NetconsoleEnabled           types.Opt[bool]        `json:"netconsole_enabled,omitzero"`
	NetconsoleHost              types.Opt[string]      `json:"netconsole_host,omitzero"`
	NetconsolePort              types.Opt[int64]       `json:"netconsole_port,omitzero"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	Port                        types.Opt[int64]       `json:"port,omitzero"`            // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	ThisController              types.Opt[bool]        `json:"this_controller,omitzero"`
	ThisControllerEncryptedOnly types.Opt[bool]        `json:"this_controller_encrypted_only,omitzero"`
}

// SettingKey implements Patch.
func (*RsyslogdPatch) SettingKey() string { return "rsyslogd" }
