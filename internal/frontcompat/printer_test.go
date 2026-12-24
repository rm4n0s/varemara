package frontcompat

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestPrinter: for every file of the repository that parses (step 42.3), the text
// that vare/printer writes for it (the command "dump fmt")
//   - parses to the same tree: "varemara dev ast" of the file and of the text give
//     the same dump, but for what the rules of gofmt change and the tree has a
//     node for: empty statements that are dropped, parentheses around the
//     condition of a header that are taken off, and numbers written as gofmt
//     writes them (normalizeDump takes the three out of both dumps);
//   - is a fixed point: printing the text again gives the text;
//   - has every comment and every directive that the file has, the same number
//     of them (the lexer of the compiler counts them).
//
// With the imports sorted (dump fmt -sort) the text is a fixed point too and has the same comments.
// covers: VR-2253
func TestPrinter(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)
	files := sourceFiles(t, repoRoot)
	if len(files) < 1000 {
		t.Fatalf("%d source files under %v, want more than a thousand", len(files), roots)
	}
	dir := t.TempDir()
	printed := 0
	var mu sync.Mutex
	forEach(t, files, func(file string) string {
		tree, err := run(env, repoRoot, compiler, "dev", "ast", file)
		if err != nil {
			return err.Error()
		}
		if tree.exit != 0 {
			return "" // the file has a mistake of syntax: nothing to print
		}
		mu.Lock()
		printed++
		n := printed
		mu.Unlock()
		comments, err := commentsOf(env, compiler, file)
		if err != nil {
			return err.Error()
		}
		for _, sort := range []bool{false, true} {
			args := []string{"fmt", file}
			if sort {
				args = []string{"fmt", "-sort", file}
			}
			text, err := run(env, repoRoot, dump, args...)
			if err != nil {
				return err.Error()
			}
			if text.exit != 0 || len(text.stderr) != 0 {
				return fmt.Sprintf("dump %v: exit code %d, stderr %q", args, text.exit, text.stderr)
			}
			name := filepath.Join(dir, fmt.Sprintf("%d-%v.vare", n, sort))
			if err := os.WriteFile(name, text.stdout, 0o600); err != nil {
				return err.Error()
			}
			if !sort {
				again, err := run(env, repoRoot, compiler, "dev", "ast", name)
				if err != nil {
					return err.Error()
				}
				if again.exit != 0 {
					return fmt.Sprintf("the text does not parse: %s", again.stderr)
				}
				if want, got := normalizeDump(string(tree.stdout)), normalizeDump(string(again.stdout)); want != got {
					return "the tree of the text differs from the tree of the file: " + firstDifference([]byte(want), []byte(got))
				}
			}
			args[len(args)-1] = name
			second, err := run(env, repoRoot, dump, args...)
			if err != nil {
				return err.Error()
			}
			if second.exit != 0 || string(second.stdout) != string(text.stdout) {
				return "printing the text again changes it: " + firstDifference(text.stdout, second.stdout)
			}
			after, err := commentsOf(env, compiler, name)
			if err != nil {
				return err.Error()
			}
			if after != comments {
				return fmt.Sprintf("%d comments and directives in the file, %d in the text", comments, after)
			}
		}
		return ""
	})
	if printed < 1000 {
		t.Errorf("%d files were printed, want more than a thousand", printed)
	}
	t.Logf("%d files printed of %d", printed, len(files))
}

// commentsOf returns the number of comments and directives that the compiler's
// lexer finds in the file.
func commentsOf(env []string, compiler, file string) (int, error) {
	out, err := run(env, repoRoot, compiler, "dev", "tokens", file)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, line := range strings.Split(string(out.stdout), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) > 1 && (fields[1] == "COMMENT" || fields[1] == "DIRECTIVE") {
			n++
		}
	}
	return n, nil
}

// A dump line is the indentation (two blanks for each level), an optional
// "label: ", and the kind of the node and what it says.
var dumpLine = regexp.MustCompile(`^( *)(?:([A-Za-z]+): )?([A-Z][A-Za-z]*)(?: (.*))?$`)

// numberLine is a line of a number literal.
var numberLine = regexp.MustCompile(`^( *(?:[A-Za-z]+: )?BasicLit )(INT|FLOAT|IMAG) (\S+)$`)

// normalizeDump takes out of a dump what the rules of gofmt change and what
// does not change what a program does: the empty statements, the parentheses
// (a ParenExpr line goes, and its operand takes its place), and the spelling of
// numbers (0X1F is 0x1F, 1E3 is 1e3, 0123i is 123i).
func normalizeDump(dump string) string {
	var out []string
	// parens holds, for each ParenExpr that is open, its indentation and its
	// label; the lines below it are moved one level up.
	type paren struct {
		indent int
		label  string
		first  bool
	}
	var parens []paren
	inRaw := false // inside a raw string that goes over several lines
	for _, line := range strings.Split(strings.TrimSuffix(dump, "\n"), "\n") {
		if inRaw {
			out = append(out, line)
			inRaw = strings.Count(line, "`")%2 == 0
			continue
		}
		m := dumpLine.FindStringSubmatch(line)
		if m == nil {
			out = append(out, line)
			continue
		}
		indent, label, kind := len(m[1]), m[2], m[3]
		for len(parens) > 0 && indent <= parens[len(parens)-1].indent {
			parens = parens[:len(parens)-1]
		}
		if kind == "EmptyStmt" {
			continue
		}
		if kind == "ParenExpr" {
			// a parenthesis inside a parenthesis passes the label on
			if len(parens) > 0 {
				if top := &parens[len(parens)-1]; top.first && indent == top.indent+2 {
					label = top.label
					top.first = false
				}
			}
			parens = append(parens, paren{indent, label, true})
			continue
		}
		shift := len(parens)
		newLabel := label
		if shift > 0 {
			if top := &parens[len(parens)-1]; top.first && indent == top.indent+2 {
				newLabel = top.label
				top.first = false
			}
		}
		line = strings.Repeat(" ", indent-2*shift)
		if newLabel != "" {
			line += newLabel + ": "
		}
		line += kind
		if m[4] != "" {
			line += " " + m[4]
		}
		if nm := numberLine.FindStringSubmatch(line); nm != nil {
			line = nm[1] + nm[2] + " " + normalizedNumber(nm[3])
		}
		if kind == "BasicLit" && strings.Contains(m[4], " `") && strings.Count(m[4], "`")%2 == 1 {
			inRaw = true
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n") + "\n"
}

// normalizedNumber is the rule of gofmt (go/printer, normalizedNumber): the
// prefix and the exponent in lower case, and no leading zeros in an integer
// imaginary literal.
func normalizedNumber(x string) string {
	if len(x) < 2 {
		return x
	}
	switch x[:2] {
	default:
		if i := strings.LastIndexByte(x, 'E'); i >= 0 {
			return x[:i] + "e" + x[i+1:]
		}
		if x[len(x)-1] == 'i' && !strings.ContainsAny(x, ".e") {
			x = strings.TrimLeft(x, "0_")
			if x == "i" {
				x = "0i"
			}
		}
	case "0X":
		x = "0x" + x[2:]
		if i := strings.LastIndexByte(x, 'P'); i >= 0 {
			x = x[:i] + "p" + x[i+1:]
		}
	case "0x":
		if i := strings.LastIndexByte(x, 'P'); i >= 0 {
			x = x[:i] + "p" + x[i+1:]
		}
	case "0O":
		x = "0o" + x[2:]
	case "0B":
		x = "0b" + x[2:]
	}
	return x
}

// TestNormalizeDump checks the normalization: what it takes out, and what it
// leaves.
func TestNormalizeDump(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"nothing to do", "File\n  Name: Ident p\n", "File\n  Name: Ident p\n"},
		{"empty statements go", "BlockStmt\n  ExprStmt\n    X: Ident a\n  EmptyStmt\n  ExprStmt\n    X: Ident b\n", "BlockStmt\n  ExprStmt\n    X: Ident a\n  ExprStmt\n    X: Ident b\n"},
		{"parentheses of a condition", "IfStmt\n  Cond: ParenExpr\n    X: CallExpr\n      Fun: Ident f\n      Arg: Ident a\n  Body: BlockStmt\n", "IfStmt\n  Cond: CallExpr\n    Fun: Ident f\n    Arg: Ident a\n  Body: BlockStmt\n"},
		{"the label passes through two levels", "ReturnStmt\n  Result: ParenExpr\n    X: ParenExpr\n      X: Ident a\n", "ReturnStmt\n  Result: Ident a\n"},
		{"two levels of parentheses", "ExprStmt\n  X: ParenExpr\n    X: ParenExpr\n      X: Ident a\n", "ExprStmt\n  X: Ident a\n"},
		{"numbers", "BasicLit INT 0X1F\nBasicLit FLOAT 1E3\nBasicLit IMAG 0123i\nBasicLit INT 0b1\nBasicLit INT 12\n", "BasicLit INT 0x1F\nBasicLit FLOAT 1e3\nBasicLit IMAG 123i\nBasicLit INT 0b1\nBasicLit INT 12\n"},
		{"a raw string over several lines", "ExprStmt\n  X: ParenExpr\n    X: BasicLit STRING `a\n      b\n  c`\n  ExprStmt\n    X: Ident z\n", "ExprStmt\n  X: BasicLit STRING `a\n      b\n  c`\n  ExprStmt\n    X: Ident z\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeDump(tt.in); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
