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
	if files, err := ld.sources(path, tests); err == nil {
		p.visit(files.source)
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
			if files, err := p.ld.sources(dir, false); err == nil {
				p.visit(files.source)
			}
		}
		return
	}
	p.visit(p.ld.stdSources(importPath).source)
}

// visit starts the files of one package, and then the packages that they
// import, in the order in which the loader meets them.
func (p *prefetcher) visit(files []fileKey) {
	var imports []string
	fate, token := false, false
	for _, key := range files {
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

// read reads a file, which is not in the set yet, or returns what it read of it
// before: the line //vare:build of a file is looked at before the file is
// parsed.
func (ld *loader) read(key fileKey) (*source.File, error) {
	if text := ld.texts[key]; text != nil {
		return &source.File{Name: text.Name, Content: text.Content}, nil
	}
	if !key.std {
		file, err := source.ReadFile(key.name)
		if err != nil {
			return nil, err
		}
		ld.inputs.file(key.name, file.Content)
		ld.keep(key, file)
		return file, nil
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
	file := &source.File{Name: "std/" + key.name, Content: content}
	ld.keep(key, file)
	return file, nil
}

// keep keeps the text of a file for the next time that it is read.
func (ld *loader) keep(key fileKey, file *source.File) {
	if ld.texts == nil {
		ld.texts = map[fileKey]*source.File{}
	}
	ld.texts[key] = &source.File{Name: file.Name, Content: file.Content}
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
// such package. The assembly files of the package runtime are not among them:
// they are a part of the layer to the system (runtimeObjects).
func (ld *loader) stdSources(importPath string) packageFiles {
	entries, err := fs.ReadDir(ld.std, importPath)
	if err != nil {
		return packageFiles{} // no such directory: no such package
	}
	if ld.stdDir != "" {
		ld.inputs.dir(filepath.Join(ld.stdDir, filepath.FromSlash(importPath)), entries)
	}
	files := ld.target.list(entries, false).keys(true, func(name string) string { return path.Join(importPath, name) })
	if importPath == lower.RuntimePath {
		files.assembly = nil
	}
	return ld.belonging(files)
}

// programLibrary are the packages of the library that every program has.
var programLibrary = []string{lower.RuntimePath}

// testLibrary are the packages of the library that a test program has.
var testLibrary = []string{lower.RuntimePath, TestingPath, FmtPath}
