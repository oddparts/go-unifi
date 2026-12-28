package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/unifi/types"
)

type testInnerPatch struct {
	ZoneID Opt[string] `json:"zone_id,omitzero"`
	Port   Opt[string] `json:"port,omitzero"`
}

type testPatch struct {
	Name    Opt[string]              `json:"name,omitzero"`
	On      Opt[bool]                `json:"on,omitzero"`
	Count   Opt[int64]               `json:"count,omitzero"`
	Tags    OptSlice[string]         `json:"tags,omitzero"`
	Source  Opt[testInnerPatch]      `json:"source,omitzero"`
	Targets OptSlice[testInnerPatch] `json:"targets,omitzero"`
}

type testPortPatch struct {
	PortIDX Opt[int64]               `json:"port_idx,omitzero"`
	Name    Opt[string]              `json:"name,omitzero"`
	PoeMode Opt[string]              `json:"poe_mode,omitzero"`
	Nested  OptSlice[testInnerPatch] `json:"nested,omitzero"`
}

type testObject struct {
	ID   string `json:"_id"`
	Name string `json:"name"`
}

const testListPath = "v2/api/site/default/things"

func wantWrite(t *testing.T, got recordedWrite, want string) {
	t.Helper()
	// Member order is stable because both sides go through a map, and
	// UseNumber keeps large integers exact.
	normal := func(b []byte) string {
		var v any
		d := json.NewDecoder(strings.NewReader(string(b)))
		d.UseNumber()
		if err := d.Decode(&v); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, b)
		}
		out, _ := json.Marshal(v)
		return string(out)
	}
	if g, w := normal(got.Body), normal([]byte(want)); g != w {
		t.Errorf("wrote %s\nwant  %s", g, w)
	}
	if types.HasDelete(got.Body) {
		t.Errorf("a delete marker reached the wire: %s", got.Body)
	}
}

func rereadObject(id string, calls *int) func(context.Context) (*testObject, error) {
	return func(context.Context) (*testObject, error) {
		*calls++
		return &testObject{ID: id}, nil
	}
}

func TestMergePut(t *testing.T) {
	srv, seen := maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[{"_id":"a","name":"written"}]}`)
	c := maskedUpdateClient(t, srv)
	ctx := context.Background()
	rereads := 0

	for _, tc := range []struct {
		patch testPatch
		want  string
	}{
		{testPatch{Name: Set("")}, `{"name":""}`},
		{testPatch{Name: Null[string]()}, `{"name":null}`},
		{
			testPatch{On: Set(false), Count: Set(int64(0)), Tags: SetSlice[string](nil)},
			`{"on":false,"count":0,"tags":[]}`,
		},
	} {
		*seen = nil
		got, err := mergePut(ctx, c, "api/s/default/rest/thing/a", tc.patch, rereadObject("a", &rereads))
		if err != nil || got.Name != "written" || len(*seen) != 1 {
			t.Fatalf("got %+v, %v, %d writes", got, err, len(*seen))
		}
		wantWrite(t, (*seen)[0], tc.want)
	}

	*seen = nil
	if _, err := mergePut(ctx, c, "api/s/default/rest/thing/a", testPatch{}, rereadObject("a", &rereads)); err != nil || rereads != 1 {
		t.Errorf("empty patch: err=%v rereads=%d", err, rereads)
	}
	for _, p := range []testPatch{
		{Name: Delete[string]()},
		{Tags: DeleteSlice[string]()},
		{Source: Set(testInnerPatch{Port: Delete[string]()})},
		{Targets: SetSlice([]testInnerPatch{{Port: Delete[string]()}})},
	} {
		if _, err := mergePut(ctx, c, "api/s/default/rest/thing/a", p, rereadObject("a", &rereads)); !errors.Is(err, errDeleteOnMerge) {
			t.Errorf("delete on a merging PUT: err = %v", err)
		}
	}
	if len(*seen) != 0 || rereads != 1 {
		t.Errorf("an empty or refused patch sent %d writes, %d rereads", len(*seen), rereads)
	}
}

func TestMergePutRereadsAfterAnEmptyReply(t *testing.T) {
	srv, _ := maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[]}`)
	rereads := 0
	got, err := mergePut(context.Background(), maskedUpdateClient(t, srv), "api/s/default/rest/thing/a",
		testPatch{Name: Set("x")}, rereadObject("a", &rereads))
	if err != nil || got.ID != "a" || rereads != 1 {
		t.Errorf("got %+v, %v, rereads=%d", got, err, rereads)
	}
}

func replaceServer(t *testing.T, stored, reply string) (*ApiClient, *[]recordedWrite) {
	t.Helper()
	srv, seen := maskedUpdateServer(t, map[string]string{"/proxy/network/" + testListPath: stored}, reply)
	return maskedUpdateClient(t, srv), seen
}

// The four states of a member are four different writes.
func TestReplaceRMWMemberStates(t *testing.T) {
	c, seen := replaceServer(t, `[{"_id":"a","name":"keep"}]`, `{"_id":"a"}`)
	for want, p := range map[string]testPatch{
		`{"_id":"a","name":"keep","on":true}`: {On: Set(true)},
		`{"_id":"a","name":""}`:               {Name: Set("")},
		`{"_id":"a","name":null}`:             {Name: Null[string]()},
		`{"_id":"a"}`:                         {Name: Delete[string]()},
	} {
		*seen = nil
		if _, err := replaceRMW[testObject](context.Background(), c, c.listed(testListPath, "a"), p); err != nil || len(*seen) != 1 {
			t.Fatalf("err=%v writes=%d", err, len(*seen))
		}
		wantWrite(t, (*seen)[0], want)
	}
}

func TestReplaceRMW(t *testing.T) {
	c, seen := replaceServer(t, `[{"_id":"other"},{"_id":"a","name":"old","future":9007199254740993,"ro":1,
		"source":{"zone_id":"z","port":"80","unknown":1,"ro":2},"targets":[{"port":"1","unknown":2}],
		"list":[{"ro":1,"keep":2}],"tags":["a","b"]}]`, `{"_id":"a","name":"new"}`)

	d := c.listed(testListPath, "a")
	d.readOnly = []string{"ro", "source.ro", "list.ro", "absent.path"}
	got, err := replaceRMW[testObject](context.Background(), c, d, testPatch{
		Name:    Set("new"),
		Tags:    SetSlice([]string{"c"}),
		Source:  Set(testInnerPatch{Port: Delete[string]()}),
		Targets: SetSlice([]testInnerPatch{{ZoneID: Set("y"), Port: Delete[string]()}}),
	})
	if err != nil || got.Name != "new" || len(*seen) != 1 {
		t.Fatalf("got %+v, %v, %d writes", got, err, len(*seen))
	}
	if w := (*seen)[0]; w.Method != "PUT" || w.Path != "/proxy/network/"+testListPath+"/a" {
		t.Errorf("wrote %s %s", w.Method, w.Path)
	}
	wantWrite(t, (*seen)[0], `{"_id":"a","name":"new","future":9007199254740993,
		"source":{"zone_id":"z","unknown":1},"targets":[{"zone_id":"y"}],"list":[{"keep":2}],"tags":["c"]}`)

	*seen = nil
	if _, err := replaceRMW[testObject](context.Background(), c, d, testPatch{Source: Delete[testInnerPatch]()}); err != nil {
		t.Fatal(err)
	}
	if body := decodeObject(t, (*seen)[0].Body); body["source"] != nil {
		t.Errorf("Delete of a nested object must drop the key: %s", (*seen)[0].Body)
	}
}

// A Delete that is itself an array element has no key to remove.
func TestReplaceRMWRefusesADeletedElement(t *testing.T) {
	c, seen := replaceServer(t, `[{"_id":"a"}]`, `{}`)
	patch := map[string]any{"list": []any{Delete[string]()}}
	if _, err := replaceRMW[testObject](context.Background(), c, c.listed(testListPath, "a"), patch); err == nil {
		t.Error("accepted")
	}
	if len(*seen) != 0 {
		t.Errorf("wrote %s", (*seen)[0].Body)
	}
}

func TestReplaceRMWStripsTheTypesReadOnlyFields(t *testing.T) {
	ro := FirewallZone{}.readOnlyWire()[0]
	c, seen := replaceServer(t, `[{"_id":"a","`+ro+`":1}]`, `{"_id":"a"}`)
	if _, err := replaceRMW[FirewallZone](context.Background(), c, c.listed(testListPath, "a"), testPatch{Name: Set("n")}); err != nil {
		t.Fatal(err)
	}
	wantWrite(t, (*seen)[0], `{"_id":"a","name":"n"}`)
}

func TestReplaceRMWWritesNothing(t *testing.T) {
	c, seen := replaceServer(t, `[{"_id":"a","name":"stored"}]`, `{}`)
	ctx := context.Background()

	got, err := replaceRMW[testObject](ctx, c, c.listed(testListPath, "a"), testPatch{})
	if err != nil || got.Name != "stored" {
		t.Errorf("empty patch: %+v, %v", got, err)
	}
	var notFound *NotFoundError
	if _, err := replaceRMW[testObject](ctx, c, c.listed(testListPath, "gone"), testPatch{Name: Set("x")}); !errors.As(err, &notFound) || notFound.Value != "gone" {
		t.Errorf("missing object: %v", err)
	}
	notAnObject := c.listed(testListPath, "a")
	notAnObject.fetch = func(context.Context) (json.RawMessage, error) { return json.RawMessage("null"), nil }
	if _, err := replaceRMW[testObject](ctx, c, notAnObject, testPatch{Name: Set("x")}); err == nil {
		t.Error("a null document was written over")
	}
	if len(*seen) != 0 {
		t.Errorf("sent %d writes", len(*seen))
	}
}

func TestReplaceRMWBatchBodyAndReplies(t *testing.T) {
	for name, tc := range map[string]struct{ reply, want string }{
		"array":        {`[{"_id":"a","name":"reply"}]`, "reply"},
		"empty object": {`{}`, "stored"},
		"echoes no id": {`{"name":"partial"}`, "stored"},
		"full object":  {`{"_id":"a","name":"reply"}`, "reply"},
	} {
		c, seen := replaceServer(t, `[{"_id":"a","name":"stored"}]`, tc.reply)
		d := c.listed(testListPath, "a")
		d.method = "POST"
		d.body = func(doc json.RawMessage) any { return []json.RawMessage{doc} }
		got, err := replaceRMW[testObject](context.Background(), c, d, testPatch{Name: Set("x")})
		if err != nil || got.Name != tc.want {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
		if w := (*seen)[0]; w.Method != "POST" {
			t.Errorf("%s: method %s", name, w.Method)
		}
		wantWrite(t, (*seen)[0], `[{"_id":"a","name":"x"}]`)
	}
}

func TestOverlayKeyed(t *testing.T) {
	stored := []json.RawMessage{
		json.RawMessage(`{"port_idx":1,"name":"a","poe_mode":"auto","future":9007199254740993}`),
		json.RawMessage(`{"port_idx":2,  "name":"untouched"}`),
		json.RawMessage(`{"port_idx":3,"name":"removed"}`),
	}
	got, err := overlayKeyed(stored, "port_idx", []any{
		testPortPatch{
			PortIDX: Set(int64(1)), PoeMode: Delete[string](),
			Nested: SetSlice([]testInnerPatch{{ZoneID: Set("z"), Port: Delete[string]()}}),
		},
		testPortPatch{PortIDX: Set(int64(4)), Name: Set("new"), PoeMode: Delete[string]()},
	}, []string{"3", "9"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`{"future":9007199254740993,"name":"a","nested":[{"zone_id":"z"}],"port_idx":1}`,
		string(stored[1]),
		`{"name":"new","port_idx":4}`,
	}
	var sent []string
	for _, raw := range got {
		sent = append(sent, string(raw))
	}
	if !slices.Equal(sent, want) {
		t.Errorf("got  %q\nwant %q", sent, want)
	}

	for name, entry := range map[string]any{
		"no key":      testPortPatch{Name: Set("x")},
		"null key":    testPortPatch{PortIDX: Null[int64]()},
		"deleted key": testPortPatch{PortIDX: Delete[int64]()},
		"and removed": testPortPatch{PortIDX: Set(int64(3))},
		"element":     map[string]any{"port_idx": 1, "nested": []any{Delete[string]()}},
	} {
		if _, err := overlayKeyed(stored, "port_idx", []any{entry}, []string{"3"}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
