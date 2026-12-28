package unifi

import "oddparts.dev/go-unifi/unifi/types"

// Opt is one member of a patch; see types.Opt.
type Opt[T any] = types.Opt[T]

// OptSlice is one array member of a patch; see types.OptSlice.
type OptSlice[T any] = types.OptSlice[T]

// Set writes v, zero values included.
func Set[T any](v T) Opt[T] { return types.Set(v) }

// Null writes an explicit null.
func Null[T any]() Opt[T] { return types.Null[T]() }

// Delete removes the key from the stored object.
func Delete[T any]() Opt[T] { return types.Delete[T]() }

// SetSlice writes v; nil is written as [].
func SetSlice[T any](v []T) OptSlice[T] { return types.SetSlice(v) }

// NullSlice writes an explicit null.
func NullSlice[T any]() OptSlice[T] { return types.NullSlice[T]() }

// DeleteSlice removes the array's key from the stored object.
func DeleteSlice[T any]() OptSlice[T] { return types.DeleteSlice[T]() }
