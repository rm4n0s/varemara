package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// macLibrary returns a function that builds the library name of the directory dir of
// testdata/lib through C for macOS, of the kind and for the processor, into the
// directory to, and returns its path. It skips the test on another machine.
func macLibrary(t *testing.T) func(dir, name, kind, processor, to string) string {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skipf("the libraries are linked by the linker of macOS, and this machine is %s", runtime.GOOS)
	}
	testutil.NeedCC(t, "clang")
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	return func(dir, name, kind, processor, to string) string {
		t.Helper()
		target := "darwin/" + processor
		library := filepath.Join(to, build.LibraryOutput(kind, name, target))
		cmd := exec.Command(compiler, "build", "-lib", kind, "-target", target, "-backend", "c", "-cc", "clang", "-o", library, "./"+name)
		cmd.Dir, cmd.Env = filepath.Join(libDir, dir), testutil.CompilerEnv(compiler)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
		return library
	}
}

// tool runs a program of the system that has to end well.
func tool(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %q: %v\n%s", name, args, err, out)
	}
}

// TestLibraryOfBothProcessors: a library for arm64 and one for x86-64 have the same
// header, and lipo makes one file of the two, with which clang builds a program of C
// for both processors.
func TestLibraryOfBothProcessors(t *testing.T) {
	library := macLibrary(t)
	const dir = "34.5-tally"
	want, err := os.ReadFile(filepath.Join(libDir, dir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile(filepath.Join(libDir, dir, "want.h"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range build.LibraryKinds() {
		t.Run(kind, func(t *testing.T) {
			out := t.TempDir()
			var parts []string
			for _, processor := range []string{"amd64", "arm64"} {
				to := filepath.Join(out, processor)
				if err := os.Mkdir(to, 0o755); err != nil {
					t.Fatal(err)
				}
				parts = append(parts, library(dir, "tally", kind, processor, to))
				got, err := os.ReadFile(filepath.Join(to, "tally.h"))
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(header) {
					t.Errorf("the header for %s is\n%swant\n%s", processor, got, header)
				}
			}
			both, program := filepath.Join(out, filepath.Base(parts[0])), filepath.Join(out, "program")
			tool(t, "lipo", append([]string{"-create", "-output", both}, parts...)...)
			tool(t, "clang", "-arch", "x86_64", "-arch", "arm64", "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", filepath.Join(out, "arm64"),
				"-o", program, filepath.Join(libDir, dir, "main.c"), both, "-Wl,-rpath,"+out)
			for processor, name := range map[string]string{"amd64": "x86_64", "arm64": "arm64"} {
				t.Run(processor, func(t *testing.T) {
					if processor == "amd64" {
						if why := hosttest.NoIntel(t); why != "" {
							t.Skip("the program was built and not run: " + why)
						}
					} else if runtime.GOARCH != "arm64" && exec.Command("arch", "-arm64", "/usr/bin/true").Run() != nil {
						t.Skip("the program was built and not run: a Mac with an Intel processor runs none for arm64")
					}
					got, err := hosttest.Timed(t, 60, "arch", "-"+name, program).CombinedOutput()
					if err != nil || string(got) != string(want) {
						t.Errorf("the program: %v, and prints\n%swant\n%s", err, got, want)
					}
				})
			}
		})
	}
}

// TestTwoLibrariesOnMac: two libraries, each with a runtime of its own, are linked into
// one program, also two static ones: neither shows more than the names of its header.
// Both have started before main.
func TestTwoLibrariesOnMac(t *testing.T) {
	library := macLibrary(t)
	const main = `#include "start.h"
#include "tally.h"
#include <stdio.h>

int main(void) {
    fprintf(stderr, "main of C\n");
    start_calls();
    tally_count(5);
    fprintf(stderr, "%d calls, %lld, %d\n", start_calls(), (long long)tally_total(), tally_add(40, 2));
    return 0;
}
`
	const want = `the variables of names
init of names
the variables of main
the first init of main
the second init of main, 0 arguments, set
main of C
hello from  1
hello from  2
2 calls, 5, 42
`
	for _, kind := range build.LibraryKinds() {
		for _, turned := range []bool{false, true} {
			name := kind
			if turned {
				name += " turned" // no comma: the path of a test's directory stands in -Wl
			}
			t.Run(name, func(t *testing.T) {
				out := t.TempDir()
				libraries := []string{
					library("34.5-start", "start", kind, runtime.GOARCH, out),
					library("34.5-tally", "tally", kind, runtime.GOARCH, out),
				}
				if turned {
					slices.Reverse(libraries)
				}
				source, program := filepath.Join(out, "main.c"), filepath.Join(out, "program")
				if err := os.WriteFile(source, []byte(main), 0o600); err != nil {
					t.Fatal(err)
				}
				tool(t, "clang", append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-I", out, "-o", program, source, "-Wl,-rpath," + out}, libraries...)...)
				cmd := hosttest.Timed(t, 60, program)
				cmd.Env = append(os.Environ(), "START_LIBRARY=set")
				got, err := cmd.CombinedOutput()
				if err != nil || string(got) != want {
					t.Errorf("the program: %v, and prints\n%swant\n%s", err, got, want)
				}
			})
		}
	}
}
