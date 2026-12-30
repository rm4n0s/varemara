package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// wordPrograms is how many programs of testdata/run TestWord32 builds, besides
// wordProgram.
const wordPrograms = 20

// wordProgram is the one that has something of everything that depends on the word.
const wordProgram = "46.1-word"

// TestWord32: the C of a program for a word of 32 bits builds without a warning,
// and with it the checks that C lays every type out as the compiler does (SPEC §21).
func TestWord32(t *testing.T) {
	clang := findWasmClang(t)
	root := filepath.Join("..", "..", "testdata", "run")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		dir := filepath.Join(root, e.Name())
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "skip-wasm")); err == nil {
			continue
		}
		if n++; n > wordPrograms && e.Name() != wordProgram && os.Getenv("VAREMARA_WORD32_ALL") == "" {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			t.Parallel()
			compileWord32(t, clang, dir)
		})
	}
}

// findWasmClang returns a clang that has the processor wasm32.
func findWasmClang(t *testing.T) string {
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("there is no clang on this machine")
	}
	targets, err := exec.Command(clang, "--print-targets").Output()
	if err != nil || !slices.Contains(strings.Fields(string(targets)), "wasm32") {
		t.Skip("the clang of this machine does not build for wasm32")
	}
	return clang
}

func compileWord32(t *testing.T, clang, dir string) {
	set, diags := source.NewSet(), &source.Diagnostics{}
	config := Config{word32: true}
	pkgs, err := config.LoadProgram(dir, set, diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() > 0 {
		t.Fatalf("the program has mistakes for a word of 32 bits:\n%s", printed(set, diags))
	}
	list := make([]lower.Package, len(pkgs))
	for i, p := range pkgs {
		list[i] = lower.Package{Path: p.Path, Result: p.Result, Assembled: p.Assembled()}
	}
	positions := map[*lower.Global]source.Pos{}
	prog, err := lower.Lower(list, set, diags, lower.Options{GlobalPositions: positions, Sizes: config.target(false).Sizes(), NoSIMD: true})
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() > 0 {
		t.Fatalf("the lowering refuses the program:\n%s", printed(set, diags))
	}
	// In the block of an error the values, which have a number of 64 bits, stand behind
	// these (std/runtime/words32.vare).
	for _, s := range prog.Types {
		if name := strings.TrimPrefix(s.Name, "runtime_"); name == "ErrorRecord" || name == "Step" || name == "Place" {
			if size, align := prog.Words().SizeOf(s), prog.Words().AlignOf(s); size%8 != 0 || align != 8 {
				t.Errorf("%s has %d bytes at a multiple of %d, which leaves no place for a number of 64 bits behind it", s.Name, size, align)
			}
		}
	}
	work := t.TempDir()
	units, err := CProjectSources(pkgs, set)
	if err != nil {
		t.Fatal(err)
	}
	project, err := cgen.Plan(prog, units, positions, cgen.Options{Set: set, Main: true})
	if err != nil {
		t.Fatal(err)
	}
	files := project.Headers()
	var inputs []string
	for _, u := range project.Units {
		if u.Foreign != "" || u.Path == "support/threads.c" {
			continue
		}
		files[u.Path] = project.Source(u.Path)
		if !project.Empty(u.Path) {
			inputs = append(inputs, u.Path)
		}
	}
	put(t, work, files)
	for i, file := range inputs {
		cmd := exec.Command("timeout", "-k", "5", "45", clang, "--target=wasm32", "-c", "-ffreestanding", "-std=c11", "-I.", "-Wall", "-Wextra", "-Werror", "-fwrapv", "-fno-strict-aliasing", "-ffp-contract=off", "-fno-math-errno", "-o", strconv.Itoa(i)+".o", file)
		cmd.Dir = work
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("clang for wasm32: %v\n%s", err, firstLines(string(out), 40))
		}
	}

}

func printed(set *source.Set, diags *source.Diagnostics) string {
	var b strings.Builder
	_ = diags.Print(&b, set)
	return b.String()
}

func firstLines(s string, n int) string {
	lines := strings.SplitAfter(s, "\n")
	return strings.Join(lines[:min(n, len(lines))], "")
}
