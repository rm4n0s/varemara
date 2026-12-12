package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// The context (SPEC §11.1): a value that every function gets from its
// caller without it being written. A program reads and assigns its
// fields, context.allocator and context.temp among them; the value as a
// whole cannot be named.

// RuntimePath is the import path of the package runtime, which has the
// type of the allocators of the context.
const RuntimePath = "runtime"

// CancelPath is the import path of the package cancel, which has the type
// of context.cancel (SPEC §17.3).
const CancelPath = "cancel"

// contextFields names the fields of the context for the messages.
const contextFields = "context.allocator, context.temp, context.fate and context.cancel"

// contextField checks "context.f": a field of the context, which can be
// read and assigned to. Its address cannot be taken: a function that
// assigns to a field works on a copy of the context of its own.
func (check *Checker) contextField(x *operand, e *ast.SelectorExpr) {
	x.mode = invalid
	switch e.Sel.Name {
	case "allocator", "temp":
		T := check.allocatorType(e.Pos(), ExprString(e))
		if T == nil {
			return
		}
		x.mode = variable
		x.typ = T
	case "fate":
		T := check.fateType(e.Pos())
		if T == nil {
			return
		}
		x.mode = variable
		x.typ = T
	case "cancel":
		T := check.libraryPointer(e.Pos(), "context.cancel", CancelPath, "Token")
		if T == nil {
			return
		}
		x.mode = variable
		x.typ = T
	default:
		check.errorf(e.Sel.Pos(), "context has no field %s: its fields are %s (SPEC §11.1)", e.Sel.Name, contextFields)
	}
}

// allocatorType returns the type of context.allocator and context.temp:
// the interface Allocator of the package runtime, which a program knows
// as mem.Allocator. It returns nil, after a diagnostic at pos that names
// what needs the type, for a package that was checked without the
// runtime.
func (check *Checker) allocatorType(pos source.Pos, what string) Type {
	pkg := check.conf.Runtime
	if check.pkg.path == RuntimePath {
		pkg = check.pkg
	}
	var obj *TypeName
	if pkg != nil {
		obj, _ = pkg.scope.Lookup("Allocator").(*TypeName)
	}
	if obj == nil {
		check.errorf(pos, "%s needs the package runtime, which this package is checked without", what)
		return nil
	}
	if obj.typ == nil || obj.color() != black {
		check.objDecl(obj) // the runtime itself, before the type is resolved
	}
	if obj.typ == nil || !isValid(obj.typ) {
		return nil
	}
	check.addDeclDep(obj)
	return obj.typ
}

// libraryPointer returns the type of a field of the context that is a
// pointer to the type with the name given of a package of the standard
// library: *destiny.Tree and *cancel.Token. It returns nil, after a
// diagnostic at pos that names what needs the type, for a package that was
// checked without that package.
func (check *Checker) libraryPointer(pos source.Pos, what, path, name string) Type {
	pkg := check.conf.Imports[path]
	if check.pkg.path == path {
		pkg = check.pkg
	}
	var obj *TypeName
	if pkg != nil {
		obj, _ = pkg.scope.Lookup(name).(*TypeName)
	}
	if obj == nil {
		check.errorf(pos, "%s needs the package %s of the standard library, which this package is checked without", what, path)
		return nil
	}
	if obj.typ == nil || obj.color() != black {
		check.objDecl(obj) // the package itself, before the type is resolved
	}
	if obj.typ == nil || !isValid(obj.typ) {
		return nil
	}
	check.addDeclDep(obj)
	return &Pointer{base: obj.typ}
}

// isContextField reports whether e is "context.f".
func isContextField(e ast.Expr) bool {
	sel, ok := unparenExpr(e).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	_, ok = sel.X.(*ast.ContextExpr)
	return ok
}
