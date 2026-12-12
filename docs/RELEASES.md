# Releases

Every finished milestone of [IMPLEMENTATION.md](IMPLEMENTATION.md) is a tag. This file has the releases that a user of the language reads about.

## 0.2.0 (2026-12-12)

A backend of its own, and programs without an operating system. No program of 0.1 has to change.

**What is new**

- **The native backend.** On Linux on x86-64 `build`, `run` and `test` write machine code and the executable themselves, without a C compiler, an assembler or a linker. A program of 10,000 functions is built in a second, where `gcc -O0` takes 18 and `gcc -O2` 57 ([BENCHMARKS.md](BENCHMARKS.md)). `-release` and the sanitizers go through C as before; `-backend c` does it by hand.
- **A cache.** A program that did not change is not built again, and is there in a few milliseconds.
- **Assembly files** in a package, `name_amd64.s`, in a syntax of Varemara's own that the compiler assembles.
- **Functions that C calls**: `//vare:export`, `unsafe.FuncAddr`.
- **Programs without an operating system**: `-target freestanding/amd64`, with `unsafe.Load` and `unsafe.Store` for the registers of devices. [`examples/kernel`](../examples/kernel) starts in an emulator, has threads, and prints the route of an error before it has any memory.
- `-timings`, `-v` for `build` and `run`, `varemara dev cache clean`.

**What it needs:** Linux on x86-64, and Go 1.27 to build the compiler. gcc or clang only for `-release`, the sanitizers, and programs that use C.

**What to know**

- `-cc` without `-backend` chooses the C backend, and `-keep` keeps what the backend wrote: for the C, add `-backend c`.
- A program that the native backend wrote is about as fast as C without an optimizer. Build with `-release` what must be fast.
- The stack of a thread has 8 MB with both backends.

**What it has not:** another system than Linux, the second tier of the library (0.3), networking, cryptography and HTTP (0.4), vectors (0.6).

## 0.1.0 (2026-12-12)

The first release: the whole language over a backend that writes C, with the first tier of the library.

**What it has**

- The language of [SPEC.md](SPEC.md), sections 4 to 12 and 15: Go's syntax and types, dynamic arrays and maps that know their allocator, closures without memory, generic functions and types, the context with its allocators, errors with `cant`, `fail` and `try`, routes that the compiler checks, outcomes with `grows` and `grow`, places with `here` and `resume`.
- The commands `build`, `run`, `test`, `cant`, `grows` and `version`. `varemara test` finds leaks, tags and outcomes without a test, and tests every package below a directory.
- Programs that use C: `.c` files in a package, `//vare:link`, and declarations that are compared with a C header.
- The library, ported from Go 1.27.3: `bufio`, `bytes`, `cmp`, `container/heap`, `container/list`, `container/ring`, `encoding/base32`, `encoding/base64`, `encoding/binary`, `encoding/hex`, `encoding/json` (its core), `flag`, `fmt`, `hash` with `adler32`, `crc32`, `crc64` and `fnv`, `io`, `log`, `maps`, `math`, `math/bits`, `math/rand`, `os`, `path`, `path/filepath`, `slices`, `sort`, `strconv`, `strings`, `sync`, `sync/atomic`, `time`, `unicode`, `unicode/utf8`, `unicode/utf16`; and Varemara's own `c`, `destiny`, `mem`, `testing` and `thread`.
- Eight examples, a guide for somebody who knows Go, and a guide for AI coding assistants.

**What it needs:** Linux on x86-64, Go 1.27 to build the compiler, and gcc or clang to build programs.

**What it has not**

- A backend of its own: every build runs a C compiler, which takes most of its time. This is 0.2.
- Programs without an operating system, functions that C calls (`//vare:export`), and assembly files. This is 0.2 too.
- Another system than Linux.
- Networking, cryptography, HTTP, processes, regular expressions, compression, the rest of `encoding/json`, `log/slog`, vectors, benchmarks.
- A package manager.

**What to know**

- A pointer to memory that was freed is not found by the language. Build with `-sanitize` while you work.
- The language may still change before 1.0. A change is described here.
