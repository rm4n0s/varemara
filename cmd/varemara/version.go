package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/std"
)

// What scripts/build.sh gives the linker (-X): its own name, the commit that the
// compiler was built from, and "yes" or "no" for whether a file differed from it.
// Nothing assigns to them, and they are empty in a compiler that another command
// built.
var builtBy, commit, changes string

// A stamp is what a compiler knows about how it was built (SPEC §22.12).
type stamp struct {
	builtBy, commit, changes string
	info                     *debug.BuildInfo // nil when Go wrote none
}

// builtStamp returns the stamp of the compiler that runs.
func builtStamp() stamp {
	s := stamp{builtBy: builtBy, commit: commit, changes: changes}
	if info, ok := debug.ReadBuildInfo(); ok {
		s.info = info
	}
	return s
}

// revision says which commit the compiler was built from, and whether the files
// were those of the commit.
func (s stamp) revision() string {
	switch {
	case s.builtBy == "":
		return "unknown (not built by scripts/build.sh)"
	case s.commit == "":
		return "unknown (not built in a git repository)"
	case s.changes == "no":
		return s.commit + " (no changes)"
	}
	return s.commit + " (with changes)"
}

// goVersion returns the version of the Go toolchain that built the compiler.
func (s stamp) goVersion() string {
	if s.info == nil {
		return runtime.Version()
	}
	return s.info.GoVersion
}

// toolchain says which Go toolchain built the compiler, for which machine, and
// with which settings.
func (s stamp) toolchain() string {
	if s.info == nil {
		return s.goVersion() + " " + runtime.GOOS + "/" + runtime.GOARCH
	}
	set := map[string]string{}
	for _, v := range s.info.Settings {
		set[v.Key] = v.Value
	}
	text := s.goVersion() + " " + set["GOOS"] + "/" + set["GOARCH"]
	if set["-trimpath"] == "true" {
		text += ", -trimpath"
	}
	for _, v := range s.info.Settings {
		switch v.Key {
		case "-buildmode", "-compiler", "-trimpath", "GOOS", "GOARCH", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS":
			// What every build has, and what only a build with cgo reads.
		case "GOAMD64", "GOARM64":
			if v.Value != "v1" && v.Value != "v8.0" {
				text += ", " + v.Key + "=" + v.Value
			}
		default:
			if !strings.HasPrefix(v.Key, "vcs") {
				text += ", " + v.Key + "=" + v.Value
			}
		}
	}
	return text
}

func versionLine(v string) string { return "varemara " + v + "\n" }

// shortVersion prints just the release identifier without inspecting the host.
func shortVersion(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return errors.New(tagVersionUsage, "usage: varemara --version")
	}
	if _, err := io.WriteString(stdout, versionLine(version)); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

// cmdVersion runs "varemara version [-v | -targets]": the version and the backends, or
// with -targets a line for each target that says what builds it on this machine, or
// what is missing for it (SPEC §23.1); and
// with -v what built the compiler: the commit, the Go toolchain with its settings,
// the hash of the file that runs, and that of the library inside it (std.Hash).
// It fails with VersionUsage for any other argument, with CompilerUnreadable when
// the file cannot be read, and with OutputWriteFailed.
func cmdVersion(args []string, stdout io.Writer) error {
	targets := len(args) == 1 && args[0] == "-targets"
	if len(args) > 1 || len(args) == 1 && args[0] != "-v" && !targets {
		return errors.New(tagVersionUsage, "usage: varemara version [-v | -targets]")
	}
	if targets {
		if _, err := io.WriteString(stdout, strings.Join(build.TargetLines(exec.LookPath), "\n")+"\n"); err != nil {
			return errors.NewErr(tagOutputWriteFailed, err)
		}
		return nil
	}
	text := versionLine(version)
	if len(args) == 1 {
		compiler, err := os.Executable()
		if err != nil {
			return errors.NewErr(build.TagCompilerUnreadable, err)
		}
		file, err := build.CompilerHash(compiler)
		if err != nil {
			return err
		}
		library, err := std.Hash(std.FS)
		if err != nil {
			return err
		}
		s := builtStamp()
		text += "commit: " + s.revision() + "\n" +
			"built with: " + s.toolchain() + "\n" +
			"this file: sha256 " + file + "\n" +
			"library: sha256 " + library + " (std, inside the compiler)\n"
	}
	text += fmt.Sprintf("backends and their targets:\n  native: %s\n  c (through gcc or clang): %s, freestanding/amd64\n",
		strings.Join(build.NativeTargets(), ", "), runtime.GOOS+"/"+runtime.GOARCH)
	if _, err := io.WriteString(stdout, text); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

const tagVersionUsage = "VersionUsage"
