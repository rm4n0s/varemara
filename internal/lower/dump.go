package lower

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// Dump writes the program as text: the struct types of the program, the
// constant bytes, the globals, then the functions. It is the form that the
// tests of this package compare, and what "varemara dev lower" shows.
//
// It fails with the tag DumpWriteFailed when w does.
func Dump(w io.Writer, p *Program) error {
	d := &dumper{w: bufio.NewWriter(w)}
	d.program(p)
	if err := d.w.Flush(); err != nil {
		return errors.NewErr(TagDumpWriteFailed, err)
	}
	return nil
}

type dumper struct {
	w     *bufio.Writer
	depth int
}

// printf writes a line at the current depth. An error of the writer stays
// in the bufio.Writer, which Flush reports.
func (d *dumper) printf(format string, args ...any) {
	for i := 0; i < d.depth; i++ {
		_ = d.w.WriteByte('\t')
	}
	_, _ = fmt.Fprintf(d.w, format, args...)
	_ = d.w.WriteByte('\n')
}

func (d *dumper) program(p *Program) {
	sep := false
	blank := func() {
		if sep {
			d.printf("")
		}
		sep = false
	}
	for _, t := range p.Types {
		if t.Builtin {
			continue
		}
		blank()
		packed := ""
		if t.Packed {
			packed = "packed "
		}
		if t.Vec != nil {
			packed = "align " + strconv.FormatInt(p.Words().AlignOf(t), 10) + " "
		}
		d.printf("type %s %sstruct {", t.Name, packed)
		d.depth++
		for _, f := range t.Fields {
			d.printf("%s %s", f.Name, f.Type)
		}
		d.depth--
		d.printf("}")
		sep = true
	}
	blank()
	for _, data := range p.Data {
		d.printf("data %s %s", data.Symbol, strconv.Quote(string(data.Bytes)))
		sep = true
	}
	for _, g := range p.Globals {
		line := "global " + g.Symbol + " " + g.Type.String()
		if g.Init != nil {
			line += " = " + staticString(g.Init)
		}
		if g.ReadOnly {
			line += " readonly"
		}
		if g.Extern != "" {
			line += " extern " + strconv.Quote(g.Extern)
		}
		d.printf("%s", line)
		sep = true
	}
	for _, f := range p.Funcs {
		blank()
		d.function(f)
		sep = true
	}
	if len(p.Inits) > 0 {
		blank()
	}
	for _, f := range p.Inits {
		d.printf("init %s", f.Symbol)
	}
	if p.Start != nil {
		d.printf("start %s", p.Start.Symbol)
	}
	if p.Check != nil {
		d.printf("check %s", p.Check.Symbol)
	}
	if p.Thread != nil {
		d.printf("thread %s", p.Thread.Symbol)
	}
	for i, s := range p.Sites {
		if s.Line == 0 {
			d.printf("site %d unavailable", i+1)
			continue
		}
		d.printf("site %d %s:%d:%d", i+1, s.File, s.Line, s.Col)
	}
}

func (d *dumper) function(f *Func) {
	var params []string
	for _, p := range f.Params {
		params = append(params, p.Name+" "+p.Type.String())
	}
	head := "func " + f.Symbol + "(" + strings.Join(params, ", ") + ")"
	if f.Result != nil {
		head += " " + f.Result.String()
	}
	if f.Extern != "" {
		head += " extern " + strconv.Quote(f.Extern)
		if f.Variadic > 0 {
			head += " variadic " + strconv.Itoa(f.Variadic)
		}
	}
	if f.Module != "" {
		head += " import " + strconv.Quote(f.Module)
	}
	if f.Export != "" {
		head += " export " + strconv.Quote(f.Export)
	}
	if f.CPU != 0 {
		head += " cpu " + strconv.Quote(f.CPU.String())
	}
	if !f.HasBody {
		d.printf("%s", head)
		return
	}
	d.printf("%s {", head)
	d.depth++
	for _, l := range f.Locals {
		d.printf("var %s %s", l.Name, l.Type)
	}
	d.stmts(f.Body)
	d.depth--
	d.printf("}")
}

func (d *dumper) stmts(list []Stmt) {
	for _, s := range list {
		d.stmt(s)
	}
}

func (d *dumper) body(head string, list []Stmt) {
	d.printf("%s {", head)
	d.depth++
	d.stmts(list)
	d.depth--
}

func (d *dumper) stmt(s Stmt) {
	switch s := s.(type) {
	case *Assign:
		d.printf("%s = %s", placeString(s.Dst), exprString(s.Src))
	case *CallStmt:
		var args []string
		for _, a := range s.Args {
			args = append(args, exprString(a))
		}
		call := "call " + exprString(s.Fn) + "(" + strings.Join(args, ", ") + ")"
		if s.Dst != nil {
			call = placeString(s.Dst) + " = " + call
		}
		if s.Site != NoSite {
			call += " site " + strconv.Itoa(s.Site)
		}
		d.printf("%s", call)
	case *Atomic:
		args := []string{exprString(s.Addr)}
		for _, a := range s.Args {
			args = append(args, exprString(a))
		}
		op := "atomic " + s.Op.String() + "(" + strings.Join(args, ", ") + ")"
		if s.Dst != nil {
			op = placeString(s.Dst) + " = " + op
		}
		d.printf("%s", op)
	case *NilCheck:
		d.printf("notnil %s", exprString(s.Ptr))
	case *If:
		d.body("if "+exprString(s.Cond), s.Then)
		if len(s.Else) > 0 {
			d.body("} else", s.Else)
		}
		d.printf("}")
	case *Loop:
		d.body("loop "+s.Label.Name, s.Body)
		d.printf("}")
	case *Block:
		d.body("block "+s.Label.Name, s.Stmts)
		d.printf("}")
	case *Break:
		d.printf("break %s", s.Label.Name)
	case *Return:
		if s.Value != nil {
			d.printf("return %s", exprString(s.Value))
		} else {
			d.printf("return")
		}
	case *Panic:
		var args []string
		for _, a := range s.Args {
			args = append(args, exprString(a))
		}
		d.printf("panic %s(%s)", s.Kind, strings.Join(args, ", "))
	case *VecStore:
		line := "store(" + exprString(s.Ptr) + ", " + exprString(s.X)
		if s.Len != nil {
			line += ", " + exprString(s.Len)
		}
		d.printf("%s)", line)
	default:
		d.printf("?%T", s)
	}
}

// placeString writes a place: x, @global, *p, s.field, a[i].
func placeString(p Place) string {
	switch p := p.(type) {
	case *LocalRef:
		return p.Local.Name
	case *GlobalRef:
		return "@" + p.Global.Symbol
	case *Deref:
		return "*" + atom(exprString(p.Ptr))
	case *FieldOf:
		return atom(placeString(p.X)) + "." + p.X.Type().(*Struct).Fields[p.Index].Name
	case *IndexOf:
		return atom(placeString(p.X)) + "[" + exprString(p.Index) + "]"
	case *VecElem:
		return atom(placeString(p.X)) + ".[" + exprString(p.Index) + "]"
	}
	return fmt.Sprintf("?%T", p)
}

// atom puts s in parentheses when a postfix or prefix operator could not
// be written next to it as it stands.
func atom(s string) string {
	if strings.HasPrefix(s, "*") || strings.HasPrefix(s, "&") || strings.HasPrefix(s, "-") ||
		strings.HasPrefix(s, "!") || strings.HasPrefix(s, "^") {
		return "(" + s + ")"
	}
	return s
}

// exprString writes an expression. A constant that is not an int64, a
// float64 or a bool has its type after a colon.
func exprString(e Expr) string {
	switch e := e.(type) {
	case *Const:
		return constString(e)
	case *Zero:
		return "zero(" + e.Typ.String() + ")"
	case *Load:
		return placeString(e.X)
	case *AddrOf:
		return "&" + atom(placeString(e.X))
	case *Unary:
		return e.Op.String() + atom(exprString(e.X))
	case *Binary:
		op := e.Op.String()
		if e.Wide {
			op += "?"
		}
		return "(" + exprString(e.X) + " " + op + " " + exprString(e.Y) + ")"
	case *Convert:
		name := "convert"
		if e.Saturating {
			name = "saturate"
		}
		return name + "(" + e.To.String() + ", " + exprString(e.X) + ")"
	case *FuncAddr:
		return e.Fn.Symbol
	case *DataAddr:
		return "&" + e.Data.Symbol
	case VecExpr:
		return vecString(e)
	case *CPUFeatures:
		return "cpufeatures"
	}
	return fmt.Sprintf("?%T", e)
}

func constString(c *Const) string {
	switch t := c.Typ.(type) {
	case *Bool:
		if c.Bits != 0 {
			return "true"
		}
		return "false"
	case *Float:
		s := strconv.FormatFloat(c.Float, 'g', -1, t.Bits)
		if !strings.ContainsAny(s, ".eIN") {
			s += ".0"
		}
		if math.Signbit(c.Float) && c.Float == 0 {
			s = "-0.0"
		}
		if t.Bits != 64 {
			s += ":" + t.String()
		}
		return s
	case *Int:
		var s string
		if t.Signed {
			s = strconv.FormatInt(signExtend(c.Bits, t.Bits), 10)
		} else {
			s = strconv.FormatUint(c.Bits, 10)
		}
		if t.Bits != 64 || !t.Signed {
			s += ":" + t.String()
		}
		return s
	case *Ptr, *FuncPtr:
		if c.Bits == 0 {
			return "nil"
		}
		return "0x" + strconv.FormatUint(c.Bits, 16) + ":" + c.Typ.String()
	}
	return "?const"
}

// signExtend returns the low bits of v as a signed number.
func signExtend(v uint64, bits int) int64 {
	shift := 64 - uint(bits)
	return int64(v<<shift) >> shift
}

func staticString(s Static) string {
	switch s := s.(type) {
	case nil:
		return "zero"
	case *Const:
		return constString(s)
	case *DataAddr:
		return "&" + s.Data.Symbol
	case *FuncAddr:
		return s.Fn.Symbol
	case *GlobalAddr:
		return "&" + s.Global.Symbol
	case *StaticList:
		var parts []string
		for _, e := range s.Elems {
			parts = append(parts, staticString(e))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return "?static"
}

// TagDumpWriteFailed is the tag of the error that Dump returns when its
// writer fails.
const TagDumpWriteFailed = "DumpWriteFailed"
