package build

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The files of a program are parsed at the same time (SPEC §16.2). The
// loader meets a package when it has the tree of the one that imports it, so
// on its own it would parse one after the other. Before it starts, prefetch
// walks over the packages with the head of each file alone, up to the last
// import, and starts the parsing of every file that it meets. The loader
// then takes the trees.
//
// prefetch decides nothing and reports nothing: a file that it did not meet
// is read and parsed by the loader, and one that it met for nothing is left
// alone. The files get their positions in the order of its walk, which does
// not depend on how the goroutines run, and the mistakes of a file are added
// to those of the program when the loader takes it: the same program gives
// the same output every time.
type prefetcher struct {
	ld    *loader
	files map[fileKey]*parsing
	seen  map[string]bool // the import paths that were met
	free  chan struct{}   // one place for each file that is parsed at the same time
	all   sync.WaitGroup
}

// A fileKey names a file. A module may have a file with the name of one of
// the standard library, so the name alone does not.
type fileKey struct {
	std  bool   // it is a file of the standard library, and name its path there
	name string // the name that the file is read with
}

// A parsing is a file whose tree is ready when done is closed.
type parsing struct {
	done  chan struct{}
	tree  *ast.File
	diags source.Diagnostics
}

// prefetch starts to parse the package at path, with its test files when
// tests is set, the packages of the library given, and what they all import.
// The function that it returns waits for the files that nobody took.
func (ld *loader) prefetch(path string, tests bool, library ...string) (wait func()) {
	p := &prefetcher{ld: ld, files: map[fileKey]*parsing{}, seen: map[string]bool{}, free: make(chan struct{}, runtime.GOMAXPROCS(0))}
	ld.ahead = p
	if names, _, err := ld.sources(path, tests); err == nil {
		ld.stop.at(stopListed)
		p.visit(false, names)
	}
	for _, importPath := range library {
		p.pkg(importPath)
	}
	return p.all.Wait
}

// pkg starts the files of the package with the import path given.
func (p *prefetcher) pkg(importPath string) {
	if p.seen[importPath] || !validImportPath(importPath) || importPath == types.Unsafe.Path() {
		return
	}
	p.seen[importPath] = true
	if dir, ok := p.ld.moduleDir(importPath); ok {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			if names, _, err := p.ld.sources(dir, false); err == nil {
				p.visit(false, names)
			}
		}
		return
	}
	names, _ := p.ld.stdSources(importPath)
	p.visit(true, names)
}

// visit starts the files of one package, and then the packages that they
// import, in the order in which the loader meets them.
func (p *prefetcher) visit(std bool, names []string) {
	var imports []string
	fate, token := false, false
	for _, name := range names {
		key := fileKey{std, name}
		file, err := p.ld.read(key)
		if err != nil || p.files[key] != nil {
			continue // the loader says what is wrong with it
		}
		p.ld.set.Add(file)
		imports = append(imports, parser.ParseImports(file)...)
		// What usesContext looks for, or something that looks like it.
		fate = fate || bytes.Contains(file.Content, []byte("grow ")) || bytes.Contains(file.Content, []byte(".fate"))
		token = token || bytes.Contains(file.Content, []byte("context.cancel"))

		f := &parsing{done: make(chan struct{})}
		p.files[key] = f
		p.all.Go(func() {
			p.free <- struct{}{}
			f.tree = parser.ParseFile(file, &f.diags)
			<-p.free
			close(f.done)
		})
	}
	for _, importPath := range imports {
		p.pkg(importPath)
	}
	if fate {
		p.pkg(types.DestinyPath)
	}
	if token {
		p.pkg(types.CancelPath)
	}
}

// parseFile returns the tree of a file: the one that prefetch made, when
// there is one.
func (ld *loader) parseFile(key fileKey) (*ast.File, error) {
	if ld.ahead != nil {
		if f := ld.ahead.files[key]; f != nil {
			<-f.done
			ld.diags.Append(&f.diags)
			return f.tree, nil
		}
	}
	file, err := ld.read(key)
	if err != nil {
		return nil, err
	}
	return parser.ParseFile(ld.set.Add(file), ld.diags), nil
}

// read reads a file, which is not in the set yet.
func (ld *loader) read(key fileKey) (*source.File, error) {
	if !key.std {
		file, err := source.ReadFile(key.name)
		if err == nil {
			ld.inputs.file(key.name, file.Content)
		}
		return file, err
	}
	content, err := fs.ReadFile(ld.std, key.name)
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", "std/"+key.name)
	}
	if ld.stdDir != "" {
		ld.inputs.file(filepath.Join(ld.stdDir, filepath.FromSlash(key.name)), content)
	} else {
		ld.inputs.stdFile(key.name, content)
	}
	return &source.File{Name: "std/" + key.name, Content: content}, nil
}

// moduleDir returns the directory of the package with the import path given
// when the path is one of the module, as the diagnostics name it.
func (ld *loader) moduleDir(importPath string) (string, bool) {
	rest, ok := strings.CutPrefix(importPath, ld.mod.Path)
	if !ok || rest != "" && rest[0] != '/' {
		return "", false
	}
	return ld.display(filepath.Join(ld.mod.Dir, filepath.FromSlash(strings.TrimPrefix(rest, "/")))), true
}

// stdSources returns the files of a package of the standard library that
// belong to the build, by their paths in the library; none when there is no
// such package. The second list has the assembly files, but for the package
// runtime, whose files are a part of the layer to the system (runtimeObjects).
func (ld *loader) stdSources(importPath string) (names []string, assembly []fileKey) {
	entries, err := fs.ReadDir(ld.std, importPath)
	if err != nil {
		return nil, nil // no such directory: no such package
	}
	if ld.stdDir != "" {
		ld.inputs.dir(filepath.Join(ld.stdDir, filepath.FromSlash(importPath)), entries)
	}
	for _, entry := range entries {
		if !entry.IsDir() && ld.wanted(entry.Name(), false) {
			names = append(names, path.Join(importPath, entry.Name()))
		}
		if !entry.IsDir() && ld.wantedAsm(entry.Name()) && importPath != lower.RuntimePath {
			assembly = append(assembly, fileKey{true, path.Join(importPath, entry.Name())})
		}
	}
	return names, assembly
}

// programLibrary are the packages of the library that every program has.
var programLibrary = []string{lower.RuntimePath}

// testLibrary are the packages of the library that a test program has.
var testLibrary = []string{lower.RuntimePath, TestingPath, FmtPath}
