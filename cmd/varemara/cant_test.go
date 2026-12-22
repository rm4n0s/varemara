package main

import (
	"bytes"
	"flag"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const (
	runData        = "../../testdata/run/"
	exampleData    = "../../examples/"
	errorData      = "../../testdata/errors/"
	cantData       = "testdata/cant/"
	denseCantData  = "../../internal/routes/testdata/densecant"
	tangleCantData = "../../internal/routes/testdata/tanglecant"
)

// TestCant draws what functions of the test programs can't do, and compares each drawing, and each list of routes, with its golden file.
// covers: VR-1417 VR-1420 VR-1423 VR-1426 VR-1431 VR-1432 VR-1433 VR-1434 VR-1436
func TestCant(t *testing.T) {
	tests := []struct {
		golden string // under testdata/cant, without ".txt"
		args   []string
	}{
		// A dense call graph: each of 16 layers has two functions that
		// pass on the errors of both of the next layer. Each function that
		// passes errors on is drawn once.
		{"dense-run", []string{denseCantData, "Run"}},
		// The challenge of the two libraries (SPEC §9.5).
		{"challenge-f4", []string{runData + "7.6-challenge", "f4"}},
		{"challenge-f4-routes", []string{"-routes", runData + "7.6-challenge", "f4"}},
		// Methods, and functions of other packages.
		{"routes-pay", []string{runData + "7.6-routes", "pay"}},
		{"routes-pay-routes", []string{"-routes", runData + "7.6-routes", "pay"}},
		// Two packages have an Open: the one of the package in the directory,
		// and the other by its package.
		{"routes-open", []string{runData + "7.6-routes", "Open"}},
		{"routes-ledger-open", []string{runData + "7.6-routes", "ledger.Open"}},
		// A call through an interface: every method behind it.
		{"reader-copy", []string{runData + "7.8-reader", "Copy"}},
		{"reader-copy-routes", []string{"-routes", runData + "7.8-reader", "Copy"}},
		{"packages-drain", []string{runData + "7.8-packages", "Drain"}},
		{"packages-drain-routes", []string{"-routes", runData + "7.8-packages", "Drain"}},
		// Recursion, an error that is looked at and passed on with "fail
		// err", one that is returned as a result, one that is handled, and
		// a call of a function value.
		{"recursive-walk", []string{runData + "7.9-recursive", "walk"}},
		{"recursive-walk-routes", []string{"-routes", runData + "7.9-recursive", "walk"}},
		{"recursive-visit", []string{runData + "7.9-recursive", "visit"}},
		{"recursive-looked", []string{runData + "7.9-recursive", "looked"}},
		{"recursive-returned", []string{runData + "7.9-recursive", "returned"}},
		{"recursive-returned-routes", []string{"-routes", runData + "7.9-recursive", "returned"}},
		{"recursive-handled", []string{runData + "7.9-recursive", "handled"}},
		{"recursive-handled-routes", []string{"-routes", runData + "7.9-recursive", "handled"}},
		{"recursive-each", []string{runData + "7.9-recursive", "each"}},
		{"recursive-sum", []string{runData + "7.9-recursive", "sum"}},
		{"recursive-sum-routes", []string{"-routes", runData + "7.9-recursive", "sum"}},
		// The service of SPEC §3.2.
		{"service-create", []string{runData + "7.10-service", "UserService.CreateUser"}},
		{"service-create-routes", []string{"-routes", runData + "7.10-service", "UserService.CreateUser"}},
		// What a resume block passes on stands under a line of its own,
		// and in no route of the function (SPEC §8.4).
		{"events-flush", []string{runData + "9.1-events", "World.Flush"}},
		{"events-flush-routes", []string{"-routes", runData + "9.1-events", "World.Flush"}},
		{"resume-ways", []string{runData + "9.1-resume", "ways"}},
		{"resume-ways-routes", []string{"-routes", runData + "9.1-resume", "ways"}},
		// A method that cannot fail stands behind a method that can
		// (SPEC §6): there is nothing below the interface for its type.
		{"nofail-fill", []string{runData + "53.3-nofail-method", "fill"}},
		{"nofail-fill-routes", []string{"-routes", runData + "53.3-nofail-method", "fill"}},
		// One generic body with both kinds of type argument.
		{"generic-put", []string{runData + "53.3-generic", "Writer.Put"}},
		{"generic-fresh", []string{runData + "53.3-generic", "fresh"}},
		// A method that an embedded field has: the step is the method of the
		// embedded type, called by the outer type, through an interface (the
		// small function of an Itab is no step), as a value, and behind a
		// struct that embeds an interface (SPEC §24.3).
		{"promoted-direct", []string{runData + "38.2-promoted-routes", "direct"}},
		{"promoted-deep", []string{runData + "38.2-promoted-routes", "deep"}},
		{"promoted-deep-routes", []string{"-routes", runData + "38.2-promoted-routes", "deep"}},
		{"promoted-peek", []string{runData + "38.2-promoted-routes", "peek"}},
		{"promoted-spend", []string{runData + "38.2-promoted-routes", "spend"}},
		{"promoted-spend-routes", []string{"-routes", runData + "38.2-promoted-routes", "spend"}},
		{"promoted-both", []string{runData + "38.2-promoted-routes", "useBoth"}},
		{"promoted-both-routes", []string{"-routes", runData + "38.2-promoted-routes", "useBoth"}},
		{"promoted-value", []string{runData + "38.2-promoted-routes", "value"}},
		// The same through a struct type without a name that embeds.
		{"anon-routes-anon", []string{runData + "38.2-anon-routes", "anon"}},
		{"anon-routes-field-routes", []string{"-routes", runData + "38.2-anon-routes", "field"}},
		// Two packages that are imported have an Open.
		{"several-both", []string{cantData + "several", "both"}},
		{"several-both-routes", []string{"-routes", cantData + "several", "both"}},
		{"several-a-open", []string{cantData + "several", "a.Open"}},
		{"several-b-open-routes", []string{"-routes", cantData + "several", "example.com/several/b.Open"}},
	}
	for _, tt := range tests {
		t.Run(tt.golden, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"cant"}, tt.args...), &stdout, &stderr)
			if code != exitOK || stderr.Len() != 0 {
				t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
			}
			file := filepath.Join(cantData, tt.golden+".txt")
			if *update {
				if err := os.WriteFile(file, stdout.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if stdout.String() != string(want) {
				t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestCantBackend gives the command each backend: the output is the one without the flag.
// covers: VR-1428
func TestCantBackend(t *testing.T) {
	for _, routes := range [][]string{nil, {"-routes"}} {
		var want string
		for _, backend := range []string{"", build.BackendC, build.BackendNative} {
			args := append([]string{"cant"}, routes...)
			if backend != "" {
				args = append(args, "-backend", backend)
			}
			var stdout, stderr bytes.Buffer
			code := run(append(args, runData+"7.8-reader", "Copy"), &stdout, &stderr)
			if code != exitOK || stdout.Len() == 0 || stderr.Len() != 0 {
				t.Fatalf("%q: exit code %d, stdout:\n%sstderr:\n%s", args, code, stdout.String(), stderr.String())
			}
			if backend == "" {
				want = stdout.String()
			} else if stdout.String() != want {
				t.Errorf("%q: output:\n%swant:\n%s", args, stdout.String(), want)
			}
		}
	}
}

// TestCantCurrentDirectory names no directory: the program is the one of
// the current directory.
func TestCantCurrentDirectory(t *testing.T) {
	t.Chdir(runData + "7.8-reader")
	var stdout, stderr bytes.Buffer
	code := run([]string{"cant", "-routes", "Copy"}, &stdout, &stderr)
	want := "Copy->File.Read.EOF\nCopy->File.Read.ReadFailed\nCopy->Buffer.Read.EOF\nCopy->Zeros.Read.Tired\n"
	if code != exitOK || stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

// TestCantDiagnostics gives the command a program with a mistake: the mistake is printed as a build prints it, and nothing is drawn.
// covers: VR-1419 VR-2495
func TestCantDiagnostics(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"cant", errorData + "7.7-routes.vare", "f4"}, &stdout, &stderr)
	if code != exitDiagnostics {
		t.Errorf("exit code = %d, want %d", code, exitDiagnostics)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want it empty", stdout.String())
	}
	if !bytes.Contains(stderr.Bytes(), []byte("7.7-routes.vare:72:20: route: f4 never calls f1\n")) {
		t.Errorf("stderr = %q, want the mistakes with their file", stderr.String())
	}
}

// TestCantErrors checks the errors of the compiler that cant can end
// with, by their routes.
func TestCantErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		stdout    failable
		stderr    failable
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"no function is named", []string{"cant"}, ok, ok, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"more routes than the limit", []string{"cant", "-routes", "-limit", "100", denseCantData, "Run"}, ok, ok, tagCantTooManyRoutes, "dispatch->cmdCant.CantTooManyRoutes", map[string]any{"function": "Run", "limit": 100}},
		{"a limit of none", []string{"cant", "-routes", "-limit", "0", denseCantData, "Run"}, ok, ok, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant", "limit": 0}},
		{"a search that is longer than its limit allows", []string{"cant", "-routes", "-limit", "10", tangleCantData, "World.Run"}, ok, ok, tagCantSearchTooLong, "dispatch->cmdCant.CantSearchTooLong", map[string]any{"function": "World.Run", "limit": 10}},
		{"three arguments", []string{"cant", "a", "b", "c"}, ok, ok, tagCantUsage, "dispatch->cmdCant.CantUsage", nil},
		{"a flag that does not exist", []string{"cant", "-tree", "F"}, ok, ok, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"no such backend", []string{"cant", "-backend", "llvm", runData + "7.8-reader", "Copy"}, ok, ok, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant", "backend": "llvm"}},
		{"no such directory", []string{"cant", filepath.Join(t.TempDir(), "none"), "F"}, ok, ok, build.TagModuleNotFound, "dispatch->cmdCant->loadCant->Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound", nil},
		{"no such function", []string{"cant", runData + "7.8-reader", "Paste"}, ok, ok, tagCantNoFunction, "dispatch->cmdCant->findCant.CantNoFunction", map[string]any{"function": "Paste"}},
		{"no such package", []string{"cant", runData + "7.8-reader", "disk.Copy"}, ok, ok, tagCantNoFunction, "dispatch->cmdCant->findCant.CantNoFunction", map[string]any{"function": "disk.Copy"}},
		{"a function of C is no step", []string{"cant", runData + "7.8-reader", "write"}, ok, ok, tagCantNoFunction, "dispatch->cmdCant->findCant.CantNoFunction", nil},
		{"two packages have the function", []string{"cant", cantData + "several", "Open"}, ok, ok, tagCantSeveral, "dispatch->cmdCant->findCant.CantSeveral", map[string]any{"function": "Open", "functions": "a.Open, b.Open"}},
		{"the tree cannot be written", []string{"cant", runData + "7.8-reader", "Copy"}, fails, ok, tagOutputWriteFailed, "dispatch->cmdCant.OutputWriteFailed", nil},
		{"the diagnostics cannot be written", []string{"cant", errorData + "7.7-routes.vare", "f4"}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdCant->loadCant->Diagnostics.Print.DiagnosticsWriteFailed", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := dispatch(tt.args, tt.stdout.writer(), tt.stderr.writer())
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, isApp := errors.FromError(err)
			if !isApp {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			for k, v := range tt.wantMeta {
				if appErr.Metadata[k] != v {
					t.Errorf("metadata[%q] = %v, want %v", k, appErr.Metadata[k], v)
				}
			}
		})
	}
}

// TestCantRoutesLimit checks the limit of "cant -routes": the dense
// program has 131070 routes, which a limit of that many prints, and one less does not print at all.
// covers: VR-1437 VR-1457 VR-3108
func TestCantRoutesLimit(t *testing.T) {
	const routes = 1<<17 - 2
	var stdout, stderr bytes.Buffer
	code := run([]string{"cant", "-routes", "-limit", strconv.Itoa(routes), denseCantData, "Run"}, &stdout, &stderr)
	if code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != routes {
		t.Errorf("%d routes, want %d", len(lines), routes)
	}
	if lines[0] != "Run->f0a.T0a" {
		t.Errorf("the first route is %s, want Run->f0a.T0a", lines[0])
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"cant", "-routes", "-limit", strconv.Itoa(routes - 1), denseCantData, "Run"}, &stdout, &stderr)
	if code != exitError || stdout.Len() != 0 {
		t.Errorf("one route over the limit: exit code %d, %d bytes printed, want exit code %d and nothing printed", code, stdout.Len(), exitError)
	}
}

// TestCantHugeLimit: a limit that no number can multiply is a limit, and
// the routes of a function that has few are those few.
func TestCantHugeLimit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"cant", "-routes", "-limit", strconv.Itoa(math.MaxInt), runData + "7.6-challenge", "f4"}, &stdout, &stderr)
	if code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	want, err := os.ReadFile(filepath.Join(cantData, "challenge-f4-routes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != string(want) {
		t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
	}
}
