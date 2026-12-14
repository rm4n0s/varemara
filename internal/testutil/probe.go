package testutil

import (
	"io/fs"
	"testing/fstest"
)

// ReflectProbes are the files of two packages that only a test adds to the
// standard library (see WithFiles): a program that imports one has them
// reach the functions of the package runtime that read what reflect needs
// of a description (SPEC §24.6), from the function init of the package,
// which the program that imports it reaches whatever it calls. The package
// reflect reaches the first (step 40.2: testdata/descriptions/size-reflect), and
// the second only when it has its calls by name (step 40.5), so the probes stay
// for the tests of the descriptions until then.
//
// probe/read reaches runtime.ReflOf: the descriptions of the program carry
// the names and the types of the methods, the tags and the parameters.
// probe/call reaches runtime.MethodFunc as well: every exported method of
// the types that the program puts into an interface stays in it.
var ReflectProbes = map[string]string{
	"probe/read/read.vare": `package read

import "runtime"

func init() { _ = runtime.ReflOf(nil) }
`,
	"probe/call/call.vare": `package call

import "runtime"

func init() {
	_ = runtime.ReflOf(nil)
	_ = runtime.MethodFunc(nil)
}
`,
}

// WithFiles returns the library base with the files added, which are
// given by their paths in it. A test uses it to build a program with
// packages that no program of the compiler has.
func WithFiles(base fs.FS, files map[string]string) fs.FS {
	extra := fstest.MapFS{}
	for name, text := range files {
		extra[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return overlay{base: base, extra: extra}
}

// overlay is a library with files that another one does not have.
type overlay struct {
	base  fs.FS
	extra fstest.MapFS
}

// Open opens a file of the added ones first, and of the base otherwise.
func (o overlay) Open(name string) (fs.File, error) {
	if name == "." {
		return o.base.Open(name)
	}
	if f, err := o.extra.Open(name); err == nil {
		return f, nil
	}
	return o.base.Open(name)
}
