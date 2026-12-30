package build

import (
	"maps"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
)

// covers c: VR-3486
func TestCProjectHeaderProgram(t *testing.T) {
	for _, fixture := range []string{"../../testdata/run/66.3-owners", "../../examples/service"} {
		t.Run(fixture, func(t *testing.T) {
			t.Parallel()
			prog, units, positions, opts := projectInputs(t, fixture)
			p, err := cgen.Plan(prog, units, positions, opts)
			if err != nil {
				t.Fatal(err)
			}
			headers := p.Headers()
			if !maps.Equal(headers, p.Headers()) {
				t.Fatal("header output is unstable")
			}
			dir := t.TempDir()
			put(t, dir, headers)
			cc, err := FindCC("")
			if err != nil {
				t.Fatal(err)
			}
			names := slices.Sorted(maps.Keys(headers))
			if len(names) < len(units) {
				t.Fatal("missing unit headers")
			}
			for range 2 {
				var src strings.Builder
				for _, name := range names {
					src.WriteString("#include <" + name + ">\n")
				}
				cmd := exec.Command(cc, append(cgen.Flags(false), "-I", dir, "-fsyntax-only", "-x", "c", "-")...)
				cmd.Stdin = strings.NewReader(src.String())
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				slices.Reverse(names)
			}
		})
	}
}
