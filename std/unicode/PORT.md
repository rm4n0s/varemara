# `unicode`, ported

Source: Go 1.27.3, `reference/go/src/unicode` (`letter.go`, `graphic.go`, `digit.go`, `casetables.go`, `tables.go`, and the tests `letter_test.go`, `graphic_test.go`, `digit_test.go`, `script_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. The tables of `tables.go` are derived from the Unicode Character Database, version 17.0.0, under the Unicode License V3, see `third_party/unicode/LICENSE`.

The whole package: the tables of the categories, the scripts and the properties, the questions about a character (`IsLetter`, `IsUpper`, `IsSpace`, `Is`, `In` and the others), the cases (`ToUpper`, `ToLower`, `ToTitle`, `To`, `SpecialCase`, `SimpleFold`), and the constants. It imports nothing, as Go's imports nothing.

`go run ./cmd/portcheck unicode` prints nothing for this package: 312 exported names in Go, 312 here.

## Changed

Everything that differs comes from one rule: **the tables are constant data of the program** (SPEC §16.5, §17.1). In Go the package builds five maps when the program starts and its tables are pointers to literals, which the Go linker lays out as data. Here nothing runs when the program starts: the package has no function that starts it, a program can use it before it has a heap, and a program has only the tables that it reaches (one that calls `unicode.IsDigit` has one table of ranges).

| Go | Here | Why |
|---|---|---|
| `var _Lu = &RangeTable{...}` and `Lu = _Lu`, `Upper = _Lu` | `var _Lu = RangeTable{...}` and `Lu = &_Lu`, `Upper = &_Lu` | the address of a literal is worked out when the program starts; the address of a variable is known before. `Lu` is a `*RangeTable` as in Go, and code that uses it is the same |
| `var Categories = map[string]*RangeTable{...}`, and so `Scripts`, `Properties`, `FoldCategory`, `FoldScript` | `var Categories = [...]NamedTable{{"C", &_C}, ...}`, an array of names with their tables, sorted by the bytes of the names | a map is built by code, in memory that nobody frees, in every program that has the package. `unicode.Categories["Lu"]` is `unicode.Lookup(unicode.Categories[:], "Lu")`, which is nil for a name that is not there, as the index of Go's map is; a `range` over it gives the names in order, where Go's gives them in any order |
| `var CategoryAliases = map[string]string{...}` | `var CategoryAliases = [...]Alias{{"Cased_Letter", "LC"}, ...}`, sorted | the same. `unicode.CategoryAliases["Letter"]` is `unicode.LookupAlias(unicode.CategoryAliases[:], "Letter")`, `""` for a name that is not there |
| (none) | `type NamedTable struct { Name string; Table *RangeTable }`, `type Alias struct { Name, Category string }`, `func Lookup(tables []NamedTable, name string) *RangeTable`, `func LookupAlias(aliases []Alias, name string) string`, in `names.vare` | what the arrays are made of and how they are searched (a binary search); the file is written for Varemara |
| `var GraphicRanges = []*RangeTable{L, M, N, P, S, Zs}`, `var PrintRanges = []*RangeTable{L, M, N, P, S}` | `[]*RangeTable{&_L, &_M, &_N, &_P, &_S, &_Zs}` and `{&_L, &_M, &_N, &_P, &_S}` | `L` is a variable, and a list of the values of variables is filled when the program starts; the addresses are the same pointers |
| `var TurkishCase SpecialCase = _TurkishCase` and `var AzeriCase SpecialCase = _TurkishCase`, two names of one slice | each is a literal with the four ranges | a variable that starts with another variable is filled when the program starts. The two no longer share their elements: a program that writes into `TurkishCase[0]` does not change `AzeriCase` |
| `var CaseRanges = _CaseRanges` and `var _CaseRanges = []CaseRange{...}` | `var CaseRanges = []CaseRange{...}`; there is no `_CaseRanges` | the same; nothing else named `_CaseRanges` |

`tables.vare` is not edited: `cmd/portcheck/gentables` writes it from Go's `tables.go` (`go run ./cmd/portcheck/gentables -o std/unicode/tables.vare`), with the changes of the first three rows and the seventh and everything else byte for byte, Go's comments included. A test of that command makes the file again and compares (`TestTablesOfTheLibrary`). Go's map `Properties` has its keys in an order that is not the order of their bytes (`"STerm"` after `"Sentence_Terminal"`): the command sorts every list itself, and `TestNamesAreSorted` checks what it wrote.

`letter.vare` and `digit.vare` are Go's files with the line of the port added, and nothing else changed.

## Left out

Nothing: every exported name of Go is here.

## Errors and their tags

None: no function of the package can fail. A rune that is no character (negative, a surrogate, above `MaxRune`) is in no table, and its case is itself; `To` with a case that does not exist gives `ReplacementChar`, as in Go.

## Memory

- No function takes memory, and none has an allocator: every question is a search in tables that are data of the program.
- `Lookup` and `LookupAlias` do not allocate: the table that `Lookup` returns is the one of the package, and the string that `LookupAlias` returns is a constant.
- The tables are variables, as in Go, and nothing stops a program from writing into one. They are never freed: the ranges behind `R16` and `R32` are hidden variables of the package, not memory of an allocator.
- A table that a program makes itself (`&unicode.RangeTable{R16: ...}`) is the program's memory, and `Is` only reads it.

## SIMD

Go has no assembly for this package. The functions whose work is a loop over numbers. What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

- `is16` and `is32`, behind `Is`, `In`, `IsOneOf` and every `Is...` question for a rune above Latin-1: a linear walk over at most 18 ranges (`linearMax`), or over the ranges of Latin-1, and a binary search over longer tables. A range is three numbers (`Lo`, `Hi`, `Stride`). Vectors could compare one rune with the `Lo` and `Hi` of four or eight ranges at once in the linear walk, if the table had `Lo` and `Hi` each in an array of its own; with Go's layout the numbers have to be gathered first, and Go's measurement (`TestCalibrate`) put the limit at 18 ranges for that reason: the walk is short. Measure before keeping.
- `lookupCaseRange` (behind `To`, `ToUpper`, `ToLower`, `ToTitle`) and `SimpleFold`: a binary search over `CaseRanges` (336 ranges) and `caseOrbit` (94 pairs). A search of that size is no work for vectors.
- `SpecialCase.ToUpper`, `ToTitle` and `ToLower`: the same search over a table of the caller, four ranges for Turkish.
- `IsOneOf` and `In`: a loop over a few tables, each a call of `Is`.

`IsUpper`, `IsLower`, `IsLetter`, `IsDigit`, `IsNumber`, `IsSpace`, `IsControl`, `IsPunct`, `IsSymbol`, `IsMark`, `IsGraphic` and `IsPrint` answer for a rune of Latin-1 from the table `properties`, one byte for each: no loop. The loops over text that ask these questions for every character are in `strings` and `bytes` (`ToUpper`, `ToLower`, `EqualFold`, `Fields`, `TrimSpace`), and their ASCII cases are in the lists of those packages (SPEC §17.4).

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `digit_test.go` | 2 | 2 | |
| `graphic_test.go` | 10 | 10 | |
| `letter_test.go` | 14 tests, 3 benchmarks | 13 | `TestCalibrate`, with its helpers `fakeTable`, `linear` and `binary`: it runs only with Go's flag `-calibrate`, to measure where a linear search stops being faster, and needs `sort` and `runtime.GOARCH`. The 3 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `script_test.go` | 2 | 2 | |
| `example_test.go` | 14 examples | | all: a test file of examples |

27 of Go's 28 tests, and 3 of this package for `names.vare`: `TestNamesAreSorted` (every list goes up by the bytes of its names, with no name twice, which the search needs), `TestLookup` (every name of the five lists gives its own table; the names of the package are those tables; a name that is not there gives nil) and `TestLookupAlias`. The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

How the tests are ported:

- They are tests of the package itself (`package unicode`); Go's are in `unicode_test` with a dot import.
- `[]rune(s)` is `runesOf(s)`, the runes in temporary memory: Varemara has no such conversion.
- `TestCategories` and `TestProperties` walk the arrays and ask `Lookup`, where Go's walk the maps and index them; the map of what was not tested is freed at the end of the test.
- `TestSpecialCaseNoMapping` asks `special.ToLower` for each rune of the text, where Go's calls `strings.ToLowerSpecial`, which does that: `strings` imports this package and comes with step 11.12.
- The verbs `%04X` and `%U` are `%x`: the tests have a small formatter of their own until `fmt` exists.

`testdata/run/11.3-unicode` is a program that asks the package what thirteen characters are, with their scripts, cases and folds; what it prints is what the same program prints in Go 1.27.3. `unicode/utf8` compares its constants with `MaxRune` and `ReplacementChar` of this package now, as Go's test does.
