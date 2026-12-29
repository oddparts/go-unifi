package unifi

import (
	"context"
	"fmt"
	"net/http"
)

// ReorderQOSRules puts the site's QoS rules in the order of ids and returns
// the rules the controller answers with.
func (c *ApiClient) ReorderQOSRules(ctx context.Context, site string, ids []string) ([]QOSRule, error) {
	var out []QOSRule
	err := c.do(ctx, http.MethodPut, fmt.Sprintf("v2/api/site/%s/qos-rules/batch-reorder", site), emptyIfNil(ids), &out)
	return out, err
}
