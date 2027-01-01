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
// same for every layer of the runtime. Outside Windows and Apple arm64 it is
// call_amd64.s, call_arm64.s, call_riscv64.s. A build through C writes the call in C
// (internal/cgen).
const callFile = "call_"

// callFileWindows is the one for the calling convention of Windows.
const callFileWindows = "reflect_windows_"

// haltFile is the start of the name of the file of the runtime with the instruction that stops the processor,
// for the panics of a program without an operating system (SPEC §22.10), and
// haltExtern its function there.
const (
	haltFile   = "panic_freestanding_"
	haltExtern = "vr_halt"
)

// askedFiles has the assembly files of the runtime that a program has only when it
// reaches the function that is written there.
var askedFiles = []struct {
	extern, file string // the name of the file goes on with the processor, .s
	c            bool   // a build through C has it too
	system       string // the only system that has it, or "" for all but Windows, which has a convention of its own
}{
	{lower.ReflectCallExtern, callFile, false, ""},
	{lower.ReflectCallExtern, callFileWindows, false, systemWindows},
	{haltExtern, haltFile, true, ""},
	{"vr_jump_save", "jump_windows_", true, systemWindows},        // the jump back of a test (SPEC §15)
	{"vr_windows_call5", "call_windows_", true, systemWindows},    // the call of a function of the system by its address
	{"vr_windows_call7", "connect_windows_", true, systemWindows}, // ConnectEx
}

// askedObjects returns the assembly of the runtime that the program asks for, and none
// for most programs: a program that never calls through reflect is what it was without
// the file. It fails with PackageReadFailed; a mistake in a file is a diagnostic.
func askedObjects(c *Config, target Target, prog *lower.Program, isNative bool, res *Result) ([]*asm.Object, error) {
	library := c.Std
	if library == nil {
		library = std.FS
	}
	var objects []*asm.Object
	for _, asked := range askedFiles {
		if !isNative && !asked.c || asked.system != target.System && (asked.system != "" || target.System == systemWindows) || !slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Extern == asked.extern }) {
			continue
		}
		filePrefix := asked.file
		if filePrefix == callFile && target.String() == macTarget {
			filePrefix = "reflect_darwin_"
		}
		full := path.Join(lower.RuntimePath, filePrefix+target.Processor+asmExt)
		content, err := fs.ReadFile(library, full)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+full)
		}
		c.libraryFile(full, content)
		file := res.Set.Add(&source.File{Name: "std/" + full, Content: content})
		objects = append(objects, asm.AssembleFor(target.Processor, file, res.Diags))
	}
	return objects, nil
}
