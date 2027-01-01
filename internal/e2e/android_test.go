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

// androidLibraries lists every backend that can produce an Android library.
var androidLibraries = []struct{ target, backend string }{
	{"android/arm64", "c"},
	{"android/arm64", "native"},
	{"android/amd64", "c"},
}

// TestLibraryAndroid builds a shared library for Android, reads in it what the
// loader of the system asks for, and has a program of C load it on the device, call
// it from two threads, and look for what it printed in the log of the system.
// covers c: VR-3469 VR-3470 VR-3471
func TestLibraryAndroid(t *testing.T) {
	const dir = libDir + "/35.4-jni"
	compiler := testutil.BuildCompiler(t)
	for _, tc := range androidLibraries {
		target := tc.target
		t.Run(target+"/"+tc.backend, func(t *testing.T) {
			cc := ndkClang(t, target)
			out := t.TempDir()
			library := filepath.Join(out, "libjni.so")
			cmd := exec.Command(compiler, "build", "-lib", "shared", "-target", target, "-backend", tc.backend, "-o", library, "./jni")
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
	for _, tc := range androidLibraries {
		target := tc.target
		for _, kind := range build.LibraryKinds() {
			t.Run(target+"/"+tc.backend+"/"+kind, func(t *testing.T) {
				cc := ndkClang(t, target)
				runner := testutil.Runner(t, target)
				tryLibrary(t, compiler, filepath.Join(libDir, "34.5-tally"), "tally", kind, cc, []string{"-target", target, "-backend", tc.backend}, nil, &other{target: target, runner: runner, beside: true})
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
			// This binary runs on Linux, where Android's default
			// /data/local/tmp may not exist.
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+t.TempDir())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

// TestExampleAndroid runs build.sh of examples/android on a copy of the example, without
// Gradle: it builds the libraries for both processors and says that the app is not
// built. Then a class of Java calls them on the device, in the virtual machine of
// Android: jni.c and examples/applib are tried without an app, which is no package
// that somebody signs.
// covers c: VR-3471
func TestExampleAndroid(t *testing.T) {
	cc := ndkClang(t, "android/arm64")
	compiler := testutil.BuildCompiler(t)
	for _, backend := range []string{"c", "native"} {
		t.Run(backend, func(t *testing.T) { tryAndroidApp(t, compiler, cc, backend) })
	}
}

func tryAndroidApp(t *testing.T, compiler string, cc []string, backend string) {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"applib", "android"} {
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS(filepath.Join("..", "..", "examples", name))); err != nil {
			t.Fatal(err)
		}
	}
	// (The libraries of a build by hand are not those of this one.)
	libs := filepath.Join(root, "android", "app", "src", "main", "jniLibs")
	if err := os.RemoveAll(libs); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "vare.mod"), []byte("module example.org/copy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join(root, "android", "build.sh"))
	// Without an SDK there is no app, whether Gradle is here or not.
	ndk := filepath.Join(filepath.Dir(cc[0]), "..", "..", "..", "..", "..")
	cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+compiler, "VAREMARA_ANDROID_ARM64="+backend, build.SDKVariable+"=", build.NDKVariable+"="+filepath.Clean(ndk))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build.sh: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "build.sh: the libraries are built. The app is not: ") {
		t.Errorf("build.sh says\n%s", out)
	}
	for _, abi := range []string{"arm64-v8a", "x86_64"} {
		checkForLoader(t, filepath.Join(libs, abi, "libapplib.so"), "libapplib.so", []string{"libc.so", "liblog.so"})
		checkForLoader(t, filepath.Join(libs, abi, "libapplibjni.so"), "libapplibjni.so", []string{"libapplib.so", "libc.so"})
	}

	// Java, compiled for Android's machine.
	const java = "../../testdata/e2e/android-java"
	d8, err := filepath.Glob(filepath.Join(os.Getenv(build.SDKVariable), "build-tools", "*", "d8"))
	if _, look := exec.LookPath("javac"); err != nil || len(d8) == 0 || look != nil {
		t.Skip("javac or d8 of Android's build tools is not installed: the libraries are built, and nothing calls them")
	}
	work := t.TempDir()
	sources, err := filepath.Glob(filepath.Join(java, "org", "varemara", "example", "*.java"))
	if err != nil {
		t.Fatal(err)
	}
	run := func(name string, args ...string) string {
		t.Helper()
		out, err := exec.Command("timeout", append([]string{"-k", "5", "600", name}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	run("javac", append([]string{"--release", "11", "-d", work}, sources...)...)
	classes, err := filepath.Glob(filepath.Join(work, "org", "varemara", "example", "*.class"))
	if err != nil {
		t.Fatal(err)
	}
	run(d8[len(d8)-1], append([]string{"--min-api", strconv.Itoa(build.DefaultAndroidAPI), "--output", work}, classes...)...)

	// The virtual machine is for the processor of the device itself.
	target, abi := "", ""
	for _, v := range testutil.AndroidVariants(t) {
		if v.OnDevice() && !v.Native {
			runner := testutil.Runner(t, v.Target)
			adb, serial := runner.Device()
			own := strings.TrimSpace(run(adb, "-s", serial, "shell", "getprop ro.product.cpu.abi"))
			if own == map[string]string{"android/arm64": "arm64-v8a", "android/amd64": "x86_64"}[v.Target] {
				target, abi = v.Target, own
			}
		}
	}
	if backend == "native" && target != "android/arm64" {
		t.Skip("the native library was built, but the Java caller needs an arm64 device")
	}
	if target == "" {
		t.Skip("there is no device in adb devices: the libraries are built, and nothing calls them")
	}
	adb, serial := testutil.Runner(t, target).Device()
	there := "/data/local/tmp/vare-java-" + strconv.Itoa(os.Getpid())
	defer func() { _ = exec.Command(adb, "-s", serial, "shell", "rm -rf "+there).Run() }()
	run(adb, "-s", serial, "shell", "mkdir -p "+there)
	for _, file := range []string{filepath.Join(work, "classes.dex"), filepath.Join(libs, abi, "libapplib.so"), filepath.Join(libs, abi, "libapplibjni.so")} {
		run(adb, "-s", serial, "push", file, there+"/")
	}
	got := run(adb, "-s", serial, "shell", "cd "+there+" && CLASSPATH="+there+"/classes.dex LD_LIBRARY_PATH="+there+" app_process -Dapplib.dir="+there+" /system/bin org.varemara.example.Main")
	want, err := os.ReadFile(filepath.Join(java, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the class of Java prints\n%swant\n%s", got, want)
	}
}
