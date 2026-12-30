package cgen

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// undeclared returns the functions with //vare:extern of a file that are known
// to have a "..." in C and give it a parameter, or that say so, and whose
// //vare:variadic is not the number of the parameters before it.
func undeclared(f *ast.File) []string {
	var wrong []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name, said, extern := "", "", false
		for _, dir := range fn.Directives {
			switch dir.Name {
			case "extern":
				extern, name = true, dir.Args
			case "variadic":
				said = dir.Args
			}
		}
		if name == "" {
			name = fn.Name.Name
		}
		fixed, known := variadic[name]
		params := 0
		for _, p := range fn.Type.Params.List {
			params += max(1, len(p.Names))
		}
		if extern && known && (said != "" || params > fixed) && said != strconv.Itoa(fixed) {
			wrong = append(wrong, name)
		}
	}
	return wrong
}

// TestVariadicDeclared: every declaration of a function of C that is known to
// have a "..." says with //vare:variadic where it begins, in the files of every
// system, also those that a build on this machine does not read (SPEC §14.1).
func TestVariadicDeclared(t *testing.T) {
	parse := func(t *testing.T, set *source.Set, file *source.File) *ast.File {
		t.Helper()
		var diags source.Diagnostics
		tree := parser.ParseFile(set.Add(file), &diags)
		if diags.Len() > 0 {
			t.Fatalf("%s: %d diagnostics", file.Name, diags.Len())
		}
		return tree
	}

	for _, tt := range []struct {
		decl string
		want string
	}{
		{"//vare:extern\nfunc open(path *byte, flags, mode int32) int32", "open"},
		{"//vare:extern open\nfunc copen(path *byte, flags, mode int32) int32", "open"},
		{"//vare:extern open\n//vare:variadic 1\nfunc copen(path *byte, flags, mode int32) int32", "open"},
		{"//vare:variadic 2\n//vare:extern open\nfunc copen(path *byte, flags, mode int32) int32", ""},
		{"//vare:extern open\nfunc copen(path *byte, flags int32) int32", ""},
		{"//vare:extern\nfunc sem_open(name *byte, flags int32, mode, value uint32) unsafe.Pointer", "sem_open"},
		{"//vare:extern\nfunc shm_open(name *byte, flags int32, mode uint32) int32", "shm_open"},
		{"//vare:extern\n//vare:variadic 3\nfunc semctl(id, n, what int32, arg *byte) int32", ""},
		{"//vare:extern syscall\nfunc csyscall3(number int, fd uintptr, buf unsafe.Pointer, n uintptr) int", "syscall"},
		{"//vare:extern syscall\n//vare:variadic 1\nfunc csyscallMask(number int, how int, set, old unsafe.Pointer, size uintptr) int", ""},
		{"//vare:extern\nfunc close(fd, a, b int32) int32", ""},
		{"func open(path *byte, flags, mode int32) int32 { return 0 }", ""},
	} {
		tree := parse(t, source.NewSet(), &source.File{Name: "a.vare", Content: []byte("package p\n\n" + tt.decl + "\n")})
		if got := strings.Join(undeclared(tree), " "); got != tt.want {
			t.Errorf("%q: %q, want %q", tt.decl, got, tt.want)
		}
	}

	files := 0
	for _, root := range []string{"std", "examples", "testdata/run", "testdata/vtest"} {
		err := filepath.WalkDir(filepath.Join("../..", root), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return filepath.SkipDir
			}
			if d.IsDir() || filepath.Ext(path) != ".vare" {
				return nil
			}
			file, err := source.ReadFile(path)
			if err != nil {
				return err
			}
			if !strings.Contains(string(file.Content), "//vare:extern") {
				return nil
			}
			files++
			for _, name := range undeclared(parse(t, source.NewSet(), file)) {
				t.Errorf("%s: %s has a ... in C behind %d parameters, and no //vare:variadic %[3]d", path, name, variadic[name])
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files < 10 {
		t.Errorf("%d files with //vare:extern: the walk misses some", files)
	}
}
