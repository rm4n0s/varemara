# `vare/scanner`, ported

Source: `internal/source` (`doc.go`, `pos.go`, `file.go`, `diag.go` and `source_test.go`) and `internal/lexer` (`doc.go`, `lexer.go` and `lexer_test.go`) of this repository, step 42.1. They are ports of the project's own code, not of Go's library: there is no package of Go to compare with, so `cmd/portcheck` has nothing to say about them (`std/README.md`). What holds them to the originals is `internal/frontcompat` (below). The files keep their names, `pos.vare`, `file.vare`, `diag.vare`, `lexer.vare`, and each has its tests, `*_test.vare`; `doc.vare` has the package comment of the two `doc.go` files.

Source files, positions in them, the diagnostics that are reported about a Varemara program (`file:line:col: message`), and the lexer that turns a file into tokens. All of it is here, with the same names, in the same order and with the same messages. The types of `internal/source` keep their names (`Pos`, `Position`, `Set`, `File`, `Diagnostic`, `Diagnostics`) and so does the lexer (`Lexer`, `New`, `Next`, `DirectivePrefix`): a mistake of the source is added to a `*scanner.Diagnostics`, which the caller makes and gives to the lexer, and later to the parser and the checker, as the compiler does with `*source.Diagnostics`. The steps 42.2 to 42.8 build on the functions below.

**What holds the two to each other.** The Go test `internal/frontcompat.TestTokens` runs `varemara dev tokens` and `dump tokens` (the program `tools/internal/dump`, which reads a file with this package) over every `.vare` file of `std`, `tools`, `examples` and `testdata`: the same bytes on the standard output and on the standard error output (the diagnostics), and the same exit code. `TestTokensMalformed` does the same for 70 sources that no file of the repository has (every mistake that the lexer reports, the tables of the tests of the lexer) and for 520 copies of the 13 files of `testdata/lexer` and of this package with something put into them at a place that a generator of fixed seed picks (41 of the 590 are not UTF-8, which neither program reads: only their exit codes are compared). A test of this package, `TestVectorsAgree`, holds the version of the lexer with vectors to its loops.

## The exported names, with their parameters

`a` is the allocator that the function takes its memory from (`context.allocator` when it is left out).

| Name | Signature | Does |
|---|---|---|
| `Pos` | `type Pos int32` | a position in a `Set`; `NoPos` is none |
| `Pos.IsValid` | `func (p Pos) IsValid() bool` | |
| `Position` | `type Position struct{ File string; Line, Col int }` | a position as people read it; `Col` counts bytes |
| `Position.IsValid` | `func (p Position) IsValid() bool` | |
| `Position.String` | `func (p Position) String(a mem.Allocator = context.allocator) string` | `file:line:col`, or `-`; allocates but for `-` |
| `Set` | `type Set struct{...}` | the files of one compilation, each with a range of positions |
| `NewSet` | `func NewSet(a mem.Allocator = context.allocator) *Set` | allocates |
| `Set.Free` | `func (s *Set) Free()` | gives back the set and the line tables of its files |
| `Set.Add` | `func (s *Set) Add(f *File) *File` | |
| `Set.Remove` | `func (s *Set) Remove(f *File)` | takes a file out of the set and gives back its line table, for a tree that is freed while the set lives on (the snapshots of `tools/internal/ide`, step 45.1); its range of positions is not given again. New: the compiler's set lives as long as one build |
| `Set.End` | `func (s *Set) End() int` | how many positions were given to files, the removed ones included, of the 2,147,483,647 that a `Pos` holds. New, for the same user, which starts a new set before they run out |
| `Set.Files` | `func (s *Set) Files() []*File` | a view, good until the next `Add` |
| `Set.File` | `func (s *Set) File(p Pos) *File` | the file that `p` lies in, or nil |
| `Set.Offset` | `func (s *Set) Offset(p Pos) int` | the offset in its file, or -1 |
| `Set.Position` | `func (s *Set) Position(p Pos) Position` | |
| `File` | `type File struct{ Name string; Content []byte; ... }` | one source file |
| `File.Base`, `File.Size` | `func (f *File) Base() int`, `Size() int` | |
| `File.Free` | `func (f *File) Free()` | gives back the line table; for a file that `ReadFile` made also the file, its name and its bytes |
| `File.Pos` | `func (f *File) Pos(offset int) Pos` | an offset outside the file is clamped |
| `File.Line`, `File.Column` | `func (f *File) Line(p Pos) int`, `Column(p Pos) int` | from 1; the column counts bytes |
| `ReadFile` | `func ReadFile(name string, a mem.Allocator = context.allocator) *File cant SourceReadFailed, SourceNotUTF8` | allocates; the tags are below |
| `Diagnostic` | `type Diagnostic struct{ Pos Pos; Msg string }` | |
| `Diagnostics` | `type Diagnostics struct{...}` | the zero value is ready to use |
| `NewDiagnostics` | `func NewDiagnostics(a mem.Allocator = context.allocator) *Diagnostics` | allocates; the list and every text are blocks of `a` |
| `Diagnostics.Free` | `func (d *Diagnostics) Free()` | gives back the texts and the list, and the value that `NewDiagnostics` made |
| `Diagnostics.Add` | `func (d *Diagnostics) Add(pos Pos, format string, args ...any)` | the text is new memory of the diagnostics |
| `Diagnostics.Append` | `func (d *Diagnostics) Append(other *Diagnostics)` | copies the texts |
| `Diagnostics.Len`, `List` | `func (d *Diagnostics) Len() int`, `List() []Diagnostic` | `List` is a view, good until the next change |
| `Diagnostics.Sort` | `func (d *Diagnostics) Sort(set *Set)` | by file, line, column and message; removes the equal ones and gives their texts back |
| `Diagnostics.Print` | `func (d *Diagnostics) Print(w io.Writer, set *Set) cant DiagnosticsWriteFailed` | |
| `MaxPrinted` | `const MaxPrinted = 50` | |
| `Lexer` | `type Lexer struct{...}` | |
| `New` | `func New(file *File, diags *Diagnostics, a mem.Allocator = context.allocator) *Lexer` | allocates the lexer; `file` is in a `Set` |
| `Lexer.Free` | `func (l *Lexer) Free()` | gives back the lexer and what it made |
| `Lexer.Next` | `func (l *Lexer) Next() (pos Pos, kind token.Kind, lit string)` | the next token, `EOF` again and again at the end |
| `DirectivePrefix` | `const DirectivePrefix = "//vare:"` | |

## Changed

What differs from the Go packages beyond the conventions of SPEC §17.1 (`std/README.md`), with the reason:

| Go | Here | Why |
|---|---|---|
| `func NewSet() *Set` | `NewSet(a mem.Allocator = context.allocator) *Set` and `Set.Free` | the memory of the set, of its table of files and of the line tables of its files is `a`'s |
| `func (s *Set) Files() []*File` | the same, a view of the table of the set | the table grows with `Add` |
| `func (p Position) String() string` | `String(a mem.Allocator = context.allocator) string` | new memory; `fmt` calls a `String` that takes an allocator with a memory of its own, so `%s` of a `Position` prints as in Go |
| `File.lines []int`, built on first use with `append` | `lines [dynamic]int`, made with the allocator that `Set.Add` gave the file (that of the `Set`), or of the context for a file that is in no set | the first `append` of a dynamic array takes the allocator of the context, not the one of the set |
| `type File struct{ Name string; Content []byte; base int; lines []int }` | the same and `alloc`, `owned` | `owned` is set by `ReadFile`: `File.Free` then gives back the file, its name and its bytes, and for a file that the program made (a literal) only the line table, never its name or its bytes |
| `func ReadFile(name string) (*File, error)` | `ReadFile(name string, a mem.Allocator = context.allocator) *File cant SourceReadFailed, SourceNotUTF8` | see "Errors" |
| `type Diagnostics struct{ list []Diagnostic }` | `list [dynamic]Diagnostic`, `alloc`, `owned`, `NewDiagnostics(a)` and `Free` | the texts are `fmt.SprintfIn(a, ...)`; the zero value keeps working, with the allocator of the context |
| `Diagnostics.Append(other)` shares the strings | copies them | the two lists are freed on their own; a text is freed once |
| `Diagnostics.Sort(set)` with `sort.SliceStable` and a closure over a slice of `struct{Position; Diagnostic}` | `slices.SortStableFunc` over keys that are made in `context.temp`; the text of a diagnostic that is removed as equal to the one before is given back | the same order, with the same comparison: file, line, column, message |
| `Diagnostics.Print(w io.Writer, set *Set) error` | `... cant DiagnosticsWriteFailed` | see "Errors" |
| `Lexer` fields `file`, `src`, `diags`, `ch`, `offset`, `rdOffset`, `insertSemi`, `quiet`, `badOffset`, `reported map[int]bool` | the same, and `scalar`, `alloc`, `raws` | `reported` is made with `make(map[int]bool, alloc)` at the first mistake; `raws` has the raw strings that lost their carriage returns; `scalar` is set by the tests of the vectors only (below) |
| `func New(file *source.File, diags *source.Diagnostics) *Lexer` returns `&Lexer{...}` | `New(file, diags, a) *Lexer` allocates the lexer with `new(Lexer, a)`; `Lexer.Free` | the address of a variable of the function would be gone when it returns (SPEC §5.1) |
| the text of a token is `string(l.src[start:l.offset])`, a copy | a view of the bytes of the file (`unsafe.String`), good as long as the file is | no copy and no memory for the texts of a file of 100,000 tokens; the exceptions are two: a raw string with carriage returns, whose text without them is a block of the lexer (`raws`, given back by `Free`), and the text of a byte that is not UTF-8, which is the constant `"�"` as `string(rune)` gives it |
| `token.Kind` printed with `%v` and `String()` | `String(a)`, called by `fmt` with a memory of its own | see `vare/token` |
| `scanNumber` has a closure `report` that holds `reported` | the method `reportOnce(reported *bool, offset, format, args...)` | no closure that makes variables of the function escape |
| `commentEndsLine` puts the lexer back in a `defer func() {...}()` | the look is `commentsEndLine`, and `commentEndsLine` puts the lexer back after it | the same, without a closure |
| `fmt.Sprintf("%#U", ch)` inside the message | `"illegal character %#U"` with `ch` as an argument | the same text |
| `doc.go` of each package | `doc.vare`, one package comment | the two packages are one here |
| `skipRun`, `skipDigits`, `vectors`, `lead`, `text`, `reportOnce` | new, unexported | the vectors (below), the views of the file and the message once; they are placed before the first function that uses them, not where Go's order would put them, since Go has none of them |

## Left out

| What | Why |
|---|---|
| `FuzzLexer` | there is no fuzzing in `testing` (the language has no `testing.F`). Its seed corpus and the property that it checks (the tokens end in `EOF`, the positions do not go back, the lexer makes progress) are `TestCutFiles` of this package, over the files of `testdata/lexer` cut at every 7th place and with a bad byte put in at the same places, and `frontcompat.TestTokensMalformed` |
| the flag `-update` of `TestGolden` | the golden files `testdata/lexer/*.tokens` belong to `internal/lexer`, which still has them and its test of them; this test only reads them |
| `errors.Is(err, errWrite)` in `TestDiagnosticsPrintWriteFailed` | an error is not wrapped (SPEC P6): the failure of the writer is not the cause of `DiagnosticsWriteFailed`, it is replaced by it, as the table below says |
| `TagDiagnosticsWriteFailed`, `TagSourceReadFailed`, `TagSourceNotUTF8` (exported constants of the strings of the tags) | a tag is a name of the function that fails here: `Diagnostics.Print.DiagnosticsWriteFailed`, `ReadFile.SourceReadFailed`, `ReadFile.SourceNotUTF8` |

Every other name of `internal/source` and `internal/lexer` is here.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `source.ReadFile`: `errors.NewErr(TagSourceReadFailed, err)` for `os.ReadFile` | the tag `SourceReadFailed` of `ReadFile` | `file`: the name; `text`: the message of the error of `os.ReadFile` (Go's tag has it as its cause, which is not wrapped here) |
| `source.ReadFile`: `errors.New(TagSourceNotUTF8, ...)` | the tag `SourceNotUTF8` of `ReadFile` | `file` |
| `Diagnostics.Print`: `errors.NewErr(TagDiagnosticsWriteFailed, err)` | the tag `DiagnosticsWriteFailed` of `Diagnostics.Print`, for a failure of the first write and for one of the line "too many errors" | none: the writer's own error is replaced (E3 of the AI guide), as Go's wraps it |

The messages are constants (SPEC §9.1): "source file cannot be read", "source file is not valid UTF-8", "diagnostics cannot be written". A mistake in the program that is read is never an error of the package: it is a diagnostic in the list. The lexer fails with nothing.

## Memory

Go's code never frees; the collector does. Here every type that makes memory has an allocator that the caller gave it, and a `Free`; the way to use them is an arena that is destroyed when the whole run has ended (the tool `dump` does), and `Free` is for a caller that has no arena.

- `NewSet(a)` allocates the set, which holds `a`; `Set.Add` makes the table of files and `File.lineStarts` the table of lines of a file with it. `Set.Free` gives back the table, the line tables of the files and the set. The files are the caller's.
- `ReadFile(name, a)` allocates the `File`, a copy of the name and the bytes of the file, all of `a`; a call that fails allocates nothing that stays (the bytes are given back when the file is not UTF-8). `File.Free` gives all of it back, and the line table. The `File` of a literal owns nothing, and `Free` gives back only its line table.
- `NewDiagnostics(a)` allocates the value; `Add` allocates the text (`fmt.SprintfIn(a, ...)`) and the list grows through `a` too. `Append` clones the texts into the allocator of the receiver. `Sort` makes its keys in `context.temp` and gives back the text of every diagnostic that it removes. `Free` gives back the texts, the list and, for a value that `NewDiagnostics` made, the value. The zero value uses the allocator of the context, and `Free` leaves it empty.
- `New(file, diags, a)` allocates the lexer. `Next` allocates in three cases only: the table of the lines of the file when it is first asked for (a mistake that has a position asks), the map `reported` at the first mistake, and the text of a raw string that had carriage returns. `Lexer.Free` gives back all three, and the lexer.
- `Position.String(a)` allocates but for `-`; `Pos`, `File.Line` and `File.Column` allocate the table of lines once; `Set.File`, `Set.Offset`, `Set.Position` and `Diagnostics.Print` allocate nothing but that (the formatting of `Print` goes through `fmt`, which has its own buffer).
- The tests run under the tracking allocator: no leak, no double free, no bad free (`TestEverythingIsGivenBack`, `TestArenaGivesBackAll`, `TestDiagnosticsOwnTheirText`); every other test makes an arena of its own, or frees what it makes.

## SIMD

The functions of the lexer whose work is a loop over the bytes of a run, and the table of lines. Each has the loop of the port, which is what a build with `-no-simd` runs (the field `scalar` of the lexer does the same for the tests and the benchmarks), and a version that asks for the rest of a run 16 bytes at a time once the loop has read 16 characters of it (`lead`; a run shorter than that is read as before: most identifiers, strings and white space are). The runs are functions of `internal/bytescan`, which compares 16 bytes with a mask and counts its bits, and 32 with AVX2 for a run that goes on behind its first 32 bytes. They skip only what `next` takes without a word (ASCII, no NUL), so a character that has a diagnostic is always read by the loop. `docs/SIMD.md` ("`vare/scanner` (step 42.1)") has the numbers, measured with gcc, clang and the native backend against the loop of the port: every function that has a version is at least 2.0 times as fast as the loop from 64 bytes of the run on with all three, and 1.0 at 8 bytes, where no version is called; `LineStarts` from 512 bytes on.

| Function | The loop | The version |
|---|---|---|
| `Lexer.scanIdentifier` | letters and digits one at a time | `bytescan.IdentRun` |
| `Lexer.skipWhitespace` | space, tab, carriage return and (when no semicolon is pending) newline | `bytescan.SpaceRun`, and `bytescan.BlankRun` when a newline would make a semicolon |
| `Lexer.scanComment` | to the newline (`//`), or to `*/` (`/*`) | `bytescan.LineCommentRun`, `bytescan.BlockCommentRun` |
| `Lexer.scanString` | to the quote, a backslash or the newline | `bytescan.StringRun` |
| `Lexer.scanRawString` | to the backquote, counting carriage returns | `bytescan.RawStringRun` |
| `Lexer.digits` | decimal and hexadecimal digits and `_` | `bytescan.DigitRun`, `bytescan.HexDigitRun`; `Lexer.skipDigits` counts the separators of what was skipped with `bytes.Count` |
| `File.lineStarts` | one byte at a time, appending the offset behind each newline | `File.lineStartsVectors`: a mask of the newlines of each 16 bytes, from 512 bytes on |

Without a version, and why: `Lexer.scanRune` (a rune literal has one character: a run of 16 is a mistake), `Lexer.scanNumber`, `invalidSep` and `Lexer.scanEscape` (a number and an escape are a few bytes; the long digits are `digits`), `Lexer.startsLine` (the spaces and tabs before a directive, which are few), `Lexer.commentsEndLine` (a look ahead that reads comments with the same loops, over comments that `scanComment` reads again), `Lexer.next` (a character at a time, with the diagnostics of NUL, broken UTF-8 and a byte order mark), `Lexer.switch2`, `switch3`, `switch4` and `Next` (a switch on a character), `Diagnostics.Sort` and `Print` (a comparison sort over a few mistakes, and formatting), `File.position` and `Set.File` (binary searches), and `ReadFile` (its validation is `utf8.Valid`, which has its own version).

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `source_test.go` | 9: `TestPosition`, `TestSetFileAndOffset`, `TestFileLine`, `TestFileColumn`, `TestPositionString`, `TestDiagnosticsSortAndPrint`, `TestDiagnosticsPrintLimit`, `TestDiagnosticsPrintWriteFailed`, `TestReadFile` | all 9, in `pos_test.vare`, `file_test.vare` and `diag_test.vare` by the file of the code that they test | |
| `lexer_test.go` | 5: `TestGolden` (8 golden files), `TestKinds` (44 sources), `TestEOFRepeats`, `TestMalformed` (53 sources), `FuzzLexer` | 4, in `lexer_test.vare`, with all their rows | `FuzzLexer` (above) |

Changes of the port: a test makes an arena in its own function (`context.allocator = arena.Allocator()`, `defer arena.Destroy()`), since an assignment to `context.allocator` lasts for the function that makes it and its callees; a file for a test is a `File{...}` literal whose bytes come from `strings.Bytes(s, context.temp)`; the files of `testdata/lexer` are read from the repository (`../../../testdata/lexer`); a table of the tests is the same table.

Added (9 tests, 22 in all with the 13 that are ported): `varemara_test.vare` (5 tests: `TestEverythingIsGivenBack`, `TestArenaGivesBackAll`, `TestDiagnosticsOwnTheirText`, `TestTokenText`, `TestCutFiles`) and `simd_test.vare` (4 tests: `TestVectorsAgree`, which lexes 16 kinds of run of 47 lengths with 29 bytes put into them at 13 places and compares the lexer with the vectors and the one without, `TestVectorsAgreeInFiles`, `TestLineStarts` and `TestLineStartsPair`), and `bench_simd_test.vare` (9 pairs of benchmarks). Every tag has its route test (`varemara test` asks for it). `internal/bytescan` has 8 more tests, one for each run (`PORT.md` there).

The Go side of the step has its tests in `internal/frontcompat` (`TestTokens`, `TestTokensMalformed`, `TestTokensDiffer`, `TestDevToolDump`), `internal/build` (`tool_test.go`), `cmd/varemara` (`tool_test.go`), `cmd/stdembed` and `tools` (`embed_test.go`), and the package `testdata/vtest/42.1-env`.
