package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestKernel builds the example examples/kernel with its scripts, natively and
// through C, and starts it in the emulator: what it writes to its serial port
// is in its want.txt, the same for each.
func TestKernel(t *testing.T) {
	if _, err := exec.LookPath("qemu-system-x86_64"); err != nil {
		t.Skip("qemu-system-x86_64 is not installed")
	}
	dir := filepath.Join(examplesDir, "kernel")
	compiler := testutil.BuildCompiler(t)
	for _, tt := range []struct {
		name, script, cc string
		flags            []string
	}{
		{"native", "run.sh", "", nil},
		{"gcc", "run-c.sh", "gcc", nil},
		{"gcc, release", "run-c.sh", "gcc", []string{"-release"}},
		{"clang", "run-c.sh", "clang", nil},
		{"clang, release", "run-c.sh", "clang", []string{"-release"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cc != "" {
				for _, tool := range []string{tt.cc, "ld"} {
					if _, err := exec.LookPath(tool); err != nil {
						t.Skip(tool + " is not installed")
					}
				}
			}
			// The script works in a directory below this one, which is in
			// the command of the emulator: no process may be left with it.
			work := t.TempDir()
			cmd := exec.Command(filepath.Join(dir, tt.script), tt.flags...)
			cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+work, "XDG_CACHE_HOME="+work, "CC="+tt.cc)
			var out, said bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &said
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v\n%s%s", err, &out, &said)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Errorf("the kernel writes\n%swant\n%s", &out, want)
			}
			if left, err := exec.Command("pgrep", "-af", work).Output(); err == nil {
				t.Errorf("still running:\n%s", left)
			}
		})
	}
}
