package unifi

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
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
