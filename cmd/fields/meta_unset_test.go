package main

import (
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/fields"
)

func TestMetaUnset(t *testing.T) {
	r := &metaResource{name: "DpiApp", collection: "dpiapp", fields: []*metaField{
		// In wire order, as lookups search them.
		{wire: "apps"},
		{wire: "code", typ: "int64"},
		{wire: "cost", typ: "int64", clearable: true},
		{wire: "dns"},
		{wire: "ftp"},
		{wire: "ntp", clearable: true},
		{wire: "qos", typ: "int64"},
		{wire: "sip"},
		{wire: "tftp", clearable: true},
	}}
	b := &metaBuilder{resources: []*metaResource{r}, releases: 1}
	err := b.addRelease(0, releaseBehavior{Measured: behavior.Artifact{
		// An Empty entry that wrote "" to a number gives way to the zero write.
		Empty: map[string]map[string]behavior.EmptySemantics{
			"dpiapp": {
				"qos":  {Empty: "EMPTY-REJECTED", Omit: "OMIT-KEEPS", Wrote: `""`},
				"code": {Empty: "EMPTY-CLEARS", Omit: "OMIT-KEEPS", Wrote: `""`},
			},
		},
		Unset: map[string]map[string]behavior.EmptySemantics{"dpiapp": {
			"apps": {Empty: "EMPTY-IGNORED", Omit: "OMIT-KEEPS", Null: "NULL-CLEARS"},
			"qos":  {Empty: "EMPTY-CLEARS (stored 0)", Omit: "OMIT-KEEPS", Null: "NULL-REJECTED (400 x)"},
			"cost": {Empty: "EMPTY-CLEARS", Omit: "OMIT-KEEPS", Null: "NULL-KEEPS", Wrote: `VARIES (a: ""; b: 0)`},
			"dns":  {Empty: "EMPTY-VARIES (a; b)", Omit: "OMIT-KEEPS", Null: "NULL-KEEPS"},
			"ntp":  {Empty: "EMPTY-VARIES (a; b)", Omit: "OMIT-KEEPS", Null: "NULL-KEEPS"},
			"sip":  {Empty: "EMPTY-IGNORED", Omit: "OMIT-KEEPS", Null: "NULL-KEEPS"},
			"ftp":  {Empty: "EMPTY-IGNORED", Omit: "OMIT-KEEPS"},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*metaField{}
	for _, f := range r.fields {
		got[f.wire] = f
	}
	for wire, want := range map[string]string{
		"apps": "ClearWithNull", "code": "ClearWithEmpty", "qos": "ClearWithZero", "cost": "", "dns": "", "ntp": "", "tftp": "ClearWithEmpty",
		"sip": "ClearNotPossible", "ftp": "",
	} {
		if s := got[wire].clearStrategy(); s != want {
			t.Errorf("%s: clear strategy %q, want %q", wire, s, want)
		}
	}
	if f := got["qos"].facts[0]; f.empty != "EMPTY-CLEARS" || f.null != "NULL-REJECTED" {
		t.Errorf("verdicts carry detail into meta: %q %q", f.empty, f.null)
	}
}

// A sweep that found no branch storing a field, and a mode that owns nothing,
// are results: dropping either would read as "not measured".
func TestMetaKeepsMeasuredNothing(t *testing.T) {
	r := &metaResource{name: "Thing", fields: []*metaField{{wire: "mode"}, {wire: "vlan"}}}
	b := &metaBuilder{resources: []*metaResource{r}, releases: 1}
	err := b.addRelease(0, releaseBehavior{Measured: behavior.Artifact{Writes: map[string]behavior.WriteContract{
		"Thing": {Branches: []string{"purpose=guest"}, AppliesWhen: map[string][]string{"vlan": {}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	withPreferences(t, map[string]map[string]fields.Preference{"Thing": {"mode": {}}}, func() {
		_, err = b.addOwnership()
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.fields[0].facts[0].body(), ", Owns: []string{}"; got != want {
		t.Errorf("mode = %q, want %q", got, want)
	}
	if got, want := r.fields[1].facts[0].body(), ", Swept: true"; got != want {
		t.Errorf("vlan = %q, want %q", got, want)
	}

	// Ownership left behind by a resource that is gone fails the run.
	withPreferences(t, map[string]map[string]fields.Preference{"Gone": {"mode": {}}}, func() {
		_, err = b.addOwnership()
	})
	if err == nil {
		t.Error("ownership of a type nothing generates was accepted")
	}
}
