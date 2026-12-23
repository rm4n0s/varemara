package build

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestNativeARM64Refused asks for what the native backend does not do for arm64
// yet: the build says so, and writes nothing.
// covers front: VR-3342
func TestNativeARM64Refused(t *testing.T) {
	t.Setenv(SysrootVariable, "")
	hello := map[string]string{"main.vare": "package main\n\nfunc main() {}\n"}
	usesC := map[string]string{"main.vare": "package main\n\n//vare:extern\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"}
	for name, tt := range map[string]struct {
		files map[string]string
		opts  Options
		route string
		want  string
	}{
		"-checked": {hello, Options{Checked: true}, "Build->Options.checkARM64.NotImplemented", "the checked mode of the native backend knows amd64 only"},
		"-debug":   {hello, Options{Debug: true}, "Build->Options.checkARM64.NotImplemented", "-debug"},
		"a call through reflect": {map[string]string{"main.vare": "package main\n\nimport \"reflect\"\n\nfunc main() { _, _ = reflect.ValueOf(func() {}).Call(nil) }\n"},
			Options{}, "Build->assembleLibrary->askedObjects.NativeNotYet", "cannot build this program yet"},
		"a signal": {map[string]string{"main.vare": "package main\n\nimport (\n\t\"os\"\n\t\"os/signal\"\n)\n\nfunc main() { signal.Ignore(os.Interrupt) }\n"},
			Options{}, "Build->assembleLibrary.NativeNotYet", "cannot build this program yet"},
		"C without a compiler for it": {usesC, Options{}, "Build->Options.compiler.NoSysroot", "needs the headers and the libraries of that system"},
	} {
		opts := tt.opts
		opts.Dir, opts.Output = asmProgram(t, tt.files), filepath.Join(t.TempDir(), "app")
		opts.Backend, opts.Target = BackendNative, crossTarget
		res, err := Build(opts)
		if err == nil {
			t.Errorf("%s: no error, and the diagnostics %v", name, res.Diags)
			continue
		}
		wantError(t, err, tt.route[strings.LastIndex(tt.route, ".")+1:], tt.route)
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: the message is %q, want %q in it", name, err, tt.want)
		}
	}
	if o := (Options{Backend: BackendNative, Target: crossTarget}); !o.NoDebugInfo() {
		t.Error("a native build for arm64 writes debug information")
	}
	if o := (Options{Backend: BackendC, Target: crossTarget}); o.NoDebugInfo() {
		t.Error("a build through C for arm64 writes none")
	}
}

// TestVectorsARM64: a native program for arm64 has the versions with vectors of the library
// in it, and with -no-simd it has none (SPEC §5.4).
// covers native: VR-3341
func TestVectorsARM64(t *testing.T) {
	dir := asmProgram(t, map[string]string{"main.vare": "package main\n\nimport \"simd\"\n\nfunc main() { println(simd.Enabled()) }\n"})
	for _, noSIMD := range []bool{false, true} {
		opts := Options{Dir: dir, Backend: BackendNative, Target: crossTarget, NoSIMD: noSIMD, Output: filepath.Join(t.TempDir(), "app")}
		runner, err := opts.FindRunner("", exec.LookPath)
		if err != nil {
			t.Skip(err)
		}
		if _, err := Build(opts); err != nil {
			t.Fatal(err)
		}
		out, err := runner.Start(opts.Output).CombinedOutput()
		if want := fmt.Sprintln(!noSIMD); err != nil || string(out) != want {
			t.Errorf("without vectors: %v: %v, %q, want %q", noSIMD, err, out, want)
		}
	}
}

// TestCacheOfTargets builds one program for two targets with one cache: each has a
// place of its own there, and the second build of each comes from it.
// covers native: VR-3335
func TestCacheOfTargets(t *testing.T) {
	nativeOnly(t)
	dir, cache := asmProgram(t, map[string]string{"main.vare": "package main\n\nfunc main() { println(7) }\n"}), t.TempDir()
	programs := map[string][]byte{}
	for _, target := range []string{"", crossTarget, "linux/amd64", crossTarget} {
		program, cached := cachedBuild(t, Options{Dir: dir, Backend: BackendNative, Target: target, Cache: cache})
		key := targetOf(target, "").String()
		before, again := programs[key]
		if cached != again || again && !bytes.Equal(program, before) {
			t.Errorf("%q: the program comes from the cache: %v, want %v and the same bytes", target, cached, again)
		}
		programs[key] = program
	}
	if bytes.Equal(programs[nativeTarget], programs[crossTarget]) {
		t.Error("the program for arm64 is that for x86-64")
	}
}
