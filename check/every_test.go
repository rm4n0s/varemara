package check

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// TestEveryProgram builds every test program and every example natively in the
// checked mode, and reads what the compiler wrote.
func TestEveryProgram(t *testing.T) {
	testbuild.NeedNative(t)
	compiler := testbuild.Compiler(t)
	for _, dir := range testbuild.Programs(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			b := testbuild.Build(t, compiler, dir, testbuild.Flags(t, dir, true)...)
			readBack(t, b.Lowered)
		})
	}
}

// readBack reads the lowered form from its file, and demands that it is the
// same, byte for byte, when it is written again.
func readBack(t *testing.T, name string) *lowered.Program {
	t.Helper()
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	p, err := lowered.Read(text)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if again := lowered.Write(p); !bytes.Equal(again, text) {
		a, b := bytes.Split(text, []byte("\n")), bytes.Split(again, []byte("\n"))
		for i := range min(len(a), len(b)) {
			if !bytes.Equal(a[i], b[i]) {
				t.Fatalf("line %d is\n%s\nand written again\n%s", i+1, a[i], b[i])
			}
		}
		t.Fatalf("the file has %d lines, and %d when it is written again", len(a), len(b))
	}
	return p
}
