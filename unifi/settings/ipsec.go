package settings

import (
	"encoding/json"

	"oddparts.dev/go-unifi/unifi/types"
)

// Ipsec is the site-level IPsec setting (key "ipsec").
//
// Hand-maintained: the locked field spec does not define this
// setting, but newer controllers expose it at
// /api/s/<site>/{get,set}/setting/ipsec. It carries the IKEv2
// re-authentication behavior for site-to-site VPNs.
type Ipsec struct {
	BaseSetting

	Ikev2ReauthenticationMethod *string `json:"ikev2_reauthentication_method,omitempty"` // observed: make-before-break
}

// MarshalJSON leaves an explicit zero out, as the generated settings do.
func (src Ipsec) MarshalJSON() ([]byte, error) {
	type Alias Ipsec
	src.Ikev2ReauthenticationMethod = nonZero(src.Ikev2ReauthenticationMethod)
	return json.Marshal((*Alias)(&src))
}

// IpsecPatch is a partial write of Ipsec: unset fields are not sent.
type IpsecPatch struct {
	Ikev2ReauthenticationMethod types.Opt[string] `json:"ikev2_reauthentication_method,omitzero"`
}

// SettingKey implements Patch.
func (*IpsecPatch) SettingKey() string { return "ipsec" }
