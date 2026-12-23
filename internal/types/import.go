package types

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// A Config says how a package is checked.
type Config struct {
	// Path is the import path of the package. When it is empty, the path
	// is the name of the package.
	Path string

	// Name is the name of the package. When it is empty, it is the name
	// of the package clause of the first file.
	Name string

	// Imports has the packages that the files may import, by import
	// path. A path with a nil package is one that could not be loaded:
	// whoever loaded the packages has reported it, and the checker says
	// nothing more about it. A path that is not in the map is reported
	// by the checker.
	Imports map[string]*Package

	// Runtime is the package runtime of the program, which has the type
	// of context.allocator and context.temp (SPEC §11.1). It is nil for
	// the runtime itself, which has the type in its own scope, and for a
	// package that is checked alone: context is then a diagnostic.
	Runtime *Package

	// Std says that the package is one of the standard library: only
	// such a package may have //vare:nostep (SPEC §4.5).
	Std bool

	// Target is what the program is for, as -target names it
	// ("windows/amd64"). It says whether a function may have //vare:import
	// (SPEC §14.6): for the empty one it may not.
	Target string

	// Sizes says how large a word of the target is, and with it an int and a
	// pointer. It is a word of 64 bits when it is left out.
	Sizes Sizes
}

// An importUse is one import declaration of a file.
type importUse struct {
	name *PkgName
	spec *ast.ImportSpec
	path string
}

// importDecl declares the name by which a file calls a package that it
// imports (SPEC §4.1).
func (check *Checker) importDecl(fileScope *Scope, s *ast.ImportSpec) {
	path, err := strconv.Unquote(s.Path.Value)
	if err != nil || path == "" {
		check.errorf(s.Path.Pos(), "invalid import path %s", s.Path.Value)
		return
	}
	imported, known := check.conf.Imports[path]
	if path == Unsafe.path {
		// The package that the compiler knows (SPEC §14.4).
		imported, known = Unsafe, true
	}
	if !known {
		check.errorf(s.Path.Pos(), "package %s not found", path)
	}

	if imported != nil && imported != Unsafe {
		check.pkg.addImport(imported)
	}

	// The name: the one the file gives, or the name the package itself
	// has, which is the last part of its path when the package is not
	// there to ask.
	name := path[strings.LastIndex(path, "/")+1:]
	if imported != nil {
		name = imported.name
	}
	pos := s.Path.Pos()
	if s.Name != nil {
		name = s.Name.Name
		pos = s.Name.Pos()
	}
	switch name {
	case "_":
		// The package is a part of the program for what its functions
		// init do (SPEC §6).
		return
	case "init":
		check.errorf(pos, "cannot import package as init - init must be a func")
		return
	case ".":
		check.errorf(pos, "cannot import %s with the name .: the names of a package are written after its name", path)
		return
	}

	obj := NewPkgName(pos, check.pkg, name, imported)
	if s.Name != nil {
		check.recordDef(s.Name, obj)
	}
	if alt := fileScope.Insert(obj); alt != nil {
		check.errorf(pos, "%s redeclared in this block (the other declaration is at %s)", name, check.posString(alt.Pos()))
		return
	}
	check.imports = append(check.imports, importUse{name: obj, spec: s, path: path})
}

// importConflicts reports a name of the package that is also the name of
// an import of one of its files: inside that file the name would stand
// for the import, and the declaration could not be reached.
func (check *Checker) importConflicts() {
	for _, use := range check.imports {
		if alt := check.pkg.scope.Lookup(use.name.name); alt != nil {
			check.errorf(alt.Pos(), "%s already declared through import of package %s (at %s)",
				alt.Name(), use.path, check.posString(use.name.Pos()))
		}
	}
}

// unusedImports reports the imports that no name of their file uses.
func (check *Checker) unusedImports() {
	for _, use := range check.imports {
		if use.name.used || use.name.imported == nil {
			continue
		}
		if use.spec.Name != nil {
			check.errorf(use.spec.Path.Pos(), "%q imported as %s and not used", use.path, use.name.name)
		} else {
			check.errorf(use.spec.Path.Pos(), "%q imported and not used", use.path)
		}
	}
}

// hidden reports whether the field f belongs to another package and is
// not exported: the package being checked cannot name it (SPEC §4.1).
func (check *Checker) hidden(f *Var) bool {
	return f.pkg != nil && f.pkg != check.pkg && !f.Exported()
}

// qualified checks "pkg.Name", the name sel of the package that pn stands
// for, and puts what it names into x: a constant, a variable, a function
// or a type.
func (check *Checker) qualified(x *operand, e *ast.SelectorExpr, pn *PkgName) {
	pn.used = true
	x.mode = invalid
	x.expr = e
	if pn.imported == nil {
		return // reported at the import
	}
	sel := e.Sel.Name
	obj := pn.imported.scope.Lookup(sel)
	if obj == nil {
		check.errorf(e.Sel.Pos(), "undefined: %s.%s", pn.name, sel)
		return
	}
	if !obj.Exported() {
		check.errorf(e.Sel.Pos(), "name %s not exported by package %s", sel, pn.imported.name)
		return
	}
	// check.pkg and not the configuration: the body of a generic function of
	// the standard library is checked for a program that uses it.
	if pn.imported.path == RuntimePath && !check.pkg.std && stdOnly[sel] {
		check.errorf(e.Sel.Pos(), "runtime.%s is for the standard library: a program has no reflection (SPEC §5.1)", sel)
		return
	}
	if pn.imported.path == RuntimePath && !check.pkg.std && errorParts[sel] {
		check.errorf(e.Sel.Pos(), "runtime.%s is for the standard library: a program makes an error with fail (SPEC §9.2)", sel)
		return
	}
	check.recordUse(e.Sel, obj)
	if b, ok := obj.(*Builtin); ok {
		// A function of the package unsafe or of simd.
		x.id = b.id
		x.vec = b.vec
		x.mode = builtin
		x.typ = Typ[Invalid]
		return
	}
	typ := obj.Type()
	if typ == nil || !isValid(typ) {
		return // the package it comes from has a mistake there
	}
	x.typ = typ
	switch obj := obj.(type) {
	case *Const:
		if obj.val == nil {
			return
		}
		x.mode = constant_
		x.val = obj.val
	case *TypeName:
		x.mode = typexpr
	case *Var:
		x.mode = variable
		if obj.extern != "" {
			x.mode = value // a constant of C: it is not assigned to
		}
	case *Func:
		check.notExported(obj, e.Sel.Pos())
		x.mode = value
	}
}

// stdOnly has the names of the package runtime that only a package of
// the standard library may write: the shape of a type and the functions
// that read a value through it (SPEC P17, std/runtime/shape.vare). A
// program has no reflection.
var stdOnly = map[string]bool{
	"Shape": true, "ShapeField": true, "ShapeVia": true, "TypeOf": true, "DataOf": true, "IfaceOf": true, "OnePointer": true, "ZeroBlock": true,
	"InterfaceOf": true, "ErrorMessage": true, "ErrorTag": true, "ErrorTrace": true, "ErrorSteps": true, "PlaceSteps": true, "PlaceStep": true,
	"MapIter": true, "MapLen": true, "MapAllocator": true, "MapNext": true, "MapGet": true, "MapMake": true, "MapSet": true, "MapFree": true, "MapDelete": true, "MapClear": true, "MapCurrent": true,
	"Refl": true, "ReflMethod": true, "ReflField": true, "ReflFunc": true, "ReflOf": true, "PtrOf": true, "MethodFunc": true, "MethodFull": true, "AnyOf": true, "ItabOf": true,
	"ReflComparable": true, "ReflVector": true, "ReflMask": true, "FuncVariadic": true, "FuncCant": true,
	"CallFrame": true, "CallFunc": true, "CallError": true, "CallInt": true, "CallFloat": true, "CallMaxWords": true,
}

// errorParts has the names of the package runtime that only a package of
// the standard library may write, since with them an error is made of
// parts (std/runtime/errjson.vare): the one way to an error other than
// fail is errors.FromJson (SPEC §9.8).
var errorParts = map[string]bool{
	"OutsideError": true, "NewOutsideError": true, "NoMemoryOutsideError": true, "ErrorRecordSteps": true,
}
