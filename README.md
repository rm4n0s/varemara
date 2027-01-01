# <img src="docs/images/mark.svg" alt="" width="46" height="40" align="middle"> Varemara

[Varemara](https://varemara.dev/) is a programming language for building monolithic applications. Test the routes that lead to errors and outcomes.

Varemara takes its name from [βαρεμάρα](https://varemara.dev/faq/#why-the-name-varemara) (pronounced *vah-reh-MAH-rah*), the Greek word for “boredom.” The idea is that even failures should be predictable. If a card is declined at the box office, the seat goes back on sale and no ticket is issued.

[Get started](https://varemara.dev/docs/getting-started/) · [Download](#download-varemara) · [Playground](https://varemara.dev/playground/)

## A first program

The account starts with 50. Withdrawing 20 leaves 30, so the next withdrawal of 45 falls short by 15. The caller matches `pay->Account.Withdraw.NotEnough` to handle that specific failure.

```vare
package main

import "fmt"

type Account struct {
	balance int
}

func (a *Account) Withdraw(amount int) cant NotEnough {
	if amount > a.balance {
		fail NotEnough("not enough money", missing: amount-a.balance)
	}
	a.balance -= amount
}

func pay(a *Account, prices ...int) cant {
	for _, price := range prices {
		try a.Withdraw(price)
	}
}

func main() {
	a := Account{balance: 50}
	err := pay(&a, 20, 45)
	switch err {
	case nil:
		fmt.Println("paid")
	case pay->Account.Withdraw.NotEnough:
		missing, _ := err.Int("missing")
		fmt.Println(err, missing)
		fmt.Println(err.Route())
	}
}
```
```output
not enough money 15
pay->Account.Withdraw.NotEnough
```

## Language basics

- **Routes.** A function declares the errors it can return with `cant`. Tests can match the entire route to an error or outcome. The compiler rejects routes the program can never take.
- **Familiar syntax.** Varemara follows Go’s syntax and package structure. Its standard library is ported from Go.
- **Explicit memory management.** There is no garbage collector. `new` and `make` use `context.allocator` by default, and `free` returns the memory. `varemara test` reports leaks and the routes that allocated them.

## Download Varemara

[Download Varemara from GitHub Releases](https://github.com/rm4n0s/varemara/releases)

Choose a version, then select the archive for your operating system and CPU under **Assets**. Each archive contains `varemara` and its matching `varecheck`. The release also includes `SHA256SUMS` to verify the download.

## Building the compiler

It needs Go 1.27 or later, and gcc or clang for `-release` builds and for programs that use C. On Linux x86-64 and macOS on Apple silicon the compiler can build ordinary programs on its own. Intel Macs need Apple's clang.

```
git clone git@github.com:rm4n0s/varemara.git
cd varemara
go build -o varemara ./cmd/varemara
./varemara run examples/challenge
```

| Command | |
|---|---|
| `varemara run dir` | builds the program in `dir` and runs it |
| `varemara build -o file dir` | builds it; `-release` for a fast one, `-sanitize` to look for mistakes with memory |
| `varemara transpile -o out dir` | exports an [editable CMake project](docs/GUIDE.md#editing-an-exported-c-project) with one C file per selected `.vare` source |
| `varemara test dir` | runs the tests of a package; `dir/...` for all below it |
| `varemara cant dir Func` | draws everything that a function can't do |
| `varemara cant -lock dir Func`, `-check dir` | writes the tree of a function into `cant.lock`; compares the file with the program (`varemara test` does too) |
| `varemara grows dir Func` | draws everything that can happen below a function |
| `varemara destiny [flags] FILE...` | reads a recording of outcomes: what grew, how often, and why; `-h` lists the flags |

## The state of the project

**0.25.0-alpha.7 is experimental. Full validation is pending.** The [headless counter](examples/counter) uses one model for native and browser events. It embeds an icon, lays out mixed-direction text and copies the finished pixels before resetting its frame arena. See the [host and library support table](std/README.md#application-hosts).

The [HTTP example](examples/http) runs the same routes on the default server and on a fixed set of threads with `Server.Async`. Use `io/async` directly for [TCP](examples/async-echo). Every C build now uses one C file per selected `.vare` file. Use `varemara build -backend c -keep kept -manifest build.json .` to inspect the compiler inputs and their hashes. Milestone tags ending in `-alpha.N` have passed quick checks and focused regressions. Only a plain version tag identifies a fully validated release. Run `varemara version` to identify your build and see the [release notes](docs/RELEASES.md) for its scope.

On an Apple silicon Mac with Xcode, try the [SwiftUI example](examples/ios/README.md) in the iPhone simulator. The [target table](docs/GUIDE.md#other-systems) shows what ran on the Mac and which targets still need testing.

The whole language is there, with vectors (SIMD) in both backends, and the library uses them where that is measured faster. On Linux x86-64 and Apple silicon Macs the compiler writes machine code itself. With `-release` it builds through C with the optimizer of gcc or clang. A program may use C and assembly, C may call it, and it may be a kernel without an operating system below it. Two tiers of the library are ported from Go: `fmt`, `strings`, `bytes`, `strconv`, `io`, `bufio`, `os`, `path`, `time`, `sort`, `slices`, `maps`, `math`, `math/rand`, `unicode`, `sync`, `log`, `flag`, the containers, the hashes and the encodings; `encoding/json`, `encoding/csv`, `regexp`, `compress`, `archive`, `io/fs`, `os/exec`, `text/tabwriter` and `math/big`. Of the third tier there is the network: `cancel`, `net` with TCP, UDP, Unix sockets and a DNS client, `net/netip`, `net/url`, `mime` and `net/textproto`; there is cryptography: the hashes, MACs, ciphers, random numbers, key exchange, signatures and certificates of the packages under `crypto`, with `encoding/pem`; and there are TLS 1.3 and 1.2 (`crypto/tls`) and HTTP/1.1 and HTTP/2 (`net/http`, `net/http/httptest`, `net/http/cookiejar`). Four tools are programs in Varemara and come with the compiler: `varemara fmt`, `varemara vet`, `varemara doc` and `varemara test -fuzz` (`docs/GUIDE.md`, "Tools").

There are logs with structure (`log/slog`) and databases (`database/sql`) too, and reflection (`reflect`: types, values that are read, set and made, and calls by name, over the descriptions that the compiler writes only for a program that imports it) with `testing/quick`, templates (`text/template`, `html/template`), `encoding/xml`, images (`image` with `png`, `gif` and `jpeg`), signals (`os/signal`), `os.Root`, and a pool of threads (`thread.Pool`). [SIMD.md](docs/SIMD.md) has what the functions of the library gain with vectors.

## Reading on

- [The guide](docs/GUIDE.md): the language for somebody who knows Go
- [The examples](examples/README.md)
- [The kernel](examples/kernel/README.md) that starts in an emulator, and the [times](docs/BENCHMARKS.md) of builds and programs
- [A controller](examples/safety/README.md) that asks for the rules of the safety profile, with its tests
- [The guide for AI coding assistants](docs/AI_GUIDE.md): the rules that are broken most easily
- [The library](std/README.md): what is ported, and what is different from Go
- [The specification](docs/SPEC.md), and the [releases](docs/RELEASES.md)

## Acknowledgements

The ideas of the routes come from [`rm4n0s/errors`](https://github.com/rm4n0s/errors) and [`rm4n0s/destiny`](https://github.com/rm4n0s/destiny).

[Odin](https://odin-lang.org/docs/overview/#allocators) inspired Varemara’s approach to manual memory management, including the use of an implicit `context` to pass the default allocator to functions.

Peter Mbanugo’s [Tina](https://github.com/pmbanugo/tina) inspired Varemara’s asynchronous I/O loops. Each loop owns its connections and receives completion events from the operating system. In [his article on concurrency](https://pmbanugo.me/blog/why-async-await-complect-concurrency), Mbanugo explains why he favors explicit ownership and message passing.

[Go](https://go.dev) inspired Varemara’s syntax and package structure. Varemara’s standard library is ported from Go, Copyright 2009 The Go Authors. [NOTICE](NOTICE) names everything that is copied or ported, with its licence.
