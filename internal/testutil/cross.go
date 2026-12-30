package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// The test programs built for another machine and run by its emulator (SPEC
// §23.5).

// The targets of crossMachines.
const (
	arm64Target   = "linux/arm64"
	riscv64Target = "linux/riscv64"
)

// crossCompilerVar is the variable of the environment with the command of a C
// compiler for arm64Target that knows its sysroot itself, for a machine without
// the directory that build.SysrootVariable names, and crossCompilerVarRISCV64 the one
// for riscv64Target.
const (
	crossCompilerVar        = "VAREMARA_CC_ARM64"
	crossCompilerVarRISCV64 = "VAREMARA_CC_RISCV64"
)

// A crossMachine is another machine that the test programs are built for.
type crossMachine struct {
	target  string // as -target names it
	short   string // what the names of its variants end in: "clang-arm64"
	sysroot string // the variable of the environment with a sysroot for clang; "" when the target has none
	cc      string // the variable with the command of a cross compiler
	triple  string // the target as clang names it
	own     string // the cross compiler that is used without either, for a target that has one of its own
}

// crossMachines are the machines of CrossVariants.
var crossMachines = []crossMachine{
	{arm64Target, "arm64", build.SysrootVariable, crossCompilerVar, "aarch64-linux-gnu", ""},
	{riscv64Target, "riscv64", build.SysrootVariableRISCV64, crossCompilerVarRISCV64, "riscv64-linux-gnu", ""},
	{windowsTarget, "windows", "", "VAREMARA_CC_WINDOWS", "x86_64-w64-windows-gnu", mingwCC},
}

// skipTargetsFile says of a test program which systems and processors it is not
// for: a line for each, with the reason behind it ("darwin: it reads /proc"). What
// only the emulator of another processor cannot do stands behind emulatorWord: a
// machine with that processor runs the program.
const skipTargetsFile = "skip-targets"

const emulatorWord = "emulator"

// targetWordsKnown are the systems and the processors that a line of
// skipTargetsFile can name, those of the milestones to come too.
var targetWordsKnown = []string{"linux", "android", "darwin", "ios", "windows", "wasip1", "js", "amd64", "arm64", "riscv64", "wasm32", emulatorWord}

// assembledFor are the processors that a test program can have assembly for.
var assembledFor = []string{"amd64", "arm64", "riscv64"}

// crossMachineOf returns the row of the target in crossMachines.
func crossMachineOf(t testing.TB, target string) crossMachine {
	t.Helper()
	i := slices.IndexFunc(crossMachines, func(m crossMachine) bool { return m.target == target })
	if i < 0 {
		t.Fatalf("%s is no target of crossMachines", target)
	}
	return crossMachines[i]
}

// compiler returns the flags with which "varemara build" finds a C compiler for
// the machine, and a word for it, "clang" for the one of a sysroot or "cc" for
// the one that the variable names or that the target has of its own; "" and a reason
// when there is none.
func (m crossMachine) compiler() (word string, flags []string, why string) {
	if m.sysroot != "" && os.Getenv(m.sysroot) != "" {
		if _, err := exec.LookPath("clang"); err != nil {
			return "", nil, "the C compiler clang is not installed"
		}
		return "clang", nil, ""
	}
	if cc := os.Getenv(m.cc); cc != "" {
		return "cc", []string{"-cc", cc}, ""
	}
	if m.own != "" {
		if _, err := exec.LookPath(m.own); err != nil {
			return "", nil, "the C compiler " + m.own + " is not installed"
		}
		return "cc", []string{"-cc", m.own}, ""
	}
	return "", nil, "neither " + m.sysroot + " nor " + m.cc + " is set"
}

// CrossC returns the command of the C compiler for the target with the arguments
// that it needs, and whether the emulator finds the shared libraries of what it
// builds, which only a sysroot has. It skips the test where there is none.
func CrossC(t testing.TB, target string) (command []string, shared bool) {
	t.Helper()
	m := crossMachineOf(t, target)
	word, flags, why := m.compiler()
	switch word {
	case "":
		t.Skip("there is no C compiler for " + m.target + ": " + why)
	case "cc":
		return flags[1:], false
	}
	return []string{"clang", "--target=" + m.triple, "--sysroot=" + os.Getenv(m.sysroot), "-fuse-ld=lld"}, true
}

// CrossVariants returns the ways in which every test program is also built for
// another machine through C, to be run by its emulator: for each of crossMachines
// "clang-<machine>" uses the sysroot set by VAREMARA_SYSROOT_ARM64 or
// VAREMARA_SYSROOT_RISCV64. "cc-<machine>" uses a named cross compiler or
// the MinGW-w64 compiler for Windows when installed. Builds with vectors also
// have a variant with "-nosimd" (Variants). Without a compiler and
// without the emulator, there is none, with a note in the log of the test. The
// machine itself has none: Variants builds for it. For Windows there are two more, with
// "-strict" and with "-checked" behind the name (SPEC §22.11, §22.4). With targets, only the variants
// for those are returned.
func CrossVariants(t testing.TB, targets ...string) []Variant {
	t.Helper()
	var list []Variant
	for _, m := range crossMachines {
		if len(targets) > 0 && !slices.Contains(targets, m.target) || targetWords(m.target) == targetWords("") {
			continue
		}
		word, flags, why := m.compiler()
		if word == "" {
			t.Logf("%s: the test programs are not built through C for %s", why, m.target)
			continue
		}
		if _, err := (&build.Options{Target: m.target}).FindRunner("", exec.LookPath); err != nil {
			t.Logf("the test programs are not built for %s: %v", m.target, err)
			continue
		}
		v := Variant{Name: word + "-" + m.short, Flags: append([]string{"-backend", "c", "-target", m.target}, flags...), Target: m.target}
		if m.target == windowsTarget {
			if v.Env, why = wineEnv(t); why != "" {
				t.Logf("the test programs are not built for %s: %s", m.target, why)
				continue
			}
		}
		list = append(list, v, withoutVectors(v))
		if m.target == windowsTarget {
			strict, checked := v, v
			strict.Name, strict.Strict, strict.Flags = v.Name+"-strict", true, append(slices.Clone(v.Flags), "-strict-c")
			checked.Name, checked.Checked, checked.Flags = v.Name+"-checked", true, append(slices.Clone(v.Flags), "-checked")
			list = append(list, strict, checked)
		}
	}
	return list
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

// NativeCrossVariants returns the variants of the native backend for Linux on another
// processor, which needs nothing but the emulator, and a C compiler for a program that
// uses C: "native-arm64" and "native-riscv64", and "native-arm64-nosimd" with -no-simd,
// for the programs with vectors, which RISC-V has none of. Where there is a C compiler
// for the processor (CrossVariants), there are "native-libc-arm64" and
// "native-libc-riscv64" too, with the C library under the runtime. Without the emulator
// there is none, with a note in the log of the test. With targets, only the variants for
// those are returned.
func NativeCrossVariants(t testing.TB, targets ...string) []Variant {
	t.Helper()
	var list []Variant
	for _, target := range []string{arm64Target, riscv64Target} {
		if len(targets) > 0 && !slices.Contains(targets, target) {
			continue
		}
		if _, err := (&build.Options{Target: target}).FindRunner("", exec.LookPath); err != nil {
			t.Logf("the test programs are not built natively for %s: %v", target, err)
			continue
		}
		name := "native-" + strings.TrimPrefix(target, "linux/")
		v := Variant{Name: name, Flags: []string{"-backend", "native", "-target", target}, Native: true, Target: target}
		word, cc, _ := crossMachineOf(t, target).compiler()
		v.Flags = append(v.Flags, cc...)
		if list = append(list, v); target == arm64Target {
			list = append(list, withoutVectors(v))
		}
		if word != "" {
			list = append(list, Variant{Name: nativeLibc + strings.TrimPrefix(name, "native"), Flags: append(slices.Clone(v.Flags), "-layer", "libc"), Target: target})
		}
	}
	return list
}

// notNativeOn returns why the native backend does not build the test program in dir
// for another processor than x86-64 yet, or "" when it does.
func notNativeOn(t testing.TB, target, dir string) string {
	t.Helper()
	if assembly, _ := filepath.Glob(filepath.Join(dir, "*.s")); callsC(t, dir) && len(assembly) == 0 {
		if word, _, why := crossMachineOf(t, target).compiler(); word == "" {
			return "the program uses C, and there is no C compiler for " + target + ": " + why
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
	if why := SkippedOn(t, v.Target, dir); why != "" {
		return why
	}
	if v.Target == intelMac {
		return needTranslated(t, dir)
	}
	if v.Target == windowsTarget {
		return "" // a program that uses C is linked by the compiler of cc-windows, which is there
	}
	if strings.HasPrefix(v.Target, "linux/") && !v.Native && profiles(t, dir) { // the other variants have the C library under the runtime
		return "the CPU profile over the C library calls process_vm_readv, which QEMU does not have"
	}
	if !v.ofNative() {
		return ""
	}
	return notNativeOn(t, v.Target, dir)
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

// profiles reports whether a file in dir itself, and not in a directory below it,
// starts a CPU profile.
func profiles(t testing.TB, dir string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(files, func(file string) bool {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Contains(text, []byte("StartCPUProfile("))
	})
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

// notFor returns what the file skip-targets of the test program in dir says of the first
// of the words that it has, or "" when it has none of them. A line that names neither a
// system nor a processor, or that has no reason, fails the test.
func notFor(t testing.TB, dir string, words ...string) string {
	t.Helper()
	reasons, wrong := readSkipTargets(readOptional(t, filepath.Join(dir, skipTargetsFile)))
	if wrong != "" {
		t.Fatalf("%s: %s", filepath.Join(dir, skipTargetsFile), wrong)
	}
	for _, word := range words {
		if why := reasons[word]; why != "" {
			return "the program is not for " + word + " (" + skipTargetsFile + "): " + why
		}
	}
	return ""
}

// safetyProfile is the line of a vare.mod with the profile that is refused for Windows (SPEC §23.5).
var safetyProfile = regexp.MustCompile(`(?m)^profile safety\b`)

// SkippedOn returns why the test program or the package in dir is not built for
// the target, or "" when it is: its file skip-targets has the system or the
// processor, or it has a file of assembly for another processor alone. A feature
// of another kind of processor in its file cpu is no reason: it does nothing there
// (SPEC §5.4). For Windows it also gives back a module with the safety profile.
func SkippedOn(t testing.TB, target, dir string) string {
	t.Helper()
	system, processor, _ := strings.Cut(target, "/")
	if processor == "wasm32" {
		if names, why := skipWasm(t, dir); why != "" && len(names) == 0 {
			return "the program is not for WebAssembly (" + skipWasmFile + "): " + why
		}
	}
	words := []string{system, processor}
	if target == build.TargetIOS || target == build.TargetSimulator {
		if importsExec(t, dir) {
			return "iOS does not start programs with os/exec"
		}
		words = append(words, "ios", "darwin")
	}
	if emulated(target) {
		words = append(words, emulatorWord)
	}
	if why := notFor(t, dir, words...); why != "" {
		return why
	}
	if system == "windows" && safetyProfile.Match(readOptional(t, filepath.Join(dir, "vare.mod"))) {
		return "the module has the profile safety, which needs to know how much stack the functions of Windows take"
	}
	for _, other := range assembledFor {
		theirs, _ := filepath.Glob(filepath.Join(dir, "*_"+other+".s"))
		ours, _ := filepath.Glob(filepath.Join(dir, "*_"+processor+".s"))
		if len(theirs) > 0 && len(ours) == 0 {
			return "the program has assembly for " + other + " alone"
		}
	}
	return ""
}

// readSkipTargets reads the text of a file skip-targets: the reason for each
// system or processor, or what is wrong with a line.
func readSkipTargets(text []byte) (reasons map[string]string, wrong string) {
	reasons = map[string]string{}
	for _, line := range nonEmptyLines(text) {
		word, why, _ := strings.Cut(line, ":")
		why = strings.TrimSpace(why)
		switch {
		case !slices.Contains(targetWordsKnown, word) && word != "darwin+clang-threads":
			return nil, strconv.Quote(word) + " is no system and no processor of " + strings.Join(targetWordsKnown, ", ")
		case why == "":
			return nil, "the line for " + word + " has no reason"
		case reasons[word] != "":
			return nil, "two lines for " + word
		}
		reasons[word] = why
	}
	return reasons, ""
}
