package main

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// environmentReads finds a variable that a source of Go or of Varemara reads: a
// name of Varemara's own in quotes, a call that asks for one by its name, and the
// functions of Go's package os that read some.
var environmentReads = regexp.MustCompile(`"(VAREMARA[A-Z0-9_]*)[="\\]|(?:Getenv|LookupEnv)\("([A-Za-z_]+)"\)|os\.(UserCacheDir|MkdirTemp|TempDir|UserHomeDir)\(|exec\.(LookPath)\(`)

// behind are the variables that a function of Go's library reads.
var behind = map[string][]string{
	"UserCacheDir": {"XDG_CACHE_HOME", "HOME"},
	"UserHomeDir":  {"HOME"},
	"MkdirTemp":    {"TMPDIR"},
	"TempDir":      {"TMPDIR"},
	"LookPath":     {"PATH"},
}

// TestEnvironment holds the list of the variables of the environment in SPEC
// §16.1 to the sources of the compiler, of its tools and of the parts of the
// library that belong to them: each that is read stands there, and each of
// Varemara's own that stands there is read.
// covers: VR-3260
func TestEnvironment(t *testing.T) {
	spec, err := os.ReadFile("../../docs/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	_, list, ok := strings.Cut(string(spec), "\n**The variables of the environment.**")
	if !ok {
		t.Fatal("SPEC §16.1 has no list of the variables of the environment")
	}
	list, _, _ = strings.Cut(list, "\nThe programs that the compiler and the tools start")
	listed := map[string]bool{}
	for _, line := range strings.Split(list, "\n") {
		if cells := strings.Split(line, "|"); len(cells) > 3 {
			for _, name := range regexp.MustCompile("`([A-Z0-9_]+)`").FindAllStringSubmatch(cells[1], -1) {
				listed[name[1]] = true
			}
		}
	}

	read := map[string]string{} // the file that reads it
	for _, root := range []string{".", "../../internal", "../../tools", "../../std/runtime", "../../std/testing", "../../std/vare"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && (d.Name() == "testdata" || d.Name() == "testutil"):
				return fs.SkipDir
			case d.IsDir() || !strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, ".vare"):
				return nil
			case strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_test.vare"):
				return nil
			}
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range environmentReads.FindAllStringSubmatch(string(text), -1) {
				for _, name := range m[1:] {
					for _, name := range append(behind[name], name) {
						if name != "" && behind[name] == nil {
							read[name] = path
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(read) < 10 {
		t.Errorf("only %v were found in the sources", slices.Sorted(maps.Keys(read)))
	}
	for name, path := range read {
		if !listed[name] {
			t.Errorf("%s reads %s, which the list of SPEC §16.1 does not have", path, name)
		}
	}
	for name := range listed {
		if strings.HasPrefix(name, "VAREMARA") && read[name] == "" {
			t.Errorf("the list of SPEC §16.1 has %s, which nothing reads", name)
		}
	}
}
