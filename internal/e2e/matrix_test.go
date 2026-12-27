package e2e

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// The runner supplies exact group names. Go's -run treats a package path
// as a prefix and would also select all its subpackages.
var matrixFile = flag.String("matrix-file", "", "validation groups and previously passed variants")

type selection struct {
	Groups   map[string][]string
	Retry    map[string][]string
	Variants []string
	Exclude  []string
}

func readSelection(t *testing.T, names []string) selection {
	var s selection
	if *matrixFile == "" {
		return s
	}
	data, err := os.ReadFile(*matrixFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	if *update || len(s.Groups) == 0 {
		t.Fatal("empty selection or -update with -matrix-file")
	}
	for name := range s.Groups {
		if !slices.Contains(names, name) {
			t.Fatalf("unknown group %q", name)
		}
	}
	return s
}

func (s selection) includes(name string) bool {
	_, ok := s.Groups[name]
	return s.Groups == nil || ok
}

func (s selection) filter(name string, variants []testutil.Variant) []testutil.Variant {
	if s.Groups == nil {
		return variants
	}
	var list []testutil.Variant
	for _, v := range variants {
		if len(s.Variants) > 0 && !slices.Contains(s.Variants, v.Name) || slices.Contains(s.Groups[name], v.Name) || slices.Contains(s.Exclude, v.Target) && v.Target != "" {
			continue
		}
		list = append(list, v)
	}
	if retry := s.Retry[name]; len(retry) > 0 {
		slices.SortStableFunc(list, func(a, b testutil.Variant) int {
			return slices.Index(retry, b.Name) - slices.Index(retry, a.Name)
		})
	}
	return list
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
