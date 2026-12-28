package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// writeTemp writes content to a new file and returns its name.
func writeTemp(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestDevGolden runs dev on test files of the lexer and of the parser: it
// writes what their golden files hold.
func TestDevGolden(t *testing.T) {
	tests := []struct {
		name   string
		sub    string
		file   string
		golden string
	}{
		{"tokens", "tokens", "../../testdata/lexer/tour.vare", "../../testdata/lexer/tour.tokens"},
		{"tokens of a file with every token", "tokens", "../../testdata/lexer/tokens.vare", "../../testdata/lexer/tokens.tokens"},
		{"ast", "ast", "../../testdata/parser/tour-3.1.vare", "../../testdata/parser/tour-3.1.ast"},
		{"ast of statements", "ast", "../../testdata/parser/stmt-varemara.vare", "../../testdata/parser/stmt-varemara.ast"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, err := os.ReadFile(tt.golden)
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"dev", tt.sub, tt.file}, &stdout, &stderr)
			if code != exitOK {
				t.Errorf("exit code = %d, want %d", code, exitOK)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want it empty", stderr.String())
			}
			if stdout.String() != string(want) {
				t.Errorf("stdout differs from %s:\n%s", tt.golden, stdout.String())
			}
		})
	}
}

// TestDevDiagnostics runs dev on files with mistakes: the diagnostics go to
// stderr in the order of the file, the output is still written, and the
// exit code is 1.
func TestDevDiagnostics(t *testing.T) {
	tests := []struct {
		name       string
		sub        string
		src        string
		wantStdout []string // parts of the output
		wantStderr string
	}{
		{
			"ast", "ast", "package p\n\nfunc f() {\n\tx := )\n\ty := 2 3\n}\n",
			[]string{"FuncDecl\n", "Name: Ident f\n", "Lhs: Ident y\n"},
			"FILE:4:7: expected operand, found ')'\nFILE:5:9: expected ';', found 3\n",
		},
		{
			"tokens", "tokens", "package p\nvar s = \"abc\nvar c = '\n",
			[]string{"1:1\tkeyword package\t\"package\"\n", "2:5\tIDENT\t\"s\"\n", "4:1\tEOF\n"},
			"FILE:2:9: string literal not terminated\nFILE:3:9: rune literal not terminated\n",
		},
		{
			"mistakes of the lexer and of the parser, sorted", "ast", "package p\nvar x = (1\nvar s = \"abc\n",
			[]string{"Name: Ident x\n", "Name: Ident s\n"},
			"FILE:2:11: expected ')', found newline\nFILE:3:9: string literal not terminated\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := writeTemp(t, "bad.vare", []byte(tt.src))
			var stdout, stderr bytes.Buffer
			code := run([]string{"dev", tt.sub, file}, &stdout, &stderr)
			if code != exitDiagnostics {
				t.Errorf("exit code = %d, want %d", code, exitDiagnostics)
			}
			for _, part := range tt.wantStdout {
				if !strings.Contains(stdout.String(), part) {
					t.Errorf("stdout has no %q:\n%s", part, stdout.String())
				}
			}
			if got := strings.ReplaceAll(stderr.String(), file, "FILE"); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}

// TestDevNoFail runs dev nofail on a package with functions that have a
// cant and cannot fail, and others that only look so, and on a package
// with a mistake.
func TestDevNoFail(t *testing.T) {
	want, err := os.ReadFile("testdata/nofail/want.txt")
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"dev", "nofail", "testdata/nofail"}, &stdout, &stderr); code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if got := filepath.ToSlash(stdout.String()); got != string(want) {
		t.Errorf("stdout differs from testdata/nofail/want.txt:\n%s", got)
	}

	bad := writeTemp(t, "bad.vare", []byte("package p\nvar x =\n"))
	stdout.Reset()
	if code := run([]string{"dev", "nofail", bad}, &stdout, &stderr); code != exitDiagnostics || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Errorf("with a mistake: exit code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

// TestDevErrors checks the errors of the compiler that dev can end with:
// each has exit code 2 and its route.
func TestDevErrors(t *testing.T) {
	good := writeTemp(t, "good.vare", []byte("package p\n"))
	bad := writeTemp(t, "bad.vare", []byte("package p\nvar x =\n"))
	notUTF8 := writeTemp(t, "latin1.vare", []byte("package p // caf\xe9\n"))
	lowerable := writeTemp(t, "lower.vare", []byte("package p\n\nvar x = 1\n"))

	tests := []struct {
		name      string
		args      []string
		stdout    failable
		stderr    failable
		wantTag   string
		wantRoute string
	}{
		{"file that is not UTF-8", []string{"dev", "ast", notUTF8}, ok, ok, source.TagSourceNotUTF8, "dispatch->cmdDev->ReadFile.SourceNotUTF8"},
		{"file that does not exist", []string{"dev", "tokens", filepath.Join(t.TempDir(), "none.vare")}, ok, ok, source.TagSourceReadFailed, "dispatch->cmdDev->ReadFile.SourceReadFailed"},
		{"tokens cannot be written", []string{"dev", "tokens", good}, fails, ok, tagOutputWriteFailed, "dispatch->cmdDev->devTokens.OutputWriteFailed"},
		{"tree cannot be written", []string{"dev", "ast", good}, fails, ok, ast.TagDumpWriteFailed, "dispatch->cmdDev->devAST->Dump"},
		{"diagnostics cannot be written", []string{"dev", "ast", bad}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdDev->Diagnostics.Print.DiagnosticsWriteFailed"},
		{"check of a path that does not exist", []string{"dev", "check", filepath.Join(t.TempDir(), "none")}, ok, ok, build.TagModuleNotFound, "dispatch->cmdDev->devCheck->Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound"},
		{"cache and nothing to do", []string{"dev", "cache"}, ok, ok, tagDevUsage, "dispatch->cmdDev.DevUsage"},
		{"gen-bench without a directory", []string{"dev", "gen-bench", "-funcs", "1000"}, ok, ok, tagDevUsage, "dispatch->cmdDev->devGenBench.DevUsage"},
		{"gen-bench with too few functions", []string{"dev", "gen-bench", "-funcs", "99", "-o", t.TempDir()}, ok, ok, tagDevUsage, "dispatch->cmdDev->devGenBench.DevUsage"},
		{"gen-bench with another flag", []string{"dev", "gen-bench", "-n", "1000"}, ok, ok, tagDevUsage, "dispatch->cmdDev->devGenBench.DevUsage"},
		{"gen-bench into a file", []string{"dev", "gen-bench", "-o", good}, ok, ok, tagBenchWriteFailed, "dispatch->cmdDev->devGenBench.BenchWriteFailed"},
		{"cache and something else", []string{"dev", "cache", "fill"}, ok, ok, tagDevUsage, "dispatch->cmdDev->devCache.DevUsage"},
		{"check of a directory without source files", []string{"dev", "check", t.TempDir()}, ok, ok, build.TagNoSourceFiles, "dispatch->cmdDev->devCheck->Load->Config.Load->Config.load->loader.parse->loader.sources.NoSourceFiles"},
		{"check of a file that is not UTF-8", []string{"dev", "check", notUTF8}, ok, ok, source.TagSourceNotUTF8, "dispatch->cmdDev->devCheck->Load->Config.Load->Config.load->loader.parse->loader.parseFiles->loader.parseFile->loader.read->ReadFile.SourceNotUTF8"},
		{"diagnostics of check cannot be written", []string{"dev", "check", bad}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdDev->devCheck->Diagnostics.Print.DiagnosticsWriteFailed"},
		{"check -types of a path that does not exist", []string{"dev", "check", "-types", filepath.Join(t.TempDir(), "none")}, ok, ok, build.TagModuleNotFound, "dispatch->cmdDev->devCheckTypes->Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound"},
		{"diagnostics of check -types cannot be written", []string{"dev", "check", "-types", bad}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdDev->devCheckTypes->Diagnostics.Print.DiagnosticsWriteFailed"},
		{"types of check -types cannot be written", []string{"dev", "check", "-types", lowerable}, fails, ok, tagOutputWriteFailed, "dispatch->cmdDev->devCheckTypes.OutputWriteFailed"},
		{"lowered form cannot be written", []string{"dev", "lower", lowerable}, fails, ok, lower.TagDumpWriteFailed, "dispatch->cmdDev->devCheck->Dump.DumpWriteFailed"},
		{"lower of a path that does not exist", []string{"dev", "lower", filepath.Join(t.TempDir(), "none")}, ok, ok, build.TagModuleNotFound, "dispatch->cmdDev->devCheck->Load->Config.Load->Config.load->Config.findModule->FindModule.ModuleNotFound"},
		{"nofail of a path that does not exist", []string{"dev", "nofail", filepath.Join(t.TempDir(), "none")}, ok, ok, build.TagModuleNotFound, "dispatch->cmdDev->devNoFail->Config.LoadPackage->Config.findModule->FindModule.ModuleNotFound"},
		{"diagnostics of nofail cannot be written", []string{"dev", "nofail", bad}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdDev->devNoFail->Diagnostics.Print.DiagnosticsWriteFailed"},
		{"profile of no package", []string{"dev", "profile"}, ok, ok, tagDevUsage, "dispatch->cmdDev->devProfile.DevUsage"},
		{"profile with another flag", []string{"dev", "profile", "-release", "cmp"}, ok, ok, tagDevUsage, "dispatch->cmdDev->devProfile.DevUsage"},
		{"profile of a package that is not there", []string{"dev", "profile", "none"}, ok, ok, build.TagNoSourceFiles, "dispatch->cmdDev->devProfile->CheckLibrary.NoSourceFiles"},
		{"profile that cannot be written", []string{"dev", "profile", "cmp"}, fails, ok, tagOutputWriteFailed, "dispatch->cmdDev->devProfile.OutputWriteFailed"},
		{"lines of profile cannot be written", []string{"dev", "profile", "destiny/cmd/destiny"}, ok, fails, source.TagDiagnosticsWriteFailed, "dispatch->cmdDev->devProfile->Diagnostics.Print.DiagnosticsWriteFailed"},
		{"lines of nofail cannot be written", []string{"dev", "nofail", "testdata/nofail"}, fails, ok, tagOutputWriteFailed, "dispatch->cmdDev->devNoFail.OutputWriteFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "profile that cannot be written" || tt.name == "lines of profile cannot be written" {
				builtNative(t) // "dev profile" reads the lowered form of the native backend
			}
			code, err := dispatch(tt.args, tt.stdout.writer(), tt.stderr.writer())
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, isApp := errors.FromError(err)
			if !isApp {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// failable chooses a writer that works or one that fails.
type failable bool

const (
	ok    failable = false
	fails failable = true
)

func (f failable) writer() interface{ Write([]byte) (int, error) } {
	if f {
		return failingWriter{}
	}
	return &bytes.Buffer{}
}

// TestDevCheck runs dev check on a file and on a directory: the diagnostics
// of the parser or of the checker go to stderr, sorted, nothing goes to
// stdout, and the exit code tells whether there was one.
func TestDevCheck(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		arg        string // the file to name, or "" for the directory
		wantCode   int
		wantStderr string
	}{
		{
			"a file that is right",
			map[string]string{"a.vare": "package p\n\nfunc add(a, b int) int { return a + b }\n"},
			"a.vare", exitOK, "",
		},
		{
			"a file with mistakes of types, in the order of the file",
			map[string]string{"a.vare": "package p\n\nvar s string = 1\n\nfunc f() int {\n\tx := 1\n\treturn y\n}\n"},
			"a.vare", exitDiagnostics,
			"DIR/a.vare:3:16: cannot use 1 (untyped int constant) as string value in variable declaration\n" +
				"DIR/a.vare:6:2: declared and not used: x\n" +
				"DIR/a.vare:7:9: undefined: y\n",
		},
		{
			"a syntax error: the checker does not run",
			map[string]string{"a.vare": "package p\n\nvar s string = 1\nvar = 2\n"},
			"a.vare", exitDiagnostics,
			"DIR/a.vare:4:5: expected 'IDENT', found '='\n",
		},
		{
			"a directory is one package: a name of one file is seen in the other",
			map[string]string{
				"a.vare":      "package p\n\nvar a = b + 1\n",
				"b.vare":      "package p\n\nconst b = 2\n",
				"b_test.vare": "package p\n\nvar wrong int = \"not part of the package\"\n",
			},
			"", exitOK, "",
		},
		{
			"a directory with mistakes in two files, sorted by file",
			map[string]string{
				"b.vare": "package p\n\nvar b bool = a\n",
				"a.vare": "package p\n\nvar a int = \"s\"\n",
			},
			"", exitDiagnostics,
			"DIR/a.vare:3:13: cannot use \"s\" (untyped string constant) as int value in variable declaration\n" +
				"DIR/b.vare:3:14: cannot use a (variable of type int) as bool value in variable declaration\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			path := dir
			if tt.arg != "" {
				path = filepath.Join(dir, tt.arg)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"dev", "check", path}, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			if got := strings.ReplaceAll(stderr.String(), dir, "DIR"); got != tt.wantStderr {
				t.Errorf("stderr:\n%swant:\n%s", got, tt.wantStderr)
			}
		})
	}
}

// TestDevCheckTypes runs dev check -types (step 42.7): the type of every expression of the
// packages of the program's own module, one a line, "<file>:<line>:<column>", a tab and the
// type; packages in the order in which they start, files in the order of their names,
// expressions by where they start and, at one place, the longer first. The packages of the
// standard library are left out, and a program with a mistake gets its diagnostics and no type.
func TestDevCheckTypes(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		arg        string // the file to name, or "" for the directory
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			"one file: the longer expression first at one place",
			map[string]string{"a.vare": "package p\n\nvar x = 1 + 2\n\nfunc f(s []int) int { return s[0] }\n"},
			"a.vare", exitOK,
			"DIR/a.vare:3:9\tint\n" +
				"DIR/a.vare:3:9\tuntyped int\n" +
				"DIR/a.vare:3:13\tuntyped int\n" +
				"DIR/a.vare:5:10\t[]int\n" +
				"DIR/a.vare:5:12\tint\n" +
				"DIR/a.vare:5:17\tint\n" +
				"DIR/a.vare:5:30\tint\n" +
				"DIR/a.vare:5:30\t[]int\n" +
				"DIR/a.vare:5:32\tint\n",
			"",
		},
		{
			"a module: the imported package first, files by name, no package of the library",
			map[string]string{
				"vare.mod":     "module example.org/m\n",
				"main.vare":    "package main\n\nimport (\n\t\"example.org/m/sub\"\n\t\"fmt\"\n)\n\nfunc main() { fmt.Println(sub.Double(21)) }\n",
				"b.vare":       "package main\n\nvar later = 2.5\n",
				"sub/sub.vare": "package sub\n\nfunc Double(n int) int { return n * 2 }\n",
			},
			"", exitOK,
			"DIR/sub/sub.vare:3:15\tint\n" +
				"DIR/sub/sub.vare:3:20\tint\n" +
				"DIR/sub/sub.vare:3:33\tint\n" +
				"DIR/sub/sub.vare:3:33\tint\n" +
				"DIR/sub/sub.vare:3:37\tint\n" +
				"DIR/b.vare:3:13\tfloat64\n" +
				"DIR/main.vare:8:15\tint\n" +
				"DIR/main.vare:8:15\tfunc(a ...any) (n int)\n" +
				"DIR/main.vare:8:27\tint\n" +
				"DIR/main.vare:8:27\tfunc(n int) int\n" +
				"DIR/main.vare:8:38\tint\n",
			"",
		},
		{
			"a mistake of types: the diagnostics and no type",
			map[string]string{"a.vare": "package p\n\nvar s string = 1\n"},
			"a.vare", exitDiagnostics, "",
			"DIR/a.vare:3:16: cannot use 1 (untyped int constant) as string value in variable declaration\n",
		},
		{
			"a mistake of syntax",
			map[string]string{"a.vare": "package p\n\nvar = 2\n"},
			"a.vare", exitDiagnostics, "",
			"DIR/a.vare:3:5: expected 'IDENT', found '='\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range tt.files {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			path := dir
			if tt.arg != "" {
				path = filepath.Join(dir, tt.arg)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"dev", "check", "-types", path}, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := strings.ReplaceAll(stdout.String(), dir, "DIR"); got != tt.wantStdout {
				t.Errorf("stdout:\n%swant:\n%s", got, tt.wantStdout)
			}
			if got := strings.ReplaceAll(stderr.String(), dir, "DIR"); got != tt.wantStderr {
				t.Errorf("stderr:\n%swant:\n%s", got, tt.wantStderr)
			}
		})
	}
}

// TestDevLower runs dev lower: the lowered form of a package without a
// mistake goes to stdout; a diagnostic of any stage goes to stderr, and
// then nothing is written to stdout.
func TestDevLower(t *testing.T) {
	tests := []struct {
		name       string
		src        string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			"a package that is right",
			"package main\n\nvar n = 2\n\nfunc double(a int) int { return a * n }\n",
			exitOK,
			"global main_n int64 = 2\n\nfunc main_double(ctx *Context, a int64) int64 {\n\treturn (a * @main_n)\n}\n",
			"",
		},
		{
			"a mistake that the checker finds",
			"package main\n\nfunc f() int { return \"a\" }\n",
			exitDiagnostics, "",
			"FILE:3:23: cannot use \"a\" (untyped string constant) as int value in return statement\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := writeTemp(t, "main.vare", []byte(tt.src))
			var stdout, stderr bytes.Buffer
			code := run([]string{"dev", "lower", file}, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout:\n%swant:\n%s", stdout.String(), tt.wantStdout)
			}
			if got := strings.ReplaceAll(stderr.String(), file, "FILE"); got != tt.wantStderr {
				t.Errorf("stderr:\n%swant:\n%s", got, tt.wantStderr)
			}
		})
	}
}

// TestDevProfile: what "dev profile" says of a package of the library that keeps the
// rules of the safety profile, of one that breaks a rule itself, and of one that imports
// such a package (SPEC §22.8).
//
// covers: VR-2028
func TestDevProfile(t *testing.T) {
	builtNative(t)
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"cmp", "math", "math/cmplx"}, "cmp\tyes\nmath\tSP-2 pow.vare:50\nmath/cmplx\tSP-2 std:math/pow.vare:50\n"},
		{[]string{"-all", "math", "cmp"}, "math\tSP-2 pow.vare:50\n\tstd:math/pow.vare:50:6: profile safety (SP-2): recursion: math.Pow->math.pow->math.Pow\ncmp\tyes\n"},
		{[]string{"net/textproto"}, "net/textproto\tSP-6 reader.vare:210\n"}, // behind a line of bufio
		{[]string{"-target", "freestanding/amd64", "unsafe"}, "unsafe\tyes\n"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run(append([]string{"dev", "profile"}, tt.args...), &stdout, &stderr)
		if code != exitOK || stdout.String() != tt.want || stderr.Len() > 0 {
			t.Errorf("%v: exit code %d and\n%s%swant\n%s", tt.args, code, &stdout, &stderr, tt.want)
		}
	}
	// What is no diagnostic of the profile is printed as any other.
	var stdout, stderr bytes.Buffer
	if code := run([]string{"dev", "profile", "destiny/cmd/destiny"}, &stdout, &stderr); code != exitDiagnostics || stdout.Len() > 0 || !strings.Contains(stderr.String(), "is a program, not a package") {
		t.Errorf("a program: exit code %d and\n%s%s", code, &stdout, &stderr)
	}
}

func TestValidationStart(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var out bytes.Buffer
	_, err := cmdDev([]string{"validate", "-status"}, &out, &out)
	e, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected tagged error, got %v", err)
	}
	if !e.HasRoute("cmdDev.ValidationStart") {
		t.Error(e.Route())
	}
}
