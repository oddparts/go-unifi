// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type QOSRule struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	CloudTemplate     *QOSRuleCloudTemplate `json:"cloud_template,omitempty"`
	Destination       *QOSRuleDestination   `json:"destination,omitempty"`
	DownloadBurst     *string               `json:"download_burst,omitempty"`
	DownloadLimitKbps *int64                `json:"download_limit_kbps,omitempty"`
	Enabled           *bool                 `json:"enabled"`
	Index             *int64                `json:"index,omitempty"`
	Name              *string               `json:"name,omitempty"`
	Objective         *string               `json:"objective,omitempty"`
	OriginID          *string               `json:"origin_id,omitempty"`
	OriginType        *string               `json:"origin_type,omitempty"`
	Predefined        *bool                 `json:"predefined"`
	Schedule          *QOSRuleSchedule      `json:"schedule,omitempty"`
	Source            *QOSRuleSource        `json:"source,omitempty"`
	UploadBurst       *string               `json:"upload_burst,omitempty"`
	UploadLimitKbps   *int64                `json:"upload_limit_kbps,omitempty"`
	WANOrVPNNetwork   *string               `json:"wan_or_vpn_network,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src QOSRule) MarshalJSON() ([]byte, error) {
	type Alias QOSRule
	src.DownloadBurst = nonZero(src.DownloadBurst)
	src.Enabled = orZero(src.Enabled)
	src.Name = nonZero(src.Name)
	src.Objective = nonZero(src.Objective)
	src.OriginID = nonZero(src.OriginID)
	src.OriginType = nonZero(src.OriginType)
	src.Predefined = orZero(src.Predefined)
	src.UploadBurst = nonZero(src.UploadBurst)
	src.WANOrVPNNetwork = nonZero(src.WANOrVPNNetwork)
	return json.Marshal((*Alias)(&src))
}

func (dst *QOSRule) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a QOSRule")
	}
	type Alias QOSRule
	aux := &struct {
		DownloadLimitKbps *types.Number `json:"download_limit_kbps"`
		Index             *types.Number `json:"index"`
		UploadLimitKbps   *types.Number `json:"upload_limit_kbps"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DownloadLimitKbps != nil {
		if val, err := aux.DownloadLimitKbps.Int64(); err == nil {
			dst.DownloadLimitKbps = &val
		} else if string(*aux.DownloadLimitKbps) == "" {
			dst.DownloadLimitKbps = new(int64)
		}
	}
	if aux.Index != nil {
		if val, err := aux.Index.Int64(); err == nil {
			dst.Index = &val
		} else if string(*aux.Index) == "" {
			dst.Index = new(int64)
		}
	}
	if aux.UploadLimitKbps != nil {
		if val, err := aux.UploadLimitKbps.Int64(); err == nil {
			dst.UploadLimitKbps = &val
		} else if string(*aux.UploadLimitKbps) == "" {
			dst.UploadLimitKbps = new(int64)
		}
	}

	return nil
}

type QOSRuleCloudTemplate struct {
	AllowOverrides  *bool   `json:"allow_overrides"`
	ConfigID        *string `json:"config_id,omitempty"`
	Detached        *bool   `json:"detached"`
	OrchestrationID *string `json:"orchestration_id,omitempty"`
	Order           *int64  `json:"order,omitempty"`
	OrganizationID  *string `json:"organization_id,omitempty"`
	RevisionID      *string `json:"revision_id,omitempty"`
	TemplateID      *string `json:"template_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src QOSRuleCloudTemplate) MarshalJSON() ([]byte, error) {
	type Alias QOSRuleCloudTemplate
	src.AllowOverrides = orZero(src.AllowOverrides)
	src.ConfigID = nonZero(src.ConfigID)
	src.Detached = orZero(src.Detached)
	src.OrchestrationID = nonZero(src.OrchestrationID)
	src.OrganizationID = nonZero(src.OrganizationID)
	src.RevisionID = nonZero(src.RevisionID)
	src.TemplateID = nonZero(src.TemplateID)
	return json.Marshal((*Alias)(&src))
}

func (dst *QOSRuleCloudTemplate) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias QOSRuleCloudTemplate
	aux := &struct {
		Order *types.Number `json:"order"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Order != nil {
		if val, err := aux.Order.Int64(); err == nil {
			dst.Order = &val
		} else if string(*aux.Order) == "" {
			dst.Order = new(int64)
		}
	}

	return nil
}

type QOSRuleDestination struct {
	AppCategoryIDs     []int64  `json:"app_category_ids,omitempty"`
	AppIDs             []int64  `json:"app_ids,omitempty"`
	IPGroupID          *string  `json:"ip_group_id,omitempty"`
	IPs                []string `json:"ips,omitempty"`
	Iid                *string  `json:"iid,omitempty"`
	MatchingTarget     *string  `json:"matching_target,omitempty"`
	MatchingTargetType *string  `json:"matching_target_type,omitempty"`
	Port               *string  `json:"port,omitempty"`
	PortGroupID        *string  `json:"port_group_id,omitempty"`
	PortMatchingType   *string  `json:"port_matching_type,omitempty"`
	Regions            []string `json:"regions,omitempty"`
	WebDomains         []string `json:"web_domains,omitempty"`
	WebGroupID         *string  `json:"web_group_id,omitempty"`
	WebMatchingType    *string  `json:"web_matching_type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src QOSRuleDestination) MarshalJSON() ([]byte, error) {
	type Alias QOSRuleDestination
	src.IPGroupID = nonZero(src.IPGroupID)
	src.Iid = nonZero(src.Iid)
	src.MatchingTarget = nonZero(src.MatchingTarget)
	src.MatchingTargetType = nonZero(src.MatchingTargetType)
	src.Port = nonZero(src.Port)
	src.PortGroupID = nonZero(src.PortGroupID)
	src.PortMatchingType = nonZero(src.PortMatchingType)
	src.WebGroupID = nonZero(src.WebGroupID)
	src.WebMatchingType = nonZero(src.WebMatchingType)
	return json.Marshal((*Alias)(&src))
}

func (dst *QOSRuleDestination) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias QOSRuleDestination
	aux := &struct {
		AppCategoryIDs []types.Number `json:"app_category_ids"`
		AppIDs         []types.Number `json:"app_ids"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AppCategoryIDs != nil {
		dst.AppCategoryIDs = make([]int64, len(aux.AppCategoryIDs))
	}
	for i, v := range aux.AppCategoryIDs {
		if val, err := v.Int64(); err == nil {
			dst.AppCategoryIDs[i] = val
		}
	}
	if aux.AppIDs != nil {
		dst.AppIDs = make([]int64, len(aux.AppIDs))
	}
	for i, v := range aux.AppIDs {
		if val, err := v.Int64(); err == nil {
			dst.AppIDs[i] = val
		}
	}

	return nil
}

type QOSRuleSchedule struct {
	Date           *string  `json:"date,omitempty"`
	DateEnd        *string  `json:"date_end,omitempty"`
	DateStart      *string  `json:"date_start,omitempty"`
	Mode           *string  `json:"mode,omitempty"`
	RepeatOnDays   []string `json:"repeat_on_days,omitempty"`
	TimeAllDay     *bool    `json:"time_all_day"`
	TimeRangeEnd   *string  `json:"time_range_end,omitempty"`
	TimeRangeStart *string  `json:"time_range_start,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src QOSRuleSchedule) MarshalJSON() ([]byte, error) {
	type Alias QOSRuleSchedule
	src.Date = nonZero(src.Date)
	src.DateEnd = nonZero(src.DateEnd)
	src.DateStart = nonZero(src.DateStart)
	src.Mode = nonZero(src.Mode)
	src.TimeAllDay = orZero(src.TimeAllDay)
	src.TimeRangeEnd = nonZero(src.TimeRangeEnd)
	src.TimeRangeStart = nonZero(src.TimeRangeStart)
	return json.Marshal((*Alias)(&src))
}

func (dst *QOSRuleSchedule) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias QOSRuleSchedule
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

type QOSRuleSource struct {
	ClientMACs     []string `json:"client_macs,omitempty"`
	MatchingTarget *string  `json:"matching_target,omitempty"`
	NetworkIDs     []string `json:"network_ids,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src QOSRuleSource) MarshalJSON() ([]byte, error) {
	type Alias QOSRuleSource
	src.MatchingTarget = nonZero(src.MatchingTarget)
	return json.Marshal((*Alias)(&src))
}

func (dst *QOSRuleSource) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias QOSRuleSource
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

func (c *ApiClient) ListQOSRule(ctx context.Context, site string) ([]QOSRule, error) {
	return bareList[QOSRule](ctx, c, fmt.Sprintf("v2/api/site/%s/qos-rules", site))
}

func (c *ApiClient) GetQOSRule(ctx context.Context, site string, id string) (*QOSRule, error) {
	stored, err := c.ListQOSRule(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *QOSRule) string { return v.ID })
}

func (c *ApiClient) DeleteQOSRule(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/qos-rules/%s", site, id))
}

func (c *ApiClient) CreateQOSRule(ctx context.Context, site string, d *QOSRule) (*QOSRule, error) {
	return bareCreate(ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/qos-rules", site), d, func(v *QOSRule) string { return v.ID })
}

// QOSRuleCloudTemplatePatch is a partial write of QOSRuleCloudTemplate: unset fields are not sent.
type QOSRuleCloudTemplatePatch struct {
	AllowOverrides  Opt[bool]   `json:"allow_overrides,omitzero"`
	ConfigID        Opt[string] `json:"config_id,omitzero"`
	Detached        Opt[bool]   `json:"detached,omitzero"`
	OrchestrationID Opt[string] `json:"orchestration_id,omitzero"`
	Order           Opt[int64]  `json:"order,omitzero"`
	OrganizationID  Opt[string] `json:"organization_id,omitzero"`
	RevisionID      Opt[string] `json:"revision_id,omitzero"`
	TemplateID      Opt[string] `json:"template_id,omitzero"`
}

// QOSRuleDestinationPatch is a partial write of QOSRuleDestination: unset fields are not sent.
type QOSRuleDestinationPatch struct {
	AppCategoryIDs     OptSlice[int64]  `json:"app_category_ids,omitzero"`
	AppIDs             OptSlice[int64]  `json:"app_ids,omitzero"`
	IPGroupID          Opt[string]      `json:"ip_group_id,omitzero"`
	IPs                OptSlice[string] `json:"ips,omitzero"`
	Iid                Opt[string]      `json:"iid,omitzero"`
	MatchingTarget     Opt[string]      `json:"matching_target,omitzero"`
	MatchingTargetType Opt[string]      `json:"matching_target_type,omitzero"`
	Port               Opt[string]      `json:"port,omitzero"`
	PortGroupID        Opt[string]      `json:"port_group_id,omitzero"`
	PortMatchingType   Opt[string]      `json:"port_matching_type,omitzero"`
	Regions            OptSlice[string] `json:"regions,omitzero"`
	WebDomains         OptSlice[string] `json:"web_domains,omitzero"`
	WebGroupID         Opt[string]      `json:"web_group_id,omitzero"`
	WebMatchingType    Opt[string]      `json:"web_matching_type,omitzero"`
}

// QOSRulePatch is a partial write of QOSRule: unset fields are not sent.
type QOSRulePatch struct {
	CloudTemplate     Opt[QOSRuleCloudTemplatePatch] `json:"cloud_template,omitzero"`
	Destination       Opt[QOSRuleDestinationPatch]   `json:"destination,omitzero"`
	DownloadBurst     Opt[string]                    `json:"download_burst,omitzero"`
	DownloadLimitKbps Opt[int64]                     `json:"download_limit_kbps,omitzero"`
	Enabled           Opt[bool]                      `json:"enabled,omitzero"`
	Index             Opt[int64]                     `json:"index,omitzero"`
	Name              Opt[string]                    `json:"name,omitzero"`
	Objective         Opt[string]                    `json:"objective,omitzero"`
	OriginID          Opt[string]                    `json:"origin_id,omitzero"`
	OriginType        Opt[string]                    `json:"origin_type,omitzero"`
	Predefined        Opt[bool]                      `json:"predefined,omitzero"`
	Schedule          Opt[QOSRuleSchedulePatch]      `json:"schedule,omitzero"`
	Source            Opt[QOSRuleSourcePatch]        `json:"source,omitzero"`
	UploadBurst       Opt[string]                    `json:"upload_burst,omitzero"`
	UploadLimitKbps   Opt[int64]                     `json:"upload_limit_kbps,omitzero"`
	WANOrVPNNetwork   Opt[string]                    `json:"wan_or_vpn_network,omitzero"`
}

// QOSRuleSchedulePatch is a partial write of QOSRuleSchedule: unset fields are not sent.
type QOSRuleSchedulePatch struct {
	Date           Opt[string]      `json:"date,omitzero"`
	DateEnd        Opt[string]      `json:"date_end,omitzero"`
	DateStart      Opt[string]      `json:"date_start,omitzero"`
	Mode           Opt[string]      `json:"mode,omitzero"`
	RepeatOnDays   OptSlice[string] `json:"repeat_on_days,omitzero"`
	TimeAllDay     Opt[bool]        `json:"time_all_day,omitzero"`
	TimeRangeEnd   Opt[string]      `json:"time_range_end,omitzero"`
	TimeRangeStart Opt[string]      `json:"time_range_start,omitzero"`
}

// QOSRuleSourcePatch is a partial write of QOSRuleSource: unset fields are not sent.
type QOSRuleSourcePatch struct {
	ClientMACs     OptSlice[string] `json:"client_macs,omitzero"`
	MatchingTarget Opt[string]      `json:"matching_target,omitzero"`
	NetworkIDs     OptSlice[string] `json:"network_ids,omitzero"`
}

// PatchQOSRule overlays p on the stored object and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchQOSRule(ctx context.Context, site, id string, p *QOSRulePatch) (*QOSRule, error) {
	return replaceRMW[QOSRule](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/qos-rules", site), id), p)
}
