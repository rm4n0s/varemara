package build

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// covers c: VR-3485
func TestCProjectUnits(t *testing.T) {
	for _, name := range []string{"67.4-units", "66.3-owners", "67.2-outer-continue"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := "../../testdata/run/" + name
			prog, inputs, positions, opts := projectInputsFor(t, dir, runtime.GOOS+"/"+runtime.GOARCH)
			p, err := cgen.Plan(prog, inputs, positions, opts)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(dir + "/want.txt")
			if err != nil {
				t.Fatal(err)
			}
			files := p.Headers()
			original := map[string]bool{}
			for _, in := range inputs {
				if in.File != nil {
					original[in.Path] = true
				}
			}
			for _, u := range p.Units {
				if u.File != nil {
					if !original[u.Path] || u.Support != "" {
						t.Fatal(u.Path)
					}
					delete(original, u.Path)
				} else if u.Foreign == "" && u.Support == "" {
					t.Fatal("unnamed support unit", u.Path)
				}
				if _, ok := files[u.Path]; ok {
					t.Fatal("duplicate", u.Path)
				}
				if u.Foreign != "" {
					b, err := os.ReadFile(u.Foreign)
					if err != nil {
						t.Fatal(err)
					}
					files[u.Path] = string(b)
				} else {
					files[u.Path] = p.Source(u.Path)
				}
			}
			if len(original) > 0 {
				t.Fatal(original)
			}
			if name == "67.4-units" {
				if strings.Contains(files["main/types.c"], "{") || !strings.Contains(files["main/mathx/twice.c"], "_Twice__int(") {
					t.Fatal("misplaced body")
				}
				if !strings.Contains(files["support/threads.c"], "pthread_create") {
					t.Error("missing pthread implementation")
				}
			}
			for path, text := range files {
				for line := range strings.SplitSeq(text, "\n") {
					if strings.HasPrefix(line, "#include") && (strings.Contains(line, ".c>") || strings.Contains(line, ".c\"")) {
						t.Errorf("%s includes C: %s", path, line)
					}
				}
			}
			if strings.Contains(files["support/base.h"], "main_main(") {
				t.Error("program interface in base header")
			}
			buildUnits(t, files, string(want), false)
		})
	}
}

func buildUnits(t *testing.T, files map[string]string, want string, proof bool) {
	t.Helper()
	tmp := t.TempDir()
	put(t, tmp, files)
	asked := ""
	if runtime.GOOS == "darwin" {
		asked = "clang"
	}
	cc, err := FindCC(asked)
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		if proof {
			t.Log("$", filepath.Base(cc), strings.Join(args, " "))
		}
		cmd := hosttest.Timed(t, 60, cc, args...)
		cmd.Dir = tmp
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	var objects []string
	for _, file := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasSuffix(file, ".c") {
			continue
		}
		object := strconv.Itoa(len(objects)) + ".o"
		objects = append(objects, object)
		run(append(cgen.Flags(false), "-I.", "-c", file, "-o", object)...)
	}
	for range 2 {
		run(append([]string{"-o", "app", "-pthread"}, append(slices.Clone(objects), "-lm")...)...)
		cmd := hosttest.Timed(t, 15, filepath.Join(tmp, "app"))
		cmd.Dir = tmp
		cmd.Env = append(os.Environ(), "VAREMARA_PRINT_FD=1")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil || stdout.String() != want || stderr.Len() != 0 {
			t.Fatalf("%v, stdout %q, stderr %q", err, stdout.String(), stderr.String())
		}
		if proof {
			fmt.Print("$ ./app\n" + stdout.String())
		}
		slices.Reverse(objects)
	}
}

// TestCProjectPair keeps the proof small by using the same library fragment
// lowering as the C backend's golden tests. TestCProjectUnits runs the hosted
// programs with all runtime files and the real entry point.
func TestCProjectPair(t *testing.T) {
	const dir = "../cgen/testdata/pair"
	set := source.NewSet()
	var diags source.Diagnostics
	files, err := ParsePackage(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	res := types.Check(files, set, &diags)
	if diags.Len() != 0 {
		t.Fatal(diagnostics(t, set, &diags))
	}
	positions := map[*lower.Global]source.Pos{}
	prog, err := lower.Lower([]lower.Package{{Path: "pair", Result: res}}, set, &diags, lower.Options{GlobalPositions: positions, Debug: true})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("%v %s", err, diagnostics(t, set, &diags))
	}
	var units []cgen.Unit
	for _, f := range files {
		file := set.File(f.FileStart)
		name := filepath.Base(file.Name)
		units = append(units, cgen.Unit{Package: "pair", File: file, Origins: cgen.SourceOrigins(f, file), Source: "pair/" + name, Path: "main/" + strings.TrimSuffix(name, ".vare") + ".c"})
	}
	target := targetOf(runtime.GOOS+"/"+runtime.GOARCH, "")
	opts := cgen.Options{Set: set, SymbolPrefix: symbolPrefix(target)}
	p, err := cgen.Plan(prog, units, positions, opts)
	if err != nil {
		t.Fatal(err)
	}
	project := p.Headers()
	for _, u := range p.Units {
		project[u.Path] = p.Source(u.Path)
	}
	caller, err := os.ReadFile(dir + "/caller.c")
	if err != nil {
		t.Fatal(err)
	}
	project["caller.c"] = string(caller)
	const want = "42\n"
	t.Log("Double(20) + 2 =", strings.TrimSpace(want))
	for _, file := range slices.Sorted(maps.Keys(project)) {
		fmt.Printf("== %s\n%s", file, project[file])
	}
	buildUnits(t, project, want, true)
	var legacy bytes.Buffer
	opts.Set = nil
	if err := cgen.Generate(&legacy, prog, opts); err != nil {
		t.Fatal(err)
	}
	buildUnits(t, map[string]string{"program.c": legacy.String(), "caller.c": string(caller)}, want, false)
	t.Log("legacy writer matched")
}
