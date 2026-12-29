package meta_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/meta"
	"oddparts.dev/go-unifi/unifi"
)

func encode(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// The create flags must say what the Create types actually send.
func TestCreateFlagsMatchTheCreateEncoders(t *testing.T) {
	fields, _ := meta.Lookup("unifi", "Network")
	flags := map[string]meta.FieldMeta{}
	for _, f := range fields {
		flags[f.Wire] = f
	}
	for _, create := range []any{
		&unifi.LANCreate{}, &unifi.VLANCreate{}, &unifi.WANCreate{},
		&unifi.SiteVPNCreate{}, &unifi.VPNClientCreate{}, &unifi.UserVPNCreate{},
	} {
		name := reflect.TypeOf(create).Elem().Name()
		for wire, value := range encode(t, create) {
			if list, ok := value.([]any); ok && len(list) == 0 && !flags[wire].AlwaysArrayOnCreate {
				t.Errorf("%s sends %s as [] and meta does not say so", name, wire)
			}
		}

		// Every optional string set to "": the ones sent are the clearable slots.
		v := reflect.ValueOf(create).Elem()
		var want []string
		for i := range v.NumField() {
			if v.Field(i).Type() != reflect.TypeFor[*string]() {
				continue
			}
			wire, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
			v.Field(i).Set(reflect.ValueOf(new(string)))
			if flags[wire].ClearableSlot {
				want = append(want, wire)
			}
		}
		var got []string
		for wire, value := range encode(t, create) {
			if value == "" {
				got = append(got, wire)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		// Plain strings without omitempty send "" whatever meta says.
		got = slices.DeleteFunc(got, func(wire string) bool {
			f, ok := v.Type().FieldByName(flags[wire].GoName)
			return !ok || f.Type.Kind() == reflect.String
		})
		if !slices.Equal(got, want) {
			t.Errorf("%s sends \"\" for %v, meta marks %v clearable", name, got, want)
		}
	}

	subnet, vlan, v6 := "10.0.0.0/24", int64(5), "dhcpv6"
	computed := map[string]bool{}
	for _, pair := range [][2]any{
		{&unifi.LANCreate{}, &unifi.LANCreate{IPSubnet: &subnet}},
		{&unifi.VLANCreate{}, &unifi.VLANCreate{VLAN: &vlan}},
		{&unifi.WANCreate{}, &unifi.WANCreate{WANTypeV6: &v6}},
	} {
		bare, set := encode(t, pair[0]), encode(t, pair[1])
		for wire, value := range set {
			given := wire == "ip_subnet" || wire == "vlan" || wire == "wan_type_v6"
			if !given && !reflect.DeepEqual(bare[wire], value) {
				computed[wire] = true
			}
		}
		// Sent although the caller set nothing.
		for _, wire := range []string{"purpose", "networkgroup"} {
			if s, ok := bare[wire].(string); ok && s != "" {
				computed[wire] = true
			}
		}
	}
	for wire := range computed {
		if !flags[wire].CreateDefault {
			t.Errorf("a create computes %s and meta does not say so", wire)
		}
	}
	for wire, f := range flags {
		if f.CreateDefault && !computed[wire] {
			t.Errorf("meta says a create computes %s; none did", wire)
		}
	}
}
