package types

import "reflect"

// IsInteger returns true if the supplied subject is one of the built-in Go
// integer types or a type definition over a built-in Go integer type.
func IsInteger(subject any) bool {
	if IsPrimitiveInteger(subject) {
		return true
	}
	if !IsTypeDef(subject) {
		return false
	}
	resolved := ResolveTypeDef(subject)
	return IsPrimitiveInteger(resolved)
}

// IsIntegerType returns true if the supplied [reflect.Type] is an integer
// type.
func IsIntegerType(subject reflect.Type) bool {
	if subject == nil {
		return false
	}
	switch subject.Kind() {
	case
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	default:
		return false
	}
}

// IsSignedInteger returns true if the supplied subject is one of the built-in
// signed Go integer types or a type definition over a built-in signed Go
// integer type.
func IsSignedInteger(subject any) bool {
	if IsPrimitiveSignedInteger(subject) {
		return true
	}
	if !IsTypeDef(subject) {
		return false
	}
	resolved := ResolveTypeDef(subject)
	return IsPrimitiveSignedInteger(resolved)
}
