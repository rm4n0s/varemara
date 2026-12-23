package build

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// A module of WebAssembly (SPEC §23.1): it is built through C by clang and linked
// by wasm-ld, without a C library.

// TargetWasi is the target of a module for a runtime with WASI preview 1.
const TargetWasi = "wasip1/wasm32"

// wasmProcessor is the processor of the targets of WebAssembly.
const wasmProcessor = "wasm32"

// isWasm reports whether a program for the target is a module of WebAssembly.
func (t Target) isWasm() bool { return t.Processor == wasmProcessor }

// TestsAlone reports whether every test of a build for the target runs in a program
// of its own: a module of WebAssembly cannot jump out of a function, which is how a
// test ends at once (SPEC §15, §23.1).
func (o *Options) TestsAlone() bool {
	target, err := ParseTarget(o.Target)
	return err == nil && target.isWasm()
}

// wasmLinker is the linker of LLVM for modules, which clang calls.
const wasmLinker = "wasm-ld"

// wasmStack is the size of the stack of a module: what the main thread of a system has.
// It is a part of the memory of the module that costs nothing until a program uses it,
// since an engine gives a module its pages when they are touched. The engine keeps the
// calls and some of the values on a stack of its own, which has about 1 MB in a browser:
// that is often the limit that a program meets first.
const wasmStack = 8 << 20

// wasmCompiler returns the C compiler of a build for WebAssembly: clang, or the
// command of -cc, which is to be a clang. It fails with the tags CCNotFound,
// WrongCompiler, NoWasmLinker, and NotImplemented for a build with a sanitizer.
func (o *Options) wasmCompiler(target Target) (Compiler, error) {
	if o.Sanitize || o.Threads {
		return Compiler{}, errors.New(TagNotImplemented, "the sanitizers are not there for WebAssembly", "target", target.String())
	}
	name := o.CC
	if name == "" {
		name = "clang" // and not the compiler of CC, which is one for this machine
	}
	path, err := FindCC(name)
	if err != nil {
		return Compiler{}, err
	}
	cc := Compiler{Path: path, Args: []string{"--target=" + wasmProcessor, "-mbulk-memory", "-ffreestanding", "-nostdlib", "-Wno-unused-command-line-argument"}, Module: true}
	if !o.NoSIMD {
		cc.Args = append(cc.Args, "-msimd128") // the vectors of 128 bits (SPEC §23.1)
	}
	if err := cc.writesFor(target, "__wasm32__"); err != nil {
		return Compiler{}, err
	}
	if !linksWasm(cc) {
		return Compiler{}, errors.New(TagNoWasmLinker, "a program for "+target.String()+" needs the linker wasm-ld, a part of LLVM (lld)", "cc", path)
	}
	return cc, nil
}

// linksWasm reports whether the machine has the linker that the clang cc calls.
func linksWasm(cc Compiler) bool {
	out, err := cc.command("-print-prog-name=" + wasmLinker).Output()
	if err != nil {
		return false
	}
	name := strings.TrimSpace(string(out))
	if filepath.IsAbs(name) {
		return true
	}
	_, err = exec.LookPath(wasmLinker)
	return err == nil
}

// wasmLinkFlags are what clang hands to wasm-ld. The stack lies below the data, so
// one that overflows is a fault of the module and not changed data. The last page of
// what 32 bits can name is left out: no block then ends at the address 0.
func wasmLinkFlags() []string {
	return []string{
		"-Wl,-z,stack-size=" + strconv.Itoa(wasmStack), "-Wl,--stack-first", "-Wl,--entry=_start",
		"-Wl,--max-memory=" + strconv.FormatInt(1<<32-1<<16, 10),
	}
}

// wasiScript starts a module with the class WASI of node: with the arguments, the
// environment, and the directories that the module may open files in: the current one,
// and those of wasiDirs.
//
//go:embed wasi.mjs
var wasiScript string

// wasiDirs is the variable that tells wasiScript which directories it opens besides the
// current one (Runner.Opens). The module does not get it.
const wasiDirs = "VAREMARA_WASI_DIRS"

// zoneDir is where most systems keep the time zones that the package time reads. A
// module can read them only when its host opens the directory.
const zoneDir = "/usr/share/zoneinfo"

// HostDirs returns the directories of this machine that a module under test opens files
// in, besides those of its package (Runner.Opens): the one for temporary files, and that
// of the time zones when there is one.
func HostDirs() []string {
	var dirs []string
	if dir, err := filepath.Abs(os.TempDir()); err == nil {
		dirs = append(dirs, dir)
	}
	if info, err := os.Stat(zoneDir); err == nil && info.IsDir() {
		dirs = append(dirs, zoneDir)
	}
	return dirs
}

// nodeStack lets a module use more of its stack in node, which stops a program earlier
// by itself: it counts the frames on the stack of the process, of which a module has
// more than the ones that wasmStack is for. The number is in KB, and half of what
// Linux gives a process.
const nodeStack = "--stack-size=4000"

// wasiRunner returns what runs a module for WASI: wasmtime, and else node with
// wasiScript. look finds a program, as exec.LookPath does.
func wasiRunner(look func(string) (string, error)) (Runner, bool) {
	if path, err := look("wasmtime"); err == nil {
		return Runner{Command: []string{path, "run", "--dir=.", "-S", "inherit-env=y"}, opens: func(r *Runner, dirs []string) {
			for _, dir := range dirs {
				r.Command = append(r.Command, "--dir="+dir)
			}
		}}, true
	}
	if path, err := look("node"); err == nil {
		// Without the warning that WASI is an experiment of node.
		return Runner{Command: []string{path, "--no-warnings", nodeStack, "--input-type=module", "--eval", wasiScript, "--"}, opens: func(r *Runner, dirs []string) {
			r.Env = append(r.Env, wasiDirs+"="+strings.Join(dirs, string(filepath.ListSeparator)))
		}}, true
	}
	return Runner{}, false
}

// TagNoWasmLinker is the tag of the error of Build for a target of WebAssembly on a
// machine without wasm-ld.
const TagNoWasmLinker = "NoWasmLinker"
