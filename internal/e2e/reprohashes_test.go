package e2e

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestReproHashes runs scripts/repro-hashes.sh with a compiler that writes its flags and
// the program into the output: the file has a line for each program and each target, -check
// finds the line that is another one, and a program that is not built is a failure.
func TestReproHashes(t *testing.T) {
	const script = "../../scripts/repro-hashes.sh"
	if err := exec.Command("git", "rev-parse", "HEAD").Run(); err != nil {
		t.Skip("the tree is no git repository: the hashes belong to a commit")
	}
	dir := t.TempDir()
	compiler := filepath.Join(dir, "varemara")
	const text = "#!/bin/sh\ncase \"$*\" in *\"$REFUSES\"*) echo no >&2; exit 1 ;; esac\nall=$*\nwhile [ \"$1\" != -o ]; do shift; done\necho \"${all%% -o *} $3 $MORE\" > \"$2\"\n"
	if err := os.WriteFile(compiler, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "hashes")
	run := func(exit int, env []string, args ...string) string {
		t.Helper()
		cmd := exec.Command(script, args...)
		cmd.Env = slices.Concat(os.Environ(), []string{"VAREMARA=" + compiler, "REFUSES=nothing"}, env)
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != exit {
			t.Errorf("%q: %v, want the exit code %d\n%s", args, err, exit, out)
		}
		return string(out)
	}
	if got, want := run(0, nil, "-o", file), "programs: 81   targets: 3   written: "+file+"\n"; got != want {
		t.Errorf("the script prints %q, want %q", got, want)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	hash := func(target, program, flags string) string {
		sum := sha256.Sum256([]byte("build -no-cache -backend native -target " + target + flags + " testdata/run/" + program + " \n"))
		return hex.EncodeToString(sum[:]) + "  " + target + "/" + program
	}
	if len(lines) != 1+90 || !strings.HasPrefix(lines[0], "# commit ") {
		t.Errorf("%d lines, the first of them %q", len(lines), lines[0])
	}
	for _, want := range []string{
		hash("linux/amd64", "3.5-wrap", ""), hash("linux/arm64", "3.5-wrap", ""), hash("linux/riscv64", "3.5-wrap", ""),
		hash("linux/arm64", "27.10-mcdc", " -covermode mcdc"),
		"# linux/arm64/3.4-extern: some of its functions are in C, or in assembly for another processor",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("no line %q in\n%s", want, data)
		}
	}
	for _, tt := range []struct {
		name string
		exit int
		env  []string
		args []string
		want []string
	}{
		{"the same", 0, nil, []string{"linux/arm64"}, []string{"programs: 27   targets: 1   differences: 0\n"}},
		{"the same for RISC-V", 0, nil, []string{"linux/riscv64"}, []string{"programs: 27   targets: 1   differences: 0\n"}},
		{"others", 1, []string{"MORE=x"}, []string{"linux/arm64"}, []string{"< " + hash("linux/arm64", "3.5-wrap", "") + "\n", "programs: 27   targets: 1   differences: 27\n"}},
		{"not built", 1, []string{"REFUSES=linux/arm64 -o"}, []string{"linux/arm64"}, []string{"repro-hashes.sh: linux/arm64/3.5-wrap is not built:\nno\n"}},
	} {
		got := run(tt.exit, tt.env, append([]string{"-check", file}, tt.args...)...)
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: the script prints\n%s\nwant %q", tt.name, got, want)
			}
		}
	}
	if err := os.WriteFile(file, []byte("# commit 0123\n"+strings.Join(lines[1:], "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run(0, nil, "-check", file, "linux/amd64"); !strings.HasPrefix(got, "the file is of another commit: commit 0123\n") {
		t.Errorf("the script does not say that the commit is another one:\n%s", got)
	}
	for _, args := range [][]string{{"-x"}, {"-o"}, {"windows/amd64"}, {"-check", filepath.Join(dir, "none")}, {"-o", file, "-check", file}} {
		if got := run(2, nil, args...); !strings.HasPrefix(got, "scripts/repro-hashes.sh [-o FILE") {
			t.Errorf("%q: the script prints %q", args, got)
		}
	}
}
