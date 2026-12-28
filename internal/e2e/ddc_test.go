package e2e

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const (
	ddcScript    = "../../scripts/ddc.sh"
	noSecondGo   = "no second Go toolchain (set VAREMARA_GO2): only the build without Go's optimizer was compared"
	secondGoName = "VAREMARA_GO2"
)

// secondGo returns the Go command of another toolchain than the one of the
// command go: the one that VAREMARA_GO2 names, or a go1.* in the path; "" when there
// is none. Nothing is fetched.
func secondGo(t *testing.T) string {
	t.Helper()
	version := func(command string) string {
		cmd := exec.Command(command, "env", "GOVERSION")
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
		out, err := cmd.Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	first := version("go")
	if named := os.Getenv(secondGoName); named != "" {
		if v := version(named); v == "" || v == first {
			t.Fatalf("%s names %s, whose version is %q, and go has %q", secondGoName, named, v, first)
		}
		return named
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		found, err := filepath.Glob(filepath.Join(dir, "go1.*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range found {
			if v := version(command); v != "" && v != first {
				return command
			}
		}
	}
	return ""
}

// TestTwoToolchains: scripts/ddc.sh, with a second Go toolchain when there is one,
// finds that the compilers write the same for the thirty programs of
// cmd/mutants/programs.txt. (SPEC §22.13; a run over every program is in the proof
// of step 32.5.)
// covers: VR-2107
func TestTwoToolchains(t *testing.T) {
	args := []string{"-k", "10", "3000", ddcScript, "-programs", "../../cmd/mutants/programs.txt", "go"}
	second := secondGo(t)
	if second != "" {
		args = append(args, second)
	}
	cmd := exec.Command("timeout", args...)
	text, err := cmd.CombinedOutput()
	out := string(text)
	// Without a second toolchain nothing differs, and the work was not done.
	if code := cmd.ProcessState.ExitCode(); second != "" && code != 0 || second == "" && code != 77 {
		t.Fatalf("ddc.sh: exit code %d (%v)\n%s", code, err, out)
	}
	t.Log("\n" + out)
	sums := regexp.MustCompile(`(?m)^compiler (A|B|A without Go's optimizer): (go\S+)(?: -gcflags=all=-N -l)?, sha256 ([0-9a-f]{64})$`).FindAllStringSubmatch(out, -1)
	want := 2
	if second != "" {
		want = 3
	}
	if len(sums) != want {
		t.Fatalf("the script names %d compilers, want %d", len(sums), want)
	}
	for i, a := range sums {
		for _, b := range sums[:i] {
			if a[3] == b[3] {
				t.Errorf("the compilers %q and %q are the same file", a[1], b[1])
			}
		}
	}
	line := regexp.MustCompile(`(?m)^programs: 30   files compared: (\d+) \(native executables, C files\)   different: 0$`).FindStringSubmatch(out)
	if line == nil {
		t.Fatal("the script does not say that 30 programs were the same")
	}
	// One executable and one file of C of each at least.
	if n, err := strconv.Atoi(line[1]); err != nil || testutil.Native() && n < 60 {
		t.Errorf("%s files were compared, want 60 at least (%v)", line[1], err)
	}
	if said := strings.Contains(out, noSecondGo); said != (second == "") {
		t.Errorf("the script says %v that there is no second toolchain, and the second is %q", said, second)
	}
	if second == "" {
		t.Log(noSecondGo)
	}
}

// TestTwoToolchainsDiffer: the script with a compiler that is wrong in one way: it
// names the program and the file, and ends with 1.
// covers: VR-2107 VR-3272
func TestTwoToolchainsDiffer(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	list := filepath.Join(dir, "programs.txt")
	if err := os.WriteFile(list, []byte("3.5-wrap\n9.4-counter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The wrapper finds the program and the directory of -keep among the
	// arguments, and does what the case says for one program and one backend.
	const wrapper = `#!/bin/sh
out= keep= last=
for a in "$@"; do
    case $last in -o) out=$a ;; -keep) keep=$a ;; esac
    last=$a
done
case "$last$keep" in
testdata/run/9.4-counter) wrong=native ;;
testdata/run/9.4-counter*) wrong=c ;;
*) wrong=none ;;
esac
[ "$wrong$CASE" != nativerefuses ] || exit 1
REAL "$@" || exit $?
[ "$wrong$CASE" != nativebyte ] || printf x >> "$out"
[ "$wrong$CASE" != cline ] || echo "/* more */" >> "$keep/threads.c"
[ "$wrong$CASE" != cfile ] || echo "int more;" > "$keep/more.c"
exit 0
`
	wrong := filepath.Join(dir, "wrong")
	if err := os.WriteFile(wrong, []byte(strings.ReplaceAll(wrapper, "REAL", compiler)), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, how string
		want      string
		different int
	}{
		{"nothing", "", "", 0},
		{"a byte of a native program", "byte", "differs 9.4-counter/native/program PLAIN\n", 1},
		{"a line of a file of C", "line", "differs 9.4-counter/c/threads.c PLAIN\n", 1},
		{"a file of C more", "file", "differs 9.4-counter/c/more.c PLAIN\n", 1},
		{"a program that it does not build", "refuses", "differs 9.4-counter/native/program PLAIN\nrefuses native/9.4-counter PLAIN\n", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.how == "refuses" && runtime.GOOS == "darwin" && slices.Contains(build.NativeTargets(), "darwin/"+runtime.GOARCH) {
				// Refusing a native build also omits its whole symbol
				// bundle. The files in it depend on Apple's toolchain.
				bin := testutil.BuildProgram(t, compiler, "../../testdata/run/9.4-counter", "-backend", "native")
				bundle := filepath.Base(bin) + ".dSYM"
				if _, err := os.Stat(bin + ".dSYM"); err == nil {
					var extra strings.Builder
					err := fs.WalkDir(os.DirFS(filepath.Dir(bin)), bundle, func(name string, entry fs.DirEntry, err error) error {
						if err != nil {
							return err
						}
						if !entry.IsDir() {
							extra.WriteString("differs 9.4-counter/native/" + name + " PLAIN\n")
							tt.different++
						}
						return nil
					})
					if err != nil {
						t.Fatal(err)
					}
					tt.want = strings.Replace(tt.want, "refuses native/", extra.String()+"refuses native/", 1)
				} else if !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("timeout", "-k", "10", "600", ddcScript, "-programs", list, "-jobs", "2", "go")
			cmd.Env = append(os.Environ(), "VAREMARA_DDC_A="+compiler, "VAREMARA_DDC_PLAIN="+wrong, "CASE="+tt.how)
			text, err := cmd.CombinedOutput()
			code := cmd.ProcessState.ExitCode()
			want := 77 // there is one toolchain
			if tt.different > 0 {
				want = 1
			}
			_, lines, _ := strings.Cut(string(text), "-gcflags=all=-N -l, sha256 ")
			_, lines, _ = strings.Cut(lines, "\n")
			lines, rest, found := strings.Cut(lines, "programs: 2   files compared: ")
			if code != want || lines != tt.want || !found || !strings.Contains(rest, "different: "+strconv.Itoa(tt.different)+"\n") {
				t.Errorf("exit code %d, want %d (%v)\n%s\nwant the lines\n%s", code, want, err, text, tt.want)
			}
		})
	}
	// What is no Go command, and a call that is wrong.
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{filepath.Join(dir, "no-go")}, "is no Go command"},
		{nil, "usage: scripts/ddc.sh"},
		{[]string{"-x", "go"}, "usage: scripts/ddc.sh"},
		{[]string{"go", "go", "go"}, "usage: scripts/ddc.sh"},
	} {
		cmd := exec.Command(ddcScript, tt.args...)
		text, err := cmd.CombinedOutput()
		if cmd.ProcessState.ExitCode() != 2 || !strings.Contains(string(text), tt.want) {
			t.Errorf("ddc.sh %v: %v\n%s\nwant %q", tt.args, err, text, tt.want)
		}
	}
}
