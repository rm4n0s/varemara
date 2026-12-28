package build

import (
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"syscall"

	"github.com/rm4n0s/errors"
)

// Every file that the compiler leaves is written under another name in its
// directory and gets its own name when it is whole (SPEC §22.14): nobody finds
// half a file, and when something goes wrong on the way the file of an earlier
// build is still there.

// An Output is a file that is being written.
type Output struct {
	Name string // the name that it gets
	Temp string // where it is written until then
}

// unfinishedPrefix starts the names of Output.Temp.
const unfinishedPrefix = ".varemara-"

// NewOutput returns the output for the file name. It makes no file: who writes it
// does, at Temp. Something that is no file and no directory, such as /dev/null, is
// written at its own name.
func NewOutput(name string) *Output {
	if info, err := os.Stat(name); err == nil && !info.Mode().IsRegular() && !info.IsDir() {
		return &Output{Name: name, Temp: name}
	}
	return &Output{Name: name, Temp: filepath.Join(filepath.Dir(name), fmt.Sprintf("%s%016x", unfinishedPrefix, rand.Uint64()))}
}

// Commit gives the file its name. It fails with the tag given when there is no
// file, or when it cannot get its name. There is nothing to do for a nil o.
func (o *Output) Commit(tag string) error {
	if o == nil || o.Temp == o.Name {
		return nil
	}
	if err := os.Rename(o.Temp, o.Name); err != nil {
		return errors.NewErr(tag, o.named(err)).SetMetadata("file", o.Name)
	}
	return nil
}

// Discard takes away what was written, when the file did not get its name. There is
// nothing to do for a nil o.
func (o *Output) Discard() {
	if o != nil && o.Temp != o.Name {
		_ = os.Remove(o.Temp)
	}
}

// named returns the error of the system about the file, with the name that the
// user knows.
func (o *Output) named(err error) error {
	switch e := err.(type) {
	case *fs.PathError:
		return &fs.PathError{Op: e.Op, Path: o.Name, Err: e.Err}
	case *os.LinkError:
		return &fs.PathError{Op: e.Op, Path: o.Name, Err: e.Err}
	}
	return err
}

// Create makes the file at Temp, for somebody who fills it before Commit. It fails
// with the tag given.
func (o *Output) Create(tag string) (*os.File, error) {
	if err := o.replaceable(); err != nil {
		return nil, errors.NewErr(tag, err).SetMetadata("file", o.Name)
	}
	file, err := os.OpenFile(o.Temp, o.flags(), 0o644)
	if err != nil {
		return nil, errors.NewErr(tag, o.named(err)).SetMetadata("file", o.Name)
	}
	return file, nil
}

// replaceable returns the error of the system for a file that is there and that
// nobody may write to: a rename would not ask. A program that is built again is
// replaced without this question.
func (o *Output) replaceable() error {
	if o.Temp == o.Name {
		return nil
	}
	file, err := os.OpenFile(o.Name, os.O_WRONLY, 0)
	if err != nil {
		if os.IsPermission(err) {
			return err
		}
		return nil // it is not there, or Commit says what is wrong
	}
	return file.Close()
}

// flags are those for making the file: nobody else has one at Temp.
func (o *Output) flags() int {
	if o.Temp == o.Name {
		return os.O_WRONLY
	}
	return os.O_CREATE | os.O_EXCL | os.O_WRONLY
}

// create makes the file at Temp with the permissions and lets write fill it. An
// error of the system becomes one with the tag; write may return one with a tag of
// its own.
//
// No other goroutine starts a process while a file that can be run is open: the new process
// would have it open too until it runs its own program, and the system does not
// run a file that somebody has open for writing ("text file busy").
func (o *Output) create(tag string, perm fs.FileMode, write func(io.Writer) error) error {
	if perm&0o111 != 0 {
		syscall.ForkLock.RLock()
		defer syscall.ForkLock.RUnlock()
	}
	file, err := os.OpenFile(o.Temp, o.flags(), perm)
	if err != nil {
		return errors.NewErr(tag, o.named(err)).SetMetadata("file", o.Name)
	}
	err = write(&namedWriter{file, o})
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if _, tagged := errors.FromError(err); err != nil && !tagged {
		return errors.NewErr(tag, o.named(err)).SetMetadata("file", o.Name)
	}
	return err
}

// A namedWriter writes a file whose errors have the name of the output.
type namedWriter struct {
	file *os.File
	out  *Output
}

func (w *namedWriter) Write(p []byte) (int, error) {
	n, err := w.file.Write(p)
	if err != nil {
		err = w.out.named(err)
	}
	return n, err
}

// WriteFile writes the file name whole or not at all. It fails with the tag, or
// with the error of write when that has a tag of its own.
func WriteFile(tag, name string, perm fs.FileMode, write func(io.Writer) error) error {
	out := NewOutput(name)
	defer out.Discard()
	if err := out.replaceable(); err != nil {
		return errors.NewErr(tag, err).SetMetadata("file", name)
	}
	if err := out.create(tag, perm, write); err != nil {
		return err
	}
	return out.Commit(tag)
}

// writeText is WriteFile for a file whose bytes are there.
func writeText(tag, name string, data []byte) error {
	return WriteFile(tag, name, 0o644, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}
