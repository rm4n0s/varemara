package parser

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// parseExpr parses an expression. Where a builtin takes a type
// ("make([]int, n)") or a conversion names one ("[4]byte(x)"), the type is
// an operand of the expression.
func (p *parser) parseExpr() ast.Expr {
	return p.parseBinaryExpr(nil, token.LowestPrec+1)
}

// parseExprList parses expressions separated by commas.
func (p *parser) parseExprList() []ast.Expr {
	list := []ast.Expr{p.parseExpr()}
	for p.tok == token.Comma {
		p.next()
		list = append(list, p.parseExpr())
	}
	return list
}

// parseBinaryExpr parses a binary expression whose operators bind at least
// as tightly as prec1. When x is not nil it is the first operand, already
// read.
func (p *parser) parseBinaryExpr(x ast.Expr, prec1 int) ast.Expr {
	if x == nil {
		x = p.parseUnaryExpr()
	}
	// "a + b + c + ..." makes a tree as deep as it is long: every operator
	// counts as a level, so that no walk of the tree is too deep.
	n := 0
	defer func() { p.nestLev -= n }()
	for {
		op, prec := p.tok, p.tok.Precedence()
		if prec < prec1 {
			return x
		}
		p.enter()
		n++
		pos := p.pos
		p.next()
		y := p.parseBinaryExpr(nil, prec+1)
		x = &ast.BinaryExpr{X: x, OpPos: pos, Op: op, Y: y}
	}
}

// parseUnaryExpr parses an operand with the unary operators before it.
// "try" is one of them and binds as "!" does (SPEC §9.1).
func (p *parser) parseUnaryExpr() ast.Expr {
	p.enter()
	defer func() { p.nestLev-- }()

	switch p.tok {
	case token.Add, token.Sub, token.Not, token.Xor, token.And:
		pos, op := p.pos, p.tok
		p.next()
		return &ast.UnaryExpr{OpPos: pos, Op: op, X: p.parseUnaryExpr()}

	case token.Mul:
		// A pointer type or the value a pointer points to.
		pos := p.pos
		p.next()
		return &ast.StarExpr{Star: pos, X: p.parseUnaryExpr()}

	case token.Try:
		pos := p.pos
		p.next()
		x := p.parseUnaryExpr()
		switch x.(type) {
		case *ast.CallExpr, *ast.BadExpr:
		default:
			p.error(x.Pos(), "the operand of try must be a call, as in try f(x)")
		}
		return &ast.TryExpr{Try: pos, X: x}
	}
	return p.parsePrimaryExpr(nil)
}

// parsePrimaryExpr parses an operand with what follows it: selectors,
// indexes, slices, type assertions, calls, the braces of a composite
// literal and the steps of a route literal. When x is not nil it is the
// operand, already read.
func (p *parser) parsePrimaryExpr(x ast.Expr) ast.Expr {
	if x == nil {
		x = p.parseOperand()
	}
	n := 0
	defer func() { p.nestLev -= n }()
	for {
		p.enter()
		n++
		switch p.tok {
		case token.Period:
			p.next()
			switch p.tok {
			case token.Ident:
				x = &ast.SelectorExpr{X: x, Sel: p.parseIdent()}
			case token.LParen:
				x = p.parseTypeAssertion(x)
			default:
				pos := p.pos
				p.errorExpected(pos, "selector or type assertion")
				x = &ast.SelectorExpr{X: x, Sel: &ast.Ident{NamePos: pos, Name: "_"}}
			}

		case token.LBrack:
			x = p.parseIndexOrSlice(x)

		case token.LParen:
			x = p.parseCall(x)

		case token.LBrace:
			// A composite literal or the start of a block. The operand may
			// be a type in parentheses, which is accepted and reported.
			t := unparen(x)
			switch t.(type) {
			case *ast.BadExpr, *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
				if p.exprLev < 0 {
					return x // the header of an if, for, switch or resume
				}
			case *ast.ArrayType, *ast.SliceType, *ast.DynamicArrayType, *ast.StructType, *ast.MapType:
				// Always the type of a literal.
			default:
				return x
			}
			if t != x {
				p.error(t.Pos(), "cannot parenthesize type in composite literal")
			}
			x = p.parseLiteralValue(x)

		case token.Route:
			return p.parseRouteLit(x)

		default:
			return x
		}
	}
}

// unparen returns x without the parentheses around it.
func unparen(x ast.Expr) ast.Expr {
	for {
		paren, ok := x.(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = paren.X
	}
}

// operandSync is where the parser goes on after something that is not an
// operand: at the end of an expression or at the start of a statement or
// of a declaration.
var operandSync = map[token.Kind]bool{
	token.Comma:       true,
	token.Colon:       true,
	token.Semicolon:   true,
	token.RParen:      true,
	token.RBrack:      true,
	token.RBrace:      true,
	token.Break:       true,
	token.Const:       true,
	token.Continue:    true,
	token.Defer:       true,
	token.Fallthrough: true,
	token.For:         true,
	token.If:          true,
	token.Return:      true,
	token.Switch:      true,
	token.Type:        true,
	token.Var:         true,
	token.Fail:        true,
	token.Grow:        true,
	token.Resume:      true,
	token.Import:      true,
}

// parseOperand parses a name, a literal, "context", an expression in
// parentheses, a function literal or a type.
func (p *parser) parseOperand() ast.Expr {
	switch p.tok {
	case token.Ident:
		return p.parseIdent()

	case token.Int, token.Float, token.Imag, token.Rune, token.String:
		x := &ast.BasicLit{ValuePos: p.pos, Kind: p.tok, Value: p.lit}
		p.next()
		return x

	case token.Context:
		x := &ast.ContextExpr{Context: p.pos}
		p.next()
		return x

	case token.LParen:
		lparen := p.pos
		p.next()
		p.exprLev++
		x := p.parseExpr() // a type may stand in parentheses too
		p.exprLev--
		rparen := p.expect(token.RParen)
		return &ast.ParenExpr{Lparen: lparen, X: x, Rparen: rparen}

	case token.Func:
		return p.parseFuncTypeOrLit()

	case token.LBrack, token.Struct, token.Map, token.Interface:
		return p.tryType()
	}

	pos := p.pos
	p.errorExpected(pos, "operand")
	p.advance(operandSync)
	return &ast.BadExpr{From: pos, To: p.pos}
}

// parseFuncTypeOrLit parses a function type, and a function literal when a
// body follows it.
func (p *parser) parseFuncTypeOrLit() ast.Expr {
	pos := p.expect(token.Func)
	typ := p.parseSignature()
	typ.Func = pos
	if p.tok != token.LBrace {
		return typ
	}
	p.exprLev++
	body := p.parseBody()
	p.exprLev--
	return &ast.FuncLit{Type: typ, Body: body}
}

// parseTypeAssertion parses "(T)" or "(type)" after "x.".
func (p *parser) parseTypeAssertion(x ast.Expr) ast.Expr {
	lparen := p.expect(token.LParen)
	var typ ast.Expr
	guard := p.tok == token.Type
	if guard {
		p.next() // the header of a type switch: no type
	} else {
		typ = p.parseType()
	}
	rparen := p.expect(token.RParen)
	a := &ast.TypeAssertExpr{X: x, Lparen: lparen, Type: typ, Rparen: rparen}
	if guard {
		p.typeGuards[a] = true
	}
	return a
}

// parseIndexOrSlice parses "[i]", "[A, B]", "[lo:hi]" or "[lo:hi:max]"
// after x. Whether "x[A]" indexes x or gives type arguments to it is known
// to the checker only.
func (p *parser) parseIndexOrSlice(x ast.Expr) ast.Expr {
	lbrack := p.expect(token.LBrack)
	if p.tok == token.RBrack {
		p.errorExpected(p.pos, "operand")
		rbrack := p.pos
		p.next()
		return &ast.IndexExpr{X: x, Lbrack: lbrack, Indices: []ast.Expr{&ast.BadExpr{From: rbrack, To: rbrack}}, Rbrack: rbrack}
	}

	p.exprLev++
	var args []ast.Expr
	var index [3]ast.Expr
	var colon [2]source.Pos
	if p.tok != token.Colon {
		index[0] = p.parseExpr()
	}
	ncolons := 0
	switch p.tok {
	case token.Colon:
		// A slice expression.
		for p.tok == token.Colon && ncolons < len(colon) {
			colon[ncolons] = p.pos
			ncolons++
			p.next()
			if p.tok != token.Colon && p.tok != token.RBrack && p.tok != token.EOF {
				index[ncolons] = p.parseExpr()
			}
		}
	case token.Comma:
		// Several type arguments.
		args = append(args, index[0])
		for p.tok == token.Comma {
			p.next()
			if p.tok != token.RBrack && p.tok != token.EOF {
				args = append(args, p.parseExpr())
			}
		}
	}
	p.exprLev--
	rbrack := p.expect(token.RBrack)

	if ncolons > 0 {
		slice3 := ncolons == 2
		if slice3 {
			if index[1] == nil {
				p.error(colon[0], "middle index required in 3-index slice")
				index[1] = &ast.BadExpr{From: colon[0] + 1, To: colon[1]}
			}
			if index[2] == nil {
				p.error(colon[1], "final index required in 3-index slice")
				index[2] = &ast.BadExpr{From: colon[1] + 1, To: rbrack}
			}
		}
		return &ast.SliceExpr{X: x, Lbrack: lbrack, Low: index[0], High: index[1], Max: index[2], Slice3: slice3, Rbrack: rbrack}
	}
	if args == nil {
		args = []ast.Expr{index[0]}
	}
	return &ast.IndexExpr{X: x, Lbrack: lbrack, Indices: args, Rbrack: rbrack}
}

// parseCall parses the arguments of a call or of a conversion. An argument
// may be a type: "make([]int, n)", "new(Orc, arena)".
func (p *parser) parseCall(fun ast.Expr) *ast.CallExpr {
	lparen := p.expect(token.LParen)
	p.exprLev++
	var list []ast.Expr
	var ellipsis source.Pos
	spread := 0 // the number of arguments up to the one with "..."
	for p.tok != token.RParen && p.tok != token.EOF {
		start := p.pos
		list = append(list, p.parseExpr())
		if p.tok == token.Ellipsis {
			if !ellipsis.IsValid() {
				ellipsis = p.pos
				spread = len(list)
			}
			p.next()
		}
		if !p.listGoesOn("argument list", token.RParen, start) {
			break
		}
	}
	if ellipsis.IsValid() && spread != len(list) {
		p.error(ellipsis, "... can only follow the last argument of a call")
	}
	p.exprLev--
	rparen := p.expectClosing(token.RParen, "argument list")
	return &ast.CallExpr{Fun: fun, Lparen: lparen, Args: list, Ellipsis: ellipsis, Rparen: rparen}
}

// parseLiteralValue parses the braces of a composite literal and what is
// in them. typ is nil for an element whose type is left out.
func (p *parser) parseLiteralValue(typ ast.Expr) ast.Expr {
	p.enter()
	defer func() { p.nestLev-- }()

	lbrace := p.expect(token.LBrace)
	var elts []ast.Expr
	p.exprLev++
	for p.tok != token.RBrace && p.tok != token.EOF {
		start := p.pos
		elts = append(elts, p.parseElement())
		if !p.listGoesOn("composite literal", token.RBrace, start) {
			break
		}
	}
	p.exprLev--
	rbrace := p.expectClosing(token.RBrace, "composite literal")
	return &ast.CompositeLit{Type: typ, Lbrace: lbrace, Elts: elts, Rbrace: rbrace}
}

// parseElement parses one element of a composite literal: a value, or a
// key and a value.
func (p *parser) parseElement() ast.Expr {
	x := p.parseValue()
	if p.tok == token.Colon {
		colon := p.pos
		p.next()
		x = &ast.KeyValueExpr{Key: x, Colon: colon, Value: p.parseValue()}
	}
	return x
}

// parseValue parses an expression, or a composite literal without its type.
func (p *parser) parseValue() ast.Expr {
	if p.tok == token.LBrace {
		return p.parseLiteralValue(nil)
	}
	return p.parseExpr()
}

// routeNames returns the identifiers of x when x is a step of a route as
// the parser sees it before the first "->": a name, two names with a
// period between them, or the function literal of a method, which is
// three.
func routeNames(x ast.Expr) []*ast.Ident {
	switch x := x.(type) {
	case *ast.Ident:
		return []*ast.Ident{x}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return []*ast.Ident{id, x.Sel}
		}
		// The function literal of a method: Type.Method.func1.
		if inner, ok := x.X.(*ast.SelectorExpr); ok && isLitName(x.Sel.Name) {
			if id, ok := inner.X.(*ast.Ident); ok {
				return []*ast.Ident{id, inner.Sel, x.Sel}
			}
		}
	}
	return nil
}

// isLitName reports whether name is the name that a function literal
// has in a route: func1, func2 (SPEC §8.1).
func isLitName(name string) bool {
	digits := strings.TrimPrefix(name, "func")
	if digits == name || digits == "" || digits[0] == '0' {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// parseRouteLit parses the rest of a route literal (SPEC §8.6): x is its
// first step and the current token is "->". The parser cannot tell
// "Type.Method" from "Func.Tag", so the last step keeps its names as they
// are written, up to three, and the checker decides. A function literal
// is told by its name: "Type.Method.func1" is a step anywhere, and the
// last step may have a tag after it.
func (p *parser) parseRouteLit(x ast.Expr) ast.Expr {
	first := routeNames(x)
	ok := first != nil
	if !ok {
		p.error(x.Pos(), "a step of a route is a name or Type.Name")
	}
	steps := []*ast.RouteStep{{Names: first}}
	end := p.pos
	for p.tok == token.Route {
		p.next()
		names := []*ast.Ident{p.parseIdent()}
		for p.tok == token.Period {
			p.next()
			names = append(names, p.parseIdent())
		}
		steps = append(steps, &ast.RouteStep{Names: names})
		end = names[len(names)-1].End()
	}
	for i, step := range steps {
		// A function literal of a method is three names, Type.Method.func1,
		// and may have a tag after them.
		most := 2
		if len(step.Names) > 2 && isLitName(step.Names[2].Name) {
			most = 3
		}
		switch {
		case i < len(steps)-1 && len(step.Names) > most:
			p.error(step.Names[most].Pos(), "only the last step of a route ends with a tag; the others are a name or Type.Name")
			ok = false
		case len(step.Names) > most+1:
			p.error(step.Names[most+1].Pos(), "the last step of a route is at most Type.Name.Tag")
			ok = false
		}
	}
	if !ok {
		return &ast.BadExpr{From: x.Pos(), To: end}
	}
	return &ast.RouteLit{Steps: steps}
}
