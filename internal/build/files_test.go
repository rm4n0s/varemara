package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

// everyEnding are the files of the directory that TestTargetFiles lists: one
// for each ending and for some that have several, and some whose names have a
// word that looks like an ending and chooses nothing.
var everyEnding = []string{
	"a.vare", "a_libc.vare", "a_sys.vare", "a_hosted.vare", "a_freestanding.vare",
	"b_linux.vare", "b_android.vare", "b_darwin.vare", "b_ios.vare",
	"c_amd64.vare", "c_arm64.vare",
	"d_libc_linux.vare", "d_libc_android.vare", "d_sys_linux_amd64.vare", "d_sys_linux_arm64.vare", "d_linux_arm64.vare", "d_libc_darwin.vare", "d_hosted_ios_arm64.vare",
	"e_test.vare", "e_linux_test.vare", "e_sys_darwin_test.vare",
	"f_amd64.s", "f_sys_linux_amd64.s", "f_libc_amd64.s", "f_arm64.s",
	// No ending: a word that is not one, the whole name, and an ending that stands before such a word.
	"g_unix.vare", "linux.vare", "sys_linux.vare", "g_linux_x.vare", "g_plan9.vare", "g_windows.vare", "g.c", "g_linux.h", "notes_linux.txt",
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
	always := "a g_linux_x g_plan9 g_unix g_windows linux"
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

// TestOtherProcessor: a build for another processor has the assembly files for that one, which the assembler does not
// know yet.
// covers: VR-0023 VR-3294
func TestOtherProcessor(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": asmMain, "seven_amd64.s": asmSeven, "seven_arm64.s": "mov x0, 7\n"})
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{Target: "linux/arm64"}).Load(dir, set, &diags); err != nil {
		t.Fatal(err)
	}
	want := "seven_arm64.s:1:1: the assembler knows the processor amd64 alone, and seven_arm64.s is for arm64\n"
	if got := strings.ReplaceAll(diagnostics(t, set, &diags), dir+"/", ""); got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}
}

// TestFilesFails: a directory that cannot be read.
func TestFilesFails(t *testing.T) {
	_, _, err := targetOf("linux/amd64", "").Files(filepath.Join(t.TempDir(), "none"))
	wantError(t, err, TagPackageReadFailed, "Target.Files.PackageReadFailed")
}
