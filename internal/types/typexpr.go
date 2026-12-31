package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// typ checks the type expression e and returns its type, or the invalid
// type after reporting what is wrong with it.
func (check *Checker) typ(e ast.Expr) Type {
	t := check.typInternal(e)
	if g, ok := t.(*GenericType); ok {
		// "Stack" where a type is expected: it is one with its type
		// arguments (SPEC §5.3).
		check.errorf(e.Pos(), "cannot use the generic type %s without its type arguments: %s[...]", g.obj.name, ExprString(e))
		t = Typ[Invalid]
	}
	check.recordTypeAndValue(e, typexpr, t, nil)
	return t
}

// varType is typ for the type of a variable, a field, a parameter or a
// result.
func (check *Checker) varType(e ast.Expr) Type {
	t := check.typ(e)
	// The constraint comparable is no type of a value (SPEC §5.3). The
	// type may still be one that is being declared: looked at later.
	check.later(func() {
		if i, ok := t.Underlying().(*Interface); ok && constraintOnly(i) {
			check.errorf(e.Pos(), "%s", check.constraintOnlyMessage(t, i))
		}
	})
	return t
}

func (check *Checker) typInternal(e ast.Expr) Type {
	switch e := e.(type) {
	case *ast.BadExpr:
		// The parser reported it.

	case *ast.Ident:
		var x operand
		check.ident(&x, e, true)
		switch x.mode {
		case typexpr:
			return x.typ
		case invalid:
			// reported
		case novalue:
			check.errorf(e.Pos(), "%s used as type", e.Name)
		default:
			check.errorf(e.Pos(), "%s is not a type", e.Name)
		}

	case *ast.SelectorExpr:
		// "pkg.T": a type of another package.
		var x operand
		check.selector(&x, e)
		switch x.mode {
		case typexpr:
			check.recordTypeAndValue(e, typexpr, x.typ, nil)
			return x.typ
		case invalid:
			// reported
		default:
			check.errorf(e.Pos(), "%s is not a type", ExprString(e))
		}

	case *ast.IndexExpr:
		// "Stack[int]": an instance of a generic type.
		if tn := check.genericTypeOf(e.X); tn != nil {
			return check.instanceType(e, tn)
		}
		// "Max[int]" where a type is expected: an instance of a
		// generic function is a value.
		if id := instanceIdent(e.X); id != nil {
			if fn, isFunc := check.lookupFunc(e.X); isFunc && fn.IsGeneric() {
				var x operand
				check.rawExpr(&x, e)
				if x.mode != invalid {
					check.errorf(e.Pos(), "%s is not a type", ExprString(e))
				}
				return Typ[Invalid]
			}
		}
		{
			var x operand
			check.exprOrType(&x, e.X)
			if x.mode != invalid {
				check.errorf(e.Lbrack, "%s is not a generic type: it takes no type arguments", ExprString(e.X))
			}
		}

	case *ast.ParenExpr:
		return check.typ(e.X)

	case *ast.ArrayType:
		if _, isEllipsis := e.Len.(*ast.Ellipsis); isEllipsis {
			check.errorf(e.Len.Pos(), "invalid use of [...] array (outside a composite literal)")
			check.typ(e.Elt)
			return Typ[Invalid]
		}
		length := check.arrayLength(e.Len)
		elem := check.varType(e.Elt)
		arr := &Array{len: length, elem: elem}
		check.later(func() { check.checkSize(e.Pos(), arr) }) // when every type is complete
		return arr

	case *ast.SliceType:
		return &Slice{elem: check.varType(e.Elt)}

	case *ast.DynamicArrayType:
		return &Dynamic{elem: check.varType(e.Elt)}

	case *ast.MapType:
		m := &Map{key: check.varType(e.Key), elem: check.varType(e.Value)}
		// Whether the key can be compared is known when every type is
		// complete.
		check.later(func() {
			if isValid(m.key) && !Comparable(m.key) {
				check.errorf(e.Key.Pos(), "invalid map key type %s", m.key)
			}
		})
		return m

	case *ast.StarExpr:
		return &Pointer{base: check.varType(e.X)}

	case *ast.StructType:
		s := check.structType(e)
		check.later(func() { check.checkSize(e.Pos(), s) })
		return s

	case *ast.FuncType:
		sig := check.funcType(nil, e)
		check.noDefaults(sig)
		return sig

	case *ast.InterfaceType:
		return check.interfaceType(e)

	default:
		check.errorf(e.Pos(), "%s is not a type", e)
	}
	return Typ[Invalid]
}

// arrayLength checks the length of an array type and returns it, or a
// negative number after reporting what is wrong with it.
func (check *Checker) arrayLength(e ast.Expr) int64 {
	// An identifier that stands for nothing is reported as an undefined
	// length, not as an undefined name alone.
	if name, ok := e.(*ast.Ident); ok {
		obj := check.lookup(name)
		if obj == nil {
			check.errorf(name.Pos(), "undefined array length %s or missing type constraint", name.Name)
			return -1
		}
		if _, ok := obj.(*Const); !ok {
			check.recordUse(name, obj)
			check.errorf(name.Pos(), "invalid array length %s", name.Name)
			return -1
		}
	}

	var x operand
	check.expr(&x, e)
	if x.mode != constant_ {
		if x.mode != invalid {
			check.errorf(x.Pos(), "array length %s must be constant", &x)
		}
		return -1
	}
	if isUntyped(x.typ) || isInteger(x.typ) {
		if val := constant.ToInt(x.val); val.Kind() == constant.Int {
			if representableConst(val, check, Typ[Int], nil) {
				if n, ok := constant.Int64Val(val); ok && n >= 0 {
					return n
				}
			}
		}
	}
	var msg string
	if isInteger(x.typ) {
		msg = "invalid array length %s"
	} else {
		msg = "array length %s must be integer"
	}
	check.errorf(x.Pos(), msg, &x)
	return -1
}

// structType checks a struct type.
func (check *Checker) structType(e *ast.StructType) *Struct {
	s := &Struct{}
	if e.Fields == nil {
		return s
	}
	seen := map[string]source.Pos{}
	hasTag := false
	var tags []string
	for _, f := range e.Fields.List {
		typ := check.varType(f.Type)
		tag := ""
		if f.Tag != nil {
			tag = f.Tag.Value
			hasTag = true
		}
		if len(f.Names) == 0 {
			// An embedded field (SPEC §24.3) has the name of its type.
			fld := check.embeddedField(f.Type, typ)
			if fld == nil {
				continue // the parser reported it
			}
			if prev, dup := seen[fld.name]; dup {
				check.errorf(fld.pos, "%s redeclared (the other declaration is at %s)", fld.name, check.posString(prev))
				continue
			}
			seen[fld.name] = fld.pos
			s.fields = append(s.fields, fld)
			tags = append(tags, tag)
			continue
		}
		for _, name := range f.Names {
			fld := NewField(name.Pos(), check.pkg, name.Name, typ)
			check.recordDef(name, fld)
			if name.Name != "_" {
				if prev, dup := seen[name.Name]; dup {
					check.errorf(name.Pos(), "%s redeclared (the other declaration is at %s)", name.Name, check.posString(prev))
					continue
				}
				seen[name.Name] = name.Pos()
			}
			s.fields = append(s.fields, fld)
			tags = append(tags, tag)
		}
	}
	if hasTag {
		s.tags = tags
	}
	return s
}

// collectParams checks a list of parameters or results and returns its
// variables, and whether the last one is "...T". The variables are not
// declared in a scope here: a function body does that for its own.
func (check *Checker) collectParams(scope *Scope, list *ast.FieldList, variadicOk bool) (params []*Var, variadic bool, defaults int) {
	if list == nil {
		return nil, false, 0
	}
	seen := map[string]bool{}
	for i, f := range list.List {
		ftype := f.Type
		typ := Type(Typ[Invalid])
		if ftype != nil {
			typ = check.varType(ftype)
		}
		if f.Variadic {
			if variadicOk && i == len(list.List)-1 && len(f.Names) <= 1 {
				variadic = true
				typ = &Slice{elem: typ}
			} else {
				check.errorf(f.Ellipsis, "can only use ... with the last parameter of a function")
			}
		}
		if f.Default != nil {
			defaults += max(len(f.Names), 1)
			if !variadicOk {
				check.errorf(f.Default.Pos(), "a result cannot have a default value")
			}
		} else if defaults > 0 && !f.Variadic {
			// SPEC §6: only the last parameters have default values.
			check.errorf(f.Pos(), "a parameter without a default value follows one with a default value")
			defaults = 0
		}
		if len(f.Names) == 0 {
			par := NewParam(ftype.Pos(), check.pkg, "", typ)
			if variadicOk {
				par.dflt = f.Default
			}
			params = append(params, par)
			continue
		}
		for _, name := range f.Names {
			if name.Name != "_" {
				if seen[name.Name] {
					list := "parameters"
					if !variadicOk {
						list = "results"
					}
					check.errorf(name.Pos(), "%s redeclared in the %s of this function", name.Name, list)
				}
				seen[name.Name] = true
			}
			par := NewParam(name.Pos(), check.pkg, name.Name, typ)
			if variadicOk {
				par.dflt = f.Default
			}
			check.recordDef(name, par)
			params = append(params, par)
			if name.Name != "_" {
				scope.Insert(par) // a name that is there twice was reported
			}
		}
	}
	return params, variadic, defaults
}

// funcType checks the type of a function: its parameters, its results and
// what follows them (SPEC §6).
func (check *Checker) funcType(recv *ast.FieldList, e *ast.FuncType) *Signature {
	// The receiver, the parameters and the results are the first names
	// of the scope of the function; they are visible in all of its body.
	scope := NewScope(check.scope, e.Pos(), e.End(), "function")
	scope.isFunc = true
	check.recordScope(e, scope)

	sig := &Signature{scope: scope}
	if recv != nil {
		sig.recv = check.receiver(scope, recv)
	}
	params, variadic, defaults := check.collectParams(scope, e.Params, true)
	for _, p := range params {
		p.lent = lentParam
	}
	results, _, _ := check.collectParams(scope, e.Results, false)
	for _, r := range results {
		r.result = true
	}
	sig.params = NewTuple(params...)
	sig.results = NewTuple(results...)
	sig.variadic = variadic
	sig.defaults = defaults
	if variadic && defaults > 0 {
		check.errorf(e.Params.Pos(), "a function with a ... parameter has no default values")
		sig.defaults = 0
	}

	// A name may stand in the parameters and in the results once.
	seen := map[string]bool{}
	if sig.recv != nil && sig.recv.name != "" && sig.recv.name != "_" {
		for _, p := range params {
			if p.name == sig.recv.name {
				check.errorf(p.pos, "%s redeclared: it is the name of the receiver", p.name)
			}
		}
		seen[sig.recv.name] = true
	}
	for _, p := range params {
		seen[p.name] = true
	}
	for _, r := range results {
		if r.name != "" && r.name != "_" && seen[r.name] {
			check.errorf(r.pos, "%s redeclared in the results of this function", r.name)
		}
	}

	if e.Cant != nil {
		sig.cant = true
		sig.tags = check.tagNames(e.Cant.Tags, "cant")
	}
	if e.Grows != nil {
		sig.grows = check.tagNames(e.Grows.Tags, "grows")
	}
	return sig
}

// tagNames returns the names after cant or grows. A name stands there
// once.
func (check *Checker) tagNames(tags []*ast.Ident, keyword string) []string {
	var names []string
	seen := map[string]bool{}
	for _, tag := range tags {
		if tag.Name == "_" {
			check.errorf(tag.Pos(), "_ is not a tag")
			continue
		}
		if seen[tag.Name] {
			check.errorf(tag.Pos(), "%s is listed twice after %s", tag.Name, keyword)
			continue
		}
		seen[tag.Name] = true
		names = append(names, tag.Name)
	}
	return names
}

// interfaceType checks an interface type: its methods and the interfaces
// it embeds. A list of types, which makes a constraint, comes with type
// parameters in step 6.2.
func (check *Checker) interfaceType(e *ast.InterfaceType) *Interface {
	ityp := &Interface{}
	if e.Methods == nil {
		return ityp
	}
	seen := map[string]bool{}
	for _, f := range e.Methods.List {
		if len(f.Names) > 0 {
			name := f.Names[0]
			sigExpr, _ := f.Type.(*ast.FuncType)
			if sigExpr == nil {
				check.errorf(f.Type.Pos(), "%s is not a method signature", f.Type)
				continue
			}
			if name.Name == "_" {
				check.errorf(name.Pos(), "methods must have a unique non-blank name")
				continue
			}
			sig := check.funcType(nil, sigExpr)
			check.recordTypeAndValue(sigExpr, typexpr, sig, nil)
			m := NewFunc(name.Pos(), check.pkg, name.Name, sig)
			m.tags = check.interfaceTags(sigExpr.Cant, ityp, name.Name)
			check.defaultValues(m, sig)
			check.recordDef(name, m)
			if seen[name.Name] {
				check.errorf(name.Pos(), "duplicate method %s", name.Name)
				continue
			}
			seen[name.Name] = true
			ityp.methods = append(ityp.methods, m)
			continue
		}

		// An interface written in this one, or a list of types: "int |
		// ~string", and a single type that is no interface.
		if isUnion(f.Type) {
			ityp.unions = append(ityp.unions, check.union(f.Type))
			continue
		}
		typ := check.typ(f.Type)
		ityp.embeddeds = append(ityp.embeddeds, typ)
		// The type may still be one that is being declared: what it is
		// is looked at later. A type that is no interface is a list
		// of one type.
		check.later(func() {
			if !isValid(typ) {
				return
			}
			if _, ok := typ.Underlying().(*Interface); ok {
				return
			}
			for i, e := range ityp.embeddeds {
				if e == typ {
					ityp.embeddeds = append(ityp.embeddeds[:i:i], ityp.embeddeds[i+1:]...)
					break
				}
			}
			ityp.unions = append(ityp.unions, []*term{{typ: typ}})
		})
	}
	if len(ityp.embeddeds) > 0 {
		check.later(func() { check.interfaceMethods(ityp, e.Pos()) })
	}
	return ityp
}

// Comparable reports whether values of type t can be compared with ==
// (Go's rules; a dynamic array and a map cannot, and neither can an
// error, which is compared with nil only: SPEC §9.5).
func Comparable(t Type) bool {
	return isComparable(t, nil)
}

func isComparable(t Type, seen []Type) bool {
	for _, s := range seen {
		if s == t {
			return true // a type that contains itself through a pointer
		}
	}
	seen = append(seen, t)
	switch u := t.Underlying().(type) {
	case *Basic:
		// Every basic type but untyped nil and error: the invalid type
		// too, so that one mistake gives one diagnostic.
		return u.kind != UntypedNil && u.kind != Error
	case *Pointer, *Interface:
		return true
	case *Struct:
		if u.union {
			return false
		}
		for _, f := range u.fields {
			if !isComparable(f.typ, seen) {
				return false
			}
		}
		return true
	case *Array:
		return isComparable(u.elem, seen)
	case *TypeParam:
		return true // step 6.2 looks at the constraint
	}
	return false
}

// hasNil reports whether nil is a value of type t.
func hasNil(t Type) bool {
	switch u := t.Underlying().(type) {
	case *Basic:
		return u.kind == Error || u.kind == Place || u.kind == UnsafePointer
	case *Pointer, *Slice, *Dynamic, *Map, *Signature, *Interface:
		return true
	}
	return false
}

// lookupFunc returns the function that the name e stands for, "f" or
// "pkg.f", without recording a use of it.
func (check *Checker) lookupFunc(e ast.Expr) (*Func, bool) {
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		fn, ok := check.lookup(e).(*Func)
		return fn, ok
	case *ast.SelectorExpr:
		if id, ok := unparenExpr(e.X).(*ast.Ident); ok {
			if pn, isPkg := check.lookup(id).(*PkgName); isPkg && pn.imported != nil {
				fn, ok := pn.imported.scope.Lookup(e.Sel.Name).(*Func)
				return fn, ok
			}
		}
	}
	return nil, false
}

// constraintOnlyMessage says that the interface type t stands where a
// value would have it as its type, which only a type parameter can.
func (check *Checker) constraintOnlyMessage(t Type, i *Interface) string {
	if i.comparable {
		return "cannot use type comparable outside a type constraint"
	}
	if needsComparable(i, nil) && len(allUnions(i, nil, nil)) == 0 {
		return check.sprintf("cannot use type %s outside a type constraint: the interface is or has comparable", t)
	}
	return check.sprintf("cannot use type %s outside a type constraint: the interface has a list of types", t)
}
