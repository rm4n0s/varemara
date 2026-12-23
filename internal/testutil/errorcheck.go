// Package testutil holds what the tests of several packages of the
// compiler share.
package testutil

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

// errorMark starts the comment that marks a line of a test program that
// must not compile: // ERROR "text".
const errorMark = "// ERROR \""

// WantedErrors returns, for every marked line of src, the text that a
// diagnostic of the line must contain. The text is taken as it stands
// between the first quote after ERROR and the last quote of the line, so a
// message that has quotes itself is written without escapes.
func WantedErrors(src []byte) map[int]string {
	want := map[int]string{}
	for n, line := range strings.Split(string(src), "\n") {
		i := strings.Index(line, errorMark)
		if i < 0 {
			continue
		}
		text := line[i+len(errorMark):]
		j := strings.LastIndex(text, "\"")
		if j < 0 {
			continue
		}
		want[n+1] = text[:j]
	}
	return want
}

// testedFile names, in a directory of a test program that must not compile,
// the directory below it whose tests are loaded: a module of several
// packages whose mistake is one of "varemara test".
const testedFile = "tested"

// load loads the package at path: as a build does, and a directory with
// test files as "varemara test" does (SPEC §15). A directory with the file
// "tested" stands for the directory that the file names.
func load(path string, set *source.Set, diags *source.Diagnostics) ([]*build.Package, error) {
	dir := path
	switch name, err := os.ReadFile(filepath.Join(path, testedFile)); {
	case err == nil:
		dir = filepath.Join(path, strings.TrimSpace(string(name)))
	case !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR):
		return nil, errors.NewErr(tagTestedUnread, err)
	}
	tests, err := filepath.Glob(filepath.Join(dir, "*"+build.TestSuffix))
	if err != nil {
		return nil, errors.NewErr(tagTestedGlobFailed, err)
	}
	if len(tests) > 0 {
		return (&build.Config{}).LoadTest(dir, set, diags)
	}
	return build.Load(dir, set, diags)
}

const (
	tagTestedUnread     = "TestedUnread"
	tagTestedGlobFailed = "TestedGlobFailed"
	tagModuleUnread     = "ModuleUnread"
	tagFlagsUnread      = "FlagsUnread"
	tagUnknownFlag      = "UnknownFlag"
	tagLibraryUnread    = "LibraryUnread"
)

// isBuilt reports whether the program at path is one whose mistakes a build finds: it
// is a directory with a vare.mod, and that has a line "profile" (SPEC §22.8), or there
// is a file "flags" beside it.
func isBuilt(path string) (bool, error) {
	data, err := os.ReadFile(filepath.Join(path, build.ModFile))
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
		return false, nil
	case err != nil:
		return false, errors.NewErr(tagModuleUnread, err)
	}
	if bytes.Contains(data, []byte("\nprofile ")) {
		return true, nil
	}
	_, err = os.Stat(filepath.Join(path, flagsFile))
	return err == nil, nil // a file that cannot be found is none
}

// checkBuilt returns what a build says of the program in dir: the rules of a profile,
// and what a panic handler does, are checked on the program that it is lowered to, so
// every stage of a build runs up to the backend. The file "flags" of the program may
// be empty, or have the flag "-target freestanding/amd64".
func checkBuilt(dir string) (*source.Set, *source.Diagnostics, error) {
	opts := build.Options{Dir: dir, CheckOnly: true}
	flags, err := os.ReadFile(filepath.Join(dir, flagsFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, errors.NewErr(tagFlagsUnread, err)
	}
	for _, flag := range strings.Fields(string(flags)) {
		switch flag {
		case "-target":
		case build.TargetFreestanding:
			opts.Target = flag
		default:
			return nil, nil, errors.New(tagUnknownFlag, "a program that asks for a profile and must not compile has a flag that the harness does not know", "flag", flag)
		}
	}
	res, err := build.Build(opts)
	if err != nil {
		return nil, nil, err
	}
	return res.Set, res.Diags, nil
}

// Check loads the package at path, a source file or a directory, with
// the packages it imports, and returns the diagnostics sorted, with the
// set of the files. A directory whose vare.mod asks for a profile is looked at as
// a build does (checkBuilt). A directory with test files is loaded as the program of
// its tests. The checker runs only when the parser found no
// mistake, and the C compiler, for a package with //vare:include, only when
// the checker found none.
func Check(t testing.TB, path string) (*source.Set, []source.Diagnostic) {
	t.Helper()
	if asks, err := isBuilt(path); err != nil {
		t.Fatal(err)
	} else if asks {
		set, diags, err := checkBuilt(path)
		if err != nil {
			t.Fatal(err)
		}
		diags.Sort(set)
		return set, diags.List()
	}
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := load(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() == 0 {
		// Declarations of C are compared with their headers (SPEC §14.5).
		for _, p := range pkgs {
			if len(p.Result.Pkg.Includes()) > 0 {
				NeedCC(t)
				if err := build.CheckHeaders("", pkgs, &diags); err != nil {
					t.Fatal(err)
				}
				break
			}
		}
	}
	diags.Sort(set)
	return set, diags.List()
}

// libraryName names, in a directory of a test program that must not compile, the file
// with the diagnostics of the profile that lie in the standard library (SPEC §22.8): a
// file of the library has no marks. A line has the file and a part of the message:
//
//	std:thread/pool_hosted.vare: recursion: thread.Pool.work
//
// A line that starts with # is a comment.
const libraryName = "library"

// libraryLines returns the lines of the file libraryName of the program at path, none
// when it has no such file.
func libraryLines(path string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(path, libraryName))
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
		return nil, nil
	case err != nil:
		return nil, errors.NewErr(tagLibraryUnread, err)
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// compareLibrary compares the diagnostics of the library with the lines that a program
// wants, and returns what differs: a diagnostic that no line names, and a line that
// names none.
func compareLibrary(want []string, got []source.Diagnostic) []string {
	var differ []string
	used := make([]bool, len(want))
	for _, d := range got {
		named := false
		for i, line := range want {
			file, text, ok := strings.Cut(line, ": ")
			if ok && file == d.File && strings.Contains(d.Msg, text) {
				named, used[i] = true, true
			}
		}
		if !named {
			differ = append(differ, "unexpected diagnostic in the library: "+d.File+": "+d.Msg)
		}
	}
	for i, line := range want {
		if !used[i] {
			differ = append(differ, "no diagnostic in the library as the file "+libraryName+" says: "+line)
		}
	}
	return differ
}

// ErrorCheck checks the test program at path against the convention of
// docs/IMPLEMENTATION.md for programs that must not compile: a line that
// ends with the comment // ERROR "text" must have a diagnostic that
// contains the text, and no other line may have a diagnostic. What the profile
// finds in the library is compared with the file "library" of the program. It reports
// every difference, and returns the number of marked lines.
func ErrorCheck(t *testing.T, path string) int {
	t.Helper()
	set, diags := Check(t, path)

	type line struct {
		file string
		n    int
	}
	got := map[line][]string{}
	var library []source.Diagnostic
	for _, d := range diags {
		if strings.HasPrefix(d.File, "std:") {
			library = append(library, d)
			continue
		}
		pos := set.Position(d.Pos)
		l := line{pos.File, pos.Line}
		got[l] = append(got[l], d.Msg)
	}

	inLibrary, err := libraryLines(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range compareLibrary(inLibrary, library) {
		t.Errorf("%s: %s", path, d)
	}

	marks := 0
	var lines []line
	want := map[line]string{}
	for _, f := range set.Files() {
		for n, text := range WantedErrors(f.Content) {
			l := line{f.Name, n}
			want[l] = text
			lines = append(lines, l)
			marks++
		}
	}
	for l := range got {
		if _, marked := want[l]; !marked {
			lines = append(lines, l)
		}
	}
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].file != lines[j].file {
			return lines[i].file < lines[j].file
		}
		return lines[i].n < lines[j].n
	})

	for _, l := range lines {
		text, marked := want[l]
		msgs := got[l]
		where := l.file + ":" + strconv.Itoa(l.n)
		if marked {
			found := false
			for _, msg := range msgs {
				if strings.Contains(msg, text) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: no diagnostic with %s; the line has: %s", where, strconv.Quote(text), strings.Join(msgs, " | "))
			}
		}
		for _, msg := range msgs {
			if !marked || !strings.Contains(msg, text) {
				t.Errorf("%s: unexpected diagnostic: %s", where, msg)
			}
		}
	}
	return marks
}
