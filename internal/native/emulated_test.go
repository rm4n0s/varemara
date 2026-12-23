package native

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// An emulated is a processor that the tests run programs for in an emulator.
type emulated struct {
	name    string // as the assembler and Go have it
	qemu    string // the emulator
	options Options
	// start is what imageOf writes for x86-64: it makes a zero context, starts the
	// packages, and writes the results from 0 to n-1 to the standard output.
	start func(prog *lower.Program, n int) string
}

var (
	onARM64   = emulated{asm.ARM64, "qemu-aarch64-static", Options{ARM64: true, Entry: "start"}, startARM64}
	onRISCV64 = emulated{asm.RISCV64, "qemu-riscv64-static", Options{RISCV64: true, Entry: "start"}, startRISCV64}
)

// command returns the command that runs a program for the processor, with nothing in
// it on such a machine, and false when this machine runs none.
func (e emulated) command() ([]string, bool) {
	if runtime.GOOS == "linux" && runtime.GOARCH == e.name {
		return nil, true
	}
	qemu, err := exec.LookPath(e.qemu)
	return []string{qemu}, err == nil
}

// assemble returns the object of a source for the processor.
func (e emulated) assemble(t *testing.T, src string) *asm.Object {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.AssembleFor(e.name, set.Add(&source.File{Name: "start.s", Content: []byte(src)}), &diags)
	if o == nil {
		t.Fatal(diags.List()[0].Msg)
	}
	return o
}

// image compiles the program, with the start given in assembly.
func (e emulated) image(t *testing.T, prog *lower.Program, start string) *obj.Image {
	t.Helper()
	img, err := compile(prog, Objects{Runtime: []*asm.Object{e.assemble(t, start)}}, e.options, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// run runs the image and returns what it wrote and its exit code.
func (e emulated) run(t *testing.T, command []string, img *obj.Image) ([]byte, int) {
	t.Helper()
	out, _, code := e.startWith(t, command, img)
	return out, code
}

// startWith runs the image with the arguments given and returns what it wrote to the
// standard output, and to the one for errors, and its exit code.
func (e emulated) startWith(t *testing.T, command []string, img *obj.Image, args ...string) (stdout []byte, stderr string, code int) {
	t.Helper()
	var buf bytes.Buffer
	if err := obj.WriteExecutable(&buf, img, obj.ExeOptions{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "program")
	if err := os.WriteFile(name, buf.Bytes(), 0o755); err != nil {
		t.Fatal(err)
	}
	words := slices.Concat([]string{"-k", "5", "60"}, command, []string{name}, args)
	cmd := exec.Command("timeout", words...)
	cmd.Dir = dir // where the emulator writes the memory of a program that crashed
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return out.Bytes(), errs.String(), cmd.ProcessState.ExitCode()
}

// results returns the n results of the program, whose start may have more assembly
// behind it.
func (e emulated) results(t *testing.T, prog *lower.Program, n int, more string) []int64 {
	t.Helper()
	command, ok := e.command()
	if !ok {
		t.Skip(e.qemu + " is not installed")
	}
	out, code := e.run(t, command, e.image(t, prog, e.start(prog, n)+more))
	if code != 0 || len(out) != 8*n {
		t.Fatalf("%s: the program ended with %d after %d of %d results", e.name, code, len(out)/8, n)
	}
	list := make([]int64, n)
	for i := range list {
		list[i] = int64(binary.LittleEndian.Uint64(out[8*i:]))
	}
	return list
}

// same compiles the program of results for the processor too, when this machine can
// run one: the results are those of x86-64, which the test compares with what it
// wants.
func (e emulated) same(t *testing.T, src string, want []int64) {
	t.Helper()
	if _, ok := e.command(); !ok {
		t.Logf("there is no %s: the program does not run for %s", e.qemu, e.name)
		return
	}
	bad := 0
	for i, got := range e.results(t, lowered(t, src), len(want), "") {
		if w := want[i]; got != w {
			if bad++; bad <= 20 {
				t.Errorf("%s: the result %d is %d, and on x86-64 %d", e.name, i, got, w)
			}
		}
	}
}
