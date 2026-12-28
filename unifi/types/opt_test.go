package types

import (
	"encoding/json"
	"testing"
)

func TestOpt(t *testing.T) {
	type patch struct {
		Name  Opt[string]      `json:"name,omitzero"`
		On    Opt[bool]        `json:"on,omitzero"`
		Count Opt[int64]       `json:"count,omitzero"`
		List  OptSlice[string] `json:"list,omitzero"`
	}
	for want, p := range map[string]patch{
		`{}`: {},
		`{"name":"","on":false,"count":0,"list":[]}`: {
			Name: Set(""), On: Set(false), Count: Set(int64(0)), List: SetSlice[string](nil),
		},
		`{"name":null,"list":null}`: {Name: Null[string](), List: NullSlice[string]()},
	} {
		got, err := json.Marshal(p)
		if err != nil || string(got) != want || HasDelete(got) {
			t.Errorf("got %s, %v; want %s", got, err, want)
		}
	}

	for _, v := range []any{Delete[string](), DeleteSlice[string]()} {
		got, err := json.Marshal(v)
		if err != nil || !IsDelete(got) || !HasDelete(got) {
			t.Errorf("%T = %s, %v; want a delete", v, got, err)
		}
	}
	nested, err := json.Marshal([]patch{{Name: Delete[string]()}})
	if err != nil || !HasDelete(nested) || IsDelete(nested) {
		t.Errorf("nested delete = %s, %v", nested, err)
	}

	if v, ok := Set("a").Get(); !ok || v != "a" {
		t.Errorf("Get = %q, %v", v, ok)
	}
	if _, ok := Delete[string]().Get(); ok || Delete[string]().IsZero() || Null[string]().IsZero() {
		t.Error("only Set has a value, and only unset is zero")
	}
}
