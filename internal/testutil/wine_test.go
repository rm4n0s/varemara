package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestWithoutWine: the lines that Wine 11.23 wrote go, and what the program says stays. The one about the memory of a process
// goes only when that may be a process of Wine.
func TestWithoutWine(t *testing.T) {
	const wine, memory = "wine client error:ec: sendmsg: Bad file descriptor\n", "tcache_thread_shutdown(): unaligned tcache chunk detected\n"
	for _, tt := range []struct{ text, want, separated string }{
		{wine, "", ""},
		{"panic: x\n" + wine + "exit\n", "panic: x\nexit\n", "panic: x\nexit\n"},
		{"my wine client error:ec: x\n", "my wine client error:ec: x\n", "my wine client error:ec: x\n"},
		{"a\n" + memory + "b", "a\nb", "a\n" + memory + "b"},
		{"free(): invalid pointer\n", "free(): invalid pointer\n", "free(): invalid pointer\n"},
		{"", "", ""},
	} {
		if got := string(withoutWine([]byte(tt.text), []string{"HOME=/"})); got != tt.want {
			t.Errorf("%q is %q, want %q", tt.text, got, tt.want)
		}
		if got := string(withoutWine([]byte(tt.text), []string{wineStderrVar + "=/x"})); got != tt.separated {
			t.Errorf("%q with files for Wine is %q, want %q", tt.text, got, tt.separated)
		}
	}
}

// TestSeparateWine: a process of Wine itself writes into a file with its command line, and the program under test, and any
// other process, where it was told to.
func TestSeparateWine(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("separating Wine output requires Linux LD_PRELOAD and /proc/self/cmdline")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip(err)
	}
	env := separateWine(t)
	if len(env) != 2 {
		t.Fatalf("the variables are %q", env)
	}
	files, _ := strings.CutPrefix(env[1], wineStderrVar+"=")
	script := filepath.Join(t.TempDir(), "wine")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho said >&2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args []string
		own  bool
	}{
		{[]string{script, `C:\windows\system32\winedevice.exe`}, true},
		{[]string{script, "/usr/bin/wineserver"}, true},
		{[]string{script, "/tmp/program.exe"}, false},
		{[]string{"/bin/sh", "-c", `echo said >&2 # C:\windows\`}, false},
	} {
		before, err := filepath.Glob(filepath.Join(files, "*"))
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(tt.args[0], tt.args[1:]...)
		var stderr bytes.Buffer
		cmd.Env, cmd.Stderr = append(os.Environ(), env...), &stderr
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		after, err := filepath.Glob(filepath.Join(files, "*"))
		if err != nil {
			t.Fatal(err)
		}
		if got := stderr.String(); (got == "") != tt.own || (len(after) > len(before)) != tt.own {
			t.Errorf("%q wrote %q, and there are %d files after %d", tt.args, got, len(after), len(before))
		}
		if tt.own {
			i := slices.IndexFunc(after, func(name string) bool { return !slices.Contains(before, name) })
			if i < 0 {
				t.Fatal("Wine did not create its stderr file")
			}
			text, err := os.ReadFile(after[i])
			if err != nil || !strings.Contains(string(text), tt.args[1]) || !strings.HasSuffix(string(text), "\nsaid\n") {
				t.Errorf("the file of %q has %q (%v)", tt.args, text, err)
			}
		}
	}
}
