package e2e

import (
	"bytes"
	"encoding/json"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// coverageExamples are the two examples of route coverage (step 62.5). Each has a test file
// main_test.vare whose tests execute one route of fn and do not assert it, and the same file with
// the assertion, main_test.vare.after, which its README shows; before and after are the counts of
// the routes of that kind of fn: possible, executed, asserted.
var coverageExamples = []struct {
	name       string
	fn         string
	kind       string // the kind of the routes that the example is about
	row        string // that row of the text
	before     [3]int
	after      [3]int
	unasserted string   // the one route of fn that is executed and not asserted before the change
	secrets    []string // names of the example that its recording must not have
}{
	{"coverage-errors", "Parse", "error-route", "Error routes", [3]int{3, 3, 2}, [3]int{3, 3, 3}, "Parse->parseLine->parseValue.BadNumber", []string{"BadNumber", "TestBadNumberInALine"}},
	{"coverage-events", "Process", "outcome-route", "Outcome routes", [3]int{5, 5, 4}, [3]int{5, 5, 5}, "Process->release.Released", []string{"Handled", "TestWorkersHandleEveryJob"}},
}

// coverageDoc is the part of the JSON report (schema 1, docs/ROUTE_COVERAGE.md) that the test reads.
type coverageDoc struct {
	SchemaVersion int `json:"schemaVersion"`
	Build         struct {
		Backend *string `json:"backend"`
	} `json:"build"`
	Status struct {
		Complete bool   `json:"complete"`
		Tests    string `json:"tests"`
	} `json:"status"`
	Items []struct {
		Kind  string `json:"kind"`
		Owner struct {
			Name string `json:"name"`
		} `json:"owner"`
		Display  string `json:"display"`
		Executed bool   `json:"executed"`
		Asserted bool   `json:"asserted"`
	} `json:"items"`
}

// TestCoverageExamples runs "varemara coverage" on a copy of each example of route coverage, in
// a directory outside the checkout and with a cache of its own, which starts empty: the tool is
// built from the copy of the module tools that the compiler carries. It runs it with the native
// backend and with C, before and after the change of the test file that the README of the example
// shows, and asks for the text, the JSON and the page at once, with a recording of the tool:
// the counts of the function are those of the example in each format and with each backend, the
// one route goes from executed to asserted, the two backends give the same report but for the
// backend, and the recording, read back by "varemara destiny", has the outcomes of the tool, an
// Analysed for the package and a Written for each report, and none of the names of the example.
func TestCoverageExamples(t *testing.T) {
	if len(testutil.Variants(t)) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed for -backend c")
	}
	compiler := testutil.BuildCompiler(t)
	cache := t.TempDir()
	for _, ex := range coverageExamples {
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
				var texts, docs [2]string
				for i, backend := range []string{"native", "c"} {
					out := t.TempDir()
					report, page, recording := filepath.Join(out, "r.json"), filepath.Join(out, "r.html"), filepath.Join(out, "r.destiny")
					cmd := exec.Command(compiler, "coverage", "-backend", backend, "-func", ex.fn, "-json", report, "-html", page, ".")
					cmd.Dir = dir
					cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+cache, "VAREMARA_RECORD="+recording)
					var stdout, stderr bytes.Buffer
					cmd.Stdout, cmd.Stderr = &stdout, &stderr
					if err := cmd.Run(); err != nil {
						t.Fatalf("%s, %s: %v\n%s%s", stage, backend, err, stdout.String(), stderr.String())
					}
					texts[i] = stdout.String()
					name := stage + ", " + backend
					checkCoverageText(t, name, texts[i], ex.row, want)
					data, err := os.ReadFile(report)
					if err != nil {
						t.Fatal(err)
					}
					checkCoverageJSON(t, name, data, backend, ex.fn, ex.kind, ex.unasserted, want)
					docs[i] = strings.Replace(string(data), `"backend": "`+backend+`"`, `"backend": "*"`, 1)
					checkCoveragePage(t, name, page, ex.kind, ex.unasserted, stage == "before")
					checkCoverageRecording(t, name, compiler, cache, recording, ex.secrets)
				}
				if texts[0] != texts[1] {
					t.Errorf("%s: the text of the native backend\n%s\nand of C\n%s", stage, texts[0], texts[1])
				}
				if docs[0] != docs[1] {
					t.Errorf("%s: the JSON of the two backends differs beyond the backend", stage)
				}
			}
		})
	}
}

// checkCoverageText checks the row of the function, the second with that name: the first is of
// the selection.
func checkCoverageText(t *testing.T, name, text, row string, want [3]int) {
	t.Helper()
	re := regexp.MustCompile(`(?m)^` + row + ` +(\d+) +(\d+) +\S+ +(\d+) `)
	rows := re.FindAllStringSubmatch(text, -1)
	if len(rows) != 2 {
		t.Fatalf("%s: %d rows %q in the text:\n%s", name, len(rows), row, text)
	}
	for i := range 3 {
		if n, _ := strconv.Atoi(rows[1][i+1]); n != want[i] {
			t.Errorf("%s: the row %q of the function is %q, want %v", name, row, rows[1][0], want)
			break
		}
	}
}

// checkCoverageJSON checks the counts of the items of fn of the kind, and the status of the one
// route that the change asserts.
func checkCoverageJSON(t *testing.T, name string, data []byte, backend, fn, kind, unasserted string, want [3]int) {
	t.Helper()
	var doc coverageDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if doc.SchemaVersion != 1 || doc.Build.Backend == nil || *doc.Build.Backend != backend || !doc.Status.Complete || doc.Status.Tests != "passed" {
		t.Errorf("%s: schema %d, backend %v, complete %v, tests %q", name, doc.SchemaVersion, doc.Build.Backend, doc.Status.Complete, doc.Status.Tests)
	}
	var got [3]int
	found := false
	for _, it := range doc.Items {
		if it.Kind != kind || it.Owner.Name != fn {
			continue
		}
		got[0]++
		if it.Executed {
			got[1]++
		}
		if it.Asserted {
			got[2]++
		}
		if it.Display == unasserted {
			found = true
			if !it.Executed || it.Asserted != (want[2] == want[0]) {
				t.Errorf("%s: %s executed %v, asserted %v", name, unasserted, it.Executed, it.Asserted)
			}
		}
	}
	if got != want || !found {
		t.Errorf("%s: the items of %s are %v, want %v; %s found: %v", name, fn, got, want, unasserted, found)
	}
}

// checkCoveragePage checks that the page has the item of the route, escaped, with its status and kind.
func checkCoveragePage(t *testing.T, name, page, kind, route string, unasserted bool) {
	t.Helper()
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	status := "asserted"
	if unasserted {
		status = "executed, unasserted"
	}
	summary := `<span class="status">` + status + `</span> <span class="kind">` + kind + `</span> <code>` + html.EscapeString(route) + `</code>`
	if !bytes.Contains(data, []byte(summary)) {
		t.Errorf("%s: the page has no %s", name, summary)
	}
}

// checkCoverageRecording reads the recording of the tool with "varemara destiny -counts" and
// checks its outcomes.
func checkCoverageRecording(t *testing.T, name, compiler, cache, recording string, secrets []string) {
	t.Helper()
	cmd := exec.Command(compiler, "destiny", "-counts", recording)
	cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+cache)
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
	dump := exec.Command(compiler, "destiny", recording)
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
