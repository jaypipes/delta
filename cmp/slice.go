package cmp

import (
	"slices"
	"strconv"

	"github.com/jaypipes/delta/types"
	"github.com/jaypipes/delta/types/cast"
	"github.com/jaypipes/delta/types/convert"
)

// comparableSlices returns true if the two supplied slices are comparable per
// the supplied Options.
//
// Any type definition arguments will have already been resolved to their
// underlying slice of primitives.
func comparableSlices(a any, b any, opts Options) bool {
	elA := types.SliceElementZeroValue(a)
	elB := types.SliceElementZeroValue(b)
	if elA == nil || elB == nil {
		return false
	}
	return comparableAny(elA, elB, opts)
}

// compareSlices returns 0 if the value of the supplied slices are equal per
// the supplied Options, -1 if the value of a is less than b and 1 if the value
// of a is greater than b.
func compareSlices(a any, b any, opts Options) int {
	aIsSliceScalar := types.IsSliceScalar(a)
	bIsSliceScalar := types.IsSliceScalar(b)

	if aIsSliceScalar && bIsSliceScalar {
		return compareSliceScalars(a, b, opts)
	}

	// We can compare a slice of []byte to a slice of string, though.
	if types.IsMatrix(a) || types.IsMatrix(b) {
		return compareSliceScalars(a, b, opts)
	}

	// You cannot compare a slice of scalar to a slice of non-scalar, so if
	// only one argument is a slice of scalar, we don't need to go any further.

	if aIsSliceScalar || bIsSliceScalar {
		return 0
	}

	//  TODO
	return 0
}

func compareSliceScalars(a any, b any, opts Options) int {
	switch {
	case opts.NoCast:
		return compareSliceScalarsNoCast(a, b)
	case opts.NoConvert:
		return compareSliceScalarsCast(a, b)
	default:
		return compareSliceScalarsConvert(a, b)
	}
}

func compareSliceSizeDifference(lenA, lenB int) int {
	if lenA < lenB {
		return -1
	} else if lenA > lenB {
		return 1
	} else {
		return 0
	}
}

func compareSliceScalarsNoCast(a any, b any) int {
	switch a := a.(type) {
	case []int:
		switch b := b.(type) {
		case []int:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []int8:
		switch b := b.(type) {
		case []int8:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []int16:
		switch b := b.(type) {
		case []int16:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []int32:
		switch b := b.(type) {
		// Note that rune is a type alias for int32
		case []int32:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []int64:
		switch b := b.(type) {
		case []int64:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []uint:
		switch b := b.(type) {
		case []uint:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []uint8:
		switch b := b.(type) {
		// Note that byte is a type alias for uint8
		case []uint8:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []uint16:
		switch b := b.(type) {
		case []uint16:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []uint32:
		switch b := b.(type) {
		case []uint32:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []uint64:
		switch b := b.(type) {
		case []uint64:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []string:
		switch b := b.(type) {
		case []string:
			return slices.Compare(a, b)
		// string is just an immutable []byte
		case [][]byte:
			bs := make([]string, len(b))
			for x, el := range b {
				bs[x] = string(el)
			}
			return slices.Compare(a, bs)
		default:
			return 0
		}
	case [][]byte:
		switch b := b.(type) {
		case [][]byte:
			as := make([]string, len(a))
			bs := make([]string, len(b))
			for x := range len(a) {
				as[x] = string(a[x])
			}
			for x := range len(b) {
				bs[x] = string(b[x])
			}
			return slices.Compare(as, bs)
		// string is just an immutable []byte
		case []string:
			as := make([]string, len(a))
			for x := range len(a) {
				as[x] = string(a[x])
			}
			return slices.Compare(as, b)
		default:
			return 0
		}
	case []float32:
		switch b := b.(type) {
		case []float32:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []float64:
		switch b := b.(type) {
		case []float64:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.CompareFunc(a, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	default:
		return 0
	}
}

func compareSliceScalarsCast(a any, b any) int {
	switch a := a.(type) {
	case []int, []int8, []int16, []int32, []int64:
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			ai, _ := cast.ToSliceInt64(a)
			bi, _ := cast.ToSliceInt64(b)
			return slices.Compare(ai, bi)
		default:
			return 0
		}
	case []uint, []uint8, []uint16, []uint32, []uint64:
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			au, _ := cast.ToSliceUint64(a)
			bu, _ := cast.ToSliceUint64(b)
			return slices.Compare(au, bu)
		default:
			return 0
		}
	case []string, [][]byte:
		as, _ := cast.ToSliceString(a)
		switch b := b.(type) {
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			return slices.Compare(as, bs)
		default:
			return 0
		}
	case []float32:
		switch b := b.(type) {
		case []float32:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []float64:
		switch b := b.(type) {
		case []float64:
			return slices.Compare(a, b)
		default:
			return 0
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.CompareFunc(a, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	default:
		return 0
	}
}

func compareSliceScalarsConvert(a any, b any) int {
	switch a := a.(type) {
	case []int, []int8, []int16, []int32, []int64:
		// Never an error for Integer types.
		ai, _ := cast.ToSliceInt64(a)
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64,
			[]float32, []float64:
			// Never an error for Integer types.
			bi, _ := cast.ToSliceInt64(b)
			return slices.Compare(ai, bi)
		case []string, [][]byte:
			bi, ok := convert.ToSliceInt64(b)
			if !ok {
				return 0
			}
			return slices.Compare(ai, bi)
		case []bool:
			ab := make([]bool, len(ai))
			for x, el := range ai {
				ab[x] = el != int64(0)
			}
			return slices.CompareFunc(ab, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	case []uint, []uint8, []uint16, []uint32, []uint64:
		// Never an error for Integer types.
		au, _ := cast.ToSliceUint64(a)
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64,
			[]float32, []float64:
			// Never an error for Integer types.
			bu, _ := cast.ToSliceUint64(b)
			return slices.Compare(au, bu)
		case []string, [][]byte:
			bu, ok := convert.ToSliceUint64(b)
			if !ok {
				return 0
			}
			return slices.Compare(au, bu)
		case []bool:
			ab := make([]bool, len(au))
			for x, el := range au {
				ab[x] = el != uint64(0)
			}
			return slices.CompareFunc(ab, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	case []string, [][]byte:
		as, _ := cast.ToSliceString(a)
		switch b := b.(type) {
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			return slices.Compare(as, bs)
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error converting slices of integer to slices of string.
			bs, _ := convert.ToSliceString(b)
			return slices.Compare(as, bs)
		case []float32, []float64:
			bf, _ := cast.ToSliceFloat64(b)
			if len(as) < len(bf) {
				return -1
			} else if len(as) > len(bf) {
				return 1
			}
			bs := make([]string, len(bf))
			for x, el := range bf {
				places, err := convert.DecimalPlacesInFloatString(as[x])
				if err != nil {
					return 0
				}
				bs[x] = convert.ToFloatString(el, places)
			}
			return slices.Compare(as, bs)
		case []bool:
			// NOTE(jaypipes): When comparing strings and bools, the strings
			// are converted to bools, not the other way round.
			if len(as) < len(b) {
				return -1
			} else if len(as) > len(b) {
				return 1
			}
			ab := make([]bool, len(as))
			for x, el := range as {
				sb, err := strconv.ParseBool(el)
				if err != nil {
					return 0
				}
				ab[x] = sb
			}
			return slices.CompareFunc(ab, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	case []float32, []float64:
		af, _ := cast.ToSliceFloat64(a)
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64,
			[]float32, []float64:
			bf, _ := cast.ToSliceFloat64(b)
			return slices.Compare(af, bf)
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			if len(af) < len(bs) {
				return -1
			} else if len(af) > len(bs) {
				return 1
			}
			as := make([]string, len(af))
			for x, el := range af {
				places, err := convert.DecimalPlacesInFloatString(bs[x])
				if err != nil {
					return 0
				}
				as[x] = convert.ToFloatString(el, places)
			}
			return slices.Compare(as, bs)
		default:
			return 0
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.CompareFunc(a, b, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			if len(a) < len(bs) {
				return -1
			} else if len(a) > len(bs) {
				return 1
			}
			bb := make([]bool, len(a))
			for x, el := range bs {
				sb, err := strconv.ParseBool(el)
				if err != nil {
					return 0
				}
				bb[x] = sb
			}
			return slices.CompareFunc(a, bb, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			bi, _ := cast.ToSliceInt64(b)
			if len(a) < len(bi) {
				return -1
			} else if len(a) > len(bi) {
				return 1
			}
			bb := make([]bool, len(a))
			for x, el := range bi {
				bb[x] = el != int64(0)
			}
			return slices.CompareFunc(a, bb, func(elA, elB bool) int {
				if elA == elB {
					return 0
				} else if elA {
					return 1
				} else {
					return -1
				}
			})
		default:
			return 0
		}
	default:
		return 0
	}
}

// equalSlices returns true if the two supplied slices are equal per the
// supplied Options.
func equalSlices(a any, b any, opts Options) bool {
	aIsSliceScalar := types.IsSliceScalar(a)
	bIsSliceScalar := types.IsSliceScalar(b)

	if aIsSliceScalar && bIsSliceScalar {
		return equalSliceScalars(a, b, opts)
	}

	// We can compare a slice of []byte to a slice of string, though.
	if types.IsMatrix(a) || types.IsMatrix(b) {
		return equalSliceScalars(a, b, opts)
	}

	// You cannot compare a slice of scalar to a slice of non-scalar, so if
	// only one argument is a slice of scalar, we don't need to go any further.

	if aIsSliceScalar || bIsSliceScalar {
		return false
	}

	// TODO)
	return false
}

func equalSliceScalars(a any, b any, opts Options) bool {
	switch {
	case opts.NoCast:
		return equalSliceScalarsNoCast(a, b)
	case opts.NoConvert:
		return equalSliceScalarsCast(a, b)
	default:
		return equalSliceScalarsConvert(a, b)
	}
}

func equalSliceScalarsNoCast(a any, b any) bool {
	switch a := a.(type) {
	case []int:
		switch b := b.(type) {
		case []int:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []int8:
		switch b := b.(type) {
		case []int8:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []int16:
		switch b := b.(type) {
		case []int16:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []int32:
		switch b := b.(type) {
		// Note that rune is a type alias for int32
		case []int32:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []int64:
		switch b := b.(type) {
		case []int64:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []uint:
		switch b := b.(type) {
		case []uint:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []uint8:
		switch b := b.(type) {
		// Note that byte is a type alias for uint8
		case []uint8:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []uint16:
		switch b := b.(type) {
		case []uint16:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []uint32:
		switch b := b.(type) {
		case []uint32:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []uint64:
		switch b := b.(type) {
		case []uint64:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []string:
		switch b := b.(type) {
		case []string:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		// string is just an immutable []byte
		case [][]byte:
			if len(a) != len(b) {
				return false
			}
			bs := make([]string, len(b))
			for x, el := range b {
				bs[x] = string(el)
			}
			slices.Sort(a)
			slices.Sort(bs)
			return slices.Equal(a, bs)
		default:
			return false
		}
	case [][]byte:
		switch b := b.(type) {
		case [][]byte:
			if len(a) != len(b) {
				return false
			}
			as := make([]string, len(a))
			bs := make([]string, len(b))
			for x := range len(a) {
				as[x] = string(a[x])
				bs[x] = string(b[x])
			}
			slices.Sort(as)
			slices.Sort(bs)
			return slices.Equal(as, bs)
		// string is just an immutable []byte
		case []string:
			if len(a) != len(b) {
				return false
			}
			as := make([]string, len(a))
			for x, el := range a {
				as[x] = string(el)
			}
			slices.Sort(as)
			slices.Sort(b)
			return slices.Equal(as, b)
		default:
			return false
		}
	case []float32:
		switch b := b.(type) {
		case []float32:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []float64:
		switch b := b.(type) {
		case []float64:
			if len(a) != len(b) {
				return false
			}
			slices.Sort(a)
			slices.Sort(b)
			return slices.Equal(a, b)
		default:
			return false
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.Equal(a, b)
		default:
			return false
		}
	default:
		return false
	}
}

func equalSliceScalarsCast(a any, b any) bool {
	switch a := a.(type) {
	case []int, []int8, []int16, []int32, []int64:
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			ai, _ := cast.ToSliceInt64(a)
			bi, _ := cast.ToSliceInt64(b)
			if len(ai) != len(bi) {
				return false
			}
			slices.Sort(ai)
			slices.Sort(bi)
			return slices.Equal(ai, bi)
		default:
			return false
		}
	case []uint, []uint8, []uint16, []uint32, []uint64:
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			au, _ := cast.ToSliceUint64(a)
			bu, _ := cast.ToSliceUint64(b)
			if len(au) != len(bu) {
				return false
			}
			slices.Sort(au)
			slices.Sort(bu)
			return slices.Equal(au, bu)
		default:
			return false
		}
	case []string, [][]byte:
		as, _ := cast.ToSliceString(a)
		switch b := b.(type) {
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			if len(as) != len(bs) {
				return false
			}
			slices.Sort(as)
			slices.Sort(bs)
			return slices.Equal(as, bs)
		default:
			return false
		}
	case []float32, []float64:
		af, _ := cast.ToSliceFloat64(a)
		switch b := b.(type) {
		case []float32, []float64:
			bf, _ := cast.ToSliceFloat64(b)
			if len(af) != len(bf) {
				return false
			}
			slices.Sort(af)
			slices.Sort(bf)
			return slices.Equal(af, bf)
		default:
			return false
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.Equal(a, b)
		default:
			return false
		}
	default:
		return false
	}
}

func equalSliceScalarsConvert(a any, b any) bool {
	switch a := a.(type) {
	case []int, []int8, []int16, []int32, []int64:
		// Never an error for Integer types.
		ai, _ := cast.ToSliceInt64(a)
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			bi, _ := cast.ToSliceInt64(b)
			if len(ai) != len(bi) {
				return false
			}
			slices.Sort(ai)
			slices.Sort(bi)
			return slices.Equal(ai, bi)
		case []string, [][]byte,
			[]float32, []float64:
			bi, ok := convert.ToSliceInt64(b)
			if !ok {
				return false
			}
			if len(ai) != len(bi) {
				return false
			}
			slices.Sort(ai)
			slices.Sort(bi)
			return slices.Equal(ai, bi)
		case []bool:
			if len(ai) != len(b) {
				return false
			}
			ab := make([]bool, len(ai))
			for x, el := range ai {
				ab[x] = el != int64(0)
			}
			return slices.Equal(ab, b)
		default:
			return false
		}
	case []uint, []uint8, []uint16, []uint32, []uint64:
		// Never an error for Integer types.
		au, _ := cast.ToSliceUint64(a)
		switch b := b.(type) {
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error for Integer types.
			bu, _ := cast.ToSliceUint64(b)
			if len(au) != len(bu) {
				return false
			}
			slices.Sort(au)
			slices.Sort(bu)
			return slices.Equal(au, bu)
		case
			[]string, [][]byte,
			[]float32, []float64:
			bu, ok := convert.ToSliceUint64(b)
			if !ok {
				return false
			}
			if len(au) != len(bu) {
				return false
			}
			slices.Sort(au)
			slices.Sort(bu)
			return slices.Equal(au, bu)
		case []bool:
			if len(au) != len(b) {
				return false
			}
			ab := make([]bool, len(au))
			for x, el := range au {
				ab[x] = el != uint64(0)
			}
			return slices.Equal(ab, b)
		default:
			return false
		}
	case []string, [][]byte:
		as, _ := cast.ToSliceString(a)
		switch b := b.(type) {
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			if len(as) != len(bs) {
				return false
			}
			slices.Sort(as)
			slices.Sort(bs)
			return slices.Equal(as, bs)
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			// Never an error converting slices of integer to slices of string.
			bs, _ := convert.ToSliceString(b)
			if len(as) != len(bs) {
				return false
			}
			slices.Sort(as)
			slices.Sort(bs)
			return slices.Equal(as, bs)
		case []bool:
			if len(as) != len(b) {
				return false
			}
			ab := make([]bool, len(as))
			for x, el := range as {
				sb, err := strconv.ParseBool(el)
				if err != nil {
					return false
				}
				ab[x] = sb
			}
			return slices.Equal(ab, b)
		default:
			return false
		}
	case []float32, []float64:
		af, _ := cast.ToSliceFloat64(a)
		switch b := b.(type) {
		case []float32, []float64:
			bf, _ := cast.ToSliceFloat64(b)
			if len(af) != len(bf) {
				return false
			}
			slices.Sort(af)
			slices.Sort(bf)
			return slices.Equal(af, bf)
		default:
			return false
		}
	case []bool:
		switch b := b.(type) {
		case []bool:
			return slices.Equal(a, b)
		case []int, []int8, []int16, []int32, []int64,
			[]uint, []uint8, []uint16, []uint32, []uint64:
			bi, _ := cast.ToSliceInt64(b)
			if len(a) != len(bi) {
				return false
			}
			bb := make([]bool, len(bi))
			for x, el := range bi {
				bb[x] = el != int64(0)
			}
			return slices.Equal(a, bb)
		case []string, [][]byte:
			bs, _ := cast.ToSliceString(b)
			if len(a) != len(bs) {
				return false
			}
			bb := make([]bool, len(bs))
			for x, el := range bs {
				sb, err := strconv.ParseBool(el)
				if err != nil {
					return false
				}
				bb[x] = sb
			}
			return slices.Equal(a, bb)
		default:
			return false
		}
	default:
		return false
	}
}
