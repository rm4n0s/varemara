package build

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// asmMain declares a function of an assembly file and calls it.
const asmMain = "package main\n\n//vare:extern\nfunc seven() int64\n\nfunc main() { println(seven()) }\n"

// asmSeven defines it.
const asmSeven = ".text\n.global seven\nseven:\n\tmov eax, 7\n\tret\n"

// asmProgram writes a program of the files given and returns its directory.
func asmProgram(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "app")
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Dir(path), filepath.Base(path), content)
	}
	return dir
}

// TestAssemblyMistakes has programs whose assembly files are wrong: the diagnostics are the same with both backends.
// covers: VR-0018 VR-0023 VR-1182 VR-1185 VR-1186 VR-1188
func TestAssemblyMistakes(t *testing.T) {
	backends := hostBackends(t)
	if _, err := FindCC(""); err != nil {
		t.Skip("no C compiler is installed")
	}
	target := "" // the files are for x86-64, which a Mac builds for on both processors
	if runtime.GOOS == "darwin" {
		target = "darwin/amd64"
	}
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a name without the processor", map[string]string{"main.vare": asmMain, "seven.s": asmSeven},
			"seven.s:1:1: the name of an assembly file says for which processor it is: seven.s does not end in _amd64.s\n"},
		{"a name with its endings in the wrong order", map[string]string{"main.vare": asmMain, "seven_amd64_linux.s": asmSeven},
			"seven_amd64_linux.s:1:1: the name seven_amd64_linux.s has the ending _amd64 before _linux: a name ends in a layer, a system and a processor, one of each at most and in this order (SPEC §23.2)\n"},
		{"an instruction that does not exist", map[string]string{"main.vare": asmMain, "seven_amd64.s": ".text\n.global seven\nseven:\n\tmove eax, 7\n\tret\n"},
			"seven_amd64.s:4:2: "},
		{"a label that no other file sees", map[string]string{"main.vare": asmMain, "seven_amd64.s": ".text\nseven:\n\tmov eax, 7\n\tret\n"},
			"main.vare:4:6: the assembly file has the label seven without .global seven: no other file can use it\n"},
		{"a function of Varemara, which is not exported", map[string]string{"main.vare": asmMain, "seven_amd64.s": ".text\n.global seven\nseven:\n\tjmp main_main\n"},
			"main.vare:6:6: an assembly file uses the name main_main, which is no name for other files: give the function //vare:export and its own name there (SPEC §13.2)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := asmProgram(t, tt.files)
			for _, backend := range backends {
				res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "app"), Backend: backend, Target: target})
				if err != nil {
					t.Fatalf("%s: %v", backend, err)
				}
				got := strings.ReplaceAll(diagnostics(t, res.Set, res.Diags), dir+"/", "")
				if got != tt.want && (strings.HasSuffix(tt.want, "\n") || !strings.HasPrefix(got, tt.want)) {
					t.Errorf("%s: diagnostics:\n%swant:\n%s", backend, got, tt.want)
				}
			}
		})
	}
}

// TestAssemblyErrors has programs whose assembly files do not fit together, natively: what a linker says of them.
// covers: VR-1187 VR-1189
func TestAssemblyErrors(t *testing.T) {
	// A freestanding program has the same linker, on every machine.
	free := map[string]string{"main.vare": freeHook + "\n//vare:extern\nfunc seven() int32\n\n//vare:export\nfunc kmain() int32 { return seven() }\n"}
	with := func(files map[string]string) map[string]string {
		maps.Copy(files, free)
		return files
	}
	tests := []struct {
		name, symbol string
		files        map[string]string
		route        string
	}{
		{"freestanding: a name that nothing defines", "eight", with(map[string]string{"seven_amd64.s": ".text\n.global seven\nseven:\n\tjmp eight\n"}),
			"Build->buildFreestanding->Compile->compile->linker.resolve.UndefinedSymbol"},
		{"freestanding: two files that define a name", "seven", with(map[string]string{"seven_amd64.s": asmSeven, "again_amd64.s": asmSeven}),
			"Build->buildFreestanding->Compile->compile->linker.join->linker.object.SymbolDefinedTwice"},
		{"a name that nothing defines", "eight", map[string]string{"main.vare": asmMain, "seven_amd64.s": ".text\n.global seven\nseven:\n\tjmp eight\n"},
			"Build->buildNative->Compile->compile->linker.resolve.UndefinedSymbol"},
		{"two files that define a name", "seven", map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven, "again_amd64.s": asmSeven},
			"Build->buildNative->Compile->compile->linker.join->linker.object.SymbolDefinedTwice"},
		{"a name of the runtime", "vr_syscall", map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven + ".global vr_syscall\nvr_syscall:\n\tret\n"},
			"Build->buildNative->Compile->compile->linker.join->linker.object.SymbolDefinedTwice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := Options{Output: filepath.Join(t.TempDir(), "app"), Backend: BackendNative}
			if strings.HasPrefix(tt.name, "freestanding") {
				opts.Target, opts.Entry = TargetFreestanding, "kmain"
			} else {
				nativeOnly(t)
			}
			opts.Dir = asmProgram(t, tt.files)
			_, err := Build(opts)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute(tt.route) || appErr.Metadata["symbol"] != tt.symbol {
				t.Errorf("route %s, symbol %v; want %s and %s", appErr.Route(), appErr.Metadata["symbol"], tt.route, tt.symbol)
			}
		})
	}
}

// TestAssemblyFiles builds programs that choose between assembly files, and one that has assembly, C and a header. The
// name of a file of C chooses nothing.
// covers: VR-1661 VR-3295
func TestAssemblyFiles(t *testing.T) {
	nativeOnly(t)
	if _, err := FindCC(""); err != nil {
		t.Skip("no C compiler is installed")
	}
	tests := []struct {
		name             string
		files            map[string]string
		native, throughC int
	}{
		{"a file for each layer", map[string]string{"main.vare": exitMain, "seven_sys_amd64.s": asmSeven, "seven_libc_amd64.s": strings.Replace(asmSeven, "7", "9", 1), "seven_arm64.s": "no assembly for this processor"}, 7, 9},
		{"a function of a header beside one of assembly", map[string]string{
			"main.vare":     "//vare:include <stdlib.h>\n" + strings.Replace(exitMain, "func main", "//vare:extern\nfunc abs(n int32) int32\n\nfunc main", 1) + "\nfunc init2() int32 { return abs(-1) }\n",
			"seven_amd64.s": asmSeven}, 7, 7},
		{"a C file that calls a function of assembly", map[string]string{
			"main.vare":           strings.Replace(exitMain, "seven()", "eight()", 2) + "\n//vare:extern\nfunc seven() int64\n\nvar unused = seven()\n",
			"seven_amd64.s":       asmSeven,
			"eight_libc_darwin.c": "long seven(void);\nlong eight(void) { return seven() + 1; }\n"}, 8, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := asmProgram(t, tt.files)
			for backend, want := range map[string]int{BackendNative: tt.native, BackendC: tt.throughC} {
				bin := filepath.Join(t.TempDir(), "app")
				res, err := Build(Options{Dir: dir, Output: bin, Backend: backend, CC: hosttest.LinkCC(t, "")})
				if err != nil || res.Diags.Len() > 0 {
					t.Fatalf("%s: %v\n%s", backend, err, diagnostics(t, res.Set, res.Diags))
				}
				if !hosttest.RunsLinuxAMD64() {
					continue
				}
				if got := run(t, bin); got != want {
					t.Errorf("%s: the program ends with %d, want %d", backend, got, want)
				}
			}
			hosttest.LinuxAMD64(t, "the program, which was built and not run,")
		})
	}
}

// exitMain ends with the number that the assembly file gives.
const exitMain = "package main\n\nimport \"os\"\n\n//vare:extern\nfunc seven() int64\n\nfunc main() { os.Exit(int(seven())) }\n"

// TestAssemblyMac: on a Mac the C compiler gets the assembly of a program as an object
// file for macOS. Those for both processors are linked here with a function main of C,
// and run where the Mac runs such programs.
// covers: VR-1179
func TestAssemblyMac(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the linker of macOS reads the object files, and this machine is %s", runtime.GOOS)
	}
	dir := asmProgram(t, map[string]string{
		"main.vare":      asmMain,
		"seven_amd64.s":  ".data\nfirst:\n\t.quad 3\n\n.text\n.global seven\nseven:\n\tpush rbx\n\tcall four\n\tadd rax, qword [rel first]\n\tpop rbx\n\tret\n",
		"unused_amd64.s": ".text\n.global seven_of_two\nseven_of_two:\n\tjmp seven\n",
		"seven_arm64.s":  ".data\n\t.quad 100\nfirst:\n\t.quad 3\n\n.text\n.global seven\nseven:\n\tstp x29, x30, [sp, -16]!\n\tbl four\n\tadrp x9, first\n\tldr x10, [x9, :lo12:first]\n\tadd x0, x0, x10\n\tldp x29, x30, [sp], 16\n\tret\n",
		"unused_arm64.s": ".text\n.global seven_of_two\nseven_of_two:\n\tb seven\n",
	})
	for _, tt := range []struct{ target, arch string }{{"darwin/amd64", "x86_64"}, {"darwin/arm64", "arm64"}} {
		t.Run(tt.target, func(t *testing.T) {
			set, diags := source.NewSet(), &source.Diagnostics{}
			pkgs, err := (&Config{Target: tt.target}).LoadProgram(dir, set, diags)
			if err != nil || diags.Len() > 0 {
				t.Fatalf("%v\n%s", err, diagnostics(t, set, diags))
			}
			work := t.TempDir()
			objects, err := writeAssembly(work, assembly(pkgs), Target{System: "darwin"})
			if err != nil {
				t.Fatal(err)
			}
			write(t, work, "main.c", "long seven(void);\nlong seven_of_two(void);\nlong four(void);\nlong four(void) { return 4; }\nint main(void) { return (int)(seven() * 10 + seven_of_two()); }\n")
			bin := filepath.Join(work, "app")
			if err := RunCC(t.Context(), work, Compiler{Path: "clang"}, []string{"-arch", tt.arch, "-Wall", "-Werror", "-Wl,-fatal_warnings"}, append(objects, filepath.Join(work, "main.c")), bin, work); err != nil {
				t.Fatal(err)
			}
			switch {
			case tt.target == hostTarget():
			case tt.arch == "arm64":
				t.Skip("the program was linked and not run: a Mac with an Intel processor runs none for arm64")
			default:
				if why := hosttest.NoIntel(t); why != "" {
					t.Skip("the program was linked and not run: " + why)
				}
			}
			// The program is one of C, which needs no runtime of Varemara.
			cmd := hosttest.Timed(t, 20, bin)
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != 77 {
				t.Errorf("the program ends with %d (%v), want 77\n%s", code, err, out)
			}
		})
	}
}

// TestAssemblyNotForMac: assembly with an address of 32 bits, which no program for
// macOS has, is an error of the build there.
func TestAssemblyNotForMac(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("an address of 32 bits is refused for macOS, and this machine is %s", runtime.GOOS)
	}
	needCC(t)
	dir := asmProgram(t, map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven + "\n.data\n\t.long seven\n"})
	_, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "app"), Backend: BackendC, Target: "darwin/amd64"})
	if meta := wantError(t, err, obj.TagNotInMachO, "Build->writeAssembly->writeObjectFile->WriteFile->Output.create->writeObjectFile.func1->WriteMachO->writeMachOWithin.NotInMachO"); meta["symbol"] != "seven" {
		t.Errorf("metadata %v, want the symbol seven", meta)
	}
}

// TestAssemblyCache has an assembly file as an input of the cache.
// covers: VR-1187
func TestAssemblyCache(t *testing.T) {
	nativeOnly(t)
	dir := asmProgram(t, map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven})
	opts := Options{Dir: dir, Backend: BackendNative, Cache: filepath.Join(t.TempDir(), "cache")}
	first, _ := cachedBuild(t, opts)
	if again, cached := cachedBuild(t, opts); !cached || string(again) != string(first) {
		t.Errorf("the second build comes from the cache: %v", cached)
	}
	write(t, dir, "seven_amd64.s", strings.Replace(asmSeven, "7", "8", 1))
	if other, cached := cachedBuild(t, opts); cached || string(other) == string(first) {
		t.Errorf("after a change of the assembly file the build comes from the cache: %v", cached)
	}
}
