package ast

import (
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// Node is a node of the syntax tree.
type Node interface {
	Pos() source.Pos // position of the first character of the node
	End() source.Pos // position of the first character after the node
}

// Expr is an expression or a type.
type Expr interface {
	Node
	exprNode()
}

// Stmt is a statement.
type Stmt interface {
	Node
	stmtNode()
}

// Decl is a declaration.
type Decl interface {
	Node
	declNode()
}

// Spec is one entry of an import, const, type or var declaration.
type Spec interface {
	Node
	specNode()
}

// ----------------------------------------------------------------------------
// Comments and directives

// Comment is one // or /* */ comment.
type Comment struct {
	Slash source.Pos // position of the "/" that starts the comment
	Text  string     // the comment as written, without the newline of a // comment
}

// Pos returns the position of the comment.
func (c *Comment) Pos() source.Pos { return c.Slash }

// End returns the position after the comment.
func (c *Comment) End() source.Pos { return c.Slash + source.Pos(len(c.Text)) }

// CommentGroup is a run of comments with no other token and no empty line
// between them.
type CommentGroup struct {
	List []*Comment // len(List) > 0
}

// Pos returns the position of the first comment.
func (g *CommentGroup) Pos() source.Pos { return g.List[0].Pos() }

// End returns the position after the last comment.
func (g *CommentGroup) End() source.Pos { return g.List[len(g.List)-1].End() }

// Directive is a "//vare:" comment above a declaration (SPEC §4.5), such as
// "//vare:export name" or "//vare:include <sqlite3.h>".
type Directive struct {
	Slash source.Pos // position of the "/" that starts the comment
	Name  string     // "export", "extern", "variadic", "import", "link", "include", "embed", "packed", "nostep"; may be empty or unknown
	Args  string     // what follows the name, without surrounding white space
	Text  string     // the comment as written
}

// Pos returns the position of the directive.
func (d *Directive) Pos() source.Pos { return d.Slash }

// End returns the position after the directive.
func (d *Directive) End() source.Pos { return d.Slash + source.Pos(len(d.Text)) }

// ----------------------------------------------------------------------------
// Fields

// Field is a field of a struct, a method or an embedded element of an
// interface, a parameter, a result, or a type parameter.
//
// In a struct, Names are the field names and Tag is the optional tag; an
// embedded field (SPEC §24.3) has no names, and its Type is a type name T, a
// pointer *T to one, either qualified (pkg.T) or with type arguments (T[A]). In an
// interface, a method has one name and a *FuncType as its Type; an embedded
// interface or a type list has no name and its Type is the type, a
// UnaryExpr with token.Tilde, or a BinaryExpr with token.Or. In a parameter
// list, Names may be empty (an unnamed parameter), Variadic is set for
// "...T" (Type is then T), and Default is the default value of "name T = x"
// (SPEC §6). In a type parameter list, Type is the constraint.
type Field struct {
	Doc      *CommentGroup // comment above the field, or nil
	Names    []*Ident      // names, or nil
	Type     Expr          // type, or nil when the parser could not find one
	Ellipsis source.Pos    // position of "..." of a variadic parameter, or NoPos
	Variadic bool          // the parameter is "...T"
	Default  Expr          // default value of a parameter, or nil
	Tag      *BasicLit     // tag of a struct field, or nil
}

// Pos returns the position of the field.
func (f *Field) Pos() source.Pos {
	switch {
	case len(f.Names) > 0:
		return f.Names[0].Pos()
	case f.Ellipsis.IsValid():
		return f.Ellipsis
	case f.Type != nil:
		return f.Type.Pos()
	}
	return source.NoPos
}

// End returns the position after the field.
func (f *Field) End() source.Pos {
	switch {
	case f.Tag != nil:
		return f.Tag.End()
	case f.Default != nil:
		return f.Default.End()
	case f.Type != nil:
		return f.Type.End()
	case len(f.Names) > 0:
		return f.Names[len(f.Names)-1].End()
	}
	return source.NoPos
}

// FieldList is a list of fields between parentheses, braces or brackets.
type FieldList struct {
	Opening source.Pos // position of the opening delimiter, or NoPos
	List    []*Field   // the fields, or nil
	Closing source.Pos // position of the closing delimiter, or NoPos
}

// Pos returns the position of the list.
func (l *FieldList) Pos() source.Pos {
	if l.Opening.IsValid() {
		return l.Opening
	}
	if len(l.List) > 0 {
		return l.List[0].Pos()
	}
	return source.NoPos
}

// End returns the position after the list.
func (l *FieldList) End() source.Pos {
	if l.Closing.IsValid() {
		return l.Closing + 1
	}
	if n := len(l.List); n > 0 {
		return l.List[n-1].End()
	}
	return source.NoPos
}

// NumFields returns the number of parameters, results or fields that the
// list declares: a field with several names counts once for each.
func (l *FieldList) NumFields() int {
	n := 0
	if l != nil {
		for _, f := range l.List {
			m := len(f.Names)
			if m == 0 {
				m = 1
			}
			n += m
		}
	}
	return n
}

// ----------------------------------------------------------------------------
// Expressions

// BadExpr stands for source text that could not be parsed as an expression.
type BadExpr struct {
	From, To source.Pos // the range of the text
}

// Ident is an identifier.
type Ident struct {
	NamePos source.Pos
	Name    string
}

// BasicLit is an integer, floating-point, imaginary, rune or string
// literal.
type BasicLit struct {
	ValuePos source.Pos
	Kind     token.Kind // token.Int, token.Float, token.Imag, token.Rune or token.String
	Value    string     // the literal as written: 42, 0x7f, 3.14, 2i, 'a', "foo", `\m\n\o`
}

// Ellipsis is the "..." of an array type whose length is counted from its
// literal: [...]T{}.
type Ellipsis struct {
	Ellipsis source.Pos
}

// FuncLit is a function literal.
type FuncLit struct {
	Type *FuncType
	Body *BlockStmt
}

// CompositeLit is a composite literal: T{...}.
type CompositeLit struct {
	Type   Expr       // the type, or nil for an element whose type is left out
	Lbrace source.Pos // position of "{"
	Elts   []Expr     // the elements, some of them *KeyValueExpr
	Rbrace source.Pos // position of "}"
}

// ParenExpr is an expression in parentheses.
type ParenExpr struct {
	Lparen source.Pos
	X      Expr
	Rparen source.Pos
}

// SelectorExpr is X.Sel.
type SelectorExpr struct {
	X   Expr
	Sel *Ident
}

// IndexExpr is X[i], and X[A, B] with several indices: an index into an
// array, slice, string or map, or the instantiation of a generic function
// or type. The parser cannot tell them apart; the checker decides by what X
// is.
type IndexExpr struct {
	X       Expr
	Lbrack  source.Pos
	Indices []Expr // len(Indices) > 0
	Rbrack  source.Pos
}

// SliceExpr is X[Low:High] or X[Low:High:Max].
type SliceExpr struct {
	X      Expr
	Lbrack source.Pos
	Low    Expr // or nil
	High   Expr // or nil
	Max    Expr // or nil
	Slice3 bool // two colons were written
	Rbrack source.Pos
}

// TypeAssertExpr is X.(Type). In the header of a type switch it is
// X.(type), and Type is nil.
type TypeAssertExpr struct {
	X      Expr
	Lparen source.Pos
	Type   Expr // or nil for X.(type)
	Rparen source.Pos
}

// CallExpr is a call or a conversion: Fun(Args).
type CallExpr struct {
	Fun      Expr
	Lparen   source.Pos
	Args     []Expr
	Ellipsis source.Pos // position of "..." after the last argument, or NoPos
	Rparen   source.Pos
}

// StarExpr is *X: a pointer type or the value a pointer points to.
type StarExpr struct {
	Star source.Pos
	X    Expr
}

// UnaryExpr is Op X. Op is one of + - ! ^ &, or token.Tilde in a type list
// of a constraint (~int).
type UnaryExpr struct {
	OpPos source.Pos
	Op    token.Kind
	X     Expr
}

// BinaryExpr is X Op Y. In a type list of a constraint Op is token.Or.
type BinaryExpr struct {
	X     Expr
	OpPos source.Pos
	Op    token.Kind
	Y     Expr
}

// KeyValueExpr is Key: Value in a composite literal.
type KeyValueExpr struct {
	Key   Expr
	Colon source.Pos
	Value Expr
}

// TryExpr is "try X" (SPEC §9.1). X is a call.
type TryExpr struct {
	Try source.Pos
	X   Expr
}

// ContextExpr is the keyword "context" as an operand (SPEC §11.1). It is
// always the X of a SelectorExpr; the checker enforces that.
type ContextExpr struct {
	Context source.Pos
}

// RouteStep is one element of a route literal: one dotted name.
//
// It holds the identifiers as they stand in the source, one to three of
// them, because the parser cannot know what they are: "f1" is a function,
// "UserRepo.Save" a method or a function and its tag, and
// "UserRepo.Save.UserAlreadyExists" a method and its tag. Only the last
// step of a route can end in a tag. The checker resolves the names (SPEC
// §8.6).
type RouteStep struct {
	Names []*Ident // len(Names) is 1, 2 or 3
}

// RouteLit is a route written in the source: steps joined by "->" (SPEC
// §8.6), such as f4->f2->f1.AccountIsEmpty. It has at least two steps; a
// route of one step has no "->" and is parsed as an identifier or a
// selector, which the checker turns into a route where one is expected.
type RouteLit struct {
	Steps []*RouteStep // len(Steps) >= 2
}

// Pos returns the position of the first character of the node.
func (x *BadExpr) Pos() source.Pos { return x.From }

// Pos returns the position of the first character of the node.
func (x *Ident) Pos() source.Pos { return x.NamePos }

// Pos returns the position of the first character of the node.
func (x *BasicLit) Pos() source.Pos { return x.ValuePos }

// Pos returns the position of the first character of the node.
func (x *Ellipsis) Pos() source.Pos { return x.Ellipsis }

// Pos returns the position of the first character of the node.
func (x *FuncLit) Pos() source.Pos { return x.Type.Pos() }

// Pos returns the position of the first character of the node.
func (x *CompositeLit) Pos() source.Pos {
	if x.Type != nil {
		return x.Type.Pos()
	}
	return x.Lbrace
}

// Pos returns the position of the first character of the node.
func (x *ParenExpr) Pos() source.Pos { return x.Lparen }

// Pos returns the position of the first character of the node.
func (x *SelectorExpr) Pos() source.Pos { return x.X.Pos() }

// Pos returns the position of the first character of the node.
func (x *IndexExpr) Pos() source.Pos { return x.X.Pos() }

// Pos returns the position of the first character of the node.
func (x *SliceExpr) Pos() source.Pos { return x.X.Pos() }

// Pos returns the position of the first character of the node.
func (x *TypeAssertExpr) Pos() source.Pos { return x.X.Pos() }

// Pos returns the position of the first character of the node.
func (x *CallExpr) Pos() source.Pos { return x.Fun.Pos() }

// Pos returns the position of the first character of the node.
func (x *StarExpr) Pos() source.Pos { return x.Star }

// Pos returns the position of the first character of the node.
func (x *UnaryExpr) Pos() source.Pos { return x.OpPos }

// Pos returns the position of the first character of the node.
func (x *BinaryExpr) Pos() source.Pos { return x.X.Pos() }

// Pos returns the position of the first character of the node.
func (x *KeyValueExpr) Pos() source.Pos { return x.Key.Pos() }

// Pos returns the position of the first character of the node.
func (x *TryExpr) Pos() source.Pos { return x.Try }

// Pos returns the position of the first character of the node.
func (x *ContextExpr) Pos() source.Pos { return x.Context }

// Pos returns the position of the first character of the node.
func (x *RouteStep) Pos() source.Pos { return x.Names[0].Pos() }

// Pos returns the position of the first character of the node.
func (x *RouteLit) Pos() source.Pos { return x.Steps[0].Pos() }

// End returns the position of the first character after the node.
func (x *BadExpr) End() source.Pos { return x.To }

// End returns the position of the first character after the node.
func (x *Ident) End() source.Pos { return x.NamePos + source.Pos(len(x.Name)) }

// End returns the position of the first character after the node.
func (x *BasicLit) End() source.Pos { return x.ValuePos + source.Pos(len(x.Value)) }

// End returns the position of the first character after the node.
func (x *Ellipsis) End() source.Pos { return x.Ellipsis + 3 }

// End returns the position of the first character after the node.
func (x *FuncLit) End() source.Pos { return x.Body.End() }

// End returns the position of the first character after the node.
func (x *CompositeLit) End() source.Pos { return x.Rbrace + 1 }

// End returns the position of the first character after the node.
func (x *ParenExpr) End() source.Pos { return x.Rparen + 1 }

// End returns the position of the first character after the node.
func (x *SelectorExpr) End() source.Pos { return x.Sel.End() }

// End returns the position of the first character after the node.
func (x *IndexExpr) End() source.Pos { return x.Rbrack + 1 }

// End returns the position of the first character after the node.
func (x *SliceExpr) End() source.Pos { return x.Rbrack + 1 }

// End returns the position of the first character after the node.
func (x *TypeAssertExpr) End() source.Pos { return x.Rparen + 1 }

// End returns the position of the first character after the node.
func (x *CallExpr) End() source.Pos { return x.Rparen + 1 }

// End returns the position of the first character after the node.
func (x *StarExpr) End() source.Pos { return x.X.End() }

// End returns the position of the first character after the node.
func (x *UnaryExpr) End() source.Pos { return x.X.End() }

// End returns the position of the first character after the node.
func (x *BinaryExpr) End() source.Pos { return x.Y.End() }

// End returns the position of the first character after the node.
func (x *KeyValueExpr) End() source.Pos { return x.Value.End() }

// End returns the position of the first character after the node.
func (x *TryExpr) End() source.Pos { return x.X.End() }

// End returns the position of the first character after the node.
func (x *ContextExpr) End() source.Pos { return x.Context + source.Pos(len("context")) }

// End returns the position of the first character after the node.
func (x *RouteStep) End() source.Pos { return x.Names[len(x.Names)-1].End() }

// End returns the position of the first character after the node.
func (x *RouteLit) End() source.Pos { return x.Steps[len(x.Steps)-1].End() }

func (*BadExpr) exprNode()        {}
func (*Ident) exprNode()          {}
func (*BasicLit) exprNode()       {}
func (*Ellipsis) exprNode()       {}
func (*FuncLit) exprNode()        {}
func (*CompositeLit) exprNode()   {}
func (*ParenExpr) exprNode()      {}
func (*SelectorExpr) exprNode()   {}
func (*IndexExpr) exprNode()      {}
func (*SliceExpr) exprNode()      {}
func (*TypeAssertExpr) exprNode() {}
func (*CallExpr) exprNode()       {}
func (*StarExpr) exprNode()       {}
func (*UnaryExpr) exprNode()      {}
func (*BinaryExpr) exprNode()     {}
func (*KeyValueExpr) exprNode()   {}
func (*TryExpr) exprNode()        {}
func (*ContextExpr) exprNode()    {}
func (*RouteLit) exprNode()       {}

// ----------------------------------------------------------------------------
// Types

// ArrayType is [Len]Elt. Len is an *Ellipsis for [...]Elt.
type ArrayType struct {
	Lbrack source.Pos
	Len    Expr
	Elt    Expr
}

// SliceType is []Elt.
type SliceType struct {
	Lbrack source.Pos
	Elt    Expr
}

// DynamicArrayType is [dynamic]Elt (SPEC §5).
type DynamicArrayType struct {
	Lbrack source.Pos
	Elt    Expr
}

// MapType is map[Key]Value.
type MapType struct {
	Map   source.Pos
	Key   Expr
	Value Expr
}

// StructType is struct{...}.
type StructType struct {
	Struct source.Pos
	Fields *FieldList
}

// CantClause is the "cant" of a signature with the tags it declares (SPEC
// §6, §9). A bare "cant" has no tags and is still a clause.
type CantClause struct {
	Cant source.Pos
	Tags []*Ident // or nil
}

// GrowsClause is the "grows" of a signature with the tags it declares (SPEC
// §6, §10).
type GrowsClause struct {
	Grows source.Pos
	Tags  []*Ident // len(Tags) > 0 unless the source is wrong
}

// FuncType is the signature of a function: its parameters, its results and
// what it can't do and grows.
type FuncType struct {
	Func    source.Pos   // position of "func", or NoPos for a method of an interface
	Params  *FieldList   // never nil
	Results *FieldList   // or nil
	Cant    *CantClause  // or nil
	Grows   *GrowsClause // or nil
}

// InterfaceType is interface{...}. Methods holds its methods, its embedded
// interfaces and its type lists (see Field).
type InterfaceType struct {
	Interface source.Pos
	Methods   *FieldList
}

// Pos returns the position of the first character of the node.
func (x *ArrayType) Pos() source.Pos { return x.Lbrack }

// Pos returns the position of the first character of the node.
func (x *SliceType) Pos() source.Pos { return x.Lbrack }

// Pos returns the position of the first character of the node.
func (x *DynamicArrayType) Pos() source.Pos { return x.Lbrack }

// Pos returns the position of the first character of the node.
func (x *MapType) Pos() source.Pos { return x.Map }

// Pos returns the position of the first character of the node.
func (x *StructType) Pos() source.Pos { return x.Struct }

// Pos returns the position of the first character of the node.
func (x *CantClause) Pos() source.Pos { return x.Cant }

// Pos returns the position of the first character of the node.
func (x *GrowsClause) Pos() source.Pos { return x.Grows }

// Pos returns the position of the first character of the node.
func (x *FuncType) Pos() source.Pos {
	if x.Func.IsValid() || x.Params == nil {
		return x.Func
	}
	return x.Params.Pos()
}

// Pos returns the position of the first character of the node.
func (x *InterfaceType) Pos() source.Pos { return x.Interface }

// End returns the position of the first character after the node.
func (x *ArrayType) End() source.Pos { return x.Elt.End() }

// End returns the position of the first character after the node.
func (x *SliceType) End() source.Pos { return x.Elt.End() }

// End returns the position of the first character after the node.
func (x *DynamicArrayType) End() source.Pos { return x.Elt.End() }

// End returns the position of the first character after the node.
func (x *MapType) End() source.Pos { return x.Value.End() }

// End returns the position of the first character after the node.
func (x *StructType) End() source.Pos { return x.Fields.End() }

// End returns the position of the first character after the node.
func (x *CantClause) End() source.Pos {
	if n := len(x.Tags); n > 0 {
		return x.Tags[n-1].End()
	}
	return x.Cant + source.Pos(len("cant"))
}

// End returns the position of the first character after the node.
func (x *GrowsClause) End() source.Pos {
	if n := len(x.Tags); n > 0 {
		return x.Tags[n-1].End()
	}
	return x.Grows + source.Pos(len("grows"))
}

// End returns the position of the first character after the node.
func (x *FuncType) End() source.Pos {
	switch {
	case x.Grows != nil:
		return x.Grows.End()
	case x.Cant != nil:
		return x.Cant.End()
	case x.Results != nil:
		return x.Results.End()
	}
	return x.Params.End()
}

// End returns the position of the first character after the node.
func (x *InterfaceType) End() source.Pos { return x.Methods.End() }

func (*ArrayType) exprNode()        {}
func (*SliceType) exprNode()        {}
func (*DynamicArrayType) exprNode() {}
func (*MapType) exprNode()          {}
func (*StructType) exprNode()       {}
func (*FuncType) exprNode()         {}
func (*InterfaceType) exprNode()    {}

// ----------------------------------------------------------------------------
// Tag calls

// MetaPair is one "key: value" of a fail or grow statement.
type MetaPair struct {
	Key   *Ident
	Colon source.Pos
	Value Expr
}

// TagCall is Tag("message", key: value, ...) in a fail statement and
// Tag(key: value, ...) in a grow statement (SPEC §9.2, §10.1).
type TagCall struct {
	Tag     *Ident
	Lparen  source.Pos
	Message Expr // the message of fail; nil in grow
	Pairs   []*MetaPair
	Rparen  source.Pos
}

// Pos returns the position of the first character of the node.
func (x *MetaPair) Pos() source.Pos { return x.Key.Pos() }

// Pos returns the position of the first character of the node.
func (x *TagCall) Pos() source.Pos { return x.Tag.Pos() }

// End returns the position of the first character after the node.
func (x *MetaPair) End() source.Pos { return x.Value.End() }

// End returns the position of the first character after the node.
func (x *TagCall) End() source.Pos { return x.Rparen + 1 }

// ----------------------------------------------------------------------------
// Statements

// BadStmt stands for source text that could not be parsed as a statement.
type BadStmt struct {
	From, To source.Pos
}

// DeclStmt is a declaration in a statement list.
type DeclStmt struct {
	Decl Decl // a *GenDecl with token.Const, token.Type or token.Var
}

// EmptyStmt is an empty statement.
type EmptyStmt struct {
	Semicolon source.Pos // position of the ";" that follows
	Implicit  bool       // the ";" is not in the source
}

// LabeledStmt is Label: Stmt.
type LabeledStmt struct {
	Label *Ident
	Colon source.Pos
	Stmt  Stmt
}

// ExprStmt is an expression used as a statement.
type ExprStmt struct {
	X Expr
}

// IncDecStmt is X++ or X--.
type IncDecStmt struct {
	X      Expr
	TokPos source.Pos
	Tok    token.Kind // token.Inc or token.Dec
}

// AssignStmt is an assignment or a short variable declaration.
type AssignStmt struct {
	Lhs    []Expr
	TokPos source.Pos
	Tok    token.Kind // token.Assign, token.Define or an assignment operator
	Rhs    []Expr
}

// DeferStmt is "defer Call" (SPEC §7).
type DeferStmt struct {
	Defer source.Pos
	Call  Expr // a *CallExpr unless the source is wrong
}

// ReturnStmt is a return statement.
type ReturnStmt struct {
	Return  source.Pos
	Results []Expr // or nil
}

// BranchStmt is break, continue or fallthrough.
type BranchStmt struct {
	TokPos source.Pos
	Tok    token.Kind // token.Break, token.Continue or token.Fallthrough
	Label  *Ident     // or nil
}

// BlockStmt is a list of statements in braces.
type BlockStmt struct {
	Lbrace source.Pos
	List   []Stmt
	Rbrace source.Pos // position of "}", or NoPos when it is missing
}

// IfStmt is an if statement.
type IfStmt struct {
	If   source.Pos
	Init Stmt // or nil
	Cond Expr
	Body *BlockStmt
	Else Stmt // a *BlockStmt, an *IfStmt, or nil
}

// CaseClause is a case of a switch or of a type switch.
type CaseClause struct {
	Case  source.Pos
	List  []Expr // the expressions or types; nil for default
	Colon source.Pos
	Body  []Stmt
}

// SwitchStmt is a switch on a value.
type SwitchStmt struct {
	Switch source.Pos
	Init   Stmt       // or nil
	Tag    Expr       // or nil
	Body   *BlockStmt // *CaseClause only
}

// TypeSwitchStmt is a switch on a type.
type TypeSwitchStmt struct {
	Switch source.Pos
	Init   Stmt       // or nil
	Assign Stmt       // "x := y.(type)" as an *AssignStmt, or "y.(type)" as an *ExprStmt
	Body   *BlockStmt // *CaseClause only
}

// ForStmt is a for statement without range.
type ForStmt struct {
	For  source.Pos
	Init Stmt // or nil
	Cond Expr // or nil
	Post Stmt // or nil
	Body *BlockStmt
}

// RangeStmt is a for statement with range.
type RangeStmt struct {
	For    source.Pos
	Key    Expr       // or nil
	Value  Expr       // or nil
	TokPos source.Pos // position of Tok, or NoPos when Key is nil
	Tok    token.Kind // token.Illegal when Key is nil, else token.Assign or token.Define
	Range  source.Pos // position of "range"
	X      Expr       // what is ranged over
	Body   *BlockStmt
}

// FailStmt is "fail Tag(...)", which makes an error, or "fail X", which
// passes one on (SPEC §9.2). Exactly one of Call and X is set.
type FailStmt struct {
	Fail source.Pos
	Call *TagCall // or nil
	X    Expr     // or nil
}

// GrowStmt is "grow Tag(...)" (SPEC §10.1).
type GrowStmt struct {
	Grow source.Pos
	Call *TagCall
}

// ResumeStmt is "resume Place { ... }" (SPEC §8.4).
type ResumeStmt struct {
	Resume source.Pos
	Place  Expr
	Body   *BlockStmt
}

// Pos returns the position of the first character of the node.
func (s *BadStmt) Pos() source.Pos { return s.From }

// Pos returns the position of the first character of the node.
func (s *DeclStmt) Pos() source.Pos { return s.Decl.Pos() }

// Pos returns the position of the first character of the node.
func (s *EmptyStmt) Pos() source.Pos { return s.Semicolon }

// Pos returns the position of the first character of the node.
func (s *LabeledStmt) Pos() source.Pos { return s.Label.Pos() }

// Pos returns the position of the first character of the node.
func (s *ExprStmt) Pos() source.Pos { return s.X.Pos() }

// Pos returns the position of the first character of the node.
func (s *IncDecStmt) Pos() source.Pos { return s.X.Pos() }

// Pos returns the position of the first character of the node.
func (s *AssignStmt) Pos() source.Pos { return s.Lhs[0].Pos() }

// Pos returns the position of the first character of the node.
func (s *DeferStmt) Pos() source.Pos { return s.Defer }

// Pos returns the position of the first character of the node.
func (s *ReturnStmt) Pos() source.Pos { return s.Return }

// Pos returns the position of the first character of the node.
func (s *BranchStmt) Pos() source.Pos { return s.TokPos }

// Pos returns the position of the first character of the node.
func (s *BlockStmt) Pos() source.Pos { return s.Lbrace }

// Pos returns the position of the first character of the node.
func (s *IfStmt) Pos() source.Pos { return s.If }

// Pos returns the position of the first character of the node.
func (s *CaseClause) Pos() source.Pos { return s.Case }

// Pos returns the position of the first character of the node.
func (s *SwitchStmt) Pos() source.Pos { return s.Switch }

// Pos returns the position of the first character of the node.
func (s *TypeSwitchStmt) Pos() source.Pos { return s.Switch }

// Pos returns the position of the first character of the node.
func (s *ForStmt) Pos() source.Pos { return s.For }

// Pos returns the position of the first character of the node.
func (s *RangeStmt) Pos() source.Pos { return s.For }

// Pos returns the position of the first character of the node.
func (s *FailStmt) Pos() source.Pos { return s.Fail }

// Pos returns the position of the first character of the node.
func (s *GrowStmt) Pos() source.Pos { return s.Grow }

// Pos returns the position of the first character of the node.
func (s *ResumeStmt) Pos() source.Pos { return s.Resume }

// End returns the position of the first character after the node.
func (s *BadStmt) End() source.Pos { return s.To }

// End returns the position of the first character after the node.
func (s *DeclStmt) End() source.Pos { return s.Decl.End() }

// End returns the position of the first character after the node.
func (s *EmptyStmt) End() source.Pos {
	if s.Implicit {
		return s.Semicolon
	}
	return s.Semicolon + 1
}

// End returns the position of the first character after the node.
func (s *LabeledStmt) End() source.Pos { return s.Stmt.End() }

// End returns the position of the first character after the node.
func (s *ExprStmt) End() source.Pos { return s.X.End() }

// End returns the position of the first character after the node.
func (s *IncDecStmt) End() source.Pos { return s.TokPos + 2 }

// End returns the position of the first character after the node.
func (s *AssignStmt) End() source.Pos { return s.Rhs[len(s.Rhs)-1].End() }

// End returns the position of the first character after the node.
func (s *DeferStmt) End() source.Pos { return s.Call.End() }

// End returns the position of the first character after the node.
func (s *ReturnStmt) End() source.Pos {
	if n := len(s.Results); n > 0 {
		return s.Results[n-1].End()
	}
	return s.Return + source.Pos(len("return"))
}

// End returns the position of the first character after the node.
func (s *BranchStmt) End() source.Pos {
	if s.Label != nil {
		return s.Label.End()
	}
	return s.TokPos + source.Pos(len(s.Tok.String()))
}

// End returns the position of the first character after the node.
func (s *BlockStmt) End() source.Pos {
	if s.Rbrace.IsValid() {
		return s.Rbrace + 1
	}
	if n := len(s.List); n > 0 {
		return s.List[n-1].End()
	}
	return s.Lbrace + 1
}

// End returns the position of the first character after the node.
func (s *IfStmt) End() source.Pos {
	if s.Else != nil {
		return s.Else.End()
	}
	return s.Body.End()
}

// End returns the position of the first character after the node.
func (s *CaseClause) End() source.Pos {
	if n := len(s.Body); n > 0 {
		return s.Body[n-1].End()
	}
	return s.Colon + 1
}

// End returns the position of the first character after the node.
func (s *SwitchStmt) End() source.Pos { return s.Body.End() }

// End returns the position of the first character after the node.
func (s *TypeSwitchStmt) End() source.Pos { return s.Body.End() }

// End returns the position of the first character after the node.
func (s *ForStmt) End() source.Pos { return s.Body.End() }

// End returns the position of the first character after the node.
func (s *RangeStmt) End() source.Pos { return s.Body.End() }

// End returns the position of the first character after the node.
func (s *FailStmt) End() source.Pos {
	switch {
	case s.Call != nil:
		return s.Call.End()
	case s.X != nil:
		return s.X.End()
	}
	return s.Fail + source.Pos(len("fail"))
}

// End returns the position of the first character after the node.
func (s *GrowStmt) End() source.Pos {
	if s.Call != nil {
		return s.Call.End()
	}
	return s.Grow + source.Pos(len("grow"))
}

// End returns the position of the first character after the node.
func (s *ResumeStmt) End() source.Pos { return s.Body.End() }

func (*BadStmt) stmtNode()        {}
func (*DeclStmt) stmtNode()       {}
func (*EmptyStmt) stmtNode()      {}
func (*LabeledStmt) stmtNode()    {}
func (*ExprStmt) stmtNode()       {}
func (*IncDecStmt) stmtNode()     {}
func (*AssignStmt) stmtNode()     {}
func (*DeferStmt) stmtNode()      {}
func (*ReturnStmt) stmtNode()     {}
func (*BranchStmt) stmtNode()     {}
func (*BlockStmt) stmtNode()      {}
func (*IfStmt) stmtNode()         {}
func (*CaseClause) stmtNode()     {}
func (*SwitchStmt) stmtNode()     {}
func (*TypeSwitchStmt) stmtNode() {}
func (*ForStmt) stmtNode()        {}
func (*RangeStmt) stmtNode()      {}
func (*FailStmt) stmtNode()       {}
func (*GrowStmt) stmtNode()       {}
func (*ResumeStmt) stmtNode()     {}

// ----------------------------------------------------------------------------
// Declarations

// ImportSpec is one import.
type ImportSpec struct {
	Doc  *CommentGroup // or nil
	Name *Ident        // the local name, "." or "_"; or nil
	Path *BasicLit     // the import path, a string literal
}

// ValueSpec is one entry of a const or var declaration.
type ValueSpec struct {
	Doc        *CommentGroup // or nil
	Directives []*Directive  // "//vare:" comments directly above, or nil (SPEC §14.5)
	Names      []*Ident      // len(Names) > 0
	Type       Expr          // or nil
	Values     []Expr        // or nil
}

// TypeSpec is one entry of a type declaration.
type TypeSpec struct {
	Doc        *CommentGroup // or nil
	Directives []*Directive  // "//vare:" comments directly above, or nil
	Name       *Ident
	TypeParams *FieldList // type parameters, or nil
	Assign     source.Pos // position of "=" of an alias declaration, or NoPos
	Type       Expr
}

// Pos returns the position of the first character of the node.
func (s *ImportSpec) Pos() source.Pos {
	if s.Name != nil {
		return s.Name.Pos()
	}
	return s.Path.Pos()
}

// Pos returns the position of the first character of the node.
func (s *ValueSpec) Pos() source.Pos { return s.Names[0].Pos() }

// Pos returns the position of the first character of the node.
func (s *TypeSpec) Pos() source.Pos { return s.Name.Pos() }

// End returns the position of the first character after the node.
func (s *ImportSpec) End() source.Pos { return s.Path.End() }

// End returns the position of the first character after the node.
func (s *ValueSpec) End() source.Pos {
	if n := len(s.Values); n > 0 {
		return s.Values[n-1].End()
	}
	if s.Type != nil {
		return s.Type.End()
	}
	return s.Names[len(s.Names)-1].End()
}

// End returns the position of the first character after the node.
func (s *TypeSpec) End() source.Pos {
	if s.Type != nil {
		return s.Type.End()
	}
	return s.Name.End()
}

func (*ImportSpec) specNode() {}
func (*ValueSpec) specNode()  {}
func (*TypeSpec) specNode()   {}

// BadDecl stands for source text that could not be parsed as a declaration.
type BadDecl struct {
	From, To source.Pos
}

// GenDecl is an import, const, type or var declaration, with one spec or a
// parenthesized group of them.
type GenDecl struct {
	Doc        *CommentGroup // or nil
	Directives []*Directive  // "//vare:" comments directly above, or nil
	TokPos     source.Pos
	Tok        token.Kind // token.Import, token.Const, token.Type or token.Var
	Lparen     source.Pos // position of "(", or NoPos
	Specs      []Spec
	Rparen     source.Pos // position of ")", or NoPos
}

// FuncDecl is a function or method declaration.
type FuncDecl struct {
	Doc        *CommentGroup // or nil
	Directives []*Directive  // "//vare:" comments directly above, or nil
	Recv       *FieldList    // the receiver of a method, or nil
	Name       *Ident
	TypeParams *FieldList // type parameters, or nil
	Type       *FuncType  // Type.Func is the position of "func"
	Body       *BlockStmt // or nil for a function without a body (//vare:extern)
}

// Pos returns the position of the first character of the node.
func (d *BadDecl) Pos() source.Pos { return d.From }

// Pos returns the position of the first character of the node.
func (d *GenDecl) Pos() source.Pos { return d.TokPos }

// Pos returns the position of the first character of the node.
func (d *FuncDecl) Pos() source.Pos { return d.Type.Func }

// End returns the position of the first character after the node.
func (d *BadDecl) End() source.Pos { return d.To }

// End returns the position of the first character after the node.
func (d *GenDecl) End() source.Pos {
	if d.Rparen.IsValid() {
		return d.Rparen + 1
	}
	if n := len(d.Specs); n > 0 {
		return d.Specs[n-1].End()
	}
	return d.TokPos + source.Pos(len(d.Tok.String()))
}

// End returns the position of the first character after the node.
func (d *FuncDecl) End() source.Pos {
	if d.Body != nil {
		return d.Body.End()
	}
	return d.Type.End()
}

func (*BadDecl) declNode()  {}
func (*GenDecl) declNode()  {}
func (*FuncDecl) declNode() {}

// ----------------------------------------------------------------------------
// Files

// File is one source file.
type File struct {
	Doc        *CommentGroup   // comment above the package clause, or nil
	Directives []*Directive    // "//vare:" comments above the package clause, or nil
	Package    source.Pos      // position of "package"
	Name       *Ident          // the package name
	Decls      []Decl          // the declarations, imports included
	Imports    []*ImportSpec   // the imports of the file, in order
	Comments   []*CommentGroup // every comment of the file, in order
	FileStart  source.Pos      // position of the first byte of the file
	FileEnd    source.Pos      // position after the last byte of the file
}

// Pos returns the position of the package clause.
func (f *File) Pos() source.Pos { return f.Package }

// End returns the position after the last declaration, or after the package
// name.
func (f *File) End() source.Pos {
	if n := len(f.Decls); n > 0 {
		return f.Decls[n-1].End()
	}
	if f.Name != nil {
		return f.Name.End()
	}
	return f.Package + source.Pos(len("package"))
}
