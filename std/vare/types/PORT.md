# `vare/types`, ported (in three parts, steps 42.5, 42.6 and 42.7)

Source: `internal/types` of this repository (the compiler's Go package, 62 files without the tests), and for the constants Go 1.27.3, `reference/go/src/go/constant` (`value.go`, `kind_string.go`, `value_test.go`), BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (see "What holds the two to each other").

The checker of Varemara: the names of a program and the types of its expressions (SPEC §5 to §12). It is ported in the steps 42.5, 42.6 and 42.7, **each file whole in the step that most of it belongs to** (the plan's rule, with the exceptions below), and step 42.5 is done in two commits, **part A** (the leaves: the types, the objects, the scopes, the universe, the sizes, the strings of expressions and the constants) and **part B** (the checking of declarations: `Check`, the declarations of constants, variables, types and functions, the types as the source writes them, the order of initialization). **This commit is part B.** The table below has a row for every Go file: the Varemara file, and `done` or the step that ports it. A file of a later step may be ported **in part** here (the row says `partly` and names what is done): the functions that the files of part B call and that are small and need nothing else (`ident`, `capture`, `unparenExpr`, the functions that make the tags of a function...) are written in the file of the same name, and the later step adds the rest of the file to it. What part B calls of a later file and has not got is in `notyet.vare` (below).

## The files

| Go's file | Lines | Here | Done |
|---|---|---|---|
| `alloc.go` | 479 | `alloc.vare` | 42.6 |
| `assert.go` | 271 | `assert.vare` | 42.6 |
| `assign.go` | 559 | `assign.vare` | partly (part B): `isCall`; the rest is 42.6 |
| `branch.go` | 92 | `branch.vare` | partly (part B): `callsBranch`; the rest is 42.6 |
| `builtins.go` | 464 | `builtins.vare` | 42.6 |
| `call.go` | 661 | `call.vare` | partly (part B): `paramsOf`, `noDefaults`, `defaultValues`, `defaultCycles`; the rest is 42.6 |
| `cant.go` | 143 | `cant.vare` | 42.6 |
| `cdecl.go` | 89 | `cdecl.vare` | part B (done) |
| `check.go` | 484 | `check.vare` | part B (done) |
| `complex.go` | 185 | `complex.vare` | part B (done) |
| `composite.go` | 162 | `composite.vare` | 42.6 |
| `const.go` | 288 | `const.vare` | part B (done) |
| `constraint.go` | 97 | `constraint.vare` | partly: `needsComparable` is done; the methods of the Checker are 42.7 |
| `context.go` | 120 | `context.vare` | part B (done) |
| `decl.go` | 694 | `decl.vare` | part B (done) |
| `directive.go` | 278 | `directive.vare` | partly (part B): `directive`, `notExported`, `isCValue`, `isCName`, `packageDirectives`; the rest is 42.7 |
| `doc.go` | 3 | `doc.vare` | done |
| `dynamic.go` | 200 | `dynamic.vare` | 42.6 |
| `embed.go` | 140 | `embed.vare` | partly (part B): `pathStep` and `Selection.steps`; the rest is 42.7 |
| `errlife.go` | 172 | `errlife.vare` | partly (part B): `asserted`; the rest is 42.6 |
| `errmethods.go` | 118 | `errmethods.vare` | 42.6 |
| `expr.go` | 1056 | `expr.vare` | partly (part B): `lookup`, `lookupScope`, `ident`; the rest is 42.6 |
| `exprstring.go` | 225 | `exprstring.vare` | done |
| `fail.go` | 162 | `fail.vare` | 42.6 |
| `funclit.go` | 172 | `funclit.vare` | partly (part B): `capture`; the rest is 42.6 |
| `generictype.go` | 588 | `generictype.vare` | 42.7 |
| `grow.go` | 63 | `grow.vare` | partly (part B): `DestinyPath`, `fateType`; the rest is 42.6 |
| `ifacetag.go` | 52 | `ifacetag.vare` | part B (done: all of it; it was 42.7's in the table of part A, 52 lines that the check of a declaration calls) |
| `import.go` | 217 | `import.vare` | 42.7 |
| `index.go` | 273 | `index.vare` | 42.6 |
| `infer.go` | 521 | `infer.vare` | 42.7 |
| `initorder.go` | 211 | `initorder.vare` | part B (done) |
| `instantiate.go` | 284 | `instantiate.vare` | partly (part B): `instanceIdent`; the rest is 42.7 |
| `interface.go` | 218 | `interface.vare` | 42.7 |
| `lit.go` | 270 | `lit.vare` | 42.6 |
| `map.go` | 145 | `map.vare` | 42.6 |
| `method.go` | 216 | `method.vare` | 42.7 |
| `methodset.go` | 271 | `methodset.vare` | 42.7 |
| `object.go` | 303 | `object.vare` | done |
| `operand.go` | 135 | `operand.vare` | part B (done) |
| `place.go` | 53 | `place.vare` | 42.6 |
| `reflect.go` | 154 | `reflect.vare` | 42.7 |
| `return.go` | 141 | `return.vare` | partly (part B): `unparenExpr`; the rest is 42.6 |
| `route.go` | 627 | `route.vare` | 42.6 |
| `scope.go` | 125 | `scope.vare` | done |
| `selector.go` | 194 | `selector.vare` | partly (part B): the type `Selection` and its accessors; the rest is 42.6 |
| `sizes.go` | 162 | `sizes.vare` | done |
| `stmt.go` | 719 | `notyet.vare` | partly (part B): `trimTrailingEmptyStmts`, `usage` and `funcBody` for a body without statements, written in `notyet.vare`; the file is 42.6 |
| `string.go` | 148 | `string.vare` | 42.6 |
| `struct.go` | 115 | `struct.vare` | part B (done) |
| `tag.go` | 324 | `tag.vare` | partly (part B): `TagName`, `newTags`, `newOutcomes`, `ownTags`, `stepName`, `unusedTags` and `hasTag` (which is `route.go`'s); the rest is 42.6 |
| `typeparam.go` | 180 | `typeparam.vare` | 42.7 |
| `types.go` | 1150 | `types.vare` | done (all of it) |
| `typeset.go` | 151 | `typeset.vare` | partly: `term`, `isUnion`, `constraintOnly`, `allUnions`, `unionString` and `writeUnion` are done; `union`, `inUnion`, `notInUnion` (the Checker) are 42.7 |
| `typexpr.go` | 530 | `typexpr.vare` | part B (done) |
| `universe.go` | 191 | `universe.vare` | done |
| `vector.go` | 824 | `vector.vare` | 42.7 |

Totals in lines of Go (without the tests): part A 2407, part B 2851 and the parts of the files of later steps that part B has (about 700 lines: `ifacetag.go` 52, and the beginnings of `tag.go`, `call.go`, `expr.go`, `directive.go`, `selector.go`, `embed.go`, `stmt.go`, `funclit.go`, `return.go`, `assign.go`, `branch.go`, `errlife.go`, `grow.go`, `instantiate.go` and `route.go`'s `hasTag`), step 42.6 7668 and step 42.7 3943 less what is already done. QUESTIONS 640 has the reason for the split by file and the places where it differs from the plan; QUESTIONS 642 the partial files.

`typeset.go` and `constraint.go` are ported in **two parts**: the functions that have no Checker (`needsComparable`, `constraintOnly`, `allUnions`, `unionString`, `writeUnion`, `isUnion` and the type `term`) are here, because `types.vare` calls them (the identity of interfaces, `Interface.Empty`); the methods of the Checker (`union`, `inUnion`, `notInUnion`, `constraintType`, `satisfies`, `unsatisfied`) come in step 42.7 into the same two files.

## Not ported yet

`later.vare` is not a file of Go's package. It declares the types that the ported files name and that a later file defines, with the fields that the ported files read. Each is replaced by its own file in the step that ports it, and `later.vare` goes when the last of them has:

| Declared in `later.vare` | Go's file | Step |
|---|---|---|
| `Vector`, `Mask`, `VectorFunc`, `SimdPath` | `vector.go` | 42.7 |
| `lentKind` and its constants | `errlife.go` | 42.6 |
| `SourceRoute` | `route.go` | 42.6 |
| `label`, `labelScope` | `stmt.go` | 42.6 |
| `invalidArg` | `index.go` | 42.6 |
| `Generic`, `generic`, `Instance`, `instCtx`, `instDiag`, `Func.IsGeneric` | `typeparam.go` | 42.7 |
| `GenericType`, `genericType`, `TypeInstance`, `TypeName.IsGeneric` | `generictype.go` | 42.7 |
| `Config`, `importUse` | `import.go` | 42.7 |

`notyet.vare` is not a file of Go's package either. It has the functions of the Checker that the files of part B call and that a later step ports, **each written with a body that panics with `not ported yet: <name> (<file>, step <step>)`** (the plan's rule), but for the ones that the checker needs for a package that has nothing for them to do, which do that and panic for the rest. Step 42.7 leaves none. A program that reaches one of them stops with that panic and exit code 2, so what the checker of this step can check is a package of declarations: types, variables without a value, functions with an empty body, and the directives of C (`testdata/decls`).

| Function | Go's file | Step | Panics when |
|---|---|---|---|
| `addMethod`, `receiver` | `method.go` | 42.7 | always: a method |
| `assignError`, `assignment`, `initVars` | `assign.go` | 42.6 | always: a variable or a constant with a value |
| `takeError` | `cant.go` | 42.6 | always: a variable with a call as its value |
| `convertUntyped`, `expr`, `exprOrType`, `rawExpr` | `expr.go` | 42.6 | always: an array length, a constant, a value |
| `exprFor` | `lit.go` | 42.6 | always: a variable with a value |
| `exprList`, `multiExpr`, `use` | `call.go` | 42.6 | always |
| `selector` | `selector.go` | 42.6 | always: `pkg.T` as a type |
| `funcBody` | `stmt.go` | 42.6 | the body has a statement; for an empty body it does what the real one does (the check of `missing return` and of the variables that were declared and not used) |
| `cpuDecl`, `externDecl`, `exportDecl`, `callerDecl` | `directive.go` | 42.7 | always: a function with that directive |
| `genericDecl` | `typeparam.go` | 42.7 | always: a function with type parameters |
| `genericReceiver` | `generictype.go` | 42.7 | for a method; answers no for a function |
| `genericTypeDecl`, `instanceType` | `generictype.go` | 42.7 | always: a generic type, and `T[int]` as a type |
| `genericTypeOf` | `generictype.go` | 42.7 | never: it is ported; no type is generic until `genericTypeDecl` is |
| `instanceNote` | `instantiate.go` | 42.7 | always, and unreachable: `check.inst` is nil until 42.7 |
| `embeddedField` | `embed.go` | 42.7 | always: an embedded field |
| `interfaceMethods`, `union` | `interface.go`, `typeset.go` | 42.7 | always: an interface that embeds another, and a list of types |
| `importDecl` | `import.go` | 42.7 | always: an import |
| `importConflicts`, `unusedImports` | `import.go` | 42.7 | never, while no import gets by `importDecl` |
| `declareVectors` | `vector.go` | 42.7 | always: the package `simd` itself |

`Package.NoStep` is set by `packageDirectives`, and `Func.Tags`, `Func.Outcomes`, `Var.Lent` and the like are fields that part B fills in.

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
| `RuntimePath`, `CancelPath`, `DestinyPath` | `const` | the import paths of the packages that have the types of `context.allocator`, `context.cancel` and `context.fate` |
| `Check` | `Check(files []*ast.File, set *scanner.Set, diags *scanner.Diagnostics, a mem.Allocator = context.allocator) *Result` | checks the files as one package that imports nothing; a mistake of the program is a diagnostic in `diags`; **allocates everything that the check makes in `a`** (the package, its objects, types, scopes, `Info` and the tables of the checker), which the caller frees all at once by freeing the arena that `a` is |
| `Config`, `Config.Check` | `Config{Path, Name string; Imports map[string]*Package; Runtime *Package; Std bool}`; `(conf *Config) Check(files, set, diags, a = context.allocator) *Result` | the same with the packages that the files may import; `Config` is declared in `later.vare` (step 42.7 has its file) |
| `Result` | `Pkg *Package`, `Info *Info`, `Files() []*ast.File` | |
| `Info` | `Types map[ast.Expr]TypeAndValue`, `Defs`, `Uses map[*ast.Ident]Object`, `Scopes map[ast.Node]*Scope`, `Selections`, `SliceLits`, `Captures`, `Implicits`, `PrintsFloat`, `WritesErrorJSON`, `ErrorCalls`, `Instances`, `Routes`, `InitOrder []*Initializer`; `TypeOf(e ast.Expr) Type`, `ObjectOf(id *ast.Ident) Object` | the maps are blocks of `a`; the ones that part B does not fill (`Selections`, `SliceLits`, `Implicits`, `ErrorCalls`, `Instances`, `Routes`) are empty |
| `TypeAndValue` | `Type Type`, `Value constant.Value`; `IsVoid`, `IsType`, `IsBuiltin`, `IsValue`, `IsNil`, `IsConst`, `Addressable` | |
| `Initializer` | `Lhs []*Var`, `Rhs ast.Expr` | |
| `Comparable` | `(t Type) bool` | whether `==` is defined on the type |
| `CDirective` | `Pos scanner.Pos`, `Args string`; `Package.LinkDirectives()`, `Package.Includes()` | |
| `Selection` | `Recv()`, `Obj()`, `Method()`, `MethodExpr()`, `Index()`, `Path()`, `Indirect()` | made by the check of a selector (42.6); `Info.Selections` is empty until then |
| `TagName` | `Owner() string`, `Lit() *ast.FuncLit`, `Outcome() bool`, `Interface() (*Interface, string)`, `String(a)` | a tag after `cant` or `grows`; it is an `Object` |
| `SourceRoute` | declared in `later.vare` | step 42.6 |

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

Part B:

| Go | Here | Why |
|---|---|---|
| `Check(files, set, diags)`, `(*Config).Check(files, set, diags)` | the same with `a` last; `context.allocator = a` inside, for the check and everything that it calls | the package, its objects, types, scopes, `Info` and the tables of the checker are blocks of `a` |
| `*source.Set`, `*source.Diagnostics`, `source.Pos`, `source.NoPos` | `*scanner.Set`, `*scanner.Diagnostics`, `scanner.Pos`, `scanner.NoPos` | the packages of the front end in Varemara |
| `type context struct` (the place of the checker), embedded in `Checker`; `check.context = context{...}`; the parameter `context string` of `initVar` | `type checkContext struct`, embedded in `Checker`; `check.checkContext = checkContext{...}`; the parameter `where` | `context` is a keyword |
| the parameters `cant` and `grows` of `newTags`, `newOutcomes` and `interfaceTags` | `clause` | `cant` and `grows` are keywords |
| `check.later(func() {...})`: a closure that runs after the declarations | `check.later(f delayedCheck)`: an interface with `run(check *Checker)`; one type for each closure, with the variables that it held as fields: `constraintOnlyCheck` and `mapKeyCheck` (`typexpr.vare`), `embeddedCheck` and `interfaceMethodsCheck` (`typexpr.vare`), `bodyCheck` (`decl.vare`) and `defaultCheck` (`call.vare`) | a closure of Varemara holds the variables of the function that made it where they are (SPEC §5.2) and is valid while that function runs; these run after it has returned (QUESTIONS 643) |
| the closures that call themselves: `visit` of `defaultCycles`, `collect` of `usage` | `defaultWalk.visit` (a type with the state), `collectUnused` (a function) | |
| the closure `round` of `representableConst` | `roundFloat32` and `roundFloat64` | it is not used after the function returns, but two functions are plainer than a variable of a function type |
| `goToken` (`token.Kind` to `go/token.Token`) | not needed | `internal/constant` has the tokens of `vare/token` |
| `fmt.Sprintf` in `check.sprintf` | `fmt.SprintfIn(context.temp, ...)` after each argument is turned into text (`ExprString(x, context.temp)`, `operandString`, `typeString`, `Value.String(context.temp)`) | the text of a message is memory of `context.temp`; `Diagnostics.Add` copies it |
| `TypeString(t, qf)`, `ExprString(e)`, `x.String()` of an operand, in a message | the same with `context.temp` as `a`; `(x *operand) String(a)` | |
| `map[K]V{}` of the checker's tables (`Info`, `objMap`, `untyped`, `isPanic`, `defaultCalls`, `lits`, `declInfo.deps`) | `make(map[K]V, context.allocator)`; of what lives for one call (the `seen` sets, the graph of `initOrder`) `make(map[K]V, context.temp)` | a map holds the allocator that it was made with |
| `&T{...}` | `ptr(context.allocator, T{...})` or the constructor (`NewArray`, `NewSlice`, `NewMap`, `NewPointer`...) | |
| `append(list, x)` | `appendTo(list, context.allocator, x)` (or `context.temp` for what lives for one call); `append(x[:n:n], y...)` | `joined(a, x, y)`, `appendAll` (`memory.vare`) |
| `heap.Pop(&pq).(*graphNode)`, `Push(any)`, `Pop() any` of `nodeQueue` | `heap.Pop[*graphNode](&pq)`, `Push(*graphNode)`, `Pop() *graphNode` | the heap of the library is generic |
| `strings.Join(list, sep)`, `strings.Fields(s)`, `a + b` of strings | with `context.temp` as the allocator, and `cat(...)` | `+` of strings is not in the language |
| `sort.Slice` of a list of objects | the same | |
| `(check *Checker) skip`, `notYet` | the same | kept for the files of the later steps |
| the field `Checker.delayed []func()` | `[]delayedCheck` | |
| the order of the keys of a Go map in `for p := range n.pred` | the order of the map of Varemara | the results do not depend on it: the algorithm sorts or takes the least |

New, unexported (not in Go): `memory.vare` (`sliceHeader`, `grown`, `appendTo`, `appendAll`, `joined`, `ptr`, `cat`, `one`), `notyet.vare` (the functions that panic, `notPorted`), `later.vare` (above), `sizes.free` (it does nothing: the list is memory of `context.temp`).

## Left out

| What | Why |
|---|---|
| The tests of `internal/types` that check programs with expressions: `decl_test.go` (`TestDeclarationOrder`, `TestFuncSignatures`, `TestVariables`, `TestDeclarationMistakes`, `TestInfo`, `TestIsResult`), `const_test.go`, `complex_test.go`, `context_test.go`, `sizes_test.go`, `print_test.go`, the rest of `types_test.go` (`TestScope` and `TestUniverse` are part A's own tests), `expr_test.go` and the tests of the files of steps 42.6 and 42.7 | they call `Check` on programs that need `expr`, `stmt`, `assign` and the rest of step 42.6, or methods and imports (step 42.7), which stop with `not ported yet`; each is ported with the file that it needs, and step 42.8 runs the whole of them |
| `TestPackageClause` | its program has `var a = 1`; the test `TestPackageNames` has the same cases with declarations of types |
| In the tests that are ported (`gotests_test.vare`): the cases with an array length (`[4]byte`, `[2 * N]int`, `[N][2]bool`, `[4]int` and the like), with a default value (`Split(s string, sep string = ",")`) and with an embedded interface (`interface{ Closer; Flush() }`): 5 of the 42 of `TestTypeString`, 7 of the 62 of `TestIdentical`, 1 of the 13 of `TestIdentityKey` | an array length is a constant expression, a default value an expression, and an embedded interface needs `interfaceMethods` (step 42.7) |
| The programs of `testdata/errors` that have an import, an expression, a method or a body with statements | the checker of this step stops with `not ported yet`; `testdata/files.txt` lists the two that it can check, and step 42.8 checks every one |

Every other name of the Go files of part B is here.

## Errors and their tags

None: no function of the package fails. A mistake in the program that is checked is a diagnostic in the list that the caller gave (`Check`); out of memory is the panic `out of memory`, as everywhere in the library (SPEC §11); a program that reaches a function of a later step is the panic `not ported yet: ...` (above).

## Memory

Go's code never frees: the collector does. Here every block that the types, the objects, the scopes and the constants make is **a block of one allocator, the one of the context** (or the parameter `a` of the functions that take one), and the caller frees them all at once by giving an arena (as in `vare/parser`). No type has a `Free`.

- The universe, `Typ` and `Unsafe` are made when the package starts, with the allocator of the program, and live as long as the program: a check never frees or changes them (a `Scope.Insert` into the universe is a bug).
- `TypeString`, `ReflectString`, `IdentityKey`, `ExprString` and `unionString` write into a builder of `context.temp` and copy the result into `a`; `Interface.allMethods` makes its table and its list of paths in `context.temp` and its result in the allocator of the context; `Sizeof` and `Alignof` allocate nothing that stays (the list of the named types that they are inside is in `context.temp`); `Offsetsof` allocates the list.
- `Scope.Insert` makes the table of the scope at the first object, `Scope.Names` the list, `NewScope` the scope and the growth of the list of the children of its parent, in `a`.
- A `Named`'s `lazy` function and the function value `Qualifier` are the caller's.
- Part B: `Check` and `Config.Check` set `context.allocator = a` and the whole check makes its blocks there: the package, the objects, the scopes, `Info` and its maps, the declarations (`declInfo`), the `delayedCheck`s, the lists of the checker. What lives for one call is in `context.temp`: the `seen` sets of a struct, of the parameters, of the tags; the dependency graph of `initOrder`; the path of `validType`; the text of a message (`sprintf`, `TypeString`, `ExprString`, `posString`, `cat`). A check that finds no mistake writes no message, but makes the sets: **the caller frees `context.temp` when the check is done**. The constants that an operation makes (`internal/constant`) are blocks of the allocator of the context too.
- `TestEverythingIsOfTheAllocator`: a counting allocator over an arena is the allocator of the context; the work of the test makes at least 20 requests, and the framework finds nothing left that the arena does not hold. `TestOutOfMemory` and `internal/e2e.TestTypesOutOfMemory` refuse each of the 63 requests of the same work in turn (and each of the 263 of the constants').

## SIMD

The functions of this package whose work is a loop over bytes or numbers, and the answer for each: none has a version. Part A's: `writeType`, `writeIdentityKey`, `identical` and `Sizeof` go over the nodes of a type, a pointer at a time; `Scope.Names` over the names of a table (a sort of strings); `ExprString` over a tree; `basicSize`, `roundUp` and `Offsetsof` over the few fields of a struct; `Bytes` and `MakeFromBytes` of the constants over the words of a number; the float of `internal/constant` is a number of at most 512 bits, whose work is in `math/big`. Part B's: `collectObjects`, `packageObjects`, `objDecl`, `typInternal`, `structType`, `collectParams`, `validType`, `isComparable` and `initOrder` go over the declarations, the fields and the nodes of a type, a pointer and a map lookup at a time; `isHeader` and `isCName` over the few bytes of a name; `representableConst` over the words of one constant. Nothing here runs over a long run of bytes.

## Tests

The Go package has no unit test of its leaves: its 30 test files check whole packages with `Check`. The ones that can run with the checker of part B (declarations of types only) are in `gotests_test.vare` with Go's names (`TestTypeString`, `TestNamedTypes`, `TestIdentical`, `TestIdentityKey`, `TestStructIdentity`, `TestNoStepDirective`; `Declared` is added to the names of those that part A's own tests have), the others come with the steps that port what they need (see "Left out").

Written for part A, in `types_test.vare` (12 tests): `TestUniverse`, `TestBasicTypes`, `TestTypeStrings` (31 types as `TypeString` and `ReflectString` write them, with the qualifiers), `TestIdentical` (36 pairs, with and without the tags of the fields, and `IdentityKey`), `TestNamedTypesBuilt`, `TestInterfaceMethods`, `TestSizes` (32 types, the offsets and the type that holds itself), `TestScopes`, `TestObjects`, `TestExprString` (Go's, with the parser in place of `checkSource`), `TestEverythingIsOfTheAllocator`, `TestOutOfMemory`. The constants (`internal/constant`) have Go's `value_test.go`, `TestGolden` (11,093 cases that `go/constant` computes), `TestEverythingIsOfTheAllocator` and `TestOutOfMemory`.

Written for part B, in `check_test.vare` (33 tests): `TestDecls` (the 10 programs of `testdata/decls`, each against its golden file: the diagnostics, line for line, the names of the package with their types, and how many things the checker recorded), `TestPackageNames` (4 cases: the clauses of the files, `_test` files and a name declared in two files), `TestCollectObjects` (what is collected from constants in groups, shared values, types, functions, `init` and methods, and the scope that they get), `TestArity` (names and values that do not match), `TestInitConstAndVar` and `TestDeclarations` (`initConst`, `initVar`, `constDecl`, `varDecl` and `addDeclDep` for what they do before an expression is needed), `TestCollectParams` (defaults and `...`, the scope of the function), `TestNoDefaults`, `TestUsage` (the variables that were declared and never used), `TestJoined`, `TestDeclare`, `TestStepName`, `TestOverflowRounds`, `TestDefaultCycles`, `TestCallsBranch`, `TestFuncTags` (the tags of a function and its signature), `TestIdent` (an identifier for every kind of object, the dependencies it adds, the captures of a literal), `TestContextFields` (the five fields of the context and the packages they come from), `TestValidCycle` and `TestCycleError` (which cycles of declarations are allowed, and their messages), `TestValidType` (types that hold themselves through structs, arrays, pointers, slices, maps and another package), `TestErrorf` (`sprintf` with every kind of argument, `errpos`, `posString`, `notExported`, `skip`, `notYet` and the untyped expressions), `TestHasNilComparable` (19 types), `TestLookupFunc`, `TestCDirectives` (the links and includes of a package, `isHeader`, `isCName`, `isCValue`), `TestRepresentable` (43 constants against the types: the code and the value that `go/constant` and the compiler give, the three causes of the messages, float32 rounding), `TestOverflow` (14 cases), `TestOperandString` (16 operands), `TestTypeAndValue`, `TestInfo`, `TestInitOrder` (12 programs: the order, the functions that connect, a diamond, cycles of 1, 2 and 3 and through a function, with their messages), `TestInitOrderShared` (`var a, b = f()`), `TestPackedStruct` (14 places and the promoted methods), `TestCheckEverythingIsOfTheAllocator` (a counting allocator over an arena; the framework finds nothing left that the arena does not hold) and `TestCheckOutOfMemory` (the failing allocator: `internal/e2e.TestTypesOutOfMemory/check` refuses each of the 1,328 requests of the check of two packages natively and, in four places, with gcc and its sanitizers). The expected values of `TestRepresentable`, `TestInitOrder`, `TestValidType`, `TestCycleError` and `TestOperandString` were checked against `internal/types` itself (a throw-away Go test that wrote them).

## What holds the two to each other

`internal/frontcompat.TestTypesLeaves` runs `dump universe` (the names of the universe and of the package unsafe with what each is and its type, and the kind, name, properties, size and alignment of every basic type) and `dump exprs` (`ExprString` of every expression of a file, in the order of `ast.Inspect`, with its position), over every file of the repository that parses, and compares them with the same text made with `internal/types` (the program `tools/internal/dump`). `internal/frontcompat.TestConstantGolden` writes (`-update-constant`) and checks the file `internal/constant/testdata/ops.txt`, which is what `go/constant` of the Go that built the compiler computes for 39 literals, 13 floats, every operation on every pair that is defined, the comparisons, the unary operations and the shifts. The checking of whole programs is compared in the later steps (`dev check -types`, step 42.7; `internal/frontcompat/{types_test,errors_test}.go`, step 42.8).

Part B: `internal/frontcompat.TestTypesDecls` writes (`-update-decls`) and checks the golden files of `testdata/decls`: each is what `internal/types` finds out about the program (the names with their types and what the checker recorded, made in the test) and what `varemara dev check` prints for it (the diagnostics and the exit code); the test then runs `dump check` (the program `tools/internal/dump`, which checks the files with `vare/types`) and requires the same bytes. `TestTypesErrorFiles` does the same for the programs of `testdata/errors` that `testdata/files.txt` lists (the diagnostics are the compiler's, line for line); the list never gets shorter, and step 42.8 checks every program without it. `TestDecls` of this package reads the same golden files.
