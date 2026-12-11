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
