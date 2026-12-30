// Package variant reads docs/qualification/variants.tsv, the table of the ways in
// which the tests build the programs and the packages in Varemara (SPEC §22.2): the
// name of a variant is the last part of the name of its test, and says with which
// backend and for which target it was built. The harness of the tests (testutil)
// refuses a variant that is not in the table, and cmd/reqtrace works out with it
// what a test covers.
package variant

import (
	"os"
	"runtime"
	"strings"

	"github.com/rm4n0s/errors"
)

// File is the table, from the root of the repository.
const File = "docs/qualification/variants.tsv"

// The backends of a variant.
const (
	Native = "native"
	C      = "c"
)

// A Variant is a row of the table.
type Variant struct {
	Name    string // "gcc-sanitize", as in TestRun/programs/3.4-hello/gcc-sanitize
	Backend string // Native or C
	Target  string // as -target names it: "linux/amd64"
}

// header is the first line of the table.
const header = "variant\tbackend\ttarget"

// Read reads the table in the file. The target "host" identifies a build
// for the machine running the tests and the report. It returns ReadFailed
// if the file is unreadable, BadLine for a malformed row and Twice for a
// duplicate variant name.
func Read(file string) ([]Variant, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, errors.NewErr(TagReadFailed, err).SetMetadata("file", file)
	}
	var list []Variant
	for i, line := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
		if i == 0 && line == header {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) == 3 && f[2] == "host" {
			f[2] = runtime.GOOS + "/" + runtime.GOARCH
		}
		if len(f) != 3 || f[0] == "" || f[1] != Native && f[1] != C || !strings.Contains(f[2], "/") || i == 0 {
			return nil, errors.New(TagBadLine, "a line of the table of the variants is not a name, native or c, and a target", "file", file, "line", i+1)
		}
		if _, twice := Find(list, f[0]); twice {
			return nil, errors.New(TagTwice, "a variant stands twice in the table", "file", file, "line", i+1, "variant", f[0])
		}
		list = append(list, Variant{f[0], f[1], f[2]})
	}
	return list, nil
}

// Find returns the variant with the name.
func Find(list []Variant, name string) (Variant, bool) {
	for _, v := range list {
		if v.Name == name {
			return v, true
		}
	}
	return Variant{}, false
}

const (
	// TagReadFailed is the tag of the error of Read for a file that cannot be read.
	TagReadFailed = "ReadFailed"
	// TagBadLine is the tag of the error of Read for a line that is no row.
	TagBadLine = "BadLine"
	// TagTwice is the tag of the error of Read for a name that has two rows.
	TagTwice = "Twice"
)
