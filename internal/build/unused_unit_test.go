package build

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// Some helpers, notably math/bits, remain in the program after the last
// call has been inlined. The C definition must remain local and compilable.
func TestCProjectPrivateDefinition(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "f.vare", Content: []byte("package f\n")})
	f := &lower.Func{Pos: file.Pos(0), Symbol: "f_helper", HasBody: true}
	p, err := cgen.Plan(&lower.Program{Funcs: []*lower.Func{f}}, []cgen.Unit{{File: file, Path: "main/f.c"}}, nil, cgen.Options{Set: set})
	if err != nil {
		t.Fatal(err)
	}
	src := p.Source("main/f.c")
	if !strings.Contains(src, "static void f_helper(void) {") {
		t.Fatal(src)
	}
	dir := t.TempDir()
	put(t, dir, p.Headers())
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(cc, append(cgen.Flags(false), "-I", dir, "-fsyntax-only", "-x", "c", "-")...)
	cmd.Stdin = strings.NewReader(src)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
