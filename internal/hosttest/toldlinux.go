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
	"slices"
	"strconv"
	"strings"
	"testing"
)

// hostName finds where a source asks which machine it runs on.
var hostName = regexp.MustCompile(`\bruntime\.(GOOS|GOARCH)\b`)

// ToldLinux runs tests of the package in the working directory again, in a copy
// of the packages in dirs that is told, by "go test -overlay", that it runs on
// linux/amd64: the native backend writes the programs for Linux on every machine
// (docs/IMPLEMENTATION.md, step 50.1), and before step 34.1 a program is for the
// machine of the compiler alone.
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
	var tests []string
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
			if dir == "." && strings.HasSuffix(name, "_test.go") {
				found, err := testsThatCall(markers, src)
				if err != nil {
					t.Fatal(err)
				}
				tests = append(tests, found...)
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
	if len(tests) == 0 {
		t.Fatalf("no test calls one of %v", markers)
	}
	list, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(work, "overlay.json")
	if err := os.WriteFile(overlay, list, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("timeout", "-k", "5", "600", "go", "test", "-overlay", overlay, "-count=1", "-timeout", "590s", "-v",
		"-run", "^("+strings.Join(tests, "|")+")$", ".")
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
