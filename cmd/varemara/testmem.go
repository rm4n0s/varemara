package main

import (
	"flag"
	"strconv"

	"github.com/rm4n0s/errors"
)

// maxMemHistory is the largest count that -mem-history takes: what an int
// holds on every target, so that a test program of any of them reads it
// (SPEC §27.1). A count that is larger is a mistake of the command, not a
// request that the test program fails to serve.
const maxMemHistory = 1<<31 - 1

// memHistoryArgs returns the arguments for the program of the tests that
// -mem-history asks for (SPEC §15, §27.1): "-mem-history" and the count in
// decimal. There are none without the flag, and none for a count of 0, which
// turns the history off. An empty count is a count that is not one. The count is a nonnegative decimal integer: digits
// and nothing else, no sign, no space, no base, no larger than maxMemHistory;
// and a count above 0 needs the leak check, since the history belongs to the
// guarded tracking allocator of a test, which -no-leak-check leaves out.
func memHistoryArgs(fs *flag.FlagSet) ([]string, error) {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "mem-history" })
	if !given {
		return nil, nil
	}
	text := fs.Lookup("mem-history").Value.String()
	n := int64(-1)
	if allDigits(text) {
		var err error
		if n, err = strconv.ParseInt(text, 10, 64); err != nil {
			n = -1 // more digits than an int64 holds
		}
	}
	if n < 0 || n > maxMemHistory {
		return nil, errors.New(tagBadMemHistory, "-mem-history is a count of releases: a decimal integer from 0 to 2147483647 (0 turns the history off)", "command", "test", "mem-history", text)
	}
	if n == 0 {
		return nil, nil
	}
	if fs.Lookup("no-leak-check").Value.String() == "true" {
		return nil, errors.New(tagMemHistoryUnguarded, "-mem-history keeps its history in the tracking allocator of each test, and -no-leak-check runs the tests without one", "command", "test", "mem-history", text)
	}
	return []string{"-mem-history", strconv.FormatInt(n, 10)}, nil
}

// memSites reports whether the program of the tests is built with the source
// position of each of its memory operations (SPEC §27.2): when the arguments
// that -mem-history gives it (memHistoryArgs) are there, so for a count above
// 0 and for nothing else. The count itself is read when the program runs.
func memSites(history []string) bool { return len(history) > 0 }

// allDigits reports whether text is made of the digits 0 to 9 and nothing
// else.
func allDigits(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}

const (
	tagBadMemHistory       = "BadMemHistory"
	tagMemHistoryUnguarded = "MemHistoryUnguarded"
)
