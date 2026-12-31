package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// Two patches made at the same time must not both start from the same read: the
// later write would undo the earlier one.
func TestConcurrentPatchesKeepBothEdits(t *testing.T) {
	ports := func(port int64) func(*ApiClient) error {
		return func(c *ApiClient) error {
			_, err := c.PatchDevicePorts(context.Background(), "default", "id1",
				[]DevicePortOverridesPatch{{PortIDX: Set(port), Name: Set("new")}}, nil)
			return err
		}
	}
	global := func(p GlobalConfigNetworkPatch) func(*ApiClient) error {
		return func(c *ApiClient) error {
			_, err := c.PatchGlobalConfigNetwork(context.Background(), "default", &p)
			return err
		}
	}
	for name, tc := range map[string]struct {
		patches      [2]func(*ApiClient) error
		stored, want string
		envelope     bool
	}{
		"ports": {
			patches:  [2]func(*ApiClient) error{ports(1), ports(2)},
			stored:   `{"_id":"id1","port_overrides":[{"port_idx":1},{"port_idx":2}]}`,
			want:     `{"_id":"id1","port_overrides":[{"name":"new","port_idx":1},{"name":"new","port_idx":2}]}`,
			envelope: true,
		},
		"global network": {
			patches: [2]func(*ApiClient) error{
				global(GlobalConfigNetworkPatch{MdnsEnabledFor: Set("none")}),
				global(GlobalConfigNetworkPatch{IGMPSnoopingFor: Set("none")}),
			},
			stored: `{"igmp_snooping_for":"all","mdns_enabled_for":"all"}`,
			want:   `{"igmp_snooping_for":"none","mdns_enabled_for":"none"}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var f console
			c := f.client(t)
			var mu sync.Mutex
			stored, reads, bothRead := tc.stored, 0, make(chan struct{})
			f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
				mu.Lock()
				if r.Method == http.MethodGet {
					body := stored
					if reads++; reads == 2 {
						close(bothRead)
					}
					mu.Unlock()
					// Hold the first read until the other patch has read too, if it can.
					select {
					case <-bothRead:
					case <-time.After(200 * time.Millisecond):
					}
					if tc.envelope {
						body = `{"data":[` + body + `]}`
					}
					_, _ = io.WriteString(w, body)
					return true
				}
				defer mu.Unlock()
				body, _ := io.ReadAll(r.Body)
				stored = string(body)
				_, _ = io.WriteString(w, "{}")
				return true
			}

			errs := make(chan error, 2)
			for _, patch := range tc.patches {
				go func() { errs <- patch(c) }()
			}
			if err := errors.Join(<-errs, <-errs); err != nil {
				t.Fatal(err)
			}
			if stored != tc.want {
				t.Errorf("stored %s\nwant   %s", stored, tc.want)
			}
			if len(c.writes) != 0 {
				t.Errorf("%d locks are left", len(c.writes))
			}
		})
	}
}

// A path given to DoFresh is the same destination as the SDK's own, and a caller
// waiting for it returns when its context ends.
func TestWaitingWriteEndsWithItsContext(t *testing.T) {
	var f console
	c := f.client(t)
	f.onRequest = func(w http.ResponseWriter, _ *http.Request) bool {
		_, _ = io.WriteString(w, `{"mdns_enabled_for":"all"}`)
		return true
	}
	building, finish, done := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		done <- c.DoFresh(context.Background(), http.MethodPut, globalConfigNetworkPath("default")+"?edit=1#edit", func() (any, error) {
			close(building)
			<-finish
			return nil, nil
		}, new(json.RawMessage))
	}()
	<-building

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	before := f.requests.Load()
	_, err := c.PatchGlobalConfigNetwork(ctx, "default", &GlobalConfigNetworkPatch{MdnsEnabledFor: Set("none")})
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrOutcomeUnknown) || !strings.Contains(err.Error(), "not sent") {
		t.Errorf("err = %v, want the deadline and that nothing was sent", err)
	}
	if n := f.requests.Load() - before; n != 0 {
		t.Errorf("the waiting call sent %d requests", n)
	}
	close(finish)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(c.writes) != 0 {
		t.Errorf("%d locks are left", len(c.writes))
	}
}
