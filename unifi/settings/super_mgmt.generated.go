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

	AnalyticsDisapprovedFor                  *string  `json:"analytics_disapproved_for,omitempty"`
	AutoUpgrade                              *bool    `json:"auto_upgrade"`
	AutobackupCronExpr                       *string  `json:"autobackup_cron_expr,omitempty"`
	AutobackupDays                           *int64   `json:"autobackup_days,omitempty"`
	AutobackupEnabled                        *bool    `json:"autobackup_enabled"`
	AutobackupLocalPath                      *string  `json:"autobackup_local_path,omitempty"`
	AutobackupMaxFiles                       *int64   `json:"autobackup_max_files,omitempty"`
	AutobackupPostActions                    []string `json:"autobackup_post_actions,omitempty"` // copy_local|copy_cloud
	AutobackupTimezone                       *string  `json:"autobackup_timezone,omitempty"`
	BackupToCloudEnabled                     *bool    `json:"backup_to_cloud_enabled"`
	ContactInfoCity                          *string  `json:"contact_info_city,omitempty"`
	ContactInfoCompanyName                   *string  `json:"contact_info_company_name,omitempty"`
	ContactInfoCountry                       *string  `json:"contact_info_country,omitempty"`
	ContactInfoFullName                      *string  `json:"contact_info_full_name,omitempty"`
	ContactInfoPhoneNumber                   *string  `json:"contact_info_phone_number,omitempty"`
	ContactInfoShippingAddress1              *string  `json:"contact_info_shipping_address_1,omitempty"`
	ContactInfoShippingAddress2              *string  `json:"contact_info_shipping_address_2,omitempty"`
	ContactInfoState                         *string  `json:"contact_info_state,omitempty"`
	ContactInfoZip                           *string  `json:"contact_info_zip,omitempty"`
	DataRetentionSettingPreference           *string  `json:"data_retention_setting_preference,omitempty"` // auto|manual
	DataRetentionTimeInHoursFor5MinutesScale *int64   `json:"data_retention_time_in_hours_for_5minutes_scale,omitempty"`
	DataRetentionTimeInHoursForDailyScale    *int64   `json:"data_retention_time_in_hours_for_daily_scale,omitempty"`
	DataRetentionTimeInHoursForHourlyScale   *int64   `json:"data_retention_time_in_hours_for_hourly_scale,omitempty"`
	DataRetentionTimeInHoursForMonthlyScale  *int64   `json:"data_retention_time_in_hours_for_monthly_scale,omitempty"`
	DataRetentionTimeInHoursForOthers        *int64   `json:"data_retention_time_in_hours_for_others,omitempty"`
	DefaultSiteDeviceAuthPasswordAlert       *string  `json:"default_site_device_auth_password_alert,omitempty"` // false
	Discoverable                             *bool    `json:"discoverable"`
	EnableAnalytics                          *bool    `json:"enable_analytics"`
	GoogleMapsApiKey                         *string  `json:"google_maps_api_key,omitempty"`
	ImageMapsUseGoogleEngine                 *bool    `json:"image_maps_use_google_engine"`
	LedEnabled                               *bool    `json:"led_enabled"`
	LiveChat                                 *string  `json:"live_chat,omitempty"` // disabled|super-only|everyone
	MinimumUsableHdSpace                     *int64   `json:"minimum_usable_hd_space,omitempty"`
	MinimumUsableSdSpace                     *int64   `json:"minimum_usable_sd_space,omitempty"`
	MultipleSitesEnabled                     *bool    `json:"multiple_sites_enabled"`
	OverrideInformHost                       *bool    `json:"override_inform_host"`
	OverrideInformHostLocation               *string  `json:"override_inform_host_location,omitempty"`
	SSHPassword                              *string  `json:"x_ssh_password,omitempty"`
	SSHUsername                              *string  `json:"x_ssh_username,omitempty"`
	StoreEnabled                             *string  `json:"store_enabled,omitempty"` // disabled|super-only|everyone
	TimeSeriesPerClientStatsEnabled          *bool    `json:"time_series_per_client_stats_enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperMgmt) MarshalJSON() ([]byte, error) {
	type Alias SuperMgmt
	src.AnalyticsDisapprovedFor = nonZero(src.AnalyticsDisapprovedFor)
	src.AutoUpgrade = orZero(src.AutoUpgrade)
	src.AutobackupCronExpr = nonZero(src.AutobackupCronExpr)
	src.AutobackupEnabled = orZero(src.AutobackupEnabled)
	src.AutobackupLocalPath = nonZero(src.AutobackupLocalPath)
	src.AutobackupTimezone = nonZero(src.AutobackupTimezone)
	src.BackupToCloudEnabled = orZero(src.BackupToCloudEnabled)
	src.ContactInfoCity = nonZero(src.ContactInfoCity)
	src.ContactInfoCompanyName = nonZero(src.ContactInfoCompanyName)
	src.ContactInfoCountry = nonZero(src.ContactInfoCountry)
	src.ContactInfoFullName = nonZero(src.ContactInfoFullName)
	src.ContactInfoPhoneNumber = nonZero(src.ContactInfoPhoneNumber)
	src.ContactInfoShippingAddress1 = nonZero(src.ContactInfoShippingAddress1)
	src.ContactInfoShippingAddress2 = nonZero(src.ContactInfoShippingAddress2)
	src.ContactInfoState = nonZero(src.ContactInfoState)
	src.ContactInfoZip = nonZero(src.ContactInfoZip)
	src.DataRetentionSettingPreference = nonZero(src.DataRetentionSettingPreference)
	src.DefaultSiteDeviceAuthPasswordAlert = nonZero(src.DefaultSiteDeviceAuthPasswordAlert)
	src.Discoverable = orZero(src.Discoverable)
	src.EnableAnalytics = orZero(src.EnableAnalytics)
	src.GoogleMapsApiKey = nonZero(src.GoogleMapsApiKey)
	src.ImageMapsUseGoogleEngine = orZero(src.ImageMapsUseGoogleEngine)
	src.LedEnabled = orZero(src.LedEnabled)
	src.LiveChat = nonZero(src.LiveChat)
	src.MultipleSitesEnabled = orZero(src.MultipleSitesEnabled)
	src.OverrideInformHost = orZero(src.OverrideInformHost)
	src.OverrideInformHostLocation = nonZero(src.OverrideInformHostLocation)
	src.SSHPassword = nonZero(src.SSHPassword)
	src.SSHUsername = nonZero(src.SSHUsername)
	src.StoreEnabled = nonZero(src.StoreEnabled)
	src.TimeSeriesPerClientStatsEnabled = orZero(src.TimeSeriesPerClientStatsEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperMgmt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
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
			dst.AutobackupDays = new(int64)
		}
	}
	if aux.AutobackupMaxFiles != nil {
		if val, err := aux.AutobackupMaxFiles.Int64(); err == nil {
			dst.AutobackupMaxFiles = &val
		} else if string(*aux.AutobackupMaxFiles) == "" {
			dst.AutobackupMaxFiles = new(int64)
		}
	}
	if aux.DataRetentionTimeInHoursFor5MinutesScale != nil {
		if val, err := aux.DataRetentionTimeInHoursFor5MinutesScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursFor5MinutesScale = &val
		} else if string(*aux.DataRetentionTimeInHoursFor5MinutesScale) == "" {
			dst.DataRetentionTimeInHoursFor5MinutesScale = new(int64)
		}
	}
	if aux.DataRetentionTimeInHoursForDailyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForDailyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForDailyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForDailyScale) == "" {
			dst.DataRetentionTimeInHoursForDailyScale = new(int64)
		}
	}
	if aux.DataRetentionTimeInHoursForHourlyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForHourlyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForHourlyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForHourlyScale) == "" {
			dst.DataRetentionTimeInHoursForHourlyScale = new(int64)
		}
	}
	if aux.DataRetentionTimeInHoursForMonthlyScale != nil {
		if val, err := aux.DataRetentionTimeInHoursForMonthlyScale.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForMonthlyScale = &val
		} else if string(*aux.DataRetentionTimeInHoursForMonthlyScale) == "" {
			dst.DataRetentionTimeInHoursForMonthlyScale = new(int64)
		}
	}
	if aux.DataRetentionTimeInHoursForOthers != nil {
		if val, err := aux.DataRetentionTimeInHoursForOthers.Int64(); err == nil {
			dst.DataRetentionTimeInHoursForOthers = &val
		} else if string(*aux.DataRetentionTimeInHoursForOthers) == "" {
			dst.DataRetentionTimeInHoursForOthers = new(int64)
		}
	}
	if aux.MinimumUsableHdSpace != nil {
		if val, err := aux.MinimumUsableHdSpace.Int64(); err == nil {
			dst.MinimumUsableHdSpace = &val
		} else if string(*aux.MinimumUsableHdSpace) == "" {
			dst.MinimumUsableHdSpace = new(int64)
		}
	}
	if aux.MinimumUsableSdSpace != nil {
		if val, err := aux.MinimumUsableSdSpace.Int64(); err == nil {
			dst.MinimumUsableSdSpace = &val
		} else if string(*aux.MinimumUsableSdSpace) == "" {
			dst.MinimumUsableSdSpace = new(int64)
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
