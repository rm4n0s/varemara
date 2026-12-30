package main

import (
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// The evidence of the tests (SPEC §28.3). "varemara test -evidence file"
// builds the program of the tests so that it writes which test ran, which
// case of which test, how each ended and what each did into its file
// descriptor 3, and runs it with the file open there: the output, the
// arguments and the environment of the program are those of every other
// run. The stream is for the tool routes (SPEC §28.4), which reads it;
// std/runtime/evidence_hosted.vare has its format. "-evidence-limit n"
// keeps at most n records of what the tests did (0 for no limit), and counts
// those that it leaves out. With dir/... the flag names a directory, which
// gets the stream of each package in a file of its own (evidenceFile).

// evidenceArgs reads -evidence and -evidence-limit, and returns the path of
// -evidence, "" without it. With it, opts builds the program that writes the
// stream.
func evidenceArgs(fs *flag.FlagSet, opts *build.Options) (string, error) {
	path := fs.Lookup("evidence").Value.String()
	limitText := fs.Lookup("evidence-limit").Value.String()
	if path == "" {
		if limitText != "" {
			return "", errors.New(tagBuildUsage, "-evidence-limit is the limit of the stream of -evidence, which was not given", "command", "test")
		}
		return "", nil
	}
	limit := build.DefaultEvidenceLimit
	if limitText != "" {
		n, err := strconv.Atoi(limitText)
		if err != nil || n < 0 {
			return "", errors.New(tagEvidenceLimit, "-evidence-limit takes a decimal integer from 0, which is no limit", "command", "test", "evidence-limit", limitText)
		}
		limit = n
	}
	opts.Loader.Evidence = &build.Evidence{Limit: limit, Build: evidenceBuildLine(*opts)}
	return path, nil
}

// evidenceBuildLine returns the line "build" of the stream without its name:
// the version of the compiler, the target, the backend and the options that
// change what the program does or how it is checked. It has no path of the
// machine.
func evidenceBuildLine(opts build.Options) string {
	target := opts.Target
	if target == "" {
		target = runtime.GOOS + "/" + runtime.GOARCH
	}
	words := []string{version, target, opts.ChooseBackend()}
	for _, f := range []struct {
		name string
		set  bool
	}{{"release", opts.Release}, {"sanitize", opts.Sanitize}, {"sanitize-threads", opts.Threads}, {"no-bounds-check", opts.NoBoundsCheck}, {"no-simd", opts.NoSIMD}} {
		if f.set {
			words = append(words, f.name)
		}
	}
	if names := opts.CPU.Names(); len(names) > 0 {
		words = append(words, "cpu="+strings.Join(names, ","))
	}
	if len(opts.Loader.Tags) > 0 {
		words = append(words, "tags="+strings.Join(opts.Loader.Tags, ","))
	}
	return strings.Join(words, " ")
}

// evidenceFile returns the file of the stream of the package with the import
// path given, in the directory dir: the path with "%" written "%25" and "/"
// written "%2f", and ".evidence" behind it.
func evidenceFile(dir, importPath string) string {
	name := strings.ReplaceAll(importPath, "%", "%25")
	name = strings.ReplaceAll(name, "/", "%2f")
	return filepath.Join(dir, name+".evidence")
}

// runTests runs the program of the tests as runProgram does; with evidence,
// the path of a file, it makes the file, empty, and gives it to the program
// as its file descriptor 3; the file gets its name when the program has ended. A
// program that ends in the middle of its tests leaves the stream that it wrote
// until then, without its line "done".
func runTests(ctx context.Context, runner build.Runner, path, dir string, args, env []string, evidence string, stdout, stderr io.Writer) (int, error) {
	runner = runner.With(dir, evidence != "", writtenFiles(args, env)...)
	if evidence == "" {
		return runProgramWith(ctx, runner, path, dir, args, env, nil, stdout, stderr)
	}
	out := build.NewOutput(evidence)
	defer out.Discard()
	f, err := out.Create(tagEvidenceFile)
	if err != nil {
		return exitError, err
	}
	code, err := runProgramWith(ctx, runner, path, dir, args, env, []*os.File{f}, stdout, stderr)
	if cerr := f.Close(); cerr != nil && err == nil {
		return exitError, errors.NewErr(tagEvidenceFile, cerr).SetMetadata("file", evidence)
	}
	if err != nil {
		return code, err
	}
	return code, out.Commit(tagEvidenceFile)
}

// writtenFiles returns the files that the program of the tests writes: those of
// its arguments -cpuprofile and -memprofile, and the one with the profile of its
// counters.
func writtenFiles(args, env []string) []string {
	var files []string
	for i, arg := range args {
		if (arg == "-cpuprofile" || arg == "-memprofile") && i+1 < len(args) {
			files = append(files, args[i+1])
		}
	}
	for _, v := range env {
		if file, ok := strings.CutPrefix(v, coverFileVariable+"="); ok {
			files = append(files, file)
		}
	}
	return files
}

const (
	// tagEvidenceLimit is the tag of an -evidence-limit that is no number from 0.
	tagEvidenceLimit = "EvidenceLimit"
	// tagEvidenceFile is the tag of the file of -evidence that cannot be made or closed.
	tagEvidenceFile = "EvidenceFile"
	// tagEvidenceDir is the tag of the directory of -evidence with dir/... that cannot be made.
	tagEvidenceDir = "EvidenceDir"
)
