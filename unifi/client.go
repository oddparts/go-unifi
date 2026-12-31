package unifi

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

// GetClientByMAC returns slightly different information than GetClient, as they
// use separate endpoints for their lookups. Specifically IP is only returned
// by this method.
//
// The lookup compares MAC addresses by value, not by formatting: the
// caller's argument and the controller's are both normalised first, so
// passing AA:BB:CC:DD:EE:FF or aa-bb-cc-dd-ee-ff finds the same client
// instead of silently missing.
func (c *ApiClient) GetClientByMAC(ctx context.Context, site, mac string) (*Client, error) {
	resp, err := notNull(c.ListClient(ctx, site))
	if err != nil {
		return nil, err
	}
	return findBy(resp, &NotFoundError{Type: "Client", Attr: "mac", Value: types.NormalizeMAC(mac)},
		func(d *Client) string { return types.NormalizeMAC(value(d.MAC)) })
}

// stamgr sends a command about the client with mac.
func (c *ApiClient) stamgr(
	ctx context.Context,
	site, cmd, mac string,
	data map[string]any,
) error {
	reqBody := map[string]any{}

	maps.Copy(reqBody, data)

	reqBody["cmd"] = cmd

	var respBody struct {
		Meta meta     `json:"meta"`
		Data []Client `json:"data"`
	}

	err := c.siteCommand(ctx, site, "stamgr", reqBody, &respBody)
	if err != nil {
		return err
	}

	if respBody.Data == nil {
		return afterWrite(fmt.Errorf("%w: %s", errNoList, cmd))
	}
	mac = types.NormalizeMAC(mac)
	if len(respBody.Data) == 1 && types.NormalizeMAC(value(respBody.Data[0].MAC)) == mac {
		return nil
	}
	// The answer does not say why it does not name the client.
	_, err = c.GetClientByMAC(ctx, site, mac)
	switch {
	case errors.Is(err, ErrNotFound):
		return err
	case err == nil:
		err = fmt.Errorf("the answer to %s does not name the client", cmd)
	}
	return afterWrite(err)
}

func (c *ApiClient) BlockClientByMAC(ctx context.Context, site, mac string) error {
	return c.stamgr(ctx, site, "block-sta", mac, map[string]any{
		"mac": types.NormalizeMAC(mac),
	})
}

func (c *ApiClient) UnblockClientByMAC(ctx context.Context, site, mac string) error {
	return c.stamgr(ctx, site, "unblock-sta", mac, map[string]any{
		"mac": types.NormalizeMAC(mac),
	})
}

func (c *ApiClient) DeleteClientByMAC(ctx context.Context, site, mac string) error {
	return c.stamgr(ctx, site, "forget-sta", mac, map[string]any{
		"macs": []string{types.NormalizeMAC(mac)},
	})
}

func (c *ApiClient) KickClientByMAC(ctx context.Context, site, mac string) error {
	return c.stamgr(ctx, site, "kick-sta", mac, map[string]any{
		"mac": types.NormalizeMAC(mac),
	})
}

func (c *ApiClient) OverrideClientFingerprint(
	ctx context.Context,
	site, mac string,
	devIdOveride int64,
) error {
	mac = types.NormalizeMAC(mac)
	reqBody := map[string]any{
		"mac":             mac,
		"dev_id_override": devIdOveride,
		"search_query":    "",
	}

	var respBody struct {
		Mac           string `json:"mac"`
		DevIdOverride int64  `json:"dev_id_override"`
		SearchQuery   string `json:"search_query"`
	}

	path := fmt.Sprintf("v2/api/site/%s/station/%s/fingerprint_override", site, mac)
	if devIdOveride == 0 {
		// Repeated after an unknown outcome it could delete a newer override.
		return c.writeFresh(ctx, http.MethodDelete, path, func() (any, error) { return reqBody, nil }, &respBody)
	}
	return c.do(ctx, http.MethodPut, path, reqBody, &respBody)
}

// ListClient returns all clients, optionally filtered by query parameters.
// The query parameter can contain any field from the Client struct to filter results.
// For example: map[string]string{"network_id": "abc123", "blocked": "true"}.
func (c *ApiClient) ListClient(
	ctx context.Context,
	site string,
	params ...map[string]string,
) ([]Client, error) {
	return c.listClient(ctx, site, params...)
}

// ListClientFiltered returns clients filtered by the provided key-value parameters.
// This is the map-based variant of ListClient for use outside the unifi package,
// where the anonymous struct parameter type cannot be spread as variadic args.
func (c *ApiClient) ListClientFiltered(ctx context.Context, site string, filters map[string]string) ([]Client, error) {
	return c.listClient(ctx, site, filters)
}
