package build

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
)

// Compare the flags the compiler actually sees with the recipe generated
// without access to the build host's optional flag probes.
func TestReleaseUnits(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.vare", cryptoMain)
	o := driveC(t, dir)
	o.Release = true
	switch runtime.GOARCH {
	case "arm64":
		o.CPU = cpu.AES
	case "amd64":
		o.CPU = cpu.SSSE3
	}
	cc := Compiler{Path: o.CC}
	script, commands := loggingCC(t, o.CC)
	o.CC = script
	runDriver(t, o)
	runTreeProgram(t, o.Output, "")
	lines := commands()
	opts := o
	opts.units = nil
	opts.Keep = ""
	export := gatherTree(t, opts)
	if err := export.recipe(opts); err != nil {
		t.Fatal(err)
	}
	recipes := map[string]cUnit{}
	for _, u := range export.units {
		recipes[u.Path] = u
	}
	optional := map[string]bool{}
	for _, f := range []string{noCRCLoops, noTrappingMath, noAggressiveLoops, noFiniteLoops} {
		optional[f] = takesFlag(cc, f)
	}
	count := map[string]int{}
	for _, u := range o.units.tree.units {
		i := slices.IndexFunc(lines, func(l string) bool { return strings.HasSuffix(l, " ./"+u.Path) })
		if i < 0 {
			t.Fatalf("missing compilation of %s", u.Path)
		}
		flags := strings.Fields(lines[i])
		recipe, ok := recipes[u.Path]
		if !ok || !slices.Equal(recipe.Flags, u.Flags) {
			t.Fatalf("different recipe for %s", u.Path)
		}
		for _, flag := range recipe.Flags {
			if !slices.Contains(flags, flag) {
				t.Fatalf("%s missing %s", u.Path, flag)
			}
		}
		for _, flag := range recipe.Optional {
			if slices.Contains(flags, flag) != optional[flag] {
				t.Fatalf("%s support for %s is %v, got %v", u.Path, flag, optional[flag], flags)
			}
		}
		if strings.HasPrefix(u.Source, "std/crypto/") {
			count["crypto"]++
			if slices.Contains(flags, "-O2") || !slices.Contains(flags, "-O1") || !slices.Contains(flags, "-fno-tree-vectorize") || !slices.Contains(flags, "-fno-tree-slp-vectorize") || !slices.Contains(flags, "-fno-lto") {
				t.Fatalf("restricted flags %v", flags)
			}
		}
		if u.Kind == "baseline" {
			count["baseline"]++
			for _, f := range cpuFlags(o.CPU, runtime.GOARCH, runtime.GOOS == "darwin") {
				if slices.Contains(flags, f) {
					t.Fatalf("baseline uses %s", f)
				}
			}
		}
		if u.Path == "main/main.c" && slices.Contains(flags, "-O2") {
			count["main"]++
		}
	}
	if count["main"] != 1 || count["crypto"] == 0 || o.CPU != 0 && count["baseline"] != 1 {
		t.Fatalf("missing jobs %v", count)
	}
	last := lines[len(lines)-1]
	if strings.Contains(last, " -c ") || !strings.Contains(last, "/objects/main/main.c.o") || !strings.Contains(last, "/objects/std/crypto/") {
		t.Fatal("link is missing program objects", last)
	}
}

func TestReleaseResults(t *testing.T) {
	for _, name := range []string{"3.5-wrap", "3.5-floats", "11.24-crc-loop", "40.5-call-vectors", "25.10-nosimd-routes"} {
		t.Run(name, func(t *testing.T) {
			dir := "../../testdata/run/" + name
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			o := driveC(t, dir)
			o.Release = true
			for _, scalar := range []bool{false, true} {
				if scalar && name != "25.10-nosimd-routes" {
					continue
				}
				o.NoSIMD = scalar
				runDriver(t, o)
				runTreeProgram(t, o.Output, string(want))
			}
		})
	}
}
