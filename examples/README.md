# Examples

The tour of the specification ([SPEC](../docs/SPEC.md), section 3) as programs to run, two programs whose tests are measured by `varemara routes`, one program that uses the library, three programs with vectors, a controller with the safety profile, and a library shared by two mobile apps. Each one starts with a comment that says what it shows and how to run it. The commands are for the root of the repository; `go run ./cmd/varemara` does what `varemara` does.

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
| [`routes-errors`](routes-errors) | The checked routes of errors: a route that a test executes and does not assert, and the line that asserts it | 28 |
| [`routes-events`](routes-events) | The checked routes of outcomes: a tree that a test makes, workers that are joined, a cleanup that is checked | 28 |
| [`async-echo`](async-echo) | A single thread runs 64 TCP echo clients and their server | 17.6 |
| [`dynlib`](dynlib) | Typed calls through a loaded desktop library | 17.8 |
| [`http`](http) | A server with three routes and a client that calls it over TLS | |
| [`web`](web) | A web page that calls a library, built for WebAssembly | 23.1, 23.3 |
| [`web-event`](web-event) | A button that removes its listener on the first click | 17.10 |
| [`counter`](counter) | A headless counter shared by desktop and browser hosts | 17.9, 17.10 |
| [`simd-sum`](simd-sum) | The sum of many numbers with vectors | 5.4 |
| [`simd-find`](simd-find) | A byte in a file with vectors | 5.4 |
| [`simd-gray`](simd-gray) | A picture to grey with vectors | 5.4 |
| [`applib`](applib) | A library with a header of C: a text and a number, the route of an error, and a call back into C | 23.3 |
| [`ios`](ios) | An iPhone app in SwiftUI calls `applib` through a static XCFramework | 23.3 |
| [`android`](android) | An app for Android in Kotlin that loads `applib` | 23.3 |
| [`safety`](safety) | A controller without an operating system that asks for the safety profile, which an emulator starts | 22.8 |

`go test` starts the kernel and the controller too when QEMU is installed. The tests of the compiler build and run every example (`internal/e2e`) and compare what it prints with its `want.txt`.
