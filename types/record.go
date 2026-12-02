package types

import (
	"reflect"
)

// IsRecord returns true if the supplied subject is a record type or a type
// definition over a record type.
func IsRecord(subject any) bool {
	switch {
	case subject == nil:
		return false
	case IsSlice(subject):
		return false
	default:
		t := reflect.TypeOf(subject)
		k := t.Kind()
		switch k {
		case reflect.Struct, reflect.Map:
			return true
		default:
			return false
		}
	}
}

// IsMap returns true if the supplied subject is a map of something.
func IsMap(subject any) bool {
	if subject == nil {
		return false
	}
	return reflect.TypeOf(subject).Kind() == reflect.Map
}

// IsMapStringAny returns true if the supplied subject is a map of string to
// any.
func IsMapStringAny(subject any) bool {
	switch subject.(type) {
	case map[string]any:
		return true
	default:
		if IsTypeDef(subject) {
			return IsMapStringAny(ResolveTypeDef(subject))
		}
		return false
	}
}

// IsMapStringString returns true if the supplied subject is a map of string to
// string.
func IsMapStringString(subject any) bool {
	switch subject.(type) {
	case map[string]string:
		return true
	default:
		if IsTypeDef(subject) {
			return IsMapStringString(ResolveTypeDef(subject))
		}
		return false
	}
}

// MapKeyType returns the [reflect.Type] of the supplied map's keys.
func MapKeyType(subject any) reflect.Type {
	if !IsMap(subject) {
		return nil
	}
	return reflect.TypeOf(reflect.TypeOf(subject).Key())
}

// MapValueType returns the [reflect.Type] of the supplied map's values.
func MapValueType(subject any) reflect.Type {
	if !IsMap(subject) {
		return nil
	}
	return reflect.TypeOf(reflect.TypeOf(subject).Elem())
}
