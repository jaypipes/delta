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
	if opts.NoCast || opts.NoConvert {
		return false
	}
	return types.IsPrimitive(subject) || types.IsSlicePrimitive(subject)
}
