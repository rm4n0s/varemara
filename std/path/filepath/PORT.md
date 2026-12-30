# `path/filepath`, ported

Source: Go 1.27.3, `reference/go/src/path/filepath` (`path.go`, `path_unix.go`, `match.go`, `symlink.go`, and the tests `path_test.go`, `match_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package works on the paths of the operating system: `Clean`, `Join`, `Split`, `SplitList`, `Dir`, `Base`, `Ext`, `IsAbs`, `IsLocal`, `Localize`, `Abs`, `Rel`, `ToSlash`, `FromSlash`, `VolumeName`, `Match`, `Glob`, `EvalSymlinks`, and the two walks of a tree of files, `Walk` and `WalkDir`. The functions that work on the text of a path alone are in `internal/filepathlite`, as in Go. All of Go's package for Unix is here.

`go run ./cmd/portcheck path/filepath` prints nothing for this package.

The port follows Go's file names and declarations. The two versions of `cleanGlobPath` from `match.go` live in `path_unix.vare` and `path_windows.vare`. Symbolic link resolution uses the same root-length calculation for the original path and each link target.

## Changed

**The function of a walk returns a bool.** In Go a `WalkFunc` is `func(path string, info fs.FileInfo, err error) error` and an `fs.WalkDirFunc` is `func(path string, d fs.DirEntry, err error) error`; the error that it returns is `nil` to go on, `SkipDir` to skip a directory, `SkipAll` to end the walk, or any other error, which ends the walk and is what `Walk` returns. Here (steps 11.16 and 53.6 of the plan):

| Go | Here |
|---|---|
| `type WalkFunc func(path string, info fs.FileInfo, err error) error` | `type WalkFunc func(path string, info fs.FileInfo, err error) bool cant` |
| `fs.WalkDirFunc`, `func(path string, d fs.DirEntry, err error) error` | `fs.WalkDirFunc`, `func(path string, d fs.DirEntry, err error) bool cant` (a type of this package until step 19.10) |
| `func Walk(root string, fn WalkFunc) error` | `func Walk(root string, fn WalkFunc) cant` |
| `func WalkDir(root string, fn fs.WalkDirFunc) error` | `func WalkDir(root string, fn fs.WalkDirFunc) cant` |
| `return nil` | `return true` |
| `return filepath.SkipDir` | `return false`: the directory is skipped, or for a file the rest of its directory |
| `return filepath.SkipAll` | the function fails with a tag of its own, which the caller of the walk finds in the error (`err.Tag.Name`, or its route) |
| `return err` | the function fails: `fail`, or `try` in front of what it calls |
| the parameter `err`: the error of `os.Lstat` for the root or for a file, or of the reading of a directory, which the function decides about | the same (the tags of `os.Lstat` and `os.ReadDir`), in the same calls and the same order. The error is **lent** to the function (SPEC §9.6): the walk holds it and frees it when the function has returned |

The function may read the error. `fail err` is a diagnostic, as for every parameter of the type `error`; a function that ends the walk with it fails with a copy, and the walk fails with the tag and the route of that error:

```go
err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) bool cant {
	if err != nil {
		if err.Tag == os.OpenFile.Permission {
			return false // a directory that may not be read: skip it, and go on
		}
		fail err.Clone() // any other error ends the walk
	}
	println(path)
	return true
})
```

A function that has no use for the error ends the walk with it: `if err != nil { fail err.Clone() }` as its first statement.

- *What the calls with an error are.* `WalkDir` calls the function for a directory with a nil error and reads the directory then; when the reading fails, it calls it a second time for the same directory, with the error, and true and false both go on with what comes after the directory. `Walk` reads the names of a directory before it calls the function for it, and hands it the error of that reading in that one call; it also hands over the error of the `os.Lstat` of a file, and goes on whatever the function returns. A root that `os.Lstat` cannot describe is one call, and the walk then returns without a failure unless the function fails.
- *The zero value where Go has nil.* For a root that cannot be described `d` is the zero `fs.DirEntry`, and for a file that cannot be described `info` is the zero `fs.FileInfo`: their names are empty, where the methods of Go's nil would panic.
- *Nothing below a directory that could not be read is visited.* Go's `os.ReadDir` can return entries beside its error, which Go's walk goes through when the function returns nil; the reading here gives a list or fails.
- *The path that the function gets is memory of the walk*, freed when the function returns; a function keeps `strings.Clone(path)`. The `fs.DirEntry` of `WalkDir` is gone with the list of its directory in the same way, and the name of the `fs.FileInfo` of `Walk` is a part of the path.
- *`Walk` reads the names of a directory with `os.ReadDir`* (sorted), where Go has `readDirNames` over `File.Readdirnames`.
- *Go's variable `lstat`*, which a test replaces, is not here: `Walk` calls `os.Lstat`. So `TestWalkFileError` has its files in a directory that may be read and not searched, which the system refuses to describe: `Walk` hands the `Permission` of `os.Lstat` to the function for each of the two and goes on, and `WalkDir`, which does not ask about the files, visits them all.
- *The tests that take away permissions* (`TestWalk`, `TestWalkDir`, `TestWalkUnreadable`, `TestWalkFileError`, `TestIssue51617`) ask for a user that is not root: for root they say so and stop there, where Go skips, since `testing` has no `Skip` yet.

**The other signatures:**

| Go | Here | Why |
|---|---|---|
| `func Clean(path string) string` | `func Clean(path string, a mem.Allocator = context.allocator) string` | new memory, in every case |
| `func Localize(path string) (string, error)` | `func Localize(path string, a mem.Allocator = context.allocator) string cant InvalidPath` | new memory; a tag |
| `func ToSlash(path string) string` | `func ToSlash(path string, a mem.Allocator = context.allocator) string` | new memory, in every case: the signature is the one of every system, and with the slash as the separator the result is a copy |
| `func FromSlash(path string) string` | `func FromSlash(path string, a mem.Allocator = context.allocator) string` | the same |
| `func SplitList(path string) []string` | `func SplitList(path string, a mem.Allocator = context.allocator) []string` | the list is new memory; its strings are parts of the path. For the empty path the list is nil, where Go's is empty and not nil |
| `func Join(elem ...string) string` | `func Join(elem ...string) string`, with the memory of `context.allocator`, and `func JoinIn(a mem.Allocator, elem ...string) string` | a function with a `...` parameter has no default value |
| `func Abs(path string) (string, error)` | `func Abs(path string, a mem.Allocator = context.allocator) string cant` | new memory; the error is the one of `os.Getwd`, passed on |
| `func Rel(basePath, targPath string) (string, error)` | `func Rel(basePath, targPath string, a mem.Allocator = context.allocator) string cant CantMakeRelative` | new memory; a tag |
| `func EvalSymlinks(path string) (string, error)` | `func EvalSymlinks(path string, a mem.Allocator = context.allocator) string cant` | new memory; tags |
| `func Dir(path string) string` | `func Dir(path string, a mem.Allocator = context.allocator) string` | new memory |
| `func Match(pattern, name string) (matched bool, err error)` | `func Match(pattern, name string) (matched bool) cant BadPattern` | a tag |
| `func Glob(pattern string) (matches []string, err error)` | `func Glob(pattern string, a mem.Allocator = context.allocator) (matches []string) cant BadPattern` | new memory; a tag |

- *Go's `walkSymlinks` is a part of `EvalSymlinks`*, so that its two tags are ones that a program can name.
- *`Glob` returns one block*: the list, and the bytes of the names behind it, freed with `free(matches, a)`. While it runs it gathers the names in a list of `context.allocator` (`matchList`), which it frees; Go appends to a slice. The recursive calls in Go use a growing goroutine stack. Here `globWithLimit` stores the pending components as views of the pattern in a dynamic array, frees it on return, and frees each intermediate match list after expanding it. `globWithLimit` and `glob` return a bool, false for a bad pattern, where Go's return `ErrBadPattern`.
- *`glob` reads a directory with `os.ReadDir`*, which sorts, where Go opens it, reads `Readdirnames` and sorts.
- *`Match`, `matchChunk` and `getEsc`* are changed as the ones of `path` (`std/path/PORT.md`). On Windows the backslash does not escape, as in Go.

The limit of the directories in a pattern of `Glob`, 10000 as in Go, is 1000 in a module of WebAssembly, whose engine has about 1 MB for calls (`depth_wasm32.vare`).

## Left out

| What | Why |
|---|---|
| `ErrBadPattern` | it is the tag `BadPattern` of `Match` and of `Glob` |
| `SkipDir` | the function of a walk returns false |
| `SkipAll` | the function of a walk fails with a tag of its own |
| `HasPrefix` | deprecated in Go: it is `strings.HasPrefix` |

Go's files `path_plan9.go` and `symlink_plan9.go` are not ported.

## Windows

`path_windows.vare` is Go's `path_windows.go` and `symlink_windows.go`: `abs`, `join`, `splitList`, `toNorm`, `normBase` and `evalSymlinks`; `path_unix.vare` has the same for the other systems. `Match`, `Glob`, `EvalSymlinks` and `Join` do on Windows what Go's do: no escaping, the name of a volume in front, the canonical spelling of each name. What differs:

- `Abs` fails with `Failed` (`op` "abs", `path`, `errno`, `text`) for what the system says is no path, and `EvalSymlinks` with `NotExist` and `Failed` of `normBase` for a name that is not there; Go returns the error of `syscall`.
- `strings.EqualFold` and `strings.ToUpper` of Go's `join` and `toNorm` are the same functions here.
- The full path and the long path of a name are asked for in the layer to the system (`runtime.FullPath`, `runtime.LongPath`), which hand the names over as UTF-16.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrBadPattern`, "syntax error in pattern" | the tag `BadPattern` of `Match` and the tag `BadPattern` of `Glob`, with the same message | `pattern`, the whole pattern |
| the error of `Rel`, "Rel: can't make X relative to Y" | the tag `CantMakeRelative` of `Rel`, "Rel: can't make the path relative" | `target` and `base`, the two paths as they were given |
| the error of `Localize`, "invalid path" | the tag `InvalidPath` of `Localize`, with the same message | `path` |
| `syscall.ENOTDIR` from `EvalSymlinks` | the tag `NotDirectory` of `EvalSymlinks`, "not a directory" | `path`, the file |
| "EvalSymlinks: too many links" | the tag `TooManyLinks` of `EvalSymlinks`, with the same message, after 255 links | `path`, as it was given |
| the errors of `os.Lstat` and `os.Readlink` from `EvalSymlinks` | their tags, passed on: `os.IsNotExist(err)` for a link to nothing | as there |
| the error of `os.Getwd` from `Abs` | the tags of `os.Getwd`, passed on | as there |
| the errors that a walk hands to its function, and the ones that it returns | handed over: the tags of `os.Lstat` and `os.ReadDir` (`os.OpenFile`, `os.File.ReadDir`). `Walk` and `WalkDir` fail with the error of their function only, passed on | as there |

## Memory

- `Clean(path, a)` and `Dir(path, a)` allocate: the path is one block of `a`, also when it is equal to the argument, which the caller frees with `strings.Free(path, a)`.
- `Join(elem...)` allocates from `context.allocator` and `JoinIn(a, elem...)` from `a`: one block, freed with `strings.Free`. When all the elements are empty the path is "" and no memory. What it joins before it cleans is a second block of the same allocator, freed before it returns.
- `ToSlash(path, a)`, `FromSlash(path, a)` and `Localize(path, a)` allocate a copy of the path, freed with `strings.Free`.
- `Abs(path, a)` allocates the path in `a`; the directory of the process is memory of `context.allocator`, freed before it returns.
- `EvalSymlinks(path, a)` allocates the path in `a`, freed with `strings.Free`. What it builds on the way is memory of `a` too, freed before it returns, also when it fails.
- `Rel(basePath, targPath, a)` allocates the path in `a`; the two paths that it cleans and the buffer that it builds are memory of `context.allocator`, freed before it returns.
- `SplitList(path, a)` allocates the list, which the caller frees with `free(list, a)`; the strings in it are parts of the path.
- `Glob(pattern, a)` allocates one block for the list and its names, which the caller frees with `free(matches, a)`; nothing when it fails or finds no file. What it gathers on the way is memory of `context.allocator`, freed before it returns.
- `Walk` and `WalkDir` allocate from `context.allocator` and free before they return, also when they fail: the list of each directory while it is walked, and each path while its function runs.
- `Split` does not allocate: the two strings are parts of the path.
- `Ext` does not allocate: the extension is a part of the path.
- `Base` does not allocate: the element is a part of the path, or one of the constants "." and "/".
- `VolumeName` does not allocate: the name is a part of the path (always "" here).
- `IsLocal` frees what it allocates, and `Match` allocates only the error when it fails.

## SIMD

- `Rel` counts the separators of the rest of the base with `bytealg.CountString`, `Match` looks for a separator with `strings.IndexByte`, and `hasMeta` for one of four bytes with `strings.ContainsAny`: these are in the lists of `internal/bytealg` and `strings`.
- `Rel` compares the two paths element by element, and `Match` walks a pattern and a name together with a decision at each byte: no loop for vectors.
- The functions of `internal/filepathlite` have their list there.

Go has no assembly for the package.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

55 tests on Windows and 45 on Unix, including `TestGlobRoot` and `TestWholeOfDirectories`. The other 43 on Unix are 33 of the 34 of `path_test.go`, 6 of the 8 of `match_test.go`, 2 for memory, and `TestWalkUnreadable` and `TestWalkRootError`. Go's tests take a directory from `t.TempDir` and go into it with `t.Chdir`; here a test makes its directory with `os.MkdirTemp`, removes it with `os.RemoveAll`, and goes back to the directory where it started. The tests of permissions need a user that is not root.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `path_test.go` | 34 | 33, ten of them in `symlink_test.vare` | the tables for Plan 9; the benchmark `BenchmarkIsLocal`. `TestDriveLetterInEvalSymlinks` is in `path_windows_test.vare` |
| `match_test.go` | 8 | 7, `TestWindowsGlob` in `path_windows_test.vare` | `TestGlobSymlink`, the benchmark `BenchmarkMatch` |
| `path_windows_test.go` | 13 | 6 | `TestWinSplitListTestsAreValid` (it asks `cmd.exe`, and the table is in `TestSplitList`), `TestEvalSymlinksCanonicalNamesWith8dot3Disabled` (it changes a setting of the disk), `TestUNC` (its cases are in `TestClean`), `TestWalkDirectoryJunction`, `TestWalkDirectorySymlink`, `TestEvalSymlinksJunctionToVolumeID`, `TestEvalSymlinksMountPointRecursion` and `TestNTNamespaceSymlink` (they make junctions with `mklink` or `mountvol`, which Wine does not have) |
| `example_test.go`, `example_unix_test.go`, `example_unix_walk_test.go` | 10 examples | | their cases are lines of the program `testdata/run/11.16-path` |

Tests that changed with the function of a walk:

- `TestWalkSkipAllOnFile`: the function fails with its tag `SkipAll` where Go's returns the error `SkipAll`, and the test asks that the walk ended with that tag and visited nothing after.
- `TestBug3486` walks the directory `unicode` of Go's source in Go, and a directory of the test with `utf16` and `utf8` here. `TestGlob` and `TestNonWindowsGlobEscape` run in the directory of the package in Go, where `match.go` is, and in a directory of the test with that file here.
- `TestClean`: Go asks that `Clean` of a clean path allocates nothing; here that every call is one block.
- `TestVolumeName` has Go's table for Windows, and elsewhere it asks for "" for five paths.
- `TestGlob` also asks, beyond Go's, that the matches are all there and sorted. `TestGlobDepth` checks the last permitted depth and the first rejected depth.

Added: `memory_test.vare` with `TestMemory` (every function that returns new memory, with the allocator of the context, each result freed the way its comment says; `Glob` with a bad pattern at both places where it is found; the two walks) and `TestNoMemory` (the functions that return a part of their argument, counted with `mem.NewFailing(-1)`). Two more tests are of this port, in `path_test.vare`: `TestWalkUnreadable` (a tree with a directory without permissions: every other file is visited by both walks) and `TestWalkRootError` (a root that is not there). Every tag is asserted by its route, which `varemara test` asks for: `Match.BadPattern` in `TestMatch`, `Glob.BadPattern` in `TestGlobError` and `TestCVE202230632`, `Rel.CantMakeRelative` in `TestRel`, `Localize.InvalidPath` in `TestLocalize`.

The tests run under the tracking allocator: no leak. The program `testdata/run/11.16-path` prints the 88 lines that the same program prints in Go: the cases of Go's examples of `path` and of this package, and a tree that is walked both ways and globbed.
