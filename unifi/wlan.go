package unifi

import (
	"context"
)

func (c *ApiClient) GetWLANByName(ctx context.Context, site, name string) (*WLAN, error) {
	wlans, err := notNull(c.ListWLAN(ctx, site))
	if err != nil {
		return nil, err
	}

	return findBy(wlans, &NotFoundError{Type: "WLAN", Attr: "Name", Value: name},
		func(w *WLAN) string { return value(w.Name) })
}
