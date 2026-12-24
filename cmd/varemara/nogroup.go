//go:build !unix

package main

import (
	"context"
	"io"
)

// runProgramGroup is runProgram on a system without the process groups of Unix: a
// signal ends the compiler, and not what the program started.
func runProgramGroup(ctx context.Context, path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
	return runProgram(ctx, path, dir, args, env, stdout, stderr)
}
