package unifi

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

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

// replaceRMW overlays a patch on the object as stored and writes all of it back,
// keeping keys this client does not model. An empty patch only reads.
func replaceRMW[T any](ctx context.Context, c *ApiClient, d document, patch any) (*T, error) {
	encoded, err := encodePatch(patch)
	if err != nil {
		return nil, err
	}
	empty := string(encoded) == "{}"
	readOnly := d.readOnly
	if ro, ok := any(new(T)).(interface{ readOnlyWire() []string }); ok {
		readOnly = append(slices.Clone(readOnly), ro.readOnlyWire()...)
	}
	var stored, reply json.RawMessage
	err = c.writeFresh(ctx, d.method, d.path, func() (any, error) {
		var err error
		if stored, err = d.fetch(ctx); err != nil {
			return nil, err
		}
		// Overlaying onto anything else would write the patch alone over the object.
		if !isJSONObject(stored) {
			return nil, fmt.Errorf("the stored document at %s is not an object", d.path)
		}
		if empty {
			return nil, nil
		}
		base := stored
		for _, p := range readOnly {
			if base, err = stripPath(base, strings.Split(p, ".")); err != nil {
				return nil, fmt.Errorf("strip read-only %s: %w", p, err)
			}
		}
		merged, err := overlayPatch(base, encoded)
		if err != nil || d.body == nil {
			return merged, err
		}
		return d.body(merged), nil
	}, &reply)
	if err != nil {
		return nil, err
	}
	if empty {
		return decodeDocument[T](stored)
	}
	// Batch endpoints answer with an array.
	if len(reply) > 0 && reply[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(reply, &items); err != nil {
			return nil, afterWrite(err)
		}
		reply = nil
		if len(items) == 1 {
			reply = items[0]
		}
	}
	// Some writes do not echo the object they stored, so read it again. An
	// answer with another id is about another object.
	blank := len(reply) == 0 || string(reply) == "null" || string(reply) == "{}"
	if blank || (wireID(stored) != "" && wireID(reply) != wireID(stored)) {
		if reply, err = d.fetch(ctx); err != nil {
			return nil, afterWrite(err)
		}
	}
	out, err := decodeDocument[T](reply)
	return out, afterWrite(err)
}

// maxBuildTime is how long building a body may take before its first read counts
// as stale: a later read can have waited out a rate limit meanwhile.
const maxBuildTime = 5 * time.Second

// noBody makes writeFresh send a request without one.
type noBody struct{}

// writeFresh sends the body build makes from what the controller holds. If the
// controller provably did not take it, build runs again: by then someone else may
// have changed the object, and the old body would undo that. Nil writes nothing.
func (c *ApiClient) writeFresh(ctx context.Context, method, path string, build func() (any, error), reply any) error {
	unlock, err := c.lockWrite(ctx, path)
	if err != nil {
		return fmt.Errorf("the %s was not sent: %w", method, err)
	}
	defer unlock()

	once := *c.c
	once.retryMax = 0
	renewed, rebuilds := false, 0
	attempt := 0
	var waited time.Duration
	for {
		var before *session
		if c.usesPassword() {
			var err error
			if before, err = c.currentSession(ctx, nil); err != nil {
				return err
			}
		}
		started := c.c.now()
		body, err := build()
		if err != nil || body == nil {
			return err
		}
		if body == (noBody{}) {
			body = nil
		}
		// A login, in build or now, can take minutes and make the body stale. A
		// session that ended without one is still sent with: at worst it gets a 401.
		s, usable := c.heldSession()
		stale := before != nil && s != before || c.c.now().Sub(started) > maxBuildTime
		if (!usable || stale) && rebuilds < 2 {
			rebuilds++
			continue
		}
		if stale {
			return fmt.Errorf("the %s was not sent: each time its body was built, the session ended or the reads took too long", method)
		}
		err = c.doRequest(ctx, &once, s, method, path, body, reply)
		if err == nil {
			return nil
		}

		var limited *RateLimitError
		switch {
		case errors.As(err, &limited), dialFailed(err):
			wait := c.c.backoff(attempt, nil)
			if limited != nil && limited.RetryAfter > 0 {
				wait = limited.RetryAfter
			}
			if attempt >= c.c.retryMax || wait > maxRetryWait-waited {
				return err
			}
			waited += wait
			attempt++
			select {
			case <-ctx.Done():
				return fmt.Errorf("%w, waiting to repeat a write: %w", ctx.Err(), err)
			case <-c.c.after(wait):
			}
		case refusedUnprocessed(err), idempotent(method) && refusedLogin(err):
			if renewed {
				c.markRefused(s)
				return err
			}
			if !c.usesPassword() || c.recentlyRefused(s) {
				return err
			}
			if _, loginErr := c.currentSession(ctx, s); loginErr != nil {
				return fmt.Errorf("%w; %w", err, loginErr)
			}
			renewed = true
		default:
			return err
		}
	}
}

func refusedLogin(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized
}

// codeNoHotspotZone answers the create of a firewall zone that Network 10 stores
// all the same, on a site without the predefined zones.
const codeNoHotspotZone = "api.err.CouldNotFindHotspotFirewallZone"

// mayHaveWritten reports whether a write that failed with err may still have been
// carried out. Measured on 10.6.101: one answered 500 can be.
func mayHaveWritten(err error) bool {
	if dialFailed(err) || errors.Is(err, errStoppedWaiting) {
		return false
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.Method == http.MethodPost && apiErr.Code == codeNoHotspotZone {
			return true
		}
		refused := apiErr.Status/100 == 4 || apiErr.Status/100 == 2 && apiErr.RC == "error"
		return !refused && apiErr.Status != http.StatusNotImplemented
	}
	var certErr *tls.CertificateVerificationError
	return !errors.As(err, &certErr) && !neverSentErrorRe.MatchString(err.Error())
}

func decodeDocument[T any](raw json.RawMessage) (*T, error) {
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// wireID is the id in raw, or "".
func wireID(raw json.RawMessage) string {
	var ids struct {
		UnderscoreID string `json:"_id"`
		ID           string `json:"id"`
	}
	if json.Unmarshal(raw, &ids) != nil {
		return ""
	}
	return cmp.Or(ids.UnderscoreID, ids.ID)
}

// overlayKeyed merges each entry into the stored one with the same number in its
// key member, appending it when there is none, and drops those in remove.
func overlayKeyed(stored []json.RawMessage, key string, entries []any, remove []int64) ([]json.RawMessage, error) {
	keyOf := func(raw json.RawMessage) (int64, error) {
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entry); err != nil {
			return 0, fmt.Errorf("unable to read an entry: %w", err)
		}
		var n types.Number // the controller may send it as text
		_ = json.Unmarshal(entry[key], &n)
		k, err := n.Int64()
		if err != nil {
			return 0, fmt.Errorf("an entry carries no %q to address it by", key)
		}
		return k, nil
	}

	out := make([]json.RawMessage, 0, len(stored)+len(entries))
	at := map[int64]int{}
	twice := map[int64]bool{}
	for _, raw := range stored {
		k, err := keyOf(raw)
		if err != nil {
			return nil, fmt.Errorf("stored member: %w", err)
		}
		if slices.Contains(remove, k) {
			continue
		}
		_, twice[k] = at[k]
		at[k] = len(out)
		out = append(out, raw)
	}
	declared := map[int64]bool{}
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
			return nil, fmt.Errorf("entry %s=%d is both patched and removed", key, k)
		}
		if declared[k] {
			return nil, fmt.Errorf("entry %s=%d is declared twice", key, k)
		}
		declared[k] = true
		if twice[k] {
			return nil, fmt.Errorf("entry %s=%d is stored twice; remove it first", key, k)
		}
		i, found := at[k]
		if !found {
			i = len(out)
			at[k] = i
			out = append(out, json.RawMessage(`{}`))
		}
		if out[i], err = overlayPatch(out[i], patch); err != nil {
			return nil, fmt.Errorf("entry %s=%d: %w", key, k, err)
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
