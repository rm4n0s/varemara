# Varemara: guide for AI coding assistants

Read this whole file before you write Varemara. The language looks like Go, and most mistakes come from writing Go. Every rule below is one that is broken by somebody who was not told. The test of the repository compiles every example; `// ERROR` marks a line that the compiler refuses. **Code marked `WRONG` without an `ERROR` compiles, and is wrong when it runs**: those are the rules to learn first.

[GUIDE.md](GUIDE.md) has the language in order. [SPEC.md](SPEC.md) decides when the two leave something open.

Use `varemara --version` or `varemara -version` for the exact compiler version in one line. Use `varemara version` to include the supported backends and targets.

## 1. Mental model

- Nothing is collected. Whoever takes memory says who gives it back. A test fails when nobody does.
- `[]T` and `string` are views: a pointer and a length that own nothing.
- A function **can't** do something, and says what: `cant NotFound, Closed`. A tag names one thing that one function can't do.
- An error carries its **route**, the functions between the one that looks at it and the one that failed. It is made once, where the thing fails, and is passed up untouched.
- Tests ask for the route, not only for an error.
- A route says which way a program went, not that it did all that it had to do (O5).
- Nothing allocates unless it is written: no operator, conversion, closure, `defer` or interface value does.

## 2. What to write instead of Go

| Go | Varemara |
|---|---|
| `func f() (int, error)` | `func f() int cant NotFound` |
| `return 0, errors.New("...")` | `fail NotFound("...", id: id)` |
| `if err != nil { return 0, err }` | `v := try f()` |
| `fmt.Errorf("...: %w", err)` | nothing: the route says the rest |
| `errors.Is(err, ErrNotFound)` | `err != nil && err.Tag == find.NotFound` |
| `errors.Is(err, io.EOF)` | `err != nil && err.Tag == io.Reader.Read.EOF` |
| `defer f.Close()` | `defer func() { _ = f.Close() }()` |
| `s = append(s, v)` with `s []T` | `var s [dynamic]T`, then the same |
| `f(s)` with a dynamic array | `f(s[:])` |
| `return &T{...}` | `p := new(T); *p = T{...}; return p` |
| `a + b` on strings | `strings.Concat(context.allocator, a, b)` |
| `string(b)`, `[]byte(s)` | `strings.FromBytes(b)`, `strings.Bytes(s)` |
| `fmt.Sprintf(...)` in a loop | `fmt.SprintfIn(context.temp, ...)` |
| `go f()` | `t := try thread.Start(f)`, then `t.Join()` |
| `ch := make(chan T, 8)`, `ch <- v`, `v, ok := <-ch` | `ch := sync.NewChan[T](8)`, `ch.Send(v)`, `v, ok := ch.Recv()` |
| `select` | `sync.Select(a.RecvCase(&v), b.SendCase(&w))` |
| `import "C"` | `//vare:extern` above a function without a body; `//vare:export` above one that C calls |
| `recover()` | nothing: `panic` ends the program |
| `clear(m)` to let go of a map or a slice | `clear` only empties a map and zeroes a slice or a dynamic array, and frees nothing: `free` it, as before. `min` and `max` are Go's |
| `func init() { ... }` that stops the program with `log.Fatal` when it fails | `init` is Go's, with several to a package, and has no `cant`: it handles an error itself, and a `panic` in it ends the program. Nothing calls it or names it; in a route it is the step `init` |
| `f := t.Field(i)`, then `f.Tag.Get("json")`, `reflect.TypeOf(x).Implements(u)`, `reflect.PointerTo(t)` | the same, and `free(f.Index)` after `Field`, `FieldByName`, `FieldByIndex` and `FieldByNameFunc`, which make the index of the field (or pass `context.temp`); `ValueOf` and the `Value` that reads (`Field`, `Index`, `Elem`, `Int`, `String`, `MapRange`, ...) are there, as a view that owns nothing, and `v.Interface()` of a value that is no pointer makes a copy that `reflect.FreeInterface(i)` gives back, and `MapKeys()` a slice that is freed (a mistake is a panic with Go's text: there is no `recover`; a field of a `//vare:packed` struct that lies at an address that is no multiple of its alignment is read by copying, has no `Addr`, `Slice` or `Set` into an interface, and `CanAddr` is false for it); setting a value is Go's (`Set`, `SetInt`, `SetMapIndex`, `Copy`, `Convert`, `DeepEqual`; a `Value` is settable when it is addressable and not from a field that is not exported), and `New`, `Zero`, `MakeSlice`, `MakeMap`, `Append` and `Swapper` make memory and take the allocator last (`AppendIn` first): give back what they made with `reflect.Free(v)` (and `reflect.FreeData(v)` first, for the elements of a slice), `free(swap)` for `Swapper`; `v.Call(in, a)`, `CallSlice`, `v.Method(i)` and `MethodByName(name)` call a function or a method (the last parameter is the allocator; the results are new memory, `reflect.FreeResults(out)` gives them back; the error of a callee that can fail is the error of `Call`; a method value (and the `Func` of a `Method`) has no `Interface()` and cannot be set, appended, converted or passed as a function value; a program that calls keeps every exported method of the types that it puts into an interface), and `StructOf`, `SliceOf` and `FuncOf`, which make a type while the program runs, never will be. A `reflect.Type` is a key of a map, and a type that only Varemara has is a kind of its own: `reflect.Dynamic`, `CantFunc`, `Vector`, `Mask`, `Error`, `Tag`, `Route` and `Place` |
| `c.Add(2)` for a method of the embedded type `Counter` of `c` | the same: the fields and the methods of an embedded type are found by depth as in Go, `*Meter` satisfies the interfaces that `Counter` does, and in a route the step is `Counter.Add`; `fmt` and `encoding/json` treat embedded fields as Go's do |
| `rw.ReadString('\n')` for a `bufio.ReadWriter`, `zr.Name` for a `gzip.Reader`, `priv.N` for an `rsa.PrivateKey`, `conn.ReadLine()` for a `textproto.Conn` | the same: the library's exported types embed what Go's do (`*Reader` and `*Writer`, `Header`, `PublicKey`, `Reader`, `Writer` and `Pipeline`), and `zr.Header.Name` is the same field |
| `c, err := strconv.ParseComplex(s, 128)` with `c` set beside `ErrRange`, `strconv.FormatComplex(c, 'g', -1, 128)`, `json.Marshal` of a struct with a `complex128` field | `c := try strconv.ParseComplex(s, 128)`, which fails with `Syntax` or `Range` and returns no number (the parts of a number out of range are the metadata `real` and `imag`); `strconv.FormatComplex(c, 'g', -1, 128, context.temp)`; `json.Marshal` fails with `Unsupported` and the metadata `typeName` and `field`, as Go's does with `UnsupportedTypeError`. `fmt` writes and scans complex numbers with every verb, and `math/cmplx` is Go's, with its bits |

## 3. Memory

### M1. Free what you allocate, and say it on the next line.

```vare
// WRONG: the squares are never given back.
func sumWrong(n int) int {
	squares := make([]int, n)
	for i := range squares {
		squares[i] = i * i
	}
	return total(squares)
}

// RIGHT
func sum(n int) int {
	squares := make([]int, n)
	defer free(squares)
	for i := range squares {
		squares[i] = i * i
	}
	return total(squares)
}

func total(values []int) int {
	t := 0
	for _, v := range values {
		t += v
	}
	return t
}
```

The comment of a library function says "Allocates" when its result must be freed, and its last parameter is an allocator. A string is freed with `free(s)`, or `free(s, a)` when the allocator is named (`strings.Free(s, a)` is the same call), and a type that owns memory with its method `Free`.

### M2. `defer` runs at the end of its block, not of the function.

```vare
// WRONG: the if ends, and buf is gone before it is used.
func fillWrong(n int) byte {
	var buf []byte
	if n > 0 {
		buf = make([]byte, n)
		defer free(buf)
	}
	return last(buf)
}

// RIGHT: free of a nil slice does nothing, so the defer stands outside.
func fill(n int) byte {
	var buf []byte
	if n > 0 {
		buf = make([]byte, n)
	}
	defer free(buf)
	return last(buf)
}

func last(b []byte) byte {
	if len(b) == 0 {
		return 0
	}
	return b[len(b)-1]
}
```

`defer free(x)` frees the `x` of that moment: here, the slice after the `if`. Only a dynamic array, a map and an error are freed as they are at the end.

### M3. A function that returns new memory takes an allocator as its last parameter.

```vare
// WRONG: a caller with an arena cannot use it, and the name says nothing.
func initialsWrong(names []string) []byte {
	out := make([]byte, len(names))
	for i, n := range names {
		out[i] = n[0]
	}
	return out
}

// RIGHT
//
// initials returns the first byte of every name.
//
// Allocates: the slice is new memory of a, which the caller frees with
// free(b, a).
func initials(names []string, a mem.Allocator = context.allocator) []byte {
	out := make([]byte, len(names), a)
	for i, n := range names {
		out[i] = n[0]
	}
	return out
}
```

Inside, the working memory that the caller does not get comes from `context.temp`, or is freed before the function returns. A function that can fail frees what it took before it fails: `defer` does that too.

### M4. Never return a view of memory that you free.

```vare
// WRONG: word is a part of line, and line is gone.
func firstWordWrong(text string) string {
	line := strings.ToUpper(text)
	defer free(line)
	word, _, _ := strings.Cut(line, " ")
	return word
}

// RIGHT: a copy of its own.
func firstWord(text string, a mem.Allocator = context.allocator) string {
	line := strings.ToUpper(text)
	defer free(line)
	word, _, _ := strings.Cut(line, " ")
	return strings.Clone(word, a)
}
```

The same for `a[:]` of a dynamic array that grows afterwards, for a slice of an array of the function, and for `err.String("key")`, which lives as long as the error.

### M5. `&T{...}` is memory of this function, not of the heap.

```vare,wrong
type Node struct{ value int }

func newNode(v int) *Node {
	return &Node{value: v} // ERROR "cannot return the address of a literal"
}

// The elements of a slice literal are such memory too: this does not compile.
func defaults() []int {
	return []int{1, 2, 3} // ERROR "cannot return a slice literal"
}
```

```vare
type Node struct {
	value int
	next  *Node
}

// WRONG: the compiler looks at the return only. The list gets a pointer to
// a variable that is gone when push returns.
func pushWrong(list **Node, v int) {
	*list = &Node{value: v, next: *list}
}

// RIGHT
func push(list **Node, v int, a mem.Allocator = context.allocator) {
	n := new(Node, a)
	*n = Node{value: v, next: *list}
	*list = n
}
```

The elements of a slice literal, and the receiver of a method value `x.m`, are hidden variables of the function as well, one for each place in the source. A loop writes the same one in every pass:

```vare
type Counter struct{ n int }

func (c Counter) Get() int { return c.n }

// WRONG: the rows are one array, with what the last pass wrote, and every
// function calls Get with the last counter.
func tableWrong(counters []Counter, rows *[dynamic][]int, gets *[dynamic]func() int) {
	for i := range counters {
		*rows = append(*rows, []int{i, i * 10})
		*gets = append(*gets, counters[i].Get)
	}
}

// RIGHT: each row is memory of its own and each function a clone, which the
// caller frees.
func table(counters []Counter, rows *[dynamic][]int, gets *[dynamic]func() int, a mem.Allocator = context.allocator) {
	for i := range counters {
		row := make([]int, 2, a)
		row[0], row[1] = i, i*10
		*rows = append(*rows, row)
		*gets = append(*gets, clone(counters[i].Get, a))
	}
}
```

`varemara vet` reports the two lines of `tableWrong` (the check `loopshare`): a loop that collects, with `append` or in an element, a slice literal or a method value that its passes share.

### M6. An interface that is kept holds a pointer.

A value that goes into an interface is copied to a hidden variable of this function, one for each place in the source.

```vare
type Animal interface{ Name() string }

type Dog struct{ name string }

func (d Dog) Name() string { return d.name }

// WRONG: every element points at the same hidden variable, and it is gone
// when the function returns.
func collectWrong(names []string, into *[dynamic]Animal) {
	for _, n := range names {
		*into = append(*into, Dog{n})
	}
}

// RIGHT: the dogs are somewhere, and the interfaces point at them.
func collect(dogs []Dog, into *[dynamic]Animal) {
	for i := range dogs {
		*into = append(*into, &dogs[i])
	}
}
```

Passing a value to a parameter of an interface type, `fmt.Println(x)`, is fine: the call is over before the copy is gone.

### M7. Use the temporary allocator for what lives a moment, and empty it.

```vare
// WRONG: every title stays until the program ends.
func drawWrong(frames int) {
	for i := range frames {
		show(fmt.Sprintf("frame %d", i))
	}
}

// RIGHT: the outermost loop of the program empties it.
func draw(frames int) {
	for i := range frames {
		show(fmt.SprintfIn(context.temp, "frame %d", i))
		freeAll(context.temp)
	}
}

func show(s string) { fmt.Println(s) }
```

Do not call `freeAll(context.temp)` in a library function: the memory of the caller is there too.

### M8. A copy of a dynamic array is not another array.

```vare
// WRONG: the caller's array does not see the new length, and its memory
// may be gone when the copy grew.
func addWrong(list [dynamic]int, v int) {
	list = append(list, v)
}

// RIGHT
func add(list *[dynamic]int, v int) {
	*list = append(*list, v)
}
```

A field of a struct is reached through the pointer that the method has: `func (s *Stack) Push(v int)`, never `func (s Stack) Push(v int)`.

### M9. An empty map literal is nil: make a map that a function writes to with `make`.

`map[K]V{}` is no map yet, as `var m map[K]V` is none. A variable and a field get one at the first assignment. A function that is given the nil map panics at its first assignment: `assignment to entry in nil map`.

```vare
// WRONG: seen is nil, and mark panics.
func countWrong(words []string) int {
	seen := map[string]bool{}
	defer free(seen)
	for _, w := range words {
		mark(seen, w)
	}
	return len(seen)
}

// RIGHT
func count(words []string) int {
	seen := make(map[string]bool)
	defer free(seen)
	for _, w := range words {
		mark(seen, w)
	}
	return len(seen)
}

func mark(seen map[string]bool, word string) { seen[word] = true }
```

### M10. `reflect` is the last tool: it costs bytes, memory that you free, and it panics.

Do not write `reflect` where an interface, a type parameter or a `switch x := v.(type)` does the work: those are checked when the program is compiled, and cost nothing. Use it where the types are not known when the code is written (a decoder, a template, a test helper), and know what it costs.

- **Bytes.** A program that imports `reflect` is 40% to 120% larger than the same program without it (a program that prints with `fmt`: 336,920 bytes, 624,408 with `reflect.TypeOf`, 753,184 with a call by name, which keeps every exported method of every type that it puts into an interface). A program that does not import it is as it was.
- **Ownership.** A `Value` is a view and owns nothing. What `reflect` makes is yours: `v.Interface()` of a value that is no pointer is a copy (`reflect.FreeInterface(i)`), `New`, `Zero`, `MakeSlice`, `MakeMap`, `Append`, `Convert` and `Slice` make a block (`reflect.Free(v)`, and `reflect.FreeData(v)` first for the elements), `Call` makes its results (`reflect.FreeResults(out)`), `Field` of a `Type` makes an index (`free(f.Index)`).
- **The allocator** is the last parameter of each of them (`AppendIn` takes it first). Give a function that makes many values an arena, and free the arena once.
- **Panics.** A wrong `Kind`, a value that cannot be set, a call with the wrong arguments: a panic with Go's text, which ends the program (there is no `recover`). Ask first: `Kind`, `CanSet`, `CanInterface`, `IsValid`, `NumIn`.
- **No call through `reflect` in code that has to pass the safety profile** ([section 11](#11-the-safety-profile)): the compiler cannot know what is called and refuses it (SP-11), and `varemara cant` cannot draw it.

```vare
type Item struct {
	Name string
	Qty  int
}

// WRONG: Interface() of a number is a copy from context.allocator that nobody
// frees. The leak is found when a test runs it.
func qtyWrong(x any) int {
	i := reflect.ValueOf(x).FieldByName("Qty").Interface()
	return i.(int)
}

// RIGHT: read the number from the Value; nothing is made. (And when the type
// is known, `x.Qty` of an `Item` needs no reflect at all.)
func qty(x any) int {
	return int(reflect.ValueOf(x).FieldByName("Qty").Int())
}
```

### M11. A template is one arena: `Free` it before you `Parse`, and read its errors as tags.

`text/template` is `reflect` at run time (rule M10 applies: a program that imports it is about 1.9 MB natively, against 0.34 MB for one that prints with `fmt`).

- **Ownership.** `template.New(name)` makes the template, its trees and the copies of its functions in one arena; `tmpl.Free()` gives all of it back. Write `defer tmpl.Free()` right after `New`, because a `Parse` that fails returns no template, and the chain `template.New(n).Parse(text)` loses the one it made.
- **What `Execute` calls leaves nothing.** The functions and methods that a template calls run with the arena of that execution as `context.allocator`; a function whose last parameter is a `mem.Allocator` is called without that argument in the template (`FuncMap{"upper": strings.ToUpper}`).
- **Errors are tags.** `Parse` fails with `Syntax`, `Execute` with `Exec`, with `name`, `line` and `text` as metadata (`err.String("text")` is Go's message), and `cause` (`err.TagOf("cause")`) is the tag of a function of the template that failed. Do not look for `recover`: there is none.
- **Names are checked when it runs.** A misspelt field or method is an error of `Execute`; test every template with data.

```vare
package main

import (
	"fmt"
	"strings"
	"text/template"
)

type Item struct{ Name string }

func render(text string, data any) string {
	tmpl := template.New("t")
	defer tmpl.Free() // WRONG would be: tmpl, err := template.New("t").Parse(text), which loses the template when Parse fails
	if _, err := tmpl.Parse(text); err != nil {
		return "syntax"
	}
	var out strings.Builder
	defer out.Free()
	if err := tmpl.Execute(&out, data); err != nil {
		return "exec"
	}
	return strings.Clone(out.String(), context.temp)
}

func main() {
	fmt.Println(render("{{.Name}}", Item{"tea"}), render("{{.Nme}}", Item{"tea"}), render("{{if}}", nil))
}
```
```output
tea exec syntax
```

### M12. `html/template` escapes by the place of each action: give it the text, never the escaped text, and `Free` the set.

`html/template` is `text/template` that follows the HTML, the attributes, the URLs, the CSS and the JavaScript of the text, and writes the escaper that fits into each `{{ }}` (`<a href="{{.}}">`, `<script>var x = {{.}}</script>` and `<p>{{.}}</p>` are three different escapings of the same value). A program that writes HTML with `text/template` and its own escaping is wrong the first time that a place is missed: use this package for every page.

- **Ownership.** As M11: `defer tmpl.Free()` right after `New`. The set, its text templates and everything that escaping makes (the first `Execute` escapes the whole set) are memory of its arena.
- **Escaping happens at the first `Execute`.** A template cannot be parsed, cloned or given a tree after that: the tag `Executed`. Parse and `Clone` first. `Clone` makes a set of its own.
- **A context that cannot be followed is an error, not an output.** `Execute` fails with the tag `Escape` (and `code`, `name`, `line`, `description`, `text` as metadata) for `<a href="{{if .}}x{{end}}`, `<a href="{{.}}` (a text that ends inside an attribute), and the like, with no output, and fails the same way every time.
- **Do not escape yourself.** `{{.X | html}}` before the last command of a pipeline is the error `ErrPredefinedEscaper`; the types `HTML`, `JS`, `URL`, `CSS`, `HTMLAttr`, `JSStr` and `Srcset` mark text that is already safe, from a source that you trust, and nothing else does.
- **The escapers allocate from the context.** In a template they run in the arena of the execution; called by a program (`template.HTMLEscapeString(s)`) the result is memory of `context.allocator` that the caller frees.

```vare
package main

import (
	"fmt"
	"html/template"
	"os"
)

type Comment struct {
	Author string
	Text   string
}

func main() {
	tmpl := template.New("page")
	defer tmpl.Free()
	_, err := tmpl.Parse(`<p title="{{.Author}}">{{.Text}}</p><a href="/by?name={{.Author}}">more</a>`)
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	// The same text in three places is escaped three ways.
	if err := tmpl.Execute(os.Stdout, Comment{`Ann "the" <b>`, "1 < 2 && 3 > 2"}); err != nil {
		text, _ := err.String("text")
		fmt.Println(text)
	}
	fmt.Println()
	// A place that cannot be followed is refused, before anything is written.
	bad := template.New("bad")
	defer bad.Free()
	_, _ = bad.Parse(`<a href="{{.}}`)
	err = bad.Execute(os.Stdout, true)
	code, _ := err.Int("code")
	fmt.Println(code == int64(template.ErrEndContext), err.HasRoute(route("escapeTemplate.Escape")))
}
```
```output
<p title="Ann &#34;the&#34; &lt;b&gt;">1 &lt; 2 &amp;&amp; 3 &gt; 2</p><a href="/by?name=Ann%20%22the%22%20%3cb%3e">more</a>
true true
```

### M13. A token is a block that you free; the bytes in it that are the decoder's are good until the next `Token`.

`encoding/xml` is `reflect` at run time (rule M10 applies: about 2 MB natively), and has the shape of `encoding/json`: a decoder and an encoder own their buffers and have `Free`, what `Unmarshal` stores is memory of an allocator and `xml.Free(&v)` gives it back, and `Marshal` returns one block.

- **`d.Token()` makes a block** (a start element has its strings and attributes inside it): `xml.FreeToken(tok)` after the token is used. `CharData`, `Comment`, `Directive` and the `Inst` of a `ProcInst` are views of the decoder's buffer, good until the next `Token`: keep them with `xml.CopyToken(tok)` (a block, freed with `FreeToken`) or `bytes.Clone`.
- **`xml.Free(&v)`** for every value that `Unmarshal` or `Decode` filled; `defer` it before the call, since a failure leaves what was decoded until then. A value holds memory of one allocator: do not unmarshal into a struct that has constants in its fields.
- **Embedded structs and pointers to them** are as in Go (their fields are the fields of the outer struct; a nil embedded pointer is skipped by `Marshal` and made by `Unmarshal`), and `Free` gives the pointer back.
- **Errors are tags**: `Syntax` (with `msg` and `line`), `EOF`, `Unsupported`, `TagPath`, and the others that `grep "fail " std/encoding/xml` lists. `err.HasRoute(xml.Decoder.Token.EOF)` is Go's `err == io.EOF`.

```vare
package main

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type Item struct {
	Name string `xml:"name,attr"`
	Text string `xml:",chardata"`
}

func main() {
	r := strings.NewReader(`<list><item name="tea">hot</item><item name="jam">sweet</item></list>`)
	d := xml.NewDecoder(&r)
	defer d.Free()
	for {
		tok, err := d.Token()
		if err != nil {
			break // EOF, or the tag Syntax
		}
		// WRONG would be: keeping t.Name.Local after xml.FreeToken(tok), or never freeing tok.
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local == "item" {
			var it Item
			// The element that Token returned is decoded from its start: DecodeElement reads up to its end.
			if err := d.DecodeElement(&it, &t); err != nil {
				fmt.Println(err.Route())
				xml.FreeToken(tok)
				return
			}
			fmt.Println(it.Name, it.Text)
			xml.Free(&it) // RIGHT: what DecodeElement stored
		}
		xml.FreeToken(tok)
	}
}
```
```output
tea hot
jam sweet
```

## 4. Errors

### M14. An image owns its pixels and has `Free`; a sub-image shares them; a color that `At` gives is a block.

`image` is Go's package with its memory made explicit. `image.NewRGBA(r)` and the other `New` functions make the image and its pixels, and `m.Free()` gives both back (a second call is a double free). An image that is written as a literal owns nothing.

- **`SubImage` shares the pixels and its `Free` does nothing.** Free the parent, never use a sub-image after that, and give the block of the sub-image back with `free(sub.(*image.RGBA))` (or take it from an arena). Never `Free` the parent and then read through the sub-image.
- **A color is a block.** `m.At(x, y)`, `model.Convert(c)`, `palette.Convert(c)` and `uniform.At(x, y)` give a pointer to a block of an allocator: `color.Free(c)` when you are done. In a loop over pixels do not call them; call `RGBAAt`, `GrayAt`, `RGBA64At` and the `Set...` of the type, which take no memory, and `color.ToRGBA(c)` to convert a color without a block.
- **A palette that you build owns its colors** (`color.Copy(c)`; `p.Free()`); an image that uses it does not own it. `palette.Plan9` and `palette.WebSafe` are data: never free them.
- **Decoders hand out images that own their pixels.** `png.Decode(r)`, `gif.Decode(r)`, `jpeg.Decode(r)` and `image.Decode(r)` give an `image.Image` that you free with its `Free` (`img.(interface{ Free() }).Free()` when you only have the interface); a decoded `*image.Paletted` frees its palette too. `image.DecodeConfig(r)` gives a color model that is a block when the format has a palette: `image.FreeConfig(cfg)`. `gif.DecodeAll` gives a `*gif.GIF` that owns its frames: `g.Free()`. A failure is a tag with the text in the metadata `msg` (`Format`, `Unsupported`, `UnexpectedEOF`, ...): ask `err.HasRoute(png.Decode.UnexpectedEOF)`, never the message. Call `DecodeConfig` before `Decode` for input that you do not trust: the image is made from the size of the header, as in Go.
- **`image.NewUniform(c)`** copies `c` (an interface that is a value points into your function); `u.Free()` gives both blocks back. `image.Black`, `image.White`, `image.Transparent` and `image.Opaque` are never freed.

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

	// RIGHT: the sub-image shares the pixels and its Free does nothing; its block
	// is freed as any block is. WRONG would be: sub.Free() alone (a leak), or
	// using sub after m.Free().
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

### M15. A signal that nobody asked for ends the program: ask first, give the channel room, `Stop` before `Free`.

`os/signal` is Go's, for Linux, and a Varemara program does not catch a signal that it did not ask for: `SIGUSR1`, `SIGHUP` and `SIGTERM` end it, where Go's runtime would ignore some of them. So a program that wants a signal calls `signal.Notify` (or `signal.NotifyCancel`) before the signal can come, and never sends itself a signal that it has not asked for.

- **A channel is a `*sync.Chan[os.Signal]`**, and a signal is sent to it without waiting: a full channel drops it. Make it with room for the signals that the program may be late in reading (`sync.NewChan[os.Signal](1)` for a program that waits for one). A channel of size 0 receives nothing unless a thread is receiving at that moment.
- **`Stop(c)` before `c.Free()`.** The library keeps the channel, and sends to it from its own thread, until `Stop` (or `Reset`) has returned. Freeing first is a use after free; `defer c.Free()` then `defer signal.Stop(c)` runs them in the right order. `Notify` makes a block of `context.allocator`, which `Stop` gives back: no `Stop`, a leak.
- **`NotifyCancel` is Go's `NotifyContext`.** `stop := signal.NotifyCancel(os.Interrupt)`, `defer stop.Stop()`, `context.cancel = stop.Token()`: a signal cancels the token, and what is called under it stops at its next `cancel.Check()` or wait. Call `Stop` once, when nothing has the token any more (the functions that were called with it have returned and its threads are joined); it frees the token.
- **Never write a handler.** The handler that the system calls is the library's, and does nothing but note the signal. What you want done on a signal is done by the code that receives it from the channel.

```vare
package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
)

func main() {
	p := os.FindProcess(os.Getpid())

	// RIGHT: ask first, then send; Stop first, then Free.
	c := sync.NewChan[os.Signal](1)
	defer c.Free()
	signal.Notify(c, os.SIGUSR1)
	defer signal.Stop(c)

	// WRONG would be: p.Signal(os.SIGUSR2) here. Nobody asked for SIGUSR2, so the
	// system's action runs, and it ends the program.
	if err := p.Signal(os.SIGUSR1); err != nil {
		fmt.Println(err.Route())
		return
	}
	s, _ := c.Recv()
	fmt.Println(s.String())
}
```
```output
user defined signal 1
```

### M16. A cookie jar owns its entries: `Free` it, pass a list by address, free what `Cookies` returns.

`net/http/cookiejar` is Go's. `cookiejar.New(options, a)` makes the jar in `a`, and everything that `SetCookies` keeps is in `a` too, whichever thread calls it (`Client` calls it from the thread of the request, whose allocator may be another one). `jar.Free()` gives back all of it, when no thread is inside a method any more. What `jar.Cookies(u)` returns is one block of the caller, with copies of the texts: `free(list)`, or `free(list, a)` when `a` was named; the list stays good when the jar changes or is freed.

- **A public suffix list that the jar keeps is an interface**, so it holds a pointer: a value that you write in `Options{PublicSuffixList: suffixes{...}}` is copied to a variable of the function and is gone when the function returns (M6). Make the list a variable that lives as long as the jar and pass its address.
- **No list is not safe.** The package that Go has for the public suffixes is not ported. With a nil list a server for `a.co.uk` can set a cookie for `b.co.uk`; give the jar a list of your own, as below, when the cookies matter.

```vare
package main

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
)

type suffixes struct{ co bool }

func (s *suffixes) PublicSuffix(domain string) string {
	if s.co && (domain == "co.uk" || strings.HasSuffix(domain, ".co.uk")) {
		return "co.uk"
	}
	return domain[strings.LastIndex(domain, ".")+1:]
}

func (s *suffixes) String() string { return "two rules" }

// RIGHT: the list is a variable of the package, and the jar has its address.
var list = suffixes{co: true}

func main() {
	jar := cookiejar.New(&cookiejar.Options{PublicSuffixList: &list})
	defer jar.Free()

	from, err := url.Parse("http://a.co.uk/")
	if err != nil {
		fmt.Println(err.Route())
		return
	}
	defer from.Free()
	jar.SetCookies(from, []*http.Cookie{
		{Name: "mine", Value: "1"},
		{Name: "theirs", Value: "2", Domain: "co.uk"}, // refused: a public suffix
	})

	cookies := jar.Cookies(from)
	defer free(cookies)
	for _, c := range cookies {
		fmt.Println(c.Name, c.Value)
	}
}
```
```output
mine 1
```

### Choosing an asynchronous operation

Check [the library inventory](../std/ASYNC.md#choosing-a-path) before
putting code on the owner thread. Follow callbacks and interface calls.
Use a bounded pool for unknown waits, reserve separate capacity for work
that unblocks a provider, and keep borrowed data through completion.
Check the target with `Loop.Path`. On js/wasm32 use `js.EventLoop`.
Include cancellation, shutdown and an unrelated ready operation in tests.

### Serving HTTP asynchronously

In an inline HTTP/1 handler, register ContinueRequests or ForwardResponse before committing headers and return immediately. Transfer only owned requests on success. Never retain temporary captures. Keep the pool, client and upload buffers alive until the server drains. Bound reply sizes. Use an ordinary worker for a streaming inbound body.

Use `Server.Async` for HTTP/1 on TCP or TLS. Choose a TLS entry point for HTTPS. Select HTTP/2 explicitly through Server.Protocols for TLS or UnencryptedHTTP2 for cleartext prior knowledge. Bound buffered requests with `MaxBodyBytes`, size `HandlerWorkers` for blocking work and expect 503 when the queue fills. Inline handlers run on the I/O loop and must never block. Use ResponseController on workers for flush, deadlines and duplex. For HTTP/1 upgrades use Hijack on a worker or Takeover on the loop before writing. Transfer ownership once and preserve the buffered prefix. For inline events return after ContinueResponse succeeds. Keep only owned data across callbacks and free it in Release. On registration failure free it yourself. Check write errors including `ResponseTooLarge`. For both server modes, register fallible functions with `HandleCant` and map known routes in `Server.ErrorHandler` before committing a response. The hook borrows the error. Keep routes and metadata private. Drain with `Shutdown` and join with `Free` outside the handler.

### M17. HTTP/2 is chosen by the handshake: a handler is the same, and its request is good until it returns.

`net/http` speaks HTTP/2 over TLS when both sides offer `h2` (Go's rules: a server of `ServeTLS` or an `httptest` server with `EnableHTTP2`, a client of the default `Transport`). The handler is Go's; what changes is how long things live and how many run at once.

- **The request, its body and the `ResponseWriter` of a handler are good until it returns.** A handler that gives them to a thread that outlives it (or to a closure that is kept) reads memory that is gone: join the threads it starts, as for HTTP/1 (T2). Copy what you keep.
- **Many handlers of one connection run at the same time**, each on a thread, at most `MaxConcurrentStreams` (250). What they share is behind a lock (T3); `context.allocator` of a handler is the server's `Memory`.
- For HTTP/2 CONNECT use an async worker. Flush 200 before the first Read, read from Request.Body and write to the response. A tunnel occupies one worker. Leave room for other handlers. Never retain the writer past the callback. Inline mode refuses open tunnels.
- **A connection of HTTP/2 cannot be hijacked** (`Hijack` fails, as in Go), and `http.ErrAbortHandler` is not a panic here (there is no `recover`): a response that must be cut off is cut off by the handler returning early.
- **A client frees in this order:** `res.Body.Close()` (or `res.Free()`, which closes), then `Transport.Free()`. A `Transport` that is freed with a request in flight is a use after free.

```vare
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

func who(w http.ResponseWriter, r *http.Request) {
	// RIGHT: nothing of r is kept past the return.
	_, _ = fmt.Fprintln(w, r.Method, r.URL.Path, r.Proto)
}

func main() {
	ts := httptest.NewUnstartedServer(http.HandlerFunc(who))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	defer ts.Free()
	for _, path := range []string{"/a", "/b"} {
		res, err := ts.Client().Get(strings.Concat(context.temp, ts.URL, path))
		if err != nil {
			fmt.Println(err.Route())
			return
		}
		_, _ = io.Copy(os.Stdout, res.Body)
		res.Free()
	}
}
```
```output
GET /a HTTP/2.0
GET /b HTTP/2.0
```

### E1. A function lists what it can't do itself, and only that.

```vare,wrong
func read(name string) int cant NoName {
	if name == "" {
		fail NoName("a file needs a name")
	}
	return len(name)
}

func load(name string) int cant NoName { // ERROR "tag NoName is declared and never used"
	return try read(name)
}
```

`load` passes an error on and makes none: it is `func load(name string) int cant`. Nobody has to know by heart what comes through: `varemara cant dir load` draws it.

### E2. Fail where the thing fails. Never in a helper that builds errors.

```vare
// WRONG: every error has the tag and the route of the helper.
func refuse(amount int) cant Refused {
	fail Refused("refused", amount: amount)
}

func withdrawWrong(balance, amount int) cant {
	if amount > balance {
		try refuse(amount)
	}
}

// RIGHT
func withdraw(balance, amount int) cant NotEnough {
	if amount > balance {
		fail NotEnough("not enough money", amount: amount, balance: balance)
	}
}
```

Give the pairs that a test or a reader needs to know why: the value that was refused, and the limit. The message is a constant, so nothing is formatted into it.

### E3. Pass an error on with `try`, untouched.

```vare
func find(id int) string cant NotFound {
	if id != 1 {
		fail NotFound("no such user", id: id)
	}
	return "ann"
}

// WRONG: says nothing new, and hides what find said.
func greetWrong(id int) string cant GreetFailed {
	name, err := find(id)
	if err != nil {
		fail GreetFailed("cannot greet")
	}
	return name
}

// RIGHT
func greet(id int) string cant {
	return try find(id)
}

// RIGHT: something is done first. fail does nothing when err is nil.
func greetAndCount(id int, misses *int) string cant {
	name, err := find(id)
	if err != nil {
		*misses++
	}
	fail err
	return name
}
```

There is no wrapping. Do not replace the error of another function with a tag of your own only to say where it happened: the route says that. Replace it when the caller shall not know what is below, and then put what matters in the pairs.

### E4. Decide by tag or by route, never by message.

<!-- vare
func find(id int) string cant NotFound { if id != 1 { fail NotFound("no such user") }; return "ann" }
func friend(id int) string cant { return try find(id + 1) }
func greet(id int) string cant { if id > 1 { return try friend(id) }; return try find(id) }
-->
```vare
func status(id int) int {
	_, err := greet(id)
	// WRONG: a message is for people, and may be changed by anybody.
	if err != nil && err.Message == "no such user" {
		return 404
	}
	// RIGHT
	switch err {
	case nil:
		return 200
	case greet->friend->find.NotFound: // the friend is not there
		return 409
	case find.NotFound: // nobody is there, by any other way
		return 404
	}
	return 500
}
```

In a `switch` the longer route stands first: the first case that holds is taken.

`err.Tag`, `err.HasRoute(...)` and everything else of an error that is nil is a panic. Ask `err != nil` first, or use `switch err`, which has a `case nil`. Only a test may leave it out: `if !err.HasRoute(...)` ends the run with the name of the test when no error came.

### E5. Never drop an error because the compiler is content with `_`.

`_ = f()` is for an error that truly does not matter, such as that of `Close` after reading. In everything else use `try`, or look at the error.

```vare,wrong
func flush() cant NoRoom { fail NoRoom("no room") }

func main() {
	flush()       // ERROR "the error of flush is not used"
	defer flush() // ERROR "the error of flush is not used"
}
```

### E6. An error has one holder. To keep one that you were lent, clone it.

```vare,wrong
type Log struct{ last error }

func (l *Log) note(err error) {
	l.last = err // ERROR "Clone"
}
```

```vare
type Log struct{ last error }

func (l *Log) note(err error) {
	l.last = err.Clone() // frees the one that was there
}

func (l *Log) Free() { free(l.last) } // a field is not freed by itself
```

An error that you find in an `any`, with `err, ok := v.(error)` or a type switch, is lent too: the interface still holds it.

An error in a variable of a function needs no `free`: it goes with its block. After `return err`, `fail err` or `x = err` the variable is nil.

### E7. A method that cannot fail has no `cant`, also behind an interface that has it.

A method without `cant` satisfies a method of an interface with `cant` when the parameters and the results are the same; the other way round is refused. So write `cant` on a method only when it can fail. On the value the call takes no error; through the interface it is a cant call whose error is nil; the value `b.Write` is a `func([]byte) int`, not a `func([]byte) int cant`.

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

## 5. Routes in tests

### R1. Assert the whole route from the function that the test calls.

<!-- vare
type Repo struct{ emails [dynamic]string }
func (r *Repo) Save(email string) cant Exists {
	for _, e := range r.emails { if e == email { fail Exists("used", email: email) } }
	r.emails = append(r.emails, email)
}
type Service struct{ repo Repo }
func (s *Service) SignUp(email string) cant { try s.repo.Save(email) }
-->
```vare
func TestSignUpTwice(t *testing.T) {
	var s Service
	defer free(s.repo.emails)
	_ = s.SignUp("a@b.c")
	err := s.SignUp("a@b.c")

	// WRONG: any error will do.
	if err == nil {
		t.Error("no error")
	}
	// WRONG: what failed, but not by which way. It does not count as a test
	// of the tag.
	if err.Tag != Repo.Save.Exists {
		t.Error("another error")
	}
	// RIGHT: the whole route, and what the error knows. The message prints
	// the route that it was.
	if !err.HasRoute(Service.SignUp->Repo.Save.Exists) {
		t.Fatalf("unexpected path: %s", err.Route())
	}
	if email, _ := err.String("email"); email != "a@b.c" {
		t.Errorf("email = %q", email)
	}
}
```

`varemara test` fails with `untested tags:` as long as a tag of the package has no test that asks for it by its route. Write the missing test. Do not turn the list off with `-no-ledger`.

### R2. A route is written without quotes, and without packages.

<!-- vare
func f1() cant Empty { fail Empty("empty") }
func f2() cant { try f1() }
func f4() cant { try f2() }
-->
```vare
func TestF4(t *testing.T) {
	err := f4()
	// WRONG: compiles after f2 is gone, and then never holds.
	if !err.HasRoute(route("f4->f2->f1.Empty")) {
		t.Error("another way")
	}
	// RIGHT
	if !err.HasRoute(f4->f2->f1.Empty) {
		t.Errorf("unexpected path: %s", err.Route())
	}
}
```

With quotes it is a string, and nothing checks it. The compiler refuses a literal with a step that cannot call the next: that mostly means that the code was changed and the test was not. A step in the middle cannot be left out: `f4->f1` is not in `f4->f2->f1`.

### R3. A test frees what it makes.

`t.Errorf("%s", err.Route())` needs no care, since a route is in `context.temp`, which is emptied after every test. Everything from `context.allocator` is freed, or the test fails with `leak:` and the route that allocated it. Do not answer that with `-no-leak-check`: most often the package leaks, and not the test.

A test that frees an address that is no block in use fails with `bad free:` and the route. To learn whether it freed one block twice, or freed what `FreeAll` or a `Resize` had given back, or freed something inside a block, or something that was never a block, run it again with `varemara test -mem-history 16 dir/...`: the report then names the mistake (`double free`, `free after resize`, `free after freeAll`, `bad free`) and has a line for the allocation, the first release and the wrong operation, each with the route and the position `file:line:column` of the call, and a leak line ends with `at file:line:column` of the allocation. Read the positions: two frees in one function are two lines. `unavailable` is a position that is not known (the growth of a dynamic array, the memory of an error); the route is still there. The count is the number of releases that are kept; the default, 0, keeps none. A read or a write of freed memory is found with `varemara test -sanitize -mem-history 16 dir/...`: after the report of the sanitizer the lines `allocated`, `released` and `accessed` say which block it was and where; `unavailable` there means that the history did not know the block, never another block.

Before a test runs, `varemara vet dir/...` finds some of the same mistakes in the source of the packages (it does not read the files `_test.vare`: a mistake in a test is for the test's report to find): a block freed twice (`doublefree`), used after its free (`useafterfree`), freed through an allocator that is not the one that gave it (`wrongallocator`), freed as a view or as the address of a variable (`viewfree`), or given back after a `defer free` has released it or as the address of a local (`stackescape`); a block or a view of one is also stale after the arena that gave it was reset, freed all or destroyed (`ar.Reset()`, `freeAll(context.temp)`), which `useafterfree` says (a deferred one too: `defer ar.Destroy()` and `return p` of its block is a `stackescape`). A loop body is followed a second time when the first turn released a block that was made before the loop (`for { free(p) }` is a double free if the loop turns twice; the second walk covers nothing that the body makes in each turn), and a copy of a map or of a dynamic array (`m2 := m`) is stale after `free(m)`, which leaves nil only `m`. A finding is evidence on one path, and no finding is no proof: it follows one function in the order of its statements and says nothing for a parameter, a result of a call, a free in one arm of an `if`, or a variable whose address is taken. Fix what it names; to keep a line that is meant, end it with `//vare:vet-ignore <check> <the reason>`, and never write the comment without the reason.

A function may state what it does with a pointer, a slice or a string parameter and what its results are, in lines of its documentation comment (SPEC §27.5): `// vet:borrow data`, `// vet:own data`, `// vet:result 1 own`, `// vet:result 1 borrow data` (results numbered from 1, without the error of `cant`). Write one only after reading the body: it is a promise that `varemara vet` holds the function and its callers to, not a guess. The check `ownership` reports a contract that is wrong at its line (no such parameter, a type other than a pointer, a slice or a string, a contradiction, a borrowed result of a parameter that is not borrowed); a wrong clause is no fact, so fix it rather than silence it. At a call of a function with a contract, free or give on what a `vet:result 1 own` result gives you on every way out; never touch what you gave to a `vet:own` parameter again, even through a copy and even when the call failed; and treat a `vet:result 1 borrow p` result as a view of your argument: never free it, never give it to an owner, and do not use it after the block of the argument is freed. The library declares what it can (`varemara doc strings.Join` shows the lines `vet:`): free what a `vet:result 1 own` function of it gives you, or give the call `context.temp` or an arena, for whose blocks `vet` does not ask. A function of the library without a clause for its result says in its documentation whose the memory is: read it before you free. A contract cannot say that ownership depends on the way (new or the argument, taken only on success) nor anything of what a block holds: leave such a function without the clause and say it in its documentation.

`varemara vet -checks missingownership dir/...` (it is not run by default; combine it as `-checks missingownership,ownership`) lists each parameter and result of a pointer, a slice or a string that no valid clause decides. Use it to find what to decide, one function at a time, after reading the body: for `// vet:borrow src` alone on `func CopyInto(dst []byte, src []byte) []byte`, which copies into `dst` and returns it, add `// vet:borrow dst` and `// vet:result 1 borrow dst`. Never add a clause only to empty the list, and never guess one from a name; a slot that no clause can describe (a view of the receiver) gets `//vare:vet-ignore missingownership <reason>` or stays on the list.

Run `varemara vet` and the tests with `-mem-history 16`, and under `-sanitize` where gcc or clang is there: `vet` does not see what a block holds, a growth that gives memory back, nor a mistake of the compiler, and the runtime tools see only the paths that the tests take. A clean run of one is no proof that the other would be clean.

To say what the history costs for a package, run the same `varemara test` with `-mem-history 0`, `16` and `1024`, alternating (`0 16 1024 0 16 1024 ...`, three rounds or more), with `/usr/bin/time -f "%e s, peak %M KB"` and `uptime` beside each run, and report the spread and the load with the numbers: on a shared machine the load moves a run more than the count does.

### R4. A test that needs a package which imports yours says `package x_test`.

A test file of `package x` is a part of `x`: it cannot import what imports `x`, and in a package that `testing` imports it cannot import `testing`. That is `import cycle`. Do not move such a test into another directory, and do not copy the helper that it wanted: put it into a file `_test.vare` with `package x_test`, which imports `x` and sees what `x` exports. In such a file a route of one step names the package, `err.HasRoute(stack.Stack.Pop.Empty)`, since it is an expression; a route with arrows names none, as everywhere (R2).

<!-- vare
package stack

type Stack struct{ items [dynamic]int }

func (s *Stack) Pop() int cant Empty {
	if len(s.items) == 0 {
		fail Empty("the stack is empty")
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v
}
-->
```vare,outer
package stack_test

import (
	"example.org/kit/stack"
	"testing"
)

func TestPopEmpty(t *testing.T) {
	var s stack.Stack
	_, err := s.Pop()
	if !err.HasRoute(stack.Stack.Pop.Empty) {
		t.Errorf("unexpected path: %s", err.Route())
	}
}
```

The ledger of R1 is that of `x`: its tags count, asked for by a test of either package.

### R5. Lock the functions whose failures are a promise, and never write the lock again to make a test pass.

What a function can't do is a promise to its callers: they handle `Empty` and `Full`, and a new tag below the function is a failure that none of them has met. `varemara cant -lock . Pay` writes the tree of `Pay`, as `varemara cant . Pay` draws it, into the file `cant.lock` beside the package, and `varemara test` compares the file with the program when every test has passed (`varemara cant -check` does it alone). Lock the functions that other packages call, an interface's methods that callers handle, the entry points of a service; not every function.

```
$ varemara cant -lock . UserService.CreateUser
$ varemara test .
cant.lock: the tree of UserService.CreateUser changed
- UserService.CreateUser
- └── UserRepo.Save
-     └── [Exists]
+ UserService.CreateUser
+ └── UserRepo.Save
+     ├── [Exists]
+     └── [TooLong]
FAIL
FAIL	example.org/shop/users
```

When the tree changed on purpose, write the file again with `varemara cant -lock -all .` and read the difference of `cant.lock` as a reviewer would: every line that is new is a failure that the callers have to meet. When it changed and you did not mean it, the code is wrong, and the file stays. Never write the file again, never delete a part, and never use `-no-lock` to make a test pass: the test that fails is the one that does its work. A lock of a function that is gone is `cant.lock: no function Pay`; delete its part by hand, which is a change that a review sees.

### R6. Ask `varemara routes` which routes your tests run without checking, and check them.

The ledger asks for a test of every tag; a tag that three routes reach needs three checks, and the ledger does not count them. `varemara routes -unasserted ./...` lists, below each test, every route of an error or an outcome that it made happen and no test asked for (`ran ... not checked`), with the `file:line:column` of its `fail` or `grow`; `-missing` adds those that no test runs. For a program, `-json -` has the same with `status` and `place` for each route. The repair of a route that ran is in the test that ran it: it already makes the failure or the event, and asks too little.

```
// Before: ran, not checked. Any error passes.
if err == nil {
	t.Fatal("no error")
}
// After: checked, with every step of the route.
if !err.HasRoute(Parse->parseLine->parseValue.BadNumber) {
	t.Errorf("unexpected path: %s", err.Route())
}
```

For an outcome, ask the tree that the test recorded: `tree.HasRoute(Process->release.Released)`. Never add a test that only calls a function to make a route run, and never ask for a route the test does not mean: a check is a statement of what the code must do (O5, O6). A route of the library that no test can provoke here (a thread that the system does not give) stays `not run`. A route that ends in `*` depends on what the caller passes in: check the routes below it that a test ran. The events of something that is passed in have no routes: the report names the functions that call it, and an event there needs a test only when the user or the specification asks for it. Look at the list "No test reaches these functions" before both: those functions have no route at all until a test calls them. This is no coverage of statements: a route that is checked says nothing of the lines beside it, and 100% of routes is not the specification (rule 9 of section 11). The tag ledger asks for a test of each tag; `varemara routes` counts each way to it, and a check of a shorter end does not check the longer route. Read "Ran and not counted" too: an error passed back through `Thread.Join` and a run that repeats a recursive function are there, not in the counts, and a test of them is still worth writing. In CI, keep the JSON of the main branch and run `varemara routes -baseline main.json -fail-on-regression ./...` on a change (`docs/ROUTES.md`, "In CI").

## 6. Outcomes

### O1. The function that begins a frame sets `context.fate`.

<!-- vare
type Orc struct{ hp int }
func (o *Orc) hurt(damage int) grows Damaged { o.hp -= damage; grow Damaged(damage: damage, hp: o.hp) }
-->
```vare
type World struct {
	fate *destiny.Tree
	orc  Orc
}

func (w *World) Step() {
	context.fate = w.fate // the routes of the leaves start at World.Step
	defer w.fate.Tick()
	w.orc.hurt(3)
}

func TestStep(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	w := World{fate: tree, orc: Orc{hp: 10}}
	w.Step()
	hits := tree.Find(World.Step->Orc.hurt.Damaged, context.temp)
	if len(hits) != 1 {
		t.Fatalf("not in the tree:\n%s", tree.String())
	}
	if hp, _ := hits[0].Int("hp"); hp != 7 || w.orc.hp != 7 {
		t.Errorf("hp = %d on the leaf, %d in the game", hp, w.orc.hp)
	}
}
```

Then the routes are the same whether a test or a window calls `Step`.

### O2. An outcome is grown where it happens, and carries what it was decided from.

`grow Damaged(damage: d, hp: o.hp)`, not `grow Damaged()`. A test asks for the route, for the values on the leaf (`leaf.Int("hp")`), and for the state of the game.

### O3. `branch` is for one function that plays many parts.

A function that walks a behaviour tree or a machine of states calls `branch(node.name)` first. The names come from a fixed set: never put a number or the name of a person into one. `branch` may not stand in a loop: make the body a function.

### O4. Ask a recording with `varemara destiny`, not with a program.

A file that `tree.Dump` wrote answers from the command line why something happened. Before you write a program that loads one, or read the JSON, ask:

```
varemara destiny -tags game.destiny                      # what there is, and how often
varemara destiny -counts game.destiny Orc                # by which routes
varemara destiny -around Died -before 3 game.destiny     # what led to it
varemara destiny -where orc=Zug -last 10 game.destiny    # how it ended for one of them
```

`-h` lists the flags. The exit code is 1 when a file could not be read to its end; what could be read is printed all the same.

### O5. A right route does not show that all of it happened.

`Worker.Step->Worker.complete.Completed` is in the tree when `complete` grew it, also when one of the things that completing has to do was never written. `untested tags:` cannot see that: it knows the tags that are in the code, and a line that is missing has none. Only an assertion that comes from the specification finds it.

So, before you write the function, list from the specification every effect of the operation: what is added, what is used up, what is counted, marked, cleared, sent or recorded, and which limits hold. Then write the test from that list, before the function, and not from what the function does.

```vare
type State struct {
	done, streak, quota, notices int
	finished, waiting, current   int // current is a job, 0 is none
}

type Worker struct {
	fate  *destiny.Tree
	state State
}

func (w *Worker) Step() cant {
	context.fate = w.fate
	try w.complete()
}

// The specification of completing a job: one more is done, one more in a row, the
// quota grows by 10 and is at most 50, one notice is to be sent, the job is
// marked as finished, and no job is current.
//
// WRONG: the notice is missing.
func (w *Worker) complete() cant NoJob grows Completed {
	s := &w.state
	if s.current == 0 {
		fail NoJob("no job is current")
	}
	s.done++
	s.streak++
	s.quota += 10
	if s.quota > 50 {
		s.quota = 50
	}
	s.finished |= 1 << s.current
	grow Completed(job: s.current, done: s.done)
	s.current = 0
}

// WRONG: passes. It asks for the route, and for what the code was seen to do.
func TestCompleteWeak(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	w := Worker{fate: tree, state: State{current: 2}}
	if err := w.Step(); err != nil {
		t.Fatal(err)
	}
	if !tree.HasRoute(Worker.Step->Worker.complete.Completed) {
		t.Error("nothing was completed")
	}
	if w.state.done != 1 || w.state.streak != 1 || w.state.quota != 10 {
		t.Errorf("%+v", w.state)
	}
}

// RIGHT: fails, and shows notices:2 where 3 is wanted.
func TestComplete(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	// No field starts at zero, and the quota is near its limit.
	w := Worker{fate: tree, state: State{done: 500, streak: 3, quota: 45,
		notices: 2, finished: 0b0010, waiting: 4, current: 2}}
	// Every field afterwards, from the specification.
	want := State{
		done:     501,    // one more
		streak:   4,      // one more in a row
		quota:    50,     // +10, at most 50
		notices:  3,      // one notice to send
		finished: 0b0110, // job 2 is finished
		waiting:  4,      // not named: as before
		current:  0,      // no job is current
	}
	if err := w.Step(); err != nil {
		t.Fatal(err)
	}
	if w.state != want {
		t.Errorf("state %+v, want %+v", w.state, want)
	}
	hits := tree.Find(Worker.Step->Worker.complete.Completed, context.temp)
	if len(hits) != 1 {
		t.Fatalf("not once in the tree:\n%s", tree.String())
	}
	job, _ := hits[0].Int("job")
	done, _ := hits[0].Int("done")
	if job != 2 || done != 501 {
		t.Errorf("the leaf has job %d, done %d", job, done)
	}
}

// RIGHT: what is refused changes nothing, and nothing grows.
func TestCompleteWithoutJob(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	before := State{done: 500, quota: 45, notices: 2, waiting: 4}
	w := Worker{fate: tree, state: before}
	err := w.Step()
	if err == nil || !err.HasRoute(Worker.Step->Worker.complete.NoJob) {
		t.Errorf("Step: %v", err)
	}
	if w.state != before || tree.Len() != 0 {
		t.Errorf("state %+v, %d leaves", w.state, tree.Len())
	}
}
```

`want` is written out and not copied from the state before, so that each field is decided. Comparing the whole struct then finds what is missing and what changed without cause. A field with a slice or a map cannot be compared with `!=`: compare it on a line of its own.

### O6. One good case is not the specification.

Also test:

- every limit below it, at it and above it: here a quota of 39, 40 and 41;
- every refusal: the route of the error, the state as before, no leaf;
- the same thing twice in a row: a counter, a flag that is set already;
- two things in one step (a completion and a cancellation of the same job): which goes first, and that neither loses what the other did.

Then take out the line of one effect at a time and run the tests: one must fail for each. An effect that can be taken out unnoticed is not tested.

### What the library records, and JSON

The library grows outcomes of its own (SPEC §17.5): behind every call that reaches the outside, a leaf on the tree that the context has. A program does not have to write any of them for a file, a connection, a program, a thread or a step of HTTP or TLS, and a test sees them. `examples/recording` is a program with a test that follows the ten rules below.

#### L1. The library grows an outcome where it touches the outside. A test that sets `context.fate` sees it, and needs nothing else.

```vare,fragment
tree := destiny.NewTree()
defer tree.Free()
context.fate = tree
data := try os.ReadFile("settings", context.temp)
println(len(data), tree.Len()) // the leaves of the open, the read and the close
```

The leaf is at the function that did the thing, behind the call that worked: `ReadFile->Open->OpenFile.Opened`. A call that failed grows nothing: it is an error with its route (L5).

#### L2. Ask the tree what the code did to the outside, by its route. Do not make a fake of the file system or of the network.

```vare,fragment
tree := destiny.NewTree()
defer tree.Free()
context.fate = tree
_ = os.WriteFile("out", strings.Bytes("done", context.temp), 0o644)
if !tree.HasRoute(WriteFile->File.Write.Written) {
	println("the file was not written:", tree.String())
}
if tree.HasRoute(os.Remove.Removed) {
	println("it removed a file, and was not asked to")
}
```

A test then shows that the code did the thing, and also what it did not do: no connection was made, nothing was written, the file was not removed. A fake shows neither, and goes out of date.

#### L3. In your own code, grow an outcome in every function that touches the outside through something that the library does not see, and where your program decides something that a reader of a recording wants to know. A function that only calls others that grow needs none.

<!-- vare
func deviceRead(id int) int { return id * 2 } // in a real program: a function of C
-->
```vare
// sample asks a device that the library knows nothing of.
func sample(sensor int) int grows Sampled {
	value := deviceRead(sensor)
	grow Sampled(sensor: sensor, value: value)
	return value
}

// average only calls sample: its leaves are those of sample, at average->sample.
func average(sensors []int) int {
	total := 0
	for _, id := range sensors {
		total += sample(id)
	}
	return total / len(sensors)
}
```

#### L4. A value says which thing and how much: a name, an address, a count, a code. It is a bool, a number, a string or a tag, and a pointer cannot be one. Never the content.

<!-- vare
func send(name string, key []byte) cant {}
-->
```vare
func upload(name string, key []byte, body []byte) cant grows Uploaded {
	try send(name, key)
	// RIGHT: which thing, and how much.
	grow Uploaded(name: name, bytes: len(body))
	// WRONG, and never in a recording: the bytes, the key, a password, a header, the query of a URL,
	// the arguments of a program that was started, a value of the environment.
}
```

A recording is a file that leaves the machine (`Dump`, `Json`), and whoever reads it must not find in it what the program was trusted with. A descriptor or the id of a process is no value either: it differs from run to run and names nothing.

#### L5. A failure is an error with its route, and no outcome. Do not grow `Failed`.

```vare
func load(name string) cant NoName grows Loaded {
	if name == "" {
		fail NoName("no name was given") // an error, with its route; nothing is grown
	}
	grow Loaded(name: name)
}
```

An outcome says that something happened. What did not happen is the error, and the tree shows it as the leaves that are not there (L2).

#### L6. Free a tree only when nothing can still grow on it. Join the threads that were started under it, and shut a server down, first.

```vare,fragment
tree := destiny.NewTree()
defer tree.Free() // runs last
mux := http.NewServeMux()
defer mux.Free()
ts := httptest.NewServer(mux)
defer ts.Free() // its threads end here, before the tree goes
context.fate = tree
```

A thread keeps the tree of the function that started it. A call that is deferred above the tree (`defer os.RemoveAll(dir)` before `tree := destiny.NewTree()`) runs behind its `Free` with the tree still in the context, and grows on a tree that is gone.

#### L7. The reads and the writes of a busy program are many leaves. Cut a tree with `Without` and `Only` before you print it, and stop the recording below a function with `context.fate = nil` where a part is of no interest.

<!-- vare
func compress(name string) cant {}
-->
```vare,fragment
tree := destiny.NewTree()
defer tree.Free()
context.fate = tree
try compress("big.log")
context.fate = nil // what comes after is not of interest

quiet := tree.Without(os.File.Read.Read)
defer quiet.Free()
println(quiet.String())
```

`Only(route)` is the other way: the leaves below one function, or with one tag. Both give a new tree, which is freed.

#### L8. `runtime`, `mem`, `sync`, `destiny` and `testing` grow nothing, and code that an allocator calls must not grow.

An allocator that grew a leaf would allocate in order to say that it did, and a lock that grew one would take itself. So the thread of a `sync.WaitGroup` has no leaf, and the memory that a tree takes comes from its allocator without one. Do not write `grow` in a method of an allocator.

#### L9. `err.Json()`, `leaf.Json()` and `tree.Json()` write JSON. `errors.FromJson`, `tree.LeafFromJson` and `destiny.TreeFromJson` read it back.

```vare,fragment
tree := destiny.NewTree()
defer tree.Free()
data := tree.Json(context.temp)
back := try destiny.TreeFromJson(data, context.temp)
defer back.Free()
println(back.Len() == tree.Len())
```

`encoding/json` does not do it by itself: a struct with an error in it is written field by field. What goes out is every value of the error or of the leaf, so L4 holds for the values of a `fail` too when its error may leave the program: `fail NotFound("no such user", name: name)` has the name in the text that is sent.

#### L10. An error that was read back is an error: hold it, ask it, pass it on with `fail`. JSON from outside is not to be trusted.

<!-- vare
func hearFrom(data []byte) error { return nil }
-->
```vare
// relay passes on an error that another program wrote.
func relay(data []byte) cant Malformed {
	e, bad := errors.FromJson(data) // not in context.temp: the error goes to whoever has this function, maybe on another thread
	if bad != nil {
		fail Malformed("not an error")
	}
	fail e // as it is: its tag and its route are the other program's
}
```

Its tag is your program's tag when your program has one tag of that name at that function. Otherwise ask it by its route, which is matched as text, and do not keep its tag longer than the error. `FromJson` refuses what is too large, and a tag or a route that the text carries is a claim of whoever sent it: do not make a decision of safety on it.

## 7. Closures

### C1. A closure is good while its variables are. One that is kept is cloned, and freed.

```vare
type Button struct{ clicked func() }

// WRONG: name is gone when setUp returns.
func setUpWrong(b *Button, name string) {
	b.clicked = func() { fmt.Println("clicked", name) }
}

// RIGHT
func setUp(b *Button, name string) {
	b.clicked = clone(func() { fmt.Println("clicked", name) })
}

func (b *Button) Free() { free(b.clicked) }
```

The compiler refuses only `return func() { ... }` with variables of the function. It does not see a closure that is stored in a field or sent to a queue.

### C2. A clone has copies. What it changes, the original does not see.

A counter that both shall see is behind a pointer: `total := &sum`, and the literal uses `total`.

## 8. Threads

### T1. A thread gets a clone of its function: give it pointers to what it changes.

The pointer is made outside the literal. `&x` inside it is the address of the clone's copy of `x`, so `func() cant { work(&x) }` writes to a copy that nobody reads.

```vare
// WRONG: the thread counts in its own copy, and sum stays 0.
func countWrong(n int) int cant {
	sum := 0
	t := try thread.Start(func() cant { for i := range n { sum += i } })
	fail t.Join()
	return sum
}

// RIGHT: read it after Join, or behind a sync.Mutex.
func count(n int) int cant {
	sum := 0
	into := &sum
	t := try thread.Start(func() cant { for i := range n { *into += i } })
	fail t.Join()
	return sum
}
```

### T2. Join every thread, and look at what it can't do.

`fail t.Join()` passes the error on and does nothing when there is none. `Detach` is for a thread whose errors nobody needs.

### T3. Threads that share an arena share it behind a lock.

`context.allocator` is the same for a thread and its starter. The heap is safe for several threads. An arena, a pool and a buffer are not: use `mem.NewLocked(arena)`, or give the thread an arena of its own. `context.temp` is always its own.

### T4. An error goes through a channel as a clone, and whoever receives it frees it.

### T5. Join a pool with `Close` before the tree and the allocator of its tasks go.

A task that is given to a `thread.Pool` has the allocator, the tree (`context.fate`) and the cancel token of the function that gave it, and it may run after that function has gone on: a task waits in a list until a thread is free. `Close` waits for all of them, ends the threads and frees the pool: call it, and look at the error that it gives back, before you free what the tasks use. Take a pool for many short tasks and `thread.Start` for one long one; give the tasks pointers to what they change, as for T1; never call `Wait` in a task of the same pool, and never use a pool after `Close`. Only the function given to `Go` is cloned, at the call of `Go`: a literal that the task makes later and that uses only variables of the function around the task still sees the originals, which the thread of the pool reads while that function goes on, so a task that gives a task copies what the literal needs into a variable of its own.

```vare
func work() cant grows Worked {
	grow Worked()
}

// WRONG: the tree is freed while tasks that wait still grow leaves on it.
func spreadWrong() cant {
	pool := try thread.NewPool(4)
	tree := destiny.NewTree()
	context.fate = tree
	for range 100 {
		pool.Go(work)
	}
	tree.Free()
	fail pool.Close()
}

// RIGHT: the pool is closed first; the tree goes when the function ends.
func spread() cant {
	pool := try thread.NewPool(4)
	tree := destiny.NewTree()
	defer tree.Free()
	context.fate = tree
	for range 100 {
		pool.Go(work)
	}
	fail pool.Close()
}
```

```vare
// RIGHT: k is a variable of the task, so the literal that uses it sees the copy that the task has.
func nestedRight(pool *thread.Pool, total *atomic.Int64) {
	for n := 1; n <= 100; n++ {
		pool.Go(func() cant {
			k := n
			pool.Go(func() cant { total.Add(int64(k)) })
		})
	}
}

// WRONG: the inner literal uses only n, pool and total of the function around: it sees the
// originals, and the thread of the pool reads n while the loop changes it (a data race).
func nestedWrong(pool *thread.Pool, total *atomic.Int64) {
	for n := 1; n <= 100; n++ {
		pool.Go(func() cant {
			pool.Go(func() cant { total.Add(int64(n)) })
		})
	}
}
```

## 9. C, assembly and kernels

- A function with `//vare:export` starts with an empty context. Set `context.allocator` before anything that allocates (the printing functions of `fmt` do for a long text), and `context.temp` before `fmt.Tprintf` and the scanning functions. It has no `cant`: handle every error in it.
- The program cannot call an exported function. Put what it does into an ordinary one, and call that from both.
- `varemara build -lib static|shared -o libx.a ./x` builds a library with the header `x.h`: a package `main` without a function `main`, with at least one `//vare:export`. Its variables and `init` functions run when it is loaded; `os.Args` is empty in it.
- `unsafe.FuncAddr(f)` is the function pointer for C. A function value is none.
- Parameters and results are integers, floats and pointers. A `bool` is an `int32`, a string is a pointer and a length, a struct goes by its address.
- A C function with a `...` (`printf`, `open`, `fcntl`, `ioctl`) is declared with the parameters that the call gives it, and with `//vare:variadic n` beside `//vare:extern`: the `...` begins behind the first n. Never leave the directive out because the call works without it: on Apple's arm64 the function reads other values. Behind the `...` an integer has at least 32 bits and a float is a `float64`. Another list of arguments is another declaration, `//vare:extern printf` above a function with a name of its own, with the same n: the `...` of a C function begins at one place.
- A declaration of a C function gets `//vare:include <header.h>` above the package clause: the compiler then compares the two.
- Use `//vare:union` for C union storage and pass it to C by pointer. A union literal names at most one member. With `//vare:include`, the build checks size and alignment against the same-named typedef, the typedef named in `//vare:union CName`, or the tag named in `//vare:union union Tag`.
- Put `//vare:embed path/to/file` above a single uninitialized package variable. Use one directive for a `string`, one or more distinct directives for `embed.FS`. Name regular files relative to the declaring file with literal slash-separated paths. Reject absolute paths, empty components, dots (`.` and `..`), backslashes, symlinks and module crossings. Only selected files contribute. Build and test caches track contents. Exported C projects include the bytes. Free copies from `ReadFile`.
- A file for one system or processor says so in its name (`x_linux.vare`, `x_linux_arm64.vare`), or in a line `//vare:build linux && !android` before the package clause, with Go's grammar. The endings stand in the order layer, system, processor; another order is a mistake. `varemara vet -target linux/arm64 ./...` checks the files that a build here leaves out.
- For every C build, `-keep` retains a source tree including headers and support units. Find the file matching each source. `-j N` caps parallel jobs. Check `-timings` for hits, misses and link cost. Use `-no-cache` for clean comparisons.
- Use `-release` for per-source optimization on hosted targets. Try `-release -lto` for a hosted executable or shared library after measuring ordinary releases. Record both sets of results. LTO requires a compatible linker and compiler, bypasses reuse for eligible units and cannot supply final frame sizes. Omit it for checked, strict, sanitizer and safety builds.
- Use `-manifest build.json` for the generated paths, hashes and options. For `-checked`, use the matching `varecheck` with `-lowered kept/app.low -c kept/project.json` for an output named `app`. Preserve the adjacent `app.low.units` and all the project files.
- Export editable C with `varemara transpile -o out .` into a new or empty directory. Keep an existing export intact. Follow its README to build offline with CMake and the target SDK. Inspect `sources.json` for file ownership. Use `-line` for source locations or `-lib static` for a library. See [the complete example](GUIDE.md#editing-an-exported-c-project).
- On Apple silicon, `build`, `run` and `test` default to native Mach-O. Use `-target darwin/arm64` from another host. Use Apple clang on macOS for `-release`, `-backend c -checked`, libraries, programs that link C and `-target darwin/amd64`.
- Use `-target ios-simulator/arm64` with Xcode on Apple silicon to run programs. Build static libraries for this target and `ios/arm64` with `-lib static`. See [the iPhone example](../examples/ios/README.md) for packaging both slices. A device build needs the owner's signing team to run on a phone.
- Both iOS targets select `_ios` and `_darwin` files. Put `//vare:build !ios` on a Darwin file whose implementation iOS replaces. Use the app's directories and avoid subprocesses. `exec.Cmd.Start` fails with `Unsupported`.
- `-target windows/amd64` builds an `.exe` without any other tool, through MinGW-w64 with `-release` or for a program with C or a library, and `run` starts it with `wine` on Linux. `-lib shared` builds `x.dll` with the import library `libx.dll.a`: no function `init` of it waits for a thread. `-profile safety`, `-stack`, `-flow` and the sanitizers are not for it, and `-checked` needs `-backend c`. A file for it is `x_windows.vare`; `unix` in `//vare:build` is every other system. A function of the system is declared with `//vare:import kernel32.dll GetTickCount64` above a function without a body.
- Android defaults to the C backend. Use `-target android/arm64 -backend native` for ARM64 machine code. A standalone program without C dependencies needs no NDK. Libraries, C calls and `net` require NDK Clang. Use the C backend for `android/amd64`.
- For Android (`-target android/arm64`, `android/amd64`) a build also has the files of `_linux`: a function that Android has in its own way goes into `x_android.vare`, and the file of Linux gets `//vare:build !android`. `varemara run` and `varemara test` start the program on a device of `adb devices`. In a library that an app loads, `print` and a panic go to the log of the system.
- For `-target freestanding/amd64` there is no `main`, `os`, `time`, `println` or heap, and the program has a panic handler. Start from `examples/kernel`.
- A panic handler is `//vare:panic` above `func onPanic(p *runtime.Panic)` in the package `main`; a hosted program may have one too. It never returns: end it with `for { }`, `runtime.Exit(2)` or a function without a body that has `//vare:noreturn`. It asks for no memory, neither itself nor in what it calls, so no `fmt`: `p.Text(buf)` writes the message and the route into a buffer that was there before, and `runtime.FileWrite(2, buf[:n])` writes it out.
- A register of a device is read with `unsafe.Load` and written with `unsafe.Store`, never with `*p`.

### Host events and frames

- Keep application state on its owner thread. An export starts with an empty context, including when a worker calls it. Copy borrowed event data before returning. Drain the queue before freeing storage or closing the library.
- Give frames a separate arena. Copy any pixels or run positions that outlive a reset. The [counter](../examples/counter) checks a delayed reader.
- On `js/wasm32` release owned `js.Value` references exactly once. Callback arguments are borrowed. Use `js.ValueOf` to retain them. Remove listeners before releasing their functions. Return to the browser between events and dispose the loaded module on shutdown.
- Check the [target table](../std/README.md#application-hosts) and each package’s PORT.md before selecting host services.

## 10. Vectors

### V1. A loop over vectors ends before the data does. Write the end.

`Load` and `Store` need all the elements, and panic like an index when the slice has fewer. The condition is `i+16 <= len(s)`, and the rest goes with the plain code or with `LoadPart`.

```vare
import "simd"

// WRONG: panics, unless len(s) is a multiple of 16.
func totalWrong(s []byte) int {
	n := 0
	for i := 0; i < len(s); i += 16 {
		n += simd.LoadU8x16(s[i:]).Ne(simd.U8x16{}).Count()
	}
	return n
}

// RIGHT
func total(s []byte) int {
	n, i := 0, 0
	for ; i+16 <= len(s); i += 16 {
		n += simd.LoadU8x16(s[i:]).Ne(simd.U8x16{}).Count()
	}
	return n + simd.LoadPartU8x16(s[i:]).Ne(simd.U8x16{}).Count()
}
```

### V2. `LoadPart` puts zeros where the data ends. Ask whether a zero counts.

Zeros do not change a sum. They do change a minimum, a product, and a search for zero: take the plain code for the end there.

### V3. Never read a vector through a pointer that you made.

`*(*simd.U8x16)(unsafe.Pointer(&s[i]))` needs an address that is a multiple of 16, reads past the end of `s` without a word, and is as fast as `Load`, which does neither.

### V4. A function with `//vare:cpu` is called behind `cpu.Has`.

```vare
import (
	"cpu"
	"simd"
)

func sum(xs []float32) float32 {
	if cpu.Has(cpu.AVX2) { // without it: an instruction that some processors do not know
		return sum8(xs)
	}
	var v simd.F32x4
	for ; len(xs) >= 4; xs = xs[4:] {
		v += simd.LoadF32x4(xs)
	}
	return (v + simd.LoadPartF32x4(xs)).Sum()
}

//vare:cpu avx2
func sum8(xs []float32) float32 {
	var v simd.F32x8
	for ; len(xs) >= 8; xs = xs[8:] {
		v += simd.LoadF32x8(xs)
	}
	return (v + simd.LoadPartF32x8(xs)).Sum()
}
```

The test calls both, `sum8` only where `cpu.Has` says yes. `F32x8` alone needs no `//vare:cpu`: without it the compiler uses two halves.

### V5. An operator takes two vectors of one type.

```vare,wrong
import "simd"

func twice(v simd.F32x4) simd.F32x4 { return v * 2 }                  // ERROR "no operator takes a vector and a number"
func same(a, b simd.F32x4) bool     { return a == b }                 // ERROR "a.Eq(b) gives a mask"
func half(v simd.U32x4) simd.U32x4  { return v / simd.SplatU32x4(2) } // ERROR "integer vectors have no division"
```

`v * simd.SplatF32x4(2)`, `a.Eq(b).All()`, `v >> 1`.

### V6. Know what is not the plain loop.

- A sum of floats adds in another order than a loop does, and may differ in the last bits. Test with numbers that need no rounding, or allow a difference.
- `a.Min(b)` is `a[i] < b[i] ? a[i] : b[i]`: with a NaN the result is `b[i]`. It does not skip a NaN, and it is not `math.Min`.
- Sums and products of bytes wrap at 256. Go wider first (`WidenLo`, `WidenHi`, or `AsU16x8` with a mask), and come back with `Narrow`, or with `NarrowSat` where a value may not fit.

### V7. Keep the plain code beside the vectors, and compare them.

The test runs every length from 0 to a few vectors, and slices that start at every place of one. Build it with `-no-simd` too: a difference there is a mistake of the compiler. `if simd.Enabled() { ... }` leaves the vectors out of such a build, where they would be slow loops, and takes the plain code.

## 11. The safety profile

When the `vare.mod` of the program has the line `profile safety` (or the build has `-profile safety`), the compiler checks the rules SP-1 to SP-11 of SPEC §22.8, in the packages of the library too. Do not take the line out to make a build pass, and do not add a line `unsafe <import path>` without asking. [GUIDE.md](GUIDE.md#22-the-safety-profile) has a whole program, and `examples/safety` one for a machine without an operating system.

- **Memory and threads come at the start.** `mem.Heap`, `mem.Pages`, `thread.Start` and `thread.NewPool` stand in a function with `//vare:startup`, which the first statements of `main` call. `main` sets `context.allocator` there: to what a start function returned, or to `nil`. Behind the first other statement the system gives nothing more.
- **Make a further arena at the start too**, over an array or over the heap, and `Reset` it for each round. An arena over another allocator has one chunk and no other: give it its whole size.
- **No `fmt`, `strings`, `strconv`, `sort` or `encoding/...`.** Only `runtime`, `mem`, `unsafe`, `sync/atomic`, `math/bits`, `cmp` and `unicode/utf8` keep the rules. A diagnostic that starts with `std:` means that your program reaches such a line: take the call out, not the rule.
- **No recursion**, also not through an interface or a function value: a call of a method of an interface counts as a call of that method of every type that the program puts into it.
- **No error goes to `_`.** Handle it or pass it on with `try`.
- **The entry function of a freestanding program** has `//vare:export` and `//vare:startup`, calls the start functions, and then `runtime.SealStart()`.
- **Every function without a body** has `//vare:stack <bytes>`. Work the number out from its code, and write how in a comment. Do not guess it.
- **Put what the program decides into a package of its own** that knows nothing of the machine: `varemara test` runs its tests on this one. It prints no diagnostic of the profile, so run `varemara build` too.

```vare,profile
package main

import (
	"mem"
	"runtime"
)

var (
	memory [4096]byte
	fixed  mem.Fixed
	round  *mem.Arena // empty again after each round
	text   [512]byte
)

//vare:startup
func setup() {
	fixed = mem.NewFixed(memory[:])
	round = mem.NewArena(1024, &fixed)
}

// RIGHT: the digits stand in an array of the function.
func printNumber(n uint) {
	var digits [20]byte
	i := len(digits)
	for range len(digits) {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			break
		}
	}
	runtime.FileWrite(1, digits[i:])
}

// RIGHT: into an array that was there before, and it does not return.
//
//vare:panic
func onPanic(p *runtime.Panic) {
	n := p.Text(text[:])
	runtime.FileWrite(2, text[:n])
	runtime.Exit(2)
}

func main() {
	setup()
	context.allocator = round
	for i := range 3 {
		squares := make([]uint, 4)
		for j := range squares {
			squares[j] = uint(i * j * j)
		}
		printNumber(squares[3])
		println()
		round.Reset()
	}
}
```

```output
0
9
18
```

```vare,wrong,profile
package main

import (
	"mem"
	"runtime"
	"strconv"
)

type Tree struct {
	value int
	next  [2]*Tree
}

// WRONG: a walk that calls itself. Keep the nodes that wait in an array (GUIDE.md).
func (t *Tree) Count() int { // ERROR "profile safety (SP-2): recursion: Tree.Count->Tree.Count"
	n := 1
	for _, c := range t.next {
		if c != nil {
			n += c.Count()
		}
	}
	return n
}

func check(n int) cant Negative {
	if n < 0 {
		fail Negative("the count is negative")
	}
}

// WRONG: a handler that formats. p.Text writes the message and the route.
//
//vare:panic
func onPanic(p *runtime.Panic) {
	println(strconv.Itoa(p.Line)) // ERROR "the panic handler onPanic calls a function that takes a mem.Allocator"
	runtime.Exit(2)
}

func main() {
	context.allocator = nil
	var t Tree
	_ = check(t.Count())                   // ERROR "profile safety (SP-6): the error of check is dropped"
	more := mem.NewArena(4096, mem.Heap()) // ERROR "profile safety (SP-1): mem.Heap is named outside a start function"
	println(more.Used())
}
```

## 12. Before you say that it is done

1. `varemara test dir/...` passes, without `-no-ledger`, without `-no-lock` and without `-no-leak-check`.
2. `varemara test -sanitize dir/...` passes (it needs gcc or clang; the other builds do not): it finds memory that is used after it was freed, also a block of an arena after its `Reset` or `FreeAll`. A test of code that uses a `mem.Pool`, a `mem.Fixed` or a `mem.StackFallback` calls `BeginCheck()` and at once `defer EndCheck()` on it, so that the same is found there. With threads, `-sanitize-threads` too.
3. Every `new`, `make`, `clone`, `here` and every library function whose comment says "Allocates" has its `free`, its `Free`, or an arena that goes.
4. Every function that returns new memory says so, and has an allocator as its last parameter.
5. No `defer` stands in an `if` or a loop that ends too early.
6. Every tag has a test that asks for the whole route, and every outcome one that asks the tree. That covers the code that is there, not the specification: see 9 and 10.
7. No `_ =` hides an error that somebody should see.
8. Nothing that is kept (a field, a queue, a map) points at a variable of a function: no `&T{...}`, no value in an interface, no closure without `clone`.
9. Read the specification once more, sentence by sentence, not the code: every effect that it names has an assertion that fails without it.
10. Every change of state is tested as a whole: what changes, what stays, the limits, the refusals, and what happens at once (O5, O6).
11. Every function of yours that touches the outside grows an outcome (L3), unless the library does it for you, and no value of an outcome carries content (L4).
12. `varemara fmt -l dir/...` prints nothing: run `varemara fmt dir/...` to write the layout, and read the diff of what it changed.
13. `varemara vet dir/...` finds nothing, or every finding is repaired or ended by `//vare:vet-ignore <check> <reason>` with a reason that a reader accepts.
14. `varemara routes -unasserted dir/...` lists no route that one of your tests runs and could check (R6).
15. A program with `profile safety` builds without a diagnostic, natively and through C, and `varemara stack` has a number for every entry.
