package ast

import "reflect"

// Clone returns a copy of the syntax tree n that shares no node with it:
// every node, every list and every token is new, at the same positions.
// The checker makes one for each set of type arguments that a generic
// function is used with (SPEC §5.3), so that what it finds out about one
// copy is kept apart from what it finds out about another.
func Clone[N Node](n N) N {
	v := reflect.ValueOf(n)
	if !v.IsValid() {
		return n
	}
	return cloneValue(v).Interface().(N)
}

// cloneValue copies what a pointer points to, the elements of a slice and
// the value in an interface, and returns every other value as it is.
func cloneValue(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		p := reflect.New(v.Type().Elem())
		p.Elem().Set(cloneValue(v.Elem()))
		return p
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		out := reflect.New(v.Type()).Elem()
		out.Set(cloneValue(v.Elem()))
		return out
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(cloneValue(v.Index(i)))
		}
		return out
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		out.Set(v) // the fields that are not exported, as they are
		for i := 0; i < v.NumField(); i++ {
			if f := out.Field(i); f.CanSet() {
				f.Set(cloneValue(v.Field(i)))
			}
		}
		return out
	}
	return v
}
