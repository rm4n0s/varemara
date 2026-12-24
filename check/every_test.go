package check

import (
	"bytes"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/c"
	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/native"
	"github.com/rm4n0s/varemara/check/testbuild"
	"github.com/rm4n0s/varemara/check/x86"
)

// A tally counts what the validator says of many programs. scripts/validation.sh
// prints it, and docs/qualification/VALIDATION.md has the numbers.
type tally struct {
	mu                         sync.Mutex
	programs, functions, shown int
	tables, entries            int             // all of them shown, or the test fails
	instructions               int             // or lines of C
	taken                      map[string]bool // the functions that are taken as written
}

// TestEveryProgram builds every test program and every example natively in the
// checked mode, reads what the compiler wrote, and demands that every function
// is shown.
// covers: VR-1972 VR-1980 VR-1983
// covers native: VR-1985 VR-1986 VR-1987 VR-1989 VR-1990 VR-1991
func TestEveryProgram(t *testing.T) {
	testbuild.NeedNative(t)
	compiler := testbuild.Compiler(t)
	sum := tally{taken: map[string]bool{}}
	t.Cleanup(func() {
		t.Logf("native: %d programs, %d instructions", sum.programs, sum.instructions)
		t.Logf("native: %d of %d functions shown, %d tables of data, %d entries", sum.shown, sum.functions, sum.tables, sum.entries)
		t.Logf("native: taken as written: %s", strings.Join(slices.Sorted(maps.Keys(sum.taken)), ", "))
	})
	for _, dir := range testbuild.Programs(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			b := testbuild.Build(t, compiler, dir, testbuild.Flags(t, dir, true)...)
			p := readBack(t, b.Lowered)
			file, err := elf.ReadFile(b.Native)
			if err != nil {
				t.Fatal(err)
			}
			count := decodes(t, p, file, b.Native)
			r := validate(t, p, file)
			all, shown, taken := r.Count()
			tables, _ := r.CountTables()
			sum.mu.Lock()
			defer sum.mu.Unlock()
			sum.programs++
			sum.instructions += count
			sum.functions += all
			sum.shown += shown
			sum.tables += tables
			sum.entries += r.Entries
			for _, name := range taken {
				sum.taken[name] = true
			}
		})
	}
}

// validate compares every function and every table of the lowered form with the
// file, and demands that each is shown and that nothing else is in the file.
func validate(t *testing.T, p *lowered.Program, file *elf.File) *native.Report {
	t.Helper()
	img, err := native.NewImage(file)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	r := native.Check(p, img, native.Options{})
	for i := range r.Functions {
		if v := &r.Functions[i]; !v.Shown && !v.Taken {
			t.Errorf("%s: %s", v.Function.Text, v.String())
		}
	}
	for _, table := range r.Tables {
		if !table.Shown {
			t.Errorf("%s: %s", table.Name, table.Why)
		}
	}
	for _, problem := range r.Problems {
		t.Error(problem)
	}
	return r
}

// TestEveryC builds every test program and every example through C in the
// checked mode, and demands that every function and every table of the C file is
// shown. The C is the same for every C compiler: a Mac has clang alone.
// covers: VR-1980 VR-1983
// covers c: VR-1992 VR-1993 VR-1994
func TestEveryC(t *testing.T) {
	cc := "gcc"
	if runtime.GOOS == "darwin" {
		cc = "clang" // gcc is another name of it there
	}
	testbuild.NeedTools(t, cc)
	compiler := testbuild.Compiler(t)
	sum := tally{taken: map[string]bool{}}
	t.Cleanup(func() {
		t.Logf("c: %d programs, %d lines of C", sum.programs, sum.instructions)
		t.Logf("c: %d of %d functions shown, %d tables of data, %d entries", sum.shown, sum.functions, sum.tables, sum.entries)
		t.Logf("c: taken as written: %s", strings.Join(slices.Sorted(maps.Keys(sum.taken)), ", "))
	})
	for _, dir := range testbuild.Programs(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			flags := testbuild.Flags(t, dir, false)
			if runtime.GOOS == "darwin" {
				flags = flagsOfMac(t, dir, flags)
			}
			b := testbuild.Build(t, compiler, dir, append(flags, "-backend", "c", "-cc", cc)...)
			p := readBack(t, b.Lowered)
			text, err := os.ReadFile(filepath.Join(b.Dir, "program.c"))
			if err != nil {
				t.Fatal(err)
			}
			r, err := c.Check(p, string(text))
			if err != nil {
				appErr, _ := errors.FromError(err)
				t.Fatalf("%v: %v", err, appErr.Metadata)
			}
			for i := range r.Functions {
				if v := &r.Functions[i]; !v.Shown && !v.Taken {
					t.Errorf("%s: %s", v.Function.Text, v.String())
				}
			}
			for _, table := range r.Tables {
				if !table.Shown {
					t.Errorf("%s: %s", table.Name, table.Why)
				}
			}
			for _, problem := range r.Problems {
				t.Error(problem)
			}
			all, shown, taken := r.Count()
			tables, _ := r.CountTables()
			sum.mu.Lock()
			defer sum.mu.Unlock()
			sum.programs++
			sum.instructions += bytes.Count(text, []byte("\n"))
			sum.functions += all
			sum.shown += shown
			sum.tables += tables
			sum.entries += r.Entries
			for _, name := range taken {
				sum.taken[name] = true
			}
		})
	}
}

// flagsOfMac adds to the flags of a program what it needs on a Mac: one with assembly
// is built for x86-64, since the assembler writes object files of macOS for no other
// processor yet (step 51.1). The test is skipped for a program without an operating
// system, and for one whose own C is for Linux.
func flagsOfMac(t *testing.T, dir string, flags []string) []string {
	t.Helper()
	if slices.Contains(flags, "freestanding/amd64") {
		t.Skip("the program needs a C compiler that writes files of the format ELF, which the clang of macOS does not")
	}
	if filepath.Base(dir) == "20.2-layout" {
		t.Skip("its file in C has the numbers of the sockets of Linux")
	}
	for _, pattern := range []string{"*_amd64.s", "*/*_amd64.s"} {
		files, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) > 0 {
			return append(flags, "-target", "darwin/amd64")
		}
	}
	return flags
}

// readBack reads the lowered form from its file, and demands that it is the
// same, byte for byte, when it is written again.
func readBack(t *testing.T, name string) *lowered.Program {
	t.Helper()
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	p, err := lowered.Read(text)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v", err, appErr.Metadata)
	}
	if again := lowered.Write(p); !bytes.Equal(again, text) {
		a, b := bytes.Split(text, []byte("\n")), bytes.Split(again, []byte("\n"))
		for i := range min(len(a), len(b)) {
			if !bytes.Equal(a[i], b[i]) {
				t.Fatalf("line %d is\n%s\nand written again\n%s", i+1, a[i], b[i])
			}
		}
		t.Fatalf("the file has %d lines, and %d when it is written again", len(a), len(b))
	}
	return p
}

// decodes decodes the code of every function that the lowered form has with a
// body, from its first to its last byte, and compares each instruction with
// what objdump reads there. It returns how many there are.
func decodes(t *testing.T, p *lowered.Program, file *elf.File, name string) int {
	t.Helper()
	var want map[uint64]string
	switch _, err := exec.LookPath("objdump"); {
	case err != nil:
		t.Log("objdump is not installed: the instructions were decoded and not compared")
	case file.Object:
		for _, f := range p.Functions {
			if s := file.Symbol(f.Name); s != nil && s.Section != nil {
				want = testbuild.ObjdumpCode(t, s.Section.Bytes)
				break
			}
		}
	default:
		want = testbuild.Objdump(t, name)
	}
	count := 0
	for _, f := range p.Functions {
		if !f.HasBody {
			continue
		}
		s := file.Symbol(f.Name)
		if f.Export != "" {
			s = file.Symbol(f.Export)
		}
		if s == nil {
			t.Errorf("the program has no symbol %s", f.Name)
			continue
		}
		code, ok := s.Bytes()
		if !ok || len(code) == 0 {
			t.Errorf("the program has no code for %s", f.Name)
			continue
		}
		insts, err := x86.DecodeAll(code, s.Value)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", f.Name, err, appErr.Metadata)
			continue
		}
		count += len(insts)
		for _, inst := range insts {
			if got := inst.String(); want != nil && got != want[inst.Addr] {
				t.Fatalf("%s: %#x: decoded %q, objdump has %q", f.Name, inst.Addr, got, want[inst.Addr])
			}
		}
	}
	return count
}
