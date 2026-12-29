// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type ContentFiltering struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AllowList     []string                       `json:"allow_list"`
	BlockList     []string                       `json:"block_list"`
	Categories    []string                       `json:"categories"` // ADULT|ADVERTISEMENT|ALCOHOL|ANONYMIZERS|APIS|ART|ARTIFICIAL_INTELLIGENCE|ARTS_AND_CRAFTS|ASTROLOGY|AUCTIONS_AND_MARKETPLACES|AUDIO_STREAMING|BLOGS|BODY_ART|BOTNETS|BUSINESS|CARTOONS_AND_ANIME|CHAT|CHILD_ABUSE|CIPA|CLOTHING|COMIC_BOOKS|COUNTERFEIT_BRANDS|COUPONS|CRYPTOCURRENCY|CRYPTOMINING|DATING_AND_RELATIONSHIPS|DECEPTIVE_ADS|DGA_DOMAINS|DIGITAL_POSTCARDS|DIGITAL_SAFETY|DNS_TUNNELING|DRUGS|ECOMMERCE|ECONOMY_AND_FINANCE|EDUCATION|EDUCATIONAL_INSTITUTIONS|EMPTY_DOMAINS|ENTERTAINMENT|FAMILY|FASHION|FILE_SHARING|FINE_ARTS|FOOD_AND_DRINK|FORUMS|GAMBLING|GAMING|GOVERNMENT|HACKING|HATE_SPEECH_AND_EXTREMISM|HEALTH_AND_FITNESS|HOBBIES_AND_INTERESTS|HOME_AND_GARDEN|HOME_VIDEO|HUMOR|INCLUSION|INSTANT_MESSENGERS|INTERNET_CALLING_AND_VOIP|IT_SERVICES|JOB_SEARCH_AND_CAREERS|LIFESTYLE|LINGERIE_AND_BIKINI|LOGIN_SCREENS|MAGAZINES|MALWARE|MEDIA_AND_FILE_HOSTING|MESSAGING|MISCELLANEOUS|MOVIES|MUSIC|NEWLY_DISCOVERED_DOMAINS|NEWLY_REGISTERED_DOMAINS|NEWS_AND_MEDIA|NUDITY|PARANORMAL|PARENTING|PARKED_DOMAINS|PEER_TO_PEER|PETS|PHISHING|PHOTOGRAPHY|PHOTO_SHARING|POLITICS|PORNOGRAPHY|PORTALS|PRIVATE_IP_ADDRESSES|PROFANITY|PROFESSIONAL_NETWORKING|QUESTIONABLE_ACTIVITIES|RADIO|REAL_ESTATE|REDIRECTORS|RELIGION|SAFE_FOR_KIDS|SCIENCE|SEARCH_ENGINES|SEXUALITY|SEX_EDUCATION|SHOPPING|SOCIAL_NETWORKS|SPACE_AND_ASTRONOMY|SPAM|SPORTS|SPYWARE|SWIMSUITS|TECHNOLOGY|TELEVISION|TOBACCO|TRANSLATORS|TRAVEL|UNREACHABLE_DOMAINS|UNRELIABLE_INFORMATION|VEHICLES|VIDEO_STREAMING|VIOLENCE|WEAPONS|WEATHER|WEBMAIL
	ClientMACs    []string                       `json:"client_macs"`
	CloudTemplate *ContentFilteringCloudTemplate `json:"cloud_template,omitempty"`
	Enabled       *bool                          `json:"enabled"`
	Name          *string                        `json:"name"`
	NetworkIDs    []string                       `json:"network_ids"`
	SafeSearch    []string                       `json:"safe_search"` // BING|GOOGLE|YOUTUBE
	Schedule      *ContentFilteringSchedule      `json:"schedule,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ContentFiltering) MarshalJSON() ([]byte, error) {
	type Alias ContentFiltering
	src.Enabled = orZero(src.Enabled)
	src.Name = orZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *ContentFiltering) UnmarshalJSON(b []byte) error {
	type Alias ContentFiltering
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

type ContentFilteringCloudTemplate struct {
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
func (src ContentFilteringCloudTemplate) MarshalJSON() ([]byte, error) {
	type Alias ContentFilteringCloudTemplate
	src.AllowOverrides = orZero(src.AllowOverrides)
	src.ConfigID = nonZero(src.ConfigID)
	src.Detached = orZero(src.Detached)
	src.OrchestrationID = nonZero(src.OrchestrationID)
	src.OrganizationID = nonZero(src.OrganizationID)
	src.RevisionID = nonZero(src.RevisionID)
	src.TemplateID = nonZero(src.TemplateID)
	return json.Marshal((*Alias)(&src))
}

func (dst *ContentFilteringCloudTemplate) UnmarshalJSON(b []byte) error {
	type Alias ContentFilteringCloudTemplate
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

type ContentFilteringSchedule struct {
	Date           *string  `json:"date,omitempty"`
	DateEnd        *string  `json:"date_end,omitempty"`
	DateStart      *string  `json:"date_start,omitempty"`
	Mode           *string  `json:"mode,omitempty"`           // ALWAYS|CUSTOM|EVERY_DAY|EVERY_WEEK|ONE_TIME_ONLY
	RepeatOnDays   []string `json:"repeat_on_days,omitempty"` // fri|mon|sat|sun|thu|tue|wed
	TimeAllDay     *bool    `json:"time_all_day"`
	TimeRangeEnd   *string  `json:"time_range_end,omitempty"`
	TimeRangeStart *string  `json:"time_range_start,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ContentFilteringSchedule) MarshalJSON() ([]byte, error) {
	type Alias ContentFilteringSchedule
	src.Date = nonZero(src.Date)
	src.DateEnd = nonZero(src.DateEnd)
	src.DateStart = nonZero(src.DateStart)
	src.Mode = nonZero(src.Mode)
	src.TimeAllDay = orZero(src.TimeAllDay)
	src.TimeRangeEnd = nonZero(src.TimeRangeEnd)
	src.TimeRangeStart = nonZero(src.TimeRangeStart)
	return json.Marshal((*Alias)(&src))
}

func (dst *ContentFilteringSchedule) UnmarshalJSON(b []byte) error {
	type Alias ContentFilteringSchedule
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

func (c *ApiClient) listContentFiltering(ctx context.Context, site string, query ...map[string]string) ([]ContentFiltering, error) {
	return bareList[ContentFiltering](ctx, c, fmt.Sprintf("v2/api/site/%s/content-filtering", site), query...)
}

func (c *ApiClient) GetContentFiltering(ctx context.Context, site string, id string) (*ContentFiltering, error) {
	stored, err := c.listContentFiltering(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *ContentFiltering) string { return v.ID })
}

func (c *ApiClient) DeleteContentFiltering(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/content-filtering/%s", site, id))
}

func (c *ApiClient) CreateContentFiltering(ctx context.Context, site string, d *ContentFiltering) (*ContentFiltering, error) {
	return bareOne[ContentFiltering](ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/content-filtering/create", site), d)
}

// UpdateContentFilteringFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateContentFilteringFields(ctx context.Context, site string, d *ContentFiltering, fields ...string) (*ContentFiltering, error) {
	return bareMasked(ctx, c, fmt.Sprintf("v2/api/site/%s/content-filtering", site), fmt.Sprintf("v2/api/site/%s/content-filtering/%s", site, d.ID), d.ID, d, fields)
}

func (c *ApiClient) UpdateContentFiltering(ctx context.Context, site string, d *ContentFiltering) (*ContentFiltering, error) {
	return bareOne[ContentFiltering](ctx, c, http.MethodPut, fmt.Sprintf("v2/api/site/%s/content-filtering/%s", site, d.ID), d)
}

// ContentFilteringCloudTemplatePatch is a partial write of ContentFilteringCloudTemplate: unset fields are not sent.
type ContentFilteringCloudTemplatePatch struct {
	AllowOverrides  Opt[bool]   `json:"allow_overrides,omitzero"`
	ConfigID        Opt[string] `json:"config_id,omitzero"`
	Detached        Opt[bool]   `json:"detached,omitzero"`
	OrchestrationID Opt[string] `json:"orchestration_id,omitzero"`
	Order           Opt[int64]  `json:"order,omitzero"`
	OrganizationID  Opt[string] `json:"organization_id,omitzero"`
	RevisionID      Opt[string] `json:"revision_id,omitzero"`
	TemplateID      Opt[string] `json:"template_id,omitzero"`
}

// ContentFilteringPatch is a partial write of ContentFiltering: unset fields are not sent.
type ContentFilteringPatch struct {
	AllowList     OptSlice[string]                        `json:"allow_list,omitzero"`
	BlockList     OptSlice[string]                        `json:"block_list,omitzero"`
	Categories    OptSlice[string]                        `json:"categories,omitzero"` // ADULT|ADVERTISEMENT|ALCOHOL|ANONYMIZERS|APIS|ART|ARTIFICIAL_INTELLIGENCE|ARTS_AND_CRAFTS|ASTROLOGY|AUCTIONS_AND_MARKETPLACES|AUDIO_STREAMING|BLOGS|BODY_ART|BOTNETS|BUSINESS|CARTOONS_AND_ANIME|CHAT|CHILD_ABUSE|CIPA|CLOTHING|COMIC_BOOKS|COUNTERFEIT_BRANDS|COUPONS|CRYPTOCURRENCY|CRYPTOMINING|DATING_AND_RELATIONSHIPS|DECEPTIVE_ADS|DGA_DOMAINS|DIGITAL_POSTCARDS|DIGITAL_SAFETY|DNS_TUNNELING|DRUGS|ECOMMERCE|ECONOMY_AND_FINANCE|EDUCATION|EDUCATIONAL_INSTITUTIONS|EMPTY_DOMAINS|ENTERTAINMENT|FAMILY|FASHION|FILE_SHARING|FINE_ARTS|FOOD_AND_DRINK|FORUMS|GAMBLING|GAMING|GOVERNMENT|HACKING|HATE_SPEECH_AND_EXTREMISM|HEALTH_AND_FITNESS|HOBBIES_AND_INTERESTS|HOME_AND_GARDEN|HOME_VIDEO|HUMOR|INCLUSION|INSTANT_MESSENGERS|INTERNET_CALLING_AND_VOIP|IT_SERVICES|JOB_SEARCH_AND_CAREERS|LIFESTYLE|LINGERIE_AND_BIKINI|LOGIN_SCREENS|MAGAZINES|MALWARE|MEDIA_AND_FILE_HOSTING|MESSAGING|MISCELLANEOUS|MOVIES|MUSIC|NEWLY_DISCOVERED_DOMAINS|NEWLY_REGISTERED_DOMAINS|NEWS_AND_MEDIA|NUDITY|PARANORMAL|PARENTING|PARKED_DOMAINS|PEER_TO_PEER|PETS|PHISHING|PHOTOGRAPHY|PHOTO_SHARING|POLITICS|PORNOGRAPHY|PORTALS|PRIVATE_IP_ADDRESSES|PROFANITY|PROFESSIONAL_NETWORKING|QUESTIONABLE_ACTIVITIES|RADIO|REAL_ESTATE|REDIRECTORS|RELIGION|SAFE_FOR_KIDS|SCIENCE|SEARCH_ENGINES|SEXUALITY|SEX_EDUCATION|SHOPPING|SOCIAL_NETWORKS|SPACE_AND_ASTRONOMY|SPAM|SPORTS|SPYWARE|SWIMSUITS|TECHNOLOGY|TELEVISION|TOBACCO|TRANSLATORS|TRAVEL|UNREACHABLE_DOMAINS|UNRELIABLE_INFORMATION|VEHICLES|VIDEO_STREAMING|VIOLENCE|WEAPONS|WEATHER|WEBMAIL
	ClientMACs    OptSlice[string]                        `json:"client_macs,omitzero"`
	CloudTemplate Opt[ContentFilteringCloudTemplatePatch] `json:"cloud_template,omitzero"`
	Enabled       Opt[bool]                               `json:"enabled,omitzero"`
	Name          Opt[string]                             `json:"name,omitzero"`
	NetworkIDs    OptSlice[string]                        `json:"network_ids,omitzero"`
	SafeSearch    OptSlice[string]                        `json:"safe_search,omitzero"` // BING|GOOGLE|YOUTUBE
	Schedule      Opt[ContentFilteringSchedulePatch]      `json:"schedule,omitzero"`
}

// ContentFilteringSchedulePatch is a partial write of ContentFilteringSchedule: unset fields are not sent.
type ContentFilteringSchedulePatch struct {
	Date           Opt[string]      `json:"date,omitzero"`
	DateEnd        Opt[string]      `json:"date_end,omitzero"`
	DateStart      Opt[string]      `json:"date_start,omitzero"`
	Mode           Opt[string]      `json:"mode,omitzero"`           // ALWAYS|CUSTOM|EVERY_DAY|EVERY_WEEK|ONE_TIME_ONLY
	RepeatOnDays   OptSlice[string] `json:"repeat_on_days,omitzero"` // fri|mon|sat|sun|thu|tue|wed
	TimeAllDay     Opt[bool]        `json:"time_all_day,omitzero"`
	TimeRangeEnd   Opt[string]      `json:"time_range_end,omitzero"`
	TimeRangeStart Opt[string]      `json:"time_range_start,omitzero"`
}

// PatchContentFiltering overlays p on the stored object and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchContentFiltering(ctx context.Context, site, id string, p *ContentFilteringPatch) (*ContentFiltering, error) {
	return replaceRMW[ContentFiltering](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/content-filtering", site), id), p)
}
