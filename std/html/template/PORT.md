# `html/template`, ported

Source: Go 1.27.3, `reference/go/src/html/template` (`attr.go`, `attr_string.go`, `content.go`, `context.go`, `css.go`, `delim_string.go`, `doc.go`, `element_string.go`, `error.go`, `escape.go`, `html.go`, `js.go`, `jsctx_string.go`, `state_string.go`, `template.go`, `transition.go`, `url.go` and `urlpart_string.go`, and the tests `clone_test.go`, `content_test.go`, `css_test.go`, `escape_test.go`, `exec_test.go`, `html_test.go`, `js_test.go`, `multi_test.go`, `template_test.go`, `transition_test.go` and `url_test.go` with their `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package that parses a template as `text/template` does, and then escapes it by context: it follows the HTML, the attributes, the URLs, the CSS and the JavaScript that the text of the template writes, and puts the escaper that fits the place of each action into its pipeline, so that what a program gives to a template cannot become markup or code. All of it is here (step 41.2) but the type `Error`, which is a tag, and the examples. The package is built on `text/template` and `text/template/parse` (step 41.1). The files are Go's, in Go's order, with Go's names and comments; `memory.vare` is the one file that Go does not have.

`go run ./cmd/portcheck html/template` prints nothing for this package.

## Changed

The conventions of `std/README.md` first: the allocator is the last parameter, an error is `cant` with a tag, and a function with `...` has a second function with the suffix `In`. Beyond them:

| Go | Here | Why |
|---|---|---|
| `func New(name string) *Template` | `New(name string, a mem.Allocator = context.allocator) *Template` | new memory. A set of templates is memory of the arena of the name space (the `Template`s, the sets, the escaper and everything that escaping makes) and of the memory of the text templates (an arena, and one for the trees of each parse, see the `PORT.md` of `text/template`), all over `a`. `Template.Free` gives them back at once. There is no function that frees one template of a set |
| `func (t *Template) Free()` | added | the memory above. It does nothing for a nil template and for one that `Template.New` replaced: that one is a block of the set that replaced it, which holds its name and nothing else, so its `Free` is made before the `Free` of the set (after it, the replaced template is freed memory, as every template of the set). The template is not used afterwards, and `Free` is called exactly once per set: the `Template` that `New`, `Clone` and the parse functions return is memory of the arena that it destroys, so a second `Free` is a use after free (the review of M41 found that a guard written into the arena that was destroyed next hid it). A nil template and a variable of the program that has no name space do nothing, as often as `Free` is called |
| `func (t *Template) Parse(text string) (*Template, error)` | `Parse(text string) *Template cant` | the error is a tag, below. What a parse made is memory of the template until `Free`, also when it failed, so a program holds the template and defers its `Free` before it calls `Parse`: the chain `template.New(n).Parse(text)` loses the template when `Parse` fails |
| `AddParseTree(name, tree) (*Template, error)`, `Clone() (*Template, error)`, `ParseFiles`, `ParseGlob` and `ParseFS` (function and method) | `... *Template cant`; `Clone(a mem.Allocator = context.allocator)`, `ParseFilesIn(a, ...)`, `ParseGlob(pattern, a = context.allocator)`, `ParseFSIn(a, ...)` | the allocator rules above. `AddParseTree` copies the tree into the memory of the template (the caller keeps its own); `Clone` makes a set of its own with the trees copied (Go shares them), so the original and the clone are freed in any order. A function that makes a template and fails gives it back |
| `Execute(wr io.Writer, data any) error`, `ExecuteTemplate(wr, name, data) error` | `... cant` | the tags `Escape`, `Incomplete`, `Undefined` of escaping the template, and what `text/template` fails with (`Exec`, the tag of the writer) |
| `func (t *Template) Templates() []*Template` | `Templates(a mem.Allocator = context.allocator) []*Template` | the slice is new memory, which the caller frees with `free(s, a)`; the templates in it are the set's |
| `func (t *Template) DefinedTemplates() string` | `DefinedTemplates(a mem.Allocator = context.allocator) string` | new memory |
| `func Must(t *Template, err error) *Template` | the same | a call that can fail cannot be an argument: the use is `t, err := template.New("x").Parse(text)` and then `t = template.Must(t, err)`. It panics with the text of the error |
| `func HTMLEscapeString(s string) string`, `JSEscapeString` | `HTMLEscapeString(s, a = context.allocator)`, `JSEscapeString(s, a = ...)` | new memory |
| `func HTMLEscaper(args ...any) string`, `JSEscaper`, `URLQueryEscaper` | the same, and `HTMLEscaperIn(a, args...)`, `JSEscaperIn`, `URLQueryEscaperIn` | new memory; the forwarders of what `text/template` has |
| `HTMLEscape(w io.Writer, b []byte)`, `JSEscape` | the same | nothing is made |
| `type FuncMap = template.FuncMap` | the same | `Funcs` copies each function into the memory of the template (QUESTIONS 377) |
| `type Error struct` and its method `Error() string` | the tag `Escape`, below; the struct is the unexported `escError` | an error is a tag here. The struct stays inside the package, as the field `err` of a context, in the memory of the name space, and the tag carries its fields as metadata |
| `type ErrorCode int` and the constants `OK`, `ErrAmbigContext`, ..., `ErrJSTemplate` | the same | the metadata `code` of the tag `Escape` is the number |
| `type context struct` (unexported) | `type ctx struct` | `context` is the implicit context of a function here and no name for a type. Its method `String` takes the allocator last, as the library's do |
| `var funcMap = template.FuncMap{...}`, the escapers `htmlEscaper`, `attrEscaper`, `cssEscaper`, `jsValEscaper` ... | the same | the escapers allocate from `context.allocator`, which in a template execution is the arena of that execution, and give nothing back one by one: the functions that a template calls run with that arena (QUESTIONS 378). A test that calls one directly sets `context.allocator` to `context.temp` |
| the `escaper`, its maps and the contexts: garbage of a GC'd program | memory of the arena of the name space | `escapeTemplate` makes the allocator of the context that arena while it works, so every map, context, string and edit that escaping makes lives as long as the set. Escaping happens once for each template of a set (`escapeErr`), so the garbage is bounded by the size of the templates; `Free` gives it all back |
| `context.jsBraceDepth` appended with `append`, `slices.Clone` | `appendInt` makes a new slice; `slices.Clone` of the library | a slice is a view that does not grow here; the braces are a few numbers |
| `specialScriptTagRE = regexp.MustCompile("(?i)<(script\|/script\|!--)")` and `scriptTagRe` of `jsValEscaper` | `foldPrefix`, `foldEqual`, `specialScriptTagLen`, `containsSpecialScriptTag`, `escapeSpecialScriptTags` and `replaceScriptTags` of `escape.vare` | a regular expression compiled when the program starts would link `regexp` into every program that has a template, and run the compiler of expressions at the start. The scans look for the same text, with the same folding of the case (the rules of `unicode.SimpleFold`: `<ſcript` matches too); `TestScriptTagScansAgainstRegexp` compares them with the expressions on 3000 texts |
| `bytes.HasPrefix(bytes.ToUpper(s[j:]), doctypeBytes)` in `escapeText` | `bytes.EqualFold(s[j:j+9], doctypeBytes)` | `ToUpper` makes an upper case copy of the rest of the text for each `<`, which is a quadratic number of bytes in the memory of a set that is never given back one by one. The word is ASCII, and no other letter has an upper case that is one of its letters |
| `godebug.New("htmlmetacontenturlescape")` and `Value()` of `internal/godebug` | `godebugValue(name)` reads `GODEBUG` of the environment | `internal/godebug` is not ported. The last entry of a setting wins, as Go's; the default is "", which the code takes as "1". Go counts the use of the old setting in its metrics: there are none |
| `fmt.Fprintf(&b, "%s&#x%x;", ...)` of `htmlReplacer` and `fmt.Fprintf(b, "%%%02x", c)` of `processURLOnto` | `WriteString` and `WriteByte` of the digits | no allocation for each byte, and no error of a writer to look at |
| `errorType` and `Implements(errorType)` in `indirectToStringerOrError` | `hasErrorOrString`: the kind `reflect.Error`, or a `String` method (with and without the allocator) | an error is a tag, not an interface (QUESTIONS 385): a type with an `Error() string` method is no error here |
| `a == nil` for an `any` in `indirect`, `indirectToStringerOrError`, `indirectToJSONMarshaler` and `stringify` | `isNil(a)`: `a == nil` or `reflect.ValueOf(a)` is no valid value | an `any` that holds a nil `error` (a field of the type `error` that was never set) is not equal to `nil` here, and Go's code takes it as the nil interface |
| the error of `json.Marshal` in `jsValEscaper`: `err.Error()` | `err.Message`, and the type that could not be encoded (the metadata `typeName`) after `: ` | an error is a tag with a message that is a constant (SPEC §9.1). The text of a `MarshalJSON` that fails is the message of its own failure; Go's "json: error calling MarshalJSON for type ...: " is not there |
| `template.New(dname)` for a template derived for another context, in `escapeTree` | `t.New(dname)` | the derived template is a template of the set of `t` that is not in its name space yet: Go's makes a separate set (a whole arena here) for each |
| `commit` adds the derived templates and then applies the edits to the nodes | applies the edits and then adds the derived templates | `AddParseTree` shares the tree in Go and copies it here, so the copy must have the edits |
| `Clone` copies the trees of the text templates again (`x.Tree = x.Tree.Copy()`) | not again | `text/template`'s `Clone` copies them |
| `appendCmd(cmds, cmd)` appends to the slice | makes a slice of one more | a view does not grow |
| `String()` of the stringer types (`attr`, `delim`, `element`, `jsCtx`, `state`, `urlPart`) for a value out of range | the digits are made in `context.temp` | `strconv.FormatInt` allocates |
| `Template.New(name)` for a name that is in the set: `*existing = *New(existing.Name())` | the same, with the name space of the replaced template made only when it is used, in the arena of the one that replaced it | the replaced template is reset and is no part of the set. It is a block with its name, and no name space, no text template and no tree: Go's `New(existing.Name())` is a whole set, which here is 35 KB, and 10,000 replacements were 360 MB (the review of M41, finding 4). The first use of it (`Execute`, `Parse`, `Lookup`, `Clone` and the others, not `Name` and not `Free`) makes the set that Go makes, in the arena of the set that replaced it. Its `Free` does nothing (and is made before the `Free` of the set that replaced it, which gives it back). The tree of the text template that the replaced one had is given back by the text template that replaces it (see the `PORT.md` of `text/template`): replacing costs about 150 bytes for each template that `New` makes, 10,000 replacements before the first execution are 1.5 MB (`TestReplacingATemplateGivesBackItsMemory` bounds it below 1 KB for each). A set cannot be parsed after its first execution (`Parse` is the tag `Executed`), so a long-running program that reloads a page makes a new set, or a `Clone` of the base set, for each reload, and gives it back with `Free` (`TestReloadWithClones`) |
| `Template.Name() string` | the same | does not allocate: it returns the name that the text template holds |
| the tables `attrTypeMap`, `elementNameMap`, `predefinedEscapers`, `equivEscapers` and `redundantFuncs` | the same maps, literals of the package | a map with a literal is constant data of the package |

## Left out

| What | Why |
|---|---|
| `Error`, `Error.Error` | the type is the tag `Escape` (below) |
| `TestBadFuncNames`, `testBadFuncName` | a panic that is recovered: `Funcs` panics for a name that is no identifier, and the language has no `recover` |
| `TestExecutePanicDuringCall` | the panics of functions and methods that a template calls are recovered in Go. Its one case that is no panic (a method called on a nil interface) is `TestExecuteErrorsDuringCall`, which is the check of `text/template`'s `TestExecuteErrorsDuringCall` here |
| 2 rows of `execTests`: `range count`, `range nil count` | the functions that they range over return a channel |
| 2 rows of `execTests`: `&W{999}.Error()`, `(*W)(nil).Error()` | a type that has an `Error() string` method is an error to `fmt` in Go and no error here (QUESTIONS 385); the row of `W{888}` prints the struct as in Go |
| the second half of `TestStringer` (a `*errorer`, a type with an `Error` method) | the same reason: the test runs with an error value, whose text the template prints as Go's does |
| `TestIssue31810`, `TestTemplateLookUp` | Go skips both ("broken in html/template"): here they log that and return |
| the examples, `example_test.go` (5) and `examplefiles_test.go` (4) | they print through `os.Stdout`, use `os.MkdirTemp` and the directory of the process, and are named in `// Output:` comments; the use of the package is in `docs/GUIDE.md` (a compiled block, run under the leak check) and the cases that they show are in the tests above |
| `var debug = flag.Bool(...)` of `exec_test.go` | prints the errors that the tests expect: `varemara test` has no flags for a package |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `*Error`, returned by `Execute`, `ExecuteTemplate` and the helpers when escaping fails (`escapeTemplate`) | `Template.Execute->Template.escape->escapeTemplate.Escape`, and for `ExecuteTemplate` `Template.ExecuteTemplate->Template.lookupAndEscapeTemplate->escapeTemplate.Escape` | `code` (the `ErrorCode` as a number), `name`, `line`, `description`, `text` (Go's whole message, `html/template:name:line: description`) |
| the same error, returned again (`t.escapeErr`) by a template that was escaped before and failed | `Template.Execute->Template.escape.Escape`, `Template.ExecuteTemplate->Template.lookupAndEscapeTemplate.Escape` | the same five, of the error that was kept |
| `fmt.Errorf("template: %q is an incomplete or empty template")` of `escape` | `Template.escape.Incomplete` | `name`, `text` |
| `fmt.Errorf("html/template: %q is an incomplete template")` of `lookupAndEscapeTemplate` | `Template.lookupAndEscapeTemplate.Incomplete` | `name`, `text` |
| `fmt.Errorf("html/template: %q is undefined")` | `Template.lookupAndEscapeTemplate.Undefined` | `name`, `text` |
| `fmt.Errorf("html/template: cannot Parse after Execute")` of `checkCanParse`, which `Parse`, `AddParseTree`, `ParseFiles`, `ParseGlob` and `ParseFS` call | `Template.checkCanParse.Executed` (the route has the function that was called in front: `Template.Parse->Template.checkCanParse.Executed`) | |
| `fmt.Errorf("html/template: cannot Clone %q after it has executed")`, two places | `Template.Clone.Executed` | `name`, `text` |
| `fmt.Errorf("html/template: no files named in call to ParseFiles")` | `parseFiles.NoFiles` | |
| `fmt.Errorf("html/template: pattern matches no files: %#q")` of `parseGlob`, and the one of `parseFS` | `parseGlob.NoMatch`, `parseFS.NoMatch` | `pattern` |
| the error of `text/template`'s `Parse` | `Syntax`, as it is (route `Template.Parse->Template.Parse->ParseIn->Tree.Parse.Syntax`) | `name`, `line`, `text` |
| the error of `text/template`'s `Execute` | `Exec`, as it is | `name`, `location`, `line`, `text`, `cause` |
| an error of `os.ReadFile`, `fs.ReadFile`, `filepath.Glob` or `fs.Glob` | passed on with its own tag | |
| the error of the writer | passed on with its own tag | |
| `panic` of `Must`, `Funcs`, `Option` | `panic`, with Go's text | |

The message of an error here is a constant (SPEC §9.1): "html/template: escaping failed", "html/template: incomplete or empty template", "html/template: template is undefined", "html/template: cannot Parse after Execute". Go's message is the metadata `text`, which `Must` prints. The error of `Execute` is memory of the allocator that the caller had: escaping sets the allocator of the context to the arena of the name space and puts it back before it fails.

## Memory

Go's code never frees. Every function was read for what it allocates.

- `New(name, a)` allocates the arena of the name space over `a`, the name space and the template in it, and the first text template (an arena of its own, over `a` as the first is). `Template.New(name)`, `Parse`, `AddParseTree`, `Funcs`, `Delims`, `Option`, `Lookup`, `ParseFiles`, `ParseGlob` and `ParseFS` allocate in the arena of the set, which `Free` destroys with everything that the set holds. A function that fails leaves what it made there.
- `Clone(a)` makes a set of its own over `a`: the text templates are copied into it with their trees, so the original may be freed first (`TestFreeOfNilAndOfOrder`, `TestMemory`). A clone that fails (the original has executed a template of its set) destroys what it made.
- `ParseFilesIn(a, ...)`, `ParseGlob(pattern, a)` and `ParseFSIn(a, ...)` allocate like `New`; a failure frees the template that they made. The contents of a file are read into `context.temp`, which gets them back when the file is parsed (`TestParseFilesGivesItsMemoryBack`).
- Escaping allocates in the arena of the set: the maps of the escaper, the contexts, the mangled names, the edited text of the text nodes, the new commands of the pipelines, the derived templates (the text of the set holds a copy of their trees). It is done once for each template of a set and stays until `Free`.
- The escapers (`htmlEscaper`, `attrEscaper`, `urlFilter`, ...), the stringers and `stringify` allocate from `context.allocator`: in a template execution the arena of that execution, which `Execute` destroys before it returns, so a template that runs many times leaves nothing. Called directly, the result is memory of the allocator of the caller and the tests use `context.temp`.
- `HTMLEscapeString(s, a)`, `JSEscapeString(s, a)`, `HTMLEscaperIn(a, ...)`, `JSEscaperIn(a, ...)` and `URLQueryEscaperIn(a, ...)` allocate: `strings.Free(r, a)`; the short forms use `context.allocator`. `HTMLEscape(w, b)` and `JSEscape(w, b)` allocate nothing.
- `Templates(a)` allocates the slice (`free(s, a)`, not the templates); `DefinedTemplates(a)` allocates its string. `Name`, `Lookup` and `IsTrue` do not allocate.
- The tests run under the tracking allocator of `varemara test`: every test frees what it makes, and `TestMemory` and `TestAllocatorArgument` count the blocks of a set (`Live()` and `DoubleFrees()`) after a parse, executions, a clone, a failing escape, a replaced template and the frees. The variants with the address and leak sanitizers find none.

## SIMD

Go has no assembly for the package. The escapers of a template walk the text of a value and write a replacement for the few bytes or runes that a table names; the long runs between them are what the vectors skip (SPEC §17.4, the review of M41). The search is a function of `internal/bytescan` (16 bytes at a time, one function for each table; see its `PORT.md`), called from the loop of the escaper: it stops at the first byte of the table, or at a byte that has to be decoded, and the same code as in Go handles that byte, so the output is the same for every input (`simd_test.vare` compares each function with Go's loop, kept as the `...Generic` function of that file, on every byte at every place of texts of 16 to 49 bytes, on every pair of bytes across the edge of a vector, on the runes of UTF-8 cut at every place and on random texts of the special bytes and runes). A table that is not one of the package's takes Go's loop (`htmlRunOf`, `jsRunOf`: the tables are told apart by the address of their first entry), and so does a text of fewer than 16 bytes. The helpers are in `template_simd.vare`. Measured in `docs/SIMD.md`.

| Function | What the vectors do | Run (`internal/bytescan`) |
|---|---|---|
| `htmlReplacer` (behind `htmlEscaper`, `attrEscaper`, `rcdataEscaper` and `htmlNospaceEscaper`) | skip the bytes that no rune of the table replaces: for the tables of text and quoted values every byte that is not one of 7, with the bytes of 0x80 and above plain; for the tables of unquoted values the ASCII bytes of the table, and every byte of 0x80 and above ends a run (the runes U+FDD0 to U+FDEF and U+FFF0 to U+FFFF, and an invalid byte, are replaced there) | `HTMLAttrRun`, `HTMLAttrNormRun`, `HTMLNospaceRun`, `HTMLNospaceNormRun` |
| `replace` (behind `jsStrEscaper`, `jsRegexpEscaper` and `jsTmplLitEscaper`) | skip the bytes below 0x20 and the ones of the table; 0xe2 (the first byte of U+2028 and U+2029) ends a run | `JSStrRun`, `JSStrNormRun`, `JSTmplRun`, `JSRegexpRun` |
| `cssEscaper` | skip the bytes that the table does not name | `CSSRun` |
| `processURLOnto` (behind `urlEscaper`, `urlNormalizer` and `srcsetFilterAndEscaper`) | from 16 bytes: `processURLOntoRuns` skips the unreserved characters (and, when normalizing, the reserved ones); a shorter text takes Go's loop | `UnreservedRun`, `URLNormRun` |
| `escapeLineSeparators` (the scan for U+2028 and U+2029 in `jsValEscaper`) | `bytes.IndexByte` for 0xe2, the first byte of both | none (`bytes`) |
| `containsSpecialScriptTag`, `escapeSpecialScriptTags` | `bytes.IndexByte` for the `<` that a match starts with | none (`bytes`) |
| `filterSrcsetElement` (behind `srcsetFilterAndEscaper`) | the end of the URL of an element and the check of its image metadata, from 16 bytes | `HTMLNonSpaceRun`, `HTMLSpaceAlnumRun` |

Without a version: `decodeCSS` (it looks for each backslash with `bytes.IndexByte`, which has one, and the rest of what it does is one escape at a time), `stripTags` (it walks the transition functions, whose scans are `bytes.IndexAny`, `bytes.Index` and `bytes.IndexByte`), `htmlNameFilter` (the name of an attribute or of an element, a few bytes; its `strings.ToLower` has a version), `isHTMLSpace` and `isHTMLSpaceOrASCIIAlnum` (single-byte tests; the loops that call them in `filterSrcsetElement` have the versions above) and the scans of the transition functions (`bytes.IndexAny` over a set of bytes, which `bytes` implements). Each is answered in `docs/SIMD.md`. No version has AVX2 (QUESTIONS 410).

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `clone_test.go` | 11 | 11 | |
| `content_test.go` | 3 | 3 (`TestStringer` with an error value for its second half) | |
| `css_test.go` | 7 (6 benchmarks) | 7 (6) | |
| `escape_test.go` | 21 (1 benchmark) | 21 (1): every row of `TestEscape` (a row with a `MarshalJSON` that fails expects the text of this port: above), of `TestEscapeMap`, `TestEscapeSet`, `TestErrors`, `TestEscapeText` (the whole table of contexts), `TestEnsurePipelineContains`, `TestRedundantFuncs`, `TestEscapeMalformedPipelines`, `TestEscapeErrorsNotIgnorable` and the rest | |
| `exec_test.go` | 26 | 24, and `TestExecuteErrorsDuringCall` in place of one | `TestBadFuncNames`, `TestExecutePanicDuringCall`; 4 rows of `execTests` (above) |
| `html_test.go` | 2 (4 benchmarks) | 2 (4) | |
| `js_test.go` | 6 (9 benchmarks) | 6 (9) | |
| `multi_test.go` | 14 | 14, `TestParseZipFS` too | |
| `template_test.go` | 13 | 13 | |
| `transition_test.go` | 1 (1 benchmark) | 1 (1) | |
| `url_test.go` | 3 (6 benchmarks) | 3 (6) | |
| `example_test.go`, `examplefiles_test.go` | 9 examples | 0 | all: above |

`TestIssue31810` and `TestTemplateLookUp` are skipped by Go and are only logged here. `TestEscapeRace` and `TestTemplateCloneExecuteRace` run on threads (`thread`): the package has a file `tsan` through `internal/e2e` (`threadPackages`), so its variant under the thread sanitizer must be silent.

Test files that are changed by the conventions: the escapers are called with `context.allocator = context.temp` in the tests that call them directly; `Must(New(x).Parse(y))` is `must(New(x), y)` of `varemara_test.vare` and a `defer tmpl.Free()`; a writer is a `strings.Builder` or `bytes.Buffer` that the test frees; `template_test.go` is `package template_test`, with `errorText` for the text of an error; the text of an error is `errText(err)`; a function that Go gives as `func() (string, error)` is `func() string cant Tag`; a closure that is kept (`recur` in `TestRecursiveExecute`) lives as long as the test; `[]byte(s)` and `string(b)` are `bytesOf` and `view` where the test only looks.

Added, in `varemara_test.vare` (25 tests): the tags with their routes and metadata (`TestParseTags` for `checkCanParse` through `Parse`, `AddParseTree`, `ParseFiles`, `ParseGlob`, `ParseFS` and `Clone`, `TestCloneOfASetThatHasExecutedASubtemplate`, `TestParseHelperTags`, `TestSyntaxPassesThrough`, `TestEscapeTags` (first and sticky), `TestExecuteTemplateTags`, `TestExecuteIncomplete`, `TestTextTagsPassThrough`, `TestBuiltinMisuse`: the builtins that `reflect` refuses (`index` at the length, `slice` of an array without an address, `call` of a nil function, `eq` of a slice in an interface, a key that cannot be hashed, a value method through a nil pointer) are the error of the execution in every context that the escaper makes of the action, as Go's `safeCall` makes them; they are `text/template`'s, see its `PORT.md`), the texts of an error and the codes (`TestErrorTexts`, `TestErrorCodes`), the memory (`TestMemory`, `TestFreeOfNilAndOfOrder`, `TestFreeContract`, `TestAllocatorArgument`, `TestTemplatesAndLookup`, `TestForwarders`), what replaced a regular expression and `internal/godebug` (`TestScriptTagScansAgainstRegexp`, `TestGodebugValue`), the helpers and the types of a context (`TestAppendInt`, `TestContextStringAndMangle`), the threads (`TestParallelExecute`) and a text of 20000 actions with the malformed ones (`TestHugeAndMalformed`), and the memory of replacing a template (`TestReplacingATemplateGivesBackItsMemory`, `TestReloadWithClones`). 135 tests in all: 105 of Go's, 1 in place of two of Go's and 29 of the port. All 27 benchmarks of Go are here.

Added, in `simd_test.vare` (6 tests) and `bench_simd_test.vare` (pairs of benchmarks), by the review of M41: the escapers with vectors against Go's loops, which are the `...Generic` functions of `simd_test.vare` (`TestEveryByteAtEveryPlace`: each of the 256 bytes at every place of texts of 16 to 49 bytes; `TestEveryPairOfBytes`: every string of one byte and of two, and every pair at the edges of a vector; `TestRunesAtEveryPlace`: the runes that the escapers decode, whole and cut at every place; `TestRandomTexts`; `TestAgainstSimdtest`: every length from 0 to 257 at 64 offsets through `testing/simdtest`; `TestRunsAreChosen`: the run that each table gets, and none for a table that is not the package's). The package imports `testing/simdtest`, so its tests also run with `-no-simd` and with AVX2.
