package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *ApiClient) UpdateBGPConfig(
	ctx context.Context,
	site string,
	d *BGPConfig,
) (*BGPConfig, error) {
	return c.CreateBGPConfig(ctx, site, d)
}

// UpdateBGPConfigFields writes only the named wire fields of the site's BGP
// configuration and leaves the rest of the stored object untouched.
//
// The endpoint's only write is a POST of the whole object, which is why the
// generator emits no masked update for this type. So the mask is applied to
// the configuration as stored and the result posted back; see overlayMasked.
func (c *ApiClient) UpdateBGPConfigFields(
	ctx context.Context,
	site string,
	d *BGPConfig,
	fields ...string,
) (*BGPConfig, error) {
	masked, err := maskedBody(d, fields)
	if err != nil {
		return nil, err
	}

	var stored []json.RawMessage
	err = c.do(
		ctx,
		http.MethodGet,
		fmt.Sprintf("v2/api/site/%s/bgp/config", site),
		nil,
		&stored,
	)
	if err != nil {
		return nil, err
	}
	if len(stored) != 1 {
		return nil, &NotFoundError{}
	}

	merged, err := overlayMasked(stored[0], masked)
	if err != nil {
		return nil, err
	}

	var respBody BGPConfig
	err = c.do(
		ctx,
		http.MethodPost,
		fmt.Sprintf("v2/api/site/%s/bgp/config", site),
		merged,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return &respBody, nil
}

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
