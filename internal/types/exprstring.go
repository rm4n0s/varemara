package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// ExprString writes the expression x in a short form, for messages: the
// bodies of function literals and the elements of composite literals are
// left out.
func ExprString(x ast.Expr) string {
	var b strings.Builder
	writeExpr(&b, x)
	return b.String()
}

func writeExprList(b *strings.Builder, list []ast.Expr) {
	for i, x := range list {
		if i > 0 {
			b.WriteString(", ")
		}
		writeExpr(b, x)
	}
}

func writeFields(b *strings.Builder, list *ast.FieldList, sep string) {
	if list == nil {
		return
	}
	for i, f := range list.List {
		if i > 0 {
			b.WriteString(sep)
		}
		for j, name := range f.Names {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString(name.Name)
		}
		if f.Type == nil {
			continue
		}
		if sig, isMethod := f.Type.(*ast.FuncType); isMethod && len(f.Names) == 1 && sep == "; " {
			writeSigExpr(b, sig)
			continue
		}
		if len(f.Names) > 0 {
			b.WriteByte(' ')
		}
		if f.Variadic {
			b.WriteString("...")
		}
		writeExpr(b, f.Type)
		if f.Default != nil {
			b.WriteString(" = ")
			writeExpr(b, f.Default)
		}
	}
}

func writeSigExpr(b *strings.Builder, sig *ast.FuncType) {
	b.WriteByte('(')
	writeFields(b, sig.Params, ", ")
	b.WriteByte(')')
	if res := sig.Results; res != nil && len(res.List) > 0 {
		b.WriteByte(' ')
		if len(res.List) == 1 && len(res.List[0].Names) == 0 {
			writeExpr(b, res.List[0].Type)
		} else {
			b.WriteByte('(')
			writeFields(b, res, ", ")
			b.WriteByte(')')
		}
	}
	if sig.Cant != nil {
		b.WriteString(" cant")
		for i, tag := range sig.Cant.Tags {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteByte(' ')
			b.WriteString(tag.Name)
		}
	}
	if sig.Grows != nil {
		b.WriteString(" grows")
		for i, tag := range sig.Grows.Tags {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteByte(' ')
			b.WriteString(tag.Name)
		}
	}
}

func writeExpr(b *strings.Builder, x ast.Expr) {
	switch x := x.(type) {
	case nil:
	case *ast.BadExpr:
		b.WriteString("(bad expr)")
	case *ast.Ident:
		b.WriteString(x.Name)
	case *ast.BasicLit:
		b.WriteString(x.Value)
	case *ast.Ellipsis:
		b.WriteString("...")
	case *ast.FuncLit:
		b.WriteString("(func")
		writeSigExpr(b, x.Type)
		b.WriteString(" literal)")
	case *ast.CompositeLit:
		writeExpr(b, x.Type)
		b.WriteString("{…}")
	case *ast.ParenExpr:
		b.WriteByte('(')
		writeExpr(b, x.X)
		b.WriteByte(')')
	case *ast.SelectorExpr:
		writeExpr(b, x.X)
		b.WriteByte('.')
		b.WriteString(x.Sel.Name)
	case *ast.IndexExpr:
		writeExpr(b, x.X)
		b.WriteByte('[')
		writeExprList(b, x.Indices)
		b.WriteByte(']')
	case *ast.SliceExpr:
		writeExpr(b, x.X)
		b.WriteByte('[')
		writeExpr(b, x.Low)
		b.WriteByte(':')
		writeExpr(b, x.High)
		if x.Slice3 {
			b.WriteByte(':')
			writeExpr(b, x.Max)
		}
		b.WriteByte(']')
	case *ast.TypeAssertExpr:
		writeExpr(b, x.X)
		b.WriteString(".(")
		if x.Type == nil {
			b.WriteString("type")
		} else {
			writeExpr(b, x.Type)
		}
		b.WriteByte(')')
	case *ast.CallExpr:
		writeExpr(b, x.Fun)
		b.WriteByte('(')
		writeExprList(b, x.Args)
		if x.Ellipsis.IsValid() {
			b.WriteString("...")
		}
		b.WriteByte(')')
	case *ast.StarExpr:
		b.WriteByte('*')
		writeExpr(b, x.X)
	case *ast.UnaryExpr:
		if x.Op == token.Range {
			b.WriteString("range ")
		} else {
			b.WriteString(x.Op.String())
		}
		writeExpr(b, x.X)
	case *ast.BinaryExpr:
		writeExpr(b, x.X)
		b.WriteByte(' ')
		b.WriteString(x.Op.String())
		b.WriteByte(' ')
		writeExpr(b, x.Y)
	case *ast.KeyValueExpr:
		writeExpr(b, x.Key)
		b.WriteString(": ")
		writeExpr(b, x.Value)
	case *ast.TryExpr:
		b.WriteString("try ")
		writeExpr(b, x.X)
	case *ast.ContextExpr:
		b.WriteString("context")
	case *ast.RouteLit:
		for i, step := range x.Steps {
			if i > 0 {
				b.WriteString("->")
			}
			for j, name := range step.Names {
				if j > 0 {
					b.WriteByte('.')
				}
				b.WriteString(name.Name)
			}
		}
	case *ast.ArrayType:
		b.WriteByte('[')
		writeExpr(b, x.Len)
		b.WriteByte(']')
		writeExpr(b, x.Elt)
	case *ast.SliceType:
		b.WriteString("[]")
		writeExpr(b, x.Elt)
	case *ast.DynamicArrayType:
		b.WriteString("[dynamic]")
		writeExpr(b, x.Elt)
	case *ast.MapType:
		b.WriteString("map[")
		writeExpr(b, x.Key)
		b.WriteByte(']')
		writeExpr(b, x.Value)
	case *ast.StructType:
		b.WriteString("struct{")
		writeFields(b, x.Fields, "; ")
		b.WriteByte('}')
	case *ast.FuncType:
		b.WriteString("func")
		writeSigExpr(b, x)
	case *ast.InterfaceType:
		b.WriteString("interface{")
		writeFields(b, x.Methods, "; ")
		b.WriteByte('}')
	default:
		b.WriteString("(expression)")
	}
}
