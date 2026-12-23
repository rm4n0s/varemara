package mathcompat

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write want.txt of testdata/run/11.6-bits and 39.3-cmplx-bits again, from what Go prints")

// files are the files of Go's package math that are written in Go for
// every processor: the ones that std/math is ported from.
var files = strings.Fields(`abs acosh asin asinh atan2 atan atanh bits cbrt const copysign dim erf erfinv
	exp expm1 floor fma frexp gamma hypot j0 j1 jn ldexp lgamma log10 log1p logb log modf mod nextafter
	pow10 pow remainder signbit sincos sin sinh sqrt tan tanh trig_reduce unsafe`)

// archBranch is the start of a function of Go's package that has
// assembly on some processor: "if haveArchExp { return archExp(x) }".
// The port and the copy that the test compares with do not have it.
var archBranch = regexp.MustCompile(`\tif haveArch\w+ \{\n\t\treturn arch\w+\([^\n]*\)\n\t\}\n`)

const (
	licenceLine = "// license that can be found in the LICENSE file.\n"
	portLine    = "//\n// Ported to Varemara from Go 1.27.3, src/math/"
)

// goFlags are the flags for the go command that runs a program. On arm64,
// ppc64 and s390x Go's compiler fuses x*y+z into one operation, which rounds
// once, as its language allows; Varemara never does (SPEC §7.1), nor does Go
// on amd64. The switch fmahash of Go's compiler names the places where it may
// fuse, and "n" is none, so every processor gives the same bits.
const goFlags = "GOFLAGS=-mod=mod -gcflags=all=-d=fmahash=n"

// goMath returns the directory of Go's package math, and skips the test
// when the reference source is not there.
func goMath(t *testing.T) (root, dir string) {
	t.Helper()
	root = filepath.Join("..", "..")
	dir = filepath.Join(root, "reference", "go", "src", "math")
	if _, err := os.Stat(filepath.Join(dir, "sin.go")); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's package math cannot be read")
	}
	return root, dir
}

// portable returns Go's file of the name given without its branches to
// assembly, and how many it had.
func portable(t *testing.T, dir, name string) (string, int) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(dir, name+".go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	n := len(archBranch.FindAllString(text, -1))
	text = archBranch.ReplaceAllString(text, "")
	if strings.Contains(text, "haveArch") {
		t.Fatalf("%s.go still names an assembly function after its branches were taken out", name)
	}
	return text, n
}

// TestFiles checks that every file of std/math is Go's file: with the
// line that says where it comes from, without the branches to assembly,
// and nothing else changed. gamma.vare is the one file with more, the
// two places where Go jumps with goto; it is compared without them.
func TestFiles(t *testing.T) {
	root, dir := goMath(t)
	branches := 0
	for _, name := range files {
		text, n := portable(t, dir, name)
		branches += n
		if strings.Count(text, licenceLine) != 1 {
			t.Fatalf("%s.go has no line of the licence to put the line of the port after", name)
		}
		want := strings.Replace(text, licenceLine, licenceLine+portLine+name+".go.\n", 1)
		got, err := os.ReadFile(filepath.Join(root, "std", "math", name+".vare"))
		if err != nil {
			t.Fatal(err)
		}
		have := string(got)
		if name == "gamma" {
			const jump = "\t\t\tgoto small\n"
			const small = "\nsmall:\n\tif x == 0 {\n\t\treturn Inf(1)\n\t}\n\treturn z / ((1 + Euler*x) * x)\n}\n"
			const inPlace = "\t\t\t// In Go: goto small, a label at the end of the function\n\t\t\t// with these two statements. Varemara has no goto.\n\t\t\tif x == 0 {\n\t\t\t\treturn Inf(1)\n\t\t\t}\n\t\t\treturn z / ((1 + Euler*x) * x)\n"
			if strings.Count(want, jump) != 2 || strings.Count(want, small) != 1 {
				t.Fatalf("gamma.go is not the file that the port knows: %d jumps to small", strings.Count(want, jump))
			}
			want = strings.ReplaceAll(want, jump, inPlace)
			want = strings.Replace(want, small, "\n}\n", 1)
			want = strings.Replace(want, "\treturn z * p / q\n\n}\n", "\treturn z * p / q\n}\n", 1)
		}
		if have != want {
			t.Errorf("std/math/%s.vare is not Go's %s.go with the line of the port and without its branches to assembly", name, name)
		}
	}
	if branches != 34 {
		t.Errorf("Go's files have %d branches to assembly, and the port was made for 34: read what changed", branches)
	}
	// And the package has no other file that is not a test or the notes
	// of the port.
	entries, err := os.ReadDir(filepath.Join(root, "std", "math"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, name := range files {
		known[name+".vare"] = true
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || known[name] || strings.HasSuffix(name, "_test.vare") || name == "PORT.md" {
			continue
		}
		t.Errorf("std/math/%s is no file of Go's package", name)
	}
}

// writePureMath writes the Go code of Go's package math, without its
// branches to assembly, as the package puremath of the module that
// work holds.
func writePureMath(t *testing.T, dir, work string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(work, "puremath"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		text, _ := portable(t, dir, name)
		if strings.Count(text, "\npackage math\n") != 1 {
			t.Fatalf("%s.go has no package clause of math", name)
		}
		text = strings.Replace(text, "\npackage math\n", "\npackage puremath\n", 1)
		if err := os.WriteFile(filepath.Join(work, "puremath", name+".go"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestBits builds the program testdata/run/11.6-bits in Go, against a
// copy of the Go code of Go's package math, and compares what it prints
// with the golden output of the program: a hash of the bits of the
// results of every function for some three thousand numbers. The
// end-to-end tests compare the same file with what the program prints
// when Varemara builds it, with every C compiler and mode, so every
// function of std/math gives Go's result for every one of those numbers.
func TestBits(t *testing.T) {
	root, dir := goMath(t)
	work := t.TempDir()
	writePureMath(t, dir, work)
	program := filepath.Join(root, "testdata", "run", "11.6-bits")
	src, err := os.ReadFile(filepath.Join(program, "main.vare"))
	if err != nil {
		t.Fatal(err)
	}
	// The program is Go but for its import and for println, which
	// writes to the standard error output in Go.
	const imports = "\nimport m \"math\"\n"
	if strings.Count(string(src), imports) != 1 {
		t.Fatalf("the program has no line %q", imports)
	}
	main := strings.Replace(string(src), imports, "\nimport (\n\t\"fmt\"\n\t\"os\"\n\n\tm \"mathbits/puremath\"\n)\n\nfunc println(a ...any) { fmt.Fprintln(os.Stdout, a...) }\n", 1)
	if err := os.WriteFile(filepath.Join(work, "main.go"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "go.mod"), []byte("module mathbits\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = work
	cmd.Env = append(os.Environ(), goFlags, "GOPROXY=off", "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run .: %v\n%s", err, stderr.String())
	}

	golden := filepath.Join(program, "want.txt")
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("Go prints:\n%s\nand %s has:\n%s", got, golden, want)
	}
	if lines := bytes.Count(got, []byte("\n")); lines != 60 {
		t.Errorf("the program prints %d lines, want 60: a line for a function", lines)
	}
}

// cmplxFiles are the files of Go's package math/cmplx: all of them are
// written in Go for every processor, and std/math/cmplx is ported from them.
var cmplxFiles = strings.Fields(`abs asin conj exp isinf isnan log phase polar pow rect sin sqrt tan`)

const cmplxPortLine = "//\n// Ported to Varemara from Go 1.27.3, src/math/cmplx/"

// goCmplx returns the directory of Go's package math/cmplx, and skips the
// test when the reference source is not there.
func goCmplx(t *testing.T) (root, dir string) {
	t.Helper()
	root = filepath.Join("..", "..")
	dir = filepath.Join(root, "reference", "go", "src", "math", "cmplx")
	if _, err := os.Stat(filepath.Join(dir, "sin.go")); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's package math/cmplx cannot be read")
	}
	return root, dir
}

// TestCmplxFiles checks that every file of std/math/cmplx is Go's file,
// with the line that says where it comes from and nothing else changed,
// and that the package has no other file that is not a test or the notes
// of the port.
func TestCmplxFiles(t *testing.T) {
	root, dir := goCmplx(t)
	for _, name := range cmplxFiles {
		src, err := os.ReadFile(filepath.Join(dir, name+".go"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(src), licenceLine) != 1 {
			t.Fatalf("%s.go has no line of the licence to put the line of the port after", name)
		}
		want := strings.Replace(string(src), licenceLine, licenceLine+cmplxPortLine+name+".go.\n", 1)
		got, err := os.ReadFile(filepath.Join(root, "std", "math", "cmplx", name+".vare"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("std/math/cmplx/%s.vare is not Go's %s.go with the line of the port", name, name)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, "std", "math", "cmplx"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, name := range cmplxFiles {
		known[name+".vare"] = true
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || known[name] || strings.HasSuffix(name, "_test.vare") || name == "PORT.md" {
			continue
		}
		t.Errorf("std/math/cmplx/%s is no file of Go's package", name)
	}
	// Go's package has the same files, and no assembly.
	goEntries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range goEntries {
		name := e.Name()
		if strings.HasSuffix(name, "_test.go") || known[strings.TrimSuffix(name, ".go")+".vare"] {
			continue
		}
		t.Errorf("Go's package math/cmplx has the file %s, which the port does not have", name)
	}
}

// TestCmplxBits builds the program testdata/run/39.3-cmplx-bits in Go,
// against a copy of the Go code of Go's packages math and math/cmplx, and
// compares what it prints with the golden output of the program: a hash
// of the bits of the results of every function for some three thousand
// numbers. The end-to-end tests compare the same file with what the
// program prints when Varemara builds it, with every C compiler and mode.
func TestCmplxBits(t *testing.T) {
	root, dir := goMath(t)
	_, cdir := goCmplx(t)
	work := t.TempDir()
	writePureMath(t, dir, work)
	if err := os.Mkdir(filepath.Join(work, "purecmplx"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range cmplxFiles {
		src, err := os.ReadFile(filepath.Join(cdir, name+".go"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		if strings.Count(text, "\npackage cmplx\n") != 1 {
			t.Fatalf("%s.go has no package clause of cmplx", name)
		}
		text = strings.Replace(text, "\npackage cmplx\n", "\npackage purecmplx\n", 1)
		// Go's package imports math; the copy imports the one without
		// assembly.
		const single = "\nimport \"math\"\n"
		const grouped = "\nimport (\n\t\"math\"\n"
		switch {
		case strings.Count(text, single) == 1:
			text = strings.Replace(text, single, "\nimport math \"mathbits/puremath\"\n", 1)
		case strings.Count(text, grouped) == 1:
			text = strings.Replace(text, grouped, "\nimport (\n\tmath \"mathbits/puremath\"\n", 1)
		case strings.Contains(text, "\"math\""):
			t.Fatalf("%s.go imports math in a way that this test does not know", name)
		}
		if err := os.WriteFile(filepath.Join(work, "purecmplx", name+".go"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	program := filepath.Join(root, "testdata", "run", "39.3-cmplx-bits")
	src, err := os.ReadFile(filepath.Join(program, "main.vare"))
	if err != nil {
		t.Fatal(err)
	}
	// The program is Go but for println, which writes to the standard
	// error output in Go, and for its import of math/cmplx.
	const imports = "\nimport (\n\t\"math\"\n\t\"math/cmplx\"\n)\n"
	if strings.Count(string(src), imports) != 1 {
		t.Fatalf("the program has no import %q", imports)
	}
	main := strings.Replace(string(src), imports, "\nimport (\n\t\"fmt\"\n\t\"math\"\n\t\"os\"\n\n\tcmplx \"mathbits/purecmplx\"\n)\n\nfunc println(a ...any) { fmt.Fprintln(os.Stdout, a...) }\n", 1)
	if err := os.WriteFile(filepath.Join(work, "main.go"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "go.mod"), []byte("module mathbits\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = work
	cmd.Env = append(os.Environ(), goFlags, "GOPROXY=off", "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run .: %v\n%s", err, stderr.String())
	}

	golden := filepath.Join(program, "want.txt")
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("Go prints:\n%s\nand %s has:\n%s", got, golden, want)
	}
	if lines := bytes.Count(got, []byte("\n")); lines != 23 {
		t.Errorf("the program prints %d lines, want 23: a line for a function", lines)
	}
}
