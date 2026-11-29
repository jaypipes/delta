package types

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
