package lower_test

import (
	"bytes"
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
	set := source.NewSet()
	var diags source.Diagnostics
	conf := &build.Config{}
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
		if prog, err = lower.Lower(lowered, set, &diags, lower.Options{}); err != nil {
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
			dir := filepath.Join("../../testdata/lower", entry.Name())
			prog, _ := loadProgram(t, dir)
			var out bytes.Buffer
			if err := lower.Dump(&out, prog); err != nil {
				t.Fatal(err)
			}
			got := mainFuncs(out.String())
			if got == "" {
				t.Fatalf("no function of the package main in the dump of %s", dir)
			}
			golden := filepath.Join(dir, "main.lir")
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
		})
	}
	if programs == 0 {
		t.Fatal("no program in testdata/lower")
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
	if got, size := types.Sizeof(obj.Type()), lower.Sizeof(want); got != size {
		t.Errorf("runtime.Context has %d bytes, the context of the lowered form %d", got, size)
	}
	if got, align := types.Alignof(obj.Type()), lower.Alignof(want); got != align {
		t.Errorf("runtime.Context has the alignment %d, the context of the lowered form %d", got, align)
	}
	offsets := types.Offsetsof(st)
	for i, f := range want.Fields {
		have := st.Field(i)
		if !strings.EqualFold(have.Name(), f.Name) {
			t.Errorf("field %d: runtime.Context has %s, the context of the lowered form %s", i, have.Name(), f.Name)
		}
		if got, size := types.Sizeof(have.Type()), lower.Sizeof(f.Type); got != size {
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
