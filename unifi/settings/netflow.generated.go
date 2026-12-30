// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Netflow struct {
	BaseSetting

	AutoEngineIDEnabled *bool    `json:"auto_engine_id_enabled"`
	Enabled             *bool    `json:"enabled"`
	EngineID            *int64   `json:"engine_id,omitempty"` // ^$|[1-9][0-9]*
	ExportFrequency     *int64   `json:"export_frequency,omitempty"`
	NetworkIDs          []string `json:"network_ids,omitempty"`
	Port                *int64   `json:"port,omitempty"` // 102[4-9]|10[3-9][0-9]|1[1-9][0-9]{2}|[2-9][0-9]{3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	RefreshRate         *int64   `json:"refresh_rate,omitempty"`
	SamplingMode        *string  `json:"sampling_mode,omitempty"` // off|hash|random|deterministic
	SamplingRate        *int64   `json:"sampling_rate,omitempty"` // [2-9]|[1-9][0-9]{1,3}|1[0-5][0-9]{3}|16[0-2][0-9]{2}|163[0-7][0-9]|1638[0-3]|^$
	Server              *string  `json:"server,omitempty"`        // .{0,252}[^\.]$
	Version             *int64   `json:"version,omitempty"`       // 5|9|10
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Netflow) MarshalJSON() ([]byte, error) {
	type Alias Netflow
	src.AutoEngineIDEnabled = orZero(src.AutoEngineIDEnabled)
	src.Enabled = orZero(src.Enabled)
	src.SamplingMode = nonZero(src.SamplingMode)
	src.Server = nonZero(src.Server)
	return json.Marshal((*Alias)(&src))
}

func (dst *Netflow) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Netflow
	aux := &struct {
		EngineID        *types.Number `json:"engine_id"`
		ExportFrequency *types.Number `json:"export_frequency"`
		Port            *types.Number `json:"port"`
		RefreshRate     *types.Number `json:"refresh_rate"`
		SamplingRate    *types.Number `json:"sampling_rate"`
		Version         *types.Number `json:"version"`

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
	if aux.EngineID != nil {
		if val, err := aux.EngineID.Int64(); err == nil {
			dst.EngineID = &val
		} else if string(*aux.EngineID) == "" {
			dst.EngineID = new(int64)
		}
	}
	if aux.ExportFrequency != nil {
		if val, err := aux.ExportFrequency.Int64(); err == nil {
			dst.ExportFrequency = &val
		} else if string(*aux.ExportFrequency) == "" {
			dst.ExportFrequency = new(int64)
		}
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}
	if aux.RefreshRate != nil {
		if val, err := aux.RefreshRate.Int64(); err == nil {
			dst.RefreshRate = &val
		} else if string(*aux.RefreshRate) == "" {
			dst.RefreshRate = new(int64)
		}
	}
	if aux.SamplingRate != nil {
		if val, err := aux.SamplingRate.Int64(); err == nil {
			dst.SamplingRate = &val
		} else if string(*aux.SamplingRate) == "" {
			dst.SamplingRate = new(int64)
		}
	}
	if aux.Version != nil {
		if val, err := aux.Version.Int64(); err == nil {
			dst.Version = &val
		} else if string(*aux.Version) == "" {
			dst.Version = new(int64)
		}
	}

	return nil
}

// NetflowPatch is a partial write of Netflow: unset fields are not sent.
type NetflowPatch struct {
	AutoEngineIDEnabled types.Opt[bool]        `json:"auto_engine_id_enabled,omitzero"`
	Enabled             types.Opt[bool]        `json:"enabled,omitzero"`
	EngineID            types.Opt[int64]       `json:"engine_id,omitzero"` // ^$|[1-9][0-9]*
	ExportFrequency     types.Opt[int64]       `json:"export_frequency,omitzero"`
	NetworkIDs          types.OptSlice[string] `json:"network_ids,omitzero"`
	Port                types.Opt[int64]       `json:"port,omitzero"` // 102[4-9]|10[3-9][0-9]|1[1-9][0-9]{2}|[2-9][0-9]{3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	RefreshRate         types.Opt[int64]       `json:"refresh_rate,omitzero"`
	SamplingMode        types.Opt[string]      `json:"sampling_mode,omitzero"` // off|hash|random|deterministic
	SamplingRate        types.Opt[int64]       `json:"sampling_rate,omitzero"` // [2-9]|[1-9][0-9]{1,3}|1[0-5][0-9]{3}|16[0-2][0-9]{2}|163[0-7][0-9]|1638[0-3]|^$
	Server              types.Opt[string]      `json:"server,omitzero"`        // .{0,252}[^\.]$
	Version             types.Opt[int64]       `json:"version,omitzero"`       // 5|9|10
}

// SettingKey implements Patch.
func (*NetflowPatch) SettingKey() string { return "netflow" }
