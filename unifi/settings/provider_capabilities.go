package settings

import "oddparts.dev/go-unifi/unifi/types"

// ProviderCapabilities is the site-level ISP capability setting (key
// "provider_capabilities"): the advertised download/upload capacity of the
// internet connection, used by the controller for utilization displays and
// Smart Queues sizing.
//
// Hand-maintained: the locked field spec does not define this
// setting, but controllers expose it at
// /api/s/<site>/{get,set}/setting/provider_capabilities.
//
// The controller returns download/upload as JSON numbers (kbps; observed
// 1000000 on a 1 Gbps WAN), so plain int64 fields with the default JSON
// (un)marshalling are sufficient — no custom UnmarshalJSON is needed.
type ProviderCapabilities struct {
	BaseSetting

	Download int64 `json:"download,omitempty"`
	Upload   int64 `json:"upload,omitempty"`
}

// ProviderCapabilitiesPatch is a partial write of ProviderCapabilities: unset fields are not sent.
type ProviderCapabilitiesPatch struct {
	Download types.Opt[int64] `json:"download,omitzero"`
	Upload   types.Opt[int64] `json:"upload,omitzero"`
}

// SettingKey implements Patch.
func (*ProviderCapabilitiesPatch) SettingKey() string { return "provider_capabilities" }
