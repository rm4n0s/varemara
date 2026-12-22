package build

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// The files of a package that belong to a build, by the endings of their names
// (SPEC §23.2). std/vare/load/files.vare is the same in Varemara.

// The kinds of an ending, in the order in which a name has them.
const (
	endingLayer = iota
	endingSystem
	endingProcessor
	endingKinds
)

// endingKind has the words that choose at the end of a name, each with "_" in
// front.
var endingKind = map[string]int{
	LayerLibc: endingLayer, LayerSys: endingLayer, LayerFreestanding: endingLayer, layerHosted: endingLayer,
	"linux": endingSystem, "android": endingSystem, "darwin": endingSystem, "ios": endingSystem,
	"amd64": endingProcessor, "arm64": endingProcessor,
}

// kindNames has what the message for a wrong name calls each kind.
var kindNames = [endingKinds]string{"layers", "systems", "processors"}

// readEndings returns the endings of a file's name, which is given without
// .vare, _test.vare or .s, by their kinds, with "" for a kind that it lacks.
// wrong is what to say of a name whose endings are in the wrong order, or that
// has two of a kind; "" for any other.
func readEndings(base string) (endings [endingKinds]string, wrong string) {
	last := endingKinds
	for {
		at := strings.LastIndexByte(base, '_')
		if at < 0 {
			return endings, ""
		}
		word := base[at+1:]
		kind, ok := endingKind[word]
		if !ok {
			return endings, ""
		}
		switch {
		case kind == last:
			return endings, "two " + kindNames[kind] + ", _" + word + " and _" + endings[kind]
		case kind > last:
			return endings, "the ending _" + word + " before _" + endings[last]
		}
		endings[kind] = word
		base, last = base[:at], kind
	}
}

// fits reports whether a file whose name has the endings belongs to a build
// for the target.
func (t Target) fits(endings [endingKinds]string) bool {
	switch layer := endings[endingLayer]; layer {
	case "":
	case layerHosted:
		if t.Layer == LayerFreestanding {
			return false
		}
	default:
		if layer != t.Layer {
			return false
		}
	}
	if system := endings[endingSystem]; system != "" && !slices.Contains(t.systems(), system) {
		return false
	}
	processor := endings[endingProcessor]
	return processor == "" || processor == t.Processor
}

// A listing is what a directory has for one build.
type listing struct {
	source   []string // the source files, by their names, in the order of the directory
	assembly []string // the assembly files
	wrong    []string // the source and assembly files whose names are wrong
}

// list returns the files of a directory that belong to a build for the
// target, the test files with tests only. An assembly file whose name does not
// say for which processor it is belongs to every build: it is a mistake that
// assemble reports.
func (t Target) list(entries []fs.DirEntry, tests bool) listing {
	var l listing
	for _, e := range entries {
		name := e.Name()
		base, isSource := strings.CutSuffix(name, SourceExt)
		if !isSource {
			var isAssembly bool
			if base, isAssembly = strings.CutSuffix(name, asmExt); !isAssembly {
				continue
			}
		}
		if e.IsDir() || isSource && strings.HasSuffix(name, TestSuffix) && !tests {
			continue
		}
		if isSource {
			base = strings.TrimSuffix(base, "_test")
		}
		endings, wrong := readEndings(base)
		switch {
		case wrong != "":
			l.wrong = append(l.wrong, name)
		case !t.fits(endings):
		case isSource:
			l.source = append(l.source, name)
		default:
			l.assembly = append(l.assembly, name)
		}
	}
	return l
}

// packageFiles are the files of a package that belong to the build.
type packageFiles struct {
	source, assembly, wrong []fileKey
}

// keys returns the files of the listing by the names that they are read with,
// which path makes; std says that they are of the standard library.
func (l listing) keys(std bool, path func(name string) string) packageFiles {
	list := func(names []string) []fileKey {
		var keys []fileKey
		for _, name := range names {
			keys = append(keys, fileKey{std, path(name)})
		}
		return keys
	}
	return packageFiles{source: list(l.source), assembly: list(l.assembly), wrong: list(l.wrong)}
}

// Files returns the names of the source files in the directory dir that belong
// to a build for the target, without test files and without assembly files,
// and what is wrong with the names that are wrong, each in the order of the
// directory. It is for the test that compares it with vare/load.FilesOf. It
// fails with the tag PackageReadFailed.
func (t Target) Files(dir string) (names, wrong []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", dir)
	}
	l := t.list(entries, false)
	for _, name := range l.wrong {
		wrong = append(wrong, wrongName(name))
	}
	return l.source, wrong, nil
}

// wrongName is the message for a file whose name readEndings found wrong.
func wrongName(name string) string {
	name = filepath.Base(name)
	base := strings.TrimSuffix(strings.TrimSuffix(name, filepath.Ext(name)), "_test")
	_, wrong := readEndings(base)
	return "the name " + name + " has " + wrong + ": a name ends in a layer, a system and a processor, one of each at most and in this order (SPEC §23.2)"
}

// checkNames reports the files whose names are wrong, at their start: what is in
// them is not read.
func (ld *loader) checkNames(files []fileKey) {
	for _, key := range files {
		name := key.name
		if key.std {
			name = "std/" + name
		}
		ld.diags.Add(ld.set.Add(&source.File{Name: name}).Pos(0), "%s", wrongName(name))
	}
}
