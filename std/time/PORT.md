# `time`, ported

Source: Go 1.27.3, `reference/go/src/time` (`time.go`, `format.go`, `format_rfc3339.go`, `zoneinfo.go`, `zoneinfo_read.go`, `zoneinfo_unix.go`, `zoneinfo_android.go`, `sleep.go`, `tick.go`, and the tests `time_test.go`, `format_test.go`, `zoneinfo_test.go`, `zoneinfo_unix_test.go`, `zoneinfo_android_test.go`, `mono_test.go`, `sleep_test.go`, `tick_test.go`, `export_test.go`, `internal_test.go`); BSD 3-Clause, see `third_party/go/LICENSE`.

The package measures and displays time: a `Time` (an instant with nanoseconds, a wall clock reading and a monotonic one, in a `Location`), a `Duration`, the calendar (`Date`, `AddDate`, `ISOWeek`, `Truncate`, `Round`), formatting and parsing with layouts, time zones from the IANA database of the system, the forms for other programs (binary, text, JSON), `Sleep`, and the timers (`Timer`, `Ticker`, `After`, `AfterFunc`, `Tick`). All of Go's package for Unix is here but the two methods for `encoding/gob`.

Below the package Go has its runtime: the clocks, the sleep and the timers of the scheduler. Here the clocks and the sleep are four functions of the layer to the system (`std/runtime/time_hosted.vare`, SPEC §16.6), and the timers are this package's: one thread of the system that is started with the first timer.

The package does not import `os`, which imports it (`os.FileInfo.ModTime`): it reads the files of the time zones and the environment through the runtime.

`go run ./cmd/portcheck time` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `sys_unix.go` (the calls of the system that read a file) has no file: `zoneinfo_read.vare` calls the runtime. `zoneinfo_wasm32.vare` is Go's `zoneinfo_wasip1.go`, for a web page too: the local time of a module of WebAssembly is UTC (Go asks a browser for its zone), and `LoadLocation` looks into the directories of the other systems, which a host may have opened (Go looks nowhere under WASI).

## Changed

**Strings are new memory, and three are constants.**

| Go | Here | Why |
|---|---|---|
| `func (t Time) String() string` | `func (t Time) String(a mem.Allocator = context.allocator) string` | new memory |
| `func (t Time) GoString() string` | `func (t Time) GoString(a mem.Allocator = context.allocator) string` | new memory |
| `func (t Time) Format(layout string) string` | `func (t Time) Format(layout string, a mem.Allocator = context.allocator) string` | new memory |
| `func (t Time) AppendFormat(b []byte, layout string) []byte` | `func (t Time) AppendFormat(b [dynamic]byte, layout string) [dynamic]byte` | a function that appends works on a dynamic array |
| `func (d Duration) String() string` | `func (d Duration) String(a mem.Allocator = context.allocator) string`, and `func (d Duration) AppendString(b [dynamic]byte) [dynamic]byte`, which is not in Go | new memory; the second appends without a string in between |
| `func (m Month) String() string` | the same, and nothing is allocated: for a value that is no month it returns the constant `"%!Month(?)"` where Go returns `"%!Month(13)"` | the name of a month is a constant; the number would be new memory |
| `func (d Weekday) String() string` | the same, with `"%!Weekday(?)"` | the same |
| `func (l *Location) String() string` | the same: the name is memory of the Location | |

**The errors are tags** (below): `Parse`, `ParseInLocation`, `ParseDuration`, `LoadLocation`, `LoadLocationFromTZData` and the methods that read and write a `Time` for other programs.

| Go | Here |
|---|---|
| `func Parse(layout, value string) (Time, error)` | `func Parse(layout, value string) Time cant BadValue, ExtraText, OutOfRange, Mismatch` |
| `func ParseInLocation(layout, value string, loc *Location) (Time, error)` | `func ParseInLocation(layout, value string, loc *Location) Time cant BadValue, ExtraText, OutOfRange, Mismatch` |
| `func ParseDuration(s string) (Duration, error)` | `func ParseDuration(s string) Duration cant InvalidDuration, MissingUnit, UnknownUnit` |
| `func LoadLocation(name string) (*Location, error)` | `func LoadLocation(name string) *Location cant InvalidName, UnknownZone, BadData, TooLarge, Failed` |
| `func LoadLocationFromTZData(name string, data []byte) (*Location, error)` | `func LoadLocationFromTZData(name string, data []byte, a mem.Allocator = context.allocator) *Location cant BadData` |
| `func (t Time) AppendBinary(b []byte) ([]byte, error)` | `func (t Time) AppendBinary(b [dynamic]byte) [dynamic]byte cant UnexpectedZoneOffset` |
| `func (t Time) MarshalBinary() ([]byte, error)` | `func (t Time) MarshalBinary(a mem.Allocator = context.allocator) []byte cant UnexpectedZoneOffset` |
| `func (t *Time) UnmarshalBinary(data []byte) error` | `func (t *Time) UnmarshalBinary(data []byte, _ mem.Allocator = context.allocator) cant NoData, UnsupportedVersion, InvalidLength` |
| `func (t Time) MarshalJSON() ([]byte, error)` | `func (t Time) MarshalJSON(a mem.Allocator = context.allocator) []byte cant YearOutOfRange, ZoneHourOutOfRange` |
| `func (t *Time) UnmarshalJSON(data []byte) error` | `func (t *Time) UnmarshalJSON(data []byte, _ mem.Allocator = context.allocator) cant NotJSONString, BadValue, ExtraText, OutOfRange` |
| `func (t Time) AppendText(b []byte) ([]byte, error)` | `func (t Time) AppendText(b [dynamic]byte) [dynamic]byte cant YearOutOfRange, ZoneHourOutOfRange` |
| `func (t Time) MarshalText() ([]byte, error)` | `func (t Time) MarshalText(a mem.Allocator = context.allocator) []byte cant YearOutOfRange, ZoneHourOutOfRange` |
| `func (t *Time) UnmarshalText(data []byte) error` | `func (t *Time) UnmarshalText(data []byte, _ mem.Allocator = context.allocator) cant BadValue, ExtraText, OutOfRange` |

Inside the package the helpers of `Parse` return a bool where Go's return the placeholder errors `errBad`, `errAtoi` and `errLeadingInt` (`lookup`, `getnum`, `getnum3`, `skip`, `atoi`, `leadingInt`, `parseNanoseconds`: the last result is `bad`), and `parse` returns a `parseFail` beside the `Time`, which says what went wrong: an error is memory, and `Parse` makes the one error with its own tag. `appendStrictRFC3339` returns a number in place of its two errors, and `parseStrictRFC3339` a `parseFail`. Go's `unitMap` is the function `unitOf`, with a `switch`.

**A `Location` lives as long as the program**, as the plan says: a `Time` holds a pointer to it.

- *`LoadLocation` loads a name once* and returns the same `*Location` for it afterwards, also when the file has changed since; the Location is memory of the heap of the program (`mem.Heap()`), never freed. In Go every call reads the file and makes a new Location, which the collector frees.
- *`FixedZone` returns the same `*Location` for the same name and offset*, kept in a list for the life of the program, with a copy of the name. Go makes a new one at every call but for the offsets of whole hours without a name (`unnamedFixedZones`, which the list replaces).
- *The zones of texts are limited.* `Parse`, `ParseInLocation` and the methods that read a `Time` make a Location for a name or an offset that they do not know. A text can come from a network (the `Expires` of a cookie), so at most 1000 Locations are made in this way; from then on a `Time` with an unknown zone is in UTC. The instant is the same.
- *`LoadLocationFromTZData(name, data, a)` allocates*, since it makes a new Location at every call: two blocks of `a`, which `l.Free()` gives back when no `Time` is in that Location any more. `Free` is not in Go; for every other Location it does nothing.
- *A Location is one block*: its zones, its transitions, and behind them the names of the zones, the rule for the time after the last transition and the name of the Location. Go makes each by itself. Where Go makes a new `zone` for the cache of "now" (a zone of the rule that is in no transition), the Location has a field for it.
- *The sources of the database are directories*: the one that `ZONEINFO` names, then `/usr/share/zoneinfo/`, `/usr/share/lib/zoneinfo/`, `/usr/lib/locale/TZ/`, `/etc/zoneinfo`. Go also reads an uncompressed zip file (the one of its own tree, `$GOROOT/lib/time/zoneinfo.zip`, or one that `ZONEINFO` names), and the package `time/tzdata`, which puts the database into the program. Except for stored zip files on iOS, these are omitted (`loadTzinfoFromZip`, `get4`, `get2`, `registerLoadFromEmbeddedTZData`, `gorootZoneSource`).
- *On Android* (step 35.2, `zoneinfo_android.vare`) the sources are the one that `ZONEINFO` names and the two files `tzdata` of the system, each of which holds the whole database, as Go's `zoneinfo_android.go` has them; a program finds that file by the end of its name, as in Go. `Local` is UTC there, as in Go: the zone of the device is a property of the system (`persist.sys.timezone`), which Go does not read either. A name that only starts with the one asked for is not taken for it (Go compares the first bytes alone, and finds `America/Argentina/Buenos_Aires` for `America/Argentina/Bue`).
- *`Local` is loaded once*, at its first use, from `$TZ` or `/etc/localtime`, into memory of the heap of the program, as in Go.
- *The environment is read with `getenv`* of this package, over the runtime: `os.LookupEnv` cannot be called from here.

**The clocks are the layer's.** `runtimeNow` and `runtimeNano` call `runtime.Now` and `runtime.Nanotime`; Go has them behind linknames, with a fake clock for its package `testing/synctest` (`runtimeIsBubbled`, which `Since` and `Until` ask in Go, is gone). The three functions that other packages of Go reach through linknames (`legacyTimeTimeAbs`, `legacyAbsClock`, `legacyAbsDate`) are not here.

**The timers are a thread of this package and channels of `sync`.**

| Go | Here |
|---|---|
| `type Timer struct { C <-chan Time; … }` | `type Timer struct { C *sync.Chan[Time]; … }` |
| `func NewTimer(d Duration) *Timer` | `func NewTimer(d Duration, a mem.Allocator = context.allocator) *Timer` |
| `func After(d Duration) <-chan Time` | `func After(d Duration, a mem.Allocator = context.allocator) *sync.Chan[Time]` |
| `func AfterFunc(d Duration, f func()) *Timer` | `func AfterFunc(d Duration, f func(), a mem.Allocator = context.allocator) *Timer` |
| `type Ticker struct { C <-chan Time; … }` | `type Ticker struct { C *sync.Chan[Time]; … }` |
| `func NewTicker(d Duration) *Ticker` | `func NewTicker(d Duration, a mem.Allocator = context.allocator) *Ticker` |
| `func Tick(d Duration) <-chan Time` | `func Tick(d Duration) *sync.Chan[Time]` |
| | `func (t *Timer) Free()`, `func (t *Ticker) Free()`: not in Go |
| `<-t.C` | `v, _ := t.C.Recv()` |
| `select { case <-t.C: … case x := <-c: … }` | `sync.Select(t.C.RecvCase(&v), c.RecvCase(&x))` |

- *One thread serves all timers.* It is started when the first timer is made, keeps the timers in a heap by the monotonic time at which each is due, and sleeps in `runtime.WaitFor` until the first one is due or the heap changes. It never ends. In Go the timers are part of the scheduler.
- *The channel of a timer has room for one time.* `Stop` and `Reset` take a time back that was sent and that nobody has received, under the lock that the timer thread sends under, so no stale value is received after them: what Go has since 1.23 with a channel without a buffer. `Stop` and `Reset` return true then, as Go's do for a timer whose time nobody has received.
- *`AfterFunc` runs its function on a new thread*, on a clone of the function (its own copies of the variables that the function uses, as they are when `AfterFunc` is called; SPEC §5), with the route of the function that called `AfterFunc` and the heap of the program as its allocator. Go runs it in a goroutine, which shares the variables.
- *A `Timer` and a `Ticker` are freed with `Free`*, which stops them first, and for a timer of `AfterFunc` waits for a function that is running. The channel of `After` is freed by the program after it has received the time, not before: the timer thread sends to it. A program that may stop waiting before the time uses `NewTimer`.
- *`Tick` makes a `Ticker` in the heap of the program* that ticks until the program ends.
- *`Sleep` puts the thread to sleep*; a thread is what a goroutine is here.

## Left out

| What | Why |
|---|---|
| `ParseError`, `ParseError.Error` | the four tags of `Parse` and of `ParseInLocation`; the fields are the metadata `layout`, `value`, `layoutElem`, `valueElem` (and `field`) |
| `Time.GobEncode`, `Time.GobDecode` | for the package `encoding/gob`, which no step of the plan has; they are `MarshalBinary` and `UnmarshalBinary` |

Go's files for other systems (`sys_plan9.go`, `zoneinfo_plan9.go`, `zoneinfo_js.go`, `zoneinfo_ios.go`, `zoneinfo_goroot.go`, `tzdata/`) are not ported.

## Windows

`zoneinfo_windows.vare` and `zoneinfo_abbrs_windows.vare` are Go's files: the local time zone is what Windows says of this year's rules, for every year, with the abbreviation of Go's table, and `sys_windows.vare` has the numbers of the errors. What differs: Go finds the English name of a zone in the registry, by comparing the names in the language of the system; here `GetDynamicTimeZoneInformation` gives the name of the key, which is that English name.

A zone by its name (`LoadLocation`) comes from the directory of `ZONEINFO` alone, for Windows has no database of zones; Go has the one of its own installation besides. Without the variable every name but `UTC` and `Local` is `UnknownZone`.

The tests that ask for zones by name write the four zones that Go's `testdata` has into a directory first. `TestZonesOfWindows` compares the local time made from the data of Windows with the database.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `*ParseError` with an empty `Message`: "parsing time V as L: cannot parse VE as LE" | the tag `BadValue`, "cannot parse the value as the layout" | `layout`, `value`, `layoutElem`, `valueElem` |
| `*ParseError` with ": extra text: X" | the tag `ExtraText`, "extra text" | the same; `valueElem` is the text |
| `*ParseError` with ": F out of range" (month, day, hour, minute, second, fractional second, time zone offset, day-of-year) | the tag `OutOfRange`, "out of range" | the same, and `field`: what is out of range |
| `*ParseError` with ": day-of-year does not match month" or "day" | the tag `Mismatch`, "day-of-year does not match" | the same, and `field`: "month" or "day" |
| `parseDurationError` "invalid duration" | the tag `InvalidDuration` of `ParseDuration` | `value` |
| `parseDurationError` "missing unit in duration" | the tag `MissingUnit` | `value` |
| `parseDurationError` "unknown unit U in duration" | the tag `UnknownUnit` | `value`, `unit` |
| `errLocation`, "time: invalid location name" | the tag `InvalidName` of `LoadLocation` | `name` |
| "unknown time zone N" | the tag `UnknownZone` of `LoadLocation` | `name` |
| `errBadData`, "malformed time zone information" | the tag `BadData` of `LoadLocation` and of `LoadLocationFromTZData` | `name` |
| `fileSizeError`, "time: file F is too large" | the tag `TooLarge` of `LoadLocation` | `name` |
| another error of the system while a file of the database is read (`syscall.Errno`) | the tag `Failed` of `LoadLocation`, "system error" | `name`, `errno` |
| "Time.MarshalBinary: unexpected zone offset" | the tag `UnexpectedZoneOffset` of `AppendBinary` and of `MarshalBinary` | `offset`, in minutes |
| "Time.UnmarshalBinary: no data", "unsupported version", "invalid length" | the tags `NoData`, `UnsupportedVersion`, `InvalidLength` of `UnmarshalBinary` | `version`; `length` and `want` |
| "Time.MarshalJSON: year outside of range [0,9999]" (also of `MarshalText`, `AppendText`) | the tag `YearOutOfRange` of each of the three | none |
| "…: timezone hour outside of range [0,23]" | the tag `ZoneHourOutOfRange` of each of the three | none |
| "Time.UnmarshalJSON: input is not a JSON string" | the tag `NotJSONString` of `UnmarshalJSON` | none |
| the `*ParseError` of `UnmarshalJSON` and `UnmarshalText` | the tags `BadValue`, `ExtraText` and `OutOfRange`, as tags of the two methods (`Mismatch` cannot happen: the layout has no day of the year) | as for `Parse`, with the layout `RFC3339` |

35 tags in all. The message of an error is the constant text of its tag; what Go puts into the text of the message is the metadata.

## Memory

- `Time.String(a)`, `Time.GoString(a)`, `Time.Format(layout, a)` and `Duration.String(a)` allocate: the string is one block of `a`, which the caller frees with `strings.Free(s, a)`. `Format` with a layout that gives no text returns "" and no memory.
- `Time.AppendFormat`, `Time.AppendBinary`, `Time.AppendText` and `Duration.AppendString` grow the dynamic array that they are given, in the memory of its allocator.
- `Time.MarshalBinary(a)`, `Time.MarshalJSON(a)` and `Time.MarshalText(a)` allocate: the bytes are one block of `a`, which the caller frees with `free(b, a)`; nothing stays allocated when they fail.
- `LoadLocationFromTZData(name, data, a)` allocates two blocks of `a`, which `l.Free()` gives back; nothing stays allocated when it fails, and nothing of `data` is kept.
- `LoadLocation`, `FixedZone`, `Local` and `Tick` take memory of the heap of the program (`mem.Heap()`), which is never given back: a Location for every name, or name and offset, that the program asks for, and a Ticker for every call of `Tick`. While `LoadLocation` reads a file, the bytes of the file are memory of `context.allocator`, freed before it returns.
- `NewTimer(d, a)`, `AfterFunc(d, f, a)` and `NewTicker(d, a)` allocate from `a`: the Timer or Ticker, its channel, and for `AfterFunc` the clone of the function and its route. `Free` gives all of it back. `a` is used by the thread of the caller only (the timer thread sends on the channel and allocates nothing).
- `After(d, a)` allocates the channel in `a`, which the caller frees with `c.Free()` after the receive; what the timer itself needs is memory of the heap of the program, which the timer thread frees when the timer has fired.
- `Month.String` does not allocate: the name is a constant.
- `Weekday.String` does not allocate: the name is a constant.
- `Location.String` does not allocate: the name is memory of the Location.
- `Time.Zone` does not allocate: the name is memory of the Location of the time.
- `Parse`, `ParseInLocation` and `ParseDuration` allocate only the error when they fail. A time that `Parse` gives a zone of its own (an abbreviation or an offset in the value that is not the local zone's) is in a Location of `FixedZone`: memory of the heap, once for that name and offset.
- An error is a block of `context.allocator`, with its metadata (the strings are copied into it), freed with its variable.

## Outcomes

The package grows no outcome (SPEC §17.5): it reads clocks and waits. `Sleep`, the timers, the tickers and `After` have no leaves, and neither has the thread of the timers or a thread that runs a function of `AfterFunc`, which the package starts itself. What such a function grows stands on the tree of the function that called `AfterFunc`, under its route: free the timer before the tree (`Timer.Free` waits for a function that runs).

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Sleep` | `runtime.Sleep` | it reads the program's own state: a clock, and waits |
| `NewTimer`, `After`, `AfterFunc`, `Timer.Reset` | `runtime.Nanotime`, `runtime.StartThread` in an unexported function | it reads the program's own state: a clock. The one thread of the timers is the package's |
| `NewTicker`, `Ticker.Reset`, `Tick` | `runtime.Nanotime` in an unexported function | the same |
| `LoadLocation`, `LoadLocationFromTZData`, and the first use of `Local` | `runtime.FileOpen`, `runtime.FileRead`, `runtime.FileClose`, in the unexported `readFile` | it reads the zone database of the system, which is what the system knows of time, as a clock is, and no file of the program's own (SPEC §17.5, "Which do not"); `readFile` does what `os.ReadFile` does without importing `os`, which imports this package. A program that wants its zone files on the tree reads them with `os.ReadFile` and gives the bytes to `LoadLocationFromTZData` (question 279) |

## SIMD

Nothing in this package is a loop over many bytes or numbers: a layout and a value are a few dozen bytes that are read with a decision at each, the calendar is arithmetic on one number, and a file of a time zone is read field by field. `byteString` looks for the zero byte at the end of a name with `bytealg.IndexByte`, which is in the list of `internal/bytealg`. Go has no assembly for the package.

## Tests

153 tests. Go's tests are in a package of their own, `time_test`, and reach into the package through `export_test.go`; here they are in the package and call its unexported functions. The two that start a thread, `TestOverflowSleep` and `TestLocationRace`, are in the outer test package, as in Go (`thread_test.vare`, `package time_test`; the names that they need of the package are in `export_test.vare`): the package `thread` imports `cancel` (step 41.11) and `cancel` imports `time`, so a test file of the package `time` that imports `thread` is an import cycle. As in Go (`internal_test.go`), the tests run with America/Los_Angeles as the local time zone; it is loaded from the database of the system, which the tests need (`/usr/share/zoneinfo`), where Go loads it from the zip file of its own tree. The tests of permissions need a user that is not root.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `time_test.go` | 55 | 55 | the 37 benchmarks |
| `abs_test.go` | 6 internal tests, run by `TestInternal` of `time_test.go` | 6 | |
| `format_test.go` | 30, and 2 fuzz tests | 29 | `TestLoadLocationZipFile` (the zip file). The seeds and the bodies of the two fuzz tests are the tests `TestFormatRFC3339Seeds` and `TestParseRFC3339Seeds`, with 10,000 generated inputs each |
| `zoneinfo_test.go` | 14 | 14 | |
| `zoneinfo_unix_test.go` | 1 | 1 | |
| `zoneinfo_windows_test.go` | 3 | 2 | `TestToEnglishName` (the registry is not asked, above) |
| `zoneinfo_android_test.go` | 1 | 1 | for Android; and `TestAndroidTzdataNames`, which is not in Go |
| `mono_test.go` | 5 | 5 | |
| `sleep_test.go` | 24 | 21 | `TestZeroTimerResetPanics` and `TestZeroTimerStopPanics` recover a panic: they are the programs `testdata/run/11.17-zero-timer-reset` and `11.17-zero-timer-stop`. `TestIssue5745` calls `Stop` on a nil `*Timer`: a nil pointer is not defined here (SPEC §7.1). The 10 benchmarks |
| `tick_test.go` | 12 | 8 | `TestNewTickerLtZeroDuration` and `TestTickerResetLtZeroDuration` recover a panic: the programs `11.17-ticker-zero` and `11.17-ticker-reset-zero`. `TestLongAdjustTimers` (the timer heaps of Go's scheduler) and `TestTimerGC` (the collector). The 3 benchmarks |
| `export_test.go`, `internal_test.go` | | | what is left of them is `export_test.vare`: the functions that change the state of the package for a test |
| `example_test.go` | 46 examples | | example tests are not ported; the program `testdata/run/11.17-time` uses the same functions |
| `tzdata_test.go`, `linkname_test.go` | | | the embedded database, linknames |

Added, 20 tests (two of them in `varemara_outcomes_test.vare`: that a sleep, a timer and a ticker grow nothing, and that a function of `AfterFunc` grows on the tree of the function that called it):

- `memory_test.vare`: `TestMemory` (every function that returns new memory, each result freed the way its comment says; a Location of `LoadLocationFromTZData` and its `Free`; the timers) and `TestNoMemory` (what must not allocate, counted with `mem.NewFailing(-1)`: the names of months, days and zones, the calendar, `Parse`, `ParseInLocation`, `ParseDuration`, a second `LoadLocation` and `FixedZone`, `UnmarshalBinary`, `UnmarshalText`).
- `zoneinfo_test.vare`: seven tests of `LoadLocation` and `LoadLocationFromTZData` for their tags and for the directory of `ZONEINFO` (`TestZtLoadLocationInvalidName`, `…UnknownZone`, `…BadData`, `…TooLarge`, `…Failed`, `…ZoneinfoDir`, `TestZtLoadLocationFromTZDataBadData`), and `TestParsedZonesAreLimited` (step 22.6).
- `format_test.vare`: `TestParseInLocationErrors` (the four tags of `ParseInLocation`), and the two tests of the fuzz seeds.
- `time_test.vare`: `TestTTUnmarshalTags` (`ExtraText` and `OutOfRange` of `UnmarshalText` and `UnmarshalJSON`, which Go's table does not reach).
- `sleep_test.vare`: `TestStTimerStop`, `TestStTimerReset`, `TestStAfterFuncStop`, `TestStAfterFuncReset`: one case for every result of `Stop` and `Reset` that Go's comments document, for a timer with a channel and for one of `AfterFunc`.

Every one of the 35 tags is asserted by its route, which `varemara test` asks for.

What changed in the ported tests:

- *The text of an error is its tag and its metadata.* Where Go's tests compare `err.Error()` (`TestParseErrors`, `TestParseDurationErrors`, `TestUnmarshalInvalidTimes`, `TestMarshalInvalidTimes`, `TestInvalidTimeGob`, `TestBadLocationErrMsg`, …), the tables have columns for the tag, `layoutElem`, `valueElem` and `field`, beside Go's text, which stays for the reader.
- *`testing/quick` and `math/rand`* are loops over values of a SplitMix64 generator with a fixed seed (`TestUnixUTCAndBack`, `TestTruncateRound`, `TestFormatAndParse`, …). The remainder that `TestTruncateRound` computes with `math/big` in Go is computed exactly with a 128-bit product of `math/bits`.
- *`encoding/gob` and `encoding/json`* are not used: `TestTimeGob`, `TestInvalidTimeGob` and `TestNotGobEncodableTime` go through `MarshalBinary`, `AppendBinary` and `UnmarshalBinary`, and `TestTimeJSON` calls `MarshalJSON` and `UnmarshalJSON` (`TestTime` of `encoding/json` goes through that package).
- *`testing.AllocsPerRun`* is a count with `mem.NewFailing(-1)` (`TestCountMallocs`, `TestUnmarshalTextAllocations`).
- *The environment cannot be set.* `TestEnvTZUsage` hands each value of `TZ` to `initLocalFrom`, the body of `initLocal`; `TestEnvVarUsage` and `TestLoadLocationValidatesNames` set the variable `zoneinfo` of the package; the tests that take the system's sources away in Go (`DisablePlatformSources`, to read Go's zip file) make the system's database the directory of `ZONEINFO` instead.
- *Files* are made with the functions of the runtime, since `os` imports this package. The four files of Go's `testdata` (`TestLoadLocationFromTZDataSlim`) are constants of the test file.
- *Goroutines are threads, channels are `sync.Chan`, `select` is `sync.Select`.* Every timer, ticker and channel that a test makes is freed. A function that runs on a thread works on a clone: the tests share state through pointers and atomic values.
- *The timer tests have wide margins and smaller numbers*: 200 threads where Go has 1,000 goroutines (`TestStopResult`, `TestResetResult`), 20,000 zero timers where Go has a million; no upper bound is tighter than a few seconds. Where Go runs a test in both modes of `GODEBUG=asynctimerchan`, the test is the one of Go 1.23 (no stale value after `Stop` and `Reset`). `TestChan` asks for a capacity of 1 and a length of at most 1 where Go's channel reports 0 and 0.
- *What Go's tests do with its scheduler and collector* (`runtime.GC`, `GOMAXPROCS`, `Gosched`, the fake clock) is gone; `TestAfterFuncStarvation` and `TestSleepZeroDeadlock` are what is left of them without it.
- *`TestZeroMonthString` and `TestWeekdayString`* expect `"%!Month(?)"` and `"%!Weekday(?)"`.

The tests run under the tracking allocator: no leak. They also run under the thread sanitizer, with clang.

Programs: `testdata/run/11.17-time` prints the 88 lines that the same program prints in Go (formats, the calendar, durations, parsing, zones, the forms for other programs, the timers); the four panic programs above end with Go's panic message and the exit code 2.

On iOS, local time starts in UTC as in Go 1.27.3, src/time/zoneinfo_ios.go. Named zones try ZONEINFO, the stored zoneinfo.zip in the initial directory of the app, then the Darwin directory under SPEC §23.4. The archive follows Go’s time/zoneinfo_read.go. A Varemara app has no GOROOT.
