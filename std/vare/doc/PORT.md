# `vare/doc`, written for Varemara

Source: none to port from; written for Varemara (SPEC §17.2, §25.3, step 42.10) after the rules of Go's package `go/doc` of Go 1.27.3 (`doc.go`, `reader.go`, `exports.go`, `reference/go/src/go/doc`), Copyright (c) 2009 The Go Authors, BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`. It is the Varemara side of that package for a package that `vare/load` loaded: which comment belongs to which declaration, which names are exported, which constants, variables and functions belong to a type. `cmd/portcheck` has nothing to say about it (there is no Go package of this name to compare with). The output of `varemara doc` (`tools/doc`) is written from it.

## What it does

`New(name, importPath, files, set, a)` reads the files of a package (parsed; the checker is not needed) and returns a `Package`: its comment (the first file that has one), and for every exported constant, variable, type, function and method the comment above it and its declaration as text, written by `vare/printer`.

- **Which comment.** A declaration with one spec has the comment above the declaration; one in a group has the comment of the group (as in `go doc`), or, when the group has none and one spec is shown, the comment above that spec. (Before the review of M42 the comment above the first spec took the place of the group's: `os.O_RDONLY` described itself with "Exactly one of ..." in place of "Flags to OpenFile ...". QUESTIONS 774.) The marks of a comment (`//`, one space, `/* */`) are taken off, a line that is a directive (`//vare:`, `//go:`) is not part of it, and the empty lines at its ends go (`Text`).
- **Which belongs to which.** As in `go/doc`: a constant or a variable whose spec has the type `T` (and one that repeats the type of the one above it, `iota`) is one of `T`; a function whose results have a `T` or a `*T` (the first that is an exported type of the package) is a constructor of `T`; a method of an exported type is one of it (`T`, `*T`, `T[P]`); the rest belong to the package. Names are sorted. A method of a type that is not exported is not listed.
- **What is shown.** Only what a user can name: a group of constants or variables has only the specs with an exported name; a struct has only its exported fields (and the embedded ones that are exported or qualified), an interface only its exported methods, and a line `// contains filtered or unexported fields` (or `methods`) says that some were left out, as `go doc` does.
- **The text of a declaration** is the one that `vare/printer` writes for it: the declaration without the comment above it and without a body; the comments inside it are kept, as `go doc` shows them: the ones above the specs of a group (when several are shown), above the fields of a struct and the methods of an interface, and the ones at the end of a line (`File.Comments` of the tree that is printed is the comments of the file that lie in the parts that are kept, `commentsIn`). The comments of what is left out (an unexported spec, field or method) go with it. A blank line may remain where one was left out.

## The exported names

`a` is the allocator that `New` is given; every block that a `Package` has is one of it.

| Name | Signature | Does |
|---|---|---|
| `Package`, `Value`, `Type`, `Func` | structs | what a package says: the comment, the constants, the variables, the types (with their constants, variables, constructors and methods) and the functions |
| `New` | `func New(name, importPath string, files []*ast.File, set *scanner.Set, a mem.Allocator = context.allocator) *Package` | reads the package |
| `Text` | `func Text(group *ast.CommentGroup, a mem.Allocator = context.allocator) string` | the text of a comment |
| `IsExported` | `func IsExported(name string) bool` | an upper-case letter starts the name |
| `Package.Names`, `Package.Has` | `func (p *Package) Names(a ...) []string` | the names that a page has an anchor for, sorted; whether a name is one of them |

## Changed

| Go's `go/doc` | Here | Why |
|---|---|---|
| `doc.New(pkg *ast.Package, importPath string, mode Mode)`, with the `ast.Package` that `go/parser` made | `New(name, importPath, files, set, a)` with the files of a `load.Package` | the loader of Varemara has no `ast.Package` |
| the text of a comment is reflowed by `go/doc/comment` (lists, headings, links) | the lines as written, indented by four spaces by `tools/doc`; `[Name]` links only in the pages | the owner's example (SPEC §25.3) shows the lines as written |
| `Filter` of the unexported names with `ast.FilterDecl`, on the tree | the declaration is copied without them, then printed | the tree of the loader is shared with the checker and is not changed |
| the examples (`Example` functions), the notes (`BUG(who)`), the headings and the `Deprecated` paragraphs | not read | no step asks for them; `_test.vare` files are not loaded either |
| `&T{...}`, `append`, `+` | `ptr(a, T{...})`, `appendTo`, `strings.Concat` (`memory.vare`) | the same as `vare/load` |

## Left out

Examples, notes, headings, the reflow of comments and the files `_test.vare`, as listed above.

## Errors and their tags

None: a package that has no exported name is an empty `Package`.

## Memory

`New` makes the `Package` of blocks of `a` (the names, the comments and the declarations as texts); what it needs for a moment (the files that are printed, the copies of declarations) is in `context.temp`, which the caller empties. `TestNothingIsLeftBehind` makes the package in an arena over the tracking allocator and checks that nothing is left after the arena goes.

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: none has a version. `Text` goes over the lines of one comment, `exportedFields` and `baseName` over the fields and the nodes of one declaration, `hasPrefix` over two prefixes, and `Names` and `Has` over the names of one package; the loops of the text that `vare/printer` writes are the printer's (`docs/SIMD.md`, "`vare/printer`").

## Tests

| Test | What it holds |
|---|---|
| `TestPackage`, `TestTypesAndTheirParts`, `TestValuesAndFunctions` | a package of two files with every kind of declaration: the comment of the package, the constants of a type with `iota`, a group of names, the exported fields, a generic type and its method, a function with two results, sorted names |
| `TestText` | the marks of a comment, a directive in it, an empty comment |
| `TestKeptComments` | the comments inside a group of constants, a constant that has a comment at its end, a struct and an interface with comments above and at the end of fields and methods, and those of what is left out |
| `TestComments`, `TestOtherComments` | which comment a group of values has (the group's, the first spec's when it is the only one shown), the constants and variables of a type (`iota`, a spec with a value and no type, a parenthesized type), empty groups |
| `TestFilteredTypes`, `TestMethodsAreText` | the declaration of a struct or an interface without its unexported fields or methods (all hidden, some hidden, an embedded type that is hidden, one that is written `pkg.T`), the methods and constructors as text |
| `TestAllocator` | what `New` makes is memory of the allocator it is given |
| `TestNothingIsLeftBehind` | the arena gives everything back |
| `tools/doc` | the golden outputs of `strings`, `os.ReadFile`, `os.File.Read` and of a module with every kind of declaration, and its pages |

## Mutation runs

Each run changes one line of `doc.vare` (an operator, a condition, the deletion of a statement) and tests `std/vare/doc` (the tests of `tools/doc` are not run for a mutant: the tool is tested with the compiler's `std`, which the harness does not change). Every mutant runs in a process group of its own under `timeout -k 10`, in a copy of the tree.

- First run: 176 candidate lines of `doc.vare`, all of them: 93 stopped by a test, 40 that do not compile or crash, **43 survive**. (A run of the same tests started before had listed 30; I did not find why they differ, and the larger list is the one that I worked from.)
- The survivors asked for tests: the comment of a group of values (the group's, the first spec's, the first spec that has one, and one spec in parentheses), `var ()`, a parenthesized type (`var V (Mode)`) and a value of a type that is not a name (`[]int`), a struct and an interface with every field, with none, with some, with an embedded exported, unexported and `pkg.T` type, and the one-line `struct{ a int }`, the text of methods and constructors, and the allocator. Replaying the 43: 29 more are stopped, **14 survive**.

The 14 are listed by what the code says, with their lines as they were in that run; **none was shown equivalent by a program**, so they are not called proven:

- A `<` that becomes `<=` in the four `sort.Slice` calls (`:98`, `:99`, `:101`, `:102`): the names of a package are all different (a program that the checker accepts has no duplicate), so a tie does not happen.
- The guards of `valueDecl`: `:227` and `:228` (`flush` with no group: `value` of no specs returns nil all the same), `:251` (a spec that is not a `ValueSpec` in a `var` or `const` declaration: I know no source that gives one), `:260` (`len(group) > 0`: with an empty group `flush` returns at once).
- A receiver list that is empty (`:315`: I know no source that gives a receiver list with no receiver), a field list that is nil (`:437`: the lists of a struct and of an interface are there in every source that I tried), the end of the file of the printed tree (`:484`: nothing reads it for one declaration) and a printer error (`:489`: the tree is made by this package).
