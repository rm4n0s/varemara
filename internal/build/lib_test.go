package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestLibraryNames: the names of a library and of its header.
// covers: VR-3310
func TestLibraryNames(t *testing.T) {
	for _, tt := range []struct{ kind, target, name, output, header string }{
		{LibStatic, "linux/amd64", "tally", "libtally.a", "tally.h"},
		{LibShared, "linux/amd64", "tally", "libtally.so", "tally.h"},
		{LibStatic, "darwin/arm64", "tally", "libtally.a", "tally.h"},
		{LibShared, "darwin/arm64", "tally", "libtally.dylib", "tally.h"},
		{LibStatic, windowsTarget, "tally", "libtally.a", "tally.h"},
		{LibShared, windowsTarget, "tally", "tally.dll", "tally.h"},
		{"", "", "", "out/libtally.so.1.2", "out/tally.h"},
		{"", "", "", "out/tally.so", "out/tally.h"},
		{"", "", "", "out/lib.so", "out/lib.h"},
		{"", "", "", "lib/tally", "lib/tally.h"},
	} {
		if tt.kind != "" {
			if got := LibraryOutput(tt.kind, tt.name, tt.target); got != tt.output {
				t.Errorf("the %s library of %s is %s, want %s", tt.kind, tt.name, got, tt.output)
			}
		}
		if got := headerOf(filepath.FromSlash(tt.output)); got != filepath.FromSlash(tt.header) {
			t.Errorf("the header of %s is %s, want %s", tt.output, got, tt.header)
		}
	}
}

// TestLibraryMistakes has the packages that are no library.
// covers: VR-3308
func TestLibraryMistakes(t *testing.T) {
	for _, tt := range []struct{ name, text, want string }{
		{"a function main", "package main\n\n//vare:export f\nfunc f() {}\n\nfunc main() {}\n",
			"main.vare:6:6: a library has no function main: the program that loads it has one (SPEC §23.3)\n"},
		{"nothing exported", "package main\n\nimport \"os/signal\"\n\nfunc f() { signal.Ignore() }\n",
			"main.vare:1:9: a library has a function with //vare:export, for the program that loads it to call, and this one has none (SPEC §23.3)\n"},
		{"both", "package main\n\nfunc main() {}\n",
			"main.vare:1:9: a library has a function with //vare:export, for the program that loads it to call, and this one has none (SPEC §23.3)\n" +
				"main.vare:3:6: a library has no function main: the program that loads it has one (SPEC §23.3)\n"},
		{"another package", "package other\n\n//vare:export f\nfunc f() {}\n", "main.vare:1:9: package other is not a program: a program is the package main\n"},
	} {
		dir := t.TempDir()
		write(t, dir, "main.vare", tt.text)
		output := filepath.Join(t.TempDir(), "liba.a")
		res, err := Build(Options{Dir: dir, Output: output, Lib: LibStatic, Backend: BackendC})
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got := strings.ReplaceAll(diagnostics(t, res.Set, res.Diags), dir+string(filepath.Separator), ""); got != tt.want {
			t.Errorf("%s:\n%swant:\n%s", tt.name, got, tt.want)
		}
		if _, err := os.Stat(output); err == nil {
			t.Errorf("%s: a library was written", tt.name)
		}
	}
}

// TestLibraryErrors: what cannot be written.
func TestLibraryErrors(t *testing.T) {
	if _, err := FindCC(""); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\n//vare:export f\nfunc f() {}\n")
	// The header is a directory already.
	out := t.TempDir()
	if err := os.MkdirAll(filepath.Join(out, "a.h"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Build(Options{Dir: dir, Output: filepath.Join(out, "liba.a"), Lib: LibStatic, Backend: BackendC})
	wantError(t, err, TagHeaderWriteFailed, "Build->linkLibrary.HeaderWriteFailed")
	// The archive is a directory.
	if err := os.MkdirAll(filepath.Join(out, "libb.a"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = Build(Options{Dir: dir, Output: filepath.Join(out, "libb.a"), Lib: LibStatic, Backend: BackendC})
	wantError(t, err, TagOutputIsDirectory, "Build->Options.finish.OutputIsDirectory")
	// The program that writes archives fails.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "ar"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(filepath.ListSeparator)+os.Getenv("PATH"))
	_, err = Build(Options{Dir: dir, Output: filepath.Join(out, "libc.a"), Lib: LibStatic, Backend: BackendC})
	wantError(t, err, TagArchiveFailed, "Build->linkLibrary->archive.ArchiveFailed")
	// Nothing is left of them.
	if left, err := os.ReadDir(out); err != nil || len(left) != 2 {
		t.Errorf("the directory has %v (%v), want a.h and libb.a", left, err)
	}
}

// TestLibraryWithComma: the name of a library and the directory of temporary files may
// have a comma, at which the C compiler takes its flag -Wl apart.
func TestLibraryWithComma(t *testing.T) {
	needCC(t)
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\n//vare:export half\nfunc half(x int64) int64 { return x / 2 }\n")
	temp := filepath.Join(t.TempDir(), "a,b")
	if err := os.Mkdir(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	for _, kind := range LibraryKinds() {
		output := filepath.Join(temp, LibraryOutput(kind, "one,two", ""))
		res, err := Build(Options{Dir: dir, Output: output, Lib: kind, Backend: BackendC})
		if err != nil || res.Diags.Len() > 0 {
			t.Errorf("%s: %v, %s", kind, err, diagnostics(t, res.Set, res.Diags))
			continue
		}
		if _, err := os.Stat(output); err != nil {
			t.Error(err)
		}
	}
}

// TestArFor: the program that writes the archive for this machine and for another one.
func TestArFor(t *testing.T) {
	if hostTarget() == crossTarget {
		t.Skip("this machine is the target")
	}
	for _, tt := range []struct {
		target string
		there  []string
		want   string
	}{
		{"", []string{"ar", "llvm-ar"}, "/usr/bin/ar"},
		{"", []string{"llvm-ar"}, "/usr/bin/llvm-ar"},
		{"", nil, "ar"},
		{crossTarget, []string{"ar", "llvm-ar", "aarch64-linux-gnu-ar"}, "/usr/bin/aarch64-linux-gnu-ar"},
		{crossTarget, []string{"ar", "llvm-ar"}, "/usr/bin/llvm-ar"},
		{windowsTarget, []string{"ar", "llvm-ar", "aarch64-linux-gnu-ar", "x86_64-w64-mingw32-ar"}, "/usr/bin/x86_64-w64-mingw32-ar"},
		{windowsTarget, []string{"ar", "llvm-ar"}, "/usr/bin/llvm-ar"},
	} {
		if got := arFor(targetOf(tt.target, ""), lookIn(tt.there...)); got != tt.want {
			t.Errorf("the ar for %q with %q is %s, want %s", tt.target, tt.there, got, tt.want)
		}
	}
}

// TestHeaderFlags: the header of a static library names the flags of //vare:link, and the one of a shared library, which
// has them itself, does not.
func TestHeaderFlags(t *testing.T) {
	if _, err := FindCC(""); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "//vare:link -lm\npackage main\n\n//vare:extern sqrt\nfunc sqrt(x float64) float64\n\n//vare:export root\nfunc root(x float64) float64 { return sqrt(x) }\n")
	for _, tt := range []struct{ kind, link string }{{LibStatic, "/* Link with: -lm */\n"}, {LibShared, ""}} {
		output := filepath.Join(t.TempDir(), LibraryOutput(tt.kind, "root", ""))
		res, err := Build(Options{Dir: dir, Output: output, Lib: tt.kind, Backend: BackendC})
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() > 0 {
			t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
		}
		got, err := os.ReadFile(headerOf(output))
		if err != nil {
			t.Fatal(err)
		}
		want := "/* Written by the Varemara compiler from " + filepath.Base(dir) + ". Do not edit. */\n" + tt.link + "#include <stdint.h>\ndouble root(double x);\n"
		if string(got) != want {
			t.Errorf("%s: the header is\n%swant\n%s", tt.kind, got, want)
		}
	}
}

// TestLibraryInProfile: a library keeps the rules of the safety profile, its start
// too, and the file of -flow has the addresses of a library that the native backend
// wrote: those in the object of a static library, and in the file of a shared one.
// covers: VR-2020 VR-2042
func TestLibraryInProfile(t *testing.T) {
	if _, err := FindCC(""); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport \"runtime\"\n\n//vare:panic\nfunc onPanic(p *runtime.Panic) {\n\tfor {\n\t}\n}\n\n//vare:export half\nfunc half(n int32) int32 { return n / 2 }\n")
	for _, tt := range []struct{ backend, kind, addresses string }{
		{BackendC, LibStatic, "none"},
		{BackendC, LibShared, "none"},
		{BackendNative, LibStatic, "object"},
		{BackendNative, LibShared, "executable"},
	} {
		t.Run(tt.backend+"/"+tt.kind, func(t *testing.T) {
			if tt.backend == BackendNative {
				nativeOnly(t)
				hosttest.LinuxAMD64(t, "the linker that makes a library of native code")
			}
			hosttest.NeedRuntime(t) // the library is one for this machine
			work := t.TempDir()
			res, err := Build(Options{Dir: dir, Output: filepath.Join(work, LibraryOutput(tt.kind, "half", "")), Lib: tt.kind, Backend: tt.backend, Profile: "safety", StackLimit: 1 << 20, Flow: filepath.Join(work, "flow.json")})
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() > 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
			}
			text, err := os.ReadFile(filepath.Join(work, "flow.json"))
			if err != nil {
				t.Fatal(err)
			}
			var file flowFile
			if err := json.Unmarshal(text, &file); err != nil {
				t.Fatal(err)
			}
			i := slices.IndexFunc(file.Functions, func(f flowFunc) bool { return f.Symbol == "half" })
			if i < 0 || file.Addresses != tt.addresses || (file.Functions[i].Address != "") != (tt.backend == BackendNative) {
				t.Errorf("the addresses are %q, and the function is number %d of %d", file.Addresses, i, len(file.Functions))
			}
		})
	}
}
