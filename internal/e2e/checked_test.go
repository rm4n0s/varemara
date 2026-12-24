package e2e

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCheckedFile builds every test program and every example natively in the
// checked mode (SPEC §22.4), reads the lowered form that it leaves with -keep,
// and writes it again: the two files are the same, byte for byte. The program
// has no section for a debugger, and the build says that nothing was checked. No
// program is run, so that a machine that is not linux/amd64 writes them too
// (testutil.BuildLinuxCompiler).
// covers: VR-1971 VR-1973 VR-1974 VR-2346
func TestCheckedFile(t *testing.T) {
	compiler := testutil.BuildLinuxCompiler(t)
	var dirs []string
	for _, root := range []string{runDir, examplesDir} {
		mains, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, main := range mains {
			if dir := filepath.Dir(main); !slices.Contains(dirs, dir) && testutil.NativeFor(dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			args := append([]string{"-k", "5", "300", compiler, "build", "-checked"}, testutil.LinuxFlags(t)...)
			if filepath.Base(dir) == "kernel" {
				args = append(args, "-target", "freestanding/amd64")
			}
			if flags, err := os.ReadFile(filepath.Join(dir, "flags")); err == nil {
				if strings.Contains(string(flags), "-cpu") {
					t.Skip("the program is built with -cpu, which the checked mode does not have")
				}
				args = append(args, strings.Fields(string(flags))...)
			}
			keep, program := t.TempDir(), filepath.Join(t.TempDir(), "program")
			out, err := exec.Command("timeout", append(args, "-keep", keep, "-o", program, dir)...).CombinedOutput()
			if err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			if want := "not checked: the validator comes with step 30.8\n"; string(out) != want {
				t.Errorf("the build says %q, want %q", out, want)
			}
			first, err := os.ReadFile(filepath.Join(keep, "program.low"))
			if err != nil {
				t.Fatal(err)
			}
			prog, set, err := lower.ReadFile("program.low", bytes.NewReader(first))
			if appErr, ok := errors.FromError(err); ok {
				t.Fatalf("%v: %v", err, appErr.Metadata)
			}
			var second bytes.Buffer
			if err := lower.WriteFile(&second, prog, set); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second.Bytes()) {
				t.Errorf("read and written again, the file is another one")
			}
			file, err := elf.Open(program)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range file.Sections {
				if strings.HasPrefix(s.Name, ".debug") {
					t.Errorf("the program has the section %s", s.Name)
				}
			}
			if err := file.Close(); err != nil {
				t.Error(err)
			}
		})
	}
}
