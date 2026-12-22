package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// The profiles of the counters of statements (SPEC §22.3, step 27.8). A
// program built with -cover writes one when it ends, to the file that the
// variable VAREMARA_COVER_FILE names (std/runtime, cover_hosted.vare): a line
// "mode: statement", then a line for each run of statements that are always
// executed together, sorted by file, line and column,
//
//	<file>:<line>.<col>,<end line>.<end col> <statements> <count>
//
// with the file as a trace names it (SPEC §9.3), the place of the first
// statement and the place behind the last, the number of statements, and how
// often they ran. docs/qualification/README.md has the format.

// coverModes are the values of -covermode, in the order in which each has the
// ones before it (SPEC §22.3).
var coverModes = []string{"statement"}

// coverFileVariable is the variable of the environment that names the file that
// a program with counters writes its profile to.
const coverFileVariable = "VAREMARA_COVER_FILE"

// A coverBlock is the place of a run of statements in a profile.
type coverBlock struct {
	File            string
	Line, Col       int
	EndLine, EndCol int
}

// less orders blocks by file, start and end, as a profile has them.
func (b coverBlock) less(c coverBlock) bool {
	switch {
	case b.File != c.File:
		return b.File < c.File
	case b.Line != c.Line:
		return b.Line < c.Line
	case b.Col != c.Col:
		return b.Col < c.Col
	case b.EndLine != c.EndLine:
		return b.EndLine < c.EndLine
	}
	return b.EndCol < c.EndCol
}

// A coverCount is what a profile says of a block: its statements and how often
// they ran.
type coverCount struct {
	Stmts int
	Count uint64
}

// A coverProfile is one profile, or several added up.
type coverProfile struct {
	Mode   string
	Blocks map[coverBlock]coverCount
}

// sorted returns the blocks of the profile in their order.
func (p *coverProfile) sorted() []coverBlock {
	list := make([]coverBlock, 0, len(p.Blocks))
	for b := range p.Blocks {
		list = append(list, b)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].less(list[j]) })
	return list
}

// parseCoverProfile reads the profile in data, which came from the file name.
// It fails with CoverProfileMode when the first line is not the mode of a
// profile, and with CoverProfileLine for a line that is not a block or a block
// that stands twice.
func parseCoverProfile(name string, data []byte) (*coverProfile, error) {
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	mode, ok := strings.CutPrefix(lines[0], "mode: ")
	if !ok || !isCoverMode(mode) {
		return nil, errors.New(tagCoverProfileMode, "the first line of a profile is \"mode: \" and the mode: "+strings.Join(coverModes, ", "), "file", name, "line", lines[0])
	}
	p := &coverProfile{Mode: mode, Blocks: map[coverBlock]coverCount{}}
	for i, line := range lines[1:] {
		b, c, ok := parseCoverLine(line)
		if !ok {
			return nil, errors.New(tagCoverProfileLine, "a line of a profile is <file>:<line>.<col>,<line>.<col> <statements> <count>", "file", name, "line", i+2, "text", line)
		}
		if _, twice := p.Blocks[b]; twice {
			return nil, errors.New(tagCoverProfileLine, "a block stands twice in the profile", "file", name, "line", i+2, "text", line)
		}
		p.Blocks[b] = c
	}
	return p, nil
}

// isCoverMode reports whether mode is a value of -covermode.
func isCoverMode(mode string) bool {
	for _, m := range coverModes {
		if m == mode {
			return true
		}
	}
	return false
}

// parseCoverLine reads one line of the blocks of a profile.
func parseCoverLine(line string) (coverBlock, coverCount, bool) {
	var b coverBlock
	var c coverCount
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return b, c, false
	}
	at := strings.LastIndexByte(fields[0], ':')
	if at <= 0 {
		return b, c, false
	}
	b.File = fields[0][:at]
	start, end, ok := strings.Cut(fields[0][at+1:], ",")
	if !ok {
		return b, c, false
	}
	var err1, err2, err3, err4, err5, err6 error
	l, col, _ := strings.Cut(start, ".")
	el, ecol, _ := strings.Cut(end, ".")
	b.Line, err1 = strconv.Atoi(l)
	b.Col, err2 = strconv.Atoi(col)
	b.EndLine, err3 = strconv.Atoi(el)
	b.EndCol, err4 = strconv.Atoi(ecol)
	c.Stmts, err5 = strconv.Atoi(fields[1])
	c.Count, err6 = strconv.ParseUint(fields[2], 10, 64)
	for _, err := range []error{err1, err2, err3, err4, err5, err6} {
		if err != nil {
			return b, c, false
		}
	}
	if b.Line < 1 || b.Col < 1 || c.Stmts < 1 || b.EndLine < b.Line || b.EndLine == b.Line && b.EndCol < b.Col {
		return b, c, false
	}
	return b, c, true
}

// add adds the counts of q to p. It fails with CoverModeMismatch when the two
// were written in other modes, and with CoverProfileMismatch when a block has
// other statements in the two: they are not of the same program.
func (p *coverProfile) add(q *coverProfile, name string) error {
	if p.Mode != q.Mode {
		return errors.New(tagCoverModeMismatch, "profiles of different modes cannot be added up", "file", name, "mode", q.Mode, "before", p.Mode)
	}
	for b, c := range q.Blocks {
		have, ok := p.Blocks[b]
		if ok && have.Stmts != c.Stmts {
			return errors.New(tagCoverProfileMismatch, "a block has another number of statements than in the profiles before: they are not of the same source", "file", name, "block", formatCoverBlock(b))
		}
		have.Stmts = c.Stmts
		have.Count += c.Count
		p.Blocks[b] = have
	}
	return nil
}

// formatCoverBlock writes the place of a block as a profile has it.
func formatCoverBlock(b coverBlock) string {
	return fmt.Sprintf("%s:%d.%d,%d.%d", b.File, b.Line, b.Col, b.EndLine, b.EndCol)
}

// readCoverProfiles reads the profiles in the files and adds them up. It fails
// with CoverProfileRead for a file that cannot be read, and with the tags of
// parseCoverProfile and add.
func readCoverProfiles(names []string) (*coverProfile, error) {
	var sum *coverProfile
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, errors.NewErr(tagCoverProfileRead, err).SetMetadata("file", name)
		}
		p, err := parseCoverProfile(name, data)
		if err != nil {
			return nil, err
		}
		if sum == nil {
			sum = p
			continue
		}
		if err := sum.add(p, name); err != nil {
			return nil, err
		}
	}
	return sum, nil
}

// A coverShare counts the statements that ran and all of them.
type coverShare struct{ ran, all int }

// count adds a block.
func (s *coverShare) count(c coverCount) {
	s.all += c.Stmts
	if c.Count > 0 {
		s.ran += c.Stmts
	}
}

// String writes the share as a percent with one decimal, "87.5%": 100% for no
// statements at all, of which none was left out.
func (s coverShare) String() string {
	if s.all == 0 {
		return "100.0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(s.ran)/float64(s.all))
}

// coverLine is the line that "varemara test -cover" prints for the profile
// in the file name: "coverage: 87.5% of statements", or "coverage: [no
// statements]" for a package that has none, as Go's.
func coverLine(name string) (string, error) {
	p, err := readCoverProfiles([]string{name})
	if err != nil {
		return "", err
	}
	var s coverShare
	for _, c := range p.Blocks {
		s.count(c)
	}
	if s.all == 0 {
		return "coverage: [no statements]\n", nil
	}
	return "coverage: " + s.String() + " of statements\n", nil
}

// coverUsage is the usage of the command cover.
const coverUsage = "usage: varemara cover [-func | -uncovered] <profile>..."

// cmdCover runs "varemara cover [-func | -uncovered] <profile>..." (SPEC
// §22.3): it adds the profiles up and prints the share of the statements of
// each file that ran, and of all of them; with -func that of each function,
// from the sources of the module of the current directory and of the library;
// with -uncovered each run of statements that never ran.
func cmdCover(args []string, stdout, stderr io.Writer) (int, error) {
	fl := flag.NewFlagSet("cover", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	funcs := fl.Bool("func", false, "")
	uncovered := fl.Bool("uncovered", false, "")
	if err := fl.Parse(args); err != nil {
		return exitError, errors.NewErr(tagCoverUsage, err).SetMetadata("command", "cover")
	}
	if fl.NArg() == 0 || *funcs && *uncovered {
		return exitError, errors.New(tagCoverUsage, coverUsage, "command", "cover")
	}
	p, err := readCoverProfiles(fl.Args())
	if err != nil {
		return exitError, err
	}
	var out bytes.Buffer
	switch {
	case *uncovered:
		writeUncovered(&out, p)
	case *funcs:
		if err := writeCoverFuncs(&out, p); err != nil {
			return exitError, err
		}
	default:
		writeCoverFiles(&out, p)
	}
	if _, err := out.WriteTo(stdout); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

// writeCoverFiles writes the share of each file, and the total.
func writeCoverFiles(w *bytes.Buffer, p *coverProfile) {
	var tw table
	var total coverShare
	var file string
	var share coverShare
	flush := func() {
		if file != "" {
			tw.printf("%s:\t%s\tof statements\n", file, share)
		}
	}
	for _, b := range p.sorted() {
		if b.File != file {
			flush()
			file, share = b.File, coverShare{}
		}
		share.count(p.Blocks[b])
		total.count(p.Blocks[b])
	}
	flush()
	tw.printf("total:\t%s\tof statements\n", total)
	tw.writeTo(w)
}

// writeUncovered writes each block that never ran, as a diagnostic is
// written.
func writeUncovered(w *bytes.Buffer, p *coverProfile) {
	for _, b := range p.sorted() {
		c := p.Blocks[b]
		if c.Count > 0 {
			continue
		}
		what := "statements never ran"
		if c.Stmts == 1 {
			what = "statement never ran"
		}
		line := fmt.Sprintf("%s:%d:%d: %d %s\n", b.File, b.Line, b.Col, c.Stmts, what)
		w.WriteString(line)
	}
}

// A coverFunc is a function of a source file: its name and where it stands.
type coverFunc struct {
	Name                       string
	Line, Col, EndLine, EndCol int
	share                      coverShare
}

// writeCoverFuncs writes the share of each function and the total. A block
// belongs to the function that its first statement is in.
func writeCoverFuncs(w *bytes.Buffer, p *coverProfile) error {
	var tw table
	var total coverShare
	list := p.sorted()
	for i := 0; i < len(list); {
		file := list[i].File
		funcs, err := coverFuncs(file)
		if err != nil {
			return err
		}
		for ; i < len(list) && list[i].File == file; i++ {
			b := list[i]
			total.count(p.Blocks[b])
			for k := range funcs {
				f := &funcs[k]
				if (b.Line > f.Line || b.Line == f.Line && b.Col >= f.Col) && (b.Line < f.EndLine || b.Line == f.EndLine && b.Col < f.EndCol) {
					f.share.count(p.Blocks[b])
					break
				}
			}
		}
		for _, f := range funcs {
			if f.share.all > 0 {
				tw.printf("%s:%d:\t%s\t%s of statements\n", file, f.Line, f.Name, f.share)
			}
		}
	}
	tw.printf("total:\t\t%s of statements\n", total)
	tw.writeTo(w)
	return nil
}

// coverFuncs reads the functions of the file that a profile names. It fails
// with CoverSourceNotFound when the file is neither of the library nor of the
// module of the current directory, and with the tags of reading it.
func coverFuncs(name string) ([]coverFunc, error) {
	content, err := coverSource(name)
	if err != nil {
		return nil, err
	}
	file := &source.File{Name: name, Content: content}
	set := source.NewSet()
	set.Add(file)
	var diags source.Diagnostics
	f := parser.ParseFile(file, &diags)
	var funcs []coverFunc
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		from, to := set.Position(fd.Pos()), set.Position(fd.End())
		cf := coverFunc{Name: fd.Name.Name, Line: from.Line, Col: from.Col, EndLine: to.Line, EndCol: to.Col}
		if fd.Recv != nil && len(fd.Recv.List) > 0 {
			cf.Name = receiverName(fd.Recv.List[0].Type) + "." + cf.Name
		}
		funcs = append(funcs, cf)
	}
	return funcs, nil
}

// receiverName is the name of the type of a receiver, without a star and
// type arguments.
func receiverName(t ast.Expr) string {
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return "?"
		}
	}
}

// coverSource returns the text of the file that a profile names: a file of
// the library ("std/...") from the library that the compiler carries, any
// other from the module of the current directory, whose import path it
// starts with.
func coverSource(name string) ([]byte, error) {
	if rest, ok := strings.CutPrefix(name, "std/"); ok {
		data, err := fs.ReadFile(std.FS, rest)
		if err != nil {
			return nil, errors.NewErr(tagCoverSourceNotFound, err).SetMetadata("file", name)
		}
		return data, nil
	}
	set := source.NewSet()
	var diags source.Diagnostics
	mod, err := build.FindModule(".", set, &diags)
	if err != nil {
		return nil, err
	}
	rest, ok := strings.CutPrefix(name, mod.Path+"/")
	if !ok || path.Clean(rest) != rest || strings.HasPrefix(rest, "../") {
		return nil, errors.New(tagCoverSourceNotFound, "the file is not of the library, nor of the module of the current directory", "file", name, "module", mod.Path)
	}
	data, err := os.ReadFile(filepath.Join(mod.Dir, filepath.FromSlash(rest)))
	if err != nil {
		return nil, errors.NewErr(tagCoverSourceNotFound, err).SetMetadata("file", name)
	}
	return data, nil
}

// withCoverLine returns the report of a package of tests with the line of
// coverLine before its last line.
func withCoverLine(report, line string) string {
	body := strings.TrimSuffix(report, "\n")
	at := strings.LastIndexByte(body, '\n') + 1
	if body == "" {
		return line
	}
	return report[:at] + line + report[at:]
}

const (
	tagCoverUsage           = "CoverUsage"
	tagCoverProfileRead     = "CoverProfileRead"
	tagCoverProfileMode     = "CoverProfileMode"
	tagCoverProfileLine     = "CoverProfileLine"
	tagCoverModeMismatch    = "CoverModeMismatch"
	tagCoverProfileMismatch = "CoverProfileMismatch"
	tagCoverSourceNotFound  = "CoverSourceNotFound"
	tagCoverMode            = "CoverMode"
)

// A table is text in columns, as text/tabwriter writes it with a padding of one
// space: the cells of a row are separated by tabs, each cell but the last of a
// row is as wide as the widest of its column and one space more.
type table struct{ rows [][]string }

// printf adds the row that format makes of args.
func (t *table) printf(format string, args ...any) {
	t.rows = append(t.rows, strings.Split(strings.TrimSuffix(fmt.Sprintf(format, args...), "\n"), "\t"))
}

// writeTo writes the rows to b.
func (t *table) writeTo(b *bytes.Buffer) {
	var widths []int
	for _, row := range t.rows {
		for i, cell := range row[:len(row)-1] {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	for _, row := range t.rows {
		for i, cell := range row[:len(row)-1] {
			b.WriteString(cell)
			b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+1))
		}
		b.WriteString(row[len(row)-1])
		b.WriteString("\n")
	}
}
