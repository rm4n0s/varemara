# Varemara

Varemara is a programming language that is as simple as Go, manages memory by hand the way Odin does, and knows by which way every error came.

**Simple as Go.** The syntax, the packages and the standard library are Go's. Somebody who knows Go reads a Varemara program on the first day. What a program does is written in it: there is no operator, conversion, closure or `defer` that takes memory behind your back.

**Memory without a collector.** Every function receives a context with an allocator in it. `new` and `make` take memory from there, `free` gives it back, and a program changes where a whole part of it takes its memory by assigning `context.allocator`. `varemara test` finds what is not given back, with the route that allocated it.

**Errors and outcomes with a route.** A function lists what it can't do, `cant AccountIsEmpty, InvestmentLost`, and an error carries the way that it came: `f4->f2->f1.AccountIsEmpty`. Tests ask for the whole route, the compiler refuses a route that the program can never take, and the test command names every error that has no such test. The same routes record what happened in a game or a simulation, so that one can ask why.

## A first program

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

## Building the compiler

It needs Go 1.27 or later, and gcc or clang for `-release` builds and for programs that use C. On a machine other than Linux on x86-64 every build needs one of them.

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
| `varemara test dir` | runs the tests of a package; `dir/...` for all below it |
| `varemara cant dir Func` | draws everything that a function can't do |
| `varemara grows dir Func` | draws everything that can happen below a function |

## The state of the project

This is version 0.1. The whole language is there, but for what the next versions bring. Programs are built through C, with gcc or clang, for Linux. The first tier of the library is ported from Go: `fmt`, `strings`, `bytes`, `strconv`, `io`, `bufio`, `os`, `path`, `time`, `sort`, `slices`, `maps`, `math`, `math/rand`, `unicode`, `sync`, `log`, `flag`, the containers, the hashes, `encoding/json` at its core, and the other encodings.

Version 0.2 brings a backend that writes machine code itself, for builds in a fraction of the time, and programs without an operating system. After it come the rest of the library, networking, cryptography, HTTP, and vectors (SIMD).

## Reading on

- [The guide](docs/GUIDE.md): the language for somebody who knows Go
- [The examples](examples/README.md)
- [The guide for AI coding assistants](docs/AI_GUIDE.md): the rules that are broken most easily
- [The library](std/README.md): what is ported, and what is different from Go
- [The specification](docs/SPEC.md), and the [releases](docs/RELEASES.md)

The ideas of the routes come from [`rm4n0s/errors`](https://github.com/rm4n0s/errors) and [`rm4n0s/destiny`](https://github.com/rm4n0s/destiny). The library is ported from [Go](https://go.dev), Copyright 2009 The Go Authors; [NOTICE](NOTICE) names everything that is copied or ported, with its licence.
