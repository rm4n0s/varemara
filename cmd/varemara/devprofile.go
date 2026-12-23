package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

// devProfile writes a line for each package of the library: its import path, a tab, and
// what the column "Safety profile" of std/README.md has for it (scripts/profile-std.sh),
// which is "yes", or the first rule of the safety profile that a line of it breaks and
// where that is (SPEC §22.8). With -all the diagnostics follow, each behind a tab.
//
// Every function of the package is looked at (build.CheckLibrary), as a part of a program
// for the operating system of the compiler, natively and over the C library, or with
// -target of a program without one.
func devProfile(args []string, stdout, stderr io.Writer) (int, error) {
	flags := flag.NewFlagSet("dev profile", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	target := flags.String("target", "", "")
	all := flags.Bool("all", false, "")
	if err := flags.Parse(args); err != nil {
		return exitError, errors.NewErr(tagDevUsage, err)
	}
	if flags.NArg() == 0 {
		return exitError, errors.New(tagDevUsage, devUsage)
	}
	backends := []string{build.BackendNative, build.BackendC}
	if *target != "" {
		backends = backends[:1] // the layer is the same
	}
	for _, path := range flags.Args() {
		var res *build.Result
		for _, backend := range backends {
			var err error
			if res, err = build.CheckLibrary(path, build.Options{Target: *target, Backend: backend}); err != nil {
				return exitError, err
			}
			if res.Diags.Len() > 0 {
				break
			}
		}
		res.Diags.Sort(res.Set)
		verdict, ok := profileVerdict(path, res)
		if !ok {
			if err := res.Diags.Print(stderr, res.Set); err != nil {
				return exitError, err
			}
			return exitDiagnostics, nil
		}
		if _, err := fmt.Fprintf(stdout, "%s\t%s\n", path, verdict); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		if !*all {
			continue
		}
		for _, d := range res.Diags.List() {
			if _, err := fmt.Fprintf(stdout, "\t%s: %s\n", diagPlace(d, res.Set), d.Msg); err != nil {
				return exitError, errors.NewErr(tagOutputWriteFailed, err)
			}
		}
	}
	return exitOK, nil
}

// profileVerdict returns "yes" for a package without a diagnostic, and else the rule and
// the place of the first one in the files of the package itself, the file by its name
// alone, or of the first one of all, in another package. It is false when there is a
// diagnostic that is none of the profile.
func profileVerdict(path string, res *build.Result) (string, bool) {
	first := ""
	for _, d := range res.Diags.List() {
		_, rule, ok := strings.Cut(d.Msg, "profile safety (")
		if !ok {
			return "", false
		}
		rule, _, _ = strings.Cut(rule, ")")
		at := diagPlace(d, res.Set)
		file := at.File
		own, inside := strings.CutPrefix(file, "std:"+path+"/")
		if inside = inside && !strings.Contains(own, "/"); inside {
			file = own
		}
		if verdict := fmt.Sprintf("%s %s:%d", rule, file, at.Line); inside {
			return verdict, true
		} else if first == "" {
			first = verdict
		}
	}
	if first == "" {
		first = "yes"
	}
	return first, true
}

// diagPlace returns the place that a diagnostic prints.
func diagPlace(d source.Diagnostic, set *source.Set) source.Position {
	at := set.Position(d.Pos)
	if d.File != "" {
		at.File = d.File
	}
	return at
}
