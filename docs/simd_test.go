package docs

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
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

// The ledger of the rows that stay below 1.0 (the owner's rule, SPEC §17.4: a
// version that is not faster is deleted).
const (
	ledgerHeading = "## Kept rows below 1.0 (milestone 41)"
	startsHeading = "### Where a version starts"
	staysHeading  = "### Rows below 1.0 that stay"
	// ledgerFloor is the size from which a version has to be as fast as the
	// ported loop (SPEC §17.4: data of 64 bytes and more; shorter data runs the
	// ported loop).
	ledgerFloor = 64
)

var (
	// A step of M41, and steps 42.1 (the lexer), 42.2 (the parser and the
	// tree) and 42.3 (the printer), has its tables under a heading of this form.
	m41Heading = regexp.MustCompile(`^## .*\(step 41\.|^## HTTP/2 \(step 41\.|^## .*\(step 42\.[123]\)`)
	// A row of a table of numbers: name, size, and three times ported, SIMD,
	// ratio, for gcc, clang and the native backend.
	ratioRow  = regexp.MustCompile("^\\| `([^`]+)` \\| ([^|]*?) \\|((?: *[0-9.]+ *\\|){9})$")
	backends  = [...]string{"gcc", "clang", "native"}
	notKept   = regexp.MustCompile(`(?i)not kept|deleted|without a version`)
	startsRow = regexp.MustCompile("^\\| `([^`]+)` \\| ([^|]+?) \\|")
	staysRow  = regexp.MustCompile("^\\| `([^`]+)` \\| (gcc|clang|native) \\| ([^|]+?) \\| ([^|]+?) \\|")
)

// A keptRow is a row of a table of docs/SIMD.md of a version that stays.
type keptRow struct {
	line   int
	name   string
	size   string
	ratios [3]float64 // gcc, clang, native
}

// keptRows returns the rows of the tables of the steps of M41 and of steps 42.1, 42.2 and 42.3, not those of
// the versions that were deleted (the subsections "tried and not kept" and the
// like, which keep their numbers as a record).
func keptRows(doc string) []keptRow {
	var rows []keptRow
	inStep, kept := false, false
	for i, l := range strings.Split(doc, "\n") {
		switch {
		case strings.HasPrefix(l, "## "):
			inStep, kept = m41Heading.MatchString(l), true
		case strings.HasPrefix(l, "### "):
			kept = !notKept.MatchString(l)
		}
		if !inStep || !kept {
			continue
		}
		m := ratioRow.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		r := keptRow{line: i + 1, name: m[1], size: strings.TrimSpace(m[2])}
		cells := strings.Split(strings.Trim(m[3], "| "), "|")
		for b := range r.ratios {
			if v, err := strconv.ParseFloat(strings.TrimSpace(cells[3*b+2]), 64); err == nil {
				r.ratios[b] = v
			}
		}
		rows = append(rows, r)
	}
	return rows
}

// slowKeptRows returns one line for each kept row of M41 that has a ratio below
// 1.0 with a backend at a size where the version runs, unless the ledger of
// the document says why it stays, and one for each line of the ledger that
// names no such row.
func slowKeptRows(doc string) []string {
	ledger, found := section(doc, ledgerHeading)
	if !found {
		return []string{"docs/SIMD.md has no " + ledgerHeading}
	}
	starts := map[string]int{} // from this size on; -1: the function has no version
	if text, ok := section(ledger, startsHeading); ok {
		for _, l := range strings.Split(text, "\n") {
			if m := startsRow.FindStringSubmatch(l); m != nil {
				if m[2] == "none" {
					starts[m[1]] = -1
				} else if n, err := strconv.Atoi(m[2]); err == nil {
					starts[m[1]] = n
				}
			}
		}
	}
	type key struct{ name, backend, size string }
	stays := map[key]bool{}
	if text, ok := section(ledger, staysHeading); ok {
		for _, l := range strings.Split(text, "\n") {
			if m := staysRow.FindStringSubmatch(l); m != nil {
				for _, size := range strings.Split(m[3], ",") {
					stays[key{m[1], m[2], strings.TrimSpace(size)}] = true
				}
			}
		}
	}
	var out []string
	used := map[key]bool{}
	for _, r := range keptRows(doc) {
		from, ok := starts[r.name]
		if !ok {
			from = ledgerFloor
		}
		if n, err := strconv.Atoi(r.size); err == nil && (n < from || n < ledgerFloor) || from < 0 {
			continue
		}
		for b, ratio := range r.ratios {
			if ratio >= 1.0 {
				continue
			}
			k := key{r.name, backends[b], r.size}
			if stays[k] {
				used[k] = true
				continue
			}
			out = append(out, fmt.Sprintf("docs/SIMD.md:%d: %s at %s is %.2f times as fast with %s: delete the version or name the row under %q", r.line, r.name, r.size, ratio, backends[b], staysHeading))
		}
	}
	for k := range stays {
		if !used[k] {
			out = append(out, fmt.Sprintf("docs/SIMD.md: %q names %s with %s at %s, which is not below 1.0 or is no kept row", staysHeading, k.name, k.backend, k.size))
		}
	}
	slices.Sort(out)
	return out
}

// TestSIMDKeptRowsAreFaster fails for a version of M41 that is slower than the
// ported loop with a backend at a size where it runs, when the ledger of
// docs/SIMD.md does not say that it stays (and why).
func TestSIMDKeptRowsAreFaster(t *testing.T) {
	doc, err := os.ReadFile("SIMD.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(keptRows(string(doc))) == 0 {
		t.Fatal("no kept row of M41 found in docs/SIMD.md")
	}
	for _, m := range slowKeptRows(string(doc)) {
		t.Error(m)
	}
}

func TestSlowKeptRows(t *testing.T) {
	const head = "## `x` (step 41.9)\n\n| function | size | g | s | r | c | s | r | n | s | r |\n|---|---|---|---|---|---|---|---|---|---|---|\n"
	row := func(name, size, gcc, clang, native string) string {
		return "| `" + name + "` | " + size + " | 10 | 5 | " + gcc + " | 10 | 5 | " + clang + " | 10 | 5 | " + native + " |\n"
	}
	ledger := func(starts, stays string) string {
		return "\n" + ledgerHeading + "\n\n" + startsHeading + "\n\n| function | from |\n|---|---|\n" + starts +
			"\n" + staysHeading + "\n\n| function | backend | sizes | why |\n|---|---|---|---|\n" + stays
	}
	tests := []struct {
		name, doc string
		want      int
	}{
		{"all fast", head + row("x.F", "64", "2.0", "1.0", "1.5") + ledger("", ""), 0},
		{"short rows run the loop", head + row("x.F", "8", "0.5", "0.5", "0.5") + ledger("", ""), 0},
		{"a slow row", head + row("x.F", "64", "2.0", "2.0", "0.73") + ledger("", ""), 1},
		{"a row of a kind", head + row("x.F", "block", "2.0", "0.9", "2.0") + ledger("", ""), 1},
		{"before where it starts", head + row("x.F", "64", "0.9", "2.0", "2.0") + ledger("| `x.F` | 128 |\n", ""), 0},
		{"at where it starts", head + row("x.F", "128", "0.9", "2.0", "2.0") + ledger("| `x.F` | 128 |\n", ""), 1},
		{"no version", head + row("x.F", "1024", "0.9", "0.9", "0.9") + ledger("| `x.F` | none |\n", ""), 0},
		{"a row that stays", head + row("x.F", "1024", "2.0", "0.65", "2.0") + ledger("", "| `x.F` | clang | 1024 | why |\n"), 0},
		{"a row that stays on another backend", head + row("x.F", "1024", "2.0", "0.65", "2.0") + ledger("", "| `x.F` | gcc | 1024 | why |\n"), 2},
		{"a row that is no longer slow", head + row("x.F", "1024", "2.0", "1.65", "2.0") + ledger("", "| `x.F` | clang | 1024 | why |\n"), 1},
		{"not kept", head + "\n### Step 41.9: tried and not kept\n\n" + row("x.G", "64", "0.5", "0.5", "0.5") + ledger("", ""), 0},
		{"another step", "## `y` (step 25.1)\n\n" + row("y.F", "64", "0.5", "0.5", "0.5") + ledger("", ""), 0},
		{"step 42.1 is read too", "## `z` (step 42.1)\n\n" + row("z.F", "64", "0.5", "2.0", "2.0") + ledger("", ""), 1},
		{"step 42.2 is read too", "## `z` (step 42.2)\n\n" + row("z.F", "64", "0.5", "2.0", "2.0") + ledger("", ""), 1},
		{"step 42.3 is read too", "## `z` (step 42.3)\n\n" + row("z.F", "64", "0.5", "2.0", "2.0") + ledger("", ""), 1},
		{"a later step is not", "## `z` (step 42.4)\n\n" + row("z.F", "64", "0.5", "0.5", "0.5") + ledger("", ""), 0},
		{"no ledger", head + row("x.F", "64", "2.0", "2.0", "2.0"), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := slowKeptRows(tt.doc); len(got) != tt.want {
				t.Errorf("got %d lines, want %d: %q", len(got), tt.want, got)
			}
		})
	}
}
