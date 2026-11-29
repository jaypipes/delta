package types

import (
	"reflect"
)

// IsTypeDef returns true if the supplied subject is a type definition or a
// slice containing a type definition.
func IsTypeDef(subject any) bool {
	return firstTypeDefName(subject) != ""
}

// IsTypeDefPrimitive returns true if the supplied subject is a type definition
// over a Go primitive.
func IsTypeDefPrimitive(subject any) bool {
	switch {
	case subject == nil:
		return false
	case IsSlice(subject):
		return false
	case IsRecord(subject):
		return false
	default:
		return firstTypeDefName(subject) != ""
	}
}

// firstTypeDefName returns the string name of the supplied subject's first
// type definition.
//
// If subject is not a type definition or a slice containing a type definition,
// returns "".
func firstTypeDefName(subject any) string {
	if subject == nil {
		return ""
	}
	var t reflect.Type
	if st, ok := subject.(reflect.Type); ok {
		t = st
	} else {
		t = reflect.TypeOf(subject)
	}
	// NOTE(jaypipes): Couldn't figure out a better way of doing this since
	// t.Name() returns the string name of the underlying primitive type if the
	// subject is NOT a type definition over a primitive type.
	k := t.Kind()
	n := t.Name()
	switch k {
	case reflect.Bool:
		if n == "bool" {
			return ""
		}
	case reflect.Int:
		if n == "int" {
			return ""
		}
	case reflect.Int8:
		if n == "int8" {
			return ""
		}
	case reflect.Int16:
		if n == "int16" {
			return ""
		}
	case reflect.Int32:
		if n == "int32" {
			return ""
		}
	case reflect.Int64:
		if n == "int64" {
			return ""
		}
	case reflect.Uint:
		if n == "uint" {
			return ""
		}
	case reflect.Uint8:
		if n == "uint8" {
			return ""
		}
	case reflect.Uint16:
		if n == "uint16" {
			return ""
		}
	case reflect.Uint32:
		if n == "uint32" {
			return ""
		}
	case reflect.Uint64:
		if n == "uint64" {
			return ""
		}
	case reflect.Float32:
		if n == "float32" {
			return ""
		}
	case reflect.Float64:
		if n == "float64" {
			return ""
		}
	case reflect.String:
		if n == "string" {
			return ""
		}
	case reflect.Slice:
		if n != "" {
			return n
		}
		return firstTypeDefName(t.Elem())
	default:
		return ""
	}
	return n
}

// ResolveTypeDef returns the underlying primitive of the type definition.
//
// If the subject is not a type definition or is itself nil, returns nil.
func ResolveTypeDef(subject any) any {
	switch {
	case subject == nil:
		return nil
	case IsPrimitive(subject) || !IsTypeDef(subject):
		return nil
	case IsSliceScalar(subject):
		return makeSlicePrimitive(subject)
	case IsMatrixScalar(subject):
		v := reflect.ValueOf(subject)
		size := v.Len()
		out := makeMatrixPrimitive(subject, size)
		for x := 0; x < size; x++ {
			el := v.Index(x)
			matrixPrimitiveSetRowAt(out, x, el.Interface())
		}
		return out
	default:
		t := reflect.TypeOf(subject)
		k := t.Kind()
		v := reflect.ValueOf(subject)
		switch k {
		case reflect.Bool:
			return v.Bool()
		case reflect.Int:
			return v.Convert(reflect.TypeOf(int(0))).Interface().(int)
		case reflect.Int8:
			return v.Convert(reflect.TypeOf(int8(0))).Interface().(int8)
		case reflect.Int16:
			return v.Convert(reflect.TypeOf(int16(0))).Interface().(int16)
		case reflect.Int32:
			return v.Convert(reflect.TypeOf(int32(0))).Interface().(int32)
		case reflect.Int64:
			return v.Convert(reflect.TypeOf(int64(0))).Interface().(int64)
		case reflect.Uint:
			return v.Convert(reflect.TypeOf(uint(0))).Interface().(uint)
		case reflect.Uint8:
			return v.Convert(reflect.TypeOf(uint8(0))).Interface().(uint8)
		case reflect.Uint16:
			return v.Convert(reflect.TypeOf(uint16(0))).Interface().(uint16)
		case reflect.Uint32:
			return v.Convert(reflect.TypeOf(uint32(0))).Interface().(uint32)
		case reflect.Uint64:
			return v.Convert(reflect.TypeOf(uint64(0))).Interface().(uint64)
		case reflect.Float32:
			return v.Convert(reflect.TypeOf(float32(0))).Interface().(float32)
		case reflect.Float64:
			return v.Convert(reflect.TypeOf(float64(0))).Interface().(float64)
		case reflect.String:
			return v.String()
		default:
			return nil
		}
	}
}
