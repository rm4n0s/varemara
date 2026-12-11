package ast

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// Dump writes the tree below node to w as indented text: one node a line,
// with the name of the field it stands in, its kind and its important
// values, and its children two spaces further in. It is the format of the
// parser's golden files.
//
//	FuncDecl f2
//	  Type: FuncType
//	    Params: FieldList
//	    Cant: CantClause
//	  Body: BlockStmt
//	    ExprStmt
//	      X: TryExpr
//	        X: CallExpr
//	          Fun: Ident f1
//
// Dump fails with the tag DumpWriteFailed when w does.
func Dump(w io.Writer, node Node) error {
	var buf bytes.Buffer
	dump(&buf, node, "", 0, nil)
	if _, err := w.Write(buf.Bytes()); err != nil {
		return errors.NewErr(TagDumpWriteFailed, err)
	}
	return nil
}

// DumpPositions is Dump with the position of every node after it, as
// "@line:col".
func DumpPositions(w io.Writer, node Node, set *source.Set) error {
	var buf bytes.Buffer
	dump(&buf, node, "", 0, set)
	if _, err := w.Write(buf.Bytes()); err != nil {
		return errors.NewErr(TagDumpWriteFailed, err)
	}
	return nil
}

// TagDumpWriteFailed is the tag of the error that Dump and DumpPositions
// return when their writer fails.
const TagDumpWriteFailed = "DumpWriteFailed"

func dump(buf *bytes.Buffer, n Node, label string, depth int, set *source.Set) {
	buf.WriteString(strings.Repeat("  ", depth))
	if label != "" {
		buf.WriteString(label)
		buf.WriteString(": ")
	}
	buf.WriteString(describe(n))
	if set != nil {
		if p := set.Position(n.Pos()); p.IsValid() {
			fmt.Fprintf(buf, " @%d:%d", p.Line, p.Col)
		}
	}
	buf.WriteByte('\n')
	if _, ok := n.(*RouteLit); ok {
		return // its line holds the whole route
	}
	for _, c := range children(n) {
		dump(buf, c.node, c.label, depth+1, set)
	}
}

// describe returns the kind of a node followed by the values that its
// children do not show.
func describe(n Node) string {
	switch n := n.(type) {
	case *Comment:
		return "Comment " + firstLine(n.Text)
	case *CommentGroup:
		return "CommentGroup"
	case *Directive:
		return strings.TrimRight("Directive "+n.Name+" "+n.Args, " ")
	case *Field:
		if n.Variadic {
			return "Field variadic"
		}
		return "Field"
	case *FieldList:
		return "FieldList"

	case *BadExpr:
		return "BadExpr"
	case *Ident:
		return "Ident " + n.Name
	case *BasicLit:
		return "BasicLit " + n.Kind.String() + " " + n.Value
	case *Ellipsis:
		return "Ellipsis"
	case *FuncLit:
		return "FuncLit"
	case *CompositeLit:
		return "CompositeLit"
	case *ParenExpr:
		return "ParenExpr"
	case *SelectorExpr:
		return "SelectorExpr"
	case *IndexExpr:
		return "IndexExpr"
	case *SliceExpr:
		if n.Slice3 {
			return "SliceExpr 3-index"
		}
		return "SliceExpr"
	case *TypeAssertExpr:
		if n.Type == nil {
			return "TypeAssertExpr type"
		}
		return "TypeAssertExpr"
	case *CallExpr:
		if n.Ellipsis.IsValid() {
			return "CallExpr ..."
		}
		return "CallExpr"
	case *StarExpr:
		return "StarExpr"
	case *UnaryExpr:
		return "UnaryExpr " + n.Op.String()
	case *BinaryExpr:
		return "BinaryExpr " + n.Op.String()
	case *KeyValueExpr:
		return "KeyValueExpr"
	case *TryExpr:
		return "TryExpr"
	case *ContextExpr:
		return "ContextExpr"
	case *RouteStep:
		return "RouteStep " + stepText(n)
	case *RouteLit:
		steps := make([]string, len(n.Steps))
		for i, s := range n.Steps {
			steps[i] = stepText(s)
		}
		return "RouteLit " + strings.Join(steps, "->")

	case *ArrayType:
		return "ArrayType"
	case *SliceType:
		return "SliceType"
	case *DynamicArrayType:
		return "DynamicArrayType"
	case *MapType:
		return "MapType"
	case *StructType:
		return "StructType"
	case *CantClause:
		return "CantClause"
	case *GrowsClause:
		return "GrowsClause"
	case *FuncType:
		return "FuncType"
	case *InterfaceType:
		return "InterfaceType"

	case *MetaPair:
		return "MetaPair"
	case *TagCall:
		return "TagCall"

	case *BadStmt:
		return "BadStmt"
	case *DeclStmt:
		return "DeclStmt"
	case *EmptyStmt:
		if n.Implicit {
			return "EmptyStmt implicit"
		}
		return "EmptyStmt"
	case *LabeledStmt:
		return "LabeledStmt"
	case *ExprStmt:
		return "ExprStmt"
	case *IncDecStmt:
		return "IncDecStmt " + n.Tok.String()
	case *AssignStmt:
		return "AssignStmt " + n.Tok.String()
	case *DeferStmt:
		return "DeferStmt"
	case *ReturnStmt:
		return "ReturnStmt"
	case *BranchStmt:
		return "BranchStmt " + n.Tok.String()
	case *BlockStmt:
		return "BlockStmt"
	case *IfStmt:
		return "IfStmt"
	case *CaseClause:
		if n.List == nil {
			return "CaseClause default"
		}
		return "CaseClause"
	case *SwitchStmt:
		return "SwitchStmt"
	case *TypeSwitchStmt:
		return "TypeSwitchStmt"
	case *ForStmt:
		return "ForStmt"
	case *RangeStmt:
		if n.Key == nil {
			return "RangeStmt"
		}
		return "RangeStmt " + n.Tok.String()
	case *FailStmt:
		return "FailStmt"
	case *GrowStmt:
		return "GrowStmt"
	case *ResumeStmt:
		return "ResumeStmt"

	case *ImportSpec:
		return "ImportSpec"
	case *ValueSpec:
		return "ValueSpec"
	case *TypeSpec:
		if n.Assign.IsValid() {
			return "TypeSpec alias"
		}
		return "TypeSpec"
	case *BadDecl:
		return "BadDecl"
	case *GenDecl:
		if n.Lparen.IsValid() {
			return "GenDecl " + n.Tok.String() + " group"
		}
		return "GenDecl " + n.Tok.String()
	case *FuncDecl:
		if n.Body == nil {
			return "FuncDecl no body"
		}
		return "FuncDecl"
	case *File:
		return "File"
	}
	panic(fmt.Sprintf("ast: unknown node type %T", n))
}

func stepText(s *RouteStep) string {
	names := make([]string, len(s.Names))
	for i, id := range s.Names {
		names[i] = id.Name
	}
	return strings.Join(names, ".")
}

// firstLine returns the first line of a comment, followed by "..." when
// there are more.
func firstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		return text[:i] + "..."
	}
	return text
}
