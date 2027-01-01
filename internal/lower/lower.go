package lower

import (
	"go/constant"
	"sort"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// A Package is one checked package of the program to lower.
type Package struct {
	Path   string        // the import path: "main", "encoding/json"
	Result *types.Result // what the checker made of it, without a diagnostic
	Assets []Asset       // selected file snapshots in declaration and path order

	// Assembled has the names that the assembly files of the package
	// define: a function that is declared with //vare:extern and has one of
	// them is not one of C, whose headers are asked about it (SPEC §14.5).
	Assembled map[string]bool
}

// Options change what the lowering writes.
type Options struct {
	// GlobalPositions, when supplied, receives the declaration positions of
	// source variables. Compiler-owned tables have no source declaration.
	GlobalPositions map[*Global]source.Pos

	// DarwinThreads uses the Apple pthread entry in the runtime instead
	// of threads.c when the compiler writes the executable.
	DarwinThreads bool

	NoBoundsCheck bool // leave out the checks of indexes and of slice bounds (SPEC §11.5)

	// Sizes says how large a word of the target is: 64 bits when it is left out.
	// The packages were checked with the same.
	Sizes types.Sizes

	// Rules is the table of the rewrite rules (SPEC §22.6). With one that is off
	// every check and every operation of the source is in the program, also where a
	// constant decides it.
	Rules rewrite.Table

	// Files is how the program names its own files, in the trace of an
	// error (SPEC §9.3), by the name each has in the set: the import
	// path of its package and the name of the file, which is the same
	// wherever the compiler ran. A file that is not here keeps its name.
	Files map[string]string

	// NoFate leaves the grow statements out of the program (SPEC §10.4,
	// -no-fate): they were checked, and no tree ever gets a leaf.
	NoFate bool

	// NoSIMD writes every operation on a vector as a loop over the elements
	// (SPEC §5.4, -no-simd), for a backend without vectors.
	NoSIMD bool

	// TypedSlices gives a slice and a dynamic array a struct of its own for
	// each type of element (Struct.Elem), whose first field points to that
	// type, for the C of -strict-c (SPEC §22.11, SC-6). Without it there is
	// one struct for all slices, SliceType, and one for all dynamic arrays.
	TypedSlices bool

	// ShortNames gives a symbol of more than 31 characters a number in front
	// of it, so that no two symbols are the same in their first 31 (SPEC
	// §22.11, SC-12); Program.Renamed has them.
	ShortNames bool

	// Sites gives every memory operation of the program its source position
	// (SPEC §27.2): the program has the table Sites, and each call that
	// is such an operation has the number of its entry (CallStmt.Site). It is
	// set for the program of a test that keeps a history (-mem-history) and
	// for no other.
	Sites bool

	// CoverFiles asks for the counters of statements (SPEC §22.3, §25.4,
	// cover.go): the names, as the set has them, of the files whose
	// statements are counted. Nil is a program without counters.
	CoverFiles map[string]bool
	// CoverDecisions asks a program with CoverFiles for the counters of its
	// decisions too (-covermode decision, SPEC §22.3, cover.go): of the
	// condition of an if and a for, of an expression with && or ||, of a
	// range loop and of each case of a switch.
	CoverDecisions bool
	// CoverMCDC asks a program with CoverDecisions to record the ways through
	// each decision of two to six conditions too (-covermode mcdc, SPEC §22.3,
	// mcdc.go).
	CoverMCDC bool
	// Correlate adds to a program with Sites what joins a report of the
	// address sanitizer to the history of its trackers (SPEC §27.4): the
	// table of the functions by their names in C (runtime.stepSymbols) and the
	// function that the callback of the sanitizer calls (Program.AsanReport).
	// It is set for the program of a test that keeps a history and is built
	// with -sanitize, and for no other.
	Correlate bool
	// Debug keeps, beside each parameter and variable that the source
	// declares, what a debugger needs: its name, its type and where in the
	// source it is visible (SPEC §25.5, Local.Debug). The program is the same
	// with it and without it.
	Debug bool

	// Links asks for what a call by an address can reach (links.go):
	// CallStmt.Through, Program.Values and Func.Outer. The program is the same
	// with it and without it.
	Links bool

	// Seal ends the start of the program behind the first statements of main
	// (startup.go): the runtime gives no memory of the system from then on. It
	// is set for a program with the safety profile.
	Seal bool

	// NilChecks puts a check in front of every place where the program follows a
	// pointer (nilcheck.go, SPEC §22.8, SP-10). It is set for a program with the
	// safety profile.
	NilChecks bool

	// Whole is the import path of a package of which the program has every
	// function, also those that nothing calls (whole.go), or "": what a rule of
	// the safety profile is asked for a package of the library, and not for a
	// program (SPEC §22.8). WholeUses is the file of the package that names the
	// instances of its generic functions, and is no part of it.
	Whole, WholeUses string

	// CPU is what the program may assume of the processor besides what all of
	// its target have (SPEC §5.4, -cpu), with everything that comes with it.
	CPU cpu.Features

	// Arch is the architecture that the program is for, by its name in Go,
	// amd64 when it is empty: not every one has every instruction for
	// cryptography.
	Arch string

	// Freestanding is for a program without an operating system (SPEC §13):
	// it has no start, only the functions that it exports, and no print.
	Freestanding bool

	// Library is for a library that a program of C loads (SPEC §23.3): its Start
	// is the function libraryStart of the runtime, which returns, and it has no
	// function main.
	Library bool

	// TestTags is, in the program of "varemara test", every tag of a
	// cant list of the package under test (SPEC §15): the program
	// starts by handing them to the runtime, which notes the ones that
	// a test asserts with a route.
	TestTags []*types.TagName

	// Evidence is for the program of "varemara test -evidence" (SPEC §28.3,
	// evidence.go): runtime.evidenceBuild answers true, so the runtime keeps
	// the runs of the tests and writes what they did into the channel of the
	// evidence. Every other program is the same bytes as before.
	Evidence bool
}

// Lower rewrites checked packages into one program of the lowered form.
// The packages come in the order in which their variables get their
// values: a package after the ones it imports. They must have no
// diagnostic of the parser or of the checker.
//
// What a later step of docs/IMPLEMENTATION.md lowers is reported in diags
// as "not implemented yet"; the program is then not complete. Lower fails
// with the tag SymbolClash when two things of the program get one symbol.
func Lower(pkgs []Package, set *source.Set, diags *source.Diagnostics, opts Options) (*Program, error) {
	words := LayoutOf(opts.Sizes)
	l := &lowerer{
		Layout:     words,
		prog:       &Program{Types: words.BuiltinStructs(), words: words},
		set:        set,
		diags:      diags,
		opts:       opts,
		symbols:    map[string]string{},
		numbers:    map[string]int{},
		exports:    map[string]*Func{},
		namesInC:   namesInC(pkgs),
		funcs:      map[*types.Func]*Func{},
		globals:    map[*types.Var]*Global{},
		named:      map[*types.TypeName]Type{},
		looseVars:  map[*Global]bool{},
		namedVars:  map[*Global]bool{},
		strings:    map[string]*Global{},
		stringData: map[string]*Data{},
		runtime:    map[string]*Func{},
		bySymbol:   map[string]*Func{},
		decls:      map[*Func]*funcBody{},
		infos:      map[*types.Package]*types.Info{},
		paramInfo:  map[*types.Var]*types.Info{},
		instTypes:  map[*types.TypeName]string{},
		lits:       map[*ast.FuncLit]*litFunc{},
		homed:      map[ast.Node][]*ast.FuncLit{},
		adapters:   map[adapterKey]*Func{},
		bound:      map[adapterKey]*litFunc{},
		used:       map[*types.Info]map[*types.Var]bool{},
		noStep:     map[string]bool{RuntimePath: true},
	}
	l.pkgs = pkgs
	if opts.Sites {
		l.prog.Sites = []SitePos{{}} // SiteUnavailable
	}
	l.iface.itabs = map[itabKey]*Global{}
	l.iface.itabType = map[int]*Struct{}
	l.iface.wrappers = map[wrapperKey]*Func{}
	for _, pkg := range pkgs {
		l.infos[pkg.Result.Pkg] = pkg.Result.Info
		if pkg.Result.Pkg.NoStep() {
			l.noStep[pkg.Path] = true
		}
		if pkg.Path == types.SimdPath {
			l.hasVectors = true
		}
		if pkg.Path == RuntimePath {
			l.hasRuntime = true
			l.runtimePkg = pkg.Result.Pkg
		}
	}
	for _, s := range l.prog.Types {
		l.symbols[s.Name] = "the built-in type " + s.Name
	}
	// Every name of the program is known before a body is lowered, so
	// that a function can call one that is declared after it.
	for _, pkg := range pkgs {
		l.enter(pkg)
		if err := l.declareFuncs(pkg); err != nil {
			return nil, err
		}
		if err := l.declareGlobals(pkg); err != nil {
			return nil, err
		}
		l.findHandler(pkg)
	}
	// The functions init come behind every other name of the program, so
	// that the number of a symbol <package>_init_<n> takes none of them.
	for _, pkg := range pkgs {
		l.enter(pkg)
		l.declareInits(pkg)
	}
	// The program is what its start reaches (SPEC §16.5): the values of
	// the variables of every package, the function main, and from there
	// every function that one of them names. A piece of a program, in a
	// test, has no start: it is all of its functions.
	for _, pkg := range pkgs {
		l.enter(pkg)
		l.lowerInits(pkg)
		if !l.hasRuntime {
			l.lowerFuncs(pkg)
		}
	}
	l.roots()
	l.reachWhole()
	l.finishInterfaces()
	l.start()
	l.unused()
	l.orderFuncs()
	if opts.ShortNames {
		l.shorten()
	}
	l.finishDebug()
	if l.err != nil {
		return nil, l.err
	}
	return l.prog, nil
}

type lowerer struct {
	*Layout // the types of the target that depend on its word

	prog  *Program
	set   *source.Set
	diags *source.Diagnostics
	opts  Options

	symbols    map[string]string // every symbol, with a description of what has it
	exports    map[string]*Func  // the functions with //vare:export, by their names in C
	namesInC   map[string]bool   // the names that functions of the program have in C, with //vare:export and //vare:extern
	numbers    map[string]int    // the last number that unique gave out for each base
	funcs      map[*types.Func]*Func
	globals    map[*types.Var]*Global
	looseVars  map[*Global]bool         // the variables of the packages and the hidden arrays of their literals: what unused takes away when nothing names it
	namedVars  map[*Global]bool         // the loose ones that the code of a function names
	named      map[*types.TypeName]Type // the lowered type of every named type seen
	anon       []anonStruct             // the struct types without a name
	stepNames  map[*Func]*StaticList    // the entries of the table of writeStepSymbols, with the name of the function as the first part (site.go)
	open       int                      // how many types that are no struct typ is inside of
	cuts       int                      // how many times a type that contains itself was cut (cut.go)
	views      map[string][]*Struct     // the structs of slices and dynamic arrays by their names (Options.TypedSlices, slice.go)
	vecStructs map[string]*Struct       // with Options.NoSIMD: the struct of each vector type (vector.go)
	strings    map[string]*Global       // the header of every string constant
	stringData map[string]*Data         // the bytes of every text of the program
	runtime    map[string]*Func         // the functions of the runtime that the lowering calls
	err        error                    // the first error of the compiler itself, which Lower returns
	complexIn  [2]bool                  // complex64 and complex128 are among the Types of the program (complex.go)

	bySymbol     map[string]*Func // every function, by its symbol
	hasRuntime   bool             // the package runtime is one of the packages
	hasVectors   bool             // the package simd is one of them
	noStep       map[string]bool  // the packages, by import path, whose functions are no steps of a route (SPEC P30)
	runtimePkg   *types.Package   // that package, or nil
	shapes       bool             // the program reaches a function of a package that walks values: the types get their shapes (shape.go)
	reflect      bool             // the program reaches runtime.ReflOf: the shapes carry what reflect reads (reflect.go)
	reflectFns   bool             // the program reaches runtime.MethodFunc: the exported methods of the held types stay (reflect.go)
	reflectFull  bool             // the program reaches runtime.MethodFull: the exported methods of the held types have their types with the receiver (reflect.go)
	reflectCalls bool             // the program reaches runtime.CallFunc: the function types and the methods of the descriptions have the number of their signature (reflect.go, callshape.go)
	callShapeIDs map[string]int   // the number of each of them, by the text of the type
	callShapes   []*FuncPtr       // the signatures that a call through reflect has, each once, in the order found
	reflectPtr   bool             // the program reaches runtime.PtrOf: a pointer type has the description of the pointer to it too (reflect.go)
	grow         *Func            // destiny.growLeaf, once a grow statement was lowered (grow.go)
	printFloat   *Func            // strconv.printFloat, once a float was printed (print.go)
	writeJSON    *Func            // errjson.write, once the JSON of an error was asked for (errjson.go)
	iface        ifaceState       // the descriptions of types and the Itabs
	dbg          debugState       // the types that the debug information describes (debug.go)

	// What a call by an address can reach (links.go).
	linkTypes map[string][]linkedType // the types that have a key, by types.IdentityKey
	linkCount int                     // how many there are
	sealAfter ast.Stmt                // in main, with Options.Seal: the last statement of the start of the program (startup.go)
	through   string                  // the key of the callee that interfaceCallee or valueCallee returned last

	// The package being lowered.
	path   string // its import path
	prefix string // its path as the start of a symbol
	info   *types.Info

	// The function being lowered.
	fn          *Func
	sig         *types.Signature
	vars        map[*types.Var]*Local
	names       map[string]bool // the names of the locals of fn
	ctx         *Local
	frame       *Local   // the frame of the step that the function is, or nil (frame.go)
	given       *Local   // the context that the function was given, when it works on a copy
	results     []*Local // the variables of named results
	resultPtrs  []*Local // the parameters that results are written through, when there are several
	cur         *[]Stmt  // the list that statements are added to
	pos         source.Pos
	site        int                           // the site that the memory operations of the builtin being lowered carry, or NoSite (site.go)
	siteIDs     map[SitePos]int               // the number of each position of Program.Sites
	siteFrame   *Struct                       // the type of the frame variable of a step, with Options.Sites (site.go)
	coverIDs    map[CoverPos]int              // the number of each place of Program.Counters (cover.go)
	coverRefs   [][]*Const                    // the constants that hold the number of each counter, by that number, which sortCounters changes (cover.go)
	counters    *Global                       // the array of the counters, once the first one was written (cover.go)
	coverWrite  *Func                         // runtime.coverWrite, which writes the profile, in a program with counters on a system (cover.go)
	inDecision  int                           // above 0 while a decision is lowered: an && or an || in it is none of its own (cover.go)
	rangeRan    map[*ast.BlockStmt]rangeCount // the body of each range loop whose decision is counted, with what counts it (cover.go)
	checkIDs    map[SitePos]int               // the number of each place of a check in the table of checkPlaces (evidence.go)
	testHelpers map[string]bool               // the files that import "testing", in a program with evidence (evidence.go)
	checkPlaces []SitePos                     // the places of the checks of the test files, in a program with evidence
	checkTable  *Global                       // the table of their places, once the first one was written
	noSite      *Assign                       // the last store of NoSite into the word of a frame, which a store of a number replaces when it comes right behind it
	targets     []*target                     // the loops and switches around the statement being lowered
	labels      int

	// Maps (map.go).
	mapType  *Struct    // the struct of a runtime.MapType
	mapDescs []*mapDesc // the descriptions of the map types of the program

	// defer (defer.go).
	scopes   []*scope           // the blocks of the source around the statement being lowered
	keep     *ast.CallExpr      // the call of a defer statement: its operands are worked out and the call is kept
	kept     *CallStmt          // that call
	preFrame *Local             // the frame of the function init of a package, known before it is pushed (lowerInits)
	places   []panicPlace       // the table of the places of the panics (handler.go), the number n at n-1
	placeIDs map[panicPlace]int // the number of each

	keptSite    *Global                    // and its CallSite, when what it calls has //vare:caller
	placeFrame  *Struct                    // the frame of a resume block (place.go)
	branchFrame *Struct                    // the frame of a branch (place.go)
	replay      map[ast.Expr][]Expr        // while a deferred call of a builtin is written: the values of its arguments
	replayAlloc map[*ast.CallExpr]Expr     // and the allocator of the context at its defer statement
	replayPlace map[ast.Expr]Place         // and the place of a dynamic array that it frees
	fresh       ast.Expr                   // the call whose result, an error, goes to a holder (errlife.go)
	guards      *litGuards                 // what the literal that is being built gives back when a try leaves the function first (errlife.go)
	pkgs        []Package                  // the packages of the program
	stands      map[*types.TagName]*Global // for a tag of an interface method: the list of the tags it stands for, nil for none (ifacetag.go)

	// Function values (closure.go).
	deferred []func()                    // what is lowered when no function is being lowered
	lits     map[*ast.FuncLit]*litFunc   // the function literals of the declarations looked at so far
	homed    map[ast.Node][]*ast.FuncLit // for a function, the literals whose struct is a variable of it
	envLocal map[*ast.FuncLit]Place      // in the function being lowered: the structs of the literals whose home it is
	envPtr   map[*ast.FuncLit]*Local     // and the addresses of the structs that it carries
	adapters map[adapterKey]*Func        // the functions written around functions and methods used as values
	bound    map[adapterKey]*litFunc     // the env structs of method values
	loose    int                         // the function literals outside every function, so far
	captured map[*types.Var]*Local       // in a function literal: the address of every variable it uses of the functions around it

	decls     map[*Func]*funcBody                 // the declaration of every function that the source declares
	descType  *Struct                             // the lowered runtime.FuncDesc (frame.go)
	rtStructs map[string]*Struct                  // the other lowered structs of the runtime, by name (fail.go)
	tags      map[*types.TagName]*Global          // the Tag of every tag that the program uses
	tagList   []*types.TagName                    // those tags, in the order their Tags were made
	stepOf    map[*Func]*Global                   // the description of every function that is a step, or has a fail statement
	infos     map[*types.Package]*types.Info      // what the checker recorded for every package of the program
	instTypes map[*types.TypeName]string          // the symbol of each instance of a generic type that the program uses
	paramInfo map[*types.Var]*types.Info          // for the parameters of an instance of a generic function: what the checker recorded for its copy of the declaration
	used      map[*types.Info]map[*types.Var]bool // for a package, the variables that an expression names
}

// A funcBody is the declaration of a function in the source, and whether
// the program reaches the function (SPEC §16.5): the body of one that
// nothing reaches is never lowered, and the function is not a part of
// the program.
type funcBody struct {
	pkg     Package
	decl    *ast.FuncDecl
	obj     *types.Func
	order   int  // its place among the declarations of the program
	reached bool // something uses the function
}

type anonStruct struct {
	typ     *types.Struct
	lowered *Struct
}

// enter makes pkg the package that is lowered.
func (l *lowerer) enter(pkg Package) {
	l.path = pkg.Path
	l.prefix = symbolPrefix(pkg.Path)
	l.info = pkg.Result.Info
}

// symbolPrefix returns the start of the symbols of a package: its path
// with "__" for every "/" (SPEC §16.5), and "_" for any other character
// that a symbol cannot have, and in front of a digit that the path
// starts with.
func symbolPrefix(path string) string {
	var b strings.Builder
	for i, r := range path {
		if i == 0 && r >= '0' && r <= '9' {
			b.WriteByte('_')
		}
		switch {
		case r == '/':
			b.WriteString("__")
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// GluePrefix is the start of the names in the glue file of the package
// with the import path given (SPEC §14.5), and of the name of that file.
func GluePrefix(path string) string { return symbolPrefix(path) }

// GlueFunc returns the symbol of the function of the glue file that calls
// the function of C which the //vare:extern function name declares, in a
// package with //vare:include.
func GlueFunc(path, name string) string { return "vr_x_" + symbolPrefix(path) + "_" + name }

// GlueVar returns the symbol of the constant of the glue file that has the
// value of the //vare:extern variable name.
func GlueVar(path, name string) string { return "vr_v_" + symbolPrefix(path) + "_" + name }

// declare gives symbol to what the text what describes. Two things with
// one symbol are an error of the compiler with the tag SymbolClash: the
// names of the program are legal, and the compiler cannot build it.
func (l *lowerer) declare(symbol, what string) error {
	if other, taken := l.symbols[symbol]; taken {
		return errors.New(TagSymbolClash, "two things of the program get the same symbol; rename one of them",
			"symbol", symbol, "first", other, "second", what)
	}
	l.symbols[symbol] = what
	return nil
}

// namesInC returns the names of the functions of the packages in C: the ones that
// //vare:export and //vare:extern give them. A symbol that is one of them would be two
// functions of the C that is written (in the package tally: count, whose symbol is
// tally_count, beside a function with //vare:export tally_count), so the function or the
// variable gets a number behind it, as a made-up name does (symbol).
func namesInC(pkgs []Package) map[string]bool {
	names := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Result.Files() {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if obj, _ := pkg.Result.Info.Defs[d.Name].(*types.Func); obj != nil {
					names[obj.Export()], names[obj.Extern()] = true, true
				}
			}
		}
	}
	delete(names, "") // of the functions without one
	return names
}

// isOuterTest reports whether pkg is an outer test package (SPEC §15): its
// path ends in "_test". Its names yield to the ones of the package that it
// tests: the symbol of its Helper is x_test_Helper, and so is the symbol of
// test_Helper in x, and neither name is wrong. The name that is declared
// second (the outer package comes after the package that it imports) gets a
// number behind it, as a made-up name does (symbol); the names that a route
// prints are not changed. Any other package that meets a symbol is an
// error (declare).
func isOuterTest(pkg Package) bool { return strings.HasSuffix(pkg.Path, "_test") }

// unique returns a symbol that starts with base and that nothing has, for
// something the lowering makes itself.
func (l *lowerer) unique(base, what string) string {
	// The numbers below the last one given out for base are taken: a large
	// program has tens of thousands of texts, each a symbol of the same base.
	for n := l.numbers[base] + 1; ; n++ {
		symbol := base + "_" + strconv.Itoa(n)
		if _, taken := l.symbols[symbol]; !taken && !l.namesInC[symbol] {
			l.symbols[symbol] = what
			l.numbers[base] = n
			return symbol
		}
	}
}

// declareFuncs makes the Func of every function of the package, without
// its body.
func (l *lowerer) declareFuncs(pkg Package) error {
	l.noteTestHelpers(pkg)
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.TypeParams != nil {
				continue // generic functions: step 6.4
			}
			obj, _ := l.info.Defs[d.Name].(*types.Func)
			if obj == nil || obj.Name() == "_" || isInit(d) {
				continue // the functions init: declareInits
			}
			sig := obj.Signature()
			if sig == nil {
				continue
			}
			// SPEC §16.5: package_Name, and package_Type_Method.
			name := obj.Name()
			what := "the function "
			if sig.Recv() != nil {
				base := methodBase(sig.Recv().Type())
				if base == nil {
					continue // the checker reported the receiver
				}
				name = base.Obj().Name() + "_" + name
				what = "the method "
			}
			fn := &Func{
				Symbol:  l.prefix + "_" + name,
				Name:    l.path + "." + obj.Name(),
				HasBody: d.Body != nil,
				CPU:     types.CPUFeatures(d),
				Pos:     d.Name.Pos(),
			}
			if sig.Recv() != nil {
				fn.Name = l.path + "." + methodBase(sig.Recv().Type()).Obj().Name() + "." + obj.Name()
			}
			if isOuterTest(pkg) || d.Body != nil && l.namesInC[fn.Symbol] {
				fn.Symbol = l.symbol(fn.Symbol, what+fn.Name)
			} else if err := l.declare(fn.Symbol, what+fn.Name); err != nil {
				return err
			}
			// A function of C or of assembly receives no context (SPEC
			// §14.1).
			fn.Extern, fn.Module = obj.Extern(), obj.Module()
			if fn.Extern != "" {
				fn.HasBody = false
				fn.Variadic = obj.Variadic()
				if fn.Module == "" && len(pkg.Result.Pkg.Includes()) > 0 && !pkg.Assembled[fn.Extern] {
					// The function of the glue file has the parameters of the
					// declaration, and calls the one of C as the header has it.
					fn.Extern, fn.Variadic = GlueFunc(pkg.Path, obj.Name()), 0
				}
			}
			if fn.Export = obj.Export(); fn.Export != "" {
				if other := l.exports[fn.Export]; other != nil {
					l.diags.Add(fn.Pos, "two functions have the name %s in C: %s and %s", fn.Export, other.Name, fn.Name)
				}
				l.exports[fn.Export] = fn
			}
			l.funcParams(fn, sig)
			l.funcs[obj] = fn
			l.bySymbol[fn.Symbol] = fn
			l.decls[fn] = &funcBody{pkg: pkg, decl: d, obj: obj, order: len(l.decls)}
			if !l.hasRuntime {
				// A piece of a program: every function is a part of it.
				l.decls[fn].reached = true
				l.prog.Funcs = append(l.prog.Funcs, fn)
			}
			// The function literals of the declaration get their names
			// now: a default value with one may be lowered in any
			// function that calls this one.
			n := 0
			l.planLits(d, d, fn.Symbol, fn.Name, &n)
		}
	}
	return nil
}

// isInit reports whether d declares a function init (SPEC §6).
func isInit(d *ast.FuncDecl) bool { return d.Recv == nil && d.Name.Name == "init" }

// inits returns the declarations of the functions init of the package, in
// the order of the files and, in a file, of the source: the order in which
// they run.
func inits(pkg Package) []*ast.FuncDecl {
	var list []*ast.FuncDecl
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && isInit(d) && d.Body != nil {
				list = append(list, d)
			}
		}
	}
	return list
}

// declareInits makes the Func of every function init of the package. A
// package may have several: each has a symbol with its number, and the name
// init, which is its step in a route.
func (l *lowerer) declareInits(pkg Package) {
	for _, d := range inits(pkg) {
		obj, _ := l.info.Defs[d.Name].(*types.Func)
		if obj == nil || obj.Signature() == nil {
			continue
		}
		fn := &Func{
			Symbol:  l.unique(l.prefix+"_init", "a function init of the package "+l.path),
			Name:    l.path + ".init",
			HasBody: true,
			CPU:     types.CPUFeatures(d),
			Pos:     d.Name.Pos(),
		}
		l.funcParams(fn, obj.Signature())
		l.funcs[obj] = fn
		l.bySymbol[fn.Symbol] = fn
		l.decls[fn] = &funcBody{pkg: pkg, decl: d, obj: obj, order: len(l.decls)}
		if !l.hasRuntime {
			// A piece of a program: every function is a part of it.
			l.decls[fn].reached = true
			l.prog.Funcs = append(l.prog.Funcs, fn)
		}
	}
}

// funcParams gives fn the parameters and the result of a function with
// the signature sig: the context unless it is a function of C, the
// receiver of a method, the parameters, and a pointer for each result
// when there are several (SPEC §21).
func (l *lowerer) funcParams(fn *Func, sig *types.Signature) {
	if fn.Extern == "" && fn.Export == "" {
		fn.Params = append(fn.Params, &Local{Name: "ctx", Type: l.ContextPtr})
	}
	// A method is a function whose first parameter after the context is
	// the receiver: a struct is copied by the caller.
	if recv := sig.Recv(); recv != nil {
		fn.Params = append(fn.Params, &Local{Name: recv.Name(), Type: l.typ(recv.Type())})
	}
	for i := 0; i < sig.Params().Len(); i++ {
		p := sig.Params().At(i)
		fn.Params = append(fn.Params, &Local{Name: p.Name(), Type: l.typ(p.Type())})
	}
	if fn.Extern != "" {
		// A function of C returns its one result, and cannot fail.
		if sig.Results().Len() == 1 {
			fn.Result = l.typ(sig.Results().At(0).Type())
		}
		return
	}
	// SPEC §21: several results, and every result of a function that can
	// fail, are written through pointers.
	result, through := l.resultShape(sig)
	fn.Result = result
	for i, t := range through {
		fn.Params = append(fn.Params, &Local{Name: "result" + strconv.Itoa(i), Type: &Ptr{Elem: t}})
	}
}

// methodBase returns the type with a name that a method with a receiver
// of type t belongs to: T for T and for *T.
func methodBase(t types.Type) *types.Named {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, _ := t.(*types.Named)
	return named
}

// declareGlobals makes the Global of every variable of the package.
func (l *lowerer) declareGlobals(pkg Package) error {
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.Var {
				continue
			}
			for _, spec := range d.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					obj, _ := l.info.Defs[name].(*types.Var)
					if obj == nil || name.Name == "_" {
						continue
					}
					g := &Global{Symbol: l.prefix + "_" + obj.Name(), Type: l.typ(obj.Type())}
					if isOuterTest(pkg) || obj.Extern() == "" && l.namesInC[g.Symbol] {
						g.Symbol = l.symbol(g.Symbol, "the variable "+l.path+"."+obj.Name())
					} else if err := l.declare(g.Symbol, "the variable "+l.path+"."+obj.Name()); err != nil {
						return err
					}
					l.globals[obj] = g
					if l.opts.GlobalPositions != nil {
						l.opts.GlobalPositions[g] = name.Pos()
					}
					if obj.Extern() != "" {
						g.Extern = GlueVar(pkg.Path, obj.Name())
						g.ReadOnly = true
						l.prog.Globals = append(l.prog.Globals, g)
						continue
					}
					l.looseVars[g] = true
					l.prog.Globals = append(l.prog.Globals, g)
				}
			}
		}
	}
	l.embedAssets(pkg.Assets)
	return nil
}

// lowerInits gives the variables of the package their values, in the
// order the checker found (SPEC §4.1). A constant becomes the start value
// of its Global; everything else is worked out by a function <package>_init
// that the start of the program calls, and right behind it the start calls
// the functions init of the package (SPEC §6): they are a part of every
// program that has the package.
func (l *lowerer) lowerInits(pkg Package) {
	init := &Func{
		Symbol:  l.symbol(l.prefix+"_init", "the start of the variables of the package "+l.path),
		Name:    l.path + ".init",
		HasBody: true,
		Params:  []*Local{{Name: "ctx", Type: l.ContextPtr}},
	}
	// The function literals in the values of the variables of the
	// package are the literals of this function.
	n := 0
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			if d, ok := decl.(*ast.GenDecl); ok && d.Tok == token.Var {
				l.planLits(d, nil, init.Symbol, init.Name, &n)
			}
		}
	}
	// Those of the functions init are numbered on from these (SPEC §21).
	for _, d := range inits(pkg) {
		l.planLits(d, d, init.Symbol, init.Name, &n)
	}
	l.startFunc(init, nil)
	if l.opts.Sites && !l.noStep[l.path] && l.hasRuntime {
		// A memory operation of an initializer is delivered like any
		// other: it stores its number in the word of the frame (site.go).
		// The frame is made known to the lowering now, and is pushed in
		// front of what the function does below, when it is known to do
		// something.
		l.preFrame = &Local{Name: l.localName("frame"), Type: l.siteFrameType()}
		l.frame = l.preFrame
	}
	for _, in := range pkg.Result.Info.InitOrder {
		// A block of its own: an error that the value only looks at is
		// held until the variables have their value (errlife.go).
		l.inScope(func() { l.lowerInit(in) })
	}
	if len(init.Body) > 0 {
		// The function is a step, init: its frame is pushed in front
		// of what it does, now that it is known to do something.
		body := init.Body
		init.Body = nil
		if order := pkg.Result.Info.InitOrder; len(order) > 0 {
			init.Pos = order[0].Rhs.Pos()
		}
		l.pushFrame()
		if first, ok := firstStore(body); ok && l.noSite != nil && l.frame != nil && first.Dst.(*FieldOf).X.(*LocalRef).Local == l.frame {
			// The store of the number of the first operation takes the
			// place of the one of NoSite that the frame starts with.
			if n := len(init.Body); n > 0 && init.Body[n-1] == Stmt(l.noSite) {
				init.Body = init.Body[:n-1]
			}
		}
		init.Body = append(init.Body, body...)
		l.ret(l.pos, nil)
		if _, taken := l.symbols[init.Symbol]; !taken {
			l.symbols[init.Symbol] = "the function that starts the package " + l.path
		}
		l.prog.Funcs = append(l.prog.Funcs, init)
		l.prog.Inits = append(l.prog.Inits, init)
	}
	for _, d := range inits(pkg) {
		obj, _ := l.info.Defs[d.Name].(*types.Func)
		if fn := l.funcs[obj]; fn != nil {
			// Not a call inside the function above, which is the step
			// init itself: the route would have the step twice.
			l.prog.Inits = append(l.prog.Inits, l.reach(fn))
		}
	}
	l.fn, l.frame, l.preFrame = nil, nil, nil
	l.run()
}

// lowerInit gives the variables of one declaration of the package their value.
func (l *lowerer) lowerInit(in *types.Initializer) {
	l.pos = in.Rhs.Pos()
	if len(in.Lhs) == 1 {
		g := l.globals[in.Lhs[0]]
		if isInterface(in.Lhs[0].Type()) {
			// The value goes into an interface while the program
			// starts: its copy is a hidden variable of the package.
			var x Expr
			if g != nil {
				x = l.moved(in.Rhs, in.Lhs[0].Type())
			} else {
				x = l.value(in.Rhs, in.Lhs[0].Type())
			}
			if g != nil && x != nil {
				l.namedVars[g] = true
				l.assign(&GlobalRef{Global: g}, x)
			}
			return
		}
		if c, ok := l.constOf(in.Rhs); ok && g != nil {
			if !isZeroConst(c) {
				g.Init = c
			}
			return
		}
		if tv := l.info.Types[unparen(in.Rhs)]; g != nil && tv.Value != nil && isComplex(g.Type) {
			// A complex constant is the two floats of the variable.
			if s := l.complexStatic(g.Type, tv.Value); s != nil {
				g.Init = s
			}
			return
		}
		if tv := l.info.Types[unparen(in.Rhs)]; g != nil && tv.Value != nil && tv.Value.Kind() == constant.String && g.Type == l.StringType {
			// The header of the text is the start value: the bytes
			// are in the program once, whoever else has the text.
			g.Init = l.stringStatic(constant.StringVal(tv.Value))
			return
		}
		if g != nil {
			// The address of a variable of a package is known
			// before the program runs (static.go).
			if s, ok := l.staticAddr(in.Rhs, in.Lhs[0].Type()); ok {
				g.Init = s
				return
			}
		}
		if lit, ok := unparen(in.Rhs).(*ast.CompositeLit); ok && g != nil && types.Identical(l.typeOf(lit), in.Lhs[0].Type()) {
			// A table of constants is constant data (static.go).
			if s, ok := l.staticLit(lit, in.Lhs[0].Type()); ok {
				if s != nil {
					g.Init = s
				}
				return
			}
		}
		var x Expr
		if g != nil {
			// An error that is read from a place is moved to the
			// variable (errlife.go).
			x = l.moved(in.Rhs, in.Lhs[0].Type())
		} else {
			x = l.expr(in.Rhs)
		}
		if g != nil && x != nil {
			l.namedVars[g] = true
			l.assign(&GlobalRef{Global: g}, x)
		}
		return
	}
	// Several variables of one value, as in a declaration in a
	// function: "var e, ok = m[k]" moves the error of the map.
	places := make([]Place, len(in.Lhs))
	kinds := make([]types.Type, len(in.Lhs))
	for i, v := range in.Lhs {
		kinds[i] = v.Type()
		if g := l.globals[v]; g != nil {
			l.namedVars[g] = true
			places[i] = &GlobalRef{Global: g}
		}
	}
	l.assignValues(places, kinds, []ast.Expr{in.Rhs})
}

// firstStore returns the first statement of body if it stores the number of
// a site into the word of a frame.
func firstStore(body []Stmt) (*Assign, bool) {
	if len(body) == 0 {
		return nil, false
	}
	a, ok := body[0].(*Assign)
	if !ok {
		return nil, false
	}
	f, ok := a.Dst.(*FieldOf)
	if !ok || f.Index != 1 {
		return nil, false
	}
	_, ok = f.X.(*LocalRef)
	return a, ok
}

// isZeroConst reports whether c is the zero value of its type.
func isZeroConst(c *Const) bool {
	return c.Bits == 0 && c.Float == 0 && !(c.Float == 0 && 1/c.Float < 0)
}

// lowerFuncs lowers the bodies of all functions of the package, in the
// order of the source: for a piece of a program, which has no start.
func (l *lowerer) lowerFuncs(pkg Package) {
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Body == nil {
				continue
			}
			obj, _ := l.info.Defs[d.Name].(*types.Func)
			fn := l.funcs[obj]
			if fn == nil || fn.Extern != "" {
				continue
			}
			l.lowerBody(fn, l.decls[fn])
			l.run()
		}
	}
}

// lowerBody lowers the body of the declared function fn, as a function
// of its package.
func (l *lowerer) lowerBody(fn *Func, d *funcBody) {
	if op, on, args, ok := l.atomicFunc(d.pkg.Path, d.obj.Name()); ok && d.obj.Signature().Recv() == nil {
		// An atomic operation: the compiler writes it (atomic.go).
		l.writeAtomic(fn, op, on, args)
		return
	}
	if d.pkg.Path == CPUPath && d.obj.Name() == cpuLoad {
		l.writeCPULoad(fn)
		return
	}
	if isEnabled(d.obj) {
		// The body is for a program that takes the function as a value: a
		// call is a constant (cpu.go).
		l.writeEnabled(fn)
		return
	}
	if op, ok := instruction(d.pkg.Path, d.obj.Name()); ok && d.obj.Signature().Recv() == nil {
		// One instruction of the processor: the compiler writes it
		// (intrinsic.go).
		l.writeInstruction(fn, op)
		return
	}
	savedInfo, savedPath, savedPrefix := l.info, l.path, l.prefix
	l.enter(d.pkg)
	sig := d.obj.Signature()
	l.startFunc(fn, sig)
	l.pos = d.decl.Name.Pos()
	first := 1 // behind the context
	if fn.Export != "" {
		first = 0
	}
	l.declareParams(sig, first)
	l.pushFrame()
	l.ownContext(d.decl.Body)
	l.homeEnvs(d.decl)
	l.sealMain(d)
	l.scoped(d.decl.Body.List)
	l.finishFunc(d.decl.Body)
	l.fn = nil
	l.info, l.path, l.prefix = savedInfo, savedPath, savedPrefix
}

// reach notes that the program uses the declared function fn, and
// returns it. The first use makes the function a part of the program and
// puts the lowering of its body off until no function is being lowered.
// A function that the lowering made itself (a function literal, an
// instance, a function for an Itab) is a part of the program from the
// start: it is made because something uses it.
func (l *lowerer) reach(fn *Func) *Func {
	d := l.decls[fn]
	if l.opts.DarwinThreads && d != nil && d.pkg.Path == RuntimePath {
		// Select the three functions otherwise supplied through threads.c.
		// runtimeFunc checks the replacement signatures before the call.
		switch fn.Symbol {
		case "runtime_osThreadStart":
			return l.runtimeFunc("macThreadStart", BoolType, RawPtr)
		case "runtime_osMutexSize":
			return l.runtimeFunc("macMutexSize", l.UintType)
		case "runtime_osCondSize":
			return l.runtimeFunc("macCondSize", l.UintType)
		}
	}
	if d == nil || d.reached {
		return fn
	}
	d.reached = true
	l.prog.Funcs = append(l.prog.Funcs, fn)
	if ShapePaths[d.pkg.Path] {
		// The program calls into a package that walks values: from
		// here on its types have their shapes (shape.go).
		l.shapes = true
	}
	if d.pkg.Path == RuntimePath {
		l.reachRuntime(d)
	}
	if threadLayer[fn.Extern] && l.hasRuntime && l.prog.Thread == nil {
		// A program that uses the thread layer has the function that
		// a thread starts in, which nothing calls by its name.
		l.prog.Thread = l.runtimeFunc("threadMain", nil, RawPtr)
	}
	if d.decl.Body != nil && fn.Extern == "" {
		l.deferred = append(l.deferred, func() { l.lowerBody(fn, d) })
	}
	return fn
}

// reached reports whether fn is a part of the program.
func (l *lowerer) reached(fn *Func) bool {
	d := l.decls[fn]
	return d == nil || d.reached
}

// roots reaches what a program with a runtime starts with: the function
// rt0 that the entry of the program calls (libraryStart for a library), the function that a Panic
// calls, runtime.runMain, and the function main of the package main. The
// functions that give the variables of the packages their values are
// lowered before; what they name is reached from there.
func (l *lowerer) roots() {
	if !l.hasRuntime {
		return
	}
	l.prog.Check = l.runtimeFunc("panicCheck", nil, Int32Type, Int64Type, Int64Type, Int64Type)
	if !l.opts.Freestanding {
		start := "rt0"
		if l.opts.Library {
			start = "libraryStart"
		}
		l.prog.Start = l.runtimeFunc(start, nil, Int32Type, RawPtr)
	}
	l.runtimeFunc("runMain", nil)
	if l.opts.Sites && l.opts.Correlate {
		// What the callback of the address sanitizer calls (cgen).
		l.prog.AsanReport = l.runtimeFunc("asanExplain", nil, BytePtr, l.UintType, BytePtr)
	}
	if len(l.opts.TestTags) > 0 {
		// What the start of a test program calls first (start).
		l.runtimeFunc("setTestTags", nil, RawPtr, l.IntType)
	}
	if l.coverOn() && !l.opts.Freestanding {
		// What the end of a program with counters calls: the profile is
		// written then (cover.go, writeCover).
		l.coverWrite = l.runtimeFunc("coverWrite", nil)
	}
	l.reachHandler()
	if main := l.bySymbol["main_main"]; main != nil && !l.opts.Freestanding {
		l.reach(main)
	}
	// What C calls, in the order of the packages and of the source.
	var exports []*Func
	for name, fn := range l.exports {
		if name != threadEntry {
			exports = append(exports, fn)
		}
	}
	sort.Slice(exports, func(i, j int) bool { return l.decls[exports[i]].order < l.decls[exports[j]].order })
	for _, fn := range exports {
		l.reach(fn)
	}
}

// unused takes out of the program the variables of the packages that
// it does not reach (SPEC §16.5), as the functions that it does not
// reach were never put in. A variable is reached when the code of a
// function of the program names it (the function that starts a package
// is one, so a variable that gets its value there stays), and when the
// start value of a reached variable has its address; the hidden array
// behind a slice literal stays with the variable whose value is a view
// of it, and the bytes of a string with the start value that has
// them. So a program that has the package unicode for one question has
// the tables of that question and not the other three hundred. A piece
// of a program without a start keeps everything, as it keeps every
// function.
func (l *lowerer) unused() {
	if !l.hasRuntime || l.err != nil {
		return
	}
	keep := map[*Global]bool{}
	text := map[*Data]bool{}
	var reach func(g *Global)
	var walk func(s Static)
	reach = func(g *Global) {
		if keep[g] {
			return
		}
		keep[g] = true
		walk(g.Init)
	}
	walk = func(s Static) {
		switch s := s.(type) {
		case *GlobalAddr:
			reach(s.Global)
		case *DataAddr:
			text[s.Data] = true
		case *StaticList:
			for _, e := range s.Elems {
				walk(e)
			}
		}
	}
	for _, g := range l.prog.Globals {
		if !l.looseVars[g] || l.namedVars[g] {
			reach(g)
		}
	}
	kept := l.prog.Globals[:0]
	for _, g := range l.prog.Globals {
		if keep[g] {
			kept = append(kept, g)
		}
	}
	clear(l.prog.Globals[len(kept):])
	l.prog.Globals = kept
	// The bytes of a string are named by start values only: the ones
	// that only a lost variable had go with it.
	data := l.prog.Data[:0]
	for _, d := range l.prog.Data {
		if text[d] {
			data = append(data, d)
		}
	}
	clear(l.prog.Data[len(data):])
	l.prog.Data = data
}

// orderFuncs puts the functions of the program in the order of the
// source: the declared ones as their packages and files have them, and
// after them the ones that the lowering made, in the order made.
func (l *lowerer) orderFuncs() {
	rank := func(fn *Func) int {
		if d := l.decls[fn]; d != nil {
			return d.order
		}
		return len(l.decls)
	}
	sort.SliceStable(l.prog.Funcs, func(i, j int) bool { return rank(l.prog.Funcs[i]) < rank(l.prog.Funcs[j]) })
}

// startFunc makes fn the function that statements are added to.
func (l *lowerer) startFunc(fn *Func, sig *types.Signature) {
	l.fn = fn
	l.sig = sig
	l.vars = map[*types.Var]*Local{}
	l.captured = map[*types.Var]*Local{}
	l.envLocal = map[*ast.FuncLit]Place{}
	l.envPtr = map[*ast.FuncLit]*Local{}
	l.names = map[string]bool{}
	l.results = nil
	l.resultPtrs = nil
	l.frame = nil
	l.given = nil
	l.targets = nil
	l.scopes = nil
	l.labels = 0
	l.cur = &fn.Body
	l.names["ctx"] = true
	if fn.Export == "" {
		l.ctx = fn.Params[0]
		return
	}
	// Nobody passes a context: the function starts with an empty one (SPEC
	// §13.2), a variable of its own, and its route starts with it.
	l.ctx = &Local{Name: "ctx", Type: l.ContextPtr}
	fn.OwnCtx = l.ctx
	fn.Locals = append(fn.Locals, l.ctx)
	if memoryExports[fn.Export] {
		return
	}
	empty := &Local{Name: "empty", Type: l.ContextType}
	l.names["empty"] = true
	fn.Locals = append(fn.Locals, empty)
	*l.cur = append(*l.cur, &Assign{At: fn.Pos, Dst: &LocalRef{Local: l.ctx}, Src: &AddrOf{X: &LocalRef{Local: empty}}})
}

// declareParams ties the parameters and the named results of the
// function being lowered, whose type is sig, to its locals. first is the
// index of the first parameter after the context: 1, and 2 for a function
// literal, which has env there.
func (l *lowerer) declareParams(sig *types.Signature, first int) {
	fn := l.fn
	if recv := sig.Recv(); recv != nil {
		p := fn.Params[first]
		p.Name = l.localName(orName(p.Name, "recv"))
		l.vars[recv] = p
		l.debugVar(p, recv, debugParam)
		first++
	}
	n := sig.Params().Len()
	for i := 0; i < n; i++ {
		p := fn.Params[first+i]
		// A parameter without a name, or with the name _, still needs
		// a name of its own.
		p.Name = l.localName(orName(p.Name, "arg"))
		l.vars[sig.Params().At(i)] = p
		l.debugVar(p, sig.Params().At(i), debugParam)
	}
	res := sig.Results()
	if res.Len() > 1 || (sig.Cant() && res.Len() > 0) {
		l.resultPtrs = fn.Params[first+n:]
		for _, p := range l.resultPtrs {
			p.Name = l.localName(p.Name)
		}
	}
	if res.Len() > 0 && res.At(0).Name() != "" {
		// Named results are variables of the function, zero at the start.
		for i := 0; i < res.Len(); i++ {
			v := res.At(i)
			local := l.newLocal(orName(v.Name(), "res"), l.typ(v.Type()))
			l.vars[v] = local
			l.debugVar(local, v, debugResult)
			l.results = append(l.results, local)
		}
	}
}

func orName(name, other string) string {
	if name == "" || name == "_" {
		return other
	}
	return name
}

// finishFunc ends the body of a function. One without a result returns
// at its end. One with a result never gets there, as the checker saw; the
// lowered form says so with a Panic, because its statements do not show
// it (a switch whose clauses all return is a row of Ifs).
func (l *lowerer) finishFunc(body *ast.BlockStmt) {
	l.debugBody(body.End())
	if ends(l.fn.Body) {
		return
	}
	l.pos = body.Rbrace
	if !body.Rbrace.IsValid() {
		l.pos = body.Lbrace
	}
	if l.sig.Results().Len() == 0 {
		// A function that can fail did not: its error is nil (ret).
		l.ret(l.pos, nil)
		return
	}
	l.emit(&Panic{At: l.pos, Kind: Unreachable})
}

// localName returns a name for a local of the function that no other
// local has: the name itself, or the name with a number.
func (l *lowerer) localName(name string) string {
	if !l.names[name] {
		l.names[name] = true
		return name
	}
	for n := 1; ; n++ {
		numbered := name + "_" + strconv.Itoa(n)
		if !l.names[numbered] {
			l.names[numbered] = true
			return numbered
		}
	}
}

// newLocal adds a variable to the function.
func (l *lowerer) newLocal(name string, t Type) *Local {
	local := &Local{Name: l.localName(name), Type: t}
	l.fn.Locals = append(l.fn.Locals, local)
	return local
}

// temp puts the value x into a new local that is assigned once, and
// returns the expression that reads it.
func (l *lowerer) temp(x Expr) Expr {
	local := l.newLocal("t", x.Type())
	local.Temp = true
	l.assign(&LocalRef{Local: local}, x)
	return &Load{X: &LocalRef{Local: local}}
}

// emit adds a statement to the current list.
func (l *lowerer) emit(s Stmt) {
	if call, ok := s.(*CallStmt); ok && call.Site != NoSite && l.opts.Sites {
		l.emitSited(call) // the number of its site goes to the frame (site.go)
		return
	}
	*l.cur = append(*l.cur, s)
}

// assign emits "dst = src".
func (l *lowerer) assign(dst Place, src Expr) {
	if l.opts.TypedSlices {
		src = l.pointerTo(dst.Type(), src, WhyBlock)
	}
	if l.cuts > 0 {
		src = l.as(src, dst.Type())
	}
	l.emit(&Assign{At: l.pos, Dst: dst, Src: src})
}

// block runs f with a new list of statements and returns the list.
func (l *lowerer) block(f func()) []Stmt {
	var list []Stmt
	saved := l.cur
	l.cur = &list
	f()
	l.cur = saved
	return list
}

// newLabel returns a label for a Loop or a Block of the function.
func (l *lowerer) newLabel() *Label {
	l.labels++
	return &Label{Name: "L" + strconv.Itoa(l.labels)}
}

// typ returns the lowered type of a type of the checker (SPEC §21).
func (l *lowerer) typ(t types.Type) Type {
	switch t := t.(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.Bool, types.UntypedBool:
			return BoolType
		case types.Int, types.UntypedInt:
			return l.IntType
		case types.Int64:
			return Int64Type
		case types.Int8:
			return Int8Type
		case types.Int16:
			return Int16Type
		case types.Int32, types.UntypedRune:
			return Int32Type
		case types.Uint, types.Uintptr:
			return l.UintType
		case types.Uint64:
			return Uint64Type
		case types.Uint8:
			return Uint8Type
		case types.Uint16:
			return Uint16Type
		case types.Uint32:
			return Uint32Type
		case types.Float32:
			return Float32Type
		case types.Float64, types.UntypedFloat:
			return Float64Type
		case types.String, types.UntypedString, types.Route:
			return l.StringType
		case types.Complex64:
			return l.complexStruct(Complex64Type)
		case types.Complex128, types.UntypedComplex:
			return l.complexStruct(Complex128Type)
		}
		// nil without a type, an error, a tag, a place: one pointer.
		return RawPtr

	case *types.Named:
		obj := t.Obj()
		if lowered, seen := l.named[obj]; seen {
			if lowered == nil {
				// A type that is being lowered and needs itself: a
				// pointer ("type P *P") or a slice ("type T []T").
				return l.ownElem(obj, t)
			}
			return lowered
		}
		st, isStruct := t.Underlying().(*types.Struct)
		if !isStruct {
			l.named[obj] = nil
			cuts := l.cuts
			l.open++
			lowered := l.typ(t.Underlying())
			l.open--
			if own, ok := l.named[obj].(*Struct); ok {
				// Its elements are made of it (ownElem).
				st := lowered.(*Struct)
				own.Fields, own.Elem = st.Fields, st.Elem
			}
			l.named[obj] = lowered
			if l.cuts > cuts && l.open > 0 {
				// Cut because of a type around it: when that is done, it
				// is lowered again as if it came first.
				delete(l.named, obj)
			}
			return lowered
		}
		lowered := &Struct{Packed: st.Packed(), Union: st.Union()}
		what := "the type " + obj.Name()
		if obj.Pkg() != nil {
			what = "the type " + obj.Pkg().Path() + "." + obj.Name()
		}
		if t.Instance() != nil {
			// An instance of a generic type has its type arguments in
			// its symbol.
			lowered.Name = l.typeSymbol(t)
		} else {
			lowered.Name = l.structSymbol(obj, what)
		}
		l.named[obj] = lowered
		l.fields(lowered, st)
		l.prog.Types = append(l.prog.Types, lowered)
		return lowered

	case *types.Vector:
		return l.vecType(l.typ(t.Elem()), t.Len())
	case *types.Mask:
		return l.vecType(&Int{Bits: t.Bits()}, t.Len())
	case *types.Pointer:
		if l.cutAt(t.Elem()) {
			return RawPtr
		}
		return &Ptr{Elem: l.typ(t.Elem())}
	case *types.Array:
		return &Array{Len: t.Len(), Elem: l.typ(t.Elem())}
	case *types.Slice:
		return l.sliceOf(t.Elem())
	case *types.Dynamic:
		return l.dynamicOf(t.Elem())
	case *types.Map:
		return RawPtr
	case *types.Interface:
		return l.InterfaceType
	case *types.Signature:
		return l.FuncValueType
	case *types.Struct:
		for _, a := range l.anon {
			if types.Identical(a.typ, t) {
				return a.lowered
			}
		}
		lowered := &Struct{Packed: t.Packed(), Union: t.Union()}
		lowered.Name = l.unique(l.prefix+"_struct", "a struct type without a name")
		l.anon = append(l.anon, anonStruct{t, lowered})
		l.fields(lowered, t)
		l.prog.Types = append(l.prog.Types, lowered)
		return lowered
	}
	return RawPtr
}

// structSymbol returns the symbol of a named struct type: <package>_<Name>
// for a type of a package, and a made-up one for a type that a function
// declares.
func (l *lowerer) structSymbol(obj *types.TypeName, what string) string {
	prefix := l.prefix
	if obj.Pkg() != nil {
		prefix = symbolPrefix(obj.Pkg().Path())
	}
	symbol := prefix + "_" + obj.Name()
	if obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
		if _, taken := l.symbols[symbol]; !taken {
			l.symbols[symbol] = what
			return symbol
		}
	}
	return l.unique(symbol, what)
}

// fields lowers the fields of a struct type. The struct is known by its
// name before, so that a field may point to it.
func (l *lowerer) fields(lowered *Struct, st *types.Struct) {
	blanks := 0
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		name := f.Name()
		if name == "_" {
			name = "_" + strconv.Itoa(blanks)
			blanks++
		}
		lowered.Fields = append(lowered.Fields, Field{Name: name, Type: l.typ(f.Type())})
	}
}

// constOf returns the value of e when it is a constant of a type that a
// Const can hold: a number or a truth value.
func (l *lowerer) constOf(e ast.Expr) (*Const, bool) {
	tv, ok := l.info.Types[e]
	if !ok || tv.Value == nil {
		return nil, false
	}
	return constValue(l.typ(tv.Type), tv.Value)
}

// constValue returns the constant val as a value of the lowered type t.
func constValue(t Type, val constant.Value) (*Const, bool) {
	switch t := t.(type) {
	case *Bool:
		if val.Kind() != constant.Bool {
			return nil, false
		}
		c := &Const{Typ: t}
		if constant.BoolVal(val) {
			c.Bits = 1
		}
		return c, true
	case *Int:
		v := constant.ToInt(val)
		if v.Kind() != constant.Int {
			return nil, false
		}
		var bits uint64
		if u, exact := constant.Uint64Val(v); exact {
			bits = u
		} else if i, exact := constant.Int64Val(v); exact {
			bits = uint64(i)
		} else {
			return nil, false
		}
		if t.Bits < 64 {
			bits &= 1<<uint(t.Bits) - 1
		}
		return &Const{Typ: t, Bits: bits}, true
	case *Float:
		v := constant.ToFloat(val)
		if v.Kind() != constant.Float {
			return nil, false
		}
		f, _ := constant.Float64Val(v)
		if t.Bits == 32 {
			f32, _ := constant.Float32Val(v)
			f = float64(f32)
		}
		return &Const{Typ: t, Float: f}, true
	}
	return nil, false
}

// stringGlobal returns the read-only Global that holds the header of the
// string constant s. A text is in the program once.
func (l *lowerer) stringGlobal(s string) *Global {
	if g, seen := l.strings[s]; seen {
		return g
	}
	symbol := l.unique("str", "a string constant")
	g := &Global{Symbol: symbol, Type: l.StringType, ReadOnly: true}
	if s != "" {
		data := l.stringData[s]
		if data == nil {
			data = &Data{Symbol: symbol + "_data", Bytes: []byte(s)}
			l.symbols[data.Symbol] = "the bytes of a string constant"
			l.prog.Data = append(l.prog.Data, data)
			l.stringData[s] = data
		}
		g.Init = &StaticList{Typ: l.StringType, Elems: []Static{&DataAddr{Data: data}, l.intConst(int64(len(s)))}}
	}
	l.strings[s] = g
	l.prog.Globals = append(l.prog.Globals, g)
	return g
}

// stringStatic returns the header of the text s as a start value, for a
// string inside constant data. The bytes are in the program once.
func (l *lowerer) stringStatic(s string) Static {
	if s == "" {
		return nil
	}
	data := l.stringData[s]
	if data == nil {
		data = &Data{Symbol: l.unique("str", "a string constant") + "_data", Bytes: []byte(s)}
		l.symbols[data.Symbol] = "the bytes of a string constant"
		l.prog.Data = append(l.prog.Data, data)
		l.stringData[s] = data
	}
	return &StaticList{Typ: l.StringType, Elems: []Static{&DataAddr{Data: data}, l.intConst(int64(len(s)))}}
}

// runtimeFunc returns the function of the package runtime with the name
// and the signature given, without the context, which is its first
// parameter. When the program has the package runtime, the function is
// the one declared there, and a signature that is not the one given is an
// error of the compiler with the tag RuntimeMismatch: the lowering and the
// runtime are written for each other. In a program without the runtime (a
// piece of one, in a test) the function has no body.
func (l *lowerer) runtimeFunc(name string, result Type, params ...Type) *Func {
	return l.reach(l.runtimeDecl(name, result, params...))
}

// runtimeDecl is runtimeFunc for a function that the program does not
// use by this: only its signature is looked at.
func (l *lowerer) runtimeDecl(name string, result Type, params ...Type) *Func {
	if fn, seen := l.runtime[name]; seen {
		return fn
	}
	symbol := RuntimePath + "_" + name
	fn := l.bySymbol[symbol]
	if fn != nil {
		same := Same(fn.Result, result) && len(fn.Params) == len(params)+1
		for i := 0; same && i < len(params); i++ {
			same = Same(fn.Params[i+1].Type, params[i])
		}
		if !same && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler calls it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(result, append([]Type{l.ContextPtr}, params...)))
		}
		l.runtime[name] = fn
		return fn
	}
	if l.hasRuntime && l.err == nil {
		l.err = errors.New(TagRuntimeMismatch, "the package runtime does not have a function that the compiler calls",
			"function", RuntimePath+"."+name, "want", signatureString(result, append([]Type{l.ContextPtr}, params...)))
	}
	fn = &Func{Symbol: symbol, Name: RuntimePath + "." + name, Result: result}
	fn.Params = append(fn.Params, &Local{Name: "ctx", Type: l.ContextPtr})
	for i, t := range params {
		fn.Params = append(fn.Params, &Local{Name: "a" + strconv.Itoa(i), Type: t})
	}
	if _, taken := l.symbols[fn.Symbol]; !taken {
		l.symbols[fn.Symbol] = "the function " + fn.Name
	}
	l.runtime[name] = fn
	l.bySymbol[symbol] = fn
	l.prog.Funcs = append(l.prog.Funcs, fn)
	return fn
}

func paramTypes(params []*Local) []Type {
	list := make([]Type, len(params))
	for i, p := range params {
		list[i] = p.Type
	}
	return list
}

// signatureString writes the types of a function for a message.
func signatureString(result Type, params []Type) string {
	t := &FuncPtr{Params: params, Result: result}
	return t.String()
}

// start writes the functions of the runtime that the compiler writes,
// when every body of the program is lowered: runtime.callEqual,
// runtime.callHash and those for the keys of a map, and the body of runtime.runMain, which gives the
// variables of every package their values and runs its functions init (the
// list Inits), in the order of the imports, and calls the function main of
// the package main.
func (l *lowerer) start() {
	if !l.hasRuntime {
		return
	}
	// The table of functions lists them all, those that the writes below make too.
	defer l.writeProfileFuncs()
	l.writeCurrentContext()
	l.writeHandler()
	l.writeSites()
	l.writeEvidence()
	l.writeEvidenceSites()
	l.writeCover()
	l.writeStepSymbols()
	l.writeCallEqual()
	l.writeCallHash()
	l.writeOutcomes()
	run := l.runtimeFunc("runMain", nil)
	if l.err != nil {
		return
	}
	run.Body = nil
	run.Locals = nil
	ctx := &Load{X: &LocalRef{Local: run.Params[0]}}
	for _, init := range l.prog.Inits {
		run.Body = append(run.Body, &CallStmt{At: run.Pos, Fn: &FuncAddr{Fn: init}, Args: []Expr{ctx}})
	}
	list := l.testTags()
	l.writeOutsideTags() // behind testTags, which names tags too
	if list != nil {
		set := l.runtimeFunc("setTestTags", nil, RawPtr, l.IntType)
		if l.err != nil {
			return
		}
		at := &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: list}}}
		run.Body = append(run.Body, &CallStmt{At: run.Pos, Fn: &FuncAddr{Fn: set}, Args: []Expr{ctx, at, l.intConst(list.Type.(*Array).Len)}})
	}
	if main := l.bySymbol["main_main"]; main != nil && len(main.Params) == 1 && main.Result == nil && !l.opts.Freestanding {
		run.Body = append(run.Body, &CallStmt{At: run.Pos, Fn: &FuncAddr{Fn: main}, Args: []Expr{ctx}})
	}
	run.Body = append(run.Body, &Return{At: run.Pos})
}

// threadEntry is the name in C of the thread entry in a freestanding
// program or a Mac executable linked by the compiler. It is a part of
// the program when the program starts threads, and then the start names it.
const threadEntry = "vr_thread_entry"

// memoryExports has the four functions that a C compiler calls by itself, also
// to clear or to copy a variable (std/runtime/mem_freestanding.vare). They get
// no context at all, because one that is cleared in memset would call memset.
// What they call is plain loops, which do not look at it.
var memoryExports = map[string]bool{"memcpy": true, "memmove": true, "memset": true, "memcmp": true}

// threadLayer has the functions of C that the runtime calls for threads
// and that are no functions of the C library: the backend that writes C
// adds a file with them to the program (cgen.Threads). A program that
// reaches one of them has a Thread, which that file calls.
var threadLayer = map[string]bool{"vr_thread_start": true, "vr_sizeof_mutex": true, "vr_sizeof_cond": true}

// RuntimePath is the import path of the package runtime, which every
// program has (SPEC §16.6).
const RuntimePath = "runtime"

const (
	// TagSymbolClash is the tag of the error that Lower returns when two
	// things of the program get one symbol.
	TagSymbolClash = "SymbolClash"
	// TagRuntimeMismatch is the tag of the error that Lower returns when
	// the package runtime does not have a function that the lowering
	// calls, or has it with another signature.
	TagRuntimeMismatch = "RuntimeMismatch"
)
