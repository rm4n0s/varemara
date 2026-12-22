package main

import (
	"bytes"
	"os"
	"path/filepath"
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
