package types

import "reflect"

// IsByteArray returns true if the supplied subject is a `[]byte` or a type
// definition over `[]byte`
func IsByteArray(subject any) bool {
	if subject == nil {
		return false
	}
	if IsPrimitiveByteArray(subject) {
		return true
	}
	return IsByteArrayTypeDef(subject)
}

// IsByteArrayTypeDef returns true if the supplied subject is a type
// definition over `[]byte`.
//
// Note that Both `string` and `MyByteArrayType` are scalars.  However, `string`
// is not a slice, but `MyByteArrayType` *is* a slice.
func IsByteArrayTypeDef(subject any) bool {
	switch {
	case subject == nil:
		return false
	case !IsSlice(subject) || !IsTypeDef(subject):
		return false
	default:
		ek := reflect.TypeOf(subject).Elem().Kind()
		return ek == reflect.Uint8
	}
}
