package native

import (
	"encoding/binary"
	"math"
	"runtime"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// codeAlign is the number that the address of every function is a multiple
// of.
const codeAlign = 16

// A linker puts the parts of a program into the sections of an image and
// keeps what refers to what until every part has its place.
type linker struct {
	img     *obj.Image
	ids     map[any]int32    // the number of every function, global and piece of data
	names   map[string]int32 // the number of what objects define, and of what the program declares with //vare:extern, by name
	own     map[string]int32 // the number of every function of the program by its symbol
	symbols []symbol         // by number
	fixups  [3][]fixup       // by the section that holds the reference
	aligns  [4]uint64        // the largest alignment that a part of each section needs
	unit    bool             // it makes an object file (CompileUnit)
	arm64   bool             // the program is for arm64 (Options.ARM64)
	riscv64 bool             // and for RISC-V
	darwin  bool             // the Apple arm64 calling convention
	windows bool             // it is for Windows (Options.Windows)
	cpu     cpu.Features     // what every function may use (SPEC §5.4, -cpu)
	front   map[sectionKey]place
	checked bool // the code is that of the checked mode (Options.Checked)
	rules   rewrite.Table
	facts   *Facts       // see Options.Facts
	debug   *Debug       // what a debugger is told, or nil for nothing
	funcs   []dwarf.Func // for debug: the functions that have code, by address
	files   map[string]int
	sources []string                         // the files of funcs
	dtypes  map[*lower.DebugType]*dwarf.Type // the types of the variables of funcs, each once
	aliases []alias                          // the more names of globals (lower.Global.Names, EndNames)
	imports []imported                       // the functions of the libraries of Windows, for an executable
}

// An alias is another name of the address of a global, or of the address
// behind it, which other files see.
type alias struct {
	id     int32
	global *lower.Global
	end    bool
}

// bootPrefix is the start of the names of the sections that stand in front of
// all code, in the order of the files: what must be near the start of a
// program for a machine without an operating system, such as the header that
// a boot loader looks for.
const bootPrefix = ".boot"

// A sectionKey names a section of an object that was put in front of the
// others: in front of the code, or of the read-only data for a note.
type sectionKey struct {
	object  *asm.Object
	section int
}

// A place is an offset in a section of the image.
type place struct {
	section obj.Section
	offset  uint64
}

// A symbol is a place of the image that others refer to.
type symbol struct {
	name    string
	section obj.Section
	offset  uint64
	size    uint64
	defined bool
	global  bool // in an object file: other files see it
}

// A fixup is a reference in the bytes of a section: the address of a symbol,
// or the distance to it.
type fixup struct {
	at uint64 // the offset in the section of the Fixup's Offset 0
	fix.Fixup
}

func newLinker() *linker {
	return &linker{img: &obj.Image{}, ids: map[any]int32{}, names: map[string]int32{}, own: map[string]int32{}}
}

// Objects are the assembled files that a program is joined with.
type Objects struct {
	Runtime []*asm.Object // of the layer to the system: they may call the functions of the runtime by their symbols
	Program []*asm.Object // of the packages of the program: they see the names of assembly files alone
}

// Symbol returns the number of a function, a global or a piece of data.
func (l *linker) Symbol(x any) int32 { return l.ids[x] }

// Compile turns a lowered program into the image of an executable (SPEC
// §16.4). It writes the code of every function, gives every global and piece
// of data a place, and resolves the references between them. The program
// starts at the symbol of the options. The objects are joined in: they define what the
// program declares with //vare:extern.
//
// It fails with the tag NativeNotYet for a program with a construct that the
// backend cannot build yet, with UndefinedSymbol for a reference to something
// that nothing defines, and with SymbolDefinedTwice for a name that two
// objects define.
func Compile(p *lower.Program, objects Objects, opts Options) (*obj.Image, error) {
	return compile(p, objects, opts, runtime.GOMAXPROCS(0), nil)
}

// Options are the choices of Compile.
type Options struct {
	Darwin  bool           // use the Apple arm64 calling convention
	ARM64   bool           // the program is for arm64, and not for x86-64
	RISCV64 bool           // the program is for RISC-V
	Windows bool           // the program is for Windows, on x86-64: its functions have the calling convention of that system
	Entry   string         // the symbol that the program starts at
	Exe     obj.ExeOptions // where the program will be in memory: WriteExecutable must get the same
	CPU     cpu.Features   // what every function may use besides the instructions of all processors (SPEC §5.4, -cpu)
	NeedCPU bool           // the program ends with a message on a processor without those of CPU
	Checked bool           // every operation has the one shape that SHAPES-native.md gives it (SPEC §22.4)
	Rules   rewrite.Table  // the rewrite rules (SPEC §22.6), which nothing asks with Checked
	Debug   *Debug         // the image has what a debugger reads (SPEC §25.5), or nil
	Facts   *Facts         // gets what the backend knows of the functions that it wrote, or nil
	Linking func()         // called when the code is written and the rest begins, for who measures the stages; or nil
}

// compile is Compile with the number of workers that write code at the same
// time, and with a function beside those of the program, the entry,
// which the test of this package writes with the encoder.
func compile(p *lower.Program, objects Objects, opts Options, workers int, start func(b *amd64.Buf, l *linker)) (*obj.Image, error) {
	l := newLinker()
	l.setOptions(opts)
	l.number(p)
	entry := opts.Entry
	if start != nil {
		g := amd64.NewGen(l, p.Check, 0)
		l.ids[entry], l.own[entry] = int32(len(l.symbols)), int32(len(l.symbols))
		l.symbols = append(l.symbols, symbol{name: entry})
		start(&g.Buf, l)
		l.define(entry, 0, g.Buf.Len())
		l.img.Text = g.Buf.Code
		for _, f := range g.Buf.Fixups {
			l.fixups[obj.Text] = append(l.fixups[obj.Text], fixup{Fixup: f})
		}
	}
	var need cpu.Features
	if opts.NeedCPU {
		need = opts.CPU
	}
	objects, entry, err := l.addFeatures(p, objects, need, entry)
	if err != nil {
		return nil, err
	}
	if err := l.join(p, objects, workers, opts.Linking); err != nil {
		return nil, err
	}
	l.importAll()
	if err := l.resolve(entry, opts.Exe); err != nil {
		return nil, err
	}
	l.img.Debug = l.program()
	return l.img, nil
}

// setOptions takes over what the options say of the code.
func (l *linker) setOptions(opts Options) {
	l.cpu, l.debug, l.checked, l.rules, l.facts, l.arm64 = opts.CPU, opts.Debug, opts.Checked, opts.Rules, opts.Facts, opts.ARM64
	l.riscv64, l.windows, l.darwin = opts.RISCV64, opts.Windows, opts.Darwin
	switch {
	case l.arm64:
		l.img.Machine = obj.ARM64
	case l.riscv64:
		l.img.Machine = obj.RISCV64
	}
}

// join writes the code of the program and puts everything into its section.
// What lies between the parts is still open.
func (l *linker) join(p *lower.Program, objects Objects, workers int, linking func()) error {
	for _, o := range objects.Program {
		l.frontSections(o)
	}
	if err := l.code(p, workers); err != nil {
		return err
	}
	if linking != nil {
		linking()
	}
	for _, o := range objects.Runtime {
		if err := l.object(o, true); err != nil {
			return err
		}
	}
	for _, o := range objects.Program {
		if err := l.object(o, false); err != nil {
			return err
		}
	}
	for _, d := range p.Data {
		l.place(d, obj.ROData, 1, d.Bytes)
	}
	for _, g := range p.Globals {
		if err := l.global(g); err != nil {
			return err
		}
	}
	for _, a := range l.aliases {
		of := l.symbols[l.ids[a.global]]
		s := &l.symbols[a.id]
		s.section, s.offset, s.defined = of.section, of.offset, true
		if a.end {
			s.offset += of.size
		}
	}
	return nil
}

// align returns the alignment of a section in an object file.
func (l *linker) align(s obj.Section) uint64 { return max(l.aligns[s], codeAlign) }

// number gives everything that has a name a number. A function of C or of
// assembly has the name that it has there.
func (l *linker) number(p *lower.Program) {
	add := func(x any, name string) {
		l.ids[x] = int32(len(l.symbols))
		l.symbols = append(l.symbols, symbol{name: name})
	}
	// What the program exports first: another package may declare it with
	// //vare:extern, as the runtime does with what a freestanding program
	// supplies.
	for _, f := range p.Funcs {
		if f.Export != "" {
			id := int32(len(l.symbols))
			l.own[f.Symbol], l.names[f.Export] = id, id
			add(f, f.Export)
			l.symbols[id].global = true
		}
	}
	for _, f := range p.Funcs {
		if f.Export != "" {
			continue
		}
		if f.Extern == "" {
			l.own[f.Symbol] = int32(len(l.symbols))
			add(f, f.Symbol)
			continue
		}
		if f.Module != "" && !l.unit {
			l.ids[f] = l.imported(f.Module, f.Extern)
			continue
		}
		if l.darwin && !l.unit {
			l.ids[f] = l.imported("libSystem.B.dylib", f.Extern)
			continue
		}
		// Two packages may declare the same function.
		if id, known := l.names[f.Extern]; known {
			l.ids[f] = id
			continue
		}
		l.names[f.Extern] = int32(len(l.symbols))
		add(f, f.Extern)
	}
	for _, g := range p.Globals {
		if g.Extern != "" {
			add(g, g.Extern)
		} else {
			add(g, g.Symbol)
		}
		for i, names := range [][]string{g.Names, g.EndNames} {
			for _, name := range names {
				l.aliases = append(l.aliases, alias{id: int32(len(l.symbols)), global: g, end: i == 1})
				l.symbols = append(l.symbols, symbol{name: name, global: true})
			}
		}
	}
	for _, d := range p.Data {
		add(d, d.Symbol)
	}
}

// define says where the code of a function is.
func (l *linker) define(x any, start, end int) {
	s := &l.symbols[l.ids[x]]
	s.section, s.offset, s.size, s.defined = obj.Text, uint64(start), uint64(end-start), true
}

// place puts the bytes of something into a section, at a multiple of align.
func (l *linker) place(x any, section obj.Section, align uint64, data []byte) {
	s := &l.symbols[l.ids[x]]
	s.section, s.size, s.defined = section, uint64(len(data)), true
	l.aligns[section] = max(l.aligns[section], align)
	dst := &l.img.ROData
	if section == obj.Data {
		dst = &l.img.Data
	}
	for uint64(len(*dst))%align != 0 {
		*dst = append(*dst, 0)
	}
	s.offset = uint64(len(*dst))
	*dst = append(*dst, data...)
}

// sectionOf returns the section of the image that a section of an object goes
// to. One with a name of its own is code, or data that the program may write.
func sectionOf(s asm.Section) obj.Section {
	switch {
	case s.Name == obj.ROData.String():
		return obj.ROData
	case obj.IsBSS(s.Name):
		return obj.BSS
	case s.Code || s.Name == obj.Text.String():
		return obj.Text
	}
	return obj.Data
}

// frontSections puts the sections of the object that belong in front of all
// code there, and its notes in front of the data that nothing writes: a note
// is a multiple of 4 bytes, and the notes follow each other without a gap.
func (l *linker) frontSections(o *asm.Object) {
	for i, s := range o.Sections {
		section, dst, align := obj.Text, &l.img.Text, uint64(max(s.Align, codeAlign))
		switch {
		case obj.IsNote(s.Name):
			section, dst, align = obj.ROData, &l.img.ROData, 4
		case !strings.HasPrefix(s.Name, bootPrefix):
			continue
		}
		l.aligns[section] = max(l.aligns[section], align)
		for uint64(len(*dst))%align != 0 {
			*dst = append(*dst, 0)
		}
		if l.front == nil {
			l.front = map[sectionKey]place{}
		}
		l.front[sectionKey{o, i}] = place{section, uint64(len(*dst))}
		*dst = append(*dst, s.Data...)
		if section == obj.ROData {
			l.img.Notes = uint64(len(*dst))
		}
	}
}

// object joins the sections of an object to those of the image. One of the
// runtime finds the functions of the program by their symbols.
func (l *linker) object(o *asm.Object, runtime bool) error {
	starts := make([]place, len(o.Sections))
	for i, s := range o.Sections {
		if at, done := l.front[sectionKey{o, i}]; done {
			starts[i] = at
			continue
		}
		section, align := sectionOf(s), uint64(max(s.Align, codeAlign))
		l.aligns[section] = max(l.aligns[section], align)
		if section == obj.BSS {
			l.img.BSS = (l.img.BSS + align - 1) / align * align
			starts[i] = place{section, l.img.BSS}
			l.img.BSS += s.Size
			continue
		}
		dst := [...]*[]byte{obj.Text: &l.img.Text, obj.ROData: &l.img.ROData, obj.Data: &l.img.Data}[section]
		for uint64(len(*dst))%align != 0 {
			*dst = append(*dst, 0)
		}
		starts[i] = place{section, uint64(len(*dst))}
		*dst = append(*dst, s.Data...)
	}
	ids := make([]int32, len(o.Symbols))
	for i, s := range o.Symbols {
		if s.Section == asm.Undefined {
			id, own := l.own[s.Name]
			if !own || !runtime {
				id = l.named(s.Name)
			}
			ids[i] = id
			continue
		}
		at := starts[s.Section]
		sym := symbol{name: s.Name, section: at.section, offset: at.offset + s.Offset, size: s.Size, defined: true, global: s.Global}
		if s.Global {
			ids[i] = l.named(s.Name)
			if l.symbols[ids[i]].defined {
				return errors.New(TagSymbolDefinedTwice, "two assembly files define the same symbol", "symbol", s.Name)
			}
			l.symbols[ids[i]] = sym
		} else {
			ids[i] = int32(len(l.symbols))
			l.symbols = append(l.symbols, sym)
		}
	}
	for _, r := range o.Relocs {
		at := starts[r.Section]
		l.fixups[at.section] = append(l.fixups[at.section], fixup{at.offset + r.Offset, fix.Fixup{
			Kind: r.Kind, Branch: r.Branch, Sym: ids[r.Symbol], Addend: r.Addend,
		}})
	}
	return nil
}

// named returns the number of a symbol that an object names.
func (l *linker) named(name string) int32 {
	id, ok := l.names[name]
	if !ok {
		id = int32(len(l.symbols))
		l.names[name] = id
		l.symbols = append(l.symbols, symbol{name: name})
	}
	return id
}

// global gives a variable of the program its place: with its start value, or
// in the memory that starts as zero.
func (l *linker) global(g *lower.Global) error {
	if g.Extern != "" && l.unit {
		return nil // the glue file of the package has it
	}
	if g.Extern != "" {
		return errors.New(TagNativeNotYet, "the native backend cannot build this program yet", "construct", "a constant of a C header", "name", g.Extern)
	}
	size, align := uint64(lower.Sizeof(g.Type)), uint64(max(lower.Alignof(g.Type), 1))
	if g.Init == nil && !g.ReadOnly {
		l.aligns[obj.BSS] = max(l.aligns[obj.BSS], align)
		l.img.BSS = (l.img.BSS + align - 1) / align * align
		s := &l.symbols[l.ids[g]]
		s.section, s.offset, s.size, s.defined = obj.BSS, l.img.BSS, size, true
		l.img.BSS += size
		return nil
	}
	section, data := obj.Data, &l.img.Data
	if g.ReadOnly {
		section, data = obj.ROData, &l.img.ROData
	}
	l.place(g, section, align, make([]byte, size))
	l.static(section, *data, l.symbols[l.ids[g]].offset, g.Type, g.Init)
	return nil
}

// static writes a start value of the type t into data, at the offset given.
func (l *linker) static(section obj.Section, data []byte, at uint64, t lower.Type, v lower.Static) {
	address := func(x any) {
		l.fixups[section] = append(l.fixups[section], fixup{at, fix.Fixup{Kind: fix.Abs64, Sym: l.ids[x]}})
	}
	switch v := v.(type) {
	case *lower.Const:
		bits := v.Bits
		if f, ok := v.Typ.(*lower.Float); ok {
			bits = math.Float64bits(v.Float)
			if f.Bits == 32 {
				bits = uint64(math.Float32bits(float32(v.Float)))
			}
		}
		for i := range uint64(lower.Sizeof(v.Typ)) {
			data[at+i] = byte(bits >> (8 * i))
		}
	case *lower.DataAddr:
		address(v.Data)
	case *lower.FuncAddr:
		address(v.Fn)
	case *lower.GlobalAddr:
		address(v.Global)
	case *lower.StaticList:
		for i, e := range v.Elems {
			if e == nil {
				continue
			}
			switch t := t.(type) {
			case *lower.Struct:
				l.static(section, data, at+uint64(lower.Offsetof(t, i)), t.Fields[i].Type, e)
			case *lower.Array:
				l.static(section, data, at+uint64(i)*uint64(lower.Sizeof(t.Elem)), t.Elem, e)
			case *lower.Vec:
				l.static(section, data, at+uint64(i)*uint64(lower.Sizeof(t.Elem)), t.Elem, e)
			}
		}
	}
}

// resolve gives the image its symbols and its entry, and writes the addresses
// and distances that were left open: from here on the sections do not change
// their size.
func (l *linker) resolve(entry string, exe obj.ExeOptions) error {
	l.img.Align = l.aligns[obj.BSS]
	layout := obj.LayoutOf(l.img, exe)
	found := false
	for _, s := range l.symbols {
		if !s.defined {
			continue
		}
		l.img.Symbols = append(l.img.Symbols, obj.Symbol{Name: s.name, Section: s.section, Offset: s.offset, Size: s.size})
		if s.name == entry && s.section == obj.Text {
			l.img.Entry, found = s.offset, true
		}
	}
	if !found {
		return errors.New(TagUndefinedSymbol, "nothing defines a symbol that the program needs", "symbol", entry)
	}
	for section, data := range [...][]byte{obj.Text: l.img.Text, obj.ROData: l.img.ROData, obj.Data: l.img.Data} {
		for _, f := range l.fixups[section] {
			s := l.symbols[f.Sym]
			if !s.defined {
				return errors.New(TagUndefinedSymbol, "nothing defines a symbol that the program needs", "symbol", s.name)
			}
			if exe.Darwin && f.Kind == fix.Abs64 {
				l.img.Rebases = append(l.img.Rebases, obj.Address{Section: obj.Section(section), Offset: f.at + uint64(f.Offset)})
			}
			place := layout.Addr(obj.Section(section), f.at+uint64(f.Offset))
			if !f.Apply(data[f.at:], place, layout.Addr(s.section, s.offset)) {
				if f.Kind == fix.Abs32 && l.windows {
					return errors.New(TagAddressTooLarge, "an address of a program for Windows has 64 bits, and the program wants one in 32", "symbol", s.name)
				}
				limit := "2 GB"
				if f.Kind == fix.Call26 || f.Kind == fix.Jump26 {
					limit = "128 MB for arm64"
				}
				return errors.New(TagImageTooLarge, "a program cannot be larger than "+limit, "symbol", s.name)
			}
		}
	}
	for _, i := range l.imports {
		if i.at == 0 {
			continue
		}
		if exe.Darwin {
			// adrp x16, page; ldr x16, [x16, offset]; br x16.
			slot := layout.MacImport(i.number)
			page := fix.Fixup{Kind: fix.Page21}
			if !page.Apply(l.img.Text[i.at:], layout.Addr(obj.Text, i.at), slot) {
				return errors.New(TagImageTooLarge, "an import address is out of reach of arm64", "symbol", i.name)
			}
			binary.LittleEndian.PutUint32(l.img.Text[i.at+4:], 0xf9400210|uint32((slot&4095)/8)<<10)
			continue
		}
		word := fix.Fixup{Kind: fix.Rel32, Addend: -4}
		if at := i.at + 2; !word.Apply(l.img.Text[at:], layout.Addr(obj.Text, at), layout.Import(l.img, i.library, i.number)) {
			return errors.New(TagImageTooLarge, "a program cannot be larger than 2 GB", "symbol", i.name)
		}
	}
	return nil
}

const (
	// TagNativeNotYet is the tag of the error of a program that the native
	// backend cannot build yet.
	TagNativeNotYet = walk.TagNativeNotYet
	// TagUndefinedSymbol is the tag of the error of a program that refers
	// to a function or a variable that nothing defines.
	TagUndefinedSymbol = "UndefinedSymbol"
	// TagSymbolDefinedTwice is the tag of the error of a program with two
	// assembly files that define the same name with .global.
	TagSymbolDefinedTwice = "SymbolDefinedTwice"
	// TagImageTooLarge is the tag of the error of a program whose parts lie
	// too far from each other for a reference of 32 bits.
	TagImageTooLarge = "ImageTooLarge"
	// TagAddressTooLarge is the tag of the error of a program for Windows whose
	// assembly has the address of something in 32 bits: it lies above them.
	TagAddressTooLarge = "AddressTooLarge"
)
