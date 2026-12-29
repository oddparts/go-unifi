package unifi

import (
	"context"
	"errors"
)

func (c *ApiClient) ListSites(ctx context.Context) ([]Site, error) {
	var respBody struct {
		Meta meta   `json:"meta"`
		Data []Site `json:"data"`
	}

	err := c.do(ctx, "GET", "api/self/sites", nil, &respBody)
	if err != nil {
		return nil, err
	}

	return respBody.Data, nil
}

func (c *ApiClient) GetSite(ctx context.Context, id string) (*Site, error) {
	sites, err := c.ListSites(ctx)
	if err != nil {
		return nil, err
	}

	for _, s := range sites {
		if s.ID == id {
			return &s, nil
		}
	}

	return nil, &NotFoundError{
		Type:  "Site",
		Attr:  "ID",
		Value: id,
	}
}

func (c *ApiClient) GetSiteByName(ctx context.Context, name string) (*Site, error) {
	sites, err := c.ListSites(ctx)
	if err != nil {
		return nil, err
	}

	for _, s := range sites {
		if value(s.Name) == name {
			return &s, nil
		}
	}

	return nil, &NotFoundError{
		Type:  "Site",
		Attr:  "Name",
		Value: name,
	}
}

func (c *ApiClient) CreateSite(ctx context.Context, description string) ([]Site, error) {
	reqBody := struct {
		Cmd  string `json:"cmd"`
		Desc string `json:"desc"`
	}{
		Cmd:  "add-site",
		Desc: description,
	}

	var respBody struct {
		Meta meta   `json:"meta"`
		Data []Site `json:"data"`
	}

	err := c.siteCommand(ctx, "default", "sitemgr", reqBody, &respBody)
	if err != nil {
		return nil, err
	}

	return respBody.Data, nil
}

func (c *ApiClient) DeleteSite(ctx context.Context, id string) ([]Site, error) {
	reqBody := struct {
		Cmd  string `json:"cmd"`
		Site string `json:"site"`
	}{
		Cmd:  "delete-site",
		Site: id,
	}

	var respBody struct {
		Meta meta   `json:"meta"`
		Data []Site `json:"data"`
	}

	err := c.siteCommand(ctx, "default", "sitemgr", reqBody, &respBody)
	if err != nil {
		return nil, err
	}

	return respBody.Data, nil
}

// PatchSite writes the description set in p, all that the update-site command
// takes; site is the site's name. An empty patch only reads.
func (c *ApiClient) PatchSite(ctx context.Context, site string, p *SitePatch) (*Site, error) {
	if p.Description.IsZero() {
		return c.GetSiteByName(ctx, site)
	}
	desc, ok := p.Description.Get()
	if !ok {
		return nil, errors.New("update-site sets a description, so Null() and Delete() cannot be used here")
	}
	if site == "" {
		return nil, errors.New("a site patch needs the site name: it is the address of the update-site command")
	}
	var respBody struct {
		Meta meta   `json:"meta"`
		Data []Site `json:"data"`
	}
	if err := c.siteCommand(ctx, site, "sitemgr", struct {
		Cmd  string `json:"cmd"`
		Desc string `json:"desc"`
	}{"update-site", desc}, &respBody); err != nil {
		return nil, err
	}
	for i := range respBody.Data {
		if value(respBody.Data[i].Name) == site {
			return &respBody.Data[i], nil
		}
	}
	return nil, &NotFoundError{Type: "Site", Attr: "Name", Value: site}
}
