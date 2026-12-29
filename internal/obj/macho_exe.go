package obj

import (
	"encoding/binary"
	"io"
	"math"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// Address names an absolute pointer in the image. When dyld slides the
// executable, it adds the slide to each such word.
type Address struct {
	Section Section
	Offset  uint64
}

const (
	macPage         = 1 << 14
	macBase         = 1 << 32
	lcDyldInfoOnly  = 0x80000022
	lcLoadDylinker  = 0xe
	lcLoadDylib     = 0xc
	lcMain          = 0x80000028
	lcUUID          = 0x1b
	lcCodeSignature = 0x1d
)

// The loader writes the imported function pointers and adjusts the pointers
// in the constants before making __DATA_CONST read-only. In the file the
// zero-fill part of __DATA occupies no space.
func (l *Layout) forMac(img *Image) {
	l.base = macBase
	l.start[Text] = macPage
	l.start[ROData] = roundUp(macPage+l.size[Text], macPage)
	l.imports = roundUp(l.start[ROData]+l.size[ROData], 8)
	end := l.imports
	if len(img.Imports) != 0 {
		end += uint64(len(img.Imports[0].Names)) * 8
	}
	l.start[Data] = roundUp(max(end, l.start[ROData]+1), macPage)
	l.start[BSS] = roundUp(l.start[Data]+l.size[Data], max(64, img.Align))
	l.file = l.start
	l.file[BSS] = 0
}

// MacImport returns the address where dyld stores function i of libSystem.
func (l Layout) MacImport(i int) uint64 { return l.base + l.imports + uint64(i)*8 }

type macPart struct {
	name               string
	addr, size, offset uint64
	align, flags       uint32
}

// macSegment writes an LC_SEGMENT_64 and its section headers.
func (f *fileWriter) macSegment(name string, addr, size, off, count uint64, prot, flags uint32, parts ...macPart) {
	f.u32(lcSegment64)
	f.u32(segmentSize + uint32(len(parts))*machSectionSize)
	f.machName(name)
	f.u64(addr)
	f.u64(size)
	f.u64(off)
	f.u64(count)
	f.u32(prot)
	f.u32(prot)
	f.u32(uint32(len(parts)))
	f.u32(flags)
	for _, p := range parts {
		f.machName(p.name)
		f.machName(name)
		f.u64(p.addr)
		f.u64(p.size)
		f.u32(uint32(p.offset))
		f.u32(p.align)
		f.u64(0)
		f.u32(p.flags)
		f.u32(0)
		f.u64(0)
	}
}

// macFixups writes the two opcode streams for LC_DYLD_INFO_ONLY. Segment
// numbers count from __PAGEZERO. All bindings are eager and use ordinal 1.
func macFixups(img *Image, l Layout, imports []string) (rebase, bind fileWriter) {
	rebase.buf = append(rebase.buf, 0x11) // SET_TYPE_IMM pointer
	for _, r := range img.Rebases {
		segment := byte(2)
		if r.Section == Data {
			segment = 3
		}
		rebase.buf = append(rebase.buf, 0x20|segment)
		rebase.buf = binary.AppendUvarint(rebase.buf, r.Offset)
		rebase.buf = append(rebase.buf, 0x51) // DO_REBASE_IMM_TIMES 1
	}
	rebase.buf = append(rebase.buf, 0)
	rebase.align(8)
	bind.buf = append(bind.buf, 0x51, 0x11, 0x72) // pointer, libSystem, __DATA_CONST
	bind.buf = binary.AppendUvarint(bind.buf, l.imports-l.start[ROData])
	for _, name := range imports {
		bind.buf = append(bind.buf, 0x40, '_')
		bind.buf = append(bind.buf, name...)
		bind.buf = append(bind.buf, 0, 0x90) // DO_BIND advances to the next word
	}
	bind.buf = append(bind.buf, 0)
	bind.align(8)
	return rebase, bind
}

func (f *fileWriter) macCommand(values ...uint32) {
	for _, v := range values {
		f.u32(v)
	}
}

func (f *fileWriter) macPath(kind uint32, name string) {
	start, prefix := f.len(), uint32(12)
	if kind == lcLoadDylib {
		prefix = 24
	}
	size := roundUp(uint64(prefix)+uint64(len(name))+1, 8)
	f.macCommand(kind, uint32(size), prefix)
	if kind == lcLoadDylib {
		f.macCommand(0, 1<<16, 1<<16)
	}
	f.bytes([]byte(name))
	f.padTo(start + size)
}

// macTables appends the loader's tables and the names of the program.
// The indirect symbol indexes are in the same order as the slots in __got.
func macTables(f, cmds *fileWriter, img *Image, l Layout, imports []string) {
	rebase, bind := macFixups(img, l, imports)
	ro := uint32(f.len())
	f.bytes(rebase.buf)
	bo := uint32(f.len())
	f.bytes(bind.buf)
	cmds.macCommand(lcDyldInfoOnly, 48, ro, uint32(rebase.len()), bo, uint32(bind.len()), 0, 0, 0, 0, 0, 0)

	var names strtab
	names.add("")
	sym := uint32(f.len())
	var locals uint32
	for _, s := range img.Symbols {
		if s.Name == "" {
			continue
		}
		f.u32(names.add("_" + s.Name))
		number := [...]uint32{Text: 1, ROData: 2, Data: 4, BSS: 5}
		f.u32(nSect | number[s.Section]<<8)
		f.u64(l.Addr(s.Section, s.Offset))
		locals++
	}
	n := uint32(len(imports))
	for _, name := range imports {
		f.u32(names.add("_" + name))
		f.u32(nExt | 1<<24) // undefined external in the first library
		f.u64(0)
	}
	indirect := uint32(f.len())
	for i := range n {
		f.u32(locals + i)
	}
	f.align(8)
	str := uint32(f.len())
	f.bytes(names.data)
	f.align(16)
	cmds.macCommand(lcSymtab, symtabSize, sym, locals+n, str, uint32(f.len())-str)
	cmds.macCommand(lcDysymtab, dysymtabSize, 0, locals, locals, 0, locals, n,
		0, 0, 0, 0, 0, 0, indirect, n, 0, 0, 0, 0)
}

// writeMac writes an executable with dyld's classic bind and rebase streams.
// File and virtual addresses diverge after the zero-fill section.
func writeMac(w io.Writer, img *Image, opts ExeOptions) error {
	return writeMacWithin(w, img, opts, math.MaxUint32)
}

func writeMacWithin(w io.Writer, img *Image, opts ExeOptions, limit uint64) error {
	l := LayoutOf(img, opts)
	var imports []string
	if len(img.Imports) != 0 {
		imports = img.Imports[0].Names
	}
	var f, cmds fileWriter
	cmds.macSegment("__PAGEZERO", 0, macBase, 0, 0, 0, 0)
	part := func(s Section, name string, align, flags uint32) macPart {
		return macPart{name, l.Addr(s, 0), l.size[s], l.file[s], align, flags}
	}
	textSize := l.start[ROData]
	cmds.macSegment("__TEXT", macBase, textSize, 0, textSize, 5, 0, part(Text, "__text", 4, sAttrCode))
	constSize := l.start[Data] - textSize
	cmds.macSegment("__DATA_CONST", l.Addr(ROData, 0), constSize, textSize, constSize, 3, 0x10,
		part(ROData, "__const", 4, 0), macPart{"__got", l.MacImport(0), uint64(len(imports)) * 8, l.imports, 3, 6})
	dataSize := roundUp(l.size[Data], macPage)
	next := roundUp(max(l.Addr(BSS, img.BSS), l.Addr(Data, 1)), macPage)
	cmds.macSegment("__DATA", l.Addr(Data, 0), next-l.Addr(Data, 0), l.file[Data], dataSize, 3, 0,
		part(Data, "__data", 4, 0), part(BSS, "__bss", 6, sZeroFill))

	f.padTo(l.file[Text])
	f.bytes(img.Text)
	f.padTo(l.file[ROData])
	f.bytes(img.ROData)
	f.padTo(l.file[Data])
	f.bytes(img.Data)
	f.align(macPage)

	// The debug sections have the final addresses of the code. Their
	// own bytes are for the debugger and need no access by the program.
	ncmd := uint32(14)
	if img.Debug != nil {
		start := f.len()
		var parts []macPart
		for _, s := range dwarf.Write(img.Debug) {
			f.align(8)
			name := "__" + strings.TrimPrefix(s.Name, ".")
			parts = append(parts, macPart{name, next + f.len() - start, uint64(len(s.Data)), f.len(), 3, sAttrDebug})
			f.bytes(s.Resolve(l.Addr(Text, 0)))
		}
		if len(parts) != 0 {
			f.align(macPage)
			cmds.macSegment("__DWARF", next, f.len()-start, start, f.len()-start, 1, 0, parts...)
			next += f.len() - start
			ncmd++
		}
	}
	link := f.len()
	var tables fileWriter
	macTables(&f, &tables, img, l, imports)
	end := f.len()
	sigSize := macSignatureSize(end)
	size := end + sigSize - link
	if end+sigSize > limit {
		return errors.New(TagMacExecutableTooLarge, "a Mach-O file offset does not fit in 32 bits")
	}
	cmds.macSegment("__LINKEDIT", next, roundUp(size, macPage), link, size, 1, 0)
	cmds.bytes(tables.buf)
	cmds.macPath(lcLoadDylinker, "/usr/lib/dyld")
	cmds.macPath(lcLoadDylib, "/usr/lib/libSystem.B.dylib")
	cmds.macCommand(lcMain, 24)
	cmds.u64(l.file[Text] + img.Entry)
	cmds.u64(opts.Stack)
	minOS := max(opts.MinOS, machMinOS)
	cmds.macCommand(lcBuildVersion, buildSize, platformMacOS, minOS, minOS, 0)
	cmds.macCommand(lcUUID, 24)
	uuid := machHeaderSize + cmds.len()
	cmds.u64(0)
	cmds.u64(0)
	cmds.macCommand(lcCodeSignature, 16, uint32(end), uint32(sigSize))
	var header fileWriter
	header.macCommand(mhMagic64, cpuTypeARM64, 0, 2, ncmd, uint32(cmds.len()), 0x200085, 0)
	header.bytes(cmds.buf)
	copy(f.buf, header.buf)
	f.padTo(end + sigSize)
	signMac(f.buf, uuid, end, textSize)
	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagExeWriteFailed, err)
	}
	return nil
}

// TagMacExecutableTooLarge reports a file whose offsets exceed Mach-O's limit.
const TagMacExecutableTooLarge = "MacExecutableTooLarge"
