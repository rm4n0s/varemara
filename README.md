# <img src="docs/images/mark.svg" alt="" width="46" height="40" align="middle"> Varemara

[Varemara](https://varemara.dev/) is a programming language for building monolithic applications. Test the routes that lead to errors and outcomes.

Varemara takes its name from [βαρεμάρα](https://varemara.dev/faq/#why-the-name-varemara) (pronounced *vah-reh-MAH-rah*), the Greek word for “boredom.” Here, boredom is a good thing. It means everything is under control and you can predict what happens next, even when something goes wrong.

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

**0.30.0-alpha.20270102090928 is experimental. Full validation is pending.**

[Download Varemara from GitHub Releases](https://github.com/rm4n0s/varemara/releases)

Choose a version, then select the archive for your operating system and CPU under **Assets**. Each archive contains `varemara` and its matching `varecheck`. The release also includes `SHA256SUMS` to verify the download.

Run `varemara --help` for a command list and examples. The short form is `varemara -h`.

Use `varemara --version` or `varemara -version` for the exact compiler version in one line. Use `varemara version` to include the supported backends and targets.

## Building the compiler

To build Varemara from source, install Go 1.27 or later and run these commands.

```sh
git clone https://github.com/rm4n0s/varemara.git
cd varemara
go build -o varemara ./cmd/varemara
```

Run the examples from the repository root. If Varemara is on your `PATH`, replace `./varemara` with `varemara`.

## Compiling a program

### Fast builds for development

For a quick build, Varemara writes machine code directly when the target and program support it. Try the [settings parser](examples/routes-errors) or substitute your own package directory.

```sh
./varemara build -o settings examples/routes-errors
./settings
```

Use `-backend native` to require native compilation. To build and run in one step, use `./varemara run examples/routes-errors`.

### Optimized builds for release

Use `-release` to generate C and let GCC or Clang optimize the executable. This takes longer to compile and can make the program run faster.

```sh
./varemara build -release -o settings-opt examples/routes-errors
./settings-opt
```

Choose the compiler with `-cc gcc` or `-cc clang`. For link-time optimization, add `-lto` alongside `-release` on a supported toolchain.

## Checking route coverage

`varemara routes` runs your tests and reports which error and outcome routes they checked. Run it on a package or use `./...` from your project root to include subpackages.

```sh
./varemara routes examples/routes-errors
./varemara routes -missing examples/routes-errors
./varemara routes -html routes.html examples/routes-errors
```

Use `-missing` to focus on gaps. Open `routes.html` in a browser to explore the full report.

- **`checked`** means a passing test triggered the route and verified every step.
- **`ran`** means a test triggered the route without checking the full path.
- **`not run`** means no test triggered the route.

The parser tests pass with **3 of 4 routes checked**. Routes from `main` are counted separately. [`TestBadNumberInALine`](examples/routes-errors/main_test.vare) accepts any error. Make it check the exact route instead.

```diff
- if err == nil {
-     t.Fatal("no error")
+ if !err.HasRoute(Parse->parseLine->parseValue.BadNumber) {
+     t.Errorf("unexpected path: %s", err.Route())
  }
```

Rerun `./varemara routes examples/routes-errors` to see **4 of 4 routes checked**. See the [outcome example](examples/routes-events) and [route coverage guide](docs/ROUTES.md) for more.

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
