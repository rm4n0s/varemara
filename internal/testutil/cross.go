package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/native"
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

// CrossVariants returns the ways in which every test program is also built for
// Linux on arm64, to be run by the emulator: "clang-arm64", when the variable
// VAREMARA_SYSROOT_ARM64 names a sysroot, or "cc-arm64", when VAREMARA_CC_ARM64
// names a cross compiler. Without either, and without the emulator, there is
// none, with a note in the log of the test. A machine that is linux/arm64
// itself has none: Variants builds for it.
func CrossVariants(t testing.TB) []Variant {
	t.Helper()
	if targetWords(arm64Target) == targetWords("") {
		return nil
	}
	v := Variant{Name: "clang-arm64", Flags: []string{"-backend", "c", "-target", arm64Target}, Target: arm64Target}
	if os.Getenv(build.SysrootVariable) == "" {
		cc := os.Getenv(crossCompilerVar)
		if cc == "" {
			t.Logf("neither %s nor %s is set: the test programs are not built for %s", build.SysrootVariable, crossCompilerVar, arm64Target)
			return nil
		}
		v.Name, v.Flags = "cc-arm64", append(v.Flags, "-cc", cc)
	} else if _, err := exec.LookPath("clang"); err != nil {
		t.Logf("the C compiler clang is not installed: the test programs are not built for %s", arm64Target)
		return nil
	}
	if _, err := (&build.Options{Target: arm64Target}).FindRunner("", exec.LookPath); err != nil {
		t.Logf("the test programs are not built for %s: %v", arm64Target, err)
		return nil
	}
	return []Variant{v}
}

// NativeCrossVariants returns the variant "native-arm64": the native backend for
// Linux on arm64, which needs nothing but the emulator. Without that there is none,
// with a note in the log of the test.
func NativeCrossVariants(t testing.TB) []Variant {
	t.Helper()
	if _, err := (&build.Options{Target: arm64Target}).FindRunner("", exec.LookPath); err != nil {
		t.Logf("the test programs are not built natively for %s: %v", arm64Target, err)
		return nil
	}
	return []Variant{{Name: "native-arm64", Flags: []string{"-backend", "native", "-target", arm64Target}, Native: true, Target: arm64Target}}
}

// notNativeOn returns why the native backend does not build the test program in dir
// for another processor than x86-64 yet, or "" when it does.
func notNativeOn(t testing.TB, dir string) string {
	t.Helper()
	assembly, _ := filepath.Glob(filepath.Join(dir, "*.s"))
	switch {
	case strings.Contains(strings.Join(programFlags(t, dir), " "), "-cpu"):
		return "the native backend knows no features of the processors for arm64 until step 36.7"
	case callsC(t, dir) && len(assembly) == 0:
		return "the native backend builds no program that uses C for arm64 until step 36.6"
	}
	return ""
}

// callsC reports whether a file of the program in dir declares a function of
// C.
func callsC(t testing.TB, dir string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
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

// later returns the construct for which the native backend could not build a program
// for the target yet, by what the compiler said, or "" when it was none that a later
// step brings.
func later(v Variant, said []byte) string {
	if !v.Native || v.Target == "" || !bytes.Contains(said, []byte("."+native.TagNativeNotYet+"\n")) {
		return ""
	}
	for _, construct := range []string{"a call through reflect", "os/signal"} {
		if bytes.Contains(said, []byte("construct: "+construct+"\n")) {
			return construct
		}
	}
	return ""
}

// skipLater skips the test when the compiler said what later knows.
func skipLater(t testing.TB, v Variant, said []byte) {
	t.Helper()
	if construct := later(v, said); construct != "" {
		t.Skip("the native backend has not " + construct + " for arm64 until step 36.9")
	}
}

// leftOut returns why the variant is not for the test program or the package in dir
// on the target of the variant, or "" when it is.
func leftOut(t testing.TB, v Variant, dir string) string {
	t.Helper()
	if v.Target == "" {
		return ""
	}
	if why := skippedOn(t, v.Target, dir); why != "" || !v.Native {
		return why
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

// skippedOn returns why the test program in dir is not built for the target, or
// "" when it is: its file skip-targets has the system or the processor, it has a
// file of assembly for another processor alone, or it needs a feature that no
// processor of the target has.
func skippedOn(t testing.TB, target, dir string) string {
	t.Helper()
	system, processor, _ := strings.Cut(target, "/")
	for _, line := range nonEmptyLines(readOptional(t, filepath.Join(dir, skipTargetsFile))) {
		if word, why, _ := strings.Cut(line, ":"); word == system || word == processor {
			return "the program is not for " + word + " (" + skipTargetsFile + "): " + strings.TrimSpace(why)
		}
	}
	for _, other := range []string{"amd64", "arm64"} {
		theirs, _ := filepath.Glob(filepath.Join(dir, "*_"+other+".s"))
		ours, _ := filepath.Glob(filepath.Join(dir, "*_"+processor+".s"))
		if len(theirs) > 0 && len(ours) == 0 {
			return "the program has assembly for " + other + " alone"
		}
	}
	need, _ := cpu.Parse(strings.TrimSpace(string(readOptional(t, filepath.Join(dir, cpuFile)))))
	if missing := need &^ need.On(processor); missing != 0 {
		return "the program needs a processor with " + missing.String()
	}
	return ""
}
