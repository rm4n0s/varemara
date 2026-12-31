package types

import (
	"go/constant"
	"sort"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// A stmtContext says what a statement may do where it stands.
type stmtContext uint

const (
	breakOk stmtContext = 1 << iota
	continueOk
	fallthroughOk
	finalSwitchCase
	inTypeSwitch
	inErrorSwitch
)

// A label is a labeled for or switch statement of the function being
// checked.
type label struct {
	name   string
	pos    source.Pos
	isLoop bool
	used   bool
}

// The labels of one function: all that are declared, and those around the
// statement being checked, innermost last.
type labelScope struct {
	declared map[string]*label
	stack    []*label
}

// funcBody checks the body of a function with the signature sig. decl is
// the package-level declaration it belongs to, for the dependencies.
func (check *Checker) funcBody(decl *declInfo, sig *Signature, body *ast.BlockStmt) {
	saved := check.context
	savedLabels := check.labels
	// The body of a function literal is part of the body around it.
	check.context = context{decl: decl, scope: sig.scope, sig: sig, generic: saved.generic}
	check.labels = &labelScope{declared: map[string]*label{}}
	defer func() {
		check.context = saved
		check.labels = savedLabels
	}()

	check.stmtList(0, body.List)

	if sig.results.Len() > 0 && !check.isTerminatingList(body.List, "") {
		pos := body.Rbrace
		if !pos.IsValid() {
			pos = body.Lbrace
		}
		check.errorf(pos, "missing return")
	}

	var unused []*label
	for _, l := range check.labels.declared {
		if !l.used {
			unused = append(unused, l)
		}
	}
	sort.Slice(unused, func(i, j int) bool { return unused[i].pos < unused[j].pos })
	for _, l := range unused {
		check.errorf(l.pos, "label %s defined and not used", l.name)
	}

	check.usage(sig.scope)
}

// usage reports the variables of scope and of the scopes inside it that
// are declared and never used.
func (check *Checker) usage(scope *Scope) {
	var unused []*Var
	var collect func(s *Scope)
	collect = func(s *Scope) {
		for _, obj := range s.elems {
			if v, ok := obj.(*Var); ok && !v.used {
				unused = append(unused, v)
			}
		}
		for _, child := range s.children {
			// A function literal reports its own variables.
			if !child.isFunc {
				collect(child)
			}
		}
	}
	collect(scope)
	sort.Slice(unused, func(i, j int) bool { return unused[i].pos < unused[j].pos })
	for _, v := range unused {
		check.errorf(v.pos, "declared and not used: %s", v.name)
	}
}

func (check *Checker) openScope(node ast.Node, comment string) {
	scope := NewScope(check.scope, node.Pos(), node.End(), comment)
	check.recordScope(node, scope)
	check.scope = scope
}

func (check *Checker) closeScope() {
	check.scope = check.scope.parent
}

// simpleStmt checks the statement of the header of an if, for or switch,
// which may be missing.
func (check *Checker) simpleStmt(s ast.Stmt) {
	if s != nil {
		check.stmt(0, s)
	}
}

func trimTrailingEmptyStmts(list []ast.Stmt) []ast.Stmt {
	for i := len(list); i > 0; i-- {
		if _, ok := list[i-1].(*ast.EmptyStmt); !ok {
			return list[:i]
		}
	}
	return nil
}

func (check *Checker) stmtList(ctxt stmtContext, list []ast.Stmt) {
	ok := ctxt&fallthroughOk != 0
	inner := ctxt &^ fallthroughOk
	list = trimTrailingEmptyStmts(list) // they do not count for fallthrough
	for i, s := range list {
		inner := inner
		if ok && i+1 == len(list) {
			inner |= fallthroughOk
		}
		check.stmt(inner, s)
	}
}

// stmt checks one statement.
func (check *Checker) stmt(ctxt stmtContext, s ast.Stmt) {
	// What is allowed at the end of a case is not allowed inside the
	// statements of the case.
	inner := ctxt &^ (fallthroughOk | finalSwitchCase | inTypeSwitch | inErrorSwitch)

	switch s := s.(type) {
	case *ast.BadStmt, *ast.EmptyStmt:
		// nothing

	case *ast.DeclStmt:
		check.declStmt(s.Decl)

	case *ast.LabeledStmt:
		check.labeledStmt(ctxt, s)

	case *ast.ExprStmt:
		if call := check.branchCall(s.X); call != nil {
			check.branchName(ctxt, call)
			return
		}
		// A call can stand as a statement; another expression would
		// compute a value that nothing uses.
		var x operand
		kind := check.rawExpr(&x, s.X)
		switch x.mode {
		case invalid:
		case builtin:
			check.errorf(x.Pos(), "%s must be called", &x)
		case typexpr:
			check.errorf(x.Pos(), "%s is not an expression", &x)
		default:
			if kind != statement {
				check.errorf(x.Pos(), "%s is not used", &x)
			}
		}

	case *ast.IncDecStmt:
		op := token.Add
		if s.Tok == token.Dec {
			op = token.Sub
		}
		var x operand
		check.expr(&x, s.X)
		if x.mode == invalid {
			return
		}
		if !isNumeric(x.typ) {
			check.errorf(s.X.Pos(), invalidOp+"%s%s (non-numeric type %s)", s.X, s.Tok.String(), x.typ)
			return
		}
		one := &ast.BasicLit{ValuePos: s.X.Pos(), Kind: token.Int, Value: "1"}
		check.binary(&x, nil, s.X, one, op, s.TokPos)
		if x.mode == invalid {
			return
		}
		check.assignVar(s.X, nil, &x, "assignment")

	case *ast.AssignStmt:
		switch s.Tok {
		case token.Define:
			check.shortVarDecl(s.TokPos, s.Lhs, s.Rhs)
		case token.Assign:
			check.assignVars(s.Lhs, s.Rhs)
		default:
			// An assignment operation: "x op= y".
			if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
				check.errorf(s.TokPos, "assignment operation %s requires single-valued expressions", s.Tok.String())
				check.use(s.Lhs...)
				check.use(s.Rhs...)
				return
			}
			var x operand
			check.binary(&x, nil, s.Lhs[0], s.Rhs[0], assignOp(s.Tok), s.TokPos)
			if x.mode == invalid {
				return
			}
			check.assignVar(s.Lhs[0], nil, &x, "assignment operation")
		}

	case *ast.DeferStmt:
		check.deferStmt(s)

	case *ast.ReturnStmt:
		check.returnStmt(s)

	case *ast.BranchStmt:
		check.branchStmt(ctxt, s)

	case *ast.BlockStmt:
		check.openScope(s, "block")
		check.stmtList(inner, s.List)
		check.closeScope()

	case *ast.IfStmt:
		check.openScope(s, "if")
		defer check.closeScope()

		check.simpleStmt(s.Init)
		var x operand
		check.expr(&x, s.Cond)
		if x.mode != invalid && !isBoolean(x.typ) {
			check.errorf(s.Cond.Pos(), "non-boolean condition in if statement")
		}
		check.finishCondition(&x)
		check.openScope(s.Body, "block")
		check.stmtList(inner, s.Body.List)
		check.closeScope()

		switch els := s.Else.(type) {
		case nil, *ast.BadStmt:
		case *ast.IfStmt, *ast.BlockStmt:
			check.stmt(inner, els)
		default:
			check.errorf(els.Pos(), "invalid else branch in if statement")
		}

	case *ast.SwitchStmt:
		check.switchStmt(inner, s)

	case *ast.TypeSwitchStmt:
		check.typeSwitchStmt(inner, s)

	case *ast.ForStmt:
		check.openScope(s, "for")
		defer check.closeScope()

		check.simpleStmt(s.Init)
		if s.Cond != nil {
			var x operand
			check.expr(&x, s.Cond)
			if x.mode != invalid && !isBoolean(x.typ) {
				check.errorf(s.Cond.Pos(), "non-boolean condition in for statement")
			}
			check.finishCondition(&x)
		}
		if post, _ := s.Post.(*ast.AssignStmt); post != nil && post.Tok == token.Define {
			check.errorf(post.Pos(), "cannot declare in post statement")
			check.use(post.Rhs...)
		} else {
			check.simpleStmt(s.Post)
		}
		check.openScope(s.Body, "block")
		check.stmtList(inner|breakOk|continueOk, s.Body.List)
		check.closeScope()

	case *ast.RangeStmt:
		check.rangeStmt(inner, s)
	case *ast.FailStmt:
		check.failStmt(s)
	case *ast.GrowStmt:
		check.growStmt(s)
	case *ast.ResumeStmt:
		check.resumeStmt(inner, s)

	default:
		check.errorf(s.Pos(), "unexpected statement")
	}
}

// finishCondition gives a condition without a type, such as "a < b", the
// type bool.
func (check *Checker) finishCondition(x *operand) {
	if x.mode != invalid && isUntyped(x.typ) && isBoolean(x.typ) {
		check.updateExprType(x.expr, Typ[Bool], true)
	}
}

// assignOp returns the operator of an assignment operation: + for +=.
func assignOp(tok token.Kind) token.Kind {
	switch tok {
	case token.AddAssign:
		return token.Add
	case token.SubAssign:
		return token.Sub
	case token.MulAssign:
		return token.Mul
	case token.QuoAssign:
		return token.Quo
	case token.RemAssign:
		return token.Rem
	case token.AndAssign:
		return token.And
	case token.OrAssign:
		return token.Or
	case token.XorAssign:
		return token.Xor
	case token.ShlAssign:
		return token.Shl
	case token.ShrAssign:
		return token.Shr
	case token.AndNotAssign:
		return token.AndNot
	}
	return token.Illegal
}

// labeledStmt checks a statement with a label. A label is for break and
// continue only (SPEC §7), so it stands on a for or a switch.
func (check *Checker) labeledStmt(ctxt stmtContext, s *ast.LabeledStmt) {
	name := s.Label.Name
	isLoop, isSwitch := false, false
	switch s.Stmt.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		isLoop = true
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		isSwitch = true
	}

	var l *label
	switch {
	case name == "_":
		check.errorf(s.Label.Pos(), "a label cannot be _")
	case check.labels.declared[name] != nil:
		check.errorf(s.Label.Pos(), "label %s already defined at %s", name, check.posString(check.labels.declared[name].pos))
	default:
		l = &label{name: name, pos: s.Label.Pos(), isLoop: isLoop}
		check.labels.declared[name] = l
		if !isLoop && !isSwitch {
			check.errorf(s.Label.Pos(), "label %s is not on a for or switch statement (a label is for break and continue)", name)
			l.used = true // one diagnostic for it
			l = nil
		}
	}

	if l != nil {
		check.labels.stack = append(check.labels.stack, l)
		defer func() { check.labels.stack = check.labels.stack[:len(check.labels.stack)-1] }()
	}
	check.stmt(ctxt, s.Stmt)
}

func (check *Checker) branchStmt(ctxt stmtContext, s *ast.BranchStmt) {
	if s.Label != nil {
		name := s.Label.Name
		word := s.Tok.String()
		var target *label
		for i := len(check.labels.stack) - 1; i >= 0; i-- {
			if check.labels.stack[i].name == name {
				target = check.labels.stack[i]
				break
			}
		}
		switch {
		case target == nil && check.labels.declared[name] != nil:
			// The label is not around this statement.
			check.labels.declared[name].used = true
			check.errorf(s.Label.Pos(), "invalid %s label %s", word, name)
		case target == nil:
			check.errorf(s.Label.Pos(), "%s label not defined: %s", word, name)
		case s.Tok == token.Continue && !target.isLoop:
			target.used = true
			check.errorf(s.Label.Pos(), "invalid continue label %s", name)
		default:
			target.used = true
		}
		return
	}

	switch s.Tok {
	case token.Break:
		if ctxt&breakOk == 0 {
			check.errorf(s.Pos(), "break is not in a loop or a switch")
		}
	case token.Continue:
		if ctxt&continueOk == 0 {
			check.errorf(s.Pos(), "continue is not in a loop")
		}
	case token.Fallthrough:
		if ctxt&fallthroughOk == 0 {
			msg := "fallthrough statement out of place"
			switch {
			case ctxt&finalSwitchCase != 0:
				msg = "cannot fallthrough final case in switch"
			case ctxt&inTypeSwitch != 0:
				msg = "cannot fallthrough in type switch"
			case ctxt&inErrorSwitch != 0:
				msg = "cannot fallthrough in a switch on an error"
			}
			check.errorf(s.Pos(), "%s", msg)
		}
	}
}

// switchStmt checks a switch on a value, or on true when it has none.
func (check *Checker) switchStmt(inner stmtContext, s *ast.SwitchStmt) {
	inner |= breakOk // continue stays allowed when a loop is around
	check.openScope(s, "switch")
	defer check.closeScope()

	check.simpleStmt(s.Init)
	var x operand
	if s.Tag != nil {
		check.expr(&x, s.Tag)
		// The value is assigned to a hidden variable, as a compiler does:
		// an untyped constant takes its default type.
		check.assignment(&x, nil, "switch expression")
		if x.mode != invalid && !Comparable(x.typ) && !hasNil(x.typ) {
			check.errorf(x.Pos(), "cannot switch on %s", &x)
			x.mode = invalid
		}
		if x.mode != invalid && isUntyped(x.typ) {
			check.updateExprType(x.expr, Default(x.typ), true)
			x.typ = Default(x.typ)
		}
	} else {
		// No value: the cases are conditions.
		x.mode = constant_
		x.typ = Typ[Bool]
		x.val = constant.MakeBool(true)
		x.expr = &ast.Ident{NamePos: s.Body.Lbrace, Name: "true"}
	}

	// At most one default.
	var first *ast.CaseClause
	for _, c := range s.Body.List {
		if clause, ok := c.(*ast.CaseClause); ok && clause.List == nil {
			if first != nil {
				check.errorf(clause.Pos(), "multiple defaults in switch (first at %s)", check.posString(first.Pos()))
			} else {
				first = clause
			}
		}
	}

	// A switch on an error: its cases are tags and routes (SPEC §9.5).
	onError := s.Tag != nil && x.mode != invalid && isErrorType(x.typ)
	seenErr := map[string]source.Pos{}

	seen := map[string][]seenCase{}
	for i, c := range s.Body.List {
		clause, ok := c.(*ast.CaseClause)
		if !ok {
			continue
		}
		if onError {
			check.errorCases(&x, clause.List, seenErr)
		} else {
			check.caseValues(&x, clause.List, seen)
		}
		check.openScope(clause, "case")
		ctxt := inner
		switch {
		case onError:
			ctxt |= inErrorSwitch
		case i+1 < len(s.Body.List):
			ctxt |= fallthroughOk
		default:
			ctxt |= finalSwitchCase
		}
		check.stmtList(ctxt, clause.Body)
		check.closeScope()
	}
}

// A seenCase is a constant case value that a switch has already.
type seenCase struct {
	pos source.Pos
	typ Type
}

// caseValues checks the values of one case against the value x of the
// switch, and reports a constant that the switch has twice.
func (check *Checker) caseValues(x *operand, values []ast.Expr, seen map[string][]seenCase) {
	for _, e := range values {
		var v operand
		check.expr(&v, e)
		if x.mode == invalid || v.mode == invalid {
			continue
		}
		check.convertUntyped(&v, x.typ)
		if v.mode == invalid {
			continue
		}
		// The comparison is checked with the case value first, so that a
		// mistake is reported there.
		res := v
		y := *x
		check.switchComparison(&res, &y)
		if res.mode == invalid {
			continue
		}
		if v.mode != constant_ {
			continue
		}
		key := v.val.ExactString()
		dup := false
		for _, prev := range seen[key] {
			if Identical(v.typ, prev.typ) {
				check.errorf(v.Pos(), "duplicate case %s in expression switch (previous case at %s)", &v, check.posString(prev.pos))
				dup = true
				break
			}
		}
		if !dup {
			seen[key] = append(seen[key], seenCase{v.Pos(), v.typ})
		}
	}
}

// switchComparison checks that the case value v can be compared with the
// value x of its switch.
func (check *Checker) switchComparison(v, x *operand) {
	ok, _ := check.assignableTo(v, x.typ)
	if !ok {
		ok, _ = check.assignableTo(x, v.typ)
	}
	cause := ""
	switch {
	case !ok:
		cause = check.sprintf("mismatched types %s and %s", check.nilOrType(v), check.nilOrType(x))
	case v.isNil() || x.isNil():
		typ := x.typ
		if x.isNil() {
			typ = v.typ
		}
		if !hasNil(typ) {
			cause = "operator == not defined on nil"
		}
	case !Comparable(v.typ):
		cause = check.incomparableCause(v.typ)
	case !Comparable(x.typ):
		cause = check.incomparableCause(x.typ)
	}
	if cause != "" {
		check.errorf(v.Pos(), "invalid case %s in switch on %s (%s)", v.expr, x.expr, cause)
		v.mode = invalid
		return
	}
	if v.mode != constant_ || x.mode != constant_ {
		check.updateExprType(v.expr, Default(v.typ), true)
	}
}

// returnStmt checks a return statement against the results of the
// function around it.
func (check *Checker) returnStmt(s *ast.ReturnStmt) {
	if check.sig == nil {
		check.use(s.Results...)
		return
	}
	res := check.sig.results
	if len(s.Results) == 0 && res.Len() > 0 && res.vars[0].name != "" {
		// A return without values in a function with named results: no
		// other object may hide a result here.
		for _, obj := range res.vars {
			if obj.name == "_" {
				continue
			}
			scope, alt := check.scope.LookupParent(obj.name, s.Pos())
			if alt != nil && alt != obj && scope == check.sig.scope {
				continue // the result has the name of a parameter or of another result: reported there
			}
			if alt != nil && alt != obj {
				check.errorf(s.Pos(), "result parameter %s not in scope at return (inner declaration at %s)", obj.name, check.posString(alt.Pos()))
			}
		}
		return
	}
	if len(s.Results) > 0 || res.Len() > 0 {
		var vars []*Var
		if res != nil {
			vars = res.vars
		}
		outer := check.returning
		check.returning = s.Results
		check.initVars(vars, s.Results, s)
		check.returning = outer
		check.returnedClosures(s)
		check.returnedAddress(s)
	}
}

// declStmt checks a const, var or type declaration in a function.
func (check *Checker) declStmt(d ast.Decl) {
	gen, ok := d.(*ast.GenDecl)
	if !ok {
		return // a BadDecl: the parser reported it
	}
	pkg := check.pkg
	var last *ast.ValueSpec
	for index, spec := range gen.Specs {
		directives := gen.Directives
		switch s := spec.(type) {
		case *ast.ValueSpec:
			directives = append(directives[:len(directives):len(directives)], s.Directives...)
		case *ast.TypeSpec:
			directives = append(directives[:len(directives):len(directives)], s.Directives...)
		}
		switch s := spec.(type) {
		case *ast.ImportSpec:
			check.errorf(s.Pos(), "an import stands at the top of a file")

		case *ast.ValueSpec:
			check.onlyStruct(directives, s.Pos())
			check.onlyFunc(directives, s.Pos())
			// The name is visible after its declaration (Go's rule).
			scopePos := s.End()
			switch gen.Tok {
			case token.Const:
				inherited := true
				switch {
				case s.Type != nil || len(s.Values) > 0:
					last = s
					inherited = false
				case last == nil:
					last = new(ast.ValueSpec)
				}
				lhs := make([]*Const, len(s.Names))
				for i, name := range s.Names {
					obj := NewConst(name.Pos(), pkg, name.Name, nil, constant.MakeInt64(int64(index)))
					lhs[i] = obj
					var init ast.Expr
					if i < len(last.Values) {
						init = last.Values[i]
					}
					check.constDecl(obj, last.Type, init, inherited)
				}
				check.arityMatch(s, last)
				for i, name := range s.Names {
					check.declare(check.scope, name, lhs[i], scopePos)
				}

			case token.Var:
				lhs0 := make([]*Var, len(s.Names))
				for i, name := range s.Names {
					lhs0[i] = NewVar(name.Pos(), pkg, name.Name, nil)
				}
				for i, obj := range lhs0 {
					var lhs []*Var
					var init ast.Expr
					switch len(s.Values) {
					case len(s.Names):
						init = s.Values[i]
					case 1:
						// One value for several variables: a call with
						// several results, evaluated once.
						lhs = lhs0
						init = s.Values[0]
					default:
						if i < len(s.Values) {
							init = s.Values[i]
						}
					}
					check.varDecl(obj, lhs, s.Type, init)
					if len(s.Values) == 1 {
						break
					}
				}
				if s.Type == nil || len(s.Values) > 0 {
					if len(s.Values) != 1 || len(s.Names) == 1 {
						check.arityMatch(s, nil)
					}
				}
				for i, name := range s.Names {
					if lhs0[i].typ == nil {
						lhs0[i].typ = Typ[Invalid]
					}
					check.declare(check.scope, name, lhs0[i], scopePos)
				}
			}

		case *ast.TypeSpec:
			check.onlyFunc(directives, s.Name.Pos())
			obj := NewTypeName(s.Name.Pos(), pkg, s.Name.Name, nil)
			// A type can use itself: its name is visible from the name on.
			check.declare(check.scope, s.Name, obj, s.Name.Pos())
			obj.setColor(grey + color(len(check.objPath)))
			check.objPath = append(check.objPath, obj)
			check.typeDecl(obj, &declInfo{tdecl: s, directives: directives})
			check.objPath = check.objPath[:len(check.objPath)-1]
			obj.setColor(black)
			if named, ok := obj.typ.(*Named); ok && !obj.alias {
				check.validType(named, nil)
			}
		}
	}
}
