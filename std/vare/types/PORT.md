# `vare/types`, ported (in three parts, steps 42.5, 42.6 and 42.7)

Source: `internal/types` of this repository (the compiler's Go package, 62 files without the tests), and for the constants Go 1.27.3, `reference/go/src/go/constant` (`value.go`, `kind_string.go`, `value_test.go`), BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (see "What holds the two to each other").

The checker of Varemara: the names of a program and the types of its expressions (SPEC §5 to §12). It is ported in the steps 42.5, 42.6 and 42.7, **each file whole in the step that most of it belongs to** (the plan's rule), and step 42.5 is done in two commits, **part A** (the leaves: the types, the objects, the scopes, the universe, the sizes, the strings of expressions and the constants) and **part B** (the checking of declarations). **This commit is part A.** The table below has a row for every Go file: the Varemara file, and `done` or the step that ports it. A function of a file that a later step ports, which a ported file calls, would be written with a body that panics with `not ported yet`; part A has no such call (its files call only each other), so it has no such function. What it needs of the later files are **types**, which `later.vare` declares (below).

## The files

| Go's file | Lines | Here | Done |
|---|---|---|---|
| `alloc.go` | 479 | `alloc.vare` | 42.6 |
| `assert.go` | 271 | `assert.vare` | 42.6 |
| `assign.go` | 559 | `assign.vare` | 42.6 |
| `branch.go` | 92 | `branch.vare` | 42.6 |
| `builtins.go` | 464 | `builtins.vare` | 42.6 |
| `call.go` | 661 | `call.vare` | 42.6 |
| `cant.go` | 143 | `cant.vare` | 42.6 |
| `cdecl.go` | 89 | `cdecl.vare` | part B |
| `check.go` | 484 | `check.vare` | part B |
| `complex.go` | 185 | `complex.vare` | part B |
| `composite.go` | 162 | `composite.vare` | 42.6 |
| `const.go` | 288 | `const.vare` | part B |
| `constraint.go` | 97 | `constraint.vare` | partly: `needsComparable` is done; the methods of the Checker are 42.7 |
| `context.go` | 120 | `context.vare` | part B |
| `decl.go` | 694 | `decl.vare` | part B |
| `directive.go` | 278 | `directive.vare` | 42.7 |
| `doc.go` | 3 | `doc.vare` | done |
| `dynamic.go` | 200 | `dynamic.vare` | 42.6 |
| `embed.go` | 140 | `embed.vare` | 42.7 |
| `errlife.go` | 172 | `errlife.vare` | 42.6 |
| `errmethods.go` | 118 | `errmethods.vare` | 42.6 |
| `expr.go` | 1056 | `expr.vare` | 42.6 |
| `exprstring.go` | 225 | `exprstring.vare` | done |
| `fail.go` | 162 | `fail.vare` | 42.6 |
| `funclit.go` | 172 | `funclit.vare` | 42.6 |
| `generictype.go` | 588 | `generictype.vare` | 42.7 |
| `grow.go` | 63 | `grow.vare` | 42.6 |
| `ifacetag.go` | 52 | `ifacetag.vare` | 42.7 |
| `import.go` | 217 | `import.vare` | 42.7 |
| `index.go` | 273 | `index.vare` | 42.6 |
| `infer.go` | 521 | `infer.vare` | 42.7 |
| `initorder.go` | 211 | `initorder.vare` | part B |
| `instantiate.go` | 284 | `instantiate.vare` | 42.7 |
| `interface.go` | 218 | `interface.vare` | 42.7 |
| `lit.go` | 270 | `lit.vare` | 42.6 |
| `map.go` | 145 | `map.vare` | 42.6 |
| `method.go` | 216 | `method.vare` | 42.7 |
| `methodset.go` | 271 | `methodset.vare` | 42.7 |
| `object.go` | 303 | `object.vare` | done |
| `operand.go` | 135 | `operand.vare` | part B |
| `place.go` | 53 | `place.vare` | 42.6 |
| `reflect.go` | 154 | `reflect.vare` | 42.7 |
| `return.go` | 141 | `return.vare` | 42.6 |
| `route.go` | 627 | `route.vare` | 42.6 |
| `scope.go` | 125 | `scope.vare` | done |
| `selector.go` | 194 | `selector.vare` | 42.6 |
| `sizes.go` | 162 | `sizes.vare` | done |
| `stmt.go` | 719 | `stmt.vare` | 42.6 |
| `string.go` | 148 | `string.vare` | 42.6 |
| `struct.go` | 115 | `struct.vare` | part B |
| `tag.go` | 324 | `tag.vare` | 42.6 |
| `typeparam.go` | 180 | `typeparam.vare` | 42.7 |
| `types.go` | 1150 | `types.vare` | done (all of it) |
| `typeset.go` | 151 | `typeset.vare` | partly: `term`, `isUnion`, `constraintOnly`, `allUnions`, `unionString` and `writeUnion` are done; `union`, `inUnion`, `notInUnion` (the Checker) are 42.7 |
| `typexpr.go` | 530 | `typexpr.vare` | part B |
| `universe.go` | 191 | `universe.vare` | done |
| `vector.go` | 824 | `vector.vare` | 42.7 |

Totals in lines of Go (without the tests): part A 2407, part B 2851, step 42.6 7668, step 42.7 3943. The three steps of the plan are not thirds of the package: 42.6 has half of it (`expr`, `call`, `route`, the statements and every rule of `cant`, `fail` and `try`), and the work of 42.7 that the plan names as a third of the whole is a quarter. QUESTIONS 640 has the reason for the split by file and the places where it differs from the plan.

`typeset.go` and `constraint.go` are ported in **two parts**: the functions that have no Checker (`needsComparable`, `constraintOnly`, `allUnions`, `unionString`, `writeUnion`, `isUnion` and the type `term`) are here, because `types.vare` calls them (the identity of interfaces, `Interface.Empty`); the methods of the Checker (`union`, `inUnion`, `notInUnion`, `constraintType`, `satisfies`, `unsatisfied`) come in step 42.7 into the same two files.

## Not ported yet

`later.vare` is not a file of Go's package. It declares the types that the ported files name and that a later file defines, with the fields that the ported files read (and the constant `RuntimePath`, which is `context.go`'s). Each is replaced by its own file in the step that ports it, and `later.vare` goes when the last of them has:

| Declared in `later.vare` | Go's file | Step |
|---|---|---|
| `Vector`, `Mask`, `VectorFunc` | `vector.go` | 42.7 |
| `TagName`, `lentKind` and its constants | `tag.go`, `errlife.go` | 42.6 |
| `Generic`, `generic`, `Instance` | `typeparam.go` | 42.7 |
| `GenericType`, `genericType`, `TypeInstance` | `generictype.go` | 42.7 |
| `CDirective` | `cdecl.go` | part B |
| `RuntimePath` | `context.go` | part B |

No function panics with `not ported yet`: `Package.NoStep` is a field that part B sets, and `Func.Tags`, `Func.Outcomes`, `Var.Lent`, `TypeName.generic` and the like are fields that the later parts fill in.

## The exported names

`a` is the allocator that the function takes its memory from (`context.allocator` when it is left out). A method `String` that Go's type has takes `a` too. A Go `*T` that a function made is a `*T` here, a block of `a`.

| Name | Signature | Does |
|---|---|---|
| `Type` | `interface { Underlying() Type; String(a mem.Allocator) string }` | a type of the language |
| `BasicKind`, `BasicInfo` and their constants (`Invalid` ... `UnsafePointer`, `IsBoolean` ... `IsConstType`) | | the predeclared types and their properties |
| `Typ` | `[UnsafePointer + 1]*Basic` | the predeclared types by kind |
| `Basic` | `Kind() BasicKind`, `Info() BasicInfo`, `Name() string`, `Underlying()`, `String(a)` | |
| `Named`, `NewNamed` | `NewNamed(obj *TypeName, underlying Type, a mem.Allocator = context.allocator) *Named`; `Obj() *TypeName`, `Underlying()`, `SetUnderlying(u Type)`, `NumMethods() int`, `Method(i int) *Func`, `AddMethod(m *Func)`, `String(a)` | allocates the type; `AddMethod` grows the list in the allocator of the context |
| `Pointer`, `NewPointer` | `NewPointer(base Type, a mem.Allocator = context.allocator) *Pointer`; `Elem() Type` | |
| `Array`, `NewArray` | `NewArray(elem Type, length int64, a mem.Allocator = context.allocator) *Array`; `Len() int64`, `Elem() Type` | |
| `Slice`, `NewSlice`, `Dynamic`, `NewDynamic` | `NewSlice(elem Type, a mem.Allocator = context.allocator) *Slice`; `NewDynamic(...)` the same; `Elem() Type` | |
| `Map`, `NewMap` | `NewMap(key, elem Type, a mem.Allocator = context.allocator) *Map`; `Key() Type`, `Elem() Type` | |
| `Struct`, `NewStruct` | `NewStruct(fields []*Var, tags []string, a mem.Allocator = context.allocator) *Struct`; `NumFields() int`, `Field(i int) *Var`, `Tag(i int) string`, `Packed() bool` | the slices are kept, not copied |
| `Tuple`, `NewTuple` | `NewTuple(a mem.Allocator, vars ...*Var) *Tuple`; `Len() int`, `At(i int) *Var` | the nil tuple for no variable; **`a` comes first**: a variadic parameter is the last |
| `Signature`, `NewSignature` | `NewSignature(recv *Var, params, results *Tuple, variadic bool, a mem.Allocator = context.allocator) *Signature`; `Recv()`, `Params()`, `Results()`, `Variadic()`, `Defaults()`, `Cant()`, `Tags()`, `Grows()` | |
| `Interface`, `NewInterface` | `NewInterface(methods []*Func, embeddeds []Type, a mem.Allocator = context.allocator) *Interface`; `NumExplicitMethods()`, `ExplicitMethod(n)`, `NumEmbeddeds()`, `EmbeddedType(n)`, `Empty() bool` | |
| `TypeParam` | `Obj() *TypeName`, `Index() int`, `Constraint() Type` | made by the checker (42.7) |
| `Qualifier` | `func(*Package) string` | the text is not kept |
| `TypeString`, `ReflectString` | `(t Type, qf Qualifier, a mem.Allocator = context.allocator) string` | allocates the text in `a`; the work is in `context.temp` |
| `Identical`, `IdenticalIgnoreTags` | `(a, b Type) bool` | |
| `IdentityKey` | `(t Type, a mem.Allocator = context.allocator) string` | allocates the text |
| `HoldsError`, `CarriesError`, `TakesError`, `Default` | `(t Type) bool`, `Default(t Type) Type` | |
| `Object` | `interface { Parent() *Scope; Pos() scanner.Pos; Pkg() *Package; Name() string; Type() Type; Exported() bool; String(a mem.Allocator) string; ... }` | its unexported methods are Go's |
| `Const`, `NewConst` | `NewConst(pos scanner.Pos, pkg *Package, name string, typ Type, val constant.Value, a mem.Allocator = context.allocator) *Const`; `Val() constant.Value` | `constant` is `vare/types/internal/constant` |
| `TypeName`, `NewTypeName` | `NewTypeName(pos scanner.Pos, pkg *Package, name string, typ Type, a mem.Allocator = context.allocator) *TypeName`; `IsAlias() bool` | `IsGeneric` and `Instances` are 42.7 (`generictype.go`) |
| `Var`, `NewVar`, `NewParam`, `NewField`, `NewEmbeddedField` | `NewVar(pos scanner.Pos, pkg *Package, name string, typ Type, a mem.Allocator = context.allocator) *Var` and the same for the others; `Lent()`, `Extern()`, `Embedded()`, `IsField()`, `IsParam()`, `IsResult()`, `Default() ast.Expr` | |
| `Func`, `NewFunc` | `NewFunc(pos scanner.Pos, pkg *Package, name string, sig *Signature, a mem.Allocator = context.allocator) *Func`; `Tags() []*TagName`, `Outcomes() []*TagName`, `Signature() *Signature`, `Extern()`, `Export()`, `NotesCaller()` | |
| `PkgName`, `NewPkgName` | `NewPkgName(pos scanner.Pos, pkg *Package, name string, imported *Package, a mem.Allocator = context.allocator) *PkgName`; `Imported() *Package` | |
| `Builtin`, `Nil` | `Vector() *VectorFunc` | made by the universe |
| `Scope`, `NewScope` | `NewScope(parent *Scope, pos, end scanner.Pos, comment string, a mem.Allocator = context.allocator) *Scope`; `Parent()`, `Len()`, `Names(a mem.Allocator = context.allocator) []string`, `NumChildren()`, `Child(i)`, `Pos()`, `End()`, `Lookup(name) Object`, `LookupParent(name string, pos scanner.Pos) (*Scope, Object)`, `Insert(obj Object) Object`, `String(a) string` | `Insert` makes the table of the scope in the allocator of the context, at the first object |
| `Package`, `NewPackage` | `NewPackage(path, name string, a mem.Allocator = context.allocator) *Package`; `Path()`, `Name()`, `NoStep()`, `Scope()` | `LinkDirectives` and `Includes` are part B (`cdecl.go`) |
| `Universe`, `Unsafe` | `*Scope`, `*Package` | made when the package starts, in the memory of the program; no check frees them |
| `Sizeof`, `Alignof` | `(t Type) int64` | |
| `Offsetsof` | `(s *Struct, a mem.Allocator = context.allocator) []int64` | allocates the list |
| `WordSize` | `const WordSize = 8` | |
| `ExprString` | `(x ast.Expr, a mem.Allocator = context.allocator) string` | allocates the text |
| `RuntimePath` | `const` | declared in `later.vare` until part B |

## Changed

What differs from the Go package beyond the conventions of the library (SPEC §17.1, `std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `source.Pos`, `source.NoPos` | `scanner.Pos`, `scanner.NoPos` | the packages of the front end in Varemara |
| `go/constant` | `vare/types/internal/constant` (Go's `go/constant` ported with the tokens of `vare/token`; the type `*big.Float` replaced by a float of this package) | no `go/constant` in the library, and no `big.Float` (step 19.13); QUESTIONS 641 has the reason for the place and the alternative; its `PORT.md` the differences |
| `String() string` of every type and object | `String(a mem.Allocator) string` | new memory |
| `NewPointer(base)`, `NewConst(...)` and every other constructor that makes a block | the same with `a mem.Allocator = context.allocator` last | new memory (everything of one check is a block of one allocator, which the caller frees all at once by freeing an arena) |
| `NewTuple(vars ...*Var)` | `NewTuple(a mem.Allocator, vars ...*Var)` | the variadic parameter is the last |
| `TypeString(t, qf)`, `ReflectString`, `IdentityKey`, `ExprString`, `unionString`, `Scope.Names`, `Offsetsof` | the same with `a` last | the text or the list is a block of `a`; the work is in `context.temp` |
| `&T{...}` of every type, object and scope | `ptr(a, T{...})` (`memory.vare`) | the address of a literal is that of a variable of the function that wrote it |
| `append(list, x)` on a slice of the package | `appendTo(list, a, x)` (`memory.vare`) | a slice does not grow, and the block of the list is one of an allocator |
| the fields and variables called `cant` and `grows` (`Signature.cant`, `Signature.grows`, `Func.grows`) | `cant_` and `grows_` | `cant` and `grows` are keywords |
| `Typ = [...]*Basic{...}`, `byteType`, `runeType`, `anyType`, `comparableType`, `typeArgError`, `Universe`, `Unsafe` | the same, package variables of Varemara | made when the package starts, in the memory of the program, never freed |
| `map[string]bool{}` and `map[string]*Func{}` in `allMethods` and `identicalInterfaces` | `make(map[...]..., context.temp)` | a map holds the allocator that it was made with |
| `visited = append(visited, t)` of `writeType` | `appendTo(visited, context.allocator, Type(t))` with the allocator of the context set to `context.temp` by `TypeString` | the list lives for the one call |
| `typeWriter` embeds `strings.Builder` | the same | |
| `Func.id()` joins with `+` | `strings.Concat(context.temp, ...)` | `+` of strings is not in the language |
| `sort.Strings` | `sort.Strings` (the library's) | |
| `NewPackage` gives the scope of the package the name "package " + name | `strings.Concat(a, "package ", name)` | |
| a method value `lazy func()` | the same | |

New, unexported (not in Go): `memory.vare` (`sliceHeader`, `grown`, `appendTo`, `ptr`, `cat`, `one`), `later.vare` (above), `sizes.free` (it does nothing: the list is memory of `context.temp`).

## Left out

| What | Why |
|---|---|
| The tests of `internal/types` that check whole packages (`TestSizes`, `TestExprString` of `expr_test.go` partly, `TestInstances` and the others of the 30 files) | they call `Check`, which part B and the later steps bring; the part of `TestExprString` that does not need the checker is ported (`TestExprString` in `types_test.vare`, from the parser) |

Every other name of the Go files of this part is here.

## Errors and their tags

None: no function of the part fails. A mistake in the program that is checked is a diagnostic in the list that the caller gave (part B); out of memory is the panic `out of memory`, as everywhere in the library (SPEC §11).

## Memory

Go's code never frees: the collector does. Here every block that the types, the objects, the scopes and the constants make is **a block of one allocator, the one of the context** (or the parameter `a` of the functions that take one), and the caller frees them all at once by giving an arena (as in `vare/parser`). No type has a `Free`.

- The universe, `Typ` and `Unsafe` are made when the package starts, with the allocator of the program, and live as long as the program: a check never frees or changes them (a `Scope.Insert` into the universe is a bug).
- `TypeString`, `ReflectString`, `IdentityKey`, `ExprString` and `unionString` write into a builder of `context.temp` and copy the result into `a`; `Interface.allMethods` makes its table and its list of paths in `context.temp` and its result in the allocator of the context; `Sizeof` and `Alignof` allocate nothing that stays (the list of the named types that they are inside is in `context.temp`); `Offsetsof` allocates the list.
- `Scope.Insert` makes the table of the scope at the first object, `Scope.Names` the list, `NewScope` the scope and the growth of the list of the children of its parent, in `a`.
- A `Named`'s `lazy` function and the function value `Qualifier` are the caller's.
- `TestEverythingIsOfTheAllocator`: a counting allocator over an arena is the allocator of the context; the work of the test makes at least 20 requests, and the framework finds nothing left that the arena does not hold. `TestOutOfMemory` and `internal/e2e.TestTypesOutOfMemory` refuse each of the 63 requests of the same work in turn (and each of the 263 of the constants').

## SIMD

The functions of this part whose work is a loop over bytes or numbers, and the answer for each: none has a version. `writeType`, `writeIdentityKey`, `identical` and `Sizeof` go over the nodes of a type, a pointer at a time; `Scope.Names` over the names of a table (a sort of strings); `ExprString` over a tree; `basicSize`, `roundUp` and `Offsetsof` over the few fields of a struct; `Bytes` and `MakeFromBytes` of the constants over the words of a number (one word at a time, at most a few); the float of `internal/constant` is a number of at most 512 bits, whose work is in `math/big` (`Lsh`, `Rsh`, `Mul`, `QuoRem` of the library, which have their own versions where they pay). Nothing here runs over a long run of bytes.

## Tests

The Go package has no unit test of its leaves: its 30 test files check whole packages with `Check`, so they come with the parts that have `Check` (part B for `decl_test`, `const_test`, `complex_test`, `context_test`, `struct_test`, `sizes_test`, `types_test` and `errors_test`, and the later steps for the others).

Written for this part, in `types_test.vare` (12 tests): `TestUniverse`, `TestBasicTypes`, `TestTypeStrings` (31 types as `TypeString` and `ReflectString` write them, with the qualifiers), `TestIdentical` (36 pairs, with and without the tags of the fields, and `IdentityKey`), `TestNamedTypes`, `TestInterfaceMethods`, `TestSizes` (32 types, the offsets and the type that holds itself), `TestScopes`, `TestObjects`, `TestExprString` (Go's, with the parser in place of `checkSource`), `TestEverythingIsOfTheAllocator`, `TestOutOfMemory`. The constants (`internal/constant`) have Go's `value_test.go` (`TestNumbers`, `TestOps`, `TestString`, `TestStringLen`, `TestFractions`, `TestBytes`, `TestUnknown`, `TestMakeFloat64`, `TestBitLen`), `TestGolden` (11,093 cases that `go/constant` computes, below), `TestEverythingIsOfTheAllocator` and `TestOutOfMemory`.

## What holds the two to each other

`internal/frontcompat.TestTypesLeaves` runs `dump universe` (the names of the universe and of the package unsafe with what each is and its type, and the kind, name, properties, size and alignment of every basic type) and `dump exprs` (`ExprString` of every expression of a file, in the order of `ast.Inspect`, with its position), over every file of the repository that parses, and compares them with the same text made with `internal/types` (the program `tools/internal/dump`). `internal/frontcompat.TestConstantGolden` writes (`-update-constant`) and checks the file `internal/constant/testdata/ops.txt`, which is what `go/constant` of the Go that built the compiler computes for 39 literals, 13 floats, every operation on every pair that is defined, the comparisons, the unary operations and the shifts. The checking of whole programs is compared in the later steps (`dev check -types`, step 42.7; `internal/frontcompat/{types_test,errors_test}.go`, step 42.8).
