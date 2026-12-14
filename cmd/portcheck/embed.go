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
}

// goPackage returns the exported names of the Go package in dir (under root, the
// directory that holds the packages of Go): of the files that a build for linux
// and amd64 without cgo has, with the build tags given and none of the toolchain
// that runs the command (an experiment that is on by default would choose other
// files), without the tests. A type that embeds another has the exported methods
// of it as names too, with the field that each comes through.
func goPackage(root, dir string, tags []string) (map[string]name, error) {
	r := &goReader{root: root, tags: tags, cache: map[string]*goPkg{}}
	pkg, err := r.read(dir)
	if err != nil {
		return nil, err
	}
	for typ, t := range pkg.types {
		if !t.isStruct || !exported(typ) {
			continue
		}
		for method, via := range r.promoted(pkg, typ) {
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
		pkg.addFile(tree)
	}
	if files == 0 {
		return nil, errors.New(tagGoPackageReadFailed, "the directory has no Go file of the package", "dir", dir)
	}
	r.cache[dir] = pkg
	return pkg, nil
}

// addFile adds the exported names of a file, and its types.
func (pkg *goPkg) addFile(tree *goast.File) {
	imports := map[string]string{} // the name that the file gives a package, and its path
	for _, imp := range tree.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		local := path.Base(p)
		if imp.Name != nil {
			local = imp.Name.Name
		}
		imports[local] = p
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
					pkg.addType(s, imports)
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
func (pkg *goPkg) addType(s *goast.TypeSpec, imports map[string]string) {
	t := pkg.typ(s.Name.Name)
	switch x := s.Type.(type) {
	case *goast.StructType:
		t.isStruct = true
		for _, f := range x.Fields.List {
			if len(f.Names) == 0 {
				if e, ok := goEmbeddedField(f.Type, imports); ok {
					t.embedded = append(t.embedded, e)
				}
			}
		}
	case *goast.InterfaceType:
		for _, f := range x.Methods.List {
			if len(f.Names) > 0 {
				t.methods[f.Names[0].Name] = true
			} else if e, ok := goEmbeddedField(f.Type, imports); ok {
				t.embedded = append(t.embedded, e)
			}
		}
	}
}

// goEmbeddedField returns the type of an embedded field: T, *T, pkg.T, T[A].
func goEmbeddedField(e goast.Expr, imports map[string]string) (goEmbedded, bool) {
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
			return goEmbedded{name: x.Name}, true
		case *goast.SelectorExpr:
			if id, ok := x.X.(*goast.Ident); ok && imports[id.Name] != "" {
				return goEmbedded{name: x.Sel.Name, pkg: imports[id.Name]}, true
			}
			return goEmbedded{}, false
		default:
			return goEmbedded{}, false
		}
	}
}

// import returns the package with an import path, or nil when Go has none of that
// path under root or the vendored packages, or it cannot be read.
func (r *goReader) importPath(p string) *goPkg {
	for _, dir := range []string{goPath(r.root, p), filepath.Join(r.root, "vendor", filepath.FromSlash(p))} {
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		if pkg, err := r.read(dir); err == nil {
			return pkg
		}
	}
	return nil
}

// promoted returns the methods that the struct type typ of pkg has through its
// embedded fields, each with the name of the field it comes through.
func (r *goReader) promoted(pkg *goPkg, typ string) map[string]string {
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
	step := func(p *goPkg, t *goType, via string, into *[]item, viaOf func(goEmbedded) string) {
		for _, e := range t.embedded {
			ep := p
			if e.pkg != "" {
				ep = r.importPath(e.pkg)
			}
			if ep != nil {
				*into = append(*into, item{ep, e.name, viaOf(e)})
			}
		}
	}
	step(pkg, pkg.types[typ], "", &level, func(e goEmbedded) string { return e.name })
	for len(level) > 0 {
		found := map[string][]string{}
		var next []item
		for _, it := range level {
			t := it.pkg.types[it.name]
			if t == nil || seen[t] {
				continue
			}
			seen[t] = true
			for m := range t.methods {
				found[m] = append(found[m], it.via)
			}
			step(it.pkg, t, it.via, &next, func(goEmbedded) string { return it.via })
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
	return result
}

// A vareType is what the command reads of a type of the package of Varemara for
// the embedding.
type vareType struct {
	embedded []vareEmbedded  // the fields without a name, and the interfaces in an interface
	methods  map[string]bool // the methods of its own, or the ones that an interface lists
}

// A vareEmbedded is an embedded field: the name of its type, and whether the
// type is of another package.
type vareEmbedded struct {
	name    string
	foreign bool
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

// vareAddType reads a type declaration of the package of Varemara.
func vareAddType(types map[string]*vareType, name string, typ ast.Expr) {
	t := vareTyp(types, name)
	switch x := typ.(type) {
	case *ast.StructType:
		if x.Fields == nil {
			return
		}
		for _, f := range x.Fields.List {
			if len(f.Names) == 0 {
				if e, ok := vareEmbeddedField(f.Type); ok {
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
			} else if e, ok := vareEmbeddedField(f.Type); ok {
				t.embedded = append(t.embedded, e)
			}
		}
	}
}

// vareEmbeddedField returns the type of an embedded field: T, *T, pkg.T, T[A].
func vareEmbeddedField(e ast.Expr) (vareEmbedded, bool) {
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
			return vareEmbedded{name: x.Sel.Name, foreign: true}, true
		default:
			return vareEmbedded{}, false
		}
	}
}

// vareHasPromoted reports whether the type typ of the port has the method as Go's
// type has it: through its embedded field of the name via, whose type has it. The
// methods of an embedded type of another package are taken to be there: that
// package is compared with Go's on its own.
func vareHasPromoted(types map[string]*vareType, typ, method, via string) bool {
	t := types[typ]
	if t == nil || via == "" {
		return false
	}
	for _, e := range t.embedded {
		if e.name == via && vareProvides(types, e, method, map[string]bool{typ: true}) {
			return true
		}
	}
	return false
}

// vareProvides reports whether the embedded field e has the method.
func vareProvides(types map[string]*vareType, e vareEmbedded, method string, seen map[string]bool) bool {
	if e.foreign {
		return true
	}
	t := types[e.name]
	if t == nil || seen[e.name] {
		return false
	}
	seen[e.name] = true
	if t.methods[method] {
		return true
	}
	for _, inner := range t.embedded {
		if vareProvides(types, inner, method, seen) {
			return true
		}
	}
	return false
}
