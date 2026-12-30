package frontcompat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestTypesLeaves compares the leaves of vare/types (step 42.5, part A) with
// those of internal/types, by the commands of the program tools/internal/dump:
//   - "dump universe": the predeclared names of the universe and of the package unsafe, what
//     each is and its type, and the kind, the name, the properties, the size and the
//     alignment of each basic type;
//   - "dump exprs" over every file of the repository that parses: ExprString of every
//     expression, in the order that ast.Inspect visits them, with its position.
func TestTypesLeaves(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	want := goUniverse()
	got, err := run(env, repoRoot, dump, "universe")
	if err != nil {
		t.Fatal(err)
	}
	if got.exit != 0 || string(got.stdout) != want {
		t.Errorf("dump universe: exit code %d, %s", got.exit, firstDifference([]byte(want), got.stdout))
	}

	files := sourceFiles(t, repoRoot)
	if len(files) < 1000 {
		t.Fatalf("%d source files under %v, want more than a thousand", len(files), roots)
	}
	forEach(t, files, func(file string) string {
		text, ok := goExprs(file)
		if !ok {
			return "" // a mistake of syntax: the two commands say so, and tokens_test.go checks that
		}
		out, err := run(env, repoRoot, dump, "exprs", file)
		if err != nil {
			return err.Error()
		}
		if out.exit != 0 {
			return fmt.Sprintf("dump exprs: exit code %d, stderr %q", out.exit, out.stderr)
		}
		if string(out.stdout) != text {
			return "dump exprs: " + firstDifference([]byte(text), out.stdout)
		}
		return ""
	})
}

// goUniverse is what "dump universe" writes, made with internal/types.
func goUniverse() string {
	var out strings.Builder
	for _, scope := range []*types.Scope{types.Universe, types.Unsafe.Scope()} {
		fmt.Fprintf(&out, "scope %d names\n", scope.Len())
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			typ := ""
			if obj.Type() != nil {
				typ = types.TypeString(obj.Type(), nil)
			}
			fmt.Fprintf(&out, "%s\t%s\t%s\n", name, obj.String(), typ)
		}
	}
	for kind := types.Invalid; kind <= types.UnsafePointer; kind++ {
		t := types.Typ[kind]
		fmt.Fprintf(&out, "%d\t%s\t%d\t%d\t%d\n", int(t.Kind()), t.Name(), int(t.Info()), types.Sizes64.Sizeof(t), types.Sizes64.Alignof(t))
	}
	return out.String()
}

// goExprs is what "dump exprs" writes for the file, made with internal/types, and
// false when the file has a mistake of syntax.
func goExprs(name string) (string, bool) {
	file, err := source.ReadFile(repoRoot + "/" + name)
	if err != nil {
		return "", false
	}
	var diags source.Diagnostics
	tree := parser.ParseFile(file, &diags)
	if diags.Len() > 0 {
		return "", false
	}
	var out strings.Builder
	ast.Inspect(tree, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			fmt.Fprintf(&out, "%d:%d\t%s\n", file.Line(e.Pos()), file.Column(e.Pos()), types.ExprString(e))
		}
		return true
	})
	return out.String(), true
}
