package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	stderrors "errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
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
var coverModes = []string{"statement", build.CoverDecision, build.CoverMCDC}

// coverFileVariable is the variable of the environment that names the file that
// a program with counters writes its profile to.
const coverFileVariable = "VAREMARA_COVER_FILE"

// A coverBlock is the place of what a counter counts in a profile: a run of
// statements, a decision, a case.
type coverBlock struct {
	File            string
	Line, Col       int
	EndLine, EndCol int
	Kind            string // "" for statements, or coverDecision, coverCase, coverNoCase
}

// The kinds of the lines of a profile that are no runs of statements.
const (
	coverDecision = "decision"
	coverCase     = "case"
	coverNoCase   = "nocase"
	coverMCDC     = "mcdc"
)

// less orders blocks by file, start, end and kind, as a profile has them.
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
	case b.EndCol != c.EndCol:
		return b.EndCol < c.EndCol
	}
	return b.Kind < c.Kind
}

// A coverCount is what a profile says of a block: the statements of a run
// and how often they ran; how often a decision was true (Count) and false; how
// often a case was taken, with the place of its switch.
type coverCount struct {
	Stmts                 int
	Count, False          uint64
	SwitchLine, SwitchCol int
	Conds                 []coverBlock // of an mcdc line: the places of the conditions; Count is the word of the ways taken
	Ways                  []string     // its ways, each the values of the conditions (T, F, -), ":" and the result; nil when the decision is not measured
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
		if !ok || b.Kind != "" && mode == "statement" || b.Kind == coverMCDC && mode != build.CoverMCDC {
			return nil, errors.New(tagCoverProfileLine, "a line of a profile is <file>:<line>.<col>,<line>.<col> and <statements> <count>, decision <true> <false>, case <line>.<col> <count> or nocase <line>.<col> <count>, the last three with -covermode decision", "file", name, "line", i+2, "text", line)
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
	// The name of a file may have blanks and colons: the place ends it that a
	// blank stands behind.
	m := coverLinePlace.FindStringSubmatch(line)
	if m == nil {
		return b, c, false
	}
	b.File = m[1]
	fields := append([]string{m[2]}, strings.Fields(m[3])...)
	if len(fields) == 5 && fields[1] == coverMCDC {
		if !parseMCDC(&c, fields[3], fields[4]) {
			return b, c, false
		}
		b.Kind = coverMCDC
		fields = []string{fields[0], fields[2], fields[2]}
	}
	if len(fields) == 4 {
		b.Kind = fields[1]
		fields = append(fields[:1], fields[2:]...)
	}
	if len(fields) != 3 {
		return b, c, false
	}
	start, end, _ := strings.Cut(fields[0], ",")
	var err [6]error
	b.Line, b.Col, err[0], err[1] = parsePlace(start)
	b.EndLine, b.EndCol, err[2], err[3] = parsePlace(end)
	switch b.Kind {
	case "":
		c.Stmts, err[4] = strconv.Atoi(fields[1])
		if c.Stmts < 1 {
			return b, c, false
		}
	case coverDecision:
		c.False, err[4] = strconv.ParseUint(fields[2], 10, 64)
		fields[2] = fields[1]
	case coverCase, coverNoCase:
		c.SwitchLine, c.SwitchCol, err[4], err[5] = parsePlace(fields[1])
	case coverMCDC:
		fields[2] = fields[1]
	default:
		return b, c, false
	}
	var cerr error
	c.Count, cerr = strconv.ParseUint(fields[2], 10, 64)
	for _, e := range append(err[:], cerr) {
		if e != nil {
			return b, c, false
		}
	}
	return b, c, b.isPlace()
}

// coverLinePlace takes the line of a block apart: the file, the place, and the rest.
var coverLinePlace = regexp.MustCompile(`^(.+):(\d+\.\d+,\d+\.\d+)( .*)$`)

// isPlace reports whether the block starts in a line and a column and does not end
// before it starts.
func (b coverBlock) isPlace() bool {
	return b.Line >= 1 && b.Col >= 1 && b.EndCol >= 1 && (b.EndLine > b.Line || b.EndLine == b.Line && b.EndCol >= b.Col)
}

// parseMCDC reads the conditions and the ways of an mcdc line: places
// "<line>.<col>,<line>.<col>" separated by ";", and ways separated by ";" or
// "-" for a decision that is not measured.
func parseMCDC(c *coverCount, conds, ways string) bool {
	for _, text := range strings.Split(conds, ";") {
		from, to, ok := strings.Cut(text, ",")
		if !ok {
			return false
		}
		var b coverBlock
		var err [4]error
		b.Line, b.Col, err[0], err[1] = parsePlace(from)
		b.EndLine, b.EndCol, err[2], err[3] = parsePlace(to)
		for _, e := range err {
			if e != nil {
				return false
			}
		}
		if !b.isPlace() {
			return false
		}
		c.Conds = append(c.Conds, b)
	}
	if ways == "-" {
		return true
	}
	c.Ways = strings.Split(ways, ";")
	if len(c.Ways) > 64 {
		return false
	}
	for _, w := range c.Ways {
		values, result, ok := strings.Cut(w, ":")
		if !ok || len(values) != len(c.Conds) || strings.Trim(values, "TF-") != "" || result != "T" && result != "F" {
			return false
		}
	}
	return true
}

// mcdcCovered returns, for each condition of an mcdc line, whether it was
// shown to decide alone (SPEC §22.3): two ways that were taken, in which the
// condition was evaluated and has two values, the result has two values, and
// every other condition is the same or was not evaluated in one of the two.
func mcdcCovered(c coverCount) []bool {
	covered := make([]bool, len(c.Conds))
	var taken []string
	for i, w := range c.Ways {
		if c.Count&(1<<uint(i)) != 0 {
			taken = append(taken, w)
		}
	}
	for k := range covered {
		for _, a := range taken {
			for _, b := range taken {
				if decidesAlone(a, b, k) {
					covered[k] = true
				}
			}
		}
	}
	return covered
}

// decidesAlone reports whether the ways a and b show the condition k to decide
// alone.
func decidesAlone(a, b string, k int) bool {
	va, ra, _ := strings.Cut(a, ":")
	vb, rb, _ := strings.Cut(b, ":")
	if ra == rb || va[k] == '-' || vb[k] == '-' || va[k] == vb[k] {
		return false
	}
	for j := range va {
		if j != k && va[j] != vb[j] && va[j] != '-' && vb[j] != '-' {
			return false
		}
	}
	return true
}

// parsePlace reads "<line>.<col>".
func parsePlace(text string) (line, col int, err1, err2 error) {
	l, c, _ := strings.Cut(text, ".")
	line, err1 = strconv.Atoi(l)
	col, err2 = strconv.Atoi(c)
	return line, col, err1, err2
}

// add adds the counts of q to p. It fails with CoverModeMismatch when the two
// were written in other modes, and with CoverProfileMismatch when a block has
// other statements, or another switch, in the two: they are not of the same
// program.
func (p *coverProfile) add(q *coverProfile, name string) error {
	if p.Mode != q.Mode {
		return errors.New(tagCoverModeMismatch, "profiles of different modes cannot be added up", "file", name, "mode", q.Mode, "before", p.Mode)
	}
	for b, c := range q.Blocks {
		have, ok := p.Blocks[b]
		if ok && (have.Stmts != c.Stmts || have.SwitchLine != c.SwitchLine || have.SwitchCol != c.SwitchCol) {
			return errors.New(tagCoverProfileMismatch, "a block has other statements or another switch than in the profiles before: they are not of the same source", "file", name, "block", formatCoverBlock(b))
		}
		if b.Kind == coverMCDC {
			if ok && strings.Join(have.Ways, ";") != strings.Join(c.Ways, ";") {
				return errors.New(tagCoverProfileMismatch, "a decision has other ways than in the profiles before: they are not of the same source", "file", name, "block", formatCoverBlock(b))
			}
			// The words of the ways taken are joined.
			c.Count |= have.Count
			p.Blocks[b] = c
			continue
		}
		c.Count += have.Count
		c.False += have.False
		p.Blocks[b] = c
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

// A coverShare counts what was covered and all of it.
type coverShare struct{ ran, all int }

// String writes the share as a percent with one decimal, "87.5%": 100% for
// nothing at all, of which nothing was left out.
func (s coverShare) String() string {
	if s.all == 0 {
		return "100.0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(s.ran)/float64(s.all))
}

// coverShares are the shares of a part of a profile: of its statements, of its
// decisions, and of their conditions (SPEC §22.3).
type coverShares struct{ stmts, decisions, conditions coverShare }

// sharesOf works out the shares of the blocks of p that keep says to: a run
// counts its statements; a decision counts once, covered when it was true and
// false; a switch counts once, covered when each of its cases was taken and,
// without default, the way past them all.
func sharesOf(p *coverProfile, keep func(coverBlock) bool) coverShares {
	var s coverShares
	type switchKey struct {
		file      string
		line, col int
	}
	switches := map[switchKey]bool{}
	for b, c := range p.Blocks {
		if !keep(b) {
			continue
		}
		switch b.Kind {
		case "":
			s.stmts.all += c.Stmts
			if c.Count > 0 {
				s.stmts.ran += c.Stmts
			}
		case coverDecision:
			s.decisions.all++
			if c.Count > 0 && c.False > 0 {
				s.decisions.ran++
			}
			// A decision of one condition has no mcdc line: its condition
			// is covered when the decision is.
			if p.Mode == build.CoverMCDC {
				if _, ways := p.Blocks[coverBlock{b.File, b.Line, b.Col, b.EndLine, b.EndCol, coverMCDC}]; !ways {
					s.conditions.all++
					if c.Count > 0 && c.False > 0 {
						s.conditions.ran++
					}
				}
			}
		case coverMCDC:
			s.conditions.all += len(c.Conds)
			for _, covered := range mcdcCovered(c) {
				if covered {
					s.conditions.ran++
				}
			}
		default:
			k := switchKey{b.File, c.SwitchLine, c.SwitchCol}
			covered, seen := switches[k]
			if !seen {
				covered = true
			}
			switches[k] = covered && c.Count > 0
		}
	}
	for _, covered := range switches {
		s.decisions.all++
		if covered {
			s.decisions.ran++
		}
	}
	return s
}

// text writes the shares as the line of a test has them: "75.0% of
// statements", and ", 50.0% of decisions" in the mode of decisions.
func (s coverShares) text(mode string) string {
	text := s.stmts.String() + " of statements"
	if mode != "statement" {
		text += ", " + s.decisions.String() + " of decisions"
	}
	if mode == build.CoverMCDC {
		text += ", " + s.conditions.String() + " of conditions (MC/DC)"
	}
	return text
}

// coverFiles returns the profiles that are there under the name that
// -coverprofile gave: the file itself, or, for a name with "%p", which every
// process writes its number for (std/runtime, cover_hosted.vare), the files with
// a number in that place, sorted.
func coverFiles(name string) []string {
	dir, base := filepath.Split(name)
	before, after, each := strings.Cut(base, "%p")
	if !each {
		if _, err := os.Stat(name); err != nil {
			return nil
		}
		return []string{name}
	}
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // no profile was written there
	}
	var files []string
	for _, e := range entries {
		number, ok := strings.CutPrefix(e.Name(), before)
		if ok {
			number, ok = strings.CutSuffix(number, after)
		}
		if _, err := strconv.ParseUint(number, 10, 32); ok && err == nil {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}

// coverLine is the line that "varemara test -cover" prints for the profile
// in the files given: "coverage: 87.5% of statements", or "coverage: [no
// statements]" for a package that has none, as Go's.
func coverLine(names []string) (string, error) {
	p, err := readCoverProfiles(names)
	if err != nil {
		return "", err
	}
	s := sharesOf(p, func(coverBlock) bool { return true })
	if s.stmts.all == 0 {
		return "coverage: [no statements]\n", nil
	}
	return "coverage: " + s.text(p.Mode) + "\n", nil
}

// coverUsage is the usage of the command cover.
const coverUsage = "usage: varemara cover [-func | -uncovered] <profile>... | varemara cover -raw <bytes> <executable>"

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
	raw := fl.Bool("raw", false, "")
	if err := fl.Parse(args); err != nil {
		return exitError, errors.NewErr(tagCoverUsage, err).SetMetadata("command", "cover")
	}
	if *raw {
		if fl.NArg() != 2 || *funcs || *uncovered {
			return exitError, errors.New(tagCoverUsage, coverUsage, "command", "cover")
		}
		if err := coverRaw(stdout, fl.Arg(0), fl.Arg(1)); err != nil {
			return exitError, err
		}
		return exitOK, nil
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
		if err := writeUncovered(&out, p); err != nil {
			return exitError, err
		}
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

// writeCoverFiles writes the shares of each file, and of all.
func writeCoverFiles(w *bytes.Buffer, p *coverProfile) {
	var tw table
	files := map[string]bool{}
	var names []string
	for b := range p.Blocks {
		if !files[b.File] {
			files[b.File] = true
			names = append(names, b.File)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		s := sharesOf(p, func(b coverBlock) bool { return b.File == name })
		tw.printf("%s:\t%s\n", name, s.text(p.Mode))
	}
	tw.printf("total:\t%s\n", sharesOf(p, func(coverBlock) bool { return true }).text(p.Mode))
	tw.writeTo(w)
}

// writeUncovered writes each block that never ran, each decision that was
// never true or never false, and each case that was never taken, as a
// diagnostic is written. The text of a decision and of a case is read from
// its source (coverSource).
func writeUncovered(w *bytes.Buffer, p *coverProfile) error {
	sources := map[string][]string{}
	text := func(b coverBlock) (string, error) {
		lines, ok := sources[b.File]
		if !ok {
			data, err := coverSource(b.File)
			if err != nil {
				return "", err
			}
			lines = strings.Split(string(data), "\n")
			sources[b.File] = lines
		}
		return sourceText(lines, b), nil
	}
	for _, b := range p.sorted() {
		c := p.Blocks[b]
		var says []string
		switch {
		case b.Kind == "" && c.Count == 0:
			what := "statements never ran"
			if c.Stmts == 1 {
				what = "statement never ran"
			}
			line := fmt.Sprintf("%s:%d:%d: %d %s\n", b.File, b.Line, b.Col, c.Stmts, what)
			w.WriteString(line)
			continue
		case b.Kind == coverDecision:
			if c.Count == 0 {
				says = append(says, "decision was never true")
			}
			if c.False == 0 {
				says = append(says, "decision was never false")
			}
		case (b.Kind == coverCase || b.Kind == coverNoCase) && c.Count == 0:
			says = append(says, "case was never taken")
		case b.Kind == coverMCDC && c.Ways == nil:
			line := fmt.Sprintf("%s:%d:%d: not measured: %d conditions\n", b.File, b.Line, b.Col, len(c.Conds))
			w.WriteString(line)
			continue
		case b.Kind == coverMCDC:
			for k, covered := range mcdcCovered(c) {
				if covered {
					continue
				}
				cond := c.Conds[k]
				cond.File = b.File
				t, err := text(cond)
				if err != nil {
					return err
				}
				line := fmt.Sprintf("%s:%d:%d: condition %d of %d was not shown to decide alone: %s\n", b.File, cond.Line, cond.Col, k+1, len(c.Conds), t)
				w.WriteString(line)
			}
			continue
		}
		for _, say := range says {
			t, err := text(b)
			if err != nil {
				return err
			}
			if b.Kind == coverNoCase {
				t = "no case of " + t
			}
			line := fmt.Sprintf("%s:%d:%d: %s: %s\n", b.File, b.Line, b.Col, say, t)
			w.WriteString(line)
		}
	}
	return nil
}

// sourceText returns the text of the source from the start of the block to
// its end, its lines joined by a space.
func sourceText(lines []string, b coverBlock) string {
	if b.Line > len(lines) || b.EndLine > len(lines) {
		return "?"
	}
	var parts []string
	for n := b.Line; n <= b.EndLine; n++ {
		line := lines[n-1]
		from, to := 0, len(line)
		if n == b.Line {
			from = min(b.Col-1, len(line))
		}
		if n == b.EndLine {
			to = min(b.EndCol-1, len(line))
		}
		if from < to {
			parts = append(parts, strings.TrimSpace(line[from:to]))
		}
	}
	return strings.Join(parts, " ")
}

// A coverFunc is a function of a source file: its name and where it stands.
type coverFunc struct {
	Name                       string
	Line, Col, EndLine, EndCol int
}

// holds reports whether the block starts in the function.
func (f coverFunc) holds(b coverBlock) bool {
	return (b.Line > f.Line || b.Line == f.Line && b.Col >= f.Col) && (b.Line < f.EndLine || b.Line == f.EndLine && b.Col < f.EndCol)
}

// writeCoverFuncs writes the shares of each function, and of all. A block
// belongs to the function that it starts in.
func writeCoverFuncs(w *bytes.Buffer, p *coverProfile) error {
	var tw table
	var files []string
	for _, b := range p.sorted() {
		if len(files) == 0 || files[len(files)-1] != b.File {
			files = append(files, b.File)
		}
	}
	for _, file := range files {
		funcs, err := coverFuncs(file)
		if err != nil {
			return err
		}
		for _, f := range funcs {
			in := false
			s := sharesOf(p, func(b coverBlock) bool {
				ok := b.File == file && f.holds(b)
				in = in || ok
				return ok
			})
			if in {
				tw.printf("%s:%d:\t%s\t%s\n", file, f.Line, f.Name, s.text(p.Mode))
			}
		}
	}
	tw.printf("total:\t\t%s\n", sharesOf(p, func(coverBlock) bool { return true }).text(p.Mode))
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
	tagCoverRawRead         = "CoverRawRead"
	tagCoverRawSymbol       = "CoverRawSymbol"
	tagCoverRawSize         = "CoverRawSize"
	tagCoverRawAddress      = "CoverRawAddress"
)

// coverRaw makes the profile of a freestanding program from the bytes that it
// sent out, which are in the file raw, and from its executable (SPEC §22.3):
// the counters, a word of 64 bits each with its lowest byte first, in the
// order of the table that the executable has at the symbol vr_cover_table,
// with the mode at vr_cover_mode and as many counters as lie between
// vr_cover_start and vr_cover_end. It writes the profile as a program on a
// system writes it. It fails with CoverRawRead when a file cannot be read,
// with CoverRawSymbol when the executable lacks a symbol (it was built without
// -cover), with CoverRawSize when the bytes are not as many as the counters,
// and with CoverRawAddress for an address that no section of the executable
// has.
func coverRaw(w io.Writer, raw, executable string) error {
	counts, err := os.ReadFile(raw)
	if err != nil {
		return errors.NewErr(tagCoverRawRead, err).SetMetadata("file", raw)
	}
	f, err := elf.Open(executable)
	if err != nil {
		return errors.NewErr(tagCoverRawRead, err).SetMetadata("file", executable)
	}
	defer func() { _ = f.Close() }()
	// An executable without a table of symbols has none of the counters.
	syms, err := f.Symbols()
	if err != nil && !stderrors.Is(err, elf.ErrNoSymbols) {
		return errors.NewErr(tagCoverRawRead, err).SetMetadata("file", executable)
	}
	at := map[string]uint64{}
	for _, s := range syms {
		at[s.Name] = s.Value
	}
	for _, name := range []string{lower.CoverStart, lower.CoverEnd, lower.CoverTable, lower.CoverMode} {
		if _, ok := at[name]; !ok {
			return errors.New(tagCoverRawSymbol, "the executable has no symbol "+name+": it was not built with -cover", "file", executable)
		}
	}
	n := (at[lower.CoverEnd] - at[lower.CoverStart]) / 8
	if uint64(len(counts)) != 8*n {
		return errors.New(tagCoverRawSize, "the bytes are not the counters of the executable, 8 bytes each", "file", raw, "bytes", len(counts), "counters", n)
	}
	read := func(addr, size uint64) ([]byte, bool) {
		for _, s := range f.Sections {
			if s.Flags&elf.SHF_ALLOC == 0 || s.Type == elf.SHT_NOBITS || addr < s.Addr || addr+size > s.Addr+s.Size {
				continue
			}
			data, err := s.Data()
			if err != nil {
				return nil, false
			}
			return data[addr-s.Addr : addr-s.Addr+size], true
		}
		return nil, false
	}
	profile, err := rawProfile(counts, at, read)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(w, profile); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

// rawProfile makes the profile of coverRaw from the counters, the addresses
// of the symbols, and read, which returns the bytes of the executable at an
// address. It fails with CoverRawAddress when read has none.
func rawProfile(counts []byte, at map[string]uint64, read func(addr, size uint64) ([]byte, bool)) (string, error) {
	n := uint64(len(counts)) / 8
	word := func(b []byte, i int) uint64 { return binary.LittleEndian.Uint64(b[8*i:]) }
	str := func(b []byte, i int) (string, bool) {
		if word(b, i+1) == 0 {
			return "", true
		}
		text, ok := read(word(b, i), word(b, i+1))
		return string(text), ok
	}
	// An entry of the table: the file, eight ints, the text (lower.CoverPos).
	const entry = 8 * 12
	table, ok := read(at[lower.CoverTable], n*entry)
	mode, okMode := read(at[lower.CoverMode], 8)
	if !ok || !okMode || word(mode, 0) >= uint64(len(coverModes)) {
		return "", errors.New(tagCoverRawAddress, "the table of the counters is in no section of the executable", "table", at[lower.CoverTable])
	}
	var out bytes.Buffer
	out.WriteString("mode: " + coverModes[word(mode, 0)] + "\n")
	for i := uint64(0); i < n; i++ {
		e := table[i*entry : (i+1)*entry]
		file, ok1 := str(e, 0)
		text, ok2 := str(e, 10)
		if !ok1 || !ok2 {
			return "", errors.New(tagCoverRawAddress, "a text of the table of the counters is in no section of the executable", "counter", i)
		}
		fmt.Fprintf(&out, "%s:%d.%d,%d.%d", file, word(e, 2), word(e, 3), word(e, 4), word(e, 5))
		count := word(counts, int(i))
		switch word(e, 7) {
		case uint64(lower.CoverTrue):
			fmt.Fprintf(&out, " decision %d %d\n", count, word(counts, int(i)+1))
			i++
			continue
		case uint64(lower.CoverCase):
			fmt.Fprintf(&out, " case %d.%d", word(e, 8), word(e, 9))
		case uint64(lower.CoverNoCase):
			fmt.Fprintf(&out, " nocase %d.%d", word(e, 8), word(e, 9))
		case uint64(lower.CoverMCDC):
			fmt.Fprintf(&out, " mcdc %d %s\n", count, text)
			continue
		default:
			fmt.Fprintf(&out, " %d", word(e, 6))
		}
		fmt.Fprintf(&out, " %d\n", count)
	}
	return out.String(), nil
}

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
