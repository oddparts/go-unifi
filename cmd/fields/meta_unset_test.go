package main

import (
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
)

func TestMetaUnset(t *testing.T) {
	r := &metaResource{name: "DpiApp", collection: "dpiapp", fields: []*metaField{
		{wire: "apps"}, {wire: "qos"}, {wire: "dns"},
	}}
	b := &metaBuilder{resources: []*metaResource{r}, releases: 1}
	err := b.addRelease(0, releaseBehavior{Measured: behavior.Artifact{
		// An Empty entry that wrote "" to a number gives way to the zero write.
		Empty: map[string]map[string]behavior.EmptySemantics{
			"dpiapp": {"qos": {Empty: "EMPTY-REJECTED", Omit: "OMIT-KEEPS"}},
		},
		Unset: map[string]map[string]behavior.EmptySemantics{"dpiapp": {
			"apps": {Empty: "EMPTY-IGNORED", Omit: "OMIT-KEEPS", Null: "NULL-CLEARS"},
			"qos":  {Empty: "EMPTY-CLEARS (stored 0)", Omit: "OMIT-KEEPS", Null: "NULL-REJECTED (400 x)"},
			"dns":  {Empty: "EMPTY-VARIES (a; b)", Omit: "OMIT-KEEPS", Null: "NULL-KEEPS"},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*metaField{}
	for _, f := range r.fields {
		got[f.wire] = f
	}
	for wire, want := range map[string]string{"apps": "ClearWithNull", "qos": "ClearWithEmpty", "dns": ""} {
		if s := got[wire].clearStrategy(); s != want {
			t.Errorf("%s: clear strategy %q, want %q", wire, s, want)
		}
	}
	if f := got["qos"].facts[0]; f.empty != "EMPTY-CLEARS" || f.null != "NULL-REJECTED" {
		t.Errorf("verdicts carry detail into meta: %q %q", f.empty, f.null)
	}
}
