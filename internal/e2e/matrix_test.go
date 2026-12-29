package e2e

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// The runner supplies exact group names. Go's -run treats a package path
// as a prefix and would also select all its subpackages.
var matrixFile = flag.String("matrix-file", "", "validation groups and previously passed variants")

type selection struct {
	Order    []string
	Only     map[string][]string
	parallel bool
	Groups   map[string][]string
	Retry    map[string][]string
	Variants []string
	Exclude  []string
}

func readSelection(t *testing.T, names []string) selection {
	s := selection{parallel: !*update && os.Getenv("VAREMARA_EVIDENCE") == "1"}
	if *matrixFile == "" {
		return s
	}
	data, err := os.ReadFile(*matrixFile)
	if err != nil {
		t.Fatal(err)
	}
	var matrix struct {
		selection
		Suites map[string]selection
	}
	if err := json.Unmarshal(data, &matrix); err != nil {
		t.Fatal(err)
	}
	s = matrix.selection
	if matrix.Suites != nil {
		s = matrix.Suites[t.Name()]
	}
	s.parallel = true
	if *update || len(s.Groups) == 0 {
		t.Fatal("empty selection or -update with -matrix-file")
	}
	for name := range s.Groups {
		if !slices.Contains(names, name) {
			t.Fatalf("unknown group %q", name)
		}
	}
	if matrix.Suites != nil {
		// Both suites use the same Go test process and the same -parallel limit.
		t.Parallel()
	}
	return s
}

// ordered returns every selected name exactly once, even with an incomplete
// order hint. The runner puts failed and previously slow groups first.
func (s selection) ordered(names []string) []string {
	if s.Groups == nil {
		return names
	}
	var out []string
	seen := map[string]bool{}
	for _, list := range [][]string{s.Order, names} {
		for _, name := range list {
			if s.includes(name) && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

func (s selection) includes(name string) bool {
	_, ok := s.Groups[name]
	return s.Groups == nil || ok
}

func (s selection) filter(name string, variants []testutil.Variant) []testutil.Variant {
	if s.Groups == nil && !s.parallel {
		return variants
	}
	only, ok := s.Only[name]
	if !ok {
		only = s.Variants
	}
	var list []testutil.Variant
	for _, v := range variants {
		if len(only) > 0 && !slices.Contains(only, v.Name) || slices.Contains(s.Groups[name], v.Name) || slices.Contains(s.Exclude, v.Target) && v.Target != "" {
			continue
		}
		v.Parallel = s.parallel && independent(name) && v.Target != windowsTarget
		list = append(list, v)
	}
	if retry := s.Retry[name]; len(retry) > 0 {
		slices.SortStableFunc(list, func(a, b testutil.Variant) int {
			return slices.Index(retry, b.Name) - slices.Index(retry, a.Name)
		})
	}
	return list
}

// independent excludes fixtures that exercise shared paths, subprocesses or
// socket names. Wine variants also share their prefix within a program.
// HTTP and HTTP/2 use temporary paths and OS-assigned ports.
func independent(name string) bool {
	if name == "std/vare/routes" { // Its generated packages use a private temporary directory.
		return true
	}
	for _, prefix := range []string{"examples/", "tools/", "std/os/", "std/vare/", "std/testing/"} {
		if strings.HasPrefix(name, prefix) {
			return false
		}
	}
	switch name {
	case "std/os", "std/net", "std/path/filepath", "std/testing", "std/runtime/pprof",
		"std/destiny/cmd/destiny", "11.15-os", "11.16-path", "11.27-words", "11.27-config",
		"19.10-fs", "19.11-exec", "19.14-leftovers", "20.6-sockets", "26.1-dump", "41.10-root":
		return false
	}
	return true
}

func TestMatrixSelection(t *testing.T) {
	variants := []testutil.Variant{{Name: "gcc"}, {Name: "wasm", Target: "wasip1/wasm32"}, {Name: "native"}}
	for _, test := range []struct {
		s    selection
		want []string
	}{
		{selection{}, []string{"gcc", "wasm", "native"}},
		{selection{Groups: map[string][]string{"p": nil}, Retry: map[string][]string{"p": {"native"}}}, []string{"native", "gcc", "wasm"}},
		{selection{Groups: map[string][]string{"p": {"gcc"}}, Exclude: []string{"wasip1/wasm32"}}, []string{"native"}},
		{selection{Groups: map[string][]string{"p": nil}, Variants: []string{"wasm"}}, []string{"wasm"}},
	} {
		var got []string
		for _, v := range test.s.filter("p", variants) {
			got = append(got, v.Name)
		}
		if !slices.Equal(got, test.want) || !test.s.includes("p") || (test.s.Groups != nil && test.s.includes("p/q")) {
			t.Errorf("%+v: %v", test.s, got)
		}
	}
}

// TestMatrixQueue checks the variant schedule before any tools are started.
func TestMatrixQueue(t *testing.T) {
	s := selection{
		parallel: true,
		Groups:   map[string][]string{"std/net/http": {"native"}, "std/os": nil, "std/time": nil},
		Order:    []string{"std/time", "std/time", "unknown"},
		Variants: []string{"native", "gcc", "native-windows"},
		Only:     map[string][]string{"std/time": {"wasm"}},
	}
	if got := s.ordered([]string{"std/net/http", "std/os", "std/time", "std/net"}); !slices.Equal(got, []string{"std/time", "std/net/http", "std/os"}) {
		t.Fatalf("group order %v", got)
	}
	variants := []testutil.Variant{{Name: "native"}, {Name: "gcc"}, {Name: "native-windows", Target: windowsTarget}, {Name: "wasm"}}
	for _, tt := range []struct {
		name string
		want []string
	}{
		{"std/net/http", []string{"gcc+", "native-windows"}},
		{"std/os", []string{"native", "gcc", "native-windows"}},
		{"std/time", []string{"wasm+"}},
	} {
		var got []string
		for _, v := range s.filter(tt.name, variants) {
			name := v.Name
			if v.Parallel {
				name += "+"
			}
			got = append(got, name)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
	for _, v := range variants {
		if v.Parallel {
			t.Fatal("filter changed the input shared with other groups")
		}
	}
}
