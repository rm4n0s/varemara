package main

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// A reducer has the smallest program that was found so far. Its method is the one
// of "Simplifying and isolating failure-inducing input" (Zeller, Hildebrandt,
// 2002) on the parts of the syntax tree in place of the characters of the text:
// half of a list is taken out, then a quarter, and so on down to one element, and
// what still shows the failure is kept.
type reducer struct {
	text  string               // the program
	tree  *ast.File            // its syntax tree
	start source.Pos           // the position of the first character of the text in the tree
	file  string               // where a program is written for the compiler and for keep
	keep  func() (bool, error) // whether the program in the file shows what is looked for
	asked int                  // how often keep was asked
	tried map[string]bool      // the programs that were

	set     *source.Set  // the files that were read
	imports types.Config // what the program may import
	smaller bool         // something was taken out since it was set to false
}

// reduce makes the program as small as it gets.
func (r *reducer) reduce(text string) error {
	r.tried = map[string]bool{}
	c, err := r.load(text)
	if err != nil {
		return err
	}
	if c.diags.Len() > 0 {
		d := c.diags.List()[0]
		return errors.New(tagNotValid, "the program does not compile", "line", r.set.Position(d.Pos).Line, "mistake", d.Msg)
	}
	r.asked++
	yes, err := r.keep()
	if err != nil {
		return err
	}
	if !yes {
		return errors.New(tagNotKept, "the command does not say yes to the program as it is")
	}
	r.text, r.tree, r.start = text, c.tree, c.file.Pos(0)
	// This comes to an end: each change takes a part out of the tree, or puts a
	// constant where none was.
	for r.smaller = true; r.smaller; {
		r.smaller = false
		for _, pass := range []func() error{r.declarations, r.statements, r.unwrap, r.expressions} {
			if err := pass(); err != nil {
				return err
			}
		}
	}
	return r.lines()
}

// lines takes out all but one of the empty lines that follow each other. They stand
// between declarations that are gone.
func (r *reducer) lines() error {
	var edits []edit
	for i := 0; i < len(r.text); i++ {
		end := i
		for end < len(r.text) && r.text[end] == '\n' {
			end++
		}
		if end-i > 2 {
			edits = append(edits, edit{i + 2, end, ""})
		}
		i = max(i, end)
	}
	if text := strings.TrimRight(r.text, "\n"); len(text)+1 < len(r.text) {
		edits = append(edits, edit{len(text) + 1, len(r.text), ""})
	}
	if len(edits) == 0 {
		return nil
	}
	_, err := r.try(edits...)
	return err
}

// A checked program is what the front end says of one.
type checked struct {
	file  *source.File
	tree  *ast.File
	diags *source.Diagnostics
}

// load reads the program and the packages that it imports with the front end of
// the compiler. The packages stay as they are, whatever becomes of the program, so
// check reads the program alone.
func (r *reducer) load(text string) (*checked, error) {
	if err := r.write(text); err != nil {
		return nil, err
	}
	r.set = source.NewSet()
	c := &checked{diags: &source.Diagnostics{}}
	packages, err := build.Load(r.file, r.set, c.diags)
	if err != nil {
		return nil, err
	}
	r.imports = types.Config{Path: "main", Imports: map[string]*types.Package{}}
	seen := map[*build.Package]bool{}
	var visit func(p *build.Package)
	visit = func(p *build.Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		if p.Path == "runtime" && p.Result != nil {
			r.imports.Runtime = p.Result.Pkg
		}
		for _, q := range p.Imports {
			visit(q)
		}
	}
	for _, p := range packages {
		visit(p)
		if len(p.Files) != 1 || p.Std {
			continue
		}
		// The program is one file, and everything else is of the library.
		c.tree, c.file = p.Files[0], r.set.File(p.Files[0].FileStart)
		for path, q := range p.Imports {
			if q != nil && q.Result != nil {
				r.imports.Imports[path] = q.Result.Pkg
			}
		}
	}
	return c, nil
}

// write puts a program where the command reads it.
func (r *reducer) write(text string) error {
	if err := os.WriteFile(r.file, []byte(text), 0o644); err != nil {
		return errors.NewErr(tagWriteFailed, err).SetMetadata("file", r.file)
	}
	return nil
}

// check parses a program and checks its names and types. Its tree is nil when it
// cannot be parsed.
func (r *reducer) check(text string) *checked {
	c := &checked{file: r.set.Add(&source.File{Name: r.file, Content: []byte(text)}), diags: &source.Diagnostics{}}
	tree := parser.ParseFile(c.file, c.diags)
	if c.diags.Len() > 0 {
		return c
	}
	c.tree = tree
	conf := r.imports
	conf.Check([]*ast.File{tree}, r.set, c.diags)
	return c
}

// An edit replaces the text from one place to another.
type edit struct {
	from, to int // offsets
	text     string
}

// cut returns the edit that takes a node out, with its lines when nothing else
// stands on them.
func (r *reducer) cut(n ast.Node) edit {
	return cutText(r.text, int(n.Pos()-r.start), int(n.End()-r.start))
}

func cutText(text string, from, to int) edit {
	first, last := from, to
	for first > 0 && (text[first-1] == ' ' || text[first-1] == '\t') {
		first--
	}
	for last < len(text) && (text[last] == ' ' || text[last] == '\t' || text[last] == ';') {
		last++
	}
	if (first == 0 || text[first-1] == '\n') && (last == len(text) || text[last] == '\n') {
		return edit{first, min(last+1, len(text)), ""}
	}
	return edit{from, to, ""}
}

// apply makes edits, which may lie inside each other: then the outer one is made.
func apply(text string, edits []edit) string {
	slices.SortFunc(edits, func(a, b edit) int { return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(b.to, a.to)) })
	var out strings.Builder
	at := 0
	for _, e := range edits {
		if e.from < at {
			continue
		}
		out.WriteString(text[at:e.from])
		out.WriteString(e.text)
		at = e.to
	}
	out.WriteString(text[at:])
	return out.String()
}

// try makes the edits and keeps the result when it is a valid program that still
// shows what is looked for. What the edits leave without a use or without a
// declaration goes with them; when the program needs the value of a variable that
// has lost its use, as a call that shows what is looked for, the value stays.
func (r *reducer) try(edits ...edit) (bool, error) {
	yes, err := r.tryWith(edits, false)
	if yes || err != nil {
		return yes, err
	}
	return r.tryWith(edits, true)
}

func (r *reducer) tryWith(edits []edit, values bool) (bool, error) {
	text := apply(r.text, edits)
	for first := true; ; first = false {
		// The text of the edits alone was looked at without values before: here it
		// is read once more for its mistakes.
		known := r.tried[text]
		if known && (!first || !values) {
			return false, nil
		}
		r.tried[text] = true
		c := r.check(text)
		if c.diags.Len() == 0 {
			if known {
				return false, nil
			}
			if err := r.write(text); err != nil {
				return false, err
			}
			r.asked++
			yes, err := r.keep()
			if yes {
				r.text, r.tree, r.start, r.smaller = text, c.tree, c.file.Pos(0), true
			}
			return yes, err
		}
		if c.tree == nil {
			return false, nil
		}
		more, ok := follow(text, c, values)
		if !ok {
			return false, nil
		}
		text = apply(text, more)
	}
}

// follow returns the edits that take out what a program has lost the use or the
// declaration of, or false when a mistake of it is of another kind. With values the
// value of a variable without a use stays.
func follow(text string, c *checked, values bool) ([]edit, bool) {
	start := c.file.Pos(0)
	var edits []edit
	for _, d := range c.diags.List() {
		if d.Pos < start || int(d.Pos-start) > len(text) {
			return nil, false
		}
		around := nodesAt(c.tree, d.Pos)
		switch {
		case strings.HasPrefix(d.Msg, "undefined: "), strings.HasSuffix(d.Msg, "imported and not used"), strings.HasPrefix(d.Msg, "no new variables"):
			n := innermost(around)
			if n == nil {
				return nil, false
			}
			if loop, ok := n.(*ast.RangeStmt); ok && strings.HasPrefix(d.Msg, "no new variables") {
				edits = append(edits, withoutVariables(loop, start))
				continue
			}
			edits = append(edits, cutText(text, int(n.Pos()-start), int(n.End()-start)))
		case strings.HasPrefix(d.Msg, "declared and not used: "):
			n := innermost(around)
			loop, isLoop := n.(*ast.RangeStmt)
			if isLoop && loop.Value == nil {
				edits = append(edits, withoutVariables(loop, start))
				continue
			}
			a, isAssign := n.(*ast.AssignStmt)
			if values && isAssign && len(a.Lhs) == 1 {
				edits = append(edits, edit{int(a.Pos() - start), int(a.TokPos-start) + len(":="), "_ ="})
				continue
			}
			if n == nil || isAssign && len(a.Lhs) > 1 || isLoop {
				name := strings.TrimPrefix(d.Msg, "declared and not used: ")
				at := int(d.Pos - start)
				edits = append(edits, edit{at, at + len(name), "_"})
				continue
			}
			edits = append(edits, cutText(text, int(n.Pos()-start), int(n.End()-start)))
		case strings.HasPrefix(d.Msg, "label ") && strings.HasSuffix(d.Msg, " defined and not used"):
			at := int(d.Pos - start)
			edits = append(edits, cutText(text, at, at+strings.IndexByte(text[at:], ':')+1))
		case strings.HasPrefix(d.Msg, "tag ") && strings.HasSuffix(d.Msg, " is declared and never used"):
			e, ok := tagEdit(around, d.Pos, start)
			if !ok {
				return nil, false
			}
			edits = append(edits, e)
		default:
			return nil, false
		}
	}
	return edits, true
}

// nodesAt returns the nodes around a position, from the outside in.
func nodesAt(tree *ast.File, pos source.Pos) []ast.Node {
	var around []ast.Node
	ast.Inspect(tree, func(n ast.Node) bool {
		if n == nil || n != ast.Node(tree) && (pos < n.Pos() || pos >= n.End()) {
			return false
		}
		around = append(around, n)
		return true
	})
	return around
}

// innermost returns the innermost statement or entry of a declaration of the
// nodes, which is what is taken out for a mistake in it.
func innermost(around []ast.Node) ast.Node {
	for _, n := range slices.Backward(around) {
		switch n.(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.LabeledStmt:
		case ast.Stmt:
			return n
		case ast.Spec:
			return n
		case *ast.FuncDecl:
			return n
		}
	}
	return nil
}

// withoutVariables makes "for range x" of a loop.
func withoutVariables(loop *ast.RangeStmt, start source.Pos) edit {
	return edit{int(loop.Key.Pos() - start), int(loop.Range - start), ""}
}

// tagEdit takes the tag at pos out of the list of a signature.
func tagEdit(around []ast.Node, pos, start source.Pos) (edit, bool) {
	for _, n := range slices.Backward(around) {
		clause, ok := n.(*ast.CantClause)
		if !ok {
			continue
		}
		for i, tag := range clause.Tags {
			switch {
			case tag.Pos() != pos:
			case i > 0:
				return edit{int(clause.Tags[i-1].End() - start), int(tag.End() - start), ""}, true
			case len(clause.Tags) > 1:
				return edit{int(tag.Pos() - start), int(clause.Tags[1].Pos() - start), ""}, true
			default:
				return edit{int(tag.Pos() - start), int(tag.End() - start), ""}, true
			}
		}
	}
	return edit{}, false
}

// list takes out as many elements of a list as it can: list returns its elements
// in the tree as it is, and it is asked again when the tree has changed.
func (r *reducer) list(elements func() []ast.Node) error {
	nodes := elements()
	for size := len(nodes); size > 0; size /= 2 {
		for i := 0; i < len(nodes); {
			var edits []edit
			for _, n := range nodes[i:min(i+size, len(nodes))] {
				edits = append(edits, r.cut(n))
			}
			yes, err := r.try(edits...)
			if err != nil {
				return err
			}
			if !yes {
				i += size
				continue
			}
			nodes = elements()
		}
	}
	return nil
}

// declarations takes out comments, declarations and the entries of a declaration in
// parentheses.
func (r *reducer) declarations() error {
	comments := func() []ast.Node {
		var list []ast.Node
		for _, c := range r.tree.Comments {
			list = append(list, c)
		}
		return list
	}
	if err := r.list(comments); err != nil {
		return err
	}
	return r.list(func() []ast.Node {
		var list []ast.Node
		for _, d := range r.tree.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Lparen.IsValid() && len(g.Specs) > 0 {
				for _, s := range g.Specs {
					list = append(list, s)
				}
				continue
			}
			list = append(list, d)
		}
		return list
	})
}

// blocks returns the lists of statements of the program, each block before the ones
// inside it.
func (r *reducer) blocks() [][]ast.Node {
	var blocks [][]ast.Node
	ast.Inspect(r.tree, func(n ast.Node) bool {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		default:
			return true
		}
		nodes := make([]ast.Node, len(list))
		for i, s := range list {
			nodes[i] = s
		}
		blocks = append(blocks, nodes)
		return true
	})
	return blocks
}

// statements takes statements out of every block.
func (r *reducer) statements() error {
	for i := 0; i < len(r.blocks()); i++ {
		err := r.list(func() []ast.Node {
			if blocks := r.blocks(); i < len(blocks) {
				return blocks[i]
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// unwrap puts what stands in a block in the place of the statement that has it, and
// takes out what an "if" has behind its first block.
func (r *reducer) unwrap() error {
	for i := 0; ; {
		var statements []ast.Node
		ast.Inspect(r.tree, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.LabeledStmt, *ast.BlockStmt:
				statements = append(statements, n)
			}
			return true
		})
		if i >= len(statements) {
			return nil
		}
		whole := edit{int(statements[i].Pos() - r.start), int(statements[i].End() - r.start), ""}
		var edits []edit
		instead := func(from, to source.Pos) {
			if from < to {
				edits = append(edits, edit{whole.from, whole.to, strings.ReplaceAll(r.text[from-r.start:to-r.start], "\n\t", "\n")})
			}
		}
		body := func(b *ast.BlockStmt) {
			if len(b.List) > 0 {
				instead(b.List[0].Pos(), b.List[len(b.List)-1].End())
			}
		}
		clauses := func(b *ast.BlockStmt) {
			for _, s := range b.List {
				if c, ok := s.(*ast.CaseClause); ok && len(c.Body) > 0 {
					instead(c.Body[0].Pos(), c.Body[len(c.Body)-1].End())
				}
			}
		}
		switch s := statements[i].(type) {
		case *ast.IfStmt:
			body(s.Body)
			if s.Else != nil {
				instead(s.Else.Pos(), s.Else.End())
				edits = append(edits, edit{int(s.Body.End() - r.start), whole.to, ""})
			}
		case *ast.ForStmt:
			body(s.Body)
		case *ast.RangeStmt:
			body(s.Body)
		case *ast.SwitchStmt:
			clauses(s.Body)
		case *ast.TypeSwitchStmt:
			clauses(s.Body)
		case *ast.LabeledStmt:
			instead(s.Stmt.Pos(), s.Stmt.End())
		case *ast.BlockStmt:
			body(s) // the block of a function or of an "if" needs its braces: the parser says so
		}
		changed := false
		for _, e := range edits {
			yes, err := r.try(e)
			if err != nil {
				return err
			}
			if yes {
				changed = true
				break
			}
		}
		if !changed {
			i++
		}
	}
}

// constants are what may stand for an expression.
var constants = []string{"0", "1", "false", "true", `""`, "nil"}

// expressions puts one of its parts or a constant in the place of an expression,
// the outer ones first, and takes out the elements of a literal and the arguments
// that nothing needs.
func (r *reducer) expressions() error {
	for i := 0; ; {
		var list []ast.Expr
		names := namesOf(r.tree)
		ast.Inspect(r.tree, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok && !r.isConstant(x) && !names[n] {
				list = append(list, x)
			}
			return true
		})
		if i >= len(list) {
			return nil
		}
		x := list[i]
		from, to := int(x.Pos()-r.start), int(x.End()-r.start)
		var edits []edit
		if c, ok := x.(*ast.CompositeLit); ok && len(c.Elts) > 0 {
			first, last := int(c.Elts[0].Pos()-r.start), int(c.Rbrace-r.start)
			edits = append(edits, edit{first, last, ""})
			for k, e := range c.Elts {
				end := last
				if k+1 < len(c.Elts) {
					end = int(c.Elts[k+1].Pos() - r.start)
				}
				edits = append(edits, edit{int(e.Pos() - r.start), end, ""})
			}
		}
		for _, text := range constants {
			edits = append(edits, edit{from, to, text})
		}
		for _, p := range partsOf(x) {
			edits = append(edits, edit{from, to, r.text[p.Pos()-r.start : p.End()-r.start]})
		}
		changed := false
		for _, e := range edits {
			yes, err := r.try(e)
			if err != nil {
				return err
			}
			if yes {
				changed = true
				break
			}
		}
		if !changed {
			i++
		}
	}
}

// namesOf returns the identifiers that are not expressions: what a declaration, a
// field or a label is called, and what stands behind a point.
func namesOf(tree *ast.File) map[ast.Node]bool {
	names := map[ast.Node]bool{tree.Name: true}
	add := func(list ...*ast.Ident) {
		for _, n := range list {
			names[n] = true
		}
	}
	defined := func(list ...ast.Expr) {
		for _, x := range list {
			names[x] = true
		}
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			add(n.Name)
			names[n.Path] = true
		case *ast.ValueSpec:
			add(n.Names...)
		case *ast.TypeSpec:
			add(n.Name)
		case *ast.FuncDecl:
			add(n.Name)
		case *ast.Field:
			add(n.Names...)
		case *ast.CantClause:
			add(n.Tags...)
		case *ast.GrowsClause:
			add(n.Tags...)
		case *ast.TagCall:
			add(n.Tag)
		case *ast.MetaPair:
			add(n.Key)
		case *ast.SelectorExpr:
			add(n.Sel)
		case *ast.LabeledStmt:
			add(n.Label)
		case *ast.BranchStmt:
			add(n.Label)
		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.Ident); ok {
				add(key)
			}
		case *ast.AssignStmt:
			if n.Tok == token.Define {
				defined(n.Lhs...)
			}
		case *ast.RangeStmt:
			if n.Tok == token.Define {
				defined(n.Key, n.Value)
			}
		}
		return true
	})
	return names
}

// partsOf returns the outermost expressions inside of one.
func partsOf(x ast.Expr) []ast.Expr {
	var parts []ast.Expr
	ast.Inspect(x, func(n ast.Node) bool {
		if n == ast.Node(x) {
			return true
		}
		if pair, ok := n.(*ast.KeyValueExpr); ok {
			parts = append(parts, pair.Value)
			return false
		}
		if e, ok := n.(ast.Expr); ok {
			parts = append(parts, e)
			return false
		}
		return n != nil
	})
	return parts
}

// isConstant reports whether an expression is one that nothing smaller stands for.
func (r *reducer) isConstant(x ast.Expr) bool {
	if lit, ok := x.(*ast.BasicLit); ok {
		return lit.Kind != token.String || len(lit.Value) == 2
	}
	return slices.Contains(constants, r.text[x.Pos()-r.start:x.End()-r.start])
}

const (
	tagNotKept     = "NotKept"
	tagNotValid    = "NotValid"
	tagWriteFailed = "WriteFailed"
)
