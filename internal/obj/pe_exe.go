package obj

import (
	"encoding/binary"
	"io"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// Executables for Windows, in the format PE as Microsoft describes it (SPEC §16.4): the
// headers, the sections, and the table of the functions that the program takes from the
// libraries of the system. An address in the headers and in that table counts from the
// start of the program in memory.

// WindowsBase is the address of the first byte of an executable for Windows when the
// options name none: where the linkers of Windows and of MinGW put one of 64 bits.
const WindowsBase = 0x140000000

// The numbers of the format, with the names that winnt.h gives them.
const (
	dosHeaderSize   = 64
	ntOptionalSize  = 240 // of the optional header with its directories
	ntDirectories   = 16
	fileAlign       = 512 // where a section starts in the file
	importEntrySize = 20

	imageFileRelocsStripped = 0x0001 // it has to be at its address
	imageFileExecutable     = 0x0002
	imageFileLargeAddress   = 0x0020 // it knows addresses above 2 GB

	ntOptionalMagic64  = 0x20b
	ntSubsystemConsole = 3
	ntDataNotCode      = 0x0100 // NX_COMPAT: nothing but .text is run
	ntServerAware      = 0x8000 // TERMINAL_SERVER_AWARE

	ntDirectoryImport = 1
	ntDirectoryIAT    = 12

	importSection = ".idata"
	coffAbsolute  = -1 // in place of the number of a section
)

// An Import is a library of Windows with the functions that a program takes from it. When
// the system starts the program it writes the address of each into a table.
type Import struct {
	Library string // the name of its file: "kernel32.dll"
	Names   []string
}

// How much of the stack of a thread is memory from the start, and the sizes of the heap
// that a process has: what the linker of MinGW writes.
const (
	windowsStackCommit = 0x1000
	windowsHeapReserve = 0x100000
	windowsHeapCommit  = 0x1000
)

// forWindows gives the sections their places in memory: each starts on a page of its own,
// and the table of the imports stands behind them. LayoutOf calls it.
func (l *Layout) forWindows() {
	if l.base == 0 {
		l.base = WindowsBase
	}
	at := uint64(PageSize) // the headers have the first page
	for s := Text; s <= BSS; s++ {
		l.start[s] = at
		at = pages(at + l.size[s])
	}
	l.imports = at
}

// Import returns the address of the word in which the system puts the address of the
// function name of the library, both by their numbers in Image.Imports.
func (l Layout) Import(img *Image, library, name int) uint64 {
	at := l.base + l.imports
	for _, i := range img.Imports[:library] {
		at += 8 * uint64(len(i.Names)+1)
	}
	return at + 8*uint64(name)
}

// importTable returns the section .idata, which stands at rva: the words for the addresses,
// a list for each library with a zero behind it; an entry for each library; the same lists
// once more, which the system reads and leaves as they are; and the names. first is the
// size of the lists.
func importTable(imports []Import, rva uint64) (data []byte, first uint64) {
	if len(imports) == 0 {
		return nil, 0
	}
	for _, i := range imports {
		first += 8 * uint64(len(i.Names)+1)
	}
	entries := first
	lists := roundUp(entries+importEntrySize*uint64(len(imports)+1), 8)
	data = make([]byte, lists+first)
	list := uint64(0)
	for n, i := range imports {
		entry := data[entries+importEntrySize*uint64(n):]
		binary.LittleEndian.PutUint32(entry, uint32(rva+lists+list))
		binary.LittleEndian.PutUint32(entry[12:], uint32(rva+uint64(len(data))))
		binary.LittleEndian.PutUint32(entry[16:], uint32(rva+list))
		data = append(append(data, i.Library...), 0)
		for _, name := range i.Names {
			if len(data)%2 != 0 {
				data = append(data, 0)
			}
			// A name has a number in front of it, where the library may have it: none.
			at := rva + uint64(len(data))
			data = append(append(append(data, 0, 0), name...), 0)
			binary.LittleEndian.PutUint64(data[list:], at)
			binary.LittleEndian.PutUint64(data[lists+list:], at)
			list += 8
		}
		list += 8
	}
	return data, first
}

// A peSection is a section of an executable for Windows.
type peSection struct {
	name    string
	data    []byte
	memory  uint64 // its size in memory
	address uint64 // from the start of the program
	flags   uint32
	file    uint64 // its place in the file, or 0 when it has no bytes there
}

// WritePE writes the image as an executable of Windows for the console, on x86-64 (SPEC
// §16.4). References between the sections were resolved by the caller, with the addresses
// of LayoutOf for the same options, which have ExeOptions.Windows. The program is always at
// the same address, since no table says what would change elsewhere; there is no time in
// the file, and the names of the symbols are there for a debugger. What else it reads
// (Image.Debug) stands in sections behind the others, with addresses of their own, as the
// linker of MinGW writes them: the system takes no section that has none.
//
// It fails with the tag ExeWriteFailed when w does.
func WritePE(w io.Writer, img *Image, opts ExeOptions) error {
	l := LayoutOf(img, opts)
	table, lists := importTable(img.Imports, l.imports)
	all := [...]peSection{
		Text:    {name: Text.String(), data: img.Text, flags: imageScnCode | imageScnExecute | imageScnRead},
		ROData:  {name: coffNames[ROData.String()], data: img.ROData, flags: imageScnData | imageScnRead},
		Data:    {name: Data.String(), data: img.Data, flags: imageScnData | imageScnRead | imageScnWrite},
		BSS:     {name: BSS.String(), flags: imageScnZeros | imageScnRead | imageScnWrite},
		BSS + 1: {name: importSection, data: table, memory: uint64(len(table)), address: l.imports, flags: imageScnData | imageScnRead | imageScnWrite},
	}
	// The system refuses a section without a byte.
	var sections []*peSection
	var number [len(all)]int
	end := pages(l.imports + uint64(len(table)))
	for i := range all {
		s := &all[i]
		if i <= int(BSS) {
			s.memory, s.address = l.size[i], l.start[i]
		}
		if s.memory > 0 {
			sections = append(sections, s)
			number[i] = len(sections)
		}
	}
	if img.Debug != nil {
		for _, s := range dwarf.Write(img.Debug) {
			data := s.Resolve(l.Addr(Text, 0))
			sections = append(sections, &peSection{name: s.Name, data: data, memory: uint64(len(data)), address: end, flags: imageScnData | imageScnRead | imageScnDiscardable})
			end = pages(end + uint64(len(data)))
		}
	}
	headers := roundUp(uint64(dosHeaderSize+4+coffHeaderSize+ntOptionalSize+coffSectionSize*len(sections)), fileAlign)
	at := headers
	for _, s := range sections {
		if len(s.data) > 0 {
			s.file = at
			at = roundUp(at+uint64(len(s.data)), fileAlign)
		}
	}

	var f fileWriter
	// What DOS reads: the letters, and at 60 where the header of Windows is.
	f.bytes([]byte("MZ"))
	f.padTo(dosHeaderSize - 4)
	f.u32(dosHeaderSize)
	f.bytes([]byte{'P', 'E', 0, 0})
	f.u16(imageFileMachineAMD64)
	f.u16(uint16(len(sections)))
	f.u32(0) // the time of the build, which is not written (SPEC §22.12)
	f.u32(uint32(at))
	f.u32(uint32(len(img.Symbols)))
	f.u16(ntOptionalSize)
	f.u16(imageFileRelocsStripped | imageFileExecutable | imageFileLargeAddress)

	f.u16(ntOptionalMagic64)
	f.u16(0) // the version of the linker
	f.u32(uint32(roundUp(l.size[Text], fileAlign)))
	f.u32(uint32(roundUp(l.size[ROData], fileAlign) + roundUp(l.size[Data], fileAlign) + roundUp(uint64(len(table)), fileAlign)))
	f.u32(uint32(roundUp(l.size[BSS], fileAlign)))
	f.u32(uint32(l.start[Text] + img.Entry))
	f.u32(uint32(l.start[Text]))
	f.u64(l.base)
	f.u32(PageSize)
	f.u32(fileAlign)
	for _, version := range []uint16{6, 0, 0, 0, 6, 0} { // of the system, of the program, and of the subsystem
		f.u16(version)
	}
	f.u32(0)
	f.u32(uint32(end))
	f.u32(uint32(headers))
	f.u32(0) // a sum over the file, which only drivers need
	f.u16(ntSubsystemConsole)
	f.u16(ntDataNotCode | ntServerAware)
	f.u64(opts.Stack)
	f.u64(windowsStackCommit)
	f.u64(windowsHeapReserve)
	f.u64(windowsHeapCommit)
	f.u32(0)
	f.u32(ntDirectories)
	for i := range ntDirectories {
		switch {
		case i == ntDirectoryImport && len(img.Imports) > 0:
			f.u32(uint32(l.imports + lists))
			f.u32(uint32(importEntrySize * (len(img.Imports) + 1)))
		case i == ntDirectoryIAT && len(img.Imports) > 0:
			f.u32(uint32(l.imports))
			f.u32(uint32(lists))
		default:
			f.u64(0)
		}
	}

	names := newCoffStrings()
	for _, s := range sections {
		f.bytes(names.sectionName(s.name))
		f.u32(uint32(s.memory))
		f.u32(uint32(s.address))
		f.u32(uint32(roundUp(uint64(len(s.data)), fileAlign)))
		f.u32(uint32(s.file))
		f.u64(0) // no places to fill in, and no numbers of lines
		f.u32(0)
		f.u32(s.flags)
	}
	for _, s := range sections {
		if len(s.data) > 0 {
			f.padTo(s.file)
			f.bytes(s.data)
			f.align(fileAlign)
		}
	}
	for _, s := range img.Symbols {
		section := number[s.Section]
		if section == 0 {
			section = coffAbsolute // a name for nothing: its section is empty
		}
		names.symbol(&f, s.Name, uint32(s.Offset), section, s.Section == Text, true)
	}
	names.write(&f)
	if _, err := w.Write(f.buf); err != nil {
		return errors.NewErr(TagExeWriteFailed, err)
	}
	return nil
}
