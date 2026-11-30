package cmp

import (
	"bytes"
	gocmp "cmp"
	"strconv"

	"github.com/jaypipes/delta/types/cast"
	"github.com/jaypipes/delta/types/convert"
)

// comparableScalars returns true if the two supplied scalars are comparable
// per the supplied Options.
//
// Any type definition arguments will have already been resolved to their
// underlying primitives.
func comparableScalars(a any, b any, opts Options) bool {
	switch {
	case opts.NoCast:
		return comparableScalarsNoCast(a, b)
	case opts.NoConvert:
		return comparableScalarsCast(a, b)
	default:
		return convert.Convertible(a, b)
	}
}

// comparableScalarsNoCast returns true if the two supplied scalars are
// comparable with no type casting subjects to the greatest size of the
// underlying Go type before comparison.
func comparableScalarsNoCast(a any, b any) bool {
	switch a.(type) {
	case int:
		switch b.(type) {
		case int:
			return true
		default:
			return false
		}
	case int8:
		switch b.(type) {
		case int8:
			return true
		default:
			return false
		}
	case int16:
		switch b.(type) {
		case int16:
			return true
		default:
			return false
		}
	case int32:
		switch b.(type) {
		case int32:
			return true
		default:
			return false
		}
	case int64:
		switch b.(type) {
		case int64:
			return true
		default:
			return false
		}
	case uint:
		switch b.(type) {
		case uint:
			return true
		default:
			return false
		}
	case uint8:
		switch b.(type) {
		case uint8:
			return true
		default:
			return false
		}
	case uint16:
		switch b.(type) {
		case uint16:
			return true
		default:
			return false
		}
	case uint32:
		switch b.(type) {
		case uint32:
			return true
		default:
			return false
		}
	case uint64:
		switch b.(type) {
		case uint64:
			return true
		default:
			return false
		}
	case string:
		switch b.(type) {
		case string:
			return true
		default:
			return false
		}
	case float32:
		switch b.(type) {
		case float32:
			return true
		default:
			return false
		}
	case float64:
		switch b.(type) {
		case float64:
			return true
		default:
			return false
		}
	case bool:
		switch b.(type) {
		case bool:
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// comparableScalarsNoConvert returns true if the two supplied primitives
// are comparable with type casting but no type conversion.
func comparableScalarsCast(a any, b any) bool {
	switch a.(type) {
	case
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		switch b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			return true
		default:
			return false
		}
	case string:
		switch b.(type) {
		case string:
			return true
		default:
			return false
		}
	case bool:
		switch b.(type) {
		case bool:
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// compareScalars returns 0 if the value of the supplied subjects are equal per
// the supplied Options, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
//
// Any type definition arguments will have already been resolved to their
// underlying primitives.
func compareScalars(a any, b any, opts Options) int {
	switch {
	case opts.NoCast:
		return compareScalarsNoCast(a, b)
	case opts.NoConvert:
		return compareScalarsCast(a, b)
	default:
		return compareScalarsConvert(a, b, opts)
	}
}

// compareBool returns an int representing whether the two bool arguments are
// "less than" each other. If a is the same as b, returns 0. if a is true and b
// is false, returns 1. if a is false and b is true, returns -1.
func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

// compareScalarsNoCast returns 0 if the value of the supplied primitives are
// equal or not comparable, -1 if the value of a is less than b and 1 if the
// value of a is greater than b.
//
// No type casting up to the largest size of the underlying type is done.
func compareScalarsNoCast(a any, b any) int {
	switch a := a.(type) {
	case int:
		switch b := b.(type) {
		case int:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case int8:
		switch b := b.(type) {
		case int8:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case int16:
		switch b := b.(type) {
		case int16:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case int32:
		switch b := b.(type) {
		// Note that rune is a type alias for int32
		case int32:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case int64:
		switch b := b.(type) {
		case int64:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case uint:
		switch b := b.(type) {
		case uint:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case uint8:
		switch b := b.(type) {
		// Note that byte is a type alias for uint8
		case uint8:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case uint16:
		switch b := b.(type) {
		case uint16:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case uint32:
		switch b := b.(type) {
		case uint32:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case uint64:
		switch b := b.(type) {
		case uint64:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case string:
		switch b := b.(type) {
		case string:
			return gocmp.Compare(a, b)
		case []byte:
			return gocmp.Compare(a, string(b))
		default:
			return 0
		}
	case []byte:
		switch b := b.(type) {
		case string:
			return gocmp.Compare(string(a), b)
		case []byte:
			return gocmp.Compare(string(a), string(b))
		default:
			return 0
		}
	case float32:
		switch b := b.(type) {
		case float32:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case float64:
		switch b := b.(type) {
		case float64:
			return gocmp.Compare(a, b)
		default:
			return 0
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return compareBool(a, b)
		default:
			return 0
		}
	default:
		return 0
	}
}

// compareScalarsCast returns 0 if the two supplied primitives are equal with
// type casting to the greatest size of the underlying Go type, -1 if the value
// of a is less than b and 1 if the value of a is greater than b.
func compareScalarsCast(a any, b any) int {
	switch a := a.(type) {
	case int, int8, int16, int32, int64:
		ai, _ := cast.ToInt64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bi, _ := cast.ToInt64(b)
			return gocmp.Compare(ai, bi)
		default:
			return 0
		}
	case uint, uint8, uint16, uint32, uint64:
		au, _ := cast.ToUint64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bu, _ := cast.ToUint64(b)
			return gocmp.Compare(au, bu)
		default:
			return 0
		}
	case float32, float64:
		af, _ := cast.ToFloat64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bf, _ := cast.ToFloat64(b)
			return gocmp.Compare(af, bf)
		default:
			return 0
		}
	case string, []byte:
		as, _ := cast.ToString(a)
		switch b := b.(type) {
		case string, []byte:
			bs, _ := cast.ToString(b)
			return gocmp.Compare(as, bs)
		default:
			return 0
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return compareBool(a, b)
		default:
			return 0
		}
	default:
		return 0
	}
}

// compareScalarsConvert returns 0 if the two supplied primitives are equal
// with type conversion, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
func compareScalarsConvert(a any, b any, opts Options) int {
	switch a := a.(type) {
	case int, int8, int16, int32, int64:
		ai, _ := cast.ToInt64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bi, _ := cast.ToInt64(b)
			return gocmp.Compare(ai, bi)
		case string, []byte:
			bs, _ := cast.ToString(b)
			bi, err := strconv.Atoi(bs)
			if err != nil {
				return 0
			}
			return gocmp.Compare(ai, int64(bi))
		default:
			return 0
		}
	case uint, uint8, uint16, uint32, uint64:
		au, _ := cast.ToUint64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bu, _ := cast.ToUint64(b)
			return gocmp.Compare(au, bu)
		case string, []byte:
			bs, _ := cast.ToString(b)
			bu, err := strconv.Atoi(bs)
			if err != nil {
				return 0
			}
			return gocmp.Compare(au, uint64(bu))
		default:
			return 0
		}
	case float32, float64:
		af, _ := cast.ToFloat64(a)
		switch b := b.(type) {
		case float32, float64:
			bf, _ := cast.ToFloat64(b)
			return gocmp.Compare(af, bf)
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64:
			bf, _ := cast.ToFloat64(b)
			return gocmp.Compare(af, bf)
		case string, []byte:
			bs, _ := cast.ToString(b)
			// String and Float ScalarTypes are equivalent comparable. When
			// comparing String and Float scalars, [Equivalent] determines the
			// number of decimal places in the String scalar and uses
			// [fmt.Sprintf] to create a `string` from the underlying `float`
			// value and then compares the resulting strings to each other.
			places, err := convert.DecimalPlacesInFloatString(bs)
			if err != nil {
				return 0
			}
			as := convert.ToFloatString(af, places)
			return gocmp.Compare(as, bs)
		default:
			return 0
		}
	case string, []byte:
		as, _ := cast.ToString(a)
		switch b := b.(type) {
		case string, []byte:
			bs, _ := cast.ToString(b)
			return gocmp.Compare(as, bs)
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64:
			bi, _ := cast.ToInt64(b)
			bs := strconv.Itoa(int(bi))
			return gocmp.Compare(as, bs)
		case float32, float64:
			bf, _ := cast.ToFloat64(b)
			places, err := convert.DecimalPlacesInFloatString(as)
			if err != nil {
				return 0
			}
			bs := convert.ToFloatString(bf, places)
			return gocmp.Compare(as, bs)
		case bool:
			ab, err := strconv.ParseBool(as)
			if err != nil {
				return 0
			}
			return compareBool(ab, b)
		default:
			return 0
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return compareBool(a, b)
		case string, []byte:
			bs, _ := cast.ToString(b)
			bb, err := strconv.ParseBool(bs)
			if err != nil {
				return 0
			}
			return compareBool(a, bb)
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64:
			bi, _ := cast.ToInt64(b)
			return compareBool(a, (bi != int64(0)))
		default:
			return 0
		}
	default:
		return 0
	}
}

// equalScalars returns true if the two supplied scalars are equal
// per the supplied Options.
//
// Any type definition arguments will have already been resolved to their
// underlying primitives.
func equalScalars(a any, b any, opts Options) bool {
	switch {
	case opts.NoCast:
		return equalScalarsNoCast(a, b)
	case opts.NoConvert:
		return equalScalarsCast(a, b)
	default:
		return equalScalarsConvert(a, b, opts)
	}
}

// equalScalarsNoCast returns true if the two supplied primitives are equal
// with no type casting up to the largest size of the underlying type before
// comparison.
func equalScalarsNoCast(a any, b any) bool {
	switch a := a.(type) {
	case int:
		switch b := b.(type) {
		case int:
			return a == b
		default:
			return false
		}
	case int8:
		switch b := b.(type) {
		case int8:
			return a == b
		default:
			return false
		}
	case int16:
		switch b := b.(type) {
		case int16:
			return a == b
		default:
			return false
		}
	case int32:
		switch b := b.(type) {
		// Note that rune is a type alias for int32
		case int32:
			return a == b
		default:
			return false
		}
	case int64:
		switch b := b.(type) {
		case int64:
			return a == b
		default:
			return false
		}
	case uint:
		switch b := b.(type) {
		case uint:
			return a == b
		default:
			return false
		}
	case uint8:
		switch b := b.(type) {
		// Note that byte is a type alias for uint8
		case uint8:
			return a == b
		default:
			return false
		}
	case uint16:
		switch b := b.(type) {
		case uint16:
			return a == b
		default:
			return false
		}
	case uint32:
		switch b := b.(type) {
		case uint32:
			return a == b
		default:
			return false
		}
	case uint64:
		switch b := b.(type) {
		case uint64:
			return a == b
		default:
			return false
		}
	// when one argument is a string and the other is a []byte, we check for
	// equality via casting the []byte to a string.
	case string:
		switch b := b.(type) {
		case string:
			return a == b
		case []byte:
			return a == string(b)
		default:
			return false
		}
	case []byte:
		switch b := b.(type) {
		case string:
			return string(a) == b
		case []byte:
			return bytes.Equal(a, b)
		default:
			return false
		}
	case float32:
		switch b := b.(type) {
		case float32:
			return a == b
		default:
			return false
		}
	case float64:
		switch b := b.(type) {
		case float64:
			return a == b
		default:
			return false
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return a == b
		default:
			return false
		}
	default:
		return false
	}
}

// equalScalarsCast returns true if the two supplied primitives are equal with
// type casting to the greatest size of the underlying Go type.
func equalScalarsCast(a any, b any) bool {
	switch a := a.(type) {
	case int, int8, int16, int32, int64:
		switch b := b.(type) {
		case int, int8, int16, int32, int64:
			ai, _ := cast.ToInt64(a)
			bi, _ := cast.ToInt64(b)
			return ai == bi
		case uint, uint8, uint16, uint32, uint64:
			ai, _ := cast.ToInt64(a)
			bi, _ := cast.ToInt64(b)
			return ai == bi
		default:
			return false
		}
	case uint, uint8, uint16, uint32, uint64:
		switch b := b.(type) {
		case int, int8, int16, int32, int64:
			av, _ := cast.ToUint64(a)
			bv, _ := cast.ToUint64(b)
			return av == bv
		case uint, uint8, uint16, uint32, uint64:
			av, _ := cast.ToUint64(a)
			bv, _ := cast.ToUint64(b)
			return av == bv
		default:
			return false
		}
	case float32:
		switch b := b.(type) {
		case float32:
			return a == b
		default:
			return false
		}
	case float64:
		switch b := b.(type) {
		case float64:
			return a == b
		default:
			return false
		}
	// when one argument is a string and the other is a []byte, we check for
	// equality via casting the []byte to a string.
	case string:
		switch b := b.(type) {
		case string:
			return a == b
		case []byte:
			return a == string(b)
		default:
			return false
		}
	case []byte:
		switch b := b.(type) {
		case string:
			return string(a) == b
		case []byte:
			return bytes.Equal(a, b)
		default:
			return false
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return a == b
		default:
			return false
		}
	default:
		return false
	}
}

// equalScalarsConvert returns true if the two supplied primitives are equal
// with type conversion.
func equalScalarsConvert(a any, b any, opts Options) bool {
	switch a := a.(type) {
	case int, int8, int16, int32, int64:
		ai, _ := cast.ToInt64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bi, _ := cast.ToInt64(b)
			return ai == bi
		case string, []byte:
			bs, _ := cast.ToString(b)
			bi, err := strconv.Atoi(bs)
			if err != nil {
				return false
			}
			return ai == int64(bi)
		case bool:
			return (ai == int64(0)) == b
		default:
			return false
		}
	case uint, uint8, uint16, uint32, uint64:
		au, _ := cast.ToUint64(a)
		switch b := b.(type) {
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64:
			bu, _ := cast.ToUint64(b)
			return au == bu
		case string, []byte:
			bs, _ := cast.ToString(b)
			bu, err := strconv.Atoi(bs)
			if err != nil {
				return false
			}
			return au == uint64(bu)
		case bool:
			return (au == uint64(0)) == b
		default:
			return false
		}
	case float32, float64:
		af, _ := cast.ToFloat64(a)
		switch b := b.(type) {
		case float32, float64:
			bf, _ := cast.ToFloat64(b)
			return af == bf
		case
			int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64:
			bf, _ := cast.ToFloat64(b)
			return af == bf
		case string:
			// String and Float ScalarTypes are equivalent comparable. When
			// comparing String and Float scalars, [Equivalent] determines the
			// number of decimal places in the String scalar and uses
			// [fmt.Sprintf] to create a `string` from the underlying `float`
			// value and then compares the resulting strings to each other.
			bs, _ := cast.ToString(b)
			places, err := convert.DecimalPlacesInFloatString(b)
			if err != nil {
				return false
			}
			as := convert.ToFloatString(af, places)
			return as == bs
		default:
			return false
		}
	// when one argument is a string and the other is a []byte, we check for
	// equality via casting the []byte to a string.
	case string:
		switch b := b.(type) {
		case string:
			return a == b
		case []byte:
			return a == string(b)
		case
			int, int8, int16, int32, int64:
			bi, _ := cast.ToInt64(b)
			bs := strconv.Itoa(int(bi))
			return a == bs
		case
			uint, uint8, uint16, uint32, uint64:
			bu, _ := cast.ToUint64(b)
			bs := strconv.Itoa(int(bu))
			return a == bs
		case float32, float64:
			bf, _ := cast.ToFloat64(b)
			places, err := convert.DecimalPlacesInFloatString(a)
			if err != nil {
				return false
			}
			bs := convert.ToFloatString(bf, places)
			return a == bs
		case bool:
			ab, err := strconv.ParseBool(a)
			if err != nil {
				return false
			}
			return ab == b
		default:
			return false
		}
	case []byte:
		as := string(a)
		switch b := b.(type) {
		case string:
			return as == b
		case []byte:
			return bytes.Equal(a, b)
		case
			int, int8, int16, int32, int64:
			bi, _ := cast.ToInt64(b)
			bs := strconv.Itoa(int(bi))
			return as == bs
		case
			uint, uint8, uint16, uint32, uint64:
			bu, _ := cast.ToUint64(b)
			bs := strconv.Itoa(int(bu))
			return as == bs
		case float32, float64:
			bf, _ := cast.ToFloat64(b)
			places, err := convert.DecimalPlacesInFloatString(as)
			if err != nil {
				return false
			}
			bs := convert.ToFloatString(bf, places)
			return as == bs
		case bool:
			ab, err := strconv.ParseBool(as)
			if err != nil {
				return false
			}
			return ab == b
		default:
			return false
		}
	case bool:
		switch b := b.(type) {
		case bool:
			return a == b
		case string, []byte:
			bs, _ := cast.ToString(b)
			bb, err := strconv.ParseBool(bs)
			if err != nil {
				return false
			}
			return a == bb
		case
			int, int8, int16, int32, int64:
			bi, _ := cast.ToInt64(b)
			return a == (bi == int64(0))
		case
			uint, uint8, uint16, uint32, uint64:
			bu, _ := cast.ToUint64(b)
			return a == (bu == uint64(0))
		default:
			return false
		}
	default:
		return false
	}
}
