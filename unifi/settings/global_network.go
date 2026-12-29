package settings

import (
	"encoding/json"

	"oddparts.dev/go-unifi/unifi/types"
)

// GlobalNetwork is the site-level global network setting (key
// "global_network").
//
// Hand-maintained: the locked field spec does not define this
// setting, but newer controllers expose it at
// /api/s/<site>/{get,set}/setting/global_network. It carries the site-wide
// default security posture used by zone-based firewalling.
type GlobalNetwork struct {
	BaseSetting

	DefaultSecurityPosture *string `json:"default_security_posture,omitempty"` // observed: ALLOW_ALL
}

// MarshalJSON leaves an explicit zero out, as the generated settings do.
func (src GlobalNetwork) MarshalJSON() ([]byte, error) {
	type Alias GlobalNetwork
	src.DefaultSecurityPosture = nonZero(src.DefaultSecurityPosture)
	return json.Marshal((*Alias)(&src))
}

// GlobalNetworkPatch is a partial write of GlobalNetwork: unset fields are not sent.
type GlobalNetworkPatch struct {
	DefaultSecurityPosture types.Opt[string] `json:"default_security_posture,omitzero"`
}

// SettingKey implements Patch.
func (*GlobalNetworkPatch) SettingKey() string { return "global_network" }
