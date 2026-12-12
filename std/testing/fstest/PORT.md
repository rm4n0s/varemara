# `testing/fstest`, ported

Source: Go 1.27.3, `reference/go/src/testing/fstest` (`mapfs.go`, `testfs.go` and their tests), and the function `TestReader` of `reference/go/src/testing/iotest/reader.go`; BSD 3-Clause, see `third_party/go/LICENSE`.

The package has `MapFS`, a file system that is a map in memory, and `TestFS`, which tests any file system. All of Go's package is here but the method `Sub` of `MapFS`.

`go run ./cmd/portcheck testing/fstest` prints nothing for this package.

## Changed

- **`TestFS` fails with one tag, `Misbehaves`**, whose metadata has the lines that say what it found (`errors`) and their number (`count`). In Go the error wraps a list of errors, for `errors.Is`. `sub` is the directory when only its `fs.Sub` misbehaves.
- **`TestFS` closes each file once**, since `Close` gives its memory back (`std/io/fs/PORT.md`). Go closes twice and looks that nothing crashes.
- **`TestFS` finds leaks by itself** when it is called from a test: what it opens and reads comes from `context.allocator` and is freed, so what is left is a leak of the file system.
- **What `TestReader` of Go's `testing/iotest` does is in `reader.vare`**, with the rule of `io.ReaderAt` here: the bytes at the end come without an error, and `EOF` only when there is none.
- **An entry of a `MapFS` points to its `MapFile`.** A directory that the map has no entry for is one variable of the package. Nothing is allocated for either.
- **The children of a directory are gathered in one pass over the map**, in which an entry of the map replaces the directory that a longer name stands for; Go has a second map for these.
- The methods of `MapFS` that return new memory take an allocator at the end, as the interfaces of `io/fs` say.

## Left out

| What | Why |
|---|---|
| `MapFS.Sub` | it returns an `fs.FS`, which would be new memory that nobody could free; `fs.Sub(m, dir)` returns the value `fs.Subtree` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `fs.ErrNotExist` in a `PathError` | the tag `NotExist` of `MapFS.Open`, `MapFS.ReadLink` and `MapFS.Lstat` | `op`, `path` |
| `fs.ErrInvalid` in a `PathError` | the tag `Invalid` of `MapFS.ReadLink` (the file is no link), and of `Seek`, `ReadAt` and the `Read` of a directory on an open file | `op`, `path` |
| `io.EOF` | the tags `EOF` of the `Read`, the `ReadAt` and the `ReadDir` of an open file | |
| the error of `TestFS` | the tag `Misbehaves` of `TestFS` | `errors`, `count`, `sub` |

## Memory

- A `MapFS` and the `MapFile`s belong to the program. The names of the entries are parts of its keys.
- `MapFS.Open(name, a)` allocates the open file, its name and for a directory the list of its children in `a`; its `Close` gives them back.
- `MapFS.ReadFile`, `MapFS.ReadDir`, `MapFS.Glob` and `MapFS.ReadLink` allocate what the functions of `io/fs` with these names allocate, and the caller frees it in the same way.
- `MapFS.Stat` and `MapFS.Lstat` return values; what they need on the way is from `context.allocator`, and freed.
- `TestFS` uses `context.temp` for its lists and texts, and `context.allocator` for what it asks of the file system, which it frees.

## SIMD

Go has no assembly for this package, and it has no loop over bytes: it is for tests.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `mapfs_test.go` | 4 | 4 | |
| `testfs_test.go` | 4 | 4; `TestTestFSWrappedErrors` is `TestTestFSErrors`, which reads the metadata | |

Three tests are of this port: `TestMapFSTags` (every tag with its route), `TestMapFSChildren` (a directory that the map has and that has files) and `TestFindsMistakes` (seven file systems that lie, each in one way, and what `TestFS` says of them).

`iofs_test.vare` has the tests of `io/fs` that need a file system, and `dirfs_test.vare` the ones of `os.DirFS` and `os.CopyFS` that call `TestFS`: a test of those packages cannot import this one.
