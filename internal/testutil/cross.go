package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
)

// The test programs built for another machine and run by its emulator (SPEC
// §23.5).

// arm64Target is the target of CrossVariants.
const arm64Target = "linux/arm64"

// crossCompilerVar is the variable of the environment with the command of a C
// compiler for arm64Target that knows its sysroot itself, for a machine without
// the directory that build.SysrootVariable names.
const crossCompilerVar = "VAREMARA_CC_ARM64"

// skipTargetsFile says of a test program which systems and processors it is not
// for: a line for each, with the reason behind it ("arm64: starts itself again,
// which the emulator cannot").
const skipTargetsFile = "skip-targets"

// crossCompiler returns the flags with which "varemara build" finds a C compiler for
// arm64Target, and a word for it, "clang" for the one of a sysroot or "cc" for
// the one that VAREMARA_CC_ARM64 names; "" and a reason when there is none.
func crossCompiler() (word string, flags []string, why string) {
	if os.Getenv(build.SysrootVariable) != "" {
		if _, err := exec.LookPath("clang"); err != nil {
			return "", nil, "the C compiler clang is not installed"
		}
		return "clang", nil, ""
	}
	if cc := os.Getenv(crossCompilerVar); cc != "" {
		return "cc", []string{"-cc", cc}, ""
	}
	return "", nil, "neither " + build.SysrootVariable + " nor " + crossCompilerVar + " is set"
}

// CrossC returns the command of the C compiler for Linux on arm64 with the arguments
// that it needs, and whether the emulator finds the shared libraries of what it
// builds, which only a sysroot has. It skips the test where there is none.
func CrossC(t testing.TB) (command []string, shared bool) {
	t.Helper()
	word, flags, why := crossCompiler()
	switch word {
	case "":
		t.Skip("there is no C compiler for " + arm64Target + ": " + why)
	case "cc":
		return flags[1:], false
	}
	return []string{"clang", "--target=aarch64-linux-gnu", "--sysroot=" + os.Getenv(build.SysrootVariable), "-fuse-ld=lld"}, true
}

// CrossVariants returns the ways in which every test program is also built for
// Linux on arm64, to be run by the emulator: "clang-arm64", when the variable
// VAREMARA_SYSROOT_ARM64 names a sysroot, or "cc-arm64", when VAREMARA_CC_ARM64
// names a cross compiler, and one with "-nosimd" behind it for the programs with
// vectors (Variants). Without either, and without the emulator, there is
// none, with a note in the log of the test. A machine that is linux/arm64
// itself has none: Variants builds for it.
func CrossVariants(t testing.TB) []Variant {
	t.Helper()
	if targetWords(arm64Target) == targetWords("") {
		return nil
	}
	word, flags, why := crossCompiler()
	if word == "" {
		t.Logf("%s: the test programs are not built through C for %s", why, arm64Target)
		return nil
	}
	v := Variant{Name: word + "-arm64", Flags: append([]string{"-backend", "c", "-target", arm64Target}, flags...), Target: arm64Target}
	if _, err := (&build.Options{Target: arm64Target}).FindRunner("", exec.LookPath); err != nil {
		t.Logf("the test programs are not built for %s: %v", arm64Target, err)
		return nil
	}
	return []Variant{v, withoutVectors(v)}
}

// withoutVectors is the variant v with -no-simd, for the programs with vectors.
func withoutVectors(v Variant) Variant {
	v.Name, v.Flags, v.Vectors = v.Name+"-nosimd", append(slices.Clone(v.Flags), "-no-simd"), true
	return v
}

// NativeCrossVariants returns the variant "native-arm64": the native backend for
// Linux on arm64, which needs nothing but the emulator, and a C compiler for a
// program that uses C, and "native-arm64-nosimd" with -no-simd, for the programs with
// vectors. Where there is such a compiler (CrossVariants), there is
// "native-libc-arm64" too, with the C library under the runtime. Without the
// emulator there is none, with a note in the log of the test.
func NativeCrossVariants(t testing.TB) []Variant {
	t.Helper()
	if _, err := (&build.Options{Target: arm64Target}).FindRunner("", exec.LookPath); err != nil {
		t.Logf("the test programs are not built natively for %s: %v", arm64Target, err)
		return nil
	}
	word, cc, _ := crossCompiler()
	flags := append([]string{"-backend", "native", "-target", arm64Target}, cc...)
	v := Variant{Name: "native-arm64", Flags: flags, Native: true, Target: arm64Target}
	list := []Variant{v, withoutVectors(v)}
	if word != "" {
		list = append(list, Variant{Name: nativeLibc + "-arm64", Flags: append(slices.Clone(flags), "-layer", "libc"), Target: arm64Target})
	}
	return list
}

// notNativeOn returns why the native backend does not build the test program in dir
// for another processor than x86-64 yet, or "" when it does.
func notNativeOn(t testing.TB, dir string) string {
	t.Helper()
	if assembly, _ := filepath.Glob(filepath.Join(dir, "*.s")); callsC(t, dir) && len(assembly) == 0 {
		if word, _, why := crossCompiler(); word == "" {
			return "the program uses C, and there is no C compiler for arm64: " + why
		}
	}
	return ""
}

// callsC reports whether a file of the program in dir declares a function of
// C. What the tests of a package read, in testdata, is no part of the program.
func callsC(t testing.TB, dir string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "testdata" && path != dir {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || filepath.Ext(path) != ".vare" {
			return err
		}
		data, err := os.ReadFile(path)
		found = found || bytes.Contains(data, []byte("\n//vare:extern"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// LeftOut returns why the variant is not for the test program or the package in dir
// on the target of the variant, or "" when it is.
func LeftOut(t testing.TB, v Variant, dir string) string {
	t.Helper()
	if v.Target == "" {
		return ""
	}
	if why := skippedOn(t, v.Target, dir); why != "" || !v.ofNative() {
		return why
	}
	return notNativeOn(t, dir)
}

// skipWasmFile says of a test program that it is not built for WebAssembly, with the
// reason in its one line: it starts a thread, or it has a constant that no int of 32
// bits holds. Of a package with tests it may name some, "TestA TestB: they start
// threads": the others run.
const skipWasmFile = "skip-wasm"

// WasmVariants returns the way in which every test program is also built for WASI
// (SPEC §23.1), "wasm", to be run by wasmtime or by node; none, with a note in the
// log of the test, on a machine without clang, wasm-ld or something that runs a
// module.
func WasmVariants(t testing.TB) []Variant {
	t.Helper()
	for _, name := range []string{"clang", "wasm-ld"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Logf("%s is not installed: the test programs are not built for %s", name, build.TargetWasi)
			return nil
		}
	}
	if _, err := (&build.Options{Target: build.TargetWasi}).FindRunner("", exec.LookPath); err != nil {
		t.Logf("the test programs are not built for %s: %v", build.TargetWasi, err)
		return nil
	}
	return []Variant{{Name: "wasm", Flags: []string{"-target", build.TargetWasi}, Target: build.TargetWasi}}
}

// WasmStrictVariants returns the variant of WasmVariants with -strict-c (SPEC §22.11).
func WasmStrictVariants(t testing.TB) []Variant {
	t.Helper()
	list := WasmVariants(t)
	for i := range list {
		list[i].Name, list[i].Strict = "wasm-strict", true
		list[i].Flags = append(list[i].Flags, "-strict-c")
	}
	return list
}

// WasmCheckedVariants returns the variant of WasmVariants in the checked mode, which a
// module has through C alone (SPEC §22.4).
func WasmCheckedVariants(t testing.TB) []Variant {
	t.Helper()
	list := WasmVariants(t)
	for i := range list {
		list[i].Name, list[i].Checked = "wasm-checked", true
		list[i].Flags = append(list[i].Flags, "-backend", "c", "-checked")
	}
	return list
}

// Runner returns what starts a program that was built for the target, "" for
// this machine, and for a module of WebAssembly opens the directories that
// build.HostDirs names besides the current one. It skips the test when there is no emulator for it.
func Runner(t testing.TB, target string) build.Runner {
	t.Helper()
	r, err := (&build.Options{Target: target}).FindRunner("", exec.LookPath)
	if err != nil {
		t.Skip(err)
	}
	return r.Opens(build.HostDirs()...)
}

// targetWords is the target with "" for this machine as its words.
func targetWords(target string) string {
	of, err := build.ParseTarget(target)
	if err != nil {
		return ""
	}
	return of.String()
}

// notFor returns what the file skip-targets of the test program in dir says of the first
// of the words that it has, or "" when it has none of them.
func notFor(t testing.TB, dir string, words ...string) string {
	t.Helper()
	for _, line := range nonEmptyLines(readOptional(t, filepath.Join(dir, skipTargetsFile))) {
		if word, why, _ := strings.Cut(line, ":"); slices.Contains(words, word) {
			return "the program is not for " + word + " (" + skipTargetsFile + "): " + strings.TrimSpace(why)
		}
	}
	return ""
}

// skipWasm returns what skipWasmFile of the directory says: the tests that are left out,
// none when it is for the whole program, and the reason, "" without the file.
func skipWasm(t testing.TB, dir string) (names []string, why string) {
	t.Helper()
	why = strings.TrimSpace(string(readOptional(t, filepath.Join(dir, skipWasmFile))))
	if list, reason, ok := strings.Cut(why, ": "); ok && testNames.MatchString(list) {
		return strings.Fields(list), reason
	}
	return nil, why
}

// testNames matches the names of tests, with a space between them.
var testNames = regexp.MustCompile(`^Test\w+( Test\w+)*$`)

// skippedOn returns why the test program in dir is not built for the target, or
// "" when it is: its file skip-targets has the system or the processor, or it has a
// file of assembly for another processor alone. A feature of another kind of processor
// in its file cpu is no reason: it does nothing there (SPEC §5.4).
func skippedOn(t testing.TB, target, dir string) string {
	t.Helper()
	system, processor, _ := strings.Cut(target, "/")
	if processor == "wasm32" {
		if names, why := skipWasm(t, dir); why != "" && len(names) == 0 {
			return "the program is not for WebAssembly (" + skipWasmFile + "): " + why
		}
	}
	if why := notFor(t, dir, system, processor); why != "" {
		return why
	}
	for _, other := range []string{"amd64", "arm64"} {
		theirs, _ := filepath.Glob(filepath.Join(dir, "*_"+other+".s"))
		ours, _ := filepath.Glob(filepath.Join(dir, "*_"+processor+".s"))
		if len(theirs) > 0 && len(ours) == 0 {
			return "the program has assembly for " + other + " alone"
		}
	}
	return ""
}
