package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
)

func sourceProject(t *testing.T, dir string) *cgen.Project {
	t.Helper()
	prog, units, positions, opts := projectInputs(t, dir)
	p, err := cgen.Plan(prog, units, positions, opts)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func checkSource(t *testing.T, dir, file, text string) {
	t.Helper()
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(cc, append(cgen.Flags(false), "-I", dir, "-fsyntax-only", "-x", "c", "-")...)
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%s: %v\n%s", file, err, out)
	}
	expected := "../cgen/testdata/" + file + ".golden"
	want, err := os.ReadFile(expected)
	if err != nil {
		t.Fatal(err)
	}
	if text != string(want) {
		t.Errorf("%s differs from golden\n%s", file, text)
	}
}

// covers c: VR-3487
func TestCProjectNames(t *testing.T) {
	const input = "../cgen/testdata/names"
	p := sourceProject(t, input)
	dir := t.TempDir()
	put(t, dir, p.Headers())
	edited := t.TempDir()
	for _, name := range []string{"vare.mod", "main.vare", "left/item/item.vare", "right/item/item.vare"} {
		b, err := os.ReadFile(filepath.Join(input, name))
		if err != nil {
			t.Fatal(err)
		}
		put(t, edited, map[string]string{name: strings.ReplaceAll(string(b), "return value + value", "other := value; return other + value")})
	}
	q := sourceProject(t, edited)
	for _, name := range []string{"main.c", "left/item/item.c", "right/item/item.c"} {
		file := "main/" + name
		src := p.Source(file)
		checkSource(t, dir, "names-"+strings.ReplaceAll(name, "/", "-"), src)
		if (q.Source(file) == src) == strings.HasPrefix(name, "right/") {
			t.Errorf("unexpected effect of local edit in %s", file)
		}
	}
}

// covers c: VR-3488
func TestCProjectFlow(t *testing.T) {
	p := sourceProject(t, "../cgen/testdata/flow")
	dir := t.TempDir()
	put(t, dir, p.Headers())
	src := p.Source("main/main.c")
	for _, form := range []string{"while (", "for (;", "continue;", "switch (", "goto ", "break;"} {
		if !strings.Contains(src, form) {
			t.Errorf("missing %s", form)
		}
	}
	checkSource(t, dir, "flow.c", src)
}
