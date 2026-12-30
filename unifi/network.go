package unifi

import (
	"context"
	"fmt"
	"slices"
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
	i := slices.IndexFunc(networks, func(n Network) bool {
		if n.Name == nil {
			return false
		}
		return *n.Name == name
	})
	if i < 0 {
		return nil, fmt.Errorf("network with name %s not found", name)
	}
	network := networks[i]
	return &network, nil
}
