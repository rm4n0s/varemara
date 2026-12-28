# `io/fs`, ported

Source: Go 1.27.3, `reference/go/src/io/fs` (all of its files), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the interfaces of a file system (`FS`, `File`, `ReadDirFile`, and `ReadDirFS`, `ReadFileFS`, `ReadLinkFS`, `StatFS`, `GlobFS`, `SubFS`), what describes a file (`FileInfo`, `DirEntry`, `FileMode`), and the functions that work on any file system. All of Go's package is here, but for the error values and the types that are metadata.

`go run ./cmd/portcheck io/fs` prints nothing for this package.

## Changed

**`FileInfo` and `DirEntry` are values**, where Go has interfaces that every file system implements with types of its own. An interface needs memory behind it: a `Stat` would allocate, and a list of entries would be a block for each. So a file system fills in a `FileInfo` with `NewFileInfo` and an entry with `NewDirEntry`, and what it would keep in a type of its own goes into `sys` and `src`, which are `any`. `os` has had such values since step 11.15; they are these now, and `os.FileInfo`, `os.DirEntry` and `os.FileMode` are aliases, as in Go.

**A `File` is freed by its `Close`.** `Open` allocates it, and nothing of it is used after `Close`, which is called once. (In Go a second `Close` fails with `ErrClosed`.) The name of the `FileInfo` that `File.Stat` returns may be in the file, so it may be gone then too.

**The function of a walk returns a bool** and gets Go's three parameters, as the ones of `path/filepath` (`std/path/filepath/PORT.md`, which has the table of what stands for Go's `return`, and an example): false is `SkipDir`, and a failure of the function ends the walk. An error of the walk itself is handed to the function, lent (SPEC §9.6): the walk holds it, and a function that ends the walk with it fails with `err.Clone()`. `WalkDir` calls the function for a directory with a nil error and reads the directory then; when the reading fails, it calls it a second time for the same directory, with the error of `ReadDir`, and true and false both go on with what comes after the directory. When the `Stat` of the root fails, the function is called once, with the zero `DirEntry` and the error, and `WalkDir` returns without a failure unless the function fails. Nothing below a directory that could not be read is visited: Go's `ReadDir` can return entries beside its error, which Go's walk goes through; the one here gives a list or fails. `filepath.WalkDir` takes this `WalkDirFunc`.

| Go | Here | Why |
|---|---|---|
| `Open(name string) (File, error)` of `FS` | `Open(name string, a mem.Allocator = context.allocator) File cant NotExist, Permission, Invalid` | the file is new memory; the tags are the errors that Go's comment asks for |
| `ReadDir(n int) ([]DirEntry, error)` of `ReadDirFile` | `ReadDir(n int, a mem.Allocator = context.allocator) []DirEntry cant EOF` | new memory |
| `ReadDir`, `ReadFile`, `ReadLink`, `Glob` of the interfaces, and the functions of these names | the same with `a mem.Allocator = context.allocator` at the end | new memory |
| `func Sub(fsys FS, dir string) (FS, error)` | `func Sub(fsys FS, dir string) Subtree cant Invalid` | a `Subtree` is a value that holds `fsys` and `dir`: an interface in its place would need memory that nobody could free |
| `func FileInfoToDirEntry(info FileInfo) DirEntry` | `func FileInfoToDirEntry(info *FileInfo) DirEntry` | the entry keeps the pointer |
| `type WalkDirFunc func(path string, d DirEntry, err error) error` | `type WalkDirFunc func(path string, d DirEntry, err error) bool cant` | above |
| `func FormatFileInfo(info FileInfo) string`, `func FormatDirEntry(dir DirEntry) string`, `func (m FileMode) String() string` | the same with an allocator at the end | new memory |
| | `NewFileInfo`, `FileInfo.WithName`, `FileInfo.FileID`, `FileInfo.WithFileID`, `NewDirEntry`, the type `InfoFunc` | not in Go: what makes the two values. `FileID` is what `os.SameFile` compares, which Go reads from `Sys()` |

- **A `Subtree` passes an error on as it is**, so its `path` is the path in the file system behind it, `dir/name`. Go takes the directory off (`fixErr`), which changes an error that another function made.
- **`Sub` with `dir` "." returns a `Subtree` of the whole**, where Go returns `fsys` itself.
- **The `Sub` of a `SubFS` returns an `FS` that belongs to the file system**, which the caller does not free. A `Subtree` has no `Sub` of its own: `fs.Sub(sub, "x")` makes a `Subtree` of it.
- **`Stat` of a file system that has only `Open`** gives the `FileInfo` the base name of the `name` that it was given, because the name of the file is gone when it is closed.

The limit of the directories in a pattern of `Glob`, 10000 as in Go, is 1000 in a module of WebAssembly, whose engine has about 1 MB for calls (`depth_wasm32.vare`).

## Left out

| What | Why |
|---|---|
| `ErrInvalid`, `ErrPermission`, `ErrExist`, `ErrNotExist`, `ErrClosed` | they are tags (next section) |
| `PathError`, `PathError.Error`, `PathError.Timeout`, `PathError.Unwrap` | its fields are the metadata `op` and `path`, and what it wraps is the tag |
| `SkipDir`, `SkipAll` | the function of a walk returns false, or fails with a tag of its own |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrNotExist`, `ErrPermission`, `ErrInvalid` of `Open` | the tags `NotExist`, `Permission` and `Invalid` of `FS.Open`, which stand for the tags of these names of every file system: `err.Tag == fs.FS.Open.NotExist` | `op` ("open"), `path` |
| the same errors of the other functions | what the file system fails with; `os.IsNotExist`, `os.IsExist` and `os.IsPermission` answer for the tag of that name of any function | |
| `ErrInvalid` of `Sub`, of `ReadLink` on a file system without links, and of a name that is not valid in a `Subtree` | the tags `Invalid` of `Sub`, `ReadLink`, `Subtree.Open`, `Subtree.ReadDir`, `Subtree.ReadFile`, `Subtree.ReadLink` and `Subtree.Lstat` | `op`, `path` |
| "not implemented" of `ReadDir` | the tag `NotImplemented` of `ReadDir` | `op`, `path` |
| `path.ErrBadPattern` of `Glob` | the tag `BadPattern` of `Glob`, also from the `Glob` of a `Subtree` | `pattern` |
| "invalid result from inner fsys Glob" | the tag `InvalidResult` of `Subtree.Glob` | `name`, `dir` |
| `io.EOF` | the tags `EOF` of `File.Read` and `ReadDirFile.ReadDir` | |
| | the tag `NotExist` of `DirEntry.Info`, for the zero `DirEntry`, which is a nil interface in Go | `op`, `path` |

## Memory

- `ReadFile(fsys, name, a)` allocates the contents, one block of `a`, which the caller frees with `free(data, a)`. The contents of an empty file are no block: `data` is empty and not nil.
- `ReadDir(fsys, name, a)` allocates the list, one block of `a`, which the caller frees with `free(list, a)`. The names are in that block or in the file system, never in the file.
- `Glob(fsys, pattern, a)` allocates the list with its names, one block of `a`, freed with `free(matches, a)`; nil when there is no match.
- `ReadLink(fsys, name, a)`, `FormatFileInfo(info, a)`, `FormatDirEntry(dir, a)` and `FileMode.String(a)` allocate a string, which the caller frees with `strings.Free(s, a)`.
- `Sub`, `Stat`, `Lstat`, `NewFileInfo`, `NewDirEntry` and `FileInfoToDirEntry` return values that hold no memory, only views of what they were given. `DirEntry.Name` and `FileInfo.Name` do not allocate.
- `WalkDir` takes the lists and the paths from `context.allocator` and frees them as it goes; so do `Stat` with the file that it opens, and a `Subtree` with the names that it joins.

## SIMD

Go has no assembly for this package. `ValidPath` looks at each byte of a short path for a slash; `utf8.ValidString`, which it calls first, has its own entry in `std/unicode/utf8/PORT.md`. There is no other loop.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

`testing/fstest` and `os` import this package, so Go's tests that need a file system are of the package `fs_test`, as in Go, in the files with Go's names.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `fs_test.go` | 1 | 1 | |
| `format_test.go` | 2 | 2 | |
| `glob_test.go` | 4 | 4, `TestGlobError` as a part of `TestGlob` | |
| `readdir_test.go` | 3 | 2 | `TestReadDirPath`: it compares the paths of two errors, which a `Subtree` and an `fsOnly` pass on as they are |
| `readfile_test.go` | 2 | 1 | `TestReadFilePath`, the same |
| `readlink_test.go` | 2 | 2 | |
| `stat_test.go` | 1 | 1 | |
| `sub_test.go` | 1 | 1; the path of the error is the one in the file system behind | |
| `walk_test.go` | 3 | 3 | |
| `example_test.go` | 5 examples | | the program below has their cases |

Seven tests are of this port: `TestTags` (every tag with its route), `TestOpenOnly` (a file system that has only `Open`, and the files that stay open: none) and `TestFileInfo` in `varemara_test.vare`, `TestWalkDirReadError` and `TestWalkDirRootError` in `varemara_test.vare` too (the calls of a walk with an error, with a file system that says which directory cannot be read), and, of the package `fs_test`, `TestWalkDirSkip` in `walk_test.vare` and `TestReadEmptyFile` in `readfile_test.vare`.

The program `testdata/run/19.10-fs` uses the package over a map in memory and over a directory of the system; its output is what the same program prints in Go.
