package testutil

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara"
)

// hostName finds where a source of the compiler asks which machine it runs on.
var hostName = regexp.MustCompile(`\bruntime\.(GOOS|GOARCH)\b`)

// onLinux returns the source of a Go file of the compiler, with the machine that
// it runs on, runtime.GOOS and runtime.GOARCH, replaced by linux and amd64, and
// whether it asks for them at all. The import stays in use.
func onLinux(source string) (string, bool) {
	changed := hostName.ReplaceAllStringFunc(source, func(name string) string {
		// Keep following statements at their original coverage positions.
		value := strconv.Quote("amd64")
		if name == "runtime.GOOS" {
			value = strconv.Quote("linux")
		}
		return value + strings.Repeat(" ", len(name)-len(value))
	})
	if changed == source {
		return source, false
	}
	return changed + "\nvar _ = runtime.Version\n", true
}

// linuxHost are the packages of the compiler that ask which machine it runs on
// to choose the target of a program, below the root of the module.
var linuxHost = []string{"cmd/varemara", "internal/build"}

// linuxSources visits the source files with a host substitution. The
// overlay and the instrumented build must compile the same replacements.
func linuxSources(root string, write func(string, []byte) error) error {
	for _, pkg := range linuxHost {
		err := filepath.WalkDir(filepath.Join(root, pkg), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
				return err
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text, asks := onLinux(string(source))
			if !asks {
				return nil
			}
			// What a comment of the file says of runtime.GOOS is no matter.
			if _, err := parser.ParseFile(token.NewFileSet(), path, text, 0); err != nil {
				return err
			}
			return write(path, []byte(text))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// linuxOverlay writes the sources of the compiler in the module at root that
// onLinux changes into the directory dir, and beside them the file that
// "go build -overlay" reads, whose path it returns.
func linuxOverlay(root, dir string) (string, error) {
	replace := map[string]string{}
	err := linuxSources(root, func(path string, text []byte) error {
		copied := filepath.Join(dir, strconv.Itoa(len(replace))+".go")
		replace[path] = copied
		return os.WriteFile(copied, text, 0o644)
	})
	if err != nil {
		return "", err
	}
	list, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	overlay := filepath.Join(dir, "overlay.json")
	return overlay, os.WriteFile(overlay, list, 0o644)
}

// linuxCoverageModule gives the cover tool real files for the two packages
// that choose the target. With Go 1.27.3, go build -cover -overlay covers
// the original sources instead of the replacements. Keep the module path
// and package names so covdata combines the counters with the host build.
func linuxCoverageModule(t testing.TB, root string) string {
	t.Helper()
	dir := t.TempDir()
	link := func(name string) {
		if err := os.Symlink(filepath.Join(root, name), filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum", "licenses.go", "check", "misc", "std", "tools"} {
		link(name)
	}
	// go:embed needs regular files for the distribution notices.
	if err := os.CopyFS(dir, varemara.Notices); err != nil {
		t.Fatal(err)
	}
	for _, parent := range []string{"cmd", "internal"} {
		if err := os.MkdirAll(filepath.Join(dir, parent), 0o755); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(filepath.Join(root, parent))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := filepath.Join(parent, entry.Name())
			if entry.IsDir() && !slices.Contains(linuxHost, filepath.ToSlash(name)) {
				link(name)
			}
		}
	}
	for _, pkg := range linuxHost {
		if err := os.CopyFS(filepath.Join(dir, pkg), os.DirFS(filepath.Join(root, pkg))); err != nil {
			t.Fatal(err)
		}
	}
	if err := linuxSources(dir, func(path string, text []byte) error {
		return os.WriteFile(path, text, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// BuildLinuxCompiler is BuildCompiler for a compiler that writes programs for
// linux/amd64 on any machine, for the tests that look at such a program and do
// not run it (docs/IMPLEMENTATION.md, step 50.1). On linux/amd64 it is the
// compiler itself. Elsewhere it is the compiler built for this machine from the
// same sources, but that they are told that the machine is linux/amd64: before
// step 34.1 a program is for the machine of the compiler alone, and the
// native backend refuses another. The flag -target can take its place then.
func BuildLinuxCompiler(t testing.TB) string {
	t.Helper()
	if Native() {
		return BuildCompiler(t)
	}
	module, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		t.Fatalf("go list of the module: %v", err)
	}
	root := strings.TrimSpace(string(module))
	if os.Getenv(coverVariable) == "1" {
		return buildCompiler(t, linuxCoverageModule(t, root))
	}
	overlay, err := linuxOverlay(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return buildCompiler(t, "", "-overlay", overlay)
}

// objectCC is a C compiler that compiles and links nothing: what it is asked to
// link is the object file of the native backend, which it copies in the place of
// the program, and what it is asked to compile is a file with an empty line.
const objectCC = `#!/bin/sh
out= last= object=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	case $a in */program.o) object=$a ;; esac
	last=$a
done
[ -n "$out" ] || exit 0
if [ -n "$object" ]; then cp "$object" "$out"; else echo > "$out"; fi
`

// LinuxFlags returns the flags that a compiler of BuildLinuxCompiler writes a
// program natively with. A program that uses C needs a C compiler for Linux to
// be linked: on another machine objectCC takes its place, and the program is the
// object file that the native backend writes for it.
func LinuxFlags(t testing.TB) []string {
	t.Helper()
	if Native() {
		return []string{"-backend", "native"}
	}
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(objectCC), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{"-backend", "native", "-cc", cc}
}

// BuildLinuxProgram builds the program in dir natively for linux/amd64, with the
// compiler of BuildLinuxCompiler, LinuxFlags, the flags given and those of the
// file "flags" of the program. It returns the path of the program, which this
// machine may not be able to run.
func BuildLinuxProgram(t testing.TB, compiler, dir string, flags ...string) string {
	t.Helper()
	return buildOnly(t, compiler, dir, append(LinuxFlags(t), flags...)...)
}
