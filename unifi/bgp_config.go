package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// PatchBGPConfig overlays p on the stored configuration and posts it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchBGPConfig(ctx context.Context, site string, p *BGPConfigPatch) (*BGPConfig, error) {
	path := fmt.Sprintf("v2/api/site/%s/bgp/config", site)
	return replaceRMW[BGPConfig](ctx, c, document{
		fetch: func(ctx context.Context) (json.RawMessage, error) {
			var stored []json.RawMessage
			if err := c.do(ctx, http.MethodGet, path, nil, &stored); err != nil {
				return nil, err
			}
			if len(stored) != 1 {
				return nil, &NotFoundError{}
			}
			return stored[0], nil
		},
		method:   http.MethodPost,
		path:     path,
		readOnly: measuredReadOnly["BGPConfig"],
	}, p)
}
