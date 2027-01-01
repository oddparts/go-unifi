package unifi

import (
	"context"
	"fmt"
)

func (c *ApiClient) DeleteNetwork(ctx context.Context, site, id, name string) error {
	path := fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id)
	err := c.do(ctx, "DELETE", path, struct {
		Name string `json:"name"`
	}{
		Name: name,
	}, nil)
	return confirmGone(ctx, c, err, path)
}

func (c *ApiClient) ListNetwork(ctx context.Context, site string) ([]Network, error) {
	return c.listNetwork(ctx, site)
}

func (c *ApiClient) GetNetworkByName(ctx context.Context, site, name string) (*Network, error) {
	networks, err := notNull(c.listNetwork(ctx, site))
	if err != nil {
		return nil, err
	}

	return findBy(networks, &NotFoundError{Type: "Network", Attr: "Name", Value: name},
		func(n *Network) string { return value(n.Name) })
}
