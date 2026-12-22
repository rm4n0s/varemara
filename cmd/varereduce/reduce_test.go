package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// program has something of each kind that the reducer takes out.
const program = `// A program.
package main

import (
	"math"
	"strings"
)

type point struct{ x, y int }

var total int

// add adds.
func add(a, b int) int { return a + b }

func name(p point) string cant Left, Far {
	if p.x < 0 {
		fail Left("left", x: p.x)
	}
	if p.x > 1000 {
		fail Far("far", x: p.x)
	}
	return strings.Repeat("x", p.x, context.temp)
}

func main() {
	p := point{x: 3, y: add(4, 5)}
	println(math.Sqrt(16) > 3)
	for i := range 3 {
		if i%2 == 0 && p.y > 0 {
			total += add(i, p.y) * 77
		} else {
			total--
		}
	}
	switch {
	case total > 5:
		s, err := name(p)
		if err != nil {
			println(string(err.Route()))
		}
		println(s)
	default:
		println("small")
	}
	println(total)
}
`

// TestReduce makes programs small with commands that look for a text: what is
// left has it, is a valid program, and has nothing that can go.
// covers: VR-3166
func TestReduce(t *testing.T) {
	for _, tt := range []struct {
		name string
		keep string
		want string
	}{
		{"a number", `grep -q 77`, "package main\n\nvar total int\n\nfunc main() {\n\ttotal += 77\n}\n"},
		{"a call", `grep -q 'math.Sqrt('`, "package main\n\nimport (\n\t\"math\"\n)\n\nfunc main() {\n\tmath.Sqrt(16)\n}\n"},
		{"a function and a call of it", `sh -c 'grep -q "^func add" "$0" && grep -q "[^c] add(" "$0"'`, "package main\n\nfunc add(a, b int) int { return 0 }\n\nfunc main() {\n\t_ = add(4, 5)\n}\n"},
		{"a tag", `grep -q 'fail Far('`, "package main\n\ntype point int\n\nfunc name(p point) string cant Far {\n\tfail Far(\"\", x: 0)\n}\n"},
		{"everything", `sh -c 'cmp -s "$0" ` + "FILE" + `'`, program},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "program.vare")
			if err := os.WriteFile(file, []byte(program), 0o644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := run([]string{"-keep", strings.ReplaceAll(tt.keep, "FILE", file), file}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d: %s", code, stderr.String())
			}
			if stdout.String() != tt.want {
				t.Errorf("the program that is left:\n%s\nwant\n%s", stdout.String(), tt.want)
			}
		})
	}
}

// TestReduceErrors checks what varereduce cannot do, with the route and the exit
// code of each.
func TestReduceErrors(t *testing.T) {
	dir := t.TempDir()
	file := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := file("good.vare", program)
	for _, tt := range []struct {
		name, file, keep string
		code             int
		route            string
	}{
		{"a command that never says yes", good, "false", 1, "reduceFile->reducer.reduce." + tagNotKept},
		{"a command that is not there", good, "/no/such/command", 2, "reduceFile->reducer.reduce->reduceFile.func2->ask." + tagCommandFailed},
		{"a program that does not compile", file("bad.vare", "package main\n\nfunc main() { x }\n"), "true", 2, "reduceFile->reducer.reduce." + tagNotValid},
		{"a program that cannot be parsed", file("worse.vare", "package main\n\nfunc main( {\n"), "true", 2, "reduceFile->reducer.reduce." + tagNotValid},
		{"no file", filepath.Join(dir, "none.vare"), "true", 2, "reduceFile." + tagReadFailed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := reduceFile(tt.file, tt.keep)
			e, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !e.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", e.Route())
			}
			var stdout, stderr bytes.Buffer
			if code := run([]string{"-keep", tt.keep, tt.file}, &stdout, &stderr); code != tt.code || stdout.Len() > 0 || stderr.Len() == 0 {
				t.Errorf("exit code %d, want %d; it prints %q and %q", code, tt.code, stdout.String(), stderr.String())
			}
		})
	}
	t.Run("a directory that cannot be written", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(dir, "none"))
		_, _, err := reduceFile(good, "true")
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("reduceFile."+tagTempFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a file that cannot be written", func(t *testing.T) {
		r := &reducer{file: filepath.Join(dir, "none", "main.vare")}
		if e, ok := errors.FromError(r.reduce(program)); !ok || !e.HasRoute("reducer.reduce->reducer.load->reducer.write."+tagWriteFailed) {
			t.Errorf("unexpected error: %v", e)
		}
	})
	t.Run("wrong arguments", func(t *testing.T) {
		for _, args := range [][]string{{}, {good}, {"-keep", "true"}, {"-keep", "true", good, good}, {"-x"}} {
			if code := run(args, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 {
				t.Errorf("%q: exit code %d", args, code)
			}
		}
	})
}
