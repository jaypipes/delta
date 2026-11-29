package types

// IsPrimitive returns true if the supplied subject is one of the
// built-in primitive types:
//
// - `int`, `int8`, `int16`, `int32`, `int64`
// - `uint`, `uint8`, `uint16`, `uint32`, `uint64`
// - `string`
// - `float32`, `float64`
// - `bool
//
// Note `nil` is not the same as an interface that references a nil pointer.
func IsPrimitive(subject any) bool {
	switch subject.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		string,
		float32, float64,
		bool:
		return true
	default:
		return false
	}
}

// IsPrimitiveInteger returns true if the supplied subject is one of the
// built-in Go integer types of any size and sign.
func IsPrimitiveInteger(subject any) bool {
	switch subject.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}

// IsPrimitiveSignedIntger returns true if the supplied subject is one of the
// built-in signed Go integer types of any size.
func IsPrimitiveSignedInteger(subject any) bool {
	switch subject.(type) {
	case int, int8, int16, int32, int64:
		return true
	default:
		return false
	}
}

// IsPrimitiveFloat returns true if the supplied subject is one of the
// built-in Go float types of any size.
func IsPrimitiveFloat(subject any) bool {
	switch subject.(type) {
	case float32, float64:
		return true
	default:
		return false
	}
}

// IsPrimitiveString returns true if the supplied subject is a `string`
func IsPrimitiveString(subject any) bool {
	switch subject.(type) {
	case string:
		return true
	default:
		return false
	}
}

// IsPrimitiveByteArray returns true if the supplied subject is a `[]byte`
func IsPrimitiveByteArray(subject any) bool {
	switch subject.(type) {
	case []byte:
		return true
	default:
		return false
	}
}

// IsPrimitiveBool returns true if the supplied subject is a `bool`.
func IsPrimitiveBool(subject any) bool {
	switch subject.(type) {
	case bool:
		return true
	default:
		return false
	}
}
