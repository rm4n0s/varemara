package native

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
)

// asking returns a program whose function result is what the processor has.
func asking(t *testing.T) *lower.Program {
	t.Helper()
	prog := lowered(t, "package main\n\nfunc ask() uint32 { return 0 }\n\nfunc result(i int) int { return int(ask()) }\n")
	for _, f := range prog.Funcs {
		if f.Symbol == "main_ask" {
			f.Body = []lower.Stmt{&lower.Return{Value: &lower.CPUFeatures{}}}
		}
	}
	return prog
}

// TestCPUFeatures compares what a program finds out about the processor with
// what the system says, and checks the start of a program that needs some of
// it (SPEC §5.4, -cpu).
func TestCPUFeatures(t *testing.T) {
	have, err := cpu.Host()
	if err != nil {
		t.Skip(err)
	}
	missing := cpu.PMULL | cpu.SHA2 // which no processor of this target has
	tests := []struct {
		name   string
		opts   Options
		code   int
		stderr string
	}{
		{"asks", Options{}, 0, ""},
		{"needs what is there", Options{CPU: have, NeedCPU: true}, 0, ""},
		{"needs what is not there", Options{CPU: have | missing, NeedCPU: true}, 2, "this program needs a processor with pmull, sha2\n"},
		{"needs one that is not there", Options{CPU: cpu.SHA2, NeedCPU: true}, 2, "this program needs a processor with sha2\n"},
		{"is not checked", Options{CPU: have | missing}, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, stderr, code := run(t, imageOf(t, asking(t), 1, tt.opts))
			if code != tt.code || string(stderr) != tt.stderr {
				t.Fatalf("the program ended with %d and %q, want %d and %q", code, stderr, tt.code, tt.stderr)
			}
			if code == 0 && (len(out) != 8 || cpu.Features(binary.LittleEndian.Uint64(out)) != have) {
				t.Errorf("the program found %x, want %x (%v)", out, uint32(have), have)
			}
		})
	}
}

// TestCPUShape compares the function that asks the processor with the block `cpu` of
// SHAPES-native.md, which the validator compares a program with.
func TestCPUShape(t *testing.T) {
	text, err := os.ReadFile("../../docs/qualification/SHAPES-native.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, _ := strings.Cut(string(text), "```cpu\n")
	block, _, _ = strings.Cut(block, "```")
	var want []byte
	for line := range strings.Lines(block) {
		b, err := hex.DecodeString(strings.ReplaceAll(line[:22], " ", ""))
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, b...)
	}
	o, err := cpuObject(0, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := o.Sections[0].Data; !bytes.Equal(got, want) {
		t.Errorf("the function is\n% x\nand the document has\n% x", got, want)
	}
}

// TestCPUObjectError checks the error for code of the compiler itself that
// cannot be assembled.
func TestCPUObjectError(t *testing.T) {
	_, err := cpuObject(cpu.AVX2, "no name")
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("cpuObject.CPUCheckFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if _, err := Compile(asking(t), Objects{}, Options{Entry: "no name", CPU: cpu.AVX2, NeedCPU: true}); err == nil {
		t.Error("Compile takes the entry")
	}
}
