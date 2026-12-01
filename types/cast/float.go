package cast

// ToFloat64 takes an interface and returns the underlying value as a float64
// along with a bool indicating whether the type cast conversion was
// safe/possible.
//
// If the supplied interface is not an Integer or Float type, returns
// float64(0).
func ToFloat64(v any) (float64, bool) {
	switch v := v.(type) {
	case float64:
		return v, true
	case uint64:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint:
		return float64(v), true
	case int64:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int:
		return float64(v), true
	case float32:
		return float64(v), true
	}
	return 0, false
}

// ToSliceFloat64 takes an interface and returns the underlying value as a
// []uint64 along with a bool indicating whether the type cast was
// safe/possible.
func ToSliceFloat64(subject any) ([]float64, bool) {
	switch subject := subject.(type) {
	case []float64:
		return subject, true
	case []float32:
		out := make([]float64, len(subject))
		for x, el := range subject {
			// Float types never error when type casting to float64 or int64.
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []int:
		out := make([]float64, len(subject))
		for x, el := range subject {
			// Integer types never error when type casting to int64 or float64.
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []int8:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []int16:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []int32:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []int64:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []uint:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []uint8:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []uint16:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []uint32:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	case []uint64:
		out := make([]float64, len(subject))
		for x, el := range subject {
			i, _ := ToFloat64(el)
			out[x] = i
		}
		return out, true
	default:
		return nil, false
	}
}
