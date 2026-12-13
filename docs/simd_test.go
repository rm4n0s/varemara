package docs

import (
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// listHeading starts the part of docs/SIMD.md that answers for every function
// that a PORT.md lists under "SIMD". Each package has a heading "### `path`"
// below it.
const listHeading = "## Every function of the PORT.md files"

var (
	declaredFunc = regexp.MustCompile(`(?m)^func (?:\([^)]*\) )?([A-Za-z_]\w*)`)
	declaredType = regexp.MustCompile(`(?m)^type ([A-Za-z_]\w*)`)
	genericBench = regexp.MustCompile(`(?m)^func Benchmark(\w+)Generic\(`)
	quoted       = regexp.MustCompile("`([^`\n]+)`")
	packageHead  = regexp.MustCompile("(?m)^### `([^`]+)`$")
	nameInQuote  = regexp.MustCompile(`^(?:\(\*?([A-Za-z_]\w*)\)\.|([A-Za-z_]\w*)\.)?([A-Za-z_]\w*)(\*?)$`)
)

// A libraryPackage is what the check reads of a directory of std.
type libraryPackage struct {
	funcs   []string // the functions and methods that its files declare
	types   []string
	benches []string // the X of each BenchmarkXGeneric
	port    string   // PORT.md, "" when there is none
}

// section returns what stands in text below the line heading, up to the next
// heading of the same depth.
func section(text, heading string) (string, bool) {
	_, rest, found := strings.Cut("\n"+text, "\n"+heading+"\n")
	if !found {
		return "", false
	}
	depth := strings.Index(heading, " ")
	if end := strings.Index(rest, "\n"+strings.Repeat("#", depth)+" "); end >= 0 {
		rest = rest[:end]
	}
	return rest, true
}

// named returns the functions of p that text names in backquotes. A name may
// stand as `f`, `T.f`, `(*T).f` or `f*`, which is every function whose name
// starts with f. A name of another package, `pkg.f`, is that package's.
func named(text string, p *libraryPackage) []string {
	var names []string
	for _, m := range quoted.FindAllStringSubmatch(text, -1) {
		n := nameInQuote.FindStringSubmatch(m[1])
		if n == nil {
			continue
		}
		if n[2] != "" && !slices.Contains(p.types, n[2]) {
			continue
		}
		for _, f := range p.funcs {
			if f == n[3] || n[4] == "*" && strings.HasPrefix(f, n[3]) {
				names = append(names, f)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func readLibrary(std fs.FS) (map[string]*libraryPackage, error) {
	pkgs := map[string]*libraryPackage{}
	err := fs.WalkDir(std, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := path.Base(file)
		if name != "PORT.md" && path.Ext(name) != ".vare" || strings.Contains("/"+file, "/testdata/") {
			return nil
		}
		data, err := fs.ReadFile(std, file)
		if err != nil {
			return err
		}
		dir := path.Dir(file)
		p := pkgs[dir]
		if p == nil {
			p = &libraryPackage{}
			pkgs[dir] = p
		}
		all := func(re *regexp.Regexp) []string {
			var found []string
			for _, m := range re.FindAllStringSubmatch(string(data), -1) {
				found = append(found, m[1])
			}
			return found
		}
		switch {
		case name == "PORT.md":
			p.port = string(data)
		case strings.HasSuffix(name, "_test.vare"):
			p.benches = append(p.benches, all(genericBench)...)
		default:
			p.funcs = append(p.funcs, all(declaredFunc)...)
			p.types = append(p.types, all(declaredType)...)
		}
		return nil
	})
	return pkgs, err
}

// missingSIMD returns what docs/SIMD.md (the text doc) or a PORT.md of the
// library lacks (rule 7 of M25), one line for each.
func missingSIMD(std fs.FS, doc string) ([]string, error) {
	pkgs, err := readLibrary(std)
	if err != nil {
		return nil, err
	}
	list, found := section(doc, listHeading)
	var missing []string
	if !found {
		missing = append(missing, "docs/SIMD.md has no "+listHeading)
	}
	answers := map[string]string{}
	heads := packageHead.FindAllStringSubmatch(list, -1)
	for _, h := range heads {
		if _, ok := pkgs[h[1]]; !ok {
			missing = append(missing, "docs/SIMD.md lists "+h[1]+", which is no package of std")
		}
		answers[h[1]], _ = section(list, h[0])
	}
	for dir, p := range pkgs {
		for _, b := range p.benches {
			// A row of a table: the package and the benchmark's name, or a
			// name that starts with it, as `shiftPairTable` does with
			// BenchmarkShiftPair. A table may write the name as the
			// function has it, and a method behind its type, as in
			// `tokens.EstimatedBits`.
			row := regexp.MustCompile("(?mi)^\\| `" + regexp.QuoteMeta(dir) + `\.(?:\w+\.)?` + b + "\\w*` \\|")
			if !row.MatchString(doc) {
				missing = append(missing, "docs/SIMD.md has no row for "+dir+"."+b)
			}
		}
		if p.port == "" {
			continue
		}
		listed, ok := section(p.port, "## SIMD")
		if !ok {
			missing = append(missing, "std/"+dir+"/PORT.md has no section SIMD")
			continue
		}
		answered := named(answers[dir], p)
		for _, f := range named(listed, p) {
			if !slices.Contains(answered, f) {
				missing = append(missing, "docs/SIMD.md does not answer for "+dir+": "+f)
			}
		}
	}
	slices.Sort(missing)
	return missing, nil
}

// TestSIMDComplete fails for a function that a PORT.md lists under "SIMD" and
// that docs/SIMD.md neither gives a version nor a line, and for a benchmark of a
// version that has no row in its tables.
func TestSIMDComplete(t *testing.T) {
	doc, err := os.ReadFile("SIMD.md")
	if err != nil {
		t.Fatal(err)
	}
	missing, err := missingSIMD(os.DirFS("../std"), string(doc))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range missing {
		t.Error(m)
	}
}

func TestMissingSIMD(t *testing.T) {
	std := fstest.MapFS{
		"a/a.vare": {Data: []byte("type T struct{}\n\nfunc One() {}\n\nfunc (t *T) Two() {}\n\nfunc LenA() {}\n")},
		"a/a_test.vare": {Data: []byte(
			"func BenchmarkOne(b *testing.B) {}\n\nfunc BenchmarkOneGeneric(b *testing.B) {}\n")},
		"a/PORT.md": {Data: []byte("# a\n\n## SIMD\n\n`One`, `(*T).Two`, `Len*` and `strings.One`, `PSHUFB`.\n")},
	}
	whole := "| `a.One` | 8 |\n\n" + listHeading + "\n\n### `a`\n\n`One`: a version. `T.Two`, `LenA`: none.\n"
	tests := []struct {
		name, doc string
		want      []string
	}{
		{"complete", whole, nil},
		{"a method is not answered", strings.Replace(whole, "`T.Two`, ", "", 1),
			[]string{"docs/SIMD.md does not answer for a: Two"}},
		{"no row", strings.Replace(whole, "| `a.One`", "| `a.Other`", 1),
			[]string{"docs/SIMD.md has no row for a.One"}},
		{"no list", "| `a.One` | 8 |\n", []string{
			"docs/SIMD.md does not answer for a: LenA",
			"docs/SIMD.md does not answer for a: One",
			"docs/SIMD.md does not answer for a: Two",
			"docs/SIMD.md has no " + listHeading,
		}},
		{"no such package", whole + "\n### `b`\n", []string{"docs/SIMD.md lists b, which is no package of std"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := missingSIMD(std, tt.doc)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
