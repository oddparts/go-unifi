package unifi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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

// readList reads a collection into resp. A 404 for the collection says nothing
// about an object in it.
func readList(ctx context.Context, c *ApiClient, path string, resp any, query []map[string]string) error {
	return notOfAnObject(c.do(ctx, http.MethodGet, path, nil, resp, query...))
}

// notOfAnObject turns a 404 for an endpoint into an error that does not say an
// object is missing.
func notOfAnObject(err error) error {
	var notFound *NotFoundError
	if !errors.As(err, &notFound) || notFound.api == nil {
		return err
	}
	api := notFound.api
	api.notObject = true
	return fmt.Errorf("%w (%d) for %s %s", api, api.Status, api.Method, api.Path)
}

// envelopeList reads a v1 collection.
func envelopeList[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	query ...map[string]string,
) ([]T, error) {
	var resp envelope[T]
	if err := readList(ctx, c, path, &resp, query); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// envelopeOne issues a v1 request that answers with exactly one object: a read
// by id.
func envelopeOne[T any](ctx context.Context, c *ApiClient, method, path string, body any) (*T, error) {
	var resp envelope[T]
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		return nil, err
	}
	return onlyElement(resp.Data)
}

// ErrCreateNotStored reports a create the controller acknowledged without
// storing. Network 11.0.104 does this for collections it no longer serves,
// among them dpiapp, dpigroup and the classic firewall rules: the POST
// answers rc ok and echoes the body, carrying no _id, and the collection
// stays empty.
var ErrCreateNotStored = errors.New("controller acknowledged the create but stored nothing")

// envelopeCreate issues a v1 create and insists on the id the controller
// assigned. A reply without one is not an object a caller can address
// again, so it is an error, not a success with an empty ID.
func envelopeCreate[T any](ctx context.Context, c *ApiClient, method, path string, body any, idOf func(*T) string) (*T, error) {
	var resp envelope[T]
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) != 1 || idOf(&resp.Data[0]) == "" {
		return nil, fmt.Errorf("%w: %s %s answered with no _id", ErrCreateNotStored, method, path)
	}
	return &resp.Data[0], nil
}

// envelopeUpdate issues a v1 PUT.
//
// A successful write does not always answer with the object it wrote: the UDM
// SE returns an empty data array. So an empty answer is re-read through reread
// rather than reported as NotFound.
func envelopeUpdate[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	body any,
	reread func() (*T, error),
) (*T, error) {
	var resp envelope[T]
	if err := c.do(ctx, http.MethodPut, path, body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return reread()
	}
	return onlyElement(resp.Data)
}

// bareList reads a v2 collection, whose body is the array itself.
func bareList[T any](
	ctx context.Context,
	c *ApiClient,
	path string,
	query ...map[string]string,
) ([]T, error) {
	var resp []T
	if err := readList(ctx, c, path, &resp, query); err != nil {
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
	if resp == nil && method == http.MethodGet {
		return nil, fmt.Errorf("the answer holds no object: GET %s", path)
	}
	return cmp.Or(resp, new(T)), nil
}

// rawFindByID reads one v2 object exactly as the controller stores it. The
// id sits in _id on most collections and in id on a few, so either matches.
func rawFindByID(ctx context.Context, c *ApiClient, listPath, id string) (json.RawMessage, error) {
	if id == "" {
		return nil, errEmptyID
	}
	items, err := notNull(bareList[json.RawMessage](ctx, c, listPath))
	if err != nil {
		return nil, err
	}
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
	}
	return nil, &NotFoundError{Attr: "_id", Value: id}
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
	if items == nil {
		return nil, errNoList
	}
	for i := range items {
		if idOf(&items[i]) == id {
			return &items[i], nil
		}
	}
	return nil, &NotFoundError{}
}

// deleteResource deletes one object. The empty object is the request body the
// controller expects; nothing in the response is worth decoding.
func deleteResource(ctx context.Context, c *ApiClient, path string) error {
	return c.do(ctx, http.MethodDelete, path, struct{}{}, nil)
}

// deleteSingleton deletes an object that has no id. It is not repeated when it
// may have been done, as that could delete a successor.
func deleteSingleton(ctx context.Context, c *ApiClient, path string) error {
	return c.writeFresh(ctx, http.MethodDelete, path, func() (any, error) { return struct{}{}, nil }, nil)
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
