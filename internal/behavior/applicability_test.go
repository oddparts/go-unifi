package behavior

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func flag(v bool) *bool { return &v }

var (
	stored   = FieldApplicability{Stored: true}
	stripped = FieldApplicability{}
	refused  = FieldApplicability{Refused: true}
)

// sweepOf builds the sweep a probe owning owned would hand over for the
// outcomes it recorded: Measured follows from the outcomes, as the probe
// fills both from one try.
func sweepOf(owned []string, outcomes map[string]map[string]string) ApplicabilitySweep {
	s := ApplicabilitySweep{
		Owned:    owned,
		Measured: map[string]map[string]FieldApplicability{},
		Outcomes: outcomes,
	}
	for b, byField := range outcomes {
		s.Measured[b] = map[string]FieldApplicability{}
		for f, o := range byField {
			switch {
			case strings.HasSuffix(f, InvalidSuffix), strings.HasPrefix(o, outcomeUnmeasuredPrefix):
			case o == OutcomeStored:
				s.Measured[b][f] = stored
			case o == OutcomeStripped:
				s.Measured[b][f] = stripped
			default:
				s.Measured[b][f] = refused
			}
		}
	}
	return s
}

var refusal = OutcomeRefused(400, "api.err.Invalid", "probe", false)

// TestMergeApplicabilityFirstSweep checks what one sweep records into an
// empty contract: a branch lists a field it stored or that its base body
// sent, one stored nowhere gets an empty list, and one every branch refused
// is left out.
func TestMergeApplicabilityFirstSweep(t *testing.T) {
	got := MergeApplicability(WriteContract{}, sweepOf([]string{"k=a", "k=b", "k=c"}, map[string]map[string]string{
		"k=a": {
			"kept": OutcomeStored, "dropped": OutcomeStripped, "refused": refusal,
			"partial": OutcomeStored, "split": refusal, "base": OutcomeStored,
		},
		"k=b": {
			"kept": OutcomeStored, "dropped": OutcomeStripped, "refused": refusal,
			"partial": OutcomeUnmeasured("no value"), "split": OutcomeStored,
		},
	}))
	want := map[string][]string{
		"kept":    {"k=a", "k=b"},
		"dropped": {},
		"partial": {"k=a"},
		"split":   {"k=b"},
		"base":    {"k=a", "k=b"},
	}
	if !slices.Equal(got.Branches, []string{"k=a", "k=b"}) {
		t.Errorf("branches = %v, want the two measured ones", got.Branches)
	}
	if !reflect.DeepEqual(got.AppliesWhen, want) {
		t.Errorf("applies_when = %v, want %v", got.AppliesWhen, want)
	}
	if !slices.Equal(got.RefusedEverywhere, []string{"refused"}) {
		t.Errorf("refused_everywhere = %v, want [refused]", got.RefusedEverywhere)
	}
}

// TestMergeApplicabilityKeepsOtherProbesBranches checks two probes that
// split a resource's branches: the second keeps the first's branches, and
// each field's list is drawn from both probes' outcomes.
func TestMergeApplicabilityKeepsOtherProbesBranches(t *testing.T) {
	firstSweep := sweepOf([]string{"k=a"}, map[string]map[string]string{
		"k=a": {"x": OutcomeStored, "y": OutcomeStripped, "z": OutcomeUnmeasured("no value")},
	})
	first := MergeApplicability(WriteContract{}, firstSweep)
	second := MergeApplicability(first, sweepOf([]string{"k=b"}, map[string]map[string]string{
		"k=b": {"x": OutcomeStripped, "y": OutcomeStored, "z": OutcomeStored},
	}))
	want := map[string][]string{"x": {"k=a"}, "y": {"k=b"}, "z": {"k=b"}}
	if !slices.Equal(second.Branches, []string{"k=a", "k=b"}) || !reflect.DeepEqual(second.AppliesWhen, want) {
		t.Errorf("got branches %v applies_when %v, want both branches and %v", second.Branches, second.AppliesWhen, want)
	}
	if drift := ApplicabilityDrift(second, firstSweep); len(drift) != 0 {
		t.Errorf("re-measuring the first probe's branch unchanged reports drift: %v", drift)
	}

	// The first probe's branch stops creating: it leaves the artifact, and
	// so does everything only it backed.
	gone := MergeApplicability(second, ApplicabilitySweep{Owned: []string{"k=a"}})
	if want := map[string][]string{"x": {}, "y": {"k=b"}, "z": {"k=b"}}; !slices.Equal(gone.Branches, []string{"k=b"}) ||
		!reflect.DeepEqual(gone.AppliesWhen, want) {
		t.Errorf("after k=a went unmeasured: branches %v applies_when %v, want k=b and %v",
			gone.Branches, gone.AppliesWhen, want)
	}
}

// TestMergeApplicabilityBaseBody checks a branch lists the fields its base
// body sent, which have no entry in Measured.
func TestMergeApplicabilityBaseBody(t *testing.T) {
	first := sweepOf([]string{"k=client"}, map[string]map[string]string{
		"k=client": {"mtu": OutcomeStripped},
	})
	first.Bodies = map[string][]string{"k=client": {"k", "peer_ip"}}
	second := sweepOf([]string{"k=lan"}, map[string]map[string]string{
		"k=lan": {"peer_ip": OutcomeStripped, "mtu": OutcomeStored},
	})
	second.Bodies = map[string][]string{"k=lan": {"k"}}
	want := map[string][]string{"peer_ip": {"k=client"}, "mtu": {"k=lan"}}
	for order, got := range map[string]WriteContract{
		"client then lan": MergeApplicability(MergeApplicability(WriteContract{}, first), second),
		"lan then client": MergeApplicability(MergeApplicability(WriteContract{}, second), first),
	} {
		if !reflect.DeepEqual(got.AppliesWhen, want) {
			t.Errorf("%s: applies_when = %v, want %v", order, got.AppliesWhen, want)
		}
	}
}

// TestUnexplainedGapsNeedARecordedBody checks the gap rule for a sweep with
// recorded bodies: a field missing from Measured and Outcomes on a branch
// whose body did not send it is named.
func TestUnexplainedGapsNeedARecordedBody(t *testing.T) {
	s := sweepOf([]string{"k=client", "k=lan"}, map[string]map[string]string{
		"k=client": {"mtu": OutcomeStripped},
		"k=lan":    {"peer_ip": OutcomeStripped, "mtu": OutcomeStored, "dns": OutcomeStored},
	})
	s.Bodies = map[string][]string{
		"k=client": {"k", "peer_ip"},
		"k=lan":    {"k"},
	}
	if gaps := UnexplainedGaps(s); !reflect.DeepEqual(gaps, []string{"k=client: dns"}) {
		t.Errorf("gaps = %v, want [k=client: dns]", gaps)
	}

	s.Bodies = nil
	if gaps := UnexplainedGaps(s); gaps != nil {
		t.Errorf("gaps without bodies = %v, want none", gaps)
	}
}

// TestMergeApplicabilityFlagsDoNotDependOnOrder runs two probes in both
// orders. A field read-only on one branch and writable on the other must
// not be listed, and one read-only on both must, whichever recorded first.
func TestMergeApplicabilityFlagsDoNotDependOnOrder(t *testing.T) {
	sweep := func(branch string, readOnly, inClear bool) ApplicabilitySweep {
		return ApplicabilitySweep{
			Owned: []string{branch},
			Measured: map[string]map[string]FieldApplicability{branch: {
				"f":        {Stored: true, ReadOnly: flag(readOnly)},
				"x_secret": {Stored: true, ReadOnly: flag(false), InClear: flag(inClear)},
			}},
		}
	}
	for _, tc := range []struct {
		name         string
		a, b         ApplicabilitySweep
		readOnly     []string
		secretsClear []string
	}{
		{"disagree", sweep("k=a", true, true), sweep("k=b", false, false), nil, nil},
		{"agree", sweep("k=a", true, true), sweep("k=b", true, true), []string{"f"}, []string{"x_secret"}},
	} {
		ab := MergeApplicability(MergeApplicability(WriteContract{}, tc.a), tc.b)
		ba := MergeApplicability(MergeApplicability(WriteContract{}, tc.b), tc.a)
		for order, got := range map[string]WriteContract{"a then b": ab, "b then a": ba} {
			if !slices.Equal(got.ReadOnly, tc.readOnly) || !slices.Equal(got.SecretInClear, tc.secretsClear) {
				t.Errorf("%s, %s: read_only %v secret_in_clear %v, want %v and %v",
					tc.name, order, got.ReadOnly, got.SecretInClear, tc.readOnly, tc.secretsClear)
			}
		}
	}

	// A stored field whose second write could not be measured is not
	// claimed read-only.
	got := MergeApplicability(WriteContract{}, ApplicabilitySweep{
		Owned:    []string{"k=a"},
		Measured: map[string]map[string]FieldApplicability{"k=a": {"f": stored}},
	})
	if len(got.ReadOnly) != 0 {
		t.Errorf("read_only = %v for a field whose second write was never measured", got.ReadOnly)
	}
}

// TestMergeApplicabilityPerBranchFacts runs two probes that split the
// branches: each replaces only its own branches' ControllerPopulates, a
// measured branch that filled in nothing keeps an empty list, and a branch
// that stops being measured takes its entries with it.
func TestMergeApplicabilityPerBranchFacts(t *testing.T) {
	a := sweepOf([]string{"k=a"}, map[string]map[string]string{
		"k=a": {"x": OutcomeStored, "y": OutcomeUnmeasured("an object"), "z": OutcomeStripped},
	})
	a.Populates = map[string][]string{"k=a": {"mtu", "dhcpd_start"}}
	b := sweepOf([]string{"k=b", "k=c"}, map[string]map[string]string{
		"k=b": {"x": OutcomeStripped, "y": OutcomeUnmeasured("an object"), "z": OutcomeStripped},
	})
	got := MergeApplicability(MergeApplicability(WriteContract{}, a), b)
	wantPop := map[string][]string{"k=a": {"dhcpd_start", "mtu"}, "k=b": {}}
	if !reflect.DeepEqual(got.ControllerPopulates, wantPop) {
		t.Errorf("controller_populates = %#v, want %#v", got.ControllerPopulates, wantPop)
	}
	if drift := ApplicabilityDrift(got, a); len(drift) != 0 {
		t.Errorf("re-measuring k=a unchanged reports drift: %v", drift)
	}
	if drift := ApplicabilityDrift(got, b); len(drift) != 0 {
		t.Errorf("re-measuring k=b unchanged reports drift: %v", drift)
	}

	// The second probe re-runs: k=b now fills in mtu, refuses x and stores
	// z, and k=a, which it does not own, is left as the first probe
	// recorded it.
	b2 := sweepOf([]string{"k=b", "k=c"}, map[string]map[string]string{"k=b": {
		"x": refusal,
		"y": OutcomeUnmeasured("an object"),
		"z": OutcomeStored,
	}})
	b2.Populates = map[string][]string{"k=b": {"mtu"}}
	wantDrift := []string{
		`applies_when z: recorded [], measured ["k=b"]`,
		`controller_populates k=b: recorded [], measured ["mtu"]`,
	}
	if drift := ApplicabilityDrift(got, b2); !slices.Equal(drift, wantDrift) {
		t.Errorf("drift =\n  %q\nwant\n  %q", drift, wantDrift)
	}
	again := MergeApplicability(got, b2)
	if !slices.Equal(again.ControllerPopulates["k=a"], []string{"dhcpd_start", "mtu"}) {
		t.Errorf("k=a changed when another probe recorded: %v", again.ControllerPopulates)
	}

	// k=a stops creating: its branch and populated fields drop.
	gone := ApplicabilitySweep{Owned: []string{"k=a"}}
	wantDrift = []string{
		`branches: recorded ["k=a" "k=b"], measured ["k=b"]`,
		`applies_when x: recorded ["k=a"], measured []`,
		`controller_populates k=a: recorded ["dhcpd_start" "mtu"], now unmeasured`,
	}
	if drift := ApplicabilityDrift(got, gone); !slices.Equal(drift, wantDrift) {
		t.Errorf("drift =\n  %q\nwant\n  %q", drift, wantDrift)
	}
	after := MergeApplicability(got, gone)
	if _, ok := after.ControllerPopulates["k=a"]; ok {
		t.Errorf("controller_populates kept the unmeasured k=a: %v", after.ControllerPopulates)
	}
}

// TestOutcomeRefused checks a refusal quotes a short value, cuts a long one
// short, and never quotes a secret.
func TestOutcomeRefused(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
		sent   any
		secret bool
		want   string
	}{
		{400, "api.err.InvalidPayload", int64(7), false, "refused 400 api.err.InvalidPayload (sent 7)"},
		{400, "api.err.InvalidPayload", []any{"probe"}, false, `refused 400 api.err.InvalidPayload (sent ["probe"])`},
		{500, "", true, false, "refused 500 (sent true)"},
		{
			400, "api.err.X", strings.Repeat("a", 70), false,
			`refused 400 api.err.X (sent "` + strings.Repeat("a", 63) + `...)`,
		},
		{400, "api.err.X", "hunter2", true, "refused 400 api.err.X (sent a 7-character value)"},
	} {
		if got := OutcomeRefused(tc.status, tc.code, tc.sent, tc.secret); got != tc.want {
			t.Errorf("OutcomeRefused(%d, %q, %v, %v) = %q, want %q", tc.status, tc.code, tc.sent, tc.secret, got, tc.want)
		}
	}
}

// TestControllerPopulated checks which fields of a base create count as
// filled in by the controller.
func TestControllerPopulated(t *testing.T) {
	first := map[string]any{
		"_id": "a1", "site_id": "s1", "attr_no_delete": true, "purpose": "corporate", "name": "x",
		"mtu": float64(1500), "dhcpd_start": "192.168.1.6", "igmp_snooping": true,
		"dhcpd_dns_1": "", "enabled_v6": false, "lease": float64(0), "zero": json.Number("0"),
		"dns": []any{}, "opts": map[string]any{}, "unset": nil, "list": []any{"a"},
		"only_first": "y",
	}
	second := maps.Clone(first)
	second["_id"] = "b2"
	delete(second, "only_first")
	got := ControllerPopulated([2]map[string]any{first, second}, map[string]bool{"purpose": true, "name": true})
	if want := []string{"dhcpd_start", "igmp_snooping", "list", "mtu"}; !slices.Equal(got, want) {
		t.Errorf("ControllerPopulated = %q, want %q", got, want)
	}
	if got := ControllerPopulated([2]map[string]any{{"a": ""}, {"a": ""}}, nil); got == nil || len(got) != 0 {
		t.Errorf("ControllerPopulated with nothing filled in = %#v, want an empty list", got)
	}
}

func TestLostBranchesAreTheRecordedOnesThatFailed(t *testing.T) {
	w := WriteContract{Branches: []string{"k=a", "k=b"}}
	s := ApplicabilitySweep{Owned: []string{"k=a", "k=b", "k=new"}, Failed: []string{"k=b", "k=new"}}
	if got := LostBranches(w, s); !reflect.DeepEqual(got, []string{"k=b"}) {
		t.Errorf("lost = %v, want [k=b]", got)
	}
}
