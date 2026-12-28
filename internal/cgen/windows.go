package cgen

import (
	"slices"

	"github.com/rm4n0s/varemara/internal/lower"
)

// copiesParam reports whether a function copies a parameter of the type t into a variable of its
// own. A caller in C for Windows hands over the address of a copy of a struct, and the gcc
// of MinGW puts that copy at a multiple of 16 when the type asks for more (its bug 54412);
// a variable of the function is where its type says.
func (g *generator) copiesParam(t lower.Type) bool {
	return g.windows && g.words.AlignOf(t) > 16 && !wide(t)
}

// A shared library of Windows (SPEC §23.3).

// export returns the word of a function that the library shows, with which the linker of
// Windows puts it into the list of its names, and nothing for any other function and any
// other program: without such a word in any file it would show every function.
func (g *generator) export(f *lower.Func) string {
	if slices.Contains(g.shown, f.Export) {
		return "__declspec(dllexport) "
	}
	return ""
}

// dllMain writes the function that Windows calls when a process loads the library, when
// the process lets it go or ends, and when one of its threads starts and ends. The first
// call starts the library: the runtime gets no arguments, and asks the system for the
// environment (std/runtime/env_libc_windows.vare).
func (g *generator) dllMain() {
	g.printf("\n/* The start of the library: Windows calls it, with the reason 1 (DLL_PROCESS_ATTACH) when it loads it. */\n")
	g.printf("int DllMain(void *library, uint32_t reason, void *reserved);\n")
	g.printf("int DllMain(void *library, uint32_t reason, void *reserved) {\n")
	g.printf("    (void)library;\n    (void)reserved;\n")
	g.printf("    if (reason == 1U) {\n        vr_ctx ctx = {0};\n")
	g.printf("        %s(&ctx, -1, (void *)0);\n    }\n    return 1;\n}\n", g.symbols[g.prog.Start])
}
