package cgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestHostFunctions: a function of the host of a module is declared with clang's
// attributes, and one that is an instruction of WebAssembly has its body in the C;
// strict C says which exception each is.
//
// covers c: VR-3380 VR-3362
func TestHostFunctions(t *testing.T) {
	const src = `package main

import "unsafe"

//vare:import wasi_snapshot_preview1 fd_close
func hostClose(fd int32) int32

//vare:extern vr_wasm_memory_grow
func memoryGrow(pages uintptr) uintptr

//vare:extern vr_wasm_memory_fill
func memoryFill(p unsafe.Pointer, c int32, n uintptr)

func use(p unsafe.Pointer) int32 {
	memoryFill(p, 0, memoryGrow(1))
	return hostClose(3)
}
`
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{false, true} {
		code := generateFor(t, types.Config{Target: "wasip1/wasm32", Sizes: types.Sizes32}, path, false,
			cgen.Options{StrictC: strict, Module: true}, lower.Options{TypedSlices: strict, Sizes: types.Sizes32})
		note := ""
		if strict {
			note = " /* E-22 */"
		}
		for _, want := range []string{
			"\n__attribute__((import_module(\"wasi_snapshot_preview1\"), import_name(\"fd_close\"))) int32_t ",
			"return (uint32_t)__builtin_wasm_memory_grow(0, ",
			"(void)__builtin_memset(",
		} {
			line := ""
			if at := strings.Index(code, want); at >= 0 {
				line, _, _ = strings.Cut(code[at+1:], "\n")
			}
			if line == "" || !strings.HasSuffix(line, note) || !strict && strings.Contains(line, "E-22") {
				t.Errorf("strict %t: the line of %q is %q", strict, want, line)
			}
		}
		if t.Failed() {
			t.Log(code[strings.Index(code, "/* Functions. */"):])
		}
	}
}
