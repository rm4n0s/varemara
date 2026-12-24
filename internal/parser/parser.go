package parser

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lexer"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// parser is a recursive-descent parser with one token of look-ahead, after
// Go's go/parser.
type parser struct {
	head  bool // stop behind the imports (ParseImports)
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

	// lastLine is the line of the token before the current one.
	lastLine int

	// tokBad says that the lexer reported a mistake in the current token.
	tokBad bool

	// lexed holds the positions that have a diagnostic of the lexer. The
	// parser adds none there, so that a position never has two.
	lexed map[source.Pos]bool

	// reported holds the lines that already have a syntax error: the
	// parser reports one for a line, as Go's compiler does, because what
	// follows a mistake on its line is mostly a consequence of it.
	reported map[int]bool

	// To guarantee progress while skipping after an error.
	syncPos source.Pos
	syncCnt int

	// steps counts tokens read; it catches a parser that would never end.
	steps int

	// nestLev is how deep the parser is in nested expressions, types and
	// statements.
	nestLev int

	tree *ast.File // the file being parsed, for ParseFile after a bailout

	// typeGuards holds every "x.(type)" that was parsed and is not yet
	// known to be the header of a type switch.
	typeGuards map[*ast.TypeAssertExpr]bool
}

// maxNestLev is the deepest nesting the parser accepts, as in Go's parser.
// Beyond it the parser gives up on the file: a deeper tree would overflow
// the stack of the compiler somewhere.
const maxNestLev = 100000

// bailout is the panic that ends the parsing of a file early.
type bailout struct{}

// enter goes one level deeper; the caller takes the level back.
func (p *parser) enter() {
	p.nestLev++
	if p.nestLev > maxNestLev {
		p.reported = map[int]bool{} // this one is always said
		p.error(p.pos, "exceeded max nesting depth")
		panic(bailout{})
	}
}

// ParseFile parses file, which must have been added to a source.Set, and
// returns its syntax tree. Syntax errors are added to diags; the tree of a
// file with errors is as complete as the parser could make it, with
// BadDecl, BadStmt and BadExpr nodes where it could not go on.
func ParseFile(file *source.File, diags *source.Diagnostics) *ast.File {
	return parseTree(file, diags, false)
}

// ParseImports returns the import paths of file in the order of the source,
// and reads no further than the last import declaration at the head of the
// file. What is wrong in the file is left out: ParseFile reports it.
func ParseImports(file *source.File) []string {
	var paths []string
	for _, spec := range parseTree(file, &source.Diagnostics{}, true).Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

// parseTree is ParseFile; with head it stops at the first declaration that is
// no import.
func parseTree(file *source.File, diags *source.Diagnostics, head bool) (tree *ast.File) {
	p := &parser{
		head:     head,
		file:     file,
		lex:      lexer.New(file, diags),
		diags:    diags,
		reported: map[int]bool{},

		typeGuards: map[*ast.TypeAssertExpr]bool{},
	}
	defer func() {
		e := recover()
		if e == nil {
			return
		}
		if _, ok := e.(bailout); !ok {
			panic(e)
		}
		// The file is nested too deeply: what was parsed before is kept.
		tree = p.tree
		tree.Comments = p.comments
	}()
	p.tree = &ast.File{
		Package:   file.Pos(0),
		Name:      &ast.Ident{NamePos: file.Pos(0), Name: "_"},
		FileStart: file.Pos(0),
		FileEnd:   file.Pos(file.Size()),
	}
	p.next()
	p.parseFile()
	return p.tree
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
	before := p.diags.Len()
	p.pos, p.tok, p.lit = p.lex.Next()
	p.tokBad = p.diags.Len() > before
	if p.tokBad {
		if p.lexed == nil {
			p.lexed = map[source.Pos]bool{}
		}
		for _, d := range p.diags.List()[before:] {
			p.lexed[d.Pos] = true
		}
	}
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
	if prev.IsValid() {
		p.lastLine = p.line(prev)
	}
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

// buildDirective is the name of the line that says for which builds a file is
// (SPEC §24.4). It stands before the package clause, with or without empty lines
// behind it.
const buildDirective = "build"

// takeFileDirectives returns the directives of the file, in their order: the
// lines //vare:build before the package clause, which starts at the current
// token, and the directives that stand directly above it, a line //vare:build
// between them or not.
func (p *parser) takeFileDirectives() []*ast.Directive {
	var list []*ast.Directive
	want := p.line(p.pos)
	first := len(p.directives) // of the ones directly above the clause
	for ; first > 0 && p.line(p.directives[first-1].Slash)+1 == want; first-- {
		want--
	}
	for i, d := range p.directives {
		if i < first && d.Name != buildDirective {
			p.error(d.Slash, "directive is not directly above a declaration")
			continue
		}
		list = append(list, d)
	}
	p.directives = nil
	return list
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
		if p.line(list[i].Slash)+1 != want || list[i].Name == buildDirective {
			for _, d := range list[:i+1] {
				p.strayDirective(d)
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
		p.strayDirective(d)
	}
	p.directives = nil
}

// strayDirective reports a directive that stands where it means nothing.
func (p *parser) strayDirective(d *ast.Directive) {
	if d.Name == buildDirective {
		p.error(d.Slash, "the line //vare:build is not before the package clause")
		return
	}
	p.error(d.Slash, "directive is not directly above a declaration")
}

// ----------------------------------------------------------------------------
// Diagnostics

// error reports a syntax error, at most one for a line. A token in which
// the lexer found a mistake was reported by the lexer.
func (p *parser) error(pos source.Pos, msg string) {
	line := p.line(pos)
	if p.reported[line] {
		return
	}
	p.reported[line] = true
	if pos == p.pos && (p.tokBad || p.tok == token.Illegal) || p.lexed[pos] {
		return
	}
	if pos == p.pos && p.tok == token.EOF && p.reported[p.lastLine] && line != p.lastLine {
		// The file ends in a line with a mistake: that something is
		// missing at the end is its consequence.
		return
	}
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

// expect reports an error when the current token is not tok. It reads the
// next token, except when the wrong token is a semicolon or the end of the
// file: those end the statement or the declaration around, whose parser
// goes on from there. It returns the position of the token it looked at.
func (p *parser) expect(tok token.Kind) source.Pos {
	pos := p.pos
	if p.tok != tok {
		p.errorExpected(pos, "'"+tok.String()+"'")
		if p.tok == token.Semicolon || p.tok == token.EOF {
			return pos
		}
	}
	p.next()
	return pos
}

// expectClosing is expect for a closing bracket of a list. When a newline
// stands where the bracket should, the message says what is usually wrong.
func (p *parser) expectClosing(tok token.Kind, context string) source.Pos {
	if p.tok != tok && p.tok == token.Semicolon && p.lit == "\n" {
		p.error(p.pos, "missing ',' before newline in "+context)
		p.next()
		if p.tok != tok {
			return p.pos // the list has no end: its statement is over
		}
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
// It is not needed before a closing parenthesis or brace, nor at the end
// of the file.
func (p *parser) expectSemi() {
	if p.tok == token.RParen || p.tok == token.RBrace || p.tok == token.EOF {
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
		p.skipStmt()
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

// listGoesOn is called after an entry of a list that started at start. It
// reports whether another entry follows, after reading the comma. A
// missing comma is reported and taken as written: the newline that stands
// where it should be is read, and so is a token that the entry did not get
// past, so that the list always moves on.
func (p *parser) listGoesOn(context string, follow token.Kind, start source.Pos) bool {
	if !p.atComma(context, follow) {
		return false
	}
	if p.tok == token.Comma || p.tok == token.Semicolon && p.lit == "\n" || p.pos == start {
		p.next()
	}
	return true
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
