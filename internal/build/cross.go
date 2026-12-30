package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

// A build through C for another machine than the one of the compiler (SPEC
// §23.1): which C compiler it calls, and with what.

// crossTarget is the first target that a build through C can have on every machine.
const crossTarget = "linux/arm64"

// SysrootVariable is the variable of the environment with the directory of the
// headers and the libraries of linux/arm64, for a build without -sysroot, and
// SysrootVariableRISCV64 the one for linux/riscv64.
const (
	SysrootVariable        = "VAREMARA_SYSROOT_ARM64"
	SysrootVariableRISCV64 = "VAREMARA_SYSROOT_RISCV64"
)

// A crossBuild says how C compilers build for another machine.
type crossBuild struct {
	triple   string // how clang names the target
	defined  string // the condition that the macros of every C compiler for its processor make true
	variable string // the variable with its sysroot
}

// crossBuilds has the Linux targets that accept a sysroot for a cross build.
var crossBuilds = map[string]crossBuild{
	nativeTarget: {"x86_64-linux-gnu", "defined(__x86_64__) && defined(__linux__)", ""},
	crossTarget:  {"aarch64-linux-gnu", "defined(__aarch64__)", SysrootVariable},
	riscvTarget:  {"riscv64-linux-gnu", "defined(__riscv) && __riscv_xlen == 64", SysrootVariableRISCV64},
}

// sysroot returns the directory of -sysroot for a target of another machine, or
// else, for one of crossBuilds, the one of its variable; "" for none.
func (o *Options) sysroot(target Target) string {
	if cross, ok := crossBuilds[target.String()]; ok && cross.variable != "" && o.Sysroot == "" {
		return os.Getenv(cross.variable)
	}
	return o.Sysroot
}

// compiler returns the C compiler of a build for the target. For the machine
// itself, for the other processor of a Mac (systemFlags names it) and for a program without a system it is the one of FindCC.
//
// For another machine it is clang, which builds for every processor, with the
// target and the sysroot; or the command of -cc, which knows its target itself:
// a cross compiler such as aarch64-linux-gnu-gcc. A -cc that is a clang gets
// what clang gets, and a sysroot is handed to every compiler when -sysroot names
// it. It fails with the tag NoSysroot when nothing says where the files of the
// other system are, with CCNotFound, and with WrongCompiler for a compiler that
// writes programs for another processor.
func (o *Options) compiler(target Target) (Compiler, error) {
	asked, err := fromHere(o.Sysroot)
	if err != nil {
		return Compiler{}, err
	}
	if target.ios() {
		return iosCompiler(o.context(), target, exec.LookPath)
	}
	if target.ofHost() || target.System == systemFree {
		path, err := FindCC(o.CC)
		return Compiler{Path: path, Args: sysrootArgs(asked)}, err
	}
	if target.System == systemAndroid {
		return o.androidCompiler(target)
	}
	if target.System == systemWindows {
		return o.windowsCompiler(asked)
	}
	if target.isWasm() {
		return o.wasmCompiler(target)
	}
	cross := crossBuilds[target.String()]
	sysroot, err := fromHere(o.sysroot(target))
	if err != nil {
		return Compiler{}, err
	}
	name := o.CC
	if name == "" {
		if sysroot == "" {
			where := "-sysroot"
			if cross.variable != "" {
				where += " or in the variable " + cross.variable
			}
			return Compiler{}, errors.New(TagNoSysroot, "a program for "+target.String()+" needs the headers and the libraries of that system: name their directory with "+where+", or a cross compiler with -cc", "target", target.String())
		}
		name = "clang" // and not the compiler of CC, which is one for this machine
	}
	path, err := FindCC(name)
	if err != nil {
		return Compiler{}, err
	}
	cc := Compiler{Path: path, Args: crossArgs(cross.triple, name, sysroot, asked, exec.LookPath)}
	if err := cc.writesFor(target, cross.defined); err != nil {
		return Compiler{}, err
	}
	return cc, nil
}

// writesFor fails with WrongCompiler when the compiler's predefined macros do
// not satisfy the condition for the selected target.
func (cc Compiler) writesFor(target Target, defined string) error {
	probe := cc.command("-E", "-x", "c", "-")
	probe.Stdin = strings.NewReader("#if !(" + defined + ")\n#error another processor\n#endif\n")
	if out, err := probe.CombinedOutput(); err != nil {
		return errors.NewErrf(TagWrongCompiler, "the C compiler does not build for %s: give -cc the command of one that does: %w", target, err).
			SetMetadata("cc", cc.Path, "output", string(out))
	}
	return nil
}

// fromHere returns the path of the directory from the root of the disk, and "" for "":
// the C compiler runs in another directory (RunCC). It fails with WorkDirFailed.
func fromHere(dir string) (string, error) {
	if dir == "" {
		return "", nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", errors.NewErr(TagWorkDirFailed, err).SetMetadata("dir", dir)
	}
	return abs, nil
}

// crossArgs returns what the C compiler with the name given gets in every call
// of a build for the target with the triple: a clang the target, the sysroot and, where the
// machine has no linker for that processor alone (look finds programs, as
// exec.LookPath does), the linker of LLVM; any other compiler the sysroot that
// was asked for.
func crossArgs(triple, name, sysroot, asked string, look func(string) (string, error)) []string {
	if !strings.HasPrefix(filepath.Base(name), "clang") {
		return sysrootArgs(asked)
	}
	args := append([]string{"--target=" + triple}, sysrootArgs(sysroot)...)
	if _, err := look(triple + "-ld"); err != nil {
		if _, err := look("ld.lld"); err == nil {
			// clang warns of it in a call that does not link.
			args = append(args, "-fuse-ld=lld", "-Wno-unused-command-line-argument")
		}
	}
	return args
}

// sysrootArgs returns the argument for the directory, and none for "".
func sysrootArgs(dir string) []string {
	if dir == "" {
		return nil
	}
	return []string{"--sysroot=" + dir}
}

const (
	// TagNoSysroot is the tag of the error of Build for a target of another
	// machine without a -sysroot, a -cc or its variable.
	TagNoSysroot = "NoSysroot"
	// TagWrongCompiler is the tag of the error of Build when the C compiler
	// writes programs for another processor than the target's.
	TagWrongCompiler = "WrongCompiler"
)

// probe asks the compiler whether it writes programs for the processor of the
// target, and for Android when that is its system: it returns what the compiler
// printed, and an error when it does not.
func (cc Compiler) probe(target Target) ([]byte, error) {
	cmd := cc.command("-E", "-x", "c", "-")
	text := "#if !defined(" + processorMacros[target.Processor] + ")\n#error another processor\n#endif\n"
	if target.System == systemAndroid {
		text += "#if !defined(__ANDROID__)\n#error another system\n#endif\n"
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.CombinedOutput()
}
