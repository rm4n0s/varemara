package lower

import (
	"bufio"
	"io"
	"math"
	"strconv"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// The lowered form as a file (SPEC §22.4): a text with the whole program, which
// ReadFile makes the same program of again. docs/qualification/LOWERED.md has
// the format. The writer below and the reader (read.go) share the words of the
// format and nothing else.

// fileHead is the first line of a file, with the version of the format.
const fileHead = "varemara lowered 2"

// wordLine is the second line of the file of a program for a word of 32 bits. A
// file without it is for one of 64 bits.
const wordLine = "word 32"

// The words that stand for a type; a struct with such a name is quoted.
var typeWords = map[string]Type{
	"int8": Int8Type, "int16": Int16Type, "int32": Int32Type, "int64": Int64Type,
	"uint8": Uint8Type, "uint16": Uint16Type, "uint32": Uint32Type, "uint64": Uint64Type,
	"float32": Float32Type, "float64": Float64Type, "bool": BoolType, "ptr": RawPtr,
	"func": nil, "void": nil,
}

// unaryWords, whyWords and atomicWords are the names that the file has for the
// operations of one value, for the reasons of a conversion of a pointer, and
// for the atomic operations.
var (
	unaryWords  = map[Op]string{Neg: "neg", Not: "not", Compl: "compl", Sqrt: "sqrt", BitLen: "bitlen", TrailingZeros: "trailingzeros"}
	whyWords    = map[Why]string{WhyInterface: "interface", WhyFunction: "function", WhyBlock: "block", WhySource: "source", WhyRuntime: "runtime", WhyBytes: "bytes", WhyArray: "array", WhyNothing: "nothing"}
	atomicWords = map[AtomicOp]string{
		AtomicLoad: "load", AtomicStore: "store", AtomicSwap: "swap", AtomicAdd: "add", AtomicAnd: "and", AtomicOr: "or",
		AtomicCompareAndSwap: "cas", RegisterLoad: "registerload", RegisterStore: "registerstore",
	}
)

// WriteFile writes the program to w in the format of LOWERED.md. The positions
// are those of set.
//
// It fails with LoweredWriteFailed when w does, and with NotLowered for a
// program that the format has no word for: one with vectors
// (Options.NoSIMD leaves none).
func WriteFile(w io.Writer, p *Program, set *source.Set) error {
	f := &fileWriter{w: bufio.NewWriter(w), set: set, files: map[string]int{}}
	f.program(p)
	if f.missing != "" {
		return errors.New(TagNotLowered, "the file of the lowered form has no word for a part of the program", "part", f.missing)
	}
	if err := f.w.Flush(); err != nil {
		return errors.NewErr(TagLoweredWriteFailed, err)
	}
	return nil
}

type fileWriter struct {
	w       *bufio.Writer
	set     *source.Set
	files   map[string]int // the numbers of the source files, from 1
	file    string         // the file of the function that is written
	depth   int
	words   *Layout
	missing string // the first part of the program that the format does not have
}

// put writes the parts of a line, one after the other. An error of the writer
// stays in the bufio.Writer, which Flush reports.
func (f *fileWriter) put(parts ...string) {
	for _, s := range parts {
		_, _ = f.w.WriteString(s)
	}
}

// begin starts a line at the current depth.
func (f *fileWriter) begin(parts ...string) {
	for range f.depth {
		_ = f.w.WriteByte('\t')
	}
	f.put(parts...)
}

// line writes a whole line.
func (f *fileWriter) line(parts ...string) {
	f.begin(parts...)
	f.put("\n")
}

// end ends the line of a statement or of a function with its position: line and
// column, with the number of the file in front when it is not that of the
// function.
func (f *fileWriter) end(at source.Pos) {
	if p := f.set.Position(at); p.File != "" {
		f.put(" !")
		if p.File != f.file {
			f.put(strconv.Itoa(f.files[p.File]), ":")
		}
		f.put(strconv.Itoa(p.Line), ":", strconv.Itoa(p.Col))
	}
	f.put("\n")
}

func (f *fileWriter) lack(part string) string {
	if f.missing == "" {
		f.missing = part
	}
	return "?"
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// name returns a name as the file has it: as it is, or quoted when it has
// another character than a letter, a digit and "_".
func name(s string) string {
	plain := s != ""
	for i := range len(s) {
		plain = plain && isWord(s[i])
	}
	if plain {
		return s
	}
	return strconv.QuoteToASCII(s)
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func (f *fileWriter) program(p *Program) {
	f.line(fileHead)
	f.words = p.Words()
	if f.words != Layout64 {
		f.line(wordLine)
	}
	if p.Origin.Target != "" {
		f.line("target ", strconv.QuoteToASCII(p.Origin.Target))
	}
	if p.Origin.Entry != "" {
		f.line("entry ", strconv.QuoteToASCII(p.Origin.Entry))
	}
	if p.Origin.Base != 0 {
		f.line("base ", strconv.FormatUint(p.Origin.Base, 10))
	}
	if p.Origin.Sanitizer != "" {
		f.line("sanitize ", strconv.QuoteToASCII(p.Origin.Sanitizer))
	}
	for _, name := range p.Origin.Files {
		f.line("written ", strconv.QuoteToASCII(name))
	}
	for _, file := range f.set.Files() {
		// The set of a test has some files twice: the package, and the package
		// with its tests.
		if f.files[file.Name] == 0 {
			f.files[file.Name] = len(f.files) + 1
			f.line("file ", strconv.Itoa(len(f.files)), " ", strconv.QuoteToASCII(file.Name))
		}
	}
	for _, t := range p.Types {
		f.structType(t)
	}
	for _, d := range p.Data {
		f.line("data @", name(d.Symbol), " ", strconv.QuoteToASCII(string(d.Bytes)))
	}
	for _, g := range p.Globals {
		f.begin("global @", name(g.Symbol), " ", f.typeOf(g.Type))
		if g.ReadOnly {
			f.put(" readonly")
		}
		if g.Extern != "" {
			f.put(" extern ", strconv.QuoteToASCII(g.Extern))
		}
		for _, more := range g.Names {
			f.put(" name ", strconv.QuoteToASCII(more))
		}
		for _, more := range g.EndNames {
			f.put(" endname ", strconv.QuoteToASCII(more))
		}
		if g.Init != nil {
			f.put(" = ")
			f.static(g.Init)
		}
		f.put("\n")
	}
	for _, fn := range p.Funcs {
		f.function(fn)
	}
	for _, fn := range p.Inits {
		f.line("init @", name(fn.Symbol))
	}
	for _, r := range roles(p) {
		if *r.fn != nil {
			f.line(r.word, " @", name((*r.fn).Symbol))
		}
	}
	for _, t := range p.CallShapes {
		f.line("shape ", f.typeOf(t))
	}
	for _, s := range p.Sites {
		f.line("site ", strconv.QuoteToASCII(s.File), " ", strconv.Itoa(s.Line), " ", strconv.Itoa(s.Col))
	}
	for _, c := range p.Counters {
		f.line("counter ", strconv.QuoteToASCII(c.File), " ", strconv.Itoa(c.Line), " ", strconv.Itoa(c.Col), " ", strconv.Itoa(c.EndLine), " ", strconv.Itoa(c.EndCol))
	}
	for _, r := range p.Renamed {
		f.line("renamed ", name(r.Symbol), " ", name(r.Was))
	}
	f.line("end ", strconv.Itoa(len(p.Types)), " ", strconv.Itoa(len(p.Data)), " ", strconv.Itoa(len(p.Globals)), " ", strconv.Itoa(len(p.Funcs)))
}

// A role is a function that the program names for what it does.
type role struct {
	word string
	fn   **Func
}

func roles(p *Program) []role {
	return []role{{"start", &p.Start}, {"check", &p.Check}, {"thread", &p.Thread}, {"asanreport", &p.AsanReport}}
}

func (f *fileWriter) structType(t *Struct) {
	f.begin("type ", f.typeOf(t), " size ", itoa(f.words.SizeOf(t)), " align ", itoa(f.words.AlignOf(t)))
	if t.Builtin {
		f.put(" builtin")
	}
	if t.Packed {
		f.put(" packed")
	}
	if t.Union {
		f.put(" union")
	}
	if t.Vec != nil {
		f.put(" vector ", f.typeOf(&Array{Len: int64(t.Vec.N), Elem: t.Vec.Elem}))
	}
	if t.Elem != nil {
		word := " slice "
		if t.Dynamic {
			word = " dynamic "
		}
		f.put(word, f.typeOf(t.Elem))
	}
	f.put(" {\n")
	f.depth++
	for i, field := range t.Fields {
		f.line(name(field.Name), " ", f.typeOf(field.Type), " at ", itoa(f.words.OffsetOf(t, i)))
	}
	f.depth--
	f.line("}")
}

func (f *fileWriter) typeOf(t Type) string {
	switch t := t.(type) {
	case nil:
		return "void"
	case *Int, *Float, *Bool:
		return t.String()
	case *Ptr:
		if t.Elem == nil {
			return "ptr"
		}
		return "*" + f.typeOf(t.Elem)
	case *Struct:
		if _, taken := typeWords[t.Name]; taken {
			return strconv.QuoteToASCII(t.Name)
		}
		return name(t.Name)
	case *Array:
		return "[" + itoa(t.Len) + "]" + f.typeOf(t.Elem)
	case *FuncPtr:
		s := "func("
		for i, p := range t.Params {
			if i > 0 {
				s += ", "
			}
			s += f.typeOf(p)
		}
		return s + ") " + f.typeOf(t.Result)
	}
	return f.lack("the type " + t.String())
}

func (f *fileWriter) function(fn *Func) {
	f.file = ""
	at := f.set.Position(fn.Pos)
	f.begin("func @", name(fn.Symbol), " ", strconv.QuoteToASCII(fn.Name), " (")
	for i, p := range fn.Params {
		if i > 0 {
			f.put(", ")
		}
		f.local(p)
	}
	f.put(") ", f.typeOf(fn.Result))
	if fn.Extern != "" {
		f.put(" extern ", strconv.QuoteToASCII(fn.Extern))
		if fn.Variadic > 0 {
			f.put(" variadic ", strconv.Itoa(fn.Variadic))
		}
	}
	if fn.Module != "" {
		f.put(" import ", strconv.QuoteToASCII(fn.Module))
	}
	if fn.Export != "" {
		f.put(" export ", strconv.QuoteToASCII(fn.Export))
	}
	if fn.CPU != 0 {
		f.put(" cpu ", strconv.QuoteToASCII(fn.CPU.String()))
	}
	if fn.OwnCtx != nil {
		f.put(" context %", name(fn.OwnCtx.Name))
	}
	if fn.HasBody {
		f.put(" {")
	}
	f.end(fn.Pos)
	if !fn.HasBody {
		return
	}
	f.file = at.File
	f.depth++
	for _, l := range fn.Locals {
		f.begin("var ")
		f.local(l)
		f.put("\n")
	}
	f.stmts(fn.Body)
	f.depth--
	f.line("}")
}

func (f *fileWriter) local(l *Local) {
	f.put("%", name(l.Name), " ", f.typeOf(l.Type))
	if l.Temp {
		f.put(" temp")
	}
}

func (f *fileWriter) stmts(list []Stmt) {
	for _, s := range list {
		f.stmt(s)
	}
}

// body writes the statements of a part of s, and the brace that ends it.
func (f *fileWriter) body(list []Stmt) {
	f.depth++
	f.stmts(list)
	f.depth--
	f.begin("}")
}

func (f *fileWriter) stmt(s Stmt) {
	f.begin()
	switch s := s.(type) {
	case *Assign:
		f.dst(s.Dst)
		f.expr(s.Src)
	case *CallStmt:
		f.dst(s.Dst)
		f.put("call ")
		f.expr(s.Fn)
		f.args(s.Args)
		if s.Site != NoSite {
			f.put(" site ", strconv.Itoa(s.Site))
		}
	case *Atomic:
		f.dst(s.Dst)
		f.put("atomic ", atomicWords[s.Op])
		f.args(append([]Expr{s.Addr}, s.Args...))
	case *NilCheck:
		f.put("notnil ")
		f.expr(s.Ptr)
		f.placeNumber(s.Place)
	case *If:
		f.put("if ")
		f.expr(s.Cond)
		f.put(" {")
		f.end(s.At)
		f.body(s.Then)
		if len(s.Else) > 0 {
			f.put(" else {\n")
			f.body(s.Else)
		}
		f.put("\n")
		return
	case *Loop:
		f.put("loop ", name(s.Label.Name), " {")
		f.end(s.At)
		f.body(s.Body)
		f.put("\n")
		return
	case *Block:
		f.put("block ", name(s.Label.Name), " {")
		f.end(s.At)
		f.body(s.Stmts)
		f.put("\n")
		return
	case *Break:
		f.put("break ", name(s.Label.Name))
	case *Return:
		f.put("return")
		if s.Value != nil {
			f.put(" ")
			f.expr(s.Value)
		}
	case *Panic:
		f.put("panic ", s.Kind.String())
		f.args(s.Args)
		f.placeNumber(s.Place)
	default:
		f.lack("a statement of vectors")
	}
	f.end(s.Pos())
}

// placeNumber writes the number of the place of a panic, and nothing for 0.
func (f *fileWriter) placeNumber(n int) {
	if n != 0 {
		f.put(" at ", strconv.Itoa(n))
	}
}

// dst writes the place that a statement stores in, and nothing for nil.
func (f *fileWriter) dst(p Place) {
	if p != nil {
		f.place(p)
		f.put(" = ")
	}
}

func (f *fileWriter) args(list []Expr) {
	f.put("(")
	for i, e := range list {
		if i > 0 {
			f.put(", ")
		}
		f.expr(e)
	}
	f.put(")")
}

func (f *fileWriter) place(p Place) {
	switch p := p.(type) {
	case *LocalRef:
		f.put("%", name(p.Local.Name))
	case *GlobalRef:
		f.put("@", name(p.Global.Symbol))
	case *Deref:
		f.put("(*")
		f.expr(p.Ptr)
		f.put(")")
	case *FieldOf:
		f.place(p.X)
		f.put(".", fieldWord(p.X.Type().(*Struct), p.Index))
	case *IndexOf:
		f.place(p.X)
		f.put("[")
		f.expr(p.Index)
		f.put("]")
	default:
		f.lack("an element of a vector")
	}
}

// fieldWord returns the name of a field, with its index when a field before it
// has the same name: "_~2".
func fieldWord(t *Struct, index int) string {
	for i, field := range t.Fields {
		if field.Name == t.Fields[index].Name {
			if i < index {
				return name(field.Name) + "~" + strconv.Itoa(index)
			}
			break
		}
	}
	return name(t.Fields[index].Name)
}

func (f *fileWriter) expr(e Expr) {
	switch e := e.(type) {
	case *Const:
		f.put(f.constant(e))
	case *Zero:
		f.put("zero(", f.typeOf(e.Typ), ")")
	case *Load:
		f.place(e.X)
	case *AddrOf:
		f.put("&")
		f.place(e.X)
	case *Unary:
		f.put(unaryWords[e.Op], "(")
		f.expr(e.X)
		f.put(")")
	case *Binary:
		f.put("(")
		f.expr(e.X)
		f.put(" ", e.Op.String())
		if e.Wide {
			f.put("?")
		}
		f.put(" ")
		f.expr(e.Y)
		f.put(")")
	case *Convert:
		word := "convert"
		if e.Saturating {
			word = "saturate"
		}
		if e.Why != WhyUnsaid {
			word += "." + whyWords[e.Why]
		}
		f.put(word, "(", f.typeOf(e.To), ", ")
		f.expr(e.X)
		f.put(")")
	case *FuncAddr:
		f.put("fn(@", name(e.Fn.Symbol), ")")
	case *DataAddr:
		f.put("data(@", name(e.Data.Symbol), ")")
	case *CPUFeatures:
		f.put("cpufeatures")
	default:
		f.lack("an operation on vectors")
	}
}

// constant returns a constant: a number with its type behind it, but for an
// int64. What has no such form, the bits of a NaN or an address that is a
// number, is "bits(0x..., type)".
func (f *fileWriter) constant(c *Const) string {
	switch t := c.Typ.(type) {
	case *Bool:
		if c.Bits <= 1 {
			return strconv.FormatBool(c.Bits == 1)
		}
	case *Float:
		if math.IsNaN(c.Float) || math.IsInf(c.Float, 0) {
			return "bits(0x" + strconv.FormatUint(math.Float64bits(c.Float), 16) + ", " + f.typeOf(t) + ")"
		}
		return strconv.FormatFloat(c.Float, 'g', -1, 64) + ":" + t.String()
	case *Int:
		if t.Signed && t.Bits == 64 {
			return itoa(int64(c.Bits))
		}
		if t.Signed {
			return itoa(signExtend(c.Bits, t.Bits)) + ":" + t.String()
		}
		return strconv.FormatUint(c.Bits<<(64-uint(t.Bits))>>(64-uint(t.Bits)), 10) + ":" + t.String()
	case *Ptr, *FuncPtr:
		if c.Bits == 0 {
			return "nil:" + f.typeOf(t)
		}
	}
	return "bits(0x" + strconv.FormatUint(c.Bits, 16) + ", " + f.typeOf(c.Typ) + ")"
}

func (f *fileWriter) static(s Static) {
	switch s := s.(type) {
	case nil:
		f.put("_")
	case *Const:
		f.put(f.constant(s))
	case *DataAddr:
		f.put("data(@", name(s.Data.Symbol), ")")
	case *FuncAddr:
		f.put("fn(@", name(s.Fn.Symbol), ")")
	case *GlobalAddr:
		f.put("&@", name(s.Global.Symbol))
	case *StaticList:
		f.put("list(", f.typeOf(s.Typ))
		for _, e := range s.Elems {
			f.put(", ")
			f.static(e)
		}
		f.put(")")
	}
}

// The tags of the errors of WriteFile.
const (
	// TagLoweredWriteFailed is the error of WriteFile when its writer fails.
	TagLoweredWriteFailed = "LoweredWriteFailed"
	// TagNotLowered is the error of WriteFile for a program with vectors.
	TagNotLowered = "NotLowered"
)
