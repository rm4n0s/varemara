package types

// assignment checks that x can be assigned to a variable of type T, and
// gives an untyped x its type. context says where, for the message:
// "variable declaration", "assignment", "argument". When T is nil the
// value is assigned to "_".
func (check *Checker) assignment(x *operand, T Type, context string) {
	check.singleValue(x)
	switch x.mode {
	case invalid:
		return
	case constant_, variable, value, nilvalue:
		// fine
	default:
		check.errorf(x.Pos(), "cannot assign %s to %s in %s", x, T, context)
		x.mode = invalid
		return
	}

	if isUntyped(x.typ) {
		target := T
		// A constant that goes into an interface or into "_" takes its
		// default type.
		if T == nil || isInterface(T) {
			if T == nil && x.isNil() {
				check.errorf(x.Pos(), "use of untyped nil in %s", context)
				x.mode = invalid
				return
			}
			target = Default(x.typ)
		}
		newType, val, code := check.implicitTypeAndValue(x, target)
		if code != convOK {
			msg := check.sprintf("cannot use %s as %s value in %s", x, target, context)
			switch code {
			case convTruncated:
				msg += " (truncated)"
			case convOverflow:
				msg += " (overflows)"
			}
			check.errorf(x.Pos(), "%s", msg)
			x.mode = invalid
			return
		}
		if val != nil {
			x.val = val
			check.updateExprVal(x.expr, val)
		}
		if newType != x.typ {
			x.typ = newType
			check.updateExprType(x.expr, newType, false)
		}
	}

	if T == nil {
		return
	}

	if ok, cause := check.assignableTo(x, T); !ok {
		if cause != "" {
			check.errorf(x.Pos(), "cannot use %s as %s value in %s: %s", x, T, context, cause)
		} else {
			check.errorf(x.Pos(), "cannot use %s as %s value in %s", x, T, context)
		}
		x.mode = invalid
		return
	}

	// The value has its final type now.
	if isUntyped(x.typ) {
		final := T
		if x.isNil() {
			final = Typ[UntypedNil]
		} else if isInterface(T) {
			final = Default(x.typ)
		}
		check.updateExprType(x.expr, final, true)
	}
}

// assignableTo reports whether x can be assigned to a variable of type T
// (the rules of Go's specification), and may say why not.
func (check *Checker) assignableTo(x *operand, T Type) (bool, string) {
	if x.mode == invalid || !isValid(T) {
		return true, "" // a mistake that was reported
	}

	V := x.typ
	if Identical(V, T) {
		return true, ""
	}

	Vu := V.Underlying()
	Tu := T.Underlying()

	// An untyped value: a constant that the type can hold, the result of
	// a comparison for a boolean type, nil for a type that has nil.
	if isUntyped(Vu) {
		if x.isNil() {
			return hasNil(T), ""
		}
		newType, _, code := check.implicitTypeAndValue(x, T)
		return code == convOK && newType != nil, ""
	}

	// The same underlying type, and one of the two types has no name.
	if Identical(Vu, Tu) && (!isNamed(V) || !isNamed(T)) {
		return true, ""
	}

	// Every value can be assigned to the interface without methods. A
	// value whose type has the methods of another interface: step 4.2.
	if t, ok := Tu.(*Interface); ok {
		if t.Empty() {
			return true, ""
		}
		return false, "the methods of an interface are checked from step 4.2 on"
	}
	return false, ""
}
