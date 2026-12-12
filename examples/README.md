# Examples

The tour of the specification ([SPEC](../docs/SPEC.md), section 3) as programs to run, and one program that uses the library. Each one starts with a comment that says what it shows and how to run it. The commands are for the root of the repository; `go run ./cmd/varemara` does what `varemara` does.

| Example | What it shows | SPEC |
|---|---|---|
| [`challenge`](challenge) | The Error Handling Challenge | 3.1 |
| [`service`](service) | A service over a repository | 3.2 |
| [`memory`](memory) | Memory | 3.3 |
| [`outcomes`](outcomes) | Outcomes | 3.4 |
| [`threads`](threads) | Threads and later frames | 3.5 |
| [`kernel`](kernel) | A kernel, which an emulator starts | 3.6 |
| [`interfaces`](interfaces) | Interfaces | 3.7 |
| [`closures`](closures) | Closures | 3.8 |
| [`generics`](generics) | Generics | 3.9 |
| [`http`](http) | A server with three routes and a client that calls it over TLS | |

`go test` starts the kernel too when QEMU is installed. The tests of the compiler build and run every example (`internal/e2e`) and compare what it prints with its `want.txt`.
