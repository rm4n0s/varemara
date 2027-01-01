# `vare/ast`, ported

Step 75.1. The existing Directive and GenDecl nodes preserve //vare:embed and its literal argument. No extra node is needed.

Source: `internal/ast` of this repository (the compiler's Go package: `doc.go`, `ast.go`, `walk.go`, `dump.go`, `clone.go` and the tests `ast_test.go` and `clone_test.go`), step 42.2. It is a port of the project's own code, not of Go's library: there is no package of Go to compare with, so `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (below).

The nodes of the syntax tree of a Varemara file (SPEC §4 to §10, §24), the walk over a tree, the text that prints one (`Dump`, the format of the golden files of the parser and of `varemara dev ast`), and the copy of a tree (`Clone`). All of it is here, with the same names, in the same order, with the same positions and the same text. The files keep their names: `doc.vare`, `ast.vare`, `walk.vare`, `dump.vare`, `clone.vare`, and their tests.

**What holds the two to each other.** The Go test `internal/frontcompat.TestAST` runs `varemara dev ast` and `dump ast` (the program `tools/internal/dump`, which reads a file with `vare/parser` and prints its tree with this package) over every `.vare` file of `std`, `tools`, `examples` and `testdata`, those of `testdata/errors` included: the same bytes on the standard output (the tree) and on the standard error output (the diagnostics), and the same exit code. `TestASTMalformed` does the same for the sources of the lexer's tests and for about 1,500 copies of the files of the parser's tests with a token that does not belong put into them, a span cut out, or the end cut off; `TestASTNesting` for files nested as deeply as the parser allows. The golden files of `testdata/parser` are read by the tests of both packages.

## The exported names

The types are the compiler's, in the same order: `Node`, `Expr`, `Stmt`, `Decl`, `Spec` (the interfaces, with the unexported methods that keep them to this package); `Comment`, `CommentGroup`, `Directive`; `Field`, `FieldList` (with `NumFields`); the expressions `BadExpr`, `Ident`, `BasicLit`, `Ellipsis`, `FuncLit`, `CompositeLit`, `ParenExpr`, `SelectorExpr`, `IndexExpr`, `SliceExpr`, `TypeAssertExpr`, `CallExpr`, `StarExpr`, `UnaryExpr`, `BinaryExpr`, `KeyValueExpr`, `TryExpr`, `ContextExpr`, `RouteStep`, `RouteLit`; the types `ArrayType`, `SliceType`, `DynamicArrayType`, `MapType`, `StructType`, `CantClause`, `GrowsClause`, `FuncType`, `InterfaceType`; `MetaPair`, `TagCall`; the statements `BadStmt`, `DeclStmt`, `EmptyStmt`, `LabeledStmt`, `ExprStmt`, `IncDecStmt`, `AssignStmt`, `DeferStmt`, `ReturnStmt`, `BranchStmt`, `BlockStmt`, `IfStmt`, `CaseClause`, `SwitchStmt`, `TypeSwitchStmt`, `ForStmt`, `RangeStmt`, `FailStmt`, `GrowStmt`, `ResumeStmt`; the declarations `ImportSpec`, `ValueSpec`, `TypeSpec`, `BadDecl`, `GenDecl`, `FuncDecl`; and `File`. Each node has `Pos` and `End`, with the same bodies, and the field names of the compiler. `a` is the allocator that the function takes its memory from (`context.allocator` when it is left out).

| Name | Signature | Does |
|---|---|---|
| `Walk` | `func Walk(v Visitor, node Node)` | the nodes below `node` in the order of the source, `node` first; allocates nothing (`walkChildren`, a type switch that calls `Walk` for each child, in the order of `children`; before the review of M42 it made the list of the children of each node, as the compiler's `walk.go` does, which a garbage collector takes) |
| `Inspect` | `func Inspect(node Node, f func(Node) bool)` | `Walk` with a function; `f(nil)` after the children of a node that `f` did not skip |
| `Visitor` | `type Visitor interface{ Visit(node Node) (w Visitor) }` | |
| `Dump` | `func Dump(w io.Writer, node Node, a mem.Allocator = context.allocator) cant DumpWriteFailed` | the tree as indented text, one node a line; the text and the lists are memory of `a` that `Dump` gives back |
| `DumpPositions` | `func DumpPositions(w io.Writer, node Node, set *scanner.Set, a mem.Allocator = context.allocator) cant DumpWriteFailed` | `Dump` with `@line:col` after each node |
| `Clone` | `func Clone[N Node](n N, a mem.Allocator = context.allocator) N` | a copy that shares no node with the tree; every node and list of the copy is memory of `a`; nil stays nil |
| `FieldList.NumFields` | `func (l *FieldList) NumFields() int` | |

## Changed

What differs from the Go package beyond the conventions of SPEC §17.1 (`std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `source.Pos`, `*source.Set`, `token.Kind` | `scanner.Pos`, `*scanner.Set`, `token.Kind` | the packages of the front end in Varemara (`vare/scanner` is the port of `internal/source` and `internal/lexer`) |
| `func Dump(w io.Writer, node Node) error`, `DumpPositions(w, node, set) error` | `Dump(w, node, a) cant DumpWriteFailed`, `DumpPositions(w, node, set, a) cant DumpWriteFailed` | an error is a tag (SPEC §9); Go's wraps the error of the writer, which is not kept here (SPEC P6); the text and the lists of children are memory of `a`, given back before the function returns |
| `TagDumpWriteFailed` (an exported constant, the name of the tag) | the tag `DumpWriteFailed` of `Dump` and of `DumpPositions` | a tag is a name of the function that fails here |
| `dump` and `describe` build one `bytes.Buffer` and a string for each node (`"Ident " + n.Name`) | `describe(sb *strings.Builder, n Node)` writes the parts of the line to the builder; `writeStep`, `writeFirstLine`, `writeInt` (for `fmt.Fprintf(buf, " @%d:%d", ...)`), `write`, `kindText` replace `stepText`, `firstLine` and the concatenations | `+` of strings is not in the language, and a string for each node is a block for each node |
| `strings.Repeat("  ", depth)` | `writeIndent(sb, depth)`, and `writeIndentGeneric` that is the loop | see "SIMD" |
| `childList []child` with `append` | `childList [dynamic]child`, `children(n, a)` returns it made with `a` | `append` grows a dynamic array, and the list is memory that `Walk` and `dump` give back with `free` |
| `type inspector func(Node) bool` with the method `Visit` that returns itself | `type inspector struct{ f func(Node) bool }`, and `Inspect` gives `Walk` its address | an interface that holds a function value holds a copy of it, which is gone when `Visit` returns (SPEC §5.1) |
| `Clone[N Node](n N) N` over the package `reflect` (`cloneValue` goes through pointers, interfaces, slices and structs) | `Clone[N Node](n N, a mem.Allocator = context.allocator) N` over `cloneNode`, a `switch` on the node, and a function `clone<Node>` for each of the 63 node types, which copy the struct and then each pointer, list and interface in it (`cloneSlice[T]`, `cloneExpr`, `cloneStmt`, `cloneDecl`, `cloneSpec`) | the language has no reflection over its own types in a form that can build a tree in an arena (QUESTIONS 584); `TestCloneOfEveryNodeType` copies the sample of each node type and `TestEveryNodeType` fails for a node type without a function here |
| `panic(fmt.Sprintf("ast: unknown node type %T", n))` | the same | |
| the Go test `nodeTypes` reads the package's own files with `go/parser` | `nodeTypes` reads the lines of `*.vare` for `type X struct {` and `func (x *X) Pos()` | no parser of Go; the parser of this package would be a cycle for a test in the package, which has no import of it |
| `doc.go` | `doc.vare` | |

New, unexported: `writeIndent`, `writeIndentGeneric`, `indentation`, `write`, `writeInt`, `kindText`, `writeStep`, `writeFirstLine`, `cloneSlice` and the `clone<Node>` functions. They are placed before the first function that uses them where Go has no such function.

## Left out

Nothing: every name of `internal/ast` is here.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `Dump`, `DumpPositions`: `errors.NewErr(TagDumpWriteFailed, err)` | the tag `DumpWriteFailed` of `Dump` and of `DumpPositions` | none: the writer's own error is replaced (E3 of the AI guide), as Go's wraps it |

The message is a constant (SPEC §9.1): "tree cannot be written". A mistake in the program that was parsed is never an error of the package: it is a diagnostic in the list of the parser.

## Memory

Go's code never frees; the collector does. Here a node is memory of the allocator that the parser was given (`parser.ParseFile(file, diags, a)`), and the tree is freed all at once, by freeing the arena that `a` is; no node is freed alone, and no function of this package frees one.

- The nodes of a tree are made by the parser, not by this package: it has no constructor.
- `Walk` and `Inspect` make no request of any allocator (`TestWalkMakesNoRequest`: a `Failing` that counts sees none, and a walk works with an allocator that refuses; `TestWalkGivesEverythingBack`: no block lives after them, also when the visitor skips a branch). `walkChildren` has its own switch, held to `children` (which `Dump` uses) by `TestWalkOrderIsChildren`, for every kind of node. The depth of the recursion is the depth of the tree, at most the parser's limit of nesting, two frames (`Walk` and `walkChildren`) for each level (`TestWalkDeep`: 1,900 levels).
- `Dump` and `DumpPositions` take their text and their lists of children from `a` and give them all back before they return, also when the writer fails (`TestDumpGivesEverythingBack`). The error of a failed write is memory of the context, as every error is (SPEC §9.4).
- `Clone(n, a)` makes the copy in `a` and nothing in any other allocator (`TestCloneIsMemoryOfA`: the allocator of the context is asked no time, and a tracking allocator under the arena of the copy has no block left when the arena is destroyed). A nil list stays nil, and an empty one stays empty and not nil.
- `Pos`, `End`, `NumFields` and the other methods do not allocate.
- The strings in a tree (`Ident.Name`, `BasicLit.Value`, `Comment.Text`, the directives' texts) are views of the bytes of the file that was parsed, or, for a raw string with carriage returns, a block of the lexer (`vare/scanner`) of the same allocator; `Clone` shares them with the original, since nothing frees a string alone either.

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: `writeIndent`, the indentation of a line of `Dump`, has a version, `writeIndent` with the vectors against `writeIndentGeneric`, which is the loop of the port (`strings.Repeat("  ", depth)` is a loop of its own in Go): from 64 bytes of indentation (32 levels) it writes the bytes from a block of 64 spaces, which the library copies with its vector moves, and below that it is the loop. The numbers are in `docs/SIMD.md` ("`vare/ast` and `vare/parser` (step 42.2)").

Without a version, and why: `writeInt` (the digits of a line and a column, up to six), `writeFirstLine` (one `strings.IndexByte`, which has its own version), `write` and `writeStep` (a few strings, a copy for each), `describe` (a `switch`), `children`, `addIdents`, `addExprs`, `addStmts` and `addDirectives` (a loop over a list of pointers that appends each to the list: no arithmetic on the elements, and a list has a few elements), `Walk` and `Inspect` (a recursion), `Clone`, `cloneNode` and `cloneSlice` (the copy of a list of pointers is a call of a function for each, which allocates; there is nothing to do with vectors but the copy that the allocator makes of a block), `FieldList.NumFields` (a loop over the fields of a list that has a few, summing the length of a list of names: pointers to follow), `Pos` and `End` (single reads), `(*File).End` and the like.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ast_test.go` | 8: `TestEveryNodeType`, `TestSamples`, `TestDump`, `TestDumpDescriptions`, `TestDumpPositions`, `TestInspect`, `TestNumFields`, `TestDumpWriteFailed` | all 8, in `ast_test.vare`, with all their rows (63 samples) | |
| `clone_test.go` | 1: `TestClone` | 1, in `clone_test.vare`, in the package `ast_test` as there | |

Changes of the port: a test makes an arena in its own function (`context.allocator = arena.Allocator()`, `defer arena.Destroy()`), since an assignment to `context.allocator` lasts for the function that makes it and its callees; the nodes that a sample is made of are `mk(T{...})` and the lists `mkList[T](...)`, since `&T{...}` is the address of a variable of the function that wrote it and a variadic parameter is a slice of the caller's stack; `TestDumpWriteFailed` asks for the route `Dump.DumpWriteFailed` of the tag, and has no `errors.Is`; the failing writer fails with the tag `WriteFailed`.

Added (7 tests and a benchmark pair, 16 tests in all with the 9 that are ported): `varemara_test.vare` (`TestDumpGivesEverythingBack`, `TestWalkGivesEverythingBack`, `TestCloneIsMemoryOfA`, `TestCloneOfEveryNodeType`, `TestCloneOfNothing`, `TestIndentation`, `TestChildrenAreEveryNodeField`, which reads the fields of each sample with `reflect` and demands that `children` gives exactly the nodes in them) and `bench_simd_test.vare` (the pair `BenchmarkIndent` and `BenchmarkIndentGeneric`). Every tag has its route test (`varemara test` asks for it).

The Go side of the step has its tests in `internal/frontcompat` (`TestAST`, `TestASTMalformed`, `TestASTNesting`, `TestDumpProgramTests`), and the program `tools/internal/dump` has `main_test.vare`.
