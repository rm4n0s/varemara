# `regexp/syntax`, ported

Source: Go 1.27.3, `reference/go/src/regexp/syntax` (`doc.go`, `regexp.go`, `parse.go`, `perl_groups.go`, `simplify.go`, `compile.go`, `prog.go`, `op_string.go`, and the tests `parse_test.go`, `simplify_test.go`, `prog_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package parses regular expressions into trees, writes a tree as text, simplifies it, and compiles it into a program, which the package `regexp` runs. All of Go's package is here. Its errors are tags.

`go run ./cmd/portcheck regexp/syntax` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `memory.vare` is of this port: the arenas, and what stands for Go's `append` to a slice.

## Changed

**A tree and a program are an arena each.** A `*Regexp` that `Parse` or `Simplify` returned is the root of a tree whose nodes, runes and names are in one `mem.Arena`, and `(*Regexp).Free` of that root gives all of it back. `Compile` does the same for a `*Prog`, and `(*Prog).Free` gives it back. `Free` of an inner node, of a node that a program made itself, and of nil does nothing.

**What a function returns shares nothing with what it was given.** In Go a tree has parts of the text that was parsed (the names of the groups), `Simplify` returns a tree that shares nodes with the first or is the first, and a program has the slices of runes of the tree. Here each of the three is a copy, so each is freed by itself, in any order.

| Go | Here | Why |
|---|---|---|
| `func Parse(s string, flags Flags) (*Regexp, error)` | `func Parse(s string, flags Flags, a mem.Allocator = context.allocator) *Regexp cant InvalidCharRange, ...` (14 tags) | new memory; tags |
| `func (re *Regexp) Simplify() *Regexp` | `func (re *Regexp) Simplify(a mem.Allocator = context.allocator) *Regexp` | a new tree in every case |
| `func Compile(re *Regexp) (*Prog, error)` | `func Compile(re *Regexp, a mem.Allocator = context.allocator) *Prog` | new memory; Go's error is always nil |
| `func (re *Regexp) String() string` | `func (re *Regexp) String(a mem.Allocator = context.allocator) string` | new memory |
| `func (re *Regexp) CapNames() []string` | `func (re *Regexp) CapNames(a mem.Allocator = context.allocator) []string` | a new list; the names are views of the tree |
| `func (p *Prog) String() string`, `func (i *Inst) String() string` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (p *Prog) Prefix() (prefix string, complete bool)` | `func (p *Prog) Prefix(a mem.Allocator = context.allocator) (prefix string, complete bool)` | new memory |
| `func (i Op) String() string` | the same, and nothing is allocated: for a value that is no operator it returns the constant `"Op(?)"` where Go returns `"Op(20)"` | the number would be new memory |
| | `func (re *Regexp) Free()`, `func (p *Prog) Free()` | not in Go, where the collector frees |

- **The slices grow in the arena.** `Regexp.Sub` and `Regexp.Rune` are slices with a storage for short ones inside the node (`Sub0`, `Rune0`), as in Go. A slice does not grow with `append` here, so `appendSubs` and `appendRunes` do what Go's `append` does for one, with the arena as the allocator: it makes its last block longer where it is, which is the usual case for a class that is being put together. A class that is ready gives the room behind it back (`trimRunes` in `push`). Go's `cleanAlt` copies a class with much room to let the old one go: an arena takes no block back, so that is gone.
- **The nodes that the parser reuses** are in a list, as in Go (`parser.free`).
- **The height of an expression** is at most 1000, as in Go, and 250 in a module of WebAssembly, whose engine has about 1 MB for calls (`depth_wasm32.vare`).
- **A limit does not panic.** Go's `checkLimits` panics with the code when the expression is too large or too deep, and `parse` recovers the panic. There is no `recover` here: `pastLimit` notes the code, the operator at which the parser is comes to its end, and `parse` stops. A limit counts more than another mistake of the same operator, as in Go, where the panic is first.
- **The errors of the parser are values inside the package.** A tag belongs to the function that fails with it, and only the tags of an exported function can be named by a program. So the functions of the parser return a `parseError` (Go's `Error`), and `Parse` fails with the tag for its code.
- **`Simplify` builds every node anew.** `simplify1` has no parameter `re`, which Go's returns when nothing changed. The copies of `x` in `x{1000}` are one node in the new tree, as in Go. `Simplify` of a tree that `Simplify` returned copies such a node for each place where it stands.
- **The copies of a class in a program are one slice** (`compiler.runesOf`), as they are in Go, where they are all the slice of the node: `\pL{1000}` has the 1292 runes of `\pL` once.
- **No table is built when a program starts, or later.** `perlGroup` and `posixGroup`, maps in Go, are arrays that are sorted by name, which `lookupGroup` searches. `unicode.Categories` and the others are searched with `unicode.Lookup`. Go builds two maps with the canonical names of all categories and scripts the first time that a name is not found as it is written; `lookupCategoryAlias` and `lookupScriptAlias` compare the names one after the other, about 200, without memory.
- **The names that are keywords here:** the result `cant` of `calcFlags` is `mustNot`, and the method `fail` of the compiler is `never`.
- `writeRegexp` writes the parentheses at its end where Go defers them: a `defer` in an `if` runs at the end of the `if`.
- `u32`, which returned a string for each number of a program, is `wu`, which writes it.

## Left out

| What | Why |
|---|---|
| `Error` (with its method `Error.Error`), `ErrorCode` (with its method `ErrorCode.String`) | an error is a tag of `Parse` with the metadata `expr` |
| `ErrInvalidCharRange`, `ErrInvalidEscape`, `ErrInvalidNamedCapture`, `ErrInvalidPerlOp`, `ErrInvalidRepeatOp`, `ErrInvalidRepeatSize`, `ErrInvalidUTF8`, `ErrMissingBracket`, `ErrMissingParen`, `ErrMissingRepeatArgument`, `ErrTrailingBackslash`, `ErrUnexpectedParen`, `ErrNestingDepth`, `ErrLarge` | the tags of `Parse` with these names, without `Err` |
| `ErrInternalError`, `ErrInvalidCharClass` | nothing in Go's package uses them, and a tag that no `fail` uses is a mistake here |

## Errors and their tags

All are tags of `Parse`. The message is Go's text without the expression, and the metadata `expr` is the field `Expr` of Go's `Error`: the part of the expression that is wrong, or the whole expression. Go's text is the message, `": "` and `expr` between two backquotes.

| Go | Here | Message |
|---|---|---|
| `ErrInvalidCharRange` | `InvalidCharRange` | error parsing regexp: invalid character class range |
| `ErrInvalidEscape` | `InvalidEscape` | error parsing regexp: invalid escape sequence |
| `ErrInvalidNamedCapture` | `InvalidNamedCapture` | error parsing regexp: invalid named capture |
| `ErrInvalidPerlOp` | `InvalidPerlOp` | error parsing regexp: invalid or unsupported Perl syntax |
| `ErrInvalidRepeatOp` | `InvalidRepeatOp` | error parsing regexp: invalid nested repetition operator |
| `ErrInvalidRepeatSize` | `InvalidRepeatSize` | error parsing regexp: invalid repeat count |
| `ErrInvalidUTF8` | `InvalidUTF8` | error parsing regexp: invalid UTF-8 |
| `ErrMissingBracket` | `MissingBracket` | error parsing regexp: missing closing ] |
| `ErrMissingParen` | `MissingParen` | error parsing regexp: missing closing ) |
| `ErrMissingRepeatArgument` | `MissingRepeatArgument` | error parsing regexp: missing argument to repetition operator |
| `ErrTrailingBackslash` | `TrailingBackslash` | error parsing regexp: trailing backslash at end of expression |
| `ErrUnexpectedParen` | `UnexpectedParen` | error parsing regexp: unexpected ) |
| `ErrNestingDepth` | `NestingDepth` | error parsing regexp: expression nests too deeply |
| `ErrLarge` | `Large` | error parsing regexp: expression too large |

## Memory

- `Parse(s, flags, a)` and `Regexp.Simplify(a)` allocate a tree, the chunks of one arena over `a`, which the caller gives back with `Free` of the node that was returned. Nothing stays allocated when `Parse` fails. The stack, the maps and the buffer of the parser are memory of `a` too, freed before it returns; the canonical name of a `\p{Name}` is in `context.temp`.
- `Compile(re, a)` allocates a program, the chunks of one arena over `a`, given back with `Prog.Free`. The instructions are gathered in a dynamic array of `a`, which is freed before it returns, and copied into the arena when their number is known.
- `Regexp.String(a)`, `Prog.String(a)`, `Inst.String(a)` and `Prog.Prefix(a)` allocate the string, which the caller frees with `strings.Free(s, a)`. The empty prefix is no memory. The numbers in the text are short strings of `context.allocator`, freed at once.
- `Regexp.CapNames(a)` allocates the list, which the caller frees with `free(names, a)`; the names in it are views of the tree.
- `Op.String` does not allocate: the name is a constant.
- `InstOp.String` does not allocate: the name is a constant.
- `Regexp.Equal`, `Regexp.MaxCap`, `Prog.StartCond`, `EmptyOpContext`, `IsWordChar` and the `Match...` methods of `Inst` allocate nothing.
- A chunk of an arena has 1 KB at least and 64 KB at most, after the length of the expression, or what one block needs.

## SIMD

Go has no assembly for this package. Most of it walks trees, a node at a time, with a decision at each. The loops over runes:

- **`Inst.MatchRunePos`**, which every step of a match calls for a class: a linear search in up to 4 ranges and a binary search in more. A vector of 4 or 8 lanes compares the character with the lower and the upper ends of 4 or 8 ranges at once, so the classes of up to 8 ranges are one or two comparisons; a larger class is searched down to 8 ranges and ends in that comparison. The lower and the upper ends lie beside each other and are taken apart by a shuffle.
- **`checkUTF8`** asks `utf8.ValidString` first, which has a version with vectors (step 25.10); only a text that is wrong needs the loop for its place.
- **`Regexp.Equal`** compares two lists of runes with `slices.Equal`, which is in the list of that package.
- **`isCanonicalName`** compares short names and skips some of their bytes: too short for vectors.
- `appendRange`, `cleanClass`, `negateClass`: each range depends on the one before it. The sort of `cleanClass` is `sort.Sort`.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `parse_test.go` | 10 | 10 | |
| `simplify_test.go` | 1 | 1 | |
| `prog_test.go` | 1, 2 benchmarks | 1 | the benchmarks (`varemara test` has none yet) |

Nine tests are of this port, in `varemara_test.vare`: `TestParseTags` (every tag by its route, with its message and `expr`), `TestNothingShared` (the text, the first tree and the simple tree are freed one after the other while the next is used), `TestFree` (an inner node, a node of the program, nil), `TestRepeatedClass`, `TestAllocator` (everything comes from the allocator that is named, and goes back there), `TestProg` (`Prefix`, `StartCond`), `TestNames`, `TestGroups` and `TestUnicodeNames` (every name of a category, an alias and a script, in three ways of writing). 21 tests in all. They run under the tracking allocator: no leak.

What changed in the tests that were ported:

- `TestAppendRangeCollapse` gives `appendRange` the temporary allocator.
- `TestParseInvalidRegexps` reports with the functions `noParse` and `canParse` what Go's writes out six times.
- `TestCompile` reports an expression that is not parsed, whose error Go's drops.

The program `testdata/run/19.3-regexp-syntax` prints for 42 expressions, in Perl's and in POSIX syntax, the tree, the simple tree, the names of the groups, the prefix, the conditions at the start and the program, or the failure: 545 lines, which the same program prints in Go 1.27.3. The same was compared once, when the package was ported, for 6517 expressions (those of Go's tests and of the files of RE2 and AT&T in `regexp/testdata`, and random ones) with five sets of flags: 396294 equal lines.
