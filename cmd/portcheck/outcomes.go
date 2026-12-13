// The check of the outcomes of a package (SPEC §17.5, docs/IMPLEMENTATION.md
// step 26.1):
//
//	go run ./cmd/portcheck -outcomes [-std dir] <import path>
//
// The layer is the functions of the package runtime that are declared in a
// file whose name has "_hosted", "_libc", "_sys" or the name of a system in
// it. The command reads the package without its test files and its PORT.md,
// whose section "## Outcomes" has two tables: the outcomes under the heading
// "### Outcomes" (the function, the outcome, its values) and the functions
// that call the layer and grow nothing under "### Grows nothing" (the
// function, what it calls, why). Only the names in backquotes of the first
// cell of a row, and of the second in the first table, are read. It prints
//
//   - every exported function and method whose body calls a function of the
//     layer, has no grow statement and no row in "Grows nothing";
//   - every outcome that a grow statement of the package grows and the table
//     "Outcomes" lacks;
//   - every row of the table "Outcomes" without its grow statement;
//   - every row of "Grows nothing" whose function has a grow statement.
//
// A function literal is part of the body of the function around it: what it
// calls and what it grows are that function's. What an unexported function
// calls is not asked of the functions that call it. The
// packages that never grow (SPEC §17.5: runtime, mem, sync, sync/atomic,
// destiny, testing and unsafe) are not asked what they call: for one of them
// the command prints its grow statements.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// neverGrow are the packages that the tree of the outcomes stands on.
var neverGrow = []string{"runtime", "mem", "sync", "sync/atomic", "destiny", "testing", "unsafe"}

// layerWords are the parts of a file name, behind a "_", that make a file of
// the package runtime one of the layer to the system.
var layerWords = []string{"hosted", "libc", "sys", "linux", "windows", "darwin", "macos", "ios", "android", "freebsd", "openbsd", "netbsd", "wasip1", "js"}

// A function is one function or method of a package.
type function struct {
	name     string   // "Func" or "Type.Method"
	exported bool     // the last part of the name is exported
	layer    string   // the first function of the layer that its body names, or ""
	outcomes []string // the tags of its grow statements, without doubles
}

// checkOutcomes does the work of "portcheck -outcomes": it returns
// exitFindings when it printed a finding.
func checkOutcomes(stdDir, path string, stdout, stderr io.Writer) (int, error) {
	never := slices.Contains(neverGrow, path)
	layer := map[string]bool{}
	if !never {
		runtimeDir := filepath.Join(stdDir, "runtime")
		files, err := parseDir(runtimeDir, layerFile, stderr)
		if err != nil {
			return exitError, err
		}
		for _, file := range files {
			for _, decl := range file.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok && d.Recv == nil && d.Name != nil && exported(d.Name.Name) {
					layer[d.Name.Name] = true
				}
			}
		}
	}
	dir := filepath.Join(stdDir, filepath.FromSlash(path))
	files, err := parseDir(dir, func(string) bool { return true }, stderr)
	if err != nil {
		return exitError, err
	}
	if len(files) == 0 {
		return exitError, errors.New(tagPackageReadFailed, "the directory has no file of Varemara", "dir", dir)
	}
	port, err := os.ReadFile(filepath.Join(dir, "PORT.md"))
	if err != nil && !os.IsNotExist(err) {
		return exitError, errors.NewErr(tagPortFileReadFailed, err).SetMetadata("dir", dir)
	}
	table, nothing := outcomeTables(string(port))
	out := outcomeFindings(path, functions(files, layer), table, nothing, never)
	if out == "" {
		return exitOK, nil
	}
	if _, err := io.WriteString(stdout, out); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitFindings, nil
}

// layerFile reports whether a file of the package runtime is one of the layer
// to the system, by its name.
func layerFile(file string) bool {
	parts := strings.Split(strings.TrimSuffix(file, ".vare"), "_")
	for _, part := range parts[1:] {
		if slices.Contains(layerWords, part) {
			return true
		}
	}
	return false
}

// parseDir parses the files of dir that are Varemara's, no tests, and that
// take accepts. A file with a syntax error is a diagnostic on stderr and an
// error.
func parseDir(dir string, take func(file string) bool, stderr io.Writer) ([]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.NewErr(tagPackageReadFailed, err).SetMetadata("dir", dir)
	}
	set := source.NewSet()
	var diags source.Diagnostics
	var files []*ast.File
	for _, entry := range entries {
		file := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(file, ".vare") || strings.HasSuffix(file, "_test.vare") || !take(file) {
			continue
		}
		src, err := source.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return nil, err
		}
		set.Add(src)
		if tree := parser.ParseFile(src, &diags); tree != nil {
			files = append(files, tree)
		}
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return nil, err
		}
		return nil, errors.New(tagPackageHasMistakes, "the package of Varemara has syntax errors", "dir", dir)
	}
	return files, nil
}

// functions returns the functions of the files of a package, in their order,
// with what each names of the layer and grows.
func functions(files []*ast.File, layer map[string]bool) []*function {
	var funcs []*function
	for _, file := range files {
		runtimeName := runtimeImport(file)
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Name == nil || d.Body == nil {
				continue
			}
			f := &function{name: d.Name.Name, exported: exported(d.Name.Name)}
			if d.Recv != nil && len(d.Recv.List) == 1 {
				f.name = vareReceiver(d.Recv.List[0].Type) + "." + f.name
			}
			ast.Inspect(d.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.GrowStmt:
					if n.Call != nil && n.Call.Tag != nil && !slices.Contains(f.outcomes, n.Call.Tag.Name) {
						f.outcomes = append(f.outcomes, n.Call.Tag.Name)
					}
				case *ast.SelectorExpr:
					pkg, ok := n.X.(*ast.Ident)
					if ok && f.layer == "" && runtimeName != "" && pkg.Name == runtimeName && n.Sel != nil && layer[n.Sel.Name] {
						f.layer = n.Sel.Name
					}
				}
				return true
			})
			funcs = append(funcs, f)
		}
	}
	return funcs
}

// runtimeImport returns the name that the file has for the package runtime,
// or "".
func runtimeImport(file *ast.File) string {
	for _, spec := range file.Imports {
		if spec.Path == nil {
			continue
		}
		if path, err := strconv.Unquote(spec.Path.Value); err != nil || path != "runtime" {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name
		}
		return "runtime"
	}
	return ""
}

var (
	// backquoted is a name in backquotes in a cell of a table.
	backquoted = regexp.MustCompile("`([^`]+)`")
	// ruler is the row between the head of a table and its rows.
	ruler = regexp.MustCompile(`^\|[-:| ]+\|?$`)
)

// outcomeTables reads the section "## Outcomes" of a PORT.md: the rows of its
// table of outcomes, each as "Func.Tag", and the functions of its table
// "Grows nothing".
func outcomeTables(port string) (table, nothing map[string]bool) {
	table, nothing = map[string]bool{}, map[string]bool{}
	inSection, inNothing, inRows := false, false, false
	for _, line := range strings.Split(port, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "## "):
			inSection, inNothing = line == "## Outcomes", false
		case strings.HasPrefix(line, "### "):
			inNothing = line == "### Grows nothing"
		}
		if !strings.HasPrefix(line, "|") {
			inRows = false
			continue
		}
		if ruler.MatchString(line) {
			inRows = true
			continue
		}
		if !inSection || !inRows {
			continue // the head of a table, or another section
		}
		cells := strings.Split(line[1:], "|")
		for _, f := range backquoted.FindAllStringSubmatch(cells[0], -1) {
			if inNothing {
				nothing[f[1]] = true
				continue
			}
			if len(cells) < 2 {
				continue
			}
			for _, tag := range backquoted.FindAllStringSubmatch(cells[1], -1) {
				table[f[1]+"."+tag[1]] = true
			}
		}
	}
	return table, nothing
}

// outcomeFindings returns what the command prints for the package path: a
// line for each thing that is not in order, the four kinds after each other
// and the lines of a kind sorted.
func outcomeFindings(path string, funcs []*function, table, nothing map[string]bool, never bool) string {
	var calls, unlisted, unmade, both []string
	grown := map[string]bool{}
	for _, f := range funcs {
		for _, tag := range f.outcomes {
			grown[f.name+"."+tag] = true
			switch {
			case never:
				unlisted = append(unlisted, fmt.Sprintf("%s.%s grows %s, and the package %s never grows (SPEC §17.5)", path, f.name, tag, path))
			case !table[f.name+"."+tag]:
				unlisted = append(unlisted, fmt.Sprintf("%s.%s grows %s and has no row for it in the table \"Outcomes\" of PORT.md", path, f.name, tag))
			}
		}
		if len(f.outcomes) > 0 {
			if nothing[f.name] {
				both = append(both, fmt.Sprintf("%s.%s has a grow statement and a row in the table \"Grows nothing\" of PORT.md", path, f.name))
			}
			continue
		}
		if !never && f.exported && f.layer != "" && !nothing[f.name] {
			calls = append(calls, fmt.Sprintf("%s.%s calls runtime.%s and grows nothing", path, f.name, f.layer))
		}
	}
	for row := range table {
		if !grown[row] {
			at := strings.LastIndexByte(row, '.')
			unmade = append(unmade, fmt.Sprintf("%s.%s has the row %s in the table \"Outcomes\" of PORT.md and no grow statement of it", path, row[:at], row[at+1:]))
		}
	}
	var out strings.Builder
	for _, lines := range [][]string{calls, unlisted, unmade, both} {
		sort.Strings(lines)
		// Two files for two systems may declare one function.
		for _, line := range slices.Compact(lines) {
			out.WriteString(line + "\n")
		}
	}
	return out.String()
}
