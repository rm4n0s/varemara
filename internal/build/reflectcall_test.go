package build

import (
	"io/fs"
	"os"
	"path/filepath"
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
func TestReflectCallFileFails(t *testing.T) {
	dir := t.TempDir()
	prog := `package main

import "reflect"

func f(a int) int { return a }

func main() {
	out, _ := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(1)})
	reflect.FreeResults(out)
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "program")
	res, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Loader: Config{Std: noCallFS{std.FS}}})
	meta := wantError(t, err, TagPackageReadFailed, "Build->assembleLibrary->askedObjects.PackageReadFailed")
	if meta["path"] != "std/runtime/"+callFile+"amd64.s" {
		t.Errorf("metadata path = %v", meta["path"])
	}
	if res == nil {
		t.Errorf("no result next to the error")
	}
}
