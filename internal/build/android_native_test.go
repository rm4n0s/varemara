package build

import (
	"debug/elf"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestNativeAndroid builds a complete executable without any NDK. Android and Linux
// share the kernel ABI, but file selection and the cache must distinguish them.
// covers native-arm64: VR-3474
func TestNativeAndroid(t *testing.T) {
	noAndroid(t)
	dir := asmProgram(t, map[string]string{
		"main.vare":         "package main\n\nfunc main() { println(platform()) }\n",
		"name_android.vare": "package main\n\nfunc platform() string { return \"android\" }\n",
		"name_linux.vare":   "//vare:build !android\n\npackage main\n\nfunc platform() string { return \"linux\" }\n",
	})
	cache := t.TempDir()
	for _, tc := range []struct {
		target string
		cached bool
	}{{"android/arm64", false}, {"linux/arm64", false}, {"android/arm64", true}} {
		opts := Options{Backend: BackendNative, Target: tc.target, Dir: dir, Cache: cache, Output: filepath.Join(t.TempDir(), "app")}
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() != 0 || res.Cached != tc.cached {
			t.Fatalf("%s: cached=%v, want %v, diagnostics %v", tc.target, res.Cached, tc.cached, res.Diags)
		}
		f, err := elf.Open(opts.Output)
		if err != nil {
			t.Fatal(err)
		}
		if f.Machine != elf.EM_AARCH64 || f.Type != elf.ET_EXEC || f.Entry == 0 {
			t.Errorf("%s: unexpected ELF header %+v", tc.target, f.FileHeader)
		}
		for _, p := range f.Progs {
			if p.Type == elf.PT_INTERP || p.Type == elf.PT_DYNAMIC {
				t.Errorf("%s needs a dynamic loader", tc.target)
			}
			if p.Type == elf.PT_LOAD && (p.Align < 16384 || p.Off%16384 != p.Vaddr%16384) {
				t.Errorf("%s: segment incompatible with 16 KB pages: %+v", tc.target, p.ProgHeader)
			}
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestNativeAndroidLink checks the transition to the NDK for C calls and libraries.
// covers front: VR-3461
func TestNativeAndroidLink(t *testing.T) {
	noAndroid(t)
	for _, tc := range []struct{ name, dir, kind, layer string }{
		{"shared", "../../testdata/lib/35.4-jni/jni", LibShared, ""},
		{"static", "../../testdata/lib/35.4-jni/jni", LibStatic, ""},
		{"libc", "../../testdata/run/3.4-hello", "", LayerLibc},
		{"system resolver", asmProgram(t, map[string]string{"main.vare": "package main\n\nimport \"net\"\n\nfunc main() { _ = net.IPv4(127, 0, 0, 1) }\n"}), "", ""},
		{"C call", asmProgram(t, map[string]string{"main.vare": "package main\n\n//vare:extern\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"}), "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{Backend: BackendNative, Target: "android/arm64", Dir: tc.dir, Loader: Config{Layer: tc.layer}, Lib: tc.kind, Output: filepath.Join(t.TempDir(), "app")}
			res, err := Build(opts)
			if res.Diags.Len() != 0 {
				t.Fatalf("unexpected diagnostics: %v", res.Diags)
			}
			wantError(t, err, TagNoNDK, "Build->Options.compiler->Options.androidCompiler.NoNDK")
			if _, err := os.Stat(opts.Output); !os.IsNotExist(err) {
				t.Errorf("output after failed link: %v", err)
			}
		})
	}
}

// TestNativeAndroidObject inspects the actual input to NDK Clang. Stop at
// the link so this regression runs even when the SDK is absent.
// covers native-arm64: VR-3475
func TestNativeAndroidObject(t *testing.T) {
	noAndroid(t)
	ndk := fakeNDK(t, t.TempDir(), "28")
	clang := filepath.Join(ndkTools(ndk), "clang")
	if err := os.WriteFile(clang, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	opts := Options{Dir: "../../testdata/lib/35.4-jni/jni", Output: filepath.Join(out, "libjni.so"), Keep: filepath.Join(out, "keep"), Lib: LibShared, Backend: BackendNative, Target: "android/arm64", NDK: ndk}
	res, err := Build(opts)
	if res.Diags.Len() != 0 {
		t.Fatal(diagnostics(t, res.Set, res.Diags))
	}
	meta := wantError(t, err, TagCCFailed, "Build->linkLibrary->RunCC.CCFailed")
	output, _ := meta["output"].(string)
	flags := strings.Split(output, "\n")
	for _, flag := range []string{"--target=aarch64-linux-android28", "-fPIC", "-shared", "libjni.so", "max-page-size=16384", "./program.o", "./start.c", "./log.c", "-llog"} {
		if !slices.Contains(flags, flag) {
			t.Errorf("missing %s in %q", flag, flags)
		}
	}
	f, err := elf.Open(filepath.Join(opts.Keep, "program.o"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if f.Machine != elf.EM_AARCH64 || f.Type != elf.ET_REL {
		t.Fatalf("unexpected object header %+v", f.FileHeader)
	}
	symbols, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Java_org_example_Tally_add", "Java_org_example_Tally_add_1two", "Java_org_example_Tally_add__II", "jni_say"} {
		if !slices.ContainsFunc(symbols, func(s elf.Symbol) bool {
			return s.Name == name && s.Section != elf.SHN_UNDEF && elf.ST_BIND(s.Info) == elf.STB_GLOBAL
		}) {
			t.Errorf("missing global definition of %s", name)
		}
	}
}
