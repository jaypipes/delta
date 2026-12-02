package types

import (
	"reflect"
)

// IsSlice returns true if the supplied subject is a slice of something.
func IsSlice(subject any) bool {
	if subject == nil {
		return false
	}
	return reflect.TypeOf(subject).Kind() == reflect.Slice
}

// IsSliceScalar returns true if the supplied subject is a slice of scalars.
func IsSliceScalar(subject any) bool {
	return IsSlicePrimitive(subject) || IsSlicePrimitiveTypeDef(subject)
}

// IsSliceInteger returns true if the supplied subject is a slice of integers.
func IsSliceInteger(subject any) bool {
	if !IsSlice(subject) {
		return false
	}
	return IsIntegerType(reflect.TypeOf(subject).Elem())
}

// sliceElementKind returns the [reflect.Kind] of the supplied slice of
// scalar's elements.
func sliceElementKind(subject any) reflect.Kind {
	el := reflect.TypeOf(subject).Elem()
	return el.Kind()
}

// SliceElementZeroValue returns the zero value of the supplied slice's element
// type.
func SliceElementZeroValue(subject any) any {
	if !IsSlice(subject) {
		return nil
	}
	if IsTypeDef(subject) {
		subject = ResolveTypeDef(subject)
	}
	switch subject.(type) {
	case []int:
		return int(0)
	case []int8:
		return int8(0)
	case []int16:
		return int16(0)
	case []int32:
		return int32(0)
	case []int64:
		return int64(0)
	case []uint:
		return uint(0)
	case []uint8:
		return uint8(0)
	case []uint16:
		return uint16(0)
	case []uint32:
		return uint32(0)
	case []uint64:
		return uint64(0)
	case []float32:
		return float32(0)
	case []float64:
		return float64(0)
	case []string:
		return string("")
	case []bool:
		return bool(false)
	default:
		if IsMatrixScalar(subject) {
			innerEl := reflect.TypeOf(subject).Elem().Elem()
			innerElKind := innerEl.Kind()
			switch innerElKind {
			case reflect.Int:
				return []int{}
			case reflect.Int8:
				return []int8{}
			case reflect.Int16:
				return []int16{}
			case reflect.Int32:
				return []int32{}
			case reflect.Int64:
				return []int64{}
			case reflect.Uint:
				return []uint{}
			case reflect.Uint8:
				return []uint8{}
			case reflect.Uint16:
				return []uint16{}
			case reflect.Uint32:
				return []uint32{}
			case reflect.Uint64:
				return []uint64{}
			case reflect.Float32:
				return []float32{}
			case reflect.Float64:
				return []float64{}
			case reflect.String:
				return []string{}
			case reflect.Bool:
				return []bool{}
			default:
				return nil
			}
		}
		return nil
	}
}

// makeSlicePrimitive creates a slice of underlying primitive for the supplied
// slice of scalar type defs.
//
// If subject is not a slice of scalars, returns nil.
func makeSlicePrimitive(subject any) any {
	if subject == nil {
		return nil
	}
	v := reflect.ValueOf(subject)
	size := v.Len()
	innerKind := sliceElementKind(subject)

	switch innerKind {
	case reflect.Int:
		out := make([]int, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = int(el.Int())
		}
		return out
	case reflect.Int8:
		out := make([]int8, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = int8(el.Int())
		}
		return out
	case reflect.Int16:
		out := make([]int16, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = int16(el.Int())
		}
		return out
	case reflect.Int32:
		out := make([]int32, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = int32(el.Int())
		}
		return out
	case reflect.Int64:
		out := make([]int64, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = el.Int()
		}
		return out
	case reflect.Uint:
		out := make([]uint, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = uint(el.Uint())
		}
		return out
	case reflect.Uint8:
		out := make([]uint8, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = uint8(el.Uint())
		}
		return out
	case reflect.Uint16:
		out := make([]uint16, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = uint16(el.Uint())
		}
		return out
	case reflect.Uint32:
		out := make([]uint32, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = uint32(el.Uint())
		}
		return out
	case reflect.Uint64:
		out := make([]uint64, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = el.Uint()
		}
		return out
	case reflect.Float32:
		out := make([]float32, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = float32(el.Float())
		}
		return out
	case reflect.Float64:
		out := make([]float64, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = el.Float()
		}
		return out
	case reflect.String:
		out := make([]string, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = el.String()
		}
		return out
	case reflect.Bool:
		out := make([]bool, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			out[x] = el.Bool()
		}
		return out
	default:
		return nil
	}
}

// IsMatrix returns true if the supplied subject is a slice of slice of
// something.
func IsMatrix(subject any) bool {
	if !IsSlice(subject) {
		return false
	}
	return reflect.TypeOf(subject).Elem().Kind() == reflect.Slice
}

// IsMatrixScalar returns true if the supplied subject is a slice of slice of
// scalars.
func IsMatrixScalar(subject any) bool {
	if !IsMatrix(subject) {
		return false
	}
	return IsScalarKind(matrixInnerElementKind(subject))
}

// matrixInnerElementKind returns the [reflect.Kind] of the supplied matrix's
// inner slice.
func matrixInnerElementKind(subject any) reflect.Kind {
	innerEl := reflect.TypeOf(subject).Elem().Elem()
	return innerEl.Kind()
}

// makeMatrixPrimitive creates a slice of slice of underlying primitive for the
// supplied matrix of scalars.
//
// If subject is not a matrix of scalars, returns nil.
func makeMatrixPrimitive(subject any, capacity int) any {
	if !IsMatrixScalar(subject) {
		return nil
	}

	innerKind := matrixInnerElementKind(subject)

	switch innerKind {
	case reflect.Int:
		return make([][]int, capacity)
	case reflect.Int8:
		return make([][]int8, capacity)
	case reflect.Int16:
		return make([][]int16, capacity)
	case reflect.Int32:
		return make([][]int32, capacity)
	case reflect.Int64:
		return make([][]int64, capacity)
	case reflect.Uint:
		return make([][]uint, capacity)
	case reflect.Uint8:
		return make([][]uint8, capacity)
	case reflect.Uint16:
		return make([][]uint16, capacity)
	case reflect.Uint32:
		return make([][]uint32, capacity)
	case reflect.Uint64:
		return make([][]uint64, capacity)
	case reflect.Float32:
		return make([][]float32, capacity)
	case reflect.Float64:
		return make([][]float64, capacity)
	case reflect.String:
		return make([][]string, capacity)
	case reflect.Bool:
		return make([][]bool, capacity)
	default:
		return nil
	}
}

func matrixPrimitiveSetRowAt(
	matrix any,
	index int,
	rowAny any,
) {
	switch matrix := matrix.(type) {
	case [][]int:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]int)
	case [][]int8:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]int8)
	case [][]int16:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]int16)
	case [][]int32:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]int32)
	case [][]int64:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]int64)
	case [][]uint:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]uint)
	case [][]uint8:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]uint8)
	case [][]uint16:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]uint16)
	case [][]uint32:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]uint32)
	case [][]uint64:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]uint64)
	case [][]float32:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]float32)
	case [][]float64:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]float64)
	case [][]string:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]string)
	case [][]bool:
		row := makeSlicePrimitive(rowAny)
		matrix[index] = row.([]bool)
	}
}

// IsSlicePrimitive returns true if the supplied subject is a slice of
// one of the build-in scalar primitive types.
func IsSlicePrimitive(subject any) bool {
	switch subject.(type) {
	case
		[]int, []int8, []int16, []int32, []int64,
		[]uint, []uint8, []uint16, []uint32, []uint64,
		[]float32, []float64,
		[]string,
		[]bool:
		return true
	default:
		return false
	}
}

// IsSlicePrimitiveTypeDef returns true if the supplied subject is a slice of
// Go type definition that defines a built-in primitive as a custom type.
func IsSlicePrimitiveTypeDef(subject any) bool {
	if !IsSlice(subject) || IsSlicePrimitive(subject) {
		return false
	}
	et := reflect.TypeOf(subject).Elem()
	ek := et.Kind()
	switch ek {
	case
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.String:
		return true
	default:
		return false
	}
}
