package cmp_test

import (
	"fmt"
	"testing"

	"github.com/jaypipes/delta/cmp"
	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/stretchr/testify/assert"
)

func TestEqual_Invariants(t *testing.T) {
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
				eq, ok := cmp.EqualComparable(a, b, opt...)
				assert.False(ok)
				assert.False(eq)
				// EqualComparable is transitive, so reverse the argument order and
				// verify same result.
				eq, ok = cmp.EqualComparable(b, a, opt...)
				assert.False(ok)
				assert.False(eq)
			}

			assert.False(
				cmp.Equal(a, b),
				fmt.Sprintf(
					"[no options] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			// Equal is transitive, so reverse the argument order and verify
			// same result.
			assert.False(
				cmp.Equal(b, a),
				fmt.Sprintf(
					"[no options] expected %v (%T) "+
						"and %v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
		}
	})

	notEquals := [][2]any{
		// if only a or b is `nil`, Equal always returns false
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
	t.Run("not equal", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range notEquals {
			a := pair[0]
			b := pair[1]

			// All of these are comparable, just not equal...
			_, ok := cmp.EqualComparable(a, b)
			assert.True(ok)

			assert.False(
				cmp.Equal(a, b),
				fmt.Sprintf(
					"[no options] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			// Equal is transitive, so reverse the argument order and verify
			// same result.
			assert.False(
				cmp.Equal(b, a),
				fmt.Sprintf(
					"[no options] expected %v (%T) "+
						"and %v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
			assert.False(
				cmp.Equal(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) "+
						"and %v (%T) not to be equal",
					a, a, b, b,
				),
			)
			assert.False(
				cmp.Equal(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) and "+
						"%v (%T) not to be equal",
					b, b, a, a,
				),
			)
		}
	})

	equals := [][2]any{
		// if both a and b are `nil`, Equal always returns true
		{nil, nil},
		// Equal with scalar primitives with the same value returns true.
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
		// Equal with slice of scalar primitives with same value returns true.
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

	t.Run("equal", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range equals {
			a := pair[0]
			b := pair[1]
			assert.True(
				cmp.Equal(a, b),
				fmt.Sprintf(
					"[default options] expected %v (%T) and "+
						"%v (%T) to be equal",
					a, a, b, b,
				),
			)
			assert.True(
				cmp.Equal(b, a),
				fmt.Sprintf(
					"[default options] expected %v (%T) and "+
						"%v (%T) to be equal",
					b, b, a, a,
				),
			)
			assert.True(
				cmp.Equal(a, b, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) and "+
						"%v (%T) to be equal",
					a, a, b, b,
				),
			)
			assert.True(
				cmp.Equal(b, a, cmp.NoResolveTypeDef),
				fmt.Sprintf(
					"[no resolve type def] expected %v (%T) and "+
						"%v (%T) to be equal",
					b, b, a, a,
				),
			)
			assert.True(
				cmp.Equal(a, b, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) and "+
						"%v (%T) to be equal",
					a, a, b, b,
				),
			)
			assert.True(
				cmp.Equal(b, a, cmp.NoCast),
				fmt.Sprintf(
					"[no cast] expected %v (%T) and "+
						"%v (%T) to be equal",
					b, b, a, a,
				),
			)
			assert.True(
				cmp.Equal(a, b, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) and "+
						"%v (%T) to be equal",
					a, a, b, b,
				),
			)
			assert.True(
				cmp.Equal(b, a, cmp.NoConvert),
				fmt.Sprintf(
					"[no convert] expected %v (%T) and "+
						"%v (%T) to be equal",
					b, b, a, a,
				),
			)
		}
	})
}

// There are certain invariants when calling Equal regardless of what options
// you supply to Equal that these examples illustrate.
func ExampleEqual_invariants() {
	type myInterfaceType interface {
		F()
	}

	type myStructType struct {
		myInterfaceType
		A int
	}

	var nilInterface myInterfaceType = (*myStructType)(nil)

	// nil is always equal to nil
	fmt.Printf(
		"Is <nil> equal to <nil>? %t\n",
		cmp.Equal(nil, nil),
	)
	// but if only one of the subjects is nil, Equal returns false.
	fmt.Printf(
		"Is <nil> equal to 1? %t\n",
		cmp.Equal(nil, 1),
	)
	// An interface that references a nil is NOT the same as nil.
	fmt.Printf(
		"Is <nil> equal to an interface that references a nil pointer? %t\n",
		cmp.Equal(nil, nilInterface),
	)

	f := func() {}

	// Functions and channels are never comparable.
	fmt.Printf(
		"Is a func equal to the exact same func? %t\n",
		cmp.Equal(f, f),
	)

	c := make(chan struct{}, 1)

	// Functions and channels are never comparable.
	fmt.Printf(
		"Is a channel equal to the exact same channel? %t\n",
		cmp.Equal(c, c),
	)

	// Output:
	// Is <nil> equal to <nil>? true
	// Is <nil> equal to 1? false
	// Is <nil> equal to an interface that references a nil pointer? false
	// Is a func equal to the exact same func? false
	// Is a channel equal to the exact same channel? false
}

func TestEqual_TypeDefinitions(t *testing.T) {
	assert := assert.New(t)

	itd := testtypes.MyIntType(42)
	i := int(42)

	uitd := testtypes.MyUintType(42)
	ui := uint(42)

	assert.True(cmp.Equal(itd, i))
	assert.True(cmp.Equal(itd, i, cmp.NoCast))
	assert.True(cmp.Equal(itd, i, cmp.NoConvert))
	assert.False(cmp.Equal(itd, i, cmp.NoResolveTypeDef))

	assert.True(cmp.Equal(uitd, ui))
	assert.True(cmp.Equal(uitd, ui, cmp.NoCast))
	assert.True(cmp.Equal(uitd, ui, cmp.NoConvert))
	assert.False(cmp.Equal(uitd, ui, cmp.NoResolveTypeDef))

	// Two type definitions are resolved
	assert.True(cmp.Equal(itd, uitd))
	// resolving type definitions don't change the logic of no cast, which
	// cares about size and sign of the integer.
	assert.False(cmp.Equal(itd, uitd, cmp.NoCast))
	// If we can't resolve the type definitions, we cannot compare...
	assert.False(cmp.Equal(itd, uitd, cmp.NoResolveTypeDef))

	// Byte arrays are special since they are both scalars and slices.
	batd := testtypes.MyByteArrayType("foo")
	ba := []byte("foo")
	std := testtypes.MyStringType("foo")
	s := "foo"

	assert.True(cmp.Equal(batd, ba))
	// And they are compared as strings even when using no cast.
	assert.True(cmp.Equal(batd, s, cmp.NoCast))
	assert.True(cmp.Equal(batd, std, cmp.NoCast))
	// If we can't resolve the type definitions, we canot compare...
	assert.False(cmp.Equal(batd, s, cmp.NoResolveTypeDef))
	assert.False(cmp.Equal(batd, std, cmp.NoResolveTypeDef))
}

// By default, [Equal] resolves any type definitions to the underlying
// primitive types and compares the underlying types. Passing
// [NoResolveTypeDef] disables this functionality and means that [Equal] will
// return false when comparing a variable with a primitive type to a variable
// of a the same underlying primitive type even if the underlying values are
// the same.
func ExampleEqual_type_definitions() {

	type myIntType int
	type myUintType uint

	itd := myIntType(42)
	i := int(42)

	uitd := myUintType(42)

	// type definitions over primitives are resolved to their underlying
	// primitive before comparison.
	fmt.Printf(
		"Is %v (%T) equal to %v (%T) when passing no options? %t\n",
		itd, itd, i, i,
		cmp.Equal(itd, i),
	)

	// But the same things are not equal when passing the
	// [cmp.NoResolveTypeDef] option.
	fmt.Printf(
		"Is %v (%T) equal to %v (%T) when passing cmp.NoResolveTypeDef? %t\n",
		itd, itd, i, i,
		cmp.Equal(itd, i, cmp.NoResolveTypeDef),
	)

	// Resolving type definitions happens before any casting or conversion of
	// the subjects, so passing [cmp.NoCast] when resolving type definitions
	// still results in the same comparison logic just on the underlying
	// primitive.
	fmt.Printf(
		"Is %v (%T) equal to %v (%T) when passing cmp.NoCast? %t\n",
		itd, itd, uitd, uitd,
		cmp.Equal(itd, uitd, cmp.NoCast),
	)

	// Output:
	// Is 42 (cmp_test.myIntType) equal to 42 (int) when passing no options? true
	// Is 42 (cmp_test.myIntType) equal to 42 (int) when passing cmp.NoResolveTypeDef? false
	// Is 42 (cmp_test.myIntType) equal to 42 (cmp_test.myUintType) when passing cmp.NoCast? false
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

func TestEqual_Slice_Convert(t *testing.T) {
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
	sTruthyVals := []string{"t", "T", "true", "1", "TRUE", "True"}
	sFalsyVals := []string{"f", "F", "false", "0", "FALSE", "False"}

	assert.True(cmp.Equal([]bool{false}, i0))
	assert.False(cmp.Equal([]bool{true}, i0))
	assert.True(cmp.Equal([]bool{true}, i1))
	assert.False(cmp.Equal([]bool{false}, i1))

	for _, sTruthy := range sTruthyVals {
		assert.True(cmp.Equal([]bool{true}, []string{sTruthy}))
		assert.False(cmp.Equal([]bool{false}, []string{sTruthy}))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal([]string{sTruthy}, []bool{false}))
	}

	for _, sFalsy := range sFalsyVals {
		assert.True(cmp.Equal([]bool{false}, []string{sFalsy}))
		assert.False(cmp.Equal([]bool{true}, []string{sFalsy}))
		// Equal is transitive, so if we reverse the arguments we should
		// get the same value
		assert.False(cmp.Equal([]string{sFalsy}, []bool{true}))
	}
}
