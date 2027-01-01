package scripts

import (
	"os"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestBidiTables checks byte-for-byte regeneration without network access.
func TestBidiTables(t *testing.T) {
	if _, err := os.Stat("../reference/ucd-17.0.0"); os.IsNotExist(err) {
		t.Skip("Unicode data absent: python3 scripts/bidi.py --fetch --check")
	} else if err != nil {
		t.Fatal(err)
	}
	tools := pythons()
	if len(tools) == 0 {
		t.Skip("python3 is required to regenerate the bidi tables")
	}
	for _, python := range tools {
		for i := 0; i < 2; i++ {
			cmd := hosttest.Timed(t, 30, python, "-B", "bidi.py", "--check")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("regeneration %d: %s: %v", i, out, err)
			}
		}
	}
}
