package mod

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"
)

// SumFileName is the name of the file next to vare.mod that has the hash of every
// module of the build.
const SumFileName = "vare.sum"

// HashDir returns the hash of the module whose files are below dir, made as Go
// makes the "h1" hash of a module (golang.org/x/mod/sumdb/dirhash, Hash1: the
// sha256 of a text that has a line for each file), with hex in place of base 64:
// the text has a line for every file below the directory, without the directories
// named .git and what is in them, sorted by path: the SHA-256 of the file in hex,
// two spaces, the path with "/" from dir, and a line feed. The hash is the
// SHA-256 of that text, in hex. Only regular files are files: a link, a socket
// or the like in the tree is an error, as is a name with a line feed in it.
func HashDir(dir string) (string, error) {
	type entry struct{ path, file string }
	var files []entry
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" && file != dir {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		path := filepath.ToSlash(rel)
		if strings.ContainsAny(path, "\n\r") {
			return errors.New(TagBadModuleFile, "the name of a file has a line break in it", "path", path)
		}
		if !d.Type().IsRegular() {
			return errors.New(TagBadModuleFile, "not a regular file: a module has files and directories only", "path", path)
		}
		files = append(files, entry{path, file})
		return nil
	})
	if err != nil {
		if appErr, ok := errors.FromError(err); ok && appErr.Tag == TagBadModuleFile {
			return "", err
		}
		return "", errors.NewErr(TagHashReadFailed, err).SetMetadata("dir", dir)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	var text strings.Builder
	for _, f := range files {
		content, err := os.ReadFile(f.file)
		if err != nil {
			return "", errors.NewErr(TagHashReadFailed, err).SetMetadata("dir", dir, "path", f.path)
		}
		sum := sha256.Sum256(content)
		fmt.Fprintf(&text, "%s  %s\n", hex.EncodeToString(sum[:]), f.path)
	}
	total := sha256.Sum256([]byte(text.String()))
	return hex.EncodeToString(total[:]), nil
}

// A Sum is the content of a vare.sum: the hash of a module at a version, one
// line "<path> <version> <hash>" for each.
type Sum struct {
	hashes map[Version]string
}

// ParseSum reads the content of a vare.sum: empty lines, and lines of three
// words, the path, the version and the hash (64 digits of hex). It returns the
// lines that it could read and an error for each line that is wrong, in the order
// of the lines; a module that has two lines is wrong at the second.
func ParseSum(content []byte) (*Sum, []SyntaxError) {
	s := &Sum{hashes: map[Version]string{}}
	var errs []SyntaxError
	offset, lineNo := 0, 0
	for _, text := range strings.SplitAfter(string(content), "\n") {
		lineNo++
		start := offset
		offset += len(text)
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}
		bad := func(format string, args ...any) {
			errs = append(errs, SyntaxError{Line: lineNo, Offset: start, Msg: fmt.Sprintf(format, args...)})
		}
		switch {
		case len(fields) != 3:
			bad("the line has a module, a version and a hash: <path> <version> <hash>")
		case !ValidPath(fields[0]):
			bad("invalid module path %s", fields[0])
		case !IsVersion(fields[1]):
			bad("invalid version %s", fields[1])
		case !validHash(fields[2]):
			bad("invalid hash %s: 64 digits of hex", fields[2])
		default:
			m := Version{Path: fields[0], Version: fields[1]}
			if _, dup := s.hashes[m]; dup {
				bad("the module %s has a line already", m)
				continue
			}
			s.hashes[m] = fields[2]
		}
	}
	return s, errs
}

func validHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	for _, c := range h {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// NewSum returns a vare.sum with no line.
func NewSum() *Sum { return &Sum{hashes: map[Version]string{}} }

// Lookup returns the hash that the file has for the module at the version.
func (s *Sum) Lookup(path, version string) (string, bool) {
	h, ok := s.hashes[Version{Path: path, Version: version}]
	return h, ok
}

// Add sets the hash of a module at a version.
func (s *Sum) Add(path, version, hash string) { s.hashes[Version{Path: path, Version: version}] = hash }

// Len returns the number of lines.
func (s *Sum) Len() int { return len(s.hashes) }

// Format writes the file: a line for each module, sorted by path, and for one
// path by version.
func (s *Sum) Format() []byte {
	list := make([]Version, 0, len(s.hashes))
	for m := range s.hashes {
		list = append(list, m)
	}
	slices.SortFunc(list, func(a, b Version) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return CompareVersions(a.Version, b.Version)
	})
	var b strings.Builder
	for _, m := range list {
		fmt.Fprintf(&b, "%s %s %s\n", m.Path, m.Version, s.hashes[m])
	}
	return []byte(b.String())
}

// The tags of the errors of reading a module from the disk.
const (
	// TagHashReadFailed is the tag of the error of HashDir for a directory or a
	// file that cannot be read.
	TagHashReadFailed = "HashReadFailed"
	// TagBadModuleFile is the tag of the error of HashDir for a file that is
	// no regular file, or whose name has a line break in it.
	TagBadModuleFile = "BadModuleFile"
)
