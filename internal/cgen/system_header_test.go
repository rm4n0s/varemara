package cgen

import (
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// systemHeaders are the headers of macOS with the functions that the library
// declares with //vare:extern.
var systemHeaders = []string{
	"errno.h", "fcntl.h", "poll.h", "pthread.h", "sched.h", "setjmp.h", "signal.h", "spawn.h", "stdio.h", "stdlib.h", "string.h", "time.h", "unistd.h",
	"sys/event.h", "sys/ioctl.h", "sys/mman.h", "sys/random.h", "sys/resource.h", "sys/socket.h", "sys/stat.h", "sys/time.h", "sys/utsname.h", "sys/wait.h",
}

// waitsForDarwin are the functions of the layer over a C library that the
// oldest macOS (SPEC P52) does not have. The layer for macOS has others in their
// place (step 50.2, which empties this list). pipe2 is the one to look out for:
// macOS 27 has it, so a program that calls it is linked without a word there,
// and does not start on an older one.
var waitsForDarwin = []string{
	"__errno_location", "accept4", "eventfd", "getdents64", "getrandom", "pipe2", "process_vm_readv", "sigtimedwait", "statx",
}

// otherSystem matches the names of the files that no program for macOS through
// C has.
var otherSystem = regexp.MustCompile(`_(linux|android|freestanding|amd64)(_test)?\.vare$|_test\.vare$`)

// missing matches what clang says of a function that no header declares, and of
// one that is newer than the macOS that the file is built for.
var missing = regexp.MustCompile(`undeclared identifier '(\w+)'|'(\w+)' is only available on macOS`)

// absent returns those of the functions of C that the macOS of the version
// given does not have, in the order of their names, as the headers say it.
func absent(t *testing.T, clang, version string, names []string) []string {
	t.Helper()
	var src strings.Builder
	for _, name := range systemHeaders {
		src.WriteString("#include <" + name + ">\n")
	}
	src.WriteString("void use(void *);\nvoid all(void);\nvoid all(void) {\n")
	for _, name := range names {
		src.WriteString("use((void *)" + name + ");\n")
	}
	src.WriteString("}\n")
	path := filepath.Join(t.TempDir(), "a.c")
	if err := os.WriteFile(path, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(clang, "-D_DARWIN_C_SOURCE", "-mmacosx-version-min="+version, "-Wno-everything", "-Wunguarded-availability", "-ferror-limit=0", "-fno-caret-diagnostics", "-fsyntax-only", path)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	found := map[string]bool{}
	for _, m := range missing.FindAllStringSubmatch(string(out), -1) {
		found[m[1]+m[2]] = true // one of the two is ""
	}
	if err != nil && len(found) == 0 {
		t.Fatalf("%v\n%s", err, out)
	}
	return slices.Sorted(maps.Keys(found))
}

// TestSystemFunctions: the oldest macOS that a program runs on has every
// function of C that the library declares for it, but the ones of
// waitsForDarwin. Neither the C compiler nor the linker says it: the C that this
// package writes includes no header, and the linker knows only the macOS that it
// runs on.
func TestSystemFunctions(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the headers that say which macOS has a function are on a Mac")
	}
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang, which reads the headers, is not installed")
	}

	// The test sees both kinds, and nothing in a function that is there.
	if got, want := absent(t, clang, "12.0", []string{"close", "pipe2", "statx"}), []string{"pipe2", "statx"}; !slices.Equal(got, want) {
		t.Errorf("absent from macOS 12: %q, want %q", got, want)
	}

	where := map[string]string{} // by the name in C, a file that declares it
	root := filepath.Join("../..", "std")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || filepath.Ext(path) != ".vare" || otherSystem.MatchString(path) {
			return nil
		}
		file, err := source.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(file.Content), "//vare:extern") {
			return nil
		}
		var diags source.Diagnostics
		tree := parser.ParseFile(source.NewSet().Add(file), &diags)
		if diags.Len() > 0 {
			t.Fatalf("%s: %d diagnostics", path, diags.Len())
		}
		for _, decl := range tree.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			for _, dir := range fn.Directives {
				name := dir.Args
				if name == "" {
					name = fn.Name.Name
				}
				// The compiler writes the functions whose names begin with vr_.
				if dir.Name == "extern" && !strings.HasPrefix(name, "vr_") {
					where[name] = path
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(where) < 50 {
		t.Errorf("%d functions of C in the library: the walk misses some", len(where))
	}
	for _, name := range absent(t, clang, "12.0", slices.Sorted(maps.Keys(where))) {
		if !slices.Contains(waitsForDarwin, name) {
			t.Errorf("%s: macOS 12 has no function %s", where[name], name)
		}
	}
}
