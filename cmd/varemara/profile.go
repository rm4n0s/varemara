package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// The profiles that a program writes for the compiler: that of its counters
// (-coverprofile, SPEC §22.3), and those of a program of tests (-cpuprofile,
// -memprofile, SPEC §25.6). The program is given a temporary name beside the one of
// the flag, and the compiler gives the file its name when the program has ended
// (SPEC §22.14).

// newProfile makes the empty file for the profile of the flag, which says before
// anything runs whether it can be written. The program runs in another directory
// than the compiler, so its path is absolute. It fails with ProfilePath when the
// directory of the process cannot be read, and with ProfileWriteFailed.
func newProfile(flag, file string) (*build.Output, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, errors.NewErr(tagProfilePath, err).SetMetadata("flag", "-"+flag, "file", file)
	}
	out := build.NewOutput(abs)
	f, err := out.Create(tagProfileWriteFailed)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		out.Discard()
		return nil, errors.NewErr(tagProfileWriteFailed, err).SetMetadata("file", file)
	}
	return out, nil
}

// A coverOutput is the file of -coverprofile while programs write it, or the files: a
// name with "%p" is that of one for each process, which writes its number there
// (std/runtime, cover_hosted.vare). Those are written into a directory of their own
// beside the names that they get.
type coverOutput struct {
	*build.Output        // the file, or the directory
	name          string // with "%p", absolute, or "" for one file
}

// newCoverOutput is newProfile for -coverprofile.
func newCoverOutput(file string) (*coverOutput, error) {
	if !strings.Contains(filepath.Base(file), "%p") {
		out, err := newProfile("coverprofile", file)
		return &coverOutput{Output: out}, err
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, errors.NewErr(tagProfilePath, err).SetMetadata("flag", "-coverprofile", "file", file)
	}
	out := build.NewOutput(abs)
	if err := os.Mkdir(out.Temp, 0o755); err != nil {
		return nil, errors.NewErr(tagProfileWriteFailed, err).SetMetadata("file", file)
	}
	return &coverOutput{Output: out, name: abs}, nil
}

// file is what the program is told to write.
func (c *coverOutput) file() string {
	if c.name == "" {
		return c.Temp
	}
	return filepath.Join(c.Temp, filepath.Base(c.name))
}

// files returns the profiles that were written.
func (c *coverOutput) files() []string {
	if c.name != "" {
		return coverFiles(c.file())
	}
	if !written(c.Output) {
		return nil
	}
	return []string{c.Temp}
}

// commit gives the profiles their names. Those that are there from before under such a
// name go away, when a new one was written: nobody takes them for ones of this run. It
// fails with ProfileWriteFailed.
func (c *coverOutput) commit() error {
	if c.name == "" {
		return commitProfile(c.Output)
	}
	files := c.files()
	if len(files) == 0 {
		return nil
	}
	for _, old := range coverFiles(c.name) {
		if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
			return errors.NewErr(tagProfileWriteFailed, err).SetMetadata("file", old)
		}
	}
	for _, file := range files {
		name := filepath.Join(filepath.Dir(c.name), filepath.Base(file))
		if err := os.Rename(file, name); err != nil {
			return errors.NewErr(tagProfileWriteFailed, err).SetMetadata("file", name)
		}
	}
	return nil
}

// discard takes away what did not get its name.
func (c *coverOutput) discard() {
	if c.name == "" {
		c.Discard()
		return
	}
	_ = os.RemoveAll(c.Temp)
}

// written reports whether the program has written the profile: one that a signal
// ended has not.
func written(profile *build.Output) bool {
	info, err := os.Stat(profile.Temp)
	return err == nil && (info.Size() > 0 || !info.Mode().IsRegular())
}

// commitProfile gives the profile its name when the program has written it. It
// fails with ProfileWriteFailed.
func commitProfile(profile *build.Output) error {
	if !written(profile) {
		return nil
	}
	return profile.Commit(tagProfileWriteFailed)
}

// commitProfiles is commitProfile for all of them.
func commitProfiles(profiles []*build.Output) error {
	for _, p := range profiles {
		if err := commitProfile(p); err != nil {
			return err
		}
	}
	return nil
}

// placeProfiles puts temporary names into the arguments of profileArgs, a flag and
// a path each, and returns the profiles, also those that it made before it failed.
func placeProfiles(args []string) ([]*build.Output, error) {
	var profiles []*build.Output
	for i := 0; i+1 < len(args); i += 2 {
		out, err := newProfile(args[i][1:], args[i+1])
		if err != nil {
			return profiles, err
		}
		profiles = append(profiles, out)
		args[i+1] = out.Temp
	}
	return profiles, nil
}

// tagProfileWriteFailed is the tag of the error of a profile whose file cannot be
// made or cannot get its name.
const tagProfileWriteFailed = "ProfileWriteFailed"
