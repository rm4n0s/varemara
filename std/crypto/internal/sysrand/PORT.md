# `crypto/internal/sysrand`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/sysrand` (`rand.go`, `rand_getrandom.go` and the test `rand_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Random bytes of the operating system, over `runtime.Getrandom` (SPEC §16.6): the system call `getrandom` in a native program, the function of that name of the C library in one that is built through C. A Linux before 3.17 has no such call, and `/dev/urandom` is read there.

A program without an operating system supplies the bytes itself, with a function `vr_os_random` (SPEC §13.1).

## Changed

- A failure is a panic with the error number, where Go ends the program with `fatal`.
- `/dev/urandom` is opened and closed for each call. Go opens it once and keeps it, which needs a lock and a file for the life of the program, for systems that hardly exist any more.

## Left out

- The warning after 60 seconds of waiting. Go starts a timer at the first use; here that would start a thread in every program that asks for a random byte. `getrandom` waits only until the system has gathered enough, soon after the start of the machine.
- The files for other systems.

## Errors and their tags

None.

## Memory

None, but for the text of the panic.

## SIMD

None: the bytes come from the system.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `rand_test.go` | 6 | 2 | `TestRead` and `TestReadByteValues` are in `crypto/rand`, which goes through this package; `TestNoUrandomFallback` and `TestReadError` start the test again as a program |
| `rand_linux_test.go` | 1 | | it forbids `getrandom` with seccomp. `TestUrandom` calls the function for `/dev/urandom` instead |

`TestFreestandingRandom` of `internal/build` runs a program that supplies its bytes.
