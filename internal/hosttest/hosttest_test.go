package hosttest

import (
	"debug/macho"
	stderrors "errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestFindGNUAs has programs that say what an assembler says of itself.
func TestFindGNUAs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for name, body := range map[string]string{
		"gnu":   `[ "$1" = --64 ] && echo "GNU assembler (GNU Binutils) 2.45"`,
		"arm":   `echo "Error: unrecognized option $1" >&2; exit 1`,
		"clang": `echo "Apple clang version 21.0.0"`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	in := func(names ...string) []string {
		var paths []string
		for _, n := range names {
			paths = append(paths, filepath.Join(dir, n))
		}
		return paths
	}
	tests := []struct {
		names   []string
		want    string
		refused []string
	}{
		{[]string{"gnu"}, filepath.Join(dir, "gnu"), nil},
		{[]string{"none", "clang", "arm", "gnu"}, filepath.Join(dir, "gnu"), nil},
		{[]string{"clang", "arm"}, "", in("clang", "arm")},
		{[]string{"none"}, "", nil},
	}
	for _, tt := range tests {
		if got, refused := findGNUAs(tt.names); got != tt.want || !slices.Equal(refused, tt.refused) {
			t.Errorf("findGNUAs(%v) = %q, %v, want %q, %v", tt.names, got, refused, tt.want, tt.refused)
		}
	}
}

// TestTwin links the twin of an object file, whose C names its functions as the C
// backend does, with a C program, and runs that.
func TestTwin(t *testing.T) {
	cc, twin := TwinCC(t, "clang")
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	unit := write("unit.c", "int twice(int) __asm__(\"twice\");\nint add(int, int) __asm__(\"add\");\nint twice(int n) { return add(n, n); }\n")
	host := write("host.c", "int twice(int);\nint add(int a, int b) { return a + b; }\nint main(void) { return twice(21); }\n")
	object, bin := filepath.Join(dir, "unit.o"), filepath.Join(dir, "program")
	if out, err := exec.Command(cc, "-c", "-o", object, unit).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if head, err := os.ReadFile(object); err != nil || !strings.HasPrefix(string(head), "\x7fELF") {
		t.Fatalf("the object file is no ELF file: %v", err)
	}
	if twin == "" {
		t.Skip("the object file has no twin on this machine: a Mac that runs programs for x86-64 makes one")
	}
	if out, err := exec.Command("clang", append(TwinFlags(t, twin), "-o", bin, host, twin)...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cmd := Timed(t, 20, bin)
	if out, _ := cmd.CombinedOutput(); cmd.ProcessState.ExitCode() != 42 { // the exit code is in the state
		t.Errorf("the program ends with %d, want 42\n%s", cmd.ProcessState.ExitCode(), out)
	}
}

// TestTwinJoined joins the twins of two object files, whose own linker a Mac does
// not have, and finds no twin when one of the object files has none.
func TestTwinJoined(t *testing.T) {
	cc, twin := TwinCC(t, "clang")
	if twin == "" {
		t.Skip("the object files have no twins on this machine: a Mac that runs programs for x86-64 makes them")
	}
	dir := filepath.Join(t.TempDir(), "with a blank")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var objects []string
	for name, text := range map[string]string{
		"one": "int add(int, int) __asm__(\"add\");\nint twice(int) __asm__(\"twice\");\nint twice(int n) { return add(n, n); }\n",
		"two": "int add(int, int) __asm__(\"add\");\nint add(int a, int b) { return a + b; }\n",
	} {
		source, object := filepath.Join(dir, name+".c"), filepath.Join(dir, name+".o")
		if err := os.WriteFile(source, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(cc, "-c", "-o", object, source).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		objects = append(objects, object)
	}
	other := filepath.Join(dir, "other.o") // one that this compiler did not write
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		objects []string
		want    []string // the names that the twin has, or nil for no twin
	}{
		{"both", objects, []string{"add", "twice"}},
		{"one without a twin", append(slices.Clone(objects), other), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// It fails where the linker reads no object file for Linux, and the
			// twin is there all the same.
			out, err := exec.Command(cc, append([]string{"-nostdlib", "-r", "-o", filepath.Join(dir, "joined.o")}, tt.objects...)...).CombinedOutput()
			file, openErr := macho.Open(twin)
			if tt.want == nil {
				if !stderrors.Is(openErr, fs.ErrNotExist) {
					t.Errorf("there is a twin: %v", openErr)
				}
				return
			}
			if openErr != nil {
				t.Fatalf("%v; the command says %v\n%s", openErr, err, out)
			}
			defer func() { _ = file.Close() }()
			var names []string
			for _, s := range file.Symtab.Syms {
				if s.Sect != 0 {
					names = append(names, s.Name)
				}
			}
			slices.Sort(names)
			if !slices.Equal(names, tt.want) {
				t.Errorf("the twin has %q, want %q", names, tt.want)
			}
		})
	}
}

// TestTimed runs programs with the tool timeout and on a machine without it.
func TestTimed(t *testing.T) {
	for _, tool := range []string{"timeout", "no-such-timeout"} {
		if _, err := exec.LookPath(tool); err != nil && tool == "timeout" {
			t.Log("timeout is not installed: it is not tested")
			continue
		}
		out, err := timed(t.Context(), tool, 20, "sh", []string{"-c", "echo $1; exit 3", "sh", "one two"}).Output()
		var exit *exec.ExitError
		if !stderrors.As(err, &exit) || exit.ExitCode() != 3 || string(out) != "one two\n" {
			t.Errorf("%s: %q, %v", tool, out, err)
		}
		start := time.Now()
		if err := timed(t.Context(), tool, 1, "sleep", []string{"30"}).Run(); err == nil || time.Since(start) > 20*time.Second {
			t.Errorf("%s: a program that sleeps 30 seconds ends with %v after %v", tool, err, time.Since(start))
		}

		// What a program leaves behind holds its output open, and is not waited for.
		start = time.Now()
		out, err = timed(t.Context(), tool, 20, "sh", []string{"-c", "sleep 25 & echo left"}).Output()
		if !stderrors.Is(err, exec.ErrWaitDelay) || string(out) != "left\n" || time.Since(start) > 15*time.Second {
			t.Errorf("%s: a program that leaves another one behind ends with %q, %v after %v", tool, out, err, time.Since(start))
		}
	}
}

// TestOpenLinker: the script of OpenCC leaves out the flags that only the linker of
// Linux knows, and gives the others on as they are.
func TestOpenLinker(t *testing.T) {
	const added = " -Wl,-undefined,dynamic_lookup -Wl,-reproducible"
	for _, tt := range []struct {
		name, want string
		args       []string
	}{
		{"nothing is linked", "-c -no-pie a.c", []string{"-c", "-no-pie", "a.c"}},
		{"flags of Linux", "-O1 a.c" + added, []string{"-O1", "-no-pie", "-Wl,-z,now", "a.c"}},
		{"the names of a library", "-shared a.c" + added, []string{"-shared", "-Xlinker", "--version-script=a, b", "a.c"}},
		{"another word for the linker", "-Xlinker -oso_prefix -Xlinker /a/ a.c" + added, []string{"-Xlinker", "-oso_prefix", "-Xlinker", "/a/", "a.c"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out, err := exec.Command("sh", append([]string{"-c", "cc=echo\n" + openLinker, "cc"}, tt.args...)...).CombinedOutput()
			if got := strings.TrimSpace(string(out)); err != nil || got != tt.want {
				t.Errorf("%v: %q, want %q", err, got, tt.want)
			}
		})
	}
}
