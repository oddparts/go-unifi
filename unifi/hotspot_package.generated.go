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

type HotspotPackage struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Amount                         *float64 `json:"amount,omitempty"`
	ChargedAs                      *string  `json:"charged_as,omitempty"`
	Currency                       *string  `json:"currency,omitempty"` // [A-Z]{3}
	CustomPaymentFieldsEnabled     *bool    `json:"custom_payment_fields_enabled"`
	Hours                          *int64   `json:"hours,omitempty"`
	Index                          *int64   `json:"index,omitempty"`
	LimitDown                      *int64   `json:"limit_down,omitempty"`
	LimitOverwrite                 *bool    `json:"limit_overwrite"`
	LimitQuota                     *int64   `json:"limit_quota,omitempty"`
	LimitUp                        *int64   `json:"limit_up,omitempty"`
	Name                           *string  `json:"name,omitempty"`
	PaymentFieldsAddressEnabled    *bool    `json:"payment_fields_address_enabled"`
	PaymentFieldsAddressRequired   *bool    `json:"payment_fields_address_required"`
	PaymentFieldsCityEnabled       *bool    `json:"payment_fields_city_enabled"`
	PaymentFieldsCityRequired      *bool    `json:"payment_fields_city_required"`
	PaymentFieldsCountryEnabled    *bool    `json:"payment_fields_country_enabled"`
	PaymentFieldsCountryRequired   *bool    `json:"payment_fields_country_required"`
	PaymentFieldsEmailEnabled      *bool    `json:"payment_fields_email_enabled"`
	PaymentFieldsEmailRequired     *bool    `json:"payment_fields_email_required"`
	PaymentFieldsFirstNameEnabled  *bool    `json:"payment_fields_first_name_enabled"`
	PaymentFieldsFirstNameRequired *bool    `json:"payment_fields_first_name_required"`
	PaymentFieldsLastNameEnabled   *bool    `json:"payment_fields_last_name_enabled"`
	PaymentFieldsLastNameRequired  *bool    `json:"payment_fields_last_name_required"`
	PaymentFieldsStateEnabled      *bool    `json:"payment_fields_state_enabled"`
	PaymentFieldsStateRequired     *bool    `json:"payment_fields_state_required"`
	PaymentFieldsZipEnabled        *bool    `json:"payment_fields_zip_enabled"`
	PaymentFieldsZipRequired       *bool    `json:"payment_fields_zip_required"`
	TrialDurationMinutes           *int64   `json:"trial_duration_minutes,omitempty"`
	TrialReset                     *float64 `json:"trial_reset,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src HotspotPackage) MarshalJSON() ([]byte, error) {
	type Alias HotspotPackage
	src.Amount = nonZero(src.Amount)
	src.ChargedAs = nonZero(src.ChargedAs)
	src.Currency = nonZero(src.Currency)
	src.CustomPaymentFieldsEnabled = orZero(src.CustomPaymentFieldsEnabled)
	src.LimitOverwrite = orZero(src.LimitOverwrite)
	src.Name = nonZero(src.Name)
	src.PaymentFieldsAddressEnabled = orZero(src.PaymentFieldsAddressEnabled)
	src.PaymentFieldsAddressRequired = orZero(src.PaymentFieldsAddressRequired)
	src.PaymentFieldsCityEnabled = orZero(src.PaymentFieldsCityEnabled)
	src.PaymentFieldsCityRequired = orZero(src.PaymentFieldsCityRequired)
	src.PaymentFieldsCountryEnabled = orZero(src.PaymentFieldsCountryEnabled)
	src.PaymentFieldsCountryRequired = orZero(src.PaymentFieldsCountryRequired)
	src.PaymentFieldsEmailEnabled = orZero(src.PaymentFieldsEmailEnabled)
	src.PaymentFieldsEmailRequired = orZero(src.PaymentFieldsEmailRequired)
	src.PaymentFieldsFirstNameEnabled = orZero(src.PaymentFieldsFirstNameEnabled)
	src.PaymentFieldsFirstNameRequired = orZero(src.PaymentFieldsFirstNameRequired)
	src.PaymentFieldsLastNameEnabled = orZero(src.PaymentFieldsLastNameEnabled)
	src.PaymentFieldsLastNameRequired = orZero(src.PaymentFieldsLastNameRequired)
	src.PaymentFieldsStateEnabled = orZero(src.PaymentFieldsStateEnabled)
	src.PaymentFieldsStateRequired = orZero(src.PaymentFieldsStateRequired)
	src.PaymentFieldsZipEnabled = orZero(src.PaymentFieldsZipEnabled)
	src.PaymentFieldsZipRequired = orZero(src.PaymentFieldsZipRequired)
	src.TrialReset = nonZero(src.TrialReset)
	return json.Marshal((*Alias)(&src))
}

func (dst *HotspotPackage) UnmarshalJSON(b []byte) error {
	type Alias HotspotPackage
	aux := &struct {
		Amount               *types.Number `json:"amount"`
		Hours                *types.Number `json:"hours"`
		Index                *types.Number `json:"index"`
		LimitDown            *types.Number `json:"limit_down"`
		LimitQuota           *types.Number `json:"limit_quota"`
		LimitUp              *types.Number `json:"limit_up"`
		TrialDurationMinutes *types.Number `json:"trial_duration_minutes"`
		TrialReset           *types.Number `json:"trial_reset"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Amount != nil {
		if val, err := aux.Amount.Float64(); err == nil {
			dst.Amount = &val
		} else if string(*aux.Amount) == "" {
			dst.Amount = new(float64)
		}
	}
	if aux.Hours != nil {
		if val, err := aux.Hours.Int64(); err == nil {
			dst.Hours = &val
		} else if string(*aux.Hours) == "" {
			dst.Hours = new(int64)
		}
	}
	if aux.Index != nil {
		if val, err := aux.Index.Int64(); err == nil {
			dst.Index = &val
		} else if string(*aux.Index) == "" {
			dst.Index = new(int64)
		}
	}
	if aux.LimitDown != nil {
		if val, err := aux.LimitDown.Int64(); err == nil {
			dst.LimitDown = &val
		} else if string(*aux.LimitDown) == "" {
			dst.LimitDown = new(int64)
		}
	}
	if aux.LimitQuota != nil {
		if val, err := aux.LimitQuota.Int64(); err == nil {
			dst.LimitQuota = &val
		} else if string(*aux.LimitQuota) == "" {
			dst.LimitQuota = new(int64)
		}
	}
	if aux.LimitUp != nil {
		if val, err := aux.LimitUp.Int64(); err == nil {
			dst.LimitUp = &val
		} else if string(*aux.LimitUp) == "" {
			dst.LimitUp = new(int64)
		}
	}
	if aux.TrialDurationMinutes != nil {
		if val, err := aux.TrialDurationMinutes.Int64(); err == nil {
			dst.TrialDurationMinutes = &val
		} else if string(*aux.TrialDurationMinutes) == "" {
			dst.TrialDurationMinutes = new(int64)
		}
	}
	if aux.TrialReset != nil {
		if val, err := aux.TrialReset.Float64(); err == nil {
			dst.TrialReset = &val
		} else if string(*aux.TrialReset) == "" {
			dst.TrialReset = new(float64)
		}
	}

	return nil
}

func (c *ApiClient) ListHotspotPackage(ctx context.Context, site string) ([]HotspotPackage, error) {
	return envelopeList[HotspotPackage](ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotpackage", site))
}

func (c *ApiClient) GetHotspotPackage(ctx context.Context, site string, id string) (*HotspotPackage, error) {
	return envelopeOne[HotspotPackage](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/hotspotpackage/%s", site, id), nil)
}

func (c *ApiClient) DeleteHotspotPackage(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotpackage/%s", site, id))
}

func (c *ApiClient) CreateHotspotPackage(ctx context.Context, site string, d *HotspotPackage) (*HotspotPackage, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/hotspotpackage", site), d, func(v *HotspotPackage) string { return v.ID })
}

// UpdateHotspotPackageFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateHotspotPackageFields(ctx context.Context, site string, d *HotspotPackage, fields ...string) (*HotspotPackage, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotpackage/%s", site, d.ID), d, fields, func() (*HotspotPackage, error) { return c.GetHotspotPackage(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateHotspotPackage(ctx context.Context, site string, d *HotspotPackage) (*HotspotPackage, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotpackage/%s", site, d.ID), d, func() (*HotspotPackage, error) { return c.GetHotspotPackage(ctx, site, d.ID) })
}

// HotspotPackagePatch is a partial write of HotspotPackage: unset fields are not sent.
type HotspotPackagePatch struct {
	Amount                         Opt[float64] `json:"amount,omitzero"`
	ChargedAs                      Opt[string]  `json:"charged_as,omitzero"`
	Currency                       Opt[string]  `json:"currency,omitzero"` // [A-Z]{3}
	CustomPaymentFieldsEnabled     Opt[bool]    `json:"custom_payment_fields_enabled,omitzero"`
	Hours                          Opt[int64]   `json:"hours,omitzero"`
	Index                          Opt[int64]   `json:"index,omitzero"`
	LimitDown                      Opt[int64]   `json:"limit_down,omitzero"`
	LimitOverwrite                 Opt[bool]    `json:"limit_overwrite,omitzero"`
	LimitQuota                     Opt[int64]   `json:"limit_quota,omitzero"`
	LimitUp                        Opt[int64]   `json:"limit_up,omitzero"`
	Name                           Opt[string]  `json:"name,omitzero"`
	PaymentFieldsAddressEnabled    Opt[bool]    `json:"payment_fields_address_enabled,omitzero"`
	PaymentFieldsAddressRequired   Opt[bool]    `json:"payment_fields_address_required,omitzero"`
	PaymentFieldsCityEnabled       Opt[bool]    `json:"payment_fields_city_enabled,omitzero"`
	PaymentFieldsCityRequired      Opt[bool]    `json:"payment_fields_city_required,omitzero"`
	PaymentFieldsCountryEnabled    Opt[bool]    `json:"payment_fields_country_enabled,omitzero"`
	PaymentFieldsCountryRequired   Opt[bool]    `json:"payment_fields_country_required,omitzero"`
	PaymentFieldsEmailEnabled      Opt[bool]    `json:"payment_fields_email_enabled,omitzero"`
	PaymentFieldsEmailRequired     Opt[bool]    `json:"payment_fields_email_required,omitzero"`
	PaymentFieldsFirstNameEnabled  Opt[bool]    `json:"payment_fields_first_name_enabled,omitzero"`
	PaymentFieldsFirstNameRequired Opt[bool]    `json:"payment_fields_first_name_required,omitzero"`
	PaymentFieldsLastNameEnabled   Opt[bool]    `json:"payment_fields_last_name_enabled,omitzero"`
	PaymentFieldsLastNameRequired  Opt[bool]    `json:"payment_fields_last_name_required,omitzero"`
	PaymentFieldsStateEnabled      Opt[bool]    `json:"payment_fields_state_enabled,omitzero"`
	PaymentFieldsStateRequired     Opt[bool]    `json:"payment_fields_state_required,omitzero"`
	PaymentFieldsZipEnabled        Opt[bool]    `json:"payment_fields_zip_enabled,omitzero"`
	PaymentFieldsZipRequired       Opt[bool]    `json:"payment_fields_zip_required,omitzero"`
	TrialDurationMinutes           Opt[int64]   `json:"trial_duration_minutes,omitzero"`
	TrialReset                     Opt[float64] `json:"trial_reset,omitzero"`
}

// PatchHotspotPackage writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchHotspotPackage(ctx context.Context, site, id string, p *HotspotPackagePatch) (*HotspotPackage, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotpackage/%s", site, id), p, func(ctx context.Context) (*HotspotPackage, error) {
		return c.GetHotspotPackage(ctx, site, id)
	})
}
