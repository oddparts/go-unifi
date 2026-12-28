// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperMgmt struct {
	BaseSetting

	AnalyticsDisapprovedFor                  string   `json:"analytics_disapproved_for,omitempty"`
	AutoUpgrade                              bool     `json:"auto_upgrade"`
	AutobackupCronExpr                       string   `json:"autobackup_cron_expr,omitempty"`
	AutobackupDays                           *int64   `json:"autobackup_days,omitempty"`
	AutobackupEnabled                        bool     `json:"autobackup_enabled"`
	AutobackupLocalPath                      string   `json:"autobackup_local_path,omitempty"`
	AutobackupMaxFiles                       *int64   `json:"autobackup_max_files,omitempty"`
	AutobackupPostActions                    []string `json:"autobackup_post_actions,omitempty"` // copy_local|copy_cloud
	AutobackupTimezone                       string   `json:"autobackup_timezone,omitempty"`
	BackupToCloudEnabled                     bool     `json:"backup_to_cloud_enabled"`
	ContactInfoCity                          string   `json:"contact_info_city,omitempty"`
	ContactInfoCompanyName                   string   `json:"contact_info_company_name,omitempty"`
	ContactInfoCountry                       string   `json:"contact_info_country,omitempty"`
	ContactInfoFullName                      string   `json:"contact_info_full_name,omitempty"`
	ContactInfoPhoneNumber                   string   `json:"contact_info_phone_number,omitempty"`
	ContactInfoShippingAddress1              string   `json:"contact_info_shipping_address_1,omitempty"`
	ContactInfoShippingAddress2              string   `json:"contact_info_shipping_address_2,omitempty"`
	ContactInfoState                         string   `json:"contact_info_state,omitempty"`
	ContactInfoZip                           string   `json:"contact_info_zip,omitempty"`
	DataRetentionSettingPreference           string   `json:"data_retention_setting_preference,omitempty"` // auto|manual
	DataRetentionTimeInHoursFor5MinutesScale *int64   `json:"data_retention_time_in_hours_for_5minutes_scale,omitempty"`
	DataRetentionTimeInHoursForDailyScale    *int64   `json:"data_retention_time_in_hours_for_daily_scale,omitempty"`
	DataRetentionTimeInHoursForHourlyScale   *int64   `json:"data_retention_time_in_hours_for_hourly_scale,omitempty"`
	DataRetentionTimeInHoursForMonthlyScale  *int64   `json:"data_retention_time_in_hours_for_monthly_scale,omitempty"`
	DataRetentionTimeInHoursForOthers        *int64   `json:"data_retention_time_in_hours_for_others,omitempty"`
	DefaultSiteDeviceAuthPasswordAlert       string   `json:"default_site_device_auth_password_alert,omitempty"` // false
	Discoverable                             bool     `json:"discoverable"`
	EnableAnalytics                          bool     `json:"enable_analytics"`
	GoogleMapsApiKey                         string   `json:"google_maps_api_key,omitempty"`
	ImageMapsUseGoogleEngine                 bool     `json:"image_maps_use_google_engine"`
	LedEnabled                               bool     `json:"led_enabled"`
	LiveChat                                 string   `json:"live_chat,omitempty"` // disabled|super-only|everyone
	MinimumUsableHdSpace                     *int64   `json:"minimum_usable_hd_space,omitempty"`
	MinimumUsableSdSpace                     *int64   `json:"minimum_usable_sd_space,omitempty"`
	MultipleSitesEnabled                     bool     `json:"multiple_sites_enabled"`
	OverrideInformHost                       bool     `json:"override_inform_host"`
	OverrideInformHostLocation               string   `json:"override_inform_host_location,omitempty"`
	SSHPassword                              string   `json:"x_ssh_password,omitempty"`
	SSHUsername                              string   `json:"x_ssh_username,omitempty"`
	StoreEnabled                             string   `json:"store_enabled,omitempty"` // disabled|super-only|everyone
	TimeSeriesPerClientStatsEnabled          bool     `json:"time_series_per_client_stats_enabled"`
}

func (dst *SuperMgmt) UnmarshalJSON(b []byte) error {
	type Alias SuperMgmt
	aux := &struct {
		AutobackupDays                           *types.Number `json:"autobackup_days"`
		AutobackupMaxFiles                       *types.Number `json:"autobackup_max_files"`
		DataRetentionTimeInHoursFor5MinutesScale *types.Number `json:"data_retention_time_in_hours_for_5minutes_scale"`
		DataRetentionTimeInHoursForDailyScale    *types.Number `json:"data_retention_time_in_hours_for_daily_scale"`
		DataRetentionTimeInHoursForHourlyScale   *types.Number `json:"data_retention_time_in_hours_for_hourly_scale"`
		DataRetentionTimeInHoursForMonthlyScale  *types.Number `json:"data_retention_time_in_hours_for_monthly_scale"`
		DataRetentionTimeInHoursForOthers        *types.Number `json:"data_retention_time_in_hours_for_others"`
		MinimumUsableHdSpace                     *types.Number `json:"minimum_usable_hd_space"`
		MinimumUsableSdSpace                     *types.Number `json:"minimum_usable_sd_space"`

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
	if aux.AutobackupDays != nil {
		if val, err := aux.AutobackupDays.Int64(); err == nil {
			dst.AutobackupDays = &val
		} else if string(*aux.AutobackupDays) == "" {
			var zero int64
			dst.AutobackupDays = &zero
		}
	}
	if aux.AutobackupMaxFiles != nil {
		if val, err := aux.AutobackupMaxFiles.Int64(); err == nil {
			dst.AutobackupMaxFiles = &val
		} else if string(*aux.AutobackupMaxFiles) == "" {
			var zero int64
			dst.AutobackupMaxFiles = &zero
		}
	}
	if aux.DataRetentionTimeInHoursFor5MinutesScale != nil {
		if val, err := aux.DataRetentionTimeInHoursFor5MinutesScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursFor5MinutesScale = &val
		} else if string(*aux.DataRetentionTimeInHoursFor5MinutesScale) == "" {
			var zero int64
			dst.DataRetentionTimeInHoursFor5MinutesScale = &zero
		}
	}
	if aux.DataRetentionTimeInHoursForDailyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForDailyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForDailyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForDailyScale) == "" {
			var zero int64
			dst.DataRetentionTimeInHoursForDailyScale = &zero
		}
	}
	if aux.DataRetentionTimeInHoursForHourlyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForHourlyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForHourlyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForHourlyScale) == "" {
			var zero int64
			dst.DataRetentionTimeInHoursForHourlyScale = &zero
		}
	}
	if aux.DataRetentionTimeInHoursForMonthlyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForMonthlyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForMonthlyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForMonthlyScale) == "" {
			var zero int64
			dst.DataRetentionTimeInHoursForMonthlyScale = &zero
		}
	}
	if aux.DataRetentionTimeInHoursForOthers != nil {
		if val, err := aux.DataRetentionTimeInHoursForOthers.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForOthers = &val
		} else if string(*aux.DataRetentionTimeInHoursForOthers) == "" {
			var zero int64
			dst.DataRetentionTimeInHoursForOthers = &zero
		}
	}
	if aux.MinimumUsableHdSpace != nil {
		if val, err := aux.MinimumUsableHdSpace.Int64(); err == nil {
			dst.MinimumUsableHdSpace = &val
		} else if string(*aux.MinimumUsableHdSpace) == "" {
			var zero int64
			dst.MinimumUsableHdSpace = &zero
		}
	}
	if aux.MinimumUsableSdSpace != nil {
		if val, err := aux.MinimumUsableSdSpace.Int64(); err == nil {
			dst.MinimumUsableSdSpace = &val
		} else if string(*aux.MinimumUsableSdSpace) == "" {
			var zero int64
			dst.MinimumUsableSdSpace = &zero
		}
	}

	return nil
}

// SuperMgmtPatch is a partial write of SuperMgmt: unset fields are not sent.
type SuperMgmtPatch struct {
	AnalyticsDisapprovedFor                  types.Opt[string]      `json:"analytics_disapproved_for,omitzero"`
	AutoUpgrade                              types.Opt[bool]        `json:"auto_upgrade,omitzero"`
	AutobackupCronExpr                       types.Opt[string]      `json:"autobackup_cron_expr,omitzero"`
	AutobackupDays                           types.Opt[int64]       `json:"autobackup_days,omitzero"`
	AutobackupEnabled                        types.Opt[bool]        `json:"autobackup_enabled,omitzero"`
	AutobackupLocalPath                      types.Opt[string]      `json:"autobackup_local_path,omitzero"`
	AutobackupMaxFiles                       types.Opt[int64]       `json:"autobackup_max_files,omitzero"`
	AutobackupPostActions                    types.OptSlice[string] `json:"autobackup_post_actions,omitzero"` // copy_local|copy_cloud
	AutobackupTimezone                       types.Opt[string]      `json:"autobackup_timezone,omitzero"`
	BackupToCloudEnabled                     types.Opt[bool]        `json:"backup_to_cloud_enabled,omitzero"`
	ContactInfoCity                          types.Opt[string]      `json:"contact_info_city,omitzero"`
	ContactInfoCompanyName                   types.Opt[string]      `json:"contact_info_company_name,omitzero"`
	ContactInfoCountry                       types.Opt[string]      `json:"contact_info_country,omitzero"`
	ContactInfoFullName                      types.Opt[string]      `json:"contact_info_full_name,omitzero"`
	ContactInfoPhoneNumber                   types.Opt[string]      `json:"contact_info_phone_number,omitzero"`
	ContactInfoShippingAddress1              types.Opt[string]      `json:"contact_info_shipping_address_1,omitzero"`
	ContactInfoShippingAddress2              types.Opt[string]      `json:"contact_info_shipping_address_2,omitzero"`
	ContactInfoState                         types.Opt[string]      `json:"contact_info_state,omitzero"`
	ContactInfoZip                           types.Opt[string]      `json:"contact_info_zip,omitzero"`
	DataRetentionSettingPreference           types.Opt[string]      `json:"data_retention_setting_preference,omitzero"` // auto|manual
	DataRetentionTimeInHoursFor5MinutesScale types.Opt[int64]       `json:"data_retention_time_in_hours_for_5minutes_scale,omitzero"`
	DataRetentionTimeInHoursForDailyScale    types.Opt[int64]       `json:"data_retention_time_in_hours_for_daily_scale,omitzero"`
	DataRetentionTimeInHoursForHourlyScale   types.Opt[int64]       `json:"data_retention_time_in_hours_for_hourly_scale,omitzero"`
	DataRetentionTimeInHoursForMonthlyScale  types.Opt[int64]       `json:"data_retention_time_in_hours_for_monthly_scale,omitzero"`
	DataRetentionTimeInHoursForOthers        types.Opt[int64]       `json:"data_retention_time_in_hours_for_others,omitzero"`
	DefaultSiteDeviceAuthPasswordAlert       types.Opt[string]      `json:"default_site_device_auth_password_alert,omitzero"` // false
	Discoverable                             types.Opt[bool]        `json:"discoverable,omitzero"`
	EnableAnalytics                          types.Opt[bool]        `json:"enable_analytics,omitzero"`
	GoogleMapsApiKey                         types.Opt[string]      `json:"google_maps_api_key,omitzero"`
	ImageMapsUseGoogleEngine                 types.Opt[bool]        `json:"image_maps_use_google_engine,omitzero"`
	LedEnabled                               types.Opt[bool]        `json:"led_enabled,omitzero"`
	LiveChat                                 types.Opt[string]      `json:"live_chat,omitzero"` // disabled|super-only|everyone
	MinimumUsableHdSpace                     types.Opt[int64]       `json:"minimum_usable_hd_space,omitzero"`
	MinimumUsableSdSpace                     types.Opt[int64]       `json:"minimum_usable_sd_space,omitzero"`
	MultipleSitesEnabled                     types.Opt[bool]        `json:"multiple_sites_enabled,omitzero"`
	OverrideInformHost                       types.Opt[bool]        `json:"override_inform_host,omitzero"`
	OverrideInformHostLocation               types.Opt[string]      `json:"override_inform_host_location,omitzero"`
	SSHPassword                              types.Opt[string]      `json:"x_ssh_password,omitzero"`
	SSHUsername                              types.Opt[string]      `json:"x_ssh_username,omitzero"`
	StoreEnabled                             types.Opt[string]      `json:"store_enabled,omitzero"` // disabled|super-only|everyone
	TimeSeriesPerClientStatsEnabled          types.Opt[bool]        `json:"time_series_per_client_stats_enabled,omitzero"`
}

// SettingKey implements Patch.
func (*SuperMgmtPatch) SettingKey() string { return "super_mgmt" }
