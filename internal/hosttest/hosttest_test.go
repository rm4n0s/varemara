package hosttest

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
	cmd := exec.Command("timeout", "-k", "5", "20", bin)
	if out, _ := cmd.CombinedOutput(); cmd.ProcessState.ExitCode() != 42 { // the exit code is in the state
		t.Errorf("the program ends with %d, want 42\n%s", cmd.ProcessState.ExitCode(), out)
	}
}
