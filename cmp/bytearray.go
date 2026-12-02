package cmp

import (
	"github.com/jaypipes/delta/types"
)

// comparableToByteArray returns true if the supplied thing is comparable to
// `[]byte` per the supplied Options. subject should have already been resolved
// to its underlying primitive.
func comparableToByteArray(subject any, opts Options) bool {
	if subject == nil {
		return true
	}
	if types.IsPrimitiveString(subject) || types.IsPrimitiveByteArray(subject) {
		return true
	}
	if opts.NoCast {
		return false
	}
	if types.IsPrimitive(subject) {
		return !opts.NoConvert
	}
	// As long as NoCast isn't provided, we can compare []uint8 to a slice of
	// any primitive integer.
	return types.IsSliceInteger(subject)
}
