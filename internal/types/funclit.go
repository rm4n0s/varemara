package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// Function values (SPEC §5.2): function literals with the variables they
// use of the functions around them, and methods as values.

// funcLit checks a function literal. Its body is checked at once: a name
// of a function is visible only after its declaration, so the literal
// sees what the source before it declares, and the variables of the
// functions around it that it uses are known when the statement that
// holds it ends.
func (check *Checker) funcLit(x *operand, e *ast.FuncLit) {
	sig := check.funcType(nil, e.Type)
	tags := check.newTags(e.Type.Cant, check.pkg, "", e)
	check.ownTags(sig, tags, check.newOutcomes(e.Type.Grows, check.pkg, "", e, tags))
	check.noDefaults(sig)
	check.recordTypeAndValue(e.Type, typexpr, sig, nil)
	if e.Body != nil {
		check.lits[sig.scope] = e
		check.info.Captures[e] = nil // a literal that uses no variable around it has an empty list
		hasCall := check.hasCall
		check.funcBody(check.decl, sig, e.Body)
		check.unusedTags(sig)
		check.hasCall = hasCall
	}
	x.mode = value
	x.typ = sig
}

// capture notes the use of the variable v, which the scope declared
// declares, for every function literal that the use stands in and that
// does not declare v itself: the literal uses a variable of a function
// around it (SPEC §5.2). A variable of the package is no such variable.
func (check *Checker) capture(v *Var, declared *Scope) {
	if len(check.lits) == 0 || v.isField {
		return
	}
	if _, ofPackage := check.objMap[v]; ofPackage {
		return
	}
	for s := check.scope; s != nil && s != declared; s = s.parent {
		lit := check.lits[s]
		if lit == nil {
			continue
		}
		seen := false
		for _, other := range check.info.Captures[lit] {
			if other == v {
				seen = true
				break
			}
		}
		if !seen {
			check.info.Captures[lit] = append(check.info.Captures[lit], v)
		}
	}
}

// funcScope returns the scope of the function that declares what the
// scope s holds: s itself or the nearest scope of a function around it.
func funcScope(s *Scope) *Scope {
	for ; s != nil; s = s.parent {
		if s.isFunc {
			return s
		}
	}
	return nil
}

// returnedClosures reports a function literal that a return statement of
// the function being checked returns and that uses a variable of that
// function: the variable is gone when the function has returned (SPEC
// §5.2). Nothing else about the life of a closure is checked.
func (check *Checker) returnedClosures(s *ast.ReturnStmt) {
	if check.sig == nil {
		return
	}
	for _, e := range s.Results {
		lit, ok := unparenExpr(e).(*ast.FuncLit)
		if !ok {
			continue
		}
		for _, v := range check.info.Captures[lit] {
			if funcScope(v.parent) == check.sig.scope {
				check.errorf(lit.Pos(), "cannot return a closure that uses local variables (use clone)")
				break
			}
		}
	}
}

// methodExpr checks "T.m": the method m of the type T as a function
// whose first parameter is the receiver. x is the type T.
func (check *Checker) methodExpr(x *operand, e *ast.SelectorExpr) {
	T := x.typ
	sel := e.Sel.Name
	x.mode = invalid
	if !isValid(T) {
		return
	}

	if t := pointedVector(T); t != nil {
		if f, _ := vectorMethod(t, sel); f != nil {
			check.errorf(e.Pos(), "%s must be called with a value: v.%s(...)", ast.Expr(e), sel)
			return
		}
	}

	var m *Func
	hit := memberHit{holder: T}
	if it, isInterface := T.Underlying().(*Interface); isInterface {
		for _, f := range it.allMethods() {
			if f.name == sel {
				m = f
			}
		}
	} else {
		// The methods of the type, and of the types that it embeds (SPEC
		// §24.3).
		hit = check.lookupMember(T, sel, true)
		if hit.method == nil && !hit.ambiguous {
			hit = check.lookupMember(T, sel, false)
		}
		if hit.ambiguous {
			check.errorf(e.Sel.Pos(), "ambiguous selector %s.%s", e.X, sel)
			return
		}
		m = hit.method
	}
	if m == nil {
		check.errorf(e.Sel.Pos(), "%s.%s undefined (type %s has no method %s)", e.X, sel, T, sel)
		return
	}
	if m.pkg != check.pkg && !m.Exported() {
		check.errorf(e.Sel.Pos(), "%s.%s undefined (cannot refer to unexported method %s)", e.X, sel, sel)
		return
	}
	check.recordUse(e.Sel, m)
	check.addDeclDep(m)
	sig := m.Signature()
	if sig == nil {
		return // the declaration of the method has a mistake
	}
	if sig.recv != nil {
		if _, ptrRecv := sig.recv.typ.(*Pointer); ptrRecv && !hit.indirect {
			check.errorf(e.Pos(), "invalid method expression %s (the method %s has a pointer receiver: write (*%s).%s)", ast.Expr(e), sel, T, sel)
			return
		}
	}

	params := []*Var{NewParam(e.X.Pos(), check.pkg, "", T)}
	for _, p := range paramsOf(sig) {
		params = append(params, NewParam(p.pos, p.pkg, p.name, p.typ)) // without the default value
	}
	selection := &Selection{recv: T, method: m, indirect: hit.indirect, expr: true, path: hit.path}
	if len(hit.path) > 0 {
		selection.holder = hit.holder
	}
	check.info.Selections[e] = selection
	x.mode = value
	x.typ = &Signature{
		params:   NewTuple(params...),
		results:  sig.results,
		variadic: sig.variadic,
		cant:     sig.cant,
		tags:     sig.tags,
		grows:    sig.grows,
	}
}
