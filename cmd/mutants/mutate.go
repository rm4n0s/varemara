package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"path"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
)

// A mutant is one change of a file.
type mutant struct {
	file   string // from the root of the module, with "/"
	number int    // its place among the changes of the file, from 1 on
	line   int
	what   string // what it changes: "< to <=", "without the statement"
	from   int    // the bytes that go
	to     int
	text   string // what comes in their place
}

// name is what the report and MUTATION.md call a mutant.
func (m *mutant) name() string { return fmt.Sprintf("%s#%d", m.file, m.number) }

// apply returns the file with the change.
func (m *mutant) apply(src []byte) []byte {
	return slices.Concat(src[:m.from], []byte(m.text), src[m.to:])
}

// others are the operators that stand in for one: for a comparison its opposite
// and its neighbour.
var others = map[token.Token][]token.Token{
	token.LSS: {token.GEQ, token.LEQ},
	token.LEQ: {token.GTR, token.LSS},
	token.GTR: {token.LEQ, token.GEQ},
	token.GEQ: {token.LSS, token.GTR},
	token.EQL: {token.NEQ},
	token.NEQ: {token.EQL},

	token.LAND: {token.LOR},
	token.LOR:  {token.LAND},

	token.ADD:     {token.SUB},
	token.SUB:     {token.ADD},
	token.MUL:     {token.QUO},
	token.QUO:     {token.MUL},
	token.REM:     {token.MUL},
	token.AND:     {token.OR},
	token.OR:      {token.AND},
	token.XOR:     {token.AND},
	token.AND_NOT: {token.AND},
	token.SHL:     {token.SHR},
	token.SHR:     {token.SHL},

	token.ADD_ASSIGN:     {token.SUB_ASSIGN},
	token.SUB_ASSIGN:     {token.ADD_ASSIGN},
	token.MUL_ASSIGN:     {token.QUO_ASSIGN},
	token.QUO_ASSIGN:     {token.MUL_ASSIGN},
	token.REM_ASSIGN:     {token.MUL_ASSIGN},
	token.AND_ASSIGN:     {token.OR_ASSIGN},
	token.OR_ASSIGN:      {token.AND_ASSIGN},
	token.XOR_ASSIGN:     {token.AND_ASSIGN},
	token.AND_NOT_ASSIGN: {token.AND_ASSIGN},
	token.SHL_ASSIGN:     {token.SHR_ASSIGN},
	token.SHR_ASSIGN:     {token.SHL_ASSIGN},

	token.INC: {token.DEC},
	token.DEC: {token.INC},
}

// mutantsOf returns every change of a file, in the order of their places. A
// change that does not build is among them: only the compiler knows.
func mutantsOf(name string, src []byte) ([]*mutant, error) {
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, path.Base(name), src, parser.SkipObjectResolution)
	if err != nil {
		return nil, errors.NewErr(tagParseFailed, err).SetMetadata("file", name)
	}
	var list []*mutant
	add := func(from, to token.Pos, text, what string) {
		p := set.Position(from)
		list = append(list, &mutant{file: name, line: p.Line, what: what, from: p.Offset, to: set.Position(to).Offset, text: text})
	}
	source := func(n ast.Node) string {
		return string(src[set.Position(n.Pos()).Offset:set.Position(n.End()).Offset])
	}
	operator := func(at token.Pos, op token.Token) {
		for _, other := range others[op] {
			add(at, at+token.Pos(len(op.String())), other.String(), fmt.Sprintf("%s to %s", op, other))
		}
	}
	condition := func(x ast.Expr) {
		if x == nil {
			return
		}
		for _, value := range []string{"true", "false"} {
			if source(x) != value {
				add(x.Pos(), x.End(), value, "the condition is "+value)
			}
		}
	}
	// The results of the functions around the place, the innermost last.
	var results []*ast.FieldList
	var walk func(n ast.Node) bool
	inside := func(t *ast.FuncType, body *ast.BlockStmt) {
		if body == nil {
			return
		}
		results = append(results, t.Results)
		ast.Inspect(body, walk)
		results = results[:len(results)-1]
	}
	walk = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			inside(n.Type, n.Body)
			return false
		case *ast.FuncLit:
			inside(n.Type, n.Body)
			return false
		case *ast.GenDecl:
			// The numbers of a constant are changed, and nothing in an import or a type.
			return n.Tok == token.CONST || n.Tok == token.VAR
		case *ast.BinaryExpr:
			operator(n.OpPos, n.Op)
		case *ast.IncDecStmt:
			operator(n.TokPos, n.Tok)
			add(n.Pos(), n.End(), "", "without the statement")
		case *ast.AssignStmt:
			operator(n.TokPos, n.Tok)
			if n.Tok != token.DEFINE {
				add(n.Pos(), n.End(), "", "without the statement")
			}
		case *ast.ExprStmt, *ast.DeferStmt, *ast.GoStmt, *ast.SendStmt, *ast.BranchStmt:
			add(n.Pos(), n.End(), "", "without the statement")
		case *ast.IfStmt:
			condition(n.Cond)
		case *ast.ForStmt:
			condition(n.Cond)
		case *ast.BasicLit:
			if n.Kind != token.INT {
				break
			}
			value, ok := new(big.Int).SetString(strings.ReplaceAll(n.Value, "_", ""), 0)
			if !ok {
				break
			}
			for _, by := range []int64{1, -1} {
				if other := new(big.Int).Add(value, big.NewInt(by)); other.Sign() >= 0 {
					add(n.Pos(), n.End(), other.String(), fmt.Sprintf("%s to %s", n.Value, other))
				}
			}
		case *ast.ReturnStmt:
			if zero := zeroOf(results[len(results)-1], source); zero != "" && len(n.Results) > 0 && !isZero(n) {
				add(n.Pos(), n.End(), "return "+zero, "returns zero values")
			}
		}
		return true
	}
	ast.Inspect(tree, walk)
	slices.SortStableFunc(list, func(a, b *mutant) int { return a.from - b.from })
	for i, m := range list {
		m.number = i + 1
	}
	return list, nil
}

// zeroOf returns the zero values of the results of a function: *new(T) is one for
// every type T.
func zeroOf(results *ast.FieldList, source func(ast.Node) string) string {
	if results == nil {
		return ""
	}
	var zeros []string
	for _, f := range results.List {
		for range max(len(f.Names), 1) {
			zeros = append(zeros, "*new("+source(f.Type)+")")
		}
	}
	return strings.Join(zeros, ", ")
}

// isZero reports whether a return gives zero values already.
func isZero(r *ast.ReturnStmt) bool {
	for _, x := range r.Results {
		switch x := x.(type) {
		case *ast.Ident:
			if x.Name != "nil" && x.Name != "false" {
				return false
			}
		case *ast.BasicLit:
			if x.Value != "0" && x.Value != `""` {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// generated reports whether a file says that a program wrote it: it is not
// changed.
func generated(src []byte) bool {
	head, _, _ := bytes.Cut(src, []byte("\npackage "))
	return bytes.Contains(head, []byte("DO NOT EDIT"))
}

const tagParseFailed = "ParseFailed"
