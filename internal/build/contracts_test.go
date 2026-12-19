package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// contractProgram is a program with the contracts of SPEC §27.5 in the comments of its
// functions, one of them wrong (it names no parameter): %s is "vet:" or "note".
const contractProgram = `package main

import "fmt"

// %sborrow data
func Inspect(data []byte) int { return len(data) }

// %sown data
func Destroy(data []byte) { free(data) }

// %sresult 1 own
func Create() []byte { return make([]byte, 100) }

// %sborrow data
// %sresult 1 borrow data
func Tail(data []byte) []byte { return data[1:] }

// %sborrow nothing
func Wrong(data []byte) int { return 0 }

func main() {
	data := Create()
	fmt.Println(Inspect(data), len(Tail(data)), Wrong(data))
	Destroy(data)
}
`

// TestContractsChangeNothing builds a program with the contracts of ownership in its comments,
// and the same program with other comments on the same lines: the compiler ignores the
// contracts (SPEC §27.5), so it gives no diagnostic, and the C and the native executable are the
// same bytes.
func TestContractsChangeNothing(t *testing.T) {
	needCC(t)
	for _, backend := range []string{BackendC, BackendNative} {
		t.Run(backend, func(t *testing.T) {
			var outputs [2][]byte
			for i, prefix := range []string{"vet:", "note "} {
				dir := filepath.Join(t.TempDir(), "contracts")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				src := strings.ReplaceAll(contractProgram, "%s", prefix)
				if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
				work := t.TempDir()
				opts := Options{Dir: dir, Output: filepath.Join(work, "program"), Backend: backend}
				if backend == BackendC {
					opts.Keep = filepath.Join(work, "kept")
				}
				res, err := Build(opts)
				if err != nil || res.Diags.Len() != 0 {
					t.Fatalf("%q: err %v, diagnostics:\n%s", prefix, err, diagnostics(t, res.Set, res.Diags))
				}
				out := opts.Output
				if backend == BackendC {
					out = filepath.Join(opts.Keep, "program.c")
				}
				data, err := os.ReadFile(out)
				if err != nil {
					t.Fatal(err)
				}
				// The C names the directory of the source in its #line directives.
				outputs[i] = bytes.ReplaceAll(data, []byte(dir), []byte("DIR"))
			}
			if !bytes.Equal(outputs[0], outputs[1]) {
				t.Errorf("the contracts change the output of the %s backend", backend)
			}
		})
	}
}
