package cmp_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/stretchr/testify/assert"
)

func TestComparable_Slice_Scalar_Integer(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}
	for _, pair := range testtypes.UniquePairsSlicePrimitiveIntegerZeroValues {
		// Slice of integer primitives are comparable to all slice of integer
		// size and sign when no options provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				exp: true,
			},
		)
		// Or when no convert option is provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				opts: []cmp.Option{cmp.NoConvert},
				exp:  true,
			},
		)
		// But not when no cast option is provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
	}

	// Slice of string primitives can be compared to slice of integer
	// primitives as long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []int{1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []int{1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []int{1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []int{1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []int{1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []int{1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Slice of float primitives can be compared to slice of integer primitives
	// as long as the no cast option is not passed.
	cases = append(
		cases,
		tc{
			a: []float32{float32(1)}, b: []int{1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []float32{float32(1)}, b: []int{1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []float32{float32(1)}, b: []int{1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []float64{float64(1)}, b: []int{1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []float64{float64(1)}, b: []int{1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []float64{float64(1)}, b: []int{1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Slice of bool primitives can be compared to slice of integer primitives
	// as long as neither the no cast or no convert options are provided.
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []int{1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []int{1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []int{1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	assert := assert.New(t)
	for _, c := range cases {
		got := cmp.Comparable(c.a, c.b, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.a, c.a, c.b, c.b, c.opts.String(),
			),
		)
		// Comparable is transitive, so reverse the argument order and verify
		// same result.
		got = cmp.Comparable(c.b, c.a, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.b, c.b, c.a, c.a, c.opts.String(),
			),
		)
	}
}

func TestComparable_Slice_Scalar_Float(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}
	for _, pair := range testtypes.UniquePairsSlicePrimitiveFloatZeroValues {
		// slice of float primitives are comparable to all slice of float sizes
		// when no options provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				exp: true,
			},
		)
		// Or when no convert option is provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				opts: []cmp.Option{cmp.NoConvert},
				exp:  true,
			},
		)
		// But not when no cast option is provided.
		cases = append(
			cases,
			tc{
				a: pair[0], b: pair[1],
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
	}

	// Slice of string primitives can be compared to slice offloat primitives
	// as long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float32{float32(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float32{float32(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float64{float64(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []string{"1"}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float64{float64(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("1")}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Slice of integer primitives can be compared to slice of float primitives
	// as long as the no cast option is not passed.
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float32{float32(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float64{float64(1)},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []int{0}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Slice of bool primitives can never be compared to slice of float
	// primitives.
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float32{float32(1)},
			exp: false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float32{float32(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float64{float64(1)},
			exp: false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []float64{float64(1)},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	assert := assert.New(t)
	for _, c := range cases {
		got := cmp.Comparable(c.a, c.b, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.a, c.a, c.b, c.b, c.opts.String(),
			),
		)
		// Comparable is transitive, so reverse the argument order and verify
		// same result.
		got = cmp.Comparable(c.b, c.a, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.b, c.b, c.a, c.a, c.opts.String(),
			),
		)
	}
}

func TestComparable_Slice_Scalar_String(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Slice of non-uint8 integer primitives can be compared to slice of string
	// primitives as long as neither the no cast option or no convert options
	// are passed.
	//
	// The reason it is not possible to compare []uint8 to []string is because
	// []uint8 is intepreted as a string when the other subject being compared
	// is a string or bytearray. And comparing a slice to a scalar is not
	// allowed.
	allowedIntegerSliceZeroValues := []any{
		[]int{0},
		[]int8{0},
		[]int16{0},
		[]int32{0},
		[]int64{0},
		[]uint{0},
		[]uint16{0},
		[]uint32{0},
		[]uint64{0},
	}
	for _, izv := range allowedIntegerSliceZeroValues {
		cases = append(
			cases,
			tc{
				a: izv, b: []string{"0"},
				exp: true,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: []string{"0"},
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: []string{"0"},
				opts: []cmp.Option{cmp.NoConvert},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: [][]byte{[]byte("0")},
				exp: true,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: [][]byte{[]byte("0")},
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: [][]byte{[]byte("0")},
				opts: []cmp.Option{cmp.NoConvert},
				exp:  false,
			},
		)
	}

	// Slice of byte array primitives can always be compared to slice of string
	// primitives.
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("foo")}, b: []string{"foo"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("foo")}, b: []string{"foo"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: [][]byte{[]byte("foo")}, b: []string{"foo"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Slice of bool primitives can be compared to slice of string primitives
	// only when neither the no cast or no convert options are provided.
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []string{"false"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []string{"false"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: []string{"false"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: [][]byte{[]byte("false")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: [][]byte{[]byte("false")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []bool{false}, b: [][]byte{[]byte("false")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	assert := assert.New(t)
	for _, c := range cases {
		got := cmp.Comparable(c.a, c.b, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.a, c.a, c.b, c.b, c.opts.String(),
			),
		)
		// Comparable is transitive, so reverse the argument order and verify
		// same result.
		got = cmp.Comparable(c.b, c.a, c.opts...)
		assert.Equal(
			c.exp, got,
			fmt.Sprintf(
				"expected %t for %v (%T) and %v (%T) "+
					"comparable using options %s",
				c.exp, c.b, c.b, c.a, c.a, c.opts.String(),
			),
		)
	}
}

func TestCompare_Slice_Scalar_Convert(t *testing.T) {
	assert := assert.New(t)

	// Slices of integers, floats and numeric strings are converted to slices
	// of a comparable type.
	i42 := []int{42}
	i43 := []int{43}
	u42 := []uint{42}
	u43 := []uint{43}
	s42 := []string{"42"}
	s43 := []string{"43"}
	ba42 := [][]byte{[]byte("42")}
	ba43 := [][]byte{[]byte("43")}
	f32_42 := []float32{42}
	f32_43 := []float32{43}
	f64_42 := []float64{42}
	f64_43 := []float64{43}

	pairs := [][2]any{
		{i42, i43},
		{i42, u43},
		{i42, s43},
		{i42, ba43},
		{i42, f32_43},
		{i42, f64_43},

		{u42, i43},
		{u42, u43},
		{u42, s43},
		{u42, ba43},
		{u42, f32_43},
		{u42, f64_43},

		{s42, i43},
		{s42, u43},
		{s42, s43},
		{s42, ba43},
		{s42, f32_43},
		{s42, f64_43},

		{ba42, i43},
		{ba42, u43},
		{ba42, s43},
		{ba42, ba43},
		{ba42, f32_43},
		{ba42, f64_43},

		{f32_42, i43},
		{f32_42, u43},
		{f32_42, s43},
		{f32_42, ba43},
		{f32_42, f32_43},
		{f32_42, f64_43},

		{f64_42, i43},
		{f64_42, u43},
		{f64_42, s43},
		{f64_42, ba43},
		{f64_42, f32_43},
		{f64_42, f64_43},
	}
	for _, pair := range pairs {
		a := pair[0]
		b := pair[1]
		assert.Equal(
			-1,
			cmp.Compare(a, b),
			fmt.Sprintf(
				"expected Compare %v (%T) and "+
					"%v (%T) to return -1",
				a, a, b, b,
			),
		)
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(
			1,
			cmp.Compare(b, a),
			fmt.Sprintf(
				"expected Compare %v (%T) and "+
					"%v (%T) to return 1",
				b, b, a, a,
			),
		)
	}

	// When one of the things being compared is a slice of bool and the other
	// thing is a slice of string or integer, Compare uses bool-sort logic.
	i0 := []int{0}
	i1 := []int{1}
	u0 := []uint{0}
	u1 := []uint{1}

	assert.Equal(-1, cmp.Compare([]bool{false}, i1))
	assert.Equal(1, cmp.Compare(i1, []bool{false}))
	assert.Equal(0, cmp.Compare([]bool{false}, i0))
	assert.Equal(0, cmp.Compare(i0, []bool{false}))
	assert.Equal(1, cmp.Compare([]bool{true}, i0))
	assert.Equal(-1, cmp.Compare(i0, []bool{true}))

	assert.Equal(-1, cmp.Compare([]bool{false}, u1))
	assert.Equal(1, cmp.Compare(u1, []bool{false}))
	assert.Equal(0, cmp.Compare([]bool{false}, u0))
	assert.Equal(0, cmp.Compare(u0, []bool{false}))
	assert.Equal(1, cmp.Compare([]bool{true}, u0))
	assert.Equal(-1, cmp.Compare(u0, []bool{true}))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare([]bool{true}, []string{sTruthy}))
		assert.Equal(-1, cmp.Compare([]bool{false}, []string{sTruthy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare([]string{sTruthy}, []bool{false}))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare([]bool{false}, []string{sFalsy}))
		assert.Equal(1, cmp.Compare([]bool{true}, []string{sFalsy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare([]string{sFalsy}, []bool{true}))
	}
}

func TestEqual_Slice_Scalar_Convert(t *testing.T) {
	assert := assert.New(t)

	// Slices of integers, floats and numeric strings are converted to slices
	// of a comparable type.
	i42 := []int{42}
	i43 := []int{43}
	u42 := []uint{42}
	u43 := []uint{43}
	s42 := []string{"42"}
	s43 := []string{"43"}
	ba42 := [][]byte{[]byte("42")}
	ba43 := [][]byte{[]byte("43")}
	f32_42 := []float32{42}
	f32_43 := []float32{43}
	f64_42 := []float64{42}
	f64_43 := []float64{43}

	pairs := [][2]any{
		{i42, i43},
		{i42, u43},
		{i42, s43},
		{i42, ba43},
		{i42, f32_43},
		{i42, f64_43},

		{u42, i43},
		{u42, u43},
		{u42, s43},
		{u42, ba43},
		{u42, f32_43},
		{u42, f64_43},

		{s42, i43},
		{s42, u43},
		{s42, s43},
		{s42, ba43},
		{s42, f32_43},
		{s42, f64_43},

		{ba42, i43},
		{ba42, u43},
		{ba42, s43},
		{ba42, ba43},
		{ba42, f32_43},
		{ba42, f64_43},

		{f32_42, i43},
		{f32_42, u43},
		{f32_42, s43},
		{f32_42, ba43},
		{f32_42, f32_43},
		{f32_42, f64_43},

		{f64_42, i43},
		{f64_42, u43},
		{f64_42, s43},
		{f64_42, ba43},
		{f64_42, f32_43},
		{f64_42, f64_43},
	}
	for _, pair := range pairs {
		a := pair[0]
		b := pair[1]
		assert.False(
			cmp.Equal(a, b),
			fmt.Sprintf(
				"expected Equal %v (%T) and "+
					"%v (%T) to return false",
				a, a, b, b,
			),
		)
		// Equal is transitive, so if we reverse the arguments we should
		// get the same result.
		assert.False(
			cmp.Equal(b, a),
			fmt.Sprintf(
				"expected Equal %v (%T) and "+
					"%v (%T) to return false",
				b, b, a, a,
			),
		)
	}

	// When one of the things being compared is a slice of bool and the other
	// thing is a slice of string or integer, Compare uses bool-sort logic.
	i0 := []int{0}
	i1 := []int{1}
	u0 := []uint{0}
	u1 := []uint{1}

	assert.True(cmp.Equal([]bool{false}, i0))
	assert.True(cmp.Equal(i0, []bool{false}))
	assert.False(cmp.Equal([]bool{true}, i0))
	assert.False(cmp.Equal(i0, []bool{true}))
	assert.True(cmp.Equal([]bool{true}, i1))
	assert.True(cmp.Equal(i1, []bool{true}))
	assert.False(cmp.Equal([]bool{false}, i1))
	assert.False(cmp.Equal(i1, []bool{false}))

	assert.True(cmp.Equal([]bool{false}, u0))
	assert.True(cmp.Equal(u0, []bool{false}))
	assert.False(cmp.Equal([]bool{true}, u0))
	assert.False(cmp.Equal(u0, []bool{true}))
	assert.True(cmp.Equal([]bool{true}, u1))
	assert.True(cmp.Equal(u1, []bool{true}))
	assert.False(cmp.Equal([]bool{false}, u1))
	assert.False(cmp.Equal(u1, []bool{false}))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.True(cmp.Equal([]bool{true}, []string{sTruthy}))
		assert.False(cmp.Equal([]bool{false}, []string{sTruthy}))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal([]string{sTruthy}, []bool{false}))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.True(cmp.Equal([]bool{false}, []string{sFalsy}))
		assert.False(cmp.Equal([]bool{true}, []string{sFalsy}))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal([]string{sFalsy}, []bool{true}))
	}
}
