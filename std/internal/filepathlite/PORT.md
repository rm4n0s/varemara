# `internal/filepathlite`, ported

Source: Go 1.27.3, `reference/go/src/internal/filepathlite` (`path.go`, `path_unix.go`, `path_nonwindows.go`, `path_windows.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the functions of `path/filepath` that work on the text of a path alone: `Clean`, `IsLocal`, `Localize`, `ToSlash`, `FromSlash`, `Split`, `Ext`, `Base`, `Dir`, `VolumeName`, `VolumeNameLen`, `IsAbs`, `IsPathSeparator` and the two separators. Go has it so that `os` can use them without importing `path/filepath`, which imports `os`. `path/filepath` calls it for each of these. All of Go's package for Unix is here; the files for Windows and Plan 9 are not.

Only the packages of the library can import it (SPEC §4.1).

`go run ./cmd/portcheck internal/filepathlite` prints nothing for this package: all 15 exported names of Go's package are here.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Clean(path string) string` | `func Clean(path string, a mem.Allocator = context.allocator) string` | new memory, in every case |
| `func Localize(path string) (string, error)` | `func Localize(path string, a mem.Allocator = context.allocator) string cant InvalidPath` | new memory; the error is a tag |
| `func ToSlash(path string) string` | `func ToSlash(path string, a mem.Allocator = context.allocator) string` | new memory, in every case: with the slash as the separator Go returns its argument |
| `func FromSlash(path string) string` | `func FromSlash(path string, a mem.Allocator = context.allocator) string` | the same |
| `func Dir(path string) string` | `func Dir(path string, a mem.Allocator = context.allocator) string` | new memory |
| `func localize(path string) (string, error)` | `func localize(path string) bool` | it says whether the path is one of this system; `Localize` copies the path and fails |

- *`lazybuf` has its allocator*, and its `string` returns new memory in every case, as the one of `path` (`std/path/PORT.md`). The method `prepend` is in the file for Windows, which alone calls it.
- *`Clean` ends with `out.string()`* where Go has `FromSlash(out.string())`: it wrote every separator as `Separator`, and a second copy would be a second block.
- *`VolumeName` returns a part of the path* where Go passes it through `FromSlash`: no system of this library has volumes, and the name is always "".
- *`IsLocal` cleans a path with `.` or `..` in memory of `context.allocator`*, which it frees before it returns.
- *`Base` returns the constant "/"* for Go's `string(Separator)`.

## Left out

Nothing of the files for Unix. `path_windows.vare` is Go's `path_windows.go`: the names of volumes, the reserved names, `IsLocal`, `Localize` and `IsAbs`; its tests are those of `path/filepath` (`path_windows_test.vare`), as in Go. Go's `path_plan9.go` is not ported.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `errInvalidPath`, "invalid path" | the tag `InvalidPath` of `Localize`, with the same message. A program cannot name a tag of this package, so `filepath.Localize` fails with a tag of its own of the same name | `path` |

## Memory

- `Clean(path, a)` allocates: the path is one block of `a`, also when it is equal to the argument, which the caller frees with `strings.Free(path, a)`.
- `Dir(path, a)` allocates in the same way.
- `ToSlash(path, a)` and `FromSlash(path, a)` allocate: a copy of the path in `a`, which the caller frees with `strings.Free`. The empty path is no memory.
- `Localize(path, a)` allocates: a copy of the path in `a`; nothing when it fails, but the error.
- `Split` does not allocate: the two strings are parts of the path.
- `Ext` does not allocate: the extension is a part of the path.
- `Base` does not allocate: the element is a part of the path, or one of the constants "." and "/".
- `VolumeName` does not allocate: the name is a part of the path.
- `IsLocal` frees what it allocates.

## SIMD

- `localize` looks for a zero byte with `bytealg.IndexByteString`, which is in the list of `internal/bytealg`.
- `replaceStringByte` (`ToSlash`, `FromSlash`) copies a string and replaces one byte value by another: a loop over bytes that vectors do sixteen or thirty-two at a time (compare, blend). With the slash as the separator it only copies.
- `Clean`, `Split`, `Ext`, `Base` decide at each byte of a short path: no loop for vectors.

Go has no assembly for the package.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

Go's package has no tests of its own: "Tests for these functions are in path/filepath". They are in `std/path/filepath` here too, and run under the tracking allocator.
