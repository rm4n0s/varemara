package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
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
// for: a line for each, with the reason behind it ("darwin: it reads /proc"). What
// only the emulator of another processor cannot do stands behind emulatorWord: a
// machine with that processor runs the program.
const skipTargetsFile = "skip-targets"

// emulatorWord is the word of skipTargetsFile for every program that an emulator runs.
const emulatorWord = "emulator"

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

// intelMac is the target of IntelVariants.
const intelMac = "darwin/amd64"

// emulated reports whether the programs for the target, which is not this machine, run
// in an emulator that lacks what a system has. Apple's translator is none: the system
// under a program for an Intel Mac is the one of the machine.
func emulated(target string) bool { return target != intelMac }

// IntelVariants returns the ways in which every test program is also built on a Mac
// with Apple's processor for one with an Intel processor, which Apple's translator
// runs (SPEC §23.1): "clang-amd64", and "clang-amd64-nosimd" for the programs with
// vectors. Any other machine has none, and neither has a Mac without the translator,
// with a note in the log of the test.
func IntelVariants(t testing.TB) []Variant {
	t.Helper()
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || missingCC("clang") != "" {
		return nil
	}
	if why := hosttest.NoIntel(t); why != "" {
		t.Logf("%s: the test programs are not built for %s", why, intelMac)
		return nil
	}
	v := Variant{Name: "clang-amd64", Flags: []string{"-backend", "c", "-cc", "clang", "-target", intelMac}, Target: intelMac}
	return []Variant{v, withoutVectors(v)}
}

// translatedNames are the features of x86-64 of the files "cpu" that Apple's translator
// can have, by the names that sysctl gives them there.
var translatedNames = map[cpu.Features]string{cpu.AES: "AES", cpu.PCLMUL: "PCLMULQDQ"}

// notTranslated says which of the features need, those of x86-64 among them, a
// processor does not have whose sysctl machdep.cpu.features says has, or returns "".
func notTranslated(need cpu.Features, has string) string {
	need = need.On("amd64")
	for feature, name := range translatedNames {
		if slices.Contains(strings.Fields(has), name) {
			need &^= feature
		}
	}
	if need == 0 {
		return ""
	}
	return "Apple's translator has no " + need.String()
}

// needTranslated returns why Apple's translator does not run the test program in dir:
// its file "cpu" has a feature that the translator lacks. It returns "" when it does.
func needTranslated(t testing.TB, dir string) string {
	t.Helper()
	list := strings.TrimSpace(string(readOptional(t, filepath.Join(dir, cpuFile))))
	if list == "" {
		return ""
	}
	need, _ := cpu.Parse(list) // needCPU fails for a name that is none
	has, err := Timed(t, 30, "arch", "-x86_64", "/usr/sbin/sysctl", "-n", "machdep.cpu.features").Output()
	if err != nil {
		return "Apple's translator does not say what its processor has: " + failure(err, nil)
	}
	return notTranslated(need, string(has))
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
	if why := notFor(t, dir, variantSystem(v)+"+"+v.Name); why != "" {
		return why
	}
	if v.Target == "" {
		return ""
	}
	if why := skippedOn(t, v.Target, dir); why != "" {
		return why
	}
	if v.Target == intelMac {
		return needTranslated(t, dir)
	}
	if !v.ofNative() {
		return ""
	}
	return notNativeOn(t, dir)
}

// Runner returns what starts a program that was built for the target, "" for
// this machine. It skips the test when there is no emulator for it.
func Runner(t testing.TB, target string) build.Runner {
	t.Helper()
	r, err := (&build.Options{Target: target}).FindRunner("", exec.LookPath)
	if err != nil {
		t.Skip(err)
	}
	return r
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

// skippedOn returns why the test program in dir is not built for the target, or
// "" when it is: its file skip-targets has the system, the processor or the emulator that
// runs programs of another machine, or it has a file of assembly for another processor alone. A feature of another kind of processor
// in its file cpu is no reason: it does nothing there (SPEC §5.4).
func skippedOn(t testing.TB, target, dir string) string {
	t.Helper()
	system, processor, _ := strings.Cut(target, "/")
	words := []string{system, processor}
	if emulated(target) {
		words = append(words, emulatorWord)
	}
	if why := notFor(t, dir, words...); why != "" {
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
