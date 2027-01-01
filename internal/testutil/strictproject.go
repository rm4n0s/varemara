package testutil

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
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
func readStrictUnits(dir, list string, visit func([]CFile, int)) ([]CFile, error) {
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
	expand := func(unit string) []byte {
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
		return []byte(out.String())
	}
	// A name sliced out of a token would keep the entire expanded source
	// alive. Keep one independent copy of each name in the shared index.
	names := make(map[string]string)
	var files []CFile
	for _, unit := range units {
		tokens, err := TokenizeC(unit, expand(unit))
		if err != nil {
			return nil, err
		}
		file := CFile{Name: unit, Tokens: tokens, project: table}
		decls, defined := declarations(file)
		for _, d := range decls {
			name, ok := names[d.name]
			if !ok {
				name = strings.Clone(d.name)
				names[name] = name
			}
			if defined[name] {
				table.defined[name] = true
			} else {
				table.imported[name] = true
			}
			key := name[:min(len(name), significantC)]
			if prior := table.leading[key]; prior == "" || name < prior {
				table.leading[key] = name
			}
		}
		if visit == nil {
			files = append(files, file)
		}
	}
	// Only the index must span the project. Recreate one translation unit
	// at a time from the same sources once all definitions are known.
	if visit != nil {
		for _, unit := range units {
			tokens, err := TokenizeC(unit, expand(unit))
			if err != nil {
				return nil, err
			}
			visit([]CFile{{Name: unit, Tokens: tokens, project: table}}, 0)
		}
	}
	return files, nil
}

// VisitC calls visit for each C translation unit with the files needed
// to check it and its index in that slice. Projects share a declaration
// index and retain only the current expanded unit. Plain files need the
// complete slice because they have no such index.
func VisitC(dir string, visit func([]CFile, int)) error {
	list, err := os.ReadFile(filepath.Join(dir, "support/strict.list"))
	if err == nil {
		_, err = readStrictUnits(dir, string(list), visit)
		return err
	}
	if !os.IsNotExist(err) {
		return errors.NewErr(TagCReadFailed, err).SetMetadata("dir", dir)
	}
	files, err := ReadC(dir)
	if err != nil {
		return err
	}
	for i := range files {
		visit(files, i)
	}
	return nil
}
