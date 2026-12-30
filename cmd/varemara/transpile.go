package main

import (
	"context"
	stderrors "errors"
	"flag"
	"io"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/internal/build"
)

const transpileHelp = `usage: varemara transpile -o directory [flags] [package-directory]

Export an editable, standalone CMake project. Select a package (default .)
and its modules as for build. The output must be new or empty.
Each selected .vare file has a C file listed in sources.json.
Use build -keep for compiler inputs or build -manifest for hashes and flags.

  -target os/arch    hosted C target (host by default, iOS static only)
  -tags list         comma-separated source selection tags
  -min-os version    oldest Apple system
  -android-api n     minimum Android API level
  -lib kind          static or shared library instead of an executable
  -line              add #line directives referring to the original source
  -release           optimize the generated project
  -lto               optimize across eligible release files at the final link
  -cpu list          require the specified processor features
  -no-simd           disable vector implementations

Native, freestanding, WebAssembly, checked and execution modes are unavailable.
`

func cmdTranspile(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	o := build.Options{Context: ctx, Backend: build.BackendC}
	fs := flag.NewFlagSet("transpile", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.Output, "o", "", "")
	fs.StringVar(&o.Target, "target", "", "")
	fs.StringVar(&o.MinOS, "min-os", "", "")
	fs.StringVar(&o.Lib, "lib", "", "")
	fs.BoolVar(&o.Release, "release", false, "")
	fs.BoolVar(&o.LTO, "lto", false, "")
	fs.BoolVar(&o.NoSIMD, "no-simd", false, "")
	lines := fs.Bool("line", false, "")
	tags := fs.String("tags", "", "")
	features := fs.String("cpu", "", "")
	api := fs.String("android-api", "", "")
	err := fs.Parse(args)
	if stderrors.Is(err, flag.ErrHelp) {
		if _, err := io.WriteString(stdout, transpileHelp); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		return exitOK, nil
	}
	if err != nil {
		return exitError, errors.NewErr(tagBuildUsage, err).SetMetadata("command", "transpile")
	}
	if fs.NArg() > 1 || o.Output == "" {
		return exitError, errors.New(tagTranspileUsage, "usage: varemara transpile -o directory [flags] [package-directory]")
	}
	o.Dir = fs.Arg(0)
	if err := androidFlags("transpile", *api, &o); err != nil {
		return exitError, err
	}
	if err := libraryFlags(&o); err != nil {
		return exitError, err
	}
	if *features != "" {
		if o.CPU, err = cpuFeatures(*features, o.Target); err != nil {
			return exitError, err
		}
	}
	if o.Loader.Tags, err = build.ParseTags(*tags); err != nil {
		return exitError, err
	}
	res, err := build.Transpile(o, *lines)
	if err != nil {
		return exitError, err
	}
	if res.Diags.Len() > 0 {
		res.Diags.Sort(res.Set)
		return exitDiagnostics, res.Diags.Print(stderr, res.Set)
	}
	return exitOK, nil
}

const tagTranspileUsage = "TranspileUsage"
