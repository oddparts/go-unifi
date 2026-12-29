package unifi

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/unifi/settings"
)

// readTypes is every type a controller document decodes into, the nested ones
// included.
func readTypes(t *testing.T) []reflect.Type {
	t.Helper()
	var out []reflect.Type
	var walk func(typ reflect.Type)
	walk = func(typ reflect.Type) {
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map:
			walk(typ.Elem())
		case reflect.Struct:
			if slices.Contains(out, typ) {
				return
			}
			out = append(out, typ)
			for f := range typ.Fields() {
				walk(f.Type)
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[ACLRule](),
		reflect.TypeFor[APGroup](),
		reflect.TypeFor[Account](),
		reflect.TypeFor[BGPConfig](),
		reflect.TypeFor[BroadcastGroup](),
		reflect.TypeFor[ChannelPlan](),
		reflect.TypeFor[Client](),
		reflect.TypeFor[ClientGroup](),
		reflect.TypeFor[ClientInfo](),
		reflect.TypeFor[ContentFiltering](),
		reflect.TypeFor[DHCPOption](),
		reflect.TypeFor[DNSRecord](),
		reflect.TypeFor[Dashboard](),
		reflect.TypeFor[Device](),
		reflect.TypeFor[DeviceTag](),
		reflect.TypeFor[DpiApp](),
		reflect.TypeFor[DpiGroup](),
		reflect.TypeFor[DynamicDNS](),
		reflect.TypeFor[FirewallGroup](),
		reflect.TypeFor[FirewallPolicy](),
		reflect.TypeFor[FirewallRule](),
		reflect.TypeFor[FirewallZone](),
		reflect.TypeFor[GlobalConfigNetwork](),
		reflect.TypeFor[Hotspot2Conf](),
		reflect.TypeFor[HotspotOp](),
		reflect.TypeFor[HotspotPackage](),
		reflect.TypeFor[MediaFile](),
		reflect.TypeFor[Nat](),
		reflect.TypeFor[Network](),
		reflect.TypeFor[NetworkMembersGroup](),
		reflect.TypeFor[OSPFRouter](),
		reflect.TypeFor[PortForward](),
		reflect.TypeFor[PortProfile](),
		reflect.TypeFor[PowerSupervisor](),
		reflect.TypeFor[QOSRule](),
		reflect.TypeFor[RADIUSProfile](),
		reflect.TypeFor[Routing](),
		reflect.TypeFor[ScheduleTask](),
		reflect.TypeFor[Site](),
		reflect.TypeFor[SiteHealth](),
		reflect.TypeFor[SpatialRecord](),
		reflect.TypeFor[TrafficRoute](),
		reflect.TypeFor[WANSLA](),
		reflect.TypeFor[WLAN](),
		reflect.TypeFor[WLANGroup](),
		reflect.TypeFor[WireGuardPeer](),
		reflect.TypeFor[settings.AutoSpeedtest](),
		reflect.TypeFor[settings.Baresip](),
		reflect.TypeFor[settings.Broadcast](),
		reflect.TypeFor[settings.Connectivity](),
		reflect.TypeFor[settings.Country](),
		reflect.TypeFor[settings.Dashboard](),
		reflect.TypeFor[settings.DeviceSupervision](),
		reflect.TypeFor[settings.Doh](),
		reflect.TypeFor[settings.Dpi](),
		reflect.TypeFor[settings.ElementAdopt](),
		reflect.TypeFor[settings.EtherLighting](),
		reflect.TypeFor[settings.GlobalAp](),
		reflect.TypeFor[settings.GlobalNat](),
		reflect.TypeFor[settings.GlobalNetwork](),
		reflect.TypeFor[settings.GlobalSwitch](),
		reflect.TypeFor[settings.GuestAccess](),
		reflect.TypeFor[settings.IgmpSnooping](),
		reflect.TypeFor[settings.Ips](),
		reflect.TypeFor[settings.IpsSuppression](),
		reflect.TypeFor[settings.Ipsec](),
		reflect.TypeFor[settings.Lcm](),
		reflect.TypeFor[settings.Locale](),
		reflect.TypeFor[settings.MagicSiteToSiteVpn](),
		reflect.TypeFor[settings.Mdns](),
		reflect.TypeFor[settings.Mgmt](),
		reflect.TypeFor[settings.Netflow](),
		reflect.TypeFor[settings.NetworkOptimization](),
		reflect.TypeFor[settings.Ntp](),
		reflect.TypeFor[settings.Porta](),
		reflect.TypeFor[settings.ProviderCapabilities](),
		reflect.TypeFor[settings.RadioAi](),
		reflect.TypeFor[settings.Radius](),
		reflect.TypeFor[settings.Rsyslogd](),
		reflect.TypeFor[settings.Snmp](),
		reflect.TypeFor[settings.SslInspection](),
		reflect.TypeFor[settings.SuperApplicationDegradation](),
		reflect.TypeFor[settings.SuperCloudaccess](),
		reflect.TypeFor[settings.SuperEvents](),
		reflect.TypeFor[settings.SuperFwupdate](),
		reflect.TypeFor[settings.SuperIdentity](),
		reflect.TypeFor[settings.SuperMail](),
		reflect.TypeFor[settings.SuperMgmt](),
		reflect.TypeFor[settings.SuperSdn](),
		reflect.TypeFor[settings.SuperSmtp](),
		reflect.TypeFor[settings.Teleport](),
		reflect.TypeFor[settings.TestAndCommit](),
		reflect.TypeFor[settings.TrafficFlow](),
		reflect.TypeFor[settings.Usg](),
		reflect.TypeFor[settings.UsgGeo](),
		reflect.TypeFor[settings.Usw](),
	} {
		walk(typ)
	}

	for _, dir := range []string{".", "settings"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.generated.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "UnmarshalJSON" {
					continue
				}
				decoded := fn.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
				if !slices.ContainsFunc(out, func(typ reflect.Type) bool {
					return typ.Name() == decoded && (dir == ".") == (typ.PkgPath() == reflect.TypeFor[WLAN]().PkgPath())
				}) {
					t.Errorf("readTypes does not reach %s in %s", decoded, name)
				}
			}
		}
	}
	return out
}

// wireName is a field's JSON name, "" for one that is not encoded.
func wireName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

func decodeInto(t *testing.T, typ reflect.Type, body string) reflect.Value {
	t.Helper()
	v := reflect.New(typ)
	if err := json.Unmarshal([]byte(body), v.Interface()); err != nil {
		t.Fatalf("%s: decode %s: %v", typ, body, err)
	}
	return v.Elem()
}

// A list the controller did not report is nil, and one it reported empty is not.
func TestAbsentListDecodesToNil(t *testing.T) {
	checked := 0
	for _, typ := range readTypes(t) {
		absent := decodeInto(t, typ, `{}`)
		for f := range typ.Fields() {
			if f.Type.Kind() != reflect.Slice || wireName(f) == "" {
				continue
			}
			checked++
			if !absent.FieldByIndex(f.Index).IsNil() {
				t.Errorf("%s.%s: an absent key decodes to an empty list", typ, f.Name)
			}
			if decodeInto(t, typ, `{"`+wireName(f)+`":[]}`).FieldByIndex(f.Index).IsNil() {
				t.Errorf("%s.%s: an empty list decodes to nil", typ, f.Name)
			}
		}
	}
	if checked < 100 {
		t.Fatalf("checked %d lists", checked)
	}
}

// scalar is the type behind a scalar field and whether the field points at it,
// or nil for a field that is not one.
func scalar(f reflect.StructField) (typ reflect.Type, pointer bool) {
	typ = f.Type
	if pointer = typ.Kind() == reflect.Pointer; pointer {
		typ = typ.Elem()
	}
	switch typ.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int64, reflect.Float64:
		return typ, pointer
	}
	return nil, false
}

// A field the controller did not report is nil. One it reported as false, 0 or
// "" is a pointer to that.
func TestAbsentScalarDecodesToNil(t *testing.T) {
	values := map[string]bool{
		"Network.Enabled": true, "ClientInfo.Id": true, "NetworkMembersGroup.ID": true,
	}
	envelope := []string{"_id", "id", "site_id", "attr_hidden", "attr_hidden_id", "attr_no_delete", "attr_no_edit", "key"}
	checked := 0
	for _, typ := range readTypes(t) {
		if typ == reflect.TypeFor[settings.BaseSetting]() {
			continue
		}
		absent := decodeInto(t, typ, `{}`)
		for f := range typ.Fields() {
			scalarType, pointer := scalar(f)
			wire := wireName(f)
			if scalarType == nil || wire == "" {
				continue
			}
			if !pointer {
				if !slices.Contains(envelope, wire) && !values[typ.Name()+"."+f.Name] {
					t.Errorf("%s.%s is a plain %s, which cannot say it was not reported", typ, f.Name, scalarType)
				}
				continue
			}
			checked++
			if !absent.FieldByIndex(f.Index).IsNil() {
				t.Errorf("%s.%s: an absent key does not decode to nil", typ, f.Name)
			}
			zero := map[reflect.Kind]string{reflect.String: `""`, reflect.Bool: "false"}[scalarType.Kind()]
			if zero == "" {
				zero = "0"
			}
			got := decodeInto(t, typ, `{"`+wire+`":`+zero+`}`).FieldByIndex(f.Index)
			if got.IsNil() || !got.Elem().IsZero() {
				t.Errorf("%s.%s: %s decodes to %v, want a pointer to it", typ, f.Name, zero, got)
			}
		}
	}
	if checked < 1500 {
		t.Fatalf("checked %d scalars", checked)
	}
}

// Every number field takes the number quoted, reads "" as 0, and leaves a word
// it cannot hold as not reported.
func TestNumbersDecodeTolerantly(t *testing.T) {
	// These have only ever taken a JSON number, or read "" as not reported.
	except := map[string]bool{
		"Client.LastSeen": true, "DeviceLastConnection.LastSeen": true, "DeviceRadioTable.Ht": true,
		"DevicePortTable.BytesR": true, "DevicePortTable.RxBytesR": true, "DevicePortTable.TxBytesR": true,
		"Network.IPSecEspLifetime": true, "Network.IPSecIkeLifetime": true,
		"ProviderCapabilities.Download": true, "ProviderCapabilities.Upload": true,
	}
	checked := 0
	for _, typ := range readTypes(t) {
		for f := range typ.Fields() {
			scalarType, pointer := scalar(f)
			wire := wireName(f)
			if scalarType == nil || wire == "" || !pointer || except[typ.Name()+"."+f.Name] ||
				scalarType != reflect.TypeFor[int64]() && scalarType != reflect.TypeFor[float64]() {
				continue
			}
			checked++
			for body, want := range map[string]any{`7`: 7, `"7"`: 7, `""`: 0, `"auto"`: nil} {
				got := reflect.New(typ)
				if err := json.Unmarshal([]byte(`{"`+wire+`":`+body+`}`), got.Interface()); err != nil {
					t.Errorf("%s.%s: %s: %v", typ, f.Name, body, err)
					continue
				}
				field := got.Elem().FieldByIndex(f.Index)
				if want == nil {
					if !field.IsNil() {
						t.Errorf("%s.%s: %s decodes to %v, want nil", typ, f.Name, body, field.Elem())
					}
					continue
				}
				if field.IsNil() || !field.Elem().Equal(reflect.ValueOf(want).Convert(scalarType)) {
					t.Errorf("%s.%s: %s decodes to %v, want %v", typ, f.Name, body, field, want)
				}
			}
		}
	}
	if checked < 100 {
		t.Fatalf("checked %d numbers", checked)
	}
}

// Decoding tells an unset scalar from its zero and a whole-object write does
// not: a field without omitempty goes out as its zero either way.
func TestUnsetScalarsWithoutOmitemptySendTheirZero(t *testing.T) {
	checked := 0
	for _, typ := range readTypes(t) {
		if typ == reflect.TypeFor[Network]() {
			continue // it has its own corpus
		}
		unset := reflect.New(typ)
		zeros := reflect.New(typ)
		want := map[string]string{}
		for f := range typ.Fields() {
			scalarType, pointer := scalar(f)
			if scalarType == nil || !pointer || wireName(f) == "" || strings.Contains(f.Tag.Get("json"), ",omitempty") {
				continue
			}
			checked++
			zeros.Elem().FieldByIndex(f.Index).Set(reflect.New(scalarType))
			zero, err := json.Marshal(reflect.Zero(scalarType).Interface())
			if err != nil {
				t.Fatal(err)
			}
			want[wireName(f)] = string(zero)
		}
		for _, v := range []reflect.Value{unset, zeros} {
			raw, err := json.Marshal(v.Interface())
			if err != nil {
				t.Fatalf("%s: %v", typ, err)
			}
			got := decodeObject(t, raw)
			for wire, zero := range want {
				if string(got[wire]) != zero {
					t.Errorf("%s: %s encodes as %q, want %q", typ, wire, got[wire], zero)
				}
			}
		}
	}
	if checked < 400 {
		t.Fatalf("checked %d scalars", checked)
	}
}

// A create sends what it sent when these fields were plain values: false for
// every unset toggle the controller has always been told about.
func TestCreateWLANWithANameAndPassphrase(t *testing.T) {
	srv, seen := maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[{"_id":"w1"}]}`)
	c := maskedUpdateClient(t, srv)
	in := &WLAN{Name: new("guest"), Passphrase: new("not-a-real-key")}
	if _, err := c.CreateWLAN(t.Context(), "default", in); err != nil {
		t.Fatal(err)
	}
	if in.Enabled != nil {
		t.Error("the create filled in the caller's struct")
	}
	w := expectOneWrite(t, *seen, http.MethodPost, "/proxy/network/api/s/default/rest/wlanconf")
	wantWrite(t, w, `{
		"advertise_device_name_in_beacon":false, "auth_cache":false, "b_supported":false,
		"bc_filter_enabled":false, "bss_transition":false, "country_beacon":false, "dpi_enabled":false,
		"dpigroup_id":"", "element_adopt":false, "enabled":false, "enhanced_iot":false,
		"fast_roaming_enabled":false, "hide_ssid":false, "hotspot2conf_enabled":false, "iapp_enabled":false,
		"iot_channel_lock":false, "iot_dtim_lock":false, "is_guest":false, "l2_isolation":false,
		"mac_filter_enabled":false, "minrate_na_advertising_rates":false, "minrate_na_enabled":false,
		"minrate_ng_advertising_rates":false, "minrate_ng_enabled":false, "mlo_enabled":false,
		"mcastenhance_enabled":false, "name":"guest", "name_combine_enabled":false, "no2ghz_oui":false,
		"optimize_iot_wifi_connectivity":false, "p2p":false, "p2p_cross_connect":false,
		"x_passphrase":"not-a-real-key", "private_preshared_keys_enabled":false, "proxy_arp":false, "radius_das_enabled":false,
		"radius_mac_auth_enabled":false, "radius_macacl_empty_password":false,
		"roaming_assistant_6e_enabled":false, "roaming_assistant_na_enabled":false, "rrm_enabled":false,
		"sae_psk_vlan_required":false, "schedule_enabled":false, "schedule_reversed":false,
		"tdls_prohibit":false, "uapsd_enabled":false, "vlan_enabled":false, "wpa3_enhanced_192":false,
		"wpa3_fast_roaming":false, "wpa3_support":false, "wpa3_transition":false
	}`)
}
