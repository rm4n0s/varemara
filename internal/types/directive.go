package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// directive returns the directive with the name given among those above
// a declaration, or nil.
func directive(list []*ast.Directive, name string) *ast.Directive {
	for _, d := range list {
		if d.Name == name {
			return d
		}
	}
	return nil
}

// externDecl checks the declaration of obj, a function with the directive
// dir, "//vare:extern [name]": a function of C or of an assembly file
// (SPEC §14.1). It has no body, cannot fail, and takes and returns only
// numbers and pointers (SPEC P23): how C passes anything else differs
// from system to system.
func (check *Checker) externDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	name := obj.name
	// The mistakes of the directive are reported at the name of the
	// function: the line of a directive is a comment as a whole.
	at := fdecl.Name.Pos()
	switch words := strings.Fields(dir.Args); {
	case len(words) > 1:
		check.errorf(at, "//vare:extern takes one name, the name of the function in C; found %d", len(words))
	case len(words) == 1 && !isCName(words[0]):
		check.errorf(at, "//vare:extern %s: %s is not a name of C", words[0], words[0])
	case len(words) == 1:
		name = words[0]
	case !isCName(name):
		check.errorf(at, "//vare:extern needs the name of the function in C: %s is not a name of C", name)
	}
	obj.extern = name

	if fdecl.Recv != nil {
		check.errorf(fdecl.Name.Pos(), "the method %s cannot have //vare:extern: a function of C is no method", obj.name)
	}
	if fdecl.Body != nil {
		check.errorf(fdecl.Name.Pos(), "the function %s has //vare:extern and a body: a function of C or of assembly is written there, not here", obj.name)
	}
	if sig.cant {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s cannot fail: the function that calls it turns what C reports into fail (SPEC §14.1)", obj.name)
	}
	if len(sig.grows) > 0 {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s cannot grow an outcome", obj.name)
	}
	if sig.variadic {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s has a ... parameter: a C function with a variable number of arguments cannot be called (SPEC §14.1)", obj.name)
	}
	if sig.defaults > 0 {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s has a parameter with a default value", obj.name)
	}
	if sig.results.Len() > 1 {
		check.errorf(sig.results.vars[1].pos, "the //vare:extern function %s has %d results: a function of C returns one value", obj.name, sig.results.Len())
	}

	for i, list := range []*Tuple{sig.params, sig.results} {
		what := "parameter"
		if i == 1 {
			what = "result"
		}
		if list == nil {
			continue
		}
		for _, v := range list.vars {
			if sig.variadic && i == 0 && v == list.vars[len(list.vars)-1] {
				continue // reported above
			}
			switch {
			case !isValid(v.typ) || isCValue(v.typ):
				// fine, or reported
			case isStruct(v.typ):
				check.errorf(v.pos, "a %s of the //vare:extern function %s has the struct type %s: a struct is given to C by a pointer to it (SPEC P23)", what, obj.name, v.typ)
			case isFunc(v.typ):
				check.errorf(v.pos, "a %s of the //vare:extern function %s has the type %s: a function of C cannot call one of the program, which needs //vare:export (it is not there yet, step 17.2)", what, obj.name, v.typ)
			default:
				check.errorf(v.pos, "a %s of the //vare:extern function %s has the type %s: a function of C takes and returns only numbers and pointers (SPEC P23)", what, obj.name, v.typ)
			}
		}
	}
}

// callerDecl checks the declaration of obj, a function or a method with
// the directive dir, "//vare:caller" (SPEC §4.5): a function with a body
// of its own, which every call by its name tells where the call stands.
func (check *Checker) callerDecl(obj *Func, fdecl *ast.FuncDecl, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	if strings.TrimSpace(dir.Args) != "" {
		check.errorf(at, "//vare:caller takes no argument (found %q)", dir.Args)
	}
	switch {
	case obj.extern != "":
		check.errorf(at, "the function %s has //vare:caller and no body: a function of C is not told where its call stands", obj.name)
	case fdecl.Body != nil:
		obj.caller = true
	}
}

// isCValue reports whether a value of type t can be passed to a function
// of C and returned by one (SPEC P23): a number or a pointer.
func isCValue(t Type) bool {
	switch u := t.Underlying().(type) {
	case *Basic:
		return u.info&IsNumeric != 0 && u.info&IsUntyped == 0 || u.kind == UnsafePointer
	case *Pointer:
		return true
	}
	return false
}

func isStruct(t Type) bool {
	_, ok := t.Underlying().(*Struct)
	return ok
}

func isFunc(t Type) bool {
	_, ok := t.Underlying().(*Signature)
	return ok
}

// isCName reports whether s is an identifier of C.
func isCName(s string) bool {
	for i, r := range s {
		switch {
		case r == '_', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return s != ""
}

// packageDirectives looks at the directives above the package clauses of
// the files. "//vare:nostep" (SPEC §4.5, P30) makes every function of the
// package no step of a route: it is for the packages of the standard
// library that stand between a program and its own functions, thread and
// sync, and for no other package.
func (check *Checker) packageDirectives() {
	for _, f := range check.files {
		dir := directive(f.Directives, "nostep")
		if dir == nil {
			continue
		}
		switch {
		case !check.conf.Std:
			check.errorf(dir.Pos(), "//vare:nostep is for the packages of the standard library: every function of a program is a step of its routes (SPEC §4.5)")
		case dir.Args != "":
			check.errorf(dir.Pos(), "//vare:nostep takes no argument (found %q)", dir.Args)
		default:
			check.pkg.noStep = true
		}
	}
}
