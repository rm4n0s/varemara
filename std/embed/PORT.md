# `embed`, ported

Ported from Go 1.27.3, `reference/go/src/embed/embed.go` and
`internal/embedtest/embed_test.go`, under the BSD 3-Clause licence in
`third_party/go/LICENSE`. The loader supplies literal paths from selected
sources. The lowerer sorts and emits the same parent and basename index
described by Go's FS. Both backends use ordinary static globals.

## Changed

The compiler emits one name and data string per entry. Directories have
a trailing slash and no data. There is no unused hash field. Open returns a
handle that owns its offset and borrows static data. ReadDir and ReadFile
use the index directly. A short successful ReadAt returns the count, as
specified by Varemara's io.ReaderAt.

| Go | Here | Why |
|---|---|---|
| `Open(name string) (fs.File, error)` | `Open(name string, a mem.Allocator = context.allocator) fs.File cant` | Handle storage |
| `ReadFile(name string) ([]byte, error)` | `ReadFile(name string, a mem.Allocator = context.allocator) []byte cant` | Mutable copy |
| `ReadDir(name string) ([]fs.DirEntry, error)` | `ReadDir(name string, a mem.Allocator = context.allocator) []fs.DirEntry cant` | Directory entries |

## Left out

All four exported names are present. SPEC §17.9 selects literal files only.
Go's globs, directory patterns, all: prefix and mutable byte slice targets
are outside the directive. Use ReadFile for mutable content.

## Errors and their tags

Missing and invalid paths give NotExist with op and path. Reading a
directory as a file, listing a regular file or using an out-of-range offset
gives Invalid with op and path. EOF ends a read or a positive-count
directory stream. Allocation failure gives NoMemory with op and path.

## Memory

FS is a value. Copies share static storage. Open uses one block from a.
Close frees that block and must be called once. ReadFile and both ReadDir
methods return one block from a or nil for an empty result. Free it with a.
Entry names and metadata outlive Close. Seek, Read, ReadAt and Stat need
no allocation.

## Outcomes

Reading static bytes, advancing an offset and freeing a handle grow nothing.

## SIMD

The compiler writes the immutable table. The library uses binary searches
and iterates over directory records. String searches and byte copies use
the existing strings and runtime implementations.

## Tests

TestGlobal, TestDir, TestUninitialized and TestOffset use Go's cases with
explicit paths. The global test also runs fstest.TestFS. TestHidden and
TestAliases for Go-only patterns and byte targets are omitted. TestOwnership
checks allocation failure, retry, lifetimes, routes and recording. The
75.2-assets program reads binary and empty data during startup and main.
