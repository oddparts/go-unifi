package unifi

import "oddparts.dev/go-unifi/unifi/types"

func emptyBoolToTrue(b *bool) bool {
	if b == nil {
		return true
	}
	return *b
}

// value reads an optional field, the zero value when it is unset.
func value[T any](v *T) T {
	if v == nil {
		var zero T
		return zero
	}
	return *v
}

// nonZero drops a pointer to a zero value, so omitempty leaves it out.
func nonZero[T comparable](v *T) *T {
	var zero T
	if v != nil && *v == zero {
		return nil
	}
	return v
}

// orZero is a pointer to the zero value for an unset field.
func orZero[T any](v *T) *T {
	if v == nil {
		return new(T)
	}
	return v
}

// boolPtrValue resolves a tolerant *types.Bool into a *bool, preserving the
// distinction between an absent field (nil) and an explicit false.
func boolPtrValue(b *types.Bool) *bool {
	if b == nil {
		return nil
	}
	v := b.Bool()
	return &v
}
