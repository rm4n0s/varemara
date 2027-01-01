package parser

import (
	"sort"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// What parseSimpleStmt may find besides a simple statement.
const (
	basic   = iota // nothing else
	labelOk        // a label
	rangeOk        // the range clause of a for statement
)

// expectRbrace expects the "}" of a block and returns its position, or
// NoPos when it is missing.
func (p *parser) expectRbrace() source.Pos {
	if p.tok != token.RBrace {
		p.errorExpected(p.pos, "'}'")
		return source.NoPos
	}
	pos := p.pos
	p.next()
	return pos
}

// parseBody parses the body of a function.
func (p *parser) parseBody() *ast.BlockStmt {
	lbrace := p.expect(token.LBrace)
	list := p.parseStmtList(false)
	rbrace := p.expectRbrace()
	return &ast.BlockStmt{Lbrace: lbrace, List: list, Rbrace: rbrace}
}

// parseBlockStmt parses a block that is a statement or the body of one.
func (p *parser) parseBlockStmt() *ast.BlockStmt {
	lbrace := p.expect(token.LBrace)
	if p.tok == token.Semicolon && lbrace == p.pos {
		// There is no "{": nothing was read, and what follows is not the
		// content of a block.
		return &ast.BlockStmt{Lbrace: lbrace}
	}
	list := p.parseStmtList(false)
	rbrace := p.expectRbrace()
	return &ast.BlockStmt{Lbrace: lbrace, List: list, Rbrace: rbrace}
}

// parseStmtList parses statements up to the "}" that ends their list. In
// a switch, "case" and "default" end it too; anywhere else they are a
// mistake, reported and skipped.
func (p *parser) parseStmtList(inSwitch bool) []ast.Stmt {
	var list []ast.Stmt
	for p.tok != token.RBrace && p.tok != token.EOF {
		if p.tok == token.Case || p.tok == token.Default {
			if inSwitch {
				break
			}
			pos := p.pos
			p.errorExpected(pos, "statement")
			p.next()
			p.skipStmt()
			list = append(list, &ast.BadStmt{From: pos, To: p.pos})
			continue
		}
		start := p.pos
		list = append(list, p.parseStmt())
		if p.pos == start {
			p.next() // a statement that read nothing: skip the token
		}
	}
	return list
}

// skipStmt skips what is left of a statement that cannot be parsed: to
// after the next ";" at the same depth of brackets, or to the "}" that ends
// the block around it (SPEC: the parser goes on with the next statement).
func (p *parser) skipStmt() {
	depth := 0
	for p.tok != token.EOF {
		switch p.tok {
		case token.LParen, token.LBrack, token.LBrace:
			depth++
		case token.RParen, token.RBrack:
			if depth > 0 {
				depth--
			}
		case token.RBrace:
			if depth == 0 {
				return
			}
			depth--
		case token.Semicolon:
			if depth == 0 {
				p.next()
				return
			}
		}
		p.next()
	}
}

func (p *parser) parseStmt() ast.Stmt {
	p.enter()
	defer func() { p.nestLev-- }()

	switch p.tok {
	case token.Const, token.Type, token.Var:
		return &ast.DeclStmt{Decl: p.parseGenDecl(false)}

	case
		// What an expression can start with.
		token.Ident, token.Int, token.Float, token.Imag, token.Rune, token.String, token.Func, token.LParen,
		token.LBrack, token.Struct, token.Map, token.Interface,
		token.Add, token.Sub, token.Mul, token.And, token.Xor, token.Not,
		token.Try, token.Context:
		s, _ := p.parseSimpleStmt(labelOk)
		// A labeled statement has read its own semicolon.
		if _, isLabeled := s.(*ast.LabeledStmt); !isLabeled {
			p.expectSemi()
		}
		return s

	case token.Defer:
		return p.parseDeferStmt()
	case token.Return:
		return p.parseReturnStmt()
	case token.Break, token.Continue, token.Fallthrough:
		return p.parseBranchStmt()
	case token.LBrace:
		s := p.parseBlockStmt()
		p.expectSemi()
		return s
	case token.If:
		return p.parseIfStmt()
	case token.Switch:
		return p.parseSwitchStmt()
	case token.For:
		return p.parseForStmt()
	case token.Fail:
		return p.parseFailStmt()
	case token.Grow:
		return p.parseGrowStmt()
	case token.Resume:
		return p.parseResumeStmt()

	case token.Semicolon:
		s := &ast.EmptyStmt{Semicolon: p.pos, Implicit: p.lit == "\n"}
		p.next()
		return s
	case token.RBrace:
		// A label just before the end of a block.
		return &ast.EmptyStmt{Semicolon: p.pos, Implicit: true}
	}

	pos := p.pos
	p.errorExpected(pos, "statement")
	p.skipStmt()
	return &ast.BadStmt{From: pos, To: p.pos}
}

// parseSimpleStmt parses an expression statement, an assignment, "x++",
// "x--" and, where mode allows, a labeled statement or the range clause of
// a for statement. isRange reports the latter: the statement is then an
// assignment whose right side is a unary expression with the operator
// token.Range.
func (p *parser) parseSimpleStmt(mode int) (s ast.Stmt, isRange bool) {
	x := p.parseExprList()

	switch p.tok {
	case token.Define, token.Assign,
		token.AddAssign, token.SubAssign, token.MulAssign, token.QuoAssign, token.RemAssign,
		token.AndAssign, token.OrAssign, token.XorAssign, token.ShlAssign, token.ShrAssign, token.AndNotAssign:
		pos, tok := p.pos, p.tok
		p.next()
		var y []ast.Expr
		if mode == rangeOk && p.tok == token.Range && (tok == token.Define || tok == token.Assign) {
			rangePos := p.pos
			p.next()
			y = []ast.Expr{&ast.UnaryExpr{OpPos: rangePos, Op: token.Range, X: p.parseExpr()}}
			isRange = true
		} else {
			y = p.parseExprList()
		}
		return &ast.AssignStmt{Lhs: x, TokPos: pos, Tok: tok, Rhs: y}, isRange
	}

	if len(x) > 1 {
		p.errorExpected(x[0].Pos(), "1 expression")
		// Go on with the first one.
	}

	switch p.tok {
	case token.Colon:
		colon := p.pos
		p.next()
		if label, isIdent := x[0].(*ast.Ident); mode == labelOk && isIdent {
			return &ast.LabeledStmt{Label: label, Colon: colon, Stmt: p.parseStmt()}, false
		}
		p.error(colon, "illegal label declaration")
		return &ast.BadStmt{From: x[0].Pos(), To: colon + 1}, false

	case token.Inc, token.Dec:
		s := &ast.IncDecStmt{X: x[0], TokPos: p.pos, Tok: p.tok}
		p.next()
		return s, false
	}
	return &ast.ExprStmt{X: x[0]}, false
}

// makeExpr returns the expression of the statement s, which stands where
// want is expected (a condition, the value of a switch).
func (p *parser) makeExpr(s ast.Stmt, want string) ast.Expr {
	if s == nil {
		return nil
	}
	if es, isExpr := s.(*ast.ExprStmt); isExpr {
		return es.X
	}
	found := "simple statement"
	if _, isAssign := s.(*ast.AssignStmt); isAssign {
		found = "assignment"
	}
	p.error(s.Pos(), "expected "+want+", found "+found+" (missing parentheses around composite literal?)")
	return &ast.BadExpr{From: s.Pos(), To: s.End()}
}

func (p *parser) parseDeferStmt() ast.Stmt {
	pos := p.expect(token.Defer)
	x := p.parseExpr()
	if t := unparen(x); t != x {
		p.error(x.Pos(), "expression in defer must not be parenthesized")
		x = t
	}
	switch x.(type) {
	case *ast.CallExpr, *ast.BadExpr:
	default:
		p.error(x.Pos(), "expression in defer must be a function call")
	}
	p.expectSemi()
	return &ast.DeferStmt{Defer: pos, Call: x}
}

func (p *parser) parseReturnStmt() *ast.ReturnStmt {
	pos := p.expect(token.Return)
	var results []ast.Expr
	if p.tok != token.Semicolon && p.tok != token.RBrace && p.tok != token.EOF {
		results = p.parseExprList()
	}
	p.expectSemi()
	return &ast.ReturnStmt{Return: pos, Results: results}
}

func (p *parser) parseBranchStmt() *ast.BranchStmt {
	s := &ast.BranchStmt{TokPos: p.pos, Tok: p.tok}
	p.next()
	if s.Tok != token.Fallthrough && p.tok == token.Ident {
		s.Label = p.parseIdent()
	}
	p.expectSemi()
	return s
}

// ----------------------------------------------------------------------------
// if, switch, for

// parseIfHeader parses what stands between "if" and the body: an optional
// simple statement and the condition.
func (p *parser) parseIfHeader() (init ast.Stmt, cond ast.Expr) {
	if p.tok == token.LBrace {
		p.error(p.pos, "missing condition in if statement")
		return nil, &ast.BadExpr{From: p.pos, To: p.pos}
	}

	prevLev := p.exprLev
	p.exprLev = -1
	defer func() { p.exprLev = prevLev }()

	if p.tok != token.Semicolon {
		if p.tok == token.Var {
			p.error(p.pos, "var declaration not allowed in if initializer")
			p.next()
		}
		init, _ = p.parseSimpleStmt(basic)
	}

	var condStmt ast.Stmt
	var semiPos source.Pos
	semiLit := ""
	if p.tok != token.LBrace {
		if p.tok == token.Semicolon {
			semiPos, semiLit = p.pos, p.lit
			p.next()
		} else {
			p.errorExpected(p.pos, "';'")
		}
		if p.tok != token.LBrace && p.tok != token.EOF {
			condStmt, _ = p.parseSimpleStmt(basic)
		}
	} else {
		condStmt = init
		init = nil
	}

	switch {
	case condStmt != nil:
		cond = p.makeExpr(condStmt, "boolean expression")
	case semiPos.IsValid() && semiLit == "\n":
		p.error(semiPos, "unexpected newline, expecting { after if clause")
	case semiPos.IsValid():
		p.error(semiPos, "missing condition in if statement")
	}
	if cond == nil {
		cond = &ast.BadExpr{From: p.pos, To: p.pos}
	}
	return init, cond
}

func (p *parser) parseIfStmt() *ast.IfStmt {
	p.enter()
	defer func() { p.nestLev-- }()

	pos := p.expect(token.If)
	init, cond := p.parseIfHeader()
	body := p.parseBlockStmt()

	var els ast.Stmt
	if p.tok == token.Else {
		p.next()
		switch p.tok {
		case token.If:
			els = p.parseIfStmt()
		case token.LBrace:
			els = p.parseBlockStmt()
			p.expectSemi()
		default:
			p.errorExpected(p.pos, "if statement or block")
			els = &ast.BadStmt{From: p.pos, To: p.pos}
		}
	} else {
		p.expectSemi()
	}
	return &ast.IfStmt{If: pos, Init: init, Cond: cond, Body: body, Else: els}
}

func (p *parser) parseCaseClause() *ast.CaseClause {
	pos := p.pos
	var list []ast.Expr
	if p.tok == token.Case {
		p.next()
		list = p.parseExprList() // expressions, or types in a type switch
	} else {
		p.expect(token.Default)
	}
	colon := p.expect(token.Colon)
	body := p.parseStmtList(true)
	return &ast.CaseClause{Case: pos, List: list, Colon: colon, Body: body}
}

// typeGuard returns the "x.(type)" of the header s of a switch, or nil when
// s is not the header of a type switch.
func (p *parser) typeGuard(s ast.Stmt) *ast.TypeAssertExpr {
	guard := func(x ast.Expr) *ast.TypeAssertExpr {
		a, ok := x.(*ast.TypeAssertExpr)
		if ok && a.Type == nil {
			return a
		}
		return nil
	}
	switch s := s.(type) {
	case *ast.ExprStmt:
		return guard(s.X)
	case *ast.AssignStmt:
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return nil
		}
		g := guard(s.Rhs[0])
		if g == nil {
			return nil
		}
		switch s.Tok {
		case token.Assign:
			p.error(s.TokPos, "expected ':=', found '='") // accepted
			return g
		case token.Define:
			return g
		}
	}
	return nil
}

func (p *parser) parseSwitchStmt() ast.Stmt {
	pos := p.expect(token.Switch)

	var s1, s2 ast.Stmt
	if p.tok != token.LBrace {
		prevLev := p.exprLev
		p.exprLev = -1
		if p.tok != token.Semicolon {
			s2, _ = p.parseSimpleStmt(basic)
		}
		if p.tok == token.Semicolon {
			p.next()
			s1 = s2
			s2 = nil
			if p.tok != token.LBrace && p.tok != token.EOF {
				s2, _ = p.parseSimpleStmt(basic)
			}
		}
		p.exprLev = prevLev
	}

	guard := p.typeGuard(s2)
	if guard != nil {
		delete(p.typeGuards, guard)
	}

	lbrace := p.expect(token.LBrace)
	var list []ast.Stmt
	for p.tok != token.RBrace && p.tok != token.EOF {
		if p.tok != token.Case && p.tok != token.Default {
			start := p.pos
			p.errorExpected(start, "case or default")
			p.skipStmt()
			if p.pos == start {
				p.next()
			}
			continue
		}
		list = append(list, p.parseCaseClause())
	}
	rbrace := p.expectRbrace()
	p.expectSemi()
	body := &ast.BlockStmt{Lbrace: lbrace, List: list, Rbrace: rbrace}

	if guard != nil {
		return &ast.TypeSwitchStmt{Switch: pos, Init: s1, Assign: s2, Body: body}
	}
	return &ast.SwitchStmt{Switch: pos, Init: s1, Tag: p.makeExpr(s2, "switch expression"), Body: body}
}

func (p *parser) parseForStmt() ast.Stmt {
	pos := p.expect(token.For)

	var s1, s2, s3 ast.Stmt
	isRange := false
	if p.tok != token.LBrace {
		prevLev := p.exprLev
		p.exprLev = -1
		if p.tok != token.Semicolon {
			if p.tok == token.Range {
				// "for range x": nothing on the left.
				rangePos := p.pos
				p.next()
				y := []ast.Expr{&ast.UnaryExpr{OpPos: rangePos, Op: token.Range, X: p.parseExpr()}}
				s2 = &ast.AssignStmt{Rhs: y}
				isRange = true
			} else {
				s2, isRange = p.parseSimpleStmt(rangeOk)
			}
		}
		if !isRange && p.tok == token.Semicolon {
			p.next()
			s1 = s2
			s2 = nil
			if p.tok != token.Semicolon && p.tok != token.LBrace && p.tok != token.EOF {
				s2, _ = p.parseSimpleStmt(basic)
			}
			// The second semicolon. The body is not skipped when it is
			// missing.
			if p.tok == token.Semicolon {
				p.next()
			} else {
				p.errorExpected(p.pos, "';'")
			}
			if p.tok != token.LBrace && p.tok != token.EOF {
				s3, _ = p.parseSimpleStmt(basic)
			}
		}
		p.exprLev = prevLev
	}

	body := p.parseBlockStmt()
	p.expectSemi()

	if isRange {
		as := s2.(*ast.AssignStmt)
		var key, value ast.Expr
		switch len(as.Lhs) {
		case 0:
		case 1:
			key = as.Lhs[0]
		case 2:
			key, value = as.Lhs[0], as.Lhs[1]
		default:
			p.errorExpected(as.Lhs[len(as.Lhs)-1].Pos(), "at most 2 expressions")
			return &ast.BadStmt{From: pos, To: body.End()}
		}
		// The right side is the one unary expression "range x".
		r := as.Rhs[0].(*ast.UnaryExpr)
		return &ast.RangeStmt{
			For: pos, Key: key, Value: value,
			TokPos: as.TokPos, Tok: as.Tok,
			Range: r.OpPos, X: r.X, Body: body,
		}
	}
	return &ast.ForStmt{For: pos, Init: s1, Cond: p.makeExpr(s2, "boolean or range expression"), Post: s3, Body: body}
}

// ----------------------------------------------------------------------------
// fail, grow, resume

// parseTagArgs parses what stands in the parentheses after a name in a
// fail or a grow statement: expressions, and pairs "key: value", which are
// returned as *ast.KeyValueExpr.
func (p *parser) parseTagArgs() (lparen source.Pos, args []ast.Expr, ellipsis, rparen source.Pos) {
	lparen = p.expect(token.LParen)
	p.exprLev++
	for p.tok != token.RParen && p.tok != token.EOF {
		start := p.pos
		x := p.parseExpr()
		if p.tok == token.Colon {
			colon := p.pos
			p.next()
			x = &ast.KeyValueExpr{Key: x, Colon: colon, Value: p.parseExpr()}
		}
		args = append(args, x)
		if p.tok == token.Ellipsis {
			if !ellipsis.IsValid() {
				ellipsis = p.pos
			}
			p.next()
		}
		if !p.listGoesOn("argument list", token.RParen, start) {
			break
		}
	}
	p.exprLev--
	rparen = p.expectClosing(token.RParen, "argument list")
	return lparen, args, ellipsis, rparen
}

// metaPairs turns the arguments after the message of a tag call into
// pairs. An argument that is not "name: value" is reported and left out.
func (p *parser) metaPairs(args []ast.Expr) []*ast.MetaPair {
	var pairs []*ast.MetaPair
	for _, arg := range args {
		kv, ok := arg.(*ast.KeyValueExpr)
		if !ok {
			p.error(arg.Pos(), "expected key: value")
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			p.error(kv.Key.Pos(), "the key of a pair is a name")
			continue
		}
		pairs = append(pairs, &ast.MetaPair{Key: key, Colon: kv.Colon, Value: kv.Value})
	}
	return pairs
}

// hasPair reports whether one of args is a pair.
func hasPair(args []ast.Expr) bool {
	for _, arg := range args {
		if _, ok := arg.(*ast.KeyValueExpr); ok {
			return true
		}
	}
	return false
}

// isString reports whether x is a string literal.
func isString(x ast.Expr) bool {
	lit, ok := x.(*ast.BasicLit)
	return ok && lit.Kind == token.String
}

// parseFailStmt parses "fail Tag("message", key: value, ...)" and "fail e"
// (SPEC §9.2). A name with parentheses after it makes an error when its
// first argument is a string literal or when one of its arguments is a
// pair; otherwise it is a call, the start of an expression, which the
// checker takes for an error when the name is a tag.
func (p *parser) parseFailStmt() ast.Stmt {
	pos := p.expect(token.Fail)
	s := &ast.FailStmt{Fail: pos}

	if p.tok != token.Ident {
		s.X = p.parseExpr()
		p.expectSemi()
		return s
	}
	name := p.parseIdent()
	if p.tok != token.LParen {
		s.X = p.parseBinaryExpr(p.parsePrimaryExpr(name), token.LowestPrec+1)
		p.expectSemi()
		return s
	}

	lparen, args, ellipsis, rparen := p.parseTagArgs()
	if hasPair(args) || len(args) > 0 && isString(args[0]) {
		call := &ast.TagCall{Tag: name, Lparen: lparen, Rparen: rparen}
		// The message is a literal or the name of a constant (SPEC §9.2): the
		// checker looks whether it is a constant string.
		if _, pair := args[0].(*ast.KeyValueExpr); !pair {
			call.Message = args[0]
			args = args[1:]
		} else {
			p.error(args[0].Pos(), "the message of an error comes first: fail Tag(\"message\", key: value)")
		}
		call.Pairs = p.metaPairs(args)
		if ellipsis.IsValid() {
			p.error(ellipsis, "unexpected ... in fail")
		}
		s.Call = call
		p.expectSemi()
		return s
	}

	// An ordinary call: "fail wrap(e)", "fail t.Join()".
	var x ast.Expr = &ast.CallExpr{Fun: name, Lparen: lparen, Args: args, Ellipsis: ellipsis, Rparen: rparen}
	s.X = p.parseBinaryExpr(p.parsePrimaryExpr(x), token.LowestPrec+1)
	p.expectSemi()
	return s
}

// parseGrowStmt parses "grow Tag(key: value, ...)" (SPEC §10.1).
func (p *parser) parseGrowStmt() ast.Stmt {
	pos := p.expect(token.Grow)
	if p.tok != token.Ident {
		p.errorExpected(p.pos, "tag name after grow")
		p.skipStmt()
		return &ast.BadStmt{From: pos, To: p.pos}
	}
	call := &ast.TagCall{Tag: p.parseIdent()}
	if p.tok != token.LParen {
		p.errorExpected(p.pos, "'('")
		p.skipStmt()
		return &ast.BadStmt{From: pos, To: p.pos}
	}
	var args []ast.Expr
	var ellipsis source.Pos
	call.Lparen, args, ellipsis, call.Rparen = p.parseTagArgs()
	if len(args) > 0 && isString(args[0]) {
		p.error(args[0].Pos(), "an outcome has no message: grow Tag(key: value)")
		args = args[1:]
	}
	call.Pairs = p.metaPairs(args)
	if ellipsis.IsValid() {
		p.error(ellipsis, "unexpected ... in grow")
	}
	p.expectSemi()
	return &ast.GrowStmt{Grow: pos, Call: call}
}

// parseResumeStmt parses "resume place { ... }" (SPEC §8.4).
func (p *parser) parseResumeStmt() ast.Stmt {
	pos := p.expect(token.Resume)
	var place ast.Expr
	if p.tok == token.LBrace {
		p.error(p.pos, "missing place in resume statement")
		place = &ast.BadExpr{From: p.pos, To: p.pos}
	} else {
		prevLev := p.exprLev
		p.exprLev = -1
		place = p.parseExpr()
		p.exprLev = prevLev
	}
	body := p.parseBlockStmt()
	p.expectSemi()
	return &ast.ResumeStmt{Resume: pos, Place: place, Body: body}
}

// reportTypeGuards reports every "x.(type)" that is not the header of a
// type switch.
func (p *parser) reportTypeGuards() {
	var list []*ast.TypeAssertExpr
	for g := range p.typeGuards {
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Lparen < list[j].Lparen })
	for _, g := range list {
		p.error(g.Lparen, "x.(type) can only be the header of a type switch")
	}
	p.typeGuards = nil
}
