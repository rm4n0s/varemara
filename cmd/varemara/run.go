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
const version = "0.13.0"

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
	code = stoppedCode(err)
	if _, werr := fmt.Fprintf(stderr, "varemara: %v\n", err); werr != nil {
		return code
	}
	appErr, ok := errors.FromError(err)
	if !ok {
		return code
	}
	if _, werr := fmt.Fprintf(stderr, "  route: %s\n", appErr.Route()); werr != nil {
		return code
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
			return code
		}
	}
	return code
}

// dispatch runs the command named by the first argument. It returns the
// exit code of a command that could do its work (exitDiagnostics when the
// program it read has mistakes, which went to stderr), or an error of the
// compiler.
func dispatch(args []string, stdout, stderr io.Writer) (code int, err error) {
	if len(args) == 0 {
		return exitError, errors.New(tagUnknownCommand, "no command given (try: varemara version)")
	}
	rest := args[1:]
	// These read and print: a signal ends them at once.
	switch args[0] {
	case "grows":
		return cmdGrows(rest, stdout, stderr)
	case "dev":
		return cmdDev(rest, stdout, stderr)
	case "cover":
		return cmdCover(rest, stdout, stderr)
	case "version":
		return exitOK, cmdVersion(rest, stdout)
	}
	ctx, end := newSession()
	defer func() { err = end(err) }()
	switch args[0] {
	case "build":
		return cmdBuild(ctx, rest, stderr)
	case "run":
		return cmdRun(ctx, rest, stdout, stderr)
	case "test":
		return cmdTest(ctx, rest, stdout, stderr)
	case "cant":
		return cmdCant(rest, stdout, stderr)
	case "destiny":
		return cmdDestiny(ctx, rest, stdout, stderr)
	case "manifest":
		return cmdManifest(ctx, rest, stdout, stderr)
	case "stack":
		return cmdStack(ctx, rest, stdout, stderr)
	}
	if code, ok, err := runTool(ctx, tools, args[0], rest, stdout, stderr); ok {
		return code, err
	}
	return exitError, errors.New(tagUnknownCommand, "unknown command", "command", args[0])
}

const (
	tagUnknownCommand    = "UnknownCommand"
	tagOutputWriteFailed = "OutputWriteFailed"
)
