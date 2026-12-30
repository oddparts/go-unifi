// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type DynamicDNS struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	CustomService *string  `json:"custom_service,omitempty"` // ^[^"' ]+$
	HostName      *string  `json:"host_name,omitempty"`      // ^[^"' ]+$
	Interface     *string  `json:"interface,omitempty"`      // wan[2-9]?
	Login         *string  `json:"login,omitempty"`          // ^[^"' ]+$
	Options       []string `json:"options,omitempty"`        // ^[^"' ]+$
	Password      *string  `json:"x_password,omitempty"`     // ^[^"' ]+$
	Server        *string  `json:"server"`                   // ^[^"' ]+$|^$
	Service       *string  `json:"service,omitempty"`        // afraid|changeip|cloudflare|cloudxns|ddnss|dhis|dnsexit|dnsomatic|dnspark|dnspod|dslreports|dtdns|duckdns|duiadns|dyn|dyndns|dynv6|easydns|freemyip|googledomains|loopia|namecheap|noip|nsupdate|ovh|sitelutions|spdyn|strato|tunnelbroker|zoneedit|cloudflare|custom
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DynamicDNS) MarshalJSON() ([]byte, error) {
	type Alias DynamicDNS
	src.CustomService = nonZero(src.CustomService)
	src.HostName = nonZero(src.HostName)
	src.Interface = nonZero(src.Interface)
	src.Login = nonZero(src.Login)
	src.Password = nonZero(src.Password)
	src.Server = orZero(src.Server)
	src.Service = nonZero(src.Service)
	return json.Marshal((*Alias)(&src))
}

func (dst *DynamicDNS) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DynamicDNS")
	}
	type Alias DynamicDNS
	aux := &struct {
		Options json.RawMessage `json:"options"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	dst.Options = dynamicDNSOptionsFromRaw(aux.Options)

	return nil
}

func (c *ApiClient) ListDynamicDNS(ctx context.Context, site string) ([]DynamicDNS, error) {
	return envelopeList[DynamicDNS](ctx, c, fmt.Sprintf("api/s/%s/rest/dynamicdns", site))
}

func (c *ApiClient) GetDynamicDNS(ctx context.Context, site string, id string) (*DynamicDNS, error) {
	return envelopeOne[DynamicDNS](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/dynamicdns/%s", site, id), nil)
}

func (c *ApiClient) DeleteDynamicDNS(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/dynamicdns/%s", site, id))
}

func (c *ApiClient) CreateDynamicDNS(ctx context.Context, site string, d *DynamicDNS) (*DynamicDNS, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/dynamicdns", site), d, func(v *DynamicDNS) string { return v.ID })
}

// DynamicDNSPatch is a partial write of DynamicDNS: unset fields are not sent.
type DynamicDNSPatch struct {
	CustomService Opt[string]      `json:"custom_service,omitzero"` // ^[^"' ]+$
	HostName      Opt[string]      `json:"host_name,omitzero"`      // ^[^"' ]+$
	Interface     Opt[string]      `json:"interface,omitzero"`      // wan[2-9]?
	Login         Opt[string]      `json:"login,omitzero"`          // ^[^"' ]+$
	Options       OptSlice[string] `json:"options,omitzero"`        // ^[^"' ]+$
	Password      Opt[string]      `json:"x_password,omitzero"`     // ^[^"' ]+$
	Server        Opt[string]      `json:"server,omitzero"`         // ^[^"' ]+$|^$
	Service       Opt[string]      `json:"service,omitzero"`        // afraid|changeip|cloudflare|cloudxns|ddnss|dhis|dnsexit|dnsomatic|dnspark|dnspod|dslreports|dtdns|duckdns|duiadns|dyn|dyndns|dynv6|easydns|freemyip|googledomains|loopia|namecheap|noip|nsupdate|ovh|sitelutions|spdyn|strato|tunnelbroker|zoneedit|cloudflare|custom
}

// PatchDynamicDNS writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchDynamicDNS(ctx context.Context, site, id string, p *DynamicDNSPatch) (*DynamicDNS, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/dynamicdns/%s", site, id), p, func(ctx context.Context) (*DynamicDNS, error) {
		return c.GetDynamicDNS(ctx, site, id)
	})
}
