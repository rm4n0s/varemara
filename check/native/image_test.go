package native

import (
	stdelf "debug/elf"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// TestPlaces links an object file that the test writes: where every name lies, and
// what each kind of relocation puts into the bytes, up to the numbers that do not
// fit any more.
// covers native: VR-1996
func TestPlaces(t *testing.T) {
	const local, global = stdelf.STB_LOCAL, stdelf.STB_GLOBAL
	// .text has 16 bytes and lies at 0x400000, .data has 8 at multiples of 32, and
	// .debug is not loaded.
	object := func() *testbuild.ELF {
		m := testbuild.NewELF(stdelf.ET_REL)
		progbits, alloc := uint32(stdelf.SHT_PROGBITS), uint64(stdelf.SHF_ALLOC)
		m.Section(".text", stdelf.Section64{Type: progbits, Flags: alloc, Addralign: 0}, make([]byte, 16))
		m.Section(".debug", stdelf.Section64{Type: progbits, Addralign: 1}, make([]byte, 4))
		m.Section(".data", stdelf.Section64{Type: progbits, Flags: alloc, Addralign: 32}, make([]byte, 8))
		m.Section(".symtab", stdelf.Section64{Type: uint32(stdelf.SHT_SYMTAB), Addralign: 8, Link: 5}, nil)
		m.Section(".strtab", stdelf.Section64{Type: uint32(stdelf.SHT_STRTAB), Addralign: 1}, nil)
		m.Symbol("f", global, stdelf.STT_FUNC, 1, 4, 3)
		m.Symbol("x", global, stdelf.STT_OBJECT, 3, 2, 6)
		m.Symbol("far", global, stdelf.STT_NOTYPE, stdelf.SHN_UNDEF, 0, 0)
		m.Symbol("more", global, stdelf.STT_NOTYPE, stdelf.SHN_UNDEF, 0, 0)
		m.Symbol("five", global, stdelf.STT_NOTYPE, stdelf.SHN_ABS, 5, 0)
		m.Symbol("", local, stdelf.STT_SECTION, 3, 0, 0)
		m.Symbol("in.c", local, stdelf.STT_FILE, stdelf.SHN_ABS, 0, 0)
		m.Symbol("f", local, stdelf.STT_FUNC, 1, 9, 1)
		return m
	}
	in := func(section uint32, m *testbuild.ELF) *testbuild.ELF {
		m.Section(".rela", stdelf.Section64{Type: uint32(stdelf.SHT_RELA), Addralign: 8, Link: 5, Info: section}, nil)
		return m
	}
	link := func(m *testbuild.ELF) (*Image, string) {
		f, err := elf.Read(m.Bytes(t))
		if err != nil {
			t.Fatal(err)
		}
		img, err := NewImage(f)
		if err != nil {
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			return nil, fmt.Sprintf("%s %v", appErr.Tag, appErr.Metadata)
		}
		return img, ""
	}

	m := in(1, object())
	m.Reloc(0, 2, stdelf.R_X86_64_64, 1)
	m = in(2, m)
	m.Reloc(0, 2, stdelf.R_X86_64_GOTPCREL, 1) // of what is not loaded
	img, why := link(m)
	if why != "" {
		t.Fatal(why)
	}
	for _, c := range []struct {
		name  string
		at    uint64
		ok    bool
		bytes string
	}{
		{"f", 0x400004, true, "000000 true"},
		{"x", 0x400062, true, "000000000000 true"},
		{"far", 0x4000b0, true, " false"},
		{"more", 0x400100, true, " false"},
		{"five", 5, true, " false"},
		{"in.c", 0, false, " false"},
		{"", 0, false, " true"},
	} {
		at, ok := img.Address(c.name)
		b, have := img.Bytes(c.name)
		if text := fmt.Sprintf("%x %t", b, have); at != c.at || ok != c.ok || text != c.bytes {
			t.Errorf("%q lies at %#x %t with the bytes %s", c.name, at, ok, text)
		}
	}

	// The places of the linker. x lies 0x5e behind f and 0x62 behind the start.
	for _, c := range []struct {
		name   string
		offset uint64
		symbol uint32
		kind   stdelf.R_X86_64
		add    int64
		want   string // the bytes of .text, or the error
	}{
		{"an address", 8, 2, stdelf.R_X86_64_64, 1, "00 00 00 00 00 00 00 00 63 00 40 00 00 00 00 00"},
		{"an address that is a byte too long", 9, 2, stdelf.R_X86_64_64, 0, "NotLinked map[offset:9 section:.text symbol:x type:R_X86_64_64]"},
		{"an address above 32 bits", 8, 2, stdelf.R_X86_64_64, 1 << 40, "00 00 00 00 00 00 00 00 62 00 40 00 00 01 00 00"},
		{"an address of another section", 0, 6, stdelf.R_X86_64_64, 0, "60 00 40 00 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a distance", 12, 2, stdelf.R_X86_64_PC32, -4, "00 00 00 00 00 00 00 00 00 00 00 00 52 00 00 00"},
		{"a call", 12, 2, stdelf.R_X86_64_PLT32, -4, "00 00 00 00 00 00 00 00 00 00 00 00 52 00 00 00"},
		{"a distance that is a byte too long", 13, 2, stdelf.R_X86_64_PC32, -4, "NotLinked map[offset:13 section:.text symbol:x type:R_X86_64_PC32]"},
		{"the largest distance", 0, 1, stdelf.R_X86_64_PC32, 1<<31 - 1 - 4, "ff ff ff 7f 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a distance that is too large", 0, 1, stdelf.R_X86_64_PC32, 1<<31 - 4, "NotLinked map[offset:0 section:.text symbol:f type:R_X86_64_PC32]"},
		{"the largest distance backwards", 0, 1, stdelf.R_X86_64_PC32, -1<<31 - 4, "00 00 00 80 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a distance backwards that is too large", 0, 1, stdelf.R_X86_64_PC32, -1<<31 - 5, "NotLinked map[offset:0 section:.text symbol:f type:R_X86_64_PC32]"},
		{"32 bits", 0, 5, stdelf.R_X86_64_32, 0, "05 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"the largest number of 32 bits", 0, 5, stdelf.R_X86_64_32, 1<<32 - 6, "ff ff ff ff 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a number that is too large for 32 bits", 0, 5, stdelf.R_X86_64_32, 1<<32 - 5, "NotLinked map[offset:0 section:.text symbol:five type:R_X86_64_32]"},
		{"0 in 32 bits", 0, 5, stdelf.R_X86_64_32, -5, "00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a number below 0 for 32 bits without a sign", 0, 5, stdelf.R_X86_64_32, -6, "NotLinked map[offset:0 section:.text symbol:five type:R_X86_64_32]"},
		{"the largest number of 32 bits with a sign", 0, 5, stdelf.R_X86_64_32S, 1<<31 - 6, "ff ff ff 7f 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a number that is too large for 32 bits with a sign", 0, 5, stdelf.R_X86_64_32S, 1<<31 - 5, "NotLinked map[offset:0 section:.text symbol:five type:R_X86_64_32S]"},
		{"the smallest number of 32 bits with a sign", 0, 5, stdelf.R_X86_64_32S, -1<<31 - 5, "00 00 00 80 00 00 00 00 00 00 00 00 00 00 00 00"},
		{"a number that is too small for 32 bits with a sign", 0, 5, stdelf.R_X86_64_32S, -1<<31 - 6, "NotLinked map[offset:0 section:.text symbol:five type:R_X86_64_32S]"},
		{"a number of 16 bits", 0, 5, stdelf.R_X86_64_16, 0, "NotLinked map[offset:0 section:.text symbol:five type:R_X86_64_16]"},
		{"the name of a source file", 0, 7, stdelf.R_X86_64_64, 0, "NotLinked map[offset:0 section:.text symbol:in.c type:R_X86_64_64]"},
	} {
		m := in(1, object())
		m.Reloc(c.offset, c.symbol, c.kind, c.add)
		img, got := link(m)
		if got == "" {
			got = fmt.Sprintf("% x", img.bytes[section(img.File, ".text")])
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestBytes asks for the bytes of names at the edges of their sections.
// covers native: VR-1996
func TestBytes(t *testing.T) {
	m := testbuild.NewELF(stdelf.ET_EXEC)
	alloc := uint64(stdelf.SHF_ALLOC)
	m.Section(".text", stdelf.Section64{Type: uint32(stdelf.SHT_PROGBITS), Flags: alloc, Addr: 0x400000, Addralign: 1}, []byte{1, 2, 3, 4})
	m.Section(".bss", stdelf.Section64{Type: uint32(stdelf.SHT_NOBITS), Flags: alloc, Addr: 0x401000, Size: 8, Addralign: 1}, nil)
	m.Section(".symtab", stdelf.Section64{Type: uint32(stdelf.SHT_SYMTAB), Addralign: 8, Link: 4}, nil)
	m.Section(".strtab", stdelf.Section64{Type: uint32(stdelf.SHT_STRTAB), Addralign: 1}, nil)
	list := []struct {
		name     string
		section  stdelf.SectionIndex
		at, size uint64
		want     string
	}{
		{"all", 1, 0x400000, 4, "01020304 true"},
		{"last", 1, 0x400003, 1, "04 true"},
		{"end", 1, 0x400004, 0, " true"},
		{"over", 1, 0x400003, 2, " false"},
		{"behind", 1, 0x400005, 0, " false"},
		{"before", 1, 0x3fffff, 2, " false"},
		{"zeros", 2, 0x401000, 8, " false"},
		{"nothing", 2, 0x401000, 0, " false"},
		{"number", stdelf.SHN_ABS, 0x400000, 1, " false"},
	}
	for _, c := range list {
		m.Symbol(c.name, stdelf.STB_GLOBAL, stdelf.STT_OBJECT, c.section, c.at, c.size)
	}
	f, err := elf.Read(m.Bytes(t))
	if err != nil {
		t.Fatal(err)
	}
	img, err := NewImage(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		b, ok := img.Bytes(c.name)
		if got := fmt.Sprintf("%x %t", b, ok); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// TestAllLayouts gives the validator each struct of SPEC §21 as it is there, and
// then with one more field. The shapes of the slices and of the dynamic arrays are
// what the lowered form says of them.
// covers native: VR-1984
func TestAllLayouts(t *testing.T) {
	sizes := map[string]int{"word": 8, "uint8": 1, "bool": 1, "float32": 4, "float64": 8, "Slice": 24}
	aligns := map[string]int{"word": 8, "uint8": 1, "bool": 1, "float32": 4, "float64": 8, "Slice": 8}
	all := map[string]string{}
	for _, l := range layouts() {
		all[l.name] = l.fields
	}
	var text strings.Builder
	fmt.Fprint(&text, "type words size 24 align 8 slice int64 {\n\tdata *int64 at 0\n\tlen int64 at 8\n\tcap int64 at 16\n}\n")
	var write func(name string)
	write = func(name string) {
		if sizes[name] != 0 {
			return
		}
		at, align, fields := 0, 1, ""
		for i, f := range strings.Fields(all[name]) {
			write(f)
			typ := f
			switch f {
			case "word":
				typ = []string{"ptr", "int64", "uint64", "*int8", "func() void"}[i%5]
			case "Slice":
				typ = "words"
			}
			at = (at + aligns[f] - 1) / aligns[f] * aligns[f]
			fields += fmt.Sprintf("\tf%d %s at %d\n", i, typ, at)
			at, align = at+sizes[f], max(align, aligns[f])
		}
		sizes[name], aligns[name] = (at+align-1)/align*align, align
		fmt.Fprintf(&text, "type %s size %d align %d {\n%s}\n", name, sizes[name], align, fields)
	}
	for _, l := range layouts() {
		if l.name != "Slice" && l.name != "Dynamic" {
			write(l.name)
		}
	}
	good := text.String()
	wrong := func(text string) []string {
		p, err := lowered.Read([]byte("varemara lowered 2\nfile 1 \"x\"\n" + text + fmt.Sprintf("end %d 0 0 0\n", strings.Count("\n"+text, "\ntype "))))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Fatalf("%v: %v\n%s", err, appErr.Metadata, text)
		}
		return wrongLayouts(p)
	}
	if list := wrong(good); len(list) != 0 {
		t.Errorf("the layouts of SPEC §21 are wrong:\n%s", strings.Join(list, "\n"))
	}
	for _, l := range layouts() {
		if l.name == "Slice" || l.name == "Dynamic" {
			continue
		}
		if slices.ContainsFunc(layouts(), func(other layout) bool { return slices.Contains(strings.Fields(other.fields), l.name) }) {
			continue // another struct has it as a field
		}
		bad := strings.Replace(good, "type "+l.name+" size ", "type Old"+l.name+" size ", 1) + "type " + l.name + " size 4 align 4 {\n\ta int32 at 0\n}\n"
		want := fmt.Sprintf("the struct %s has the fields int32, and SPEC §21 gives it %s", l.name, l.fields)
		if list := wrong(bad); !slices.Equal(list, []string{want}) {
			t.Errorf("%q", list)
		}
	}
	// The fields are right, and the struct has no room between them.
	list := wrong("type Interface size 16 align 1 packed {\n\ta ptr at 0\n\tb ptr at 8\n}\n")
	if want := []string{"the struct Interface has the fields word word, and SPEC §21 gives it word word"}; !slices.Equal(list, want) {
		t.Errorf("%q", list)
	}
	// A dynamic array stands where a slice does.
	list = wrong("type words size 32 align 8 dynamic int64 {\n\tdata *int64 at 0\n\tlen int64 at 8\n\tcap int64 at 16\n\tallocator int64 at 24\n}\n" +
		"type runtime_ReflFunc size 80 align 8 {\n\ta words at 0\n\tb words at 32\n\tc uint8 at 64\n\td int64 at 72\n}\n")
	if want := []string{"the struct runtime_ReflFunc has the fields Dynamic Dynamic uint8 word, and SPEC §21 gives it Slice Slice uint8 word"}; !slices.Equal(list, want) {
		t.Errorf("%q", list)
	}
}

// TestCount counts functions and tables, and asks whether everything is shown.
func TestCount(t *testing.T) {
	function := func(name, extern, export string) *lowered.Function {
		return &lowered.Function{Name: name, Extern: extern, Export: export}
	}
	shown := func() *Report {
		return &Report{Entries: 1, EntriesShown: 1, outside: []string{"z", "b", "z"},
			Functions: []Verdict{{Function: function("a", "", ""), Shown: true}, {Function: function("c", "puts", ""), Taken: true},
				{Function: function("d", "give", ""), Taken: true}, {Function: function("e", "", "give"), Shown: true}, {Function: function("f", "", ""), Taken: true}},
			Tables: []Table{{Shown: true}, {Shown: true}, {Shown: true}}}
	}
	for _, c := range []struct {
		name   string
		change func(r *Report)
		want   string
	}{
		{"all", func(r *Report) {}, "true: 2 of 2 functions, 3 of 3 tables, taken [b f puts z]"},
		{"nothing", func(r *Report) { *r = Report{} }, "true: 0 of 0 functions, 0 of 0 tables, taken []"},
		{"a function that is not shown", func(r *Report) { r.Functions[0].Shown = false }, "false: 1 of 2 functions, 3 of 3 tables, taken [b f puts z]"},
		{"a table that is not shown", func(r *Report) { r.Tables[1].Shown = false }, "false: 2 of 2 functions, 2 of 3 tables, taken [b f puts z]"},
		{"a start that is not shown", func(r *Report) { r.EntriesShown = 0 }, "false: 2 of 2 functions, 3 of 3 tables, taken [b f puts z]"},
		{"a problem", func(r *Report) { r.Problems = []string{"x"} }, "false: 2 of 2 functions, 3 of 3 tables, taken [b f puts z]"},
		{"no body for the exported one", func(r *Report) { r.Functions = r.Functions[:3] }, "true: 1 of 1 functions, 3 of 3 tables, taken [b give puts z]"},
	} {
		r := shown()
		c.change(r)
		all, right, taken := r.Count()
		tables, tablesRight := r.CountTables()
		if got := fmt.Sprintf("%t: %d of %d functions, %d of %d tables, taken %v", r.Shown(), right, all, tablesRight, tables, taken); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
