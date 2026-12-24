package frontcompat

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestAST: for every file of the repository, the files of testdata/errors
// included, "varemara dev ast" and "dump ast" of the front end in Varemara give
// the same bytes on the standard output (the tree) and on the standard error
// output (the diagnostics), and the same exit code (step 42.2). A file under
// testdata/errors whose mistakes are all of types parses without a diagnostic in both.
// covers: VR-2252
func TestAST(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)
	files := sourceFiles(t, repoRoot)
	if len(files) < 1000 {
		t.Fatalf("%d source files under %v, want more than a thousand", len(files), roots)
	}
	errors := 0
	for _, file := range files {
		if strings.HasPrefix(file, "testdata/errors/") {
			errors++
		}
	}
	if errors < 50 {
		t.Fatalf("%d files under testdata/errors, want at least 50", errors)
	}
	t.Logf("%d source files under %v, %d of them under testdata/errors", len(files), roots, errors)
	forEach(t, files, func(file string) string {
		want, err := run(env, repoRoot, compiler, "dev", "ast", file)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "ast", file)
		if err != nil {
			return err.Error()
		}
		return differ(want, got)
	})
}

// astMutations are what is put into a copy of a file to make its syntax wrong:
// brackets and keywords where they do not belong, and what the lexer reports.
var astMutations = []string{
	")", "(", "]", "[", "}", "{", ",", ";", ":", ":=", "=", "->", "...", ".", "*", "&", "!", "~", "|",
	"else", "case", "default", "func", "type", "var", "const", "import", "package", "return", "if", "for",
	"range", "switch", "try", "fail", "grow", "resume", "cant", "grows", "defer", "x.(type)", "struct{",
	"interface{", "map[", "[]", "[...]", "[dynamic]", "//vare:packed\n", "//vare:export\n", "/*", "\"",
	"`", "'", "\x00", "\xff", "\n", "\r\n", "1e", "0x",
}

// parserMalformed are sources of the syntax that the seeds do not have: where the
// lexer and the parser have a mistake at one position or at two that are next to
// each other, the end of the file in the middle of a construct, and the deepest
// that the parser in Varemara goes.
var parserMalformed = []string{
	"package p\nvar x = try 'ab'\n", "package p\nvar y = try \"abc\n", "package p\nvar z = try 0x\n",
	"package p\ntype Siz/*ed [len(table)]byte\n", "package p\nfunc f() {\n\tx := a.(type)\n\tswitch y := b.(type) {\n\tcase int:\n}\n",
	"package p\nfunc f(a int b int) { fail X(\"m\" k: 1) }\n", "package p\nvar x = a->b.c.T->d\n", "package p\nvar x = [", "package p\nfunc (", "package p\nimport (\n\t\"a\"\n",
	"//vare:export\n\npackage p\n//vare:packed\nvar x int\n", "package p\nfunc f() { if x { } else y }\n", "package p\nfunc f() { for range { } }\n",
}

// parserSeeds are the files that the malformed sources of TestASTMalformed are
// made from: every file of testdata/parser and of testdata/errors, the sources
// of the tour, and the files of the packages of the front end in Varemara.
func parserSeeds(t *testing.T) []string {
	t.Helper()
	var seeds []string
	for _, dir := range []string{"testdata/parser", "testdata/errors", "std/vare/ast", "std/vare/parser"} {
		list, err := filepath.Glob(filepath.Join(repoRoot, dir, "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range list {
			if strings.HasSuffix(name, "_test.vare") {
				continue
			}
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			seeds = append(seeds, string(data))
		}
	}
	return seeds
}

// TestASTMalformed: the two front ends also agree on what the files of the
// repository do not show, the mistakes of syntax that the parser goes on after:
// the sources of malformed (the lexer's), and copies of the seeds with a token
// that does not belong put into them, a span cut out of them, or the end cut off,
// at places that a generator of fixed seed picks.
func TestASTMalformed(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	var sources []string
	sources = append(sources, malformed...)
	sources = append(sources, parserMalformed...)
	seeds := parserSeeds(t)
	if len(seeds) < 40 {
		t.Fatalf("%d files to mutate, want at least 40", len(seeds))
	}
	// A linear congruential generator: the same sources on every run.
	state := uint64(7)
	next := func(n int) int {
		state = state*6364136223846793005 + 1442695040888963407
		return int(state>>33) % n
	}
	for _, seed := range seeds {
		for range 12 {
			text := seed
			switch next(3) {
			case 0: // a token that does not belong
				at := next(len(text) + 1)
				text = text[:at] + astMutations[next(len(astMutations))] + text[at:]
			case 1: // a span cut out
				at := next(len(text) + 1)
				end := at + next(1+len(text)/20)
				if end > len(text) {
					end = len(text)
				}
				text = text[:at] + text[end:]
			default: // the end cut off
				text = text[:next(len(text)+1)]
			}
			if next(4) == 0 {
				at := next(len(text) + 1)
				text = text[:at] + astMutations[next(len(astMutations))] + text[at:]
			}
			sources = append(sources, text)
		}
	}

	dir := t.TempDir()
	files := make([]string, len(sources))
	for i, text := range sources {
		files[i] = filepath.Join(dir, fmt.Sprintf("m%04d.vare", i))
		if err := os.WriteFile(files[i], []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	invalid := 0
	for _, text := range sources {
		if !utf8.ValidString(text) {
			invalid++
		}
	}
	t.Logf("%d malformed sources, %d of them not UTF-8", len(files), invalid)
	forEach(t, files, func(file string) string {
		want, err := run(env, dir, compiler, "dev", "ast", file)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, dir, dump, "ast", file)
		if err != nil {
			return err.Error()
		}
		if want.exit == exitError {
			// A file that is not UTF-8 is never read (see TestTokensMalformed).
			if got.exit != exitError || len(want.stdout) != 0 || len(got.stdout) != 0 {
				return fmt.Sprintf("a file that cannot be read: exit code %d, and %d with the front end in Varemara; output %q and %q", want.exit, got.exit, want.stdout, got.stdout)
			}
			return ""
		}
		return differ(want, got)
	})
}

// TestASTNesting: the two parsers give the same tree for a file nested as deeply
// as the parser in Varemara accepts (its limit is 2000 levels, the compiler's
// 100000: QUESTIONS 580), for each of the constructs that nest; "fmt" and "dump
// types" do not crash on the same files (QUESTIONS 772).
func TestASTNesting(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)
	rep := strings.Repeat
	// The numbers are what one repetition costs in levels of nesting: the
	// sources are kept under 1900 levels.
	sources := map[string]string{
		"parentheses": "var x = " + rep("(", 600) + "1" + rep(")", 600),
		"unary":       "var x = " + rep("!", 1800) + "x",
		"binary":      "var x = 1" + rep(" + 1", 1800),
		"pointers":    "var x " + rep("*", 1800) + "T",
		"slices":      "var x " + rep("[]", 1800) + "T",
		"literals":    "var x = T" + rep("{", 1800) + rep("}", 1800),
		"selectors":   "var x = a" + rep(".b", 1800),
		"blocks":      "func f() {\n" + rep("{\n", 900) + rep("}\n", 900) + "}",
		"ifs":         "func f() {\n" + rep("if x {\n", 450) + rep("}\n", 450) + "}",
		"calls":       "var x = " + rep("f(", 600) + "1" + rep(")", 600),
		// An interface and a function type cost three levels (QUESTIONS 772).
		"interfaces": "var x " + rep("interface{ m(x ", 600) + "T" + rep(") }", 600),
		"func types": "var x " + rep("func() ", 600) + "T",
	}
	dir := t.TempDir()
	var files []string
	for name, src := range sources {
		file := filepath.Join(dir, name+".vare")
		if err := os.WriteFile(file, []byte("package p\n"+src+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	forEach(t, files, func(file string) string {
		want, err := run(env, dir, compiler, "dev", "ast", file)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, dir, dump, "ast", file)
		if err != nil {
			return err.Error()
		}
		if want.exit != 0 || len(want.stdout) < 1000 {
			return fmt.Sprintf("the compiler's parser gave exit code %d and %d bytes: the source is wrong", want.exit, len(want.stdout))
		}
		if why := differ(want, got); why != "" {
			return why
		}
		// The printer and the checker take what the parser takes: each ends
		// with an exit code, never with a crash of the stack (a signal gives
		// the exit code -1) and never with a report of a sanitizer.
		for _, cmd := range [][]string{{compiler, "fmt", "-l", file}, {dump, "types", file}} {
			res, err := run(env, dir, cmd[0], cmd[1:]...)
			if err != nil {
				return err.Error()
			}
			if res.exit < 0 || res.exit > 2 || bytes.Contains(res.stderr, []byte("Sanitizer")) {
				return fmt.Sprintf("%s: exit code %d, standard error output:\n%.300s", strings.Join(cmd[1:], " "), res.exit, res.stderr)
			}
		}
		return ""
	})
}

// TestDumpProgramTests runs the tests of the program tools/internal/dump itself
// (its file main_test.vare), which no other harness reaches: "dump ast" under the tracking allocator leaves no block (step 42.2).
// covers: VR-2252
func TestDumpProgramTests(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	out, err := run(env, repoRoot, compiler, "test", "tools/internal/dump")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 0 || !strings.Contains(string(out.stdout), "ok  \ttools/internal/dump") {
		t.Fatalf("varemara test tools/internal/dump: exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
	}
}
