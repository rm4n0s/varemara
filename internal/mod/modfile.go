// Package mod is what a build knows of modules (SPEC §4.1, §25.7): the file
// vare.mod, the order of versions, the choice of the version of each module,
// the hash of a module and the file vare.sum, and the directory of modules. It
// is in the compiler, in Go, since every build needs it; the tools that edit
// modules (tools/mod) are in Varemara and ask the compiler for the list
// (varemara dev modgraph). Nothing here fetches anything.
package mod

import (
	"fmt"
	"strings"
)

// FileName is the name of the file at the root of a module.
const FileName = "vare.mod"

// A Require is a line "require <path> <version>": the module needs at least that
// version of the module at path.
type Require struct {
	Path    string
	Version string
	Line    int
}

// A Replace is a line "replace <path> => <directory>": the module at path, in
// every version, is the directory on the disk. A directory that is not absolute
// is taken from the root of the module that has the line.
type Replace struct {
	Path string
	Dir  string
	Line int
}

// A File is a vare.mod that was read.
type File struct {
	Module  string    // the path of the module; "" when there was no valid line
	Require []Require // in the order of the lines
	Replace []Replace // in the order of the lines
	Unsafe  []string  // the import paths of the lines "unsafe", in order (SPEC §22.8, SP-7): kept, and acted on by no step yet
	Profile string    // the name of the line "profile", or ""; kept, and acted on by no step yet
}

// A SyntaxError is a line of a vare.mod that is wrong.
type SyntaxError struct {
	Line   int    // from 1
	Offset int    // the byte where the line starts
	Msg    string // what is wrong
}

func (e SyntaxError) Error() string { return fmt.Sprintf("%d: %s", e.Line, e.Msg) }

// The words that start a line of vare.mod.
const (
	verbModule  = "module"
	verbRequire = "require"
	verbReplace = "replace"
	verbUnsafe  = "unsafe"
	verbProfile = "profile"
)

// ParseModFile reads the content of a vare.mod: empty lines, comments that start
// with "//" (also at the end of a line), and the lines
//
//	module <path>
//	require <path> <version>        or a block: require ( ... ) with one in each line
//	replace <path> => <directory>   or a block, likewise
//	unsafe <import path> [<import path> ...]
//	profile <name>
//
// It returns what it could read and an error for each line that is wrong (a
// line that is none of these among them), in the order of the lines. A file with
// errors is read to its end, so that all of them are told.
func ParseModFile(content []byte) (*File, []SyntaxError) {
	f := &File{}
	var errs []SyntaxError
	var (
		offset    int
		lineNo    int
		block     string // the verb of the block that is open, or ""
		blockLine int
		blockOff  int
		haveMod   bool
	)
	bad := func(line, off int, format string, args ...any) {
		errs = append(errs, SyntaxError{Line: line, Offset: off, Msg: fmt.Sprintf(format, args...)})
	}
	for _, text := range strings.SplitAfter(string(content), "\n") {
		lineNo++
		start := offset
		offset += len(text)
		if text == "" {
			continue
		}
		if i := strings.Index(text, "//"); i >= 0 {
			text = text[:i]
		}
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}
		verb, args := fields[0], fields[1:]
		if block != "" {
			if len(fields) == 1 && fields[0] == ")" {
				block = ""
				continue
			}
			verb, args = block, fields
		} else if len(args) == 1 && args[0] == "(" && (verb == verbRequire || verb == verbReplace) {
			block, blockLine, blockOff = verb, lineNo, start
			continue
		}
		switch verb {
		case verbModule:
			switch {
			case len(args) != 1:
				bad(lineNo, start, "the line module has one path: module <path>")
			case haveMod:
				bad(lineNo, start, "a second module line: a %s has one", FileName)
			case !ValidPath(args[0]):
				bad(lineNo, start, "invalid module path %s", args[0])
			default:
				f.Module = args[0]
			}
			haveMod = haveMod || len(args) == 1
		case verbRequire:
			switch {
			case len(args) != 2:
				bad(lineNo, start, "the line require has a module and a version: require <path> <version>")
			case !ValidPath(args[0]):
				bad(lineNo, start, "invalid module path %s", args[0])
			case !IsVersion(args[1]):
				bad(lineNo, start, "invalid version %s: a version is vMAJOR.MINOR.PATCH, with an optional - and a part", args[1])
			case PathForVersion(args[0], args[1]) != args[0]:
				bad(lineNo, start, "the version %s of %s needs the path %s: a module of version 2 or more ends its path with /v2, /v3 and so on", args[1], args[0], PathForVersion(args[0], args[1]))
			case f.required(args[0]):
				bad(lineNo, start, "the module %s is required twice", args[0])
			default:
				f.Require = append(f.Require, Require{Path: args[0], Version: args[1], Line: lineNo})
			}
		case verbReplace:
			switch {
			case len(args) != 3 || args[1] != "=>":
				bad(lineNo, start, "the line replace has a module and a directory: replace <path> => <directory>")
			case !ValidPath(args[0]):
				bad(lineNo, start, "invalid module path %s", args[0])
			case f.replaced(args[0]):
				bad(lineNo, start, "the module %s is replaced twice", args[0])
			default:
				f.Replace = append(f.Replace, Replace{Path: args[0], Dir: args[2], Line: lineNo})
			}
		case verbUnsafe:
			ok := len(args) > 0
			if !ok {
				bad(lineNo, start, "the line unsafe has import paths: unsafe <import path> [<import path> ...]")
			}
			for _, a := range args {
				if !ValidPath(a) {
					bad(lineNo, start, "invalid import path %s", a)
					ok = false
				}
			}
			if ok {
				f.Unsafe = append(f.Unsafe, args...)
			}
		case verbProfile:
			switch {
			case len(args) != 1:
				bad(lineNo, start, "the line profile has a name: profile <name>")
			case !validName(args[0]):
				bad(lineNo, start, "invalid profile name %s", args[0])
			case f.Profile != "":
				bad(lineNo, start, "a second profile line: a %s has one", FileName)
			default:
				f.Profile = args[0]
			}
		default:
			bad(lineNo, start, "unknown directive %s: expected module, require, replace, unsafe or profile", verb)
		}
	}
	if block != "" {
		bad(blockLine, blockOff, "the block %s ( is not closed by a line )", block)
	}
	if !haveMod && len(errs) == 0 {
		bad(1, 0, "no module line: expected the line: module <path>")
	}
	return f, errs
}

func (f *File) required(path string) bool {
	for _, r := range f.Require {
		if r.Path == path {
			return true
		}
	}
	return false
}

func (f *File) replaced(path string) bool {
	for _, r := range f.Replace {
		if r.Path == path {
			return true
		}
	}
	return false
}

// Replacement returns the directory that the module at path is replaced by, as
// the file writes it, and whether it is.
func (f *File) Replacement(path string) (string, bool) {
	for _, r := range f.Replace {
		if r.Path == path {
			return r.Dir, true
		}
	}
	return "", false
}

// Format writes the file as ParseModFile reads it: the module line, the lines
// require (a block for more than one), the lines replace (likewise), the line
// unsafe and the line profile, each in the order that the file has them. Comments
// are not kept; what the file means is.
func (f *File) Format() []byte {
	var b strings.Builder
	if f.Module != "" {
		fmt.Fprintf(&b, "%s %s\n", verbModule, f.Module)
	}
	if len(f.Require) == 1 {
		fmt.Fprintf(&b, "\n%s %s %s\n", verbRequire, f.Require[0].Path, f.Require[0].Version)
	} else if len(f.Require) > 1 {
		fmt.Fprintf(&b, "\n%s (\n", verbRequire)
		for _, r := range f.Require {
			fmt.Fprintf(&b, "\t%s %s\n", r.Path, r.Version)
		}
		b.WriteString(")\n")
	}
	if len(f.Replace) == 1 {
		fmt.Fprintf(&b, "\n%s %s => %s\n", verbReplace, f.Replace[0].Path, f.Replace[0].Dir)
	} else if len(f.Replace) > 1 {
		fmt.Fprintf(&b, "\n%s (\n", verbReplace)
		for _, r := range f.Replace {
			fmt.Fprintf(&b, "\t%s => %s\n", r.Path, r.Dir)
		}
		b.WriteString(")\n")
	}
	if len(f.Unsafe) > 0 {
		fmt.Fprintf(&b, "\n%s %s\n", verbUnsafe, strings.Join(f.Unsafe, " "))
	}
	if f.Profile != "" {
		fmt.Fprintf(&b, "\n%s %s\n", verbProfile, f.Profile)
	}
	return []byte(b.String())
}

// ValidPath reports whether path can be a module path or an import path: names
// of letters, digits and the characters "._-~", with "/" between them.
func ValidPath(path string) bool {
	for _, elem := range strings.Split(path, "/") {
		if elem == "" || elem == "." || elem == ".." {
			return false
		}
		for _, r := range elem {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			case r == '.', r == '_', r == '-', r == '~':
			case r > 0x7f:
			default:
				return false
			}
		}
	}
	return true
}

// validName reports whether name is a name of a profile: lower-case letters,
// digits and "-".
func validName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}
