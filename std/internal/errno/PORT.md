# `internal/errno`

The texts of the error numbers of the system, for `os` and `net`. In Go they are a part of `syscall`, which is not ported (SPEC §17), so this is no port of a package: it lacks nothing of one.

- **Linux** (`errno_linux.vare`): the table of Go's `src/syscall/zerrors_linux_amd64.go`. `Text` returns a constant.
- **macOS** (`errno_darwin.vare`) uses the table from Go's `src/syscall/zerrors_darwin_arm64.go`. The two Mac processors share these numbers.
- **WebAssembly** (`errno_wasm32.vare`) uses Go's WASI numbers and the Linux text for the corresponding names.
- **Windows** (`errno_windows.vare`): the text of a number of Windows is what `FormatMessageW` says, in English when the system has it and in the language of the user otherwise, without the end of the line, as in Go's `Errno.Error`. The numbers above 2^29, which Go invented for what only Unix knows, have the table of `src/syscall/zerrors_windows.go`. A text is asked for once and kept until the program ends, so `Text` returns a view that nobody frees; Go makes a new string each time.

A number without a text is "errno" (Go writes the number behind it, which is the metadata `errno` here).

## Memory

On Windows a text and its place in the list are two blocks of the heap of the program, one time for each error number that was met.

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Text` | `runtime.UTF16To` | it reads the program's own state: a text is written in another form |

## SIMD

Nothing: the texts are short.

## Tests

`errno_test.vare` checks known and unknown numbers. The target files supply the expected text for 41, a gap on Linux, EPROTOTYPE on macOS and ENFILE in WASI. `errno_windows_test.vare` checks the messages provided by Windows.
