package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// The site's global network configuration is one object at one path: the
// controller declares a GET that returns it and a PUT that replaces it, and
// nothing else. There is no list, id, create or delete.

func globalConfigNetworkPath(site string) string {
	return fmt.Sprintf("v2/api/site/%s/global/config/network", site)
}

// GetGlobalConfigNetwork reads the site's global network configuration.
func (c *ApiClient) GetGlobalConfigNetwork(ctx context.Context, site string) (*GlobalConfigNetwork, error) {
	return bareOne[GlobalConfigNetwork](ctx, c, http.MethodGet, globalConfigNetworkPath(site), nil)
}

// PatchGlobalConfigNetwork overlays p on the stored configuration and writes
// it back, keeping keys this client does not model.
func (c *ApiClient) PatchGlobalConfigNetwork(ctx context.Context, site string, p *GlobalConfigNetworkPatch) (*GlobalConfigNetwork, error) {
	path := globalConfigNetworkPath(site)
	return replaceRMW[GlobalConfigNetwork](ctx, c, document{
		fetch: func(ctx context.Context) (json.RawMessage, error) {
			var stored json.RawMessage
			err := c.do(ctx, http.MethodGet, path, nil, &stored)
			return stored, err
		},
		method: http.MethodPut,
		path:   path,
	}, p)
}
