package build

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/std"
)

// noCallFS is the standard library without a readable file for the call of a
// function by its address.
type noCallFS struct{ fs.FS }

func (f noCallFS) ReadFile(name string) ([]byte, error) {
	if name == "runtime/"+callFile+"amd64.s" {
		return nil, fs.ErrPermission
	}
	return fs.ReadFile(f.FS, name)
}

// TestReflectCallFileFails builds a program that calls through reflect with a
// library whose file for the call cannot be read: PackageReadFailed, with the
// path of the file, from the function that reads it (M40 review, finding 12).
// The freestanding program is built on every machine.
func TestReflectCallFileFails(t *testing.T) {
	const call = `
func f(a int) int { return a }

%s {
	out, _ := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(1)})
	reflect.FreeResults(out)
}
`
	const imports = "package main\n\nimport \"reflect\"\n"
	tests := []struct {
		name, program, target, route string
	}{
		{"hosted", imports + fmt.Sprintf(call, "func main()"), "", "Build->assembleLibrary->askedObjects.PackageReadFailed"},
		{"freestanding", strings.Replace(freeHook, "package main\n", imports, 1) + fmt.Sprintf(call, "//vare:export\nfunc kmain()"), TargetFreestanding, "Build->assembleLibrary->askedObjects.PackageReadFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.target == "" {
				nativeOnly(t)
			}
			dir := t.TempDir()
			write(t, dir, "main.vare", tt.program)
			bin := filepath.Join(t.TempDir(), "program")
			res, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Target: tt.target, Loader: Config{Std: noCallFS{std.FS}}})
			if err == nil && res.Diags.Len() > 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
			}
			meta := wantError(t, err, TagPackageReadFailed, tt.route)
			if meta["path"] != "std/runtime/"+callFile+"amd64.s" {
				t.Errorf("metadata path = %v", meta["path"])
			}
			if res == nil {
				t.Errorf("no result next to the error")
			}
		})
	}
}
