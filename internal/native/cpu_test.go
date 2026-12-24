package native

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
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
	// On another machine the programs are written with the features of some
	// processor of the target, and run skips the rest.
	have := cpu.AVX2
	if hosttest.RunsLinuxAMD64() {
		var err error
		if have, err = cpu.Host(); err != nil {
			t.Skip(err)
		}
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

// TestCPUFeaturesOfC compares what a program finds out about the processor with
// what the C compiler's own way of asking says, which a Mac has too: there it is
// the processor that Rosetta shows. Not every compiler knows the name sha.
func TestCPUFeaturesOfC(t *testing.T) {
	prog := asking(t)
	for _, f := range prog.Funcs {
		if f.Symbol == "main_result" {
			prog.Start = f // a symbol that C sees
		}
	}
	u, err := CompileUnit(prog, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	asked := cpu.AVX2.All() | cpu.BMI2 | cpu.AES | cpu.PCLMUL
	var questions strings.Builder
	for _, name := range asked.Names() {
		f, unknown := cpu.Parse(name)
		if len(unknown) > 0 {
			t.Fatalf("no feature has the name %v", unknown)
		}
		fmt.Fprintf(&questions, "\tif (__builtin_cpu_supports(%q)) want |= %d;\n", name, f)
	}
	linkAndRun(t, fmt.Sprintf(`#include <stdint.h>
#include <stdio.h>
int64_t main_result(void *context, int64_t i);
int main(void) {
	void *context[16] = {0};
	int64_t want = 0, got = main_result(context, 0) & %d;
	__builtin_cpu_init();
%s	if (got != want) { printf("the program found %%#x, want %%#x\n", (unsigned)got, (unsigned)want); return 1; }
	return got & %d ? 42 : 2;
}
`, asked, questions.String(), cpu.SSSE3), u)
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
