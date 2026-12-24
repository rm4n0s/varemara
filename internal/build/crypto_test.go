package build

import (
	"debug/elf"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// cryptoMain uses functions of std/crypto, with the packages of small
// functions that they call, and one of those by itself.
const cryptoMain = `package main

import (
	"crypto/subtle"
	"math/bits"
)

func main() {
	a, b := [9]byte{1, 2, 3}, [9]byte{1, 2, 4}
	if subtle.ConstantTimeCompare(a[:], b[:]) != 0 || subtle.ConstantTimeSelect(1, 2, 3) != 2 || bits.Len32(8) != 4 {
		panic("wrong")
	}
	subtle.XORBytes(a[:], a[:], b[:])
	if a[2] != 7 {
		panic("wrong")
	}
}
`

// loggingCC writes a C compiler that notes its arguments, one line for each
// time it runs, and then runs cc. It returns its path and a function that
// reads the lines and forgets them.
func loggingCC(t *testing.T, cc string) (string, func() []string) {
	t.Helper()
	dir := t.TempDir()
	log, script := filepath.Join(dir, "log"), filepath.Join(dir, "cc")
	path, err := exec.LookPath(cc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$*\" >> '"+log+"'\nexec '"+path+"' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return script, func() []string {
		text, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(text)), "\n")
	}
}

// joiner names what stoppedJoining misses.
const joiner = "the linker that joins the two object files, which were compiled,"

// stoppedJoining reports whether the last command of a build that failed is the one
// that joins two object files for Linux, on a machine without a linker for them:
// everything was compiled by then.
func stoppedJoining(list []string) bool {
	return !hosttest.RunsLinuxAMD64() && slices.Contains(strings.Fields(list[len(list)-1]), "-r")
}

// compiles returns the command of the list that compiles the file of C with
// the base name given, or "".
func compiles(list []string, file string) string {
	for _, line := range list {
		for _, arg := range strings.Fields(line) {
			if filepath.Base(arg) == file {
				return line
			}
		}
	}
	return ""
}

// TestCryptoFlags looks at the commands that a program with packages of
// std/crypto is built with: in a release their functions are a file of their
// own, which is compiled with -O1 and without the passes that write vectors
// (SPEC §16.5). In every other build they stand with the rest.
func TestCryptoFlags(t *testing.T) {
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			needCC(t, cc)
			dir := t.TempDir()
			write(t, dir, "main.vare", cryptoMain)
			script, commands := loggingCC(t, hosttest.OpenCC(t, cc))
			bin, keep := filepath.Join(dir, "program"), filepath.Join(dir, "keep")

			build := func(opts Options) []string {
				t.Helper()
				opts.Dir, opts.Output, opts.CC, opts.Backend = dir, bin, script, BackendC
				res, err := Build(opts)
				if err != nil {
					t.Fatal(err)
				}
				if res.Diags.Len() != 0 {
					t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
				}
				t.Run("run", func(t *testing.T) {
					if code := run(t, bin); code != 0 {
						t.Errorf("the program ends with %d", code)
					}
				})
				return commands()
			}

			list := build(Options{Release: true, Keep: keep})
			rest, crypto := strings.Fields(compiles(list, "program.c")), strings.Fields(compiles(list, "crypto.c"))
			if !slices.Contains(rest, "-O2") || !slices.ContainsFunc(rest, func(s string) bool { return filepath.Base(s) == "crypto.o" }) {
				t.Errorf("the program is built with %q", rest)
			}
			for _, want := range []string{"-O1", "-fno-tree-vectorize", "-fno-tree-slp-vectorize", "-c"} {
				if !slices.Contains(crypto, want) {
					t.Errorf("crypto.c is built without %s: %q", want, crypto)
				}
			}
			if slices.Contains(crypto, "-O2") {
				t.Errorf("crypto.c is built with -O2: %q", crypto)
			}

			// Each function is in one of the two files, and the small ones
			// of math/bits in both.
			text := map[string]string{}
			for _, name := range []string{"program.c", "crypto.c"} {
				code, err := os.ReadFile(filepath.Join(keep, name))
				if err != nil {
					t.Fatal(err)
				}
				text[name] = string(lineDirectives.ReplaceAll(code, nil))
			}
			const compare = "int64_t crypto__subtle_ConstantTimeCompare(vr_ctx *ctx, vr_slice x, vr_slice y)"
			const length = "int64_t math__bits_Len32(vr_ctx *ctx, uint32_t x)"
			for _, tt := range []struct {
				file, part string
				want       bool
			}{
				{"program.c", compare + ";\n", true},
				{"program.c", compare + " {\n", false},
				{"program.c", "int main(", true},
				{"program.c", "\n" + length + " {\n", true},
				{"crypto.c", compare + " {\n", true},
				{"crypto.c", "int main(", false},
				{"crypto.c", "main_main(vr_ctx *ctx) {\n", false},
				{"crypto.c", "static inline " + length + " {\n", true},
			} {
				if got := strings.Contains(text[tt.file], tt.part); got != tt.want {
					t.Errorf("%s has %q: %v, want %v", tt.file, tt.part, got, tt.want)
				}
			}

			for _, opts := range []Options{{}, {Sanitize: true}} {
				if line := compiles(build(opts), "crypto.c"); line != "" {
					t.Errorf("%+v: a build that is no release has the file crypto.c: %s", opts, line)
				}
			}
			write(t, dir, "main.vare", "package main\n\nfunc main() {}\n")
			if line := compiles(build(Options{Release: true}), "crypto.c"); line != "" {
				t.Errorf("a program without std/crypto has the file crypto.c: %s", line)
			}
		})
	}
}

// TestFreestandingCrypto builds a freestanding release with std/crypto: one
// object file that has the functions of both files.
func TestFreestandingCrypto(t *testing.T) {
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) { freestandingCrypto(t, cc) })
	}
}

// cryptoHost calls the program of freestandingCrypto, and ends with 0 when both
// answers are right.
const cryptoHost = `#include <stdint.h>
int32_t kmain(int32_t v);
int main(void) { return kmain(5) == 1 && kmain(4) == 0 ? 0 : 1; }
`

// freestandingCrypto is TestFreestandingCrypto for one C compiler. The linker of
// a Mac does not join two object files for Linux: there the names are read from
// the twin of the object file (hosttest.TwinCC), and that is run.
func freestandingCrypto(t *testing.T, cc string) {
	needCC(t, cc)
	dir := t.TempDir()
	write(t, dir, "main.vare", `package main

import (
	"crypto/subtle"
	"runtime"
)

//vare:panic
func onPanic(p *runtime.Panic) { for {} }

//vare:export
func kmain(v int32) int32 { return int32(subtle.ConstantTimeEq(v, 5)) }
`)
	object := filepath.Join(dir, "kernel.o")
	compiler, twin := hosttest.TwinCC(t, cc)
	script, commands := loggingCC(t, compiler)
	res, err := Build(Options{Dir: dir, Output: object, CC: script, Backend: BackendC, Release: true, Target: TargetFreestanding})
	list := commands()
	joining := stoppedJoining(list)
	if err != nil && !joining {
		t.Fatal(err)
	}
	if res.Diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
	}
	crypto := strings.Fields(compiles(list, "crypto.c"))
	for _, want := range []string{"-O1", "-fno-tree-vectorize", "-ffreestanding", "-mno-red-zone"} {
		if !slices.Contains(crypto, want) {
			t.Errorf("crypto.c is built without %s: %q", want, crypto)
		}
	}
	if _, missing := os.Stat(twin); missing != nil {
		twin = "" // the runtime has a file of assembly, whose object has no twin (TwinCC)
	}
	defined, flags := map[string]bool{}, []string{"-no-pie"}
	if twin != "" {
		file, err := macho.Open(twin)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range file.Symtab.Syms {
			// 0 is the section of a name that the file needs, and the C compiler of
			// a Mac puts a _ in front of one that the C does not fix.
			if s.Sect != 0 {
				defined[strings.TrimPrefix(s.Name, "_")] = true
			}
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		object, flags = twin, hosttest.TwinFlags(t, twin)
	} else {
		if err != nil {
			hosttest.LinuxAMD64(t, joiner)
		}
		file, err := elf.Open(object)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()
		symbols, err := file.Symbols()
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range symbols {
			if s.Section != elf.SHN_UNDEF {
				defined[s.Name] = true
			}
		}
	}
	for _, want := range []string{"kmain", "crypto__subtle_ConstantTimeEq"} {
		if !defined[want] {
			t.Errorf("the object file has no %s", want)
		}
	}

	host, bin := write(t, t.TempDir(), "host.c", cryptoHost), filepath.Join(dir, "program")
	if out, err := exec.Command(cc, append(flags, "-o", bin, host, object)...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cmd := hosttest.Timed(t, 20, bin)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("the program that calls the object file: %v\n%s", err, out)
	}
}
