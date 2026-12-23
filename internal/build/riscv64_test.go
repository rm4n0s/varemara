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
	for name, tt := range map[string]struct {
		opts  Options
		route string
		want  string
	}{
		"-checked": {Options{Checked: true}, "Build->Options.checkRISCV64.NotImplemented", "the checked mode of the native backend knows amd64 only"},
		"stack":    {Options{Stack: true}, "Build->Options.checkRISCV64.NotImplemented", "how much stack"},
		"-flow":    {Options{Flow: "x.json"}, "Build->Options.checkRISCV64.NotImplemented", "-flow"},
		"-debug":   {Options{Debug: true}, "Build->Options.checkRISCV64.NotImplemented", "-debug"},
	} {
		opts := tt.opts
		opts.Dir, opts.Output, opts.Target, opts.Backend = asmProgram(t, hello), filepath.Join(t.TempDir(), "app"), riscvTarget, BackendNative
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
