package main

import (
	"bytes"
	"flag"
	"io"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// The tests of a program that cannot jump out of a function (SPEC §15, §23.1): a
// module of WebAssembly. The command asks it for its tests, starts it once for each,
// and puts the report together, which is the one that a single run writes elsewhere.
// std/testing/one.vare has the other side.

// notAlone are the flags of "varemara test" that need all the tests in one program:
// their files and their numbers are of one run.
var notAlone = []string{"bench", "cpuprofile", "memprofile", "cover", "coverprofile", "evidence", "fuzz"}

// checkAlone fails with the tag NotAlone when a flag was given that needs all the
// tests in one program, and the target of opts has a program for each test.
func checkAlone(fs *flag.FlagSet, opts *build.Options) error {
	if !opts.TestsAlone() {
		return nil
	}
	for _, name := range notAlone {
		if f := fs.Lookup(name); f != nil && f.Value.String() != f.DefValue {
			return errors.New(tagNotAlone, "-"+name+" needs all the tests in one program, and a module of WebAssembly runs one test (SPEC §23.1)", "command", "test", "flag", "-"+name, "target", opts.Target)
		}
	}
	return nil
}

// The line that a run ends its output with, after a byte 0 (std/testing/one.vare).
const (
	aloneEnd    = "\x00"
	alonePassed = "passed"
)

// cutEnd takes the line for the command off the output of a run: the output before it,
// and its words, "passed" or "failed" first. ok is false for an output without it.
func cutEnd(output string) (text string, words []string, ok bool) {
	at := strings.LastIndex(output, aloneEnd)
	if at < 0 {
		return output, nil, false
	}
	words = strings.Fields(output[at+len(aloneEnd):])
	return output[:at], words, len(words) > 0
}

// A testStarter starts the program of the tests with the arguments and returns its
// exit code.
type testStarter func(args []string, stdout io.Writer) (int, error)

// runAlone runs every test of the program that start starts in a run of its own, with
// the arguments given, and writes the report of all of them. It returns what the one
// program of another target ends with: 0, 1 when a test failed, or the exit code of a
// test that ended its program, after which no other runs.
func runAlone(start testStarter, args []string, stdout io.Writer) (int, error) {
	write := func(text string) error {
		if _, err := io.WriteString(stdout, text); err != nil {
			return errors.NewErr(tagOutputWriteFailed, err)
		}
		return nil
	}
	var list bytes.Buffer
	code, err := start(append(slices.Clip(args), "-list-tests"), &list)
	if err != nil {
		return exitError, err
	}
	text, end, ok := cutEnd(list.String())
	if !ok || code != exitOK {
		// The program does not take the arguments, and says why.
		return code, write(text)
	}
	head, names, _ := strings.Cut(text, "\n")
	pkg := strings.TrimPrefix(head, "package ")

	failed := false
	untested := end[1:] // the tags without a mark, of every run so far
	for line := range strings.Lines(names) {
		number, _, _ := strings.Cut(line, " ")
		var out bytes.Buffer
		code, err := start(append(slices.Clip(args), "-one", number), &out)
		if err != nil {
			return exitError, err
		}
		text, end, ok := cutEnd(out.String())
		if err := write(text); err != nil {
			return exitError, err
		}
		if !ok {
			// A panic, or the test ended the program.
			return code, nil
		}
		failed = failed || end[0] != alonePassed
		untested = slices.DeleteFunc(untested, func(tag string) bool { return !slices.Contains(end[1:], tag) })
	}
	if names == "" {
		if err := write("testing: warning: no tests to run\n"); err != nil {
			return exitError, err
		}
	}
	if !failed && len(untested) > 0 {
		if code, err := start([]string{"-untested", strings.Join(untested, " ")}, stdout); err != nil || code != exitOK {
			return code, err
		}
		failed = true
	}
	if failed {
		return exitDiagnostics, write("FAIL\nFAIL\t" + pkg + "\n")
	}
	return exitOK, write("PASS\nok  \t" + pkg + "\n")
}

// tagNotAlone is the tag of a flag of "varemara test" that a target with a program
// for each test does not have.
const tagNotAlone = "NotAlone"

// tagNoTestsInPage is the tag of "varemara test" for the target of a web page.
const tagNoTestsInPage = "NoTestsInPage"
