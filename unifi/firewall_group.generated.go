// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type FirewallGroup struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Description           *string  `json:"description,omitempty"`
	GroupMembers          []string `json:"group_members,omitempty"`
	GroupType             *string  `json:"group_type"`       // address-group|port-group|ipv6-address-group|domain-group
	Name                  *string  `json:"name"`             // .{1,64}
	Source                *string  `json:"source,omitempty"` // static|dynamic
	UpdateIntervalSeconds *string  `json:"update_interval_seconds,omitempty"`
	Url                   *string  `json:"url,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallGroup) MarshalJSON() ([]byte, error) {
	type Alias FirewallGroup
	src.Description = nonZero(src.Description)
	src.GroupType = orZero(src.GroupType)
	src.Name = orZero(src.Name)
	src.Source = nonZero(src.Source)
	src.UpdateIntervalSeconds = nonZero(src.UpdateIntervalSeconds)
	src.Url = nonZero(src.Url)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallGroup) UnmarshalJSON(b []byte) error {
	type Alias FirewallGroup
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

func (c *ApiClient) ListFirewallGroup(ctx context.Context, site string) ([]FirewallGroup, error) {
	return envelopeList[FirewallGroup](ctx, c, fmt.Sprintf("api/s/%s/rest/firewallgroup", site))
}

func (c *ApiClient) GetFirewallGroup(ctx context.Context, site string, id string) (*FirewallGroup, error) {
	return envelopeOne[FirewallGroup](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/firewallgroup/%s", site, id), nil)
}

func (c *ApiClient) DeleteFirewallGroup(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallgroup/%s", site, id))
}

func (c *ApiClient) CreateFirewallGroup(ctx context.Context, site string, d *FirewallGroup) (*FirewallGroup, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/firewallgroup", site), d, func(v *FirewallGroup) string { return v.ID })
}

// UpdateFirewallGroupFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateFirewallGroupFields(ctx context.Context, site string, d *FirewallGroup, fields ...string) (*FirewallGroup, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallgroup/%s", site, d.ID), d, fields, func() (*FirewallGroup, error) { return c.GetFirewallGroup(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateFirewallGroup(ctx context.Context, site string, d *FirewallGroup) (*FirewallGroup, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallgroup/%s", site, d.ID), d, func() (*FirewallGroup, error) { return c.GetFirewallGroup(ctx, site, d.ID) })
}

// FirewallGroupPatch is a partial write of FirewallGroup: unset fields are not sent.
type FirewallGroupPatch struct {
	Description           Opt[string]      `json:"description,omitzero"`
	GroupMembers          OptSlice[string] `json:"group_members,omitzero"`
	GroupType             Opt[string]      `json:"group_type,omitzero"` // address-group|port-group|ipv6-address-group|domain-group
	Name                  Opt[string]      `json:"name,omitzero"`       // .{1,64}
	Source                Opt[string]      `json:"source,omitzero"`     // static|dynamic
	UpdateIntervalSeconds Opt[string]      `json:"update_interval_seconds,omitzero"`
	Url                   Opt[string]      `json:"url,omitzero"`
}

// PatchFirewallGroup writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchFirewallGroup(ctx context.Context, site, id string, p *FirewallGroupPatch) (*FirewallGroup, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallgroup/%s", site, id), p, func(ctx context.Context) (*FirewallGroup, error) {
		return c.GetFirewallGroup(ctx, site, id)
	})
}
