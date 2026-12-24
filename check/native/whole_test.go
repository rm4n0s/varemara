package native

import (
	stdelf "debug/elf"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

const wholeLow = `file 1 "x"
type Pair size 16 align 8 {
	a int8 at 0
	b int64 at 8
}
type Odd size 9 align 1 packed {
	a int8 at 0
	b int64 at 1
}
type Places size 16 align 8 {
	t *uint8 at 0
	f func() void at 8
}
data @text "abc"
global @fixed [2]*int32 readonly = list([2]*int32, &@number, _)
global @number int32 = -2:int32
global @half float32 = 0.5:float32
global @pair Pair = list(Pair, 5:int8, 6)
global @places Places = list(Places, data(@text), fn(@give))
global @big [3]int64
global @cErrno int32 extern "errno"
global @cover [2]int64 name "cover_start" name "cover_table" endname "cover_end"
func @main "main.main" () void {
	return
}
func @give "main.give" () void export "give" {
	return
}
func @puts "puts" (%p ptr) int32 extern "puts"
func @rt0 "runtime.rt0" () void {
	return
}
start @rt0
`

// The numbers of the sections and of the names in wholeELF, and its addresses.
const (
	textAt, rodataAt, dataAt, bssAt = 0x400200, 0x401300, 0x402400, 0x403000

	inText, inRodata, inData, inBss = 1, 2, 3, 4
)

const (
	numMain = iota + 1
	numGive
	numRt0
	numStart
	numText
	numFixed
	numNumber
	numHalf
	numPair
	numPlaces
	numBig
	numCover
	numCoverStart
	numCoverTable
	numCoverEnd
	numErrno
	numPuts
)

// wholeELF is the file of the program, as an executable or as an object file,
// whose sections lie at the address 0.
func wholeELF(kind stdelf.Type) *testbuild.ELF {
	m := testbuild.NewELF(kind)
	object := kind == stdelf.ET_REL
	at := func(addr uint64) uint64 {
		if object {
			return 0
		}
		return addr
	}
	words := func(list ...uint64) (b []byte) {
		for _, v := range list {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
		return b
	}
	bind := func(name string) stdelf.SymBind {
		if object && name != "give" && name != "rt0" && !strings.HasPrefix(name, "cover_") && name != "errno" && name != "puts" {
			return stdelf.STB_LOCAL
		}
		return stdelf.STB_GLOBAL
	}
	const alloc, write, run = stdelf.SHF_ALLOC, stdelf.SHF_WRITE, stdelf.SHF_EXECINSTR
	// main, give and rt0 have 8 bytes with 0xcc behind them, and _start calls rt0.
	code := []byte("\xc3\xc3\xc3\xcc\xcc\xcc\xcc\xcc\xc3\xc3\xc3\xcc\xcc\xcc\xcc\xcc\xc3\xc3\xc3\xcc\xcc\xcc\xcc\xcc\x90\xe8\xf2\xff\xff\xff\x0f\x0b")
	binary.LittleEndian.PutUint32(code[26:], uint32(0xfffffff2)) // from 30 to 16
	add := func(name string, kind stdelf.SectionType, flags stdelf.SectionFlag, addr, size uint64, content []byte) {
		m.Section(name, stdelf.Section64{Type: uint32(kind), Flags: uint64(flags), Addr: at(addr), Off: addr - 0x400000, Addralign: 16, Size: size}, content)
	}
	add(".text", stdelf.SHT_PROGBITS, alloc|run, textAt, 0, code)
	rodata := append([]byte("abc\x00\x00\x00\x00\x00"), words(dataAt, 0)...)
	data := append(words(0x3f000000fffffffe, 5, 6), words(rodataAt, textAt+8)...)
	if object {
		clear(rodata[8:])
		clear(data[24:])
	}
	add(".rodata", stdelf.SHT_PROGBITS, alloc, rodataAt, 0, rodata)
	add(".data", stdelf.SHT_PROGBITS, alloc|write, dataAt, 0, data)
	add(".bss", stdelf.SHT_NOBITS, alloc|write, bssAt, 48, nil)
	add(".symtab", stdelf.SHT_SYMTAB, 0, 0x403000, 0, nil)
	m.Sections[4].Addr, m.Sections[4].Link = 0, 6
	add(".strtab", stdelf.SHT_STRTAB, 0, 0x403000, 0, nil)
	m.Sections[5].Addr = 0
	symbol := func(name string, kind stdelf.SymType, section stdelf.SectionIndex, value, size uint64) {
		m.Symbol(name, bind(name), kind, section, value, size)
	}
	symbol("main", stdelf.STT_FUNC, inText, at(textAt), 3)
	symbol("give", stdelf.STT_FUNC, inText, at(textAt)+8, 3)
	symbol("rt0", stdelf.STT_FUNC, inText, at(textAt)+16, 3)
	symbol("_start", stdelf.STT_FUNC, inText, at(textAt)+24, 8)
	symbol("text", stdelf.STT_OBJECT, inRodata, at(rodataAt), 3)
	symbol("fixed", stdelf.STT_OBJECT, inRodata, at(rodataAt)+8, 16)
	symbol("number", stdelf.STT_OBJECT, inData, at(dataAt), 4)
	symbol("half", stdelf.STT_OBJECT, inData, at(dataAt)+4, 4)
	symbol("pair", stdelf.STT_OBJECT, inData, at(dataAt)+8, 16)
	symbol("places", stdelf.STT_OBJECT, inData, at(dataAt)+24, 16)
	symbol("big", stdelf.STT_OBJECT, inBss, at(bssAt), 24)
	symbol("cover", stdelf.STT_OBJECT, inBss, at(bssAt)+32, 16)
	symbol("cover_start", stdelf.STT_NOTYPE, inBss, at(bssAt)+32, 0)
	symbol("cover_table", stdelf.STT_NOTYPE, inBss, at(bssAt)+32, 0)
	symbol("cover_end", stdelf.STT_NOTYPE, inBss, at(bssAt)+48, 0)
	symbol("errno", stdelf.STT_NOTYPE, stdelf.SHN_UNDEF, 0, 0)
	symbol("puts", stdelf.STT_NOTYPE, stdelf.SHN_UNDEF, 0, 0)
	if object {
		m.Section(".rela.rodata", stdelf.Section64{Type: uint32(stdelf.SHT_RELA), Addralign: 8, Link: 5, Info: inRodata}, nil)
		m.Reloc(8, numNumber, stdelf.R_X86_64_64, 0)
		m.Section(".rela.data", stdelf.Section64{Type: uint32(stdelf.SHT_RELA), Addralign: 8, Link: 5, Info: inData}, nil)
		m.Reloc(24, numText, stdelf.R_X86_64_64, 0)
		m.Reloc(32, numGive, stdelf.R_X86_64_64, 0)
		return m
	}
	m.Head.Entry = textAt + 24
	load := func(flags stdelf.ProgFlag, addr, bytes, size uint64) stdelf.Prog64 {
		return stdelf.Prog64{Type: uint32(stdelf.PT_LOAD), Flags: uint32(flags), Off: addr - 0x400000, Vaddr: addr, Filesz: bytes, Memsz: size, Align: 0x1000}
	}
	m.Segments = []stdelf.Prog64{
		load(stdelf.PF_R|stdelf.PF_X, textAt, 32, 32),
		load(stdelf.PF_R, rodataAt, 24, 24),
		load(stdelf.PF_R|stdelf.PF_W, dataAt, 40, 0xc30),
		{Type: uint32(stdelf.PT_GNU_STACK), Flags: uint32(stdelf.PF_R | stdelf.PF_W)},
	}
	return m
}

// TestWhole changes one thing in a file that the test writes, and compares all that
// the validator says of the file and of its tables; the functions are compared by
// other tests.
// covers native: VR-1996
func TestWhole(t *testing.T) {
	const object, executable = stdelf.ET_REL, stdelf.ET_EXEC
	type file = testbuild.ELF
	none := [2]string{}
	segment := func(i int, change func(p *stdelf.Prog64)) func(m *file) {
		return func(m *file) { change(&m.Segments[i]) }
	}
	flags := func(i int, f stdelf.ProgFlag) func(m *file) {
		return segment(i, func(p *stdelf.Prog64) { p.Flags = uint32(f) })
	}
	section := func(i int, change func(s *stdelf.Section64)) func(m *file) {
		return func(m *file) { change(&m.Sections[i-1]) }
	}
	symbol := func(i int, change func(s *stdelf.Sym64)) func(m *file) {
		return func(m *file) { change(&m.Symbols[i]) }
	}
	const r, w, x = stdelf.PF_R, stdelf.PF_W, stdelf.PF_X
	const code, write = uint64(stdelf.SHF_EXECINSTR), uint64(stdelf.SHF_WRITE)
	put := func(section, at int, b ...byte) func(m *file) {
		return func(m *file) { copy(m.Contents[section-1][at:], b) }
	}
	for _, c := range []struct {
		name   string
		kind   stdelf.Type
		low    [2]string
		change func(m *file)
		o      Options
		want   string
	}{
		{"an executable", executable, none, nil, Options{}, "right"},
		{"an executable at its base", executable, none, nil, Options{Base: 0x400000}, "right"},
		{"an executable at another base", executable, none, nil, Options{Base: 0x500000}, "the file lies at 0x400000, and -base says 0x500000; the file lies at 0x400000, and -base says 0x500000; the file lies at 0x400000, and -base says 0x500000"},
		{"an object file", object, none, nil, Options{}, "right"},

		{"a string changed", executable, none, put(inRodata, 1, 'B'), Options{}, "text: byte 1 is 0x42, and in the lowered form 0x62"},
		{"the last byte of a number", executable, none, put(inData, 3, 0), Options{}, "number: byte 3 is 0x00, and in the lowered form 0xff"},
		{"a float", executable, none, put(inData, 7, 0), Options{}, "half: byte 3 is 0x00, and in the lowered form 0x3f"},
		{"a byte between two fields", executable, none, put(inData, 9, 1), Options{}, "pair: byte 1 is 0x01, and in the lowered form 0x00"},
		{"a second field", executable, none, put(inData, 16, 7), Options{}, "pair: byte 8 is 0x07, and in the lowered form 0x06"},
		{"an address in a table", executable, none, put(inRodata, 8, 4), Options{}, "fixed: byte 0 is 0x04, and in the lowered form 0x00"},
		{"an address for a nil", executable, none, put(inRodata, 16, 4), Options{}, "fixed: byte 8 is 0x04, and in the lowered form 0x00"},
		{"the address of a function", executable, none, put(inData, 32, 0), Options{}, "places: byte 8 is 0x00, and in the lowered form 0x08"},
		{"the address of a string", executable, none, put(inData, 24, 1), Options{}, "places: byte 0 is 0x01, and in the lowered form 0x00"},
		{"a number that is a byte longer in the file", executable, none, symbol(numHalf, func(s *stdelf.Sym64) { s.Size = 5 }), Options{}, "half: it has 5 bytes, and the lowered form 4; half and pair lie over each other; byte 16 of the section .data belongs to no name and is 0x06"},
		{"a table that is not there", executable, none, symbol(numBig, func(s *stdelf.Sym64) { s.Shndx = 0 }), Options{}, "big: the file has no such name"},
		{"a table in no section", executable, none, symbol(numBig, func(s *stdelf.Sym64) { s.Shndx = uint16(stdelf.SHN_ABS) }), Options{}, "big: the file has no such name; the name big is a number and no address"},
		{"a table without its name", executable, none, symbol(numBig, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "big: the file has no such name"},
		{"a table at an odd address", executable, none, symbol(numHalf, func(s *stdelf.Sym64) { s.Value++ }), Options{}, "half: it lies at 0x402405, which is no multiple of 4; half and pair lie over each other; byte 16 of the section .data belongs to no name and is 0x06"},
		{"a table at half of its alignment", executable, none, symbol(numBig, func(s *stdelf.Sym64) { s.Value += 4 }), Options{}, "big: it lies at 0x403004, which is no multiple of 8"},
		{"a string in a place to write to", executable, none, symbol(numText, func(s *stdelf.Sym64) { s.Shndx, s.Value = inBss, bssAt+25 }), Options{}, "text: nothing may write to it, and it lies in the section .bss; places: byte 0 is 0x00, and in the lowered form 0x19; byte 0 of the section .rodata belongs to no name and is 0x61"},
		{"zeros among the constants", executable, none, symbol(numCover, func(s *stdelf.Sym64) { s.Shndx, s.Value = inRodata, rodataAt+8 }), Options{}, "cover: the program may write to it, and it lies in the section .rodata; fixed and cover lie over each other; the name cover_start does not stand for the address 0x401308 at cover; the name cover_table does not stand for the address 0x401308 at cover; the name cover_end does not stand for the address 0x401318 at cover"},
		{"a table among the code", executable, none, symbol(numText, func(s *stdelf.Sym64) { s.Shndx, s.Value = inText, textAt+3 }), Options{}, "text: it lies in the section .text; places: byte 0 is 0x00, and in the lowered form 0x03; byte 0 of the section .rodata belongs to no name and is 0x61"},
		{"a table in a section that is not loaded", executable, none, symbol(numText, func(s *stdelf.Sym64) { s.Shndx, s.Value = 5, 0 }), Options{}, "text: it lies in the section .symtab; places: byte 1 is 0x13, and in the lowered form 0x00; byte 0 of the section .rodata belongs to no name and is 0x61"},
		{"a table behind the end of its zeros", executable, none, symbol(numCover, func(s *stdelf.Sym64) { s.Value += 8 }), Options{}, "cover: it lies behind the end of its section; cover lies outside its section .bss; the name cover_start does not stand for the address 0x403028 at cover; the name cover_table does not stand for the address 0x403028 at cover; the name cover_end does not stand for the address 0x403038 at cover"},
		{"zeros that end with their section", executable, [2]string{"global @big [3]int64", "global @big [6]int64"}, symbol(numBig, func(s *stdelf.Sym64) { s.Size = 48 }), Options{}, "big and cover lie over each other"},
		{"a table behind the end of its bytes", executable, none, symbol(numPlaces, func(s *stdelf.Sym64) { s.Value += 8 }), Options{}, "places: it lies behind the end of its section; places lies outside its section .data; byte 25 of the section .data belongs to no name and is 0x13"},
		{"an address of a name that is not there", executable, none, symbol(numGive, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "places: the file has no name give"},
		{"an address of a variable that is not there", executable, none, symbol(numNumber, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "fixed: the file has no name number; number: the file has no such name"},
		{"an address of a string that is not there", executable, none, symbol(numText, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "text: the file has no such name; places: the file has no name text"},
		{"the address of a variable of C", object, [2]string{"list([2]*int32, &@number", "list([2]*int32, &@cErrno"}, func(m *file) { m.Contents[6] = nil; m.Sections[6].Size = 0 }, Options{}, "fixed: byte 0 is 0x00, and in the lowered form 0xa0"},
		{"a constant in the section that the linker closes", object, none, func(m *file) { m.Names[1], m.Sections[1].Flags = ".data.rel.ro", m.Sections[1].Flags|write }, Options{}, "right"},
		{"a constant among the variables", object, none, func(m *file) { m.Names[1], m.Sections[1].Flags = ".data", m.Sections[1].Flags|write }, Options{}, "text: nothing may write to it, and it lies in the section .data; fixed: nothing may write to it, and it lies in the section .data"},
		{"a constant in the section for a linker, of an executable", executable, none, func(m *file) { m.Names[1], m.Sections[1].Flags = ".data.rel.ro", m.Sections[1].Flags|write }, Options{}, "text: nothing may write to it, and it lies in the section .data.rel.ro; fixed: nothing may write to it, and it lies in the section .data.rel.ro; the section .data.rel.ro is none that the backend writes; the section .data.rel.ro can be read where it is loaded, and should be one that can be read and written to"},

		{"one name for two things", executable, none, func(m *file) { m.Symbol("big", stdelf.STB_LOCAL, stdelf.STT_OBJECT, inBss, bssAt, 0) }, Options{}, "the name big stands for two things"},
		{"a name of a source file", executable, none, func(m *file) { m.Symbol("big", stdelf.STB_LOCAL, stdelf.STT_FILE, inBss, bssAt-1, 9) }, Options{}, "right"},
		{"a name of a section", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_SECTION, inBss, bssAt-1, 9) }, Options{}, "right"},
		{"another name", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inBss, bssAt, 0) }, Options{}, "1/1 entries, taken errno _start more"},
		{"a name that is a number", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, stdelf.SHN_ABS, 5, 0) }, Options{}, "1/1 entries, taken errno _start more; the name more is a number and no address"},
		{"a name in front of its section", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inBss, bssAt-1, 0) }, Options{}, "1/1 entries, taken errno _start more; more lies outside its section .bss"},
		{"a name at the end of its section", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+32, 0) }, Options{}, "1/1 entries, taken errno _start more"},
		{"a name behind the end of its section", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+33, 0) }, Options{}, "1/1 entries, taken errno _start more; more lies outside its section .text"},
		{"two names over each other", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+2, 2) }, Options{}, "1/1 entries, taken errno _start more; main and more lie over each other"},
		{"a name inside of another", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+2, 0) }, Options{}, "1/1 entries, taken errno _start more"},
		{"a byte inside of another", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+2, 1) }, Options{}, "1/1 entries, taken errno _start more; main and more lie over each other"},
		{"a name for nothing between two", executable, none, func(m *file) { m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+4, 0) }, Options{}, "1/1 entries, taken errno _start more"},
		{"bytes that a name covers", executable, none, func(m *file) {
			m.Contents[0][4] = 0x90
			m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+4, 1)
		}, Options{}, "1/1 entries, taken errno _start more"},
		{"a byte behind the name that covers one", executable, none, func(m *file) {
			m.Contents[0][5] = 0x90
			m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+4, 1)
		}, Options{}, "1/1 entries, taken errno _start more; byte 5 of the section .text belongs to no name and is 0x90"},
		{"a byte in front of the name that covers one", executable, none, func(m *file) {
			m.Contents[0][3] = 0x90
			m.Symbol("more", stdelf.STB_LOCAL, stdelf.STT_NOTYPE, inText, textAt+4, 1)
		}, Options{}, "1/1 entries, taken errno _start more; byte 3 of the section .text belongs to no name and is 0x90"},
		{"zeros between two functions", executable, none, put(inText, 4, 0), Options{}, "right"},
		{"a stop among the data", executable, none, put(inRodata, 5, 0xcc), Options{}, "byte 5 of the section .rodata belongs to no name and is 0xcc"},
		{"a byte at the end of the section", executable, none, func(m *file) {
			m.Contents[1] = append(m.Contents[1], 1)
			m.Sections[1].Size++
			m.Segments[1].Filesz++
			m.Segments[1].Memsz++
		}, Options{}, "byte 24 of the section .rodata belongs to no name and is 0x01"},
		{"bytes of a note", executable, none, func(m *file) {
			m.Contents[1][4], m.Contents[1][6] = 1, 2
			m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_NOTE), Vaddr: rodataAt + 4, Memsz: 3})
		}, Options{}, "right"},
		{"a byte behind a note", executable, none, func(m *file) {
			m.Contents[1][4], m.Contents[1][6] = 1, 2
			m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_NOTE), Vaddr: rodataAt + 4, Memsz: 2})
		}, Options{}, "byte 6 of the section .rodata belongs to no name and is 0x02"},
		{"a byte in front of a note", executable, none, func(m *file) {
			m.Contents[1][4] = 1
			m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_NOTE), Vaddr: rodataAt + 5, Memsz: 3})
		}, Options{}, "byte 4 of the section .rodata belongs to no name and is 0x01"},
		{"a byte in another kind of segment", executable, none, func(m *file) { m.Contents[1][4] = 1 }, Options{}, "byte 4 of the section .rodata belongs to no name and is 0x01"},

		{"a section for debugging", executable, none, func(m *file) { m.Section(".debug", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS)}, []byte("x")) }, Options{}, "right"},
		{"a section with another name", executable, none, func(m *file) { m.Names[2] = ".data1" }, Options{}, "the section .data1 is none that the backend writes"},
		{"code that can be written to", executable, none, section(inText, func(s *stdelf.Section64) { s.Flags |= write }), Options{}, "the section .text may be used in another way than its name says; the section .text can be read and run where it is loaded, and should be one that can be read and written to and run"},
		{"data that can be run", executable, none, section(inData, func(s *stdelf.Section64) { s.Flags |= code }), Options{}, "number: it lies in the section .data; half: it lies in the section .data; pair: it lies in the section .data; places: it lies in the section .data; the section .data may be used in another way than its name says; the section .data can be read and written to where it is loaded, and should be one that can be read and written to and run"},
		{"a section with another flag", executable, none, section(inData, func(s *stdelf.Section64) { s.Flags |= uint64(stdelf.SHF_TLS) }), Options{}, "the section .data has flags that the backend does not write"},
		{"a section of another type", executable, none, section(inData, func(s *stdelf.Section64) { s.Type = uint32(stdelf.SHT_INIT_ARRAY) }), Options{}, "the section .data is of the type SHT_INIT_ARRAY"},
		{"constants that are zeros", executable, none, section(inRodata, func(s *stdelf.Section64) { s.Type = uint32(stdelf.SHT_NOBITS) }), Options{}, "text: byte 0 is 0x00, and in the lowered form 0x61; fixed: byte 1 is 0x00, and in the lowered form 0x24; the section .rodata is of the type SHT_NOBITS; the section .rodata is not zero where it is loaded"},
		{"zeros with bytes", executable, none, section(inBss, func(s *stdelf.Section64) { s.Type = uint32(stdelf.SHT_PROGBITS); s.Size = 0 }), Options{}, "big: it lies behind the end of its section; cover: it lies behind the end of its section; big lies outside its section .bss; cover_start lies outside its section .bss; cover_table lies outside its section .bss; cover lies outside its section .bss; cover_end lies outside its section .bss"},
		{"a section of an assembly file", object, none, func(m *file) {
			m.Section(".boot.data", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: uint64(stdelf.SHF_ALLOC) | write | code}, []byte{0})
		}, Options{}, "right"},
		{"a note of an assembly file", object, none, func(m *file) {
			m.Section(".note.x", stdelf.Section64{Type: uint32(stdelf.SHT_NOTE), Flags: uint64(stdelf.SHF_ALLOC)}, []byte{7})
		}, Options{}, "right"},
		{"a section with a name like that of an assembly file", object, none, func(m *file) {
			m.Section(".notes", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: uint64(stdelf.SHF_ALLOC)}, []byte{0})
		}, Options{}, "the section .notes is none that the backend writes"},
		{"a section of an assembly file in an executable", executable, none, func(m *file) {
			m.Section(".boot", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: uint64(stdelf.SHF_ALLOC), Addr: rodataAt}, nil)
		}, Options{}, "the section .boot is none that the backend writes"},

		{"a function in the data", executable, none, symbol(numMain, func(s *stdelf.Sym64) { s.Shndx, s.Value, s.Size = inBss, bssAt+25, 0 }), Options{}, "byte 0 of the section .text belongs to no name and is 0xc3; the code of main lies in the section .bss"},
		{"a function that is not there", executable, none, symbol(numMain, func(s *stdelf.Sym64) { s.Shndx, s.Value, s.Size = 0, 0, 0 }), Options{}, "byte 0 of the section .text belongs to no name and is 0xc3"},
		{"an exported function that others cannot use", executable, none, symbol(numGive, func(s *stdelf.Sym64) { s.Info &= 15 }), Options{}, "the function give is exported, and its name cannot be used from outside"},
		{"another start of the counters", executable, none, symbol(numCoverStart, func(s *stdelf.Sym64) { s.Value += 8 }), Options{}, "the name cover_start does not stand for the address 0x403020 at cover"},
		{"the second name of the counters", executable, none, symbol(numCoverTable, func(s *stdelf.Sym64) { s.Value -= 8 }), Options{}, "the name cover_table does not stand for the address 0x403020 at cover"},
		{"another end of the counters", executable, none, symbol(numCoverEnd, func(s *stdelf.Sym64) { s.Value -= 16 }), Options{}, "the name cover_end does not stand for the address 0x403030 at cover"},
		{"no end of the counters", executable, none, symbol(numCoverEnd, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "the name cover_end does not stand for the address 0x403030 at cover"},
		{"the end of the counters in another section", executable, none, symbol(numCoverEnd, func(s *stdelf.Sym64) { s.Shndx = uint16(stdelf.SHN_ABS) }), Options{}, "the name cover_end is a number and no address; the name cover_end does not stand for the address 0x403030 at cover"},
		{"a start of the counters that others cannot use", executable, none, symbol(numCoverStart, func(s *stdelf.Sym64) { s.Info &= 15 }), Options{}, "the name cover_start of cover cannot be used from outside"},
		{"counters that are not there", executable, none, symbol(numCover, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "cover: the file has no such name"},

		{"code that can be written to where it is loaded", executable, none, flags(0, r|w|x), Options{}, "the segment at 0x400200 can be written to and run; the section .text can be read and written to and run where it is loaded, and should be one that can be read and run"},
		{"code that cannot be read", executable, none, flags(0, x), Options{}, "the section .text can be run where it is loaded, and should be one that can be read and run"},
		{"code that cannot be run", executable, none, flags(0, r), Options{}, "the section .text can be read where it is loaded, and should be one that can be read and run"},
		{"constants that can be written to", executable, none, flags(1, r|w), Options{}, "the section .rodata can be read and written to where it is loaded, and should be one that can be read"},
		{"constants that can be run", executable, none, flags(1, r|x), Options{}, "the section .rodata can be read and run where it is loaded, and should be one that can be read"},
		{"variables that cannot be written to", executable, none, flags(2, r), Options{}, "the section .data can be read where it is loaded, and should be one that can be read and written to; the section .bss can be read where it is loaded, and should be one that can be read and written to"},
		{"a stack that can be run", executable, none, flags(3, r|w|x), Options{}, "the stack can be run"},
		{"nothing of the stack", executable, none, func(m *file) { m.Segments = m.Segments[:3] }, Options{}, "the file does not say that the stack cannot be run"},
		{"a note", executable, none, func(m *file) { m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_NOTE)}) }, Options{}, "right"},
		{"a program for the start", executable, none, func(m *file) { m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_INTERP)}) }, Options{}, "the file has a segment of the type PT_INTERP"},
		{"a segment that is shorter than its bytes", executable, none, segment(0, func(p *stdelf.Prog64) { p.Filesz = 33 }), Options{}, "the segment at 0x400200 is shorter than its bytes"},
		{"a segment that lies somewhere else", executable, none, segment(1, func(p *stdelf.Prog64) { p.Vaddr += 0x1000 }), Options{}, "the section .rodata is not loaded"},
		{"segments that touch", executable, none, segment(0, func(p *stdelf.Prog64) { p.Memsz = 0x1100 }), Options{}, "right"},
		{"segments that lie over each other by a byte", executable, none, segment(0, func(p *stdelf.Prog64) { p.Memsz = 0x1101 }), Options{}, "the segments at 0x400200 and 0x401300 lie over each other; the section .rodata can be read and run where it is loaded, and should be one that can be read"},
		{"a segment at the end of another", executable, none, func(m *file) {
			m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_LOAD), Flags: uint32(r), Vaddr: 0x3ff000, Memsz: 0x1200})
		}, Options{}, "right"},
		{"a segment a byte behind the start of another", executable, none, func(m *file) {
			m.Segments = append(m.Segments, stdelf.Prog64{Type: uint32(stdelf.PT_LOAD), Flags: uint32(r), Vaddr: 0x3ff000, Memsz: 0x1201})
		}, Options{}, "the segments at 0x400200 and 0x3ff000 lie over each other"},
		{"a section that is a byte too long", executable, none, segment(2, func(p *stdelf.Prog64) { p.Memsz-- }), Options{}, "the end of the section .bss is not loaded"},
		{"a section whose first byte is not loaded", executable, none, segment(1, func(p *stdelf.Prog64) { p.Vaddr++; p.Off++; p.Memsz--; p.Filesz-- }), Options{}, "the section .rodata is not loaded"},
		{"a section that lies at the end of a segment", executable, none, segment(2, func(p *stdelf.Prog64) { p.Memsz -= 48 }), Options{}, "the section .bss is not loaded"},
		{"zeros that come from the file", executable, none, segment(2, func(p *stdelf.Prog64) { p.Filesz = 0xc01 }), Options{}, "the section .bss is not zero where it is loaded"},
		{"zeros right behind the bytes of the file", executable, none, segment(2, func(p *stdelf.Prog64) { p.Filesz = 0xc00 }), Options{}, "right"},
		{"fewer bytes than the section has", executable, none, segment(2, func(p *stdelf.Prog64) { p.Filesz-- }), Options{}, "the section .data is loaded from other bytes than its own"},
		{"no bytes for a section", executable, none, segment(1, func(p *stdelf.Prog64) { p.Filesz = 0 }), Options{}, "the section .rodata is loaded from other bytes than its own"},
		{"a section behind the start of its segment", executable, none, segment(1, func(p *stdelf.Prog64) { p.Vaddr -= 16; p.Off -= 16; p.Memsz += 16; p.Filesz += 16 }), Options{}, "right"},
		{"a section behind the start of its segment, and a byte less", executable, none, segment(1, func(p *stdelf.Prog64) { p.Vaddr -= 16; p.Off -= 16; p.Memsz += 16; p.Filesz += 15 }), Options{}, "the section .rodata is loaded from other bytes than its own"},
		{"bytes from another place", executable, none, segment(1, func(p *stdelf.Prog64) { p.Off += 8 }), Options{}, "the section .rodata is loaded from other bytes than its own"},
		{"a section of no bytes", executable, none, func(m *file) {
			m.Section(".text", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: uint64(stdelf.SHF_ALLOC) | code, Addr: 0x500000}, nil)
		}, Options{}, "right"},
		{"a section that is not loaded", executable, none, func(m *file) {
			m.Section(".text", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: uint64(stdelf.SHF_ALLOC) | code, Addr: 0x500000}, []byte{0xcc})
		}, Options{}, "the section .text is not loaded"},
		{"a wrong segment in an object file", object, none, func(m *file) { m.Segments = []stdelf.Prog64{{Type: uint32(stdelf.PT_INTERP)}} }, Options{Base: 5}, "right"},

		{"another entry", executable, none, func(m *file) { m.Head.Entry++ }, Options{}, "0/1 entries, taken errno _start; the program starts at 0x400219, and _start lies at 0x400218"},
		{"an entry by name", executable, none, func(m *file) { m.Head.Entry = textAt }, Options{Entry: "main"}, "0/1 entries, taken errno _start; main does not call runtime.rt0, where the program starts"},
		{"an entry of the lowered form alone", executable, [2]string{"start @rt0\n", ""}, nil, Options{}, "0/1 entries, taken errno _start; the lowered form does not say where the program starts, and -entry was not given"},
		{"an entry that calls nothing", executable, [2]string{"start @rt0\n", ""}, nil, Options{Entry: "_start"}, "right"},
		{"an entry in the data", executable, none, nil, Options{Entry: "big"}, "0/1 entries, taken errno _start; the file has no code big, where the program starts"},
		{"an entry that is not defined", executable, none, nil, Options{Entry: "puts"}, "0/1 entries, taken errno _start; the file has no code puts, where the program starts"},
		{"an entry that is not there", executable, none, nil, Options{Entry: "nothing"}, "0/1 entries, taken errno _start; the file has no code nothing, where the program starts"},
		{"an entry that jumps", executable, none, put(inText, 25, 0xe9), Options{}, "right"},
		{"an entry that does something else", executable, none, put(inText, 25, 0xea), Options{}, "0/1 entries, taken errno _start; _start does not call runtime.rt0, where the program starts"},
		{"an entry that calls another function", executable, none, put(inText, 26, 0xea), Options{}, "0/1 entries, taken errno _start; _start does not call runtime.rt0, where the program starts"},
		{"an entry whose call is cut off", executable, none, symbol(numStart, func(s *stdelf.Sym64) { s.Size = 5 }), Options{}, "0/1 entries, taken errno _start; byte 29 of the section .text belongs to no name and is 0xff; _start does not call runtime.rt0, where the program starts"},
		{"an entry whose call is its end", executable, none, func(m *file) { m.Symbols[numStart].Size = 6 }, Options{}, "byte 30 of the section .text belongs to no name and is 0x0f"},
		{"an entry without bytes", executable, none, symbol(numStart, func(s *stdelf.Sym64) { s.Size = 99 }), Options{}, "0/1 entries, taken errno _start; _start lies outside its section .text; byte 24 of the section .text belongs to no name and is 0x90; _start does not call runtime.rt0, where the program starts"},
		{"a start that is not there", executable, none, symbol(numRt0, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "0/1 entries, taken errno _start; _start does not call runtime.rt0, where the program starts"},
		{"a start that is not there, and a call of the address 0", executable, none, func(m *file) {
			m.Symbols[numRt0].Name = 0
			binary.LittleEndian.PutUint32(m.Contents[0][26:], uint32(0xffffffff-0x40021e+1))
		}, Options{}, "0/1 entries, taken errno _start; _start does not call runtime.rt0, where the program starts"},
		{"a start whose first instruction is the call", executable, none, func(m *file) {
			m.Symbols[numStart].Value, m.Symbols[numStart].Size = textAt+25, 7
			m.Head.Entry++
		}, Options{}, "byte 24 of the section .text belongs to no name and is 0x90"},
		{"an object file without a start", object, [2]string{"start @rt0\n", ""}, nil, Options{}, "0/0 entries, taken errno _start"},
		{"a start that others cannot use", object, none, symbol(numRt0, func(s *stdelf.Sym64) { s.Info &= 15 }), Options{}, "0/1 entries, taken errno _start; the program starts in runtime.rt0, and its name cannot be used from outside"},
		{"an object file whose start is not there", object, none, symbol(numRt0, func(s *stdelf.Sym64) { s.Name = 0 }), Options{}, "0/1 entries, taken errno _start; the program starts in runtime.rt0, and its name cannot be used from outside"},

		{"a section that is no section", executable, none, func(m *file) {
			m.Section(".x", stdelf.Section64{Type: uint32(stdelf.SHT_NULL), Off: 0x3100}, []byte{0, 9})
		}, Options{}, "byte 12833 of the file belongs to no section and is 0x09"},
		{"a relocation of a kind that nothing has", object, none, func(m *file) { m.Reloc(0, numText, stdelf.R_X86_64_GOTPCREL, 0) }, Options{}, "a relocation is of a kind that no shape has, or leads nowhere: map[offset:0 section:.data symbol:text type:R_X86_64_GOTPCREL]"},
		{"a relocation that reaches behind its section", object, none, func(m *file) { m.Reloc(33, numText, stdelf.R_X86_64_64, 0) }, Options{}, "a relocation is of a kind that no shape has, or leads nowhere: map[offset:33 section:.data symbol:text type:R_X86_64_64]"},
		{"a relocation of a name without a name", object, none, func(m *file) { m.Reloc(0, numText, stdelf.R_X86_64_64, 0); m.Symbols[numText].Name = 0 }, Options{}, "a relocation is of a kind that no shape has, or leads nowhere: map[offset:24 section:.data symbol: type:R_X86_64_64]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := wholeELF(c.kind)
			if c.change != nil {
				c.change(m)
			}
			if got := wholeText(t, strings.Replace(wholeLow, c.low[0], c.low[1], 1), m.Bytes(t), c.o); got != c.want {
				t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
			}
		})
	}
}

// TestUnused changes a byte of the file itself. The head and the table of the
// segments end at 288, .text is from 512 to 544, .rodata from 4864 to 4888, .data
// from 9216 to 9256, and the tables behind it start at 12288.
func TestUnused(t *testing.T) {
	raw := wholeELF(stdelf.ET_EXEC).Bytes(t)
	for _, c := range []struct {
		at   int
		said bool
	}{{287, false}, {288, true}, {511, true}, {544, true}, {4863, true}, {4888, true}, {9215, true}, {9256, true}, {12287, true}, {len(raw) - 1, false}, {len(raw), true}} {
		other := append(slices.Clone(raw), 0)
		if c.at < len(raw) {
			other = other[:len(raw)]
		}
		other[c.at] |= 0x80
		want := "right"
		if c.said {
			want = fmt.Sprintf("byte %d of the file belongs to no section and is 0x80", c.at)
		}
		if got := wholeText(t, wholeLow, other, Options{}); got != want {
			t.Errorf("byte %d: %s", c.at, got)
		}
	}
	if got := wholeText(t, wholeLow, append(slices.Clone(raw), 0, 0), Options{}); got != "right" {
		t.Errorf("zeros behind the file: %s", got)
	}
	// The table of the segments may stand somewhere else: then nothing covers the
	// first byte behind the head.
	moved := append(slices.Clone(raw), raw[64:288]...)
	binary.LittleEndian.PutUint64(moved[32:], uint64(len(raw)))
	clear(moved[64:288])
	if got := wholeText(t, wholeLow, moved, Options{}); got != "right" {
		t.Errorf("a table of the segments behind the file: %s", got)
	}
	moved[64] = 1
	if got := wholeText(t, wholeLow, moved, Options{}); got != "byte 64 of the file belongs to no section and is 0x01" {
		t.Errorf("a byte behind the head: %s", got)
	}
}

// wholeText is what the validator says of the file and of the tables.
func wholeText(t *testing.T, low string, raw []byte, o Options) string {
	t.Helper()
	low = "varemara lowered 2\n" + low
	count := func(word string) int { return strings.Count(low, "\n"+word+" ") }
	p, err := lowered.Read([]byte(low + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	f, err := elf.Read(raw)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	img, err := NewImage(f)
	if err != nil {
		appErr, _ := errors.FromError(err)
		return fmt.Sprintf("%v: %v", err, appErr.Metadata)
	}
	file, entries, right := checkFile(p, img, o)
	var list []string
	if s := fmt.Sprintf("%d/%d entries, taken %s", right, entries, strings.Join(file.taken, " ")); s != "1/1 entries, taken errno _start" {
		list = append(list, s)
	}
	for _, x := range tables(p, img) {
		if x.Shown != (x.Why == "") {
			t.Errorf("the table %+v", x)
		}
		if !x.Shown {
			list = append(list, x.Name+": "+x.Why)
		}
	}
	if list = append(list, file.problems...); len(list) == 0 {
		return "right"
	}
	return strings.Join(list, "; ")
}
