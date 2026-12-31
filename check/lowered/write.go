package lowered

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Write returns the program in the format of its file. A program that Read made
// of a file gives the bytes of that file again.
func Write(p *Program) []byte {
	w := &writer{}
	w.line(firstLine)
	if p.Word == 4 {
		w.line("word 32")
	}
	if p.Target != "" {
		w.line("target ", text(p.Target))
	}
	if p.Entry != "" {
		w.line("entry ", text(p.Entry))
	}
	if p.Base != 0 {
		w.line("base ", strconv.FormatUint(p.Base, 10))
	}
	if p.Sanitizer != "" {
		w.line("sanitize ", text(p.Sanitizer))
	}
	for _, name := range p.Written {
		w.line("written ", text(name))
	}
	for _, f := range p.Files {
		w.line("file ", strconv.Itoa(f.Number), " ", text(f.Name))
	}
	for _, s := range p.Types {
		w.structType(s)
	}
	for _, d := range p.Data {
		w.line("data @", name(d.Name), " ", text(d.Bytes))
	}
	for _, g := range p.Globals {
		w.global(g)
	}
	for _, f := range p.Functions {
		w.function(f)
	}
	for _, f := range p.Inits {
		w.line("init @", name(f.Name))
	}
	for _, x := range []struct {
		word string
		f    *Function
	}{{"start", p.Start}, {"check", p.Check}, {"thread", p.Thread}, {"asanreport", p.AsanReport}} {
		if x.f != nil {
			w.line(x.word, " @", name(x.f.Name))
		}
	}
	for _, t := range p.Shapes {
		w.line("shape ", t.text)
	}
	for _, s := range p.Sites {
		w.line("site ", text(s.Text), " ", strconv.Itoa(s.Line), " ", strconv.Itoa(s.Column))
	}
	for _, c := range p.Counters {
		w.line("counter ", text(c.Text), " ", strconv.Itoa(c.Line), " ", strconv.Itoa(c.Column),
			" ", strconv.Itoa(c.EndLine), " ", strconv.Itoa(c.EndColumn))
	}
	for _, r := range p.Renamed {
		w.line("renamed ", name(r.New), " ", name(r.Old))
	}
	w.line("end ", strconv.Itoa(len(p.Types)), " ", strconv.Itoa(len(p.Data)), " ",
		strconv.Itoa(len(p.Globals)), " ", strconv.Itoa(len(p.Functions)))
	return w.out
}

// Text returns a function in the format of the file, for a test that has to know
// whether two programs have the same one.
func Text(f *Function) string {
	w := &writer{}
	w.function(f)
	return string(w.out)
}

type writer struct {
	out  []byte
	tabs int
	file int // the file of the function that is written
}

func (w *writer) line(parts ...string) {
	for range w.tabs {
		w.out = append(w.out, '\t')
	}
	for _, p := range parts {
		w.out = append(w.out, p...)
	}
	w.out = append(w.out, '\n')
}

// text is a text in double quotes, with everything outside ASCII escaped.
func text(s string) string { return strconv.QuoteToASCII(s) }

// name is a name, in quotes when it has another character than a letter, a
// digit and _.
func name(s string) string {
	for i := range len(s) {
		if !wordByte(s[i]) {
			return text(s)
		}
	}
	if s == "" {
		return text(s)
	}
	return s
}

// typeName is the name of a struct, which is in quotes also when it is the name
// of a type of the format.
func typeName(s string) string {
	if slices.Contains(basic(), s) || s == "void" || s == "func" {
		return text(s)
	}
	return name(s)
}

func (w *writer) structType(s *StructType) {
	head := s.Type.text + " size " + strconv.FormatInt(s.Size, 10) + " align " + strconv.FormatInt(s.Align, 10)
	if s.Builtin {
		head += " builtin"
	}
	if s.Packed {
		head += " packed"
	}
	if s.Union {
		head += " union"
	}
	if s.Vector != nil {
		head += " vector " + s.Vector.text
	}
	if s.Of != nil && s.Dynamic {
		head += " dynamic " + s.Of.text
	} else if s.Of != nil {
		head += " slice " + s.Of.text
	}
	w.line("type ", head, " {")
	w.tabs++
	for _, f := range s.Fields {
		w.line(name(f.Name), " ", f.Type.text, " at ", strconv.FormatInt(f.Offset, 10))
	}
	w.tabs--
	w.line("}")
}

func (w *writer) global(g *Global) {
	parts := []string{"global @", name(g.Name), " ", g.Type.text}
	if g.ReadOnly {
		parts = append(parts, " readonly")
	}
	if g.Extern != "" {
		parts = append(parts, " extern ", text(g.Extern))
	}
	for _, more := range g.Names {
		parts = append(parts, " name ", text(more))
	}
	for _, more := range g.EndNames {
		parts = append(parts, " endname ", text(more))
	}
	if g.Value != nil {
		parts = append(parts, " = ", g.Value.String())
	}
	w.line(parts...)
}

func (w *writer) function(f *Function) {
	var b strings.Builder
	b.WriteString("func @" + name(f.Name) + " " + text(f.Text) + " (")
	for i, l := range f.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString("%" + name(l.Name) + " " + l.Type.text)
	}
	b.WriteString(") " + f.Result.text)
	if f.Extern != "" {
		b.WriteString(" extern " + text(f.Extern))
	}
	if f.Variadic > 0 {
		b.WriteString(" variadic " + strconv.Itoa(f.Variadic))
	}
	if f.Module != "" {
		b.WriteString(" import " + text(f.Module))
	}
	if f.Export != "" {
		b.WriteString(" export " + text(f.Export))
	}
	if f.CPU != "" {
		b.WriteString(" cpu " + text(f.CPU))
	}
	if f.Context != nil {
		b.WriteString(" context %" + name(f.Context.Name))
	}
	if f.HasBody {
		b.WriteString(" {")
	}
	w.file = 0
	w.line(b.String(), w.pos(f.Pos))
	if !f.HasBody {
		return
	}
	w.file = f.Pos.File
	w.tabs++
	for _, l := range f.Vars {
		temp := ""
		if l.Temp {
			temp = " temp"
		}
		w.line("var %", name(l.Name), " ", l.Type.text, temp)
	}
	w.statements(f.Body)
	w.tabs--
	w.line("}")
}

// pos is a position at the end of a line.
func (w *writer) pos(p Pos) string {
	if p == (Pos{}) {
		return ""
	}
	s := " !"
	if p.File != w.file {
		s += strconv.Itoa(p.File) + ":"
	}
	return s + strconv.Itoa(p.Line) + ":" + strconv.Itoa(p.Column)
}

func (w *writer) statements(list []*Stmt) {
	for _, s := range list {
		w.line(s.String(), w.pos(s.Pos))
		if s.NotNil || s.Op != If && s.Op != Loop && s.Op != Block {
			continue
		}
		w.tabs++
		w.statements(s.Body)
		if s.IsElse {
			w.tabs--
			w.line("} else {")
			w.tabs++
			w.statements(s.Else)
		}
		w.tabs--
		w.line("}")
	}
}

// String is the line of the statement, without its position and without the
// statements in it.
func (s *Stmt) String() string {
	place := ""
	if s.Place != nil {
		place = s.Place.String() + " = "
	}
	switch s.Op {
	case Assign:
		return place + s.Value.String()
	case Call:
		site := ""
		if s.Site >= 0 {
			site = " site " + strconv.Itoa(s.Site)
		}
		return place + "call " + s.Value.String() + "(" + values(s.Args) + ")" + site
	case Atomic:
		return place + "atomic " + s.Word + "(" + values(s.Args) + ")"
	case If:
		if s.NotNil {
			return "notnil " + s.Value.X.String() + at(s.Body[0].At)
		}
		return "if " + s.Value.String() + " {"
	case Loop:
		return "loop " + name(s.Word) + " {"
	case Block:
		return "block " + name(s.Word) + " {"
	case Break:
		return "break " + name(s.Word)
	case Return:
		if s.Value == nil {
			return "return"
		}
		return "return " + s.Value.String()
	default:
		return "panic " + s.Word + "(" + values(s.Args) + ")" + at(s.At)
	}
}

// at is the number of the place of a panic, and nothing for 0.
func at(n int) string {
	if n == 0 {
		return ""
	}
	return " at " + strconv.Itoa(n)
}

func values(list []*Expr) string {
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = "_"
		if e != nil {
			parts[i] = e.String()
		}
	}
	return strings.Join(parts, ", ")
}

// String is the expression as the file writes it.
func (e *Expr) String() string {
	switch e.Op {
	case LocalVar:
		return "%" + name(e.Local.Name)
	case GlobalVar:
		return "@" + name(e.Global.Name)
	case Deref:
		return "(*" + e.X.String() + ")"
	case FieldOf:
		fields := e.X.Type.Struct.Fields
		s := e.X.String() + "." + name(fields[e.Field].Name)
		if slices.IndexFunc(fields, func(f Field) bool { return f.Name == fields[e.Field].Name }) != e.Field {
			s += "~" + strconv.Itoa(e.Field)
		}
		return s
	case Element:
		return e.X.String() + "[" + e.Y.String() + "]"
	case AddressOf:
		return "&" + e.X.String()
	case Const:
		return e.constant()
	case Zero:
		return "zero(" + e.Type.text + ")"
	case FuncAddr:
		return "fn(@" + name(e.Func.Name) + ")"
	case DataAddr:
		return "data(@" + name(e.Data.Name) + ")"
	case Unary:
		return e.Word + "(" + e.X.String() + ")"
	case Binary:
		return "(" + e.X.String() + " " + e.Word + " " + e.Y.String() + ")"
	case Convert:
		reason := ""
		if e.Word != "" {
			reason = "." + e.Word
		}
		return "convert" + reason + "(" + e.Type.text + ", " + e.X.String() + ")"
	case Saturate:
		return "saturate(" + e.Type.text + ", " + e.X.String() + ")"
	case CPUFeatures:
		return "cpufeatures"
	default:
		if len(e.List) == 0 {
			return "list(" + e.Type.text + ")"
		}
		return "list(" + e.Type.text + ", " + values(e.List) + ")"
	}
}

func (e *Expr) constant() string {
	switch e.Form {
	case Truth:
		return strconv.FormatBool(e.Bits != 0)
	case Nil:
		return "nil:" + e.Type.text
	case Bits:
		return "bits(0x" + strconv.FormatUint(e.Bits, 16) + ", " + e.Type.text + ")"
	}
	switch {
	case e.Type.Kind == Int64:
		return strconv.FormatInt(int64(e.Bits), 10)
	case e.Type.Float():
		return strconv.FormatFloat(math.Float64frombits(e.Bits), 'g', -1, 64) + ":" + e.Type.text
	case e.Type.Signed():
		return strconv.FormatInt(int64(e.Bits), 10) + ":" + e.Type.text
	default:
		return strconv.FormatUint(e.Bits, 10) + ":" + e.Type.text
	}
}
