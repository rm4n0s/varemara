package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// coverStd is a profile of RuneLen of the library (std/unicode/utf8), whose
// lines 369 to 384 are a switch of six cases and a return: two of its runs ran.
const coverStd = `mode: statement
std/unicode/utf8/utf8.vare:369.2,384.3 1 5
std/unicode/utf8/utf8.vare:371.3,371.12 1 0
std/unicode/utf8/utf8.vare:373.3,373.11 1 4
std/unicode/utf8/utf8.vare:375.3,375.11 1 0
std/unicode/utf8/utf8.vare:377.3,377.12 1 0
std/unicode/utf8/utf8.vare:379.3,379.11 1 0
std/unicode/utf8/utf8.vare:381.3,381.11 1 0
std/unicode/utf8/utf8.vare:383.2,383.11 1 1
`

// TestCover reads profiles, adds them up and prints them (step 27.8, SPEC
// §22.3): the share of each file and of all; with -func that of each
// function, found in the source of the library or of the module of the
// current directory; with -uncovered each run of statements that never ran.
// covers: VR-1950
func TestCover(t *testing.T) {
	tmp := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(tmp, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// A module of the current directory, with two functions and a method.
	write("mod/vare.mod", "module example.org/app\n")
	write("mod/main.vare", "package main\n\ntype T struct{}\n\nfunc (t *T) M() int {\n\treturn 1\n}\n\nfunc f(n int) int {\n\tif n > 0 {\n\t\treturn n\n\t}\n\treturn 0\n}\n\nfunc main() {\n\tprintln(f(1))\n}\n")
	one := write("one.out", "mode: statement\nexample.org/app/main.vare:6.2,6.10 1 0\nexample.org/app/main.vare:10.2,12.3 1 1\nexample.org/app/main.vare:11.3,11.11 1 1\nexample.org/app/main.vare:13.2,13.10 1 0\nexample.org/app/main.vare:17.2,17.15 1 1\n")
	two := write("two.out", "mode: statement\nexample.org/app/main.vare:6.2,6.10 1 0\nexample.org/app/main.vare:10.2,12.3 1 2\nexample.org/app/main.vare:11.3,11.11 1 1\nexample.org/app/main.vare:13.2,13.10 1 1\nexample.org/app/main.vare:17.2,17.15 1 1\n")
	std := write("std.out", coverStd)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"one profile", []string{one}, "example.org/app/main.vare: 60.0% of statements\ntotal:                     60.0% of statements\n"},
		{"two added up", []string{one, two}, "example.org/app/main.vare: 80.0% of statements\ntotal:                     80.0% of statements\n"},
		{"two files", []string{one, std}, "example.org/app/main.vare:  60.0% of statements\nstd/unicode/utf8/utf8.vare: 37.5% of statements\ntotal:                      46.2% of statements\n"},
		{"functions", []string{"-func", one}, "example.org/app/main.vare:5:  T.M  0.0% of statements\nexample.org/app/main.vare:9:  f    66.7% of statements\nexample.org/app/main.vare:16: main 100.0% of statements\ntotal:                             60.0% of statements\n"},
		{"functions of the library", []string{"-func", std}, "std/unicode/utf8/utf8.vare:368: RuneLen 37.5% of statements\ntotal:                                  37.5% of statements\n"},
		{"uncovered", []string{"-uncovered", one, std}, "example.org/app/main.vare:6:2: 1 statement never ran\nexample.org/app/main.vare:13:2: 1 statement never ran\nstd/unicode/utf8/utf8.vare:371:3: 1 statement never ran\nstd/unicode/utf8/utf8.vare:375:3: 1 statement never ran\nstd/unicode/utf8/utf8.vare:377:3: 1 statement never ran\nstd/unicode/utf8/utf8.vare:379:3: 1 statement never ran\nstd/unicode/utf8/utf8.vare:381:3: 1 statement never ran\n"},
	}
	t.Chdir(filepath.Join(tmp, "mod"))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"cover"}, tt.args...), &stdout, &stderr)
			if code != exitOK || stderr.Len() > 0 {
				t.Fatalf("exit code %d:\n%s", code, stderr.String())
			}
			if stdout.String() != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", stdout.String(), tt.want)
			}
		})
	}
}

// TestCoverErrors: what varemara cover cannot do, each with its tag and its
// route (step 27.8).
// covers: VR-1950
func TestCoverErrors(t *testing.T) {
	tmp := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(tmp, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := write("good.out", "mode: statement\nexample.org/app/main.vare:6.2,6.10 1 0\n")
	tests := []struct {
		name  string
		args  []string
		route string
	}{
		{"no profile", nil, "cmdCover.CoverUsage"},
		{"two listings", []string{"-func", "-uncovered", good}, "cmdCover.CoverUsage"},
		{"a flag that is none", []string{"-nothing", good}, "cmdCover.CoverUsage"},
		{"a file that is not there", []string{filepath.Join(tmp, "none.out")}, "cmdCover->readCoverProfiles.CoverProfileRead"},
		{"no mode", []string{write("nomode.out", "example.org/app/main.vare:6.2,6.10 1 0\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileMode"},
		{"a mode that is none", []string{write("badmode.out", "mode: count\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileMode"},
		{"a line that is no block", []string{write("badline.out", "mode: statement\nmain.vare 1 0\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileLine"},
		{"an end before the start", []string{write("backwards.out", "mode: statement\nmain.vare:6.9,6.2 1 0\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileLine"},
		{"a decision in a profile of statements", []string{write("decision.out", "mode: statement\nmain.vare:6.2,6.9 decision 1 0\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileLine"},
		{"a kind that is none", []string{write("kind.out", "mode: decision\nmain.vare:6.2,6.9 branch 1 0\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileLine"},
		{"a case of another switch", []string{write("case1.out", "mode: decision\nmain.vare:6.2,6.9 case 5.1 1\n"), write("case2.out", "mode: decision\nmain.vare:6.2,6.9 case 4.1 1\n")}, "cmdCover->readCoverProfiles->coverProfile.add.CoverProfileMismatch"},
		{"the source of a decision", []string{"-uncovered", write("nosource.out", "mode: decision\nexample.org/app/main.vare:6.2,6.9 decision 1 0\n")}, "cmdCover->writeUncovered->writeUncovered.func1->coverSource.CoverSourceNotFound"},
		{"a block twice", []string{write("twice.out", "mode: statement\nmain.vare:6.2,6.9 1 0\nmain.vare:6.2,6.9 1 1\n")}, "cmdCover->readCoverProfiles->parseCoverProfile.CoverProfileLine"},
		{"other statements", []string{good, write("other.out", "mode: statement\nexample.org/app/main.vare:6.2,6.10 2 0\n")}, "cmdCover->readCoverProfiles->coverProfile.add.CoverProfileMismatch"},
		{"a source outside the module", []string{"-func", good}, "cmdCover->writeCoverFuncs->coverFuncs->coverSource.CoverSourceNotFound"},
		{"a source of the library that is not there", []string{"-func", write("nostd.out", "mode: statement\nstd/nothing/here.vare:1.1,1.5 1 0\n")}, "cmdCover->writeCoverFuncs->coverFuncs->coverSource.CoverSourceNotFound"},
		{"a source of the module that is not there", []string{"-func", write("nofile.out", "mode: statement\n"+filepath.Base(tmp)+"/none.vare:1.1,1.5 1 0\n")}, "cmdCover->writeCoverFuncs->coverFuncs->coverSource.CoverSourceNotFound"},
	}
	t.Chdir(tmp)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cmdCover(tt.args, &bytes.Buffer{}, &bytes.Buffer{})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T (%v)", err, err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// TestCoverModeMismatch: profiles of two modes are not added up. Until step
// 27.9 a profile has one mode, so the test sets the mode of the first by hand.
func TestCoverModeMismatch(t *testing.T) {
	p := &coverProfile{Mode: "decision", Blocks: map[coverBlock]coverCount{}}
	q := &coverProfile{Mode: "statement", Blocks: map[coverBlock]coverCount{}}
	err := p.add(q, "q.out")
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("coverProfile.add.CoverModeMismatch") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

// TestCoverFlags: the flags of the counters of build, run and test (step
// 27.8, SPEC §22.3): each of them asks for the counters, -coverpkg is a list
// of import paths that the key of the cache does not see the order of,
// -covermode takes the modes that there are, and -coverprofile is for one
// package and not for a fuzz function.
// covers: VR-1947 VR-1948 VR-1949
func TestCoverFlags(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		args     []string
		counters bool
		pkgs     string
	}{
		{"none", "build", nil, false, ""},
		{"cover", "build", []string{"-cover"}, true, ""},
		{"mode", "run", []string{"-covermode", "statement"}, true, ""},
		{"packages", "test", []string{"-coverpkg", "strings, runtime,strings,"}, true, "runtime,strings"},
		{"profile", "test", []string{"-coverprofile", "c.out"}, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, _, err := buildFlags(tt.command, tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if opts.Counters != tt.counters || strings.Join(opts.CoverPkgs, ",") != tt.pkgs {
				t.Errorf("counters %v, packages %q; want %v, %q", opts.Counters, opts.CoverPkgs, tt.counters, tt.pkgs)
			}
		})
	}
	errs := []struct {
		name  string
		args  []string
		route string
	}{
		{"a mode that is none", []string{"build", "-covermode", "count", "."}, "buildFlags.CoverMode"},
		{"a profile of build", []string{"build", "-coverprofile", "c.out", "."}, "buildFlags.BuildUsage"},
		{"a profile of a tree", []string{"test", "-coverprofile", "c.out", "./..."}, "cmdTest.BuildUsage"},
		{"a profile of a fuzz function", []string{"test", "-coverprofile", "c.out", "-fuzz", "Fuzz", "."}, "cmdTest.BuildUsage"},
	}
	for _, tt := range errs {
		t.Run(tt.name, func(t *testing.T) {
			_, err := dispatch(tt.args, &bytes.Buffer{}, &bytes.Buffer{})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T (%v)", err, err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// TestWithCoverLine: the line of the share stands before the last line of the
// report of a package.
func TestWithCoverLine(t *testing.T) {
	tests := []struct{ report, want string }{
		{"PASS\nok  \tp\n", "PASS\ncoverage: 50.0% of statements\nok  \tp\n"},
		{"ok  \tp\n", "coverage: 50.0% of statements\nok  \tp\n"},
		{"", "coverage: 50.0% of statements\n"},
	}
	for _, tt := range tests {
		if got := withCoverLine(tt.report, "coverage: 50.0% of statements\n"); got != tt.want {
			t.Errorf("withCoverLine(%q) = %q, want %q", tt.report, got, tt.want)
		}
	}
}

// TestCoverWithEvidence: the counters of statements and the evidence of the
// routes (SPEC §28.3, M60 to M64) keep apart (step 27.8). The stream of
// -evidence of a package of the fixtures of the routes, whose tests fail on
// purpose, is the same with -cover and without it, and so are the exit code
// and the report but for the line of the share, before its last line.
// covers: VR-1949
func TestCoverWithEvidence(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "plain.evidence")
	counted := filepath.Join(t.TempDir(), "counted.evidence")
	plainCode, plainOut, plainErr := runCommand("test", "-backend", "native", "-evidence", plain, evidenceData+"basic")
	code, stdout, stderr := runCommand("test", "-backend", "native", "-cover", "-evidence", counted, evidenceData+"basic")
	if code != plainCode || stderr != plainErr {
		t.Fatalf("exit %d, %q; without -cover exit %d, %q", code, stderr, plainCode, plainErr)
	}
	if !strings.Contains(stdout, "\ncoverage: ") || withoutCoverLine(stdout) != plainOut {
		t.Errorf("the report with -cover:\n%s\nwithout:\n%s", stdout, plainOut)
	}
	a, err := os.ReadFile(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(counted)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Errorf("the stream with -cover:\n%s\nwithout:\n%s", b, a)
	}
}

// withoutCoverLine takes the line of the share of the statements out of a
// report.
func withoutCoverLine(report string) string {
	var kept []string
	for _, line := range strings.SplitAfter(report, "\n") {
		if !strings.HasPrefix(line, "coverage: ") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "")
}

// TestCoverDecisions prints what the profile of testdata/run/27.9-decisions
// (-covermode decision, step 27.9, SPEC §22.3) says: each decision that was
// never true or never false and each case that was never taken, with its
// text from the source, and the shares of the decisions beside those of the
// statements.
// covers: VR-1950 VR-1953 VR-1954
func TestCoverDecisions(t *testing.T) {
	golden, err := os.ReadFile("testdata/cover/decisions-uncovered.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir("../../testdata/run/27.9-decisions")
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-uncovered", "want.cover"}, string(golden)},
		{[]string{"want.cover"}, "27.9-decisions/main.vare: 87.1% of statements, 50.0% of decisions\ntotal:                    87.1% of statements, 50.0% of decisions\n"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		if code := run(append([]string{"cover"}, tt.args...), &stdout, &stderr); code != exitOK {
			t.Fatalf("exit code %d:\n%s", code, stderr.String())
		}
		if stdout.String() != tt.want {
			t.Errorf("cover %v:\n%s\nwant:\n%s", tt.args, stdout.String(), tt.want)
		}
	}
}

// An mcdcExpr is a decision of TestMCDC: an && or an || of two parts, or the
// condition with the number leaf.
type mcdcExpr struct {
	op   string // "&&", "||", or "" for a condition
	leaf int
	x, y *mcdcExpr
}

// eval evaluates e as the program does, from left to right and no further
// than the result is known, and notes in values what each condition was.
func (e *mcdcExpr) eval(inputs string, values []byte) bool {
	switch e.op {
	case "&&":
		return e.x.eval(inputs, values) && e.y.eval(inputs, values)
	case "||":
		return e.x.eval(inputs, values) || e.y.eval(inputs, values)
	}
	values[e.leaf] = inputs[e.leaf]
	return inputs[e.leaf] == 'T'
}

// TestDecidesAlone: two ways show a condition to decide alone when it has two
// values in them, the result has two values, and every other condition is the
// same or was not evaluated in one of the two (step 27.10, SPEC §22.3).
// covers: VR-1956
func TestDecidesAlone(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		k    int
		want bool
	}{
		{"the first condition, the second not evaluated in one", "TT:T", "F-:F", 0, true},
		{"the second condition", "TT:T", "TF:F", 1, true},
		{"the same result", "F-:F", "TF:F", 0, false},
		{"the same way", "TT:T", "TT:T", 0, false},
		{"not evaluated in one of the two", "TT:T", "F-:F", 1, false},
		{"another condition differs too", "T-FT:T", "FTFF:F", 0, false},
		{"the last one, another differs too", "T-FT:T", "FTFF:F", 3, false},
		{"the last one alone", "T-FT:T", "T-FF:F", 3, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := decidesAlone(tt.a, tt.b, tt.k); got != tt.want {
				t.Errorf("decidesAlone(%q, %q, %d) = %v, want %v", tt.a, tt.b, tt.k, got, tt.want)
			}
		})
	}
}

// TestMCDC: for each decision of testdata/run/27.10-mcdc and each of its three
// sets of inputs (step 27.10, SPEC §22.3), the ways that the word of its line of
// want.cover says were taken are the ways that the inputs take, and the
// conditions that varemara cover finds covered are the ones that the
// definition gives when every pair of those ways is tried: two ways in which
// the condition was evaluated with two values, the result has two values, and
// every other condition is the same or was not evaluated in one of the two.
// The decision of seven conditions is not measured.
// covers: VR-1955 VR-1956 VR-1957
func TestMCDC(t *testing.T) {
	leaf := func(i int) *mcdcExpr { return &mcdcExpr{leaf: i} }
	and := func(x, y *mcdcExpr) *mcdcExpr { return &mcdcExpr{op: "&&", x: x, y: y} }
	or := func(x, y *mcdcExpr) *mcdcExpr { return &mcdcExpr{op: "||", x: x, y: y} }
	six := leaf(0)
	for i := 1; i < 6; i++ {
		six = and(six, leaf(i))
	}
	decisions := []struct {
		name string
		expr *mcdcExpr
		sets [3][]string // every condition covered, all but one, none
	}{
		{"a && b", and(leaf(0), leaf(1)), [3][]string{{"TT", "FT", "TF"}, {"TT", "FT"}, {"TT"}}},
		{"a || b", or(leaf(0), leaf(1)), [3][]string{{"FF", "TF", "FT"}, {"FF", "TF"}, {"FF"}}},
		{"a && (b || c)", and(leaf(0), or(leaf(1), leaf(2))), [3][]string{{"TTF", "FTF", "TFF", "TFT"}, {"TTF", "FTF", "TFF"}, {"TTF"}}},
		{"(a || b) && (c || d)", and(or(leaf(0), leaf(1)), or(leaf(2), leaf(3))), [3][]string{{"TFTF", "FFTF", "FTTF", "TFFF", "TFFT"}, {"TFTF", "FFTF", "FTTF", "TFFF"}, {"TFTF"}}},
		{"six", six, [3][]string{{"TTTTTT", "FTTTTT", "TFTTTT", "TTFTTT", "TTTFTT", "TTTTFT", "TTTTTF"}, {"TTTTTT", "FTTTTT", "TFTTTT", "TTFTTT", "TTTFTT", "TTTTFT"}, {"TTTTTT"}}},
	}
	data, err := os.ReadFile("../../testdata/run/27.10-mcdc/want.cover")
	if err != nil {
		t.Fatal(err)
	}
	p, err := parseCoverProfile("want.cover", data)
	if err != nil {
		t.Fatal(err)
	}
	var lines []coverCount
	for _, b := range p.sorted() {
		if b.Kind == coverMCDC {
			lines = append(lines, p.Blocks[b])
		}
	}
	if len(lines) != 3*len(decisions)+1 {
		t.Fatalf("%d lines of MC/DC in want.cover, want %d", len(lines), 3*len(decisions)+1)
	}
	if last := lines[len(lines)-1]; last.Ways != nil || len(last.Conds) != 7 {
		t.Errorf("the decision of seven conditions is measured: %+v", last)
	}
	for i, d := range decisions {
		for k, inputs := range d.sets {
			line := lines[3*i+k]
			n := len(inputs[0])
			taken := map[string]bool{}
			for _, in := range inputs {
				values := []byte(strings.Repeat("-", n))
				result := d.expr.eval(in, values)
				taken[string(values)+":"+string("FT"[map[bool]int{false: 0, true: 1}[result]])] = true
			}
			got := map[string]bool{}
			for b, w := range line.Ways {
				if line.Count&(1<<uint(b)) != 0 {
					got[w] = true
				}
			}
			if !maps.Equal(got, taken) {
				t.Errorf("%s, set %d: the word says the ways %v were taken, the inputs take %v", d.name, k, got, taken)
			}
			// The definition, every pair tried.
			want := make([]bool, n)
			for c := range want {
				for a := range taken {
					for b := range taken {
						va, ra, _ := strings.Cut(a, ":")
						vb, rb, _ := strings.Cut(b, ":")
						alone := ra != rb && va[c] != '-' && vb[c] != '-' && va[c] != vb[c]
						for j := 0; j < n && alone; j++ {
							alone = j == c || va[j] == vb[j] || va[j] == '-' || vb[j] == '-'
						}
						want[c] = want[c] || alone
					}
				}
			}
			if got := mcdcCovered(line); !slices.Equal(got, want) {
				t.Errorf("%s, set %d: covered %v, want %v", d.name, k, got, want)
			}
			covered := 0
			for _, c := range want {
				if c {
					covered++
				}
			}
			if wantCovered := []int{n, n - 1, 0}[k]; covered != wantCovered {
				t.Errorf("%s, set %d: the inputs cover %d conditions, the test means %d", d.name, k, covered, wantCovered)
			}
		}
	}
}
