# `<import path>`, ported

Source: Go <version>, `reference/go/src/<path>` (the files that were read), BSD 3-Clause, see `third_party/go/LICENSE`.

One paragraph: what the package is, and whether all of it is here or a part (and which step brings the rest).

`go run ./cmd/portcheck <import path>` prints nothing for this package.

## Changed

What differs from Go's package beyond the conventions of SPEC §17.1 (`std/README.md`), one line each with its reason. A signature that changed is written out, Go's beside it:

| Go | Here | Why |
|---|---|---|
| `func Repeat(s string, count int) string` | `func Repeat(s string, count int, a mem.Allocator = context.allocator) string` | new memory |

## Left out

Every exported name of Go that is not here, with one line of reason. A type that is left out is left out with its methods. What waits for a later step says which.

| What | Why |
|---|---|
| `Title` | deprecated in Go |

## Errors and their tags

Every error of Go's package and what it became: the tag, the function or the method of an interface that has it, and the metadata that it carries.

| Go | Here | Metadata |
|---|---|---|
| `ErrSyntax` | the tag `Syntax` of `ParseInt` | `fn`, `num` |

## Memory

Which functions allocate, from which allocator, and what the caller frees and how. Go's code never frees: every function was read for what it allocates.

- `Repeat(s, count, a)` allocates: the string is one block of `a`, which the caller frees with `strings.Free(s, a)`.
- `Fields(s, a)` allocates the list, which the caller frees with `free(list, a)`; the strings in it are views of `s`.
- `Index` does not allocate. (A function whose Go version returns a string, a slice or a map and that takes no allocator here is named in such a line: `portcheck` looks for the words "does not allocate" on a line with the name.)
- What a function needs only while it runs: `context.temp`, or freed before it returns.

## Outcomes

The outcomes that the package grows where it reaches the system (SPEC §17.5), and what calls the layer of the runtime and grows nothing. A package that does neither has no such section. `go run ./cmd/portcheck -outcomes <import path>` prints nothing for a package that is in order: it reads the two tables under these two headings, the names in backquotes of the first cell of a row, and in the first table those of the second cell. A function is written `Func` or `Type.Method`, exported or not; a cell may name several. An outcome of a function literal is one of the function around it. The outcomes have their tests in `varemara_outcomes_test.vare`.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `OpenFile` | `Opened` | `name`: the name of the file as the program gave it; `flag`: the flags `O_...` of the program |

### Grows nothing

Every exported function and method whose body calls a function of the layer (a function of `runtime` in a file with `_hosted`, `_libc`, `_sys` or the name of a system in its name) and has no `grow` statement. The reason is one of SPEC §17.5: it reads the program's own state; another function grows for it, with its name.

| Function | Calls | Why |
|---|---|---|
| `Stat` | `runtime.FileStatAt` | it reads the program's own state: what the system says of a file |

## SIMD

Every function whose work is a loop over bytes or numbers (SPEC §17.4), with one line on what vectors would do, and every file of assembly that Go has for the package. A package without such a function says so here. From milestone M24 on the SIMD version is written with the port: the ported body stays as `...Generic`, a test compares the two, and the SIMD version stays only when it is measured faster.

## Tests

How many of Go's tests are ported and from which files, how many are left out and why (a test of something that was left out, an example test), and which tests were added: one for every tag with its route, which `varemara test` asks for. The tests run under the tracking allocator: no leak.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
