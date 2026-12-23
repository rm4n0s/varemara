package e2e

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// wasmSkipFile names the packages of the library that are not tested as a module of
// WebAssembly, and the tests of the others that are not, each on a line with the
// reason: "thread: ..." for a package, "time TestTimer TestTicker: ..." for tests of
// one.
const wasmSkipFile = "testdata/wasm-skip.txt"

// windowsSkipFile is the same for the tests under Wine.
const windowsSkipFile = "testdata/windows-skip.txt"

// A packageSkip is what wasmSkipFile or windowsSkipFile says of a package: tests are the
// names of the tests that are left out, and none for the whole package; reasons has one for
// each line.
type packageSkip struct {
	tests   []string
	reasons []string
}

// wasmSkips reads wasmSkipFile. The key is the import path of the package.
func wasmSkips(t testing.TB) map[string]packageSkip {
	t.Helper()
	return readSkips(t, wasmSkipFile)
}

// readSkips reads wasmSkipFile or windowsSkipFile.
func readSkips(t testing.TB, name string) map[string]packageSkip {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	skips := map[string]packageSkip{}
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		what, why, ok := strings.Cut(line, ": ")
		words := strings.Fields(what)
		if !ok || len(words) == 0 || strings.TrimSpace(why) == "" {
			t.Fatalf("%s:%d: a line is a package, or a package and tests, a colon and the reason", name, i+1)
		}
		known, twice := skips[words[0]]
		if twice && (len(known.tests) == 0 || len(words) == 1) {
			t.Fatalf("%s:%d: the package %s is there already", name, i+1, words[0])
		}
		skips[words[0]] = packageSkip{append(known.tests, words[1:]...), append(known.reasons, strings.TrimSpace(why))}
	}
	return skips
}

// wasmTests returns the variants for the tests of the package with the name given,
// "std/bytes", as a module: none for a package that is no part of the library, and for
// one that the skips name. The C is optimized: some tests need much time without that,
// and clang calls functions for a module then that it does not call otherwise. The ledger
// is that of the other variants: a tag can be one that a word of 32 bits never makes.
func wasmTests(name string, skips map[string]packageSkip, wasm []testutil.Variant) []testutil.Variant {
	path, library := strings.CutPrefix(name, "std/")
	skip, listed := skips[path]
	if !library || listed && len(skip.tests) == 0 {
		return nil
	}
	var list []testutil.Variant
	for _, v := range wasm {
		v.Flags = append(slices.Clone(v.Flags), "-release", "-no-ledger")
		if len(skip.tests) > 0 {
			v.Flags = append(v.Flags, "-skip", strings.Join(skip.tests, ","))
		}
		list = append(list, v)
	}
	return list
}

// hasTest reports whether the package in dir has the test with the name, or with "Test"
// any.
func hasTest(t *testing.T, dir, name string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*_test.vare"))
	if err != nil {
		t.Fatal(err)
	}
	pattern := `(?m)^func ` + regexp.QuoteMeta(name) + `\(`
	if name == "Test" {
		pattern = `(?m)^func Test`
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if regexp.MustCompile(pattern).Match(data) {
			return true
		}
	}
	return false
}

// TestSkips: every line of wasmSkipFile and of windowsSkipFile names a package of the
// library that has tests, and tests that it has.
func TestSkips(t *testing.T) {
	for _, file := range []string{wasmSkipFile, windowsSkipFile} {
		for path, skip := range readSkips(t, file) {
			dir := filepath.Join(stdDir, filepath.FromSlash(path))
			if !hasTest(t, dir, "Test") {
				t.Errorf("%s names %s, which has no tests", file, path)
				continue
			}
			for _, name := range skip.tests {
				if !hasTest(t, dir, name) {
					t.Errorf("%s names %s of %s, which is no test", file, name, path)
				}
			}
		}
	}
}

// TestSkipWasmFiles: a file skip-wasm has one line, which says why the program is not
// for WebAssembly, or which of its tests are not; those are there.
func TestSkipWasmFiles(t *testing.T) {
	seen := 0
	for _, root := range []string{runDir, vtestDir, examplesDir} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.Name() != "skip-wasm" {
				return err
			}
			seen++
			data, err := os.ReadFile(path)
			if text := strings.TrimSuffix(string(data), "\n"); strings.TrimSpace(text) == "" || strings.Contains(text, "\n") {
				t.Errorf("%s is no line with a reason: %q", path, data)
			}
			if names, _, ok := strings.Cut(string(data), ": "); ok && strings.HasPrefix(names, "Test") {
				for _, name := range strings.Fields(names) {
					if !hasTest(t, filepath.Dir(path), name) {
						t.Errorf("%s names %s, which is no test", path, name)
					}
				}
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if seen == 0 {
		t.Error("no file skip-wasm was found")
	}
}

// readmeFile has the table of the packages of the library, whose columns TestSkipColumns
// keeps.
const readmeFile = "../../std/README.md"

// skipCell is what the column of a system says of the package.
func skipCell(path string, skips map[string]packageSkip) string {
	skip, listed := skips[path]
	switch {
	case !listed:
		return "yes"
	case len(skip.tests) == 0:
		return "no: " + strings.Join(skip.reasons, "; ")
	case len(skip.tests) == 1:
		return "yes, but one test: " + skip.reasons[0]
	}
	return "yes, but " + strconv.Itoa(len(skip.tests)) + " tests: " + strings.Join(skip.reasons, "; ")
}

// TestSkipColumns: the columns WebAssembly and Windows of the table of the packages say
// what wasmSkipFile and windowsSkipFile say. With -update the test writes them.
func TestSkipColumns(t *testing.T) {
	data, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	for column, file := range map[string]string{"WebAssembly": wasmSkipFile, "Windows": windowsSkipFile} {
		skips := readSkips(t, file)
		at, rows := 0, 0 // the column in the table that the line is in, 0 for none
		for i, line := range lines {
			cells := strings.Split(line, "|") // the first one stands in front of the first bar
			switch {
			case !strings.HasPrefix(line, "|"):
				at = 0
				continue
			case strings.HasPrefix(line, "| Package | Tier |"):
				if at = slices.Index(cells, " "+column+" "); at < 0 {
					t.Fatalf("%s:%d: the table has no column %s", readmeFile, i+1, column)
				}
				continue
			case at == 0 || strings.HasPrefix(line, "|-"):
				continue
			}
			rows++
			want := " " + skipCell(strings.Trim(cells[1], " `"), skips) + " "
			if cells[at] == want {
				continue
			}
			if !*update {
				t.Errorf("%s:%d: the column %s has %q, want %q (go test ./internal/e2e -run TestSkipColumns -update)", readmeFile, i+1, column, cells[at], want)
			}
			cells[at] = want
			lines[i] = strings.Join(cells, "|")
		}
		if rows == 0 {
			t.Fatalf("%s has no table of the packages", readmeFile)
		}
	}
	if text := strings.Join(lines, "\n"); *update && text != string(data) {
		if err := os.WriteFile(readmeFile, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
