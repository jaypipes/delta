package diff_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	"github.com/jaypipes/delta/diff"
	"github.com/jaypipes/delta/diff/fieldpath"
	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/stretchr/testify/assert"
)

func TestDiff_Invariants(t *testing.T) {
	f := func() {}
	c := make(chan struct{}, 1)
	notComparable := [][2]any{
		// func and channel types are not comparable and supplying even the
		// exact same func or channel as both arguments to Equal will return
		// false.
		{f, 1},
		{f, f},
		{c, 1},
		{c, c},
		// even if the other argument is nil...
		{nil, c},
		{f, nil},
		// nil is not the same as a nil interface.
		{testtypes.NilInterface, testtypes.NotNilInterface},
		// scalars are not comparable with non-scalars regardless of supplied
		// options and therefore are never equal.
		{"1", []struct{ a int }{{1}}},
		{"1", []string{"1"}},
		{testtypes.MyIntType(1), []int{1}},
		{int(1), []testtypes.MyIntType{testtypes.MyIntType(0)}},
		{int(1), testtypes.MySliceIntType{0}},
		// Bool primitives can never be compared to float primitives.
		{true, float32(1)},
		{false, float64(1)},
		// You cannot compare a slice to a record
		{[]string{"1"}, struct{ a int }{1}},
		// You cannot compare a map to a struct
		{map[string]string{"a": "b"}, struct{ a int }{1}},
	}
	t.Run("not comparable", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range notComparable {
			a := pair[0]
			b := pair[1]

			for _, opt := range [][]cmp.Option{
				[]cmp.Option{}, // default opts...
				[]cmp.Option{cmp.NoResolveTypeDef},
				[]cmp.Option{cmp.NoCast},
				[]cmp.Option{cmp.NoConvert},
			} {
				d := diff.Diff(a, b, opt...)
				diffs := d.Differences()
				assert.Len(diffs, 1)
				assert.Equal(
					diff.DifferenceType, diffs[0].Kind,
					fmt.Sprintf(
						"expected Diff(a, b) to return DifferenceType "+
							"but returned %s. a: %v (%T) b: %v (%T) "+
							"options: %s",
						diffs[0].Kind, a, a, b, b, cmp.OptionList(opt),
					),
				)
			}
		}
	})

	// Diff(nil, nil) always returns an empty Delta.
	for _, opt := range [][]cmp.Option{
		[]cmp.Option{}, // default opts...
		[]cmp.Option{cmp.NoResolveTypeDef},
		[]cmp.Option{cmp.NoCast},
		[]cmp.Option{cmp.NoConvert},
	} {
		assert.Equal(t, diff.Delta{}, diff.Diff(nil, nil, opt...))
	}

	// Diff(nil, comparable) always returns a Delta with a single Difference of
	// DifferenceAdd kind containing the comparable argument in the To field.
	exp := diff.Delta{
		diff.Difference{
			FieldPath: fieldpath.FromString(""),
			Kind:      diff.DifferenceAdd,
			From:      nil,
			To:        1,
		},
	}
	for _, opt := range [][]cmp.Option{
		[]cmp.Option{}, // default opts...
		[]cmp.Option{cmp.NoResolveTypeDef},
		[]cmp.Option{cmp.NoCast},
		[]cmp.Option{cmp.NoConvert},
	} {
		assert.Equal(t, exp, diff.Diff(nil, 1, opt...))
	}

	// Diff(comparable, nil) always returns a Delta with a single Difference of
	// DifferenceRemove kind containing the comparable argument in the From
	// field.
	exp = diff.Delta{
		diff.Difference{
			FieldPath: fieldpath.FromString(""),
			Kind:      diff.DifferenceRemove,
			From:      1,
			To:        nil,
		},
	}
	for _, opt := range [][]cmp.Option{
		[]cmp.Option{}, // default opts...
		[]cmp.Option{cmp.NoResolveTypeDef},
		[]cmp.Option{cmp.NoCast},
		[]cmp.Option{cmp.NoConvert},
	} {
		assert.Equal(t, exp, diff.Diff(1, nil, opt...))
	}
}
