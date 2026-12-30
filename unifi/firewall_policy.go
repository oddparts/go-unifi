package unifi

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// CreateFirewallPolicy creates a policy. It refuses a source matching target of
// EXTERNAL_SOURCE where that breaks the site's policy list.
func (c *ApiClient) CreateFirewallPolicy(ctx context.Context, site string, d *FirewallPolicy) (*FirewallPolicy, error) {
	if d.Source != nil {
		if err := c.refuseExternalSource(value(d.Source.MatchingTarget)); err != nil {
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
		if err := c.refuseExternalSource(target); err != nil {
			return nil, err
		}
	}
	return replaceRMW[FirewallPolicy](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/firewall-policies", site), id), p)
}

// refuseExternalSource guards the majors measured to answer such a policy, and
// every policy list after it, with HTTP 500, and a controller whose version is
// not known. meta.Quirks has the same fact.
func (c *ApiClient) refuseExternalSource(target string) error {
	if target != "EXTERNAL_SOURCE" {
		return nil
	}
	major, _, _ := strings.Cut(c.version, ".")
	if _, err := strconv.Atoi(major); err != nil {
		return fmt.Errorf("source.matching_target EXTERNAL_SOURCE can break the site's policy list, and the controller's version %q does not tell whether it does here: %w",
			c.version, cmp.Or(c.versionErr, errors.New("not a version")))
	}
	if major != "10" && major != "11" {
		return nil
	}
	return fmt.Errorf("UniFi Network %s stops listing the site's firewall policies once one has source.matching_target EXTERNAL_SOURCE", c.version)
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
