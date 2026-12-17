package dwarf

import (
	"bytes"
	"debug/dwarf"
	"fmt"
	"io"
	"slices"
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
func rulesOf(t *testing.T, data []byte, low uint64) map[uint64]string {
	t.Helper()
	// The common entry comes first; the others follow it.
	at := 4 + int(readU32(data))
	for at < len(data) {
		length := int(readU32(data[at:]))
		entry := data[at+4 : at+4+length]
		at += 4 + length
		if readU64(entry[4:]) != low {
			continue
		}
		code := entry[20:]
		var (
			reg   uint64 = regRSP
			off   uint64 = 8
			expr  bool
			saved bool
			loc   = low
		)
		names := map[uint64]string{regRSP: "rsp", regRBP: "rbp", regR11: "r11"}
		rules := map[uint64]string{}
		describe := func() string {
			s := fmt.Sprintf("%s+%d", names[reg], off)
			if expr {
				s = fmt.Sprintf("[rbp-8]+%d", off)
			}
			if saved {
				s += " rbp@-16"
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
			case op&0xc0 == cfaAdvanceLoc:
				loc += uint64(op & 0x3f)
			case op&0xc0 == cfaOffset:
				if r, n := uint64(op&0x3f), uleb(); r != regRBP || n != 2 {
					t.Fatalf("a rule for register %d at %d", r, n)
				}
				saved = true
			case op&0xc0 == cfaRestore:
				saved = false
			case op == cfaNop:
			case op == cfaAdvanceLoc1:
				loc += uint64(next())
			case op == cfaAdvanceLoc2:
				loc += uint64(next()) | uint64(next())<<8
			case op == cfaDefCFA:
				reg, off, expr = uleb(), uleb(), false
			case op == cfaDefCFAOffset:
				off = uleb()
			case op == cfaDefCFARegister:
				reg = uleb()
			case op == cfaDefCFAExpression:
				n := int(uleb())
				body := code[:n]
				code = code[n:]
				if want := []byte{opBreg6, 0x78, opDeref, opPlusUconst, 16}; !bytes.Equal(body, want) {
					t.Fatalf("expression % x, want % x", body, want)
				}
				reg, off, expr = regRBP, 16, true
			default:
				t.Fatalf("instruction %#x", op)
			}
			if op&0xc0 != cfaAdvanceLoc && op != cfaAdvanceLoc1 && op != cfaAdvanceLoc2 && op != cfaNop {
				rules[loc] = describe()
			}
		}
		return rules
	}
	t.Fatalf("no frame entry for %#x", low)
	return nil
}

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
		got := rulesOf(t, s, tt.low)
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

func TestWideFrames(t *testing.T) {
	p := &Program{Name: "a.vare", Files: []string{"a.vare"}, Funcs: []Func{{
		Name: "f", File: 0, Line: 1, Low: 0, High: 0x200,
		Lines: []Line{{Off: 0, File: 0, Line: 1}},
		Frame: []FrameChange{{0, RuleEntry}, {1, RulePushed}, {0x10, RuleSaved}, {0x15, RuleWide}, {0x150, RulePushed}, {0x155, RuleEntry}, {0x156, RuleWide}},
	}}}
	got := rulesOf(t, sections(t, p)[FrameSection].Data, 0)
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
			if got := readU64(info.Resolve(textBase)[r.Offset:]) - readU64(info.Data[r.Offset:]); got != textBase {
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
