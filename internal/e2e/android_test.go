package e2e

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// ndkClang returns the command of the clang of Android's NDK for the target. It
// skips the test without an NDK.
func ndkClang(t *testing.T, target string) []string {
	t.Helper()
	clang, err := (&build.Options{Target: target}).CompilerPath()
	if err != nil {
		t.Skip(err)
	}
	triple := map[string]string{"android/arm64": "aarch64", "android/amd64": "x86_64"}[target]
	return []string{clang, "--target=" + triple + "-linux-android" + strconv.Itoa(build.DefaultAndroidAPI)}
}

// TestLibraryAndroid builds a shared library for Android, reads in it what the
// loader of the system asks for, and has a program of C load it on the device, call
// it from two threads, and look for what it printed in the log of the system.
// covers c: VR-3469 VR-3470 VR-3471
func TestLibraryAndroid(t *testing.T) {
	const dir = libDir + "/35.4-jni"
	compiler := testutil.BuildCompiler(t)
	for _, target := range []string{"android/arm64", "android/amd64"} {
		t.Run(target, func(t *testing.T) {
			cc := ndkClang(t, target)
			out := t.TempDir()
			library := filepath.Join(out, "libjni.so")
			cmd := exec.Command(compiler, "build", "-lib", "shared", "-target", target, "-o", library, "./jni")
			cmd.Dir, cmd.Env = dir, testutil.CompilerEnv(compiler)
			if text, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", cmd, err, text)
			}
			header, err := os.ReadFile(filepath.Join(dir, "want.h"))
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(filepath.Join(out, "jni.h")); err != nil || !bytes.Equal(got, header) {
				t.Errorf("the header is\n%s%v\nwant\n%s", got, err, header)
			}
			checkSymbols(t, shownNames(t, library), string(header))
			checkForLoader(t, library, "libjni.so", []string{"libc.so", "liblog.so"})

			program := filepath.Join(out, "program")
			args := slices.Concat(cc[1:], []string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-D_GNU_SOURCE", "-I", out, "-o", program, filepath.Join(dir, "main.c"), "-ldl"})
			if text, err := exec.Command(cc[0], args...).CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, text)
			}
			runner := testutil.Runner(t, target).With(out, false)
			number := strconv.Itoa(int(time.Now().UnixNano() % 1e9)) // of this run, in the log
			run := exec.Command("timeout", append([]string{"-k", "5", "120"}, runner.Start(program, number).Args...)...)
			run.Env = append(os.Environ(), runner.Env...)
			// Nothing of what the library printed is in the output.
			if got, err := run.CombinedOutput(); err != nil || string(got) != "42 42 142\nthreads: well, well\nend\n" {
				t.Errorf("the program of C: %v\n%s", err, got)
			}
			adb, serial := runner.Device()
			log, err := exec.Command(adb, "-s", serial, "logcat", "-d", "-v", "tag", "-s", "jni").Output()
			if err != nil {
				t.Fatal(err)
			}
			if want := "E/jni     : said " + number + " 7\nE/jni     : one line of " + number + "\n"; !strings.Contains(string(log), want) {
				t.Errorf("the log has\n%swant\n%s", log, want)
			}
		})
	}
}

// checkForLoader reads the name of the library in the file, the libraries that it
// asks for, and how its parts are aligned in memory: a system with pages of 16 KB
// loads no library with less.
func checkForLoader(t *testing.T, library, name string, needs []string) {
	t.Helper()
	f, err := elf.Open(library)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if own, err := f.DynString(elf.DT_SONAME); err != nil || !slices.Equal(own, []string{name}) {
		t.Errorf("the library is called %q, %v, want %q", own, err, name)
	}
	got, err := f.ImportedLibraries()
	slices.Sort(got)
	if err != nil || !slices.Equal(got, needs) {
		t.Errorf("the library asks for %q, %v, want %q", got, err, needs)
	}
	loaded := 0
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD {
			loaded++
			if p.Align%(16<<10) != 0 {
				t.Errorf("a part of the library is aligned for pages of %d bytes", p.Align)
			}
		}
	}
	if loaded == 0 {
		t.Error("the library has no part that is loaded")
	}
}

// TestLibrariesAndroid links the library of testdata/lib/34.5-tally into a program of
// C for Android, static and shared, and runs it on the device.
// covers c: VR-3307 VR-3313
func TestLibrariesAndroid(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	for _, target := range []string{"android/arm64", "android/amd64"} {
		for _, kind := range build.LibraryKinds() {
			t.Run(target+"/"+kind, func(t *testing.T) {
				cc := ndkClang(t, target)
				runner := testutil.Runner(t, target)
				tryLibrary(t, compiler, filepath.Join(libDir, "34.5-tally"), "tally", kind, cc, []string{"-target", target}, nil, &other{target: target, runner: runner, beside: true})
			})
		}
	}
}

// TestAndroidLayer runs the tests of a few packages with Android's C library linked into
// them and Linux below: what the runtime does by a way of its own for that library (a new
// process with fork and a pipe, struct stat, struct sigaction, the error number) is tried
// without a device. It is no test of Android.
// covers c: VR-3466 VR-3467
func TestAndroidLayer(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("a program for android/amd64 without its shared libraries runs on linux/amd64 alone")
	}
	cc := ndkClang(t, "android/amd64")
	script := filepath.Join(t.TempDir(), "static-clang")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec '"+strings.Join(cc, "' '")+"' -static -Wno-unused-command-line-argument \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	for _, pkg := range []string{"os/exec", "os/signal", "thread"} {
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("timeout", "-k", "5", "900", compiler, "test", "-target", "android/amd64", "-cc", script, "-exec", "env", filepath.Join("..", "..", "std", filepath.FromSlash(pkg)))
			cmd.Env = testutil.CompilerEnv(compiler)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
