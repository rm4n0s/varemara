package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"
)

// version is the version of the last finished milestone
// (docs/IMPLEMENTATION.md, rule 14).
const version = "0.0.5"

// Exit codes of the command.
const (
	exitOK          = 0
	exitDiagnostics = 1 // the program that was compiled has mistakes
	exitError       = 2 // the compiler itself could not do something
)

// run executes the command line args and returns the exit code. An error of
// the compiler is written to stderr as "varemara: <message>" with its route
// on the next line, and then what the error knows more, a line for each
// key of its metadata, in the order of the keys.
func run(args []string, stdout, stderr io.Writer) int {
	code, err := dispatch(args, stdout, stderr)
	if err == nil {
		return code
	}
	if _, werr := fmt.Fprintf(stderr, "varemara: %v\n", err); werr != nil {
		return exitError
	}
	appErr, ok := errors.FromError(err)
	if !ok {
		return exitError
	}
	if _, werr := fmt.Fprintf(stderr, "  route: %s\n", appErr.Route()); werr != nil {
		return exitError
	}
	keys := make([]string, 0, len(appErr.Metadata))
	for key := range appErr.Metadata {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		// A value of several lines, such as what the C compiler printed,
		// keeps its lines, each under the key.
		value := strings.TrimRight(fmt.Sprint(appErr.Metadata[key]), "\n")
		value = strings.ReplaceAll(value, "\n", "\n    ")
		if _, werr := fmt.Fprintf(stderr, "  %s: %s\n", key, value); werr != nil {
			return exitError
		}
	}
	return exitError
}

// dispatch runs the command named by the first argument. It returns the
// exit code of a command that could do its work (exitDiagnostics when the
// program it read has mistakes, which went to stderr), or an error of the
// compiler.
func dispatch(args []string, stdout, stderr io.Writer) (int, error) {
	if len(args) == 0 {
		return exitError, errors.New(tagUnknownCommand, "no command given (try: varemara version)")
	}
	rest := args[1:]
	switch args[0] {
	case "build":
		return cmdBuild(rest, stderr)
	case "run":
		return cmdRun(rest, stdout, stderr)
	case "test":
		return exitError, cmdTest(rest)
	case "cant":
		return exitError, cmdCant(rest)
	case "grows":
		return exitError, cmdGrows(rest)
	case "dev":
		return cmdDev(rest, stdout, stderr)
	case "version":
		return exitOK, cmdVersion(stdout)
	}
	return exitError, errors.New(tagUnknownCommand, "unknown command", "command", args[0])
}

func cmdVersion(stdout io.Writer) error {
	if _, err := fmt.Fprintf(stdout, "varemara %s\n", version); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

func cmdTest(_ []string) error {
	return errors.New(tagNotImplemented, "test is not implemented yet", "command", "test")
}

func cmdCant(_ []string) error {
	return errors.New(tagNotImplemented, "cant is not implemented yet", "command", "cant")
}

func cmdGrows(_ []string) error {
	return errors.New(tagNotImplemented, "grows is not implemented yet", "command", "grows")
}

const (
	tagNotImplemented    = "NotImplemented"
	tagUnknownCommand    = "UnknownCommand"
	tagOutputWriteFailed = "OutputWriteFailed"
)
