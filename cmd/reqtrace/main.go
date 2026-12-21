// Command reqtrace reads the rules of the specification (SPEC §22.2,
// docs/IMPLEMENTATION.md step 27.1).
//
//	go run ./cmd/reqtrace list [-spec docs/SPEC.md] [-list docs/qualification/requirements.tsv]
//	go run ./cmd/reqtrace mark -next [-spec docs/SPEC.md] [-list docs/qualification/requirements.tsv]
//
// list finds every mark <!--VR-nnnn--> of the specification and writes the
// list of the rules, one line for each: the identifier, the section, the
// backends that the rule needs a test with (front, native, c or both; both
// unless a second word in the mark says otherwise, <!--VR-0007 front-->),
// the state (in force, or withdrawn with the version that took it away)
// and the text that the mark ends. A rule is withdrawn by hand: its mark is
// taken out of the specification and the state of its line becomes
// "withdrawn 0.13.0"; list keeps such a line as it is and writes every
// other one anew.
//
// How a mark is read is in docs/qualification/README.md: a mark between
// backquotes or in a block of code is text; a mark in a table row takes
// the row, the one mark at the end of a list item takes the item, and any
// other mark the sentence that it ends.
//
// mark -next prints the next free identifier, so that two steps never give
// the same one.
//
// The exit code is 0, and 2 when the command could not do its work: a
// mark that stands twice, a mark without text before it, a rule of the
// list that is gone from the specification without being withdrawn.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/rm4n0s/errors"
)

const (
	exitOK    = 0
	exitError = 2
)

const usage = "usage: reqtrace list [-spec file] [-list file]\n       reqtrace mark -next [-spec file] [-list file]"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the command and returns its exit code. An error of the command
// goes to stderr with its route and its metadata.
func run(args []string, stdout, stderr io.Writer) int {
	err := command(args, stdout)
	if err == nil {
		return exitOK
	}
	if _, werr := fmt.Fprintf(stderr, "reqtrace: %v\n", err); werr != nil {
		return exitError
	}
	if appErr, ok := errors.FromError(err); ok {
		if _, werr := fmt.Fprintf(stderr, "  route: %s\n", appErr.Route()); werr != nil {
			return exitError
		}
		keys := make([]string, 0, len(appErr.Metadata))
		for key := range appErr.Metadata {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, werr := fmt.Fprintf(stderr, "  %s: %v\n", key, appErr.Metadata[key]); werr != nil {
				return exitError
			}
		}
	}
	return exitError
}

// command does the work of one subcommand.
func command(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(tagUsage, usage)
	}
	fs := flag.NewFlagSet("reqtrace "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	specFile := fs.String("spec", filepath.Join("docs", "SPEC.md"), "")
	listFile := fs.String("list", filepath.Join("docs", "qualification", "requirements.tsv"), "")
	next := fs.Bool("next", false, "")
	if err := fs.Parse(args[1:]); err != nil {
		return errors.NewErr(tagUsage, err)
	}
	if fs.NArg() != 0 {
		return errors.New(tagUsage, usage)
	}
	switch {
	case args[0] == "list" && !*next:
		return list(*specFile, *listFile)
	case args[0] == "mark" && *next:
		return markNext(*specFile, *listFile, stdout)
	}
	return errors.New(tagUsage, usage)
}

// list writes the list of the rules from the specification.
func list(specFile, listFile string) error {
	old, spec, err := load(specFile, listFile)
	if err != nil {
		return err
	}
	rules, err := merge(old, spec)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(listFile), 0o755); err != nil {
		return errors.NewErr(tagListWriteFailed, err).SetMetadata("file", listFile)
	}
	if err := os.WriteFile(listFile, []byte(formatList(rules)), 0o644); err != nil {
		return errors.NewErr(tagListWriteFailed, err).SetMetadata("file", listFile)
	}
	return nil
}

// markNext prints the next free identifier.
func markNext(specFile, listFile string, stdout io.Writer) error {
	old, spec, err := load(specFile, listFile)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout, nextID(old, spec)); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

// load reads the list, which may not exist yet, and the specification.
func load(specFile, listFile string) (old, spec []Rule, err error) {
	doc, err := os.ReadFile(specFile)
	if err != nil {
		return nil, nil, errors.NewErr(tagSpecReadFailed, err).SetMetadata("file", specFile)
	}
	if spec, err = readSpec(string(doc)); err != nil {
		return nil, nil, err
	}
	text, err := os.ReadFile(listFile)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, errors.NewErr(tagListReadFailed, err).SetMetadata("file", listFile)
	}
	if old, err = readList(string(text)); err != nil {
		return nil, nil, err
	}
	return old, spec, nil
}

const (
	tagUsage             = "ReqtraceUsage"
	tagSpecReadFailed    = "SpecReadFailed"
	tagListReadFailed    = "ListReadFailed"
	tagListWriteFailed   = "ListWriteFailed"
	tagOutputWriteFailed = "OutputWriteFailed"
)
