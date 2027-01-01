package build

import (
	_ "embed"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/misc/wasm"
)

// A module of WebAssembly (SPEC §23.1): it is built through C by clang and linked
// by wasm-ld, without a C library.

const (
	// TargetWasi is the target of a module for a runtime with WASI preview 1.
	TargetWasi = "wasip1/wasm32"
	// TargetPage is the target of a module for a web page.
	TargetPage = "js/wasm32"
)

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

// linkModule makes the module of the C files, with the flags for the C compiler. It
// shows its memory, the functions of the program with //vare:export, and the one that
// the host starts it with: _start for a program, _initialize for a library (SPEC
// §23.3). For a page it returns varemara.js, which is to stand beside it, and has its
// name when the module has its own (Output.Commit). It fails with CCFailed and
// HostWriteFailed.
func linkModule(opts Options, cc Compiler, work string, flags, srcs []string, pkgs []*Package) (*Output, error) {
	flags = append(slices.Clone(flags), wasmLinkFlags()...)
	show := []string{}
	if opts.Lib != "" {
		flags = append(flags, "-Wl,--no-entry")
		show = append(show, wasmInitialize)
	} else {
		flags = append(flags, "-Wl,--entry=_start")
	}
	page := opts.Target == TargetPage
	if page {
		show = append(show, "vr_alloc", "vr_free") // std/runtime/os_sys_js.vare
		// The host enters the callback bridge through two private exports.
		// Standard library functions are excluded from exportedFuncs.
		for _, p := range pkgs {
			if p.Std && p.Path == "syscall/js" {
				show = append(show, "vr_js_event", "vr_js_retire")
				break
			}
		}
	}
	if !opts.Test {
		for _, fn := range exportedFuncs(pkgs) {
			show = append(show, fn.Export())
		}
	}
	for _, name := range show {
		flags = append(flags, "-Wl,--export="+name)
	}
	// wasm-ld enumerates exports in object order. Keep the runtime entry and
	// page allocator ahead of user exports, preserving order within each group.
	runtimeDir := filepath.Join(work, "objects", "std", "runtime")
	var runtimeObjects, rest []string
	for _, src := range srcs {
		if filepath.Dir(src) == runtimeDir {
			runtimeObjects = append(runtimeObjects, src)
		} else {
			rest = append(rest, src)
		}
	}
	srcs = append(runtimeObjects, rest...)
	if err := RunCC(opts.context(), work, cc, flags, srcs, opts.out.Temp, work); err != nil || !page {
		return nil, err
	}
	host := NewOutput(filepath.Join(filepath.Dir(opts.Output), wasm.HostName))
	if info, err := os.Lstat(host.Name); err == nil && info.IsDir() {
		return host, errors.New(TagHostWriteFailed, "the script for the page has the name of a directory", "file", host.Name)
	}
	opts.made.keep(host.Name)
	return host, host.create(TagHostWriteFailed, 0o644, func(w io.Writer) error {
		_, err := io.WriteString(w, wasm.Host)
		return err
	})
}

// wasmInitialize is the function that a host calls once for a module without _start,
// before any other: the start of a library (std/runtime/os_sys_wasip1.vare,
// os_sys_js.vare). Runtimes with WASI know the name.
const wasmInitialize = "_initialize"

// wasmLinkFlags are what clang hands to wasm-ld for every module. The stack lies below
// the data, so one that overflows is a fault of the module and not changed data. The
// last page of what 32 bits can name is left out: no block then ends at the address 0.
func wasmLinkFlags() []string {
	return []string{
		"-Wl,-z,stack-size=" + strconv.Itoa(wasmStack), "-Wl,--stack-first",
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

// pageTail runs a program for a page in node, behind the text of varemara.js: with the
// streams of the process, and its exit code.
const pageTail = `
import { readFile } from 'node:fs/promises';
import { writeSync } from 'node:fs';
const write = (fd, bytes) => { for (let n = 0; n < bytes.length;) n += writeSync(fd, bytes, n); };
process.exitCode = await run(await readFile(process.argv[1]), { write });
`

// pageRunner returns what runs a program for a page without one: node, which has what
// varemara.js asks of a browser.
func pageRunner(look func(string) (string, error)) (Runner, bool) {
	path, err := look("node")
	if err != nil {
		return Runner{}, false
	}
	return Runner{Command: []string{path, nodeStack, "--input-type=module", "--eval", wasm.Host + pageTail, "--"}}, true
}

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

// TagHostWriteFailed is the tag of the error of Build when varemara.js cannot be
// written beside the module of a page.
const TagHostWriteFailed = "HostWriteFailed"

// TagNoWasmLinker is the tag of the error of Build for a target of WebAssembly on a
// machine without wasm-ld.
const TagNoWasmLinker = "NoWasmLinker"
