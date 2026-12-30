# `vare/mod`, the port of the compiler's `internal/mod`

Source: the compiler's own `internal/mod` (step 44.1), in Go: `semver.go` (itself ported from `golang.org/x/mod/semver` of Go 1.27.3, Copyright (c) 2018 The Go Authors, BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`), `modfile.go`, `hash.go` (the hash is Go's `h1` of `golang.org/x/mod/sumdb/dirhash`, written anew in hex) and `dir.go`. It is what the tools of the modules (`tools/mod`, SPEC §25.7, steps 44.2 to 44.4) need of them; the choice of versions (`mvs.go`, `graph.go`) is not ported, since the tools ask the compiler for the list (`varemara dev modgraph`). `cmd/portcheck` has nothing to say about it (there is no Go package of this name to compare with). `internal/frontcompat.TestModHash` holds the two hashes to each other.

## What it does

- **`vare.mod`.** `ParseModFile(content, a)` reads the file as the compiler does, with the same messages for the lines that are wrong (`File.Errors`), and keeps every line of the text: `File.Format(a)` writes it again byte for byte, and `SetRequire` and `DropRequire` change only the line of the module (a new line goes into the last block `require`, after the last line `require`, or at the end after an empty line; a block whose last line goes is removed unless a comment is left in it). The compiler's `Format` writes the file from what it means and forgets the comments: a tool that changes a user's file keeps them (step 44.2, task 1).
- **Versions.** `IsVersion`, `Major`, `Prerelease`, `CompareVersions` and `SortVersions`, as in the compiler.
- **Hash and `vare.sum`.** `HashDir(dir, a)` is the hash of the compiler's `HashDir`; `ParseSum`, `NewSum`, `Sum.Lookup`, `Sum.Add`, `Sum.Remove`, `Sum.Len` and `Sum.Format` the file.
- **Where a module lies.** `CacheDir`, `ModuleDir`; and, for the tools that fetch, `MajorSuffix` and `RepoPath` (the path of the repository of a module: its path without the last part `/vN`, SPEC §25.7), and `PathForVersion` (step 44.3, with the compiler's: a line `require` whose path and version disagree is a mistake of the file).

## The exported names

| Name | Signature | Does |
|---|---|---|
| `FileName`, `SumFileName` | constants | `vare.mod`, `vare.sum` |
| `File`, `Require`, `Replace`, `SyntaxError` | structs | a `vare.mod` that was read, its lines, a line that is wrong |
| `ParseModFile` | `func ParseModFile(content []byte, a mem.Allocator = context.allocator) *File` | reads the file |
| `File.Required`, `File.Replacement` | `func (f *File) Required(path string) (string, bool)` | the version of a module that the file requires, the directory that replaces it |
| `File.SetRequire`, `File.DropRequire` | `func (f *File) SetRequire(path, version string)` | change the lines `require` |
| `File.Format`, `File.Free` | `func (f *File) Format(a mem.Allocator = context.allocator) []byte` | the text; the memory back |
| `ValidPath` | `func ValidPath(path string) bool` | a module path or an import path |
| `IsVersion`, `Major`, `Prerelease`, `CompareVersions`, `SortVersions` | as in the compiler | the order of versions |
| `HashDir` | `func HashDir(dir string, a mem.Allocator = context.allocator) string cant HashReadFailed` | the hash of a module |
| `Sum`, `NewSum`, `ParseSum` | `func ParseSum(content []byte, a mem.Allocator = context.allocator) *Sum` | a `vare.sum` |
| `Sum.Lookup`, `Sum.Add`, `Sum.Remove`, `Sum.Len`, `Sum.Format`, `Sum.Free` | | its lines |
| `CacheDir`, `ModuleDir` | `func CacheDir(a mem.Allocator = context.allocator) string cant NoModuleDir` | the directory of modules, and a module's place in it |
| `MajorSuffix`, `RepoPath` | `func RepoPath(path string) string` | the part `/vN` of a path, and the path of the repository |
| `PathForVersion` | `func PathForVersion(path, version string, a mem.Allocator = context.allocator) string` | the path that a module must have at a version (step 44.3): with `/vN` for a version of 2 or more |

## Changed

| The compiler's `internal/mod` | Here | Why |
|---|---|---|
| `ParseModFile` returns the errors beside the `File` | they are `File.Errors`, freed with the `File` | one owner for the memory |
| `File.Format` writes the file from what it means | the lines as they were read, with the changes | a tool keeps the comments and the order of a user's file (step 44.2, task 1) |
| `HashDir` walks the tree with `filepath.WalkDir` | `collect` reads each directory with `os.ReadDir`, and all the paths are sorted at the end | a path sorts before the files of its directory (`a.vare` before `a/`) only when all are sorted together; the tags are the function's own |
| `Sum` is a map | a list, sorted by `Format` | the file is a few lines |
| `CacheDir` with `internal/mod.UserCacheDir` | `moduleCacheBase` reads `XDG_CACHE_HOME` or `$HOME/.cache` on macOS and calls `os.UserCacheDir` elsewhere | The compiler and its tools share the module cache. The application cache uses `~/Library/Caches` on macOS and `LocalAppData` on Windows. |

## Left out

`mvs.go` and `graph.go` (the choice of versions, `Resolve`, `Check`, `Owner`): what a build does stays in the compiler (SPEC §25, "What stays in the compiler"), and the tools ask it with `varemara dev modgraph`.

## Errors and their tags

| Function | Tag | When |
|---|---|---|
| `HashDir` | `HashReadFailed` | a file cannot be read |
| `collect` (through `HashDir`) | `HashReadFailed`, `BadModuleFile` | a directory cannot be read; a link or another file that is no regular file, a name with a line break |
| `CacheDir` | `NoModuleDir` | the user has no cache directory |

A line of a file that is wrong is no failure: it is an entry of `File.Errors` or `Sum.Errors`, with its line, its offset and the compiler's message.

## Memory

A `File` and a `Sum` are blocks of the allocator that they were made with, which their `Free` gives back (their strings are views of that memory, good until the next change); `Format` and `HashDir` give one block of the allocator that they are given. `HashDir` works in an arena of its own and reads each file into a block of the heap, which it frees before the next. `TestModFileMemory` and `TestHashMemory` check, under the tracking allocator, that nothing is left after the edits and the frees.

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: none has a version. `parseInt`, `parsePrerelease`, `isBadNum`, `isNum`, `compareInt`, `comparePrerelease` and `nextIdent` go over the bytes of one version (a dozen); `ValidPath` and `validName` over one path or name; `validHash` over 64 digits; `File.Format`, `Sum.Format`, `put` and `appendString` copy a few lines of a file of a few lines; `collect` goes over the entries of a directory, one system call at a time, and `HashDir` hashes each file with `crypto/sha256`, whose loop has the versions of that package.

## Tests

| Test | What it holds |
|---|---|
| `TestIsVersion`, `TestMajorPrerelease`, `TestCompareVersions`, `TestSortVersions` | the compiler's tests of the order of versions |
| `TestMajorSuffix` | the part `/vN` and the path of the repository |
| `TestParseModFile`, `TestParseModFileErrors`, `TestParseModFileOffsets`, `TestValidPath`, `TestRequiredAndReplacement` | the compiler's tests of `vare.mod`, and each file written again as it was read |
| `TestEdits` | `SetRequire` and `DropRequire` in a block, on a line, in a file without one and without a last line feed, with the comments kept |
| `TestHashDir`, `TestHashDirEmpty`, `TestHashDirErrors` | the hash worked out by hand, what changes it, the errors with their routes |
| `TestSum`, `TestSumErrors`, `TestCacheDir`, `TestModuleDir` | the compiler's tests of `vare.sum` and of the directory of modules |
| `TestModFileMemory`, `TestHashMemory` | nothing is left behind |
