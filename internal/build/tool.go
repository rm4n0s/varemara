package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/std"
	"github.com/rm4n0s/varemara/tools"
)

// The tools of SPEC §25 are programs of the module tools, which the compiler
// carries inside itself (tools.FS) as it carries the library. A tool is built
// from those files the first time that it is asked for, with the backend that
// is the default on this machine, and the program is kept in the cache of the
// user under the hash of the compiler that built it: another compiler, which
// carries other tools and another library, has a directory of its own. The
// directory of a compiler has
//
//	src/   the files of the module tools, written once (ToolHost.Source)
//	std/   the source files of the library, written once (ToolHost.Std), for the
//	       tools and the tests that read packages while they run
//	bin/   the programs, one for each package of the tools (ToolHost.Build)
//
// A directory that is written is written whole under another name and then
// renamed, so that a process that finds it finds all of it, and one that
// loses the race throws its copy away.

// toolsDir is the directory of the cache that has the directories of the
// compilers.
const toolsDir = "tools"

// ToolHost is the compiler that runs the tools, and the cache in which it
// keeps what it writes for them.
type ToolHost struct {
	Compiler string // the file of the compiler that is running
	Hash     string // the SHA-256 of that file, in hexadecimal
	dir      string // the directory of this compiler in the cache

	// ToolFiles and StdFiles are the files that the compiler carries, tools.FS
	// and std.FS when nil; a test gives others.
	ToolFiles, StdFiles fs.FS

	Context context.Context // of the build of a tool (Options.Context); nil for one that nothing stops
}

// The environment variables that a tool and a program of tests are given
// (SPEC §25): the path of the compiler that runs them, and the directory with
// the source files of its library.
const (
	EnvCompiler = "VAREMARA"
	EnvStd      = "VAREMARA_STD"
)

// hashed remembers the hash of a file for the lifetime of the process: the
// compiler does not change while it runs, and reading it takes a while.
var hashed sync.Map // path -> string

// CompilerHash returns the SHA-256 of the file at path, in hexadecimal. It
// fails with the tag CompilerUnreadable.
func CompilerHash(compiler string) (string, error) {
	if v, ok := hashed.Load(compiler); ok {
		if s, ok := v.(string); ok {
			return s, nil
		}
	}
	file, err := os.Open(compiler)
	if err != nil {
		return "", errors.NewErr(TagCompilerUnreadable, err).SetMetadata("compiler", compiler)
	}
	h := sha256.New()
	_, err = io.Copy(h, file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", errors.NewErr(TagCompilerUnreadable, err).SetMetadata("compiler", compiler)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	hashed.Store(compiler, sum)
	return sum, nil
}

// NewToolHost returns the host for the compiler at the path compiler, which
// keeps what it writes in cache (UserCache). It fails with the tag
// ToolCacheNotFound when cache is empty, and with the tags of CompilerHash.
func NewToolHost(compiler, cache string) (*ToolHost, error) {
	if cache == "" {
		return nil, errors.New(TagToolCacheNotFound, "the tools need a cache directory, and the user has none (set XDG_CACHE_HOME or HOME)")
	}
	hash, err := CompilerHash(compiler)
	if err != nil {
		return nil, err
	}
	return &ToolHost{Compiler: compiler, Hash: hash, dir: filepath.Join(cache, toolsDir, hash)}, nil
}

// Env returns the variables of the environment for a tool or a program of
// tests: the path of the compiler, and the directory that Std wrote. The
// other variables are those of the process.
func (h *ToolHost) Env(stdDir string) []string {
	env := append([]string(nil), os.Environ()...)
	env = append(env, EnvCompiler+"="+h.Compiler)
	if stdDir != "" {
		env = append(env, EnvStd+"="+stdDir)
	}
	return env
}

// Source returns the directory with the files of the module tools, which it
// writes the first time that it is asked for. It fails with the tag
// ToolSourceWriteFailed.
func (h *ToolHost) Source() (string, error) {
	files := h.ToolFiles
	if files == nil {
		files = tools.FS
	}
	return h.write("src", files)
}

// Std returns the directory with the source files of the library, which it
// writes the first time that it is asked for. It fails with the tag
// ToolSourceWriteFailed.
func (h *ToolHost) Std() (string, error) {
	files := h.StdFiles
	if files == nil {
		files = std.FS
	}
	return h.write("std", files)
}

// write returns the directory name of the compiler's, which holds the files of
// fsys; it writes them when the directory is not there.
func (h *ToolHost) write(name string, fsys fs.FS) (string, error) {
	dir := filepath.Join(h.dir, name)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir, nil
	}
	if err := os.MkdirAll(h.dir, 0o755); err != nil {
		return "", errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", h.dir)
	}
	sweep(h.dir)
	work, err := os.MkdirTemp(h.dir, "new-"+name+"-")
	if err != nil {
		return "", errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", h.dir)
	}
	if err := writeFS(work, fsys); err != nil {
		_ = os.RemoveAll(work)
		return "", err
	}
	if err := os.Rename(work, dir); err != nil {
		// Another process was first, or the directory cannot be made: if it
		// is there now it is the whole one.
		_ = os.RemoveAll(work)
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			return dir, nil
		}
		return "", errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", dir)
	}
	return dir, nil
}

// staleAfter is how old a directory "new-..." of the cache is when nobody
// writes into it any more.
const staleAfter = time.Hour

// sweep removes the directories "new-..." of dir that are older than
// staleAfter: what a call left that was ended before it could rename or
// remove its directory (a signal that ended the compiler, SPEC §25). The
// directory of a call that is at work, in this process or in another, is
// younger and stays. A directory that cannot be read or removed is left: the
// call that sweeps has its own work to do, and fails there if the cache is
// broken.
func sweep(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "new-") {
			continue
		}
		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > staleAfter {
			_ = os.RemoveAll(filepath.Join(dir, entry.Name()))
		}
	}
}

// writeFS writes every file of fsys into the directory dir, which exists.
func writeFS(dir string, fsys fs.FS) error {
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", dir)
	}
	return nil
}

// ToolPackage reports whether the module tools that the compiler carries has the
// package pkg: a directory below tools, with / between its names ("fmt",
// "internal/dump").
func ToolPackage(pkg string) bool {
	return toolPackage(tools.FS, pkg)
}

// toolPackage is ToolPackage for the files fsys.
func toolPackage(fsys fs.FS, pkg string) bool {
	if pkg == "" || !fs.ValidPath(pkg) {
		return false
	}
	info, err := fs.Stat(fsys, pkg)
	return err == nil && info.IsDir()
}

// Has reports whether the tools of the host have the package pkg.
func (h *ToolHost) Has(pkg string) bool {
	if h.ToolFiles != nil {
		return toolPackage(h.ToolFiles, pkg)
	}
	return ToolPackage(pkg)
}

// Build returns the program of the package pkg of the module tools, built with
// the backend that is the default on this machine, and whether this call built
// it: a program that an earlier call or another process kept is returned as
// "cached". The program is written whole under another name and renamed, so
// that nobody runs half of it. It fails with the tag ToolNotFound for a package
// that the tools do not have, ToolBuildFailed when the program has a mistake
// (the diagnostics are in the metadata "diagnostics"), and with the tags of
// Source and of Build.
func (h *ToolHost) Build(pkg string) (program string, built bool, err error) {
	if !h.Has(pkg) {
		return "", false, errors.New(TagToolNotFound, "the tools have no such package", "package", pkg)
	}
	src, err := h.Source()
	if err != nil {
		return "", false, err
	}
	bin := filepath.Join(h.dir, "bin")
	program = filepath.Join(bin, strings.ReplaceAll(path.Clean(pkg), "/", "_"))
	if info, err := os.Stat(program); err == nil && info.Mode().IsRegular() {
		return program, false, nil
	}
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return "", false, errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", bin)
	}
	sweep(bin)
	work, err := os.MkdirTemp(bin, "new-")
	if err != nil {
		return "", false, errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("dir", bin)
	}
	defer func() { _ = os.RemoveAll(work) }()
	res, err := Build(Options{Dir: filepath.Join(src, filepath.FromSlash(pkg)), Output: filepath.Join(work, "program"), Context: h.Context})
	if err != nil {
		return "", false, err
	}
	if res.Diags.Len() > 0 {
		res.Diags.Sort(res.Set)
		var text strings.Builder
		if printErr := res.Diags.Print(&text, res.Set); printErr != nil {
			return "", false, printErr
		}
		return "", false, errors.New(TagToolBuildFailed, "a tool has a mistake in its source", "package", pkg, "diagnostics", text.String())
	}
	if err := os.Rename(filepath.Join(work, "program"), program); err != nil {
		return "", false, errors.NewErr(TagToolSourceWriteFailed, err).SetMetadata("file", program)
	}
	return program, true, nil
}

const (
	// TagCompilerUnreadable is the tag of the error of CompilerHash and
	// NewToolHost when the file of the compiler cannot be read.
	TagCompilerUnreadable = "CompilerUnreadable"
	// TagToolCacheNotFound is the tag of the error of NewToolHost when there
	// is no cache directory.
	TagToolCacheNotFound = "ToolCacheNotFound"
	// TagToolSourceWriteFailed is the tag of the error of Source, Std and
	// Build when what they keep in the cache cannot be written.
	TagToolSourceWriteFailed = "ToolSourceWriteFailed"
	// TagToolNotFound is the tag of the error of Build for a package that the
	// module tools does not have.
	TagToolNotFound = "ToolNotFound"
	// TagToolBuildFailed is the tag of the error of Build for a tool whose
	// source has a mistake.
	TagToolBuildFailed = "ToolBuildFailed"
)
