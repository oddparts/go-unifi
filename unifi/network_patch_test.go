package unifi

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// createFromNetwork is the Create type n's purpose takes, holding the same
// values.
func createFromNetwork(t *testing.T, n *Network) any {
	t.Helper()
	var out any
	switch *n.Purpose {
	case PurposeCorporate, PurposeGuest:
		out = &LANCreate{Purpose: *n.Purpose}
	case PurposeVLANOnly:
		out = &VLANCreate{}
	case PurposeWAN:
		out = &WANCreate{}
	case PurposeSiteVPN:
		out = &SiteVPNCreate{}
	case PurposeVPNClient:
		out = &VPNClientCreate{}
	case PurposeUserVPN:
		out = &UserVPNCreate{}
	default:
		t.Fatalf("no create type for purpose %q", *n.Purpose)
	}
	dst, src := reflect.ValueOf(out).Elem(), reflect.ValueOf(n).Elem()
	for f, v := range dst.Fields() {
		if f.Name != "Purpose" {
			from := src.FieldByName(f.Name)
			if from.Kind() == reflect.Pointer && v.Kind() != reflect.Pointer {
				from = reflect.Indirect(from)
			}
			if from.IsValid() {
				v.Set(from)
			}
		}
	}
	return out
}

// Every create in the encoder's golden corpus is what its Create type sends,
// less the envelope, which the types do not carry.
func TestNetworkCreateMatchesEncoderCorpus(t *testing.T) {
	raw, err := os.ReadFile(networkEncodeCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	golden := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		name, out, _ := strings.Cut(line, "\t")
		golden[name] = out
	}

	inputs := map[string]*Network{}
	vlan, zero := int64(7), int64(0)
	for _, purpose := range NetworkPurposes {
		inputs[purpose+"/zero"] = &Network{Purpose: new(purpose)}
		dense := denseCorpusNetwork(purpose)
		dense.ID, dense.DHCPDStart, dense.DHCPDStop = "", nil, nil
		inputs[purpose+"/dense-create"] = dense
		inputs[purpose+"/empty-pointers"] = newPointerStringNetwork(purpose, "")
		inputs[purpose+"/sentinel-pointers"] = newPointerStringNetwork(purpose, "sentinel")
		inputs[purpose+"/subnet-create"] = &Network{Purpose: new(purpose), IPSubnet: strPtr("192.168.7.0/24")}
		inputs[purpose+"/subnet-create-explicit-range"] = &Network{
			Purpose:    new(purpose),
			IPSubnet:   strPtr("192.168.7.0/24"),
			DHCPDStart: strPtr("192.168.7.10"),
			DHCPDStop:  strPtr("192.168.7.20"),
		}
		inputs[purpose+"/subnet-create-slash29"] = &Network{Purpose: new(purpose), IPSubnet: strPtr("10.9.9.0/29")}
		inputs[purpose+"/subnet-create-slash30"] = &Network{Purpose: new(purpose), IPSubnet: strPtr("10.9.9.0/30")}
	}
	inputs["vlan-only/vlan-id-without-flag"] = &Network{Purpose: new(PurposeVLANOnly), VLAN: &vlan}
	inputs["vlan-only/vlan-id-with-flag"] = &Network{Purpose: new(PurposeVLANOnly), VLAN: &vlan, VLANEnabled: new(true)}
	inputs["vlan-only/vlan-zero"] = &Network{Purpose: new(PurposeVLANOnly), VLAN: &zero}
	inputs["corporate/vlan-id-without-flag"] = &Network{Purpose: new(PurposeCorporate), VLAN: &vlan}
	inputs["corporate/dhcpguard"] = &Network{Purpose: new(PurposeCorporate), DHCPguardEnabled: new(true), DHCPDIP1: new("10.0.0.5")}
	inputs["wan/wan-type-v6-empty"] = &Network{Purpose: new(PurposeWAN), WANTypeV6: strPtr("")}
	inputs["wan/wan-type-v6-disabled"] = &Network{Purpose: new(PurposeWAN), WANTypeV6: strPtr("disabled")}
	inputs["wan/wan-type-v6-dhcpv6"] = &Network{Purpose: new(PurposeWAN), WANTypeV6: strPtr("dhcpv6")}
	inputs["site-vpn/subnets"] = &Network{
		Purpose:           new(PurposeSiteVPN),
		RemoteVPNSubnets:  []string{"10.1.0.0/24", "10.2.0.0/24"},
		RemoteSiteSubnets: []string{},
	}

	// The updates are the only corpus cases with no create counterpart.
	for name := range golden {
		if _, ok := inputs[name]; !ok && !strings.HasSuffix(name, "-update") {
			t.Errorf("corpus case %q has no create here", name)
		}
	}
	for name, n := range inputs {
		t.Run(name, func(t *testing.T) {
			today := decodeObject(t, []byte(golden[name]))
			maps.DeleteFunc(today, func(k string, _ json.RawMessage) bool {
				return k == "_id" || k == "site_id" || strings.HasPrefix(k, "attr_")
			})
			want, err := json.Marshal(today)
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(createFromNetwork(t, n))
			if err != nil {
				t.Fatal(err)
			}
			wantWrite(t, recordedWrite{Body: got}, string(want))
		})
	}
}

func TestLANCreatePurpose(t *testing.T) {
	got, err := json.Marshal(LANCreate{})
	if err != nil {
		t.Fatal(err)
	}
	if p := string(decodeObject(t, got)["purpose"]); p != `"corporate"` {
		t.Errorf("default purpose = %s", p)
	}
	if _, err := json.Marshal(LANCreate{Purpose: PurposeWAN}); err == nil {
		t.Error("a WAN purpose was encoded with the LAN fields")
	}
}

const networkPath = "/proxy/network/api/s/default/rest/networkconf"

func TestCreateNetworkByPurpose(t *testing.T) {
	srv, seen := maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[{"_id":"id1"}]}`)
	c := maskedUpdateClient(t, srv)

	n, err := c.CreateNetworkVLAN(t.Context(), "default", &VLANCreate{Name: new("iot"), VLAN: new(int64(7))})
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != "id1" || len(*seen) != 1 || (*seen)[0].Method != "POST" || (*seen)[0].Path != networkPath {
		t.Fatalf("got %q from %+v", n.ID, *seen)
	}
}

func TestPatchNetwork(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch func(context.Context, *ApiClient) (*Network, error)
		want  string // "" for no write
	}{
		{"unset", lanPatch(&LANPatch{}), ""},
		{"a set field alone", lanPatch(&LANPatch{Name: Set("x")}), `{"name":"x"}`},
		{
			"purpose", lanPatch(&LANPatch{Purpose: Set(PurposeVLANOnly), VLAN: Set(int64(7))}),
			`{"purpose":"vlan-only","vlan":7}`,
		},
		{"empty clearable", lanPatch(&LANPatch{DomainName: Set("")}), `{"domain_name":""}`},
		{"null clearable", lanPatch(&LANPatch{DomainName: Null[string]()}), `{"domain_name":null}`},
		{"no DHCP range from a subnet", lanPatch(&LANPatch{IPSubnet: Set("10.0.0.1/24")}), `{"ip_subnet":"10.0.0.1/24"}`},
		{
			"no vlan_enabled from an id",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkVLAN(ctx, "default", "id1", &VLANPatch{VLAN: Set(int64(7))})
			},
			`{"vlan":7}`,
		},
		{
			"no ipv6_enabled from wan_type_v6",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkWAN(ctx, "default", "id1", &WANPatch{WANTypeV6: Set("dhcpv6")})
			},
			`{"wan_type_v6":"dhcpv6"}`,
		},
		{
			"the SLA profile a WAN uses",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkWAN(ctx, "default", "id1", &WANPatch{WANSla: Set("sla1")})
			},
			`{"wan_sla":"sla1"}`,
		},
		{
			"nil lists are empty",
			lanPatch(&LANPatch{
				IPAliases:              SetSlice[string](nil),
				IPV6Aliases:            SetSlice[string](nil),
				NATOutboundIPAddresses: SetSlice[NetworkNATOutboundIPAddresses](nil),
				DHCPRelayServers:       SetSlice[string](nil),
			}),
			`{"dhcp_relay_servers":[],"ip_aliases":[],"ipv6_aliases":[],"nat_outbound_ip_addresses":[]}`,
		},
		{
			"nil WAN lists are empty",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkWAN(ctx, "default", "id1", &WANPatch{
					WANIPAliases:   SetSlice[string](nil),
					WANDHCPOptions: SetSlice[NetworkWANDHCPOptions](nil),
				})
			},
			`{"wan_dhcp_options":[],"wan_ip_aliases":[]}`,
		},
		{
			"nil site VPN lists are empty",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkSiteVPN(ctx, "default", "id1", &SiteVPNPatch{
					RemoteVPNSubnets:  SetSlice[string](nil),
					RemoteSiteSubnets: SetSlice[string](nil),
				})
			},
			`{"remote_site_subnets":[],"remote_vpn_subnets":[]}`,
		},
		{
			"VPN client",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkVPNClient(ctx, "default", "id1", &VPNClientPatch{Enabled: Set(false)})
			},
			`{"enabled":false}`,
		},
		{
			"user VPN",
			func(ctx context.Context, c *ApiClient) (*Network, error) {
				return c.PatchNetworkUserVPN(ctx, "default", "id1", &UserVPNPatch{Enabled: Set(false)})
			},
			`{"enabled":false}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := maskedUpdateServer(t, map[string]string{
				networkPath + "/id1": `{"meta":{"rc":"ok"},"data":[{"_id":"id1"}]}`,
			}, `{"meta":{"rc":"ok"},"data":[{"_id":"id1"}]}`)
			n, err := tc.patch(t.Context(), maskedUpdateClient(t, srv))
			if err != nil {
				t.Fatal(err)
			}
			if n.ID != "id1" {
				t.Errorf("returned %q", n.ID)
			}
			if tc.want == "" {
				if len(*seen) != 0 {
					t.Errorf("wrote %+v", *seen)
				}
				return
			}
			if len(*seen) != 1 || (*seen)[0].Method != "PUT" || (*seen)[0].Path != networkPath+"/id1" {
				t.Fatalf("writes = %+v", *seen)
			}
			wantWrite(t, (*seen)[0], tc.want)
		})
	}
}

func lanPatch(p *LANPatch) func(context.Context, *ApiClient) (*Network, error) {
	return func(ctx context.Context, c *ApiClient) (*Network, error) {
		return c.PatchNetworkLAN(ctx, "default", "id1", p)
	}
}

// One LAN patch can carry every field of the purpose it moves a network to.
func TestLANPatchHoldsTheVLANFields(t *testing.T) {
	for f := range reflect.TypeFor[VLANPatch]().Fields() {
		if p, ok := reflect.TypeFor[LANPatch]().FieldByName(f.Name); !ok || p.Type != f.Type || p.Tag != f.Tag {
			t.Errorf("LANPatch does not hold VLANPatch.%s", f.Name)
		}
	}
}

// A Patch holds its Create's fields, in the same Go types.
func TestNetworkPatchFieldsMatchCreate(t *testing.T) {
	for _, tc := range []struct {
		create, patch reflect.Type
		patchOnly     []string // computed or chosen on create
	}{
		{reflect.TypeFor[LANCreate](), reflect.TypeFor[LANPatch](), []string{"Purpose"}},
		{reflect.TypeFor[VLANCreate](), reflect.TypeFor[VLANPatch](), nil},
		{reflect.TypeFor[WANCreate](), reflect.TypeFor[WANPatch](), []string{"IPV6Enabled"}},
		{reflect.TypeFor[SiteVPNCreate](), reflect.TypeFor[SiteVPNPatch](), nil},
		{reflect.TypeFor[VPNClientCreate](), reflect.TypeFor[VPNClientPatch](), nil},
		{reflect.TypeFor[UserVPNCreate](), reflect.TypeFor[UserVPNPatch](), nil},
	} {
		t.Run(tc.patch.Name(), func(t *testing.T) {
			want := slices.Clone(tc.patchOnly)
			for f := range tc.create.Fields() {
				if f.Tag.Get("json") == "-" { // chooses between purposes
					continue
				}
				want = append(want, f.Name)
				p, ok := tc.patch.FieldByName(f.Name)
				if !ok {
					t.Errorf("the patch has no %s", f.Name)
					continue
				}
				wire, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if p.Tag.Get("json") != wire+",omitzero" {
					t.Errorf("%s is tagged %q on the patch", f.Name, p.Tag)
				}
				get, _ := p.Type.MethodByName("Get")
				created := f.Type
				if created.Kind() == reflect.Pointer {
					created = created.Elem()
				}
				if get.Type.Out(0) != created {
					t.Errorf("%s holds %s, create has %s", f.Name, get.Type.Out(0), f.Type)
				}
			}
			var got []string
			for f := range tc.patch.Fields() {
				got = append(got, f.Name)
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("patch fields %q\nwant %q", got, want)
			}
		})
	}
}

type onePackage struct {
	pkg  *gotypes.Package
	deps gotypes.Importer
}

func (o onePackage) Import(path string) (*gotypes.Package, error) {
	if path == o.pkg.Path() {
		return o.pkg, nil
	}
	return o.deps.Import(path)
}

// A field of one purpose is not on another's types, so the compiler refuses it.
func TestNetworkCrossPurposeWritesDoNotCompile(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	deps := importer.ForCompiler(fset, "source", nil)
	const path = "oddparts.dev/go-unifi/unifi"
	pkg, err := (&gotypes.Config{Importer: deps}).Check(path, fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	check := func(expr string) error {
		f, err := parser.ParseFile(fset, "probe.go", "package probe\nimport . \""+path+"\"\nvar _ = "+expr, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = (&gotypes.Config{Importer: onePackage{pkg, deps}}).Check("probe", fset, []*ast.File{f}, nil)
		return err
	}

	if err := check(`LANPatch{DHCPDStart: Set("a")}`); err != nil {
		t.Fatalf("control snippet must type-check: %v", err)
	}
	for expr, want := range map[string]string{
		`WANPatch{DHCPDStart: Set("a")}`:         "unknown field DHCPDStart",
		`LANPatch{WANType: Set("dhcp")}`:         "unknown field WANType",
		`VLANCreate{IPSubnet: nil}`:              "unknown field IPSubnet",
		`VPNClientCreate{WANType: nil}`:          "unknown field WANType",
		`WANPatch{VLAN: Set[int64](2)}`:          "unknown field VLAN",
		`func(p LANPatch) WANPatch { return p }`: "cannot use",
	} {
		if err := check(expr); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", expr, err, want)
		}
	}
}
