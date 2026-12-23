package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestRunLeavesNothingAtASignal: "varemara run" removes the directory of the
// program that it built also when a signal ends it while the program runs,
// and the signal ends it as it did before (QUESTIONS 1707).
// covers: VR-3183
func TestRunLeavesNothingAtASignal(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	const program = "package main\n\nimport \"time\"\n\nfunc main() {\n\tprintln(\"runs\")\n\ttime.Sleep(60 * time.Second)\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		signal syscall.Signal
	}{
		{"interrupted from the keyboard", syscall.SIGINT},
		{"asked to end", syscall.SIGTERM},
		{"the terminal has gone", syscall.SIGHUP},
	} {
		t.Run(tt.name, func(t *testing.T) {
			temporary := t.TempDir()
			cmd := exec.Command(compiler, "run", "-backend", "native", dir)
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+temporary)
			// A group of its own, as a shell gives a command: the signal goes
			// to the compiler and to the program, and to nothing of the test.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			stderr, err := cmd.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			line, readErr := bufio.NewReader(stderr).ReadString('\n')
			if err := syscall.Kill(-cmd.Process.Pid, tt.signal); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait() // it fails for a command that a signal ended
			if readErr != nil || line != "runs\n" {
				t.Fatalf("the program printed %q (%v), not its first line", line, readErr)
			}
			status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != tt.signal {
				t.Errorf("the compiler ended with %v, not by the signal %v", cmd.ProcessState, tt.signal)
			}
			left, err := os.ReadDir(temporary)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range left {
				t.Errorf("left in the directory of temporary files: %s", entry.Name())
			}
		})
	}
}
