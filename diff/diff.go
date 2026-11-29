package diff

import (
	"github.com/jaypipes/delta/cmp"
	"github.com/jaypipes/delta/diff/fieldpath"
)

// Diff returns a Delta representing the set of differences between two
// supplied things `a` and `b`.
//
// If `a` implements the `Differ` interface, then `Diff` will call
// `a.Diff(b)`.
func Diff(a any, b any, opts ...cmp.Option) Delta {
	differ, ok := a.(Differ)
	if ok {
		return differ.Diff(b, opts...)
	}
	d := Delta{}
	d.CollectAt(fieldpath.FromString(""), a, b, opts...)
	return d
}
