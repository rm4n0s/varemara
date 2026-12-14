# `testing/quick`, ported

Source: Go 1.27.3, `reference/go/src/testing/quick` (`quick.go` and its test `quick_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package checks a property of a function with arbitrary arguments: `Check` calls a function that returns a `bool` with values that `reflect` makes, and `CheckEqual` compares two functions of one type. All of it is here (step 40.6, the last step of milestone M40). The values are made through `reflect` (the package of step 40.2 to 40.5), by the same rules as Go's: every number of its whole range, strings of up to 49 code points, slices and maps of up to 49 entries, pointers that are sometimes nil, a size that goes down at each level so that a recursive type ends, and the `Generate` method of a type that has one.

`go run ./cmd/portcheck testing/quick` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `type Generator interface { Generate(rand *rand.Rand, size int) reflect.Value }` | `Generate(rand *rand.Rand, size int, a mem.Allocator = context.allocator) reflect.Value` | the value is new memory: everything that it holds (the block of the value, strings, the elements of slices, maps, what pointers point to) comes from `a`, and the value must not look at a variable of the method, which is gone when it returns (SPEC §5.1). `reflect.ValueOf(myStruct{x: 42})` of Go's test is `p := new(myStruct, a); p.x = 42; return reflect.ValueOf(p).Elem()` |
| `func Value(t reflect.Type, rand *rand.Rand) (value reflect.Value, ok bool)` | `Value(t, rand, a mem.Allocator = context.allocator) (value reflect.Value, ok bool)` | new memory. There is no function that gives back a value piece by piece: the caller passes an arena (`mem.NewArena`) and frees it, or resets it, when the value is no longer used. `Check` and `CheckEqual` do so, one arena for the whole run that is reset before each iteration |
| `Value` of a type for which there is none (`ok == false`): a function, an interface, a channel, an unsafe pointer | the same, and a dynamic array, a vector, a mask, an error, a tag, a route and a place too | the kinds that only Varemara has (SPEC §21) have no arbitrary value, as the others that Go leaves out |
| `Value` of a pointer to a pointer: `reflect.New(**T)` makes `***T` | `ok == false` for a type that is a pointer to a pointer (also as a field, an element or a pointee) | a program cannot make a type while it runs: it has the description of `*T` for a type `T` that is no pointer, and the one of `**T` (QUESTIONS 348), and `***T` has none. A pointer to a type that is no pointer is generated |
| `type Config struct { MaxCount int; MaxCountScale float64; Rand *rand.Rand; Values func([]reflect.Value, *rand.Rand) }` | `Values func([]reflect.Value, *rand.Rand, mem.Allocator)` | the function makes values, so it is given the allocator, which is the arena of the iteration |
| `var defaultMaxCount *int = flag.Int("quickchecks", 100, ...)`: the flag `-quickchecks` | the constant 100 | a package of the library defines no flag while the program starts: there is no `init`, and a variable of a package cannot start with a call of a function that keeps it (the same reason `flag.CommandLine` has). A test sets `MaxCount` or `MaxCountScale`. The flag is left out |
| `Check(f any, config *Config) error`, `CheckEqual(f, g any, config *Config) error` | `Check(f, config) cant SetupError, CheckError`, `CheckEqual(f, g, config) cant SetupError, CheckEqualError` | the error is the tag, below |
| `rand.New(rand.NewSource(time.Now().UnixNano()))` for a `Config` without a `Rand` | the same, and the source is given back before the function returns (`Rand.Free`) | the source is a block of the allocator of the context |
| the arguments of an iteration are values of the collector's | the arguments, the results of the call (`Value.Call(args, a)`) and the copies that `toInterfaces` makes are in the arena of the iteration, reset before the next one, so `f` must not keep what it is given or what it returns | the memory of the language is owned; nothing is left |
| `Check` of a function that can fail (`cant`) | the type of such a function has the kind `CantFunc` and not `Func`: `Check` fails with `SetupError`, "argument is not a function" | a function that can fail is not a function that returns one `bool` |
| `rune(rand.Intn(0x10ffff))` made into a string by `string(codePoints)` | `strings.FromRunes(codePoints, a)`, which writes a value that is no code point (a half of a UTF-16 pair) as U+FFFD, as Go's conversion does | the language has no conversion that allocates |

A `Generator` is found through the descriptions: the type of a parameter of the function that `Check` is given, the type of a field, an element, a key or a value of what is made, and the pointer to such a type (so a `Generate` method with a pointer receiver is found when the parameter is the pointer). The program does not have to convert the type to `Generator` anywhere (internal/lower: the types of the parameters and results of a function type that is put into an interface are held with it, QUESTIONS 362). A `Generate` method with a value receiver is called through the nil pointer that `Zero` makes for a pointer type, as in Go, where it is a panic: a program that asks for `*T` of a type `T` whose `Generate` has a value receiver ends there (here the call through the nil pointer is a fault of the memory, exit code 139, QUESTIONS 361).

## Left out

| What | Why |
|---|---|
| `SetupError`, `CheckError`, `CheckEqualError` and their methods `Error` | they are tags (below). `CheckError.Count` and `In` are the metadata `count` and `in`, `CheckEqualError.Out1` and `Out2` are `out1` and `out2`; the values are text, as `%#v` writes them, since the metadata of an error holds numbers, strings, bools and tags |
| the flag `-quickchecks` | above |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `SetupError("argument is not a function")`, `SetupError("function does not return one value")`, `SetupError("function does not return a bool")` | `Check.SetupError` | |
| `SetupError("cannot create arbitrary value of type %s for argument %d")` | `Check.SetupError`, the message "cannot create arbitrary value for an argument" | `typ`: the type, `arg`: the index of the argument |
| `*CheckError` | `Check.CheckError` | `count`: the number of the iteration, from 1; `in`: the arguments, each written as `%#v` writes it, with ", " between them |
| `SetupError("f is not a function")`, `SetupError("g is not a function")`, `SetupError("functions have different types")` | `CheckEqual.SetupError` | |
| `SetupError("cannot create arbitrary value ...")` | `CheckEqual.SetupError`, as above | `typ`, `arg` |
| `*CheckEqualError` | `CheckEqual.CheckEqualError` | `count`, `in`, `out1` and `out2`: the results of `f` and of `g`, each written as `%#v` writes it |

The message that Go's error has is a line made of the metadata; the message of an error here is a constant (SPEC §9.1), and the text of Go's line is `#<count>: failed on input <in>` (and `. Output 1: <out1>. Output 2: <out2>` for `CheckEqual`). A panic of `f` is not caught, as in Go.

## Memory

- `Value(t, rand, a)` allocates: the value is a block of `a`, and so is everything that it holds. A caller that wants it back passes an arena and frees the arena. A value of a type that has no arbitrary value (`ok == false`) leaves what it made so far in `a`, which an arena gives back too. What `Value` needs only while it runs (the `Zero` value that it asks for a `Generator`, the header of a slice that it has copied, the code points of a string, the index of a field) is given back before it returns.
- `Generator.Generate(rand, size, a)` allocates: the value is memory of `a`.
- `Check(f, config)` and `CheckEqual(f, g, config)` allocate nothing that they return: the array of arguments is a block of the allocator of the context, freed by a `defer`, and the arena of the values is destroyed by a `defer`, so a failure, a setup error and a pass leave nothing (`TestChecksLeakNothing`, under the tracking allocator; the sanitizers of the variants find none). The text of `in`, `out1` and `out2` is made in the arena and copied into the error. `Config.Rand` is the caller's and is not freed; the `Rand` of a `Config` without one is.
- `getMaxCount`, `functionAndType` and `arbitraryValues` do not allocate; `toInterfaces` and `toString` are unexported and allocate in the memory that they are given.

## SIMD

Nothing here is a loop over many bytes or numbers: the loops make the elements of one value (at most 49) and the iterations of a check call a function of the program.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `quick_test.go` | 8 | 8: `TestCheckEqual` (the 46 calls are a table), `TestCheckProperty`, `TestFailure`, `TestRecursive`, `TestEmptyStruct`, `TestMutuallyRecursive`, `TestNonZeroSliceAndMap`, `TestInt64` | |

Changes of the port: the functions of the table are the ones of Go; `fPtr` makes its copy with `new(int, context.temp)` (the address of a variable of the function cannot be returned); `myStruct.Generate` makes its value in `a`; the errors are read with `err.Tag` and `err.Route()`, and `TestInt64` writes its range with `%x` (the report has no `%#016x`).

Added, in `varemara_test.vare` (11 tests): every tag with its route and its metadata for `Check` and for `CheckEqual`, the number of iterations (`MaxCount`, `MaxCountScale`, the default, a function without parameters, the first input that fails), a `Rand` of the caller's (the same seed gives the same inputs), a `Generator` that the program never converts to the interface (as a parameter, a field, an element, a map value and a pointer receiver), every kind that `Value` makes and the ones that it does not, the ranges of the values, a recursive type, the text of `in` for a struct and a slice, and the memory: `Check` and `CheckEqual` that pass, fail or refuse the setup, and `Value` with an arena, leave no block under the tracking allocator. 19 tests in all.

The tests of `reflect` that Go draws arguments for with `testing/quick` (`TestReflectCallABI` of `abi_test.go`) use this package now, with the same seed as Go (step 40.5 had a generator of its own).
