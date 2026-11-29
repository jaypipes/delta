package types

// IsBool returns true if the supplied subject is the built-in Go bool type or
// a type definition over the built-in Go bool type.
func IsBool(subject any) bool {
	if IsPrimitiveBool(subject) {
		return true
	}
	if !IsTypeDef(subject) {
		return false
	}
	resolved := ResolveTypeDef(subject)
	return IsPrimitiveBool(resolved)
}
