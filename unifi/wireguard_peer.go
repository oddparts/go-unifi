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
	var respBody []WireGuardPeer

	err := c.do(ctx, http.MethodGet, c.wireGuardPeersPath(site, networkID), nil, &respBody,
		map[string]string{"networkId": networkID})
	if err != nil {
		return nil, err
	}

	return respBody, nil
}

// GetWireGuardPeer fetches a single peer by ID. The controller has no
// single-peer endpoint, so this lists and filters.
func (c *ApiClient) GetWireGuardPeer(ctx context.Context, site, networkID, id string) (*WireGuardPeer, error) {
	peers, err := c.ListWireGuardPeers(ctx, site, networkID)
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
		return nil, &NotFoundError{Type: "wireguard_peer"}
	}

	return &respBody[0], nil
}

// PatchWireGuardPeer overlays p on the stored peer and writes the whole peer
// back through the batch endpoint, keeping keys this client does not model. The
// batch PUT does not merge: it answers 500 to a body without the other fields.
func (c *ApiClient) PatchWireGuardPeer(ctx context.Context, site, networkID, id string, p *WireGuardPeerPatch) (*WireGuardPeer, error) {
	return replaceRMW[WireGuardPeer](ctx, c, document{
		fetch: func(ctx context.Context) (json.RawMessage, error) {
			return c.rawWireGuardPeer(ctx, site, networkID, id)
		},
		method:   http.MethodPut,
		path:     c.wireGuardPeersPath(site, networkID) + "/batch",
		body:     func(peer json.RawMessage) any { return []json.RawMessage{peer} },
		readOnly: measuredReadOnly["WireGuardPeer"],
	}, p)
}

// rawWireGuardPeer reads one peer exactly as the controller stores it. The
// collection has no per-peer GET, so this lists and picks, as
// GetWireGuardPeer does through the typed struct.
func (c *ApiClient) rawWireGuardPeer(ctx context.Context, site, networkID, id string) (json.RawMessage, error) {
	if id == "" {
		return nil, errEmptyID
	}
	var respBody []json.RawMessage
	err := c.do(ctx, http.MethodGet, c.wireGuardPeersPath(site, networkID), nil, &respBody)
	if err != nil {
		return nil, err
	}

	for _, raw := range respBody {
		var peer struct {
			ID string `json:"_id"`
		}
		if json.Unmarshal(raw, &peer) == nil && peer.ID == id {
			return raw, nil
		}
	}

	return nil, &NotFoundError{Type: "wireguard_peer", Attr: "_id", Value: id}
}

func (c *ApiClient) DeleteWireGuardPeer(ctx context.Context, site, networkID, id string) error {
	if id == "" {
		return errEmptyID
	}
	return c.do(ctx, http.MethodPost, c.wireGuardPeersPath(site, networkID)+"/batch_delete", []string{id}, nil)
}
