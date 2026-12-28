package types

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
)

type optState uint8

const (
	optUnset optState = iota
	optSet
	optNull
	optDelete
)

// deleteMarker stands for Delete until a write consumes it. It is random per
// process so no caller string can collide with it.
var deleteMarker = "unifi-delete-" + rand.Text()

// Opt is one member of a patch: unset, a value, an explicit null, or the
// removal of the stored key. Tag it `omitzero` so that unset stays off the wire.
type Opt[T any] struct {
	state optState
	v     T
}

// Set writes v, zero values included.
func Set[T any](v T) Opt[T] { return Opt[T]{state: optSet, v: v} }

// Null writes an explicit null.
func Null[T any]() Opt[T] { return Opt[T]{state: optNull} }

// Delete removes the key from the stored object. Only writes that replace the
// whole object can express it; merging writes refuse it.
func Delete[T any]() Opt[T] { return Opt[T]{state: optDelete} }

// IsZero reports whether the member is unset.
func (o Opt[T]) IsZero() bool { return o.state == optUnset }

// Get returns the value, and false unless one was Set.
func (o Opt[T]) Get() (T, bool) { return o.v, o.state == optSet }

// MarshalJSON implements json.Marshaler.
func (o Opt[T]) MarshalJSON() ([]byte, error) { return marshalOpt(o.state, o.v) }

// OptSlice is Opt for arrays, where setting nil means an empty array.
type OptSlice[T any] struct {
	state optState
	v     []T
}

// SetSlice writes v; nil is written as [], never null.
func SetSlice[T any](v []T) OptSlice[T] {
	if v == nil {
		v = []T{}
	}
	return OptSlice[T]{state: optSet, v: v}
}

// NullSlice writes an explicit null.
func NullSlice[T any]() OptSlice[T] { return OptSlice[T]{state: optNull} }

// DeleteSlice is Delete for an array member.
func DeleteSlice[T any]() OptSlice[T] { return OptSlice[T]{state: optDelete} }

// IsZero reports whether the member is unset.
func (o OptSlice[T]) IsZero() bool { return o.state == optUnset }

// Get returns the slice, and false unless one was set.
func (o OptSlice[T]) Get() ([]T, bool) { return o.v, o.state == optSet }

// MarshalJSON implements json.Marshaler.
func (o OptSlice[T]) MarshalJSON() ([]byte, error) { return marshalOpt(o.state, o.v) }

func marshalOpt(state optState, v any) ([]byte, error) {
	switch state {
	case optSet:
		return json.Marshal(v)
	case optDelete:
		return json.Marshal(deleteMarker)
	default:
		return []byte("null"), nil
	}
}

// HasDelete reports whether an encoded patch carries a Delete at any depth.
func HasDelete(body []byte) bool { return bytes.Contains(body, []byte(deleteMarker)) }

// IsDelete reports whether an encoded value is itself a Delete.
func IsDelete(raw json.RawMessage) bool { return string(raw) == `"`+deleteMarker+`"` }
