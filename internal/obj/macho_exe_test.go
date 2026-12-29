package obj

import (
	"bytes"
	"crypto/sha256"
	"debug/macho"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers native-arm64: VR-3461 VR-3462 VR-3463
func TestMacExecutable(t *testing.T) {
	for _, tt := range []struct {
		name    string
		imports []string
		rebase  []Address
		want    []byte
	}{
		{"no imports", nil, nil, []byte{0x11, 0}},
		{"both regions", []string{"exit", "getpid"}, []Address{{ROData, 0}, {Data, 128}},
			[]byte{0x11, 0x22, 0, 0x51, 0x23, 0x80, 1, 0x51, 0}},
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
			if f.Type != macho.TypeExec || f.Cpu != macho.CpuArm64 || f.Flags&0x200000 == 0 {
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
			for i, s := range img.Symbols {
				sym := f.Symtab.Syms[i]
				section := f.Sections[sym.Sect-1]
				if sym.Name != "_"+s.Name || sym.Value != l.Addr(s.Section, s.Offset) || section.Addr+s.Offset != sym.Value {
					t.Errorf("symbol %+v in %s for %+v", sym, section.Name, s)
				}
			}
			imports, err := f.ImportedSymbols()
			if err != nil {
				t.Fatal(err)
			}
			if len(imports) != len(tt.imports) {
				t.Fatalf("imports %v, want %v", imports, tt.imports)
			}
			for i, name := range imports {
				if name != "_"+tt.imports[i] || f.Section("__got").Addr+uint64(i)*8 != l.MacImport(i) {
					t.Errorf("slot %d: %s", i, name)
				}
			}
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
					if le.Uint32(raw[12:]) != opts.MinOS {
						t.Error("deployment version lost")
					}
				case lcDyldInfoOnly:
					off := le.Uint32(raw[8:])
					if !bytes.HasPrefix(data[off:], tt.want) {
						t.Errorf("rebase bytes %x, want %x", data[off:off+le.Uint32(raw[12:])], tt.want)
					}
				case lcSymtab:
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
			for _, cmd := range []uint32{lcMain, lcBuildVersion, lcDyldInfoOnly, lcLoadDylinker, lcLoadDylib, lcUUID, lcCodeSignature} {
				if !seen[cmd] {
					t.Fatalf("missing load command %#x", cmd)
				}
			}
			if end%16 != 0 || end != stringsEnd {
				t.Errorf("signature starts at %#x, want a 16-byte boundary after the string table ending at %#x", end, stringsEnd)
			}
			blank := bytes.Replace(data[:end], uuid, make([]byte, 16), 1)
			id := sha256.Sum256(blank)
			if !bytes.Equal(uuid, id[:16]) {
				t.Fatalf("UUID %x, want %x", uuid, id[:16])
			}
			checkMacHashes(t, data, end, id)
		})
	}
}

func checkMacHashes(t *testing.T, data []byte, end uint32, id [32]byte) {
	t.Helper()
	be := binary.BigEndian
	sig := data[end:]
	if be.Uint32(sig) != 0xfade0cc0 || be.Uint32(sig[8:]) != 1 {
		t.Fatal("expected a single signature blob")
	}
	dir := sig[be.Uint32(sig[16:]):]
	if be.Uint32(dir) != 0xfade0c02 || be.Uint32(dir[12:]) != 0x20002 || be.Uint32(dir[32:]) != end || dir[39] != 12 {
		t.Fatal("invalid ad hoc code directory")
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
			if seg == nil || seg.Prot != 1 || seg.Filesz == 0 || seg.Offset+seg.Filesz != f.Segment("__LINKEDIT").Offset {
				t.Fatalf("debug segment %+v", seg)
			}
			for _, name := range []string{"__debug_abbrev", "__debug_info", "__debug_line", "__debug_frame"} {
				s := f.Section(name)
				if s == nil || s.Seg != "__DWARF" || s.Flags != 0x02000000 || s.Align != 3 || s.Offset%8 != 0 {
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
