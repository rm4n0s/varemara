package native

import (
	"cmp"
	stdelf "debug/elf"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
)

// startName is the name of the first code of a program with an operating system.
// It is assembly and calls the function of the line `start`.
const startName = "_start"

// headerSizes are the sizes of the head of a file of the format, of an entry of
// its table of segments, and of one of its table of sections.
const (
	headerSize  = 64
	segmentSize = 56
	sectionSize = 64
)

// A whole looks at what a file has besides the bytes of its functions and its
// tables.
type wholeFile struct {
	low      *lowered.Program
	img      *Image
	names    map[string]bool // of the lowered form
	taken    []string        // names of the file that the lowered form does not have, and values of C
	problems []string
}

func (w *wholeFile) say(format string, args ...any) {
	w.problems = append(w.problems, fmt.Sprintf(format, args...))
}

// checkFile compares the file as a whole with the lowered form: every name and
// every byte is accounted for, and what is loaded can be used as it should. It
// returns how many entries there are and how many of them are right.
func checkFile(low *lowered.Program, img *Image, o Options) (w *wholeFile, entries, right int) {
	w = &wholeFile{low: low, img: img, names: map[string]bool{}}
	for _, f := range low.Functions {
		w.names[meaning.Symbol(f)] = true
	}
	for _, d := range low.Data {
		w.names[d.Name] = true
	}
	for _, g := range low.Globals {
		if g.Extern == "" {
			w.names[g.Name] = true
			for _, name := range slices.Concat(g.Names, g.EndNames) {
				w.names[name] = true
			}
		} else {
			w.names[g.Extern] = true
			w.taken = append(w.taken, g.Extern) // a value of C
		}
	}
	w.symbols()
	w.sections()
	w.functions()
	w.moreNames()
	if !img.File.Object {
		w.segments(o.Base)
		w.unused()
	}
	entries, right = w.entry(o.Entry)
	return w, entries, right
}

// symbols looks at the names of the file. Each has one meaning. One that the
// lowered form does not have belongs to an assembly file, or is a function that
// one calls.
func (w *wholeFile) symbols() {
	seen := map[string]bool{}
	for _, s := range w.img.File.Symbols {
		if s.Kind == stdelf.STT_FILE || s.Kind == stdelf.STT_SECTION || s.Name == "" {
			continue
		}
		if seen[s.Name] {
			w.say("the name %s stands for two things", s.Name)
		}
		seen[s.Name] = true
		if s.Defined && s.Section == nil {
			w.say("the name %s is a number and no address", s.Name)
		}
		if !w.names[s.Name] {
			w.taken = append(w.taken, s.Name)
		}
	}
}

// sections looks at the bytes of every section that is loaded: those of two
// names do not lie over each other, and those without a name do nothing.
func (w *wholeFile) sections() {
	inside := map[*elf.Section][]*elf.Symbol{}
	for _, s := range w.img.File.Symbols {
		if s.Section != nil && s.Kind != stdelf.STT_SECTION && s.Kind != stdelf.STT_FILE {
			inside[s.Section] = append(inside[s.Section], s)
		}
	}
	for _, sec := range w.img.File.Sections {
		if sec.Flags&stdelf.SHF_ALLOC == 0 {
			continue
		}
		w.kind(sec)
		list := inside[sec]
		slices.SortStableFunc(list, func(a, b *elf.Symbol) int {
			return cmp.Or(cmp.Compare(a.Value, b.Value), cmp.Compare(a.Size, b.Size))
		})
		at, last := uint64(0), ""
		for _, s := range list {
			from := s.Value - sec.Addr
			if s.Value < sec.Addr || from > sec.Size || s.Size > sec.Size-from {
				w.say("%s lies outside its section %s", s.Name, sec.Name)
				continue
			}
			if from < at {
				if s.Size > 0 {
					w.say("%s and %s lie over each other", last, s.Name)
				}
				continue
			}
			w.gap(sec, at, from)
			if s.Size > 0 {
				at, last = from+s.Size, s.Name
			}
		}
		w.gap(sec, at, sec.Size)
	}
}

// kind says that a section is one of those that the native backend writes, or
// one of an assembly file.
func (w *wholeFile) kind(s *elf.Section) {
	flags := s.Flags & (stdelf.SHF_WRITE | stdelf.SHF_EXECINSTR)
	want, known := map[string]stdelf.SectionFlag{
		".text":        stdelf.SHF_EXECINSTR,
		".rodata":      0,
		".data.rel.ro": stdelf.SHF_WRITE, // the linker takes the right to write away
		".data":        stdelf.SHF_WRITE,
		".bss":         stdelf.SHF_WRITE,
	}[s.Name]
	object := w.img.File.Object
	switch {
	case object && (strings.HasPrefix(s.Name, ".boot") || strings.HasPrefix(s.Name, ".note.")):
		return // of an assembly file
	case !known || !object && s.Name == ".data.rel.ro":
		w.say("the section %s is none that the backend writes", s.Name)
	case flags != want:
		w.say("the section %s may be used in another way than its name says", s.Name)
	case s.Flags&^(stdelf.SHF_ALLOC|stdelf.SHF_WRITE|stdelf.SHF_EXECINSTR) != 0:
		w.say("the section %s has flags that the backend does not write", s.Name)
	case s.Type != stdelf.SHT_PROGBITS && (s.Type != stdelf.SHT_NOBITS || s.Name != ".bss"):
		w.say("the section %s is of the type %s", s.Name, s.Type)
	}
}

// gap looks at bytes of a section that belong to no name: they are 0, or, among
// code, the instruction that stops the program, 0xcc.
func (w *wholeFile) gap(s *elf.Section, from, to uint64) {
	if from >= to || s.Bytes == nil {
		return
	}
	code := s.Flags&stdelf.SHF_EXECINSTR != 0
	note := w.note(s)
	for i := from; i < to; i++ {
		if b := s.Bytes[i]; b != 0 && (b != 0xcc || !code) && !note(i) {
			w.say("byte %d of the section %s belongs to no name and is %#02x", i, s.Name, s.Bytes[i])
			return
		}
	}
}

// note says of a section which of its bytes are a note for who loads the file.
func (w *wholeFile) note(s *elf.Section) func(at uint64) bool {
	if s.Type == stdelf.SHT_NOTE {
		return func(uint64) bool { return true }
	}
	return func(at uint64) bool {
		return slices.ContainsFunc(w.img.File.Segments, func(p elf.Segment) bool {
			return p.Type == stdelf.PT_NOTE && s.Addr+at >= p.Addr && s.Addr+at-p.Addr < p.Size
		})
	}
}

// functions looks at where the code lies: where it can be run, and, for a
// function that is called from outside, under a name that others can use.
func (w *wholeFile) functions() {
	for _, f := range w.low.Functions {
		s := w.img.File.Symbol(meaning.Symbol(f))
		if !f.HasBody || s == nil || s.Section == nil {
			continue // said where the code is compared
		}
		if s.Section.Flags&stdelf.SHF_EXECINSTR == 0 {
			w.say("the code of %s lies in the section %s", meaning.Symbol(f), s.Section.Name)
		}
		if f.Export != "" && !s.Global {
			w.say("the function %s is exported, and its name cannot be used from outside", f.Export)
		}
	}
}

// moreNames looks at the names that a variable has besides its own one: others
// can use them, and they stand for its address, or for the one behind it.
func (w *wholeFile) moreNames() {
	for _, g := range w.low.Globals {
		of := w.img.File.Symbol(g.Name)
		if of == nil || of.Section == nil {
			continue // said where the table is compared
		}
		look := func(names []string, at uint64) {
			for _, name := range names {
				switch s := w.img.File.Symbol(name); {
				case s == nil || s.Section != of.Section || s.Value != at:
					w.say("the name %s does not stand for the address %#x at %s", name, at, g.Name)
				case !s.Global:
					w.say("the name %s of %s cannot be used from outside", name, g.Name)
				}
			}
		}
		look(g.Names, of.Value)
		look(g.EndNames, of.Value+uint64(g.Type.Size()))
	}
}

// segments looks at what is loaded, and at what may be done with it. The
// file as a whole lies at the address base, when it is not 0.
func (w *wholeFile) segments(base uint64) {
	var loads []elf.Segment
	stack := false
	for _, p := range w.img.File.Segments {
		switch p.Type {
		case stdelf.PT_LOAD:
			loads = append(loads, p)
			if base != 0 && p.Addr-p.Offset != base {
				w.say("the file lies at %#x, and -base says %#x", p.Addr-p.Offset, base)
			}
			if p.Flags&stdelf.PF_W != 0 && p.Flags&stdelf.PF_X != 0 {
				w.say("the segment at %#x can be written to and run", p.Addr)
			}
			if p.FileSize > p.Size {
				w.say("the segment at %#x is shorter than its bytes", p.Addr)
			}
		case stdelf.PT_GNU_STACK:
			stack = true
			if p.Flags&stdelf.PF_X != 0 {
				w.say("the stack can be run")
			}
		case stdelf.PT_NOTE:
		default:
			w.say("the file has a segment of the type %s", p.Type)
		}
	}
	if !stack {
		w.say("the file does not say that the stack cannot be run")
	}
	for i, p := range loads {
		for _, q := range loads[:i] {
			if p.Addr < q.Addr+q.Size && q.Addr < p.Addr+p.Size {
				w.say("the segments at %#x and %#x lie over each other", q.Addr, p.Addr)
			}
		}
	}
	for _, s := range w.img.File.Sections {
		if s.Flags&stdelf.SHF_ALLOC == 0 || s.Size == 0 {
			continue
		}
		i := slices.IndexFunc(loads, func(p elf.Segment) bool { return s.Addr >= p.Addr && s.Addr-p.Addr < p.Size })
		if i < 0 {
			w.say("the section %s is not loaded", s.Name)
			continue
		}
		w.loaded(s, loads[i])
	}
}

// loaded compares a section with the segment that loads it.
func (w *wholeFile) loaded(s *elf.Section, p elf.Segment) {
	at := s.Addr - p.Addr
	allowed := stdelf.PF_R
	if s.Flags&stdelf.SHF_WRITE != 0 {
		allowed |= stdelf.PF_W
	}
	if s.Flags&stdelf.SHF_EXECINSTR != 0 {
		allowed |= stdelf.PF_X
	}
	switch {
	case p.Flags != allowed:
		w.say("the section %s can be %s where it is loaded, and should be one that can be %s", s.Name, rights(p.Flags), rights(allowed))
	case s.Size > p.Size-at:
		w.say("the end of the section %s is not loaded", s.Name)
	case s.Bytes == nil && at < p.FileSize:
		w.say("the section %s is not zero where it is loaded", s.Name)
	case s.Bytes != nil && (at > p.FileSize || s.Size > p.FileSize-at || p.Offset+at != s.Offset):
		w.say("the section %s is loaded from other bytes than its own", s.Name)
	}
}

// rights says what may be done with a segment.
func rights(f stdelf.ProgFlag) string {
	var list []string
	for _, r := range []struct {
		flag stdelf.ProgFlag
		text string
	}{{stdelf.PF_R, "read"}, {stdelf.PF_W, "written to"}, {stdelf.PF_X, "run"}} {
		if f&r.flag != 0 {
			list = append(list, r.text)
		}
	}
	return strings.Join(list, " and ")
}

// unused looks at the bytes of an executable that lie in no section and in no
// table of the format: they are 0.
func (w *wholeFile) unused() {
	raw := w.img.File.Raw
	type part struct{ from, to uint64 }
	number := func(at int) uint64 { return uint64(binary.LittleEndian.Uint16(raw[at:])) }
	parts := []part{{0, headerSize}}
	segments, sections := binary.LittleEndian.Uint64(raw[32:]), binary.LittleEndian.Uint64(raw[40:])
	parts = append(parts, part{segments, segments + number(56)*segmentSize}, part{sections, sections + number(60)*sectionSize})
	for _, s := range w.img.File.Sections {
		if s.Bytes != nil {
			parts = append(parts, part{s.Offset, s.Offset + s.Size})
		}
	}
	slices.SortFunc(parts, func(a, b part) int { return cmp.Compare(a.from, b.from) })
	at := uint64(0)
	for _, p := range append(parts, part{uint64(len(raw)), uint64(len(raw))}) {
		for ; at < p.from && at < uint64(len(raw)); at++ {
			if raw[at] != 0 {
				w.say("byte %d of the file belongs to no section and is %#02x", at, raw[at])
				return
			}
		}
		at = max(at, p.to)
	}
}

// entry looks at where the program starts.
func (w *wholeFile) entry(name string) (entries, right int) {
	start := w.low.Start
	before := len(w.problems)
	done := func() (int, int) {
		if len(w.problems) > before {
			return 1, 0
		}
		return 1, 1
	}
	if w.img.File.Object {
		if start == nil {
			return 0, 0 // it is entered through its exported functions
		}
		if s := w.img.File.Symbol(meaning.Symbol(start)); s == nil || !s.Global {
			w.say("the program starts in %s, and its name cannot be used from outside", start.Text)
		}
		return done()
	}
	switch {
	case name == "" && start == nil:
		w.say("the lowered form does not say where the program starts, and -entry was not given")
		return done()
	case name == "":
		name = startName
	}
	s := w.img.File.Symbol(name)
	if s == nil || s.Section == nil || s.Section.Flags&stdelf.SHF_EXECINSTR == 0 {
		w.say("the file has no code %s, where the program starts", name)
		return done()
	}
	if s.Value != w.img.File.Entry {
		w.say("the program starts at %#x, and %s lies at %#x", w.img.File.Entry, name, s.Value)
	}
	if start != nil && !w.calls(s, meaning.Symbol(start)) {
		w.say("%s does not call %s, where the program starts", name, start.Text)
	}
	return done()
}

// calls says whether code of an assembly file has a call or a jump that leads
// to the function. The code is searched and not decoded: assembly may have any
// instruction.
func (w *wholeFile) calls(s *elf.Symbol, function string) bool {
	code, ok := w.img.Bytes(s.Name)
	to, there := w.img.Address(function)
	if !ok || !there {
		return false
	}
	for i := 0; i+5 <= len(code); i++ {
		if code[i] != 0xe8 && code[i] != 0xe9 {
			continue
		}
		if s.Value+uint64(i)+5+uint64(int64(int32(binary.LittleEndian.Uint32(code[i+1:])))) == to {
			return true
		}
	}
	return false
}
