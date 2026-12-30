package build

import (
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

func projectInputs(t *testing.T, dir string) (*lower.Program, []cgen.Unit, map[*lower.Global]source.Pos, cgen.Options) {
	t.Helper()
	return projectInputsFor(t, dir, "darwin/arm64")
}

func projectInputsFor(t *testing.T, dir, target string) (*lower.Program, []cgen.Unit, map[*lower.Global]source.Pos, cgen.Options) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	config := Config{Target: target}
	pkgs, err := config.LoadProgram(dir, set, &diags)
	if err != nil || diags.Len() != 0 {
		t.Fatalf("%v %s", err, diagnostics(t, set, &diags))
	}
	units, err := CProjectSources(pkgs, set)
	if err != nil {
		t.Fatal(err)
	}
	var list []lower.Package
	for _, pkg := range pkgs {
		list = append(list, lower.Package{Path: pkg.Path, Result: pkg.Result, Assembled: pkg.Assembled()})
	}
	positions := map[*lower.Global]source.Pos{}
	prog, err := lower.Lower(list, set, &diags, lower.Options{Debug: true, GlobalPositions: positions, Arch: config.target(false).Processor, Files: fileNames(pkgs, set)})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("%v %s", err, diagnostics(t, set, &diags))
	}
	return prog, units, positions, cgen.Options{Main: true, Set: set, SymbolPrefix: symbolPrefix(config.target(false))}
}

// covers c: VR-3484
func TestCProjectOwners(t *testing.T) {
	prog, units, positions, opts := projectInputs(t, "../../testdata/run/66.3-owners")
	startup := slices.Clone(prog.Inits)
	first, err := cgen.Plan(prog, units, positions, opts)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(units)
	second, err := cgen.Plan(prog, units, positions, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Units, second.Units) || !slices.Equal(prog.Inits, startup) {
		t.Fatal("unit discovery changed file or startup order")
	}
	var order []string
	for _, fn := range prog.Inits {
		if owner := first.Owner(fn); strings.HasPrefix(owner, "main/") {
			order = append(order, owner)
		}
	}
	if strings.Join(order, " ") != "main/shared/item.c main/first.c main/main.c" {
		t.Errorf("startup order %v", order)
	}
	check := func(obj any, want string) {
		t.Helper()
		if got := first.Owner(obj); got != want || got != second.Owner(obj) {
			t.Errorf("owner %q, want %q", got, want)
		}
	}
	counts := map[string]int{}
	for _, f := range prog.Funcs {
		if !f.HasBody {
			check(f, "")
			continue
		}
		if first.Owner(f) == "" || first.Owner(f) != second.Owner(f) {
			t.Fatalf("missing or unstable owner for %s", f.Symbol)
		}
		switch {
		case strings.Contains(f.Symbol, "shared_Identity__"):
			check(f, "main/shared/item.c")
			counts["generic"]++
		case strings.HasPrefix(f.Symbol, "main_main_func"):
			check(f, "main/main.c")
			counts["closure"]++
		case strings.HasSuffix(f.Symbol, "shared_Item_Add"):
			check(f, "main/shared/item.c")
			counts["method"]++
		case strings.HasSuffix(f.Symbol, "shared_unused"):
			t.Error("unreachable function included")
		}
	}
	for _, v := range prog.Globals {
		switch {
		case strings.HasSuffix(v.Symbol, "shared_Current"):
			check(v, "main/shared/item.c")
			counts["global"]++
		case v.Symbol == "main_ptr":
			check(v, "main/first.c")
			counts["pointer"]++
		case !positions[v].IsValid() && v.ReadOnly && strings.HasPrefix(v.Symbol, "str_"):
			if owner := first.Owner(v); owner == "" || owner != second.Owner(v) {
				t.Fatalf("missing or unstable literal owner for %s", v.Symbol)
			}
		case !positions[v].IsValid():
			check(v, "support/metadata.c")
		}
	}
	for _, d := range prog.Data {
		switch {
		case string(d.Bytes) == "first":
			// Reflection also uses these bytes as a field name. Only
			// the literal header can be local to first.c.
			check(d, "support/metadata.c")
			for _, v := range prog.Globals {
				if v.Symbol+"_data" == d.Symbol {
					check(v, "main/first.c")
					counts["header"]++
				}
			}
			counts["literal"]++
		case strings.HasPrefix(d.Symbol, "str_"):
			if owner := first.Owner(d); owner == "" || owner != second.Owner(d) {
				t.Fatalf("missing or unstable data owner for %s", d.Symbol)
			}
		default:
			check(d, "support/metadata.c")
		}
	}
	for _, name := range []string{"generic", "closure", "method", "global", "pointer", "literal", "header"} {
		if counts[name] != 1 {
			t.Errorf("%s count %d", name, counts[name])
		}
	}
}
