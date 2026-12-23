package native

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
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
// start of the program writes them to its standard output as bytes. The same program
// for arm64, RISC-V and the Windows calling convention has to give the same.
func results(t *testing.T, src string, n int) []int64 {
	t.Helper()
	img := imageOf(t, lowered(t, src), n, Options{})
	out, _, code := run(t, img)
	if code != 0 || len(out) != 8*n {
		t.Fatalf("the program ended with %d after %d of %d results", code, len(out)/8, n)
	}
	list := make([]int64, n)
	for i := range list {
		list[i] = int64(binary.LittleEndian.Uint64(out[8*i:]))
	}
	onARM64.same(t, src, list)
	onRISCV64.same(t, src, list)
	sameForWindows(t, src, list)
	return list
}

// imageOf compiles the program for results, with an entry of its own. With
// Options.Windows the entry calls in the way of Windows, and the program ends with
// changedRegister when a function did not give back a register that it keeps there.
func imageOf(t *testing.T, prog *lower.Program, n int, opts Options) *obj.Image {
	t.Helper()
	return imageWith(t, prog, Objects{}, n, opts)
}

// imageWith is imageOf for a program with assembly.
func imageWith(t *testing.T, prog *lower.Program, objects Objects, n int, opts Options) *obj.Image {
	t.Helper()
	opts.Entry = "start"
	fn := funcOf(t, prog, "result")
	first, second, home := amd64.RDI, amd64.RSI, int32(0)
	if opts.Windows {
		first, second, home = amd64.RCX, amd64.RDX, 32
	}
	img, err := compile(prog, objects, opts, 2, func(b *amd64.Buf, l *linker) {
		context := int32(lower.Sizeof(lower.ContextType)+15) &^ 15
		room := home + context + 16
		b.AluRI(amd64.SUB, amd64.W64, amd64.RSP, room)
		b.MovRR(amd64.W64, amd64.RDI, amd64.RSP)
		b.MovRI(amd64.RCX, int64(room))
		b.MovRI(amd64.RAX, 0)
		b.RepStosb()
		for _, f := range prog.Inits {
			b.Lea(first, amd64.MemB(amd64.RSP, home))
			b.CallSym(l.Symbol(f))
		}
		b.MovRI(amd64.RBX, 0)
		next, done, changed := b.NewLabel(), b.NewLabel(), b.NewLabel()
		b.Bind(next)
		b.AluRI(amd64.CMP, amd64.W64, amd64.RBX, int32(n))
		b.Jcc(amd64.CondE, done)
		if opts.Windows {
			for i, r := range keptByWindows {
				b.MovRI(r, int64(1000+i))
			}
			for x := amd64.X6; x <= amd64.X15; x++ {
				b.MovdXR(amd64.W64, x, amd64.RDI)
				b.VecXX(amd64.PUNPCKLQDQ, x, x)
			}
		}
		b.Lea(first, amd64.MemB(amd64.RSP, home))
		b.MovRR(amd64.W64, second, amd64.RBX)
		b.CallSym(l.Symbol(fn))
		b.MovMR(amd64.W64, amd64.MemB(amd64.RSP, home+context), amd64.RAX)
		if opts.Windows {
			for i, r := range keptByWindows {
				b.AluRI(amd64.CMP, amd64.W64, r, int32(1000+i))
				b.Jcc(amd64.CondNE, changed)
			}
			for x := amd64.X6; x <= amd64.X15; x++ {
				b.MovdRX(amd64.W64, amd64.RAX, x)
				b.AluRR(amd64.CMP, amd64.W64, amd64.RAX, amd64.RDI)
				b.Jcc(amd64.CondNE, changed)
				b.VecShiftI(amd64.PSRLDQ, x, 8)
				b.MovdRX(amd64.W64, amd64.RAX, x)
				b.AluRR(amd64.CMP, amd64.W64, amd64.RAX, amd64.RDI)
				b.Jcc(amd64.CondNE, changed)
			}
		}
		b.MovRI(amd64.RAX, 1) // write
		b.MovRI(amd64.RDI, 1)
		b.Lea(amd64.RSI, amd64.MemB(amd64.RSP, home+context))
		b.MovRI(amd64.RDX, 8)
		b.Syscall()
		b.Inc(amd64.W64, amd64.RBX)
		b.Jmp(next)
		b.Bind(done)
		b.MovRI(amd64.RAX, 60) // exit
		b.MovRI(amd64.RDI, 0)
		b.Syscall()
		b.Bind(changed)
		b.MovRI(amd64.RAX, 60)
		b.MovRI(amd64.RDI, changedRegister)
		b.Syscall()
	})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// run writes the image as an executable and runs it. It returns the two
// outputs and the exit code.
func run(t *testing.T, img *obj.Image) (stdout, stderr []byte, code int) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the code is for Linux on x86-64, and this machine is " + runtime.GOOS + " on " + runtime.GOARCH)
	}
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
	cmd := exec.Command("timeout", "-k", "5", "20", name)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Wait fails for every exit code but 0: the code is in the state.
	_ = cmd.Wait()
	return out.Bytes(), errOut.Bytes(), cmd.ProcessState.ExitCode()
}
