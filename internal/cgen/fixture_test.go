package cgen

import (
	"bufio"
	"bytes"
	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/internal/lower"
	"io"
	"maps"
	"slices"
)

// Generate supplies isolated shape, writer-error and historical golden
// fixtures. Production builds can only emit a Project.
func Generate(w io.Writer, p *lower.Program, opts Options) error {
	if opts.Main && p.Start == nil {
		return errors.New(TagNoStart, "the program has no package runtime: nothing can start it")
	}
	g := newGenerator(w, p, opts)
	g.collect()
	g.file()
	g.namesOf(opts.Names)
	if err := g.w.Flush(); err != nil {
		return errors.NewErr(TagCWriteFailed, err)
	}
	if g.missing != "" {
		return errors.New(TagNoShape, "the checked mode of the C backend has no shape for a part of this program", "function", g.missingIn, "construct", g.missing)
	}
	return nil
}

// file writes the whole C file.
func (g *generator) file() {
	if !g.strict {
		g.printf("%s", prelude)
		g.printf("%s", preludeInt)
		g.program()
		return
	}
	if g.checked {
		g.printf("%s", CheckedHead())
		g.program()
		return
	}
	// The helper functions of strict C stand before the program, which says
	// which ones it calls.
	w := g.w
	var body bytes.Buffer
	g.w = bufio.NewWriter(&body)
	g.program()
	_ = g.w.Flush() // a bytes.Buffer takes everything
	g.w = w
	g.printf("%s", strictHead(g.atomics))
	g.printf("%s", StrictHelpers(slices.Collect(maps.Keys(g.helpers))...))
	_, _ = g.w.Write(body.Bytes())
}

// program writes what stands behind the prelude.
func (g *generator) program() {
	if !g.strict && (g.vectors || slices.ContainsFunc(g.prog.Types, func(s *lower.Struct) bool { return s.Vec != nil })) {
		g.printf("%s", psabi)
	}
	if g.vectors {
		g.printf("%s", preludeSimd)
	}
	if !g.strict && slices.ContainsFunc(g.prog.Funcs, func(f *lower.Func) bool { return f.CPU != 0 }) {
		g.printf("%s", targets)
	}
	if g.asksCPU && !g.strict {
		g.printf("%s", preludeCPU)
	}

	if !g.strict && g.words.Word() != 8 {
		g.printf("%s", prelude32)
	}
	if g.module && g.part != Crypto {
		g.printf("%s", preludeWasm)
	}

	g.programTypes()

	if g.panics() {
		g.printf("\n/* The runtime ends the program for a mistake that a check found. */\n")
	}
	if g.strict && g.panics() && g.prog.Check != nil {
		g.printf("static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	} else if !g.panics() {
		// strict C has no function that nothing calls
	} else if g.prog.Check != nil {
		g.printf("__attribute__((unused)) static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	} else {
		g.printf("_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n")
	}

	if len(g.prog.Funcs) > 0 {
		g.printf("\n/* Functions. */\n")
	}
	for _, f := range g.prog.Funcs {
		if !g.named(f) {
			continue
		}
		g.prototype(f)
	}
	if g.prog.Check != nil && g.panics() {
		end := "__builtin_trap();"
		if g.strict {
			end = "while (true) {\n    }"
		}
		g.printf("\nstatic _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {\n")
		g.printf("    %s(ctx, kind, a, b, c);\n", g.symbols[g.prog.Check])
		g.printf("    %s /* the runtime does not come back */\n}\n", end)
	}

	if len(g.prog.Data)+len(g.prog.Globals) > 0 {
		g.printf("\n/* Constant bytes and variables. */\n")
	}
	if g.part == Crypto {
		g.declareData()
	} else {
		g.defineData()
	}

	for _, f := range g.prog.Funcs {
		if g.defines(f) && g.written(f) {
			g.function(f)
		}
	}
	for _, f := range g.prog.Funcs {
		if f.Extern == lower.ReflectCallExtern && g.part != Crypto {
			g.reflectCall(f)
		}
	}
	if g.part != Crypto {
		g.asanHooks()
	}
	if g.main {
		g.thread()
		g.start()
	}
}
