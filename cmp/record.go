package cmp

import (
	"slices"

	"github.com/jaypipes/delta/types"
	"github.com/samber/lo"
)

// comparableRecords returns true if the two supplied records are comparable
// per the supplied Options.
//
// Any type definition arguments will have already been resolved to their
// underlying primitives.
func comparableRecords(a any, b any, opts Options) bool {
	aIsMap := types.IsMap(a)
	bIsMap := types.IsMap(b)
	if aIsMap && bIsMap {
		return comparableMaps(a, b, opts)
	}
	return false
}

func comparableMaps(a any, b any, opts Options) bool {
	aKeyType := types.MapKeyType(a)
	bKeyType := types.MapKeyType(b)

	if !comparableTypes(aKeyType, bKeyType, opts) {
		return false
	}

	aValType := types.MapValueType(a)
	bValType := types.MapValueType(b)

	return comparableTypes(aValType, bValType, opts)
}

// compareRecords returns 0 if the value of the supplied records are equal per
// the supplied Options, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
func compareRecords(a any, b any, opts Options) int {
	aIsMap := types.IsMap(a)
	bIsMap := types.IsMap(b)
	if aIsMap && bIsMap {
		return compareMaps(a, b, opts)
	}
	//  TODO
	return 0
}

func compareMaps(a any, b any, opts Options) int {
	switch a := a.(type) {
	case map[string]string:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsStringString(a, b, opts)
		}
	}
	return 0
}

func compareMapsStringString(
	a map[string]string,
	b map[string]string,
	opts Options,
) int {
	akeys := lo.Keys(a)
	bkeys := lo.Keys(b)

	if len(akeys) < len(bkeys) {
		return -1
	} else if len(akeys) > len(bkeys) {
		return 1
	}

	slices.Sort(akeys)
	slices.Sort(bkeys)

	kcmp := slices.Compare(akeys, bkeys)
	if kcmp != 0 {
		return kcmp
	}

	for _, ak := range akeys {
		av := a[ak]
		bv := b[ak]
		vcmp := compareAny(av, bv, opts)
		if vcmp != 0 {
			return vcmp
		}
	}
	return 0
}

// equalRecords returns true if the two supplied records are equal per the
// supplied Options.
func equalRecords(a any, b any, opts Options) bool {
	// TODO
	return false
}
