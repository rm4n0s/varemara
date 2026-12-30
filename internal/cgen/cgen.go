package cgen

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
)

// Options change what Generate writes.
type Options struct {
	// Set is the set of the source files of the program. With it, the C
	// has #line directives, so that the C compiler, a debugger and the
	// sanitizers show the Varemara file and line (SPEC §16.5).
	Set *source.Set

	// Main asks for the C function main, which makes the C file a whole
	// program: it calls the function rt0 of the runtime (the Start of
	// the lowered program) with a zero context and its own arguments.
	Main bool

	// Library asks, with Main, for the start of a library in the place of the
	// function main (SPEC §23.3): a function that the system calls when it loads
	// the library.
	Library bool

	// Windows says that the file is for Windows. Shown has, for a shared library there, the
	// names of its functions with //vare:export, which say so to the linker (those of the
	// runtime do not); the start of the library is DllMain then.
	Windows bool
	Shown   []string

	// Module says that the file is a module of WebAssembly: the function that the
	// host starts is one of the runtime, and there is no C function main.
	Module bool

	// Part says which functions the file defines.
	Part Part

	// CPU is what the flags of the C compiler let every function use (SPEC
	// §5.4, -cpu).
	CPU cpu.Features

	// StrictC asks for the C of -strict-c, which keeps the rules SC-1 to
	// SC-12 of SPEC §22.11. The steps of M28 make the backend write it; until
	// a rule is kept, the C is what it is without the flag. The program was
	// lowered with lower.Options.NoSIMD, and the C is built with Flags(true).
	StrictC bool

	// Checked asks for the C of the checked mode (SPEC §22.4): strict C in the
	// shapes of docs/qualification/SHAPES-c.md. StrictC is set too.
	Checked bool

	// Rules is the table of the rewrite rules (SPEC §22.6). With Checked no rule
	// of it is used.
	Rules rewrite.Table

	// Sanitizer is the sanitizer that the C is built with. Only strict C asks:
	// it has the lines for that build alone, where the other C has an #if
	// (SPEC §22.11, SC-8).
	Sanitizer Sanitizer

	// SymbolPrefix is what the object files of the system have in front of
	// each name of C: "_" on macOS, and "" elsewhere. The names that the C
	// gives to the linker itself, in __asm__, need it; the C compiler puts it
	// in front of all others.
	SymbolPrefix string
	// Names, when it is not nil, gets the symbol of each function that the file
	// defines, by its name in the C and by the name that the linker sees, when that is
	// another one: the C compilers say by these names how much stack a function takes
	// (SPEC §22.9).
	Names map[string]string

	// Taken has the names that the headers of the prelude define for this target
	// besides those of C11: no function, variable or type of the program gets one.
	Taken []string
}

// A Sanitizer is one of those of the C compilers that a program tells
// something, or that the program is told something by.
type Sanitizer int

// The sanitizers.
const (
	NoSanitizer Sanitizer = iota
	Address
	Thread
)

// A Part is one of the files that a program is written as. A release has
// two when it has functions of the packages under std/crypto, which are
// built with other flags than the rest (SPEC §16.5): Main and Crypto. Both
// files have every type and declare everything; a variable is defined in
// Main.
type Part int

// The files of a program.
const (
	Whole  Part = iota // the whole program is one file
	Main               // everything but the bodies of the functions of std/crypto
	Crypto             // those functions, with copies of the small ones that they use
)

// IsCrypto reports whether f is a function of the package crypto or of one
// under it.
func IsCrypto(f *lower.Func) bool {
	return strings.HasPrefix(f.Name, "crypto/") || strings.HasPrefix(f.Name, "crypto.")
}

// isHelper reports whether f belongs to a package of functions of one or two
// lines, which would be calls between two files. The part Crypto has its own
// copies of them, which the C compiler can put inline.
func isHelper(f *lower.Func) bool {
	return strings.HasPrefix(f.Name, "math/bits.") || strings.HasPrefix(f.Name, "internal/byteorder.")
}

// copied reports whether the file has a copy of f for itself.
func (g *generator) copied(f *lower.Func) bool {
	return !g.checked && g.part == Crypto && f.HasBody && f.Export == "" && isHelper(f)
}

// defines reports whether the body of f is written into the file.
func (g *generator) defines(f *lower.Func) bool {
	switch g.part {
	case Main:
		return f.HasBody && !IsCrypto(f)
	case Crypto:
		return f.HasBody && (IsCrypto(f) || g.copied(f))
	}
	return f.HasBody
}

// Flags returns the flags that the C of this backend is built with, by
// gcc and by clang (SPEC §16.5): C11 with every warning as an error;
// signed arithmetic that wraps around; no assumptions about what two
// pointers of different types can point to; no fusing of a product and a
// sum into one operation (SPEC §7.1); a square root that is the
// instruction of the processor and sets no errno, so that no function of
// the C library is called for it; and the functions of the C library
// that give out memory called as any other function, so that a call is
// never left out and taken as done: an allocator returns nil when there
// is no memory (SPEC §11.4), also for a block that nothing uses. Three warnings
// are off, since they are about the numbers of the program and not about its C:
// a calculation that the C compiler works out itself and that wraps around, and
// a comparison whose result it knows.
//
// The C of Options.StrictC says itself how numbers wrap around, and is built
// without that flag and with the warnings about a conversion that is not
// written out (SPEC §22.11, SC-2 and SC-7). It is plain C11 (SC-1), calls no
// function of <math.h>, and declares the functions of C by their own names with
// the types that the Varemara source gives them, so the C compiler takes none
// of them for one that it knows.
func Flags(strict bool) []string {
	if strict {
		return []string{"-std=c11", "-pedantic-errors", "-Wall", "-Wextra", "-Werror",
			"-Wconversion", "-Wsign-conversion", "-Wmissing-prototypes",
			"-fno-strict-aliasing", "-ffp-contract=off", "-fno-builtin"}
	}
	return []string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-Wno-overflow", "-Wno-type-limits", "-Wno-tautological-compare", "-fwrapv",
		"-fno-strict-aliasing", "-ffp-contract=off", "-fno-math-errno",
		"-fno-builtin-malloc", "-fno-builtin-calloc", "-fno-builtin-realloc", "-fno-builtin-aligned_alloc", "-fno-builtin-free",
	}
}

// returnsTwice has the functions of the C library that return once
// more after a jump back to them (runtime.JumpSave is one).
var returnsTwice = map[string]bool{
	"setjmp": true, "_setjmp": true, "sigsetjmp": true, "__sigsetjmp": true, "vfork": true,
	"vr_jump_save": true, // the runtime's own, for Windows
}

// Generate writes the program as one C11 file: the prelude, the types,
// the prototypes of every function, the data and the globals, then the
// functions. The file builds without a warning under -std=c11 -Wall
// -Wextra -Werror -fwrapv -fno-strict-aliasing with gcc and with clang,
// and does what SPEC §7.1 says, also where C leaves a meaning open.
//
// A function of C or of assembly (SPEC §14.1) is declared under its
// symbol, with the name that the linker looks for beside it: so the
// declaration never meets the one a C header or the C compiler itself has
// for that name, which may differ in a detail that does not matter to a
// call ("const void *", "size_t").
//
// It fails with the tag CWriteFailed when w does, and with the tag NoStart
// when opts.Main is set and the program has no Start. With opts.Checked it fails
// with the tag NoShape for a construct that has no shape.
func Generate(w io.Writer, p *lower.Program, opts Options) error {
	if opts.Main && p.Start == nil {
		return errors.New(TagNoStart, "the program has no package runtime: nothing can start it")
	}
	g := newGenerator(w, p, opts)
	g.collect()
	g.file()
	g.namesOf(opts.Names)
	if err := g.w.Flush(); err != nil {
		return errors.NewErr(TagCWriteFailed, err)
	}
	if g.missing != "" {
		return errors.New(TagNoShape, "the checked mode of the C backend has no shape for a part of this program", "function", g.missingIn, "construct", g.missing)
	}
	return nil
}

func newGenerator(w io.Writer, p *lower.Program, opts Options) *generator {
	g := &generator{
		w:         bufio.NewWriter(w),
		prog:      p,
		words:     p.Words(),
		set:       opts.Set,
		main:      opts.Main && opts.Part != Crypto && !opts.Module,
		module:    opts.Module,
		library:   opts.Library,
		windows:   opts.Windows,
		shown:     opts.Shown,
		part:      opts.Part,
		cpu:       opts.CPU,
		strict:    opts.StrictC || opts.Checked,
		checked:   opts.Checked,
		rules:     opts.Rules,
		sanitizer: opts.Sanitizer,
		prefix:    opts.SymbolPrefix,
		helpers:   map[string]bool{},
		bodies:    map[*lower.Func][]lower.Stmt{},
		externs:   map[string]*lower.Func{},
		open:      map[string]int{},
		declared:  map[string]bool{},
		atomics:   map[string]bool{},
		excused:   map[int]bool{},
		names:     map[any][]any{},
		structs:   map[*lower.Struct]string{},
		fields:    map[*lower.Struct][]string{},
		arrays:    map[string]*arrayType{},
		funcPtrs:  map[string]string{},
		symbols:   map[any]string{},
		addressed: map[*lower.Global]bool{},
		global:    newNames(),
	}
	for _, name := range opts.Taken {
		g.global.used[name] = true
	}
	return g
}

type generator struct {
	mapping *sourceMap
	row     int
	project *Project // non-nil for source-by-source generation
	w       *bufio.Writer
	prog    *lower.Program
	words   *lower.Layout // the types that depend on the size of a word
	set     *source.Set
	main    bool
	module  bool     // Options.Module
	library bool     // with main: the start is the one of a library
	windows bool     // Options.Windows
	shown   []string // Options.Shown
	part    Part
	cpu     cpu.Features // what every function may use

	strict    bool // the C keeps the rules of strict C (Options.StrictC)
	rules     rewrite.Table
	checked   bool   // the C has the shapes of the checked mode (Options.Checked)
	missing   string // the first construct that has no shape there, in the function missingIn
	missingIn string
	writing   string                       // the function that is written now
	ways      *ways                        // its flags
	sanitizer Sanitizer                    // what the strict C is built with
	prefix    string                       // what the linker has in front of each name of C (Options.SymbolPrefix)
	bodies    map[*lower.Func][]lower.Stmt // the functions as strict C writes them (body)
	externs   map[string]*lower.Func       // the one declaration of each function of C in strict C (foreign)
	open      map[string]int               // the ones with a "..." in C, and how many parameters stand before it
	declared  map[string]bool              // which of them have their prototype
	never     map[*lower.Func]bool         // the functions that never return, in strict C (comesBack)
	atomics   map[string]bool              // the C types that the strict C has atomic operations on

	externVars map[string]*lower.Global // the first variable for each constant of a C header, in strict C

	helpers map[string]bool // the helper functions of strict C that the file calls
	user    any             // the function or variable whose names are looked at now (note)
	names   map[any][]any   // what each of them names
	usage   *usage          // what each file uses, for a whole program (links)
	excused map[int]bool    // the exceptions of strict C in the line that is being written (excuse)

	structs       map[*lower.Struct]string   // the C name of every struct type
	fields        map[*lower.Struct][]string // the C names of its fields
	arrays        map[string]*arrayType      // the wrapper of every array type, by the text of the type
	funcPtrs      map[string]string          // the typedef of every type of function pointer
	vectors       bool                       // the program has vectors
	asksCPU       bool                       // the program asks what the processor has
	orderedStruct map[*lower.Struct]bool
	order         []lower.Type           // the structs and arrays, each after what it holds by value
	pending       []lower.Type           // types that are pointed to and not looked at yet
	fnOrder       []*lower.FuncPtr       // the types of function pointers, in the order found
	symbols       map[any]string         // the C name of every *lower.Func, *lower.Global and *lower.Data
	addressed     map[*lower.Global]bool // the globals whose address is the start value of another one
	global        *names                 // the names of the file

	// The function being written.
	flow     *sourceFlow
	locals   map[*lower.Local]string
	may      cpu.Features // what it may use
	depth    int
	ctx      string     // the C name of its context parameter
	pos      source.Pos // where in the source the statement being written comes from
	line     int        // the line of the last #line directive, 0 for none
	drift    int        // the lines written since the last #line directive
	head     bool       // the declarations at the top of a function are written: they need no directive of their own
	lineFile string     // its file
}

// An arrayType is the struct that wraps an array type.
type arrayType struct {
	typ  *lower.Array
	name string
}

// printf writes to the file. An error of the writer stays in the
// bufio.Writer, which Flush reports at the end of Generate.
func (g *generator) printf(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	lines := strings.Count(text, "\n")
	g.drift += lines
	g.row += lines
	_, _ = g.w.WriteString(text)
}

// linef writes one line at the depth of the statement being written.
func (g *generator) linef(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	if g.locals != nil {
		// A declaration, and a line that only closes or opens a block, can
		// make no report of its own: it gets a directive only when the line
		// of the source changes.
		g.lineDirective(!g.head && !braceOnly(text))
	}
	for i := 0; i < g.depth; i++ {
		_, _ = g.w.WriteString("    ")
	}
	_, _ = g.w.WriteString(text)
	if !braceOnly(text) {
		_, _ = g.w.WriteString(g.excuses())
	}
	_ = g.w.WriteByte('\n')
	g.drift++
	g.row++
}

// braceOnly reports whether the line of C closes a block, opens one, or both
// ("}", "{", "} else {").
func braceOnly(text string) bool {
	switch strings.TrimSpace(text) {
	case "}", "{", "} else {":
		return true
	}
	return false
}

// collect gives every type, function, global and constant of the program
// its C name, and finds the order in which the types are defined.
func (g *generator) collect() {
	g.orderedStruct = map[*lower.Struct]bool{}
	// The names of the file: the built-in structs first, then the
	// program's own symbols. In strict C a function of C has its own name,
	// which nothing else gets.
	if g.strict {
		g.foreignNames()
	}
	types := g.words.BuiltinStructs()
	for _, s := range types {
		g.structs[s] = g.global.add0(builtinNames[s.Name])
	}
	for _, s := range g.prog.Types {
		switch {
		case s.Elem != nil:
			types = append(types, s) // its name needs the one of its elements
		case !s.Builtin:
			g.structs[s] = g.global.add(s.Name)
			types = append(types, s)
		}
	}
	for _, s := range types {
		fields := newNames()
		for _, f := range s.Fields {
			g.fields[s] = append(g.fields[s], fields.add(f.Name))
		}
	}
	for _, d := range g.prog.Data {
		g.symbols[d] = g.global.add(d.Symbol)
	}
	for _, v := range g.prog.Globals {
		if g.symbols[v] == "" {
			g.symbols[v] = g.global.add(v.Symbol)
		}
	}
	for _, f := range g.prog.Funcs {
		if g.symbols[f] == "" {
			g.symbols[f] = g.global.add(f.Symbol)
		}
	}

	// Every type that is written somewhere, so that each array and each
	// type of function pointer has its typedef.
	for _, s := range types {
		g.visitType(s)
	}
	for _, v := range g.prog.Globals {
		g.user = v
		g.visitType(v.Type)
		g.addresses(v.Init)
	}
	for _, t := range g.prog.CallShapes {
		g.visitType(t)
	}
	for _, f := range g.prog.Funcs {
		g.user = f
		g.visitType(f.Result)
		for _, p := range f.Params {
			g.visitType(p.Type)
		}
		for _, l := range f.Locals {
			g.visitType(l.Type)
		}
		g.visitStmts(g.body(f))
	}
	// What was only pointed to, until nothing new turns up.
	for len(g.pending) > 0 {
		t := g.pending[0]
		g.pending = g.pending[1:]
		g.visitType(t)
	}
	g.nameViews()
	if g.checked {
		g.checkedLinks()
		g.foreign()
	} else if g.strict {
		g.links()
		g.foreign()
	}
}

// add0 takes a name that the backend made itself.
func (n *names) add0(name string) string {
	n.used[name] = true
	return name
}

// visitType registers t and the types it is made of. A struct or an array
// is put into the order after everything it holds by value.
func (g *generator) visitType(t lower.Type) {
	switch t := t.(type) {
	case *lower.Ptr:
		if t.Elem != nil {
			g.visitPointee(t.Elem)
		}
	case *lower.Vec:
		g.vectors = true
	case *lower.Struct:
		if g.orderedStruct[t] {
			return
		}
		if _, known := g.structs[t]; !known && t.Elem == nil {
			// A struct that the program does not list: it still needs
			// a name and a definition.
			g.structs[t] = g.global.add(t.Name)
			fields := newNames()
			for _, f := range t.Fields {
				g.fields[t] = append(g.fields[t], fields.add(f.Name))
			}
		}
		for _, f := range t.Fields {
			g.visitType(f.Type)
		}
		if !g.orderedStruct[t] {
			g.orderedStruct[t] = true
			g.order = append(g.order, t)
		}
	case *lower.Array:
		key := t.String()
		if _, seen := g.arrays[key]; seen {
			return
		}
		g.visitType(t.Elem)
		name := g.typeID("array_", key, len(g.arrays)+1)
		g.arrays[key] = &arrayType{typ: t, name: name}
		g.order = append(g.order, t)
	case *lower.FuncPtr:
		key := t.String()
		if _, seen := g.funcPtrs[key]; seen {
			return
		}
		g.funcPtrs[key] = g.typeID("fn_", key, len(g.funcPtrs)+1)
		g.fnOrder = append(g.fnOrder, t)
		g.visitPointee(t.Result)
		for _, p := range t.Params {
			g.visitPointee(p)
		}
	}
}

// visitPointee registers a type that is only pointed to, or named in the
// type of a function: its definition may come later, so a struct that
// points to itself is no cycle.
func (g *generator) visitPointee(t lower.Type) {
	if t != nil {
		g.pending = append(g.pending, t)
	}
}

func (g *generator) visitStmts(list []lower.Stmt) {
	for _, s := range list {
		switch s := s.(type) {
		case *lower.Assign:
			g.visitStore(s.Dst)
			g.visitExpr(s.Src)
		case *lower.CallStmt:
			if s.Dst != nil {
				g.visitStore(s.Dst)
			}
			g.visitExpr(s.Fn)
			for _, a := range s.Args {
				g.visitExpr(a)
			}
		case *lower.Atomic:
			if s.Dst != nil {
				g.visitStore(s.Dst)
			}
			g.visitExpr(s.Addr)
			for _, a := range s.Args {
				g.visitExpr(a)
			}
		case *lower.VecStore:
			g.visitExpr(s.Ptr)
			g.visitExpr(s.X)
			if s.Len != nil {
				g.visitExpr(s.Len)
			}
		case *lower.NilCheck:
			g.visitExpr(s.Ptr)
			g.note(panics{})
		case *lower.If:
			g.visitExpr(s.Cond)
			g.visitStmts(s.Then)
			g.visitStmts(s.Else)
		case *lower.Loop:
			g.visitStmts(s.Body)
		case *lower.Block:
			g.visitStmts(s.Stmts)
		case *lower.Return:
			if s.Value != nil {
				g.visitExpr(s.Value)
			}
		case *lower.Panic:
			g.note(panics{})
			for _, a := range s.Args {
				g.visitExpr(a)
			}
		}
	}
}

func (g *generator) visitPlace(p lower.Place) {
	if g.project != nil {
		g.project.bodyType(g.user, p.Type())
		if ref, ok := p.(*lower.LocalRef); ok {
			g.project.occurrences[ref.Local]++
		}
	}
	switch p := p.(type) {
	case *lower.GlobalRef:
		g.note(p.Global)
		g.note(readGlobal{p.Global})
	case *lower.Deref:
		g.visitExpr(p.Ptr)
	case *lower.FieldOf:
		g.visitPlace(p.X)
	case *lower.IndexOf:
		g.visitPlace(p.X)
		g.visitExpr(p.Index)
	case *lower.VecElem:
		g.visitPlace(p.X)
		g.visitExpr(p.Index)
	}
}

func (g *generator) visitExpr(e lower.Expr) {
	if g.project != nil {
		switch e.(type) {
		case *lower.Const, *lower.Zero, *lower.Convert:
			g.project.bodyType(g.user, e.Type())
		}
	}
	switch e := e.(type) {
	case *lower.Const:
		g.visitType(e.Typ)
	case *lower.Zero:
		g.visitType(e.Typ)
	case *lower.Load:
		g.visitPlace(e.X)
	case *lower.AddrOf:
		g.visitPlace(e.X)
	case *lower.Unary:
		g.visitExpr(e.X)
	case *lower.Binary:
		g.visitExpr(e.X)
		g.visitExpr(e.Y)
	case *lower.Convert:
		g.visitType(e.To)
		g.visitExpr(e.X)
	case *lower.FuncAddr:
		g.note(e.Fn)
	case *lower.DataAddr:
		g.note(e.Data)
	case *lower.CPUFeatures:
		g.asksCPU = true
	case lower.VecExpr:
		g.vectors = true
		if g.readable() {
			switch e.(type) {
			case *lower.VecLookup, *lower.VecInstr:
				g.project.neon[g.project.owners[g.user]] = true
			}
		}
		for _, x := range e.Operands() {
			g.visitExpr(x)
		}
	}
}

// file writes the whole C file.
func (g *generator) file() {
	if !g.strict {
		g.printf("%s", prelude)
		g.printf("%s", preludeInt)
		g.program()
		return
	}
	if g.checked {
		g.printf("%s", CheckedHead())
		g.program()
		return
	}
	// The helper functions of strict C stand before the program, which says
	// which ones it calls.
	w := g.w
	var body bytes.Buffer
	g.w = bufio.NewWriter(&body)
	g.program()
	_ = g.w.Flush() // a bytes.Buffer takes everything
	g.w = w
	g.printf("%s", strictHead(g.atomics))
	g.printf("%s", StrictHelpers(slices.Collect(maps.Keys(g.helpers))...))
	_, _ = g.w.Write(body.Bytes())
}

// program writes what stands behind the prelude.
func (g *generator) program() {
	if !g.strict && (g.vectors || slices.ContainsFunc(g.prog.Types, func(s *lower.Struct) bool { return s.Vec != nil })) {
		g.printf("%s", psabi)
	}
	if g.vectors {
		g.printf("%s", preludeSimd)
	}
	if !g.strict && slices.ContainsFunc(g.prog.Funcs, func(f *lower.Func) bool { return f.CPU != 0 }) {
		g.printf("%s", targets)
	}
	if g.asksCPU && !g.strict {
		g.printf("%s", preludeCPU)
	}

	if !g.strict && g.words.Word() != 8 {
		g.printf("%s", prelude32)
	}
	if g.module && g.part != Crypto {
		g.printf("%s", preludeWasm)
	}

	g.programTypes()

	if g.panics() {
		g.printf("\n/* The runtime ends the program for a mistake that a check found. */\n")
	}
	if g.strict && g.panics() && g.prog.Check != nil {
		g.printf("static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	} else if !g.panics() {
		// strict C has no function that nothing calls
	} else if g.prog.Check != nil {
		g.printf("__attribute__((unused)) static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	} else {
		g.printf("_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	}

	if len(g.prog.Funcs) > 0 {
		g.printf("\n/* Functions. */\n")
	}
	for _, f := range g.prog.Funcs {
		if !g.named(f) {
			continue
		}
		g.prototype(f)
	}
	if g.prog.Check != nil && g.panics() {
		end := "__builtin_trap();"
		if g.strict {
			end = "while (true) {\n    }"
		}
		g.printf("\nstatic _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {\n")
		g.printf("    %s(ctx, kind, a, b, c);\n", g.symbols[g.prog.Check])
		g.printf("    %s /* the runtime does not come back */\n}\n", end)
	}

	if len(g.prog.Data)+len(g.prog.Globals) > 0 {
		g.printf("\n/* Constant bytes and variables. */\n")
	}
	if g.part == Crypto {
		g.declareData()
	} else {
		g.defineData()
	}

	for _, f := range g.prog.Funcs {
		if g.defines(f) && g.written(f) {
			g.function(f)
		}
	}
	for _, f := range g.prog.Funcs {
		if f.Extern == lower.ReflectCallExtern && g.part != Crypto {
			g.reflectCall(f)
		}
	}
	if g.part != Crypto {
		g.asanHooks()
	}
	if g.main {
		g.thread()
		g.start()
	}
}

func (g *generator) programTypes() {
	// The names of all struct types, so that any of them can be pointed
	// to before it is defined.
	g.printf("\n/* Types. */\n")
	for _, t := range g.order {
		name := g.typeName(t)
		g.printf("typedef struct %s %s;\n", name, name)
	}
	for _, t := range g.fnOrder {
		g.functionType(t)
	}
	for _, t := range g.order {
		g.typeDef(t)
	}
}

func (g *generator) functionType(t *lower.FuncPtr) {
	var params []string
	for _, p := range t.Params {
		params = append(params, g.passedType(p))
	}
	if len(params) == 0 {
		params = []string{"void"}
	}
	g.printf("typedef %s (*%s)(%s);\n", g.passedType(t.Result), g.funcPtrs[t.String()], strings.Join(params, ", "))
}

func (g *generator) prototype(f *lower.Func) {
	if g.fromHost(f) {
		g.hostFunc(f)
		return
	}
	if g.strict && (f.Extern != "" || f.Export != "") {
		g.foreignFunc(f)
		return
	}
	if f.Extern != "" {
		// A function of C or of assembly, by the name the linker
		// knows.
		// One that returns a second time, after a jump back to
		// it, is said to: the C compiler knows it only by a
		// name that is not written here.
		twice := ""
		if returnsTwice[f.Extern] {
			twice = " __attribute__((returns_twice))"
		}
		g.printf("%s __asm__(%s)%s;\n", g.signature(f), g.linkName(f.Extern), twice)
		return
	}
	if f.Export != "" {
		// C knows it by another name. The declaration says so, and the
		// definition below is that of the same function.
		g.printf("%s%s __asm__(%s);\n", g.export(f), g.signature(f), g.linkName(f.Export))
		return
	}
	g.printf("%s%s;\n", g.storage(f), g.signature(f))
}

// namesOf puts the names of the functions of the file into names (Options.Names), and
// those of the functions of the address sanitizer, which the backend writes itself.
func (g *generator) namesOf(names map[string]string) {
	if names == nil {
		return
	}
	for _, f := range g.prog.Funcs {
		switch {
		case strings.HasPrefix(f.Extern, "vr_asan_"):
			names[g.symbols[f]], names[f.Extern] = f.Extern, f.Extern
		case g.defines(f) && g.written(f):
			names[g.symbols[f]] = f.Symbol
			if f.Export != "" {
				names[f.Export] = f.Symbol
			}
		}
	}
}

// storage returns what stands before the declaration and the definition of
// f: a copy of a function that another file has too belongs to this one.
// (At -O1 gcc puts a function inline only when it is said to be so.)
func (g *generator) storage(f *lower.Func) string {
	if g.strict {
		return g.linkage(f) + g.comesBack(f)
	}
	if g.copied(f) {
		return "__attribute__((unused)) static inline " + g.target(f.CPU)
	}
	return g.linkage(f) + g.target(f.CPU)
}

// declareData declares the constant bytes and the variables, which the part
// Main defines.
func (g *generator) declareData() {
	for _, d := range g.prog.Data {
		if !g.named(d) || g.project != nil && !g.project.external[d] {
			continue
		}
		g.printf("extern const uint8_t %s[%d];\n", g.symbols[d], len(d.Bytes)+1)
	}
	for _, v := range g.prog.Globals {
		if !g.named(v) || g.project != nil && !g.project.external[v] {
			continue
		}
		if v.Extern != "" {
			if g.mapping != nil {
				g.pos = g.project.positions[v]
				g.lineDirective(true)
			}
			g.global0(v)
			continue
		}
		g.printf("extern %s;\n", g.globalDecl(v))
	}
}

// defineData writes the constant bytes and the variables with their values.
func (g *generator) defineData() {
	for _, d := range g.prog.Data {
		if !g.written(d) {
			continue
		}
		// One byte more than the text: the 0 that ends a C string.
		value := cString(d.Bytes)
		if g.strict && len(d.Bytes) > longestString {
			value = g.byteList(d.Bytes)
		}
		g.printf("%sconst uint8_t %s[%d] = %s;\n", g.linkage(d), g.symbols[d], len(d.Bytes)+1, value)
	}
	// A variable whose address is the start value of another one is
	// declared before all of them: two may hold each other's address.
	for _, v := range g.prog.Globals {
		if g.checked && g.project != nil && g.project.external[v] {
			continue // already declared in the shared header
		}
		if g.addressed[v] && g.written(v) {
			first := g.linkage(v)
			if first == "" {
				first = "extern "
			}
			g.printf("%s%s;\n", first, g.globalDecl(v))
		}
	}
	for _, v := range g.prog.Globals {
		if !g.written(v) {
			continue
		}
		if g.mapping != nil {
			g.pos = g.project.positions[v]
			g.lineDirective(true)
		}
		g.global0(v)
	}
}

// thread writes the C function that a new thread starts in, for a
// program that can start one: the file Threads calls it on the new
// thread with the address that the thread was started with, and it calls
// the runtime with a zero context, as main does.
func (g *generator) thread() {
	starts := func(f *lower.Func) bool { return f.Extern == threadStart }
	if g.prog.Thread == nil || !g.written(g.prog.Thread) || g.checked && !slices.ContainsFunc(g.prog.Funcs, starts) {
		return
	}
	g.printf("\n/* The start of a thread. */\n")
	g.printf("void vr_thread_main(void *arg);\n") // threads.c calls it
	g.printf("void vr_thread_main(void *arg) {\n")
	g.printf("    vr_ctx ctx = {0};\n")
	if slices.ContainsFunc(g.prog.Funcs, func(f *lower.Func) bool { return f.Symbol == lower.RuntimePath+"_ProfileStart" }) {
		// Keep the runtime entry frame visible to the sampler when clang
		// would otherwise inline it into the C thread entry.
		g.printf("    void (*volatile entry)(vr_ctx *, void *) = %s;\n", g.symbols[g.prog.Thread])
		g.printf("    entry(&ctx, arg);\n}\n")
		return
	}
	g.printf("    %s(&ctx, arg);\n}\n", g.symbols[g.prog.Thread])
}

// start writes the C function main: the entry of a program built through
// C. The runtime does the rest (SPEC §16.6): it keeps the arguments, gives
// the variables of the packages their values, calls the function main of
// the package main and ends the program.
func (g *generator) start() {
	if g.strict {
		g.printf("%s", strictSanitizerOptions(g.sanitizer))
	} else {
		g.printf("%s", asanOptions)
	}
	if g.shown != nil {
		g.dllMain()
		return
	}
	if g.library {
		// No arguments, and what stands behind them in a program: the
		// environment (std/runtime/start_hosted.vare). That of Windows is asked
		// for by the runtime.
		environment := "environ"
		if g.windows {
			environment = "0"
		}
		g.printf("\n/* The start of the library: the system calls it when it loads it. */\n")
		if !g.windows {
			g.printf("extern char **environ;\n")
		}
		g.printf("__attribute__((constructor)) static void vr_library_start(void) {\n")
		g.printf("    vr_ctx ctx = {0};\n")
		g.printf("    %s(&ctx, -1, (void *)%s);\n}\n", g.symbols[g.prog.Start], environment)
		return
	}
	g.printf("\n/* The start of the program. */\n")
	g.printf("int main(int argc, char **argv) {\n")
	g.printf("    vr_ctx ctx = {0};\n")
	g.printf("    %s(&ctx, (int32_t)argc, (void *)argv);\n", g.symbols[g.prog.Start])
	g.printf("    return 0;\n}\n")
}

// asanOptions is what a program built with the address sanitizer, or
// with the thread sanitizer, tells it: an allocation that is too large
// returns nil, as it does without the sanitizer and as an Allocator
// promises (SPEC §11.4), in place of a report that ends the program.
const asanOptions = `
/* With the address sanitizer: no memory is nil, not the end of the program. */
#if defined(__SANITIZE_ADDRESS__)
#define VR_ASAN 1
#elif defined(__has_feature)
#if __has_feature(address_sanitizer)
#define VR_ASAN 1
#endif
#endif
#if defined(VR_ASAN)
const char *__asan_default_options(void);
const char *__asan_default_options(void) {
    return "allocator_may_return_null=1";
}
#endif

/* The same with the thread sanitizer. */
#if defined(__SANITIZE_THREAD__)
#define VR_TSAN 1
#elif defined(__has_feature)
#if __has_feature(thread_sanitizer)
#define VR_TSAN 1
#endif
#endif
#if defined(VR_TSAN)
const char *__tsan_default_options(void);
const char *__tsan_default_options(void) {
    return "allocator_may_return_null=1";
}
#endif
`

// typeDef writes the definition of a struct or of the wrapper of an
// array, and a check that C gives it the layout the compiler worked out:
// its size, its alignment and where each field is. unsafe.Sizeof,
// Alignof and Offsetof answer with these numbers, so a C compiler that
// lays a struct out in another way stops the build (SPEC §5).
func (g *generator) typeDef(t lower.Type) {
	if g.strict {
		g.strictTypeDef(t)
		return
	}
	name := g.typeName(t)
	layout := fmt.Sprintf("sizeof(%s) == %d && _Alignof(%s) == %d", name, g.words.SizeOf(t), name, g.words.AlignOf(t))
	switch t := t.(type) {
	case *lower.Struct:
		packed := ""
		if t.Packed {
			packed = " __attribute__((packed))"
		}
		if t.Vec != nil {
			// The elements of a vector, in a program without vectors.
			packed = fmt.Sprintf(" __attribute__((aligned(%d)))", g.words.AlignOf(t))
		}
		g.printf("\nstruct%s %s {\n", packed, name)
		for i, f := range t.Fields {
			g.printf("    %s;\n", g.decl(f.Type, g.fields[t][i]))
			layout += fmt.Sprintf(" && offsetof(%s, %s) == %d", name, g.fields[t][i], g.words.OffsetOf(t, i))
		}
		g.printf("};\n")
	case *lower.Array:
		g.printf("\nstruct %s { /* %s */\n    %s[%d];\n};\n", name, t, g.decl(t.Elem, "a"), t.Len)
	}
	g.printf("_Static_assert(%s, \"the layout of %s\");\n", layout, name)
}

// global0 writes the definition of a global variable.
func (g *generator) global0(v *lower.Global) {
	decl := g.linkage(v) + g.globalDecl(v)
	if v.Extern != "" {
		decl = g.globalDecl(v)
		// A constant of a C header: the glue file has it (SPEC §14.5).
		if g.strict {
			if g.externVars[v.Extern] == v {
				g.printf("extern %s;\n", decl)
			}
			return
		}
		g.printf("extern %s __asm__(%s);\n", decl, g.linkName(v.Extern))
		return
	}
	_, isStruct := v.Type.(*lower.Struct)
	_, isArray := v.Type.(*lower.Array)
	_, isVec := v.Type.(*lower.Vec)
	exported := ""
	if g.strict && isNamed(v) {
		exported = " /* exported */"
	}
	switch {
	case v.Init != nil:
		value := g.static(v.Init)
		g.printf("%s = %s;%s%s\n", decl, value, g.excuses(), exported)
	case lower.Empty(v.Type) && !g.strict:
		g.printf("%s;\n", decl)
	case isStruct || isArray || isVec:
		g.printf("%s = %s;%s\n", decl, g.zeroValue(v.Type), exported)
	default:
		g.printf("%s = %s;%s\n", decl, g.constant(&lower.Const{Typ: v.Type}), exported)
	}
	// More names of its address, and of the address behind it, which other
	// files see (a freestanding program's vr_cover_start, SPEC §22.3).
	for i, names := range [][]string{v.Names, v.EndNames} {
		for _, name := range names {
			name = g.prefix + name
			at := g.prefix + g.symbols[v]
			if i == 1 {
				at += " + " + strconv.FormatInt(g.words.SizeOf(v.Type), 10)
			}
			comment := ""
			if g.strict {
				comment = fmt.Sprintf(" /* E-%d */", exceptionNames)
			}
			g.printf("__asm__(%s);%s\n", cString([]byte(".globl "+name+"\n\t.set "+name+", "+at)), comment)
		}
	}
}

// linkName returns the string for the __asm__ behind a declaration, which
// gives it the name of C that the linker knows it by.
func (g *generator) linkName(name string) string {
	return cString([]byte(g.prefix + name))
}

// globalDecl writes the type and the name of a global variable.
func (g *generator) globalDecl(v *lower.Global) string {
	name := g.symbols[v]
	if g.unread(v) {
		name = "volatile " + name // the variable, not what it points to
	}
	decl := g.decl(v.Type, name)
	if v.ReadOnly && v.Extern == "" {
		// (Before the type of a pointer it would be about what the
		// pointer points to.)
		decl = "const " + decl
	}
	return decl
}

// addresses notes the globals whose address the start value s holds.
func (g *generator) addresses(s lower.Static) {
	switch s := s.(type) {
	case *lower.GlobalAddr:
		g.addressed[s.Global] = true
		g.note(s.Global)
		g.note(readGlobal{s.Global})
	case *lower.FuncAddr:
		g.note(s.Fn)
	case *lower.DataAddr:
		g.note(s.Data)
	case *lower.StaticList:
		for _, e := range s.Elems {
			g.addresses(e)
		}
	}
}

// static writes the start value of a global.
func (g *generator) static(s lower.Static) string {
	switch s := s.(type) {
	case *lower.Const:
		return g.constant(s)
	case *lower.DataAddr:
		return "(uint8_t *)" + g.symbols[s.Data]
	case *lower.FuncAddr:
		return g.symbols[s.Fn]
	case *lower.GlobalAddr:
		return "&" + g.symbols[s.Global]
	case *lower.StaticList:
		if g.strict && nothing(s.Typ) {
			return "{0}"
		}
		var parts []string
		for i, e := range s.Elems {
			part := partType(s.Typ, i)
			if g.strict && nothing(part) {
				continue
			}
			if e == nil {
				parts = append(parts, g.staticZero(part))
				continue
			}
			text := g.static(e)
			switch e := e.(type) {
			case *lower.StaticList:
				if st, ok := part.(*lower.Struct); ok && st.Elem != nil {
					// A slice, by the type that the struct has for it.
					text = g.static(&lower.StaticList{Typ: st, Elems: e.Elems})
				}
			case *lower.FuncAddr, *lower.GlobalAddr:
				// An address goes into a pointer of any type.
				if ptr, isPtr := part.(*lower.Ptr); isPtr && g.strict {
					text = g.strictAddress(ptr, e, text)
				} else if isPtr {
					text = "(" + g.typeName(part) + ")" + text
				}
			}
			parts = append(parts, text)
		}
		list := "{" + strings.Join(parts, ", ") + "}"
		if _, isArray := s.Typ.(*lower.Array); isArray {
			return "{" + list + "}" // the struct around the array
		}
		return list
	}
	return "{0}"
}

// partType returns the type of the part i of a struct or array type.
func partType(t lower.Type, i int) lower.Type {
	switch t := t.(type) {
	case *lower.Struct:
		if i < len(t.Fields) {
			return t.Fields[i].Type
		}
	case *lower.Array:
		return t.Elem
	case *lower.Vec:
		return t.Elem
	}
	return nil
}

// zeroValue writes the zero value of the struct, array or vector type t as the
// start value of a variable or of a compound literal: "{0}", and "{}" for a
// type that starts with a part without a size, "[0]func()", in which the
// zero of "{0}" has no place. Both compilers know the empty braces.
func (g *generator) zeroValue(t lower.Type) string {
	for {
		if g.strict {
			return "{0}" // the first part has a size (strictTypeDef)
		}
		if lower.Empty(t) {
			return "{}"
		}
		switch u := t.(type) {
		case *lower.Struct:
			t = u.Fields[0].Type
		case *lower.Array:
			t = u.Elem
		default:
			return "{0}"
		}
	}
}

// staticZero writes the zero value of the type t as a part of a start
// value: every field of a struct, and the first element of an array,
// each in its own braces. Inside a list the short "{0}" is a warning of
// the C compilers for a struct that starts with an array
// (-Wmissing-braces), and a struct with fewer values than fields is one
// too (-Wmissing-field-initializers).
func (g *generator) staticZero(t lower.Type) string {
	if nothing(t) && g.strict {
		return "{0}"
	} else if nothing(t) {
		return "{}"
	}
	switch t := t.(type) {
	case nil:
		return "{0}"
	case *lower.Vec:
		return "{0}"
	case *lower.Array:
		// The struct around the array, and the array.
		return "{{" + g.staticZero(t.Elem) + "}}"
	case *lower.Struct:
		var parts []string
		for _, f := range t.Fields {
			if g.strict && nothing(f.Type) {
				continue
			}
			parts = append(parts, g.staticZero(f.Type))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return g.constant(&lower.Const{Typ: t})
}

// cString writes bytes as a C string literal. Every byte that is not a
// plain character is an octal escape of three digits, which, unlike a
// hexadecimal one, cannot run into the character after it; a question
// mark is escaped because two of them start a trigraph.
func cString(b []byte) string {
	var s strings.Builder
	s.WriteByte('"')
	for _, c := range b {
		switch {
		case c == '"' || c == '\\' || c == '?':
			s.WriteByte('\\')
			s.WriteByte(c)
		case c >= 0x20 && c < 0x7f:
			s.WriteByte(c)
		default:
			fmt.Fprintf(&s, "\\%03o", c)
		}
	}
	s.WriteByte('"')
	return s.String()
}

// TagCWriteFailed is the tag of the error that Generate returns when its
// writer fails.
const TagCWriteFailed = "CWriteFailed"

// TagNoStart is the tag of the error that Generate returns when it is
// asked for the function main of a program that has no runtime.
const TagNoStart = "NoStart"
