package cmp

import (
	"github.com/jaypipes/delta/types"
)

// Comparable returns true if the two supplied things are comparable according
// to any supplied options.
func Comparable(a any, b any, opts ...Option) bool {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	return comparableAny(a, b, o)
}

func comparableAny(a any, b any, opts Options) bool {
	ar := a
	br := b

	aIsTD := types.IsTypeDef(a)
	bIsTD := types.IsTypeDef(b)

	if aIsTD || bIsTD {
		if opts.NoResolveTypeDef {
			return false
		}
		if aIsTD {
			ar = types.ResolveTypeDef(a)
		}
		if bIsTD {
			br = types.ResolveTypeDef(b)
		}
	}

	if !typeComparable(ar) || !typeComparable(br) {
		return false
	}

	// We compare nils specially, so if either argument is nil and the other
	// argument type is comparable, the pair is comparable.
	if ar == nil || br == nil {
		return true
	}

	aIsScalar := types.IsScalar(ar)
	bIsScalar := types.IsScalar(br)

	if aIsScalar && bIsScalar {
		return comparableScalars(ar, br, opts)
	}

	// Note that a `[]byte` or a type definition over `[]byte` is comparable to
	// slices of scalars AND scalars themselves. Which is why we use the below
	// switch logic to handle comparisons between byte arrays, standard scalars
	// and slices.

	aIsBA := types.IsByteArray(ar)
	bIsBA := types.IsByteArray(br)

	if aIsBA && bIsBA {
		return true
	}
	if aIsBA {
		return comparableToByteArray(br, opts)
	}
	if bIsBA {
		return comparableToByteArray(ar, opts)
	}
	if aIsScalar || bIsScalar {
		// You cannot compare a scalar to a non scalar, so if only one argument
		// is a scalar, we don't need to go any further.
		return false
	}

	aIsSlice := types.IsSlice(ar)
	bIsSlice := types.IsSlice(br)

	if aIsSlice && bIsSlice {
		return comparableSlices(ar, br, opts)
	}
	if aIsSlice || bIsSlice {
		// You cannot compare a slice to a non slice, so if only one argument
		// is a slice, we don't need to go any further.
		return false
	}

	// If we get here, both a and b must be Record types.
	return comparableRecords(ar, br, opts)
}

// typeComparable returns true if the supplied subject is comparable to anything
// else.
//
// Any type definition arguments will have already been resolved to their
// underlying primitives.
func typeComparable(subject any) bool {
	if subject == nil || types.IsScalar(subject) || types.IsRecord(subject) {
		return true
	}
	if !types.IsSlice(subject) {
		return true
	}
	el := types.SliceElementZeroValue(subject)
	if el == nil {
		return false
	}
	return typeComparable(el)
}
