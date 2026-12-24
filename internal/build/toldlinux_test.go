package build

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

// hostName finds where a source of this package asks which machine it runs on.
var hostName = regexp.MustCompile(`\bruntime\.(GOOS|GOARCH)\b`)

// TestToldLinux runs the tests that nativeOnly skips on this machine, in a copy
// of the package that is told, by "go test -overlay", that it runs on
// linux/amd64: the native backend writes the programs for Linux on every machine
// (docs/IMPLEMENTATION.md, step 50.1), and before step 34.1 a program is for the
// machine of the compiler alone. The programs are built and read here; the tests
// skip what runs one (hosttest.LinuxAMD64 asks the machine itself).
func TestToldLinux(t *testing.T) {
	if runtime.GOOS+"/"+runtime.GOARCH == nativeTarget {
		t.Skip("this machine is " + nativeTarget + ": no test was skipped")
	}
	t.Parallel()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	dir, replace, tests := t.TempDir(), map[string]string{}, []string{}
	for _, name := range names {
		if name == "toldlinux_test.go" {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		tests = append(tests, nativeTests(t, name, src)...)
		text := hostName.ReplaceAllStringFunc(string(src), func(s string) string {
			if s == "runtime.GOOS" {
				return strconv.Quote("linux")
			}
			return strconv.Quote("amd64")
		})
		if text == string(src) {
			continue
		}
		abs, err := filepath.Abs(name)
		if err != nil {
			t.Fatal(err)
		}
		// The import of runtime stays in use.
		replace[abs] = write(t, dir, name, text+"\nvar _ = runtime.Version\n")
	}
	if len(tests) == 0 {
		t.Fatal("no test calls nativeOnly")
	}
	list, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	overlay := write(t, dir, "overlay.json", string(list))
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

// nativeTests returns the names of the tests in the file that call nativeOnly.
func nativeTests(t *testing.T, name string, src []byte) []string {
	t.Helper()
	if !strings.HasSuffix(name, "_test.go") {
		return nil
	}
	file, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var tests []string
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fn.Name.Name, "Test") {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "nativeOnly" && !slices.Contains(tests, fn.Name.Name) {
					tests = append(tests, fn.Name.Name)
				}
			}
			return true
		})
	}
	return tests
}
