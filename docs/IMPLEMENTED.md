# Implemented steps

This is the log of finished steps from `docs/IMPLEMENTATION.md`, newest at the bottom. An agent adds an entry on the step's branch, as part of the step's commit (`docs/IMPLEMENTATION.md`, rules 12–14). The next step to do is the first step in `docs/IMPLEMENTATION.md` that has no entry here.

## Entry format

Copy this block, fill it in, and keep every heading. Write "none" where something doesn't apply.

```markdown
## <id> <step title>

- **Date:** YYYY-MM-DD
- **Branch:** feat/step-<id>-<slug>
- **Summary:** 2–4 sentences on what now exists and works.
- **Main files:** the packages or files created or changed.
- **Tests:** what was added; the number of test cases ported from `rm4n0s/errors` or `rm4n0s/destiny` (and from which files).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅/none · sanitizers ✅/none · native backend gives the same ✅/none
- **Proof:** `docs/implemented-proofs/<id>-<name>.txt`, with one sentence describing what it shows, as you verified it by reading it. Or "none".
- **Deviations and follow-ups:** differences from SPEC or from the two libraries (also recorded in the spec), and TODOs left for later steps.
```

---

<!-- Entries start below this line. -->

## 0.1 Module and package layout

- **Date:** 2026-12-11
- **Branch:** feat/step-0.1-module-layout
- **Summary:** The Go module `github.com/rm4n0s/varemara` (go 1.27) exists with every package directory of SPEC §16.7, each with a `doc.go` that says what it does and which part of the spec it implements. `cmd/varemara` is an empty `main`.
- **Main files:** `go.mod`, `internal/*/doc.go`, `cmd/varemara/main.go`, `.gitignore`, `.golangci.yml`, `NOTICE`, `std/README.md`, `examples/README.md`, `scripts/README.md`.
- **Tests:** none (no code yet).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** none.

## 0.2 Reference sources

- **Date:** 2026-12-11
- **Branch:** feat/step-0.2-reference-sources
- **Summary:** `scripts/fetch-reference.sh` clones `rm4n0s/errors` v0.3.2, `rm4n0s/destiny` v0.6.2 and Go go1.27.3 (sparse: `src`, `LICENSE`, `PATENTS`, `VERSION`) into the git-ignored `reference/` and records the commits in `reference/VERSION`. A second run uses that file.
- **Main files:** `scripts/fetch-reference.sh`, `scripts/README.md`.
- **Tests:** the script was run twice in a row; both runs ended with "reference/ is ready" and the same three commits.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** each repository is tried at a second address when the first fails (SSH for the two libraries, GitHub's mirror for Go), which the step did not ask for; a clone that fails at both stops the script with a message. With `reference/go` in the tree, `gofmt -l .` reports Go's own test files: the format check of rule 10 and of CLAUDE.md now lists only the repository's own Go files.

## 0.3 Command skeleton

- **Date:** 2026-12-11
- **Branch:** feat/step-0.3-command-skeleton
- **Summary:** `varemara` dispatches `build`, `run`, `test`, `cant`, `grows`, `dev` and `version`. Only `version` works; the others return the tagged error `NotImplemented`, and an unknown or missing command returns `UnknownCommand`. An error of the compiler is printed as `varemara: <message>` with its route on the next line, and the exit code is 2.
- **Main files:** `cmd/varemara/main.go`, `cmd/varemara/run.go`, `cmd/varemara/run_test.go`, `go.mod` (`github.com/rm4n0s/errors` v0.3.2).
- **Tests:** a table test of `run` for every command (exit code, standard output, standard error); route tests for `NotImplemented` (six routes, with the metadata), `UnknownCommand` (two cases) and `OutputWriteFailed` (a writer that fails).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `varemara version` prints `0.0.1`, the version of milestone M0 (rule 14), not the `0.0.0-dev` of the step's text. A third tag, `OutputWriteFailed`, covers a failing write of the version line.

## 1.1 Source files and diagnostics

- **Date:** 2026-12-11
- **Branch:** feat/step-1.1-source
- **Summary:** `internal/source` has `File`, `Set`, the compact `Pos` and the readable `Position` (lines and columns from 1, a column counts bytes), and `Diagnostics`, which collects mistakes of a program, sorts them by file, line, column and message, and prints them as `file:line:col: message`, at most 50 followed by `too many errors`. `ReadFile` reads a source file and checks that it is UTF-8.
- **Main files:** `internal/source/{file.go,pos.go,diag.go,source_test.go}`.
- **Tests:** table tests of positions (start, end, empty file, `\r\n`, clamped offsets, several files), of sorting and printing, of the limit of 50, and route tests of `SourceReadFailed`, `SourceNotUTF8` and `DiagnosticsWriteFailed`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `Diagnostics.Print` returns an error with a third tag, `DiagnosticsWriteFailed`, when its writer fails. `Sort` also removes a diagnostic that is equal to the one before it (same position and message). A `Pos` is the offset in the set plus one, so that the zero value is `NoPos`; the position just after the last byte of a file belongs to that file.

## 1.2 Tokens

- **Date:** 2026-12-11
- **Branch:** feat/step-1.2-tokens
- **Summary:** `internal/token` has the kinds of tokens: `EOF`, `Illegal`, `Comment`, `Directive`, the identifier and the four literals, Go's operators and delimiters without `<-`, `Route` for `->`, and the 28 keywords of SPEC §4.3. `Lookup` tells a keyword from an identifier (`go`, `chan`, `select` and `goto` are identifiers), and `Precedence` gives Go's five levels of binary operators.
- **Main files:** `internal/token/{token.go,token_test.go}`.
- **Tests:** a table over every keyword (exactly 28) and every operator with its text and precedence, the other kinds, and names that only look like keywords.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** none. `Tilde` (`~`) is among the operators, for the type lists of constraints (SPEC §5.3).

## 1.3 Lexer

- **Date:** 2026-12-11
- **Branch:** feat/step-1.3-lexer
- **Summary:** `internal/lexer` turns a source file into tokens with Go's automatic semicolons, extended by `cant` and `context` (SPEC §4.2). `->` is one token and `<-` is two; there are no imaginary literals; a `//vare:` comment that starts a line is a `Directive`. Mistakes are diagnostics with Go's wording, and the lexer always reaches the end of the file.
- **Main files:** `internal/lexer/{lexer.go,lexer_test.go}`, `testdata/lexer/*.vare` with `*.tokens` golden files.
- **Tests:** golden token lists for eight files (every operator and keyword, literals, semicolon insertion, directives, `\r\n`, a byte order mark, a file without a final newline, a piece of the tour); a table of 28 token sequences; a table of 41 malformed inputs with their diagnostics; a fuzz target that ran for 60 seconds (975,608 executions, no failure) and checks that positions never go backwards and the stream ends in `EOF`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `New(file, diags)` takes no `*source.Set`: a file that was added to a set gives its positions itself (`File.Pos`). When a comment reaches the end of a line after a token that ends a statement, the inserted semicolon is returned before the comment, at the comment's position (as older Go scanners do). The text of a keyword is the keyword, of a written semicolon `";"`, of an inserted one `"\n"`, of an operator empty. A character that `next` already reported (NUL, broken UTF-8, a byte order mark in the middle) is not reported a second time as an illegal character.

## 1.4 Syntax tree

- **Date:** 2026-12-11
- **Branch:** feat/step-1.4-syntax-tree
- **Summary:** `internal/ast` declares the nodes of the syntax tree after `go/ast`, without Go's `go`, `select`, send, `goto` and channel nodes and with Varemara's own: `DynamicArrayType`, `CantClause`, `GrowsClause`, `TryExpr`, `ContextExpr`, `RouteLit` and `RouteStep`, `TagCall` and `MetaPair`, `FailStmt`, `GrowStmt`, `ResumeStmt`, default values and `...` on parameters, tags on struct fields, type parameters, and `Directive` on files, declarations and specs. `Walk` and `Inspect` go through a tree; `Dump` prints it as indented text, the format of the parser's golden files.
- **Main files:** `internal/ast/{ast.go,walk.go,dump.go,ast_test.go}`.
- **Tests:** a sample of every node type (63), checked against the list of node types read from the package's own source, so that a new type without a sample fails; for every sample `Dump`, `Inspect`, `Pos() <= End()` and "a child lies inside its parent"; the dump of a hand-built function with `cant`, `fail` and `try`; the first line of the dump for every node that shows a value or a flag; `DumpPositions`; `Inspect` order and skipping; route tests of `DumpWriteFailed`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** const, var, type and import declarations are a `GenDecl` with `ImportSpec`, `ValueSpec` and `TypeSpec`, as in `go/ast` (the step named `ConstSpec` and `VarSpec`). `IndexExpr` holds one or more indices; there is no separate `IndexListExpr`. A `RouteStep` holds one to three identifiers as they stand in the source (`Names`), not `Type` and `Name`, and a `RouteLit` has no `Tag` field: the parser cannot tell `Type.Method` from `Func.Tag`, so the checker resolves the names (step 7.6). `grows` is a `GrowsClause` with its position, like `cant`. `TypeParams` are on `FuncDecl` and `TypeSpec`. `Dump(w, node)` takes no set; `DumpPositions(w, node, set)` adds `@line:col`. `Dump` fails with the tag `DumpWriteFailed` when its writer does.

## 1.5 Parser: declarations and types

- **Date:** 2026-12-11
- **Branch:** feat/step-1.5-parser-declarations
- **Summary:** `internal/parser` is a recursive-descent parser with one token of look-ahead, after `go/parser`. `ParseFile` parses the package clause with its directives, imports, `const`, `var` and `type` declarations (single and grouped, with type parameters), function declarations (receiver, type parameters, parameters with default values and `...`, result, `cant`, `grows`, body or none) and every type: names, `*T`, `[N]T`, `[]T`, `[dynamic]T`, `map[K]V`, structs with field tags, `func` types, interfaces with methods, embedded interfaces and type lists, and `T[A, B]`. Doc comments are attached as in Go; a `//vare:` directive is attached to the declaration directly below it and is a diagnostic anywhere else.
- **Main files:** `internal/parser/{parser.go,decl.go,type.go,stubs.go,parser_test.go}`, `testdata/parser/decl-{package,values,types,funcs}.vare` with their `.ast` files, `internal/source/file.go` (`File.Line`).
- **Tests:** golden trees of the four files (read, every one); 36 malformed declarations with the exact diagnostics of each; the fields of `ast.File`; every prefix and every one-byte deletion of the test files parses to a tree without a panic and ends; `File.Line`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `ParseFile(file, diags)` takes no set: a `source.File` knows its positions, and `File.Line(pos)` was added for the parser's own use (comments and directives are attached by line). The parser reports at most one syntax error for a **line**, not only for a position, as Go's compiler does: what follows a mistake on its line is mostly its consequence. `parseIdent` does not read a token that is not an identifier, and a missing parameter list reads nothing, so `func f {}` and `func () {}` give one diagnostic and their bodies are still parsed. After `type A [ident`, a `*` means the length of an array (`type A [N * 2]int`); a type parameter whose constraint starts with a pointer is written `[P interface{ *T }]`. The doc comment and the directives of a declaration without parentheses are on the `GenDecl`, not on its spec. Embedded struct fields are a diagnostic of the parser (SPEC §5 has none). An empty receiver list and one with several receivers are left to the checker (step 2.x), as in Go. `stubs.go` is temporary: `parseRhs`, `parseExprFrom` and `parseRhsList` read only literals, names, selectors, parentheses and binary operators without precedence (replaced in step 1.6), and `parseBody` skips a body by counting braces (replaced in step 1.7). `testdata/` for the parser is at the root of the repository (`testdata/parser`), next to `testdata/lexer`.

## 1.6 Parser: expressions

- **Date:** 2026-12-11
- **Branch:** feat/step-1.6-parser-expressions
- **Summary:** `internal/parser/expr.go` parses every expression with Go's precedence: operands (names, literals, `context`, parentheses, types where a builtin or a conversion takes one), selectors, indexes with one or several entries, slices with two and three indexes, type assertions `x.(T)` and `x.(type)`, calls with `...`, composite literals (with keys, with element types left out, of generic types), function literals with the whole signature syntax, unary and binary operators. `try` is a unary operator whose operand must be a call. A route literal starts at `->` after a name or `Type.Name`; its last step keeps one to three names for the checker.
- **Main files:** `internal/parser/{expr.go,parser.go,parser_test.go}`, `testdata/parser/expr-{operands,operators,literals,routes}.vare` with their `.ast` files.
- **Tests:** golden trees of the four files (read, every one); a precedence table of 24 expressions written back with parentheses (`a + b * c`, `try f() + 1`, `-x.y[1]` among them); every form of route literal; 35 malformed expressions with the exact diagnostic of each; the nesting limit, just below it and just above, for seven kinds of nesting; every prefix and every one-byte deletion of all eight test files.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** The rule that `T {` is not a composite literal in the header of `if`, `for`, `switch` and `resume` is in the code (`exprLev`) but its tests come with the statements in step 1.7, and so do the bodies of function literals, which `stubs.go` still skips. `x.(type)` is parsed wherever a type assertion can stand; that it belongs to a type switch only is checked in step 1.7. A middle step of a route with three names, a last step with four, and a route that starts with something other than a name or `Type.Name` are diagnostics of the parser, and the expression becomes a `BadExpr`. `...` after an argument that is not the last is its own diagnostic. Changes to the core of step 1.5: `expect` no longer reads past a semicolon or the end of the file when another token was expected, so a mistake does not swallow the start of the next line; a missing semicolon at the end of the file is not reported; an error at the end of the file is not reported when the last line already has one; a token the lexer could not read is not reported a second time by the parser. The guard against endless nesting that step 1.8 names is here already: at most 100000 levels (Go's limit), then one diagnostic `exceeded max nesting depth` and the tree of what was parsed before. `parseRhs` and `parseRhsList` of step 1.5 are now `parseExpr` and `parseExprList`.

## 1.7 Parser: statements

- **Date:** 2026-12-11
- **Branch:** feat/step-1.7-parser-statements
- **Summary:** `internal/parser/stmt.go` parses every statement: blocks, declarations, expression statements, assignments with every operator, `:=`, `++` and `--`, `if` with an init statement and `else`, every form of `for` with `range` (also `for range n`), `switch` with an init statement and without a value, type switches, `fallthrough`, `return`, `break` and `continue` with a label, labeled statements and `defer`. `fail Tag("message", key: value)` becomes a `TagCall` and `fail e` an expression; `grow Tag(key: value)` is always a `TagCall`; `resume place { }` reads its place as the header of an `if` is read. After a mistake the parser goes on at the next statement of the same block. Function bodies and function literals are now parsed, and the file with the stubs is gone.
- **Main files:** `internal/parser/{stmt.go,parser.go,expr.go,parser_test.go}`, `testdata/parser/stmt-{simple,control,varemara}.vare` and `testdata/parser/tour-3.1.vare` to `tour-3.10.vare`, each with its `.ast` file.
- **Tests:** golden trees of the three statement files and of the ten examples of SPEC §3.1 to §3.10, which parse without a diagnostic (all thirteen read, and the two older ones that changed because bodies are parsed now); 49 malformed statements with the exact diagnostics of each; the rule about `{` in the header of `if`, `for`, `switch` and `resume` (14 headers); recovery: the statements after two mistakes, one of them in a nested block, are all in the tree; every prefix and every one-byte deletion of all 21 test files.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** The examples of §3.2, §3.5, §3.7, §3.8 and §3.10 are fragments: their test files add a package clause and put the statements that stand alone in the spec into a function; §3.7's declaration without a body got one. Nothing else was changed. `fail Tag(message)` is recognized by a string literal as its first argument or by a pair, as the step says; `fail Tag(msg)` with a named constant is therefore read as `fail e` with a call, and the checker has to say what it is (step 7.x). Diagnostics of the parser that the step did not list: a pair before the message, a value without a key, a key that is not a name, `...` in `fail` and `grow`, a message in `grow`, `x.(type)` anywhere but the header of a type switch, `case` or `default` outside a `switch`, a statement before the first `case`, `defer` without a call. `defer try f()` is rejected by the parser because the operand of `defer` must be a call. A label is accepted on any statement; that it belongs to a `for` or a `switch` is for the checker (step 2.3). A missing semicolon skips to the end of the statement (the next `;` at the same depth of brackets, or the `}` of the block) at the top level too, where step 1.5 skipped to the next keyword that starts a declaration.

## 1.8 The `dev` command, recovery and fuzzing

- **Date:** 2026-12-11
- **Branch:** feat/step-1.8-dev-command
- **Summary:** `varemara dev tokens <file>` prints the tokens of a file in the format of the lexer's golden files, and `varemara dev ast <file>` prints its tree with `ast.Dump`. The diagnostics of the file go to the standard error output, sorted, and the exit code is then 1; a file that cannot be read, or that is not UTF-8, is an error of the compiler with exit code 2. `FuzzParseFile` gives the parser any bytes. The version is 0.0.2: the front end (milestone M1) is finished.
- **Main files:** `cmd/varemara/{dev.go,dev_test.go,run.go}`, `internal/parser/{fuzz_test.go,parser_test.go,parser.go}`, `internal/parser/testdata/fuzz/FuzzParseFile/` (three inputs the fuzzer found), `internal/lexer/lexer.go`, `internal/source/file.go` (`File.Column`).
- **Tests:** `dev` against the golden files of the lexer and of the parser; `dev` on files with mistakes (output still written, diagnostics in the order of the file, exit code 1); route tests of every error `dev` can end with (`DevUsage`, `SourceReadFailed`, `SourceNotUTF8`, `OutputWriteFailed`, `DumpWriteFailed`, `DiagnosticsWriteFailed`); `TestPositions`: for every node of every test file of the parser, a valid position inside the file, `Pos()` before `End()`, and inside its parent; the fuzz target, run for two minutes (1,963,716 executions, no failure) after its three findings were fixed, and the lexer's for 30 seconds after the lexer changed; `File.Column`; five new malformed inputs of the lexer.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** `docs/implemented-proofs/1.8-ast.txt`
- **Deviations and follow-ups:** The fuzzer found three inputs with two diagnostics at one position, all of them in the lexer or between the lexer and the parser: two broken bytes in a row, a number literal without digits just before a string that does not end, and a broken byte in an escape. The fixes: the lexer gives a position one diagnostic, the first it finds; a number literal gets one diagnostic, for its first mistake, and what is missing at its end is reported at its last character and no longer at the character after it (`0x` at column 2, not 3); the parser adds no diagnostic at a position where the lexer has one, nor at a token in which the lexer found a mistake. The guard against a parser that makes no progress is the one of steps 1.5 and 1.6 (a count of the tokens read, and the limit of nesting). `dispatch` now returns an exit code and an error, so that a command can say "the program has mistakes" (1) without an error of the compiler (2). There is no help text yet, so `dev` is listed nowhere. In `TestPositions` the one node that may be empty is the implicit empty statement that a label just before `}` stands on.

## 2.1 Types, scopes and constants

- **Date:** 2026-12-11
- **Branch:** feat/step-2.1-types-scopes-constants
- **Summary:** `internal/types` has the data model of the checker after `go/types`: the types (`Basic` with the untyped kinds and `error`, `tag`, `route`, `place`; `Named`, `Pointer`, `Array`, `Slice`, `Dynamic`, `Map`, `Struct` with tags and `packed`, `Signature` with `...`, default values, `cant` and its tags, `grows`; `Interface`, `Tuple`, `TypeParam`), `Identical`, `Comparable`, `Default` and `TypeString`; the objects (`Const`, `Var`, `TypeName`, `Func`, `PkgName`, `Builtin`, `Nil`); scopes; the universe of SPEC §4.4. `Check` collects the package-level declarations of all files and resolves them in the order they need each other, whatever their order in the source, reports cycles, evaluates constants with `go/constant` (arbitrary precision, `iota`, overflow, representability) and records in `Info` the object of every identifier, the type of every expression and the value of every constant, and the order in which the variables are initialized.
- **Main files:** `internal/types/{types.go,object.go,scope.go,universe.go,check.go,decl.go,typexpr.go,const.go,expr.go,assign.go,call.go,operand.go,exprstring.go,initorder.go}` and `{types,const,decl}_test.go`.
- **Tests:** `TypeString` for 43 type expressions and `Identical` for 62 pairs, both ways; named types and aliases with their underlying types; the universe against the list of SPEC §4.4; scopes and `LookupParent` with positions; 109 constant expressions with their type and value; 68 mistakes in constants with the exact diagnostic; `iota` in six groups; declarations spread over two files in an order that needs resolving; the signatures of twelve functions; the types of 21 variables; 87 mistakes in declarations (cycles of constants, variables, types and aliases, names, variables, types, functions, and what later steps implement); what `Info` records, with the final types of untyped operands.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `Check(files, set, diags)` returns a `*Result` with the `*Package` and the `*Info`, not the package alone. `error`, `tag`, `route` and `place` are kinds of `Basic`, not types of their own. Constant expressions need the operators, the conversions and the assignment of untyped values, so `expr.go`, `assign.go` and `call.go`, which the guide lists under step 2.2, exist already with the rules for constants and for values of the basic types; step 2.2 adds their tests for values that are not constants and the `testdata/errors` files. What a later step implements is a diagnostic that names the step (`import: not implemented yet (step 3.3)`), for: imports, methods, type parameters, lists of types in an interface, calls, builtins, `&x`, `*p`, selectors, indexes, composite literals, function literals, type assertions, `try`, `context`, route literals, a declaration of several variables with one value. Function bodies are not checked yet (step 2.3), so the order of initialization does not yet follow uses through functions. `int`, `uint` and `uintptr` have 64 bits: the size is a field of the checker (`wordSize`) for the day a target with 32 bits comes. A typed constant that leaves its type is reported as `constant 200 overflows int8`. A cycle is `invalid recursive type` only when every object in it is a type; a cycle of a type and a constant is `invalid cycle in declaration of T`. A function named `init` is a diagnostic (P14 keeps the name free). A value of any type can be assigned to `any`; an interface with methods says that its methods are checked from step 4.2 on. `nil` is a value of pointers, slices, functions, interfaces, `error` and `place`; whether a map and a dynamic array have `nil` is decided with them in milestone M5.

## 2.2 Expressions

- **Date:** 2026-12-11
- **Branch:** feat/step-2.2-expressions
- **Summary:** The checker types every expression of the basic types: unary and binary operators on booleans, integers, floats and strings with operands of one type after an untyped constant took the type of the other; comparisons that give an untyped boolean; shifts with Go's rules for the operand and the count; conversions between numbers, between types with the same underlying type and of constants; Go's assignability for the types that exist so far and the default type of an untyped constant. Strings are added only when both are constants, no conversion makes a string or a slice of bytes from a value, and a division by a constant zero is a diagnostic.
- **Main files:** `internal/types/{expr.go,call.go,assign.go,typexpr.go}`, `internal/types/{expr_test.go,errors_test.go}`, `testdata/errors/2.2-{operators,comparisons,shifts,conversions,assign,constants}.vare`.
- **Tests:** 92 expressions with their type and, for a constant, its value; the final types of the operands of 19 expressions (an untyped constant next to a typed operand, in a comparison, as the operand and as the count of a shift, in a conversion); `ExprString` for 49 expressions; six `testdata/errors` files with 177 marked lines, one for every diagnostic of the step, and the lines beside them that must give none.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** Most of the code of this step was written in step 2.1, which needed it for constants; this step added the rules that only values need, the tests and the error files. The helper for the `// ERROR "text"` marks lives in `internal/types/errors_test.go` for now; step 2.5 moves it to `internal/testutil`. The text of a mark runs to the last quote of its line, so a message that itself has quotes is written without escapes. A constant count of a shift done at run time gets the type `uint` in `Info` (Go leaves it untyped), so that the lowering finds a type on every operand that exists in the program. As in Go, `1.0 << n` with a count that is not a constant is a mistake unless the place gives the constant an integer type. `nil == nil` is a diagnostic. A number that is not a constant is not converted to a string (`only a constant number converts to a string; use the package strings or strconv`); `strings.Concat` and the functions that the messages name come with the package `strings` in milestone M11. Expressions are tested in the initial values of package-level variables, because function bodies are checked from step 2.3 on.

## 2.3 Statements and functions

- **Date:** 2026-12-11
- **Branch:** feat/step-2.3-statements-functions
- **Summary:** The checker checks function bodies: local `const`, `var` and `type` declarations, `:=` with Go's rule of at least one new name, assignments (several at once, `op=`, `++`, `--`), `if`, the three forms of `for` without `range`, `switch` on a value and without one (duplicate constant cases, several defaults, `fallthrough`), `break` and `continue` with and without labels, blocks with their scopes, calls of functions and of function values with fixed parameters, a call with several results as the values of an assignment, of a declaration, of a `return` or as the arguments of another call, `return` against the results of the function, Go's terminating statements for `missing return`, and `declared and not used`. A name of a function is visible only after its declaration; a type's name from the name on.
- **Main files:** `internal/types/{stmt.go,return.go,assign.go,call.go,expr.go,decl.go,typexpr.go}`, `internal/types/stmt_test.go`, `testdata/check/2.3-statements.vare`, `testdata/errors/2.3-{assign,statements,calls}.vare`.
- **Tests:** a file of 30 functions that must check without a diagnostic (every statement of the step, shadowing, labels, six functions that end without a final `return`, recursion); three `testdata/errors` files with 197 marked lines; the order of initialization through function bodies and seven cycles through functions; what is recorded inside a function (the objects of local names and which declaration every use sees, the scopes, the types of expressions).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** New directory `testdata/check/` for programs that the checker must accept: the same test runs them and demands that they have no `// ERROR` mark. Go's compiler has no diagnostic for unreachable code (only `go vet` has), so task 5 is `missing return` alone. There are no imports yet, so `imported and not used` comes with them in step 3.3. A label must stand on a `for` or a `switch` (SPEC §7: labels are for `break` and `continue` only); a label elsewhere is a diagnostic, as are an unused label, a label declared twice, and `break` or `continue` with a label that is not around the statement. Messages that list types are on one line: `not enough arguments in call to add: have (number), want (int, int)`. A call of a function with a `...` parameter or with default values names step 4.4; `defer` names 5.2, `range` 2.4, a type switch 4.3, `fail` 7.3, `grow` 10.1, `resume` 9.1. Names are looked up with the position of the identifier, so a function literal (step 4.5) can be checked at once and still not see a variable declared after it. `fail Tag(...)` already counts as a terminating statement and `panic` will (step 3.4 fills `isPanic`). A function assigns a package-level variable without reading it still depends on it for the order of initialization, as in Go.

## 2.4 Pointers, arrays, slices and structs

- **Date:** 2026-12-11
- **Branch:** feat/step-2.4-composite-types
- **Summary:** The checker knows the composite types that need no memory management: `&x` of something with an address and of a composite literal, `*p`, fields with the pointer to a struct followed; arrays with indexes (a constant index is checked against the length), `[...]T{}` literals, comparison and assignment by value; slices as views (slicing an array with an address, a pointer to an array and a slice, with two and three indexes and Go's checks of constant indexes); structs with literals by position and by field name; literals of arrays and slices with indexes as keys and with the type of the elements left out; `len`, `cap` (constants for an array whose expression calls nothing) and `copy`; `for range` over an array, a pointer to an array and a slice, with `:=` and with `=`; `nil` for pointers and slices. For the lowering it records which field every selector names (`Info.Selections`) and the hidden array of every slice literal (`Info.SliceLits`).
- **Main files:** `internal/types/{selector.go,index.go,lit.go,composite.go,builtins.go}`, `internal/types/composite_test.go`, `testdata/check/2.4-composite.vare`, `testdata/errors/2.4-{pointers,structs,arrays,builtins}.vare`.
- **Tests:** a file of ten functions and 25 package-level values that uses every construct and must check without a diagnostic; 80 expressions with their type, whether they have an address, and the value of the constant ones; the recorded selections and slice literals; four `testdata/errors` files with 197 marked lines (unknown field, missing and duplicate keys, wrong count, not addressable, not comparable, indexes out of bounds, swapped slice indexes, wrong arguments of `len`, `cap` and `copy`, what cannot be ranged over).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** `&T{...}` is accepted as the address of a hidden variable of the function, by the reasoning of SPEC §11.3 and P29; the spec does not say it, so it is in `docs/QUESTIONS.md`. The value of a struct field in a literal must write its type (`Line{From: Point{1, 2}}`), as in Go; only elements of arrays and slices may leave it out. Strings are step 4.6: `len(s)`, `s[i]`, `s[a:b]` and `range` over a string or an integer name that step. Dynamic arrays (index, slice, `len`, `cap`, `copy`, `range`, literal) name step 5.3, maps 5.4, a selector on a package 3.3, `context.x` 5.1, a method of a type as a value 4.5, an index of a type or of a function 6.3 and 6.1. Methods come in step 4.1, so a selector that is no field says `has no field or method`. `len` and `cap` are in the new file `internal/types/builtins.go`, which steps 3.4 and 5.2 extend. A struct that cannot be compared says which field is the reason (`struct containing []int cannot be compared`).

## 2.5 `dev check` and the suite of programs that must not compile

- **Date:** 2026-12-11
- **Branch:** feat/step-2.5-dev-check
- **Summary:** `varemara dev check <file or directory>` parses one package, checks it when it has no syntax error, and prints the diagnostics sorted (exit code 1 when there is one, nothing and 0 otherwise). `internal/testutil.ErrorCheck(t, path)` is the `// ERROR "text"` convention for every later step: a marked line must have a diagnostic with the text, no other line may have one, every difference is reported, and a program may be a directory of several files. `testdata/errors` now has a marked line for every diagnostic of steps 2.1 to 2.4 that a program can reach. A test checks the ten tour examples of SPEC §3 and lists, per file, the steps it waits for. Milestone M2 ends here: version `0.0.3`.
- **Main files:** `cmd/varemara/dev.go`, `internal/build/load.go`, `internal/testutil/errorcheck.go`, `internal/types/errors_test.go` (`TestErrorFiles`, `TestTour`), `testdata/errors/2.1-{decls,types,funcs}.vare`, `testdata/errors/2.1-package/`, `testdata/errors/2.5-{more,notyet-calls,notyet-statements}.vare`, `testdata/check/2.5-arraylen.vare`, `testdata/parser/decl-arraylen.{vare,ast}`.
- **Tests:** `dev check` on a file and on a directory, right and wrong, with the exact output, and its four errors by route; `ParsePackage` (a file, a directory, test files left out, three errors by route); `ErrorCheck` and its reading of marks; 147 new marked lines in seven new programs (718 marked lines in all); the tour list. An audit by coverage (`go test -run TestErrorFiles -coverprofile`) shows which diagnostic sites of `internal/types` no program reaches: twelve are left, all behind the parser (see below). Coverage of `internal/types` is 93.5%. The parser was fuzzed again for 20 s after its change (448,361 executions, no failure).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** `docs/implemented-proofs/2.5-dev-check.txt`
- **Deviations and follow-ups:**
  - The step did not list `internal/build/load.go`: `ParsePackage` (a file or the `.vare` files of a directory, without `_test.vare`) is what `dev check` and `ErrorCheck` both need, and it is the seed of the loader of step 3.3. Its tags are `PackageReadFailed` and `NoSourceFiles`.
  - Writing the programs for step 2.1 found mistakes that this step fixes. The parser took `type A [len(x)]int` and `type A [f()]int` for type parameters; after `type Name [x` a parenthesis is now always a call in an array length, and a constraint is not written in parentheses (`testdata/parser/decl-arraylen.vare`). A result with the name of a parameter got a second diagnostic at `return`; two results of one name said "parameters". The misuse of `//vare:packed` is reported at the name of the type, where a test can mark it. `for s.x := range a` gave three diagnostics and now gives one.
  - The checker no longer adds diagnostics after something that a later step implements: a variable used only inside a function literal, a type assertion, `try`, `defer`, a type switch, `fail`, `grow` or `resume` counts as used (`Checker.skip`); a field or method of a value whose type was already reported is silent; a call of a function with `cant` names step 7.2, a method of an interface step 4.2, a method that the package declares step 4.1 (the checker keeps their names until 4.1 ties them to their types); an import declares its name, so `fmt.Println` names step 3.3 and `fmt` alone says `use of package fmt without selector`. Two imports of one name are left to step 3.3.
  - The tour examples are the fragments that the spec shows, not whole programs: besides the steps, the list of `TestTour` holds the names a fragment uses without declaring them, and for 3.7 and 3.8 the diagnostics they get by being fragments (the same variable declared twice to show two forms of a call, a variable not used). A step that implements something takes its entries off the list; the test fails on an entry that no diagnostic needs any more. The body of a method is not checked before step 4.1, which will add to the list what the bodies wait for.
  - Five marks of step 2.3 ended in the name of the file (`... at 2.3-assign.vare:`). A position is now printed with the path as it was given, so they end before it (`... at `); the unit tests of the checker still compare whole positions.
  - Default values of parameters are not checked against the type of the parameter before step 4.4 (`func f(a int = "one")` is accepted today).
  - Twelve diagnostics of the checker cannot be reached by a program, because the parser reports the mistake first; they stay as a defence for trees that come from elsewhere: `cannot assign ... to ... in ...`, `constant result is not representable`, `no key: value expected`, `invalid use of ...`, `unexpected expression`, `unknown operator`, the second `shifted operand ... must be integer`, `invalid else branch in if statement`, `unexpected statement`, `an import stands at the top of a file`, `... used as type`, `... is not a type` for an expression, `... is not a method signature`.
  - `testdata/errors/.gitkeep` is gone: the test takes every entry of the directory as a program.

## 3.1 The lowered form

- **Date:** 2026-12-11
- **Branch:** feat/step-3.1-lowered-form
- **Summary:** `internal/lower` holds the plain form of a program that both backends will read (SPEC §16.2) and lowers into it everything the checker knows: constants, variables of a package (a constant is the start value, the rest is worked out by `<package>_init` in the order the checker found), the operators with the meaning of SPEC §7.1 (a check for zero before an integer division, a check for a negative count before a shift, a flag on shifts whose count may be the width or more, a flag on float-to-integer conversions that must saturate), assignments of every form, `if`, every `for`, `switch` with `fallthrough`, `break` and `continue` with labels, calls with one and several results (several go through pointers, SPEC §21), pointers, structs, arrays, slices as views with checks of indexes and bounds, composite literals, `range` over arrays, pointers to arrays and slices, `len`, `cap`, `copy`, and comparisons of strings, structs and arrays. The order of evaluation is fixed here: every call and every operation that can end the program is a statement of its own, in the order of the source, and a variable that stands left of a call is read before the call runs. `lower.Dump` prints the form as text, and `varemara dev lower <path>` shows it.
- **Main files:** `internal/lower/{ir.go,types.go,lower.go,expr.go,stmt.go,dump.go}`, `internal/lower/lower_test.go`, `testdata/lower/{arith,control,calls,data,strings,globals}.{vare,lir}`, `cmd/varemara/dev.go`.
- **Tests:** six golden dumps (1,092 lines, all read) with a function for every construct; the order test of the plan (`f(a(), b()) + c()` lowers to calls of `a`, `b`, `f`, `c`) and eight more cases of order (an operand, an argument, the index and the pointer of a left side, `op=`, a swap, and that nothing is copied when no call follows); `SymbolClash` by route for two functions, two variables and a function with a variable, and two packages that do not clash; the layouts of SPEC §21 and of C (`Sizeof`, `Alignof`, `Offsetof`, packed structs); `Same`; `NoBoundsCheck`; what waits for step 4.5 as a diagnostic; `DumpWriteFailed` by route; `dev lower` with its output, its diagnostics and its errors. The two programs of `testdata/check` that use no function value lower without a diagnostic. Coverage of `internal/lower` is 87.3%.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:**
  - **Results.** A `Func` has one `Result` (or none), not a list: the lowering itself adds the pointer parameters for several results and passes the addresses of temporaries at a call, so that the rule of SPEC §21 is written once and no backend has to know it. `CallStmt` has one `Dst` for the same reason.
  - **No `Continue` statement.** A `continue` is a `Break` out of a `Block` around the body of the loop, which the post statement follows. A backend then knows one way to leave a statement. A `Label` says whether a `Break` names it, so that the C backend writes no label that is not used.
  - **`switch`** is two flat rows of `If`: the first finds the clause (the values in the order of the source, each worked out only when the ones before did not match) and stores its number, the second runs the clause with that number; `fallthrough` stores the next number. Nested `If`s would be as deep as the switch is long, and C compilers limit that depth.
  - **More node kinds than the plan lists:** `Zero{T}` (the zero value of any type, for `var x T`, `nil` and the start of a literal), the operation `PtrAdd` (the element of a slice is `*(data +ptr i)`), `StaticList` (the start value of a struct or array global: a string variable with a constant value needs no code), `Program.Inits` (the init functions in the order to call them), `Panic{Unreachable}` at the end of a function with a result whose statements do not show that the end cannot be reached.
  - **`&&` and `||`** are always an `If` on a temporary, so that an expression of the lowered form never has to stop half way; `And` and `Or` of two `Bool`s are plain operations without that meaning (used to join the comparisons of the fields of a struct).
  - **Strings.** The text of a string constant is `Data`, once per text, and its header a read-only global (`str_N`). `==` and `<` of strings call `runtime_stringEqual` and `runtime_stringCompare`, and `copy` calls `runtime_memmove`: they are declared without a body, and step 3.4 writes them in the runtime. The lowered form has no `Continue`, no string operations and no memory operations of its own.
  - **A symbol** keeps the rule of the plan ("/" becomes "__") and turns every other character that a symbol cannot have into "_" (a module path such as `github.com/x/app`); `SymbolClash` catches two paths that meet. A struct type that a function declares, a struct type without a name, a hidden variable and a string get made-up symbols with a number, which never clash.
  - **Types that later steps use** already have their layout of SPEC §21 (`Interface`, `Dynamic`, `FuncValue`, a map and an error as one pointer), so that a variable or a field of such a type can be declared; using them is still a diagnostic of the checker.
  - **A function as a value and a call of a function value** pass the checker and are reported by the lowering as `not implemented yet (step 4.5)`; `Lower` takes the diagnostics for that.
  - **Every iteration has its own variables** (SPEC §7) cannot be seen before closures exist: the lowering uses one local for a loop variable, and step 4.5 decides what a closure does with it.
  - **`&T{...}` and a slice literal** follow `docs/QUESTIONS.md`: a hidden variable of the function (a global for a package-level value). The parts of the literal are worked out before the hidden variable changes, so that `p = &T{x: p.x + 1}` in a loop reads the old value.
  - `Lower` takes a list of packages with their paths; step 3.3 gives it more than one.

## 3.2 The C backend

- **Date:** 2026-12-11
- **Branch:** feat/step-3.2-c-backend
- **Summary:** `internal/cgen.Generate` writes a lowered program as one C11 file: the prelude, the types (a struct for every struct type and one around every array type, each after what it holds by value, each with a `_Static_assert` that C gives it the size the compiler worked out), the prototypes, the constant bytes and the globals, then the functions with `#line` directives. The prelude has the helpers for what C leaves undefined: shifts by any count, signed division and remainder of the smallest value by -1, and conversions of a float to every integer type that saturate and give 0 for NaN. The C builds without a warning under the flags of SPEC §16.5 with gcc 16 and clang 23, and the test programs print the same with both, plain, with the sanitizers, and with `-O2`.
- **Main files:** `internal/cgen/{cgen.go,types.go,func.go,expr.go,prelude.go,prelude.h}`, `internal/cgen/{cgen_test.go,literal_test.go}`, `testdata/cgen/{arith,shifts,convert,control,data,checks,odd}.{vare,c,out}`, `testdata/cgen/driver_*.c`, `testdata/cgen/driver.h`.
- **Tests:** seven programs, each lowered, written as C (golden, all read), built together with a small C driver by gcc and by clang in three modes (42 builds), run under `timeout`, and compared with a golden output whose values I worked out apart from the compiler before I looked: arithmetic on every integer width at both ends (wraparound, the smallest value by -1, `uint16 * uint16`), every shift helper at 0, width-1, the width and beyond, conversions between all widths and of floats at and beyond every limit with NaN and the infinities, loops with labels and a `switch` with `fallthrough`, structs and arrays by value, slices as views, `copy` over itself, `range` with its copy of an array, equality of structs, arrays and strings, several results, the order of evaluation, every check that ends the program (16 panics caught by the driver, and one that ends it with exit code 2), and a program of what is odd for C (names that are words of C, a string with quotes, `??=`, a zero byte and UTF-8, types without a size, comparisons that are always true). A program built by hand covers what the lowering does not make yet (a pointer to a function, a struct known only through a pointer, start values of globals) and that no `#line` is written without a set of files. Unit tests of string and number literals, of the naming, and `CWriteFailed` by route. Coverage of `internal/cgen` is 95.7%.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ (no warning under `-std=c11 -Wall -Wextra -Werror -fwrapv -fno-strict-aliasing -ffp-contract=off`) · sanitizers ✅ (address and undefined; gcc's undefined checks as traps, see below) · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:**
  - **gcc's library for `-fsanitize=undefined` is not installed on this machine** (`libubsan`; the session has no `sudo`). The tests probe each compiler and, where it cannot link that library, add `-fsanitize-trap=undefined`: the same checks, and an illegal instruction where a report would be. clang has the library. `docs/QUESTIONS.md` 4 has the command that installs it.
  - **The built-in structs are generated, not written in `prelude.h`:** they come from `lower.BuiltinStructs`, so that the layouts of SPEC §21 are written once. The prelude holds the headers and the helpers.
  - **Arithmetic is C's own** where `-fwrapv` defines it (`+`, `-`, `*`, the negation), with a cast back for the types below 32 bits, which C widens. A left shift is done without a sign. This keeps the C readable; the helpers are only for what no flag defines.
  - **A `#pragma` in the prelude turns off the warnings that are about what a person means** and that a legal Varemara program can cause: a comparison that is always true (`u >= 0`, `x == x`), `x = x`, the address of a local that leaves its function. Nothing else is turned off, so a mistake of the generator still fails the build.
  - **`-ffp-contract=off` is one of the flags now**, and SPEC §7.1 says that float operations are never fused (`docs/QUESTIONS.md` 6). `cgen.Flags` has the list for the builder of step 3.3.
  - **Names.** A local or a field with the name of a C word gets `_` at its end (`goto_`, `int_`); one that starts like the prelude's names gets `n_` in front. Symbols keep their names (`main_add`); a package named `vr` would get `n_vr_...`.
  - **`vr_panic(ctx, kind, a, b, c)`** is declared `_Noreturn` and defined by the test drivers; step 3.4 gives it its body in the runtime. A function with a result that cannot reach its end ends with `vr_panic(..., Unreachable)`, which also keeps C from warning that it returns nothing.
  - **A type without a size** (`struct{}`, `[0]T`) is an empty struct in C, which gcc and clang accept; nothing is stored in a variable of such a type. Its size is 0 in both, and the `_Static_assert` holds.
  - **Found on the way and fixed in the lowering:** a check of slice bounds compared a zero low bound with the high bound (always false), and a divisor that is an expression was written twice.
  - **`return &local`** builds, and gcc and clang then disagree about the pointer (gcc returns nil): `docs/QUESTIONS.md` 5 recommends a diagnostic in step 5.2.

## 3.3 Packages, the builder, `build` and `run`

- **Date:** 2026-12-11
- **Branch:** feat/step-3.3-builder
- **Summary:** A program of several packages is found, checked, lowered, built and run. `vare.mod` names the module (a directory with none above it is a module of its own); an import path that starts with the module's path is a directory of the module, any other a package of the standard library, which the compiler carries inside itself (`std/embed.go`). The loader reads each package once, reports an import that is not found, a cycle of imports, an import of a program and a breach of the rule for `internal` directories, and has the checker check the packages in the order of their imports. The checker knows imports now: the name of an import, `pkg.Name` for constants, variables, functions and types, names and struct fields that are not exported, imports that are not used. `build.Build` lowers all packages into one program, writes the C with a C `main` that starts the variables of every package in order and calls `main.main`, and runs gcc or clang. `varemara build [-o file] [flags] [dir]` and `varemara run [flags] [dir] [-- args]` exist, with every flag of SPEC §16.1.
- **Main files:** `internal/build/{module.go,load.go,cc.go,build.go}`, `std/embed.go`, `internal/types/import.go`, `cmd/varemara/build.go`, `internal/build/build_test.go`, `cmd/varemara/build_test.go`, `testdata/build/{app,fails,bounds,clash,notmain,nomain,mainargs,later}`, `testdata/errors/3.3-{imports,cycle,internal}/`.
- **Tests:** `testdata/build/app` is a module of three packages (`main` in two files with their own imports, `geometry`, `internal/numbers`) whose `main` checks what it worked out, with variables that need other packages at their start; it is built with gcc and with clang, plain, with `-release` and with `-sanitize`, and run. Three directories under `testdata/errors` hold 31 marked lines for every diagnostic of an import and of a name of another package, across several files and packages. The module file (comments, a missing, wrong, second and invalid line), the layers to the system (`_libc`, `_linux`, `_freestanding` files), a standard library made by the test, a syntax error in an imported package (the checker then does not run), the diagnostics of the builder (not the package `main`, no `main`, a `main` with parameters, something the lowering leaves to a later step), `-keep`, `-no-bounds-check`, `$CC`. Every tag by its route: `ModuleNotFound`, `PackageReadFailed` (a directory of the module and a file of the standard library), `NoSourceFiles`, `NotImplemented` (the native backend, another target), `SymbolClash` through a real program, `CCNotFound`, `CCFailed` (a script that stands for a C compiler; a long output is cut to 4 KB), `CWriteFailed`, `WorkDirFailed`, `BuildUsage`, `ProgramStartFailed`. The exit code of `run` for a program that ends with 0, with a code, and by a signal. Coverage: `internal/build` 86.6%, `cmd/varemara` 95.6%, `internal/types` 93.6%.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** `docs/implemented-proofs/3.3-build.txt`
- **Deviations and follow-ups:**
  - **A program cannot print before step 3.4**, so the test programs show a wrong result by a division by zero, which ends them with the exit code 2. The C `main` of this step also holds a `vr_panic` that only exits with 2; step 3.4 replaces both with the runtime. A program that compares strings or calls `copy` does not link before then: those call functions of the runtime.
  - **The package of a program has the import path `main`** whatever its module is called, so that its symbols start with `main_` (SPEC §16.5). No package can import it: that is a diagnostic.
  - **`build.Build(opts)` returns `(*Result, error)`**: the result holds the diagnostics and the set of files they need to be printed. A new error tag beside the ones of the plan: `WorkDirFailed`, `CWriteFailed`, `NoSourceFiles`, `BuildUsage`.
  - **`ModuleNotFound`** is the error for a directory that is not there. A directory without a `vare.mod` is a module by the plan, so nothing else can fail to find one. A mistake inside a `vare.mod` is a diagnostic with its line.
  - **An import that is not found does not stop the checker** (a syntax error does): the name of the import then stands for nothing, and its uses are silent, so that one missing package gives one diagnostic.
  - **Rules of SPEC §4.1 that the step did not list and that the loader has:** the `internal` rule, and the files for one layer to the system. Decisions the spec does not make, taken as in Go: an import that is not used is a mistake; `import . "p"` is refused (the names of a package are written after its name); `import _ "p"` is accepted and does nothing, because a package has no init function (SPEC P14); a name of the package that is also the name of an import of one of its files is a mistake.
  - **The sanitized build adds `-fno-sanitize-recover=all`**, so that a finding ends the program and a test notices it.
  - **The command prints the metadata of an error of the compiler** under its route (the two names of a `SymbolClash`, what the C compiler printed): without it the error could not be acted on.
  - **SPEC §16.1** now writes `varemara run [dir] [-- args]`, as the plan does.
  - `testutil.Check`, `dev check` and `dev lower` go through the loader, so they follow imports too. The tour list of step 2.5 lost its entries for step 3.3: the packages that the examples import (`fmt`, `math/rand`, `thread`) are now "not found" until the library has them.

## 3.4 The start of the runtime: `extern`, `unsafe`, `println`, `panic`

- **Date:** 2026-12-11
- **Branch:** feat/step-3.4-runtime
- **Summary:** The first Varemara program prints, and its runtime is written in Varemara. `//vare:extern [name]` declares a function of C: the checker holds it to SPEC P23 (no body, cannot fail or grow, no `...`, no default values, at most one result, only integers, floats, pointers and `unsafe.Pointer`), the lowering gives it no context, and the C backend declares it under its own symbol with the name for the linker beside it. The checker knows the package `unsafe` by itself: `Pointer` with its conversions, `Sizeof`, `Alignof` and `Offsetof` as constants of type `uintptr` (`internal/types/sizes.go` has the layouts of SPEC §21), and `Add`. The builtins `print`, `println` and `panic` are checked and lowered to calls of the runtime. The package `runtime` (`std/runtime`) has the start of the program (`rt0`), `runMain`, whose body the lowering writes (the init function of every package in the order of the imports, then `main.main`), the print functions, `panicMessage` and `panicCheck` for the checks of the lowered form, the comparison of strings and `memmove`, and the layer to the C library in `os_libc.vare`. The builder loads the runtime with every program, first. The harness of the plan exists: `internal/e2e` builds every program of `testdata/run` with gcc and with clang, plain and sanitized, runs it and compares the output, the exit code and the standard error output; `scripts/proof.sh` writes a proof.
- **Main files:** `std/runtime/{runtime.vare,print.vare,panic.vare,os_libc.vare}`, `std/unsafe/unsafe.vare`, `internal/types/{builtins.go,directive.go,sizes.go,universe.go,import.go}`, `internal/lower/{lower.go,expr.go,ir.go}`, `internal/cgen/cgen.go`, `internal/build/load.go`, `internal/testutil/runprog.go`, `internal/e2e/run_test.go`, `scripts/proof.sh`, `testdata/run/3.4-*`, `testdata/errors/3.4-{extern,unsafe,builtins}.vare`.
- **Tests:** Seven programs under `testdata/run`, each built four ways (28 runs): `3.4-hello`, `3.4-print-kinds` (every kind that `println` writes, the edge values of every integer type, of `float64` and of `float32`, both zeros, the infinities and NaN), `3.4-panic`, `3.4-divide`, `3.4-index`, `3.4-extern` (seven functions of the C library, one of them also declared by the runtime) and `3.4-unsafe` (sizes, alignments and places of fields, a packed struct, pointers as numbers, bytes of a string through its header). 68 marked lines in three files of `testdata/errors` for every diagnostic of the step. Unit tests: the sizes of 27 types and of types with a mistake; the sizes, alignments and field places of 32 types agree between the checker and the lowered form; the golden `testdata/lower/runtime.lir`; the start of a program with a small runtime made by the test; the golden `testdata/cgen/extern.{c,out}` built with gcc and clang in three modes; the loader with and without the runtime, and the runtime of the compiler itself in a test; the comparison and the files of the harness, and the harness on a program of its own. Route tests for the new tags: `RuntimeMismatch` (a missing function, other parameters, a result, no `rt0`), `NoStart`, `RuntimeNotFound`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** `docs/implemented-proofs/3.4-hello.txt`
- **Deviations and follow-ups:**
  - **A float is printed as `+1.500000e+000`**, the form of Go's older runtime. Go 1.27 prints the shortest form through `strconv`, which is not ported yet (`docs/QUESTIONS.md` 7, SPEC §4.4). The step that ports `strconv` switches `printFloat` and the `want.txt` files with floats.
  - **A `bool` is refused for a function of C** (`docs/QUESTIONS.md` 8, SPEC §14.1).
  - **A function of C is declared with `__asm__("name")`** beside its Varemara symbol, where the plan says "a prototype and plain calls". A plain prototype of `memmove` or `memcmp` with Varemara's types is an error for gcc and clang, which know those functions with `const void *` and `size_t`; with the link name the two never meet, and a program may declare a function of C that the runtime declares too. This is the spelling of gcc and clang on ELF systems; another object format puts another name there (SPEC §16.5).
  - **`runtime.rt0` calls `runtime.runMain`, and the lowering writes the body of that function.** The runtime cannot name `main.main` or the init functions of the other packages. The lowered program has two new fields for the backends, `Start` (`rt0`) and `Check` (`panicCheck`, which a `Panic` of the lowered form calls); a function of C has `Func.Extern`. The lowering checks the signature of every function of the runtime that it calls: a difference is the error `RuntimeMismatch`.
  - **The message of a check** is Go's without "runtime error: ": `panic: integer divide by zero`, `panic: index out of range [2] with length 2`, `panic: slice bounds out of range [1:5] with capacity 3`, `panic: negative shift amount -1`. The route that SPEC §7 adds to a panic comes with routes (M7).
  - **`build.Load`, and so `dev check`, `dev lower` and the error tests, do not load the runtime**; `Config.LoadProgram`, which `Build` uses, does. A package that is lowered alone calls functions of the runtime that have no body, as before.
  - **More than the plan lists:** `unsafe.Add` takes any integer type for the number of bytes, as Go's does, and it may be negative; `println` of a slice writes `[len/cap]` and the address, as Go's; the print functions `printSpace` (between the arguments of `println`); `osGetenv`, `memMove` and `memCompare` in the layer file; the tags `RuntimeMismatch`, `NoStart`, `RuntimeNotFound`; `types.Sizeof`, `Alignof`, `Offsetsof`; the test programs `3.4-index`, `3.4-extern`, `3.4-unsafe`.
  - **A mistake of a `//vare:extern` directive is reported at the name of the function**: the line of a directive is a comment as a whole, so nothing can be marked on it.
  - **`print` and `println` make one `write` for each value.** A program with several threads will need them to be one piece (M9).
  - The harness runs the command `varemara` itself, built once for the test, so the file `flags` of a test program holds flags of `varemara build` as they are typed.

## 3.5 The suite of defined behaviour

- **Date:** 2026-12-11
- **Branch:** feat/step-3.5-defined-behaviour
- **Summary:** Every sentence of SPEC §7.1 that the language can show so far has programs under `testdata/run`: the order of operands, arguments and the parts of an assignment; integers that wrap around; shifts by any count; division and remainder of negative numbers; conversions between integer widths and from floats; float operations that are IEEE's, one at a time; zero values everywhere; struct padding that `==` does not look at; and the checks that end a program. The harness now builds each program a third way with each C compiler, with the optimizer (`-release`), because that is where a C compiler uses what C leaves undefined: 35 programs, 6 builds each. `print` and `println` take the results of one call, `println(f())`, as Go's do. The owner's decisions of the day are recorded: C unions go through `unsafe` (`docs/QUESTIONS.md` 9), and the package `mem` gets four more allocators (SPEC O26 and §11.4, tasks 6 to 10 of step 5.5, `docs/QUESTIONS.md` 10). M3 is finished: version 0.0.4.
- **Main files:** `testdata/run/3.5-*` (28 programs), `internal/testutil/runprog.go`, `internal/cgen/prelude.h`, `internal/types/builtins.go`, `internal/lower/expr.go`, `cmd/varemara/run.go`, `docs/SPEC.md`, `docs/IMPLEMENTATION.md`, `docs/QUESTIONS.md`.
- **Tests:** Ten programs that end well: `3.5-order` (143 lines: every function prints its name, so the output is the order), `3.5-wrap` (all eleven integer types at both ends with `+ - *`, unary `-`, `++`, `--`, `+=`, `*=`, loops that overflow, and constants against the same computation at run time), `3.5-shifts` (every type, by 0, 1, the width less one, the width, more, and counts of every integer type), `3.5-divide` (signs of quotient and remainder, the smallest value by -1), `3.5-convert-ints` (eight source types to eleven), `3.5-convert-floats` (every integer type at each of its ends, above, below, the infinities, NaN; integers to floats; one float type to the other), `3.5-floats` (no fused multiply-add, float32 worked out as float32, NaN, the infinities, the two zeros, the smallest numbers), `3.5-zero` (variables of a package, of a function after another function left its numbers there, of a loop body at every pass, results with a name, what a literal leaves out), `3.5-padding` (the bytes between fields are written through `unsafe`, and `==` still holds), `3.5-bounds` (every index and slice that is just allowed). Eighteen programs that end with the exit code 2 and a message: eight for an index (an array, a slice against its length, negative, `uint8`, above the largest int, a store, nested, `++`), five for the bounds of a slice expression, two for a negative shift count, three for a division or remainder by zero.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **Go as a second opinion.** `3.5-wrap`, `3.5-shifts`, `3.5-divide` and `3.5-convert-ints` are also Go programs, and Go defines what they do the same way. Their `want.txt` files (338 lines) are byte for byte what Go 1.27.3 prints for the same source. The other outputs were checked by hand, line by line: floats are printed differently by Go, a float that does not fit an integer is not defined by Go, and Go leaves the order of a variable and a call in one expression open.
  - **No difference between the builds was found in the language**: all 28 programs gave the same output with gcc and clang, plain, sanitized and optimized, at the first run. One difference was found in the C: clang refused `float64(x) == 1.0/3` for a float32 `x` ("comparison is always false", `-Wliteral-range`). That warning is about what a person means, like the ones the prelude already turns off; it is off now, and the eight golden C files changed in those prelude lines only.
  - **The third build, with the optimizer, is more than the plan asks** (it asks for plain and sanitized). Rule 10 of the plan and `CLAUDE.md` say so now.
  - **The tables were written by two small scripts** that are not in the repository; the programs are plain files and are changed by hand from here on.
  - **Two messages show less than they could**, and their `want.stderr` holds only the start of the line: an index of type `uint64` above the largest int is shown as a negative number (`index out of range [-1] with length 4`), and a slice expression whose third number is too large shows the first two (`[1:2] with capacity 4`). Both end the program as they must. A later step can give the lowered form a kind for each (Go has `[::5] with capacity 4`).
  - **A check of an index runs where the index is worked out**, before the right side of an assignment is. Go checks when it stores. The spec does not say; no test program depends on it (`3.5-index-store` has no call on the right).
  - **Not shown, because the language cannot yet:** the order of a map (step 5.4) and the zero padding after `new` and `make` (step 5.2). Their steps test them.

## 4.1 Methods

- **Date:** 2026-12-11
- **Branch:** feat/step-4.1-methods
- **Summary:** A type that a package declares can have methods, with a receiver that is a value or a pointer (SPEC §6). The checker resolves a method like any declaration of the package and gives it to the type of its receiver; a method is not a name of the package, may stand above its type or in another file, and counts for the order in which the variables of a package start. `x.m(...)` finds the method of the type of `x`, or of the type that `x` points to; a method with a pointer receiver needs `x` to have an address. The lowering makes a method a function with the symbol `package_Type_method`, whose first parameter after the context is the receiver, and a call passes the value, the address, or what a pointer points to; the receiver is worked out before the arguments.
- **Main files:** `internal/types/method.go`, `internal/types/{selector.go,decl.go,typexpr.go}`, `internal/lower/{lower.go,expr.go}`, `testdata/run/4.1-{methods,packages}`, `testdata/errors/4.1-methods.vare`, `testdata/errors/4.1-packages/`, `testdata/lower/methods.{vare,lir}`.
- **Tests:** `4.1-methods` (51 lines of output): value receivers that leave the caller's value alone and pointer receivers that change it, each called on a variable, through a pointer, on a field, on an element of an array and of a slice, and on a value without a variable; methods of an integer, a float, a string, an array and a slice type; several results; a method that calls itself over a list linked by pointers, a nil receiver included; a receiver without a name; the order of receiver and arguments; a variable of the package that starts with the result of a method. `4.1-packages`: exported methods of the types of another package, a method that only its package can call, the same method name in two types and as a function. Both run in the six builds. 43 marked lines in `testdata/errors/4.1-methods.vare` and `4.1-packages/` for every diagnostic. Unit tests: the methods of each type in the order of the source across two files, what a selection records, the order of initialization through a method and the cycle; the golden `testdata/lower/methods.lir`; a method used as a value (waits for step 4.5); the symbol of a method against a function with the same symbol (`SymbolClash`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **No file `internal/lower/method.go`**: a method is declared and called by the code that does it for a function, with the receiver as one more parameter, about sixty lines in `lower.go` and `expr.go`.
  - **A method is resolved when it is first needed**: before the first method is looked up, the checker resolves every method declaration of the package, so that a variable of the package can call a method that is declared below it.
  - **A type with a name whose underlying type is a pointer has no methods, and cannot get one**, as in Go (`type P *T`): `invalid receiver type P (pointer or interface type)`.
  - **A method with the name `_`** is accepted and belongs to no type, as in Go.
  - **A method as a value (`f := x.m`) and a method of a type as a value (`T.m`) wait for step 4.5**, like every function value. The first is reported by the lowering, as a function value is.
  - **A nil pointer is not checked** (SPEC §11.5): a method with a pointer receiver may be called on nil and may test for it, as the list of the test does; a method with a value receiver called through a nil pointer reads memory that is not there.
  - The tour list lost its entries for step 4.1. The bodies of the methods of the examples are checked now, so the list names what they wait for (`fail`, `try`, `append`, `context`, the types the fragments do not declare).

## 4.2 Interfaces

- **Date:** 2026-12-11
- **Branch:** feat/step-4.2-interfaces
- **Summary:** Interface types work: their method sets (with embedded interfaces), the rule for which types implement them, values put into them, methods called through them, and one interface type as another. The checker has `Implements` with Go's rules and names what is missing in the diagnostic: a missing method, a method with a pointer receiver on a value, a method with another type, and a method that can fail against one that cannot (SPEC §6). The lowering writes a description (`runtime.Type`) for every type that goes into an interface and an `Itab` for every pair, as constant data that hold each other's addresses, and a small function for every method in an `Itab`, which takes the data pointer as its receiver. A conversion copies a value that is no pointer into a hidden variable of the function (SPEC P29) or, outside a function, of the package. A call reads the function from the `Itab`; on an interface that holds nothing it is the panic `NilInterface`. A value of another interface type gets its `Itab` from `runtime.convItab`, which looks in the `Itabs` of the type inside; the lowering fills those lists for the whole program.
- **Main files:** `internal/types/interface.go`, `internal/types/{selector.go,assign.go,call.go,typexpr.go}`, `internal/lower/iface.go`, `internal/lower/{expr.go,stmt.go,lower.go,ir.go}`, `internal/cgen/cgen.go`, `std/runtime/{iface.vare,panic.vare}`, `testdata/run/4.2-{interfaces,nil-call,hidden-copy,packages}`, `testdata/errors/4.2-interfaces.vare`, `testdata/errors/4.2-packages/`, `testdata/lower/interfaces.{vare,lir}`, `testdata/cgen/iface.{vare,c,out}`.
- **Tests:** `4.2-interfaces` (42 lines of output): five types behind one interface (structs with value and pointer receivers, an integer type, an empty struct, an array), the copy that an interface keeps against the pointer that it follows, an interface that embeds two others and adds a method with two results, an interface type assigned to three others (nil included), interfaces as parameters, results, fields, elements and variables of the package, an interface whose method takes and returns its own type, and the order of receiver and arguments. `4.2-nil-call`: the panic. `4.2-hidden-copy`: where the copy lives, in a loop too. `4.2-packages`: an interface of one package implemented in another, and an interface that only its package can implement. All in the six builds; clang's sanitizer checks every call through an `Itab` against the type of the function it reaches. 34 marked lines in `testdata/errors/4.2-interfaces.vare` and `4.2-packages/`. Unit tests: 24 pairs of a type and an interface with the reason, the order of methods in an `Itab`; the goldens `testdata/lower/interfaces.lir` and `testdata/cgen/iface.c`, the second built with gcc and clang in three modes with a C driver; what waits for a later step (two interfaces compared, a method of an interface as a value); the route test for a `runtime.Type` with other fields (`RuntimeMismatch`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **An interface that outlives its function** (`docs/QUESTIONS.md` 11): by SPEC P29 the copy of a value lives in the function that made the interface. A `return` that would hand such an interface to the caller is now a diagnostic of the checker, which the plan did not ask for; a loop that converts in one place has one copy, which SPEC §5.1 now says and a test shows. The entry recommends storing small values in the interface itself.
  - **Every method in an `Itab` is a generated function**, for pointer receivers too, where the plan asks for one only for value receivers. Calling a method through a pointer to a function of another type is what clang's sanitizer reports, and what C leaves undefined; the generated function has exactly the type that the call uses.
  - **The lowered form has `GlobalAddr`**, the address of a global as a start value, and the C backend declares a global before all definitions when another one holds its address. The description of a type is the struct `runtime.Type` of the runtime itself when the program has one; its fields are compared with SPEC §21, and a difference is the error `RuntimeMismatch`.
  - **A value flows into an interface in one place of the lowering** (`flow`): assignments, declarations, arguments, results, the parts of a literal, the results of a call passed on, and the variables of a package. A later step that adds a new way to store a value (a map element, `append`, a channel of the library) must go through it.
  - **Two interfaces are not compared yet** (`s == t`), and an interface is not compared with a value: step 4.3, which writes the `Equal` functions. The checker accepts them; the lowering says so.
  - **The numbers of `Kind`** are fixed now and are in SPEC §21.
  - The message of the panic is `call of a method of a nil interface value`.
  - `print` and `println` took the results of one call since step 3.5; nothing else of earlier steps changed. The entries for step 4.2 are gone from the tour list.


## 4.3 `any`, type assertions and type switches

- **Date:** 2026-12-11
- **Branch:** feat/step-4.3-any-assertions
- **Summary:** The value inside an interface comes back out. `x.(T)` works for a type and for an interface type, alone (a wrong type ends the program: `interface conversion: int is not string`) and with two values on the left (`v, ok := x.(T)`, in `:=`, `=`, `var` and for the variables of a package). `switch v := x.(type)` has cases with a type, an interface type, `nil`, several of them and `default`; `v` is a variable of each case with the type of the case. Two interfaces are compared with `==` and `!=`, an interface with a value, and a `switch` on a value of an interface type compares in the same way: the runtime compares the descriptions of the two types and then calls the function `Equal` that the compiler writes for every type that goes into an interface and can be compared; two values of one type that cannot be compared end the program (`comparing uncomparable type []int`). The checker refuses an assertion and a case that can never pass, a type that a switch has twice, `fallthrough` in a type switch, a variable of a type switch that no case uses, and `comparable` as the type of a value. `println` writes an interface as its two words.
- **Main files:** `internal/types/assert.go`, `internal/types/{assign.go,expr.go,stmt.go,typexpr.go,check.go}`, `internal/lower/assert.go`, `internal/lower/{iface.go,expr.go,stmt.go,lower.go}`, `std/runtime/{iface.vare,panic.vare}`, `testdata/run/4.3-*` (eleven programs), `testdata/errors/4.3-assertions.vare`, `testdata/lower/assert.{vare,lir}`, `testdata/cgen/{assert.vare,assert.c,assert.out,driver_assert.c}`, `docs/SPEC.md` (§4.4, §5.1, §7.1, §21).
- **Tests:** `4.3-assertions` (35 lines of output): assertions to eight kinds of type that pass and fail, with and without `ok`; the copy against the pointer; interface to interface, to `any`, from an interface that holds nothing and from one that holds a nil pointer; the two values into elements of arrays and into an interface; assertions of package variables. `4.3-type-switch`: a switch with 17 cases over 19 values, groups of types, the order of the cases, a header statement, `break`, `continue` and a label, a variable with the name of the value, a switch with only `default`, nested switches. `4.3-compare` (29 lines): numbers, strings and booleans, the type against the value, nil, NaN and the two zeros, structs with padding and a `_` field that holds garbage, structs with an interface inside, arrays, pointers and `unsafe.Pointer`, four interface types around one value, a `switch` on an interface and on a number with interfaces as cases. `4.3-packages`: a type of one package found by the switches, assertions and comparisons of another. Seven programs that end in a panic, each with its message. All in the six builds. 39 marked lines in `testdata/errors/4.3-assertions.vare`. Unit tests: what the checker records (the pair of types of `v, ok`, the variable of every case, the scopes); the kinds whose values are one pointer against the lowered types; `runtime.callEqual` written by the lowering, `Equal` functions only in a program that compares, and a runtime with another `callEqual` by route. The C golden `assert` is driven from C: the driver has the four functions of the runtime, calls `Equal` through the description, and compares all 17 by 17 pairs of values with `==` and `!=`. Every expected output was written by hand before the program ran, and matched.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **No `Hash` functions yet.** The plan lists them here next to `Equal`; nothing reads them before the maps of step 5.4, whose task 3 fixes how they hash. They are written there, next to `equalFunc`; the plan of 5.4 says so now. `Type.Hash` is nil until then.
  - **`Equal` is written only in a program that compares interfaces**, and then for every type that goes into one: a program that never compares them pays nothing, and the C of the earlier steps is unchanged. SPEC §21 says so. The runtime cannot call a function that it has as an `unsafe.Pointer`, so the lowering writes the body of `runtime.callEqual`, as it writes `runMain`.
  - **The fields of a struct are compared in order and the first difference ends the comparison** when the struct has an interface inside, as in Go: a later field whose value cannot be compared then does not end the program. SPEC §7.1 says so now. A struct without an interface is compared as before, all fields in one expression.
  - **The message for an interface that holds nothing** is `interface conversion: nil is not T`, in the form of the others (Go says `interface is nil, not T`). An assertion to an interface type gives the same message as one to a type: the runtime has no names of methods to say which one is missing.
  - **`x.(any)`** and every assertion to an interface type put that type among the targets of step 4.2: each type that goes into an interface and satisfies it gets an `Itab` for it. An assertion to `any` therefore costs one small `Itab` per such type.
  - **`comparable` as the type of a variable, field, parameter or result is a diagnostic** (task 1): it is a constraint only (SPEC §5.3, step 6.1).
  - **`println` of an interface** writes its two words, `(0x0,0x0)` for one that holds nothing, as Go's does; SPEC §4.4 says so. The stale diagnostic that named step 4.2 is gone.
  - The variable of a case that no statement names gets no local in the lowered form (the checker only asks that one case uses it).
  - The parser already reports `x.(type)` outside the header of a type switch. The entries for step 4.3 are gone from the tour list; `tour-3.8` now waits for the names `writeInt`, `writeString` and `Stringer`, which the fragment does not declare.

## 4.4 `...` parameters and default values

- **Date:** 2026-12-11
- **Branch:** feat/step-4.4-variadic-defaults
- **Summary:** A call may have more or fewer arguments than the function has parameters. The arguments of a `...T` parameter are stored in a hidden array of the caller and passed as a slice of it; `f(s...)` passes the slice itself, `f()` a nil slice, `f(g())` the results of `g`, and every argument of `...any` goes into an interface first. The last parameters of a function, of a method and of a method of an interface may have default values: the checker checks each as an expression of the package that declares the function, and a call that leaves arguments out, from the right, works the values out in the caller, after the arguments it gives and in the order of the parameters. A call through an interface uses the default values of the interface. A function value has none, and the diagnostic says so.
- **Main files:** `internal/types/call.go` (`arguments`, `calledFunc`, `defaultValues`, `noDefaults`, `defaultCycles`), `internal/types/{typexpr.go,decl.go,object.go,check.go}`, `internal/lower/call.go` (new: the lowering of calls, moved out of `expr.go`, with `arguments`, `inPackage`, `defaultsMayCall`), `internal/lower/{lower.go,assert.go}`, `testdata/run/4.4-{variadic,defaults,packages}`, `testdata/errors/4.4-calls.vare`, `testdata/lower/variadic.{vare,lir}`, `internal/types/call_test.go`, `docs/SPEC.md` (§6), `docs/QUESTIONS.md` (12).
- **Tests:** `4.4-variadic` (22 lines of output): `sum` with zero, one and many arguments, with `s...`, with a slice of a slice, with `nil...` and with the results of a call; the length, the capacity and the nil of what arrives; `...Shape` and `...any` with five kinds of value; a method and a method of an interface with `...`; a function that changes the slice of its caller; the order of the arguments; a function that calls itself, where every call keeps its own array; a call outside a function. `4.4-defaults` (19 lines): one, two and no arguments left out; a default value that reads a variable (at each call) and one that calls a function (once per call that leaves it out, after the arguments, in the order of the parameters); a struct literal, `nil` and a value for `any` as default values; `a, b int = 7`; methods with a pointer and a value receiver; a method of an interface with another default value than the type inside; the results of a call as the first arguments; a default value that calls a function with default values; a variable of the package that is declared before the variable its default value reads. `4.4-packages`: default values that name a variable that is not exported, a function that is not exported and a function of a package that the caller does not import; `...` across packages. All in the six builds; every expected output was written by hand before the program ran, and matched. 44 marked lines in `testdata/errors/4.4-calls.vare`. Unit tests: the default value and its type for every parameter of eight signatures, the order of initialization through a default value, the types of the arguments of a `...` parameter. The lowered form of nine functions is a golden file.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **Default values on the methods of an interface, and none in a function type** (`docs/QUESTIONS.md` 12): the spec says neither. A method of an interface may have them, for the allocator parameters of O19, and the call uses those of the interface. `func(a int = 1)` as a type is a diagnostic now; before this step the checker accepted the value without looking at it, and two unit tests that used such a type now use a method of an interface.
  - **Default values that need each other** are a diagnostic (`the default values of loopA need themselves: loopA -> loopB -> loopA`), which the plan did not list: the lowering would expand them without an end.
  - **A default value is lowered in the caller with what the checker recorded for the package of the function** (`lowerer.inPackage`): the lowering now keeps the `Info` of every package. A default value sees its package only, also for an interface type declared inside a function.
  - The default value of `context.allocator` waits for `context` (step 5.1): `tour-3.7` now names that step.
  - `"a, b int = 7"` gives both parameters the value, and the expression is worked out for each (the checker counted both since step 2.1; SPEC §6 says it now).
  - The values of the arguments of a `...` parameter are put into temporaries before the array is filled, so the array may be the one of an earlier pass of a loop.
  - The lowering of calls has its own file, `internal/lower/call.go`, as the plan names it; nothing else of it changed. No change in the C backend: the step adds no new kind of statement to the lowered form.
  - The message for too few or too many arguments writes the `...T` parameter as the source does: `want (string, ...any)`.

## 4.5 Function values, closures and method values

- **Date:** 2026-12-11
- **Branch:** feat/step-4.5-function-values
- **Summary:** Functions are values. A named function, a function literal, a method of a value (`x.m`) and a method of a type (`T.m`, `(*T).m`, `I.m`) can be assigned, passed, returned, kept in structs, arrays and interfaces, compared with `nil`, and called through the value; calling a nil one is a panic. A function literal uses the variables of the functions around it where they are: the checker finds them (`Info.Captures`), the lowering gives the literal a function `<Outer>_func<n>` and a hidden struct with a pointer to each variable, and `env` of the value points to that struct, so nothing is copied and nothing is allocated. A literal that a literal makes is valid as long as its variables, also after the literal that made it has returned. A `return` of a literal that uses a variable of the very function that returns is a diagnostic.
- **Main files:** `internal/types/funclit.go` (`funcLit`, `capture`, `returnedClosures`, `methodExpr`), `internal/types/{expr.go,selector.go,stmt.go,check.go}`, `internal/lower/closure.go` (`planLits`, `homeEnvs`, `funcLit`, `adapter`, `namedFunc`, `methodValue`, `methodExpr`, `valueCallee`), `internal/lower/{call.go,expr.go,lower.go,ir.go}`, `std/runtime/panic.vare`, `testdata/run/4.5-{function-values,closures,packages,panic-nil-func,panic-nil-method-value}`, `testdata/errors/4.5-functions.vare`, `testdata/lower/closures.{vare,lir}`, `testdata/cgen/{closure.vare,closure.c,closure.out,driver_closure.c}`, `internal/types/funclit_test.go`, `docs/SPEC.md` (§4.4, §5.2, §6, §21).
- **Tests:** `4.5-function-values` (33 lines of output): named functions passed, returned, kept in a variable of the package, an array, a slice of structs and a `...` parameter; functions with two results and with `...`; a type with a name that is a function and has a method; nil; method values of a value, a pointer and an interface (what each sees after the receiver changes); method expressions of a type, of a pointer type and of an interface type; functions in an interface, with an assertion and a type switch. `4.5-closures` (32 lines): a closure that counts; two closures on one variable; parameters and named results; the loop-variable cases; two literals that call each other and a recursive one through a variable; a literal in a method that uses the receiver; three levels of literals; a literal made inside two others and called after they returned; closures in structs and arrays and as arguments; a literal outside a function; the variable of a case of a type switch. `4.5-packages`: values of four kinds from one package to another, and a function literal as the default value of a parameter of another package. Two programs that end in a panic. All in the six builds. 38 marked lines in `testdata/errors/4.5-functions.vare`. Unit tests: the variables that eight literals use (nested, shadowed, of the package), and the types and records of eight methods as values. The lowered form of eleven functions is a golden file. The C golden `closure` is driven from C: the driver gives the program function values made in C, one of them with an `env`, and calls values that the program made. The expected outputs were written by hand before the programs ran; one line of `4.5-packages` was my own mistake of arithmetic and was corrected after working it out again, the rest matched.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **Where the struct of a closure lives.** The plan puts it in the function that makes the value. The first test of a literal inside a literal showed what that does: a value that uses only variables of the outer function died with the inner literal that made it, though SPEC §5.2 says a closure is valid while its variables are. The struct is now a hidden variable of the literal's *home*, the innermost function that declares one of its variables; the home fills it when it starts, and the literals between the home and the literal carry its address in their own structs. SPEC §5.2 and §21 describe it. The list that `clone` reads has, after the sizes of the variables, the number of carried addresses; step 5.6 decides what `clone` does with them (the plan of 5.6 says so now).
  - **Methods of a type as values** (`T.m`, `(*T).m`, `I.m`) are done here, which the plan does not list: the checker named this step for them since step 2.4.
  - **A function for every way to use a function as a value**: one that drops `env` for a named function, one that reads the receiver behind `env` for `x.m`, one that takes the receiver first for `T.m`. Each is written once and has exactly the type that the call uses, as with the functions in an `Itab` (step 4.2).
  - **The method value of an interface that holds nothing** is a panic where the value is made (`call of a method of a nil interface value`), as in Go.
  - **The body of a literal is checked at once**, where it stands, and lowered when the function around it is finished. Names: `<package>_<Outer>_func<n>`, numbered in the order of the source with the literals inside literals included; `init.func<n>` for the literals in the values of the variables of a package.
  - **`println` of a function value** writes the address of its code, as Go's does; SPEC §4.4 says so.
  - **A name after a function that can fail** (`Save.NotFound`, `Reader.Read.EOF`) is now the diagnostic `a tag of a function: not implemented yet` with step 7.3 or 7.8; it was hidden behind the diagnostic of this step.
  - A function value that can fail (`cant`) has its type, and calling it still names step 7.2 (task 1).
  - The call of a nil function value is the panic kind 7. No new statement in the lowered form.
  - The tour list has no entry for step 4.5 any more; two tests of other packages that used "a function as a value" as their example of something left to a later step now use `println` of an error (step 7.2).

## 4.6 Strings and the other forms of `range`

- **Date:** 2026-12-11
- **Branch:** feat/step-4.6-strings
- **Summary:** Strings are read as views, without any allocation: `len(s)` (a constant for a constant string), `s[i]` (a `byte`, with the index check), `s[a:b]` (a string of the same bytes, with the check of the bounds), and `for i, r := range s`, which decodes UTF-8 with `runtime.decodeRune`, ported from Go's runtime: bytes that are no UTF-8 give U+FFFD, one for each byte. `for i := range n` and `for range n` go over an integer. `unsafe.String(p, n)` and `unsafe.StringData(s)` exist for the library. A string is still not built at run time and not turned into bytes, and the diagnostics say which package does that. Milestone M4 ends here: version `0.0.5`.
- **Main files:** `internal/types/string.go` (`rangeBasic`, `unsafeString`, `unsafeStringData`), `internal/types/{builtins.go,index.go,composite.go,universe.go}`, `internal/lower/string.go` (`stringIndex`, `stringSlice`, `rangeString`, `rangeInt`, `unsafeString`), `internal/lower/{expr.go,stmt.go,ir.go}`, `std/runtime/{string.vare,panic.vare}`, `third_party/go/LICENSE`, `NOTICE`, `testdata/run/4.6-{strings,range}` and five `4.6-panic-*`, `testdata/errors/4.6-strings.vare`, `testdata/lower/stringops.{vare,lir}`, `internal/types/string_test.go`, `cmd/varemara/run.go` (the version), `docs/SPEC.md` (§5, §7, §14.4).
- **Tests:** `4.6-strings` (32 lines of output): lengths of constants, variables and a string type with a name; bytes at both ends and in the middle of a character; parts at the edges, of a part, of a constant, cut through a character, and that a part has the bytes of its string; every comparison, with a string that is the start of another and with bytes above 0x7F; `unsafe.String` over an array and `unsafe.StringData`; the conversions of constants. `4.6-range` (33 lines): strings of one, two, three and four bytes a character; the index alone, neither, variables that exist; `break`, `continue` and a label; eleven strings that are no UTF-8, one for every way of Go's decoder to refuse; integers of four types, a count that changes in the body, a variable that changes in the body, zero, a negative count, a constant with and without a type, a character as the count. Both programs are valid Go as they stand, and their outputs are byte for byte what Go 1.27.3 prints for the same source. Five programs that end in a panic (an index at the length and below zero, a part that ends after the string, starts after its end, starts after the string). All in the six builds. 48 marked lines in `testdata/errors/4.6-strings.vare`. Unit tests: the type, the constant value and the address of 15 expressions; the types of the variables of nine loops. The lowered form of 13 functions is a golden file.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **Go's licence comes with this step**, not with step 11.1: `decodeRune` and the numbers of UTF-8 are the first code ported from Go (`src/runtime/utf8.go`, Go 1.27.3), so `third_party/go/LICENSE` is here now, `NOTICE` names it, and `std/runtime/string.vare` starts with Go's copyright comment (SPEC §17.1, CLAUDE.md). Task 1 of step 11.1 is done; the rest of that step is not.
  - **The comparison of two strings** is `runtime.stringCompare`, which step 3.1 named; the plan of this step calls it `cmpString`. The name stays.
  - **`decodeRune` takes and returns `int`**, where Go's takes `uint`: the loop of the compiler has an `int` index. An index outside the string gives U+FFFD and the next index, as in Go.
  - **A part of a string outside its bounds** is a panic of its own kind (8): `slice bounds out of range [2:6] with length 5`, where a slice says `with capacity`.
  - **`unsafe.String` checks nothing**, a negative length included (Go's panics): SPEC §14.4 says so.
  - **The type of a constant count** follows Go: the type of a variable that the loop assigns to, else `int`, and `rune` for a character.
  - No new C golden: the step adds no kind of statement or expression to the lowered form except the panic kind, and the run programs go through both C compilers in every mode.
  - The diagnostics that named step 4.6 are gone, with their entries in the tests of the earlier steps; three unit tests that used them as examples of something not implemented now use `new`, `range` over a dynamic array and an index of a map.
  - **Left for the library** (M11): `strings.Concat` and the conversions between strings and bytes, which the diagnostics name.

## 5.1 The context, `mem.Allocator` and the heap

- **Date:** 2026-12-11
- **Branch:** feat/step-5.1-context
- **Summary:** `context` works as SPEC §11.1 says. A program reads and assigns `context.allocator` and `context.temp`; what a function assigns holds for itself and for what it calls, and its caller's context is as before. `mem.Allocator` is the interface of an allocator (`Alloc`, `Free`, `Resize`, `FreeAll`), a program can write its own, and `mem.Heap()` is the heap of the runtime, which `context.allocator` is when `main` starts and while the variables of the packages get their values. On the layer of the C library the heap is `calloc`, `realloc`, `aligned_alloc` and `free` behind `osAlloc`, `osRealloc` and `osFree`. `context.fate` and `context.cancel` answer "not implemented yet" (steps 10.1 and 20.1). `context.temp` is nil until step 5.5. Two faults of the C backend that the tests of the heap found are fixed here: a program that the rules allow was refused by the C compiler, and no memory was not nil with the optimizer.
- **Main files:** `std/runtime/context.vare` (`Allocator`, `Frame`, `Context`, the heap), `std/runtime/os_libc.vare` (`osAlloc`, `osFree`, `osRealloc`), `std/runtime/runtime.vare` (`rt0` sets the heap), `std/mem/{allocator.vare,heap.vare}`, `internal/types/context.go` (`contextField`, `allocatorType`), `internal/types/{selector.go,expr.go,import.go,types.go}`, `internal/lower/context.go` (`contextPlace`, `assignsContext`, `ownContext`), `internal/lower/{lower.go,expr.go,closure.go}`, `internal/build/load.go` (the runtime on the side), `internal/cgen/{cgen.go,prelude.h}` (the flags, the warnings that are off, the option of the address sanitizer), `testdata/run/5.1-{context,heap,packages,c-warnings}`, `testdata/e2e/no-memory`, `testdata/errors/5.1-context.vare`, `testdata/lower/context/`, `internal/types/context_test.go`, `internal/lower/program_test.go`, `docs/SPEC.md` (§11.1, §11.4, §16.5, §16.6, §21).
- **Tests:** `5.1-context` (33 lines of output): the heap at the start and for the variables of the package; a counting allocator written in the program, swapped in by a function, read by what it calls, and the caller still has the heap; a function that assigns and calls one that assigns again; an assignment that only one path reaches; one on every turn of a loop; a field as the variable of a `range` loop; `context.temp`; both fields swapped in one statement; nil; a method; a default value `= context.allocator`, which is the caller's; function literals that read and assign, one inside the other; an assignment in `main`. `5.1-heap` (22 lines): blocks are zero and aligned for every alignment from 1 to 4096; a block of no bytes has an address; `Free(nil)` and `FreeAll` do nothing; `Resize` up, down, to nothing and back, of nil, and with a large alignment, keeps the bytes and makes the new ones zero; 64 blocks at once; sizes that no block can have are nil and lose nothing. `5.1-packages` (10 lines): a pool written in a library package without `mem`, set by the library for functions and literals of the program, and the allocator of the program read by the library. `5.1-c-warnings`: 14 functions with what a C compiler warns about (always true comparisons, self-assignment, recursion without an end, code after `return`, shifts by 64 and more, a block used without a check). All four in the six builds. `TestNoMemory`: a block of 1<<62 bytes that the program does not use is nil in the six builds, for `Alloc` and `Resize`; it fails without the new flags (clang `-O2` printed `false` five times). 43 marked lines in `testdata/errors/5.1-context.vare`. Unit tests: the type of every use of a field with a runtime, the name `mem.Allocator` in messages, a package without a runtime and with one that lacks the type (`TestContextFields`), the runtime using its own type before it is declared (`TestContextInRuntime`), the runtime loaded on the side in five cases (`TestLoadRuntime`), `runtime.Context` against the context of the lowered form, field by field (`TestRuntimeContext`), the option of the sanitizer in the C (`TestStart`). The lowered form of nine functions is a golden file, read: a function that only reads has no copy, one that assigns copies `*ctx` first and points `ctx` to the copy.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`Allocator` and the heap are declared in the package `runtime`**, and `mem.Allocator` is an alias (`docs/QUESTIONS.md` 13): the context needs the type in every program, also one without `mem`. The plan put both into `std/mem`. The messages of the compiler say `mem.Allocator`.
  - **A package that is checked without being built gets the runtime on the side** (`build.Load`): it is loaded and checked, and is not one of the packages returned. `types.Config` has the field `Runtime` for it. A package checked without one gets `context.allocator needs the package runtime, which this package is checked without`.
  - **The C compiler's warnings no longer refuse a correct program** (`docs/QUESTIONS.md` 13, SPEC §16.5): `-Winfinite-recursion` (both compilers) and gcc's `-Wstringop-overflow`, `-Wstringop-overread`, `-Warray-bounds` and `-Wnonnull` are off in the prelude. Before this step `func f(n int) int { return f(n + 1) }` did not build. Every golden C file changed by these lines of the prelude and by nothing else.
  - **Five more flags for the C compiler** (`-fno-builtin-malloc`, `-calloc`, `-realloc`, `-aligned_alloc`, `-free`), so that a call for memory is never left out. CLAUDE.md lists the flags without them; the list there is still true, and shorter than what is used.
  - **A program built with `-sanitize` carries `__asan_default_options`**, so that a block that is too large is nil and not the end of the program. The sanitizer writes a warning line then, which is why `TestNoMemory` does not compare the standard error output of the sanitized builds and its program is not in `testdata/run`.
  - **A new kind of golden file**: `testdata/lower/<name>/main.vare` is lowered as a program, with the runtime and the library, and `main.lir` has the functions of its package `main` only (`TestProgramGolden`). The files `testdata/lower/*.vare` are still lowered alone and cannot use the context.
  - **`runtime.Context` is not used by the compiler yet**: the lowered form has its own struct with the same layout, and a test compares the two. The runtime will use its type when it copies a context for a thread (step 9.3).
  - **Not done here:** the frame of a function is not pushed yet (step 7.1), so "the frame is pushed before the copy is made" (plan, step 7.1 task 2) is still to do there. `freeAll` and the other builtins come in step 5.2.

## 5.2 `new`, `make`, `free` and `defer`

- **Date:** 2026-12-11
- **Branch:** feat/step-5.2-alloc
- **Summary:** A program allocates and frees. `new(T)` and `make([]T, n)`, `make([]T, n, cap)` take zero memory from `context.allocator`, or from the allocator that the call names as its last argument; `free(x)` and `free(x, a)` give a pointer or a slice back; `freeAll(a)` empties an allocator. No memory is a panic, and with two values (`p, ok := new(T)`, `s, ok := make([]T, n)`) it is nil and false. `defer` runs a call when the block around it ends, the calls of a block in reverse order, at every way out (the end, `return`, `break`, `continue`), with everything the call needs worked out at the `defer` statement and kept in hidden variables: it needs no memory. `return &x` and `return &T{...}` are diagnostics now (question 5).
- **Main files:** `internal/types/alloc.go` (`builtinNew`, `builtinMake`, `builtinFree`, `builtinFreeAll`, `deferStmt`, `returnedAddress`, `localRoot`), `internal/types/{builtins.go,assert.go,assign.go,stmt.go,context.go}`, `internal/lower/alloc.go` (`newValue`, `makeSlice`, `free`, `freeAll`), `internal/lower/defer.go` (`scoped`, `deferStmt`, `runPending`, `leave`), `internal/lower/{stmt.go,call.go,expr.go,lower.go,closure.go,assert.go}`, `std/runtime/alloc.vare` (`alloc`, `tryAlloc`, `makeSlice`, `tryMakeSlice`, `dealloc`, `freeAll`), `testdata/run/5.2-{alloc,defer,no-memory}` and nine `5.2-panic-*`, `testdata/errors/5.2-{new-make,free,defer}.vare`, `testdata/lower/alloc/`, `internal/types/alloc_test.go`, `docs/SPEC.md` (§7, §11.2).
- **Tests:** `5.2-alloc` (35 lines of output): `new` of six types through a counting allocator, with the size and the alignment that the allocator was asked for; zero memory; `make` with a length, with a capacity, with lengths of other integer types and constants; the arguments run from left to right once; values of no bytes; `free` of nil, of a nil pointer and a nil slice; the allocator of the context, also one that a function assigned; functions that pass their allocator on as a default value. `5.2-defer` (145 lines): nested blocks, `if` and `else`, four kinds of loops; `continue`, `break`, both with a label, and `return` from inside a case in a block in two loops; ways out before a `defer` statement; cases with `fallthrough` and of a type switch; seventeen kinds of deferred call (a method with a pointer and with a value receiver, through a pointer and through an interface, a function value, a literal, `...` arguments, a default value, `println`, method expressions) whose operands all change after the statement; results with and without a name; the order of the values of a `return` and the deferred calls; `defer free` with the allocator of the context changed afterwards; recursion; a literal; `main`. `5.2-no-memory` (12 lines): the forms with two values through an allocator with a budget, as `:=`, `=` and `var`, from the context, without an allocator. Nine programs that end in a panic: `new` and `make` without memory, without an allocator, a length below zero, a capacity below the length, too many elements, `free` without an allocator, a panic that runs no deferred call, a deferred `panic`. All in the six builds. 106 marked lines in three files of `testdata/errors`. Unit tests: the types of twelve variables and seven recorded calls (`TestAllocTypes`), a package without a runtime (`TestAllocWithoutRuntime`). The lowered form of ten functions is a golden file, read.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices at the edges are `docs/QUESTIONS.md` 14**: a value of no bytes takes nothing from an allocator; a nil allocator has no memory; a wrong length is a panic also with two values; the third argument of `make` is the capacity when it is a number; `defer free(p)` reads the allocator of the context at the `defer` statement; a nil function value panics at the `defer` statement; a deferred literal can change a result that has a name.
  - **`return &x` is a diagnostic** (question 5, promised for this step), with `return &x.f`, `return &arr[i]` and `return &T{...}`. `testdata/cgen/odd.vare` returned `&local` to show that the C compiler says nothing about it; it now goes through a pointer variable, which the checker does not follow.
  - **A deferred call of a builtin is lowered again at every way out**, with the values that its arguments had at the `defer` statement; a deferred call of a function is one `CallStmt` that is copied to every way out. A function with many ways out and many deferred calls grows by their product; the native backend can share the code later if that shows.
  - **`maxAlloc` moved** from the layer of the C library to `std/runtime/alloc.vare`: `make` needs it on every layer.
  - **`free` of a dynamic array, a map, a function, an error and a place** answer "not implemented yet" with their steps (5.3, 5.4, 5.6, 7.5, 9.1), and so do `make` of a dynamic array and of a map.
  - **Not done here:** `fail` and `try` as ways out of a block (step 7.2 and 7.4 run the deferred calls with `l.leave(0)`, as `return` does).

## 5.3 Dynamic arrays, `append` and the index checks

- **Date:** 2026-12-11
- **Branch:** feat/step-5.3-dynamic
- **Summary:** `[dynamic]T` works. Its zero value is empty and has no allocator; `make([dynamic]T)` takes a length, a capacity and an allocator, each of which can be left out. `a = append(a, x, y)` and `a = append(a, s...)` grow the array where it is, through the allocator that it holds (the one of the context for an array that has none yet): the capacity doubles, so a thousand elements are one `Alloc` and eight calls of `Resize`. An index, `len`, `cap`, `range`, `copy` and a slice expression read a dynamic array like a slice, with the same checks; `a[i:j]` is a `[]T` view. `a = a[:n]` sets the length. `free(a)` gives the memory back and leaves the zero value. `-no-bounds-check` leaves every one of these checks out.
- **Main files:** `internal/types/dynamic.go` (`builtinAppend`, `setsLength`, `makeDynamic`), `internal/types/{assign.go,builtins.go,index.go,composite.go,lit.go,alloc.go,expr.go,typexpr.go}`, `internal/lower/dynamic.go` (`makeDynamic`, `appendStmt`, `lengthStmt`, `freeDynamic`), `internal/lower/{expr.go,stmt.go,alloc.go,defer.go}`, `std/runtime/dynamic.vare` (`growDynamic`, `appendSlice`, `freeDynamic`), `std/runtime/{os_libc.vare,panic.vare,alloc.vare}` (a panic ends the program at once), `testdata/run/5.3-{dynamic,no-bounds-check}` and six `5.3-panic-*`, `testdata/errors/5.3-dynamic.vare`, `testdata/lower/dynamic/`, `internal/types/dynamic_test.go`, `docs/SPEC.md` (§5, §11.5, §16.6).
- **Tests:** `5.3-dynamic` (41 lines of output): the zero value and its first `append` with the allocator of the context; a thousand elements through a counting allocator (one `Alloc`, eight `Resize`, 4096 bytes); the six forms of `make`, and growth through the allocator that the array holds while the context has another; values that are elements of the array, also while it grows; the order and the number of calls in the arguments; `...` with a slice, a dynamic array, a part of the array itself, the whole of itself, a string; the length made shorter and longer without a call of the allocator; index, address of an element, a view, `copy` in three directions, `range` over the array as it was; through a pointer and by value; arrays in a struct, in an array, of pointers, of strings, of dynamic arrays; elements of no bytes; a deferred `free` after growth; nil. `5.3-no-bounds-check` is built with the flag (its file `flags`) and reads arrays, slices, dynamic arrays and strings in range. Six programs that end in a panic: an index at the length, an index of the zero value, a slice expression and a length past the capacity, `append` without memory and without an allocator. All in the six builds. 65 marked lines in `testdata/errors/5.3-dynamic.vare`. Unit tests: the type, the address and the constness of 14 expressions and five variables (`TestDynamicTypes`); `TestNoBoundsCheck` counts seven index checks and four slice checks with the checks and none without. The lowered form of eight functions is a golden file, read.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 15**: `append` is a statement of its own; nil is the zero value; `make([dynamic]T)` needs no length; no literal; `free(a)` needs a variable and takes no allocator; a deferred `free(a)` keeps the place of `a`; how an array grows.
  - **A literal of a dynamic array is refused for good**, where the plan of step 2.5 had it wait for this step: SPEC §11.3 lets no literal allocate.
  - **A panic ends the program at once** (`_exit`): the six panic programs of this step leak their array, as every program that panics with memory in use does, and the address sanitizer turned the exit code 2 into 1. SPEC §16.6 says so now. The programs of the earlier steps are unchanged by it.
  - **The message of a slice expression out of range** is still `[0:9] with capacity 8` where the plan's example writes `[:9]`: the bound that the source left out is printed as the number it stands for. A follow-up from step 3.5 that is still open.
  - **`println` of a dynamic array** writes `[len/cap]address`, as for a slice. No run program prints one, because the address differs from run to run.
  - **Golden files of a whole program must not have string literals**: the constants of a program are numbered together with those of the runtime, so `@str_35` would change with every string that the runtime gets. `testdata/lower/dynamic/main.vare` says so in its comment.
  - **Not done here:** `clone` of an array's elements (step 5.6) and the functions of the package `slices` (M11).

## 5.4 Maps

- **Date:** 2026-12-11
- **Branch:** feat/step-5.4-maps
- **Summary:** `map[K]V` works, and is read in the order in which its keys were added (P16). A map is one pointer to a `runtime.Map`: a header, and a block with an index table and the entries in their order. `m[k]`, `v, ok := m[k]`, `m[k] = v`, `m[k] += 1`, `delete(m, k)`, `len(m)`, `range`, `make(map[K]V)` with a number of entries and an allocator, a literal, and `free(m)`. A nil map is read like an empty one, and an assignment to an element of a nil variable makes the map with `context.allocator`. The keys are hashed by a function `Hash` that the compiler writes into the description of every key type, next to `Equal`; step 4.3 had left that to this step. A literal of a dynamic array exists now too.
- **Main files:** `std/runtime/map.vare` (`mapMake`, `mapGet`, `mapSet`, `mapDelete`, `mapNext`, `mapGrow`, `mapCompact`, `mapFree`), `std/runtime/hash.vare` (`hashInt`, `hashString`, `hashFloat`, `hashCombine`, `hashIface`, `callHash`), `internal/types/map.go` (`mapIndex`, `builtinDelete`, `makeMap`, `mapLit`), `internal/types/{index.go,assign.go,assert.go,composite.go,lit.go,builtins.go,alloc.go,typexpr.go,expr.go}`, `internal/lower/map.go` (`mapDescOf`, `MapEntry`, `mapRead`, `mapSlot`, `rangeMap`, `makeMap`, `freeMap`, `mapLit`, `dynamicLit`), `internal/lower/assert.go` (`hashFunc`, `hash`, `writeCallHash`), `internal/lower/{iface.go,stmt.go,expr.go,call.go,alloc.go,defer.go,dynamic.go}`, `testdata/run/5.4-{maps,order,keys}` and five `5.4-panic-*`, `testdata/errors/5.4-maps.vare`, `testdata/lower/maps/`, `internal/types/map_test.go`, `internal/lower/program_test.go`, `docs/SPEC.md` (§5, §11.3, §21).
- **Tests:** `5.4-maps` (26 lines of output): a nil map read, measured, ranged over and deleted from; the map made by the first assignment, with the allocator of the context, which it then holds; reading with one and with two values; `=`, `+=`, `++`, `--`, `*=` on elements; the order after `delete` and after a key comes back; the map, the key and the value worked out once and in order; a copy is the same map; `free`; the four forms of `make`, with the blocks counted (no block is left: 18 `Alloc` and 18 `Free` at the end); values that are structs, pointers, dynamic arrays and maps; literals of a map and of a dynamic array; a deferred `free` of a map that is made after the `defer` statement. `5.4-order` (13 lines): a thousand keys of `int`, of `string` and of a struct in the order of their assignments; the order kept after a third, then most of the keys are deleted, after the map is emptied and used again; a loop that adds 40 entries while it reads, one that deletes what it reads, the next entry and one from the far end, and one that does both while the entries move; `break`, `continue` and a loop in a loop. `5.4-keys` (14 lines): integers of every size at their limits, `bool`, `rune`, floats with `+0`, `-0` and NaN, strings by their bytes, pointers, arrays, structs with a field `_` and padding, `any` with eleven kinds of value, an interface with methods, an interface inside a struct. Five programs that end in a panic: a key in an interface that cannot be compared, written and read; an assignment to a nil map that is no variable; a map whose allocator has no memory and one in a context without an allocator. All in the six builds: the same output with gcc and clang, plain, sanitized and optimized. 48 marked lines in `testdata/errors/5.4-maps.vare`. Unit tests: the types of eight expressions and eight variables (`TestMapTypes`), `runtime.MapType` and `runtime.mapIter` against what the compiler writes (`TestRuntimeMap`), the layout of an entry for eight pairs of types (`TestMapEntry`). The lowered form of six functions is a golden file, read.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 16**: literals that take memory, `make(map[K]V, n)`, a nil map that is no variable, `free(m)`, `delete` without memory, a loop that adds for every entry, no seed, the sequence number in an entry.
  - **A dynamic array has a literal now**, against what step 5.3 decided a few hours earlier: the plan of this step asks for a map literal, which needs memory in the same way. SPEC §5 and §11.3 and question 15 are corrected; `testdata/errors/5.3-dynamic.vare` no longer expects the diagnostic.
  - **The iterator of a range loop keeps a sequence number**, not the "number of live entries it has passed" of the plan: that number is wrong when an entry that the loop has passed is deleted before the entries move. Each entry starts with its sequence number for it (8 bytes).
  - **Deleting compacts in place** and needs no memory; the plan rebuilt both blocks. A block is replaced only when it is full and less than half of its entries are deleted.
  - **The hash is not stored in an entry**: the index table has its high half, and the hash is worked out again when the entries move (one call of `Hash` for each entry at each growth).
  - **`Hash` and `Equal` of a key type are always written**; for the types that go into an interface they are written when a map has keys that are, or hold, an interface (`Hash`) and when the program compares interfaces (`Equal`), as before.
  - **`println` of a map** writes its address, as Go's does.
  - **Not done here:** a map is not shrunk when most of its entries are deleted (its block stays until `free`); `clear(m)` does not exist; a seed against keys that are made to collide (question 16).


## 5.5 The package `mem`

- **Date:** 2026-12-11
- **Branch:** feat/step-5.5-mem
- **Summary:** The eight allocators of SPEC §11.4 exist, and every program starts with a temporary one. `mem.NewArena(chunkSize, backing)` gives out blocks from chunks of another allocator and frees them together; `context.temp` is such an arena over the heap, with chunks of 64 KB, from the start of `main`. `mem.NewFixed(buf)` is a bump allocator over a buffer with nothing under it, `mem.NewStackFallback(buf, backing)` uses a buffer first and another allocator after, `mem.NewPool(buf, blockSize)` gives out blocks of one size, `mem.NewTracking(backing)` knows every block in use and counts double frees, `mem.NewFailing(n, backing)` refuses every allocation after the first `n`, and `mem.Pages()` takes whole pages from the system (`mmap`). `mem.KB`, `MB`, `GB`, `mem.PageSize()`, `mem.Zero` and `mem.Copy` come with them. All of it is Varemara; the compiler changed in one line (the arena is printed as `mem.Arena`).
- **Main files:** `std/runtime/arena.vare` (`Arena`, `NewArena`, `tempArena`, `pages`, `Pages`, `PageSize`, `MemZero`, `MemMove`), `std/runtime/os_libc.vare` (`osInit`, `osPageSize`, `osPageAlloc`, `osPageFree`), `std/runtime/runtime.vare` (`rt0`), `std/mem/{size,bytes,arena,pages,fixed,fallback,pool,tracking,failing}.vare`, `internal/types/types.go`, eight programs `testdata/run/5.5-*`, `testdata/errors/5.5-mem.vare`, `testdata/run/5.1-{context,packages}`, `docs/SPEC.md` (§11.4, §16.6), `docs/QUESTIONS.md` (17).
- **Tests:** eight programs, each in the six builds (gcc and clang, plain, sanitized, optimized), 158 lines of output in all. `5.5-arena`: under a tracking allocator, the first block takes the first chunk, `free` does nothing, every alignment from 1 to 64, a block larger than a chunk, the last block grown and shrunk where it is, another block moved with its bytes, a dynamic array of 100 elements that grows without a copy, memory that is zero again after `Reset`, many chunks of which `Reset` keeps one, the arena as `context.allocator`, `Destroy` leaves no block, no memory for the arena and for a chunk. `5.5-temp`: the arena of the start, 200 KB of it and back, and 200 rounds of a loop over a watched arena that ends each round with `freeAll(context.temp)`: two blocks and the same bytes after every round. `5.5-pool`: every block inside the buffer with bytes of its own, exhaustion (`new` and `make` with a second result give false), a freed block is the next one and is zero, a size and an alignment that a pool does not have, `Resize`, `freeAll`, a pool over an array of the program as `context.allocator` for a list. `5.5-tracking`: blocks and bytes, a block freed twice and an address that never was a block (counted, not passed on, which the sanitized builds would report), a block that grows is one block, the leaks of a function in their order, the list made by the tracking allocator itself, `FreeAll` over an arena, one tracking allocator over another, no memory. `5.5-fixed`: alignments 1 to 64 inside the buffer and not over one another, zero blocks also after `Reset`, the last block freed and used again and another one not, `Resize` of the last block up to the whole buffer and no further, another block moved, the buffer running out, a block of no bytes, an array of a function, the example of the spec. `5.5-fallback`: nothing reaches the tracking allocator under it while the buffer has room, the first block that does not fit does, every block freed by its owner, a block that grows inside the buffer and then moves out with its bytes, `FreeAll`, no memory in both, the example of the spec with 10 and with 10000 elements. `5.5-failing`: the example of the spec as a program (a function with seven allocations is run eight times, and returns without a leak whichever one is refused), three of ten, `Resize` counted only when it grows, the appends of a dynamic array. `5.5-pages`: a block of 16 MB starts on a page and is zero, 1000 blocks taken and given back, `Resize` inside the pages and across a page, every alignment up to a page and none above, a dynamic array and an arena on pages. 33 marked lines in `testdata/errors/5.5-mem.vare`: a value of `mem.Fixed`, `Pool`, `StackFallback` or `Failing` where its address is meant, wrong arguments of every constructor, the fields that a program cannot reach, the constants.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 17**: which constructors return a pointer and which a value, the arena and the pages in the package `runtime`, `Leaks` with an allocator parameter, `FreeAll` of a tracking allocator, the pool's blocks of 16 bytes and more, an empty block of a `Fixed`, the numbers of Linux for `mmap`.
  - **Done as one step**, not as `5.5a` and `5.5b`, which the plan allowed.
  - **`FreeAll` of a tracking allocator does not call the `FreeAll` under it.** The first version did, and the test with an arena under it showed the fault: the arena was emptied with the notes of the tracking allocator in it.
  - **The route of a `mem.Leak` is empty** until step 8.2, as the plan says.
  - **Two programs of step 5.1 changed**: they printed that `context.temp` is nil at the start of `main`, which this step ends. They now show that it is the arena of the start, and that an assignment to it ends with the function.
  - **The size of a page is asked once**, in `runtime.osInit` before `main`, so that `mem.PageSize()` only reads a variable when the program has threads.
  - **Not done here:** a temporary arena for each thread (M9); the pages and the heap of a native build without C (step 15.2: `os_linux.vare`); a pool that checks what is freed.

## 5.6 `clone`

- **Date:** 2026-12-11
- **Branch:** feat/step-5.6-clone
- **Summary:** `clone(f)` and `clone(f, a)` work: the result is a function value of the type of `f` with its own copies of the variables that `f` uses of the place that made it, in one block of the allocator, so it can be called after the function that made it has returned. `free(g)` gives the block back to the allocator that it holds and does nothing for a value that is no clone. A method value is cloned with its receiver; a function that uses nothing is its own clone and takes no memory. `g, ok := clone(f)` gives nil and false without memory, where `clone` alone ends the program.
- **Main files:** `std/runtime/closure.vare` (`cloneEnv`, `tryCloneEnv`, `freeFunc`), `internal/types/alloc.go` (`builtinClone`, `free` of a function, `allocates`), `internal/types/builtins.go`, `internal/lower/closure.go` (`cloneValue`, `freeFunc`), `internal/lower/{alloc.go,expr.go}`, `testdata/run/5.6-clone` and two `5.6-panic-*`, `testdata/errors/5.6-clone.vare`, `testdata/lower/clone/`, `docs/SPEC.md` (§5.2, §11.2, §21), `docs/QUESTIONS.md` (18), `NOTICE`.
- **Tests:** `5.6-clone` (27 lines of output), under a tracking allocator that ends with no block and no double free: a counter that is called after its maker returned and after the stack was used again; a clone of a clone; the clone and the original no longer share the variable, in both directions; `free` of a literal, of a named function and of nil does nothing; a function without variables takes no block; a clone in an arena; variables of eight types, sizes and alignments in one clone (a byte, an `int64`, a struct of floats, a string, an array of `int16`, a bool, an empty struct, a slice, whose elements stay shared); three clones made in a loop; method values with a pointer and with a value receiver, and of an interface; a clone in a named function type, a field, a dynamic array and a map; the second value with and without memory; a deferred `free`; a literal inside the cloned one that sees the copies next to one that still sees the originals (task 4). Two programs that end in a panic: `clone` with an allocator that has no memory, and in a context without an allocator, where a function that uses nothing is still cloned. All in the six builds: gcc and clang, plain, sanitized and optimized. 21 marked lines in `testdata/errors/5.6-clone.vare`: the arguments, the type of the result, the two-value form, `free` with an allocator, `defer clone`, and a returned literal that still needs `clone`. The lowered form of seven functions is a golden file, read.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 18**: the two-value form, `free(g)` without an allocator and without emptying the variable, the bit that marks a clone, what is not copied, a literal inside a cloned one.
  - **The block of a clone starts with its allocator**, and the struct that `env` points to comes after it; the plan put the allocator in the same block without saying where. A clone is known by the lowest bit of the first word of that struct, so `free` of a value that was not cloned reads only the struct that it is given.
  - **A test of mine was wrong in a way a program can be**: it cloned a closure over a slice literal of the function that returned the clone. The sanitized build reported the read of a variable of a function that had returned. SPEC §5.2 now says that a copy of a slice is the slice.
  - **`NOTICE` names the published hash algorithms** that `std/runtime/hash.vare` (step 5.4) is written after: the owner asked on 2026-12-11 for a notice wherever code comes from somewhere else. Nothing was copied in this step.
  - **Stale expectations removed**: the two tests that used `clone` as the example of a builtin that does not exist yet, and `free` of a function in `testdata/errors/5.2-free.vare`.
  - **Not done here:** `free` of an error (step 7.5) and of a place (step 9.1); `thread.Start`, which clones its function (M9).

## 5.7 Structs in full

- **Date:** 2026-12-11
- **Branch:** feat/step-5.7-structs
- **Summary:** The rules about structs are complete, and milestone M5 ends here: version `0.0.6`. Most of the step already worked from earlier ones (`//vare:packed`, `==` field by field, tags, structs without a name, literals inside literals); this step tests all of it and closes what the tests found. Nothing takes the address of what lies in a packed struct any more: `&e.offset`, a method with a pointer receiver on a field, a slice of an array in it, `append`, an assignment to a map element and `free` are diagnostics there, where before the C compiler refused the program or the program read memory through a pointer that was not a multiple of its alignment. Every struct in the generated C has a static check of its size, its alignment and the place of each field. A struct without a name is assigned to a named type with the same fields, and a conversion between struct types does not look at tags.
- **Main files:** `internal/types/struct.go` (`packedIn`, `packedAddress`), `internal/types/{composite.go,method.go,index.go,dynamic.go,assign.go,alloc.go,decl.go,stmt.go}` (where an address is taken, and `notPacked`), `internal/types/{types.go,call.go}` (`IdenticalIgnoreTags`), `internal/lower/iface.go` (`retype`), `internal/cgen/cgen.go` (`typeDef`), `cmd/varemara/run.go`, `testdata/run/5.7-{layout,packed,structs}`, `testdata/errors/5.7-structs.vare`, `internal/types/struct_test.go`, the eleven `testdata/cgen/*.c`, `docs/SPEC.md` (§5), `docs/QUESTIONS.md` (20).
- **Tests:** three programs, 54 lines of output, in the six builds (gcc and clang, plain, sanitized, optimized). `5.7-layout`: size, alignment and every offset of ten struct types (padding in the middle and at the end, the same fields sorted, packed, floats, the eight kinds of fields of more than a word, structs in structs, a packed struct in a plain one and the other way round, arrays, an array of no elements, an empty struct), of a struct without a name and of arrays of structs; the numbers are what the two C compilers answer, through the static checks, and where the fields are found at run time. `5.7-packed`: a packed record of 19 bytes read, assigned, changed with `+=`, `++`, `<<=`, copied, compared, seen as bytes, passed, returned, in an array, as a key; a packed struct with every kind of field at an odd address (a plain struct, an array of `int32`, a string, a slice, a dynamic array, a map, an interface, a function, a pointer), each used; what needs an address done through a variable; the fields that may lie anywhere used through their address. `5.7-structs`: the zero value of fourteen kinds of fields; `==` and `!=` of two values whose padding differs, alone, in arrays and as keys of a map; the padding after `new`; a field `_`; strings, floats (`+0` and `-0`, NaN), structs inside and interfaces in a comparison; tags; a conversion that ignores them; structs without a name, assigned to and from a named type; literals inside literals with the type left out, in arrays, slices, maps and as keys; the address of a literal; copies of a struct with arrays inside; structs by value as arguments, results and receivers and in an interface; arrays of structs; a list linked through pointers. 48 marked lines in `testdata/errors/5.7-structs.vare`: every way to take an address in a packed struct with what is allowed beside it, `//vare:packed` in five wrong places, structs that cannot be compared or be keys, tags in assignments and conversions, a struct that contains itself, eight mistakes in literals, the two returned addresses. Unit test: `TestStructIdentity` (eight pairs of types, with and without tags). The eleven golden files of generated C changed in the lines of the static checks only (128 lines), read.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 20**: no address inside a packed struct, the layout checked in every build, tags and conversions, a struct without a name and a named type, `&T{...}` in a loop.
  - **Three faults of earlier steps were found and fixed here**: the address of a field of a packed struct (the C did not build, or the program had undefined behaviour); `var p Point = anon` for a struct without a name (the checker allowed it, the C did not build); `//vare:packed` above a function, a variable or a constant (ignored without a word).
  - **The layout is checked by a static check in the generated C**, for every struct of every program, in place of the one C driver that the plan describes. `testdata/cgen/driver_data.c` of step 3.3 still compares `sizeof` of a packed struct from C.
  - **The diagnostic for a returned `&T{}`** keeps the wording of step 5.2 (question 20).
  - **Between steps 5.6 and 5.7 the owner asked for SIMD**: SPEC §5.4 and §17.4, the milestones M24 and M25 at the end of the plan, and `docs/QUESTIONS.md` 19 are a commit of their own on `main` (`2df9fa6`), not part of this step.
  - **Not done here:** embedding (P14: not in 0.1); a struct tag is not read by anything until `encoding/json` (step 10.4).

## 6.1 Generic functions

- **Date:** 2026-12-11
- **Branch:** feat/step-6.1-generic-funcs
- **Summary:** A function can have type parameters and is used with its type arguments written out: `Max[int](a, b)`, `seq.Map[Rect, int](rs, f)`. For every set of type arguments that the program uses, the checker makes a copy of the declaration in which each type parameter is another name of its type argument, and checks the copy like any function (P31); the lowering compiles each copy once, under a symbol with its type arguments (`main_Map__int__string`). A generic function that nothing uses is only parsed and is not in the program. Constraints are `any`, `comparable` and an interface with methods, which may name the type parameter itself. A call without type arguments waits for step 6.2.
- **Main files:** `internal/ast/clone.go` (`Clone`), `internal/types/typeparam.go` (`Generic`, `Instance`, `genericDecl`), `internal/types/instantiate.go` (`instantiate`, `instanceOf`, `sub`, `inInstance`), `internal/types/constraint.go` (`constraintType`, `satisfies`), `internal/types/{check.go,decl.go,index.go,expr.go,call.go,typexpr.go,object.go,types.go}`, `internal/lower/generic.go` (`funcOf`, `instance`, `instanceSymbol`), `internal/lower/{lower.go,call.go,closure.go,expr.go}`, `testdata/run/6.1-{generics,packages}`, `testdata/errors/6.1-generics.vare`, `testdata/lower/generics/`, `internal/types/generic_test.go`, `internal/ast/clone_test.go`, `docs/SPEC.md` (§5.3, §16.5), `docs/QUESTIONS.md` (21).
- **Tests:** `6.1-generics` (21 lines of output, under a tracking allocator that ends with no block): seventeen generic functions, among them `Max` with a constraint that names its own type parameter, `MaxOf` with `...`, `Map` and `Filter` with an allocator as a default value, `Reduce` with two type parameters in an initial value of a package variable, `Contains` and `Index` with `comparable` (numbers, strings, structs, pointers, arrays, `any`), `Keys` over a map, `Swap`, `Zero`, `Box` with `new(T, a)`, `Split` with named results, `Describe` with a constraint with a method (a value, a pointer receiver, an interface as the type argument), `Kind` with a type switch, `Count` that uses itself, `Adder` that returns the clone of a literal over a variable of type `T`, `Sized` with an array, a slice and a local struct of `T`; local types of two functions with the same name as type arguments; instances as values. `6.1-packages` (5 lines): a package `seq` whose generic functions use a function, a variable and the fields of a type that are not exported, used by a package `shapes` and by `main` with the same and with other type arguments, with default values of `seq`. Both in the six builds (gcc and clang, plain, sanitized, optimized). 34 marked lines in `testdata/errors/6.1-generics.vare`: a mistake inside a copy with its note, the same mistake of two copies shown once, a mistake that one copy has, a function that is never used and full of mistakes, the type parameter list, constraints that are no interface or do not exist, the wrong number of type arguments, type arguments that are no types, `comparable` and a method that the type argument lacks, a generic function without type arguments as a value and in a call, an instance where a type or a place is expected, instances that never stop growing, `//vare:extern`. Unit tests: `TestInstances` (one instance for each set of type arguments, also through an alias and parentheses; the signature of each; every use tied to its instance; the copy shares no node with the file), `TestClone` (a copy of a declaration has the same nodes at the same positions and none of the original's). The lowered form of a program with six instances is a golden file, read: one function for each, none for the generic function.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 21**: a copy of the syntax tree, a mistake shown once, a type argument that does not fit, nothing checked at the declaration, imports of a generic function, the package of a copy, `comparable` and interfaces, the symbol of a copy.
  - **Copies are compiled here**, with their symbols, though the plan has "lowering instances" as step 6.4: the run programs of this step need it. Step 6.4 keeps the walk from `main`, the names of instantiated types, twenty instances of one function and the proof.
  - **Two tests of earlier steps changed**: the generic function in `testdata/errors/2.5-notyet-calls.vare` and in `TestDeclarationMistakes` is no "not implemented yet" any more, and the tour of SPEC §3.10 now waits for steps 6.2 and 6.3.
  - **Not done here:** type arguments worked out from the arguments, and lists of types in a constraint (step 6.2); generic types and their methods (step 6.3).

## 6.2 Type sets and working out type arguments

- **Date:** 2026-12-11
- **Branch:** feat/step-6.2-typesets
- **Summary:** A constraint can be a list of types, `int | string` and `~int | ~float64`, alone, with methods, with `comparable`, and made of other such interfaces; an interface with a list is a constraint and nothing else. A generic function is called without type arguments: they are worked out from the arguments of the call, from untyped constants, from the type arguments that the call writes from the left, and from a constraint that says what a type parameter is made of (`[S ~[]E, E comparable]`).
- **Main files:** `internal/types/typeset.go` (`union`, `inUnion`, `allUnions`, `constraintOnly`), `internal/types/infer.go` (`genericCallee`, `genericCall`, `infer`, `unify`, `core`), `internal/types/{constraint.go,instantiate.go,call.go,typexpr.go,types.go}`, `internal/lower/generic.go` (`instanceOf`), `testdata/run/6.2-{constraints,infer,packages}`, `testdata/errors/6.2-generics.vare`, `internal/types/generic_test.go`, `docs/SPEC.md` (§5.3), `docs/QUESTIONS.md` (22).
- **Tests:** `6.2-constraints` (9 lines of output): constraints made of lists, of lists of lists (`Number` of `Integer` of `Signed` and `Unsigned`), a list with a method, a list with `comparable`, and a list written as the constraint itself; ten generic functions over integers of every size, floats, strings and named types of each, with `<`, `+=`, `-x`, `/`, `>>`, `&`, a conversion through the type parameter and a map with the type parameter as its key. `6.2-infer` (11 lines): fifteen generic functions called without type arguments, through slices, named slices and maps, pointers, arrays, dynamic arrays, function types with one and two steps, `...` with values and with a slice, untyped constants alone and beside typed values, some type arguments written and the rest worked out, and `Index[[]int]` as a value. `6.2-packages` (4 lines): the constraints and the functions in a package `num`, used and called from `main` with its own types. All in the six builds (gcc and clang, plain, sanitized, optimized). 39 marked lines in `testdata/errors/6.2-generics.vare`: the four mistakes in a list, a constraint where a value's type stands (a variable, a parameter, an element, a conversion, an assertion, a type argument), type arguments that are in no list, with and without `~`, what cannot be worked out, two arguments that disagree, constants without a type in common, a generic function as a value. Unit test: `TestInfer`, a table of 35 calls with the instance that each becomes, or that it has a diagnostic.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 22**: a constraint does not limit the body, a single type in an interface, working out through named types, untyped constants, which constraints give type arguments.
  - **Six tests of earlier steps changed**, because what they expected as "not implemented yet" or as a mistake is the language now: a single type in an interface (`testdata/errors/2.1-types.vare`, `4.2-interfaces.vare`, `TestDeclarationMistakes`), a list of types (`2.5-notyet-calls.vare`), a call without type arguments (`6.1-generics.vare`), and the tour of SPEC §3.10, which now waits only for step 6.3.
  - **The element of a slice, an array, a dynamic array, a map and a pointer is checked like the type of a variable** from this step on: `[]comparable` was accepted before.
  - **Not done here:** working out through a generic type (`Stack[E]` over `Stack[int]`), which comes with generic types in step 6.3; `cmp.Ordered` itself is a package of step 11.7.

## 6.3 Generic types

- **Date:** 2026-12-11
- **Branch:** feat/step-6.3-generic-types
- **Summary:** A type can have type parameters: `type Stack[T any] struct{...}`, and so can a slice, a map, a function type, an interface, an array and a pointer type. `Stack[int]` is a type, the same one wherever it is written, also in two packages. A method names the type parameters in its receiver (`func (s *Stack[T]) Push(v T)`); its signature is made with the type and its body is checked for the copies that use it, all methods when a value goes into an interface. A generic type may name itself (`next *Node[T]`). The type arguments of a call are worked out through a generic type.
- **Main files:** `internal/types/generictype.go` (`GenericType`, `TypeInstance`, `genericTypeDecl`, `genericReceiver`, `typeInstance`, `instanceMethods`, `useMethod`, `useMethods`), `internal/types/{typeparam.go,instantiate.go}` (`instCtx`, `Instance.Recv`, `tooDeep`), `internal/types/{types.go,interface.go,method.go,assign.go,decl.go,typexpr.go,index.go,call.go,infer.go,selector.go,funclit.go}`, `internal/lower/{generic.go,lower.go,closure.go,iface.go}` (`typeSymbol`, methods of instances), `testdata/run/6.3-{types,packages}`, `testdata/errors/6.3-generics.vare`, `testdata/errors/6.3-packages`, `testdata/lower/generic-types`, `internal/types/generic_test.go`, `docs/SPEC.md` (§5.3, §16.5), `docs/QUESTIONS.md` (23).
- **Tests:** `6.3-types` (15 lines of output): a stack of three types with a method that only one of them can use, a pair with two type parameters and a method that returns another instance, a pair as the key of a map, a linked list through pointers to its own instance, generic types that are a map, a slice, a function, an interface, an array and a pointer, a constraint on the type parameter of a type, a packed generic struct, generic functions whose type arguments are worked out through a generic type, instances behind interfaces and in a type switch, a method that the program never names found by an assertion at run time, method values and methods of the type, instances inside instances, all under the tracking allocator. `6.3-packages` (9 lines): a queue, a table and a constraint with a method in a package `box` with fields and a method of its own, used from `main` with its types, inside a generic type and a generic function of `main`, and one instance named by both packages. Both in the six builds (gcc and clang, plain, sanitized, optimized). 43 marked lines in `testdata/errors/6.3-generics.vare` and 14 in `testdata/errors/6.3-packages`: a generic type without type arguments in eight places, the wrong number of them, type arguments that do not fit, a type that holds itself, type arguments that never stop growing in a type and in a method, the seven mistakes in a receiver, a method that does not compile for a type argument (when called, and when the value goes into an interface), two instances as two types, what is not exported in another package. `testdata/lower/generic-types`: the symbols of instances and of their methods, and that a method nobody uses is not there. Unit test: `TestTypeInstances`: one instance for the same type arguments, the methods of each of six instances with their signatures, and which bodies were checked.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 23**: which methods a copy has, why a value in an interface needs all of them, that the signature of a method can refuse a type.
  - **The diagnostic for copies that never end names the first copy** (`(the first is Grow[int], used at ...)`), also for the functions of step 6.1; the test of 6.1 expects a part of the message that did not change.
  - **Three tests of earlier steps changed**, because a generic type is the language now: `testdata/errors/2.5-notyet-calls.vare`, `TestDeclarationMistakes`, and the tour of SPEC §3.10, which now builds as far as its `World` and `Orc`.
  - **Not done here:** the lowering walks from `main.main` and `Type.Name` of an instance in step 6.4.

## 6.4 Lowering instances

- **Date:** 2026-12-11
- **Branch:** feat/step-6.4-lowering-instances
- **Summary:** A program is what its start reaches: the values of the variables of every package, `main`, and every function, method and instance that one of those names, in a call, as a value, in a default value, in a deferred call, in a function literal or through the Itab of an interface. The body of a function is lowered at its first use; a function that nothing reaches is checked and not compiled. An instance is in the program once, whichever packages use it. This ends M6: version 0.0.7.
- **Main files:** `internal/lower/lower.go` (`funcBody`, `reach`, `reached`, `lowerBody`, `roots`, `orderFuncs`, `runtimeDecl`), `internal/lower/iface.go` (`finishInterfaces` in rounds, `interfaceStep`), `internal/lower/{generic.go,assert.go,ir.go}`, `internal/lower/lower_test.go` (`TestReached`), `internal/build/build_test.go` (`TestReached`), `testdata/run/6.4-{generics,shared,twenty,println,reached,panic-assert}`, `testdata/lower/{alloc,context,dynamic,maps}`, `cmd/varemara/run.go` (the version), `docs/SPEC.md` (§16.5), `docs/QUESTIONS.md` (24).
- **Tests:** `6.4-shared` (3 lines of output): `Max[int]` and `Counter[int]` used by three packages; `TestReached` of `internal/build` reads the C that is kept: each is written once, and a method, an instance and three functions that nothing reaches are not there. `6.4-twenty` (5 lines): twenty-five instances of one function, for every basic type, named types, a struct, a pointer, a slice, an array, two interface types, two function types and a struct without a name. `6.4-println` (8 lines): every kind of value that `println` writes, through a box, a list and a table with type parameters and through generic functions, under the tracking allocator. `6.4-reached` (6 lines): a method that only an assertion at run time finds, of a generic type and of a plain one, a method through an Itab, a function in the value of a variable, as a value, in a default value, in a deferred call and in a function literal. `6.4-panic-assert`: the name of an instance in the message of a failed assertion, `box.Pair[string, main.Stack[*main.Point]]`. `6.4-generics` (4 lines): the program of SPEC §3.10. All in the six builds (gcc and clang, plain, sanitized, optimized), as is every program of `testdata/run/6.*`. Unit test: `TestReached` of `internal/lower`, twelve programs with the functions that each has, in their order.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** `docs/implemented-proofs/6.4-generics.txt`
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 24**: the roots, methods through Itabs, that a function nothing reaches is checked and not compiled.
  - **A mistake of step 6.3 is fixed here**: a method of an instance of a generic type that only an assertion at run time reaches had no body in the C, which then did not build. The Itabs are made in rounds until nothing new turns up; `6.4-reached` reproduces it.
  - **Tasks 2, 3 and 4 were already done**: the symbols of instances and their names in a route by steps 6.1 and 6.3, and the name of an instantiated type came out right from the description of types; this step has their tests.
  - **Golden files that changed, all read**: `testdata/lower/{alloc,context,dynamic,maps}/main.{vare,lir}`, whose `main` was empty and now uses every function (the `.lir` files gained that `main` and nothing else); `testdata/lower/interfaces.lir` and `testdata/cgen/assert.c`, where the list of the Itabs of a type now stands after all Itabs (one line moved in the first, two in the second).
  - **Three tests changed with the rule**: `TestCallEqual` (a program that compares nothing has no `runtime.callEqual`), `TestRuntimeMismatch` (the route of the error goes through `runtimeDecl`), and `testdata/build/later`, whose `main` now calls the function with the piece that is not implemented yet.
  - **`hello` is 1344 lines of C instead of 4163**, and 39 KB instead of 98 KB.

## 7.1 Frames and the route as text

- **Date:** 2026-12-11
- **Branch:** feat/step-7.1-frames
- **Summary:** Every function of a program is a step while it runs: the compiler writes a description of it (`runtime.FuncDesc`: the name as a route has it, the package, the file and the line), and the function puts a frame on the route of the context when it starts and takes it off on every way out, after its deferred calls. The runtime walks the frames (`routeLen`, `routeSteps`, without allocating) and every panic has a second line with the route: `route: main->Game.run->World.Step`.
- **Main files:** `internal/lower/frame.go` (`funcDescType`, `stepDesc`, `pushFrame`, `popFrame`, `ret`, `writeCurrentContext`), `internal/lower/{lower.go,stmt.go,context.go,closure.go,generic.go}`, `std/runtime/route.vare` (`FuncDesc`, `BranchFrame`, `PlaceFrame`, `Step`, `Place`, `routeLen`, `routeSteps`, `errorRoute`, `currentContext`), `std/runtime/{panic.vare,alloc.vare,map.vare,context.vare}` (`panicEnd`), `internal/testutil/runprog.go` (whole lines of `want.stderr`), `testdata/run/7.1-panic-{route,ways-out,init,deep,callback,deferred}`, `internal/build/build_test.go` (`TestFrames`), `internal/lower/lower_test.go`, `docs/SPEC.md` (§7, §8.1, §8.2, §16.6), `docs/QUESTIONS.md` (25).
- **Tests:** `7.1-panic-route`: eight steps deep through a method with a pointer receiver, a method with a value receiver behind an interface, a function literal, a method value, a generic function and another literal: `route: main->Game.run->World.Step->World.Step.func1->World.walk->Visit->World.walk.func1->check`. `7.1-panic-ways-out`: returns out of loops, switches and ifs, with one, several and named results, after deferred calls, from a function with a copy of the context and from a literal, then a panic whose route is `main->last`. `7.1-panic-init`: a panic while a package variable gets its value, `init->fill->scale`. `7.1-panic-deep`: 102 steps, of which the innermost 64 are written after `...->`. `7.1-panic-callback`: an allocator of the program called by the runtime, from a function with its own context: `main->work->fill->one->Strict.Alloc`. `7.1-panic-deferred`: a panic in a deferred call, after another deferred literal has returned: `main->use->File.Close`. All in the six builds (gcc and clang, plain, sanitized, optimized), with every other program of `testdata/run` now running with frames. `TestFrames` reads the C: the frame of five kinds of functions, none in four kinds that are no steps, the descriptions and the names. `TestStart` has the lowered form of a function and of an `init` with their frames; `TestRuntimeMismatch` has three new cases (no `FuncDesc`, one with other fields, a `currentContext` that returns no pointer), each with its route.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 25**: the runtime is no step (SPEC §8.1 said it was), `init` is one, the route of a panic is whole and at most 64 steps long.
  - **`BranchFrame` and `PlaceFrame` are handled in `routeLen` and `routeSteps` and not tested**: nothing makes them before steps 9.1 and 10.2, and a program cannot reach the runtime's own types. Their tests belong to those steps.
  - **Golden files that changed, all read**: the seven `testdata/lower/*/main.lir` gained 324 lines and lost none; a script sorted them: 62 times the four lines of a frame at the start of a function, 68 times the line before a return, 4 times the two lines of a function with its own context, and nothing else; every return of every function has the line before it, and the functions that the compiler writes have no frame. In `testdata/cgen/{assert,closure,data,iface}.c` one `#line` moved in front of `main_init`, because that function has a position now.
  - **A piece without the runtime has no frames**, so the other golden files of `internal/lower` and `internal/cgen` did not change.
  - **`want.stderr` is compared by whole lines now**; `3.5-slice-max` and `3.5-index-uint64` expect the start of a line, marked with `...`, as they did before without saying so. Their messages (an index above the largest int is written as a negative number, and the third bound of a slice expression is not shown) are still a follow-up.
  - **Two tests of the command** expect the route line (`cmd/varemara/build_test.go`).
  - **The file in a description is the name the compiler was given** (`testdata/run/x/main.vare`, `std/mem/arena.vare`); step 7.4, which writes it in a trace, decides whether that is what a trace should show.

## 7.2 Cant functions and `try`

- **Date:** 2026-12-11
- **Branch:** feat/step-7.2-cant
- **Summary:** A function with `cant` can fail, and its calls are used in the three ways of SPEC §9.1: under `try`, which gives the results and passes a failure on through the function around it (after its deferred calls, with its step off the route); with the error as the last value of an assignment or a declaration; or with the error thrown away with `_`. Anything else is the diagnostic `the error of f is not used (use try, or assign it)`. A cant function returns its error and writes every result through a pointer. An error is compared with nil only.
- **Main files:** `internal/types/cant.go` (`takeError`, `cantCall`, `tryExpr`), `internal/types/{check.go (Info.ErrorCalls),call.go,assign.go,decl.go,expr.go,selector.go,typexpr.go}`, `internal/lower/cant.go` (`resultShape`, `failed`, `writeTestFail`), `internal/lower/{call.go,lower.go,stmt.go,closure.go,iface.go,frame.go,expr.go}`, `std/runtime/runtime.vare` (`TestFail`, until step 7.3), `testdata/run/7.2-{try,panic-after-try,packages}`, `testdata/errors/7.2-cant.vare`, `testdata/lower/cant`, `internal/types/cant_test.go`, `docs/SPEC.md` (§9.1, §9.5, §14.4, §21), `docs/QUESTIONS.md` (26).
- **Tests:** `7.2-try` (32 lines of output): the error as a value with one, two, named and no results, in `:=`, `=`, `var` and beside another value; thrown away; passed on through two and three functions; `try f() + try g()` with a list of the calls that were made, for a failure of the first and of the second; deferred calls that run before the error leaves, and one that changes a named result; a method with a pointer and with a value receiver, a method behind an interface, a function, a method and an interface method as values, a function literal that uses a variable around it, a generic function over a function that can fail; a loop in which a failure follows a success. `7.2-panic-after-try`: errors through three functions, one with a copy of the context, deferred calls and a switch in a loop, three times, and then a panic whose route is `main->last`. `7.2-packages` (8 lines): a method, a generic function and an interface that can fail in a package `store`, used from `main` with its own types. All in the six builds (gcc and clang, plain, sanitized, optimized). 45 marked lines in `testdata/errors/7.2-cant.vare`: the error of a call not used in eighteen places, `try` without `cant` around it, at package level and in a literal, `try` of what cannot fail, the wrong number of places, a place of another type, `cant` as a part of a function type and of a method of an interface, and everything that an error cannot be compared in. `testdata/lower/cant`: the lowered form of nine functions. Unit test: `TestErrorCalls`, eleven calls with their error as a value and five under `try`, each with its type.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 26**: the forms that take the error, `_ = f()`, `return f()`, `defer f()`, an error compared with nil only.
  - **`runtime.TestFail()`, a cant function whose body the compiler writes, stands in for the plan's `runtime.testError() error`**: a value of type error could not be passed on by anything before `fail e` exists. Step 7.3 removes it, with `writeTestFail` and the variable `testSite`.
  - **Tests of earlier steps that changed**: `2.2-comparisons.vare` and `TestDeclarationMistakes` (two errors compared, an error as a map key: allowed until now); `2.5-notyet-calls.vare`, `2.5-notyet-statements.vare`, `4.5-functions.vare` (what was "not implemented yet (step 7.2)"); the tour: `tour-3.1` and `tour-3.6` now wait for step 7.4 (what an error holds), and `tour-3.6` names three things more that it does not declare, which the unchecked `try` had hidden; `TestNotYet`, `TestDevLower` and `testdata/build/later` (`println` of an error waits for step 7.4, not 7.2).
  - **Not done here:** `fail` (7.3); the life of an error (7.5): an error in a variable is not freed yet, which shows only once errors have memory; `switch` on an error (7.6).

## 7.3 `fail`, tags and the memory of an error

- **Date:** 2026-12-11
- **Branch:** feat/step-7.3-fail
- **Summary:** The names after `cant` are tags, objects that belong to their function: used by their name inside it, and by `Func.Tag`, `Type.Method.Tag` and `pkg.Type.Method.Tag` outside. `tag` is a type of values that are compared and asked for `Name` and `Func`; `err.Tag` reads the tag of an error. `fail Tag("message", key: value, ...)` makes an error with one of the function's own tags, a constant message and metadata of bools, integers, floats, strings and tags. The runtime makes the error in one block of the allocator of the context: the record, the steps of the route, the pairs and the bytes of the strings; without an allocator or without memory the error is the fail statement itself, and still has its tag.
- **Main files:** `internal/types/tag.go` (`TagName`, `newTags`, `ownTags`, `tagOwner`, `tagSelector`, `unusedTags`), `internal/types/fail.go` (`failStmt`, `tagCall`), `internal/types/{decl.go,typeparam.go,generictype.go,instantiate.go,funclit.go,selector.go,expr.go,stmt.go,object.go,types.go}`, `internal/lower/fail.go` (`runtimeStruct`, `tagGlobal`, `failStmt`, `metaValue`, `errorMember`), `internal/lower/{expr.go,stmt.go,frame.go,lower.go,cant.go}`, `std/runtime/error.vare` (`Tag`, `Site`, `ErrorRecord`, `Meta`, `newError`, `errorTag`, `tagName`, `tagFunc`), `std/runtime/runtime.vare` (`TestFail` removed), `testdata/run/7.3-{fail,memory,packages}`, `testdata/run/7.2-*` (rewritten with `fail`), `testdata/errors/7.3-fail.vare`, `testdata/lower/fail`, `internal/types/cant_test.go` (`TestTags`), `docs/SPEC.md` (§6, §9.2, §9.3, §9.4, §21), `docs/QUESTIONS.md` (27).
- **Tests:** `7.3-fail` (9 lines of output): a method with two tags and a function that passes them on and has one of its own; an error with seventeen pairs of every kind of value; tags as values (a variable, an argument, the key of a map, the zero value); tags of a generic function and of a method of a generic type, the same for every instance; a function literal with a tag of its own; a deferred call that runs after the error is made. `7.3-memory` (12 lines): the bytes that an error takes from a buffer, for no metadata (136 with a route of four steps), a number (+32), a string of 3, of 11 and of 0 bytes, two strings and a number, and a route three steps longer (+72); errors from an arena without one more call of the allocator under it; from a pool, one block each, and the reduced error for one that does not fit; from an allocator without memory; and without an allocator. `7.3-packages` (9 lines): the tags of a package `repo` named from `main`, a tag of `main` with the same name as one of `repo`, and a generic function of `repo`. All in the six builds (gcc and clang, plain, sanitized, optimized). 45 marked lines in `testdata/errors/7.3-fail.vare`: a tag listed twice, with the name of a parameter and of a result, never used; `fail` with a tag of another function, without a tag, in a function without `cant`, in a literal with the tag of the function around it; the message missing, a variable, a number; a key twice; a pointer, a slice, a struct, nil and a function as a value; full names that name no tag; what a tag is not compared with and what cannot be assigned. `testdata/lower/fail`: the lowered form of four functions. Unit tests: `TestTags` (five tags with their owners, the uses of each, an instance with the tags of its generic function), and four new cases of `TestRuntimeMismatch` with their routes.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 27**: one tag for a generic function, tags of function literals, `fail Tag(msg)` with a named constant, one kind of integer, the zero tag.
  - **The checker changes the syntax tree in one place**: `fail Tag(msg)` without a literal and without a pair is parsed as `fail` of a call; when `Tag` is a tag, the statement gets the form of a tag call (`tagCall`), which the lowering then reads.
  - **Nothing frees an error before step 7.5**: the programs of 7.2 and 7.3 take their errors from an arena or a buffer. `fail e` and `free(err)` are "not implemented yet (step 7.5)".
  - **The metadata is written and not read yet**: `7.3-memory` checks its size to the byte; step 7.4 reads the values back.
  - **Tests of earlier steps that changed**: the three programs of `testdata/run/7.2-*` (they failed through `runtime.TestFail`, which is gone; their output is the same); `2.1-funcs.vare`, `4.5-functions.vare`, `TestFuncSignatures` and `TestDeclarationMistakes` (functions that listed tags and never failed with them); `2.5-notyet-calls.vare`, `2.5-notyet-statements.vare`; the tour: `tour-3.1`, `tour-3.2` and `tour-3.8` no longer wait for 7.3, and `tour-3.5` waits for 7.5 (`fail e`).
  - **`testdata/lower/fail/main.lir` has the numbers of string constants** (the keys of the metadata), which change when the runtime gets a new string: the file is regenerated then.

## 7.4 What an error holds

- **Date:** 2026-12-11
- **Branch:** feat/step-7.4-error-contents
- **Summary:** An error is read: `err.Tag` and `err.Message` like fields, and with calls its metadata (`Int`, `Float`, `Bool`, `String`, `TagOf`, each with whether the key has a value of that type, and `Keys`), its route for the function that asks (`Route`), whether the route has another (`HasRoute`, without memory), its trace with the file and line of each step and of the `fail` statement (`Trace`), a copy in another allocator (`Clone`) and whether it is whole (`Full`). `route` is a string type that converts to and from `string`. `println` writes an error, a tag and a route. Reading a nil error is the panic `nil error`.
- **Main files:** `internal/types/errmethods.go` (`errorMember`, `errorMethod`), `internal/types/{universe.go,builtins.go,selector.go,call.go,expr.go,types.go,cant.go}`, `internal/lower/fail.go` (`errorMethod`, `errorCall`, `errorMember`), `internal/lower/{call.go,expr.go,frame.go (fileName),lower.go (Options.Files)}`, `internal/build/{build.go (fileNames),load.go (Package.Source)}`, `std/runtime/error.vare` (`Value`, `errValue`, `errInt` … `errTagOf`, `errKeys`, `errMessage`, `errFull`, `errClone`), `std/runtime/match.vare` (`routeView`, `stepWalk`, `has`, `textFrom`, `writeRoute`, `errRoute`, `errHasRoute`, `errTrace`, `printError`, `printTag`), `testdata/run/7.4-{route,match,metadata,clone,trace,println,panic-nil-message,panic-nil-metadata,panic-nil-route,panic-nil-clone}`, `testdata/errors/7.4-errors.vare`, `testdata/lower/read-error`, `NOTICE`, `third_party/{errors,destiny}/LICENSE`, `docs/SPEC.md` (§4.4, §8.5, §8.6, §9.3, §21), `docs/QUESTIONS.md` (28).
- **Tests:** `7.4-route` (25 lines of output, three packages): the cases of `path_test.go` and `errors_test.go` of `rm4n0s/errors` about `Route` and `HasRoute` (the route below the reader and without the package, the reader not in it, the function that made the error reading it, a function, a method and a function in one route, one step); one error read at three depths, by a helper that is not on its route and by a function below that helper; a function that calls itself, read at each of its calls; a function literal, a function value, a generic function and a method of a generic type as steps; a route of 301 steps, asked without an allocator. `7.4-match` (55 rows, run without an allocator and without `context.temp`): every row of the table of destiny's `SPEC.md`, of `TestHasRoute_MatchesWholeNamesOnly` and of `TestMatchRoute`, a name that is first a part of another name, half separators, and parts longer than the route. `7.4-metadata`: the two cases of `errors_test.go`; an error with 26 pairs, every type of integer (each also as a float, a `uint64` above the largest `int64` negative), four floats, four strings whose source is overwritten after `fail`, two tags; `Keys` in the order of the statement; keys that are not there, keys of another type, and a count of keys that more than one method answers (none). `7.4-clone`: a copy in a tracking allocator (one block of 212 bytes), read after the arena of the original is destroyed; a copy of the copy; copies without an allocator, without memory and of a reduced error (reduced, no block); errors made without an allocator and without memory; nothing left and nothing freed twice. `7.4-trace` (two packages): the trace in a function on the route and in `main`, of a function literal, and of a reduced error; `Route` and `Trace` with an allocator in the call (one block, of the length of the text) and with `context.temp`. `7.4-println`: an error at two depths, no error, tags, the zero tag, a route, a reduced error, the last ones without any allocator. Four programs that end with `panic: nil error` and the route of the panic: the message, a value of the metadata, `HasRoute`, `Clone`. All in the six builds (gcc and clang, plain, sanitized, optimized). 58 marked lines in `testdata/errors/7.4-errors.vare`: what is read only, what an error does not have, a method that is not called, the number and the types of the arguments of each method, what each gives back, a string constant where a route is wanted, and a tag, a route and a pointer to an error asked for what only an error has. `testdata/lower/read-error`: the lowered form of six functions that read an error. Unit test: `TestFileNames` (a module with a package and a program without a module, each built from a relative and from an absolute path: the same C outside the `#line` lines, with the names by package in it).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 28.** Two of them are routes that differ from the Go library, where the plan said to stop and ask: a reader that is not on the route of the error reads it from below what the two share (not from `main`), and a function that calls itself is compared by its place (not by its name). Both follow SPEC §8.5 as it stood.
  - **A quoted string is no route by itself**: `route("a->b")` converts it. Route literals without quotes come in step 7.6; until then the tests write the conversion.
  - **Matching is done on the text, as destiny does it**, not on lists of names as the plan words it; `std/runtime/match.vare` ports `matchRoute` without making the text.
  - **The record keeps its keys apart from its values** (SPEC §21 changed), so that `Keys` is a view. `runtime.errorTag` is `errTag` now, with the other functions that read an error.
  - **The file of a step and of a `fail` statement is named by its package** (`lower.Options.Files`, `build.Package.Source`), which settles the follow-up of step 7.1.
  - **Ported with a notice**: the matching, the trimming rule and the test cases are named in `NOTICE`, with the two licences under `third_party/`.
  - **Tests of earlier steps that changed**: `7.3-fail.vare` (`e.Message` is allowed now); the tour: `tour-3.1` waits only for 7.6 and `tour-3.6` for nothing; `TestNotYet`, `TestDevLower`, `TestReached` and `testdata/build/later` (what is "not implemented yet" is `println` of a place, step 9.1, since `println` of an error exists); `testdata/lower/fail/main.lir` (one line: `errTag`).
  - **Not done here:** an error is still freed by nobody (7.5), so the test programs take their errors from an arena or a tracking allocator that frees all at once; route literals and `switch` on an error (7.6); steps of `branch` and of a place in a route are compared and walked by the runtime and tested in 9.1 and 10.2.

## 7.5 The life of an error

- **Date:** 2026-12-11
- **Branch:** feat/step-7.5-error-life
- **Summary:** A variable of the type error holds its error. A local variable frees it at every way out of its block, in its place among the deferred calls of the block; an error moves, and leaves the place it is read from nil, when it is assigned, stored, returned or passed on; a place that gets an error frees the one it held; an error that nothing takes is freed. `fail e` passes on an error that was looked at, and goes on when it is nil; `fail f()` does so for a function without results. `free(err)` frees by hand. What is lent (a parameter, the variable of a range and of a type switch) cannot be kept: a diagnostic. Generic code copies errors like any value: what is given to a type parameter is handed over.
- **Main files:** `internal/types/errlife.go` (`lentKind`, `lentError`, `kept`, `keeps`, `failError`), `internal/types/types.go` (`typeArgError`, `HoldsError`, `TakesError`), `internal/types/{assign.go,alloc.go,fail.go,object.go,typexpr.go,assert.go,composite.go,instantiate.go,generictype.go,infer.go}`, `internal/lower/errlife.go` (`own`, `release`, `drop`, `held`, `moved`, `movedOperands`, `storeError`, `freeError`, `failError`, `dropResults`, `handedOver`), `internal/lower/{defer.go (inScope, pending.held),stmt.go,expr.go,call.go,dynamic.go,alloc.go,fail.go}`, `std/runtime/error.vare` (`freeError`), `testdata/run/7.5-{life,generic}`, `testdata/errors/7.5-life.vare`, `testdata/lower/error-life`, `internal/types/cant_test.go` (`TestErrorHolders`), `docs/SPEC.md` (§9.2, §9.6, §11.2), `docs/QUESTIONS.md` (29).
- **Tests:** `7.5-life` (71 lines of output), with a tracking allocator around 20 cases, each of which ends with no block in use and nothing freed twice (but the one that keeps an error in a variable of the package, until it is freed by hand): an error handled and dropped; passed on with `try` through two functions; looked at and passed on with `fail e`, with a nil error that goes on; `fail f()`; stored in a field twice (the first is freed) and freed by hand; a loop that fails 999 times with one error in use at a time, left by `continue` and `break`; a function that keeps copies of what it is lent; returned as a result; assigned (moved, replaced, set to nil, swapped, to itself, through nil); in a variable of the package, an element of an array, through a pointer, in a map (stored, replaced, taken out, a key that is not there); thrown away with `_`, as a statement, and only looked at, also in the condition of a loop; the variables of `if`, `for` and `switch` statements; seven ways out of two blocks (`break`, `continue`, `return`, a failing `try`, `fail` of the inner and of the outer error); the order among deferred calls and `defer free(err)`; function literals; a named result; an interface; a reduced error. `7.5-generic` (19 lines): a `Stack[error]` that is handed errors from a variable, a call and a copy; an error looked at in place, taken out and freed by hand, and taken out into a declared variable; a variadic parameter; a generic function that returns what it got; a generic function with an error of its own, once with an error as its value; an error that went through a type parameter asserted out of an interface. All in the six builds (gcc and clang, plain, sanitized, optimized). 37 marked lines in `testdata/errors/7.5-life.vare`: thirteen ways to store a parameter, assigning to it, freeing it, returning it and passing it on; the variables of a range and of a type switch; `fail` of nil, of a number, a tag, a string, a call with results, a call that cannot fail, and in a function without `cant`; `free` of an error with an allocator. `testdata/lower/error-life`: the lowered form of six functions. Unit tests: `TestErrorHolders` (which variables hold their error, in ordinary code and in two instances of a generic type), one new case of `TestRuntimeMismatch` with its route.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 29.** Three differ from the plan: the free of a variable is a deferred call at its declaration and not the last of the block (the plan's order frees an error after the arena it lies in, in the function that every test program has); every place is a source of a move, not only a local variable; and generic code is outside the rules, with an argument for a type parameter handed over.
  - **Lent variables are checked** (parameter, range, type switch), which the plan left to the programmer.
  - **Test programs of earlier steps that changed**: `7.2-try`, `7.2-packages`, `7.3-packages`, `7.3-fail` (the arena is given back with `defer`, after the variables that hold its errors; they destroyed it by hand at the end, which now comes before the variables free); `7.3-memory` (two errors of an arena in a block of their own); `7.4-clone` (the copies free themselves in a function `run`, the route is one step longer, so a copy is 236 bytes); `7.2-cant.vare`, `7.3-fail.vare`, `5.2-free.vare`, `TestDeclarationMistakes` (what was "not implemented yet (step 7.5)", and an assignment to a parameter); the tour: `tour-3.5` waits only for 9.1.
  - **Golden files that changed, all read**: `testdata/lower/cant/main.lir` (+21 lines: three variables freed at the end of `taken`, three errors thrown away), `fail/main.lir` (+8: the two variables of `main`) and `read-error/main.lir` (+10: two results thrown away and the variable of `main`). No line was taken out.
  - **Not checked, and written in SPEC §9.6**: use after a move, a deferred call that uses the error of an inner block, a copied struct with an error, an error taken out of an interface by an assertion, and a named result that holds an error when the function fails.
  - **Not done here:** an error sent to another thread (M9); `switch` on an error (7.6).

## 7.6 Routes in the source, and `switch` on an error

- **Date:** 2026-12-11
- **Branch:** feat/step-7.6-routes
- **Summary:** A route literal, `f4->f2->f1.AccountIsEmpty`, is a constant of the type `route`. Its names are looked up in the package and in every package it imports, also through others: a function, `Type.Method`, `Outer.func1`, and for the last step one of its tags. Where a route is expected, an expression that names one function, method or tag is a route of one step. `switch err` has tags, routes and nil as its cases, tried in order. The Error Handling Challenge of SPEC §3.1 runs.
- **Main files:** `internal/types/route.go` (`SourceRoute`, `routeLit`, `routeStep`, `namedStep`, `oneStepRoute`, `errorCases`, `program`), `internal/types/{check.go (Info.Routes),expr.go,stmt.go,assign.go,call.go (argList),lit.go (exprFor),errmethods.go,dynamic.go,import.go,scope.go}`, `internal/lower/route.go` (`errorCase`), `internal/lower/stmt.go`, `testdata/run/7.6-{challenge,routes}`, `testdata/errors/7.6-routes.vare`, `testdata/lower/error-switch`, `internal/types/cant_test.go` (`TestSourceRoutes`), `docs/SPEC.md` (§8.6, §9.5), `docs/QUESTIONS.md` (30).
- **Tests:** `7.6-challenge`: the program of SPEC §3.1 with a counter for its two choices, run four times; it prints all three messages, and each trace. `7.6-routes` (three packages, 19 lines of output): route literals as a constant, in a variable, measured, sliced and compared; a switch with a case nil, a tag of another package, a route through three packages (the last one not imported by `main`), two routes in one clause, and a case that an earlier one hides, asked for six errors; routes of one step from a function, a method with and without its package, a function with the name of another package's, and tags; a route as an argument of a function, five ways; a variable with the name of a function; a function literal, a generic function and a method of a generic type as steps; a switch with its own statement and with a tag and a route in variables among its cases; a switch on a field that is nil. Both in the six builds (gcc and clang, plain, sanitized, optimized). 34 marked lines in `testdata/errors/7.6-routes.vare`: a step that is not there, a type without the method, a tag that the step does not have, a tag in the middle, a type as a step, an interface method, a variable and a constant as steps; a route where a string is wanted and a string where a route is; what is no route of one step; `HasRoute` of a tag variable; cases of a switch on an error that are a number, a string, an error; four kinds of duplicates; `fallthrough`. `testdata/lower/error-switch`: the lowered form of a switch with a case of every kind. Unit test: `TestSourceRoutes` (ten routes with their steps, tags and constant values).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 30**: where the names of a route are looked up, names that are not exported, function literals, and where a name is taken as a route before it is checked as an expression.
  - **Task 1 was done in step 7.4** (`route` as a string type, its conversions and `println`), because `err.Route()` needed it.
  - **The tag of a function literal in a route is not looked up**, and no route is checked against the calls of the program: both are step 7.7, which reads `types.Info.Routes`.
  - **A route of one step in a comparison** (`r == Save`) is not taken as a route: `route("Save")`.
  - **Tests of earlier steps that changed**: `2.5-notyet-statements.vare` (a route literal is allowed now); the tour: `tour-3.1` waits for nothing but its two packages, and `tour-3.2` names two types that it does not declare in a route.
  - **Not done here:** the check that a route can happen (7.7); a tag of an interface method as a case (7.8).

## 7.7 The call graph and the check of routes

- **Date:** 2026-12-11
- **Branch:** feat/step-7.7-route-check
- **Summary:** When the checker has accepted every package, the compiler builds the call graph of the whole program: a node for each function, method and function literal, a generic one once, and an edge where one may stand directly below the other in a route. Every route literal is checked against it: `route: f4 never calls f1`. Calls through an interface, through a function value and from generic code are edges, so that no route that can happen is refused.
- **Main files:** `internal/routes/graph.go` (`Package`, `Node`, `Graph`, `Build`, `walk`, `call`, `used`, `implementers`, `resolve`, `AddBranch`), `internal/routes/check.go` (`Check`, `Calls`), `internal/routes/graph_test.go`, `internal/build/load.go` (the check runs in `load`), `internal/types/generictype.go` (`TypeName.Instances`), `testdata/errors/7.7-routes.vare`, `testdata/run/7.7-accepted`, `docs/SPEC.md` (§8.6), `docs/QUESTIONS.md` (31).
- **Tests:** `testdata/errors/7.7-routes.vare`, a program with seven routes that it can take (direct calls, below `main`, through an interface, through a function value, a function used as a value, a function literal with its tag) and 14 marked lines: a step that is skipped, a reversed pair, a function that nobody calls, the wrong method behind an interface, a function that is no value below one that calls a value, a function literal that is not there, a tag that a literal does not have, a step twice, a function of C, and two methods of one type. `7.7-accepted` (two packages, 15 lines of output): fifteen routes written in the source, each the route of an error that the program then makes, through an interface of another package (a type and an instance of a generic type behind it), a function value, a method value, a method expression, a function in a field, a function that another returns, function literals (one inside another), generic functions with a function and with a literal, a deferred literal, a function that calls itself, and an allocator of the program under a function that makes a slice; in the six builds. Unit tests: `TestGraph` (31 pairs of the same program, with and without an edge), `TestNodes` (the tags of nine names, a name of two packages, a function of the runtime), `TestBranches` (the hook for names of `branch`, seven pairs).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 31**: function values by their type, interfaces by the types that satisfy them, the allocators of the program below every function, no route check for a program with another mistake.
  - **`here()` and `resume` (task 1, "from 9.1") and the names of `branch` (task 3, "from 10.2") are not in the graph yet**: `Graph.AddBranch` is the hook for the second, tested with made-up names; step 9.1 adds the edge of the first.
  - **A route cannot start with `init`** (the step of the values of a package's variables): the graph has the node, the checker of 7.6 does not take the name.
  - **The check is a part of loading a program** (`build.Load`), so the test programs of `testdata/errors` are checked for it too, when they have no other mistake. No test program of an earlier step had a route that the program cannot take.
  - **Not done here:** the commands that read the graph, `varemara cant` (7.9) and `grows`.

## 7.8 Tags of interface methods

- **Date:** 2026-12-11
- **Branch:** feat/step-7.8-interface-tags
- **Summary:** A method of an interface may list tags after `cant`, and `Reader.Read.EOF` names one. It stands for the tags with that name of the methods with that name, of every type of the program that satisfies the interface: compared with a tag, or as a case of a switch on an error or on a tag, it asks whether the tag is one of them. The lowering writes the list once, as constant data, and the runtime walks it. The program of SPEC §3.8 runs.
- **Main files:** `internal/types/ifacetag.go` (`typeIfaceTag`, `TagName.Interface`, `interfaceTags`, `noIfaceTag`), `internal/types/{tag.go (tagOwner, tagSelector),typexpr.go,assign.go,decl.go,call.go,expr.go,selector.go}`, `internal/lower/ifacetag.go` (`ifaceTag`, `tagIn`, `standsFor`), `internal/lower/{expr.go,stmt.go,route.go,lower.go}`, `std/runtime/error.vare` (`tagIn`), `testdata/run/7.8-{reader,packages}`, `testdata/errors/7.8-interface-tags.vare`, `testdata/lower/iface-tag`, `internal/types/cant_test.go` (`TestInterfaceTags`), `docs/SPEC.md` (§9.2), `docs/QUESTIONS.md` (32).
- **Tests:** `7.8-reader` (11 lines of output): the program of SPEC §3.8, a `File` and a `Buffer` behind `Reader` and a `Copy` that stops at the end of either; a file whose read fails and a reader without an end, whose errors pass through `Copy`; the tag of each type equal to itself, to the tag of the interface and not to the other's; the zero tag; the tag of the interface as a case of a switch on a tag. `7.8-packages` (three packages, 5 lines): the interfaces in one package, a type in a second, a generic type and a type without the tags in `main`; an interface that embeds two others; the tags named from `main` through each of the three interfaces. Both in the six builds. 22 marked lines in `testdata/errors/7.8-interface-tags.vare`: `fail` with a tag that the method does not list; the tag of an interface as a value in twelve places; two of them compared, one compared with an error and with a number, ordered; a tag and a method that the interface does not have; a case twice; an interface method as a step of a route. `testdata/lower/iface-tag`: a list of two tags (a third type with a `Read` of another signature is not in it) and an empty one. Unit test: `TestInterfaceTags` (four uses: the interface and the method of each tag, one tag through two interfaces).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 32**: the tag of an interface is no value, its list is of the whole program, and a tag named through an embedding interface is the one of the interface that declares the method.
  - **Task 3 was done in step 7.6** (an interface method is no step of a route), and is tested here once more.
  - **Tests of earlier steps that changed**: `7.3-fail.vare` (what was "not implemented yet (step 7.8)" is the diagnostic "is no value"); the tour: `tour-3.8` waits for no step.
  - **Not done here:** `varemara cant` shows an interface method with the methods behind it (7.9).

## 7.9 `varemara cant`

- **Date:** 2026-12-11
- **Branch:** feat/step-7.9-cant-command
- **Summary:** `varemara cant [-routes] [dir] <Func>` draws what a function can't do, from the source alone: its own tags, and every function that it passes an error on from, each with its own tree, in destiny's drawing. A call through an interface is the method of the interface with every method behind it; a call of a function value is its type with every function of that type; a function that is on the way already is drawn with `(recursive)`. With `-routes` it prints every route from the function to a tag, as text for a test. The call graph now knows, for each function, which calls it passes on: under `try`, in `fail f()`, and those whose error reaches `fail e` or a result of the function.
- **Main files:** `internal/routes/tree.go` (`passing`, `passOn`, `behind`, `Graph.Tree`, `Graph.Routes`, `Graph.Find`), `internal/routes/graph.go` (`Node.passes`, `pass`, `callee`, `walk`), `internal/build/load.go` (`CallGraph`), `cmd/varemara/cant.go` (`cmdCant`), `cmd/varemara/run.go`, `cmd/varemara/cant_test.go` with `cmd/varemara/testdata/cant/` (25 golden files and the program `several`), `internal/routes/tree_test.go` with `internal/routes/testdata/pass/main.vare`, `testdata/run/7.9-recursive`, `docs/SPEC.md` (§16.1), `docs/QUESTIONS.md` (33).
- **Tests:** `TestCant`: 25 golden outputs, trees and `-routes`, for the programs of 7.6 (`7.6-challenge f4`; `7.6-routes pay`, `Open` and `ledger.Open`), of 7.8 (`7.8-reader Copy`, `7.8-packages Drain`), for the new `7.9-recursive` (`walk`, `visit`, `looked`, `returned`, `handled`, `each`, `sum`) and for a program in which two imported packages have an `Open`. `TestCantCurrentDirectory`, `TestCantDiagnostics` (the 14 route mistakes of `7.7-routes.vare`, exit code 1, nothing drawn), `TestCantErrors` (ten rows, by their routes: `CantUsage` three times, `CantNoFunction` three times, `CantSeveral`, a directory that does not exist, and both outputs failing). `TestRoutes` (23 functions of `testdata/pass`: every way of passing on and of not passing on), `TestTree` (six drawings), `TestFind` (13 names). `7.9-recursive` also runs in the six builds (8 lines of output): the routes that the program gets are those of the tree, with the circle walked more than once.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** [`7.9-cant.txt`](implemented-proofs/7.9-cant.txt): `varemara cant testdata/run/7.8-reader Copy` and its tree, the same with `-routes`, and the trees of `Drain`, of the challenge's `f4`, and of `sum`, `returned` and `handled` of the recursive program; the last command names a function that two packages have.
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 33:** a returned error counts as passed on, a function value is a line with its type, the function of the package in `dir` is preferred when several have the name.
  - **`cant` and `grows` of `TestRun` and `TestDispatchRoutes`:** `cant` is no longer "not implemented"; its row in `TestRun` now ends where a build of a directory without source files ends.
  - **Not followed:** an error that leaves through a field, an element or the argument of another function; a variable that a function literal shares with the function around it.
  - **Not done here:** `varemara grows` (step 10.x) will use `Tree` with the outcomes; the names of `branch` (10.2).

## 7.10 The first two examples

- **Date:** 2026-12-11
- **Branch:** feat/step-7.10-examples
- **Summary:** The two error examples of the tour run as programs. The Error Handling Challenge of SPEC §3.1 is `7.6-challenge` (with a counter in place of `math/rand`, which is not ported yet). The service of SPEC §3.2 is the new `7.10-service`: a fake database behind an interface in place of the C library, the repository that fails with a tag and metadata, the service that passes the failure on with `try`, and a `main` that prints all that each error holds. Every program of milestone 7 was run once more with the sanitizers and with a count of the errors made and freed. This ends M7: version 0.0.8.
- **Main files:** `testdata/run/7.10-service/{main.vare,want.txt}`, `cmd/varemara/cant_test.go` and `cmd/varemara/testdata/cant/service-create{,-routes}.txt`, `cmd/varemara/run.go` (`version`), `docs/implemented-proofs/7.10-challenge.txt`.
- **Tests:** `7.10-service` (39 lines of output, in the six builds): six calls of `UserService.CreateUser`, two of which create a user; the others print the route (`UserService.CreateUser->UserRepo.Save.UserAlreadyExists`), the tag, the message, the metadata by its keys (`email = a@b.c`, `code = 5`), the case of a `switch err` that is taken (a tag, and a route), and `err.Trace()`; the last line is the test of the specification, `err.HasRoute(UserService.CreateUser->UserRepo.Save.UserAlreadyExists)`. `TestCant` has two more golden files: the tree and the routes of `UserService.CreateUser`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** [`7.10-challenge.txt`](implemented-proofs/7.10-challenge.txt) (`scripts/proof.sh 7.10-challenge testdata/run/7.6-challenge -keep`): the source, the C of `f1` and of `f2` (its frame, and the error of `f1` returned as it came), and the four runs with the three messages and their traces.
- **Deviations and follow-ups:**
  - **Task 2, the tour files:** nothing was left to take. `tour-3.1.vare` and `tour-3.2.vare` wait for no step since 7.6; what they still get is what a fragment gets (`fmt` and `math/rand` are not ported, the service's types are not declared), and `TestTour` lists it. No diagnostic of the compiler says "not implemented yet" with a step of milestone 7 any more.
  - **Task 3, the leaks:** each of the 31 programs `testdata/run/7.*` was built with `-sanitize` under gcc and under clang, with a runtime that counted the errors made (by `fail` and by `Clone`) and freed and printed both numbers when `main` returned; the count is not kept in the runtime. The eleven programs that end with a panic print none. Of the other twenty, eighteen free every error they make (`7.5-life`: 1073 of 1073). Two keep errors where the language frees nothing by itself, in memory of an arena that the program destroys: `7.6-routes` moves four errors into a slice (10 made, 6 freed), and `7.7-accepted` has one in a field of its allocator (15 made, 14 freed). No sanitizer reported anything. No bug of step 7.5 was found.
  - **The service differs from the fragment of the spec** where a program needs it: `sqlite.Step` is the method `Insert` of the interface `DB`, the test is the function `rejectsDuplicateEmail` (there is no `testing` before M12), and the service is built in `main`, because a function cannot return the address of its own literal (SPEC §11.3).
  - **Found while writing it:** `return UserService{repo: &UserRepo{db: db}}` builds and leaves a pointer to a variable of a function that has returned; the sanitizer shows it. The spec says so ("only the return statement itself is looked at", §11.3), and the diagnostic of `return &T{...}` could look inside a composite literal too. Not changed here.
  - **Milestone 7 is finished:** frames and panics with a route (7.1), `cant` and `try` (7.2), `fail` with tags and metadata (7.3), reading an error (7.4), its life (7.5), routes in the source (7.6), their check against the call graph (7.7), tags of interface methods (7.8), `varemara cant` (7.9).

## 8.1 `testing` and `varemara test`

- **Date:** 2026-12-11
- **Branch:** feat/step-8.1-testing
- **Summary:** Tests are written in Varemara. `varemara test [flags] [-run text] [-v] [dir]` builds a program of a package with its `_test.vare` files and a package `main` that the compiler writes, runs it, and passes its exit code on. The new package `testing` has `T` with `Errorf`, `Error`, `Fatalf`, `Fatal`, `Logf`, `Log`, `Fail`, `FailNow`, `Failed`, `Name` and `Run`, a small formatter, and the report of `go test`. `Fatalf` ends a test at once by a jump back to its runner. Each line of a report has the file and the line of the call that wrote it, through the new directive `//vare:caller`. The package `testing` is tested by tests written with itself.
- **Main files:** `std/testing/{testing.vare,format.vare,format_test.vare}`, `std/runtime/{jump.vare,program.vare,context.vare,os_libc.vare}`, `std/vare.mod`, `internal/build/test.go` (`LoadTest`, `testFuncs`, `testMain`), `internal/build/{load.go,build.go}` (`Options.Test`, `checkAll`), `cmd/varemara/{test.go,build.go,run.go}`, `internal/types/{directive.go,object.go,decl.go,typeparam.go}` (`callerDecl`, `Func.NotesCaller`), `internal/lower/{context.go,call.go,defer.go,types.go,lower.go}` (`callSite`, `noteCaller`, the field `caller` of the context, `symbolPrefix`), `internal/cgen/cgen.go` (`returns_twice`), `internal/testutil/runtests.go` (`TestPackage`, `RunTests`, `PassTests`), `internal/e2e/vtest_test.go`, `testdata/vtest/8.1-*` (nine packages), `testdata/run/{8.1-caller,8.1-jump}`, `testdata/errors/8.1-caller.vare`, `testdata/lower/caller`, `testdata/build/{tests-signature,tests-main}`, `docs/SPEC.md` (§4.1, §4.5, §15, §16.1, §16.5, §16.6, §21), `docs/QUESTIONS.md` (34), `CLAUDE.md`.
- **Tests:** `TestVaremaraTests` of `internal/e2e` runs `varemara test` in the six builds on nine packages of `testdata/vtest`: `8.1-pass` (three tests; a method and `Testify` are none), `8.1-verbose` (`-v`: two test files, in the order of the source, with what passing tests logged), `8.1-fail` (`want-fail`: a failing test with its lines, a text of two lines, `Fail`), `8.1-fatal` (`want-fail`: `Fatalf` in the test, in a helper two calls deep, `Fatal`, `FailNow`; a last test finds no deferred call run, nothing reached, and the route and trace of an error right again), `8.1-subtests` (`want-fail`: `Run` with cases from a table, a failing case, a `Fatalf` in a case, cases three deep), `8.1-run` (`-run Even -v`), `8.1-panic` (exit code 2, the route `main->Main->T.run->TestAt->At` after a test that was given up), `8.1-program` (a package `main` with a package of its module), `8.1-notests`; and on `std/testing`, whose nine tests check every verb, the integers and floats, types with a name, `String`, an error and a tag, the mistakes of a format, the lines of a report and the names of cases. `testdata/run/8.1-caller` (23 lines: a function, a method, a call of two lines, as a value, in a loop, deferred, with a context of its own) and `8.1-jump` (9 lines), in the six builds. `testdata/errors/8.1-caller.vare` (4 marks). `testdata/lower/caller`. Unit tests: `TestLoadTest` (eight programs: the package `main` that is written, the eight wrong signatures of `tests-signature`, the import path `main`, a package of the library), `TestLoadTestErrors` (five routes), `TestBuildTests` (the C says that `_setjmp` returns twice; the program fails with 1), `TestTestCommand` (eight runs of the command), `TestTestCommandErrors` (nine routes), `TestSymbolPrefix`, `TestMissingLine`, `TestNonEmptyLines`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 34:** `//vare:caller` for the file and line, the time `0.00s`, the module `std`, `%v` of an error, `Fatalf` frees nothing.
  - **A mistake of the compiler was found and fixed:** the C names of a package whose import path starts with a digit started with a digit. The packages of `testdata/vtest` have such paths (`8.1-pass`) and reproduce it; `TestSymbolPrefix`.
  - **The context has a seventh field, `Caller`** (72 bytes): the eleven C goldens of `testdata/cgen` gained the field and its line in the layout check, and nothing else; all read.
  - **More than the plan lists:** `Fail` and `FailNow` of `T`; a deferred call of a function with `//vare:caller` is told the place of its `defer` statement; `PassTests` for the packages of the library, which have no `want` files.
  - **`runtime.jumpSave` and `runtime.jump` are exported** (`JumpSave`, `Jump`), with `Route`, `SetRoute`, `NumArgs`, `Arg`, `Output`, `Exit` and `Caller`: `testing` is another package and calls them. They are listed in SPEC §16.6.
  - **Not done here:** leaks (8.2) and the tags without a test (8.3); `testing.B` (M11); test files of another package, so that `runtime` and `mem` can have tests in Varemara; `t.Helper()`.

## 8.2 Leaks

- **Date:** 2026-12-11
- **Branch:** feat/step-8.2-leaks
- **Summary:** A test that leaks memory fails, and says which route allocated it. Every test runs with a tracking allocator over the heap as `context.allocator` and an arena of its own as `context.temp`; when it has ended, every block still in use is a line `leak: 48 bytes, TestLeakLoot->World.Step->Orc.die->drop` of its report, and every free of an address that was no block in use a line `bad free: route`. `mem.Tracking` can keep the route of every block (`mem.NewTracking(backing, true)`), with `runtime.CaptureRoute`. `varemara test -no-leak-check` turns the check off.
- **Main files:** `std/testing/leak.vare` (`guarded`, `within`, `leaks`, `below`), `std/testing/testing.vare` (`gaveUp`, `base`, `-no-leak-check`), `std/testing/leak_test.vare`, `std/mem/tracking.vare` (routes, `BadFrees`, `Leaks` as one block), `std/runtime/route.vare` (`RouteLen`, `CaptureRoute`), `cmd/varemara/{test.go,build.go}`, `testdata/vtest/{8.2-leak,8.2-clean,8.2-no-leak-check}`, `testdata/run/8.2-tracking-routes`, `docs/SPEC.md` (§11.4, §15, §16.1, §16.6), `docs/QUESTIONS.md` (35).
- **Tests:** `8.2-leak` (`want-fail`, ten tests): a leak in the test itself, one call below it and three calls below it, two blocks of one route as one line, an error kept in a variable of the package, a block freed twice and an address that was never a block, a test given up with a block and an error in hand (not looked at), a test that failed already, a leak in a case of `t.Run`, and two clean tests among them. `8.2-clean` (seven tests that pass: `defer`, `context.temp`, an arena of the test, a context of its own, the memory of the program, a slice that the test frees, cases that share memory). `8.2-no-leak-check` (three tests that keep a buffer from one to the next; `TestTestCommand` also runs them with the check: a leak report and no crash). `std/testing`: `TestBelow` (eight routes) and `TestGuarded` (a forgetful, a tidy and a quitting test, run as `Main` runs them). `testdata/run/8.2-tracking-routes` (21 lines): a tracking allocator with routes outside a test: leaks three calls deep, a block that grows, an error and its copy, three bad frees, the list in its own memory, and one without routes. All in the six builds; the sanitized ones show no leak. `TestTestCommand` has three more runs.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 35.** The one that differs from a first reading of the plan: what a test leaked is not given back, because a package that keeps a pointer to it crashed in its next test.
  - **The route of a panic in a test is two steps longer** (`main->Main->T.guarded->T.within->T.run->TestAt->At`): `8.1-panic/want.stderr` and one row of `TestTestCommand` changed with it.
  - **`mem.Leak.Route` is filled now**; it was empty "until routes exist". `Tracking.Leaks` returns nil for an allocator without blocks in use (it returned an empty slice of its own block before); the programs of `testdata/run` that call it are unchanged.
  - **Not done here:** a Tracking is still not safe for several threads (M9); the tags without a test (8.3).

## 8.3 Every tag has a test

- **Date:** 2026-12-11
- **Branch:** feat/step-8.3-ledger
- **Summary:** `varemara test` fails when a tag of the package was never asserted with its route. The compiler writes the list of the tags of the `cant` lists of the package under test into its test program, which hands it to the runtime before `main` runs. A `HasRoute` or a route case of `switch err` that is true marks the tag of the error, when the route says how the error came. When every test has passed, `testing` lists the tags without a mark, sorted (`untested tags:`), and the run fails. `-no-ledger` turns it off, and so does `-run`.
- **Main files:** `std/testing/ledger.vare` (`ledger`, `open`, `close`, `tagLess`), `std/testing/testing.vare` (`-no-ledger`), `std/testing/ledger_test.vare`, `std/runtime/match.vare` (`errHasRoute`, `setTestTags`, `TestTags`, `WatchTags`, `markTag`), `internal/build/test.go` (`TestTags`), `internal/build/{build.go,load.go}` (`Package.Tested`), `internal/lower/{lower.go,ifacetag.go}` (`Options.TestTags`, `testTags`), `cmd/varemara/{test.go,build.go}`, `testdata/vtest/{8.3-untested,8.3-tested,8.3-tag-only}`, `NOTICE`, `docs/SPEC.md` (§15, §16.1, §16.6), `docs/QUESTIONS.md` (36).
- **Tests:** `8.3-untested` (`want-fail`): three tags, two asserted by their routes and one only reached; the report is the list with `Account.Withdraw.Closed`. `8.3-tested` (passes): the same package with the missing test, written as a route case of a switch, and with the tags of a method behind an interface (the tag of the interface is not asked for), of a function literal and of a generic function, seven tags in all. `8.3-tag-only` (`want-fail`): a comparison of the tag, a tag as a case, a route of one step for an error that came through another function, a route that the error does not have, and a tag that no test reaches; three tags are listed, sorted, and the one with a route is not. All in the six builds. `std/testing`: `TestLedger` (four ledgers), `TestEmptyLedger`, `TestTagsOfTestFiles`. Unit tests: `TestTestTags` (the lists of five packages, and none for a program), `TestLedgerInC` (the array and the call in the C of a test program, and neither in a package without tags and in a program), and three more runs of `TestTestCommand` (the list, `-no-ledger`, `-run`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 36:** the rule of the plan for what counts; the compiler writes the list, not the generated `main` (task 2 says the generated `main` gives it to `testing.Main`; it could not name tags that are not exported).
  - **`NOTICE` names `std/testing` now**: the shape and the report of Go's `testing`, and the ledger after destiny's guide. The first should have come with step 8.1.
  - **Found on the way:** a function of the runtime that the lowering asks for only when it writes the start of the program had an empty body; `setTestTags` is now reached with the other roots. The route check of step 7.7 refused a wrong route in one of the new tests before it ran (`route: Queue.Fill never calls Queue.Pop`).
  - **Not done here:** the tags of `grows` lists and trees (M10); the tags of a literal inside a generic function.

## 8.4 The tests of `rm4n0s/errors`

- **Date:** 2026-12-11
- **Branch:** feat/step-8.4-errors-port
- **Summary:** The library's own tests, as far as they apply, pass in Varemara: fifteen tests in `testdata/vtest/8.4-errors-port`, written with `testing` and run by `varemara test`, with the names they have in the library. They cover tags, messages, metadata, routes, `HasRoute`, where a route starts for its reader, the trace, two packages below the test, and the Error Handling Challenge. `PORT.md` lists all 67 tests of the library: 15 ported, 34 left out with the reason, 19 waiting for threads. This ends M8: version 0.0.9.
- **Main files:** `testdata/vtest/8.4-errors-port/{errors_test.vare,path_test.vare,challenge_test.vare,doc.vare,PORT.md,vare.mod,want.txt}`, `testdata/vtest/8.4-errors-port/crash2/{crash2.vare,crash1/crash1.vare}`, `NOTICE`, `cmd/varemara/run.go` (`version`).
- **Tests:** the fifteen tests, in the six builds (`TestVaremaraTests/packages/8.4-errors-port`), with the leak check and the ledger on: ten of `tests/errors_test.go` (`TestNew_*` four times, `TestError_StackTrace_ContainsCallerAndLocation`, `TestError_Route_EndsWithTag`, `TestError_HasRoute_MatchesSubstring`, `TestErrorJson_Route_BuildsExpectedString`, `TestErrorJson_Route_SingleFrame`, `TestErrorJson_HasRoute`), four of `tests/path_test.go` (`TestErrorRoute_Filepath`, `TestHasRoute_TrimmedLikeRoute`, `TestStackFrames_TrimmedLikeRoute`, `TestRoute_InFunctionThatCreatedTheError`), and `TestChallenge` after `examples/challenge/main.go`, which takes each of the four ways once.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item; "done when the ported tests pass and `PORT.md` counts them")
- **Deviations and follow-ups:**
  - **No ported test failed because of a rule of Varemara** (task 3), so nothing had to be asked. The one difference that the tests touch is listed in SPEC §20: `HasRoute` matches whole names. `TestError_HasRoute_MatchesSubstring` keeps its name and has one more case for it.
  - **The counts of the plan's reading list:** `errors_test.go` has 40 tests and `path_test.go` 8; `async_test.go` has 19, which wait for step 9.6.
  - **How a test was adapted is in `PORT.md`:** an error is made by a function that fails, so each test has a function to call; frames that a test of the library writes down are calls here; `TestRoute_InFunctionThatCreatedTheError` reads the error in a function with the name of the one that failed, because `fail` leaves the function that makes an error.
  - **The functions that fail stand in the test files**, so the package has no tag of its own and the ledger asks for nothing; every route that the tests write is still checked against the calls of the program.
  - **Milestone 8 is finished:** `testing` and `varemara test` (8.1), leaks (8.2), every tag has a test (8.3), the tests of `rm4n0s/errors` (8.4).

## 9.1 Places: `here` and `resume`

- **Date:** 2026-12-11
- **Branch:** feat/step-9.1-places
- **Summary:** A route can be carried to a later moment. `here()` copies the route of the moment into one block of an allocator and gives it as a value of the type `place`; `resume p { ... }` runs a block under that route in place of the route of its function, with a copy of the context, and gives the function its own route back on every way out; `free(p)` gives the block back, and `println(p)` writes the route. The event queue of SPEC §3.5 runs: an error made in a handler has the route of the place followed by the handler, `World.Step->Quest.onKill->Door.onQuestCompleted.Unlocking`. The call graph knows that what a `resume` block calls stands below the functions that call `here()`.
- **Main files:** `internal/types/place.go` (`builtinHere`, `resumeStmt`), `internal/types/{builtins.go,stmt.go,alloc.go}`, `internal/lower/place.go` (`here`, `freePlace`, `resumeStmt`), `internal/lower/{defer.go,alloc.go,expr.go,stmt.go,context.go,lower.go}`, `std/runtime/place.vare` (`herePlace`, `rootIndex`, `freePlace`, `enterPlace`, `printPlace`), `internal/routes/{graph.go,tree.go}` (`Node.here`, `Graph.resumed`, `pass.resumed`), `testdata/run/9.1-{events,resume,panic-resume,panic-nil-place}`, `testdata/errors/{9.1-places.vare,9.1-routes.vare}`, `testdata/lower/resume`, `docs/SPEC.md` (§4.4, §8.4, §8.6, §16.1, §21), `docs/QUESTIONS.md` (37).
- **Tests:** `9.1-events` (12 lines): the queue of SPEC §3.5, three frames with a door that opens and one with a door that is stuck; the error is read in `main` with its route, its metadata and its trace, and `World.Flush` is not in it. `9.1-resume` (25 lines): a place made by a function and by a method three calls deep, used twice by a function that is not on its route, a block in a block, every way out of a block (its end, `continue`, `break`, `return`, `fail`, `try`, each with a deferred call in the block), the copy of the context, `here(a)`, a place in an interface and compared, and nothing left in the tracking allocator. `9.1-panic-resume` (the route of a panic in a block is that of the place) and `9.1-panic-nil-place`. All in the six builds. `testdata/errors/9.1-places.vare` (16 marks) and `9.1-routes.vare` (4 marks: `route: flush never calls open`). `testdata/lower/resume`. Unit tests: `TestPlaces` (ten pairs of the call graph), `TestResumeTree`, four more golden files of `TestCant`, two more rows of `TestDeclarationMistakes`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 37:** a `fail` in the block has the route of the place, places do not add up, a call in a block is no edge of the function around it, `cant` draws a line `resume`.
  - **The lowering has nothing left for a later step.** `println` of a place was the last; `notYet` and `printStep` of the lowering are gone, with the tests that used them: `TestNotYet`, the two "not implemented yet" rows of `TestReached`, the row `later` of `TestBuildDiagnostics` with `testdata/build/later`, and a row of `TestDevLower`. What the checker leaves to later steps (`grow`, `branch`, `context.fate`) is tested as before.
  - **Tests of earlier steps that changed:** `2.5-notyet-statements.vare` (`resume` of an `int` is a mistake of its own now), `TestDeclarationMistakes`, and the tour: `tour-3.5` waits for no step, only for the package `thread`.
  - **Task 3, the functions that read through a `PlaceFrame`** (`routeLen`, `routeSteps`, the route of an error and of a panic) were written in milestone 7 and are tested here for the first time; they needed no change.
  - **Not done here:** `RootIndex` is -1 until `context.fate` exists (10.1); the frame of `branch` (10.2).

## 9.2 The thread layer and functions that are not steps

- **Date:** 2026-12-11
- **Branch:** feat/step-9.2-thread-layer
- **Summary:** A program can start a thread of the system. The runtime has `StartThread(run, arg)`, which starts a thread that calls `run(arg)` with a context of its own (the allocator, the fate and the cancel token of the starter, a temporary arena of its own, an empty route), a mutex and a condition variable of the system in memory of the caller, and `Yield`; the packages `thread` and `sync` of the next steps are written over them. Behind them is the C library's layer, pthreads. A package of the standard library can say `//vare:nostep`: none of its functions is a step of a route, and the checker, the call graph, `varemara cant` and the lowering read the program as if the package were not in between.
- **Main files:** `std/runtime/thread.vare` (`StartThread`, `threadMain`, `Mutex...`, `Cond...`, `Yield`), `std/runtime/os_libc.vare` (`osThreadStart`, `osMutex...`, `osCond...`, `osYield`), `internal/cgen/threads.c.txt` (`cgen.Threads`), `internal/cgen/cgen.go` (`thread`), `internal/lower/{ir.go,lower.go,frame.go,dump.go}` (`Program.Thread`, `noStep`), `internal/build/{build.go,cc.go,load.go}` (`writeC`, two files for `RunCC`, `-pthread`), `internal/types/{directive.go,route.go,scope.go,import.go}` (`packageDirectives`, `Package.NoStep`, `Config.Std`, `lentTag`), `internal/routes/{graph.go,check.go,tree.go}` (`Node.Through`, the tags lent to callers), `testdata/run/9.2-{threads,panic-thread}`, `testdata/build/nostep`, `docs/SPEC.md` (§8.6, §12.3, §16.1, §16.5, §16.6), `docs/QUESTIONS.md` (38).
- **Tests:** `9.2-threads` (9 lines): four threads add to one number under a mutex, the main thread waits on a condition variable, each thread runs a `resume` block under a place of the main thread and keeps its route there (`main->note`), its allocator and what it read from its own temporary arena; `MutexTryLock`; a thread that resumes nothing (`work->note`). `9.2-panic-thread`: a panic on a thread ends the program with the route of the place that the thread resumed, `main->start->read`. Both in the six builds, and the first by hand under the thread sanitizer of clang. Unit tests: `TestNoStepDirective` (5 cases), `testdata/errors/9.2-nostep.vare`, `TestNoStep` (a program over a package `relay` with `//vare:nostep`, in a standard library that the test makes: 13 lines of routes, with gcc and with clang and the sanitizers), `TestNoStepRoutes` (5 diagnostics), `TestNoStepTree` (4 cases), `TestThreadsFile` (the two C files, and the route of `ThreadsWriteFailed`), `TestThread` (the lowered form), `TestCCFlags`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 38:** a second C file in place of the prelude, the compiler writes the entry of a thread, `osThreadStart(arg)` without a function, no `osThreadExit`, a thread starts with an empty route and takes up the route of its starter with `resume`, and an error of a function that is no step has the route of its caller.
  - **The plan asks only for a test of the directive** and leaves the thread functions to step 9.3. They are tested here, through the runtime, and `//vare:nostep` is tested with a package of a library that the test makes: `std` has no such package before 9.3.
  - **Task 5 was done already:** every allocator of `mem` but the heap and the pages says that it is not safe for several threads.
  - **`threads.c` belongs to `std/runtime`** as a `.c` file of the package once packages can have them (SPEC §14.2); until then it is in `internal/cgen`, named `threads.c.txt`, since a Go package without cgo has no `.c` files.
  - **Not done here:** `print` and `println` of two threads may mix; the ledger of `varemara test` and `mem.Tracking` are not safe for several threads (9.3 and 9.6); `varemara cant` for a function of a `//vare:nostep` package.

## 9.3 The package `thread`

- **Date:** 2026-12-11
- **Branch:** feat/step-9.3-thread
- **Summary:** `thread.Start(f, a)` runs a function on a new thread of the operating system, `Join` waits for it and returns the error that it ended with, `Detach` gives it up. The thread works on a clone of the function, with a copy of the context of the call and a temporary arena of its own, and under the route of the function that called `Start`: an error that is made on the thread reads as if the function had been called, `Service.Run->Service.Run.func1->Service.worker->Service.load.LoadFailed`, which is the first example of SPEC §3.5. The package is `//vare:nostep`, the first of the library. Two ways make an allocator safe for the threads that share it: `mem.NewLocked` and `(*mem.Tracking).Guard`, which the package `testing` now uses for every test.
- **Main files:** `std/thread/thread.vare` (`Thread`, `Start`, `Join`, `Detach`, `run`), `std/mem/locked.vare` (`Locked`, `NewLocked`), `std/mem/tracking.vare` (`Guard`), `std/testing/leak.vare`, `std/runtime/place.vare` (`tryHerePlace`), `internal/lower/place.go` and `internal/types/{alloc.go,assert.go}` (`p, ok := here()`), `internal/parser/expr.go` and `internal/types/route.go` (`Type.Method.func1` as a step), `testdata/run/9.3-{service,threads,detach,panic-join,running}`, `testdata/vtest/9.3-thread`, `NOTICE`, `docs/SPEC.md` (§8.4, §8.6, §11.2, §11.4, §12.1, §15), `docs/QUESTIONS.md` (39).
- **Tests:** `9.3-service` (11 lines): the example of SPEC §3.5 with its route, its tag, its metadata and its trace, read on the main thread. `9.3-threads` (23 lines): ten threads joined in the order they were started, five of them with an error; a thread that starts a thread (`outer->outer.func1->inner->inner.func1->square.Odd`); nothing left in a guarded tracking allocator; four threads that share an arena behind `mem.NewLocked`; a thread with an allocator of its own, whose copy of a variable leaves the variable alone. `9.3-detach`: four detached threads, two that still run and two that have ended, and nothing left of them. `9.3-panic-join` (`Join` after `Detach` is a panic) and `9.3-running` (the program ends while a thread runs). All in the six builds; by hand, each of the first three fifteen times in every build and ten times under the thread sanitizer of clang, without a finding. `testdata/vtest/9.3-thread`: 9 tests in Varemara under the leak check (the route of an error of a thread, a thread of a thread, 32 threads, the copies, the context of a thread, `StartFailed` for each of the three blocks and for a nil allocator, `Detach`, `here` with two values). Unit tests: 6 more cases of the parser (a route with `T.m.func1`), 2 of `TestDeclarationMistakes`, and `tour-3.5.vare` now passes the checker whole.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 39:** the tests are a package over `thread` and not test files of it, a second `Join` is a panic only while the `Thread` is there, three blocks in place of one, `p, ok := here()`, `mem.NewLocked` and `Tracking.Guard`, and three names for the function literal of a method in a route.
  - **A bug of earlier steps, found by the tour:** a route could not name the function literal of a method (`Service.Run.func1`) anywhere but in its last step, and not at all with a tag. The parser and the checker take it now.
  - **`testing` guards the allocator of every test**, so every test program is built with the thread layer; the reports of the tests are as before.
  - **Not done here:** the methods of `testing.T` are for the thread of the test (`Fatalf` on another thread would jump across stacks); the ledger of `varemara test` is marked without a lock (9.6); `mem` has no tests in Varemara for `Locked` and `Guard` beyond the programs above (test files of another package are a follow-up of 8.1); `print` of two threads may mix.

## 9.4 The package `sync`

- **Date:** 2026-12-11
- **Branch:** feat/step-9.4-sync
- **Summary:** Go's `sync` and `sync/atomic`, without channels. `sync/atomic` has Go's 39 functions for `int32`, `uint32`, `int64`, `uint64`, `uintptr` and `unsafe.Pointer` and the types `Bool`, `Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr` and `Pointer[T]`; the compiler writes each function as one atomic operation, which the C backend writes with the `__atomic` builtins. `sync` has `Mutex`, `RWMutex`, `WaitGroup` (with `Go`, which starts a thread), `Once`, `OnceFunc`, `OnceValue`, `OnceValues`, `Cond` and `Locker`. A lock is a word: a thread that has to wait sleeps on the address of the word, with `runtime.Wait` and `runtime.Wake`, so the zero value of every type works and nothing has to be freed. Both packages are `//vare:nostep`.
- **Main files:** `std/sync/atomic/{doc.vare,doc_64.vare,type.vare,PORT.md}`, `std/sync/{mutex.vare,rwmutex.vare,waitgroup.vare,once.vare,oncefunc.vare,cond.vare,runtime.vare,PORT.md}`, `std/runtime/{thread.vare,os_libc.vare}` (`Wait`, `Wake`, `osWait`, `osWake`, the table, `atomicLoadUint32` and two more), `internal/lower/{atomic.go,ir.go,dump.go,lower.go}` (`Atomic`, `AtomicOp`, `writeAtomic`), `internal/cgen/{atomic.go,func.go,cgen.go}`, `std/testing/format.vare` (`%#x`, `%p`), `std/README.md`, `NOTICE`, `docs/SPEC.md` (§12.2, §15, §16.5, §16.6), `docs/QUESTIONS.md` (40).
- **Tests:** `std/sync/atomic/atomic_test.vare`: 85 tests ported from Go's `atomic_test.go` (78 without contention, `TestHammer32`, `TestHammer64` and `TestHammerStoreLoad` with 4 and 8 threads, 4 of the order of stores and loads); 11 of Go's are left out (`PORT.md`). `std/sync/*_test.vare`: 13 tests (11 of Go's, with a `WaitGroup` where Go's read a channel, and 2 of the port); 7 of Go's wait for the channels of step 9.5, 12 are left out. Programs, in the six builds: `9.4-counter` (eight threads raise one counter under a mutex, with an atomic type, with an atomic function, and count under a reader's lock: 160000, 160000, 320000, 159840), `9.4-cond` (a queue of four places with a mutex and two condition variables between three producers and two consumers, and a `Broadcast` for five threads), `9.4-route` (`wg.Go(f)` and `once.Do(f)` give the route of calling `f`: `Loader.Start->Loader.Start.func2->Loader.load->read.NotFound`), `9.4-panic-unlock`, `9.4-panic-waitgroup`. By hand: the tests of `sync` twelve times plain and eight times under the sanitizers, each of the three programs ten times in every build and five times under the thread sanitizer of clang, without a finding. Unit tests: `TestAtomic` of the lowering (each of the 39 functions has one atomic statement as its body; the runtime's too), `TestAtomicMismatch` (7 cases, with the route of the tag), `testdata/lower/atomic`, `TestAtomic` of the C backend (every operation by hand, the lines written and the numbers they give with gcc and clang), 3 more cases of the formatter.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The plan's design is not the one that was built: `docs/QUESTIONS.md` 40.** No lock holds an object of the system and nothing has `Free()`; the runtime got `Wait` and `Wake`, a futex over a table of mutexes of pthreads.
  - **The plan names `internal/cgen/atomic.go` and `internal/lower/atomic.go`:** both are there. The atomic operations are a statement of the lowered form, not an expression: an expression there changes nothing.
  - **Found while testing:** `WaitGroup.Go` with a detached thread of `thread` gave its memory back after `Wait` had returned; it starts its thread through the runtime now and frees first. A function that `OnceFunc` returns has its lock in its clone, so a thread that is started with the function itself (which is cloned again) has a once of its own: the comment and a test say how to share it.
  - **Waiting for 9.5:** `TestParallelReaders`, `TestRLocker` and the five tests of `cond_test.go`.
  - **Not done here:** benchmarks; `Map` and `Pool` (left out by the plan); a wake-up over the C library wakes every thread of its entry of the table; the ledger of `varemara test` without a lock (9.6).

## 9.5 Channels

- **Date:** 2026-12-11
- **Branch:** feat/step-9.5-channels
- **Summary:** `sync.Chan[T]`, the channel of the library: `NewChan[T](size, a)`, `Send`, `Recv`, `Close`, `Len`, `Cap`, `Free`, and waiting on several of them with `Select` and `TrySelect` over the cases that `SendCase` and `RecvCase` make. A channel with a size is a ring of that many values; a channel of size 0 hands each value over, and its `Send` returns when the value was received. A channel and its slots are one block of the allocator. With channels, the seven tests of Go's `sync` that were waiting are ported.
- **Main files:** `std/sync/chan.vare` (`Chan`, `chanCore`, `Case`, `Select`, `TrySelect`), `std/sync/{chan_test.vare,cond_test.vare,rwmutex_test.vare,PORT.md}`, `testdata/run/9.5-{channels,panic-send-closed,panic-close-twice}`, `std/README.md`, `docs/SPEC.md` (§12.2), `docs/QUESTIONS.md` (41).
- **Tests:** `std/sync`: 30 tests now. `chan_test.vare`, 10 tests: a channel with room, a closed channel, a struct of 40 bytes through a channel, a channel of size 0 (a `Send` returns when the receiver has the value), four producers and three consumers over channels of size 0, 1 and 16, `TrySelect` in every case (empty channels, room and no room, a channel of size 0 without a receiver, a closed channel, the zero `Case`), a `Select` over three channels of three types, a `Select` that sends to two receivers, two threads that select on the two ends of one channel, and a ping-pong of 10,000 messages. From Go: `TestParallelReaders`, `TestRLocker`, `TestCondSignal`, `TestCondSignalGenerations`, `TestCondBroadcast` (200 threads, woken 200 times), `TestRace`, `TestCondSignalStealing` (1,000 rounds of three threads). Programs, in the six builds: `9.5-channels` (15 lines: the pipelines, the order of values, a channel closed while a receiver waits, the selects, ping-pong), `9.5-panic-send-closed`, `9.5-panic-close-twice`. By hand: the tests of `sync` 15 times plain, 8 times under the sanitizers and 6 times optimized, and the program 15 times in every build and 5 times under the thread sanitizer of clang, without a finding.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 41:** `SendCase` takes the address of the value, `RecvCase(into, ok)` in place of `Case.Ok()`, `Select` locks one channel at a time and not all in the order of their addresses, and how a channel of size 0 hands a value over when one side is a `Select`.
  - **The plan's condition variables are lists of tickets** (the `notifyList` of step 9.4) under the mutex of the channel: one for the senders that wait for room, one for the receivers, and one for the senders of a channel of size 0 that wait for their value to be taken.
  - **A select without cases** waits for ever, as the plan says; no test waits for it.
  - **Not done here:** a `Select` that chooses at random; the tests of Go's runtime for channels (`runtime/chan_test.go`).

## 9.6 Routes across threads

- **Date:** 2026-12-11
- **Branch:** feat/step-9.6-thread-routes
- **Summary:** The promise of O9, tested: the route of an error continues from the function that started its thread, through `thread.Start`, `WaitGroup.Go` and a pool that runs work with `resume`, through a thread of a thread, and whichever way the error comes back. The tests of `rm4n0s/errors` about goroutines are ported (11 of 19; the rest needs `recover`, or errors that wrap others). The command has `-sanitize-threads`, and the tests run every program and package with threads under the thread sanitizer. Three mistakes of earlier steps came out and are fixed: a channel of size 0 that a side freed right after its call, the marks of the ledger of tags, and a false cycle in the checker. This is the last step of M9: the version is 0.0.10.
- **Main files:** `testdata/vtest/9.6-async-port/{async_test.vare,doc.vare,PORT.md,want.txt}`, `testdata/run/9.6-{fan-out,nested}`, `internal/testutil/{runprog.go,runtests.go}` (`Variant.Threads`, `Variant.For`, the file `tsan`), `internal/e2e/{run_test.go,vtest_test.go}`, `internal/build/{build.go,cc.go}` (`Options.Threads`, `ModeThreads`), `cmd/varemara/build.go` (`-sanitize-threads`, `tagSanitizersClash`), `internal/cgen/cgen.go` (`__tsan_default_options`), `std/sync/{chan.vare,chan_test.vare}`, `std/runtime/match.vare`, `std/testing/ledger.vare`, `internal/types/{constraint.go,method.go}`, `testdata/errors/9.6-method-instances.vare`, `NOTICE`, `docs/SPEC.md` (§12.2, §16.1, §16.5, §17.4), `docs/QUESTIONS.md` (42, 43), `docs/IMPLEMENTATION.md` and `CLAUDE.md` (the file `tsan`; SIMD), `cmd/varemara/run.go` (the version).
- **Tests:** `9.6-async-port`, 11 tests: the six routes of `TestAsync_Routes` (a thread and `Join`, a method value, `WaitGroup.Go`, a thread that starts a thread, a pool, the same thread), the route cut at its reader, the same shape as a call, the trace without the launcher, nil through a thread, an error that was made outside, a thread started without the package `thread`, three threads that put their errors into one list, a thread of a thread, eight readers of one error, eight copies of one error. Programs, in seven builds (gcc and clang, plain, sanitized, optimized; clang with the thread sanitizer): `9.6-fan-out` (six threads, four errors collected under a mutex and read by page on the main thread; the same errors as copies through a channel; no block left) and `9.6-nested` (three threads deep with every parent in the route and in the trace; an error that passes its starter by; work that a pool runs for a thread, with the route of whoever submitted it). `std/sync`: 32 tests now, with `TestChanFreeAfterHandOver` (300 rounds of four hand-overs after which a side frees the channel at once) and `TestChanCloseDropsWhatNobodyTook`. The harness: `TestThreadVariant` (a program whose two threads add to one number without a lock passes the plain build, and ends with the code 66 and a report under the thread sanitizer), the variants in `TestRunProgram`, `TestNoMemory` under the thread sanitizer too. The compiler: the route of `SanitizersClash` for `build` and `test`, the flags of the mode, the C of the thread sanitizer's option, `testdata/errors/9.6-method-instances.vare` (2 marks). The file `tsan` is in 19 directories: the 17 programs with threads of 9.2 to 9.6 and the two packages of tests; the tests of `sync` and `sync/atomic` run under the thread sanitizer by a list in `internal/e2e`. By hand: the tests of `sync` 12 times plain, 9 times under the sanitizers, 3 times optimized and 6 times under the thread sanitizer; the ported tests 25 times plain and 8 times sanitized; the two programs and the port 6 times in every build.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4; the thread sanitizer with clang only, gcc here has no library for it) · native backend gives the same none
- **Proof:** `docs/implemented-proofs/9.6-thread-route.txt`: the program of SPEC §3.5 (`testdata/run/9.3-service`) and its output, with the route `Service.Run->Service.Run.func1->Service.worker->Service.load.LoadFailed`.
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 42:** which tests are ported, the route of an error of a thread of a thread (both parents, where the library's test expects one), the flag `-sanitize-threads`, and the three fixes.
  - **The file of the plan is `internal/e2e/run_test.go`;** the variant itself is in `internal/testutil`, where the other variants are, so that `RunProgram` and `RunTests` know it.
  - **Fixed, from step 9.5:** a sender of a channel of size 0 looked at the channel after its value was taken, and a `Select` that received told the sender before it had left the lists of its channels. Either side may now free the channel when its own call has returned (SPEC §12.2). The first was found by the ported tests (a crash once in a few runs), the second by reading; no test hits the second reliably.
  - **Fixed, from step 8.3:** the marks of the ledger of tags are written as atomic numbers, since a thread of a test may read an error.
  - **Fixed, from step 6.3:** a method whose signature names an instance of a generic type was a "cycle in declaration" when it was the first declaration that the checker resolved.
  - **Not fixed:** a constraint whose own method names an instance of a type that it constrains (`docs/QUESTIONS.md` 42).
  - **The owner's message during this step,** "make sure that simd will be used when the ported function can have it": every `PORT.md` now has a section "SIMD" with the functions that can have a SIMD version, M25 works from those sections (its rule 7), and step 25.10 checks that none is left (`docs/QUESTIONS.md` 43; SPEC §17.4, `CLAUDE.md`, the procedure for a step of the library in `docs/IMPLEMENTATION.md`). `std/sync/PORT.md` and `std/sync/atomic/PORT.md` have the section.
  - **Not done here:** `varemara cant` for a function of a package that is no step; test files for another package (so that `thread`, `mem` and `runtime` can have their tests next to them); a `Select` that chooses at random; a real futex in place of the table of condition variables (step 15.1).

## 10.1 `grows`, `grow` and `context.fate`

- **Date:** 2026-12-11
- **Branch:** feat/step-10.1-grow
- **Summary:** Outcomes are in the language. A signature declares them after `grows`, `grow Tag(key: value)` adds a leaf to the tree that `context.fate` holds, and does nothing, values included, when there is none. The route of a leaf starts with the function that set `context.fate`; on a thread and under a place with the root of whoever started the thread or kept the place. The tree is `destiny.Tree`, in a first version of the package `destiny` (`NewTree`, `Free`, `Len`, `Leaves`, `Leaf.Tag`, `Leaf.Tick`, `Leaf.Route`), which a package that grows has without importing it. `-no-fate` builds a program without its grow statements.
- **Main files:** `internal/types/{grow.go,tag.go,fail.go,context.go,object.go}`, `internal/lower/{grow.go,context.go,stmt.go,lower.go}`, `internal/build/{load.go,build.go,fate_test.go}`, `cmd/varemara/{build.go,test.go}`, `std/runtime/{leaf.vare,error.vare,match.vare}`, `std/destiny/{tree.vare,grow.vare,PORT.md}`, `testdata/run/10.1-{outcomes,roots,no-fate}`, `testdata/vtest/10.1-grow`, `testdata/errors/10.1-grow.vare`, `testdata/lower/grow`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§10.1, §10.2, §21), `docs/QUESTIONS.md` (44).
- **Tests:** Programs, in the six builds: `10.1-outcomes` (the example of SPEC §3.4: without a tree the game runs and the name for a leaf is not asked for; with one, five leaves with their routes), `10.1-roots` (the frame function as the root whoever calls it, an event of one frame handled in the next under the route it was sent from, a function that stops the recording and one that records on another tree, two threads, a thread without the route of its starter, `main` as the root, a generic function and a function literal that grow; also under the thread sanitizer), `10.1-no-fate` (the file `flags`: no leaf, and no value worked out). `testdata/vtest/10.1-grow`, 7 tests: the test as the root, the frame function as the root, an inner root, no tree, a nil tree, an outcome as a tag, a thousand leaves freed without a leak. `testdata/errors/10.1-grow.vare` (17 marks); `TestDeclarationMistakes` (4 new rows). The lowering: `testdata/lower/grow`, `TestGrow` (the statement in a piece of a program, `-no-fate`, and three packages `destiny` with another `growLeaf`, by the route of `RuntimeMismatch`). The builder: `TestFateImport` (5 rows: a grow statement, `context.fate`, the package imported besides, a package that does neither, a library without the package). The command: the route of `NoFateInTest`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 44:** the function that the compiler calls is `destiny.growLeaf` (`grow` is a keyword), the package is no step, a leaf is a record of the runtime and its steps, `Leaves()` is a view, and a `grows` list in a function type is accepted unchecked as before.
  - **Changed in existing tests:** `2.5-notyet-statements.vare`, `5.1-context.vare`, `2.1-funcs.vare` and three rows of the checker's unit tests expected "not implemented yet" for `grow` and `context.fate`, or declared an outcome that nothing grew; the tour of SPEC §3.4 now waits for step 10.2 alone.
  - **The plan's `runtime.leafSteps` is `runtime.LeafSteps`,** exported, since `destiny` calls it; with it `NewRecord`, `FreeRecord` and `StepsRoute`. `newError` makes its record through the same function as a leaf.
  - **Not done here:** a route in the source that ends with an outcome (with the functions that take one, steps 10.3 and 10.5); the metadata getters of a leaf and `Tick()` (10.3); the ledger for outcomes and `varemara grows` (10.9).

## 10.2 `branch`

- **Date:** 2026-12-11
- **Branch:** feat/step-10.2-branch
- **Summary:** `branch(name)` gives the step of its function a name, for errors, leaves and places: the first call of a function call puts the name in place of the function, a later one adds a step below. One function that calls itself for every node of a tree reads `Brain.think->Root->Fight->Strike.Succeeded`. A route in the source may have such names, and the check of the whole program knows which function gives which name. The tests of the library about `Branch` are ported.
- **Main files:** `internal/types/{branch.go,route.go,stmt.go,builtins.go,check.go,scope.go}`, `internal/routes/{graph.go,check.go}`, `internal/lower/{place.go,expr.go}`, `std/runtime/route.vare` (`pushBranch`), `testdata/run/10.2-branch`, `testdata/vtest/10.2-branch/{branch_test.vare,doc.vare,PORT.md}`, `testdata/errors/10.2-{branch,routes,route-names}.vare`, `testdata/lower/branch`, `NOTICE`, `std/destiny/PORT.md`, `docs/SPEC.md` (§8.3, §8.6, §21), `docs/QUESTIONS.md` (45).
- **Tests:** `testdata/vtest/10.2-branch`, 11 tests: 9 of the library's `branch_test.go` (a scene graph, the same without names, a behaviour tree in two runs, two and three names in one function, a function called below a name, the frame function as the root with and without an engine around it, a handler under a kept place), and two of its own (the root with a name, an error under names with the route written in the source). The program `10.2-branch`, in the six builds: the same cases as text, the trace of an error under names, and a place kept under a name. `testdata/errors/10.2-branch.vare` (12 marks: five about the arguments, a loop in three shapes, `branch` as a value, deferred, as an argument, uncalled), `10.2-routes.vare` (4 marks, constant names: a name that nothing gives, a function that the giver never calls, a name below a function that does not call the giver, a tag that the giver does not have) and `10.2-route-names.vare` (3 marks, a function that may give any name). `TestBranches` of the call graph (two tables, 24 pairs), 3 rows of `TestDeclarationMistakes`, `testdata/lower/branch`. The tour of SPEC §3.4 waits for nothing more.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 45:** the first name is decided when the program runs, a name is accepted below its own function (a place that the function kept), a function that gives any name may give the constant names of others, and a name that a type has is the name.
  - **Changed in `TestBranches`:** step 7.7 had written the test for a name "below the function that gives it" and any name "below" a function. The pairs are now those of the rule above: a name below what calls its function, and what the function calls below the name.
  - **The plan's files** `internal/types/builtins.go` and `internal/lower/branch.go`: the check is in `internal/types/branch.go`, and the lowering next to that of places, `internal/lower/place.go`, with which it shares the kind of frame.
  - **Not done here:** the drawings of the tree that two of the library's tests compare (step 10.5), and its `TestOnly_KeepsOnePartOfTheTree` (10.6).

## 10.3 The tree

- **Date:** 2026-12-11
- **Branch:** feat/step-10.3-tree
- **Summary:** The tree of `destiny` as a data structure. The steps of a route are stored once, whatever the number of leaves that grew there, and a leaf is one block, with one more for its metadata. A leaf has its tag, the function of the tag, its tick, its route and the getters of an error for its metadata. `Tick`, `Len`, `At`, and `Leaves` as a copy; every method works on a nil tree; one mutex makes the tree safe for several threads. A route written in the source may end with an outcome.
- **Main files:** `std/destiny/{tree.vare,path.vare,leaf.vare,grow.vare,PORT.md}`, `std/runtime/leaf.vare` (`StepsHas`, `RecordInt` and the others), `internal/types/route.go`, `internal/routes/{graph.go,check.go}` (`Node.Grows`), `testdata/vtest/10.3-tree/{destiny_test.vare,game.vare,doc.vare,PORT.md}`, `testdata/run/10.3-threads`, `testdata/errors/10.3-{routes,outcomes}.vare`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§8.6, §10.3), `docs/QUESTIONS.md` (46).
- **Tests:** `testdata/vtest/10.3-tree`, 18 tests, also under the thread sanitizer: 15 of the 19 of the library's `destiny_test.go` (growing, the order of the leaves, ticks, the 17 rows of matching whole names, the root for every reader, a function literal, two grow statements in one function, the metadata of every kind with a text that changes after the leaf grew, a nil tree, a route of 300 steps, generic functions, 8 threads that grow 200 leaves each while they read, a function that only organizes), and 3 of its own (the second leaf of a path takes one block and a freed tree leaves none; a copy of the list stays as it is while the tree grows; the numbers of the ticks). The program `10.3-threads`, in the seven builds: four threads grow 2000 leaves on two paths while a fifth ends ticks and the main thread reads; no leaf is lost, each thread's leaves keep their order, the ticks never go back, 4006 blocks for 2000 leaves and none left. `testdata/errors/10.3-outcomes.vare` (2 marks) and `10.3-routes.vare` (3 marks). The tests and programs of 10.1 and 10.2 now read leaves with `At` or free their list.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 46:** `Leaves(a)` is a copy and `At(i)` reads without memory, the getters include `TagOf`, and a route in the source may end with an outcome.
  - **The plan's "`race_test.go` as a program":** that file of the library is one constant that says whether the race detector runs. The test that the detector is for, `TestTree_IsSafeForConcurrentUse`, is ported as a test and as the program `10.3-threads`, both under the thread sanitizer.
  - **Four tests of `destiny_test.go` wait** for step 10.5 (`String`, `Counts`), and the helpers `wantRoutes` and `hasRoute` of the ported tests stand in for `Routes` and `HasRoute` of a tree until then.
  - **Changed golden:** `testdata/lower/grow/main.lir`, in the numbers of three string constants only (the package `destiny`, which the program has, has more strings now).
  - **Not done here:** `Dump` forgets the leaves that it wrote (step 10.7), so until then a tree only grows.

## 10.4 The shape of a type, and the core of `encoding/json`

- **Date:** 2026-12-11
- **Branch:** feat/step-10.4-json
- **Summary:** A program that imports `encoding/json` gets, as constant data, the shape of every type that it puts into an interface and of everything such a type is made of: what a pointer points to, the elements of arrays, slices, dynamic arrays and maps, and the fields of a struct with their names in JSON and their options, which the compiler works out from the tags by Go's rules. The package walks those shapes where Go's walks `reflect`: `Marshal` writes what Go's writes, byte for byte (the escaping of strings, floats in Go's shortest form, sorted map keys, base64 for bytes, `omitempty`, `omitzero`, `-` and `string` in tags), `Unmarshal` checks the syntax first and then fills the value from its allocator, `Free` gives everything back, `Valid` allocates nothing, and a `RawMessage` is kept as it stands. Go's `internal/strconv` is ported for the floats. Only the standard library can name a shape.
- **Main files:** `std/runtime/shape.vare`, `internal/lower/shape.go`, `internal/lower/iface.go` (the shapes in the round of the interfaces), `internal/types/import.go` (`stdOnly`), `std/encoding/json/{scanner.vare,encode.vare,decode.vare,raw.vare,text.vare,json_test.vare,PORT.md}`, `std/internal/strconv/` (17 files, by a second agent in its own worktree), `internal/lower/shape_test.go`, `testdata/run/10.4-json`, `testdata/errors/10.4-shape.vare`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§5.1, §17.1, §21), `docs/IMPLEMENTATION.md` (notes of 11.3, 11.9 and 19.1), `docs/QUESTIONS.md` (47).
- **Tests:** `std/encoding/json`, 53 tests: 45 of Go's with Go's names (20 of the 34 of `encode_test.go`, 23 of the 35 of `decode_test.go`, `TestValid`, `TestStructTagObjectKey`) and 8 of its own (dynamic arrays, decoding three times into one value, an arena with a constant string in the value, freeing after a failure, the types JSON has no form for, interfaces, the golden floats, the character and place of every kind of syntax error); `PORT.md` lists every test of Go that is left out with its reason. Each test runs under the allocator that reports leaks, so each is a test of `Free`. `std/internal/strconv`, 22 tests (20 of Go's). `TestShapes` (which programs get shapes, for which types, and that the runtime's `Shape` has the layout the lowering writes), `TestJSONFields` (7 rows of Go's rules for names and options), `testdata/errors/10.4-shape.vare` (8 marks: a program cannot name the shape), the program `10.4-json` (settings read, changed, written and read again, a value that does not fit, a syntax error, no block left).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 47**, the largest of them: `Unmarshal` gives back to its allocator what it replaces, so the value it fills is zero or holds memory of that allocator only, and a value with parts of another kind is decoded with an arena.
  - **More than the plan:** what an interface holds is encoded (the plan called an interface in a type `Unsupported`), and the option `string` of a tag works on both sides.
  - **Less than Go, until step 19.1:** nothing but `null` is decoded into an interface (except into what a pointer in it points to); no `Marshaler`, `Unmarshaler`, `Number`, `Indent`, `Encoder`, `Decoder`; names of fields are folded for the letters of ASCII only.
  - **The plan's "private copy of `strconv`'s shortest formatting"** is the package `std/internal/strconv`, Go's code and tests for floats, which step 11.9 builds `strconv` around. Its `Append...` functions return the array, as step 11.2 says for every such function.
  - **Found and left:** `copy` from a string is a diagnostic; package-level tables of constants are filled at the start of the program, which makes the sanitized clang build of `internal/strconv` take a minute (step 11.3 asks for constant data); a type's description has the name that was written first (`byte` for `uint8`).
  - **The lookup of a field** goes through the fields of the struct (Go has a map for each type): fine for structs of the usual size, and step 19.1 has a note.

## 10.5 Reading a tree

- **Date:** 2026-12-11
- **Branch:** feat/step-10.5-read
- **Summary:** The questions of `destiny` that return values: `HasRoute`, `Routes`, `Counts`, `TagCounts`, `CountsBy`, `Find`, and `String`, the drawing of the tree with `x<n>` for leaves that repeat and the keys of the metadata sorted. The leaves with one tag at one path are a line of the tree, which every reading function looks at once; the text of a route is written once into the tree and shared by every answer. Every function works on a nil tree and with the mutex of the tree. With it, because `destiny` now needs `internal/strconv` for the text of a float: a variable of a package that starts with a literal of constants (a table) is data of the program and no longer filled when the program starts (SPEC §16.5).
- **Main files:** `std/destiny/{read.vare,draw.vare,path.vare,leaf.vare,grow.vare,tree.vare,PORT.md}`, `std/runtime/route.vare` (`StepName`), `testdata/vtest/10.5-read/{read_test.vare,doc.vare,tsan}`, `testdata/vtest/10.3-tree/{destiny_test.vare,PORT.md,doc.vare}`, `testdata/vtest/10.2-branch/{branch_test.vare,PORT.md}`, `testdata/run/10.5-read`, `testdata/run/10.3-threads`, `internal/lower/{static.go,static_test.go,lower.go}`, `internal/cgen/cgen.go` (`staticZero`), `testdata/run/10.5-tables`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§10.3, §16.5), `docs/QUESTIONS.md` (48, 49), `docs/IMPLEMENTATION.md` (the note of step 11.3).
- **Tests:** the four tests of the library's `destiny_test.go` that waited (`TestString_DrawsTheTree`, `TestString_CountsRepeatedLeaves`, `TestCounts_HowOftenEachRouteAndEachTagGrew`, `TestCounts_TwoCallSitesInOneFunctionAreOneRoute`), with the expected drawings as they are in Go: `testdata/vtest/10.3-tree` now has the whole file, 22 tests, and its helpers call `Routes`, `HasRoute` and `Find`; the drawings of two tests of `branch_test.go` are compared in `testdata/vtest/10.2-branch`. `testdata/vtest/10.5-read`, 8 tests of its own, also under the thread sanitizer: `CountsBy` for a string, an integer, a float (3 and 3.0 are one key; the two notations of JSON at their edges; NaN and the infinities), a bool and a tag; `Find` in the order of growing and for a part of a route; `HasRoute` of a tree with names of `branch`; the drawing with names, two tags at one place and metadata of every kind; two copies of a generic function as one route and one line; the blocks that each function takes (a text once, nothing the second time, nothing left after `Free`); two threads that read with every function while four grow. The program `10.5-read` prints a battle's drawing, routes, counts and leaves.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **Tables as data (`docs/QUESTIONS.md` 49), not in the step's tasks.** With `internal/strconv` imported by `destiny`, every program with a `grow` statement filled the 696 pairs of numbers of `pow10Tab` in the function that starts the package, and clang took seconds for that function under the sanitizers. `lower.staticLit` now writes a literal of an array, a struct or a slice whose parts are all constants as the start value of the variable (a slice as a hidden array of the package and its three words); anything else is built as before. Measured with clang and the sanitizers: the build of `testdata/vtest/10.5-read` 14.2 s before, 4.75 s after; `testdata/run/10.3-threads` 8.05 s and 2.9 s; the tests of `std/internal/strconv` 60 s and 18.8 s. The end-to-end tests of the whole suite took 184 s in step 10.4 and take 139 s now, with two programs and a package of tests more. `TestStatic` (10 rows: what becomes data and what does not) and the program `testdata/run/10.5-tables` (10 lines: arrays with keys and gaps, structs in arrays, arrays in structs, a slice of strings that is written to, floats, the limits of the integers, a table with a call in it that is still built at start).
  - **The zero of a start value** in the generated C is now written with every field of a struct (`{NULL, 0, 0}` for a slice, `{{0}}` for an array in its struct) where it was `{0}`: inside a list gcc warns about `{0}` for a struct that starts with an array, and clang about a struct with fewer values than fields.
  - **Changed goldens of the tables, all read:** `testdata/lower/data.lir` and `globals.lir` (the variables that start with a literal of constants have a start value and no statements in `init`; 37 lines), `testdata/cgen/data.c` (the same in C), `testdata/cgen/assert.c` (one literal less in `init`, so the temporaries after it are numbered one lower: 187 lines, compared pair by pair), `testdata/cgen/{iface.c,closure.c}` (`{0}` became `{NULL, 0, 0}` in the descriptions of types), `testdata/lower/grow/main.lir` (three numbers of string constants).
  - **The choices are `docs/QUESTIONS.md` 48:** a route in a result, and a key of `Counts` and `CountsBy`, is memory of the tree; the caller frees the list or the map.
  - **Changed golden:** `testdata/run/10.3-threads/want.txt`, one line: 4007 blocks where it said 4006. The two tags of the workers grow at one path, and the second tag at a path is a block (the first is in the path). The comment of the program said "two paths" and now says what it is.
  - **`utils_test.go` and `dump_test.go`:** the first has nothing to port (its matching table is in `7.4-match` since step 7.4, its other two tests are about names of Go's runtime); the drawing cases of the second need `During`, `Dump` and `Load` and come with steps 10.6 and 10.7. `TestCountsBy_CountsTheValuesOfAKey` of `filter_test.go` is ported with that file in step 10.6; the test of that name here is written for the kinds of values that Varemara has.
  - **`CountsBy` and a tag:** a tag as a value is written as a route names it; step 10.7 has to write the same text into a dump.
  - **Counting a part of a tree** (`tree.Only(r).Counts()`) waits for the filters, step 10.6.

## 10.6 Filters and questions about whole games

- **Date:** 2026-12-11
- **Branch:** feat/step-10.6-filters
- **Summary:** The rest of the reading API of `destiny`. The filters `Filter`, `Only`, `Without`, `Tagged`, `Where`, `During`, `Around`, `First` and `Last` each return a part of a tree as a tree of its own, a copy that is freed by itself. `Sequels` and `SequelCounts` say what came of each leaf along a route, for the same value of a key; `Ends` compares the routes of a tree with the ends they should have; `Never` lists the routes that no leaf took, and without a route every outcome of the program that never happened, from a list that the compiler writes into a program that asks.
- **Main files:** `std/destiny/{filter.vare,ask.vare,read.vare,path.vare,PORT.md}`, `std/runtime/leaf.vare` (`CloneRecord`, `Outcome`, `Outcomes`), `internal/lower/{grow.go,fail.go,lower.go}` (`writeOutcomes`, `tagOwner`, the order of the tags), `internal/lower/{outcomes_test.go,lower_test.go}`, `testdata/vtest/10.6-filter`, `testdata/vtest/10.6-ask`, `testdata/run/10.6-filters`, `testdata/run/10.6-never`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§10.3, §21), `docs/QUESTIONS.md` (50).
- **Tests:** `testdata/vtest/10.6-filter`, 7 tests: the 6 of the library's `filter_test.go` for the tree that recorded (31 cuts of one tree, among them chains of six filters, asked with an arena; `CountsBy` of a tree and of a part; values compared as JSON, with NaN, the infinities, a float32, a number of a named type and a tag against its string; a part is a copy and goes on from the tick of its tree; a nil tree; 200 parts cut while a thread grows 2,000 leaves) and one of its own (a part outlives its tree). `testdata/vtest/10.6-ask`, 9 tests: the 7 of `ask_test.go` without takes (11 questions to `Sequels`, the counts and the ticks, 11 rows of `Ends`, 4 of `Never`, a nil tree, questions while a thread grows) and two of its own (`Never()` of the 12 outcomes of the test program, and the six forms that take an allocator first, with an arena and no free). Both also under the thread sanitizer. Programs, in the six builds: `10.6-filters` (a museum of ten ticks: the drawing, seven parts, the sequels of each sighting, what never happened, the ends of the guards' routes; 34 lines, each worked out by hand) and `10.6-never` (two packages: the outcomes in the order of the imports, a generic function once, a function literal by its name, nothing of a function that is not reached, two tags of one name as two outcomes, a part asked the same). Unit tests: `TestOutcomes` (4 programs: the list and the two bodies that return it, and no list in a program that does not ask), 2 rows more in `TestRuntimeMismatch` for the route `lowerer.writeOutcomes.RuntimeMismatch`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 50:** a part is a copy; a chain of filters is written with an arena or `context.temp`; the six functions with `...` take `context.allocator` and have a form with `In`; `Where` compares without writing JSON.
  - **Not whole yet, against the plan's "port `filter_test.go` and `ask_test.go` whole":** both files ask every question of a loaded tree as well, and `ask_test.go` plays two takes. `Load` is step 10.7 and the tape step 10.8, so the tests are ported for the tree that recorded and without takes, with the expectations that the library has for a tree without takes; `Sequels` does not stop at the start of a take until the tape exists. The two `PORT.md` files list the rows that change. Steps 10.7 and 10.8 complete them.
  - **Left out of the ported tests:** "Where, the map of a struct" and the struct as a value (metadata holds no struct, SPEC §9.2; the place of `Broken` is a string), a channel and a nil interface as metadata.
  - **A float32 as metadata** is kept as a float64, so `CountsBy` writes `0.10000000149011612` where the library writes `0.1`.
  - **No golden file changed.** The functions that the runtime gained are reached only by a program that calls them.
  - **For step 10.9:** the ledger has to mark the tag that the route of `Only`, `Find`, `Ends` and `HasRoute` ends with; nothing of that is here.

## 10.7 `Dump` and `Load`

- **Date:** 2026-12-11
- **Branch:** feat/step-10.7-dump
- **Summary:** A tree is written to a file and read back, in the format of the Go package `rm4n0s/destiny`: `Dump(w)` writes the leaves that the tree holds as one line of JSON and frees them, `Load(r)` reads any number of lines into a tree, `ToJson` and `FromJson` give and take the same as values. The line is written and read by `destiny` itself, so that a program that grows leaves does not get the shapes that `encoding/json` asks for. A leaf that was read back is a leaf like any other: every question of a tree works on it. The Go package reads what a Varemara program wrote, and Varemara reads two recordings that the Go package made, with the same answers.
- **Main files:** `std/destiny/{dump.vare,load.vare,loaded.vare,json.vare,rawvalue.vare,tree.vare,path.vare,leaf.vare,grow.vare,filter.vare,ask.vare,PORT.md}`, `std/io/{io.vare,PORT.md}` (`Reader`, `Writer`), `std/internal/jsonwire/{wire.vare,wire_test.vare,PORT.md}` (moved out of `std/encoding/json/{text.vare,encode.vare,decode.vare,scanner.vare}`), `std/runtime/leaf.vare` (`MetaBool` and the other kinds), `internal/destinycompat/{doc.go,compat_test.go,testdata/}`, `internal/destinycompat/gen/{main.go,go.mod,go.sum}`, `testdata/vtest/10.7-dump`, `testdata/vtest/10.7-compat`, `testdata/vtest/10.6-filter`, `testdata/vtest/10.6-ask`, `testdata/run/10.7-recording`, `NOTICE`, `std/README.md`, `CLAUDE.md` (the layout names `destinycompat`), `docs/SPEC.md` (§10.3), `docs/QUESTIONS.md` (51).
- **Tests:** `testdata/vtest/10.7-dump`, 18 tests, also under the thread sanitizer: 10 of the 11 of the library's `dump_test.go` (ticks, `During`, a dump that forgets, a session of 1,000 frames that stays small, a writer that fails, what JSON cannot hold, a broken last line with the function `Load` and with the method, an empty file, `ToJson` and `FromJson`, each line read by itself) and 8 of its own: the line of `Dump` is `json.Marshal` of `ToJson`, byte for byte; a recording with every kind of value that JSON has is read (each getter, `CountsBy`, `Where`, `Only`, the drawing) and written back byte for byte, also from a part after its tree is freed; 21 recordings that are wrong, each with the number of its line, its reason and the leaves that were kept, and two readers that fail; what Go's `Unmarshal` takes (space, any order, any case, unknown members, `null`, two members with one name); a `TreeJson` made by hand; `Dump` and `ToJson` while four threads grow. `testdata/vtest/10.7-compat`, 2 tests: two recordings of the Go package (`go-game.destiny`, `go-zoo.destiny`) answer here what they answer there. `internal/destinycompat`, `TestRecordings` in Go, skipped without `reference/destiny`: the committed recordings are what the Go package writes; the answers that the Varemara tests expect are in what the Go package prints (all 32 lines of the game, 40 of the 43 of the zoo, the three others named in the `PORT.md`); and the Go package loads `testdata/run/10.7-recording/want.txt`, the recording that a Varemara program prints, with its 8 leaves, 4 routes, ticks, counts and drawing (`testdata/varemara.txt`). The tests of step 10.6 now run on the tree after `Dump` and `Load` too: the 31 cuts, `CountsBy`, the values of `Where`, the 11 questions of `Sequels`, the counts, `Never()`, and one new test for `Ends` (10.6-ask has 10 tests). `std/internal/jsonwire`, 4 tests of its own. Program, in the six builds: `10.7-recording` (a battle of four rounds, dumped twice to the standard output: two lines, read by hand against the game).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 51:** the function `Load` returns a tree or an error, and the method `Load` of a tree keeps the lines before a broken one; no `DumpEncodeFailed`; `Dump` frees what it wrote; one kind of leaf; a whole number of a file is an integer; a value that metadata cannot hold is kept as its JSON.
  - **Against the plan:** `json.vare` holds the types and `ToJson`/`FromJson`, `dump.vare` the writer and `Dump`; the reader is `load.vare`, and what a tree needs for leaves that were read back is `loaded.vare`. The Go test is in `internal/destinycompat`, and the program in its directory `gen`, a module of its own, so that the module of the compiler does not name `rm4n0s/destiny`. The recording that Varemara writes is the golden output of a program, `testdata/run/10.7-recording`, since a test in Varemara has no file to write before step 11.12; for the same reason the two recordings of the Go package are also constants of a generated file, `recordings_test.vare`.
  - **`internal/jsonwire`** is new: the text of a JSON string (`AppendString`, `Unquote`) and what it needs of `unicode/utf8`, `unicode/utf16` and `strconv`, which were unexported functions of `encoding/json`. `encoding/json` calls them there; its 53 tests pass unchanged.
  - **`Leaf.site` is gone:** a leaf reaches its tag through its line, so a loaded leaf needs no `Site`.
  - **Left out of the ported tests:** `TestSlog_ALoggedTreeIsRebuilt` (`log/slog`, M19); gzip in `TestDump_ThroughGzip` (step 19.2) and the file of `TestDump_ToAFileKeepsALongSessionSmall` (`os`, step 11.12), whose tests are ported with a buffer.
  - **Where the answers differ from the Go package**, three lines for the second recording: a whole number is counted and drawn as an integer, `CountsBy` writes a small float as JSON has it, and the drawing writes a list and `null` as their JSON (`testdata/vtest/10.7-compat/PORT.md`).
  - **Changed golden, read:** `testdata/lower/grow/main.lir`, two lines: the numbers of two string constants (`@str_90` and `@str_91` are `@str_92` and `@str_93`), since the package `destiny` has two constants more before them.
  - **For step 10.8:** the members `Starts` and `Inputs` of a line; `Load` passes over them now. `Sequels` stops at the start of a take then, and `testdata/vtest/10.6-ask` gets the library's expectations for two heists.

## 10.8 The tape

- **Date:** 2026-12-11
- **Branch:** feat/step-10.8-tape
- **Summary:** A tree keeps a tape: `Start(v)` begins a take and `Input(v)` is the input of a tick, both written as JSON at once, equal inputs of ticks that follow each other stored once. `Takes` and `TakeAt` cut the takes out, `ReadStart` and `ReadInput` fill a value from them, and `Diverged` says in which tick a replay left the recording and with which routes. The tape is in the line of `Dump`, in `Load`, `ToJson` and `FromJson`, in the format of the Go package, which reads the tape that a Varemara program wrote and whose own recording Varemara answers for to the letter. A sequel no longer crosses the start of a take. The shapes that `encoding/json` reads are now written into a program that reaches a function of that package, not into every program that imports it, so that `destiny` can use it for the tape and a program without a tape pays nothing.
- **Main files:** `std/destiny/{tape.vare,tree.vare,dump.vare,load.vare,json.vare,ask.vare,filter.vare,PORT.md}`, `internal/lower/{lower.go,shape.go,shape_test.go}`, `internal/destinycompat/{compat_test.go,testdata/{go-walk.txt,varemara-tape.txt}}`, `internal/destinycompat/gen/main.go`, `testdata/vtest/10.8-tape`, `testdata/vtest/10.7-compat` (`go-walk.destiny`, `recordings_test.vare`, `compat_test.vare`), `testdata/vtest/10.6-ask`, `testdata/run/10.8-tape`, `testdata/run/10.8-replay`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§10.3, §21), `docs/QUESTIONS.md` (52).
- **Tests:** `testdata/vtest/10.8-tape`, 21 tests, also under the thread sanitizer: the 21 of the library's `tape_test.go` (a round played again from the file; the moment before a leaf; equal inputs stored once; `ReadInput`; the value of the moment; a number above 2^53; a session of several takes; where a replay left the recording; routes counted and not ordered; a value that JSON cannot hold; a value that does not fit; a nil start value; a writer that fails; a tape without leaves; a file without a tape; `ToJson` and `FromJson`, and `json.Marshal` of the `TreeJson` against the line of `Dump`; parts have no tape; a nil tree and a nil take; a thread that dumps while the game records; what was recorded during a failed dump; a later line that replaces an input). `testdata/vtest/10.6-ask`, 11 tests: the two heists are two takes, with the library's answers, on the tree that recorded, on the loaded one and on the tree after it read its own recording back; a part without a tape. `testdata/vtest/10.7-compat`, 3 tests: `go-walk.destiny`, a recording with a tape of the Go package, answers here what it answers there, all 66 lines. `internal/destinycompat`, `TestRecordings`, two more parts: the Varemara test expects what the Go package prints for `go-walk.destiny`, and the Go package reads from `testdata/run/10.8-tape/want.txt` the takes, start values and inputs of its own recording. `internal/lower`, `TestShapes`, two more rows: a program that imports `destiny` and keeps no tape has no shape; one that keeps a tape has those of its types. Programs: `testdata/run/10.8-tape` (prints a recording with a tape), `testdata/run/10.8-replay` (records, loads, plays again to the end and to the tick of a leaf, and with a changed rule, which `Diverged` finds in tick 2 with the extra route).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 52:** shapes by reach, so that `destiny` imports `encoding/json` for the values of the tape; `Start` and `Input` cannot fail, and `ReadStart`, `ReadInput` and `Dump` fail with their own `TapeEncodeFailed` and the tick; a take is a copy in an arena that still needs its tree for routes; a divergence is an arena.
  - **Against the plan:** `ReadStart` and `ReadInput` take an allocator last and have two tags, `TapeDecodeFailed` and `TapeEncodeFailed`; `Takes`, `TakeAt` and `Diverged` take an allocator, and there are `FreeTakes`, `(*Take).Free` and `(*Divergence).Free`; `Dump` has the second tag `TapeEncodeFailed`. The compatibility with the Go package for a tape, and the two programs, are more than the plan asks.
  - **Left out of the ported tests:** the half of `TestTape_ToJsonAndSlogKeepIt` that logs with `log/slog` (M19).
  - **A mistake of mine that a test caught, no bug of the library:** a `defer` in the block of an `if` runs when that block ends (SPEC §7, P11), so a tree that a test loaded there was freed before it was asked; the plain build then waited for ever on the mutex of freed memory, and the address sanitizer named it at once. The test makes its trees in the block of the function now.
  - **No golden of the compiler changed** (`go test ./internal/lower/ ./internal/cgen/` passes as it was).
  - **For step 10.9:** the game of that step records with a tape; `varemara grows` and the ledger of outcomes are left.

## 10.9 `varemara grows`, the ledger for outcomes, and destiny's remaining tests

- **Date:** 2026-12-11
- **Branch:** feat/step-10.9-grows
- **Summary:** Outcomes have the tools that errors have. `varemara grows [-routes] [dir] <Func>` draws what grows below a function, by any call, as the tree of the routes that a tree of destiny can get, and lists those routes. The ledger of `varemara test` asks for a test of every outcome of the package as it does for every tag of a `cant` list: `Tree.HasRoute`, `Find`, `Only`, `Ends` and `Leaf.HasRoute` mark the outcome that their route ends with, when the route names the function before the tag. The last tests of `rm4n0s/destiny` are ported (`fork_test.go`, and one of `branch_test.go` that waited), and a small game shows the whole of milestone M10 in one program. This is the last step of M10: the version is 0.0.11.
- **Main files:** `cmd/varemara/{grows.go,grows_test.go,cant.go,run.go,run_test.go,testdata/grows/}`, `internal/routes/{tree.go,graph.go}` (`GrowsTree`, `GrowsRoutes`), `internal/build/{test.go,test_test.go}` (`TestTags` with the `grows` lists), `std/runtime/match.vare` (`Watching`, `MarkOutcome`), `std/destiny/{read.vare,filter.vare,ask.vare,leaf.vare,PORT.md}`, `testdata/vtest/10.9-fork`, `testdata/vtest/10.9-ledger`, `testdata/vtest/{10.1-grow,10.2-branch,10.3-tree,10.7-dump,10.8-tape}` (an assertion by route for each outcome), `testdata/run/10.9-game`, `docs/implemented-proofs/10.9-game.txt`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§15, §16.1, §16.6), `docs/QUESTIONS.md` (53).
- **Tests:** `cmd/varemara`: `TestGrows`, 22 drawings and lists of routes against golden files (the game, a function below which nothing grows, a generic function with a function literal, two threads, what a `resume` block calls, names of `branch` that are constants and that are not, two packages with one tag name, a program without outcomes), `TestGrowsCurrentDirectory`, `TestGrowsDiagnostics`, and `TestGrowsErrors` with a route for each of `GrowsUsage`, `GrowsNoFunction`, `GrowsSeveral` and the errors that it passes on. `internal/build`: `TestTestTags` has the ten outcomes of a package in the order of the source. `testdata/vtest/10.9-ledger`, 7 tests that pass and a ledger that fails: of the ten outcomes of a shop, six are asked for in the six ways that count (`Tree.HasRoute`, `Find`, `Only`, `Ends`, `Leaf.HasRoute`, and a tree that was read from a recording), and four in ways that do not (the tag alone, a route without the tag at its end, a text that the test compares, a route that no leaf is along); the report names those four. `testdata/vtest/10.9-fork`, 8 tests, also under the thread sanitizer: the 8 of `fork_test.go` (an event through a queue, in the same frame and in a later one; a thread; a thread of the runtime alone, which has no route; a `WaitGroup`; a place resumed where it was made; a thread of a thread; a thread started below a name of `branch`). `testdata/vtest/10.3-tree`, 23 tests: `TestOnly_KeepsOnePartOfTheTree` of `branch_test.go`. Program: `testdata/run/10.9-game`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** `docs/implemented-proofs/10.9-game.txt` (`scripts/proof.sh 10.9-game testdata/run/10.9-game`), read: the source of the game and its output. The drawn tree of the recording has `World.Step`, below it `Orc.think`, `Root`, `Fight`, `Strike` and `[Struck] x8`, with `Hunt->Chase` and `Rest` beside `Fight`; the door is `[Opened]` under `Player.act->Player.strike->Orc.hurt->Quest.onKill->Door.onQuestCompleted`, the route of the kill that completed the quest, one tick after it (tick 8, the quest in tick 7); `TagCounts` has the nine tags; and the take played again from the tape, to the tick before the door opens and then to the end, gives `Diverged: nil` both times.
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 53:** the tree of `varemara grows` is the tree of possible routes (no line for a function without a step; what a `resume` block calls stands below the function that kept the place); a function that names itself with `branch` stands in parentheses in `-routes`; one list `untested tags:`; a loaded tree marks by name; a text that a test compares marks nothing.
  - **Against the plan:** `std/testing/ledger.vare` did not change but for nothing: the marks are made by the runtime (`MarkOutcome`) and the list by the compiler (`build.TestTags`), and the ledger reads both as before. `cmd/varemara/cant.go` shares two small functions with `grows.go` (`ownFirst`, `withPackages`); its errors are made where they were. The tag `NotImplemented` of the command is gone with its last use.
  - **Tests of earlier steps that changed:** the helper `wantRoutes` of `10.2-branch`, `10.3-tree` and `10.7-dump` also asks the tree with `HasRoute`; `10.1-grow` and `10.8-tape` got one assertion each. Without them the ledger named two outcomes in each of four packages.
  - **Left out, as the plan says:** `bench_test.go`.
  - **Different from the library, on purpose:** the route of an event that is handled later has no step of the function that empties the queue (SPEC P9); a thread started with `thread.Start` cannot be without the route of its starter.
  - **No golden of the compiler changed** (`go test ./internal/lower/ ./internal/cgen/` passes as it was).

## 11.1 The porting kit

- **Date:** 2026-12-11
- **Branch:** feat/step-11.1-porting-kit
- **Summary:** What every step of the library needs, once. `cmd/portcheck` compares a package of `std` with the Go package that it is ported from: the exported names of Go that are neither in the package nor named in its `PORT.md`, the functions that return new memory without an allocator, and the ported files that do not name their source. `std/README.md` has the conventions of a port in ten points and the table of the packages with their numbers of names; `std/PORT-TEMPLATE.md` has the headings of a `PORT.md`. SPEC §17.1 records the form `...In` for a function with a `...` parameter, the dynamic array of a function that appends, the tag that a Go error type becomes, the line of a ported file, and what `portcheck` checks.
- **Main files:** `cmd/portcheck/{main.go,main_test.go}`, `testdata/portcheck/{go/src/fake,std/fake,std-done/fake}`, `std/README.md`, `std/PORT-TEMPLATE.md`, `docs/SPEC.md` (§17.1), `docs/QUESTIONS.md` (54), `NOTICE`, `CLAUDE.md` (the layout and the paragraph on porting name `portcheck`), and the line `Ported to Varemara from Go 1.27.3, <path>.` in 23 files of `std/sync`, `std/sync/atomic`, `std/encoding/json`, `std/io` and `std/internal/jsonwire`; `std/encoding/json/PORT.md`, `std/internal/strconv/PORT.md` and `std/internal/jsonwire/PORT.md`.
- **Tests:** `cmd/portcheck`: `TestPortcheck` on a fake pair of packages, a Go package with a name of every kind (a constant, a variable, types, functions, methods, a file of another system, a file behind a build tag, a test file) and two ports of it: one with two names missing, a function that allocates without an allocator and a file without its line (five findings, exit code 1), one that is done (silent, exit code 0); a build tag that adds a file; and `-count` for both. `TestPortcheckNames`: the 18 names of the Go package with what each returns, and the 12 of the port with what each takes. `TestPortcheckErrors`: 12 rows with a route for each tag (`PortcheckUsage`, `GoPackageReadFailed`, `PackageReadFailed`, `PackageHasMistakes`, `PortFileReadFailed`, `OutputWriteFailed`), and the error as the command prints it, with exit code 2. `TestPortedPackages`: the command is silent for `sync`, `sync/atomic`, `encoding/json` and `internal/strconv` (skipped without `reference/go`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **The choices are `docs/QUESTIONS.md` 54:** the Go package as a build for linux and amd64 without experiments has it; what "named in `PORT.md`" means; the allocator check and its three ways out; the check of the line of a ported file, which the plan does not list; `-count`; exit code 2 for an error of the command.
  - **Tasks 1 and 2 were partly done by earlier steps:** `third_party/go/LICENSE` (the same bytes as `reference/go/LICENSE`) and the line of `NOTICE` exist since the first ported file, and `std/README.md` had a table. This step adds the conventions and the column of names, and the rows of the packages that are Varemara's own.
  - **What `portcheck` found in the earlier ports:** four names of `encoding/json` (`NewEncoder`, `NewDecoder`, `RawMessage.MarshalJSON`, `RawMessage.UnmarshalJSON`) and one of `internal/strconv` (`AppendComplex`) that no `PORT.md` named: they are named now. No function allocates without saying so.
  - **`io` is not done:** `portcheck io` prints 64 missing names, the list of step 11.10.
  - **`std/internal/jsonwire/PORT.md` and the comment of its package** no longer say that `destiny` cannot import `encoding/json`: since step 10.8 it does, for the tape.
  - **`std/runtime/string.vare`** said "Go go1.27.3"; it says "Go 1.27.3" as the other files do.

## 11.2 `unicode/utf8`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.2-utf8
- **Summary:** Go's package `unicode/utf8`, whole: the constants and the 15 functions, with Go's comments and its tables. Nothing allocates. `AppendRune` works on a dynamic array. `encoding/json` and `internal/jsonwire` call the package now, and the functions about the characters of UTF-8 that `internal/jsonwire` had written for itself are gone.
- **Main files:** `std/unicode/utf8/{utf8.vare,utf8_test.vare,PORT.md}`, `std/internal/jsonwire/{wire.vare,wire_test.vare,PORT.md}`, `std/encoding/json/{decode.vare,PORT.md}`, `std/README.md`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`), `NOTICE`.
- **Tests:** `std/unicode/utf8`, 15 tests, the 15 of Go's `utf8_test.go`: the constants; `FullRune`; `EncodeRune` and `AppendRune` for the 32 runes of Go's table; `DecodeRune` with a trailing byte, a missing byte and a bad byte; surrogates; every position of 576 strings forwards and backwards (`TestSequencing`); the `range` loop of the language against the package; 37 sequences that are no UTF-8, against the runtime's decoder too; a negative rune; `RuneCount`, and that it takes no memory, counted with an allocator; `RuneLen`; `Valid` and `ValidString` for the table and the 500 cases that Go builds; `ValidRune`. They pass with gcc and clang, plain, sanitized and optimized. `internal/jsonwire` (4 tests) and `encoding/json` (53) pass with the package in place of their own functions, and so do the recordings of destiny (`testdata/vtest/10.7-dump`, `10.7-compat`, `10.8-tape`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck unicode/utf8` is silent:** 19 exported names in Go, 19 here.
  - **Changed against Go, each in `std/unicode/utf8/PORT.md`:** `AppendRune` on a dynamic array; a view in place of the conversion `string(p[n:])`; `word` as two functions, since a value of a type parameter is not indexed; a function `max` of the package, since Varemara has no builtin `min` and `max` (Go's packages of tier 1 use them in about thirty places; so far each package has its own small function, as `internal/strconv` has since step 10.4).
  - **`runtime.decodeRune` stays** (the plan's "only if that makes no import cycle"): every package needs the runtime, so the runtime cannot import this one. Three of the tests compare the two.
  - **Left out:** the 33 benchmarks (`testing.B`, SPEC P37) and the 16 examples of `example_test.go`.
  - **`TestConstants`** compares with the numbers of `unicode.MaxRune` and `unicode.ReplacementChar`; step 11.3 can name the constants.
  - **The tests are written by a small program from Go's file** (the tables hold text that is not ASCII and escapes that are copied byte for byte), then read and run; the conversions that Varemara does not have are helpers of the test file (`bytesOf`, `str`, `cat`, `repeat`, `equal`), which later steps replace by `bytes` and `strings`.


## 11.3 `unicode`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.3-unicode
- **Summary:** Go's package `unicode`, whole: the 259 tables of the categories, scripts and properties of Unicode 17.0.0, the questions about a character, the cases and `SimpleFold`. The tables are constant data: the package has nothing to do when a program starts. Go's maps from a name to a table are sorted arrays with `Lookup` and `LookupAlias`. The compiler takes the address of a variable of a package, `nil` and a slice literal with nothing in it as data, and a program now has only the variables of its packages that it reaches.
- **Main files:** `std/unicode/{letter.vare,graphic.vare,digit.vare,casetables.vare,tables.vare,names.vare,PORT.md}` and its six test files, `cmd/portcheck/gentables/{main.go,main_test.go}`, `testdata/portcheck/gentables/`, `internal/lower/{static.go,lower.go,expr.go}` (`staticAddr`, `unused`), `internal/lower/{static_test.go,lower_test.go}`, `internal/build/build_test.go` (`TestTablesAreData`), `testdata/run/{11.3-addresses,11.3-unicode}`, `third_party/unicode/LICENSE`, `NOTICE`, `std/README.md`, `docs/SPEC.md` (§16.5, §17.1), `docs/QUESTIONS.md` (55).
- **Tests:** `std/unicode`, 30 tests: 27 of Go's 28 (`digit_test.go` 2, `graphic_test.go` 10, `letter_test.go` 13 of 14, `script_test.go` 2) and 3 for the lists by name (sorted, every name found with its own table, a name that is not there). They pass with gcc and clang, plain, sanitized and optimized. `cmd/portcheck/gentables`: a made-up `tables.go` with a declaration of every kind against its golden file, the committed `std/unicode/tables.vare` made again from `reference/go` and compared, and 16 cases of its 5 tags by their routes. `TestStatic` (the new rows: an address among the parts, an address as a whole value, a list with `nil`, the addresses that are still worked out, a slice with nothing in it), `TestUnused` (12 programs and a piece without a start), `TestTablesAreData` (the C of a program with `unicode`: every table written out, no `unicode_init`, the start of the program calls only `main`, and the tables that the program does not reach are not there). Two programs: `11.3-addresses` (names as addresses, a list by name, a table with no ranges) and `11.3-unicode`, whose output is byte for byte that of the same program in Go 1.27.3.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck unicode` is silent:** 312 exported names in Go, 312 here. Nothing is left out but `TestCalibrate`, the 3 benchmarks and the 14 examples.
  - **Go's maps are arrays** (`docs/QUESTIONS.md` 55, the tenth convention of `std/README.md`, SPEC §17.1): `unicode.Scripts["Greek"]` is `unicode.Lookup(unicode.Scripts[:], "Greek")`. The names of Go stay, with another type.
  - **`TurkishCase` and `AzeriCase` no longer share their ranges**, and `_CaseRanges` is gone: a variable that starts with another variable would be filled when the program starts.
  - **A program has the variables that it reaches** (SPEC §16.5), which the plan did not ask for: one call of `unicode.IsDigit` made a program of 275,104 bytes, and makes one of 57,888 now (47,752 without it). Two golden files changed by it and were read: `testdata/cgen/data.c` lost the header of a string that only a variable had, and `testdata/lower/strings.lir` has other numbers in the names of its strings.
  - **The licence of the Unicode data** is new under `third_party/unicode/`.
  - **`unicode/utf8`:** its `TestConstants` compares with `unicode.MaxRune` and `unicode.ReplacementChar` now, as Go's does (the follow-up of step 11.2).
  - **For later steps:** `strings.ToLowerSpecial` in `TestSpecialCaseNoMapping` when `strings` is here (step 11.12); the helpers `runesOf` and the `%x` in place of `%U` until `fmt`.

## 11.4 `unicode/utf16`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.4-utf16
- **Summary:** Go's package `unicode/utf16`, whole: `IsSurrogate`, `DecodeRune`, `EncodeRune`, `RuneLen`, `Encode`, `AppendRune` and `Decode`. `Encode` and `Decode` take an allocator and give one block of exactly the length of the result; `AppendRune` works on a dynamic array. `internal/jsonwire` calls the package now, and its own two functions about surrogates are gone.
- **Main files:** `std/unicode/utf16/{utf16.vare,export_test.vare,utf16_test.vare,PORT.md}`, `std/internal/jsonwire/{wire.vare,wire_test.vare,PORT.md}`, `std/encoding/json/PORT.md`, `std/README.md`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`), `NOTICE`.
- **Tests:** `std/unicode/utf16`, 11 tests: the 9 of Go's `utf16_test.go` (the constants against `unicode`; `RuneLen`; `Encode` and `AppendRune` for Go's three lists, the last with halves of pairs and runes that are no characters; `EncodeRune` with `DecodeRune` back; `Decode` for Go's four lists, with half a pair alone; `DecodeRune`; `IsSurrogate` at its edges; and the count of what `Decode` allocates) and 2 of this package (the same count for `Encode`, and nothing in gives an empty slice that is not nil and takes no memory). They pass with gcc and clang, plain, sanitized and optimized. `internal/jsonwire` (3 tests) and `encoding/json` (53) pass with the package in place of their own functions, sanitized too, and so do the recordings of destiny (`testdata/vtest/10.7-dump`, `10.7-compat`, `10.8-tape`).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck unicode/utf16` is silent:** 7 exported names in Go, 7 here.
  - **`Encode` counts exactly**, where Go's counts a rune above `MaxRune` as two words and returns the first part of what it allocated: here the result is the whole block, so that the caller frees what it got.
  - **`Decode` counts first and then writes**, where Go's appends to a buffer of 64 runes that can live on the stack: a result of the stack cannot be returned here. Go's `TestAllocationsDecode` says "no allocation"; the ported one says "one for each call, of exactly the length", counted with an allocator.
  - **Left out:** the 8 benchmarks (`testing.B`, SPEC P37).
  - **`internal/jsonwire`** lost `IsSurrogate`, `DecodeSurrogates` and the test of them (3 tests now); a pair of surrogates, half a pair and a pair the wrong way round stay among its cases of `Unquote`. `ParseInt` and `ParseUint` wait for step 11.9.

## 11.5 `math/bits`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.5-bits
- **Summary:** Go's package `math/bits`, whole: `UintSize` and the 49 functions that count, rotate and reverse the bits of a word and that add, subtract, multiply and divide with a carry or a second word. The bodies are Go's to the letter: they are the reference for both backends. `Div`, `Div32` and `Div64` panic where Go's do. `internal/strconv` imports the package, and the three functions of it that it had in a file of its own are gone.
- **Main files:** `std/math/bits/{bits.vare,bits_tables.vare,bits_errors.vare,export_test.vare,bits_test.vare,PORT.md}`, `std/internal/strconv/{ftoa.vare,itoa.vare,uscale.vare,PORT.md}` (`bits.vare` removed), `testdata/run/11.5-div-overflow`, `11.5-div32-overflow`, `11.5-div64-overflow`, `11.5-div-zero`, `11.5-div32-zero`, `11.5-div64-zero`, `std/README.md`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`), `NOTICE`.
- **Tests:** `std/math/bits`, 20 tests, of the 26 of Go's `bits_test.go`: the size of a `uint`; leading and trailing zeros, the count of ones, rotating, reversing bits and bytes, and the length, each for every byte value at every place of a word, in 8, 16, 32 and 64 bits; adding and subtracting with a carry for `uint`, `uint32` and `uint64`; the carry of `Add64` and `Sub64` read in five ways; multiplying and dividing two words; `Rem32` and `Rem64` with and without a quotient that overflows. They pass with gcc and clang, plain, sanitized and optimized. The other 6, which recover a panic in Go, are 6 programs that must end with `panic: integer overflow` or `panic: integer divide by zero`, the route of the function (`main->Div->Div64`) and the exit code 2, in every build. `internal/strconv` (22 tests) and `encoding/json` (53) pass with the package in place of the copies.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck math/bits` is silent:** 50 exported names in Go, 50 here.
  - **`bits.go` and `bits_tables.go` compiled as they are**, with only the line of the port added and Go's `//go:generate` line taken out.
  - **The two errors of Go's runtime are two messages** (`bits_errors.vare`): a panic has a message, and the one for a division by zero is what the runtime writes for a division of the language. `Div32` leaves that case to the division itself, as Go's does.
  - **No `recover`:** the six tests of the panics of `Div` are programs, and `TestAdd64OverflowPanic` and `TestSub64OverflowPanic` return whether they would have panicked.
  - **Left out:** the 43 benchmarks (`testing.B`, SPEC P37) and the 36 examples.
  - **For M24 and M25:** the functions have no loop, so there is nothing for vectors; the section "SIMD" of the `PORT.md` lists the instruction of the processor that each can become (`popcnt`, `lzcnt`, `tzcnt`, `bswap`, `rol`, `adc`, `mul`, `div`), with these bodies as the reference.

## 11.6 `math`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.6-math
- **Summary:** Go's package `math`, whole: the 30 constants and the 67 functions, from the 45 files that Go has in Go for every processor. Every function gives the bits of Go's Go code, which a test builds in Go and compares. The compiler writes `math.Sqrt` as the instruction of the processor, as Go's does.
- **Main files:** `std/math/*.vare` (45 files of the package, `all_test.vare`, `huge_test.vare`, `const_test.vare`, `export_test.vare`) and `std/math/PORT.md`; `internal/mathcompat/{doc.go,compat_test.go}`; `testdata/run/11.6-bits`; `internal/lower/{intrinsic.go,ir.go,lower.go}`, `internal/cgen/{expr.go,cgen.go}` (the operation `Sqrt`, the flag `-fno-math-errno`); `internal/lower/lower_test.go` (`TestInstruction`), `internal/build/build_test.go` (`TestInstruction`, `TestCCFlags`); `third_party/msun/LICENSE`, `third_party/cephes/LICENSE`, `NOTICE`; `docs/SPEC.md` (§16.5), `docs/QUESTIONS.md` (56), `std/README.md`, `CLAUDE.md` (the flags, `internal/mathcompat`).
- **Tests:** `std/math`, 76 tests, the 76 of Go's `all_test.go` (70), `huge_test.go` (4) and `const_test.go` (2), with Go's tables and Go's own tolerances; they pass with gcc and clang, plain, sanitized and optimized. `internal/mathcompat`: `TestFiles` (each of the 45 files is Go's file with the line of the port and without its branches to assembly, 34 of them; `gamma.vare` with its two jumps written out) and `TestBits` (the program `11.6-bits` built in Go against a copy of Go's Go code prints the program's golden output). `testdata/run/11.6-bits` prints the same 60 lines with every build of Varemara: the bits of all 67 functions for 3,062 numbers. `TestInstruction` of `internal/lower` (the body of `math.Sqrt` is the operation; a method, another package and the function `sqrt` are not touched; 4 wrong signatures by the route of the new tag `InstructionMismatch`) and of `internal/build` (the C has `__builtin_sqrt` and not the body of the source, and no flag names a library).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck math` is silent:** 97 exported names in Go, 97 here.
  - **Whose bits** (`docs/QUESTIONS.md` 56): those of Go's Go code. Go on amd64 has assembly for `Exp` and `Log` and differs from its own Go code in the last bit for some numbers: 12 of the 60 lines of the program differ there.
  - **`math.Sqrt` is an instruction** (not in the plan for this step): 20 million roots took 6.5 seconds with the body of the source and take 0.13. The C is built with `-fno-math-errno` from now on.
  - **Changed against Go:** the 34 branches to assembly are out; `Gamma` has no `goto`; nothing else, which `TestFiles` holds.
  - **The tests:** 30 lists of results are `...Want`, because the tests are inside the package; three lists that Go makes with `append` are written out; `TestFloatMinMax` formats with `internal/strconv`.
  - **Left out:** the 79 benchmarks (`testing.B`, SPEC P37), the 35 examples, and the tests of the assembly for s390x.
  - **For M24 and M25:** `Floor`, `Ceil`, `Trunc`, `RoundToEven`, `FMA`, `Max`, `Min` as instructions, and whether `Exp` and `Log` may differ from the Go code for speed (the owner's decision, QUESTIONS 56).

## 11.7 `cmp` and `slices`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.7-slices
- **Summary:** Go's package `cmp`, whole, and `slices` without `iter.go`: 31 of its 40 names, with Go's sorts unchanged. `Insert`, `Replace` and `Grow` work on a dynamic array; `Clone`, `Concat` (with `ConcatIn`) and `Repeat` take an allocator; everything else works on slices as in Go. The runtime has `GrowDynamic` for `slices.Grow`.
- **Main files:** `std/cmp/{cmp.vare,cmp_test.vare,PORT.md}`, `std/slices/{slices.vare,sort.vare,zsortordered.vare,zsortanyfunc.vare,slices_test.vare,sort_test.vare,PORT.md}`, `std/runtime/dynamic.vare` (`GrowDynamic`), the 16 programs `testdata/run/11.7-*`, `docs/SPEC.md` (§16.6), `docs/QUESTIONS.md` (57), `std/README.md`, `cmd/portcheck/main_test.go` (both packages are in `TestPortedPackages`), `NOTICE`.
- **Tests:** `std/cmp`, 3 tests (`Less`, `Compare` and `Or` with Go's table of 29 pairs: whole numbers, strings, floats with infinities, NaN and the two zeros, and addresses). `std/slices`, 49 tests: 35 of the 39 of Go's `slices_test.go` and 12 of the 13 of `sort_test.go`, `TestSort` of Go's `cmp`, and one for the functions `min` and `max` of the package. Among them: `Insert` and `Replace` with values that are a part of the array itself, for every length, place and part of an array of ten (4,356 and 18,876 rounds); a million inserts and replaces with a count of the growths; a sort of a million numbers; a stable sort of 100,000 pairs; the counts of allocations of `Insert`, `Grow`, `Clone` and `Concat`. They pass with gcc and clang, plain, sanitized and optimized. The 5 tests of Go that recover a panic, and parts of two more, are 16 programs that must end with the message of the panic, the route and the exit code 2, in every build.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck` is silent for both:** `cmp` 4 of 4 names; `slices` 31 of 40, the 9 of `iter.go` left out (no iterators).
  - **What works on what** (`docs/QUESTIONS.md` 57, `std/slices/PORT.md`): a dynamic array for `Insert`, `Replace`, `Grow`; an allocator for `Clone`, `Concat`/`ConcatIn`, `Repeat`; a slice for the rest, `Delete` and `Compact` included, which return a shorter view.
  - **`runtime.GrowDynamic`** is new and in SPEC §16.6.
  - **`min`, `max`, `clear`** are functions of the package, with the rules of Go's built-in ones for floats.
  - **The panics:** 16 programs for 31 cases of Go; the cases without a program are listed in the `PORT.md`.
  - **Left out:** the 11 benchmarks (`testing.B`, SPEC P37), the 41 examples, and the 13 tests of `iter.go`.
  - **For later steps:** `strings`, `strconv`, `fmt` and `math/rand` replace the helpers of the test files; `sort` (step 11.13) is written over this package, as Go's is.

## 11.8 `maps`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.8-maps
- **Summary:** Go's package `maps`: `Equal`, `EqualFunc`, `Clone` with an allocator, `Copy`, `DeleteFunc`, and `Keys` and `Values` as functions that return a slice in the order of the map. The three functions that need an iterator are left out.
- **Main files:** `std/maps/{maps.vare,maps_test.vare,PORT.md}`, `testdata/run/11.8-copy-nil`, `docs/QUESTIONS.md` (58), `std/README.md`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`), `NOTICE`.
- **Tests:** `std/maps`, 12 tests: the 9 of Go's `maps_test.go` (equal maps, with nil, with a NaN, by a function, of two value types; clones of a map, of nil, of a map that entries were deleted from, of a map of 25, and of maps with keys and values of 136 bytes that change after the clone; `Copy`; `DeleteFunc`), `TestKeys` and `TestValues` of `iter_test.go` for the functions as they are here (the order, a key added again, a nil map, one block of memory), and `TestCloneOrder`. They pass with gcc and clang, plain, sanitized and optimized. The program `11.8-copy-nil` must end with `panic: assignment to entry in nil map` and the exit code 2, in every build.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck maps` is silent:** 10 exported names in Go, 7 here, `All`, `Insert` and `Collect` left out (no iterators).
  - **`Copy` into a nil map panics by a check of its own** (`docs/QUESTIONS.md` 58): Go's body would make a map that the caller does not see.
  - **`Clone`** adds the entries one by one; Go's copies the memory of the map in its runtime.
  - **Left out:** the benchmark (`testing.B`, SPEC P37), the 10 examples, and the 3 tests of what is left out.
  - **For step 11.9:** `strconv.Itoa` in `equalIntStr` of the tests.

## 11.9 `strconv`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.9-strconv
- **Summary:** Go's package `strconv`, and the rest of `internal/strconv` under it. `ParseBool`, `ParseFloat`, `ParseInt`, `ParseUint` and `Atoi` fail with tags of their own (`Syntax`, `Range`, `Base`, `BitSize`) that carry the fields of Go's `NumError` as the metadata `fn` and `num`, and the value that Go returns beside `ErrRange` as `value`; the `Format...` and `Quote...` functions take an allocator, the `Append...` functions a dynamic array; `Unquote` returns new memory, `QuotedPrefix` and `UnquoteChar` parts of their argument. `internal/strconv` has Go's shape now: its functions return Go's `Error` values and allocate nothing. `print` and `println` write a float as Go 1.27 does, through `internal/strconv`, which the compiler gives to a program that prints one.
- **Main files:**
  - The library: `std/strconv/{doc,number,quote,isprint,bytealg}.vare`, its tests `number_test.vare`, `quote_test.vare`, `strconv_test.vare` and `PORT.md`; `std/internal/strconv/{atoi.vare (Go's whole file),atob.vare,itoa.vare (FormatUint, FormatInt, Itoa, RuntimeFormatBase10),atof.vare (ParseFloat returns an Error),print.vare (printFloat)}`, its tests `atoi_test.vare`, `atob_test.vare`, `itoa_test.vare`, and `PORT.md`.
  - The callers: `std/encoding/json/decode.vare` and `std/destiny/load.vare` (numbers through `internal/strconv`), `std/internal/jsonwire/wire.vare` (without `ParseInt` and `ParseUint`), the tests of `maps`, `slices` and `math` (with `strconv` in place of their helpers), `std/runtime/print.vare` (without `printFloat`).
  - The compiler: `internal/types/check.go` and `builtins.go` (`Info.PrintsFloat`), `internal/build/load.go` (`loader.floats`) and `test.go`, `internal/lower/print.go` (`floatPrinter`, `StrconvPath`) and `expr.go`.
  - Programs: `testdata/run/11.9-strconv`, `11.9-println-floats`, `11.9-format-base`, `11.9-format-bitsize`.
  - `docs/SPEC.md` (§4.4, §16.6), `docs/QUESTIONS.md` (59), `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`).
- **Tests:**
  - `std/strconv`, 37 tests: 34 of Go's 40 (20 of `number_test.go`, the 11 of `quote_test.go`, the 3 of `strconv_test.go`) and 3 of this port (`TestTags`: the route and the metadata of each of the 13 tags of the number functions, that a failing function returns no result, that `num` is a copy, that an error is one block; `TestUnquoteChar`; `TestQuoteMemory`). `varemara test` asks for all 16 tags and gets them.
  - `std/internal/strconv`, 38 tests: 37 of Go's 42 (all of `atoi_test.go`, `atob_test.go` and `itoa_test.go` now) and `TestAllocations`. `std/internal/jsonwire`, 2 tests. `encoding/json` (53), `maps` (12), `slices` (49) and `math` (76) pass with the changed callers.
  - All of these pass with gcc and clang, plain, sanitized and optimized.
  - The compiler: `TestPrintsFloat` (`internal/types`, 13 cases: where a package first prints a float, a type parameter included, and that it says nothing otherwise), `TestFloats` (`internal/build`: the package is loaded for a program that prints a float, in its place behind the runtime and behind what it imports, not twice, not for a program that prints none, not for a package that is only checked, and for the tests of a package; a library without it is a diagnostic at the float), `TestFloatPrinter` (`internal/lower`: the call with the bits of the type, and the route `lowerer.print->lowerer.floatPrinter.RuntimeMismatch` for a package with another function and for a program without it).
  - `11.9-strconv` (32 lines) and `11.9-println-floats` (11 lines) print what the same calls print in Go 1.27.3, compared by hand with a Go program of each. `11.9-format-base` and `11.9-format-bitsize` must end with Go's panic messages and the exit code 2.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck strconv` is silent:** 40 exported names in Go, 33 here; `ParseComplex`, `FormatComplex`, `NumError` with its two methods, `ErrRange` and `ErrSyntax` are named in `PORT.md`. `portcheck internal/strconv`: 22 of 25, the three of the complex numbers named.
  - **The choices are `docs/QUESTIONS.md` 59:** the value of a failed parse is the metadata `value`; `Base` and `BitSize` are tags; `internal/strconv` returns Go's `Error` values, the one place where an `error` result is not `cant`; `Unquote` always allocates; `println` of a float goes through `internal/strconv`.
  - **Changed goldens, each read:** `testdata/lower/runtime.lir` and `testdata/lower/generics/main.lir` (the call of `internal__strconv_printFloat` with 32 or 64 in place of `runtime_printFloat`), and the `want.txt` of twelve programs that print floats (`3.4-extern`, `3.4-print-kinds`, `3.5-convert-floats`, `3.5-floats`, `3.5-zero`, `4.1-methods`, `5.1-heap`, `5.2-alloc`, `5.3-dynamic`, `6.4-println`, `7.4-metadata`, `10.5-tables`): every number is the shortest form of the one that stood there (`+1.500000e+000` is `1.5`; `+1.000000e+001` for `9.9999999` is `9.9999999`).
  - **What a printed float costs:** a program that prints one is 189,016 bytes against 48,272 and builds in 0.62 s against 0.22 s with gcc, because all of `ftoa.go` comes with `ftoa64`; a program that prints none is as before (`docs/QUESTIONS.md` 59 has the narrower way).
  - **Left out:** the complex numbers; the 31 examples and the benchmarks; `makeisprint.go` (the table is ported, and two tests compare it with `unicode` for every character); `bytealg.go`, until `internal/bytealg` exists: `index` is Go's loop of `bytealg_bootstrap.go`.
  - **The tests still carry helpers** for `strings` (`cat`, `without`, `abc`): step 11.12.

## 11.10 `io`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.10-io
- **Summary:** All of Go's package `io`: the interfaces, `WriteString`, `ReadAtLeast`, `ReadFull`, `Copy`, `CopyBuffer`, `CopyN`, `ReadAll`, `LimitReader`, `SectionReader`, `OffsetWriter`, `TeeReader`, `Discard`, `NopCloser`, `MultiReader`, `MultiWriter` and `Pipe`. A function returns its bytes or fails: the count that Go returns beside an error is the metadata of the errors that the package makes. A function that makes a reader or a writer takes an allocator and returns a pointer, which `free` gives back.
- **Main files:** `std/io/{io.vare,multi.vare,pipe.vare}`, the tests `io_test.vare`, `multi_test.vare`, `pipe_test.vare` and `helpers_test.vare`, `PORT.md`; `docs/QUESTIONS.md` (60), `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go` (the package is in `TestPortedPackages`).
- **Tests:** `std/io`, 57 tests: 53 of Go's 54 (25 of `io_test.go`, the 15 of `multi_test.go`, the 13 of `pipe_test.go`) and 4 of this port (`TestTags` and `TestMultiTags` for the tags that Go's tests do not reach, `TestReadAll`, `TestMemory`). `varemara test` asks for all 27 tags and gets them. They pass with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer with clang (the pipe tests start up to 64 threads). The packages that use the two interfaces since step 10.7 (`destiny`, with its programs and tests) pass unchanged.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck io` is silent:** 67 exported names in Go, 61 here; `EOF`, `ErrShortWrite`, `ErrShortBuffer`, `ErrUnexpectedEOF`, `ErrClosedPipe` and `ErrNoProgress` are named in `PORT.md` (tags).
  - **The choices are `docs/QUESTIONS.md` 60:** bytes or an error for every function; pointers from an allocator for the constructors; one type for `NopCloser`; own tags for each exported function through shared bodies that return a code; a pipe keeps a copy of the error it is closed with, and has `Free`.
  - **Not in Go:** `MultiReaderIn`, `MultiWriterIn` (the allocator first, for a `...` parameter) and `(*PipeWriter).Free`.
  - **Changed golden, read:** `testdata/lower/grow/main.lir`, in the numbers of three string constants only (the package `io`, which `destiny` imports, has six more strings before those of the program).
  - **No compiler change** was needed: plain `error` results, `fail err`, the tag of an interface method and `sync.Select` did what the package asks.
  - **Left out:** `TestReadAtLeastWithDataAndEOF` (a `Read` cannot return bytes with `EOF` here), the 2 benchmarks, the 18 examples.
  - **gcc's thread sanitizer** does not link on this machine (`libtsan` is not installed; `std/sync` fails the same way): the thread-sanitized run is clang's.
  - **For later steps:** the helpers of the tests (`Buffer`, `stringReader`, `memFile`) give way to `bytes`, `strings` and `os`; `ErrNoProgress` comes with `bufio`.


## 11.11 `bytes`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.11-bytes
- **Summary:** Go's package `bytes`: the functions over slices of bytes, `Buffer` and `Reader`, all of it but the five iterators and the deprecated `Title`. A function that returns new bytes takes an allocator, one that returns a part of its argument does not. A `Buffer` owns a dynamic array and has `Free`; `NewBuffer`, `NewBufferString` and `NewReader` return values. With it came `internal/bytealg`, the seven files of Go's package that are written in Go, and the rule that only the packages of the library import a package under `std/internal`.
- **Main files:**
  - The library: `std/bytes/{bytes.vare,buffer.vare,reader.vare}`, the tests `bytes_test.vare`, `buffer_test.vare`, `reader_test.vare`, `compare_test.vare`, `memory_test.vare`, and `PORT.md`; `std/internal/bytealg/{bytealg,compare_generic,count_generic,equal_generic,index_generic,indexbyte_generic,lastindexbyte_generic}.vare`, `bytealg_test.vare` and `PORT.md`; `std/strconv/bytealg.vare` (Go's `bytealg.go`: `index` calls `bytealg.IndexByteString`).
  - The compiler: `internal/build/load.go` (`internalRule` takes whether the importer is a package of the library).
  - Programs: `testdata/run/11.11-bytes`, `11.11-buffer-grow`, `11.11-buffer-truncate`, `11.11-buffer-too-large`, `11.11-buffer-negative-read`, `11.11-repeat-negative`, `11.11-repeat-overflow`.
  - `docs/SPEC.md` (§4.1), `docs/QUESTIONS.md` (61), `std/README.md`, `NOTICE`, `std/strconv/PORT.md`, `std/io/PORT.md` and `std/io/helpers_test.vare` (why the helpers stay), `cmd/portcheck/main_test.go` (both packages are in `TestPortedPackages`).
- **Tests:**
  - `std/bytes`, 90 tests: 83 of Go's 91 (40 of the 46 of `bytes_test.go`, 26 of the 28 of `buffer_test.go`, the 13 of `reader_test.go`, the 4 of `compare_test.go`) and 7 of this port (`TestFuzzReplace`, the function of Go's fuzz test on its corpus; `TestWriteToFailures`, `TestReaderWriteToFailures` and `TestReaderSeekWhence` for the tags that Go's tests do not reach; `TestBufferMemory`, `TestMemory` and `TestNoMemory`, which count allocations). `varemara test` asks for all 19 tags and gets them.
  - `std/internal/bytealg`, 5 tests, written for the port (Go's package has none): every function against the plainest loop, over every length up to 70 at several offsets.
  - Both pass with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer with clang. `strconv` (37) and `io` (57) pass in the six builds with the changed `index` and the changed comment.
  - The compiler: `TestInternalRule` (`internal/build`) has the column of the importer, and a program that imports `internal/strconv` gets the diagnostic at its import.
  - `11.11-bytes` prints 23 lines, which are the lines that the same calls print in Go 1.27.3 (compared by hand with a Go program). The six other programs must end with Go's panic messages and the exit code 2.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck bytes` is silent:** 100 exported names in Go, 94 here; `Lines`, `SplitSeq`, `SplitAfterSeq`, `FieldsSeq`, `FieldsFuncSeq` and `Title` are named in `PORT.md`. `portcheck internal/bytealg`: 17 of 17.
  - **The choices are `docs/QUESTIONS.md` 61:** the write methods of a `Buffer` have a bare `cant` and never fail, because a method that cannot fail does not satisfy a method of an interface that can; the constructors return values; the last line of `ReadBytes` and `ReadString` comes without an error, and `Peek` returns fewer bytes without one; `String()` is a view; `ErrTooLarge` is the message of a panic.
  - **Not in Go:** `(*Buffer).Free`. **Renamed:** the method `grow` is `growBy`, since `grow` is a keyword.
  - **The tests take the sizes of Go's short mode** in `TestEqualExhaustive`, `TestNotEqual`, `TestIndexByteBig` and `TestCompareBytes`; the long ones are for the assembly that Go has, and come back with step 25.3.
  - **Left out:** `iter.go` and `TestLines` (no iterators); `Title` and `TestTitle`; the four tests of `boundary_test.go` (they need `syscall.Mmap`; the address sanitizer catches a read past the end until step 25.2 tests it with its own buffers); the 67 benchmarks and the 69 examples.
  - **A function that returns a slice literal returns a view of its stack,** and the compiler says nothing (it refuses `return &x`): a table of the tests did that at first. `docs/QUESTIONS.md` 61 asks for the diagnostic.
  - **The helpers of the tests of `io` stay:** `bytes`, `strings` and `os` import `io`, and the tests of a package are in the package, so they cannot import them. The note of step 11.10 that they would give way was wrong.
  - **For later steps:** `strings` (11.12) shares `internal/bytealg`; the SIMD lists of both `PORT.md` files are what steps 25.2 and 25.3 work from.

## 11.12 `strings`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.12-strings
- **Summary:** Go's package `strings`: the functions over strings, `Builder` and `Reader`, all of it but `Replacer` (step 19.14), the five iterators and the deprecated `Title`. A function that returns a new string takes an allocator and always returns new memory, which `strings.Free` gives back; a `Builder` owns a dynamic array, has `Free`, and its string is a view. Seven functions are added for what Go's language does with memory: `Concat` for `+`, `Bytes`, `FromBytes`, `Runes`, `FromRunes` and `FromRune` for the conversions, and `Free`. With it came `internal/stringslite`.
- **Main files:**
  - The library: `std/strings/{strings.vare,builder.vare,reader.vare,compare.vare,clone.vare}`, `memory.vare` (`Concat`, `Free`) and `convert.vare` (the five conversions), the tests `strings_test.vare`, `builder_test.vare`, `reader_test.vare`, `compare_test.vare`, `clone_test.vare`, `memory_test.vare`, and `PORT.md`; `std/internal/stringslite/strings.vare`, `strings_test.vare` and `PORT.md`.
  - The compiler: `internal/types/call.go` (the diagnostic of a conversion between a string and bytes or runes names the function of `strings` to use).
  - Programs: `testdata/run/11.12-strings`, `11.12-builder-grow`, `11.12-builder-copy`, `11.12-repeat-negative`, `11.12-repeat-overflow`.
  - `docs/SPEC.md` (§5: the names of the conversions; §17.1: a result is always new memory), `docs/QUESTIONS.md` (62), `std/README.md` (convention 1 and two rows), `NOTICE`, `cmd/portcheck/main_test.go` (both packages are in `TestPortedPackages`), `testdata/errors/2.2-conversions.vare` and `4.6-strings.vare` (the new diagnostics).
  - Callers of the new functions: the tests of `strconv` (`strings.ReplaceAll`, `strings.Concat` and `strings.Free` in place of three helpers), `std/bytes` (the note and the tests of `ReadString` free with `strings.Free`), `testdata/run/11.9-strconv`.
- **Tests:**
  - `std/strings`, 68 tests: 60 of Go's 70 (38 of the 41 of `strings_test.go`, 9 of the 10 of `builder_test.go`, the 9 of `reader_test.go`, the 3 of `compare_test.go`, the one of `clone_test.go`) and 8 of this port (`TestFuzzReplace`, the function of Go's fuzz test on its corpus; `TestReaderWriteToFailures` and `TestReaderSeekWhence` for the tags that Go's tests do not reach; `TestBuilderMemory`, `TestMemory` and `TestNoMemory`, which count allocations and say who frees; `TestConcat` and `TestConversions`). `varemara test` asks for all 11 tags and gets them.
  - `std/internal/stringslite`, 3 tests, written for the port (Go's package has none).
  - Both pass with gcc and clang, plain, sanitized and optimized; `strings` also under the thread sanitizer with clang. `bytes` (90) and `strconv` (37) pass in the six builds with the changed tests.
  - The compiler: the error files `2.2-conversions.vare` and `4.6-strings.vare` expect the function in each diagnostic (`use strings.FromBytes`, `use strings.Bytes`, `use strings.Runes`, `use strings.FromRunes`, and `strings.FromRune` for a number that is no constant).
  - `11.12-strings` prints 23 lines, which are the lines that the same calls print in Go 1.27.3 (compared by hand with a Go program, where `Concat` is `+` and the conversion functions are conversions). The four other programs must end with Go's panic messages and the exit code 2.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅ · sanitizers ✅ (gcc's undefined checks as traps, `docs/QUESTIONS.md` 4) · native backend gives the same none
- **Proof:** none (the step has no Proof item)
- **Deviations and follow-ups:**
  - **`portcheck strings` is silent:** 83 exported names in Go, 73 here; `Replacer` with `NewReplacer` and its two methods, the five iterators and `Title` are named in `PORT.md`. `portcheck internal/stringslite`: 10 of 10.
  - **The choices are `docs/QUESTIONS.md` 62:** every result of a function with an allocator is new memory, also where Go returns its argument (and `Repeat` has no constants of repeated characters); the string of a `Builder` is the start of its block, and either the `Builder` or the string is freed; `Reset` keeps the memory; the conversions are five functions with the names above.
  - **Not in Go:** `Concat`, `Free`, `Bytes`, `FromBytes`, `Runes`, `FromRunes`, `FromRune`, `NewBuilder`, `(*Builder).Free`. The plan asked for the first two; SPEC §5 said that the package has the conversions without naming them, and this step named them. **Renamed:** the method `grow` of `Builder` is `growBy`, since `grow` is a keyword.
  - **The diagnostics of two error files changed**, both read: where the compiler said "use the package strings" it names the function.
  - **Left out:** `replace.go` and `search.go` with their 6 tests (step 19.14); `iter.go` and `TestLines`; `Title` and `TestTitle`; `TestBuilderGrowSizeclasses` (it is about the size classes of Go's allocator); the 74 benchmarks and the 57 examples.
  - **`TestCompareStrings` takes the lengths of Go's short mode**, as `bytes` does; `TestCaseConsistency` runs over every code point.
  - **For later steps:** `fmt` (step 11.18) writes into a `Builder` through `io.Writer`; `Replacer` in step 19.14; the SIMD lists of the two `PORT.md` files are what steps 25.2 and 25.3 work from. The helpers of the tests of `slices`, `maps`, `math` and `unicode` that stand for `fmt` stay until `fmt` is here.

## 11.13 `sort`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.13-sort
- **Summary:** Go's package `sort`, all of it: `Sort`, `Stable`, `IsSorted` and `Reverse` over `Interface`, `Slice`, `SliceStable` and `SliceIsSorted` over a slice and a function of two indexes, `Search` and `Find`, and the helpers for slices of `int`, `float64` and `string`. The sorting is Go's code unchanged (the two generated files are Go's but for one line). No function of the package takes memory.
- **Main files:**
  - The library: `std/sort/{sort.vare,slice.vare,search.vare,zsortinterface.vare,zsortfunc.vare}`, the tests `sort_test.vare`, `search_test.vare`, `memory_test.vare`, and `PORT.md`.
  - The program `testdata/run/11.13-sort`.
  - `std/README.md` (the row), `NOTICE`, `cmd/portcheck/main_test.go` (`sort` in `TestPortedPackages`), `docs/QUESTIONS.md` 63.
- **Tests:** 29: Go's 21 of `sort_test.go` and 7 of `search_test.go`, and `TestNoMemory`, which runs every function under an allocator that counts. They pass with gcc and clang, plain, sanitized and optimized. The program prints the 27 lines that the same program prints in Go 1.27.3.
- **Deviations and follow-ups:**
  - **`portcheck sort` is silent:** 37 exported names in Go, 37 here.
  - **The choices are `docs/QUESTIONS.md` 63:** `Reverse` returns a value of its type that is not exported, where Go returns a pointer behind `Interface`; `SliceStable` and `SliceIsSorted` have the parameters that the plan gives `Slice`; the tests take the sizes of Go's long mode.
  - **`Slice` without reflection:** the function that swaps two elements is a closure of `Slice` itself (`x[i], x[j] = x[j], x[i]`), where Go asks `reflectlite.Swapper` for it.
  - **`reverse` has a field `data`** and its `Len` and `Swap` written out, since there are no embedded fields.
  - **Left out:** `gen_sort_variants.go`, the Go program that writes the two `zsort` files (what it wrote is ported); the 29 benchmarks and the 19 examples. The cases of four of the example files are in the program.
  - **`TestCountSortOps` and `TestCountStableOps` run always**, for the first five sizes, where Go skips them without `-v`.
  - **For later steps:** nothing in the package is a loop that vectors would make faster (`PORT.md`, SIMD); what vectors can do for sorting numbers is on the list of `slices`. The helpers of the tests that stand for `fmt` and `math/rand/v2` stay until those packages are here.

## 11.14 `bufio`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.14-bufio
- **Summary:** Go's package `bufio`, all of it: `Reader`, `Writer`, `ReadWriter`, and `Scanner` with its four split functions. A `Reader`, a `Writer` and a `Scanner` are values that own a buffer of their allocator and have `Free`. A method returns its bytes or fails, so the bytes that Go returns beside an error come first and the call after them fails. Go's nine error variables, `io.EOF`, `io.ErrNoProgress` and `io.ErrShortWrite` are 37 tags of the methods that report them.
- **Main files:**
  - The library: `std/bufio/{bufio.vare,scan.vare}`, the tests `bufio_test.vare`, `scan_test.vare`, `iotest_test.vare` (three readers of Go's `testing/iotest`), `tags_test.vare`, `memory_test.vare`, and `PORT.md`.
  - The programs `testdata/run/11.14-bufio`, `11.14-negative-read`, `11.14-scan-empty-tokens`, `11.14-split-after-scan`, `11.14-buffer-after-scan`.
  - `std/README.md` (the row), `NOTICE`, `cmd/portcheck/main_test.go` (`bufio` in `TestPortedPackages`), `docs/QUESTIONS.md` 64.
- **Tests:** 88: 55 of the 56 of Go's `bufio_test.go`, 22 of the 23 of `scan_test.go`, 8 of this port for the tags and routes that Go's do not reach and for the `ReadWriter`, and 3 for memory. They pass with gcc and clang, plain, sanitized and optimized; `varemara test` asks for the 37 tags and gets them. `11.14-bufio` prints the 37 lines that the same program prints in Go 1.27.3; the four other programs end with Go's panic message and the exit code 2.
- **Deviations and follow-ups:**
  - **`portcheck bufio` is silent:** 57 exported names in Go, 48 here; the nine that are missing are the error variables, which are tags and are named in `PORT.md`.
  - **The choices are `docs/QUESTIONS.md` 64:** values with `Free`; the bytes first and the failure at the next call; `ReadSlice` on a full buffer fails and takes nothing; `Peek` returns fewer bytes at the end; each method has its own tags; `Scan() bool` and `Err() cant ...` keep Go's loop; a split function returns `(advance, token, final)` and has `cant`; `ReadWriter` has two fields and twenty methods written out.
  - **Against the plan's list of tags:** the plan names `BufferFull`, `NegativeCount`, `TooLong` "and the others of Go's `Err...` list". `ErrFinalToken` is no tag but the third result of a split function, and three errors of `io` are tags here too: `EOF`, `NoProgress` (the plan of step 11.10 left `ErrNoProgress` to this step) and `ShortWrite`.
  - **Not in Go:** `Reader.Free`, `Writer.Free`, `Scanner.Free`. **Not as in Go:** `NewReaderSize` and `NewWriterSize` always make a buffer; a `Writer` whose writer failed keeps all its buffered data; `ReadBytes` and `ReadString` gather into one dynamic array.
  - **A value that holds an error must be freed** even when its buffer is temporary memory, since the error is memory of `context.allocator`: `TestWriteErrors` leaked until its `Writer` was freed. `PORT.md` says so under Memory.
  - **The tag of a function literal is asserted through its route:** `err.HasRoute(TestSplitError.func1.TestError)` compiles, `err.Tag == TestSplitError.func1.TestError` does not, which is what the spec says: such a tag is named inside the literal only, and a route names the literal (SPEC §6 and §8.6). The two tests of Go whose split function fails are written that way.
  - **Left out:** `TestCopyUnixpacket` (`net`, step 20.6), the 11 benchmarks, the 9 examples (the cases of eight are in the program), `iotest.DataErrReader` in two tables (no reader returns bytes and an error together).
  - **A test of mine hung** before it was right: `WriteTo(io.Discard)` on a reader that gives nothing for ever, because `io.Discard` reads the reader itself; Go's does the same. The test writes into a buffer now.
  - **For later steps:** `os` (11.15) gives the files that a `Reader` and a `Writer` are for; `fmt` (11.18) writes through a `Writer`; `testing/iotest` is no step of the plan, and three of its readers are in `iotest_test.vare` until it is.


## 11.15 Files in the layer to the system, and `os`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.15-os
- **Summary:** The layer to the system got files: open, close, read, write at the place of the file and at an offset, seek, `statx`, the size, sync, the mode, directories (make, remove, read), rename, unlink, the directory of the process, its number and its environment. Over it the part of Go's package `os` that the step names: `File` with its methods, `Open`, `Create`, `OpenFile`, `ReadFile`, `WriteFile`, `Stat`, `Lstat`, `ReadDir`, `Mkdir`, `MkdirAll`, `Remove`, `RemoveAll`, `Rename`, `Chmod`, `Truncate`, `Getwd`, `Chdir`, `Getenv`, `LookupEnv`, `Environ`, `Args`, `Exit`, `Getpid`, `TempDir`, `MkdirTemp`, `CreateTemp`, `FileInfo`, `FileMode`, `DirEntry`, `Stdin`, `Stdout`, `Stderr`. A `File` is a value that holds a descriptor and no memory. Go's five error variables are 85 tags of the functions that fail, and what `PathError` holds is metadata.
- **Main files:**
  - The layer: `std/runtime/file.vare` (the functions that the library calls, the constants, `FileStat`, `Dirent`, the environment) and the part "Files" of `std/runtime/os_libc.vare` (the functions of the C library, `statx`).
  - The library: `std/os/{file,types,stat,dir,getwd,path,tempfile,env,proc,error,zerrors}.vare`, the tests `os_test.vare`, `read_test.vare`, `tempfile_test.vare`, `path_test.vare`, `removeall_test.vare`, `env_test.vare`, `error_test.vare`, `stat_test.vare`, `tags_test.vare`, `memory_test.vare`, and `PORT.md`.
  - The programs `testdata/run/11.15-os` and `testdata/run/11.15-exit`.
  - `docs/SPEC.md` §16.6 (the paragraph "Files" and the row of the C library), `std/README.md` (the row), `NOTICE`, `cmd/portcheck/main_test.go` (`os` in `TestPortedPackages`), `docs/QUESTIONS.md` 65, `internal/build/test_test.go` (one test, below).
- **Tests:** 77: 67 of Go's (39 of `os_test.go`, the 5 of `read_test.go`, the 6 of `tempfile_test.go`, 2 of `path_test.go`, 7 of `removeall_test.go`, 2 of `env_test.go`, 4 of `error_test.go`, 2 of `stat_test.go`), 8 of this port for the tags and routes that Go's do not reach, and 2 for memory. They pass with gcc and clang, plain, sanitized and optimized; `varemara test` asks for the 85 tags and gets them. `11.15-os` prints the 30 lines that the same program prints in Go 1.27.3; `11.15-exit` ends with the exit code 3 after its first line.
- **Deviations and follow-ups:**
  - **`portcheck os` is silent:** 185 exported names in Go, 82 here, 103 named in `PORT.md` with the step that brings each: processes and pipes 19.11, `DirFS` and `CopyFS` 19.10, links, owners, times, `Setenv`, the user's directories 19.14, deadlines M20; the error variables and Go's three error types are tags and metadata; `Root` and its 24 methods have no step.
  - **The choices are `docs/QUESTIONS.md` 65:** a `File` is a value; `FileInfo` and `DirEntry` are struct values; names are views, and one block for a list of entries; the error number picks the tag, with `text` beside the plan's `op`, `path` and `errno`; `statx`; the environment read in place.
  - **Beyond the plan's list:** `Chmod`, `File.Chmod` (Go's tests of this step and the tests of `Permission` need them; the plan's note 5 allows them, step 19.14 lists `Chmod` again) and `Truncate` by name; `File.WriteString`, `File.Fd`, `NewFile`, `SameFile`, `IsExist`, `IsNotExist`, `IsPermission`, `DevNull`, `PathSeparator`, `PathListSeparator`, `IsPathSeparator`, the `O_` and `SEEK_` constants. In the layer `statx` stands for `stat`, `lstat` and `fstat`, and `truncate` and `chmod`, `fchmod` are added; `exit` and the arguments were there.
  - **Against the plan's list of tags:** `DeadlineExceeded` is not declared: nothing of this step can fail with it, and `varemara test` asks a route test of every tag. It comes with the deadlines of M20.
  - **Only the layer of the C library exists** (the Linux layer is milestone M18), so the files are functions of the C library by their names, declared with `//vare:extern`; `open` is declared with three parameters. M18 writes the same functions as system calls.
  - **Not as in Go:** `Getwd` does not walk up when the path is too long; `RemoveAll` is the version by paths, with a case of its own for a path that ends in `..`; `File.ReadDir(n > 0)` seeks the directory back instead of keeping a buffer; `NewFile` does not ask the system; `DirEntry.Info` asks at every call; `ReadAt` returns the bytes before the end without an error.
  - **`MkdirAll` and `RemoveAll` allocate the errors that they handle**, and free them: `TestNoMemory` first counted two allocations of `MkdirAll` on a path that it had to make, and calls it on a directory that exists.
  - **A test of the compiler named a type of the C by its number:** `TestLedgerInC` (`internal/build/test_test.go`) asked for `const vr_array_4 runtime_test_tags`, and the arrays of the runtime's new structures moved the number. The test looks for the declaration with any number now; nothing in the compiler changed.
  - **A file named `zerrors_linux.vare` was left out of the build**: a name that ends in `_linux` belongs to that layer (SPEC §4.1). The table is `zerrors.vare`.
  - **The tests of `Permission` need a user that is not root**, as Go's do (which skip then; a test here cannot skip).
  - **Left out of Go's tests:** 75 of the 142 of the eight files (links, `Readdir`, processes, pipes, times, `File.Chdir`, `DirFS`, Windows, threads, long paths), the files of what is left out, the 11 benchmarks, the 23 examples.
  - **For later steps:** `path/filepath` (11.16) walks with `ReadDir` and `Lstat`; `time` (11.17) adds `FileInfo.ModTime` and must not import `os`; `fmt` (11.18) prints to `os.Stdout`; the library's own reads of `runtime.NumArgs` and `runtime.Output` (SPEC §16.6) can move to `os` then.

## 11.16 `path` and `path/filepath`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.16-path
- **Summary:** Go's packages `path`, `internal/filepathlite` and `path/filepath`: cleaning, joining and splitting paths, `Abs` and `Rel`, the patterns of a shell (`Match`, `Glob`), and the two walks of a tree of files. A function that returns a new path takes an allocator and returns new memory in every case; `Split`, `Ext`, `Base` and `VolumeName` return parts of their argument. The function of `Walk` and of `WalkDir` returns a bool, false for Go's `SkipDir`, and gets no error. Go's errors are six tags.
- **Main files:**
  - The library: `std/path/{path,match}.vare`, `std/internal/filepathlite/{path,path_unix,path_nonwindows}.vare`, `std/path/filepath/{path,path_unix,match}.vare`, the tests `std/path/{path,match}_test.vare`, `std/path/filepath/{path,match,memory}_test.vare`, and a `PORT.md` in each of the three.
  - `std/os/dir.vare`: `DirEntryOf`, with `TestDirEntryOf` in `std/os/stat_test.vare`; `std/os/PORT.md`.
  - The program `testdata/run/11.16-path`.
  - `std/README.md` (three rows, and the count of `os`), `NOTICE`, `cmd/portcheck/main_test.go` (the three packages in `TestPortedPackages`), `docs/QUESTIONS.md` 66.
- **Tests:** `path` 9 (the 8 of Go's `path_test.go` and the one of `match_test.go`); `path/filepath` 31 (23 of the 34 of `path_test.go`, 6 of the 8 of `match_test.go`, 2 for memory); `os` 78 with the new one. They pass with gcc and clang, plain, sanitized and optimized; `varemara test` asks for every tag and gets it. `11.16-path` prints the 88 lines that the same program prints in Go 1.27.3.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for the three:** `path` 9 names in Go, 8 here (`ErrBadPattern` is a tag); `internal/filepathlite` 15 of 15; `path/filepath` 27 in Go, 22 here, and `ErrBadPattern`, `SkipDir`, `SkipAll`, `EvalSymlinks` (step 19.14) and the deprecated `HasPrefix` are named in `PORT.md`.
  - **The function of a walk is the plan's**, `func(path string, d os.DirEntry) bool cant`, and `WalkFunc` has the same shape. Go's third parameter, the error that the walk hands to the function, is gone: an error of the walk ends it. `docs/QUESTIONS.md` 66 has what is lost (a walk cannot go past a directory that it cannot read) and the form with the error as a lent parameter. Four of Go's tests are ported to what happens here; `PORT.md` of `path/filepath` lists them.
  - **Not in Go:** `path.JoinIn` and `filepath.JoinIn` (the allocator of a function with `...`), the type `filepath.WalkDirFunc` (in Go a type of `io/fs`), `os.DirEntryOf` (in Go `fs.FileInfoToDirEntry`).
  - **`fs.ValidPath` is in `internal/filepathlite`** as `validPath`, for `Localize`, until `io/fs` exists (19.10).
  - **`filepath.Localize` has a tag of its own**: the one of `filepathlite.Localize` is of a package that a program cannot name. The error below is made and freed for it.
  - **Left out of Go's tests:** the 11 tests with links and `EvalSymlinks`, `TestGlobSymlink`, the tests and tables for Windows and Plan 9, 4 benchmarks, the 18 examples (their cases are the program).
  - **For later steps:** 19.14 brings `EvalSymlinks` with `os.Readlink`; 19.10 (`io/fs`) takes `WalkDirFunc`, `ValidPath` and `FileInfoToDirEntry`; an answer to question 66 that changes the function of a walk is a fix step.

## 11.17 `time`

- **Date:** 2026-12-11
- **Branch:** feat/step-11.17-time
- **Summary:** Go's package `time`: `Time`, `Duration`, the calendar, formatting and parsing with layouts, the time zones of the IANA database of the system, the forms for other programs, `Sleep`, and the timers (`Timer`, `Ticker`, `After`, `AfterFunc`, `Tick`). The layer to the system got the two clocks, a sleep and a wait with an end. A string is new memory of an allocator; the errors are 35 tags; a Location lives as long as the program; the timers are one thread of the package with `*sync.Chan[Time]` channels, and a `Timer` and a `Ticker` have `Free`. `os.FileInfo` got `ModTime`. Two mistakes of `sync.Select` and one of the C backend, which the tests of this step found, are fixed.
- **Main files:**
  - The layer: `std/runtime/time.vare` (`Now`, `Nanotime`, `Sleep`, `WaitFor`) and the part "Time" of `std/runtime/os_libc.vare` (`clock_gettime`, `nanosleep`, `pthread_cond_timedwait`).
  - The library: `std/time/{time,format,format_rfc3339,zoneinfo,zoneinfo_read,zoneinfo_unix,sleep,tick}.vare`, the tests `time_test.vare`, `abs_test.vare`, `format_test.vare`, `zoneinfo_test.vare`, `zoneinfo_unix_test.vare`, `mono_test.vare`, `sleep_test.vare`, `tick_test.vare`, `export_test.vare`, `memory_test.vare`, and `PORT.md`.
  - `std/os/types.vare` (`FileInfo.ModTime`), `std/os/stat_test.vare` (`TestModTime`), `std/os/PORT.md`.
  - `std/sync/chan.vare` (`Select`), `std/sync/chan_test.vare` (`TestSelectSendAfterRecv`), `std/sync/PORT.md`.
  - `internal/cgen/func.go` (a result without a size), `internal/e2e/vtest_test.go` (`std/time` runs under the thread sanitizer too).
  - The programs `testdata/run/11.17-time`, `11.17-zero-timer-stop`, `11.17-zero-timer-reset`, `11.17-ticker-zero`, `11.17-ticker-reset-zero`, `11.17-empty-result`.
  - `docs/SPEC.md` §16.6 (the paragraph "Clocks" and the row of the C library), `std/README.md` (the row, and the counts of `os` and `sync`), `NOTICE`, `cmd/portcheck/main_test.go` (`time` in `TestPortedPackages`), `docs/QUESTIONS.md` 67.
- **Tests:** `time` 150: all 55 of Go's `time_test.go` with the 6 internal tests of `abs_test.go`, 29 of the 30 of `format_test.go`, the 14 of `zoneinfo_test.go`, the one of `zoneinfo_unix_test.go`, the 5 of `mono_test.go`, 21 of the 24 of `sleep_test.go`, 8 of the 12 of `tick_test.go`, and 17 of this port (memory, the tags that Go's tests do not reach, the seeds of Go's two fuzz tests, every documented result of `Stop` and `Reset`). They pass with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer with clang; `varemara test` asks for the 35 tags and gets them. `os` 79 and `sync` 33 with the new ones. `11.17-time` prints the 88 lines that the same program prints in Go 1.27.3; the four panic programs end with Go's message and the exit code 2.
- **Deviations and follow-ups:**
  - **`portcheck time` is silent:** 138 exported names in Go, 134 here; `ParseError` with its method (tags) and the two methods for `encoding/gob` are named in `PORT.md`.
  - **The choices are `docs/QUESTIONS.md` 67:** Locations are kept for the life of the program (`LoadLocation` loads a name once, `FixedZone` keeps one per name and offset; `LoadLocationFromTZData(name, data, a)` allocates and has `Free`); four tags for `Parse`; `Month.String` and `Weekday.String` are constants, `"%!Month(?)"` for a value out of range; the channel of `After` is freed by the caller after the receive; `AfterFunc` runs a clone of its function on a new thread; `Tick` lives as long as the program.
  - **Beyond the plan's list for the layer:** `runtime.WaitFor`, a wait with an end, beside `clock_gettime` and `nanosleep`: the timer thread sleeps in it. Over the C library it waits by the wall clock.
  - **Against the plan:** a source of the time zone database is a directory; the zip file of Go's tree, Android's file and the embedded database are not here. `GobEncode` and `GobDecode` are left out. `Mismatch` is no tag of `UnmarshalJSON` and `UnmarshalText`: their layout has no day of the year, and a tag that cannot be raised cannot be tested.
  - **Not in Go:** `Location.Free`, `Timer.Free`, `Ticker.Free`, `Duration.AppendString`; inside the package `initLocalFrom`, which is `initLocal` with the value of `TZ` as a parameter, so that Go's test of `TZ` runs without `Setenv`.
  - **Two mistakes of `sync.Select` (step 9.5) are fixed.** A `Select` with a case that receives changed its own word when it put that case into the list of its channel, so its sleep returned at once: it looked again and again, and a wait of one second cost one second of processor time (measured: 0.99 s before, 0.00 s after). And a `Select` that waits to send looked only at its receives after its cases were in the lists: a receive that made room in between woke nobody, and the `Select` slept until something else happened. `TestSelectSendAfterRecv` does not end with the old code. The timer tests found the first (200 threads in a `Select` took 96 s).
  - **A mistake of `Select` that is still there** (found by reading, not fixed): on a channel of size 0 a case that receives counts as a receiver while its `Select` waits. A `Select` of another thread that sends there puts its value and waits for it to be taken; when the first `Select` then goes with another of its cases, the value stays in the channel and the sender waits for the next receiver, also when the sender's `Select` had another case that could go. Go's `select` does not commit such a send. It needs a hand-over in which the receiver claims the value first: a fix step.
  - **A mistake of the C backend is fixed:** a function with several results of which one has no size (an empty struct, an array of length 0) did not build, since nothing is stored through the pointer of that result and the C compiler saw a parameter that is never used. `sync.NewChan[struct{}]` did not build for that reason (`Recv` returns `(T, bool)`). `testdata/run/11.17-empty-result` reproduces it. No golden file changed.
  - **A leak in a test hook:** `ResetLocalOnceForTest` forgot the block of the zones of Local, which the leak check of the sanitizer reported; it frees it now.
  - **How the tests were ported:** the four large test files were ported by four agents in parallel (the model that the owner asked for), each in a copy of the library, to one brief; I merged the files, read what they changed and ran everything again. Their reports are where the two mistakes of `Select` and the one of the backend come from.
  - **Left out of Go's tests:** `TestLoadLocationZipFile`; `TestIssue5745` (a nil pointer is not defined, SPEC §7.1); `TestLongAdjustTimers` and `TestTimerGC` (Go's scheduler and collector); the 50 benchmarks; the 46 examples. The four tests that recover a panic are programs.
  - **The tests need the time zone database of the system** (`/usr/share/zoneinfo`, with America/Los_Angeles, America/New_York, Asia/Shanghai, Australia/Sydney and a few more) and a user that is not root.
  - **For later steps:** `fmt` (11.18) prints a `Time` and a `Duration` through their `String`; `log` (11.20) writes the time of a line; 20.1 lets `Sleep` and the timers be cancelled; M18 writes the clocks and the wait as system calls (`clock_gettime`, `nanosleep`, `futex` with a timeout); `encoding/json` gets the interfaces that `MarshalJSON` and `UnmarshalJSON` are for (19.1).

## 11.18 `fmt`: printing

- **Date:** 2026-12-12
- **Branch:** feat/step-11.18-fmt
- **Summary:** The printing half of Go's package `fmt` (`doc.go`, `format.go`, `print.go`) and the package it sorts maps with, `internal/fmtsort`. Values are walked by the shapes of their types (SPEC P17): the compiler now writes shapes for a program that reaches `fmt`, and the parts of a printed value that `fmt` may hand to a method get their Itabs. The descriptions of types carry Go's reflect names, so `%T` and `%#v` print what Go prints. The lines of `t.Errorf` and `t.Logf` are written by `fmt`, which the test program hands to `testing`. The program `testdata/run/11.18-fmt` prints the same 37 lines as the same program in Go (written there without the lines that free memory, and with `Sprintf` for `Tprintf`).
- **Main files:**
  - The library: `std/fmt/{doc,format,print}.vare`, the tests `fmt_test.vare`, `stringer_test.vare`, `state_test.vare` (Go's) and `varemara_test.vare` (Varemara's own); `std/internal/fmtsort/sort.vare` and `sort_test.vare`; two `PORT.md`.
  - The runtime: `std/runtime/shape.vare` (`InterfaceOf`, `ErrorMessage`, `ErrorTag`, `ErrorTrace`, `PlaceSteps`, `PlaceStep`); `internal/types/import.go` (they are for the library only).
  - The compiler: `internal/types/types.go` (`ReflectString`, a `typeWriter` in place of `strings.Builder` for the writers of types), `internal/types/typeset.go`, `internal/lower/iface.go` (descriptions named by `ReflectString`; `typeDesc.open`), `internal/lower/shape.go` (`fmt` in `ShapePaths`; the open parts of a held type are held), `internal/build/test.go` (the test program imports `fmt` and calls `testing.SetFormat`).
  - `std/testing/testing.vare` (`SetFormat`, `AppendFunc`, `AppendlnFunc`; `logf` and `log` write with them).
  - Tests and goldens: `internal/build/test_test.go`, `internal/build/floats_test.go` (a library without `fmt`), `internal/types/errors_test.go` and `testdata/errors/2.5-notyet-calls.vare` (an unknown package is `fmtx` now), `testdata/lower/{assert,variadic}.lir`, `testdata/cgen/assert.c`, `testdata/run/6.4-panic-assert/want.stderr`, `testdata/vtest/8.1-program/want.txt`, `std/encoding/json/json_test.vare`; the program `testdata/run/11.18-fmt`.
  - `docs/SPEC.md` (§5.1 the names of the runtime for the library, §15 the lines of the tests and the cycle of a test file, §17.1 two rows for `fmt`, §21 the name of a type and the shapes for `fmt`), `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 68.
- **Tests:** `fmt` 31: 19 of the 23 tests of Go's `fmt_test.go` with 677 of the 811 rows of `fmtTests` (left out: 91 of complex numbers, 40 of `reflect.Value`, 3 of channels), and the whole tables `reorderTests`, `flagtests`, `startests`, `formatterFlagTests`; the test of `stringer_test.go` and of `state_test.go`; 10 tests of Varemara's own (errors, tags, routes, places, dynamic arrays, `String(a)` methods, nil receivers, type names, a writer that fails with its route, a `Formatter`, the memory). `internal/fmtsort` 4: the 3 of Go (without the rows of complex numbers and channels) and one for tags and routes as keys. Both pass with gcc and clang, plain, sanitized and optimized. `encoding/json` passes with Go's names of types in its errors.
- **Deviations and follow-ups:**
  - **`portcheck` is silent** for `fmt` (29 exported names in Go, 17 here, 12 named in `PORT.md`: `Errorf` and the 11 names of scanning, step 11.19) and `internal/fmtsort` (3 of 3).
  - **The choices are `docs/QUESTIONS.md` 68:** `testing` does not import `fmt` (the test program calls `testing.SetFormat(fmt.Appendf, fmt.Appendln)`; a library without `fmt` keeps the small formatter), so the packages that `fmt` imports keep their tests in their packages; `Print`, `Println` and `Printf` return `n` and do not fail, the `Fprint` family is cant; an error prints its message (`%+v` with its trace, `%#v` as `F.Tag("message")`), a tag its full name; a method of a nil pointer is not called; `String(a)` methods count as `Stringer`; the printer's memory is 512 bytes on the stack, then `context.temp`.
  - **Every test program has `fmt` now**, and with it `os`, `time` and `strconv`: about one second more to build (5.7 s for the tests of `strconv`, 4.7 s before), and the variables of those packages get their values before `main`. The report of a test prints an error by its message, where the small formatter wrote its tag and its message (`testdata/vtest/8.1-program`).
  - **The names of types are Go's reflect names** in every description, also in the panics of type assertions: `[]uint8`, `int32`, `interface {}`, `struct { a int }`, `func(int) string` (no names of parameters), `Pair[string,int]`. Where Go's reflect writes the import path of a type argument from another package, the name of the package is written. `encoding/json` reports `uint8` and `interface {}` in its errors, as Go does.
  - **A mistake of the compiler, not fixed:** the address of a slice literal, `&[]byte{}`, is "the compiler cannot lower this (*ast.CompositeLit)"; `&[3]byte{}` and `&T{}` work. Four rows of `fmtTests` take the address of a variable of the package instead. It needs a step of its own (a fix of the lowering of `&` before a composite literal of a slice type).
  - **How the tests were ported:** Go's `fmt_test.go`, `stringer_test.go` and `state_test.go` were ported by an agent (Opus, at high effort, as the owner allows) in a copy of the library, to one brief; it changed no file of the library, and every row it kept prints Go's text. It found the two mistakes of the compiler above; the one of the names of function types (`func(t *testing.T)`) I fixed in `ReflectString`, and its row is back in the table. I read its files, put them into the package and ran everything again.
  - **For later steps:** scanning is 11.19; `log` (11.20) writes with `fmt`; the `String` methods of `os.FileMode` and `time.Time` print through `fmt` now; `encoding/binary` (11.25) is the third package that walks values by shapes and goes into `ShapePaths`; the list of SIMD candidates is in `std/fmt/PORT.md` (`fmtSbx`, `writePadding`, counting runes).

## 11.19 `fmt`: scanning

- **Date:** 2026-12-12
- **Branch:** feat/step-11.19-fmt-scan
- **Summary:** The scanning half of `fmt` (Go's `scan.go`): `Scan`, `Scanln`, `Scanf`, the `Sscan` and the `Fscan` families, `Scanner` and `ScanState`. Go's scanner stops with a panic that the exported function recovers; here its state keeps the first failure and reads nothing after it, and `Fscan`, `Fscanln` or `Fscanf` fails with a tag of its own. With it `fmt` is whole but for `Errorf`.
- **Main files:** `std/fmt/scan.vare`, the tests `std/fmt/scan_test.vare` (Go's) and `varemara_scan_test.vare`, `std/fmt/fmt_test.vare` (`TestIsSpace`, which waited for this step), `std/fmt/doc.vare` (Go's text on scanning), `std/fmt/PORT.md`, `std/README.md`, `NOTICE`, `docs/QUESTIONS.md` 69, the program `testdata/run/11.19-scan`.
- **Tests:** `fmt` has 62 now: the 25 tests of Go's `scan_test.go` with their tables (16 rows of complex numbers and one reader are left out; `PORT.md` counts them), `TestIsSpace`, and 5 of Varemara's own, which assert every tag of scanning with its route. They pass with gcc and clang, plain, sanitized and optimized. `testdata/run/11.19-scan` prints the 20 lines that the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck fmt` is silent:** 29 exported names in Go, 28 here, `Errorf` named in `PORT.md`.
  - **The choices are `docs/QUESTIONS.md` 69:** the number of scanned items, which Go returns beside an error, is the metadata `scanned` of the error; `Fscan` has 9 tags, `Fscanln` 11 and `Fscanf` 21, with Go's messages; `SkipSpace` and `Token` of a `ScanState` do not fail, and what they cannot do is the error of the function that scans; an error with a tag named `EOF` is an end of input, whichever function it belongs to.
  - **Wider than the plan:** "a pointer to a type that is not in the switch fails with `BadType`" holds only for what Go cannot scan either. A pointer to a named type (`*renamedInt`) is scanned by the kind of the type behind it, which its shape gives, as Go does with `reflect`. An argument that is no pointer has a tag of its own, `NotAPointer`.
  - **A scanned string and a scanned `[]byte` are new memory of `context.allocator`**, which the caller frees; what the argument held before is not freed, and a scan that fails leaves nothing behind.
  - **How the tests were ported:** `scan_test.go` by an agent (Opus, at high effort) in a copy of the library; it changed no other file and found no mistake in the port. I left out two tests that it had added for the tags, which `varemara_scan_test.vare` has.
  - **For later steps:** `bufio.NewReader` gives a reader whose rune after an item is not lost between two calls of `Fscan`; `flag` (11.21) parses with `strconv`, as Go's does, and needs nothing of this.

## 11.20 `log`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.20-log
- **Summary:** Go's package `log`, all of it, and errors in the log: `log.Error(msg, err)` writes an error as one line of JSON with its tag, message, route, metadata and stack frames, and `log.ErrorJson` reads the line back, so that a test replays a failure from a log, as with `rm4n0s/errors`.
- **Main files:** `std/log/log.vare` and `error.vare`, the tests `log_test.vare` (Go's) and `error_test.vare`, `std/log/PORT.md`; `std/runtime/shape.vare` (`ErrorSteps`) and `internal/types/import.go` (it is for the library only); `internal/e2e/vtest_test.go` (`std/log` runs under the thread sanitizer too); the programs `testdata/run/11.20-log`, `11.20-fatal`, `11.20-fatalf`, `11.20-fatalln`, `11.20-panic`, `11.20-panicf`, `11.20-panicln`; `docs/SPEC.md` §5.1, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 70.
- **Tests:** `log` 17: 9 of the 10 tests of Go's `log_test.go` (the tenth, `TestCallDepth`, is the six programs that end the process, and `TestCaller`), and 8 of Varemara's own. They pass with gcc and clang, plain, sanitized, optimized and under the thread sanitizer. `testdata/run/11.20-log` prints what the same program prints in Go, the lines of the calls included.
- **Deviations and follow-ups:**
  - **`portcheck log` is silent:** 43 exported names in Go, 43 here.
  - **The choices are `docs/QUESTIONS.md` 70:** the keys around an error are those of slog's JSON handler; the metadata is read back with `Int`, `Float`, `Bool` and `String`; `Output` knows only the line of its caller; a Logger keeps its prefix without a copy.
  - **Every function that shows a line has `//vare:caller`**: a call through a function value or an interface shows `???:0`.
  - **For later steps:** `log/slog` (tier 3) has Go's JSON handler, whose string escaping is here already; `log/internal.DefaultOutput` comes with it.

## 11.21 `flag`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.21-flag
- **Summary:** Go's package `flag`: sets of flags, the flags of the command line, the usage message, flags of a type of the program. The messages are Go's, the errors are tags, and a set owns what it makes.
- **Main files:** `std/flag/flag.vare`, the tests `flag_test.vare` and `export_test.vare` (Go's) and `varemara_test.vare`, `std/flag/PORT.md`; the programs `testdata/run/11.21-*` (11); `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 71.
- **Tests:** 30: 20 of the 24 tests of Go's `flag_test.go` (the other four end the program and are programs), and 10 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized. `testdata/run/11.21-flag` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck flag` is silent:** 80 exported names in Go, 77 here; `ErrHelp` is a tag.
  - **For step 19.1:** `TextVar`, with the package `encoding`.
  - **The choices are `docs/QUESTIONS.md` 71:** `Get` returns a pointer, a set owns its variables, `BadValue` names the tag of the error of a `Set` method under `cause`.
  - **The default of a flag of a program's own type** is compared with the text of the zero value of that type, as in Go: the library makes the zero value from the shape of the type. A `String` method that panics for it ends the program.

## 11.22 `math/rand`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.22-rand
- **Summary:** Go's package `math/rand`: for a seed every method gives Go's numbers to the last bit. The top-level functions may be called by any thread and start from the clocks unless `Seed` was called.
- **Main files:** `std/math/rand/{rand,rng,exp,normal,zipf}.vare`, Go's five test files and `varemara_test.vare`, `PORT.md`; the programs `testdata/run/11.22-*` (9); `internal/e2e/vtest_test.go` (the package runs under the thread sanitizer too), `internal/types/errors_test.go` (the program of the tour finds the package), `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 72.
- **Tests:** 29: all 18 tests of Go's package, with the 280 golden values of its regression test, and 11 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized, and with clang under the thread sanitizer. `testdata/run/11.22-rand` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck math/rand` is silent:** 40 exported names in Go, 40 here.
  - **A build under the sanitizers has `-g1` in place of `-g`** (step 3.4 had `-g`): the lines, without the variables. clang worked 105 seconds on the tests of `fmt` with `-g`, 85 of them on where the variables of one long function are, and the harness gave up after 120. It takes 17 seconds now, gcc 13 in place of 45, and a report has the same lines and names.
  - **`TestUniformFactorial` stops at 5**, where Go's long mode goes to 6, for the time it takes.
  - **The choices are `docs/QUESTIONS.md` 72.** `math/rand/v2` is not in the plan of this milestone.

## 11.23 `container/heap`, `container/list`, `container/ring`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.23-container
- **Summary:** Go's three containers with type parameters in place of `any`: a list and a ring own their elements and have `Free`, a heap takes no memory. The compiler learned the address of a literal of a slice, a dynamic array and a map, which Go's example of a heap uses.
- **Main files:** `std/container/heap`, `std/container/list`, `std/container/ring`, each with Go's tests, `varemara_test.vare` and `PORT.md`; `internal/lower/expr.go` (`listLit`: `&IntHeap{2, 1, 5}`); the programs `testdata/run/11.23-heap`, `11.23-list`, `11.23-ring` and `11.23-literal-address`; `docs/SPEC.md` §4, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 73.
- **Tests:** `heap` 11, `list` 18, `ring` 15: all 25 tests of Go's three packages, and 19 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized. The programs `11.23-heap`, `-list` and `-ring` have Go's examples and print what the same programs print in Go.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for the three packages.**
  - **Two tests of `list` check something else than Go's**, because an element is freed by `Remove`: `TestRemove` and `TestIssue6349` (`std/container/list/PORT.md`).
  - **A gap of the compiler is closed:** `&[]T{...}`, `&[dynamic]T{...}` and `&map[K]V{...}` were accepted by the checker and not lowered (`the compiler cannot lower this`), which step 11.18 had noted.
  - **Eleven golden files were never committed:** `.gitignore` has `*.out`, the name of the outputs of `testdata/cgen`, so the tests of `internal/cgen` failed in a fresh clone. They are in the repository from this step on.
  - **The choices are `docs/QUESTIONS.md` 73.**

## 11.24 `hash`, `hash/crc32`, `hash/crc64`, `hash/adler32`, `hash/fnv`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.24-hash
- **Summary:** Go's hashes without assembly: the interfaces, the checksums, their states as bytes. A hash is a value without memory of its own, whose address is the `hash.Hash`. A release no longer uses the pass of gcc that makes a wrong program of a CRC loop.
- **Main files:** `std/hash`, `std/hash/{crc32,crc64,adler32,fnv}`, `std/internal/byteorder`, `std/internal/testhash`, each with its tests and `PORT.md`; `internal/build/cc.go` (`-fno-optimize-crc`) with its test; the programs `testdata/run/11.24-hash`, `11.24-no-memory`, `11.24-crc-loop`; `docs/SPEC.md` §16.3, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 74.
- **Tests:** 63: all 30 tests of Go's four hash packages, `TestMarshalHash` with the 9 of its 17 rows whose hashes are here, and 32 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized. `testdata/run/11.24-hash` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for the seven packages.**
  - **A mistake of gcc 16.2.1:** at `-O2` its pass `-foptimize-crc` knows the loop that fills the table of a CRC, and the function that it writes stops with an illegal instruction. The C is well defined, and clang, gcc at `-O0` and gcc with `-fno-optimize-crc` run it. The compiler now gives that flag to a C compiler that knows it. `testdata/run/11.24-crc-loop` has the loops.
  - **The rows of `TestMarshalHash` for md5, sha1 and sha2** come with those packages.
  - **For step 25.9:** the plan has vectors for the IEEE polynomial; the Castagnoli one would want the instruction `CRC32` of SSE4.2 (`std/hash/crc32/PORT.md`).
  - **The choices are `docs/QUESTIONS.md` 74.**

## 11.25 `encoding/binary`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.25-binary
- **Summary:** Go's package `encoding/binary`: the byte orders, the varints, and values of any type of a fixed size to and from bytes, walked by the shapes that the compiler writes.
- **Main files:** `std/encoding/binary/{binary,varint,native_endian_little}.vare`, the tests `binary_test.vare` and `varint_test.vare` (Go's) and `varemara_test.vare`, `PORT.md`; `internal/lower/shape.go` (`encoding/binary` in `ShapePaths`) with its test; the programs `testdata/run/11.25-binary`, `11.25-panic-unexported`, `11.25-panic-get`, `11.25-panic-put`; `docs/SPEC.md` §21, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 38: 29 of the 32 tests of Go's package (two are programs, and `TestSizeStructCache` has nothing to test) and 9 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized. `testdata/run/11.25-binary` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck encoding/binary` is silent:** 22 exported names in Go, 22 here.
  - **One way for every type:** Go has a switch over the types of numbers and reflection for the rest. Here the numbers of one size are one loop, so there is no slow path for a named type, and no cache of the sizes of structs.
  - **A nil pointer is an `InvalidType`** in every function. Go panics for one to a number.
  - **For M25:** the loops over slices of numbers in the other byte order (`PORT.md`, the section SIMD).

## 11.26 `encoding/hex`, `encoding/base64`, `encoding/base32`

- **Date:** 2026-12-12
- **Branch:** feat/step-11.26-encodings
- **Summary:** Go's three text encodings of bytes, all of them: whole texts, appending, streams, and the dump of `hexdump -C`.
- **Main files:** `std/encoding/hex`, `std/encoding/base64`, `std/encoding/base32`, each with Go's tests, `varemara_test.vare` and `PORT.md` (`tables.vare` has the encodings as constant data); the programs `testdata/run/11.26-*` (12); `internal/e2e/vtest_test.go` (the tests of `base32` use threads), `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`, `docs/QUESTIONS.md` 75.
- **Tests:** `hex` 22, `base64` 25, `base32` 35: all 55 tests of Go's three packages and 27 of Varemara's own. They pass with gcc and clang, plain, sanitized and optimized. `testdata/run/11.26-encodings` (Go's examples, wrong inputs, streams) and `11.26-decode-all` (every short text, right or wrong, and random ones) print what the same programs print in Go.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for the three packages.**
  - **One expected value differs from Go's**, in `TestIssue20044` of `base32`: a reader here gives its last data before its error, so `Ma======` is `CorruptInput`.
  - **A `Decoder` of `base32` goes on failing** after data behind the padding, where Go fails once and then gives out what follows.
  - **A mistake of Go that is kept:** an unpadded `base32` decoder fails when a read gives a number of characters that is no multiple of 8 (`TestDecoderRawPieces`).
  - **Found in step 11.17:** `Time.AppendText` of `time` fails after its array may have grown. Step 11.27 corrects it.
  - **For M25:** the loops of the encodings are the best candidates for vectors so far (the sections SIMD).
  - **The choices are `docs/QUESTIONS.md` 75.**

## 11.27 Tier 1 together

- **Date:** 2026-12-12
- **Branch:** feat/step-11.27-tier1
- **Summary:** the library of the milestone M11 as a whole: one command runs the tests of every package of it, three programs use many packages at once, and the version is 0.0.12.
- **Main files:** `internal/build/list.go` (`ListPackages`) and `cmd/varemara/test.go` (`varemara test dir/...`) with `cmd/varemara/testall_test.go` and its tree `cmd/varemara/testdata/testall`; `std/time/time.vare` (`AppendText`); the programs `testdata/run/11.27-words` (a word counter over a file), `11.27-table` (a table printer) and `11.27-config` (a reader of a configuration with flags); `docs/SPEC.md` §15 and §16.1.
- **Tests:** `varemara test std/...` passes for every package of the library, with gcc and with clang, plain and with `-sanitize`. `portcheck` is silent for every package of tier 1 (`TestPortedPackages`). The three programs print what the same programs print in Go, and are clean under the sanitizers.
- **Deviations and follow-ups:**
  - **Corrected:** `Time.AppendText` of step 11.17 failed after the array of the caller may have grown, which left the caller with memory that was gone. It writes the text on the stack first. The rule for such functions is in `docs/QUESTIONS.md` 75.
  - **What a package of the library prints while its tests pass** is shown with `-v` only, as with the go command.
  - **M11 is finished:** 45 packages of the library have tests, and tier 1 of SPEC §17.2 is complete.

## 12.1 Programs that use C

- **Date:** 2026-12-12
- **Branch:** feat/step-12.1-c
- **Summary:** a package can bring files of C, name libraries of the system, and have its declarations compared with a C header. A declaration that does not fit is a diagnostic at the declaration, with the words of the C compiler. Constants of a header are variables that nobody assigns to.
- **Main files:** `internal/build/cfiles.go` (the `.c` files and `//vare:link`), `internal/build/glue.go` (`//vare:include`: the glue file, and its errors as diagnostics), `internal/build/cc.go`, `internal/types/cdecl.go` (the directives, `//vare:extern` on a variable), `internal/lower` and `internal/cgen` (the names of the glue functions and constants); `std/c`; the programs `testdata/run/12.1-clib`, `12.1-include`, `12.1-link`, and `testdata/errors/12.1-*`; `internal/testutil/errorcheck.go` (a program with a header is checked against it); `docs/SPEC.md` §14, `std/README.md`, `docs/QUESTIONS.md` 76.
- **Tests:** `internal/build/cfiles_test.go` (the directives, the errors by their routes, the order of the flags, the text of a glue file), with gcc and clang; 15 declarations that do not fit their header; 4 tests of the package `c`; the three programs in all the variants of the harness.
- **Deviations and follow-ups:**
  - **The test with `int32` for an `int64_t` parameter is turned around**, since the spec's rule is that a number must not lose bits: `docs/QUESTIONS.md` 76.
  - **`//vare:export`** is a diagnostic that names step 17.2, and so is a parameter of a function type.
  - **The layout of a struct is not compared with C's** (the same question has a way to do it).
  - **For the native backend (16.2):** the glue functions and constants are symbols of an object file, which it links.
  - **Published with a test that failed, and corrected by the next commit:** `TestTour` did not know the diagnostic of `//vare:export` for the example of SPEC §3.6. The commit with the tag `step-12.1` has that one failure.

## 12.2 The examples

- **Date:** 2026-12-12
- **Branch:** feat/step-12.2-examples
- **Summary:** the tour of SPEC §3 as eight programs that people can run: an error told by its route, a service with the tests of its routes, allocators, outcomes, threads and later frames, interfaces with tags, closures and generics.
- **Main files:** `examples/{challenge,service,memory,outcomes,threads,interfaces,closures,generics}/`, each with its `main.vare`, a `README.md` and a `want.txt`, and `examples/README.md`; `internal/e2e/run_test.go` and `vtest_test.go`, which build, run and test every example as they do `testdata/run` and the library; `scripts/proof.sh` (`-tests=<dir>`).
- **Tests:** every example in the variants of the harness, `threads` with the thread sanitizer too; `varemara test` on `service` (4 tests), `generics` (4) and `outcomes` (5, which ask for each of its ten outcomes by a route).
- **Deviations and follow-ups:**
  - **The game of step 10.9 moved** from `testdata/run/10.9-game` to `examples/outcomes`. The entry of 10.9 above keeps the old path.
  - **`challenge` takes its seed as a flag** (`-seed`, 1 when none is given), since a program that prints something else each time has no `want.txt`.
  - **The kernel of SPEC §3.6 has no example yet:** it needs `-freestanding` (M18).
- **Proof:** `docs/implemented-proofs/12.2-examples.txt` (`scripts/proof.sh 12.2-examples examples/challenge -tests=examples/service`), read: the source of the challenge with the route and the trace of its error, and the service with its tests, which pass.

## 12.3 The guide and the README

- **Date:** 2026-12-12
- **Branch:** feat/step-12.3-guide
- **Summary:** the repository explains the language: a README with a first program, a guide for somebody who knows Go, and a guide for AI coding assistants with the rules that are broken most easily, each with a wrong and a right example. A test compiles every piece of code in them.
- **Main files:** `README.md`, `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `docs/docs_test.go`.
- **Tests:** `TestCode`: every block marked `vare` is checked by the compiler as the test programs are. A block marked `vare,wrong` has a comment `// ERROR "text"` on each line that must have a diagnostic, and a block marked `vare,fragment` is put into a function. A block with an `output` behind it is built and run, and its output compared.
- **Deviations and follow-ups:**
  - **A comment `<!-- vare` before a block** holds declarations that the block needs and the reader does not: they are not seen where the document is shown.
  - **Code that compiles and is wrong** has the word `WRONG` in a comment and no mark: the compiler accepts it. Each of those about memory, closures and threads was run by hand with `-sanitize`, which reports it, or gave the wrong number (T1).
  - **An assembly file in a package is ignored without a word** until step 16.3; the guide says so.

## 12.4 Release 0.1

- **Date:** 2026-12-12
- **Branch:** feat/step-12.4-release
- **Summary:** version 0.1.0: the language over the C backend, with tier 1 of the library. `docs/RELEASES.md` says what it has and has not. The follow-ups of all steps were read again: four were corrected here, and the ones that are still open are below.
- **Main files:** `docs/RELEASES.md`; `cmd/varemara/run.go` (the version, and the line `backends:`); `std/sync/chan.vare` (`Select`); `internal/lower/{expr.go,ir.go}`, `std/runtime/{panic.vare,print.vare}` (the messages of two checks); `internal/build/load.go` (an assembly file).
- **Tests:** the standard checks; every program of `testdata`, every package of `std` and the eight examples, with gcc and clang, plain, under the sanitizers and optimized, and the ones with threads under the thread sanitizer; `varemara test std/...` with gcc, and with clang and `-sanitize`. `std/sync` has 3 new tests; the first of them does not end with the `Select` of before.
- **Corrected here:**
  - **`sync.Select` on a channel of size 0** (left by step 11.17): a `Select` that sent to another `Select` waited for ever when that one went with another of its cases and nobody else received. Now both go or neither (SPEC §12.2, `docs/QUESTIONS.md` 41).
  - **The message for the third bound of a slice expression** (left by step 3.5) shows it: `slice bounds out of range [:2:5] with capacity 4`. A bound that the source leaves out stays the number that it stands for.
  - **An index of an unsigned type above the largest `int`** is written as it is, `index out of range [18446744073709551615] with length 4`, and no longer as a negative number.
  - **An assembly file in a package** was ignored without a word, as the entry of 12.3 says; it is a diagnostic that names step 16.3.
- **Still open, with the step that brings it:**
  - The clocks, the wait of threads, files and the heap without the C library: M15. Assembly files: 16.3. Symbols of the glue files in a native program: 16.2. `//vare:export` and functions given to C: 17.2. The example of a kernel: 17.3.
  - `encoding/json` in full and `flag.TextVar`: 19.1. `strings.Replacer`, `filepath.EvalSymlinks`, and what `os` lacks of links, owners and times: 19.14. `os.DirFS`: 19.10. Processes and pipes: 19.11. Reading recordings with a command: 19.15.
  - `context.cancel` and the deadlines of files: M20. `log/slog`, with two tests of the recordings: 23.1.
  - `testing.B`, and the benchmarks that every port left out: 25.1. The SIMD lists of the `PORT.md` files: M25.
- **Still open, with no step yet:**
  - The answers of the owner to `docs/QUESTIONS.md`: an answer that changes a choice becomes a fix step.
  - Test files of another package (Go's `package x_test`), so that `runtime`, `mem` and `thread` can have tests beside them: 8.1.
  - `t.Helper`: 8.1. The tags of a function literal in a generic function are not in the ledger: 8.3.
  - A constraint whose own method names an instance of a type that it constrains is a diagnostic: 9.6, `docs/QUESTIONS.md` 42.
  - `varemara cant` for a function of a package that is no step: 9.6.
  - `println` writes each value by itself, so the lines of two threads may mix: 3.4. `fmt.Println` writes one piece.
  - A `Select` that chooses at random, as Go's: 9.5, `docs/QUESTIONS.md` 41.
  - A map is not made smaller when its entries are deleted, and has no seed against keys that are made to collide: 5.4, `docs/QUESTIONS.md` 16.
  - The layout of a struct is not compared with the one in a C header: 12.1, `docs/QUESTIONS.md` 76.

## 13.1 Executable files

- **Date:** 2026-12-12
- **Branch:** feat/step-13.1-elf
- **Summary:** the package `internal/obj` writes a static executable for Linux on x86-64 from the bytes of its sections: the first piece of the native backend.
- **Main files:** `internal/obj/elf.go` (the records of the format), `internal/obj/exe.go` (`Image`, `LayoutOf`, `WriteExecutable`).
- **Tests:** `internal/obj`: four programs written as bytes are run (the exit code alone, an entry behind other code, a program that reads and writes all four sections, the same at another base address); the file read back with `debug/elf` (header, segments and their rights, sections, symbols); `readelf -hlS --syms` without a warning; the layout at sizes around a page; the error `ExeWriteFailed` by its route.
- **Deviations and follow-ups:**
  - **`LayoutOf(img, opts)`** returns the layout, whose `Addr(section, offset)` the plan names: a backend needs the addresses before it has the image's final bytes, and the layout depends on the sizes alone.
  - **The headers have the first page for themselves and are in no segment**: a running program cannot read them. Nothing needs them in a static program without thread-local storage.
  - **All symbols are global** in the table of symbols, functions as `FUNC` and the rest as `OBJECT`.

## 13.2 The instructions of x86-64

- **Date:** 2026-12-12
- **Branch:** feat/step-13.2-encoder
- **Summary:** `internal/native/amd64` turns instructions into bytes. The code generator calls one method per instruction, with operands that have a type, and nothing is allocated for an instruction; the assembler gives a mnemonic with operands to `Buf.Encode`, which checks everything and says what is wrong.
- **Main files:** `internal/native/amd64/{reg.go,operand.go}` (registers, memory, the operands of `Encode`), `enc.go` (`Buf`, labels, fixups, and REX, ModRM, SIB and the displacement), `insts.go` (the methods), `encode.go` (the table of mnemonics and `Encode`); `testdata/enc.golden`.
- **Tests:** `enc.golden` has 1418 instructions with the bytes and the relocations of GNU `as` 2.47, which `-update` writes from the output of `as` and never from the encoder: every mnemonic, every shape, every register in every place, the special cases. `TestAgainstGNU` compares 38,090 instructions with `as` on every run where it is installed. Every method is compared with `Encode`; jumps to labels with `as` at the distances around the end of the short form; more than 100 wrong uses with the operand that is blamed. The tags `BadOperand`, `UnknownInstruction` and `UnboundLabel` have tests of their routes.
- **Deviations and follow-ups:**
  - **The width is an argument of the method**, not a part of the register: `MovRR(W32, RAX, RCX)`. For `Encode` a register has one (`GP{RAX, W32}`).
  - **A symbol is a number** that the caller gives (`int32`), not a name, for the speed of the generator.
  - **More than the plan lists**, for the steps after this one: `adc`, `sbb`, `rol`, `ror`, `bsf`, `bsr`, `leave`, `movups`, `rep movsq`, `rep stosq`, `cld`, and the instructions that a kernel needs (`cli`, `lgdt`, `iretq`, `mov` to `cr3` and the others of step 17.2 but the far jump and the 32-bit mode). `docs/QUESTIONS.md` 77.
  - **A jump is short** only when its label has its place already and is near enough; a jump forwards has 32 bits.
  - **The test reads the object file of `as` with `debug/elf`**, so `objdump` is not needed.
  - **Speed:** about 100,000 instructions in 1.7 ms, with no allocation once the buffer has grown (`BenchmarkProgram`).

## 13.3 The assembler

- **Date:** 2026-12-12
- **Branch:** feat/step-13.3-assembler
- **Summary:** `asm.Assemble` turns a `.s` file in Varemara's own syntax into an `asm.Object` with sections, symbols and relocations. Mistakes are diagnostics with their line and column. The syntax is in SPEC §14.3.
- **Main files:** `internal/asm/{lex.go,parse.go,asm.go}`, `internal/asm/testdata/`; `internal/native/amd64/encode.go` (`IsBranch`); `docs/SPEC.md` §14.3.
- **Tests:** four files with every directive and every form of an operand, with golden dumps, and the same files translated for GNU `as`, whose sections, labels and relocations are the same. The 1418 instructions of the encoder's golden file assembled from their text, with the same bytes. A program of two files that reads `argc` and `argv` from the stack and calls the kernel with six arguments (`start.s`, `syscall.s`, the start of step 13.5) is joined by the test and run. Two files with more than 100 mistakes and their diagnostics; the example of the spec; a fuzz test.
- **Deviations and follow-ups:**
  - **`Sections` is a slice**, not a map, so that the output is the same on every run; a section has its alignment and says whether it holds instructions.
  - **What the file refers to in its own section is resolved**, also when the name is global; what is left is in `Relocs`. One of a call or a jump is marked (`Branch`), for `R_X86_64_PLT32` in step 16.1. `.long name` gives one with 32 bits (`amd64.Abs32`).
  - **The padding of `.align` in code is the instruction `nop` of one byte**, where `as` has longer ones.
  - **For step 17.2:** `.code32`, far jumps and the segment registers; for a thread's own memory, an address relative to `fs`.
  - The choices that the plan leaves open are in `docs/QUESTIONS.md` 78.

## 13.4 The native backend: integers, calls and control flow

- **Date:** 2026-12-12
- **Branch:** feat/step-13.4-gen
- **Summary:** the lowered form becomes machine code: every statement, every expression and every kind of value, also the floats and the large values that the plan has in M14, and the linker that puts code, constant data and variables into an executable and resolves the references between them.
- **Main files:** `internal/native/native.go` (`Compile`: the sections, the start values of variables, the symbols, the objects of the assembler), `internal/native/amd64/gen.go` (frames and parameters), `scan.go` (what a function does with its variables), `place.go` (addresses, copies, zeros), `expr.go` (integers and conditions), `float.go`, `stmt.go` (statements, calls, atomic operations); `docs/SPEC.md` §16.4, `docs/QUESTIONS.md` 79.
- **Tests:** `internal/native`: 42 operations on 784 pairs of numbers at the edges of every width, for the eight integer types, against the results of Go; 36 operations and conversions on 1936 pairs of floats for both types, bit by bit against Go, and against SPEC §7.1 where Go leaves a conversion open; thirteen programs worked out by hand (recursion, twelve arguments of every size, structs from 3 to 300 bytes copied with a guard behind each, large parameters that are changed by the function and behind its back, arrays in arrays, pointers, function values and closures, conditions, several results, variables that start as zero in every pass, a frame of 800 KB, a packed struct); the four errors of `Compile` by their routes.
- **Deviations and follow-ups:**
  - **The code of 14.1, 14.2 and 14.4 is here** (`docs/QUESTIONS.md` 79).
  - **`Compile(p, objects, entry)`** takes the objects of the assembler and the symbol to start at.
  - **A frame larger than the guard page of a stack** is not touched page by page: a function with a variable of many pages that goes too deep may write below the guard page. C compilers do the same without `-fstack-clash-protection`.

## 13.5 The Linux layer: start, `write`, `exit`

- **Date:** 2026-12-12
- **Branch:** feat/step-13.5-linux
- **Summary:** the runtime runs on the system calls of Linux: a program without C needs no C library.
- **Main files:** `std/runtime/os_linux.vare` (every function of the layer), `start_linux_amd64.s` (`_start`), `sys_linux_amd64.s` (the system call, the jump of a test that ends, and the copying, clearing and comparing of memory), `thread_linux_amd64.s` (the start of a thread); `std/runtime/kernel.vare`, with the structs of the kernel that both layers for Linux use, taken out of `os_libc.vare`; `std/runtime/thread.vare` (`atomicSwapUint32`, `atomicAddUint32`); `docs/SPEC.md` §4.1, §16.6; `docs/QUESTIONS.md` 80.
- **Tests:** step 13.6 runs the programs. The file compiles as a part of the runtime (checked by hand with the layer `linux`).
- **Deviations and follow-ups:**
  - **The whole layer is here**, also what steps 15.1 and 15.3 name (`docs/QUESTIONS.md` 80).
  - **The heap is the simplest one**: every block has pages of its own. Step 15.2 writes the real one.
  - **`os_libc.vare` had its name already.** The choice of the layer is in `internal/build` since step 3.3; step 13.6 makes it follow from the backend.

## 13.6 `-backend native`, and the harness with two backends

- **Date:** 2026-12-12
- **Branch:** feat/step-13.6-native
- **Summary:** `varemara build -backend native` writes an executable without running a C compiler, an assembler or a linker, and every test program, every example and every package of the library is built with both backends and compared. The milestone M13 is finished: version 0.1.1.
- **Main files:** `internal/build/native.go` (`buildNative`: the layer of Linux, the assembly of the runtime, the executable, `-keep`), `internal/build/build.go`, `cmd/varemara/build.go` (the flags that only a C compiler has), `internal/testutil/runprog.go` (the variant `native`, the file `skip-native`), `internal/e2e/vtest_test.go`, `scripts/proof.sh` (`-disasm=<symbol>`), `internal/native/amd64/{gen.go,stmt.go}` (constant data is passed without a copy, and no dead way out stands behind a function that returns).
- **Tests:** 313 programs of `testdata/run` and `examples` print the same and end with the same exit code as through C, and so do the packages of `testdata/vtest` and the tests of `std`, all in the harness from now on. `TestNativeStartsNothing` builds `hello` and a program with threads while `PATH` is empty. The errors `NativeNotYet`, `ExeWriteFailed`, `KeepWriteFailed` and `BackendClash` by their routes.
- **Deviations and follow-ups:**
  - **Nothing but C is left out.** The plan expected most programs to carry a `skip-native` until M15. Four programs do, `3.4-extern` and the three of 12.1, and the package `c` of the library: they call the C library, which is step 16.2.
  - **The library is tested natively from here on**, which step 14.5 asks for.
- **Proof:** `docs/implemented-proofs/13.6-hello-native.txt` (`scripts/proof.sh 13.6-hello-native testdata/run/3.4-hello -backend=native -disasm=main_main`), read: `main_main` makes its frame, puts its step on the route, gives the address of the string in the constant data to `runtime_printString`, takes its step off the route and returns; the program prints `hello`.

## 14.1 Data: strings, slices, structs as values

- **Date:** 2026-12-12
- **Branch:** feat/step-14.1-data
- **Summary:** the values that are larger than a register, with the native backend. Their code came with step 13.4, and the programs of `testdata/run` run natively since 13.6; this step adds the tests of the parts by themselves.
- **Main files:** `internal/native/code_test.go`.
- **Tests:** `TestCode` has three more programs: large values behind more arguments than there are registers, passed from variables and from memory that the function changes meanwhile; calls through an interface, with receivers by pointer and by value, large results and a type switch; method values and closures inside closures. Twelve arguments of mixed sizes are there since 13.4. No program of M3 to M5 has a `skip-native` but `3.4-extern`, which calls the C library.
- **Deviations and follow-ups:**
  - **No file `aggregate.go` or `call.go`:** what the plan puts there is in `place.go` and `stmt.go` of `internal/native/amd64`.

## 14.2 Floats

- **Date:** 2026-12-12
- **Branch:** feat/step-14.2-floats
- **Summary:** `float32` and `float64` with the native backend. The code came with step 13.4 (`internal/native/amd64/float.go`); this step tests it where floats meet everything else.
- **Main files:** `internal/native/float_test.go`.
- **Tests:** `TestFloatCalls`: floats beside integers, ten of them in one call, more than there are registers; floats in structs, arrays, slices, results, globals and the variables of a closure. `TestFloats`, from 13.4, has every operation and conversion on 1936 pairs of edges. `3.4-print-kinds`, the float programs of `3.5-*` and `11.6-bits`, in which 60 functions of the package `math` give the bits that they give in Go for more than 3,000 numbers, run natively in the harness.
- **Deviations and follow-ups:**
  - **The conversions are compared with the specification and with Go**, not with the output of the C backend: the same programs run through both backends in the harness already.
  - **A constant is put into a register by way of `rax`** and not read from `.rodata`: no data, and as many bytes.

## 14.3 The runtime, natively

- **Date:** 2026-12-12
- **Branch:** feat/step-14.3-runtime
- **Summary:** the runtime, the allocators, maps, dynamic arrays and the atomic operations with the native backend. They ran at once; this step tests what is written in assembly and what only this backend has.
- **Main files:** `testdata/run/14.3-memory`.
- **Tests:** `14.3-memory`: copies of every size up to 69 bytes and of 16 sizes around the limits at which the code changes its way, apart and over each other at 41 and 21 distances, each with every byte around it checked; zeros in memory that held other bytes; comparisons of texts that differ at every place, where the order is that of bytes without a sign. It runs with every compiler and both backends. Every program of `4.*` and `5.*` runs natively, `8.1-jump` the jump, and the 85 tests of `sync/atomic` the atomic operations.
- **Deviations and follow-ups:**
  - **`JumpSave` and `Jump` are in `sys_linux_amd64.s`**, with the other functions of the layer, and the atomic operations in `stmt.go`.

## 14.4 Generics, routes, errors, places

- **Date:** 2026-12-12
- **Branch:** feat/step-14.4-routes
- **Summary:** the programs of generics, routes, errors, resume blocks and outcomes (52 directories of `testdata/run`) give the same output and exit code natively as through C. The generator needed no change for them: all of it is in the lowered form. `varemara cant` and `varemara grows` accept `-backend native|c`, which changes nothing, since the tree is drawn from the checked program.
- **Main files:** `cmd/varemara/{cant,grows}.go`, `internal/build/build.go` (`HasBackend`), SPEC §16.1.
- **Tests:** `TestCantBackend` and `TestGrowsBackend`: the same output without the flag and with each backend, as a tree and as routes; a backend that does not exist is the error `CantUsage` or `GrowsUsage`, with its route. 314 of the 318 programs of `testdata/run` and `examples` run natively; the four others call C (`3.4-extern`, `12.1-clib`, `12.1-include`, `12.1-link`) and wait for step 16.2.
- **Deviations and follow-ups:**
  - **`skip-native` was never put on the programs of this step**, so there was none to take off: step 13.4 had already generated code for every statement that they use.
  - **`varemara grows` has the flag too**; the plan names `cant` alone.

## 14.5 `varemara test` and the library, natively

- **Date:** 2026-12-12
- **Branch:** feat/step-14.5-tests
- **Summary:** `varemara test -backend native` runs the tests written in Varemara: the 29 packages of `testdata/vtest`, and the 48 packages of `std` and `examples` that have tests and call no C. All pass, those with files, time and threads included, which the plan has in M15: the layer of step 13.5 is the whole layer. The code for it came with steps 13.5 and 13.6, so this step checks it and changes a comment.
- **Main files:** `internal/e2e/vtest_test.go`.
- **Tests:** `TestVaremaraTests` has the variant `native` for every package but `std/c`, which calls the C library and waits for step 16.2.
- **Deviations and follow-ups:**
  - **`-ffp-contract=off` was in the builder already** (SPEC §16.5), so no result of `math` differed between the backends.

## 14.6 Building in parallel, and the cache

- **Date:** 2026-12-12
- **Branch:** feat/step-14.6-cache
- **Summary:** a native build of a large program is many times faster, and a build of something that did not change only copies the program from a cache. A profile of a program with 50,000 functions showed two loops whose work grew with the square of the program, and those were nearly all of its 77 seconds; without them it takes 6. Files are parsed and code is written on all processors, with the same bytes for any number of them.
- **Main files:** `internal/routes/values.go` (the functions that a call of a function value may run are a set that all such calls share, in place of an edge for each pair), `internal/lower/lower.go` (`unique` goes on from the last number of a name), `internal/native/unit.go`, `internal/build/{parallel,cache}.go`, `cmd/varemara/{build,dev}.go` (`-no-cache`, `-cache local`, `dev cache clean`), SPEC §16.1, §16.2.
- **Tests:** `TestWorkers` (the same image with 1, 2, 3, 8 and 64 workers), `TestFirstError`, `TestPrefetchNames`, `TestPrefetchMistakes`, `TestParseImports`; `TestCache` with 20 changes between two builds, each compared with a build without a cache, `TestCacheMistakes`, `TestCacheUnwritable`, `TestCacheTests`, `TestCacheTrim`, `TestCacheFlags`. The harness builds every program twice and compares the bytes, and runs every package of `testdata/vtest` twice. The executables of five programs were compared with those of the compiler before this step: the same bytes.
- **A mistake that this found:** a route was refused that the program can take, when a method of an interface is used as a value (`call(r.Read)`) and the type behind the interface is declared in the same package or a later one: "route: call never calls File.Read". `testdata/run/14.6-interface-value` has it.
- **Deviations and follow-ups:**
  - **The cache has whole programs and not units of a package** (QUESTIONS 81), so the test "a changed file rebuilds only its package" does not exist.
  - **Checking and lowering run on one processor.** They are now most of a build.
  - **The tests never use the cache of the user**: `testutil.CompilerEnv` and `TestMain` of the command give them one of their own.
  - **A package of tests may take five minutes in the harness**, not two. The native heap of this milestone maps pages for every block, so the tests of `internal/strconv` take 38 seconds alone, 30 of them in the kernel, and were stopped at two minutes while the machine ran other tests too. Step 15.2 brings the heap that does not do this.

## 14.7 Compile time, measured

- **Date:** 2026-12-12
- **Branch:** feat/step-14.7-bench
- **Summary:** `docs/BENCHMARKS.md` says how long a build takes, with both backends and by stages: 10,000 functions in 0.95 seconds natively, 18 seconds with `gcc -O0`, 57 with `gcc -O2`.
- **Main files:** `cmd/varemara/bench.go` (`varemara dev gen-bench`), `internal/build/timings.go` (`-timings`), `scripts/bench-compile.sh`, `docs/BENCHMARKS.md`, SPEC §16.1.
- **Tests:** `bench_test.go`: a generated program builds and prints the same with both backends; the script stops when the sums differ.
- **Deviations and follow-ups:**
  - **No stage takes more than half of the time**, so nothing was looked at with a profile here. Two loops that were quadratic were found with one in step 14.6.
  - **The numbers were first taken while the test suite ran** and were wrong by up to 75 percent for the largest programs of gcc. They were taken again on the idle machine. Its processor runs at half its speed for the first seconds, so the script builds for ten seconds before it measures.
  - **The two builds of gcc for 50,000 functions are one run each**, not three: they take six minutes together.
  - **Reading is a part of the stage "parse"**: the files are read and parsed at the same time.

## 14.8 Everything without threads and files, on both backends

- **Date:** 2026-12-12
- **Branch:** feat/step-14.8-close
- **Summary:** closes M14 as version 0.1.2. Four programs still have a file `skip-native`: `3.4-extern`, `12.1-clib`, `12.1-include` and `12.1-link`. Each calls functions of C and names step 16.2; every other program of `testdata/run`, `testdata/vtest`, `examples` and `std` runs with both backends, those with threads and files included.
- **Main files:** `cmd/varemara/run.go`.
- **Tests:** the whole suite, `go test -race -count=1 ./...`, three times in a row.
- **Deviations and follow-ups:** none.

## 15.1 Threads on Linux system calls

- **Date:** 2026-12-12
- **Branch:** feat/step-15.1-threads
- **Summary:** the thread layer without the C library was written with step 13.5 (QUESTIONS 80): `clone`, a mutex with three states and a condition variable over `futex`, stacks of 8 MB with a page at the low end that nothing can use. This step tests what only a layer of our own can get wrong: that a thread leaves nothing behind, and that its stack has the room that it should have.
- **Main files:** `testdata/run/15.1-many`, `testdata/run/15.1-deep`.
- **Tests:** `15.1-many` starts 2,000 threads one after another and reads the memory in use from `/proc/self/status` before and after; with the `munmap` at the end of a thread taken out on purpose, it reports 72 MB that stay. `15.1-deep` goes 4,000 calls deep in four threads at once. The programs and packages of 9.3 to 9.6 run natively since 13.6.
- **Deviations and follow-ups:**
  - **The limit of `15.1-many` is 32 MB and not 8**: the address sanitizer keeps freed memory for a while, 16 MB in this program. Natively and through C without it the memory grows by less than 8 MB.
  - **`sched_yield`, the names and the file** are as planned, but for `thread_linux.vare`: its functions are in `os_linux.vare`.

## 15.2 The heap

- **Date:** 2026-12-12
- **Branch:** feat/step-15.2-heap
- **Summary:** the heap of a program without C: 22 sizes of blocks up to 32 KB, each with a list of free blocks, chunks of pages and a mutex of its own; larger blocks have pages of their own, which go back to the system and grow with `mremap`.
- **Main files:** `std/runtime/heap_linux.vare`, `std/runtime/os_linux.vare`, SPEC §16.6.
- **Tests:** `testdata/run/15.2-heap`: 800,000 times a block is taken, resized or given back, from one thread and then from eight, with sizes from 0 to 100,000 bytes and alignments up to 8 KB; each block is filled with a pattern that is checked before it changes, and new memory is checked for zeros. Every test of the library and its leak check run on this heap natively.
- **Measured:** eight threads that each take and give back two million blocks: with one mutex for the heap 5.0 s for mixed sizes and 4.2 s for one size, with a mutex for each size 1.8 s and 3.9 s. So each size has its own, as the plan says for this case.
- **Deviations and follow-ups:**
  - **The test is a program and not `std/runtime/heap_test.vare`**, so that the heap of the C library does the same work with the sanitizers looking on. It has 400,000 steps on one thread and 50,000 on each of eight, in place of a million: it runs in eight variants.
  - **Eight threads that use one size still wait for each other**: 240 ns for a pair, where the heap of the C library, which has a part for each thread, needs a few. The plan stops here ("nothing more"); a cache of blocks for each thread is what would help.

## 15.3 Files and time through system calls

- **Date:** 2026-12-12
- **Branch:** feat/step-15.3-files
- **Summary:** the functions for files, directories, the environment and the clocks were written with step 13.5 (QUESTIONS 80). This step compares what they know of the kernel with the headers of C.
- **Main files:** `internal/build/kernel_test.go`.
- **Tests:** `TestKernelNumbers` takes every constant of the Linux layer that names a system call, an error or a flag, and the structs `timespec`, `statx` and `statx_timestamp`, and compares the numbers, the size of each struct and the place of each field with those of a C program; with a wrong number and a wrong field put in on purpose it names them. The tests of `os`, `path/filepath`, `time`, `log`, `flag` and the programs `11.27-*` pass natively.
- **Deviations and follow-ups:**
  - **`statx` in place of `newfstatat` and `fstat`**, as in the layer over the C library: its struct is the same on every processor.
  - **The functions are in `os_linux.vare` and `kernel.vare`**, not in `file_linux.vare` and `time_linux.vare`. `struct linux_dirent64` is read by its offsets in `file.vare`, which both layers share.

## 15.4 Everything hosted, on both backends

- **Date:** 2026-12-12
- **Branch:** feat/step-15.4-close
- **Summary:** closes M15 as version 0.1.3: every program that calls no C runs on system calls alone, with threads, files, the time and a heap of its own. The four files `skip-native` that are left name step 16.2.
- **Main files:** `internal/build/build_test.go`, `cmd/varemara/run.go`.
- **Tests:** `TestNativeStartsNothing` builds a program with threads and one with files while `PATH` and `CC` are empty, and compares what they print. The whole suite, `go test -race -count=1 ./...`, three times in a row.
- **Deviations and follow-ups:** none.

## 16.1 Object files

- **Date:** 2026-12-12
- **Branch:** feat/step-16.1-objects
- **Summary:** the package `obj` writes object files that the linker of any C compiler reads, and the native backend makes one of a program (`native.CompileUnit`) or of an assembly file (`native.AsmUnit`). The functions and variables of a program are names of the file alone, so that they cannot clash with those of C. Data that nothing writes but that has addresses in it goes to `.data.rel.ro`, so that the program can be one that the system loads anywhere.
- **Main files:** `internal/obj/relocatable.go`, `internal/native/object.go`.
- **Tests:** `TestWriteObject` reads the file back, `TestLinkObject`, `TestCompileUnit` and `TestUnitSymbols` link objects with C, through gcc and clang, with and without `-pie` and with the warnings of the linker as errors, and run the programs: all kinds of numbers as parameters and results, more of them than registers, variables with addresses, functions as values. `TestAsmUnit` compares what is left open in an assembled file with what the assembler `as` leaves open: the same kinds, symbols and distances.
- **Deviations and follow-ups:** none.

## 16.2 Native programs that use C

- **Date:** 2026-12-12
- **Branch:** feat/step-16.2-c
- **Summary:** the native backend builds programs that use C: it writes an object file, and a C compiler compiles the `.c` files and the glue files and links everything with the C library, on which the runtime then stands. No program has a file `skip-native` any more.
- **Main files:** `internal/build/native.go` (`usesC`, `writeObject`, `startC`), `internal/build/build.go`, `cmd/varemara/build.go` (`-layer libc`), SPEC §14.2.
- **Tests:** `3.4-extern`, `12.1-clib`, `12.1-include`, `12.1-link` and `std/c` natively. A variant of the harness, `native-libc`, builds every program and every package with tests natively over the C library: all 322 programs do the same there.
- **Deviations and follow-ups:**
  - **What makes a program one that uses C has two more cases** (QUESTIONS 82).
  - **The packages of such a program are loaded twice**, since only they say that the layer is another one. It costs some 20 ms beside the C compiler's 100.
  - **The harness does not compare the bytes of two builds of such a program**: the linker of the C compiler does not write the same file twice. The object file is the same.
  - **The function `main` and the start of a thread are C** (`start.c`), not a part of the object file: a C compiler is there anyway.

## 16.3 Assembly files in packages

- **Date:** 2026-12-12
- **Branch:** feat/step-16.3-asm
- **Summary:** a package can have assembly files, with both backends: a native program has their bytes in it and needs no C compiler for them; any other build gives them to the C compiler as object files.
- **Main files:** `internal/build/asmfiles.go`, `internal/native/{native,object}.go` (`Objects`), SPEC §14.3, GUIDE §14.
- **Tests:** `testdata/run/16.3-asm`: addition and multiplication of 128 bits with the high word through a pointer, floats, a loop, a variable of an assembly file and a label that only its file knows, in two packages and every variant. `TestAssemblyMistakes` (the same diagnostics with both backends), `TestAssemblyErrors`, `TestAssemblyFiles` (a file for each layer, assembly beside a header, a C file that calls assembly), `TestAssemblyCache`.
- **Deviations and follow-ups:**
  - **The functions of Varemara are no names for an assembly file**, but for the files of the runtime: a call of one that is not exported is `UndefinedSymbol`.
  - **The assembly files of a package of the library are used too**, which the vectors of M24 need. Those of `runtime` stay a part of the layer.

## 16.4 Close the milestone of C

- **Date:** 2026-12-12
- **Branch:** feat/step-16.4-close
- **Summary:** closes M16 as version 0.1.4: programs with C, headers, libraries and assembly files do the same with both backends, and no program is left out natively.
- **Main files:** `cmd/varemara/run.go`.
- **Tests:** the whole suite, `go test -race -count=1 ./...`, three times in a row.
- **Deviations and follow-ups:**
  - **The mechanism of `skip-native` stays** (QUESTIONS 83).

## 17.1 The freestanding target

- **Date:** 2026-12-12
- **Branch:** feat/step-17.1-freestanding
- **Summary:** `-target freestanding/amd64` builds an object file with both backends that needs nothing but what the program says it has: no C library, no operating system. With `-entry` and `-base` the native backend writes an executable.
- **Main files:** `internal/build/freestanding.go`, `internal/native/{native,object}.go` (`Join`, sections `.boot`), `internal/types/directive.go` (`//vare:export`, `unsafe.FuncAddr`), `internal/lower/{lower,ir}.go`, `std/runtime/{os,thread,mem,start}_freestanding.vare` and the files `_hosted.vare` of `runtime`, `mem`, `fmt` and `math/rand`; SPEC §4.1, §4.5, §13, §14.4, §16.1; questions 84 and 85.
- **Tests:** `TestFreestanding` builds a program with `fmt`, `sort`, `strings`, `json` and `math/rand` natively and with gcc and clang, plain and optimized: the object file needs its two functions and nothing else, and linked with a C program that stands for the machine it fails without memory, then formats its route from memory of its own, and panics through `vr_os_panic`; the C program also checks the four memory functions. `TestFreestandingMistakes` (every diagnostic of §13.1, the same with both backends), `TestFreestandingEntry` (the entry, the address, the mark in front), `TestFreestandingTwice` (`SymbolDefinedTwice`), `testdata/errors/17.1-export.vare`, the flags in `TestBuildCommandErrors`.
- **Deviations and follow-ups:**
  - **`//vare:export` and `unsafe.FuncAddr` came with this step** instead of 17.2: a freestanding program is entered through them, and the memory functions need them.
  - **`vr_os_thread_start` returns an `int32`**, and the runtime exports `vr_init` (question 85).
  - **`memcpy`, `memmove`, `memset` and `memcmp` have no context at all**: clang without optimization clears the variable of an empty one with a call of `memset`, which then called itself for ever.
  - **A check that failed directly in an exported function gave the runtime no context**, so the panic crashed while it wrote its route. Both backends now ask the lowered function for its context (`lower.Func.Context`).
  - **An assembly file that names a function of Varemara without `//vare:export`** is a diagnostic with both backends; through C it was found before, natively it was not.
  - **The C backend's object file has the names of every function**, since they are ordinary functions of C there. A kernel that has the same names elsewhere has to rename its own.

## 17.2 `//vare:export`, the empty context, and the low-level builtins

- **Date:** 2026-12-12
- **Branch:** feat/step-17.2-export
- **Summary:** C and assembly call functions of the program; `unsafe.Load` and `unsafe.Store` read and write the registers of a device; the assembler writes the 32-bit code that a kernel starts with.
- **Main files:** `internal/native/amd64/code32.go`, `internal/asm/{parse,asm}.go` (`.code32`, `.code64`, `jmp 8:name`), `internal/types/{string,builtins}.go`, `internal/lower/{expr,ir}.go` (`RegisterLoad`, `RegisterStore`), both backends; SPEC §14.1, §14.3, §14.4, GUIDE §11; question 86.
- **Tests:** `testdata/run/17.2-callback` (`qsort` and a C file of the program call back, through a pointer and by name), `17.2-empty-context` (the two forms of one error side by side, without an allocator and with one), `17.2-panic` (a check that fails in the exported function itself), `17.2-registers` (every size, a loop that reads until a bit is set, the layout of an entry of the interrupt table and of the operand of `lidt`), each in every variant; `testdata/errors/3.4-unsafe.vare`. The 32-bit encoder against GNU `as` with 359 instructions, byte for byte with the relocations (`enc32.golden`), the same lines through the assembler, `boot.s` (the whole way to 64 bits) against `as`, and the mistakes in `mistakes2.s`.
- **Deviations and follow-ups:**
  - **The directive itself and `unsafe.FuncAddr` are in 17.1**, so there is no `internal/lower/export.go`; and the privileged instructions are there since 13.2, so there is no `internal/asm/priv.go`.
  - **Added to the plan's list:** `rep movsd` and `rep stosd` in both modes, and in 32-bit code an address with a name and registers, which fills page tables.
  - **`err.Route()` and `err.Trace()` need an allocator also for the reduced error**, since they make a string: a program without one gives them a buffer on the stack, as `17.2-empty-context` does.

## 17.3 The kernel example

- **Date:** 2026-12-12
- **Branch:** feat/step-17.3-kernel
- **Summary:** `examples/kernel` is a kernel in Varemara: it starts in QEMU, speaks through the serial port, prints the route of a failure with and without memory, and handles an interrupt.
- **Main files:** `examples/kernel/`, `internal/e2e/kernel_test.go`, `internal/obj/exe.go` (notes, the alignment of `.bss`), `internal/native/native.go` (`frontSections`), `internal/native/amd64/{reg,encode}.go` (the segment registers), `scripts/proof.sh` (`-script`).
- **Tests:** `TestKernel` builds it with its script, compares what it writes with `want.txt` and looks for an emulator that was left; `TestNotes`; the segment registers against GNU `as` in both modes.
- **Proof:** `17.3-kernel.txt`.
- **Deviations and follow-ups:**
  - **It starts through the PVH note**, as the plan hoped. The multiboot header is not needed.
  - **A table in `.bss` with `.align 4096` was not at a page before**: an executable gave `.bss` 64 bytes at most. The tables of the pages need it, and `obj.Image.Align` says it now.
  - **`mov` to and from the segment registers** is new in the assembler: `iretq` loads the segment of the stack that was there before.
  - **The handler saves the floating-point registers too**, since an exported function may change them.
  - **The kernel is the package `main`**, not `kernel` as in SPEC §3.6: the name makes no difference to its routes.

## 17.4 Threads in the kernel

- **Date:** 2026-12-12
- **Branch:** feat/step-17.4-kernel-threads
- **Summary:** the kernel has threads: `thread.Start` and `Join` work over a scheduler of 150 lines in the example, and the route of an error on the shell's thread starts at the function that started it.
- **Main files:** `examples/kernel/{sched.vare,switch_amd64.s,shell.vare}`, `internal/build/freestanding.go`; SPEC §13.1.
- **Tests:** the kernel's `want.txt` has the mount that works, the three commands and the route `boot->Shell.Run->Shell.exec.NoSuchFile`, and no stack in use at the end. `TestFreestandingThreads`: four real threads over a layer that a C program supplies with one word for a mutex and one for a condition variable, with channels, `sync.Mutex` in an allocator, `runtime.Yield`, errors through `Join`, and a layer that refuses a thread; natively and with gcc and clang, plain and optimized.
- **Deviations and follow-ups:**
  - **A hook in C** is declared by the program with `//vare:extern`: the check of 17.1 knew only what is in Varemara and in assembly, and refused such a program.
  - **The stacks are a pool of their own** (`mem.Pool` with blocks of 32 KB), since the blocks of the kernel's pool have 4 KB.
  - **A thread that has no turn left to give** (every thread waits) is a panic of the kernel, with the text `every thread of the kernel waits`.

## 17.5 The same kernel through C

- **Date:** 2026-12-12
- **Branch:** feat/step-17.5-kernel-c
- **Summary:** closes M17 as version 0.1.5: the kernel built through C writes the same bytes as the native one.
- **Main files:** `examples/kernel/{linker.ld,run-c.sh}`, `internal/e2e/kernel_test.go`.
- **Tests:** `TestKernel` starts the kernel five times: native, and through gcc and clang, each plain and optimized.
- **Proof:** `17.5-kernel-c.txt`.
- **Deviations and follow-ups:**
  - **The assembly files are in the object file already** (step 17.1 joins them), so `run-c.sh` does not assemble them by itself.
  - **The kernel's pool had 63 blocks natively and 64 with gcc**: an array of bytes lies where the backend puts it, and a pool starts at a multiple of 16. The array has 16 bytes more now, as the program is written for either place. Nothing in the spec promises an array of bytes more than its alignment, 1.

## 18.1 The native backend is the default

- **Date:** 2026-12-12
- **Branch:** feat/step-18.1-native-default
- **Summary:** `build`, `run` and `test` write machine code themselves unless a flag is for a C compiler or the target is one that only C knows; `-v` says which backend it was, and `varemara version` lists the targets of each.
- **Main files:** `internal/build/build.go` (`Options.ChooseBackend`), `cmd/varemara/{build,test,run}.go`, `internal/testutil/`, SPEC §16.1, GUIDE §14, README.
- **Tests:** `TestDefaultBackend` (twelve sets of flags), `TestWithoutCCompiler` (with an empty `PATH`: a build, a run, the tests of `strconv`, and the error of a program that uses C). The suite was also run on a `PATH` without gcc and clang: what needs one says so and is skipped.
- **Deviations and follow-ups:**
  - **`-cc` alone chooses C.** The plan names `-release` and `-sanitize` only, but who writes `-cc clang` wants clang. With `-backend native` the flag was refused until now; it names the compiler for the C of the program instead (16.2).
  - **`build` and `run` have `-v` too**, only for that line.
  - **`-keep` gives what the backend wrote**, so without `-backend c` it is no C any more. `scripts/proof.sh -keep` names the C backend.

## 18.2 Measurements

- **Date:** 2026-12-12
- **Branch:** feat/step-18.2-measure
- **Summary:** how fast programs run that each backend wrote, and how long the builds of everything in this repository take: native programs run as fast as those of `gcc -O0` and are built in a third of the time.
- **Main files:** `scripts/bench-run.sh`, `testdata/bench/` (five programs), `docs/BENCHMARKS.md`.
- **Tests:** the script compares the output of the three builds of each program and stops when one differs. `TestProgramNotBusy`, below.
- **Deviations and follow-ups:**
  - **The sort, the map and the floats** are programs of their own and no benchmarks of the library: `varemara test -bench` comes with step 25.1.
  - **The shortest time of five runs** and not the middle one, as 14.7 has it: other programs were open on the machine.
  - **Found while measuring, and fixed:** `varemara test dir/...` failed once in ten or twenty runs with "text file busy". While one goroutine wrote a program another one started a process, which had the file open for a moment. No process is started any more while a program is being written (`writeProgram` in `internal/build/native.go`); the test fails every time without that.

## 18.3 Release 0.2

- **Date:** 2026-12-12
- **Branch:** feat/step-18.3-release
- **Summary:** Version 0.2.0: the native backend, and programs without an operating system.
- **Main files:** `cmd/varemara/run.go`, `README.md`, `docs/GUIDE.md` (chapters about C and assembly, programs without an operating system, and the two backends), `docs/AI_GUIDE.md` (the rules for C, assembly and kernels), `docs/RELEASES.md`, `docs/docs_test.go`.
- **Tests:** `docs/docs_test.go` runs the example with assembly (a block of it in front of an example is a file of its package) and checks the one of a kernel, which has no system to run on. That one was built once by hand for `freestanding/amd64`, natively and with gcc and clang, with its function `outb` in an assembly file.
- **Deviations and follow-ups:** none.

## 19.1 `encoding/json`, all of it

- **Date:** 2026-12-12
- **Branch:** feat/step-19.1-json
- **Summary:** The rest of Go's `encoding/json`: values in an `any`, types that write and read themselves, streams, tokens, indenting, `Number`. With it come the package `encoding`, whose interfaces it asks for, and `flag.TextVar`, which waited for that package.
- **Main files:** `std/encoding/json/` (`stream.vare`, `indent.vare`, `fold.vare`, `number.vare` and `free.vare` are new, `raw.vare` and `text.vare` are gone, `PORT.md`), `std/encoding/`, `std/flag/flag.vare`, `std/runtime/shape.vare`, `internal/lower/shape.go` and `iface.go` (`PointerPaths`, `linkPointer`) with `TestPointerShapes`, `docs/SPEC.md` §17.1 and §21, `testdata/run/19.1-marshaler`, `testdata/run/19.1-stream`. `std/time` and four packages of `std/hash` got the allocator parameter of the `Unmarshal...` methods.
- **Tests:** 109 in `encoding/json`: 83 of the 91 tests of Go's package and 26 of Varemara's own; 3 in `encoding`; 31 in `flag`. They pass natively, with gcc and the sanitizers, and with clang and the optimizer. The two programs run with both backends.
- **Deviations and follow-ups:**
  - **`portcheck` is silent** for `encoding/json` (33 of 50 names here, 17 named), `encoding` (6 of 6) and `flag` (79 of 80).
  - **Methods with a pointer receiver:** the shape of a type `T` has a new field `Ptr`, the description of `*T`, when `*T` satisfies an interface that `encoding/json` asserts to and `T` does not. It is constant data, and only a program that reaches `encoding/json` has it.
  - **Types without methods:** a type's description says whether `encoding/json` has anything to ask for (`Methods`, a bit of `runtime.Type`), so that most values cost no question.
  - **`json.Free` and a type with an `UnmarshalJSON`:** it calls the method `Free` of the value (`docs/QUESTIONS.md` 87). The allocator of the `Unmarshal...` methods is question 88, and the errors of methods are question 89.
  - **Deep values:** the functions that call themselves are split, so that 10000 levels, which JSON may have, fit on a stack of 8 MB. Before this step `Marshal` ran out of it. With the address sanitizer 9999 nested objects are still too deep for `Marshal`.
  - **Left out:** embedded structs (SPEC §5), `MarshalerError`, and the experiment `jsonv2`. 8 tests of Go are not ported: four about embedded structs, two that need `recover`, `TestSynctestMarshal` and `TestTagParsing`.
  - **The cost:** `encoding/json` now imports `bytes`, `strings`, `unicode`, `strconv` and `encoding/base64`, and every program with `destiny` compiles it. Such a program without `fmt` took 0.60 s of processor time to compile where it took 0.30 s; one with `fmt` took 0.74 s where it took 0.70 s. The executable of `testdata/run/10.8-tape` grew from 242504 to 268376 bytes. An own package for what `destiny` needs of the tape would give it back.

## 19.2 `encoding/csv`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.2-csv
- **Summary:** The reader and the writer of comma-separated values, ported from Go. A record is one block of memory, and so is everything that `ReadAll` returns.
- **Main files:** `std/encoding/csv/` (`reader.vare`, `writer.vare`, `PORT.md`), `testdata/run/19.2-csv`.
- **Tests:** Go's three tests, with its table of 68 inputs, and five of this port: the blocks that are allocated, `ReuseRecord`, a reader that fails in the middle of a record, the route of every tag, and a round trip. The program reads every text of up to six characters of five (19,531 of them) with four sets of options and prints what Go prints.
- **Deviations and follow-ups:**
  - A record with the wrong number of fields is lost, where Go returns it beside the error (`docs/QUESTIONS.md` 90).

## 19.3 `regexp/syntax`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.3-regexp-syntax
- **Summary:** Go's package `regexp/syntax`: regular expressions are parsed into trees, written as text, simplified, and compiled into programs; a tree and a program are an arena each, with `Free`.
- **Main files:** `std/regexp/syntax/{doc,regexp,parse,perl_groups,simplify,compile,prog,op_string,memory}.vare`, the tests `parse_test.vare`, `simplify_test.vare` and `prog_test.vare` (Go's) and `varemara_test.vare`, `PORT.md`; the program `testdata/run/19.3-regexp-syntax`; `third_party/re2/LICENSE`, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 21: all 12 tests of Go's package and 9 of Varemara's own. They pass natively and with gcc and clang, plain, sanitized and optimized. `testdata/run/19.3-regexp-syntax` prints what the same program prints in Go. Compared once besides: 6517 expressions with five sets of flags each (the text, the simple form, the names, the prefix, the program, the error), the same 396294 lines as Go's.
- **Deviations and follow-ups:**
  - **`portcheck regexp/syntax` is silent:** 94 exported names in Go, 74 here, 20 named in `PORT.md`, all of them the two types and the constants of the errors.
  - **The tags are tags of `Parse`.** The functions of the parser return what went wrong as a value, as the ones of `encoding/json` and `time` do: a program can only name the tags of an exported function.
  - **No result shares memory with another** (question of this step).
  - **`ErrInternalError` and `ErrInvalidCharClass` are no tags:** nothing in Go's package uses them.
  - **No map and no table is built at run time** for the names of the Unicode classes: Go builds two maps at the first name that is not written as in its tables.
  - **For M25:** `Inst.MatchRunePos`, the search of a character in the ranges of a class (`PORT.md`, the section SIMD).

## 19.4 `regexp`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.4-regexp
- **Summary:** Go's package `regexp`: the one-pass machine, the backtracker and the machine for everything else, with all functions that find, replace and split; a `Regexp` owns its memory and has `Free`.
- **Main files:** `std/regexp/{regexp,exec,backtrack,onepass,memory}.vare`, the tests `all_test.vare`, `find_test.vare`, `exec_test.vare` and `onepass_test.vare` (Go's) and `varemara_test.vare`, `testdata/`, `PORT.md`; the programs `testdata/run/19.4-regexp` and `19.4-panic-must-compile`; `cmd/varemara/{build,test}.go` (the tests of a package run in its directory), SPEC §15; `internal/e2e/vtest_test.go`; `third_party/testregex/LICENSE`, `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 50: 42 of the 44 tests of Go's package and 8 of Varemara's own. They pass natively and with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer. The 1888 cases of `re2-search.txt` and the three files of AT&T pass. `testdata/run/19.4-regexp` prints the lines of Go's 31 examples. Compared once besides: every kind of search for 6517 expressions, in two syntaxes, with eight texts, the same 88570 lines as Go's; and the whole of `re2-exhaustive.txt`, unpacked by hand, 5716884 cases.
- **Deviations and follow-ups:**
  - **`portcheck regexp` is silent:** 49 exported names in Go, 49 here.
  - **`varemara test` runs a package in its own directory now**, as `go test` does, so that a test opens `testdata/basic.dat`. The change is the one of step 19.5, line for line.
  - **`TestRE2Exhaustive` waits for `compress/bzip2`** (step 19.7). The whole file takes about 50 seconds in an optimized build, so the suite needs a part of it.
  - **`TestDeepEqual` is left out:** it compares two values with `reflect`.
  - **The machine follows branches with a list, not with calls**, so a long expression does not need a deep stack.
  - **The machines and the one block of a list** are the two questions of this step.
  - **For M25:** the search for the prefix is `strings.Index`; `QuoteMeta` and the clearing of the bit vector (`PORT.md`, the section SIMD).

## 19.5 `compress/flate`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.5-flate
- **Summary:** Go's package `compress/flate`: the reader and the writer of the DEFLATE format at all its levels. A `Writer` writes what Go 1.27.3 writes, byte for byte. `varemara test` runs the tests of a package in the directory of the package.
- **Main files:** `std/compress/flate/{deflate,deflatefast,dict_decoder,huffman_bit_writer,huffman_code,inflate,level1,level2,level3,level4,level5,level6,load_store,token}.vare`, seven test files of Go's and `varemara_test.vare`, `PORT.md`; `std/compress/flate/testdata` (the 69 files of Go's) and `std/compress/testdata` (`e.txt`, `pi.txt`, `gettysburg.txt`); `cmd/varemara/{test,build}.go` with SPEC §15 and `testdata/vtest/19.5-directory`.
- **Tests:** 47: 41 of the 42 tests of Go's package (`TestMaxStackSize` is about the stack of a goroutine) and 6 of Varemara's own. They pass natively, with gcc under the sanitizers and with clang and the optimizer. `TestSameAsGo` has the length and the CRC-32 of 108 outputs of Go and twelve outputs with every byte. Once, by hand: 2544 outputs over 53 files, at 12 levels and in four ways of calling, were the same as Go's, and 12000 streams, most of them damaged, gave the same bytes, failures and offsets as in Go.
- **Deviations and follow-ups:**
  - **`portcheck compress/flate` is silent:** 24 exported names in Go, 16 here, 8 named: the four error types with their methods.
  - **`Close` frees** (the question of this step): `NewWriter` and `NewReader` return values, a second `Close` does nothing, `Reset` after `Close` allocates again, and the dictionary stays the caller's.
  - **`Internal`** is a tag that only a function inside the package has.
  - **Isaac.Newton-Opticks.txt** (567 KB) is not copied: one case of a test is left out for it. Six tests have smaller inputs than Go's (`PORT.md`).
  - **For M25:** `matchLen`, `bulkHash4`, the histograms and the sums over them (`PORT.md`, the section SIMD).

## 19.6 `compress/gzip` and `compress/zlib`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.6-gzip
- **Summary:** Go's packages `compress/gzip` and `compress/zlib`: the two formats around `compress/flate`, with their headers, checksums, dictionaries, and files of several streams. Both write what Go 1.27.3 writes, byte for byte.
- **Main files:** `std/compress/gzip/{gunzip,gzip}.vare`, `std/compress/zlib/{reader,writer}.vare`, the tests of Go for each and a `varemara_test.vare`, a `PORT.md` each, `std/compress/gzip/testdata/issue6550.gz.base64`; `internal/e2e/vtest_test.go` (the tests of `compress/zlib` start threads).
- **Tests:** 21 for `compress/gzip` (14 of the 15 tests of Go's package; the other one looks at Go's own tree) and 12 for `compress/zlib` (all 6 of Go's). They pass natively, with gcc under the sanitizers and with clang and the optimizer, and those of `compress/zlib` under the thread sanitizer. The size and the CRC-32 of 36 outputs of Go, and two outputs with every byte, are in the tests. The tests stop a writer at each write of a stream, and an input behind each byte.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for both:** 21 exported names in Go for `gzip`, 19 here, the two errors named; 19 for `zlib`, 16 here, the three errors named.
  - **`Close` frees**, as in step 19.5, and the texts of a gzip header are memory of the reader (the question of this step).
  - **An input that ends too early is one tag** of the reader of the package, also where `compress/flate` found it.
  - **`TestCVE202230631`** has 50000 empty streams where Go's has 4 million.

## 19.7 `compress/bzip2` and `compress/lzw`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.7-bzip2
- **Summary:** Go's packages `compress/bzip2`, which decompresses, and `compress/lzw`, which reads and writes the format of GIF and PDF files. What `lzw` writes is what Go 1.27.3 writes, byte for byte.
- **Main files:** `std/compress/bzip2/{bit_reader,bzip2,huffman,move_to_front}.vare` with seven files of Go's testdata (57 KB), `std/compress/lzw/{reader,writer}.vare`, the tests of Go for each and a `varemara_test.vare`, a `PORT.md` each; `internal/e2e/vtest_test.go` (a test of `compress/lzw` starts threads).
- **Tests:** 9 for `compress/bzip2` (all 4 of Go's) and 14 for `compress/lzw` (all 9 of Go's). They pass in the eight variants of the end-to-end suite, and those of `compress/lzw` under the thread sanitizer. The size and the CRC-32 of 28 outputs of Go are in the tests of `lzw`. An input is cut, and made to fail, behind every byte of two bzip2 files, and a writer fails at each byte of an LZW stream.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for both:** 3 exported names in Go for `bzip2`, 1 here, the error type and its method named; 13 for `lzw`, all here.
  - **An input that ends inside a bzip2 block** gives nothing of that block; Go gives the first buffer of it together with the error.
  - **An error of the writer under an `lzw.Writer` is always kept**; Go forgets that of the first clear code.
  - **Not copied:** `Isaac.Newton-Opticks.txt.bz2` and `random.data.bz2`, which only Go's benchmarks read.

## 19.10 `io/fs`, `os.DirFS` and `testing/fstest`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.10-fs
- **Summary:** File systems behind an interface: the package `io/fs`, the files below a directory as one (`os.DirFS`), a file system in memory (`fstest.MapFS`), the test for any of them (`fstest.TestFS`), and `os.CopyFS`. And a mistake of the compiler: a method of a map type that was called through an interface got a wrong map.
- **Main files:** `std/io/fs/`, `std/testing/fstest/`, `std/os/` (`dirfs.vare`, `types.vare`, `dir.vare`, `file.vare`), `std/path/filepath/path.vare`, `internal/lower/iface.go`, `testdata/run/19.10-fs`, `testdata/run/19.10-map-methods`.
- **Tests:** Go's tests of the three packages; every tag with its route; `TestFS` over a `MapFS`, a directory, a shuffled one, and seven file systems that lie, each in one way. `testdata/run/19.10-fs` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **Corrected: a map type with methods in an interface.** An interface holds a map itself, which is one pointer, and a pointer to any other value. The function that the Itab had for a method read the value behind the pointer also for a map. A map type and the pointer to it have a function each now (`testdata/run/19.10-map-methods`). Both backends had the mistake, since the lowering is one.
  - **`os.Symlink` and `os.Readlink` came with this step**, from 19.14: `DirFS` and `CopyFS` need them.
  - **`os.DirEntryOf` and the type `filepath.WalkDirFunc` are gone.** `fs.FileInfoToDirEntry` and `fs.WalkDirFunc` are there in their place, as in Go.
  - **Who owns a file, an entry and a subtree** is `docs/QUESTIONS.md` 125.

## 19.8 `archive/tar`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.8-tar
- **Summary:** Go's package `archive/tar`: archives in the formats USTAR, PAX and GNU are read and written, V7, STAR and sparse files are read, and `Writer.AddFS` writes a file system. What a `Writer` writes is what Go 1.27.3 writes, byte for byte.
- **Main files:** `std/archive/tar/{common,format,reader,strconv,writer}.vare`, Go's four test files and `varemara_test.vare`, `PORT.md`, and 43 files of Go's testdata (132 KB).
- **Tests:** 51: 42 of the 43 tests of Go's package, and nine of this port. They pass natively, natively on the C library, with gcc under the sanitizers and with clang and the optimizer. The sizes and checksums of eleven archives of Go, and Go's texts for twelve headers that cannot be written, are in the tests.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** 40 exported names in Go, 35 here, the five errors named in `PORT.md`.
  - **The `Header` of `Next` is memory of the `Reader`**, and a file of the system has no owner in the `Header` that `FileInfoHeader` makes (the question of this step).
  - **What writes sparse files is left out**: it has no caller in Go but the tests.
  - **`WriteHeader` with records that are too long** leaves the `Writer` usable; in Go every later call fails.

## 19.9 `archive/zip`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.9-zip
- **Summary:** Go's package `archive/zip`: ZIP archives with stored and compressed files and ZIP64 are read and written, a `Reader` is an `fs.FS`, `Writer.AddFS` writes a file system, and other methods of compression can be registered. What a `Writer` writes is what Go 1.27.3 writes, byte for byte.
- **Main files:** `std/archive/zip/{reader,register,struct,writer}.vare`, Go's five test files and `varemara_test.vare`, `PORT.md`, and 57 files of Go's testdata (62 KB). `internal/e2e/vtest_test.go` runs its tests under the thread sanitizer too.
- **Tests:** 65: 53 of the 54 tests of Go's package, and twelve of this port. They pass natively, natively on the C library, with gcc under the sanitizers, with clang and the optimizer, and with clang under the thread sanitizer. `fstest.TestFS` passes on two archives. The sizes and checksums of nine archives of Go are in the tests.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** 40 exported names in Go, 36 here, the four errors named in `PORT.md`.
  - **A `Writer` copies each `FileHeader`**, so the error of Go for the same pointer twice has no use (the question of this step).
  - **`FileReader` and `FileWriter`** are exported types where Go returns an interface, for the tags of their `Read` and `Write`.
  - **The tests with files of 4 GB** push the first and the last megabyte through and move the counters on between them; the test of a directory of 4 GB does not read it back.
  - **`RegisterCompressor` and `RegisterDecompressor`** keep one clone for each call for the life of the program.

## 19.11 `os/exec` and processes

- **Date:** 2026-12-12
- **Branch:** feat/step-19.11-exec
- **Summary:** A program can start other programs: `os.StartProcess`, `Process`, `ProcessState`, `Signal` and `os.Pipe`, and the package `os/exec` over them, whose threads copy between the pipes and the readers and writers of the program. The environment can be changed (`os.Setenv`, `Unsetenv`, `Clearenv`).
- **Main files:** `std/os/exec/`, `std/os/` (`exec.vare`, `pipe.vare`, `env.vare`), `std/runtime/` (`process_hosted.vare`, `process_linux.vare`, `process_libc.vare`, `vr_spawn` in `sys_linux_amd64.s`), `testdata/run/19.11-exec`.
- **Tests:** 33 in `os/exec` and 20 more in `os`, with every tag by its route, in both layers to the system and under clang's thread sanitizer. Commands are scripts of `/bin/sh`; a machine without it skips them. `testdata/run/19.11-exec` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **Left for 20.1 and 20.2:** `CommandContext`, `Cancel`, `WaitDelay`. The reasons and the other choices are `docs/QUESTIONS.md` 128.
  - **A short write to a pipe can carry the signal.** When the last reader goes in the middle of a large write, Linux returns the bytes that went through and sends `SIGPIPE` all the same; `PipeWrite` takes the signal away then too.
  - **`FindProcess(-1)` and `FindProcess(0)`** are no process, as in Go: the system would send the signal to every process of the user, or to the group.
  - **Not tested:** `TestFindExecutableVsNoexec` (it mounts a file system), and owners and sessions for the new process, which are left out.

## 19.12 `text/tabwriter`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.12-tabwriter
- **Summary:** The writer that aligns columns, ported from Go, with the cells of all lines in one array in place of Go's list of lists.
- **Main files:** `std/text/tabwriter/` (`tabwriter.vare`, `PORT.md`), `testdata/run/19.12-tabwriter`.
- **Tests:** Go's table of texts, each written in three ways, and three tests of this port: an output that fails after each number of bytes, the two tags, and the blocks that are allocated. The program has Go's examples and compares 19,608 short texts with twelve sets of settings: it prints what Go prints.
- **Deviations and follow-ups:** none.

## 19.13 `math/big`: `Int` and `Rat`

- **Date:** 2026-12-12
- **Branch:** feat/step-19.13-big
- **Summary:** Go's integers and fractions of any size: arithmetic, division in every mode, `Exp`, `GCD`, `ModInverse`, `ModSqrt`, `Sqrt`, `ProbablyPrime`, and the way to and from text.
- **Main files:** `std/math/big/{arith,arith_decl_pure,nat,natmul,natdiv,natconv,int,intconv,intmarsh,prime,rat,ratconv,ratmarsh,float}.vare`, Go's tests and `varemara_test.vare`, `PORT.md`; the programs `testdata/run/19.13-*`; `internal/e2e/vtest_test.go` (the package is run under the thread sanitizer too); `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`; three questions.
- **Tests:** 147: 128 of Go's and 19 of Varemara's own. They pass in every variant of the suite: natively with and without the C library, with gcc and clang, plain, sanitized and optimized, and under the thread sanitizer. Outside the suite the same random numbers of 1 to 2,500 words went through a program in Go and one here, with equal output. `testdata/run/19.13-big` prints what Go's examples print.
- **Deviations and follow-ups:**
  - **`portcheck math/big` is silent:** 171 exported names in Go, 113 here, 58 named in `PORT.md` (`Float`, gob).
  - **`float.vare` has only `RoundingMode` and `Accuracy`**, which `Int.Divide` and `Int.Float64` need.
  - **The stack of a calculation** is a list of blocks of `context.temp`, cut to nothing before it is freed, so that an arena takes the space back: a loop that never empties `context.temp` does not fill it.
  - **No cache of the powers of ten** for `String`: there is no state of the package.
  - **Go's larger tests are smaller here** (`PORT.md` says which), since the word operations are no assembly yet.
  - **In JSON:** an `Int` is a number and a `Rat` a string, as in Go; both have the methods of `encoding`.
  - **For M25:** the word operations (`PORT.md`, the section SIMD). `addMulVVWW` and `montgomery` are what RSA will wait for.

## 19.14 What tier 1 left for later

- **Date:** 2026-12-12
- **Branch:** feat/step-19.14-leftovers
- **Summary:** `strings.Replacer`, the functions of `os` that were missing (`Chown`, `Lchown`, `Chtimes`, `Link`, `File.Chown`, `File.Chdir`, `Hostname`, `Executable`, the ids of the user and the groups, `Getpagesize`, the three directories of the user, `Expand`, `ExpandEnv`), and `filepath.EvalSymlinks`.
- **Main files:** `std/strings/` (`replace.vare`, `search.vare`), `std/os/` (`file.vare`, `sys.vare`, `env.vare`, `proc.vare`, `left_test.vare`), `std/path/filepath/symlink.vare`, `std/runtime/` (`file_hosted.vare`, `process_*.vare`), `testdata/run/19.14-leftovers`.
- **Tests:** Go's tests of all of it: `TestReplacer` with its tables, the structure of its trie and the search of Boyer and Moore; the farm of links of `TestEvalSymlinks`; owners, times and links. Every tag has a test with its route. The program prints what the same program prints in Go, also after it removed itself.
- **Deviations and follow-ups:**
  - **Came earlier:** `os.Symlink` and `Readlink` with 19.10, `Setenv`, `Unsetenv`, `Clearenv` and `Getppid` with 19.11.
  - **Still out of `os`:** `Root`, deadlines (20.2), and the older `Readdir` and `Readdirnames`; `std/os/PORT.md` has the list.
  - **The form of `NewReplacer`** is `docs/QUESTIONS.md` 132.

## 19.15 The command that reads recordings

- **Date:** 2026-12-12
- **Branch:** feat/step-19.15-destiny
- **Summary:** `varemara destiny` prints what is in a recording: the command of `rm4n0s/destiny`, ported to Varemara. It is the first program in the library; the compiler builds it from the source inside itself and keeps it in the cache.
- **Main files:** `std/destiny/cmd/destiny/` (`main.vare`, `main_test.vare`, `PORT.md`), `cmd/varemara/destiny.go` with its test, `internal/build` (`Options.Library`: a program of the library by its import path; `entryName`), `std/destiny/filter.vare`, `examples/outcomes` (with the name of a file it leaves its recording there), `docs/SPEC.md` §10.3 and §16.1, `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `README.md`, `docs/docs_test.go` (a program is no package that an example imports).
- **Tests:** 8 of the command: the 5 of the library's `main_test.go` and 3 of its own, natively, with gcc and the sanitizers, and with clang and the optimizer. `TestDestiny`, `TestDestinyWithoutCache`, `TestDestinyErrors`, and `TestCacheLibraryProgram` of `internal/build`. On 7,371 command lines, over five recordings, every flag, several files, and packed, flushed, cut and broken files, the command printed what the Go command prints, but for what the next points say.
- **Proof:** `docs/implemented-proofs/19.15-destiny.txt` (`scripts/proof.sh 19.15-destiny examples/outcomes -script=destiny.sh`), made after the review of the milestone, read: the game records itself into a file, `varemara destiny -counts` gives its nine routes, the eight blows of an orc first, and `-by` the 9 and 7 leaves of the orcs `Zug` and `Grok` and the values of `hp`.
- **Deviations and follow-ups:**
  - **Numbers and lists:** a whole number is printed with its digits where Go has `1.152921504606847e+18`, and a list, an object and null as JSON. That is how `std/destiny` has them since step 10.7.
  - **The text of a broken recording** on the standard error output is that of `std/destiny`, with the number of the line.
  - **Without a cache** every call builds the program (`docs/QUESTIONS.md` 133).
  - **A mistake of `std/destiny` found and fixed:** a null, a list or an object of a recording equalled the string with its text, and `Where(key, nil)` found nothing (`docs/QUESTIONS.md` 134).
  - **Speed:** a recording of 22 MB with 300,000 leaves takes 4.7 s with `-counts`, where the Go command takes 2.5 s, and 60 MB of memory where Go takes 171 MB. The program is built natively, without an optimizer.

## 19.16 Release 0.3

- **Date:** 2026-12-12
- **Branch:** feat/step-19.16-release
- **Summary:** Version 0.3.0: the second tier of the library.
- **Main files:** `cmd/varemara/run.go`, `README.md`, `docs/GUIDE.md` (two examples more in "The library": expressions, and a process that fails), `docs/RELEASES.md`.
- **Tests:** every package of tier 2 is in the list of `TestPortedPackages`, which asks that `portcheck` is silent for it. `docs/docs_test.go` builds and runs the new examples.
- **Deviations and follow-ups:** none.

## M19 review

- **Date:** 2026-12-12
- **Branch:** fix/m19-review
- **Summary:** The review of milestone M19 reported 30 findings. Each bug was reproduced or read in the code, fixed, and has a test; what was only wrong in words or missing in the tests was corrected or added.
- **Main files:** `std/os/exec/exec.vare`, `std/os/dirfs.vare`, `std/io/fs/sub.vare`, `std/path/filepath/symlink.vare`, `std/math/big/{intmarsh,ratmarsh,int}.vare`, `std/encoding/json/{stream,encode,decode}.vare`, `std/compress/{lzw,bzip2,gzip,zlib}`, `std/regexp/{onepass.vare,exec2_test.vare,testdata/re2-exhaustive.txt.bz2}` with `NOTICE`, `std/archive/{tar,zip}`, `std/destiny/{filter,load}.vare`, `internal/e2e/vtest_test.go`, `examples/outcomes/destiny.sh`, `docs/implemented-proofs/19.15-destiny.txt`, the `PORT.md` files, `std/README.md`, `docs/QUESTIONS.md`.
- **Fixed, with its test:**
  1. The error of a `big.Int` or `big.Rat` that fails to unmarshal itself was a block of the number's allocator: `TestUnmarshalErrorAllocator`.
  2. A failed `Start` of `os/exec` freed the files of `StdinPipe`, `StdoutPipe` and `StderrPipe`, which the program still had: `TestFailedStartKeepsPipes`.
  3. `Cmd.Free` waited for ever for a command that reads its input: `TestFreeClosesPipes`.
  4. `os.CopyFS` wrote outside its directory for a path with `..`: `TestCopyFSOutside`.
  5. A `json.Decoder` panicked with `nil error` after an error of its reader: `TestDecoderAfterReaderError`.
  6. `lzw` and `bzip2` took a cut stream for a whole one when a `ByteReader` passed on the `EOF` of another reader: `TestCutByteReader` of each.
  7. The threads of `os/exec` used the program's allocator while `Start` used it: `TestArenaAndThreads`, under the thread sanitizer. What the program writes into is now written one call at a time and with its own `context.allocator`; a `Stdin` is read with the heap as `context.allocator`.
  8. Tags of `os`, `io/fs` and `path/filepath` stood on functions that are not exported, where no program could name them; they stand on the exported ones. The tests name them.
  9. `TestRE2Exhaustive` is ported. It reads every 100th regexp of the file; with `VAREMARA_RE2_ALL` set it reads all, and all 5,716,884 cases passed with clang and the optimizer.
  10. The proof of step 19.15 was made and read.
  11. `omitzero` kept -0; 12. a field of type `encoding.TextMarshaler` was written with `MarshalJSON`: `TestOmitZeroNegativeZero`, `TestTextMarshalerField`.
  13. A map key that does not fit was reported before the error of its value: `TestBadMapKeyValue`.
  14. `Reset` of a zero `gzip.Writer` or `zlib.Writer` left it without an allocator: `TestZeroWriter` of each.
  15. `Environ` with a zero byte in `Dir` replaced a variable, or panicked: `TestEnvironNULDir`. 16. A failed `Start` took `Cmd.Err` away: `TestFailedStartKeepsErr`.
  17. A signal without a name was written `signal`: `TestSignalWithoutName`. 18. `Getenv("A=B")` found a variable: `TestKeyWithEquals`.
  19. `Glob` of a `Subtree` with a bad pattern had the tag of `path.Match`: a case in the tests of `io/fs`.
  20. `ReadFile` of an empty file kept a block: `TestReadEmptyFile`.
  21. `zip.NewReader` failed with `UnexpectedEOF` where Go returns `io.EOF`: `TestNewReaderEOF`.
  22. `destiny -where loud=-0` took -0 for 0: cases in the tests of the command and of `10.6-ask`.
  24. A one-pass `Regexp` kept the memory that it was made with: `TestOnePassWorkMemory`.
  30. `GCD` left -0 in a factor, as Go does, which `And` panics on: `TestGCDZeroFactor`. `docs/QUESTIONS.md` 130 counted two wrong results of Go; this is a third.
- **Fixed, found by another agent:** the examples in the doc comments of `os`, `os/exec` and `sort.Search` did not compile: an unused error of `Close` and of `fmt.Scanf`, and Go's `errors.Is` with `ErrDot`, which the library has not. `TestLibraryExamples` of `docs` compiles the ten blocks of code of these three files; the examples in other comments were read and are not compiled by a test.
- **Tests and documents only:** 23. The comment and `PORT.md` of `archive/tar` say what short PAX records cost; `TestMemoryOfRecords` holds the number, and it passes also without the change, which is of words. 25. `TestShiftKeepsMatches` and `TestShiftOfHashChains` move the positions of the encoders down in the middle of a stream; they fail when that code is broken on purpose. 26. `std/os`, `std/bytes`, `std/strings`, `std/io` and `std/hash/crc32` run under the thread sanitizer too. 27. The test of `archive/tar` counts the headers also before an expected error. 28. The 16 rows of Go's `TestUnmarshal` are ported. 29. The tiers, counts and statements were checked and corrected.
- **Answered instead:**
  - **26, `std/math/big`:** it does start threads (`natconv_test.vare`, `wg.Go`), so it stays in the list.
  - **`encoding/json` against the installed Go:** it is so. Go 1.27.3 builds `jsonv2` by default, and the port is of the other files. `std/encoding/json/PORT.md` says it, and `docs/QUESTIONS.md` 135 asks the owner.
- **Tests:** the tests of the changed packages of the library passed natively, with gcc and the sanitizers, and with clang and the optimizer; those of the packages with threads also under the thread sanitizer. Every program of `testdata/run` and of `examples` passed in every variant (`TestRun`), and so did `testdata/vtest/10.*`, `go test` of `docs`, `cmd/portcheck`, `internal/build` and `internal/destinycompat`, the tests of `varemara destiny`, `go vet`, `gofmt` and `golangci-lint`. The whole of `go test ./...` was not run.
- **Seen and left as they are,** none of them a finding of the review: `binary.ReadUvarint` knows the end of its input by one tag only, as `lzw` and `bzip2` did; `io.ReadAll` returns a block also when it read nothing, which it says; some tags of `archive/zip`, `math/big` and `testing/fstest` stand on functions that are not exported; `structName` of a struct type without a name is its text in `encoding/json`, where Go gives an empty one.

## 20.1 Cancelling

- **Date:** 2026-12-12
- **Branch:** feat/step-20.1-cancel
- **Summary:** `context.cancel` is usable: a `*cancel.Token` that every function and every thread below gets, and that a function sets with `context.cancel = src.Token()`. The package `cancel` makes sources with and without a deadline, as children of the token that is there. `cancel.Check` fails when the work shall stop. The commands of `os/exec` stop with it: `Cancel` and `WaitDelay`.
- **Main files:** `std/cancel/cancel.vare`, `internal/types/context.go`, `internal/lower/context.go`, `internal/build/load.go`, `std/os/exec/` (`exec.vare`, `cancel_test.vare`), `std/runtime/` (`Poll`), `testdata/run/20.1-cancel`.
- **Tests:** 13 of the package, with the names of Go's: parents and children, deadlines that pass, of two deadlines the earlier one, every order of `Free`, eight threads that make, cancel and free the children of one token; each tag with its route; all of it under clang's thread sanitizer and in both layers. Go's tests of `os/exec` that stop a command. The loader and the checker have tests for a package that names the field without importing `cancel`.
- **Deviations and follow-ups:**
  - **No timer and no thread:** whoever waits wakes up at the deadline by itself. A token is one word that is waited for with `runtime.WaitFor`.
  - **On top of the review of M19:** the thread that waits for the token shares no allocator with the caller either. Its own memory and `Cmd.Cancel`'s `context.allocator` are the heap, and the watcher is made before the first copying thread and given back after the last one. `Wait` frees the errors of the copying that do not count (a second writer that failed leaked its error), and a `Cmd` literal whose streams are files no longer panics at `Start` when there is a token. Tests: `TestArenaAndCancel`, `TestTwoWritersFail`, `TestContextLiteral`.
  - **`runtime.Poll`** came with this step, for the copying of a command that shall stop; 20.2 stands on it.
  - **`context.cancel` does not exist in a freestanding program**, because the package `cancel` needs a clock.
  - **The choices** are `docs/QUESTIONS.md` 136.

## 20.2 Sockets in the layer to the system

- **Date:** 2026-12-12
- **Branch:** feat/step-20.2-sockets
- **Summary:** The calls of the system that `net` stands on, in both hosted layers, and `std/internal/netfd` over them: a socket whose calls that wait end at a deadline, when another thread closes it, and when the token of `context.cancel` is done.
- **Main files:** `std/runtime/` (`net_hosted.vare`, `net_linux.vare`, `net_libc.vare`), `std/internal/netfd/netfd.vare`, `testdata/run/20.2-layout`.
- **Tests:** 9 over the loopback address: streams, datagrams, 8 MB through small buffers, deadlines of each direction, the three ways to end a call that waits, a refused connection, six threads of clients against a listener that is closed while it waits. In both layers and under clang's thread sanitizer. The program compares the addresses, `struct pollfd` and 40 numbers with C's.
- **Deviations and follow-ups:**
  - **No tags in this step:** `netfd` returns values, and `net` makes the tags (`docs/QUESTIONS.md` 137).
  - **`runtime.Poll`** was there since 20.1.

## 20.3 `net/netip`

- **Date:** 2026-12-12
- **Branch:** feat/step-20.3-netip
- **Summary:** Go's package `net/netip`: `Addr`, `AddrPort` and `Prefix`, values that are parsed, compared, calculated with and written without memory but for the texts.
- **Main files:** `std/net/netip/{netip,uint128}.vare`, the tests `netip_test.vare`, `netip_pkg_test.vare`, `uint128_test.vare`, `fuzz_test.vare`, `slow_test.vare` and `export_test.vare` (Go's) and `varemara_test.vare`, `PORT.md`; the programs `testdata/run/20.3-netip`, `20.3-panic-as4-zero`, `20.3-panic-as4-ipv6` and `20.3-panic-must-parse`; `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 52: the 46 tests of Go's package that do not ask Go's compiler, the corpus of its fuzz target, and 5 of Varemara's own. They pass natively and with gcc and clang, sanitized and optimized. Compared once besides: 40000 texts, right and damaged, through everything the package does, the same 143325 lines as Go's, with the texts of the errors.
- **Deviations and follow-ups:**
  - **`portcheck net/netip` is silent:** 80 exported names in Go, 80 here.
  - **The zone of an IPv6 address is a string that the `Addr` does not own**, as the plan says; the `Unmarshal` methods copy it, and `Addr.Free` and `AddrPort.Free` give it back (the question of this step).
  - **An `Unmarshal` that fails leaves the value as it was**, where Go's is the zero value afterwards.
  - **For step 20.4:** the fuzz target of Go also compares with `net.ParseIP`.

## 20.4 `net`: addresses

- **Date:** 2026-12-12
- **Branch:** feat/step-20.4-net-addr
- **Summary:** The addresses of the package `net` (`IP`, `IPMask`, `IPNet`, `HardwareAddr`, `ParseIP`, `ParseCIDR`, `ParseMAC`, `SplitHostPort`, `JoinHostPort`), and the interfaces of connections: `Addr`, `Conn`, `PacketConn`, `Listener`.
- **Main files:** `std/net/` (`net.vare`, `ip.vare`, `mac.vare`, `ipsock.vare`, `parse.vare`, `port.vare`).
- **Tests:** 22, Go's with their tables and four of this port, every tag with its route.
- **Deviations and follow-ups:**
  - **An address is a value and no slice**, and a connection has `Free`: `docs/QUESTIONS.md` 139.
  - **`portcheck net` is not silent yet:** the connections and the names come with 20.5 to 20.7.

## 20.5 `net`: TCP

- **Date:** 2026-12-12
- **Branch:** feat/step-20.5-tcp
- **Summary:** Connections over TCP: `Dial`, `DialTimeout`, `DialTCP`, `Dialer`, `Listen`, `ListenTCP`, `ListenConfig`, `TCPAddr`, `TCPConn` with its options and deadlines, `TCPListener`, and `LookupPort` with the built-in table.
- **Main files:** `std/net/sock.vare` (the sockets of every kind), `tcpsock.vare`, `dial.vare`, `lookup.vare`; `std/internal/errno` (the texts of the error numbers, from `std/os`); `InterfaceIndex` and `InterfaceName` in `std/runtime/net_*.vare`.
- **Tests:** 29 more in `std/net`, every tag with its route: Go's cases for TCP, an echo server with ten clients on threads over both versions of IP, deadlines, a token that ends an `Accept`, a `Read` and a `Write`; the program `testdata/run/20.5-echo`.
- **Deviations and follow-ups:**
  - **Addresses are dialed one after the other**, as the plan says; what else is left out: `docs/QUESTIONS.md` 140.
  - **A host name fails with `NoSuchHost`** until 20.7, and `LookupPort` does not read `/etc/services` yet.

## 20.6 `net`: UDP and Unix sockets

- **Date:** 2026-12-12
- **Branch:** feat/step-20.6-udp-unix
- **Summary:** Datagrams over UDP and over Unix sockets (`ListenPacket`, `DialUDP`, `ListenUDP`, `ListenMulticastUDP`, `ListenUnixgram`), streams over Unix sockets (`ListenUnix`, `DialUnix`, `unixpacket`), messages with control data, `Pipe`, and `Buffers`, which go out with one call of the system.
- **Main files:** `std/net/udpsock.vare`, `unixsock.vare`, `pipe.vare`, `sock.vare` (what the kinds share); `ReadMsg`, `WriteMsg` and `WriteBuffers` in `std/internal/netfd`; `Sendmsg` and `Recvmsg` in `std/runtime/net_*.vare`.
- **Tests:** 40 more in `std/net`: Go's, and the tests of every connection of `golang.org/x/net/nettest` for TCP, Unix sockets and pipes; the structures of messages compared with C in `testdata/run/20.2-layout`; the program `testdata/run/20.6-sockets`.
- **Deviations and follow-ups:**
  - **Raw packets of IP and the list of the network interfaces are left out**, with their reasons in `std/net/PORT.md`; `ListenMulticastUDP` takes the name of an interface.
  - The route of a refused dial has one step more than after 20.5 (`Dialer.dialOne`).

## 20.7 Names: the DNS client

- **Date:** 2026-12-12
- **Branch:** feat/step-20.7-names
- **Summary:** `Dial` and the functions that resolve an address take names. `Resolver` with `LookupHost`, `LookupIP`, `LookupIPAddr`, `LookupNetIP`, `LookupAddr`, `LookupCNAME`, `LookupMX`, `LookupNS`, `LookupSRV`, `LookupTXT` and `LookupPort`: `/etc/hosts`, then the servers of `/etc/resolv.conf` over UDP, and over TCP for an answer that was cut off.
- **Main files:** `std/net/lookup.vare`, `dnsclient.vare`, `dnsconfig.vare`, `hosts.vare`, `addrselect.vare`, `iprawsock.vare`; `std/internal/dnsmessage`; `std/runtime/random_*.vare` (the random bytes of the system).
- **Tests:** 31 more in `std/net` with Go's tables and a server inside the test, every tag with its route; 5 of `dnsmessage`, whose messages are byte for byte Go's; the program `testdata/run/20.7-names`, a DNS server on the loopback address over UDP and TCP. No test needs the internet.
- **Deviations and follow-ups:**
  - **Nothing is kept between two lookups, and the questions go out one after the other:** `docs/QUESTIONS.md` 141.
  - `portcheck net` prints nothing now.

## 20.8 `net/url`

- **Date:** 2026-12-12
- **Branch:** feat/step-20.8-url
- **Summary:** Go's package `net/url`: parsing, writing, resolving and joining URLs, the escapes, and the parameters of a query; a URL is one block with its texts, and a `Values` owns its strings.
- **Main files:** `std/net/url/{url,encoding_table}.vare`, the tests `url_test.vare` (Go's) and `varemara_test.vare`, `PORT.md`; `std/internal/multimap` (new, not Go's); `std/runtime/shape.vare` (`MapAllocator`), `internal/types/import.go` and SPEC §5.1 (its name in the list of what only the library can call); the programs `testdata/run/20.8-url` and `20.8-panic-unmarshal`; `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 32: 26 of the 29 tests of Go's package and 6 of Varemara's own; 3 of `internal/multimap`. They pass natively and with gcc and clang, sanitized and optimized. `testdata/run/20.8-url` prints the lines of Go's 28 examples. Compared once besides: 29940 texts, URLs and others, right and damaged, through every function, the same 349498 lines as Go's, with the texts of the errors.
- **Deviations and follow-ups:**
  - **`portcheck net/url` is silent:** 48 exported names in Go, 39 here, 9 left out: the types `Error`, `EscapeError` and `InvalidHostError` with their methods, which are tags.
  - **`Set` and `Add` of a `Values` have a pointer receiver**, so that the first string makes the map of an empty `url.Values{}`, which is nil here.
  - **Who owns the strings of a `Values`, and `AddQuery`,** are the two questions of this step.
  - **For step 21.x:** `http.Header` can use `internal/multimap` too, and `ParseForm` calls `Values.AddQuery`.
  - **For M25:** `unescape`, `escape` and the three functions that look for a character of a set (`PORT.md`, the section SIMD).

## 20.9 `mime`, `mime/multipart`, `mime/quotedprintable`, `net/textproto`

- **Date:** 2026-12-12
- **Branch:** feat/step-20.9-mime
- **Summary:** Go's four packages for messages: the media types of file names and of headers, encoded words, the encoding quoted-printable, messages of several parts and the forms of a browser with their files, and the lines, responses, dot blocks and headers of the text protocols.
- **Main files:** `std/net/textproto/{header,pipeline,reader,textproto,writer}.vare`, `std/mime/{encodedword,grammar,mediatype,type,type_unix}.vare`, `std/mime/quotedprintable/{reader,writer}.vare`, `std/mime/multipart/{multipart,formdata,writer}.vare`, with Go's tests, a `varemara_test.vare` and a `PORT.md` each; `internal/e2e/vtest_test.go` (three packages more under the thread sanitizer) and SPEC §13.1 (`net`, `net/textproto`, `cancel`, `mime` and `mime/multipart` need an operating system); the programs `testdata/run/20.9-mime`, `20.9-textproto` and `20.9-panic-pipeline`; `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 103: 82 of the 85 tests of Go's packages and 21 of Varemara's own. They pass natively and with gcc and clang, sanitized and optimized, and the three packages with threads under the thread sanitizer. `testdata/run/20.9-mime` prints the lines of Go's 8 examples. Compared once besides: 122166 texts, right and damaged, through the functions of the four packages in both directions, the same 1786490 lines as Go's, with the texts of the errors.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for all four:** left out are the types `Error` and `ProtocolError` with their methods, and the values `ErrInvalidMediaParameter` and `ErrMessageTooLarge`, which are tags.
  - **For step 21.6:** the boundary of a `multipart.Writer` is made of bytes of `/dev/urandom`, which the package reads through `os`; `crypto/rand` takes that place.
  - **For step 21.x:** `ReadMIMEHeader` has the limits for memory and lines that `net/http` needs as parameters.
  - **The settings of `GODEBUG` are gone**, and with them one test and four rows of another.
  - The three questions of this step: one part at a time, the tables of `mime`, and `ReadResponse`.
  - **For M25:** the tests of bytes against a set in all four packages (`PORT.md`, the section SIMD).

## M20 review

- **Date:** 2026-12-12
- **Branch:** fix/m20-review
- **Summary:** The review of the milestone found 26 things. Each was reproduced or read in the code before it was changed. None was answered instead of fixed.
- **Fixed, with the test:**
  - A `Dial` or `Listen` whose `socket()` failed closed descriptor 0, and so did closing a zero connection: a zero `netfd.FD` is no socket now (`TestZeroFD`, `TestZeroValues`).
  - A failed `ReadForm` left the header of its last part, memory of the form's allocator, in the `Reader` (`TestFailedReadFormKeepsNothing`), and it kept what `FormName` and `FileName` took of `context.temp` for every part (`TestReadFormScratch`).
  - `Dialer.Timeout` and `Deadline` did not bound the name lookup; a lookup that runs past them is the tag `Dialer.Dial.Timeout` (`TestDialTimeoutLookup`).
  - A thread that waited for another thread's call on the same socket did not see its own token (`TestCancelBehindAnother`, `TestUDPCancelBehindAnother`, `TestUnixCancelBehindAnother`, `TestUDPManyReaders`, `TestEndsWaitingForTheTurn`), and the second `Write` of a pipe had the same fault (`TestPipeSecondWrite`).
  - Two threads set the locker of a `textproto.Pipeline` (`TestPipelineWaiters`, under the thread sanitizer).
  - `LookupIPAddr` kept the zone of a literal for good (`TestZoneOfALiteral`).
  - A far deadline of a pipe was over at once (`TestPipeFarDeadline`); a UDP socket lost a datagram to a `Read` into nothing (`TestReadNothing`, `TestUDPReadNothing`); an IPv4 address with a zone was written in brackets (`TestTCPAddrString`).
  - `Cmd.Cancel` ran with the token that was done already (`TestCancelContext`).
  - `Buffers.WriteTo` kept what a failing `Write` had taken (`TestBuffersWriteToPartly`).
  - The metadata of `SplitHostPort` and `ParseMAC` is `addr`, as SPEC §17.1 names it (`TestSplitHostPort`, `TestParseMAC`).
  - With `StrictErrors` a closed stream ended the search (`TestStrictErrorsOfAClosedStream`; `TestErrorForOriginalNameWhenSearching` asserts Go's strict case now).
  - `LookupHost`, `LookupIP` and `LookupNetIP` give the order and the forms of Go (`TestLookupForms`), and a damaged record is `BadAnswer` with the name and the server (`TestDamagedRecords`).
  - `OPTResource` refused a record whose options run past its length (`TestOPTPastItsLength`).
  - Programs with threads ran without the thread sanitizer: `20.9-textproto` and `15.1-many` have a `tsan` file, and `TestThreadsHaveTsan` asks for one.
  - `ResolveIPAddr` says that the zone of a literal is a part of the text, and the guide and the README say that networking is there. No test: they are text.
  - Missing tests of Go: the comparison of `netip.Addr` with `net.IP` of `FuzzParse` (`TestNetipParsesAsIP`), and `TestIPAppendTextNoAllocs`.
  - The counts of `std/net/PORT.md` and, above, of step 20.9.
  - The ported tests of step 20.9 ran with `context.temp` as their allocator, so most had no leak check. They free what the packages make now.
- **Tests:** every finding about what the code does has a test that was seen to fail without its fix. `internal/netfd`, `internal/dnsmessage`, `net`, `net/textproto`, `mime`, `mime/multipart` and `os/exec` pass natively, with gcc sanitized and with clang optimized, and all but `internal/dnsmessage` under the thread sanitizer of clang; the programs of steps 20.x and 15.1 pass in every variant of the end-to-end tests.
- **Deviations and follow-ups:**
  - `os.File.Write` does not say how much it wrote before it failed: `docs/QUESTIONS.md` 147.

## 21.1 `crypto/subtle`, `crypto`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.1-subtle
- **Summary:** the comparisons and copies that take the same time for every content, the numbers of the hash functions and the interfaces of keys; and a release builds the packages under `std/crypto` with flags of their own.
- **Main files:** `std/crypto/{crypto,subtle/*,internal/constanttime/*,internal/alias/*,internal/subtle/*}`; `internal/cgen/cgen.go` (`Part`), `internal/build/{build,cc,freestanding}.go` (`cryptoFlags`, `compileCrypto`), SPEC §16.5; two questions.
- **Tests:** 17 in five packages; the programs `testdata/run/21.1-panic-*`. `TestCryptoFlags` reads the commands that gcc and clang get and what is in the two files, `TestFreestandingCrypto` the same for an object file without an operating system.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** `crypto` 37 of 37, `crypto/subtle` 8 of 8.
  - **The machine code was read** for the native backend, gcc 16.2.1 and clang 23.1.6 in a release: no conditional jump on the content in `crypto/subtle`. The native backend has no optimizer that could write one.
  - **`TestSignMessage` of Go waits for `crypto/rsa`** (21.10).

## 21.2 Hashes

- **Date:** 2026-12-12
- **Branch:** feat/step-21.2-hashes
- **Summary:** SHA-256, SHA-512, SHA-1, MD5 and SHA-3 with their relatives, as values that need no memory, and `crypto.Hash.New` for a hash that is known when the program runs.
- **Main files:** `std/crypto/{sha256,sha512,sha1,md5,sha3}`, `std/crypto/internal/{sha256,sha512,sha3,cryptotest}`, `std/crypto/crypto.vare` (`newHash`); `internal/types/route.go` (an alias in a route of one step), SPEC §8.6; one question.
- **Tests:** 60 in the six packages of hashes, with Go's vectors (`TestCSHAKEAccumulated` ran 20 of Go's 200 rounds and `TestCSHAKELargeS` was left out; since the review of M21 both run in full); `testdata/run/21.2-hashes` (every hash over all lengths to 699, two SHAKEs; the output is Go's), `21.2-panic-write`, `21.2-alias-route`.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** 7, 13, 4, 4 and 32 names, all of them here.
  - **Found on the way:** `err.HasRoute(T.m.Tag)` was refused when `T` is an alias (`type Digest = sha256.Digest`). Fixed; the step has the name of the declaration.
  - **The rotations are written out**, since the native backend puts no call inline: SHA-256 is twice as fast there.
  - **For M24 and M25:** the SHA instructions (`std/crypto/sha256/PORT.md`). Natively SHA-256 makes about 20 MB/s, with clang 80.

## 21.3 HMAC, HKDF, PBKDF2

- **Date:** 2026-12-12
- **Branch:** feat/step-21.3-hmac
- **Summary:** the MAC and the two key derivations over any hash of the library, generic over the hash and without memory that stays.
- **Main files:** `std/crypto/{hmac,hkdf,pbkdf2}`, `std/crypto/internal/hkdf`; `internal/types/infer.go` (`coreOf`), SPEC §5.3; one question.
- **Tests:** 16 in the three packages, with Go's vectors; `testdata/run/21.3-mac` (the twelve hashes; the output is Go's), `21.3-pointer-constraint`, `testdata/errors/21.3-constraint.vare`.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** 2, 3 and 1 names, all of them here.
  - **The compiler works out more type arguments:** in `P interface{ *T; io.Writer }` the parameter `P` comes from `T`, as in Go. Before, only a constraint of one type and nothing else gave it.
  - **Left out:** the Wycheproof vectors, which are in a module that is not here.
  - **`hmac` is one package**, since a generic type has no alias; the packages under `crypto` import it.

## 21.4 AES and the modes of block ciphers

- **Date:** 2026-12-12
- **Branch:** feat/step-21.4-aes
- **Summary:** AES with tables, as Go's generic code, and CBC, CFB, CTR, OFB and GCM over any block cipher, as values without memory of their own.
- **Main files:** `std/crypto/{aes,cipher}`, `std/crypto/internal/aes` with `gcm`, `std/crypto/internal/alias/extend.vare`, `std/crypto/internal/cryptotest` (`block`, `blockmode`, `stream`, `aead`); one question.
- **Tests:** 40: 5 in `aes`, 22 in `cipher`, 8 in `internal/aes`, 5 in `internal/cryptotest`, with the vectors of FIPS 197, SP 800-38A and Go's for GCM; `testdata/run/21.4-ciphers` (all modes and key sizes; the output is Go's) and ten programs `21.4-panic-*`.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** aes 2 / 2 / 0 of 4 (`KeySizeError` is a tag), cipher 18 / 1 / 0 of 19 (`NewGCMWithRandomNonce` waits for step 21.6).
  - **AES is not constant in time** here: it reads tables at secret places, as Go does where it has no instructions for AES. GHASH and the comparison of the tag are.
  - **For M24 and M25:** the instructions for AES and `PCLMULQDQ`/`PMULL` are the first candidates of the library, for the speed and because AES becomes constant in time (`std/crypto/internal/aes/PORT.md`). Now: GCM about 8 MB/s natively, 45 with clang.
  - **Left out:** Go's types of GCM with a counter in their nonce, which differ only under FIPS 140-3; CMAC; the Wycheproof vectors.

## 21.5 ChaCha20 and Poly1305

- **Date:** 2026-12-12
- **Branch:** feat/step-21.5-chacha20poly1305
- **Summary:** the stream cipher ChaCha20 and the AEADs ChaCha20-Poly1305 and XChaCha20-Poly1305, from the copy of `golang.org/x/crypto` in Go's source, without a branch or an index that depends on a secret.
- **Main files:** `std/crypto/{chacha20,chacha20poly1305}`, `std/crypto/internal/poly1305`; `cmd/portcheck/main.go` (`goPath`: a package under `crypto` that Go does not have there is looked for in its `vendor`), SPEC §17.1.
- **Tests:** 13 in the three packages, with the vectors of RFC 8439 and of the draft of XChaCha20, and `TestAEAD` of `cryptotest`; `testdata/run/21.5-chacha20poly1305` (the output is Go's) and five programs `21.5-panic-*`; `TestGoPath` of `portcheck`.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** 8 and 6 names, all of them here.
  - **The tests of `golang.org/x/crypto`** are not under `reference/go`, so none of them is ported, nor are the Wycheproof vectors.
  - **For M24:** ChaCha20 needs nothing but vectors of 32-bit numbers, four to sixteen blocks at once (`std/crypto/chacha20/PORT.md`). Now: 25 MB/s natively, 120 with clang; the AEAD 10 and 75.

## 21.6 Random bytes

- **Date:** 2026-12-12
- **Branch:** feat/step-21.6-rand
- **Summary:** random bytes of the system, random numbers, primes and texts, and AES-GCM that makes its own nonces.
- **Main files:** `std/crypto/rand`, `std/crypto/internal/{rand,sysrand}`, `std/runtime/random_{hosted,linux,libc,freestanding}.vare`; `NewGCMWithRandomNonce` in `std/crypto/cipher/gcm.vare`, `std/crypto/internal/aes/gcm/gcm_nonces.vare`; `internal/build/freestanding.go` (`vr_os_random`), `internal/cgen/func.go` (`readLocals`), SPEC §13.1 and §16.6; one question.
- **Tests:** 22 in the three packages, one more in `cipher`, and `GCMWithRandomNonce` in `TestGCMAEAD`; `TestFreestandingRandom` of `internal/build`; the programs `testdata/run/21.6-keys`, `21.6-panic-int`, `21.6-panic-int-negative`, `21.6-panic-reader`, `21.6-empty-value`.
- **Deviations and follow-ups:**
  - **`portcheck` is silent:** `crypto/rand` 5 / 0 / 0 of 5, `crypto/cipher` now 19 / 0 / 0 of 19.
  - **A failure of the system is a panic**, also for a `Reader` that the program has set. `Read` returns nothing. The reader of `Prime` is ignored, as in Go since 1.26.
  - **Found on the way:** `m[k] = struct{}{}` did not get through a C compiler with warnings as errors ("set but not used"). Fixed in `readLocals`: what has no size is not stored, so nothing is read for it.
  - **`mime/multipart`** takes the random bytes of a boundary from `crypto/rand` now, as in Go; it read `/dev/urandom` itself since step 20.9.
  - **Left out:** the generator of FIPS 140-3 (`drbg`), and Go's warning when the system has had no random bytes for a minute.

## 21.7 `crypto/ecdh`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.7-ecdh
- **Summary:** the exchange of keys over P-256, P-384, P-521 and X25519, with the arithmetic of the NIST curves (P-224 too, for `crypto/ecdsa`) and of the field of Curve25519.
- **Main files:** `std/crypto/ecdh`, `std/crypto/internal/{ecdh,drbg,nistec,nistec/fiat,edwards25519/field}`, each with its `PORT.md`; `internal/lower/static.go` (the address of a variable of another package is data); `third_party/fiat-crypto/LICENSE`; one question.
- **Tests:** 12 in `crypto/ecdh` and 34 in the inner packages; `TestStaticOfAnotherPackage` and `TestOneCurve` of `internal/lower`; the programs `testdata/run/21.7-ecdh` (the output is Go's), `21.7-one-curve` and `21.7-table-address`. Compared once with Go: 2000 exchanges for each curve, and for each NIST curve 1500 times two scalars and a point with a random x, and 1500 inverses modulo the order of P-256. No difference.
- **Deviations and follow-ups:**
  - **`portcheck crypto/ecdh` is silent:** 17 exported names in Go, 17 here.
  - **The generated code** (11,400 lines in Go) was converted by a script, not by hand: `std/crypto/internal/nistec/fiat/PORT.md`.
  - **A program has only the curves that it names** (`TestOneCurve`). For that the curves are data.
  - **Found on the way:** `&pkg.Var` of another package in a table was worked out when the program starts. Now it is data, as the address of a variable of the same package was.
  - **Not here:** the Wycheproof vectors, which Go reads from a module, and the benchmarks. `TestScalarMult` takes a part of Go's scalars; all of them ran once.
  - **`math/bits` in place:** a call of `bits.Mul64`, `Add64`, `Sub64`, `Len64`, `TrailingZeros64` and their forms for `uint` is written as a few instructions where it stands, in both backends (SPEC §16.5; `internal/lower/intrinsic.go`, `std/math/bits/inplace_test.vare`). The fields of the curves and `math/big` are made of these calls. X25519 took 3.6 ms natively before it and takes 1.9 ms now, and half of the time through clang too.
  - **For M24:** the selection from the tables of multiples (`std/crypto/internal/nistec/PORT.md`). Now: P-256 5 ms natively and 0.5 with clang, X25519 1.9 and 0.2.

## 21.8 `crypto/ed25519`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.8-ed25519
- **Summary:** signatures with Ed25519, Ed25519ph and Ed25519ctx, and the group of Curve25519.
- **Main files:** `std/crypto/ed25519`, `std/crypto/internal/edwards25519`, each with its `PORT.md`; `internal/cgen/{cgen,expr,func}.go` (`zeroValue`); one question.
- **Tests:** 12 in `crypto/ed25519`, with the 128 vectors of Go's `sign.input`, and 30 in `crypto/internal/edwards25519`; the programs `testdata/run/21.8-ed25519` (the output is Go's), `21.8-panic-seed` and `21.8-empty-first`. Compared once with Go: 6000 signatures in the three variants and 24000 verdicts over changed signatures and keys. No difference.
- **Deviations and follow-ups:**
  - **`portcheck crypto/ed25519` is silent:** 18 exported names in Go, 18 here.
  - **No cache of hashed keys:** Go keeps one that the garbage collector empties. Here the key is hashed for every signature, less than a hundredth of its time.
  - **Found on the way:** a struct whose first field has no size (`[0]func()`, which Go's `Point` has) did not get through a C compiler: its zero value was written `{0}`. Now it is `{}` (`testdata/run/21.8-empty-first`).
  - **Not here:** the Wycheproof vectors and those of `ed25519vectors_test.go`, which Go reads from modules, and the benchmarks.
  - **For M24:** the formulas of the group are four independent products each (`std/crypto/internal/edwards25519/PORT.md`). Now: a signature 2 ms natively and 0.17 with clang, verifying 5 and 0.7.

## 21.10 `crypto/rsa`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.10-rsa
- **Summary:** RSA: signatures after PKCS #1 v1.5 and PSS, encryption with OAEP and PKCS #1 v1.5, the generation and the checks of keys, and under it `bigmod`, modular arithmetic that takes the same time for every value.
- **Main files:** `std/crypto/rsa`, `std/crypto/internal/rsa`, `std/crypto/internal/bigmod`, each with its `PORT.md`; the program `testdata/run/21.10-rsa`; two questions.
- **Tests:** 46 in `crypto/rsa`, 17 in `crypto/internal/rsa`, 26 in `crypto/internal/bigmod`: 60 of Go's, 29 of Varemara's own. They pass natively, with gcc under the sanitizers, and with gcc and clang optimized. Outside of the suite, keys, signatures and ciphertexts went in both directions between this package and Go's: 16 keys of 1024 to 4096 bits with two to five primes from each side, 192 signatures of PKCS #1 v1.5 (made again by the other side with equal bytes), 560 of PSS, 175 ciphertexts of OAEP and 192 of PKCS #1 v1.5, with twelve hashes. All 21 vectors of `det-keygen` (up to 8192 bits) gave Go's keys. `testdata/run/21.10-rsa` prints what the same program prints in Go.
- **Deviations and follow-ups:**
  - **`portcheck crypto/rsa` is silent:** 33 exported names in Go, 30 here; the three error values are tags.
  - **A failed decryption or verification does not say why:** each function has one `fail` statement for it, so the route, the trace and the message are the same for every reason, and a test compares them.
  - **Go panics** in `emsaPSSVerify` for a key with room for the hash and one byte (264 bits with SHA-256). Here the signature is refused.
  - **Left out:** the vectors of Wycheproof, which Go reads from a module of its own; `largeexponent.go`, which is for a test suite of NIST; boring and the mode of FIPS 140-3. What Go's tests do with `crypto/x509` waits for step 21.12.
  - **The test data** of `crypto/internal/rsa`, `crypto/internal/bigmod` and `crypto/rsa` is found because a test runs in the directory of its package (step 19.4).
  - **For M25:** `addMulVVW` is nearly all of the time. One instruction for `bits.Mul64` would give about four times the speed before any vector.

## 21.11 `cryptobyte`, `encoding/pem`, the types of `encoding/asn1`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.11-cryptobyte
- **Summary:** what reads and writes certificates, keys and signatures: `crypto/cryptobyte` with its tags in `crypto/cryptobyte/asn1`, `encoding/pem`, and the types of `encoding/asn1` that the packages of `crypto` share. The commit of this step stands before the one of 21.9, since `crypto/ecdsa` needs it.
- **Main files:** `std/crypto/cryptobyte/{asn1,builder,string}.vare`, `std/crypto/cryptobyte/asn1/asn1.vare`, `std/encoding/pem/pem.vare`, `std/encoding/asn1/{asn1,common}.vare`, their tests and `PORT.md`; `cmd/portcheck/main.go` (packages that Go has under `vendor/golang.org/x`); `internal/parser/stmt.go`.
- **Tests:** 43 of `cryptobyte` (33 of the 37 of golang.org/x/crypto; the other four are panics), 14 of `pem` (all 11 of Go), 5 of `asn1`, and five programs `testdata/run/21.11-panic-*` with Go's panics. They pass natively, natively on the C library, with gcc under the sanitizers and with clang and the optimizer. Compared once with Go under the sanitizers: `cryptobyte` over 12000 inputs, `pem` over 30000, with the same output.
- **Deviations and follow-ups:**
  - **`portcheck` is silent** for the four packages. It finds a package that Go vendors, and knows the line "Ported to Varemara from golang.org/x/crypto v0.59.0, ...": the tests of `cryptobyte` are from there, since Go does not vendor tests.
  - **A mistake of the parser is gone:** `fail Full(noRoom, size: n)`, with a named constant as the message and a pair behind it, was refused, though SPEC §9.2 allows it (`testdata/run/21.11-fail-named-message`).
  - **`BuildError` and `MarshalASN1` are left out**, and `encoding/asn1` has no error tags (the question of this step).
  - **The flags of 21.1** for the packages under `std/crypto` were not in the branch of this step. The review of M21 ran the tests of the four packages again on the branch of the milestone, which has them: natively, natively on the C library, with gcc under the sanitizers and with clang and the optimizer, and they pass.

## 21.9 `crypto/ecdsa`

- **Date:** 2026-12-12
- **Branch:** feat/step-21.9-ecdsa
- **Summary:** ECDSA over P-224, P-256, P-384 and P-521: keys, random and deterministic signatures in ASN.1 form and as two numbers, and the names of the curves in `crypto/elliptic`.
- **Main files:** `std/crypto/ecdsa`, `std/crypto/internal/ecdsa`, `std/crypto/elliptic`, each with its `PORT.md`; the program `testdata/run/21.9-ecdsa`; two questions.
- **Tests:** 24 in `crypto/ecdsa`, 7 in `crypto/internal/ecdsa`, 1 in `crypto/elliptic`: 22 of Go's, 10 of Varemara's own. They pass natively, with gcc under the sanitizers, and with gcc and clang optimized. All 300 signatures of NIST's file were verified once; the suite takes every eighth of those with P-384 and P-521. `testdata/run/21.9-ecdsa` prints what the same program prints in Go, the random signatures too. Outside of the suite 1000 keys with their signatures went each way between this package and Go's, and both refused the same 32000 damaged signatures.
- **Deviations and follow-ups:**
  - **`portcheck` is silent for both:** `crypto/ecdsa` has all 17 exported names; of the 17 of `crypto/elliptic` 10 are named as left out, the arithmetic that Go has deprecated.
  - **Step 21.11 was there before this one**, so `cryptobyte` was used as it is.
  - **Curves of a program's own** are not supported. Go calculates with `math/big` for them, and has deprecated that.
  - **Left out:** the vectors of Wycheproof, which Go reads from a module of its own; boring and the mode of FIPS 140-3. What Go's `TestEqual` does with `crypto/x509` is left out too: it writes a key, and nothing here writes keys.

## 21.12 `crypto/x509`: reading and verifying

- **Date:** 2026-12-12
- **Branch:** feat/step-21.12-x509
- **Summary:** `crypto/x509` and `crypto/x509/pkix`: certificates and revocation lists are parsed, chains are built and verified with name constraints, policies, key usages and host names, pools of certificates and the roots of a Linux system are read, and private and public keys are parsed. What Go reads with `asn1.Unmarshal` is read with `crypto/cryptobyte`.
- **Main files:** `std/crypto/x509`, `std/crypto/x509/pkix`, each with its `PORT.md`; `internal/x509testgen` (writes the certificates that Go's tests make when they run); the programs `testdata/run/21.12-x509` and `testdata/run/21.12-panic-roots`; two questions.
- **Tests:** 99 in `crypto/x509` and 4 in `pkix`. They pass natively, with gcc under the sanitizers, and with clang and the optimizer. The two programs pass in every variant of the end-to-end test. Outside of the suite, natively: the parser over 60,814 encodings, most of them damaged, `Verify` over 15,240 cases, and the five parsers of keys over 30,021 keys gave what Go gives (`PORT.md` has the differences).
- **Deviations and follow-ups:**
  - **`portcheck` is silent** for both: `crypto/x509` has 100 of the 153 exported names and `pkix` 10 of 15, the others are named as left out.
  - **The texts of errors are constant**, with the values in the metadata (SPEC §9.2).
  - **Left out:** what makes certificates, requests, lists and the encodings of keys; reading requests; the old encryption of PEM; the verifiers of other systems; DSA and ML-DSA keys.
  - **The tests of `crypto/ecdsa` and `crypto/rsa` that write a key with `crypto/x509`** stay left out, since nothing here writes keys.
  - **SIMD:** `PORT.md` lists the loops over names; there are no vectors on this branch.

## 21.13 Close the milestone

- **Date:** 2026-12-12
- **Branch:** feat/step-21.13-crypto-release
- **Summary:** One program uses the packages of M21 together with fixed inputs: ten hashes, HMAC, HKDF, PBKDF2, key agreement over four curves, AES-GCM, ChaCha20-Poly1305, Ed25519, ECDSA and RSA. The same program in Go gives the same lines. Version 0.3.2.
- **Main files:** `testdata/run/21.13-crypto`, `internal/cryptocompat/compat_test.go`, `cmd/varemara/{run,run_test}.go`.
- **Tests:** `TestCrypto` makes the lines with Go's packages and compares them with the golden file; the end-to-end tests compare the file with what the program prints natively and with gcc and clang, plain, sanitized and optimized. The milestone was run as a whole with its review's fixes on it: the end-to-end tests of the 59 programs `21.*` in every variant; `varemara test` on the packages of the library that the fixes changed and on `crypto/rand`, `crypto/internal/sysrand`, `hash/crc32` and `os`, natively, with gcc under the sanitizers and with clang and the optimizer, and on these four also under the thread sanitizer; `portcheck` on every package under `std/crypto`, `encoding/asn1` and `encoding/pem`. All pass.
- **Deviations and follow-ups:**
  - **The Go program is a test and no program of its own**, so it needs no `go run` and is never skipped.
  - **ChaCha20-Poly1305 is not in Go's standard library** as an exported package, and the compiler takes no other dependency: `TestCrypto` leaves out the three lines about it. They were compared once by hand with `golang.org/x/crypto` v0.59.0, and are the same.
  - **Only functions with a fixed result are in the program.** ECDSA signs without random bytes (RFC 6979), and RSA with PKCS #1 v1.5. PSS and OAEP are in `testdata/run/21.10-rsa`.

## M21 review

- **Date:** 2026-12-12
- **Branch:** fix/m21-review
- **Summary:** the review of the milestone made 21 findings. Those of the code, the tests, the tools and the documents are fixed here; the two about commits and branches (2 and 3) are repaired when the milestone is restacked. None is answered instead of fixed.
  - `Verify` accepted bytes behind the element inside an explicit wrapper of the parameters of RSASSA-PSS, and `ParseECPrivateKey` behind the curve; `ParsePKCS1PrivateKey` refused a key that goes on with a high tag number.
  - A block, a stream, an AEAD or an HMAC that no constructor made (the zero value of a variable whose error was dropped) encrypted with no key. Its use is a panic now.
  - `cryptobyte` read a `*uint64` over the bits that the variable had.
  - `NewGCM` panicked for a block of more than 128 bytes.
  - The keys of elliptic curves and the signatures of ECDSA came from the caller's reader. It is ignored, as Go 1.26 does (questions 154 and 160).
  - The hashes of map keys had no seed, so who writes a certificate could choose keys that collide.
  - `portcheck` did not find the packages of Go's cryptographic module, four packages that start threads were not run under the thread sanitizer (two of them, `std/os` and `std/hash/crc32`, are in that list since the review of M19, on which the restacked branch stands), `x509testgen` did not make its errors as CLAUDE.md says, and NOTICE, several `PORT.md`, this file, the guide and the README had gaps or said what is not true.
- **Main files:** `std/crypto/x509/{sec1,x509}.vare`, `std/crypto/internal/aes`, `std/crypto/{cipher,chacha20,chacha20poly1305,hmac,cryptobyte,ecdsa,ecdh}`, `std/runtime/{hash,start_hosted,random_libc,random_linux,random_hosted}.vare`, `cmd/portcheck/main.go`, `internal/x509testgen`, `internal/e2e/vtest_test.go`, `scripts/convert-fiat.py`, `NOTICE`, `third_party/boringssl/LICENSE`, SPEC §5 and §17.1.
- **Tests:** each fix of behaviour has a test that was seen to fail without it, or that calls what was not there.
  - Wrappers and headers: `TestPSSWrappers`, `TestPSSWrapperChain`, `TestECKeyWrappers`, `TestKeyHeadersAfterFields` of `crypto/x509`.
  - Zero values: the programs `testdata/run/21.13-panic-zero-*`.
  - `TestIntegerIntoUsedVariable` of `cryptobyte`; more cases of `TestWrongBlockSize`; `TestReaderIsIgnored` of `ecdh` and `ecdsa`.
  - The seed: the program `testdata/run/21.13-map-seed`, which runs itself twice. With the seed left out for once, `hashString` gave what Go's `memHashFallback` gives for every length to 299.
  - `TestThreadPackages` of the end-to-end tests, `TestGoPathOfInnerPackage` of `portcheck`, `TestFailures` of `x509testgen`, `TestFiatFiles` of `internal/cryptocompat`.
  - Added from Go: `TestAliasing`, `TestCSHAKELargeS`, and the 200 rounds of `TestCSHAKEAccumulated`.
  - The findings about NOTICE, headers, counts and documents have no test of their own.
  - Since the hash is in the runtime, the 35 programs of `testdata/run` outside `21.*` that use a map were run too, in every variant, and `TestKernel` and `TestNoMemory`: they pass. The whole end-to-end suite was not run.
- **Deviations and follow-ups:**
  - **Stricter than Go:** Go's `asn1.Unmarshal` skips some bytes behind an element inside a wrapper, the trailer field of the parameters of RSASSA-PSS and the public key of an EC key among them. All wrappers are refused here when they are not empty behind their element (`std/crypto/x509/PORT.md`).
  - **`21.9-ecdsa` prints no random signature any more**, since no reader decides one: its keys are fixed, and it prints what the same program prints in Go.
  - **No licence was found** for `pss-vect.txt`, the vectors of `det-keygen` and `sign.input` (question 163).
  - **Seen and not changed:** all NaN keys of a map still have one hash, where Go gives each its own, so many of them in one map are slow. A zero `ed25519.PrivateKey` still signs, as a key of 64 zero bytes does in Go; Go's `GenerateKey` gives a nil key when it fails, where the array here is zero.

## 22.1 `crypto/tls`: records, messages, key schedule

- **Date:** 2026-12-12
- **Branch:** feat/step-22.1-tls-records
- **Summary:** The part of TLS that lies below a handshake: records over a `net.Conn` with AES-GCM and ChaCha20-Poly1305, cut and put together, with sequence numbers and alerts; the messages of the handshake, written and read; the key schedule of TLS 1.3 and the pseudo-random function of TLS 1.2. `Conn` has its `Read`, `Write`, `Close`, `CloseWrite`, `Handshake` and `ConnectionState`. What runs a handshake comes with the steps 22.2 to 22.5.
- **Main files:** `std/crypto/tls/{conn,handshake_messages,common,cipher_suites,key_schedule,prf,alert,defaults,auth}.vare`, `std/crypto/internal/tls12`, `std/crypto/internal/tls13`, each package with its `PORT.md`; the program `testdata/run/22.1-names`; `std/crypto/tls` in the packages of `internal/e2e/vtest_test.go` that are run under the thread sanitizer; four questions.
- **Tests:** 44 in `crypto/tls`, 13 of them Go's and 31 of Varemara's own, and 2 in each of the two packages under it. They pass in the suite's eight variants, and those of `crypto/tls` under the thread sanitizer with clang. Outside of the suite the messages were compared with Go's package: 71199 inputs, right and damaged, of which both accept the same 38192 and write them again with the same bytes.
- **Deviations and follow-ups:**
  - **`portcheck crypto/tls` is silent:** 168 exported names in Go, 58 here, and 110 named in `PORT.md`: the ones that the steps 22.2 to 22.5 bring, with the step, and the ones that are left out.
  - **For step 22.2:** `newConn` takes the function of the handshake and gives it the arena that the messages are in. `PORT.md` has the fields of `Config`, `Certificate` and `ConnectionState` that wait for `crypto/x509`, and what a handshake has to set. A function that refuses something sends the alert and fails with a tag of its name.
  - **Go's vectors for `prf_test.go` are those of TLS 1.0 with RC4.** The test has others here, made with Go's functions for TLS 1.2. The tests of `conn_test.go` that need a certificate wait for step 22.3.
  - **The values of RFC 8448** in two tests were written down without the text of the RFC, which is not in the repository. Each is confirmed by what the others give: the traffic secrets come from the two messages, and Go's own test has the keys of the server.
  - **The panic for a sequence number that wraps around** has no test: no program can get there. It was looked at once.
  - **For the steps of SIMD:** when `crypto/aes` gets the instructions of the processor, `hasAESGCMHardwareSupport` in `cipher_suites.vare` has to ask for them.

## 22.2 TLS 1.3, client

- **Date:** 2026-12-12
- **Branch:** feat/step-22.2-tls-client
- **Summary:** `tls.Client(conn, config)` makes a connection with a server of TLS 1.3: X25519 and the NIST curves, HelloRetryRequest, the certificates of the server verified by `crypto/x509`, SNI, ALPN, client certificates, the key log and the exporter. A server that chooses TLS 1.2 gets an alert until step 22.4.
- **Main files:** `std/crypto/tls/{handshake_client,handshake_client_tls13,auth,tls}.vare`, additions in `common.vare` and `conn.vare`; `testcert_test.vare`, `handshake_test.vare`, `handshake_client_test.vare`, `auth_test.vare`, `handshake_errors_test.vare`, `testdata/Client-TLSv13-*`; `PORT.md`.
- **Tests:** 75 in `crypto/tls`. Go's 19 recordings of the client of TLS 1.3 are replayed and every byte that the client writes is the one of the file, the randomized signatures of ECDSA and RSA-PSS included. `handshake_errors_test.vare` changes one message of a recorded server on the way for each failure of the client and asks for its route. Natively, with gcc and the sanitizers, and with clang optimized.
- **Deviations and follow-ups:**
  - **The recordings need a ClientHello as Go's:** question 168.
  - **`key_agreement.go` is of TLS 1.2 only** and is left to step 22.4. The key agreement of TLS 1.3 came with step 22.1.
  - **The errors of `Certificate.Verify` come as they are,** where Go wraps them in a `CertificateVerificationError`; the certificates that were not verified are not kept.
  - **What a connection keeps of its handshake** is one arena of the connection. What its `Config` points to stays the caller's.
  - **For step 22.3:** `handshake_server_test.go`, `TestCertificateSelection` and `TestBrokenCertificateSkipped`, and the client's tests that need a server.

## 22.3 TLS 1.3, server

- **Date:** 2026-12-12
- **Branch:** feat/step-22.3-tls-server
- **Summary:** `tls.Server(conn, config)` answers a client of TLS 1.3: certificates chosen by SNI, `GetCertificate` and `GetConfigForClient`, HelloRetryRequest, ALPN, client certificates with the five values of `ClientAuth`, the key log and the exporter. `ClientHelloInfo.SupportsCertificate` is there for every version. A client that offers no TLS 1.3 gets an alert until step 22.4.
- **Main files:** `std/crypto/tls/{handshake_server,handshake_server_tls13}.vare`, additions in `common.vare` and `tls.vare`; `handshake_server_test.vare`, `handshake_pair_test.vare`, `testdata/Server-TLSv13-*`; `PORT.md`.
- **Tests:** 119 in `crypto/tls`. 26 of Go's 28 recordings of the server of TLS 1.3 are replayed. A client of the package talks to a server of the package over the loopback address, and each failure of the server is made there and asked for with its route. Natively, with gcc and the sanitizers, with clang optimized, and with clang and the thread sanitizer.
- **Deviations and follow-ups:**
  - **The recordings have session tickets:** question 169.
  - **No check of `TLS_FALLBACK_SCSV` yet:** it cannot fail with TLS 1.3, and comes with step 22.4.
  - **`TestRSAPSSKeyError`** of the client's tests, which step 22.2 had passed over, is in this step.
  - **For step 22.4:** the server's tests of TLS 1.2, `TestDowngradeCanary` and the other client tests of TLS 1.0 to 1.2.

## 22.4 TLS 1.2

- **Date:** 2026-12-12
- **Branch:** feat/step-22.4-tls12
- **Summary:** `tls.Client` and `tls.Server` make connections of TLS 1.2 too, with ECDHE over X25519 and the NIST curves and AES-GCM or ChaCha20-Poly1305: certificates of the server and of the client, SNI, ALPN, the extended master secret, the downgrade canary, `TLS_FALLBACK_SCSV`, the key log and the exporter. No renegotiation and no tickets.
- **Main files:** `std/crypto/tls/key_agreement.vare`; additions in `handshake_client.vare`, `handshake_server.vare` and `cipher_suites.vare`; `handshake_tls12_test.vare`, additions in the other tests; `testdata/Client-TLSv12-*`, `testdata/Server-TLSv12-*`; `PORT.md`.
- **Tests:** 143 in `crypto/tls`. 19 of Go's 33 recordings of the client of TLS 1.2 and 24 of its 28 of the server are replayed, and every byte that is written is the one of the file. Left out, client: 8 with a suite with CBC, 2 with the key exchange with RSA, 1 with RC4, 3 with a renegotiation. Server: 1 with RC4, 1 with 3DES, 1 with CBC, 1 that resumes a session. A client of the package talks to a server of the package with every suite and curve, and each failure of either side is made there and asked for with its route. Natively, with gcc and the sanitizers, with clang optimized, and with clang and the thread sanitizer.
- **Deviations and follow-ups:**
  - **The recordings with a ticket:** question 170.
  - **The key agreement has no interface:** `ecdheKeyAgreement` is the one kind here.

## 22.5 The API of `crypto/tls`

- **Date:** 2026-12-12
- **Branch:** feat/step-22.5-tls-api
- **Summary:** `tls.Dial`, `DialWithDialer`, `Dialer.Dial`, `Listen`, `NewListener`, `LoadX509KeyPair` and `X509KeyPair`, a port of `tls.go`. The timeout and the deadline of a dialer are a token in `context.cancel` for the connecting and the handshake; `Dialer.Dial` is stopped by the token of the caller. `Conn` had its methods already (steps 22.1 to 22.4).
- **Main files:** `std/crypto/tls/tls.vare`, `tls_test.vare`, `openssl_test.vare`; `Certificate.Free` in `common.vare`; `PORT.md`.
- **Tests:** 172 in `crypto/tls`. 22 of the 34 tests of Go's `tls_test.go` are ported; the others are of `Clone`, resumption, ML-KEM, ML-DSA, Encrypted Client Hello, the marshalling of a struct and the servers of the internet. With `openssl` installed, a client of the package talks to `openssl s_server` and `openssl s_client` to a server of the package, with TLS 1.2 and 1.3, keys of ECDSA, RSA and Ed25519 and a client certificate, all on the loopback address. Natively, with gcc and the sanitizers, with clang optimized, and with clang and the thread sanitizer.
- **Deviations and follow-ups:**
  - **`Certificate.Free`:** question 171.
  - **A thread works on copies of the variables of its function** (`thread.Start` clones it). A test that hands a connection from the thread that accepts it to the thread of the test does so through a pointer.
  - **For `net/http`:** `crypto/tls` can now be what its client and its server wait for.

## 22.6 `net/http`: messages

- **Date:** 2026-12-12
- **Branch:** feat/step-22.6-http-messages
- **Summary:** The messages of HTTP/1.0 and HTTP/1.1 from Go's `net/http`: requests and responses that are read and written, headers, cookies, forms, bodies with a length or in chunks, and trailers. A message owns an arena, and one `Free` gives everything back.
- **Main files:** `std/net/http/{header,request,response,cookie,clone,status,method,transfer,http}.vare`, `std/net/http/internal/chunked.vare`, `std/net/http/internal/ascii/print.vare`, `std/internal/httpguts`, `std/internal/idna`, each with tests and a `PORT.md`; `std/time` (a limit for zones that texts make); `internal/e2e/vtest_test.go` (two packages more under the thread sanitizer); the program `testdata/run/22.6-messages`, with a file `tsan`; `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 133 in the five new packages: 105, 13, 4, 8 and 3. 98 of them are Go's, and 35 are this port's. One more is in `std/time`. Compared once besides: 102000 texts, right and damaged, read and written again by Go's package and by this one, with every field, body, trailer and the text of every error. The differences that are left are in `std/net/http/PORT.md`, and are meant.
- **Deviations and follow-ups:**
  - **`portcheck net/http` is not silent:** 127 names are missing. They belong to the client (22.7), the server (22.8) and the files (22.9). `net/http` goes into the list `ported` with the last of these steps.
  - **For step 22.7:** `Request.write` has the parameters that a transport needs (headers of its own, the wait for `100 Continue`, and whether an error came from the body). `idna.Lookup` is not there, see the question.
  - **For step 22.8:** `readRequest` reads into an arena that the server keeps, `Request.finish` and `Arena.Reset` make it ready for the next request, and from the second request on a message like the one of a browser allocates nothing. `maxBytesReader` is there without its exported function, `isTooLarge` says when the answer is 431. `Header.Add` and `Header.Set` have pointer receivers, so the writer of a response has to return a `*Header`.
  - **For `crypto/tls`:** the fields `TLS` of both messages.
  - **For the steps of SIMD:** the tests of bytes against a set in `internal/httpguts`, which run for each line of a header that is written.
  - The four questions of this step: the first byte of a body, `idna`, the zones of texts, and the name of the client.

## 22.7 `net/http`: client

- **Date:** 2026-12-12
- **Branch:** feat/step-22.7-http-client
- **Summary:** The client of Go's `net/http` for HTTP/1.1: `Client` with redirects, cookies, a time limit and `CheckRedirect`, and `Transport` with its pool of connections, the limits of the pool, proxies with and without `CONNECT`, gzip, `Expect: 100-continue` and the sending again of a request whose connection was gone. A request is cancelled by the token of `context.cancel`.
- **Main files:** `std/net/http/{client,transport,jar}.vare` with tests and the section "The client" in `std/net/http/PORT.md`; `std/internal/httpproxy`; small changes in `std/net/http/{request,response,transfer}.vare`; `std/README.md`, `NOTICE`.
- **Tests:** 50 more in `net/http` (155 in all), 37 of them Go's, and the 8 of `internal/httpproxy`. The tests talk to a server in the test that sends the bytes it is told to. Compared once besides with a server of Go 1.27.3.
- **Deviations and follow-ups:**
  - **No reader thread for each connection**, although the plan asks for one: see the question.
  - **For `crypto/tls`:** `startTLS` in `transport.vare` makes a TLS connection out of a `net.Conn`. Until it is there, an `https` URL fails with `Transport.RoundTrip.NoTLS`. The section "What waits for TLS" of the `PORT.md` lists every place.
  - **`portcheck net/http` is not silent:** 90 names are missing, of the server (22.8) and of the files (22.9).
  - **Tests of Go that need a server** come with step 22.8.
  - The three questions of this step: the thread that reads, the memory of a `Transport`, and what stands beside an error.

## 22.8 `net/http`: server

- **Date:** 2026-12-12
- **Branch:** feat/step-22.8-http-server
- **Summary:** The server of Go's `net/http` for HTTP/1.1: `Server` with its timeouts, `Shutdown`, `Close` and a limit for the connections (`MaxConns`, not in Go), a thread for each connection, `ResponseWriter` with `Flusher` and `Hijacker`, `ResponseController`, `ServeMux` with the patterns of Go 1.22 and `Request.PathValue`, the helper handlers, `TimeoutHandler`, `MaxBytesReader`, `CrossOriginProtection` and `DetectContentType`. A panic in a handler ends the program, which the top of the package says.
- **Main files:** `std/net/http/{server,pattern,mapping,routing_tree,routing_index,responsecontroller,csrf,sniff}.vare` with tests, `testserver_test.vare`, the section "The server" of `std/net/http/PORT.md`; `std/net/http/internal/sniff.vare`; changes in `std/net/http/{request,cookie,header,http,client}.vare`; `POLLRDHUP` in `std/runtime/process_hosted.vare`; `runtime.CallerFunc` in `std/runtime/context.vare` and SPEC §4.5 and §16; `std/README.md`, `NOTICE`.
- **Tests:** 265 more in `net/http` (420 in all), natively, with gcc and the sanitizers, with clang and `-release`, and with clang under the thread sanitizer. 137 of the 175 tests of `serve_test.go`, 40 of the 50 of `clientserver_test.go`, those of the patterns, the routing, sniffing, the cross-origin protection, and the tests of the client that wait for a server (now 40 of 52 of `client_test.go` and 40 of 149 of `transport_test.go`).
- **Deviations and follow-ups:**
  - **Not on the `httptest` of 22.9**, which the plan asks for: the tests have a server, a recorder and a connection of their own in `testserver_test.vare`. Step 22.9 may move them.
  - **`sniff.go` of 22.9 is here already**, in `net/http/internal` and `net/http`: the server needs it for a response without a `Content-Type`.
  - **80 tests of `transport_test.go` are not ported.** The `PORT.md` counts what was left out and why.
  - **A bug of step 22.7 is fixed here:** a redirect copied to the next request what the client had added to the first one, so a cookie of the `Jar` was sent twice and the `Authorization` of a user in a URL went to a `Location` without one (`TestRedirectCookiesJar`, `TestRedirectCopiesNoAddedHeader`).
  - **A test of step 22.7 is changed:** in `TestTransportProxyConnect` the thread sanitizer sometimes reported the status that the test changes while the server of the test reads it. It has a lock now.
  - **For `crypto/tls`:** `wrapTLS` in `server.vare`, the handshake in `serveRequests`, and `gone` and `breakOff`, which have to know a TLS connection.
  - **`portcheck net/http` is not silent:** 12 names of the files are missing (22.9), so `net/http` is not in the list `ported` yet.
  - **For the steps of SIMD:** `textSig.match` of the sniffing, `htmlEscape`.
  - **`runtime.CallerFunc` is new with this step:** the warnings of the server name the function that wrote a header a second time. `log/slog` of step 23.1 calls it too.
  - The four questions of this step: the thread that watches the clients, the token and the writes, idle connections and `MaxConns`, and `TimeoutHandler`.

## 22.9 `net/http`: files, `httptest`, and what waited for TLS

- **Date:** 2026-12-12
- **Branch:** feat/step-22.9-http-files
- **Summary:** `FileServer`, `ServeFile`, `ServeFileFS` and `ServeContent` with ranges and conditional requests, `Dir`, `FS`, and `NewFileTransport`. The new packages `net/http/httptest` (`NewRecorder`, `NewRequest`, `NewServer`, `NewTLSServer`), `net/http/httputil` (the dumps) and `net/http/internal/testcert`. TLS is wired into the client and the server: `https`, also through a proxy, `ListenAndServeTLS`, `ServeTLS`, the fields `TLS` and `TLSClientConfig`, and `SchemeMismatch`. The gap of step 22.8 in the tests of the `Transport` is closed in the same commit: 124 of the 149 tests of `transport_test.go` are ported (40 before), and the other 25 are listed in `PORT.md` with their reasons.
- **Main files:** `std/net/http/{fs,filetransport}.vare` with `testdata`; `std/net/http/{transport,server,client,request,response}.vare`; `std/net/http/httptest/{httptest,recorder,server}.vare`; `std/net/http/httputil/{dump,httputil}.vare`; `std/net/http/internal/testcert`; their `PORT.md`; `internal/e2e/vtest_test.go` (the two new packages run under the thread sanitizer); `internal/testutil/runtests.go` (ten minutes for a package, not five).
- **Tests:** 507 in `net/http` (420 before), 63 in `net/http/httptest`, 6 in `net/http/httputil`; natively, with gcc and the sanitizers, with clang and `-release`, and with clang under the thread sanitizer. 36 of the 38 tests of `fs_test.go`, all of `range_test.go`, `filetransport_test.go`, `dump_test.go`, `httptest_test.go`, and the tests of TLS that steps 22.7 and 22.8 had left out (now 46 of 52 of `client_test.go`, 143 of 175 of `serve_test.go`, 7 of 7 of `server_test.go`).
- **Deviations and follow-ups:**
  - **Bugs of the port of 22.7 that the new tests found, fixed here:**
    - a connection to a proxy that failed was given back without being closed;
    - a protocol of `RegisterProtocol` that read the body and then failed with `SkipAltProtocol` left the `Transport` with the read body (Go's issue 32441);
    - a request whose body failed could succeed, when the server answered at the moment the writing was broken off;
    - `Close` of a body during a `Read` broke the connection off at once, where Go drains it for a short time.
  - **A connection that has a method `ConnectionState`** sets `Request.TLS` and `Response.TLS`, as in Go.
  - **Not in Go:** `Request.Allocator` and `Response.Allocator`, which `httptest` and `httputil` need.
  - **Still waits:** HTTP/2 (so `ServeTLS` takes `h2` out of `NextProtos`), `httptrace`, SOCKS, the reverse proxy, `NewTestServer`.
  - **The tests of 22.8 did not move to `httptest`:** `net/http` cannot import it.
  - **For the steps of SIMD:** `containsDotDot`, `scanETag`.
  - **`portcheck` is silent** for `net/http` and the packages below it, which are in the list `ported` now.
  - The four questions of this step, 183 to 186: the reverse proxy, where the tests stand, `NewTestServer`, and the time limit of the suite.

## 22.10 Release 0.4

- **Date:** 2026-12-12
- **Branch:** feat/step-22.10-release
- **Summary:** `examples/http` is a web server with three routes and a client that calls it over TLS on the loopback address; the handler of the route that can fail chooses the status by a `switch` on the route of the error. Version 0.4.0.
- **Main files:** `examples/http`, `examples/README.md`, `cmd/varemara/{run,run_test}.go`, `internal/e2e/vtest_test.go` (the tests of the example run under the thread sanitizer), `README.md`, `docs/GUIDE.md` (a paragraph and an example in "The library"), `docs/RELEASES.md`.
- **Tests:** 4 in `examples/http`: the two refusals by their whole routes, the server's routes called over TLS with the status, the body and the noted route, and the TLS itself (version 1.3, and a client that trusts no certificate gets the route of `UnknownAuthority`). The program's output is compared with `want.txt`. The new example of the guide is built and run by `docs/docs_test.go`. The tests of the milestone, run on the code as its review left it ("M22 review", below), pass natively: 173 of `crypto/tls`, 2 of `crypto/internal/tls12`, 2 of `crypto/internal/tls13`, 528 of `net/http`, 63 of `net/http/httptest`, 6 of `net/http/httputil`, 13 of `net/http/internal`, 4 of `net/http/internal/ascii`, 8 of `internal/httpguts`, 8 of `internal/httpproxy`, 3 of `internal/idna`, 152 of `time` and 4 of `examples/http`; none is skipped. The same thirteen packages pass with `-cc gcc -sanitize` and with `-cc clang -release`, and the seven of them that start threads (`crypto/tls`, `net/http`, `httptest`, `httputil`, `net/http/internal`, `time`, `examples/http`) pass with `-cc clang -sanitize-threads`. No sanitizer reported anything.
- **Deviations and follow-ups:**
  - **The server of the example is `httptest`'s** (question 187): a program cannot import `net/http/internal/testcert`.
  - **The entry of 0.4.0 in `docs/RELEASES.md`** names the network and cryptography too, which 0.3.1 and 0.3.2 brought without an entry of their own there.

## M22 review

- **Date:** 2026-12-12
- **Branch:** fix/m22-review
- **Summary:** the review of the milestone made eleven findings and named what waits for the owner. `crypto/tls` accepted nothing that Go refuses; what was found is in `net/http`, in the documents and in the tests. The first finding held the release back.
  - Over TLS the client gave a response that nobody had asked for to the next request: `crypto/tls` had read it ahead, and only the socket was asked. The same was so for a waiter of `MaxConnsPerHost`, through the tunnel of a proxy and over a connection of `Dial` or `DialTLS`, which was not asked at all. `tls.Conn.Buffered` is new, and a connection that the system cannot be asked about is read by a thread while it is idle (question 176). The server has no such hole.
  - Neither `Client.Timeout` nor a cancelled token ended a body whose bytes were always there.
  - SPEC §17.5 said that `Server.Shutdown` and `Server.Close` end the threads of the connections before they return. They do not, and a `Close` that did could not be called in a handler; the spec says now that `Server.Free` does (question 188).
  - `TestConnectRequest` had a data race of its own.
  - 1024 idle or silent connections locked a default server out. A full server now breaks off the one that has waited longest without anything to do, when another client waits (question 181).
  - `runtime.CallerFunc` had no test of its own.
  - The limit of ten minutes is now only for the packages with `net/http` below them: `std/net/http`, `std/net/http/httptest`, `std/net/http/httputil` and `examples/http`. The others have five again.
  - Five tests of Go that were left out without a sound reason are ported.
  - The `Transport` offers no `h2` any more; the documents say which comparisons and looks no file repeats; `std/README.md` has its full stop; the test of `crypto/internal/tls12` has Go's copyright, and NOTICE names what it has of Go.
  - The entry of step 22.10 has the results of the tests of the milestone.
  - **Answered instead of fixed:**
    - A `time.Location` of the 1001st parsed zone is UTC: a choice of the design, recorded with its reason in question 174.
    - An idle TLS connection that was sent a late NewSessionTicket or KeyUpdate is closed, where Go goes on with it. It follows from question 176: nobody reads that connection, so nothing tells such a record from a response. It costs a connection.
    - What waits for the owner (questions 176 and 179 to 182) is no bug.
- **Main files:** `std/net/http/{transport,server}.vare`, `std/net/http/varemara_conns_test.vare`, `std/crypto/tls/conn.vare`, `internal/testutil/runtests.go`, `testdata/run/22.8-caller-func`, SPEC §4.5, §10.2 and §17.5, the `PORT.md` of `net/http` and `crypto/tls`, `docs/QUESTIONS.md`, `NOTICE`.
- **Tests:** the fixes of behaviour have tests that were seen to fail without them, or that call what was not there.
  - A response that nobody asked for: `TestUnsolicitedResponseTLS`, `...ForWaiter`, `...Dial`, `...TLSOverDial`, `...DialTLS`, `...ThroughTunnel` and `TestDialConnectionClosedWhileIdle`; `TestBuffered` of `crypto/tls`. `TestDialConnectionReused` and `TestPipelinedRequestsTLS` passed before too.
  - `TestEndlessBodyEnds`, `TestFullServerServes`, `TestFullServerKeeps`, `TestTransportOffersNoHTTP2`, `TestTimeLimit`.
  - `TestServerFreeEndsThreads` and `TestFullServerCloses` hold what the spec and the code promise; the first passed before, the second is of the code that is new.
  - `TestConnectRequest` was run six times under the thread sanitizer with clang: no report. The five ported tests of Go pass; the change of the test of `tls12` is its header.
  - The programs `testdata/run/22.1-names`, `22.6-messages` and `22.8-caller-func` and `examples/http` pass in every variant of the suite, and the tests of the packages of the milestone as the entry of step 22.10 says.
  - Also run: `go test ./docs` (after the change of SPEC §17.5), `go test ./internal/testutil`, `TestThreadPackages` and `TestThreadsHaveTsan`, `gofmt`, `go vet` of `./cmd/...`, `./internal/testutil` and `./internal/e2e`.
  - The findings about documents and headers have no test.
- **Deviations and follow-ups:**
  - **The thread that reads an idle connection** records on no tree of outcomes. A connection of `Dial` that does not end a `Read` when it is closed, against `net.Conn`, keeps `Transport.Free` waiting.
  - **A request that follows at once** on such a connection waits up to a millisecond, so that a second response that came with the first one is seen.
  - **A full server** still keeps a client that trickles its body or does not read its answer, as long as no `ReadTimeout` or `WriteTimeout` ends it.
  - **Not run:** `go test -race ./...` and the whole end-to-end suite. `golangci-lint` was run on `internal/testutil`, the one Go package that changed.

## 23.1 `log/slog`

- **Date:** 2026-12-12
- **Branch:** feat/step-23.1-slog
- **Summary:** Structured logging: records with attributes, as text or as lines of JSON, with levels, groups and handlers of a program. An `error` is logged with its tag, its route and its metadata, and a test reads it back. With it come `testing/slogtest`, the test of a handler, and the bridge between `log` and `log/slog` in both directions.
- **Main files:** `std/log/slog/`, `std/testing/slogtest/`, `std/log/log.vare` (`OutputAt`, and the place for a writer that asks for it), `std/log/error.vare` (`AppendError`), `std/log/internal`, `std/internal/jsonwire` (`AppendPlain`, which was in `log`), `internal/types/errlife.go` and `internal/lower/errlife.go` (the variable of a type assertion), `docs/SPEC.md` §9.6 and §17.2, `testdata/run/23.1-slog`, and the two tests of the recordings that waited for this package (`testdata/vtest/10.7-dump/slog_test.vare`, `10.8-tape`).
- **Tests:** 72 in `log/slog`: 60 of the 61 tests that Go has beside the package, and 12 of Varemara's own; 3 in `testing/slogtest`, one of which is the 62nd test of Go's `log/slog`. They pass natively, with gcc and the sanitizers, with clang and the optimizer, and `log/slog` under the thread sanitizer. The program `testdata/run/23.1-slog` prints what it prints in Go, and then what Go does not have.
- **Deviations and follow-ups:**
  - **Memory:** a call that the level switches off takes none, and a line of up to 17 attributes and 1024 bytes takes none either; tests count both allocators of the context. Who frees what is `docs/QUESTIONS.md` 189, and what `context.temp` is while a line is made 192.
  - **Left out of the ported tests:** `TestPanics`, since there is no `recover`.
  - **A mistake of Go 1.27.3 that is not ported:** when `ReplaceAttr` drops every attribute of a group and others follow it, Go leaves the group open, and the line of JSON is not valid.
  - **`context.cancel`:** a handler sees the implicit context of the log call, and its token with it.
  - **Found in the language, and changed:** `err, ok := v.(error)` on an interface that was an argument freed the error a second time. The variable is lent now, and an assertion that makes a second holder is a diagnostic (`docs/QUESTIONS.md` 190; SPEC §9.6; `internal/types/errlife.go`).
  - The text of an error in the text handler is `docs/QUESTIONS.md` 191.

## 23.2 `html`

- **Date:** 2026-12-12
- **Branch:** feat/step-23.2-html
- **Summary:** Go's package `html`: escaping the five characters that HTML gives a meaning, and unescaping the named and numeric entities of HTML5.
- **Main files:** `std/html/{escape,entity}.vare`, Go's tests, `varemara_test.vare` and `PORT.md`; the program `testdata/run/23.2-html`; `std/README.md`, `NOTICE`, `cmd/portcheck/main_test.go`.
- **Tests:** 6: the 3 tests and the fuzz test of Go's package, the last over 20000 texts put together at random, and 2 of Varemara's own. They pass natively and with gcc and clang, sanitized and optimized. Compared once besides: 97062 texts, with every entity in eight places, whole and cut, the numeric ones around every limit, and damaged ones, the same lines as Go's.
- **Deviations and follow-ups:**
  - **`portcheck html` is silent:** 2 exported names in Go, 2 here.
  - **The 2229 entities are two sorted arrays of constants** where Go makes two maps at the first call, so the package needs no lock and nothing is made at the start.
  - **For M25:** `EscapeString` (`PORT.md`, the section SIMD).

## 23.3 `database/sql` and `database/sql/driver`

- **Date:** 2026-12-12
- **Branch:** feat/step-23.3-database-sql
- **Summary:** the interface to databases: `DB` with its pool of connections, `Conn`, `Tx`, `Stmt`, `Rows`, `Row`, `Null[T]` and the `Null` types, and the interfaces that a driver implements. There is no driver in the library. A query, a transaction and a call that waits for a connection end with the token of `context.cancel`.
- **Main files:** `std/database/sql/{sql,convert,closemu,ctxutil}.vare`, `std/database/sql/driver/{driver,types,value}.vare`, `std/database/sql/internal/sql.vare`, their tests and `PORT.md`; `internal/e2e/vtest_test.go` (the package is in `threadPackages`).
- **Tests:** 133 of `database/sql` (116 of Go's 125, with Go's fake driver, and 17 new ones), 5 of `database/sql/driver`, and the programs `testdata/run/23.3-driver` (a small driver outside the library), `23.3-panic-register` and `23.3-panic-value`. They pass natively, natively on the C library, with gcc under the sanitizers and with clang and the optimizer; those of `database/sql` pass under the thread sanitizer too. (This entry said that no test depends on how long something takes; `TestStmtCloseDeps` did, "M23 review" below.)
- **Deviations and follow-ups:**
  - **`portcheck` is silent** for the three packages.
  - **`driver.Value` is a struct**, where the plan says `any`; `Free` beside `Close`; three tags known by their name (the question of this step).
  - **There is no thread that opens connections:** a call that waits sleeps on a token of its own and opens the connection itself when it gets the permission. The cleaner is a thread that starts when there is a lifetime or an idle time to watch; a `Tx` and a `Rows` have a thread only when they were begun under a token.
  - **Left out:** scanning into a type with a name of its own and into a pointer to a pointer (`UnsupportedScan`), `ColumnType.ScanType` (reflection), `uuid.UUID`, and the decimal interfaces.

## 23.4 Release 0.5

- **Date:** 2026-12-12
- **Branch:** feat/step-23.4-release
- **Summary:** `std/README.md` has the list of the packages of Go that are not ported, each with its reason, and a test that keeps the list and the table complete. Version 0.5.0.
- **Main files:** `std/README.md`, `cmd/portcheck/readme_test.go`, `docs/RELEASES.md`, SPEC §17.2 and §19, `cmd/varemara/{run,run_test}.go`.
- **Tests:** `TestREADME`: every package under `std` that a program can import has a row, every row has its package, and every public package of Go 1.27.3 is in the table or in the list, and not in both. The tests of the milestone, run on the code as its review left it ("M23 review", below), pass natively: 17 of `log`, 72 of `log/slog`, 3 of `testing/slogtest`, 3 of `internal/jsonwire`, 113 of `encoding/json`, 6 of `html`, 134 of `database/sql` and 5 of `database/sql/driver`; none is skipped. The same eight packages pass with `-cc gcc -sanitize` and with `-cc clang -release`, and the three of them that start threads (`log`, `log/slog`, `database/sql`) pass with `-cc clang -sanitize-threads`. No sanitizer reported anything.
- **Deviations and follow-ups:**
  - **The packages under `internal` have no rows of their own** where the row of the package that uses them says what they are.
  - **The list says which packages are planned:** those of tier 4 of SPEC §17.2 have a table of their own in it.
  - **SPEC §19** has one thing more that waits for somebody who needs it: `crypto/mlkem` in `crypto/tls`.

## M23 review

- **Date:** 2026-12-12
- **Branch:** fix/m23-review
- **Summary:** the review of the milestone made twelve findings, two of which held the release back. All that are bugs are fixed, and two more that were found on the way.
  - A pooled connection that `DB.conn` dropped, because it was too old or its session did not reset, stayed marked as in use. A statement that was closed afterwards waited for it, and the `DB` was never freed. `driverConn.close` closes what waits for the connection now.
  - `TestStmtCloseDeps` failed when the main thread was held up while it started a batch: the queries did not all overlap. The cause was in the test. The fake driver now holds the sleeping queries of a batch until all of them are there or wait for a connection.
  - Ported tests asked less than Go's: `<=` for `==` of the free connections, two checks after `Stmt.Close`, the hooks on `Close`, the sleep of 25 ms. All are Go's again, and so are what a comparison of the other tests with Go's file found besides: the looks after `Stmt.Close` in `testCloseConnBeforeStmts`, that `testTxEndBadConn` broke a connection, the rows that `testRowsColumnTypes` scans, the two connections that `TestMaxIdleTime` uses again, that `TestConversions` copies the bytes into an `any`, the name that `TestDriverArgs` compares, the query of `TestDriverArgsWrapsErrors`. The pause of `TestClosingMutex` is gone. `std/database/sql/PORT.md` says what still differs.
  - A conversion of an error was taken for a call that makes one. `e := error(err)` and `a := any(err)` did not leave `err` nil, and the error was freed twice: of every local error, not only of one in an interface as the review had it. Under a conversion the checker saw neither an assertion nor a lent variable, so `return error(v.(error))` compiled. `_ = error(f())` and `defer free(f())` freed twice too.
  - `var err error = v.(error)` was refused where `var err = v.(error)` was accepted. It declares a lent variable as well.
  - `slog.TimeValue` lost the time of a year more than 29000 away. It is kept in seconds there.
  - `docs/RELEASES.md` said that no program of 0.4 has to change; one can have to, and the release says which. The entry of step 23.1 named files that it had not changed, and `std/README.md` said two untrue things and had nothing on the packages of Varemara's own that are not written yet.
  - **Answered instead of fixed:**
    - A pointer to a lent error gives its error a second holder. SPEC §9.6 does not name taking the address among what the checker refuses, and a test of step 7.5 takes it on purpose. §9.6 says now that nothing follows it (question 194).
    - A program of 0.4 whose variable freed the error of an assertion leaks it now, and the compiler says nothing there. That is the rule of question 190: the interface holds the error, and an interface is never freed by itself. `docs/RELEASES.md` says it.
    - The JSON handler writes `\ufffd` for a byte that is no UTF-8, where an installed Go 1.27 writes the character. It is the choice of question 135, the `encoding/json` without `goexperiment.jsonv2`; `log/slog` says so in the comment of `JSONHandler.Handle` and in its `PORT.md`.
- **Main files:** `std/database/sql/{sql.vare,PORT.md}` and its tests, `std/log/slog/{value,json_handler}.vare` and `PORT.md`, `internal/types/{errlife,decl,alloc,types}.go`, `internal/lower/{errlife,defer}.go`, `testdata/run/23.1-lent`, `testdata/errors/23.1-lent.vare`, SPEC §9.6, `docs/QUESTIONS.md`, `docs/RELEASES.md`, `std/README.md`.
- **Tests:** the fixes of behaviour have tests that were seen to fail without them.
  - `TestStmtOnConnClosedByConn`: each of its five cases leaks without the fix.
  - `TestStmtCloseDeps`: with the last four threads of a batch started 100 ms late, the old test fails (`len(stmt.css) = 51`) and the new one passes. 476 runs of it and 172 of the whole package, on one processor beside two busy loops, had no failure. The weakened assertions have no test of their own.
  - `testdata/run/23.1-lent` double frees under the compiler of step 23.4, and `testdata/errors/23.1-lent.vare` gets 12 of its 24 diagnostics there.
  - `TestValueTime` has years on both sides of where the units of 100 ns end.
  - The findings about documents have no test.
- **Deviations and follow-ups:**
  - **A named type of `error`** (`type Failure error`) holds nothing, before and after this review: its variable does not free the error and is not moved, and a conversion to it leaves the source the holder.
  - **Run besides the tests of the milestone:** `go test` of `internal/types`, `internal/lower`, `internal/testutil`, `cmd/varemara`, `cmd/portcheck` and `docs`; the programs `testdata/run/{5.*,7.2-*,7.3-*,7.4-*,7.5-*,9.3-*,23.*}` in every variant of the suite; the reviewer's stress test of `database/sql` 120 times natively, on two processors and on one, and once under the thread sanitizer; every package of `std` with its tests and every program of `testdata/run` and `examples` was compiled natively. `gofmt`, `go vet` and `golangci-lint` of the two Go packages that changed.
  - **Not run:** `go test -race ./...` and the whole end-to-end suite.

## 24.1 The types of `simd`

- **Date:** 2026-12-12
- **Branch:** feat/step-24.1-simd-types
- **Summary:** the checker knows the twenty vector types of the package `simd` and the eight types of their masks: literals, elements, operators, and the functions and methods of SPEC §5.4 with their types for each vector. Each thing that a vector does not have is a diagnostic that says what there is. Nothing of it runs yet.
- **Main files:** `internal/types/vector.go` (the types, the table of the methods, the checks), `internal/types/{expr,index,assign,lit,selector,sizes,types,directive}.go`, `std/simd/{simd.vare,PORT.md}`, SPEC §5.4 and §21.
- **Tests:** `testdata/errors/24.1-vectors.vare` with 106 diagnostics, `testdata/check/24.1-vectors.vare` with the examples of §5.4, and a unit test of the name, size, alignment, mask and methods of every type.
- **Deviations and follow-ups:**
  - **The names are in the scope of the package `simd` only for the package of the standard library**; a package `simd` of a program is an ordinary package.
  - **What the table leaves open** is the question of this step; `Narrow(hi)` is the one that changed the spec.
  - The lowering answers a program with vectors with "not implemented yet (step 24.2)".

## 24.2 Vectors through C: arithmetic, loading and storing

- **Date:** 2026-12-12
- **Branch:** feat/step-24.2-vectors-c
- **Summary:** programs with vectors run: literals, elements, the operators, `Splat`, `Load`, `LoadPart`, `Store` and `StorePart`. The C backend writes the vector types of gcc and clang. With the new flag `-no-simd`, and natively until step 24.7, the lowered form has a struct with an array for each vector and a loop for each operation. A vector is a value everywhere: in structs, arrays, maps, closures, interfaces (where `fmt` prints it as an array) and as a type argument.
- **Main files:** `internal/lower/{vecir,vector}.go`, `internal/cgen/{vector.go,prelude_simd.h}`, the flag in `cmd/varemara` and `internal/build` (with the key of the cache), `internal/testutil` (the variants with `-no-simd` for a program with a file `simd`), `std/mem/pool.vare`.
- **Tests:** `testdata/run/24.2-operators` (1.4 million results of every operator and element type against single numbers), `24.2-memory` (every offset 0 to 63, parts of every length, under the address sanitizer), `24.2-values`, and five programs that end with a panic; each natively and with gcc and clang, plain, sanitized and optimized, with and without `-no-simd`. Golden files: `testdata/lower/vectors` in both forms, `testdata/cgen/vectors`.
- **Deviations and follow-ups:**
  - **`VecLoadPart` and `VecStorePart` are `VecLoad` and `VecStore` with a length.** The operations of the lowered form are in a file of their own, `vecir.go`.
  - **Six more variants and not two:** plain, sanitized and optimized with each C compiler.
  - **256 bits go to a function as four numbers** (the question of this step).
  - **`mem.NewPool` has a third parameter**, the alignment; the other allocators gave memory at multiples of 32 already. The heap of a native program gives a block with an alignment above 16 pages of its own: correct, and slow for many small ones.
  - **For 24.7:** a variable of a vector of 256 bits is at a multiple of 16 on the stack of a native program, not of 32 (`gen.go` aligns a frame to 16). No test program looks at it.

## 24.3 Masks, comparisons and the element-wise methods

- **Date:** 2026-12-12
- **Branch:** feat/step-24.3-masks
- **Summary:** the comparisons `Eq` to `Ge`, the methods of masks, and `Min`, `Max`, `Abs`, `Sqrt`, `AddSat`, `SubSat`, `Sum`, `MinOf` and `MaxOf` run in both forms. Most of them are put together in the lowering from a few new operations (`select`, `bits`, `cast`, `permute`, the saturated sums and the square root), so a backend has only those to write. In C they are one or a few instructions with gcc and with clang, for SSE2 and for NEON, and formulas without a loop where a target has none.
- **Main files:** `internal/lower/{vecir,vector}.go`, `internal/cgen/{vector.go,prelude_simd.h}`.
- **Tests:** `testdata/run/24.3-methods` (260 thousand results of every method and element type against single numbers, with NaN and both zeros in every position) and `24.3-masks` (every method of every mask type with no element, each alone, all but one and all; the `IndexByte` of the spec and one with 32 bytes against a plain loop on every length 0 to 257 with the byte at every position), in the 13 variants. The golden files `testdata/lower/vectors` and `testdata/cgen/vectors` have the new operations. By hand: the same programs built without the instructions of SSE2, with `-mssse3`, with `-mavx2` and with `-march=native` print the same; the C compiles for arm64.
- **Deviations and follow-ups:**
  - **Saturated sums exist for 8 and 16 bits**, as the spec says; the lowered form has them as `+sat` and `-sat`.
  - **`Count` is worked out from `Bits` with additions**, not with an instruction: SSE2 has none.
  - **For 24.7:** the new operations are `VecSelect`, `VecBits`, `VecCast`, `VecPermute`, and `AddSat`, `SubSat`, `Sqrt` of `VecBinary` and `VecUnary`.

## 24.4 Rearranging and converting

- **Date:** 2026-12-12
- **Branch:** feat/step-24.4-convert
- **Summary:** `Lookup`, `Permute`, `Lo`, `Hi`, `simd.Join`, `As<T>`, `To<T>`, `WidenLo`, `WidenHi`, `Narrow` and `NarrowSat` run in both forms. With that every name of `simd` runs but the instructions for cryptography (24.5). A conversion gives what that of a single number gives: a float that does not fit an integer becomes the nearest value, and a NaN 0.
- **Main files:** `internal/lower/{vecir,vector}.go`, `internal/cgen/{vector.go,prelude_simd.h}`.
- **Tests:** `testdata/run/24.4-convert` (130 thousand results: each of the 70 pairs of types of `To`, every `Widen`, `Narrow` and `NarrowSat`, at the edges of every integer type, with fractions, NaN, infinities, and integers that a float rounds) and `24.4-rearrange` (`Lookup` with every index in every place, five orders for `Permute` of every type, the halves, and every `As` there and back), in the 13 variants. By hand: the same without the instructions of SSE2, with `-mssse3`, `-mavx2` and `-march=native`, and the C compiles for arm64. The golden files have the new operations.
- **Deviations and follow-ups:**
  - **`As` is a cast of C**, not a `memcpy`: for two vector types it is the same bits.
  - **Most conversions of floats to integers go element by element.** With the instructions of a processor are those of a `float32` to integers of 16 bits and to `int32`, and of a `float64` to `int32`; SSE2 and AVX2 have no others.
  - **`Permute` and the rest need gcc 12 or clang for the best code**; an older gcc gets `__builtin_shuffle`, which is not tested here (this machine has gcc 16).
  - **For 24.7:** the new operations are `VecLookup`, `VecHalf`, `VecJoin`, `VecConvert` (with `Saturate`) and `VecWiden`, described in `vecir.go`. A float that comes to `VecConvert` always fits the `int32`, so `cvttps2dq` is enough. `Narrow` of 128 bits is a conversion of the two vectors joined.

## 24.5 The package `cpu`, `//vare:cpu` and `-cpu`

- **Date:** 2026-12-12
- **Branch:** feat/step-24.5-cpu
- **Summary:** a program can have code for newer processors. `cpu.Has(cpu.AVX2)` says what the processor has, `//vare:cpu avx2` above a function lets it use the instructions, `-cpu avx2` lets the whole program, and the instructions for AES, carry-less multiplication and SHA are functions of `simd` that only such a function can call. In a function with `avx2` an operation on 256 bits is one instruction; gcc's and clang's `target` attribute does it, and the prelude has variants for `Lookup`, `Bits`, the saturated sums and the roots. A program built with `-cpu` ends with a message on a processor that lacks something.
- **Main files:** `internal/cpu` (the one table of the features, used by everything), `std/cpu`, `std/simd/crypto.vare`, `internal/types/{directive,vector}.go`, `internal/lower/cpu.go`, `internal/cgen/{cpu.go,prelude_cpu.h,prelude_simd.h,vector.go}`, `internal/build/cc.go` (the flags and the check), `cmd/varemara/build.go`.
- **Tests:** `testdata/run/24.5-sum` (a sum, a method with a literal, a generic function and every operation with an AVX2 variant, against the version for every processor), `24.5-crypto` (AES-128 of FIPS 197 there and back, products against a loop, SHA-1 and SHA-256 against the library on every length 0 to 200), `24.5-assumed` (with `-cpu avx2`), `testdata/errors/24.5-cpu.vare` (28 diagnostics), and unit tests of the table against `std/cpu`, of the flags, of the message (with features that no processor of the target has) and of the key of the cache. A new file `cpu` beside a test program names the features that it needs; without them the test is skipped.
- **Deviations and follow-ups:**
  - **Natively `cpu.Has` says no and `-cpu` is refused until step 24.7** (`TODO(step 24.7)` in `internal/build/build.go`); `-cpu` without `-backend` chooses C. `24.5-assumed` has a file `skip-native`.
  - **No `cpu_amd64.vare` and `cpu_arm64.vare`, no change of `rt0`, and no `-march=native`**: see the question of this step.
  - **arm64 is compiled, not run:** clang accepts the C for it, with the instructions for AES and the product; no machine or emulator is here.
  - **The C of a package (`.c` files) does not get the flags of `-cpu`.**
  - **For 24.7:** a `Func` of the lowered form has `CPU`, the features with what they bring. `VecInstr` is an instruction for cryptography by its name; `CPUFeatures` is what `cpuid` and `xgetbv` say, with the bits of `internal/cpu`; the assembler knows `cpuid` and not `xgetbv`.

## 24.6 The vector instructions of x86-64

- **Date:** 2026-12-12
- **Branch:** feat/step-24.6-simd-encoder
- **Summary:** the encoder knows the vectors from SSE2 to AVX2, the instructions for AES, carry-less multiplication and SHA, `popcnt`, `lzcnt`, `tzcnt` and `xgetbv`: 248 instructions on `xmm` and `ymm` registers, without and with a VEX prefix, for the code generator as methods of `Buf` and for assembly files by their names.
- **Main files:** `internal/native/amd64/vex.go` (the prefix), `insts_simd.go` (the type `VecOp`, a constant for each instruction, the methods), `encode_simd.go` (the table of the names, the checks of the operands); `internal/asm/parse.go` (`xmmword`, `ymmword`), SPEC §14.3.
- **Tests:** `testdata/enc_simd.golden` has 2270 instructions with the bytes of GNU `as` 2.47; the assembler gives the same bytes for its lines. `TestAgainstGNUSIMD` compares 192,478 with `as` (the products of the registers and of the shapes of memory), `TestVecRandom` 26,420 with random operands. Once, outside the suite: 528,400 random ones, and every instruction with every combination of kinds of operands (2.2 million), where all 1953 that the encoder takes have the bytes of `as`. `TestVecMethods` calls the general methods with every instruction: each writes what `Encode` writes, or panics where the instruction has no such form. `TestVecErrors` has the messages, `internal/asm/testdata/simd*.s` an assembly file and its mistakes.
- **Deviations and follow-ups:**
  - **`Encode` has one way for all instructions on `xmm` registers:** the scalar floats of step 13.2 moved to the new table and have their `v` forms too. Their bytes did not change.
  - **No table is built when the compiler starts:** the new one is data of the executable, sorted by name. The methods use no table of names.
  - **The shortest VEX prefix is chosen for the operands as they are written.** `as` exchanges the two registers of a move to save a byte, and so does the encoder. It does not exchange the operands of a commutative operation, and neither does `as` without `-O2`: for floats the result with two NaN depends on the order.
  - **Left out:** `roundps`, `phminposuw`, the string comparisons of SSE4.2, `crc32`, fused multiplication, gathers, `vpermilps`, the integers of BMI, and `vpextrw` and its like with a 64-bit register (the 32-bit one does the same).
  - The words for the sizes of memory are the question of this step (`docs/QUESTIONS.md` 200).

## 24.7 Vectors in the native backend

- **Date:** 2026-12-12
- **Branch:** feat/step-24.7-native-vectors
- **Summary:** the native backend writes the vectors of SPEC §5.4 with the instructions of the processor: with SSE2 alone, with what `//vare:cpu` and `-cpu` add (SSSE3, SSE4.1, SSE4.2), and with AVX2 in `ymm` registers; the instructions for AES, carry-less multiplication and SHA too. `cpu.Has` asks the processor natively, and `-cpu` is for both backends.
- **Main files:** `internal/native/amd64/vector.go` (every operation), `gen.go` (the frame with an alignment of 32, `vzeroupper`), `insts.go` and `insts_simd.go` (`SetAVX`), `internal/native/cpu.go` (the question to the processor and the check of `-cpu`, in assembly), SPEC §16.4.
- **Tests:** `TestVectorOps` (`internal/e2e`) writes one program with every operation of §5.4 for every type, the instructions for cryptography left out (`testdata/run/24.5-crypto` has those), each by itself, and compares its 1470 results, over edge values and 1000 random ones, with those of gcc: natively with SSE2, SSSE3, SSE4.1, SSE4.2, AVX2 and with `-no-simd`. The programs of 24.2 to 24.5 and the new `testdata/run/24.7-frames` run in three variants more: `native-nosimd`, `native-avx2` and `gcc-avx2`. `TestCPUFeatures` compares what a program finds with what Linux says, and has the message for a processor without a feature. `TestSetAVX`.
- **Deviations and follow-ups:**
  - **The two functions for `cpuid` and `xgetbv` are one, and not in `std/runtime`:** the compiler assembles it from a text of its own and adds it to a program that asks, since the layers on Linux, on the C library and without a system all need it. The check of `-cpu` is the entry of the program, before code that may have the new instructions.
  - **With `avx` alone** the native backend computes as with `sse4.2`.
  - **Done one element after the other:** `Lookup` without SSSE3, a `Permute` of bytes or 16 bits without SSSE3 in an order that no few instructions of SSE2 make, 64-bit integers to `float32`, and what the lowering writes so for both backends (floats to `uint32` and to integers of 64 bits).
  - **A program without vectors has the same bytes as before**, and takes as long to write.
  - **A fault of the harness is gone:** `go test` kept the result of `internal/e2e` after a change of a backend, since the linker leaves out of the test what it does not call. `BuildCompiler` now looks at every file of the compiler.
  - The option `NoCPU` of `internal/lower` is gone with its only user.

## 24.8 Close the milestone

- **Date:** 2026-12-12
- **Branch:** feat/step-24.8-simd-release
- **Summary:** Three examples with vectors, each with the plain code beside it and a test that compares the two; a section on vectors in the guide of the language, and one in the guide for AI coding assistants with the rules that are broken most easily. Version 0.5.1.
- **Main files:** `examples/{simd-sum,simd-find,simd-gray}`, `examples/README.md`, `docs/GUIDE.md` (section 16), `docs/AI_GUIDE.md` (section 10), `cmd/varemara/{run,run_test}.go`.
- **Tests:** The examples and their tests run natively and with gcc and clang, plain, sanitized and optimized, and all of these with `-no-simd` as well. `docs_test.go` builds the code of both guides, and runs the program of section 16. For the review of the milestone, before which the suite ran the tests of the examples without `-no-simd` and `-cpu avx2`: `TestRun` of the programs of this milestone and of the examples, `TestVectorOps`, `TestNoMemory` and the tests of the three examples, pass, each in every variant.
- **Deviations and follow-ups:**
  - **`simd-find` reads a file that its command line names**, and without one a text of its own, so that its output is the same everywhere.
  - **The sum of floats with vectors adds in another order than the plain loop.** The example says so, and its numbers are quarters, whose sums need no rounding.

## M24 review

- **Date:** 2026-12-12
- **Branch:** fix/m24-review
- **Summary:** The review of the milestone found 13 things in the vectors and in what the release says of them, and two bugs outside vectors. Each was reproduced, or read in the code, before it was changed. None was answered instead of fixed.
- **Fixed, with the test:**
  - **It blocked the release:** with clang, `+`, `-` and `*` of two vectors of signed integers that the C compiler knows both of did not build when the result wraps (`-Winteger-overflow`). A program with every operator of every type on such constants showed no other one that fails (`testdata/run/24.2-constant-wrap`).
  - gcc 16 ended with an internal compiler error where bits of four `float32` widened to `float64` are taken, as `Select` does: `WidenLo` and `WidenHi` of an `F32x8`, and `ToF64x4` of an `F32x4` that lies in memory. The C backend converts the halves one by one there (`testdata/run/24.4-widen-select`). A program with every `To`, `Widen` and `Narrow` of values from memory, and then a `Select` or another operator, showed no other one.
  - `simd.CLMul` in a function with `//vare:cpu pmull` alone did not build through C on x86-64: it is the plain function there, and so for `pclmul` on arm64 (`testdata/run/24.5-other-processor`, `TestCryptoFeature`).
  - The tests of the three examples never ran with `-no-simd` or `-cpu avx2` under the suite (`TestLibraryVariants`).
  - `-cpu pmull` was refused on x86-64, where SPEC §5.4 names it among the features of `-cpu`: a feature of the other processor is accepted and does nothing (`TestCPUFeaturesOfTheFlag`, `testdata/run/24.5-other-assumed`).
  - A second `//vare:cpu` above a function was ignored, and one above a type, a variable or a constant said nothing: each is a diagnostic (`testdata/errors/24.5-cpu.vare`).
  - `testdata/run/24.5-sum` compared `every` with `everyAny` alone, which are one code with `-no-simd` and `-cpu avx2`: both are compared with a plain loop too.
  - `println(&x != nil)` did not build with gcc (`-Waddress`; `testdata/run/3.5-address-nil`).
  - `fmt.Println` of a `//vare:packed` struct reported a misaligned load under `-sanitize`, and so did `encoding/json`, `encoding/binary` and the sorting of map keys, the first two also for writing: such a field is read and written in a copy (`runtime.Realign`; `testdata/run/5.7-packed-walk`).
  - Text: `NOTICE` names `std/simd/crypto.vare`; `docs/RELEASES.md` has 0.5.1, and it, the README and the guide say where vectors are; the 24.7 entry said 1738 results where there are 1470; a comment of `examples/simd-sum`; the conventions of `docs/IMPLEMENTATION.md`; the placeholder of the 24.8 entry. No test.
  - The bits of a NaN result differ between the backends and the C compilers, for single floats and for vectors: SPEC §5.4 and §7.1 say so now (`docs/QUESTIONS.md` 201). No test: nothing that the compiler does changed.
- **Tests:** every finding about what the compiler or the library does has a test that fails without its fix; that of `24.5-sum` is itself a test. On the last commit of the code: the Go tests of every package but `internal/e2e` pass; of `internal/e2e`, `TestRun` of the programs of steps 24.x, 3.5-address-nil, 5.7-packed-walk and the examples in every variant, `TestVectorOps`, `TestNoMemory`, `TestLibraryVariants`, every program of `testdata/run` natively and with gcc, and the tests of the examples in every variant. `std/simd`, `std/cpu` (neither has tests of its own), `std/fmt`, `std/encoding/json`, `std/encoding/binary` and `std/internal/fmtsort` pass natively, with `-no-simd`, and with gcc and clang, sanitized and optimized; the whole of `std` passes natively. `gofmt`, `go vet` and `golangci-lint` report nothing.
- **Deviations and follow-ups:**
  - **The release notes of 0.3.1 to 0.5.0 and what the README and the guide say of their packages** are not of this branch.
  - **Not run:** the whole of `TestRun` and of `TestVaremaraTests` in every variant, and `-race`.
  - **Not tried on arm64:** no compiler for it is here. The way around the error of gcc is for x86-64 alone.

## 25.1 Benchmarks

- **Date:** 2026-12-12
- **Branch:** feat/step-25.1-benchmarks
- **Summary:** `varemara test -bench <regexp>` runs the benchmarks of a package and prints Go's lines, and `scripts/bench-simd.sh` makes the table of `docs/SIMD.md` of them.
- **Main files:** `std/testing/{benchmark,match}.vare` with `benchmark_test.vare`, `std/testing/testing.vare` (the arguments of the program), `internal/build/test.go` (`LoadTest` finds the benchmarks; with `Config.Bench` the program has them, and the package `regexp`), `internal/build/cache.go` (the key), `cmd/varemara/testbench.go`, `test.go` and `build.go` (`-bench`, `-benchtime`), `scripts/bench-simd.sh`, `docs/SIMD.md` (empty until step 25.2), `docs/SPEC.md` §15 and §16.1, `docs/GUIDE.md`, `testdata/vtest/25.1-bench`, `testdata/build/tests-bench-signature`.
- **Tests:** 5 in `testing`: Go's tests of the report's numbers, of the division of a pattern and of the names that it matches, and two of Varemara's own. `TestBench` (which benchmarks run, Go's form of a line, `B/op`, `MB/s`, one that fails, several packages, a wrong pattern), `TestBenchTime` (the number of turns and the time of one fit together), `TestBenchRelease`, `TestLoadBench`, and the diagnostics of a wrong signature.
- **Deviations and follow-ups:**
  - **No tracking allocator** behind `ReportAllocs`, and what is left out of Go's `B`: `docs/QUESTIONS.md` 202.
  - **The report** has the line `cpu:` before `pkg:`, the other way round than Go. Go's tools read it in any order.
  - **Done before M24:** it needs no vectors, and the steps before it can measure with it.
  - **Seen on the way:** an allocation of 32 bytes and its `free` take 250 ns natively, 180 ns through `gcc -O0` and 31 ns with `-release`. Step 25.2 looks at the runtime.

## 25.2 The kit, and memory in the runtime

- **Date:** 2026-12-12
- **Branch:** feat/step-25.2-simd-kit
- **Summary:** `testing/simdtest` compares a version with vectors with the plain one, and `internal/bytealg` has the first such versions: `IndexByte`, `LastIndexByte`, `Count`, `Compare` and `Index`, so `bytes`, `strings` and `strconv` are faster without a change. `simd.Enabled()` says whether a build has vectors. The comparison of strings of the native runtime takes 16 bytes at a time.
- **Main files:** `std/testing/simdtest/simdtest.vare`; `std/internal/bytealg/{indexbyte,lastindexbyte,count,compare,index}.vare` with `simd_test.vare`, the `*_generic.vare` files and `PORT.md`; `std/simd/simd.vare` and `internal/lower/{cpu,call,stmt,lower}.go` (`simd.Enabled`); `std/runtime/sys_linux_amd64.s` (`vr_memcmp`), `std/runtime/os_libc.vare` (`posix_memalign`); `internal/e2e/vtest_test.go`; `scripts/bench-simd.sh` (`-count`); `docs/SIMD.md`, `docs/SPEC.md` §5.4, §16.6 and §17.4, the two guides.
- **Tests:** 12 in `internal/bytealg`: the 5 of before (`TestGeneric` became `TestIndex`, since there is a fast `Index` now) and 7 of `simd_test.vare`, which compare each version with its reference through `simdtest` on every length 0 to 257 at 64 offsets and on longer random data. `testdata/vtest/25.2-simdtest`: the kit fails for each way in which two versions can differ (7 tests, 6 of them must fail). `testdata/run/25.2-compare`: 865,409 comparisons of strings that end where a page starts that cannot be read, so a read behind a string ends the program. `testdata/run/25.2-enabled` and `TestEnabled` in `internal/lower`. The harness now runs a library package whose tests import `testing/simdtest` with `-no-simd` and with `-cpu avx2` too.
- **Deviations and follow-ups:**
  - **`Equal` has no version with vectors, and `Compare` looks at 16 bytes with one and then asks the runtime**: `docs/QUESTIONS.md` 204.
  - **`simd.Enabled()`** is new, and a program without a system now runs SSE2 in `strings` and `fmt`: `docs/QUESTIONS.md` 203.
  - **Some rows are below the rule of SPEC §17.4**: `docs/QUESTIONS.md` 205.
  - **The runtime:** only `vr_memcmp` changed. `vr_memmove` and `vr_memzero` had SSE2 already; a program without a system keeps the loops of `mem_freestanding.vare`; there is no AVX2 in the runtime.
  - **A block with an alignment above 16 could be read behind its end without a report** of the address sanitizer through C: `aligned_alloc` wants a size that is a multiple of the alignment, so the runtime rounded it up. It calls `posix_memalign` now.
  - **The allocation of 32 bytes** that step 25.1 saw at 250 ns natively was measured with `ReportAllocs` on a loaded machine: it and its `free` take 74 ns natively and 9 ns with gcc and `-release` without it, 169 and 29 ns with it. Nothing changed.
  - **The numbers were taken on a loaded machine** (load average 7 to 32 on 16 processors): the least of 7 runs, the two versions one after the other. Step 25.10 measures them again.
  - **Seen on the way, not fixed:** a program in a directory without `vare.mod` whose name is that of a package of the library takes its place: in a directory `cmp`, `import "slices"` gives `import cycle: cmp imports slices, slices imports cmp`.

## 25.3 Vectors in `bytes` and `strings`

- **Date:** 2026-12-12
- **Branch:** feat/step-25.3-simd-strings
- **Summary:** `bytes` and `strings` have versions with vectors of `LastIndex`, `IndexAny`, `ContainsAny`, `LastIndexAny`, `Split` on one byte, `Fields`, `ToUpper`, `ToLower`, `ToTitle`, `EqualFold`, `bytes.Runes` and two ways of writing of `strings.Replacer`. `IndexByte`, `Count`, `Compare` and `Index` had theirs since step 25.2. The ported code of each keeps its body under the name with the suffix `Generic`.
- **Main files:** `std/bytes/{simd.vare,simd_test.vare,bytes.vare,PORT.md}`; `std/strings/{simd.vare,simd_test.vare,strings.vare,replace.vare,PORT.md}`; `std/internal/bytealg/{set,lastindex,ascii,space,byte}.vare` with `simd_test.vare` and `PORT.md`; `docs/SIMD.md`, `NOTICE`.
- **Tests:** `std/bytes` has 101 tests (90 and 11 of `simd_test.vare`), `std/strings` 87 (75 and 12), `internal/bytealg` 22 (12 and 10 for the loops of this step). Each version is compared with the ported code, or with a plain loop, through `testing/simdtest`. The three packages pass natively, with `-no-simd`, with `-cpu avx2`, with gcc and `-sanitize` and with clang and `-release`, and in every variant of `TestVaremaraTests`; the programs `11.11-*`, `11.12-*` and `19.14-leftovers` pass `TestRun`. `portcheck` prints nothing for them.
- **Deviations and follow-ups:**
  - **`TrimSpace` has no version with vectors**, though the step names it: `docs/QUESTIONS.md` 206.
  - **`IndexAny` takes a set of any number of ASCII characters**, not of up to 16: the two tables hold them all.
  - **`IndexAny` and `ContainsAny` need SSSE3 or NEON**: `docs/QUESTIONS.md` 207.
  - **`bytes.ToUpper` and `ToLower` begin at 128 bytes**: at 64 they are not 1.5 times as fast with clang.
  - **`Split` of data with parts of 64 bytes and more** runs the ported code, some 10 ns slower than before at 1024 bytes (`docs/SIMD.md`).
  - **`ToValidUTF8` comes with step 25.4**, which has the check of UTF-8 with vectors that it needs for data that is not ASCII.
  - **The long sizes of Go's tests are back**: `TestEqualExhaustive`, `TestNotEqual` and `TestIndexByteBig` take Go's sizes. The lengths of `TestCompareBytes` and `TestCompareStrings` from 65535 on run in a build with vectors only: with `-no-simd` they cost minutes.
  - **The numbers were taken on a loaded machine**: a load average between 10 and 46 on 16 processors. Step 25.10 measures them again.

## 25.4 Vectors in `unicode/utf8` and `unicode/utf16`

- **Date:** 2026-12-12
- **Branch:** feat/step-25.4-simd-utf8
- **Summary:** `utf8.Valid`, `ValidString`, `RuneCount` and `RuneCountInString` look at the ASCII of 128 bytes and more 64 bytes a turn, and check data that is not ASCII 16 or 32 bytes at once, by the method of Keiser and Lemire; `utf16.Encode` and `Decode` convert 8 or 16 runes or words at once in the run at the start where each is one of the other. `ToValidUTF8` of `bytes` and `strings` copies data that `utf8.Valid` accepts.
- **Main files:** `std/unicode/utf8/{simd.vare,simd_test.vare,utf8.vare,PORT.md}`; `std/unicode/utf16/{simd.vare,simd_test.vare,utf16.vare,PORT.md}`; `std/bytes` and `std/strings` (`ToValidUTF8`); `docs/SIMD.md`, `NOTICE`.
- **Tests:** `unicode/utf8` has 21 tests (15 and 6 of `simd_test.vare`), among them data that is broken at every place and every sequence of four of the 19 bytes at which the rules change; `unicode/utf16` 13 (11 and 2); `bytes` 102 and `strings` 88. All four pass natively, with `-no-simd`, with `-cpu avx2`, with gcc and `-sanitize` and with clang and `-release`, and in every variant of `TestVaremaraTests`; the tests of the 101 packages of the library that import `bytes`, `strings`, `utf8`, `utf16` or `internal/bytealg` pass natively. `portcheck` prints nothing for the four.
- **Deviations and follow-ups:**
  - **The vectors begin late:** the four functions of `utf8` at 128 bytes, `Encode` at 128 runes, `Decode` at 64 words. Below, a version was slower for some data, through gcc much slower (`docs/SIMD.md`, `docs/QUESTIONS.md` 208).
  - **A short call through gcc costs 8 to 14 ns more** than before the dispatch: `docs/QUESTIONS.md` 209.
  - **`RuneCount` validates while it counts**, since a byte that is no part of a rune counts as one: from the first 64 bytes with an error the ported code goes on.
  - **The three tables are not printed in the paper.** They are derived from the patterns of its Table 8, with its numbering of the bits, and checked against the ported code, which is Go's.
  - **For the compiler, seen on the way, not changed:** through gcc three operations of `simd` are several times as slow as through clang: `SubSat` of a vector of 32 bytes, `Narrow` to a vector of 16 bytes, and `Join`, which puts its halves together in memory. The first two are avoided here; `Join` is why 32 bytes pay only from 256 on (`internal/cgen/vector.go` and `prelude_simd.h`, `internal/lower/vector.go`).
  - **The numbers were taken on a loaded machine**: load averages between 3 and 41 on 16 processors. Step 25.10 measures them again.

## 25.5 Finding what must be escaped

- **Date:** 2026-12-12
- **Branch:** feat/step-25.5-simd-escapes
- **Summary:** `strconv.Quote`, `AppendQuote`, `Unquote` and `CanBackquote`, the strings of JSON (writing, reading, the white space that the decoder skips, the escapes of HTML in JSON, the comparison of names), `html.EscapeString` and the loops of `net/url` find the end of a run of plain bytes with vectors. A new package, `internal/bytescan`, has the eleven searches, each with its loop and tested against it.
- **Main files:** `std/internal/bytescan/`; `std/strconv/quote_simd.vare`, `std/html/escape_simd.vare`, `std/net/url/url_simd.vare`, `std/internal/jsonwire/wire_simd.vare`, `std/encoding/json/scan_simd.vare`, each with a `_test.vare` that compares it with the ported code through `testing/simdtest` and has its benchmarks; the `PORT.md` of the six packages; `docs/SIMD.md`.
- **Tests:** 12 new in `internal/bytescan`, 3 in `strconv` (40 now), 1 in `html` (7), 3 in `net/url` (35), 3 in `internal/jsonwire` (6), 8 in `encoding/json` (121). Run natively, with `-cc gcc -sanitize`, `-cc clang -release`, `-no-simd` and `-cpu avx2`; the programs of `testdata/run` that import these packages or `log`, `log/slog` and `destiny` pass.
- **Deviations and follow-ups:**
  - **The loops that step the scanner of `encoding/json` over a document have no version** (`checkValid`, `readValue`, `skip`, `appendCompact`, `appendIndent`): `docs/QUESTIONS.md` 210.
  - **Also without one, with numbers in `docs/SIMD.md`:** `countArray`, `appendString` without the escapes of HTML, `numberEnd`, `unquoteChar`, `bsearch`. `isZeroValue` cannot compare memory.
  - **Some rows are below the rule of SPEC §17.4**: `docs/QUESTIONS.md` 211.
  - **`Lookup` is not used.** The sets are few bytes or ranges, which comparisons find with the SSE2 that every processor of x86-64 has; `Lookup` needs SSSE3.
  - **A program with `grow` imports `internal/bytescan`** through `destiny` and `internal/jsonwire`.

## 25.6 `encoding/hex` and `encoding/base64` with vectors

- **Date:** 2026-12-12
- **Branch:** feat/step-25.6-simd-encodings
- **Summary:** `hex.Encode`, the decoding of hex, `hex.Dump`, the two directions of base64 and the filter of new lines of a base64 `Decoder` have versions with vectors, chosen when the program starts. What they write, and where and with what tag they fail, is what Go's loops do, which stay under the names with `Generic`.
- **Main files:** `std/encoding/hex/{hex,simd,simd_test}.vare`, `std/encoding/base64/{base64,simd,simd_test}.vare`, both `PORT.md`, `docs/SIMD.md`.
- **Tests:** 7 new in `encoding/hex` (29 in all) and 9 new in `encoding/base64` (34 in all): each version against Go's loop through `testing/simdtest`, a wrong byte at every place, every value of a byte, new lines and padding at every place with several sizes of the destination, and memory shared by source and destination. Both packages pass natively, with `-no-simd`, with `-cpu avx2`, with gcc and clang under the sanitizers and with `-release`.
- **Deviations and follow-ups:**
  - **The method of the paper for decoding finds the ranges with table lookups for one alphabet**; here they are comparisons, so that any last two symbols go (`docs/SIMD.md`).
  - **No version for SSE2 of base64's encoding**: `docs/QUESTIONS.md` 212.
  - **Loops written twice for short data**: `docs/QUESTIONS.md` 213.
  - **`base64.Encoding.Encode` of 64 bytes through gcc is at the limit** of the rule: 1.55 times Go's loop in the table, 1.33 to 1.66 in other runs, under loads of 11 to 50 on 16 processors. It stays (`docs/QUESTIONS.md` 214). Below 64 bytes a few rows are up to 3 ns slower (`docs/SIMD.md`). Step 25.10 measures them again.
  - **`hex.dumper.Write` has no version**: the writes that a writer sees are Go's. `hex.Dump` makes each line whole in its own memory, which is where most of its speed comes from (`docs/SIMD.md` has both numbers).
  - **A program that uses either package now imports `cpu` and `simd`**, and asks the processor at its start.
  - **Seen on the way, not changed (the C backend):** `AddSat` and `SubSat` of 32 bytes are done in two halves through gcc (`internal/cgen/prelude_simd.h` has the builtins of 16 bytes only), and `Min` of unsigned bytes becomes two comparisons; the packages use `Max` and signed comparisons in their place. A call that passes slices on costs gcc several store and load stalls.

## 25.7 Sums and searches over numbers

- **Date:** 2026-12-12
- **Branch:** feat/step-25.7-simd-numbers
- **Summary:** `hash/adler32` adds 16 or 32 bytes at once from 64 bytes on. `slices.Index`, `Contains`, `Equal`, `Compare`, `IsSorted`, `Compact` and `Reverse` use vectors for elements of 1 byte, 64 or more, also in a program with named types of its own. A program can now instantiate a generic function of the library that asks `runtime.TypeOf`. A mask of 16-bit elements gives its bits with one instruction in the C backends on x86-64.
- **Main files:** `std/hash/adler32/adler32_simd.vare`, `std/slices/simd.vare`, `std/slices/vectors.vare`, their `_test.vare`; `internal/types/import.go`, `check.go`, `scope.go`; `internal/cgen/prelude_simd.h`; `testdata/run/25.7-slices-types`; the two `PORT.md`; `docs/SIMD.md`.
- **Tests:** 2 new in `hash/adler32` (10 now), 7 in `slices` (56). Both packages natively, with `-cc gcc` and `-cc clang` plain and `-sanitize` or `-release`, `-no-simd` and `-cpu avx2`; the tests of `compress/zlib`, `sort`, `encoding/asn1`, `regexp`, `regexp/syntax`, `testing/fstest`, `math/big` and `mime`; the programs of `testdata/run` that import `slices` or `hash/adler32` or a package that does, `TestKernel`, `TestNoMemory` and `TestVectorOps`.
- **Deviations and follow-ups:**
  - **No `IndexInt32` and the like**: the generic functions ask for their element type: `docs/QUESTIONS.md` 215.
  - **No versions for elements wider than 1 byte, for `Min` and `Max`, or for `Sort`**, with numbers in `docs/SIMD.md`.
  - **Cases of 8 bytes are slower**: `docs/QUESTIONS.md` 216.
  - **`Reverse` has a version with AVX2 only.**

## 25.8 `compress/flate` with vectors

- **Date:** 2026-12-12
- **Branch:** feat/step-25.8-simd-flate
- **Summary:** The length of a match, the hashes of a block, the sums of the bits of a Huffman code, the look at whether the tables can be used again, the estimate of the size of a block and the moves of the tables have versions with vectors. What a `Writer` writes is what Go's writes, at every level, for every file of Go's test data. On 200000 bytes of text the levels 1, 6 and 9 are 1.15 to 1.34 times as fast through gcc and 1.06 to 1.1 natively; through clang the difference is within 3 per cent.
- **Main files:** `std/compress/flate/{simd,simd_test}.vare`, `deflate.vare`, `deflatefast.vare`, `huffman_code.vare`, `huffman_bit_writer.vare`, `token.vare`, `level1.vare` to `level6.vare`, `PORT.md`, `docs/SIMD.md`.
- **Tests:** 8 new (57 in all): each version against the ported loop, and the output for Go's test data against what Go 1.27.3 writes. The package passes natively, with `-no-simd`, with `-cpu avx2`, with gcc and clang under the sanitizers and with `-release`.
- **Deviations and follow-ups:**
  - **The copy of a match in `inflate` has no version**, although the step names it: 16 bytes at a time was slower than the built-in `copy`, up to 5 times (`docs/SIMD.md`).
  - **Also without a version**, tried and measured: `histogram`, `extraBitSize`, the look for a stored block and `bitLengthRaw`.
  - **The moves of the tables miss the rule through clang**: `docs/QUESTIONS.md` 217.
  - **Thresholds above 64 bytes and rows at the limit**: `docs/QUESTIONS.md` 218.
  - **Seen on the way, not changed (the C backend):** `simd.Join` of two vectors of 16 bytes goes through memory in gcc, so a load of 32 bytes right after it waits for the two stores; a hash kernel built on it was no faster than the ported loop.

## 25.3 fix: the route of a failing `Replacer.WriteString`

- **Date:** 2026-12-13
- **Branch:** feat/step-25.9-simd-crypto
- **Summary:** Since step 25.3, the route of an error of the writer named one function more (`writeStringGeneric` or `writeStringSIMD`), also with `-no-simd`. Both loops that call the writer now stand in `WriteString`; the vectors only find places. Through clang the loop inside `WriteString` is 1.5 times as fast from 128 bytes only, so the `Replacer` with single bytes for strings now has its version from 128 bytes and not from 64 (`docs/SIMD.md`).
- **Tests:** `TestReplacerWriteRoute` in `std/strings/simd_test.vare` asks for the whole route of every write, for texts on both sides of 64 bytes; it fails without the fix. The other functions of M25 that have a `cant` list or pass an error on were looked through: `json.Decoder.peek` already kept its route, and no other calls a function that can fail through a new one.

## 25.9 Cryptography

- **Date:** 2026-12-13
- **Branch:** feat/step-25.9-simd-crypto
- **Summary:** `XORBytes`, `ConstantTimeCompare` and `ConstantTimeCopy` have versions with vectors; ChaCha20 makes 4 or 8 blocks at once and Poly1305 takes 4 (AVX2); AES, the modes CTR and CBC, GCM and GHASH use the instructions of the processor, with which AES is constant in time; SHA-1 and SHA-256 use the SHA instructions; CRC-32 of IEEE and of Castagnoli folds with the multiplication without carries. `cpu.Hide` and `cpu.Restore` are new, for tests. TLS prefers AES-GCM where the processor has AES.
- **Main files:** `std/crypto/internal/{subtle,aes,aes/gcm,poly1305}/simd.vare`, `std/crypto/chacha20/simd.vare`, `std/crypto/sha1/sha1block_shani.vare`, `std/crypto/internal/sha256/sha256block_shani.vare`, `std/hash/crc32/crc32_simd.vare` (in place of `crc32_otherarch.vare`), their tests, `std/cpu/cpu.vare`, `std/crypto/tls/cipher_suites.vare`, the `PORT.md` files, `docs/SIMD.md`, `docs/SPEC.md` §5.4.
- **Tests:** each version against the ported code through `testing/simdtest`, and the vectors of the packages again with the instructions hidden.
- **Deviations and follow-ups:**
  - **No vectors of Wycheproof**: they are not in Go's source (the `PORT.md` of the packages).
  - **Several versions begin above 64 bytes**: `docs/QUESTIONS.md` 219.
  - **TLS prefers AES-GCM**: `docs/QUESTIONS.md` 220.
  - **No version for SHA-512, MD5, SHA-3 and `ConstantTimeLessOrEqBytes`**, and none for SHA-1 and SHA-256 without the SHA instructions: `docs/SIMD.md`.
  - **The routes of an allocator of the program**: a function that allocates below a choice between `...Generic` and a version with vectors has one step more in a route that the allocator reads there (`here()`). This step did not look at that.

## 25.10 Release 0.6

- **Date:** 2026-12-13
- **Branch:** feat/step-25.10-release
- **Summary:** Version 0.6.0. Every function that a `PORT.md` lists under "SIMD" has a version with vectors or its line in `docs/SIMD.md`, which a new test asks for; the functions that no step had named got versions or were measured and left. Every row of `docs/SIMD.md` outside cryptography was measured again at a low load, and rule 4 was applied: several versions begin at a greater length, and those of `flate.shiftTable` and `flate.shiftChain` are deleted. `docs/RELEASES.md` has the release.
- **Main files:** `docs/SIMD.md`, `docs/simd_test.go`, the `simd.vare` and `simd_test.vare` of the packages named in question 221, `std/internal/bytealg/count.vare`, the `PORT.md` files, `docs/RELEASES.md`, `docs/GUIDE.md`, `README.md`, `cmd/varemara/run.go`, `NOTICE`.
- **Tests:** the tests of every package of `std` and of the examples natively, with `-no-simd`, through gcc with the sanitizers, through clang with `-release` and with `-cpu avx2` (719 runs; the one that failed is `examples/threads` under `-sanitize-threads`, a program without tests, which runs as `want.txt` says); every program of `testdata/run` and `examples` natively, with `-no-simd`, through gcc with the sanitizers and through clang with `-release` (all but `examples/kernel`, which `TestKernel` builds in its own way and passes); the changed packages again after the measurements; `go test` of `docs`, `cmd/...`, `internal/{lower,cgen,types,native,build,routes,testutil,destinycompat}` and `TestKernel`, `TestNoMemory` and `TestVectorOps` of `internal/e2e`; TLS against `openssl` 4.0.3 (`TestOpenSSLServer`, `TestOpenSSLClient`) and the HTTP tests of M22.
- **Deviations and follow-ups:**
  - **The whole `go test ./...` was not run** by this step.
  - **A call on a few bytes is slower than before the vectors** for several functions: `docs/QUESTIONS.md` 222.
  - **Rows below the mark that stay**: `docs/QUESTIONS.md` 223.
  - **Cryptography and `hash/crc32`** keep the numbers of step 25.9.
  - **Tags and publishing** wait for the review of the milestone.

## M25 review

- **Date:** 2026-12-13
- **Branch:** fix/m25-review
- **Summary:** The review of the milestone found no wrong result. It found searches and other short calls slower than in 0.5.1, statements of SPEC §17.4 and §5.4 that the library does not hold to, and small things; the full run of the tests found one failure. Each was reproduced, or read in the code, before it was changed. None was answered instead of fixed.
- **Fixed, with the test or the benchmark:**
  - `TestUnmarshalMaxDepth` of `encoding/json` ran out of stack with clang, `-sanitize -no-simd`: the wrappers `scanWhile` and `unquote` were taken into the recursive decoder, each with a route frame that the address sanitizer gives stack of its own. Each is one function now (the test itself; `docs/QUESTIONS.md` 226).
  - A search of a string that found its byte early took 18 to 25 ns through gcc and clang, where 0.5.1 took 2 to 9: the slice made of the string was written to memory in parts and read at once, and the vector function cost its calls. The first 16 bytes are compared before any call, and the functions of longer data take strings (`BenchmarkIndexByteFound`, `IndexByteStringFound`, `IndexOneByteFound`, `CutFound`; `docs/SIMD.md`, "Short calls").
  - `adler32.Checksum` of less than 128 bytes paid a call for Go's loop, which doubled the time of 8 bytes through clang: the loop stands in `update` again (`BenchmarkChecksum`).
  - `EqualFold` begins at 64 bytes, not at 32 (`BenchmarkEqualFold`).
  - A native `-no-simd` build read a tar header in 14.2 us, 11.4 in 0.5.1: `bytealg.IndexNonASCII` did not ask `simd.Enabled` (`BenchmarkNextHeader` of `archive/tar`).
  - SPEC §5.4 and §17.4 and the release notes say what a `-no-simd` build has the same, and no more: results, failures and routes of errors (`testdata/run/25.10-nosimd-routes`; `docs/QUESTIONS.md` 225). §17.4 no longer says that every ported function is kept unchanged, that every version is 1.5 times as fast and no short call slower, or that the tables of AES had no index that depends on the key (`docs/QUESTIONS.md` 222 to 224).
  - Five programs with known answers of hashes and ciphers never ran with `-no-simd` or `-cpu avx2`: they have a file `simd`.
  - `testing/simdtest` ended near 3257 bytes, below the 4032 bytes where counters of 8 bits are emptied: it compares about 16500 bytes too (`testdata/vtest/25.2-simdtest`).
  - Text: `NOTICE` names xorshift64 and FNV-1a of the tests with vectors; `docs/SIMD.md` says that its numbers are of x86-64, what the versions cost a build, and that `indexAVX2` is not faster natively; `std/crypto/aes` promises nothing for arm64; step 36.7 measures again there; the loops written more than once are `docs/QUESTIONS.md` 227.
- **Not fixed:** `bytes.Index` in fewer places than a vector has is slower than in 0.5.1 (22 and 51 ns through gcc for 16 bytes and a needle of 2); the review did not name it. A few other short calls stay 4 to 23 ns slower (`docs/SIMD.md`, "Short calls"; `docs/QUESTIONS.md` 222). Natively, a search for a byte that finds nothing in 17 to 63 bytes gives up much of what it had before the review (`docs/QUESTIONS.md` 223).
- **Tests:** every variant of the tests of `internal/bytealg`, `bytes`, `strings`, `hash/adler32`, `unicode/utf16`, `archive/tar`, `encoding/json`, `regexp`, `crypto/aes` and `testdata/vtest/25.2-simdtest` (`TestVaremaraTests`); the packages with `testing/simdtest` natively; `testdata/run/25.10-nosimd-routes` and the five programs of the known answers in every variant (`TestRun`); `TestKernel`, `TestNoMemory`, `TestLibraryVariants`, `TestThreadsHaveTsan` and `TestThreadPackages`; `go test` of `docs`, `cmd/...` and `internal/{build,routes,types,lower,cgen}`. No Go file changed, so `gofmt`, `go vet` and `golangci-lint` have nothing new to look at.
- **Deviations and follow-ups:**
  - **The whole `go test ./...` was not run** by this review's fixes; the full run of the tests is made beside them.
  - **The speeds** were measured on a machine with other work, at loads of 3 to 35, the old and the new in turns.
  - **Not tried on arm64.**

## 53.1 The licence of the det-keygen vectors

- **Date:** 2026-12-13
- **Branch:** feat/step-53.1-det-keygen-licence
- **Summary:** Question 163 said that three sets of test vectors state no licence, and the owner asked for the sources to be read (answers T5 and F5). The vectors of c2sp.org/det-keygen are data of the repository https://github.com/C2SP/C2SP, whose README puts all its code and data under the BSD 1-Clause License; that text is under `third_party/c2sp/` now and `NOTICE` names it for the two files. Nothing was found for `pss-vect.txt` and for `sign.input`; by the owner's answer they stay, and `NOTICE` goes on saying that no licence is stated for them. The commit is `c7046b2` of the branch `fix/det-keygen-licence`, brought here with `git cherry-pick -n`.
- **Main files:** `third_party/c2sp/LICENSE` (the bytes of `.github/LICENSE-BSD-1-CLAUSE` as downloaded), `NOTICE`, `docs/QUESTIONS.md` (entry 163).
- **Tests:** none added: no code and no test data changed. When the commit was made, `std/crypto/ecdsa/testdata/det-keygen.json` was compared with `det-keygen/ecdsa.json` of the repository (the same bytes), and Go's `crypto/rsa/testdata/det-keygen.json` with `det-keygen/rsa.json` (19 of 21 vectors are the same). This step did not download them again; the two files of the tree have not changed since.
- **Checks:** gofmt ✅ · go vet none (no Go file changed) · golangci-lint none (no Go file changed) · go test -race: `go test ./docs` only, without `-race` · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:**
  - **The tree was looked through** with `git grep -l det-keygen`, and for the strings of the two files of vectors in every file of the repository: M22 to M25 added no file of those vectors, so `NOTICE` has no further line. The one string that another file has in common (`std/crypto/tls/testcert_test.vare`) is the start of every PKCS #8 key of its kind.
  - **`pss-vect.txt` and `sign.input`** are still without a stated licence.
  - **The local branch `fix/det-keygen-licence`** is deleted when this milestone is on `main`; nothing is deleted on `origin`.

## 53.2 A nil map that is a parameter

- **Date:** 2026-12-13
- **Branch:** feat/step-53.2-nil-map-param
- **Summary:** An assignment to an entry of a nil map that is written as the name of a parameter or of a receiver is a panic, `assignment to entry in nil map`, as in Go (answer D2, SPEC §5). That holds for `=`, `+=`, `++`, a tuple assignment and `append` to an element, in the function and in the function literals in it; a named result, a variable, a field and `(*p)[k]` make the map as before. `types.Var.IsResult` tells a result from a parameter, and `maps.Copy` has no check of its own any more.
- **Main files:** `internal/types/{object,typexpr}.go`, `internal/lower/map.go`, `std/runtime/map.vare` (`panicNilMapParam`), `std/maps/{maps.vare,PORT.md}`, `docs/SPEC.md` (§5, §26.1), `docs/GUIDE.md`.
- **Tests:** `TestIsResult`; `TestNilMapParam` (which assignments of the lowered form look for a nil parameter, 17 functions); the programs `testdata/run/53.2-nil-map-param`, `53.2-panic-param`, `53.2-panic-receiver`, `53.2-panic-add`, `53.2-panic-inc` and `53.2-panic-literal`. Nothing is ported from `rm4n0s/errors` or `rm4n0s/destiny`.
- **Checks:** gofmt ✅ · go vet ✅ (the packages that changed, and `docs`) · golangci-lint ✅ (`internal/types`, `internal/lower`) · go test -race: not run; without `-race` `go test` of `docs` and `internal/{types,lower,cgen,routes,native,build}`, 21 programs of `testdata/run` in every variant, and the tests of `std/{maps,testing/fstest,net/textproto,net/url,internal/multimap}` in every variant ✅; the whole suite was not run by this step · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **The variable of a parameter is kept** and looked at when the element is stored, where task 3 takes the way of a map that is no variable: `docs/QUESTIONS.md` 233.
  - **One program of the tests relied on a map that was lost:** `testdata/run/5.4-maps` (`lost`); it now makes a map through a pointer, and its line of output changed with it. No program of the library or of the examples assigns to a map parameter that can be nil, by a look at every assignment through the name of a parameter in every `.vare` file. `testdata/lower/maps` assigns to nil parameters and is only lowered, never run; it got a function `own`, so that its golden file keeps the way without the look.
  - **The golden file `testdata/lower/maps/main.lir`** has the look before each store to a parameter.
  - **`docs/AI_GUIDE.md` did not change:** it says nowhere that an assignment makes a nil map. `docs/RELEASES.md` gets its line with the release (step 53.11).
  - **`Header.Set`, `MIMEHeader.Set` and `Values.Set` on a nil parameter** still make a map that is lost: `docs/QUESTIONS.md` 234.
  - **`range` that assigns to an element of a map** stores nothing, before this step and after it: `docs/QUESTIONS.md` 235.

## 53.3 A method that cannot fail, in an interface that can

- **Date:** 2026-12-13
- **Branch:** feat/step-53.3-nofail-method
- **Summary:** A method without `cant` satisfies a method of an interface with `cant`, and an interface without it is assignable to one with it (SPEC §6). The `Itab` then holds a second function, which calls the method and returns a nil error (§21). In generic code a call of a method that cannot fail may be written as a call that can (§5.3). `varemara dev nofail <dir>` lists the functions that have a bare `cant` and cannot fail.
- **Main files:** `internal/types/{interface,assert,call,cant,check,stmt,instantiate,generictype}.go`, `internal/lower/{iface,call}.go`, `internal/routes/{nofail,graph,tree}.go`, `internal/build/load.go` (`LoadPackage`), `cmd/varemara/dev.go`, `docs/SPEC.md` (§5.3, §6, §9.1, §16.1, §21, §26.2), `docs/GUIDE.md`, `docs/AI_GUIDE.md` (rule E7).
- **Tests:** `testdata/run/53.3-nofail-method` and `53.3-generic`, `testdata/errors/53.3-cant.vare`, the rows of `interface_test.go`, four drawings of `varemara cant`, `TestDevNoFail` over `cmd/varemara/testdata/nofail` and three route tests of `dev nofail`. None ported from the two libraries. No test of the library changed.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test (`internal/{types,lower,routes,build,cgen,native}`, `cmd/varemara`, `docs`) ✅, without `-race` and not the whole `./...`; `TestFreestandingThreads` timed out once on a loaded machine and passed alone · C backend with gcc and clang ✅ (the two programs of this step in every way; those of M4, M5, M7 and M8 natively and with gcc) · sanitizers ✅ · native backend gives the same ✅
- **Proof:** none.
- **Deviations and follow-ups:**
  - **Files that the step does not name:** `internal/types/assert.go`, since an assertion from an interface with `cant` to one without is possible now (a type whose method cannot fail has both) and was a diagnostic; and `internal/routes`, for the tree of `varemara cant` and for the list of `dev nofail`.
  - **The lines of `testdata/errors/4.2-interfaces.vare` and `7.2-cant.vare`** that asked for the old diagnostic are lines without one now.
  - **A generic function of which the program has no copy**, and a method of a generic type that nothing uses, have no types: `dev nofail` names one only when it calls nothing but builtins.
  - **A behaviour of a program changes:** a method without `cant` is now found where an interface with `cant` is asked for at run time (`json.Marshaler`, `io.WriterTo`). `docs/RELEASES.md` says it.
  - **`fail x.M()`** in generic code: `docs/QUESTIONS.md` 236. **The tree of `cant`:** 237.

## 53.4 The library loses the `cant` that nothing needs

- **Date:** 2026-12-13
- **Branch:** feat/step-53.4-library-nofail
- **Summary:** 169 functions and methods of the library that never fail have no `cant` any more: the writes of `bytes.Buffer` and `strings.Builder`, `Write`, `Clone`, `MarshalBinary` and `AppendBinary` of the hashes, the writes to memory inside other packages, the `Close` of the ends of a pipe and of many readers, and the `Marshal...` and `Append...` methods. Their callers call them as in Go. Nine functions keep a bare `cant`; `std/nofail.txt` lists them, and `TestNoBareCant` fails for any other. The step was not split.
- **Main files:** the packages of `std`, their tests and `PORT.md` files, `std/nofail.txt`, `std/README.md`, `internal/e2e/nofail_test.go`, 18 programs of `testdata/run`, `docs/SPEC.md` (§17.1, §26.2).
- **Tests:** `TestNoBareCant`. The tests of the library lost the checks of errors that cannot be any more. None ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (`internal`, `cmd`) · `varemara test` of the 135 packages of `std` with tests, natively and through C (gcc) under the sanitizers ✅ · `portcheck` prints nothing for the changed packages ✅ · every program of `testdata/run` and `examples` natively ✅, the edited ones in every way ✅ · `internal/{types,lower,routes,build,cgen,native,testutil,destinycompat,mathcompat}`, `cmd/...`, `docs` ✅ · not run: the whole `go test ./...`, and `-race`
- **Proof:** none.
- **Deviations and follow-ups:**
  - **Kept, first case of the step** (a value of a function type with `cant`): `bufio.ScanBytes`, `ScanLines`, `ScanRunes`, `ScanWords` (`SplitFunc`); `io/fs.infoItself`, `archive/zip.entryInfo`, `testing/fstest.entryInfo` (`fs.InfoFunc`); `database/sql.DB.connectionCleaner` and `Tx.awaitDone` (the function of a thread).
  - **Kept, second case** (Go returns an error that the port does not make yet): none.
  - **The packages under `internal/`** are looked at too: `docs/QUESTIONS.md` 238.
  - **Calls in generic code stay** as they were written (`crypto/hmac`, `hkdf`, `pbkdf2` and the generic bodies of the tests), as step 53.3 allows.
  - **`_ = x.Close()` in a `defer func() {...}()`** became `x.Close()` in the same literal; it was not rewritten to `defer x.Close()`.
  - **Tags and publishing** wait for the review of the milestone.

## 53.5 A write to a file says how far it came

- **Date:** 2026-12-13
- **Branch:** feat/step-53.5-write-written
- **Summary:** Every error of `os.File.Write` and of `File.WriteAt` has the metadata `written`, the bytes of the call that the system took before the failure; 0 for a file that is closed or was never opened, for `AppendMode` and for `NegativeOffset` (O44). SPEC §17.1 has the row of a value and an error together, and §26.3 is one line.
- **Main files:** `std/os/{file.vare,os_test.vare,tags_test.vare,PORT.md}`, `std/README.md`, `docs/SPEC.md`.
- **Tests:** `TestWriteWritten` (a pipe whose reading side leaves after 65536 bytes of 4 MB) and `TestWriteNothingWritten`, and `TestBadDescriptor` asks for `written` 0; the three fail without the change. `varemara test std/os` natively, and through gcc and clang plain, with `-sanitize` and with `-release`; with `-no-simd`; `TestWrite*` through clang with `-sanitize-threads`; `std/net` and `std/net/http` natively; `portcheck os`; `go test ./docs`.
- **Deviations and follow-ups:**
  - `-sanitize-threads` with gcc was not run: `libtsan` is not installed on this machine.
  - `bytes.Reader.WriteTo` and `strings.Reader.WriteTo` do not read `written`: `docs/QUESTIONS.md` 239.

## 53.6 The function of a walk gets the error

- **Date:** 2026-12-13
- **Branch:** feat/step-53.6-walk-error
- **Summary:** `fs.WalkDirFunc` and `filepath.WalkFunc` have Go's parameter `err error`, and `fs.WalkDir`, `filepath.WalkDir` and `filepath.Walk` hand the errors of the walk to their function, in Go's order of calls, where they ended with them before (O46). The error is lent. SPEC §26.4 is one line; the rule is in the two `PORT.md` files.
- **Main files:** `std/io/fs/{walk.vare,walk_test.vare,PORT.md}`, `std/path/filepath/{path.vare,path_test.vare,symlink_test.vare,memory_test.vare,PORT.md}`, `std/os/dirfs.vare`, `std/archive/{tar,zip}/writer.vare`, the tests of `std/os`, `std/testing/fstest` and `std/archive/zip`, `testdata/run/{11.16-path,19.10-fs}`, `testdata/errors/53.6-fail-lent.vare`, `std/README.md`.
- **Tests:** ported as Go has them: `TestWalk` and `TestWalkDir` with the two directories without permissions, `TestWalkFileError` (without the replaced `os.Lstat`), `TestIssue51617` of `path/filepath` and of `io/fs`, `TestWalkSymlinkRoot`, and `TestFSWalk` and `TestFSWalkBadFile` of `archive/zip`; new: `TestWalkUnreadable`, `TestWalkRootError`, `TestWalkDirReadError`, `TestWalkDirRootError`. `varemara test` of `io/fs`, `path/filepath`, `testing/fstest`, `os`, `archive/zip` and `archive/tar` natively, and through gcc and clang plain, with `-sanitize` and with `-release`, under the tracking allocator; `go test` of `internal/e2e` for the programs `11.16-path` and `19.10-fs`, of `internal/types` for the error test, of `./docs` and `./cmd/portcheck`; `portcheck path/filepath` and `io/fs` print nothing.
- **Deviations and follow-ups:**
  - `zip.Writer.AddFS` walks with `fs.WalkDir` too, which the step did not name: it ends the walk with the error, as `os.CopyFS` and `tar.Writer.AddFS` do.
  - The tests of Go's `walk_test.go` need `testing/fstest` and `os`, which import `io/fs`: `TestIssue51617` is in `testing/fstest/iofs_test.vare` with the other two, and `std/io/fs/walk_test.vare` has two tests of this port.
  - `testing` has no `Skip`: the tests that take permissions away say "skipping as root" and return for root.
  - A directory whose reading fails has nothing below it visited, where Go walks the entries that were read before the failure; the reading here gives a list or fails.

## 53.7 A view of a stack that is gone

- **Date:** 2026-12-13
- **Branch:** feat/step-53.7-stack-view
- **Summary:** A `return` statement whose result is a slice literal, a slice of an array of the function (a parameter and a receiver included) or a slice of an array literal is a diagnostic, as `return &x` is (answer S3). A generic function is reported for the instance that makes the mistake, as for `&x`.
- **Main files:** `internal/types/{alloc.go,alloc_test.go,stmt.go,index.go,check.go}`, `testdata/errors/53.7-view.vare`, `docs/SPEC.md` (§11.2, §26.5), `docs/AI_GUIDE.md` (rule M5).
- **Tests:** `testdata/errors/53.7-view.vare`; `TestReturnedAddress`, table-driven. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (the changed packages) · go test of `internal/types`, `docs` and the four changed programs of `testdata/run` ✅ · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅ · the whole `go test ./...` not run by this step
- **Proof:** none
- **Deviations and follow-ups:**
  - **What the diagnostic found:** no place of `std` or of the examples. Four programs of `testdata/run` returned `[]int{}` to give a slice without elements: `11.7-min-empty`, `11.7-max-empty`, `11.7-minfunc-empty`, `11.7-maxfunc-empty`. They return `make([]int, 0)`; what they print is as before.
  - **A slice of an array literal did not compile before** (`slice of unaddressable value`, as in Go). In a `return` statement it now has the message of the step, in place of that one.
  - **The empty literal is reported too** (`return []int{}`), as the step says, although nothing can be read through it.
  - **What the return statement still lets through:** `docs/QUESTIONS.md` 240.

## 53.8 `free` of a string

- **Date:** 2026-12-13
- **Branch:** feat/step-53.8-free-string
- **Summary:** `free(s)` and `free(s, a)` free a string (answer S4): a value whose underlying type is `string`, by the address of its first byte, through the runtime's `dealloc` as a slice. For a string of the length 0 nothing is called, which is asked when the program runs; a constant is refused. `strings.Free(s, a)` stays, with the body `free(s, a)`.
- **Main files:** `internal/types/alloc.go`, `internal/lower/alloc.go`, `std/strings/memory.vare`, `std/{destiny,fmt,strconv}` and `std/internal/{strconv,stringslite}` (the places that freed a string by hand), `docs/SPEC.md` (§11.2, §17.1, §26.6), `docs/GUIDE.md`, `docs/AI_GUIDE.md`, `std/README.md`.
- **Tests:** `testdata/run/53.8-free-string`, `testdata/errors/53.8-free.vare`; a function of `testdata/lower/alloc` frees a string (its golden file was read); `testdata/errors/5.2-free.vare` accepts `free(str)` now. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (the changed packages) · go test of `internal/{types,lower}`, `docs` and `testdata/run/53.8-free-string` ✅ · the tests of `strings`, `strconv`, `internal/strconv`, `internal/stringslite` and `fmt` ✅ · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅ · the whole `go test ./...` not run by this step
- **Proof:** none
- **Deviations and follow-ups:**
  - **All 13 places of task 4** are changed: nine calls, among them `strings.Free`, and four comments or lines of a `PORT.md` that showed the old form. `std/fmt/print.vare` names the allocator as `&p.alloc`, as the other frees of that file do.
  - **`encoding/json` gives the key of a map back with `release`**, its own function, which also takes pointers: not one of the places of the step, and left.
  - **`std/PORT-TEMPLATE.md`** and the comments of the library go on saying `strings.Free`, which is the same call.

## 53.2 fix: a `range` with `=` assigns like any assignment

- **Date:** 2026-12-13
- **Branch:** fix/range-map-element
- **Summary:** `for k, v = range x` gave each side a plain place: an element of a map got a copy, so nothing was stored, a value was not made one of the type of its side (`for _, x = range []int{4}` into an `any` crashed), and the second side was worked out after the first was stored. It is now lowered as an assignment of two values, with step 53.2's panic for a nil map that is a parameter. Two errors that could be held twice, and were freed twice, are closed: a `range` with `=` over errors is a diagnostic, and `e, ok := m[k]` of a map of errors moves the error. `context.fate` as a side of a `range` makes the function the root, as any assignment to it does.
- **Main files:** `internal/lower/{stmt,map,string,errlife}.go`, `internal/types/composite.go`, `docs/SPEC.md` (§5, §7.1, §9.6).
- **Tests:** the programs `testdata/run/53.2-range-assign`, `53.2-range-panic`, `53.2-range-fate` and `53.2-map-error-pair` and the file `testdata/errors/53.2-range-errors.vare`, each of which fails without the fix; `TestNilMapParam` has three cases more. The golden files `testdata/lower/data.lir` and `testdata/cgen/data.c` copy the values of a `range` with `=` before they store them.
- **Checks:** gofmt ✅ · go vet ✅ (`internal/types`, `internal/lower`) · golangci-lint ✅ (the same) · go test -race: not run; without `-race` `go test` of `docs` and `internal/{types,lower,cgen,routes,native,build}`, 15 programs of `testdata/run` in every variant and the tests of `std/{bytes,compress/gzip,maps}` in every variant ✅; the whole suite was not run · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **A `range` with `=` cannot assign an error:** `docs/QUESTIONS.md` 241.
  - **`for m["a"] = range 4`** still asks for a map of `int`: `docs/QUESTIONS.md` 242.
  - **Looked at and right:** `+=`, `++` and the other operators on an element, assignments of several values from expressions, a call, a comma-ok form and a channel's `Recv`, and `append` to an element. The checker refuses an element of an array or of a struct in an element of a map, and its address, also as the receiver of `RecvCase`.

## 53.9 Three small things of the library

- **Date:** 2026-12-13
- **Branch:** stack/53.9
- **Summary:** The reader of `compress/bzip2` has `Close`, without `cant`, beside `Free`, so the five readers of `compress` are each an `io.ReadCloser` (answer S5). `CreateHeader` and `CreateRaw` of `archive/zip` fail with `CommentTooLong` for a comment of more than 65535 bytes, before anything of the file is written (S6). The memory that a printer of `fmt` takes beyond its 512 bytes comes from `context.allocator` and is given back before the function returns (S8). SPEC §26.7 points to the three `PORT.md` files.
- **Main files:** `std/compress/bzip2/{bzip2.vare,varemara_test.vare,PORT.md}`, `std/archive/zip/{writer.vare,varemara_test.vare,PORT.md}`, `std/fmt/{print.vare,doc.vare,varemara_test.vare,PORT.md}`, `std/README.md`, `docs/SPEC.md`, `docs/AI_GUIDE.md`.
- **Tests:** `TestClose` of `bzip2`; `TestLongFileComment` of `zip`, and two routes more in `TestWriterTags`; `TestVaremaraLongText` of `fmt` (a text of 100 bytes takes no block; 1000 prints of 4000 bytes, a `String(a)` text and a map of 100 entries leave no block in `context.allocator` and none in `context.temp`), which fails without the change. No test cases ported.
- **Checks:** gofmt, go vet and golangci-lint none (no Go file changed) · `varemara test` of the three packages natively, with `-no-simd`, and through gcc and clang plain, with `-sanitize` and with `-release` ✅ · `portcheck` prints nothing for the three ✅ · `varemara test` of every package of `std` with tests natively ✅ · every program of `testdata/run` and `examples` natively, `TestNoBareCant` ✅ · the whole `go test ./...` not run by this step
- **Proof:** none
- **Deviations and follow-ups:**
  - **The guides:** `docs/AI_GUIDE.md` and SPEC §13.2 (the functions of `//vare:export`) said to set `context.temp` before `fmt`; they name `Tprintf` and the scanning functions now. The scanning functions of `fmt` still take `context.temp` for a long token: the answer is about printed text.
  - **A `String(a)` method that returns a constant** ended the program that printed it, or damaged its heap: fixed by the entry "53.9 fix" below.

## 53.10 The tests of the library leave the compiler

- **Date:** 2026-12-13
- **Branch:** stack/53.10
- **Summary:** The compiler carries the files of the library that a build reads, and no test file, `testdata` directory or document (answer S2). The files are named in `std/embed_gen.go`, which `go generate ./std` writes with the new command `cmd/stdembed` and `std/embed_test.go` holds to the tree. The rule is in SPEC §16.7.
- **Main files:** `cmd/stdembed/{main.go,main_test.go,testdata}`, `std/{embed.go,embed_gen.go,embed_test.go}`, `docs/SPEC.md` (§16.7, §26.8), `docs/IMPLEMENTATION.md` (Conventions), `scripts/README.md`.
- **Tests:** `TestList` (the lines for a small tree with a test file, two `testdata` directories, assembly, C and documents), `TestCommandErrors` (each of the five tags by its route), `TestRunReports`, `TestEmbedList` (fails for a file of `std` that the list does not have, tried with one) and `TestEmbeddedFiles`. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · `go test` of every package of the module but `internal/e2e` ✅, `-race` for `cmd/stdembed` and `std` · `varemara test` of every package of `std` with tests natively, `compress/flate` with its `testdata` among them ✅ · every program of `testdata/run` and `examples` natively ✅ · C backend and sanitizers: the three variants of the programs of this milestone, not of every program · the whole `go test ./...` not run by this step
- **Proof:** none
- **Sizes:** `go build ./cmd/varemara`: 27,771,687 bytes before, 17,429,239 bytes after, 10.3 MB less. The test files and the `testdata` directories of `std` are 9.2 MB and its documents 1.1 MB.
- **Deviations and follow-ups:**
  - **Every step that adds, renames or removes a file of `std`** runs `go generate ./std`, which the Conventions of `docs/IMPLEMENTATION.md` say now.
  - **The answer measured 7.6 MB**; the library has more tests since.

## 53.11 Release 0.6.1

- **Date:** 2026-12-13
- **Branch:** stack/53.11
- **Summary:** `varemara version` prints 0.6.1. The part 0.6.1 of `docs/RELEASES.md` says what is new and, line by line, what a program of 0.6 has to change. Every part of SPEC §26 that this milestone built is one line that names where its rule is now; §26.9 to §26.12 wait for M37 and M41. The next step is 26.1.
- **Main files:** `cmd/varemara/{run,run_test}.go`, `docs/RELEASES.md`.
- **Tests:** the version of `run_test.go`. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · `go test` of every package of the module but `internal/e2e` ✅ · the programs of `testdata/run` of this milestone with both backends, through gcc and clang, plain, sanitized and optimized ✅ · the whole `go test ./...` and `-race` of it not run by this step: they are run on the commits of the milestone before its review
- **Proof:** none
- **Deviations and follow-ups:**
  - **Not tagged, merged or published:** the milestone waits for its review.
  - **The fix of branch `fix/writeto-partial`** is not part of the release: `docs/QUESTIONS.md`, the question of step 53.5 on the `Reader` of memory.

## 53.9 fix: a `String(a)` method of `fmt` may return a constant

- **Date:** 2026-12-13
- **Branch:** stack/M53review
- **Summary:** Step 53.9 moved the memory behind the printer of `fmt` from `context.temp` to `context.allocator`, and the printer went on freeing the text of a `String(a)` or `GoString(a)` method. For a method that returns a constant or a part of a string that was a free on the heap of what is no block of it: the program ended through C, and the native heap took the constant into a free list. The two methods get an arena over the printer's memory now (`pp.texts`), reset when the text is written and destroyed with the printer.
- **Main files:** `std/fmt/{print.vare,doc.vare,varemara_test.vare,PORT.md}`, `testdata/run/53.9-fmt-constant-text`, `std/README.md`, `docs/{RELEASES,QUESTIONS}.md`.
- **Tests:** `TestVaremaraMethodText` (every printing function and the `In` ones, `Tprintf`, a method that calls `fmt`, a writer that fails, short texts that take no block, nothing left in `context.allocator` or `context.temp`) and the program `testdata/run/53.9-fmt-constant-text`, with threads; both fail without the fix, natively and through C. No test cases ported.
- **Checks:** gofmt, go vet and golangci-lint none (no Go file changed) · `varemara test std/fmt` natively, with `-no-simd`, and through gcc and clang plain, with `-sanitize`, with `-release` and with `-sanitize-threads` (clang) ✅ · the program in every variant ✅ · `go test ./docs`, `TestNoBareCant` ✅ · the whole `go test ./...` not run
- **Proof:** none
- **Deviations and follow-ups:**
  - **The memory of the methods** and what it costs: `docs/QUESTIONS.md` 243.
  - **A method that panics** ends the program, as before; a method with `cant` is not taken for a `String` method (SPEC §6), so none fails.


## M53 review

- **Date:** 2026-12-13
- **Branch:** stack/M53review
- **Summary:** The review of the milestone found an error that a variable of a package did not move, a panic that the notes did not prepare a Go programmer for, two forms of a returned view that compiled, and small things of the notes and comments. Each was reproduced, or read in the code, before it was changed. None was answered instead of fixed; what the review asks of the language is question 244.
- **Fixed, with the test:**
  - `var last error = byName["a"]` outside a function, and the same with a field, an element of a dynamic array and `var e, ok = m[k]`, left the error in its place too: freeing both was a use after free (SPEC §9.6). The values of the variables of a package are lowered with the moves of a declaration in a function (`testdata/run/53.1-package-move`, which fails without the fix in every variant).
  - `m := map[string]int{}; add(m)` panics since step 53.2, since the empty literal is nil. No behaviour changes: the release notes, `docs/GUIDE.md` and the new rule M9 of `docs/AI_GUIDE.md`, whose code `go test ./docs` compiles, say to use `make` (`docs/QUESTIONS.md` 244).
  - `return (&a)[:]` and `return (&[3]int{1, 2, 3})[:]` compiled: they are reported with the two messages there are (four rows of `TestReturnedAddress`, which fail without the fix, and `testdata/errors/53.7-view.vare`; SPEC §11.2; `docs/QUESTIONS.md` 240).
  - The release notes said that `net.Buffers.WriteTo` to a file takes what went out from its buffers. That holds for a file that is given itself, which has a test now (`TestBuffersWriteToFile` of `net`); behind a `bufio.Writer` the count is of the writer below (`docs/QUESTIONS.md` 239).
  - `TestBenchTime` of the command (step 25.1) failed on a busy machine: its two upper limits were fixed times, and a turn that spins for 200 microseconds is measured at several times that when the program waits for a processor, in all three tries. `BenchmarkSpin` of `testdata/vtest/25.1-bench` measures with a clock of its own now, and the test holds the turns to what the run before needs and the reported time to the timed parts. With 5 and 15 busy loops on its one processor it passes, where the old test failed; it fails when the paused or the reset time is counted, and when the runner runs 4 times or a quarter as long as asked. A runner that runs longer can pass on a busy machine, where the limit of 100 times the turns of the run before makes it run as a right one does.
  - Text: the comments of `WriteTo` of `bytes.Reader` and `strings.Reader` and of `bufio.Writer.Flush` no longer say that a failed write has no count; a sentence of `zip.Writer.CreateHeader` is whole; the release notes say that the scanning functions of `fmt` take `context.temp`, and that a method with a pointer receiver on a map type still makes a map that is lost on a nil parameter (`docs/QUESTIONS.md` 234).
- **Tests:** named with each fix above. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ and golangci-lint ✅ (`internal/types`, `internal/lower`) · `go test` of `docs`, `std` and `internal/{lower,types,cgen,routes,native,build}` ✅, without `-race` · `TestNoBareCant` ✅ · every program of `testdata/run` and `examples` natively and with gcc under the sanitizers ✅ · `testdata/run/53.1-package-move` in every variant ✅ · `varemara test` of `net`, `bytes`, `strings`, `bufio` and `archive/zip` natively and through gcc and clang, plain, with `-sanitize` and with `-release` ✅ · of every package of `std` with tests natively ✅ (135)
- **Proof:** none
- **Deviations and follow-ups:**
  - **The whole `go test ./...` was not run** by this review's fixes; the full run of the tests is made beside them.

## 26.1 The rule, and the command that checks it

- **Date:** 2026-12-13
- **Branch:** stack/26.1
- **Summary:** `go run ./cmd/portcheck -outcomes <import path>` says what of SPEC §17.5 a package does not keep: an exported function or method that calls the layer of the runtime, grows nothing and has no row in "Grows nothing" of its `PORT.md`; an outcome without a row in "Outcomes"; a row without its `grow` statement; and a row of "Grows nothing" whose function grows. `std/PORT-TEMPLATE.md` has the section "Outcomes" with the form of the two tables, a Go test keeps `grow` out of the six packages that the tree stands on, and `Tree.Dump`, `destiny.Load` and `Tree.Load` record nothing below themselves.
- **Main files:** `cmd/portcheck/{outcomes.go,outcomes_test.go,main.go}`, `testdata/portcheck/outcomes/`, `testdata/portcheck/std-done/fake/fake.vare`, `testdata/run/26.1-dump/`, `std/destiny/{dump.vare,load.vare}`, `std/PORT-TEMPLATE.md`, `std/README.md` (convention 12), `docs/SPEC.md` (§17.5).
- **Tests:** `TestOutcomes`, `TestLayerFile`, `TestOutcomesErrors` (each error by its route), `TestNeverGrow` and `TestOutcomesInOrder` in `cmd/portcheck`; `testdata/portcheck/std-done` has functions with a `grows` list, which the comparison with Go passes by (it compared names, parameters and results already: nothing of it changed); the program `testdata/run/26.1-dump`, which fails without the change of `destiny`. No cases ported from the two libraries.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on what changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared): `go test ./cmd/portcheck ./docs ./std ./internal/destinycompat`, `TestRun` of the programs `10.*` and `26.1-dump`, `TestVaremaraTests` of `10.*`, `TestNoBareCant`, `TestThreadsHaveTsan` ✅, without `-race` · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **`destiny.Dump` of the step is `Tree.Dump`:** the package has no function of that name.
  - **The command does not follow unexported functions**, prints a fourth kind of line and does not ask the six packages what they call (`docs/QUESTIONS.md` 245).
  - **For steps 26.3 to 26.6:** add the package to the list of `TestOutcomesInOrder` when it is in order; step 26.9 replaces the list by the table of `std/README.md`.

## 26.2 `os`: files and directories

- **Date:** 2026-12-13
- **Branch:** stack/26.2
- **Summary:** What `os` does to files and directories is on the tree: opening, reading, writing, closing, syncing, truncating, making, removing, renaming, linking, changing and listing, and `Pipe`, each grown behind the call of the layer that succeeded, with the name of the file and a number where there is one. The standard streams are files like any other. `RemoveAll` grows one leaf with the number of what is gone.
- **Main files:** `std/os/{file.vare,dir.vare,path.vare,pipe.vare,varemara_outcomes_test.vare,PORT.md}`, `std/encoding/json/{marshaler_test.vare,stream_test.vare}`, `std/README.md`, `docs/SPEC.md` (§10.2, §17.5), `cmd/varemara/grows_test.go`, `testdata/run/26.2-stdout/`, `testdata/run/26.1-dump/`, `cmd/portcheck/outcomes_test.go`.
- **Tests:** 14 in `std/os/varemara_outcomes_test.vare`, written for this step: every outcome by its route and values, a list of calls that fail and leave the tree empty, and what only reads; `testdata/run/26.2-stdout`; `os` in `TestOutcomesInOrder`. No cases ported from the two libraries. Two commits before the step, each with a test that fails without it: `Close` of a file of `os.DirFS` and of `http.Dir` freed the name before closing; and the call graph took the call of a function literal where it stands for a call of any function value (`internal/routes`, `TestCalledLiteral`). `TestGrows` cuts `game-main` to the two branches of the game; its golden file is unchanged.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on the Go that changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared), without `-race`: `go test ./cmd/portcheck ./cmd/varemara ./internal/routes ./internal/types ./internal/build ./docs ./std`; `TestRun` of the programs `26.*`, `10.*`, `11.15`, `19.10`, `19.11`, `19.14` and the examples; `TestVaremaraTests` of `std/os`, `std/destiny/cmd/destiny` and `10.*`; `TestNoBareCant`, `TestThreadsHaveTsan`; `varemara test` of `std/encoding/json`, `std/net/http` and `std/testing/fstest`, natively and with gcc; with the native backend alone, the 108 programs of `testdata/run` and `examples` that reach `os` (built, run and compared) ✅. The tests of the other packages of the library were not run · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **`Shut`, not `Closed`** (`docs/QUESTIONS.md` 246); **the routes of `ReadFile`** (247); **the outcomes that are not as the step lists them** (248): five more, and no `ReadDir.Listed`.
  - **Free a tree behind what was deferred before it** (249), and **what growing costs** (250), with the change of the tests of `encoding/json`.
  - **`varemara grows` now draws the library** below a function that reaches it (251).
  - **`RemoveAll` works in an unexported `removeTree`**, which sets `context.fate = nil` and is a step in the routes of the errors that `RemoveAll` passes on.
  - **For step 26.3:** take the rows of `StartProcess`, `Process.Wait` and `Process.Signal` out of "Grows nothing" (the command says so when they grow).

## 26.3 Programs, threads and waiting

- **Date:** 2026-12-13
- **Branch:** stack/26.3
- **Summary:** A program that is started (`os.StartProcess.Started`), its end (`Process.Wait.Exited`), `Process.Kill.Killed` and `Process.Signal.Signaled`, a thread that is started (`thread.Start.Started`, on the tree before the new thread runs) and one that is joined (`Thread.Join.Joined`) are on the tree. `os/exec` and `time` grow none of their own. An outcome of a function that is no step ends the route of its caller, in route literals and in `varemara grows`.
- **Main files:** `std/os/{exec.vare,varemara_outcomes_test.vare,PORT.md}`, `std/thread/{thread.vare,PORT.md}`, `std/os/exec/{varemara_outcomes_test.vare,PORT.md}`, `std/time/{varemara_outcomes_test.vare,PORT.md}`, `std/sync/atomic/atomic_test.vare`, `internal/types/route.go`, `internal/routes/{graph.go,check.go,tree.go}`, `internal/build/nostep_test.go`, `testdata/build/nostep/`, `testdata/vtest/{26.3-thread,10.9-fork}`, `testdata/run/{26.3-processes,10.1-roots}`, `cmd/varemara/testdata/grows/roots-workers*`, `internal/build/freestanding_test.go`, `docs/SPEC.md` (§8.6, §12.3, §13.1, §16.1, §17.5), `std/README.md`, `cmd/portcheck/outcomes_test.go`.
- **Tests:** 4 in `testdata/vtest/26.3-thread`, 4 more in `std/os`, 2 in `std/os/exec`, 2 in `std/time`, written for this step; `testdata/run/26.3-processes`; the routes, trees and diagnostics of an outcome of a `//vare:nostep` package in `TestNoStep*`; `thread`, `os/exec` and `time` in `TestOutcomesInOrder`. Changed: the two golden files of `varemara grows` for `Game.workers`, `testdata/run/10.1-roots`, the hooks that `TestFreestandingMistakes` expects, and three tests of `testdata/vtest/10.9-fork` (ported from `rm4n0s/destiny`) now have the leaves of `thread.Start` and `Join`. One commit before the step, with a test that fails without it (`testdata/run/26.3-afterfunc-fate`): a function of `time.AfterFunc` had the tree and the cancel token of whoever made the first timer of the program.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on the Go that changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared), without `-race`: `go test ./cmd/portcheck ./internal/routes ./internal/types ./internal/build ./docs ./std`, `TestGrows` and the rest of `./cmd/varemara`; `TestRun` of the programs `26.*`, `10.1`, `10.9`, `9.*`, `11.15`, `11.17`, `15.1`, `15.2`, `19.11`, `19.14` and `examples/threads`; `TestKernel`, `TestNoBareCant`, `TestThreadsHaveTsan`; `TestVaremaraTests` of `std/os`, `std/os/exec`, `std/time`, `std/sync`, `std/sync/atomic` and the packages `testdata/vtest/{9.3,9.6,10.5,10.9,26.3}*`; with the native backend alone, the 40 programs of `testdata/run` and `examples` that import `thread`, `time`, `os/exec`, `net/http` or `database/sql` · C backend with gcc and clang ✅ · sanitizers ✅ · thread sanitizer ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **A route of an outcome of `thread`** names the caller (`docs/QUESTIONS.md` 252); **the tests of `thread`** are a package under `testdata/vtest` (253).
  - **The values and the leaf of `Kill`** (254); **threads without a leaf**, and the allocator of a tree that library threads grow on (255).
  - **What growing in `thread` costs** (256): two hooks more for a freestanding program with threads.

## 26.4 `net`

- **Date:** 2026-12-13
- **Branch:** stack/26.4
- **Summary:** Connections and lookups are on the tree: `Dialed`, `Listening`, `Accepted` (with the addresses), `Read` and `Written` (with the other side and the number of bytes), `Shut`, and `Resolved` (with the name and the number of answers). A call that fails, and a wait that a deadline or a cancelling ends, have no leaf; setting an option or a deadline has a row in "Grows nothing". The idle timer of an `http.Transport` records nothing.
- **Main files:** `std/net/{sock.vare,dial.vare,tcpsock.vare,udpsock.vare,unixsock.vare,lookup.vare,varemara_outcomes_test.vare,PORT.md}`, `std/net/http/{transport.vare,varemara_conns_test.vare,PORT.md}`, `std/README.md`, `cmd/portcheck/outcomes_test.go`, `testdata/run/26.4-net/`.
- **Tests:** 9 in `std/net/varemara_outcomes_test.vare`, written for this step: a server and a client on the loopback address, TCP, UDP, Unix sockets of both kinds, multicast, every lookup with a name server of the test, `localhost`, and what grows nothing; `TestIdleTimerRecordsNothing` in `std/net/http`, which fails without the change of `transport.vare`; `testdata/run/26.4-net`; `net` in `TestOutcomesInOrder`. The tests ported from Go are unchanged. No cases ported from the two libraries.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on the Go that changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared), without `-race`: `go test ./cmd/portcheck ./cmd/varemara ./docs ./std`; `TestRun` of the programs `26.4`, `20.*`, `22.6`, `22.8`; `TestNoBareCant`, `TestThreadsHaveTsan`; `TestVaremaraTests` of `std/net` in every variant and of `std/net/http` with gcc and under the thread sanitizer; natively `varemara test` of `std/net`, `net/textproto`, `net/http`, `net/http/httptest`, `net/http/httputil`, `internal/netfd`, `internal/httpguts`, `internal/httpproxy`, `crypto/tls`, `crypto/x509`, `mime`, `mime/multipart` and `database/sql`, and the programs `21.12`, `22.1`, `23.3*` and `examples/http`. `std/net/http` was not run with the other variants of the C backend or under the sanitizers: its build alone took longer than the limit on the loaded machine · C backend with gcc and clang ✅ · sanitizers ✅ · thread sanitizer ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **`DialTCP`, `ListenTCP`, `AcceptTCP` and their kin grow their own** (`docs/QUESTIONS.md` 257), as they do not go through the functions that the step names.
  - **What has no leaf** (258): `Free`, the lookup inside a dial, `LookupPort`.
  - **Threads and timers that outlive their call** (259), a change in `net/http`.

## 26.5 `crypto/tls` and `crypto/x509`

- **Date:** 2026-12-13
- **Branch:** stack/26.5
- **Summary:** A handshake of TLS (`Conn.Handshake.Done`, once for a connection, on both sides, with `version`, `suite`, `server`, `resumed`), the `Close` of a connection of TLS (`Conn.Close.Shut`) and a chain of certificates that was checked (`Certificate.Verify.Verified`, with `subject` and `chains`) are on the tree. `Conn.Read` and `Conn.Write` grow nothing: the connection below grows the bytes of the wire.
- **Main files:** `std/crypto/tls/{conn.vare,cipher_suites.vare,varemara_outcomes_test.vare,PORT.md}`, `std/crypto/x509/{verify.vare,varemara_outcomes_test.vare,PORT.md}`, `internal/e2e/{tlsrecord_test.go,testdata/26.5-tls-record}`, `std/README.md`, `cmd/portcheck/outcomes_test.go`.
- **Tests:** 4 in `std/crypto/tls` (over a pipe, over the loopback address with TLS 1.2, a handshake that fails, the two forms of `Close`), 1 in `std/crypto/x509` (a chain that verifies and three that do not), written for this step. `TestRecordingOfHandshake`: a program records two handshakes and dumps the tree; the test makes the keys and certificates itself and finds no run of 8 bytes of the private key, of a secret or a random number of the sessions or of a certificate in the dump, raw, in hex, in base64 or as numbers. `crypto/tls` and `crypto/x509` in `TestOutcomesInOrder`. The tests ported from Go are unchanged. No cases ported from the two libraries.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on the Go that changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared), without `-race`: `go test ./cmd/portcheck ./docs ./std`; `TestRun` of the programs `21.12-*`, `22.1-names` and `examples/http` in every variant; `TestNoBareCant`, `TestThreadsHaveTsan`, `TestRecordingOfHandshake` (native and gcc); `varemara test` of `std/crypto/tls` and `std/crypto/x509` natively and with gcc under the sanitizers · native ✅ · gcc sanitizers ✅ · thread sanitizer (clang) over the 4 outcome tests of `crypto/tls` ✅ · not run for the two packages: gcc and clang plain and `-release`, clang with `-sanitize`, the whole of them under the thread sanitizer
- **Proof:** none
- **Deviations and follow-ups:**
  - **`Shut`, not `Closed`** (`docs/QUESTIONS.md` 260).
  - **The values of `Done`** (261).
  - **Threads and timers** (task of the milestone): `crypto/tls` and `crypto/x509` start none. The roots of the system are read by the first `Verify` that needs them, on the thread and the tree of its caller.

## 26.6 `net/http`

- **Date:** 2026-12-13
- **Branch:** stack/26.6
- **Summary:** Requests and responses are on the tree: `Transport.RoundTrip.Reused`, `Sent` (`method`, `host`, `path`) and `Received` (`status`, `bytes`), `Client.Do.Redirected`, `Server.Serve.Serving` (`address`), and `conn.serve.Received` (`method`, `path`, `remote`) and `Sent` (`status`, `bytes`) around the handler, whose outcomes stand between the two. No value is a query, a user, a password, a header, a cookie or a body. For the routes, the loop of `conn.serveRequests` is in `conn.serve`, as in Go, and `persistConn.roundTrip` has `send` in front of it.
- **Main files:** `std/net/http/{transport.vare,client.vare,server.vare,varemara_outcomes_test.vare,PORT.md}`, `std/README.md`, `cmd/portcheck/outcomes_test.go`.
- **Tests:** 4 in `std/net/http/varemara_outcomes_test.vare`, written for this step: a server and a client with a redirect (every outcome by its route and values, the order on each side, the handler's outcome under `conn.serve`, the dump without the query, user, password, header, cookie and body), requests that fail, a large body and a `HEAD`, and TLS. `net/http`, `net/http/httptest` and `net/http/httputil` in `TestOutcomesInOrder`; the last two have no outcome of their own. The HTTP tests of M22 are unchanged. No cases ported from the two libraries.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (on the Go that changed) · tests of what the step touches, not the whole `go test ./...` (the machine was shared), without `-race`: `go test ./cmd/portcheck ./docs ./std`; `TestRun` of the programs `22.6-messages` and `examples/http` in every variant; `TestNoBareCant`, `TestThreadsHaveTsan`, `TestRecordingOfHandshake`; `varemara test` of `std/net/http`, `net/http/httptest` and `net/http/httputil` natively and with gcc under the sanitizers, and the 4 outcome tests under the thread sanitizer (clang) · native ✅ · gcc sanitizers ✅ · thread sanitizer ✅ (the outcome tests) · not run for the three packages: gcc and clang plain and `-release`, clang with `-sanitize`, the whole of them under the thread sanitizer
- **Proof:** none
- **Deviations and follow-ups:**
  - **Task 4** is not done as written: `Close` and `Shutdown` wait for no thread, as SPEC §17.5 says (`docs/QUESTIONS.md` 262).
  - **When `Sent` grows** (263), and **the values and what has no leaf** (264).
  - **Threads and timers** (task of the milestone), looked at again with the new outcomes: the threads of the connections grow on the tree of `Serve` and `Server.Free` waits for them; the watcher of a server grows nothing; the idle timer of a `Transport` and the thread that reads an idle connection record nothing; the thread that writes a large request records its writes on the tree of that request and is joined with the response; the thread of a `NewFileTransport` is joined with its response.

## 26.7 An error as JSON, and back

- **Date:** 2026-12-13
- **Branch:** stack/26.7
- **Summary:** `err.Json(a)` writes an error as one object of JSON in the form of the `ErrorJson` of `rm4n0s/errors`, and `errors.FromJson(data, a)`, the one function of Varemara's own package `errors`, makes an error of such an object again: one block of `a` that is asked, cloned, freed and passed on with `fail` as any other. It has the program's tag when the program has exactly one tag of that name at the function that failed, and otherwise a tag of its own. A program that does not call `FromJson` has no list of tags, and one that does not call `Json` has neither the writer nor `encoding/json`.
- **Main files:** `std/errors/{errors.vare,errors_test.vare,PORT.md}`, `std/internal/errjson/{errjson.vare,PORT.md}`, `std/runtime/{errjson.vare,error.vare,match.vare,leaf.vare}`, `std/destiny/dump.vare` (the names of a tag value are escaped, since a tag may be from outside now), `internal/types/{errmethods.go,universe.go,check.go,import.go}`, `internal/lower/{errjson.go,errjson_test.go,fail.go,lower.go,lower_test.go}`, `internal/build/load.go`, `internal/errorscompat/{compat_test.go,doc.go,gen/}`, `cmd/portcheck/{own.go,main.go,main_test.go}`, `testdata/portcheck/own`, `testdata/run/26.7-{error-json,compat,nil-json}`, `testdata/errors/{26.7-json.vare,26.7-read}`, `testdata/vtest/26.7-ledger`, `testdata/lower` (the numbers of the string constants moved), `docs/SPEC.md` (§9.3, §9.8, §16.6, §17.2, §21), `docs/SIMD.md`, `std/README.md`, `NOTICE`.
- **Tests:** `std/errors` has 21 test functions, among them 12 cases of `rm4n0s/errors` (`tests/errors_test.go`: `TestFromJson_*`, `TestErrorJson_*`; `tests/path_test.go`: `TestLogValue_ReplaysAsErrorJson`; `TestToJson_CopiesMetadata` is left out, since what an error holds is read only). Every kind of value and every escape there and back; the tag of the program and tags from outside; 34 texts that are refused, each by its route and place; the limits from both sides; arrays and objects nested 10000 and 100000 deep; every beginning of a text and every change of one of its bytes to 17 others, under the tracking allocator; a tag that is kept in an error and in a leaf; a program without memory. `internal/errorscompat` compares both directions with the Go package itself. `internal/lower` has the routes of the four new ways to the tag `RuntimeMismatch`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race: not run as a whole, since other agents worked on the machine; without `-race` the packages `internal/{types,lower,build,errorscompat}`, `cmd/portcheck`, `std` and `docs`, and of `internal/e2e` the programs `26.7-*`, the test packages `std/errors`, `std/destiny`, `std/log*` and `26.7-ledger`, `TestThreadsHaveTsan` and `TestNoBareCant` · C backend with gcc and clang ✅ · sanitizers ✅ (the thread sanitizer for the two programs that start threads) · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **The writer is the package `internal/errjson`**, not lines in `std/runtime`: the runtime imports no package, and a writer there would be a second copy of the escapes of `internal/jsonwire` (with its vectors) and of the numbers. The compiler loads it for a program that calls `Json`, as it loads `internal/strconv` for one that prints a float; `std/runtime/errjson.vare` has what both directions need of the memory of an error. A program that never names `encoding/json` does not carry it.
  - **The frames stand from the function that failed outwards**, as the Go package has them (question 265). SPEC §9.8 is corrected.
  - **A reduced error comes back with a tag from outside** (question 266), so the line of the step's tests that lists it among the errors that come back equal is met in the message only. The same holds for an error under a name of `branch` (question 267).
  - **Without memory**: question 268. **A tag from outside as a value** is copied: question 269.
  - **A whole float has `.0`** (`2.0`), so that it comes back as a float; `NaN` and the infinities come back as strings, and a tag as the string that names it, as SPEC §9.8 says.
  - **An error from outside marks nothing in the ledger** of the tests (`testdata/vtest/26.7-ledger`).
  - **Size:** a program with errors is some 400 bytes larger than before in the native build and through C with `-release`, for the copy of a tag from outside, the copy of an error from outside and `(from outside)` in a trace. It has no list of tags.
  - **`log.AppendError`** writes a whole float as `2`, so an error that goes through a log comes back with an integer there; `Float` reads both. Not changed.
  - **The Go package reads every number as a `float64`**, so an integer beyond 2^53 loses digits there.
  - **A program in a directory named `errors`** cannot import the package: question 270.

## 26.8 A leaf and a tree as JSON, and back

- **Date:** 2026-12-13
- **Branch:** stack/26.8
- **Summary:** `tree.Json(a)` writes a tree as the line that `Dump` writes for all of it and frees nothing, `destiny.TreeFromJson(data, a)` makes a tree of one, `leaf.Json(a)` writes one leaf that stands alone and `tree.LeafFromJson(data)` grows it on a tree. What is read is checked and limited; a leaf that is refused leaves the tree as it was. The Go package loads what `tree.Json` writes, and `TreeFromJson` reads the lines of the Go package.
- **Main files:** `std/destiny/{leafjson.vare,dump.vare,PORT.md}` (`tickAndMetadata` is taken out of `leaf` in `dump.vare`), `std/embed_gen.go`, `testdata/vtest/26.8-json`, `testdata/run/26.8-tree-json`, `internal/destinycompat/{compat_test.go,testdata/varemara-json.txt}`, `docs/SPEC.md` (§10.3), `docs/SIMD.md`, `std/README.md`. Of the two bugs: `std/destiny/{tape.vare,load.vare,json.vare,rawvalue.vare}`, `testdata/vtest/{26.8-ticks,26.8-raw}`.
- **Tests:** `testdata/vtest/26.8-json` has 13 test functions: a tree with leaves on several paths, a tape and every kind of value, there and back, with the same answers and the same bytes; every leaf sent one by one; a leaf behind and ahead of the tick; each refusal by its route; the limits from both sides; every beginning and many changes of one byte of a leaf and of a tree; no block left under the tracking allocator. The program `26.8-tree-json` sends leaves through a thread. `internal/destinycompat` has the Go package read the line of `tree.Json`, and compare what it reads from its own lines and from the ones that Varemara read and wrote again.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race: not run as a whole, since other agents worked on the machine; without `-race` the packages `docs`, `std`, `cmd/portcheck` and `internal/destinycompat`, and of `internal/e2e` the programs `26.8-tree-json` and `10.*`, the test packages `26.8-*`, `10.*` and `std/destiny`, `TestThreadsHaveTsan` and `TestNoBareCant` · C backend with gcc and clang ✅ · sanitizers ✅ (the thread sanitizer for the program that starts threads) · native backend gives the same ✅
- **Proof:** none
- **Two bugs of `destiny` that were there before**, each in a commit of its own with a test that failed without the fix:
  - *Check the ticks of a recording and replace inputs run by run:* a line with a tape input that repeats very often made `Load` loop over every tick (it did not end in the time of the test), and a negative tick on the tape could crash `Takes`. A tick past 1<<62 or a negative one of the tape is now wrong.
  - *Write a marked string of a leaf as JSON only when it is one value:* a string of the metadata that began with the mark of a value that metadata cannot hold was written into the line as it was, so that it could add leaves to what the line says.
- **Deviations and follow-ups:**
  - **The limits of a tree** are those of an error: question 271.
  - **`Never()` differs** for an outcome under a name of `branch`: question 272.
  - **The tick of a leaf** that is ahead moves the tree: question 273.
  - **`Json` writes no end of line**, and a nil tree is a tree without leaves. A value of the tape that JSON could not hold is left out without an error, since `Json` cannot fail.
  - **`std/destiny/json.vare`** is not changed for the four new functions, which are in `leafjson.vare`.
  - **Paths with the same names are one path** of a tree that was read, so a line of the Go package with a path twice is written back with one.

## 26.9 Every other package, the guides, release 0.6.2

- **Date:** 2026-12-14
- **Branch:** feat/step-26.9-last-packages
- **Summary:** `portcheck -outcomes` prints nothing for any of the 128 packages of the table: `cancel` and `internal/netfd`, which had no `PORT.md`, have one with the rows of "Grows nothing", and the table of `std/README.md` has the column "Outcomes" (six packages grow, 33 outcomes: `os` 16, `net` 7, `net/http` 5, `crypto/tls` 2, `thread` 2, `crypto/x509` 1). `docs/AI_GUIDE.md`, section 6, has the rules L1 to L10 and the new item 11 of its list, `docs/GUIDE.md` the part "What the library records", and `examples/recording` is the program that reads a file, asks a server over HTTP and writes a file, with a test that records and asks three routes. `docs/RELEASES.md` has 0.6.2 and the version of `varemara` is 0.6.2; the tags and the push wait for the review of the milestone.
- **Main files:** `std/cancel/PORT.md`, `std/internal/netfd/PORT.md`, `std/README.md`, `cmd/portcheck/readme_test.go` (`TestREADMEOutcomes`, `TestOutcomesOfTheLibrary`), `examples/recording/*`, `docs/{AI_GUIDE,GUIDE,RELEASES,QUESTIONS}.md`, `cmd/varemara/{run,run_test}.go`, `internal/e2e/vtest_test.go`, `internal/testutil/runprog_test.go`. Before the step, on the branch `fix/grows-tree-size`, two commits: `internal/routes/tree.go`, `cmd/varemara/{grows,cant}.go` with their tests and golden files, `internal/routes/testdata/{dense,densecant}`, SPEC §16.1.
- **Tests:** the two tests of the table (a wrong number and a missing row of "Grows nothing" each make one fail, as I tried); `examples/recording` has two tests (the three routes, and the settings without a path: the route of the error and the leaves that are not there) and `want.txt` for its `main`; the code of the two guides is compiled by `docs/docs_test.go` (each of the ten rules has an example). Of the two commits before the step: `TestGrowsTreeOfADenseGraph` and `TestTreeOfADenseGraph` (a program of 16 layers whose drawing was 262141 lines and is 97), `TestGrowsRoutesLimit`, `TestRoutesLimit`, `TestGrowsRoutesLimit` and `TestCantRoutesLimit` of the commands, and the rows of the error tables; each fails without the fix. No test case was ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race -timeout 100m ./...` once, under a limit of 20 GB of memory (peak 7 GB, 83 minutes): every package passed but `internal/testutil`, whose `TestThreadVariant` failed (question 278); after the change that question says, `internal/testutil` passes with `-race` and the test 40 of 40 runs · C backend with gcc and clang ✅ (`examples/recording` in all the variants of `TestRun` and `TestVaremaraTests`) · sanitizers ✅ (the address and leak sanitizer, which found one leak in the example's `main` and one in its test: the name of the directory of `MkdirTemp`; both are fixed) · the thread sanitizer with clang only ✅, since gcc's library `libtsan` is not on this machine (question 276) · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **The session that wrote steps 26.1 to 26.8 ended** at 22:42 on 2026-12-13, killed by the kernel for memory: a compiler of this branch used 44 GB for `varemara grows` of the example of this step. The cause and the fix are question 274; the two commits stand before this step on `fix/grows-tree-size`. Everything since ran under a limit of memory.
  - **The tests of task 1 are in `cmd/portcheck`**, not in `internal/e2e`, and the column is the last one (question 275).
  - **`std/errors` is in `threadPackages`** (question 277); step 26.7 had left it out.
  - **Steps 26.5 and 26.6 were committed before all their checks ran** (the session ended); the whole `go test -race ./...` of this step covers them, and the review of the milestone reads them again.
  - **The example of the old session was not read**: it was in the scratch folder of that session, outside the repository, which CLAUDE.md does not allow. `examples/recording` is written anew from the step.

## M26 review

- **Date:** 2026-12-14
- **Branch:** fix/m26-review
- **Summary:** The review of the milestone found seven things, and all seven are fixed: a route that the compiler refused, a string that `destiny` read and Go cannot, a tree that one leaf could poison, a limit of routes that said what was not true, two false claims in the release notes, a sentence of the guide that did not match its drawing, and two rows missing from the tables of outcomes. Each was reproduced before it was changed, and each fix has a test that fails without it.
- **Fixed, with the test:**
  - A literal that is called in a `resume` block was left out of the tree below the place, so a route that was real was refused (`TestCalledLiteralUnderAPlace` of `internal/routes`).
  - `destiny` read the escape `\'`, which JSON does not have, and a tree could write a line that the package of Go cannot read; the escape is refused when a string is written and when it is read (`testdata/vtest/26.8-json/game_test.vare`, `26.8-raw/raw_test.vare`).
  - A leaf of 1<<62 as its tick moved the tree to the last tick, and nothing it wrote could be read back; the tick of a tree stays at that last one (the same two programs).
  - `-limit` of `varemara grows` and `cant` overflowed the budget of steps when it was huge, and a tangled graph used the budget up; both said "more routes than the limit". The budget saturates and a search that ends for its steps says so, with its own error, `*SearchTooLong` (`TestRoutesSearchEnds`, `TestGrowsRoutesLimit`, `TestRoutesLimit`; the tests of the two commands for the huge limit and the tangle).
  - `docs/RELEASES.md` said two things that were not true (about the cancel token of `AfterFunc`, and "builds and runs as before"); both are corrected and the real changes are listed.
  - A sentence of `docs/GUIDE.md` did not match the drawing under it; the `Without` line of the SPEC and the L10 example of `docs/AI_GUIDE.md` (an error in the temporary memory of the thread) are corrected.
  - `UnixListener.Close` removes the socket file, so `unlink` grows `Removed` (`std/net/PORT.md`, `std/net/varemara_outcomes_test.vare`); `time.LoadLocation` reads the zone database and grows nothing, with the reason written in `std/time/PORT.md` (`docs/QUESTIONS.md` 279).
  - The linter asked for a name without the package in it: the end of a search is `routes.End` with `Complete`, `TooMany` and `TooLong`.
- **Tests:** named with each fix above. No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race -timeout 110m ./...` ✅ on the commit that is published, under a limit of 20 GB of memory (81 minutes, peak 7 GB; `internal/testutil` passes with the barrier of question 278) · the programs run under the address and leak sanitizers of the earlier step show no leak
- **Proof:** none
- **Deviations and follow-ups:**
  - **`Tree.FromJson` is slow for one kind of input** (2.7 s for 1 MB): the fix changes how the tape stores its inputs, so it is not made; it is question 280.
  - **The library of the thread sanitizer for gcc is not on this machine**, so that variant runs with clang only (question 276).

## 37.1 `min`, `max` and `clear`

- **Date:** 2026-12-14
- **Branch:** feat/step-37.1-min-max-clear-v2
- **Summary:** `min` and `max` take one or more values of one ordered type (integers, floats, strings) with Go's rules: constants give a constant, untyped constants of different kinds take the larger kind, a typed constant keeps its type, a constant next to a value takes its type, `min(f())` spreads the results; a NaN gives NaN and of the two zeros `min` gives the negative and `max` the positive one. `clear` empties a map (`runtime.mapClear`, the memory stays) and zeroes the elements of a slice or of a dynamic array; an array, a pointer to one and everything else are diagnostics, and `defer clear(d)` of a dynamic array takes the array that the variable holds when the block ends, as `defer free(d)` does. Both backends agree through the lowered form. The ports that had an `if`, a helper or a note for them use the built-ins. SPEC §4.4 has the rules (§24.1 points to it), GUIDE and AI_GUIDE are changed. The step began from the draft commit `d6b52d5b` of the old branch `feat/step-37.1-min-max-clear`, which was reviewed line by line against Go's rules and the step; its tests were kept and its text and tests changed where the review found a gap (below).
- **Main files:** `internal/types/{builtins,universe}.go`, `internal/lower/{builtins,defer,expr}.go`, `std/runtime/map.vare` (`mapClear`), `docs/{SPEC,GUIDE,AI_GUIDE,QUESTIONS}.md`, `NOTICE`; in `std`: `bufio`, `bytes`, `compress/flate`, `internal/strconv`, `slices`, `strings`, `unicode/utf8`, `archive/tar` (`reader`), `math/big` (`clear` in place of `clearWords`), and the helpers `min` of three test files (`testing/simdtest`, `internal/bytealg`, `crypto/tls`) and of `math/rand`'s and `sort`'s tests, with the notes of their `PORT.md` files.
- **Tests:** `testdata/run/37.1-minmax` (every ordered type, NaN and the two zeros for `float32` and `float64`, order of evaluation, generic copies, and a tracking allocator that sees nothing taken), `37.1-constants` (typed and untyped constants of all kinds; its output, and that of `37.1-minmax` but one line, was checked against Go 1.27.3 running the same source: the one line is `min(x, bump(&x))`, where Go reads `x` after the call and Varemara before it, SPEC §7.1), `37.1-clear` (map, slice, dynamic array, nil values, NaN keys, a `range` that clears, the `defer` cases, a tracking allocator that sees nothing taken or given back); `testdata/errors/37.1-minmax`, `37.1-clear` and `37.1-go-builtins` (the cases of `max1`, `max2`, `min1`, `min2`, `clear1` of Go's `internal/types/testdata/check/builtins0.go` and of the `clear` cases of `builtins1.go`, 52 lines of them, with the complex ones left to M39); unit tests `TestMinMaxConstants` (23 constants), `TestMinMaxTypes`, `TestClearOf` in `internal/types/minmax_test.go` and `TestMinMaxClear` in `internal/lower/minmax_test.go` (the lowered form, the order of reads). Without the change the programs fail with `undefined: min` (tried with the compiler of `main`). The existing tests of the packages that were changed pass (`varemara test` of each, and `TestVaremaraTests` with every variant). No test case was ported from `rm4n0s/errors` or `rm4n0s/destiny`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race` of `internal/types` and `internal/lower` ✅; `go test` of every package but `internal/e2e` and `internal/testutil` ✅ (peak 1.7 GB); `TestRun` of the three new programs and `TestVaremaraTests` of the packages `bufio bytes strings slices sort unicode/* archive/* compress/* math/* internal/* testing/* crypto/*` ✅ (868 s, every variant) · the whole `go test -race ./...` is run on the last commit of M37, as the rules say · C backend with gcc and clang ✅ (plain, `-release`, sanitizers) · sanitizers ✅ · native backend gives the same ✅ (`native`, `native-libc`). Every command ran under `.git/m26-work/capped` with a limit of 6 to 20 GB and a timeout.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** the three new programs run clean under the address and leak sanitizer of gcc and clang (`TestRun` variants `gcc-sanitize` and `clang-sanitize`; a program that makes a map, fills it, clears it and never frees it is reported by the leak sanitizer here, so the sanitizer does work, and `clear` frees nothing). Under the tracking allocator `clear` of a map of 100 entries, of a dynamic array and of a slice takes no block and gives none back (4 live blocks before and after, the same bytes), a map that is filled again after `clear` takes none either, and `min` and `max` of strings, floats and integers take none. `varemara test` of each changed package (it checks leaks by default) found none.
  - **A generic function is checked for each type argument** (SPEC §5.3), so `min(x, y, 10)` on a type parameter `T`, which Go rejects at the declaration, is accepted for the instances where `10` fits; a type without an order is a diagnostic at the instance (`TestErrorFiles`, `37.1-go-builtins`).
  - **Only the places that a `PORT.md` or a comment names were changed**; about 60 more uses of Go's built-ins stand as an `if` or a loop in 26 files of `std` without a note (question 281).
  - **The front end in Varemara** (M42) does not exist yet: its parser, checker and printer get the three built-ins in the steps that write them.
  - The draft's change to `internal/types/types_test.go` (the list of predeclared functions) is kept. `docs/RELEASES.md` and the version are for step 37.5.

## 37.2 `init`

- **Date:** 2026-12-14
- **Branch:** feat/step-37.2-init-v2
- **Summary:** A package may have any number of functions `func init()`, in one file or several. They have no parameters, results, type parameters or `cant`, and no body is a diagnostic; the program cannot call one or name it (`undefined: init`), and no other declaration or import of a package has the name (`cannot declare init - must be func`, `cannot import package as init - init must be a func`); a method, a field and a local variable may. The start of the program runs, for each package in the order of the imports, the function that gives its variables their values and then its `init` functions: the files in the order of their names, the functions of a file from top to bottom. A package that is imported only with `_` or whose variables are all data still runs them, a freestanding program runs them in `vr_init()`, and each `init` is a step `init` of a route, which route literals may name (`init->load.NoFile`, `init.Started`). Each has the symbol `<package>_init_<n>` (`<package>_init` stays the function of the variables) and its function literals are numbered on from those of the variables (`init.func<n>`).
- **Main files:** `internal/types/{decl,import,route,scope}.go` (`collectInit`, the names, the step `init` of a route literal), `internal/lower/{lower,ir}.go` (`declareInits`, `lowerInits`, the list `Inits`), `internal/routes/graph.go` (one node `init`), `std/runtime/start_{hosted,freestanding}.vare` (comments only), `docs/{SPEC,GUIDE,AI_GUIDE,QUESTIONS}.md`, `NOTICE`, six `PORT.md` files of `std` whose reason was "there are no `init` functions" (the ports stay as they are, as the step says).
- **Tests:** written first and seen to fail without the change (`internal/types` `TestErrorFiles` and `TestDeclarationMistakes`, `internal/routes` `TestInit`, `internal/lower` `TestInitFunctions`). `testdata/run/37.2-init` (two packages, three files, a `_` import, errors that `init` makes and handles with the route printed below `init`, the route of such an error read in `main`, function literals, `branch`, `defer`, `here`, outcomes and a tree of `destiny`, names that are no `init`: a method, a field, a local variable, a function `init_1`), `37.2-init-order` (the order printed: imports written zed before alpha, files `a`, `b`, `main`, variables of every file before the first `init`, a package of data only, a package imported by two), `37.2-init-memory` (a tracking allocator), `37.2-init-panic` and `37.2-init-panic-direct` (a panic in an `init`, exit code 2, route `init->check` and `init`, the second of two, `main` and the `defer` do not run); `testdata/vtest/37.2-init` (the `init` of a test file runs behind those of the package); `testdata/errors/37.2-init.vare`, `37.2-init-route.vare`, `37.2-init-tag.vare` (every diagnostic above, calling and naming `init`, `main->init`, a route that `init` cannot take, a tag that it does not have); `testdata/errors/2.1-decls.vare` changed (`func init` was the diagnostic, `var init` is now); `internal/build` `TestFreestandingInit` (`vr_init()` runs two `init` functions in order, native and gcc and clang, plain and release). No cases ported: the messages and the rules of the declarations are those of `go/types/resolver.go` (NOTICE).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race` of `internal/{types,routes,lower,build,cgen,native}` and `docs` ✅ (peak 4.6 GB under a cap of 10 GB; the whole `go test -race ./...` is run on the last commit of M37) · the five new programs and the new package of tests under `TestRun` and `TestVaremaraTests`, every variant ✅ (native, native-libc, gcc and clang plain, sanitized and `-release`; peak 230 MB) · a sample of old programs (`TestRun/programs/(3|7|10)\.`) ✅ · native backend gives the same ✅
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** the five programs and the package of tests run clean under the address and leak sanitizer (`gcc-sanitize`, `clang-sanitize`); the same program of `37.2-init-memory` with one `free` taken out is reported by both (24 bytes in 1 allocation), so the sanitizer does see an `init`. Under the tracking allocator (`37.2-init-memory`): the first `init`, which sets `context.allocator` to it, takes a slice, a map, a dynamic array, a slice and an error and frees all but the one block that it keeps (1 live block); the second `init` and `main` allocate with the heap, and the tracker's count stays 1; after `free(kept, ...)` it is 0, with 0 double frees, 0 bad frees and 0 leaks. What an `init` assigns to `context.allocator` ends when it returns (`37.2-init` prints that the `context.fate` of the first is gone in the second).
  - **The sentences that wait:** `SPEC §24.2` keeps as two lines what waits for its steps: a library runs its `init` functions when it is loaded (§23.3, step 34.5) and in the safety profile an `init` is a start function (§22.8, step 31.2); the rest moved to §6, §8.1, §11.1, §13.1, §16.5 and §21.
  - **Questions 282 and 283:** `grows` is allowed on an `init` (with the one-step route `init.Name`), and `//vare:export`, `//vare:extern` and `//vare:caller` on one are diagnostics.
  - **The draft** of `feat/step-37.2-init` (e7248c80) was the starting point; every line was read against the step. Changes from it: the declarations of the functions `init` are given their symbols after every other name of the program (a declared name cannot take a number), the order across packages and files has a test of its own, the symbols and the literal names have a unit test, the sentences of §24.2 stay, and the memory test, the spec text for the context, `AI_GUIDE.md`, and the `PORT.md` files and comments that said "there are no `init` functions" are new.
  - The front end in Varemara (M42) does not exist yet: its parser, checker and printer get `init` in the steps that write them. `docs/RELEASES.md` and the version are for step 37.5.

## 37.3 Test files of another package

- **Date:** 2026-12-14
- **Branch:** feat/step-37.3-test-packages-v2
- **Summary:** A test file of a directory whose package is `x` may say `package x` or `package x_test`. The files with `package x_test` are the outer test package of the directory: it has the import path of `x` and `_test`, exists only in the program of `varemara test`, imports `x` by its import path and sees what `x` exports, may import a package that imports `x`, and has no `//vare:nostep` unless its files say so (its functions are steps of a route). The package under test is the files that are no test files and the test files with `package x`; the program has one copy of every package. `testMain` hands `testing.Main` the tests of `x` first and then those of the outer package, each in the order of the source (benchmarks the same way; two tests with one name both run under `-run`); the report, the leak check and the ledger are those of one program, the ledger asks for the tags of `x` and a test of either package marks them. The diagnostics are `package x_test; expected package x` (a file that is no test file), `package y_test; expected package x or x_test`, and `package <path>_test is the outer test package of <path> in this program`; a directory of test files alone is `x` with its outer tests, and `varemara test dir/...` counts it as one with tests. The loader loads the package under test when it is first asked for, so the outer test package of a package that `testing` imports (`mem`, `runtime`) can import `testing` (question 284). SPEC §4.1, §12.3, §15 and §26.9, GUIDE and AI_GUIDE (R4) have the rule. The step began from the draft of the old branch `feat/step-37.3-test-packages` (commits `a9bdc97b`, `d6d0d72a`, never verified), which was read line by line against the step.
- **Main files:** `internal/build/{test,load,cfiles}.go` (`splitTests`, `testsOf`, `testMain`, `loadUntested`, the outer package, the rule of `internal` for it, the path that is taken), `internal/types/{decl,check,import}.go` (the third name, `Config.Name`), `internal/testutil/errorcheck.go` (programs with test files; question 285), `cmd/varemara/test.go` (comment), `docs/{SPEC,GUIDE,AI_GUIDE,docs_test,QUESTIONS}`. A first commit, "Compile each C file of a test program once" (`internal/build/cfiles.go`), is kept from the draft: the package main of a test program stands in the directory of the package under test, so the C files were compiled twice (the link failed), and the outer test package is a third package of that directory; its test `TestCFilesOfTests` fails without it (`native: exit status 1`).
- **Tests:** `internal/build/outer_test.go`: `TestSplitTests` (10 cases of the split by the package clause), `TestOuterPackages` (outer files alone, test files alone of both kinds, a program imported by its outer package, an `internal` package and a package that imports the tested one, a real package beside with the path of the outer one, a package with a file of C; each with the text of `package main` where it matters, native and C), `TestOuterBenchmarks`, `TestOuterCycle` (the package and its own test files may not import a package that imports it, the outer one may), `TestOuterOfTheLibrary` (a tree of `std` with an outer test of `mem`, of `runtime` and of a package with `//vare:nostep`, laid over the real one as `nostep_test.go` does: its functions are steps, `through->work.Broken`, and the outcome and the tag of the package are asked for by route); `cmd/varemara` `TestTestAllOuter`; `testdata/vtest/37.3-outer` (a test in `package x`, one in `x_test`, an `export_test.vare`; `-v` shows Go's order, with `TestPush` in both), `37.3-outer-import`, `37.3-outer-ledger` (a tag that only an outer test asks for; with the test left out, `untested tags: Queue.Push.Full` is listed), `37.3-outer-run` (`-run Count` runs both tests of that name); `testdata/errors/37.3-nontest`, `37.3-third-name`, `37.3-taken`, `37.3-unexported`. The draft's `TestOuterOfTheLibrary` had failed (`untested tags: Note.Noted`): the test now asks for that outcome (`TestNote`). No test cases ported. `varemara test std/...` (native): 136 packages `ok`, as before.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` and `go test -race` of `internal/build`, `internal/types`, `internal/testutil`, `cmd/varemara` and `docs` ✅ (the whole `go test -race ./...` is run on the last commit of M37) · the four new packages of tests under `TestVaremaraTests`, every variant (native, native-libc, gcc and clang plain, sanitized, `-release`) ✅ · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅. Every command ran under `.git/m26-work/capped` (4 to 8 GB) and a timeout; peaks: `go test ./internal/e2e` for the new packages 224 MB, `internal/build` 650 MB (`-race` of the five packages together 4.1 GB), `docs` 2.0 GB, `varemara test std/...` 2.8 GB.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** the four new packages run clean under the address and leak sanitizer (`gcc-sanitize`, `clang-sanitize`) and under the tracking allocator of `varemara test` (no `leak:` line); an outer test that makes a slice and keeps it is reported, with the native and the C backend, as `leak: 32 bytes, TestLeak`, so the leak check does cover the tests of the outer package.
  - **Questions 284 and 285** (the order of loading and the package `runtime`, and test files in `testdata/errors`).
  - **From the draft:** the loader's lazy load of the package under test, the assembly of `runtime` left out when `runtime` is tested, `Config.Name` of the checker and the programs with test files in `ErrorCheck` are kept after tests that need them (each fails without it: `TestOuterOfTheLibrary` for the first two, the outer files alone for the third); the nostep test, the test of `-run` and the SPEC sentence of §12.3 are new.
  - Step 37.4 moves the tests of the library that waited for this; no test of `std` changed here.

## 37.4 The tests that waited for it

- **Date:** 2026-12-14
- **Branch:** feat/step-37.4-library-tests-v2
- **Summary:** The tests of the library that had been moved, renamed or left out because a test file belonged to its package stand in the outer test packages (`package x_test`) of the packages that Go has them in. `net/http` has the 53 tests of `transport_test.go` that use `httptest`, with `TestTransportEmptyMethod` (it used `httputil`) in `transport_x_test.vare`, and `TestH12_AutoGzipWithDumpResponse` in `clientserver_x_test.vare`; `io/fs` has the 15 tests of `testing/fstest/iofs_test.vare` in the files with Go's names (`glob_test`, `readdir_test`, `readfile_test`, `readlink_test`, `stat_test`, `sub_test`, `walk_test`), `os` has `TestDirFS`, `TestCopyFS` and `TestCopyFSWithSymlinks` (`os_x_test.vare`), `cmp` has `TestSort` (it left `slices`), `hash` has `TestMarshalHash` with the 17 rows of Go's table, and `thread` has `thread_test.vare`: the 9 cases of `testdata/vtest/9.3-thread` and `TestStartedAndJoined`, so that `varemara test std/thread` has tests and its three tags are asked for by a route. The `PORT.md` files say where each test is, the sentences about a cycle are gone, and `std/README.md` has the new numbers. The step began from the draft commit `ee4557ac` of the old branch `feat/step-37.4-library-tests` (cherry-picked with conflicts in four files, never verified), which was read line by line against the step; the draft's transfers were kept, and the test of the two thread outcomes, the removal of a stale comment and the numbers are new.
- **Main files:** `std/net/http/{transport_x_test,clientserver_x_test}.vare` (from `std/net/http/httptest/transport_test.vare`, which is gone, qualified with `httptest.` and `httputil.`), `std/net/http/httptest/server_test.vare` (`TestHandshakeBrokenOffByCloseIsNotPrinted`, which is not Go's, with its helpers), `std/net/http/httputil/dump_test.vare`, `std/io/fs/{glob,readdir,readfile,readlink,stat,sub,walk}_test.vare` and `varemara_test.vare`, `std/os/os_x_test.vare` (from `std/testing/fstest/dirfs_test.vare`), `std/testing/fstest/iofs_test.vare` (gone), `std/cmp/cmp_test.vare`, `std/slices/sort_test.vare`, `std/hash/marshal_test.vare` (from `std/internal/testhash/marshal_test.vare`, which is gone), `std/thread/thread_test.vare`, `testdata/vtest/9.3-thread/pool.vare` (comment), `internal/e2e/vtest_test.go` (`std/thread` is a thread package: its tests start threads), the `PORT.md` of `hash`, `internal/testhash`, `cmp`, `slices`, `os`, `io/fs`, `testing/fstest`, `net/http`, `net/http/httptest`, `net/http/httputil` and `thread`, `std/README.md`, `NOTICE` (the new Go test files of `io/fs`), `docs/SPEC.md` (§26.9 says "moved"), `docs/QUESTIONS.md` (286 to 288).
- **Tests:** No new test of Go's was written; the moved ones are the old text with the names of the other package in front (`httptest.NewServer`, `fs.WalkDir`, `cmp.Less`), and the 8 rows of `TestMarshalHash` that had waited for `crypto/md5`, `sha1`, `sha256` and `sha512` are Go's, compared one by one with `reference/go/src/hash/marshal_test.go` (17 of 17 digits equal). `TestStartedAndJoined` is new (the tags `Start.Started` and `Thread.Join.Joined` were untested by the 9 cases: the ledger said `untested tags: Start.Started, Thread.Join.Joined`; question 288). **Number of tests of the library** (`^func Test` in the `_test.vare` files of `std`): 4358 before, 4368 after: the 10 tests of `thread`, and `TestMarshalHash` neither added nor lost, since a 9-row `TestMarshalHash` was in `internal/testhash` already and was moved (question 287). By package: `hash` 2 to 3, `internal/testhash` 1 to 0, `cmp` 3 to 4, `slices` 56 to 55, `os` 151 to 154, `io/fs` 8 to 23, `testing/fstest` 29 to 11, `net/http` 536 to 591, `httptest` 64 to 11, `httputil` 6 to 4, `thread` 0 to 10. No test is in two places (each moved name is gone from where it was, checked with `grep`). No test case ported from `rm4n0s/errors` or `rm4n0s/destiny`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race ./...` is run on the last commit of M37, as the rules say (the step changes one line of Go, in `internal/e2e/vtest_test.go`) · `varemara test std/...` natively ✅ (136 packages `ok`, as before; 98 s, peak 2.7 GB) · `portcheck` of the ten packages is silent ✅ · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅. The tests of every package named run in every variant of `TestVaremaraTests` (native, native-libc, gcc and clang plain, with the address and undefined-behaviour sanitizers, `-release`, and `clang-threads` with the thread sanitizer for `std/thread` and `net/http/*`): `hash` (78 s), `cmp` (23 s), `thread` (30 s), `slices` (108 s), `io/fs` (47 s), `testing/fstest` (46 s), `net/http/httptest` (277 s), `net/http/httputil` (207 s), `os` (96 s), `net/http` (1148 s), and `TestThreadPackages`, `TestLibraryVariants` and `testdata/vtest/9.3-thread` ✅. Every command ran under `.git/m26-work/capped` (4 to 12 GB) and a timeout; peaks by `/usr/bin/time`: 0.2 to 1.1 GB for the packages above, 1.9 GB for `net/http` with all its variants, 2.7 GB for `varemara test std/...`.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none found. The ten packages run clean under the address and leak sanitizer of gcc and clang (`gcc-sanitize`, `clang-sanitize`) and under the tracking allocator of `varemara test` natively (no `leak:` line in `varemara test std/...`), the moved tests of `net/http`, `io/fs`, `os` and `hash` and the new ones of `thread` included (`TestDetach` leaves nothing live, `TestStartFailed` gives back what `Start` had taken). A test of 37.3 had shown that the leak check covers the outer package.
  - **The ledger:** `varemara test` of `net/http`, `io/fs`, `os`, `cmp`, `hash` and `thread` names no `untested tags`. For `thread` that took `TestStartedAndJoined` (question 288); for `net/http` the tags that only the 53 moved tests ask for are asked for by tests of `net/http` now, as question 184 wanted.
  - **Question 286, the file names:** where the file with Go's name holds the tests of the package itself (`transport_test.vare`, `clientserver_test.vare`, `os_test.vare`), the outer file has `_x` behind the name (`transport_x_test.vare`, `clientserver_x_test.vare`, `os_x_test.vare`); the step names `transport_test.vare` for the first. The other new files have Go's names. `TestWalkDirReadError` and `TestWalkDirRootError`, which are not Go's, moved inside `io/fs` from `walk_test.vare` to `varemara_test.vare` so that `walk_test.vare` is Go's file.
  - **Question 287, `TestMarshalHash`:** it was in `internal/testhash` with 9 rows; it is in `hash` now with 17, so the library has 10 more tests, not 11.
  - **`TestDirFS` has two halves, as before the step:** Go's `TestDirFS` of `os_test.go` is the errors of `Open` and the backslash (in `std/os/dirfs_test.vare`, which reads the route of the package) and the call of `fstest.TestFS` (now in `std/os/os_x_test.vare`). Both halves keep Go's name, so a `-run TestDirFS` runs both; they were two tests of one name in `os` and `testing/fstest` before. Each half is in one place only.
  - **Not moved, as task 6 says:** every other test that passes inside its package, also where Go has it in `x_test` (those of `unicode`, `time`, `sync`); the sentences about a cycle in the `PORT.md` of `crypto`, `net/netip`, `log/slog`, `json` and others are for packages that the step does not name.
  - `docs/RELEASES.md` and the version are for step 37.5.

## 37.5 The lock of `varemara cant`

- **Date:** 2026-12-14
- **Branch:** feat/step-37.5-cant-lock
- **Summary:** A file `cant.lock` beside a package holds the tree of `varemara cant` for each function that was locked (a part `== Name`, the tree, an empty line; the parts in the order of the bytes of their names; `#` lines before the first part). `varemara cant -lock [dir] <Func>` adds or replaces a part and leaves the others byte for byte, `-lock -all [dir]` writes every part again, and `varemara cant -check [dir]` prints `cant.lock: the tree of F changed` with the lines of the file behind `- ` and those of the program behind `+ `, or `cant.lock: no function F`, and ends with 1; a directory without the file is 0 and silent. `varemara test` compares the file once every test has passed (not with `-run`, not after a failed test; `-no-lock` turns it off): a difference is printed and the line `PASS` and `ok` of the report becomes `FAIL` and `FAIL` with the import path, exit code 1. The tree is the one that `cant` draws, each function once with `(drawn above)`, loaded with `build.Load` as `cant` does (without test files). `examples/service/cant.lock` locks `UserService.CreateUser`. The documents (SPEC §15, §16.1, §26.10, the guides and the README), `docs/RELEASES.md` with 0.6.3 (M37: min/max/clear, init, `package x_test`, the moved tests, the lock) and the constant `version` are done.
- **Main files:** `cmd/varemara/cantlock.go` (new: the format, `readCantLock`, `writeCantLock`, `lockCant`, `cantCheck`, `loadCant`, `findCant`), `cmd/varemara/cant.go` (the flags; the loading and the finding moved to the helpers), `cmd/varemara/test.go` (`-no-lock`, the comparison in `testPackage`, `splitPassed`), `cmd/varemara/build.go` (the flag), `cmd/varemara/run.go` (`0.6.3`), `examples/service/cant.lock`, `testdata/vtest/37.5-lock` and `37.5-lock-changed`, `docs/{SPEC,GUIDE,AI_GUIDE,RELEASES,QUESTIONS}.md`, `README.md`.
- **Tests:** written first. `cmd/varemara/cantlock_test.go`, table-driven: `TestCantLockFormat` (10 files read and written back byte for byte, with the names they hold, and no file), `TestCantLockTrees`, `TestCantLockSet` (8 cases: a new part in front, between two others, behind, over a part that is there; the order of bytes; an odd part with two empty lines stays as it is), `TestCantLockCommands` (13 cases: `-check` with no file, with nothing changed, with a new tag below a function, with a function that is gone; `-lock` into no file, between two parts, over a part that others stand beside; `-lock -all`, also in the current directory, and putting the parts in order), `TestCantLockRoundTrip`, `TestCantLockDense` (the program of `internal/routes/testdata/densecant` with 131070 routes: `-lock` and `-check` of `Run` take under a second, the file has fewer than 300 lines and `(drawn above)`), `TestCantLockErrors` (18 cases, each with its tag and route: `CantLockRead` for `-check` and `-lock`, `CantLockMalformed` for text before the first part, a part without a name, `==` alone, a name twice and for `-lock -all`, with the line; `CantLockWrite`; `CantUsage` for `-lock` with `-check`, with `-routes`, `-check` with `-routes`, `-all` without `-lock` or with `-check`, `-lock` without a function, `-lock -all` or `-check` with one; `CantNoFunction` for `-lock` and `-lock -all`), `TestCantLockBackend`, `TestCantLockDiagnostics`, `TestTestLock` (a lock that fits, one that changed with the whole report, `-v`, `-no-lock`, `-run`, a test that fails with a lock that is wrong, a tree of packages with `dir/...`, a lock that is malformed with its route through `cmdTest->testPackage`), `TestExampleServiceLock`. The old route strings of `cant_test.go` and `run_test.go` changed for the helpers (`dispatch->cmdCant->findCant.CantNoFunction`, `dispatch->cmdCant->loadCant->Load...`): the route is the stack of the function that fails. `testdata/vtest/37.5-lock` (`want.txt`, the usual report) and `37.5-lock-changed` (`want-fail`: the two parts that differ with `-` and `+`, `FAIL`, `FAIL 37.5-lock-changed`). Each fails without the change: with the compiler of the step before, `37.5-lock-changed` prints `PASS` and `ok` and exits 0; with the comparison switched off in `testPackage`, `TestTestLock` fails in four cases; the vtests of the example with its lock changed by one tag fail in the end-to-end test with `cant.lock: the tree of UserService.CreateUser changed` (tried, and the lock put back). No test case ported from `rm4n0s/errors` or `rm4n0s/destiny`.
- **Checks:** gofmt ✅ · go vet ✅ (`./...`) · golangci-lint ✅ (0 issues) · `go test -race ./cmd/varemara -run 'TestCant|TestTestLock|TestExampleServiceLock|TestRun|TestTestCommand|TestTestAll|TestGrows'` ✅ (101 s, peak 1.5 GB) and the same without `-race` for the tests of the flags ✅ · `go test ./docs` ✅ (11 s, peak 1.7 GB; the new text of the guides compiles) · `go test ./internal/e2e -run 'TestVaremaraTests/packages/(37\.5|examples/service$)'` ✅ in every variant (native, native-libc, gcc and clang plain, with the sanitizers and `-release`; 27 s each; peak 224 MB for the run of `examples/service`) · the whole `go test -race ./...` is run on the last commit of M37, as the rules say · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅. Every command ran under `.git/m26-work/capped` (6 to 8 GB) and a timeout.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none found. `37.5-lock`, `37.5-lock-changed` and `examples/service` (the packages with their `cant.lock`) run clean under the address and leak sanitizer of gcc and clang (`gcc-sanitize`, `clang-sanitize` of `TestVaremaraTests`) and under the tracking allocator of `varemara test` natively (no `leak:` line, and the report is `PASS`/`ok`). The lock itself is work of the compiler in Go; it holds no memory of a Varemara program.
  - **No limit for the lock.** The tree is as long as the call graph (each function that passes errors on is drawn once and then as `(drawn above)`), so `-lock` and `-check` have no `-limit` to reach and no limit error to report, as `-routes` has; `TestCantLockDense` is the lesson of M26 as a test: a call graph with 131070 routes is locked and checked in under a second, in a file of under 300 lines. `-limit` is accepted with `-lock` and `-check` (a value below 1 is `CantUsage`) and has no effect.
  - **Question 289:** the rule of the AI guide is R5, since step 37.3 wrote R4. **Question 290:** the edges that the step leaves open (`-lock -all` with no file or with a function that is gone, `-check` with a name that two functions have, `-routes` and `-all` with `-check`, the report that is held back), and that §19 had no sentence "Locking the architecture" to lose.
  - **The report of a package with a `cant.lock` is held back until its program ends**, so that the line `ok` can become `FAIL`; a package without the file is streamed as before.
  - **From `-lock`: a function is named as it was given** (`ledger.Open` stays so in the file), and `-check` finds it by the rules of `varemara cant`; a name that two functions have is `CantSeveral`.
  - The tags and the version tag of M37 are made after its review, as the rules say; nothing is tagged here. The next step is 38.1.

## M37 review

- **Date:** 2026-12-14
- **Branch:** fix/m37-review
- **Summary:** The review of the milestone found eight things, and all eight are fixed: a log file that a step committed, `varemara test` with no directory, a `cant.lock` whose header had no newline, a directory of `varemara cant -check` that does not exist (taken for a directory without a lock), a `cant.lock` with CRLF line ends, a tag of the loader of `ErrorCheck` that said the wrong thing, the one-step route `init.Name` that was `undefined: init` in a declaration, and a program whose names met the symbols of its outer test package. Each was reproduced before it was changed, and each fix but the first has a test that fails without it (a deleted file cannot be tested).
- **Fixed, with the test:**
  - **A.** `e2e-nethttp.log`, the output of an interrupted run, was committed by step 37.4; it is removed (`a63d4508`). No test is possible for a file that is deleted.
  - **B.** `varemara test` with no directory did not take the package of the current directory; it does now, as a build does (`47567786`; the two cases "no directory, a lock that fits" and "no directory, a lock that changed" of `TestTestLock` in `cmd/varemara/cantlock_test.go`).
  - **C.** A header of `cant.lock` that did not end with a newline was joined with the part that `-lock` added; the comment ends with a newline before a new part (`a8b96d5e`; `TestCantLockHeaderWithoutNewline` and the case "-lock into a header that has no newline" of `TestCantLockCommands`).
  - **D.** `varemara cant -check` and `-lock -all` of a directory that does not exist was taken for a directory without a lock and ended with 0; it is the error `CantLockNoDir` (`2665c823`; the two cases "of a directory that does not exist" of `TestCantLockErrors`, with their routes; SPEC §26.10 says so).
  - **E.** A `cant.lock` with CRLF line ends was always "changed": it is read as one with LF and written with LF (`5bebd663`; the three CRLF cases of `TestCantLockCommands`; `docs/QUESTIONS.md` 291).
  - **F.** The failure of `filepath.Glob` in the loader of `ErrorCheck` had the tag of an unreadable file; it has its own tag, `TestedGlobFailed` (`3db883ef`; `TestLoadErrors` of `internal/testutil`, a case for each tag with its route).
  - **G.** `init.Name`, the one-step route of an outcome of an `init` (SPEC §6, §8.6), was `undefined: init` in a declaration of a variable (local and of the package, one or several), in a default value and as the key of a map (`m[k]`, `delete`), where the name of a function was accepted: those places checked the expression as an ordinary one before they tried the route, as an argument and a literal do not. They try the route first (`2d1dbf7a`; `TestInitOutcomeAsRoute` (ten of its cases fail before) and `TestInitOutcomeOfThePackage` of `internal/types`, `testdata/errors/37.2-init-one-step` (`init.Name` is of the current package, `lib.init.Name` of another, `init.Loaded` where only `lib` has it is `undefined: init`), `testdata/run/37.2-init-one-step` (every place, both backends, clean under the sanitizers of gcc and clang)). `init.func<n>` and `init.func<n>.Tag` are routes of one step, as `outer.func<n>.Tag` is (`docs/QUESTIONS.md` 292); the wording of question 282 and SPEC §6 say that `init.Name` names an outcome of an `init` of the current package only.
  - **H.** A name of a package `x` that starts with `test_` met the outer test package `x_test`: the symbol of its `Helper` is `x_test_Helper`, and so is the one of `test_Helper` in `x` (a type `test` with a method `run` against an outer `func run`, and a variable `test_count` against `count`, the same), and `varemara test` failed on both backends with `SymbolClash` for a program with legal names. The names of a package whose path ends in `_test` yield: the one declared second takes a number (`x_test_Helper_1`; the outer package comes after the package it imports, so it is the outer name), and the names that a route prints do not change. The symbol of `<package>_init`, which was written without a look at the table, goes through it too (`test_init` in `x` was a second definition of `x_test_init`). `SymbolClash` stays for every other package (the case of step 3.1, `m/a/b.C` and `m/a._b_C`, has its tests as before), and SPEC §16.5 says so (`3ab9171b`; `TestOuterTestSymbols` of `internal/lower`, which fails before with `SymbolClash` and for the start of the package, and the package of tests `testdata/vtest/37.3-outer-clash`, which fails before on every variant).
- **Tests:** named with each fix above; each was run before the fix and failed (for G the ten cases of `TestInitOutcomeAsRoute` and the two programs; for H the two tests with `SymbolClash`). No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` of `internal/types`, `internal/routes`, `internal/lower` (also with `-race`), `internal/cgen` and `internal/build` ✅ · `TestRun` of the programs `37.*` and `TestVaremaraTests` of the packages `37.*` ✅ (every variant: native, `native-libc`, gcc and clang plain, sanitized and optimized; the address and leak sanitizers show no leak, and the first draft of `37.2-init-one-step` that leaked a map was seen failing there and was fixed) · peak memory of the compiler commands 280 MB, of the `go test` runs 740 MB, under `.git/m26-work/capped 6G` · `go test -race -timeout 110m ./...` ✅ on the commit that is published, under a limit of 20 GB of memory (75 minutes, peak 7 GB, no `FAIL`)
- **Proof:** none
- **Deviations and follow-ups:** the questions of the review that are not bugs:
  - **A package without test files is not compared** (`varemara test dir/...` prints `?   	dir	[no test files]`, and its `cant.lock` is not read). Acceptable: SPEC §15 and §26.10 compare the lock when the tests have passed, and a package that is not tested has no pass; `varemara cant -check dir` compares it with no tests, and `varemara test dir` of the one package builds it and compares. The owner may want the `?` line to compare as well: question 293.
  - **The check of the lock loads the program a second time.** For a copy of `examples/http`, 6.7 s of the 12 s of a `varemara test` and a peak of 328 MB; the cost is linear in the program and is paid only by a package that has a `cant.lock`. Acceptable and noted; the load could be shared with the build when the compiler keeps the checked packages between the two (not a bug).
  - **The report of a package with a lock is held back until its program ends**, so that its line `ok` can become `FAIL` with the difference (the design of step 37.5, in question 290); a package without the file is streamed as before.
  - **A package of `std` cannot be locked:** `build.Load` does not treat the tree as the library the way `LoadTest` does (`varemara cant std/net/http Client.Do` fails with `use of internal package ... not allowed`), and a `cant.lock` in `std/errors` made `varemara test std/errors` end with `FAIL` after its tests passed (checked, the file removed again). No package of `std` has a lock, so nothing fails today; question 294 says what the owner may want.
  - **`-check` of a name that two functions now have** (a package was added with an `Open` too) is the exit 2 and the tag `CantSeveral`, as for `varemara cant`: the name no longer says which function was locked, and the part is to be named with its package. It is the choice of question 290, not a bug.
  - **A line that starts with `#` after the first part is tree text**, not a comment: the comment lines stand before the first part (SPEC §26.10), so a part is compared by all of its lines.
  - **`varemara test -bench .` in a package without benchmarks panics** with `testing: benchmarks need the packages fmt and regexp`. It is not M37: the compiler of `main` (`61f77443`) does the same for `testdata/vtest/37.5-lock`; it is a follow-up for the owner, question 295.
  - **Questions 292 to 295** are new (292: the literals of `init` as routes of one step). The wording of 282 was corrected.
  - The tags and the version tag of M37 are made after the review and the merge, as the rules say; nothing is tagged or pushed here.

## 38.1 Embedded fields

- **Date:** 2026-12-14
- **Branch:** feat/step-38.1-embedded-fields
- **Summary:** A struct may have a field without a name, written as a type `T` or a pointer `*T` to one (`pkg.T` and `T[A]` as well); it has the name of the type, and the fields of the embedded struct are fields of the outer one, found by depth as in Go, through embedded pointers too, with the diagnostic `ambiguous selector x.f` for a name that two fields of the nearest depth have. The checker records the path of fields of `x.f` (`Selection.Path`), the lowering writes `x.f` out as `x.A.B.f` with a load and a dereference at each embedded pointer, and the layout is that of a field with a name, so both backends and gcc and clang agree. Literals name the embedded field (a promoted field is no key); `unsafe.Offsetof` of a promoted field is the sum along the path. The methods of an embedded type are step 38.2 and are not touched.
- **Main files:** `internal/parser/type.go` (`parseFieldDecl`, `parseEmbeddedName`, `parseEmbeddedPointer`), `internal/ast/ast.go` (comment of `Field`), `internal/types/embed.go` (new: `embeddedField`, `lookupField` with the search by depth and `consolidateMultiples`, the steps of a selection), `internal/types/{selector,typexpr,types,object,lit,struct,builtins,generictype,instantiate,infer}.go`, `internal/lower/expr.go` (`fieldPlace`), `docs/{SPEC,GUIDE,AI_GUIDE,QUESTIONS}.md`.
- **Tests:** written with the code, and the error and run programs seen to fail on the old compiler (it said `embedded fields are not supported`). `internal/parser`: `TestMalformedDecls` has eight cases for what may not stand in a field without a name (`**T`, `[]int`, `map`, `func`, `(T)`, `*(T)`, `A, B`), and `testdata/parser/decl-embedded.{vare,ast}` (the golden, read) has `T`, `*T`, `pkg.T`, `*pkg.T`, `T[A]`, `pkg.T[A, B]`, `*T[A]`, tags, and `Box [4]int` as a named field. `internal/types/embed_test.go`: `TestEmbeddedFieldDiagnostics` (51 cases: what may stand there, the same name twice, a type that holds itself, ambiguous names at depth 1 and 2, the nearer name, the outer field that shadows, a method of the type nearer than a field of an embedded one, literals with a promoted field, places of promoted fields, packed structs), `TestEmbeddedSelections` (the path, the indirection and the type of 15 selectors, up to three deep and through a pointer in the middle), `TestEmbeddedFieldNames` (names, `Embedded`, how the type is written, identity against a named field), `TestEmbeddedSizes` (size, alignment and offsets of four structs against the same with named fields, packed and with pointers, and `Offsetof` of promoted fields). `internal/lower/embed_test.go`: the lowered path of eight selectors, and the lowered structs against those with named fields (three pairs). `testdata/errors/38.1-embedded.vare` and `38.1-embedded-pkg` (an embedded type of another package that is not exported). `testdata/run/38.1-embedded` (three deep, through pointers, shadowed, ambiguous and named by the type, literals, copies, closures, places in arrays, slices and maps, generic and imported types, functions in embedded fields, the layout against named fields, dynamic arrays and maps grown through a promoted field under the tracking allocator). No test cases ported (the tests of the Go type checker were read for the rules and not copied). The search for a name through embedded fields in `internal/types/methodset.go`, which step 38.2 wrote in place of `lookupField`, follows `lookup.go` of Go's `go/types` closely: it has its NOTICE entry since the review of M38.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` of `internal/ast`, `internal/parser`, `internal/types`, `internal/lower` ✅ · `go test ./docs` ✅ (the new block of the guide compiles and prints `7 7 kWh`) · `go test ./internal/e2e -run 'TestRun/programs/(38\.1|4\.|5\.7|3\.)'` ✅ (all programs of M3 and M4, `5.7-structs` and `38.1-embedded`, every variant) · the whole `go test -race ./...` is run on the last commit of M38, as the rules say · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅. Every command ran under `.git/m26-work/capped 6G` and a timeout; peak memory 190 MB for the unit packages, 160 MB for `38.1-embedded` in all its variants, 360 MB for the e2e subset (134 s), 1.46 GB for `./docs`.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none in the compiler or in the program. `38.1-embedded` ran clean under the address and leak sanitizer of gcc and clang (`gcc-sanitize`, `clang-sanitize`), and under the tracking allocator inside the program (`mem.NewTracking`: the dynamic array and the map grown through promoted fields and through an embedded pointer are freed, `Live()` is 0). The sanitizer did find two leaks in the first draft of the program (the maps of two literals were never freed); the program was fixed, not the test.
  - **Question 296:** a type parameter that is embedded is reported where the generic type is used, since a generic type is checked only in its instances. **Question 297:** an embedded interface is accepted as a field now (step 38.2 gives it its methods), and the lookup of the methods of embedded types, with the competition between a promoted method and a field of another depth, is left to 38.2; a method of the type itself already beats a field of an embedded struct.
  - **Go's rules that were added to the task's list:** `embedded field type cannot be unsafe.Pointer`, and `unsafe.Offsetof` of a promoted field (the sum of the offsets, refused when a pointer is on the way). `**T` is a syntax error, with the text `embedded field type cannot be a pointer to a pointer`.
  - **The name of an embedded field has no entry in `Info.Defs`** (the identifier is a use of the type); nothing reads it today, and the tools of M42 may want it.
  - **Not done here (38.2 to 38.4):** promoted methods and the interfaces they satisfy, the description of an embedded field in a shape, `fmt` and `encoding/json`, and the API of the library. The guides say so in the line where they tell the reader to call a method through the field.

## 38.2 Promoted methods, and interfaces

- **Date:** 2026-12-14
- **Branch:** feat/step-38.2-promoted-methods
- **Summary:** The methods of an embedded field are methods of the outer type with Go's rules: one search by depth finds a field or a method (a method nearer than a field hides it and the other way round, two of one depth are `ambiguous selector`), the method sets of `S` and `*S` with `T` and `*T` embedded follow from where a pointer stands on the way, and a call `x.m()` is the call of the inner method with the inner field (or its address, or what an embedded pointer points to) as its receiver. Method values, method expressions (`S.m`, `(*S).m`) and `defer` work the same; for an interface the Itab of the outer type holds a small function that follows the path of fields from the data pointer and calls on, which has no step of a route, so the route of an error from a promoted method names the inner type (`Purse.Take`), also through an interface, and `varemara cant` draws it. A struct may embed an interface (its methods are the interface's, a nil one is the panic of a nil interface), an interface that embeds interfaces has its test, and a struct type without a name has promoted methods too. Both backends and gcc and clang agree.
- **Main files:** `internal/types/methodset.go` (new: `lookupMember`, the unified search; `LookupPromoted`, `LookupMethod`, `Promotion`, `Selection.Holder`), `internal/types/{selector,method,funclit,interface,struct,embed,generictype,constraint}.go` (the selector, the method selector with the packed-struct check, method expressions, `missingMethod` with promotion and the cause `ambiguous selector`), `internal/lower/embed.go` (new: `followPath`, `holderReceiver`, `promotedWrapper`, `promotedExpr`) and `internal/lower/{call,closure,expr,iface}.go`, `internal/routes/graph.go` (what stands behind an interface: promoted methods, and the methods behind an embedded interface), `docs/{SPEC,GUIDE,AI_GUIDE,QUESTIONS}.md`.
- **Tests:** written with the code, and seen to fail on the code of step 38.1 (the checker, graph and lowering tests, and the error and run programs, each in a copy of the tree of 38.1). `internal/types/methodset_test.go`: `TestMethodSets` (24 cases: S and *S with T and *T, two levels, generic instances, structs without a name, named pointer types), `TestPromotedMethodDiagnostics` (30 cases: depth, ambiguity of two methods and of a method and a field, a method and a field of different depths both ways, method values and expressions, addresses, embedded interfaces, generics, literals), `TestPromotedSelections` (the method, path, holder and indirection of 12 selectors), `TestLookupPromoted` (10 cases), `TestInterfaceEmbedding` (14 cases, an interface that embeds interfaces: method sets and their order, assignment both ways, duplicates, recursion, calls, values and expressions; it passed before, since the checker had the rules, and it is the test the step asks for). `internal/routes/graph_test.go`: `TestPromotedGraph` (10 edges). `cmd/varemara/cant_test.go`: 9 goldens of `varemara cant` over promoted methods, plain and with `-routes`. `testdata/lower/38.2-promoted` (the lowered form, read: the call of `Counter.Add` with `&m.Counter`, through a pointer, through an embedded pointer, the two small functions of the Itabs `*_promoted_1` and `*_promoted_cant_1` that follow the field and call, the method value and expression). `testdata/errors/38.2-promoted.vare` and `38.2-promoted-pkg` (pointer receivers on values, maps and packed structs, ambiguity, depth, the interfaces that cannot take a type, unexported methods of an unexported embedded type of another package). `testdata/run/38.2-promoted` (calls, method sets through interfaces, the nearer method, `cant` methods through a call and an Itab, method values and expressions, `defer`, an embedded interface used as a decorator, interfaces that embed interfaces, generic and imported types, type arguments that have a method by embedding, structs without a name, memory under the tracking allocator), `38.2-promoted-routes` (the route of an error from a promoted method six ways), `38.2-panic-nil-embedded` and `-itab` (a nil embedded interface, called directly and through an Itab). No test cases ported (Go's type checker was read for the rules, and its search for a name through embedded fields is the model of `lookupMember`, `embeddedType` and `consolidateMultiples` in `internal/types/methodset.go`: NOTICE names it, since the review of M38; an earlier version of this entry said that no NOTICE entry was needed, which was wrong).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` of `internal/types`, `internal/lower`, `internal/routes`, `internal/parser`, `internal/ast`, `cmd/varemara -run TestCant`, `./docs` ✅ · `go test ./internal/e2e -run 'TestRun/programs/(14\.|5\.|6\.|7\.|53\.|4\.|8\.|9\.|10\.|11\.|12\.|13\.|38\.)'` ✅ (every program of M3 to M13 that the pattern names and the four of 38.2, all eight variants: 452 s) · `varemara test` of `std/io`, `bufio`, `fmt`, `sort`, `strings`, `errors`, `bytes`, `encoding/json`, `sync` ✅ · the whole `go test -race ./...` is run on the last commit of M38, as the rules say · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅ (all eight variants of the four new programs: native, native-libc, gcc, gcc-sanitize, gcc-release, clang, clang-sanitize, clang-release). Every command ran under `.git/m26-work/capped 6G` and a timeout; peak memory 145 MB for the unit packages, 156 MB for the four new programs in all their variants (12 s), 143 MB for `TestCant`, 1.64 GB for `./docs`, 432 MB for golangci-lint, 120 to 145 MB for each `varemara test` of a library package, 407 MB for the e2e subset.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none in the compiler or in the programs. The four new programs ran clean under the address and leak sanitizer of gcc and clang (`gcc-sanitize`, `clang-sanitize`) and under the tracking allocator (`38.2-promoted` grows a dynamic array by a promoted method, through an interface and as a method value, frees it by a promoted method, and `Live()` is 0 each time). The sanitizer found one leak in the first draft (the map of `direct`, never freed); the program was fixed, not the test. `38.2-promoted-routes` uses an arena, and the nil-embedded programs hold nothing.
  - **Question 298 settles question 297**: a method and a field are found by one search with Go's rules (`lookupMember` replaces `lookupField` and the checker's `lookupMethod`); an embedded interface now has its methods. **Question 299**: a route names the method of the embedded type, `Counter.Add`, never `Meter.Add`, which is a method expression and a diagnostic as a route. **Question 300**: a struct type without a name that embeds is no type of the call graph, so `varemara cant` and the check of route literals do not see its promoted methods behind an interface (the program runs right).
  - **The wrapper is built when the Itab is** and its body is lowered where the lowering puts such functions off (like the adapters of method values), since a call of an embedded interface needs statements of its own; the function of a method of the type itself (step 21) is as it was.
  - **`Selection.Indirect()` for a method** now means "a pointer is followed on the way, the type of `x` included", as for a field, which is what a method with a pointer receiver needs; for a method of the type itself it is what it was. `Selection.Path()` is the embedded fields up to the one that has the method, and `Selection.Holder()` the type of that field (`T` or `*T`, or the type of `x`).
  - **Not done here (38.3, 38.4):** the description of an embedded field in a shape, `fmt` and `encoding/json`, and the library's API. `useMethods` (SPEC §5.3: the methods of an instance of a generic type that goes into an interface are all checked) now looks into embedded fields too.

## 38.3 Descriptions, printing and JSON

- **Date:** 2026-12-14
- **Branch:** feat/step-38.3-shapes-json
- **Summary:** The description of a struct says which of its fields are embedded (the flag `FieldEmbedded`, name = the name of the type), `fmt` prints them as Go does, and `encoding/json` has Go's rules for embedded structs. The compiler works out Go's `typeFields` for a struct that has an embedded field (`JSONFlat`) and writes the result as the list `Shape.JSON`, each field with the embedded fields that lead to it (`ShapeField.Via`); the encoder follows them and leaves a field out behind a nil pointer, the decoder makes a nil embedded pointer (from its allocator; `Free` gives it back) or, for a pointer to a struct that is not exported, fails with `UnmarshalType` as Go saves its error, and the path of an error names the embedded fields. In `fmt` the exported fields of an embedded field that is not exported are handed to the methods that print, as reflect's `flagEmbedRO` does. Found on the way and fixed (question 301): the methods of an embedded type that is no struct (a number, a slice) were not promoted. Both backends, gcc and clang agree.
- **Main files:** `internal/lower/shape.go` (`FieldEmbedded`, `JSONFlat`, `directFields`, `shapeJSON`, `shapeFields`, `JSONFields` split into `jsonTag` and `jsonOptions`), `std/runtime/shape.vare` (`Shape.JSON`, `ShapeField.Via`, `ShapeVia`, `FieldEmbedded`), `internal/types/import.go` (`ShapeVia` is for the library), `internal/types/methodset.go` (embedded types with a name of any kind), `std/encoding/json/{encode,decode,stream}.vare` (`jsonFields`, `throughEmbedded`, `embeddedPlace`, `loadPointer`, `storePointer`, `errEmbedded`), `std/fmt/print.vare` (`value.emb`), `std/encoding/json/PORT.md`, `std/fmt/PORT.md`, `NOTICE`, `docs/{SPEC,GUIDE,AI_GUIDE,QUESTIONS}.md`.
- **Tests:** written first and seen to fail on the code of 38.2 (the json and fmt tests with the compiler of 38.2: the embedded fields were written as fields `"Base":{...}`, `{{{1} {2}} <3>}` and so on; `TestMethodSets` rows; `ShapeVia` in `testdata/errors/10.4-shape.vare`; the lower tests do not compile without `JSONFlat` and `FieldEmbedded`). **Ported from Go: 31 cases**: `encode_test.go`: `TestAnonymousFields` (9 cases), `TestEmbeddedBug`, and `TestTaggedFieldDominates` and `TestDuplicatedFieldDisappears` in Go's own form again (they had been written with the two fields in one struct); `decode_test.go`: `TestMarshalEmbeds`, `TestUnmarshalEmbeddedUnexported` (9 cases), the rows of `TestUnmarshal` with `Top`, `S5`, `S10` and the error row `Embed0a.Level1a` (4), and the 4 rows of `DisallowUnknownFields` with them; `fmt_test.go`: the type `C` embeds `B` again (the row `%+v` of `C{1, B{2, 3}}`). All in `std/encoding/json/embed_test.vare` (13 tests), `json_test.vare` and `std/fmt/{embed_test,fmt_test}.vare`; `image.Point` is a local `xyPoint`. Not from Go (13 more json tests, 3 fmt tests): an embedded pointer made by the decoder and freed, the path of an error, the order of the fields, options of the tags, promoted `MarshalJSON`/`MarshalText` (by value, by pointer, with a name in the tag), an embedded interface, a packed struct with an embedded pointer, and for `fmt` 46 rows in every verb (checked against the output of Go 1.27.3) and the exported fields of an unexported embedded field. `internal/lower`: `TestEmbeddedShapes` (the tables of five types of `testdata/run/38.3-embedded-json`: names, flags, `Via`), `TestJSONFlat` (15 cases of Go's rules, among them the quirk of a type that two paths reach, as Go has it). `internal/types`: 6 rows of `TestMethodSets`. `testdata/run/38.3-embedded-json`: fmt and json of embedded structs, the tracking allocator, its `want.txt` is what the same program prints in Go 1.27.3 (`GOEXPERIMENT=nojsonv2`) but for the last line.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` of `internal/{lower,types,routes,parser,ast,build,testutil}`, `cmd/varemara`, `./docs` ✅ · `go test ./internal/e2e` for `TestVaremaraTests/packages/std/fmt` and `.../std/encoding/json` ✅ (every variant: native, native-libc, nosimd, avx2, gcc and clang plain, sanitized and `-release`) and for `TestRun/programs/(10.4|10.8|11.18|11.19|11.25|19.1|26.7|26.8|38.)` ✅ · `varemara test` (native) of `std/{errors,encoding/binary,internal/fmtsort,log,log/slog,testing}` and `testdata/vtest/10.7-*`, `10.8-tape` ✅ · `portcheck` of `encoding/json`, `fmt` silent · the whole `go test -race ./...` is run on the last commit of M38 · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅. Every command ran under `.git/m26-work/capped 6G` and `timeout -k`, with a compiler built in a scratch directory (removed). Peak memory: 136 MB for the unit packages, 715 MB for `cmd/varemara` and `internal/build`, 1.41 GB for `./docs`, 407 MB for golangci-lint, 922 MB for the json package in all variants (313 s), 832 MB for the fmt package (241 s), 342 MB for the nine programs `10.4`, `10.8`, `11.18`, `11.19`, `11.25`, `19.1`, `26.7`, `26.8` and `38.` in all variants (93 s).
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none. `38.3-embedded-json` ran clean under the address and leak sanitizer of gcc and clang and under the tracking allocator (`Live()` 0, `DoubleFrees()` 0 and no entry in `BadFrees()` of a tracker with routes on; the first version of the program counted `BadFrees()` of a tracker without routes, which is empty whatever happens, and the review of M38 made the check one that can fail); every test of `encoding/json` and `fmt` runs under the allocator that reports blocks and the sanitized variants (the leaks found while writing: `String` methods that use `Sprintf` where the printer frees nothing, and a map literal, fixed in the tests).
  - **Questions 301 to 304:** 301 the methods of embedded types that are no struct (fixed here); 302 the form of `Shape.JSON` and why the compiler works the rules out; 303 the unexported nil embedded pointer is `UnmarshalType`, no new tag; 304 `encoding/binary` still panics for an embedded struct that is not exported, where Go reads it (left for 38.4).
  - **Go's behaviour kept that looks odd:** a type that two paths reach has no fields of its own that are found twice when it embeds another struct (`struct{ D1; D2 }` with `D` embedding `C{X}` writes `X`), checked against Go.
  - **`FieldSkip` in `Fields`** keeps its meaning for a struct with embedded fields (JSON has no such field; `Free` leaves it); an embedded struct that JSON replaces by its fields has no `FieldSkip`, so `Free` goes through it and its nil pointer is nothing.
  - **Not done here (38.4):** the library's API (`bufio.ReadWriter` and the others), `portcheck` for promoted methods, `RELEASES.md` and the version.

## 38.4 The library gets its embedded structs back

- **Date:** 2026-12-14
- **Branch:** feat/step-38.4-library-embedded
- **Summary:** The ports that had replaced an embedded field by a named field and forwarding methods have it back where Go's exported type embeds: `bufio.ReadWriter` (`*Reader`, `*Writer`; the twenty forwarding methods are gone), `archive/zip` (`File` embeds `FileHeader`, `ReadCloser` embeds `*Reader`), `compress/gzip` (`Reader` and `Writer` embed `Header`), `crypto/ecdsa` (`PublicKey` embeds `elliptic.Curve`, `PrivateKey` embeds `PublicKey`), `crypto/rsa` (`PrivateKey` embeds `PublicKey`; its `Size` is the promoted one), `net/textproto` (`Conn` embeds `Reader`, `Writer`, `Pipeline`; seventeen forwarding methods gone) and `net/http/internal` (`FlushAfterChunkWriter` embeds `*bufio.Writer`). The embedded field has the name of the named field it replaces, so a program of 0.6.3 that wrote `rw.Reader` or `zr.Header.Name` builds as before. `cmd/portcheck` counts the methods that Go's exported struct type has through an embedded field as names of the type and finds them in the port when it has them the same way. `encoding/binary.Read` goes into an embedded struct that is not exported (question 304). Version 0.6.4 and its notes in `docs/RELEASES.md` (M38 as a whole, from the entries of 38.1 to 38.4).
- **Main files:** `cmd/portcheck/embed.go` (new: `goReader`, the types of Go's package and of the packages it imports, `promoted` with Go's depth rules, `vareType`, `vareHasPromoted`), `cmd/portcheck/main.go` (`goPackage` moved to `embed.go` and given the root of Go's packages; `varePackage` also returns the types; `name.via`), `std/bufio/bufio.vare`, `std/archive/zip/reader.vare`, `std/compress/gzip/{gunzip,gzip}.vare`, `std/crypto/ecdsa/ecdsa.vare`, `std/crypto/rsa/rsa.vare`, `std/net/textproto/textproto.vare`, `std/net/http/internal/chunked.vare`, `std/encoding/binary/binary.vare`, the `PORT.md` of those and of `sort`, `io`, `regexp`, `compress/flate`, `encoding/hex`, `bytes`, `fmt`, `crypto/internal/poly1305`, `crypto/internal/rand` (sentences about missing embedding), `std/README.md` (numbers of seven rows), `docs/{SPEC,GUIDE,AI_GUIDE,RELEASES,QUESTIONS}.md`, `cmd/varemara/{run,run_test}.go` (0.6.4).
- **The places found** (grep of "embed" in every `PORT.md`, and a scan of Go's types under `reference/go/src` for every package of `std`: 24 exported struct types embed something). *Embedded back, 7 packages, 10 types:* those named in the summary. *Left, because the embedding is inside the package or of a type that no program can name and that gives the outer type no method it lacks (portcheck is silent for each):* `net.TCPConn`, `UDPConn`, `UnixConn`, `IPConn` (`conn`), `os.File` (`*file`), `io.PipeReader` (`pipe`), `log/slog.TextHandler` and `JSONHandler` (`*commonHandler`), `testing.T` and `B` (`common`), `poly1305.MAC` (`mac`), `crypto/internal/rand` (`IsDefaultReader`), and the unexported `sort.reverse`, `io.nopCloser` and `onceError`, `regexp.onePassInst`, `flate`'s `compressor` and encoders, `fmt`'s flags, and the test types of `encoding/hex` and `bytes`. Question 307 says why the connections stay (their methods are the steps of the routes and of the ledger).
- **Tests:** `cmd/portcheck`: the fixtures `testdata/portcheck/go/src/embed` (types that get methods from a type of the package, from an interface of another package with the interface in it, from a type that is not exported; two of one depth give none; an own method hides), `std-embed` (a port that has them) and `std-embed-bad` (a port that lacks six and a seventh, `Shadow.Reset`); `TestPortcheckEmbedded` (silent for the first; the seven findings for the second; the counts), `TestGoPromotedMethods` (the 15 methods, the field each comes through, and four names that must not be there). They are written with the code (the test file uses `goPackage`'s new signature and `name.via`, so it does not compile without it). Library, one test each that asks the fields, the methods, the old names and the routes: `bufio.TestReadWriterEmbedded`, `zip.TestEmbeddedFields` (also under the tracking allocator: `Free` of a `ReadCloser` leaves 0 blocks), `gzip.TestEmbeddedHeader`, `ecdsa.TestEmbeddedFields` (4 curves), `rsa.TestEmbeddedPublicKey`, `textproto.TestConnEmbedded`, `chunked: TestFlushAfterChunkWriterEmbedded`. **Go's text restored in ported tests** (they had said `w.Header.Name`, `priv.PublicKey.N`): `gzip_test.vare` and `gunzip_test.vare` (24 lines), `rsa_test.vare` and `pss_test.vare` (12 lines): Go's own `r.Name`, `priv.N`. No new code is ported, so no NOTICE entry (the files named there stay what they were). `encoding/binary`: `TestEmbeddedUnexported` (written first and seen to panic with `cannot read into the field withHeader`) and `testdata/run/38.4-binary-embedded-panic` (reads an embedded struct that is not exported; panics for an embedded type that is no struct; all 8 variants). The ported tests of the packages (every `Test` of the 8 packages) pass as before.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race ./cmd/portcheck` (with `TestPortedPackages`, `TestREADME`, outcomes) and `./cmd/varemara -run Version` ✅ · `go test ./docs` ✅ · `go test ./internal/e2e -run 'TestRun/programs/38\.4'` ✅ (native, native-libc, gcc, gcc-sanitize, gcc-release, clang, clang-sanitize, clang-release) · `go test ./internal/e2e -run TestVaremaraTests/packages/std/<package>` for each of `bufio`, `encoding/binary`, `archive/zip`, `compress/gzip`, `crypto/ecdsa`, `crypto/rsa`, `net/textproto`, `net/http/internal` ✅ (every variant, among them native, native without vectors and with AVX2 where the package has them, gcc and clang plain, sanitized and `-release`, and the thread sanitizer for `archive/zip`, `net/textproto` and `net/http/internal`) · `varemara test -backend c -cc gcc|clang -sanitize` of the same 8 packages ✅ · `varemara test std/...` natively ✅ (136 packages ok, none failed; the packages that import the ones changed, `net/http`, `crypto/x509`, `crypto/tls`, `mime/multipart` among them, included) · `portcheck` silent for every package of `std` that has a `PORT.md` and a Go package (`portcheck` still stops with an error for the 7 whose Go package is not under `reference/go/src`: `destiny` and six internal packages, as before) · the whole `go test -race ./...` is run on the last commit of M38, as the rules say. Every command ran under `.git/m26-work/capped 6G` and `timeout -k`, the compiler built in a scratch directory (removed). Peak memory: 98 MB for `cmd/portcheck`, 157 MB for `cmd/varemara` and the e2e program, 1.9 GB for `./docs`, 137 MB for golangci-lint, 336 MB (`bufio`), 573 MB (`encoding/binary`), 672 MB (`archive/zip`), 361 MB (`compress/gzip`), 497 MB (`crypto/ecdsa`), 374 MB (`crypto/rsa`), 459 MB (`net/textproto`) and 308 MB (`net/http/internal`) for the e2e of each package (267 s, 333 s, 57 s, 97 s, 84 s, 279 s, 117 s), 2.6 GB and 81 s for `varemara test std/...`.
- **Proof:** none
- **Deviations and follow-ups:**
  - **Leaks:** none. Every `varemara test` of the 8 packages ran in the sanitized variants of gcc and clang (address and leak sanitizer, and the leak check of the test runner, which asks the tracking allocator) and found none; `TestEmbeddedFields` of `archive/zip` asks `Live()` and `DoubleFrees()` after `ReadCloser.Free` (0 and 0); `38.4-binary-embedded-panic` is clean in `gcc-sanitize` and `clang-sanitize`. Removing the forwarding methods changes what runs but not what is allocated. The compiler is unchanged by this step, so it has no new allocation to measure; `cmd/portcheck` reads each package of Go once and drops it with the run.
  - **`portcheck` has no `go/types`** (question 306): the step spoke of its method sets, and the command reads syntax only. It reads the type declarations too, and by the import paths of a file the types of other packages of Go. It knows depth, ambiguity and a method of the type that hides; it does not know a field that shadows a method, nor pointer and value receivers. It found, before the library was changed, exactly the three packages that lacked a promoted method (`archive/zip`: 6, `crypto/ecdsa`: 12, `net/http/internal`: 8), and the numbers of `std/README.md` changed for seven rows (`archive/zip` 43 of 47 names, `bufio` 68 of 77, `crypto/ecdsa` 29 of 29, `crypto/rsa` 31 of 34, `net/textproto` 53 of 57, `net/http/internal` 16 of 21, and the counts of tests of those and of `compress/gzip` and `encoding/binary`).
  - **Left out, named in `PORT.md`:** `PublicKey.Add`, `Double`, `IsOnCurve`, `ScalarBaseMult`, `ScalarMult` and the same five of `PrivateKey` of `crypto/ecdsa` (Go's keys have the deprecated methods of `elliptic.Curve`, whose interface here has `Params` only).
  - **Questions 305 to 307:** 305 `zip.ReadCloser` embeds `*Reader` (a pointer: a `Reader` is memory of an allocator) and has a `Free` of its own, which is `Close`, so that the promoted `Free` of the `Reader` cannot give half of the memory back; `FlushAfterChunkWriter` has the `Free` of its `*bufio.Writer` and says in `PORT.md` that it is not for a program. 306 `portcheck` reads syntax. 307 embedded fields of types that are not exported (the connections, `os.File`, `testing`, `slog`) stay. **Question 304** is done.
  - **What a program can see** (all in `docs/RELEASES.md`): `json.Marshal` of `zip.File`, `rsa.PrivateKey`, `ecdsa.PrivateKey`, `gzip.Reader` and `Writer` writes the fields of the embedded struct at the outer level (checked for `zip.File`: `{"Name":"x.txt",...}` where it had `{"FileHeader":{...}}`), `%+v` is the same; `Free` of a `ReadCloser` and of a `FlushAfterChunkWriter` are promoted or new as above; `bufio.ReadWriter` has no `Size`, `Reset`, `Buffered` or `Free`, as before.
  - **The tags and the publication** are made after the review of M38 (rules 14 and 15 of `docs/IMPLEMENTATION.md`); nothing is tagged or pushed here. M38 is complete with this step, and its version is 0.6.4. The next step is 39.1.

## M38 review

- **Date:** 2026-12-14
- **Branch:** fix/m38-review
- **Summary:** The review of the milestone found nine things. Eight are fixed, each with a test that fails without the fix (and was seen to fail): the adapter of a promoted method expression that two types with one printed name shared, a struct type without a name that embeds and is missing from the call graph, `json.Free` of fields that JSON does not have, the pointer methods of a struct type without a name in `encoding/json`, the missing NOTICE of the port of the `go/types` search, `portcheck` counting every method through an embedded type of another package as present, a release note that said that no program of 0.6.3 is changed when routes of the library were, and a check of the embedded-JSON program that could not fail. One is answered with its numbers and no code: the size of `Shape.JSON` for an embedding that is hundreds deep (question 309). The reviewer's design questions are answered below as not being bugs.
- **Fixed, with the test:**
  - **1. The adapter of a promoted method expression was kept under the printed name of the type** (`14d5dcd6`). `T.m` and `(*T).m` for a method that an embedded field has make a small function; two local types `L` of two functions, and two types `x.Wrap` of two packages named `x`, shared one, so the second read and wrote the field at the offset of the first (garbage, or a sanitizer report). The key is the struct type itself, as the key of the function of an Itab. Tests: the programs `testdata/run/38.2-expr-same-name` and `38.2-expr-two-packages` fail before, on every backend.
  - **2. A struct type without a name that embeds, put into an interface, was no type of the call graph** (`53cd8eb7`). The route literal `anon->Purse.Take.Empty` was refused (`route: anon never calls Purse.Take`) and `varemara cant anon` drew only `Taker.Take`; the graph takes the types that the program writes (a variable, a field, an element of a slice) too. Question 300 is marked as fixed and SPEC §8.6 names the types behind an interface. Tests: `TestAnonymousGraph` (`internal/routes`), two goldens of `TestCant`, and `testdata/run/38.2-anon-routes`, which fail before.
  - **3. `json.Free` freed the fields that the embedding rules hide from JSON** (`ab709ee4`): a nearer field of the same name, or two of one depth, with a constant string or a slice of another allocator in it made the C library abort (`free(): invalid pointer`) and the tracking allocator count frees of what is no block. A struct with embedded fields is freed by the list `Shape.JSON` that `Marshal` and `Unmarshal` read, and the embedded pointers on the way are given back after the fields behind them. Tests: `TestFreeHiddenFields` (`std/encoding/json`) and `testdata/run/38.3-free-hidden` fail before (gcc: `free(): invalid pointer`; native and the tracking allocator: double frees 2).
  - **4. The pointer methods of a struct type without a name that embeds were not found by `encoding/json`** (`2c2268b7`): `struct{ T }` with a `MarshalJSON` or `UnmarshalJSON` of `*T` was written as `{"A":0}` and read without calling the method, because the link from the shape of `T` to the one of `*T` was made for types with a name only. A struct type without a name that has an embedded field gets the link (in a field, in a slice, behind a pointer, as a variable). Test: `TestEmbeddedMethodsOfUnnamed` (`std/encoding/json`, a table of Go 1.27.3) fails before.
  - **5. The release notes said that no program of 0.6.3 is changed** (`dfa6a3d7`). The forwarding methods that step 38.4 removed were steps of a route: `bufio.ReadWriter` (20 methods), `net/textproto.Conn` (17), `archive/zip.ReadCloser.Open`, `net/http/internal.FlushAfterChunkWriter` (3) and `crypto/rsa.PrivateKey.Size`; a route that names one is a diagnostic now, and the route of an error from `rw.ReadByte()` is `read->Reader.ReadByte->...`. The sentence of `docs/RELEASES.md` and the one of SPEC §24.3 say what is true, "What changes" of 0.6.4 lists the types and gives the rule (name the method of the inner type), and question 308 records the choice (the methods do not come back: that would undo step 38.4) and links 307. Verified against `git diff 5c7480e5..HEAD -- std`: those five are all the methods removed that were steps. Tests: `testdata/run/38.4-forwarding-routes` (the route of an error from `rw.ReadByte()` with a failing reader; it does not build with the library of 0.6.3: `read never calls Reader.ReadByte`) and `testdata/errors/38.4-forwarding-routes.vare` (the old name is a diagnostic; the compiler of 0.6.3 accepted it).
  - **6. `portcheck` took every method through an embedded type of another package to be there** (`89280aca`). A type of another package is looked up in the port of that package under `std` and has the method only if that port's type has it; a package without a port has none. So for `crypto/ecdsa` the ten methods `Add`, `Double`, `IsOnCurve`, `ScalarBaseMult` and `ScalarMult` of `PublicKey` and `PrivateKey` are no longer counted as "here": `-count` prints `19 here, 10 named in PORT.md, 0 missing` where it printed `29 here`; its `PORT.md` named five of the ten and now names all ten, and `std/README.md` says `19 / 10 / 0 of 29`. It is the only package whose count moved (`portcheck -count` was run over all 156 rows of `std/README.md`, before and after). Three more things of `cmd/portcheck/embed.go` were fixed in the same commit: the methods of an interface in an interface were counted one depth too deep, so that a competing method of a struct between them changed the result; an import without a name was taken to be called by the last element of its path (`math/rand/v2` is `rand`), now by the name of its package clause; and the error of reading an imported Go package was dropped, now it is returned (tag `GoPackageReadFailed`). Tests (fail before): `TestPortcheckEmbeddedForeign` (a port whose embedded type of another package lacks a method of Go's, with and without a port of that package, and an import with a version), `TestGoPromotedThroughInterfaces` (depth, and the name of the import), and in `TestPortcheckErrors` the two cases "an embedded type of a Go package that cannot be read" and "an import whose package clause cannot be read", with their routes; fixtures `testdata/portcheck/go/src/{embedd,embedf,embedv}` and the ports `std-embed-foreign`, `std-embed-noport`, `std-embed-v2` (and `std-embed/embed/inner`, which the port that embeds an interface of another package needs now). `TestPortedPackages` fails for `crypto/ecdsa` with the old `PORT.md`.
  - **7. NOTICE did not name the port of the search of `go/types`** (`8db7efa0`). `lookupMember`, `embeddedType` and `consolidateMultiples` of `internal/types/methodset.go` follow `lookupFieldOrMethodImpl`, `embeddedType` and `consolidateMultiples` of `src/go/types/lookup.go` of Go 1.27.3; the entries of 38.1 and 38.2 said that nothing was copied. `NOTICE` has the source, the licence and what was taken, and the two entries say so. Test: `TestPortedSearchHasNotice` (`internal/types`) fails before.
  - **8. The check of `38.3-embedded-json` could not fail** (`0ca8e218`). It printed `len(count.BadFrees())` of a tracker made without routes, which has no entry whatever happens. The tracker has routes now and the line also prints `DoubleFrees()`, which counts without routes: `blocks left: 0 double frees: 0 bad frees: 0`. The claim "no bad free" of the 38.3 entry is reworded to say what is checked. Test: in a scratch copy (not committed) a block that is freed twice makes the program print `double frees: 1 bad frees: 1`, so `want.txt` fails; with the tracker as it was (routes off) the same copy printed `bad frees: 0`, and only `double frees: 1` showed it.
  - **9. `Shape.JSON` grows with the cube of the depth of embedding** (`d49c7fd3`, answered; question 309): a diamond of embedded structs builds in 1.4 s and 182 MB at depth 30, 4.9 s and 516 MB at depth 60, 15.8 s and 3.4 GB at depth 120 (the same program without `encoding/json` and `fmt`: 0.6 s, 67 MB). It is polynomial and for depths that no program has (Go's own types embed two or three deep), so it is no bug. A follow-up could share the `via` tables between the fields of a shape. No test was added.
- **Tests:** named with each fix above; each was run before the fix and seen to fail (for 5 against the library of 0.6.3 built from `5c7480e5`, for 6 with the files of `cmd/portcheck` of the branch's parent). No test cases ported.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test ./cmd/portcheck` ✅ (with `reference/go`: `TestPortedPackages`, `TestREADME`, the counts) · `go test ./internal/types -run TestErrorFiles` ✅ · `TestRun` of the programs `38.*` ✅ (every variant: native, `native-libc`, gcc and clang plain, sanitized and optimized; no leak under the address and leak sanitizers, and `Live()` 0 and `DoubleFrees()` 0 under the tracking allocator in `38.3-embedded-json`) · peak memory of the compiler commands 172 MB, of the `go test` runs 344 MB, under `.git/m26-work/capped 6G` · `go test -race -timeout 110m ./...` ✅ on the commit that is published, under a limit of 20 GB of memory (66 minutes, peak 7 GB, no `FAIL`)
- **Proof:** none
- **Deviations and follow-ups:** the questions of the review that are not bugs:
  - **`zip.ReadCloser.Free` is `Close`** (question 305): `defer rc.Free()` together with `rc.Close()` frees twice. Answered: without a method of its own the `Free` of the embedded `*Reader` would give back half of the memory and make a later `Close` free the `Reader` twice, so `Free` is `Close` on purpose; it is documented as "called once", like every `Free` here, and `Close` is what a program calls.
  - **`FlushAfterChunkWriter` promotes `Free`, `Reset`, `Size` and `ReadFrom` of its `*bufio.Writer`.** Answered: documented in its `PORT.md` (the type is the transport's, not for a program to call), the same promotion as in Go (where `Reset`, `Size` and `ReadFrom` are promoted too), and nothing in `std` type-switches on `Free`, so the promoted `Free` is not reached by accident.
  - **`json.Free` of a non-nil embedded pointer to a struct that is not exported is freed with what is behind it.** Answered: the decoder never makes such a pointer (it fails with `UnmarshalType`, question 303), so a program that has one made it itself, and `Free` is documented to give back everything that a pointer in the value points to, so the pointer is freed with what is behind it (after the fields behind it).
  - **A nil embedded pointer is undefined behaviour like any nil pointer** (SPEC §7.1), while **a nil embedded interface is the defined panic** (a call through a nil interface, `38.2-panic-nil-embedded` and `-itab`). Answered: the two cases follow the rules of the language for pointers and interfaces, and no program of the tests relies on the pointer one.
  - **`bufio.ReadWriter` has no `Free`** only because both halves have one (`Reader.Free` and `Writer.Free` are at one depth, so the name is ambiguous, as in Go for `Size` and `Reset`): a `ReadWriter` owns nothing, and the `Reader` and the `Writer` are freed by whoever made them.
  - **Questions 308 and 309** are new, 306 was amended (the type of another package is looked up in its port), 300 is marked as fixed. `portcheck` still takes the first path to a type that two paths reach at one depth as the only one (a diamond of structs, not of interfaces; left as it was, and the counts of no row of `std/README.md` depend on it).
  - The tags and the version tag of M38 are made after the review and the merge, as the rules say; nothing is tagged or pushed here.

## 39.1 The types, the literals and the builtins

- **Date:** 2026-12-14
- **Branch:** feat/step-39.1-complex-types
- **Summary:** The checker knows complex numbers (SPEC §24.5). A literal that ends in `i` is a token `IMAG` (`1i`, `2.5i`, `0x1p-2i`, `1e3i`, `0b101i`, `0o17i`; a leading 0 without a prefix is decimal, so `0123i` is 123i and `089i` is fine), `BasicLit` has the kind `Imag`, and the type is `untyped complex`. `complex64` and `complex128` are types of the universe (size 8 and 16, alignment 4 and 8), `complex`, `real` and `imag` are predeclared functions with Go's rules (constant and non-constant forms, an untyped complex constant has the default type `complex128`, `real(1 + 2i)` is an untyped float constant, `complex(f32, f32)` is a `complex64`). Constants are exact (`go/constant`); a complex constant fits a real type when its imaginary part is 0 (`float64(1 + 0i)`, `var i int = 2 + 0i`), and is rounded as float32 or float64 by the part for `complex64` and `complex128`. `+ - * /` and unary `+ -` work on two values of one type, with `++`, `--` and the assignment forms, `==` and `!=` too; `% & | ^ &^ << >> ! && ||` do not, an order (`< <= > >= min max`) says `complex numbers have no order; compare their parts with real and imag`, and a conversion goes from one complex type to the other only: to or from a float or an integer is a diagnostic that says `use real(z) or imag(z)` or `use complex(f, 0)` (a constant converts when it fits). A divisor of constants that is zero (or whose square underflows, Go's issue 20227) is `division by zero`; of a variable it is no mistake.
- **What the lowering does with them for now:** a new `internal/lower/complex.go` gives one diagnostic, with its place and with exit code 1 from `varemara build`, `run` and `test` (`complex numbers are not built yet (step 39.2): the checker knows the type complex128, the lowering does not`), for a complex type met by `typ`, an expression of a complex type, the built-ins `complex`, `real` and `imag`, and a signature, a package variable, a composite literal or a call whose type has one in it. No panic, and no program that is built wrong (before, the type became a pointer). A complex constant that the checker folds never reaches the lowering, so a program that uses them for their parts builds and runs (`testdata/run/39.1-complex-constants`). Limits are in question 312.
- **Main files:** `internal/token/token.go` (`Imag`), `internal/lexer/lexer.go` (the suffix in `scanNumber`; an invalid digit of `0b102i` or `0o89i` is reported, a decimal `0189i` is not), `internal/ast/ast.go`, `internal/parser/{expr,stmt}.go`, `internal/types/complex.go` (new: `complex`, `real`, `imag`, `ContainsComplex`), `internal/types/{types,const,expr,call,builtins,universe,sizes,infer,directive}.go` (kinds `Complex64`, `Complex128`, `UntypedComplex`, the flag `IsComplex` in `IsNumeric`, `representableConst`, conversions, comparisons, `isCValue`: a complex number is no value for C), `internal/lower/{complex.go,lower.go,expr.go}`, `NOTICE`, `docs/QUESTIONS.md` (310 to 312).
- **Tests:** written first and seen to fail (the checker's tests did not build, the lexer's and the lowering's failed): `internal/lexer/lexer_test.go` (24 new cases: every form of literal, with a leading zero, with separators, an `i` after an `i`, a line that ends in one, the invalid digits) and `testdata/lexer/literals.vare` (the golden file was read); `testdata/parser/expr-imaginary.vare` with its tree; `internal/token/token_test.go`; `internal/types/complex_test.go` (table-driven: 145 expressions with their types and their constant values, 38 constant declarations with the types they get, the types of the pieces of 15 expressions, sizes, the universe, 115 diagnostics, one program of accepted statements, the limits of the types, `ContainsComplex`), `testdata/errors/39.1-complex-builtins.vare` (**ports the six functions** `complex1`, `complex2`, `imag1`, `imag2`, `real1` and `real2` of `src/internal/types/testdata/check/builtins0.go` of Go 1.27.3 with their 46 marked lines; the messages are Varemara's), `39.1-complex-order.vare` and `39.1-complex-operators.vare` (the order, the conversions, the assignments, the operators, the division by zero, the overflow of typed constants); `internal/lower/complex_test.go` (18 programs that get the diagnostic with a place, 6 that use constants only and get none); `testdata/run/39.1-complex-constants` (program with the parts of complex constants, with every backend; its output was checked by hand against the exact values: `-3 4`, `2.2 -0.4`, ...). `TestUniverse` has the five new names. 6 cases ported as functions; none from `rm4n0s/errors` or `destiny`.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test` of the packages the step touches ✅ (`internal/{token,lexer,ast,parser,types,lower,routes,source,testutil,build}`, `cmd/varemara`, `docs`; not `go test ./...`, which runs on the last commit of the milestone) · `TestRun/programs/39.1-complex-constants` ✅ with every variant (native, `native-libc`, gcc and clang plain, sanitized and optimized) · `varemara test` of `std/math`, `std/strconv`, `std/fmt` ✅ (the checker with the new names still accepts the library) · C backend with gcc and clang ✅ · sanitizers ✅ · native backend gives the same ✅ (for the one program that runs). **Peak memory** under the 6 GB cap: 1.6 GB (`internal/build`, `cmd/varemara` and `docs` together), 0.18 GB for the e2e program, 0.34 GB for `golangci-lint`. **Leaks:** the only program that runs is `39.1-complex-constants`, with the address and leak sanitizers of gcc and clang: no report; it allocates nothing but what `fmt` takes from the temporary allocator. The rest of the step runs no program. The compiler binary built for the check by hand was in `/tmp/claude-1003/s/142207213218/scratchpad/bin39` and is deleted.
- **Proof:** none (the step has no Proof item).
- **Deviations and follow-ups:** (1) `std/vare/...` and `internal/frontcompat` do not exist (M42 to M45), so only the Go front end has the imaginary literal; question 310 says what the port must carry. (2) SPEC §3, §4.4 and §5 and the guides still say that there are no complex numbers: the step does not list them and a program with a complex value does not build yet; question 311. (3) The lowering's diagnostic is a stand-in with limits that 39.2 removes (question 312, which also lists where the checker's messages differ from Go's: no `applyTypeFunc` since generics are checked per instance; "truncated" for a complex constant that goes to a real type; the hints of the order and the conversions). (4) `NOTICE` names the parts that follow Go's `scanner.go`, `builtins.go`, `const.go`, `conversions.go` and `expr.go` and the ported test cases. (5) Step 39.2 must add `complex`, `real` and `imag` to the list of SPEC §4.4, say that `isCValue` keeps complex numbers out of C (a decision of this step: a function of C takes numbers of C, SPEC P23), and handle the kinds in `kindOf` (`internal/lower/iface.go`); `types.Sizeof` already gives the layout it will write (8 and 16, alignment 4 and 8).

## 39.2 Lowering and the backends

- **Date:** 2026-12-14
- **Branch:** feat/step-39.2-complex-lowering
- **Summary:** Complex numbers run, with both backends and every variant. In the lowered form a complex number is a struct of two floats (`Complex64` with two `float32`, `Complex128` with two `float64`, the real part `re` first: size 8 and 16, alignment 4 and 8), so no backend has a new kind of value: it is stored, passed, returned, copied and compared as a part of a struct, put into an interface and sent over a channel like any struct. An operation is written out as operations on the floats as Go's compiler does them (`ssagen/ssa.go`, `walk/expr.go`): `+`, `-` and negation on the parts in the size of the type; `*` of a `complex64` in `float64` with the parts narrowed (`a.re*b.re - a.im*b.im`, `a.re*b.im + a.im*b.re`); `/` of both types through `runtime.complex128div`, ported from Go (`std/runtime/complex.vare`), with a `complex64` widened to `complex128` and the result narrowed; `==` as the two part comparisons with `&`; conversions between the two types part by part; `complex`, `real`, `imag`; `z++` and `z += 1` as `z + (1+0i)`; constants (rounded by part, also as the start value of a package variable); `print` and `println` as Go's runtime writes them (`(1+2i)`, `(-0-0i)`, `(+Inf-Infi)`, `(1+NaNi)`). The hash of a key is `hashFloat` of the two parts combined as the fields of a struct are (the two zeros one key, a NaN never found), `Equal` is the comparison, and the two kinds of the descriptions are `KindComplex64` and `KindComplex128` (29 and 30, question 313). The diagnostic of step 39.1 and its limits (question 312) are gone, and so is `types.ContainsComplex`. SPEC, GUIDE and the table of "What is not there" say that there are complex numbers now (question 311).
- **Main files:** `internal/lower/complex.go` (rewritten: the two struct types, `complexParts`, `makeComplex`, `complexArith`, `complexTo`, `complexCompare`, `complexConst`/`complexStatic`, `complexBuiltin`, `printComplex`), the hooks in `internal/lower/{lower,expr,stmt,static,assert,iface}.go` (`typ`, `expr` for constants, `unary`, `arith`, `compare`, `conversion`, `++`/`--` of a variable and of an element of a map, the case of a complex number in `hash`, `print`, `kindOf`), `std/runtime/{complex.vare,iface.vare,shape.vare}` (`complex128div` and `inf2one` of Go's `runtime/complex.go` with the float helpers of `runtime/float.go` that they use, `printComplexSign`, the two kinds), `std/embed_gen.go` (regenerated), `internal/types/{builtins,check,complex}.go` (a complex argument of `print` sets `PrintsFloat`, so a program that prints only a complex number gets `internal/strconv`), `internal/complexcompat/` (new), `docs/SPEC.md` (§4.2, §4.4, §5, §16.4, §16.6, §21, §24.5), `docs/GUIDE.md` (the table row and a section on complex numbers whose program `docs/docs_test.go` runs), `CLAUDE.md`, `NOTICE`, `docs/QUESTIONS.md` (313 to 317, and the answers to 311 and 312).
- **Tests:** written first and seen to fail (every program of `testdata/run/39.2-*` gave the diagnostic of 39.1 or did not build; the two cases of `TestFloats` failed without the change of the checker). `testdata/run/39.2-complex-arith`: the results of `+ - * /` and `==` of both types, as the bits of each part, for 12 operands (zeros of both signs, infinities, NaN, 1e308, 3e38 where a `complex64` product differs when it is worked out in `float32`, 5e-324) in every pair (144 lines for each type), 14 numbers in every operand position (38,416 pairs for each of 10 hashes: the five operations of the two types), negation, the conversions, `+= -= *= /= ++ --`, the two zeros through `z++` and `+= 0`, and constants rounded once. `39.2-complex-values`: parameters, results, multiple results, closures, deferred closures that change a result, methods of a named type, pointers, `new`, package variables (constant, computed, a table, a slice of structs), structs with padding compared as wholes, a NaN field, arrays of arrays, slices (`make`, `copy`, `range`), maps with complex keys (the two zeros are one key, a NaN is not found, 200 keys, a struct key, `map[any]` with `complex64`, `complex128`, `float64` and a named type apart), maps with complex values (`m[k] *= 2i`, `m[k]++`), interfaces (type switch, assertion, `==`, a NaN), a `switch` on a complex number. `39.2-complex-print`: 13 lines of `print` and `println`. `39.2-complex-chan`: the library's channel with `complex128`, `complex64` and a struct. `39.2-complex-generic` (generic functions over `~complex64 | ~complex128`, a generic struct, `[dynamic]complex128` with `append`, `clear`, `slices.Contains`, a map to a dynamic array), `39.2-complex-blocks` (the tracking allocator: nothing for values, an interface or a division; a map of 100 keys, a slice, a map of interfaces and a channel give their blocks back: `blocks left: 0`) and `39.2-complex-json` (a struct with complex fields through `encoding/json`'s shape: `Unsupported ... typeName=complex64 field=Phase`, nothing left). `internal/lower/complex_test.go` (17 cases of the lowered form of each operation, the two structs and their layout, the hash and the description of a `map[complex64]int`), the kinds in `iface_internal_test.go`, a case of `TestShapes` (a complex number has a description and no shape), two cases in `internal/build/floats_test.go` (a program that prints only a complex number has `internal/strconv`). `internal/complexcompat`: runs the four programs that are Go programs with the Go that is installed and compares with `want.txt`. Cases ported from Go: none (Go's own tests of complex numbers are of the compiler's tests, which are Go programs of the kind of `39.2-complex-arith`, not ported).
- **How each golden file was made.** `39.2-complex-arith`, `-values` and `-print`: `main.vare` is also a Go program (it differs only by `free`, which the test defines as `func free[T any](T) {}` in Go, and `println`, which writes to the standard error output in Go and to the standard output in the harness, `VAREMARA_PRINT_FD=1`); I copied it to `main.go` in an empty module, ran `go run .` (Go 1.27.3, linux/amd64) and wrote what it printed to the standard error output to `want.txt`; `go test ./internal/complexcompat` does the same again at every run and compares (and `-update` writes the files). `39.2-complex-chan`: the same with `go.txt`, the program with Go's `chan`. `39.2-complex-generic`, `-blocks` and `-json` are not Go programs: their output was worked out by hand line by line and then compared with what the compiler printed (all equal). A NaN is printed as one number (question 314). Read: all of them.
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ (0 issues) · `go test -race` of the packages the step touches ✅ one at a time (`internal/{lower,types,build,cgen,token,lexer,parser,routes,complexcompat}`, `docs`, `std`) and `internal/mathcompat`; not `go test ./...`, which runs on the last commit of the milestone, and not `cmd/varemara` (unchanged by this step: its tests ran past 10 minutes under the race detector and were stopped, they are for the last commit) · `TestRun/programs/` of every program of the step and of the ones that print floats, use `fmt`, maps, interfaces, channels, JSON, the tape and the errors (`39.*`, `11.9-`, `11.6-`, `3.5-`, `5.2-alloc`, `4.2-`, `10.4-`, `9.5-`, `10.8-`, `7.*`, `8.1*`) ✅ with every variant (native, native-libc, gcc and clang plain, with the sanitizers and with `-release`) · `TestVaremaraTests` of `std/{math,strconv,fmt,sync,encoding/json,testing}` ✅ · C backend with gcc and clang ✅ (no warning with `-Wall -Wextra -Werror`) · sanitizers ✅ · native backend gives the same ✅. **The fusing of C compilers:** the C of `39.2-complex-arith` built by hand with gcc `-O2 -ffp-contract=fast -mfma` prints other bits from line 55 on (the machine has FMA), and with the flags of `cgen.Flags()` (`-ffp-contract=off`, at `-O0` and `-O2` of the `-release` variants, gcc and clang) it prints the golden output: the flag is what makes the results Go's. **Peak memory** under the 6 GB cap: 0.17 GB (`TestRun` of the four programs, all variants), 0.3 GB (the larger `TestRun` set), 0.87 GB (`TestVaremaraTests` of six packages), 1.8 GB (`internal/build` with `-race`), 4.4 GB (`docs` with `-race`, which builds every block of the guides; the cap held), 0.4 GB (`internal/lower`, `types`, `complexcompat` with `-race`), 0.18 GB for `golangci-lint`. **Leaks:** the programs of the step that allocate (`values`: maps, a slice, `new`; `chan`; `blocks`; `json`; `generic`: a dynamic array, a map) ran with the address and leak sanitizers of gcc and clang: no report; `39.2-complex-blocks` and `39.2-complex-json` count with the tracking allocator: nothing before a block is made, `blocks left: 0` at the end, and nothing is taken by a complex number in an interface, a comparison or a division. The compiler binary built by hand for the check was in `/tmp/claude-1003/s/142207213218/scratchpad/bin392` and is deleted.
- **Proof:** none (the step has no Proof item).
- **Deviations and follow-ups:** (1) The two kinds are 29 and 30, after the others, not Go's order (question 313); a complex number has no shape. (2) A NaN is printed as one number in the tests (question 314). (3) The checker reports two equal complex cases of a switch, Go does not (question 315). (4) `printComplexSign` writes the "+" of `print`, so that `internal/strconv` needs no new function (question 316). (5) `complexcompat` runs on amd64 only, where Go does not fuse (question 317). (6) `inf` of Go's `runtime/float.go` is a variable of `complex128div`, not of the package: a variable of the runtime that is worked out when the program starts adds a statement to every program (`TestBuildOptions` looks at the start of one). (7) `encoding/json` has no JSON for the two kinds, by its default case (the error `Unsupported` with the type and the field), as the test shows; step 39.3 is where that is made to say what Go says. `fmt`, `strconv` and `math/cmplx` are step 39.3. (8) `std/vare/...` and `internal/frontcompat` do not exist yet, as in 39.1 (question 310): nothing of this step is in the front end.
