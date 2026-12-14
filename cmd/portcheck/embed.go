package main

import (
	goast "go/ast"
	"go/build"
	goparser "go/parser"
	gotoken "go/token"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Embedded fields (step 38.4). A type of Go that embeds another has the exported
// methods of it as its own, and a program written for Go's API calls them. The
// command gives such a type the names Type.Method for them, and reads them in the
// port as present when the port's type has the method written out, or has the
// same field embedded (the field that the method comes through, the first one on
// the way), and the type of that field has the method as well.
//
// What the command knows of the types is read from the syntax, as the rest of it
// is: a type of the package, or of another package of Go that the file imports, is
// looked up in the files of that package. The rules of Go for what is promoted are
// the nearest depth wins, two methods of one depth are none, and a method of the
// type itself hides the ones it would get.

// A goType is what the command reads of a type of Go for the embedding.
type goType struct {
	isStruct bool
	isIface  bool            // an interface: the methods of the interfaces in it are its own, at its depth
	embedded []goEmbedded    // the fields of a struct without a name, and the interfaces in an interface
	methods  map[string]bool // the methods that the type has of its own, or lists when it is an interface
}

// A goEmbedded is an embedded field: the name of its type, and the import path of
// the package that has it, "" for the package of the struct itself.
type goEmbedded struct {
	name string
	pkg  string
}

// A goPkg is a package of Go that was read.
type goPkg struct {
	names map[string]name
	types map[string]*goType
}

// A goReader reads the packages of Go under root, once each.
type goReader struct {
	root  string
	tags  []string
	cache map[string]*goPkg
	names map[string]string // the name that the package clause of an import path gives
}

// goImports are the imports of one file of Go.
type goImports struct {
	r     *goReader
	named map[string]string // the name that the file gives a package, and its path
	bare  []string          // the paths of the imports without a name: their name is in the package clause
}

// goPackage returns the exported names of the Go package in dir (under root, the
// directory that holds the packages of Go): of the files that a build for linux
// and amd64 without cgo has, with the build tags given and none of the toolchain
// that runs the command (an experiment that is on by default would choose other
// files), without the tests. A type that embeds another has the exported methods
// of it as names too, with the field that each comes through.
func goPackage(root, dir string, tags []string) (map[string]name, error) {
	r := &goReader{root: root, tags: tags, cache: map[string]*goPkg{}, names: map[string]string{}}
	pkg, err := r.read(dir)
	if err != nil {
		return nil, err
	}
	for typ, t := range pkg.types {
		if !t.isStruct || !exported(typ) {
			continue
		}
		methods, err := r.promoted(pkg, typ)
		if err != nil {
			return nil, err
		}
		for method, via := range methods {
			if n := typ + "." + method; exported(method) {
				if _, declared := pkg.names[n]; !declared {
					pkg.names[n] = name{via: via}
				}
			}
		}
	}
	return pkg.names, nil
}

// read reads the package in dir.
func (r *goReader) read(dir string) (*goPkg, error) {
	if pkg, ok := r.cache[dir]; ok {
		return pkg, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir)
	}
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", false
	ctx.ToolTags, ctx.BuildTags = nil, r.tags
	pkg := &goPkg{names: map[string]name{}, types: map[string]*goType{}}
	fset := gotoken.NewFileSet()
	files := 0
	for _, entry := range entries {
		file := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		if ok, err := ctx.MatchFile(dir, file); err != nil {
			return nil, errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir, "file", file)
		} else if !ok {
			continue
		}
		tree, err := goparser.ParseFile(fset, filepath.Join(dir, file), nil, goparser.SkipObjectResolution)
		if err != nil {
			return nil, errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir, "file", file)
		}
		files++
		if err := pkg.addFile(tree, r); err != nil {
			return nil, err
		}
	}
	if files == 0 {
		return nil, errors.New(tagGoPackageReadFailed, "the directory has no Go file of the package", "dir", dir)
	}
	r.cache[dir] = pkg
	return pkg, nil
}

// addFile adds the exported names of a file, and its types.
func (pkg *goPkg) addFile(tree *goast.File, r *goReader) error {
	imports := &goImports{r: r, named: map[string]string{}}
	for _, imp := range tree.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if imp.Name != nil {
			imports.named[imp.Name.Name] = p
		} else {
			imports.bare = append(imports.bare, p)
		}
	}
	for _, decl := range tree.Decls {
		switch d := decl.(type) {
		case *goast.FuncDecl:
			n := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) == 1 {
				recv := goReceiver(d.Recv.List[0].Type)
				pkg.typ(recv).methods[n] = true
				n = recv + "." + n
			}
			if allExported(n) {
				pkg.names[n] = name{allocates: goAllocates(d.Type)}
			}
		case *goast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *goast.TypeSpec:
					if exported(s.Name.Name) {
						pkg.names[s.Name.Name] = name{}
					}
					if err := pkg.addType(s, imports); err != nil {
						return err
					}
				case *goast.ValueSpec:
					for _, id := range s.Names {
						if exported(id.Name) {
							pkg.names[id.Name] = name{}
						}
					}
				}
			}
		}
	}
	return nil
}

// typ returns the type of that name, which it makes when it is not there yet.
func (pkg *goPkg) typ(n string) *goType {
	t := pkg.types[n]
	if t == nil {
		t = &goType{methods: map[string]bool{}}
		pkg.types[n] = t
	}
	return t
}

// addType reads a type declaration: the fields without a name of a struct, and
// the methods and the embedded interfaces of an interface.
func (pkg *goPkg) addType(s *goast.TypeSpec, imports *goImports) error {
	t := pkg.typ(s.Name.Name)
	switch x := s.Type.(type) {
	case *goast.StructType:
		t.isStruct = true
		for _, f := range x.Fields.List {
			if len(f.Names) == 0 {
				e, ok, err := goEmbeddedField(f.Type, imports)
				if err != nil {
					return err
				}
				if ok {
					t.embedded = append(t.embedded, e)
				}
			}
		}
	case *goast.InterfaceType:
		t.isIface = true
		for _, f := range x.Methods.List {
			if len(f.Names) > 0 {
				t.methods[f.Names[0].Name] = true
				continue
			}
			e, ok, err := goEmbeddedField(f.Type, imports)
			if err != nil {
				return err
			}
			if ok {
				t.embedded = append(t.embedded, e)
			}
		}
	}
	return nil
}

// goEmbeddedField returns the type of an embedded field: T, *T, pkg.T, T[A].
func goEmbeddedField(e goast.Expr, imports *goImports) (goEmbedded, bool, error) {
	for {
		switch x := e.(type) {
		case *goast.StarExpr:
			e = x.X
		case *goast.ParenExpr:
			e = x.X
		case *goast.IndexExpr:
			e = x.X
		case *goast.IndexListExpr:
			e = x.X
		case *goast.Ident:
			return goEmbedded{name: x.Name}, true, nil
		case *goast.SelectorExpr:
			id, ok := x.X.(*goast.Ident)
			if !ok {
				return goEmbedded{}, false, nil
			}
			p, err := imports.resolve(id.Name)
			if err != nil || p == "" {
				return goEmbedded{}, false, err
			}
			return goEmbedded{name: x.Sel.Name, pkg: p}, true, nil
		default:
			return goEmbedded{}, false, nil
		}
	}
}

// resolve returns the import path of the package that the file calls local, or "".
// An import without a name has the name of the package clause of its package, which
// is not always the last element of the path (math/rand/v2 is rand).
func (im *goImports) resolve(local string) (string, error) {
	if p := im.named[local]; p != "" {
		return p, nil
	}
	for _, p := range im.bare {
		n, err := im.r.packageName(p)
		if err != nil {
			return "", err
		}
		if n == local {
			return p, nil
		}
	}
	return "", nil
}

// dirs returns the places that Go's package with an import path can be in.
func (r *goReader) dirs(p string) []string {
	return []string{goPath(r.root, p), filepath.Join(r.root, "vendor", filepath.FromSlash(p))}
}

// packageName returns the name in the package clause of the Go package with an import
// path, read from the first file that a build has. A package that is not under root,
// or the vendored packages, has the last element of its path as a name.
func (r *goReader) packageName(p string) (string, error) {
	if n, ok := r.names[p]; ok {
		return n, nil
	}
	n := path.Base(p)
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", false
	ctx.ToolTags, ctx.BuildTags = nil, r.tags
search:
	for _, dir := range r.dirs(p) {
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir)
		}
		for _, entry := range entries {
			file := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				continue
			}
			if ok, err := ctx.MatchFile(dir, file); err != nil {
				return "", errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir, "file", file)
			} else if !ok {
				continue
			}
			tree, err := goparser.ParseFile(gotoken.NewFileSet(), filepath.Join(dir, file), nil, goparser.PackageClauseOnly)
			if err != nil {
				return "", errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir, "file", file)
			}
			n = tree.Name.Name
			break search
		}
	}
	r.names[p] = n
	return n, nil
}

// importPath returns the package with an import path, or nil when Go has none of that
// path under root or the vendored packages. A package that is there and cannot be read
// is an error.
func (r *goReader) importPath(p string) (*goPkg, error) {
	for _, dir := range r.dirs(p) {
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		return r.read(dir)
	}
	return nil, nil
}

// promoted returns the methods that the struct type typ of pkg has through its
// embedded fields, each with the name of the field it comes through.
func (r *goReader) promoted(pkg *goPkg, typ string) (map[string]string, error) {
	type item struct {
		pkg  *goPkg
		name string
		via  string
	}
	result := map[string]string{}
	blocked := map[string]bool{} // the names that a nearer depth has
	for m := range pkg.types[typ].methods {
		blocked[m] = true
	}
	seen := map[*goType]bool{pkg.types[typ]: true}
	var level []item
	step := func(p *goPkg, t *goType, into *[]item, via func(goEmbedded) string) error {
		for _, e := range t.embedded {
			ep := p
			if e.pkg != "" {
				var err error
				if ep, err = r.importPath(e.pkg); err != nil {
					return err
				}
			}
			if ep != nil {
				*into = append(*into, item{ep, e.name, via(e)})
			}
		}
		return nil
	}
	if err := step(pkg, pkg.types[typ], &level, func(e goEmbedded) string { return e.name }); err != nil {
		return nil, err
	}
	for len(level) > 0 {
		found := map[string][]string{}
		var next []item
		for _, it := range level {
			t := it.pkg.types[it.name]
			if t == nil || seen[t] {
				continue
			}
			seen[t] = true
			// The methods of an interface are its own and those of the interfaces in it, all of
			// one depth; those of a struct are its own, and what it embeds is one depth deeper.
			own := map[string]bool{}
			within := map[*goType]bool{t: true}
			pending := []item{it}
			for len(pending) > 0 {
				cur := pending[0]
				pending = pending[1:]
				ct := cur.pkg.types[cur.name]
				if ct == nil {
					continue
				}
				for m := range ct.methods {
					own[m] = true
				}
				if ct.isIface {
					for _, e := range ct.embedded {
						ep := cur.pkg
						if e.pkg != "" {
							var err error
							if ep, err = r.importPath(e.pkg); err != nil {
								return nil, err
							}
						}
						if ep == nil {
							continue
						}
						if et := ep.types[e.name]; et != nil && !within[et] {
							within[et] = true
							pending = append(pending, item{ep, e.name, it.via})
						}
					}
				}
			}
			for m := range own {
				found[m] = append(found[m], it.via)
			}
			if !t.isIface {
				if err := step(it.pkg, t, &next, func(goEmbedded) string { return it.via }); err != nil {
					return nil, err
				}
			}
		}
		for m, vias := range found {
			if blocked[m] {
				continue
			}
			blocked[m] = true
			if len(vias) == 1 {
				result[m] = vias[0]
			}
		}
		level = next
	}
	return result, nil
}

// A vareType is what the command reads of a type of the package of Varemara for
// the embedding.
type vareType struct {
	embedded []vareEmbedded  // the fields without a name, and the interfaces in an interface
	methods  map[string]bool // the methods of its own, or the ones that an interface lists
}

// A vareEmbedded is an embedded field: the name of its type, and the import path of
// the package that has it, "" for the package of the struct itself. A type of a
// package that the file does not import has the path "?".
type vareEmbedded struct {
	name string
	pkg  string
}

// vareTyp returns the type of that name, which it makes when it is not there yet.
func vareTyp(types map[string]*vareType, n string) *vareType {
	t := types[n]
	if t == nil {
		t = &vareType{methods: map[string]bool{}}
		types[n] = t
	}
	return t
}

// vareImports returns the imports of a file of Varemara: the name that the file
// gives each package, and its path. An import without a name is called by the last
// element of its path, not counting a version (math/rand/v2 is rand).
func vareImports(tree *ast.File) map[string]string {
	imports := map[string]string{}
	for _, imp := range tree.Imports {
		if imp.Path == nil {
			continue
		}
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		local := path.Base(p)
		if isVersion(local) {
			local = path.Base(path.Dir(p))
		}
		if imp.Name != nil {
			local = imp.Name.Name
		}
		imports[local] = p
	}
	return imports
}

// isVersion reports whether an element of an import path is v2, v3 and so on.
func isVersion(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for _, c := range s[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// vareAddType reads a type declaration of the package of Varemara.
func vareAddType(types map[string]*vareType, name string, typ ast.Expr, imports map[string]string) {
	t := vareTyp(types, name)
	switch x := typ.(type) {
	case *ast.StructType:
		if x.Fields == nil {
			return
		}
		for _, f := range x.Fields.List {
			if len(f.Names) == 0 {
				if e, ok := vareEmbeddedField(f.Type, imports); ok {
					t.embedded = append(t.embedded, e)
				}
			}
		}
	case *ast.InterfaceType:
		if x.Methods == nil {
			return
		}
		for _, f := range x.Methods.List {
			if len(f.Names) > 0 {
				t.methods[f.Names[0].Name] = true
			} else if e, ok := vareEmbeddedField(f.Type, imports); ok {
				t.embedded = append(t.embedded, e)
			}
		}
	}
}

// vareEmbeddedField returns the type of an embedded field: T, *T, pkg.T, T[A].
func vareEmbeddedField(e ast.Expr, imports map[string]string) (vareEmbedded, bool) {
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.Ident:
			return vareEmbedded{name: x.Name}, true
		case *ast.SelectorExpr:
			if x.Sel == nil {
				return vareEmbedded{}, false
			}
			p := "?"
			if id, ok := x.X.(*ast.Ident); ok && imports[id.Name] != "" {
				p = imports[id.Name]
			}
			return vareEmbedded{name: x.Sel.Name, pkg: p}, true
		default:
			return vareEmbedded{}, false
		}
	}
}

// A vareReader reads the ports under stdDir that the embedded fields of a port
// name, once each.
type vareReader struct {
	stdDir string
	cache  map[string]map[string]*vareType
}

// vareHasPromoted reports whether the type typ of the port has the method as Go's
// type has it: through its embedded field of the name via, whose type has it. The
// type of a field of another package is looked up in the port of that package
// under stdDir, and has the method only when that port's type does; a package
// that has no port has none.
func (v *vareReader) hasPromoted(types map[string]*vareType, typ, method, via string) (bool, error) {
	t := types[typ]
	if t == nil || via == "" {
		return false, nil
	}
	for _, e := range t.embedded {
		if e.name != via {
			continue
		}
		ok, err := v.provides("", types, e, method, map[string]bool{"." + typ: true})
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// provides reports whether the embedded field e of a type of the package pkg ("" is
// the package of the port) has the method.
func (v *vareReader) provides(pkg string, types map[string]*vareType, e vareEmbedded, method string, seen map[string]bool) (bool, error) {
	if e.pkg != "" {
		pkg = e.pkg
		var err error
		if types, err = v.load(pkg); err != nil {
			return false, err
		}
	}
	key := pkg + "." + e.name
	t := types[e.name]
	if t == nil || seen[key] {
		return false, nil
	}
	seen[key] = true
	if t.methods[method] {
		return true, nil
	}
	for _, inner := range t.embedded {
		ok, err := v.provides(pkg, types, inner, method, seen)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// load returns the types of the port of the package with an import path, or none
// when the library has no such package.
func (v *vareReader) load(p string) (map[string]*vareType, error) {
	if types, ok := v.cache[p]; ok {
		return types, nil
	}
	dir := filepath.Join(v.stdDir, filepath.FromSlash(p))
	var types map[string]*vareType
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		set := source.NewSet()
		var diags source.Diagnostics
		var err error
		if _, _, types, err = varePackage(dir, set, &diags); err != nil {
			return nil, err
		}
		if diags.Len() > 0 {
			return nil, errors.New(tagPackageHasMistakes, "the package of Varemara has syntax errors", "dir", dir)
		}
	}
	v.cache[p] = types
	return types, nil
}
