// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type PortForward struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	DestinationIP      *string                     `json:"destination_ip,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^any$
	DestinationIPs     []PortForwardDestinationIPs `json:"destination_ips,omitempty"`
	DstPort            *string                     `json:"dst_port,omitempty"` // (([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]))+(,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])){0,14}
	Enabled            *bool                       `json:"enabled"`
	Fwd                *string                     `json:"fwd,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	FwdPort            *string                     `json:"fwd_port,omitempty"` // (([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]))+(,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])){0,14}
	Log                *bool                       `json:"log"`
	Name               *string                     `json:"name,omitempty"`           // .{1,128}
	PfwdInterface      *string                     `json:"pfwd_interface,omitempty"` // wan[2-9]?|both|all
	Proto              *string                     `json:"proto,omitempty"`          // tcp_udp|tcp|udp
	Src                *string                     `json:"src,omitempty"`            // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])/([0-9]|[1-2][0-9]|3[0-2])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])/([0-9]|[1-2][0-9]|3[0-2])$|^any$
	SrcFirewallGroupID *string                     `json:"src_firewall_group_id,omitempty"`
	SrcLimitingEnabled *bool                       `json:"src_limiting_enabled"`
	SrcLimitingType    *string                     `json:"src_limiting_type,omitempty"` // ip|firewall_group
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src PortForward) MarshalJSON() ([]byte, error) {
	type Alias PortForward
	src.DestinationIP = nonZero(src.DestinationIP)
	src.DstPort = nonZero(src.DstPort)
	src.Enabled = orZero(src.Enabled)
	src.Fwd = nonZero(src.Fwd)
	src.FwdPort = nonZero(src.FwdPort)
	src.Log = orZero(src.Log)
	src.Name = nonZero(src.Name)
	src.PfwdInterface = nonZero(src.PfwdInterface)
	src.Proto = nonZero(src.Proto)
	src.Src = nonZero(src.Src)
	src.SrcFirewallGroupID = nonZero(src.SrcFirewallGroupID)
	src.SrcLimitingEnabled = orZero(src.SrcLimitingEnabled)
	src.SrcLimitingType = nonZero(src.SrcLimitingType)
	return json.Marshal((*Alias)(&src))
}

func (dst *PortForward) UnmarshalJSON(b []byte) error {
	type Alias PortForward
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

type PortForwardDestinationIPs struct {
	DestinationIP *string `json:"destination_ip,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^any$
	Interface     *string `json:"interface,omitempty"`      // wan[2-9]?
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src PortForwardDestinationIPs) MarshalJSON() ([]byte, error) {
	type Alias PortForwardDestinationIPs
	src.DestinationIP = nonZero(src.DestinationIP)
	src.Interface = nonZero(src.Interface)
	return json.Marshal((*Alias)(&src))
}

func (dst *PortForwardDestinationIPs) UnmarshalJSON(b []byte) error {
	type Alias PortForwardDestinationIPs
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

func (c *ApiClient) ListPortForward(ctx context.Context, site string) ([]PortForward, error) {
	return envelopeList[PortForward](ctx, c, fmt.Sprintf("api/s/%s/rest/portforward", site))
}

func (c *ApiClient) GetPortForward(ctx context.Context, site string, id string) (*PortForward, error) {
	return envelopeOne[PortForward](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/portforward/%s", site, id), nil)
}

func (c *ApiClient) DeletePortForward(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/portforward/%s", site, id))
}

func (c *ApiClient) CreatePortForward(ctx context.Context, site string, d *PortForward) (*PortForward, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/portforward", site), d, func(v *PortForward) string { return v.ID })
}

// UpdatePortForwardFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdatePortForwardFields(ctx context.Context, site string, d *PortForward, fields ...string) (*PortForward, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/portforward/%s", site, d.ID), d, fields, func() (*PortForward, error) { return c.GetPortForward(ctx, site, d.ID) })
}

func (c *ApiClient) UpdatePortForward(ctx context.Context, site string, d *PortForward) (*PortForward, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/portforward/%s", site, d.ID), d, func() (*PortForward, error) { return c.GetPortForward(ctx, site, d.ID) })
}

// PortForwardPatch is a partial write of PortForward: unset fields are not sent.
type PortForwardPatch struct {
	DestinationIP      Opt[string]                         `json:"destination_ip,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^any$
	DestinationIPs     OptSlice[PortForwardDestinationIPs] `json:"destination_ips,omitzero"`
	DstPort            Opt[string]                         `json:"dst_port,omitzero"` // (([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]))+(,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])){0,14}
	Enabled            Opt[bool]                           `json:"enabled,omitzero"`
	Fwd                Opt[string]                         `json:"fwd,omitzero"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	FwdPort            Opt[string]                         `json:"fwd_port,omitzero"` // (([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]))+(,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])|,([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])-([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])){0,14}
	Log                Opt[bool]                           `json:"log,omitzero"`
	Name               Opt[string]                         `json:"name,omitzero"`           // .{1,128}
	PfwdInterface      Opt[string]                         `json:"pfwd_interface,omitzero"` // wan[2-9]?|both|all
	Proto              Opt[string]                         `json:"proto,omitzero"`          // tcp_udp|tcp|udp
	Src                Opt[string]                         `json:"src,omitzero"`            // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])/([0-9]|[1-2][0-9]|3[0-2])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^!(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])/([0-9]|[1-2][0-9]|3[0-2])$|^any$
	SrcFirewallGroupID Opt[string]                         `json:"src_firewall_group_id,omitzero"`
	SrcLimitingEnabled Opt[bool]                           `json:"src_limiting_enabled,omitzero"`
	SrcLimitingType    Opt[string]                         `json:"src_limiting_type,omitzero"` // ip|firewall_group
}

// PatchPortForward writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchPortForward(ctx context.Context, site, id string, p *PortForwardPatch) (*PortForward, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/portforward/%s", site, id), p, func(ctx context.Context) (*PortForward, error) {
		return c.GetPortForward(ctx, site, id)
	})
}
