package e2e

import (
	"bytes"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// routesExamples are the two examples of "varemara routes" (step 62.5). Each has a test file
// main_test.vare whose tests run one route of fn and do not check it, and the same file with the
// check, main_test.vare.after, which its README shows; before and after are the counts of the routes
// of that kind that start at fn: checked, ran and not run.
var routesExamples = []struct {
	name      string
	fn        string
	kind      string // the kind of the routes that the example is about
	before    [3]int
	after     [3]int
	unchecked string   // the one route of fn that ran and is not checked before the change
	secrets   []string // names of the example that its recording must not have
}{
	{"routes-errors", "Parse", "error", [3]int{2, 1, 0}, [3]int{3, 0, 0}, "Parse->parseLine->parseValue.BadNumber", []string{"BadNumber", "TestBadNumberInALine"}},
	{"routes-events", "Process", "outcome", [3]int{4, 1, 0}, [3]int{5, 0, 0}, "Process->release.Released", []string{"Handled", "TestWorkersHandleEveryJob"}},
}

// A routesPlace is a place of the JSON report.
type routesPlace struct {
	File    *string `json:"file"`
	Package string  `json:"package"`
	Name    string  `json:"name"`
	Line    int     `json:"line"`
	Column  int     `json:"column"`
}

// A routesRoute is a route of the JSON report.
type routesRoute struct {
	Key      string        `json:"key"`
	Route    string        `json:"route"`
	Kind     string        `json:"kind"`
	Status   string        `json:"status"`
	Main     bool          `json:"main"`
	Function string        `json:"function"`
	Place    *routesPlace  `json:"place"`
	Calls    []routesPlace `json:"calls"`
}

// A routesCount is a count of the JSON report.
type routesCount struct {
	Checked int    `json:"checked"`
	Ran     int    `json:"ran"`
	NotRun  int    `json:"notRun"`
	Status  string `json:"status"`
}

// routes returns the number of the routes of the count.
func (c routesCount) routes() int { return c.Checked + c.Ran + c.NotRun }

// routesDoc is the part of the JSON report (schema 1, docs/ROUTES.md) that the tests read.
type routesDoc struct {
	SchemaVersion int `json:"schemaVersion"`
	Build         struct {
		Backend *string `json:"backend"`
	} `json:"build"`
	Status struct {
		Complete bool   `json:"complete"`
		Tests    string `json:"tests"`
	} `json:"status"`
	Summary struct {
		Errors   routesCount `json:"errors"`
		Outcomes routesCount `json:"outcomes"`
		Main     struct {
			Errors routesCount `json:"errors"`
		} `json:"main"`
	} `json:"summary"`
	Routes    []routesRoute `json:"routes"`
	OpenCalls []struct {
		Calls   string        `json:"calls"`
		Route   routesRoute   `json:"route"`
		Through []routesRoute `json:"through"`
	} `json:"openCalls"`
	Tags []struct {
		Kind   string `json:"kind"`
		Status string `json:"status"`
	} `json:"tags"`
	Limitations []struct {
		Reason  string `json:"reason"`
		Partial bool   `json:"partial"`
	} `json:"limitations"`
	Unmatched []struct {
		Reason string `json:"reason"`
	} `json:"unmatched"`
}

// routesLimit is how many seconds a command of the tests of "varemara routes" may
// take: it builds the tool, and the program of the tests of each package.
const routesLimit = 600

// routesCommand returns the command that runs the compiler with the arguments in
// dir, with a limit, and with the environment of testutil.CompilerEnv: its cache is
// not that of the user, and the report of a sanitizer ends the program of the tests
// on a Mac as on Linux.
func routesCommand(t *testing.T, compiler, dir string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := testutil.Timed(t, routesLimit, compiler, args...)
	cmd.Dir, cmd.Env = dir, testutil.CompilerEnv(compiler)
	return cmd
}

// TestRoutesExamples runs "varemara routes" on a copy of each example of route coverage, in
// a directory outside the checkout and with a cache of its own, which starts empty: the tool is
// built from the copy of the module tools that the compiler carries. It runs it with the native
// backend and with C, before and after the change of the test file that the README of the example
// shows, and asks for the text, the JSON and the page at once, with a recording of the tool:
// the counts of the function are those of the example in each format and with each backend, the
// one route goes from ran to checked, the two backends give the same report but for the
// backend, and the recording, read back by "varemara destiny", has the outcomes of the tool, an
// Analysed for the package and a Written for each report, and none of the names of the example.
func TestRoutesExamples(t *testing.T) {
	if len(testutil.Variants(t)) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed for -backend c")
	}
	testutil.NeedRuntime(t)
	backends := []string{"native", "c"}
	if !testutil.Native() {
		t.Log("the native backend writes no programs for this machine: the reports are checked through C, and compared with no other backend")
		backends = []string{"c"}
	}
	compiler := testutil.BuildCompiler(t)
	cache := t.TempDir()
	for _, ex := range routesExamples {
		t.Run(ex.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), ex.name)
			copyTree(t, filepath.Join(examplesDir, ex.name), dir)
			for _, stage := range []string{"before", "after"} {
				want := ex.before
				if stage == "after" {
					want = ex.after
					after, err := os.ReadFile(filepath.Join(dir, "main_test.vare.after"))
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, "main_test.vare"), after, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				texts, docs := make([]string, len(backends)), make([]string, len(backends))
				for i, backend := range backends {
					out := t.TempDir()
					report, page, recording := filepath.Join(out, "r.json"), filepath.Join(out, "r.html"), filepath.Join(out, "r.destiny")
					cmd := routesCommand(t, compiler, dir, "routes", "-backend", backend, "-func", ex.fn, "-json", report, "-html", page, ".")
					cmd.Env = append(cmd.Env, "XDG_CACHE_HOME="+cache, "VAREMARA_RECORD="+recording)
					var stdout, stderr bytes.Buffer
					cmd.Stdout, cmd.Stderr = &stdout, &stderr
					if err := cmd.Run(); err != nil {
						t.Fatalf("%s, %s: %v\n%s%s", stage, backend, err, stdout.String(), stderr.String())
					}
					texts[i] = stdout.String()
					name := stage + ", " + backend
					checkRoutesText(t, name, texts[i], ex.kind, ex.unchecked, stage == "before")
					data, err := os.ReadFile(report)
					if err != nil {
						t.Fatal(err)
					}
					checkRoutesJSON(t, name, data, dir, backend, ex.fn, ex.kind, ex.unchecked, want)
					docs[i] = strings.Replace(string(data), `"backend": "`+backend+`"`, `"backend": "*"`, 1)
					checkRoutesPage(t, name, page, ex.kind, ex.unchecked, stage == "before")
					checkRoutesRecording(t, name, compiler, cache, recording, ex.secrets)
				}
				last := len(backends) - 1
				if texts[0] != texts[last] {
					t.Errorf("%s: the text of the native backend\n%s\nand of C\n%s", stage, texts[0], texts[last])
				}
				if docs[0] != docs[last] {
					t.Errorf("%s: the JSON of the two backends differs beyond the backend", stage)
				}
			}
		})
	}
}

// routeText returns the route as the text and the page have it: an outcome has "=>" before its name.
func routeText(kind, route string) string {
	if kind == "outcome" {
		i := strings.LastIndex(route, ".")
		return route[:i] + "=>" + route[i+1:]
	}
	return route
}

// checkRoutesText checks the line of the one route that the change checks, with its place.
func checkRoutesText(t *testing.T, name, text, kind, route string, before bool) {
	t.Helper()
	status, note := "checked", ""
	if before {
		status, note = "ran", "not checked"
	}
	if kind == "outcome" {
		note = strings.TrimPrefix(note+", event", ", ")
	}
	re := regexp.MustCompile(`(?m)^  ` + status + ` +` + regexp.QuoteMeta(routeText(kind, route)) + ` +main\.vare:\d+:\d+` + ` *` + note + `$`)
	if !re.MatchString(text) {
		t.Errorf("%s: no line %s in the text:\n%s", name, re, text)
	}
}

// checkRoutesJSON checks the counts of the routes of the kind that start at fn, the status of the one
// route that the change checks, and the places of every route: a file that is named opens from dir, the
// directory of the call, and has the line; one that is not is of the library.
func checkRoutesJSON(t *testing.T, name string, data []byte, dir, backend, fn, kind, unchecked string, want [3]int) {
	t.Helper()
	var doc routesDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if doc.SchemaVersion != 1 || doc.Build.Backend == nil || *doc.Build.Backend != backend || !doc.Status.Complete || doc.Status.Tests != "passed" {
		t.Errorf("%s: schema %d, backend %v, complete %v, tests %q", name, doc.SchemaVersion, doc.Build.Backend, doc.Status.Complete, doc.Status.Tests)
	}
	var got [3]int
	found := false
	for _, x := range doc.Routes {
		if x.Place != nil {
			checkRoutesPlace(t, name, dir, *x.Place)
		}
		for _, c := range x.Calls {
			checkRoutesPlace(t, name, dir, c)
		}
		if x.Kind != kind || x.Function != fn || x.Main {
			continue
		}
		i := slices.Index([]string{"checked", "ran", "not run"}, x.Status)
		if i < 0 {
			t.Fatalf("%s: %s is %q", name, x.Route, x.Status)
		}
		got[i]++
		if x.Route == unchecked {
			found = true
			if (x.Status == "checked") != (want[1] == 0) {
				t.Errorf("%s: %s is %s", name, unchecked, x.Status)
			}
		}
	}
	if got != want || !found {
		t.Errorf("%s: the routes of %s are %v, want %v; %s found: %v", name, fn, got, want, unchecked, found)
	}
}

// checkRoutesPlace checks that the file of the place is there with that line, from dir, or that the
// place has no file and is of the package thread of the library.
func checkRoutesPlace(t *testing.T, name, dir string, p routesPlace) {
	t.Helper()
	if p.File == nil {
		if p.Package != "thread" {
			t.Errorf("%s: %s of %s has no file", name, p.Name, p.Package)
		}
		return
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(*p.File)))
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if lines := bytes.Count(data, []byte("\n")); p.Line < 1 || p.Line > lines || p.Column < 1 {
		t.Errorf("%s: %s has %d lines, and the place is %d:%d", name, *p.File, lines, p.Line, p.Column)
	}
}

// checkRoutesPage checks that the page has the route, escaped, with its status and kind.
func checkRoutesPage(t *testing.T, name, page, kind, route string, before bool) {
	t.Helper()
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	status := "checked"
	if before {
		status = "ran"
	}
	summary := `<span class="status">` + status + `</span> <span class="kind">` + kind + `</span> <code>` + html.EscapeString(routeText(kind, route)) + `</code>`
	if !bytes.Contains(data, []byte(summary)) {
		t.Errorf("%s: the page has no %s", name, summary)
	}
}

// checkRoutesRecording reads the recording of the tool with "varemara destiny -counts" and
// checks its outcomes.
func checkRoutesRecording(t *testing.T, name, compiler, cache, recording string, secrets []string) {
	t.Helper()
	cmd := routesCommand(t, compiler, "", "destiny", "-counts", recording)
	cmd.Env = append(cmd.Env, "XDG_CACHE_HOME="+cache)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: varemara destiny: %v\n%s", name, err, out)
	}
	counts := map[string]int{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 {
			n, _ := strconv.Atoi(f[0])
			counts[f[1]] += n
		}
	}
	if counts["main->run->analysed.Analysed"] != 1 || counts["main->run->written.Written"] != 2 {
		t.Errorf("%s: the recording has %d Analysed and %d Written, want 1 and 2:\n%s", name, counts["main->run->analysed.Analysed"], counts["main->run->written.Written"], out)
	}
	dump := routesCommand(t, compiler, "", "destiny", recording)
	dump.Env = cmd.Env
	text, err := dump.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: varemara destiny: %v\n%s", name, err, text)
	}
	for _, secret := range secrets {
		if bytes.Contains(text, []byte(secret)) {
			t.Errorf("%s: the recording has %q", name, secret)
		}
	}
}

// copyTree copies the files of the directory from to the new directory to.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// matrixDir is the module of the fixtures of step 63.4: small, dense (24 error routes from two
// functions), recursive (a function that calls itself, two that call each other, each run in a way
// that the inventory does not have) and threaded (an error and an outcome on a thread that is joined).
const matrixDir = "../../testdata/coverage/matrix"

// TestRoutesMatrix runs "varemara routes -json -" on every fixture of matrixDir with the native
// backend, gcc and clang, plain and sanitized, and under the thread sanitizer: the reports are the
// same but for the backend and the options of the build (the identities, the evidence of every route,
// the statuses, the counts, the limitations and the paths outside the inventory). The first native run
// has an empty cache and the second one the same, full: the bytes are the same. With -limit 5 the
// searches of the dense fixture overflow, the counts of the error routes are partial, and every variant
// still says the same. Where the native backend writes no programs, the first C compiler takes its place.
func TestRoutesMatrix(t *testing.T) {
	variants := routesVariants(t)
	testutil.NeedRuntime(t)
	first := testutil.Variant{Name: "native", Flags: []string{"-backend", "native"}, Native: true}
	if !testutil.Native() {
		first, variants = variants[0], variants[1:]
	}
	compiler := testutil.BuildCompiler(t)
	cache := t.TempDir()
	run := func(t *testing.T, args ...string) []byte {
		t.Helper()
		cmd := routesCommand(t, compiler, matrixDir, append(append([]string{"routes", "-json", "-"}, args...), "./...")...)
		cmd.Env = append(cmd.Env, "XDG_CACHE_HOME="+cache)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("routes %v: %v\n%s", args, err, stderr.String())
		}
		return stdout.Bytes()
	}
	cold := run(t, first.Flags...)
	if hot := run(t, first.Flags...); !bytes.Equal(cold, hot) {
		t.Errorf("the run with a full cache wrote other bytes")
	}
	want := normalizeReport(t, cold)
	checkMatrix(t, cold, false)
	limited := normalizeReport(t, run(t, append(slices.Clone(first.Flags), "-limit", "5")...))
	checkMatrix(t, []byte(limited), true)
	for _, v := range variants {
		t.Run(v.Name, func(t *testing.T) {
			if got := normalizeReport(t, run(t, v.Flags...)); got != want {
				t.Errorf("the report of %s differs from the one of %s:\n%s\n--- %s:\n%s", v.Name, first.Name, got, first.Name, want)
			}
			if got := normalizeReport(t, run(t, append(slices.Clone(v.Flags), "-limit", "5")...)); got != limited {
				t.Errorf("with -limit 5 the report of %s differs from the one of %s", v.Name, first.Name)
			}
		})
	}
}

// routesVariants returns the variants that the command takes the flags of, but the native one:
// gcc and clang, plain and sanitized, and the first that runs the thread sanitizer.
func routesVariants(t *testing.T) []testutil.Variant {
	var out []testutil.Variant
	for _, v := range testutil.Variants(t) {
		switch {
		case v.Name == "gcc", v.Name == "clang", v.Name == "gcc-sanitize", v.Name == "clang-sanitize", v.Threads:
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to compare the backends")
	}
	return out
}

// normalizeReport returns the JSON of a report without the backend and the options of its build,
// which differ by the variant and are all that may.
func normalizeReport(t *testing.T, data []byte) string {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	build, ok := doc["build"].(map[string]any)
	if !ok {
		t.Fatalf("no build in\n%s", data)
	}
	delete(build, "backend")
	delete(build, "options")
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// checkMatrix checks what the reports of the matrix have in every variant: every test passed, the
// evidence is whole, and the counts; with limited, the searches that overflowed.
func checkMatrix(t *testing.T, data []byte, limited bool) {
	t.Helper()
	var doc routesDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if !doc.Status.Complete || doc.Status.Tests != "passed" {
		t.Errorf("complete %v, tests %q", doc.Status.Complete, doc.Status.Tests)
	}
	routes := doc.Summary.Errors
	limits := 0
	for _, l := range doc.Limitations {
		if l.Reason == "limit" && l.Partial {
			limits++
		}
	}
	switch {
	case !limited && (routes.routes() != 29 || routes.Status != "complete" || limits != 0 || len(doc.Unmatched) != 2):
		t.Errorf("the error routes are %+v, %d limits, %d paths outside the inventory", routes, limits, len(doc.Unmatched))
	case limited && (routes.Status != "partial" || limits != 2):
		t.Errorf("with -limit 5 the error routes are %+v and %d searches stopped", routes, limits)
	}
}

// TestEvidenceAbsent: what a program built without -evidence has of the evidence (SPEC §28.3). An
// ordinary program has no symbol of it, natively; an ordinary program of tests has the bookkeeping of
// the runtime that testing calls for each test, which does nothing without a channel, and none of the
// probes (the writing of a fail, of the end of an error, of a check, the table of the places of the
// checks), natively and in the C that is written; with -evidence it has them.
func TestEvidenceAbsent(t *testing.T) {
	dir := filepath.Join(examplesDir, "routes-errors")
	keep := func(compiler string, args ...string) string {
		out := filepath.Join(t.TempDir(), "kept")
		cmd := testutil.CompilerCommand(t, compileLimit, compiler, append(append([]string{args[0], "-keep", out}, args[1:]...), dir)...)
		if args[0] == "build" {
			cmd.Args = append(cmd.Args[:len(cmd.Args)-1], "-o", filepath.Join(t.TempDir(), "program"), dir)
		}
		if msg, err := cmd.CombinedOutput(); err != nil && (testutil.Native() || !notStarted(msg)) {
			t.Fatalf("%v: %v\n%s", cmd.Args, err, msg)
		}
		var text []byte
		err := filepath.WalkDir(out, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || (!strings.HasSuffix(entry.Name(), ".c") && entry.Name() != "symbols.txt") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text = append(text, data...)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(text) == 0 {
			t.Fatalf("%v kept no symbols and no C", cmd.Args)
		}
		return string(text)
	}
	probes := []string{"runtime_evidenceFail", "runtime_evidenceExit", "runtime_evidenceBelow", "runtime_evidenceCheckError", "runtime_evidence_sites", "testing_SetEvidence"}
	linux := testutil.BuildLinuxCompiler(t) // what it writes is read, and need not run
	if s := keep(linux, "build", "-backend", "native"); strings.Contains(strings.ToLower(s), "evidence") {
		t.Errorf("an ordinary program has a symbol of the evidence")
	}
	for _, backend := range []string{"native", "c"} {
		compiler, flags := linux, []string{"-backend", backend}
		if backend == "c" {
			testutil.NeedCC(t)
			compiler = testutil.BuildCompiler(t)
			if !testutil.HasRuntime(t) {
				flags = append(flags, "-cc", noLinkCC(t, "")) // the C is read, and the program is not linked
			}
		}
		ordinary := keep(compiler, append([]string{"test"}, flags...)...)
		if !strings.Contains(ordinary, "runtime_EvidenceStart") {
			t.Errorf("%s: the program of the tests has no bookkeeping of the runtime: the check reads the wrong file", backend)
		}
		evidence := keep(compiler, append([]string{"test", "-evidence", filepath.Join(t.TempDir(), "tests.evidence")}, flags...)...)
		for _, p := range probes {
			if strings.Contains(ordinary, p) {
				t.Errorf("%s: an ordinary program of tests has %s", backend, p)
			}
			if !strings.Contains(evidence, p) {
				t.Errorf("%s: the program of the tests with evidence has no %s", backend, p)
			}
		}
	}
}

// TestRoutesDiagnostics: what the tests print is the same under "varemara routes" as under
// "varemara test": the failure of the ledger, of the lock and of a test, and the report of a leak,
// which the command passes on to its standard error output; and a profile is written with evidence as
// without it.
func TestRoutesDiagnostics(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	durations := regexp.MustCompile(`\([0-9.]+s\)`)
	for _, dir := range []string{"../../tools/routes/testdata/mod/untested", "../../tools/routes/testdata/mod/locked", "../../tools/routes/testdata/mod/failing", "../../testdata/coverage/diagnostics/leak"} {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			test := routesCommand(t, compiler, dir, "test", ".")
			plain, _ := test.CombinedOutput()
			cov := routesCommand(t, compiler, dir, "routes", ".")
			var stdout, stderr bytes.Buffer
			cov.Stdout, cov.Stderr = &stdout, &stderr
			if err := cov.Run(); err == nil || testutil.TimedOut(cov.ProcessState) || testutil.TimedOut(test.ProcessState) {
				t.Fatalf("routes passed, or a command was ended for its time:\n%s", stderr.String())
			}
			got := durations.ReplaceAllString(stderr.String(), "(*)")
			want := durations.ReplaceAllString(string(plain), "(*)")
			if got != want || len(want) == 0 {
				t.Errorf("under routes the tests print\n%s\n--- under varemara test:\n%s", got, want)
			}
		})
	}
	small := filepath.Join(matrixDir, "small")
	for _, with := range [][]string{nil, {"-evidence", filepath.Join(t.TempDir(), "tests.evidence")}} {
		profile := filepath.Join(t.TempDir(), "cpu.prof")
		cmd := routesCommand(t, compiler, "", append(append([]string{"test", "-cpuprofile", profile}, with...), small)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", cmd.Args, err, out)
		}
		if info, err := os.Stat(profile); err != nil || info.Size() == 0 {
			t.Errorf("%v wrote no profile: %v", cmd.Args, err)
		}
	}
}

// TestRoutesOfTheLibrary runs "varemara routes" on a package of the standard library, whose
// directory the loader gives as a path inside the library: the tool took it for a package without tests, ran none and reported that no route of it ran (step 63.5).
// covers: VR-2951
func TestRoutesOfTheLibrary(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	for _, c := range []struct{ name, dir, pattern string }{
		{"in its directory", filepath.Join(stdDir, "encoding", "hex"), "."},
		{"from the library", stdDir, "./encoding/hex"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cmd := routesCommand(t, compiler, c.dir, "routes", "-json", "-", c.pattern)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("routes: %v\n%s", err, stderr.String())
			}
			if !strings.Contains(stderr.String(), "ok  \tencoding/hex") {
				t.Errorf("the tests did not run:\n%s", stderr.String())
			}
			var doc routesDoc
			if err := json.Unmarshal(stdout.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
			ran := 0
			for _, tag := range doc.Tags {
				if tag.Kind == "error" && tag.Status != "not run" {
					ran++
				}
			}
			// The ledger asks for a test of each tag, so all of them ran.
			if ran == 0 {
				t.Errorf("no error tag of encoding/hex ran, of %d tags", len(doc.Tags))
			}
			// A package of the library that is measured in its own module has files that open.
			named := 0
			for _, x := range doc.Routes {
				if x.Place != nil && x.Place.Package == "encoding/hex" {
					named++
					checkRoutesPlace(t, c.name, c.dir, *x.Place)
				}
			}
			if named == 0 {
				t.Errorf("no route of encoding/hex has a place, of %d routes", len(doc.Routes))
			}
		})
	}
}

// TestRoutesOpenOfTheLibrary runs "varemara routes" on bufio, whose readers and writers are
// interfaces, saves the report and compares a second run with it: what the tests ran through the
// open calls is in the report, below an open route, and no count has it, so the saved report is read
// back and nothing changed (step 63.6). An open call is the end of a route of outcomes only when a test
// ran an outcome through it, and no count has that route (step 63.10).
func TestRoutesOpenOfTheLibrary(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join(stdDir, "bufio")
	report := filepath.Join(t.TempDir(), "report.json")
	for _, args := range [][]string{{"-json", report}, {"-baseline", report, "-fail-on-regression"}} {
		cmd := routesCommand(t, compiler, dir, append(append([]string{"routes"}, args...), ".")...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("routes %v: %v\n%s", args, err, out)
		}
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var doc routesDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	through, errs, outcomes := 0, 0, 0
	for _, x := range doc.Routes {
		switch {
		case x.Main:
		case x.Kind == "error":
			errs++
		default:
			outcomes++
		}
	}
	for _, o := range doc.OpenCalls {
		if o.Route.Kind == "error" {
			errs++
		} else if len(o.Through) == 0 {
			t.Errorf("%s is in the report, and no test ran an outcome through it", o.Route.Key)
		}
		for _, x := range o.Through {
			through++
			if o.Route.Status == "not run" || x.Status == "not run" {
				t.Errorf("%s is %s, below %s, which is %s", x.Key, x.Status, o.Route.Key, o.Route.Status)
			}
		}
	}
	if len(doc.OpenCalls) == 0 || through == 0 || doc.Summary.Errors.routes() != errs {
		t.Errorf("%d open routes, %d below them, %d error routes counted of %d", len(doc.OpenCalls), through, doc.Summary.Errors.routes(), errs)
	}
	if doc.Summary.Outcomes.routes() != outcomes {
		t.Errorf("%d outcome routes counted of %d", doc.Summary.Outcomes.routes(), outcomes)
	}
}

// TestRoutesManyRoutes: the reports are written and read one route at a time (SPEC §28.9, step 63.8). A
// generated package has 100,000 routes: a hundred functions, each over ten, each over ten with ten
// tags. The command, whose processes may have 600 MB of data each, writes the JSON, and then the JSON
// and the page while it compares with the first. The writer of step 62.3, which built the document
// whole, took 3 GB for the JSON alone. The two documents are the same but for the comparison.
func TestRoutesManyRoutes(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	mod, err := os.ReadFile("../../testdata/coverage/starts/vare.mod")
	if err != nil {
		t.Fatal(err)
	}
	var code, tests strings.Builder
	code.WriteString("package many\n")
	tests.WriteString("package many\n\nimport \"testing\"\n")
	for l := range 10 {
		fmt.Fprintf(&code, "\nfunc leaf%d(n int) cant Bad%d", l, 10*l)
		for tag := 10*l + 1; tag < 10*l+10; tag++ {
			fmt.Fprintf(&code, ", Bad%d", tag)
		}
		code.WriteString(" {\n\tswitch n {\n")
		for tag := range 10 {
			fmt.Fprintf(&code, "\tcase %d:\n\t\tfail Bad%d(\"bad\")\n", tag, 10*l+tag)
		}
		code.WriteString("\t}\n}\n")
	}
	for m := range 10 {
		fmt.Fprintf(&code, "\nfunc mid%d(n int) cant {\n", m)
		for l := range 10 {
			fmt.Fprintf(&code, "\ttry leaf%d(n-%d)\n", l, 10*l)
		}
		code.WriteString("}\n")
	}
	for e := range 100 {
		fmt.Fprintf(&code, "\nfunc Entry%d(n int) cant {\n", e)
		for m := range 10 {
			fmt.Fprintf(&code, "\ttry mid%d(n-%d)\n", m, 100*m)
		}
		code.WriteString("}\n")
		fmt.Fprintf(&tests, "\nfunc TestEntry%d(t *testing.T) {\n\terr := Entry%d(%d)\n\tdefer free(err)\n\tif err == nil {\n\t\tt.Error(\"no error\")\n\t}\n}\n", e, e, 10*e)
	}
	for name, text := range map[string]string{"vare.mod": string(mod), "many.vare": code.String(), "many_test.vare": tests.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	limit := "ulimit -d 614400 && "
	if runtime.GOOS == "darwin" {
		t.Log("macOS has no limit of the data of a process: the reports are compared, and the memory that they take is not checked")
		limit = ""
	}
	for _, args := range [][]string{{"-json", "first.json"}, {"-json", "second.json", "-html", "page.html", "-baseline", "first.json"}} {
		cmd := testutil.Timed(t, routesLimit, "sh", append([]string{"-c", limit + `exec "$@"`, "sh", compiler, "routes"}, append(args, "-missing", "-outcomes")...)...)
		cmd.Dir, cmd.Env = dir, testutil.CompilerEnv(compiler)
		out, err := cmd.CombinedOutput()
		// The tests pass and the ledger does not: no test asks for a tag.
		var exit *exec.ExitError
		if !stderrors.As(err, &exit) || exit.ExitCode() != 1 || !bytes.Contains(out, []byte("\n100000 routes: 0 checked, 100 ran but not checked, 99900 not run.\n")) {
			if len(out) > 4000 {
				out = out[len(out)-4000:]
			}
			t.Fatalf("routes %v: %v\n%s", args, err, out)
		}
	}
	const last = "\"comparison\": "
	var docs [2][]byte
	for i, name := range []string{"first.json", "second.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		docs[i] = data[:bytes.LastIndex(data, []byte(last))]
	}
	if !bytes.Equal(docs[0], docs[1]) {
		t.Errorf("the two reports differ before the comparison")
	}
	page, err := os.ReadFile(filepath.Join(dir, "page.html"))
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(page, []byte("<li id=\"route-")); n != 100000 {
		t.Errorf("the page has %d routes", n)
	}
}
