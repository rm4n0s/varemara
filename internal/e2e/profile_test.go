package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// profileStd runs scripts/profile-std.sh with the compiler and the arguments given, and
// returns what it writes and its exit code. It skips the test where the script cannot ask.
func profileStd(t *testing.T, compiler string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("../../scripts/profile-std.sh", args...)
	cmd.Env = append(os.Environ(), "VAREMARA="+compiler)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if cmd.ProcessState.ExitCode() == 77 {
		t.Skipf("%s", strings.TrimSpace(string(out)))
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestProfileOfTheLibrary: the column "Safety profile" of std/README.md is what the
// compiler says of each package.
//
// covers: VR-2027 VR-2028
func TestProfileOfTheLibrary(t *testing.T) {
	if testing.Short() {
		t.Skip("it looks at every package of the library")
	}
	t.Parallel()
	if out, code := profileStd(t, testutil.BuildCompiler(t), "-check", "-jobs", "4"); code != 0 {
		t.Errorf("scripts/profile-std.sh -check ends with %d:\n%s", code, out)
	}
}

// TestProfileOfTheRuntime: the packages that every program with the profile stands on
// keep its rules, all of them, and the column says so (SPEC §22.8).
//
// covers: VR-3252 VR-3257
func TestProfileOfTheRuntime(t *testing.T) {
	compiler := testutil.BuildLinuxCompiler(t) // it writes no program
	for _, target := range [][]string{nil, {"-target", "freestanding/amd64"}} {
		args := append(append([]string{"dev", "profile", "-all"}, target...), profileBase...)
		out, err := exec.Command(compiler, args...).CombinedOutput()
		if want := strings.Join(profileBase, "\tyes\n") + "\tyes\n"; err != nil || string(out) != want {
			t.Errorf("%s: %v\n%swant\n%s", strings.Join(args, " "), err, out, want)
		}
	}
	readme, err := os.ReadFile("../../std/README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range profileBase {
		row := regexp.MustCompile("(?m)^\\| `" + regexp.QuoteMeta(name) + "` \\|(?:[^|\\n]*\\|){4} yes \\| (yes|no) \\|(?:[^|\\n]*\\|)* `VL-[0-9]{4}`: [^|\\n]* \\|$")
		if !row.Match(readme) {
			t.Errorf("std/README.md does not say yes for %s", name)
		}
	}
}

// profileBase has the packages of the library that have to be in the profile.
var profileBase = []string{"runtime", "mem", "unsafe", "sync/atomic", "math/bits", "cmp", "unicode/utf8"}

// TestProfileStdScript: the script writes the column and nothing else, and with -check it
// says which row is another one.
//
// covers: VR-2028
func TestProfileStdScript(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	text, err := os.ReadFile("../../std/README.md")
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^(\\| `math` \\| .* \\| )(SP-2 pow.vare:[0-9]+)( \\| yes \\| .*)$")
	if !row.Match(text) {
		t.Fatal("std/README.md does not say of math that it breaks SP-2")
	}
	readme := filepath.Join(t.TempDir(), "README.md")
	wrong := "${1}yes${3}"
	if runtime.GOOS == "darwin" {
		wrong = "${1}${2}<br>macOS yes${3}"
	}
	if err := os.WriteFile(readme, row.ReplaceAll(text, []byte(wrong)), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := profileStd(t, compiler, "-check", "-readme", readme, "^math$"); code != 1 || !strings.Contains(out, "> | `math` | SP-2 pow.vare:") {
		t.Errorf("a wrong row: exit code %d and\n%s", code, out)
	}
	if out, code := profileStd(t, compiler, "-readme", readme, "^math$"); code != 0 || out != "" {
		t.Errorf("writing the row: exit code %d and\n%s", code, out)
	}
	written, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != string(text) {
		t.Error("the script writes something else than the column")
	}
	if out, code := profileStd(t, compiler, "-readme", readme, "^nothing$"); code != 2 || !strings.Contains(out, "no package of the table matches ^nothing$") {
		t.Errorf("no package: exit code %d and\n%s", code, out)
	}
}
