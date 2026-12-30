// Package testbuild is what the tests under check/ share. It runs the compiler
// as a program and imports nothing of it (step 30.1). Only tests import it.
package testbuild

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Root returns the directory of the repository.
func Root(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("no directory above the test has a go.mod")
		}
		dir = up
	}
}

// Compiler builds the compiler, and returns its path. Beside it lies no validator
// but a script that finds everything shown (yes): the tests under check/ look
// themselves at what the compiler wrote, also at what no validator would let pass.
func Compiler(t testing.TB) string {
	t.Helper()
	const command = "github.com/rm4n0s/varemara/cmd/varemara"
	path := filepath.Join(t.TempDir(), "varemara")
	if out, err := exec.Command("go", "build", "-o", path, command).CombinedOutput(); err != nil {
		t.Fatalf("go build of the compiler: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "varecheck"), []byte(yes), 0o755); err != nil {
		t.Fatal(err)
	}
	// "go test" keeps the result of a test until a file that it looked at has
	// changed. The compiler is not a part of the test, so the test looks at its
	// files.
	const files = `{{if .Module}}{{if .Module.Main}}{{$d := .Dir}}{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .EmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}`
	list, err := exec.Command("go", "list", "-deps", "-f", files, command).Output()
	if err != nil {
		t.Fatalf("go list of the compiler: %v", err)
	}
	for _, name := range strings.Fields(string(list)) {
		if _, err := os.Stat(name); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// yes is a validator for a compiler of any version, the one beside it.
const yes = `#!/bin/sh
version=$("$(dirname "$0")/varemara" version | sed -n '1s/^varemara //p')
if [ "$1" = -version ]; then
	echo "varecheck $version"
else
	case "$5" in
	*/project.json)
		project=$(python3 -c 'import sys,hashlib; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$5") || exit
		echo '{"version":"'"$version"'","project":"'"$project"'","taken":[]}' ;;
	*) echo '{"version":"'"$version"'","taken":[]}' ;;
	esac
fi
`

// NeedNative skips the test where the native backend writes no program that the
// machine runs.
func NeedNative(t testing.TB) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
}

// NeedTools skips the test when one of the programs is not installed, or is
// another one of that name.
func NeedTools(t testing.TB, names ...string) {
	t.Helper()
	for _, name := range names {
		if why := missing(name); why != "" {
			t.Skip(why)
		}
	}
}

// others are the words in what a program says of its version by which it is not the
// one that the tests mean: on a Mac gcc is clang, and objdump and as are those of
// LLVM, with other flags and another way of writing.
var others = map[string]string{"gcc": "clang version ", "objdump": "LLVM", "as": "clang version "}

// missing says why the program cannot be used under that name, or returns "".
func missing(name string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name + " is not installed"
	}
	if other := others[name]; other != "" {
		if out, err := exec.Command(path, "--version").CombinedOutput(); err == nil && strings.Contains(string(out), other) {
			return "the command " + name + " of this machine is the one of LLVM, and the one of GNU is not installed"
		}
	}
	return ""
}

// Assemble makes the object file out for Linux on x86-64 of the file in, in the
// syntax of GNU as: with that program, or with clang where it is missing. It skips
// the test when neither is installed.
func Assemble(t testing.TB, out, in string) {
	t.Helper()
	command := []string{"as", "--64"}
	if why := missing("as"); why != "" {
		if missing("clang") != "" {
			t.Skip(why + ", and no clang in its place")
		}
		command = []string{"clang", "--target=x86_64-unknown-linux-gnu", "-c", "-x", "assembler"}
	}
	if msg, err := exec.Command(command[0], append(command[1:], "-o", out, in)...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", command[0], err, msg)
	}
}

// HasWasm says whether the programs that build a module of WebAssembly are
// installed.
func HasWasm() bool {
	for _, name := range []string{"clang", "wasm-ld"} {
		if _, err := exec.LookPath(name); err != nil {
			return false
		}
	}
	return true
}

// Programs returns testdata/run and executable examples. Freestanding
// examples use a launch script instead of a hosted main function.
func Programs(t testing.TB) []string {
	t.Helper()
	var dirs []string
	for _, root := range []string{"testdata/run", "examples"} {
		files, err := filepath.Glob(filepath.Join(Root(t), root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			dir := filepath.Dir(file)
			if slices.Contains(dirs, dir) || fileExists(filepath.Join(dir, "index.html")) {
				continue
			}
			if root == "examples" && !fileExists(filepath.Join(dir, "run.sh")) {
				if strings.HasSuffix(file, "_test.vare") {
					continue
				}
				source, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(source, []byte("\nfunc main()")) {
					continue
				}
			}
			dirs = append(dirs, dir)
		}
	}
	if len(dirs) == 0 {
		t.Fatal("there are no test programs")
	}
	return dirs
}

// Flags returns the flags that the program in the directory is built with. The
// test is skipped when the checked mode does not have them, or when the program
// has a file that keeps the native backend from it and native is set.
func Flags(t testing.TB, dir string, native bool) []string {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "skip-native")); native && err == nil {
		t.Skip("the program has a file skip-native")
	}
	var flags []string
	if text, err := os.ReadFile(filepath.Join(dir, "flags")); err == nil {
		flags = strings.Fields(string(text))
	}
	for _, f := range flags {
		if strings.HasPrefix(f, "-cpu") || strings.HasPrefix(f, "-layer") {
			t.Skipf("the program is built with %s, which the checked mode does not have", f)
		}
	}
	if fileExists(filepath.Join(dir, "run.sh")) { // an example without an operating system
		flags = append(flags, "-target", "freestanding/amd64")
	}
	return flags
}

// Built is what a build in the checked mode left.
type Built struct {
	Dir     string // the directory of -keep
	Lowered string // the file with the lowered form
	Program string // the executable
	Native  string // what the native backend wrote: the executable, or the object file that a C compiler linked
}

// Build builds the program in the directory in the checked mode.
func Build(t testing.TB, compiler, dir string, flags ...string) Built {
	t.Helper()
	keep := t.TempDir()
	b := Built{Dir: keep, Lowered: filepath.Join(keep, "program.low"), Program: filepath.Join(keep, "program")}
	args := append([]string{"-k", "5", "300", compiler, "build", "-checked"}, flags...)
	args = append(args, "-keep", keep, "-o", b.Program, dir)
	if out, err := exec.Command("timeout", args...).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	b.Native = b.Program
	if object := filepath.Join(keep, "program.o"); fileExists(object) {
		b.Native = object
	}
	return b
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}
