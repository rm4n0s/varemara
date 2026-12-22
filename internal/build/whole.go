package build

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
	"github.com/rm4n0s/varemara/std"
)

// A package of the library in the safety profile (SPEC §22.8, VR-2027). A program
// reaches a part of the packages that it imports, so what a program says of them is
// said of that part. CheckLibrary looks at a package whole: it makes a program that
// keeps the rules and imports the package, and lowers every function of the package
// into it (lower.Options.Whole).

const (
	wholeDir  = "profilecheck"       // the directory of the program, below the package: it may import what the package may
	wholeUses = "profilecheck_.vare" // the file of the package that names the instances of its generic functions
)

// wholeHosted and wholeFree are the program, for an operating system and without one:
// there it says of the functions that it supplies how much stack they take, as SP-3 asks,
// and any number will do.
const (
	wholeHosted = `package main

import (
	_ %q
	"runtime"
)

//vare:panic
func handler(p *runtime.Panic) {
	for {
	}
}

func main() {
	context.allocator = nil
}
`
	wholeFree = `package main

import (
	_ %q
	"runtime"
)

//vare:panic
func handler(p *runtime.Panic) {
	for {
	}
}

//vare:export start
func start() {
	runtime.SealStart()
}

//vare:extern vr_os_random
//vare:stack 256
func osRandom()

//vare:extern vr_os_thread_start
//vare:stack 256
func osThreadStart()

//vare:extern vr_os_thread_exit
//vare:stack 256
func osThreadExit()

//vare:extern vr_os_yield
//vare:stack 256
func osYield()

//vare:extern vr_os_mutex_lock
//vare:stack 256
func osMutexLock()

//vare:extern vr_os_mutex_unlock
//vare:stack 256
func osMutexUnlock()

//vare:extern vr_os_cond_wait
//vare:stack 256
func osCondWait()

//vare:extern vr_os_cond_signal
//vare:stack 256
func osCondSignal()

//vare:extern vr_os_cond_broadcast
//vare:stack 256
func osCondBroadcast()
`
)

// CheckLibrary checks the rules of the safety profile on the whole package of the
// library with the import path given, with every package that it imports. The
// diagnostics are in the result. opts say the target and the layer; Std in
// opts.Loader is the library when it is not nil.
//
// CheckLibrary fails with NoSourceFiles when the library has no such package, with
// NoTypeArguments when it does not know what to look at a generic function with, and
// with the tags of Build.
func CheckLibrary(importPath string, opts Options) (*Result, error) {
	library := opts.Loader.Std
	if library == nil {
		library = std.FS
	}
	if opts.Loader.Layer == "" {
		opts.Loader.Layer = LayerLibc
		if opts.ChooseBackend() == BackendNative {
			opts.Loader.Layer = LayerSys
		}
	}
	if opts.Target == TargetFreestanding {
		opts.Loader.Layer = LayerFreestanding
	}
	opts.Loader.Target = opts.Target
	ld := &loader{set: source.NewSet(), diags: &source.Diagnostics{}, std: library, target: opts.Loader.target(false)}
	files, _, found, err := ld.parseStd(importPath)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New(TagNoSourceFiles, "the standard library has no such package", "path", importPath)
	}
	uses, err := instanceUses(importPath, files)
	if err != nil {
		return nil, err
	}
	text := wholeHosted
	if opts.Target == TargetFreestanding {
		text = wholeFree
	}
	dir := path.Join(importPath, wholeDir)
	opts.Loader.Std = overlay{library, map[string]string{
		path.Join(importPath, wholeUses): uses,
		path.Join(dir, "main.vare"):      fmt.Sprintf(text, importPath),
	}}
	opts.Dir, opts.Library, opts.Whole = dir, true, importPath
	opts.Profile, opts.CheckOnly = profile.Safety, true
	return Build(opts)
}

// typeArguments has the type arguments of the exported generic functions and types of
// the library whose constraints do not say which there are: what a hash is, a
// constraint alone cannot tell.
var typeArguments = map[string][]string{
	"crypto/hkdf.Expand":  {"sha256.Digest", "*sha256.Digest"},
	"crypto/hkdf.Extract": {"sha256.Digest", "*sha256.Digest"},
	"crypto/hkdf.Key":     {"sha256.Digest", "*sha256.Digest"},
	"crypto/hmac.HMAC":    {"sha256.Digest"},
	"crypto/hmac.New":     {"sha256.Digest", "*sha256.Digest"},
	"crypto/pbkdf2.Key":   {"sha256.Digest", "*sha256.Digest"},
}

// instanceUses returns the file that names, for each exported generic function and each
// method of an exported generic type of the package, one instance: that of int, or of
// what the constraint of the type parameter asks for. The unexported ones have the
// instances that the package uses.
func instanceUses(importPath string, files []*ast.File) (string, error) {
	var b, imports strings.Builder
	methods := map[string][]string{} // of the types, by their names
	for _, f := range files {
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && d.Recv != nil && len(d.Recv.List) == 1 {
				if name := receiverName(d.Recv.List[0].Type); name != "" {
					methods[name] = append(methods[name], d.Name.Name)
				}
			}
		}
	}
	n := 0
	use := func(name string, params *ast.FieldList) (string, error) {
		args, ok := typeArguments[importPath+"."+name]
		if !ok {
			args = argumentsOf(params)
		}
		if args == nil {
			return "", errors.New(tagNoTypeArguments, "it is not known with which type arguments to look at a generic function of the library: name them in internal/build/whole.go", "package", importPath, "name", name)
		}
		if strings.Contains(args[0], "sha256.") && imports.Len() == 0 {
			imports.WriteString("import \"crypto/sha256\"\n\n")
		}
		return name + "[" + strings.Join(args, ", ") + "]", nil
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.TypeParams == nil || d.Recv != nil || !exported(d.Name.Name) {
					continue
				}
				inst, err := use(d.Name.Name, d.TypeParams)
				if err != nil {
					return "", err
				}
				fmt.Fprintf(&b, "\t_ = %s\n", inst)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					s, ok := spec.(*ast.TypeSpec)
					if !ok || s.TypeParams == nil || !exported(s.Name.Name) || len(methods[s.Name.Name]) == 0 {
						continue
					}
					inst, err := use(s.Name.Name, s.TypeParams)
					if err != nil {
						return "", err
					}
					n++
					fmt.Fprintf(&b, "\tvar x%d %s\n", n, inst)
					for _, m := range methods[s.Name.Name] {
						fmt.Fprintf(&b, "\t_ = x%d.%s\n", n, m)
					}
				}
			}
		}
	}
	return "package " + packageName(files) + "\n\n" + imports.String() + "func profileCheckUses() {\n" + b.String() + "}\n", nil
}

// exported reports whether other packages can use the name.
func exported(name string) bool { return name[0] >= 'A' && name[0] <= 'Z' }

// receiverName returns the name of the generic type that the receiver of a method has,
// or "" for a type without type parameters.
func receiverName(e ast.Expr) string {
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	if x, ok := e.(*ast.IndexExpr); ok {
		if id, ok := x.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

// argumentsOf returns one type for each type parameter, as the source writes it, or nil
// when a constraint is none that is known here.
func argumentsOf(params *ast.FieldList) []string {
	var names []string
	constraint := map[string]ast.Expr{}
	for _, f := range params.List {
		for _, id := range f.Names {
			names = append(names, id.Name)
			constraint[id.Name] = f.Type
		}
	}
	var write func(e ast.Expr) string
	write = func(e ast.Expr) string {
		switch e := e.(type) {
		case *ast.Ident:
			switch c := constraint[e.Name]; {
			case c != nil:
				return write(c)
			case e.Name == "any" || e.Name == "comparable" || e.Name == "Ordered":
				return "int"
			}
			return e.Name
		case *ast.SelectorExpr:
			if types.ExprString(e) == "cmp.Ordered" {
				return "int"
			}
			return types.ExprString(e)
		case *ast.UnaryExpr: // ~T
			return write(e.X)
		case *ast.BinaryExpr: // A | B
			return write(e.X)
		case *ast.SliceType:
			if elem := write(e.Elt); elem != "" {
				return "[]" + elem
			}
		case *ast.MapType:
			if key, value := write(e.Key), write(e.Value); key != "" && value != "" {
				return "map[" + key + "]" + value
			}
		}
		return ""
	}
	args := make([]string, len(names))
	for i, name := range names {
		if args[i] = write(constraint[name]); args[i] == "" {
			return nil
		}
	}
	return args
}

// An overlay is a file system with some more files.
type overlay struct {
	fs.FS
	files map[string]string // by their paths
}

// ReadFile returns the content of the file.
func (o overlay) ReadFile(name string) ([]byte, error) {
	if text, ok := o.files[name]; ok {
		return []byte(text), nil
	}
	return fs.ReadFile(o.FS, name)
}

// ReadDir returns the entries of the directory, in the order of their names.
func (o overlay) ReadDir(name string) ([]fs.DirEntry, error) {
	var more []fs.DirEntry
	for file := range o.files {
		if path.Dir(file) == name {
			more = append(more, moreFile(path.Base(file)))
		}
	}
	list, err := fs.ReadDir(o.FS, name)
	if err != nil && len(more) == 0 {
		return nil, err
	}
	list = append(slices.Clone(list), more...)
	slices.SortFunc(list, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return list, nil
}

// A moreFile is the entry of a file that only the overlay has, by its name.
type moreFile string

func (f moreFile) Name() string               { return string(f) }
func (f moreFile) IsDir() bool                { return false }
func (f moreFile) Type() fs.FileMode          { return 0 }
func (f moreFile) Info() (fs.FileInfo, error) { return nil, fs.ErrNotExist }

// Whole is the lowering of a package of Options.Whole.
func (o *Options) whole(lowered *lower.Options) {
	if o.Whole != "" {
		lowered.Whole, lowered.WholeUses = o.Whole, "std/"+path.Join(o.Whole, wholeUses)
	}
}

// tagNoTypeArguments is the failure of CheckLibrary for a generic function whose
// constraints do not say what to look at it with.
const tagNoTypeArguments = "NoTypeArguments"
