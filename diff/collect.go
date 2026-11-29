package diff

import (
	"github.com/jaypipes/delta/cmp"
	"github.com/jaypipes/delta/diff/fieldpath"
	"github.com/jaypipes/delta/types"
)

// CollectAt recursively adds any detected differences in the supplied values
// to the Delta, adding a nested field path for each level of nested map or
// struct values examined.
//
// The supplied subject values represent the contents of a field at the
// supplied field path. Therefore, if a is nil and b is not nil, that indicates
// the kind of difference is additive. If a is not nil and b is nil, the kind
// of difference is subtractive. If both a and b is not nil, any difference
// kind is mutative.
func (d *Delta) CollectAt(
	fp fieldpath.FieldPath,
	a any,
	b any,
	opts ...cmp.Option,
) {
	differ, ok := a.(Differ)
	if ok {
		other := differ.Diff(b)
		d.ExtendAt(fp, other)
		return
	}

	// First handle `nil`.
	//
	// NOTE(jaypipes): `nil` is not the same an interface referencing nil.
	//
	// If both a and b are `nil` there is no difference to collect.
	//
	// If a is `nil` and b is not `nil`, this indicates an additiive
	// difference.
	//
	// If a is not `nil` and b is `nil`, this indicates a subtractive
	// difference.
	if a == nil {
		if b == nil {
			// No difference... so just return.
			return
		}
		// the `b` thing has a value. the `a` thing does not, so this is an
		// additive difference.
		d.Push(
			Difference{
				Kind:      DifferenceAdd,
				FieldPath: fp,
				From:      nil,
				To:        b,
			},
		)
		return
	} else {
		if b == nil {
			// the `a` thing has a value. the `b` thing does not, so this is a
			// removing difference.
			d.Push(
				Difference{
					Kind:      DifferenceRemove,
					FieldPath: fp,
					From:      a,
					To:        nil,
				},
			)
			return
		}
	}

	aIsPrim := types.IsPrimitive(a)
	bIsPrim := types.IsPrimitive(b)

	if aIsPrim && bIsPrim {
		if cmp.Equal(a, b, opts...) {
			// No difference... so just return.
			return
		}
		d.Push(
			Difference{
				Kind:      DifferenceModify,
				FieldPath: fp,
				From:      a,
				To:        b,
			},
		)
		return
	}

	o := cmp.Options{}
	for _, opt := range opts {
		opt(&o)
	}

	aIsTD := types.IsTypeDef(a)
	bIsTD := types.IsTypeDef(b)

	ar := a
	br := b

	if aIsTD || bIsTD {
		if o.NoResolveTypeDef {
			d.Push(
				Difference{
					Kind:      DifferenceType,
					FieldPath: fp,
					From:      a,
					To:        b,
				},
			)
			return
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
		if cmp.Equal(a, b, opts...) {
			// No difference... so just return.
			return
		}
		d.Push(
			Difference{
				Kind:      DifferenceModify,
				FieldPath: fp,
				From:      a,
				To:        b,
			},
		)
		return
	}

	aIsScalar := types.IsScalar(ar)
	bIsScalar := types.IsScalar(br)

	switch {
	case
		aIsBA && bIsScalar ||
			bIsBA && aIsScalar ||
			aIsScalar && bIsScalar:
		if cmp.Equal(a, b, opts...) {
			// No difference... so just return.
			return
		}
		d.Push(
			Difference{
				Kind:      DifferenceModify,
				FieldPath: fp,
				From:      a,
				To:        b,
			},
		)
		return
	case aIsScalar || bIsScalar:
		// You cannot compare a scalar to a non scalar, so if only one argument
		// is a scalar, we don't need to go any further.
		d.Push(
			Difference{
				Kind:      DifferenceType,
				FieldPath: fp,
				From:      a,
				To:        b,
			},
		)
		return
	}

	aIsSlice := types.IsSlice(ar)
	bIsSlice := types.IsSlice(br)

	if aIsSlice && bIsSlice {
		d.collectSliceDifferences(fp, ar, br, o)
		return
	}

	if aIsSlice || bIsSlice {
		// We cannot compare a slice to a non-slice
		d.Push(
			Difference{
				Kind:      DifferenceType,
				FieldPath: fp,
				From:      a,
				To:        b,
			},
		)
		return
	}

	d.collectRecordDifferences(fp, ar, br, o)
}
