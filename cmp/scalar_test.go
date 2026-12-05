package cmp_test

import (
	"fmt"
	"reflect"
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

func TestCompare_Scalar_NoConvert(t *testing.T) {
	assert := assert.New(t)

	i42 := int(42)
	i43 := int(43)
	i8_43 := int8(43)
	i16_43 := int16(43)
	i32_43 := int32(43)
	i64_43 := int64(43)
	u42 := uint(42)
	u43 := uint(43)
	u8_43 := uint8(43)
	u16_43 := uint16(43)
	u32_43 := uint32(43)
	u64_43 := uint64(43)

	s42 := "42"
	s43 := "43"
	ba42 := []byte("42")
	ba43 := []byte("43")
	f32_42 := float32(42)
	f32_43 := float32(43)
	f64_42 := float64(42)
	f64_43 := float64(43)

	// Integers are first cast to the largest size of their sign and then
	// compared.
	pairs := [][2]any{
		{i42, i43},
		{i42, i8_43},
		{i42, i16_43},
		{i42, i32_43},
		{i42, i64_43},
		{i42, u43},
		{i42, u8_43},
		{i42, u16_43},
		{i42, u32_43},
		{i42, u64_43},
		{i42, f32_43},
		{i42, f64_43},

		{u42, u43},
		{u42, u8_43},
		{u42, u16_43},
		{u42, u32_43},
		{u42, u64_43},
		{u42, i43},
		{u42, i8_43},
		{u42, i16_43},
		{u42, i32_43},
		{u42, i64_43},
		{u42, f32_43},
		{u42, f64_43},

		{f32_42, i43},
		{f32_42, i8_43},
		{f32_42, i16_43},
		{f32_42, i32_43},
		{f32_42, i64_43},
		{f32_42, u43},
		{f32_42, u8_43},
		{f32_42, u16_43},
		{f32_42, u32_43},
		{f32_42, u64_43},
		{f32_42, f32_43},
		{f32_42, f64_43},

		{f64_42, i43},
		{f64_42, i8_43},
		{f64_42, i16_43},
		{f64_42, i32_43},
		{f64_42, i64_43},
		{f64_42, u43},
		{f64_42, u8_43},
		{f64_42, u16_43},
		{f64_42, u32_43},
		{f64_42, u64_43},
		{f64_42, f32_43},
		{f64_42, f64_43},
	}
	for _, pair := range pairs {
		a := pair[0]
		b := pair[1]
		assert.Equal(
			-1,
			cmp.Compare(a, b, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return -1",
				a, a, b, b,
			),
		)
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(
			1,
			cmp.Compare(b, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 1",
				b, b, a, a,
			),
		)

		// But integers and floats are not type castable to strings or
		// bytearrays and calling Compare will always return 0.
		assert.Equal(
			0,
			cmp.Compare(a, s43, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, s43, s43,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(s43, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				s43, s43, a, a,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(a, ba43, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, ba43, ba43,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(ba43, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				ba43, ba43, a, a,
			),
		)

		// Bools are never comparable to integers or floats when using no
		// convert, and calling Compare will always return 0.
		assert.Equal(
			0,
			cmp.Compare(a, true, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, true, true,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(true, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				true, true, a, a,
			),
		)
	}

	// Strings are always good to Compare with bytearrays
	pairs = [][2]any{
		{s42, s43},
		{ba42, s43},
		{ba42, ba43},
	}
	for _, pair := range pairs {
		a := pair[0]
		b := pair[1]
		assert.Equal(
			-1,
			cmp.Compare(a, b, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return -1",
				a, a, b, b,
			),
		)
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(
			1,
			cmp.Compare(b, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 1",
				b, b, a, a,
			),
		)

		// Bools are never comparable to strings or bytearrays when using no
		// convert, and calling Compare will always return 0.
		assert.Equal(
			0,
			cmp.Compare(a, true, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, true, true,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(true, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				true, true, a, a,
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
	f32_42 := float32(42)
	f32_43 := float32(43)
	f64_42 := float64(42)
	f64_43 := float64(43)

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
	f32_42 := float32(42)
	f32_43 := float32(43)
	f64_42 := float64(42)
	f64_43 := float64(43)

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

	// When one of the things being compared is a bool and the other thing is a
	// string or integer, Equal uses bool-comparison logic.
	i0 := int(0)
	i1 := int(1)
	u0 := uint(0)
	u1 := uint(1)

	assert.True(cmp.Equal(false, i0))
	assert.False(cmp.Equal(true, i0))
	assert.True(cmp.Equal(true, i1))
	assert.False(cmp.Equal(false, i1))
	assert.True(cmp.Equal(i0, false))
	assert.False(cmp.Equal(i0, true))
	assert.True(cmp.Equal(i1, true))
	assert.False(cmp.Equal(i1, false))

	assert.True(cmp.Equal(false, u0))
	assert.False(cmp.Equal(true, u0))
	assert.True(cmp.Equal(true, u1))
	assert.False(cmp.Equal(false, u1))
	assert.True(cmp.Equal(u0, false))
	assert.False(cmp.Equal(u0, true))
	assert.True(cmp.Equal(u1, true))
	assert.False(cmp.Equal(u1, false))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.True(cmp.Equal(true, sTruthy))
		assert.False(cmp.Equal(false, sTruthy))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal(sTruthy, false))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.True(cmp.Equal(false, sFalsy))
		assert.False(cmp.Equal(true, sFalsy))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal(sFalsy, true))
	}
}

func TestEqual_DeepEqual(t *testing.T) {
	assert := assert.New(t)

	s := "foo"
	ba := []byte("foo")

	// reflect.DeepEqual considers a string and a []byte with the same value as
	// different. delta.cmp.Equal always considers them the same.
	assert.False(reflect.DeepEqual(s, ba))
	assert.True(cmp.Equal(s, ba, cmp.NoCast))
	assert.True(cmp.Equal(s, ba, cmp.NoConvert))
	assert.True(cmp.Equal(s, ba))

	// reflect.DeepEqual considers a string and a type definition of the same
	// string value to be different. delta.cmp.Equal considers them the same as
	// long as NoResolveTypeDef is not passed.
	type stringType string
	std := stringType("foo")
	assert.False(reflect.DeepEqual(s, std))
	assert.False(cmp.Equal(s, std, cmp.NoResolveTypeDef))
	assert.True(cmp.Equal(s, std, cmp.NoCast))
	assert.True(cmp.Equal(s, std, cmp.NoConvert))
	assert.True(cmp.Equal(s, std))

	assert.False(reflect.DeepEqual(ba, std))
	assert.False(cmp.Equal(ba, std, cmp.NoResolveTypeDef))
	assert.True(cmp.Equal(ba, std, cmp.NoCast))
	assert.True(cmp.Equal(ba, std, cmp.NoConvert))
	assert.True(cmp.Equal(ba, std))
}
