package lowered

import (
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// The tags of the errors of this package.
const (
	// TagFileUnreadable is the tag of the error for a file that cannot be read
	// from the disk.
	TagFileUnreadable = "FileUnreadable"
	// TagUnknownVersion is the tag of the error for a file whose first line is
	// not the one of this version of the format.
	TagUnknownVersion = "UnknownVersion"
	// TagNotASCII is the tag of the error for a file with another character than
	// those of ASCII.
	TagNotASCII = "NotASCII"
	// TagCutOff is the tag of the error for a file that ends before its last
	// line, or in the middle of one.
	TagCutOff = "CutOff"
	// TagWrongCount is the tag of the error for a file whose last line does not
	// count what it has.
	TagWrongCount = "WrongCount"
	// TagUnknownLine is the tag of the error for a line that starts with no word
	// of the format.
	TagUnknownLine = "UnknownLine"
	// TagWrongOrder is the tag of the error for a line that stands behind one
	// that belongs behind it, or for one that may stand once and is there twice.
	TagWrongOrder = "WrongOrder"
	// TagUnexpectedText is the tag of the error for a line that has something
	// else where the format wants a sign, a word, a name or a number.
	TagUnexpectedText = "UnexpectedText"
	// TagDuplicateName is the tag of the error for a name that two things of one
	// kind have.
	TagDuplicateName = "DuplicateName"
	// TagUnknownName is the tag of the error for a name that nothing has.
	TagUnknownName = "UnknownName"
	// TagWrongLayout is the tag of the error for a struct whose size, alignment
	// or offsets are not those of its fields.
	TagWrongLayout = "WrongLayout"
	// TagWrongPlace is the tag of the error for a place that names a part which
	// its type does not have.
	TagWrongPlace = "WrongPlace"
	// TagWrongNumber is the tag of the error for a number that its type cannot
	// hold.
	TagWrongNumber = "WrongNumber"
	// TagWrongValue is the tag of the error for a value that does not fit the
	// type that it has to have.
	TagWrongValue = "WrongValue"
)

const firstLine = "varemara lowered 2"

// ReadFile reads the lowered form of a program from the file with the name.
func ReadFile(name string) (*Program, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err).SetMetadata("file", name)
	}
	return Read(text)
}

// Read reads the lowered form of a program.
func Read(text []byte) (*Program, error) {
	for i, c := range text {
		if c >= 0x80 {
			return nil, errors.New(TagNotASCII, "the file has a character that is not ASCII", "offset", i)
		}
	}
	whole := string(text)
	first, _, _ := strings.Cut(whole, "\n")
	if first != firstLine {
		return nil, errors.New(TagUnknownVersion, "the file does not start with the line "+strconv.Quote(firstLine), "line", first)
	}
	if !strings.HasSuffix(whole, "\n") {
		return nil, errors.New(TagCutOff, "the last line of the file has no end")
	}
	lines := strings.Split(whole[:len(whole)-1], "\n")
	if !strings.HasPrefix(lines[len(lines)-1], "end ") {
		return nil, errors.New(TagCutOff, "the file does not end with a line end", "line", len(lines))
	}
	r := &reader{lines: lines, p: &Program{
		Word:      8,
		types:     map[string]*Type{},
		structs:   map[string]*StructType{},
		data:      map[string]*Data{},
		globals:   map[string]*Global{},
		functions: map[string]*Function{},
	}}
	if err := r.names(); err != nil {
		return nil, err
	}
	if err := r.heads(); err != nil {
		return nil, err
	}
	if err := r.starts(); err != nil {
		return nil, err
	}
	if err := r.bodies(); err != nil {
		return nil, err
	}
	return r.p, nil
}

// A reader goes through the file three times, since a line may name what stands
// behind it: names learns the names of the structs, heads reads everything but
// the start values and the statements, and starts and bodies read those.
type reader struct {
	p     *Program
	lines []string
	at    int // the line that is read, from 0

	// The line that is read, and the first mistake in it.
	line string
	i    int
	err  error

	f     *Function // the function that is read
	later []start
}

// A start is a start value that is read once all names are known.
type start struct {
	g    *Global
	line int
	i    int
}

// open makes the line with the number, from 0, the one that is read, without
// the tabs in front of it.
func (r *reader) open(n int) {
	r.at = n
	r.line = strings.TrimLeft(r.lines[n], "\t")
	r.i = 0
}

// set keeps the first mistake. What is read behind it is empty, so that every
// loop over the line ends.
func (r *reader) set(err error) {
	if r.err == nil {
		r.err = err
	}
	r.i = len(r.line)
}

func (r *reader) rest() string { return r.line[r.i:] }

// has takes the text when it is next.
func (r *reader) has(text string) bool {
	if r.err == nil && strings.HasPrefix(r.rest(), text) {
		r.i += len(text)
		return true
	}
	return false
}

// want takes the text, which has to be next.
func (r *reader) want(text string) {
	if !r.has(text) {
		r.set(errors.New(TagUnexpectedText, "expected "+strconv.Quote(text), "line", r.at+1, "column", r.i+1, "found", r.rest()))
	}
}

// done says that the line has to end here.
func (r *reader) done() {
	if r.err == nil && r.i != len(r.line) {
		r.set(errors.New(TagUnexpectedText, "expected the end of the line", "line", r.at+1, "column", r.i+1, "found", r.rest()))
	}
}

func wordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

// word takes letters, digits and _, which may be none.
func (r *reader) word() string {
	if r.err != nil {
		return ""
	}
	n := r.i
	for n < len(r.line) && wordByte(r.line[n]) {
		n++
	}
	w := r.line[r.i:n]
	r.i = n
	return w
}

// name takes a name, in quotes or not.
func (r *reader) name() string {
	if strings.HasPrefix(r.rest(), `"`) {
		return r.text()
	}
	w := r.word()
	if w == "" && r.err == nil {
		r.set(errors.New(TagUnexpectedText, "expected a name", "line", r.at+1, "column", r.i+1, "found", r.rest()))
	}
	return w
}

// text takes a text in double quotes.
func (r *reader) text() string {
	if r.err != nil {
		return ""
	}
	rest, s := r.rest(), ""
	quoted, err := strconv.QuotedPrefix(rest)
	if err == nil {
		s, err = strconv.Unquote(quoted)
	}
	if err != nil || rest[0] != '"' {
		r.set(errors.New(TagUnexpectedText, "expected a text in double quotes", "line", r.at+1, "column", r.i+1, "found", rest))
		return ""
	}
	r.i += len(quoted)
	return s
}

// count takes a number without a sign.
func (r *reader) count() int {
	w := r.word()
	n, err := strconv.ParseInt(w, 10, 64)
	if err != nil || n < 0 || w != strconv.FormatInt(n, 10) {
		r.set(errors.New(TagUnexpectedText, "expected a number", "line", r.at+1, "column", r.i+1, "found", w))
		return 0
	}
	return int(n)
}

// address takes a number of 64 bits without a sign.
func (r *reader) address() uint64 {
	w := r.word()
	n, err := strconv.ParseUint(w, 10, 64)
	if err != nil || w != strconv.FormatUint(n, 10) {
		r.set(errors.New(TagUnexpectedText, "expected a number", "line", r.at+1, "column", r.i+1, "found", w))
		return 0
	}
	return n
}

// pos takes the position at the end of a line, when there is one.
func (r *reader) pos() Pos {
	if !r.has(" !") {
		return Pos{}
	}
	a := r.count()
	r.want(":")
	b := r.count()
	if r.f != nil && !r.has(":") {
		return Pos{File: r.f.Pos.File, Line: a, Column: b}
	} else if r.f == nil {
		r.want(":") // the line of a function has the number of its file
	}
	return Pos{File: a, Line: b, Column: r.count()}
}

// first is the first word of a line.
func first(line string) string {
	w, _, _ := strings.Cut(strings.TrimLeft(line, "\t"), " ")
	return w
}

// names makes every struct, without its fields.
func (r *reader) names() error {
	for n, line := range r.lines {
		if first(line) != "type" {
			continue
		}
		r.open(n)
		r.want("type ")
		name := r.name()
		if r.err != nil {
			return r.err
		}
		if r.p.structs[name] != nil {
			return errors.New(TagDuplicateName, "two structs have one name", "line", n+1, "name", name)
		}
		s := &StructType{Name: name}
		s.Type = &Type{Kind: Struct, Struct: s, text: typeName(name)}
		r.p.structs[name] = s
	}
	return nil
}

// sections are the words that a line starts with, in the order of the file.
func sections() []string {
	return []string{"word", "target", "entry", "base", "sanitize", "written", "file", "type", "data", "global", "func", "init", "start", "check", "thread", "asanreport",
		"shape", "site", "counter", "renamed", "end"}
}

// heads reads every line but the statements of the functions.
func (r *reader) heads() error {
	order := sections()
	section := 0
	last := ""
	type use struct {
		line int
		name string
		to   func(*Function)
	}
	var uses []use
	for n := 1; n < len(r.lines); n++ {
		r.open(n)
		word := r.word()
		at := slices.Index(order, word)
		if at < 0 {
			return errors.New(TagUnknownLine, "the line starts with no word of the format", "line", n+1, "found", r.line)
		}
		once := at >= slices.Index(order, "start") && at <= slices.Index(order, "asanreport") || at < slices.Index(order, "written")
		if at < section || once && word == last || last == "end" {
			return errors.New(TagWrongOrder, "a line "+word+" may not stand here", "line", n+1, "behind", last)
		}
		section, last = at, word
		r.want(" ")
		switch word {
		case "word":
			r.want("32")
			r.p.Word = 4
		case "target":
			r.p.Target = r.text()
		case "entry":
			r.p.Entry = r.text()
		case "base":
			r.p.Base = r.address()
		case "sanitize":
			r.p.Sanitizer = r.text()
			if r.err == nil && r.p.Sanitizer != SanitizeAddress && r.p.Sanitizer != SanitizeThread {
				return errors.New(TagUnknownName, "no sanitizer has the name", "line", n+1, "name", r.p.Sanitizer)
			}
		case "written":
			r.p.Written = append(r.p.Written, r.text())
		case "file":
			f := File{Number: r.count()}
			r.want(" ")
			f.Name = r.text()
			if r.err == nil && f.Number != len(r.p.Files)+1 {
				return errors.New(TagWrongOrder, "the files are not numbered from 1", "line", n+1, "number", f.Number)
			}
			r.p.Files = append(r.p.Files, f)
		case "type":
			n = r.structType(n)
		case "data":
			d := &Data{Name: r.symbol()}
			r.want(" ")
			d.Bytes = r.text()
			if r.err == nil && r.p.data[d.Name] != nil {
				return errors.New(TagDuplicateName, "two constant bytes have one name", "line", n+1, "name", d.Name)
			}
			r.p.data[d.Name] = d
			r.p.Data = append(r.p.Data, d)
		case "global":
			r.global()
		case "func":
			n = r.function(n)
		case "init":
			f := len(r.p.Inits)
			r.p.Inits = append(r.p.Inits, nil)
			uses = append(uses, use{n, r.symbol(), func(x *Function) { r.p.Inits[f] = x }})
		case "start":
			uses = append(uses, use{n, r.symbol(), func(x *Function) { r.p.Start = x }})
		case "check":
			uses = append(uses, use{n, r.symbol(), func(x *Function) { r.p.Check = x }})
		case "thread":
			uses = append(uses, use{n, r.symbol(), func(x *Function) { r.p.Thread = x }})
		case "asanreport":
			uses = append(uses, use{n, r.symbol(), func(x *Function) { r.p.AsanReport = x }})
		case "shape":
			r.p.Shapes = append(r.p.Shapes, r.typ())
		case "site":
			s := Site{Text: r.text()}
			r.want(" ")
			s.Line = r.count()
			r.want(" ")
			s.Column = r.count()
			r.p.Sites = append(r.p.Sites, s)
		case "counter":
			c := Counter{Text: r.text()}
			for _, to := range []*int{&c.Line, &c.Column, &c.EndLine, &c.EndColumn} {
				r.want(" ")
				*to = r.count()
			}
			r.p.Counters = append(r.p.Counters, c)
		case "renamed":
			c := Renamed{New: r.name()}
			r.want(" ")
			c.Old = r.name()
			r.p.Renamed = append(r.p.Renamed, c)
		case "end":
			for i, have := range []int{len(r.p.Types), len(r.p.Data), len(r.p.Globals), len(r.p.Functions)} {
				if i > 0 {
					r.want(" ")
				}
				if c := r.count(); r.err == nil && c != have {
					return errors.New(TagWrongCount, "the last line counts something else than the file has",
						"what", []string{"types", "constant bytes", "variables", "functions"}[i], "counted", c, "found", have)
				}
			}
		}
		r.done()
		if r.err != nil {
			return r.err
		}
	}
	for _, u := range uses {
		f := r.p.functions[u.name]
		if f == nil {
			return errors.New(TagUnknownName, "no function has the name", "line", u.line+1, "name", u.name)
		}
		u.to(f)
	}
	return r.layouts()
}

// symbol takes the name of something of the whole program.
func (r *reader) symbol() string {
	r.want("@")
	return r.name()
}

// structType reads a struct from its line, and returns the number of its last
// line.
func (r *reader) structType(n int) int {
	s := r.p.structs[r.name()]
	if s == nil {
		return n
	}
	r.p.Types = append(r.p.Types, s)
	r.want(" size ")
	s.Size = int64(r.count())
	r.want(" align ")
	s.Align = int64(r.count())
	s.Builtin = r.has(" builtin")
	s.Packed = r.has(" packed")
	s.Union = r.has(" union")
	if r.has(" vector ") {
		s.Vector = r.typ()
	}
	if r.has(" slice ") {
		s.Of = r.typ()
	} else if r.has(" dynamic ") {
		s.Of, s.Dynamic = r.typ(), true
	}
	r.want(" {")
	r.done()
	for r.err == nil {
		// The last line of the file is no field, so this ends before it is over.
		n++
		r.open(n)
		if r.has("}") {
			break
		}
		var f Field
		f.Name = r.name()
		r.want(" ")
		f.Type = r.typ()
		r.want(" at ")
		f.Offset = int64(r.count())
		r.done()
		s.Fields = append(s.Fields, f)
	}
	return n
}

// holds says whether the struct is a part of a value of the type. The structs in
// seen were looked at.
func holds(t *Type, s *StructType, seen map[*StructType]bool) bool {
	for t.Kind == Array {
		t = t.Elem
	}
	if t.Kind != Struct || seen[t.Struct] {
		return false
	}
	seen[t.Struct] = true
	return t.Struct == s || slices.ContainsFunc(t.Struct.Fields, func(f Field) bool { return holds(f.Type, s, seen) })
}

// layouts works out the layout of every struct from its fields, and compares it
// with what the file says.
func (r *reader) layouts() error {
	for _, s := range r.p.Types {
		if s.Union && (s.Builtin || s.Packed || s.Vector != nil || s.Of != nil || s.Size == 0) {
			return errors.New(TagWrongLayout, "a union must have its own nonempty layout", "type", s.Name)
		}
		for _, f := range s.Fields {
			if holds(f.Type, s, map[*StructType]bool{}) {
				return errors.New(TagWrongLayout, "a struct is a part of itself", "type", s.Name, "field", f.Name)
			}
		}
		size, align := int64(0), int64(1)
		if s.Vector != nil {
			align = s.Vector.Size()
		}
		for _, f := range s.Fields {
			a := f.Type.Align()
			if s.Packed {
				a = 1
			}
			if a == 0 { // its struct comes later, and the file does not say one
				return errors.New(TagWrongLayout, "a field has no alignment", "type", s.Name, "field", f.Name)
			}
			align = max(align, a)
			offset := int64(0)
			if !s.Union {
				offset = (size + a - 1) / a * a
			}
			if f.Offset != offset {
				return errors.New(TagWrongLayout, "a field is not where the ones before it end",
					"type", s.Name, "field", f.Name, "offset", f.Offset, "expected", offset)
			}
			size = max(size, offset+f.Type.Size())
		}
		size = (size + align - 1) / align * align
		if s.Size != size || s.Align != align {
			return errors.New(TagWrongLayout, "a struct does not have the size and the alignment of its fields",
				"type", s.Name, "size", s.Size, "align", s.Align, "expected size", size, "expected align", align)
		}
	}
	return nil
}

// global reads the line of a variable, but for its start value.
func (r *reader) global() {
	g := &Global{Name: r.symbol()}
	r.want(" ")
	g.Type = r.typ()
	g.ReadOnly = r.has(" readonly")
	if r.has(" extern ") {
		g.Extern = r.text()
	}
	for r.has(" name ") {
		g.Names = append(g.Names, r.text())
	}
	for r.has(" endname ") {
		g.EndNames = append(g.EndNames, r.text())
	}
	if r.err == nil && r.p.globals[g.Name] != nil {
		r.set(errors.New(TagDuplicateName, "two variables have one name", "line", r.at+1, "name", g.Name))
		return
	}
	r.p.globals[g.Name] = g
	r.p.Globals = append(r.p.Globals, g)
	if r.has(" = ") {
		r.later = append(r.later, start{g, r.at, r.i})
		r.i = len(r.line)
	}
}

// starts reads the start values.
func (r *reader) starts() error {
	for _, s := range r.later {
		r.open(s.line)
		r.i = s.i
		s.g.Value = r.startValue(s.g.Type)
		r.done()
		if r.err != nil {
			return r.err
		}
	}
	return nil
}

// startValue reads the start value of something with the type.
func (r *reader) startValue(want *Type) *Expr {
	var e *Expr
	if r.has("list(") {
		e = &Expr{Op: List, Type: r.typ()}
		n := 0
		switch {
		case r.err != nil:
		case e.Type.Kind == Struct && e.Type.Struct.Union:
			r.set(errors.New(TagWrongValue, "a union cannot start with a list of members", "line", r.at+1, "type", e.Type.text))
		case e.Type.Kind == Struct:
			n = len(e.Type.Struct.Fields)
		case e.Type.Kind == Array:
			n = int(e.Type.Len)
		default:
			r.set(errors.New(TagWrongValue, "a list is of a struct or an array", "line", r.at+1, "type", e.Type.text))
		}
		for r.has(", ") {
			i := len(e.List)
			if i >= n {
				r.set(errors.New(TagWrongValue, "a list has more values than its type has parts", "line", r.at+1, "type", e.Type.text))
				break
			}
			if r.has("_") {
				e.List = append(e.List, nil)
				continue
			}
			part := e.Type.Elem
			if e.Type.Kind == Struct {
				part = e.Type.Struct.Fields[i].Type
			}
			e.List = append(e.List, r.startValue(part))
		}
		r.want(")")
		if r.err == nil && len(e.List) != n {
			r.set(errors.New(TagWrongValue, "a list has fewer values than its type has parts", "line", r.at+1, "type", e.Type.text))
		}
	} else {
		e = r.value()
	}
	if r.err != nil {
		return e
	}
	constant := e.Op == List || e.Op == Const || e.Op == Zero || e.Op == FuncAddr || e.Op == DataAddr ||
		e.Op == AddressOf && e.X.Op == GlobalVar
	if !constant {
		r.set(errors.New(TagWrongValue, "a start value is not a constant", "line", r.at+1))
	} else if !fits(e.Type, want) && !sameParts(e, want) {
		r.set(errors.New(TagWrongValue, "a start value has another type than its place", "line", r.at+1, "type", e.Type.text, "place", want.text))
	}
	return e
}

// fits says whether a constant of the type may be the start value of a place of
// the other one: every address fits a place for an address.
func fits(t, place *Type) bool {
	return Same(t, place) || t.Address() && place.Address()
}

// sameParts says whether the value is a list of a struct whose parts lie where
// those of the other struct do. In strict C the start value of a slice of a
// type of its own is a list of the type Slice.
func sameParts(e *Expr, want *Type) bool {
	if e.Op != List || e.Type.Kind != Struct || want.Kind != Struct {
		return false
	}
	a, b := e.Type.Struct, want.Struct
	if a.Size != b.Size || a.Align != b.Align || a.Union != b.Union || len(a.Fields) != len(b.Fields) {
		return false
	}
	for i := range a.Fields {
		x, y := a.Fields[i], b.Fields[i]
		if x.Offset != y.Offset || !fits(x.Type, y.Type) {
			return false
		}
	}
	return true
}

// function reads the line of a function and finds the end of its body. It
// returns the number of its last line.
func (r *reader) function(n int) int {
	f := &Function{Name: r.symbol(), names: map[string]*Local{}}
	r.want(" ")
	f.Text = r.text()
	r.want(" (")
	ft := &Type{Kind: Func}
	for i := 0; r.err == nil && !r.has(")"); i++ {
		if i > 0 {
			r.want(", ")
		}
		l := &Local{Param: true, Index: i}
		r.want("%")
		l.Name = r.name()
		r.want(" ")
		l.Type = r.typ()
		r.local(f, l)
		f.Params = append(f.Params, l)
		ft.Params = append(ft.Params, l.Type)
	}
	r.want(" ")
	f.Result = r.result()
	ft.Result = f.Result
	f.Type = r.intern(ft)
	if r.has(" extern ") {
		f.Extern = r.text()
		if r.has(" variadic ") {
			n := r.count()
			if r.err == nil && (n < 1 || n > len(f.Params)) {
				r.set(errors.New(TagWrongNumber, "a function of C has its ... behind one of its parameters", "line", r.at+1, "variadic", n))
			}
			f.Variadic = n
		}
	}
	if r.has(" import ") {
		f.Module = r.text()
	}
	if r.has(" export ") {
		f.Export = r.text()
	}
	if r.has(" cpu ") {
		f.CPU = r.text()
	}
	context := ""
	if r.has(" context %") {
		context = r.name()
	}
	f.HasBody = r.has(" {")
	f.Pos = r.pos()
	r.done()
	if r.err != nil {
		return n
	}
	if r.p.functions[f.Name] != nil {
		r.set(errors.New(TagDuplicateName, "two functions have one name", "line", n+1, "name", f.Name))
		return n
	}
	r.p.functions[f.Name] = f
	r.p.Functions = append(r.p.Functions, f)
	if !f.HasBody {
		return n
	}
	f.bodyLine = n + 1
	depth := 1
	for depth > 0 {
		n++
		if n == len(r.lines) {
			r.set(errors.New(TagCutOff, "the file ends in a function", "name", f.Name))
			return n
		}
		line := strings.TrimLeft(r.lines[n], "\t")
		if strings.HasPrefix(line, "}") {
			depth--
		}
		if i := strings.LastIndex(line, " !"); i >= 0 {
			line = line[:i]
		}
		if strings.HasSuffix(line, "{") {
			depth++
		}
		// The variables come first, and the context may be one of them.
		if first(line) == "var" {
			r.open(n)
			r.want("var %")
			l := &Local{Name: r.name(), Index: len(f.Vars)}
			r.want(" ")
			l.Type = r.typ()
			l.Temp = r.has(" temp")
			r.done()
			r.local(f, l)
			if r.err != nil {
				return n
			}
			if n != f.bodyLine+len(f.Vars) {
				r.set(errors.New(TagWrongOrder, "a variable stands behind a statement", "line", n+1, "name", l.Name))
				return n
			}
			f.Vars = append(f.Vars, l)
		}
	}
	r.open(n)
	r.i = len(r.line)
	if context != "" {
		f.Context = f.names[context]
		if f.Context == nil {
			r.set(errors.New(TagUnknownName, "the function has no variable with the name", "line", f.bodyLine, "name", context))
		}
	}
	return n
}

// local gives a parameter or a variable its name.
func (r *reader) local(f *Function, l *Local) {
	if r.err != nil {
		return
	}
	if f.names[l.Name] != nil {
		r.set(errors.New(TagDuplicateName, "two variables of a function have one name", "line", r.at+1, "name", l.Name))
		return
	}
	f.names[l.Name] = l
}

// bodies reads the statements of every function.
func (r *reader) bodies() error {
	for _, f := range r.p.Functions {
		if !f.HasBody {
			continue
		}
		r.f = f
		r.at = f.bodyLine + len(f.Vars) - 1
		f.Body, _ = r.statements()
		if r.err != nil {
			return r.err
		}
	}
	return nil
}

// statements reads the lines behind the current one up to the `}` that ends
// them, and says whether that line goes on with `else {`.
func (r *reader) statements() (list []*Stmt, more bool) {
	for r.err == nil {
		r.open(r.at + 1)
		if r.has("}") {
			more = r.has(" else {")
			r.done()
			return list, more
		}
		list = append(list, r.statement())
	}
	return list, false
}

func (r *reader) statement() *Stmt {
	s := &Stmt{Site: -1}
	switch {
	case r.has("if "):
		s.Op = If
		s.Value = r.value()
		r.want(" {")
		s.Pos = r.end()
		s.Body, s.IsElse = r.statements()
		if s.IsElse {
			var again bool
			s.Else, again = r.statements()
			if again {
				r.set(errors.New(TagUnexpectedText, "an if has two parts at most", "line", r.at+1))
			}
		}
	case r.has("loop "), r.has("block "):
		s.Op = Block
		if strings.HasPrefix(r.line, "loop") {
			s.Op = Loop
		}
		s.Word = r.name()
		r.want(" {")
		s.Pos = r.end()
		var more bool
		s.Body, more = r.statements()
		if more {
			r.set(errors.New(TagUnexpectedText, "only an if has an else", "line", r.at+1))
		}
	case r.has("break "):
		s.Op = Break
		s.Word = r.name()
		s.Pos = r.end()
	case r.has("return"):
		s.Op = Return
		if r.has(" ") && !strings.HasPrefix(r.rest(), "!") {
			s.Value = r.value()
		} else if strings.HasPrefix(r.rest(), "!") {
			r.i--
		}
		s.Pos = r.end()
	case r.has("panic "):
		s.Op = Panic
		s.Word = r.word()
		if r.err == nil && !slices.Contains(PanicKinds(), s.Word) {
			r.set(errors.New(TagUnknownName, "no panic has the name", "line", r.at+1, "name", s.Word))
		}
		s.Args = r.values()
		s.At = r.placeNumber()
		s.Pos = r.end()
	case r.has("notnil "):
		r.notNil(s)
	case r.has("call "):
		r.call(s)
	case r.has("atomic "):
		r.atomic(s)
	default:
		s.Place = r.value()
		if r.err == nil && !s.Place.IsPlace() {
			r.set(errors.New(TagUnexpectedText, "a statement starts with no place and no word", "line", r.at+1, "found", r.line))
		}
		r.want(" = ")
		switch {
		case r.has("call "):
			r.call(s)
		case r.has("atomic "):
			r.atomic(s)
		default:
			s.Op = Assign
			s.Value = r.value()
			s.Pos = r.end()
		}
	}
	return s
}

// notNil reads what follows "notnil ": the pointer that is asked for. It is what
// `if (p == nil) { panic NilPointer() }` is.
func (r *reader) notNil(s *Stmt) {
	p := r.value()
	if r.err == nil && !p.Type.Address() {
		r.set(errors.New(TagWrongValue, "what is asked for nil is no address", "line", r.at+1, "type", p.Type.text))
	}
	if r.err != nil {
		return
	}
	stop := &Stmt{Op: Panic, Site: -1, Word: "NilPointer", At: r.placeNumber()}
	s.Op, s.NotNil, s.Body = If, true, []*Stmt{stop}
	s.Value = &Expr{Op: Binary, Word: "==", Type: r.basicType(Bool), X: p, Y: &Expr{Op: Const, Type: p.Type, Form: Nil}}
	s.Pos = r.end()
	stop.Pos = s.Pos
}

// placeNumber takes the number of the place of a panic, "at 17", or nothing: 0.
func (r *reader) placeNumber() int {
	if !r.has(" at ") {
		return 0
	}
	n := r.count()
	if r.err == nil && n == 0 {
		r.set(errors.New(TagUnexpectedText, "the places of the panics are numbered from 1", "line", r.at+1))
	}
	return n
}

// end takes the position and the end of a line.
func (r *reader) end() Pos {
	p := r.pos()
	r.done()
	return p
}

func (r *reader) call(s *Stmt) {
	s.Op = Call
	s.Value = r.value()
	if r.err == nil && s.Value.Type.Kind != Func {
		r.set(errors.New(TagWrongValue, "what is called is not the address of a function", "line", r.at+1, "type", s.Value.Type.text))
	}
	s.Args = r.values()
	if r.has(" site ") {
		s.Site = r.count()
	}
	s.Pos = r.end()
}

func (r *reader) atomic(s *Stmt) {
	s.Op = Atomic
	s.Word = r.word()
	if r.err == nil && !slices.Contains([]string{"load", "store", "swap", "add", "and", "or", "cas", "registerload", "registerstore"}, s.Word) {
		r.set(errors.New(TagUnknownName, "no atomic operation has the name", "line", r.at+1, "name", s.Word))
	}
	s.Args = r.values()
	s.Pos = r.end()
}

// values reads values in parentheses.
func (r *reader) values() []*Expr {
	var list []*Expr
	r.want("(")
	for r.err == nil && !r.has(")") {
		if len(list) > 0 {
			r.want(", ")
		}
		list = append(list, r.value())
	}
	return list
}

// result reads the type of a result, which may be void.
func (r *reader) result() *Type {
	if r.has("void") {
		return r.intern(&Type{Kind: Void})
	}
	return r.typ()
}

// typ reads a type.
func (r *reader) typ() *Type {
	void := &Type{Kind: Void, text: "void"}
	switch {
	case r.err != nil:
		return void
	case r.has("*"):
		return r.intern(&Type{Kind: Pointer, Elem: r.typ()})
	case r.has("["):
		n := r.count()
		r.want("]")
		return r.intern(&Type{Kind: Array, Len: int64(n), Elem: r.typ()})
	case r.has("func("):
		t := &Type{Kind: Func}
		for r.err == nil && !r.has(")") {
			if len(t.Params) > 0 {
				r.want(", ")
			}
			t.Params = append(t.Params, r.typ())
		}
		r.want(" ")
		t.Result = r.result()
		return r.intern(t)
	}
	quoted := strings.HasPrefix(r.rest(), `"`)
	name := r.name()
	if r.err != nil {
		return void
	}
	if k := slices.Index(basic(), name); k >= 0 && !quoted {
		return r.intern(&Type{Kind: Int8 + Kind(k)})
	}
	s := r.p.structs[name]
	if s == nil {
		r.set(errors.New(TagUnknownName, "no type has the name", "line", r.at+1, "name", name))
		return void
	}
	return s.Type
}

// basic are the names of the types from Int8 to Ptr.
func basic() []string {
	return []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "bool", "ptr"}
}

// intern returns the one type of the program that is written as t is.
func (r *reader) intern(t *Type) *Type {
	switch t.Kind {
	case Void:
		t.text = "void"
	case Pointer:
		t.text = "*" + t.Elem.text
	case Array:
		t.text = "[" + strconv.FormatInt(t.Len, 10) + "]" + t.Elem.text
	case Func:
		var b strings.Builder
		b.WriteString("func(")
		for i, p := range t.Params {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(p.text)
		}
		b.WriteString(") ")
		b.WriteString(t.Result.text)
		t.text = b.String()
	default:
		t.text = basic()[t.Kind-Int8]
	}
	if have := r.p.types[t.text]; have != nil {
		return have
	}
	t.short = r.p.Word == 4 && t.Address()
	r.p.types[t.text] = t
	return t
}

// value reads a place or a value.
func (r *reader) value() *Expr {
	e := r.start()
	for r.err == nil {
		switch {
		case r.has("."):
			e = r.field(e)
		case r.has("["):
			index := r.value()
			r.want("]")
			if r.err != nil {
				return e
			}
			if !e.IsPlace() || e.Type.Kind != Array {
				r.set(errors.New(TagWrongPlace, "an index stands behind something that is no array", "line", r.at+1, "type", e.Type.text))
				return e
			}
			e = &Expr{Op: Element, Type: e.Type.Elem, X: e, Y: index}
		default:
			return e
		}
	}
	return e
}

func (r *reader) field(e *Expr) *Expr {
	name := r.name()
	index := -1
	if r.has("~") {
		index = r.count()
	}
	if r.err != nil {
		return e
	}
	if !e.IsPlace() || e.Type.Kind != Struct {
		r.set(errors.New(TagWrongPlace, "a field stands behind something that is no struct", "line", r.at+1, "type", e.Type.text, "field", name))
		return e
	}
	fields := e.Type.Struct.Fields
	if index < 0 {
		index = slices.IndexFunc(fields, func(f Field) bool { return f.Name == name })
	}
	if index < 0 || index >= len(fields) || fields[index].Name != name {
		r.set(errors.New(TagWrongPlace, "a struct has no such field", "line", r.at+1, "type", e.Type.text, "field", name))
		return e
	}
	return &Expr{Op: FieldOf, Type: fields[index].Type, X: e, Field: index}
}

func (r *reader) basicType(k Kind) *Type { return r.intern(&Type{Kind: k}) }

// start reads a value up to the fields and the indexes behind it.
func (r *reader) start() *Expr {
	none := &Expr{Op: Zero, Type: r.basicType(Void)}
	if r.err != nil {
		return none
	}
	if r.i == len(r.line) {
		r.set(errors.New(TagUnexpectedText, "the line ends where a value has to be", "line", r.at+1))
		return none
	}
	c := r.line[r.i]
	switch {
	case c == '%':
		r.i++
		name := r.name()
		if r.err != nil {
			return none
		}
		if r.f == nil || r.f.names[name] == nil {
			r.set(errors.New(TagUnknownName, "the function has no variable with the name", "line", r.at+1, "name", name))
			return none
		}
		l := r.f.names[name]
		return &Expr{Op: LocalVar, Type: l.Type, Local: l}
	case c == '@':
		r.i++
		name := r.name()
		if r.err != nil {
			return none
		}
		g := r.p.globals[name]
		if g == nil {
			r.set(errors.New(TagUnknownName, "no variable of the program has the name", "line", r.at+1, "name", name))
			return none
		}
		return &Expr{Op: GlobalVar, Type: g.Type, Global: g}
	case c == '&':
		r.i++
		x := r.value()
		if r.err != nil {
			return none
		}
		if !x.IsPlace() {
			r.set(errors.New(TagWrongPlace, "only a place has an address", "line", r.at+1))
			return none
		}
		return &Expr{Op: AddressOf, Type: r.intern(&Type{Kind: Pointer, Elem: x.Type}), X: x}
	case c == '(':
		r.i++
		if r.has("*") {
			x := r.value()
			r.want(")")
			if r.err != nil {
				return none
			}
			if x.Type.Kind != Pointer {
				r.set(errors.New(TagWrongPlace, "what is no pointer points to nothing", "line", r.at+1, "type", x.Type.text))
				return none
			}
			return &Expr{Op: Deref, Type: x.Type.Elem, X: x}
		}
		return r.binary()
	case c == '-' || c >= '0' && c <= '9':
		return r.number()
	}
	w := r.word()
	switch w {
	case "true", "false":
		e := &Expr{Op: Const, Type: r.basicType(Bool), Form: Truth}
		if w == "true" {
			e.Bits = 1
		}
		return e
	case "nil":
		r.want(":")
		t := r.typ()
		if r.err == nil && !t.Address() {
			r.set(errors.New(TagWrongValue, "nil is of no type but an address", "line", r.at+1, "type", t.text))
		}
		return &Expr{Op: Const, Type: t, Form: Nil}
	case "cpufeatures":
		return &Expr{Op: CPUFeatures, Type: r.basicType(Uint32)}
	case "bits":
		return r.bits()
	case "zero":
		r.want("(")
		e := &Expr{Op: Zero, Type: r.typ()}
		r.want(")")
		return e
	case "fn", "data":
		r.want("(")
		name := r.symbol()
		r.want(")")
		if r.err != nil {
			return none
		}
		if w == "data" {
			if d := r.p.data[name]; d != nil {
				return &Expr{Op: DataAddr, Type: r.intern(&Type{Kind: Pointer, Elem: r.basicType(Uint8)}), Data: d}
			}
		} else if f := r.p.functions[name]; f != nil {
			return &Expr{Op: FuncAddr, Type: f.Type, Func: f}
		}
		r.set(errors.New(TagUnknownName, "nothing has the name", "line", r.at+1, "name", name))
		return none
	case "convert", "saturate":
		e := &Expr{Op: Convert}
		if w == "saturate" {
			e.Op = Saturate
		} else if r.has(".") {
			e.Word = r.word()
			if r.err == nil && !slices.Contains(reasons(), e.Word) {
				r.set(errors.New(TagUnknownName, "no conversion of an address has the reason", "line", r.at+1, "name", e.Word))
			}
		}
		r.want("(")
		e.Type = r.typ()
		r.want(", ")
		e.X = r.value()
		r.want(")")
		return e
	case "neg", "not", "compl", "sqrt", "bitlen", "trailingzeros":
		r.want("(")
		e := &Expr{Op: Unary, Word: w, X: r.value()}
		r.want(")")
		e.Type = e.X.Type
		return e
	}
	r.set(errors.New(TagUnexpectedText, "expected a value", "line", r.at+1, "column", r.i+1, "found", w+r.rest()))
	return none
}

func reasons() []string {
	return []string{"interface", "function", "block", "source", "runtime", "bytes", "array", "nothing"}
}

// operations are the signs of the operations on two values; one that another
// one starts with stands behind it.
func operations() []string {
	return []string{"+ptr", "*high", "<<?", ">>?", "<<", ">>", "==", "!=", "<=", ">=", "&^",
		"+", "-", "*", "/", "%", "&", "|", "^", "<", ">"}
}

// binary reads an operation on two values behind its `(`.
func (r *reader) binary() *Expr {
	e := &Expr{Op: Binary, X: r.value()}
	r.want(" ")
	for _, op := range operations() {
		if r.has(op + " ") {
			e.Word = op
			break
		}
	}
	if e.Word == "" && r.err == nil {
		r.set(errors.New(TagUnexpectedText, "expected the sign of an operation", "line", r.at+1, "column", r.i+1, "found", r.rest()))
	}
	e.Y = r.value()
	r.want(")")
	e.Type = e.X.Type
	if Comparison(e.Word) {
		e.Type = r.basicType(Bool)
	}
	return e
}

// Comparison says whether the operation with the sign gives a truth value.
func Comparison(sign string) bool {
	switch sign {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}

// number reads a number in decimal, with its type behind it.
func (r *reader) number() *Expr {
	from := r.i
	for r.i < len(r.line) && (wordByte(r.line[r.i]) || strings.IndexByte("+-.", r.line[r.i]) >= 0) {
		r.i++
	}
	text := r.line[from:r.i]
	t := r.basicType(Int64)
	if r.has(":") {
		t = r.typ()
	}
	e := &Expr{Op: Const, Type: t}
	if r.err != nil {
		return e
	}
	var err error
	switch {
	case t.Float():
		var f float64
		f, err = strconv.ParseFloat(text, 64)
		e.Bits = math.Float64bits(f)
	case t.Signed():
		var n int64
		n, err = strconv.ParseInt(text, 10, int(t.Size()*8))
		e.Bits = uint64(n)
	case t.Integer():
		e.Bits, err = strconv.ParseUint(text, 10, int(t.Size()*8))
	default:
		r.set(errors.New(TagWrongNumber, "a number is of a type that has none", "line", r.at+1, "type", t.text))
	}
	if err != nil {
		r.set(errors.NewErr(TagWrongNumber, err).SetMetadata("line", r.at+1, "number", text, "type", t.text))
	}
	return e
}

// bits reads a constant by its bits.
func (r *reader) bits() *Expr {
	r.want("(0x")
	w := r.word()
	n, err := strconv.ParseUint(w, 16, 64)
	if err != nil {
		r.set(errors.NewErr(TagWrongNumber, err).SetMetadata("line", r.at+1, "number", w))
	}
	r.want(", ")
	e := &Expr{Op: Const, Type: r.typ(), Bits: n, Form: Bits}
	r.want(")")
	return e
}
