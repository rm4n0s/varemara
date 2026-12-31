package dwarf

import (
	"bytes"
	"debug/dwarf"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// textBase is where the tests put the section .text.
const textBase = 0x401000

// sample is a program of three functions: two with lines and a frame, and one
// that the compiler wrote.
func sample() *Program {
	return &Program{
		Producer: "varemara test",
		Name:     "m/main.vare",
		Files:    []string{"m/main.vare", "std/fmt/print.vare", "m/unused.vare"},
		Funcs: []Func{
			{
				Name: "fmt.Println", File: 1, Line: 40, Low: 0x80, High: 0xd0,
				Lines: []Line{
					{Off: 0x80, File: 1, Line: 40},
					{Off: 0x88, File: 1, Line: 41, BodyStart: true},
					{Off: 0xa0, File: 1, Line: 400},
					{Off: 0xb0, File: 0, Line: 7},
				},
				Frame: []FrameChange{{0x80, RuleEntry}, {0x81, RulePushed}, {0x84, RuleFramed}, {0xc8, RuleEntry}, {0xc9, RuleFramed}},
			},
			{
				Name: "main.main", File: 0, Line: 3, Low: 0x10, High: 0x60,
				Lines: []Line{
					{Off: 0x10, File: 0, Line: 3},
					{Off: 0x18, File: 0, Line: 4, BodyStart: true},
					{Off: 0x30, File: 0, Line: 4},
					{Off: 0x40, File: 0, Line: 1000},
				},
				Frame: []FrameChange{{0x10, RuleEntry}, {0x11, RulePushed}, {0x14, RuleFramed}},
			},
			{Name: "vr_glue", File: -1, Low: 0xe0, High: 0xf0},
		},
	}
}

func sections(t *testing.T, p *Program) map[string]Section {
	t.Helper()
	out := map[string]Section{}
	for _, s := range Write(p) {
		out[s.Name] = s
	}
	for _, name := range []string{AbbrevSection, InfoSection, LineSection, FrameSection} {
		if _, ok := out[name]; !ok {
			t.Fatalf("no section %s", name)
		}
	}
	return out
}

// open reads the sections with the package of Go that reads DWARF.
func open(t *testing.T, p *Program) *dwarf.Data {
	t.Helper()
	s := sections(t, p)
	d, err := dwarf.New(s[AbbrevSection].Data, nil, nil, s[InfoSection].Resolve(textBase), s[LineSection].Resolve(textBase), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLEB128(t *testing.T) {
	tests := []struct {
		u    uint64
		want []byte
	}{
		{0, []byte{0}},
		{2, []byte{2}},
		{127, []byte{127}},
		{128, []byte{0x80, 1}},
		{624485, []byte{0xe5, 0x8e, 0x26}},
	}
	for _, tt := range tests {
		if got := appendULEB(nil, tt.u); !bytes.Equal(got, tt.want) {
			t.Errorf("appendULEB(%d) = % x, want % x", tt.u, got, tt.want)
		}
	}
	signed := []struct {
		s    int64
		want []byte
	}{
		{0, []byte{0}},
		{2, []byte{2}},
		{-2, []byte{0x7e}},
		{127, []byte{0xff, 0}},
		{-127, []byte{0x81, 0x7f}},
		{128, []byte{0x80, 1}},
		{-128, []byte{0x80, 0x7f}},
		{-8, []byte{0x78}},
	}
	for _, tt := range signed {
		if got := appendSLEB(nil, tt.s); !bytes.Equal(got, tt.want) {
			t.Errorf("appendSLEB(%d) = % x, want % x", tt.s, got, tt.want)
		}
	}
}

func TestInfo(t *testing.T) {
	d := open(t, sample())
	r := d.Reader()
	unit, err := r.Next()
	if err != nil || unit == nil || unit.Tag != dwarf.TagCompileUnit {
		t.Fatalf("first entry = %v, %v", unit, err)
	}
	for attr, want := range map[dwarf.Attr]any{
		dwarf.AttrProducer: "varemara test",
		dwarf.AttrName:     "m/main.vare",
		dwarf.AttrLanguage: int64(languageC11),
		dwarf.AttrLowpc:    uint64(textBase + 0x10),
		dwarf.AttrHighpc:   int64(0xf0 - 0x10),
	} {
		if got := unit.Val(attr); got != want {
			t.Errorf("unit %v = %#v, want %#v", attr, got, want)
		}
	}
	lines, err := d.LineReader(unit)
	if err != nil {
		t.Fatal(err)
	}
	names := map[int64]string{}
	for i, f := range lines.Files() {
		if f != nil {
			names[int64(i)] = f.Name
		}
	}
	want := []struct {
		name string
		file string
		line int64
		low  uint64
		size int64
	}{
		{"main.main", "m/main.vare", 3, 0x10, 0x50},
		{"fmt.Println", "std/fmt/print.vare", 40, 0x80, 0x50},
		{"vr_glue", "", 0, 0xe0, 0x10},
	}
	for _, w := range want {
		e, err := r.Next()
		if err != nil || e == nil {
			t.Fatalf("no entry for %s: %v", w.name, err)
		}
		if e.Tag != dwarf.TagSubprogram || e.Val(dwarf.AttrName) != w.name {
			t.Fatalf("entry = %v %v, want the function %s", e.Tag, e.Val(dwarf.AttrName), w.name)
		}
		if w.file != "" {
			if got := names[e.Val(dwarf.AttrDeclFile).(int64)]; got != w.file {
				t.Errorf("%s: file %q, want %q", w.name, got, w.file)
			}
			if got := e.Val(dwarf.AttrDeclLine); got != w.line {
				t.Errorf("%s: line %v, want %d", w.name, got, w.line)
			}
		} else if e.Val(dwarf.AttrDeclFile) != nil {
			t.Errorf("%s: has a file", w.name)
		}
		if got := e.Val(dwarf.AttrLowpc); got != textBase+w.low {
			t.Errorf("%s: low %#v, want %#x", w.name, got, textBase+w.low)
		}
		if got := e.Val(dwarf.AttrHighpc); got != w.size {
			t.Errorf("%s: high %#v, want %#x", w.name, got, w.size)
		}
	}
}

func TestLines(t *testing.T) {
	d := open(t, sample())
	unit, err := d.Reader().Next()
	if err != nil {
		t.Fatal(err)
	}
	lines, err := d.LineReader(unit)
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		addr   uint64
		file   string
		line   int
		body   bool
		endSeq bool
	}
	var got []row
	for {
		var e dwarf.LineEntry
		if err := lines.Next(&e); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if !e.IsStmt {
			t.Errorf("row at %#x is not a statement", e.Address)
		}
		got = append(got, row{e.Address - textBase, e.File.Name, e.Line, e.PrologueEnd, e.EndSequence})
	}
	want := []row{
		{0x10, "m/main.vare", 3, false, false},
		{0x18, "m/main.vare", 4, true, false},
		{0x30, "m/main.vare", 4, false, false},
		{0x40, "m/main.vare", 1000, false, false},
		{0x60, "m/main.vare", 1000, false, true},
		{0x80, "std/fmt/print.vare", 40, false, false},
		{0x88, "std/fmt/print.vare", 41, true, false},
		{0xa0, "std/fmt/print.vare", 400, false, false},
		{0xb0, "m/main.vare", 7, false, false},
		{0xd0, "m/main.vare", 7, false, true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("rows =\n%v\nwant\n%v", got, want)
	}
}

// rulesOf runs the instructions of the entry of the section .debug_frame for
// the function that starts at low, and returns the rule that holds at each
// offset that an instruction changed, in words.
func rulesOf(t *testing.T, data []byte, m *machine, low uint64) map[uint64]string {
	t.Helper()
	// The common entry comes first; the others follow it.
	at := 4 + int(binary.LittleEndian.Uint32(data))
	for at < len(data) {
		length := int(binary.LittleEndian.Uint32(data[at:]))
		entry := data[at+4 : at+4+length]
		at += 4 + length
		if binary.LittleEndian.Uint64(entry[4:]) != low {
			continue
		}
		code := entry[20:]
		var (
			reg   = m.sp
			off   = m.entry
			expr  bool
			saved = map[uint64]string{}
			loc   = low
		)
		names := map[uint64]string{amd64.sp: "rsp", amd64.fp: "rbp", amd64.aside: "r11"}
		kept := []byte{0x76, 0x78, dwOpDeref, opPlusUconst, 16}
		switch m {
		case &arm64:
			names = map[uint64]string{m.sp: "sp", m.fp: "x29", m.aside: "x17", m.ret: "x30"}
			kept = []byte{0x8d, 16, dwOpDeref}
		case &riscv64:
			names = map[uint64]string{m.sp: "sp", m.fp: "s0", m.aside: "t3", m.ret: "ra"}
			kept = []byte{0x78, 0x68, dwOpDeref}
		}
		rules := map[uint64]string{}
		describe := func() string {
			s := fmt.Sprintf("%s+%d", names[reg], off)
			if expr {
				s = fmt.Sprintf("[%s%+d]+%d", names[m.fp], m.kept, off)
			}
			for _, r := range m.saved {
				s += saved[r]
			}
			return s
		}
		rules[loc] = describe()
		next := func() byte { c := code[0]; code = code[1:]; return c }
		uleb := func() uint64 {
			var v uint64
			for shift := 0; ; shift += 7 {
				c := next()
				v |= uint64(c&0x7f) << shift
				if c&0x80 == 0 {
					return v
				}
			}
		}
		for len(code) > 0 {
			op := next()
			switch {
			case op&0xc0 == 0x40: // DW_CFA_advance_loc
				loc += uint64(op & 0x3f)
			case op&0xc0 == 0x80: // DW_CFA_offset
				r := uint64(op & 0x3f)
				saved[r] = fmt.Sprintf(" %s@-%d", names[r], 8*uleb())
			case op&0xc0 == 0xc0: // DW_CFA_restore
				delete(saved, uint64(op&0x3f))
			case op == 0x10: // DW_CFA_expression
				r, n := uleb(), uleb()
				if n != 2 || next() != dwOpBreg0+byte(m.fp) {
					t.Fatalf("a rule for register %d", r)
				}
				saved[r] = fmt.Sprintf(" %s@%s%+d", names[r], names[m.fp], int8(next()<<1)>>1) // the 7 bits of a small number
			case op == 0x00: // DW_CFA_nop
			case op == 0x02: // DW_CFA_advance_loc1
				loc += uint64(next())
			case op == 0x03: // DW_CFA_advance_loc2
				loc += uint64(next()) | uint64(next())<<8
			case op == 0x0c: // DW_CFA_def_cfa
				reg, off, expr = uleb(), uleb(), false
			case op == 0x0e: // DW_CFA_def_cfa_offset
				off = uleb()
			case op == 0x0d: // DW_CFA_def_cfa_register
				reg = uleb()
			case op == 0x0f: // DW_CFA_def_cfa_expression
				n := int(uleb())
				body := code[:n]
				code = code[n:]
				if !bytes.Equal(body, kept) {
					t.Fatalf("expression % x, want % x", body, kept)
				}
				reg, off, expr = m.fp, m.behind, true
			default:
				t.Fatalf("instruction %#x", op)
			}
			if op&0xc0 != 0x40 && op != 0x02 && op != 0x03 && op != 0x00 {
				rules[loc] = describe()
			}
		}
		return rules
	}
	t.Fatalf("no frame entry for %#x", low)
	return nil
}

// covers: VR-2366
func TestFrames(t *testing.T) {
	s := sections(t, sample())[FrameSection].Data
	tests := []struct {
		low  uint64
		want map[uint64]string
	}{
		{0x10, map[uint64]string{0x10: "rsp+8", 0x11: "rsp+16 rbp@-16", 0x14: "rbp+16 rbp@-16"}},
		{0x80, map[uint64]string{0x80: "rsp+8", 0x81: "rsp+16 rbp@-16", 0x84: "rbp+16 rbp@-16", 0xc8: "rsp+8", 0xc9: "rbp+16 rbp@-16"}},
	}
	for _, tt := range tests {
		got := rulesOf(t, s, &amd64, tt.low)
		if len(got) != len(tt.want) {
			t.Errorf("function %#x: rules %v, want %v", tt.low, got, tt.want)
			continue
		}
		for at, w := range tt.want {
			if got[at] != w {
				t.Errorf("function %#x at %#x: %q, want %q", tt.low, at, got[at], w)
			}
		}
	}
}

// covers: VR-1499 VR-2367
func TestWideFrames(t *testing.T) {
	p := &Program{Name: "a.vare", Files: []string{"a.vare"}, Funcs: []Func{{
		Name: "f", File: 0, Line: 1, Low: 0, High: 0x200,
		Lines: []Line{{Off: 0, File: 0, Line: 1}},
		Frame: []FrameChange{{0, RuleEntry}, {1, RulePushed}, {0x10, RuleSaved}, {0x15, RuleWide}, {0x150, RulePushed}, {0x155, RuleEntry}, {0x156, RuleWide}},
	}}}
	got := rulesOf(t, sections(t, p)[FrameSection].Data, &amd64, 0)
	want := map[uint64]string{
		0: "rsp+8", 1: "rsp+16 rbp@-16", 0x10: "r11+16 rbp@-16", 0x15: "[rbp-8]+16 rbp@-16",
		0x150: "rsp+16 rbp@-16", 0x155: "rsp+8", 0x156: "[rbp-8]+16 rbp@-16",
	}
	for at, w := range want {
		if got[at] != w {
			t.Errorf("at %#x: %q, want %q", at, got[at], w)
		}
	}
}

// TestFramesARM64: the frames of arm64 have a size of their own each, and the registers
// of the caller lie at the lower end.
// covers native-arm64: VR-3351 VR-3352
func TestFramesARM64(t *testing.T) {
	p := &Program{Name: "a.vare", Files: []string{"a.vare"}, ARM64: true, Funcs: []Func{
		{
			Name: "f", File: 0, Line: 1, Low: 0, High: 0x40, Above: 96, Size: 112,
			Lines: []Line{{Off: 0, File: 0, Line: 1}},
			Frame: []FrameChange{{0, RuleEntry}, {4, RuleMoved}, {8, RulePushed}, {12, RuleFramed}, {0x30, RuleMoved}, {0x34, RuleEntry}, {0x38, RuleFramed}},
		},
		{
			Name: "wide", File: 0, Line: 1, Low: 0x40, High: 0x200,
			Lines: []Line{{Off: 0x40, File: 0, Line: 1}},
			Frame: []FrameChange{{0x40, RuleEntry}, {0x44, RuleSaved}, {0x68, RuleWide}, {0x150, RuleSaved}, {0x154, RuleEntry}, {0x158, RuleWide}},
		},
	}}
	p.Starts = [][2]uint64{{0x200, 0x240}}
	data := sections(t, p)[FrameSection].Data
	// The last entry is that of the code where the stack begins: from 0x200 on, 0x40 bytes,
	// the address that it returns to is not there.
	if want := append(appendU64(appendU64(nil, 0x200), 0x40), 0x07, 30, 0, 0, 0, 0, 0, 0); !bytes.HasSuffix(data, want) {
		t.Errorf("the table ends with % x, want % x", data[len(data)-len(want):], want)
	}
	for _, tt := range []struct {
		low  uint64
		want map[uint64]string
	}{
		{0, map[uint64]string{
			0: "sp+0", 4: "sp+112", 8: "sp+112 x29@-96 x30@-88", 12: "x29+96 x29@-96 x30@-88",
			0x30: "sp+112", 0x34: "sp+0", 0x38: "x29+96 x29@-96 x30@-88",
		}},
		{0x40, map[uint64]string{
			0x40: "sp+0", 0x44: "x17+0", 0x68: "[x29+16]+0 x29@x29+0 x30@x29+8",
			0x150: "x17+0", 0x154: "sp+0", 0x158: "[x29+16]+0 x29@x29+0 x30@x29+8",
		}},
	} {
		if got := rulesOf(t, data, &arm64, tt.low); !maps.Equal(got, tt.want) {
			t.Errorf("function %#x: %v, want %v", tt.low, got, tt.want)
		}
	}
}

// TestFramesRISCV64: the registers of the caller lie right below the address of the frame,
// which is s0, or, in a large frame, below s0 with that address in the word under them.
// covers native-riscv64: VR-3420 VR-3421
func TestFramesRISCV64(t *testing.T) {
	p := &Program{Name: "a.vare", Files: []string{"a.vare"}, RISCV64: true, Funcs: []Func{
		{
			Name: "f", File: 0, Line: 1, Low: 0, High: 0x40, Size: 16,
			Lines: []Line{{Off: 0, File: 0, Line: 1}},
			Frame: []FrameChange{{0, RuleEntry}, {4, RuleMoved}, {12, RulePushed}, {16, RuleFramed}, {0x30, RuleSaved}, {0x34, RuleEntry}, {0x38, RuleFramed}},
		},
		{
			Name: "wide", File: 0, Line: 1, Low: 0x40, High: 0x200, Size: 16,
			Lines: []Line{{Off: 0x40, File: 0, Line: 1}},
			Frame: []FrameChange{{0x40, RuleEntry}, {0x44, RuleSaved}, {0x5c, RuleWide}, {0x150, RuleSaved}, {0x154, RuleEntry}, {0x158, RuleWide}},
		},
	}}
	p.Starts = [][2]uint64{{0x200, 0x240}}
	data := sections(t, p)[FrameSection].Data
	if want := append(appendU64(appendU64(nil, 0x200), 0x40), 0x07, 1, 0, 0, 0, 0, 0, 0); !bytes.HasSuffix(data, want) {
		t.Errorf("the table ends with % x, want % x", data[len(data)-len(want):], want)
	}
	for _, tt := range []struct {
		low  uint64
		want map[uint64]string
	}{
		{0, map[uint64]string{
			0: "sp+0", 4: "sp+16", 12: "sp+16 s0@-16 ra@-8", 16: "s0+0 s0@-16 ra@-8",
			0x30: "t3+0", 0x34: "sp+0", 0x38: "s0+0 s0@-16 ra@-8",
		}},
		{0x40, map[uint64]string{
			0x40: "sp+0", 0x44: "t3+0", 0x5c: "[s0-24]+0 s0@s0-16 ra@s0-8",
			0x150: "t3+0", 0x154: "sp+0", 0x158: "[s0-24]+0 s0@s0-16 ra@s0-8",
		}},
	} {
		if got := rulesOf(t, data, &riscv64, tt.low); !maps.Equal(got, tt.want) {
			t.Errorf("function %#x: %v, want %v", tt.low, got, tt.want)
		}
	}
}

func TestRelocs(t *testing.T) {
	for name, s := range sections(t, sample()) {
		for _, r := range s.Relocs {
			if r.Target == ToSection && r.Section == "" {
				t.Errorf("%s: a reloc at %d names no section", name, r.Offset)
			}
			if int(r.Offset)+int(r.Size) > len(s.Data) {
				t.Errorf("%s: a reloc at %d is outside the section", name, r.Offset)
			}
		}
	}
	// The addresses are what Resolve says, and without it they are offsets.
	info := sections(t, sample())[InfoSection]
	n := 0
	for _, r := range info.Relocs {
		if r.Target == ToText {
			n++
			if got := binary.LittleEndian.Uint64(info.Resolve(textBase)[r.Offset:]) - binary.LittleEndian.Uint64(info.Data[r.Offset:]); got != textBase {
				t.Errorf("reloc at %d added %#x", r.Offset, got)
			}
		}
	}
	if n != 4 { // the unit and three functions
		t.Errorf("%d relocs of addresses, want 4", n)
	}
}

func TestSameBytes(t *testing.T) {
	a := Write(sample())
	p := sample()
	slices.Reverse(p.Funcs)
	b := Write(p)
	if len(a) != len(b) {
		t.Fatalf("%d sections, then %d", len(a), len(b))
	}
	for i := range a {
		if a[i].Name != b[i].Name || !bytes.Equal(a[i].Data, b[i].Data) || !slices.Equal(a[i].Relocs, b[i].Relocs) {
			t.Errorf("section %s differs when the functions come in another order", a[i].Name)
		}
	}
}

func TestEmpty(t *testing.T) {
	if got := Write(&Program{Name: "a"}); got != nil {
		t.Errorf("a program without functions has sections: %v", got)
	}
}

// varsSample is a program with one function that has parameters and
// variables of several kinds of type, in blocks that hold each other.
func varsSample() *Program {
	word := &Type{Kind: TypeInt, Name: "int", Size: 8}
	b8 := &Type{Kind: TypeUint, Name: "uint8", Size: 1}
	str := &Type{Kind: TypeStruct, Name: "string", Size: 16, Members: []Member{
		{"data", &Type{Kind: TypePointer, Size: 8, Elem: b8}, 0}, {"len", word, 8},
	}}
	node := &Type{Kind: TypeStruct, Name: "main.Node", Size: 16}
	node.Members = []Member{{"next", &Type{Kind: TypePointer, Size: 8, Elem: node}, 0}, {"val", word, 8}}
	celsius := &Type{Kind: TypeTypedef, Name: "main.Celsius", Size: 8, Elem: &Type{Kind: TypeFloat, Name: "float64", Size: 8}}
	list := &Type{Kind: TypeArray, Size: 24, Elem: word, Len: 3}
	return &Program{
		Producer: "varemara test",
		Name:     "m/main.vare",
		Files:    []string{"m/main.vare"},
		Funcs: []Func{{
			Name: "main.work", File: 0, Line: 3, Low: 0x10, High: 0x90,
			Lines: []Line{{Off: 0x10, File: 0, Line: 3}, {Off: 0x20, File: 0, Line: 4, BodyStart: true}},
			Frame: []FrameChange{{0x10, RuleEntry}, {0x11, RulePushed}, {0x14, RuleFramed}},
			Vars: []Var{
				{Name: "n", Type: word, Param: true, Off: -8},
				{Name: "s", Type: str, Param: true, Off: -16, Indirect: true},
				{Name: "head", Type: node.Members[0].Type, Param: true, Off: 16},
				{Name: "total", Type: celsius, Off: -24},
				{Name: "x", Type: word, Off: -32, Low: 0x20, High: 0x80},
				{Name: "y", Type: list, Off: -56, Low: 0x30, High: 0x80},
				{Name: "z", Type: b8, Off: -57, Low: 0x40, High: 0x50},
				{Name: "w", Type: word, Off: -64, Low: 0x40, High: 0x50},
				{Name: "late", Type: word, Off: -72, Low: 0x60, High: 0x70},
				{Name: "wide", Type: word, Off: -80, Wide: true, Low: 0x78, High: 0x90},
			},
		}},
	}
}

// entryNames returns the tag and the name of an entry, for a test that looks
// at the shape of the tree.
func entryNames(e *dwarf.Entry) string {
	name, _ := e.Val(dwarf.AttrName).(string)
	return e.Tag.String() + " " + name
}

// varsOf reads the entries of the functions and of their variables: their tags and names, each
// behind the depth that it stands at, and the expression of the place of each variable.
func varsOf(t *testing.T, p *Program) (tree []string, locs map[string][]byte) {
	t.Helper()
	r := open(t, p).Reader()
	locs = map[string][]byte{}
	depth := 0
	for {
		e, err := r.Next()
		if err != nil {
			t.Fatal(err)
		}
		if e == nil {
			return tree, locs
		}
		if e.Tag == 0 {
			depth--
			continue
		}
		if e.Tag == dwarf.TagCompileUnit || (e.Tag == dwarf.TagSubprogram) || e.Tag == dwarf.TagFormalParameter || e.Tag == dwarf.TagVariable || e.Tag == dwarf.TagLexDwarfBlock {
			line := strings.Repeat(" ", depth) + entryNames(e)
			if e.Tag == dwarf.TagLexDwarfBlock {
				line += fmt.Sprintf(" %#x-%#x", e.Val(dwarf.AttrLowpc).(uint64)-textBase, e.Val(dwarf.AttrLowpc).(uint64)-textBase+uint64(e.Val(dwarf.AttrHighpc).(int64)))
			}
			tree = append(tree, line)
			if loc, ok := e.Val(dwarf.AttrLocation).([]byte); ok {
				locs[e.Val(dwarf.AttrName).(string)] = loc
			}
		}
		if e.Children {
			depth++
		}
	}
}

// TestVars reads the variables of a function: parameters first, then the
// names that are visible everywhere, then the blocks, each inside the one
// that holds it; the places are the expressions that the format has.
func TestVars(t *testing.T) {
	tree, locs := varsOf(t, varsSample())
	// "late" stands in [0x60, 0x70), inside y: it is a child of the block of y.
	want := []string{
		"CompileUnit m/main.vare",
		" Subprogram main.work",
		"  FormalParameter n",
		"  FormalParameter s",
		"  FormalParameter head",
		"  Variable total",
		"  LexDwarfBlock  0x20-0x80",
		"   Variable x",
		"   LexDwarfBlock  0x30-0x80",
		"    Variable y",
		"    LexDwarfBlock  0x40-0x50",
		"     Variable z",
		"     Variable w",
		"    LexDwarfBlock  0x60-0x70",
		"     Variable late",
		"    LexDwarfBlock  0x78-0x80",
		"     Variable wide",
	}
	if !slices.Equal(tree, want) {
		t.Errorf("the tree is\n%s\nwant\n%s", strings.Join(tree, "\n"), strings.Join(want, "\n"))
	}
	// The places: from the frame base (the address of the frame, rbp plus 16)
	// unless the frame is wide, and with a dereference for an address.
	for name, want := range map[string][]byte{
		"n":     {dwOpFbreg, 0x68},       // -8-16 = -24
		"s":     {dwOpFbreg, 0x60, 0x06}, // -16-16 = -32, then the dereference
		"head":  {dwOpFbreg, 0x00},       // 16-16
		"total": {dwOpFbreg, 0x58},       // -24-16 = -40
		"wide":  {0x76, 0xb0, 0x7f},      // -80 from rbp
	} {
		if got := locs[name]; !bytes.Equal(got, want) {
			t.Errorf("%s is at % x, want % x", name, got, want)
		}
	}
	// On arm64 the frame of each function has a size of its own, and the register of
	// the frame is x29.
	p := varsSample()
	p.ARM64, p.Funcs[0].Above = true, 96
	_, locs = varsOf(t, p)
	for name, want := range map[string][]byte{
		"n":    {dwOpFbreg, 0x98, 0x7f}, // -8-96 = -104
		"wide": {0x8d, 0xb0, 0x7f},      // -80 from x29
	} {
		if got := locs[name]; !bytes.Equal(got, want) {
			t.Errorf("arm64: %s is at % x, want % x", name, got, want)
		}
	}
	// On RISC-V it is the address of the frame itself, in s0.
	p = varsSample()
	p.RISCV64 = true
	_, locs = varsOf(t, p)
	for name, want := range map[string][]byte{
		"n":    {dwOpFbreg, 0x78},  // -8
		"wide": {0x78, 0xb0, 0x7f}, // -80 from s0
	} {
		if got := locs[name]; !bytes.Equal(got, want) {
			t.Errorf("riscv64: %s is at % x, want % x", name, got, want)
		}
	}
}

// TestTypes reads the types of the variables back with the package of Go that
// reads DWARF: the kinds, the names, the sizes and the members, a struct that points to itself, a typedef and an array.
// covers: VR-2360
func TestTypes(t *testing.T) {
	p := varsSample()
	word := &Type{Kind: TypeUint, Name: "uint64", Size: 8}
	real := &Type{Kind: TypeFloat, Name: "float64", Size: 8}
	union := &Type{Kind: TypeUnion, Name: "main.Word", Size: 8, Members: []Member{{"bits", word, 0}, {"value", real, 0}}}
	p.Funcs[0].Vars = append(p.Funcs[0].Vars, Var{Name: "view", Type: union, Off: -88})
	d := open(t, p)
	r := d.Reader()
	types := map[string]dwarf.Type{}
	for {
		e, err := r.Next()
		if err != nil {
			t.Fatal(err)
		}
		if e == nil {
			break
		}
		if e.Tag != dwarf.TagFormalParameter && e.Tag != dwarf.TagVariable {
			continue
		}
		typ, err := d.Type(e.Val(dwarf.AttrType).(dwarf.Offset))
		if err != nil {
			t.Fatal(err)
		}
		types[e.Val(dwarf.AttrName).(string)] = typ
	}
	// The strings are the way that the package writes a type.
	for name, want := range map[string]string{
		"n":     "int",
		"s":     "",
		"head":  "*struct main.Node",
		"total": "main.Celsius",
		"y":     "[3]int",
		"z":     "uint8",
	} {
		got := types[name]
		if got == nil {
			t.Errorf("%s has no type", name)
			continue
		}
		text := got.String()
		if name == "s" {
			st, ok := got.(*dwarf.StructType)
			if !ok || st.StructName != "string" || st.ByteSize != 16 || len(st.Field) != 2 ||
				st.Field[0].Name != "data" || st.Field[0].Type.String() != "*uint8" || st.Field[1].Name != "len" || st.Field[1].ByteOffset != 8 {
				t.Errorf("s is %#v, want the struct string with data and len", got)
			}
			continue
		}
		if text != want {
			t.Errorf("%s is %q, want %q", name, text, want)
		}
	}
	node := types["head"].(*dwarf.PtrType).Type.(*dwarf.StructType)
	if node.StructName != "main.Node" || node.ByteSize != 16 || len(node.Field) != 2 {
		t.Fatalf("node = %+v", node)
	}
	if next := node.Field[0]; next.Name != "next" || next.ByteOffset != 0 || next.Type.(*dwarf.PtrType).Type != types["head"].(*dwarf.PtrType).Type {
		t.Errorf("the first field of main.Node is %+v, which should point back to it", next)
	}
	if td, ok := types["total"].(*dwarf.TypedefType); !ok || td.Type.String() != "float64" || td.Size() != 8 {
		t.Errorf("total = %#v", types["total"])
	}
	if a, ok := types["y"].(*dwarf.ArrayType); !ok || a.Count != 3 || a.Size() != 24 {
		t.Errorf("y = %#v", types["y"])
	}
	if u, ok := types["view"].(*dwarf.StructType); !ok || u.Kind != "union" || u.StructName != "main.Word" ||
		u.ByteSize != 8 || len(u.Field) != 2 || u.Field[0].ByteOffset != 0 || u.Field[1].ByteOffset != 0 {
		t.Errorf("view = %#v", types["view"])
	}
}

// TestBlocks is the nesting of ranges on its own: equal ranges share a block, and a range that crosses the one that holds it is cut.
// covers: VR-2357
func TestBlocks(t *testing.T) {
	v := func(name string, low, high uint64) Var { return Var{Name: name, Low: low, High: high} }
	blocks := blocksOf([]Var{
		v("c", 0x40, 0x50), v("a", 0x10, 0x90), v("none", 0, 0), v("b", 0x10, 0x90), v("cross", 0x40, 0xa0), v("d", 0x95, 0xa0),
	})
	var show func(bs []*block) string
	show = func(bs []*block) string {
		var s []string
		for _, b := range bs {
			names := ""
			for _, v := range b.vars {
				names += v.Name
			}
			s = append(s, fmt.Sprintf("%#x-%#x %s [%s]", b.low, b.high, names, show(b.inner)))
		}
		return strings.Join(s, ", ")
	}
	got := show(blocks)
	want := "0x10-0x90 ab [0x40-0x90 cross [0x40-0x50 c []]], 0x95-0xa0 d []"
	if got != want {
		t.Errorf("blocks = %s, want %s", got, want)
	}
}

// TestColdLines says that the rows of the code behind a function are not
// statements: a debugger does not put a breakpoint of a line there, and the
// next row that is one starts again.
func TestColdLines(t *testing.T) {
	p := &Program{
		Name: "m/main.vare", Files: []string{"m/main.vare"},
		Funcs: []Func{{
			Name: "main.f", File: 0, Line: 1, Low: 0x10, High: 0x60,
			Lines: []Line{
				{Off: 0x10, File: 0, Line: 1},
				{Off: 0x18, File: 0, Line: 2, BodyStart: true},
				{Off: 0x40, File: 0, Line: 2, Cold: true},
				{Off: 0x50, File: 0, Line: 9, Cold: true},
			},
			Frame: []FrameChange{{0x10, RuleEntry}},
		}},
	}
	d := open(t, p)
	unit, err := d.Reader().Next()
	if err != nil {
		t.Fatal(err)
	}
	lines, err := d.LineReader(unit)
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		addr uint64
		line int
		stmt bool
	}
	var got []row
	for {
		var e dwarf.LineEntry
		if err := lines.Next(&e); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if !e.EndSequence {
			got = append(got, row{e.Address - textBase, e.Line, e.IsStmt})
		}
	}
	want := []row{{0x10, 1, true}, {0x18, 2, true}, {0x40, 2, false}, {0x50, 9, false}}
	if !slices.Equal(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

var update = flag.Bool("update", false, "rewrite the golden files")

// TestGolden compares the bytes of the sections with golden files. The other tests
// read them with the numbers of this package, or with a reader that passes over
// what it does not know, so a number of the format that is wrong is seen here (and
// by llvm-dwarfdump, which internal/e2e asks).
func TestGolden(t *testing.T) {
	kinds := &Program{Producer: "varemara test", Name: "m/kinds.vare", Files: []string{"m/kinds.vare"}, Funcs: []Func{{
		Name: "main.kinds", File: 0, Line: 1, Low: 0, High: 0x20,
		Lines: []Line{{Off: 0, File: 0, Line: 1}},
		Frame: []FrameChange{{0, RuleEntry}},
		Vars: []Var{
			{Name: "b", Type: &Type{Kind: TypeBool, Name: "bool", Size: 1}, Off: -8},
			{Name: "i", Type: &Type{Kind: TypeInt, Name: "int8", Size: 1}, Off: -16},
			{Name: "u", Type: &Type{Kind: TypeUint, Name: "uint16", Size: 2}, Off: -24},
			{Name: "f", Type: &Type{Kind: TypeFloat, Name: "float32", Size: 4}, Off: -32},
			{Name: "p", Type: &Type{Kind: TypePointer, Size: 8}, Off: -40},
			{Name: "e", Type: &Type{Kind: TypeStruct, Name: "main.Empty"}, Off: -48},
			{Name: "far", Type: &Type{Kind: TypeInt, Name: "int", Size: 8}, Off: -100000},
		},
	}}}
	// A program that has no name has the one of its first file, when it has a file.
	unnamed := sample()
	unnamed.Name = ""
	bare := &Program{Producer: "varemara test", Funcs: []Func{{Name: "vr_glue", File: -1, High: 4}}}
	// One file and no name, and one variable. The rules may change at the first
	// byte, and be named again later on.
	one := &Program{Producer: "varemara test", Files: []string{"m/one.vare"}, Funcs: []Func{{
		Name: "main.one", File: 0, Line: 1, High: 9,
		Vars:  []Var{{Name: "n", Type: &Type{Kind: TypeInt, Name: "int", Size: 8}, Off: -8}},
		Frame: []FrameChange{{0, RuleFramed}, {2, RuleFramed}, {5, RuleEntry}},
	}}}
	for name, p := range map[string]*Program{"functions": sample(), "variables": varsSample(), "kinds": kinds, "unnamed": unnamed, "bare": bare, "one": one, "edges": edges()} {
		var got strings.Builder
		for _, s := range Write(p) {
			fmt.Fprintf(&got, "section %s\n", s.Name)
			for i := 0; i < len(s.Data); i += 16 {
				fmt.Fprintf(&got, "  %04x  % x\n", i, s.Data[i:min(i+16, len(s.Data))])
			}
			for _, r := range s.Relocs {
				fmt.Fprintf(&got, "  reloc %+v\n", r)
			}
		}
		file := filepath.Join("testdata", name+".golden")
		if *update {
			if err := os.WriteFile(file, []byte(got.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%v (run the test with -update to write it)", err)
		}
		if got.String() != string(want) {
			t.Errorf("%s differs; got\n%s", file, got.String())
		}
	}
}

// edges is a program with the distances at which the format changes its way of
// writing them, and with blocks that touch, hold and cut one another.
func edges() *Program {
	f := Func{Name: "main.edges", File: 0, Line: 128, Low: 0x100, Frame: []FrameChange{{0x100, RuleEntry}}}
	off := f.Low
	for i, d := range []uint64{63, 64, 255, 256, 65535, 65536, 1, 1, 1, 1} {
		off += d
		f.Frame = append(f.Frame, FrameChange{off, []FrameRule{RulePushed, RuleFramed, RuleWide, RuleFramed, RuleSaved, RuleFramed, RuleEntry, RuleSaved, RuleWide, RuleEntry}[i]})
	}
	f.High = off + 200
	line := 1
	off = f.Low
	// A special opcode has a line from -5 to 8 and ends at 255: 17 bytes with the
	// line before are the last, and 17 with the same line are too far.
	for _, d := range []struct {
		addr uint64
		line int
	}{{0, 200}, {1, -5}, {1, -6}, {1, 8}, {1, 9}, {17, -1}, {17, -1}, {17, 0}, {16, 8}, {17, 4}, {17, 5}, {0, 1}, {0, 9}, {300, 0}} {
		off += d.addr
		line += d.line
		f.Lines = append(f.Lines, Line{Off: off, File: 0, Line: line})
	}
	word := &Type{Kind: TypeInt, Name: "int", Size: 8}
	add := func(name string, low, high uint64) {
		f.Vars = append(f.Vars, Var{Name: name, Type: word, Off: -8 * int64(len(f.Vars)+1), Low: low, High: high})
	}
	add("outer", 0x100, 0x200)
	add("beside", 0x100, 0x200)
	add("inner", 0x100, 0x180)
	add("touches", 0x180, 0x1a0)
	add("cut", 0x190, 0x280)
	add("behind", 0x200, 0x240)
	add("within", 0x210, 0x220)
	add("whole", 0, 0)
	// The only function of its file, without lines.
	before := Func{Name: "main.before", File: 1, Line: 127, Low: 0x40, High: 0xc0}
	return &Program{Producer: "varemara test", Name: "m/edges.vare", Files: []string{"m/edges.vare", "m/before.vare"}, Funcs: []Func{f, before}}
}
