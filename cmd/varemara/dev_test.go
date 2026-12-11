package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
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

// TestDevErrors checks the errors of the compiler that dev can end with:
// each has exit code 2 and its route.
func TestDevErrors(t *testing.T) {
	good := writeTemp(t, "good.vare", []byte("package p\n"))
	bad := writeTemp(t, "bad.vare", []byte("package p\nvar x =\n"))
	notUTF8 := writeTemp(t, "latin1.vare", []byte("package p // caf\xe9\n"))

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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
