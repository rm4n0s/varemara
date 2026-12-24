// Command mutants changes the Go code of a package one place at a time and says
// which changes no test notices (SPEC §22.7).
//
//	mutants -test '<command>' [flags] <package>...
//
// A package is a directory of the module, internal/asm, or with those below it,
// internal/native/... . Its files are changed, but for the tests and the files that
// a program wrote: a comparison becomes its opposite and its neighbour (< becomes >=
// and <=), an operator another one, a number the one above and below it, a
// condition true and false, a return gives zero values, and a statement is taken
// out. Each change has a number, which stays the same while the file does.
//
// A mutant runs in a copy of the module: it is built, and then the command runs
// there, by "sh -c". The mutant is killed when the command fails, and alive when it
// ends with 0. $MUTANT_FILE is the file that is changed, and empty when the command
// runs without a change. One whose command does not end in time counts as killed, with
// a note; a reviewed one stays reviewed, since no test noticed it. A change that does
// not build is no mutant and is not counted.
//
//	-root DIR     the module (.)
//	-only PATTERN the files with such a name only ('macho*.go'); the floor is that of the package
//	-sample N     every N-th change only
//	-jobs N       so many at once, each in a copy of its own (2)
//	-timeout D    the time for the command (five times what it takes without a change)
//	-work DIR     where the copies are made (the directory for temporary files)
//	-table FILE   the table with the floors and the reviewed mutants: MUTATION.md
//	-record       write the numbers into the table; not with -sample or -only
//	-commit NAME  what the numbers are recorded for
//	-alive FILE   write the mutants that are alive there
//	-log FILE     write each verdict there as it comes; the ones that it has already,
//	              for files that are the same, are taken from it
//	-again        run those that are alive in the log again, and those whose command
//	              did not end in time, as on a machine with other work
//	-list         print the changes and run nothing
//
// The exit code is 1 when the share of the killed ones is below the floor of the
// table, and 2 when mutants cannot do its work.
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/rm4n0s/errors"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code, err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mutants:", err)
		if e, ok := errors.FromError(err); ok && e.Metadata["output"] != nil {
			fmt.Fprintln(os.Stderr, e.Metadata["output"])
		}
	}
	os.Exit(code)
}

// The exit codes.
const (
	exitOK    = 0
	exitBelow = 1
	exitError = 2
)

// options are the flags of the command.
type options struct {
	root, test, work, table, commit, alive, log, only string
	sample, jobs                                      int
	timeout                                           time.Duration
	record, again, list                               bool
	packages                                          []string
}

func parseFlags(args []string, stderr io.Writer) (*options, error) {
	o := &options{}
	flags := flag.NewFlagSet("mutants", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&o.root, "root", ".", "the module")
	flags.StringVar(&o.test, "test", "", "the command that runs the tests")
	flags.StringVar(&o.work, "work", "", "where the copies are made")
	flags.StringVar(&o.table, "table", "", "the table with the floors and the reviewed mutants")
	flags.StringVar(&o.commit, "commit", "", "what the numbers are recorded for")
	flags.StringVar(&o.alive, "alive", "", "the file for the mutants that are alive")
	flags.StringVar(&o.log, "log", "", "the file for the verdicts")
	flags.StringVar(&o.only, "only", "", "the files with a name of this pattern only")
	flags.IntVar(&o.sample, "sample", 1, "every so many changes one")
	flags.IntVar(&o.jobs, "jobs", 2, "how many at once")
	flags.DurationVar(&o.timeout, "timeout", 0, "the time for the command")
	flags.BoolVar(&o.record, "record", false, "write the numbers into the table")
	flags.BoolVar(&o.again, "again", false, "run the ones that are alive or slow in the log again")
	flags.BoolVar(&o.list, "list", false, "print the changes and run nothing")
	if err := flags.Parse(args); err != nil {
		return nil, errors.NewErr(tagUsage, err)
	}
	o.packages = flags.Args()
	switch {
	case len(o.packages) == 0:
		return nil, errors.New(tagUsage, "name a package, such as internal/asm")
	case o.test == "" && !o.list:
		return nil, errors.New(tagUsage, "-test names the command that runs the tests")
	case o.sample < 1 || o.jobs < 1:
		return nil, errors.New(tagUsage, "-sample and -jobs are 1 or more")
	case o.record && (o.sample > 1 || o.only != "" || o.table == ""):
		return nil, errors.New(tagUsage, "-record needs -table, and all of the mutants")
	}
	if _, err := path.Match(o.only, ""); err != nil {
		return nil, errors.NewErr(tagUsage, err).SetMetadata("only", o.only)
	}
	return o, nil
}

// run does the work of the command and returns its exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	o, err := parseFlags(args, stderr)
	if err != nil {
		return exitError, err
	}
	mutants, sources, err := collect(o.root, o.packages)
	if err != nil {
		return exitError, err
	}
	var t table
	if o.table != "" {
		if t, err = readTable(o.table); err != nil {
			return exitError, err
		}
	}
	reviewed, err := t.reviewedOf(mutants)
	if err != nil {
		return exitError, err
	}
	if o.only != "" {
		// Here and not in collect: the reviews of the other files are right too.
		mutants = slices.DeleteFunc(mutants, func(m *mutant) bool {
			same, err := path.Match(o.only, path.Base(m.file))
			return err != nil || !same
		})
		if len(mutants) == 0 {
			return exitError, errors.New(tagNoMutants, "no file of the packages with such a name has anything to change", "only", o.only)
		}
	}
	if o.sample > 1 {
		var some []*mutant
		for i := 0; i < len(mutants); i += o.sample {
			some = append(some, mutants[i])
		}
		mutants = some
	}
	if o.list {
		for _, m := range mutants {
			if _, err := fmt.Fprintln(stdout, describe(m, sources)); err != nil {
				return exitError, errors.NewErr(tagPrintFailed, err)
			}
		}
		return exitOK, nil
	}
	verdicts, err := runAll(ctx, o, mutants, sources, stderr)
	if err != nil {
		return exitError, err
	}
	name := strings.TrimSuffix(o.packages[0], "/...")
	c := count(mutants, verdicts, reviewed)
	if o.alive != "" {
		var b strings.Builder
		for _, m := range c.aliveOnes {
			b.WriteString(describe(m, sources) + "\n")
		}
		if err := os.WriteFile(o.alive, []byte(b.String()), 0o644); err != nil {
			return exitError, errors.NewErr(tagAliveWriteFailed, err).SetMetadata("file", o.alive)
		}
	}
	if o.record {
		if err := t.record(o.table, name, o.commit, c); err != nil {
			return exitError, err
		}
	}
	floor, hasFloor := t.floors[name]
	if err := c.print(stdout, floor, hasFloor); err != nil {
		return exitError, err
	}
	if hasFloor && c.share() < float64(floor) {
		return exitBelow, nil
	}
	return exitOK, nil
}

// collect returns the changes of every file of the packages, and the files.
func collect(root string, packages []string) ([]*mutant, map[string][]byte, error) {
	var files []string
	for _, p := range packages {
		dir, below := strings.CutSuffix(p, "/...")
		top := filepath.Join(root, filepath.FromSlash(dir))
		err := filepath.WalkDir(top, func(file string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && file != top && (!below || d.Name() == "testdata"):
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go"):
				return nil
			}
			rel, err := filepath.Rel(root, file)
			if err == nil && !slices.Contains(files, filepath.ToSlash(rel)) {
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return nil, nil, errors.NewErr(tagWalkFailed, err).SetMetadata("package", p)
		}
	}
	var all []*mutant
	sources := map[string][]byte{}
	for _, f := range files {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			return nil, nil, errors.NewErr(tagSourceReadFailed, err).SetMetadata("file", f)
		}
		if generated(src) {
			continue
		}
		list, err := mutantsOf(f, src)
		if err != nil {
			return nil, nil, err
		}
		sources[f] = src
		all = append(all, list...)
	}
	if len(all) == 0 {
		return nil, nil, errors.New(tagNoMutants, "the packages have nothing to change", "packages", strings.Join(packages, " "))
	}
	return all, sources, nil
}

// describe returns the line that a person reads about a mutant.
func describe(m *mutant, sources map[string][]byte) string {
	src := sources[m.file]
	start := strings.LastIndexByte(string(src[:m.from]), '\n') + 1
	line, _, _ := strings.Cut(string(src[start:]), "\n")
	return fmt.Sprintf("%s:%d: %s: %s", m.name(), m.line, m.what, strings.TrimSpace(line))
}

// runAll runs the mutants that the log has no verdict of.
func runAll(ctx context.Context, o *options, mutants []*mutant, sources map[string][]byte, stderr io.Writer) (map[*mutant]verdict, error) {
	sums := map[string]string{}
	for f, src := range sources {
		sums[f] = fmt.Sprintf("%x", sha256.Sum256(src))[:16]
	}
	verdicts := map[*mutant]verdict{}
	var log *os.File
	if o.log != "" {
		known, err := readLog(o.log)
		if err != nil {
			return nil, err
		}
		for _, m := range mutants {
			if v := known[m.name()+" "+sums[m.file]]; v != "" && (v != alive && v != slow || !o.again) {
				verdicts[m] = v
			}
		}
		if log, err = os.OpenFile(o.log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err != nil {
			return nil, errors.NewErr(tagLogOpenFailed, err).SetMetadata("file", o.log)
		}
		defer func() { _ = log.Close() }()
	}
	var left []*mutant
	for _, m := range mutants {
		if verdicts[m] == "" {
			left = append(left, m)
		}
	}
	var packages []string
	for _, m := range mutants {
		if dir := path.Dir(m.file); !slices.Contains(packages, dir) {
			packages = append(packages, dir)
		}
	}
	root, err := filepath.Abs(o.root)
	if err != nil {
		return nil, errors.NewErr(tagRootFailed, err).SetMetadata("root", o.root)
	}
	work := o.work
	if work == "" {
		work = os.TempDir()
	}
	if work, err = filepath.Abs(work); err != nil {
		return nil, errors.NewErr(tagRootFailed, err).SetMetadata("root", o.work)
	}
	r := &runner{root: root, packages: packages, work: work, test: o.test, limit: o.timeout}
	n := 0
	err = r.run(ctx, left, o.jobs, func(m *mutant, v verdict) error {
		verdicts[m] = v
		if n++; n%50 == 0 {
			_, _ = fmt.Fprintf(stderr, "mutants: %d of %d\n", n, len(left))
		}
		if log == nil {
			return nil
		}
		if _, err := fmt.Fprintf(log, "%s\t%s\t%s\n", m.name(), sums[m.file], v); err != nil {
			return errors.NewErr(tagLogWriteFailed, err).SetMetadata("file", o.log)
		}
		return nil
	})
	return verdicts, err
}

// readLog returns the verdicts of a log by the name of the mutant and the sum of
// its file. The last one counts.
func readLog(name string) (map[string]verdict, error) {
	known := map[string]verdict{}
	if info, err := os.Stat(name); err == nil && info.Mode()&fs.ModeDevice != 0 {
		return known, nil // a terminal has nothing to read
	}
	data, err := os.ReadFile(name)
	if os.IsNotExist(err) {
		return known, nil
	}
	if err != nil {
		return nil, errors.NewErr(tagLogReadFailed, err).SetMetadata("file", name)
	}
	for line := range strings.Lines(string(data)) {
		if f := strings.Split(strings.TrimSuffix(line, "\n"), "\t"); len(f) == 3 && strings.HasSuffix(line, "\n") {
			known[f[0]+" "+f[1]] = verdict(f[2])
		}
	}
	return known, nil
}

// counts are the numbers of the report.
type counts struct {
	mutants, killed, slow, reviewed int
	aliveOnes                       []*mutant // without the reviewed ones
	needless                        []*mutant // reviewed ones that a test kills
	unsure                          []*mutant // reviewed ones whose tests did not end in time
}

func count(mutants []*mutant, verdicts map[*mutant]verdict, reviewed map[string]string) *counts {
	c := &counts{}
	for _, m := range mutants {
		v := verdicts[m]
		if v == notBuilt {
			continue
		}
		c.mutants++
		_, isReviewed := reviewed[m.name()]
		switch {
		case v == alive && isReviewed:
			c.reviewed++
		case v == slow && isReviewed:
			c.reviewed++
			c.unsure = append(c.unsure, m)
		case v == alive:
			c.aliveOnes = append(c.aliveOnes, m)
		default:
			c.killed++
			if v == slow {
				c.slow++
			}
			if isReviewed {
				c.needless = append(c.needless, m)
			}
		}
	}
	return c
}

// share is the share of the killed ones of those that count, in percent.
func (c *counts) share() float64 {
	if c.mutants == c.reviewed {
		return 100
	}
	return 100 * float64(c.killed) / float64(c.mutants-c.reviewed)
}

func (c *counts) print(w io.Writer, floor int, hasFloor bool) error {
	b := bufio.NewWriter(w)
	_, _ = fmt.Fprintf(b, "mutants: %d   killed: %d   alive: %d   the same program, by review: %d\n", c.mutants, c.killed, len(c.aliveOnes), c.reviewed)
	_, _ = fmt.Fprintf(b, "killed: %.1f%% of %d", c.share(), c.mutants-c.reviewed)
	if hasFloor {
		_, _ = fmt.Fprintf(b, " (floor: %d%%)", floor)
	}
	_, _ = fmt.Fprintln(b)
	if c.slow > 0 {
		_, _ = fmt.Fprintf(b, "of the killed, %d whose tests did not end in time\n", c.slow)
	}
	for _, m := range c.needless {
		_, _ = fmt.Fprintf(b, "%s is in the list of the reviewed ones, and a test kills it\n", m.name())
	}
	for _, m := range c.unsure {
		_, _ = fmt.Fprintf(b, "%s is in the list of the reviewed ones, and its tests did not end in time: -again runs it again\n", m.name())
	}
	if err := b.Flush(); err != nil {
		return errors.NewErr(tagPrintFailed, err)
	}
	return nil
}

// A table is what MUTATION.md says: the floor of each package in the table under
// "## Results", and the reviewed mutants in the one under "## Taken out of the
// count".
type table struct {
	text     string
	floors   map[string]int
	reviewed []review
}

// A review is a mutant that no program can show, as a person has found.
type review struct {
	name string // internal/asm/parse.go#12
	what string // what it changes, so that a number that has moved is noticed
}

const (
	resultsHead  = "## Results"
	reviewedHead = "## Taken out of the count"
)

// rows returns the rows of the table under a heading, without its first two lines,
// each as its cells.
func rows(text, head string) [][]string {
	_, section, _ := strings.Cut(text, "\n"+head+"\n")
	section, _, _ = strings.Cut(section, "\n## ")
	var list [][]string
	for line := range strings.Lines(section) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(strings.ReplaceAll(line, `\|`, "\x00"), "|"), "|")
		for i, c := range cells {
			cells[i] = strings.Trim(strings.ReplaceAll(strings.TrimSpace(c), "\x00", "|"), "`")
		}
		list = append(list, cells)
	}
	if len(list) < 2 {
		return nil
	}
	return list[2:]
}

func readTable(name string) (table, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return table{}, errors.NewErr(tagTableReadFailed, err).SetMetadata("file", name)
	}
	t := table{text: string(data), floors: map[string]int{}}
	for _, cells := range rows(t.text, resultsHead) {
		if len(cells) != 8 {
			return table{}, errors.New(tagBadTable, "a row of the results has not eight cells", "file", name, "row", strings.Join(cells, " | "))
		}
		floor, err := strconv.Atoi(strings.TrimSuffix(cells[1], "%"))
		if err != nil {
			return table{}, errors.NewErr(tagBadTable, err).SetMetadata("file", name, "row", strings.Join(cells, " | "))
		}
		t.floors[cells[0]] = floor
	}
	for _, cells := range rows(t.text, reviewedHead) {
		if len(cells) != 3 || cells[2] == "" {
			return table{}, errors.New(tagBadTable, "a reviewed mutant has its name, its change and its reason", "file", name, "row", strings.Join(cells, " | "))
		}
		t.reviewed = append(t.reviewed, review{cells[0], cells[1]})
	}
	return t, nil
}

// reviewedOf returns the reviewed mutants that are among the changes. One whose
// number names another change now is an error: the file has changed since the
// review.
func (t *table) reviewedOf(mutants []*mutant) (map[string]string, error) {
	byName, files := map[string]*mutant{}, map[string]bool{}
	for _, m := range mutants {
		byName[m.name()] = m
		files[m.file] = true
	}
	reviewed := map[string]string{}
	for _, r := range t.reviewed {
		file, _, _ := strings.Cut(r.name, "#")
		if !files[file] {
			continue
		}
		if m := byName[r.name]; m == nil || m.what != r.what {
			now := "nothing"
			if m != nil {
				now = m.what
			}
			return nil, errors.New(tagOldReview, "a reviewed mutant is another change now", "mutant", r.name, "reviewed", r.what, "now", now)
		}
		reviewed[r.name] = r.what
	}
	return reviewed, nil
}

// record writes the numbers of a package into its row of the results. The floor
// only goes up: to 90, once the share is there, or to the share rounded down
// (docs/IMPLEMENTATION.md, rule 7 of M27 to M33).
func (t *table) record(file, name, commit string, c *counts) error {
	floor := max(t.floors[name], min(90, int(c.share())))
	row := fmt.Sprintf("| `%s` | %d%% | %s | %s | %d | %d | %d | %d |", name, floor, commit, time.Now().Format(time.DateOnly), c.mutants, c.killed, len(c.aliveOnes), c.reviewed)
	lines := strings.Split(t.text, "\n")
	at := slices.Index(lines, resultsHead)
	if at < 0 {
		return errors.New(tagBadTable, "the document has no heading for the results", "file", file, "heading", resultsHead)
	}
	last := -1
	for i := at + 1; i < len(lines) && !strings.HasPrefix(lines[i], "## "); i++ {
		if strings.HasPrefix(lines[i], "| `"+name+"` |") {
			lines[i] = row
			last = -1
			at = -1
			break
		}
		if strings.HasPrefix(lines[i], "|") {
			last = i
		}
	}
	if at >= 0 {
		if last < 0 {
			return errors.New(tagBadTable, "there is no table under the heading for the results", "file", file, "heading", resultsHead)
		}
		lines = slices.Insert(lines, last+1, row)
	}
	t.text = strings.Join(lines, "\n")
	t.floors[name] = floor
	if err := os.WriteFile(file, []byte(t.text), 0o644); err != nil {
		return errors.NewErr(tagTableWriteFailed, err).SetMetadata("file", file)
	}
	return nil
}

const (
	tagUsage            = "Usage"
	tagPrintFailed      = "PrintFailed"
	tagAliveWriteFailed = "AliveWriteFailed"
	tagWalkFailed       = "WalkFailed"
	tagSourceReadFailed = "SourceReadFailed"
	tagNoMutants        = "NoMutants"
	tagLogOpenFailed    = "LogOpenFailed"
	tagLogReadFailed    = "LogReadFailed"
	tagLogWriteFailed   = "LogWriteFailed"
	tagRootFailed       = "RootFailed"
	tagTableReadFailed  = "TableReadFailed"
	tagTableWriteFailed = "TableWriteFailed"
	tagBadTable         = "BadTable"
	tagOldReview        = "OldReview"
)
