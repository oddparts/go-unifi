package unifi_test

import (
	"encoding/json"
	"testing"

	"oddparts.dev/go-unifi/unifi"
)

func TestPowerSupervisorMarshalJSON(t *testing.T) {
	// Create body shape: power_sources may be sent empty.
	ps := unifi.PowerSupervisor{
		ClientMAC: new("00:11:22:33:44:55"),
		Enabled:   new(true),
		Settings: unifi.PowerSupervisorSettings{
			HeartbeatInterval: new(int(60)),
			SilenceThreshold:  new(int(900)),
			PowerOffDuration:  new(int(120)),
		},
		PowerSources: []unifi.PowerSupervisorSource{},
	}

	actual, err := json.Marshal(&ps)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEq(t,
		`{"client_mac":"00:11:22:33:44:55","enabled":true,`+
			`"settings":{"heartbeat_interval":60,"silence_threshold":900,"power_off_duration":120},`+
			`"power_sources":[]}`,
		string(actual))
}
