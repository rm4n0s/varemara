package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

const (
	growsData  = "testdata/grows/"
	denseData  = "../../internal/routes/testdata/dense"
	tangleData = "../../internal/routes/testdata/tangle"
)

// TestGrows draws what grows below functions of the test programs, and compares each drawing, and each list of routes, with its golden file.
// covers: VR-1440 VR-1441 VR-1442 VR-1443 VR-1444 VR-1445 VR-1446 VR-1447 VR-1452 VR-1453 VR-1456
func TestGrows(t *testing.T) {
	tests := []struct {
		golden string // under testdata/grows, without ".txt"
		args   []string
		keep   []string // when set, the golden file has these branches below the function only
	}{
		// The game of step 10.9: the frame function, with a behaviour
		// tree that one recursive function names with branch, and a
		// door that opens below the function that kept the place.
		{"game-step", []string{exampleData + "outcomes", "World.Step"}, nil},
		{"game-step-routes", []string{"-routes", exampleData + "outcomes", "World.Step"}, nil},
		{"game-hurt", []string{exampleData + "outcomes", "Orc.hurt"}, nil},
		{"game-hurt-routes", []string{"-routes", exampleData + "outcomes", "Orc.hurt"}, nil},
		// The function that plays the game twice: by any call, not only
		// below the function that sets the tree. It also reads and writes
		// the recording, and the library grows there (SPEC §17.5): the
		// drawing has some thousand lines more, most of them below the
		// Read of any reader of the library that destiny.Load may be
		// given. The golden file has the two branches of the game: the
		// second one plays with the function that the first one drew, so
		// it has it as "(drawn above)".
		{"game-main", []string{exampleData + "outcomes", "main"}, []string{"World.Step", "replay"}},
		// A function below which nothing grows is its name alone, and
		// has no route.
		{"game-pad", []string{exampleData + "outcomes", "pad"}, nil},
		{"game-pad-routes", []string{"-routes", exampleData + "outcomes", "pad"}, nil},
		// One function below another.
		{"outcomes-step", []string{runData + "10.1-outcomes", "World.Step"}, nil},
		{"outcomes-step-routes", []string{"-routes", runData + "10.1-outcomes", "World.Step"}, nil},
		// A generic function with a function literal, the function
		// literals of two threads, and what a resume block calls, which
		// stands below the function that kept the place.
		{"roots-each", []string{runData + "10.1-roots", "Each"}, nil},
		{"roots-workers", []string{runData + "10.1-roots", "Game.workers"}, nil},
		{"roots-workers-routes", []string{"-routes", runData + "10.1-roots", "Game.workers"}, nil},
		{"roots-physics", []string{runData + "10.1-roots", "Game.physics"}, nil},
		// Names that branch gives: constants, and one that is not.
		{"branch-guard", []string{runData + "10.2-branch", "Guard.update"}, nil},
		{"branch-guard-routes", []string{"-routes", runData + "10.2-branch", "Guard.update"}, nil},
		{"branch-think", []string{runData + "10.2-branch", "Brain.think"}, nil},
		{"branch-think-routes", []string{"-routes", runData + "10.2-branch", "Brain.think"}, nil},
		// A thread: the function literal that it runs stands below the
		// function that started it, and the package thread is no step.
		{"threads-main", []string{runData + "10.3-threads", "main"}, nil},
		{"threads-main-routes", []string{"-routes", runData + "10.3-threads", "main"}, nil},
		// Two packages, each with a tag Opened.
		{"never-main", []string{runData + "10.6-never", "main"}, nil},
		{"never-main-routes", []string{"-routes", runData + "10.6-never", "main"}, nil},
		// A program without an outcome.
		{"reader-copy", []string{runData + "7.8-reader", "Copy"}, nil},
		// A dense graph: each of 16 layers has two functions that call both
		// of the next layer. Each function is drawn once.
		{"dense-step", []string{denseData, "World.Step"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.golden, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"grows"}, tt.args...), &stdout, &stderr)
			if code != exitOK || stderr.Len() != 0 {
				t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
			}
			file := filepath.Join(growsData, tt.golden+".txt")
			got := stdout.String()
			if tt.keep != nil {
				// What the library grows below the function is there too.
				if !strings.Contains(got, "── WriteFile\n") || !strings.Contains(got, "── [Written]\n") {
					t.Errorf("no outcome of the library in the drawing")
				}
				got = keepBranches(got, tt.keep)
			}
			if *update {
				if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("output:\n%swant:\n%s", got, want)
			}
		})
	}
}

// keepBranches returns the drawing with those branches below its first
// line only whose names are given, drawn as if there were no others.
func keepBranches(drawing string, names []string) string {
	lines := strings.SplitAfter(drawing, "\n")
	var kept [][]string
	keeping := false
	for _, line := range lines[1:] {
		name, head := strings.CutPrefix(line, "├── ")
		if !head {
			name, head = strings.CutPrefix(line, "└── ")
		}
		if head {
			keeping = slices.Contains(names, strings.TrimSuffix(name, "\n"))
			if keeping {
				kept = append(kept, []string{name})
			}
			continue
		}
		// A line below a branch: four columns of the drawing, and then
		// what the line says.
		if keeping && line != "" {
			runes := []rune(line)
			kept[len(kept)-1] = append(kept[len(kept)-1], string(runes[4:]))
		}
	}
	var out strings.Builder
	out.WriteString(lines[0])
	for i, branch := range kept {
		head, indent := "├── ", "│   "
		if i == len(kept)-1 {
			head, indent = "└── ", "    "
		}
		out.WriteString(head + branch[0])
		for _, line := range branch[1:] {
			out.WriteString(indent + line)
		}
	}
	return out.String()
}

// TestGrowsBackend gives the command each backend: the output is the one
// without the flag.
func TestGrowsBackend(t *testing.T) {
	for _, routes := range [][]string{nil, {"-routes"}} {
		var want string
		for _, backend := range []string{"", build.BackendC, build.BackendNative} {
			args := append([]string{"grows"}, routes...)
			if backend != "" {
				args = append(args, "-backend", backend)
			}
			var stdout, stderr bytes.Buffer
			code := run(append(args, exampleData+"outcomes", "World.Step"), &stdout, &stderr)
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

// TestGrowsCurrentDirectory names no directory: the program is the one
// of the current directory.
func TestGrowsCurrentDirectory(t *testing.T) {
	t.Chdir(runData + "10.1-outcomes")
	var stdout, stderr bytes.Buffer
	code := run([]string{"grows", "-routes", "Orc.think"}, &stdout, &stderr)
	want := "Orc.think->Orc.hurt.Damaged\nOrc.think->Orc.hurt->Orc.die.Died\n"
	if code != exitOK || stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

// TestGrowsDiagnostics gives the command a program with a mistake: the mistake is printed as a build prints it, and nothing is drawn.
// covers: VR-2495
func TestGrowsDiagnostics(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"grows", errorData + "7.7-routes.vare", "f4"}, &stdout, &stderr)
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

// TestGrowsErrors checks the errors of the compiler that grows can end with, by their routes.
// covers: VR-1361 VR-1458
func TestGrowsErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		stdout    failable
		stderr    failable
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"no function is named", []string{"grows"}, ok, ok, tagGrowsUsage, "dispatch->cmdGrows.GrowsUsage", map[string]any{"command": "grows"}},
		{"three arguments", []string{"grows", "a", "b", "c"}, ok, ok, tagGrowsUsage, "dispatch->cmdGrows.GrowsUsage", nil},
		{"a flag that does not exist", []string{"grows", "-tree", "F"}, ok, ok, tagGrowsUsage, "dispatch->cmdGrows.GrowsUsage", map[string]any{"command": "grows"}},
		{"no such backend", []string{"grows", "-backend", "llvm", exampleData + "outcomes", "World.Step"}, ok, ok, tagGrowsUsage, "dispatch->cmdGrows.GrowsUsage", map[string]any{"command": "grows", "backend": "llvm"}},
		{"no such directory", []string{"grows", filepath.Join(t.TempDir(), "none"), "F"}, ok, ok, build.TagModuleNotFound, "dispatch->cmdGrows->Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound", nil},
		{"no such function", []string{"grows", exampleData + "outcomes", "World.Draw"}, ok, ok, tagGrowsNoFunction, "dispatch->cmdGrows.GrowsNoFunction", map[string]any{"function": "World.Draw"}},
		{"no such package", []string{"grows", exampleData + "outcomes", "disk.pad"}, ok, ok, tagGrowsNoFunction, "dispatch->cmdGrows.GrowsNoFunction", map[string]any{"function": "disk.pad"}},
		{"a function of a package that is no step", []string{"grows", exampleData + "outcomes", "Tree.Tick"}, ok, ok, tagGrowsNoFunction, "dispatch->cmdGrows.GrowsNoFunction", nil},
		{"two packages have the function", []string{"grows", cantData + "several", "Open"}, ok, ok, tagGrowsSeveral, "dispatch->cmdGrows.GrowsSeveral", map[string]any{"function": "Open", "functions": "a.Open, b.Open"}},
		{"more routes than the limit", []string{"grows", "-routes", "-limit", "100", denseData, "World.Step"}, ok, ok, tagGrowsTooManyRoutes, "dispatch->cmdGrows.GrowsTooManyRoutes", map[string]any{"function": "World.Step", "limit": 100}},
		{"a limit of none", []string{"grows", "-routes", "-limit", "0", denseData, "World.Step"}, ok, ok, tagGrowsUsage, "dispatch->cmdGrows.GrowsUsage", map[string]any{"command": "grows", "limit": 0}},
		{"a search that is longer than its limit allows", []string{"grows", "-routes", "-limit", "10", tangleData, "World.Run"}, ok, ok, tagGrowsSearchTooLong, "dispatch->cmdGrows.GrowsSearchTooLong", map[string]any{"function": "World.Run", "limit": 10}},
		{"the tree cannot be written", []string{"grows", exampleData + "outcomes", "World.Step"}, fails, ok, tagOutputWriteFailed, "dispatch->cmdGrows.OutputWriteFailed", nil},
		{"the diagnostics cannot be written", []string{"grows", errorData + "7.7-routes.vare", "f4"}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdGrows->Diagnostics.Print.DiagnosticsWriteFailed", nil},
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

// TestGrowsRoutesLimit checks the limit of "grows -routes": the dense
// program has 131070 routes, which a limit of that many prints, and one less does not print at all.
// covers: VR-1361 VR-1457 VR-3108
func TestGrowsRoutesLimit(t *testing.T) {
	const routes = 1<<17 - 2
	var stdout, stderr bytes.Buffer
	code := run([]string{"grows", "-routes", "-limit", strconv.Itoa(routes), denseData, "World.Step"}, &stdout, &stderr)
	if code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != routes {
		t.Errorf("%d routes, want %d", len(lines), routes)
	}
	if lines[0] != "World.Step->f0a.Out0a" {
		t.Errorf("the first route is %s, want World.Step->f0a.Out0a", lines[0])
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"grows", "-routes", "-limit", strconv.Itoa(routes - 1), denseData, "World.Step"}, &stdout, &stderr)
	if code != exitError || stdout.Len() != 0 {
		t.Errorf("one route over the limit: exit code %d, %d bytes printed, want exit code %d and nothing printed", code, stdout.Len(), exitError)
	}
}

// TestGrowsHugeLimit: a limit that no number can multiply is a limit: the
// routes of a function that has four are the four, and not an error.
func TestGrowsHugeLimit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"grows", "-routes", "-limit", strconv.Itoa(math.MaxInt), exampleData + "outcomes", "Orc.hurt"}, &stdout, &stderr)
	if code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	want, err := os.ReadFile(filepath.Join(growsData, "game-hurt-routes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != string(want) {
		t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
	}
}
