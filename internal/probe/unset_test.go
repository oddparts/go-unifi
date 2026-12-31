package probe

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
)

// mergingStore is a v1 collection: a PUT merges, and write says what it does
// with the one attribute under test.
func mergingStore(seed map[string]any, write func(stored map[string]any, sent any) (int, string)) func() (Instance, error) {
	return func() (Instance, error) {
		stored := maps.Clone(seed)
		return Instance{
			Stored: maps.Clone(seed),
			Put: func(doc map[string]any) (int, string, error) {
				sent, ok := doc["f"]
				if !ok || JSONEqual(sent, seed["f"]) {
					return 200, "", nil
				}
				status, code := write(stored, sent)
				return status, code, nil
			},
			Read:  func() (map[string]any, error) { return stored, nil },
			Close: func() {},
		}, nil
	}
}

func TestMeasureUnset(t *testing.T) {
	cases := []struct {
		name  string
		seed  any
		def   any
		write func(map[string]any, any) (int, string)
		want  behavior.EmptySemantics
	}{
		{
			name: "null refused, zero stored",
			seed: float64(7),
			write: func(m map[string]any, sent any) (int, string) {
				if sent == nil {
					return 400, "api.err.InvalidPayload"
				}
				m["f"] = float64(0)
				return 200, ""
			},
			want: behavior.EmptySemantics{
				Empty: "EMPTY-CLEARS (stored 0)", Null: "NULL-REJECTED (400 api.err.InvalidPayload)", Omit: "OMIT-KEEPS",
			},
		},
		{
			name: "null removes the key, empty list ignored",
			seed: []any{"a"},
			write: func(m map[string]any, sent any) (int, string) {
				if sent == nil {
					delete(m, "f")
				}
				return 200, ""
			},
			want: behavior.EmptySemantics{Empty: "EMPTY-IGNORED", Null: "NULL-CLEARS", Omit: "OMIT-KEEPS"},
		},
		{
			name: "replaced",
			seed: "b",
			def:  "a",
			write: func(m map[string]any, sent any) (int, string) {
				m["f"] = "a"
				if sent == nil {
					m["f"] = "c"
				}
				return 200, ""
			},
			want: behavior.EmptySemantics{Empty: "EMPTY-REPLACED-default", Null: `NULL-REPLACED-"c"`, Omit: "OMIT-KEEPS"},
		},
	}
	for _, tc := range cases {
		got, err := MeasureUnset("f", tc.def, tc.def != nil, mergingStore(map[string]any{"f": tc.seed}, tc.write))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		zero, _ := zeroOf(tc.seed)
		raw, _ := json.Marshal(zero)
		tc.want.Wrote = string(raw)
		if got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestMeasureUnsetFailsWhenTheAnswerIsNotARefusal(t *testing.T) {
	for _, answer := range []Refusal{
		{401, "api.err.LoginRequired"}, {403, "api.err.NoPermission"}, {404, ""}, {429, "api.err.RateLimited"}, {500, ""}, {502, ""},
	} {
		fail := func(map[string]any, any) (int, string) { return answer.Status, answer.Code }
		got, err := MeasureUnset("f", nil, false, mergingStore(map[string]any{"f": "b"}, fail))
		if err == nil {
			t.Errorf("HTTP %d %s was measured as %+v", answer.Status, answer.Code, got)
		}
	}
	for _, answer := range []Refusal{{400, ""}, {422, ""}, {404, "api.err.OspfDeviceNotFound"}} {
		if !Refused(answer.Status, answer.Code) {
			t.Errorf("HTTP %d %s is a refusal", answer.Status, answer.Code)
		}
	}
}

func TestMeasureUnsetRefusesAnUnmeasurableSeed(t *testing.T) {
	for name, tc := range map[string]struct {
		seed, def any
		want      string
	}{
		"not stored":     {seed: "", want: "did not store"},
		"at the default": {seed: "a", def: "a", want: "controller's default"},
	} {
		_, err := MeasureUnset("f", tc.def, tc.def != nil, mergingStore(map[string]any{"f": tc.seed}, nil))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
}

func TestMeasureUnsetKeepsSecretsOutOfItsResults(t *testing.T) {
	const secret = "synthetic-private-key"
	config := "[Interface]\nPrivateKey = " + secret
	for path, seed := range map[string]any{
		"wireguard_client_configuration_file": config,
		"x_ssh_password":                      secret,
		"auth_servers.x_secret":               []any{map[string]any{"x_secret": secret}},
		"auth_servers":                        []any{map[string]any{"ip": "192.0.2.1", "x_secret": secret}},
	} {
		head, _, _ := strings.Cut(path, ".")
		stored := map[string]any{head: seed}
		open := func(after map[string]any) func() (Instance, error) {
			return func() (Instance, error) {
				return Instance{
					Stored: stored,
					Put:    func(map[string]any) (int, string, error) { return 200, "", nil },
					Read:   func() (map[string]any, error) { return after, nil },
					Close:  func() {},
				}, nil
			}
		}
		original, _ := ValueAt(stored, path)
		_, err := MeasureUnset(path, original, true, open(stored))
		if err == nil || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: err = %v", path, err)
		}
		changed := map[string]any{"auth_servers": []any{map[string]any{"ip": "192.0.2.2", "x_secret": secret + "2"}}}
		if head != "auth_servers" {
			changed = map[string]any{head: original.(string) + "2"}
		}
		got, err := MeasureUnset(path, nil, false, open(changed))
		got.Wrote = ""
		if want := (behavior.EmptySemantics{
			Empty: "EMPTY-REPLACED-secret", Null: "NULL-REPLACED-secret", Omit: "OMIT-REPLACED-secret",
		}); err != nil || got != want {
			t.Errorf("%s: got %+v, %v", path, got, err)
		}
	}
}

func TestPaths(t *testing.T) {
	doc := map[string]any{"l": []any{map[string]any{"k": "v", "o": 1.0}}}
	if v, ok := ValueAt(doc, "l.k"); !ok || v != "v" {
		t.Fatalf("ValueAt = %v, %v", v, ok)
	}
	if _, ok := ValueAt(WithoutPath(doc, "l.k"), "l.k"); ok {
		t.Error("WithoutPath left the key")
	}
	if v, ok := ValueAt(WithPath(doc, "l.k", nil), "l.k"); !ok || v != nil {
		t.Errorf("WithPath(nil) = %v, %v", v, ok)
	}
	if v, _ := ValueAt(doc, "l.k"); v != "v" {
		t.Errorf("the edits changed the original: %v", v)
	}
}

func TestMergeUnset(t *testing.T) {
	a := behavior.EmptySemantics{Empty: "EMPTY-CLEARS", Null: "NULL-REJECTED (400 x)", Omit: "OMIT-KEEPS"}
	b := behavior.EmptySemantics{Empty: "EMPTY-IGNORED", Null: "NULL-REJECTED (400 y)", Omit: "OMIT-KEEPS"}
	got := MergeUnset(map[string]behavior.EmptySemantics{"wan": b, "lan": a})
	want := behavior.EmptySemantics{
		Empty: "EMPTY-VARIES (lan: EMPTY-CLEARS; wan: EMPTY-IGNORED)", Null: a.Null, Omit: "OMIT-KEEPS",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	writes := func(lan, wan string) behavior.EmptySemantics {
		return MergeUnset(map[string]behavior.EmptySemantics{"lan": {Empty: "EMPTY-CLEARS", Wrote: lan}, "wan": {Empty: "EMPTY-CLEARS", Wrote: wan}})
	}
	text, zero, mixed := writes(`""`, `""`), writes("0", "0"), writes(`""`, "0")
	if mixed.Wrote != `VARIES (lan: ""; wan: 0)` || SameUnset(text, zero) || SameUnset(mixed, zero) || !SameUnset(behavior.EmptySemantics{Empty: "EMPTY-CLEARS"}, zero) {
		t.Errorf("the write form is lost: %+v, %+v, %+v", text, zero, mixed)
	}
	varies := func(lan, wan, vpn string) behavior.EmptySemantics {
		return MergeUnset(map[string]behavior.EmptySemantics{"lan": {Empty: lan}, "vpn-server": {Empty: vpn}, "wan": {Empty: wan}})
	}
	pinned := varies(`EMPTY-CLEARS (stored "")`, "EMPTY-REJECTED (400 x; y)", "EMPTY-CLEARS")
	if !SameUnset(pinned, varies("EMPTY-CLEARS", "EMPTY-REJECTED (400 z)", `EMPTY-CLEARS (stored 0)`)) {
		t.Error("a refusal code or a stored zero form counts as a difference")
	}
	for name, other := range map[string]behavior.EmptySemantics{
		"first": varies("EMPTY-IGNORED", "EMPTY-REJECTED (400 x)", "EMPTY-CLEARS"),
		"last":  varies("EMPTY-CLEARS", "EMPTY-CLEARS", "EMPTY-REJECTED (400 x)"),
		"gone": MergeUnset(map[string]behavior.EmptySemantics{
			"lan": {Empty: "EMPTY-CLEARS"}, "wan": {Empty: "EMPTY-REJECTED (400 x)"},
		}),
	} {
		if SameUnset(pinned, other) {
			t.Errorf("%s: %q and %q compare equal", name, pinned.Empty, other.Empty)
		}
	}
	if SameUnset(a, b) || !SameUnset(a, a) {
		t.Errorf("SameUnset(%+v, %+v)", a, b)
	}
}

func TestUnavailableIsNotAFailedProbe(t *testing.T) {
	dropped := mergingStore(map[string]any{"f": ""}, nil)
	_, notStored := MeasureUnset("f", nil, false, dropped)
	_, refused := MeasureUnset("f", nil, false, func() (Instance, error) {
		return Instance{}, fmt.Errorf("create: %w", &Refusal{Status: 400, Code: "api.err.NoGateway"})
	})
	_, unread := MeasureUnset("f", nil, false, func() (Instance, error) {
		in, err := mergingStore(map[string]any{"f": "a"}, func(map[string]any, any) (int, string) { return 200, "" })()
		in.Read = func() (map[string]any, error) { return nil, errors.New("read answered HTTP 502") }
		return in, err
	})
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"not stored": {notStored, true}, "refused": {refused, true}, "failed read": {unread, false},
		"server error": {&Refusal{Status: 502}, false}, "expired login": {&Refusal{Status: 401}, false},
	} {
		if tc.err == nil || Unavailable(tc.err) != tc.want {
			t.Errorf("%s: Unavailable(%v) = %v", name, tc.err, !tc.want)
		}
	}
}

func TestJudgedWantsAnAnswerAboutTheWrite(t *testing.T) {
	for _, tc := range []struct {
		field  string
		status int
		code   string
		judged bool
	}{
		{"name", 200, "", true},
		{"name", 400, "api.err.InvalidValue", true},
		{"name", 404, "api.err.Missing", true},
		{"name", 404, "", false},
		{"name", 401, "api.err.NoSiteContext", false},
		{"name", 502, "", false},
		{"enabled", 500, "", false},
		{"record_type", 500, "", true},
		{"record_type", 502, "", false},
	} {
		if err := Judged(tc.field, tc.status, tc.code); (err == nil) != tc.judged {
			t.Errorf("%s, HTTP %d %s: err = %v", tc.field, tc.status, tc.code, err)
		}
	}
}

func TestMeasureUnsetNeedsTheObjectBack(t *testing.T) {
	for _, after := range []map[string]any{nil, {}, {"_id": "id2"}, {"meta": map[string]any{"rc": "ok"}}} {
		got, err := MeasureUnset("f", nil, false, func() (Instance, error) {
			return Instance{
				Stored: map[string]any{"_id": "id1", "f": "b"},
				Put:    func(map[string]any) (int, string, error) { return 200, "", nil },
				Read:   func() (map[string]any, error) { return after, nil },
				Close:  func() {},
			}, nil
		})
		if err == nil {
			t.Errorf("reading back %v was measured as %+v", after, got)
		}
	}
}

func TestDpiGroupSeedNamesNoMissingApp(t *testing.T) {
	if got := DpiGroupSeed("x", "app1"); !JSONEqual(got["dpiapp_ids"], []string{"app1"}) {
		t.Errorf("with an app: %v", got)
	}
	if got, ok := DpiGroupSeed("x", "")["dpiapp_ids"]; ok {
		t.Errorf("without an app: %v", got)
	}
}

func TestNotServedWantsAnAnswerAboutTheType(t *testing.T) {
	for _, tc := range []struct {
		resource string
		status   int
		answered map[string]any
		ok       bool
	}{
		{"Account", 502, nil, false},
		{"Account", 500, nil, false},
		{"ChannelPlan", 500, nil, true},
		{"DpiGroup", 400, nil, true},
		{"DpiApp", 200, map[string]any{"name": "x"}, true},
		{"Account", 200, nil, false},
		{"Account", 200, map[string]any{"meta": nil}, false},
		{"Account", 200, map[string]any{"name": "different"}, false},
		{"Account", 200, map[string]any{"_id": "1", "name": "normalized"}, true},
	} {
		if err := NotServed(tc.resource, tc.status, "", map[string]any{"name": "x"}, tc.answered); (err == nil) != tc.ok {
			t.Errorf("%s HTTP %d %v: %v", tc.resource, tc.status, tc.answered, err)
		}
	}
}
