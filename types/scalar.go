package types

import "reflect"

// IsScalar returns true if the supplied subject belongs to the Scalar type
// category.
//
// The Scalar type category encompasses all built-in Go types that are
// primitives (see [IsPrimitive]) and anything that is a Go type definition
// over a primitive (see [IsTypeDefPrimitive])
//
// Note `nil` is not a Scalar.
func IsScalar(subject any) bool {
	return IsPrimitive(subject) || IsTypeDefPrimitive(subject)
}

// IsScalarKind returns true if the supplied [reflect.Kind] is a scalar.
func IsScalarKind(subject reflect.Kind) bool {
	switch subject {
	case
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.String:
		return true
	default:
		return false
	}
}
