package unifi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"oddparts.dev/go-unifi/unifi"
)

func TestNetworkUnmarshalJSON(t *testing.T) {
	for n, c := range map[string]struct {
		expected func(n *unifi.Network)
		json     string
	}{
		"int64 vlan": {
			expected: func(n *unifi.Network) { n.VLAN = unifi.Ptr[int64](1) },
			json:     `{ "vlan": 1 }`,
		},
		"string vlan": {
			expected: func(n *unifi.Network) { n.VLAN = unifi.Ptr[int64](1) },
			json:     `{ "vlan": "1" }`,
		},
		"empty string vlan": {
			expected: func(n *unifi.Network) { n.VLAN = unifi.Ptr[int64](0) },
			json:     `{ "vlan": "" }`,
		},

		"int64 dhcpd_leasetime": {
			expected: func(n *unifi.Network) { n.DHCPDLeaseTime = unifi.Ptr[int64](1) },
			json:     `{ "dhcpd_leasetime": 1 }`,
		},
		"string dhcpd_leasetime": {
			expected: func(n *unifi.Network) { n.DHCPDLeaseTime = unifi.Ptr[int64](1) },
			json:     `{ "dhcpd_leasetime": "1" }`,
		},
		"empty string dhcpd_leasetime": {
			expected: func(n *unifi.Network) { n.DHCPDLeaseTime = unifi.Ptr[int64](0) },
			json:     `{ "dhcpd_leasetime": "" }`,
		},

		"int64 wan_egress_qos": {
			expected: func(n *unifi.Network) { n.WANEgressQOS = unifi.Ptr[int64](1) },
			json:     `{ "wan_egress_qos": 1 }`,
		},
		"string wan_egress_qos": {
			expected: func(n *unifi.Network) { n.WANEgressQOS = unifi.Ptr[int64](1) },
			json:     `{ "wan_egress_qos": "1" }`,
		},
		"empty string wan_egress_qos": {
			expected: func(n *unifi.Network) { n.WANEgressQOS = unifi.Ptr[int64](0) },
			json:     `{ "wan_egress_qos": "" }`,
		},

		"int64 wan_vlan": {
			expected: func(n *unifi.Network) { n.WANVLAN = unifi.Ptr[int64](1) },
			json:     `{ "wan_vlan": 1 }`,
		},
		"string wan_vlan": {
			expected: func(n *unifi.Network) { n.WANVLAN = unifi.Ptr[int64](1) },
			json:     `{ "wan_vlan": "1" }`,
		},
		"empty wan_vlan vlan": {
			expected: func(n *unifi.Network) { n.WANVLAN = unifi.Ptr[int64](0) },
			json:     `{ "wan_vlan": "" }`,
		},

		// Stored networkconf documents carry no enabled key (measured on
		// live 10.6.101); an absent key means the network is enabled.
		"absent enabled": {
			expected: func(n *unifi.Network) {},
			json:     `{ }`,
		},
		"explicit enabled true": {
			expected: func(n *unifi.Network) {},
			json:     `{ "enabled": true }`,
		},
		"explicit enabled false": {
			expected: func(n *unifi.Network) { n.Enabled = false },
			json:     `{ "enabled": false }`,
		},
	} {
		t.Run(n, func(t *testing.T) {
			expected := unifi.Network{
				Enabled: true,
			}
			c.expected(&expected)
			var actual unifi.Network
			err := json.Unmarshal(([]byte)(c.json), &actual)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(expected, actual) {
				t.Fatalf("not equal:\nexpected: %#v\nactual: %#v", expected, actual)
			}
		})
	}
}

func TestGetNetworkByNameNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/proxy/network/status":
			_, _ = io.WriteString(w, `{"meta":{"server_version":"8.0.0"}}`)
		case "/proxy/network/api/s/default/rest/networkconf":
			_, _ = io.WriteString(w, `{"meta":{"rc":"ok"},"data":[{"_id":"n1","name":"LAN"}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := unifi.New(context.Background(), &unifi.Config{
		BaseURL:        srv.URL,
		APIKey:         "test-key",
		ControllerKind: unifi.ControllerUniFiOS,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	got, err := c.GetNetworkByName(context.Background(), "default", "LAN")
	if err != nil || got.ID != "n1" {
		t.Fatalf("GetNetworkByName(LAN) = %+v, %v", got, err)
	}

	_, err = c.GetNetworkByName(context.Background(), "default", "missing")
	if !errors.Is(err, unifi.ErrNotFound) {
		t.Fatalf("GetNetworkByName(missing) err = %v, want ErrNotFound", err)
	}
	var nf *unifi.NotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("GetNetworkByName(missing) err = %T, want *NotFoundError", err)
	}
}
