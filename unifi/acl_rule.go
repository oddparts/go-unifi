package unifi

import (
	"context"
	"fmt"
	"net/http"
)

// ACLRuleIndex places one ACL rule.
type ACLRuleIndex struct {
	ID       string `json:"_id"`
	ACLIndex int64  `json:"acl_index"`
}

// ReorderACLRules sets the index of each listed rule and returns the rules
// the controller answers with.
func (c *ApiClient) ReorderACLRules(ctx context.Context, site string, order []ACLRuleIndex) ([]ACLRule, error) {
	var out []ACLRule
	err := c.do(ctx, http.MethodPut, fmt.Sprintf("v2/api/site/%s/acl-rules", site), emptyIfNil(order), &out)
	return out, err
}
