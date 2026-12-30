package e2e

import (
	"flag"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

var update = flag.Bool("update", false, "rewrite want.txt and want.exit of the test programs from what they do")

// strictOnly makes TestRun build the programs with -strict-c alone, the run of
// scripts/strict-c.sh (SPEC §22.11), and TestVaremaraTests the packages.
var strictOnly = flag.Bool("strict-only", false, "build the test programs and the packages with tests with -strict-c only (gcc-strict, clang-strict, gcc-strict-sanitize, and the programs as wasm-strict)")

// checkedOnly makes TestRun build the programs in the checked mode alone (SPEC
// §22.4), and TestVaremaraTests the packages.
var checkedOnly = flag.Bool("checked-only", false, "build the test programs with -checked only (native-checked, gcc-checked, clang-checked, wasm-checked), and the packages with tests (native-checked, gcc-checked)")

// arm64Only makes TestRun and TestVaremaraTests build with the native backend for
// Linux on arm64 alone, and every package of the library with it: without the flag
// only those of emulatedPackages are, since the emulator takes its time.
var arm64Only = flag.Bool("arm64-only", false, "build the test programs, and every package with tests, natively for Linux on arm64 only (native-arm64)")

// androidOnly makes TestRun build the programs for Android alone, and
// TestVaremaraTests every package with tests.
var androidOnly = flag.Bool("android-only", false, "build the test programs, and every package with tests, for Android only (android-static, android-arm64, native-android-arm64, android-amd64)")

var iosOnly = flag.Bool("ios-only", false, "build iOS executables and run the simulator variant only")

// intelOnly makes TestRun and TestVaremaraTests build for an Intel Mac alone, on a Mac
// with Apple's processor, whose translator runs the programs. Without the flag TestRun
// builds every program for it too, and TestVaremaraTests no package.
var intelOnly = flag.Bool("intel-only", false, "on a Mac with Apple's processor: build the test programs, and every package with tests, for an Intel Mac only (clang-amd64)")

// riscv64Only is arm64Only for Linux on RISC-V (native-riscv64).
var riscv64Only = flag.Bool("riscv64-only", false, "build the test programs, and every package with tests, natively for Linux on RISC-V only (native-riscv64)")

// The targets of native-arm64 and native-riscv64.
const (
	arm64Target   = "linux/arm64"
	riscv64Target = "linux/riscv64"
)

// crossOnly reports whether the tests build natively for another processor alone,
// and returns the targets that NativeCrossVariants gets then.
func crossOnly() (targets []string, only bool) {
	if *arm64Only {
		targets = append(targets, arm64Target)
	}
	if *riscv64Only {
		targets = append(targets, riscv64Target)
	}
	return targets, len(targets) > 0
}

// wasmOnly makes TestRun and TestVaremaraTests build modules of WebAssembly alone
// (SPEC §23.1).
var wasmOnly = flag.Bool("wasm-only", false, "build the test programs, and every package with tests, for WebAssembly only (wasm)")

// everyVariant says that none of the flags above asks for a part of the variants.
func everyVariant() bool {
	return !*strictOnly && !*checkedOnly && !*arm64Only && !*riscv64Only && !*wasmOnly && !*iosOnly && !*intelOnly && !*androidOnly
}

// runDir holds the test programs that run, and examplesDir the examples
// for people, one directory each.
const (
	runDir      = "../../testdata/run"
	examplesDir = "../../examples"
)

// TestRun builds and runs every program of testdata/run, and every
// example, with gcc and with clang, plain, under the sanitizers and with
// the optimizer, with -strict-c (gcc-strict, clang-strict and
// gcc-strict-sanitize), and with -checked (native-checked, gcc-checked and
// clang-checked). Where the emulator is installed, every program is
// built natively for Linux on arm64 and on RISC-V too. Where a sysroot or a cross compiler for Linux on arm64 is named,
// every program is built for it too, and run by the emulator. Where clang, wasm-ld and
// something that runs a module are installed, every program is built for WebAssembly
// too, plain, with -strict-c and with -checked (wasm, wasm-strict and wasm-checked).
// On a Mac with Apple's processor every program is built for an Intel Mac too
// (clang-amd64), and run by Apple's translator.
// covers: VR-1379
// covers native-arm64: VR-3335 VR-3341 VR-3343
// covers native-riscv64: VR-3411 VR-3414
// covers c: VR-2090 VR-3144
func TestRun(t *testing.T) {
	// The directory of each program, under its name in the test.
	dirs := map[string]string{}
	for root, prefix := range map[string]string{runDir: "", examplesDir: "examples/"} {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, entry := range entries {
			// A program with a script of its own is no program for this
			// machine: the kernel (kernel_test.go).
			_, err := os.Stat(filepath.Join(root, entry.Name(), "run.sh"))
			if entry.IsDir() && err != nil && (root != examplesDir || testutil.IsProgram(t, filepath.Join(root, entry.Name()))) {
				dirs[prefix+entry.Name()] = filepath.Join(root, entry.Name())
				found = true
			}
		}
		if !found {
			t.Fatalf("no program in %s", root)
		}
	}
	testutil.NeedRuntime(t)
	names := slices.Sorted(maps.Keys(dirs))
	selected := readSelection(t, names)
	variants := testutil.Variants(t)
	if len(variants) == 0 && !*androidOnly {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the test programs")
	}
	all := everyVariant()
	cross, onlyCross := crossOnly()
	if !all {
		variants = nil
	}
	// Every program is built with -strict-c too, and does the same (SPEC §22.11).
	if all || *strictOnly {
		variants = append(variants, testutil.StrictVariants(t)...)
		variants = append(variants, testutil.WasmStrictVariants(t)...)
	}
	// And in the checked mode (SPEC §22.4).
	if all || *checkedOnly {
		variants = append(variants, testutil.CheckedVariants(t)...)
		variants = append(variants, testutil.WasmCheckedVariants(t)...)
	}
	if *iosOnly || all && (len(selected.Variants) == 0 || slices.Contains(selected.Variants, "ios-simulator") || slices.Contains(selected.Variants, "ios-device")) {
		ios := testutil.IOSVariants(t)
		if *iosOnly && len(ios) == 0 {
			t.Skip("iOS tests need Xcode on an Apple silicon Mac")
		}
		variants = append(variants, ios...)
	}
	if *androidOnly || (all && len(selected.Variants) == 0) {
		variants = append(variants, testutil.AndroidVariants(t)...)
	}
	if all || *intelOnly {
		variants = append(variants, testutil.IntelVariants(t)...)
	}
	// And for another processor, run by its emulator, and for Windows, run by Wine with -strict-c and -checked too (SPEC §23.5).
	if all || onlyCross {
		variants = append(variants, testutil.NativeCrossVariants(t, cross...)...)
	}
	if all && len(selected.Variants) == 0 {
		targets := []string{arm64Target}
		if !slices.Contains(selected.Exclude, windowsTarget) {
			targets = append(targets, windowsTarget)
		}
		cross := testutil.CrossVariants(t, targets...)
		variants = append(variants, cross...)
		// And natively for Windows.
		if i := slices.IndexFunc(cross, func(v testutil.Variant) bool { return v.Target == windowsTarget }); i >= 0 {
			variants = append(variants, testutil.NativeWindows(cross[i])...)
		}
	}
	// And as a module of WebAssembly (SPEC §23.1).
	if all || *wasmOnly {
		variants = append(variants, testutil.WasmVariants(t)...)
	}
	compiler := testutil.BuildCompiler(t)
	var linux string
	if all && runtime.GOOS == "darwin" && len(selected.Variants) == 0 {
		linux = testutil.BuildLinuxCompiler(t)
	}
	// The programs run side by side; the group ends when all have.
	t.Run("programs", func(t *testing.T) {
		for _, name := range selected.ordered(names) {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				dir := dirs[name]
				// Compare the real cross driver with the same compiler told
				// it runs on Linux. This does not execute the Linux file.
				if linux != "" && testutil.NativeFor(dir) && !slices.Contains(selected.Groups[name], linuxBuild) {
					t.Run(linuxBuild, func(t *testing.T) {
						compareLinuxBuild(t, compiler, linux, dir)
					})
				}
				if why := linuxOnly(dir); runtime.GOOS != "linux" && why != "" {
					t.Run("host", func(t *testing.T) {
						t.Skipf("this program requires Linux, and this system is %s: %s", runtime.GOOS, why)
					})
					return
				}
				testutil.RunProgram(t, compiler, dir, selected.filter(name, variants), *update)
			})
		}
	})
}

// startsThreads finds a source that starts threads: with the package thread,
// or with the method Go of a sync.WaitGroup.
var startsThreads = regexp.MustCompile(`(?m)^\s*(import )?"thread"$|\.Go\(`)

// TestThreadsHaveTsan asks that every test program and every package of tests
// that starts threads has a file "tsan", so that the thread sanitizer sees it.
func TestThreadsHaveTsan(t *testing.T) {
	seen := false
	for _, root := range []string{runDir, vtestDir} {
		sources, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, source := range sources {
			text, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			if !startsThreads.Match(text) {
				continue
			}
			seen = true
			dir := filepath.Dir(source)
			if _, err := os.Stat(filepath.Join(dir, "tsan")); err != nil {
				t.Errorf("%s starts threads and %s has no file tsan: %v", source, dir, err)
			}
		}
	}
	if !seen {
		t.Error("no source that starts threads was found")
	}
}

// noMemoryDir holds the program of TestNoMemory.
const noMemoryDir = "../../testdata/e2e/no-memory"

// TestNoMemory asks the heap for a block that no system has, and that
// the program does not use: the answer is nil in every variant (SPEC
// §11.4). An optimizer that knows the functions of the C library leaves
// such a call out and takes it as done, which is why the C is built
// without that knowledge (cgen.Flags); and the address sanitizer ends a
// program that asks for too much, unless it is told to return nil. It
// still says so in a line of its own, so the standard error output of the
// sanitized variants is not compared, and the program is not one of
// testdata/run. The thread sanitizer has an allocator of its own with the
// same habit, so the program is built with it too, though it starts no
// thread.
func TestNoMemory(t *testing.T) {
	testutil.NeedRuntime(t)
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the test program")
	}
	// The compiler reads the program, not the test: reading it here makes
	// a change of it a change of the test.
	if _, err := os.ReadFile(filepath.Join(noMemoryDir, "main.vare")); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	want := testutil.ReadExpectation(t, noMemoryDir)
	for _, v := range variants {
		if v.Vectors {
			continue // the program has no vectors
		}
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			got := testutil.BuildAndRun(t, compiler, noMemoryDir, v)
			if strings.HasSuffix(v.Name, "-sanitize") || v.Threads {
				got.Stderr = nil
			}
			for _, diff := range testutil.Compare(want, got) {
				t.Error(diff)
			}
		})
	}
}
