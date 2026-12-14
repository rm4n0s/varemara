package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
)

// cantLockFile is the file beside a package that holds the trees of the
// functions that were locked (SPEC §15, §26.10).
const cantLockFile = "cant.lock"

// cantLockComment starts a file that -lock makes.
const cantLockComment = "# varemara cant -lock wrote this file. varemara cant -check and varemara test compare it.\n\n"

// A lockPart is the part of cant.lock for one function: "== " and its name,
// its tree, and one empty line.
type lockPart struct {
	name string
	tree string // the lines of the tree, without the newline behind the last
	raw  string // the part as the file has it, which is written back as it is
}

// A cantLock is cant.lock as it was read. What was not touched is written
// back byte for byte: the text before the first part (the comment) and the
// text of each part.
type cantLock struct {
	header string
	parts  []lockPart
}

// newCantLock is the file of a package that has none yet.
func newCantLock() *cantLock { return &cantLock{header: cantLockComment} }

// String is the text of the file.
func (l *cantLock) String() string {
	var sb strings.Builder
	sb.WriteString(l.header)
	for _, p := range l.parts {
		sb.WriteString(p.raw)
	}
	return sb.String()
}

// set puts the tree of the function name into the file: the part of that
// name is written again where it is, and a new part stands in front of the
// first part with a name that is greater, as the bytes of the names are
// ordered. The other parts are not touched, but for an empty line that the
// part before a new one is given when it has none, and the newline that
// the comment at the start is given when it has none.
func (l *cantLock) set(name, tree string) {
	part := lockPart{name: name, tree: tree, raw: "== " + name + "\n" + tree + "\n\n"}
	at := len(l.parts)
	for i, p := range l.parts {
		if p.name == name {
			l.parts[i] = part
			return
		}
		if p.name > name && at == len(l.parts) {
			at = i
		}
	}
	if at == 0 && l.header != "" && !strings.HasSuffix(l.header, "\n") {
		l.header += "\n"
	}
	if at > 0 {
		prev := &l.parts[at-1]
		if !strings.HasSuffix(prev.raw, "\n") {
			prev.raw += "\n"
		}
		if !strings.HasSuffix(prev.raw, "\n\n") {
			prev.raw += "\n"
		}
	}
	l.parts = append(l.parts, lockPart{})
	copy(l.parts[at+1:], l.parts[at:])
	l.parts[at] = part
}

// readCantLock reads the cant.lock of the directory dir, with \r\n as \n. It returns nil
// and no error when the directory has none. It fails with the tag
// CantLockNoDir when the directory does not exist, with CantLockRead when
// the file cannot be read, and with CantLockMalformed for text before the
// first part that is no comment, a part without a name and a name twice,
// with the number of the line.
func readCantLock(dir string) (*cantLock, error) {
	file := filepath.Join(dir, cantLockFile)
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		// The file is missing, or the directory is.
		if _, serr := os.Stat(dir); serr != nil {
			return nil, errors.NewErr(tagCantLockNoDir, serr).SetMetadata("dir", dir)
		}
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewErr(tagCantLockRead, err).SetMetadata("file", file)
	}
	// A file with CRLF line ends is read as one with LF: the \r is no part
	// of a line, and what is written is written with \n (SPEC §26.10).
	lines := strings.SplitAfter(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	type start struct {
		name string
		at   int
	}
	var starts []start
	seen := map[string]bool{}
	for i, line := range lines {
		text := strings.TrimRight(line, "\r\n")
		if text == "==" || strings.HasPrefix(text, "== ") {
			name := strings.TrimSpace(strings.TrimPrefix(text, "=="))
			if name == "" {
				return nil, errors.New(tagCantLockMalformed, "a part has no name: it starts with == and the name of the function", "file", file, "line", i+1)
			}
			if seen[name] {
				return nil, errors.New(tagCantLockMalformed, "a function has two parts", "file", file, "line", i+1, "name", name)
			}
			seen[name] = true
			starts = append(starts, start{name, i})
			continue
		}
		if len(starts) == 0 && strings.TrimSpace(text) != "" && !strings.HasPrefix(text, "#") {
			return nil, errors.New(tagCantLockMalformed, "text before the first part that is no comment: a comment starts with #", "file", file, "line", i+1)
		}
	}
	lock := &cantLock{}
	end := len(lines)
	if len(starts) > 0 {
		end = starts[0].at
	}
	lock.header = strings.Join(lines[:end], "")
	for i, s := range starts {
		next := len(lines)
		if i+1 < len(starts) {
			next = starts[i+1].at
		}
		tree := strings.TrimRight(strings.Join(lines[s.at+1:next], ""), "\n")
		lock.parts = append(lock.parts, lockPart{name: s.name, tree: tree, raw: strings.Join(lines[s.at:next], "")})
	}
	return lock, nil
}

// writeCantLock writes the file into the directory dir. It fails with the
// tag CantLockWrite.
func writeCantLock(dir string, lock *cantLock) error {
	file := filepath.Join(dir, cantLockFile)
	if err := os.WriteFile(file, []byte(lock.String()), 0o644); err != nil {
		return errors.NewErr(tagCantLockWrite, err).SetMetadata("file", file)
	}
	return nil
}

// loadCant loads the program of "varemara cant": the package in dir with
// what it imports, without its test files, and its call graph. A program
// with mistakes has them printed to stderr, as a build prints them, and is
// the code exitDiagnostics with no graph.
func loadCant(dir string, stderr io.Writer) (*routes.Graph, []*build.Package, int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(dir, set, &diags)
	if err != nil {
		return nil, nil, exitError, err
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return nil, nil, exitError, err
		}
		return nil, nil, exitDiagnostics, nil
	}
	return build.CallGraph(pkgs), pkgs, exitOK, nil
}

// findCant returns the function that name stands for. It fails with the
// tags CantNoFunction and CantSeveral.
func findCant(g *routes.Graph, pkgs []*build.Package, name string) (*routes.Node, error) {
	found := ownFirst(g.Find(name), pkgs)
	switch len(found) {
	case 0:
		return nil, errors.New(tagCantNoFunction, "the program has no function with that name (a function is named as a route names it: Func, Type.Method)", "function", name)
	case 1:
		return found[0], nil
	}
	return nil, errors.New(tagCantSeveral, "several packages have a function with that name: name it with its package", "function", name, "functions", strings.Join(withPackages(found), ", "))
}

// lockCant writes the part of the function name into the cant.lock of
// the directory dir, which it makes when there is none; with all it writes
// every part of the file again, in the order of the names, for the
// functions that the file names, and writes nothing when there is no
// file. A function that the file names and the program no longer has is
// an error, with the tag CantNoFunction, and nothing is written.
func lockCant(dir, name string, all bool, stderr io.Writer) (int, error) {
	lock, err := readCantLock(dir)
	if err != nil {
		return exitError, err
	}
	if lock == nil {
		if all {
			return exitOK, nil
		}
		lock = newCantLock()
	}
	g, pkgs, code, err := loadCant(dir, stderr)
	if err != nil || code != exitOK {
		return code, err
	}
	written := lock
	if !all {
		node, err := findCant(g, pkgs, name)
		if err != nil {
			return exitError, err
		}
		lock.set(name, g.Tree(node))
	} else {
		written = &cantLock{header: lock.header}
		for _, p := range lock.parts {
			node, err := findCant(g, pkgs, p.name)
			if err != nil {
				return exitError, err
			}
			written.set(p.name, g.Tree(node))
		}
	}
	if err := writeCantLock(dir, written); err != nil {
		return exitError, err
	}
	return exitOK, nil
}

// cantCheck compares the cant.lock of the directory dir with the program:
// for each part that differs it writes "cant.lock: the tree of F changed",
// the lines of the file with "- " in front and then the lines of the
// program with "+ " in front, and for a function that the program does
// not have "cant.lock: no function F". The code is exitDiagnostics when it
// wrote a line, and exitOK otherwise, also for a directory without the
// file.
func cantCheck(dir string, stdout, stderr io.Writer) (int, error) {
	lock, err := readCantLock(dir)
	if err != nil {
		return exitError, err
	}
	if lock == nil {
		return exitOK, nil
	}
	g, pkgs, code, err := loadCant(dir, stderr)
	if err != nil || code != exitOK {
		return code, err
	}
	var sb strings.Builder
	for _, p := range lock.parts {
		node, err := findCant(g, pkgs, p.name)
		if appErr, ok := errors.FromError(err); ok && appErr.Tag == tagCantNoFunction {
			sb.WriteString("cant.lock: no function " + p.name + "\n")
			continue
		}
		if err != nil {
			return exitError, err
		}
		tree := g.Tree(node)
		if tree == p.tree {
			continue
		}
		sb.WriteString("cant.lock: the tree of " + p.name + " changed\n")
		for _, line := range strings.Split(p.tree, "\n") {
			sb.WriteString("- " + line + "\n")
		}
		for _, line := range strings.Split(tree, "\n") {
			sb.WriteString("+ " + line + "\n")
		}
	}
	if sb.Len() == 0 {
		return exitOK, nil
	}
	if _, err := io.WriteString(stdout, sb.String()); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitDiagnostics, nil
}

const (
	tagCantLockNoDir     = "CantLockNoDir"
	tagCantLockRead      = "CantLockRead"
	tagCantLockMalformed = "CantLockMalformed"
	tagCantLockWrite     = "CantLockWrite"
)
