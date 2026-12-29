package unifi

import (
	"encoding/json"
	"reflect"
	"testing"
)

// The region, application, web, MAC and client matches all read back, and a
// patch of one keeps what the client does not model beside it.
func TestFirewallPolicyMatches(t *testing.T) {
	const path = "v2/api/site/default/firewall-policies"
	source := `{"zone_id":"z1","matching_target":"MAC","macs":["00:11:22:33:44:55"],"mac_group_id":"g1",` +
		`"client_macs":["00:11:22:33:44:66"],"unmodelled":9007199254740993}`
	destination := `{"zone_id":"z2","matching_target":"WEB","matching_target_type":"OBJECT","web_group_id":"g2",` +
		`"web_domains":["example.com"],"regions":["US"],"app_ids":[65536],"app_category_ids":[4]}`
	stored := `{"_id":"p1","source":` + source + `,"destination":` + destination + `}`
	srv, seen := maskedUpdateServer(t, map[string]string{"/proxy/network/" + path: "[" + stored + "]"}, `{"_id":"p1"}`)
	c := maskedUpdateClient(t, srv)

	got, err := c.GetFirewallPolicy(t.Context(), "default", "p1")
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []struct {
		got  any
		want string
	}{{got.Source, source}, {got.Destination, destination}} {
		want := reflect.New(reflect.TypeOf(side.got).Elem()).Interface()
		if err := json.Unmarshal([]byte(side.want), want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(side.got, want) {
			t.Errorf("read %+v, want %+v", side.got, want)
		}
	}
	if *got.Source.MACGroupID != "g1" || *got.Destination.WebGroupID != "g2" || got.Destination.AppIDs[0] != 65536 {
		t.Errorf("read %+v %+v", got.Source, got.Destination)
	}

	if _, err := c.PatchFirewallPolicy(t.Context(), "default", "p1", &FirewallPolicyPatch{
		Source: Set(FirewallPolicySourcePatch{MACs: SetSlice([]string{"00:11:22:33:44:77"})}),
	}); err != nil {
		t.Fatal(err)
	}
	wantWrite(t, (*seen)[0], `{"_id":"p1","destination":`+destination+`,"source":{"zone_id":"z1","matching_target":"MAC",`+
		`"macs":["00:11:22:33:44:77"],"mac_group_id":"g1","client_macs":["00:11:22:33:44:66"],"unmodelled":9007199254740993}}`)
}
