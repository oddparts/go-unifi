package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"reflect"
	"strings"
)

// This file holds the request and response handling the generated resource
// clients share. Two response contracts cover every resource the controller
// exposes: the v1 REST endpoints wrap everything in {"meta":…,"data":[…]},
// answering a single object as a one-element array, while the v2 endpoints
// answer the value itself.

// envelope is the v1 response body. Meta carries the controller's own status,
// which the readers below ignore: do has already turned a refusal into an
// error, whatever its HTTP status.
type envelope[T any] struct {
	Meta meta `json:"meta"`
	Data []T  `json:"data"`
}

// onlyElement returns the sole element of a collection, and NotFoundError when
// the collection is empty. Reading one v1 object means asking for a collection
// and insisting it came back with one thing in it.
func onlyElement[T any](items []T) (*T, error) {
	switch {
	case items == nil:
		return nil, errNoList
	case len(items) == 0:
		return nil, &NotFoundError{}
	case len(items) > 1:
		return nil, fmt.Errorf("the controller answered with %d objects where one was asked for", len(items))
	}
	return &items[0], nil
}

var errNoList = errors.New("the answer holds no list")

// notNull passes on a list that was read to look for one object. Some
// controllers may answer null for an empty list, but that is too little to call
// the object gone.
func notNull[T any](items []T, err error) ([]T, error) {
	if err == nil && items == nil {
		err = errNoList
	}
	return items, err
}

// confirmMissing turns a 404 for one object into a NotFoundError once find has
// read its collection and not found it there. A proxy answers 404 too.
func confirmMissing(err error, id string, find func() error) error {
	var api *APIError
	if !errors.As(err, &api) || api.Status != http.StatusNotFound || !errors.Is(find(), ErrNotFound) {
		return err
	}
	return &NotFoundError{Attr: "_id", Value: id, api: api}
}

// confirmGone is confirmMissing for objectPath, a collection's path and an id.
func confirmGone(ctx context.Context, c *ApiClient, err error, objectPath string) error {
	list, id := path.Split(objectPath)
	return confirmMissing(err, id, func() error {
		_, err := rawFindByID(ctx, c, strings.TrimSuffix(list, "/"), id)
		return err
	})
}

// envelopeList reads a v1 collection.
func envelopeList[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	query ...map[string]string,
) ([]T, error) {
	var resp envelope[T]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp, query...); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// envelopeOne issues a v1 request that answers with exactly one object: a read
// by id.
func envelopeOne[T any](ctx context.Context, c *ApiClient, method, path string, body any) (*T, error) {
	var resp envelope[T]
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		// For a stat path the controller answers a miss with 400.
		if method == http.MethodGet && !strings.Contains(path, "/stat/") {
			err = confirmGone(ctx, c, err, path)
		}
		return nil, err
	}
	return onlyElement(resp.Data)
}

// ErrCreateNotStored reports a create the controller acknowledged without
// storing. Network 11 does this for some collections it no longer serves: the
// POST answers rc ok and echoes the body, carrying no _id, and the collection
// stays empty. NotServed has the release and the types this was measured on.
var ErrCreateNotStored = errors.New("controller acknowledged the create but stored nothing")

// dropsCreates reports whether version was measured to answer a create of a type
// without an id and store nothing. The probe's words for that end in these.
func dropsCreates(typeName, version string) bool {
	measured := NotServed[typeName]
	return measured.Release == version && strings.HasSuffix(measured.Observed, "stored nothing")
}

// envelopeCreate issues a v1 create and insists on the id the controller
// assigned. A reply without one is not an object a caller can address
// again, so it is an error, not a success with an empty ID.
func envelopeCreate[T any](ctx context.Context, c *ApiClient, method, path string, body any, idOf func(*T) string) (*T, error) {
	var resp envelope[T]
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) != 1 {
		return nil, afterWrite(fmt.Errorf("%s %s answered with %d objects", method, path, len(resp.Data)))
	}
	if idOf(&resp.Data[0]) == "" {
		if dropsCreates(reflect.TypeFor[T]().Name(), c.version) {
			return nil, fmt.Errorf("%w: %s %s answered with no _id", ErrCreateNotStored, method, path)
		}
		return nil, afterWrite(fmt.Errorf("the new object has no id: %s %s", method, path))
	}
	return &resp.Data[0], nil
}

// envelopeUpdate issues a v1 PUT.
//
// A successful write does not always answer with the object it wrote: the UDM
// SE returns an empty data array. So an answer without an object is re-read
// through reread rather than reported as NotFound.
func envelopeUpdate[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	body any,
	reread func() (*T, error),
) (*T, error) {
	var resp envelope[json.RawMessage]
	if err := c.do(ctx, http.MethodPut, path, body, &resp); err != nil {
		return nil, confirmMissing(err, "", func() error { _, err := reread(); return err })
	}
	if len(resp.Data) == 0 || !isJSONObject(resp.Data[0]) {
		stored, err := reread()
		return stored, afterWrite(err)
	}
	raw, err := onlyElement(resp.Data)
	if err != nil {
		return nil, afterWrite(err)
	}
	written, err := decodeDocument[T](*raw)
	return written, afterWrite(err)
}

// afterWrite marks a failure to read what a write stored. The write was carried
// out, so the caller must not take the object to be as before, even if the read
// says that there is none: a list can lag behind.
func afterWrite(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w, as its result cannot be read: %w", ErrOutcomeUnknown, err)
}

// bareList reads a v2 collection, whose body is the array itself.
func bareList[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	query ...map[string]string,
) ([]T, error) {
	var resp []T
	if err := c.do(ctx, http.MethodGet, path, nil, &resp, query...); err != nil {
		return nil, err
	}
	return resp, nil
}

// bareOne issues a v2 request whose body is the object itself.
func bareOne[T any](ctx context.Context, c *ApiClient, method, path string, body any) (*T, error) {
	var resp *T
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		return nil, err
	}
	if resp == nil {
		err := fmt.Errorf("the answer holds no object: %s %s", method, path)
		if !readOnly(method) {
			err = afterWrite(err)
		}
		return nil, err
	}
	return resp, nil
}

// bareCreate issues a v2 create. An answer without the new id does not say
// whether the object was stored.
func bareCreate[T any](ctx context.Context, c *ApiClient, method, path string, body any, idOf func(*T) string) (*T, error) {
	created, err := bareOne[T](ctx, c, method, path, body)
	if err == nil && idOf(created) == "" {
		return nil, afterWrite(fmt.Errorf("the new object has no id: %s %s", method, path))
	}
	return created, err
}

// rawFindByID reads one object from its list exactly as the controller stores it.
// The id sits in _id on most collections and in id on a few, so either matches.
func rawFindByID(ctx context.Context, c *ApiClient, listPath, id string) (json.RawMessage, error) {
	if id == "" {
		return nil, errEmptyID
	}
	list := envelopeList[json.RawMessage]
	if strings.HasPrefix(listPath, "v2/") {
		list = bareList[json.RawMessage]
	}
	items, err := notNull(list(ctx, c, listPath))
	if err != nil {
		return nil, err
	}
	unnamed := false
	for _, raw := range items {
		var ids struct {
			UnderscoreID string `json:"_id"`
			ID           string `json:"id"`
		}
		if err := json.Unmarshal(raw, &ids); err != nil {
			return nil, fmt.Errorf("unable to read an entry of %s: %w", listPath, err)
		}
		if ids.UnderscoreID == id || ids.ID == id {
			return raw, nil
		}
		unnamed = unnamed || ids.UnderscoreID == "" && ids.ID == ""
	}
	return nil, notListed(&NotFoundError{Attr: "_id", Value: id}, unnamed)
}

// findByID picks one v2 object out of a collection.
//
// The v2 resources publish no per-id GET -- that path answers HTTP 405 -- so
// reading one of them means listing them all and picking the match. idOf names
// the field carrying the id, which generics cannot reach on their own.
func findByID[T any](items []T, id string, idOf func(*T) string) (*T, error) {
	if id == "" {
		return nil, errEmptyID
	}
	return findBy(items, &NotFoundError{Attr: "_id", Value: id}, idOf)
}

// findBy picks the item whose key is the Value of missing, the error for none.
func findBy[T any](items []T, missing *NotFoundError, keyOf func(*T) string) (*T, error) {
	if items == nil {
		return nil, errNoList
	}
	unnamed := false
	for i := range items {
		switch keyOf(&items[i]) {
		case missing.Value:
			return &items[i], nil
		case "":
			unnamed = true
		}
	}
	return nil, notListed(missing, unnamed)
}

// notListed is missing, unless an entry without the key could be the object.
func notListed(missing *NotFoundError, unnamed bool) error {
	if unnamed {
		return fmt.Errorf("an entry of the list has no %s, so %q may be on it", missing.Attr, missing.Value)
	}
	return missing
}

// deleteResource deletes one object. The empty object is the request body the
// controller expects; nothing in the response is worth decoding.
func deleteResource(ctx context.Context, c *ApiClient, path string) error {
	return confirmGone(ctx, c, c.do(ctx, http.MethodDelete, path, struct{}{}, nil), path)
}

// deleteSingleton deletes an object that has no id. It is not repeated when it
// may have been done, as that could delete a successor.
func deleteSingleton(ctx context.Context, c *ApiClient, path string) error {
	err := c.writeFresh(ctx, http.MethodDelete, path, func() (any, error) { return struct{}{}, nil }, nil)
	return confirmMissing(err, "", func() error {
		stored, err := bareList[json.RawMessage](ctx, c, path)
		if err == nil {
			_, err = onlyElement(stored)
		}
		return err
	})
}

// emptyIfNil renders a nil slice as an empty one.
//
// Used by generated MarshalJSON for slices that serialize unconditionally: an
// empty list has to reach the wire to clear the value, but a caller that
// never touched the field holds nil, which marshals as null. The controller
// rejects null where it expects an array -- measured on APGroup.device_macs
// and Device.port_overrides by TestIntegrationNullWrites.
func emptyIfNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
