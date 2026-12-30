package unifi

import (
	"encoding/json"
	"testing"

	"oddparts.dev/go-unifi/unifi/settings"
)

// A null entry used to panic the decoders that convert numbers.
func TestNullListEntryIsAnError(t *testing.T) {
	for name, target := range map[string]any{
		"resource":    new([]ACLRule),
		"nested type": new([]WLANSaePsk),
		"handwritten": new([]DevicePortTable),
	} {
		if err := json.Unmarshal([]byte(`[null]`), target); err == nil {
			t.Errorf("%s: a null entry was accepted", name)
		}
	}
	var info ClientInfo
	if err := json.Unmarshal([]byte(`{"mac":"00:11:22:33:44:55","fingerprint":null}`), &info); err != nil {
		t.Errorf("a null member is an absent one: %v", err)
	}
	var filtering settings.SettingUsgGeoIPFiltering
	if err := json.Unmarshal([]byte(`null`), &filtering); err != nil {
		t.Errorf("so is one the caller decodes: %v", err)
	}
	var section settings.Mgmt
	if err := json.Unmarshal([]byte(`null`), &section); err != nil {
		t.Errorf("and a section: %v", err)
	}
}
