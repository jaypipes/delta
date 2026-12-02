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
		if types.IsMapStringString(a) && types.IsMapStringString(b) {
			return true
		}
		if types.IsMapStringAny(a) && types.IsMapStringAny(b) {
			return true
		}
	}
	// TODO
	return false
}

// compareRecords returns 0 if the value of the supplied records are equal per
// the supplied Options, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
func compareRecords(a any, b any, opts Options) int {
	//  TODO
	return 0
}

// equalRecords returns true if the two supplied records are equal per the
// supplied Options.
func equalRecords(a any, b any, opts Options) bool {
	// TODO
	return false
}
