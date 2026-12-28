# `vare/printer`, ported

Source: Go 1.27.3, `reference/go/src/go/printer` (`printer.go`, `nodes.go`, `math.go`; the placement of comments is in `comments.vare`) and `reference/go/src/go/ast/import.go` (`SortImports`, in `imports.vare`), BSD 3-Clause, see `third_party/go/LICENSE`. Step 42.3.

The package writes the syntax tree of a Varemara file (`vare/ast`) back as source text, in the one style of the language (SPEC §25.1). It is the port of Go's `go/printer` with the configuration that `gofmt` gives it, and of the rules for what only Varemara has. Its tests are Go's `testdata` files that the language shares, whose golden files are what `gofmt` writes for them, and files of this repository's own for the rest. Go's package has a package of Go to compare with, but `cmd/portcheck` has nothing to say about this one: its names are Varemara's own (`Fprint` has a different signature and `Config`, `Mode`, `CommentedNode` and the other names of Go's package are not here), so it prints `Varemara's own, compared with nothing`.

## The exported names

| Name | Signature | Does |
|---|---|---|
| `Fprint` | `func Fprint(w io.Writer, file *scanner.File, tree *ast.File, a mem.Allocator = context.allocator) cant PrintWriteFailed` | writes the tree as text; `file` gives the lines of the positions |
| `Format` | `func Format(file *scanner.File, tree *ast.File, a mem.Allocator = context.allocator) string cant TooDeep, Broken` | the text that formatting the file gives: `Fprint`, again on what it wrote until nothing changes, at most ten times. New: Go's `go/format.Source` prints once, and `gofmt` gives another text the second time where a comment stands at a place that the tree does not know (`[ // c`), and one that is no Go for `type T [` with `/*c*/]int` on the next line (QUESTIONS 2302) |
| `SortImports` | `func SortImports(file *scanner.File, tree *ast.File, a mem.Allocator = context.allocator)` | sorts the imports of the tree, as `gofmt` does (Go's `ast.SortImports`). `Fprint` does not call it, and neither does `varemara fmt` (step 42.4): the order of the imports is the order in which the packages are initialized (SPEC §6, §16.5), so a sort can change what a program does (QUESTIONS 620); it is for a tool that knows its input has no such order |

## Changed

What differs from Go's package beyond the conventions of SPEC §17.1 (`std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `func (cfg *Config) Fprint(output io.Writer, fset *token.FileSet, node any) error`, `func Fprint(output, fset, node) error` | `func Fprint(w io.Writer, file *scanner.File, tree *ast.File, a mem.Allocator = context.allocator) cant PrintWriteFailed` | the language has one file for a tree, and the printer is only used with the configuration of `gofmt` (QUESTIONS 600, 609); an error is a tag, and the writer's own error is not kept (SPEC P6), as `ast.Dump` does |
| `Config{Mode, Tabwidth, Indent}` with `RawFormat`, `TabIndent`, `UseSpaces`, `SourcePos`, `normalizeNumbers` | the configuration of `gofmt`: tabs for the indentation, blanks for the alignment, `Tabwidth` 8, `Indent` 0, the numbers normalized. `RawFormat` is what `nodeSize` does inside (no tabwriter) | one style, SPEC §25.1 |
| `token.Token`, `*token.FileSet`, `token.Position` | `token.Kind`, `*scanner.File`, `position` (offset, line, column; no file name) | the packages of the front end in Varemara; a printer prints one file |
| `printer.print(args ...any)` and the whitespace buffer, `commentInfo`, `nodeSize` | the same, ported line by line; the buffer of white space is a slice of an array of the printer, `nodeSize` prints into a printer of its own in an arena that it destroys | Go's collector frees what the sub-printer made |
| `*ast.Field.Comment`, `*ast.ValueSpec.Comment`, `*ast.ImportSpec.Comment` (the comment at the end of the line of a field or a spec), which the tree of Go has | `printer.lineComment(end, limit)`: the comment group of `File.Comments` that starts on the line where the node ends, after it and before the next field or the closing brace | the tree of Varemara does not have them (nothing is added to it, step 42.3); the printer uses them in three places, which are the same: whether a struct of one field fits on a line, the columns of the fields of a struct, and the columns of the constants of a group (QUESTIONS 601) |
| the directives (`//go:...`) are in the comments of a declaration (`Doc`) | `withDirectives`: each `//vare:` directive of the tree is a comment group of its own, merged with `File.Comments` by position, so that it is written at its place as every comment is; the line of the keyword of a declaration is below its directive, so it is separated from the one before it by an empty line, as one with a comment is | directives are not in `File.Comments` (QUESTIONS 602) |
| `ast.IndexExpr` and `ast.IndexListExpr` | `ast.IndexExpr` with `Indices` | the tree of Varemara has one |
| `FuncType.TypeParams` | `FuncDecl.TypeParams` | the tree of Varemara |
| `StructType`, `InterfaceType`, `ArrayType` with `Ellipsis`, `ChanType`, `SliceExpr` with `Slice3` | `StructType`, `InterfaceType`, `ArrayType`, `SliceType`, `DynamicArrayType`; no `ChanType`; `SliceExpr.Slice3` | the types of Varemara |
| `go`, `send`, `select`, `CommClause`, `goto` | not written: the language has none (threads and channels are packages) | SPEC §3 |
| `fmt.Errorf` for a bad node | `panic("unreachable")` as Go's | |
| the cache `sync.Pool` of printers and the output buffer of 16 KB | a printer on the stack of `Fprint` and an arena over `a` | |
| `mayCombine` for `<-` and `<<` | for `<<` only | there is no `<-` |
| `strings.Repeat`, `strings.Split` and the `+` of strings in `stripCommonPrefix` and `writeComment` | `strings.Concat(context.allocator, ...)`, `strings.FromBytes` | `+` of strings is not in the language; the memory is that of the arena |
| `sanitizeImportPath` builds `&ast.BasicLit{}` | `ptr(context.allocator, ast.BasicLit{...})` | `&T{}` is the address of a variable of the function |
| `normalizedNumber` builds `&ast.BasicLit{}` | the same with `ptr` | |

Printing rules for what only Varemara has (`cant` and `grows` and their tags, `fail`, `grow`, `try`, `resume`, `context`, a route literal, the default value of a parameter, a directive, `[dynamic]T`) are in SPEC §25.1 as a list: `printTags`, `tagCall` and `tagArgs` (`nodes.vare`), and the `case`s of `expr1` and `stmt` that Go does not have.

New, unexported (not in Go): `withDirectives`, `lineComment`, `fieldComment`, `tagArgs`, `tagCall`, `printTags`, `newArena`, `opPair`, `dynamicName`, `breaks`, `breaksGeneric`, `hasBreak`, `hasBreakGeneric`, `appendTo`, `grown`, `one`, `ptr`, and in `imports.vare` the type `sorter` and its methods.

## Left out

| What | Why |
|---|---|
| `formatDocComment` and the package `go/doc/comment` (`gofmt` since Go 1.19 rewrites the lists, headings and code blocks of a documentation comment) | a printer of 3,000 lines and its tests; the comment is written as it was, which keeps every comment and cannot change a program (QUESTIONS 600). A text that `gofmt` would reflow is the one difference between `varemara fmt` and `gofmt` on a file in the syntax that they share |
| `fixGoBuildLines`, `gobuild.go`, `//go:build` and `// +build` | Varemara has no build constraints in comments (SPEC §16) |
| `//line` directives, `SourcePos` mode, `writeLineDirective` | Varemara has none |
| `CommentedNode`, `printNode` for nodes other than a file, an expression, a statement, a declaration or a spec, `Config.Fprint`'s lists of statements and declarations, `setLineComment` and `filteredMsg`, `isIncomplete` (the printing of the fields of an incomplete tree) | the tree is a file, and the tree of the parser is never incomplete (QUESTIONS 609) |
| the debug mode, `internalError`, `Config.Indent` | no use |
| the tests of Go's `printer_test.go` that read `testdata/*.golden` of `go/printer` as they are | Go's golden files are written with tabs for alignment (`Mode` 0); the golden files here are what `gofmt` writes. Go's `TestFiles` cases of the files that the language shares are all here; `gobuild*`, `doc` and the lines of `comments`, `declarations`, `generics`, `statements` that Varemara does not parse, or that depend on what is left out above, are taken out of the inputs (listed in `Tests`) |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| the error of the `io.Writer` | the tag `PrintWriteFailed` of `Fprint`; the cause is not kept, as in `ast.Dump` | none |
| (none: Go's printer recurses on the goroutine stack, which grows) | the tag `TooDeep` of `Fprint`, for a tree nested deeper than `maxDepth` (500; "Depth" below); nothing is written | message only |
| (none) | the tags of `Format`: `TooDeep` as `Fprint`; `Broken`, the text that was made has a mistake, or ten rounds gave ten texts (no source is known that does) | message only |

Out of memory is the panic `out of memory`, as everywhere in the library (QUESTIONS 582): an arena that the allocator refuses is `newArena`'s panic.

## Depth

Go's printer calls itself once for each level of a tree and the goroutine stack grows to the need. A program of Varemara has the 8 MB of the stack of its main thread, and the printer's frames are big (`expr1` is 5.8 KB under gcc with no optimizer), so a tree that the parser accepts (2,000 levels: `maxNestLev`) could end the program with a signal. Measured before the fix (`dump`-style probes with `fmt -l`, each construct written as deep as the parser takes it, the exit code of the first depth that crashed, QUESTIONS 772): natively and with gcc or clang, plain or sanitized, `fmt` crashed at 1,070 to 1,617 repetitions of parentheses, unary operators, binary operators, selectors, literals, blocks and `for` loops, at 455 to 673 of function literals, at 654 to 934 of `switch` and struct types, and at 354 of nested `defer func() { ... }()` and 373 of nested interface types (gcc, sanitizers: the lowest); the tables are in QUESTIONS 772. `Fprint` now counts the nested calls of `expr1`, `stmt`, `fieldList` and `walkBinary` (and `nodeSize`'s printer, which starts from the depth of the one that made it); at `maxDepth = 500` (62 in a module of WebAssembly, whose engine has about 1 MB for calls: `depth_wasm32.vare`) it prints nothing more and fails with `TooDeep`, and writes nothing to `w`. `fmt` says "nested too deeply to format" and exits with 2. The limit is under the smallest crash of every construct measured, in the unit of the count; no file of the repository comes near it (`varemara fmt -l` over `std`, `tools`, `examples` and `testdata`). Tests: `TestDeepNesting` (every construct that nests, as deep as the parser takes it: printed or `TooDeep`, never a crash), `TestTooDeep` (the route `Fprint.TooDeep`, and one just under the limit prints), `tools/fmt` `TestNestedTooDeeply`, and `internal/frontcompat.TestASTNesting` (`fmt -l` and `dump types` of the deepest files).

## Memory

Go's code never frees. `Fprint` makes one arena over `a` (64 KB chunks) and sets `context.allocator` to it, so that the printer, its output buffer, the strings that the comments are cut into, the tabwriter and the trimmer are blocks of the arena; it destroys the arena before it returns and gives nothing of it to the caller. `nodeSize` (which prints a node into a printer of its own to know its size) makes an arena of 4 KB chunks over `a` for each node that it measures, and destroys it before it returns, so the memory of a deeply nested literal does not pile up. The tree is read, not changed, and the text goes to `w`.

`SortImports` makes an arena over `a`, which it destroys before it returns; it changes the tree in place (the order of the specs of an import block, the positions of the specs and of the comments beside them, and `File.Imports`), and allocates nothing that stays.

`TestFprintGivesEverythingBack` (a tracking allocator as `a`: no block lives after `SortImports` and `Fprint`, none is freed twice), `TestEveryBlockIsOfTheAllocator` (the allocator of the context is asked no time), and the sweep `internal/e2e.TestFprintOutOfMemory` over the 28 requests that the printer makes (the program `testdata/run/42.3-oom`).

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: `breaks`, the number of line breaks of a string and the index of the last, which `writeString` asks for every token, comment and literal that it writes, has a version (`breaks` against `breaksGeneric`, which is Go's loop): from 256 bytes it counts with `strings.Count` and finds the last with `strings.LastIndexByte`, which have vectors; `hasBreak`, the same question of the trimmer for the pieces of text that it passes on when it measures a node, has a version from 256 bytes (`bytes.IndexByte`). The numbers are in `docs/SIMD.md` ("`vare/printer` (step 42.3)").

Without a version, and why: `writeIndent` (writes the tabs of a line: a line has a few levels, 8 at the most in the repository and a loop of appends of one byte), `writeByte` (the one byte and the count of it, as many as the line breaks that a gap in the source asks for, at most two), `isBlank`, `commonPrefix`, `trimRight` and `stripCommonPrefix` (the lines of a comment of `/*` ... `*/`, a few bytes of white space at the start of each), `identListSize` (the runes of the names of one field, at most 30), `Write` of the `trimmer` (a state machine that decides for each byte, where it is, and writes runs: a run is the text of a token, which is short), `exprList`, `parameters`, `fieldList`, `stmtList` (loops over the nodes of a list, each printed by a call), `keepTypeColumn` and `walkBinary` (loops over specs and the operands of an expression), `lineComment`, `withDirectives`, `appendAll` and `commentBetween` (a binary search or a loop over comment groups), `SortImports` and its helpers (the imports of a file, a few dozen), `lineStarts` of the sorter (a loop over the bytes of the file, run once, for a file that has an import block to sort: `File` has its own table of lines, which `scanner` makes with vectors, but not exported), `normalizedNumber` (the text of one literal), `log2ish` and `exp2ish` (one number).

## Tests

Go's `printer_test.go` is one table, `TestFiles`, over the pairs of `testdata`; it is `TestFiles` of the port, over the pairs of this package's `testdata`: the inputs `alignment`, `comments`, `comments2`, `complit`, `declarations`, `empty`, `expressions`, `generics`, `go2numbers`, `linebreaks`, `parser` (Go's parser, 2,140 lines), `slow` and `statements` are Go's files with the lines taken out that Varemara does not parse (`chan`, `select`, `go`, `goto`, `<-`, a method of a generic type in the form that the parser reads in another way, the cases of `type _[P *T] struct{}`) and the cases of `//line`, of the reflow of documentation comments and of the two places where Go's printer is not idempotent (`comments`, `statements`), and the golden file of each is what `gofmt` of Go 1.27.3 writes for it, so every pair is verified by a second program. The pairs `varemara-signatures`, `varemara-statements` and `varemara-directives` are this repository's own, for the list of SPEC §25.1; their golden files were read.

Added: `TestInline` (22 rules, one case each, each printed twice), `TestSortImports` (11 cases of blocks of imports, the answers of `gofmt` for each), `TestNoCommentIsMissingFromTheTree`, `TestFprintWriteFailed` (the route `Fprint.PrintWriteFailed`), and in `varemara_test.vare` `TestFprintGivesEverythingBack`, `TestEveryBlockIsOfTheAllocator`, `TestFprintLeavesTheTreeAlone`, `TestEveryCommentIsWritten` and `TestBreaksAreTheLoop` (the version with vectors against the loop, at every length around 256); `bench_simd_test.vare` has the pair `BenchmarkBreaks` and `BenchmarkBreaksGeneric`. The Go side of the step is `internal/frontcompat.TestPrinter` (every `.vare` file of the repository: the text parses to the same tree but for the three changes that `gofmt` makes, is a fixed point, and has the same comments, also after `SortImports`) and `internal/e2e.TestFprintOutOfMemory`.
