package unifi

import (
	"encoding/json"
	"sort"
	"testing"

	"oddparts.dev/go-unifi/internal/probe"
)

// networkEncoderJustifiedNonZero lists wire names the encoder is allowed to
// emit with a non-zero value even though the caller set nothing, keyed by
// purpose. Everything else must come out at its zero value or not at all.
//
// Keep this list short and each entry justified. An entry here is the encoder
// deciding something on the caller's behalf, which is exactly the class of bug
// that made a guarded corporate network un-creatable (dhcpguard_enabled sent
// without dhcpd_ip_1) and silently discarded six advanced fields
// (setting_preference forced to "auto").
var networkEncoderJustifiedNonZero = map[string]map[string]string{
	PurposeCorporate: {
		"purpose": "identity: what the create type is chosen by",
	},
	PurposeGuest: {
		"purpose": "identity: what the create type is chosen by",
	},
	PurposeVLANOnly: {
		"purpose": "identity: what the create type is chosen by",
		// Measured on 10.4.57: a corporate or guest network created without
		// networkgroup comes back with "LAN" anyway, so the default was
		// dropped there. A vlan-only network created without it comes back
		// with no networkgroup at all, so dropping it here would change what
		// is stored rather than restate it. Whether that matters on an
		// L2-only network is untested, and not worth finding out on a guess.
		"networkgroup": "controller does not default networkgroup for vlan-only, unlike corporate and guest",
	},
	PurposeWAN: {
		"purpose": "identity: what the create type is chosen by",
	},
	PurposeSiteVPN: {
		"purpose": "identity: what the create type is chosen by",
	},
	PurposeVPNClient: {
		"purpose": "identity: what the create type is chosen by",
	},
	PurposeUserVPN: {
		"purpose": "identity: what the create type is chosen by",
	},
}

// TestNetworkEncoderInventsNothing marshals an otherwise-zero Network for
// every purpose and fails on any field the encoder filled in by itself.
//
// The existing coverage tests cannot catch this. TestNetworkEncoderValueFlow
// populates every field non-zero, so a valueOrDefault(n.X, "...") default
// never fires -- it only fires when the caller left the field nil, which is
// the case that ships broken. This test is that case.
func TestNetworkEncoderInventsNothing(t *testing.T) {
	for _, purpose := range networkPurposes {
		t.Run(purpose, func(t *testing.T) {
			data, err := encodeCreate(&Network{Purpose: new(purpose)})
			if err != nil {
				t.Fatalf("marshal %s: %v", purpose, err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("unmarshal %s: %v", purpose, err)
			}

			justified := networkEncoderJustifiedNonZero[purpose]
			invented := []string{}
			for k, v := range got {
				if probe.IsZeroJSON(v) {
					continue
				}
				if _, ok := justified[k]; ok {
					continue
				}
				invented = append(invented, k)
			}
			sort.Strings(invented)

			for _, k := range invented {
				t.Errorf("%s: encoder invented %s = %v; the caller set nothing.\n"+
					"Pass the field through instead, or add it to networkEncoderJustifiedNonZero "+
					"with a reason measured against a live controller.", purpose, k, got[k])
			}

			// A justified entry that stops being emitted is stale bookkeeping.
			for k := range justified {
				if _, ok := got[k]; !ok {
					t.Errorf("%s: %q is listed in networkEncoderJustifiedNonZero but is no longer emitted; drop it", purpose, k)
				}
			}
		})
	}
}
