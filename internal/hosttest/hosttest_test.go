package hosttest

import (
	"os"
	"path/filepath"
	"slices"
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
