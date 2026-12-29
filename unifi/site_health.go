package unifi

import (
	"context"
	"fmt"
	"net/http"
)

// GetHealth returns the per-subsystem health metrics for a site.
//
// SiteHealth is a v1 object (see overrides/resources/SiteHealth.json), read
// via api/s/%s/stat/health. That path is neither rest/<collection> nor
// Device's stat/device special case, and the object has no create, update
// or delete at all, so GetHealth stays entirely hand-written.
func (c *ApiClient) GetHealth(ctx context.Context, site string) ([]SiteHealth, error) {
	var respBody struct {
		Meta meta         `json:"meta"`
		Data []SiteHealth `json:"data"`
	}

	err := c.do(ctx, http.MethodGet, fmt.Sprintf("api/s/%s/stat/health", site), nil, &respBody)
	if err != nil {
		return nil, err
	}

	if err := respBody.Meta.error(); err != nil {
		return nil, err
	}

	return respBody.Data, nil
}
