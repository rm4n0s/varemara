package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Evidence is what the program of a test that writes the evidence of its
// tests is built with (SPEC §28.3, "varemara test -evidence"): the program
// writes into the file descriptor 3 which test ran and how it ended, and
// what each did (std/runtime, evidence_hosted.vare).
type Evidence struct {
	// Limit is the most records of what the tests do that the stream gets;
	// those beyond are counted and left out. 0 is no limit.
	Limit int
	// Build is what the program was built by and for, the line "build" of
	// the stream without its name: the compiler's version, the target and
	// the backend, and the options that change the program.
	Build string
}

// DefaultEvidenceLimit is the limit of the records of a stream when the
// command line gives none.
const DefaultEvidenceLimit = 1 << 20

// evidenceMainMarker is the line of the function main of a test program
// that the call of testing.SetEvidence goes in front of.
const evidenceMainMarker = "func main() {\n"

// withEvidence returns the package main of a test program, content, with the
// call that makes it write the stream of the evidence first in main: its
// limit, and the lines "build" and "source" of its header. The source is
// the SHA-256 of the files of the package under test that are no test files,
// files, each by its name and its bytes, in the order of their names.
func withEvidence(content []byte, ev *Evidence, files []*ast.File, set *source.Set) []byte {
	type named struct {
		name    string
		content []byte
	}
	var list []named
	for _, f := range files {
		file := set.File(f.FileStart)
		if file == nil || strings.HasSuffix(file.Name, TestSuffix) {
			continue
		}
		list = append(list, named{filepath.Base(file.Name), file.Content})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].name < list[j].name })
	var all []byte
	for _, f := range list {
		// The name and the length go first, so that no two lists of files
		// give the same bytes.
		all = fmt.Appendf(all, "%s\x00%d\x00", f.name, len(f.content))
		all = append(all, f.content...)
	}
	sum := sha256.Sum256(all)
	header := "build " + ev.Build + "\nsource " + hex.EncodeToString(sum[:]) + "\n"
	call := fmt.Sprintf("\ttesting.SetEvidence(%d, %q)\n", ev.Limit, header)
	return bytes.Replace(content, []byte(evidenceMainMarker), []byte(evidenceMainMarker+call), 1)
}
