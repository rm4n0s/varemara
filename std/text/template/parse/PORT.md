# `text/template/parse`, ported

Source: Go 1.27.3, `reference/go/src/text/template/parse` (`lex.go`, `node.go` and `parse.go`, and their tests `lex_test.go` and `parse_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package that builds the parse trees of `text/template`: the lexer, the nodes and the parser. All of it is here (step 41.1). The files are Go's, in Go's order and with Go's names and comments; `memory.vare` is the one file that Go does not have (the helpers of the allocator).

`go run ./cmd/portcheck text/template/parse` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(name string, funcs ...map[string]any) *Tree` | the same, and `NewIn(a mem.Allocator, name string, funcs ...map[string]any) *Tree` | a function with `...` has no default allocator (`std/README.md`, rule 2): `New` allocates from `context.allocator`, `NewIn` from `a`. The tree remembers the allocator; its nodes, its strings, its lists and the text it parses are blocks of it |
| `func Parse(name, text, leftDelim, rightDelim string, funcs ...map[string]any) (map[string]*Tree, error)` | `Parse(...) map[string]*Tree cant` and `ParseIn(a, name, text, leftDelim, rightDelim, funcs...)` | as above; the error is a tag (below) |
| `func (t *Tree) Parse(text, leftDelim, rightDelim string, treeSet map[string]*Tree, funcs ...map[string]any) (tree *Tree, err error)` | `... *Tree cant Syntax` | the error is a tag. Go recovers a panic of `errorf` here: every function of the parser is `cant` here and passes the failure on with `try`, so nothing is recovered |
| `func (t *Tree) Copy() *Tree` | `Copy(a mem.Allocator = context.allocator) *Tree` | new memory. The copy has its own allocator `a`, and its nodes and strings are blocks of it (a node of Go's copy shares the strings of its tree) |
| `func (t *Tree) ErrorContext(n Node) (location, context string)` | `ErrorContext(n Node, a mem.Allocator = context.allocator) (location, ctx string)` | the two strings are new memory. The result `context` is `ctx`, since `context` is the name of the implicit context |
| `String() string` of `Node` and of every node type | `String(a mem.Allocator = context.allocator) string` | the text is new memory, which the caller frees with `strings.Free(s, a)`. The nodes that write their children (`ListNode`, `PipeNode`, `IfNode`, ...) make one builder and give it to the children's `writeTo`; they allocate only the result |
| `func NewIdentifier(ident string) *IdentifierNode` | `NewIdentifier(ident string, a mem.Allocator = context.allocator) *IdentifierNode` | new memory; `SetTree` and `SetPos` are as Go's |
| `Node` has `Copy() Node` | the same, and the unexported `copyTo(tr *Tree) Node` | a copy of a node is made in the memory of the tree that it is copied for: `Copy` copies into the tree of the node, `Tree.Copy` into the new tree. Go shares the strings of the text between the copies; here the text of a tree is a block of its own, so a copy that outlives the original must not point into it |
| a `Tree` that is a literal, or `nil` | the allocator of the context is used for it | `Tree.allocator()` |
| `const maxStackDepth = 10000` (a `var` in Go's tests), no limit on the nesting of control structures | `maxStackDepth = 1000` for the nesting of parentheses, and a new `maxControlDepth = 1000` for the nesting of `{{if}}`, `{{range}}`, `{{with}}`, `{{define}}` and `{{block}}` (a block goes on with the count of the tree around it) and for the length of a chain of `{{else if}}` or `{{else with}}`; `deeper` and `operand` fail with a `Syntax` error ("template nests too deeply") past them | Go's stack grows to a gigabyte; a thread here has 8 MB, which the parser has used up at about 3000 levels (4000 under the address sanitizer's fake stacks). The two counters are counters and not the address of the stack, which the sanitizers' stacks make wrong. In a module of WebAssembly, whose engine has about 1 MB for calls, the limits are 150 and 250 (`depth_wasm32.vare`). Measured and recorded in `docs/QUESTIONS.md` (the entries of step 41.1) |
| `var key = map[string]itemType{...}` of the keywords | a function `key(word string) itemType` (`itemIdentifier` for a word that is not one) | a variable of a package cannot start with a call that makes a map: there is no `init` (the same reason as in `flag`) |
| `item.String() string` | `item.String(a mem.Allocator = context.allocator) string` | new memory, except for the constant texts |
| `&lexer{...}` returned by `lex` | `lex(name, input, left, right, a)` allocates the lexer with `ptr(a, lexer{...})` | the address of a variable of the function would be gone when it returns (SPEC §5.1) |
| `goto decls` of `parse` | a labelled loop | the language has no `goto` |
| `strconv` conversions in `newNumber`: `*NumberNode, error` | `newNumber(...) *NumberNode cant BadNumber` | the error is a tag |

## Left out

| What | Why |
|---|---|
| `BenchmarkParseLarge`, `BenchmarkVariableString`, `BenchmarkListString` | benchmarks (no `testing.B`) |
| `Tree.recover` (unexported) | there is no `recover` in the language: the functions of the parser fail with `cant` (above) |

Every exported name of Go's package is here: `portcheck` finds none missing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `t.errorf(...)`: a `panic` with `fmt.Errorf("template: %s:%d: %s", ...)`, recovered by `Tree.Parse` and returned | the tag `Syntax` of `Tree.Parse` (route `Tree.Parse.Syntax`; below it `Tree.parseText->Tree.run->...->Tree.errorf.Syntax` for the function that failed) | `name`: the name of the template, `line`: the line, `text`: Go's whole message (`template: name:line: ...`) |
| `fmt.Errorf("%s", err)` of `newNumber`: `illegal number syntax`, `integer overflow`, `malformed character constant`, a `strconv` error | the tag `BadNumber` of `Tree.newNumber`. A number that the parser meets is turned into `Syntax` by `errorf` as in Go, since the parser adds the position; `BadNumber` is what `newNumber` itself says | `text`: the reason |
| `ParseIn` and `Parse` | the tags of `Tree.Parse`: `Syntax` | as above |

The message of an error here is a constant (SPEC §9.1), "template: syntax error" and "number syntax"; Go's message is the metadata `text`. `Tree.Parse` is the only function a program can name a tag of: the functions below it fail with the tag of `errorf`, which holds memory of the tree, and `Tree.Parse` copies the three values into an error of its own before it returns (`TestSyntaxTags`).

## Memory

Go's code never frees; the collector does. Here the tree has one allocator, the one of `New`, and everything that the parser makes is a block of it. The package has no function that gives one node back: the caller gives `New` (or `ParseIn`, `Copy`) an arena and destroys it when the trees are no longer used, as `text/template` does with the arena of a `Template`.

- `New(name, funcs...)`, `NewIn(a, ...)`, `Parse`, `ParseIn` and `Tree.Parse` allocate: the tree, its nodes, its lists, its names, the clone of the text, the lexer and the variables are blocks of the allocator of the tree. A parse that fails leaves them there for the arena.
- `Tree.Copy(a)` allocates the copy and all that it holds from `a`. `Node.Copy`, `ListNode.CopyList` and `PipeNode.CopyPipe` allocate from the allocator of the tree of the node.
- `String(a)` of a node, `ErrorContext(n, a)` and `NewIdentifier(ident, a)` allocate a new string or node from `a`. What `String` needs while it runs (the builder of the children) is released before it returns.
- `IsEmptyTree` does not allocate. `Tree.stopParse` clears the references that the parse used (the lexer, the variables and the functions). `Tree.add` puts the tree into the map that the caller gave.
- The dynamic lists of the parser (`ListNode.Nodes`, `PipeNode.Cmds`, `CommandNode.Args`, the variables) are slices that grow in the memory of the tree through `appendTo`, which asks the allocator for the room: an arena makes its last block longer where it lies.
- The tests run under the tracking allocator, with an arena per test: no block is left (`DoubleFrees` is zero). The sanitizers of the e2e variants find no leak.

## SIMD

The lexer scans the text of the template. The loops that look at bytes one rune at a time are `lexSpace`, `lexIdentifier`, `lexFieldOrVariable`, `scanNumber` (and its `accept` and `acceptRun`), `lexChar`, `lexQuote` and `lexRawQuote`: all of them are short (a token, a number, a name) and branch on every rune, so vectors would not help them. The two scans of many bytes are `lexText`, which looks for the left delimiter with `strings.Index`, and the counts of the lines (`l.line += strings.Count(..., "\n")`) of `lexText`, `lexComment` and `ignore`: both are calls of `strings`, which has its own vector versions. Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `lex_test.go` | 5 | 5: `TestLex`, `TestDelims`, `TestDelimsAlphaNumeric`, `TestDelimsAndMarkers`, `TestPos` | |
| `parse_test.go` | 12 | 12: `TestNumberParse`, `TestParse`, `TestParseCopy`, `TestParseWithComments`, `TestDelimsStringRoundtrip`, `TestKeywordsAndFuncs`, `TestSkipFuncCheck`, `TestIsEmpty`, `TestErrorContextWithTreeCopy`, `TestErrors`, `TestBlock`, `TestLineNum` | the 3 benchmarks (above) |

Changes of the port: a test makes its arena in the test function itself (`context.allocator = arena.Allocator()`, with `defer arena.Destroy()`), since an assignment to `context.allocator` lasts for the function that makes it and its callees; the nodes are compared by `String()` as Go does; the errors are read with `err.Tag`, `err.String("text")` and `err.Route()`.

Added, in `varemara_test.vare` (5 tests): `TestSyntaxTags` (the tag `Syntax` with its route and its metadata, and the tag `BadNumber` of `newNumber`), `TestParseIn` (the trees are memory of the allocator that was given, and `Parse` of a text with several `define`s), `TestCopyOutlivesTheOriginal` (a copy is still correct after the arena of the original was destroyed), `TestNodeStrings` (`String(a)` of every kind of node, the allocator rule) and `TestNestingTooDeep` (parentheses and control structures past the limit: a `Syntax` error, no crash). 22 tests in all. The tests run under the tracking allocator: no leak.
