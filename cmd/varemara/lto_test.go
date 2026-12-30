package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// covers: VR-3481
func TestLTOFlags(t *testing.T) {
	for _, command := range []string{"build", "run", "test"} {
		o, _, err := buildFlags(command, []string{"-release", "-lto", "."})
		if err != nil || !o.Release || !o.LTO || o.Backend != "c" {
			t.Fatalf("%s flags: %v %v", command, o.LTO, err)
		}
	}
	for _, enable := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "project")
		args := []string{"transpile", "-release", "-o", dir}
		if enable {
			args = append(args, "-lto")
		}
		var out, stderr bytes.Buffer
		if code := run(append(args, "../../testdata/cperf/tiny"), &out, &stderr); code != 0 {
			t.Fatalf("transpile %d %s", code, stderr.String())
		}
		for name, part := range map[string]string{"sources.json": `"lto": true`, "CMakeLists.txt": "HAS_C_LTO_LINK", "README.md": "LTO plugin"} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || strings.Contains(string(b), part) != enable {
				t.Fatalf("%s LTO=%v: %v", name, enable, err)
			}
		}
	}
}
