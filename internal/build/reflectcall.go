package build

import (
	"io/fs"
	"path"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// callFile is the file of the runtime that only a program which calls through
// reflect has in it (SPEC §16.4, §24.6): the call of a function by its
// address, for the native backend. It has no system call in it, so it is the
// same for every layer of the runtime, and its name says the processor alone.
// A build through C writes the call in C (internal/cgen). It is there for x86-64
// alone until step 36.9.
const callFile = "call_amd64.s"

// haltFile is the file of the runtime with the instruction that stops the processor,
// for the panics of a program without an operating system (SPEC §22.10), and
// haltExtern its function there.
const (
	haltFile   = "panic_freestanding_amd64.s"
	haltExtern = "vr_halt"
)

// askedFiles has the assembly files of the runtime that a program has only when it
// reaches the function that is written there.
var askedFiles = []struct {
	extern, file string
	c            bool // a build through C has it too
}{
	{lower.ReflectCallExtern, callFile, false},
	{haltExtern, haltFile, true},
}

// askedObjects returns the assembly of the runtime that the program asks for, and none
// for most programs: a program that never calls through reflect is what it was without
// the file. It fails with PackageReadFailed; a mistake in a file is a diagnostic.
func askedObjects(c *Config, processor string, prog *lower.Program, isNative bool, res *Result) ([]*asm.Object, error) {
	library := c.Std
	if library == nil {
		library = std.FS
	}
	var objects []*asm.Object
	for _, asked := range askedFiles {
		if !isNative && !asked.c || !slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Extern == asked.extern }) {
			continue
		}
		if processor != asm.AMD64 {
			return nil, errors.New(native.TagNativeNotYet, "the native backend cannot build this program yet", "construct", "a call through reflect", "processor", processor)
		}
		full := path.Join(lower.RuntimePath, asked.file)
		content, err := fs.ReadFile(library, full)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
		}
		c.libraryFile(full, content)
		file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
		objects = append(objects, asm.Assemble(file, res.Diags))
	}
	return objects, nil
}
