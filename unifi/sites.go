package unifi

import (
	"context"
	"errors"
)

func (c *ApiClient) ListSites(ctx context.Context) ([]Site, error) {
	return envelopeList[Site](ctx, c, "api/self/sites")
}

func (c *ApiClient) GetSite(ctx context.Context, id string) (*Site, error) {
	sites, err := notNull(c.ListSites(ctx))
	if err != nil {
		return nil, err
	}

	return findByID(sites, id, func(s *Site) string { return s.ID })
}

func (c *ApiClient) GetSiteByName(ctx context.Context, name string) (*Site, error) {
	sites, err := notNull(c.ListSites(ctx))
	if err != nil {
		return nil, err
	}

	return findBy(sites, &NotFoundError{Type: "Site", Attr: "Name", Value: name},
		func(s *Site) string { return value(s.Name) })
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
	if len(respBody.Data) == 0 || respBody.Data[0].ID == "" {
		return nil, afterWrite(errors.New("the answer to add-site names no site"))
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
	stored, err := c.GetSiteByName(ctx, site)
	if err == nil && value(stored.Description) != desc {
		stored, err = nil, errors.New("the site has another description")
	}
	return stored, afterWrite(err)
}
