package build

import (
	"io/fs"
	"path"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// callFile is the file of the runtime that only a program which calls through
// reflect has in it (SPEC §16.4, §24.6): the call of a function by its
// address, for the native backend. It has no system call in it, so it is the
// same for every layer of the runtime, and its name says the processor alone.
// A build through C writes the call in C (internal/cgen).
const callFile = "call_amd64.s"

// reflectCallObjects returns the assembly of the call that the library makes
// by the address of a function (runtime.CallFunc), when the program has it,
// and none otherwise: a program that never calls through reflect is what it
// was without the file. It fails with PackageReadFailed; a mistake in the file
// is a diagnostic.
func reflectCallObjects(library fs.FS, prog *lower.Program, res *Result) ([]*asm.Object, error) {
	if !slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Extern == lower.ReflectCallExtern }) {
		return nil, nil
	}
	if library == nil {
		library = std.FS
	}
	full := path.Join(lower.RuntimePath, callFile)
	content, err := fs.ReadFile(library, full)
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
	}
	file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
	return []*asm.Object{asm.Assemble(file, res.Diags)}, nil
}
