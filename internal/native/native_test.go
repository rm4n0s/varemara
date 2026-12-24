package native

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// lowered returns the lowered form of the package in src, which stands alone:
// without the runtime.
func lowered(t *testing.T, src string) *lower.Program {
	t.Helper()
	set := source.NewSet()
	file := set.Add(&source.File{Name: "main.vare", Content: []byte(src)})
	var diags source.Diagnostics
	tree := parser.ParseFile(file, &diags)
	res := types.Check([]*ast.File{tree}, set, &diags)
	var prog *lower.Program
	if diags.Len() == 0 {
		var err error
		prog, err = lower.Lower([]lower.Package{{Path: "main", Result: res}}, set, &diags, lower.Options{})
		if err != nil {
			t.Fatal(err)
		}
	}
	if diags.Len() > 0 {
		var b strings.Builder
		if err := diags.Print(&b, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("%s\n%s", b.String(), src)
	}
	return prog
}

// results compiles the program, whose function result gives the numbers that
// the test wants to see, one for each i from 0 to n-1, and runs it. The
// start of the program writes them to its standard output as bytes. On a Mac the
// program for Linux is written, and the same functions run in one for macOS. The same
// program for arm64 has to give the same (sameOnARM64).
func results(t *testing.T, src string, n int) []int64 {
	t.Helper()
	prog := lowered(t, src)
	img := imageOf(t, prog, n, Options{})
	var out []byte
	var code int
	if runtime.GOOS == "darwin" {
		writeProgram(t, img)
		out, code = runOnMac(t, prog, n)
	} else {
		out, _, code = run(t, img)
	}
	if code != 0 || len(out) != 8*n {
		t.Fatalf("the program ended with %d after %d of %d results", code, len(out)/8, n)
	}
	list := make([]int64, n)
	for i := range list {
		list[i] = int64(binary.LittleEndian.Uint64(out[8*i:]))
	}
	sameOnARM64(t, src, list)
	return list
}

// imageOf compiles the program for results, with an entry of its own.
func imageOf(t *testing.T, prog *lower.Program, n int, opts Options) *obj.Image {
	t.Helper()
	opts.Entry = "start"
	var fn *lower.Func
	for _, f := range prog.Funcs {
		if f.Symbol == "main_result" {
			fn = f
		}
	}
	if fn == nil {
		t.Fatal("the program has no function result")
	}
	img, err := compile(prog, Objects{}, opts, 2, func(b *amd64.Buf, l *linker) {
		context := int32(lower.Sizeof(lower.ContextType)+15) &^ 15
		room := context + 16
		b.AluRI(amd64.SUB, amd64.W64, amd64.RSP, room)
		b.MovRR(amd64.W64, amd64.RDI, amd64.RSP)
		b.MovRI(amd64.RCX, int64(room))
		b.MovRI(amd64.RAX, 0)
		b.RepStosb()
		for _, f := range prog.Inits {
			b.MovRR(amd64.W64, amd64.RDI, amd64.RSP)
			b.CallSym(l.Symbol(f))
		}
		b.MovRI(amd64.RBX, 0)
		next, done := b.NewLabel(), b.NewLabel()
		b.Bind(next)
		b.AluRI(amd64.CMP, amd64.W64, amd64.RBX, int32(n))
		b.Jcc(amd64.CondE, done)
		b.MovRR(amd64.W64, amd64.RDI, amd64.RSP)
		b.MovRR(amd64.W64, amd64.RSI, amd64.RBX)
		b.CallSym(l.Symbol(fn))
		b.MovMR(amd64.W64, amd64.MemB(amd64.RSP, context), amd64.RAX)
		b.MovRI(amd64.RAX, 1) // write
		b.MovRI(amd64.RDI, 1)
		b.Lea(amd64.RSI, amd64.MemB(amd64.RSP, context))
		b.MovRI(amd64.RDX, 8)
		b.Syscall()
		b.Inc(amd64.W64, amd64.RBX)
		b.Jmp(next)
		b.Bind(done)
		b.MovRI(amd64.RAX, 60) // exit
		b.MovRI(amd64.RDI, 0)
		b.Syscall()
	})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// runOnMac runs the program for results with a start in C, which does what the
// one of imageOf does, and returns its output and its exit code.
func runOnMac(t *testing.T, prog *lower.Program, n int) (stdout []byte, code int) {
	t.Helper()
	// The names that C sees: the start of a program and that of its threads.
	for _, f := range prog.Funcs {
		if f.Symbol == "main_result" {
			prog.Start = f
		}
	}
	init := ""
	switch len(prog.Inits) {
	case 0:
	case 1:
		prog.Thread = prog.Inits[0]
		init = prog.Thread.Symbol + "(context);"
	default:
		t.Fatalf("the program has %d functions that give the variables their values, want 1 at most", len(prog.Inits))
	}
	u, err := CompileUnit(prog, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	name := linkOnMac(t, fmt.Sprintf(`#include <stdint.h>
#include <stdio.h>
int64_t main_result(void *context, int64_t i);
void main_init(void *context);
int main(void) {
	static _Alignas(16) char context[%d];
	%s
	for (int64_t i = 0; i < %d; i++) {
		int64_t v = main_result(context, i);
		if (fwrite(&v, sizeof v, 1, stdout) != 1) return 1;
	}
	return fflush(stdout) != 0;
}
`, lower.Sizeof(lower.ContextType), init, n), u)
	cmd := hosttest.Timed(t, 20, name)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Wait fails for every exit code but 0: the code is in the state.
	_ = cmd.Wait()
	return out.Bytes(), cmd.ProcessState.ExitCode()
}

// writeProgram writes the image as an executable for Linux and returns its name.
func writeProgram(t *testing.T, img *obj.Image) string {
	t.Helper()
	var buf bytes.Buffer
	if err := obj.WriteExecutable(&buf, img, obj.ExeOptions{}); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(name, buf.Bytes(), 0o755); err != nil {
		t.Fatal(err)
	}
	if keep := os.Getenv("VAREMARA_KEEP_NATIVE"); keep != "" {
		if err := os.WriteFile(filepath.Join(keep, filepath.Base(t.Name())), buf.Bytes(), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return name
}

// run writes the image as an executable and runs it. It returns the two
// outputs and the exit code.
func run(t *testing.T, img *obj.Image) (stdout, stderr []byte, code int) {
	t.Helper()
	name := writeProgram(t, img)
	hosttest.LinuxAMD64(t, "the program")
	cmd := hosttest.Timed(t, 20, name)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Wait fails for every exit code but 0: the code is in the state.
	_ = cmd.Wait()
	return out.Bytes(), errOut.Bytes(), cmd.ProcessState.ExitCode()
}
