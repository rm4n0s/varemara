package build

import (
	"debug/elf"
	"debug/macho"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/types"
)

// A program without an operating system (SPEC §13): the build gives one
// object file, which the program's own link step puts in its place, or with
// an entry and a base address an executable that is in its place already.

// TargetFreestanding is the target of such a program.
const TargetFreestanding = "freestanding/amd64"

// hookPrefix is the start of the names of what the program supplies to its
// runtime (std/runtime/os_freestanding.vare).
const hookPrefix = "vr_os_"

// panicHook is the one that every program has: the text of a panic goes there.
const panicHook = "vr_os_panic"

// randomHook gives the random bytes of crypto/rand.
const randomHook = "vr_os_random"

// freestandingProgram reports what a freestanding program cannot have: a
// function main, and C, which no C compiler links into it.
func freestandingProgram(pkgs []*Package, res *Result) error {
	for _, p := range pkgs {
		if p.Std || p.Result == nil || len(p.Files) == 0 {
			continue
		}
		pos := p.Files[0].Name.Pos()
		files, err := cFiles([]*Package{p})
		if err != nil {
			return err
		}
		if len(files) > 0 {
			res.Diags.Add(pos, "freestanding: the package %s has the C file %s: build it with your C compiler and link it with the object file of this program (SPEC §13.1)", p.Name, filepath.Base(files[0]))
		}
		for _, d := range p.Result.Pkg.LinkDirectives() {
			res.Diags.Add(d.Pos, "freestanding: //vare:link is for a program that a C compiler links (SPEC §13.1)")
		}
		for _, d := range p.Result.Pkg.Includes() {
			res.Diags.Add(d.Pos, "freestanding: //vare:include is for a program with a C library (SPEC §13.1)")
		}
	}
	root := pkgs[len(pkgs)-1]
	if root.Result != nil {
		if fn, ok := root.Result.Pkg.Scope().Lookup("main").(*types.Func); ok && root.Name == "main" {
			res.Diags.Add(fn.Pos(), "freestanding: a program without an operating system has no function main: it is entered through its functions with //vare:export (SPEC §13.1)")
		}
	}
	return nil
}

// checkHooks reports what the runtime asks of the program and the program
// does not have: a function with //vare:export, a name of one of its assembly
// files, or a declaration with //vare:extern, which says that the object file
// is linked with something that has it.
func checkHooks(pkgs []*Package, prog *lower.Program, res *Result) {
	supplied := map[string]bool{}
	for _, f := range prog.Funcs {
		if f.Export != "" {
			supplied[f.Export] = true
		}
	}
	for _, p := range pkgs {
		for name := range p.Assembled() {
			supplied[name] = true
		}
		if p.Std {
			continue
		}
		scope := p.Result.Pkg.Scope()
		for _, name := range scope.Names() {
			if fn, ok := scope.Lookup(name).(*types.Func); ok && fn.Extern() != "" {
				supplied[fn.Extern()] = true
			}
		}
	}
	pos := pkgs[len(pkgs)-1].Files[0].Name.Pos()
	for _, f := range prog.Funcs {
		switch {
		case !strings.HasPrefix(f.Extern, hookPrefix) || supplied[f.Extern]:
		case f.Extern == panicHook:
			res.Diags.Add(pos, "freestanding: %s is not supplied: the program says what happens with the text of a panic (SPEC §13.1)", f.Extern)
		case f.Extern == randomHook:
			res.Diags.Add(pos, "freestanding: random bytes are asked for (crypto/rand) but %s is not supplied (SPEC §13.1)", f.Extern)
		default:
			res.Diags.Add(pos, "freestanding: thread or sync is used but %s is not supplied (SPEC §13.1)", f.Extern)
		}
	}
}

// buildFreestanding writes the program natively: as an object file, or as an
// executable when the options name its entry.
func buildFreestanding(opts Options, pkgs []*Package, prog *lower.Program, res *Result) error {
	opts.Timings.start(StageGenerate)
	objects := assembly(pkgs)
	calls, err := reflectCallObjects(opts.Loader.Std, prog, res)
	if err != nil || res.Diags.Len() > 0 {
		return err
	}
	objects = append(objects, calls...)
	if opts.Entry != "" {
		exe := obj.ExeOptions{Base: opts.Base}
		img, err := native.Compile(prog, native.Objects{Program: objects}, native.Options{Entry: opts.Entry, Exe: exe, CPU: opts.CPU, Checked: opts.Checked, Rules: opts.Rules, Debug: debugOf(opts, pkgs, res.Set), Linking: func() { opts.Timings.start(StageLink) }})
		if err != nil {
			return err
		}
		opts.Timings.start(StageWrite)
		if opts.Keep != "" {
			if err := keepImage(opts.Keep, img, exe); err != nil {
				return err
			}
		}
		return writeExecutable(opts.Output, img, exe)
	}
	unit, err := native.CompileUnitWith(prog, native.Options{CPU: opts.CPU, Checked: opts.Checked, Rules: opts.Rules, Debug: debugOf(opts, pkgs, res.Set), Linking: func() { opts.Timings.start(StageLink) }})
	if err != nil {
		return err
	}
	units := []*obj.Unit{unit}
	for _, o := range objects {
		units = append(units, native.AsmUnit(o))
	}
	if unit, err = native.Join(units...); err != nil {
		return err
	}
	opts.Timings.start(StageWrite)
	file, err := os.Create(opts.Output)
	if err != nil {
		return errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", opts.Output)
	}
	if err := obj.WriteObject(file, unit); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return errors.NewErr(obj.TagObjectWriteFailed, err).SetMetadata("file", opts.Output)
	}
	return nil
}

// noLoopCalls keeps gcc from writing a loop that copies or clears memory as a
// call of memcpy or memset: the loops of those functions themselves are in
// the program. clang does not do it with -ffreestanding, and does not know the
// flag.
const noLoopCalls = "-fno-tree-loop-distribute-patterns"

// freestandingC builds the program through C into one object file: program.c
// in the directory work, joined with the object files of its assembly.
func freestandingC(cc, mode, work string, opts Options, srcs, assembled []string) error {
	flags := append(opts.ccFlags(cc, mode, opts.Debug), "-ffreestanding", "-fno-stack-protector", "-mno-red-zone", "-fno-pic", "-c")
	flags = without(flags, "-pthread")
	// No check that the processor has them: the program has no system to say it
	// to, and starts in code of its own.
	flags = append(flags, cpuFlags(opts.CPU, Arch(opts.Target), false)...)
	if takesFlag(cc, noLoopCalls) {
		flags = append(flags, noLoopCalls)
	}
	srcs, err := compileCrypto(cc, work, flags, srcs)
	if err != nil {
		return err
	}
	// The functions of std/crypto are an object file already.
	assembled = append(assembled, srcs[1:]...)
	srcs = srcs[:1]
	if len(assembled) == 0 {
		if err := RunCC(cc, flags, srcs, opts.Output); err != nil {
			return err
		}
		if err := checkObject(cc, opts.Output); err != nil {
			_ = os.Remove(opts.Output) // the error says what matters
			return err
		}
		return nil
	}
	object := filepath.Join(work, "program.o")
	if err := RunCC(cc, flags, srcs, object); err != nil {
		return err
	}
	if err := checkObject(cc, object); err != nil {
		return err
	}
	return RunCC(cc, []string{"-nostdlib", "-no-pie", "-r"}, append([]string{object}, assembled...), opts.Output)
}

// checkObject returns an error when the object file that the C compiler wrote for
// a freestanding program is one for another machine. A compiler that is made for
// that machine takes the same flags and says nothing: the clang of a Mac does.
func checkObject(cc, file string) error {
	machine := ""
	if f, err := elf.Open(file); err == nil {
		if f.Machine != elf.EM_X86_64 {
			machine = "ELF " + f.Machine.String()
		}
		_ = f.Close() // it was only read
	} else if f, err := macho.Open(file); err == nil {
		machine = "Mach-O " + f.Cpu.String()
		_ = f.Close()
	}
	if machine == "" {
		return nil
	}
	return errors.New(TagObjectOfOtherMachine, "the C compiler writes object files for another machine than "+TargetFreestanding+": name one for x86-64 and ELF with -cc, or build with -backend native", "cc", cc, "object", machine)
}

func without(list []string, s string) []string {
	var out []string
	for _, x := range list {
		if x != s {
			out = append(out, x)
		}
	}
	return out
}
