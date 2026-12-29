package obj

import (
	"io"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// A Section names one of the parts that a program in memory has.
type Section uint8

// The sections.
const (
	Text   Section = iota // machine code
	ROData                // data that nothing writes
	Data                  // data that starts with a value
	BSS                   // data that starts as zero: it has no bytes in the file
)

var sectionNames = [...]string{Text: ".text", ROData: ".rodata", Data: ".data", BSS: ".bss"}

// String returns the name of the section in an ELF file.
func (s Section) String() string {
	if int(s) < len(sectionNames) {
		return sectionNames[s]
	}
	return "Section?"
}

// A Symbol is a name for a place of a section: a function or a variable.
// Programs that read the executable, such as a debugger, show it.
type Symbol struct {
	Name    string
	Section Section
	Offset  uint64 // from the start of the section
	Size    uint64
}

// An Image is a program in memory, before it has addresses.
type Image struct {
	Machine Machine
	Text    []byte
	ROData  []byte
	Data    []byte
	BSS     uint64 // the size of the section that starts as zero
	Align   uint64 // what the address of that section is a multiple of, when it needs more than 64: up to PageSize
	Notes   uint64 // how many bytes at the start of ROData are notes of ELF, which a loader looks for
	Entry   uint64 // where the program starts: an offset into Text
	Symbols []Symbol
	Debug   *dwarf.Program // what a debugger is told of the code (SPEC §25.5); or nil for none

	Imports []Import  // libraries of Windows or libSystem on macOS
	Rebases []Address // pointers for the macOS loader to adjust when the image moves
}

// DefaultBase is the address of the first byte of an executable when the
// options name none.
const DefaultBase = 0x400000

// ExeOptions are the choices that WriteExecutable leaves to its caller.
type ExeOptions struct {
	Base uint64 // the address of the first byte of the file, a multiple of PageSize; 0 is DefaultBase, and WindowsBase for Windows

	Darwin  bool   // Mach-O executable for Apple arm64
	MinOS   uint32 // deployment version in Mach-O format, zero for the oldest supported
	Windows bool   // the executable is one for Windows (WritePE)
	Stack   uint64 // for Windows: how much of the address space the stack of each thread gets
}

// PageSize is the size of a page of memory: a segment starts on one. It is that
// of the smallest page that a processor can have; see Machine.page.
const PageSize = 4096

// A Layout says where everything of an image will be in memory. Each
// section is in a segment of its own pages, but for .data and .bss, which
// share one.
type Layout struct {
	base uint64
	// The start of each section, from the base, and its place in the file. On
	// x86-64 the two are the same up to the end of .data; elsewhere they lie
	// equally far behind the start of a page (elfarm64.go).
	start [4]uint64
	file  [4]uint64
	size  [4]uint64
	// Start of the import address table on Windows or macOS, from the base.
	imports uint64
}

// LayoutOf returns the layout of the image. It depends on the sizes of the
// sections alone, so a backend asks for it when it knows them, and puts the
// addresses into the bytes before it writes the executable.
func LayoutOf(img *Image, opts ExeOptions) Layout {
	l := Layout{base: opts.Base}
	l.size = [4]uint64{uint64(len(img.Text)), uint64(len(img.ROData)), uint64(len(img.Data)), img.BSS}
	if opts.Darwin {
		l.forMac(img)
		return l
	}
	if opts.Windows {
		l.forWindows()
		return l
	}
	if l.base == 0 {
		l.base = DefaultBase
	}
	if img.Machine == ARM64 {
		l.forARM64()
	} else {
		l.start[Text] = PageSize // the headers have the first page
		l.start[ROData] = pages(l.start[Text] + l.size[Text])
		l.start[Data] = pages(l.start[ROData] + l.size[ROData])
		l.file = l.start
	}
	// A variable of .bss may need the alignment of a vector, and a table of
	// the processor that of a page.
	l.start[BSS] = roundUp(l.start[Data]+l.size[Data], max(img.Align, 64))
	l.file[BSS] = l.file[Data] + l.size[Data]
	return l
}

// Addr returns the address that a place of a section has in memory.
func (l Layout) Addr(s Section, offset uint64) uint64 {
	return l.base + l.start[s] + offset
}

func pages(n uint64) uint64 { return roundUp(n, PageSize) }

func roundUp(n, to uint64) uint64 { return (n + to - 1) / to * to }

// WriteExecutable writes a Mach-O executable on macOS or a static executable of Linux on
// its processor (SPEC §16.4): an ELF file with a segment for the code, one for the
// data that nothing writes and one for the rest, one more that points at the
// notes when there are some, the names of the symbols for a debugger, and what
// else it reads when the image has it (Image.Debug). References between the sections were resolved by
// the caller, with the addresses of LayoutOf.
//
// It fails with the tag ExeWriteFailed when w does.
func WriteExecutable(w io.Writer, img *Image, opts ExeOptions) error {
	if opts.Darwin {
		return writeMac(w, img, opts)
	}
	l := LayoutOf(img, opts)
	var f fileWriter
	var debug []dwarf.Section
	if img.Debug != nil {
		debug = dwarf.Write(img.Debug)
	}

	// The headers.
	page := img.Machine.page()
	segments := uint16(4)
	if img.Notes > 0 {
		segments++
	}
	f.ehdr(header{
		kind:    etExec,
		machine: img.Machine,
		entry:   l.Addr(Text, img.Entry),
		phnum:   segments,
		shnum:   uint16(8 + len(debug)),
		shstrnd: uint16(7 + len(debug)),
	}) // setShoff has the place of the section headers
	f.phdr(segment{kind: ptLoad, flags: pfR | pfX, offset: l.file[Text], addr: l.Addr(Text, 0), file: l.size[Text], mem: l.size[Text], align: page})
	f.phdr(segment{kind: ptLoad, flags: pfR, offset: l.file[ROData], addr: l.Addr(ROData, 0), file: l.size[ROData], mem: l.size[ROData], align: page})
	f.phdr(segment{kind: ptLoad, flags: pfR | pfW, offset: l.file[Data], addr: l.Addr(Data, 0), file: l.size[Data], mem: l.start[BSS] + l.size[BSS] - l.start[Data], align: page})
	f.phdr(segment{kind: ptGNUStack, flags: pfR | pfW, align: 16})
	if img.Notes > 0 {
		f.phdr(segment{kind: ptNote, flags: pfR, offset: l.file[ROData], addr: l.Addr(ROData, 0), file: img.Notes, mem: img.Notes, align: 4})
	}

	// The sections that are loaded.
	f.padTo(l.file[Text])
	f.bytes(img.Text)
	f.padTo(l.file[ROData])
	f.bytes(img.ROData)
	f.padTo(l.file[Data])
	f.bytes(img.Data)

	// The names, for people.
	f.align(8)
	symtab := f.len()
	var names strtab
	names.add("")
	f.sym(symbol{})
	for _, s := range img.Symbols {
		kind := uint8(sttObject)
		if s.Section == Text {
			kind = sttFunc
		}
		f.sym(symbol{
			name: names.add(s.Name), info: stbGlobal<<4 | kind, section: uint16(s.Section) + 1,
			value: l.Addr(s.Section, s.Offset), size: s.Size,
		})
	}
	symtabSize := f.len() - symtab
	strtabStart := f.len()
	f.bytes(names.data)

	// What a debugger reads: sections that are not loaded, and so have no
	// address. A place that holds an address of the code has it now.
	text := l.Addr(Text, 0)
	debugAt := make([]uint64, len(debug))
	for i, s := range debug {
		debugAt[i] = f.len()
		f.bytes(s.Resolve(text))
	}
	shstrtab := f.len()
	var heads strtab
	heads.add("")

	// The section headers: their names come first in the file.
	var list []section
	list = append(list, section{})
	for s, flags := range []uint64{Text: shfAlloc | shfExecInstr, ROData: shfAlloc, Data: shfAlloc | shfWrite, BSS: shfAlloc | shfWrite} {
		sec := Section(s)
		kind, align := uint32(shtProgBits), uint64(64)
		if sec == BSS {
			kind = shtNoBits
		}
		list = append(list, section{name: heads.add(sec.String()), kind: kind, flags: flags, addr: l.Addr(sec, 0), offset: l.file[sec], size: l.size[sec], align: align})
	}
	list = append(list,
		// info is the index of the first symbol that is not local.
		section{name: heads.add(".symtab"), kind: shtSymtab, offset: symtab, size: symtabSize, link: 6, info: 1, align: 8, entry: symSize},
		section{name: heads.add(".strtab"), kind: shtStrtab, offset: strtabStart, size: uint64(len(names.data)), align: 1},
	)
	for i, s := range debug {
		list = append(list, section{name: heads.add(s.Name), kind: shtProgBits, offset: debugAt[i], size: uint64(len(s.Data)), align: 1})
	}
	list = append(list, section{name: heads.add(".shstrtab"), kind: shtStrtab, offset: shstrtab, align: 1})
	list[len(list)-1].size = uint64(len(heads.data)) // its own name is among them
	f.bytes(heads.data)
	f.align(8)
	f.setShoff(f.len())
	for _, s := range list {
		f.shdr(s)
	}

	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagExeWriteFailed, err)
	}
	return nil
}

// IsNote reports whether a section with the name given holds notes of ELF, as
// the section .note.pvh does, which says where a virtual machine enters a
// kernel.
func IsNote(name string) bool { return strings.HasPrefix(name, ".note.") }

// IsBSS reports whether a section with the name given starts as zero and has no
// bytes in a file: .bss, and the parts of it, as .bss.stack.
func IsBSS(name string) bool {
	return name == BSS.String() || strings.HasPrefix(name, BSS.String()+".")
}

// TagExeWriteFailed is the tag of the error of an executable that cannot be
// written.
const TagExeWriteFailed = "ExeWriteFailed"
