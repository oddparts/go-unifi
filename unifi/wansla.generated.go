// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type WANSLA struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	MonitorDownThreshold *int64           `json:"monitor_down_threshold,omitempty"`
	MonitorHealthType    *string          `json:"monitor_health_type,omitempty"`
	Monitors             []WANSLAMonitors `json:"monitors,omitempty"`
	Name                 *string          `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WANSLA) MarshalJSON() ([]byte, error) {
	type Alias WANSLA
	src.MonitorHealthType = nonZero(src.MonitorHealthType)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *WANSLA) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WANSLA")
	}
	type Alias WANSLA
	aux := &struct {
		MonitorDownThreshold *types.Number `json:"monitor_down_threshold"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.MonitorDownThreshold != nil {
		if val, err := aux.MonitorDownThreshold.Int64(); err == nil {
			dst.MonitorDownThreshold = &val
		} else if string(*aux.MonitorDownThreshold) == "" {
			dst.MonitorDownThreshold = new(int64)
		}
	}

	return nil
}

type WANSLAAlert struct {
	JitterThreshold  *int64  `json:"jitter_threshold,omitempty"`
	LatencyThreshold *int64  `json:"latency_threshold,omitempty"`
	LossThreshold    *int64  `json:"loss_threshold,omitempty"`
	ThresholdPolicy  *string `json:"threshold_policy,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WANSLAAlert) MarshalJSON() ([]byte, error) {
	type Alias WANSLAAlert
	src.ThresholdPolicy = nonZero(src.ThresholdPolicy)
	return json.Marshal((*Alias)(&src))
}

func (dst *WANSLAAlert) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias WANSLAAlert
	aux := &struct {
		JitterThreshold  *types.Number `json:"jitter_threshold"`
		LatencyThreshold *types.Number `json:"latency_threshold"`
		LossThreshold    *types.Number `json:"loss_threshold"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.JitterThreshold != nil {
		if val, err := aux.JitterThreshold.Int64(); err == nil {
			dst.JitterThreshold = &val
		} else if string(*aux.JitterThreshold) == "" {
			dst.JitterThreshold = new(int64)
		}
	}
	if aux.LatencyThreshold != nil {
		if val, err := aux.LatencyThreshold.Int64(); err == nil {
			dst.LatencyThreshold = &val
		} else if string(*aux.LatencyThreshold) == "" {
			dst.LatencyThreshold = new(int64)
		}
	}
	if aux.LossThreshold != nil {
		if val, err := aux.LossThreshold.Int64(); err == nil {
			dst.LossThreshold = &val
		} else if string(*aux.LossThreshold) == "" {
			dst.LossThreshold = new(int64)
		}
	}

	return nil
}

type WANSLAMonitors struct {
	Alert      *WANSLAAlert `json:"alert,omitempty"`
	Domain     *string      `json:"domain,omitempty"`
	Interval   *int64       `json:"interval,omitempty"`
	MonitorID  *int64       `json:"monitor_id,omitempty"`
	Target     *string      `json:"target,omitempty"`
	TimePeriod *int64       `json:"time_period,omitempty"`
	Type       *string      `json:"type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src WANSLAMonitors) MarshalJSON() ([]byte, error) {
	type Alias WANSLAMonitors
	src.Domain = nonZero(src.Domain)
	src.Target = nonZero(src.Target)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *WANSLAMonitors) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a WANSLAMonitors")
	}
	type Alias WANSLAMonitors
	aux := &struct {
		Interval   *types.Number `json:"interval"`
		MonitorID  *types.Number `json:"monitor_id"`
		TimePeriod *types.Number `json:"time_period"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Interval != nil {
		if val, err := aux.Interval.Int64(); err == nil {
			dst.Interval = &val
		} else if string(*aux.Interval) == "" {
			dst.Interval = new(int64)
		}
	}
	if aux.MonitorID != nil {
		if val, err := aux.MonitorID.Int64(); err == nil {
			dst.MonitorID = &val
		} else if string(*aux.MonitorID) == "" {
			dst.MonitorID = new(int64)
		}
	}
	if aux.TimePeriod != nil {
		if val, err := aux.TimePeriod.Int64(); err == nil {
			dst.TimePeriod = &val
		} else if string(*aux.TimePeriod) == "" {
			dst.TimePeriod = new(int64)
		}
	}

	return nil
}

func (c *ApiClient) ListWANSLA(ctx context.Context, site string) ([]WANSLA, error) {
	return bareList[WANSLA](ctx, c, fmt.Sprintf("v2/api/site/%s/wan-slas", site))
}

func (c *ApiClient) GetWANSLA(ctx context.Context, site string, id string) (*WANSLA, error) {
	stored, err := c.ListWANSLA(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *WANSLA) string { return v.ID })
}

func (c *ApiClient) DeleteWANSLA(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/wan-slas/%s", site, id))
}

func (c *ApiClient) CreateWANSLA(ctx context.Context, site string, d *WANSLA) (*WANSLA, error) {
	return bareCreate(ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/wan-slas", site), d, func(v *WANSLA) string { return v.ID })
}

// WANSLAPatch is a partial write of WANSLA: unset fields are not sent.
type WANSLAPatch struct {
	MonitorDownThreshold Opt[int64]               `json:"monitor_down_threshold,omitzero"`
	MonitorHealthType    Opt[string]              `json:"monitor_health_type,omitzero"`
	Monitors             OptSlice[WANSLAMonitors] `json:"monitors,omitzero"`
	Name                 Opt[string]              `json:"name,omitzero"`
}

// PatchWANSLA overlays p on the stored object and writes it back,
// keeping keys this client does not model.
// A set array is replaced whole, losing unmodelled keys inside its elements.
func (c *ApiClient) PatchWANSLA(ctx context.Context, site, id string, p *WANSLAPatch) (*WANSLA, error) {
	return replaceRMW[WANSLA](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/wan-slas", site), id), p)
}
