package build

import (
	"os"
	"path/filepath"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// The checked mode (SPEC §22.4, -checked): the lowered form is handed over as a
// file, and what a backend writes is made of that file and of nothing else that
// the front end knows.

// loweredSuffix is the end of the name of that file, behind the name of the
// program.
const loweredSuffix = ".low"

// checkedOptions sets what the checked mode asks of the other options: no
// vectors, strict C, no debug information, and no cache. (That a backend uses no
// rewrite rule there is its own affair: cgen.Options and native.Options.)
func (o *Options) checkedOptions() {
	if o.Checked {
		o.NoSIMD, o.Debug, o.Cache = true, false, ""
		o.StrictC = o.Backend == BackendC
	}
}

// throughFile writes the program into a file, in the directory of -keep or in
// one that it makes and takes away again, and returns the program that the file
// has, with the set of its positions.
//
// It fails with LoweredFileFailed when the file cannot be made or opened, and
// with the tags of lower.WriteFile and lower.ReadFile.
func throughFile(opts Options, prog *lower.Program, set *source.Set) (*lower.Program, *source.Set, error) {
	dir := opts.Keep
	if dir == "" {
		work, err := os.MkdirTemp("", "varemara-checked-")
		if err != nil {
			return nil, nil, errors.NewErr(TagLoweredFileFailed, err)
		}
		defer func() { _ = os.RemoveAll(work) }()
		dir = work
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("dir", dir)
	}
	name := filepath.Join(dir, filepath.Base(opts.Output)+loweredSuffix)
	out, err := os.Create(name)
	if err != nil {
		return nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", name)
	}
	if err := lower.WriteFile(out, prog, set); err != nil {
		_ = out.Close()
		return nil, nil, err
	}
	if err := out.Close(); err != nil {
		return nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", name)
	}
	in, err := os.Open(name)
	if err != nil {
		return nil, nil, errors.NewErr(TagLoweredFileFailed, err).SetMetadata("file", name)
	}
	defer func() { _ = in.Close() }()
	return lower.ReadFile(name, in)
}

// TagLoweredFileFailed is the tag of the error of Build when the file with the
// lowered form of a build with -checked cannot be made or opened.
const TagLoweredFileFailed = "LoweredFileFailed"
