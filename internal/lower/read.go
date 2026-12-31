package lower

import (
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/source"
)

// ReadFile reads a program that WriteFile wrote (LOWERED.md), with a set of
// source files that has the positions of its functions and statements: the
// files have their names and lines, and no text. file is the name for errors.
//
// It fails with LoweredReadFailed when r does, with LoweredVersion for a file
// of another version, with LoweredCut for one that ends too early, with
// BadLoweredLine for a line that is not of the format, with
// UnknownLoweredName and DuplicateLoweredName for a name that nothing or two
// things have, with BadLoweredLayout for a type whose layout is not the one of
// its fields, and with BadLoweredPlace for a part of something that has none.
func ReadFile(file string, r io.Reader) (*Program, *source.Set, error) {
	text, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, errors.NewErr(TagLoweredReadFailed, err).SetMetadata("file", file)
	}
	f := &fileReader{
		file: file, lines: strings.Split(string(text), "\n"), prog: &Program{},
		structs: map[string]*Struct{}, data: map[string]*Data{}, globals: map[string]*Global{}, funcs: map[string]*Func{},
	}
	if f.lines[0] != fileHead {
		return nil, nil, errors.New(TagLoweredVersion, "the file is not a lowered program of the version that this compiler reads", "file", file, "want", fileHead)
	}
	if err := f.names(); err != nil {
		return nil, nil, err
	}
	if err := f.positions(); err != nil {
		return nil, nil, err
	}
	if err := f.program(); err != nil {
		return nil, nil, err
	}
	return f.prog, f.set, nil
}

type fileReader struct {
	file  string
	lines []string
	n     int    // the index of the line that is read
	rest  string // what is left of it

	prog    *Program
	layouts []layout
	set     *source.Set
	sources []*source.File // by their numbers, the first at 0
	starts  [][]int        // where the lines of each start

	structs map[string]*Struct
	data    map[string]*Data
	globals map[string]*Global
	funcs   map[string]*Func

	// of the function that is read:
	fn     *Func
	source int // the number of its source file, 0 for none
	locals map[string]*Local
	labels map[string]*Label
}

// next goes to the next line, without the tabs in front of it. The last line of
// a file is empty, and none is behind it.
func (f *fileReader) next() error {
	f.n++
	if f.n >= len(f.lines)-1 {
		return errors.New(TagLoweredCut, "the file of the lowered program ends too early", "file", f.file, "lines", len(f.lines)-1)
	}
	f.rest = strings.TrimLeft(f.lines[f.n], "\t")
	return nil
}

// names makes everything that has a name at the start of a line, so that a line
// may name what stands behind it.
func (f *fileReader) names() error {
	if len(f.lines) > 1 && f.lines[1] == wordLine {
		f.prog.words = Layout32
	}
	words := f.prog.Words()
	for f.n = 1; f.n < len(f.lines); f.n++ {
		word, rest, _ := strings.Cut(f.lines[f.n], " ")
		if word != "type" && word != "data" && word != "global" && word != "func" {
			continue
		}
		f.rest = rest
		if word != "type" {
			if err := f.expect("@"); err != nil {
				return err
			}
		}
		name, err := f.name()
		if err != nil {
			return err
		}
		taken := false
		switch word {
		case "type":
			_, taken = f.structs[name]
			t := &Struct{Name: name}
			for _, b := range words.BuiltinStructs() {
				if b.Name == name {
					t = b
				}
			}
			f.structs[name] = t
			f.prog.Types = append(f.prog.Types, t)
		case "data":
			d := &Data{Symbol: name}
			taken = f.data[name] != nil
			f.data[name] = d
			f.prog.Data = append(f.prog.Data, d)
		case "global":
			g := &Global{Symbol: name}
			taken = f.globals[name] != nil
			f.globals[name] = g
			f.prog.Globals = append(f.prog.Globals, g)
		case "func":
			fn := &Func{Symbol: name}
			taken = f.funcs[name] != nil
			f.funcs[name] = fn
			f.prog.Funcs = append(f.prog.Funcs, fn)
		}
		if taken {
			return errors.New(TagDuplicateLoweredName, "two things of one kind have one name", "file", f.file, "line", f.n+1, "name", name)
		}
	}
	return nil
}

// A place3 is a position as a line has it: the number of the file, 0 for that
// of the function, the line and the column.
type place3 struct{ file, line, col int }

// position returns the position at the end of a line, and the line without it.
func position(line string) (string, place3, bool) {
	i := strings.LastIndex(line, " !")
	if i < 0 {
		return line, place3{}, false
	}
	parts := strings.Split(line[i+2:], ":")
	if len(parts) != 2 && len(parts) != 3 {
		return line, place3{}, false
	}
	var numbers [3]int
	for k, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > math.MaxInt32 {
			return line, place3{}, false
		}
		numbers[3-len(parts)+k] = n
	}
	return line[:i], place3{numbers[0], numbers[1], numbers[2]}, true
}

// positions makes the set of the source files: each has as many lines as a
// position asks for, each as long as the last column that one names.
func (f *fileReader) positions() error {
	f.set = source.NewSet()
	var names []string
	var widths [][]int
	inside, total := 0, 0
	for f.n = 1; f.n < len(f.lines); f.n++ {
		line := f.lines[f.n]
		if quoted, ok := strings.CutPrefix(line, "file "+strconv.Itoa(len(names)+1)+" "); ok {
			name, err := strconv.Unquote(quoted)
			if err != nil {
				return errors.New(TagBadLoweredLine, "a source file has a number and a name in quotes", "file", f.file, "line", f.n+1, "at", quoted)
			}
			names, widths = append(names, name), append(widths, nil)
			continue
		}
		_, at, ok := position(line)
		isFunc := strings.HasPrefix(line, "func ")
		if isFunc {
			inside = at.file
		}
		if !ok {
			continue
		}
		if at.file == 0 {
			at.file = inside
		}
		if at.file == 0 || at.file > len(names) {
			return errors.New(TagUnknownLoweredName, "a position names a source file that the program does not have", "file", f.file, "line", f.n+1, "name", at.file)
		}
		w := widths[at.file-1]
		if more := at.line - len(w); more > 0 {
			total += more
			w = append(w, make([]int, min(more, maxSource))...)
		}
		if total += max(0, at.col-w[min(at.line, len(w))-1]); total > maxSource {
			return errors.New(TagBadLoweredLine, "the positions are of source files that are too large", "file", f.file, "line", f.n+1, "at", line)
		}
		w[at.line-1] = max(w[at.line-1], at.col)
		widths[at.file-1] = w
	}
	for i, name := range names {
		var text []byte
		starts := make([]int, len(widths[i]))
		for k, w := range widths[i] {
			starts[k] = len(text)
			text = append(append(text, strings.Repeat(" ", w)...), '\n')
		}
		f.sources = append(f.sources, f.set.Add(&source.File{Name: name, Content: text}))
		f.starts = append(f.starts, starts)
	}
	return nil
}

// maxSource is the number of bytes that the source files of a program may have
// together: a position is a number of 32 bits.
const maxSource = 1 << 30

// takePos takes the position from the end of the line.
func (f *fileReader) takePos() source.Pos {
	line, at, ok := position(f.rest)
	if !ok {
		return source.NoPos
	}
	f.rest = line
	if at.file == 0 {
		at.file = f.source
	} else if f.source == 0 {
		f.source = at.file // the line of a function
	}
	return f.sources[at.file-1].Pos(f.starts[at.file-1][at.line-1] + at.col - 1)
}

func (f *fileReader) program() error {
	for f.n = 0; ; {
		if err := f.next(); err != nil {
			return err
		}
		word, rest, _ := strings.Cut(f.rest, " ")
		f.rest = rest
		var err error
		switch word {
		case "target", "entry", "base", "sanitize", "written":
			err = f.origin(word)
		case "file":
			continue // positions has them
		case "word":
			// names has it, and it stands in one place.
			if f.n != 1 || f.prog.words != Layout32 {
				err = errors.New(TagBadLoweredLine, "the word of the target stands in the second line, and is 32", "file", f.file, "line", f.n+1, "at", word+" "+f.rest)
			}
			f.rest = ""
		case "type":
			err = f.structType()
		case "data":
			err = f.bytes()
		case "global":
			err = f.global()
		case "func":
			err = f.function()
		case "init":
			var fn *Func
			fn, err = f.function1()
			f.prog.Inits = append(f.prog.Inits, fn)
		case "start", "check", "thread", "asanreport":
			for _, r := range roles(f.prog) {
				if r.word == word {
					*r.fn, err = f.function1()
				}
			}
		case "shape":
			err = f.shape()
		case "site", "counter":
			err = f.where(word)
		case "renamed":
			err = f.renamed()
		case "end":
			return f.finish()
		default:
			err = errors.New(TagBadLoweredLine, "a line starts with a word of the format", "file", f.file, "line", f.n+1, "at", word)
		}
		if err != nil {
			return err
		}
		if f.rest != "" {
			return errors.New(TagBadLoweredLine, "a line has more than its kind has", "file", f.file, "line", f.n+1, "at", f.rest)
		}
	}
}

// origin reads a line about the build that the program is of.
func (f *fileReader) origin(word string) error {
	o := &f.prog.Origin
	if word == "base" {
		n, err := strconv.ParseUint(f.rest, 10, 64)
		if err != nil {
			return errors.New(TagBadLoweredLine, "the address of a program is a number", "file", f.file, "line", f.n+1, "at", f.rest)
		}
		o.Base, f.rest = n, ""
		return nil
	}
	text, err := strconv.Unquote(f.rest)
	if err != nil {
		return errors.New(TagBadLoweredLine, "what is said of the build is a text in quotes", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	f.rest = ""
	switch word {
	case "target":
		o.Target = text
	case "entry":
		o.Entry = text
	case "sanitize":
		if text != SanitizeAddress && text != SanitizeThread {
			return errors.New(TagBadLoweredLine, "the sanitizer of a build is that of addresses or that of threads", "file", f.file, "line", f.n+1, "at", text)
		}
		o.Sanitizer = text
	default:
		o.Files = append(o.Files, text)
	}
	return nil
}

// finish compares the numbers of the last line with what was read, and the
// layouts of the types with those of their fields.
func (f *fileReader) finish() error {
	p := f.prog
	want := strings.Join([]string{strconv.Itoa(len(p.Types)), strconv.Itoa(len(p.Data)), strconv.Itoa(len(p.Globals)), strconv.Itoa(len(p.Funcs))}, " ")
	if f.rest != want || f.n != len(f.lines)-2 || f.lines[f.n+1] != "" {
		return errors.New(TagLoweredCut, "the last line does not have the numbers of the types, the constant bytes, the variables and the functions", "file", f.file, "line", f.n+1, "want", want)
	}
	f.rest = ""
	return f.checkLayouts()
}

// skip takes the spaces, and word when it stands behind them.
func (f *fileReader) skip(word string) bool {
	f.rest = strings.TrimLeft(f.rest, " ")
	rest, ok := strings.CutPrefix(f.rest, word)
	if ok {
		f.rest = rest
	}
	return ok
}

// attribute takes the word when it stands next, as a whole word.
func (f *fileReader) attribute(word string) bool {
	rest := strings.TrimLeft(f.rest, " ")
	if !strings.HasPrefix(rest, word) || len(rest) > len(word) && isWord(rest[len(word)]) {
		return false
	}
	return f.skip(word)
}

func (f *fileReader) expect(word string) error {
	if !f.skip(word) {
		return errors.New(TagBadLoweredLine, "something else was expected in the line", "file", f.file, "line", f.n+1, "want", word, "at", f.rest)
	}
	return nil
}

// word takes the letters, digits and "_" that stand next: none is "".
func (f *fileReader) word() string {
	f.skip("")
	i := 0
	for i < len(f.rest) && isWord(f.rest[i]) {
		i++
	}
	word := f.rest[:i]
	f.rest = f.rest[i:]
	return word
}

// name takes a name, plain or in quotes.
func (f *fileReader) name() (string, error) {
	if f.skip(""); strings.HasPrefix(f.rest, `"`) {
		return f.quoted()
	}
	if word := f.word(); word != "" {
		return word, nil
	}
	return "", errors.New(TagBadLoweredLine, "a name was expected in the line", "file", f.file, "line", f.n+1, "at", f.rest)
}

func (f *fileReader) quoted() (string, error) {
	f.skip("")
	text, err := strconv.QuotedPrefix(f.rest)
	if err != nil {
		return "", errors.New(TagBadLoweredLine, "a text in quotes was expected in the line", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	f.rest = f.rest[len(text):]
	s, err := strconv.Unquote(text)
	if err != nil {
		return "", errors.NewErr(TagBadLoweredLine, err).SetMetadata("file", f.file, "line", f.n+1)
	}
	return s, nil
}

// number takes a decimal number that is not negative.
func (f *fileReader) number() (int64, error) {
	word := f.word()
	n, err := strconv.ParseInt(word, 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New(TagBadLoweredLine, "a number was expected in the line", "file", f.file, "line", f.n+1, "at", word+f.rest)
	}
	return n, nil
}

// typeOf takes a type, nil for "void".
func (f *fileReader) typeOf() (Type, error) {
	switch {
	case f.skip("*"):
		elem, err := f.typeOf()
		if err != nil || elem == nil {
			return f.noType(err)
		}
		if words := f.prog.Words(); Same(elem, words.ContextType) {
			return words.ContextPtr, nil
		}
		return &Ptr{Elem: elem}, nil
	case f.skip("["):
		n, err := f.number()
		if err != nil {
			return nil, err
		}
		if err := f.expect("]"); err != nil {
			return nil, err
		}
		elem, err := f.typeOf()
		if err != nil || elem == nil {
			return f.noType(err)
		}
		return &Array{Len: n, Elem: elem}, nil
	}
	quoted := strings.HasPrefix(f.rest, `"`)
	word, err := f.name()
	if err != nil {
		return nil, err
	}
	if t, ok := typeWords[word]; ok && !quoted {
		if word == "func" {
			return f.funcPtr()
		}
		return t, nil
	}
	if t := f.structs[word]; t != nil {
		return t, nil
	}
	return nil, errors.New(TagUnknownLoweredName, "the program has no such type", "file", f.file, "line", f.n+1, "name", word)
}

// noType returns err, or the error for "void" where a type has to stand.
func (f *fileReader) noType(err error) (Type, error) {
	if err != nil {
		return nil, err
	}
	return nil, errors.New(TagBadLoweredLine, "nothing has the type void", "file", f.file, "line", f.n+1, "at", f.rest)
}

func (f *fileReader) funcPtr() (Type, error) {
	t := &FuncPtr{}
	err := f.list("(", func() error {
		p, err := f.typeOf()
		if err != nil || p == nil {
			_, err = f.noType(err)
		}
		t.Params = append(t.Params, p)
		return err
	})
	if err != nil {
		return nil, err
	}
	t.Result, err = f.typeOf()
	return t, err
}

// list takes "(", what item takes, any number of times with commas between, and
// ")".
func (f *fileReader) list(open string, item func() error) error {
	if err := f.expect(open); err != nil {
		return err
	}
	for more := !f.skip(")"); more; {
		if err := item(); err != nil {
			return err
		}
		if more = f.skip(","); !more {
			return f.expect(")")
		}
	}
	return nil
}

func (f *fileReader) structType() error {
	name, err := f.name()
	if err != nil {
		return err
	}
	read := &Struct{Name: name}
	var size, align int64
	for _, part := range []struct {
		word string
		to   *int64
	}{{"size", &size}, {"align", &align}} {
		if err := f.expect(part.word); err != nil {
			return err
		}
		if *part.to, err = f.number(); err != nil {
			return err
		}
	}
	read.Builtin, read.Packed = f.attribute("builtin"), f.attribute("packed")
	read.Union = f.attribute("union")
	if f.attribute("vector") {
		t, err := f.typeOf()
		if err != nil {
			return err
		}
		whole, ok := t.(*Array)
		if !ok {
			return errors.New(TagBadLoweredLine, "a vector is written as an array", "file", f.file, "line", f.n+1, "at", f.rest)
		}
		read.Vec = &Vec{Elem: whole.Elem, N: int(whole.Len)}
	}
	if slice := f.attribute("slice"); slice || f.attribute("dynamic") {
		read.Dynamic = !slice
		if read.Elem, err = f.typeOf(); err != nil {
			return err
		}
	}
	if err := f.expect("{"); err != nil {
		return err
	}
	line := f.n + 1
	var offsets []int64
	for {
		if err := f.next(); err != nil {
			return err
		}
		if f.rest == "}" {
			f.rest = ""
			break
		}
		field := Field{}
		if field.Name, err = f.name(); err != nil {
			return err
		}
		if field.Type, err = f.typeOf(); err != nil || field.Type == nil {
			_, err = f.noType(err)
			return err
		}
		if err := f.expect("at"); err != nil {
			return err
		}
		at, err := f.number()
		if err != nil {
			return err
		}
		read.Fields, offsets = append(read.Fields, field), append(offsets, at)
	}
	t := f.structs[name]
	if t.Builtin != read.Builtin || t.Builtin && (read.Union || !sameFields(t, read)) {
		return errors.New(TagBadLoweredLayout, "a type of the runtime does not have the fields that this compiler gives it", "file", f.file, "line", line, "type", name)
	}
	if !t.Builtin {
		*t = *read
	}
	f.layouts = append(f.layouts, layout{t: t, size: size, align: align, offsets: offsets, line: line})
	return nil
}

// A layout is what the file says of the layout of a type, and in which line.
type layout struct {
	t           *Struct
	size, align int64
	offsets     []int64
	line        int
}

// checkLayouts compares the layouts that the file gives with those of the
// fields of each type.
func (f *fileReader) checkLayouts() error {
	sized := map[*Struct]bool{}
	words := f.prog.Words()
	for _, l := range f.layouts {
		ok := hasSize(l.t, sized) && words.SizeOf(l.t) == l.size && words.AlignOf(l.t) == l.align
		if l.t.Union {
			ok = ok && !l.t.Packed && l.t.Vec == nil && l.t.Elem == nil && l.size > 0
		}
		for i, at := range l.offsets {
			ok = ok && words.OffsetOf(l.t, i) == at
		}
		if !ok {
			return errors.New(TagBadLoweredLayout, "the layout of a type is not the one of its fields", "file", f.file, "line", l.line, "type", l.t.Name)
		}
	}
	return nil
}

// hasSize reports whether t has a size: whether it is not a part of itself. In
// sized is what is known of the structs, false for one that is being looked at.
func hasSize(t Type, sized map[*Struct]bool) bool {
	switch t := t.(type) {
	case *Array:
		return hasSize(t.Elem, sized)
	case *Struct:
		if known, seen := sized[t]; seen {
			return known
		}
		sized[t] = false
		for _, field := range t.Fields {
			if !hasSize(field.Type, sized) {
				return false
			}
		}
		sized[t] = true
	}
	return true
}

func sameFields(a, b *Struct) bool {
	return slices.EqualFunc(a.Fields, b.Fields, func(x, y Field) bool { return x.Name == y.Name && Same(x.Type, y.Type) })
}

func (f *fileReader) bytes() error {
	name, err := f.symbol()
	if err != nil {
		return err
	}
	text, err := f.quoted()
	f.data[name].Bytes = []byte(text)
	return err
}

// symbol takes "@" and a name.
func (f *fileReader) symbol() (string, error) {
	if err := f.expect("@"); err != nil {
		return "", err
	}
	return f.name()
}

func (f *fileReader) global() error {
	name, err := f.symbol()
	if err != nil {
		return err
	}
	g := f.globals[name]
	if g.Type, err = f.typeOf(); err != nil || g.Type == nil {
		_, err = f.noType(err)
		return err
	}
	g.ReadOnly = f.attribute("readonly")
	if f.attribute("extern") {
		if g.Extern, err = f.quoted(); err != nil {
			return err
		}
	}
	for _, more := range []struct {
		word  string
		names *[]string
	}{{"name", &g.Names}, {"endname", &g.EndNames}} {
		for f.attribute(more.word) {
			text, err := f.quoted()
			if err != nil {
				return err
			}
			*more.names = append(*more.names, text)
		}
	}
	if f.skip("=") {
		g.Init, err = f.static()
	}
	return err
}

// function1 takes the name of a function of the program.
func (f *fileReader) function1() (*Func, error) {
	name, err := f.symbol()
	if err != nil {
		return nil, err
	}
	if fn := f.funcs[name]; fn != nil {
		return fn, nil
	}
	return nil, errors.New(TagUnknownLoweredName, "the program has no such function", "file", f.file, "line", f.n+1, "name", name)
}

func (f *fileReader) shape() error {
	t, err := f.typeOf()
	if err != nil {
		return err
	}
	shape, ok := t.(*FuncPtr)
	if !ok {
		return errors.New(TagBadLoweredLine, "a shape is the type of a function", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	f.prog.CallShapes = append(f.prog.CallShapes, shape)
	return nil
}

// where reads a line of the table of sites or of counters: a file and its two
// or four numbers.
func (f *fileReader) where(word string) error {
	file, err := f.quoted()
	if err != nil {
		return err
	}
	numbers := make([]int, 2)
	if word == "counter" {
		numbers = make([]int, 4)
	}
	for i := range numbers {
		n, err := f.number()
		if err != nil {
			return err
		}
		numbers[i] = int(n)
	}
	if word == "counter" {
		f.prog.Counters = append(f.prog.Counters, CoverPos{File: file, Line: numbers[0], Col: numbers[1], EndLine: numbers[2], EndCol: numbers[3]})
	} else {
		f.prog.Sites = append(f.prog.Sites, SitePos{File: file, Line: numbers[0], Col: numbers[1]})
	}
	return nil
}

func (f *fileReader) renamed() error {
	symbol, err := f.name()
	if err != nil {
		return err
	}
	was, err := f.name()
	f.prog.Renamed = append(f.prog.Renamed, Renamed{Symbol: symbol, Was: was})
	return err
}

func (f *fileReader) function() error {
	f.source, f.locals, f.labels = 0, map[string]*Local{}, map[string]*Label{}
	pos := f.takePos()
	name, err := f.symbol()
	if err != nil {
		return err
	}
	fn := f.funcs[name]
	f.fn, fn.Pos = fn, pos
	if fn.Name, err = f.quoted(); err != nil {
		return err
	}
	if err := f.list("(", func() error {
		p, err := f.local()
		fn.Params = append(fn.Params, p)
		return err
	}); err != nil {
		return err
	}
	if fn.Result, err = f.typeOf(); err != nil {
		return err
	}
	if f.attribute("extern") {
		if fn.Extern, err = f.quoted(); err != nil {
			return err
		}
		if f.attribute("variadic") {
			n, err := f.number()
			if err != nil {
				return err
			}
			if n < 1 || n > int64(len(fn.Params)) {
				return errors.New(TagBadLoweredLine, "a function of C has its \"...\" behind one of its parameters", "file", f.file, "line", f.n+1, "at", itoa(n)+f.rest)
			}
			fn.Variadic = int(n)
		}
	}
	if f.attribute("import") {
		if fn.Module, err = f.quoted(); err != nil {
			return err
		}
	}
	if f.attribute("export") {
		if fn.Export, err = f.quoted(); err != nil {
			return err
		}
	}
	if f.attribute("cpu") {
		list, err := f.quoted()
		if err != nil {
			return err
		}
		var unknown []string
		if fn.CPU, unknown = cpu.Parse(list); len(unknown) > 0 {
			return errors.New(TagUnknownLoweredName, "no processor has these instructions", "file", f.file, "line", f.n+1, "name", strings.Join(unknown, ", "))
		}
	}
	own := ""
	if f.attribute("context") {
		if err := f.expect("%"); err != nil {
			return err
		}
		if own, err = f.name(); err != nil {
			return err
		}
	}
	if !f.skip("{") {
		return nil
	}
	fn.HasBody = true
	if err := f.next(); err != nil {
		return err
	}
	for f.attribute("var") {
		l, err := f.local()
		if err != nil {
			return err
		}
		if f.rest != "" {
			return errors.New(TagBadLoweredLine, "a line has more than its kind has", "file", f.file, "line", f.n+1, "at", f.rest)
		}
		fn.Locals = append(fn.Locals, l)
		if err := f.next(); err != nil {
			return err
		}
	}
	if own != "" {
		if fn.OwnCtx = f.locals[own]; fn.OwnCtx == nil {
			return errors.New(TagUnknownLoweredName, "the function has no such variable", "file", f.file, "line", f.n+1, "name", own)
		}
	}
	fn.Body, err = f.stmts()
	return err
}

func (f *fileReader) local() (*Local, error) {
	if err := f.expect("%"); err != nil {
		return nil, err
	}
	name, err := f.name()
	if err != nil {
		return nil, err
	}
	if f.locals[name] != nil {
		return nil, errors.New(TagDuplicateLoweredName, "two variables of a function have one name", "file", f.file, "line", f.n+1, "name", name)
	}
	t, err := f.typeOf()
	if err != nil || t == nil {
		_, err = f.noType(err)
		return nil, err
	}
	l := &Local{Name: name, Type: t, Temp: f.attribute("temp")}
	f.locals[name] = l
	return l, nil
}

// stmts reads statements from the line that is read on, up to the one that
// starts with "}", whose rest it leaves.
func (f *fileReader) stmts() ([]Stmt, error) {
	var list []Stmt
	for !f.skip("}") {
		s, err := f.stmt()
		if err != nil {
			return nil, err
		}
		list = append(list, s)
		if f.rest != "" {
			return nil, errors.New(TagBadLoweredLine, "a line has more than its kind has", "file", f.file, "line", f.n+1, "at", f.rest)
		}
		if err := f.next(); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// inner reads the statements between "{" at the end of a line and "}".
func (f *fileReader) inner() ([]Stmt, error) {
	if err := f.expect("{"); err != nil {
		return nil, err
	}
	if f.rest != "" {
		return nil, errors.New(TagBadLoweredLine, "a line has more than its kind has", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	if err := f.next(); err != nil {
		return nil, err
	}
	return f.stmts()
}

func (f *fileReader) stmt() (Stmt, error) {
	at := f.takePos()
	if f.rest == "" || strings.ContainsRune("%@(", rune(f.rest[0])) {
		dst, err := f.place()
		if err != nil {
			return nil, err
		}
		if err := f.expect("="); err != nil {
			return nil, err
		}
		switch {
		case f.attribute("call"):
			return f.call(at, dst)
		case f.attribute("atomic"):
			return f.atomic(at, dst)
		}
		src, err := f.expr()
		return &Assign{At: at, Dst: dst, Src: src}, err
	}
	switch word := f.word(); word {
	case "call":
		return f.call(at, nil)
	case "atomic":
		return f.atomic(at, nil)
	case "if":
		s := &If{At: at}
		var err error
		if s.Cond, err = f.expr(); err != nil {
			return nil, err
		}
		if s.Then, err = f.inner(); err != nil {
			return nil, err
		}
		if f.attribute("else") {
			s.Else, err = f.inner()
		}
		return s, err
	case "loop", "block":
		l, err := f.label()
		if err != nil {
			return nil, err
		}
		list, err := f.inner()
		delete(f.labels, l.Name)
		if word == "loop" {
			return &Loop{At: at, Label: l, Body: list}, err
		}
		return &Block{At: at, Label: l, Stmts: list}, err
	case "break":
		name, err := f.name()
		if err != nil {
			return nil, err
		}
		l := f.labels[name]
		if l == nil {
			return nil, errors.New(TagUnknownLoweredName, "no loop or block around the statement has the label", "file", f.file, "line", f.n+1, "name", name)
		}
		l.Used = true
		return &Break{At: at, Label: l}, nil
	case "return":
		if f.rest == "" {
			return &Return{At: at}, nil
		}
		value, err := f.expr()
		return &Return{At: at, Value: value}, err
	case "notnil":
		ptr, err := f.expr()
		if err != nil {
			return nil, err
		}
		place, err := f.placeNumber()
		return &NilCheck{At: at, Ptr: ptr, Place: place}, err
	case "panic":
		kind := f.word()
		k := slices.Index(panicNames[:], kind)
		if k <= 0 {
			return nil, errors.New(TagUnknownLoweredName, "no panic has the name", "file", f.file, "line", f.n+1, "name", kind)
		}
		args, err := f.args()
		if err != nil {
			return nil, err
		}
		place, err := f.placeNumber()
		return &Panic{At: at, Kind: PanicKind(k), Args: args, Place: place}, err
	default:
		return nil, errors.New(TagBadLoweredLine, "a statement starts with a place or a word of the format", "file", f.file, "line", f.n+1, "at", word+f.rest)
	}
}

// placeNumber takes the number of the place of a panic, "at 17", or nothing: 0.
func (f *fileReader) placeNumber() (int, error) {
	if !f.attribute("at") {
		return 0, nil
	}
	n, err := f.number()
	if err != nil || n < 1 || n > maxPlace {
		return 0, errors.New(TagBadLoweredLine, "the number of a place was expected behind \"at\"", "file", f.file, "line", f.n+1, "number", n)
	}
	return int(n), nil
}

func (f *fileReader) label() (*Label, error) {
	name, err := f.name()
	if err != nil {
		return nil, err
	}
	if f.labels[name] != nil {
		return nil, errors.New(TagDuplicateLoweredName, "a loop or a block has the label of one around it", "file", f.file, "line", f.n+1, "name", name)
	}
	l := &Label{Name: name}
	f.labels[name] = l
	return l, nil
}

func (f *fileReader) call(at source.Pos, dst Place) (Stmt, error) {
	fn, err := f.expr()
	if err != nil {
		return nil, err
	}
	s := &CallStmt{At: at, Dst: dst, Fn: fn}
	if s.Args, err = f.args(); err != nil {
		return nil, err
	}
	if f.attribute("site") {
		n, err := f.number()
		if err != nil {
			return nil, err
		}
		s.Site = int(n)
	}
	return s, nil
}

func (f *fileReader) atomic(at source.Pos, dst Place) (Stmt, error) {
	word := f.word()
	s := &Atomic{At: at, Dst: dst}
	for op, w := range atomicWords {
		if w == word {
			s.Op = op
		}
	}
	if s.Op == 0 {
		return nil, errors.New(TagUnknownLoweredName, "no atomic operation has the name", "file", f.file, "line", f.n+1, "name", word)
	}
	args, err := f.args()
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, errors.New(TagBadLoweredLine, "an atomic operation has an address", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	s.Addr = args[0]
	if len(args) > 1 {
		s.Args = args[1:]
	}
	return s, nil
}

func (f *fileReader) args() ([]Expr, error) {
	var args []Expr
	err := f.list("(", func() error {
		e, err := f.expr()
		args = append(args, e)
		return err
	})
	return args, err
}

// place takes a place: a variable or what a pointer points to, with the fields
// and elements behind it.
func (f *fileReader) place() (Place, error) {
	var p Place
	switch {
	case f.skip("%"):
		name, err := f.name()
		if err != nil {
			return nil, err
		}
		l := f.locals[name]
		if l == nil {
			return nil, errors.New(TagUnknownLoweredName, "the function has no such variable", "file", f.file, "line", f.n+1, "name", name)
		}
		p = &LocalRef{Local: l}
	case f.skip("@"):
		name, err := f.name()
		if err != nil {
			return nil, err
		}
		g := f.globals[name]
		if g == nil {
			return nil, errors.New(TagUnknownLoweredName, "the program has no such variable", "file", f.file, "line", f.n+1, "name", name)
		}
		p = &GlobalRef{Global: g}
	default:
		if err := f.expect("(*"); err != nil {
			return nil, err
		}
		ptr, err := f.expr()
		if err != nil {
			return nil, err
		}
		if t, ok := ptr.Type().(*Ptr); !ok || t.Elem == nil {
			return nil, errors.New(TagBadLoweredPlace, "nothing is known of what the value points to", "file", f.file, "line", f.n+1, "at", f.rest)
		}
		if err := f.expect(")"); err != nil {
			return nil, err
		}
		p = &Deref{Ptr: ptr}
	}
	for {
		var err error
		switch {
		case strings.HasPrefix(f.rest, "."):
			f.rest = f.rest[1:]
			p, err = f.field(p)
		case strings.HasPrefix(f.rest, "["):
			f.rest = f.rest[1:]
			p, err = f.element(p)
		default:
			return p, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (f *fileReader) field(p Place) (Place, error) {
	name, err := f.name()
	if err != nil {
		return nil, err
	}
	index := -1
	t, ok := p.Type().(*Struct)
	if ok {
		index = slices.IndexFunc(t.Fields, func(x Field) bool { return x.Name == name })
	}
	if strings.HasPrefix(f.rest, "~") {
		f.rest = f.rest[1:]
		n, err := f.number()
		if err != nil {
			return nil, err
		}
		if index >= 0 && n < int64(len(t.Fields)) && t.Fields[n].Name == name {
			index = int(n)
		} else {
			index = -1
		}
	}
	if index < 0 {
		return nil, errors.New(TagBadLoweredPlace, "the value has no such field", "file", f.file, "line", f.n+1, "field", name)
	}
	return &FieldOf{X: p, Index: index}, nil
}

func (f *fileReader) element(p Place) (Place, error) {
	index, err := f.expr()
	if err != nil {
		return nil, err
	}
	if _, ok := p.Type().(*Array); !ok {
		return nil, errors.New(TagBadLoweredPlace, "the value is no array", "file", f.file, "line", f.n+1, "at", f.rest)
	}
	return &IndexOf{X: p, Index: index}, f.expect("]")
}

func (f *fileReader) expr() (Expr, error) {
	f.skip("")
	if f.rest == "" {
		return nil, errors.New(TagBadLoweredLine, "a value was expected in the line", "file", f.file, "line", f.n+1, "at", "")
	}
	switch c := f.rest[0]; {
	case c == '%' || c == '@' || strings.HasPrefix(f.rest, "(*"):
		p, err := f.place()
		if err != nil {
			return nil, err
		}
		return &Load{X: p}, nil
	case c == '&':
		f.rest = f.rest[1:]
		p, err := f.place()
		if err != nil {
			return nil, err
		}
		return &AddrOf{X: p}, nil
	case c == '(':
		f.rest = f.rest[1:]
		return f.binary()
	case c == '-' || c >= '0' && c <= '9':
		return f.constant()
	}
	return f.operation()
}

func (f *fileReader) binary() (Expr, error) {
	x, err := f.expr()
	if err != nil {
		return nil, err
	}
	f.skip("")
	word, rest, _ := strings.Cut(f.rest, " ")
	f.rest = rest
	name, wide := strings.CutSuffix(word, "?")
	op := Op(0)
	for o := Add; o <= MulHigh; o++ {
		if opNames[o] == name {
			op = o
		}
	}
	if op == 0 {
		return nil, errors.New(TagUnknownLoweredName, "no operation on two values has the name", "file", f.file, "line", f.n+1, "name", word)
	}
	y, err := f.expr()
	if err != nil {
		return nil, err
	}
	return &Binary{Op: op, X: x, Y: y, Wide: wide}, f.expect(")")
}

// constant takes a number, with ":" and its type behind it when it is no int64.
func (f *fileReader) constant() (Expr, error) {
	i := 0
	for i < len(f.rest) && (isWord(f.rest[i]) || strings.IndexByte("+-.", f.rest[i]) >= 0) {
		i++
	}
	text := f.rest[:i]
	f.rest = f.rest[i:]
	t := Int64Type
	if f.skip(":") {
		var err error
		if t, err = f.typeOf(); err != nil {
			return nil, err
		}
	}
	c := &Const{Typ: t}
	var err error
	switch t := t.(type) {
	case *Int:
		if t.Signed {
			var n int64
			n, err = strconv.ParseInt(text, 10, t.Bits)
			c.Bits = uint64(n)
		} else {
			c.Bits, err = strconv.ParseUint(text, 10, t.Bits)
		}
	case *Float:
		c.Float, err = strconv.ParseFloat(text, 64)
	default:
		return nil, errors.New(TagBadLoweredLine, "a number has the type of one", "file", f.file, "line", f.n+1, "at", text)
	}
	if err != nil {
		return nil, errors.NewErr(TagBadLoweredLine, err).SetMetadata("file", f.file, "line", f.n+1)
	}
	return c, nil
}

// operation takes a value that starts with a word.
func (f *fileReader) operation() (Expr, error) {
	word := f.word()
	switch word {
	case "true", "false":
		c := &Const{Typ: BoolType}
		if word == "true" {
			c.Bits = 1
		}
		return c, nil
	case "nil":
		if err := f.expect(":"); err != nil {
			return nil, err
		}
		t, err := f.typeOf()
		if err != nil || t == nil {
			_, err = f.noType(err)
			return nil, err
		}
		return &Const{Typ: t}, nil
	case "cpufeatures":
		return &CPUFeatures{}, nil
	case "bits":
		return f.bits()
	case "zero":
		if err := f.expect("("); err != nil {
			return nil, err
		}
		t, err := f.typeOf()
		if err != nil || t == nil {
			_, err = f.noType(err)
			return nil, err
		}
		return &Zero{Typ: t}, f.expect(")")
	case "fn":
		if err := f.expect("("); err != nil {
			return nil, err
		}
		fn, err := f.function1()
		if err != nil {
			return nil, err
		}
		return &FuncAddr{Fn: fn}, f.expect(")")
	case "data":
		if err := f.expect("("); err != nil {
			return nil, err
		}
		name, err := f.symbol()
		if err != nil {
			return nil, err
		}
		if f.data[name] == nil {
			return nil, errors.New(TagUnknownLoweredName, "the program has no such constant bytes", "file", f.file, "line", f.n+1, "name", name)
		}
		return &DataAddr{Data: f.data[name]}, f.expect(")")
	case "convert", "saturate":
		return f.convert(word == "saturate")
	}
	for _, op := range slices.Sorted(maps.Keys(unaryWords)) {
		if unaryWords[op] == word {
			if err := f.expect("("); err != nil {
				return nil, err
			}
			x, err := f.expr()
			if err != nil {
				return nil, err
			}
			return &Unary{Op: op, X: x}, f.expect(")")
		}
	}
	return nil, errors.New(TagBadLoweredLine, "a value starts with a word of the format", "file", f.file, "line", f.n+1, "at", word+f.rest)
}

// bits takes a constant that is written by its bits.
func (f *fileReader) bits() (Expr, error) {
	if err := f.expect("("); err != nil {
		return nil, err
	}
	word := f.word()
	digits, isHex := strings.CutPrefix(word, "0x")
	n, err := strconv.ParseUint(digits, 16, 64)
	if err != nil || !isHex {
		return nil, errors.New(TagBadLoweredLine, "the bits of a constant are a hexadecimal number", "file", f.file, "line", f.n+1, "at", word)
	}
	if err := f.expect(","); err != nil {
		return nil, err
	}
	t, err := f.typeOf()
	if err != nil || t == nil {
		_, err = f.noType(err)
		return nil, err
	}
	c := &Const{Typ: t, Bits: n}
	if _, isFloat := t.(*Float); isFloat {
		c.Bits, c.Float = 0, math.Float64frombits(n)
	}
	return c, f.expect(")")
}

func (f *fileReader) convert(saturating bool) (Expr, error) {
	c := &Convert{Saturating: saturating}
	if strings.HasPrefix(f.rest, ".") {
		f.rest = f.rest[1:]
		word := f.word()
		for why, w := range whyWords {
			if w == word {
				c.Why = why
			}
		}
		if c.Why == WhyUnsaid {
			return nil, errors.New(TagUnknownLoweredName, "no reason of a conversion has the name", "file", f.file, "line", f.n+1, "name", word)
		}
	}
	if err := f.expect("("); err != nil {
		return nil, err
	}
	var err error
	if c.To, err = f.typeOf(); err != nil || c.To == nil {
		_, err = f.noType(err)
		return nil, err
	}
	if err := f.expect(","); err != nil {
		return nil, err
	}
	if c.X, err = f.expr(); err != nil {
		return nil, err
	}
	return c, f.expect(")")
}

// static takes the start value of a variable, or of a part of one: nil for "_".
func (f *fileReader) static() (Static, error) {
	f.skip("")
	switch {
	case strings.HasPrefix(f.rest, "&@"):
		f.rest = f.rest[1:]
		name, err := f.symbol()
		if err != nil {
			return nil, err
		}
		g := f.globals[name]
		if g == nil {
			return nil, errors.New(TagUnknownLoweredName, "the program has no such variable", "file", f.file, "line", f.n+1, "name", name)
		}
		return &GlobalAddr{Global: g}, nil
	case f.attribute("_"):
		return nil, nil
	case f.attribute("list"):
		return f.staticList()
	}
	at := f.rest
	e, err := f.expr()
	if err != nil {
		return nil, err
	}
	s, ok := e.(Static)
	if !ok {
		return nil, errors.New(TagBadLoweredLine, "a variable starts with a value that is known before the program runs", "file", f.file, "line", f.n+1, "at", at)
	}
	return s, nil
}

func (f *fileReader) staticList() (Static, error) {
	s := &StaticList{}
	first := true
	err := f.list("(", func() error {
		if first {
			first = false
			t, err := f.typeOf()
			if err != nil || t == nil {
				_, err = f.noType(err)
			}
			if st, ok := t.(*Struct); ok && st.Union {
				return errors.New(TagBadLoweredLine, "a union cannot start with a list of members", "file", f.file, "line", f.n+1, "type", st.Name)
			}
			s.Typ = t
			return err
		}
		e, err := f.static()
		s.Elems = append(s.Elems, e)
		return err
	})
	return s, err
}

// The tags of the errors of ReadFile.
const (
	// TagLoweredReadFailed is the error of ReadFile when its reader fails.
	TagLoweredReadFailed = "LoweredReadFailed"
	// TagLoweredVersion is the error of ReadFile for a file of another version, or of another kind.
	TagLoweredVersion = "LoweredVersion"
	// TagLoweredCut is the error of ReadFile for a file that is not whole.
	TagLoweredCut = "LoweredCut"
	// TagBadLoweredLine is the error of ReadFile for a line that is not of the format.
	TagBadLoweredLine = "BadLoweredLine"
	// TagUnknownLoweredName is the error of ReadFile for a name that nothing has.
	TagUnknownLoweredName = "UnknownLoweredName"
	// TagDuplicateLoweredName is the error of ReadFile for a name that two things have.
	TagDuplicateLoweredName = "DuplicateLoweredName"
	// TagBadLoweredLayout is the error of ReadFile for a type whose layout is not the one of its fields.
	TagBadLoweredLayout = "BadLoweredLayout"
	// TagBadLoweredPlace is the error of ReadFile for a field, an element or a target of something that has none.
	TagBadLoweredPlace = "BadLoweredPlace"
)
