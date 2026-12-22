package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// buildFiles writes the files into a directory and builds the program
// there with the C compiler cc. It returns the diagnostics as lines
// "<file>:<line>: <text>" and the error of Build.
func buildFiles(t *testing.T, cc string, files map[string]string) (*Result, []string, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		write(t, dir, name, text)
	}
	res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "prog"), CC: cc})
	var lines []string
	if res != nil {
		res.Diags.Sort(res.Set)
		for _, d := range res.Diags.List() {
			pos := res.Set.Position(d.Pos)
			lines = append(lines, filepath.Base(pos.File)+":"+strconv.Itoa(pos.Line)+": "+d.Msg)
		}
	}
	return res, lines, err
}

// TestCDirectives checks the diagnostics at the directives for C above a
// package clause: a program of testdata/errors cannot mark such a line, which
// is a comment as a whole. What the C compiler says differs: only the start of the text is compared.
// covers: VR-1138
func TestCDirectives(t *testing.T) {
	needCC(t)
	const body = "package main\n\n//vare:extern\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"no header", map[string]string{"main.vare": "//vare:include\n" + body},
			[]string{`main.vare:1: //vare:include needs one header, <name.h> or "name.h" (found "")`}},
		{"a header without quotes", map[string]string{"main.vare": "//vare:include stdlib.h\n" + body},
			[]string{`main.vare:1: //vare:include needs one header, <name.h> or "name.h" (found "stdlib.h")`}},
		{"two headers", map[string]string{"main.vare": "//vare:include <stdlib.h> <math.h>\n" + body},
			[]string{`main.vare:1: //vare:include needs one header, <name.h> or "name.h" (found "<stdlib.h> <math.h>")`}},
		{"no flag", map[string]string{"main.vare": "//vare:link\n" + body},
			[]string{"main.vare:1: //vare:link needs flags for the linker, such as -lm"}},
		{"a header that is not there", map[string]string{"main.vare": "//vare:include <stdlib.h>\n//vare:include \"no_such.h\"\n" + body},
			[]string{"main.vare:2: the C header cannot be used: "}},
		{"a header with a mistake", map[string]string{"main.vare": "//vare:include \"bad.h\"\n" + body, "bad.h": "\nint abs(int n)\n"},
			[]string{"main.vare:1: the C header cannot be used: "}},
		{"a declaration that does not fit", map[string]string{"main.vare": "//vare:include <stdlib.h>\npackage main\n\n//vare:extern\nfunc abs(n int64) int32\n\nfunc main() {}\n"},
			[]string{"main.vare:5: the declaration does not fit the C header: "}},
	}
	for _, tt := range tests {
		for _, cc := range []string{"gcc", "clang"} {
			t.Run(tt.name+"/"+cc, func(t *testing.T) {
				_, got, err := buildFiles(t, cc, tt.files)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != len(tt.want) {
					t.Fatalf("diagnostics:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
				}
				for i := range got {
					if !strings.HasPrefix(got[i], tt.want[i]) {
						t.Errorf("diagnostic %q, want it to start with %q", got[i], tt.want[i])
					}
				}
			})
		}
	}
}

// TestCErrors checks the errors of the compiler by their routes.
// covers: VR-1177
func TestCErrors(t *testing.T) {
	needCC(t)
	const main = "package main\n\nfunc main() {}\n"
	for _, flag := range []string{"-Wl,-rpath,/tmp", "-l", "-L", "-O3", "libm.a", "-o", "-fplugin=x.so"} {
		_, _, err := buildFiles(t, "", map[string]string{"main.vare": "//vare:link -lm " + flag + "\n" + main})
		wantError(t, err, TagLinkFlagRefused, "Build->linkFlags.LinkFlagRefused")
		appErr, _ := errors.FromError(err)
		if appErr == nil || appErr.Metadata["flag"] != flag || appErr.Metadata["line"] != 1 {
			t.Errorf("%s: error %+v", flag, appErr)
		}
	}

	_, _, err := buildFiles(t, "", map[string]string{"main.vare": main, "broken.c": "int f(void) { return }\n"})
	wantError(t, err, TagCCFailed, "Build->Options.compileC->RunCC.CCFailed")

	// A library that is not there is a mistake that the linker tells.
	_, _, err = buildFiles(t, "", map[string]string{"main.vare": "//vare:link -lno_such_library\n" + main})
	wantError(t, err, TagCCFailed, "Build->RunCC.CCFailed")

	// The glue file cannot be written where its name is a directory.
	keep := t.TempDir()
	if err := os.Mkdir(filepath.Join(keep, "main_glue.c"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "//vare:include <stdlib.h>\n"+main)
	_, err = Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "prog"), Backend: BackendC, Keep: keep})
	wantError(t, err, TagGlueWriteFailed, "Build->buildGlue->writeText->WriteFile->Output.Commit.GlueWriteFailed")
}

// TestCFiles builds a program with a file of C that has a warning, a library in a directory of the package, and the order of the flags.
// covers: VR-1173 VR-1174 VR-1175
func TestCFiles(t *testing.T) {
	needCC(t)
	for _, cc := range []string{"gcc", "clang"} {
		_, diags, err := buildFiles(t, cc, map[string]string{
			"main.vare":   "//vare:link -lm -pthread -lm\npackage main\n\n//vare:extern\nfunc seven() int32\n\nfunc main() { println(seven()) }\n",
			"seven.c":     "#include \"seven.h\"\n#include <math.h>\nint seven(void) { int unused; return SEVEN + (int)floor(0.5); }\n",
			"seven.h":     "#define SEVEN 7\n",
			"notes.c.txt": "this is no C\n",
		})
		if err != nil || len(diags) > 0 {
			t.Errorf("%s: %v %v", cc, diags, err)
		}
	}
}

// TestCCWorkDirectory: every C compiler of a build has the directory of the build for its temporary files, so that
// they go with it when a signal ends the C compiler before it removes them. The compiler is a script that writes
// down what it was given and calls the real one.
// covers: VR-3190
func TestCCWorkDirectory(t *testing.T) {
	needCC(t)
	real, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc is not installed")
	}
	dir, tmp, tools := t.TempDir(), t.TempDir(), t.TempDir()
	log := filepath.Join(tools, "log")
	script := "#!/bin/sh\ncase \" $* \" in *\" -o \"*) echo \"$TMPDIR\" >>'" + log + "';; esac\nexec '" + real + "' \"$@\"\n"
	cc := filepath.Join(tools, "gcc")
	if err := os.WriteFile(cc, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "main.vare", "//vare:include <stdlib.h>\n//vare:include \"seven.h\"\npackage main\n\n//vare:extern\nfunc abs(n int32) int32\n\n//vare:extern\nfunc seven() int32\n\nfunc main() { println(abs(seven())) }\n")
	write(t, dir, "seven.h", "int seven(void);\n")
	write(t, dir, "seven.c", "#include \"seven.h\"\nint seven(void) { return 7; }\n")
	t.Setenv("TMPDIR", tmp)
	res, err := Build(Options{Dir: dir, Output: filepath.Join(tools, "prog"), Backend: BackendC, CC: cc})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatal(err, res.Diags.List())
	}
	text, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Fields(string(text))
	if len(got) != 3 { // the glue, seven.c and the program
		t.Errorf("the C compiler ran %d times, want 3", len(got))
	}
	for _, d := range got {
		if filepath.Dir(d) != tmp || !strings.HasPrefix(filepath.Base(d), "varemara-build-") {
			t.Errorf("TMPDIR is %q, want the directory of the build in %s", d, tmp)
		}
	}
}

// TestLinkFlags checks the order of the flags: a library stands behind the packages that use it, and the directories before the libraries.
// covers: VR-1178
func TestLinkFlags(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module app\n")
	write(t, dir, "main.vare", "//vare:link -lapp -Llib -lshared\npackage main\n\nimport \"app/low\"\n\nfunc main() { low.F() }\n")
	if err := os.Mkdir(filepath.Join(dir, "low"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "low/low.vare", "//vare:link -L/opt/lib -llow -lshared\npackage low\n\nfunc F() {}\n")
	set, diags := source.NewSet(), &source.Diagnostics{}
	pkgs, err := (&Config{}).LoadProgram(dir, set, diags)
	if err != nil || diags.Len() > 0 {
		t.Fatal(err, diags.List())
	}
	got, err := linkFlags(pkgs, set)
	if err != nil {
		t.Fatal(err)
	}
	want := "-L" + filepath.Join(dir, "lib") + " -L/opt/lib -lapp -lshared -llow"
	if strings.Join(got, " ") != want {
		t.Errorf("flags %q, want %q", got, want)
	}
}

// TestGlueFile reads the glue file of a package.
// covers: VR-1238
func TestGlueFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "x.vare", `//vare:include <a.h>
//vare:include "b.h"
//vare:include <a.h>
package x

import "unsafe"

type Pair struct{ A, B int }

type Id uint32

//vare:extern A_B
var b Id

//vare:extern
var P *byte

//vare:extern
var H float32

//vare:extern
func none()

//vare:extern c_name
func many(p *Pair, q unsafe.Pointer, s **byte, i Id, f *float64) *uint16

func own() {}
`)
	set, diags := source.NewSet(), &source.Diagnostics{}
	pkgs, err := Load(dir, set, diags)
	if err != nil || diags.Len() > 0 {
		t.Fatal(err, diags.List())
	}
	p := pkgs[len(pkgs)-1]
	p.Path = "app/x"
	text, lines := glueFile(p)
	want := `#include <a.h>
#include "b.h"
float const vr_v_app__x_H = H;
uint8_t *const vr_v_app__x_P = P;
_Static_assert((uint32_t)(A_B) == (A_B), "A_B does not fit"); uint32_t const vr_v_app__x_b = A_B;
uint16_t *vr_x_app__x_many(void *a0, void *a1, void *a2, uint32_t a3, double *a4) { return c_name(a0, a1, a2, a3, a4); }
void vr_x_app__x_none(void) { none(); }
`
	if got := strings.TrimPrefix(text, glueStart); got != want {
		t.Errorf("glue file:\n%s\nwant:\n%s", got, want)
	}
	first := strings.Count(glueStart, "\n") + 1
	for i, line := range []int{1, 2, 19, 16, 13, 25, 22} {
		if got := set.Position(lines[first+i]).Line; got != line {
			t.Errorf("line %d of the glue file stands for line %d, want %d", first+i, got, line)
		}
	}
}

// needCC skips the test on a machine without the C compilers named, or when
// none is named, without any.
func needCC(t *testing.T, names ...string) {
	t.Helper()
	for _, cc := range names {
		if _, err := exec.LookPath(cc); err != nil {
			t.Skipf("the C compiler %s is not installed", cc)
		}
	}
	if _, err := FindCC(""); err != nil && len(names) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed for this test")
	}
}

// TestCFilesOfTests builds and runs the tests of a package with a file of C:
// the package main of the test program stands in the same directory, and the
// file is compiled once.
func TestCFilesOfTests(t *testing.T) {
	needCC(t)
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module example.com/two\n")
	write(t, dir, "two.c", "int two(void) { return 2; }\n")
	write(t, dir, "two.vare", "package two\n\n//vare:extern\nfunc two() int32\n")
	write(t, dir, "two_test.vare", "package two\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif two() != 2 {\n\t\tt.Error(two())\n\t}\n}\n")
	for _, backend := range []string{BackendNative, BackendC} {
		bin := filepath.Join(t.TempDir(), "tests")
		res, err := Build(Options{Dir: dir, Output: bin, Backend: backend, Test: true})
		if err != nil {
			t.Fatalf("%s: %v", backend, err)
		}
		if res.Diags.Len() != 0 {
			t.Fatalf("%s: diagnostics:\n%s", backend, diagnostics(t, res.Set, res.Diags))
		}
		out, err := exec.Command("timeout", "-k", "5", "60", bin).CombinedOutput()
		if err != nil || string(out) != "PASS\nok  \texample.com/two\n" {
			t.Errorf("%s: %v\n%s", backend, err, out)
		}
	}
}
