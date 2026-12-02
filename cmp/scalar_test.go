package cmp_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/stretchr/testify/assert"
)

func TestComparable_Scalar_Integer(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}
	for _, pair := range testtypes.UniquePairsPrimitiveIntegerZeroValues {
		// integer primitives are comparable to all integer size and sign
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

	// String primitives can be compared to integer primitives as long as the
	// no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: "1", b: int(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: int(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: int(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: int(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: int(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: int(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Float primitives can be compared to integer primitives as long as the
	// no cast option is not passed.
	cases = append(
		cases,
		tc{
			a: float32(1), b: int(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: float32(1), b: int(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: float32(1), b: int(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: float64(1), b: int(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: float64(1), b: int(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: float64(1), b: int(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Bool primitives can be compared to integer primitives as long as neither
	// the no cast or no convert options are provided.
	cases = append(
		cases,
		tc{
			a: false, b: int(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: int(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: int(1),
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

func TestComparable_Scalar_Float(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}
	for _, pair := range testtypes.UniquePairsPrimitiveFloatZeroValues {
		// float primitives are comparable to all float sizes when no options
		// provided.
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

	// String primitives can be compared to float primitives as long as the
	// no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: "1", b: float32(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: float32(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: float32(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float32(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float32(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float32(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: float64(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: float64(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: "1", b: float64(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float64(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float64(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("1"), b: float64(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Integer primitives can be compared to float primitives as long as the no
	// cast option is not passed.
	cases = append(
		cases,
		tc{
			a: int(0), b: float32(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: int(0), b: float32(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: int(0), b: float32(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: int(0), b: float64(1),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: int(0), b: float64(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: int(0), b: float64(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Bool primitives can never be compared to float primitives.
	cases = append(
		cases,
		tc{
			a: false, b: float32(1),
			exp: false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: float32(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: float32(1),
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: float64(1),
			exp: false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: float64(1),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: float64(1),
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

func TestComparable_Scalar_String(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Integer primitives can be compared to string primitives as long as
	// neither the no cast option or no convert options are passed.
	for _, izv := range testtypes.PrimitiveIntegerZeroValues {
		cases = append(
			cases,
			tc{
				a: izv, b: "0",
				exp: true,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: "0",
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: "0",
				opts: []cmp.Option{cmp.NoConvert},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: []byte("0"),
				exp: true,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: []byte("0"),
				opts: []cmp.Option{cmp.NoCast},
				exp:  false,
			},
		)
		cases = append(
			cases,
			tc{
				a: izv, b: []byte("0"),
				opts: []cmp.Option{cmp.NoConvert},
				exp:  false,
			},
		)
	}

	// Byte array primitives can always be compared to string primitives.
	cases = append(
		cases,
		tc{
			a: []byte("foo"), b: "foo",
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("foo"), b: "foo",
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: []byte("foo"), b: "foo",
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Bool primitives can be compared to string primitives only when neither
	// the no cast or no convert options are provided.
	cases = append(
		cases,
		tc{
			a: false, b: "false",
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: "false",
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: "false",
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: []byte("false"),
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: []byte("false"),
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: false, b: []byte("false"),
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

func TestCompare_Scalar_Convert(t *testing.T) {
	assert := assert.New(t)

	// Integers, floats and numeric strings are converted to a comparable type.
	i42 := int(42)
	i43 := int(43)
	u42 := uint(42)
	u43 := uint(43)
	s42 := "42"
	s43 := "43"
	ba42 := []byte("42")
	ba43 := []byte("43")
	f3242 := float32(42)
	f3243 := float32(43)
	f6442 := float64(42)
	f6443 := float64(43)

	pairs := [][2]any{
		{i42, i43},
		{i42, u43},
		{i42, s43},
		{i42, ba43},
		{i42, f3243},
		{i42, f6443},

		{u42, i43},
		{u42, u43},
		{u42, s43},
		{u42, ba43},
		{u42, f3243},
		{u42, f6443},

		{s42, i43},
		{s42, u43},
		{s42, s43},
		{s42, ba43},
		{s42, f3243},
		{s42, f6443},

		{ba42, i43},
		{ba42, u43},
		{ba42, s43},
		{ba42, ba43},
		{ba42, f3243},
		{ba42, f6443},

		{f3242, i43},
		{f3242, u43},
		{f3242, s43},
		{f3242, ba43},
		{f3242, f3243},
		{f3242, f6443},

		{f6442, i43},
		{f6442, u43},
		{f6442, s43},
		{f6442, ba43},
		{f6442, f3243},
		{f6442, f6443},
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

	// When one of the things being compared is a bool and the other thing is a
	// string or integer, Compare uses bool-sort logic.
	i0 := int(0)
	i1 := int(1)
	u0 := uint(0)
	u1 := uint(1)

	assert.Equal(-1, cmp.Compare(false, i1))
	assert.Equal(1, cmp.Compare(i1, false))
	assert.Equal(0, cmp.Compare(false, i0))
	assert.Equal(0, cmp.Compare(i0, false))
	assert.Equal(1, cmp.Compare(true, i0))
	assert.Equal(-1, cmp.Compare(i0, true))

	assert.Equal(-1, cmp.Compare(false, u1))
	assert.Equal(1, cmp.Compare(u1, false))
	assert.Equal(0, cmp.Compare(false, u0))
	assert.Equal(0, cmp.Compare(u0, false))
	assert.Equal(1, cmp.Compare(true, u0))
	assert.Equal(-1, cmp.Compare(u0, true))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare(true, sTruthy))
		assert.Equal(-1, cmp.Compare(false, sTruthy))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare(sTruthy, false))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare(false, sFalsy))
		assert.Equal(1, cmp.Compare(true, sFalsy))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare(sFalsy, true))
	}
}

func TestEqual_Scalar_Convert(t *testing.T) {
	assert := assert.New(t)

	// Integers, floats and numeric strings are converted to a comparable type.
	i42 := int(42)
	i43 := int(43)
	u42 := uint(42)
	u43 := uint(43)
	s42 := "42"
	s43 := "43"
	ba42 := []byte("42")
	ba43 := []byte("43")
	f3242 := float32(42)
	f3243 := float32(43)
	f6442 := float64(42)
	f6443 := float64(43)

	pairs := [][2]any{
		{i42, i43},
		{i42, u43},
		{i42, s43},
		{i42, ba43},
		{i42, f3243},
		{i42, f6443},

		{u42, i43},
		{u42, u43},
		{u42, s43},
		{u42, ba43},
		{u42, f3243},
		{u42, f6443},

		{s42, i43},
		{s42, u43},
		{s42, s43},
		{s42, ba43},
		{s42, f3243},
		{s42, f6443},

		{ba42, i43},
		{ba42, u43},
		{ba42, s43},
		{ba42, ba43},
		{ba42, f3243},
		{ba42, f6443},

		{f3242, i43},
		{f3242, u43},
		{f3242, s43},
		{f3242, ba43},
		{f3242, f3243},
		{f3242, f6443},

		{f6442, i43},
		{f6442, u43},
		{f6442, s43},
		{f6442, ba43},
		{f6442, f3243},
		{f6442, f6443},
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

	// When one of the things being compared is a bool and the other thing is a
	// string or integer, Equal uses bool-comparison logic.
	i0 := int(0)
	i1 := int(1)
	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}

	assert.True(cmp.Equal(false, i0))
	assert.False(cmp.Equal(true, i0))
	assert.True(cmp.Equal(true, i1))
	assert.False(cmp.Equal(false, i1))

	for _, sTruthy := range sTruthyVals {
		assert.True(cmp.Equal(true, sTruthy))
		assert.False(cmp.Equal(false, sTruthy))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal(sTruthy, false))
	}

	for _, sFalsy := range sFalsyVals {
		assert.True(cmp.Equal(false, sFalsy))
		assert.False(cmp.Equal(true, sFalsy))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal(sFalsy, true))
	}
}
