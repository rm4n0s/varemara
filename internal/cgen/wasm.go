package cgen

import (
	"fmt"

	"github.com/rm4n0s/varemara/internal/lower"
)

// wasmBodies has what the functions of the runtime do that are one instruction of
// WebAssembly (SPEC §16.5, std/runtime/mem_sys_wasm32.vare), by their names in C,
// with the names of the parameters as the verbs %[1]s, %[2]s and %[3]s.
var wasmBodies = map[string]string{
	"vr_wasm_memory_grow": "return (uint32_t)__builtin_wasm_memory_grow(0, %[1]s);",
	"vr_wasm_memory_copy": "(void)__builtin_memmove(%[1]s, %[2]s, %[3]s);",
	"vr_wasm_memory_fill": "(void)__builtin_memset(%[1]s, %[2]s, %[3]s);",
}

// fromHost reports whether f is a function of the host of a module
// (//vare:import, SPEC §14.6) or one of wasmBodies: neither has a name that the
// linker looks for. In a program for Windows a function with //vare:import is one of
// a library, which the linker finds by its name.
func (g *generator) fromHost(f *lower.Func) bool {
	return g.module && f.Module != "" || wasmBodies[f.Extern] != ""
}

// hostFunc writes the declaration of a function of fromHost: with clang's
// attributes for the module and the name of an imported function, and with its body
// for an instruction.
func (g *generator) hostFunc(f *lower.Func) {
	note := ""
	if g.strict {
		note = fmt.Sprintf(" /* E-%d */", exceptionHost)
	}
	if f.Module != "" {
		g.printf("__attribute__((import_module(%s), import_name(%s))) %s;%s\n", cString([]byte(f.Module)), cString([]byte(f.Extern)), g.signature(f), note)
		return
	}
	names := make([]any, len(f.Params))
	for i := range names {
		names[i] = paramName(f, i)
	}
	g.printf("__attribute__((unused)) static inline %s {%s\n    %s%s\n}\n", g.signature(f), note, fmt.Sprintf(wasmBodies[f.Extern], names...), note)
}
