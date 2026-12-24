package frontcompat

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/internal/types"
)

// typesPackage is the directory of vare/types: the commands of this file run in it, so
// that the diagnostics name the files as the tests of Varemara do.
const typesPackage = repoRoot + "/std/vare/types"

var updateDecls = flag.Bool("update-decls", false, "write the golden files of std/vare/types/testdata/decls and testdata/gotests")

// goCheckDump is what "dump check" writes to the standard output for the files, made
// with internal/types, and false when a file has a mistake of syntax (then it writes
// nothing).
func goCheckDump(dir string, names ...string) (string, bool) {
	set := source.NewSet()
	var diags source.Diagnostics
	var files []*ast.File
	for _, name := range names {
		file, err := source.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", false
		}
		set.Add(file)
		files = append(files, parser.ParseFile(file, &diags))
	}
	if diags.Len() > 0 {
		return "", false
	}
	res := types.Check(files, set, &diags)
	var out strings.Builder
	scope := res.Pkg.Scope()
	fmt.Fprintf(&out, "package %s %d names\n", res.Pkg.Name(), scope.Len())
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		typ := ""
		if obj.Type() != nil {
			typ = types.TypeString(obj.Type(), nil)
			if _, isType := obj.(*types.TypeName); isType && obj.Type().Underlying() != obj.Type() {
				typ = fmt.Sprintf("%s = %s", typ, types.TypeString(obj.Type().Underlying(), nil))
			}
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", name, obj.String(), typ)
	}
	info := res.Info
	fmt.Fprintf(&out, "recorded: %d defs, %d uses, %d types, %d scopes, %d initializers\n", len(info.Defs), len(info.Uses), len(info.Types), len(info.Scopes), len(info.InitOrder))
	writeRecorded(&out, set, res.Pkg, info)
	return out.String(), true
}

// writeRecorded writes what the checker recorded, one line for each entry, sorted: the type
// and the value of every expression, the objects that every name declares and the declaration
// that every use refers to (the same text as "dump check" and the tests of vare/types make).
func writeRecorded(out *strings.Builder, set *source.Set, pkg *types.Package, info *types.Info) {
	at := func(p source.Pos) string {
		q := set.Position(p)
		return fmt.Sprintf("%05d:%04d", q.Line, q.Col)
	}
	typeText := func(t types.Type) string {
		if t == nil {
			return "-"
		}
		return types.TypeString(t, nil)
	}
	var lines []string
	for e, tv := range info.Types {
		kind := "value"
		switch {
		case tv.IsVoid():
			kind = "void"
		case tv.IsType():
			kind = "type"
		case tv.IsBuiltin():
			kind = "builtin"
		case tv.IsNil():
			kind = "nil"
		case tv.IsConst():
			kind = "const " + tv.Value.String()
		case tv.Addressable():
			kind = "var"
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%s", at(e.Pos()), types.ExprString(e), kind, typeText(tv.Type)))
	}
	sort.Strings(lines)
	out.WriteString("types\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for id, obj := range info.Defs {
		text := "-"
		if obj != nil {
			text = obj.String() + "\t" + typeText(obj.Type())
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", at(id.Pos()), id.Name, text))
	}
	sort.Strings(lines)
	out.WriteString("defs\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for id, obj := range info.Uses {
		decl := "-"
		if obj.Pos().IsValid() {
			decl = at(obj.Pos())
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%s", at(id.Pos()), id.Name, obj.String(), decl))
	}
	sort.Strings(lines)
	out.WriteString("uses\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for e, sel := range info.Selections {
		kind, name := "field", ""
		switch {
		case sel.Method() != nil && sel.MethodExpr():
			kind, name = "method expression", sel.Method().Name()
		case sel.Method() != nil:
			kind, name = "method", sel.Method().Name()
		default:
			name = sel.Obj().Name()
		}
		holder := "-"
		if sel.Holder() != nil {
			holder = typeText(sel.Holder())
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%d\t%v\t%v\t%s", at(e.Pos()), types.ExprString(e), kind, name, typeText(sel.Recv()), sel.Index(), sel.Path(), sel.Indirect(), holder))
	}
	sort.Strings(lines)
	out.WriteString("selections\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for e, r := range info.Routes {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", at(e.Pos()), types.ExprString(e), r.Text()))
	}
	sort.Strings(lines)
	out.WriteString("routes\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for e, arr := range info.SliceLits {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", at(e.Pos()), types.ExprString(e), typeText(arr)))
	}
	sort.Strings(lines)
	out.WriteString("slicelits\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for c, v := range info.Implicits {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", at(c.Pos()), v.Name(), typeText(v.Type())))
	}
	sort.Strings(lines)
	out.WriteString("implicits\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for lit, vars := range info.Captures {
		var names []string
		for _, v := range vars {
			names = append(names, v.Name())
		}
		lines = append(lines, fmt.Sprintf("%s\t%s", at(lit.Pos()), strings.Join(names, " ")))
	}
	sort.Strings(lines)
	out.WriteString("captures\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	lines = lines[:0]
	for id, inst := range info.Instances {
		var targs []string
		for _, t := range inst.Instance().TypeArgs {
			targs = append(targs, typeText(t))
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%s", at(id.Pos()), id.Name, typeText(inst.Signature()), strings.Join(targs, ", ")))
	}
	sort.Strings(lines)
	out.WriteString("instances\n")
	for _, l := range lines {
		out.WriteString(l + "\n")
	}
	// The generic functions and types of the package with each instance, in the order of the
	// first use.
	out.WriteString("generics\n")
	for _, name := range pkg.Scope().Names() {
		switch obj := pkg.Scope().Lookup(name).(type) {
		case *types.Func:
			if !obj.IsGeneric() {
				continue
			}
			fmt.Fprintf(out, "%s\tfunc\t%s\n", name, strings.Join(obj.TypeParams(), ", "))
			for _, inst := range obj.Instances() {
				var targs []string
				for _, t := range inst.Instance().TypeArgs {
					targs = append(targs, typeText(t))
				}
				fmt.Fprintf(out, "%s\tinstance\t%s\t%s\n", name, strings.Join(targs, ", "), typeText(inst.Signature()))
			}
		case *types.TypeName:
			if !obj.IsGeneric() {
				continue
			}
			fmt.Fprintf(out, "%s\ttype\n", name)
			for _, named := range obj.Instances() {
				fmt.Fprintf(out, "%s\tinstance\t%s\t%s\n", name, typeText(named), typeText(named.Underlying()))
				for i := 0; i < named.NumMethods(); i++ {
					m := named.Method(i)
					fmt.Fprintf(out, "%s\tmethod\t%s\t%s\n", name, m.Name(), typeText(m.Signature()))
				}
			}
		}
	}
	// The order in which the variables start is a result of the check: not sorted.
	out.WriteString("initorder\n")
	for _, in := range info.InitOrder {
		var names []string
		for _, v := range in.Lhs {
			names = append(names, v.Name())
		}
		fmt.Fprintf(out, "%s\t%s\t%s\n", at(in.Rhs.Pos()), types.ExprString(in.Rhs), strings.Join(names, " "))
	}
}

// declsGolden is the text that the file name of std/vare/types has as its golden file: what
// "dump check" writes, a line "---", the diagnostics that "varemara dev check" writes
// and its exit code. The first part is made with internal/types, the second by the
// compiler.
func declsGolden(compiler string, env []string, name string) (string, error) {
	stdout, _ := goCheckDump(typesPackage, name)
	out, err := run(env, typesPackage, compiler, "dev", "check", name)
	if err != nil {
		return "", err
	}
	if len(out.stdout) != 0 {
		return "", fmt.Errorf("dev check %s wrote to the standard output: %q", name, out.stdout)
	}
	return fmt.Sprintf("%s---\n%sexit %d\n", stdout, out.stderr, out.exit), nil
}

// TestTypesDecls compares the checking of vare/types (declarations, step 42.5 part B; the
// expressions that they have, step 42.6 part A; statements, part B)
// with the compiler's. Each program of std/vare/types/testdata/decls (written for the checker)
// and of testdata/gotests (the programs of the Go tests of internal/types that the checker
// can check) has a golden file, which
// is what the compiler makes of it (the diagnostics of "varemara dev check", and what
// internal/types found out); the test writes it with -update-decls and otherwise
// checks that it is what the compiler makes now. The tests of Varemara (TestDecls) read the
// same files, and so does this test: "dump check" has to write the golden file
// byte for byte, the diagnostics and the exit code included.
func TestTypesDecls(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	// A program is the name that the commands get (relative to the package) and the golden file.
	type program struct{ name, golden string }
	var programs []program
	for _, dir := range []string{"decls", "gotests", "reduced"} {
		list, err := filepath.Glob(filepath.Join(typesPackage, "testdata", dir, "*.vare"))
		if err != nil || len(list) < 30 {
			t.Fatalf("%d programs under testdata/%s (%v)", len(list), dir, err)
		}
		for _, path := range list {
			programs = append(programs, program{"testdata/" + dir + "/" + filepath.Base(path), strings.TrimSuffix(path, ".vare") + ".want"})
		}
	}
	// The programs of testdata/errors and testdata/check that files.txt lists have their golden
	// files in testdata/errorfiles (a "/" of the name is a "-").
	for _, file := range typesFileList(t) {
		src := "../../../testdata/errors/" + file
		if strings.HasPrefix(file, "check/") {
			src = "../../../testdata/" + file
		}
		golden := filepath.Join(typesPackage, "testdata", "errorfiles", strings.TrimSuffix(strings.ReplaceAll(file, "/", "-"), ".vare")+".want")
		programs = append(programs, program{src, golden})
	}
	for _, p := range programs {
		name, golden := p.name, p.golden
		t.Run(strings.TrimPrefix(name, "../../../testdata/"), func(t *testing.T) {
			want, err := declsGolden(compiler, env, name)
			if err != nil {
				t.Fatal(err)
			}
			if *updateDecls {
				if err := os.WriteFile(golden, []byte(want), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			have, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if string(have) != want {
				t.Errorf("%s is not what the compiler makes now: %s (run with -update-decls)", golden, firstDifference([]byte(want), have))
			}
			out, err := run(env, typesPackage, dump, "check", name)
			if err != nil {
				t.Fatal(err)
			}
			got := fmt.Sprintf("%s---\n%sexit %d\n", out.stdout, out.stderr, out.exit)
			if got != want {
				t.Errorf("dump check: %s", firstDifference([]byte(want), []byte(got)))
			}
		})
	}
}

// TestTypesErrorFiles compares the diagnostics of the checker of Varemara with the
// compiler's for the programs of testdata/errors (and of testdata/check, with the prefix
// "check/") that std/vare/types/testdata/files.txt lists: those that the checker of this step
// can check (step 42.6 part B; the checker stops with "not ported yet" for a program that
// has an import, a method, a generic or an interface with methods, until step 42.7 ports
// what they need). The list never gets shorter, and step 42.8 checks every program
// without it.
func TestTypesErrorFiles(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	files := typesFileList(t)
	if len(files) < 30 {
		t.Fatalf("the list has %d programs: it never gets shorter than the 30 of step 42.6 part B", len(files))
	}
	if !slices.IsSorted(files) || len(slices.Compact(slices.Clone(files))) != len(files) {
		t.Errorf("the list is not sorted and without repeats")
	}
	forEach(t, files, func(file string) string {
		path := "testdata/errors/" + file
		if strings.HasPrefix(file, "check/") {
			path = "testdata/" + file
		}
		want, err := run(env, repoRoot, compiler, "dev", "check", path)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "check", path)
		if err != nil {
			return err.Error()
		}
		if got.exit != want.exit || !bytes.Equal(got.stderr, want.stderr) {
			return fmt.Sprintf("the diagnostics differ (exit codes %d and %d): %s", want.exit, got.exit, firstDifference(want.stderr, got.stderr))
		}
		text, ok := goCheckDump(repoRoot, path)
		if !ok && len(got.stdout) != 0 {
			return fmt.Sprintf("dump check wrote %q for a file with a mistake of syntax", got.stdout)
		}
		if ok && string(got.stdout) != text {
			return "dump check: " + firstDifference([]byte(text), got.stdout)
		}
		return ""
	})
}

// typesFileList reads std/vare/types/testdata/files.txt: the programs of testdata/errors (and
// of testdata/check, with the prefix "check/") that the checker of Varemara checks.
func typesFileList(t *testing.T) []string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(typesPackage, "testdata", "files.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, line := range strings.Split(string(text), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			files = append(files, line)
		}
	}
	return files
}
