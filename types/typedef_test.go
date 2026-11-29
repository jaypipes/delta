package types_test

import (
	"fmt"
	"slices"
	"sort"
	"testing"

	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/jaypipes/delta/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestIsTypeDef(t *testing.T) {
	notTypeDefs := slices.Concat(
		// primitives are not type defs
		testtypes.PrimitiveZeroValues,
		// All slices of primitives are not type defs
		testtypes.SlicePrimitiveZeroValues,
		[]any{
			testtypes.NilInterface,
			testtypes.NotNilInterface,
			struct{ a string }{a: "1"},
			func() {},
			nil,
			map[string]string{"a": "a"},
		},
	)
	t.Run("not type defs", func(t *testing.T) {
		assert := assert.New(t)
		for _, subject := range notTypeDefs {
			assert.False(
				types.IsTypeDef(subject),
				fmt.Sprintf(
					"expected %v (%T) not to be a type def",
					subject, subject,
				),
			)
		}
	})

	typeDefs := slices.Concat(
		testtypes.PrimitiveTypeDefZeroValues,
		// Slices of type definitions are type definitions too.
		testtypes.SlicePrimitiveTypeDefZeroValues,
		[]any{
			testtypes.MyByteArrayType(""),
			testtypes.MySliceByteArrayType{
				testtypes.MyByteArrayType(""),
			},
			[]testtypes.MyByteArrayType{testtypes.MyByteArrayType("")},
		},
	)

	t.Run("type defs", func(t *testing.T) {
		assert := assert.New(t)
		for _, subject := range typeDefs {
			assert.True(
				types.IsTypeDef(subject),
				fmt.Sprintf(
					"expected %v (%T) to be a type def",
					subject, subject,
				),
			)
		}
	})
}

func ExampleIsTypeDef() {

	type myInterfaceType interface {
		F()
	}

	type myStructType struct {
		myInterfaceType
		A int
	}

	var nilInterface myInterfaceType = (*myStructType)(nil)

	type myStringType string
	type myByteArrayType []byte
	type myInt32Type int
	type myFloat32Type float32
	type myFloat64Type float64
	type myBoolType bool

	type mySliceStringType []string
	type mySliceIntType []int
	type mySliceFloat32Type []float32
	type mySliceFloat64Type []float64

	m := map[string]any{
		"nil":               nil,
		"nil iface":         nilInterface,
		"struct":            myStructType{},
		"func":              func() {},
		"string":            "foo",
		"myStringType":      myStringType("foo"),
		"[]string":          []string{"a", "b"},
		"mySliceStringType": mySliceStringType{"a", "b"},
		"map[string]string": map[string]string{"a": "b"},
		"[]byte":            []byte("1"),
		"myByteArrayType":   myByteArrayType("1"),
		"rune":              rune('1'),
		"int32":             int32('1'),
		"myInt32Type":       myInt32Type('1'),
		"byte":              byte('1'),
		"uint8":             uint8('1'),
		"int":               1,
		"uint":              uint(1),
		"float32":           float32(1),
		"myFloat32Type":     myFloat32Type(1),
		"float64":           float64(1),
		"myFloat64Type":     myFloat64Type(1),
		"bool":              true,
		"myBoolType":        myBoolType(false),
	}
	keys := lo.Keys(m)
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		fmt.Printf("Is %s a type def? %t\n", k, types.IsTypeDef(v))
	}

	// Output:
	// Is []byte a type def? false
	// Is []string a type def? false
	// Is bool a type def? false
	// Is byte a type def? false
	// Is float32 a type def? false
	// Is float64 a type def? false
	// Is func a type def? false
	// Is int a type def? false
	// Is int32 a type def? false
	// Is map[string]string a type def? false
	// Is myBoolType a type def? true
	// Is myByteArrayType a type def? true
	// Is myFloat32Type a type def? true
	// Is myFloat64Type a type def? true
	// Is myInt32Type a type def? true
	// Is mySliceStringType a type def? true
	// Is myStringType a type def? true
	// Is nil a type def? false
	// Is nil iface a type def? false
	// Is rune a type def? false
	// Is string a type def? false
	// Is struct a type def? false
	// Is uint a type def? false
	// Is uint8 a type def? false
}

func TestResolveTypeDef(t *testing.T) {
	notResolved := slices.Concat(
		// primitives are not type defs
		testtypes.PrimitiveZeroValues,
		// All slices of primitives are not type defs
		testtypes.SlicePrimitiveZeroValues,
		[]any{
			testtypes.NilInterface,
			testtypes.NotNilInterface,
			struct{ a string }{a: "1"},
			func() {},
			nil,
			map[string]string{"a": "a"},
		},
	)
	t.Run("not resolved", func(t *testing.T) {
		assert := assert.New(t)
		for _, subject := range notResolved {
			assert.Nil(types.ResolveTypeDef(subject))
		}
	})

	resolved := [][2]any{
		{
			testtypes.MyIntType(42),
			int(42),
		},
		{
			testtypes.MyInt8Type(42),
			int8(42),
		},
		{
			testtypes.MyInt16Type(42),
			int16(42),
		},
		{
			testtypes.MyInt32Type(42),
			int32(42),
		},
		{
			testtypes.MyInt64Type(42),
			int64(42),
		},
		{
			testtypes.MyUintType(42),
			uint(42),
		},
		{
			testtypes.MyUint8Type(42),
			uint8(42),
		},
		{
			testtypes.MyUint16Type(42),
			uint16(42),
		},
		{
			testtypes.MyUint32Type(42),
			uint32(42),
		},
		{
			testtypes.MyUint64Type(42),
			uint64(42),
		},
		{
			testtypes.MyStringType(""),
			"",
		},
		{
			testtypes.MyByteArrayType(""),
			[]byte(""),
		},
		{
			testtypes.MySliceByteArrayType{
				testtypes.MyByteArrayType(""),
			},
			[][]byte{[]byte("")},
		},
		{
			[]testtypes.MyByteArrayType{testtypes.MyByteArrayType("")},
			[][]byte{[]byte("")},
		},
		{
			[]testtypes.MyIntType{testtypes.MyIntType(42)},
			[]int{42},
		},
		{
			[]testtypes.MyInt8Type{testtypes.MyInt8Type(42)},
			[]int8{42},
		},
		{
			[]testtypes.MyInt16Type{testtypes.MyInt16Type(42)},
			[]int16{42},
		},
		{
			[]testtypes.MyInt32Type{testtypes.MyInt32Type(42)},
			[]int32{42},
		},
		{
			[]testtypes.MyInt64Type{testtypes.MyInt64Type(42)},
			[]int64{42},
		},
		{
			[]testtypes.MyUintType{testtypes.MyUintType(42)},
			[]uint{42},
		},
		{
			[]testtypes.MyUint8Type{testtypes.MyUint8Type(42)},
			[]uint8{42},
		},
		{
			[]testtypes.MyUint16Type{testtypes.MyUint16Type(42)},
			[]uint16{42},
		},
		{
			[]testtypes.MyUint32Type{testtypes.MyUint32Type(42)},
			[]uint32{42},
		},
		{
			[]testtypes.MyUint64Type{testtypes.MyUint64Type(42)},
			[]uint64{42},
		},
		{
			[]testtypes.MyStringType{testtypes.MyStringType("foo")},
			[]string{"foo"},
		},
		{
			[]testtypes.MyFloat64Type{testtypes.MyFloat64Type(42.0)},
			[]float64{42.0},
		},
		{
			[]testtypes.MyFloat32Type{testtypes.MyFloat32Type(42.0)},
			[]float32{42.0},
		},
		{
			[]testtypes.MyBoolType{testtypes.MyBoolType(false)},
			[]bool{false},
		},
		// A type def of a byte array resolves to a []uint8
		{
			testtypes.MyByteArrayType("foo"),
			[]uint8{102, 111, 111},
		},
		// A type def of a slice of byte array resolves to a [][]uint8
		{
			[]testtypes.MyByteArrayType{testtypes.MyByteArrayType("foo")},
			[][]uint8{[]uint8{102, 111, 111}},
		},
		{
			testtypes.MySliceByteArrayType{[]byte("foo")},
			[][]uint8{[]uint8{102, 111, 111}},
		},
		{
			testtypes.MySliceTypeDefByteArrayType{testtypes.MyByteArrayType("foo")},
			[][]uint8{[]uint8{102, 111, 111}},
		},
		// A type def over a slice of primitives resolves to a slice of the
		// primitive
		{
			testtypes.MySliceIntType{42},
			[]int{42},
		},
		// A type def over a slice of type def primitives resolves to a slice
		// of the primitive.
		{
			testtypes.MySliceTypeDefIntType{testtypes.MyIntType(42)},
			[]int{42},
		},
		// Slice of slice of type def primitives resolves to slice of slice of
		// the primitive.
		{
			[][]testtypes.MyIntType{
				[]testtypes.MyIntType{testtypes.MyIntType(42)},
			},
			[][]int{
				[]int{42},
			},
		},
	}

	t.Run("resolved", func(t *testing.T) {
		assert := assert.New(t)
		for _, pair := range resolved {
			subject := pair[0]
			exp := pair[1]
			got := types.ResolveTypeDef(subject)
			assert.Equal(exp, got)
		}
	})
}
