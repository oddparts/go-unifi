package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// This is a v2 API object, manually coded.
//
// Power supervisors back the "Device Supervisor" feature (UniFi Network 10.2+):
// heartbeat monitoring of a device (keyed by client_mac) plus automatic
// power-cycling of its upstream PoE source after a silence threshold. The
// controller exposes them as a dedicated per-device collection on the v2 API
// (one entry per supervised device), not as a field on the device object.

type PowerSupervisor struct {
	ID     string `json:"id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	ClientMAC *string                 `json:"client_mac"`
	Enabled   *bool                   `json:"enabled"`
	Settings  PowerSupervisorSettings `json:"settings"`
	// PowerSources may be sent empty on create — the controller resolves the
	// upstream PoE port automatically and populates them on read.
	PowerSources []PowerSupervisorSource `json:"power_sources"`

	// Computed/read-only.
	ConsecutiveFailures *int `json:"consecutive_failures,omitempty"`
}

// PowerSupervisorSettings are the heartbeat/power-cycle timings, all in seconds.
type PowerSupervisorSettings struct {
	HeartbeatInterval *int `json:"heartbeat_interval"`
	SilenceThreshold  *int `json:"silence_threshold"`
	PowerOffDuration  *int `json:"power_off_duration"`
}

// PowerSupervisorSource references the upstream power source used to recover the
// supervised device. The controller resolves and fills these on read.
type PowerSupervisorSource struct {
	ClientPsuIndex   *int    `json:"client_psu_index,omitempty"`
	PowerSourceIndex *int    `json:"power_source_index,omitempty"`
	PowerSourceMAC   *string `json:"power_source_mac,omitempty"`
	PowerSourceType  *string `json:"power_source_type,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as the generated types
// do.
func (src PowerSupervisor) MarshalJSON() ([]byte, error) {
	type Alias PowerSupervisor
	src.ClientMAC = orZero(src.ClientMAC)
	src.Enabled = orZero(src.Enabled)
	src.ConsecutiveFailures = nonZero(src.ConsecutiveFailures)
	return json.Marshal((*Alias)(&src))
}

// MarshalJSON follows PowerSupervisor.
func (src PowerSupervisorSettings) MarshalJSON() ([]byte, error) {
	type Alias PowerSupervisorSettings
	src.HeartbeatInterval = orZero(src.HeartbeatInterval)
	src.SilenceThreshold = orZero(src.SilenceThreshold)
	src.PowerOffDuration = orZero(src.PowerOffDuration)
	return json.Marshal((*Alias)(&src))
}

// MarshalJSON follows PowerSupervisor.
func (src PowerSupervisorSource) MarshalJSON() ([]byte, error) {
	type Alias PowerSupervisorSource
	src.ClientPsuIndex = nonZero(src.ClientPsuIndex)
	src.PowerSourceIndex = nonZero(src.PowerSourceIndex)
	src.PowerSourceMAC = nonZero(src.PowerSourceMAC)
	src.PowerSourceType = nonZero(src.PowerSourceType)
	return json.Marshal((*Alias)(&src))
}

// PowerSupervisorPatch is a partial write of PowerSupervisor: unset fields are
// not sent.
type PowerSupervisorPatch struct {
	ClientMAC    Opt[string]                       `json:"client_mac,omitzero"`
	Enabled      Opt[bool]                         `json:"enabled,omitzero"`
	Settings     Opt[PowerSupervisorSettingsPatch] `json:"settings,omitzero"`
	PowerSources OptSlice[PowerSupervisorSource]   `json:"power_sources,omitzero"`
}

// PowerSupervisorSettingsPatch is a partial write of PowerSupervisorSettings.
type PowerSupervisorSettingsPatch struct {
	HeartbeatInterval Opt[int] `json:"heartbeat_interval,omitzero"`
	SilenceThreshold  Opt[int] `json:"silence_threshold,omitzero"`
	PowerOffDuration  Opt[int] `json:"power_off_duration,omitzero"`
}

func (c *ApiClient) powerSupervisorsPath(site string) string {
	return fmt.Sprintf("v2/api/site/%s/power-supervisors", site)
}

func (c *ApiClient) ListPowerSupervisors(
	ctx context.Context,
	site string,
) ([]PowerSupervisor, error) {
	var respBody []PowerSupervisor

	err := c.do(ctx, http.MethodGet, c.powerSupervisorsPath(site), nil, &respBody)
	if err != nil {
		return nil, err
	}

	return respBody, nil
}

// GetPowerSupervisor fetches a single supervisor by ID by listing and filtering.
func (c *ApiClient) GetPowerSupervisor(
	ctx context.Context,
	site, id string,
) (*PowerSupervisor, error) {
	supervisors, err := c.ListPowerSupervisors(ctx, site)
	if err != nil {
		return nil, err
	}

	for i := range supervisors {
		if supervisors[i].ID == id {
			return &supervisors[i], nil
		}
	}

	return nil, &NotFoundError{Type: "power_supervisor", Attr: "id", Value: id}
}

// GetPowerSupervisorByMAC fetches the supervisor for a supervised device by its
// client MAC (the collection is keyed per device), useful for import.
func (c *ApiClient) GetPowerSupervisorByMAC(
	ctx context.Context,
	site, mac string,
) (*PowerSupervisor, error) {
	supervisors, err := c.ListPowerSupervisors(ctx, site)
	if err != nil {
		return nil, err
	}

	for i := range supervisors {
		if value(supervisors[i].ClientMAC) == mac {
			return &supervisors[i], nil
		}
	}

	return nil, &NotFoundError{Type: "power_supervisor", Attr: "client_mac", Value: mac}
}

func (c *ApiClient) CreatePowerSupervisor(
	ctx context.Context,
	site string,
	d *PowerSupervisor,
) (*PowerSupervisor, error) {
	var respBody PowerSupervisor
	d.ID = ""
	if d.PowerSources == nil {
		d.PowerSources = []PowerSupervisorSource{}
	}

	err := c.do(ctx, http.MethodPost, c.powerSupervisorsPath(site), d, &respBody)
	if err != nil {
		return nil, err
	}

	// The create response may not echo the persisted object (and thus its id).
	// Fall back to listing and matching on the device MAC so callers always get
	// the server-assigned id back.
	if respBody.ID == "" {
		return c.GetPowerSupervisorByMAC(ctx, site, value(d.ClientMAC))
	}

	return &respBody, nil
}

func (c *ApiClient) UpdatePowerSupervisor(
	ctx context.Context,
	site string,
	d *PowerSupervisor,
) (*PowerSupervisor, error) {
	var respBody PowerSupervisor
	if d.PowerSources == nil {
		d.PowerSources = []PowerSupervisorSource{}
	}

	err := c.do(
		ctx,
		http.MethodPut,
		fmt.Sprintf("%s/%s", c.powerSupervisorsPath(site), d.ID),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	if respBody.ID == "" {
		return c.GetPowerSupervisor(ctx, site, d.ID)
	}

	return &respBody, nil
}

// UpdatePowerSupervisorFields writes only the named wire fields of a
// supervisor and leaves the rest of the stored object untouched.
//
// Whether this endpoint merges a partial PUT is unmeasured: the disposable
// controller has no PoE source to supervise, so its POST refuses every
// probe. The mask is therefore applied to the object as stored and the
// whole object written back, which is right either way; see overlayMasked.
func (c *ApiClient) UpdatePowerSupervisorFields(
	ctx context.Context,
	site string,
	d *PowerSupervisor,
	fields ...string,
) (*PowerSupervisor, error) {
	masked, err := maskedBody(d, fields)
	if err != nil {
		return nil, err
	}

	stored, err := c.rawPowerSupervisor(ctx, site, d.ID)
	if err != nil {
		return nil, err
	}

	merged, err := overlayMasked(stored, masked)
	if err != nil {
		return nil, err
	}

	var respBody PowerSupervisor
	err = c.do(
		ctx,
		http.MethodPut,
		fmt.Sprintf("%s/%s", c.powerSupervisorsPath(site), d.ID),
		merged,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	if respBody.ID == "" {
		return c.GetPowerSupervisor(ctx, site, d.ID)
	}

	return &respBody, nil
}

// PatchPowerSupervisor overlays p on the stored supervisor and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchPowerSupervisor(ctx context.Context, site, id string, p *PowerSupervisorPatch) (*PowerSupervisor, error) {
	return replaceRMW[PowerSupervisor](ctx, c, document{
		fetch:  func(ctx context.Context) (json.RawMessage, error) { return c.rawPowerSupervisor(ctx, site, id) },
		method: http.MethodPut,
		path:   c.powerSupervisorsPath(site) + "/" + id,
	}, p)
}

// rawPowerSupervisor reads one supervisor exactly as the controller stores
// it, listing and picking the way GetPowerSupervisor does.
func (c *ApiClient) rawPowerSupervisor(ctx context.Context, site, id string) (json.RawMessage, error) {
	var respBody []json.RawMessage
	err := c.do(ctx, http.MethodGet, c.powerSupervisorsPath(site), nil, &respBody)
	if err != nil {
		return nil, err
	}

	for _, raw := range respBody {
		var supervisor struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &supervisor) == nil && supervisor.ID == id {
			return raw, nil
		}
	}

	return nil, &NotFoundError{Type: "power_supervisor", Attr: "id", Value: id}
}

func (c *ApiClient) DeletePowerSupervisor(
	ctx context.Context,
	site, id string,
) error {
	return c.do(
		ctx,
		http.MethodDelete,
		fmt.Sprintf("%s/%s", c.powerSupervisorsPath(site), id),
		struct{}{},
		nil,
	)
}
