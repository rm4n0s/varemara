# `flag`, ported

Source: Go 1.27.3, `reference/go/src/flag/flag.go`, with its tests `flag_test.go` and `export_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

The flags of a command line: sets of them, the types that Go has, flags of a type of the program, and the usage message. All of the package is here (`TextVar` came with step 19.1, after the package `encoding`). What is printed, the messages and the usage, is Go's text.

`go run ./cmd/portcheck flag` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `type Value interface { String() string; Set(string) error }` | `type Value interface { String(a mem.Allocator) string; Set(s string) cant }` | the text is new memory, and the error is built in. What a `Value` holds is a pointer: an interface points to its value (SPEC §5.1), and a flag keeps it |
| `Getter.Get() any` returns the value | it returns a pointer to it: `*g.Get().(*int)` | a function cannot return a value that is no pointer as an `any` (SPEC §5.1) |
| `func (f *FlagSet) Parse(arguments []string) error` | `... cant Help, BadSyntax, NotDefined, BadValue` | below |
| `func (f *FlagSet) Set(name, value string) error`, `func Set(...)` | `... cant` | `NotDefined`, and what the `Set` of the flag's `Value` fails with |
| `func (f *FlagSet) Func(name, usage string, fn func(string) error)`, `Func`, `BoolFunc` | `fn func(string) cant` | the function is kept as it is, not cloned: what it uses of the functions around it must be there while `Parse` runs |
| `func NewFlagSet(name string, errorHandling ErrorHandling) *FlagSet` | `func NewFlagSet(name string, errorHandling ErrorHandling, a mem.Allocator = context.allocator) *FlagSet` | new memory |
| `func UnquoteUsage(flag *Flag) (name string, usage string)` | `func UnquoteUsage(flag *Flag, a mem.Allocator = context.allocator) (name string, usage string)` | `usage` is new memory |
| `TextVar` gives the text of an argument to `UnmarshalText` | the same, with the memory of the set as the allocator | what the variable keeps of it lives as long as the set. The default value is copied as it is, so it must live as long too |
| | `func (f *FlagSet) Free()` | gives back what a set owns. Not in Go |
| `CommandLine` is made by an `init` function | it is the address of a variable of the package, and its `Usage` is put in place when the set is first used | the port was written before `init` functions existed (SPEC §24.2) and stays as it is, and a variable cannot start with a function that uses it. Before the first flag is defined `CommandLine.Usage` is nil |
| a `String` method that panics for the zero value of its type is reported under the usage | it ends the program | there is no `recover`: a `String` method must work for the zero value |

The place of a `Set` that came before the definition of its flag, which the panic of `Var` names, is the one of the call of `Set` by its name (`//vare:caller`); for a call through a function value it is `?:0`.

## Left out

| What | Why |
|---|---|
| `ErrHelp` | the tag `Help` of `FlagSet.Parse` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrHelp` | `FlagSet.Parse.Help` | |
| `bad flag syntax: %s` | `FlagSet.Parse.BadSyntax` | `arg` |
| `flag provided but not defined: -%s` | `FlagSet.Parse.NotDefined` | `name` |
| `flag needs an argument: -%s` | `FlagSet.Parse.BadValue` | `name` |
| `invalid value %q for flag -%s: %v`, `invalid boolean value %q for -%s: %v`, `invalid boolean flag %s: %v` | `FlagSet.Parse.BadValue` | `name`, `value`, `cause`: the tag of what the `Set` method failed with, `why`: its message |
| `no such flag -%v` | `FlagSet.set.NotDefined`, of `Set` | `name` |
| `errParse` (`parse error`) | `NotParsed` of the `Set` method of each type but the string | `value` |
| `errRange` (`value out of range`) | `OutOfRange` of the `Set` method of each number | `value` |

The message that Go's error has is the line that `Parse` prints; the message of an error here is a constant, and its parts are the metadata.

## Memory

- A `FlagSet` takes its memory from an arena of its own, in chunks of the allocator that `NewFlagSet` was given, or, for a set that is a variable, of `context.allocator` at its first use. In it are the flags, the variables that `Bool`, `Int`, `Int64`, `Uint`, `Uint64`, `String`, `Float64` and `Duration` return, the texts of the default values, and the lists. `Free` gives all of it back, and the set itself when it is one of `NewFlagSet`. The set of the command line is never freed.
- The name and the usage of a flag, the name of a set and the arguments are not copied: they must live as long as the set. The value of a string flag is a part of an argument.
- `UnquoteUsage(flag, a)` allocates `usage`, one block of `a`, which the caller frees with `strings.Free(usage, a)`; `name` is a part of `flag.Usage` or a constant.
- `Arg` and `FlagSet.Arg`: each does not allocate, it returns an argument.
- `Args` and `FlagSet.Args`: each does not allocate, it returns a part of the list that `Parse` was given.
- `FlagSet.Name` does not allocate: it returns the string that the set was given.
- `Visit` and `VisitAll` sort the flags in `context.temp`, and give the list back; `PrintDefaults` and the messages are written there too.

## SIMD

Nothing here is a loop over many bytes or numbers: the arguments of a command line are short. `UnquoteUsage` looks for two back quotes.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `flag_test.go` | 24 | 20 | `TestExitCode`, `TestInvalidFlags`, `TestRedefinedFlags` and `TestDefineAfterSet`, which end the program, are the programs `testdata/run/11.21-exit-*`, `11.21-invalid-*`, `11.21-redefined*` and `11.21-after-set` |
| `export_test.go` | `ResetForTesting` | all of it | |
| `example_*_test.go` | 6 examples | | parts of them are in `testdata/run/11.21-flag`; `ExampleTextVar` with `TextVar` |

Of the rows of Go's tests one is gone with what it tests: `TestPrintDefaults` has no flags `ZP0` and `ZP1`, whose `String` method panics for the zero value. `TestIntFlagOverflow` does nothing on a processor of 64 bits, as in Go.

Added, in `varemara_test.vare` (11 tests): `TextVar` (Go has an example of it), every tag with its route and its metadata, what a variable has after a value that it does not take, the messages that `Parse` prints, where the flags end, `UnquoteUsage`, the default of a `Value` of the program, the forms that take a variable, and the memory of a set. 31 tests in all.

Programs: `testdata/run/11.21-flag` prints what the same program prints in Go; `11.21-exit-h`, `11.21-exit-help`, `11.21-exit-undefined` and `11.21-exit-defined` are the cases of `TestExitCode`; `11.21-panic-parse` is `PanicOnError`.
