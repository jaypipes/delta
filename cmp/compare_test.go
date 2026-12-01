package cmp_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/stretchr/testify/assert"
)

func TestCompare_Invariants(t *testing.T) {
	f := func() {}
	c := make(chan struct{}, 1)
	notComparable := [][2]any{
		// func and channel types are not comparable and supplying even the
		// exact same func or channel as both arguments to Compare will
		// return 0.
		{f, 1},
		{f, f},
		{c, 1},
		{c, c},
		// scalars are not comparable with non-scalars regardless of supplied
		// options.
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
	}
	t.Run("not comparable yields 0", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range notComparable {
			a := pair[0]
			b := pair[1]
			assert.Equal(
				0,
				cmp.Compare(a, b),
				fmt.Sprintf(
					"[no options] expected Compare %v (%T) "+
						"and %v (%T) to return 0",
					a, a, b, b,
				),
			)
			// Compare is transitive, so reverse the argument order and verify
			// same result.
			assert.Equal(
				0,
				cmp.Compare(b, a),
				fmt.Sprintf(
					"[no options] expected Compare %v (%T) "+
						"and %v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) "+
						"and %v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) "+
						"and %v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) "+
						"and %v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
		}
	})

	equalValues := [][2]any{
		// when both a or b is `nil`, Compare always returns 0.
		{nil, nil},
		// Compare with scalar primitives with the same value returns 0.
		{int(1), int(1)},
		{int8(1), int8(1)},
		{int16(1), int16(1)},
		{int32(1), int32(1)},
		{int64(1), int64(1)},
		{uint(1), uint(1)},
		{uint8(1), uint8(1)},
		{uint16(1), uint16(1)},
		{uint32(1), uint32(1)},
		{uint64(1), uint64(1)},
		{float32(1), float32(1)},
		{float64(1), float64(1)},
		{true, true},
		// string and []byte are considered the same scalar type regardless of
		// options.
		{"foo", "foo"},
		{"foo", []byte("foo")},
		{[]byte("foo"), []byte("foo")},
		// Compare with slice of scalar primitives with same value returns 0.
		{[]int{1}, []int{1}},
		{[]int8{1}, []int8{1}},
		{[]int16{1}, []int16{1}},
		{[]int32{1}, []int32{1}},
		{[]int64{1}, []int64{1}},
		{[]uint{1}, []uint{1}},
		{[]uint8{1}, []uint8{1}},
		{[]uint16{1}, []uint16{1}},
		{[]uint32{1}, []uint32{1}},
		{[]uint64{1}, []uint64{1}},
		{[]float32{1}, []float32{1}},
		{[]float64{1}, []float64{1}},
		{[]bool{true}, []bool{true}},
		{[]string{"foo"}, []string{"foo"}},
		{[]string{"foo"}, [][]byte{[]byte("foo")}},
		{[][]byte{[]byte("foo")}, [][]byte{[]byte("foo")}},
	}

	t.Run("same values returns 0", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range equalValues {
			a := pair[0]
			b := pair[1]
			assert.Equal(
				0,
				cmp.Compare(a, b),
				fmt.Sprintf(
					"[default options] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a),
				fmt.Sprintf(
					"[default options] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					a, a, b, b,
				),
			)
			assert.Equal(
				0,
				cmp.Compare(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) and "+
						"%v (%T) to return 0",
					b, b, a, a,
				),
			)
		}
	})

	diffValues := [][2]any{
		// when a is nil and b is not nil, Compare returns -1. when a is not
		// nil and b is nil, returns 1.
		{nil, 1},
		// same exact types but different values.
		{int(0), int(1)},
		{int8(0), int8(1)},
		{int16(0), int16(1)},
		{int32(0), int32(1)},
		{int64(0), int64(1)},
		{uint(0), uint(1)},
		{uint8(0), uint8(1)},
		{uint16(0), uint16(1)},
		{uint32(0), uint32(1)},
		{uint64(0), uint64(1)},
		{float32(0), float32(1)},
		{float64(0), float64(1)},
		{false, true},
		// string and []byte are considered the same scalar type regardless of
		// options.
		{"a", "b"},
		{"a", []byte("b")},
		{[]byte("a"), []byte("b")},
		// Compare with slice of same type scalar primitives with different
		// values.
		{[]int{0}, []int{1}},
		{[]int8{0}, []int8{1}},
		{[]int16{0}, []int16{1}},
		{[]int32{0}, []int32{1}},
		{[]int64{0}, []int64{1}},
		{[]uint{0}, []uint{1}},
		{[]uint8{0}, []uint8{1}},
		{[]uint16{0}, []uint16{1}},
		{[]uint32{0}, []uint32{1}},
		{[]uint64{0}, []uint64{1}},
		{[]float32{0}, []float32{1}},
		{[]float64{0}, []float64{1}},
		{[]bool{false}, []bool{true}},
		{[]string{"a"}, []string{"b"}},
		{[]string{"a"}, [][]byte{[]byte("b")}},
		{[][]byte{[]byte("a")}, [][]byte{[]byte("b")}},
	}

	t.Run("diff values", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range diffValues {
			a := pair[0]
			b := pair[1]
			assert.Equal(
				-1,
				cmp.Compare(a, b),
				fmt.Sprintf(
					"[default options] expected Compare %v (%T) and "+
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
					"[default options] expected Compare %v (%T) and "+
						"%v (%T) to return 1",
					b, b, a, a,
				),
			)
			assert.Equal(
				-1,
				cmp.Compare(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) and "+
						"%v (%T) to return -1",
					a, a, b, b,
				),
			)
			assert.Equal(
				1,
				cmp.Compare(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected Compare %v (%T) and "+
						"%v (%T) to return 1",
					b, b, a, a,
				),
			)
			assert.Equal(
				-1,
				cmp.Compare(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) and "+
						"%v (%T) to return -1",
					a, a, b, b,
				),
			)
			assert.Equal(
				1,
				cmp.Compare(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected Compare %v (%T) and "+
						"%v (%T) to return 1",
					b, b, a, a,
				),
			)
			assert.Equal(
				-1,
				cmp.Compare(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) and "+
						"%v (%T) to return -1",
					a, a, b, b,
				),
			)
			assert.Equal(
				1,
				cmp.Compare(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected Compare %v (%T) and "+
						"%v (%T) to return 1",
					b, b, a, a,
				),
			)
		}
	})
}

func TestCompare_TypeDefinitions(t *testing.T) {
	assert := assert.New(t)

	itd42 := testtypes.MyIntType(42)
	i42 := int(42)
	uitd42 := testtypes.MyUintType(42)
	ui42 := uint(42)

	itd43 := testtypes.MyIntType(43)
	i43 := int(43)
	uitd43 := testtypes.MyUintType(43)
	ui43 := uint(43)

	assert.Equal(0, cmp.Compare(itd42, i42))
	assert.Equal(0, cmp.Compare(itd42, i42, cmp.NoCast))
	assert.Equal(0, cmp.Compare(itd42, i42, cmp.NoConvert))
	// Compare always returns 0 if the two things cannot be compared.
	assert.Equal(0, cmp.Compare(itd42, i42, cmp.NoResolveTypeDef))

	assert.Equal(-1, cmp.Compare(itd42, i43))
	assert.Equal(-1, cmp.Compare(itd42, i43, cmp.NoCast))
	assert.Equal(-1, cmp.Compare(itd42, i43, cmp.NoConvert))
	// Compare always returns 0 if the two things cannot be compared.
	assert.Equal(0, cmp.Compare(itd42, i43, cmp.NoResolveTypeDef))

	assert.Equal(-1, cmp.Compare(uitd42, ui43))
	assert.Equal(-1, cmp.Compare(uitd42, ui43, cmp.NoCast))
	assert.Equal(-1, cmp.Compare(uitd42, ui43, cmp.NoConvert))
	// Compare always returns 0 if the two things cannot be compared.
	assert.Equal(0, cmp.Compare(uitd42, ui42, cmp.NoResolveTypeDef))

	// Two type definitions are resolved
	assert.Equal(-1, cmp.Compare(itd42, itd43))
	assert.Equal(-1, cmp.Compare(itd42, uitd43))
	// resolving type definitions don't change the logic of no cast, which
	// cares about size and sign of the integer.
	//
	// When NoCast is provided, the underlying size and sign of the integer
	// primitive must be exact, otherwise Compare returns 0.
	assert.Equal(0, cmp.Compare(itd42, uitd42, cmp.NoCast))
	// If we can't resolve the type definitions, we cannot compare...
	assert.Equal(0, cmp.Compare(itd42, uitd42, cmp.NoResolveTypeDef))

	// Byte arrays are special since they are both scalars and slices.
	batda := testtypes.MyByteArrayType("a")
	baa := []byte("a")
	stda := testtypes.MyStringType("a")
	sa := "a"

	batdb := testtypes.MyByteArrayType("b")
	bab := []byte("b")
	stdb := testtypes.MyStringType("b")
	sb := "b"

	assert.Equal(-1, cmp.Compare(sa, sb))
	assert.Equal(-1, cmp.Compare(sa, batdb))
	assert.Equal(-1, cmp.Compare(batda, bab))
	assert.Equal(-1, cmp.Compare(baa, bab))
	assert.Equal(-1, cmp.Compare(stda, bab))
	assert.Equal(-1, cmp.Compare(baa, stdb))
	// And they are compared as strings even when using no cast.
	assert.Equal(-1, cmp.Compare(batda, sb, cmp.NoCast))
	assert.Equal(-1, cmp.Compare(batda, stdb, cmp.NoCast))
	// If we can't resolve the type definitions, we canot compare...
	assert.Equal(0, cmp.Compare(batda, sb, cmp.NoResolveTypeDef))
	assert.Equal(0, cmp.Compare(batda, stdb, cmp.NoResolveTypeDef))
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
	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}

	assert.Equal(-1, cmp.Compare(false, i1))
	assert.Equal(0, cmp.Compare(false, i0))
	assert.Equal(1, cmp.Compare(true, i0))

	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare(true, sTruthy))
		assert.Equal(-1, cmp.Compare(false, sTruthy))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare(sTruthy, false))
	}

	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare(false, sFalsy))
		assert.Equal(1, cmp.Compare(true, sFalsy))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare(sFalsy, true))
	}
}

func TestCompare_Slice_Convert(t *testing.T) {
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
	f3242 := []float32{42}
	f3243 := []float32{43}
	f6442 := []float64{42}
	f6443 := []float64{43}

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

	// When one of the things being compared is a slice of bool and the other
	// thing is a slice of string or integer, Compare uses bool-sort logic.
	i0 := []int{0}
	i1 := []int{1}
	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}

	assert.Equal(-1, cmp.Compare([]bool{false}, i1))
	assert.Equal(0, cmp.Compare([]bool{false}, i0))
	assert.Equal(1, cmp.Compare([]bool{true}, i0))

	for _, sTruthy := range sTruthyVals {
		assert.Equal(0, cmp.Compare([]bool{true}, []string{sTruthy}))
		assert.Equal(-1, cmp.Compare([]bool{false}, []string{sTruthy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(1, cmp.Compare([]string{sTruthy}, []bool{false}))
	}

	for _, sFalsy := range sFalsyVals {
		assert.Equal(0, cmp.Compare([]bool{false}, []string{sFalsy}))
		assert.Equal(1, cmp.Compare([]bool{true}, []string{sFalsy}))
		// Compare is transitive, so if we reverse the arguments we should
		// get 1 instead of -1.
		assert.Equal(-1, cmp.Compare([]string{sFalsy}, []bool{true}))
	}
}
