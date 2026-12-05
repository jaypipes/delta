package cmp

import (
	"github.com/jaypipes/delta/types"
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

// compareRecords returns 0 if the value of the supplied records are equal per
// the supplied Options, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
func compareRecords(a any, b any, opts Options) int {
	aIsMap := types.IsMap(a)
	bIsMap := types.IsMap(b)
	if aIsMap && bIsMap {
		if !comparableMaps(a, b, opts) {
			return 0
		}
		return compareMaps(a, b, opts)
	}
	//  TODO
	return 0
}

// equalRecords returns true if the two supplied records are equal per the
// supplied Options.
func equalRecords(a any, b any, opts Options) bool {
	aIsMap := types.IsMap(a)
	bIsMap := types.IsMap(b)
	if aIsMap && bIsMap {
		if !comparableMaps(a, b, opts) {
			return false
		}
		return equalMaps(a, b, opts)
	}
	// TODO
	return false
}
