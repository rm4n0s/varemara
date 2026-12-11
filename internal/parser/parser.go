package parser

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lexer"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// parser is a recursive-descent parser with one token of look-ahead, after
// Go's go/parser.
type parser struct {
	file  *source.File
	lex   *lexer.Lexer
	diags *source.Diagnostics

	// The current token.
	pos source.Pos
	tok token.Kind
	lit string

	comments    []*ast.CommentGroup // every comment of the file
	leadComment *ast.CommentGroup   // the comment directly above the current token, or nil
	directives  []*ast.Directive    // directives seen and not yet attached to a declaration

	// exprLev is below 0 while the header of an if, for, switch or resume
	// is parsed: there "T {" does not start a composite literal.
	exprLev int

	// reported holds the lines that already have a syntax error: the
	// parser reports one for a line, as Go's compiler does, because what
	// follows a mistake on its line is mostly a consequence of it.
	reported map[int]bool

	// To guarantee progress while skipping after an error.
	syncPos source.Pos
	syncCnt int

	// steps counts tokens read; it catches a parser that would never end.
	steps int
}

// ParseFile parses file, which must have been added to a source.Set, and
// returns its syntax tree. Syntax errors are added to diags; the tree of a
// file with errors is as complete as the parser could make it, with
// BadDecl, BadStmt and BadExpr nodes where it could not go on.
func ParseFile(file *source.File, diags *source.Diagnostics) *ast.File {
	p := &parser{
		file:     file,
		lex:      lexer.New(file, diags),
		diags:    diags,
		reported: map[int]bool{},
	}
	p.next()
	return p.parseFile()
}

// ----------------------------------------------------------------------------
// Tokens, comments and directives

// next0 reads the next token, comments and directives included.
func (p *parser) next0() {
	p.steps++
	if p.steps > 20*(p.file.Size()+100) {
		// The lexer returns EOF for ever, so a parser that loops without
		// reading a token is not caught here; one that reads too many is.
		panic("parser: no progress (a bug of the compiler)")
	}
	p.pos, p.tok, p.lit = p.lex.Next()
}

func (p *parser) line(pos source.Pos) int { return p.file.Line(pos) }

// consumeComment takes the current comment and returns it with the line it
// ends on.
func (p *parser) consumeComment() (comment *ast.Comment, endline int) {
	endline = p.line(p.pos)
	if strings.HasPrefix(p.lit, "/*") {
		endline += strings.Count(p.lit, "\n")
	}
	comment = &ast.Comment{Slash: p.pos, Text: p.lit}
	p.next0()
	return comment, endline
}

// consumeCommentGroup takes a run of comments in which each starts at most n
// lines after the one before ends, and returns it with the line it ends on.
func (p *parser) consumeCommentGroup(n int) (group *ast.CommentGroup, endline int) {
	var list []*ast.Comment
	endline = p.line(p.pos)
	for p.tok == token.Comment && p.line(p.pos) <= endline+n {
		var comment *ast.Comment
		comment, endline = p.consumeComment()
		list = append(list, comment)
	}
	group = &ast.CommentGroup{List: list}
	p.comments = append(p.comments, group)
	return group, endline
}

// directive turns the current token, a "//vare:" comment, into a node.
func (p *parser) directive() *ast.Directive {
	text := strings.TrimPrefix(p.lit, lexer.DirectivePrefix)
	name, args, _ := strings.Cut(text, " ")
	return &ast.Directive{Slash: p.pos, Name: name, Args: strings.TrimSpace(args), Text: p.lit}
}

// next reads the next token that is not a comment. Comments are collected;
// the group that ends on the line just above the new token (directives may
// stand between them) becomes p.leadComment. Directives are collected in
// p.directives until a declaration takes them.
func (p *parser) next() {
	p.leadComment = nil
	prev := p.pos
	p.next0()

	if p.tok != token.Comment && p.tok != token.Directive {
		return
	}
	if p.tok == token.Comment && prev.IsValid() && p.line(p.pos) == p.line(prev) {
		// A comment behind a token on its line belongs to that line.
		p.consumeCommentGroup(0)
	}
	var comment *ast.CommentGroup
	endline := -1
	for p.tok == token.Comment || p.tok == token.Directive {
		if p.tok == token.Directive {
			line := p.line(p.pos)
			if line != endline+1 {
				comment = nil
			}
			p.directives = append(p.directives, p.directive())
			endline = line
			p.next0()
			continue
		}
		comment, endline = p.consumeCommentGroup(1)
	}
	if comment != nil && endline+1 == p.line(p.pos) {
		p.leadComment = comment
	}
}

// takeDirectives returns the directives that stand directly above the
// declaration that starts at the current token. A directive that does not
// is a mistake.
func (p *parser) takeDirectives() []*ast.Directive {
	if len(p.directives) == 0 {
		return nil
	}
	list := p.directives
	p.directives = nil
	// Each directive must be followed, on the next line, by another one or
	// by the declaration.
	want := p.line(p.pos)
	for i := len(list) - 1; i >= 0; i-- {
		if p.line(list[i].Slash)+1 != want {
			for _, d := range list[:i+1] {
				p.error(d.Slash, "directive is not directly above a declaration")
			}
			return list[i+1:]
		}
		want = p.line(list[i].Slash)
	}
	return list
}

// dropDirectives reports the directives that no declaration can take.
func (p *parser) dropDirectives() {
	for _, d := range p.directives {
		p.error(d.Slash, "directive is not directly above a declaration")
	}
	p.directives = nil
}

// ----------------------------------------------------------------------------
// Diagnostics

// error reports a syntax error, at most one for a line.
func (p *parser) error(pos source.Pos, msg string) {
	line := p.line(pos)
	if p.reported[line] {
		return
	}
	p.reported[line] = true
	p.diags.Add(pos, "%s", msg)
}

// errorExpected reports that something else was expected at pos.
func (p *parser) errorExpected(pos source.Pos, what string) {
	msg := "expected " + what
	if pos == p.pos {
		msg += ", found " + p.found()
	}
	p.error(pos, msg)
}

// found describes the current token for a diagnostic.
func (p *parser) found() string {
	switch {
	case p.tok == token.Semicolon && p.lit == "\n":
		return "newline"
	case p.tok == token.EOF:
		return "end of file"
	case p.tok.IsLiteral() || p.tok == token.Illegal:
		return p.lit
	}
	return "'" + p.tok.String() + "'"
}

// expect reports an error when the current token is not tok, and reads the
// next token either way. It returns the position of the token it looked at.
func (p *parser) expect(tok token.Kind) source.Pos {
	pos := p.pos
	if p.tok != tok {
		p.errorExpected(pos, "'"+tok.String()+"'")
	}
	p.next() // always make progress
	return pos
}

// expectClosing is expect for a closing bracket of a list. When a newline
// stands where the bracket should, the message says what is usually wrong.
func (p *parser) expectClosing(tok token.Kind, context string) source.Pos {
	if p.tok != tok && p.tok == token.Semicolon && p.lit == "\n" {
		p.error(p.pos, "missing ',' before newline in "+context)
		p.next()
	}
	return p.expect(tok)
}

// got reads the next token when the current one is tok, and reports
// whether it was.
func (p *parser) got(tok token.Kind) bool {
	if p.tok == tok {
		p.next()
		return true
	}
	return false
}

// expectSemi expects the semicolon that ends a declaration or a statement.
// It is not needed before a closing parenthesis or brace.
func (p *parser) expectSemi() {
	if p.tok == token.RParen || p.tok == token.RBrace {
		return
	}
	switch p.tok {
	case token.Comma:
		// A common mistake; go on as if it were a semicolon.
		p.errorExpected(p.pos, "';'")
		p.next()
	case token.Semicolon:
		p.next()
	default:
		p.errorExpected(p.pos, "';'")
		p.advance(semiSync)
	}
}

// atComma reports whether a list goes on: at a comma, or at something that
// is neither the closing token nor the end of the file, in which case a
// comma is missing and is reported.
func (p *parser) atComma(context string, follow token.Kind) bool {
	if p.tok == token.Comma {
		return true
	}
	if p.tok != follow {
		msg := "missing ','"
		if p.tok == token.Semicolon && p.lit == "\n" {
			msg += " before newline"
		}
		p.error(p.pos, msg+" in "+context)
		return true // "insert" the comma and go on
	}
	return false
}

// advance skips tokens until one of the set to, or the end of the file. It
// makes sure that the parser cannot stay at one position for ever.
func (p *parser) advance(to map[token.Kind]bool) {
	for ; p.tok != token.EOF; p.next() {
		if to[p.tok] {
			// Return only when progress was made since the last time, or
			// at most 10 times at one position. Otherwise read on.
			if p.pos == p.syncPos && p.syncCnt < 10 {
				p.syncCnt++
				return
			}
			if p.pos > p.syncPos {
				p.syncPos = p.pos
				p.syncCnt = 0
				return
			}
		}
	}
}

// semiSync is where the parser goes on after a missing semicolon: at the
// start of a statement or of a declaration.
var semiSync = map[token.Kind]bool{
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
	token.Func:        true,
	token.Import:      true,
}

var declStart = map[token.Kind]bool{
	token.Import: true,
	token.Const:  true,
	token.Type:   true,
	token.Var:    true,
	token.Func:   true,
}

var exprEnd = map[token.Kind]bool{
	token.Comma:     true,
	token.Colon:     true,
	token.Semicolon: true,
	token.RParen:    true,
	token.RBrack:    true,
	token.RBrace:    true,
}

// ----------------------------------------------------------------------------
// Identifiers

// parseIdent parses an identifier. When there is none it reports the error
// and returns the identifier "_", so that the tree stays whole; it does not
// read the token, which is most often the one that should follow the
// missing name. A caller in a loop makes sure that the loop goes on.
func (p *parser) parseIdent() *ast.Ident {
	pos := p.pos
	name := "_"
	if p.tok == token.Ident {
		name = p.lit
		p.next()
	} else {
		p.errorExpected(pos, "'"+token.Ident.String()+"'")
	}
	return &ast.Ident{NamePos: pos, Name: name}
}

func (p *parser) parseIdentList() []*ast.Ident {
	list := []*ast.Ident{p.parseIdent()}
	for p.tok == token.Comma {
		p.next()
		list = append(list, p.parseIdent())
	}
	return list
}
