# `vare/types`, ported (in steps 42.5, 42.6 and 42.7, five commits)

Source: `internal/types` of this repository (the compiler's Go package, 62 files without the tests), and for the constants Go 1.27.3, `reference/go/src/go/constant` (`value.go`, `kind_string.go`, `value_test.go`), BSD 3-Clause, see `third_party/go/LICENSE` and `NOTICE`. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`). What holds it to the original is `internal/frontcompat` (see "What holds the two to each other").

The checker of Varemara: the names of a program and the types of its expressions (SPEC §5 to §12). It is ported in the steps 42.5, 42.6 and 42.7, **each file whole in the step that most of it belongs to** (the plan's rule, with the exceptions below). Step 42.5 was two commits, **part A** (the leaves: the types, the objects, the scopes, the universe, the sizes, the strings of expressions and the constants) and **part B** (the checking of declarations: `Check`, the declarations of constants, variables, types and functions, the types as the source writes them, the order of initialization), and step 42.6 is two too (QUESTIONS 650): **part A** (the checking of expressions: operators, calls, conversions, builtins, literals, selectors, indexes, maps, allocation, routes, the search through embedded fields) and **part B** (statements, `return`, `fail`, `grow`, function literals, type assertions and type switches). **This commit is part B of step 42.6** (part A is the commit before it). The table below has a row for every Go file: the Varemara file, and `done` or the step that ports it. A file of a later step may be ported **in part** here (the row says `partly` and names what is done): the functions that the files of part B call and that are small and need nothing else (`ident`, `capture`, `unparenExpr`, the functions that make the tags of a function...) are written in the file of the same name, and the later step adds the rest of the file to it. What part B calls of a later file and has not got is in `notyet.vare` (below).

## The files

| Go's file | Lines | Here | Done |
|---|---|---|---|
| `alloc.go` | 479 | `alloc.vare` | 42.6 part A (done; `deferStmt` and the returned addresses are in it, part B's `stmt` calls them) |
| `assert.go` | 271 | `assert.vare` | 42.6 (done: `commaOk` and `isCommaOk` in part A, the assertion, the type switch and its cases in part B) |
| `assign.go` | 559 | `assign.vare` | 42.6 part A (done) |
| `branch.go` | 92 | `branch.vare` | 42.6 (done: `callsBranch` in 42.5 part B, `givesNames` in 42.6 part A, `branchCall` and `branchName` in part B) |
| `builtins.go` | 464 | `builtins.vare` | 42.6 part A (done) |
| `call.go` | 661 | `call.vare` | 42.6 part A (done) |
| `cant.go` | 143 | `cant.vare` | 42.6 part A (done) |
| `cdecl.go` | 89 | `cdecl.vare` | part B (done) |
| `check.go` | 484 | `check.vare` | part B (done) |
| `complex.go` | 185 | `complex.vare` | part B (done) |
| `composite.go` | 162 | `composite.vare` | 42.6 part A (done) |
| `const.go` | 288 | `const.vare` | part B (done) |
| `constraint.go` | 97 | `constraint.vare` | 42.7 part B (done: `needsComparable` in 42.5 part A, the methods of the Checker in 42.7) |
| `context.go` | 120 | `context.vare` | part B (done) |
| `decl.go` | 694 | `decl.vare` | part B (done) |
| `directive.go` | 278 | `directive.vare` | 42.7 part A (done: `directive`, `notExported`, `isCValue`, `isCName`, `packageDirectives` in 42.5 part B; `cpuDecl`, `externDecl`, `exportDecl`, `callerDecl`, `funcAddr` and `CPUFeatures` in 42.7) |
| `doc.go` | 3 | `doc.vare` | done |
| `dynamic.go` | 200 | `dynamic.vare` | 42.6 part A (done) |
| `embed.go` | 140 | `embed.vare` | 42.6 part A (done; the rest of the file, with `embeddedField` and `promotedName`, was 42.7's in the table of part B) |
| `errlife.go` | 172 | `errlife.vare` | 42.6 part A (done) |
| `errmethods.go` | 118 | `errmethods.vare` | 42.6 part A (done) |
| `expr.go` | 1056 | `expr.vare` | 42.6 part A (done) |
| `exprstring.go` | 225 | `exprstring.vare` | done |
| `fail.go` | 162 | `fail.vare` | 42.6 part B (done) |
| `funclit.go` | 172 | `funclit.vare` | 42.6 (done: `capture` in 42.5 part B, `funcScope` and `methodExpr` in part A, `funcLit` and `returnedClosures` in part B) |
| `generictype.go` | 588 | `generictype.vare` | 42.7 part B (done) |
| `grow.go` | 63 | `grow.vare` | 42.6 (done: `DestinyPath` and `fateType` in 42.5 part B, `growStmt` in part B) |
| `ifacetag.go` | 52 | `ifacetag.vare` | part B (done: all of it; it was 42.7's in the table of part A, 52 lines that the check of a declaration calls) |
| `import.go` | 217 | `import.vare` | 42.7 part A (done: `hidden` in 42.6 part A; `Config`, `importUse`, `importDecl`, `importConflicts`, `unusedImports`, `qualified` in 42.7) |
| `index.go` | 273 | `index.vare` | 42.6 part A (done) |
| `infer.go` | 521 | `infer.vare` | 42.7 part B (done: `genericCallee` in 42.6 part A) |
| `initorder.go` | 211 | `initorder.vare` | part B (done) |
| `instantiate.go` | 284 | `instantiate.vare` | 42.7 part B (done: `instanceIdent` in 42.5 part B) |
| `interface.go` | 218 | `interface.vare` | 42.7 part A (done: `methodSet`, `wrongMethod`, `signatureString`, `returnedInterface`, `pointerShaped` in 42.6 part B; `implements`, `interfaceMethods`, `NumMethods`, `MethodIndex`, `Implements`, `missingMethod` in 42.7) |
| `lit.go` | 270 | `lit.vare` | 42.6 part A (done) |
| `map.go` | 145 | `map.vare` | 42.6 part A (done) |
| `method.go` | 216 | `method.vare` | 42.7 part A (done) |
| `methodset.go` | 271 | `methodset.vare` | 42.6 part A (done; it was 42.7's: the search of a field needs it) |
| `object.go` | 303 | `object.vare` | done |
| `operand.go` | 135 | `operand.vare` | part B (done) |
| `place.go` | 53 | `place.vare` | 42.6 part A (done; its `resumeStmt` calls `stmtList` of part B) |
| `reflect.go` | 154 | `reflect.vare` | 42.7 part A (done) |
| `return.go` | 141 | `return.vare` | 42.6 (done: `unparenExpr` in 42.5 part B, the rest in part B) |
| `route.go` | 627 | `route.vare` | 42.6 part A (done) |
| `scope.go` | 125 | `scope.vare` | done |
| `selector.go` | 194 | `selector.vare` | 42.6 part A (done) |
| `sizes.go` | 162 | `sizes.vare` | done |
| `stmt.go` | 719 | `stmt.vare` | 42.6 (done: `stmtContext`, `openScope`, `closeScope` in part A, everything else in part B; the stubs of part A's `notyet.vare` (`funcBody`, `usage`, `trimTrailingEmptyStmts`, `stmtList`) are gone) |
| `string.go` | 148 | `string.vare` | 42.6 part A (done) |
| `struct.go` | 115 | `struct.vare` | part B (done) |
| `tag.go` | 324 | `tag.vare` | 42.6 part A (done) |
| `typeparam.go` | 180 | `typeparam.vare` | 42.7 part B (done) |
| `types.go` | 1150 | `types.vare` | done (all of it) |
| `typeset.go` | 151 | `typeset.vare` | 42.7 part B (done: `term`, `isUnion`, `constraintOnly`, `allUnions`, `unionString` and `writeUnion` in 42.5 part A, the Checker's `union`, `inUnion`, `notInUnion` in 42.7) |
| `typexpr.go` | 530 | `typexpr.vare` | part B (done) |
| `universe.go` | 191 | `universe.vare` | done |
| `vector.go` | 824 | `vector.vare` | 42.7 part B (done: `asVector`, `asMask`, `pointedVector`, `isVectorElem`, `isElemOfVector`, `vectorConversion` in 42.6 part A) |

Totals in lines of Go (without the tests): step 42.5 part A 2407 and part B 2851, step 42.6 7668 (part A about 5,300, part B the rest), step 42.7 3943 less what is already done. QUESTIONS 640 has the reason for the split of step 42.5, QUESTIONS 642 the partial files and QUESTIONS 650 the split of step 42.6 and the files that moved between the steps (`methodset.go`, the rest of `embed.go` and the pure helpers of `vector.go`, which an expression needs).

`typeset.go` and `constraint.go` are ported in **two parts**: the functions that have no Checker (`needsComparable`, `constraintOnly`, `allUnions`, `unionString`, `writeUnion`, `isUnion` and the type `term`) are here, because `types.vare` calls them (the identity of interfaces, `Interface.Empty`); the methods of the Checker (`union`, `inUnion`, `notInUnion`, `constraintType`, `satisfies`, `unsatisfied`) came in step 42.7 part B into the same two files.

## Not ported yet

Nothing: every file of `internal/types` is here, and every row of the table above is done but for the step that says it is not (part C of step 42.7 has `std/vare/load`, which loads the packages that a program imports, `dump types` and `varemara dev check -types`). `later.vare` (the types that the ported files named and a later file defined) and `notyet.vare` (the functions that panic with `not ported yet`) are gone: part A of step 42.7 emptied `notyet.vare` but for `genericReceiver` and `useMethod`, and part B ported the files of both.

`Package.NoStep` is set by `packageDirectives`, and `Func.Tags`, `Func.Outcomes`, `Var.Lent` and the like are fields that part B of step 42.5 fills in.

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
| `Info` | `Types map[ast.Expr]TypeAndValue`, `Defs`, `Uses map[*ast.Ident]Object`, `Scopes map[ast.Node]*Scope`, `Selections`, `SliceLits`, `Captures`, `Implicits`, `PrintsFloat`, `WritesErrorJSON`, `ErrorCalls`, `Instances`, `Routes`, `InitOrder []*Initializer`; `TypeOf(e ast.Expr) Type`, `ObjectOf(id *ast.Ident) Object` | the maps are blocks of `a`; `Selections`, `Routes`, `SliceLits`, `Captures`, `Implicits`, `ErrorCalls`, `PrintsFloat` and `WritesErrorJSON` are filled by the check of expressions (42.6 part A); `Instances` is filled by the check of a generic function (`instantiate`, `genericCall`: 42.7 part B) |
| `TypeAndValue` | `Type Type`, `Value constant.Value`; `IsVoid`, `IsType`, `IsBuiltin`, `IsValue`, `IsNil`, `IsConst`, `Addressable` | |
| `Initializer` | `Lhs []*Var`, `Rhs ast.Expr` | |
| `Comparable` | `(t Type) bool` | whether `==` is defined on the type |
| `CDirective` | `Pos scanner.Pos`, `Args string`; `Package.LinkDirectives()`, `Package.Includes()` | |
| `Selection` | `Recv()`, `Obj()`, `Method()`, `MethodExpr()`, `Index()`, `Path()`, `Indirect()` | made by the check of a selector (42.6 part A) |
| `Generic`, `GenericType` | `Func() *Func`, `Obj() *TypeName` | the types of the name of a generic function and of a generic type before they have type arguments (42.7 part B) |
| `Func.IsGeneric`, `TypeParams`, `Instance`, `Instances`; `TypeName.IsGeneric`, `Instances`; `Named.Instance` | `TypeParams() []string`, `Instance() *Instance`, `Instances() []*Func` / `[]*Named` | what a generic function or type has: its type parameters and each instance, in the order of the first use |
| `Instance`, `TypeInstance` | `Origin`, `Recv`, `TypeArgs`, `Decl`, `Info` / `Origin`, `TypeArgs` | what makes a function or a type an instance of a generic one |
| `Vector`, `Mask`, `Vectors`, `Masks`, `VectorFunc`, `VectorOp`, `SimdPath` | `Elem()`, `Len()`, `Name()`, `Mask()`, `Bits()`; `Op()`, `Name()`, `Needs()`, `Params()`, `Pure()` | the types of the package `simd` and what a function or a method of it does (42.7 part B) |
| `CPUSet`, `CPUFeatures` | `All()`, `Has(g)`, `Names()`; `CPUFeatures(d *ast.FuncDecl) CPUSet` | the features that `//vare:cpu` names (QUESTIONS 660) |
| `ExportedMethods`, `MethodSet`, `Promotion`, `Implements`, `LookupMethod`, `LookupPromoted`, `Signature.WithReceiver`, `WithoutReceiver` | | what reflect is told (42.7 part A) |
| `TagName` | `Owner() string`, `Lit() *ast.FuncLit`, `Outcome() bool`, `Interface() (*Interface, string)`, `String(a)` | a tag after `cant` or `grows`; it is an `Object` |
| `SourceRoute` | `Text(a mem.Allocator = context.allocator) string`, the steps of a route | a route literal as the source writes it (`route.vare`); the text is a block of `a` (QUESTIONS 653) |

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

Part A of step 42.6:

| Go | Here | Why |
|---|---|---|
| `check.later(func() {...})` of the check of an embedded field (`embed.go`) | the `delayedCheck` type `embeddedFieldCheck` | a closure is valid while its function runs (QUESTIONS 643) |
| `NewTuple(vars...)` kept the list | `NewTuple` copies the list into `a` | a variadic list is made in the frame of the caller (QUESTIONS 652) |
| `MakeString(r.Text())`, `MakeString(string(rune))` | the text is made in `context.allocator` (`SourceRoute.Text(a)`, `strings.FromBytes(..., context.allocator)`) | `MakeString` keeps its argument and `Info` keeps the constant (QUESTIONS 653) |
| `errorMethodID`'s table (a map from names to ids) | a `switch` on the name | a package-level map is not a constant in the language |
| `slices.Clone(path)`, `append(path[:len(path):len(path)], i)`, `slices.Insert` in `methodset.go` and `embed.go` | `copyPath` and `pathWith` (`methodset.vare`) with the allocator of the context | no `slices` package here, and the list is kept by a `Selection` |
| `&Selection{...}`, `&operand{...}`, `&exprInfo{...}` | `ptr(context.allocator, T{...})` | the address of a literal is that of a variable of the function |
| the fields `cant` and `grows` of `Signature` and `Func`, read in `cant.go` and `call.go` | `cant_` and `grows_` | keywords |
| `go/constant`'s `MakeFromLiteral` with `0b101i` and `0o17i` | the fix of QUESTIONS 651 in `internal/constant` | the constants of part A of step 42.5 did not read the prefixes `0b` and `0o` of an imaginary literal |

Part B of step 42.6:

| Go | Here | Why |
|---|---|---|
| `if l != nil { push(l); defer pop() }` in `labeledStmt` | the `defer` stands at the level of the function, and tests whether the label was pushed | `defer` ends with its block (SPEC P11): QUESTIONS 655 |
| `&label{...}`, `&labelScope{...}`, `&ast.BasicLit{...}`, `&ast.Ident{...}`, `&ast.TagCall{...}`, `&declInfo{...}` | `ptr(context.temp, label{...})` for what lives for the body (the labels), `ptr(context.allocator, T{...})` for what `Info` or the tree keeps (the literal `1` of `x++`, the identifier `true` of a switch without a tag, the call that `fail X` becomes, the declaration of a local type) | the address of a literal is that of a variable of the function that wrote it (QUESTIONS 643, 652) |
| `map[string]*label{}`, `map[string][]seenCase{}`, `map[string]bool{}` of `metaPairs`, `map[string]scanner.Pos{}` of `switchStmt` | `make(map[K]V, context.temp)` | the map is for one statement |
| `*seen = append(*seen, ...)`, `vars = append(vars, obj)` of the type switch, `seen[key] = append(seen[key], ...)` of the switch on values | `appendTo(list, context.temp, x)` | lists for one statement; the variables that a type switch declares are in the scope and the `Implicits` table, which are blocks of the allocator of the context |
| `directives = append(directives[:n:n], s.Directives...)` of `declStmt` | `joined(context.allocator, directives, s.Directives)` | a declaration of a type keeps its directives |
| `check.objPath = append(check.objPath, obj)` | `appendTo(check.objPath, context.allocator, Object(obj))` | the list is of `Object` |
| `s.Tok.String()` (the text of an operator in a message), `v.val.ExactString()` | `s.Tok.String(context.temp)`, `ExactString(context.temp)` | the text is of `context.temp` |
| `var unused []*Var; var collect func(...)` of `usage` (a closure that calls itself) | `collectUnused(scope, list)` (a function, in `notyet.vare` of part A, now in `stmt.vare` with `usage`) | a closure that calls itself holds its own variable; two functions are plainer |
| `seen *[]seenType` of `caseTypes` | the same, and the list is of `context.temp` | |
| `impossibleAssertion` builds a map of the methods of `x` and compares | the same with `make(map[string]*Func, context.temp)` and `context.allocator = context.temp` for the whole function | the text is the cause of a message |
| `Interface.methodSet()` sorts the list of `allMethods` | the same; `allMethods` makes its list in the allocator of the context | |
| the test files: `mustCheck`, `lineOf(t, src, node)` | `mustCheckOne` and `(c checked) lineOf(node)` in `stmt_test.vare` | `mustCheck` of `gotests_test.vare` has the other meaning (a list of sources and a package) |

New, unexported (not in Go): `cpu.vare` (the set of features of processors that `//vare:cpu` names, `parseCPU` and `knownCPU`: the part of `internal/cpu` that a type check needs; the features of the processor that runs the compiler are for the lowering), `memory.vare` (`sliceHeader`, `grown`, `appendTo`, `appendAll`, `joined`, `ptr`, `cat`, `one`), `notyet.vare` (the functions that panic, `notPorted`), `later.vare` (above), `sizes.free` (it does nothing: the list is memory of `context.temp`).

Part A of step 42.7:

| Go | Here | Why |
|---|---|---|
| `check.later(func() {...})` of `addMethod` (a pointer or an interface has no methods; a field and a method with one name) | the `delayedCheck` type `receiverCheck`, made with `ptr(context.allocator, ...)` | a closure is valid while its function runs (QUESTIONS 643); the literal `&receiverCheck{...}` would be a variable of `addMethod` (QUESTIONS 652: found by the address sanitizer on the first program with a method) |
| `&Selection{...}` of `methodSelector` | `ptr(context.allocator, Selection{...})` | `Info` keeps it |
| `var stdOnly = map[string]bool{...}`, `var errorParts = map[string]bool{...}` of `import.go` | `isStdOnly(name)` and `isErrorPart(name)`, each a `switch` | a package of the library builds no table when a program starts |
| `"missing method " + m.name`, `"ambiguous selector " + ...` and the like in `interface.go` and `method.go` | `cat(...)` | `+` of strings is not in the language |
| `NewTuple(vars...)`, `return &out` in `WithReceiver` and `WithoutReceiver` | `NewTuple(context.allocator, vars...)`, `ptr(context.allocator, out)` | |
| `internal/cpu`: `Features`, `Parse`, `Known`, `All`, `Has` | `cpu.vare`: `CPUSet`, `parseCPU`, `knownCPU`, `All`, `Has` (QUESTIONS 660); the table is a `switch`; `Host`, `On`, `String`, `Names` are not ported | the checker needs the names and what a feature implies, not the processor |
| `CPUFeatures(d)` returns `cpu.Features` | returns `CPUSet` | |
| the type of `Config.Imports`, `importUse` | the same, in `import.vare` (they were in `later.vare`) | |
| `genericReceiver` of `generictype.go` | in `notyet.vare`: answers no for a receiver without type arguments, panics for one with (QUESTIONS 661) | part B |
| the test files: `checkSource(t, src)`, `res.Info`, `ast.Inspect` | `checkFiles`/`mustCheckOne` of the tests of parts A and B and `ast.Inspect` of `vare/ast`, in `method_test.vare` | |

Part B of step 42.7:

| Go | Here | Why |
|---|---|---|
| `check.later(func() {...})` of `satisfies`, `union`, `instanceOf`, `typeInstance` and `useMethod` | the `delayedCheck` types `satisfiesCheck`, `termCheck`, `instanceBody`, `instanceCheck` and `methodBody`, made with `ptr(context.allocator, ...)` | a closure is valid while its function runs (QUESTIONS 643) |
| `Named.lazy func()` (the methods of an instance, made at the first ask) | `Named.lazy lazyMethods`, an interface with `makeMethods(*Named)`; `instanceMethods` is the one that the checker makes (`types_test.vare` has `countedMethods`) | the same: a field that is called after the function that made it has returned |
| `instCtx.name func(qf) string` | the fields `named` and `fn`, and `instCtx.nameText(qf)` | the same |
| `split` of `union` (a closure that calls itself) | `unionParts(e, parts)` | a closure that calls itself holds its own variable (QUESTIONS 655) |
| `fail`, `grows` and `context` as the names of a variable, a field and a field of the checker | `failed`, `grows_` and `checkContext` | keywords |
| `methodOps` and `vectorMethodOf` (maps), `stdOnly`-like tables | `methodOp(name)` and `vectorMethodOf(op)`, each a `switch` | a package of the library builds no table when a program starts |
| `reported[instDiag{pos, msg}]` | the text of the key is `strings.Clone(msg, context.allocator)` | the map keeps the key, and `msg` is memory of `context.temp` |
| `[]Type{v}` and `[][]*term{{{typ: t}}}` in a struct that is kept | `one[Type](a, v)`, `one(a, one(a, ptr(a, term{typ: t})))` | the backing array of a literal is a variable of the function (QUESTIONS 652: the address sanitizer found the one of `constraintType`) |
| the test files `generic_test.go` and `vector_test.go` | `generic_test.vare` and `vector_test.vare`, with `methodNames` for the `range methodOps` of `checkMethods` | |

## Left out

| What | Why |
|---|---|
| The tests of `internal/types` of `decl_test.go`, `const_test.go`, `complex_test.go`, `context_test.go`, `sizes_test.go`, `print_test.go`, `types_test.go` and the others that check a program, as tests of Go: each program that `checkSource` is given and that the checker can check is a golden program (`testdata/exprs`, `testdata/decls`, `testdata/gotests`; QUESTIONS 654 and 657), and what the test asserts about it is compared only in the six tests of `stmt_test.vare` and in the ones of part A (`TestExpressions`, `TestOperandTypes`): the diagnostics, the names of the package with their types and how many things were recorded are what the golden file compares for the others | the assertions of a Go test on `Info` (the type of every expression, the selections, the scopes) are not all ported; the golden programs compare the diagnostics and the totals of what is recorded, and the mutation runs show what that leaves untested |
| The programs of the Go tests that import a package of the library (`TestDeclarationMistakes` with `fmt`, `cancel` and `destiny`, `TestExprString` with `context.allocator`: 4 of the 1,207 that `checkSource` is given) and `TestSourceRoutes` (the diagnostics `route:` that only the compiler's routes pass make) | they need the loader of part C, or the routes of step 42.9 |
| `TestPackageClause` | its program has `var a = 1`; the test `TestPackageNames` has the same cases with declarations of types |
| In the tests that are ported (`gotests_test.vare`): the cases with an array length (`[4]byte`, `[2 * N]int`, `[N][2]bool`, `[4]int` and the like), with a default value (`Split(s string, sep string = ",")`) and with an embedded interface (`interface{ Closer; Flush() }`): 5 of the 42 of `TestTypeString`, 7 of the 62 of `TestIdentical`, 1 of the 13 of `TestIdentityKey` | an array length is a constant expression, a default value an expression, and an embedded interface needs `interfaceMethods` (step 42.7) |
| The programs of `testdata/errors` that have an import, a method, a generic, an interface with methods, a vector, or print what only the routes or the package `runtime` of the compiler can say (`route: ...`, `needs the package runtime`) | `testdata/files.txt` lists the 30 that the checker can check as they are, `testdata/reduced` has 59 cut to the declarations that it can check, and step 42.8 checks every one |

Every other name of the Go files of parts A and B of steps 42.5 and 42.6 is here.

## Errors and their tags

None: no function of the package fails. A mistake in the program that is checked is a diagnostic in the list that the caller gave (`Check`); out of memory is the panic `out of memory`, as everywhere in the library (SPEC §11); a program that reaches a function of a later step is the panic `not ported yet: ...` (above).

## Memory

Go's code never frees: the collector does. Here every block that the types, the objects, the scopes and the constants make is **a block of one allocator, the one of the context** (or the parameter `a` of the functions that take one), and the caller frees them all at once by giving an arena (as in `vare/parser`). No type has a `Free`.

- The universe, `Typ` and `Unsafe` are made when the package starts, with the allocator of the program, and live as long as the program: a check never frees or changes them (a `Scope.Insert` into the universe is a bug).
- `TypeString`, `ReflectString`, `IdentityKey`, `ExprString` and `unionString` write into a builder of `context.temp` and copy the result into `a`; `Interface.allMethods` makes its table and its list of paths in `context.temp` and its result in the allocator of the context; `Sizeof` and `Alignof` allocate nothing that stays (the list of the named types that they are inside is in `context.temp`); `Offsetsof` allocates the list.
- `Scope.Insert` makes the table of the scope at the first object, `Scope.Names` the list, `NewScope` the scope and the growth of the list of the children of its parent, in `a`.
- A `Named`'s `lazy` function and the function value `Qualifier` are the caller's.
- Part B: `Check` and `Config.Check` set `context.allocator = a` and the whole check makes its blocks there: the package, the objects, the scopes, `Info` and its maps, the declarations (`declInfo`), the `delayedCheck`s, the lists of the checker. What lives for one call is in `context.temp`: the `seen` sets of a struct, of the parameters, of the tags; the dependency graph of `initOrder`; the path of `validType`; the text of a message (`sprintf`, `TypeString`, `ExprString`, `posString`, `cat`). A check that finds no mistake writes no message, but makes the sets: **the caller frees `context.temp` when the check is done**. The constants that an operation makes (`internal/constant`) are blocks of the allocator of the context too.
- Part A of step 42.6: what `Info` keeps (the types and values of `Types`, the `Selection`s, the `SourceRoute`s, the paths of a selection, the text of a constant) is in `context.allocator`; what a check needs for one call (the message, the lookup of a name, the list of the arguments of a call, the `seen` sets) is in `context.temp`. A function that builds text with a `strings.Builder` sets `context.allocator = context.temp` while it does. `SourceRoute.Text(a)` and the strings of constants are blocks of the allocator of the check (QUESTIONS 653); `NewTuple` copies its list (QUESTIONS 652). A closure of a check is a function value that lives while the function that made it runs (QUESTIONS 643), and the list of values of an interface in a loop shares one place (QUESTIONS 645).
- Part B of step 42.6: what a body keeps is in `context.allocator` (the scopes, the variables of a case, `Info`, the call that `fail X` becomes, the literal `1` of `x++`, the identifier `true` of a switch without a tag, the declaration of a local type); the labels of a function, the lists and maps of one statement (`seen` of a switch, the cases of a type switch, the pairs of `fail`, `usage`) are in `context.temp`, which the caller frees. A `defer` ends with its block (QUESTIONS 655).
- `TestEverythingIsOfTheAllocator`: a counting allocator over an arena is the allocator of the context; the work of the test makes at least 20 requests, and the framework finds nothing left that the arena does not hold. `TestOutOfMemory` and `internal/e2e.TestTypesOutOfMemory` refuse each of the 65 requests of the same work in turn (and each of the 263 of the constants').

## SIMD

The functions of this package whose work is a loop over bytes or numbers, and the answer for each: none has a version. Part A's: `writeType`, `writeIdentityKey`, `identical` and `Sizeof` go over the nodes of a type, a pointer at a time; `Scope.Names` over the names of a table (a sort of strings); `ExprString` over a tree; `basicSize`, `roundUp` and `Offsetsof` over the few fields of a struct; `Bytes` and `MakeFromBytes` of the constants over the words of a number; the float of `internal/constant` is a number of at most 512 bits, whose work is in `math/big`. Part B's: `collectObjects`, `packageObjects`, `objDecl`, `typInternal`, `structType`, `collectParams`, `validType`, `isComparable` and `initOrder` go over the declarations, the fields and the nodes of a type, a pointer and a map lookup at a time; `isHeader` and `isCName` over the few bytes of a name; `representableConst` over the words of one constant. Nothing here runs over a long run of bytes.

Part A of step 42.6: `binary`, `comparison`, `shift`, `matchTypes`, `implicitTypeAndValue` and `updateExprType` (an operation on one or two operands; a constant is one number of `internal/constant`), `compositeLit`, `indexedElts`, `structLit` and `mapLit` (the elements of a literal, one at a time, each with its own check and message), `callFunc`, `argList`, `exprList` and `defaultArgs` (the arguments of one call), `builtinCall` and the builtins (`min`, `max`, `len`, `copy`: a few operands), `lookupMember` (the fields of a struct and of the types that it embeds, depth by depth: a name against a name), `namedStep` and `routeStep` (the few names of a route), `commaOk`, `takeError`, `errlife` (one expression) and the conversion of a constant (`string(65)` encodes one rune). The checking of expressions is a walk over a tree with a lookup in a table or a list of a few elements at each node. None has a version; `docs/SIMD.md` has the paragraph.

Part B of step 42.6: `stmtList`, `stmt`, `switchStmt`, `caseValues`, `typeSwitchStmt`, `caseTypes`, `isTerminatingList`, `hasBreakList`, `usage` and `collectUnused` (the statements of a body, one at a time, and the variables of a scope: a pointer or a lookup in a table at each), `branchStmt`, `labeledStmt` (the labels of a function: a few names), `returnStmt`, `failStmt`, `growStmt`, `metaPairs` (the pairs of metadata of one statement), `funcLit`, `returnedClosures` and `returnedInterface` (one literal or one value). A body is a walk over a tree; the lists that it walks are the statements of a block and the cases of a switch, and each element has its own check and its own message. None has a version; `docs/SIMD.md` has the paragraph.

Part A of step 42.7: `addMethod`, `receiver`, `resolveMethods`, `methodSelector` (the methods of a package and one selector), `implements`, `missingMethod`, `interfaceMethods`, `Implements`, `LookupMethod` (the methods of an interface or of a type: a name against a name), `importDecl`, `importConflicts`, `unusedImports` and `qualified` (the imports of a package and one name of one), `cpuDecl`, `externDecl`, `exportDecl`, `callerDecl`, `funcAddr`, `parseCPU` and `knownCPU` (the words of one directive: at most a dozen names), `ExportedMethods`, `MethodSet` and `WithReceiver` (the methods of one type, sorted: the lists are a few elements). Methods, interfaces, imports and directives are lookups of a name in a list of a few elements, one declaration at a time. None has a version; `docs/SIMD.md` has the paragraph.

Part B of step 42.7: `genericDecl`, `instanceName`, `typeArgsString`, `genericTypeDecl`, `genericReceiver`, `markImports`, `typeArgs`, `genericTypeOf`, `instanceType`, `typeInstance`, `instanceMethods`, `useMethod`, `useMethods`, `instantiate`, `instanceOf`, `genericBody`, `inInstance`, `tooDeep`, `inferRest` (the declarations and the uses of a generic function or type, one at a time: a list of the few type parameters and arguments), `genericCall`, `paramsOfDecl`, `infer`, `untypedRank`, `bind`, `unify`, `core`, `coreOf`, `allKnown` and `typeOf` of the inference (a type expression laid over a type: a walk over a few nodes), `union`, `unionParts`, `inUnion`, `notInUnion`, `constraintType`, `satisfies` and `unsatisfied` (the terms of a constraint: a few), `newVectors`, `vectorNamed`, `vectorOf`, `resized`, `methodOp`, `vectorMethod`, `convertsTo`, `conversionMethod`, `maskMethod`, `declareVectors` (the 20 vector types and the 8 masks of the package `simd`, once, and the name of a method), `needsFeature`, `choice`, `vectorSelector`, `vectorCall`, `permuteIndex`, `vectorPair`, `vectorLit`, `vectorUnary`, `vectorBinary` and `vectorMethodOf` (the check of an operation on a vector: a few operands; a vector of the program is a type of the checker, not data). Generics, constraints and vectors are lookups of a name and walks over a few nodes of a tree, one declaration or one call at a time. None has a version; `docs/SIMD.md` has the paragraph.

## Tests

The Go package has no unit test of its leaves: its 30 test files check whole packages with `Check`. The ones that can run with the checker of part B (declarations of types only) are in `gotests_test.vare` with Go's names (`TestTypeString`, `TestNamedTypes`, `TestIdentical`, `TestIdentityKey`, `TestStructIdentity`, `TestNoStepDirective`; `Declared` is added to the names of those that part A's own tests have), the others come with the steps that port what they need (see "Left out").

Written for part A, in `types_test.vare` (12 tests): `TestUniverse`, `TestBasicTypes`, `TestTypeStrings` (31 types as `TypeString` and `ReflectString` write them, with the qualifiers), `TestIdentical` (36 pairs, with and without the tags of the fields, and `IdentityKey`), `TestNamedTypesBuilt`, `TestInterfaceMethods`, `TestSizes` (32 types, the offsets and the type that holds itself), `TestScopes`, `TestObjects`, `TestExprString` (Go's, with the parser in place of `checkSource`), `TestEverythingIsOfTheAllocator`, `TestOutOfMemory`. The constants (`internal/constant`) have Go's `value_test.go`, `TestGolden` (11,093 cases that `go/constant` computes), `TestEverythingIsOfTheAllocator` and `TestOutOfMemory`.

Written for part B, in `check_test.vare` (33 tests): `TestDecls` (the 10 programs of `testdata/decls`, each against its golden file: the diagnostics, line for line, the names of the package with their types, and how many things the checker recorded), `TestPackageNames` (4 cases: the clauses of the files, `_test` files and a name declared in two files), `TestCollectObjects` (what is collected from constants in groups, shared values, types, functions, `init` and methods, and the scope that they get), `TestArity` (names and values that do not match), `TestInitConstAndVar` and `TestDeclarations` (`initConst`, `initVar`, `constDecl`, `varDecl` and `addDeclDep` for what they do before an expression is needed), `TestCollectParams` (defaults and `...`, the scope of the function), `TestNoDefaults`, `TestUsage` (the variables that were declared and never used), `TestJoined`, `TestDeclare`, `TestStepName`, `TestOverflowRounds`, `TestDefaultCycles`, `TestCallsBranch`, `TestFuncTags` (the tags of a function and its signature), `TestIdent` (an identifier for every kind of object, the dependencies it adds, the captures of a literal), `TestContextFields` (the five fields of the context and the packages they come from), `TestValidCycle` and `TestCycleError` (which cycles of declarations are allowed, and their messages), `TestValidType` (types that hold themselves through structs, arrays, pointers, slices, maps and another package), `TestErrorf` (`sprintf` with every kind of argument, `errpos`, `posString`, `notExported`, `skip`, `notYet` and the untyped expressions), `TestHasNilComparable` (19 types), `TestLookupFunc`, `TestCDirectives` (the links and includes of a package, `isHeader`, `isCName`, `isCValue`), `TestRepresentable` (43 constants against the types: the code and the value that `go/constant` and the compiler give, the three causes of the messages, float32 rounding), `TestOverflow` (14 cases), `TestOperandString` (16 operands), `TestTypeAndValue`, `TestInfo`, `TestInitOrder` (12 programs: the order, the functions that connect, a diamond, cycles of 1, 2 and 3 and through a function, with their messages), `TestInitOrderShared` (`var a, b = f()`), `TestPackedStruct` (14 places and the promoted methods), `TestCheckEverythingIsOfTheAllocator` (a counting allocator over an arena; the framework finds nothing left that the arena does not hold) and `TestCheckOutOfMemory` (the failing allocator: `internal/e2e.TestTypesOutOfMemory/check` refuses each of the requests of the check of two packages natively (1,328 in part B of step 42.5, 6,631 since the expressions of `checkWork` in 42.6 part A) and, in four places, with gcc and its sanitizers). The expected values of `TestRepresentable`, `TestInitOrder`, `TestValidType`, `TestCycleError` and `TestOperandString` were checked against `internal/types` itself (a throw-away Go test that wrote them).

Part A of step 42.6, in `expr_test.vare` (3 tests) and `check_test.vare` (`checkWork`, which the sweeps run, has the calls, maps, routes and `min` and `max` now): `TestExpressions` (the 92 constant expressions of `expr_test.go` with their types and values), `TestOperandTypes` (19 expressions with the type of their operands) and `TestExprTables` (the 14 programs of `testdata/exprs`, about 6,800 declarations, each against its golden file: the kind, the type and the value that the checker recorded, and the diagnostics). `TestDecls` has 38 programs now (28 are new in part A: indexes, slices, literals, calls, assignments, arrays, builtins, maps, pointers, structs, tags, selectors, allocation, routes and defaults). `internal/constant`'s `value_test.vare` has 19 imaginary literals more (the prefixes `0b` and `0o`, exponents `p` and `e`; QUESTIONS 651). The expected values of `testdata/exprs` were written by a throw-away Go test in `internal/types` (the checker of the compiler is the oracle), and those of `testdata/decls` by `go test ./internal/frontcompat -run TestTypesDecls -update-decls`.

Part B of step 42.6, in `stmt_test.vare` (7 tests: `TestInitOrderThroughFunctions`, `TestInitCyclesThroughFunctions`, `TestLocalInfo`, `TestCaptures`, `TestRangeVariables`, `TestSelectionsAndSliceLits` of Go's tests, and `TestInfoFlags` for the first print of a float) and in the golden programs (QUESTIONS 657): `testdata/gotests` (161 programs of the Go tests that the checker of part A stopped at), `testdata/reduced` (59 programs of `testdata/errors` and `testdata/check` cut to what the checker checks), `testdata/errorfiles` (the golden files of the 30 programs of `files.txt`) and 7 new programs in `testdata/decls`: `stmts-assert`, `stmts-labels`, `stmts-returns`, `stmts-decls`, `stmts-fail`, `exprs-misc` and `routes-steps` (the statements and expressions that the mutation runs showed to be unchecked). **A golden file now has what the checker recorded entry by entry** and not only how many things: the type and the value of every expression, what every name declares and every use refers to, the selections, the routes, the hidden arrays of slice literals, the variables of the cases of type switches and what each function literal captures. The text is written by `writeRecorded` (`check_test.vare`, `tools/internal/dump`, `internal/frontcompat`) and `internal/types` writes the same bytes for every one of the 295 programs of `testdata/decls`, `gotests`, `reduced` and `errorfiles`: nothing that the checker records differs from the internal/types one, in any of them.

Part A of step 42.7, in `method_test.vare` (9 tests, the Go tests of `method_test.go`, `interface_test.go`, `reflect_test.go` and `TestPortedSearchHasNotice` of `methodset_test.go`: `TestMethods`, `TestMethodInitOrder`, `TestImplements` (25 pairs of a value and an interface, with the cause that `missingMethod` gives), `TestExportedMethods` (15 types), `TestExportedMethodsHow`, `TestWithReceiver` (which also checks `WithoutReceiver`), `TestMethodSet` (9 types), `TestReflectStringUnexported` and `TestPortedSearchHasNotice`) and in the golden programs: 105 programs of the Go tests that stopped at a method, `unsafe` or an interface with methods (`testdata/gotests`), seven new programs in `testdata/decls` (`methods-values`, `methods-bad`, `methods-initorder`, `methods-invalid`, `interfaces-methods`, `directives-more`, `unsafe-more`) and 15 programs of `testdata/errors` more in `files.txt` (45). **The golden file has the order of initialization now** (the section `initorder`, written by the same three writers: the mutation run found that `check.addDeclDep(m)` of `methodExpr` could be deleted without a test noticing, since the file only said how many initializers there were); every golden file was written again. `TestCheckOutOfMemory` has five of the new programs of `decls` (22,228 requests; 15,695 before).

Part B of step 42.7, in `generic_test.vare` (3 tests of Go: `TestInstances`, `TestInfer` with its 35 calls, `TestTypeInstances` with the 6 instances) and `vector_test.vare` (`TestVectorTypes`: the 20 vector types and 8 masks with their sizes and methods, `TestSimdScope`), and in the golden programs: the 127 programs of the Go tests that stopped at a generic (`testdata/gotests` has 393 now, 567 programs in all), six new programs in `testdata/decls` (`generics-functions`, `generics-bad`, `generics-types`, `generics-types-bad`, `generics-cant`, `generics-embed`) and 12 programs of `testdata/errors` more in `files.txt` (57). **The golden file has the instances now** (the sections `instances`, with the type arguments and the signature of each use, and `generics`, with every generic function and type of the package, each instance in the order of its first use, the underlying type and the methods of a type's instance): the same text from `internal/types`, `dump check` and the tests of the package. Of the 1,207 programs that `checkSource` is given, 1,202 are identical to the compiler's; the 4 that import a library package and `TestSourceRoutes` wait for part C and step 42.9. `TestCheckOutOfMemory` has four programs of generics more (36,835 requests; 22,228 before). The checks of vectors in expressions (`vectorCall`, `vectorBinary`, `vectorSelector`, `vectorLit`, `needsFeature`) are reached by programs that import `simd`, which come with part C (QUESTIONS 664).

## Mutation runs of step 42.6

Each run changes one line of a file (an operator, a condition, the deletion of a statement), tests the package, and says whether a test failed (`std/vare/types/PORT.md` is the list of what stays). 156 mutants of part A had survived (QUESTIONS 650, the entry of part A); after the work of part B **78 of them still survive**. 260 mutants were picked at random in the files of part B (`stmt`, `return`, `fail`, `grow`, `assert`, `funclit`, `branch`, `interface`): 36 do not compile or crash without a report, 197 are caught and **27 survive**. All 105 are listed here by the reason that no test can tell them from the original, which was checked for each by reading the code (and, for the parser, by trying the programs):

| Group | How many | Why no program of this step can tell them apart |
|---|---|---|
| **The package `unsafe`** (`string.vare`: `unsafeString`, `unsafeStringData`, `unsafeLoad`, `registerAt`; the `unsafe.Sizeof`, `Offsetof`, `Add`, `Slice`... cases of `builtinCall`; `isOnePointer`) | 18 | a program reaches them only through `import "unsafe"`, and `importDecl` is step 42.7 (a program with an import stops with `not ported yet`) |
| **Generics, type parameters, vectors and the builtins of step 42.7** (`indexExpr`: an instance `Stack[int]` and the element of a vector; `writtenAsCant`, which is for generic code; `embeddedField` of a type parameter; the conversion to a constraint interface; the `simd` builtins that `builtinCall` sends to `notYet`; `ident` of a vector) | 12 | they need a generic function or type, a vector or `import "simd"`: all 42.7 |
| **Methods and the program's other packages** (`methodset.vare`; `methodExpr` of `funclit.vare`; `wrongMethod`; `stepMethods`, `methodOf`, `lentTag`, `namedStep`, `routeStep` and `program` of `route.vare` for a step that is a method or a function of another package; `typeNameOf`) | 29 | the programs of the tests have no method (`addMethod` is 42.7) and no import; the routes that go through a method or another package need both |
| **The parser stops it first**: `x.(type)` outside a type switch (3), `try` of what is not a call, an expression of a kind that the parser never makes, a constant declaration whose first line has no value | 6 | the checker's own message for it is never reached: the program does not parse |
| **A call of `make` with the allocator arguments of a dynamic array** (`makeDynamic`: three arguments after the type) | 1 | the allocator arguments need the package `runtime`, which the commands of the tests (`dump check`, the golden files of the compiler's `dev check` without a runtime) do not have: they say `needs the package runtime`, in both |
| **The same thing is done twice, or the value is never read** | 39 | each of these, read: `assignment` of a route from a function name (the same route is made when the argument of a call is checked), the `default` of its `switch` on the mode (a type, a builtin or a call without a value was refused before), `assignableTo` with an invalid type (the callers refuse it first) and `code == convOK && newType != nil` (the two are true or false together); `builtinCall`: `len(args) > want` (called only when they differ), `x.expr = e` (set by the caller `exprInternal`, as in `call` twice and `asRoute`); `indirect`: `_ = e`; `ident`: `x.mode = invalid` at its start (every path sets it); `mayConvert` for an interface (`implicitTypeAndValue` gives the default type of the constant to it as well); `comparison`: `errOp = y` (the two operands have the same type there, so both are ordered or none); `implicitTypeAndValue` of nil to an interface (the default type of nil is nil); `shift` of a left operand that is not an integer (a line before reports the same for every such operand); `isValidIndex`, `isMapIndex` (the type of `ix.X` is always recorded), `indexedElts` (`max` takes the same value), `unusedTags` (`told` is set once for a function); `failError` (`len(values)` is never 0), `metaPairs` (the default type of an untyped value is always a type of metadata), `funcName` (two branches give the same name for a function literal); `isLitName`, `errorCases` (`continue` of an invalid case, which the following `switch` skips); in `stmt.vare`: `funcBody` (the positions of the variables differ, so `<` and `<=` order them alike), `switchStmt` (the default type is given by `assignment`), `caseValues` (a duplicate is reported against the first), `switchComparison` four times (after the mistake the case is not used, and the update of a type that `comparison` has made is done again), `returnStmt` (a return without values in a function without results checks nothing), `declStmt` five times (`arityMatch` returns at once when there is no value, and for one value of a call), the removal of the path of the type that is declared (the message of a cycle is the same) |

A test for one of them would need what the group says it needs; step 42.7 reruns the list when it has methods, imports and generics, and the list of the mutants is kept in the scratch of the step (a mutant that a later program kills is not claimed here).

Two lessons of the runs, for the steps that follow: a mutation list that is replayed after the file has changed has lines that do not hold the operator any more (five of the survivors of part A were that: the mutant was the original program), so every line of a list is checked to contain its operator before it is run again; and the golden file that counts what was recorded does not tell a wrong type from a right one: the file that lists every entry does, and with it the checker of Varemara writes the same entries as `internal/types` for every program.

## What holds the two to each other

`internal/frontcompat.TestTypesLeaves` runs `dump universe` (the names of the universe and of the package unsafe with what each is and its type, and the kind, name, properties, size and alignment of every basic type) and `dump exprs` (`ExprString` of every expression of a file, in the order of `ast.Inspect`, with its position), over every file of the repository that parses, and compares them with the same text made with `internal/types` (the program `tools/internal/dump`). `internal/frontcompat.TestConstantGolden` writes (`-update-constant`) and checks the file `internal/constant/testdata/ops.txt`, which is what `go/constant` of the Go that built the compiler computes for 39 literals, 13 floats, every operation on every pair that is defined, the comparisons, the unary operations and the shifts. The checking of whole programs is compared in the later steps (`dev check -types`, step 42.7; `internal/frontcompat/{types_test,errors_test}.go`, step 42.8).

Part B: `internal/frontcompat.TestTypesDecls` writes (`-update-decls`) and checks the golden files of `testdata/decls`: each is what `internal/types` finds out about the program (the names with their types and what the checker recorded, made in the test) and what `varemara dev check` prints for it (the diagnostics and the exit code); the test then runs `dump check` (the program `tools/internal/dump`, which checks the files with `vare/types`) and requires the same bytes. `TestTypesErrorFiles` does the same for the programs of `testdata/errors` that `testdata/files.txt` lists (8 programs now, 6 of them new in 42.6 part A) (the diagnostics are the compiler's, line for line); the list never gets shorter, and step 42.8 checks every program without it. `TestDecls` of this package reads the same golden files.
