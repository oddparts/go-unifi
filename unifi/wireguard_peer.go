package unifi

import (
	"context"
	"encoding/json"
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
		return nil, err
	}

	for i := range peers {
		if peers[i].ID == id {
			return &peers[i], nil
		}
	}

	return nil, &NotFoundError{Type: "wireguard_peer", Attr: "_id", Value: id}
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

	if len(respBody) != 1 {
		return nil, fmt.Errorf("%w: the batch answered with %d peers", ErrCreateNotStored, len(respBody))
	}

	return &respBody[0], nil
}

// PatchWireGuardPeer overlays p on the stored peer and writes the whole peer
// back through the batch endpoint, keeping keys this client does not model. The
// batch PUT does not merge: it answers 500 to a body without the other fields.
func (c *ApiClient) PatchWireGuardPeer(ctx context.Context, site, networkID, id string, p *WireGuardPeerPatch) (*WireGuardPeer, error) {
	return replaceRMW[WireGuardPeer](ctx, c, document{
		fetch: func(ctx context.Context) (json.RawMessage, error) {
			return rawFindByID(ctx, c, c.wireGuardPeersPath(site, networkID), id)
		},
		method:   http.MethodPut,
		path:     c.wireGuardPeersPath(site, networkID) + "/batch",
		body:     func(peer json.RawMessage) any { return []json.RawMessage{peer} },
		readOnly: measuredReadOnly["WireGuardPeer"],
	}, p)
}

func (c *ApiClient) DeleteWireGuardPeer(ctx context.Context, site, networkID, id string) error {
	if id == "" {
		return errEmptyID
	}
	return c.do(ctx, http.MethodPost, c.wireGuardPeersPath(site, networkID)+"/batch_delete", []string{id}, nil)
}
