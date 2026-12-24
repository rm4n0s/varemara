# `vare/routes`, ported

Source: `internal/routes` of this repository (the compiler's Go package: `check.go`, `doc.go`, `graph.go`, `nofail.go`, `tree.go`, `values.go` and the tests `graph_test.go` and `tree_test.go`), step 42.8. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`).

The call graph of a program, the tags that each function can fail with or grow, and the check of the route literals against the graph (SPEC §8.6, §9.1, §16.1): `Build` makes the graph of the packages of a program (the nodes: functions, methods and function literals; what stands directly below what: calls, the values of function types, the methods behind an interface, the allocator of the runtime, `//vare:nostep`, `branch` and `here`), `Check` makes it and reports every route that the program can never take, and the graph draws what a function can't do and what it grows (`Tree`, `Routes`, `GrowsTree`, `GrowsRoutes`, `Find`) and finds the functions that have a bare `cant` and cannot fail (`NoFail`). All of it is here.

**What holds the two to each other.** Three Go tests of `internal/frontcompat` (step 42.8) run the compiler and the program `tools/internal/dump`, which loads with `vare/load` and so calls this package: `TestTypesOfPrograms` over every directory of `testdata/run` and `examples` (`varemara dev check -types` and `dump types` print the same bytes), `TestErrorPrograms` over every file and directory of `testdata/errors` (the same diagnostics and exit code, the checks of routes and the rules of the loader included: the six programs that waited for this step, `10.2-route-names`, `10.2-routes`, `10.3-routes`, `37.2-init-route`, `7.7-routes` and `9.1-routes`, are in it), and `TestCantOfPrograms` over the first twenty programs of `testdata/run` that have a function with `cant` in the package `main` (`dump cant` prints what `varemara cant -routes` prints, and `dump cant -tree` what `varemara cant` draws), for every such function. `TestTypesLoad` of step 42.7 has no program left out.

## The exported names

`a` is the allocator of the context, `context.allocator` (the arena of the caller); what a call needs only while it runs, and the texts that `Tree`, `Routes` and the like return, are in `context.temp`.

| Name | Signature | Does |
|---|---|---|
| `Package` | `type Package struct{ Path string; Files []*ast.File; Info *types.Info; NoStep bool }` | one checked package of the program |
| `Build` | `func Build(pkgs []Package) *Graph` | the call graph of the program; allocates every node, edge and set in `a` |
| `Check` | `func Check(pkgs []Package, diags *scanner.Diagnostics) *Graph` | `Build`, and a diagnostic `route: ...` for every route literal that the program can never take |
| `Graph.Calls`, `Node.Calls` | `func (g *Graph) Calls(a, b string) bool` | whether a step named `b` can stand directly below one named `a` |
| `Graph.AddBranch`, `Graph.Nodes`, `Graph.Infos`, `Graph.Find` | | the names that `branch` gives; the functions of a name; every `Info`; the functions that a name stands for, with its package in front when it is not alone |
| `Graph.Tree`, `Graph.Routes`, `Graph.GrowsTree`, `Graph.GrowsRoutes` | `func (g *Graph) Routes(root *Node, limit int) (out []string, end End)` | what a function can't do and what it grows, as a tree and as routes, `End` (`Complete`, `TooMany`, `TooLong`) says how the search ended |
| `Graph.Edges` | `func (g *Graph) Edges(n *Node) []Edge` | the functions that `n` calls for certain, with the places and whether an error of each goes on through `n` or ends there (`edges.vare`, step 63.7; `internal/routes` has no such function, since only `varemara routes` needs it); the list is in `context.temp` |
| `Graph.OpenGrows`, `OpenCall`, `Walk.Sure` | `func (g *Graph) OpenGrows(n *Node) []OpenCall` | the calls of `n` of something that is passed in, behind which a function has an outcome, with their places; a walk of `WalkGrowsRoutes` with `Sure` gives nothing for them and goes only where the source names the functions down to an outcome (`edges.vare`, `route.vare`, step 63.10; only `varemara routes` needs them) |
| `Graph.NoFail` | `func (g *Graph) NoFail(p Package) []NoFail` | the functions of `p` with a bare `cant` that cannot fail |
| `Node`, `NoFail`, `End`, `RuntimePath` | | a function of the program (`Name`, `Pkg`, `Pos`, `Tags`, `Grows`, `NoStep`, `Through`); a result of `NoFail`; the end of a search; the import path of the runtime |

## Changed

What differs from the Go package beyond the conventions of SPEC §17.1 (`std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `source.Pos`, `*source.Diagnostics`, `internal/ast`, `internal/token`, `internal/types` | `scanner.Pos`, `*scanner.Diagnostics`, `vare/ast`, `vare/token`, `vare/types` | the packages of the front end in Varemara |
| `&Node{...}`, `&funcSet{...}`, `&pass{...}`, `&Graph{...}`, `&passing{...}` | `ptr(a, Node{...})` and the others, the generic `ptr[T]` of `memory.vare` | the address of a literal is that of a variable of the function that wrote it, which is gone when the function returns |
| `append(list, x)`, `append(x[:len(x):len(x)], y...)`, `append([]string(nil), y...)` | `appendTo(list, a, x)`, `joined(a, x, y)` (`memory.vare`: the same helpers as `vare/types`) | the allocator is explicit; the three-index form is a copy that leaves `x` alone |
| `map[K]V{}` | `make(map[K]V, a)` | a map holds its allocator; the key of a map that lives long is cloned out of `context.temp` (`g.nodes`, `g.byName`, `g.values`, `g.branches`, `g.impl`) |
| `defer func() { g.passOn(cur, flow) }()` | `defer g.passOn(cur, flow)` | a call is all that the closure did |
| the closures `draw` of `Tree` and `GrowsTree` and `visit` of `Routes` and `GrowsRoutes`, which call themselves | the methods `draw` of `treeDrawer` and `growsDrawer` and `visit` of `routeSearch` and `growsSearch`, with the state of the closure in the struct | a closure is valid only while its function runs, and a closure that calls itself is a function (SPEC §9.7) |
| `cant` (the function that tells whether a method of an interface can fail), `grows` and `try` as names; `branch` as a parameter | `canFail`, `grown` and `tr` (`branch` becomes `elbow`) | the words are keywords or builtins of Varemara |
| `if tv := info.Types[x.Args[0]]; tv.Value != nil && tv.Value.Kind() == constant.String { name = constant.StringVal(tv.Value) }` | `name, _ := info.Types[x.Args[0]].StringValue()`; the method `TypeAndValue.StringValue` is new in `vare/types` | the type of the constants of `vare/types` is in `vare/types/internal/constant`, whose package no other can import |
| `strings.Builder` and `+` for text | `strings.Builder` with `strings.Concat(context.temp, ...)` (`cat`) | there is no `+` for strings at run time (SPEC §5) |
| `build.CallGraph(pkgs)` | `load.CallGraph(pkgs)` in `std/vare/load` | the loader of the front end in Varemara |
| the tests, in `package routes_test`, with `build.Load` and `t.TempDir()` | `graph_test.vare`, `tree_test.vare` and `nofail_test.vare`, in `package routes_test`, with `load.Config.Load` over the same programs of the repository and `os.MkdirTemp` for the three that write one | the same tests; `testdata/{pass,dense,densecant,nofail}` are those of `internal/routes` and `cmd/varemara` |
| `Build` finds the instances of a generic declaration at the declaration | also in `Info.MadeFuncs` and `Info.MadeTypes` of the package that made them | the mode of an editor keeps them there (`std/vare/types/PORT.md`, QUESTIONS 2301) |

## Left out

Nothing of `internal/routes`.

## Errors and their tags

The package has no function with a `cant`: a mistake of the program is a diagnostic that `Check` adds to the `scanner.Diagnostics` of the caller; a search that ends early is the `End` that `Routes` and `GrowsRoutes` return.

## Memory

- `Build(pkgs)`, `Check(pkgs, diags)` allocate the graph, the nodes with their maps and lists, the sets of functions of each type, the lists of calls through interfaces, and the cache of the types that satisfy an interface: blocks of the allocator of the context, which the caller frees by freeing the arena. The names that a node has are views of the source, or blocks of that allocator (the names of function literals, of methods: `T.m`).
- `Tree`, `Routes`, `GrowsTree`, `GrowsRoutes`, `Find` and the other functions of drawing allocate in `context.temp`: the text and the lists are the caller's to print before it frees the temporary memory.
- `NoFail` allocates the list, one block of the allocator of the context.
- The tests run under the tracking allocator of the framework: no leak; `TestRoutesOutOfMemory` makes the graph, the check, the trees and the routes of two functions with an allocator that refuses the request that `ROUTES_OOM` names (1,547 requests).

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: none has a version. `hasString` goes over a list of a few tags, `shape` writes a few bytes for each parameter of a type, `unparen` and `isName` look at a node, `stepName` and `isGeneric` look at the receiver of one declaration, `searchBudget` is two multiplications. The loops of the package are over nodes of a graph, a pointer and a lookup in a map at a time.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `graph_test.go` | 11: `TestGraph`, `TestInterfaceValue`, `TestPromotedGraph`, `TestAnonymousGraph`, `TestNodes`, `TestBranches`, `TestPlaces`, `TestResumeTree`, `TestCalledLiteral`, `TestCalledLiteralUnderAPlace`, `TestInit` | all 11, in `graph_test.vare`, with all their rows | |
| `tree_test.go` | 8: `TestRoutes`, `TestTree`, `TestFind`, `TestTreeOfADenseGraph`, `TestRoutesLimit`, `TestGrowsTreeOfADenseGraph`, `TestGrowsRoutesLimit`, `TestRoutesSearchEnds` | all 8, in `tree_test.vare` | |
| `cmd/varemara/dev_test.go` | `TestDevNoFail` | `TestNoFail`, in `nofail_test.vare` | |

And two written for the port: `TestRoutesOutOfMemory` (the failing allocator, above), and the three Go tests of `internal/frontcompat`.

## Mutation runs

Each run changes one line of a file of `std/vare/routes` (an operator, a condition, the deletion of a statement), tests the packages `vare/routes` and then `vare/load` (the second only for a mutant that the first does not kill), and says whether a test failed. Every mutant runs in a process group of its own under `timeout -k 10`. The first run took 150 sampled mutants and 47 survived; `TestFunctions` (the four commands for 113 functions of the programs of the repository, compared by hash with what the compiler gives) and the 16 programs added to `vare/load` killed 13, so **34 survive**. A mutant that crashes or does not compile counts as killed. The 34 are listed by what was seen by reading the code; **none of them was shown equivalent by a program**, so they are not called proven:

- Ties of a sort (`check.vare:61`, `tree.vare:185`, `<` against `<=`): two entries of the list have the same position only if they are the same entry.
- The cache of the types that satisfy an interface (`graph.vare:722` three operators, `:750`, `:806`, `:831`): the cache is only a speed-up, the answer is the same when it is rebuilt; `:806` and `:831` end the same loop one pass later.
- A pruning return of the walk of a body (`graph.vare:557`, `:560`, `:571` two, `:662`, `:470`): the walk goes down into the node instead, and what it finds there is recorded again in a set.
- The fallbacks of names (`graph.vare:167`, `:233`, `:240`, `:250`): the key that is cloned (a view of the source lives as long as the source), and a name that the tests reach by the other path.
- The promoted methods of an embedded interface (`graph.vare:777`, `:782`): the same method is found again by the next loop.
- `check.vare:83` (`continue` after the diagnostic of a function that does not exist: the next line has nothing to check), `check.vare:176` and `nofail.vare:131` (conditions that a second test makes true in the same cases for every program that was tried), `graph.vare:594` and `tree.vare:192` (the end of a range of a function literal: a call that stands exactly on it).
- The limits of a search (`tree.vare:373`, `:383`, `:385`, `:676`): the search stops one step later or earlier at a limit (`searchBudget`, the limit of routes) that no program of the repository reaches by exactly one.
- `tree.vare:56`, `:156`, `:520` and `:540`: a value that is set again, a list that is sized with one more entry, a flag that is never read.
