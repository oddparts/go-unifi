// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type RadioAi struct {
	BaseSetting

	AutoAdjustChannelsToCountry *bool                               `json:"auto_adjust_channels_to_country"`
	AutoChannelPresetsType      *string                             `json:"auto_channel_presets_type,omitempty"` // maximum_speed|conservative|custom
	Channels6E                  []int64                             `json:"channels_6e,omitempty"`               // [1-9]|[1-2][0-9]|3[3-9]|[4-5][0-9]|6[0-1]|6[5-9]|[7-8][0-9]|9[0-3]|9[7-9]|1[0-1][0-9]|12[0-5]|129|1[3-4][0-9]|15[0-7]|16[1-9]|1[7-8][0-9]|19[3-9]|2[0-1][0-9]|22[0-1]|22[5-9]|233
	ChannelsBlacklist           []SettingRadioAiChannelsBlacklist   `json:"channels_blacklist,omitempty"`
	ChannelsNa                  []int64                             `json:"channels_na,omitempty"` // 34|36|38|40|42|44|46|48|52|56|60|64|100|104|108|112|116|120|124|128|132|136|140|144|149|153|157|161|165|169
	ChannelsNg                  []int64                             `json:"channels_ng,omitempty"` // 1|2|3|4|5|6|7|8|9|10|11|12|13|14
	CronExpr                    *string                             `json:"cron_expr,omitempty"`
	Default                     *bool                               `json:"default"`
	Enabled                     *bool                               `json:"enabled"`
	ExcludeDevices              []string                            `json:"exclude_devices,omitempty"`       // ([0-9a-z]{2}:){5}[0-9a-z]{2}
	HighPriorityDevices         []string                            `json:"high_priority_devices,omitempty"` // ([0-9a-z]{2}:){5}[0-9a-z]{2}
	HtModesNa                   []int64                             `json:"ht_modes_na,omitempty"`           // ^(20|40|80|160)$
	HtModesNg                   []int64                             `json:"ht_modes_ng,omitempty"`           // ^(20|40)$
	Optimize                    []string                            `json:"optimize,omitempty"`              // channel|power
	Radios                      []string                            `json:"radios,omitempty"`                // na|ng|6e
	RadiosConfiguration         []SettingRadioAiRadiosConfiguration `json:"radios_configuration,omitempty"`
	SettingPreference           *string                             `json:"setting_preference,omitempty"` // auto|manual
	UseXy                       *bool                               `json:"useXY"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src RadioAi) MarshalJSON() ([]byte, error) {
	type Alias RadioAi
	src.AutoAdjustChannelsToCountry = orZero(src.AutoAdjustChannelsToCountry)
	src.AutoChannelPresetsType = nonZero(src.AutoChannelPresetsType)
	src.CronExpr = nonZero(src.CronExpr)
	src.Default = orZero(src.Default)
	src.Enabled = orZero(src.Enabled)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.UseXy = orZero(src.UseXy)
	return json.Marshal((*Alias)(&src))
}

func (dst *RadioAi) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias RadioAi
	aux := &struct {
		Channels6E []types.Number `json:"channels_6e"`
		ChannelsNa []types.Number `json:"channels_na"`
		ChannelsNg []types.Number `json:"channels_ng"`
		HtModesNa  []types.Number `json:"ht_modes_na"`
		HtModesNg  []types.Number `json:"ht_modes_ng"`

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
	if aux.Channels6E != nil {
		dst.Channels6E = make([]int64, len(aux.Channels6E))
	}
	for i, v := range aux.Channels6E {
		if val, err := v.Int64(); err == nil {
			dst.Channels6E[i] = val
		}
	}
	if aux.ChannelsNa != nil {
		dst.ChannelsNa = make([]int64, len(aux.ChannelsNa))
	}
	for i, v := range aux.ChannelsNa {
		if val, err := v.Int64(); err == nil {
			dst.ChannelsNa[i] = val
		}
	}
	if aux.ChannelsNg != nil {
		dst.ChannelsNg = make([]int64, len(aux.ChannelsNg))
	}
	for i, v := range aux.ChannelsNg {
		if val, err := v.Int64(); err == nil {
			dst.ChannelsNg[i] = val
		}
	}
	if aux.HtModesNa != nil {
		dst.HtModesNa = make([]int64, len(aux.HtModesNa))
	}
	for i, v := range aux.HtModesNa {
		if val, err := v.Int64(); err == nil {
			dst.HtModesNa[i] = val
		}
	}
	if aux.HtModesNg != nil {
		dst.HtModesNg = make([]int64, len(aux.HtModesNg))
	}
	for i, v := range aux.HtModesNg {
		if val, err := v.Int64(); err == nil {
			dst.HtModesNg[i] = val
		}
	}

	return nil
}

type SettingRadioAiChannelsBlacklist struct {
	Channel      *int64  `json:"channel,omitempty"`       // [1-9]|[1-9][0-9]|1[0-9][0-9]|2[0-9]|2[0-1][0-9]|22[0-1]|22[5-9]|233
	ChannelWidth *int64  `json:"channel_width,omitempty"` // 20|40|80|160|240|320
	Radio        *string `json:"radio,omitempty"`         // na|ng|6e
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingRadioAiChannelsBlacklist) MarshalJSON() ([]byte, error) {
	type Alias SettingRadioAiChannelsBlacklist
	src.Radio = nonZero(src.Radio)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingRadioAiChannelsBlacklist) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingRadioAiChannelsBlacklist")
	}
	type Alias SettingRadioAiChannelsBlacklist
	aux := &struct {
		Channel      *types.Number `json:"channel"`
		ChannelWidth *types.Number `json:"channel_width"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Channel != nil {
		if val, err := aux.Channel.Int64(); err == nil {
			dst.Channel = &val
		} else if string(*aux.Channel) == "" {
			dst.Channel = new(int64)
		}
	}
	if aux.ChannelWidth != nil {
		if val, err := aux.ChannelWidth.Int64(); err == nil {
			dst.ChannelWidth = &val
		} else if string(*aux.ChannelWidth) == "" {
			dst.ChannelWidth = new(int64)
		}
	}

	return nil
}

type SettingRadioAiRadiosConfiguration struct {
	ChannelWidth *int64  `json:"channel_width,omitempty"` // 20|40|80|160|320
	Dfs          *bool   `json:"dfs"`
	Radio        *string `json:"radio,omitempty"` // na|ng|6e
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingRadioAiRadiosConfiguration) MarshalJSON() ([]byte, error) {
	type Alias SettingRadioAiRadiosConfiguration
	src.Dfs = orZero(src.Dfs)
	src.Radio = nonZero(src.Radio)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingRadioAiRadiosConfiguration) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingRadioAiRadiosConfiguration")
	}
	type Alias SettingRadioAiRadiosConfiguration
	aux := &struct {
		ChannelWidth *types.Number `json:"channel_width"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ChannelWidth != nil {
		if val, err := aux.ChannelWidth.Int64(); err == nil {
			dst.ChannelWidth = &val
		} else if string(*aux.ChannelWidth) == "" {
			dst.ChannelWidth = new(int64)
		}
	}

	return nil
}

// RadioAiPatch is a partial write of RadioAi: unset fields are not sent.
type RadioAiPatch struct {
	AutoAdjustChannelsToCountry types.Opt[bool]                                   `json:"auto_adjust_channels_to_country,omitzero"`
	AutoChannelPresetsType      types.Opt[string]                                 `json:"auto_channel_presets_type,omitzero"` // maximum_speed|conservative|custom
	Channels6E                  types.OptSlice[int64]                             `json:"channels_6e,omitzero"`               // [1-9]|[1-2][0-9]|3[3-9]|[4-5][0-9]|6[0-1]|6[5-9]|[7-8][0-9]|9[0-3]|9[7-9]|1[0-1][0-9]|12[0-5]|129|1[3-4][0-9]|15[0-7]|16[1-9]|1[7-8][0-9]|19[3-9]|2[0-1][0-9]|22[0-1]|22[5-9]|233
	ChannelsBlacklist           types.OptSlice[SettingRadioAiChannelsBlacklist]   `json:"channels_blacklist,omitzero"`
	ChannelsNa                  types.OptSlice[int64]                             `json:"channels_na,omitzero"` // 34|36|38|40|42|44|46|48|52|56|60|64|100|104|108|112|116|120|124|128|132|136|140|144|149|153|157|161|165|169
	ChannelsNg                  types.OptSlice[int64]                             `json:"channels_ng,omitzero"` // 1|2|3|4|5|6|7|8|9|10|11|12|13|14
	CronExpr                    types.Opt[string]                                 `json:"cron_expr,omitzero"`
	Default                     types.Opt[bool]                                   `json:"default,omitzero"`
	Enabled                     types.Opt[bool]                                   `json:"enabled,omitzero"`
	ExcludeDevices              types.OptSlice[string]                            `json:"exclude_devices,omitzero"`       // ([0-9a-z]{2}:){5}[0-9a-z]{2}
	HighPriorityDevices         types.OptSlice[string]                            `json:"high_priority_devices,omitzero"` // ([0-9a-z]{2}:){5}[0-9a-z]{2}
	HtModesNa                   types.OptSlice[int64]                             `json:"ht_modes_na,omitzero"`           // ^(20|40|80|160)$
	HtModesNg                   types.OptSlice[int64]                             `json:"ht_modes_ng,omitzero"`           // ^(20|40)$
	Optimize                    types.OptSlice[string]                            `json:"optimize,omitzero"`              // channel|power
	Radios                      types.OptSlice[string]                            `json:"radios,omitzero"`                // na|ng|6e
	RadiosConfiguration         types.OptSlice[SettingRadioAiRadiosConfiguration] `json:"radios_configuration,omitzero"`
	SettingPreference           types.Opt[string]                                 `json:"setting_preference,omitzero"` // auto|manual
	UseXy                       types.Opt[bool]                                   `json:"useXY,omitzero"`
}

// SettingKey implements Patch.
func (*RadioAiPatch) SettingKey() string { return "radio_ai" }
