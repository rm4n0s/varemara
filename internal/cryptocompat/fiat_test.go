package cryptocompat

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestFiatFiles: the files of the fields of the curves that were converted from
// Go's generated ones are what scripts/convert-fiat.py writes, so nobody changed
// one by hand.
func TestFiatFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed: scripts/convert-fiat.py cannot run")
	}
	if _, err := os.Stat(filepath.Join(root, "reference", "go", "src")); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it)")
	}
	cmd := exec.Command(python, "-I", "scripts/convert-fiat.py", "--check")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("scripts/convert-fiat.py --check: %v\n%s", err, out)
	}
}
