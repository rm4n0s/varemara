package build

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// numberFiles are the files of the runtime that have the numbers and the types
// of a system: consts_<system>.vare, types_<system>_<processor>.vare and so on.
var numberFiles = regexp.MustCompile(`^std/runtime/(consts|types|sysnum)(_[a-z0-9]+)+\.vare$`)

// A declared is a constant or a type that a file declares, at the top or in a
// function.
type declared struct {
	name  string
	value string // of a constant that is a name of another package: runtime.SIGHUP
	pos   source.Pos
}

// declaredIn returns the constants and the types that the file declares.
func declaredIn(tree *ast.File) []declared {
	var list []declared
	ast.Inspect(tree, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.TypeSpec:
			list = append(list, declared{name: n.Name.Name, pos: n.Name.Pos()})
		case *ast.GenDecl:
			if n.Tok != token.Const {
				return true
			}
			for _, spec := range n.Specs {
				spec := spec.(*ast.ValueSpec)
				for i, name := range spec.Names {
					d := declared{name: name.Name, pos: name.Pos()}
					if i < len(spec.Values) {
						if sel, ok := spec.Values[i].(*ast.SelectorExpr); ok {
							if x, ok := sel.X.(*ast.Ident); ok {
								d.value = x.Name + "." + sel.Sel.Name
							}
						}
					}
					list = append(list, d)
				}
			}
		}
		return true
	})
	return list
}

// sysNames looks through the files of a library, by their paths, for the numbers
// and the types of a system outside of its files (SPEC §16.6, §23.2). It returns
// what each file of numbers declares, and a line for each name of them that
// another file declares: one of another package, or one of the runtime without
// a system in its name. A constant of another package may have the name when its
// value is the runtime's: os.SIGHUP is runtime.SIGHUP.
func sysNames(t *testing.T, files map[string]string) (numbers map[string][]string, wrong []string) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	trees := map[string]*ast.File{}
	paths := make([]string, 0, len(files))
	for name := range files {
		paths = append(paths, name)
	}
	slices.Sort(paths)
	numbers = map[string][]string{}
	where := map[string]string{}
	for _, name := range paths {
		trees[name] = parser.ParseFile(set.Add(&source.File{Name: name, Content: []byte(files[name])}), &diags)
		if !numberFiles.MatchString(name) {
			continue
		}
		numbers[name] = []string{}
		for _, d := range declaredIn(trees[name]) {
			numbers[name] = append(numbers[name], d.name)
			where[d.name] = name
		}
	}
	if diags.Len() > 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	for _, name := range paths {
		inRuntime := path.Dir(name) == "std/runtime"
		base := strings.TrimSuffix(strings.TrimSuffix(path.Base(name), ".vare"), "_test")
		// The two systems of WebAssembly share the files of its processor.
		if endings, _ := readEndings(base); inRuntime && (endings[endingSystem] != "" || endings[endingProcessor] == wasmProcessor) {
			continue
		}
		for _, d := range declaredIn(trees[name]) {
			if file := where[d.name]; file != "" && (inRuntime || d.value != "runtime."+d.name) {
				wrong = append(wrong, set.Position(d.pos).String()+": "+d.name+" is declared in "+file)
			}
		}
	}
	return numbers, wrong
}

// TestSysNames reads every file of the library, and demands that the numbers and
// the types of a system are declared in its files of the runtime alone.
// covers: VR-3301 VR-3333
func TestSysNames(t *testing.T) {
	files := map[string]string{}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(filepath.Join(root, "std"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".vare") {
			return nil
		}
		text, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, p)
		files[filepath.ToSlash(name)] = string(text)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	numbers, wrong := sysNames(t, files)
	for _, line := range wrong {
		t.Error(line)
	}
	if len(files) < 500 || len(numbers["std/runtime/consts_linux.vare"]) < 100 {
		t.Errorf("%d files, and %d numbers of Linux: the test does not find them", len(files), len(numbers["std/runtime/consts_linux.vare"]))
	}

	// What a file for one processor has, those for the others have too: the
	// rest of the runtime uses the names on all of them.
	pairs := 0
	for file, names := range numbers {
		for other, others := range numbers {
			of, isAMD64 := strings.CutSuffix(file, "_amd64.vare")
			if !isAMD64 || other != of+"_arm64.vare" && other != of+"_riscv64.vare" {
				continue
			}
			pairs++
			// The numbers of the system calls are in the order of the numbers.
			names, others := slices.Sorted(slices.Values(names)), slices.Sorted(slices.Values(others))
			if !slices.Equal(names, others) {
				t.Errorf("%s declares %q, and %s %q", file, names, other, others)
			}
		}
	}
	if pairs != 8 {
		t.Errorf("%d files of numbers were compared with those for x86-64, want consts, types and sysnum for Linux on two processors and types for Android and Darwin on arm64", pairs)
	}
}

// TestSysNamesFinds gives sysNames files that it has to complain of.
func TestSysNamesFinds(t *testing.T) {
	system := map[string]string{
		"std/runtime/consts_linux.vare":       "package runtime\n\nconst (\n\tEPERM = 1\n\tSIGHUP = 1\n)\n",
		"std/runtime/consts_linux_amd64.vare": "package runtime\n\nconst O_NOFOLLOW = 0x20000\n",
		"std/runtime/types_linux.vare":        "package runtime\n\ntype timespec struct{ sec, nsec int64 }\n",
		"std/runtime/types_linux_amd64.vare":  "package runtime\n\ntype stat struct{ dev uint64 }\n",
		"std/runtime/sysnum_linux_amd64.vare": "package runtime\n\nconst SYS_read = 0\n",
	}
	tests := []struct {
		name, file, text string
		want             string // "" when nothing is wrong
	}{
		{"a constant of another package", "std/os/file.vare", "package os\n\nconst EPERM = 1\n",
			"std/os/file.vare:3:7: EPERM is declared in std/runtime/consts_linux.vare"},
		{"one in a list, in a file for the system", "std/os/file_linux.vare", "package os\n\nconst (\n\ta, O_NOFOLLOW = 1, 2\n)\n",
			"std/os/file_linux.vare:4:5: O_NOFOLLOW is declared in std/runtime/consts_linux_amd64.vare"},
		{"one in a function", "std/net/net.vare", "package net\n\nfunc f() int {\n\tconst EPERM = 1\n\treturn EPERM\n}\n",
			"std/net/net.vare:4:8: EPERM is declared in std/runtime/consts_linux.vare"},
		{"one of a test", "std/net/net_test.vare", "package net\n\nconst SYS_read = 0\n",
			"std/net/net_test.vare:3:7: SYS_read is declared in std/runtime/sysnum_linux_amd64.vare"},
		{"a type", "std/time/time.vare", "package time\n\ntype timespec struct{ sec int }\n",
			"std/time/time.vare:3:6: timespec is declared in std/runtime/types_linux.vare"},
		{"a type of one processor", "std/os/types.vare", "package os\n\ntype stat struct{ dev uint32 }\n",
			"std/os/types.vare:3:6: stat is declared in std/runtime/types_linux_amd64.vare"},
		{"a file of the runtime for every system", "std/runtime/file_hosted.vare", "package runtime\n\nconst EPERM = 1\n",
			"std/runtime/file_hosted.vare:3:7: EPERM is declared in std/runtime/consts_linux.vare"},
		{"a file of a layer", "std/runtime/os_libc.vare", "package runtime\n\ntype timespec struct{ sec int }\n",
			"std/runtime/os_libc.vare:3:6: timespec is declared in std/runtime/types_linux.vare"},
		{"a file of the runtime for the system", "std/runtime/os_sys_linux.vare", "package runtime\n\nconst EPERM = 1\n", ""},
		{"a file of the runtime for every module", "std/runtime/consts_wasm32.vare", "package runtime\n\nconst EPERM = 63\n", ""},
		{"the value of the runtime", "std/os/signals_linux.vare", "package os\n\nimport \"runtime\"\n\nconst SIGHUP int = runtime.SIGHUP\n", ""},
		{"another value of the runtime", "std/os/signals_linux.vare", "package os\n\nimport \"runtime\"\n\nconst SIGHUP int = runtime.EPERM\n",
			"std/os/signals_linux.vare:5:7: SIGHUP is declared in std/runtime/consts_linux.vare"},
		{"a variable and a function", "std/os/file.vare", "package os\n\nvar EPERM int\n\nfunc stat() {}\n", ""},
	}
	for _, tt := range tests {
		files := map[string]string{tt.file: tt.text}
		for name, text := range system {
			files[name] = text
		}
		_, wrong := sysNames(t, files)
		if got := strings.Join(wrong, "\n"); got != tt.want {
			t.Errorf("%s:\n%s\nwant:\n%s", tt.name, got, tt.want)
		}
	}
}
