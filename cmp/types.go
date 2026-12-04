package cmp

import "reflect"

// TypeComparable returns true if the type of the supplied subject is a
// comparable thing -- i.e. it is not a channel, func, etc.
func TypeComparable(subject any) bool {
	if subject == nil {
		return true
	}
	k := reflect.TypeOf(subject).Kind()
	return !(k == reflect.Chan || k == reflect.Func)
}

// comparableTypes returns true if the two [reflect.Type] subjects can be
// compared given the supplied options.
func comparableTypes(a reflect.Type, b reflect.Type, opts Options) bool {
	switch {
	case opts.NoCast:
		return comparableTypesNoCast(a, b)
	case opts.NoConvert:
		return comparableTypesNoConvert(a, b)
	default:
		return comparableTypesConvert(a, b)
	}
}

func comparableTypesNoCast(a reflect.Type, b reflect.Type) bool {
	if a == nil || b == nil {
		return false
	}
	ak := a.Kind()
	bk := b.Kind()
	switch ak {
	case
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64, reflect.Bool:
		return ak == bk
	case reflect.String:
		if bk == reflect.String {
			return true
		} else if bk == reflect.Slice {
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.Slice:
		if bk == reflect.Slice {
			return comparableTypesNoCast(a.Elem(), b.Elem())
		} else if a.Elem().Kind() == reflect.Uint8 {
			return bk == reflect.String
		}
	}
	return false
}

func comparableTypesNoConvert(a reflect.Type, b reflect.Type) bool {
	if a == nil || b == nil {
		return false
	}
	ak := a.Kind()
	bk := b.Kind()
	switch ak {
	case
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		switch bk {
		case
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return true
		}
	case
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		switch bk {
		case
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return true
		}
	case reflect.Float32, reflect.Float64:
		switch bk {
		case reflect.Float32, reflect.Float64:
			return true
		}
	case reflect.Bool:
		return bk == reflect.Bool
	case reflect.String:
		if bk == reflect.String {
			return true
		} else if bk == reflect.Slice {
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.Slice:
		if bk == reflect.Slice {
			return comparableTypesNoConvert(a.Elem(), b.Elem())
		} else if a.Elem().Kind() == reflect.Uint8 {
			return bk == reflect.String
		}
	}
	return false
}

func comparableTypesConvert(a reflect.Type, b reflect.Type) bool {
	if a == nil || b == nil {
		return false
	}
	ak := a.Kind()
	bk := b.Kind()
	switch ak {
	case
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		switch bk {
		case
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64, reflect.Bool, reflect.String:
			return true
		case reflect.Slice:
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.Float32, reflect.Float64:
		switch bk {
		case
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64, reflect.String:
			return true
		case reflect.Slice:
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.Bool:
		switch bk {
		case
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Bool, reflect.String:
			return true
		case reflect.Slice:
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.String:
		switch bk {
		case
			reflect.String,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64,
			reflect.Bool:
			return true
		case reflect.Slice:
			return b.Elem().Kind() == reflect.Uint8
		}
	case reflect.Slice:
		switch bk {
		case
			reflect.String,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64,
			reflect.Bool:
			return a.Elem().Kind() == reflect.Uint8
		case reflect.Slice:
			return comparableTypesConvert(a.Elem(), b.Elem())
		}
	}
	return false
}
