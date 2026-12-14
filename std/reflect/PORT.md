# `reflect`, ported

Source: Go 1.27.3, `reference/go/src/reflect` (`type.go`, `visiblefields.go`, the function `convertOp` of `value.go`, and the tests `all_test.go`, `type_test.go`, `visiblefields_test.go` and `export_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

This is the first part of the package, step 40.2 of milestone M40 (SPEC §24.6): the types. `TypeOf`, `TypeFor`, `PointerTo`, `PtrTo`, the interface `Type` with all its methods but those named below, `Kind`, `Method`, `StructField`, `StructTag` and `VisibleFields`. The rest follows: `Value`, `ValueOf` and reading (step 40.3), setting and making, `DeepEqual` and `Swapper` (step 40.4), `Call`, `Method` and `MethodByName` of a `Value` and the field `Method.Func` (step 40.5). It reads the descriptions that the compiler writes for a program that imports it (SPEC §21, "What reflect reads"); a program that does not import it has none of them.

`go run ./cmd/portcheck reflect` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `Type` is implemented by `*rtype`, which is the description of the type (`abi.Type`) | `*rtype` is the `runtime.Type` that the compiler writes (`std/runtime/iface.vare`); `TypeOf` converts the pointer of the description, as Go does, so two `Type`s are equal when they are the same description (a type has one in the whole program, SPEC §21) | the descriptions are the compiler's own |
| `Type.Field(i int) StructField` | `Field(i int, a mem.Allocator = context.allocator) StructField` | `StructField.Index` is a new slice: Go points it into a table of the runtime for the first 256 fields, and makes one for the others. The caller frees it with `free(f.Index, a)` |
| `FieldByIndex(index []int)`, `FieldByName(name string)`, `FieldByNameFunc(match func(string) bool)` | the same with `a mem.Allocator = context.allocator` last | the same: the `Index` of the field that they return. `FieldByIndex` makes one block (the index of the last step, as Go's has it), `FieldByName` and `FieldByNameFunc` one for the field that they find and none when they find none. What `FieldByNameFunc` needs while it runs is in `context.temp`: Go's two maps are lists |
| `func (tag StructTag) Get(key string) string`, `Lookup(key string) (value string, ok bool)` | the same with `a mem.Allocator = context.allocator` last | the value of a tag that has an escape in it (`\t`, `\"`) is a new string. A value without an escape is a part of the tag (as the text of step 40.3 asks, which this step does with the type), so it is nobody's block: `FreeValue` gives a value back that `Get` or `Lookup` returned, and does nothing for a part of the tag |
| `func VisibleFields(t Type) []StructField` | `VisibleFields(t Type, a mem.Allocator = context.allocator) []StructField`, and `FreeFields(fields, a)` | the slice and the `Index` of each field are new memory; `FreeFields` is Varemara's own, it gives all of it back |
| `Kind` has `Invalid` to `UnsafePointer` | and behind them `Dynamic` (`[dynamic]T`), `CantFunc` (a function type with `cant`), `Vector`, `Mask`, `Error`, `Tag`, `Route` and `Place` | the types that only Varemara has (SPEC §21). The numbers of Go's kinds are Go's, and `Kind.String` of the new ones is `dynamic`, `cantfunc`, `vector`, `mask`, `error`, `tag`, `route`, `place`. `Elem` works for a dynamic array, a vector and a mask, `Len` for a vector and a mask, and `In`, `Out`, `NumIn`, `NumOut` and `IsVariadic` for `CantFunc` as for `Func`. `Chan` is a kind that no type has |
| `Method{Name, PkgPath, Type, Func, Index}` | no `Func` yet | `Func` is a `Value`, which step 40.5 brings (`TODO(step 40.5)` in the declaration) |
| `Method(i)` of a type that is not an interface has the functions of the methods | `Type` of the method is the function type with the receiver first, as Go's is | the type that the compiler writes (`ReflMethod.Typ`, SPEC §21) |
| the methods of a type are those that the linker keeps | the methods of the types that a program puts into an interface, and of the types that those are made of (SPEC §21): a field of a type that is not put into an interface anywhere and that is not exported has none | the program has them, and the size of a program that does not use `reflect` does not change |
| `PointerTo(t)` makes a pointer type while the program runs | `PointerTo(t)` returns the description of `*T`, which the compiler writes with the one of `T` (`Refl.PtrTo`); a program has none of a pointer to a pointer (`PointerTo(*T)` is a panic with a text that says so) unless it puts one into an interface | a program cannot make a type while it runs (§24.6). The pointer to a type that is put into an interface has the methods of the pointer, as Go's has |
| `ConvertibleTo` is `convertOp(dst, src) != nil` of `value.go`, with the conversions of Go | the conversions of the language (the checker, SPEC §5): a value that is assignable, one with the same underlying type (the tags of fields do not count), a pointer without a name to one with the same underlying type, numbers (integers and floats among themselves), complex numbers, a string and a route, an unsafe.Pointer and a pointer or a `uintptr` | a string does not convert to `[]byte`, nor a number to a string, nor a slice to an array: those are functions with an allocator, or no conversion, in Varemara |
| `Implements` compares the type of a method with the type of the method of the interface | a method that cannot fail stands for a method of the interface that can (SPEC §6): the parameters, the results and `...` are the same, and either both methods can fail or only the interface's can | the rule of the language |
| `Implements`, with an interface that has a method that is not exported, is true for a type of the package of the interface | the same: the methods that are not exported are in the description of a type, behind the exported ones (`Method` and `NumMethod` count the exported ones only, as Go's do) | step 40.1 left them out |
| the string of an interface type: `interface { reflect_test.a() }` | `types.ReflectString` of the compiler writes the package before a method that is not exported, as Go's reflect does (found by `TestTypes` of this step) | it did not |
| `Kind.String` of a kind that does not exist: `"kind" + strconv.Itoa(int(k))` | the same, in `context.temp` | the result is no block of the caller's (`Kind.String` does not allocate for the kinds that exist: it is a constant) |
| `func (t *rtype) Name()`, `PkgPath()`, `String()` read the name table of the linker | read `Refl.Ident`, `Refl.Pkg` and `Type.Name` | the same strings: Go's `reflect` writes them, as `%T` does |
| a panic text `"reflect: Elem of invalid type " + t.String()` | the same text, joined in `context.temp` | there is no `+` on strings, and a panic ends the program |

## Left out

| What | Why |
|---|---|
| `ArrayOf`, `ChanOf`, `FuncOf`, `MapOf`, `SliceOf`, `StructOf`, `MakeFunc` | they make a type or a function while the program runs, which would need a compiler inside the program (§24.6) |
| `ChanDir`, `ChanDir.String`, `RecvDir`, `SendDir`, `BothDir`, `Type.ChanDir`, `MakeChan`, `Select`, `SelectCase`, `SelectDir`, `SelectSend`, `SelectRecv`, `SelectDefault`, `Value.Send`, `Value.Recv`, `Value.TrySend`, `Value.TryRecv`, `Value.Close` | channels: a channel is a type of the package `sync` here (SPEC §12), not a kind of the language. The kind `Chan` stays so that the numbers of the kinds are Go's, and no type has it |
| `Type.Methods`, `Type.Fields`, `Type.Ins`, `Type.Outs`, `Type.CanSeq`, `Type.CanSeq2`, `Value.Seq`, `Value.Seq2`, `Value.Methods`, `Value.Fields` | they return an `iter.Seq`: the language has no functions as iterators (SPEC §13) |
| `StringHeader`, `SliceHeader` | deprecated in Go, and about the layout of its own strings and slices; `unsafe` has what the runtime needs |
| `NewAt`, `SliceAt`, `Value.InterfaceData`, `Value.UnsafeAddr`, `Value.UnsafePointer`, `Value.Pointer`, `Value.SetPointer` | they make a value from an address, or give one: `unsafe` is for the runtime and the layer (SPEC §14.4); step 40.3 and step 40.4 decide which of them a `Value` has |
| the unexported methods `common` and `uncommon` of `Type` | `common` is here, over the description; `uncommon` is Go's layout of methods |
| `Value`, `ValueOf`, `ValueError`, `Indirect`, `Zero`, `New`, `MakeMap`, `MakeMapWithSize`, `MakeSlice`, `Append`, `AppendSlice`, `Copy`, `DeepEqual`, `Swapper`, `TypeAssert`, `MapIter` | waiting for a later step of M40: `Value` and reading (40.3), setting and making, `DeepEqual` and `Swapper` (40.4), calling by name (40.5). The methods of `Value` are left out with it |

## Errors and their tags

None. Go's `reflect` reports a wrong use with a `panic`, and so does this port, with Go's text where the text is the same: `reflect: Elem of invalid type T`, `reflect: Field of non-struct type T`, `reflect: Field index out of bounds`, `reflect: Method index out of range`, `reflect: nil type passed to Type.Implements`, and the rest (a panic is no error, SPEC §9). A panic ends the program here, and `recover` is not there: the tests that expect a panic are listed below.

## Memory

- `Type.Field(i, a)` allocates: `Index` is one block of `a`, which the caller frees with `free(f.Index, a)`. `FieldByIndex(index, a)` allocates one block (for the field that it returns, none for the fields it goes through). `FieldByName(name, a)` and `FieldByNameFunc(match, a)` allocate one block for the field that they find, and none when they find none; what they need while they run comes from `context.temp`.
- `VisibleFields(t, a)` allocates the slice and the `Index` of each field; `FreeFields(fields, a)` gives them back.
- `StructTag.Get(key, a)` and `Lookup(key, a)` allocate only for a value that has an escape; `FreeValue(value, a)` gives a value back whichever it is.
- `TypeOf`, `TypeFor`, `PointerTo`, `PtrTo`, `Type.Name`, `PkgPath`, `String`, `Kind`, `Size`, `Align`, `Bits`, `Elem`, `Key`, `Len`, `In`, `Out`, `NumIn`, `NumOut`, `NumField`, `NumMethod`, `Method`, `MethodByName`, `Implements`, `AssignableTo`, `ConvertibleTo`, `Comparable` and the `Overflow` functions do not allocate: the strings and the types are those of the descriptions, which are constant data. `Method(i)` does not allocate either: `Method.Type` is a description.
- `Kind.String` does not allocate for a kind that exists; the text of one that does not is made in `context.temp`.
- The panics join their text in `context.temp`.

## SIMD

No function loops over bytes or numbers for long. `StructTag.Lookup` scans the bytes of a tag (a space, a colon, a quote), which is short, and `implements` and `FieldByNameFunc` compare lists of a few names: vectors would not pay for them. Go has no assembly for the package that this part reads.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `all_test.go` | 190 | 18: `TestTypes` (5 of its 36 cases are left out, those with a channel, and 2 have the channel taken out of their struct), `TestAlignment`, `TestAnonymousFields`, `TestFieldByIndex`, `TestFieldByName` (these two without the half that reads a value, and with `Index` given back), `TestImportPath`, `TestFieldPkgPath`, `TestMethodPkgPath`, `TestVariadicType`, `TestPtrTo` (without the hundred pointers to pointers), `TestComparable` (14 of its 15 cases: without the channel), `TestTypeOverflow`, `TestNames` (7 of its 10 cases: without the three channels), `TestTagGet`, `TestNegativeKindString`, `TestUnexportedMethods`, `TestMethodByNameUnExportedFirst` (without its `recover`) and `TestTypeOfTypeOf` (the two constructors that Varemara has) | 33 of types made while running (`ArrayOf`, `SliceOf`, `StructOf`, `ChanOf`, `MapOf`, `FuncOf`, `TestTypeStrings`, `TestInitFuncTypes`); 6 of `MakeFunc`; 5 of channels; 12 of the layout of calls, the collector, the traceback and the names that the linker keeps (`TestFuncLayout`, `TestGCBits`, `TestTypelinksSorted`, `TestOffsetLock`, `TestExported` and the like); 116 that read or write a `Value`, which are the tests of steps 40.3 to 40.5, or that expect a panic with `recover` (`TestTypeFieldOutOfRangePanic`, the `shouldPanic` ones), or that read a field that Go makes read-only with `debug.SetPanicOnFault` (`TestTypeFieldReadOnly`), or that print with `%#v` (`TestAliasNames`: a test of `fmt`). `TestEmbeddedMethods`, `TestNestedMethods` and `TestNumMethodOnDDD` compare the function of a method with a `Value`, which step 40.5 brings |
| `type_test.go` | 5 | 1: `TestTypeFor` (it reads the types of `new(T)` with `ValueOf(...).Elem().Type()`; here `TypeOf((*T)(nil)).Elem()`) | `TestStructOfEmbeddedIfaceMethodCall` (`StructOf`), `TestIsRegularMemory` (the layout of the runtime), `TestType_CanSeq` and `TestType_CanSeq2` (`CanSeq`) |
| `visiblefields_test.go` | 2 | 1: `TestFields` (without `DeepEqual`, which comes with step 40.4: a function `sameField` compares the fields) | `TestFieldByIndexErr` (`Value.FieldByIndexErr`) |
| `export_test.go` | the helpers of the tests | `OtherPkgFields` | the rest is about what Go keeps inside |

And 15 tests of this port, in `varemara_test.vare`: the kinds that only Varemara has and their numbers, `Elem`, `Key` and `Len` for each kind, sizes and alignments, the names of types with type arguments, the fields of a struct with an embedded pointer, a function type with `cant` and with `...`, `NumMethod` / `Method` / `MethodByName` (the type of a method with its receiver first, the methods of an interface with the package of one that is not exported), `Implements` (a method that cannot fail for one that can, a method that is not exported, an embedded pointer), `AssignableTo`, `ConvertibleTo` (the conversions of the language, tags, a route and a string), `Comparable` of the types that only Varemara has, `PointerTo` with the methods of the pointer, a `Type` as the key of a map, the memory that the functions make (counted with an allocator: `Field`, `FieldByIndex`, `FieldByName`, `StructTag.Get`, `VisibleFields`) and which fields `VisibleFields` hides. The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak; `TestVaremaraTests` runs them with the native backend, with gcc and clang plain, sanitized (address, leak and undefined behaviour) and optimized, and with `native-libc`.

How the tests are ported:

- They are the tests of `package reflect_test`, as Go's: a file `export_test.vare` of `package reflect` has `OtherPkgFields`. Go's dot import `. "reflect"` is not there, so every name is written `reflect.TypeOf`.
- Go reads the type of a field with `ValueOf(x).Field(0).Type()`; here `TypeOf(x).Field(0)` gives the `StructField`, whose `Index` the test frees. A pointer made with `new(T)` for its type is `(*T)(nil)`: no memory.
- `fmt.Sprintf` in a test is `fmt.SprintfIn(context.temp, ...)`, and `%#q` is `%q`.
