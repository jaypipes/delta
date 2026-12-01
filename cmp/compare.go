package cmp

import "github.com/jaypipes/delta/types"

// Compare returns 0 if the value of a and b are equal per the supplied
// Options, -1 if the value of a is less than b and 1 if the value of a is
// greater than b.
//
// If a and b are not comparable per the supplied Options, returns 0. This is
// to enforce the transitive property of Compare, which ensures that if
// Compare(a, b) yields -1, then Compare(b, a) must yield 1. Callers should use
// [Comparable] to check that two subjects are comparable before calling
// Compare.
//
// Note that for bool primitives, if a is true and b is false, Compare returns
// 1. if a is false and b is true, returns -1.
func Compare(a any, b any, opts ...Option) int {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	return compareAny(a, b, o)
}

func compareAny(a any, b any, opts Options) int {
	ar := a
	br := b

	aIsTD := types.IsTypeDef(a)
	bIsTD := types.IsTypeDef(b)

	if aIsTD || bIsTD {
		if opts.NoResolveTypeDef {
			return 0
		}
		if aIsTD {
			ar = types.ResolveTypeDef(a)
		}
		if bIsTD {
			br = types.ResolveTypeDef(b)
		}
	}

	if !typeComparable(ar) || !typeComparable(br) {
		return 0
	}
	if ar == nil && br == nil {
		return 0
	}
	if ar == nil {
		return -1
	}
	if br == nil {
		return 1
	}

	aIsScalar := types.IsScalar(ar)
	bIsScalar := types.IsScalar(br)

	if aIsScalar && bIsScalar {
		return compareScalars(ar, br, opts)
	}

	// Note that a `[]byte` or a type definition over `[]byte` is comparable to
	// slices of scalars AND scalars themselves. Which is why we use the below
	// switch logic to handle comparisons between byte arrays, standard scalars
	// and slices.

	aIsBA := types.IsByteArray(ar)
	bIsBA := types.IsByteArray(br)

	if aIsBA && bIsBA {
		return compareScalars(ar, br, opts)
	}

	switch {
	case aIsBA && bIsScalar:
		return compareScalars(ar, br, opts)
	case bIsBA && aIsScalar:
		return compareScalars(ar, br, opts)
	case aIsScalar || bIsScalar:
		// You cannot compare a scalar to a non scalar, so if only one argument
		// is a scalar, we don't need to go any further.
		return 0
	}

	aIsSlice := types.IsSlice(ar)
	bIsSlice := types.IsSlice(br)

	if aIsSlice && bIsSlice {
		return compareSlices(ar, br, opts)
	}
	if aIsSlice || bIsSlice {
		// You cannot compare a slice to a non slice, so if only one argument
		// is a slice, we don't need to go any further.
		return 0
	}

	// If we get here, both a and b must be Record types.
	return compareRecords(ar, br, opts)
}
