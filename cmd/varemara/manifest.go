package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// The manifest of a build (SPEC §22.12): "varemara build -manifest <file>" writes
// it, and "varemara manifest check <file>" builds again and says what differs.

// silentFlags are the flags of build that change nothing of what is written: a
// manifest does not have them.
var silentFlags = map[string]bool{"j": true, "manifest": true, "v": true, "timings": true, "no-cache": true, "cache": true}

// pathFlags are the flags of build whose value is a path, which a manifest has
// from the directory of the module (build.Result.Named).
var pathFlags = map[string]bool{"o": true, "keep": true, "flow": true, "sysroot": true, "ndk": true, "validator": true}

// manifestCommand returns the command that makes the build again, as its manifest
// has it: "build", the flags in the order of their names, and the package. A flag
// is as it was given, but for the ones of silentFlags; the backend, the C
// compiler that ran and the output are named when the flags left them open, and
// the features of "-cpu native" are named one by one, so that the command does not
// depend on the machine. The API level of a program for Android is named too when it
// is the one of a build without -android-api. A validator, a sysroot and an NDK that
// do not lie in the module are not named.
func manifestCommand(fs *flag.FlagSet, opts build.Options, res *build.Result) []string {
	flags := map[string]string{"backend": opts.Backend, "o": opts.Output}
	if cc := res.CC(); cc != "" {
		flags["cc"] = cc
	}
	if strings.HasPrefix(opts.Target, "android/") {
		flags["android-api"] = strconv.Itoa(build.DefaultAndroidAPI)
	}
	switches := map[string]bool{}
	fs.Visit(func(f *flag.Flag) {
		b, isSwitch := f.Value.(interface{ IsBoolFlag() bool })
		switch {
		case silentFlags[f.Name]:
		case isSwitch && b.IsBoolFlag():
			switches[f.Name] = f.Value.String() == "true"
		default:
			flags[f.Name] = f.Value.String()
		}
	})
	for _, name := range []string{"sysroot", "ndk", "validator"} {
		// Another machine has its validator beside its compiler, and the hash of this
		// one says whether they are the same; and it has the files of another system
		// where VAREMARA_SYSROOT_ARM64 and ANDROID_NDK_HOME say.
		if place := flags[name]; place != "" && !res.InModule(place) {
			delete(flags, name)
		}
	}
	if flags["cpu"] == "native" {
		flags["cpu"] = strings.Join(opts.CPU.Names(), ",")
		if flags["cpu"] == "" {
			delete(flags, "cpu")
		}
	}
	command := []string{"build"}
	names := []string{}
	for name := range flags {
		names = append(names, name)
	}
	for name, on := range switches {
		if on {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		command = append(command, "-"+name)
		value, has := flags[name]
		if !has {
			continue
		}
		if pathFlags[name] || name == "cc" && strings.Contains(value, "/") {
			value = res.Named(value)
		}
		command = append(command, value)
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	if dir = res.Named(dir); dir != "." {
		dir = "./" + dir
	}
	return append(command, dir)
}

// manifestCompiler returns the compiler that runs, as a manifest has it. It fails
// with the tags of build.CompilerHash and std.Hash.
func manifestCompiler() (build.ManifestCompiler, error) {
	compiler, err := os.Executable()
	if err != nil {
		return build.ManifestCompiler{}, errors.NewErr(build.TagCompilerUnreadable, err)
	}
	file, err := build.CompilerHash(compiler)
	if err != nil {
		return build.ManifestCompiler{}, err
	}
	library, err := std.Hash(std.FS)
	if err != nil {
		return build.ManifestCompiler{}, err
	}
	s := builtStamp()
	return build.ManifestCompiler{Commit: s.revision(), Go: s.goVersion(), Library: library, SHA256: file, Version: version}, nil
}

// buildManifest returns the manifest of the build with the options that gave res.
// It fails with the tags of manifestCompiler and of build.Result.Manifest.
func buildManifest(fs *flag.FlagSet, opts build.Options, res *build.Result) (*build.Manifest, error) {
	compiler, err := manifestCompiler()
	if err != nil {
		return nil, err
	}
	return res.Manifest(opts, manifestCommand(fs, opts, res), compiler)
}

// cmdManifest runs "varemara manifest check <file>" in the module of the program
// that the manifest is of: it builds again, with the command of the manifest and
// into a temporary directory, and writes a line for each part of the build whose
// hash is another one (build.Manifest.Differences). The exit code is
// exitDiagnostics when it wrote a line, when the program has a mistake now, or
// when the validator does not show all of it. It fails with ManifestUsage, with the tags of build.ReadManifest, and with those
// of a build.
func cmdManifest(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	if len(args) != 2 || args[0] != "check" {
		return exitError, errors.New(tagManifestUsage, "usage: varemara manifest check <file>")
	}
	was, err := build.ReadManifest(args[1])
	if err != nil {
		return exitError, err
	}
	opts, fs, err := buildFlags("build", was.Command[1:])
	if err != nil {
		return exitError, err
	}
	if fs.NArg() != 1 {
		return exitError, errors.New(tagManifestUsage, "the command of the manifest does not name one package", "file", args[1])
	}
	mod, err := build.FindModule(".", source.NewSet(), &source.Diagnostics{})
	if err != nil {
		return exitError, err
	}
	work, err := os.MkdirTemp("", "varemara-manifest-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()

	again := opts
	again.Context = ctx
	again.Dir = filepath.Join(mod.Dir, filepath.FromSlash(fs.Arg(0)))
	if strings.Contains(opts.CC, "/") {
		again.CC = filepath.Join(mod.Dir, filepath.FromSlash(opts.CC))
	}
	fs.Visit(func(f *flag.Flag) { // one that the command does not name lies beside the compiler
		switch f.Name {
		case "sysroot":
			again.Sysroot = filepath.Join(mod.Dir, filepath.FromSlash(opts.Sysroot))
		case "ndk":
			again.NDK = filepath.Join(mod.Dir, filepath.FromSlash(opts.NDK))
		case "validator":
			again.Validator = filepath.Join(mod.Dir, filepath.FromSlash(opts.Validator))
		}
	})
	// The outputs have their places below work, which take the place of the
	// module.
	again.Output = filepath.Join(work, filepath.FromSlash(opts.Output))
	if err := os.MkdirAll(filepath.Dir(again.Output), 0o755); err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	if opts.Keep != "" {
		again.Keep = filepath.Join(work, filepath.FromSlash(opts.Keep))
	}
	if opts.Flow != "" {
		again.Flow = filepath.Join(work, filepath.FromSlash(opts.Flow))
		if err := os.MkdirAll(filepath.Dir(again.Flow), 0o755); err != nil {
			return exitError, errors.NewErr(build.TagWorkDirFailed, err)
		}
	}
	again.Manifest, again.Cache = true, ""

	again.ManifestRoot = work

	res, buildErr := build.Build(again)
	now, err := buildManifest(fs, again, res)
	if err != nil {
		return exitError, err
	}
	notShown := res.Validation != nil && !res.Validation.Shown()
	differences := was.Differences(now, buildErr == nil && res.Diags.Len() == 0 && !notShown)
	for _, line := range differences {
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
	}
	if buildErr != nil {
		return exitError, buildErr
	}
	if res.Diags.Len() > 0 {
		res.Diags.Sort(res.Set)
		if err := res.Diags.Print(stderr, res.Set); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	if notShown {
		if err := sayNotShown(stderr, res.Validation); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	if len(differences) > 0 {
		return exitDiagnostics, nil
	}
	return exitOK, nil
}

const tagManifestUsage = "ManifestUsage"
