package build

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// TestProgramNotBusy writes programs and starts them in several goroutines, as
// "varemara test dir/..." does: a program that is started while another one is
// being written must not keep that file open, or the system refuses to run it
// ("text file busy").
func TestProgramNotBusy(t *testing.T) {
	path, err := exec.LookPath("true")
	if err != nil {
		t.Skip("no program true on this machine")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			name := filepath.Join(dir, "program"+strconv.Itoa(i))
			for range 100 {
				err := WriteFile("ProgramWrite", name, 0o755, func(w io.Writer) error {
					_, err := w.Write(content)
					return err
				})
				if err != nil {
					t.Error(err)
					return
				}
				if err := exec.Command(name).Run(); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
}
