package main

import (
	"context"
	"io"
	"strconv"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// cmdStack runs "varemara stack [flags] [dir]" (SPEC §22.9): it prints the most stack
// that each entry of the program can use, with the deepest path, and writes no program.
// It takes the flags of build that say how the program is built, since those decide how
// large the frames are.
func cmdStack(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	opts, fs, err := buildFlags("stack", args)
	if err != nil {
		return exitError, err
	}
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara stack [flags] [dir]", "command", "stack")
	}
	opts.Dir, opts.Stack, opts.Context = fs.Arg(0), true, ctx
	res, err := build.Build(opts)
	if err != nil {
		return exitError, err
	}
	if res.Diags.Len() > 0 {
		res.Diags.Sort(res.Set)
		if err := res.Diags.Print(stderr, res.Set); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	if err := res.Stack.Print(stdout); err != nil {
		return exitError, err
	}
	return exitOK, nil
}

// stackLimit reads the number of the flag -stack-limit.
func stackLimit(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.NewErr(tagStackLimit, err).SetMetadata("stack-limit", s)
	}
	if n < 1 {
		return 0, errors.New(tagStackLimit, "-stack-limit takes a number of bytes above 0", "stack-limit", s)
	}
	return n, nil
}

const (
	// tagStackLimit is the failure to read the number of -stack-limit.
	tagStackLimit = "StackLimit"
	// tagStackSanitized is the refusal of a sanitizer together with "varemara stack"
	// or -stack-limit.
	tagStackSanitized = "StackSanitized"
)
