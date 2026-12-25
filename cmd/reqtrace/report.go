package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
)

// The backends that a rule is covered for.
var backends = append([]string{needFront, needNative, needC, needWindows}, onProcessors...)

// onProcessors are the backends for the processors.
var onProcessors = func() (list []string) {
	for _, p := range processors {
		list = append(list, nativeOn(p))
	}
	return list
}()

// backendName is how the report names a backend.
func backendName(backend string) string {
	switch backend {
	case needFront:
		return "front end"
	case needC:
		return "C"
	}
	return backend
}

// needsOf says which backends a rule needs a test with.
func needsOf(need string) []string {
	switch need {
	case needBoth:
		return append([]string{needNative, needC}, onProcessors...)
	case needNative:
		return append([]string{needNative}, onProcessors...)
	default:
		return []string{need}
	}
}

// An event is a line of go test -json.
type event struct {
	Action  string
	Package string
	Test    string
}

// results are the last results of the tests of a run of go test -json: for
// a package and a test, pass, fail or skip.
type results map[string]map[string]string

// readResults reads the output of go test -json. A line that is no JSON
// is an error; the other lines of the test2json output (output, run,
// pause, cont, start, bench) change nothing.
func readResults(r io.Reader, module string) (results, error) {
	res := results{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, errors.NewErr(tagBadTestOutput, err).SetMetadata("line", n)
		}
		switch e.Action {
		case "pass", "fail", "skip":
		default:
			continue
		}
		if e.Test == "" {
			continue
		}
		pkg := strings.TrimPrefix(strings.TrimPrefix(e.Package, module), "/")
		if res[pkg] == nil {
			res[pkg] = map[string]string{}
		}
		res[pkg][e.Test] = e.Action
	}
	if err := sc.Err(); err != nil {
		return nil, errors.NewErr(tagBadTestOutput, err).SetMetadata("line", n)
	}
	return res, nil
}

// coveredFor says for which backends a unit passed in the results: a
// program with variants for a backend when at least one variant of that
// backend passed and none of them failed; any other test for its backend
// when it passed. A test of a package of testdata/vtest, which tests the
// command varemara test, and one of a package of std/vare, which the tools
// use as their front end, count for the front end too when a variant passed
// and none failed, and so does a Go test of internal/asm, the assembler that
// both backends use (SPEC §14.3), when it passed.
func coveredFor(u unit, res results) []string {
	tests := res[u.pkg]
	if !strings.HasSuffix(u.test, "/") {
		switch {
		case tests[u.test] != "pass":
			return nil
		case u.front && u.backend != needFront:
			return []string{needFront, u.backend}
		}
		return []string{u.backend}
	}
	passed, failed := map[string]bool{}, map[string]bool{}
	for name, action := range tests {
		rest, ok := strings.CutPrefix(name, u.test)
		if !ok || rest == "" {
			continue
		}
		variant := strings.SplitN(rest, "/", 2)[0]
		b := ""
		switch {
		case variant == needWindows, variant == "native-mingw":
			b = needWindows
		case strings.HasPrefix(variant, "native"):
			b = nativeOn(processorOf(variant))
		case strings.HasPrefix(variant, "gcc"), strings.HasPrefix(variant, "clang"):
			b = needC
		default:
			continue
		}
		if u.backend == needFront {
			b = needFront
		}
		switch action {
		case "pass":
			passed[b] = true
		case "fail":
			failed[b] = true
		}
	}
	var out []string
	if u.front && len(passed) > 0 && len(failed) == 0 {
		out = append(out, needFront)
	}
	for _, b := range backends {
		if strings.HasPrefix(b, needNative) && u.backend == "" && !u.native {
			continue
		}
		if passed[b] && !failed[b] {
			out = append(out, b)
		}
	}
	return out
}

// processorOf returns the processor that the name of a variant of the native backend has
// in it (native-libc-arm64), or "" for x86-64.
func processorOf(variant string) string {
	for _, p := range processors {
		if slices.Contains(strings.Split(variant, "-"), p) {
			return p
		}
	}
	return ""
}

// openHeader is the first line of open.tsv.
const openHeader = "identifier\tbackend\treason"

// readOpen reads open.tsv: for a rule and a backend that it has no test
// with yet, the reason. Every rule that it names is in the list and needs
// that backend. A line for native holds for every processor.
func readOpen(text string, rules map[string]Rule) (map[string]map[string]string, error) {
	open := map[string]map[string]string{}
	for i, line := range strings.Split(text, "\n") {
		if line == "" || (i == 0 && line == openHeader) {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[2] == "" {
			return nil, errors.New(tagBadOpenLine, "a line of open.tsv is not identifier, backend and reason", "line", i+1)
		}
		r, ok := rules[f[0]]
		if !ok {
			return nil, errors.New(tagUnknownRule, "open.tsv names a rule that is not in the list", "line", i+1, "id", f[0])
		}
		if !slices.Contains(needsOf(r.Need), f[1]) {
			return nil, errors.New(tagBadOpenLine, "open.tsv names a backend that the rule does not need a test with", "line", i+1, "id", f[0], "backend", f[1], "need", r.Need)
		}
		if open[f[0]] == nil {
			open[f[0]] = map[string]string{}
		}
		if _, twice := open[f[0]][f[1]]; twice {
			return nil, errors.New(tagBadOpenLine, "open.tsv names a rule and a backend twice", "line", i+1, "id", f[0], "backend", f[1])
		}
		open[f[0]][f[1]] = f[2]
	}
	return open, nil
}

// A trace is the tests of each rule for each backend.
type trace struct {
	rules []Rule
	tests map[string]map[string][]string // rule, backend, the names of the tests that passed
	open  map[string]map[string]string
}

// makeTrace works out which test covers which rule.
func makeTrace(rules []Rule, units []unit, res results, open map[string]map[string]string) *trace {
	tr := &trace{rules: rules, tests: map[string]map[string][]string{}, open: open}
	for _, u := range units {
		for _, b := range coveredFor(u, res) {
			for _, id := range u.rules {
				if tr.tests[id] == nil {
					tr.tests[id] = map[string][]string{}
				}
				if !slices.Contains(tr.tests[id][b], u.name) {
					tr.tests[id][b] = append(tr.tests[id][b], u.name)
				}
			}
		}
	}
	for _, byBackend := range tr.tests {
		for _, names := range byBackend {
			slices.Sort(names)
		}
	}
	return tr
}

// write writes the report of SPEC §22.2 and returns whether the check
// passed: every rule in force has a test for each backend that it needs,
// or a line of open.tsv, and no rule of open.tsv has a test.
func (tr *trace) write(w io.Writer, openFile string) (bool, error) {
	inForce, withdrawn := 0, 0
	need := map[string]int{}
	have := map[string]int{}
	alone := map[string]int{} // of a processor: what is open for it, and not for the native backend as a whole
	openCount := map[string]int{}
	var problems []string
	for _, r := range tr.rules {
		if r.State != stateInForce {
			withdrawn++
			continue
		}
		inForce++
		for _, b := range needsOf(r.Need) {
			need[b]++
			tests := tr.tests[r.ID][b]
			reason, isOpen := tr.open[r.ID][b]
			onProcessor := slices.Contains(onProcessors, b)
			if _, both := tr.open[r.ID][needNative]; onProcessor && both {
				isOpen = true
			} else if onProcessor && isOpen {
				alone[b]++
			}
			switch {
			case len(tests) > 0 && isOpen && !onProcessor: // for a processor it is a matter of the tools of the machine
				have[b]++
				problems = append(problems, fmt.Sprintf("%s (§%s) %s: in the list of open ones (%s), and covered by %s", r.ID, r.Section, backendName(b), reason, tests[0]))
			case len(tests) > 0:
				have[b]++
			case isOpen:
				openCount[b]++
			default:
				problems = append(problems, fmt.Sprintf("%s (§%s) %s: no test that passed, and not in the list of open ones", r.ID, r.Section, backendName(b)))
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "rules: %d (%d in force, %d withdrawn)\n", inForce+withdrawn, inForce, withdrawn)
	fmt.Fprintf(&b, "front end: %d of %d have a test\n", have[needFront], need[needFront])
	fmt.Fprintf(&b, "native:    %d of %d\n", have[needNative], need[needNative])
	for i, p := range processors {
		fmt.Fprintf(&b, "  %s: %d of %d\n", p, have[onProcessors[i]], need[onProcessors[i]])
	}
	fmt.Fprintf(&b, "  Windows: %d of %d\n", have[needWindows], need[needWindows])
	fmt.Fprintf(&b, "C:         %d of %d\n", have[needC], need[needC])
	total := openCount[needFront] + openCount[needNative] + openCount[needC]
	fmt.Fprintf(&b, "open (%s): %d: %d of the front end, %d native, %d C\n", openFile, total, openCount[needFront], openCount[needNative], openCount[needC])
	for i, p := range processors {
		fmt.Fprintf(&b, "  and for %s alone: %d\n", p, alone[onProcessors[i]])
	}
	fmt.Fprintf(&b, "  and for Windows alone: %d\n", openCount[needWindows])
	for _, p := range problems {
		b.WriteString(p + "\n")
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return false, errors.NewErr(tagOutputWriteFailed, err)
	}
	return len(problems) == 0, nil
}

// markdown is TRACE.md: a row for each rule with its tests, in a column for each backend
// and one for each native target.
func (tr *trace) markdown() string {
	var b strings.Builder
	b.WriteString("# The tests of each rule\n\n")
	b.WriteString("Written by `scripts/trace.sh` (`go run ./cmd/reqtrace report`) from `requirements.tsv`, `open.tsv`, the comments `// covers:` of the tests and what the tests did the last time they ran (SPEC §22.2). A test that failed, was skipped or did not run covers nothing. A cell names the tests that cover the rule with that backend, `open:` and the reason for a rule of `open.tsv`, and is empty where the rule does not need that backend. A column with the name of a processor is of the native backend for it, and says `as native` where the tests are those of the column Native, which is for Linux on x86-64. The Windows column shows native Windows tests. Only rules marked `native-windows` require a test in that column.\n\n")
	columns := append(append([]string{needFront, needNative}, onProcessors...), needWindows, needC)
	b.WriteString("| Rule | § | Need | Front end | Native | " + strings.Join(append(slices.Clone(processors), "Windows", "C"), " | ") + " |\n")
	b.WriteString(strings.Repeat("|---", 3+len(columns)) + "|\n")
	for _, r := range tr.rules {
		if r.State != stateInForce {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |%s\n", r.ID, r.Section, r.Need, r.State, strings.Repeat(" |", len(columns)-1))
			continue
		}
		cells := map[string]string{}
		backends := needsOf(r.Need)
		if r.Need != needWindows && len(tr.tests[r.ID][needWindows]) > 0 {
			backends = append(backends, needWindows)
		}
		for _, bk := range backends {
			var parts []string
			for _, t := range tr.tests[r.ID][bk] {
				parts = append(parts, "`"+t+"`")
			}
			if reason, ok := tr.open[r.ID][bk]; ok {
				parts = append(parts, "open: "+strings.ReplaceAll(reason, "|", "\\|"))
			}
			if len(parts) == 0 {
				parts = []string{"**none**"}
			}
			cells[bk] = strings.Join(parts, ", ")
			if of, ok := cells[needNative]; ok && slices.Contains(onProcessors, bk) && (cells[bk] == of || len(tr.tests[r.ID][bk]) == 0 && tr.open[r.ID][needNative] != "") {
				cells[bk] = "as native"
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s |", r.ID, r.Section, r.Need)
		for _, bk := range columns {
			fmt.Fprintf(&b, " %s |", cells[bk])
		}
		b.WriteString("\n")
	}
	return b.String()
}

const (
	tagBadTestOutput = "BadTestOutput"
	tagBadOpenLine   = "BadOpenLine"
)
