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

// crossTarget is the target that a build through C can have on every machine.
const crossTarget = "linux/arm64"

// SysrootVariable is the variable of the environment with the directory of the
// headers and the libraries of linux/arm64, for a build without -sysroot.
const SysrootVariable = "VAREMARA_SYSROOT_ARM64"

// crossTriple is how clang names crossTarget, and crossMacro what every C
// compiler for its processor defines.
const (
	crossTriple = "aarch64-linux-gnu"
	crossMacro  = "__aarch64__"
)

// sysroot returns the directory of -sysroot for a target of another machine, or
// else, for crossTarget, the one of SysrootVariable; "" for none.
func (o *Options) sysroot(target Target) string {
	if o.Sysroot == "" && target.String() == crossTarget {
		return os.Getenv(SysrootVariable)
	}
	return o.Sysroot
}

// compiler returns the C compiler of a build for the target. For the machine
// itself and for a program without a system it is the one of FindCC.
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
	if target.String() == hostTarget() || target.System == systemFree {
		path, err := FindCC(o.CC)
		return Compiler{Path: path, Args: sysrootArgs(asked)}, err
	}
	if target.isWasm() {
		return o.wasmCompiler(target)
	}
	sysroot, err := fromHere(o.sysroot(target))
	if err != nil {
		return Compiler{}, err
	}
	name := o.CC
	if name == "" {
		if sysroot == "" {
			return Compiler{}, errors.New(TagNoSysroot, "a program for "+target.String()+" needs the headers and the libraries of that system: name their directory with -sysroot or in the variable "+
				SysrootVariable+", or a cross compiler with -cc", "target", target.String())
		}
		name = "clang" // and not the compiler of CC, which is one for this machine
	}
	path, err := FindCC(name)
	if err != nil {
		return Compiler{}, err
	}
	cc := Compiler{Path: path, Args: crossArgs(name, sysroot, asked, exec.LookPath)}
	if err := cc.writesFor(target, crossMacro); err != nil {
		return Compiler{}, err
	}
	return cc, nil
}

// writesFor fails with WrongCompiler when the C compiler writes programs for
// another processor than the target's, which every C compiler for it has as the
// macro given.
func (cc Compiler) writesFor(target Target, macro string) error {
	probe := cc.command("-E", "-x", "c", "-")
	probe.Stdin = strings.NewReader("#if !defined(" + macro + ")\n#error another processor\n#endif\n")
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
// of a build for crossTarget: a clang the target, the sysroot and, where the
// machine has no linker for that processor alone (look finds programs, as
// exec.LookPath does), the linker of LLVM; any other compiler the sysroot that
// was asked for.
func crossArgs(name, sysroot, asked string, look func(string) (string, error)) []string {
	if !strings.HasPrefix(filepath.Base(name), "clang") {
		return sysrootArgs(asked)
	}
	args := append([]string{"--target=" + crossTriple}, sysrootArgs(sysroot)...)
	if _, err := look(crossTriple + "-ld"); err != nil {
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
	// machine without a -sysroot, a -cc or the variable SysrootVariable.
	TagNoSysroot = "NoSysroot"
	// TagWrongCompiler is the tag of the error of Build when the C compiler
	// writes programs for another processor than the target's.
	TagWrongCompiler = "WrongCompiler"
)
