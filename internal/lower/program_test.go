package lower_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// loadProgram loads the program in dir with the standard library of the
// compiler, the runtime included, and lowers it. The program must have no
// diagnostic.
func loadProgram(t *testing.T, dir string) (*lower.Program, []*build.Package) {
	t.Helper()
	return loadProgramWith(t, dir, lower.Options{})
}

// loadProgramWith is loadProgram with options for the lowering.
func loadProgramWith(t *testing.T, dir string, opts lower.Options) (*lower.Program, []*build.Package) {
	t.Helper()
	return loadProgramIn(t, dir, &build.Config{}, opts)
}

// loadProgramIn is loadProgramWith with a configuration of the loader: a
// library that is not the one of the compiler, for one.
func loadProgramIn(t *testing.T, dir string, conf *build.Config, opts lower.Options) (*lower.Program, []*build.Package) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := conf.LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	var prog *lower.Program
	if diags.Len() == 0 {
		lowered := make([]lower.Package, len(pkgs))
		for i, p := range pkgs {
			lowered[i] = lower.Package{Path: p.Path, Result: p.Result}
		}
		if prog, err = lower.Lower(lowered, set, &diags, opts); err != nil {
			t.Fatal(err)
		}
	}
	if diags.Len() != 0 {
		var msg bytes.Buffer
		diags.Sort(set)
		if err := diags.Print(&msg, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("%s has diagnostics:\n%s", dir, msg.String())
	}
	return prog, pkgs
}

// mainFuncs returns the functions of the package main of a dump: the
// rest of a program, the runtime and the library, is the same for every
// program and not what a golden file of a program is about.
func mainFuncs(dump string) string {
	var out strings.Builder
	for _, block := range strings.SplitAfter(dump, "\n}\n") {
		if at := strings.Index(block, "func main_"); at >= 0 && (at == 0 || block[at-1] == '\n') {
			out.WriteString(strings.TrimLeft(block[at:], "\n"))
			out.WriteString("\n")
		}
	}
	return out.String()
}

// TestProgramGolden lowers every program of testdata/lower, a directory
// each, with the runtime and the library that it imports, and compares
// the functions of its package main with the file main.lir next to it.
// These are the programs whose lowered form needs the runtime: the
// context, whose allocators have a type of the runtime.
func TestProgramGolden(t *testing.T) {
	entries, err := os.ReadDir("../../testdata/lower")
	if err != nil {
		t.Fatal(err)
	}
	programs := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		programs++
		t.Run(entry.Name(), func(t *testing.T) {
			compareProgram(t, filepath.Join("../../testdata/lower", entry.Name()), "main.lir", lower.Options{})
		})
	}
	if programs == 0 {
		t.Fatal("no program in testdata/lower")
	}
}

// TestNoSIMDGolden lowers the program with vectors once more with the
// option NoSIMD: every operation on them is a loop over the elements, and
// nothing of a vector is left for a backend.
func TestNoSIMDGolden(t *testing.T) {
	compareProgram(t, "../../testdata/lower/vectors", "nosimd.lir", lower.Options{NoSIMD: true})
}

// TestSitesGolden lowers the program of testdata/lower/sites once more with
// the option Sites (SPEC §27.2): the calls that are memory operations carry
// the number of their position. The golden file sites.lir is that dump, and
// main.lir, of the same program without the option, has no site (step 55.1).
func TestSitesGolden(t *testing.T) {
	compareProgram(t, "../../testdata/lower/sites", "sites.lir", lower.Options{Sites: true})
}

// compareProgram lowers the program in dir and compares the functions of
// its package main with the golden file of that name in dir.
func compareProgram(t *testing.T, dir, name string, opts lower.Options) {
	t.Helper()
	prog, _ := loadProgramWith(t, dir, opts)
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	got := mainFuncs(out.String())
	if got == "" {
		t.Fatalf("no function of the package main in the dump of %s", dir)
	}
	golden := filepath.Join(dir, name)
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("the dump differs from %s:\n%s", golden, got)
	}
}

// TestRuntimeContext checks that the struct Context of the package
// runtime is the context of the lowered form (SPEC §21): the same fields
// in the same order, at the same places. The compiler reads and writes
// the fields of the one, and the runtime those of the other.
func TestRuntimeContext(t *testing.T) {
	_, pkgs := loadProgram(t, "../../testdata/lower/context")
	var runtime *types.Package
	for _, p := range pkgs {
		if p.Path == lower.RuntimePath {
			runtime = p.Result.Pkg
		}
	}
	if runtime == nil {
		t.Fatal("the program has no package runtime")
	}
	obj, ok := runtime.Scope().Lookup("Context").(*types.TypeName)
	if !ok {
		t.Fatal("the package runtime has no type Context")
	}
	st, ok := obj.Type().Underlying().(*types.Struct)
	if !ok {
		t.Fatalf("runtime.Context is %s, not a struct", obj.Type().Underlying())
	}
	want := lower.ContextType
	if st.NumFields() != len(want.Fields) {
		t.Fatalf("runtime.Context has %d fields, the context of the lowered form %d", st.NumFields(), len(want.Fields))
	}
	if got, size := types.Sizes64.Sizeof(obj.Type()), lower.Sizeof(want); got != size {
		t.Errorf("runtime.Context has %d bytes, the context of the lowered form %d", got, size)
	}
	if got, align := types.Sizes64.Alignof(obj.Type()), lower.Alignof(want); got != align {
		t.Errorf("runtime.Context has the alignment %d, the context of the lowered form %d", got, align)
	}
	offsets := types.Sizes64.Offsetsof(st)
	for i, f := range want.Fields {
		have := st.Field(i)
		if !strings.EqualFold(have.Name(), f.Name) {
			t.Errorf("field %d: runtime.Context has %s, the context of the lowered form %s", i, have.Name(), f.Name)
		}
		if got, size := types.Sizes64.Sizeof(have.Type()), lower.Sizeof(f.Type); got != size {
			t.Errorf("field %s: %d bytes in runtime.Context, %d in the lowered form", f.Name, got, size)
		}
		if offsets[i] != lower.Offsetof(want, i) {
			t.Errorf("field %s: at %d in runtime.Context, at %d in the lowered form", f.Name, offsets[i], lower.Offsetof(want, i))
		}
	}
	// The two fields that a program assigns are allocators.
	alloc, ok := runtime.Scope().Lookup("Allocator").(*types.TypeName)
	if !ok {
		t.Fatal("the package runtime has no type Allocator")
	}
	for _, i := range []int{2, 3} {
		if !types.Identical(st.Field(i).Type(), alloc.Type()) {
			t.Errorf("field %s of runtime.Context is %s, want %s", st.Field(i).Name(), st.Field(i).Type(), alloc.Type())
		}
	}
}

// TestRuntimeMap checks that the runtime reads what the compiler writes
// for a map (SPEC §21): the struct MapType has the fields of the
// description of a map type, in their order, a pointer first and numbers
// after it; and the iterator of a range loop, which the compiler keeps in
// three numbers of the function, is three numbers in the runtime too.
func TestRuntimeMap(t *testing.T) {
	_, pkgs := loadProgram(t, "../../testdata/lower/maps")
	var runtime *types.Package
	for _, p := range pkgs {
		if p.Path == lower.RuntimePath {
			runtime = p.Result.Pkg
		}
	}
	if runtime == nil {
		t.Fatal("the program has no package runtime")
	}
	structOf := func(name string) *types.Struct {
		obj, ok := runtime.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			t.Fatalf("the package runtime has no type %s", name)
		}
		st, ok := obj.Type().Underlying().(*types.Struct)
		if !ok {
			t.Fatalf("runtime.%s is no struct", name)
		}
		return st
	}

	mt := structOf("MapType")
	want := []string{"Key", "KeySize", "ElemSize", "EntrySize", "KeyOffset", "ElemOffset", "Align"}
	if mt.NumFields() != len(want) {
		t.Fatalf("runtime.MapType has %d fields, want %d", mt.NumFields(), len(want))
	}
	offsets := types.Sizes64.Offsetsof(mt)
	for i, name := range want {
		f := mt.Field(i)
		if f.Name() != name || types.Sizes64.Sizeof(f.Type()) != 8 || offsets[i] != int64(i)*8 {
			t.Errorf("field %d of runtime.MapType is %s, %d bytes at %d; want %s, 8 bytes at %d", i, f.Name(), types.Sizes64.Sizeof(f.Type()), offsets[i], name, i*8)
		}
	}

	it := structOf("mapIter")
	if it.NumFields() != 3 || types.Sizes64.Sizeof(it) != 24 {
		t.Errorf("runtime.mapIter has %d fields and %d bytes, want 3 and 24", it.NumFields(), types.Sizes64.Sizeof(it))
	}
}

// TestMapEntry checks the layout of an entry of a map: the sequence
// number, then the key and the value, each at a multiple of its own
// alignment, and the size a multiple of the largest one.
func TestMapEntry(t *testing.T) {
	pair := &lower.Struct{Name: "pair", Fields: []lower.Field{{Name: "a", Type: lower.Uint8Type}, {Name: "b", Type: lower.Int64Type}}}
	tests := []struct {
		name                           string
		key, elem                      lower.Type
		keyOffset, elemOffset, size, a int64
	}{
		{"int to int", lower.IntType, lower.IntType, 8, 16, 24, 8},
		{"byte to byte", lower.Uint8Type, lower.Uint8Type, 8, 9, 16, 8},
		{"byte to int", lower.Uint8Type, lower.Int64Type, 8, 16, 24, 8},
		{"int32 to bool", lower.Int32Type, lower.BoolType, 8, 12, 16, 8},
		{"string to pointer", lower.StringType, lower.RawPtr, 8, 24, 32, 8},
		{"struct to int16", pair, lower.Int16Type, 8, 24, 32, 8},
		{"bool to nothing", lower.BoolType, &lower.Struct{Name: "empty"}, 8, 9, 16, 8},
		{"int to interface", lower.IntType, lower.InterfaceType, 8, 16, 32, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keyOffset, elemOffset, size, align := lower.Layout64.MapEntry(tt.key, tt.elem)
			if keyOffset != tt.keyOffset || elemOffset != tt.elemOffset || size != tt.size || align != tt.a {
				t.Errorf("MapEntry = %d, %d, %d, %d; want %d, %d, %d, %d", keyOffset, elemOffset, size, align, tt.keyOffset, tt.elemOffset, tt.size, tt.a)
			}
		})
	}
}

// TestThread checks what the lowered form says of a program that uses
// the thread layer (SPEC §16.6): it has the function that a new thread
// starts in, which nothing calls by its name, and a program without
// threads does not have it.
func TestThread(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{"a program that starts threads", "../../testdata/run/9.2-threads", "runtime_threadMain"},
		{"a program that keeps a place and starts no thread", "../../testdata/run/9.1-events", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, _ := loadProgram(t, tt.dir)
			got := ""
			if prog.Thread != nil {
				got = prog.Thread.Symbol
			}
			if got != tt.want {
				t.Errorf("Thread is %q, want %q", got, tt.want)
			}
			if tt.want == "" {
				return
			}
			reached := false
			for _, fn := range prog.Funcs {
				reached = reached || fn == prog.Thread
			}
			if !reached {
				t.Error("the function of a thread is no function of the program")
			}
			var dump bytes.Buffer
			if err := lower.Dump(&dump, prog); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(dump.String(), "\nthread runtime_threadMain\n") {
				t.Error("the dump does not name the function of a thread")
			}
		})
	}
}

// TestAtomic checks that the compiler writes every function of
// sync/atomic that is named after an atomic operation (SPEC §12.2): the
// program of testdata/lower/atomic calls each of them, and each has one
// Atomic statement of the right kind as its body. A function that kept
// the body of its source would work, and not be atomic.
func TestAtomic(t *testing.T) {
	prog, _ := loadProgram(t, "../../testdata/lower/atomic")
	ops := []struct {
		prefix string
		op     lower.AtomicOp
	}{
		{"CompareAndSwap", lower.AtomicCompareAndSwap}, {"Load", lower.AtomicLoad}, {"Store", lower.AtomicStore},
		{"Swap", lower.AtomicSwap}, {"Add", lower.AtomicAdd}, {"And", lower.AtomicAnd}, {"Or", lower.AtomicOr},
	}
	found := map[lower.AtomicOp]int{}
	total := 0
	for _, fn := range prog.Funcs {
		name := strings.TrimPrefix(fn.Symbol, "sync__atomic_")
		if name == fn.Symbol || strings.Contains(name, "_") {
			continue // another package, or a method of a type
		}
		total++
		var want lower.AtomicOp
		for _, o := range ops {
			if strings.HasPrefix(name, o.prefix) {
				want = o.op
				break
			}
		}
		if len(fn.Body) == 0 {
			t.Errorf("%s has no body", fn.Name)
			continue
		}
		atomic, ok := fn.Body[0].(*lower.Atomic)
		if !ok || atomic.Op != want {
			t.Errorf("%s: the body does not start with the atomic operation %v", fn.Name, want)
			continue
		}
		if _, ends := fn.Body[len(fn.Body)-1].(*lower.Return); !ends || len(fn.Body) != 2 {
			t.Errorf("%s: the body is %d statements, want the operation and a return", fn.Name, len(fn.Body))
		}
		found[want]++
	}
	// Go has 39 of them: for int32, uint32, int64, uint64 and uintptr
	// the seven operations, and for a pointer the four without
	// arithmetic.
	if total != 39 {
		t.Errorf("%d functions of sync/atomic are in the program, want 39", total)
	}
	for _, o := range ops {
		want := 6
		if o.op == lower.AtomicAdd || o.op == lower.AtomicAnd || o.op == lower.AtomicOr {
			want = 5
		}
		if found[o.op] != want {
			t.Errorf("%d functions are the operation %v, want %d", found[o.op], o.op, want)
		}
	}

	// The runtime has a few for itself, under another name.
	prog, _ = loadProgram(t, "../../testdata/run/9.4-counter")
	seen := 0
	for _, fn := range prog.Funcs {
		if !strings.HasPrefix(fn.Symbol, "runtime_atomic") {
			continue
		}
		seen++
		if _, ok := fn.Body[0].(*lower.Atomic); !ok {
			t.Errorf("%s: the body does not start with an atomic operation", fn.Name)
		}
	}
	if seen == 0 {
		t.Error("a program with locks has no atomic operation of the runtime")
	}
}

// TestNilMapParam asks which assignments to an element of a map look for a
// parameter that is nil (SPEC §5): those through the name of a parameter
// or of a receiver, and no other.
func TestNilMapParam(t *testing.T) {
	const src = `package main

type Set map[string]int

type Box struct{ m map[string]int }

var global map[string]int

func (s Set) receiver()                        { s["a"] = 1 }
func param(m map[string]int)                   { m["a"] = 1 }
func parens(m map[string]int)                  { (m)["a"] = 1 }
func add(m map[string]int)                     { m["a"] += 1 }
func inc(m map[string]int)                     { m["a"]++ }
func tuple(m map[string]int)                   { m["a"], global = 1, nil }
func appended(m map[string][dynamic]int)       { m["a"] = append(m["a"], 1) }
func literal(m map[string]int)                 { func() { m["a"] = 1 }() }
func generic[M ~map[string]int](m M)           { m["a"] = 1 }
func rangeKey(m map[string]int)                { for m["a"] = range 1 {} }
func rangeValue(m map[string]int)              { for _, m["a"] = range []int{1} {} }

func result() (m map[string]int)               { m["a"] = 1; return }
func deref(p *map[string]int)                  { (*p)["a"] = 1 }
func field(b Box)                              { b.m["a"] = 1 }
func local(p map[string]int)                   { m := p; m["a"] = 1 }
func package_()                                { global["a"] = 1 }
func ranged(all []map[string]int)              { for _, m := range all { m["a"] = 1 } }
func read(m map[string]int) int                { return m["a"] }
func rangeRead(m map[string]int)               { for k, v := range m { global[k] = v } }
func literalResult(p map[string]int) {
	func() (m map[string]int) { m["a"] = 1; return }()
}

func main() {
	Set(nil).receiver()
	param(nil)
	parens(nil)
	add(nil)
	inc(nil)
	tuple(nil)
	appended(nil)
	literal(nil)
	generic(global)
	rangeKey(nil)
	rangeValue(nil)
	rangeRead(nil)
	result()
	deref(&global)
	field(Box{})
	local(nil)
	package_()
	ranged(nil)
	read(nil)
	literalResult(nil)
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	prog, _ := loadProgram(t, dir)
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(mainFuncs(out.String()), "\n}\n")
	tests := []struct {
		name  string // as the dump names the function, without "main_"
		looks bool
	}{
		{"Set_receiver", true},
		{"param", true},
		{"parens", true},
		{"add", true},
		{"inc", true},
		{"tuple", true},
		{"appended", true},
		{"literal_func1", true},
		{"generic", true},
		{"rangeKey", true},
		{"rangeValue", true},
		{"rangeRead", false},
		{"result", false},
		{"deref", false},
		{"field", false},
		{"local", false},
		{"package_", false},
		{"ranged", false},
		{"read", false},
		{"literalResult_func1", false},
	}
	for _, tt := range tests {
		found := false
		for _, block := range blocks {
			head, _, _ := strings.Cut(strings.TrimLeft(block, "\n"), "(")
			if head != "func main_"+tt.name && !strings.HasPrefix(head, "func main_"+tt.name+"__") {
				continue
			}
			found = true
			if got := strings.Contains(block, "panicNilMapParam"); got != tt.looks {
				t.Errorf("%s: a look for a nil parameter is %t, want %t:\n%s", tt.name, got, tt.looks, block)
			}
		}
		if !found {
			t.Errorf("no function main_%s in the dump", tt.name)
		}
	}
	if t.Failed() {
		t.Log(mainFuncs(out.String()))
	}
}

// TestCoverDecisionsGolden lowers the program of testdata/lower/cover with
// the option CoverDecisions too (step 27.9, SPEC §22.3): besides the runs of
// statements, the table has two counters for each decision, the condition of
// an if and of a for, true and false, and one for each case of the switch
// with its place, which has a default and so no way past all cases. The
// golden file is cover-decisions.table.
// covers: VR-1952
func TestCoverDecisionsGolden(t *testing.T) {
	const dir = "../../testdata/lower/cover"
	opts := lower.Options{CoverFiles: map[string]bool{filepath.Join(dir, "main.vare"): true}, CoverDecisions: true}
	prog, _ := loadProgramWith(t, dir, opts)
	kinds := []string{"statements", "true", "false", "case", "nocase"}
	var table strings.Builder
	for i, c := range prog.Counters {
		fmt.Fprintf(&table, "%d %s:%d:%d-%d:%d %s", i, filepath.Base(c.File), c.Line, c.Col, c.EndLine, c.EndCol, kinds[c.Kind])
		switch c.Kind {
		case lower.CoverStatements:
			fmt.Fprintf(&table, " %d", c.Stmts)
		case lower.CoverCase, lower.CoverNoCase:
			fmt.Fprintf(&table, " of %d:%d", c.SwitchLine, c.SwitchCol)
		}
		table.WriteString("\n")
	}
	golden := filepath.Join(dir, "cover-decisions.table")
	if *update {
		if err := os.WriteFile(golden, []byte(table.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if table.String() != string(want) {
		t.Errorf("the table differs from %s:\n%s", golden, table.String())
	}
}

// TestCoverGolden lowers the program of testdata/lower/cover once more with
// the option CoverFiles (SPEC §22.3, §25.4, step 42.11): a counter in front of
// each run of statements that are always executed together, as an atomic addition to a word of the array of the counters. The golden file cover.lir
// is that dump; main.lir, of the same program without the option, has none;
// cover.table has the table of the places of the counters (Program.Counters),
// sorted by line and column, each with its number of statements (step 27.8).
// covers: VR-2474
func TestCoverGolden(t *testing.T) {
	const dir = "../../testdata/lower/cover"
	opts := lower.Options{CoverFiles: map[string]bool{filepath.Join(dir, "main.vare"): true}}
	compareProgram(t, dir, "cover.lir", opts)
	prog, _ := loadProgramWith(t, dir, opts)
	var table strings.Builder
	for i, c := range prog.Counters {
		fmt.Fprintf(&table, "%d %s:%d:%d-%d:%d %d\n", i, filepath.Base(c.File), c.Line, c.Col, c.EndLine, c.EndCol, c.Stmts)
	}
	golden := filepath.Join(dir, "cover.table")
	if *update {
		if err := os.WriteFile(golden, []byte(table.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if table.String() != string(want) {
		t.Errorf("the table differs from %s:\n%s", golden, table.String())
	}
	// Without the option: no counter anywhere.
	plain, _ := loadProgramWith(t, dir, lower.Options{})
	if len(plain.Counters) != 0 {
		t.Errorf("a program without the option has %d counters", len(plain.Counters))
	}
}

// TestModuleCacheTarget checks which cache lookup reaches the program even
// when the host cannot execute it. On Darwin only the module cache follows
// XDG. On Windows the OS lookup reads LocalAppData.
func TestModuleCacheTarget(t *testing.T) {
	for _, tt := range []struct {
		target  string
		osCache bool
	}{
		{"darwin/arm64", false},
		{"darwin/amd64", false},
		{"windows/amd64", true},
		{"linux/amd64", true},
	} {
		t.Run(tt.target, func(t *testing.T) {
			prog, _ := loadProgramIn(t, "../../testdata/lowercheck/module-cache", &build.Config{Target: tt.target}, lower.Options{})
			if funcByName(prog, "vare__mod_CacheDir") == nil {
				t.Fatal("module cache lookup is missing")
			}
			if got := funcByName(prog, "os_UserCacheDir") != nil; got != tt.osCache {
				t.Errorf("reaches os.UserCacheDir = %t, want %t", got, tt.osCache)
			}
		})
	}
}
