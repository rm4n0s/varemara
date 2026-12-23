package build

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestNativeRISCV64Refused asks for what the native backend does not do for RISC-V:
// the build says so, and writes nothing.
// covers front: VR-3410
func TestNativeRISCV64Refused(t *testing.T) {
	hello := map[string]string{"main.vare": "package main\n\nfunc main() {}\n"}
	usesC := map[string]string{"main.vare": "package main\n\n//vare:extern\nfunc abs(n int32) int32\n\nfunc main() { println(abs(-1)) }\n"}
	for name, tt := range map[string]struct {
		files map[string]string
		opts  Options
		route string
		want  string
	}{
		"-checked": {hello, Options{Checked: true}, "Build->Options.checkRISCV64.NotImplemented", "the checked mode of the native backend knows amd64 only"},
		"stack":    {hello, Options{Stack: true}, "Build->Options.checkRISCV64.NotImplemented", "how much stack"},
		"-flow":    {hello, Options{Flow: "x.json"}, "Build->Options.checkRISCV64.NotImplemented", "-flow"},
		"-lib":     {hello, Options{Lib: LibStatic}, "Build->Options.checkRISCV64.NotImplemented", "no library for riscv64"},
		"-debug":   {hello, Options{Debug: true}, "Build->Options.checkRISCV64.NotImplemented", "-debug"},
		"a call through reflect": {map[string]string{"main.vare": "package main\n\nimport \"reflect\"\n\nfunc main() { _, _ = reflect.ValueOf(func() {}).Call(nil) }\n"},
			Options{}, "Build->assembleLibrary->askedObjects.NativeNotYet", "cannot build this program yet"},
		"a signal": {map[string]string{"main.vare": "package main\n\nimport (\n\t\"os\"\n\t\"os/signal\"\n)\n\nfunc main() { signal.Ignore(os.Interrupt) }\n"},
			Options{}, "Build->assembleLibrary.NativeNotYet", "cannot build this program yet"},
		"C":         {usesC, Options{}, "Build.NotImplemented", "that uses C"},
		"through C": {hello, Options{Backend: BackendC}, "Build.NotImplemented", "this version builds programs for the machine of the compiler"},
	} {
		opts := tt.opts
		opts.Dir, opts.Output, opts.Target = asmProgram(t, tt.files), filepath.Join(t.TempDir(), "app"), riscvTarget
		if opts.Backend == "" {
			opts.Backend = BackendNative
		}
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
	if o := (Options{Backend: BackendNative, Target: riscvTarget}); !o.NoDebugInfo() {
		t.Error("a native build for RISC-V writes debug information")
	}
}
