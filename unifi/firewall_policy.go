package unifi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// CreateFirewallPolicy creates a policy. It refuses a source matching target of
// EXTERNAL_SOURCE, which breaks the site's policy list.
func (c *ApiClient) CreateFirewallPolicy(ctx context.Context, site string, d *FirewallPolicy) (*FirewallPolicy, error) {
	if d.Source != nil {
		if err := refuseExternalSource(value(d.Source.MatchingTarget)); err != nil {
			return nil, err
		}
	}
	return c.createFirewallPolicy(ctx, site, d)
}

// PatchFirewallPolicy overlays p on the stored object and writes it back, keeping
// keys this client does not model. A set array is replaced whole. It refuses what
// CreateFirewallPolicy does.
func (c *ApiClient) PatchFirewallPolicy(ctx context.Context, site, id string, p *FirewallPolicyPatch) (*FirewallPolicy, error) {
	if p != nil {
		source, _ := p.Source.Get()
		target, _ := source.MatchingTarget.Get()
		if err := refuseExternalSource(target); err != nil {
			return nil, err
		}
	}
	return replaceRMW[FirewallPolicy](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/firewall-policies", site), id), p)
}

// refuseExternalSource refuses a policy that Network 10 and 11 answer, as they do
// every policy list after it, with HTTP 500. No release was measured to take it;
// meta.Quirks has the same fact.
func refuseExternalSource(target string) error {
	if target == "EXTERNAL_SOURCE" {
		return errors.New("no UniFi Network release is known to accept source.matching_target EXTERNAL_SOURCE, and 10 and 11 stop listing the site's firewall policies once one has it")
	}
	return nil
}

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
