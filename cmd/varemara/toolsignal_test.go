package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestToolsLeaveNothingAtASignal: the tools that work in a directory of their own
// remove it when the terminal sends a signal to them and to what they started:
// "routes" while the tests run, "mod download" while git fetches a module.
// covers: VR-3201
func TestToolsLeaveNothingAtASignal(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	compiler := testutil.BuildCompiler(t)
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("tests/vare.mod", "module m\n")
	write("tests/m.vare", "package m\n")
	write("tests/m_test.vare", "package m\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestWaits(t *testing.T) { time.Sleep(60 * time.Second) }\n")
	write("wants/vare.mod", "module w\n\nrequire example.com/m v1.0.0\n")
	write("wants/main.vare", "package main\n\nfunc main() {}\n")
	// A git that never ends.
	write("bin/git", "#!/bin/sh\nexec sleep 60\n")
	for _, tt := range []struct {
		name string
		dir  string
		args []string
		made string // the start of the name of the directory
	}{
		{"routes", "tests", []string{"routes", "."}, "varemara-routes-"},
		{"mod download", "wants", []string{"mod", "download"}, ".download-"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			places := t.TempDir() // the temporary files, and the cache with the modules
			cmd := exec.Command(compiler, tt.args...)
			cmd.Dir = filepath.Join(root, tt.dir)
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+places, "XDG_CACHE_HOME="+places,
				"PATH="+filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			var said strings.Builder
			cmd.Stderr = &said
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			ours := func() (names []string) {
				_ = filepath.WalkDir(places, func(path string, d fs.DirEntry, err error) error {
					// What goes away while the walk goes on is no error.
					if err == nil && strings.HasPrefix(d.Name(), tt.made) {
						names = append(names, path)
					}
					return nil
				})
				return names
			}
			made := false
			for range 6000 { // the tool is compiled first, into the empty cache
				if made = len(ours()) > 0; made {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait() // it fails for a command that a signal ended
			if !made {
				t.Fatalf("the tool did not make its directory in five minutes; it said %q", said.String())
			}
			// The compiler does not wait for the tool when the signal ends it.
			left := ours()
			for range 200 {
				if len(left) == 0 {
					break
				}
				time.Sleep(50 * time.Millisecond)
				left = ours()
			}
			for _, path := range left {
				t.Errorf("left: %s", path)
			}
		})
	}
}
