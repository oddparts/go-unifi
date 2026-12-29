package unifi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// FirewallPolicyOrder is the order of the user-defined policies between two
// zones, listed by whether they run before or after the predefined ones.
type FirewallPolicyOrder struct {
	SourceZoneID        string   `json:"source_zone_id"`
	DestinationZoneID   string   `json:"destination_zone_id"`
	BeforePredefinedIDs []string `json:"before_predefined_ids"`
	AfterPredefinedIDs  []string `json:"after_predefined_ids"`
}

// ReorderFirewallPolicies applies order and returns the policies the
// controller answers with.
func (c *ApiClient) ReorderFirewallPolicies(ctx context.Context, site string, order *FirewallPolicyOrder) ([]FirewallPolicy, error) {
	if order.SourceZoneID == "" || order.DestinationZoneID == "" {
		return nil, errors.New("a firewall policy order needs both zone ids")
	}
	body := *order
	body.BeforePredefinedIDs = emptyIfNil(body.BeforePredefinedIDs)
	body.AfterPredefinedIDs = emptyIfNil(body.AfterPredefinedIDs)
	var out []FirewallPolicy
	err := c.do(ctx, http.MethodPut, fmt.Sprintf("v2/api/site/%s/firewall-policies/batch-reorder", site), &body, &out)
	return out, err
}
