// Command portcheck compares a package of the standard library of
// Varemara with the Go package that it is ported from (SPEC §17.1,
// docs/IMPLEMENTATION.md step 11.1).
//
//	go run ./cmd/portcheck [-go dir] [-std dir] [-tags list] [-count] <import path>
//	go run ./cmd/portcheck -outcomes [-std dir] <import path>
//
// It reads the Go package from reference/go/src (-go) with go/parser
// and the Varemara package from std (-std) with the parser of the
// compiler, and prints
//
//   - every exported name of Go that is neither in the Varemara package
//     nor named in its PORT.md: a function, a type, a constant, a
//     variable, and a method of an exported type as Type.Method;
//   - every function whose Go version returns a string, a slice or a map
//     and whose Varemara version returns one too, has no parameter of
//     the type mem.Allocator, and has no line in PORT.md that names it
//     and says "does not allocate".
//   - every file of the Varemara package that starts with the copyright
//     comment of Go and does not go on with the line "Ported to Varemara
//     from Go <version>, <path>." (SPEC §17.1), its test files included.
//
// A package whose row in the table of std/README.md says "Varemara's own"
// in the column "From" has no port of Go behind it, also when Go has a
// package of the name (errors): only the last of the three is looked at.
//
// With -count it prints one line instead, for the table of
// std/README.md: how many exported names the Go package has, how many
// of them are in the Varemara package, how many its PORT.md names as
// left out, and how many are missing. Its exit code is then 0.
//
// A package that Go has only among its vendored ones (crypto/cryptobyte) is
// read from vendor/golang.org/x, and a file ported from a module of
// golang.org/x may say so: "from golang.org/x/crypto <version>, <path>.".
//
// The Go package is the one that a build for linux and amd64 without
// cgo has, with no experiment of the toolchain: the files without
// "_test", and those whose "//go:build" line and name fit. -tags names
// more build tags, with commas between them ("goexperiment.jsonv2").
// A package under crypto/internal that Go does not have there is looked
// for under crypto/internal/fips140, where Go has the packages of its
// cryptographic module, and a package under crypto that Go has in
// neither place in the copy of golang.org/x/crypto that Go has under
// vendor.
//
// The "grows" list of a function is no difference from Go's function: the
// command compares the names, the results and the parameters. With
// -outcomes it asks something else, what outcomes.go says: whether the
// package grows an outcome where it reaches the system.
//
// Its exit code is 1 when it prints anything, and 2 when it could not
// do its work. A step of the library is done only when it is silent for
// the package of the step.
package main

import (
	"bytes"
	"flag"
	"fmt"
	goast "go/ast"
	"go/build"
	goparser "go/parser"
	gotoken "go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

const (
	exitOK       = 0
	exitFindings = 1
	exitError    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the command and returns its exit code. An error of the
// command goes to stderr with its route.
func run(args []string, stdout, stderr io.Writer) int {
	code, err := check(args, stdout, stderr)
	if err == nil {
		return code
	}
	if _, werr := fmt.Fprintf(stderr, "portcheck: %v\n", err); werr != nil {
		return exitError
	}
	if appErr, ok := errors.FromError(err); ok {
		if _, werr := fmt.Fprintf(stderr, "  route: %s\n", appErr.Route()); werr != nil {
			return exitError
		}
		keys := make([]string, 0, len(appErr.Metadata))
		for key := range appErr.Metadata {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, werr := fmt.Fprintf(stderr, "  %s: %v\n", key, appErr.Metadata[key]); werr != nil {
				return exitError
			}
		}
	}
	return exitError
}

// A name is one exported name of a package.
type name struct {
	allocates string // for a function: what it returns that is new memory in Go ("a string", "a slice", "a map"), or ""
	allocator bool   // for a function of Varemara: it has a parameter of the type mem.Allocator
	variadic  bool   // for a function of Varemara: its last parameter is "...T"
}

// check does the work of the command: it returns exitFindings when it
// printed a finding.
func check(args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet("portcheck", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	goDir := fs.String("go", filepath.Join("reference", "go", "src"), "")
	stdDir := fs.String("std", "std", "")
	tags := fs.String("tags", "", "")
	count := fs.Bool("count", false, "")
	outcomes := fs.Bool("outcomes", false, "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagUsage, err)
	}
	if fs.NArg() != 1 {
		return exitError, errors.New(tagUsage, usage)
	}
	path := fs.Arg(0)
	if *outcomes {
		if *count {
			return exitError, errors.New(tagUsage, usage)
		}
		return checkOutcomes(*stdDir, path, stdout, stderr)
	}

	var buildTags []string
	if *tags != "" {
		buildTags = strings.Split(*tags, ",")
	}
	// A package of Varemara's own that has a name of Go's is no port of
	// it: nothing of Go is compared with it.
	own, err := ownPackage(*stdDir, path)
	if err != nil {
		return exitError, err
	}
	var goNames map[string]name
	if !own {
		if goNames, err = goPackage(goPath(*goDir, path), buildTags); err != nil {
			return exitError, err
		}
	}
	dir := filepath.Join(*stdDir, filepath.FromSlash(path))
	set := source.NewSet()
	var diags source.Diagnostics
	names, unnamed, err := varePackage(dir, set, &diags)
	if err != nil {
		return exitError, err
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return exitError, err
		}
		return exitError, errors.New(tagPackageHasMistakes, "the package of Varemara has syntax errors", "dir", dir)
	}
	port, err := os.ReadFile(filepath.Join(dir, "PORT.md"))
	if err != nil && !os.IsNotExist(err) {
		return exitError, errors.NewErr(tagPortFileReadFailed, err).SetMetadata("dir", dir)
	}

	var out bytes.Buffer
	for _, file := range unnamed {
		fmt.Fprintf(&out, "header: %s has the copyright comment of Go and no line \"Ported to Varemara from Go <version>, <path>.\" after it\n", file)
	}
	sorted := make([]string, 0, len(goNames))
	for n := range goNames {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	here, leftOut, missing := 0, 0, 0
	for _, n := range sorted {
		g := goNames[n]
		v, ported := names[n]
		if !ported {
			if !named(port, n) && !typeLeftOut(port, n, names) {
				missing++
				fmt.Fprintf(&out, "missing: %s is neither in %s nor named in its PORT.md\n", n, dir)
			} else {
				leftOut++
			}
			continue
		}
		here++
		if g.allocates == "" || v.allocates == "" || v.allocator {
			continue
		}
		// A function with a "..." parameter has the allocator in its
		// second form, with the suffix In (SPEC §11.2).
		if in, ok := names[n+"In"]; ok && v.variadic && in.allocator {
			continue
		}
		if !noted(port, n) {
			fmt.Fprintf(&out, "allocates: %s returns %s in Go, and here it has no parameter of the type mem.Allocator and no \"does not allocate\" note in PORT.md\n", n, g.allocates)
		}
	}
	if *count && own {
		if _, err := fmt.Fprintf(stdout, "%s: Varemara's own, compared with nothing\n", path); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		return exitOK, nil
	}
	if *count {
		line := fmt.Sprintf("%s: %d exported names in Go, %d here, %d named in PORT.md, %d missing\n", path, len(sorted), here, leftOut, missing)
		if _, err := io.WriteString(stdout, line); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		return exitOK, nil
	}
	if out.Len() == 0 {
		return exitOK, nil
	}
	if _, err := stdout.Write(out.Bytes()); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitFindings, nil
}

// goPath returns the directory of Go's package for the import path of one
// of Varemara. A package of Go's cryptographic module stands with the
// other inner packages here: crypto/internal/fips140/aes is
// crypto/internal/aes. A package of golang.org/x/crypto of which Go has
// a copy under vendor stands with the others in crypto: chacha20 is
// crypto/chacha20. A package that Go has in none of these places keeps
// its own directory, which is what the error then names.
func goPath(goDir, path string) string {
	dir := filepath.Join(goDir, filepath.FromSlash(path))
	if !strings.HasPrefix(path, "crypto/") {
		return dir
	}
	places := []string{dir}
	if inner, ok := strings.CutPrefix(path, "crypto/internal/"); ok {
		places = append(places, filepath.Join(goDir, "crypto", "internal", "fips140", filepath.FromSlash(inner)))
	}
	places = append(places, filepath.Join(goDir, "vendor", "golang.org", "x", filepath.FromSlash(path)))
	for _, place := range places {
		if _, err := os.Stat(place); !os.IsNotExist(err) {
			return place
		}
	}
	return dir
}

// ported reports whether a file that starts with the copyright comment
// of Go names where it was ported from, in the same comment or the one
// after it; a file that was written for Varemara has nothing to name.
func ported(src []byte) bool {
	if !bytes.HasPrefix(src, []byte("// Copyright ")) {
		return true
	}
	head := src
	if len(head) > 2048 {
		head = head[:2048]
	}
	if at := bytes.Index(head, []byte("\npackage ")); at >= 0 {
		head = head[:at]
	}
	if !bytes.Contains(head, []byte("The Go Authors")) {
		return true
	}
	return portedLine.Match(head)
}

var portedLine = regexp.MustCompile(`(?m)^// Ported to Varemara from (Go |golang\.org/x/[a-z]+ v)[0-9]+\.[0-9]+(\.[0-9]+)?, \S`)

// named reports whether the text of a PORT.md names n as a whole word.
func named(port []byte, n string) bool {
	re := regexp.MustCompile(`(^|[^A-Za-z0-9_.])` + regexp.QuoteMeta(n) + `($|[^A-Za-z0-9_])`)
	return re.Match(port)
}

// typeLeftOut reports whether n is a method of a type that the package
// of Varemara does not have and that the PORT.md names: a type that is
// left out is left out with its methods.
func typeLeftOut(port []byte, n string, names map[string]name) bool {
	typ, _, isMethod := strings.Cut(n, ".")
	if !isMethod {
		return false
	}
	_, has := names[typ]
	return !has && named(port, typ)
}

// noted reports whether a line of the PORT.md names n and says that it
// does not allocate.
func noted(port []byte, n string) bool {
	for _, line := range bytes.Split(port, []byte("\n")) {
		if bytes.Contains(line, []byte("does not allocate")) && named(line, n) {
			return true
		}
	}
	return false
}

// exported reports whether a name starts with a capital letter.
func exported(n string) bool {
	r, _ := utf8.DecodeRuneInString(n)
	return unicode.IsUpper(r)
}

// goPackage returns the exported names of the Go package in dir: of the
// files that a build for linux and amd64 without cgo has, with the
// build tags given and none of the toolchain that runs the command (an
// experiment that is on by default would choose other files), without
// the tests.
func goPackage(dir string, tags []string) (map[string]name, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.NewErr(tagGoPackageReadFailed, err).SetMetadata("dir", dir)
	}
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", false
	ctx.ToolTags, ctx.BuildTags = nil, tags
	names := map[string]name{}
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
		for _, decl := range tree.Decls {
			switch d := decl.(type) {
			case *goast.FuncDecl:
				n := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					n = goReceiver(d.Recv.List[0].Type) + "." + n
				}
				if allExported(n) {
					names[n] = name{allocates: goAllocates(d.Type)}
				}
			case *goast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *goast.TypeSpec:
						if exported(s.Name.Name) {
							names[s.Name.Name] = name{}
						}
					case *goast.ValueSpec:
						for _, id := range s.Names {
							if exported(id.Name) {
								names[id.Name] = name{}
							}
						}
					}
				}
			}
		}
	}
	if files == 0 {
		return nil, errors.New(tagGoPackageReadFailed, "the directory has no Go file of the package", "dir", dir)
	}
	return names, nil
}

// allExported reports whether every part of "Func" or "Type.Method" is
// exported.
func allExported(n string) bool {
	for _, part := range strings.Split(n, ".") {
		if !exported(part) {
			return false
		}
	}
	return true
}

// goReceiver returns the name of the type of a receiver: T, *T, T[K].
func goReceiver(e goast.Expr) string {
	for {
		switch x := e.(type) {
		case *goast.StarExpr:
			e = x.X
		case *goast.IndexExpr:
			e = x.X
		case *goast.IndexListExpr:
			e = x.X
		case *goast.ParenExpr:
			e = x.X
		case *goast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

// goAllocates says what of the results of a Go function is new memory
// in Varemara: a string, a slice or a map; "" when it returns none.
func goAllocates(typ *goast.FuncType) string {
	if typ.Results == nil {
		return ""
	}
	for _, field := range typ.Results.List {
		switch t := field.Type.(type) {
		case *goast.Ident:
			if t.Name == "string" {
				return "a string"
			}
		case *goast.ArrayType:
			if t.Len == nil {
				return "a slice"
			}
		case *goast.MapType:
			return "a map"
		}
	}
	return ""
}

// varePackage returns the exported names of the package of Varemara in
// dir, without its test files, and the files of the package, its test
// files included, that have the copyright comment of Go and do not name
// what they were ported from.
func varePackage(dir string, set *source.Set, diags *source.Diagnostics) (map[string]name, []string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, errors.NewErr(tagPackageReadFailed, err).SetMetadata("dir", dir)
	}
	names := map[string]name{}
	var unnamed []string
	files := 0
	for _, entry := range entries {
		file := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(file, ".vare") {
			continue
		}
		src, err := source.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return nil, nil, err
		}
		if !ported(src.Content) {
			unnamed = append(unnamed, src.Name)
		}
		if strings.HasSuffix(file, "_test.vare") {
			continue
		}
		set.Add(src)
		files++
		tree := parser.ParseFile(src, diags)
		if tree == nil {
			continue
		}
		for _, decl := range tree.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil || d.Type == nil {
					continue
				}
				n := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					n = vareReceiver(d.Recv.List[0].Type) + "." + n
				}
				if allExported(n) {
					names[n] = vareFunc(d.Type)
				}
			case *ast.GenDecl:
				if d.Tok == token.Import {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name != nil && exported(s.Name.Name) {
							names[s.Name.Name] = name{}
						}
					case *ast.ValueSpec:
						for _, id := range s.Names {
							if exported(id.Name) {
								names[id.Name] = name{}
							}
						}
					}
				}
			}
		}
	}
	if files == 0 {
		return nil, nil, errors.New(tagPackageReadFailed, "the directory has no file of Varemara", "dir", dir)
	}
	return names, unnamed, nil
}

// vareReceiver returns the name of the type of a receiver: T, *T, T[K].
func vareReceiver(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

// vareFunc says of a function of Varemara whether it returns a string,
// a slice or a map, whether it has a parameter of the type
// mem.Allocator (Allocator, in the packages mem and runtime), and
// whether its last parameter is "...T".
func vareFunc(typ *ast.FuncType) name {
	var n name
	if typ.Results != nil {
		for _, field := range typ.Results.List {
			switch t := field.Type.(type) {
			case *ast.Ident:
				if t.Name == "string" {
					n.allocates = "a string"
				}
			case *ast.SliceType:
				n.allocates = "a slice"
			case *ast.MapType:
				n.allocates = "a map"
			}
		}
	}
	if typ.Params != nil {
		for i, field := range typ.Params.List {
			switch t := field.Type.(type) {
			case *ast.SelectorExpr:
				if pkg, ok := t.X.(*ast.Ident); ok && pkg.Name == "mem" && t.Sel.Name == "Allocator" {
					n.allocator = true
				}
			case *ast.Ident:
				if t.Name == "Allocator" {
					n.allocator = true
				}
			}
			if i == len(typ.Params.List)-1 && field.Variadic {
				n.variadic = true
			}
		}
	}
	return n
}

const usage = "usage: portcheck [-go dir] [-std dir] [-tags list] [-count] <import path>\n       portcheck -outcomes [-std dir] <import path>"

const (
	tagUsage               = "PortcheckUsage"
	tagGoPackageReadFailed = "GoPackageReadFailed"
	tagPackageReadFailed   = "PackageReadFailed"
	tagPackageHasMistakes  = "PackageHasMistakes"
	tagPortFileReadFailed  = "PortFileReadFailed"
	tagOutputWriteFailed   = "OutputWriteFailed"
	tagReadmeReadFailed    = "ReadmeReadFailed"
)
