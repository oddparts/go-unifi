package unifi_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"oddparts.dev/go-unifi/unifi"
)

func TestWireGuardPeerMarshalJSON(t *testing.T) {
	peer := unifi.WireGuardPeer{
		Name:        new("test-peer"),
		InterfaceIP: new("192.0.2.10"),
		PublicKey:   new("ZmFrZS10ZXN0LXdpcmVndWFyZC1wdWJrZXkAAAAAAAA="),
		AllowedIPs:  []string{},
	}

	actual, err := json.Marshal(&peer)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEq(t,
		`{"name":"test-peer","interface_ip":"192.0.2.10","public_key":"ZmFrZS10ZXN0LXdpcmVndWFyZC1wdWJrZXkAAAAAAAA=","allowed_ips":[]}`,
		string(actual))
}

// assertJSONEq fails unless the two documents hold the same JSON value.
func assertJSONEq(t *testing.T, want, got string) {
	t.Helper()
	var w, g any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want: %v", err)
	}
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("got: %v", err)
	}
	if !reflect.DeepEqual(w, g) {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}
