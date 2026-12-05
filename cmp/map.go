package cmp

import (
	gocmp "cmp"
	"maps"
	"slices"

	"github.com/jaypipes/delta/types"
	"github.com/samber/lo"
)

func comparableMaps(a any, b any, opts Options) bool {
	aKeyType := types.MapKeyType(a)
	bKeyType := types.MapKeyType(b)

	if !comparableTypes(aKeyType, bKeyType, opts) {
		return false
	}

	aValType := types.MapValueType(a)
	bValType := types.MapValueType(b)

	return comparableTypes(aValType, bValType, opts)
}

func compareMaps(a any, b any, opts Options) int {
	switch a := a.(type) {
	// string key
	case map[string]string:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string][]byte:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]int:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]int8:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]int16:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]int32:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]int64:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]uint:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]uint8:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]uint16:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]uint32:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]uint64:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]float32:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]float64:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[string]bool:
		switch b := b.(type) {
		case map[string]string:
			return compareMapsScalar(a, b, opts)
		case map[string][]byte:
			return compareMapsScalar(a, b, opts)
		case map[string]int:
			return compareMapsScalar(a, b, opts)
		case map[string]int8:
			return compareMapsScalar(a, b, opts)
		case map[string]int16:
			return compareMapsScalar(a, b, opts)
		case map[string]int32:
			return compareMapsScalar(a, b, opts)
		case map[string]int64:
			return compareMapsScalar(a, b, opts)
		case map[string]uint:
			return compareMapsScalar(a, b, opts)
		case map[string]uint8:
			return compareMapsScalar(a, b, opts)
		case map[string]uint16:
			return compareMapsScalar(a, b, opts)
		case map[string]uint32:
			return compareMapsScalar(a, b, opts)
		case map[string]uint64:
			return compareMapsScalar(a, b, opts)
		case map[string]float32:
			return compareMapsScalar(a, b, opts)
		case map[string]float64:
			return compareMapsScalar(a, b, opts)
		case map[string]bool:
			return compareMapsScalar(a, b, opts)
		}

	// int key
	case map[int]string:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int][]byte:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]int:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]int8:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]int16:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]int32:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]int64:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]uint:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]uint8:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]uint16:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]uint32:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]uint64:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]float32:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]float64:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int]bool:
		switch b := b.(type) {
		case map[int]string:
			return compareMapsScalar(a, b, opts)
		case map[int][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int]int:
			return compareMapsScalar(a, b, opts)
		case map[int]int8:
			return compareMapsScalar(a, b, opts)
		case map[int]int16:
			return compareMapsScalar(a, b, opts)
		case map[int]int32:
			return compareMapsScalar(a, b, opts)
		case map[int]int64:
			return compareMapsScalar(a, b, opts)
		case map[int]uint:
			return compareMapsScalar(a, b, opts)
		case map[int]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int]float32:
			return compareMapsScalar(a, b, opts)
		case map[int]float64:
			return compareMapsScalar(a, b, opts)
		case map[int]bool:
			return compareMapsScalar(a, b, opts)
		}

	// int8 key
	case map[int8]string:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8][]byte:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]int:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]int8:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]int16:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]int32:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]int64:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]uint:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]uint8:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]uint16:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]uint32:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]uint64:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]float32:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]float64:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int8]bool:
		switch b := b.(type) {
		case map[int8]string:
			return compareMapsScalar(a, b, opts)
		case map[int8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int8]int:
			return compareMapsScalar(a, b, opts)
		case map[int8]int8:
			return compareMapsScalar(a, b, opts)
		case map[int8]int16:
			return compareMapsScalar(a, b, opts)
		case map[int8]int32:
			return compareMapsScalar(a, b, opts)
		case map[int8]int64:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int8]float32:
			return compareMapsScalar(a, b, opts)
		case map[int8]float64:
			return compareMapsScalar(a, b, opts)
		case map[int8]bool:
			return compareMapsScalar(a, b, opts)
		}

	// int16 key
	case map[int16]string:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16][]byte:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]int:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]int8:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]int16:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]int32:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]int64:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]uint:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]uint8:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]uint16:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]uint32:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]uint64:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]float32:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]float64:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int16]bool:
		switch b := b.(type) {
		case map[int16]string:
			return compareMapsScalar(a, b, opts)
		case map[int16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int16]int:
			return compareMapsScalar(a, b, opts)
		case map[int16]int8:
			return compareMapsScalar(a, b, opts)
		case map[int16]int16:
			return compareMapsScalar(a, b, opts)
		case map[int16]int32:
			return compareMapsScalar(a, b, opts)
		case map[int16]int64:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int16]float32:
			return compareMapsScalar(a, b, opts)
		case map[int16]float64:
			return compareMapsScalar(a, b, opts)
		case map[int16]bool:
			return compareMapsScalar(a, b, opts)
		}

	// int32 key
	case map[int32]string:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32][]byte:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]int:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]int8:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]int16:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]int32:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]int64:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]uint:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]uint8:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]uint16:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]uint32:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]uint64:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]float32:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]float64:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int32]bool:
		switch b := b.(type) {
		case map[int32]string:
			return compareMapsScalar(a, b, opts)
		case map[int32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int32]int:
			return compareMapsScalar(a, b, opts)
		case map[int32]int8:
			return compareMapsScalar(a, b, opts)
		case map[int32]int16:
			return compareMapsScalar(a, b, opts)
		case map[int32]int32:
			return compareMapsScalar(a, b, opts)
		case map[int32]int64:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int32]float32:
			return compareMapsScalar(a, b, opts)
		case map[int32]float64:
			return compareMapsScalar(a, b, opts)
		case map[int32]bool:
			return compareMapsScalar(a, b, opts)
		}

	// int64 key
	case map[int64]string:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64][]byte:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]int:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]int8:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]int16:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]int32:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]int64:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]uint:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]uint8:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]uint16:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]uint32:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]uint64:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]float32:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]float64:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[int64]bool:
		switch b := b.(type) {
		case map[int64]string:
			return compareMapsScalar(a, b, opts)
		case map[int64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[int64]int:
			return compareMapsScalar(a, b, opts)
		case map[int64]int8:
			return compareMapsScalar(a, b, opts)
		case map[int64]int16:
			return compareMapsScalar(a, b, opts)
		case map[int64]int32:
			return compareMapsScalar(a, b, opts)
		case map[int64]int64:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[int64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[int64]float32:
			return compareMapsScalar(a, b, opts)
		case map[int64]float64:
			return compareMapsScalar(a, b, opts)
		case map[int64]bool:
			return compareMapsScalar(a, b, opts)
		}

	// uint key
	case map[uint]string:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint][]byte:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]int:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]int8:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]int16:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]int32:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]int64:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]uint:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]uint8:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]uint16:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]uint32:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]uint64:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]float32:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]float64:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint]bool:
		switch b := b.(type) {
		case map[uint]string:
			return compareMapsScalar(a, b, opts)
		case map[uint][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint]int:
			return compareMapsScalar(a, b, opts)
		case map[uint]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint]bool:
			return compareMapsScalar(a, b, opts)
		}

	// uint8 key
	case map[uint8]string:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8][]byte:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]int:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]int8:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]int16:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]int32:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]int64:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]uint:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]uint8:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]uint16:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]uint32:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]uint64:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]float32:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]float64:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint8]bool:
		switch b := b.(type) {
		case map[uint8]string:
			return compareMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint8]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint8]bool:
			return compareMapsScalar(a, b, opts)
		}

	// uint16 key
	case map[uint16]string:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16][]byte:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]int:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]int8:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]int16:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]int32:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]int64:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]uint:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]uint8:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]uint16:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]uint32:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]uint64:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]float32:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]float64:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint16]bool:
		switch b := b.(type) {
		case map[uint16]string:
			return compareMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint16]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint16]bool:
			return compareMapsScalar(a, b, opts)
		}

	// uint32 key
	case map[uint32]string:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32][]byte:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]int:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]int8:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]int16:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]int32:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]int64:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]uint:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]uint8:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]uint16:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]uint32:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]uint64:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]float32:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]float64:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint32]bool:
		switch b := b.(type) {
		case map[uint32]string:
			return compareMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint32]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint32]bool:
			return compareMapsScalar(a, b, opts)
		}

	// uint64 key
	case map[uint64]string:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64][]byte:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]int:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]int8:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]int16:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]int32:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]int64:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]uint:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]uint8:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]uint16:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]uint32:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]uint64:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]float32:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]float64:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[uint64]bool:
		switch b := b.(type) {
		case map[uint64]string:
			return compareMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]int64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float32:
			return compareMapsScalar(a, b, opts)
		case map[uint64]float64:
			return compareMapsScalar(a, b, opts)
		case map[uint64]bool:
			return compareMapsScalar(a, b, opts)
		}

	// float32 key
	case map[float32]string:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32][]byte:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]int:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]int8:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]int16:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]int32:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]int64:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]uint:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]uint8:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]uint16:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]uint32:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]uint64:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]float32:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]float64:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float32]bool:
		switch b := b.(type) {
		case map[float32]string:
			return compareMapsScalar(a, b, opts)
		case map[float32][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float32]int:
			return compareMapsScalar(a, b, opts)
		case map[float32]int8:
			return compareMapsScalar(a, b, opts)
		case map[float32]int16:
			return compareMapsScalar(a, b, opts)
		case map[float32]int32:
			return compareMapsScalar(a, b, opts)
		case map[float32]int64:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float32]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float32]float32:
			return compareMapsScalar(a, b, opts)
		case map[float32]float64:
			return compareMapsScalar(a, b, opts)
		case map[float32]bool:
			return compareMapsScalar(a, b, opts)
		}

	// float64 key
	case map[float64]string:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64][]byte:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]int:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]int8:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]int16:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]int32:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]int64:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]uint:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]uint8:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]uint16:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]uint32:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]uint64:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]float32:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]float64:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	case map[float64]bool:
		switch b := b.(type) {
		case map[float64]string:
			return compareMapsScalar(a, b, opts)
		case map[float64][]byte:
			return compareMapsScalar(a, b, opts)
		case map[float64]int:
			return compareMapsScalar(a, b, opts)
		case map[float64]int8:
			return compareMapsScalar(a, b, opts)
		case map[float64]int16:
			return compareMapsScalar(a, b, opts)
		case map[float64]int32:
			return compareMapsScalar(a, b, opts)
		case map[float64]int64:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint8:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint16:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint32:
			return compareMapsScalar(a, b, opts)
		case map[float64]uint64:
			return compareMapsScalar(a, b, opts)
		case map[float64]float32:
			return compareMapsScalar(a, b, opts)
		case map[float64]float64:
			return compareMapsScalar(a, b, opts)
		case map[float64]bool:
			return compareMapsScalar(a, b, opts)
		}
	}
	return 0
}

func compareMapsScalar[K gocmp.Ordered, VA any, VB any](
	a map[K]VA,
	b map[K]VB,
	opts Options,
) int {
	akeys := lo.Keys(a)
	bkeys := lo.Keys(b)

	if len(akeys) < len(bkeys) {
		return -1
	} else if len(akeys) > len(bkeys) {
		return 1
	}

	slices.Sort(akeys)
	slices.Sort(bkeys)

	kcmp := slices.Compare(akeys, bkeys)
	if kcmp != 0 {
		return kcmp
	}

	for _, ak := range akeys {
		av := a[ak]
		bv := b[ak]
		vcmp := compareAny(av, bv, opts)
		if vcmp != 0 {
			return vcmp
		}
	}
	return 0
}

func equalMaps(a any, b any, opts Options) bool {
	switch a := a.(type) {
	// string key
	case map[string]string:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalarNoCast(a, b)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string][]byte:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]int:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]int8:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]int16:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]int32:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]int64:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]uint:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]uint8:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]uint16:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]uint32:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]uint64:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]float32:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]float64:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[string]bool:
		switch b := b.(type) {
		case map[string]string:
			return equalMapsScalar(a, b, opts)
		case map[string][]byte:
			return equalMapsScalar(a, b, opts)
		case map[string]int:
			return equalMapsScalar(a, b, opts)
		case map[string]int8:
			return equalMapsScalar(a, b, opts)
		case map[string]int16:
			return equalMapsScalar(a, b, opts)
		case map[string]int32:
			return equalMapsScalar(a, b, opts)
		case map[string]int64:
			return equalMapsScalar(a, b, opts)
		case map[string]uint:
			return equalMapsScalar(a, b, opts)
		case map[string]uint8:
			return equalMapsScalar(a, b, opts)
		case map[string]uint16:
			return equalMapsScalar(a, b, opts)
		case map[string]uint32:
			return equalMapsScalar(a, b, opts)
		case map[string]uint64:
			return equalMapsScalar(a, b, opts)
		case map[string]float32:
			return equalMapsScalar(a, b, opts)
		case map[string]float64:
			return equalMapsScalar(a, b, opts)
		case map[string]bool:
			return equalMapsScalar(a, b, opts)
		}

	// int key
	case map[int]string:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int][]byte:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]int:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]int8:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]int16:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]int32:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]int64:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]uint:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]uint8:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]uint16:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]uint32:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]uint64:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]float32:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]float64:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int]bool:
		switch b := b.(type) {
		case map[int]string:
			return equalMapsScalar(a, b, opts)
		case map[int][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int]int:
			return equalMapsScalar(a, b, opts)
		case map[int]int8:
			return equalMapsScalar(a, b, opts)
		case map[int]int16:
			return equalMapsScalar(a, b, opts)
		case map[int]int32:
			return equalMapsScalar(a, b, opts)
		case map[int]int64:
			return equalMapsScalar(a, b, opts)
		case map[int]uint:
			return equalMapsScalar(a, b, opts)
		case map[int]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int]float32:
			return equalMapsScalar(a, b, opts)
		case map[int]float64:
			return equalMapsScalar(a, b, opts)
		case map[int]bool:
			return equalMapsScalar(a, b, opts)
		}

	// int8 key
	case map[int8]string:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8][]byte:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]int:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]int8:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]int16:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]int32:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]int64:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]uint:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]uint8:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]uint16:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]uint32:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]uint64:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]float32:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]float64:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int8]bool:
		switch b := b.(type) {
		case map[int8]string:
			return equalMapsScalar(a, b, opts)
		case map[int8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int8]int:
			return equalMapsScalar(a, b, opts)
		case map[int8]int8:
			return equalMapsScalar(a, b, opts)
		case map[int8]int16:
			return equalMapsScalar(a, b, opts)
		case map[int8]int32:
			return equalMapsScalar(a, b, opts)
		case map[int8]int64:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int8]float32:
			return equalMapsScalar(a, b, opts)
		case map[int8]float64:
			return equalMapsScalar(a, b, opts)
		case map[int8]bool:
			return equalMapsScalar(a, b, opts)
		}

	// int16 key
	case map[int16]string:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16][]byte:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]int:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]int8:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]int16:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]int32:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]int64:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]uint:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]uint8:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]uint16:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]uint32:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]uint64:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]float32:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]float64:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int16]bool:
		switch b := b.(type) {
		case map[int16]string:
			return equalMapsScalar(a, b, opts)
		case map[int16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int16]int:
			return equalMapsScalar(a, b, opts)
		case map[int16]int8:
			return equalMapsScalar(a, b, opts)
		case map[int16]int16:
			return equalMapsScalar(a, b, opts)
		case map[int16]int32:
			return equalMapsScalar(a, b, opts)
		case map[int16]int64:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int16]float32:
			return equalMapsScalar(a, b, opts)
		case map[int16]float64:
			return equalMapsScalar(a, b, opts)
		case map[int16]bool:
			return equalMapsScalar(a, b, opts)
		}

	// int32 key
	case map[int32]string:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32][]byte:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]int:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]int8:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]int16:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]int32:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]int64:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]uint:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]uint8:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]uint16:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]uint32:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]uint64:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]float32:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]float64:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int32]bool:
		switch b := b.(type) {
		case map[int32]string:
			return equalMapsScalar(a, b, opts)
		case map[int32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int32]int:
			return equalMapsScalar(a, b, opts)
		case map[int32]int8:
			return equalMapsScalar(a, b, opts)
		case map[int32]int16:
			return equalMapsScalar(a, b, opts)
		case map[int32]int32:
			return equalMapsScalar(a, b, opts)
		case map[int32]int64:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int32]float32:
			return equalMapsScalar(a, b, opts)
		case map[int32]float64:
			return equalMapsScalar(a, b, opts)
		case map[int32]bool:
			return equalMapsScalar(a, b, opts)
		}

	// int64 key
	case map[int64]string:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64][]byte:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]int:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]int8:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]int16:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]int32:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]int64:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]uint:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]uint8:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]uint16:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]uint32:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]uint64:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]float32:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]float64:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[int64]bool:
		switch b := b.(type) {
		case map[int64]string:
			return equalMapsScalar(a, b, opts)
		case map[int64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[int64]int:
			return equalMapsScalar(a, b, opts)
		case map[int64]int8:
			return equalMapsScalar(a, b, opts)
		case map[int64]int16:
			return equalMapsScalar(a, b, opts)
		case map[int64]int32:
			return equalMapsScalar(a, b, opts)
		case map[int64]int64:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[int64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[int64]float32:
			return equalMapsScalar(a, b, opts)
		case map[int64]float64:
			return equalMapsScalar(a, b, opts)
		case map[int64]bool:
			return equalMapsScalar(a, b, opts)
		}

	// uint key
	case map[uint]string:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint][]byte:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]int:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]int8:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]int16:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]int32:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]int64:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]uint:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]uint8:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]uint16:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]uint32:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]uint64:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]float32:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]float64:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint]bool:
		switch b := b.(type) {
		case map[uint]string:
			return equalMapsScalar(a, b, opts)
		case map[uint][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint]int:
			return equalMapsScalar(a, b, opts)
		case map[uint]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint]bool:
			return equalMapsScalar(a, b, opts)
		}

	// uint8 key
	case map[uint8]string:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8][]byte:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]int:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]int8:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]int16:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]int32:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]int64:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]uint:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]uint8:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]uint16:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]uint32:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]uint64:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]float32:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]float64:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint8]bool:
		switch b := b.(type) {
		case map[uint8]string:
			return equalMapsScalar(a, b, opts)
		case map[uint8][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint8]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint8]bool:
			return equalMapsScalar(a, b, opts)
		}

	// uint16 key
	case map[uint16]string:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16][]byte:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]int:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]int8:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]int16:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]int32:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]int64:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]uint:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]uint8:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]uint16:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]uint32:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]uint64:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]float32:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]float64:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint16]bool:
		switch b := b.(type) {
		case map[uint16]string:
			return equalMapsScalar(a, b, opts)
		case map[uint16][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint16]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint16]bool:
			return equalMapsScalar(a, b, opts)
		}

	// uint32 key
	case map[uint32]string:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32][]byte:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]int:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]int8:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]int16:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]int32:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]int64:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]uint:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]uint8:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]uint16:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]uint32:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]uint64:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]float32:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]float64:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint32]bool:
		switch b := b.(type) {
		case map[uint32]string:
			return equalMapsScalar(a, b, opts)
		case map[uint32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint32]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint32]bool:
			return equalMapsScalar(a, b, opts)
		}

	// uint64 key
	case map[uint64]string:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64][]byte:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]int:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]int8:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]int16:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]int32:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]int64:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]uint:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]uint8:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]uint16:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]uint32:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]uint64:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]float32:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]float64:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[uint64]bool:
		switch b := b.(type) {
		case map[uint64]string:
			return equalMapsScalar(a, b, opts)
		case map[uint64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]int64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float32:
			return equalMapsScalar(a, b, opts)
		case map[uint64]float64:
			return equalMapsScalar(a, b, opts)
		case map[uint64]bool:
			return equalMapsScalar(a, b, opts)
		}

	// float32 key
	case map[float32]string:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32][]byte:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]int:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]int8:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]int16:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]int32:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]int64:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]uint:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]uint8:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]uint16:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]uint32:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]uint64:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]float32:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]float64:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float32]bool:
		switch b := b.(type) {
		case map[float32]string:
			return equalMapsScalar(a, b, opts)
		case map[float32][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float32]int:
			return equalMapsScalar(a, b, opts)
		case map[float32]int8:
			return equalMapsScalar(a, b, opts)
		case map[float32]int16:
			return equalMapsScalar(a, b, opts)
		case map[float32]int32:
			return equalMapsScalar(a, b, opts)
		case map[float32]int64:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float32]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float32]float32:
			return equalMapsScalar(a, b, opts)
		case map[float32]float64:
			return equalMapsScalar(a, b, opts)
		case map[float32]bool:
			return equalMapsScalar(a, b, opts)
		}

	// float64 key
	case map[float64]string:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64][]byte:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]int:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]int8:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]int16:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]int32:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]int64:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]uint:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]uint8:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]uint16:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]uint32:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]uint64:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]float32:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]float64:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	case map[float64]bool:
		switch b := b.(type) {
		case map[float64]string:
			return equalMapsScalar(a, b, opts)
		case map[float64][]byte:
			return equalMapsScalar(a, b, opts)
		case map[float64]int:
			return equalMapsScalar(a, b, opts)
		case map[float64]int8:
			return equalMapsScalar(a, b, opts)
		case map[float64]int16:
			return equalMapsScalar(a, b, opts)
		case map[float64]int32:
			return equalMapsScalar(a, b, opts)
		case map[float64]int64:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint8:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint16:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint32:
			return equalMapsScalar(a, b, opts)
		case map[float64]uint64:
			return equalMapsScalar(a, b, opts)
		case map[float64]float32:
			return equalMapsScalar(a, b, opts)
		case map[float64]float64:
			return equalMapsScalar(a, b, opts)
		case map[float64]bool:
			return equalMapsScalar(a, b, opts)
		}
	}
	return false
}

func equalMapsScalarNoCast[K comparable, V comparable](
	a map[K]V,
	b map[K]V,
) bool {
	return maps.Equal(a, b)
}

func equalMapsScalar[K gocmp.Ordered, VA any, VB any](
	a map[K]VA,
	b map[K]VB,
	opts Options,
) bool {
	akeys := lo.Keys(a)
	bkeys := lo.Keys(b)

	if len(akeys) != len(bkeys) {
		return false
	}

	slices.Sort(akeys)
	slices.Sort(bkeys)

	if !slices.Equal(akeys, bkeys) {
		return false
	}

	for _, ak := range akeys {
		av := a[ak]
		bv := b[ak]
		if !equalAny(av, bv, opts) {
			return false
		}
	}
	return true
}
