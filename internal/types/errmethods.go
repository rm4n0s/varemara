package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// What an error holds (SPEC §9.3). Its tag and its message are read like
// fields; the rest is asked with what looks like a method and is a call
// of the runtime: a value of the metadata by its key, the keys, the
// route, whether the route has another, the trace, a copy, and whether
// the error is whole. The error as JSON (SPEC §9.8) is a method of the
// same kind, whose text the package internal/errjson writes. None of them
// is a value: each can only be called.

// errorMethods has the builtin of each method of an error.
var errorMethods = map[string]builtinID{
	"Int": builtinErrInt, "Float": builtinErrFloat, "Bool": builtinErrBool, "String": builtinErrString,
	"TagOf": builtinErrTagOf, "Keys": builtinErrKeys, "Clone": builtinErrClone, "Route": builtinErrRoute,
	"HasRoute": builtinErrHasRoute, "Trace": builtinErrTrace, "Full": builtinErrFull,
	"Json": builtinErrJSON,
}

// errorMember checks "x.sel" for an error x, and reports whether sel is
// something that an error has.
func (check *Checker) errorMember(x *operand, sel string) bool {
	switch sel {
	case "Tag":
		x.mode = value
		x.typ = Typ[Tag]
		return true
	case "Message":
		x.mode = value
		x.typ = Typ[String]
		return true
	}
	id, ok := errorMethods[sel]
	if !ok {
		return false
	}
	x.mode = builtin
	x.id = id
	return true
}

// errorMethod checks the call e of the method id of an error, whose
// receiver the selector checked. x is the result.
func (check *Checker) errorMethod(x *operand, e *ast.CallExpr, id builtinID) exprKind {
	name := "the " + builtins[id].name + " of an error"
	x.mode = invalid
	x.expr = e
	check.hasCall = true

	// The arguments: how many the method takes at least and at most.
	low, high := 0, 0
	switch id {
	case builtinErrInt, builtinErrFloat, builtinErrBool, builtinErrString, builtinErrTagOf, builtinErrHasRoute:
		low, high = 1, 1
	case builtinErrClone, builtinErrRoute, builtinErrTrace, builtinErrJSON:
		high = 1 // the allocator
	}
	if !check.argCount(e, name, low, high) {
		return expression
	}

	ok := true
	if len(e.Args) == 1 {
		var arg operand
		if id != builtinErrHasRoute || !check.oneStepRoute(&arg, e.Args[0]) {
			check.expr(&arg, e.Args[0])
		}
		switch id {
		case builtinErrClone, builtinErrRoute, builtinErrTrace, builtinErrJSON:
			ok = check.allocatorArg(&arg, name)
		case builtinErrHasRoute:
			check.assignment(&arg, Typ[Route], "argument to "+name)
			ok = arg.mode != invalid
		default:
			check.assignment(&arg, Typ[String], "argument to "+name)
			ok = arg.mode != invalid
		}
	}
	if !ok {
		return expression
	}

	pair := func(t Type) Type {
		return NewTuple(NewVar(e.Pos(), check.pkg, "", t), NewVar(e.Pos(), check.pkg, "", Typ[Bool]))
	}
	x.mode = value
	switch id {
	case builtinErrInt:
		x.typ = pair(Typ[Int64])
	case builtinErrFloat:
		x.typ = pair(Typ[Float64])
	case builtinErrBool:
		x.typ = pair(Typ[Bool])
	case builtinErrString:
		x.typ = pair(Typ[String])
	case builtinErrTagOf:
		x.typ = pair(Typ[Tag])
	case builtinErrKeys:
		x.typ = NewSlice(Typ[String])
	case builtinErrClone:
		x.typ = Typ[Error]
	case builtinErrRoute:
		x.typ = Typ[Route]
	case builtinErrTrace:
		x.typ = Typ[String]
	case builtinErrHasRoute, builtinErrFull:
		x.typ = Typ[Bool]
	case builtinErrJSON:
		x.typ = NewSlice(byteType)
		if !check.info.WritesErrorJSON.IsValid() {
			check.info.WritesErrorJSON = e.Pos()
		}
	}
	return expression
}
