package native

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
)

// TestWorkers compiles a program of many units with one worker and with
// several, for each processor: the image is the same, whatever the number of them.
func TestWorkers(t *testing.T) {
	var src strings.Builder
	src.WriteString("package main\n\nvar total int\n\nfunc main() {\n")
	const n = 5*unitFuncs + 7
	for i := range n {
		fmt.Fprintf(&src, "\ttotal += f%d(%d)\n", i, i)
	}
	src.WriteString("}\n")
	for i := range n {
		// Functions of many sizes, with references to the other units.
		fmt.Fprintf(&src, "\nfunc f%d(x int) int {\n\tfor i := 0; i < x; i++ {\n\t\ttotal ^= i%s\n\t}\n\tif x > 1000 {\n\t\treturn f%d(x / 2)\n\t}\n\treturn x\n}\n",
			i, strings.Repeat(" + x*3", i%17), (i*31+5)%n)
	}
	prog := lowered(t, src.String())
	for name, opts := range map[string]Options{"amd64": {}, "arm64": {ARM64: true}, "riscv64": {RISCV64: true}} {
		opts.Entry = "main_main"
		want, err := compile(prog, Objects{}, opts, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, workers := range []int{2, 3, 8, 64} {
			got, err := compile(prog, Objects{}, opts, workers, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Text, want.Text) || !bytes.Equal(got.ROData, want.ROData) || !bytes.Equal(got.Data, want.Data) ||
				got.BSS != want.BSS || got.Entry != want.Entry || !reflect.DeepEqual(got.Symbols, want.Symbols) {
				t.Errorf("%d workers: the image is another one than that of 1 worker (for %s)", workers, name)
			}
		}
	}
}

// TestFirstError compiles a program with a mistake in two units: the error is
// that of the first function in the order of the program, every time.
func TestFirstError(t *testing.T) {
	prog := &lower.Program{}
	for i := range 4 * unitFuncs {
		f := &lower.Func{Symbol: fmt.Sprintf("f%d", i), Name: fmt.Sprintf("main.f%d", i), HasBody: true}
		if i == unitFuncs+3 || i == 3*unitFuncs {
			f.Body = []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "L"}}}
		}
		prog.Funcs = append(prog.Funcs, f)
	}
	for range 50 {
		_, err := compile(prog, Objects{}, Options{Entry: "f0"}, 8, nil)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("expected *errors.Error, got %T", err)
		}
		if got, want := appErr.Metadata["function"], fmt.Sprintf("main.f%d", unitFuncs+3); got != want {
			t.Fatalf("the error is for the function %v, want %s", got, want)
		}
	}
}
