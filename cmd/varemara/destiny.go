package main

import (
	"io"
	"os"
	"path/filepath"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// destinyPath is the import path of the command that reads recordings, a
// program of the standard library.
const destinyPath = "destiny/cmd/destiny"

// cmdDestiny runs "varemara destiny <args>" (SPEC §16.1): the command that
// prints what is in a recording. It is written in Varemara and is a part of
// the library inside the compiler. The first call builds it and leaves it in
// the cache of the user, and later ones take it from there; a compiler with
// another library builds its own. Where the cache cannot be written, every
// call builds the program, which takes a second or two.
//
// All arguments are those of the program, its streams are the ones given,
// and its exit code is the one returned. It fails with the tag WorkDirFailed
// when there is no temporary directory for the program, and with the tags of
// build.Build and of runProgram.
func cmdDestiny(args []string, stdout, stderr io.Writer) (int, error) {
	// A signal that ends the compiler leaves the directory behind no more
	// than the end of the command does.
	watch := watchSignals()
	defer watch.stop()
	work, err := watch.tempDir("varemara-destiny-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	opts := build.Options{Dir: destinyPath, Library: true, Output: filepath.Join(work, "destiny"), Cache: build.UserCache(), TempDir: work}
	if _, code, err := runBuild(opts, false, stderr); err != nil || code != exitOK {
		return code, err
	}
	return runProgram(opts.Output, "", args, nil, stdout, stderr)
}
