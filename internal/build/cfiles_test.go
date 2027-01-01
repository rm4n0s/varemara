package build

import (
	"debug/elf"
	"debug/macho"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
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
	res, err := Build(Options{Dir: dir, Backend: BackendC, Output: filepath.Join(t.TempDir(), "prog"), CC: cc})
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

// linkRoute is the route from Build to the C compiler that links the program of this
// machine and fails.
func linkRoute() string {
	if runtime.GOOS == "darwin" {
		return "Build->Options.linkHosted->Options.linkMac->RunCC.CCFailed"
	}
	return "Build->Options.linkHosted->RunCC.CCFailed"
}

// TestCErrors checks the errors of the compiler by their routes.
// covers: VR-1177
func TestCErrors(t *testing.T) {
	needCC(t)
	const main = "package main\n\nfunc main() {}\n"
	for _, flag := range []string{"-Wl,-rpath,/tmp", "-l", "-L", "-O3", "libm.a", "-o", "-fplugin=x.so"} {
		_, _, err := buildFiles(t, "", map[string]string{"main.vare": "//vare:link -lm " + flag + "\n" + main})
		wantError(t, err, TagLinkFlagRefused, "Build->cTree.collect->linkFlags.LinkFlagRefused")
		appErr, _ := errors.FromError(err)
		if appErr == nil || appErr.Metadata["flag"] != flag || appErr.Metadata["line"] != 1 {
			t.Errorf("%s: error %+v", flag, appErr)
		}
	}

	_, _, err := buildFiles(t, "", map[string]string{"main.vare": main, "broken.c": "int f(void) { return }\n"})
	wantError(t, err, TagCCFailed, "cDriver.run.CCFailed")

	// A library that is not there is a mistake that the linker tells.
	_, _, err = buildFiles(t, "", map[string]string{"main.vare": "//vare:link -lno_such_library\n" + main})
	wantError(t, err, TagCCFailed, linkRoute())

	// The glue file cannot be written where its name is a directory.
	keep := t.TempDir()
	if err := os.MkdirAll(filepath.Join(keep, "support/adapters/main/glue.c"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "//vare:include <stdlib.h>\n"+main)
	_, err = Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "prog"), Backend: BackendC, Keep: keep})
	wantError(t, err, TagCWriteFailed, "Build->cDriver.compile->cDriver.stage->writeText->WriteFile->Output.Commit.CWriteFailed")
}

// TestCFiles builds a program with a file of C that has a warning, a library in a directory of the package, and the order of the flags.
// covers: VR-1173 VR-1174 VR-1175
func TestCFiles(t *testing.T) {
	needCC(t)
	for _, cc := range []string{"gcc", "clang"} {
		if why := hosttest.MissingCC(cc); why != "" {
			t.Log(why)
			continue
		}
		cc = hosttest.OpenCC(t, cc)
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
	driver := &cDriver{}
	res, err := Build(Options{Dir: dir, Output: filepath.Join(tools, "prog"), Backend: BackendC, CC: cc, units: driver})
	if err != nil || res.Diags.Len() > 0 {
		t.Fatal(err, res.Diags.List())
	}
	text, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Fields(string(text))
	// A separate invocation for every generated file with definitions,
	// the adapter, seven.c and the final link.
	if want := len(driver.tree.units) + 1; len(got) != want || want < 4 {
		t.Errorf("the C compiler ran %d times, want %d", len(got), want)
	}
	if tmp, err = filepath.EvalSymlinks(tmp); err != nil {
		t.Fatal(err)
	}
	for _, d := range got {
		parent, err := filepath.EvalSymlinks(filepath.Dir(d))
		if err != nil {
			t.Fatal(err)
		}
		if parent != tmp || !strings.HasPrefix(filepath.Base(d), "varemara-build-") {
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
	got, err := linkFlags(pkgs, set, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "-L" + filepath.Join(dir, "lib") + " -L/opt/lib -lapp -lshared -llow"
	if strings.Join(got, " ") != want {
		t.Errorf("flags %q, want %q", got, want)
	}
}

// TestFrameworks: -framework is a flag with the name behind it, for a system
// that has frameworks, and an error of the build for another.
// covers: VR-1177
func TestFrameworks(t *testing.T) {
	for _, tt := range []struct {
		name, args string
		frameworks bool
		want       string // the flags
		refused    string // or the flag that is refused
	}{
		{"two, one of them twice", "-framework Security -lm -framework CoreFoundation -framework Security -Llib", true, "-L$DIR/lib -framework Security -lm -framework CoreFoundation", ""},
		{"another system", "-lm -framework Security", false, "", "-framework Security"},
		{"no name", "-lm -framework", true, "", "-framework"},
		{"a flag for a name", "-framework -lm", true, "", "-framework -lm"},
		{"an option behind the name", "-framework Security,weak", true, "", "-framework Security,weak"},
		{"a name alone", "Security", true, "", "Security"},
		{"in one word", "-frameworkSecurity", true, "", "-frameworkSecurity"},
		{"another flag of the linker", "-F/tmp", true, "", "-F/tmp"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "main.vare", "//vare:link "+tt.args+"\npackage main\n\nfunc main() {}\n")
			set, diags := source.NewSet(), &source.Diagnostics{}
			pkgs, err := (&Config{}).LoadProgram(dir, set, diags)
			if err != nil || diags.Len() > 0 {
				t.Fatal(err, diags.List())
			}
			got, err := linkFlags(pkgs, set, tt.frameworks)
			if tt.refused != "" {
				wantError(t, err, TagLinkFlagRefused, "linkFlags.LinkFlagRefused")
				if appErr, _ := errors.FromError(err); appErr != nil && appErr.Metadata["flag"] != tt.refused {
					t.Errorf("the flag %q is refused, want %q", appErr.Metadata["flag"], tt.refused)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.ReplaceAll(tt.want, "$DIR", dir); strings.Join(got, " ") != want {
				t.Errorf("flags %q, want %q", got, want)
			}
		})
	}
}

// TestHasFrameworks: macOS and iOS have frameworks, whatever system the compiler
// runs on.
func TestHasFrameworks(t *testing.T) {
	for _, tt := range []struct {
		target, host string
		want         bool
	}{
		{"", "darwin", true},
		{"", "linux", false},
		{"darwin/arm64", "linux", true},
		{"ios/arm64", "darwin", true},
		{"linux/amd64", "darwin", false},
		{TargetFreestanding, "darwin", false},
	} {
		target := tt.target
		if target == "" {
			target = tt.host + "/arm64"
		}
		if got := hasFrameworks(targetOf(target, "")); got != tt.want {
			t.Errorf("hasFrameworks(%q, %q) = %v, want %v", tt.target, tt.host, got, tt.want)
		}
	}
}

// TestFrameworkBuild builds a program that names a framework: on a Mac the linker
// finds the one that is there and not the other; elsewhere the build is refused.
// covers: VR-1177
func TestFrameworkBuild(t *testing.T) {
	needCC(t)
	files := func(framework string) map[string]string {
		return map[string]string{
			"main.vare": "//vare:link -framework " + framework + "\npackage main\n\n//vare:extern\nfunc kind() uint64\n\nfunc main() { println(kind()) }\n",
			"kind.c":    "#ifdef __APPLE__\n#include <CoreFoundation/CoreFoundation.h>\nunsigned long kind(void) { return CFStringGetTypeID(); }\n#endif\n",
		}
	}
	if runtime.GOOS != "darwin" {
		_, _, err := buildFiles(t, "", files("CoreFoundation"))
		wantError(t, err, TagLinkFlagRefused, "Build->cTree.collect->linkFlags.LinkFlagRefused")
		return
	}
	cc := hosttest.OpenCC(t, "clang")
	if _, diags, err := buildFiles(t, cc, files("CoreFoundation")); err != nil || len(diags) > 0 {
		t.Errorf("%v %v", diags, err)
	}
	_, _, err := buildFiles(t, cc, files("NoSuchFramework"))
	wantError(t, err, TagCCFailed, "Build->Options.linkHosted->Options.linkMac->RunCC.CCFailed")

	// The header of a framework, without a file of C: a declaration is compared
	// with it as with any other header.
	for _, tt := range []struct{ result, want string }{
		{"uint64", ""},
		{"int32", "main.vare:6: "},
	} {
		_, diags, err := buildFiles(t, cc, map[string]string{"main.vare": "//vare:link -framework CoreFoundation\n//vare:include <CoreFoundation/CoreFoundation.h>\npackage main\n\n//vare:extern\nfunc CFStringGetTypeID() " + tt.result + "\n\nfunc main() { println(CFStringGetTypeID()) }\n"})
		if err != nil || len(diags) > 1 || (len(diags) == 1) != (tt.want != "") || !strings.HasPrefix(strings.Join(diags, ""), tt.want) {
			t.Errorf("the function with the result %s: %q, %v, want %q", tt.result, diags, err, tt.want)
		}
	}
}

// TestPackageLibraries links a library in a directory of the package, which
// //vare:link names: a static one is a part of the program, and of a shared one the
// program has the name alone, which the library says itself.
// covers: VR-1178
func TestPackageLibraries(t *testing.T) {
	needCC(t)
	mac := runtime.GOOS == "darwin"
	shared, name := "libseven.so", "-soname"
	if mac {
		shared, name = "libseven.dylib", "-install_name"
	}
	for _, cc := range []string{"gcc", "clang"} {
		for _, isShared := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, shared %v", cc, isShared), func(t *testing.T) {
				if why := hosttest.MissingCC(cc); why != "" {
					t.Skip(why)
				}
				command := func(tool string, args ...string) {
					t.Helper()
					if out, err := exec.Command(tool, args...).CombinedOutput(); err != nil {
						t.Fatalf("%s %q: %v\n%s", tool, args, err, out)
					}
				}
				// clang builds for the processor of the Mac, which is another one than the
				// program's when the test runs through Rosetta.
				system, err := systemFlags(targetOf("", ""), "")
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				write(t, dir, "main.vare", "//vare:link -lseven -Llib\npackage main\n\n//vare:extern\nfunc seven() int32\n\nfunc main() {\n\tif seven() != 7 {\n\t\tpanic(\"wrong\")\n\t}\n}\n")
				lib := filepath.Join(dir, "lib")
				if err := os.Mkdir(lib, 0o755); err != nil {
					t.Fatal(err)
				}
				work := t.TempDir()
				source, object := write(t, work, "seven.c", "int seven(void) { return 7; }\n"), filepath.Join(work, "seven.o")
				command(cc, append(system, "-fPIC", "-c", "-o", object, source)...)
				path := filepath.Join(lib, shared)
				if isShared {
					// With its whole path for a name it is found from every directory. -Wl
					// would end at a comma in the path.
					command(cc, append(system, "-shared", "-Xlinker", name, "-Xlinker", path, "-o", path, object)...)
				} else {
					command("ar", "rcs", filepath.Join(lib, "libseven.a"), object)
				}

				bin := filepath.Join(work, "program")
				res, err := Build(Options{Dir: dir, Output: bin, CC: hosttest.OpenCC(t, cc), Backend: BackendC})
				if err != nil || res.Diags.Len() > 0 {
					t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
				}
				inside, needed := functionOf(t, bin, "seven", mac)
				if inside == isShared || slices.Contains(needed, path) != isShared {
					t.Errorf("the program has the function: %v; it needs %q", inside, needed)
				}
				hosttest.NeedRuntime(t)
				if out, err := hosttest.Timed(t, 60, bin).CombinedOutput(); err != nil {
					t.Errorf("%v\n%s", err, out)
				}
			})
		}
	}
}

// functionOf reports whether the program in the file bin has the function of C of
// that name itself, and returns the shared libraries that it needs.
func functionOf(t *testing.T, bin, name string, mac bool) (inside bool, needed []string) {
	t.Helper()
	if mac {
		file, err := macho.Open(bin)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()
		if needed, err = file.ImportedLibraries(); err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(file.Symtab.Syms, func(s macho.Symbol) bool { return s.Name == "_"+name && s.Sect != 0 }), needed
	}
	file, err := elf.Open(bin)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if needed, err = file.ImportedLibraries(); err != nil {
		t.Fatal(err)
	}
	symbols, err := file.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(symbols, func(s elf.Symbol) bool { return s.Name == name && s.Section != elf.SHN_UNDEF }), needed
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

//vare:extern printf
//vare:variadic 1
func open(format *byte, x int) int32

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
int32_t vr_x_app__x_open(uint8_t *a0, int64_t a1) { return printf(a0, a1); }
`
	if got := strings.TrimPrefix(text, glueStart); got != want {
		t.Errorf("glue file:\n%s\nwant:\n%s", got, want)
	}
	first := strings.Count(glueStart, "\n") + 1
	for i, line := range []int{1, 2, 19, 16, 13, 25, 22, 29} {
		if got := set.Position(lines[first+i]).Line; got != line {
			t.Errorf("line %d of the glue file stands for line %d, want %d", first+i, got, line)
		}
	}
}

// TestUnionHeader checks independently mismatched sizes and alignments.
// covers: VR-3508
func TestUnionHeader(t *testing.T) {
	needCC(t)
	for _, tt := range []struct {
		name   string
		member string
		ok     bool
	}{
		{"matching", "uint64_t value", true},
		{"size", "uint64_t values[2]", false},
		{"alignment", "uint8_t bytes[8]", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "x.vare", "//vare:include \"payload.h\"\npackage x\n\n//vare:union\ntype Payload struct{ value uint64 }\n")
			write(t, dir, "payload.h", "#include <stdint.h>\ntypedef union { "+tt.member+"; } Payload;\n")
			set, diags := source.NewSet(), &source.Diagnostics{}
			pkgs, err := Load(dir, set, diags)
			if err != nil || diags.Len() != 0 {
				t.Fatal(err, diags.List())
			}
			if err := CheckHeaders("", pkgs, diags); err != nil {
				t.Fatal(err)
			}
			if tt.ok {
				if diags.Len() != 0 {
					t.Fatal(diags.List())
				}
				return
			}
			if diags.Len() != 1 {
				t.Fatalf("want one diagnostic, got %v", diags.List())
			}
			diag := diags.List()[0]
			if set.Position(diag.Pos).Line != 5 || !strings.Contains(diag.Msg, "C union Payload has a different size or alignment") {
				t.Errorf("want a layout diagnostic at the union declaration, got %v", diag)
			}
		})
	}
}

// TestGlueDeprecated: a function and a constant that the header calls deprecated
// can be declared, and a declaration of one that does not fit is a mistake.
// covers: VR-1239 VR-1241
func TestGlueDeprecated(t *testing.T) {
	needCC(t)
	for _, cc := range []string{"gcc", "clang"} {
		if why := hosttest.MissingCC(cc); why != "" {
			t.Log(why)
			continue
		}
		for _, tt := range []struct{ name, params, want string }{
			{"fits", "n int32", ""},
			{"another number of arguments", "n, m int32", "main.vare:5"},
		} {
			t.Run(cc+" "+tt.name, func(t *testing.T) {
				_, diags, err := buildFiles(t, hosttest.OpenCC(t, cc), map[string]string{
					"main.vare": "//vare:include \"old.h\"\npackage main\n\n//vare:extern\nfunc old(" + tt.params + ") int32\n\n//vare:extern OLD\nvar limit int32\n\nfunc main() { println(limit) }\n",
					"old.h":     "__attribute__((deprecated)) int old(int n);\nenum { OLD __attribute__((deprecated)) = 7 };\n",
					"old.c":     "int old(int n) { return n; }\n",
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Join(diags, "\n"); (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
					t.Errorf("diagnostics %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// TestGlueVariadic: what //vare:variadic says is compared with the header (SPEC
// §14.5), and a declaration without it is none that does not fit. A format with
// nothing behind it is a call as any other, though a C compiler warns of it.
// covers: VR-1239
func TestGlueVariadic(t *testing.T) {
	needCC(t)
	const header = `#include <stdarg.h>
__attribute__((format(printf, 1, 2))) int say(const char *format, ...);
int add(int n, int m, ...);
void none(int n, ...);
int plain(int n, int m);
int setopt(int n, int what, ...);
#define setopt(n, what, value) setopt(n, what, value)
#define alias(...) add(__VA_ARGS__)
`
	// The glue file calls what is declared, so the program is linked with it.
	const functions = `#include "some.h"
int say(const char *format, ...) { return format != 0; }
int add(int n, int m, ...) { return n + m; }
void none(int n, ...) { (void)n; }
int plain(int n, int m) { return n + m; }
int (setopt)(int n, int what, ...) { return n + what; }
`
	const differs = "main.vare:6: //vare:variadic "
	tests := []struct{ name, directive, decl, want string }{
		{"one before it", "//vare:variadic 1", "func say(f *byte, x int32, y float64) int32", ""},
		{"a format alone", "//vare:variadic 1", "func say(f *byte) int32", ""},
		{"a format alone without the directive", "//", "func say(f *byte) int32", ""},
		{"two before it", "//vare:variadic 2", "func add(n, m int32, x int64) int32", ""},
		{"two and none behind", "//vare:variadic 2", "func add(n, m int32) int32", ""},
		{"no result", "//vare:variadic 1", "func none(n int32, x unsafe.Pointer)", ""},
		{"a macro that takes three", "//vare:variadic 2", "func setopt(n, what, value int32) int32", ""},
		{"a macro and no function, without the directive", "//", "func alias(n, m, x int32) int32", ""},
		{"one too few", "//vare:variadic 1", "func add(n, m int32, x int64) int32", differs + "1 does not fit the C header: "},
		{"one too many", "//vare:variadic 3", "func add(n, m, x int32) int32", differs + "3 does not fit the C header: the header has fewer parameters before the ... of add"},
		{"two instead of one", "//vare:variadic 2", "func say(f *byte, x int32) int32", differs + "2 does not fit the C header: the header has fewer parameters before the ... of say"},
		{"no ... in C", "//vare:variadic 1", "func plain(n, m int32) int32", differs + "1 does not fit the C header: "},
		{"no ... in C, all before it", "//vare:variadic 2", "func plain(n, m int32) int32", differs + "2 does not fit the C header: "},
		{"a macro and no function", "//vare:variadic 2", "func alias(n, m, x int32) int32", differs + "2 does not fit the C header: "},
		{"another mistake first", "//vare:variadic 3", "func add(n int32, m unsafe.Pointer, x int32) int32", "main.vare:6: the declaration does not fit the C header: "},
	}
	for _, name := range []string{"gcc", "clang"} {
		if why := hosttest.MissingCC(name); why != "" {
			t.Log(why)
			continue
		}
		cc := hosttest.OpenCC(t, name)
		for _, tt := range tests {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
				_, diags, err := buildFiles(t, cc, map[string]string{
					"main.vare": "//vare:include \"some.h\"\npackage main\nimport \"unsafe\"\n" + tt.directive + "\n//vare:extern\n" + tt.decl + "\nvar p unsafe.Pointer\nfunc main() { println(p == nil) }\n",
					"some.h":    header,
					"some.c":    functions,
				})
				if err != nil {
					t.Fatal(err)
				}
				got := strings.Join(diags, "\n")
				if (got == "") != (tt.want == "") || !strings.HasPrefix(got, tt.want) || len(diags) > 1 {
					t.Errorf("diagnostics %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// TestVariadicFileErrors: the errors of the compiler when it asks a header about
// a "...", by their routes.
func TestVariadicFileErrors(t *testing.T) {
	needCC(t)
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "//vare:include <stdio.h>\npackage main\n\n//vare:extern\n//vare:variadic 1\nfunc printf(format *byte, x int32) int32\n\nfunc main() {}\n")
	set, diags := source.NewSet(), &source.Diagnostics{}
	pkgs, err := Load(dir, set, diags)
	if err != nil || diags.Len() > 0 {
		t.Fatal(err, diags.List())
	}
	p := pkgs[len(pkgs)-1]
	if err := checkVariadic(t.Context(), Compiler{Path: cc}, nil, filepath.Join(dir, "a.c"), p, diags); err != nil || diags.Len() > 0 {
		t.Fatal(err, diags.List())
	}
	err = checkVariadic(t.Context(), Compiler{Path: cc}, nil, filepath.Join(dir, "none", "a.c"), p, diags)
	wantError(t, err, TagGlueWriteFailed, "checkVariadic->writeText->WriteFile->Output.create.GlueWriteFailed")
	err = checkVariadic(t.Context(), Compiler{Path: cc}, []string{"-no-such-flag"}, filepath.Join(dir, "a.c"), p, diags)
	wantError(t, err, TagCCFailed, "checkVariadic.CCFailed")
}

// needCC skips a test on a machine without the C compilers named, or without
// any when none is named. Without a name the test builds with the compiler that
// Build finds: where no program can be linked yet that is the one of
// hosttest.OpenCC, so that the C is still compiled and read.
func needCC(t *testing.T, names ...string) {
	t.Helper()
	for _, cc := range names {
		if why := hosttest.MissingCC(cc); why != "" {
			t.Skip(why)
		}
	}
	if len(names) > 0 {
		return
	}
	path, err := FindCC("")
	if err != nil {
		t.Skip("no C compiler is installed: gcc or clang is needed for this test")
	}
	if cc := hosttest.OpenCC(t, path); cc != path {
		t.Setenv("CC", cc)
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
	for _, backend := range hostBackends(t) {
		bin := filepath.Join(t.TempDir(), "tests")
		opts := Options{Dir: dir, Output: bin, Backend: backend, Test: true}
		if backend == BackendNative {
			opts.CC = hosttest.LinkCC(t, "")
		}
		res, err := Build(opts)
		if err != nil {
			t.Fatalf("%s: %v", backend, err)
		}
		if res.Diags.Len() != 0 {
			t.Fatalf("%s: diagnostics:\n%s", backend, diagnostics(t, res.Set, res.Diags))
		}
		needRun(t, backend)
		out, err := hosttest.Timed(t, 60, bin).CombinedOutput()
		if err != nil || string(out) != "PASS\nok  \texample.com/two\n" {
			t.Errorf("%s: %v\n%s", backend, err, out)
		}
	}
}

// TestVariadicGlue: the function of a glue file has the parameters of the
// declaration, so a call of it passes none behind a "...", whatever
// //vare:variadic says of the function of C behind it (SPEC §14.1, §14.5).
func TestVariadicGlue(t *testing.T) {
	const body = "package main\n\n//vare:extern\n//vare:variadic 1\nfunc printf(format *byte, x int32) int32\n\nfunc main() { printf(nil, 1) }\n"
	for _, tt := range []struct {
		name, src, extern string
		variadic          int
	}{
		{"without a header", body, "printf", 1},
		{"with a header", "//vare:include <stdio.h>\n" + body, lower.GlueFunc("main", "printf"), 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "main.vare", tt.src)
			set, diags := source.NewSet(), &source.Diagnostics{}
			pkgs, err := Load(dir, set, diags)
			if err != nil {
				t.Fatal(err)
			}
			list := make([]lower.Package, len(pkgs))
			for i, p := range pkgs {
				list[i] = lower.Package{Path: p.Path, Result: p.Result}
			}
			prog, err := lower.Lower(list, set, diags, lower.Options{})
			if err != nil || diags.Len() > 0 {
				t.Fatal(err, diags.List())
			}
			for _, f := range prog.Funcs {
				if f.Name == "main.printf" {
					if f.Extern != tt.extern || f.Variadic != tt.variadic {
						t.Errorf("%q with %d parameters before the ..., want %q with %d", f.Extern, f.Variadic, tt.extern, tt.variadic)
					}
					return
				}
			}
			t.Error("the program has no function main.printf")
		})
	}
}

// TestVariadicLayer: the layer over a C library says of every function of C
// with a "..." that it declares where the "..." begins (SPEC §14.1): Apple's
// arm64 would call it wrongly otherwise.
func TestVariadicLayer(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport \"os\"\n\nfunc main() { println(len(os.Args)) }\n")
	for _, target := range []string{"linux/amd64", "linux/arm64", "android/arm64", "darwin/arm64", TargetIOS} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			cfg := Config{Target: target}
			set, diags := source.NewSet(), &source.Diagnostics{}
			pkgs, err := cfg.Load(dir, set, diags)
			if err != nil || diags.Len() > 0 {
				t.Fatal(err, diags.List())
			}
			want := map[string]int{"open": 2, "openat": 3, "fcntl": 2, "ioctl": 2}
			// Linux and Android use long syscall(long number, ...).
			if strings.HasPrefix(target, "linux/") || strings.HasPrefix(target, "android/") {
				want["syscall"] = 1
			}
			found := map[string]int{}
			for _, p := range pkgs {
				if p.Path != lower.RuntimePath {
					continue
				}
				scope := p.Result.Pkg.Scope()
				for _, name := range scope.Names() {
					if fn, ok := scope.Lookup(name).(*types.Func); ok && (fn.Variadic() > 0 || want[fn.Extern()] > 0) {
						// Multiple wrappers may name the same C function. Check every one.
						if n := want[fn.Extern()]; fn.Variadic() != n {
							t.Errorf("%s calls %s with %d fixed parameters, want %d", name, fn.Extern(), fn.Variadic(), n)
						}
						found[fn.Extern()] = fn.Variadic()
					}
				}
			}
			if !maps.Equal(found, want) {
				t.Errorf("the parameters before each ...: %v, want %v", found, want)
			}
		})
	}
}

// TestVariadicPackages: the packages of a program agree about where the "..." of
// a function of C begins, as the declarations of one package do (SPEC §14.1).
// The library is right about what it declares, and a header about its own
// package, which is not reported.
// covers: VR-1165
func TestVariadicPackages(t *testing.T) {
	const (
		head   = "package main\n\nimport _ \"example.com/p/lib\"\n\nfunc main() {}\n\n" // the declaration starts at line 7
		lib    = "package lib\n\n"
		two    = "//vare:extern dprintf\n//vare:variadic 2\nfunc Two(fd int32, format *byte, x int32) int32\n"
		one    = "//vare:extern dprintf\n//vare:variadic 1\nfunc one(fd int32, format *byte) int32\n"
		none   = "//vare:extern dprintf\nfunc none(fd int32, format *byte) int32\n"
		header = "//vare:include <stdio.h>\n"
		places = "main.vare:9: the C function dprintf has its ... behind 2 of the parameters of Two of the package example.com/p/lib, and behind 1 of those of one: it begins at one place"
	)
	tests := []struct {
		name, lib, main string
		want            string // or "" when nothing is wrong
	}{
		{"one says nothing", lib + two, head + none,
			"main.vare:8: the function none needs //vare:variadic 2: Two of the package example.com/p/lib says so of the C function dprintf"},
		{"the imported one says nothing", lib + none, head + two,
			"lib.vare:4: the function none needs //vare:variadic 2: Two of the package main says so of the C function dprintf"},
		{"another number", lib + two, head + one, places},
		{"the same number", lib + two, head + two, ""},
		{"nobody says it", lib + none, head + none, ""},
		{"the library says it", lib, head + "//vare:extern open\nfunc create(path *byte, flags, mode int32) int32\n",
			"main.vare:8: the function create needs //vare:variadic 2: copen of the package runtime says so of the C function open"},
		{"the library says that there is none", lib, head + "//vare:extern close\n//vare:variadic 1\nfunc shut(fd int32) int32\n",
			"main.vare:9: the function shut has //vare:variadic 1, and the C function close has no ...: cclose of the package runtime is declared without one"},
		{"as the library", lib, head + "//vare:extern close\nfunc shut(fd int32) int32\n", ""},
		{"a header is right", header + lib + two, head + one, places},
		{"a header is right about what is imported", lib + strings.Replace(one, "one", "One", 1), header + head + two,
			"lib.vare:5: the C function dprintf has its ... behind 2 of the parameters of Two of the package main, and behind 1 of those of One: it begins at one place"},
		{"a package with a header says nothing", lib + two, header + head + none, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := asmProgram(t, map[string]string{"vare.mod": "module example.com/p\n", "lib/lib.vare": tt.lib, "main.vare": tt.main})
			res := &Result{Set: source.NewSet(), Diags: &source.Diagnostics{}}
			pkgs, err := new(Config).LoadProgram(dir, res.Set, res.Diags)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatal(err, res.Diags.List())
			}
			checkVariadics(pkgs, res)
			var lines []string
			for _, d := range res.Diags.List() {
				pos := res.Set.Position(d.Pos)
				lines = append(lines, filepath.Base(pos.File)+":"+strconv.Itoa(pos.Line)+": "+d.Msg)
			}
			if got := strings.Join(lines, "\n"); got != tt.want {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
	t.Run("in a build", func(t *testing.T) {
		dir := asmProgram(t, map[string]string{"vare.mod": "module example.com/p\n", "lib/lib.vare": lib + two, "main.vare": head + one})
		res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "prog"), Backend: BackendC})
		if err != nil {
			t.Fatal(err)
		}
		if list := res.Diags.List(); len(list) != 1 || "main.vare:9: "+list[0].Msg != places {
			t.Errorf("diagnostics %v, want %q", list, places)
		}
	})
	t.Run("a function of assembly", func(t *testing.T) {
		dir := asmProgram(t, map[string]string{"vare.mod": "module example.com/p\n", "lib/lib.vare": lib + two, "main.vare": head + none, "mine_" + runtime.GOARCH + ".s": ".text\n.global dprintf\ndprintf:\n\tret\n"})
		res := &Result{Set: source.NewSet(), Diags: &source.Diagnostics{}}
		pkgs, err := new(Config).LoadProgram(dir, res.Set, res.Diags)
		if err != nil {
			t.Fatal(err)
		}
		if checkVariadics(pkgs, res); res.Diags.Len() > 0 {
			t.Errorf("diagnostics: %v", res.Diags.List())
		}
	})
}
