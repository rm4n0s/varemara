package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNativeRISCV64Refused asks for the checked mode, which the native backend does not
// have for RISC-V: the build says so, and writes nothing.
// covers front: VR-3410
func TestNativeRISCV64Refused(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "app")
	_, err := Build(Options{
		Dir: asmProgram(t, map[string]string{"main.vare": "package main\n\nfunc main() {}\n"}), Output: bin,
		Target: riscvTarget, Backend: BackendNative, Checked: true,
	})
	if err == nil {
		t.Fatal("a native build for RISC-V takes -checked")
	}
	wantError(t, err, TagNotImplemented, "Build->Options.checkRISCV64.NotImplemented")
	const want = "the checked mode of the native backend knows programs for Linux on amd64 only; build through C (-backend c), which is checked on every target"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("the message is %q, want %q in it", err, want)
	}
	if _, err := os.Stat(bin); !os.IsNotExist(err) {
		t.Errorf("there is a program: %v", err)
	}
}
