//go:build !unix

package main

import (
	"io"
	"syscall"
)

// runProgramGroup is runProgram on a system without the process groups of Unix: a
// signal ends the compiler, and not what the program started.
func runProgramGroup(path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
	return runProgram(path, dir, args, env, stdout, stderr)
}

// endBySignal does nothing: the caller ends the compiler with the exit code for the
// signal.
func endBySignal(syscall.Signal) {}
