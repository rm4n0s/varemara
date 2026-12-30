package cgen

import (
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Span ties a physical C line to a half-open range of the original source.
// Lines and byte columns are one-based, also in sources.json.
type Span struct {
	Output    int    `json:"output"`
	Source    string `json:"source"`
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	EndLine   int    `json:"endLine"`
	EndColumn int    `json:"endColumn"`
}

type anchor struct {
	start, end source.Pos
	comments   []string
}

// Origins keeps the parser's ranges next to the file while lowering passes
// the original token positions through to statements and definitions.
type Origins struct {
	nodes   []anchor
	preface []string
}

// SourceOrigins associates a trailing comment with the preceding statement
// and a leading comment with the next declaration or statement.
func SourceOrigins(tree *ast.File, file *source.File) *Origins {
	o := &Origins{}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.CommentGroup, *ast.Comment:
			return false
		case *ast.BlockStmt, *ast.GenDecl: // use individual statements and specs
		case ast.Stmt, ast.Decl, ast.Spec, *ast.FuncLit:
			o.nodes = append(o.nodes, anchor{start: n.Pos(), end: n.End()})
		}
		return true
	})
	slices.SortStableFunc(o.nodes, func(a, b anchor) int { return int(a.start) - int(b.start) })
	for _, group := range tree.Comments {
		for _, c := range group.List {
			i := o.after(c.Pos())
			if i > 0 && file.Line(o.nodes[i-1].end) == file.Line(c.Pos()) && o.nodes[i-1].end <= c.Pos() {
				i--
			}
			target := &o.preface
			if c.Pos() > tree.Package && i < len(o.nodes) {
				target = &o.nodes[i].comments
			}
			*target = append(*target, c.Text)
		}
	}
	return o
}

func (o *Origins) after(pos source.Pos) int {
	i, _ := slices.BinarySearchFunc(o.nodes, pos, func(a anchor, b source.Pos) int { return int(a.start) - int(b) })
	return i
}

type sourceMap struct {
	unit    Unit
	seen    map[int]bool
	printed map[int]bool
	spans   []Span
}

// comment encloses each physical line separately. Splitting delimiters and
// trigraphs before adding the closing delimiter also protects a final slash.
func (g *generator) comment(text string) {
	if strings.HasPrefix(text, "//") {
		text = strings.TrimPrefix(text, "//")
	} else {
		text = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
	}
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		var b strings.Builder
		for i, r := range line {
			if i > 0 && (r == '/' && line[i-1] == '*' || r == '*' && line[i-1] == '/' || r == '?' && line[i-1] == '?') {
				b.WriteByte(' ')
			}
			if r == '\r' || r == 0 {
				r = ' '
			}
			b.WriteRune(r)
		}
		g.printf("%s/* %s */\n", strings.Repeat("    ", g.depth), b.String())
	}
}

func (m *sourceMap) note(g *generator) {
	u := m.unit
	if u.File == nil || g.pos < u.File.Pos(0) || g.pos >= u.File.Pos(u.File.Size()) {
		return
	}
	start, end := g.pos, g.pos+1
	if o := u.Origins; o != nil {
		for i := o.after(g.pos+1) - 1; i >= 0; i-- {
			a := o.nodes[i]
			if a.end <= g.pos {
				continue
			}
			start, end = a.start, a.end
			if len(a.comments) > 0 && !m.seen[i] {
				m.printed[i] = true
				m.seen[i] = true
				for _, s := range a.comments {
					g.comment(s)
				}
			}
			break
		}
	}
	m.spans = append(m.spans, Span{Source: u.Source, Line: u.File.Line(start), Column: u.File.Column(start), EndLine: u.File.Line(end), EndColumn: u.File.Column(end)})
}
