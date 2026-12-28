package unifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"oddparts.dev/go-unifi/unifi/types"
)

// The write primitives for patches: a merging PUT, a read-modify-write for
// endpoints that replace the object, and an edit of a keyed array.

var errDeleteOnMerge = errors.New("a merging write cannot remove a stored key, so Delete() cannot be used here")

// mergePut writes a patch to a v1 endpoint, which keeps every key the body
// omits. An empty patch writes nothing and returns the object as reread.
func mergePut[T any](ctx context.Context, c *ApiClient, path string, patch any, reread func(context.Context) (*T, error)) (*T, error) {
	body, err := encodePatch(patch)
	if err != nil {
		return nil, err
	}
	if types.HasDelete(body) {
		return nil, errDeleteOnMerge
	}
	if string(body) == "{}" {
		return reread(ctx)
	}
	return envelopeUpdate(ctx, c, path, body, func() (*T, error) { return reread(ctx) })
}

// document is where the object behind a replacing endpoint is read and written.
type document struct {
	fetch        func(context.Context) (json.RawMessage, error)
	method, path string
	body         func(json.RawMessage) any // nil sends the object itself
	readOnly     []string                  // dotted paths, besides the type's readOnlyWire
}

// listed is the document of a v2 object that is read by listing its collection.
func (c *ApiClient) listed(listPath, id string) document {
	return document{
		fetch:  func(ctx context.Context) (json.RawMessage, error) { return rawFindByID(ctx, c, listPath, id) },
		method: http.MethodPut,
		path:   listPath + "/" + id,
	}
}

// measuredReadOnly is every field any release was measured to report and not
// accept. Dropping one a release does not have changes nothing.
func measuredReadOnly(typeName string) []string {
	var out []string
	for _, r := range BehaviorByRelease {
		out = append(out, r.ReadOnly[typeName]...)
	}
	return out
}

// replaceRMW overlays a patch on the object as stored and writes all of it back,
// keeping keys this client does not model. An empty patch only reads.
func replaceRMW[T any](ctx context.Context, c *ApiClient, d document, patch any) (*T, error) {
	encoded, err := encodePatch(patch)
	if err != nil {
		return nil, err
	}
	stored, err := d.fetch(ctx)
	if err != nil {
		return nil, err
	}
	// Overlaying onto anything else would write the patch alone over the object.
	if !isJSONObject(stored) {
		return nil, fmt.Errorf("the stored document at %s is not an object", d.path)
	}
	if string(encoded) == "{}" {
		return decodeDocument[T](stored)
	}

	readOnly := d.readOnly
	if ro, ok := any(new(T)).(interface{ readOnlyWire() []string }); ok {
		readOnly = append(slices.Clone(readOnly), ro.readOnlyWire()...)
	}
	base := stored
	for _, p := range readOnly {
		if base, err = stripPath(base, strings.Split(p, ".")); err != nil {
			return nil, fmt.Errorf("strip read-only %s: %w", p, err)
		}
	}
	merged, err := overlayPatch(base, encoded)
	if err != nil {
		return nil, err
	}
	var body any = merged
	if d.body != nil {
		body = d.body(merged)
	}

	var reply json.RawMessage
	if err := c.do(ctx, d.method, d.path, body, &reply); err != nil {
		return nil, err
	}
	// Batch endpoints answer with an array.
	if len(reply) > 0 && reply[0] == '[' {
		var items []T
		if err := json.Unmarshal(reply, &items); err != nil {
			return nil, err
		}
		return onlyElement(items)
	}
	// Some writes do not echo the object they stored, so read it again.
	blank := len(reply) == 0 || string(reply) == "null" || string(reply) == "{}"
	if blank || (hasWireID(stored) && !hasWireID(reply)) {
		if reply, err = d.fetch(ctx); err != nil {
			return nil, err
		}
	}
	return decodeDocument[T](reply)
}

func decodeDocument[T any](raw json.RawMessage) (*T, error) {
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func hasWireID(raw json.RawMessage) bool {
	var ids struct {
		UnderscoreID string `json:"_id"`
		ID           string `json:"id"`
	}
	return json.Unmarshal(raw, &ids) == nil && (ids.UnderscoreID != "" || ids.ID != "")
}

// overlayKeyed merges each entry into the stored one with the same key member,
// appending it when there is none. remove holds keys as JSON text.
func overlayKeyed(stored []json.RawMessage, key string, entries []any, remove []string) ([]json.RawMessage, error) {
	keyOf := func(raw json.RawMessage) (string, error) {
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entry); err != nil {
			return "", fmt.Errorf("unable to read an entry: %w", err)
		}
		v, ok := entry[key]
		if !ok || string(v) == "null" || types.IsDelete(v) {
			return "", fmt.Errorf("an entry carries no %q to address it by", key)
		}
		return string(v), nil
	}

	out := make([]json.RawMessage, 0, len(stored)+len(entries))
	at := map[string]int{}
	for _, raw := range stored {
		k, err := keyOf(raw)
		if err != nil {
			return nil, fmt.Errorf("stored member: %w", err)
		}
		if slices.Contains(remove, k) {
			continue
		}
		if _, seen := at[k]; !seen {
			at[k] = len(out)
		}
		out = append(out, raw)
	}
	for _, e := range entries {
		patch, err := encodePatch(e)
		if err != nil {
			return nil, err
		}
		k, err := keyOf(patch)
		if err != nil {
			return nil, fmt.Errorf("declared entry: %w", err)
		}
		if slices.Contains(remove, k) {
			return nil, fmt.Errorf("entry %s=%s is both patched and removed", key, k)
		}
		i, found := at[k]
		if !found {
			i = len(out)
			at[k] = i
			out = append(out, json.RawMessage(`{}`))
		}
		if out[i], err = overlayPatch(out[i], patch); err != nil {
			return nil, fmt.Errorf("entry %s=%s: %w", key, k, err)
		}
	}
	return out, nil
}

func encodePatch(patch any) (json.RawMessage, error) {
	b, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("unable to encode the patch: %w", err)
	}
	if !isJSONObject(b) {
		return nil, fmt.Errorf("patch %T did not encode as an object", patch)
	}
	return b, nil
}

func isJSONObject(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && t[0] == '{'
}

// overlayPatch merges objects member by member and replaces everything else.
// Delete drops the key.
func overlayPatch(stored, patch json.RawMessage) (json.RawMessage, error) {
	if !isJSONObject(stored) || !isJSONObject(patch) {
		return stripDeletes(patch)
	}
	var base, over map[string]json.RawMessage
	if err := json.Unmarshal(stored, &base); err != nil {
		return nil, fmt.Errorf("unable to read the stored object: %w", err)
	}
	if err := json.Unmarshal(patch, &over); err != nil {
		return nil, fmt.Errorf("unable to read the patch: %w", err)
	}
	for k, v := range over {
		if types.IsDelete(v) {
			delete(base, k)
			continue
		}
		merged, err := overlayPatch(base[k], v)
		if err != nil {
			return nil, err
		}
		base[k] = merged
	}
	return json.Marshal(base)
}

// stripDeletes resolves the Deletes inside a value that is written wholesale.
func stripDeletes(raw json.RawMessage) (json.RawMessage, error) {
	if !types.HasDelete(raw) {
		return raw, nil
	}
	if types.IsDelete(raw) {
		return nil, errors.New("Delete() removes an object key, not an array element")
	}
	if isJSONObject(raw) {
		var members map[string]json.RawMessage
		if err := json.Unmarshal(raw, &members); err != nil {
			return nil, err
		}
		for k, v := range members {
			if types.IsDelete(v) {
				delete(members, k)
				continue
			}
			stripped, err := stripDeletes(v)
			if err != nil {
				return nil, err
			}
			members[k] = stripped
		}
		return json.Marshal(members)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	for i := range items {
		stripped, err := stripDeletes(items[i])
		if err != nil {
			return nil, err
		}
		items[i] = stripped
	}
	return json.Marshal(items)
}

// stripPath drops one dotted path, applying it to every element of an array.
func stripPath(raw json.RawMessage, path []string) (json.RawMessage, error) {
	switch {
	case isJSONObject(raw):
		var members map[string]json.RawMessage
		if err := json.Unmarshal(raw, &members); err != nil {
			return nil, err
		}
		v, ok := members[path[0]]
		if !ok {
			return raw, nil
		}
		if len(path) == 1 {
			delete(members, path[0])
		} else {
			stripped, err := stripPath(v, path[1:])
			if err != nil {
				return nil, err
			}
			members[path[0]] = stripped
		}
		return json.Marshal(members)
	case len(raw) > 0 && raw[0] == '[':
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}
		for i := range items {
			stripped, err := stripPath(items[i], path)
			if err != nil {
				return nil, err
			}
			items[i] = stripped
		}
		return json.Marshal(items)
	}
	return raw, nil
}
