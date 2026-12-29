package obj

import (
	"bytes"
	"crypto/sha256"
	"debug/macho"
	"encoding/binary"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers native-arm64: VR-3461 VR-3462 VR-3463
func TestMacExecutable(t *testing.T) {
	for _, tt := range []struct {
		name       string
		imports    []string
		rebase     []Address
		wantRebase []byte
		wantBind   string
	}{
		{"no imports", nil, nil, []byte{0x11, 0}, "\x51\x11\x72\x08\x00"},
		{"one import", []string{"strerror"}, nil, []byte{0x11, 0}, "\x51\x11\x72\x08\x40_strerror\x00\x90\x00"},
		{"both regions", []string{"exit", "getpid"}, []Address{{ROData, 0}, {Data, 128}},
			[]byte{0x11, 0x22, 0, 0x51, 0x23, 0x80, 1, 0x51, 0}, "\x51\x11\x72\x08\x40_exit\x00\x90\x40_getpid\x00\x90\x00"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			img := &Image{Machine: ARM64, Text: make([]byte, 16), Entry: 4, ROData: make([]byte, 8), Data: make([]byte, 136), BSS: 32769,
				Symbols: []Symbol{{"entry", Text, 4, 4}, {"name", ROData, 0, 8}, {"value", Data, 128, 8}, {"counter", BSS, 8, 8}},
				Imports: []Import{{Library: "libSystem.B.dylib", Names: tt.imports}}, Rebases: tt.rebase}
			opts := ExeOptions{Darwin: true, MinOS: 0x0d0102}
			l := LayoutOf(img, opts)
			var b bytes.Buffer
			if err := WriteExecutable(&b, img, opts); err != nil {
				t.Fatal(err)
			}
			data := b.Bytes()
			f, err := macho.NewFile(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if f.Type != macho.TypeExec || f.Cpu != macho.CpuArm64 || f.Flags != 0x200085 || f.Ncmd != 14 || f.SubCpu != 0 {
				t.Fatalf("header %+v", f.FileHeader)
			}
			for _, part := range []struct {
				name         string
				align, flags uint32
			}{
				{"__text", 4, 0x80000400}, {"__const", 4, 0}, {"__got", 3, 6},
				{"__data", 4, 0}, {"__bss", 6, 1},
			} {
				section := f.Section(part.name)
				if section == nil || section.Align != part.align || section.Flags != part.flags || section.Addr%(1<<part.align) != 0 {
					t.Errorf("section %+v, want %+v", section, part)
				}
			}
			checkMacSegments(t, f, len(tt.imports), uint64(len(data)))
			checkMacSymbols(t, f, img, l, tt.imports)
			checkMacCommands(t, f, data, opts.MinOS, len(tt.imports), tt.wantRebase, []byte(tt.wantBind))
		})
	}
}

func checkMacSymbols(t *testing.T, f *macho.File, img *Image, l Layout, want []string) {
	t.Helper()
	if f.Symtab == nil || len(f.Symtab.Syms) != len(img.Symbols)+len(want) {
		t.Fatal("wrong number of symbols")
	}
	for i, s := range img.Symbols {
		sym := f.Symtab.Syms[i]
		section := f.Sections[sym.Sect-1]
		if sym.Type != 0xe || sym.Desc != 0 || sym.Name != "_"+s.Name || sym.Value != l.Addr(s.Section, s.Offset) || section.Addr+s.Offset != sym.Value {
			t.Errorf("symbol %+v in %s for %+v", sym, section.Name, s)
		}
	}
	imports, err := f.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(imports) != len(want) {
		t.Fatalf("imports %v, want %v", imports, want)
	}
	for i, name := range imports {
		sym := f.Symtab.Syms[len(img.Symbols)+i]
		if sym.Type != 1 || sym.Sect != 0 || sym.Desc != 0x100 || sym.Value != 0 {
			t.Errorf("undefined symbol %+v", sym)
		}
		if name != "_"+want[i] || f.Section("__got").Addr+uint64(i)*8 != l.MacImport(i) {
			t.Errorf("slot %d: %s", i, name)
		}
	}
	indexes := make([]uint32, len(want))
	for i := range indexes {
		indexes[i] = uint32(len(img.Symbols) + i)
	}
	if d := f.Dysymtab; d == nil || d.Nlocalsym != 4 || d.Iextdefsym != 4 || d.Nextdefsym != 0 || d.Iundefsym != 4 || int(d.Nundefsym) != len(want) || !slices.Equal(d.IndirectSyms, indexes) {
		t.Errorf("indirect symbols %+v", d)
	}
}

func checkMacCommands(t *testing.T, f *macho.File, data []byte, minOS uint32, slots int, rebase, bind []byte) {
	t.Helper()
	var uuid []byte
	var end, stringsEnd uint32
	le := binary.LittleEndian
	seen := map[uint32]bool{}
	for _, load := range f.Loads {
		raw := load.Raw()
		cmd := le.Uint32(raw)
		seen[cmd] = true
		switch cmd {
		case lcMain:
			if le.Uint64(raw[8:]) != f.Segment("__TEXT").Offset+uint64(f.Section("__text").Offset)+4 {
				t.Error("wrong entry")
			}
		case lcBuildVersion:
			if le.Uint32(raw[8:]) != 1 || le.Uint32(raw[12:]) != minOS || le.Uint32(raw[16:]) != minOS || le.Uint32(raw[20:]) != 0 {
				t.Error("deployment version lost")
			}
		case lcLoadDylinker:
			if le.Uint32(raw[8:]) != 12 || !bytes.HasPrefix(raw[12:], []byte("/usr/lib/dyld\x00")) {
				t.Errorf("wrong dynamic linker %x", raw)
			}
		case lcLoadDylib:
			if le.Uint32(raw[8:]) != 24 || le.Uint32(raw[12:]) != 0 || le.Uint32(raw[16:]) != 1<<16 || le.Uint32(raw[20:]) != 1<<16 || !bytes.HasPrefix(raw[24:], []byte("/usr/lib/libSystem.B.dylib\x00")) {
				t.Errorf("wrong system library %x", raw)
			}
		case lcDyldInfoOnly:
			// Each stream ends in DONE and is padded to the next word.
			at := uint32(0x10000)
			for i, want := range [][]byte{rebase, bind} {
				off, n := le.Uint32(raw[8+8*i:]), le.Uint32(raw[12+8*i:])
				padded := make([]byte, (len(want)+7)&^7)
				copy(padded, want)
				if off != at || int(n) != len(padded) || !bytes.Equal(data[off:off+n], padded) {
					t.Errorf("dyld stream %d at %#x size %d, want %#x and bytes %x", i, off, n, at, padded)
				}
				at += uint32(len(padded))
			}
			if !bytes.Equal(raw[24:], make([]byte, 24)) {
				t.Errorf("unexpected lazy or weak bindings or exports: %x", raw[24:])
			}
		case lcDysymtab:
			if le.Uint32(raw[8:]) != 0 || !bytes.Equal(raw[32:56], make([]byte, 24)) || !bytes.Equal(raw[64:], make([]byte, 16)) {
				t.Errorf("unexpected auxiliary tables %x", raw)
			}
		case lcSymtab:
			if le.Uint32(raw[16:])%8 != 0 || data[le.Uint32(raw[16:])] != 0 || int(le.Uint32(raw[12:])) != 4+slots {
				t.Error("misaligned string table or wrong symbol count")
			}
			stringsEnd = le.Uint32(raw[16:]) + le.Uint32(raw[20:])
		case lcUUID:
			uuid = raw[8:24]
		case lcCodeSignature:
			end = le.Uint32(raw[8:])
			if int(end+le.Uint32(raw[12:])) != len(data) {
				t.Error("signature does not end at EOF")
			}
		}
	}
	for _, cmd := range []uint32{0x80000028, 0x32, 0x80000022, 0xe, 0xc, 0x1b, 0x1d} {
		if !seen[cmd] {
			t.Fatalf("missing load command %#x", cmd)
		}
	}
	if end%16 != 0 || end != stringsEnd || int(end) >= len(data) {
		t.Fatalf("signature starts at %#x, want a 16-byte boundary after the string table ending at %#x", end, stringsEnd)
	}
	blank := bytes.Replace(data[:end], uuid, make([]byte, 16), 1)
	id := sha256.Sum256(blank)
	if !bytes.Equal(uuid, id[:16]) {
		t.Fatalf("UUID %x, want %x", uuid, id[:16])
	}
	checkMacHashes(t, data, end, id)
}

func checkMacHashes(t *testing.T, data []byte, end uint32, id [32]byte) {
	t.Helper()
	be := binary.BigEndian
	sig := data[end:]
	if be.Uint32(sig) != 0xfade0cc0 || int(be.Uint32(sig[4:])) != len(sig) || be.Uint32(sig[8:]) != 1 || be.Uint32(sig[12:]) != 0 || be.Uint32(sig[16:]) != 20 {
		t.Fatal("expected a single signature blob")
	}
	dir := sig[be.Uint32(sig[16:]):]
	if be.Uint32(dir) != 0xfade0c02 || be.Uint32(dir[12:]) != 0x20002 || be.Uint32(dir[32:]) != end || dir[39] != 12 {
		t.Fatal("invalid ad hoc code directory")
	}
	if int(be.Uint32(dir[4:])) != len(dir) || be.Uint32(dir[8:]) != 0x20400 || be.Uint32(dir[16:]) != 153 || be.Uint32(dir[20:]) != 88 || be.Uint32(dir[24:]) != 0 {
		t.Error("wrong directory size, version or offsets")
	}
	if dir[36] != 32 || dir[37] != 2 || dir[38] != 0 || be.Uint64(dir[64:]) != 0 || be.Uint64(dir[72:]) != 0x8000 || be.Uint64(dir[80:]) != 1 {
		t.Error("wrong hash format or executable segment")
	}
	if !bytes.HasPrefix(dir[be.Uint32(dir[20:]):], []byte(hex.EncodeToString(id[:])+"\x00")) {
		t.Error("identifier does not match the program")
	}
	hashes := dir[be.Uint32(dir[16:]):]
	if n := (end + 4095) / 4096; be.Uint32(dir[28:]) != n || len(hashes) != int(n)*32 {
		t.Fatal("wrong number of hashes")
	}
	for off := uint32(0); off < end; off += 4096 {
		want := sha256.Sum256(data[off:min(off+4096, end)])
		if !bytes.Equal(hashes[:32], want[:]) {
			t.Fatalf("wrong page hash at %d", off)
		}
		hashes = hashes[32:]
	}
}

func TestMacWriteFailed(t *testing.T) {
	img := &Image{Machine: ARM64, Text: make([]byte, 4)}
	opts := ExeOptions{Darwin: true}
	for _, tt := range []struct {
		route string
		err   error
	}{
		{"WriteExecutable->writeMac->writeMacWithin.ExeWriteFailed", WriteExecutable(failingWriter{}, img, opts)},
		{"writeMacWithin.MacExecutableTooLarge", writeMacWithin(failingWriter{}, img, opts, 1)},
	} {
		appErr, ok := errors.FromError(tt.err)
		if !ok {
			t.Fatalf("expected *errors.Error, got %T", tt.err)
		}
		if !appErr.HasRoute(tt.route) {
			t.Errorf("route %s, want %s", appErr.Route(), tt.route)
		}
	}
}

func TestMacDebugSegment(t *testing.T) {
	for _, tt := range []struct {
		name  string
		empty bool
	}{{"empty", true}, {"functions", false}} {
		t.Run(tt.name, func(t *testing.T) {
			debug := debugProgram()
			debug.Darwin, debug.ARM64 = true, true
			if tt.empty {
				debug.Funcs = nil
			}
			img := &Image{Machine: ARM64, Text: make([]byte, 64), Debug: debug}
			var b bytes.Buffer
			if err := WriteExecutable(&b, img, ExeOptions{Darwin: true}); err != nil {
				t.Fatal(err)
			}
			f, err := macho.NewFile(bytes.NewReader(b.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			seg := f.Segment("__DWARF")
			if tt.empty {
				if seg != nil {
					t.Errorf("empty program has debug segment %+v", seg)
				}
				return
			}
			link := f.Segment("__LINKEDIT")
			if seg == nil || seg.Prot != 1 || seg.Maxprot != 1 || seg.Flag != 0 || seg.Filesz != 0x4000 || seg.Memsz != seg.Filesz ||
				seg.Offset != 0xc000 || seg.Addr != 0x100010000 || link == nil || seg.Offset+seg.Filesz != link.Offset || seg.Addr+seg.Memsz != link.Addr || f.Ncmd != 15 {
				t.Fatalf("debug segment %+v", seg)
			}
			for _, name := range []string{"__debug_abbrev", "__debug_info", "__debug_line", "__debug_frame"} {
				s := f.Section(name)
				if s == nil || s.Seg != "__DWARF" || s.Flags != 0x02000000 || s.Align != 3 || s.Offset%8 != 0 || s.Addr != seg.Addr+uint64(s.Offset)-seg.Offset {
					t.Errorf("debug section %s: %+v", name, s)
				}
			}
			got := functionsOf(t, f)
			start := f.Section("__text").Addr
			if got["main.add"] != [3]uint64{start, 5, 3} || got["main.use"] != [3]uint64{start + 8, 55, 7} {
				t.Errorf("functions at text base %#x: %+v", start, got)
			}
		})
	}
}

// The GOT follows the constants in the same segment. A single slot
// past the last byte of a page must move the entire writable segment.
func TestMacPageBoundaries(t *testing.T) {
	for _, tt := range []struct {
		name             string
		constants, slots int
		got, data        uint64
	}{
		{"empty", 0, 0, 0x8000, 0xc000},
		{"last two slots", 16368, 2, 0xbff0, 0xc000},
		{"another slot", 16368, 3, 0xbff0, 0x10000},
		{"rounded constants", 16369, 2, 0xbff8, 0x10000},
		{"one word over", 16384, 1, 0xc000, 0x10000},
		{"ninth slot crosses page", 16320, 9, 0xbfc0, 0x10000},
		{"one byte over", 16385, 0, 0xc008, 0x10000},
	} {
		t.Run(tt.name, func(t *testing.T) {
			img := &Image{Machine: ARM64, Text: make([]byte, 16384), ROData: make([]byte, tt.constants), Data: make([]byte, 65), BSS: 1}
			if tt.slots > 0 {
				img.Imports = []Import{{Names: make([]string, tt.slots)}}
			}
			l := LayoutOf(img, ExeOptions{Darwin: true})
			const base = 0x100000000
			for _, check := range []struct {
				section    Section
				addr, file uint64
			}{{Text, 0x4000, 0x4000}, {ROData, 0x8000, 0x8000}, {Data, tt.data, tt.data}, {BSS, tt.data + 128, 0}} {
				if got := l.Addr(check.section, 0); got != base+check.addr || l.file[check.section] != check.file {
					t.Errorf("section %v address %#x file %#x, want %#x and %#x", check.section, got, l.file[check.section], base+check.addr, check.file)
				}
			}
			for i := range max(1, tt.slots) {
				if got, want := l.MacImport(i), base+tt.got+uint64(8*i); got != want {
					t.Errorf("slot %d at %#x, want %#x", i, got, want)
				}
			}
		})
	}
}

// The sample has two pages of text including the headers, a page
// of constants, and one file page of data followed by zero fill.
func checkMacSegments(t *testing.T, f *macho.File, imports int, fileSize uint64) {
	t.Helper()
	for _, tt := range []struct {
		name                  string
		addr, size, off, file uint64
		prot, flags           uint32
	}{
		{"__PAGEZERO", 0, 0x100000000, 0, 0, 0, 0},
		{"__TEXT", 0x100000000, 0x8000, 0, 0x8000, 5, 0},
		{"__DATA_CONST", 0x100008000, 0x4000, 0x8000, 0x4000, 3, 0x10},
		{"__DATA", 0x10000c000, 0xc000, 0xc000, 0x4000, 3, 0},
		{"__LINKEDIT", 0x100018000, 0x4000, 0x10000, fileSize - 0x10000, 1, 0},
	} {
		seg := f.Segment(tt.name)
		if seg == nil || seg.Addr != tt.addr || seg.Memsz != tt.size || seg.Offset != tt.off || seg.Filesz != tt.file || seg.Prot != tt.prot || seg.Maxprot != tt.prot || seg.Flag != tt.flags {
			t.Errorf("segment %+v, want %+v", seg, tt)
			continue
		}
		for raw := seg.Raw()[72:]; len(raw) > 0; raw = raw[80:] {
			if !bytes.Equal(raw[56:64], make([]byte, 8)) || !bytes.Equal(raw[68:80], make([]byte, 12)) {
				t.Errorf("%s unexpected relocations or reserved fields: %x", tt.name, raw[:80])
			}
		}
	}
	if got := f.Section("__got"); got.Size != uint64(8*imports) || got.Offset != 0x8008 || got.Addr != 0x100008008 {
		t.Errorf("GOT %+v for %d imports", got, imports)
	}
}

// A load command always includes the terminating NUL, even when the
// last byte of the path falls on the end of a word.
func TestMacLoadPath(t *testing.T) {
	for _, tt := range []struct {
		kind        uint32
		path        string
		start, size int
	}{
		{0xe, "abc", 12, 16}, {0xe, "abcd", 12, 24},
		{0xc, "abcdefg", 24, 32}, {0xc, "abcdefgh", 24, 40},
	} {
		var f fileWriter
		f.macPath(tt.kind, tt.path)
		le := binary.LittleEndian
		if len(f.buf) != tt.size || int(le.Uint32(f.buf[4:])) != tt.size || int(le.Uint32(f.buf[8:])) != tt.start || !bytes.HasPrefix(f.buf[tt.start:], []byte(tt.path+"\x00")) {
			t.Errorf("path %q command %x, want offset %d and length %d", tt.path, f.buf, tt.start, tt.size)
		}
	}
}

// A final partial page gets a full hash slot. The header, CodeDirectory
// and NUL-terminated identifier together occupy 173 bytes.
func TestMacSignatureSize(t *testing.T) {
	for _, tt := range []struct{ end, pages uint64 }{
		{4095, 1}, {4096, 1}, {4097, 2}, {8192, 2},
	} {
		want := 173 + 32*tt.pages
		if got := macSignatureSize(tt.end); got != want {
			t.Errorf("signature after %d bytes: %d bytes, want %d", tt.end, got, want)
			continue
		}
		data := make([]byte, tt.end+want)
		id := sha256.Sum256(data[:tt.end])
		signMac(data, 0, tt.end, 0x8000)
		checkMacHashes(t, data, uint32(tt.end), id)
	}
}

func TestMacFileLimit(t *testing.T) {
	img := &Image{Machine: ARM64, Text: make([]byte, 16), Symbols: []Symbol{{Section: Text}, {Name: "main", Section: Text}}}
	opts := ExeOptions{Darwin: true}
	var b bytes.Buffer
	if err := WriteExecutable(&b, img, opts); err != nil {
		t.Fatal(err)
	}
	f, err := macho.NewFile(bytes.NewReader(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Symtab.Syms; len(got) != 1 || got[0].Name != "_main" {
		t.Fatalf("expected only the named symbol, got %+v", got)
	}
	size := uint64(b.Len())
	for _, tt := range []struct {
		limit uint64
		fits  bool
	}{{size - 1, false}, {size, true}, {size + 1, true}} {
		var out bytes.Buffer
		err := writeMacWithin(&out, img, opts, tt.limit)
		if tt.fits {
			if err != nil || !bytes.Equal(out.Bytes(), b.Bytes()) {
				t.Errorf("limit %d should fit %d bytes: %v", tt.limit, size, err)
			}
		} else if e, ok := errors.FromError(err); !ok {
			t.Errorf("limit %d: expected tagged error, got %v", tt.limit, err)
		} else if !e.HasRoute("writeMacWithin.MacExecutableTooLarge") || out.Len() != 0 {
			t.Errorf("limit %d: route %s, wrote %d bytes", tt.limit, e.Route(), out.Len())
		}
	}
}
