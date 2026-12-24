package parser

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// parseType parses a type. When there is none it reports the error and
// returns a BadExpr.
func (p *parser) parseType() ast.Expr {
	typ := p.tryType()
	if typ == nil {
		pos := p.pos
		p.errorExpected(pos, "type")
		p.advance(exprEnd)
		return &ast.BadExpr{From: pos, To: p.pos}
	}
	return typ
}

// tryType parses a type when the current token starts one, and returns nil
// otherwise.
func (p *parser) tryType() ast.Expr {
	p.enter()
	defer func() { p.nestLev-- }()

	switch p.tok {
	case token.Ident:
		typ := p.parseTypeName(nil)
		if p.tok == token.LBrack {
			typ = p.parseTypeInstance(typ)
		}
		return typ
	case token.LBrack:
		lbrack := p.expect(token.LBrack)
		return p.parseArrayType(lbrack, nil)
	case token.Struct:
		return p.parseStructType()
	case token.Mul:
		star := p.expect(token.Mul)
		return &ast.StarExpr{Star: star, X: p.parseType()}
	case token.Func:
		pos := p.expect(token.Func)
		typ := p.parseSignature()
		typ.Func = pos
		return typ
	case token.Interface:
		return p.parseInterfaceType()
	case token.Map:
		return p.parseMapType()
	case token.LParen:
		lparen := p.pos
		p.next()
		typ := p.parseType()
		rparen := p.expect(token.RParen)
		return &ast.ParenExpr{Lparen: lparen, X: typ, Rparen: rparen}
	}
	return nil
}

// parseTypeName parses a type name, simple or qualified by a package. When
// ident is not nil it is the first identifier, already read.
func (p *parser) parseTypeName(ident *ast.Ident) ast.Expr {
	if ident == nil {
		ident = p.parseIdent()
	}
	if p.tok == token.Period {
		p.next()
		return &ast.SelectorExpr{X: ident, Sel: p.parseIdent()}
	}
	return ident
}

// parseTypeInstance parses the type arguments of a generic type: the
// current token is "[".
func (p *parser) parseTypeInstance(typ ast.Expr) ast.Expr {
	lbrack := p.expect(token.LBrack)
	var list []ast.Expr
	for p.tok != token.RBrack && p.tok != token.EOF {
		start := p.pos
		list = append(list, p.parseType())
		if !p.listGoesOn("type argument list", token.RBrack, start) {
			break
		}
	}
	rbrack := p.expectClosing(token.RBrack, "type argument list")
	if len(list) == 0 {
		p.error(rbrack, "empty type argument list")
		return &ast.IndexExpr{X: typ, Lbrack: lbrack, Indices: []ast.Expr{&ast.BadExpr{From: rbrack, To: rbrack}}, Rbrack: rbrack}
	}
	return &ast.IndexExpr{X: typ, Lbrack: lbrack, Indices: list, Rbrack: rbrack}
}

// isDynamic reports whether x is the identifier "dynamic", which in the
// brackets of a type makes a dynamic array (SPEC §5).
func isDynamic(x ast.Expr) bool {
	id, ok := x.(*ast.Ident)
	return ok && id.Name == "dynamic"
}

// parseArrayType parses what follows the "[" of an array, slice or dynamic
// array type. When length is not nil it is the length, already read.
func (p *parser) parseArrayType(lbrack source.Pos, length ast.Expr) ast.Expr {
	if length == nil {
		switch p.tok {
		case token.RBrack:
			p.next()
			return &ast.SliceType{Lbrack: lbrack, Elt: p.parseType()}
		case token.Ellipsis:
			length = &ast.Ellipsis{Ellipsis: p.pos}
			p.next()
		default:
			p.exprLev++
			length = p.parseExpr()
			p.exprLev--
		}
	}
	if p.tok == token.Comma {
		// Something like "[P any, Q any]int": a type parameter list where
		// none can stand.
		p.error(p.pos, "unexpected comma; expecting ]")
		p.advance(map[token.Kind]bool{token.RBrack: true, token.Semicolon: true})
	}
	p.expect(token.RBrack)
	elt := p.parseType()
	if isDynamic(length) {
		return &ast.DynamicArrayType{Lbrack: lbrack, Elt: elt}
	}
	return &ast.ArrayType{Lbrack: lbrack, Len: length, Elt: elt}
}

func (p *parser) parseMapType() *ast.MapType {
	pos := p.expect(token.Map)
	p.expect(token.LBrack)
	key := p.parseType()
	p.expect(token.RBrack)
	value := p.parseType()
	return &ast.MapType{Map: pos, Key: key, Value: value}
}

// ----------------------------------------------------------------------------
// Structs

func (p *parser) parseStructType() *ast.StructType {
	pos := p.expect(token.Struct)
	lbrace := p.expect(token.LBrace)
	var list []*ast.Field
	for p.tok != token.RBrace && p.tok != token.EOF {
		if f := p.parseFieldDecl(); f != nil {
			list = append(list, f)
		}
	}
	rbrace := p.expect(token.RBrace)
	return &ast.StructType{
		Struct: pos,
		Fields: &ast.FieldList{Opening: lbrace, List: list, Closing: rbrace},
	}
}

// parseFieldDecl parses one line of a struct: names, a type and an optional
// tag, or an embedded field (SPEC §24.3): a field without a name, written
// as a type name T, or a pointer *T to one, with a package ("pkg.T") and
// with type arguments ("T[A]") as a type name has them. The field has no
// names then and its type is the one that is written; the checker finds
// the name that the field has.
func (p *parser) parseFieldDecl() *ast.Field {
	doc := p.leadComment
	start := p.pos
	f := &ast.Field{Doc: doc}

	switch p.tok {
	case token.Ident:
		names := p.parseIdentList()
		switch {
		case len(names) == 1 && (p.tok == token.Semicolon || p.tok == token.RBrace || p.tok == token.String):
			// "T" or "T `tag`" alone on a line.
			f.Type = names[0]
		case len(names) == 1 && p.tok == token.Period:
			f.Type = p.parseEmbeddedName(names[0])
		case len(names) == 1 && p.tok == token.LBrack:
			// "a [N]T" is a field, "T[A]" an embedded generic type.
			name, typ := p.parseArrayFieldOrTypeInstance(names[0])
			if name != nil {
				f.Names = names
			}
			f.Type = typ
		default:
			f.Names = names
			f.Type = p.parseType()
		}
	case token.Mul:
		f.Type = p.parseEmbeddedPointer(start)
	default:
		typ := p.tryType()
		if typ == nil {
			p.errorExpected(start, "field name")
			p.advance(map[token.Kind]bool{token.Semicolon: true, token.RBrace: true})
			p.got(token.Semicolon)
			return nil
		}
		if _, paren := typ.(*ast.ParenExpr); paren {
			p.error(start, "cannot parenthesize embedded type")
		} else {
			p.error(start, "embedded field type must be a type name or a pointer to one")
		}
		f.Type = typ
	}
	if p.tok == token.String {
		f.Tag = &ast.BasicLit{ValuePos: p.pos, Kind: token.String, Value: p.lit}
		p.next()
	}
	p.expectSemi()
	return f
}

// parseEmbeddedName parses the rest of an embedded type name that starts
// with the identifier ident, which is read already: "pkg.T", "T" and either
// with type arguments.
func (p *parser) parseEmbeddedName(ident *ast.Ident) ast.Expr {
	typ := p.parseTypeName(ident)
	if p.tok == token.LBrack {
		typ = p.parseTypeInstance(typ)
	}
	return typ
}

// parseEmbeddedPointer parses an embedded field that starts with "*", the
// current token. start is its position, where the mistakes are reported.
func (p *parser) parseEmbeddedPointer(start source.Pos) ast.Expr {
	p.enter()
	defer func() { p.nestLev-- }()

	star := p.expect(token.Mul)
	switch p.tok {
	case token.Ident:
		return &ast.StarExpr{Star: star, X: p.parseEmbeddedName(p.parseIdent())}
	case token.Mul:
		p.error(start, "embedded field type cannot be a pointer to a pointer")
		return &ast.StarExpr{Star: star, X: p.parseEmbeddedPointer(start)}
	case token.LParen:
		p.error(start, "cannot parenthesize embedded type")
	default:
		p.error(start, "embedded field type must be a type name or a pointer to one")
	}
	return &ast.StarExpr{Star: star, X: p.parseType()}
}

// ----------------------------------------------------------------------------
// Signatures

// param is one entry of a parameter list before it is known whether the
// list names its parameters.
type param struct {
	name     *ast.Ident // the identifier that starts the entry, or nil
	typ      ast.Expr   // the type that follows it, or nil
	ellipsis source.Pos
	variadic bool
	def      ast.Expr // the default value, or nil
}

// parseParamDecl parses one entry of a parameter list: "name", "name Type",
// "Type", "...Type" or "name ...Type", each with an optional "= value".
func (p *parser) parseParamDecl() param {
	var e param
	switch p.tok {
	case token.Ident:
		e.name = p.parseIdent()
		switch p.tok {
		case token.Period:
			// A qualified type name.
			e.typ = p.parseTypeName(e.name)
			e.name = nil
			if p.tok == token.LBrack {
				e.typ = p.parseTypeInstance(e.typ)
			}
		case token.LBrack:
			// "name []T", "name [N]T", or the generic type "Name[T]".
			e.name, e.typ = p.parseArrayFieldOrTypeInstance(e.name)
		case token.Ellipsis:
			e.ellipsis = p.pos
			e.variadic = true
			p.next()
			e.typ = p.parseType()
		case token.Comma, token.RParen, token.RBrack, token.Assign, token.Semicolon, token.EOF:
			// A name alone, or a type alone: the list decides.
		default:
			e.typ = p.parseType()
		}
	case token.Ellipsis:
		e.ellipsis = p.pos
		e.variadic = true
		p.next()
		e.typ = p.parseType()
	default:
		e.typ = p.parseType()
	}
	if p.tok == token.Assign {
		p.next()
		e.def = p.parseExpr()
	}
	return e
}

// parseArrayFieldOrTypeInstance decides, for "x [" in a parameter list,
// between a parameter x of an array, slice or dynamic array type and the
// type x[...] of an unnamed parameter.
func (p *parser) parseArrayFieldOrTypeInstance(x *ast.Ident) (*ast.Ident, ast.Expr) {
	lbrack := p.expect(token.LBrack)
	if p.tok == token.RBrack {
		p.next()
		return x, &ast.SliceType{Lbrack: lbrack, Elt: p.parseType()}
	}
	if p.tok == token.Ellipsis {
		return x, p.parseArrayType(lbrack, nil)
	}

	var args []ast.Expr
	p.exprLev++
	for p.tok != token.RBrack && p.tok != token.EOF {
		start := p.pos
		args = append(args, p.parseExpr())
		if !p.listGoesOn("type argument list", token.RBrack, start) {
			break
		}
	}
	p.exprLev--
	rbrack := p.expectClosing(token.RBrack, "type argument list")

	if len(args) == 0 {
		return x, &ast.SliceType{Lbrack: lbrack, Elt: p.parseType()}
	}
	if len(args) == 1 {
		// An element type after the bracket makes it an array.
		if elt := p.tryType(); elt != nil {
			if isDynamic(args[0]) {
				return x, &ast.DynamicArrayType{Lbrack: lbrack, Elt: elt}
			}
			return x, &ast.ArrayType{Lbrack: lbrack, Len: args[0], Elt: elt}
		}
	}
	return nil, &ast.IndexExpr{X: x, Lbrack: lbrack, Indices: args, Rbrack: rbrack}
}

// parseParameterList parses the entries of a parameter, result or type
// parameter list up to closing, and groups them into fields. In a type
// parameter list every entry is "names constraint".
func (p *parser) parseParameterList(closing token.Kind, typeParams bool) []*ast.Field {
	context := "parameter list"
	if typeParams {
		context = "type parameter list"
	}

	var entries []param
	named := 0 // entries with a name and a type
	for p.tok != closing && p.tok != token.EOF {
		start := p.pos
		var e param
		if typeParams {
			e = p.parseTypeParamDecl()
		} else {
			e = p.parseParamDecl()
		}
		if e.name != nil && e.typ != nil {
			named++
		}
		entries = append(entries, e)
		if !p.listGoesOn(context, closing, start) {
			break
		}
	}
	if len(entries) == 0 {
		return nil
	}

	if named == 0 {
		// Every entry is a type: a name alone is the name of a type.
		var fields []*ast.Field
		for _, e := range entries {
			typ := e.typ
			if typ == nil {
				typ = e.name
			}
			if e.def != nil {
				p.error(e.def.Pos(), "a parameter with a default value needs a name")
			}
			if typeParams {
				p.error(typ.Pos(), "type parameter needs a constraint")
			}
			fields = append(fields, &ast.Field{Type: typ, Ellipsis: e.ellipsis, Variadic: e.variadic, Default: e.def})
		}
		return fields
	}

	// The list names its parameters: a name alone is grouped with the next
	// entry that has a type ("a, b int").
	var fields []*ast.Field
	var names []*ast.Ident
	for _, e := range entries {
		switch {
		case e.name != nil && e.typ == nil:
			if e.def != nil {
				p.error(e.name.Pos(), "a parameter with a default value needs a type")
			}
			names = append(names, e.name)
		case e.name != nil:
			names = append(names, e.name)
			fields = append(fields, &ast.Field{Names: names, Type: e.typ, Ellipsis: e.ellipsis, Variadic: e.variadic, Default: e.def})
			names = nil
		default:
			// A type without a name among named parameters.
			p.error(e.typ.Pos(), "mixed named and unnamed parameters")
			if names != nil {
				fields = append(fields, &ast.Field{Names: names})
				names = nil
			}
			fields = append(fields, &ast.Field{Type: e.typ, Ellipsis: e.ellipsis, Variadic: e.variadic, Default: e.def})
		}
	}
	if names != nil {
		// Names at the end with no type: "func(a, b int, c)".
		if typeParams {
			p.error(names[0].Pos(), "type parameter needs a constraint")
		} else {
			p.error(names[0].Pos(), "mixed named and unnamed parameters")
		}
		fields = append(fields, &ast.Field{Names: names})
	}
	return fields
}

// parseTypeParamDecl parses one entry of a type parameter list: a name, and
// a constraint unless a comma follows ("T, U any").
func (p *parser) parseTypeParamDecl() param {
	var e param
	e.name = p.parseIdent()
	if p.tok != token.Comma && p.tok != token.RBrack {
		e.typ = p.parseConstraint()
	}
	return e
}

// parseConstraint parses a constraint: a type, or a list of types joined by
// "|", each of which may start with "~" (SPEC §5.3).
func (p *parser) parseConstraint() ast.Expr {
	return p.parseUnion(p.parseConstraintTerm())
}

// parseUnion parses the "|" and the types behind the first one of a list, x. As
// in parseBinaryExpr every "|" counts as a level: the tree is as deep as the
// list is long.
func (p *parser) parseUnion(x ast.Expr) ast.Expr {
	n := 0
	defer func() { p.nestLev -= n }()
	for p.tok == token.Or {
		p.enter()
		n++
		pos := p.pos
		p.next()
		y := p.parseConstraintTerm()
		x = &ast.BinaryExpr{X: x, OpPos: pos, Op: token.Or, Y: y}
	}
	return x
}

func (p *parser) parseConstraintTerm() ast.Expr {
	if p.tok == token.Tilde {
		pos := p.pos
		p.next()
		return &ast.UnaryExpr{OpPos: pos, Op: token.Tilde, X: p.parseType()}
	}
	return p.parseType()
}

func (p *parser) parseParameters() *ast.FieldList {
	if p.tok != token.LParen {
		// No list at all: nothing is read, what follows is most often the
		// body.
		p.errorExpected(p.pos, "'('")
		return &ast.FieldList{Opening: p.pos, Closing: p.pos}
	}
	lparen := p.expect(token.LParen)
	list := p.parseParameterList(token.RParen, false)
	rparen := p.expectClosing(token.RParen, "parameter list")
	return &ast.FieldList{Opening: lparen, List: list, Closing: rparen}
}

// parseTypeParams parses "[T any, U comparable]" after its "[". When first
// is not nil it is the first name, already read.
func (p *parser) parseTypeParams(lbrack source.Pos, first *ast.Ident) *ast.FieldList {
	var list []*ast.Field
	if first != nil {
		// Finish the entry that starts with first, then the rest.
		names := []*ast.Ident{first}
		for p.tok == token.Comma {
			p.next()
			if p.tok != token.Ident {
				break // "[T,]": the constraint is missing
			}
			names = append(names, p.parseIdent())
		}
		f := &ast.Field{Names: names}
		if p.tok != token.RBrack {
			f.Type = p.parseConstraint()
		} else {
			p.error(names[0].Pos(), "type parameter needs a constraint")
		}
		list = append(list, f)
		if p.tok == token.Comma {
			p.next()
		}
	}
	list = append(list, p.parseParameterList(token.RBrack, true)...)
	rbrack := p.expectClosing(token.RBrack, "type parameter list")
	if len(list) == 0 {
		p.error(rbrack, "empty type parameter list")
	}
	return &ast.FieldList{Opening: lbrack, List: list, Closing: rbrack}
}

// parseResult parses the result of a signature: a parenthesized list, a
// single type, or nothing.
func (p *parser) parseResult() *ast.FieldList {
	if p.tok == token.LParen {
		return p.parseParameters()
	}
	if typ := p.tryType(); typ != nil {
		return &ast.FieldList{List: []*ast.Field{{Type: typ}}}
	}
	return nil
}

// parseTagList parses the tags after cant or grows: identifiers separated
// by commas, on the line of the keyword.
func (p *parser) parseTagList() []*ast.Ident {
	var tags []*ast.Ident
	for p.tok == token.Ident {
		tags = append(tags, p.parseIdent())
		if p.tok != token.Comma {
			break
		}
		p.next()
		if p.tok != token.Ident {
			p.errorExpected(p.pos, "tag name")
		}
	}
	return tags
}

// parseSignature parses parameters, a result, cant and grows (SPEC §6). The
// "func" before it, if any, was read by the caller.
func (p *parser) parseSignature() *ast.FuncType {
	typ := &ast.FuncType{}
	typ.Params = p.parseParameters()
	typ.Results = p.parseResult()
	if p.tok == token.Grows && typ.Cant == nil {
		typ.Grows = p.parseGrows()
		if p.tok == token.Cant {
			p.error(p.pos, "cant must come before grows")
		}
	}
	if p.tok == token.Cant {
		pos := p.pos
		p.next()
		typ.Cant = &ast.CantClause{Cant: pos, Tags: p.parseTagList()}
	}
	if p.tok == token.Grows {
		if typ.Grows != nil {
			p.error(p.pos, "grows is written twice")
		}
		typ.Grows = p.parseGrows()
	}
	if p.tok == token.Cant {
		p.error(p.pos, "cant is written twice")
		p.next()
		p.parseTagList()
	}
	return typ
}

func (p *parser) parseGrows() *ast.GrowsClause {
	pos := p.expect(token.Grows)
	tags := p.parseTagList()
	if len(tags) == 0 {
		p.errorExpected(p.pos, "tag name after grows")
	}
	return &ast.GrowsClause{Grows: pos, Tags: tags}
}

// ----------------------------------------------------------------------------
// Interfaces

func (p *parser) parseInterfaceType() *ast.InterfaceType {
	pos := p.expect(token.Interface)
	lbrace := p.expect(token.LBrace)
	var list []*ast.Field
	for p.tok != token.RBrace && p.tok != token.EOF {
		start := p.pos
		list = append(list, p.parseInterfaceElem())
		p.expectSemi()
		if p.pos == start {
			p.next() // an element that read nothing: skip the token
		}
	}
	rbrace := p.expect(token.RBrace)
	return &ast.InterfaceType{
		Interface: pos,
		Methods:   &ast.FieldList{Opening: lbrace, List: list, Closing: rbrace},
	}
}

// parseInterfaceElem parses a method, an embedded interface, or a list of
// types of a constraint.
func (p *parser) parseInterfaceElem() *ast.Field {
	doc := p.leadComment
	if p.tok == token.Ident {
		name := p.parseIdent()
		if p.tok == token.LParen {
			return &ast.Field{Doc: doc, Names: []*ast.Ident{name}, Type: p.parseSignature()}
		}
		// An embedded interface or the first type of a list.
		typ := p.parseTypeName(name)
		if p.tok == token.LBrack {
			typ = p.parseTypeInstance(typ)
		}
		return &ast.Field{Doc: doc, Type: p.parseUnion(typ)}
	}
	return &ast.Field{Doc: doc, Type: p.parseConstraint()}
}
