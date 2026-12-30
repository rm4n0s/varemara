package build

import (
	"bytes"
	"debug/dwarf"
	"debug/macho"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestSystemFlags: a program for macOS says for which processor it is and from
// which version on it runs, and -min-os stands with no other target, whatever
// machine the compiler runs on.
func TestSystemFlags(t *testing.T) {
	for _, tt := range []struct {
		target, host, asked string
		want                string // the flags, or "refused"
	}{
		{"", "darwin/arm64", "", "-arch arm64 -mmacosx-version-min=12.0"},
		{"darwin/arm64", "darwin/arm64", "", "-arch arm64 -mmacosx-version-min=12.0"},
		{"darwin/amd64", "linux/amd64", "13", "-arch x86_64 -mmacosx-version-min=13"},
		{"", "darwin/amd64", "", "-arch x86_64 -mmacosx-version-min=12.0"},
		{"darwin/amd64", "darwin/arm64", "", "-arch x86_64 -mmacosx-version-min=12.0"},
		{"", "darwin/arm64", "12.3.1", "-arch arm64 -mmacosx-version-min=12.3.1"},
		{"", "darwin/arm64", "26.0", "-arch arm64 -mmacosx-version-min=26.0"},
		{"", "darwin/arm64", "11.7", "refused"},
		{"", "darwin/arm64", "10.15", "refused"},
		{"", "darwin/arm64", "monterey", "refused"},
		{"", "darwin/arm64", "12.", "refused"},
		{"", "darwin/arm64", "12.0 -O3", "refused"},
		{"", "darwin/arm64", "-12", "refused"},
		{"", "darwin/arm64", "12.0\n", "refused"},
		{"", "linux/amd64", "", ""},
		{"", "linux/amd64", "12.0", "refused"},
		{"linux/amd64", "darwin/arm64", "", ""},
		{"linux/amd64", "darwin/arm64", "12.0", "refused"},
		{TargetFreestanding, "darwin/arm64", "", ""},
		{TargetFreestanding, "darwin/arm64", "12.0", "refused"},
	} {
		t.Run(fmt.Sprintf("%s on %s %q", tt.target, tt.host, tt.asked), func(t *testing.T) {
			target := tt.target
			if target == "" {
				target = tt.host
			}
			got, err := systemFlags(targetOf(target, ""), tt.asked)
			if tt.want == "refused" {
				if meta := wantError(t, err, TagMinOSRefused, "systemFlags.MinOSRefused"); meta["min-os"] != tt.asked {
					t.Errorf("metadata %v, want the version %q", meta, tt.asked)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, " ") != tt.want {
				t.Errorf("flags %q, want %q", got, tt.want)
			}
		})
	}
}

// TestMinOSRefused: Build refuses the version before it reads the program.
func TestMinOSRefused(t *testing.T) {
	for _, opts := range []Options{
		{Backend: BackendC, MinOS: "monterey"},
		{Target: TargetFreestanding, MinOS: "12.0"},
	} {
		opts.Dir, opts.Output = filepath.Join(t.TempDir(), "none"), filepath.Join(t.TempDir(), "program")
		_, err := Build(opts)
		wantError(t, err, TagMinOSRefused, "Build->systemFlags.MinOSRefused")
	}
}

// twiceProgram is a program with a header and a file of C, by the names of its
// files.
var twiceProgram = map[string]string{
	"vare.mod":  "module example.com/m\n",
	"main.vare": "//vare:include \"twice.h\"\npackage main\n\n//vare:extern\nfunc twice(n int32) int32\n\nfunc main() { println(twice(21)) }\n",
	"twice.h":   "int twice(int n);\n",
	"twice.c":   "#include \"twice.h\"\nint twice(int n) { return 2 * n; }\n",
}

// TestMinOS builds a program with a header, a file of C and a check of the
// processor on a Mac: the C compiler is told the oldest macOS each time that it
// compiles or links, and the program has it, whatever the environment says.
func TestMinOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the test reads a program for macOS, and this machine is %s", runtime.GOOS)
	}
	t.Setenv("MACOSX_DEPLOYMENT_TARGET", "13.1")
	dir := writeTree(t, twiceProgram)
	for _, tt := range []struct {
		name    string
		opts    Options
		version string // in the program
	}{
		{"by itself", Options{}, "12.0"},
		{"asked", Options{MinOS: "14.2"}, "14.2"},
		{"release", Options{Release: true}, "12.0"},
		{"strict C", Options{StrictC: true}, "12.0"},
		{"sanitizers", Options{Sanitize: true, MinOS: "13"}, "13.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cc, commands := loggingCC(t, hosttest.OpenCC(t, "clang"))
			opts := tt.opts
			opts.Dir, opts.Output, opts.CC, opts.Backend = dir, filepath.Join(t.TempDir(), "program"), cc, BackendC
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() > 0 {
				t.Fatalf("diagnostics: %v", res.Diags)
			}
			flag, compiled := minOSFlag+tt.version, 0
			if opts.MinOS != "" {
				flag = minOSFlag + opts.MinOS
			}
			for _, line := range commands() {
				words := strings.Fields(line)
				if strings.Contains(line, "varemara-probe-") || strings.Contains(line, " -E ") || strings.Contains(line, "-print-prog-name=") {
					continue // a question
				}
				compiled++
				if n := strings.Count(line, minOSFlag); n != 1 || !slices.Contains(words, flag) {
					t.Errorf("the C compiler was not told %s: %s", flag, line)
				}
				if at := slices.Index(words, "-arch"); at < 0 || words[at+1] != machArch[runtime.GOARCH] {
					t.Errorf("the C compiler was not told the processor %s: %s", machArch[runtime.GOARCH], line)
				}
			}
			if compiled < 3 {
				t.Errorf("the C compiler ran %d times, want it for the header, the file of C and the program", compiled)
			}
			if got := minimumOS(t, opts.Output); got != tt.version {
				t.Errorf("the program is for macOS %s and later, want %s", got, tt.version)
			}
		})
	}
}

// TestSanitizeStack checks the main thread and runtime thread stacks of
// macOS C programs with strict C, coverage and the address sanitizer.
func TestSanitizeStack(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the test reads a program for macOS, and this machine is %s", runtime.GOOS)
	}
	dir := writeTree(t, map[string]string{"main.vare": "package main\n\nimport \"thread\"\n\nfunc main() {\n\t_, _ = thread.Start(func() cant {})\n}\n"})
	for _, tt := range []struct {
		name string
		opts Options
		want uint64 // in the program, where 0 is the 8 MB of the system
	}{
		{"plain", Options{}, 0},
		{"release", Options{Release: true}, 0},
		{"threads", Options{Threads: true}, 0},
		{"sanitizers", Options{Sanitize: true}, sanitizeStack},
		{"coverage", Options{Counters: true}, strictStack},
		{"MC/DC", Options{Counters: true, CoverMode: CoverMCDC}, strictStack},
		{"sanitizers, coverage", Options{Sanitize: true, Counters: true}, 64 << 20},
		{"strict C", Options{StrictC: true}, strictStack},
		{"checked C", Options{Checked: true}, strictStack},
		{"sanitizers, strict C", Options{Sanitize: true, StrictC: true}, 64 << 20},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			opts := tt.opts
			opts.Dir, opts.Output, opts.CC, opts.Backend = dir, filepath.Join(t.TempDir(), "program"), hosttest.OpenCC(t, "clang"), BackendC
			opts.Keep = t.TempDir()
			if opts.Checked {
				opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion
			}
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() > 0 {
				t.Fatalf("diagnostics: %v", res.Diags)
			}
			file := "support/threads.c"
			if opts.StrictC || opts.Checked || opts.Release {
				file = "threads.c"
			}
			threads, err := os.ReadFile(filepath.Join(opts.Keep, file))
			if err != nil {
				t.Fatal(err)
			}
			if least := fmt.Sprintf(" least = (size_t)%d;\n", max(tt.want, 8<<20)); !strings.Contains(string(threads), least) {
				t.Errorf("threads.c does not have the line%s%s", least, threads)
			}
			if got := mainStack(t, opts.Output); got != tt.want {
				t.Errorf("the program asks for a stack of %d bytes, want %d", got, tt.want)
			}
		})
	}
}

// mainStack returns the size of the stack that a program for macOS asks for its
// main thread, or 0 when it leaves that to the system.
func mainStack(t *testing.T, program string) uint64 {
	t.Helper()
	const loadMain = 0x80000028 // LC_MAIN of mach-o/loader.h, which debug/macho does not name
	f, err := macho.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, load := range f.Loads {
		// Its number, its size, where main is, and the size of the stack.
		if raw := load.Raw(); len(raw) >= 24 && f.ByteOrder.Uint32(raw) == loadMain {
			return f.ByteOrder.Uint64(raw[16:])
		}
	}
	t.Fatalf("%s has no command LC_MAIN", program)
	return 0
}

// TestMinOSOfHeader: a function that the header says is newer than the oldest macOS
// of the program is a mistake of its declaration, since the program would call
// nothing there; with a -min-os that has it the program builds.
func TestMinOSOfHeader(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the versions in a header are those of macOS, and this machine is %s", runtime.GOOS)
	}
	dir := writeTree(t, map[string]string{
		"main.vare": "//vare:include \"new.h\"\npackage main\n\n//vare:extern\nfunc newer(n int32) int32\n\nfunc main() { println(newer(1)) }\n",
		"new.h":     "__attribute__((availability(macos, introduced=14.2))) int newer(int n);\n",
		"new.c":     "int newer(int n) { return n; }\n",
	})
	for _, tt := range []struct{ minOS, want string }{
		{"", "'newer' is only available on macOS 14.2 or newer"},
		{"14.1", "'newer' is only available on macOS 14.2 or newer"},
		{"14.2", ""},
		{"15", ""},
	} {
		t.Run("-min-os "+tt.minOS, func(t *testing.T) {
			res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "program"), CC: hosttest.OpenCC(t, "clang"), Backend: BackendC, MinOS: tt.minOS})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, d := range res.Diags.List() {
				got = append(got, fmt.Sprintf("%d: %s", res.Set.Position(d.Pos).Line, d.Msg))
			}
			switch {
			case tt.want == "" && len(got) > 0:
				t.Errorf("diagnostics %q, want none", got)
			case tt.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], "5: ") || !strings.Contains(got[0], tt.want)):
				t.Errorf("diagnostics %q, want one of line 5 with %q", got, tt.want)
			}
		})
	}
}

// TestSameBytesC builds a program with a header and a file of C in two
// directories, with debug information and without: it is the same bytes (SPEC
// §22.12). On a Mac the debug information is beside it, for all of its C. The
// sanitizers are left out: clang writes the name of the file that it compiles,
// which is one of a work directory, into what the address sanitizer reads.
func TestSameBytesC(t *testing.T) {
	needCC(t)
	cc := "" // the one of the machine
	if runtime.GOOS == "darwin" {
		cc = hosttest.OpenCC(t, "clang")
	}
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"debug", Options{Debug: true}},
		{"no debug", Options{}},
		{"release", Options{Release: true, Debug: true}},
		{"strict C", Options{StrictC: true, Debug: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var programs [][]byte
			for _, below := range []string{"a", filepath.Join("x", "y", "a")} {
				dir := filepath.Join(t.TempDir(), below)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for name, text := range twiceProgram {
					write(t, dir, name, text)
				}
				t.Chdir(dir)
				opts := tt.opts
				opts.Output, opts.CC, opts.Backend = filepath.Join(t.TempDir(), "program"), cc, BackendC
				if res, err := Build(opts); err != nil || res.Diags.Len() > 0 {
					t.Fatalf("%v %v", res.Diags, err)
				}
				data, err := os.ReadFile(opts.Output)
				if err != nil {
					t.Fatal(err)
				}
				programs = append(programs, data)
				if runtime.GOOS == "darwin" {
					file := "main.c"
					if opts.StrictC || opts.Release {
						file = "program.c"
					}
					checkSymbols(t, opts.Output, opts.Debug, file, "twice.c")
				}
			}
			if !bytes.Equal(programs[0], programs[1]) {
				t.Error("the same program in two directories is not the same bytes")
			}
		})
	}
}

// checkSymbols looks at the debug information beside a program for macOS: with
// debug it has the named compilation units, and otherwise there is none.
func checkSymbols(t *testing.T, program string, debug bool, names ...string) {
	t.Helper()
	file := filepath.Join(program+".dSYM", "Contents", "Resources", "DWARF", filepath.Base(program))
	if !debug {
		if _, err := os.Stat(program + ".dSYM"); !os.IsNotExist(err) {
			t.Errorf("there is debug information without -debug (%v)", err)
		}
		return
	}
	f, err := macho.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.DWARF()
	if err != nil {
		t.Fatal(err)
	}
	var units []string
	for r := info.Reader(); ; r.SkipChildren() {
		entry, err := r.Next()
		if err != nil {
			t.Fatal(err)
		}
		if entry == nil {
			break
		}
		if name, ok := entry.Val(dwarf.AttrName).(string); ok && entry.Tag == dwarf.TagCompileUnit {
			units = append(units, filepath.Base(name))
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, want := range names {
		if !slices.Contains(units, want) {
			t.Errorf("the debug information is of %v, and not of %s", units, want)
		}
	}
}

// TestMacSymbolBytes compares every file in the bundle, including the
// identifier in the property list and the binary path in the relocation map.
func TestMacSymbolBytes(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires dsymutil")
	}
	dir := writeTree(t, twiceProgram)
	build := func() map[string]string {
		opts := Options{Dir: dir, Backend: BackendC, Debug: true, CC: hosttest.OpenCC(t, "clang"), Output: filepath.Join(t.TempDir(), "program")}
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() != 0 {
			t.Fatal(res.Diags.List())
		}
		root := os.DirFS(opts.Output + ".dSYM")
		files := map[string]string{}
		err = fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(root, name)
			if err != nil {
				return err
			}
			files[name] = string(data)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if files["Contents/Info.plist"] == "" || files["Contents/Resources/DWARF/program"] == "" {
			t.Fatal("missing property list or debug information")
		}
		return files
	}
	a, b := build(), build()
	if !maps.Equal(a, b) {
		for name, data := range a {
			if data != b[name] {
				t.Errorf("different bytes in %s", name)
			}
		}
		t.Fatal("debug bundles differ")
	}
}

// TestSymbolsFailed: the debug information of a program cannot be put
// together, with a C compiler that names no dsymutil and with one that names a tool
// which fails.
func TestSymbolsFailed(t *testing.T) {
	dir := t.TempDir()
	script := func(name, text string) string {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+text+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, tt := range []struct{ name, answer, output string }{
		{"no answer", "exit 1", ""},
		{"a tool that fails", "echo '" + script("tool", "echo no symbols; exit 1") + "'", "no symbols\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cc := script("cc", tt.answer)
			_, err := bundleSymbols(t.Context(), Compiler{Path: cc}, t.TempDir(), NewOutput(filepath.Join(dir, "program")))
			if meta := wantError(t, err, TagSymbolsFailed, "bundleSymbols.SymbolsFailed"); tt.output != "" && meta["output"] != tt.output {
				t.Errorf("metadata %v, want the output %q", meta, tt.output)
			}
		})
	}
}

// minimumOS returns the oldest macOS that the program runs on, as its command
// LC_BUILD_VERSION says it to the loader.
func minimumOS(t *testing.T, program string) string {
	t.Helper()
	f, err := macho.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	version := "no version"
	for _, l := range f.Loads {
		const buildVersion = 0x32 // LC_BUILD_VERSION: the command, its size, the platform, the version
		if raw := l.Raw(); len(raw) >= 16 && f.ByteOrder.Uint32(raw) == buildVersion {
			v := f.ByteOrder.Uint32(raw[12:])
			version = fmt.Sprintf("%d.%d", v>>16, v>>8&0xff)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return version
}

// TestDarwinARM64Calls checks the fixed arguments packed on the stack and
// the whole eight-byte slots used after the ellipsis against Apple clang.
func TestDarwinARM64Calls(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("executes Apple arm64 code")
	}
	dir := writeTree(t, map[string]string{
		"vare.mod": "module example.com/args\n",
		"main.vare": `package main

//vare:extern
//vare:variadic 1
func mixed(first int32, next int32, d float64, last int64) int32

//vare:extern
//vare:variadic 12
func packed(a, b, c, d, e, f, g, h int32, i int8, j uint8, k int16, tag int32, last int64) int32

func main() {
	println(mixed(3, -7, 0.125, 12345678900))
	println(packed(1, 2, 3, 4, 5, 6, 7, 8, -9, 250, -300, 41, -12345678900))
}
`,
		"args.c": `#include <stdarg.h>
#include <stdint.h>
int32_t mixed(int32_t first, ...) {
    va_list ap;
    va_start(ap, first);
    int32_t n = va_arg(ap, int32_t);
    double d = va_arg(ap, double);
    int64_t last = va_arg(ap, int64_t);
    va_end(ap);
    return first == 3 && n == -7 && d == 0.125 && last == 12345678900LL;
}
int32_t packed(int32_t a, int32_t b, int32_t c, int32_t d, int32_t e, int32_t f,
               int32_t g, int32_t h, int8_t i, uint8_t j, int16_t k, int32_t tag, ...) {
    va_list ap;
    va_start(ap, tag);
    int64_t last = va_arg(ap, int64_t);
    va_end(ap);
    return a+b+c+d+e+f+g+h == 36 && i == -9 && j == 250 && k == -300 && tag == 41 && last == -12345678900LL;
}
`,
	})
	for _, backend := range []string{BackendC, BackendNative} {
		t.Run(backend, func(t *testing.T) {
			opts := Options{Dir: dir, Backend: backend, Debug: true, CC: hosttest.OpenCC(t, "clang"), Output: filepath.Join(t.TempDir(), "program"), Keep: t.TempDir()}
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() > 0 {
				t.Fatal(res.Diags.List())
			}
			if backend == BackendNative {
				checkSymbols(t, opts.Output, true, "main.vare")
			}
			out, err := hosttest.Timed(t, 30, opts.Output).CombinedOutput()
			if err != nil || string(out) != "1\n1\n" {
				t.Fatalf("Apple arm64 calls gave %q, %v", out, err)
			}
		})
	}
}

// TestDarwinStandalone exercises the cross build without a compiler or
// linker, then asks macOS to validate and run the same bytes when possible.
// covers native-arm64: VR-3476 VR-3477
func TestDarwinStandalone(t *testing.T) {
	for _, tt := range []struct {
		name, dir, minOS, wantVersion string
		debug                         bool
	}{
		{"plain", "3.4-hello", "", "12.0", false},
		{"thread entry", "9.4-counter", "12.1.2", "12.1", true},
		{"indirect calls", "40.5-call-many", "", "12.0", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join("../../testdata/run", tt.dir)
			opts := Options{Dir: dir, Backend: BackendNative, Target: macTarget, CC: filepath.Join(t.TempDir(), "missing-cc"), Debug: tt.debug, MinOS: tt.minOS}
			var first []byte
			for i := range 2 {
				opts.Output = filepath.Join(t.TempDir(), fmt.Sprintf("exe-%d", i))
				opts.Keep = t.TempDir()
				res, err := Build(opts)
				if err != nil {
					t.Fatal(err)
				}
				if res.Diags.Len() > 0 {
					t.Fatal(res.Diags.List())
				}
				data, err := os.ReadFile(opts.Output)
				if err != nil {
					t.Fatal(err)
				}
				if i != 0 && !bytes.Equal(first, data) {
					t.Fatal("different bytes in two directories")
				}
				first = data
				for _, file := range []string{"program.o", "start.c", "threads.c"} {
					if _, err := os.Stat(filepath.Join(opts.Keep, file)); !os.IsNotExist(err) {
						t.Errorf("unexpected %s (%v)", file, err)
					}
				}
			}
			if got := minimumOS(t, opts.Output); got != tt.wantVersion {
				t.Errorf("minimum macOS %s, want %s", got, tt.wantVersion)
			}
			f, err := macho.NewFile(bytes.NewReader(first))
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Section("__debug_info") != nil; got != tt.debug {
				t.Errorf("debug info present %v, want %v", got, tt.debug)
			}
			libs, err := f.ImportedLibraries()
			if err != nil || !slices.Equal(libs, []string{"/usr/lib/libSystem.B.dylib"}) {
				t.Fatalf("libraries %v, %v", libs, err)
			}
			if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
				return
			}
			if out, err := hosttest.Timed(t, 30, "codesign", "-v", opts.Output).CombinedOutput(); err != nil {
				t.Fatalf("codesign: %v, %s", err, out)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if out, err := hosttest.Timed(t, 60, opts.Output).CombinedOutput(); err != nil || !bytes.Equal(out, want) {
				t.Fatalf("program: %v, %q, want %q", err, out, want)
			}
		})
	}
}

// TestMacPthreadSizes checks both SDK architectures without having to
// execute an Intel binary on Apple silicon or the reverse.
func TestMacPthreadSizes(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires the macOS SDK")
	}
	needCC(t, "clang")
	for _, arch := range []string{"arm64", "amd64"} {
		t.Run(arch, func(t *testing.T) {
			data, err := os.ReadFile("../../std/runtime/types_darwin_" + arch + ".vare")
			if err != nil {
				t.Fatal(err)
			}
			var source strings.Builder
			source.WriteString("#include <pthread.h>\n")
			for _, tt := range []struct{ constant, expr string }{
				{"pthreadMutexSize", "sizeof(pthread_mutex_t)"},
				{"pthreadCondSize", "sizeof(pthread_cond_t)"},
				{"pthreadAttrSize", "sizeof(pthread_attr_t)"},
				{"pthreadCreateDetached", "PTHREAD_CREATE_DETACHED"},
			} {
				value := regexp.MustCompile("(?m)^\\s*" + tt.constant + "\\s*=\\s*([0-9]+)$").FindSubmatch(data)
				if value == nil {
					t.Fatalf("missing constant %s", tt.constant)
				}
				fmt.Fprintf(&source, "_Static_assert(%s == %s, %q);\n", tt.expr, value[1], tt.constant)
			}
			cmd := hosttest.Timed(t, 30, "clang", "-arch", machArch[arch], "-std=c11", "-x", "c", "-fsyntax-only", "-")
			cmd.Stdin = strings.NewReader(source.String())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("sizes: %v, %s", err, out)
			}
		})
	}
}
