package build

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/rm4n0s/errors"

	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// The cache keeps the programs that the native backend wrote (SPEC §16.2). A
// build that would read what an earlier build has read, with the same
// compiler and the same flags, takes the program of that build.
//
// An entry is two files in the directory programs of the cache, under the
// hash of the compiler, the flags and the directory of the package: the
// program, and the list of its inputs: everything that the build looked at,
// each with the hash of what it found. The entry is used when every input is
// as it was. So the cache needs no rule for what depends on what: a file that
// changed, a file more in a directory of a package, a vare.mod nearer to the
// package than the one that was used are all an input that is another one.
// A program of the library (Options.Library) has none: the library is a part
// of the compiler, and another compiler has another hash.
//
// The cache never makes a build fail, and never changes what it gives: an
// entry that cannot be read, or whose program is not the one that was
// written, is no entry, and the program is built.

// cacheFormat is the number of the format of an entry. A compiler does not
// use the entries of another format.
const cacheFormat = 1

// programsDir is the directory of the cache with the entries.
const programsDir = "programs"

// LocalCacheDir is the name of the cache beside vare.mod (-cache local).
const LocalCacheDir = ".vare-cache"

// An entry that was not used for cacheAge is removed, by the first build
// that writes one after cacheTrim has gone by since the last time.
const (
	cacheAge  = 7 * 24 * time.Hour
	cacheTrim = 24 * time.Hour
)

// UserCache returns the directory of the cache of the user:
// $XDG_CACHE_HOME/varemara when set, otherwise under Library/Caches
// on macOS and .cache on Linux. An empty path disables caching.
func UserCache() string {
	if runtime.GOOS == "darwin" && os.Getenv("XDG_CACHE_HOME") == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		return filepath.Join(dir, "varemara")
	}
	dir := modpkg.UserCacheDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "varemara")
}

// LocalCache returns the directory of the cache beside the vare.mod of the
// module that the package at path belongs to. It fails with the tags of
// FindModule.
func LocalCache(path string) (string, error) {
	dir := path
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		dir = filepath.Dir(path)
	}
	mod, err := FindModule(dir, source.NewSet(), &source.Diagnostics{})
	if err != nil {
		return "", err
	}
	return filepath.Join(mod.Dir, LocalCacheDir), nil
}

// CleanCache removes every entry of the cache in dir: the programs, and what
// the tools keep there (their files, the library and their programs, ToolHost).
// It fails with the tag CacheCleanFailed.
func CleanCache(dir string) error {
	for _, name := range []string{programsDir, toolsDir, cObjectsDir} {
		if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
			return errors.NewErr(TagCacheCleanFailed, err).SetMetadata("dir", dir)
		}
	}
	return nil
}

// The kinds of an input.
const (
	inputAsset    = "asset"     // a regular file, never a symlink
	inputAssetDir = "asset-dir" // a real directory without a nested module
	inputFile     = "file"      // a file: the hash of its bytes
	inputDir      = "dir"       // a directory: the hash of the names of its source files
	inputMissing  = "missing"   // a file that was not there
)

type input struct {
	Kind string
	Path string // absolute
	Sum  string
}

// inputs collects what a build looks at, for the cache and for the manifest
// (Options.Manifest). The loader that has none collects nothing.
type inputs struct {
	list []input
	seen map[string]bool
	bad  bool // something has no absolute path: there will be no entry

	// For the manifest alone: the files of the library inside the compiler, the
	// module of the program, and the modules that it needs, with the lines of
	// vare.sum.
	std     []ManifestFile
	mod     *Module
	modules []modpkg.Module
	sum     *modpkg.Sum
}

func (in *inputs) add(kind, path, sum string) {
	if in == nil {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		in.bad = true
		return
	}
	if in.seen == nil {
		in.seen = map[string]bool{}
	}
	if key := kind + abs; !in.seen[key] {
		in.seen[key] = true
		in.list = append(in.list, input{kind, abs, sum})
	}
}

// file notes that the file was read and had the content given.
func (in *inputs) file(path string, content []byte) {
	if in != nil {
		in.add(inputFile, path, hashOf(content))
	}
}

// dir notes that the directory was listed.
func (in *inputs) dir(path string, entries []fs.DirEntry) {
	if in != nil {
		in.add(inputDir, path, hashOfDir(entries))
	}
}

// module notes how the module of the directory dir was found: the vare.mod
// that is not in the directories below that of the module, and the one that
// is, whose content is given; none when the module has no such file.
func (in *inputs) module(dir string, mod *Module, content []byte, found bool) {
	if in == nil {
		return
	}
	in.mod = mod
	abs, err := filepath.Abs(dir)
	if err != nil {
		in.bad = true
		return
	}
	for at := abs; ; at = filepath.Dir(at) {
		if found && at == mod.Dir {
			in.file(filepath.Join(at, ModFile), content)
			return
		}
		in.add(inputMissing, filepath.Join(at, ModFile), "")
		if filepath.Dir(at) == at {
			return
		}
	}
}

func hashOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// hashOfDir hashes the names that can matter to a build: those of source
// files in Varemara, C and assembly. A program that is built into the
// directory of its package does not change it.
func hashOfDir(entries []fs.DirEntry) string {
	var names strings.Builder
	for _, e := range entries {
		switch filepath.Ext(e.Name()) {
		case SourceExt, ".c", ".h", ".s", ".S":
			if !e.IsDir() {
				names.WriteString(e.Name() + "\n")
			}
		}
	}
	return hashOf([]byte(names.String()))
}

// asset records the selection conditions as well as the bytes actually lowered.
func (in *inputs) asset(dir, name string, data []byte) {
	if in == nil {
		return
	}
	for {
		part, rest, more := strings.Cut(name, "/")
		if !more {
			break
		}
		dir = filepath.Join(dir, part)
		in.add(inputAssetDir, dir, "")
		name = rest
	}
	in.add(inputAsset, filepath.Join(dir, name), hashOf(data))
}

// same reports whether the input is as it was.
func (i input) same() bool {
	switch i.Kind {
	case inputAssetDir:
		info, err := os.Lstat(i.Path)
		if err != nil || !info.IsDir() {
			return false
		}
		_, err = os.Lstat(filepath.Join(i.Path, "vare.mod"))
		return os.IsNotExist(err)
	case inputAsset:
		info, err := os.Lstat(i.Path)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		fallthrough
	case inputFile:
		content, err := os.ReadFile(i.Path)
		return err == nil && hashOf(content) == i.Sum
	case inputDir:
		entries, err := os.ReadDir(i.Path)
		return err == nil && hashOfDir(entries) == i.Sum
	case inputMissing:
		_, err := os.Stat(i.Path)
		return os.IsNotExist(err)
	}
	return false
}

// A manifest is the file that goes with the program of an entry.
type manifest struct {
	Program string // the hash of the program
	Inputs  []input
}

// An entry is the place in the cache of the program that a build with some
// options gives.
type entry struct {
	dir     string // of the entries
	name    string // the path of its files without their ending
	library bool   // the program is one of the library: it has no inputs but the compiler
}

// openEntry returns the entry for a build, or nil for one that the cache
// does not serve: only the native backend has it, and only for a program that
// uses no C, since what the C compiler reads is not known; a build that keeps what
// it was made of must make it, and a library that a test gave is unknown.
func openEntry(opts Options, path string) *entry {
	if opts.Cache == "" || opts.Backend != BackendNative || opts.Loader.Layer != LayerSys || opts.Keep != "" || opts.Stack || opts.Flow != "" || opts.Loader.Std != nil {
		return nil
	}
	id := compilerID()
	if id == "" {
		return nil
	}
	name := entryName(opts, path, id)
	if name == "" {
		return nil
	}
	dir := filepath.Join(opts.Cache, programsDir)
	return &entry{dir: dir, name: filepath.Join(dir, name), library: opts.Library}
}

// entryName returns the name of the entry for a build by the compiler with
// the number id, or "" for a package without an absolute path.
func entryName(opts Options, path, id string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	if opts.Library {
		abs = StdModule + ":" + path // no directory has this path
	}
	parts := []any{cacheFormat, id, abs, opts.Test, opts.Loader.Bench, opts.NoBoundsCheck, opts.NoFate, opts.NoSIMD, opts.CPU}
	if opts.MinOS != "" {
		parts = append(parts, "min-os", opts.MinOS)
	}
	if opts.Test && opts.MemSites {
		// The program of a test that keeps a history has the positions of
		// its memory operations (SPEC §27.2): it is another program. The key
		// of every other build is what it was.
		parts = append(parts, "mem-sites")
	}
	if target := targetOf(opts.Target, "").String(); target != hostTarget() {
		// The key of a program for this machine is what it was.
		parts = append(parts, "target", target)
	}
	if targetOf(opts.Target, "").System == systemAndroid {
		// The version of Android that the program is for (SPEC §23.1).
		parts = append(parts, "android-api", opts.androidAPI())
	}
	if opts.StrictC {
		// The C of -strict-c is another program (SPEC §22.11): the key of
		// every other build is what it was.
		parts = append(parts, "strict-c")
	}
	if len(opts.Loader.Tags) > 0 {
		// The words of -tags choose files (SPEC §24.4).
		parts = append(parts, "tags", strings.Join(opts.Loader.Tags, ","))
	}
	if opts.Counters {
		// The program with the counters of statements is another program
		// (SPEC §22.3): the key of every other build is what it was.
		parts = append(parts, "counters", strings.Join(opts.CoverPkgs, ","), opts.CoverMode)
	}
	if opts.Test && opts.Loader.Profile {
		// The program of a test that can write a CPU profile has the packages
		// that write it (SPEC §25.6): it is another program.
		parts = append(parts, "cpu-profile")
	}
	if opts.Test && opts.Loader.MemProfile {
		// So does the one that can write a memory profile, and it is not the
		// same program as the one with the CPU profile.
		parts = append(parts, "mem-profile")
	}
	if opts.Test && opts.Loader.Evidence != nil {
		// The program that writes the evidence of its tests is another
		// program (SPEC §28.3), and the limit and the line "build" are in
		// its function main.
		parts = append(parts, "evidence", opts.Loader.Evidence.Limit, opts.Loader.Evidence.Build)
	}
	if opts.Profile != "" {
		// A program with the nil checks of the safety profile is another one
		// (SPEC §22.8). The key of every other build is what it was; the line
		// of a vare.mod is one of the inputs of the entry.
		parts = append(parts, "profile", opts.Profile)
	}
	if opts.StackLimit > 0 {
		// A build that another one with a larger limit passed (SPEC §22.9). The key
		// of every other build is what it was.
		parts = append(parts, "stack", opts.StackLimit)
	}
	if opts.Debug {
		// A program with debug information is another one. The key of every
		// other build is what it was.
		parts = append(parts, "debug")
	}
	key, err := json.Marshal(parts)
	if err != nil {
		return ""
	}
	return hashOf(key)
}

// compilerID returns what tells this compiler, with the standard library
// inside it, from any other: the number that the Go command gives to what it
// built, or scripts/build.sh to a compiler of a commit, or the hash of the
// executable. It returns "" when neither can be read.
func compilerID() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	if f, err := elf.Open(path); err == nil {
		var id []byte
		if s := f.Section(".note.go.buildid"); s != nil {
			id, err = s.Data()
		}
		if closeErr := f.Close(); closeErr == nil && err == nil && len(bytes.Trim(id, "\x00")) > 64 {
			return hashOf(id)
		}
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return hashOf(content)
}

const (
	manifestExt = ".json"
	programExt  = ".program"
)

// load writes the program of the entry to the output. It reports false
// when there is no entry that can be used; the build then goes on.
func (e *entry) load(output *Output) bool {
	data, err := os.ReadFile(e.name + manifestExt)
	if err != nil {
		return false
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || len(m.Inputs) == 0 && !e.library {
		return false
	}
	for _, i := range m.Inputs {
		if !i.same() {
			return false
		}
	}
	program, err := os.ReadFile(e.name + programExt)
	if err != nil || hashOf(program) != m.Program {
		return false
	}
	err = output.create(obj.TagExeWriteFailed, 0o755, func(w io.Writer) error {
		_, err := w.Write(program)
		return err
	})
	if err != nil {
		return false
	}
	// An entry that is used is not an old one. Without the new time it is
	// removed too early, and then built again.
	now := time.Now()
	_ = os.Chtimes(e.name+manifestExt, now, now)
	_ = os.Chtimes(e.name+programExt, now, now)
	return true
}

// store makes the entry from the program in the file output. An entry that
// cannot be written is left out: the next build does its work again.
func (e *entry) store(output string, in *inputs) {
	if in.bad || len(in.list) == 0 && !e.library {
		return
	}
	program, err := os.ReadFile(output)
	if err != nil {
		return
	}
	data, err := json.Marshal(manifest{Program: hashOf(program), Inputs: in.list})
	if err != nil {
		return
	}
	if err := os.MkdirAll(e.dir, 0o755); err != nil {
		return
	}
	e.trim(time.Now())
	// The two files are written one after the other. Another build may
	// read the new program with the old list, or stop in between: the hash
	// in the list says so.
	if replaceFile(e.name+programExt, program) == nil {
		_ = replaceFile(e.name+manifestExt, data)
	}
}

// replaceFile writes a file in one step: who reads it finds the old bytes or
// the new ones.
func replaceFile(name string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(name), "new-*")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), name)
	}
	if err != nil {
		_ = os.Remove(file.Name())
	}
	return err
}

// trim removes the entries that nothing used for a long time. It looks at
// them once a day: the time of the file "trimmed" says when it last did.
func (e *entry) trim(now time.Time) {
	mark := filepath.Join(e.dir, "trimmed")
	if info, err := os.Stat(mark); err == nil && now.Sub(info.ModTime()) < cacheTrim {
		return
	}
	if err := os.WriteFile(mark, nil, 0o644); err != nil {
		return
	}
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		return
	}
	for _, f := range entries {
		if info, err := f.Info(); err == nil && now.Sub(info.ModTime()) > cacheAge {
			_ = os.Remove(filepath.Join(e.dir, f.Name()))
		}
	}
}

// TagCacheCleanFailed is the tag of the error of CleanCache.
const TagCacheCleanFailed = "CacheCleanFailed"
