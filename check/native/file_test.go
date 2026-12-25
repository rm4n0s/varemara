package native

import (
	stdelf "debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// An edit is a file whose bytes are changed.
type edit struct {
	t   *testing.T
	f   *elf.File // as it was
	raw []byte
}

// at is the place in the file of a byte of the name.
func (e *edit) at(name string, offset int) int {
	s := e.f.Symbol(name)
	if s == nil || s.Section == nil || s.Section.Bytes == nil {
		e.t.Fatalf("the file has no bytes for %s", name)
	}
	return int(s.Section.Offset+s.Value-s.Section.Addr) + offset
}

func (e *edit) put(at int, size int, v uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], v)
	copy(e.raw[at:at+size], b[:])
}

func (e *edit) get(at int) uint64 { return binary.LittleEndian.Uint64(e.raw[at:]) }

// segment is the place of the entry of a segment in the table of the file: the
// type is at 0, the flags at 4, the place in the file at 8, the address at 16,
// the sizes at 32 and 40.
func (e *edit) segment(kind stdelf.ProgType, flags stdelf.ProgFlag) int {
	for i, p := range e.f.Segments {
		if p.Type == kind && p.Flags == flags {
			return int(e.get(32)) + i*segmentSize
		}
	}
	e.t.Fatalf("the file has no segment %s %s", kind, flags)
	return 0
}

// section is the place of the entry of a section in the table of the file: the
// flags are at 8, the address at 16, the place in the file at 24, the size at 32.
func (e *edit) section(name string) int {
	i := slices.IndexFunc(e.f.Sections, func(s *elf.Section) bool { return s.Name == name })
	return int(e.get(40)) + i*sectionSize
}

// symbol is the place of a name in the table of the names: its text is at 0,
// the kind at 4, the section at 6, the address at 8, the size at 16.
func (e *edit) symbol(name string) int {
	i := slices.IndexFunc(e.f.Sections, func(s *elf.Section) bool { return s.Name == ".symtab" })
	return int(e.f.Sections[i].Offset) + e.f.Symbol(name).Index*24
}

// section is the section with the name.
func section(f *elf.File, name string) *elf.Section {
	return f.Sections[slices.IndexFunc(f.Sections, func(s *elf.Section) bool { return s.Name == name })]
}

// says reads the changed file and returns what the validator says of it.
func (e *edit) says(p *lowered.Program, o Options) []string {
	file, err := elf.Read(e.raw)
	if err != nil {
		e.t.Fatal(err)
	}
	img, err := NewImage(file)
	if err != nil {
		e.t.Fatal(err)
	}
	r := Check(p, img, o)
	var list []string
	for i := range r.Functions {
		if v := &r.Functions[i]; !v.Shown && !v.Taken {
			list = append(list, v.Function.Text+": "+v.String())
		}
	}
	for _, table := range r.Tables {
		if !table.Shown {
			list = append(list, table.Name+": "+table.Why)
		}
	}
	list = append(list, r.Problems...)
	if (len(list) == 0) != r.Shown() {
		e.t.Errorf("the report has %d messages, and Shown is %t", len(list), r.Shown())
	}
	return list
}

func demand(t *testing.T, list []string, why string) {
	t.Helper()
	if !slices.ContainsFunc(list, func(s string) bool { return strings.Contains(s, why) }) {
		t.Errorf("no message has %q:\n%s", why, strings.Join(list, "\n"))
	}
}

// TestFile changes one thing after the other in the file of a program, and
// demands that the validator says what.
func TestFile(t *testing.T) {
	testbuild.NeedNative(t)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("testdata", "whole"))
	p, img := read(t, b.Lowered, b.Native)
	raw, err := os.ReadFile(b.Native)
	if err != nil {
		t.Fatal(err)
	}
	good := &edit{t, img.File, slices.Clone(raw)}
	if list := good.says(p, Options{Base: 0x400000}); len(list) > 0 {
		t.Fatalf("the program is not shown:\n%s", strings.Join(list, "\n"))
	}
	start := p.Function("runtime_rt0")
	for _, c := range []struct {
		name   string
		change func(e *edit)
		why    string
	}{
		{"a byte of a string", func(e *edit) { e.raw[e.at("str_4_data", 0)] ^= 0x20 }, "str_4_data: byte 0 is"},
		{"a start value", func(e *edit) { e.raw[e.at("main_limit", 1)] = 0 }, "main_limit: byte 1 is 0x00, and in the lowered form 0xff"},
		{"the address of a string", func(e *edit) { e.put(e.at("main_names", 16), 8, e.get(e.at("main_names", 0))) }, "main_names: byte 16 is"},
		{"the address of a variable", func(e *edit) { e.raw[e.at("main_limits", 8)] += 4 }, "main_limits: byte 8 is"},
		{"the function of a table", func(e *edit) { e.raw[e.at("itab_2", 16)] += 16 }, "itab_2: byte 16 is"},
		{"the line of a function", func(e *edit) { e.raw[e.at("main_twice_step", 48)]++ }, "main_twice_step: byte 48 is"},
		{"the size of a table", func(e *edit) { e.put(e.symbol("main_limits")+16, 8, 8) }, "main_limits: it has 8 bytes, and the lowered form 16"},
		{"a table at an odd address", func(e *edit) { e.raw[e.symbol("main_limits")+8]++ }, "main_limits: it lies at"},
		{"a constant that can be written to", func(e *edit) {
			copy(e.raw[e.symbol("main_twice_step")+6:], e.raw[e.symbol("main_names")+6:][:10])
		}, "main_twice_step: nothing may write to it, and it lies in the section .data"},
		{"a variable that cannot be written to", func(e *edit) {
			copy(e.raw[e.symbol("main_limits")+6:], e.raw[e.symbol("main_twice_step")+6:][:10])
		}, "main_limits: the program may write to it, and it lies in the section .rodata"},
		{"data in the code", func(e *edit) { copy(e.raw[e.symbol("main_limits")+6:], e.raw[e.symbol("main_twice")+6:][:10]) }, "main_limits: it lies in the section .text"},
		{"no zeros for a variable", func(e *edit) { e.put(e.symbol("main_big")+8, 8, e.f.Symbol("main_big").Value+1<<20) }, "main_big lies outside its section .bss"},
		{"the address in a call", func(e *edit) {
			call := slices.Index(must(img.Bytes("main_main")), 0xe8)
			e.raw[e.at("main_main", call+1)] ^= 0x10
		}, "main.main: not shown: block"},
		{"code in the data", func(e *edit) { copy(e.raw[e.symbol("main_twice")+6:], e.raw[e.symbol("main_names")+6:][:10]) }, "the code of main_twice lies in the section .data"},
		{"code that can be written to", func(e *edit) { e.raw[e.segment(stdelf.PT_LOAD, stdelf.PF_R|stdelf.PF_X)+4] = 7 }, "can be written to and run"},
		{"constants that can be written to", func(e *edit) { e.raw[e.segment(stdelf.PT_LOAD, stdelf.PF_R)+4] = 6 }, "the section .rodata can be read and written to where it is loaded, and should be one that can be read"},
		{"constants that can be run", func(e *edit) { e.raw[e.segment(stdelf.PT_LOAD, stdelf.PF_R)+4] = 5 }, "the section .rodata can be read and run where it is loaded"},
		{"variables that cannot be written to", func(e *edit) { e.raw[e.segment(stdelf.PT_LOAD, stdelf.PF_R|stdelf.PF_W)+4] = 4 }, "the section .data can be read where it is loaded"},
		{"a stack that can be run", func(e *edit) { e.raw[e.segment(stdelf.PT_GNU_STACK, stdelf.PF_R|stdelf.PF_W)+4] = 7 }, "the stack can be run"},
		{"nothing of the stack", func(e *edit) {
			e.put(e.segment(stdelf.PT_GNU_STACK, stdelf.PF_R|stdelf.PF_W), 4, uint64(stdelf.PT_NOTE))
		}, "the file does not say that the stack cannot be run"},
		{"another kind of segment", func(e *edit) {
			e.put(e.segment(stdelf.PT_GNU_STACK, stdelf.PF_R|stdelf.PF_W), 4, uint64(stdelf.PT_INTERP))
		}, "a segment of the type PT_INTERP"},
		{"other bytes are loaded", func(e *edit) { e.raw[e.segment(stdelf.PT_LOAD, stdelf.PF_R)+9] += 0x10 }, "the section .rodata is loaded from other bytes than its own"},
		{"too little is loaded", func(e *edit) { e.put(e.segment(stdelf.PT_LOAD, stdelf.PF_R|stdelf.PF_X)+40, 8, 0x100) }, "the end of the section .text is not loaded"},
		{"bytes of the file for zeros", func(e *edit) {
			at := e.segment(stdelf.PT_LOAD, stdelf.PF_R|stdelf.PF_W)
			e.put(at+32, 8, e.get(at+40))
		}, "the section .bss is not zero where it is loaded"},
		{"two segments at one place", func(e *edit) {
			e.put(e.segment(stdelf.PT_LOAD, stdelf.PF_R|stdelf.PF_X)+40, 8, 0x1000000)
		}, "lie over each other"},
		{"another entry", func(e *edit) { e.raw[24] += 2 }, "the program starts at"},
		{"another function at the start", func(e *edit) {
			call := slices.Index(must(img.Bytes("_start")), 0xe8)
			e.raw[e.at("_start", call+1)] ^= 0x10
		}, "_start does not call " + start.Text},
		{"bytes between two functions", func(e *edit) {
			s := e.f.Symbol("main_square_area")
			e.raw[e.at("main_square_area", int(s.Size))] = 0x90
		}, "of the section .text belongs to no name and is 0x90"},
		{"bytes between two sections", func(e *edit) { e.raw[section(e.f, ".text").Offset-1] = 1 }, "of the file belongs to no section and is 0x01"},
		{"a function with two names", func(e *edit) {
			copy(e.raw[e.symbol("main_twice")+4:], e.raw[e.symbol("main_square_area")+4:][:20])
		}, "lie over each other"},
		{"one name twice", func(e *edit) { copy(e.raw[e.symbol("vr_memcmp"):], e.raw[e.symbol("vr_memzero"):][:4]) }, "the name vr_memzero stands for two things"},
		{"a name that is a number", func(e *edit) { e.put(e.symbol("vr_memcmp")+6, 2, uint64(stdelf.SHN_ABS)) }, "the name vr_memcmp is a number and no address"},
		{"a section with another right", func(e *edit) { e.raw[e.section(".rodata")+8] |= 1 }, "the section .rodata may be used in another way than its name says"},
		{"a section with another flag", func(e *edit) { e.raw[e.section(".rodata")+8] |= 0x10 }, "the section .rodata has flags that the backend does not write"},
		{"a section of another type", func(e *edit) { e.raw[e.section(".rodata")+4] = 14 }, "the section .rodata is of the type SHT_INIT_ARRAY"},
		{"a section that is not loaded", func(e *edit) { e.raw[e.section(".rodata")+19]++ }, "the section .rodata is not loaded"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := &edit{t, img.File, slices.Clone(raw)}
			c.change(e)
			demand(t, e.says(p, Options{}), c.why)
		})
	}
	t.Run("another base", func(t *testing.T) {
		demand(t, good.says(p, Options{Base: 0x100000}), "the file lies at 0x400000, and -base says 0x100000")
	})
	t.Run("no such entry", func(t *testing.T) { demand(t, good.says(p, Options{Entry: "start32"}), "the file has no code start32") })
	t.Run("a word of 32 bits", func(t *testing.T) {
		short := *p
		short.Word = 4
		demand(t, Check(&short, img, Options{}).Problems, "the lowered form is that of a processor whose word has 32 bits")
	})
	t.Run("a section with another name", func(t *testing.T) {
		e := &edit{t, img.File, slices.Clone(raw)}
		names := section(e.f, ".shstrtab")
		at := int(names.Offset) + strings.Index(string(names.Bytes), ".rodata")
		e.raw[at+1] = 'R'
		demand(t, e.says(p, Options{}), "the section .Rodata is none that the backend writes")
	})
}

// TestLayouts gives the validator a lowered form with another layout for a
// struct of SPEC §21.
// covers: VR-1984
func TestLayouts(t *testing.T) {
	const low = "varemara lowered 2\nfile 1 \"x\"\ntype String size 16 align 8 builtin {\n\tdata *uint8 at 0\n\tlen int64 at 8\n}\n" +
		"type runtime_Tag size 40 align 8 {\n\tName String at 0\n\tFunc String at 16\n\tPkg ptr at 32\n}\nend 2 0 0 0\n"
	p, err := lowered.Read([]byte(low))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	list := wrongLayouts(p)
	const want = "the struct runtime_Tag has the fields String String word, and SPEC §21 gives it String String String"
	if len(list) != 1 || list[0] != want {
		t.Errorf("%q", list)
	}
}

// TestObject changes the object file of a program with C files.
func TestObject(t *testing.T) {
	testbuild.NeedNative(t)
	testbuild.NeedTools(t, "gcc")
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join(testbuild.Root(t), "testdata", "run", "12.1-clib"))
	p, img := read(t, b.Lowered, b.Native)
	raw, err := os.ReadFile(b.Native)
	if err != nil {
		t.Fatal(err)
	}
	if !img.File.Object {
		t.Fatal("the native backend wrote no object file")
	}
	good := &edit{t, img.File, slices.Clone(raw)}
	if list := good.says(p, Options{}); len(list) > 0 {
		t.Fatalf("the program is not shown:\n%s", strings.Join(list, "\n"))
	}
	// The table of the relocations has the place at 0, the kind at 8, the name
	// at 12 and what is added at 16.
	relocs := func(e *edit, name string) int { return int(section(e.f, ".rela"+name).Offset) }
	for _, c := range []struct {
		name   string
		change func(e *edit)
		why    string
	}{
		{"an address in a table", func(e *edit) { e.raw[relocs(e, ".data.rel.ro")+16]++ }, "in the lowered form"},
		{"another name in a table", func(e *edit) { e.raw[relocs(e, ".data.rel.ro")+12] ^= 1 }, "in the lowered form"},
		{"an address in the code", func(e *edit) { e.raw[relocs(e, ".text")+16]++ }, "not shown: block"},
		{"another name in the code", func(e *edit) { e.raw[relocs(e, ".text")+12] ^= 1 }, "not shown: block"},
		{"a start that nobody can call", func(e *edit) { e.raw[e.symbol("runtime_rt0")+4] &= 0xf }, "its name cannot be used from outside"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := &edit{t, img.File, slices.Clone(raw)}
			c.change(e)
			demand(t, e.says(p, Options{}), c.why)
		})
	}
}

// TestKernel compares the kernel of the examples as an executable that the
// native backend writes, with its own entry and address.
func TestKernel(t *testing.T) {
	testbuild.NeedNative(t)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join(testbuild.Root(t), "examples", "kernel"),
		"-target", "freestanding/amd64", "-entry", "start32", "-base", "0x100000")
	p, img := read(t, b.Lowered, b.Native)
	e := &edit{t, img.File, img.File.Raw}
	if list := e.says(p, Options{Entry: "start32", Base: 0x100000}); len(list) > 0 {
		t.Fatalf("the kernel is not shown:\n%s", strings.Join(list, "\n"))
	}
	demand(t, e.says(p, Options{}), "-entry was not given")
	demand(t, e.says(p, Options{Entry: "start64"}), "and start64 lies at")

	// Built with -cover, it has names for its counters.
	b = testbuild.Build(t, testbuild.Compiler(t), filepath.Join(testbuild.Root(t), "examples", "kernel"),
		"-target", "freestanding/amd64", "-entry", "start32", "-base", "0x100000", "-cover")
	p, img = read(t, b.Lowered, b.Native)
	o := Options{Entry: "start32", Base: 0x100000}
	good := &edit{t, img.File, img.File.Raw}
	if list := good.says(p, o); len(list) > 0 {
		t.Fatalf("the kernel with counters is not shown:\n%s", strings.Join(list, "\n"))
	}
	for _, c := range []struct {
		name, symbol, why string
		change            func(raw []byte, at int)
	}{
		{"the start of the counters", "vr_cover_start", "the name vr_cover_start does not stand for the address", func(raw []byte, at int) { raw[at+8] += 8 }},
		{"their end", "vr_cover_end", "the name vr_cover_end does not stand for the address", func(raw []byte, at int) { raw[at+8] -= 8 }},
		{"a name for this file alone", "vr_cover_table", "the name vr_cover_table of runtime_cover_positions cannot be used from outside", func(raw []byte, at int) { raw[at+4] &= 15 }},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := &edit{t, img.File, slices.Clone(img.File.Raw)}
			c.change(x.raw, x.symbol(c.symbol))
			demand(t, x.says(p, o), c.why)
		})
	}
}
