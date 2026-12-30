package unifi

import (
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
// the collection does not hold exactly one. Reading one v1 object means asking
// for a collection and insisting it came back with one thing in it.
func onlyElement[T any](items []T) (*T, error) {
	if len(items) != 1 {
		return nil, &NotFoundError{}
	}
	return &items[0], nil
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
// by id, or a create.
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
	created, err := envelopeOne[T](ctx, c, method, path, body)
	if err != nil {
		return nil, err
	}
	if idOf(created) == "" {
		return nil, fmt.Errorf("%w: %s %s answered with no _id", ErrCreateNotStored, method, path)
	}
	return created, nil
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
	if err := c.do(ctx, http.MethodGet, path, nil, &resp, query...); err != nil {
		return nil, err
	}
	return resp, nil
}

// bareOne issues a v2 request whose body is the object itself.
func bareOne[T any](ctx context.Context, c *ApiClient, method, path string, body any) (*T, error) {
	var resp T
	if err := c.do(ctx, method, path, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// rawFindByID reads one v2 object exactly as the controller stores it. The
// id sits in _id on most collections and in id on a few, so either matches.
func rawFindByID(ctx context.Context, c *ApiClient, listPath, id string) (json.RawMessage, error) {
	if id == "" {
		return nil, errEmptyID
	}
	var items []json.RawMessage
	if err := c.do(ctx, http.MethodGet, listPath, nil, &items); err != nil {
		return nil, err
	}
	for _, raw := range items {
		var ids struct {
			UnderscoreID string `json:"_id"`
			ID           string `json:"id"`
		}
		if json.Unmarshal(raw, &ids) == nil && (ids.UnderscoreID == id || ids.ID == id) {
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
