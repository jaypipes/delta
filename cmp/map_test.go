package cmp_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	"github.com/stretchr/testify/assert"
)

func TestComparable_Record_Map_StringKey_ScalarValue(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Map of string to string can always be compared to map of string to
	// string.
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]string{"a": "b"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]string{"a": "b"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]string{"a": "b"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	// bytearray comparable to string regardless of options.
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string][]byte{"a": []byte("b")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string][]byte{"a": []byte("b")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string][]byte{"a": []byte("b")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Map of string to string can be compared to map of string to int as long
	// as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]int{"a": 1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]int{"a": 1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]int{"a": 1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of string to string can be compared to map of string to float as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float32{"a": 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float32{"a": 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float32{"a": 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float64{"a": 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float64{"a": 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]float64{"a": 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of string to string can be compared to map of string to bool as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]bool{"a": false},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]bool{"a": false},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[string]string{"a": "b"}, b: map[string]bool{"a": false},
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

func TestComparable_Record_Map_IntKey_ScalarValue(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Map of int to string can always be compared to map of int to
	// string.
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]string{1: "b"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]string{1: "b"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]string{1: "b"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	// bytearray comparable to string regardless of options.
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int][]byte{1: []byte("b")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Map of int to string can be compared to map of int to int as long
	// as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]int{1: 1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]int{1: 1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]int{1: 1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of int to string can be compared to map of int to float as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float32{1: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float32{1: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float32{1: 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float64{1: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float64{1: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]float64{1: 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of int to string can be compared to map of int to bool as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]bool{1: false},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]bool{1: false},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[int]string{1: "b"}, b: map[int]bool{1: false},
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

func TestComparable_Record_Map_FloatKey_ScalarValue(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Map of float to string can always be compared to map of float to
	// string.
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]string{1: "b"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]string{1: "b"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]string{1: "b"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]string{1: "b"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]string{1: "b"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]string{1: "b"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	// bytearray comparable to string regardless of options.
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32][]byte{1: []byte("b")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64][]byte{1: []byte("b")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64][]byte{1: []byte("b")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Map of float to string can be compared to float of int to int as long
	// as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]int{1: 1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]int{1: 1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]int{1: 1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]int{1: 1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]int{1: 1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float64]int{1: 1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of float to string can be compared to map of float to float as long
	// as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]float32{1: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]float32{1: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float32]string{1: "b"}, b: map[float32]float32{1: 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float32]float64{1: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float32]float64{1: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[float64]string{1: "b"}, b: map[float32]float64{1: 1.0},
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

func TestComparable_Record_Map_BoolKey_ScalarValue(t *testing.T) {
	type tc struct {
		a    any
		b    any
		opts cmp.OptionList
		exp  bool
	}
	cases := []tc{}

	// Map of bool to string can always be compared to map of bool to
	// string.
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]string{true: "b"},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]string{true: "b"},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]string{true: "b"},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)
	// bytearray comparable to string regardless of options.
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool][]byte{true: []byte("b")},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool][]byte{true: []byte("b")},
			opts: []cmp.Option{cmp.NoCast},
			exp:  true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool][]byte{true: []byte("b")},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  true,
		},
	)

	// Map of bool to string can be compared to map of bool to int as long
	// as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]int{true: 1},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]int{true: 1},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]int{true: 1},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of bool to string can be compared to map of bool to float as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float32{true: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float32{true: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float32{true: 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float64{true: 1.0},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float64{true: 1.0},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]float64{true: 1.0},
			opts: []cmp.Option{cmp.NoConvert},
			exp:  false,
		},
	)

	// Map of bool to string can be compared to map of bool to bool as
	// long as the no cast or no convert options are passed.
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]bool{true: false},
			exp: true,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]bool{true: false},
			opts: []cmp.Option{cmp.NoCast},
			exp:  false,
		},
	)
	cases = append(
		cases,
		tc{
			a: map[bool]string{true: "b"}, b: map[bool]bool{true: false},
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

func TestCompare_Map_StringKey_ScalarValue_NoConvert(t *testing.T) {
	assert := assert.New(t)

	// Integers are first cast to the largest size of their sign and then
	// compared.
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
	ba43 := []byte("43")
	f32_42 := float32(42)
	f32_43 := float32(43)
	f64_42 := float64(42)
	f64_43 := float64(43)

	ms43 := map[string]string{s42: s43}
	mba43 := map[string][]byte{s42: ba43}

	pairs := [][2]any{
		// keys same, values different
		{map[string]int{s42: i42}, map[string]int{s42: i43}},
		{map[string]int{s42: i42}, map[string]int8{s42: i8_43}},
		{map[string]int{s42: i42}, map[string]int16{s42: i16_43}},
		{map[string]int{s42: i42}, map[string]int32{s42: i32_43}},
		{map[string]int{s42: i42}, map[string]int64{s42: i64_43}},
		{map[string]int{s42: i42}, map[string]uint{s42: u43}},
		{map[string]int{s42: i42}, map[string]uint8{s42: u8_43}},
		{map[string]int{s42: i42}, map[string]uint16{s42: u16_43}},
		{map[string]int{s42: i42}, map[string]uint32{s42: u32_43}},
		{map[string]int{s42: i42}, map[string]uint64{s42: u64_43}},
		{map[string]int{s42: i42}, map[string]float32{s42: f32_43}},
		{map[string]int{s42: i42}, map[string]float64{s42: f64_43}},

		{map[string]uint{s42: u42}, map[string]int{s42: i43}},
		{map[string]uint{s42: u42}, map[string]int8{s42: i8_43}},
		{map[string]uint{s42: u42}, map[string]int16{s42: i16_43}},
		{map[string]uint{s42: u42}, map[string]int32{s42: i32_43}},
		{map[string]uint{s42: u42}, map[string]int64{s42: i64_43}},
		{map[string]uint{s42: u42}, map[string]uint{s42: u43}},
		{map[string]uint{s42: u42}, map[string]uint8{s42: u8_43}},
		{map[string]uint{s42: u42}, map[string]uint16{s42: u16_43}},
		{map[string]uint{s42: u42}, map[string]uint32{s42: u32_43}},
		{map[string]uint{s42: u42}, map[string]uint64{s42: u64_43}},
		{map[string]uint{s42: u42}, map[string]float32{s42: f32_43}},
		{map[string]uint{s42: u42}, map[string]float64{s42: f64_43}},

		{map[string]float32{s42: f32_42}, map[string]int{s42: i43}},
		{map[string]float32{s42: f32_42}, map[string]int8{s42: i8_43}},
		{map[string]float32{s42: f32_42}, map[string]int16{s42: i16_43}},
		{map[string]float32{s42: f32_42}, map[string]int32{s42: i32_43}},
		{map[string]float32{s42: f32_42}, map[string]int64{s42: i64_43}},
		{map[string]float32{s42: f32_42}, map[string]uint{s42: u43}},
		{map[string]float32{s42: f32_42}, map[string]uint8{s42: u8_43}},
		{map[string]float32{s42: f32_42}, map[string]uint16{s42: u16_43}},
		{map[string]float32{s42: f32_42}, map[string]uint32{s42: u32_43}},
		{map[string]float32{s42: f32_42}, map[string]uint64{s42: u64_43}},
		{map[string]float32{s42: f32_42}, map[string]float32{s42: f32_43}},
		{map[string]float32{s42: f32_42}, map[string]float64{s42: f64_43}},

		{map[string]float64{s42: f64_42}, map[string]int{s42: i43}},
		{map[string]float64{s42: f64_42}, map[string]int8{s42: i8_43}},
		{map[string]float64{s42: f64_42}, map[string]int16{s42: i16_43}},
		{map[string]float64{s42: f64_42}, map[string]int32{s42: i32_43}},
		{map[string]float64{s42: f64_42}, map[string]int64{s42: i64_43}},
		{map[string]float64{s42: f64_42}, map[string]uint{s42: u43}},
		{map[string]float64{s42: f64_42}, map[string]uint8{s42: u8_43}},
		{map[string]float64{s42: f64_42}, map[string]uint16{s42: u16_43}},
		{map[string]float64{s42: f64_42}, map[string]uint32{s42: u32_43}},
		{map[string]float64{s42: f64_42}, map[string]uint64{s42: u64_43}},
		{map[string]float64{s42: f64_42}, map[string]float32{s42: f32_43}},
		{map[string]float64{s42: f64_42}, map[string]float64{s42: f64_43}},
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

		// But integers and floats are not type castable to strings or
		// bytearrays and calling Compare will always return 0.
		assert.Equal(
			0,
			cmp.Compare(a, ms43, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, ms43, ms43,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(ms43, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				ms43, ms43, a, a,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(a, mba43, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				a, a, mba43, mba43,
			),
		)
		assert.Equal(
			0,
			cmp.Compare(mba43, a, cmp.NoConvert),
			fmt.Sprintf(
				"expected Compare [no convert] %v (%T) and "+
					"%v (%T) to return 0",
				mba43, mba43, a, a,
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

	// When one of the things being compared is a bool and the other thing is a
	// string or integer, Compare uses bool-sort logic.
	i0 := map[string]int{"a": 0}
	i1 := map[string]int{"a": 1}
	u0 := map[string]uint{"a": 0}
	u1 := map[string]uint{"a": 1}

	assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, i1))
	assert.Equal(1, cmp.Compare(i1, map[string]bool{"a": false}))
	assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, i0))
	assert.Equal(0, cmp.Compare(i0, map[string]bool{"a": false}))
	assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, i0))
	assert.Equal(-1, cmp.Compare(i0, map[string]bool{"a": true}))

	assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, u1))
	assert.Equal(1, cmp.Compare(u1, map[string]bool{"a": false}))
	assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, u0))
	assert.Equal(0, cmp.Compare(u0, map[string]bool{"a": false}))
	assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, u0))
	assert.Equal(-1, cmp.Compare(u0, map[string]bool{"a": true}))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare(map[string]bool{"a": true}, map[string]string{"a": sTruthy}))
		assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, map[string]string{"a": sTruthy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare(map[string]string{"a": sTruthy}, map[string]bool{"a": false}))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, map[string]string{"a": sFalsy}))
		assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, map[string]string{"a": sFalsy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare(map[string]string{"a": sFalsy}, map[string]bool{"a": true}))
	}
}

func TestCompare_Map_StringKey_ScalarValue_Convert(t *testing.T) {
	assert := assert.New(t)

	// Integers, floats and numeric strings are converted to a comparable type.
	i42 := int(42)
	i43 := int(43)
	u43 := uint(43)
	s42 := "42"
	s43 := "43"
	ba43 := []byte("43")
	f32_43 := float32(43)
	f64_43 := float64(43)

	pairs := [][2]any{
		// keys same, values different
		{map[string]int{s42: i42}, map[string]int{s42: i43}},
		{map[string]int{s42: i42}, map[string]uint{s42: u43}},
		{map[string]int{s42: i42}, map[string]string{s42: s43}},
		{map[string]int{s42: i42}, map[string][]byte{s42: ba43}},
		{map[string]int{s42: i42}, map[string]float32{s42: f32_43}},
		{map[string]int{s42: i42}, map[string]float64{s42: f64_43}},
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
	i0 := map[string]int{"a": 0}
	i1 := map[string]int{"a": 1}
	u0 := map[string]uint{"a": 0}
	u1 := map[string]uint{"a": 1}

	assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, i1))
	assert.Equal(1, cmp.Compare(i1, map[string]bool{"a": false}))
	assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, i0))
	assert.Equal(0, cmp.Compare(i0, map[string]bool{"a": false}))
	assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, i0))
	assert.Equal(-1, cmp.Compare(i0, map[string]bool{"a": true}))

	assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, u1))
	assert.Equal(1, cmp.Compare(u1, map[string]bool{"a": false}))
	assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, u0))
	assert.Equal(0, cmp.Compare(u0, map[string]bool{"a": false}))
	assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, u0))
	assert.Equal(-1, cmp.Compare(u0, map[string]bool{"a": true}))

	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare(map[string]bool{"a": true}, map[string]string{"a": sTruthy}))
		assert.Equal(-1, cmp.Compare(map[string]bool{"a": false}, map[string]string{"a": sTruthy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare(map[string]string{"a": sTruthy}, map[string]bool{"a": false}))
	}

	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}
	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare(map[string]bool{"a": false}, map[string]string{"a": sFalsy}))
		assert.Equal(1, cmp.Compare(map[string]bool{"a": true}, map[string]string{"a": sFalsy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare(map[string]string{"a": sFalsy}, map[string]bool{"a": true}))
	}
}

func TestCompare_Map_KeyValueDiffs(t *testing.T) {
	assert := assert.New(t)

	s1 := map[string]string{
		"a": "a",
		"b": "b",
	}
	s2 := map[string]string{
		"a": "b",
		"b": "a",
	}
	s3 := map[string]string{
		"b": "b",
		"a": "a",
	}
	s4 := map[string]string{
		"b": "a",
		"a": "b",
	}

	// The keys of all above maps are the same, since the keys are not a sorted
	// list. Compare sorts the list of map keys it gets for each map before
	// comparing them, though.

	// s1's values are less than s2's values.
	assert.Equal(
		-1,
		cmp.Compare(s1, s2),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s1, s1, s2, s2,
		),
	)
	assert.Equal(
		1,
		cmp.Compare(s2, s1),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s2, s2, s1, s1,
		),
	)
	// s1's values are equal to s3's values.
	assert.Equal(
		0,
		cmp.Compare(s1, s3),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return 0",
			s1, s1, s3, s3,
		),
	)
	assert.Equal(
		0,
		cmp.Compare(s3, s1),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return 0",
			s3, s3, s1, s1,
		),
	)
	// s1's values are less than s4's values.
	assert.Equal(
		-1,
		cmp.Compare(s1, s4),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s1, s1, s4, s4,
		),
	)
	assert.Equal(
		1,
		cmp.Compare(s4, s1),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s4, s4, s1, s1,
		),
	)

	s5 := map[int]bool{
		0: true,
		1: false,
	}

	s6 := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	s7 := map[int]bool{
		1: true,
		2: false,
		3: true,
	}
	// s5 has a different number of keys than s6
	assert.Equal(
		-1,
		cmp.Compare(s5, s6),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s5, s5, s6, s6,
		),
	)
	assert.Equal(
		1,
		cmp.Compare(s6, s5),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s6, s6, s5, s5,
		),
	)
	// s6 has the same number of keys but different set of key values than s7
	assert.Equal(
		-1,
		cmp.Compare(s6, s7),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s7, s7, s7, s7,
		),
	)
	assert.Equal(
		1,
		cmp.Compare(s7, s6),
		fmt.Sprintf(
			"expected Compare %v (%T) and "+
				"%v (%T) to return -1",
			s7, s7, s6, s6,
		),
	)
}

func TestEqual_Map_KeyValueDiffs(t *testing.T) {
	assert := assert.New(t)

	s1 := map[string]string{
		"a": "a",
		"b": "b",
	}
	s2 := map[string]string{
		"a": "b",
		"b": "a",
	}
	s3 := map[string]string{
		"b": "b",
		"a": "a",
	}
	s4 := map[string]string{
		"b": "a",
		"a": "b",
	}

	// The keys of all above maps are the same, since the keys are not a sorted
	// list. Equal sorts the list of map keys it gets for each map before
	// comparing them, though.

	// s1's values are less than s2's values.
	assert.False(
		cmp.Equal(s1, s2),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s1, s1, s2, s2,
		),
	)
	assert.False(
		cmp.Equal(s2, s1),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s2, s2, s1, s1,
		),
	)
	// s1's values are equal to s3's values.
	assert.True(
		cmp.Equal(s1, s3),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return true",
			s1, s1, s3, s3,
		),
	)
	assert.True(
		cmp.Equal(s3, s1),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return true",
			s3, s3, s1, s1,
		),
	)
	// s1's values are less than s4's values.
	assert.False(
		cmp.Equal(s1, s4),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s1, s1, s4, s4,
		),
	)
	assert.False(
		cmp.Equal(s4, s1),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s4, s4, s1, s1,
		),
	)

	s5 := map[int]bool{
		0: true,
		1: false,
	}

	s6 := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	s7 := map[int]bool{
		1: true,
		2: false,
		3: true,
	}
	// s5 has a different number of keys than s6
	assert.False(
		cmp.Equal(s5, s6),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s5, s5, s6, s6,
		),
	)
	assert.False(
		cmp.Equal(s6, s5),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s6, s6, s5, s5,
		),
	)
	// s6 has the same number of keys but different set of key values than s7
	assert.False(
		cmp.Equal(s6, s7),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s7, s7, s7, s7,
		),
	)
	assert.False(
		cmp.Equal(s7, s6),
		fmt.Sprintf(
			"expected Equal %v (%T) and "+
				"%v (%T) to return false",
			s7, s7, s6, s6,
		),
	)
}
