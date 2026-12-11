The standard library, in Varemara. See SPEC §17.

## The conventions of a port (SPEC §17.1)

A package of the library has the import path, the names and the behaviour of Go's package of that name, and is ported from Go's source (`reference/go`, Go 1.27.3; BSD 3-Clause, `third_party/go/LICENSE`, `NOTICE`). What differs, always in the same way:

1. A function that returns a new string, slice or map takes the memory from its last parameter, `a mem.Allocator = context.allocator`. Its comment says "Allocates", and the caller frees the result. The result is new memory in every case, also where Go returns its argument because nothing changed: the caller must know what to free. The empty string and a slice without elements are no memory. A string is freed with `strings.Free(s, a)`, a slice with `free(b, a)`.
2. A function with a `...` parameter has no default values: it takes the memory of `context.allocator`, and a second function with the suffix `In` has the allocator first, `SprintfIn(a, format, args...)`.
3. A function that appends to a slice it was given works on a dynamic array: `AppendInt(dst [dynamic]byte, i int64, base int) [dynamic]byte`.
4. Memory that a function needs only while it runs comes from `context.temp`, or is freed before the function returns. Go never frees: every ported function is read for what it allocates, and its tests run under the tracking allocator.
5. A result of the type `error` is `cant`, with a tag for each failure, named after Go's error: `ErrSyntax` is the tag `Syntax` of the function that reports it. A Go type with a method `Error() string` is a tag whose metadata has the fields of that type. A value that Go returns together with its error (`strconv.ParseInt` with `ErrRange`) is the metadata `value` of the error, since a function that fails returns no result. (One package keeps Go's error values: `internal/strconv`, whose functions return an `Error` beside their result and allocate nothing; its `PORT.md` says why.)
6. An error that code asks for through an interface (`io.EOF`) is a tag of the method of the interface. An error is not wrapped: there is no `errors.Is`, `errors.As` or `%w`.
7. A goroutine is a thread, a `chan` in an API a `*sync.Chan[T]`, and what Go walks with `reflect` is the shape that the compiler writes for a type.
8. A file that is ported starts with Go's copyright comment and the line `// Ported to Varemara from Go <version>, <path>.`
9. What cannot be kept is left out and named in the package's `PORT.md` with its reason (`std/PORT-TEMPLATE.md` has the headings). `PORT.md` also has the section "SIMD": every function whose work is a loop over bytes or numbers (SPEC §17.4).
10. A table that Go builds when the program starts is constant data here (SPEC §16.5): a map with a literal is an array of its entries, sorted by the bytes of its keys, with a function that searches it (`unicode.Lookup(unicode.Scripts[:], "Greek")` for Go's `unicode.Scripts["Greek"]`), and a pointer to a literal is the address of a variable. The package then has nothing to do when a program starts.
11. `go run ./cmd/portcheck <import path>` compares a package with Go's: it prints every exported name of Go that is neither here nor named in `PORT.md`, every function that returns new memory without an allocator, and every ported file without its line. A step of the library is done when it prints nothing.

## The packages

"Names" is what `go run ./cmd/portcheck -count <import path>` prints: of the exported names of the Go package (functions, types, constants, variables, and the methods of exported types), how many are here, how many `PORT.md` names as left out or as waiting for a later step, and how many are missing. A package of tier 0 that is Varemara's own has no Go package to count.

| Package | Tier | From | Names: here / named in `PORT.md` / missing | Tests |
|---|---|---|---|---|
| `runtime` | 0 | Varemara's own (SPEC §16.6); parts after Go 1.27.3 and after the two libraries, which `NOTICE` lists | | the programs of `testdata/run`; 15 tests of `rm4n0s/errors` in `testdata/vtest/8.4-errors-port` |
| `unsafe` | 0 | Varemara's own (SPEC §14) | | the programs of `testdata/run` |
| `mem` | 0 | Varemara's own (SPEC §11) | | the programs `testdata/run/5.*` |
| `testing` | 0 | Varemara's own, in the shape of Go's package | | 14, and the packages `testdata/vtest/8.*` |
| `thread` | 0 | Varemara's own (SPEC §12) | | 9 in `testdata/vtest/9.3-thread`, 11 of `rm4n0s/errors` in `testdata/vtest/9.6-async-port` |
| `sync/atomic` | 0 | Go 1.27.3 | 89 / 5 / 0 of 94 | 85 |
| `sync` | 0 | Go 1.27.3, and channels of its own | 28 / 14 / 0 of 42 | 33 |
| `destiny` | 0 | `rm4n0s/destiny` v0.6.2 (milestone M10) | | 117, in `testdata/vtest/10.1-grow`, `10.2-branch`, `10.3-tree`, `10.5-read`, `10.6-filter`, `10.6-ask`, `10.7-dump`, `10.7-compat`, `10.8-tape` and `10.9-fork` |
| `internal/strconv` | 1 | Go 1.27.3, without the complex numbers; its functions return Go's `Error` values, which `strconv` turns into tags. It writes the floats of `print` and `println`: a program that prints one has it without importing it | 22 / 3 / 0 of 25 | 38, and the program `testdata/run/11.9-println-floats` |
| `internal/bytealg` | 1 | Go 1.27.3, the files that are written in Go: what Go has for a processor without assembly. To find and to count a byte, to compare, and the search of Rabin and Karp, for `bytes`, `strings` and `strconv` | 17 / 0 / 0 of 17 | 5, written for the port: Go's package has none |
| `internal/stringslite` | 1 | Go 1.27.3: ten functions of `strings` that need only `internal/bytealg`, which `strings` calls | 10 / 0 / 0 of 10 | 3, written for the port: Go's package has none |
| `internal/jsonwire` | 1 | Go 1.27.3: the text of a string of JSON, shared by `encoding/json` and `destiny`; no package of Go | | 2 |
| `unicode/utf8` | 1 | Go 1.27.3 | 19 / 0 / 0 of 19 | 15 |
| `unicode` | 1 | Go 1.27.3, with the tables of Unicode 17.0.0 (`tables.vare` is written by `cmd/portcheck/gentables`) | 312 / 0 / 0 of 312 | 30 |
| `unicode/utf16` | 1 | Go 1.27.3 | 7 / 0 / 0 of 7 | 11 |
| `math/bits` | 1 | Go 1.27.3 | 50 / 0 / 0 of 50 | 20, and 6 programs `testdata/run/11.5-div*` |
| `math` | 1 | Go 1.27.3, its Go code; the results are Go's to the last bit (`internal/mathcompat`, `testdata/run/11.6-bits`) | 97 / 0 / 0 of 97 | 76 |
| `cmp` | 1 | Go 1.27.3 | 4 / 0 / 0 of 4 | 3 |
| `slices` | 1 | Go 1.27.3, without `iter.go`; `Insert`, `Replace` and `Grow` on a dynamic array | 31 / 9 / 0 of 40 | 49, and 16 programs `testdata/run/11.7-*` |
| `maps` | 1 | Go 1.27.3; `Keys` and `Values` return slices, in the order of the map | 7 / 3 / 0 of 10 | 12, and the program `testdata/run/11.8-copy-nil` |
| `strconv` | 1 | Go 1.27.3, without the complex numbers; `NumError` is the tags `Syntax`, `Range`, `Base` and `BitSize` with its fields as metadata | 33 / 7 / 0 of 40 | 37, and 3 programs `testdata/run/11.9-*` |
| `io` | 1 | Go 1.27.3; a function returns its bytes or fails, and one that makes a reader or a writer takes an allocator and returns a pointer | 61 / 6 / 0 of 67 | 57 |
| `bytes` | 1 | Go 1.27.3, without the iterators and `Title`; a `Buffer` owns a dynamic array and has `Free`, a function that returns new bytes takes an allocator, and one that returns a part of its argument does not | 94 / 6 / 0 of 100 | 90, and 7 programs `testdata/run/11.11-*` |
| `strings` | 1 | Go 1.27.3, without `Replacer` (step 19.14), the iterators and `Title`; a function that returns a new string takes an allocator and always returns new memory, a `Builder` has `Free` and its string is a view. With `Concat` for the `+` of strings, the conversions `Bytes`, `FromBytes`, `Runes`, `FromRunes`, `FromRune`, and `Free` | 73 / 10 / 0 of 83 | 68, and 5 programs `testdata/run/11.12-*` |
| `sort` | 1 | Go 1.27.3, all of it; `Slice`, `SliceStable` and `SliceIsSorted` have the type of the slice as a parameter, where Go takes `any` and swaps through reflection, and `Reverse` returns a value. Nothing allocates | 37 / 0 / 0 of 37 | 29, and the program `testdata/run/11.13-sort` |
| `bufio` | 1 | Go 1.27.3, all of it; a `Reader`, a `Writer` and a `Scanner` are values that own a buffer and have `Free`; a method returns its bytes or fails, so the last bytes come without an error and the call after them fails; Go's nine errors are tags of the methods; a split function has a third result, `final`, where Go's returns `ErrFinalToken`; `Scanner.Text` is a view | 48 / 9 / 0 of 57 | 88, and 5 programs `testdata/run/11.14-*` |
| `os` | 1 | Go 1.27.3, the part of step 11.15: files, directories, the environment, the arguments, `Exit`; a `File` is a value that holds a descriptor and no memory, closed only with `Close`; `FileInfo` and `DirEntry` are struct values; Go's five error variables are tags of each failing function, and what `PathError` holds is the metadata `op`, `path`, `errno`, `text`; processes, pipes, links, owners, `Root`, `DirFS` and deadlines are later steps | 82 / 103 / 0 of 185 | 79, and the programs `testdata/run/11.15-os` and `11.15-exit` |
| `path` | 1 | Go 1.27.3, all of it; `Clean` and `Dir` return new memory in every case, `Join` has `JoinIn` for another allocator, `Split`, `Ext` and `Base` return parts of the path; `ErrBadPattern` is the tag `BadPattern` of `Match` | 8 / 1 / 0 of 9 | 9, and the program `testdata/run/11.16-path` |
| `internal/filepathlite` | 1 | Go 1.27.3, the files for Unix, all of them: the functions of `path/filepath` that work on the text of a path; `fs.ValidPath` is in it until `io/fs` | 15 / 0 / 0 of 15 | the tests of `path/filepath` |
| `path/filepath` | 1 | Go 1.27.3, the files for Unix but `EvalSymlinks` (step 19.14); the function of `Walk` and of `WalkDir` returns a bool, false for Go's `SkipDir`, and gets no error: an error of the walk ends it; `Glob` returns one block; `ErrBadPattern` is a tag of `Match` and of `Glob`, and `Rel` and `Localize` have a tag each | 22 / 5 / 0 of 27 | 31, and the program `testdata/run/11.16-path` |
| `time` | 1 | Go 1.27.3, all of it for Unix but the two methods for `encoding/gob`; `String`, `Format` and `Duration.String` take an allocator, the names of months and days are constants; the errors of `Parse`, `ParseDuration`, `LoadLocation` and of the forms for other programs are 35 tags; a Location lives as long as the program (`LoadLocation` loads a name once), and the one of `LoadLocationFromTZData` is freed; the timers are one thread of the package, a channel of a timer is a `*sync.Chan[Time]`, and a `Timer` and a `Ticker` have `Free`; the clocks are functions of the layer to the system | 134 / 4 / 0 of 138 | 150, and 5 programs `testdata/run/11.17-*` |
| `internal/fmtsort` | 1 | Go 1.27.3, all of it: the order of the keys of a map, for `fmt`; a map is its type and its pointer, a key and a value are a `Value`, the description of a type and an address | 3 / 0 / 0 of 3 | 4 |
| `fmt` | 1 | Go 1.27.3, printing (scanning is step 11.19): output as Go's for every verb and flag, values walked by their shapes; `Sprint`, `Sprintln` and `Sprintf` allocate with `In` twins and `Tprintf`, `Append` works on a dynamic array, `Print`, `Println` and `Printf` do not fail and the `Fprint` family is cant; an error prints its message (with `%+v` its trace), a tag its full name; a method of a nil pointer is not called; there is no `Errorf` | 17 / 12 / 0 of 29 | 31 (677 of the 811 rows of `fmtTests`), and the program `testdata/run/11.18-fmt` |
| `encoding/json` | 2 | Go 1.27.3, its core: `Marshal`, `Unmarshal`, `Valid`, `RawMessage`, and `Free` (the rest with step 19.1) | 4 / 46 / 0 of 50 | 53 |
