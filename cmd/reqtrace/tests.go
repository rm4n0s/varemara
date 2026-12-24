package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
)

// The kinds of a test that names rules (SPEC §22.2, step 27.4).
const (
	kindRun    = "run"    // a program of testdata/run
	kindVtest  = "vtest"  // a test function of a package of testdata/vtest
	kindStd    = "std"    // a test function of a package of std
	kindTools  = "tools"  // a test function of a package of tools
	kindErrors = "errors" // a program of testdata/errors
	kindGo     = "go"     // a test function of Go
)

// A unit is one test that names the rules that it covers, and the way to
// find what it did in the output of go test -json.
type unit struct {
	name    string   // how the report names it: testdata/run/1.1-hello, std/strings.TestIndex, internal/types.TestCheck
	kind    string   // one of the kinds above
	file    string   // where its comment stands, from the root
	line    int      // the line of the comment
	rules   []string // what it names, and for a test of std the VL- rule of its package
	pkg     string   // the Go package whose test ran it
	test    string   // the Go test, or the prefix of its subtests of variants ("TestRun/programs/x/")
	backend string   // for a Go test and for the others of the front end: front, native, c, or the native backend for a processor (nativeOn)
	native  bool     // a program of testdata/run or testdata/vtest that is built natively too
	front   bool     // a test of testdata/vtest (of varemara test), of a package of std/vare (the front end of the tools) or of internal/asm (the assembler of both backends): it counts for the front end too
}

// coversRe is a comment that names rules, and coversForRe one of a Go test that
// names rules and the backend that it covers them for: a test of a package that
// belongs to no backend, such as internal/e2e, can say so (// covers c: VR-2076).
var (
	coversRe    = regexp.MustCompile(`^\s*//\s*covers:(.*)$`)
	coversForRe = regexp.MustCompile(`^\s*//\s*covers (front|native|native-arm64|c):(.*)$`)
)

// coveredIDRe is one identifier in a comment covers:.
var coveredIDRe = regexp.MustCompile(`^V[RL]-[0-9]{4}$`)

// e2ePackage is the Go package whose tests run the programs and the
// packages of tests in Varemara, and typesPackage the one of testdata/errors.
const (
	e2ePackage   = "internal/e2e"
	typesPackage = "internal/types"
)

// findTests finds every test under root that names rules. A rule that is
// not in the list, and a word of a comment covers: that is no identifier,
// are errors.
func findTests(root string, known map[string]bool, library map[string]string) ([]unit, error) {
	var units []unit
	add := func(u unit, rules []string, line int) error {
		for _, id := range rules {
			if !coveredIDRe.MatchString(id) {
				return errors.New(tagBadCovers, "a comment covers: has a word that is no identifier of a rule", "file", u.file, "line", line, "word", id)
			}
			if !known[id] {
				return errors.New(tagUnknownRule, "a test names a rule that is not in the list", "file", u.file, "line", line, "id", id)
			}
		}
		u.rules = append(u.rules, rules...)
		u.line = line
		if len(u.rules) > 0 {
			units = append(units, u)
		}
		return nil
	}

	// The programs of testdata/run: the first comment of main.vare.
	runs, err := subdirs(filepath.Join(root, "testdata", "run"))
	if err != nil {
		return nil, err
	}
	for _, name := range runs {
		file := path.Join("testdata", "run", name, "main.vare")
		rules, line, err := firstComment(root, file)
		if err != nil {
			return nil, err
		}
		_, skip := os.Stat(filepath.Join(root, "testdata", "run", name, "skip-native"))
		u := unit{name: "testdata/run/" + name, kind: kindRun, file: file, pkg: e2ePackage, test: "TestRun/programs/" + name + "/", native: skip != nil}
		if err := add(u, rules, line); err != nil {
			return nil, err
		}
	}

	// The programs of testdata/errors: the first comment of the file, or of
	// the first file by name of a directory.
	entries, err := readDir(filepath.Join(root, "testdata", "errors"))
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		file := path.Join("testdata", "errors", e.Name())
		if e.IsDir() {
			first, err := firstVare(filepath.Join(root, "testdata", "errors", e.Name()))
			if err != nil {
				return nil, err
			}
			if first == "" {
				continue
			}
			file = path.Join(file, first)
		} else if !strings.HasSuffix(e.Name(), ".vare") {
			continue
		}
		rules, line, err := firstComment(root, file)
		if err != nil {
			return nil, err
		}
		u := unit{name: "testdata/errors/" + e.Name(), kind: kindErrors, file: file, pkg: typesPackage, test: "TestErrorFiles/errors/" + e.Name(), backend: needFront}
		if err := add(u, rules, line); err != nil {
			return nil, err
		}
	}

	// The test functions of the packages of testdata/vtest, std and tools.
	vtests, err := subdirs(filepath.Join(root, "testdata", "vtest"))
	if err != nil {
		return nil, err
	}
	for _, name := range vtests {
		_, skip := os.Stat(filepath.Join(root, "testdata", "vtest", name, "skip-native"))
		// A package of testdata/vtest tests the command varemara test, a tool, too.
		base := unit{kind: kindVtest, pkg: e2ePackage, test: "TestVaremaraTests/packages/" + name + "/", native: skip != nil, front: true}
		if err := testFunctions(root, path.Join("testdata", "vtest", name), "testdata/vtest/"+name, base, add); err != nil {
			return nil, err
		}
	}
	for _, tree := range []string{"std", "tools"} {
		dirs, err := packageDirs(filepath.Join(root, tree))
		if err != nil {
			return nil, err
		}
		for _, rel := range dirs {
			name := tree + "/" + rel
			base := unit{kind: tree, pkg: e2ePackage, test: "TestVaremaraTests/packages/" + name + "/"}
			if tree == "tools" {
				base.backend = needFront
			} else {
				_, skip := os.Stat(filepath.Join(root, tree, filepath.FromSlash(rel), "skip-native"))
				base.native = skip != nil
				base.front = strings.HasPrefix(rel, "vare/")
			}
			if err := testFunctions(root, path.Join(tree, rel), name, base, add); err != nil {
				return nil, err
			}
			// The tests of a package of the library cover its rule VL-.
			if id, ok := library[rel]; tree == "std" && ok {
				u := base
				u.name = name
				u.file = path.Join(tree, rel)
				if err := add(u, []string{id}, 0); err != nil {
					return nil, err
				}
			}
		}
	}

	// The test functions of Go.
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch {
			case rel == ".":
				return nil
			case d.Name() == "testdata" || d.Name() == "reference" || d.Name() == "third_party" || d.Name() == "node_modules" || strings.HasPrefix(d.Name(), "."):
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		dir := path.Dir(rel)
		asm := dir == "internal/asm" || strings.HasPrefix(dir, "internal/asm/")
		base := unit{kind: kindGo, pkg: dir, backend: goBackend(dir), front: asm}
		return goTestFunctions(root, rel, base, add)
	})
	if err != nil {
		return nil, errors.NewErr(tagTestsReadFailed, err).SetMetadata("root", root)
	}
	return units, nil
}

// goBackend says which backend the Go tests of a package count for.
func goBackend(dir string) string {
	for _, p := range processors {
		if dir == "internal/native/"+p {
			return nativeOn(p)
		}
	}
	for _, p := range []string{"internal/native", "internal/asm", "internal/obj"} {
		if dir == p || strings.HasPrefix(dir, p+"/") {
			return needNative
		}
	}
	if dir == "internal/cgen" || strings.HasPrefix(dir, "internal/cgen/") {
		return needC
	}
	return needFront
}

// testFunctions adds a unit for each function Test... of the _test.vare
// files of a directory whose comment names rules.
func testFunctions(root, dir, name string, base unit, add func(unit, []string, int) error) error {
	entries, err := readDir(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.vare") {
			continue
		}
		file := path.Join(dir, e.Name())
		funcs, err := commentedTests(root, file)
		if err != nil {
			return err
		}
		for _, f := range funcs {
			if f.backend != "" {
				return errors.New(tagBackendOfVare, "only a test of Go names a backend with its rules: one in Varemara runs with every backend", "file", file, "line", f.line)
			}
			u := base
			u.name = name + "." + f.name
			u.file = file
			if err := add(u, f.rules, f.line); err != nil {
				return err
			}
		}
	}
	return nil
}

// goTestFunctions adds a unit for each function Test... of a Go test file
// whose comment names rules.
func goTestFunctions(root, file string, base unit, add func(unit, []string, int) error) error {
	funcs, err := commentedTests(root, file)
	if err != nil {
		return err
	}
	for _, f := range funcs {
		u := base
		u.name = path.Dir(file) + "." + f.name
		u.file = file
		u.test = f.name
		if f.backend != "" {
			u.backend, u.front = f.backend, false
		}
		if err := add(u, f.rules, f.line); err != nil {
			return err
		}
	}
	return nil
}

// A commented test is a function Test... with the rules that the comment
// above it names: those of the lines without a backend (backend is ""), or those of
// the lines with one.
type commentedTest struct {
	name    string
	backend string
	rules   []string
	line    int
}

// testFuncRe is the line that declares a test function.
var testFuncRe = regexp.MustCompile(`^func (Test[A-Za-z0-9_]*)\(`)

// commentedTests reads the comments above the functions Test... of a file.
func commentedTests(root, file string) ([]commentedTest, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil, errors.NewErr(tagTestsReadFailed, err).SetMetadata("file", file)
	}
	lines := strings.Split(string(data), "\n")
	var out []commentedTest
	for i, l := range lines {
		m := testFuncRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		tests := map[string]*commentedTest{}
		for _, backend := range append([]string{""}, backends...) {
			tests[backend] = &commentedTest{name: m[1], backend: backend}
		}
		for j := i - 1; j >= 0 && strings.HasPrefix(strings.TrimSpace(lines[j]), "//"); j-- {
			backend, ids := "", ""
			if c := coversRe.FindStringSubmatch(lines[j]); c != nil {
				ids = c[1]
			} else if c := coversForRe.FindStringSubmatch(lines[j]); c != nil {
				backend, ids = c[1], c[2]
			} else {
				continue
			}
			t := tests[backend]
			t.rules = append(strings.Fields(ids), t.rules...)
			t.line = j + 1
		}
		for _, backend := range append([]string{""}, backends...) {
			if t := tests[backend]; len(t.rules) > 0 {
				out = append(out, *t)
			}
		}
	}
	return out, nil
}

// firstComment returns the rules that the first comment of a file names:
// the lines of // at its head, which may stand above its package clause,
// under it, or both, up to the first line that is neither a comment, nor
// empty, nor the package clause.
func firstComment(root, file string) ([]string, int, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil, 0, errors.NewErr(tagTestsReadFailed, err).SetMetadata("file", file)
	}
	var rules []string
	line := 0
	for i, l := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(l, "package ") {
			continue
		}
		if !strings.HasPrefix(t, "//") {
			break
		}
		if c := coversRe.FindStringSubmatch(l); c != nil {
			rules = append(rules, strings.Fields(c[1])...)
			if line == 0 {
				line = i + 1
			}
		}
	}
	return rules, line, nil
}

// subdirs returns the names of the directories in dir, sorted; a directory
// that is not there has none.
func subdirs(dir string) ([]string, error) {
	entries, err := readDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// readDir reads a directory, sorted by name; one that is not there is empty.
func readDir(dir string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewErr(tagTestsReadFailed, err).SetMetadata("dir", dir)
	}
	return entries, nil
}

// firstVare is the first .vare file of a directory by name, or, when it
// has none, the first one below it in the order of a walk (a program that is
// a module of several packages), as a path from dir with slashes; or "".
func firstVare(dir string) (string, error) {
	entries, err := readDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".vare") {
			return e.Name(), nil
		}
	}
	first := ""
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if first == "" && !d.IsDir() && strings.HasSuffix(d.Name(), ".vare") {
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			first = filepath.ToSlash(rel)
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", errors.NewErr(tagTestsWalkFailed, err).SetMetadata("dir", dir)
	}
	return first, nil
}

// packageDirs returns the directories below a tree that have a test file of
// Varemara, relative to it with slashes, sorted, without testdata and the
// directories whose name starts with a dot or an underscore.
func packageDirs(tree string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(tree, func(p string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) && p == tree {
			return filepath.SkipDir
		}
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != tree && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.vare") {
			rel, err := filepath.Rel(tree, filepath.Dir(p))
			if err != nil {
				return err
			}
			dirs = append(dirs, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, errors.NewErr(tagTestsReadFailed, err).SetMetadata("dir", tree)
	}
	slices.Sort(dirs)
	return slices.Compact(dirs), nil
}

const (
	tagUnknownRule     = "UnknownRule"
	tagBackendOfVare   = "BackendOfVare"
	tagBadCovers       = "BadCovers"
	tagTestsReadFailed = "TestsReadFailed"
	tagTestsWalkFailed = "TestsWalkFailed"
)
