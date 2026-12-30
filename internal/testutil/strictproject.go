package testutil

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/rm4n0s/errors"
)

// A strictIndex shares the cross-file facts of SC-9, SC-11 and SC-12.
// The rules still inspect each source with exactly its own declarations.
type strictIndex struct {
	defined, imported map[string]bool
	leading           map[string]string
}

const tagStrictInventory = "StrictInventory"

// readStrictUnits follows only literal includes in the generated file
// list. Strip a guard only if it matches the path and has no replacement
// text. Every other directive remains visible to SC-8. Never invoke cpp.
func readStrictUnits(dir, list string) ([]CFile, error) {
	sources := map[string]string{}
	var units []string
	root := os.DirFS(dir)
	prev := ""
	for _, name := range strings.Split(strings.TrimSuffix(list, "\n"), "\n") {
		ext := path.Ext(name)
		if !fs.ValidPath(name) || strings.Contains(name, "\\") || name <= prev || ext != ".c" && ext != ".h" {
			return nil, errors.New(tagStrictInventory, "invalid strict C file list", "file", name)
		}
		prev = name
		b, err := fs.ReadFile(root, name)
		if err != nil {
			return nil, errors.NewErr(TagCReadFailed, err).SetMetadata("file", name)
		}
		text := string(b)
		if ext == ".h" {
			sum := sha256.Sum256([]byte(name))
			guard := fmt.Sprintf("VR_HEADER_%X", sum[:8])
			body, first := strings.CutPrefix(text, "#ifndef "+guard+"\n#define "+guard+"\n")
			body, last := strings.CutSuffix(body, "\n#endif\n")
			if !first || !last {
				return nil, errors.New(tagStrictInventory, "incorrect strict C header guard", "file", name)
			}
			text = body
		} else {
			units = append(units, name)
		}
		sources[name] = text
	}
	if len(units) == 0 {
		return nil, errors.New(tagStrictInventory, "empty strict C source list")
	}
	table := &strictIndex{map[string]bool{}, map[string]bool{}, map[string]string{}}
	var files []CFile
	for _, unit := range units {
		var out strings.Builder
		seen := map[string]bool{}
		var emit func(string)
		emit = func(file string) {
			if seen[file] {
				return
			}
			seen[file] = true
			for line := range strings.SplitAfterSeq(sources[file], "\n") {
				target, ok := strings.CutPrefix(line, "#include <")
				target, end := strings.CutSuffix(target, ">\n")
				if _, present := sources[target]; ok && end && present && path.Ext(target) == ".h" {
					emit(target)
				} else {
					out.WriteString(line)
				}
			}
		}
		emit(unit)
		tokens, err := TokenizeC(unit, []byte(out.String()))
		if err != nil {
			return nil, err
		}
		file := CFile{Name: unit, Tokens: tokens, project: table}
		decls, defined := declarations(file)
		for _, d := range decls {
			if defined[d.name] {
				table.defined[d.name] = true
			} else {
				table.imported[d.name] = true
			}
			key := d.name[:min(len(d.name), significantC)]
			if prior := table.leading[key]; prior == "" || d.name < prior {
				table.leading[key] = d.name
			}
		}
		files = append(files, file)
	}
	return files, nil
}
