package ast

import "fmt"

// child is a node below another one, with the name of the field it stands
// in. The label is empty for the elements of a list that is the body of its
// parent (the statements of a block, the declarations of a file).
type child struct {
	label string
	node  Node
}

// childList collects the children of a node, leaving out what is nil.
type childList []child

func (c *childList) add(label string, n Node) {
	*c = append(*c, child{label, n})
}

func addIdents(c *childList, label string, list []*Ident) {
	for _, x := range list {
		c.add(label, x)
	}
}

func addExprs(c *childList, label string, list []Expr) {
	for _, x := range list {
		c.add(label, x)
	}
}

func addStmts(c *childList, label string, list []Stmt) {
	for _, x := range list {
		c.add(label, x)
	}
}

func addDirectives(c *childList, list []*Directive) {
	for _, d := range list {
		c.add("Directive", d)
	}
}

// children returns the nodes directly below n, in the order of the source.
// It panics for a node type it does not know: every node type of this
// package must have a case here, which a test checks.
func children(n Node) []child {
	var c childList
	switch n := n.(type) {
	case *Comment, *Directive, *BadExpr, *Ident, *BasicLit, *Ellipsis, *ContextExpr, *BadStmt, *EmptyStmt, *BadDecl:
		// no children

	case *CommentGroup:
		for _, x := range n.List {
			c.add("", x)
		}

	case *Field:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addIdents(&c, "Name", n.Names)
		if n.Type != nil {
			c.add("Type", n.Type)
		}
		if n.Default != nil {
			c.add("Default", n.Default)
		}
		if n.Tag != nil {
			c.add("Tag", n.Tag)
		}

	case *FieldList:
		for _, f := range n.List {
			c.add("", f)
		}

	// Expressions
	case *FuncLit:
		c.add("Type", n.Type)
		c.add("Body", n.Body)
	case *CompositeLit:
		if n.Type != nil {
			c.add("Type", n.Type)
		}
		addExprs(&c, "Elt", n.Elts)
	case *ParenExpr:
		c.add("X", n.X)
	case *SelectorExpr:
		c.add("X", n.X)
		c.add("Sel", n.Sel)
	case *IndexExpr:
		c.add("X", n.X)
		addExprs(&c, "Index", n.Indices)
	case *SliceExpr:
		c.add("X", n.X)
		if n.Low != nil {
			c.add("Low", n.Low)
		}
		if n.High != nil {
			c.add("High", n.High)
		}
		if n.Max != nil {
			c.add("Max", n.Max)
		}
	case *TypeAssertExpr:
		c.add("X", n.X)
		if n.Type != nil {
			c.add("Type", n.Type)
		}
	case *CallExpr:
		c.add("Fun", n.Fun)
		addExprs(&c, "Arg", n.Args)
	case *StarExpr:
		c.add("X", n.X)
	case *UnaryExpr:
		c.add("X", n.X)
	case *BinaryExpr:
		c.add("X", n.X)
		c.add("Y", n.Y)
	case *KeyValueExpr:
		c.add("Key", n.Key)
		c.add("Value", n.Value)
	case *TryExpr:
		c.add("X", n.X)
	case *RouteStep:
		addIdents(&c, "Name", n.Names)
	case *RouteLit:
		for _, s := range n.Steps {
			c.add("", s)
		}

	// Types
	case *ArrayType:
		if n.Len != nil {
			c.add("Len", n.Len)
		}
		c.add("Elt", n.Elt)
	case *SliceType:
		c.add("Elt", n.Elt)
	case *DynamicArrayType:
		c.add("Elt", n.Elt)
	case *MapType:
		c.add("Key", n.Key)
		c.add("Value", n.Value)
	case *StructType:
		c.add("Fields", n.Fields)
	case *CantClause:
		addIdents(&c, "Tag", n.Tags)
	case *GrowsClause:
		addIdents(&c, "Tag", n.Tags)
	case *FuncType:
		if n.Params != nil {
			c.add("Params", n.Params)
		}
		if n.Results != nil {
			c.add("Results", n.Results)
		}
		if n.Cant != nil {
			c.add("Cant", n.Cant)
		}
		if n.Grows != nil {
			c.add("Grows", n.Grows)
		}
	case *InterfaceType:
		c.add("Methods", n.Methods)

	// Tag calls
	case *MetaPair:
		c.add("Key", n.Key)
		c.add("Value", n.Value)
	case *TagCall:
		c.add("Tag", n.Tag)
		if n.Message != nil {
			c.add("Message", n.Message)
		}
		for _, p := range n.Pairs {
			c.add("", p)
		}

	// Statements
	case *DeclStmt:
		c.add("", n.Decl)
	case *LabeledStmt:
		c.add("Label", n.Label)
		c.add("Stmt", n.Stmt)
	case *ExprStmt:
		c.add("X", n.X)
	case *IncDecStmt:
		c.add("X", n.X)
	case *AssignStmt:
		addExprs(&c, "Lhs", n.Lhs)
		addExprs(&c, "Rhs", n.Rhs)
	case *DeferStmt:
		c.add("Call", n.Call)
	case *ReturnStmt:
		addExprs(&c, "Result", n.Results)
	case *BranchStmt:
		if n.Label != nil {
			c.add("Label", n.Label)
		}
	case *BlockStmt:
		addStmts(&c, "", n.List)
	case *IfStmt:
		if n.Init != nil {
			c.add("Init", n.Init)
		}
		c.add("Cond", n.Cond)
		c.add("Body", n.Body)
		if n.Else != nil {
			c.add("Else", n.Else)
		}
	case *CaseClause:
		addExprs(&c, "Case", n.List)
		addStmts(&c, "", n.Body)
	case *SwitchStmt:
		if n.Init != nil {
			c.add("Init", n.Init)
		}
		if n.Tag != nil {
			c.add("Tag", n.Tag)
		}
		c.add("Body", n.Body)
	case *TypeSwitchStmt:
		if n.Init != nil {
			c.add("Init", n.Init)
		}
		c.add("Assign", n.Assign)
		c.add("Body", n.Body)
	case *ForStmt:
		if n.Init != nil {
			c.add("Init", n.Init)
		}
		if n.Cond != nil {
			c.add("Cond", n.Cond)
		}
		if n.Post != nil {
			c.add("Post", n.Post)
		}
		c.add("Body", n.Body)
	case *RangeStmt:
		if n.Key != nil {
			c.add("Key", n.Key)
		}
		if n.Value != nil {
			c.add("Value", n.Value)
		}
		c.add("X", n.X)
		c.add("Body", n.Body)
	case *FailStmt:
		if n.Call != nil {
			c.add("Call", n.Call)
		}
		if n.X != nil {
			c.add("X", n.X)
		}
	case *GrowStmt:
		if n.Call != nil {
			c.add("Call", n.Call)
		}
	case *ResumeStmt:
		c.add("Place", n.Place)
		c.add("Body", n.Body)

	// Declarations
	case *ImportSpec:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		if n.Name != nil {
			c.add("Name", n.Name)
		}
		c.add("Path", n.Path)
	case *ValueSpec:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addDirectives(&c, n.Directives)
		addIdents(&c, "Name", n.Names)
		if n.Type != nil {
			c.add("Type", n.Type)
		}
		addExprs(&c, "Value", n.Values)
	case *TypeSpec:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addDirectives(&c, n.Directives)
		c.add("Name", n.Name)
		if n.TypeParams != nil {
			c.add("TypeParams", n.TypeParams)
		}
		if n.Type != nil {
			c.add("Type", n.Type)
		}
	case *GenDecl:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addDirectives(&c, n.Directives)
		for _, s := range n.Specs {
			c.add("", s)
		}
	case *FuncDecl:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addDirectives(&c, n.Directives)
		if n.Recv != nil {
			c.add("Recv", n.Recv)
		}
		c.add("Name", n.Name)
		if n.TypeParams != nil {
			c.add("TypeParams", n.TypeParams)
		}
		c.add("Type", n.Type)
		if n.Body != nil {
			c.add("Body", n.Body)
		}

	case *File:
		if n.Doc != nil {
			c.add("Doc", n.Doc)
		}
		addDirectives(&c, n.Directives)
		if n.Name != nil {
			c.add("Name", n.Name)
		}
		for _, d := range n.Decls {
			c.add("", d)
		}

	default:
		panic(fmt.Sprintf("ast: unknown node type %T", n))
	}
	return c
}

// Visitor is called by Walk for every node. When Visit returns a visitor w
// that is not nil, Walk visits the children of the node with w and then
// calls w.Visit(nil).
type Visitor interface {
	Visit(node Node) (w Visitor)
}

// Walk goes through the tree below node in the order of the source, node
// first. The comments of a file that are not attached to a declaration
// (File.Comments) are not visited.
func Walk(v Visitor, node Node) {
	if v = v.Visit(node); v == nil {
		return
	}
	for _, c := range children(node) {
		Walk(v, c.node)
	}
	v.Visit(nil)
}

type inspector func(Node) bool

func (f inspector) Visit(node Node) Visitor {
	if f(node) {
		return f
	}
	return nil
}

// Inspect goes through the tree below node in the order of the source and
// calls f for every node, node first. When f returns false the children of
// that node are skipped; otherwise f(nil) is called after them.
func Inspect(node Node, f func(Node) bool) {
	Walk(inspector(f), node)
}
