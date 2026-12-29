package unifi

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type patchCase struct {
	name        string
	collection  string // without the id
	read, patch reflect.Type
	set         string // the one member the patch sets
	doPatch     func(context.Context, *ApiClient) error
	doUpdate    func(context.Context, *ApiClient) error
}

func patchRow[R, P any](
	collection string,
	p *P,
	set string,
	patch func(*ApiClient, context.Context, string, string, *P) (*R, error),
	update func(*ApiClient, context.Context, string, *R) (*R, error),
) patchCase {
	return patchCase{
		name:       reflect.TypeFor[R]().Name(),
		collection: collection,
		read:       reflect.TypeFor[R](),
		patch:      reflect.TypeFor[P](),
		set:        set,
		doPatch: func(ctx context.Context, c *ApiClient) error {
			_, err := patch(c, ctx, "default", "id1", p)
			return err
		},
		doUpdate: func(ctx context.Context, c *ApiClient) error {
			d := new(R)
			reflect.ValueOf(d).Elem().FieldByName("ID").SetString("id1")
			_, err := update(c, ctx, "default", d)
			return err
		},
	}
}

const (
	v1Rest = "api/s/default/rest/"
	v2Site = "v2/api/site/default/"
)

func patchCases() []patchCase {
	name := Set("x")
	return []patchCase{
		patchRow(v1Rest+"account", &AccountPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchAccount, (*ApiClient).UpdateAccount),
		patchRow(v1Rest+"broadcastgroup", &BroadcastGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchBroadcastGroup, (*ApiClient).UpdateBroadcastGroup),
		patchRow(v1Rest+"channelplan", &ChannelPlanPatch{Date: name}, `{"date":"x"}`, (*ApiClient).PatchChannelPlan, (*ApiClient).UpdateChannelPlan),
		patchRow(v1Rest+"user", &ClientPatch{DisplayName: name}, `{"display_name":"x"}`, (*ApiClient).PatchClient, (*ApiClient).UpdateClient),
		patchRow(v1Rest+"usergroup", &ClientGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchClientGroup, (*ApiClient).UpdateClientGroup),
		patchRow(v1Rest+"dashboard", &DashboardPatch{Desc: name}, `{"desc":"x"}`, (*ApiClient).PatchDashboard, (*ApiClient).UpdateDashboard),
		patchRow(v1Rest+"dhcpoption", &DHCPOptionPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchDHCPOption, (*ApiClient).UpdateDHCPOption),
		patchRow(v1Rest+"dpiapp", &DpiAppPatch{Log: Set(false)}, `{"log":false}`, (*ApiClient).PatchDpiApp, (*ApiClient).UpdateDpiApp),
		patchRow(v1Rest+"dpigroup", &DpiGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchDpiGroup, (*ApiClient).UpdateDpiGroup),
		//nolint:misspell // the controller's collection name
		patchRow(v1Rest+"dynamicdns", &DynamicDNSPatch{HostName: name}, `{"host_name":"x"}`, (*ApiClient).PatchDynamicDNS, (*ApiClient).UpdateDynamicDNS),
		patchRow(v1Rest+"firewallgroup", &FirewallGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchFirewallGroup, (*ApiClient).UpdateFirewallGroup),
		patchRow(v1Rest+"firewallrule", &FirewallRulePatch{Action: name}, `{"action":"x"}`, (*ApiClient).PatchFirewallRule, (*ApiClient).UpdateFirewallRule),
		patchRow(v1Rest+"hotspot2conf", &Hotspot2ConfPatch{Hessid: name}, `{"hessid":"x"}`, (*ApiClient).PatchHotspot2Conf, (*ApiClient).UpdateHotspot2Conf),
		patchRow(v1Rest+"hotspotop", &HotspotOpPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchHotspotOp, (*ApiClient).UpdateHotspotOp),
		patchRow(v1Rest+"hotspotpackage", &HotspotPackagePatch{Currency: name}, `{"currency":"x"}`, (*ApiClient).PatchHotspotPackage, (*ApiClient).UpdateHotspotPackage),
		patchRow(v1Rest+"mediafile", &MediaFilePatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchMediaFile, (*ApiClient).UpdateMediaFile),
		patchRow(v1Rest+"portforward", &PortForwardPatch{DstPort: name}, `{"dst_port":"x"}`, (*ApiClient).PatchPortForward, (*ApiClient).UpdatePortForward),
		patchRow(v1Rest+"portconf", &PortProfilePatch{Autoneg: Set(false)}, `{"autoneg":false}`, (*ApiClient).PatchPortProfile, (*ApiClient).UpdatePortProfile),
		patchRow(v1Rest+"radiusprofile", &RADIUSProfilePatch{ClientCrt: name}, `{"x_client_crt":"x"}`, (*ApiClient).PatchRADIUSProfile, (*ApiClient).UpdateRADIUSProfile),
		patchRow(v1Rest+"routing", &RoutingPatch{Enabled: Set(false)}, `{"enabled":false}`, (*ApiClient).PatchRouting, (*ApiClient).UpdateRouting),
		patchRow(v1Rest+"scheduletask", &ScheduleTaskPatch{Action: name}, `{"action":"x"}`, (*ApiClient).PatchScheduleTask, (*ApiClient).UpdateScheduleTask),
		patchRow(v1Rest+"spatialrecord", &SpatialRecordPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchSpatialRecord, (*ApiClient).UpdateSpatialRecord),
		patchRow(v1Rest+"wlanconf", &WLANPatch{ApGroupMode: name}, `{"ap_group_mode":"x"}`, (*ApiClient).PatchWLAN, (*ApiClient).UpdateWLAN),
		patchRow(v1Rest+"wlangroup", &WLANGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchWLANGroup, (*ApiClient).UpdateWLANGroup),
		patchRow(v2Site+"apgroups", &APGroupPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchAPGroup, (*ApiClient).UpdateAPGroup),
		patchRow(v2Site+"content-filtering", &ContentFilteringPatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchContentFiltering, (*ApiClient).UpdateContentFiltering),
		patchRow(v2Site+"static-dns", &DNSRecordPatch{Value: name}, `{"value":"x"}`, (*ApiClient).PatchDNSRecord, (*ApiClient).UpdateDNSRecord),
		patchRow(v2Site+"firewall-policies", &FirewallPolicyPatch{Action: name}, `{"action":"x"}`, (*ApiClient).PatchFirewallPolicy, (*ApiClient).UpdateFirewallPolicy),
		patchRow(v2Site+"firewall/zone", &FirewallZonePatch{Name: name}, `{"name":"x"}`, (*ApiClient).PatchFirewallZone, (*ApiClient).UpdateFirewallZone),
		patchRow(v2Site+"nat", &NatPatch{Description: name}, `{"description":"x"}`, (*ApiClient).PatchNat, (*ApiClient).UpdateNat),
		patchRow(v2Site+"ospf/router", &OSPFRouterPatch{DeviceMAC: name}, `{"device_mac":"x"}`, (*ApiClient).PatchOSPFRouter, (*ApiClient).UpdateOSPFRouter),
		patchRow(v2Site+"trafficroutes", &TrafficRoutePatch{Description: name}, `{"description":"x"}`, (*ApiClient).PatchTrafficRoute, (*ApiClient).UpdateTrafficRoute),
	}
}

// Each patch writes where UpdateX writes, and only what it sets: a merging
// endpoint gets that member alone, a replacing one the stored object around it.
func TestPatchResources(t *testing.T) {
	for _, tc := range patchCases() {
		t.Run(tc.name, func(t *testing.T) {
			v2 := strings.HasPrefix(tc.collection, "v2/")
			reply, want := `{"meta":{"rc":"ok"},"data":[{"_id":"id1"}]}`, tc.set
			reads := map[string]string{}
			if v2 {
				reply = `{"_id":"id1"}`
				stored := `"_id":"id1","unmodelled":{"n":9007199254740993}`
				reads["/proxy/network/"+tc.collection] = `[{` + stored + `}]`
				want = `{` + stored + `,` + strings.TrimPrefix(tc.set, "{")
			}
			srv, seen := maskedUpdateServer(t, reads, reply)
			c := maskedUpdateClient(t, srv)

			if err := tc.doPatch(t.Context(), c); err != nil {
				t.Fatalf("patch: %v", err)
			}
			if err := tc.doUpdate(t.Context(), c); err != nil {
				t.Fatalf("update: %v", err)
			}
			if len(*seen) != 2 {
				t.Fatalf("writes = %d, want 2", len(*seen))
			}
			patched, updated := (*seen)[0], (*seen)[1]
			if patched.Method != updated.Method || patched.Path != updated.Path {
				t.Errorf("patch is %s %s, update is %s %s", patched.Method, patched.Path, updated.Method, updated.Path)
			}
			if !strings.HasSuffix(patched.Path, "/"+tc.collection+"/id1") {
				t.Errorf("patch path = %s", patched.Path)
			}
			wantWrite(t, patched, want)
		})
	}
}

// A field added to a read type, or dropped from its patch, fails here. The
// members must also share a Go type, which is what gives them one wire form.
func TestPatchFieldsMatchTheFullWrite(t *testing.T) {
	excluded := []string{"_id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit"}
	// Reported by the controller and never written.
	readOnly := map[string][]string{"Client": {"last_ip"}}

	var compare func(t *testing.T, read, patch reflect.Type, skip []string)
	compare = func(t *testing.T, read, patch reflect.Type, skip []string) {
		full := reflect.New(read)
		fillWire(full.Elem())
		body, err := json.Marshal(full.Interface())
		if err != nil {
			t.Fatal(err)
		}
		writes := slices.Sorted(maps.Keys(decodeObject(t, body)))
		writes = slices.DeleteFunc(writes, func(k string) bool { return slices.Contains(skip, k) })

		var patched []string
		for f := range patch.Fields() {
			wire, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			patched = append(patched, wire)
			if opts != "omitzero" {
				t.Errorf("%s.%s is tagged %q", patch.Name(), f.Name, f.Tag)
			}
			rf, ok := read.FieldByName(f.Name)
			if !ok {
				t.Errorf("%s has no field %s", read.Name(), f.Name)
				continue
			}
			readWire, readOpts, _ := strings.Cut(rf.Tag.Get("json"), ",")
			if readWire != wire || strings.Contains(readOpts, "string") {
				t.Errorf("%s.%s is %q, the patch sends %q", read.Name(), f.Name, rf.Tag, wire)
			}
			get, _ := f.Type.MethodByName("Get")
			value, want := get.Type.Out(0), rf.Type
			if want.Kind() == reflect.Pointer {
				want = want.Elem()
			}
			if value != want && value.Name() == want.Name()+"Patch" {
				compare(t, want, value, nil)
			} else if value != want {
				t.Errorf("%s.%s holds %s, the read type has %s", patch.Name(), f.Name, value, want)
			}
		}
		slices.Sort(patched)
		if !slices.Equal(patched, writes) {
			t.Errorf("%s writes %q\n%s writes %q", read.Name(), writes, patch.Name(), patched)
		}
	}

	for _, tc := range patchCases() {
		t.Run(tc.name, func(t *testing.T) {
			compare(t, tc.read, tc.patch, slices.Concat(excluded, readOnly[tc.name]))
		})
	}

	// The hand-written resources, and the device's keyed array elements.
	for _, tc := range []struct {
		read, patch reflect.Type
		skip        []string
	}{
		{reflect.TypeFor[NetworkMembersGroup](), reflect.TypeFor[NetworkMembersGroupPatch](), []string{"id"}},
		{reflect.TypeFor[PowerSupervisor](), reflect.TypeFor[PowerSupervisorPatch](), []string{"id", "site_id", "consecutive_failures"}},
		{reflect.TypeFor[WireGuardPeer](), reflect.TypeFor[WireGuardPeerPatch](), []string{"_id", "legacy_id"}},
		{reflect.TypeFor[BGPConfig](), reflect.TypeFor[BGPConfigPatch](), append([]string{"error", "last_error"}, excluded...)},
		{reflect.TypeFor[GlobalConfigNetwork](), reflect.TypeFor[GlobalConfigNetworkPatch](), excluded},
		{reflect.TypeFor[QOSRule](), reflect.TypeFor[QOSRulePatch](), excluded},
		{reflect.TypeFor[WANSLA](), reflect.TypeFor[WANSLAPatch](), excluded},
		{reflect.TypeFor[ACLRule](), reflect.TypeFor[ACLRulePatch](), excluded},
		// Keyed arrays are written by element, the rest are only reported.
		{reflect.TypeFor[Device](), reflect.TypeFor[DevicePatch](), append([]string{
			"port_overrides", "radio_table", "mac", "port_table", "adopted", "model", "state", "type", "inform_ip", "ip",
		}, excluded...)},
		{reflect.TypeFor[DevicePortOverrides](), reflect.TypeFor[DevicePortOverridesPatch](), nil},
		{reflect.TypeFor[DeviceRadioTable](), reflect.TypeFor[DeviceRadioTablePatch](), nil},
	} {
		t.Run(tc.read.Name(), func(t *testing.T) {
			compare(t, tc.read, tc.patch, tc.skip)
		})
	}
}

// fillWire sets every field so that omitempty drops none of them.
func fillWire(v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.String:
		v.SetString("x")
	case reflect.Int, reflect.Int64:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillWire(v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillWire(v.Index(0))
	case reflect.Struct:
		for _, f := range v.Fields() {
			fillWire(f)
		}
	}
}

// Values whose wire form is not the obvious one must go out as today's write
// sends them.
func TestPatchWireForms(t *testing.T) {
	for _, tc := range []struct {
		name        string
		patch, full any
		keys        []string
		want        string
	}{
		{
			"firewall ports are strings",
			FirewallPolicySourcePatch{Port: Set("80,443")},
			FirewallPolicySource{Port: new("80,443")},
			[]string{"port"},
			`{"port":"80,443"}`,
		},
		{
			"dynamic DNS options are a list",
			DynamicDNSPatch{Options: SetSlice([]string{"a=1", "b=2"})},
			DynamicDNS{Options: []string{"a=1", "b=2"}},
			[]string{"options"},
			`{"options":["a=1","b=2"]}`,
		},
		{
			"numbers and tolerant booleans are native",
			ClientPatch{Blocked: Set(true), LastSeen: Set(int64(7))},
			Client{Blocked: new(true), LastSeen: new(int64(7))},
			[]string{"blocked", "last_seen"},
			`{"blocked":true,"last_seen":7}`,
		},
		{
			"a nil list is empty, not null",
			FirewallZonePatch{NetworkIDs: SetSlice[string](nil)},
			FirewallZone{},
			[]string{"network_ids"},
			`{"network_ids":[]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.patch)
			if err != nil {
				t.Fatal(err)
			}
			full, err := json.Marshal(tc.full)
			if err != nil {
				t.Fatal(err)
			}
			today := decodeObject(t, full)
			maps.DeleteFunc(today, func(k string, _ json.RawMessage) bool { return !slices.Contains(tc.keys, k) })
			fromToday, err := json.Marshal(today)
			if err != nil {
				t.Fatal(err)
			}
			wantWrite(t, recordedWrite{Body: got}, tc.want)
			wantWrite(t, recordedWrite{Body: fromToday}, tc.want)
		})
	}
}

// A nested object on a replacing endpoint merges, so a port change keeps the
// rest of the source.
func TestPatchNestedObjectKeepsStoredKeys(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{
		"/proxy/network/v2/api/site/default/firewall-policies": `[{"_id":"id1","source":{"zone_id":"z","port":"80","unmodelled":1}}]`,
	}, `{"_id":"id1"}`)
	c := maskedUpdateClient(t, srv)

	_, err := c.PatchFirewallPolicy(t.Context(), "default", "id1", &FirewallPolicyPatch{
		Source: Set(FirewallPolicySourcePatch{Port: Set("443")}),
	})
	if err != nil || len(*seen) != 1 {
		t.Fatalf("err=%v writes=%d", err, len(*seen))
	}
	wantWrite(t, (*seen)[0], `{"_id":"id1","source":{"zone_id":"z","port":"443","unmodelled":1}}`)
}
