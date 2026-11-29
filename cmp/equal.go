package cmp

import (
	"github.com/jaypipes/delta/types"
)

// Equal returns true if the value of a and b are equal per the supplied
// Options, false otherwise.
//
// If a and b are not comparable per the supplied Options, returns false.
//
// Callers should use [Comparable] with the same Options to check that two
// subjects are comparable before calling Equal.
//
// Callers should use [EqualComparable] for a function that returns both
// equality and comparability.
func Equal(a any, b any, opts ...Option) bool {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	return equal(a, b, o)
}

// EqualComparable returns two bools. The first bool indicates whether the
// value of a and b are equal per the supplied Options. The second bool
// indicates whether a and b were comparable per the supplied Options.
func EqualComparable(a any, b any, opts ...Option) (bool, bool) {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	if !Comparable(a, b, opts...) {
		return false, false
	}
	return equal(a, b, o), true
}

// equal returns true if the two comparable subjects are equal per
// the supplied Options.
func equal(a any, b any, opts Options) bool {
	// two nils are always equal.
	if a == nil && b == nil {
		return true
	}
	// conversely, if only one of the two subjects is nil, they cannot be
	// equal.
	if a == nil || b == nil {
		return false
	}

	aIsPrim := types.IsPrimitive(a)
	bIsPrim := types.IsPrimitive(b)

	if aIsPrim && bIsPrim {
		return equalScalars(a, b, opts)
	}

	aIsTD := types.IsTypeDef(a)
	bIsTD := types.IsTypeDef(b)

	ar := a
	br := b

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

	// Note that a `[]byte` or a type definition over `[]byte` is comparable to
	// slices of scalars AND scalars themselves. Which is why we use the below
	// switch logic to handle comparisons between byte arrays, standard scalars
	// and slices.

	aIsBA := types.IsByteArray(ar)
	bIsBA := types.IsByteArray(br)

	if aIsBA && bIsBA {
		return equalSlices(ar, br, opts)
	}

	aIsScalar := types.IsScalar(ar)
	bIsScalar := types.IsScalar(br)

	switch {
	case aIsBA && bIsScalar:
		return equalScalars(ar, br, opts)
	case bIsBA && aIsScalar:
		return equalScalars(ar, br, opts)
	case aIsScalar && bIsScalar:
		return equalScalars(ar, br, opts)
	case aIsScalar || bIsScalar:
		// You cannot compare a scalar to a non scalar, so if only one argument
		// is a scalar, we don't need to go any further.
		return false
	}

	aIsSlice := types.IsSlice(ar)
	bIsSlice := types.IsSlice(br)

	if aIsSlice && bIsSlice {
		return equalSlices(ar, br, opts)
	}

	if aIsSlice || bIsSlice {
		// You cannot compare a slice to a non slice, so if only one argument
		// is a slice, we don't need to go any further.
		return false
	}

	// If we get here, both a and b must be Record types.
	return equalRecords(ar, br, opts)
}
