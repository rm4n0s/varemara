package parser

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// This file holds what step 1.7 replaces: function bodies are skipped.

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
