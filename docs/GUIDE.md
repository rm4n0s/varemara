# Varemara for somebody who knows Go

This guide has every difference from Go that a program meets, in the order of the [specification](SPEC.md) (sections 4 to 15). What is not here is as in Go. Every piece of code below is compiled by a test of the repository; a line with `// ERROR` is one that the compiler refuses, with a part of what it says.

1. [Source files](#1-source-files)
2. [What is not there](#2-what-is-not-there)
3. [Types](#3-types)
4. [Functions](#4-functions)
5. [Statements](#5-statements)
6. [Routes](#6-routes)
7. [Errors](#7-errors)
8. [Outcomes](#8-outcomes)
9. [Memory](#9-memory)
10. [Threads](#10-threads)
11. [C and assembly](#11-c-and-assembly)
12. [Tests](#12-tests)
13. [The library](#13-the-library)
14. [Programs without an operating system](#14-programs-without-an-operating-system)
15. [The two backends](#15-the-two-backends)
16. [Vectors](#16-vectors)
17. [Tools](#17-tools)
18. [Profiles and debuggers](#18-profiles-and-debuggers)
19. [Dependencies](#19-dependencies)
20. [Editors and the playground](#20-editors-and-the-playground)
21. [Coverage](#21-coverage)
22. [The safety profile](#22-the-safety-profile)
23. [Not yet in 0.16](#23-not-yet-in-016)

## 1. Source files

A source file ends in `.vare`, and a test file in `_test.vare`. A directory is a package. The root of a module has a file `vare.mod` that starts with one line:

```
module example.com/shop
```

An import path is the path of the module with the directory behind it, a package of the library, or a package of another module that `vare.mod` requires ([19](#19-dependencies)): `"example.com/shop/store"`, `"strings"`, `"github.com/rm4n0s/units"`. Upper case exports a name.

**Including a file in a program.** Write `//vare:embed icons/logo.png` immediately above `var logo string` at package scope. The string holds every byte, including zeros. To collect files, import `"embed"` and put one directive per file above `var icons embed.FS`. Use the same names to read them. A call to `icons.ReadFile` returns a copy that the caller frees.

Each line names a regular file relative to the source file. Use literal names with forward slashes. Globs do not expand. Avoid empty components, `.`, `..`, backslashes, absolute paths, symlinks and nested modules. Each name may occur once per declaration. Only selected source files contribute assets. Changes to the data invalidate cached builds and tests. An executable or exported C project needs no copy of the input files.

A file can be for some builds only, as in Go. The end of its name says it: `clock_linux.vare` is for Linux, `sum_arm64.vare` for that processor, and `clock_linux_arm64.vare` for both together. So does a line before the package clause, with the grammar of `//go:build`:

```vare
//vare:build unix && !slow

package main

func main() { println("fast") }
```

The words are the systems (`linux`, `android`, `darwin`, `ios`, `unix` for these four, and `windows`), the processors (`amd64`, `arm64`, `riscv64`), `test` for the program of `varemara test`, `freestanding` and its opposite `hosted`, and any word that `-tags slow,other` names.

There are seven more keywords: `cant`, `fail`, `try`, `grows`, `grow`, `resume` and `context`. The last one is no package here.

## 2. What is not there

| Go | Varemara |
|---|---|
| garbage collector | `free`, arenas, `context.temp` ([9](#9-memory)) |
| `error` as an interface, `errors.New`, `fmt.Errorf`, `%w` | `cant`, `fail`, `try` ([7](#7-errors)) |
| `panic` and `recover` | `panic` ends the program; there is no `recover` |
| `go`, `chan`, `select`, `<-` | the packages `thread` and `sync` ([10](#10-threads)) |
| `context.Context` | the context that every function has ([9](#9-memory)) |
| `append` on a slice | `append` on a `[dynamic]T` ([3](#3-types)) |
| `a + b` on strings, `[]byte(s)`, `string(b)` | functions that say where the memory comes from ([3](#3-types)) |
| embedded structs | embedded fields and their methods are Go's: `m.Add(2)` calls `m.Counter.Add(2)`, and `*Meter` satisfies an interface by it ([3](#structs)) |
| `reflect` | `reflect.TypeOf`, the `Type` that it returns, and `reflect.ValueOf` with the `Value` that reads and sets, `New`, `MakeSlice`, `MakeMap`, `Append`, `DeepEqual` ([13](#13-the-library)); `Call`, `Method` and `MethodByName`; nothing makes a type or a function while the program runs |
| `goto`, iterator functions in `range` | |

## 3. Types

### Strings

A string is a view of bytes that nobody changes. It does not say who owns them. An operation that would need memory is a function with an allocator:

```vare,fragment,wrong
name := "ann"
hello := "hello, " + name // ERROR "strings.Concat"
b := []byte(name) // ERROR "strings.Bytes"
println(hello, len(b))
```

```vare,fragment
name := "ann"
hello := strings.Concat(context.allocator, "hello, ", name)
defer free(hello)
b := strings.Bytes(name)
defer free(b)
println(hello, len(b), hello[7:]) // a part of a string is the same memory
```

A string that a function made is freed with `free(s)`, as a slice is: `strings.Free(s)` is the same call. A constant is not freed, and neither is a part of a string such as `hello[7:]`. Two constants may be joined with `+`.

### Arrays, slices and dynamic arrays

Go's slice does two things: it is a view, and it grows. Here these are two types. `[]T` is a view and never grows. `[dynamic]T` grows, and holds the allocator that it grows through.

```vare
func main() {
	var names [dynamic]string // empty, and needs no make
	defer free(names)
	names = append(names, "ann", "bob")
	names = append(names, "cy")

	view := names[1:]   // a []string over the same memory
	view[0] = "bill"
	println(len(names), names[1], len(view))

	names = names[:1]   // shorter, with the same memory
	println(len(names), cap(names))
}
```
```output
3 bill 2
1 4
```

- `append` stands in a statement of its own, and its result goes back to the array that it was given.
- A dynamic array is no slice: a function that takes a `[]T` is given `names[:]`.
- A view is good until the array grows or is freed.
- A copy of a dynamic array has the same memory and a length of its own. A function that appends takes a pointer to it, or returns it.

```vare,fragment,wrong
s := make([]int, 3)
s = append(s, 4) // ERROR "dynamic"
free(s)
```

### Maps

A map keeps the order in which its keys were added, and `range` reads them in it. The zero value can be assigned to: the map is made when the first key comes. A parameter or a receiver is different: an assignment through its name when the map is nil is a panic, as in Go, since the caller would never see the new map. Make the map at the caller with `make(map[K]V)`, or pass a pointer to the variable. `map[K]V{}` is nil, as `var m map[K]V` is: it does not make a map to give to a function. A method with a pointer receiver on a map type, such as `Set` of an `http.Header` or of `url.Values`, is not covered by the panic: on a nil parameter it makes a map that is lost. A map is freed.

```vare
func main() {
	var ages map[string]int
	defer free(ages)
	ages["cy"] = 30
	ages["ann"] = 41
	ages["bob"]++
	for name, age := range ages {
		println(name, age)
	}
}
```
```output
cy 30
ann 41
bob 1
```

A map does not own its keys and values: strings that were made for it are freed by the program, before the map.

### Structs

A struct has the layout of a C struct, fields in the order written. `//vare:packed` above a struct type leaves out the padding.

A field without a name, written as a type `T` or a pointer `*T` to one (`pkg.T` and `T[A]` too), is an embedded field, as in Go. It has the name of the type, and the fields of the embedded struct are fields of the outer struct. A name is found at the nearest depth: the outer struct's own field first, then those of the structs it embeds, and so on, through embedded pointers too. Two fields of one depth with the same name make a name that nobody can use: `x.n` is a diagnostic, `x.A.n` and `x.B.n` are not. A literal names the embedded field (`Meter{Counter: Counter{n: 1}}`), never a promoted one. The layout is that of a field with a name, and an embedded pointer owns nothing: who frees what does not change. A type that is a pointer, a pointer to an interface or a type parameter cannot be embedded. The methods of the embedded type are methods of the outer type, with Go's rules: `m.Add(4)` is `m.Counter.Add(4)`; the method set of `Meter` has the methods of `Counter` with a value receiver, and the one of `*Meter` has all of them (when the field is `*Counter`, `Meter` has all of them too), so a `Meter` that is no variable cannot call `Add`. A method of the outer type with the same name hides the promoted one, and a name that two embedded types of one depth have is `ambiguous selector`. A method value (`f := m.Add`) and `defer m.Add(1)` work out the receiver where they stand. A struct may embed an interface and has its methods then (a call of one when it holds nothing is a panic), and an interface may embed interfaces: `interface{ Reader; Writer }`. In a route the step is the method of the embedded type, `Counter.Add`, whichever way it was called. `fmt` prints an embedded field by the name of its type (`{Counter:{n:1} Unit:kWh}` with `%+v`), and `encoding/json` writes and reads the fields of an embedded struct as fields of the outer one, with Go's rules for names that two structs have, for a name in a tag, for an embedded pointer (the decoder makes it when a field behind it is read) and for an embedded type that is not a struct. The library has Go's embedded fields where its exported types have them: a `bufio.ReadWriter` has the methods of its `*Reader` and `*Writer`, a `gzip.Reader` and a `gzip.Writer` the fields of their `Header` (`zr.Name`), an `archive/zip.File` those of its `FileHeader`, a `crypto/rsa.PrivateKey` and a `crypto/ecdsa.PrivateKey` those of their `PublicKey` (`priv.N`, `priv.Params()`), and a `net/textproto.Conn` the methods of its `Reader`, `Writer` and `Pipeline`; `zr.Header.Name` and `rw.Reader` are still the same fields.

```vare
type Counter struct{ n int }

func (c *Counter) Add(d int) { c.n += d }

func (c Counter) Value() int { return c.n }

type Meter struct {
	Counter
	Unit string
}

type Valuer interface{ Value() int }

func main() {
	m := Meter{Counter: Counter{n: 1}, Unit: "kWh"}
	m.n += 2
	m.Add(4)
	var v Valuer = &m // Meter has the method Value of Counter
	println(m.n, v.Value(), m.Unit)
}
```
```output
7 7 kWh
```

### C unions

Put `//vare:union` above a struct definition to put all its members at the same address. A literal can name one member and assignment to a member changes the shared bytes. Read a member only when those bytes are valid for its type.

```vare
//vare:union
type Number struct {
	bits uint64
	value float64
}

func main() {
	n := Number{bits: 0x3ff0000000000000}
	println(n.value)
}
```

In a package with `//vare:include`, the build checks the union against the C typedef of the same name. Use `//vare:union CName` for another typedef or `//vare:union union Tag` for a named union tag. Use a pointer to the union in a C function declaration.

### Pointers to literals

`&T{...}` is the address of a variable of this function, and never memory of the heap. It is good until the function returns. So a constructor says where the value lives:

```vare,wrong
type Orc struct{ name string }

func newOrc(name string) *Orc {
	return &Orc{name: name} // ERROR "p := new(Orc)"
}
```

```vare
type Orc struct{ name string }

func newOrc(name string, a mem.Allocator = context.allocator) *Orc {
	o := new(Orc, a)
	o.name = name
	return o
}
```

The elements of a slice literal `[]T{...}` are such a variable too, an array, and so is the receiver of a method value `x.m`. Each place in the source has one of them. A loop writes it again in every pass, so what an earlier pass made sees what the last pass wrote. A loop that collects slices takes each from `make` (or collects dynamic arrays), and one that collects method values clones them:

```vare
type Counter struct{ n int }

func (c Counter) Get() int { return c.n }

func main() {
	counters := [3]Counter{{10}, {20}, {30}}
	var rows, made [3][]int
	var gets, kept [3]func() int
	for i := range 3 {
		rows[i] = []int{i, i * 10}       // one array for the three rows
		made[i] = make([]int, 2)         // an array for each
		made[i][1] = i * 10
		gets[i] = counters[i].Get        // one receiver for the three
		kept[i] = clone(counters[i].Get) // a receiver for each
	}
	println(rows[0][1], rows[1][1], rows[2][1])
	println(made[0][1], made[1][1], made[2][1])
	println(gets[0](), gets[1](), gets[2]())
	println(kept[0](), kept[1](), kept[2]())
	for i := range 3 {
		free(made[i])
		free(kept[i])
	}
}
```
```output
20 20 20
0 10 20
30 30 30
10 20 30
```

### Complex numbers

`complex64` and `complex128` are as in Go: two floats, the real part first, a literal that ends in `i`, the built-in functions `complex`, `real` and `imag`, and `+ - * /`, `==` and `!=` on two numbers of one type. There is no order, and a conversion goes from one complex type to the other only: `real(z)` and `imag(z)` take a part. The bits of every result are Go's, also for infinities, NaN and the two zeros: a `complex64` multiplies in `float64` and rounds the parts, and divides as a `complex128`. A division by zero is no panic. `println` writes a complex number as Go does. A complex number is a key of a map, a value in an interface and an element of a channel like any other value.

```vare
func main() {
	var z complex128 = complex(1, 2)
	w := z * 2i
	println(w, real(w), imag(w))
	var half complex64 = 0.5i
	zero := complex(0, 0)
	println(half*half == -0.25, z/zero, z == z)
	seen := map[complex128]int{w: 1}
	defer free(seen)
	seen[complex(-4, 2)]++
	println(len(seen), seen[w])
}
```
```output
(-4+2i) -4 2
true (+Inf+Infi) true
1 2
```

The library has them as Go's has: `fmt` writes and reads them with every verb of a float (`%v` and `%g` give `(1+2i)`, `%.2f` gives `(1.00+2.00i)`, and `Sscan` reads `(3+4i)`), `strconv` has `ParseComplex` and `FormatComplex`, `math/cmplx` has `Sqrt`, `Exp`, `Abs`, `Pow` and the rest, with Go's bits. `ParseComplex` fails with the tags `Syntax` and `Range`, as `ParseFloat` does; a number that is out of range says its two parts in the metadata `real` and `imag`. `encoding/json` has no form for a complex number, as Go's has none: `Marshal` fails with `Unsupported`.

```vare
func main() {
	fmt.Println(cmplx.Sqrt(-4), cmplx.Abs(3+4i))
	fmt.Printf("%.2f %v\n", cmplx.Exp(1i*math.Pi), cmplx.Conj(1+2i))
	c, err := strconv.ParseComplex("(1.5-2i)", 128)
	text := strconv.FormatComplex(c*c, 'f', 2, 128, context.temp)
	fmt.Println(err == nil, text)
	var back complex128
	n, err := fmt.Sscan("(3+4i)", &back)
	fmt.Println(n, err == nil, back)
	_, err = strconv.ParseComplex("1+2", 128)
	fmt.Println(err.Tag.Name)
	free(err)
}
```
```output
(0+2i) 5
(-1.00+0.00i) (1-2i)
true (-1.75-6.00i)
1 true (3+4i)
Syntax
```

### Interfaces and `any`

An interface holds a pointer. Putting a pointer in keeps it; putting any other value in copies it to a hidden variable of the function, and the interface points there. Nothing is allocated, and the interface is good while the function runs. So `fmt.Println(x, y)` costs no memory, and an interface that is kept longer holds a pointer to something that lives longer:

```vare,wrong
type Shape interface{ Area() int }

type Square struct{ side int }

func (s Square) Area() int { return s.side * s.side }

func unit() Shape {
	return Square{1} // ERROR "interface"
}
```

```vare
type Shape interface{ Area() int }

type Square struct{ side int }

func (s *Square) Area() int { return s.side * s.side }

// The shapes are in the array: it lives longer than the interfaces.
func total(squares []Square) int {
	var shapes [2]Shape
	for i := range shapes {
		shapes[i] = &squares[i]
	}
	sum := 0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}
```

A method without `cant` fits a method of an interface that has it, when the parameters and the results are the same; a method that can fail does not fit one that cannot. Through the interface it is a call that can fail, whose error is nil, and on the value it is a plain call:

```vare
type Buffer struct{ buf [dynamic]byte }

func (b *Buffer) Write(p []byte) int { // no cant: it never fails
	b.buf = append(b.buf, p...)
	return len(p)
}

func use(b *Buffer) cant {
	b.Write(nil)          // the method itself: no error to take
	var w io.Writer = b   // io.Writer has Write(p []byte) int cant
	n := try w.Write(nil) // through the interface: a cant function
	_ = n
}
```

The value `b.Write` is a `func([]byte) int`, which is no `func([]byte) int cant`.

### Closures

A function literal points at the variables around it and takes no memory. It is good for as long as they are, which is enough for every callback that is called before the function returns. One that is kept longer is cloned: the clone has its own copies of the variables, in one block, and is freed.

```vare
func counter() func() int {
	n := 0
	return clone(func() int { // without clone the compiler refuses it
		n++
		return n
	})
}

func main() {
	next := counter()
	defer free(next)
	next()
	println(next())
}
```
```output
2
```

### Type parameters

They are Go's, and each set of type arguments is compiled by itself. A body is checked for the types that use it, so a mistake in a generic function that nothing calls is not found. One body serves a type argument whose method can fail and one whose method cannot: in generic code a call of a method that cannot fail may be written as one that can, `try w.Close()`, `n, err := w.Write(p)` with a nil `err`, `_ = w.Close()`. A type with type parameters is written with them everywhere, `Stack[int]`.

## 4. Functions

**Default values.** The last parameters may have a value for the calls that leave them out. The caller works it out, so `context.allocator` is the one of the caller. This is how every function of the library names its allocator:

```vare
func repeat(word string, times int = 2, a mem.Allocator = context.allocator) string {
	return strings.Repeat(word, times, a)
}

func main() {
	long := repeat("ha", 3)
	defer free(long)
	short := repeat("ha", 2, context.temp) // gone with freeAll(context.temp)
	println(long, short)
}
```
```output
hahaha haha
```

**`init`** is Go's: a package may have several functions `func init()`, which run when its variables have their values, before the packages that import it and before `main`. The program cannot call one. Where Go's `init` would panic on a mistake, it does here too; an error cannot leave one, which has no `cant`. In a route each is the step `init`.

```vare
var squares [5]int

func init() {
	for i := range squares {
		squares[i] = i * i
	}
}

func load(name string) cant NoFile {
	fail NoFile("no file", path: name)
}

func init() {
	err := load("settings")
	println(err)
}

func main() {
	println(squares[4])
}
```
```output
load.NoFile: no file
16
```

**`cant`** after the results says that a function can fail, and lists the tags of the failures that it makes itself ([7](#7-errors)). **`grows`** lists its outcomes ([8](#8-outcomes)).

## 5. Statements

**`defer` runs at the end of its block**, not of the function. In the body of a loop it runs in every turn, which is what one wants of `defer free(x)`. Inside an `if` it runs when the `if` ends:

```vare
func main() {
	for i := range 2 {
		defer println("end of turn", i)
		println("turn", i)
	}
	if true {
		defer println("end of the if")
	}
	println("end of main")
}
```
```output
turn 0
end of turn 0
turn 1
end of turn 1
end of the if
end of main
```

**`min`, `max` and `clear`** are Go's. `min` and `max` take one or more values of one ordered type. `clear` empties a map and zeroes the elements of a slice or of a dynamic array, whose length stays; it frees nothing.

```vare
func main() {
	best := min(70, 30, 50)
	seen := map[string]bool{"ann": true}
	defer free(seen)
	row := []int{1, 2, 3}
	clear(seen)
	clear(row)
	println(best, max(best, 100), len(seen), len(row), row[2])
}
```
```output
30 100 0 3 0
```

**`panic`** is for mistakes of the programmer. It writes the message and the route, runs no deferred call, and ends the program with the exit code 2. What a function can't do is an error.

**What Go leaves open is decided**: arguments are worked out from left to right; a shift by the width of the type or more gives 0 (or -1); a float that does not fit an integer becomes the nearest one; `a*b + c` is never fused, so a program gives the same numbers on every machine.

## 6. Routes

The **route** of a moment is the functions that are running, from the outermost to the innermost: `Game.Tick->Orc.think->Orc.flee`. The compiler keeps it in the stack, for two stores a call. A package is not named in it.

A **route literal** is written without quotes, and the compiler checks it: every function must exist, and each must be able to call the next.

```vare,wrong
func read() cant NoFile { fail NoFile("no file") }
func load() cant { try read() }
func save() cant {}

func check(err error) bool {
	return err.HasRoute(save->read.NoFile) // ERROR "save never calls read"
}
```

Any connected part of a route is in the route: `read.NoFile` and `load->read` are in `load->read.NoFile`. A step in the middle cannot be left out, and a half of a name is nothing.

**`branch("name")`** names the step of the function that is running. One function that walks a tree of behaviour, or the states of a machine, then shows in a route what it decided, `Orc.think->Root->Fight->Strike`, instead of its own name again and again.

**`here()` and `resume`** carry a route to a later moment. `here()` keeps the place, and a `resume` block runs under it. The function that empties a queue is not in the route of what the handler does:

```vare
type event struct{ cause place }

type Door struct{ open bool }

func (d *Door) onQuestDone() cant Stuck {
	fail Stuck("the door is stuck")
}

func finishQuest(queue *[dynamic]event) {
	*queue = append(*queue, event{cause: here()})
}

func handle(queue []event, d *Door) cant {
	for _, e := range queue {
		defer free(e.cause)
		resume e.cause {
			try d.onQuestDone()
		}
	}
}

func main() {
	var queue [dynamic]event
	defer free(queue)
	finishQuest(&queue)
	var d Door
	err := handle(queue[:], &d)
	println(string(err.Route()))
}
```
```output
finishQuest->Door.onQuestDone.Stuck
```

## 7. Errors

A function with `cant` returns its results or an error, never both. It lists the tags of what it can't do itself. What the functions that it calls can't do passes through and is not listed: `cant` alone is for a function that only passes errors on.

```vare
type Repo struct{ emails [dynamic]string }

func (r *Repo) Save(email string) int cant Exists, Full {
	for _, e := range r.emails {
		if e == email {
			fail Exists("email already used", email: email)
		}
	}
	if len(r.emails) == 100 {
		fail Full("no room for a user", users: len(r.emails))
	}
	r.emails = append(r.emails, email)
	return len(r.emails)
}

func signUp(r *Repo, email string) int cant NoEmail {
	if email == "" {
		fail NoEmail("a user needs an email")
	}
	id := try r.Save(email)
	return id + 1000
}

func main() {
	var r Repo
	defer free(r.emails)
	for _, email := range []string{"a@b.c", "a@b.c", ""} {
		id, err := signUp(&r, email)
		switch err {
		case nil:
			println("user", id)
		case Repo.Save.Exists:
			used, _ := err.String("email")
			println("taken:", used)
		default:
			println(string(err.Route()))
		}
	}
}
```
```output
user 1001
taken: a@b.c
signUp.NoEmail
```

**Making one.** `fail Tag("message", key: value, ...)` is the only way. The message is a constant: what changes goes into the pairs behind it, which hold numbers, strings, bools and tags. The tag must be in the `cant` list of this very function, and every tag in the list must be used.

**Using one.** A call of a cant function is used in one of three ways, and every other is refused, so no error is lost by accident:

| | |
|---|---|
| `v := try f()` | when `f` failed, this function returns the same error |
| `v, err := f()` | `err` is the error or nil |
| `v, _ := f()`, `_ = f()` | the error is thrown away, on purpose |

```vare,wrong
func write() cant NoRoom { fail NoRoom("no room") }

func main() {
	write() // ERROR "the error of write is not used"
}
```

A deferred call is a call too. `defer func() { _ = f.Close() }()` says that the error does not matter.

A method that cannot fail has no `cant`, also when it stands behind a method of an interface that has one ([Interfaces](#interfaces-and-any)): the call on the value has no error to take, and the call through the interface gives a nil one.

**Reading one.**

| | |
|---|---|
| `err.Tag == Repo.Save.Exists` | what failed |
| `err.HasRoute(signUp->Repo.Save.Exists)` | what failed, and by which way |
| `switch err { case route: case tag: case nil: }` | the first that holds: a longer route stands before a shorter one |
| `err.Int("users")`, `String`, `Float`, `Bool`, `TagOf`; `err.Keys()` | what it knows, and whether it knows it |
| `err.Message`, `err.Route()`, `err.Trace()` | for people; the trace has files and lines |

Reading an error that is nil is a panic, `nil error`: `switch err` and `err != nil` ask first.

The route starts below the function that reads it: `main` reads `signUp->Repo.Save.Exists`, and `signUp` itself would read `Repo.Save.Exists`.

**Passing one on** that was looked at: `fail err`. It keeps its tag and its route. When `err` is nil the statement does nothing, so it needs no `if`:

<!-- vare
func save() cant NoRoom { fail NoRoom("no room") }
func cleanUp() {}
-->
```vare
func store() cant {
	err := save()
	if err != nil && err.Tag == save.NoRoom {
		cleanUp()
	}
	fail err
}
```

**Who holds it.** An error in a variable is freed by itself when the block of the variable ends. Returning it, `fail err`, and storing it move it: the variable is nil afterwards. An error that is an argument is lent, and whoever wants to keep it keeps `err.Clone()`. An error in a field, in an element or in a variable of a package is freed by hand, `free(s.last)`.

**A method of an interface** may list tags. `Reader.Read.EOF` is then the `EOF` of every `Read` behind the interface, for a comparison and a `case`; the route still names the method that ran, `File.Read.EOF`.

`varemara cant dir signUp` draws everything that a function can't do:

```
signUp
├── [NoEmail]
└── Repo.Save
    ├── [Exists]
    └── [Full]
```

**The lock.** What a function can't do is a promise to the code that calls it. `varemara cant -lock . signUp` writes this tree into a file `cant.lock` beside the package (it is text, one part for each locked function, in the order of their names), and `varemara test` compares the file with the program once every test has passed: a tag that is new below `signUp`, or one that is gone, fails the test and prints the lines of the file with `- ` in front and those of the program with `+ `, and `FAIL`. `varemara cant -check .` does the same alone, and ends with 1 for a tree that changed. When the change is meant, `varemara cant -lock -all .` writes every part of the file again, and the review reads the difference of the file. `-no-lock` leaves the comparison out of `varemara test`, and so does `-run`, which has not run every test.

## 8. Outcomes

An error says what could not be done. An outcome says what happened: `grow Damaged(hp: o.hp)` in a function that `grows Damaged` adds a leaf with its route to the tree in `context.fate`. Where no tree is set it does nothing and costs a comparison.

```vare
type Orc struct {
	name string
	hp   int
}

type World struct {
	fate *destiny.Tree
	orc  Orc
}

func (w *World) Step() {
	context.fate = w.fate // the routes start at this function
	w.orc.hurt(4)
	w.fate.Tick()
}

func (o *Orc) hurt(damage int) grows Damaged, Died {
	o.hp -= damage
	if o.hp > 0 {
		grow Damaged(orc: o.name, hp: o.hp)
		return
	}
	grow Died(orc: o.name)
}

func main() {
	tree := destiny.NewTree()
	defer tree.Free()
	w := World{fate: tree, orc: Orc{"Grom", 7}}
	w.Step()
	w.Step()
	println(tree.HasRoute(World.Step->Orc.hurt.Died))
	println(tree.String())
}
```
```output
true
World.Step
└── Orc.hurt
    ├── [Damaged] hp=3 orc=Grom
    └── [Died] orc=Grom
```

The package `destiny` asks the tree: how often something happened (`Counts`, `TagCounts`), what never did (`Never`), what came of it (`Sequels`), what happened around it (`Around`). `Dump` writes a recording and `Load` reads it. With `Start` and `Input` the tree has a tape of what the program was given, and a game can be played again from it. The example [`outcomes`](../examples/outcomes) does all of that.

`varemara destiny` reads a recording without a program of your own. It takes several files, also ones that were packed with gzip, and the last argument may be a route:

```
varemara run examples/outcomes -- game.destiny           # the example leaves its recording in a file
varemara destiny game.destiny Orc.hurt                   # every such leaf: tick, route, metadata
varemara destiny -counts game.destiny                    # how often each route grew
varemara destiny -by orc game.destiny Died               # who died, and how often
varemara destiny -where orc=Zug game.destiny             # the story of one orc
varemara destiny -around Died -before 2 game.destiny     # what led to each death
varemara destiny -from Damaged -same orc -to Died game.destiny
varemara destiny -never Died,Fled game.destiny           # which of these never happened
```

The tick of a leaf is the one that a replay goes to. `-h` lists all flags.

### What the library records

The library grows outcomes of its own (SPEC §17.5). A call that reaches the outside leaves a leaf on the tree that the context has: a file that is opened, read, written or closed, a connection that is dialled, accepted, read or written, a name that is looked up, a program or a thread that is started and ends, a request of HTTP that was sent and a response that came. Nothing in the program says so, and without a tree it costs one comparison with nil.

`examples/recording` reads a file of settings, asks a server over HTTP on the loopback address for the path that the settings name, and writes the answer to a file. It records nothing, and calls no function of `destiny`:

```vare
// pathOf returns the value of the line "path=..." of the settings.
func pathOf(settings string) string cant NoPath {
	rest := settings
	for rest != "" {
		line, after, _ := strings.Cut(rest, "\n")
		rest = after
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "path="); ok {
			return path
		}
	}
	fail NoPath("the settings have no line path=")
}

// fetch reads the settings in the file settings, asks the server at base for
// the path that they name, and writes the answer to the file out.
func fetch(base, settings, out string) int cant {
	text := try os.ReadFile(settings, context.temp)
	path := try pathOf(strings.FromBytes(text, context.temp))
	res := try http.Get(strings.Concat(context.temp, base, path), context.temp)
	defer res.Free()
	body := try io.ReadAll(res.Body, context.temp)
	try os.WriteFile(out, body, 0o644)
	return len(body)
}
```

Its test makes a tree, sets it as `context.fate` for the call of `fetch`, and asks it:

<!-- vare
func pathOf(settings string) string cant NoPath {
	rest := settings
	for rest != "" {
		line, after, _ := strings.Cut(rest, "\n")
		rest = after
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "path="); ok {
			return path
		}
	}
	fail NoPath("the settings have no line path=")
}

func fetch(base, settings, out string) int cant {
	text := try os.ReadFile(settings, context.temp)
	path := try pathOf(strings.FromBytes(text, context.temp))
	res := try http.Get(strings.Concat(context.temp, base, path), context.temp)
	defer res.Free()
	body := try io.ReadAll(res.Body, context.temp)
	try os.WriteFile(out, body, 0o644)
	return len(body)
}

var url, settings, out string // the address of the server of the test, and two files
-->
```vare,fragment
tree := destiny.NewTree()
defer tree.Free()
context.fate = tree
n := try fetch(url, settings, out)
context.fate = nil
for _, r := range []route{
	fetch->ReadFile->Open->OpenFile.Opened,                                    // the settings were opened
	fetch->Get->Client.Get->Client.Do->Client.send->Transport.RoundTrip.Sent, // the request went out
	fetch->WriteFile->File.Write.Written,                                      // the answer was written
} {
	if !tree.HasRoute(r) {
		println("the program did not do", r)
	}
}
println(n)
```

`tree.String()` of the tree without the reads and the writes, which are many in a program that moves much data, draws what one run did (the name of the directory and the port differ from run to run). `tree.Without(route)` gives a new tree without the leaves that have the route, which is freed, so the test cuts four, one after the other: `os.File.Read.Read`, `os.File.Write.Written`, `net.TCPConn.Read.Read` and `net.TCPConn.Write.Written` (`quiet` in `examples/recording/main_test.vare`):

```
record
└── fetch
    ├── ReadFile
    │   ├── Open
    │   │   └── OpenFile
    │   │       └── [Opened] flag=0 name=/tmp/recording1359158570/settings
    │   └── ReadFile.func1
    │       └── File.Close
    │           └── [Shut] name=/tmp/recording1359158570/settings
    ├── Get
    │   └── Client.Get
    │       └── Client.Do
    │           └── Client.send
    │               └── Transport.RoundTrip
    │                   ├── Transport.getConn
    │                   │   └── Transport.dialConn
    │                   │       └── defaultDial
    │                   │           └── Dialer.Dial
    │                   │               └── [Dialed] address=127.0.0.1:40585 network=tcp
    │                   ├── [Sent] host=127.0.0.1:40585 method=GET path=/motd
    │                   └── [Received] bytes=23 status=200
    └── WriteFile
        ├── OpenFile
        │   └── [Opened] flag=577 name=/tmp/recording1359158570/motd
        └── File.Close
            └── [Shut] name=/tmp/recording1359158570/motd
```

The leaves say which thing and how much, and never what was read or written: a recording is a file that leaves the machine. A failure is no leaf: it is the error, with its route. A test of the settings without a path asks the tree for what did not happen too, no `Dialer.Dial.Dialed` and no `OpenFile.Opened` of the answer, which a fake of the network cannot say. A server that the test starts is shut down, and its threads end, before the tree is freed. `varemara grows examples/recording os.WriteFile` draws what a function may grow before it runs, and the rules for your own code, the cutting of a busy tree and the JSON of an error, a leaf and a tree are in section 6 of `AI_GUIDE.md`.

## 9. Memory

**The context** is a value that every function receives from its caller, without writing it. `context.allocator` is where memory comes from when none is named. An assignment holds for the rest of the function and for everything that it calls, and ends when it returns.

```vare
type Orc struct{ name string }

func load(names []string) []*Orc {
	orcs := make([]*Orc, len(names)) // from the arena, when main says so
	for i, name := range names {
		orcs[i] = new(Orc)
		orcs[i].name = name
	}
	return orcs
}

func level() {
	arena := mem.NewArena(64 * mem.KB)
	defer arena.Destroy() // everything of the level at once
	context.allocator = arena.Allocator()

	orcs := load([]string{"Grom", "Ugg"})
	println(len(orcs), orcs[1].name)
}

func main() {
	level()
}
```
```output
2 Ugg
```

**What takes memory** is this and nothing else: `new`, `make`, `clone`, `here`; `append` and an assignment to a map; a literal of a dynamic array or a map with elements; `fail`; and the functions of the library that have an allocator as their last parameter.

**What is given back:** `free(x)` for a pointer from `new`, a slice from `make`, a string that a function made, a dynamic array, a map, a clone and a place. A pointer, a slice and a string do not know where they came from: `free(x, a)` names the allocator when it is not the one of the context. The others hold theirs.

```vare,fragment
arena := mem.NewArena(4 * mem.KB)
defer arena.Destroy()
buf := make([]byte, 100, arena)
free(buf, arena) // the allocator that gave it
```

**Scratch memory.** `context.temp` is an arena. What is needed for a moment goes there and is never freed one by one; the outermost loop of the program empties it with `freeAll(context.temp)`.

```vare
func main() {
	for frame := range 3 {
		title := fmt.SprintfIn(context.temp, "frame %d", frame)
		fmt.Println(title)
		freeAll(context.temp)
	}
}
```
```output
frame 0
frame 1
frame 2
```

A function whose last parameter is a `...` has a second one that takes the allocator first: `fmt.Sprintf(format, args...)` and `fmt.SprintfIn(a, format, args...)`.

**The allocators of `mem`:** the heap (`Heap`), an arena (`NewArena`), a buffer (`NewFixed`), a buffer with another allocator behind it (`NewStackFallback`), a pool of blocks of one size (`NewPool`), pages (`Pages`), and for tests one that counts (`NewTracking`) and one that refuses (`NewFailing`). Any type with the four methods of `mem.Allocator` is one.

**No memory** is a panic, unless the program asks: `p, ok := new(T)`, `s, ok := make([]T, n)`.

**Indexes are checked**, with the route of the function in the panic. A pointer to memory that was freed is not: build with `-sanitize` while you work. Under `-sanitize` a block of an arena that was taken back by `Reset` or `FreeAll` (`context.temp` too) is caught as well, while the arena keeps its memory. A pool, a `Fixed` and a `StackFallback` get the same check when you ask for it: `pool.BeginCheck()` and at once `defer pool.EndCheck()`, on an allocator that has given out nothing yet; the buffer is yours again after `EndCheck`.

## 10. Threads

`thread.Start(f)` runs a function on a thread of the operating system. The thread has its own copies of the variables that `f` uses, so what it shall change for others it gets as a pointer made outside the function: `p := &x` and then `func() cant { work(p) }`. `work(&x)` inside the function is the address of the thread's copy, and what it writes is lost. `Join` waits, and gives back the error that `f` ended with. The route goes on: a thread is not a new beginning.

```vare
type Service struct{ file string }

func (s *Service) load() cant LoadFailed {
	if s.file == "" {
		fail LoadFailed("no file")
	}
}

func (s *Service) Run() cant {
	t := try thread.Start(func() cant { try s.load() })
	fail t.Join()
}

func main() {
	var s Service
	err := s.Run()
	println(string(err.Route()))
}
```
```output
Service.Run->Service.Run.func1->Service.load.LoadFailed
```

`sync` has Go's locks, `WaitGroup`, `Once`, `Cond` and `sync/atomic`, and channels as a type:

```vare
func main() {
	jobs := sync.NewChan[int](4)
	defer jobs.Free()
	var wg sync.WaitGroup
	var sum atomic.Int64
	total := &sum // a thread gets a pointer to what it changes
	for range 3 {
		wg.Go(func() {
			for n, ok := jobs.Recv(); ok; n, ok = jobs.Recv() {
				total.Add(int64(n))
			}
		})
	}
	for n := 1; n <= 100; n++ {
		jobs.Send(n)
	}
	jobs.Close()
	wg.Wait()
	println(sum.Load())
}
```
```output
5050
```

`sync.Select(c.RecvCase(&v), d.SendCase(&w))` waits for the first of several and returns its index.

**A pool of threads** (`thread.Pool`) is for many short tasks, where `thread.Start` is for one long one: a fixed number of threads run the functions that they are given, in the order in which they were given. `Go` does not wait; `Wait` waits until every function has returned and gives back the error of the first one that failed (the pool then holds none and goes on); `Close` waits as `Wait` does, ends the threads and frees the pool. A task has the route, the allocator, the tree and the cancel token of the function that gave it, a clone of the variables that it uses (give it pointers to what it changes, as for `Start`), and a `context.temp` that the pool empties behind it. A task that panics ends the program, and a task that waits for another task of its own pool takes a thread that the other may need.

Only the function that is given to `Go` is cloned, at the call of `Go`. A function literal that the task makes later and that uses only variables of the function around the task, none of the task's own, still sees the originals (§5.2 of the spec): the thread of the pool reads them while that function goes on. A task that gives a task copies what the literal needs into a variable of its own.

```vare
// RIGHT: k is a variable of the task, so the literal that uses it sees the copy that the task has.
func nested(pool *thread.Pool, total *atomic.Int64) {
	for n := 1; n <= 100; n++ {
		pool.Go(func() cant {
			k := n
			pool.Go(func() cant { total.Add(int64(k)) })
		})
	}
}

// WRONG: the inner literal uses only n, pool and total of nestedWrong: it sees the originals, and
// the thread of the pool reads n while the loop changes it.
func nestedWrong(pool *thread.Pool, total *atomic.Int64) {
	for n := 1; n <= 100; n++ {
		pool.Go(func() cant {
			pool.Go(func() cant { total.Add(int64(n)) })
		})
	}
}
```

```vare
func main() {
	pool, err := thread.NewPool(4)
	if err != nil {
		println("no pool")
		return
	}
	var sum atomic.Int64
	total := &sum // a task gets a pointer to what it changes
	for n := 1; n <= 100; n++ {
		pool.Go(func() cant { total.Add(int64(n)) })
	}
	if err := pool.Close(); err != nil { // waits for every task, ends the threads, frees the pool
		println("a task failed")
	}
	println(sum.Load())
}
```
```output
5050
```

The heap is safe for several threads. An arena is not: put `mem.NewLocked` in front of one that threads share. An error that goes through a channel is sent as `err.Clone()`.

## 11. C and assembly

A function of C is declared, and then called like any other. It gets no context and is no step of a route.

```vare
import "c"

//vare:extern
func strlen(s *byte) uintptr

func main() {
	println(strlen(c.String("hello")))
}
```
```output
5
```

Parameters and results are numbers and pointers. A string of Varemara has no zero byte at its end: `c.String(s)` makes a copy for C, and `c.GoString(p)` is a view of a string of C. What C reports with a number becomes a `fail` in the function that calls it.

A function of C with a `...`, such as `snprintf`, is declared with the parameters that a call gives it, and `//vare:variadic 3` beside `//vare:extern` says that the `...` begins behind the first three: some systems pass what stands there in another place. C has no small numbers there: an `int32` stands for an `int`, and a `float64` for a `double`. Each list of arguments has a declaration of its own, `//vare:extern snprintf` above a function with a name that you choose, and the same number in `//vare:variadic`.

A function that C calls has `//vare:export`, with its name in C when that is another. `unsafe.FuncAddr` gives C its address. It starts with an empty context, so it sets `context.allocator` before it takes memory, and it handles its errors itself.

```vare
import "unsafe"

//vare:extern
func qsort(base unsafe.Pointer, n, size uintptr, compare unsafe.Pointer)

//vare:export
func byValue(a, b unsafe.Pointer) int32 {
	return *(*int32)(a) - *(*int32)(b)
}

func main() {
	list := []int32{30, 10, 20}
	qsort(unsafe.Pointer(&list[0]), 3, 4, unsafe.FuncAddr(byValue))
	println(list[0], list[1], list[2])
}
```
```output
10 20 30
```

**A library for a program of C.** `varemara build -lib shared -o libtally.so ./tally` builds the package `main` of that directory as a library, and writes the header `tally.h` beside it, with a prototype for each function that has `//vare:export`; `-lib static` writes `libtally.a`. The package has no function `main`: the program that loads the library has one. When the system loads the library, the variables of its packages get their values and the functions `init` run, once, before any of its functions can be called. An exported function may be called from any thread.

```
//vare:export tally_add
func add(a, b int32) int32 { return a + b }
```
```
/* Written by the Varemara compiler from ./tally. Do not edit. */
#include <stdint.h>
int32_t tally_add(int32_t a, int32_t b);
```

Above the package clause, `//vare:link -lsqlite3` names a library and `//vare:include <sqlite3.h>` a header: the compiler then compares every declaration with the header. The `.c` files in the directory of a package are built with it.

A package may have assembly files too. The compiler assembles them itself, in a syntax of its own that is close to Intel's for x86-64, is Arm's own for arm64 and has the instructions of the manual for RISC-V: the destination first, one instruction a line. The name of the file says for which processor it is, `name_amd64.s`, `name_arm64.s` or `name_riscv64.s`, and a build takes the files for its own. A function in it has the calling convention of C (on x86-64 the arguments in `rdi`, `rsi`, `rdx`, `rcx`, `r8`, `r9`, the result in `rax`), a `.global`, and a declaration in Varemara like a function of C:

```asm
// mulHigh(x, y uint64) uint64: the upper half of the product.
.global mulHigh
mulHigh:
	mov rax, rdi
	mul rsi
	mov rax, rdx
	ret
```
```vare
//vare:extern
func mulHigh(x, y uint64) uint64

func main() {
	println(mulHigh(1<<63, 10))
}
```
```output
5
```

A program with assembly files needs no C compiler. [SPEC §14.3](SPEC.md) has the syntax.

### Optional desktop libraries

On Linux, macOS and Windows, `dynlib.Open(path, a)` opens an absolute path.
Choose a library you trust. Use `lib.Lookup("vare_scale")` to borrow a symbol.
Check both the error and the address before calling it. A C adapter declares
the exact prototype and takes that address as its first argument. Run
`examples/dynlib/run.sh` from the repository root to compare integer, double,
pointer and out-parameter calls with direct calls. See [the adapters](../examples/dynlib/calls.c).

For callbacks, pass `unsafe.FuncAddr` of a function with `//vare:export` and
an opaque pointer to owned storage. Each entry starts with an empty context,
even on a thread that called C from Varemara. Set the allocator and temporary
storage you need, handle failures inside the callback and return a C result.
Compare `thread.CurrentID()` with the owner's ID only while that thread lives.

[The callback test](../testdata/run/74.3-callback) re-enters C on the owner
thread and accepts a call on another thread. It stops new delivery while that
call is running, lets it finish, joins the worker, frees the registration and
user storage, then closes the library. Stopping delivery alone leaves an
in-flight callback using both the code and the data.

## 12. Tests

A test is Go's: `func TestX(t *testing.T)` in a `_test.vare` file, with `Errorf`, `Fatalf`, `Run` and the rest. `varemara test` looks for three things more.

```vare
type Stack struct{ items [dynamic]int }

func (s *Stack) Push(v int) { s.items = append(s.items, v) }

func (s *Stack) Pop() int cant Empty {
	if len(s.items) == 0 {
		fail Empty("the stack is empty")
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v
}

func (s *Stack) Free() { free(s.items) }

func TestPop(t *testing.T) {
	var s Stack
	defer s.Free() // without it the test fails: leak: 32 bytes, TestPop->Stack.Push
	s.Push(7)
	if v, err := s.Pop(); err != nil || v != 7 {
		t.Errorf("Pop() = %d, %v", v, err)
	}
	_, err := s.Pop()
	if !err.HasRoute(Stack.Pop.Empty) {
		t.Errorf("unexpected path: %s", err.Route())
	}
}
```

- **Leaks.** What a test took and did not give back fails it, with the route that allocated it: `leak: 48 bytes, TestStep->World.Step->Orc.die`. `context.temp` is emptied after every test.
- **Frees that are wrong.** A free of an address that is no block in use fails the test with `bad free: TestPop->Stack.Close`. `varemara test -mem-history 16 dir/...` keeps the last 16 releases of each test, says which mistake it was and where: see "Reading a memory report" below. `-mem-history 0` is the default and keeps none, and a count above 0 cannot be used with `-no-leak-check`.
- **Tags without a test.** Every tag of the package must have been asked for by its route, `err.HasRoute(Stack.Pop.Empty)`, or with the functions that called it in front when the error came through them. A comparison of the tag alone does not count: it says what failed, and not how.
- **Outcomes without a test.** The same for what the package `grows`, asked of a tree.

**Reading a memory report.** Without `-mem-history` a leak is a line with the bytes and the route that allocated them, and a free of an address that is no block is `bad free:` and the route. With `-mem-history N` the report also has the source position of each operation, as a diagnostic has it: the file (named with the import path of its package), the line and the column of the call. A leak line ends with the position of the allocation, and the blocks of one route that were allocated by two calls of the source are two lines; a mistaken free or resize is a block of lines that says what it was, with the route and the position of each operation that took part:

```text
--- FAIL: TestBuffer (0.00s)
    double free
        allocated    TestBuffer             example.org/kit/buffer/buffer_test.vare:8:7
        first freed  TestBuffer->discard    example.org/kit/buffer/buffer_test.vare:3:2
        freed again  TestBuffer->discard    example.org/kit/buffer/buffer_test.vare:4:2
    leak: 24 bytes in 3 blocks, TestBuffer->fill at example.org/kit/buffer/buffer.vare:19:7
```

The first line names the mistake: `double free`, `free after resize`, `free after freeAll`, `bad resize after free` (also after `resize` and `freeAll`), `bad free` or `bad resize`, and for an address inside a block that is in use `bad free, inside a block of 32 bytes at offset 8`. The lines under it are in the order in which the things happened: where the block was allocated, what ended it (`first freed`, `moved by resize`, `released by freeAll`) and the operation that was wrong (`freed again`, `freed`, `resized`). Two calls on one line have two columns. A position that is not known reads `unavailable`: the growth of a dynamic array or of a map, and the memory of an error, are made for no call of yours, and have the route and nothing more; so has the copy that `err.Clone(a)` makes, which is a call of yours but is not numbered (QUESTIONS 560). Only the last N releases are kept, and the invalid operations after the first N are counted (`more invalid operations without details: K`). A tracker made without routes counts the invalid frees (`DoubleFrees()`) and says nothing of where.

**A read after a free, with the sanitizer.** A free that is wrong is caught by the tracker; a read or a write of memory that was freed is not, since no allocator is called. `varemara test -sanitize -mem-history N dir/...` catches it too: the address sanitizer stops the test at the access with its own report, and the report goes on with the block of the history that the address lies in, from the routes of the tracker, and the access, from the stack of the report:

```text
use after free
    allocated  TestServer->Server.Start->NewConn  example.org/kit/conn/conn.vare:18:9
    released   TestServer->Server.Stop->Conn.Close  example.org/kit/conn/conn.vare:23:2
    accessed   TestServer->work->Conn.Read  example.org/kit/conn/conn.vare:29
```

The access has its line and no column (the sanitizer reports the column of the C). The heading is `use after free`, `use after resize` (a pointer into a dynamic array that grew) or `use after freeAll` (a block of an arena after `Reset`, or of a tracker after `FreeAll`). A block that the history no longer keeps, memory that was given out again, and memory that no tracker saw (C's own, a pool without its check) read `use after release` and `unavailable`: the lines never name a block that the address did not belong to.

**What the history costs.** The history is for tests, and it is not free: every step of the program that the tests run has one word more in its frame, and every allocation and every resize scans the N records of the ring (a release does not: it puts one record in the ring). To measure it on your own tests, run the same command with the count off and on, alternating, and say how loaded the machine was, since a shared machine moves the numbers more than the history does:

```text
for n in 0 16 1024 0 16 1024 0 16 1024; do
	uptime
	/usr/bin/time -f "-mem-history $n: %e s, peak %M KB" varemara test -mem-history $n dir/...
done
```

Compare the ones with the same count and look at the spread before the difference. The numbers of the library's own tests are in `docs/RELEASES.md`, 0.8.2.

**Checking memory before you run: `varemara vet`.** A report of a test says what went wrong when the test ran; `varemara vet dir/...` reads the code and says what it can tell without running it (SPEC §25.2, §27.3). It prints a line `file:line:col: vet(check): message` for each finding and ends with the exit code 1; with none the exit code is 0, and a mistake of the program (a type error, or the compiler's own refusal of `return &x`) is printed as the compiler prints it, with the exit code 2, and nothing is vetted. `-checks a,b` chooses the checks; a line that is meant gets `//vare:vet-ignore <check> <reason>` at its end, and the comment without a reason is a finding of its own. The checks of memory are:

| Check | What it finds |
|---|---|
| `doublefree` | a block that is released twice, through any name that stands for it, also by a `defer free(p)` that will release it again |
| `useafterfree` | `*p`, `p.f`, `s[i]` or a `range` of a block that was freed on the way |
| `viewfree` | a free of what is no block: the address of a variable or of a literal, a slice literal, a string constant, a slice of a local array, `s[1:]` |
| `wrongallocator` | a free through an allocator that is provably not the one that gave the block |
| `stackescape` | a return of an address or a view of a local through a name (`p := &x; return p`), also when the name holds it on one of the ways only (`p := args; if len(p) == 0 { p = []string{"."} }; return p`), of a block whose field was given one (`b.items = []int{1}; return b`), or of a block that a pending `defer free` releases before the caller can use it |
| `lostmemory` | a result that is new memory and is dropped |
| `loopshare` | a loop that collects what all of its passes share: `rows = append(rows, []int{i})` and `gets[i] = xs[i].Get`, whose slice literal and whose receiver are one hidden variable for the place |

```text
$ varemara vet ./...
box/main.vare:9:9: vet(stackescape): return of b: the block of b, allocated at box/main.vare:7:7, is freed by the deferred call at box/main.vare:8:8 before the caller can use it
```

```vare
package main

type Box struct{ n int }

// first gives back a block that its own deferred free releases before the caller can use it.
func first() *Box {
	b := new(Box)
	defer free(b)
	return b
}

func main() {
	println(first() != nil)
}
```

A message names the earlier sites of the block (`q aliases p allocated at main.vare:4:7 and freed at main.vare:6:2`), so the cause is on the screen. What the checks **do not** do is as much a part of them: they follow the statements of one function in the order they run, with `new`, `make` and `clone` as the origin of a block, and say nothing when they are not sure. What holds after an `if` or a `switch` is what holds at the end of every arm that reaches it (an `else if` chain is one statement, and a case that ends in `fallthrough` goes on in the next one from the state at its end), so a free that only some arms make is not known after it, one that all of them make is, and an arm that ends in `return`, `fail`, `panic`, `break` or `continue` counts for nothing (but the deferred frees of the blocks that it leaves run there, last first: a `defer free(p)` in a loop body after a free of `p` that a `break` or `continue` follows is a double free, and so is one that a `fail` or a failing `try` leaves behind); a loop makes what it assigns unknown, and one that may run no time frees nothing for what follows; its body is followed once and, when the ways back to its top have released a block that was made before the loop, a second time from that state, so `for { free(p) }` is a double free if the loop turns twice and a use of `p` on the next turn is stale (the second walk covers only those releases of blocks made before the loop: not a block that the body makes in each turn, not a loop that provably turns once such as `for i := 0; i < 1; i++`, and not a loop inside a second walk); `p, ok := new(T)` and the `if` on `ok` (or on `p == nil`) say whether `p` is a block; code that cannot be reached (after a `for` with no `break`, or in an arm that its condition makes impossible) is not looked at; a variable whose address is taken, that a function literal captures or that a method with a pointer receiver changes is not followed; a parameter, a global, a field, an element and the result of a call are not blocks that the check knows, but the address of a field or of an element of a block that it knows (`&p.n`, `&s[i]`, `p.arr[:]`) is a view of that block and is stale when the block is freed; nil, an empty string, a value of no bytes (`new(struct{})`, `make([]T, 0)`) and a slice whose length may be 0 are no memory to free; what an arena gives out is never freed by its `free`, so it is no finding, but an arena that is reset, freed all or destroyed (`ar.Reset()`, `ar.FreeAll()`, `ar.Destroy()`, `freeAll(context.temp)`, and `FreeAll` of a tracker, a pool or a fixed buffer) takes back every block that the walk knows to be its own, and a name or a view of one is stale from then on (a block made after it, and the blocks of another arena, are not; a reset through an interface or of an arena that a closure captures is not followed; a deferred one takes the blocks back when its block ends, so `defer ar.Destroy()` and `return p` of a block of `ar` is a `stackescape`; `context.temp` is followed like `context.allocator`, so it is the arena that it was set to); a map and a dynamic array are freed through the allocator that they hold, and `free(m)` leaves nil only the variable that it names: a copy of it (`m2 := m`, an argument) still holds the memory that was given back, so a use or a free of the copy is a finding (a name that grew its array, and a deferred free, are not followed); an error is nil after its free; a variable of a generic function is not seen (QUESTIONS 834); and two allocators are different only when one is an object that the function made and the other is older (a `Locked`, a `Failing` and a `StackFallback` pass a free that they cannot serve on to the allocator behind them, so they are no object of their own; a fixed buffer is no more asked for a second free than an arena is, since its Free does nothing for a block that is not the last, and a pool is, since its Free puts the block on its list again). The copies of the state for the branches that are open hold at most `checks.FactBudget` (50,000) facts: a function of 500 variables with 100 levels of branches inside each other is looked at less, since the branches past it start knowing nothing and find nothing. Time grows with the product of the deferred frees and the ways out of a function (1,500 of each took 15 s): a function with thousands of both is slow to check. The files `_test.vare` are not read: a double free in a test is not found by `varemara vet`, and a directory with only files of tests is refused with `no source files` (exit code 2), which stops the other patterns of the same command. A finding is evidence of a mistake on the path that it names; the absence of one is not a proof. A call is not followed into the function that it names: the calls of `free` and of the resets of the allocators are looked at for their own effect. `varemara vet std/... tools/...` finds nothing, and the sources of the library are checked by the same command.

**Contracts of ownership.** A function can say in its documentation comment what it does with a pointer, a slice or a string that it is given, and what it gives back, one line for each (SPEC §27.5): `// vet:borrow data` (it uses `data` during the call, may change what it points at, and keeps nothing of it), `// vet:own data` (the block of `data` is its own from the call on: it frees it or passes it on), `// vet:result 1 own` (the first result is a block that the caller is given) and `// vet:result 1 borrow data` (the first result is a view of `data`, which lives as long as `data` does and is never freed on its own). Results are numbered from 1, without the error of `cant`. The compiler ignores these lines; the check `ownership` of `varemara vet` reads them, and reports, at its line, a contract that is wrong: a line that starts with `vet:` and is none of the four forms, a name that is no parameter (an unnamed or blank one, or the receiver), a variadic parameter, a type that is not a pointer, a slice or a string (also of a named type: a map, a number, an `error` have no contract), a result that does not exist, the same clause twice, two clauses that contradict each other (neither counts), and a borrowed result whose parameter is not borrowed. A clause that is wrong is no fact; the valid ones of the same comment stay. A contract of a generic function or of a method of a generic type holds for each of its instances, and a contract of a package that yours imports holds for your calls of it. The check also holds the body of the function to its contract: a borrowed parameter that it frees, keeps in a global or in a field of a parameter, gives to a function that owns it, or gives back without `vet:result n borrow`; an owned parameter that is neither freed nor given on (to an owner, or as a result) on a way out of the function, after its deferred calls ran (`defer free(data)` covers every way); and a result that is not what its clause says (a borrowed parameter or a string constant as an owned result, a new block as a borrowed one). An owned parameter that the body passes to a function without a contract, stores in a field or a literal, or captures in a closure may have gone somewhere the check cannot follow, and its ways out are not looked at. The callers are held to it too, in any function: what a `vet:result 1 own` result gives is the caller's to free or give on (a way out where it is neither is a finding, and so is dropping it: `lostmemory`), what a `vet:own` parameter is given is the callee's from the call on (a use, a free or a second transfer of it, through any copy, is a finding; a deferred call takes it when it runs, and a call that fails has taken it all the same), and what a `vet:result 1 borrow` result gives is a view of the argument: never freed on its own, never given to an owner, and stale when its block is freed. A contract takes the place of the guess that `lostmemory` makes from an allocator parameter. The library declares what it can: `strings.Clone`, `strings.Join`, `json.Marshal` and `os.ReadFile` give you a block, `bytes.TrimSpace` a view of its argument, and `varemara doc strings.Join` shows the lines. So `varemara vet` tells you of a text that you joined and never freed. It asks only where somebody has to free: nothing is said of a result in `context.temp`, in an arena or in a fixed buffer that the function made or put into `context.allocator`, of one in an allocator that the function was given as a parameter, nor of an empty string. A function that counts on an arena that its caller put into `context.allocator` is asked all the same: give the call the allocator that you mean.

```text
store/use.vare:14:2: vet(ownership): free of b: b was given to store.Destroy, which owns it, at store/use.vare:13:2
```

What the comments cannot say is left to the code and its documentation: a result that is new on one way and the argument on another, a transfer only on success, the blocks that a block holds (the elements of the list that `strings.Split` returns are views of `s`, the list is yours), the receiver of a method, and which allocator a block needs.

**What is not decided yet: `-checks missingownership`.** The checks of contracts hold code to the contracts that are written; the audit lists where none is. It is not one of the default checks: name it, for one package (`varemara vet -checks missingownership ./buffer`), for a tree (`./...`), or with the check of the contracts that are there (`-checks missingownership,ownership`). Each parameter and result that a contract could name (a pointer, a slice or a string, also of a named type; not a receiver, an unnamed, blank or variadic parameter, or the error of `cant`) and that no valid clause names is a line, at the name of the parameter or at the name or type of the result. A clause that is wrong decides nothing, so its slot is on the list too. Here only `src` is decided:

```vare
package buffer

// vet:borrow src
func CopyInto(dst []byte, src []byte) []byte {
	copy(dst, src)
	return dst
}
```

```text
$ varemara vet -checks missingownership ./buffer
buffer/buffer.vare:4:15: vet(missingownership): buffer.CopyInto parameter dst needs vet:borrow dst or vet:own dst
buffer/buffer.vare:4:39: vet(missingownership): buffer.CopyInto result 1 needs vet:result 1 own or vet:result 1 borrow <parameter>
```

The body copies into `dst` and gives it back: `dst` is borrowed and the result is a view of it. With the two lines that say so, the audit is clean (exit code 0), and `ownership` holds the body and its callers to them:

```vare
package buffer

// vet:borrow dst
// vet:borrow src
// vet:result 1 borrow dst
func CopyInto(dst []byte, src []byte) []byte {
	copy(dst, src)
	return dst
}
```

```text
$ varemara vet -checks missingownership ./buffer
$ echo $?
0
```

Decide each slot after reading the body, never from the name of the function, and never write a clause to make the list shorter. A result that is a view of the receiver (`Builder.String`) has no clause in this version; a line `//vare:vet-ignore missingownership <reason>` at the end of its line takes it off the list, and decides nothing. In the library 9,000 of 12,000 slots are declared; `varemara vet -checks missingownership std/...` lists the others, and `docs/STD_AUDIT.md` says why each group has no clause: for those the documentation of the function says whose the memory is (the variable of `flag.Int` is the flag set's, `bytes.Buffer.Bytes` is a view of the buffer).

**Which tool finds which mistake.** The tools of memory see different things, and none sees everything. A test with `-mem-history N` names the operations that were wrong when they ran, and `-sanitize` stops a read of freed memory where it happens; they find a mistake of the library or of the compiler as well as yours, but only on the paths that the tests take. `varemara vet` reads code that has not run, but only the code: a mistake of the compiler, or of what a test asserts, is not in your source. Of the six memory mistakes that the project itself made and fixed, the runtime tools found all six; `vet` finds two of their shapes, and only where a contract says who owns the block (a call that fails and leaves a block, a view used after its block was freed). What it does not follow: the blocks that a block holds (a field, an element, an entry of a map), memory that a growth of a dynamic array or a map gives back, and a block of `new` kept anywhere it cannot see. The table, with the test of each claim, is in `docs/implemented-proofs/59.5-evidence.txt`.

```vare
package main

// vet:borrow data
func Inspect(data []byte) int { return len(data) }

// vet:own data
func Destroy(data []byte) { free(data) }

// vet:result 1 own
func Create() []byte { return make([]byte, 100) }

// vet:borrow data
// vet:result 1 borrow data
func Tail(data []byte) []byte { return data[1:] }

func main() {
	data := Create()
	println(Inspect(data), len(Tail(data)))
	Destroy(data)
}
```

With `// vet:borrow buf` in place of the first line of a contract, the check says:

```text
$ varemara vet .
main.vare:3:1: vet(ownership): vet:borrow buf: Inspect has no parameter buf
```
`varemara test dir/...` tests every package below a directory.

**A test file of another package**, as in Go, says `package x_test` in the directory of the package `x`. Those files are a package of their own, which imports `x`, sees what it exports, and may import a package that imports `x`. It is how a test uses such a package, and how a package that `testing` itself imports has tests beside its code. The tests of `x` run first; the ledger asks for the tags of `x`, and a test of either package marks them. A test file of `package x` may export a name for these tests.

<!-- vare
package stack

type Stack struct{ items [dynamic]int }

func (s *Stack) Push(v int) { s.items = append(s.items, v) }

func (s *Stack) Len() int { return len(s.items) }

func (s *Stack) Free() { free(s.items) }
-->
```vare,outer
// stack_test.vare, beside stack.vare
package stack_test

import (
	"example.org/kit/stack"
	"testing"
)

func TestPush(t *testing.T) {
	var s stack.Stack
	defer s.Free()
	s.Push(1)
	if got := s.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}
```

**A benchmark** is Go's too, and `varemara test -bench IndexByte` prints Go's lines. It is built through C with the optimizer, which leaves out what nobody reads: give the result to `unsafe.Store`.

```vare
import "unsafe"

var sink int

func sum(list []int) int {
	total := 0
	for _, v := range list {
		total += v
	}
	return total
}

func BenchmarkSum(b *testing.B) {
	list := make([]int, 1000)
	defer free(list)
	b.SetBytes(8000)
	b.ResetTimer()
	for range b.N {
		unsafe.Store(&sink, sum(list))
	}
}
```

## 13. The library

A package has the name, the functions and the behaviour that it has in Go, with three rules for what is different:

- **A function that returns new memory** has an allocator as its last parameter, and the caller frees the result: `strings.ToUpper(s)`, `strings.ToUpper(s, context.temp)`. The comment of such a function says "Allocates". One that has no allocator, such as `strings.TrimSpace(s)`, returns a part of its argument, which is not freed.
- **A function that returned an `error`** is a cant function, and Go's error values are tags: `os.ReadFile(name)` fails with `os.OpenFile.NotExist` where Go has `fs.ErrNotExist`, and `io.EOF` is the tag `EOF` of whatever `Read` came to its end, `err.Tag == io.Reader.Read.EOF` when `err` is not nil.
- **A type that owns memory** has `Free`: `strings.Builder`, `bytes.Buffer`, `bufio.Reader`, `flag.FlagSet`, `rand.Rand`.

```vare
func count(text string) int cant {
	r := strings.NewReader(text) // a value: its address is the io.Reader
	in := bufio.NewScanner(&r)
	defer in.Free()
	words := 0
	in.Split(bufio.ScanWords)
	for in.Scan() {
		words++
	}
	fail in.Err()
	return words
}
```

**Expressions, files in other forms, and processes** are there as in Go: `regexp`, `compress/flate`, `gzip`, `zlib`, `bzip2` and `lzw`, `archive/tar` and `archive/zip`, `encoding/csv`, `io/fs`, `os/exec`, `text/tabwriter`, and `math/big` with `Int` and `Rat`.

```vare
func versions(text string) {
	re := regexp.MustCompile(`(\w+) v(\d+)\.(\d+)`)
	defer re.Free()
	found := re.FindAllStringSubmatch(text, -1)
	defer free(found) // one block; the texts in it are parts of text
	for _, m := range found {
		fmt.Println(m[1], "has the version", m[2])
	}
}

func main() {
	versions("flate v1.2, tar v2.0")
}
```
```output
flate has the version 1
tar has the version 2
```

**A process that fails** is the tag `Exit` of the method that waited for it, and its metadata is what the process said about itself.

```vare
func show(file string) {
	cat := exec.Command("cat", file)
	defer cat.Free()
	out, err := cat.Output()
	switch err {
	case nil:
		fmt.Printf("%s", out)
		free(out)
	case exec.Cmd.Output.Exit:
		code, _ := err.Int("code")
		fmt.Println("cat ended with", code)
	default:
		fmt.Println(err.Route())
	}
}

func main() {
	show("/there/is/no/such/file")
}
```
```output
cat ended with 1
```

**JSON** reads and writes any value that a program declares, without a description of it. A type that wants another form has the methods `MarshalJSON` and `UnmarshalJSON`, with Go's names and an allocator as their last parameter, and what they can't do comes out of `json.Marshal` with its route. `json.Free` gives back what `json.Unmarshal` took for a value.

**Reflection** looks into a type: `reflect.TypeOf(x)` is a `Type`, as in Go, with its kind, its name, its size, the fields of a struct with their tags and the methods of a type. Two types are equal when they are the same type, so a `Type` is a key of a map. The types that only Varemara has are kinds behind Go's: `reflect.Dynamic`, `reflect.CantFunc`, `reflect.Vector`, `reflect.Mask`, `reflect.Error`, `reflect.Tag`, `reflect.Route` and `reflect.Place`. `Field(i)` makes the index of the field, which the caller frees (`free(f.Index)`, as for every function that makes memory); a tag read with `Get` is a part of the tag unless it has an escape. A program that imports `reflect` carries the descriptions that it reads (its types, their methods and tags), and one that does not is as big as it was. No function makes a type while the program runs: `PointerTo` gives the pointer to a type that the program has, and `SliceOf`, `StructOf` and `FuncOf` are not there. A `Value` is a view of a value: it owns nothing, and a map entry that it looks at is good until the map changes. `ValueOf(x).Interface()` is the one function that must copy, since an interface that is kept holds the address of a value, and the copy of a local variable would be gone: it takes an allocator, and `reflect.FreeInterface(i)` gives the copy back (a pointer, a map and a value of no bytes need none). A field that is not exported is read, not handed out (`CanInterface`, as in Go), a mistake is a panic with Go's text, and the entries of a map come in the order in which their keys were added. **Setting and making** are Go's too: `v.Set`, `SetInt`, `SetString` and the others write through a `Value` that `CanSet` (the one that `ValueOf(&x).Elem()` and its fields are, but not a field that is not exported), `SetMapIndex` adds, replaces and deletes entries through the allocator that the map holds, `Copy`, `Convert`, `DeepEqual` and `Swapper` are there, and so are `New`, `Zero`, `MakeSlice`, `MakeMap` and `Append`, which make memory: they take the allocator last (`Append` takes `context.allocator`, and `AppendIn` takes one first), and `reflect.Free(v)` gives back the block that the function made for a `Value`, `reflect.FreeData(v)` the elements of a slice that it made. `Swapper` returns a function that `free` gives back. The conversions of `Convert` are those of the language (a string does not convert to a slice), and a pointer to a pointer to a pointer has no type to make: `New` of a pointer to a pointer is a panic.

```vare
type Config struct {
	Host string `env:"HOST"`
	Port int    `env:"PORT"`
}

func main() {
	t := reflect.TypeOf(Config{})
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Println(f.Name, f.Tag.Get("env"), f.Type.Kind())
		free(f.Index)
	}
	counter := reflect.TypeOf(&strings.Builder{})
	fmt.Println(counter.Elem().Name(), counter.Implements(reflect.TypeFor[io.Writer]()))
}
```
```output
Host HOST string
Port PORT int
Builder true
```

```vare
type Account struct {
	Name    string `env:"NAME"`
	Balance int    `env:"BALANCE"`
	secret  string
}

func main() {
	v := reflect.ValueOf(Account{"ada", 42, "x"})
	for i := range v.NumField() {
		f := v.Type().Field(i)
		fmt.Println(f.Name, v.Field(i).Kind(), v.Field(i).CanInterface())
		free(f.Index)
	}
	i := v.Field(1).Interface() // a copy of the int, from context.allocator
	fmt.Println(i.(int) + 1)
	reflect.FreeInterface(i)

	m := map[string]int{"b": 2, "a": 1} // the program's own map: a Value of it owns nothing
	it := reflect.ValueOf(m).MapRange()
	for it.Next() {
		fmt.Println(it.Key().String(), it.Value().Int())
	}
	free(m)
}
```
```output
Name string true
Balance int true
secret string false
43
b 2
a 1
```

```vare
type Settings struct {
	Name  string
	Level int
	Tags  []string
	note  string
}

func main() {
	var s Settings
	v := reflect.ValueOf(&s).Elem() // the variable itself: its fields can be set
	v.Field(0).SetString("ada")
	v.Field(1).SetInt(3)
	fmt.Println(v.Field(2).CanSet(), v.Field(3).CanSet())

	tags := reflect.Append(v.Field(2), reflect.ValueOf("x"), reflect.ValueOf("y"))
	v.Field(2).Set(tags)
	reflect.Free(tags) // the header that Append made; s.Tags has its own
	fmt.Println(s.Name, s.Level, s.Tags)
	free(s.Tags)

	m := reflect.MakeMap(reflect.TypeOf(map[string]int{}))
	m.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(1))
	fmt.Println(m.Len(), m.MapIndex(reflect.ValueOf("a")).Int())
	reflect.Free(m)

	a, b := Settings{Name: "x", Level: 1}, Settings{Name: "x", Level: 1}
	fmt.Println(reflect.DeepEqual(a, b))
}
```
```output
true false
ada 3 [x y]
1 1
true
```

`Call` calls a function or a method by its `Value`, as in Go, and takes the allocator last, because its results are new memory. `FreeResults` gives them back. The error of a function that can fail (`cant`) is the error of `Call`, with its own route. A mistake of the call (too few arguments, a value of another type, a function that is `nil`) is a panic with Go's text.

```vare
type Counter struct{ n int }

func (c Counter) Add(k int) int { return c.n + k }

func add(a, b int) int { return a + b }

func main() {
	args := []reflect.Value{reflect.ValueOf(2), reflect.ValueOf(3)}
	out, err := reflect.ValueOf(add).Call(args)
	if err != nil {
		panic("call failed")
	}
	fmt.Println(out[0].Int())
	reflect.FreeResults(out)

	m := reflect.ValueOf(Counter{10}).MethodByName("Add") // a Value of type func(int) int
	out, err = m.Call(args[:1])
	if err != nil {
		panic("call failed")
	}
	fmt.Println(m.Type(), out[0].Int())
	reflect.FreeResults(out)
}
```
```output
5
func(int) int 12
```

A method value of `Method` and `MethodByName` (and the `Func` of a `Method`) can be called and its type read, but it has no `Interface()` and it cannot be set, put into a map or a slice, converted or passed as a function value (each is a panic that says so): nothing makes a function while the program runs. A program that calls through `reflect` keeps every exported method of the types that it puts into an interface, as in Go.

**When not to reach for `reflect`.** Reflection is the last tool, not the first, and in this language it costs more than in Go.

- **Bytes.** A program that does not import `reflect` carries none of it. One that does carries the description of every type that it puts into an interface, with the names and types of their methods, the tags of their fields and the parameters of their function types, and the code of `reflect` that it reaches. Measured natively in 0.7: a small program that prints with `fmt` is 336,920 bytes, 624,408 when it asks for the type of a value (+85%) and 753,184 when it also calls a method by its name, which keeps every exported method of the types that it holds (+124%); `23.1-slog` goes from 861,976 to 1,416,408 bytes (+64%), `20.9-mime` from 932,088 to 1,315,040 (+41%), `21.12-x509` from 2,652,464 to 3,312,032 (+25%) and `examples/http` from 4,935,952 to 6,699,152 (+36%), with one call of `reflect.TypeOf`; `PointerTo`, `Addr`, `New` and `NewAt` add 8% to 11% more. A program of a kernel or a small device cannot afford it.
- **Ownership.** A `Value` is a view that owns nothing, and what `reflect` makes belongs to whoever asked: `Interface()` of a number is a copy that `reflect.FreeInterface` gives back, `New`, `Zero`, `MakeSlice`, `MakeMap`, `Append` and `Convert` make a block that `reflect.Free` gives back (the elements of a slice, `reflect.FreeData`), `Call` makes its results, a block for each that has bytes, a pointer or a map too, and never gives back what they point to (`reflect.FreeResults`), and `Field` makes an index (`free(f.Index)`). Go has a collector and none of this is written there. A test that forgets one fails.
- **The allocator.** Each of those functions takes the allocator as its last parameter, and the values that you put into a map or a struct through `Set` hold what the allocator gave them: pass an arena and free it once, as `testing/quick` does for the values of one iteration.
- **Panics, and no `recover`.** A wrong `Kind` (`Int` of a string), a `Set` of what cannot be set, a call with the wrong arguments and an index past the end are a panic with Go's text, and a panic ends the program. In Go a program that reads values it does not know `recover`s and goes on; here the program must ask first (`Kind`, `CanSet`, `IsValid`, `NumIn`) and a mistake of the program is fatal.
- **Nothing is checked when you compile.** `MethodByName("Aera")` and a tag that is misspelt are found when the program runs, if they are found at all. A call through `reflect` has no `cant` list of its own: the error that comes out is the callee's, and `varemara cant` cannot draw what it does not know.
- **What the language gives you instead.** An interface (`Area() int`) and a type parameter check the call when the program is compiled and cost nothing at run time; a `switch x := v.(type)` covers the types that a function knows; code that is written by a program (a generator that writes the methods of a type) is read by a person and can be tested. `fmt` and `encoding/json` read the shape of your type without your writing `reflect`. Reach for `reflect` when the types are not known where the code is written: a decoder, a template, a test helper such as `testing/quick`, a plug-in table of functions.
- **The safety profile.** A program that asks for the safety profile ([section 22](#22-the-safety-profile)) does not call through `reflect`, since the compiler cannot know what is called: it refuses `Call` and `CallSlice` of a `Value` (rule SP-11).

```vare
type Area interface{ Area() int }

type Square struct{ Side int }

func (s Square) Area() int { return s.Side * s.Side }

type Rect struct{ W, H int }

func (r Rect) Area() int { return r.W * r.H }

// With reflect the name of the method is a string, nobody checks it before
// the program runs, and the results are memory that must be freed.
func areaByName(x any) int {
	out, err := reflect.ValueOf(x).MethodByName("Area").Call(nil)
	if err != nil {
		panic("call failed")
	}
	defer reflect.FreeResults(out)
	return int(out[0].Int())
}

// With an interface the compiler checks the call, and nothing is allocated.
func area(x Area) int { return x.Area() }

func main() {
	fmt.Println(areaByName(Square{3}), area(Square{3}))
	fmt.Println(areaByName(Rect{2, 5}), area(Rect{2, 5}))
}
```
```output
9 9
10 10
```

**Templates** (`text/template` and `text/template/parse`) are Go's: `Parse` reads a text with actions in `{{ }}`, `Execute` writes it with the fields, the methods and the functions that the actions name, found by `reflect` while the template runs. So a program that imports it carries what `reflect` carries (about 1.9 MB natively for the program below, against 0.34 MB for one that only prints), and a mistake in the name of a field or a method is an error of `Execute`, not of the compiler. What differs from Go:

- **The memory is one arena.** `template.New(name)` makes the template, the templates that are associated with it, their trees and the copies of their functions in an arena, and `tmpl.Free()` gives all of it back. An execution makes its own arena and destroys it before `Execute` returns; the functions and the methods that the template calls run with it as `context.allocator`, so they leave nothing. A function of the library whose last parameter is a `mem.Allocator` is used as it is (`strings.ToUpper`): the template leaves that argument out, and the call is given the allocator of the execution.
- **Errors are tags.** `Parse` fails with `Syntax`, `Execute` with `Exec`, and both carry `name`, `line` and `text` (Go's whole message) as metadata; an `Exec` that was caused by a function that failed also has `cause`, the tag of that function. An error of the writer is passed on as it is. There is no `recover`: a function that panics ends the program, and one that can fail is `cant`.
- **Deep templates are refused.** A template that nests control structures or parentheses more than 1000 deep, or that invokes itself more than 3000 levels, is an error and not a crash, as the stack of a thread is 8 MB.
- **Not there:** `range` over a channel and over a function. A map is ranged over in the order of its keys, as in Go.

```vare
package main

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

type Item struct {
	Name string
	Qty  int
}

// Total is found by its name, when the template runs.
func (i Item) Total(price int) int { return i.Qty * price }

type Order struct {
	Customer string
	Items    []Item
}

func main() {
	funcs := template.FuncMap{"upper": strings.ToUpper}
	defer free(funcs) // Funcs copies the functions: the map is the program's
	tmpl := template.New("order").Funcs(funcs)
	defer tmpl.Free() // before Parse: a Parse that fails returns no template
	_, err := tmpl.Parse(
		"Order for {{.Customer | upper}}\n{{range $i, $it := .Items}}{{$i}}: {{$it.Name}} x{{$it.Qty}} = {{$it.Total 3}}\n{{end}}")
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	order := Order{"ann", []Item{{"tea", 2}, {"jam", 5}}}
	if err := tmpl.Execute(os.Stdout, order); err != nil {
		text, _ := err.String("text")
		fmt.Println(text)
	}
	// A template that does not parse fails with the tag Syntax and says where.
	bad := template.New("bad")
	defer bad.Free()
	_, err = bad.Parse("{{if .X}}never closed")
	if err != nil {
		text, _ := err.String("text")
		fmt.Println(text)
	}
}
```
```output
Order for ANN
0: tea x2 = 6
1: jam x5 = 15
template: bad:1: unexpected EOF
```

**HTML templates** (`html/template`) are `text/template` that knows where an action is: in the text of a page, in an attribute, in a URL, in a `style` or in a `<script>`, and puts the escaper of that place into the action, the first time that the set is executed. The three `{{.}}` of `<a href="/by?name={{.}}" title="{{.}}">{{.}}</a>` are escaped three ways, so that a value cannot become markup or code. It is the package for every page. What differs from Go is what differs in `text/template`, and:

- **The set is one arena, and so is what escaping makes.** `template.New(name)` and `tmpl.Free()` as above; `Clone` makes a set of its own. A template that replaces another (`t.New(name)` for a name that exists) makes the old one empty and a part of the new set: its `Free` does nothing.
- **Parse first, execute after.** The first `Execute` escapes the set; `Parse`, `AddParseTree`, `ParseFiles`, `ParseGlob`, `ParseFS` and `Clone` fail with the tag `Executed` after it.
- **Escaping fails with a tag.** `Escape` has `code` (the number of `ErrAmbigContext`, `ErrBranchEnd`, `ErrEndContext` and the others, which are Go's constants), `name`, `line`, `description` and `text`; the error is kept, and every `Execute` of that template gives it again, before anything is written. `Incomplete` is a template without a body, `Undefined` a name that is not in the set.
- **Regular expressions are scans.** `html/template` does not link `regexp`. A program that has an HTML template is about 2.6 MB natively (`fmt.Println(42)`: 0.34 MB), and builds in about 2.4 s.

```vare
package main

import (
	"fmt"
	"html/template"
	"os"
)

func main() {
	tmpl := template.New("page")
	defer tmpl.Free()
	_, err := tmpl.Parse(`<a href="/by?name={{.}}" title="{{.}}" onclick="open({{.}})">{{.}}</a>` + "\n")
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	_ = tmpl.Execute(os.Stdout, `O'Neil <o@x.org>`)
	// A text that is no place for an action is an error, and the set stays unusable.
	bad := template.New("bad")
	defer bad.Free()
	_, _ = bad.Parse("<a href=\"{{.}}")
	err = bad.Execute(os.Stdout, "x")
	text, _ := err.String("text")
	fmt.Println(text)
}
```
```output
<a href="/by?name=O%27Neil%20%3co%40x.org%3e" title="O&#39;Neil &lt;o@x.org&gt;" onclick="open(&#34;O&#39;Neil \u003co@x.org\u003e&#34;)">O&#39;Neil &lt;o@x.org&gt;</a>
html/template:bad: ends in a non-text context: {stateURL delimDoubleQuote urlPartNone jsCtxRegexp [] attrURL elementNone <nil>}
```

**XML** (`encoding/xml`) is Go's package over `reflect`: `xml.Marshal` and `xml.Unmarshal` walk the fields of a struct by their tags (`xml:"name,attr"`, `xml:"a>b>c"`, `chardata`, `innerxml`, `comment`, `any`, `omitempty`), the embedded structs and pointers to them as Go's do, and the `Decoder` gives the tokens of a document one at a time, with the name spaces translated. What differs from Go is what differs in `encoding/json` and `text/template`, and:

- **A token is one block.** `d.Token()` returns the token in one block of the allocator that it is given (a start element has its name and its attributes inside it), and `xml.FreeToken(tok)` gives it back; the bytes of a `CharData`, a `Comment` and a `Directive` are the decoder's own and good until the next `Token`, as in Go, and `xml.CopyToken(tok)` is a copy of its own. `NewDecoder` and `NewEncoder` have a `Free`.
- **What `Unmarshal` stores is memory of the allocator**, and `xml.Free(&v)` gives all of it back (every string, slice and pointer in the fields that `Unmarshal` fills); `Marshal` returns one block, `free(out)`. A value is zero when it is unmarshaled into, or holds memory of that allocator.
- **Errors are tags.** Bad XML is `Syntax`, made in `Decoder.syntaxError`, with `msg` (Go's text) and `line`; the end of the input is `EOF`; a type that XML has no form for is `Unsupported`; two fields with one name at one depth are `TagPath`. A `MarshalXML` or an `UnmarshalXML` writes `cant`, and an `UnmarshalXML` is given the allocator as its last parameter.
- **A program that imports it is about 2 MB natively** (`fmt.Println(42)`: 0.34 MB), as one that has `text/template` is: `reflect` and the descriptions of its types are most of it.

```vare
package main

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type Meta struct {
	ID   int    `xml:"id,attr"`
	Lang string `xml:"lang,attr,omitempty"`
}

type Book struct {
	XMLName xml.Name `xml:"book"`
	Meta             // an embedded struct: its fields are fields of Book
	Title   string   `xml:"title"`
	Authors []string `xml:"authors>author"`
}

func main() {
	b := Book{Meta: Meta{ID: 7}, Title: "Tea & Jam", Authors: []string{"Ann", "Bo"}}
	out, err := xml.MarshalIndent(&b, "", " ")
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer free(out)
	fmt.Println(strings.FromBytes(out, context.temp))

	var back Book
	defer xml.Free(&back)
	if err := xml.Unmarshal(out, &back); err != nil {
		fmt.Println(err.Route())
		return
	}
	fmt.Println(back.ID, back.Title, back.Authors)

	// The tokens of a document, one at a time.
	r := strings.NewReader(`<a x="1"><b>t</b></a>`)
	d := xml.NewDecoder(&r)
	defer d.Free()
	for {
		tok, err := d.Token()
		if err != nil {
			fmt.Println("end:", err.HasRoute(xml.Decoder.Token.EOF))
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			fmt.Println("start", t.Name.Local, len(t.Attr))
		case xml.CharData:
			fmt.Println("text", strings.FromBytes(t, context.temp))
		case xml.EndElement:
			fmt.Println("end", t.Name.Local)
		}
		xml.FreeToken(tok)
	}

	// A document that is not well formed is a tag, with the line.
	var bad Book
	defer xml.Free(&bad)
	err = xml.Unmarshal(strings.Bytes("<book>\n<title>x</book>", context.temp), &bad)
	msg, _ := err.String("msg")
	line, _ := err.Int("line")
	fmt.Println(msg, line)
}
```
```output
<book id="7">
 <title>Tea &amp; Jam</title>
 <authors>
  <author>Ann</author>
  <author>Bo</author>
 </authors>
</book>
7 Tea & Jam [Ann Bo]
start a 1
start b 0
text t
end b
end a
end: true
element <title> closed by </book> 2
```

**Images** (`image`, `image/color`, `image/color/palette`, `image/draw`) are Go's packages, with their pixels owned: `image.NewRGBA(r)` and the other `New` functions make the image and its `Pix`, and `m.Free()` gives both back (an image that you write as a literal owns nothing, and its `Free` does nothing). The image that `SubImage` returns shares the pixels of its parent; its `Free` does nothing, its block is given back as any block is (`free(sub)`), and it must not be used after the parent's `Free`. A color is an interface, and an interface holds a pointer, so a function that gives a color gives a block of an allocator: `m.At(x, y)` and `model.Convert(c)` are blocks that `color.Free(c)` gives back, and a loop over pixels uses `m.RGBAAt(x, y)`, `RGBA64At` and `SetRGBA`, which take nothing. A palette that a program builds owns its colors (`color.Copy`, `p.Free()`), and `palette.Plan9` and `palette.WebSafe` are data. `Opaque`, `draw.Draw` and the conversion of a `YCbCr` image have their rows done with vectors. A program that imports them is about 0.6 MB natively (`fmt.Println(42)`: 0.34 MB). The codecs `image/png`, `image/gif` and `image/jpeg` are Go's too and register themselves with `image.Decode`: a decoded image is made with the `New` function of its type, so `m.Free()` gives it back (a `*image.Paletted` that a decoder made gives its palette back too), `image.DecodeConfig` reads the size and the model first and `image.FreeConfig(cfg)` gives back the palette of what it read, a failure is a tag (`Format`, `Unsupported`, `UnexpectedEOF`) with the text in `msg`, and what the PNG and GIF encoders write is, byte for byte, what Go's write.

```vare
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

func main() {
	// An image owns its pixels: Free gives back the image and the pixels.
	m := image.NewRGBA(image.Rect(0, 0, 8, 4))
	defer m.Free()
	orange := image.NewUniform(color.RGBA{200, 100, 0, 255})
	defer orange.Free()
	draw.Draw(m, m.Bounds(), orange, image.Point{}, draw.Src)

	// A sub-image shares the pixels, and its Free does nothing: its block is
	// freed as any block is.
	sub := m.SubImage(image.Rect(2, 1, 6, 3)).(*image.RGBA)
	defer free(sub)
	sub.SetRGBA(2, 1, color.RGBA{0, 0, 255, 255})
	fmt.Println(m.RGBAAt(2, 1), m.RGBAAt(1, 1), sub.Opaque())

	// An interface holds a pointer, so At gives a color that is a block.
	c := m.At(0, 0)
	defer color.Free(c)
	r, g, b, a := c.RGBA()
	fmt.Println(r>>8, g>>8, b>>8, a>>8)

	// A palette of a program owns its colors.
	p := make(color.Palette, 2)
	defer p.Free()
	p[0] = color.Copy(color.RGBA{0, 0, 0, 255})
	p[1] = color.Copy(color.RGBA{255, 255, 255, 255})
	g8 := image.NewGray(image.Rect(0, 0, 4, 1))
	defer g8.Free()
	g8.SetGray(1, 0, color.Gray{200})
	pm := image.NewPaletted(g8.Bounds(), p)
	defer pm.Free()
	draw.FloydSteinberg.Draw(pm, pm.Bounds(), g8, image.Point{})
	fmt.Println(pm.Pix)
}
```
```output
{0 0 255 255} {200 100 0 255} true
200 100 0 255
[0 1 0 0]
```

```vare
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
)

func main() {
	m := image.NewRGBA(image.Rect(0, 0, 32, 16))
	defer m.Free()
	for y := 0; y < 16; y++ {
		for x := 0; x < 32; x++ {
			m.SetRGBA(x, y, color.RGBA{uint8(x * 8), uint8(y * 16), 128, 255})
		}
	}

	// Every encoder writes to a writer; the bytes are Go's.
	var p, g, j bytes.Buffer
	defer p.Free()
	defer g.Free()
	defer j.Free()
	_ = png.Encode(&p, m)
	_ = gif.Encode(&g, m, nil)
	_ = jpeg.Encode(&j, m, &jpeg.Options{Quality: 90})

	// image.Decode finds the format from the first bytes; the image is the caller's.
	for _, b := range []*bytes.Buffer{&p, &g, &j} {
		r := bytes.NewReader(b.Bytes())
		cfg, name, err := image.DecodeConfig(&r)
		if err != nil {
			fmt.Println(err.Route())
			return
		}
		image.FreeConfig(cfg) // gives back the palette of a GIF or a paletted PNG
		r = bytes.NewReader(b.Bytes())
		img, _, err := image.Decode(&r)
		if err != nil {
			fmt.Println(err.Route())
			return
		}
		fmt.Println(name, cfg.Width, cfg.Height, img.Bounds())
		img.(interface{ Free() }).Free() // WRONG would be: leaving it to nobody
	}

	// A file that is cut is a tag, not an image.
	r := bytes.NewReader(p.Bytes()[:40])
	if _, err := png.Decode(&r); err != nil {
		fmt.Println(err.HasRoute(png.Decode.UnexpectedEOF))
	}
}
```
```output
png 32 16 (0,0)-(32,16)
gif 32 16 (0,0)-(32,16)
jpeg 32 16 (0,0)-(32,16)
true
```

`image/gif` reads and writes GIF images, still and animated. `gif.Decode(r)` gives the first frame as an `image.Image` that owns its pixels and its palette: one `Free` of the `*image.Paletted` gives back all. `gif.DecodeAll(r)` gives a `*gif.GIF` that owns its frames, its palettes, the arrays `Image`, `Delay` and `Disposal` and the global color table of `Config`: `g.Free()` gives back all of it, and the frames must not be used after it, nor freed one by one (the frames that share the global color table do not own it). A `GIF` that a program writes as a literal owns nothing. `gif.DecodeConfig(r)` gives the size and a `*color.Palette` that `image.FreeConfig(cfg)` gives back. `Encode` and `EncodeAll` write what Go writes, byte for byte. The decoders make a frame of more than 65536 pixels as the data fills it, so that a header cannot ask for 4 GB with 70 bytes; call `DecodeConfig` first all the same.

```vare
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
)

func main() {
	m := image.NewPaletted(image.Rect(0, 0, 8, 4), color.Palette(palette.WebSafe))
	defer m.Free()
	m.SetColorIndex(1, 1, 5)
	var b bytes.Buffer
	defer b.Free()
	if err := gif.Encode(&b, m, nil); err != nil {
		fmt.Println(err.Route())
		return
	}
	// A GIF owns its frames, their palettes and its global color table:
	// Free of the GIF gives all of them back. WRONG would be: g.Image[0].Free()
	// for each frame (the palette that they share would be left), or using a
	// frame after g.Free().
	g, err := gif.DecodeAll(&b)
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer g.Free()
	fmt.Println(len(g.Image), g.Image[0].ColorIndexAt(1, 1), g.Config.Width, g.Image[0].Bounds())
}
```
```output
1 5 8 (0,0)-(8,4)
```

**A directory as a root** (`os.Root`) is Go's: `os.OpenRoot(dir)` returns a `Root` whose methods (`Open`, `OpenFile`, `Create`, `Mkdir`, `MkdirAll`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `Lstat`, `Readlink`, `Symlink`, `Link`, `ReadFile`, `WriteFile`, `Chmod`, `Chown`, `Chtimes`, `OpenRoot`, `FS`, ...) work below that directory and nothing else: a name with `..` or a link that leaves it fails with the tag `PathEscapes`, and every step of a name is made with a call that takes the descriptor of a directory (`openat`), as Go's algorithm does (a test cannot prove that no escape exists: the check is the port of Go's code and the tests of each of its branches). A `Root` owns a copy of its name, in memory of an allocator that `OpenRoot` takes (the default is `context.allocator`): `Close` it, and the name is `""` afterwards. A file that a `Root` opens has the name that the program gave, not Go's joined name. `os.RemoveAll` goes down one name at a time with the same calls, so the length of a path does not count, and `os.Getwd` walks up through `..` for a path that the system refuses as too long. A tree is as deep as the limit of open descriptors allows (1024 as a rule), since a descriptor stays open for each level that `RemoveAll` is in. This is Linux; `std/os/PORT.md` has the rest.

**Signals** (`os/signal`, on Linux) are Go's `Notify`, `Stop`, `Reset`, `Ignore` and `Ignored`, with a channel that is a `*sync.Chan[os.Signal]` and the numbers of the signals as constants of `os` (`os.SIGHUP`, `os.SIGUSR1`, `os.Interrupt`, ...). A signal is sent to a channel without waiting, so a channel that is full drops it: give it room (`sync.NewChan[os.Signal](1)` for one signal). `Stop` before `Free`: the library keeps the channel until then. `signal.NotifyCancel(signals...)` takes the place of `NotifyContext`: it returns a `*Stopper` whose token (`stop.Token()`) a signal cancels, which a function puts into `context.cancel` as the token of any `cancel.Source`; `stop.Stop()` ends the watching and frees it. A Varemara program has the system's action for a signal that nobody asked for (`SIGUSR1` ends it, where Go ignores it), and the signal handler of the library does nothing but note the signal for a thread that the first `Notify` starts.

```vare
package main

import (
	"cancel"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"
)

func work() cant {
	for i := 0; i < 1000; i++ {
		try cancel.Check()
		time.Sleep(time.Millisecond)
	}
}

func main() {
	p := os.FindProcess(os.Getpid())

	// A channel of room for one signal; Stop first, then Free (the defers run backwards).
	c := sync.NewChan[os.Signal](1)
	defer c.Free()
	signal.Notify(c, os.SIGUSR1)
	defer signal.Stop(c)
	if err := p.Signal(os.SIGUSR1); err != nil {
		fmt.Println(err.Route())
		return
	}
	s, _ := c.Recv()
	fmt.Println("got", s.String())

	// A signal that cancels what a function calls.
	stop := signal.NotifyCancel(os.SIGUSR2)
	defer stop.Stop()
	context.cancel = stop.Token()
	if err := p.Signal(os.SIGUSR2); err != nil {
		fmt.Println(err.Route())
		return
	}
	err := work()
	fmt.Println(err.Tag == cancel.Check.Cancelled, stop.Signal().String())
}
```
```output
got user defined signal 1
true user defined signal 2
```

**The network, cryptography, TLS and HTTP** are there as in Go: `net`, `net/url`, the packages under `crypto`, `crypto/tls` with TLS 1.3 and 1.2, and `net/http` with a client and a server of HTTP/1.1 (and of HTTP/2, below). A server calls its handlers on threads of its own, so what they change has a lock. A response and a server have `Free`. [`examples/http`](../examples/http) is a server with its client, and the tests of both.

```vare
func hello(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Fprintln(w, "hello,", r.PathValue("name"))
}

func main() {
	mux := http.NewServeMux()
	defer mux.Free()
	mux.HandleFunc("GET /hello/{name}", hello)
	// A server with TLS on the loopback address, and a client that trusts it.
	ts := httptest.NewTLSServer(mux)
	defer ts.Free()
	res, err := ts.Client().Get(strings.Concat(context.temp, ts.URL, "/hello/ann"))
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer res.Free()
	_, _ = io.Copy(os.Stdout, res.Body)
}
```
```output
hello, ann
```

### Waiting for a worker on Linux

Give the owner a `syscall.NewWake()` and let workers use its address. Each
worker puts its result in a synchronized queue before calling `Signal`. The
owner passes a slice of `syscall.PollEntry` to `syscall.Poll`. Include the
platform descriptor and `int32(w.Descriptor())`, both with `Events` set to
`syscall.POLLIN`. The timeout is in milliseconds. Zero checks immediately.
Inspect every `Revents` field, including hangups and errors.

On a wake, call `Drain` before emptying the queue. One wake can cover many
results. A signal posted before waiting remains observable. Stop workers
and waiters before closing the wake source. The platform descriptor stays
with its original owner.

[The event example](../testdata/run/74.6-events/main.vare) receives a
file descriptor over a Unix socket. The sender keeps its file until the
send completes. The receiver closes its copy after `syscall.Mmap`, uses the
shared bytes and calls `syscall.Munmap` once on the complete slice.

### Moving a blocking call off the event loop

Keep a synchronous call if its inputs are in memory and its callbacks
cannot wait. For a socket choose an operation on `io/async.Loop`. For
a decoder over a pipe, give `Pool.Consume` the reader and decoding
function. For a custom blocking function use `Pool.Submit`. Collect
the completion with `Wait` or `Poll` and call `Check` once before
reusing storage. Cancellation can arrive while a worker still has
your buffer. The [adapter index](../std/ASYNC.md#choosing-a-path)
lists examples by family, including SQL, files, subprocesses and
browser events.

### Asynchronous HTTP

Set `Server.Async` before serving to share a fixed number of threads
across HTTP/1 connections. Use `ListenAndServeTLS` or `ServeTLS` for
HTTPS. The TLS listener advertises HTTP/1.1 and supplies `Request.TLS`
to the same mux. Certificate callbacks run on a bounded worker pool.
To offer HTTP/2, set `Server.Protocols` to an `http.Protocols` with
`SetHTTP2(true)`. Add `SetHTTP1(true)` to support both on TLS. On a
plain TCP listener, `SetUnencryptedHTTP2(true)` accepts clients that
start with the HTTP/2 preface. A test server can set `EnableHTTP2`
before `StartTLS`.

Pass the same handler to an unstarted test server and set its
`Config.Async` before `StartTLS`. Its `Client()` trusts the test certificate.
See [examples/http](../examples/http). Standard TCP and TLS listeners
use loop-driven admission. Custom listeners implement `http.AsyncListener`.
Return the underlying TCP listener from `AsyncTCP` for direct admission,
or nil to run one blocking `Accept` on the serving thread. Return TCP
connections and make sure `Close` interrupts admission. Handshakes count
toward the server-wide connection limit.

```vare
func greet(w http.ResponseWriter, r *http.Request) cant UnknownName {
	if r.PathValue("name") != "ann" {
		fail UnknownName("not in the directory")
	}
	_, _ = fmt.Fprintln(w, "hello, ann")
}

func main() {
	mux := http.NewServeMux()
	defer mux.Free()
	mux.HandleCant("GET /hello/{name}", greet)
	ts := httptest.NewUnstartedServer(mux)
	defer ts.Free()
	ts.Config.Async = &http.AsyncConfig{Workers: 2, HandlerWorkers: 8, MaxBodyBytes: 1 << 20}
	ts.Config.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		if err.HasRoute(greet.UnknownName) {
			http.Error(w, "unknown name", http.StatusNotFound)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	ts.Start()
	res, err := ts.Client().Get(strings.Concat(context.temp, ts.URL, "/hello/bob"))
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer res.Free()
	fmt.Print(res.StatusCode, " ")
	_, _ = io.Copy(os.Stdout, res.Body)
}
```
```output
404 unknown name
```

`HandleCant` leaves failures to the server. The hook borrows the error for one
call. Without a hook the client gets a generic 500. Once a final response is
committed the server aborts that response on failure. Do fallible work before
writing a status or body when you need the hook.

Start with one I/O loop (the default) and size `HandlerWorkers` for concurrent
blocking work. It defaults to one handler per loop. Idle keep-alives take a
connection slot but no handler. `MaxConns` covers the whole server. When all
handlers are busy the queue holds `MaxQueuedRequests` additional requests
(default one per handler), then the server sends 503. Check `AsyncStats()`
before raising limits. Set `MaxBodyBytes` because zero leaves worker
uploads unlimited. By default the server buffers the request before dispatch.
Set `BodyWindow` to a positive byte count to let a worker read an upload
as it arrives. Read through EOF for trailers and connection reuse. Closing
the body interrupts a pending read. For inline streaming implement
`http.AsyncBodyHandler` on the server handler. Its `ConsumeBody` method
borrows one piece until it returns. The server calls `ServeHTTP` at EOF. A slow client can stall a handler
when the staging buffer fills (`MaxResponseBytes`, default 64 KiB).

Use `Inline: true` only for short handlers that never block. Leave both
handler and queue counts zero. The default limits are 1 MiB of request body
and 64 KiB of response body. An excessive write fails with `ResponseTooLarge`.
On a worker, use ResponseController to set deadlines, enable full duplex
and flush a reply while the upload continues. Set BodyWindow for early reads.
On the loop, use [ContinueResponse](../examples/http/events.vare) to send
events. Each Next runs after the previous part flushes and its delay expires.
Keep requests and writers within each call. Free owned state in Release. Use `Shutdown` to drain or `Close` to interrupt,
then `Free` to join workers and release storage.

An inline HTTP/1 handler can [join several requests](../examples/http/outbound.vare).
Make a shared client and a bounded pool once. Pass them to
`http.ContinueRequests` before writing anything, then return. The callback
runs on the loop with the replies in input order. For a large response use
`http.ForwardResponse`. It waits for each downstream write on a pool worker.
Free the requests yourself only if registration fails.

For HTTP/1 upgrades and CONNECT, a worker calls ResponseController.Hijack.
Process buffered bytes before leaving the handler. On an inline server,
call http.Takeover before writing. When it succeeds, give the Tunnel to
the new loop and return. Consume Tunnel.Buffered before transport reads.
Tunnel.Adopt returns the TCP handle or the TLS adapter. Free the tunnel
and close the adopted stream separately. See [handoff](../std/net/http/PORT.md#http1-takeover).

On HTTP/2, use a worker for CONNECT. Write status 200 and flush with
a ResponseController before reading from the request body. Write tunnel
bytes to the response and flush when the peer needs them. Return to end
that stream. The loop retains the connection and keeps serving its other
streams. Reserve a worker per active tunnel plus capacity for other work.
Inline mode refuses open CONNECT streams. Shutdown sends GOAWAY and
drains admitted streams. Close interrupts them.

The loop uses io_uring or epoll on Linux, epoll on Android, kqueue on Apple
systems and IOCP on Windows. WASI lacks TCP support. See the [release notes](RELEASES.md)
for systems tested and [the example](../examples/http) for both modes.

### Cookies and HTTP/2

**A cookie jar** is `net/http/cookiejar`: `cookiejar.New(options)` returns a `*Jar` that a `Client` has as its `Jar`, safe for several threads, which keeps the cookies of every response and sends them with every request, also on a redirect. It owns what it keeps: the entries are blocks of the allocator that `New` was given (the last parameter, `context.allocator` without one), `SetCookies` takes its memory from there and not from the thread's, and `jar.Free()` gives back all of it. `jar.Cookies(u)` returns one block that the caller frees with `free(list)` (or `free(list, a)`), with copies of the names and the values: the list is good when the jar changes. `New` has no error. A public suffix list (`Options.PublicSuffixList`, an interface of `PublicSuffix` and `String`) says which domains a server may not set a cookie for; the package that Go has for it, `golang.org/x/net/publicsuffix`, is not here, and without a list a server for `foo.co.uk` can set a cookie for `bar.co.uk`. A list that the jar keeps is passed as a pointer to a value that lives as long as the jar.

```vare
func visit(w http.ResponseWriter, r *http.Request) {
	n := 0
	if c, err := r.Cookie("visits"); err == nil {
		for _, d := range c.Value {
			n = n*10 + int(d-'0')
		}
		free(c)
	}
	http.SetCookie(w, &http.Cookie{Name: "visits", Value: strconv.Itoa(n+1, context.temp), Path: "/"})
	_, _ = fmt.Fprintln(w, "visit", n+1)
}

func main() {
	mux := http.NewServeMux()
	defer mux.Free()
	mux.HandleFunc("/", visit)
	ts := httptest.NewServer(mux)
	defer ts.Free()

	jar := cookiejar.New(nil)
	defer jar.Free()
	client := &http.Client{Jar: jar}
	for range 3 {
		res, err := client.Get(ts.URL)
		if err != nil {
			fmt.Println(err.Route())
			return
		}
		_, _ = io.Copy(os.Stdout, res.Body)
		res.Free()
	}

	u, err := url.Parse(ts.URL)
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer u.Free()
	cookies := jar.Cookies(u)
	defer free(cookies)
	for _, c := range cookies {
		fmt.Println(c.Name, c.Value)
	}
}
```
```output
visit 1
visit 2
visit 3
visits 3
```

**HTTP/2** is in `net/http`, as in Go: a server that serves TLS (`ServeTLS`, `ListenAndServeTLS`, an `httptest` server with `EnableHTTP2`) offers `h2` and `http/1.1` in the handshake, and a client of the `Transport` asks for `h2` first, so two programs that speak TLS speak HTTP/2 when both can, and `Response.Proto` is `HTTP/2.0`. Nothing in a handler changes: the same `Handler`, `Flusher`, trailers and `Pusher`. What differs is that a connection carries many requests at once, each answered by a thread of its own (at most `MaxConcurrentStreams`, 250, for a connection, which counts as one connection toward `MaxConns`), and that the memory of a request and its body is good until the handler returns. A server that wants HTTP/1.1 only sets `Protocols` (`SetHTTP1(true)`) or an empty `TLSNextProto`; the same fields of a `Transport` turn it off for a client, and `ForceAttemptHTTP2` turns it on when the program has its own `TLSClientConfig` or dialer. A program that imports `net/http` is about 1.1 MB larger for the code of HTTP/2 (it is linked by reachability, as everything is). The async server supports cleartext HTTP/2 with prior knowledge. HTTP/1 upgrade to h2c and HTTP/3 are unavailable. `Request.Trace`, a `*httptrace.ClientTrace`, is Varemara's place of the hooks that Go hangs on the context of a request.

```vare
func hello(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Fprintln(w, "you spoke", r.Proto)
}

func main() {
	ts := httptest.NewUnstartedServer(http.HandlerFunc(hello))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	defer ts.Free()

	res, err := ts.Client().Get(ts.URL)
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer res.Free()
	_, _ = io.Copy(os.Stdout, res.Body)
	fmt.Println(res.Proto)
}
```
```output
you spoke HTTP/2.0
HTTP/2.0
```

Each package has a `PORT.md` beside its source that lists what is different, function by function, and [`std/README.md`](../std/README.md) has the table of all of them.

## 14. Programs without an operating system

`varemara build -target freestanding/amd64` builds a kernel, or anything else that has no system below it: an object file that calls no C library and no system call. [`examples/kernel`](../examples/kernel) is a whole one, which starts in an emulator with one script.

There is no `main`. The program is entered through its functions with `//vare:export`, by its own boot code in an assembly file. Nobody passes them a context, so the first thing that such a function does is to set an allocator over memory that the program has from the start:

```vare
import "mem"
import "runtime"
import "unsafe"

var memory [64*4096 + 16]byte
var pool mem.Pool

//vare:export
func kmain() {
	pool = mem.NewPool(memory[:], 4096)
	context.allocator = pool.Allocator()
	context.temp = context.allocator
	if err := boot(); err != nil {
		say(string(err.Route()))
	}
}

func boot() cant NoDisk {
	fail NoDisk("there is no disk")
}

var text [1024]byte

// The panic handler: the runtime calls it when the program cannot go on. It
// never returns, and takes no memory: the compiler checks both.
//vare:panic
func onPanic(p *runtime.Panic) {
	n := p.Text(text[:])
	say(unsafe.String(&text[0], n))
	for {
	}
}

// say writes to the first serial port, through a function in assembly.
func say(text string) {
	for i := 0; i < len(text); i++ {
		outb(0x3f8, text[i])
	}
}

//vare:extern
func outb(port uint16, value uint8)
```

- **What is there:** the whole language, with routes and errors also before there is any memory (`fail` then gives an error with its tag, its message and one step), `fmt.Sprintf` and `fmt.Fprintf` to a writer of the program, `strings`, `sort`, `strconv`, `encoding/json`, and every package that needs no system.
- **What is not:** `os`, `time`, `log`, `flag`, `testing`, the heap (`mem.Heap`), `fmt.Println`, `print` and `println`. The compiler says so at the import or the call.
- **Variables** whose values are worked out when a program starts get them from `vr_init()`, which the boot code calls first. It runs the functions `init` of the packages too, each package behind the ones it imports.
- **Registers of a device** in memory are read and written with `unsafe.Load(p)` and `unsafe.Store(p, v)`, which no backend leaves out or moves. A table of the processor is a struct with `//vare:packed`.
- **Threads** work when the program supplies eight small functions, `vr_os_thread_start` and the others of [SPEC §13.1](SPEC.md). `thread.Start`, `Join`, channels and mutexes then are the ones of the library, and a route goes on over a thread as it does anywhere.
- **The output** is an object file for the kernel's own link step. With `-entry start -base 0x100000` the native backend writes the executable itself, with the sections `.boot` of the assembly files in front.

## 15. The two backends

On Linux x86-64 and macOS on Apple silicon, `build`, `run` and `test` write machine code themselves. A small program is built in about a tenth of a second, the next time in a hundredth, and no C compiler is needed unless the program uses C. The program that comes out is simple code, about as fast as C without an optimizer.

`-release` builds through C with the optimizer of gcc or clang: the program is several times as fast, and the build takes seconds. `-sanitize`, `-sanitize-threads`, `-cc`, `-strict-c` and `-backend c` go through C too. `-v` says which backend it was. A program does the same with both: the specification says what it does, and leaves to a C compiler nothing that it might do in its own way. [BENCHMARKS.md](BENCHMARKS.md) has the times.

For a hosted C release, `varemara build -release .` optimizes each source separately. Use `varemara build -release -lto .` to let the optimizer see across files. The compiler tests your linker and compiler first. An exported project makes that check when you run CMake. Apple targets use ThinLTO. This option recompiles eligible files even on an unchanged build and can use more memory.

Use LTO for executables and shared libraries. Leave it off for static libraries, strict or checked C, sanitizers and builds that need a stack report or a safety profile. CPU detection, crypto code, assembly and foreign inputs stay outside LTO.

A repeat build can reuse a native executable. On macOS the program cache is in `~/Library/Caches/varemara`, and elsewhere in `~/.cache/varemara`. Set `XDG_CACHE_HOME` to put it in `$XDG_CACHE_HOME/varemara`. Run `varemara dev cache clean` to clear it.

For an ordinary C build, try `varemara build -backend c -j 4 -timings -keep kept .`. Each selected source gets a C file. `-j` limits parallel compiler jobs, and `-timings` separates generation, lookup, compilation and linking. A file with no definitions remains readable in the tree and needs no object for a normal link. `-keep` is for inspecting the inputs. Use `transpile` for a project you can continue to build independently.

The compiler checks cached objects against their inputs, including headers and compiler options. An unchanged hosted application may reuse its checked list of objects and skip parsing. The linker still runs. `-no-cache` disables reuse, and `-cache local` puts the cache beside `vare.mod`. Cold builds can cost more on small projects. See the [measurements](C-PERFORMANCE.md).

### Editing an exported C project

Export from the directory containing `vare.mod`, or supply a package directory. The destination must be new or empty and its parent must exist. Here is a small example from the repository root.

```sh
varemara transpile -o out testdata/standalone/small
cd out
cmake -S . -B build
cmake --build build --parallel
./build/program
```

The program prints `42` on standard error. Open `main/value.c`, change `return 42;` to `return 73;`, repeat the build command and run the program again. The result is `73`. Apple’s GNU Make 3.81 compares timestamps in whole seconds. For scripts that edit and rebuild immediately, use a newer Make, Ninja or `cmake --build build --clean-first`.

You can send the exported directory to another machine before configuring it. You need CMake 3.20 or newer, Make or Ninja, a C11 compiler, the assembler, the target SDK and any external libraries listed in `README.md`. No network, Go installation, module cache or Varemara tools are needed. The `main/`, `deps/` and `std/` directories follow source paths. Look in `support/` for shared code, `sources.json` for the file map and flags, and `notices/` for licence information. Keep your changes in version control. Re-export to a fresh directory to compare changes.

Use `-tags`, `-cpu`, `-no-simd` and `-release` as for a C build. Add `-line` to point diagnostics at the original sources. Use `-lib static` or `-lib shared` to generate a library with `include/program.h`. Each export selects one hosted `-target`. Use `-min-os` for Apple deployment or `-android-api` for Android. Supply a matching CMake toolchain for cross builds. iOS accepts static libraries only. WebAssembly, freestanding programs and `-checked` are outside this command. `build -keep` retains compiler intermediates. Since 0.23.0-alpha.1, strict, checked, freestanding and WebAssembly builds also use one C file for each selected source.

To migrate a script, read the `generated` list from `varemara build -backend c -o app -keep kept -manifest build.json .`. Each path is relative to `kept`. The application files are under `main/`. Follow `support/` for the entry and shared headers. Use `varemara manifest check build.json` from the module root to verify a rebuild. A stack report combines the reports of the individual objects.

For a checked build use a fresh `-keep` directory. Keep `app.low` and `app.low.units` together and run `varecheck -lowered kept/app.low -c kept/project.json` with the same version. A change to an input requires another comparison. Earlier single-file evidence belongs to the compiler that produced it.

### Other systems

For asynchronous I/O, [check the selected path](../std/ASYNC.md#platforms-863) with `Loop.Path`. Use `syscall/js.EventLoop` for browser events.

Use `-target` to choose a system and processor. The default is the host. This table covers [SPEC §23.1](SPEC.md#231-targets). The last column records the focused checks for 0.19.0-alpha.1 on an Apple silicon Mac with Go 1.27.3, Xcode 27.3 and Apple clang 21.0.0.

| `-target` | Native backend | Through C, with | What is built | Mac check |
|---|---|---|---|---|
| `linux/amd64` | yes | gcc or clang with target headers and libraries | programs, libraries | built a native executable only |
| `linux/arm64` | yes | clang with `-sysroot` or a cross compiler | programs, libraries | built a native executable only |
| `android/arm64` | yes, with `-backend native` | NDK Clang | programs for `adb shell`, app libraries | built a native executable only |
| `android/amd64` | no | NDK Clang | programs for `adb shell`, app libraries | no NDK |
| `darwin/arm64` | yes | Apple clang | programs, libraries | ran on the Mac |
| `darwin/amd64` | no | Apple clang | programs, libraries | ran under Rosetta |
| `ios/arm64` | static library objects | Xcode, iPhoneOS SDK | static libraries, device builds | inspected Mach-O headers with `otool` |
| `ios-simulator/arm64` | static library objects | Xcode, iPhoneSimulator SDK | static libraries, programs | ran in the iOS 27.2 simulator |
| `linux/riscv64` | yes | clang with `-sysroot` or a cross compiler | programs, libraries | built a native executable only |
| `windows/amd64` | yes | MinGW-w64 or clang | programs, libraries | built a native executable only |
| `wasip1/wasm32` | no | clang and `wasm-ld` | [WebAssembly](#webassembly) module for a runtime such as Node.js | no `wasm-ld` |
| `js/wasm32` | no | clang and `wasm-ld` | module and loader for a web page | no `wasm-ld` |
| `freestanding/amd64` | yes | gcc or clang | [object files and executables](#14-programs-without-an-operating-system) | built the kernel only |

The `target-*` rows in `scripts/evidence.sh` use `TestTargetSmoke` for the hello program, `TestKernelBuild` and `TestKernel` for the kernel, and `TestWasm` and `TestPage` for the two modules. **Not shown** are runs on a physical phone, an Android emulator or any target without a runner here. A build alone leaves the execution check marked “not done”. Full validation is pending.

`varemara version -targets` lists all of them, with what builds each on this machine or what it would need.

**For Linux on arm64** `varemara build -target linux/arm64` needs the headers and the libraries of that system: `-sysroot <dir>`, or the variable `VAREMARA_SYSROOT_ARM64`, names their directory for clang, and `-cc aarch64-linux-gnu-gcc` names a cross compiler that knows them itself. `run` and `test` take `-target` too and start the program in the emulator `qemu-aarch64-static`, or through the command that `-exec "<command>"` names, which gets the path of the program and its arguments. With `-backend native` the compiler writes the program for arm64 by itself and needs none of this, but for a program that uses C and for `-lib`. It writes programs for Linux on RISC-V in the same way, `-target linux/riscv64 -backend native`, which run in `qemu-riscv64-static`, with signals, `reflect` and a CPU profile; for C and `-lib` it needs `-cc riscv64-linux-gnu-gcc`, or a sysroot in `VAREMARA_SYSROOT_RISCV64`. `gdb` reads the debug information of both processors, over the stub of the emulator (`qemu-riscv64-static -g <port> ./program`) or on the machine itself.

**For macOS** use `-target darwin/arm64` to build an Apple silicon executable on any host. On Apple silicon this is the default. The compiler writes and ad hoc signs it itself. Programs with C or frameworks, libraries and builds with `-layer libc` use Apple's clang on a Mac. Programs target macOS 12 and later by default. Use `-min-os 14.0` to require macOS 14 or later. `-target darwin/amd64` builds for a Mac with an Intel processor, and a Mac with an Apple processor runs it when Rosetta is installed. For a checked build on Apple silicon use `-backend c -checked`. The native validator reads Linux x86-64 executables only. A shared library is `libtally.dylib` there: the program that uses it says where it is, `clang main.c libtally.dylib -Wl,-rpath,<directory>`. `lipo -create -output libtally.a arm64/libtally.a amd64/libtally.a` makes one library for both processors, static or shared; the header is the same for the two.

**Sharing a model across hosts.** In the [headless counter](../examples/counter)
the count lives on the owner thread. A frame uses its own arena. Embed
the icon with `//vare:embed`, read it with `image/bmp` and scale it with
`draw.NearestNeighbor`. Use `unicode/bidi` for inclusive rune ranges and
`math/fixed` for 26.6 coordinates. Copy pixels and positions to a longer
lived frame before resetting the arena. A renderer may consume the copy
after the counter has closed.

**Receiving browser events.** Build a shared library for `js/wasm32`
and call `load` from the generated JavaScript module. The
[one-shot button](../examples/web-event) registers a synchronous
`js.FuncOf`. The receiver and arguments expire at return. Use
`js.ValueOf` to retain one independently. Remove the listener with the
original function before calling `Release`. Removal during delivery is
allowed. A queued call to that function becomes a no-op. Call
`dispose(lib)` after the final event. WASI has no DOM.

**Receiving events from a native host.** The [application library](../examples/applib)
registers a single owner with `applib_start`. Keep that thread alive. An
export begins with an empty context on the calling thread. A producer
calls `applib_post` with the handle and up to 32 bytes. The library copies
the bytes before returning. A full mailbox returns zero so the producer
can retry. Only the owner calls `applib_take` and updates the UI. Stop
delivery, join producers, drain the mailbox and call `applib_stop` on the
owner before unloading the code. A late post with the old handle fails
while the library remains loaded. A handle cannot outlive the library.
The [C test](../testdata/e2e/76.3-host/main.c) works with a linked archive
or a loaded library. The Kotlin and SwiftUI examples exercise the same
boundary on startup.

**For iOS** install Xcode and an iPhone simulator on an Apple silicon Mac. Run `varemara run -target ios-simulator/arm64 ./cmd/hello` to start the first available iPhone and run a program there. The default minimum iOS version is 15.0. Use `-min-os` to change it. Both iOS targets support `-lib static`. To package the device and simulator libraries together, run `scripts/xcframework.sh examples/applib applib` from the repository root. See the [SwiftUI example](../examples/ios/README.md) for running the app and signing your own device build.

**For Android** the default backend uses Clang from the Android NDK. It looks first at `-ndk <dir>`, then `ANDROID_NDK_HOME`, then the newest NDK under `ANDROID_HOME/ndk`. The default minimum is Android 9 (API 28). Use `-android-api <level>` to change it. With an emulator running or a phone connected over USB debugging, `run` and `test` use adb to copy and run the program and return its output and exit code. Set `ANDROID_SERIAL` to select a device.

```
varemara build -target android/arm64 -backend native -o hello ./cmd/hello
varemara run -target android/arm64 ./cmd/hello
varemara test -target android/arm64 ./tally
varemara build -target android/arm64 -lib shared -o libtally.so ./tally
```

On ARM64, the first command builds a standalone program without the NDK if all its dependencies use system calls. A library, a program that calls C, or a program that imports `net` needs the NDK even with `-backend native`. Android's system name resolver is part of its C library. To try the app with native code, run `VAREMARA_ANDROID_ARM64=native sh examples/android/build.sh`.

Android supplies time zone data, host name resolution and certificate directories. Local time defaults to UTC. In a shared library, `print`, `println` and panic messages go to the Android log under the library name. For the library above, use `adb logcat -s tally`. See [the Kotlin example](../examples/android) and [its Varemara library](../examples/applib).

The Android alpha still needs a device run. The earlier prototype was tried on the x86-64 SDK emulator. Its arm64 translation had limitations with signals and certificate tests.

**A file for one system** uses a file suffix or a `//vare:build` line ([source files](#1-source-files)). Both Linux and Android use `clock_linux.vare`. Only Android uses `clock_android.vare`. To supply a separate implementation on Android, add `//vare:build !android` to the Linux file. Only macOS uses `clock_darwin.vare`. The runtime layer comes first in a combined suffix. For instance, `clock_sys_linux.vare` uses direct system calls and `clock_libc_linux.vare` uses the C library.

**A library for an app** is a package `main` without a function `main`. Its functions with `//vare:export` are what the app sees:

```vare,lib
package main

import "unsafe"

var words int64 // of all calls

// count adds the words of the text to the ones that were counted before.
//
//vare:export tally_words
func count(text *byte, n int64) int64 {
	inside := false
	for _, r := range unsafe.String(text, int(n)) {
		if r != ' ' && !inside {
			words++
		}
		inside = r != ' '
	}
	return words
}
```

`varemara build -lib static -o libtally.a ./tally` writes the library and its header `tally.h` beside it; `-lib shared -o libtally.so` writes the same header:

```h
/* Written by the Varemara compiler from tally. Do not edit. */
#include <stdint.h>
int64_t tally_words(uint8_t *text, int64_t n);
```

A program in C, or in anything that can call C, uses it as any other library (`cc main.c libtally.a`):

```c
#include <inttypes.h>
#include <stdio.h>
#include "tally.h"

int main(void) {
    tally_words("one two", 7);
    printf("%" PRId64 " words\n", tally_words("three", 5));
    return 0;
}
```

```output
3 words
```

The section on [C](#11-c-and-assembly) says when the variables of a library get their values. Two static libraries of Varemara cannot be linked into one program on Linux; two shared ones can, and on a Mac two static ones too.

**For Windows.** `varemara build -target windows/amd64` builds a program for Windows on x86-64, `hello.exe`, on any machine and without another tool. A program that uses C, a library, and a build with `-release` need the C compiler of MinGW-w64: `x86_64-w64-mingw32-gcc`, or another one that `-cc` names; `-cc clang` uses clang with MinGW's headers and libraries. The program needs no library but those of Windows itself. On Linux `run` and `test` start it with `wine`, and on Windows as it is. The sanitizers are not there for this target. A file `x_windows.vare` is for Windows alone, and `//vare:build unix` keeps a file away from it.

A library for Windows has the names that MinGW gives it. `varemara build -target windows/amd64 -lib shared -o tally.dll ./tally` writes `tally.dll`, `tally.h` and `libtally.dll.a`, with which a program in C is linked (`x86_64-w64-mingw32-gcc main.c -L. -ltally`) and which it does not need to run; `-lib static` writes `libtally.a`, and its header names the libraries of Windows that the program is linked with besides. Do not wait for a thread in a function `init` of a shared library: Windows starts no thread before the library is loaded.

**Tested under Wine, and not on Windows.** Every test of Varemara for Windows ran on Linux under Wine 11.23, a program that gives a Windows program the functions of Windows, and none on Windows itself. What Wine does otherwise, or cannot show, is not tested:

- `Close` of a connection that still has data to send, the name of the other end that `Accept` gives for a `unix` socket, and a datagram socket that is connected to a broadcast address.
- That Windows calls the program for Ctrl-C and Ctrl-Break, which `os/signal` tells of.
- What a thread does that a function `init` of a shared library starts, while Windows loads the library.
- How much stack the functions of Windows take: so `-profile safety`, `-stack` and `-stack-limit` are refused for this target.

### WebAssembly

A module of WebAssembly is built through C with clang and `wasm-ld`, the linker of LLVM; nothing else is needed to build one. There are two targets, for the two kinds of host that a module has.

**With WASI**, `-target wasip1/wasm32`, a program has files, the arguments, the environment, the clocks and random bytes. `run` and `test` start it in `wasmtime` when the machine has it, and otherwise in `node`, and open the current directory for it:

```text
$ varemara run -target wasip1/wasm32 ./hello
$ varemara test -target wasip1/wasm32 ./hello
$ varemara build -target wasip1/wasm32 -release -o hello.wasm ./hello
$ wasmtime --dir=. hello.wasm
```

A module sees only the directories that its host opened for it, and any other path is `NotExist`.

**For a web page**, `-target js/wasm32`, the build writes a second file beside the module, `varemara.js`, with two functions: `run` for a program, `load` for a library (`-lib shared`). Both take the bytes of the module.

```js
import { run, load } from './varemara.js';

const module = async (name) => (await fetch(name)).arrayBuffer();

const code = await run(await module('hello.wasm'));   // what it prints goes to the console

const tally = await load(await module('tally.wasm')); // varemara build -lib shared -target js/wasm32 -o tally.wasm ./tally
const { p, n } = tally.bytes('one two');              // the text as UTF-8 in the memory of the module
console.log(tally.tally_words(p, BigInt(n)));         // an int64 is a BigInt in JavaScript
tally.vr_free(p);
```

`write` in a second argument, `run(bytes, { write(fd, bytes) { ... } })`, gets the output in place of the console. A page has the clock and random bytes, but no files. [`examples/web`](../examples/web) is a whole page with its library.

**A word has 32 bits there.** An `int`, a `uint` and a pointer have 4 bytes, so `1 << 40` does not fit in an `int`: use `int64` for a number that may be large. A file `limits_wasm32.vare`, or one with `//vare:build wordsize32` ([1](#1-source-files)), belongs to such a build alone:

```vare
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	size := int64(3) << 32 // the same for every target; int(3) << 32 is not
	fmt.Println(size, unsafe.Sizeof(size), unsafe.Sizeof(0) == unsafe.Sizeof(uintptr(0)))
}
```

```output
12884901888 8 true
```

**What a module cannot do:** start a thread (`thread.Start` fails with `StartFailed`), open a socket, start a program, or get a signal. It has no sanitizer and no library of C. Its stack has 8 MB, but the browser or the runtime keeps the calls on a stack of its own, which has often about 1 MB; so packages that call themselves for each level of a text, such as `encoding/json`, refuse a deep one earlier than elsewhere. It uses the instructions for vectors of 128 bits; with `-no-simd` it has none of them. [`std/README.md`](../std/README.md) says of each package whether it works in a module. `-strict-c` and `-checked` work too, below.

### Strict C

`-strict-c` is for somebody who reads the C, or gives it to a tool that does. The C backend then writes plain C11 that keeps to a small set of written rules, SC-1 to SC-12 of [SPEC §22.11](SPEC.md): no `goto` and one `return` in a function, braces everywhere, every conversion between numbers written out, a type of its own for the slices of each type of element, arithmetic that wraps around without a flag of the C compiler. This program

```vare
package main

import "fmt"

// firstBelow returns the first number of xs that is less than limit, or -1.
func firstBelow(xs []int32, limit int32) int32 {
	for _, x := range xs {
		if x < limit {
			return x
		}
	}
	return -1
}

func main() {
	fmt.Println(firstBelow([]int32{5, 3, 1}, 4))
}
```
```output
3
```

has this function in the C of `varemara build -strict-c -keep out` (without its `#line` lines, which name the lines of the source):

```c
static int32_t main_firstBelow(vr_ctx *ctx, vr_slice_int32 xs, int32_t limit) {
    vr_frame frame = {0};
    vr_slice_int32 t = {0};
    int64_t t_1 = INT64_C(0);
    int64_t index = INT64_C(0);
    int32_t x = (int32_t)0;
    int32_t result = (int32_t)0;
    bool done = false;
    frame.parent = (*ctx).route;
    frame.fn = (void *)(&main_firstBelow_step);
    (*ctx).route = &frame;
    t = xs;
    t_1 = t.len;
    index = INT64_C(0);
    while (!done && (index < t_1)) {
        x = *(t.data + index);
        if (x < limit) {
            result = x;
            done = true;
        }
        if (!done) {
            index = vr_add_s64(index, INT64_C(1));
        }
    }
    if (!done) {
        result = (int32_t)-1;
    }
    (*ctx).route = frame.parent;
    return result;
}
```

- **What the tests check:** the C that `-strict-c` writes keeps the rules SC-1 to SC-12 of the specification, but for the listed exceptions, for the test programs of this repository. A line that does not keep a rule ends with the number of the reason, `/* E-3 */`, and [the list of the exceptions](qualification/strict-c/EXCEPTIONS.md) has the reasons. [The table of the rules](qualification/strict-c/RULES.tsv) says what checks each: a test that reads the C, both C compilers, a sanitizer, and `clang-tidy`.
- **The program does the same** as without the flag. It goes with `-release`, `-sanitize` and `-target`, and with `test`; it is a mistake with `-backend native`, and with `-cpu`, since C11 has no instructions of one processor. Vectors are loops, `simd.Enabled()` is `false`, and `cpu.Has` says no to everything, so a program that lives from vectors is slower.
- **`-keep` leaves `symbols.tsv`** beside the C, with both names of each symbol that is longer than the 31 characters that C11 promises to tell apart.
- The C files of a program itself, and what it asks of C with `//vare:extern`, are not touched.

### The checked mode

`-checked` is for a program whose machine code, or whose C, is to be compared with what the compiler made of the source. The backend then changes nothing for speed and writes only the shapes of code that a document lists, and a second program, `varecheck`, reads the lowered form of the program (the plain operations that a backend starts from) and what the backend wrote, and compares the two function by function:

```sh
varemara build -checked -v -o hello .
```

```text
backend: native
checked: 79 functions, 59 tables of data, 1 entry: shown equal to the lowered form (varecheck 0.16.2)
taken as written: 2 assembly files of std/runtime
```

`varecheck` lies beside the compiler (`go build -o bin/ ./cmd/varemara ./cmd/varecheck` puts both into `bin`), or `-validator <file>` names it, and it must be of the same version. When it cannot show something, the build prints the function and the reason, ends with 1, and leaves no program. It works natively and through C, with `run` and `test` too, and for WebAssembly through C. `-cpu` and `-debug` are refused, vectors are loops, and the program is slower than an ordinary native one.

What the check does not show ([SPEC §22.5](SPEC.md)):

- That the lowered form means what the source means.
- That an instruction does what the model of the validator says, on another processor than the one that the model was tested on.
- Anything after the C: the C compiler, the linker and the C library. The same holds for a native program with C files, which a C compiler links; `-v` then says `linked by gcc: not checked`.
- Assembly files and the C files of a program. They are taken as written, and `-v` counts them.
- That the program ends, how long it takes, and what several threads do to each other.
- That the validator itself is right.

## 16. Vectors

A vector is two, four, eight, sixteen or thirty-two numbers that the processor works on in one instruction. The types are in the package `simd`: `simd.F32x4` is four `float32`, `simd.U8x16` sixteen bytes. The operators work element by element, and a comparison gives a mask.

```vare
package main

import (
	"fmt"
	"simd"
)

// countBelow returns how many bytes of data are below limit.
func countBelow(data []byte, limit byte) int {
	n, i := 0, 0
	for ; i+16 <= len(data); i += 16 {
		n += simd.LoadU8x16(data[i:]).Lt(simd.SplatU8x16(limit)).Count()
	}
	for _, b := range data[i:] { // the end: fewer than sixteen
		if b < limit {
			n++
		}
	}
	return n
}

func main() {
	a := simd.F32x4{1, 2, 3, 4}
	b := a*a + simd.SplatF32x4(0.5)
	fmt.Println(b, b.Sum(), b.Gt(a).Bits())

	var data [100]byte
	for i := range data {
		data[i] = byte(i)
	}
	fmt.Println(countBelow(data[:], 42))
}
```
```output
[1.5 4.5 9.5 16.5] 32 15
42
```

- **The result is the same everywhere.** The compiler takes the instructions that every processor of the target has, and a loop where there is none. `-no-simd` makes loops of all of them, and `simd.Enabled()` is `false` then: a function that has a plain version beside the one with vectors takes the plain one.
- **`Load` and `Store` check the slice** as an index does, and need no alignment. `LoadPart` and `StorePart` are for the end of the data: what is not there is zero, or is not written.
- **Newer instructions** are for a function with `//vare:cpu avx2` above it, which the program calls only where `cpu.Has(cpu.AVX2)` says yes. A vector of 256 bits works without them too, as two halves.
- **The library has them already.** `strings`, `bytes`, `strconv`, `unicode/utf8`, the encodings, the hashes, the ciphers and many more of its functions use vectors, with the same results as Go's code; a program changes nothing for that. [SIMD.md](SIMD.md) has the numbers.
- **Nothing is turned into a vector by itself** by the native backend: write the loop with `simd` where it matters, keep the plain one beside it, and compare the two in a test. [`examples/simd-sum`](../examples/simd-sum), [`simd-find`](../examples/simd-find) and [`simd-gray`](../examples/simd-gray) do that, and [SPEC §5.4](SPEC.md) has all the functions.

## 17. Tools

`varemara` has five tools that are programs in Varemara, built the first time that they are asked for (SPEC §25); [Dependencies](#19-dependencies) and [Editors and the playground](#20-editors-and-the-playground) have the others. They read the files of the package in the current directory; a pattern is a directory, or `dir/...` for every package below it.

**`varemara fmt`** writes one layout, Go's `gofmt`, and keeps every comment. `-l` lists the files that it would change and ends with the exit code 1 when there are some; `-d` shows the change as a diff; without a flag it writes the files.

```text
$ varemara fmt -l ./...
brake/filter.vare
$ varemara fmt -d brake/filter.vare
-  var sum int32
-  for _, x := range xs { sum += x }
+	var sum int32
+	for _, x := range xs {
+		sum += x
+	}
$ varemara fmt brake/filter.vare && varemara fmt -l ./...
$
```

**`varemara vet`** finds what compiles and is probably wrong, one line for each finding, `file:line:column: vet(check): message`, and the exit code 1 when it found any. `-checks printf,selfassign` runs some of them. A finding that is meant is ended by a comment `//vare:vet-ignore <check> <reason>` on its line.

```vare
func Describe(sum, limit int32) string {
	if sum > limit {
		sum = sum
	}
	return fmt.Sprintf("sum %d of %d samples", sum)
}
```

```text
$ varemara vet ./...
brake/filter.vare:32:3: vet(selfassign): self-assignment of sum to sum
brake/filter.vare:34:9: vet(printf): Sprintf has 1 value for 2 verbs
```

**`varemara doc`** shows the comment and the declaration of a package, of a name in it, or of a method, and for a function the last line `can't:` with what it can fail with, which only Varemara can say. `-all` prints a whole package; `-html dir` writes the pages of a module. `doc` and `vet` read the files of a build for this machine; `-target linux/arm64` and `-tags a,b` ask for those of another build.

```text
$ varemara doc example.org/brake/brake.Scale
package brake // import "example.org/brake/brake"

func Scale(xs []int32, k int32, a mem.Allocator = context.allocator) []int32
    Scale returns the samples times k, in memory of a.
```

**`varemara routes`** runs the tests of each package once and says, for every way in which an error or an outcome can come, what the tests did with it (SPEC §28). A route starts at the function that a test enters. It is *checked* when a test that passed made it happen and asked for it: `err.HasRoute` with that route, every step of it, a case of a `switch` with the route, or a question to a tree (`HasRoute`, `Find`, `Only`, `Ends`). It *ran* when a test made it happen and none asked, and it is *not run* otherwise. That is more than the ledger of `varemara test` asks, which is a test for every tag: a tag that is reached in three ways has three routes, and a test of one of them leaves two that a change could break unnoticed. The routes from `main` are counted apart, and the functions with a tag that no test reaches are a list of their own. It is not the coverage of statements (§22.3): a line that ran with no question asked of its error is a route that ran and is not checked.

```text
$ varemara routes -unasserted examples/routes-errors
TestBadNumberInALine (examples/routes-errors/main_test.vare:43:6)
  ran       Parse->parseLine->parseValue.BadNumber  examples/routes-errors/main.vare:65:3  not checked

4 routes: 3 checked, 1 ran but not checked, 0 not run.
  from main, counted apart: 5 routes: 0 checked, 0 ran but not checked, 5 not run
```

A route that ran and is not checked is a test that already does the work and does not look: `TestBadNumberInALine` makes the number of a line fail and asks only `err == nil`. Asking for the route in its place, `if !err.HasRoute(Parse->parseLine->parseValue.BadNumber)`, checks it. The place behind a route is that of the `fail`, from the directory of the call, so an editor opens it. Where a call could run any of several functions, through an interface or a function that was passed in, the route of an error ends there with `*`, and what the tests ran through it is written below. The events of something that was passed in are not listed, since the function does not know them: the report names the functions that make such a call, and you write the tests for the events that matter to you. `-missing` shows what is not checked, `-unasserted` only what ran of it, `-errors` and `-outcomes` one kind, `-func Name` the routes through one function; `-json FILE` and `-html FILE` write the same report for an editor or another program and for a browser (`docs/ROUTES.md`). The examples `routes-errors` and `routes-events` show it for an error and for the outcomes of two worker threads. `-min-errors` and `-min-outcomes` require a percentage of checked routes, and `-baseline main.json -fail-on-regression` fails when a route that a test checked before is not checked now. The routes are those that the source allows: an error that a thread passes back through `Join`, and a run that repeats a recursive function, are outside them and listed as such (`docs/ROUTES.md`, "What it counts, and what it cannot see").

**Fuzzing** is `varemara test -fuzz`. A fuzz function is Go's: `f.Add` gives inputs to start from, and `f.Fuzz` takes the function that tests one, with the types `[]byte`, `string`, `bool`, the integers and the floats after the `*testing.T`. Without `-fuzz` an ordinary `varemara test` runs it once for each `f.Add` and for each file of `testdata/fuzz/<Name>/`.

```vare
func Parse(s string) int {
	n := 0
	if len(s) > 2 && s[0] == 'F' && s[1] == 'U' && s[2] == 'Z' {
		var a []int
		return a[n] // a panic, for the three bytes only
	}
	return n
}

func FuzzParse(f *testing.F) {
	f.Add("1+2")
	f.Fuzz(func(t *testing.T, s string) {
		_ = Parse(s) // must not panic, whatever s is
	})
}
```

`varemara test -fuzz FuzzParse -fuzztime 30s -fuzzseed 1 .` builds the tests with counters of statements, and sends inputs to the program until one reaches a counter that was zero (it is kept to make the next) or the function fails. `-fuzztime` is a time or a number of inputs (`1000x`); the same `-fuzzseed` makes the same inputs. A failing input is made small and written under `testdata/fuzz`, and from then on every `varemara test` runs it:

```text
fuzz: elapsed: 0s, execs: 0 (0/sec), new interesting: 0 (total: 1)
--- FAIL: FuzzParse (0.61s)
    panic: index out of range [2] with length 0
    fuzzing process terminated unexpectedly: exit status 2
    Failing input written to testdata/fuzz/FuzzParse/6e9dbf60
FAIL
```

A panic ends the program, as it does in any test, so the report is the panic and its route, and the file keeps the input that caused it. Each input runs in an arena of its own that is destroyed after it, so memory that one input does not free is not a failure of the run: a function that must not leak checks that itself.

### What built this

Use `varemara --version` or `varemara -version` for the exact compiler version in one line. Use `varemara version` to include the supported backends and targets.

**`varemara version -v`** says what the compiler itself is made of: the commit and whether the tree had changes, the Go toolchain with its settings, and the hashes of the file that runs and of the library inside it. `scripts/build.sh` builds the compiler with the same bytes from the same commit and the same Go toolchain, in any directory and on any machine; a compiler that something else built says `commit: unknown (not built by scripts/build.sh)`.

```text
$ varemara version -v
varemara 0.16.2
commit: 3f2c9a1e5b0c... (no changes)
built with: go1.27.3 linux/amd64, -trimpath, CGO_ENABLED=0
this file: sha256 ce9dedfa0c1c...
library: sha256 a34971913481... (std, inside the compiler)
```

The first three lines and the hashes are shortened here; behind them come the backends and their targets, as `varemara version` prints them.

**`-manifest <file>`** writes down what a program was made of, as JSON: the command that makes it again, every file that was read with its SHA-256 (those of the library and of other modules too), the modules with their versions, the C compiler and the validator, the compiler as `version -v` describes it, and every file that the build wrote. It has no time, no user and no place in it, so the same build writes the same manifest on every machine. **`varemara manifest check <file>`** builds again into a directory of its own, and writes a line for each hash that is another one now:

```text
$ varemara build -manifest hello.json -o hello .
$ varemara manifest check hello.json
$ sed -i 's/hello/hallo/' main.vare
$ varemara manifest check hello.json
differs: input main.vare: 7a92ac90d000... in the manifest, b698feee445f... now
differs: output hello: 269a4b816843... in the manifest, bb9bc02bbb30... now
```

Nothing is written when nothing differs; the exit code is 1 when a line was. Keep the manifest beside a program that you give away: whoever has the sources and the compiler can find out whether the program is made of them. A native program is the same byte for byte; one that a C compiler wrote is the same as far as that C compiler repeats itself, and the manifest names its version and its hash.

**To check a release of the compiler**, put its files into one directory with `SHA256SUMS` and run, from a clone of the repository:

```sh
scripts/release-verify.sh <the directory>
```

It ends with 0 when the files are those of the checksums and the signature is good, with 1 when something is wrong, and with 3 when the files are right and no signature was checked. A checksum shows that a download is whole, not who made it, and there is no key in the repository yet. What shows more is to build the release yourself: with the tag and the Go toolchain that `version -v` names, `scripts/build.sh` gives the same bytes. [RELEASING.md](RELEASING.md) has every step.

## 18. Profiles and debuggers

Three tools look into a program that runs: a debugger (`gdb`, `lldb`), the profile of the time that it spends, and the profile of the memory that it holds. The first is for *where is it, and what does it hold*, the other two for *why is it slow* and *why is it big*. All three work on the native backend of Linux on x86-64, which is the system of 0.8.

**A debugger** reads what `varemara build` writes into the program. `build` writes it, `run` and `test` do not, to stay fast; `-debug` and `-no-debug` say otherwise:

```text
$ varemara build -o brake ./cmd/brake && gdb -q ./brake
(gdb) break filter.Apply
Breakpoint 1 at 0x4012c0: file cmd/brake/filter.vare, line 31.
(gdb) run
Breakpoint 1, filter.Apply (xs=...) at cmd/brake/filter.vare:31
(gdb) print sum
$1 = 12
```

A function is named as a route prints it (`main.add`, `mod/text.Width`, `main.Rect.Area`), a line breakpoint (`break file:line`) stops at a statement, a parameter and a variable have the name of the source and are shown where their block is, and a type is shown as the struct of [SPEC §21](SPEC.md): a string is a `data` and a `len`, a slice a `data`, a `len` and a `cap`. `source scripts/gdb/varemara.py` in `gdb` shows a string, a slice, a dynamic array, a map and an error as a person wants to read them: `len 3, cap 3 = {1, 2, 3}`, `check.TooBig: "the number is too big"`. `lldb` shows the same variables as the C structs that they are, without printers. A program built through C has the C compiler's `-g`. The debug information is a good third more bytes in the file for a native build (+38% for the programs of the measurement, +27% to +47% for six small and large programs), three quarters more through `gcc` without `-release` (+76%) and more than three times as many with it (+230%), and a few percent more time to build natively (`docs/BENCHMARKS.md`, "What debug information costs", has the numbers, with the load of the machine for each, and says which of them are noise); it changes no byte of the code.

**The time**, `varemara test -cpuprofile`. The program is asked a hundred times a second where it is, and the answers are counted:

```text
$ varemara test -bench Parse -cpuprofile cpu.prof ./parse
$ varemara prof cpu.prof
      flat  flat%   cum%  function
     1.82s  41.2%  41.2%  bytes.IndexByte
     0.95s  21.5%  62.7%  parse.Reader.next
```

`flat` is the time of the samples whose innermost frame is in the function itself, `flat%` its share of all of them, `cum%` the sum of the shares down to this row. `-n 5` prints five rows, `-n 0` all of them. The profile is of the time that the processor spent on all the threads, not of the time that waited. A function that the C compiler of `-release` put into its caller has no row of its own: its time is the caller's. `-cpuprofile` is for one package (a tree of packages is tested at the same time). A program that profiles itself calls `pprof.StartCPUProfile` and `pprof.StopCPUProfile`, with Go's names:

```vare,fragment
f := try os.Create("cpu.prof")
defer func() { _ = f.Close() }()
try pprof.StartCPUProfile(&f)
// ... the program runs ...
try pprof.StopCPUProfile() // writes the file
```

The file is in the format of `pprof`, so `go tool pprof -top cpu.prof` reads it as well, and gives the same numbers. A program that does not call `StartCPUProfile` has no table of its functions and no timer. One that does not import `runtime/pprof` at all is the same bytes as before; one that imports it, for the memory profile, has the few KB of the handler of the signal as well.

**The memory**, `varemara test -memprofile`. Every test runs with an allocator of its own that remembers the route of each block ([12](#12-tests)), and a test that leaves a block fails. With the flag the program keeps, for every test, the size and the route of the blocks that were still held when the test ended, and writes all of them when the tests end:

```text
$ varemara test -memprofile mem.prof ./buffer
--- FAIL: TestBuffer (0.00s)
    leak: 24 bytes in 3 blocks, TestBuffer->fill
FAIL
FAIL	example.org/kit/buffer
$ varemara prof mem.prof
      flat  flat%   cum%  function
      24B  100.0%  100.0%  fill
```

The profile shows what the tests *leaked* and nothing else: a package with no leak gives a file with no sample, and the table is only its head. `varemara prof` prints bytes where the table of a CPU profile has seconds (`4kB`, `1.43MB`, `300B`: the unit that the value is at least one of, as `pprof` writes one value). The stack of a sample is the route that allocated the block, from the test down to the function that asked for the memory, which is the row of the table. The tests are still a failure; the flag only adds the file. `-memprofile` needs the leak check, so it cannot be given with `-no-leak-check`, and it is for one package like `-cpuprofile`; the two can be given together.

A program writes the profile of any tracking allocator it holds, and not only in tests:

```vare,fragment
track := mem.NewTracking(mem.Heap(), true) // true: keep the route of each block
context.allocator = track
// ... the program runs ...
f := try os.Create("mem.prof")
defer func() { _ = f.Close() }()
try pprof.WriteHeapProfile(&f, track)
```

Make the allocator with routes, or every block is one function, `(no route)`. Read it when no other thread uses it any more: the threads of a program share `context.allocator`, so guard the tracker (`track.Guard()`) and join the threads first. `go tool pprof -top -unit=B mem.prof` reads the file too (it says `inuse_space`, and `Main binary filename not available`, since the profile has no addresses to look up).

## 19. Dependencies

A module is a git repository with a `vare.mod` at its top, and a version is a tag of it, `v1.2.0`. `varemara get` takes one and adds it to `vare.mod`; the latest version when none is named, which is not a prerelease when there is another:

```text
$ varemara get github.com/rm4n0s/units
get: github.com/rm4n0s/units v1.2.0 (sha256 9b1d…): added to vare.mod and vare.sum
$ cat vare.mod
module example.org/brake

require github.com/rm4n0s/units v1.2.0
```

Then `import "github.com/rm4n0s/units"` works as any import. `vare.mod` names the least version of each module that the program needs, and so does the `vare.mod` of each of them; a build takes the highest of the versions that anybody asks for (Go's way), so the same files give the same versions everywhere. `vare.sum` has the hash of the files of every module: a build fails when a module on the disk has another hash. Keep both files in the repository.

**A build never fetches anything.** `varemara get` and `varemara mod download` do, with `git`, from the places that the paths name, into `varemara/mod` of the cache directory of the user. A build of a module that is not there says what to run:

```text
$ varemara build .
varemara: module github.com/rm4n0s/units v1.2.0 is not on this machine: run varemara mod download
```

| Command | Does |
|---|---|
| `varemara get <path>[@<version>]` | adds or changes the line `require`, downloads, and adds the line of `vare.sum` |
| `varemara mod download` | fetches every module of the build that is not on the machine |
| `varemara mod tidy` | adds the modules that the imports need and removes the ones that nothing imports; writes `vare.sum` with exactly the modules of the build |
| `varemara mod verify` | compares the hash of every module with `vare.sum` |
| `varemara mod vendor` | copies the modules into `vendor/` of the program, which a build then reads |

A module whose version is 2 or more ends its path with `/v2` (or its number), in `vare.mod` and in the imports: `github.com/rm4n0s/units/v2`. A line `replace <path> => <directory>` takes a module from a directory of the disk, while you work on both. `varemara doc` and `varemara vet` know the modules of the build: `varemara doc github.com/rm4n0s/units.Meter` shows a name of one.

## 20. Editors and the playground

**`varemara lsp`** is the language server (SPEC §25.8): an editor that speaks the Language Server Protocol starts it, and gets the mistakes and the findings of `vet` while a file is typed, formatting, hover (with the line `can't:` of a function), definitions (also in the library), references, the symbols of a file and of the module, completion, the signature of a call, and renaming, which renames the routes and the tags that name a function too. The program of a file is the package of its directory, in the module of the nearest `vare.mod` above it. [editors/README.md](../editors/README.md) has the configuration for Neovim, Helix and Emacs, a grammar in the TextMate format for the colours of GitHub, VS Code and other editors, and the colours for Vim.

**`varemara play`** is the playground (SPEC §25.9): a page with an editor and the buttons Run, Format and Vet, served by this machine.

```text
$ varemara play
playground: http://127.0.0.1:8080
```

On macOS the playground uses Apple clang to link a small function into the submitted program. Before the program starts, this function sets the address-space limit from the program's own mappings, including the shared cache. It keeps any tighter inherited limit.

The server listens only on the machine's own address. It builds what the page sends with the compiler that started it, and runs it with three limits: 10 seconds, 1 MB of output, and 512 MB of memory (`ulimit -v`); a program that passes one is stopped, with the processes that it started, and the page says which. A Ctrl-C stops the programs that run with the server. `-addr` takes another address, after a warning, since whoever reaches the address can run programs on this machine:

```text
$ varemara play -addr 0.0.0.0:8080
warning: anybody who reaches this address can run programs on this machine
playground: http://0.0.0.0:8080
```

The page loads nothing from another server: it works without the internet.

## 21. Coverage

`-cover` builds a program that counts what it runs (SPEC §22.3), with `build`, `run` and `test`; `-covermode` says what is counted: `statement`, `decision` (each condition of an `if` and a `for`, each expression with `&&` or `||`, each `range` loop, each case of a `switch`, true and false) or `mcdc`, which shows each condition of a decision to decide alone. The packages of the program's own module are counted, with `test` the package under test; `-coverpkg` names more, those of the library too.

```vare
package main

func grade(score int) string {
	if score >= 50 && score <= 100 {
		return "pass"
	}
	return "fail"
}

func main() {
	println(grade(70))
	println(grade(30))
}
```

```output
pass
fail
```

The program writes its counts when it ends, to the file of `-coverprofile`, also after a panic or `os.Exit`. `varemara cover` reads one or more profiles, adds them up, and says what was covered, by file, with `-func` by function, and with `-uncovered` what was not:

```text
$ varemara run -covermode mcdc -coverprofile cover.out .
pass
fail
$ varemara cover cover.out
example.org/grade/main.vare: 100.0% of statements, 100.0% of decisions, 50.0% of conditions (MC/DC)
total:                       100.0% of statements, 100.0% of decisions, 50.0% of conditions (MC/DC)
$ varemara cover -uncovered cover.out
example.org/grade/main.vare:4:20: condition 2 of 2 was not shown to decide alone: score <= 100
```

The decision was true and false, but no score above 100 showed that `score <= 100` decides it alone. `varemara test -cover` prints the shares of the package under test before its last line, `coverage: 87.5% of statements`. A decision of more than six conditions is not measured. The counters are added in the lowered form, so both backends count the same. A program without an operating system has its counters between the symbols `vr_cover_start` and `vr_cover_end`; `runtime.CoverBytes()` gives them to it, it sends them out by its own means, and `varemara cover -raw <bytes> <executable>` makes a profile of them: [examples/kernel](../examples/kernel/README.md) does so over its serial port. The format of a profile is in [docs/qualification/README.md](qualification/README.md).

## 22. The safety profile

A program can ask for a set of written rules that the compiler checks, in the program and in every package that goes into it, the runtime and the library included (SPEC §22.8): the line `profile safety` in its `vare.mod`, or `-profile safety` for `build` and `run`. The name is that of the set of rules. In short, the program takes all of its memory and starts its threads while it starts, no function calls itself, no error is dropped, and it has a panic handler:

```vare,profile
package main

import (
	"mem"
	"runtime"
)

var (
	memory [4096]byte
	fixed  mem.Fixed
	text   [512]byte
)

// setup runs while the program starts. Only such a function may take memory of the
// system or start a thread; this one divides an array.
//
//vare:startup
func setup() mem.Allocator {
	fixed = mem.NewFixed(memory[:])
	return &fixed
}

//vare:panic
func onPanic(p *runtime.Panic) {
	n := p.Text(text[:])
	runtime.FileWrite(2, text[:n])
	runtime.Exit(2)
}

func main() {
	context.allocator = setup()
	// The start ends here. From now on the system gives no memory, but fixed does.
	speeds := make([]int, 3)
	for i := range speeds {
		speeds[i] = 10 * (i + 1)
	}
	println(speeds[0] + speeds[1] + speeds[2])
}
```

```output
60
```

**The start** is the first statements of `main` that call a function with `//vare:startup` or set `context.allocator` and `context.temp`. Behind it memory of the system is a panic, and an arena or a pool that was made before goes on working in the memory that it has. A `main` that takes no memory says `context.allocator = nil`. A program without an operating system has no `main`: its entry function has the directive too, calls the start functions, and then `runtime.SealStart()`.

**The mistakes that are made first.**

*Text through `fmt` after the start.* `fmt.Sprintf` prints a value inside a value by calling itself, so nobody could say how much stack it needs. The compiler refuses it with the lines of the library that break the rule, not with yours:

```vare,wrong,profile
package main

import (
	"fmt"
	"runtime"
)

//vare:panic
func onPanic(p *runtime.Panic) { runtime.Exit(2) }

func main() {
	context.allocator = nil
	println(fmt.Sprintf("speed %d", 30))
}
```

```library
std:fmt/print.vare: profile safety (SP-2): recursion: fmt.pp.badVerb->fmt.pp.printArg->fmt.pp.badVerb
std:internal/fmtsort/sort.vare: profile safety (SP-2): recursion: fmtsort.compare->fmtsort.compare
std:slices/zsortanyfunc.vare: profile safety (SP-2): recursion: slices.symMergeCmpFunc->slices.symMergeCmpFunc
```

Write the digits into an array of your own, as [`examples/safety`](../examples/safety) does. [std/README.md](../std/README.md) says which packages keep the rules: `runtime`, `mem`, `unsafe`, `sync/atomic`, `math/bits`, `cmp` and `unicode/utf8`.

*A walk that calls itself.* A loop with a stack of its own has a limit that you can read:

```vare,wrong,profile
package main

import "runtime"

type node struct {
	value       int
	left, right *node
}

func (n *node) sum() int { // ERROR "profile safety (SP-2): recursion: node.sum->node.sum"
	if n == nil {
		return 0
	}
	return n.value + n.left.sum() + n.right.sum()
}

// total does the same with the nodes that wait in an array. More than 16 of them are
// an error, and no overflow of the stack.
func total(root *node) int cant TooDeep {
	var waiting [16]*node
	waiting[0] = root
	sum := 0
	for n := 1; n > 0; {
		n--
		at := waiting[n]
		if at == nil {
			continue
		}
		if n+2 > len(waiting) {
			fail TooDeep("the tree is too deep")
		}
		sum += at.value
		waiting[n], waiting[n+1] = at.left, at.right
		n += 2
	}
	return sum
}

//vare:panic
func onPanic(p *runtime.Panic) { runtime.Exit(2) }

func main() {
	context.allocator = nil
	leaf := node{value: 2}
	root := node{value: 1, left: &leaf}
	println(root.sum())
	sum, err := total(&root)
	if err == nil {
		println(sum)
	}
}
```

*A panic handler that formats with `fmt`*, and *a `main` that keeps the heap*:

```vare,wrong,profile
package main

import (
	"fmt"
	"runtime"
)

var text [512]byte

//vare:panic
func onPanic(p *runtime.Panic) {
	n := p.Text(text[:]) // RIGHT: into memory that was there before
	runtime.FileWrite(2, text[:n])
	println(fmt.Sprintf("line %d", p.Line)) // ERROR "the panic handler onPanic calls a function that takes a mem.Allocator"
	runtime.Exit(2)
}

func main() { // ERROR "main leaves the heap as context.allocator after the start"
	list := make([]int, 4)
	println(len(list))
}
```

```library
std:fmt/print.vare: profile safety (SP-2): recursion
std:internal/fmtsort/sort.vare: profile safety (SP-2): recursion
std:slices/zsortanyfunc.vare: profile safety (SP-2): recursion
```

**The other rules.** `_` takes no error (SP-6). `unsafe` is imported by the packages that a line `unsafe <import path>` of `vare.mod` names (SP-7). A decision has at most six conditions (SP-8). `-no-bounds-check` is refused (SP-5), and so is a call through `reflect` (SP-11). A nil pointer that is followed is the panic `nil pointer`, which it is in no other program (SP-10). A function of C or of assembly says how much stack it uses, `//vare:stack 128` (SP-3).

**The stack.** `varemara stack` prints the most stack that `main`, each thread and each exported function can use, with the deepest way there, natively and through C (SPEC §22.9). `-stack-limit 6144` makes a build fail that could need more. `-flow <file>` writes the calls and the loops of the program for a tool that works out times.

**What the rules do not show:** that a loop ends, that an arena is large enough, that the numbers of `//vare:stack` are right, that two threads do not use the same memory, and that the program does what it should. `varemara test` prints no diagnostic of the profile, since the program of the tests has a `main` of its own. [`examples/safety`](../examples/safety) is a whole program with the profile, for a machine without an operating system, with its tests.

## 23. Not yet in 0.16

The specification describes more than the compiler has. Networking (`net`, `net/netip`, `net/url`), cryptography (the packages under `crypto`, among them `crypto/x509`, and `encoding/pem`), TLS (`crypto/tls`), HTTP/1.1 and HTTP/2 (`net/http`, with `net/http/cookiejar`), logs with structure (`log/slog`), databases (`database/sql`), reflection (`reflect`, `testing/quick`), templates (`text/template`, `html/template`), `encoding/xml`, images (`image`, `image/png`, `image/gif`, `image/jpeg`) and signals (`os/signal`) are already there. What the versions after this one bring is in [IMPLEMENTATION.md](IMPLEMENTATION.md); the compiler refuses a program that asks for one of those things. [std/README.md](../std/README.md) has the table of the packages.
