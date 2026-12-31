package dwarf

import (
	"cmp"
	"encoding/binary"
	"slices"
)

// A Program is everything that a debugger is told of a native program.
type Program struct {
	// Darwin asks for a compilation directory in the unit. Apple's linker
	// needs one to record the mapping from the object to the executable.
	Darwin bool
	// Producer is what wrote the program, as the unit says it.
	Producer string
	// Name is the name of the unit: the file of the package main that starts
	// the program, or "" for none.
	Name string
	// Files are the names of the files of the source that Lines and Funcs
	// refer to, by their positions. The same names, wherever the compiler
	// ran (SPEC §22.12).
	Files []string
	// Funcs are the functions that have code, in any order.
	Funcs []Func
	// Starts are the pieces of code, as offsets into the section .text, where a stack
	// begins: they have no caller, and the table of frames says so. A debugger for arm64
	// and RISC-V looks for one otherwise, since the register for its address is there in any case.
	Starts [][2]uint64
	// ARM64 says that the program is for arm64, and not for x86-64.
	ARM64 bool
	// RISCV64 says that it is for RISC-V.
	RISCV64 bool
}

// A Func is one function of the program.
type Func struct {
	Name string // as people write it: "main.add"
	// File and Line are where its name stands: File is a position in
	// Program.Files, or -1 for a function that the compiler wrote and that has
	// no place in the source.
	File int
	Line int
	// Low and High are the first byte of its code and the one behind its last,
	// as offsets into the section .text.
	Low, High uint64
	// Lines are the places where a statement starts, by offset, with the
	// first one at Low. A function without lines has none.
	Lines []Line
	// Frame says how the frame of the caller is found from an address of the
	// function, by offset; the first entry is at Low.
	Frame []FrameChange
	// Above is how far the address of the frame lies above the register of the
	// frame, and Size how far above the stack pointer behind the prologue. They are
	// numbers of arm64, where a function saves its registers at the lower end of its
	// frame; on x86-64 the first is always 16, and nothing needs the second. On RISC-V
	// the first is 0, and the second what the first instruction takes, which is all that
	// is there when the registers are stored.
	Above, Size int64
	// Vars are its parameters and the variables that the source declared in
	// it, in the order of the source.
	Vars []Var
}

// A Line is the place in the source of the instruction at an offset, and of
// the ones behind it up to the next Line.
type Line struct {
	Off  uint64 // an offset into the section .text
	File int    // a position in Program.Files
	Line int    // from 1
	// BodyStart marks the instruction where the prologue of the function ends
	// and its first statement starts: where a debugger stops when it is asked
	// to stop in the function.
	BodyStart bool
	// Cold marks the code of a check that fails, which stands behind the
	// function: no statement starts there, so a debugger does not put a
	// breakpoint on its line there (the row is not a statement, DWARF's
	// is_stmt), but names the line in a backtrace.
	Cold bool
}

// A FrameRule says where the frame of the caller is while a function runs, for
// a function that has the frame of the native backend (SPEC §16.4): rbp is
// pushed first and then holds the address of the pushed copy. A frame that is
// wide (aligned to 32 bytes) keeps the old rsp in the word below rbp.
//
// On arm64 a function moves sp down by its whole frame, stores x29 and x30, which has
// the address that it returns to, and lets x29 point to them; a large frame has what
// sp was in the word behind the two.
//
// On RISC-V it moves sp down by 16 bytes, stores s0 and ra, which has the address that it
// returns to, lets s0 point to where sp was, and then makes the rest of its room; a large
// frame has what sp was in the word below the two.
type FrameRule uint8

// The rules.
const (
	// RuleEntry holds from the first instruction of the function, and again
	// when the frame is gone and only the return address stands on the stack:
	// the address that the function returns to is at rsp, and rbp is the one
	// of the caller. On arm64 x29, x30 and sp are what they were in the caller, and
	// so are s0, ra and sp on RISC-V.
	RuleEntry FrameRule = iota
	// RulePushed is the rule behind the instruction that pushed rbp: the
	// caller's rbp is at rsp, the return address behind it. On arm64 the two are
	// stored, and x29 is still the caller's; so it is on RISC-V with s0.
	RulePushed
	// RuleFramed is the rule of the body of the function: rbp holds the address
	// of the copy of the caller's rbp that stands below the return address.
	RuleFramed
	// RuleSaved holds between the instructions of the prologue of a wide frame
	// in which rsp is already the new one: r11 holds what rsp was behind the
	// push. On arm64 x17 holds what sp was in the caller, whose x29 and x30 are there;
	// on RISC-V it is t3, also in the epilogue of every function.
	RuleSaved
	// RuleWide is the rule of the body of a wide frame: the word below rbp has
	// what rsp was behind the push.
	RuleWide
	// RuleMoved is one of arm64 and RISC-V: sp is moved, and the register of the frame
	// and the one of the address to return to are still, or again, those of the caller.
	RuleMoved
)

// A FrameChange is the rule that holds from an offset on.
type FrameChange struct {
	Off  uint64
	Rule FrameRule
}

// A RelocTarget says what a Reloc adds to its place.
type RelocTarget uint8

// The targets.
const (
	// ToText is the address of the section .text: the place has an offset into
	// it, and gets its address in memory.
	ToText RelocTarget = iota
	// ToSection is the start of the section that Reloc.Section names, which
	// has no address of its own, so the place has what it needs: an offset
	// into that section, and it is the same in an executable.
	ToSection
)

// A Reloc is a place in the data of a Section that holds a number of 4 or 8
// bytes that depends on where the sections will be. The bytes of the place
// have the value that it has when the sections start at 0.
type Reloc struct {
	Offset  uint64
	Size    uint8
	Target  RelocTarget
	Section string // for ToSection
}

// A Section is a section of the file that the debuggers read.
type Section struct {
	Name   string
	Data   []byte
	Relocs []Reloc
}

// The names of the sections.
const (
	AbbrevSection = ".debug_abbrev"
	InfoSection   = ".debug_info"
	LineSection   = ".debug_line"
	FrameSection  = ".debug_frame"
)

// Write returns the sections of the program, in a fixed order: the same
// program gives the same bytes. A program without functions has none.
func Write(p *Program) []Section {
	if len(p.Funcs) == 0 {
		return nil
	}
	funcs := slices.Clone(p.Funcs)
	slices.SortStableFunc(funcs, func(a, b Func) int { return cmp.Compare(a.Low, b.Low) })
	files := newFiles(p, funcs)
	types := collectTypes(funcs)
	hasUnion := slices.ContainsFunc(types, func(t *Type) bool { return t.Kind == TypeUnion })
	info := writeInfo(p, funcs, files, types)
	line := writeLines(funcs, files)
	frame := writeFrames(p, funcs)
	return []Section{
		{Name: AbbrevSection, Data: writeAbbrev(p.Darwin, hasUnion)},
		info,
		line,
		frame,
	}
}

// A fileTable numbers the files of a program the way the line table does.
type fileTable struct {
	names []string // entry 0 is the file of the unit
	index map[int]int
}

// newFiles makes the table of the files that the functions use. Entry 0 is the
// file of the unit, as DWARF 5 has it; the files of the program follow, those
// that something refers to, in the order of the program.
func newFiles(p *Program, funcs []Func) *fileTable {
	t := &fileTable{index: map[int]int{}}
	main := p.Name
	if main == "" && len(p.Files) > 0 {
		main = p.Files[0]
	}
	t.names = append(t.names, main)
	used := map[int]bool{}
	for _, f := range funcs {
		used[f.File] = true
		for _, l := range f.Lines {
			used[l.File] = true
		}
	}
	for i, name := range p.Files {
		// What the index does not have is entry 0, the file of the unit.
		if used[i] && name != main {
			t.index[i] = len(t.names)
			t.names = append(t.names, name)
		}
	}
	return t
}

// Resolve returns the bytes of the section as they are in an executable, in
// which the section .text starts at the address text: the address is added at
// each place that depends on it. The places that name another section stay as
// they are, because a section of an executable that is not loaded has its
// offsets from its own start.
func (s Section) Resolve(text uint64) []byte {
	data := slices.Clone(s.Data)
	for _, r := range s.Relocs {
		if r.Target != ToText {
			continue
		}
		// An address has 8 bytes: Write makes no other Reloc of this kind.
		at := data[r.Offset:]
		binary.LittleEndian.PutUint64(at, binary.LittleEndian.Uint64(at)+text)
	}
	return data
}
