// Package obj writes the files that the native backend makes (SPEC §16.4):
// executables for Linux in the format ELF, as the System V ABI describes
// it. It knows bytes, sections and names, and nothing of the language.
package obj

import "encoding/binary"

// The numbers of the format, with the names that elf.h gives them.
const (
	ehdrSize = 64
	phdrSize = 56
	shdrSize = 64
	symSize  = 24

	etExec       = 2
	emX86_64     = 62
	ptLoad       = 1
	ptNote       = 4
	ptGNUStack   = 0x6474e551
	pfX          = 1
	pfW          = 2
	pfR          = 4
	shtProgBits  = 1
	shtSymtab    = 2
	shtStrtab    = 3
	shtNote      = 7
	shtNoBits    = 8
	shfWrite     = 1
	shfAlloc     = 2
	shfExecInstr = 4
	stbGlobal    = 1
	sttObject    = 1
	sttFunc      = 2
	sttSection   = 3
)

// A fileWriter collects the bytes of an ELF file for a machine with 64 bits
// that stores the low byte first.
type fileWriter struct {
	buf []byte
}

func (f *fileWriter) len() uint64    { return uint64(len(f.buf)) }
func (f *fileWriter) bytes(b []byte) { f.buf = append(f.buf, b...) }
func (f *fileWriter) u16(v uint16)   { f.buf = binary.LittleEndian.AppendUint16(f.buf, v) }
func (f *fileWriter) u32(v uint32)   { f.buf = binary.LittleEndian.AppendUint32(f.buf, v) }
func (f *fileWriter) u64(v uint64)   { f.buf = binary.LittleEndian.AppendUint64(f.buf, v) }

// padTo adds zero bytes until the file has n of them.
func (f *fileWriter) padTo(n uint64) {
	if n > f.len() {
		f.buf = append(f.buf, make([]byte, n-f.len())...)
	}
}

func (f *fileWriter) align(to uint64) { f.padTo(roundUp(f.len(), to)) }

// A Machine is the processor that a file is for.
type Machine uint8

// The processors.
const (
	AMD64 Machine = iota // x86-64
	ARM64
)

// machineTypes has the number of each processor in the format.
var machineTypes = [...]uint16{AMD64: emX86_64, ARM64: emAArch64}

// A header is what the ELF header says of one file.
type header struct {
	kind    uint16
	machine Machine
	entry   uint64
	phnum   uint16
	shoff   uint64
	shnum   uint16
	shstrnd uint16 // the section with the names of the sections
}

// shoffAt is where the ELF header has the place of the section headers.
const shoffAt = 40

func (f *fileWriter) ehdr(h header) {
	// The magic number, 64 bits, low byte first, version 1, System V.
	f.bytes([]byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	f.u16(h.kind)
	f.u16(machineTypes[h.machine])
	f.u32(1) // the version of the format
	f.u64(h.entry)
	if h.phnum > 0 {
		f.u64(ehdrSize) // the program headers follow this header
	} else {
		f.u64(0)
	}
	f.u64(h.shoff)
	f.u32(0) // e_flags is zero for both supported ELF machines
	f.u16(ehdrSize)
	f.u16(phdrSize)
	f.u16(h.phnum)
	f.u16(shdrSize)
	f.u16(h.shnum)
	f.u16(h.shstrnd)
}

// setSections tells the ELF header of an object file where the section
// headers are and how many, the last one that of their names.
func (f *fileWriter) setSections(at uint64, count uint16) {
	f.setShoff(at)
	binary.LittleEndian.PutUint16(f.buf[shnumAt:], count)
	binary.LittleEndian.PutUint16(f.buf[shnumAt+2:], count-1)
}

// shnumAt is where the ELF header has the number of section headers.
const shnumAt = 60

// setShoff tells the ELF header where the section headers are.
func (f *fileWriter) setShoff(at uint64) {
	binary.LittleEndian.PutUint64(f.buf[shoffAt:], at)
}

// A segment is a part of the file that the system puts into memory.
type segment struct {
	kind, flags  uint32
	offset, addr uint64
	file, mem    uint64 // the size in the file and in memory
	align        uint64
}

func (f *fileWriter) phdr(s segment) {
	f.u32(s.kind)
	f.u32(s.flags)
	f.u64(s.offset)
	f.u64(s.addr)
	f.u64(s.addr) // the physical address
	f.u64(s.file)
	f.u64(s.mem)
	f.u64(s.align)
}

// A section is an entry of the section headers.
type section struct {
	name, kind   uint32
	flags        uint64
	addr, offset uint64
	size         uint64
	link, info   uint32
	align, entry uint64
}

func (f *fileWriter) shdr(s section) {
	f.u32(s.name)
	f.u32(s.kind)
	f.u64(s.flags)
	f.u64(s.addr)
	f.u64(s.offset)
	f.u64(s.size)
	f.u32(s.link)
	f.u32(s.info)
	f.u64(s.align)
	f.u64(s.entry)
}

// A symbol is an entry of the table of symbols.
type symbol struct {
	name    uint32
	info    uint8
	section uint16
	value   uint64
	size    uint64
}

func (f *fileWriter) sym(s symbol) {
	f.u32(s.name)
	f.buf = append(f.buf, s.info, 0)
	f.u16(s.section)
	f.u64(s.value)
	f.u64(s.size)
}

// A strtab collects names, each with a zero byte at its end.
type strtab struct {
	data []byte
}

// add adds a name and returns where it starts.
func (t *strtab) add(name string) uint32 {
	at := uint32(len(t.data))
	t.data = append(t.data, name...)
	t.data = append(t.data, 0)
	return at
}
