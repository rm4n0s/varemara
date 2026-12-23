package build

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
)

// TestNativeARM64Refused asks for what the native backend does not do for arm64
// yet: the build says so, and writes nothing.
// covers front: VR-3342
func TestNativeARM64Refused(t *testing.T) {
	hello := map[string]string{"main.vare": "package main\n\nfunc main() {}\n"}
	usesC := map[string]string{"main.vare": "package main\n\n//vare:extern\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"}
	for name, tt := range map[string]struct {
		files map[string]string
		opts  Options
		route string
		want  string
	}{
		"-checked": {hello, Options{Checked: true}, "Build->Options.checkARM64.NotImplemented", "the checked mode of the native backend knows amd64 only"},
		"-lib":     {hello, Options{Lib: LibStatic}, "Build->Options.checkARM64.NotImplemented", "no library for arm64"},
		"-cpu":     {hello, Options{CPU: cpu.AES}, "Build->Options.checkARM64.NotImplemented", "-cpu"},
		"-debug":   {hello, Options{Debug: true}, "Build->Options.checkARM64.NotImplemented", "-debug"},
		"a call through reflect": {map[string]string{"main.vare": "package main\n\nimport \"reflect\"\n\nfunc main() { _, _ = reflect.ValueOf(func() {}).Call(nil) }\n"},
			Options{}, "Build->assembleLibrary->askedObjects.NativeNotYet", "cannot build this program yet"},
		"a signal": {map[string]string{"main.vare": "package main\n\nimport (\n\t\"os\"\n\t\"os/signal\"\n)\n\nfunc main() { signal.Ignore(os.Interrupt) }\n"},
			Options{}, "Build->assembleLibrary.NativeNotYet", "cannot build this program yet"},
		"C": {usesC, Options{}, "Build.NotImplemented", "that uses C"},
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
