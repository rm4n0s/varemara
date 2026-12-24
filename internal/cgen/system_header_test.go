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

// asInGo are the functions of C that the library calls by their names in C where
// the headers of macOS give another one, since Go calls them so: getgroups says
// which groups the program has, and getgroups$DARWIN_EXTSN those that its user
// has by default.
var asInGo = []string{"getgroups"}

// otherSystem matches the names of the files that no program for macOS through
// C has.
var otherSystem = regexp.MustCompile(`_(linux|android|freestanding|amd64)(_test)?\.vare$|_test\.vare$`)

// missing matches what clang says of a function that no header declares, and of
// one that is newer than the macOS that the file is built for.
var missing = regexp.MustCompile(`undeclared identifier '(\w+)'|'(\w+)' is only available on macOS`)

// pointer matches a pointer to a function in the assembly that clang writes: the
// name of the function in C, and the one that the linker looks for.
var pointer = regexp.MustCompile(`(?m)^_to_(\w+):\s+\.quad\s+"?([^\s"]+)`)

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

// renamed returns those of the functions of C that the linker of macOS knows by
// another name than the one in C, each with that name, for a processor by its
// name for clang. The headers rename them, and say which the system has.
func renamed(t *testing.T, clang, arch string, names []string) map[string]string {
	t.Helper()
	missing := absent(t, clang, "12.0", names)
	var src strings.Builder
	for _, name := range systemHeaders {
		src.WriteString("#include <" + name + ">\n")
	}
	asked := 0
	for _, name := range names {
		if !slices.Contains(missing, name) {
			asked++
			src.WriteString("void *to_" + name + " = (void *)" + name + ";\n")
		}
	}
	path := filepath.Join(t.TempDir(), "a.c")
	if err := os.WriteFile(path, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(clang, "-arch", arch, "-D_DARWIN_C_SOURCE", "-mmacosx-version-min=12.0", "-Wno-everything", "-S", "-o", "-", path).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", arch, err, out)
	}
	found := map[string]string{}
	pointers := pointer.FindAllStringSubmatch(string(out), -1)
	for _, m := range pointers {
		if m[2] != "_"+m[1] {
			found[m[1]] = strings.TrimPrefix(m[2], "_")
		}
	}
	if len(pointers) != asked {
		t.Fatalf("%s: clang wrote %d pointers to functions, want %d\n%s", arch, len(pointers), asked, out)
	}
	return found
}

// functionsOfC returns the functions of C that the files of the library declare
// which skip does not match, each with a file that declares it.
func functionsOfC(t *testing.T, skip func(path string) bool) map[string]string {
	t.Helper()
	where := map[string]string{} // by the name in C, a file that declares it
	root := filepath.Join("../..", "std")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || filepath.Ext(path) != ".vare" || skip(path) {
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
	return where
}

// inHeaders returns the functions of C by the names that a header has for them:
// readdir for readdir$INODE64, which is its name for the linker (SPEC §14.1).
func inHeaders(where map[string]string) map[string]string {
	names := map[string]string{}
	for name, path := range where {
		name, _, _ = strings.Cut(name, "$")
		names[name] = path
	}
	return names
}

// misnamed returns those of the functions of C that the library declares by
// another name than the linker of macOS knows them by, each with that name: the
// headers give a function the name in links, or the one that it has in C.
func misnamed(where, links map[string]string) map[string]string {
	wrong := map[string]string{}
	for name := range where {
		inC, _, _ := strings.Cut(name, "$")
		link := links[inC]
		if link == "" {
			link = inC
		}
		if link != name && !slices.Contains(asInGo, name) {
			wrong[name] = link
		}
	}
	return wrong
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

	where := inHeaders(functionsOfC(t, otherSystem.MatchString))
	for _, name := range absent(t, clang, "12.0", slices.Sorted(maps.Keys(where))) {
		if !slices.Contains(waitsForDarwin, name) {
			t.Errorf("%s: macOS 12 has no function %s", where[name], name)
		}
	}
}

// TestSystemNames: a function of C that the library declares has the name for the
// linker that it has in C, on both processors of a Mac. Some have another one,
// which a header gives them: on an Intel processor fstat is a function of old
// programs, which fills in another struct stat, and the one of today is
// fstat$INODE64, or fstat64. The C that this package writes includes no header, so
// a program would call the old one, and nothing says it.
func TestSystemNames(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the headers that rename the functions of macOS are on a Mac")
	}
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang, which reads the headers, is not installed")
	}
	for _, tt := range []struct {
		arch, other string // for clang; and the end of the names of the files for the other processor
		want        map[string]string
		wrong       map[string]string
	}{
		{"arm64", "_amd64.vare", map[string]string{}, map[string]string{"close$OLD": "close", "fstat$INODE64": "fstat"}},
		{"x86_64", "_arm64.vare", map[string]string{"fstat": "fstat$INODE64"}, map[string]string{"close$OLD": "close", "fstat": "fstat$INODE64"}},
	} {
		t.Run(tt.arch, func(t *testing.T) {
			// The test sees a name of another kind, and none in a function without.
			if got := renamed(t, clang, tt.arch, []string{"close", "fstat", "statx"}); !maps.Equal(got, tt.want) {
				t.Errorf("other names: %q, want %q", got, tt.want)
			}
			where := functionsOfC(t, func(path string) bool {
				if strings.HasSuffix(path, tt.other) {
					return true
				}
				return otherSystem.MatchString(path) && !strings.HasSuffix(path, "_darwin_amd64.vare")
			})
			wrong := misnamed(where, renamed(t, clang, tt.arch, slices.Sorted(maps.Keys(inHeaders(where)))))
			for _, name := range slices.Sorted(maps.Keys(wrong)) {
				t.Errorf("%s: the function %s is %s for the linker", where[name], name, wrong[name])
			}

			// A declaration may have the name for the linker, and no other one.
			of := map[string]string{"close": "", "fstat": "", "fstat$INODE64": "", "close$OLD": "", "getgroups": ""}
			got := misnamed(of, renamed(t, clang, tt.arch, slices.Sorted(maps.Keys(inHeaders(of)))))
			if !maps.Equal(got, tt.wrong) {
				t.Errorf("wrong names: %q, want %q", got, tt.wrong)
			}
		})
	}
}
