package parser

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// parseFile parses a whole file: the package clause, then declarations.
func (p *parser) parseFile() {
	f := p.tree

	f.Package = p.pos
	if p.tok == token.Package {
		f.Doc = p.leadComment
		f.Directives = p.takeFileDirectives()
		p.rejectEmbed(f.Directives)
		p.next()
		if p.tok == token.Ident && p.lit == "_" {
			p.error(p.pos, "invalid package name _")
		}
		f.Name = p.parseIdent()
		p.expectSemi()
	} else {
		// Nothing is read: the declarations that follow are parsed.
		p.errorExpected(p.pos, "'package'")
		f.Name = &ast.Ident{NamePos: p.pos, Name: "_"}
	}

	otherSeen := false // a declaration that is not an import was seen
	for p.tok != token.EOF {
		if p.head && p.tok != token.Import {
			return
		}
		start := p.pos
		decl := p.parseDecl()
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.Import {
			if otherSeen {
				p.error(gen.TokPos, "imports must appear before other declarations")
			}
			for _, spec := range gen.Specs {
				f.Imports = append(f.Imports, spec.(*ast.ImportSpec))
			}
		} else {
			otherSeen = true
		}
		f.Decls = append(f.Decls, decl)
		if p.pos == start && p.tok != token.EOF {
			p.next() // a declaration that read nothing: skip the token
		}
	}
	p.dropDirectives()
	p.reportTypeGuards()
	f.Comments = p.comments
}

func (p *parser) parseDecl() ast.Decl {
	switch p.tok {
	case token.Import, token.Const, token.Type, token.Var:
		return p.parseGenDecl(true)
	case token.Func:
		return p.parseFuncDecl()
	}
	pos := p.pos
	p.errorExpected(pos, "declaration")
	p.dropDirectives()
	p.advance(declStart)
	return &ast.BadDecl{From: pos, To: p.pos}
}

func (p *parser) rejectEmbed(list []*ast.Directive) {
	for _, d := range list {
		if d.Name == "embed" {
			p.error(d.Pos(), "//vare:embed requires one package variable without an initializer")
		}
	}
}

// parseGenDecl parses an import, const, type or var declaration: one spec,
// or a group of them in parentheses.
func (p *parser) parseGenDecl(top bool) *ast.GenDecl {
	decl := &ast.GenDecl{
		Doc:        p.leadComment,
		Directives: p.takeDirectives(),
		TokPos:     p.pos,
		Tok:        p.tok,
	}
	p.next()

	if !top || decl.Tok != token.Var || p.tok == token.LParen {
		p.rejectEmbed(decl.Directives)
	}
	if p.tok == token.LParen {
		decl.Lparen = p.pos
		p.next()
		for index := 0; p.tok != token.RParen && p.tok != token.EOF; index++ {
			start := p.pos
			doc := p.leadComment
			directives := p.takeDirectives()
			if decl.Tok != token.Import {
				p.rejectEmbed(directives)
			}
			decl.Specs = append(decl.Specs, p.parseSpec(decl.Tok, doc, directives, index))
			p.expectSemi()
			if p.pos == start {
				p.next() // a spec that read nothing: skip the token
			}
		}
		decl.Rparen = p.expect(token.RParen)
	} else {
		// The comment and the directives of a declaration without a group
		// are those of the GenDecl.
		decl.Specs = append(decl.Specs, p.parseSpec(decl.Tok, nil, nil, 0))
	}
	p.expectSemi()
	return decl
}

func (p *parser) parseSpec(keyword token.Kind, doc *ast.CommentGroup, directives []*ast.Directive, index int) ast.Spec {
	switch keyword {
	case token.Import:
		for _, d := range directives {
			p.strayDirective(d)
		}
		return p.parseImportSpec(doc)
	case token.Type:
		return p.parseTypeSpec(doc, directives)
	}
	return p.parseValueSpec(keyword, doc, directives, index)
}

func (p *parser) parseImportSpec(doc *ast.CommentGroup) *ast.ImportSpec {
	spec := &ast.ImportSpec{Doc: doc}
	switch p.tok {
	case token.Ident:
		spec.Name = p.parseIdent()
	case token.Period:
		spec.Name = &ast.Ident{NamePos: p.pos, Name: "."}
		p.next()
	}

	pos := p.pos
	path := ""
	if p.tok == token.String {
		path = p.lit
		p.next()
	} else if p.tok.IsLiteral() {
		p.error(pos, "import path must be a string")
		p.next()
	} else {
		p.error(pos, "missing import path; require quoted string")
		if !declStart[p.tok] {
			p.advance(exprEnd)
		}
	}
	spec.Path = &ast.BasicLit{ValuePos: pos, Kind: token.String, Value: path}
	return spec
}

// parseValueSpec parses one entry of a const or var declaration. index is
// its place in its group: a constant may leave out its value only after the
// first entry (it then repeats the one before, with iota).
func (p *parser) parseValueSpec(keyword token.Kind, doc *ast.CommentGroup, directives []*ast.Directive, index int) *ast.ValueSpec {
	pos := p.pos
	spec := &ast.ValueSpec{Doc: doc, Directives: directives, Names: p.parseIdentList()}
	if p.tok != token.Assign && p.tok != token.Semicolon && p.tok != token.RParen && p.tok != token.EOF {
		spec.Type = p.parseType()
	}
	if p.tok == token.Assign {
		p.next()
		spec.Values = p.parseExprList()
	}

	switch keyword {
	case token.Var:
		if spec.Type == nil && spec.Values == nil {
			p.error(pos, "missing variable type or initialization")
		}
	case token.Const:
		if spec.Values == nil && (index == 0 || spec.Type != nil) {
			p.error(pos, "missing constant value")
		}
	}
	return spec
}

// startsConstraint reports whether tok, after "type Name [ident", shows that
// the bracket holds type parameters and not the length of an array.
//
// "*" and "(" are not in the set: "type A [N * 2]int" and
// "type A [len(x)]int" are arrays. A type parameter whose constraint starts
// with a pointer is written "[P interface{ *T }]", and a constraint is not
// written in parentheses.
func startsConstraint(tok token.Kind) bool {
	switch tok {
	case token.Ident, token.LBrack, token.Struct, token.Func, token.Interface, token.Map, token.Tilde, token.Comma:
		return true
	}
	return false
}

func (p *parser) parseTypeSpec(doc *ast.CommentGroup, directives []*ast.Directive) *ast.TypeSpec {
	spec := &ast.TypeSpec{Doc: doc, Directives: directives, Name: p.parseIdent()}

	if p.tok == token.LBrack {
		// An array, slice or dynamic array type, or type parameters.
		lbrack := p.pos
		p.next()
		if p.tok != token.Ident {
			spec.Type = p.parseArrayType(lbrack, nil)
			return spec
		}
		x := p.parseIdent()
		switch {
		case p.tok == token.RBrack:
			// "[N]T" or "[dynamic]T"; a type parameter needs a constraint.
			spec.Type = p.parseArrayType(lbrack, x)
			return spec
		case startsConstraint(p.tok):
			spec.TypeParams = p.parseTypeParams(lbrack, x)
		default:
			// The identifier starts the expression of an array length.
			p.exprLev++
			length := p.parseBinaryExpr(p.parsePrimaryExpr(x), token.LowestPrec+1)
			p.exprLev--
			spec.Type = p.parseArrayType(lbrack, length)
			return spec
		}
	}

	if p.tok == token.Assign {
		spec.Assign = p.pos
		p.next()
	}
	spec.Type = p.parseType()
	return spec
}

func (p *parser) parseFuncDecl() *ast.FuncDecl {
	decl := &ast.FuncDecl{
		Doc:        p.leadComment,
		Directives: p.takeDirectives(),
	}
	p.rejectEmbed(decl.Directives)
	pos := p.expect(token.Func)

	if p.tok == token.LParen {
		decl.Recv = p.parseParameters()
	}
	decl.Name = p.parseIdent()

	if p.tok == token.LBrack {
		lbrack := p.pos
		p.next()
		decl.TypeParams = p.parseTypeParams(lbrack, nil)
		if decl.Recv != nil {
			p.error(lbrack, "a method cannot have type parameters of its own")
		}
	}

	if p.tok == token.LParen {
		decl.Type = p.parseSignature()
	} else {
		// No parameter list: the body, if there is one, is still parsed.
		p.errorExpected(p.pos, "'('")
		decl.Type = &ast.FuncType{Params: &ast.FieldList{Opening: p.pos, Closing: p.pos}}
	}
	decl.Type.Func = pos

	if p.tok == token.LBrace {
		decl.Body = p.parseBody()
	}
	p.expectSemi()
	return decl
}
