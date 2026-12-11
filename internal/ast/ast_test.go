package ast

import (
	"bytes"
	stdErrors "errors"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	stdast "go/ast"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
	vtoken "github.com/rm4n0s/varemara/internal/token"
)

func id(pos int, name string) *Ident { return &Ident{NamePos: source.Pos(pos), Name: name} }

func lit(pos int, kind vtoken.Kind, value string) *BasicLit {
	return &BasicLit{ValuePos: source.Pos(pos), Kind: kind, Value: value}
}

func block(lbrace, rbrace int, list ...Stmt) *BlockStmt {
	return &BlockStmt{Lbrace: source.Pos(lbrace), List: list, Rbrace: source.Pos(rbrace)}
}

func params(open, closing int, fields ...*Field) *FieldList {
	return &FieldList{Opening: source.Pos(open), List: fields, Closing: source.Pos(closing)}
}

// samples returns one node of every concrete node type of the package, each
// with children in every field that can have one, at positions that grow
// from left to right as they would in a source file.
func samples() map[string]Node {
	call := func(pos int) *CallExpr {
		return &CallExpr{Fun: id(pos, "f"), Lparen: source.Pos(pos + 1), Args: []Expr{id(pos+2, "a")}, Ellipsis: source.Pos(pos + 3), Rparen: source.Pos(pos + 6)}
	}
	tagCall := &TagCall{
		Tag: id(6, "Tag"), Lparen: 9, Message: lit(10, vtoken.String, `"m"`),
		Pairs:  []*MetaPair{{Key: id(15, "k"), Colon: 16, Value: id(18, "v")}},
		Rparen: 19,
	}
	funcType := &FuncType{
		Func:    1,
		Params:  params(5, 12, &Field{Names: []*Ident{id(6, "a")}, Type: id(8, "int")}),
		Results: params(14, 18, &Field{Type: id(15, "int")}),
		Cant:    &CantClause{Cant: 20, Tags: []*Ident{id(25, "A")}},
		Grows:   &GrowsClause{Grows: 27, Tags: []*Ident{id(33, "B")}},
	}
	doc := &CommentGroup{List: []*Comment{{Slash: 1, Text: "// doc"}}}
	directive := &Directive{Slash: 8, Name: "export", Args: "name", Text: "//vare:export name"}

	return map[string]Node{
		"Comment":      &Comment{Slash: 1, Text: "/* a\nb */"},
		"CommentGroup": doc,
		"Directive":    directive,
		"Field": &Field{
			Doc: doc, Names: []*Ident{id(10, "a"), id(13, "b")}, Type: id(15, "T"),
			Default: id(19, "x"), Tag: lit(21, vtoken.String, "`json:\"a\"`"),
		},
		"FieldList": params(1, 9, &Field{Ellipsis: 2, Variadic: true, Type: id(5, "T")}),

		"BadExpr":      &BadExpr{From: 1, To: 4},
		"Ident":        id(1, "x"),
		"BasicLit":     lit(1, vtoken.Int, "42"),
		"Ellipsis":     &Ellipsis{Ellipsis: 1},
		"FuncLit":      &FuncLit{Type: funcType, Body: block(35, 36)},
		"CompositeLit": &CompositeLit{Type: id(1, "T"), Lbrace: 2, Elts: []Expr{id(3, "a")}, Rbrace: 4},
		"ParenExpr":    &ParenExpr{Lparen: 1, X: id(2, "x"), Rparen: 3},
		"SelectorExpr": &SelectorExpr{X: id(1, "x"), Sel: id(3, "y")},
		"IndexExpr":    &IndexExpr{X: id(1, "x"), Lbrack: 2, Indices: []Expr{id(3, "A"), id(6, "B")}, Rbrack: 7},
		"SliceExpr": &SliceExpr{
			X: id(1, "x"), Lbrack: 2, Low: id(3, "a"), High: id(5, "b"), Max: id(7, "c"), Slice3: true, Rbrack: 8,
		},
		"TypeAssertExpr": &TypeAssertExpr{X: id(1, "x"), Lparen: 3, Type: id(4, "T"), Rparen: 5},
		"CallExpr":       call(1),
		"StarExpr":       &StarExpr{Star: 1, X: id(2, "x")},
		"UnaryExpr":      &UnaryExpr{OpPos: 1, Op: vtoken.Sub, X: id(2, "x")},
		"BinaryExpr":     &BinaryExpr{X: id(1, "x"), OpPos: 3, Op: vtoken.Add, Y: id(5, "y")},
		"KeyValueExpr":   &KeyValueExpr{Key: id(1, "k"), Colon: 2, Value: id(4, "v")},
		"TryExpr":        &TryExpr{Try: 1, X: call(5)},
		"ContextExpr":    &ContextExpr{Context: 1},
		"RouteStep":      &RouteStep{Names: []*Ident{id(1, "T"), id(3, "M"), id(5, "Tag")}},
		"RouteLit": &RouteLit{Steps: []*RouteStep{
			{Names: []*Ident{id(1, "f4")}},
			{Names: []*Ident{id(5, "f2")}},
			{Names: []*Ident{id(9, "f1"), id(12, "AccountIsEmpty")}},
		}},

		"ArrayType":        &ArrayType{Lbrack: 1, Len: lit(2, vtoken.Int, "4"), Elt: id(4, "T")},
		"SliceType":        &SliceType{Lbrack: 1, Elt: id(3, "T")},
		"DynamicArrayType": &DynamicArrayType{Lbrack: 1, Elt: id(10, "T")},
		"MapType":          &MapType{Map: 1, Key: id(5, "K"), Value: id(7, "V")},
		"StructType":       &StructType{Struct: 1, Fields: params(8, 20, &Field{Names: []*Ident{id(9, "a")}, Type: id(11, "T")})},
		"CantClause":       &CantClause{Cant: 1, Tags: []*Ident{id(6, "A"), id(9, "B")}},
		"GrowsClause":      &GrowsClause{Grows: 1, Tags: []*Ident{id(7, "A")}},
		"FuncType":         funcType,
		"InterfaceType": &InterfaceType{Interface: 1, Methods: params(11, 60,
			&Field{Names: []*Ident{id(12, "Read")}, Type: &FuncType{Params: params(16, 17), Cant: &CantClause{Cant: 19}}},
			&Field{Type: &BinaryExpr{X: &UnaryExpr{OpPos: 30, Op: vtoken.Tilde, X: id(31, "int")}, OpPos: 35, Op: vtoken.Or, Y: id(37, "string")}},
		)},

		"MetaPair": &MetaPair{Key: id(1, "k"), Colon: 2, Value: id(4, "v")},
		"TagCall":  tagCall,

		"BadStmt":     &BadStmt{From: 1, To: 4},
		"DeclStmt":    &DeclStmt{Decl: &GenDecl{TokPos: 1, Tok: vtoken.Var, Specs: []Spec{&ValueSpec{Names: []*Ident{id(5, "x")}, Type: id(7, "int")}}}},
		"EmptyStmt":   &EmptyStmt{Semicolon: 1},
		"LabeledStmt": &LabeledStmt{Label: id(1, "L"), Colon: 2, Stmt: &EmptyStmt{Semicolon: 4, Implicit: true}},
		"ExprStmt":    &ExprStmt{X: call(1)},
		"IncDecStmt":  &IncDecStmt{X: id(1, "x"), TokPos: 2, Tok: vtoken.Inc},
		"AssignStmt":  &AssignStmt{Lhs: []Expr{id(1, "a"), id(4, "b")}, TokPos: 6, Tok: vtoken.Define, Rhs: []Expr{call(9)}},
		"DeferStmt":   &DeferStmt{Defer: 1, Call: call(7)},
		"ReturnStmt":  &ReturnStmt{Return: 1, Results: []Expr{id(8, "x"), id(11, "y")}},
		"BranchStmt":  &BranchStmt{TokPos: 1, Tok: vtoken.Break, Label: id(7, "L")},
		"BlockStmt":   block(1, 12, &ExprStmt{X: call(3)}),
		"IfStmt": &IfStmt{
			If: 1, Init: &AssignStmt{Lhs: []Expr{id(4, "x")}, TokPos: 6, Tok: vtoken.Define, Rhs: []Expr{id(9, "y")}},
			Cond: id(12, "x"), Body: block(14, 15), Else: block(22, 23),
		},
		"CaseClause": &CaseClause{Case: 1, List: []Expr{id(6, "a"), id(9, "b")}, Colon: 10, Body: []Stmt{&ExprStmt{X: call(12)}}},
		"SwitchStmt": &SwitchStmt{
			Switch: 1, Init: &ExprStmt{X: call(8)}, Tag: id(17, "x"),
			Body: block(19, 40, &CaseClause{Case: 21, Colon: 28}),
		},
		"TypeSwitchStmt": &TypeSwitchStmt{
			Switch: 1, Init: &ExprStmt{X: call(8)},
			Assign: &AssignStmt{Lhs: []Expr{id(17, "v")}, TokPos: 19, Tok: vtoken.Define, Rhs: []Expr{&TypeAssertExpr{X: id(22, "x"), Lparen: 24, Rparen: 29}}},
			Body:   block(31, 50, &CaseClause{Case: 33, List: []Expr{id(38, "int")}, Colon: 41}),
		},
		"ForStmt": &ForStmt{
			For: 1, Init: &AssignStmt{Lhs: []Expr{id(5, "i")}, TokPos: 7, Tok: vtoken.Define, Rhs: []Expr{lit(10, vtoken.Int, "0")}},
			Cond: &BinaryExpr{X: id(13, "i"), OpPos: 15, Op: vtoken.Lss, Y: id(17, "n")},
			Post: &IncDecStmt{X: id(20, "i"), TokPos: 21, Tok: vtoken.Inc}, Body: block(24, 25),
		},
		"RangeStmt": &RangeStmt{
			For: 1, Key: id(5, "i"), Value: id(8, "v"), TokPos: 10, Tok: vtoken.Define, Range: 13, X: id(19, "s"), Body: block(21, 22),
		},
		"FailStmt":   &FailStmt{Fail: 1, Call: tagCall},
		"GrowStmt":   &GrowStmt{Grow: 1, Call: tagCall},
		"ResumeStmt": &ResumeStmt{Resume: 1, Place: id(8, "p"), Body: block(10, 11)},

		"ImportSpec": &ImportSpec{Doc: doc, Name: id(8, "f"), Path: lit(10, vtoken.String, `"fmt"`)},
		"ValueSpec": &ValueSpec{
			Doc: doc, Directives: []*Directive{directive}, Names: []*Ident{id(30, "x")}, Type: id(32, "int"), Values: []Expr{lit(38, vtoken.Int, "1")},
		},
		"TypeSpec": &TypeSpec{
			Doc: doc, Directives: []*Directive{directive}, Name: id(30, "Stack"),
			TypeParams: params(35, 41, &Field{Names: []*Ident{id(36, "T")}, Type: id(38, "any")}), Type: id(43, "int"),
		},
		"BadDecl": &BadDecl{From: 1, To: 4},
		"GenDecl": &GenDecl{
			Doc: doc, Directives: []*Directive{directive}, TokPos: 30, Tok: vtoken.Const, Lparen: 36,
			Specs: []Spec{&ValueSpec{Names: []*Ident{id(38, "x")}, Values: []Expr{lit(42, vtoken.Int, "1")}}}, Rparen: 44,
		},
		"FuncDecl": &FuncDecl{
			Doc: doc, Directives: []*Directive{directive},
			Recv: params(35, 43, &Field{Names: []*Ident{id(36, "s")}, Type: &StarExpr{Star: 38, X: id(39, "T")}}),
			Name: id(45, "Push"), TypeParams: params(49, 55, &Field{Names: []*Ident{id(50, "T")}, Type: id(52, "any")}),
			Type: &FuncType{Func: 30, Params: params(56, 57), Cant: &CantClause{Cant: 59}}, Body: block(64, 65),
		},
		"File": &File{
			Doc: doc, Directives: []*Directive{directive}, Package: 30, Name: id(38, "main"),
			Decls:     []Decl{&GenDecl{TokPos: 44, Tok: vtoken.Import, Specs: []Spec{&ImportSpec{Path: lit(51, vtoken.String, `"fmt"`)}}}},
			FileStart: 1, FileEnd: 60,
		},
	}
}

// nodeTypes returns the names of the struct types of this package that have
// a Pos method, read from the source of the package itself.
func nodeTypes(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	structs := map[string]bool{}
	hasPos := map[string]bool{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *stdast.GenDecl:
				for _, spec := range d.Specs {
					if ts, ok := spec.(*stdast.TypeSpec); ok {
						if _, ok := ts.Type.(*stdast.StructType); ok {
							structs[ts.Name.Name] = true
						}
					}
				}
			case *stdast.FuncDecl:
				if d.Recv != nil && d.Name.Name == "Pos" {
					if star, ok := d.Recv.List[0].Type.(*stdast.StarExpr); ok {
						hasPos[star.X.(*stdast.Ident).Name] = true
					}
				}
			}
		}
	}
	var names []string
	for name := range structs {
		if hasPos[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// TestEveryNodeType fails when a node type is added to the package without
// a sample here, and so without a check that Walk and Dump know it.
func TestEveryNodeType(t *testing.T) {
	nodes := samples()
	types := nodeTypes(t)
	if len(types) < 60 {
		t.Fatalf("found only %d node types in the source of the package", len(types))
	}
	for _, name := range types {
		n, ok := nodes[name]
		if !ok {
			t.Errorf("no sample for the node type %s", name)
			continue
		}
		if got := reflect.TypeOf(n).Elem().Name(); got != name {
			t.Errorf("the sample for %s is a %s", name, got)
		}
	}
	for name := range nodes {
		if i := sort.SearchStrings(types, name); i == len(types) || types[i] != name {
			t.Errorf("the sample %s is not a node type of the package", name)
		}
	}
}

func TestSamples(t *testing.T) {
	for name, n := range samples() {
		t.Run(name, func(t *testing.T) {
			// children and describe panic for a type they do not know.
			var buf bytes.Buffer
			if err := Dump(&buf, n); err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(buf.String(), "\n")
			if !strings.HasPrefix(first, name) {
				t.Errorf("Dump starts with %q, want the kind %s", first, name)
			}

			// Every node lies inside its parent, and no node ends before
			// it starts.
			var stack []Node
			count := 0
			Inspect(n, func(c Node) bool {
				if c == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				count++
				if c.Pos() > c.End() {
					t.Errorf("%T: Pos %d is after End %d", c, c.Pos(), c.End())
				}
				if len(stack) > 0 {
					p := stack[len(stack)-1]
					if _, ok := c.(*CommentGroup); !ok { // a doc comment stands before its declaration
						if _, ok := c.(*Directive); !ok {
							if c.Pos() < p.Pos() || c.End() > p.End() {
								t.Errorf("%T [%d,%d) is outside its parent %T [%d,%d)", c, c.Pos(), c.End(), p, p.Pos(), p.End())
							}
						}
					}
				}
				stack = append(stack, c)
				return true
			})
			if len(stack) != 0 {
				t.Errorf("Inspect left %d nodes open", len(stack))
			}
			if want := strings.Count(buf.String(), "\n"); count != want {
				if _, ok := n.(*RouteLit); !ok { // Dump writes a route on one line
					t.Errorf("Inspect visited %d nodes, Dump wrote %d lines", count, want)
				}
			}
		})
	}
}

// f2 is the tree of:
//
//	func f2(n int) int cant NotFound {
//		if n == 0 {
//			fail NotFound("no such thing", n: n)
//		}
//		return try f1(n) + 1
//	}
func f2() *FuncDecl {
	return &FuncDecl{
		Name: id(6, "f2"),
		Type: &FuncType{
			Func:    1,
			Params:  params(8, 14, &Field{Names: []*Ident{id(9, "n")}, Type: id(11, "int")}),
			Results: &FieldList{List: []*Field{{Type: id(16, "int")}}},
			Cant:    &CantClause{Cant: 20, Tags: []*Ident{id(25, "NotFound")}},
		},
		Body: block(34, 110,
			&IfStmt{
				If:   37,
				Cond: &BinaryExpr{X: id(40, "n"), OpPos: 42, Op: vtoken.Eql, Y: lit(45, vtoken.Int, "0")},
				Body: block(47, 88, &FailStmt{Fail: 51, Call: &TagCall{
					Tag: id(56, "NotFound"), Lparen: 64, Message: lit(65, vtoken.String, `"no such thing"`),
					Pairs: []*MetaPair{{Key: id(82, "n"), Colon: 83, Value: id(85, "n")}}, Rparen: 86,
				}}),
			},
			&ReturnStmt{Return: 91, Results: []Expr{&BinaryExpr{
				X:     &TryExpr{Try: 98, X: &CallExpr{Fun: id(102, "f1"), Lparen: 104, Args: []Expr{id(105, "n")}, Rparen: 106}},
				OpPos: 108, Op: vtoken.Add, Y: lit(110, vtoken.Int, "1"),
			}}},
		),
	}
}

const f2Dump = `FuncDecl
  Name: Ident f2
  Type: FuncType
    Params: FieldList
      Field
        Name: Ident n
        Type: Ident int
    Results: FieldList
      Field
        Type: Ident int
    Cant: CantClause
      Tag: Ident NotFound
  Body: BlockStmt
    IfStmt
      Cond: BinaryExpr ==
        X: Ident n
        Y: BasicLit INT 0
      Body: BlockStmt
        FailStmt
          Call: TagCall
            Tag: Ident NotFound
            Message: BasicLit STRING "no such thing"
            MetaPair
              Key: Ident n
              Value: Ident n
    ReturnStmt
      Result: BinaryExpr +
        X: TryExpr
          X: CallExpr
            Fun: Ident f1
            Arg: Ident n
        Y: BasicLit INT 1
`

func TestDump(t *testing.T) {
	var buf bytes.Buffer
	if err := Dump(&buf, f2()); err != nil {
		t.Fatal(err)
	}
	if buf.String() != f2Dump {
		t.Errorf("Dump wrote:\n%s\nwant:\n%s", buf.String(), f2Dump)
	}
}

func TestDumpDescriptions(t *testing.T) {
	nodes := samples()
	tests := []struct {
		node Node
		want string // the first line of the dump
	}{
		{nodes["Comment"], "Comment /* a..."},
		{nodes["Directive"], "Directive export name"},
		{&Directive{Slash: 1, Name: "packed", Text: "//vare:packed"}, "Directive packed"},
		{nodes["FieldList"].(*FieldList).List[0], "Field variadic"},
		{nodes["BasicLit"], "BasicLit INT 42"},
		{nodes["SliceExpr"], "SliceExpr 3-index"},
		{&TypeAssertExpr{X: id(1, "x"), Lparen: 3, Rparen: 8}, "TypeAssertExpr type"},
		{nodes["CallExpr"], "CallExpr ..."},
		{nodes["UnaryExpr"], "UnaryExpr -"},
		{nodes["RouteStep"], "RouteStep T.M.Tag"},
		{nodes["RouteLit"], "RouteLit f4->f2->f1.AccountIsEmpty"},
		{&EmptyStmt{Semicolon: 1, Implicit: true}, "EmptyStmt implicit"},
		{nodes["IncDecStmt"], "IncDecStmt ++"},
		{nodes["AssignStmt"], "AssignStmt :="},
		{nodes["BranchStmt"], "BranchStmt break"},
		{&CaseClause{Case: 1, Colon: 8}, "CaseClause default"},
		{nodes["RangeStmt"], "RangeStmt :="},
		{&RangeStmt{For: 1, Range: 5, X: id(11, "s"), Body: block(13, 14)}, "RangeStmt"},
		{&TypeSpec{Name: id(1, "A"), Assign: 3, Type: id(5, "B")}, "TypeSpec alias"},
		{nodes["GenDecl"], "GenDecl const group"},
		{&GenDecl{TokPos: 1, Tok: vtoken.Var}, "GenDecl var"},
		{&FuncDecl{Name: id(6, "f"), Type: &FuncType{Func: 1, Params: params(7, 8)}}, "FuncDecl no body"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			var buf bytes.Buffer
			if err := Dump(&buf, tt.node); err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(buf.String(), "\n")
			if first != tt.want {
				t.Errorf("first line = %q, want %q", first, tt.want)
			}
		})
	}
}

func TestDumpPositions(t *testing.T) {
	set := source.NewSet()
	set.Add(&source.File{Name: "f.vare", Content: []byte("x := y\nz++\n")})
	tree := block(1, 11,
		&AssignStmt{Lhs: []Expr{id(1, "x")}, TokPos: 3, Tok: vtoken.Define, Rhs: []Expr{id(6, "y")}},
		&IncDecStmt{X: id(8, "z"), TokPos: 9, Tok: vtoken.Inc},
	)
	var buf bytes.Buffer
	if err := DumpPositions(&buf, tree, set); err != nil {
		t.Fatal(err)
	}
	want := `BlockStmt @1:1
  AssignStmt := @1:1
    Lhs: Ident x @1:1
    Rhs: Ident y @1:6
  IncDecStmt ++ @2:1
    X: Ident z @2:1
`
	if buf.String() != want {
		t.Errorf("DumpPositions wrote:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestInspect(t *testing.T) {
	tree := f2()

	t.Run("every node once, parents first", func(t *testing.T) {
		seen := map[Node]int{}
		var kinds []string
		Inspect(tree, func(n Node) bool {
			if n != nil {
				seen[n]++
				kinds = append(kinds, reflect.TypeOf(n).Elem().Name())
			}
			return true
		})
		for n, count := range seen {
			if count != 1 {
				t.Errorf("%T visited %d times", n, count)
			}
		}
		if want := strings.Count(f2Dump, "\n"); len(seen) != want {
			t.Errorf("visited %d nodes, want %d", len(seen), want)
		}
		if got := strings.Join(kinds[:6], " "); got != "FuncDecl Ident FuncType FieldList Field Ident" {
			t.Errorf("the first nodes are %s", got)
		}
	})

	t.Run("false skips the children", func(t *testing.T) {
		var idents []string
		Inspect(tree, func(n Node) bool {
			if _, ok := n.(*BlockStmt); ok {
				return false
			}
			if x, ok := n.(*Ident); ok {
				idents = append(idents, x.Name)
			}
			return true
		})
		if got := strings.Join(idents, " "); got != "f2 n int int NotFound" {
			t.Errorf("identifiers outside the body: %s", got)
		}
	})
}

func TestNumFields(t *testing.T) {
	tests := []struct {
		name string
		list *FieldList
		want int
	}{
		{"nil", nil, 0},
		{"empty", &FieldList{}, 0},
		{"one unnamed", &FieldList{List: []*Field{{Type: id(1, "int")}}}, 1},
		{"a, b int; c string", &FieldList{List: []*Field{
			{Names: []*Ident{id(1, "a"), id(4, "b")}, Type: id(6, "int")},
			{Names: []*Ident{id(11, "c")}, Type: id(13, "string")},
		}}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.list.NumFields(); got != tt.want {
				t.Errorf("NumFields() = %d, want %d", got, tt.want)
			}
		})
	}
}

type failingWriter struct{}

var errWrite = stdErrors.New("write failed")

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

func TestDumpWriteFailed(t *testing.T) {
	set := source.NewSet()
	tests := []struct {
		name      string
		dump      func() error
		wantRoute string
	}{
		{"Dump", func() error { return Dump(failingWriter{}, id(1, "x")) }, "Dump.DumpWriteFailed"},
		{"DumpPositions", func() error { return DumpPositions(failingWriter{}, id(1, "x"), set) }, "DumpPositions.DumpWriteFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dump()
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if !errors.Is(err, errWrite) {
				t.Errorf("the writer's error is not the cause: %v", err)
			}
		})
	}
}
