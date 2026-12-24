package std_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/std"
)

// TestUncovered looks at docs/qualification/uncovered.tsv, the places of the package
// runtime that no test reaches (scripts/coverage-runtime.sh, SPEC §22.8), without the
// measure that writes it: each line has its six fields and a reason, the lines are
// sorted, and the text of the source stands where the line says. A change of the runtime
// that moves a line fails here: "scripts/coverage-runtime.sh -keep DIR -write" writes
// the list again and keeps its reasons.
//
// covers: VR-2031
func TestUncovered(t *testing.T) {
	text, err := os.ReadFile("../docs/qualification/uncovered.tsv")
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string][]string{}
	lines := 0
	lastFile, lastLine := "", 0
	for i, line := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		at := "uncovered.tsv:" + strconv.Itoa(i+1)
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			t.Errorf("%s: %d fields, want 6", at, len(f))
			continue
		}
		lines++
		file, what, when, reason := f[0], f[3], f[4], f[5]
		n, err1 := strconv.Atoi(f[1])
		col, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil || n < 1 || col < 1 {
			t.Errorf("%s: the place %s:%s", at, f[1], f[2])
			continue
		}
		if file < lastFile || file == lastFile && n < lastLine {
			t.Errorf("%s: %s:%d stands behind %s:%d", at, file, n, lastFile, lastLine)
		}
		lastFile, lastLine = file, n
		if when != "never" && when != "sometimes" {
			t.Errorf("%s: %q is neither never nor sometimes", at, when)
		}
		if len(strings.Fields(reason)) < 4 {
			t.Errorf("%s: %q is no reason that a person can check", at, reason)
		}
		if sources[file] == nil {
			name, ok := strings.CutPrefix(file, "std/")
			data, err := std.FS.ReadFile(name)
			if !ok || err != nil {
				t.Errorf("%s: %s is no file of the library", at, file)
				continue
			}
			sources[file] = strings.Split(string(data), "\n")
		}
		if n > len(sources[file]) || col > len(sources[file][n-1]) {
			t.Errorf("%s: %s has no place %d:%d", at, file, n, col)
			continue
		}
		// "decision was never true: n <= 0", "2 statements never ran": the condition stands there,
		// or a statement starts.
		have := sources[file][n-1][col-1:]
		_, want, ok := strings.Cut(what, ": ")
		want = strings.TrimPrefix(want, "no case of ")
		want, _, _ = strings.Cut(want, "\n")
		if ok && !strings.HasPrefix(have, want) || strings.TrimSpace(have) != strings.TrimRight(have, " \t") {
			t.Errorf("%s: at %s:%d:%d stands %q, and the line says %q", at, file, n, col, have, what)
		}
	}
	if lines == 0 {
		t.Error("the list is empty")
	}
}
