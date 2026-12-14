package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// receiver checks the receiver of a method declaration and declares its
// name in the scope of the method. It returns the receiver as a variable;
// whether its type can have methods is looked at by addMethod.
func (check *Checker) receiver(scope *Scope, list *ast.FieldList) *Var {
	if len(list.List) == 0 {
		check.errorf(list.Pos(), "method has no receiver")
		return NewParam(list.Pos(), check.pkg, "", Typ[Invalid])
	}
	f := list.List[0]
	if len(list.List) > 1 || len(f.Names) > 1 {
		check.errorf(list.Pos(), "method has multiple receivers")
	}
	if f.Variadic {
		check.errorf(f.Ellipsis, "a receiver cannot be a ... parameter")
	}
	if f.Default != nil {
		check.errorf(f.Default.Pos(), "a receiver cannot have a default value")
	}
	typ := Type(Typ[Invalid])
	if f.Type != nil {
		typ = check.varType(f.Type)
	}
	if len(f.Names) == 0 {
		return NewParam(f.Type.Pos(), check.pkg, "", typ)
	}
	name := f.Names[0]
	recv := NewParam(name.Pos(), check.pkg, name.Name, typ)
	check.recordDef(name, recv)
	if name.Name != "_" {
		scope.Insert(recv)
	}
	return recv
}

// receiverBase returns the type that a method with a receiver of type t
// belongs to, and whether the receiver is a pointer to it: T for the
// receivers T and *T. It returns nil when t cannot be the type of a
// receiver.
func receiverBase(t Type) (*Named, bool) {
	ptr := false
	if p, ok := t.(*Pointer); ok {
		t = p.base
		ptr = true
	}
	named, _ := t.(*Named)
	return named, ptr
}

// addMethod gives the method m, declared by fdecl with the signature sig,
// to the type of its receiver (SPEC §6): a type that this package
// declares, or a pointer to it. A second method with the name of one that
// is there is reported and left out.
func (check *Checker) addMethod(m *Func, fdecl *ast.FuncDecl, sig *Signature) {
	recv := sig.recv.typ
	if p, ok := recv.(*Pointer); ok && !isValid(p.base) {
		return // reported where the type is written
	}
	if !isValid(recv) {
		return
	}
	at := sig.recv.pos
	named, _ := receiverBase(recv)
	switch {
	case named == nil:
		if b, ok := recv.(*Basic); ok {
			check.errorf(at, "cannot define new methods on non-local type %s", b)
		} else if p, ok := recv.(*Pointer); ok && isBasicType(p.base) {
			check.errorf(at, "cannot define new methods on non-local type %s", p.base)
		} else {
			check.errorf(at, "invalid receiver type %s: a method belongs to a type with a name, or to a pointer to one", recv)
		}
		return
	case named.obj.pkg != check.pkg:
		check.errorf(at, "cannot define new methods on non-local type %s", named)
		return
	case named.obj.parent != check.pkg.scope:
		check.errorf(at, "invalid receiver type %s: the type is declared inside a function", named)
		return
	}
	if m.name == "_" {
		return // a method that nothing can call
	}
	for _, other := range named.methods {
		if other.name == m.name {
			check.errorf(fdecl.Name.Pos(), "method %s.%s already declared at %s", named.obj.name, m.name, check.posString(other.pos))
			return
		}
	}
	named.methods = append(named.methods, m)

	// What the type is made of is known when every declaration has been
	// looked at: a pointer and an interface have no methods of their own,
	// and a field keeps its name for itself.
	check.later(func() {
		switch u := named.Underlying().(type) {
		case *Pointer, *Interface:
			check.errorf(at, "invalid receiver type %s (pointer or interface type)", named)
		case *Struct:
			for _, f := range u.fields {
				if f.name == m.name {
					check.errorf(fdecl.Name.Pos(), "field and method with the same name %s (the field is declared at %s)", m.name, check.posString(f.pos))
				}
			}
		}
	})
}

func isBasicType(t Type) bool {
	_, ok := t.(*Basic)
	return ok
}

// resolveMethods resolves the declaration of every method of the package,
// so that each type has its methods. It runs before the first method is
// looked up: a method may be used above its declaration, and before the
// checker got to it.
func (check *Checker) resolveMethods() {
	if check.methodsResolved {
		return
	}
	check.methodsResolved = true
	for _, m := range check.methodList {
		// A method that is being resolved asked for the methods itself,
		// through a type of its signature (an instance of a generic type,
		// whose type arguments are compared with their constraints). That
		// is no cycle: the method gets its signature when this returns.
		if check.declaring(m) {
			continue
		}
		check.objDecl(m)
	}
}

// declaring reports whether the declaration of the object is being
// resolved now: it is on the path of the objects that led here.
func (check *Checker) declaring(obj Object) bool {
	c := obj.color()
	return c != white && c != black
}

// declaringMethod reports whether the signature of a method of the
// package is being resolved now.
func (check *Checker) declaringMethod() bool {
	for _, m := range check.methodList {
		if check.declaring(m) {
			return true
		}
	}
	return false
}

// methodSelector checks "x.m" for the method m that the search found: a
// method of the type of x, of the type that x points to, or of a type that
// they embed (SPEC §24.3). The address of x is taken for a method with a
// pointer receiver, which needs x to have one, or a pointer on the way; a
// pointer is followed for a method with a value receiver (SPEC §6: as in
// Go). x becomes the method as a value that can be called: its type is the
// signature.
func (check *Checker) methodSelector(x *operand, e *ast.SelectorExpr, hit memberHit) {
	m := hit.method
	sel := e.Sel.Name
	recvType := x.typ
	if m.pkg != check.pkg && !m.Exported() {
		check.errorf(e.Sel.Pos(), "%s.%s undefined (cannot refer to unexported method %s)", e.X, sel, sel)
		x.mode = invalid
		return
	}
	check.recordUse(e.Sel, m)
	s := &Selection{recv: recvType, method: m, path: hit.path, indirect: hit.indirect}
	if len(hit.path) > 0 {
		s.holder = hit.holder
	}
	if _, isInterface := hit.holder.Underlying().(*Interface); isInterface {
		// A method of an interface: of the value, or of an embedded field.
		if m.Signature() == nil {
			x.mode = invalid // the declaration of the method has a mistake
			return
		}
		check.info.Selections[e] = s
		x.mode = value
		x.typ = m.typ
		x.val = nil
		return
	}
	check.useMethod(m, e.Sel.Pos())
	check.addDeclDep(m)
	sig := m.Signature()
	if sig == nil || sig.recv == nil {
		x.mode = invalid // the declaration of the method has a mistake
		return
	}
	_, ptrRecv := sig.recv.typ.(*Pointer)
	if ptrRecv && !hit.indirect && x.mode != variable {
		check.errorf(e.Pos(), "cannot call pointer method %s on %s: the value has no address", sel, recvType)
		x.mode = invalid
		return
	}
	if ptrRecv && len(hit.path) == 0 && !hit.indirect && check.packedAddress(e.X, recvType, "call the pointer method "+sel+" on") {
		x.mode = invalid
		return
	}
	if ptrRecv && len(hit.path) > 0 && check.packedPromoted(e, s, sel) {
		x.mode = invalid
		return
	}
	check.info.Selections[e] = s
	x.mode = value
	x.typ = sig
	x.val = nil
}
