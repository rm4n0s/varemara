package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// everyEnding are the files of the directory that TestTargetFiles lists: one
// for each ending and for some that have several, and some whose names have a
// word that looks like an ending and chooses nothing.
var everyEnding = []string{
	"a.vare", "a_libc.vare", "a_sys.vare", "a_hosted.vare", "a_freestanding.vare",
	"b_linux.vare", "b_android.vare", "b_darwin.vare", "b_ios.vare",
	"c_amd64.vare", "c_arm64.vare", "c_riscv64.vare",
	"d_libc_linux.vare", "d_libc_android.vare", "d_sys_linux_amd64.vare", "d_sys_linux_arm64.vare", "d_linux_arm64.vare", "d_libc_darwin.vare", "d_hosted_ios_arm64.vare", "d_libc_windows.vare",
	"e_test.vare", "e_linux_test.vare", "e_sys_darwin_test.vare",
	"f_amd64.s", "f_sys_linux_amd64.s", "f_libc_amd64.s", "f_arm64.s", "f_sys_linux_riscv64.s",
	// No ending: a word that is not one, the whole name, and an ending that stands before such a word.
	"g_unix.vare", "linux.vare", "sys_linux.vare", "g_linux_x.vare", "g_plan9.vare", "b_windows.vare", "windows.vare", "g.c", "g_linux.h", "notes_linux.txt",
}

// TestTargetFiles checks which files of a directory belong to a build for each target, by the endings of their names.
// covers: VR-0019 VR-0022 VR-0023 VR-3286 VR-3287 VR-3288 VR-3289 VR-3290
func TestTargetFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range everyEnding {
		write(t, dir, name, "")
	}
	if err := os.Mkdir(filepath.Join(dir, "h_linux.vare"), 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	always := "a g_linux_x g_plan9 g_unix linux windows"
	tests := []struct {
		target, layer string
		want          string // the source files besides those of always, without .vare
		tests         string // the test files, without _test.vare
		assembly      string // the assembly files, without .s
	}{
		{"linux/amd64", LayerLibc, "a_hosted a_libc b_linux c_amd64 d_libc_linux sys_linux", "e_linux e", "f_amd64 f_libc_amd64"},
		{"linux/amd64", LayerSys, "a_hosted a_sys b_linux c_amd64 d_sys_linux_amd64 sys_linux", "e_linux e", "f_amd64 f_sys_linux_amd64"},
		{"linux/arm64", LayerLibc, "a_hosted a_libc b_linux c_arm64 d_libc_linux d_linux_arm64 sys_linux", "e_linux e", "f_arm64"},
		{"linux/arm64", LayerSys, "a_hosted a_sys b_linux c_arm64 d_linux_arm64 d_sys_linux_arm64 sys_linux", "e_linux e", "f_arm64"},
		{"android/arm64", LayerLibc, "a_hosted a_libc b_android b_linux c_arm64 d_libc_android d_libc_linux d_linux_arm64 sys_linux", "e_linux e", "f_arm64"},
		{"android/amd64", LayerSys, "a_hosted a_sys b_android b_linux c_amd64 d_sys_linux_amd64 sys_linux", "e_linux e", "f_amd64 f_sys_linux_amd64"},
		{"darwin/arm64", LayerLibc, "a_hosted a_libc b_darwin c_arm64 d_libc_darwin", "e", "f_arm64"},
		{"darwin/amd64", LayerSys, "a_hosted a_sys b_darwin c_amd64", "e_sys_darwin e", "f_amd64"},
		{"ios/arm64", LayerLibc, "a_hosted a_libc b_darwin b_ios c_arm64 d_hosted_ios_arm64 d_libc_darwin", "e", "f_arm64"},
		{"ios-simulator/arm64", LayerLibc, "a_hosted a_libc b_darwin b_ios c_arm64 d_hosted_ios_arm64 d_libc_darwin", "e", "f_arm64"},
		{"linux/riscv64", LayerLibc, "a_hosted a_libc b_linux c_riscv64 d_libc_linux sys_linux", "e_linux e", ""},
		{"linux/riscv64", LayerSys, "a_hosted a_sys b_linux c_riscv64 sys_linux", "e_linux e", "f_sys_linux_riscv64"},
		{"windows/amd64", LayerLibc, "a_hosted a_libc b_windows c_amd64 d_libc_windows", "e", "f_amd64 f_libc_amd64"},
		{"freestanding/amd64", "", "a_freestanding c_amd64", "e", "f_amd64"},
		// The layer alone says it too.
		{"linux/amd64", LayerFreestanding, "a_freestanding c_amd64", "e", "f_amd64"},
	}
	for _, tt := range tests {
		t.Run(tt.target+" "+tt.layer, func(t *testing.T) {
			target := targetOf(tt.target, tt.layer)
			l := target.list(entries, true)
			var got, gotTests []string
			for _, name := range l.source {
				if base, isTest := strings.CutSuffix(name, TestSuffix); isTest {
					gotTests = append(gotTests, base)
				} else {
					got = append(got, strings.TrimSuffix(name, SourceExt))
				}
			}
			want := strings.Fields(always + " " + tt.want)
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("the source files are\n%s\nwant\n%s", got, want)
			}
			if s := strings.Join(gotTests, " "); s != tt.tests {
				t.Errorf("the test files are %q, want %q", s, tt.tests)
			}
			if s := strings.ReplaceAll(strings.Join(l.assembly, " "), asmExt, ""); s != tt.assembly {
				t.Errorf("the assembly files are %q, want %q", s, tt.assembly)
			}
			if len(l.wrong) != 0 {
				t.Errorf("wrong names: %s", l.wrong)
			}
			if without := target.list(entries, false); slices.ContainsFunc(without.source, func(name string) bool { return strings.HasSuffix(name, TestSuffix) }) {
				t.Errorf("a test file without tests: %s", without.source)
			}
		})
	}
}

// TestWrongNames has the diagnostics of names whose endings stand in the wrong order, or twice: in the program, in a
// package that it imports, in one of the library and in a test file.
// covers: VR-3291
func TestWrongNames(t *testing.T) {
	tests := []struct{ name, want string }{
		{"a_linux_libc.vare", "the ending _linux before _libc"},
		{"a_amd64_linux.vare", "the ending _amd64 before _linux"},
		{"a_arm64_sys.vare", "the ending _arm64 before _sys"},
		{"a_libc_sys.vare", "two layers, _libc and _sys"},
		{"a_linux_linux.vare", "two systems, _linux and _linux"},
		{"a_android_linux_arm64.vare", "two systems, _android and _linux"},
		{"a_windows_libc.vare", "the ending _windows before _libc"},
		{"a_linux_windows.vare", "two systems, _linux and _windows"},
		{"a_sys_amd64_arm64.vare", "two processors, _amd64 and _arm64"},
		{"a_linux_hosted_test.vare", "the ending _linux before _hosted"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "vare.mod", "module m\n")
			write(t, dir, "main.vare", "package main\n\nimport _ \"m/p\"\n\nfunc main() {}\n")
			if err := os.Mkdir(filepath.Join(dir, "p"), 0o755); err != nil {
				t.Fatal(err)
			}
			write(t, dir, "p/p.vare", "package p\n")
			// The file is not read as a part of the package: it would be a mistake.
			write(t, dir, "p/"+tt.name, "package other\n")
			var diags source.Diagnostics
			set := source.NewSet()
			root := dir
			load := (&Config{}).Load
			if strings.HasSuffix(tt.name, TestSuffix) {
				root, load = filepath.Join(dir, "p"), (&Config{}).LoadTest
			}
			if _, err := load(root, set, &diags); err != nil {
				t.Fatal(err)
			}
			want := "p/" + tt.name + ":1:1: the name " + tt.name + " has " + tt.want + ": a name ends in a layer, a system and a processor, one of each at most and in this order (SPEC §23.2)\n"
			if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir+"/", ""); got != want {
				t.Errorf("diagnostics:\n%swant:\n%s", got, want)
			}
		})
	}
}

// TestOtherProcessor: a build takes the assembly files for its own processor, and assembles them for that one.
// covers: VR-0023 VR-3294
func TestOtherProcessor(t *testing.T) {
	const seven = ".text\n.global seven\nseven:\n\tmov w0, 7\n\tret\n"
	dir := asmProgram(t, map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven, "seven_arm64.s": seven,
		"seven_riscv64.s": ".text\n.global seven\nseven:\n\tli a0, 7\n\tret\n"})
	for target, want := range map[string]struct {
		processor string
		code      []byte
	}{
		"linux/amd64":   {asm.AMD64, []byte{0xb8, 7, 0, 0, 0, 0xc3}},
		"linux/arm64":   {asm.ARM64, []byte{0xe0, 0, 0x80, 0x52, 0xc0, 0x03, 0x5f, 0xd6}},
		"linux/riscv64": {asm.RISCV64, []byte{0x13, 0x05, 0x70, 0, 0x67, 0x80, 0, 0}},
	} {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{Target: target}).Load(dir, set, &diags)
		if err != nil || diags.Len() > 0 {
			t.Fatalf("%s: %v\n%s", target, err, diagnostics(t, set, &diags))
		}
		pkg := pkgs[len(pkgs)-1]
		if o := pkg.Assembly; len(o) != 1 || o[0].Processor != want.processor || !bytes.Equal(o[0].Sections[0].Data, want.code) {
			t.Errorf("%s: the package has the assembly %+v", target, o)
		}
		machine := map[string]obj.Machine{asm.AMD64: obj.AMD64, asm.ARM64: obj.ARM64, asm.RISCV64: obj.RISCV64}[want.processor]
		if u := native.AsmUnit(pkg.Assembly[0]); u.Machine != machine {
			t.Errorf("%s: an object file for the processor %d", target, u.Machine)
		}
	}

	// A mistake in the file for one processor is none of a build for the other.
	dir = asmProgram(t, map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven, "seven_arm64.s": asmSeven})
	for target, want := range map[string]string{
		"linux/amd64": "",
		"linux/arm64": "seven_arm64.s:4:6: mov: the instruction takes no name here\n",
	} {
		set := source.NewSet()
		var diags source.Diagnostics
		if _, err := (&Config{Target: target}).Load(dir, set, &diags); err != nil {
			t.Fatal(err)
		}
		if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir+"/", ""); got != want {
			t.Errorf("%s: diagnostics:\n%swant:\n%s", target, got, want)
		}
	}

	// Through C the C compiler gets it as an object file.
	opts := Options{Dir: asmProgram(t, map[string]string{"main.vare": asmMain, "seven_arm64.s": seven}), Output: filepath.Join(t.TempDir(), "app"),
		Backend: BackendC, Target: crossTarget, CC: os.Getenv("VAREMARA_CC_ARM64")}
	if _, err := opts.compiler(targetOf(crossTarget, "")); err != nil {
		t.Skip(err)
	}
	res, err := Build(opts)
	if err != nil || res.Diags.Len() > 0 {
		t.Fatalf("%v\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	runner, err := opts.FindRunner("", exec.LookPath)
	if err != nil {
		t.Skip(err)
	}
	if out, err := runner.Start(opts.Output).CombinedOutput(); err != nil || string(out) != "7\n" {
		t.Errorf("the program for arm64 writes %q (%v), want 7", out, err)
	}
}

// TestFilesFails: a directory that cannot be read.
func TestFilesFails(t *testing.T) {
	_, _, err := targetOf("linux/amd64", "").Files(filepath.Join(t.TempDir(), "none"))
	wantError(t, err, TagPackageReadFailed, "Target.Files.PackageReadFailed")
}
