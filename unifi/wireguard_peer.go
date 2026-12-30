package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// WireGuardPeer is a v2 API object, its definition read from the controller's
// classes (see the [WireGuardPeer] table in overrides/fields.toml).
//
// WireGuard peers ("clients" in the UI) of a WireGuard server network
// (vpn_type=wireguard-server). The controller only exposes batch
// create/update/delete endpoints, so single-peer CRUD wraps those.

func (c *ApiClient) wireGuardPeersPath(site, networkID string) string {
	return fmt.Sprintf("v2/api/site/%s/wireguard/%s/users", site, networkID)
}

func (c *ApiClient) ListWireGuardPeers(ctx context.Context, site, networkID string) ([]WireGuardPeer, error) {
	return bareList[WireGuardPeer](ctx, c, c.wireGuardPeersPath(site, networkID), map[string]string{"networkId": networkID})
}

// GetWireGuardPeer fetches a single peer by ID. The controller has no
// single-peer endpoint, so this lists and filters.
func (c *ApiClient) GetWireGuardPeer(ctx context.Context, site, networkID, id string) (*WireGuardPeer, error) {
	peers, err := notNull(c.ListWireGuardPeers(ctx, site, networkID))
	if err != nil {
		return nil, peerError(err, id)
	}

	return findByID(peers, id, func(v *WireGuardPeer) string { return v.ID })
}

// peerError makes of err, from a request to the server's path, one about peer id.
// The code says that the server is gone, and its peers with it: measured on
// 11.1.61, and 10.6.109 has it too. Another 404 says nothing about the peer.
func peerError(err error, id string) error {
	var api *APIError
	if errors.As(err, &api) && api.Status == http.StatusNotFound && api.Code == "api.err.CannotFindNetworkBySiteAndId" {
		missing := &NotFoundError{Type: "wireguard_peer", Attr: "_id", Value: id, api: api}
		if errors.Is(err, ErrOutcomeUnknown) {
			return afterWrite(missing)
		}
		return missing
	}
	return err
}

func (c *ApiClient) CreateWireGuardPeer(ctx context.Context, site, networkID string, d *WireGuardPeer) (*WireGuardPeer, error) {
	var respBody []WireGuardPeer
	d.ID = ""
	if d.AllowedIPs == nil {
		d.AllowedIPs = []string{}
	}

	err := c.do(ctx, http.MethodPost, c.wireGuardPeersPath(site, networkID)+"/batch", []*WireGuardPeer{d}, &respBody)
	if err != nil {
		return nil, err
	}

	if len(respBody) != 1 || respBody[0].ID == "" {
		return nil, afterWrite(fmt.Errorf("the batch answered with %d peers, or with one that has no id", len(respBody)))
	}

	return &respBody[0], nil
}

// PatchWireGuardPeer overlays p on the stored peer and writes the whole peer
// back through the batch endpoint, keeping keys this client does not model. The
// batch PUT does not merge: it answers 500 to a body without the other fields.
func (c *ApiClient) PatchWireGuardPeer(ctx context.Context, site, networkID, id string, p *WireGuardPeerPatch) (*WireGuardPeer, error) {
	peer, err := replaceRMW[WireGuardPeer](ctx, c, document{
		fetch: func(ctx context.Context) (json.RawMessage, error) {
			return rawFindByID(ctx, c, c.wireGuardPeersPath(site, networkID), id)
		},
		method:   http.MethodPut,
		path:     c.wireGuardPeersPath(site, networkID) + "/batch",
		body:     func(peer json.RawMessage) any { return []json.RawMessage{peer} },
		readOnly: measuredReadOnly["WireGuardPeer"],
	}, p)
	return peer, peerError(err, id)
}

func (c *ApiClient) DeleteWireGuardPeer(ctx context.Context, site, networkID, id string) error {
	if id == "" {
		return errEmptyID
	}
	err := c.do(ctx, http.MethodPost, c.wireGuardPeersPath(site, networkID)+"/batch_delete", []string{id}, nil)
	return peerError(err, id)
}
