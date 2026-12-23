package main

import (
	"fmt"
	"io"
	"runtime"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"
)

// version is the version of the last finished milestone
// (docs/IMPLEMENTATION.md, rule 14).
const version = "0.12.1"

// backends are the backends that this compiler has (SPEC §16.3), each with its
// targets. %s is the machine of the compiler: that is what gcc and clang
// build for.
const backends = "  native: linux/amd64, freestanding/amd64\n  c (through gcc or clang): %s, freestanding/amd64\n"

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
		return cmdTest(rest, stdout, stderr)
	case "cant":
		return cmdCant(rest, stdout, stderr)
	case "grows":
		return cmdGrows(rest, stdout, stderr)
	case "destiny":
		return cmdDestiny(rest, stdout, stderr)
	case "dev":
		return cmdDev(rest, stdout, stderr)
	case "cover":
		return cmdCover(rest, stdout, stderr)
	case "stack":
		return cmdStack(rest, stdout, stderr)
	case "version":
		return exitOK, cmdVersion(stdout)
	}
	if code, ok, err := runTool(tools, args[0], rest, stdout, stderr); ok {
		return code, err
	}
	return exitError, errors.New(tagUnknownCommand, "unknown command", "command", args[0])
}

func cmdVersion(stdout io.Writer) error {
	if _, err := fmt.Fprintf(stdout, "varemara %s\nbackends and their targets:\n"+backends, version, runtime.GOOS+"/"+runtime.GOARCH); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

const (
	tagUnknownCommand    = "UnknownCommand"
	tagOutputWriteFailed = "OutputWriteFailed"
)
