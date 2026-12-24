package types

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// assignment checks that x can be assigned to a variable of type T, and
// gives an untyped x its type. context says where, for the message:
// "variable declaration", "assignment", "argument". When T is nil the
// value is assigned to "_".
func (check *Checker) assignment(x *operand, T Type, context string) {
	check.singleValue(x)
	if check.noIfaceTag(x) {
		return
	}
	if T != nil && isRoute(T) && x.mode == value && x.expr != nil {
		// Where a route is expected, the name of one function, method
		// or tag is a route of one step (SPEC §8.6).
		if _, isFunc := x.typ.Underlying().(*Signature); isFunc || isTagType(x.typ) {
			var r operand
			if check.oneStepRoute(&r, x.expr) {
				*x = r
			}
		}
	}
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
	verb := keeps(context)
	if verb == "" && T != nil && TakesError(T) {
		verb = "store" // an argument for a type parameter is handed over
	}
	if verb != "" && !check.keptValue(x, verb) {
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

	// A value whose type has the methods of an interface can be assigned
	// to it; every value to the interface without methods.
	if _, ok := Tu.(*Interface); ok {
		ok, cause := check.implements(V, T)
		if ok {
			// The methods of an instance of a generic type are all
			// needed from here on.
			check.useMethods(V, x.Pos())
		}
		return ok, cause
	}
	// The value inside an interface is taken out with a type assertion.
	if _, ok := Vu.(*Interface); ok {
		if ok, _ := check.implements(T, V); ok {
			return false, "need type assertion"
		}
	}
	return false, ""
}

// lhsVar checks the left side of an assignment and returns its type, nil
// for "_", or the invalid type after a mistake. Being assigned to is not a
// use of a variable.
func (check *Checker) lhsVar(lhs ast.Expr) Type {
	ident, _ := unparenExpr(lhs).(*ast.Ident)

	if ident != nil && ident.Name == "_" {
		check.recordDef(ident, nil)
		return nil
	}

	// Keep whether the variable was used before: this is not a use.
	var v *Var
	var used bool
	if ident != nil {
		if w, _ := check.lookup(ident).(*Var); w != nil {
			v, used = w, w.used
		}
	}

	var x operand
	check.expr(&x, lhs)

	if v != nil {
		v.used = used
	}
	if x.mode != invalid && !check.kept(lhs, "assign to") {
		return Typ[Invalid]
	}

	switch x.mode {
	case invalid:
		return Typ[Invalid]
	case variable:
		return x.typ
	case value:
		if check.isVectorElem(lhs) {
			return x.typ
		}
		if check.isMapIndex(lhs) {
			// "m[k] = v": the map is made when it is nil, so the place
			// of m is written through its address.
			if idx, ok := unparenExpr(lhs).(*ast.IndexExpr); ok {
				if tv, known := check.info.Types[idx.X]; known && check.packedAddress(idx.X, tv.Type, "assign to an element of") {
					return Typ[Invalid]
				}
			}
			return x.typ
		}
	}
	check.errorf(x.Pos(), "cannot assign to %s (neither addressable nor a map index expression)", x.expr)
	return Typ[Invalid]
}

// assignVar assigns to the expression lhs. The value is x when it is not
// nil, and the expression rhs otherwise.
func (check *Checker) assignVar(lhs, rhs ast.Expr, x *operand, context string) {
	T := check.lhsVar(lhs) // nil for "_"
	if T != nil && !isValid(T) {
		if x != nil {
			x.mode = invalid
		} else {
			check.use(rhs)
		}
		return
	}
	if x == nil {
		if check.single && check.setsLength(lhs, rhs, T) {
			return // "a = a[:n]" for a dynamic array
		}
		x = new(operand)
		check.exprFor(x, rhs, T)
	}
	if T == nil && context == "assignment" {
		context = "assignment to _ identifier"
	}
	check.assignment(x, T, context)
	if T == nil && x.mode != invalid && isUntyped(x.typ) {
		check.updateExprType(x.expr, Default(x.typ), true)
	}
}

// isCall reports whether rhs is one call, which may have several results.
func isCall(rhs []ast.Expr) bool {
	if len(rhs) != 1 {
		return false
	}
	_, ok := unparenExpr(rhs[0]).(*ast.CallExpr)
	return ok
}

// initVars gives the variables lhs the values rhs: one value for each, or
// one call whose results are the values. In a return statement lhs are the
// results of the function and returnStmt is the statement.
func (check *Checker) initVars(lhs []*Var, rhs []ast.Expr, returnStmt *ast.ReturnStmt) {
	context := "assignment"
	if returnStmt != nil {
		context = "return statement"
	}
	typeAll := func() {
		for _, v := range lhs {
			if v.typ == nil {
				v.typ = Typ[Invalid]
			}
		}
	}

	give := func(v *Var, x *operand) {
		from := x.typ
		check.initVar(v, x, context)
		if returnStmt != nil && x.mode != invalid {
			check.returnedInterface(x, from, v.typ)
		}
	}

	l, r := len(lhs), len(rhs)
	if l == r && !isCall(rhs) {
		for i, v := range lhs {
			var x operand
			if returnStmt == nil {
				// "a, err := x, f()": the error of a function without
				// results is the value.
				check.takeError(rhs[i], 1)
			}
			check.exprFor(&x, rhs[i], v.typ)
			give(v, &x)
		}
		return
	}

	// "v, ok := x.(T)", "p, ok := new(T)".
	if returnStmt == nil {
		if values := check.commaOk(l, rhs); values != nil {
			for i, v := range lhs {
				give(v, values[i])
			}
			return
		}
	}

	// Otherwise the right side must be one expression with l values.
	if r != 1 {
		if check.use(rhs...) {
			if returnStmt != nil {
				check.returnError(returnStmt, lhs, check.operandsOf(rhs))
			} else {
				check.assignError(rhs, l, r)
			}
		}
		typeAll()
		return
	}

	if returnStmt == nil {
		check.takeError(rhs[0], l)
	}
	values := check.multiExpr(rhs[0])
	if len(values) == l {
		for i, v := range lhs {
			give(v, values[i])
		}
		return
	}
	if len(values) > 0 && values[0].mode != invalid || len(values) == 0 {
		if returnStmt != nil {
			check.returnError(returnStmt, lhs, values)
		} else {
			check.assignError(rhs, l, len(values))
		}
	}
	typeAll()
}

// assignVars assigns the values rhs to the expressions lhs.
func (check *Checker) assignVars(lhs, rhs []ast.Expr) {
	l, r := len(lhs), len(rhs)

	// One place and one value: the statement in which a dynamic array
	// can stand on both sides, "a = append(a, x)" and "a = a[:n]"
	// (dynamic.go).
	saved := check.single
	check.single = l == 1 && r == 1
	defer func() { check.single = saved }()
	if check.single && check.appendCall(rhs[0]) != nil {
		check.appendDst = lhs[0]
		check.assignVar(lhs[0], rhs[0], nil, "assignment")
		check.appendDst = nil
		return
	}

	if l == r && !isCall(rhs) {
		for i := range lhs {
			check.takeError(rhs[i], 1)
			check.assignVar(lhs[i], rhs[i], nil, "assignment")
		}
		return
	}

	// "v, ok = x.(T)", "p, ok = new(T)": the places first, as in any
	// assignment.
	if l == 2 && r == 1 && check.isCommaOk(rhs[0]) {
		values := check.commaOk(l, rhs)
		for i := range lhs {
			check.assignVar(lhs[i], nil, values[i], "assignment")
		}
		return
	}

	if r != 1 {
		okLHS := check.useLHS(lhs...)
		okRHS := check.use(rhs...)
		if okLHS && okRHS {
			check.assignError(rhs, l, r)
		}
		return
	}

	check.takeError(rhs[0], l)
	values := check.multiExpr(rhs[0])
	if len(values) == l {
		for i := range lhs {
			check.assignVar(lhs[i], nil, values[i], "assignment")
		}
		return
	}
	if len(values) > 0 && values[0].mode != invalid || len(values) == 0 {
		check.assignError(rhs, l, len(values))
	}
	check.useLHS(lhs...)
}

// useLHS checks the left sides of an assignment that has a mistake
// already, without counting them as uses. It reports whether they are
// fine.
func (check *Checker) useLHS(lhs ...ast.Expr) bool {
	ok := true
	for _, e := range lhs {
		if id, _ := unparenExpr(e).(*ast.Ident); id != nil && id.Name == "_" {
			continue
		}
		if !isValidOrNil(check.lhsVar(e)) {
			ok = false
		}
	}
	return ok
}

func isValidOrNil(t Type) bool { return t == nil || isValid(t) }

func measure(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return strconv.Itoa(n) + " " + unit + "s"
}

// assignError reports an assignment with l places and r values.
func (check *Checker) assignError(rhs []ast.Expr, l, r int) {
	vars := measure(l, "variable")
	vals := measure(r, "value")
	rhs0 := rhs[0]
	if len(rhs) == 1 {
		if call, _ := unparenExpr(rhs0).(*ast.CallExpr); call != nil {
			check.errorf(rhs0.Pos(), "assignment mismatch: %s but %s returns %s", vars, call.Fun, vals)
			return
		}
	}
	check.errorf(rhs0.Pos(), "assignment mismatch: %s but %s", vars, vals)
}

// typesSummary writes the types of a list of values in parentheses, for
// the messages about a wrong number of them.
func (check *Checker) typesSummary(types []Type) string {
	var b strings.Builder
	b.WriteByte('(')
	for i, t := range types {
		if i > 0 {
			b.WriteString(", ")
		}
		switch {
		case t == nil || !isValid(t):
			b.WriteString("unknown type")
		case isUntyped(t):
			// "untyped int" is said as "number", as Go's compiler does.
			if isNumeric(t) {
				b.WriteString("number")
			} else {
				b.WriteString(strings.TrimPrefix(t.(*Basic).name, "untyped "))
			}
		default:
			b.WriteString(check.typeString(t))
		}
	}
	b.WriteByte(')')
	return b.String()
}

func operandTypes(list []*operand) []Type {
	types := make([]Type, len(list))
	for i, x := range list {
		types[i] = x.typ
	}
	return types
}

func varTypes(list []*Var) []Type {
	types := make([]Type, len(list))
	for i, v := range list {
		types[i] = v.typ
	}
	return types
}

// returnError reports a return statement with the wrong number of values.
func (check *Checker) returnError(s *ast.ReturnStmt, lhs []*Var, rhs []*operand) {
	l, r := len(lhs), len(rhs)
	qualifier := "not enough"
	pos := s.Pos()
	if r > l {
		pos = rhs[l].Pos() // the first value too many
		qualifier = "too many"
	} else if r > 0 {
		pos = rhs[r-1].Pos() // the last value
	}
	check.errorf(pos, "%s return values: have %s, want %s", qualifier,
		check.typesSummary(operandTypes(rhs)), check.typesSummary(varTypes(lhs)))
}

// shortVarDecl checks "lhs := rhs": at least one name on the left is new,
// and the names that the block has already are assigned to (Go's rule).
// pos is the position of ":=".
func (check *Checker) shortVarDecl(pos source.Pos, lhs, rhs []ast.Expr) {
	scope := check.scope

	seen := map[string]bool{}
	lhsVars := make([]*Var, len(lhs))
	var newVars []*Var
	hasErr := false
	for i, e := range lhs {
		ident, _ := e.(*ast.Ident)
		if ident == nil {
			check.useLHS(e)
			check.errorf(e.Pos(), "non-name %s on left side of :=", e)
			hasErr = true
			continue
		}
		name := ident.Name
		if name != "_" {
			if seen[name] {
				check.errorf(e.Pos(), "%s repeated on left side of :=", name)
				hasErr = true
				continue
			}
			seen[name] = true
		}

		// A name of this very block is assigned to, not declared again.
		// Its scope has started when it is visible at the identifier.
		alt := scope.Lookup(name)
		if alt == nil || alt.scopePos() > ident.Pos() {
			alt = scope.typeParam(name) // a name of the block too
		}
		if alt != nil {
			check.recordUse(ident, alt)
			if obj, _ := alt.(*Var); obj != nil {
				lhsVars[i] = obj
				if !check.kept(ident, "assign to") {
					hasErr = true
				}
			} else {
				check.errorf(e.Pos(), "cannot assign to %s", name)
				hasErr = true
			}
			continue
		}

		obj := NewVar(ident.Pos(), check.pkg, name, nil)
		lhsVars[i] = obj
		if name != "_" {
			newVars = append(newVars, obj)
		}
		check.recordDef(ident, obj)
	}

	// A variable for every place that has a mistake.
	for i, obj := range lhsVars {
		if obj == nil {
			lhsVars[i] = NewVar(lhs[i].Pos(), check.pkg, "_", nil)
		}
	}

	check.initVars(lhsVars, rhs, nil)

	if len(newVars) == 0 && !hasErr {
		check.errorf(pos, "no new variables on left side of :=")
		return
	}

	// The new names are visible after the statement.
	scopePos := rhs[len(rhs)-1].End()
	for _, obj := range newVars {
		check.declare(scope, nil, obj, scopePos)
	}
}
