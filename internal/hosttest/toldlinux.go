package hosttest

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// toldLinux is the variable that the tests of ToldLinux have in their environment.
const toldLinux = "VAREMARA_TEST_TOLD_LINUX"

// hostName finds where a source asks which machine it runs on.
var hostName = regexp.MustCompile(`\bruntime\.(GOOS|GOARCH)\b`)

// ToldLinux runs tests of the package in the working directory again, in a copy
// of the packages in dirs that is told, by "go test -overlay", that it runs on
// linux/amd64: the native backend writes the programs for Linux on every machine
// (docs/IMPLEMENTATION.md, step 50.1), and before step 34.1 a program is for the
// machine of the compiler alone.
//
// A program through C is one for Linux there too, whose C library this machine
// lacks: HasRuntime is false in the copy, and the C compiler of a build that names
// none is the one of OpenCC.
//
// The tests are those that call one of the functions markers of their package,
// which skip, or leave out, what builds natively when runtime.GOOS and
// runtime.GOARCH are another machine. The
// functions of this package ask the machine itself, so what runs a program is
// still skipped by LinuxAMD64. On Linux on x86-64 ToldLinux has nothing to do.
func ToldLinux(t *testing.T, markers []string, dirs ...string) {
	t.Helper()
	if RunsLinuxAMD64() {
		t.Skip("this machine is linux/amd64: no test was skipped")
	}
	t.Parallel()
	overlay := tellLinux(t, dirs)
	var tests []string
	names, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		found, err := testsThatCall(markers, src)
		if err != nil {
			t.Fatal(err)
		}
		tests = append(tests, found...)
	}
	if len(tests) == 0 {
		t.Fatalf("no test calls one of %v", markers)
	}
	cmd := Timed(t, 600, "go", "test", "-overlay", overlay, "-count=1", "-timeout", "590s", "-v",
		"-run", "^("+strings.Join(tests, "|")+")$", ".")
	cmd.Env = append(cmd.Environ(), toldLinux+"=1")
	if runtime.GOOS == "darwin" {
		cmd.Env = append(cmd.Env, "CC="+openCC(t, "clang", true))
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range tests {
		if !regexp.MustCompile(`(?m)^--- (PASS|SKIP): ` + name + ` `).Match(out) {
			t.Errorf("%s did not run:\n%s", name, out)
		}
	}
	// What the tests could not do here, with the reasons.
	for line := range strings.Lines(string(out)) {
		if strings.Contains(line, "--- SKIP") || strings.Contains(line, "_test.go:") {
			t.Log(strings.TrimRight(line, "\n"))
		}
	}
}

// LinuxCompiler builds the compiler as one that is told that it runs on
// linux/amd64, as ToldLinux does, and returns its path: on every machine it writes
// programs for Linux natively, which must not be run elsewhere. The word root is
// the directory of the module.
func LinuxCompiler(t testing.TB, root string) string {
	t.Helper()
	overlay := tellLinux(t, []string{filepath.Join(root, "cmd/varemara"), filepath.Join(root, "internal/build")})
	path := filepath.Join(t.TempDir(), "varemara")
	cmd := exec.Command("go", "build", "-overlay", overlay, "-o", path, "./cmd/varemara")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build of the compiler: %v\n%s", err, out)
	}
	return path
}

// tellLinux writes copies of the Go files in the directories in which the machine
// is linux/amd64, and returns the file that names them for the flag -overlay.
func tellLinux(t testing.TB, dirs []string) string {
	t.Helper()
	work, replace := t.TempDir(), map[string]string{}
	for _, dir := range dirs {
		names, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			text := onLinux(string(src))
			if text == string(src) {
				continue
			}
			abs, err := filepath.Abs(name)
			if err != nil {
				t.Fatal(err)
			}
			replace[abs] = filepath.Join(work, strconv.Itoa(len(replace))+".go")
			if err := os.WriteFile(replace[abs], []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	list, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(work, "overlay.json")
	if err := os.WriteFile(overlay, list, 0o600); err != nil {
		t.Fatal(err)
	}
	return overlay
}

// onLinux returns the source of a Go file with the machine that it runs on
// replaced by linux and amd64, and with its import of runtime still in use.
func onLinux(src string) string {
	text := hostName.ReplaceAllStringFunc(src, func(s string) string {
		if s == "runtime.GOOS" {
			return strconv.Quote("linux")
		}
		return strconv.Quote("amd64")
	})
	if text == src {
		return src
	}
	return text + "\nvar _ = runtime.Version\n"
}

// testsThatCall returns the names of the tests of a Go file that call one
// of the functions with the names given.
func testsThatCall(names []string, src []byte) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		return nil, err
	}
	var tests []string
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
			continue
		}
		calls := false
		ast.Inspect(fn, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				id, ok := call.Fun.(*ast.Ident)
				calls = calls || ok && slices.Contains(names, id.Name)
			}
			return true
		})
		if calls {
			tests = append(tests, fn.Name.Name)
		}
	}
	return tests, nil
}
