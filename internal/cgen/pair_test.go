package cgen_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestPairReference retains the pre-migration side of TestCProjectPair.
// Only the test binary contains the one-file fixture generator.
func TestPairReference(t *testing.T) {
	dir := t.TempDir()
	text := generateAs(t, "testdata/pair", false, cgen.Options{SymbolPrefix: hostPrefix()}, lower.Options{Debug: true})
	file, app := filepath.Join(dir, "pair.c"), filepath.Join(dir, "app")
	if err := os.WriteFile(file, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	cc := hosttest.OpenCC(t, "clang")
	for _, order := range [][]string{{file, "testdata/pair/caller.c"}, {"testdata/pair/caller.c", file}} {
		args := append(cgen.Flags(false), "-o", app)
		if out, err := hosttest.Timed(t, 60, cc, append(args, order...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		if out, err := hosttest.Timed(t, 15, app).CombinedOutput(); err != nil || string(out) != "42\n" {
			t.Fatalf("%v %s", err, out)
		}
	}
}
