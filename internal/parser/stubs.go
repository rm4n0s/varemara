package parser

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// This file holds what steps 1.6 and 1.7 replace: just enough of
// expressions and of function bodies for the declarations and types of step
// 1.5 to be parsed and tested.

// parseRhs parses an expression or a type. TODO(step 1.6): the real one.
func (p *parser) parseRhs() ast.Expr {
	return p.parseExprFrom(p.stubOperand())
}

// parseExprFrom parses the rest of a binary expression whose first operand
// is x. TODO(step 1.6): precedence; here every operator binds alike.
func (p *parser) parseExprFrom(x ast.Expr) ast.Expr {
	for p.tok.Precedence() > token.LowestPrec {
		pos, op := p.pos, p.tok
		p.next()
		x = &ast.BinaryExpr{X: x, OpPos: pos, Op: op, Y: p.stubOperand()}
	}
	return x
}

// parseRhsList parses expressions separated by commas.
func (p *parser) parseRhsList() []ast.Expr {
	list := []ast.Expr{p.parseRhs()}
	for p.tok == token.Comma {
		p.next()
		list = append(list, p.parseRhs())
	}
	return list
}

// stubOperand parses a literal, a name with selectors, "context" with
// selectors, a negated operand, or a type.
func (p *parser) stubOperand() ast.Expr {
	var x ast.Expr
	switch p.tok {
	case token.Int, token.Float, token.Rune, token.String:
		x = &ast.BasicLit{ValuePos: p.pos, Kind: p.tok, Value: p.lit}
		p.next()
		return x
	case token.Sub:
		pos := p.pos
		p.next()
		return &ast.UnaryExpr{OpPos: pos, Op: token.Sub, X: p.stubOperand()}
	case token.LParen:
		lparen := p.pos
		p.next()
		inner := p.parseRhs()
		return &ast.ParenExpr{Lparen: lparen, X: inner, Rparen: p.expect(token.RParen)}
	case token.Context:
		x = &ast.ContextExpr{Context: p.pos}
		p.next()
	case token.Ident:
		x = p.parseIdent()
	default:
		return p.parseType()
	}
	for p.tok == token.Period {
		p.next()
		x = &ast.SelectorExpr{X: x, Sel: p.parseIdent()}
	}
	return x
}

// parseBody skips a function body. TODO(step 1.7): parse the statements.
func (p *parser) parseBody() *ast.BlockStmt {
	body := &ast.BlockStmt{Lbrace: p.expect(token.LBrace)}
	depth := 1
	for p.tok != token.EOF {
		switch p.tok {
		case token.LBrace:
			depth++
		case token.RBrace:
			depth--
		}
		if depth == 0 {
			break
		}
		p.next()
	}
	p.dropDirectives()
	body.Rbrace = p.expect(token.RBrace)
	return body
}
