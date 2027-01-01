# `vare/parser`, ported

Step 75.1. Keep //vare:embed on a single package variable. Reject package, function, grouped and local placement at the directive, as in internal/parser.

Source: `internal/parser` of this repository (the compiler's Go package: `doc.go`, `parser.go`, `decl.go`, `expr.go`, `stmt.go`, `type.go` and the tests `parser_test.go` and `fuzz_test.go`), step 42.2. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (below).

The recursive-descent parser of Varemara (SPEC §4 to §10, §24): from the tokens of `vare/scanner` to the tree of `vare/ast`, with the diagnostics of the compiler (the same text, the same line and column) and the same way of going on after a mistake (step 1.8 of `docs/IMPLEMENTED.md`). All of it is here, with the same functions in the same order, file by file: `doc.vare`, `parser.vare`, `decl.vare`, `expr.vare`, `stmt.vare`, `type.vare`, and `memory.vare`, which has the helpers that Go does not need (below).

**What holds the two to each other.** The Go test `internal/frontcompat.TestAST` runs `varemara dev ast` and `dump ast` (the program `tools/internal/dump`) over every `.vare` file of `std`, `tools`, `examples` and `testdata`, those of `testdata/errors` included (a file there whose mistakes are all of types parses without a diagnostic in both): the same bytes on the standard output (the tree) and on the standard error output (the diagnostics), and the same exit code. `TestASTMalformed` does the same for the sources of the lexer's tests and for about 1,500 copies of the seeds with a token that does not belong put into them, a span cut out, or the end cut off, at places that a generator of fixed seed picks; `TestASTNesting` for the deepest files that this parser accepts.

## The exported names

`a` is the allocator that the function takes its memory from (`context.allocator` when it is left out).

| Name | Signature | Does |
|---|---|---|
| `ParseFile` | `func ParseFile(file *scanner.File, diags *scanner.Diagnostics, a mem.Allocator = context.allocator) *ast.File` | the syntax tree of `file`, which is in a `scanner.Set`; a mistake of the source is added to `diags` and the parser goes on; allocates: every node, every list in the tree, the lexer and the parser themselves are memory of `a`, which the caller frees all at once by freeing the arena that `a` is |
| `ParseFileMode`, `Mode`, `EmptySelector` | `func ParseFileMode(file *scanner.File, diags *scanner.Diagnostics, mode Mode, a mem.Allocator = context.allocator) *ast.File` | `ParseFile` with a mode (step 45.1): with `EmptySelector`, which only `tools/internal/ide` turns on, `x.` with no name behind the dot is a selector whose name is `""` (`"_"` without it, as in Go), for the completion of an editor; the diagnostics are the same. New: the compiler has no editor |
| `ParseImports` | `func ParseImports(file *scanner.File, a mem.Allocator = context.allocator) []string` | the import paths of `file` in the order of the source, reading no further than the last import at the head; allocates the list and the paths in `a` (the caller frees them with `strings.Free(p, a)` and `free(list, a)`); what the parse needs is an arena that it destroys |

## Changed

What differs from the Go package beyond the conventions of SPEC §17.1 (`std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `source.File`, `*source.Diagnostics`, `lexer.New(file, diags)` | `scanner.File`, `*scanner.Diagnostics`, `scanner.New(file, diags, a)` | the packages of the front end in Varemara |
| `func ParseFile(file, diags) *ast.File` | `ParseFile(file, diags, a)` | every node is memory of `a` |
| `func ParseImports(file) []string` | `ParseImports(file, a)` | new memory; the parse has an arena of its own, with `a` behind it |
| `&ast.Ident{...}` and every other composite literal that is a node | `ptr(p.alloc, ast.Ident{...})`, the generic `ptr[T]` of `memory.vare` | the address of a literal is that of a variable of the function that wrote it, which is gone when the function returns; a node is a block of `p.alloc` |
| `append(list, x)` on the slice of a node (`Names`, `List`, `Args`, `Specs`, `Decls`, `Comments`...), and the literals `[]ast.Expr{x}` | `appendTo(list, p.alloc, x)`, `one(p.alloc, x)` (`memory.vare`) | `append` is for dynamic arrays; the fields of the tree are slices (`[]T`, as in Go), which the parser makes as a dynamic array does (the capacity doubles from four, `Resize` of the allocator) and which stay `nil` until the first element is added, as Go's do (`CaseClause.List` is nil for `default`) |
| `defer func() { p.nestLev-- }()` | `defer p.leave()` where one `return` is not the only exit; in `parseBinaryExpr` and `parsePrimaryExpr`, whose `defer` subtracts a count that changes, the subtraction is written before each `return` | a closure that captures a counter is more than the function needs |
| the maps `declStart`, `exprEnd`, `operandSync` and the literals `map[token.Kind]bool{...}` of `parseArrayType` and `parseFieldDecl`, and `advance(to map[token.Kind]bool)` | `type syncSet int` with the constants `declStart`, `exprEnd`, `operandSync`, `rbrackSemi`, `semiRbrace` and the method `has(tok)`; `advance(to syncSet)` | a package of the library has no table that is built when a program starts (`std/README.md`, rule 10), and a set that is a `switch` needs no memory |
| `typeGuards map[*ast.TypeAssertExpr]bool` and `delete` | `typeGuards []*ast.TypeAssertExpr`, `dropTypeGuard` (a search from the end) and the sort of `reportTypeGuards` by position with `slices.SortFunc` | the one that is taken out is nearly always the last one put in; the guards that are left are reported in the order of their positions in both |
| `lexed map[source.Pos]bool` and `reported map[int]bool`, made with `map[...]{}` | `make(map[...]bool, p.alloc)` | a map holds the allocator that it was made with |
| a message built with `+` (`"expected " + what + ", found " + p.found()`) | `cat(...)` (`memory.vare`), which is `strings.Concat(context.temp, ...)` | `+` of strings is not in the language; `Diagnostics.Add` copies the message, so the text is memory of `context.temp` only for a moment |
| `p.tok.String()` in a message | `p.tok.String(context.temp)` | `Kind.String` takes an allocator, and allocates only for a kind without a name (`vare/token`) |
| the parameter `context string` of `expectClosing`, `atComma` and `listGoesOn`, and the variable of `parseParameterList` | `where` | `context` is a keyword |
| `panic(bailout{})` of `enter` at 100000 levels of nesting, and `recover` in `parseTree`, which returns the tree that was made until then with the comments | `enter` sets `bailed`, makes the current token the end of the file and reports; `next0` gives the end of the file from then on and `error` says nothing more, so that every loop of the parser ends at once and every function returns; `parseFile` leaves out the declaration that was half made; `parseTree` sets the comments | the language has no `recover` (SPEC §19). The tree is the one that Go's gives: what had been parsed before the declaration that was too deep, with its name and its imports and the comments of the file (`TestNesting`, `TestBailoutGivesBackAll`) |
| `maxNestLev = 100000` | `maxNestLev = 2000`, and 250 in a module of WebAssembly, whose engine has about 1 MB for calls (`depth_wasm32.vare`) | a program of Varemara has the stack of its thread and no way to recover from an overflow, and the parser and the walks after it call themselves once for each level (the parser ran out of the 8 MB of the main thread at about 4,000 levels of parentheses or of function literals, with the native backend and with gcc and clang, and at 16,000 of unary operators: QUESTIONS 580; at 1,645 of interfaces one inside a method of another, under gcc with the sanitizers, which is below the limit and is why `parseInterfaceType` counts three levels for each: QUESTIONS 772, review of M42, finding 3. "Half of the lowest" was true of the constructs that had been measured, not of that one). A file between 2,000 and 100,000 levels deep is a diagnostic here and a tree in the compiler; none of the repository is anywhere near |
| `parseTree(file, diags, head) (tree *ast.File)` with a named result for the `recover` | `parseTree(file, diags, head, a) *ast.File` | no `recover` |
| `parser` is a struct on the stack of `parseTree` (`p := &parser{...}`) | `p := ptr(a, parser{...})` | the same: a literal's address is of a variable of the function |
| `ParseImports`: `&source.Diagnostics{}` | `scanner.NewDiagnostics(scratch)` with the arena that `ParseImports` destroys | the mistakes are left out |
| `strconv.Unquote(spec.Path.Value)` returns the string | `strconv.Unquote(value, a)`, which allocates its result (the caller of `ParseImports` frees it) | |
| `doc.go` | `doc.vare` | |

New, unexported, in `memory.vare`: `sliceHeader`, `grown`, `appendTo`, `ptr`, `cat` and `one` (the helpers above; `grown` and `appendTo` are those of `text/template/parse`); in `stmt.vare` `dropTypeGuard`; in `parser.vare` `leave`, `syncSet`, `bailed`. In Go's `routeNames` is a function, here it is a method of the parser (`p.routeNames`) since it makes the list.

## Left out

| What | Why |
|---|---|
| `FuzzParseFile` | there is no fuzzing in `testing` (the language has no `testing.F`). Its seed corpus and the properties that it checks are `TestParserNeverFails` (the seeds of that test, each with 13 kinds of bad byte put in at every 13th place: the parser ends, the tree has a package name and can be walked) and `frontcompat.TestASTMalformed`. Its third property, that no position has two diagnostics, is false for the compiler's parser too (`TestTwoMistakesAtOnePosition`, QUESTIONS 581) |
| the flag `-update` of the golden tests | the golden files `testdata/parser/*.ast` belong to `internal/parser`, which still has them and its test of them; these tests only read them |

Every other name of `internal/parser` is here.

## Errors and their tags

None: no function of the package fails. A mistake in the program that is parsed is a diagnostic in the list that the caller gave (never an error of the package), and a file that cannot be read is the error of `scanner.ReadFile`. A nesting that is too deep is a diagnostic too ("exceeded max nesting depth").

## Memory

Go's code never frees; the collector does. Here `ParseFile(file, diags, a)` takes **every** block from `a`: the nodes, the lists of the nodes, the lexer (and the text of a raw string with carriage returns, and the map of its mistakes), the parser itself and its maps. The way to use it is an arena, destroyed when the whole run has ended; no node is freed alone. `TestEverythingIsGivenBack` parses a file with most kinds of nodes into an arena over a tracking allocator, walks the tree, destroys the arena and finds no block, no double free and no bad free; `TestEveryBlockIsOfTheAllocator` shows with a counting allocator in the context that no request goes to the allocator of the context while two files (one with mistakes) are parsed; `TestBailoutGivesBackAll` does the same for a file that is cut off by its depth.

- The strings of the tree (`Ident.Name`, `BasicLit.Value`, `Comment.Text`, the directive's name, arguments and text) are views of the bytes of the file (`vare/scanner`, QUESTIONS 531), so the file must live as long as the tree; but for a raw string with carriage returns, whose text is a block of the lexer's allocator, which is `a`.
- A message of a mistake is built in `context.temp` and copied by the list of diagnostics, which allocates in its own allocator.
- `ParseImports(file, a)` allocates the list and the paths in `a`; the parse itself has an arena of its own, with `a` behind it, which it destroys before it returns (`TestParseImportsOwnMemory`: only the list and the paths stay, and the allocator of the context is asked no time).
- `file.Line` makes the table of lines of the file when it is first asked for, in the allocator of the file's `Set`.

## SIMD

The functions of the parser whose work is a loop over bytes or numbers, and the answer for each: none has a version; each is a loop over tokens, over a list of pointers or over a few bytes, or one call of something that has one. `consumeComment` (the `strings.Count` of the newlines of a block comment, which `strings` has a version of), `directive` (`strings.Cut` and `strings.TrimSpace` of a comment), `isLitName` (the digits of `func1`, at most a few bytes), `parseIdentList`, `parseExprList`, `parseTagList`, `parseParameterList` (a loop over entries that are parsed one at a time), `parseStmtList` and `skipStmt` (a loop over tokens), `advance` (a loop over tokens that stops at a set), `listGoesOn` and `atComma` (a comparison), `metaPairs` and `hasPair` (a loop over the arguments of a call of `fail` or `grow`, a few), `appendTo` and `grown` (the growth of a list: the copy is the allocator's `Resize`, which moves a block with `memmove`), `reportTypeGuards` and `dropTypeGuard` (a list of the guards that were not taken out, nearly always empty) and `unparen` (a loop over nested parentheses). The tokens are `vare/scanner`'s, whose runs have versions (`docs/SIMD.md`, "`vare/scanner` (step 42.1)").

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `parser_test.go` | 14: `TestGoldenDecls`, `TestMalformedDecls`, `TestGoldenExprs`, `TestMalformedExprs`, `TestPrecedence`, `TestGoldenStmts`, `TestTour`, `TestMalformedStmts`, `TestRecovery`, `TestFileFields`, `TestBrokenFiles`, `TestNesting`, `TestPositions`, `TestParseImports` | all 14, in `parser_test.vare`, with all their rows (the golden files of `testdata/parser`, the tables of malformed sources, 24 precedences, every prefix and every deletion of the 24 test files, 8 constructs of nesting, the interfaces added by the review of M42) | |
| `fuzz_test.go` | 1: `FuzzParseFile` | 0 | `FuzzParseFile` (above) |

Changes of the port: a test makes an arena in its own function (`context.allocator = arena.Allocator()`, `defer arena.Destroy()`), since an assignment to `context.allocator` lasts for the function that makes it and its callees, and `TestBrokenFiles` empties one arena between parses; a source text is `strings.Bytes(text, context.allocator)`; the files of `testdata/parser` are read from the repository (`../../../testdata/parser`) and the golden trees compared as strings; `TestNesting` uses `maxNestLev` of this package (2000), so it asks for 1990/3 repetitions of parentheses and so on, and 2010 for the over case; `parenthesized` writes into a builder.

Added (10 tests, 24 in all with the 14 that are ported), in `varemara_test.vare`: `TestEverythingIsGivenBack`, `TestEveryBlockIsOfTheAllocator`, `TestParseImportsOwnMemory`, `TestBailoutGivesBackAll`, `TestNestingOfEveryConstruct` (function literals, blocks, ifs and calls, which cost the most stack), `TestParserNeverFails`, `TestTwoMistakesAtOnePosition`, `TestLexerMistakesAreNotRepeated` (the mistake of the lexer at a position that the parser looks at after it has read on), `TestNodeText` (the range of an identifier or a literal is its text) and `TestSemicolons`. Every package of the front end has its tests run in the eight variants of `internal/e2e`.

The Go side of the step has its tests in `internal/frontcompat` (`TestAST`, `TestASTMalformed`, `TestASTNesting`, `TestDumpProgramTests`).
