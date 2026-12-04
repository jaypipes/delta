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
