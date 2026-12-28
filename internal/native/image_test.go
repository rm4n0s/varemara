package native

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/source"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// assembled returns the object of a source of assembly.
func assembled(t *testing.T, name, src string) *asm.Object {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.Assemble(set.Add(&source.File{Name: name, Content: []byte(src)}), &diags)
	if diags.Len() > 0 {
		t.Fatalf("%s: %v", name, diags.List())
	}
	return o
}

// The object of the runtime calls a function of the program by its symbol. The one of
// the program has a symbol with the same name of its own, and sections of every kind.
const (
	runtimeAsm = `.text
.global asm_shared
asm_shared:
	call main_helper
	jmp local
local:
	ret
.data
	.byte 1, 2, 3
.global runtime_word
runtime_word:
	.quad local + 1, table
.bss
	.zero 64
table:
	.zero 1
`
	programAsm = `.text
	nop
.align 32
.global main_helper
main_helper:
	lea rax, [rel table]
	call asm_shared
	ret
.section .boot.first
	.long 0x1badb002
.section .note.one
	.long 4, 4, 1
	.byte 65, 66, 67, 0
	.long 7, 8, 9
.section .note.two
	.long 5
.section .boot.second
boot:
	.byte 9
	.quad boot
.rodata
	.byte 5
.align 8
table:
	.quad main_helper + 2, runtime_word
.bss
	.zero 3
.align 64
.global room
room:
	.zero 100
.section .tables
	.byte 6
	.quad room
.section .late
	call main_helper
	ret
`
)

// parts returns a program with a part of every kind, which the linker puts together.
func parts() (*lower.Program, *lower.Global) {
	i64, u8 := lower.Int64Type, lower.Type(&lower.Int{Bits: 8})
	i16 := &lower.Int{Bits: 16, Signed: true}
	f32, f64 := &lower.Float{Bits: 32}, &lower.Float{Bits: 64}
	local := func(name string, t lower.Type) *lower.Local { return &lower.Local{Name: name, Type: t} }
	call := func(f *lower.Func) lower.Stmt { return &lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}} }
	global := func(g *lower.Global) lower.Place { return &lower.GlobalRef{Global: g} }
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: u8} }

	text, more := &lower.Data{Symbol: "text", Bytes: []byte("hello")}, &lower.Data{Symbol: "more", Bytes: []byte("abc")}
	helper := &lower.Func{Symbol: "main_helper", Name: "main.helper", HasBody: true}
	exported := &lower.Func{Symbol: "main_exported", Name: "main.exported", Export: "c_exported", HasBody: true}
	// Two packages declare the same function of assembly, and one what the program exports.
	shared, again := &lower.Func{Symbol: "a_shared", Name: "a.shared", Extern: "asm_shared"}, &lower.Func{Symbol: "b_shared", Name: "b.shared", Extern: "asm_shared"}
	unused := &lower.Func{Symbol: "c_unused", Name: "c.unused", Extern: "asm_unused"}
	declared := &lower.Func{Symbol: "c_declared", Name: "c.declared", Extern: "c_exported"}

	small := &lower.Global{Symbol: "small", Type: u8, Names: []string{"small_too"}, EndNames: []string{"small_end", "small_over"}}
	number := &lower.Global{Symbol: "number", Type: i64}
	lanes := &lower.Global{Symbol: "lanes", Type: &lower.Struct{Name: "main_Lanes", Fields: []lower.Field{{Name: "v", Type: &lower.Vec{Elem: i64, N: 4}}}}}
	tail := &lower.Global{Symbol: "tail", Type: bytes(5), EndNames: []string{"tail_end"}}
	record := &lower.Struct{Name: "main_Record", Fields: []lower.Field{
		{Name: "a", Type: u8}, {Name: "b", Type: i16}, {Name: "c", Type: f32}, {Name: "text", Type: lower.RawPtr}, {Name: "fn", Type: lower.RawPtr},
		{Name: "none", Type: i64}, {Name: "at", Type: lower.RawPtr}, {Name: "list", Type: &lower.Array{Len: 3, Elem: i16}}, {Name: "d", Type: f64},
		{Name: "v", Type: &lower.Vec{Elem: i16, N: 8}},
	}}
	con := func(t lower.Type, v int64) lower.Static { return &lower.Const{Typ: t, Bits: uint64(v)} }
	filled := &lower.Global{Symbol: "filled", Type: record, Names: []string{"filled_too"}, Init: &lower.StaticList{Typ: record, Elems: []lower.Static{
		con(u8, 0x11), con(i16, -2), &lower.Const{Typ: f32, Float: 1.5}, &lower.DataAddr{Data: more}, &lower.FuncAddr{Fn: helper}, nil, &lower.GlobalAddr{Global: number},
		&lower.StaticList{Typ: &lower.Array{Len: 3, Elem: i16}, Elems: []lower.Static{con(i16, 0x2122), nil, con(i16, 0x2526)}}, &lower.Const{Typ: f64, Float: -2.5},
		&lower.StaticList{Typ: &lower.Vec{Elem: i16, N: 8}, Elems: []lower.Static{con(i16, 0x3132), con(i16, 0x3334), nil, con(i16, 0x3738)}},
	}}}
	one := &lower.Global{Symbol: "one", Type: u8, Init: con(u8, 1)}
	aligned := &lower.Global{Symbol: "aligned", Type: &lower.Vec{Elem: i64, N: 4}, Init: &lower.StaticList{Typ: &lower.Vec{Elem: i64, N: 4}, Elems: []lower.Static{con(i64, 5), nil, nil, con(i64, 6)}}}
	fixed := &lower.Global{Symbol: "fixed", Type: i64, ReadOnly: true, Init: &lower.GlobalAddr{Global: filled}}
	zeros := &lower.Global{Symbol: "zeros", Type: bytes(9), ReadOnly: true}

	start := &lower.Func{Symbol: "main_start", Name: "main.start", HasBody: true, Locals: []*lower.Local{local("p", lower.RawPtr)}}
	p := &lower.LocalRef{Local: start.Locals[0]}
	for _, x := range []lower.Expr{&lower.DataAddr{Data: text}, &lower.FuncAddr{Fn: helper}} {
		start.Body = append(start.Body, &lower.Assign{Dst: p, Src: x})
	}
	for _, g := range []*lower.Global{small, number, lanes, tail, filled, one, aligned, fixed, zeros} {
		start.Body = append(start.Body, &lower.Assign{Dst: p, Src: &lower.Convert{To: lower.RawPtr, X: &lower.AddrOf{X: global(g)}}})
	}
	start.Body = append(start.Body, call(helper), call(exported), call(shared), call(again), call(declared))

	outside := &lower.Global{Symbol: "outside", Type: i64, Extern: "glue_outside"}
	return &lower.Program{
		Funcs:   []*lower.Func{start, helper, shared, exported, again, unused, declared},
		Globals: []*lower.Global{small, number, lanes, tail, one, filled, aligned, fixed, zeros},
		Data:    []*lower.Data{text, more},
		Start:   start,
	}, outside
}

// dump writes bytes as lines of 16, each behind its offset.
func dump(out *strings.Builder, name string, data []byte) {
	fmt.Fprintf(out, "%s %d\n", name, len(data))
	for i := 0; i < len(data); i += 16 {
		fmt.Fprintf(out, "  %04x % x\n", i, data[i:min(i+16, len(data))])
	}
}

// compareGolden compares a text with a golden file.
func compareGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s is\n%s\nwant\n%s", name, got, want)
	}
}

// TestImage puts a program together out of parts of every kind, and compares the bytes
// and the names of the image with a golden file: what stands in front of the code, the
// alignment of each part, the start values and the addresses in them.
// covers: VR-1484
func TestImage(t *testing.T) {
	prog, _ := parts()
	linked, processors := 0, runtime.GOMAXPROCS(0)
	img, err := Compile(prog, Objects{Runtime: []*asm.Object{assembled(t, "runtime.s", runtimeAsm)}, Program: []*asm.Object{assembled(t, "program.s", programAsm)}},
		Options{Entry: "main_start", Linking: func() { linked++ }})
	if err != nil {
		t.Fatal(err)
	}
	if linked != 1 {
		t.Errorf("Linking was called %d times", linked)
	}
	var out strings.Builder
	dump(&out, "text", img.Text)
	dump(&out, "rodata", img.ROData)
	dump(&out, "data", img.Data)
	fmt.Fprintf(&out, "bss %d\nalign %d\nnotes %d\nentry %#x\n", img.BSS, img.Align, img.Notes, img.Entry)
	layout := obj.LayoutOf(img, obj.ExeOptions{})
	for _, s := range img.Symbols {
		fmt.Fprintf(&out, "%s %s+%#x %d at %#x\n", s.Name, s.Section, s.Offset, s.Size, layout.Addr(s.Section, s.Offset))
	}
	compareGolden(t, "image.golden", out.String())
	if got := runtime.GOMAXPROCS(0); got != processors {
		t.Errorf("the compiler leaves %d processors, there were %d", got, processors)
	}
}

// unitText writes an object file as a text.
func unitText(u *obj.Unit) string {
	var out strings.Builder
	for i, s := range u.Sections {
		dump(&out, fmt.Sprintf("section %d %s zeros %d align %d code %t writes %t", i, s.Name, s.Zeros, s.Align, s.Code, s.Writes), s.Data)
	}
	for i, s := range u.Symbols {
		fmt.Fprintf(&out, "symbol %d %s %d+%#x %d global %t\n", i, s.Name, s.Section, s.Offset, s.Size, s.Global)
	}
	for _, r := range u.Relocs {
		fmt.Fprintf(&out, "at %d+%#x kind %d %s%+d\n", r.Section, r.Offset, r.Kind, u.Symbols[r.Symbol].Name, r.Addend)
	}
	return out.String()
}

// TestUnitGolden compares the object file of the same program, those of the files of
// assembly beside it, and the three as one with golden files.
// covers: VR-1483
func TestUnitGolden(t *testing.T) {
	processors := runtime.GOMAXPROCS(0)
	prog, outside := parts()
	prog.Globals = append(prog.Globals, outside, &lower.Global{Symbol: "unused", Type: lower.Int64Type, Extern: "glue_unused"})
	start := prog.Start
	start.Body = append(start.Body, &lower.Assign{Dst: &lower.GlobalRef{Global: outside}, Src: &lower.Const{Typ: lower.Int64Type, Bits: 1}})
	linked := 0
	u, err := CompileUnit(prog, 0, func() { linked++ })
	if err != nil {
		t.Fatal(err)
	}
	if linked != 1 {
		t.Errorf("linking was called %d times", linked)
	}
	compareGolden(t, "unit.golden", unitText(u))
	system, program := AsmUnit(assembled(t, "runtime.s", runtimeAsm)), AsmUnit(assembled(t, "program.s", programAsm))
	boot := AsmUnit(assembled(t, "boot.s", ".text\n.code32\n\tmov eax, stack\n.code64\nnext:\n\tret\n.bss\nstack:\n\t.zero 8\n"))
	compareGolden(t, "unit_asm.golden", unitText(system)+unitText(program)+unitText(boot))
	all, err := Join(system, u, program)
	if err != nil {
		t.Fatal(err)
	}
	compareGolden(t, "unit_joined.golden", unitText(all))

	// A program without a start: C sees none of its names, and its constants need no
	// address.
	small, err := CompileUnit(&lower.Program{Funcs: []*lower.Func{prog.Funcs[1]}, Data: prog.Data}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	compareGolden(t, "unit_small.golden", unitText(small))
	if got := runtime.GOMAXPROCS(0); got != processors {
		t.Errorf("the compiler leaves %d processors, there were %d", got, processors)
	}
}

// TestLinkErrors gives the linker programs that do not fit together.
func TestLinkErrors(t *testing.T) {
	object := func(src string) []*asm.Object { return []*asm.Object{assembled(t, "a.s", src)} }
	nothing := func(*lower.Program) {}
	const label = ".text\n.global twice\ntwice:\n\tret\n"
	for _, tt := range []struct {
		what    string
		change  func(p *lower.Program)
		objects Objects
		entry   string
		want    string // the route
		symbol  string // that the error names
	}{
		{"an entry that nothing defines", nothing, Objects{}, "main_begin", "compile->linker.resolve.UndefinedSymbol", "main_begin"},
		{"an entry in the data", nothing, Objects{}, "number", "compile->linker.resolve.UndefinedSymbol", "number"},
		{"a name of a file of assembly", nothing, Objects{Program: object(".text\n\tcall nowhere\n")}, "main_start", "compile->linker.resolve.UndefinedSymbol", "nowhere"},
		{"a function of the program in a file of the program", nothing, Objects{Program: object(".text\n\tcall main_start\n")}, "main_start", "compile->linker.resolve.UndefinedSymbol", "main_start"},
		{"a declared function by its symbol", nothing, Objects{Runtime: object(".text\n\tcall c_declared\n")}, "main_start", "compile->linker.resolve.UndefinedSymbol", "c_declared"},
		{"a name in two files", nothing, Objects{Program: append(object(label), object(label)...)}, "main_start", "linker.join->linker.object.SymbolDefinedTwice", "twice"},
		{"a name in two files of the runtime", nothing, Objects{Runtime: append(object(label), object(label)...)}, "main_start", "linker.join->linker.object.SymbolDefinedTwice", "twice"},
		{"a name in a file of the runtime and one of the program", nothing, Objects{Runtime: object(label), Program: object(label)}, "main_start", "linker.join->linker.object.SymbolDefinedTwice", "twice"},
		{"a variable behind the first two gigabytes", func(p *lower.Program) {
			p.Globals = append([]*lower.Global{{Symbol: "large", Type: &lower.Array{Len: 1 << 32, Elem: lower.Int64Type}}}, p.Globals...)
		}, Objects{}, "main_start", "compile->linker.resolve.ImageTooLarge", "small"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			prog, _ := parts()
			// Without the functions of assembly, which these programs have not.
			prog.Funcs = slices.DeleteFunc(prog.Funcs, func(f *lower.Func) bool { return f.Extern == "asm_shared" })
			body := prog.Start.Body
			prog.Start.Body = append(body[:len(body)-3:len(body)-3], body[len(body)-1])
			tt.change(prog)
			_, err := Compile(prog, tt.objects, Options{Entry: tt.entry})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(tt.want) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if got := appErr.Metadata["symbol"]; got != tt.symbol {
				t.Errorf("the symbol is %v, want %s", got, tt.symbol)
			}
		})
	}

	prog, outside := parts()
	_, err := Compile(prog, Objects{}, Options{Entry: "no name", CPU: cpu.AVX2, NeedCPU: true})
	if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("compile->linker.addFeatures->cpuObject->assembleCPU.CPUCheckFailed") {
		t.Errorf("an entry that the assembler cannot read gives %v", err)
	}
	prog.Globals = append(prog.Globals, outside)
	_, err = Compile(prog, Objects{}, Options{Entry: "main_start"})
	if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("linker.join->linker.global.NativeNotYet") {
		t.Errorf("a constant of a C header gives %v", err)
	}
	loose := &lower.Func{Symbol: "loose", Name: "main.loose", HasBody: true, Body: []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "l"}}}}
	_, err = CompileUnit(&lower.Program{Funcs: []*lower.Func{loose}}, 0, nil)
	if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("linker.join->linker.code") || appErr.Tag != TagNativeNotYet {
		t.Errorf("an object file of a function that cannot be written gives %v", err)
	}
	u := &obj.Unit{Symbols: []obj.UnitSymbol{{Name: "twice", Global: true}}, Sections: []obj.UnitSection{{Name: ".text"}}}
	_, err = Join(u, u)
	if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("Join.SymbolDefinedTwice") || appErr.Metadata["symbol"] != "twice" {
		t.Errorf("two files with the same symbol give %v", err)
	}
}

// TestDebugGolden compares what a debugger is told of a few functions with a golden
// file: the lines, of which those without code or without news are left out, the
// frames, and the variables with types of every kind.
// covers: VR-2350 VR-2352 VR-2353 VR-2354
// covers native-arm64: VR-2350 VR-2352 VR-2353 VR-2354
// covers native-riscv64: VR-2350 VR-2352 VR-2353 VR-2354
func TestDebugGolden(t *testing.T) { eachProcessor(t, debugGolden) }

func debugGolden(t *testing.T, on Options) {
	i64, truth := lower.Int64Type, lower.BoolType
	files := source.NewSet()
	blank := func(name string) *source.File {
		return files.Add(&source.File{Name: name, Content: []byte(strings.Repeat("         \n", 100))})
	}
	first, second, hidden := blank("a.vare"), blank("b.vare"), blank("hidden")
	at := func(f *source.File, line int) source.Pos { return f.Pos((line - 1) * 10) }

	number := &lower.DebugType{Kind: lower.DebugInt, Name: "int", Size: 8, Align: 8}
	node := &lower.DebugType{Kind: lower.DebugStruct, Name: "main.Node", Size: 24, Align: 8}
	node.Fields = []lower.DebugField{{Name: "value", Type: number}, {Name: "next", Type: &lower.DebugType{Kind: lower.DebugPointer, Name: "*main.Node", Size: 8, Elem: node}, Off: 8}, {Name: "none", Off: 16}}
	var kinds []*lower.DebugType
	for _, k := range []lower.DebugKind{lower.DebugBool, lower.DebugInt, lower.DebugUint, lower.DebugFloat, lower.DebugTypedef} {
		kinds = append(kinds, &lower.DebugType{Kind: k, Name: fmt.Sprintf("kind%d", k), Size: 8})
	}
	kinds = append(kinds, node, &lower.DebugType{Kind: lower.DebugArray, Name: "[3]int", Size: 24, Elem: number, Len: 3}, nil)

	set := func(pos source.Pos, l *lower.Local, v uint64) lower.Stmt {
		return &lower.Assign{At: pos, Dst: &lower.LocalRef{Local: l}, Src: &lower.Const{Typ: l.Type, Bits: v}}
	}
	lines := func(name string, f *source.File) *lower.Func {
		c := &lower.Local{Name: "c", Type: truth, Debug: &lower.VarDebug{Name: "c", Type: number, Param: true}}
		n := &lower.Local{Name: "n", Type: i64, Debug: &lower.VarDebug{Name: "n", Type: number, From: at(f, 4), To: at(f, 6)}}
		load := &lower.Load{X: &lower.LocalRef{Local: c}}
		stop := &lower.Panic{At: at(f, 9), Kind: lower.DivideByZero}
		return &lower.Func{Symbol: "main_" + name, Name: "main." + name, HasBody: true, Pos: at(f, 2), Params: []*lower.Local{c}, Locals: []*lower.Local{n}, Body: []lower.Stmt{
			// Two statements at the start, of which the first has no code.
			&lower.Block{At: at(f, 3), Label: &lower.Label{Name: "l"}, Stmts: []lower.Stmt{set(at(f, 4), n, 1)}},
			set(at(f, 5), n, 2), set(at(f, 5)+1, n, 3), // on one line
			set(at(hidden, 5), n, 4),
			set(at(f, 6), n, 5),
			set(at(second, 6), n, 6), // on the same line of another file, or of this one
			&lower.If{At: at(f, 9), Cond: load, Then: []lower.Stmt{stop}},
			&lower.Return{At: at(f, 9)},
		}}
	}
	many := &lower.Func{Symbol: "main_types", Name: "main.types", HasBody: true, Pos: at(second, 20), Body: []lower.Stmt{&lower.Return{At: at(second, 21)}}}
	for i, k := range kinds {
		many.Locals = append(many.Locals, &lower.Local{Name: fmt.Sprintf("v%d", i), Type: i64, Debug: &lower.VarDebug{Name: fmt.Sprintf("v%d", i), Type: k}})
	}
	// Its name has no place, so that its first line is that of a statement.
	n := &lower.Local{Name: "n", Type: i64}
	nameless := &lower.Func{Symbol: "main_nameless", Name: "main.nameless", HasBody: true, Pos: at(hidden, 1), Locals: []*lower.Local{n}, Body: []lower.Stmt{
		&lower.Block{At: at(first, 30), Label: &lower.Label{Name: "l"}, Stmts: []lower.Stmt{set(at(first, 31), n, 1)}}, set(at(first, 31)+1, n, 2),
	}}
	prog := &lower.Program{Funcs: []*lower.Func{lines("lines", first), nameless, {Symbol: "main_none", Name: "main.none", HasBody: true, Pos: at(hidden, 1)}, lines("again", second), many}}
	debug := &Debug{Producer: "test", Name: "a.vare", Position: func(p source.Pos) (string, int) {
		where := files.Position(p)
		if where.File == "hidden" {
			return "", where.Line
		}
		return where.File, where.Line
	}}
	const boot = ".section .boot\n\t.long 1\n" // the code starts behind it
	golden, front := "debug.golden", assembled
	switch {
	case on.ARM64:
		golden, front = "debug_arm64.golden", func(t *testing.T, _, src string) *asm.Object { return onARM64.assemble(t, src) }
	case on.RISCV64:
		golden, front = "debug_riscv64.golden", func(t *testing.T, _, src string) *asm.Object { return onRISCV64.assemble(t, src) }
	}
	on.Entry, on.Debug = "main_lines", debug
	img, err := compile(prog, Objects{Program: []*asm.Object{front(t, "front.s", boot)}}, on, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	var typeText func(x *dwarf.Type, depth int) string
	typeText = func(x *dwarf.Type, depth int) string {
		if x == nil {
			return "nil"
		}
		s := fmt.Sprintf("%d %s size %d len %d", x.Kind, x.Name, x.Size, x.Len)
		if depth == 0 {
			return s
		}
		if x.Elem != nil {
			s += " of (" + typeText(x.Elem, depth-1) + ")"
		}
		for _, m := range x.Members {
			s += fmt.Sprintf(" {%s at %d: %s}", m.Name, m.Off, typeText(m.Type, depth-1))
		}
		return s
	}
	fmt.Fprintf(&out, "%s %s %v\n", img.Debug.Producer, img.Debug.Name, img.Debug.Files)
	for _, f := range img.Debug.Funcs {
		fmt.Fprintf(&out, "%s %d:%d from %#x to %#x\n", f.Name, f.File, f.Line, f.Low, f.High)
		for _, l := range f.Lines {
			fmt.Fprintf(&out, "  line %#x %d:%d start %t cold %t\n", l.Off, l.File, l.Line, l.BodyStart, l.Cold)
		}
		for _, c := range f.Frame {
			fmt.Fprintf(&out, "  frame %#x %d\n", c.Off, c.Rule)
		}
		for _, v := range f.Vars {
			fmt.Fprintf(&out, "  variable %s at %d param %t indirect %t wide %t from %#x to %#x: %s\n", v.Name, v.Off, v.Param, v.Indirect, v.Wide, v.Low, v.High, typeText(v.Type, 2))
		}
	}
	compareGolden(t, golden, out.String())

	again, err := CompileUnitWith(prog, Options{ARM64: on.ARM64, RISCV64: on.RISCV64, Debug: debug})
	if err != nil {
		t.Fatal(err)
	}
	if n := slices.IndexFunc(again.Sections, func(s obj.UnitSection) bool { return s.Debug }); n < 0 {
		t.Error("the object file has nothing for a debugger")
	}
}

// TestCPUGolden compares the code that asks the processor, alone and in front of an
// entry, with a golden file: a machine only shows the features that it has.
// covers: VR-1502 VR-1503
func TestCPUGolden(t *testing.T) {
	var out strings.Builder
	for _, tt := range []struct {
		need  cpu.Features
		entry string
	}{{0, ""}, {cpu.AVX2 | cpu.SHA | cpu.PCLMUL, "main_start"}} {
		o, err := cpuObject(tt.need, tt.entry, false)
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString(unitText(AsmUnit(o)))
	}
	compareGolden(t, "cpu.golden", out.String())

	// A program that asks and needs nothing has the function, and starts at its own entry.
	img := imageOf(t, asking(t), 1, Options{})
	var names []string
	for _, s := range img.Symbols {
		if strings.HasPrefix(s.Name, "vr_cpu") {
			names = append(names, s.Name)
		}
	}
	if !slices.Equal(names, []string{amd64.FeaturesFunc}) {
		t.Errorf("the program has the symbols %v", names)
	}
}
