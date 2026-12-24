package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCallsC: a function of C counts in a file of the program and in one of a package
// below it, but not in a file that the tests of a package read. The program itself may
// stand in a directory testdata.
func TestCallsC(t *testing.T) {
	const extern = "package p\n\n//vare:extern puts\nfunc puts(s *byte) int32\n"
	for _, tt := range []struct {
		name string
		file string
		want bool
	}{
		{"a file of the program", "main.vare", true},
		{"a package below it", "sub/sub.vare", true},
		{"what the tests read", "testdata/run/main.vare", false},
		{"no file in Varemara", "main.txt", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "testdata")
			file := filepath.Join(dir, filepath.FromSlash(tt.file))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(extern), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := callsC(t, dir); got != tt.want {
				t.Errorf("callsC is %v, want %v", got, tt.want)
			}
		})
	}
}
