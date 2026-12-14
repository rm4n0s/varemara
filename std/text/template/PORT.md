# `text/template`, ported

Source: Go 1.27.3, `reference/go/src/text/template` (`doc.go`, `exec.go`, `funcs.go`, `helper.go`, `option.go` and `template.go`, and the tests `exec_test.go` and `multi_test.go` with their `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package of data-driven templates: `Parse` reads a text with actions in `{{ }}`, `Execute` writes it with the fields, methods, functions and pipelines that the actions name, all found by `reflect` (the package of milestone M40) while the template runs. All of it is here (step 41.1) but the three things below, which need what the language has not: panics that are recovered, channels and iterator functions. `html/template` (step 41.2) is built on this package and the parser of `text/template/parse` (ported in the same step). The files are Go's, in Go's order, with Go's names and comments.

`go run ./cmd/portcheck text/template` prints nothing for this package.

## Changed

The conventions of `std/README.md` first: the allocator is the last parameter, an error is `cant` with a tag, and a function with `...` has a second function with the suffix `In`. Beyond them:

| Go | Here | Why |
|---|---|---|
| `func New(name string) *Template` | `New(name string, a mem.Allocator = context.allocator) *Template` | new memory. The template, the templates that are associated with it, their trees, their names, the copies of their functions and everything that a parse makes are blocks of one arena over `a`, which `Template.Free` gives back at once. There is no function that frees one template of the set |
| `func (t *Template) Free()` | added | the arena above. A `Template` that is not made by `New` (a variable of the program) gets its arena from the allocator of the context when it is first used, and `Free` gives that back too |
| `func (t *Template) Clone() (*Template, error)` | `Clone(a mem.Allocator = context.allocator) *Template` | new memory, with an arena of its own. The trees are copied (Go's `Clone` shares them, and the collector keeps them alive); the functions are copied into the new arena. A clone has no error: Go's error cannot happen for a template that has its set |
| `func (t *Template) AddParseTree(name string, tree *parse.Tree) (*Template, error)` | `AddParseTree(name, tree) *Template` | the tree is copied into the arena of the template: the caller keeps its own, and its allocator is its own. Go's error is only the one of `Clone`, which cannot happen |
| `func (t *Template) Templates() []*Template` | `Templates(a mem.Allocator = context.allocator) []*Template` | the slice is new memory; the templates in it are the template's |
| `func (t *Template) DefinedTemplates() string` | `DefinedTemplates(a mem.Allocator = context.allocator) string` | new memory |
| `func (t *Template) Parse(text string) (*Template, error)` | `Parse(text string) *Template cant` | the error is a tag, below. What a parse made stays in the arena of the template until `Free`, also when it failed |
| `func (t *Template) Execute(wr io.Writer, data any) error`, `ExecuteTemplate(wr, name, data)` | `... cant Exec` | the error is the tag `Exec` for an error of the evaluation. An error of the writer is passed on as it is, with its own tag |
| `type FuncMap map[string]any` | the same, and the function is held as a copy | a function value is a pointer to a variable of the function that made it, so `Funcs` copies each function value into the arena of the template (`copyFunc`): the map that was passed need not outlive the call. A closure that captured variables must keep them alive itself: the copy is of the function value, not of what it captured (QUESTIONS 377) |
| `Funcs` panics if the name is no identifier, the value is no function, or the function has no right result signature | the same | the check is `goodName` and `goodFunc`, both Go's. A function is good when it has exactly one result (it can be `cant`: Go's second result of the type `error` is the `cant` of a function here); one with none or with two results is refused with the text of Go's panic, "function %s has %d return values; should be 1" |
| the builtins `and`, `or`, `not`, `len`, `index`, `slice`, `html`, `js`, `print`, `printf`, `println`, `urlquery`, `call`, `eq`, `ge`, `gt`, `le`, `lt`, `ne` | the same names and results, held in the common structure and not in a variable of the package | a package has no variable that starts with a call that makes a map. The comparison builtins use `reflect.Value.Equal`; `print`, `printf` and `println` use `fmt.Sprint`, `Sprintf` and `Sprintln` with the allocator of the execution |
| a function, a method or a field of the data returns a new string, slice or map | the result is memory of the arena of the execution | an execution has an arena of its own, which `Execute` destroys before it returns. The functions and methods that the template calls run with it as the allocator of the context (`context.allocator`), so a function that allocates need not name an allocator and leaves nothing |
| a function of the template whose last parameter is a `mem.Allocator` | the last argument may be left out in the template: the call is given the allocator of the execution | the parameter has no meaning to the template. Rule: when the number of the arguments of the call is one less than the parameters and the last parameter has the type `mem.Allocator`, the arena of the execution is passed there (`evalCall`, `fillAllocator`). A function that is variadic is not filled. The library's functions are therefore usable as they are: `FuncMap{"upper": strings.ToUpper}` |
| `Execute` writes with `wr.Write` | the writer runs with the allocator of the caller of `Execute`, not the arena of the execution | what the writer keeps (a `bytes.Buffer` that grows) must outlive the execution. `printValue` formats in a scratch arena of its own and writes the text |
| the output of a value: `fmt.Fprint(wr, ...)` with the value of `printableValue` | `printValue` writes `fmt.SprintIn(scratch, ...)` | a value is printed by `fmt` as Go does, with `Error` and `String` methods of the value used when the type has them, and a pointer to an indirect value followed once |
| a map that is ranged over is sorted by its keys | the same, through `internal/fmtsort` | the order is the one of Go: ints, strings, floats, bools, pointers by address and so on (QUESTIONS 382) |
| `range` over an integer, an array, a slice, a map; over a channel; over a function (`iter.Seq`, `iter.Seq2`) | an integer, an array, a slice, a dynamic array and a map; a channel and a function are an error of the tag `Exec` ("range can't iterate over ...") | there is no channel value in `reflect` and no iterator (SPEC §24.6, QUESTIONS 383); `{{range $i := 5}}`, `{{break}}` and `{{continue}}` work |
| `break` and `continue` are panics of `walkBreak` and `walkContinue`, recovered by `walkRange` | `walk` returns a `flow` code (`flowNone`, `flowBreak`, `flowContinue`), which `walkRange` reads | there is no `recover`: the values that were thrown are the results of the functions (QUESTIONS 376) |
| a failing function is called by `safeCall`, which recovers a panic and turns it into an error | `safeCall` calls with `Value.Call` and returns the failure of the callee | a panic is the end of the program (SPEC P14); a `cant` function that fails is the error of the execution, with the tag of the callee as `cause`. A function that panics ends the program, as in any code |
| the `nil` value of a pointer: `{{.}}` of a nil `*T` with a `String` method calls the method with the nil receiver (it panics if the method dereferences) | it prints `<nil>` and does not call the method | a call through the nil pointer is a fault of the memory (exit code 139, QUESTIONS 361). Go avoids it with its recover |
| a value of a type that has a method `Error() string` is an error that the template prints as text | a value that has `Error` or `String` is printed through it, as `fmt` does; the type is not the type `error` of the language (the tag) | an error here is a tag, not an interface (SPEC §9); a type that has an `Error` method is a type that has a method of that name (QUESTIONS 385) |
| `maxExecDepth = 100000` templates within templates | the same, and a new limit of 3000 nodes walked inside one another (`maxWalkDepth`): the error "exceeded maximum template depth (3000)" | Go's stack grows to a gigabyte and a thread here has 8 MB. Measured: a template that invokes itself uses up the stack at about 16000 levels on every backend, and 4000 under the address sanitizer's fake stacks; `walk` counts its nesting and the limit is under both (QUESTIONS 384) |
| the funcs of a call with an `any` result: `(any, error)` | `any` and `cant` | |
| `func Must(t *Template, err error) *Template` | the same | a call that can fail cannot be an argument, as it is in Go; the use is `t, err := template.New("x").Parse(text)` and then `t = template.Must(t, err)`. It panics with the text of the error |
| `ParseFiles(filenames ...string)`, `ParseGlob(pattern string)`, `ParseFS(fsys fs.FS, patterns ...string)` and the methods of `Template` of those names | `ParseFiles(...) *Template cant`, `ParseFilesIn(a, ...)`, `ParseGlob(pattern, a = context.allocator) *Template cant`, `ParseFS(...)`, `ParseFSIn(a, ...)` | the allocator rules above. A template that these functions made and that fails is given back (`Free`) before they return; the method of an existing template leaves its parts in its arena |
| `HTMLEscape(w io.Writer, b []byte)`, `HTMLEscapeString(s string) string`, `HTMLEscaper(args ...any) string`, and the three of `JS` and `URLQuery` | `HTMLEscapeString(s, a = context.allocator)` and `JSEscapeString(s, a = ...)`; `HTMLEscaper(args...)` and `HTMLEscaperIn(a, args...)`, `JSEscaper`, `JSEscaperIn`, `URLQueryEscaper` and `URLQueryEscaperIn`; `HTMLEscape` and `JSEscape` as they are | new memory. The escapes of the writers are constants written with `io.WriteString`; an error of the writer is dropped, as Go's |
| `Option(opt ...string) *Template` panics on a bad option | the same | |
| `ExecError` and its type | a tag | below |
| `template.IsTrue(val any) (truth, ok bool)` | the same | the kinds `Error`, `Tag` and `Place` are true when they are not nil; the others as Go's |

## Left out

| What | Why |
|---|---|
| `ExecError`, `ExecError.Error`, `ExecError.Unwrap` | the type is the tag `Exec` of `Template.Execute` and `Template.ExecuteTemplate`; `Name`, `Err` are the metadata `name`, `location`, `line`, `text` and `cause` (below). There is no wrapping: the cause is the tag of the failing function |
| `range` over a channel, over `iter.Seq` and `iter.Seq2`, and the checks of Go's `walkRange` for them | no channels and no iterators in `reflect` (above) |
| `safeCall`'s recover, and the recover of `Execute` (`errRecover`): a panic of a function or a method becomes an error | there is no `recover` (SPEC P14): the panic ends the program. A function that can fail is `cant`, and its failure is the error of the execution |
| the wasm value of `initMaxExecDepth` (`10000` on `wasm`) | the one value is kept, 100000 |
| 16 rows of `execTests` | the 11 of `range iter.Seq` and `range iter.Seq2` and the 2 of `range count` and `range nil count` (the functions that they range over are iterators); the 3 of `W{888}.Error()`, `&W{999}.Error()` and `(*W)(nil).Error()` (a type that has an `Error() string` method is an error to `fmt` in Go; here it is a type with a method that has that name, QUESTIONS 385). 457 rows of 473 are ported |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `fmt.Errorf` of `parse`, the panic of `Tree.errorf` | `Template.Parse` passes on the tag `Syntax` of `Tree.Parse` (route `Template.Parse` ... `parse.Tree.Parse.Syntax`) | `name`, `line`, `text` (as `text/template/parse`) |
| `ExecError`, made by `state.errorf` | `Template.Execute.Exec` (route `Template.execute->state.walk->...->state.errorf->state.errorfCause.Exec` inside) | `name`: the name of the template, `location`: Go's `name:line:col`, `line`, `text`: Go's whole message (`template: name:line:col: executing "name" at <ctx>: message`), and `cause`: the tag of the function or method that failed when it was the cause |
| `ExecError` of `ExecuteTemplate` for a template that does not exist (`no template %q associated with template %q`) | `Template.ExecuteTemplate.Exec` | `name`, `text` |
| an error of `wr.Write`, passed on by `Execute` | the writer's own tag, as it is | the writer's |
| `fmt.Errorf` of the builtins (`index`, `slice`, `len`, `call`, `eq`, ...: `index of untyped nil`, `error calling index: ...`, `incompatible types for comparison`) | the tag `Failed` of the function that failed (`index->failed.Failed`), which the execution reports as `Exec` with `cause` set to `Failed` | `text`: Go's text |
| the error that a function of `FuncMap` returns | the failure of the callee; its tag is `cause` of the `Exec` error | the metadata of the callee is not copied: `cause` is the tag only |
| `errors.New("no files named in call to ParseFiles")` | `parseFiles.NoFiles` (reached by `ParseFiles`) | |
| `fmt.Errorf("template: pattern matches no files: %#q", pattern)` | `ParseGlob->parseGlob.NoMatch` and `ParseFS->parseFS.NoMatch` | `pattern` |
| an error of `os.ReadFile`, `fs.ReadFile`, `filepath.Glob` or `fs.Glob` | passed on with its own tag | |
| `panic` of `Must`, `Funcs` and `Option` | `panic`, with Go's text | |

The message of an error here is a constant (SPEC §9.1): "template: execution failed", "template: syntax error", "template function failed". Go's message is the metadata `text`. `Template.Execute` is the only function that a program can name the tag `Exec` of: the evaluation fails with the tag of `errorf` inside, which holds memory of the execution, and `Execute` makes the error again from the three values, in the memory of the caller, before it destroys the arena (`TestExecuteTags`, `TestInnerExecuteRoute`).

## Memory

Go's code never frees. Every function was read for what it allocates.

- `New(name, a)` allocates the arena over `a` and the template in it. `Template.New(name)`, `Funcs`, `Delims`, `Option`, `Parse`, `ParseFiles`, `ParseGlob`, `ParseFS`, `AddParseTree`, `Lookup` and the parse of a `define` allocate in the arena of the template, which `Free` destroys with everything that the set holds: templates, trees, strings, the copies of the functions. A function that fails leaves what it made there. `Free` of a template that is nil or has been freed does nothing.
- `Clone(a)` allocates an arena of its own over `a`: the trees, the functions and the names are copied into it, so the original may be freed first (`TestCopyOutlivesTheOriginal` of the parser, `TestAddParseTreeCopies`).
- `ParseFilesIn(a, ...)`, `ParseGlob(pattern, a)` and `ParseFSIn(a, ...)` allocate like `New`; a failure frees the template that they made. What they read (the file's bytes, the list of names) is released before they return.
- `Templates(a)` allocates the slice: the caller frees it with `free(s, a)`, and not the templates. `DefinedTemplates(a)` allocates its string: `strings.Free(s, a)`.
- `Execute` and `ExecuteTemplate` make two arenas, one for the execution (values, results of functions and methods, copies of arguments) and a small one for formatting, and destroy both before they return, on every way out (`defer`). The data is the caller's: the execution reads it and never keeps it. The writer runs with the allocator that the caller had. The error is memory of the caller's allocator, which the caller frees as it frees any error.
- `HTMLEscapeString(s, a)`, `JSEscapeString(s, a)`, `HTMLEscaperIn(a, ...)`, `JSEscaperIn(a, ...)` and `URLQueryEscaperIn(a, ...)` allocate: `strings.Free(r, a)`; their short forms use `context.allocator`. `HTMLEscape(w, b)` and `JSEscape(w, b)` allocate nothing.
- `Template.Name` does not allocate: it returns the string that the arena of the template holds. `Lookup` and `IsTrue` do not allocate either; `Delims`, `Option` and `Funcs` copy what they are given into the arena of the template.
- The tests run under the tracking allocator: `TestMemory` checks `Live()` and `DoubleFrees()` after a parse, executions, one that fails, a clone and the frees; every other test frees what it makes. The sanitizers of the e2e variants (address and leak) find none.

## SIMD

Every function whose work is a loop over bytes: `HTMLEscape` and `HTMLEscapeString` (a scan for the five bytes `"`, `&`, `'`, `<`, `>` and the NUL byte, with a write of the run in between), `JSEscape` and `JSEscapeString` (a scan for the bytes that are escaped: quotes, `\`, `<`, `>`, `&`, `=`, and the control and the non-printable code points), and `URLQueryEscaper` (`url.QueryEscape`, which has its own version). These are loops over bytes that look for a few values and copy the rest: the candidates for M25 and the first the ones of `HTMLEscape` and `JSEscape`. The lexer of `text/template/parse` has the other scans (its `PORT.md`). The evaluation itself (the walk of the tree, the lookup of a field, the calls through `reflect`) is a tree walk and has no loop over bytes or numbers. Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `exec_test.go` | 28 | 24 (`TestExecute`, `TestDelims`, `TestExecuteError`, `TestExecError`, `TestJSEscaping`, `TestTree`, `TestExecuteOnNewTemplate`, `TestMessageForExecuteEmpty`, `TestFinalForPrintf`, `TestComparison`, `TestMissingMapKey`, `TestUnterminatedStringError`, `TestExecuteGivesExecError`, `TestGoodFuncNames`, `TestIsTrue`, `TestBlock`, `TestEvalFieldErrors`, `TestMaxExecDepth`, `TestAddrOfIndex`, `TestInterfaceValues`, `TestFunctionCheckDuringCall`, `TestIssue31810`, `TestIssue48215` and `TestIssue39807`) | `TestBadFuncNames` (a panic that is recovered), `TestExecError_CustomError` (an `ExecError` wraps a custom error: the tag `Exec` with `cause` instead, tested by `TestFunctionFailure`), `TestExecutePanicDuringCall` (the panics of the functions that are called are recovered in Go; its one case that is no panic, a method called on a nil interface, is `TestExecuteErrorsDuringCall`), `TestIssue43065` (a send-only channel) |
| `multi_test.go` | 18 | 18 | |
| `link_test.go` | 1 | 0 | `TestLinkerGC`: it builds a program with `go build` and looks at its symbols |
| `example_test.go`, `examplefunc_test.go`, `examplefiles_test.go` | 8 examples | 0 | the examples print through `os.Stdout`, are named in `// Output:` comments, and some use `strings.Title`, `os.MkdirTemp` and the directory of the process; the use of the package is in `docs/GUIDE.md` (a compiled block) and the cases that they show are in the tests above |

`TestIssue39807` is Go's test of a data race between two executions of one template. It is a test with threads here (`thread`), and the package has a file `tsan`: the variant under the thread sanitizer must be silent. The functions and the types of `exec_test.go` (`T`, `U`, `V`, `W`, `S`, the methods `Method0` to `Method3`, `MAdd`, `MyError`, ...) are Go's; the changes of the port are:

- the methods of a type are in the program when the type is put into an interface (`tVal` is passed as `any`), so no test needs more than Go's does;
- a method that returns `(bool, error)` in Go is `bool cant MyErr` (`T.MyError`);
- the error of an execution is read as `err.String("text")` and compared with the message that Go's test expects;
- `bytes.Buffer`, `strings.Builder` and `io.Discard` are the writers; the failing writer is `ErrorWriter`, whose `Write` fails with the tag `AlwaysFail`.

Added, in `exec_test.vare` (1) and `varemara_test.vare` (17): the tags with their routes and metadata for `Execute`, `ExecuteTemplate`, a failing function and a failing builtin (`TestExecuteTags`, `TestFunctionFailure`, `TestBuiltinFailure`, `TestInnerExecuteRoute`), the tags of `ParseFiles`, `ParseGlob` and `ParseFS` (`TestParseHelperTags`), the memory of a parse, an execution, a clone and a free under the tracking allocator (`TestMemory`, `TestFuncsOutliveTheirMap`, `TestAddParseTreeCopies`, `TestFunctionsAllocateFromTheExecution`), the allocator rule (`TestAllocatorParameter`), methods found by their names (`TestMethodsByName`), the kinds that `range` takes (`TestRangeKinds`), templates that are malformed, huge and too deep (`TestMalformedTemplates`, `TestHugeInput`, `TestLimits`), the options and the delimiters (`TestOptionAndDelims`), the nil interface of `TestExecutePanicDuringCall` (`TestExecuteErrorsDuringCall`) and several executions of one template in several threads (`TestParallelExecute`). 60 tests in all, and 22 in `text/template/parse`.
