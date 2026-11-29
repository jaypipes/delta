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
