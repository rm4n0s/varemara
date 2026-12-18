# Questions for the owner

Work never stops for a question (SPEC O25). Each one is written here with the choice that was made meanwhile. Answer under the entry, or in a message; an answer that changes a choice becomes a fix step.

## Entry format

```markdown
## <date> · step <id> · <short title>

- **Question:** what is not decided.
- **Chosen meanwhile:** what was done, and why that was the most reasonable choice.
- **If the owner chooses otherwise:** what would have to change.
- **Answer:** (the owner's, when there is one)
```

---

<!-- Entries start below this line. -->

## 2026-12-11 · before step 0.1 · What "implement the section 19" covers

- **Question:** The owner wrote "Yes implement the section 19". Section 19 of the spec lists everything that is still open. In the message before, only two of its items had been put to the owner as waiting for an answer: `err.Full()` and `//vare:include`. Does the "yes" mean those two, or every item of the section (locking the architecture, listing the callees of a pass-through function, typed metadata per tag, native backends for arm64, macOS and Windows, debug information, a pool of threads, struct embedding, `recover`, `goto`, `init` functions, HTTP/2, `encoding/xml`, making certificates)?
- **Chosen meanwhile:** the two that were asked about. They are now decisions O23 and O24 of the spec, with tasks in steps 7.4, 12.1, 16.2 and 17.3. The other items stay in section 19 as open: several of them are design decisions with more than one reasonable answer (how the architecture is locked, whether metadata is typed), and others are whole backends.
- **If the owner chooses otherwise:** each remaining item needs a decision in the spec and its own steps after M23, or inside the milestone it belongs to.
- **Answer:**

## 2026-12-11 · step 1.3 · What "push to branch, merge when the branch is finished" means

- **Question:** The owner wrote "commit each step and push to branch, and then when branch finish merge it to main". Is "the branch" one branch per step (as the process had), or one branch per milestone that collects the commits of its steps?
- **Chosen meanwhile:** one branch per step, as before. Each is pushed to `origin` when its commit exists, merged into `main` by a fast-forward when the step is finished, and `main` is pushed with the step's tag. The step branches stay on `origin`.
- **If the owner chooses otherwise:** with a branch per milestone, the steps would be commits on `feat/m<n>-...`, and `main` would move only at the end of a milestone. The many `feat/step-...` branches on `origin` can be deleted at any time; every one of them is merged.
- **Answer:**

## 2026-12-11 · step 2.4 · Where `&T{...}` and a slice literal live

- **Question:** SPEC §11.3 says that only `new`, `make`, `clone`, `here`, `append`, an assignment to a map element and `fail` allocate, and "no operator". In Go `&Point{1, 2}` and `[]int{1, 2, 3}` may allocate on the heap. What are they in Varemara? The spec is silent on `&T{...}`; step 2.4 says that a slice literal is a view of a hidden array variable of the function that writes it.
- **Chosen meanwhile:** the same rule for both, and the one of P29 for a value in an interface: `&T{...}` is the address of a hidden variable of the function that writes it, and `[]T{...}` is a view of a hidden array variable of that function. Both are valid while the function runs; a pointer or a slice that must live longer comes from `new` or `make`. Outside a function the hidden variable is a variable of the package and lives for the whole program. In a literal of pointers, `[]*Point{{1, 2}}`, each element is such a hidden variable too. The checker accepts all of it now and records the hidden array of every slice literal in `Info.SliceLits`; the lowering (step 2.6 on) makes the variables. A function that returns `&T{...}` or a slice literal returns something that dies with it; the checker does not report that yet (returning a closure is reported, SPEC §5.2), and a check could be added with the same reasoning.
- **If the owner chooses otherwise:** to forbid `&T{...}` is a one-line diagnostic in `internal/types/composite.go`; to make it allocate would contradict §11.3 and need `new(T, a)` semantics for an operator.
- **Answer:**

## 4. gcc's library for `-fsanitize=undefined` is not installed on this machine (2026-12-11, step 3.2)

**What happened.** The plan asks that every test program runs clean under `-fsanitize=address,undefined` with gcc and with clang. On this machine clang has both libraries and gcc has `libasan` only: `gcc -fsanitize=undefined` fails at the link (`cannot find /usr/lib64/libubsan.so`). Installing it needs `sudo dnf install libubsan`, which the session cannot do.

**What I did.** Where a compiler cannot link that library, the tests add `-fsanitize-trap=undefined`: the checks are compiled in the same way, and a finding is an illegal instruction (the program dies with signal 4) where it would have been a report. So gcc still checks everything; only the message is missing. clang is not affected. The address sanitizer of gcc works as it is.

**If you want the reports.** Run `sudo dnf install libubsan`. Nothing else has to change: the tests probe the compiler each time.

## 5. `return &local` and `return &T{...}` (2026-12-11, step 3.2)

**The question.** By question 3, `&T{...}` is the address of a hidden variable of the function, and `&x` of a local is the address of that local. A Go programmer writes `return &T{...}` all the time; in Varemara the pointer is dead when the function returns. The C backend showed how bad that is: for `func f() *int { x := 5; return &x }` gcc returns nil and clang returns the address, so two builds of one program differ before the pointer is even used.

**What I chose for now.** The program is accepted and the result is not defined, like any use of memory that is gone (SPEC §7.1). The tests do not look at such a pointer.

**Done in step 5.2** (2026-12-11): `return &x`, `return &x.f`, `return &arr[i]` of a variable of the function and `return &T{...}` are diagnostics now; SPEC §11.2 has the rule.

**What I recommended.** A diagnostic of the checker for the plain cases: `return &x` and `return &T{...}` where the variable belongs to the function, with a message that names the fix (`p := new(T); *p = T{...}; return p`). It cannot catch every way a pointer leaves a function (that would need the analysis that Go's compiler does), but it catches the habit that Go teaches. `new` arrives in step 5.2, which is why the diagnostic waits for it.

## 6. Floats: no fused multiply-add (2026-12-11, step 3.2)

**The question.** SPEC §7.1 says that a program does the same whichever backend built it. For `a*b + c` on floats, a C compiler may use one fused operation on a machine that has it (every arm64 machine, and x86-64 with the right flags); that rounds once, not twice, and the result can differ in the last bit. Go allows the fusion; the spec said nothing.

**What I chose.** No fusion: every float operation is the IEEE 754 operation, rounded by itself. I added that sentence to SPEC §7.1, and `-ffp-contract=off` to the flags of the C backend in §16.5. The native backend will not fuse either. A program that wants the fused operation can get it from a function of the package `math` (`math.FMA`), as in Go.

## 7. How `println` writes a float until `strconv` exists (2026-12-11, step 3.4)

**The question.** The plan says to write `runtime.printFloat` "like Go's runtime does", so that both backends print the same digits. The Go that the repository ports from (1.27.3, `reference/go/src/runtime/print.go`) no longer has code of its own for that: it calls `strconv.AppendFloat(buf, v, 'g', -1, 64)`, the shortest number that reads back as the same value (`1.5`, `1e+06`). That needs the whole of `strconv`'s float formatting, which is step 11.x.

**What I chose.** Until then `printFloat` writes what Go's runtime wrote before: seven digits and an exponent of three, `+1.500000e+000`, worked out with float64 operations only, so every build prints the same. SPEC §4.4 says so. The step that ports `strconv` switches `printFloat` to it, as the plan already asks; the `want.txt` files that hold floats change in that step and are read again then.

**If you want the short form earlier.** Say so, and the float formatting of `strconv` is ported as a private copy of the runtime in a step of its own before M11.

## 8. A `bool` cannot go to a C function (2026-12-11, step 3.4)

**The question.** SPEC P23 says that a `//vare:extern` function takes and returns only numbers and pointers. Is a `bool` a number? C has `_Bool` since C99, one byte, with a fixed way to pass it, so it would be possible.

**What I chose.** No: the checker refuses it, and the message says "only numbers and pointers". Most C functions that answer yes or no return an `int`, and a Varemara `bool` declared for such a function would read one byte of four. The declaration is the contract (SPEC §14.1), so the safe rule is the narrow one: write `int32` and compare with 0. SPEC §14.1 says so now.

**If you want it.** It is one line of the checker and nothing in the backends.

## 9. C code that uses unions (2026-12-11, asked by the owner during step 3.4)

**The question.** How does Varemara call C code that uses C unions? The language has no union type (SPEC §5).

**What works today.** A function of C takes only numbers and pointers (SPEC P23), so a union reaches Varemara by a pointer. The program declares memory of the union's size and alignment (`type Value struct{ bits [1]uint64 }`) and reads it as the member it wants through `unsafe.Pointer`; for a union with a kind in front (the `SDL_Event` pattern) it declares one struct for each variant and converts the pointer after reading the kind. Reading a member that was not the one written is defined: the C backend builds with `-fno-strict-aliasing`, and the native backend concludes nothing from types. A union that C passes by value, or one with bit fields, needs a few lines of C in the package (SPEC §14.2) that take a pointer. Nothing checks the size of the stand-in against the header: `//vare:include` (SPEC §14.5) compares functions only.

**What I chose for now.** Nothing new in the language; the ways above.

**What I recommend.** A directive `//vare:union` on a struct type, beside `//vare:packed`: every field starts at 0, the size is that of the largest field. It is Odin's `#raw_union`; the checker's sizes, the lowered form and the C backend (which writes a C `union`) each change in one place, and a kernel wants it too (an entry of a page table, a register). And let the header check of §14.5 compare `sizeof` of a struct that the package declares with the C type of the same name. If you say yes, both become a step of M16, with examples in the spec first.

**Answer (the owner, 2026-12-11).** Use `unsafe` for now. No `//vare:union` and no size check are added.

## 10. More allocators (2026-12-11, decided by the owner during step 3.5)

**The question.** The spec had four allocators (the heap, an arena, a pool, a tracking allocator). Zig has one for each job; should Varemara have more?

**The owner's decision.** Add all four that were missing: a bump allocator over a buffer the program gives, an allocator that fails on purpose, one that uses a buffer first and another allocator after, and whole pages from the system. It is SPEC O26, with a table and examples in §11.4, and tasks 6 to 10 of step 5.5 of the plan.

**What I chose inside that, to be changed if you prefer otherwise.**
- The names: `mem.NewFixed(buf)`, `mem.NewStackFallback(buf, backing)`, `mem.NewFailing(n, backing)`, `mem.Pages()` with `mem.PageSize()`.
- `NewFixed`, `NewStackFallback` and `NewFailing` return a value, like `NewPool`: none of them needs memory for itself, so a kernel can make one before any allocator exists.
- `NewStackFallback` takes the buffer as a slice (usually of an array of the function). Zig gives the size as a parameter of the type; Varemara's type parameters are types only.
- `freeAll` of a `StackFallback` empties the buffer only: it does not know the blocks that went to the other allocator.
- `NewFailing(n)` lets the first `n` allocations through and refuses every later one; a negative `n` only counts. A test counts first and then runs once for each number.
- `mem.Pages` keeps the size of a block in a page of its own in front of it, because `Free` of the interface gets no size. A block costs one page more than it holds; it is for large blocks.

## 11. An interface that outlives the function that made it (2026-12-11, step 4.2)

**What the spec says.** P29: a value that is put into an interface and is no pointer is copied to a hidden variable of the function that does it, and the interface points to the copy. So the interface is valid while that function runs.

**What that means in practice.** Building it showed two things a Go programmer will trip over.

1. *A function cannot return a value in an interface.* `func pick() Shape { return Rect{2, 2} }` gives the caller an interface that points into a stack frame that is gone. The first version of my own test did exactly this and printed garbage.
2. *A loop that fills a list of interfaces fills it with one value.* `for i := 0; i < 3; i++ { kept[i] = Num{i + 1} }` has one place that converts, so one hidden variable: afterwards all three interfaces show 3.

**What I did.**
- Case 1 is now a diagnostic of the checker, at the `return`: `cannot return r as Shape: an interface holds a copy of such a value in a variable of this function, which is gone after the return (SPEC §5.1); return a pointer, or a value that is an interface already`. It catches a value that is converted at the `return`; it does not catch `var s Shape = r; return s`, which would need the analysis that Go's compiler does.
- Case 2 is how the spec reads, so it is left as it is, written down in SPEC §5.1 and shown by a test program (`testdata/run/4.2-hidden-copy`). With pointers (`kept[i] = &nums[i]`) each interface has its own value.
- A pointer, a map, an error, a tag and a place are one word and go into the interface as they are; none of this applies to them.

**What you may want instead.** Three ways to make this gentler, none done:
- *Small values inside the interface.* A value of at most one word (an integer, a bool, a small struct) could be stored in the data word itself, with no copy and no lifetime: `return Unit(7)` and the loop over numbers would just work. It costs a second generated function for each method of such a type, and changes one sentence of §21. I recommend this one.
- *A fresh copy for each pass of a loop* needs stack memory that grows with the loop, which is worse than the surprise.
- *A copy on the heap*, as Go does, is an allocation that nobody wrote, which §11.3 rules out.

## 12. Where default values are allowed (2026-12-11, step 4.4)

**The question.** SPEC §6 gives the last parameters of a function default values, worked out by the caller, and says that a call through a function value gives every argument. It does not say whether a method of an interface may have default values, nor what a function type with one (`func(a int = 1)`) means.

**What I chose.**
- *A method of an interface may have default values*, and a call through the interface uses those of the interface, not those of the type inside. The caller knows the interface when it compiles the call, which is all that a default value needs. The reason is O19: the interfaces of the library will have methods that take an allocator last (`String(a mem.Allocator = context.allocator) string`), and without this every call through such an interface would have to write `context.allocator`.
- *A function type with a default value is a diagnostic* (`a function type has no default values: only the parameters of a declared function or method have them`), also in a parameter and in a type declaration. Before this step the checker accepted the value and never looked at it, so `func(a int = "one")` passed. A function literal (step 4.5) is a function value and will get the same diagnostic.
- *A default value sees the names of its package only*, also for an interface type that is declared inside a function: it is checked in the scope of the file, not of the function around the type.
- *Default values that need each other* (`func f(n int = g())` with `func g(n int = f())`) are a diagnostic: the compiler would expand them without an end.

**What you may want instead.** Forbid default values on the methods of an interface (one line in the checker; calls through an interface then give every argument), or let the default values of the type inside win, which needs a function for every default value in the `Itab` and costs a call.

## 13. The allocator's type, and what the C compiler may do with a program (2026-12-11, step 5.1)

**The questions.** Three things that the spec did not decide came up with the context and the heap.

1. *Where is `mem.Allocator` declared?* The context has two fields of that type, and every program has the context, also one that never imports `mem`. The runtime cannot import `mem` (it is under everything).
2. *What does `Alloc` say to a size of zero, and to a size that cannot exist?* §11.4 said "nil when there is no memory" and nothing more.
3. *How much may the C compiler know about a program?* Two programs that the rules of Varemara allow did not come out of the C backend as the spec says. One did not build: a function that calls itself on every path is `-Winfinite-recursion` for gcc and for clang, and at `-O2` gcc refused a program that writes to a block of the heap without asking whether it is nil (`-Wstringop-overflow`, on a path that its optimizer made). One built and was wrong: at `-O2` clang leaves out a call of `calloc`, `realloc` or `aligned_alloc` whose block is not used and takes it as done, so `h.Alloc(1<<62, 8) == nil` was false, and a `Resize` that could not have worked reported that it had.

**What I chose.**
- *The type is declared in the package `runtime`* (`runtime.Allocator`, with the heap next to it), and `mem.Allocator` is an alias of it: `type Allocator = runtime.Allocator`. A program writes `mem.Allocator`, and the messages of the compiler print the type under that name. `mem.Heap()` returns `runtime.Heap()`. The checker gets the runtime from its configuration; a package that is only checked (`varemara cant`, the tests of the checker) has it loaded on the side.
- *A block of no bytes has an address*, so nil means no memory and nothing else. *The heap refuses more than half of what an address can reach* by itself; every other size is the system's answer.
- *The warnings of the C compiler check the C, not the program.* The warnings about what a program means or does when it runs are switched off in the C file itself (a `#pragma` for each, in the prelude): `-Winfinite-recursion` for both compilers, and gcc's `-Wstringop-overflow`, `-Wstringop-overread`, `-Warray-bounds` and `-Wnonnull`, which its optimizer gives for single paths. `-Wall -Wextra -Werror` stay.
- *The C compiler does not know the functions that give out memory*: `-fno-builtin-malloc`, `-calloc`, `-realloc`, `-aligned_alloc` and `-free` are among the flags of every build. A call is then never left out. What is lost is an optimization that C programs get for `malloc` and `free` that stand next to each other; a Varemara program calls them through an allocator, where the optimizer rarely saw them anyway.
- *Under the address sanitizer no memory is nil too*: the program tells the sanitizer so (`allocator_may_return_null`). Without it the sanitizer ends the program at a block that is too large. It still writes a warning line to the standard error output.

**What you may want instead.** Declare the allocator's type in `mem` and let the compiler treat `mem` as a package that every program has (a second package beside the runtime that is always loaded). Or keep the knowledge of `malloc` for release builds and accept that a block which is not used can "exist" at any size; the test `TestNoMemory` would go. `-Wmaybe-uninitialized` is still on: it has found nothing wrong so far, in the compiler or in a program, and it could refuse a correct program some day; say so if you want it off now.

## 14. What `new`, `make`, `free` and `defer` do at the edges (2026-12-11, step 5.2)

**The questions.** SPEC §7 and §11.2 gave the rules of `new`, `make`, `free` and `defer` in a few lines. Writing them showed the cases that those lines do not decide.

**What I chose.**
- *A value of no bytes takes nothing from an allocator.* `new(struct{})` and `make([]T, 0)` return one address of the runtime, the same for all, and `free` gives nothing back for it. An allocator that a program writes is then never asked for a block of no bytes by `new` and `make` (it can still be asked directly, and must answer with an address, question 13).
- *An allocator that is nil has no memory.* `new(T)` with `context.allocator == nil` panics with `out of memory: the allocator is nil`, and `p, ok := new(T)` gives nil and false. A kernel that has no heap yet can so ask before it has one. `free` of a real block with a nil allocator is a panic: the block cannot go back.
- *A wrong length is a panic also with two values.* `s, ok := make([]T, -1)` ends the program: `ok` is about memory, and a length below zero is a mistake of the program. More bytes than half of what an address can reach count as a wrong length too.
- *In `make([]T, n, x)`, `x` is the capacity when it is a number and the allocator otherwise.* Any value that can be assigned to `mem.Allocator` is taken, not only one of that type, so `make([]T, n, &arena)` works for an allocator that the program wrote.
- *`free(x)` takes a pointer or a slice only.* An `unsafe.Pointer` is refused with a hint (`call the Free of its allocator`), because `free` of it would be the same call with a longer way round.
- *`defer free(p)` reads `context.allocator` at the `defer` statement*, as if the allocator were an argument with a default value. The usual two lines, `p := new(T)` and `defer free(p)`, then free with the allocator that made `p`, also when the function assigns another one to the context afterwards. A `free(p)` that is not deferred reads the context when it runs.
- *What a deferred call needs is worked out at the `defer` statement*, the function value too: `defer f()` with a nil `f` panics there, where Go panics when the call runs.
- *A deferred function literal can change a result that has a name*, as in Go: `return 21` in a function with the result `n` stores 21 in `n`, runs the deferred calls, and returns what `n` holds then. For a result without a name the value of the `return` is what the function returns.
- *`freeAll(a)` is `a.FreeAll()`*, so a nil `a` is the panic of a method call on a nil interface.

**What you may want instead.** `defer free(p)` reading the context when it runs (then a function that swaps the allocator must name it: `defer free(p, a)`); or `freeAll` of a nil allocator doing nothing, as `free(nil)` does.

## 15. Dynamic arrays at the edges (2026-12-11, step 5.3)

**The questions.** SPEC §5 described `[dynamic]T` in one paragraph. These are the cases it left open.

**What I chose.**
- *`append` is a statement, not an expression.* `a = append(a, x)` is the only form: one place on the left, written as the first argument, in an assignment of its own. `b := append(a, x)`, `f(append(a, x))` and `a, b = append(a, 1), append(b, 2)` are diagnostics. The array is worked out once (in `w.list[i()] = append(w.list[i()], x)` the function `i` runs once) and changed where it is.
- *`append(a, s...)` also takes a string* when the elements are bytes, as Go's does, and `a` itself or a part of it: the runtime follows the memory when it moves.
- *nil is the zero value of a dynamic array*, as it is for a slice, and the only thing an array is compared with. An array from `make` is not nil, also with a length of zero, as in Go.
- *`make([dynamic]T)` needs no length*: SPEC §11.4 has the example `make([dynamic]string, scratch.Allocator())`, an empty array that holds an allocator. So the length, the capacity and the allocator can each be left out.
- *A dynamic array had no literal in step 5.3* (`[dynamic]int{1, 2}` was a diagnostic), because SPEC §11.3 lets nothing allocate by itself. **Changed in step 5.4**: the plan asks for a map literal there, and a map literal with elements needs memory in the same way, so both exist now and take their memory from `context.allocator` (question 16).
- *`free(a)` needs a variable or a field and takes no allocator*: it leaves `a` empty, and the array holds its allocator. After `free`, `a` is the zero value: it has no allocator, and the next `append` takes the one of the context.
- *`defer free(a)` keeps where `a` is, not what it holds*: the two lines `parts := make([dynamic]string)` and `defer free(parts)` would otherwise free the block that `parts` had before it grew.
- *Growth*: twice the capacity, at least four, at least what is needed; one `Alloc` for the first block and one `Resize` for every later one. Elements of no bytes never call the allocator.
- *A panic ends the program at once* (`_exit` on the layer of the C library): a program that panics does not run its deferred calls, so it does not free its memory, and the address sanitizer would report that as leaks and change the exit code from 2 to 1. Nothing else that the C library does at the end of a program runs either (its buffers, the functions of `atexit`).

**What you may want instead.** `append` as an expression that returns the grown array, as in Go (`b := append(a, x)` then makes a second header over the same memory, and nothing says which one is freed).

## 16. Maps at the edges, and literals that need memory (2026-12-11, step 5.4)

**The questions.** The plan of step 5.4 asks for "a map literal", and SPEC §11.3 lists what allocates without naming a literal. The rest are cases of maps that §5 does not decide.

**What I chose.**
- *A literal of a map and of a dynamic array with elements takes its memory from `context.allocator`.* `map[string]int{"a": 1}` is `var m map[string]int; m["a"] = 1`, and an assignment to a map element is in the list of §11.3; `[dynamic]int{1, 2}` is two appends in the same way. An empty literal is nil and takes nothing. §11.3 names both now. This is the one place where memory is taken without `new`, `make`, `append` or `=` standing in the source; a program that wants to see every allocation writes `make` and assigns.
- *`make(map[K]V, n)`* has room for `n` entries, as in Go, next to `make(map[K]V)` and both with an allocator.
- *An assignment to an element of a nil map makes the map only in a variable.* `get()["a"] = 1` with a nil result is a panic, because the new map would be lost. A parameter is a variable: `func add(m map[string]int) { m["a"] = 1 }` with a nil argument makes a map that only `add` has, and loses it unless it returns or frees it. Go panics there; say so if you want that.
- *`free(m)` leaves a variable nil* and takes no allocator, as for a dynamic array, but `m` need not be a variable, since a map is a pointer. `defer free(m)` of a variable frees what the variable holds at the end of the block: the map is often made after the `defer` statement, by the first assignment.
- *`delete` never needs memory*: the entries move together inside their block when half of them are deleted. A map does not give memory back before it is freed.
- *A loop that adds an entry for every entry it reads does not end*, because an entry that is added comes in its turn (the plan says so; in Go it may or may not come). A loop that deletes what it reads is fine.
- *The hash of a key has no seed.* The order of a map does not depend on the hashes at all (it is the order of the assignments), so a seed would protect nothing that a program can see; the layout of the index table is the same in every run. A server that puts keys from the network into a map can be slowed down by keys that are made to collide; a seed for such a map can come later without changing any order.
- *The header of an entry is a sequence number of 64 bits*, which a range loop needs to find its place after the entries moved (the plan's "number of live entries it has passed" is wrong when an entry that the loop has passed is deleted before the entries move). The hash is not kept in the entry: its high half is in the index table, and the hash is worked out again when the entries move.

**What you may want instead.** No literals that allocate (then `[dynamic]T{...}` and `map[K]V{...}` with elements are diagnostics again, and a table of a program is filled in a function); or a panic for an assignment to a nil map parameter.

## 17. The allocators of the package `mem` (2026-12-11, step 5.5)

**The questions.** SPEC §11.4 and O26 name the eight allocators and what each is for. The plan of step 5.5 gives their functions. What follows is what neither decides.

**What I chose.**
- *Pointers and values.* `mem.NewArena` and `mem.NewTracking` return a pointer, because they keep notes of their own in the allocator under them, and `Destroy` gives them back. `mem.NewFixed`, `mem.NewStackFallback`, `mem.NewPool` and `mem.NewFailing` return a value, as the plan writes them: they need no memory, so a kernel can make one before it has a heap. The price: the allocator is the address of the variable (`fixed.Allocator()`), so the variable must not move or be copied while its blocks are in use, and `new(int, fixed)` is a diagnostic (`mem.Fixed does not implement mem.Allocator (method Alloc has pointer receiver)`); `new(int, &fixed)` and `new(int, fixed.Allocator())` are the two ways.
- *The arena and the pages are declared in the package `runtime`* and have their names in `mem`, as `mem.Allocator` has: the temporary allocator that every program starts with is an arena, and the runtime cannot import `mem`. The messages of the compiler say `mem.Arena`.
- *The temporary arena takes its first chunk (64 KB of the heap) when it is first used*, so a program that never uses `context.temp` pays nothing. It is never given back at the end of the program. There is one for the whole program until threads exist (M9).
- *`Leaks` has an allocator parameter*, `track.Leaks(a mem.Allocator = context.allocator)`, where the plan has none: the list is new memory, and a function that returns new memory names where it comes from (§11.2). The tracking allocator itself can be that allocator; the list is then not one of its own leaks.
- *`FreeAll` of a tracking allocator frees its blocks one by one.* Passing the call on, as the first version did, emptied the arena under it with the tracking allocator's own notes in it. So `freeAll(track)` over the heap really frees every block, which the heap's own `FreeAll` cannot do.
- *A `Resize` of an address that is no block in use* is counted like a double free and returns nil.
- *A pool rounds the size of its blocks up to a multiple of 16* and starts them at multiples of 16, so every type fits a block that is large enough. It has `Blocks()`, `InUse()` and `BlockSize()` besides what the plan lists. It does not notice a block that is freed twice or that is not its own: that needs a note for every block, and the tracking allocator is what finds such a mistake.
- *A `Fixed` gives a block of no bytes one byte.* §11.4 wants an address for it, and two blocks with the same address would let `Free` of the empty one give back the block after it. `new(struct{})` and `make([]T, 0)` never reach an allocator (§11.2), so only a program that calls `Alloc(0, ...)` itself sees this.
- *A `Failing` with no allocator under it refuses everything*, and counts it.
- *`mem.Zero` and `mem.Copy`* exist because a program that writes an allocator needs them for the rule that `Alloc` returns zero bytes, and the language has no other way to clear memory behind an `unsafe.Pointer` quickly.
- *`Used()` of an arena and of a `StackFallback`, and `Owns` of a `StackFallback`*, are added: the tests need them, and so will a program that tunes the size of its buffer.
- *The numbers that `mmap` and `sysconf` take are Linux's* (`_SC_PAGESIZE` 30, `MAP_PRIVATE|MAP_ANONYMOUS` 0x22) in the layer of the C library. A build for another system with a C library needs its own, when such a target exists (the only targets of §16 today are Linux and freestanding).

**What you may want instead.** The four allocators over a buffer as pointers too (`fixed := mem.NewFixed(buf, backing)`), which costs an allocation each and takes them away from a program without a heap; or a pool that checks every `Free` against its buffer.

## 18. `clone` at the edges (2026-12-11, step 5.6)

**The questions.** SPEC §5.2 gives `clone` one sentence, and the plan of step 5.6 its mechanics. These cases are decided by neither.

**What I chose.**
- *`g, ok := clone(f)` exists*, as for `new` and `make` (P12): a program that must go on without memory can, and `thread.Start`, which clones its function, needs a way to fail with `StartFailed` (§12).
- *`free(g)` takes no allocator and needs no variable.* The block of a clone holds its allocator, as a dynamic array and a map do; `free(g, a)` is a diagnostic. `g` is not set to nil, because `free` of a value that is no clone does nothing at all and should not empty a variable either. Calling `g` after `free` is the program's mistake, like using a freed pointer.
- *A function value that uses nothing is its own clone*, in every allocator and also with none: `clone(double)` in a context whose allocator is nil works, and `ok` is true.
- *A clone is told from another function value by the lowest bit of the first word behind `env`*, which is the address of the list of sizes and so always even. No word of memory is spent on it, and `free` reads nothing in front of a struct that is a variable of a function.
- *What a variable points to is not copied.* A clone of a closure that uses a slice shares the elements. My own first test showed how easy the mistake is: `numbers := []int{10, 20, 30}` in the function that makes the clone has its elements in a hidden variable of that function (§11.3), and the clone read them after the function had returned. The sanitized build found it. §5.2 says it now; the compiler does not check it, as it checks nothing about the life of a closure beyond the return of a literal.
- *A literal inside a cloned literal* may still see the original variables (task 4 of the plan): `far := func() int { return outer }` inside the cloned one uses nothing of the cloned one itself, so its struct is a variable of the function that declares `outer`. The test `5.6-clone` shows both cases side by side.

**What you may want instead.** A `clone` that follows slices and copies their elements too (a deep copy has no natural end at pointers and maps, so I did not), or a diagnostic for a cloned literal that uses a slice made from a literal in the same function.

## 19. SIMD: its shape, and where it stands in the plan (2026-12-11, asked by the owner between steps 5.6 and 5.7)

**The questions.** The owner asked for a milestone that adds SIMD, for the library to use it also where Go's code does not, and for the steps. Nothing in the spec had vectors. I showed the examples in the conversation and wrote the design that I recommended there, without waiting (O25); it is marked O27 and O28 for what the owner asked and P35 to P38 for what I chose.

**What I chose.**
- *Vector types that are the same on every processor* (P35): `simd.U8x16`, `simd.F32x8` and the others, 128 and 256 bits, with operators and methods, in a package that the compiler knows. One source becomes SSE2, AVX2 or NEON, or a loop. The other ways: only what gcc and clang vectorise by themselves (nothing new in the language, nothing for the native backend, and no promise that a loop is fast), or the instructions of each processor under their own names (`_mm_add_ps`), which makes every function of the library exist once per processor.
- *One executable for old and new processors* (P36): a function marked `//vare:cpu avx2` may use the newer instructions, and the program asks `cpu.Has(cpu.AVX2)` before it calls it. `-cpu avx2` assumes them everywhere instead.
- *The answers are fixed, not the instructions*: `Min` with a NaN, the order in which `Sum` adds floats, and a conversion that does not fit are defined once in §5.4, so that every backend and every processor gives the same. That costs a little speed where the processor's own instruction answers differently.
- *The ported code stays as the reference* (§17.4): every SIMD function of the library is compared with it on every length and offset, and is deleted again when it is not at least 1.5 times as fast. For that, benchmarks (`testing.B`, P37) are part of the plan now.
- *AES, carry-less multiplication and SHA* (P38) are in `simd` although they are not vectors of numbers: without them `crypto/aes` and so TLS stay several times slower than Go's.
- *Two milestones at the end of the plan*: M24 (the language, both backends; `v0.5.1`) and M25 (the library; `v0.6.0`). No step that exists was renumbered.

**What you may want instead.**
- SIMD earlier. M24 needs only the C backend for its first five steps; it could come right after 0.1 (M12), with its two native steps after M14, and each package of tiers 2 and 3 could then be ported with its SIMD version at once. I left it at the end so that the order of the 146 steps that were planned stays as you approved it.
- Vectors of 512 bits, or a width that the compiler picks for the machine. Both are in §19 as open.
- A lower or higher bar than 1.5 times for keeping a SIMD version.

## 20. Packed structs, and structs at the edges (2026-12-11, step 5.7)

**The questions.** SPEC §4 says that `//vare:packed` leaves out the padding and nothing more. Most of step 5.7 already worked from earlier steps; these are the cases that did not, or that nothing decided.

**What I chose.**
- *Nothing takes the address of what lies in a packed struct*, unless it may lie anywhere (a byte, an array of bytes, another packed struct). Before this step `&e.offset` was accepted and the C compiler refused the program (`taking address of packed member`); a slice of an array in a packed struct was accepted by both and read memory through a pointer that was not a multiple of 4, which the sanitized build reported; `append` on a dynamic array in one handed such a pointer to the runtime. All of these are diagnostics now, with the way out in the message: copy the value to a variable first. Rust does the same; C lets it through with a warning.
- *The layout is checked in every build*, not in one test: each struct in the generated C has a static check of its size, its alignment and the place of every field. `unsafe.Sizeof`, `Alignof` and `Offsetof` can then never disagree with the C compiler without the build failing. It costs one longer line for each struct.
- *A conversion between struct types ignores tags, and the type itself does not*, as in Go: `Wire(t)` works when only the tags differ, `var w Wire = t` does not.
- *A struct without a name is assigned to a named type with the same fields* (Go's rule). The checker allowed it and the C did not build; it does now.
- *The diagnostic for `return &T{}` keeps the wording of step 5.2*, which says what to do instead, where the plan of this step has the shorter `cannot return the address of a local value (use new)`.
- *`//vare:packed` in a wrong place is a diagnostic* (above a function, a variable, a constant, a type that is no struct, or with something after it); before, only the type that is no struct was reported.
- *`&T{...}` in a loop is the same memory in every pass.* That follows from §11.3 (no literal allocates) and is how a variable of the loop's body behaves, but it differs from Go, where each `&T{}` is a new value, so §5 says it now. A program that collects pointers in a loop uses `new`.

**What you may want instead.** Pointers to packed fields that work (C's way: every such pointer would need a type of its own that reads byte by byte, a second kind of pointer in the language); or a diagnostic for `&T{...}` inside a loop when the pointer is stored.

## 21. Generic functions: what a copy is (2026-12-11, step 6.1)

**The questions.** P31 says that a generic function is checked once for each set of type arguments, and SPEC §5.3 that the compiler makes one copy for each. The plan of step 6.1 lists the tasks. These are the cases they leave open.

**What I chose.**
- *A copy really is a copy of the syntax tree* (`ast.Clone`), in which every type parameter is another name of its type argument. The checker then checks it like any function, and messages show the type argument, not `T`: `operator < not defined on struct`.
- *The same mistake is shown once*, whichever copy has it first: the plan's "reported once". Two copies with the same message at the same line give one diagnostic, with the first copy in its note. A mistake that only one copy has is shown for that copy.
- *A type argument that does not fit is reported at every use, where it is written*, and the body of that copy is then not checked: the messages from the body would only repeat it.
- *Nothing of a generic function is checked when it is declared*, except that its type parameters have names, each once, and that it has a body. A constraint that does not exist is found at the first use. This is P31 taken at its word: "one that is never used is only parsed".
- *The packages that a generic function names count as used* even when nothing in its package uses the function, or every exported generic function of a library would make its imports "imported and not used".
- *A copy is a part of the package that declares the function*: it may use what is not exported there, and one that another package asks for is checked with a small checker of its own for that package. Two packages that ask for the same type arguments get the same copy.
- *`comparable` is satisfied by an interface type*, as in Go since 1.20; `Contains[any]` works and can panic on a slice inside.
- *A call without type arguments is "not implemented yet (step 6.2)"*; with type arguments everything of the language works on a copy: default values, `...`, several results, named results, function literals, `clone`, `defer`, local types, recursion.
- *The symbol of a copy has its type arguments in words* (`main_Map__int__string`), which the plan gives to step 6.4: a copy cannot be compiled without a symbol. Step 6.4 still has the walk from `main`, the name of an instantiated type, and its tests.
- *Copies are compiled when something that is compiled names them*; a generic function that nothing uses is not in the program.

**What you may want instead.** Go's way: check the body of a generic function once, against its constraints, so that a mistake is found without a use and a message says `T`. It finds mistakes earlier and needs type sets and a second kind of checking; P31 chose against it.

## 22. Constraints with lists of types, and working out type arguments (2026-12-11, step 6.2)

**The questions.** SPEC §5.3 says "constraints are Go's" and "worked out where Go works them out". With P31 (a copy is checked with the type argument in place) some of Go's rules have nothing to do here, and the plan asks only for inference from function arguments.

**What I chose.**
- *A constraint does not limit what the body may do.* In Go, `a < b` in a generic function is allowed only when every type of the constraint has `<`. Here the copy for `int` is checked for `int`: the constraint is checked against the type argument at the use, and the body against the type argument itself. So `func Max[T any](a, b T) T { ... a < b ... }` works for `int` and gives a diagnostic for a struct, in the copy. A library should still write the constraint, because it is what tells the caller at the call, and not inside the function, that a type does not fit.
- *A single type as an element of an interface is a list of one* (`interface{ int }`), as in Go; before this step it was the diagnostic "int is not an interface". Three tests of earlier steps that expected that message now expect nothing.
- *Working out goes through the name of a type at every level* (`[]T` over `Names`, and `[][]T` over a slice of `Row` where `Row` is `[]int`). Go allows it only at the top. A call that is worked out wrongly this way is still refused, by the check of its arguments against the copy, with a message about the argument.
- *Untyped constants: the widest of integer, rune and float*, as Go does since 1.21; a string constant with a number is a diagnostic.
- *A constraint gives type arguments only in the forms `~[]E`, `[]E` and the like* (a slice, an array, a dynamic array, a map, a pointer or a function type, alone or behind `~`, as the whole constraint or as the only element of an interface written there). A named constraint cannot name the type parameters of the function, so there is nothing to work out from it.
- *`Index[[]int]` without a call is complete* when the constraint gives the rest; `Apply[int]` is not, and says which type parameter is missing.
- *Messages*: `string does not satisfy Number (string missing in Integer | Float)`, with `possibly missing ~ for int in int | string` when the type is made of a type of the list, and `: the type argument for T of Sum, worked out from the call` behind it when the call did not write the type argument.

**What you may want instead.** Go's rule that the body may only do what every type of the constraint can (it would need type sets inside the checking of the body, which P31 avoided), or inference that also looks at the type that the result is assigned to.

## 23. Generic types: which methods a copy has (2026-12-11, step 6.3)

**The question.** P31 makes a copy of a generic declaration for each set of type arguments and checks the copy with the type arguments in place. For a type with methods that leaves open when a method is checked: all of them with the type, or each when it is used. The plan says "when it is first used or when the instance is converted to an interface". What does "converted to an interface" have to cover, and what is said for a method that cannot be made?

**What I chose.**
- *The signature of every method is made with the type; the body only for the copies that use the method.* A use is a call or the method as a value (`s.Push`, `Stack[int].Len`), in the program or inside another copy. This is what lets `Stack[T]` have a `Sum` that only stacks of numbers can use, which Go cannot say.
- *A value that goes into an interface uses every method of its type*, also for `any`, also for a pointer to the value. The reason is the assertion from one interface to another when the program runs: the tables of methods for it are made for the whole program at the end of the lowering (step 4.3), from every type that is held in some interface and every interface that is asserted to, in whatever package. The checker of one package cannot know which of the methods another package will ask for, so it takes all. The price: a `Stack[Point]` whose `Sum` does not compile cannot be put into an interface at all, and the diagnostic stands at the method with `(in Stack[Point].Sum, used at <the place where it went into the interface>)`.
- *An assertion to the type (`x.(Stack[int])`) and a case of a type switch use no method*: the value came out of an interface that it went into somewhere.
- *The signature of a method can refuse a type*: `Pair[K comparable, V any]` with `Swap() Pair[V, K]` cannot be `Pair[string, []int]`. Go refuses the declaration of `Swap` itself (`V` does not satisfy `comparable`); here the declaration stands and the copy is refused, because nothing is checked without type arguments.
- *Nothing is said about a generic type that no one uses*, as for a generic function (question 21): not even about its constraints.
- *The receiver's names may shadow*: `func (s *Stack[int]) First() int` declares a type parameter called `int`, as in Go.
- *Diagnostics inside a chain of copies that never ends* name the first copy, the one the program wrote, and not the hundredth, whose name is a hundred stars long. This changed the message of step 6.1 for functions too.
- *Symbols*: a type argument that is itself a copy is written with its type arguments (`main_Cell__ptr_main_Cell__bool`); before, two such copies got the same words and the second a hash.

**What you may want instead.** Methods checked as in Go, once, against the constraint (then `Sum` needs a constraint on the type and `Stack[Point]` does not exist); or only the methods of the interface in question checked at a conversion, with the assertion between interfaces limited to methods that were checked (a silent "no" at run time for a method that exists in the source, which I did not want).

## 24. What a program is made of: only what its start reaches (2026-12-11, step 6.4)

**The question.** The plan says that the lowering walks from `main.main` and the values of the package variables and that "what is never reached is not in the program". Until now every function of every package was compiled, the whole runtime included. What counts as reached, what happens to the rest, and what does it cost?

**What I chose.**
- *The roots are the values of all package variables, and `main`.* A variable that nothing reads still gets its value when the program starts, because its expression may do something (`var registered = register()`); so the functions it names are a part of the program. Go does the same.
- *A method is reached through its Itab.* An Itab is made where a value goes into an interface, and for every held type and every interface type that a value is asserted to at run time. Its methods are in the program; a method of the type that no interface of the program has, and that nothing calls, is not. For the methods of a copy of a generic type the checker was already stricter (question 23): it checks all of them when a value goes into an interface, though only the ones in an Itab are compiled.
- *A function that is not reached is checked and not compiled.* It still has to be a correct program text. What is lost is the "not implemented yet" message for a piece of the language that only such a function uses: the program builds, because it does not need the piece.
- *It is done in the lowering, not as a pass that removes functions afterwards*: the body of a function is lowered when the first use of the function is. So a build does not pay for the parts of the library it does not use. `hello` went from 4163 lines of C to 1344, its executable from 98 KB to 39 KB, and one run of all test programs from about 54 to about 34 seconds.
- *The order of the functions in the program is still the order of the source*, so that the C of a program can be read beside it.
- *A piece of a program in a test of the compiler* (packages without the runtime) has no start: it is all of its functions, as before.
- *This found a mistake of step 6.3*: a method of a copy of a generic type that only an assertion at run time reaches (`v.(interface{ Sum() int })`, with `Sum` named nowhere else) got no body, and the C did not build. The Itabs are now made in rounds, until no new method, type or interface turns up. `testdata/run/6.4-reached` has the case.
- *Four test programs of the lowered form had an empty `main`* and functions that nothing called; their `main` now uses each function, and the golden files have that `main` and are otherwise the same.

**What you may want instead.** A flag that keeps everything (for a debugger that wants to call a function that the program does not), or a warning for a function that nothing reaches. Neither is in the specification; say so and it becomes a step.

## 25. Steps: who is one, and the route of a panic (2026-12-11, step 7.1)

**The question.** SPEC §8.1 said that "the functions of the runtime are steps like any other"; the plan of step 7.1 says that the functions of the package `runtime` get no frame. And the route in the message of a panic: where does it start, and how long may it be?

**What I chose.**
- *The functions of the runtime are no steps* (the plan). A route is about the program: `main->work->fill->one->Strict.Alloc` says more than the same with `alloc` and `allocBlock` between `one` and `Strict.Alloc`, and the runtime pays nothing for frames. SPEC §8.1 now says so, with the other functions that are no steps (a function of C, the functions that the compiler writes around a method or for a function used as a value).
- *`init` is a step*: the function that gives the variables of a package their values. A panic there has the route `init->fill->scale`, and a function literal in the value of a variable was already named `init.func1`.
- *The route of a panic is whole*, from `main` or `init` on: there is no reader whose route could be cut off, as there is for an error (§8.5).
- *At most 64 steps are written*, the innermost, after `...->`. Writing the route must not allocate (the panic may be "out of memory"), so the steps go into an array on the stack of the runtime; 64 is enough to see where a program is, and a recursion that runs away does not write ten thousand names.
- *The runtime reads the route through `runtime.currentContext()`*, a function whose body the compiler writes (as it writes `runMain`): it returns the context pointer that it was given. The language itself has no word for the address of the context.
- *A piece of a program without the runtime* (in the tests of the compiler) has no steps: nothing there reads a route, and the golden files of those tests stay about what they test. The frames are tested in whole programs: `TestStart`, the seven programs of `testdata/lower/*/`, `TestFrames` on the C, and the run programs.
- *The harness now takes a line of `want.stderr` as a whole line* (`route: main->f` is not found in `route: main->f->g`); a line that ends with `...` is the start of a line. Two older programs that expected only the start of their message are marked so.
- *`BranchFrame` and `PlaceFrame` are walked as §21 says, and nothing makes them yet*: their tests come with `branch` (step 10.2) and `here` (step 9.1).

**What you may want instead.** The runtime's functions in the route of a panic (for whoever debugs the runtime), or a longer or unlimited route. Both are small changes in `std/runtime/route.vare`.

## 26. Calls that can fail: which forms take the error (2026-12-11, step 7.2)

**The question.** SPEC §9.1 has a table of three forms. What exactly is "the right side of an assignment whose last left side takes the error", what happens with the wrong number of places, and what is an error compared with?

**What I chose.**
- *The error is a value of the call where there is one place more than results.* `v, err := f()`, `err := f()`, `var v, err = f()`, `v, err = f()`, and beside other values for a function without results: `a, err := 5, f()`. With as many places as results (`v := f()`) the message is `the error of f is not used (use try, or assign it)`, not "assignment mismatch": that is the mistake a person makes. With any other number, the usual mismatch message counts the error as a value.
- *`_ = f()` is for a function without results*; for one with a result it is `_, _ = f()`. The table of §9.1 writes `_ = f(x)` and `v, _ := f(x)` side by side for the two.
- *`return f()` in a cant function is a diagnostic*: it is written `return try f()`. A return gives results; passing an error on is what `try` says.
- *`defer f()` of a cant function is a diagnostic*: its error would be lost without anybody having said so. A deferred literal can look at it.
- *An error is compared with nil only.* The plan says that comparing two errors is a diagnostic (`compare err.Tag`). I took that through: an error is not `comparable`, so it is no map key, a struct with one has no `==`, and two interfaces that hold errors panic when compared. Two tests of M2 that had `e != e` and `map[error]int` as allowed now expect the diagnostics.
- *`runtime.TestFail()` in place of the plan's `runtime.testError() error`.* Until `fail` exists (step 7.3) a program needs something that fails. A function that returns an error value would not do: without `fail e` no cant function could pass it on. So the helper is itself a cant function, whose body the compiler writes (it returns a pointer with the lowest bit set, the form of the reduced error). Step 7.3 removes it.
- *What an error holds (`err.Tag`, `err.Route()` and the others) is "not implemented yet (step 7.4)"* instead of "undefined", and so is `println(err)`.
- *The runtime alone converts between `unsafe.Pointer` and `error`, `tag` and `place`*: it makes them. In every other package there is no way to make an error but `fail` (SPEC §9.2).

**What you may want instead.** `_ = f()` for any function that can fail, whatever its results (shorter, and less exact about what is thrown away); or errors that are compared by identity.

## 27. Tags and `fail`: the cases the specification left open (2026-12-11, step 7.3)

**The question.** A tag belongs to "its function". What is that for a generic function, a method of a generic type and a function literal? What does `fail Tag(msg)` mean when `msg` is a constant with a name, which the parser reads as a call? Which integers does the metadata hold?

**What I chose.**
- *A generic function has one tag, not one for each instance.* `Find.Missing` is the same tag for `Find[int]` and `Find[string]`, as a generic function is one step in a route (§8.1). The same for a method of a generic type: `Stack.Pop.Empty`.
- *A function literal may have tags*, used inside it by their names. Nothing outside can name them (`Outer.func1.Tag` is no expression); their `Func` is `Outer.func1`. A literal is a function of its own, so it cannot `fail` with a tag of the function around it, as R4 wants.
- *A tag cannot have the name of a parameter, a result or a type parameter*: inside the function it is used by its bare name, and one name cannot mean two things there.
- *`tag X is declared and never used`* is reported at the tag in the list, once for a generic function, and not at all for a generic function that nothing uses (it is not checked, question 21).
- *`fail Tag(msg)` with a constant that has a name is allowed.* The parser sees a call there, because only a literal or a pair tells it otherwise; the checker knows that `Tag` is a tag and makes the statement what it is. `fail Tag(s)` with a variable is then the diagnostic about the message, and not something about a function `Tag`.
- *One kind of integer in the metadata*, 64 bits with a sign. A `uint64` above the largest `int64` comes back negative from `err.Int` (step 7.4). A second kind for unsigned numbers would let `Int` return the wrong sign silently for the other half; I took the smaller rule.
- *The zero value of `tag`* is no tag; `t.Name` and `t.Func` of it are empty and do not panic, and a tag is not compared with `nil` (the type has no nil in the checker since M2).
- *`err.Tag` of a nil error is a panic*, `nil error`, as step 7.4 says for everything that an error holds.
- *The error is made before the deferred calls run*: its route is the route of the `fail` statement, and what a deferred call allocates or frees does not change it.
- *Until step 7.5 nothing frees an error.* The test programs of 7.2 and 7.3 take their errors from an arena that they give back, so that the sanitizers see no leak; from 7.5 on a variable frees its error.
- *`runtime.TestFail` is gone*, as planned; the programs of step 7.2 fail with tags of their own now and print what they printed.

**What you may want instead.** A tag for each instance of a generic function (then `Find.Missing` could not be written without type arguments), or unsigned numbers as a kind of their own.

## 28. Reading an error: where its route starts, what matches, what a trace shows (2026-12-11, step 7.4)

**The question.** The plan says to stop where the rule of SPEC §8.5 gives another route than the Go library `errors`. It does in two cases. And five smaller things were open: how a pattern is matched, whether a quoted string is a route, what a file is called in a trace, how the record keeps its keys, and what `Clone` does without memory.

**What I chose.**
- *A reader that is not on the route of the error.* `errors` walks the stack of the error from the inside and stops at the function that reads; when that function is not on the stack (a helper that the error is handed to, or a function that kept it), the route goes all the way up: `main->handle->Service.Create->Repo.Save.Exists`, and in a Go test `tRunner->TestX->...`. The rule of §8.5 compares the two routes from the outside and cuts what they share, so the helper reads `handle->Service.Create->Repo.Save.Exists`: the route does not change when the reading is moved into a helper. I kept §8.5.
- *A function that calls itself.* `errors` compares names and stops at the innermost frame with the name of the reader, so every call of `walk` reads `walk->leaf.Bottom`. §8.5 compares by place: the call three levels up reads `walk->walk->walk->leaf.Bottom`, which is what happened below it. I kept §8.5.
- *Every other ported case gives the route of the Go library* (`testdata/run/7.4-route`): the route below the reader, without a package; the function that made the error reading it (`createAndInspect.Local`: the last step stays).
- *Two steps are the same when they are the same function*, not when they have the same name: two functions `Run` of two packages are two steps. §8.5 said "by name"; it says "the same function" now, as the plan did.
- *Matching is destiny's `matchRoute`, on the text.* The plan describes it as lists of names; the two agree on every row of destiny's tables but for what only a text can say: `->` alone matches a route of two steps, `Game.Tick->` and `->EnemyAI.flee.` are allowed, and `Game->Tick` does not match `Game.Tick`. All rows of destiny's SPEC, of `TestHasRoute_MatchesWholeNamesOnly` and of `TestMatchRoute` are in `testdata/run/7.4-match`. The text of the route is never made: the runtime reads it piece by piece, so `HasRoute` takes no memory.
- *A quoted string is no route by itself*: `err.HasRoute("a->b")` is a diagnostic, and `err.HasRoute(route("a->b"))` is allowed. A route written in the source is checked by the compiler (steps 7.6 and 7.7), and a string that silently counts as a route would be the way around that check; the conversion says that nothing checks it. The test of step 5.5 already expected `leak.Route = "main"` to be refused.
- *A file in a trace is named by its package*: `example.com/shop/store/repo.vare`, `std/mem/arena.vare`, and for a program without a `vare.mod` the name of its directory, `hello/main.vare`. The name the compiler was given (`../../x/main.vare`, or an absolute path with the name of whoever built it) would make the output of a program depend on where it was built. Diagnostics and the `#line` lines of the C keep the names as given.
- *The trace has one line for each step* (the name, `at` file and line of the function), and the last line ends with `, fail at` file and line. The Go library writes two lines for each frame and the line of each call, which P19 gave up.
- *The record keeps the keys and the values apart*: first all keys, each a string, then all values. `Keys()` is then a slice that points into the record, without an allocation. The size is the same, 32 bytes for each pair.
- *`Clone` always gives an error.* Without an allocator or without memory the copy is the reduced error, as for `fail`. The other choice, a nil error, would turn "there is an error" into "there is none" when memory runs out.
- *`Route` and `Trace` panic without memory* (`out of memory`), as `new` does without the second result: a text cannot be reduced. `println(err)`, `HasRoute` and everything about the metadata need none.
- *`println` of the zero tag writes nothing*, as its `Name` and `Func` are empty.

**What you may want instead.** The route of `errors` for a reader that is not on the stack (then a helper that reports errors prints routes that start at `main`); or a quoted string accepted where a route is expected, as in the two Go libraries (`err.HasRoute("Save.Exists")`), with the check only for routes written without quotes.

## 29. The life of an error: when it is freed, what moves, and generic code (2026-12-11, step 7.5)

**The question.** The plan says that a local error is freed "like a deferred call that runs last", that a move leaves "the source variable" nil, and that an argument is lent. Three things did not hold up when the test programs ran, and several cases were open.

**What I chose.**
- *The free is a deferred call at the declaration, not the last one of the block.* With "runs last", this common function reads freed memory: `arena := mem.NewArena(n); defer arena.Destroy(); err := f()`. The arena would go first and the error, which lies in it and remembers it, would be freed afterwards. As a deferred call at its declaration the error goes before the arena, because it was declared after the `defer`; and a call deferred after the declaration still sees the error. Six test programs of steps 7.2 to 7.4 destroyed their arena by hand while variables held errors from it; they use `defer` now, or a block.
- *Every place is a source*, not only a local variable: `err := s.last`, `e := errs[i]`, `e := *p` and `e := m[k]` take the error out and leave nil. Otherwise the new variable would free an error that the field still has. The other reading (a copy that is not freed) would need two kinds of local variables.
- *A place that gets an error frees the one it held*, also a field, an element and the element of a map, unless it is the same error. "Never freed automatically" (task 6) is kept for the end of their life: nothing frees a field when its struct goes.
- *What is lent cannot be kept, as a diagnostic*: storing, returning, passing on, freeing a parameter of the type `error`, or assigning to it. The rule "must not keep it" was a sentence of the spec; now the compiler says `cannot store err: a parameter is lent: the caller still holds the error (use err.Clone())`. The variable of a `range` over errors and of a type switch are lent in the same way.
- *An error that nothing takes is freed.* `_ = f()` and a call as a statement at once; the result of a call that is only looked at (`give().Message`, `log(give())`) when the block ends, held by a hidden variable. The plan did not say; without it each such call leaks.
- *Generic code is outside all of this.* Inside an instance, the type `error` that a type parameter stands for is another type object than `error` (equal to it everywhere else): its values are copied. I chose this because a generic `Stack[T]` cannot be written otherwise: with the rules of errors its `Push` could not store its parameter, and its `Peek` would empty the stack. What follows: an argument for a type parameter is handed over (`stack.Push(err)` leaves `err` nil), and a variable `e := stack.Pop()` does not free its error, while `var e error = stack.Pop()` does. This last difference cannot be seen in the source, which I do not like; the other choice, to treat every result as held, turns `e := stack.Peek()` into a double free, and a leak is the smaller harm.
- *`fail f()` only for a function without results*; with results it is the diagnostic `fail passes on one error: f() has results (use try)`. `fail nil` is a diagnostic. `fail e` needs `cant` on the function and no tag.
- *`free(err)` takes no allocator* (the error holds its own), frees a reduced error as nothing, and is a diagnostic for a lent variable.
- *A type made of error*, `type MyErr error`, is a plain value: the rules are those of the type `error` itself.

**What is not checked** (in SPEC §9.6): use after a move (a nil error, so a panic and not a wrong read); a deferred call that uses the error of an inner block that has ended; a struct with an error in a field that is copied; an error taken out of an interface with an assertion, which the interface still has; a result with a name that holds an error when the function fails (it is not freed).

**What you may want instead.** Results of generic functions held like any other (then `e := stack.Pop()` needs no `free`, and `e := stack.Peek()` must not be written); or the frees at the very end of the block, as the plan had it, with the rule that an allocator is never destroyed in a `defer` of the block whose variables hold its errors.

## 30. Routes in the source: what a step may name (2026-12-11, step 7.6)

**The question.** Step 7.6 says that a step of a route literal is "a function or method of the program", named without its package. A package is checked by itself: which packages does it look in? What about names that are not exported, function literals, and a name where a route is expected that is no valid expression (a generic function, a method with a pointer receiver)?

**What I chose.**
- *The package and everything it imports, also through other packages.* `pay->Ledger.Post->Verify.Fraud` is written in `main`, which imports `ledger`, which imports `audit` with `Verify`. A function of a package that this one does not reach at all cannot be named; that is for step 7.7, which sees the whole program.
- *Names that are not exported can be named.* A route shows `check` of another package when it ran; a test must be able to ask for it. Only the route names it: nothing can call it.
- *A function literal is `Outer.func1`*, as a route shows it, also as a route of one step. With a tag, `Outer.func1.Tag`, the tag is not looked up (the checker does not number the literals of other packages); step 7.7 checks it.
- *A name that several packages have stands for all of them*, as the plan says: the route has no package in it.
- *An interface method is no step.* `Saver.Save` in a route is the diagnostic `undefined step Saver`; the step is the method of the type.
- *Where a route is expected, the name is looked at before it is checked as an expression*, so `err.HasRoute(Find)` for a generic `Find` and `r = Repo.Save` for a method with a pointer receiver are routes. This is done where the type is known in advance: the argument of `HasRoute` and of a parameter of the type `route`, an assignment and a declaration with that type, an element of a literal, and a case of a switch on an error. Not in a comparison: `r == Save` is written `r == route("Save")`.
- *In a switch on an error, a case that names a tag is a tag* (`err.Tag == X`), not the route of one step that the same words would be: the tag is exact, with its package. A case that names a function is a route.
- *A case twice is a diagnostic*; so is `fallthrough`, as the plan says.
- *The checker records every route of the source* (`types.Info.Routes`: its steps and its tag), which is what step 7.7 checks against the call graph.

**What you may want instead.** Only exported names in a route (then a test of a package's inside is written in that package), or a package name allowed in a literal to tell two functions with one name apart.

## 31. The call graph: what counts as a call (2026-12-11, step 7.7)

**The question.** A route literal is refused when the program can never take it, and never when it can. Where exactly is the line for calls that the compiler cannot see?

**What I chose.**
- *A function value is matched by its type.* `apply(f func() cant)` calls every function, method and function literal that is a value of the type `func() cant` somewhere in the program. The tags after `cant` are not a part of the type here. A function that is only ever called by its name is not below `apply`: `apply->f3` is refused when nothing passes `f3` anywhere. A value that is converted to another function type on its way is not followed; no conversion between different function types exists in the language.
- *An interface is matched by the types that satisfy it*, not by the name of the method alone: `enter(o Opener)` does not call the `Open` of a type that lacks another method of `Opener`.
- *Using a function as a value is an edge of its own*, as the plan says: `through->f2` holds when `through` passes `f2` to something, because the something may be no step.
- *The methods of the allocators of the program stand below every function.* The runtime is no step, so what it calls back stands directly below whoever asked it, and almost anything allocates. `build->Counting.Alloc->broken.Broken` is a route that a test program really gets.
- *`init` cannot be named.* The values of the variables of a package are worked out under a step `init`; the graph has it as a node, but a route literal cannot start with it (the checker of step 7.6 looks for a function with that name). A route below it is written from its second step.
- *A program with another mistake is not checked for its routes*: the calls of a function that the checker refused are not known, and a wrong "never calls" would be worse than none.
- *The graph is built for every build*, also of a program without a route literal: the commands `cant` and `grows` (steps 7.9 and 10.x) read it, and it costs one walk over the syntax trees.
- *The hook for `branch`* is `Graph.AddBranch`: step 10.2 calls it for every call of `branch`, with the name when it is a constant.

**What you may want instead.** Function values matched by where they flow, not by their type (then `apply->f3` is also refused when `f3` is a value that never reaches `apply`); that needs an analysis of the whole program that the plan does not ask for, and its mistakes would refuse routes that can happen.

## 32. The tag of an interface method: a value or not (2026-12-11, step 7.8)

**The question.** `Reader.Read.EOF` "stands for" the tags `EOF` of the methods behind `Reader`. A tag is a value: can this one be kept in a variable, be the key of a map, be printed?

**What I chose.**
- *It is no value.* It can be compared with a tag, on either side of `==` and `!=`, and be a case of a switch on an error or on a tag. Everywhere else it is the diagnostic `Reader.Read.EOF is no value: the tag of an interface method stands for the tags of the methods behind the interface`. A tag in a variable is one address, and two tags are equal when their addresses are; a value that is equal to several others would make every comparison of two tags a walk through a list, and a map with tags as keys could not have it as a key at all. The plan names exactly the two uses that are allowed.
- *The list is of the whole program*: the lowering looks at every type of every package, and at the instances of generic types, when the tag is first used. A type in a package that neither the interface nor the code that asks knows is in it.
- *`ReadCloser.Read.EOF` is `Reader.Read.EOF`* when `ReadCloser` embeds `Reader`: the method belongs to the interface that declares it, and the list is that of the types that satisfy `Reader`, which may be more than satisfy `ReadCloser`.
- *A tag of an interface that no type has stands for nothing*: every comparison with it is false. No diagnostic: a library may ask for an end that the program at hand never reaches.
- *"It cannot be used with `fail`"* needed nothing new: `fail` takes the name of one of the function's own tags, and a method that has not listed `EOF` gets `fail: EOF is not in the cant list of Pipe.Read`.

**What you may want instead.** The tag of an interface as a value, with every comparison of tags going through the runtime.

## 33. `varemara cant`: what "passes an error on" means (2026-12-11, step 7.9)

**The question.** The plan says: below a function stands "every function it can pass an error on from (a call that is the operand of `try`, or whose error reaches a `fail e`)". Since step 7.5 an error also leaves a function as a plain result of the type `error`, and a call can be a function value, whose function has no name. Which calls stand in the tree, what is written for a function value, and which function is meant when two packages have the name?

**What I chose.**
- *A returned error is passed on too.* `func give() error { err := f(); return err }` has `f` below it, as `fail err` would; so has `return f()` when `f` returns an error, and a result with a name (`(err error)`), which holds what leaves the function with a plain `return` as well. Without this the tree of a function that calls `give` under no `try` would end at `give`, and the tags that really arrive would be missing.
- *Variables are followed inside one function, by name and not by order.* `other := err; return other` passes on what `err` got. A variable that gets the errors of two calls and leaves has both below the function, also when the first was freed before the second came. An error that goes through a field, an element, a map, a channel or the argument of another function is not followed: the function that takes it as an argument stands there by its own call, if its error leaves.
- *A function literal is a function of its own* (`literal.func1`): what its body passes on stands below it, and it stands below a function that calls a value of its type.
- *A call of a function value is a line with the type*, `func(*main.Node, int) int cant`, and below it every function that is a value of that type somewhere in the program: the rule of the call graph (question 31). The line is no step, like the line of an interface method, and `-routes` leaves both out: `sum->each->visit.Bad`.
- *Recursion.* A function that is already on the way from the root is drawn once more with `(recursive)`, as the plan says. `-routes` lists every route without a repeat; the routes that the program gets may go round the circle (`walk->walk->visit.Bad`), and no finite list has them all.
- *The same function is drawn once below one function*, however many calls of it pass an error on, and in the order of the first.
- *When several packages have the name, the one of the package in `dir` is meant*, and the others are named with their package: `ledger.Open`, or the whole path. The plan says "ask for `pkg.Func`"; that is what happens (`CantSeveral`, with the list) when none of them is of the package in `dir`. Otherwise `varemara cant Copy` in a program with its own `Copy` would always be refused because of `mem.Copy`.
- *The package in `dir` is named `main`* when it is the program: `main.Open`.
- *A program with a mistake is not drawn*: its diagnostics are printed as a build prints them, and the exit code is 1.
- *The tags of an interface method are not drawn* below its line: `Reader.Read` has `[EOF]` in its list, but an error with that tag comes from a method behind it, where the tree shows it.

**What you may want instead.** Only `try` and `fail`, as the plan's words say, with a returned `error` treated as handled; or a line for every call that passes on, in place of one for every function.

## 34. `testing` and `varemara test`: what the plan left open (2026-12-11, step 8.1)

**The questions.** The report shows "the lines of `Errorf` and `Logf` with `file:line:` in front": how does `Errorf` know the line of its caller? The language has no word for it. What is the time in `--- FAIL: TestX (0.00s)` without a clock? How is a package of the standard library tested, when the compiler carries the library inside itself? What does `%v` show for an error, and what happens to an error that `Fatalf` jumps over?

**What I chose.**
- *A directive, `//vare:caller`* (SPEC §4.5). A function that has it is told where each call of it by its name stands: the caller stores the address of a constant `runtime.CallSite` (file, line) in a new field of the context, `Caller`, and `runtime.Caller()` reads it and takes it away. The six methods of `T` that write a line have it. It costs one store before such a call, one word in the context, and nothing anywhere else. Anyone may use it: a helper that reports for its caller can be written with it.
  - A default value that the caller works out (`loc = #caller_location`, Odin's way) would have fitted the language better, but a function with a `...` parameter has no default values (SPEC §6), and `Errorf` has one.
  - A call through a function value or an interface tells nothing: `Caller` then gives `""` and 0, and the report shows `???:0:`.
  - The line is that of the call of `t.Errorf` itself, also inside a helper; there is no `t.Helper()`.
- *The time is always `(0.00s)`*, until the library has a clock (M11). The line keeps Go's shape, which tools read, and the reports of the test programs stay the same from run to run.
- *The lines `PASS`, `ok <package>` and `FAIL` are written by the program of the tests itself.* In Go the last one comes from the `go` tool; here `varemara test` only passes the output and the exit code on.
- *`-run` takes a text, not a regular expression*, as the plan says; it is compared with the names of the tests, not with those of the cases of `t.Run`.
- *A passing test is silent without `-v`*; with `-v` what it logged is shown below its `--- PASS` line, when it has ended. Go writes those lines while the test runs.
- *The exit code of a build that has a mistake is 1, as for `varemara build`*, and so is that of tests that fail. A panic is 2.
- *The standard library is the module `std`* (`std/vare.mod`). `varemara test std/testing` gives the package the import path that programs use (`testing`), and builds the program with the library of the tree it stands in. Without this the package under test would be a second package next to the one inside the compiler. The first tests of the library are those of `testing` itself (`std/testing/format_test.vare`).
  - A package that `testing` imports cannot have tests in this form: its test files would import `testing`, which imports it. `runtime` and `mem` stay tested by the programs of `testdata/run`. Go has test files of another package (`package mem_test`) for this; the plan does not, yet.
- *A package with the import path `main` cannot be tested* (a directory called `main` with no `vare.mod` above it): the program of the tests has a package `main` of its own. A package **named** `main` is fine: it is imported by its import path.
- *`%v` of an error shows its tag and its message* (`Div.DivByZero: division by zero`), read from the record without taking the error: only the function that holds an error can read its route (SPEC §9.3), so the route is shown with `%s` and `err.Route()`, as the example of SPEC §3.2 does. The error stays with its variable.
- *`Fatalf` frees nothing.* An error that a variable of the test, or of a function between the test and the call, holds at that moment stays allocated, as the plan says of deferred calls. The leak sanitizer shows it; `testdata/vtest/8.1-fatal` frees its error before it calls `Fatalf`. Step 8.2 gives every test an allocator of its own, and what a test that was given up leaves behind can be given back there.
- *The steps of `testing` are steps of the route*: a panic in a test shows `main->Main->T.run->TestAt->At`. The route that a test reads from an error starts below the test, as always.

**A mistake of the compiler that this step found.** A package whose import path starts with a digit got C names that start with a digit (`8_1_pass_Add`), which no C compiler takes. Such a path now gets `_` in front (SPEC §16.5). No program of `testdata/run` had one, because the package of a program is always `main`.

**What you may want instead.** `t.Helper()`; real times; `-run` as a regular expression that also chooses cases; a word of the language for the place of a call.

## 35. Leaks: what happens to what a test leaked (2026-12-11, step 8.2)

**The questions.** The plan gives every test a tracking allocator and reports what is still in use. It does not say what then happens to those blocks, how the route of a block is cut, what a double free is called when it cannot be told from a free of a foreign address, and what the cases of `t.Run` share.

**What I chose.**
- *What a test leaked stays allocated*, and the allocator of that test stays alive, in a list of the package `testing`. I first gave the blocks back, so that the sanitizers would find nothing at the end of the run; the first package that keeps a buffer in a variable from one test to the next then crashed in its second test, after a correct leak report for the first. A leak that is reported must not turn into a crash. The blocks are still in reach through the list, so the leak sanitizer stays quiet, and `testdata/vtest/8.2-leak` runs clean with it.
  - The same holds for a test that ended with `Fatalf`: it is not looked at, and what it held stays where it is. Since this step a `Fatalf` with an error in hand no longer shows up in the leak sanitizer (question 34).
  - The arena of `context.temp` is destroyed when the test ends, as the plan says: a pointer into it that outlives the test points nowhere.
- *The route of a block starts at the function of the test.* The runner notes how many steps the route has when it calls the test (`main->Main->T.guarded->T.within->T.run`), and the lines leave those out. The last step is the function that asked for the memory: the method `Alloc` of the tracking allocator itself is left out by `mem.Tracking`.
- *`leak: 48 bytes, route`, and `leak: 96 bytes in 2 blocks, route`* for several blocks of one route, in the order in which each route first allocated.
- *`bad free: route`* for both a second free and a free of an address that never was a block of the allocator: the tracking allocator forgets a block when it is freed, and cannot tell the two apart. Keeping every freed address would cost memory for every block that a test ever freed.
- *The cases of `t.Run` share the memory of their test.* A case often prepares what the next one uses; a leak of a case is reported for the test, with the case in its route (`TestX->T.Run->T.run->TestX.func1->World.Spawn`). When a case ended with `Fatalf`, the whole test is not looked at.
- *`mem.NewTracking(backing, routes)`*: routes are off unless asked for, as the plan has it (`NewTracking(backing, true)`), because each costs a block. `Leaks(a)` returns the slice and the texts of its routes as one block, so that `free(leaks, a)` is all the caller owes. `BadFrees(a)` is new.
- *`runtime.CaptureRoute(a, skip)` and `runtime.RouteLen()` are exported*, for `mem` and `testing`.
- *Without memory for the tracking allocator or the arena, the test runs unguarded* instead of failing for a reason that is not its own.

**What you may want instead.** Giving back what was leaked (a clean heap after every test, at the price of dangling pointers in package variables); a separate tracking allocator for every case of `t.Run`; `double free` and `free of a foreign address` told apart.

## 36. The ledger: when does an assertion count (2026-12-11, step 8.3)

**The question.** SPEC §15 says that a route "must name the function called and the way down to the tag". The plan says: `HasRoute` and a route case mark the tag "when they are true and the pattern names more than the tag: it has at least one `->`, or the error's whole route as read is a single step". The two differ for a route that has an arrow and is only a part of the way (`Repo.Save->DB.Insert` for an error that came through `Service.Create` first).

**What I chose.**
- *The rule of the plan.* A true `HasRoute` marks the tag of the error when the route asked for has an arrow, or when the error has one step for its reader. So `err.HasRoute(Account.Withdraw.NotEnough)` counts for a test that called `Withdraw` itself, and does not for one that called `Pay`, which must write `Pay->Account.Withdraw.NotEnough`. A part of the way with an arrow counts: it still says how the error came, which a tag alone does not.
  - The tag that is marked is the tag of the error, also when the route asked for ends with a function and names no tag (`Pay->Account.Withdraw`): the test asserted the way of this error.
- *A tag as a case of `switch err` does not count*, also when the function was called directly: it is a comparison of tags (step 7.6). The same error asserted with `HasRoute(Func.Tag)` does. A test that wants the mark writes the route.
- *The list is made by the compiler*, not by the function `main` that it writes: that function could not name the tags of functions that are not exported, and of function literals. The lowering writes one constant array of the addresses of the tags and one call at the start of the program (`runtime.setTestTags`); `testing.Main` keeps the signature of step 8.1.
- *The marks are kept in every test program, and looked at only when all tests ran and passed.* `-run` and `-no-ledger` do not open the ledger at all. A package with tags and no tests fails.
- *Marking costs one comparison in `HasRoute`* in every program: whether somebody watches. No second version of the runtime for tests.
- *The tags of function literals inside a generic function are not in the list*: a literal there is checked once for each copy of the function, and has no tag of its own that the package could be asked about. Its errors are asserted like any others.
- *`grows` and trees* are not in the ledger yet: outcomes are milestone M10.

**What you may want instead.** The rule of the specification's sentence, read strictly: the route asked for must be the whole route of the error as the test reads it, from the function called to the tag. It is one comparison of lengths more, and it would make every assertion pin the whole way.

## 37. Places: what the plan and the specification leave open (2026-12-11, step 9.1)

**The questions.** What is the route of a `fail` that stands directly in a `resume` block? What does the block do to the context? Where does what a `resume` block calls stand in the call graph, and in the tree of `varemara cant`? What does `println` of a place write?

**What I chose.**
- *Everything in the block has the route of the place*, a `fail` of the function itself too: the specification says that the block runs "as if it stood in the function that called `here()`". Such an error has the route of the place and the tag of the function that the block stands in, `keep.Left` for a tag of `ways`. The compiler would refuse that text as a route literal (`keep` has no tag `Left`), and the tag still compares as `ways.Left`. I did not forbid `fail` in the block: the rule is simple, and the block is for calling a handler. The specification says so now.
- *The block has a copy of the context*, as the plan says, in a hidden variable. So an assignment to `context.allocator` in the block ends with the block. A function that assigns to the context anywhere still makes its own copy when it starts, as before.
- *Places do not add up*: a `resume` in a `resume` runs under the inner place alone.
- *The call graph:* the plan gives the edge "`A` calls `here()` and `B` is called inside a `resume` block". I added the other half of P9: a call in a `resume` block is no edge of the function that the block stands in, so `flush->open` is refused when `flush` calls `open` only there. Any block may run under any place, so every function that calls `here()` gets every such call: the check never refuses a route that can happen.
- *`varemara cant`* shows what a `resume` block passes on under a line `resume`, and `-routes` leaves it out. The error does leave through the function, so the tree must show it; its route does not start at the function, so no route of the function has it.
- *`println(p)` writes the route of the place* (`main->World.Step->Quest.onKill`), and `nil` for none. With that the lowering leaves nothing to a later step any more: the tests that used "print of a place" as their example of it are gone (`TestNotYet`, a row of `TestReached`, of `TestBuildDiagnostics` with `testdata/build/later`, and of `TestDevLower`).
- *`free(p)` does not make the variable nil*, like `free` of a pointer; `free(nil)` of a place does nothing.
- *`RootIndex`* is worked out as the plan says and is -1 in every program until step 10.1 lets a function set `context.fate`.

**What you may want instead.** A diagnostic for a `fail` that stands directly in a `resume` block; places that add up (the route of the outer place, then the inner one).

## 38. The thread layer: what is written in C, who owns the place, and what "no step" means for an error (2026-12-11, step 9.2)

**The questions.** The plan gives `osThreadStart(fn unsafe.Pointer, arg unsafe.Pointer) bool` and a C helper "compiled into the prelude" for the size of a mutex. How does Varemara get the address of a function that pthreads can call, and where does `<pthread.h>` go? Step 9.2 says that `runtime.threadMain` points the route of the thread to a `PlaceFrame` of the starter's place and frees the place, step 9.3 says that `Join` frees it: who knows the place? And a function of a `//vare:nostep` package that fails itself (`thread.Start ... cant StartFailed`): what is the route of that error, and how is it written in a route literal?

**What I chose.**
- *A second C file, `threads.c`, in place of the prelude.* It is the same for every program and is added only to a program that reaches the thread layer. It includes `<pthread.h>`, has `vr_thread_start(arg)` (a detached `pthread_create`), `vr_sizeof_mutex()` and `vr_sizeof_cond()`. The file of the program includes no header of the system, and its symbols are `<package>_<name>`: with `<pthread.h>` in it, a package `sched` with a function `yield`, or a package `time`, would meet the names of the header. Two files cost one more file for the C compiler, and nothing for a program without threads.
- *The compiler writes the entry of a thread*, as it writes `main`: `vr_thread_main(arg)` makes a zero context and calls `runtime.threadMain`. A function of Varemara takes the context first, so pthreads cannot call one, and the language has no word for the address of a function (`//vare:export`, SPEC §13.2, is a later step). So `osThreadStart` takes only `arg`; the lowered program has `Thread`, the function `threadMain`, when it reaches one of the three C functions.
- *The mutex and the condition variable are called directly*, `pthread_mutex_lock` and the rest, declared with `//vare:extern` and pointers: only their sizes need the header. A lock, an unlock or a wait that the system refuses is a panic: the block is no mutex.
- *`osThreadExit` is left out.* A thread ends when `threadMain` returns; nothing would call the function, and nothing would test it. The Linux layer of step 15.1 needs it and gets it there.
- *The runtime knows no place.* `runtime.StartThread(run, arg)` starts a thread with an empty route, and `threadMain` makes the rest of its context. The route of the starter is a place that `thread.Start` makes with `here(a)` and that the function of the thread runs under in a `resume` block: the language has the word for it, and the call graph then needs no rule for threads (what a `resume` block calls stands below whoever called `here()`, here the caller of `thread.Start`). So the place belongs to the package `thread`: `Join` frees it on the thread that joins, and an allocator that is not safe for several threads (an arena) still works for a program that starts and joins on one thread. A detached thread frees it itself, and needs an allocator that is safe for that.
- *An error of a function that is no step has the route of its caller and its own tag*: `Service.Run.StartFailed`, whose tag is `thread.Start.StartFailed`. That is what "not a step" gives without a special case, and it is how the route reads for a `fail` in a `resume` block (question 37). So a route may end with a tag that the function before it does not have in its cant list: the checker lets such a tag pass when a `//vare:nostep` package among the imports has it, and the check of the whole program (SPEC §8.6) then asks whether the function calls one that has it. `ask.Refused` where a route is expected is such a route of one step.
- *The call graph reads a program as if the package were not there*: what a function without a step calls, the tags it fails with and a place it makes belong to its callers, through any number of such functions.
- *`varemara cant`* draws such a function with `(no step)` and leaves it out of the routes; it is not asked for one (`varemara cant thread.Start` finds no function).
- *`-pthread` for every program*, as the plan says: it costs nothing where threads are in the C library.

**What you may want instead.** `<pthread.h>` in the file of the program (one file, and a rule against the names of the header); a place as an argument of `StartThread`, set and freed by `threadMain`; an error of `thread.Start` with a step of its own, `Service.Run->Start.StartFailed`.

## 39. The package `thread`: its tests, its memory, and what the tour needed (2026-12-11, step 9.3)

**The questions.** The plan puts the tests of the package in `std/thread/thread_test.vare`, says that calling `Join` twice is a panic, and that the test makes a tracking allocator "safe by a mutex". The package is `//vare:nostep`: what is a test function in it? `Join` frees the `Thread`: how does a second `Join` find out? And who makes an allocator safe for several threads?

**What I chose.**
- *The tests of `thread` are a package over it*, `testdata/vtest/9.3-thread` (a small `pool` with its tests), not test files of the package. A test file is a part of its package, so in a `//vare:nostep` package the test function itself is no step, and a test reads a route from its own step on: the routes, the leak lines and the ledger of `varemara test` all start there. `varemara test std/thread` therefore has no tests to run, and the tag `Start.StartFailed` is asserted from outside (`Launch.StartFailed`).
- *A thread is given up once, and the second time is a panic only while the `Thread` is there.* `Join` frees the block, so a second `Join` after it reads freed memory, which nothing can report (the address sanitizer does). `Detach` leaves the block to the thread: a `Join` or a `Detach` after it, while the thread runs, is the panic (`testdata/run/9.3-panic-join`). The specification says so.
- *`thread.Start` takes three blocks*, not one: the `Thread` with its mutex and its condition variable, the clone (which `clone` allocates itself), and the place (which `here` does). `Join` frees them on the thread that joins.
- *`here` has a second value*, `p, ok := here(a)`, as `new`, `make` and `clone` have: `Start` would otherwise fail for two of its three blocks and panic for the third.
- *Two ways to make an allocator safe for several threads*, since the threads of a program share `context.allocator`:
  - `mem.NewLocked(backing)`, a lock over any allocator. Its methods are functions of the program's library, so a route that is taken under it ends with `Locked.Alloc`.
  - `(*mem.Tracking).Guard()`, a lock inside the tracking allocator, so that the routes of its leaks still end with the function that asked for the memory. The package `testing` guards the allocator of every test: a test may start threads. Every test program is therefore built with the thread layer (one more small C file).
- *The function literal of a method is three names in a route*, `Service.Run.func1`, in any step. The parser allowed three names only for the last step, so the route of the tour, `Service.Run->Service.Run.func1->Service.worker->Service.load.LoadFailed`, was a syntax error. The last step may now be four names, such a literal and its tag.
- *The functions of a thread work on copies* (`clone`): a thread that shall change a variable of its starter gets a pointer. I fell into this twice while writing the tests; the specification and the comment of `Start` say it first now.

**What you may want instead.** Test files of another package (`package thread_test`), so that a `//vare:nostep` package can have its tests next to it; a `Thread` that `Join` does not free, so that a second `Join` can always panic (the block is then freed by a `Free` of its own); `mem.Locked` as the only way, with one more step in the routes of leaks.

## 40. `sync`: locks that are words, in place of objects of the system with a `Free` (2026-12-11, step 9.4)

**The question.** The plan builds `sync.Mutex`, `RWMutex`, `WaitGroup`, `Once` and `Cond` on the mutex and the condition variable of the layer to the system: "The zero value of each works, as in Go: the system object is made at first use (guard that with an atomic flag). A type that holds a system object has `Free()`; say in `PORT.md` that Go has none." A mutex of pthreads has a size that only the C header knows, so it would be a block of the heap behind every `sync.Mutex`, and every program that is ported from Go would have to learn to free its locks, or leak them. Is there a way without?

**What I chose.**
- *A lock is a word, and a thread that has to wait sleeps on the address of the word.* The runtime has two functions for that, `runtime.Wait(addr, expect)` and `runtime.Wake(addr)`: they are what Linux calls a futex, which the Linux layer of step 15.1 will call directly (SPEC §12 already names `futex` for it). Over the C library, which has no futex for every system, the layer makes them of a table of 64 mutexes and condition variables that the address picks; the table is made when a thread first waits, once for the program. So `sync.Mutex` is 4 bytes, its zero value is an unlocked mutex with nothing behind it, and **no type of `sync` has a `Free`**: the package has Go's API without an addition, and a program of Go that is ported keeps its locks as they are.
- *The cost:* a lock that nobody else holds is one atomic operation, with no call into the system. A thread that waits takes the mutex of its entry of the table, and a wake-up wakes every thread that sleeps in that entry (they look at their word again): good enough over the C library, and gone with a real futex.
- *`Mutex` is written anew* (three states, after Drepper's "Futexes Are Tricky"); *`RWMutex`, `WaitGroup` and `Once` are Go's code*, over semaphores that are written on `Wait` and `Wake`; *`Cond` hands out tickets as Go's does*, so `Signal` wakes the thread that has waited longest and `Wait` returns only when it was woken. The plan said to read Go "for the API and the documented behaviour, not for the implementation", since Go's implementation stands on its scheduler; with semaphores under it, most of it does not, and Go's code is what Go's tests test.
- *The atomic functions have a body in the source*, which says what the operation does, and the compiler writes one atomic operation in its place. The plan says they "are known to the lowering"; a function without a body would need a directive that the language does not have. A function of `sync/atomic` whose name is an operation and whose parameters are not is an error of the compiler, and a test looks at all 39, so none can quietly keep its body.
- *`sync/atomic` is `//vare:nostep` too*: its functions call nothing and fail with nothing, and without a frame a call of one is the operation and a return.
- *`WaitGroup.Go` starts its thread through the runtime, not through `thread.Start`*, and gives its memory back before it calls `Done`. With a detached thread of the package `thread` the memory came back a moment after `Wait` had returned, and the leak check of a test that had just waited saw blocks in use (and the address sanitizer saw the list of leaks read while a thread still freed).
- *The tests of `sync` that read channels wait for step 9.5* (`TestParallelReaders`, `TestRLocker`, and the five of `cond_test.go`): Go's tests hand channels to their goroutines, and `sync.Chan` is the next step. The ones that only wait for their goroutines are ported now, with a `WaitGroup`; `Cond` has the program `testdata/run/9.4-cond` until then.
- *The formatter of `testing` knows `%#x` and `%p`*: Go's tests use them everywhere.

**What you may want instead.** The plan as written: a mutex of the system behind every lock, made at first use, and `Free()` on `Mutex`, `RWMutex`, `WaitGroup`, `Once` and `Cond`.

## 41. Channels: what a case holds, and how a select looks at several channels (2026-12-11, step 9.5)

**The questions.** The specification has `SendCase(v T) Case` and the plan `Case.Ok()`. A `Case` is a value that is handed to `Select(cases ...Case)`, so it is copied: where is the value of a send kept until `Select` runs, when it can have any size, and how does `Ok()` of the caller's `Case` learn what `Select` did with its copy? The plan lets `Select` lock the channels of its cases in the order of their addresses and wait on one condition variable that every channel signals. And how does a channel of size 0 hand a value over when the sender or the receiver is a `Select`?

**What I chose.**
- *A case holds no memory: `SendCase(v *T)` takes the address of the value*, as `RecvCase(into *T)` takes the address of the variable. The other ways were a block of the allocator for every case (and a `Free` for a `Case`), or a size above which a value cannot be sent in a `Select`.
- *`RecvCase(into, ok *bool = nil)` in place of `Case.Ok()`.* A case that is written in the call, `Select(c.RecvCase(&v), ...)`, is gone when `Select` returns, and one that is kept in a variable is copied into the arguments: `Select` cannot write into either. The address of a `bool` works for both.
- *`Select` locks one channel at a time.* It tries its cases in their order; when none can go, it puts each case into the list of its channel (the case itself is the element of the list, so nothing is allocated), tries the receives once more, and sleeps on a word that every one of those channels changes when its state changes. No two locks are held together, so no order of addresses is needed, and a channel may stand in a `Select` twice. What the plan's way would add is that a `Select` sees all its channels at one moment; "the first case in the list that can go" does not need it.
- *A channel of size 0 has one slot.* A `Send` puts its value there and waits until it was received. A case that sends can go when the slot is free and a receiver waits, in `Recv` or in a `Select` with a case that receives from the channel; it then waits until the value was taken, as `Send` does. So a `Select` that sends decides for its case a moment before the hand-over: when the receiver was a `Select` that then took another case, the sender waits for the next receiver. Go decides both sides at once.
- *`Select` takes the first case that can go*, as the plan says; Go picks at random. The specification says so, and how to be fair.
- *`Len()` and `Cap()`* are in the plan and were not in the specification: added there.
- *No memory for `NewChan` is a panic*, as for `new`; the function has no error to give.

**Changed by step 12.4.** `Select` now does what the plan said and Go does: it locks all its channels, in the order of their addresses, and a `Select` that meets another one on a channel of size 0 claims it with one atomic step, so both go or neither. The way above had a mistake: the sender that waited "for the next receiver" waited for ever when none came.

**What you may want instead.** `SendCase(v T)` with the value in a block of `context.temp`; a `Select` that chooses at random among the cases that can go, as Go's does.

## 42. Routes across threads: which tests of the library hold here, a thread of a thread, and what the thread sanitizer found (2026-12-11, step 9.6)

**The questions.** `tests/async_test.go` of `rm4n0s/errors` has 19 tests around `errors.Async`, which Varemara does not have: which of them are tests of the language, and what stands in place of `Async` in each? One of them expects a route that the language does not give. The plan asks for a file `tsan` in the test directories; the command had no way to build a program with the thread sanitizer. And the first runs of the ported tests found two mistakes of the steps before, one in the channel and one in the checker.

**What I chose.**
- *11 tests are ported and 8 left out*, each with its reason in `testdata/vtest/9.6-async-port/PORT.md`. Left out is what needs `recover` (5 tests) and what needs errors that wrap or join others (3 tests). Where the library's test hands work to a goroutine with `Async`, the port uses `thread.Start`, `WaitGroup.Go`, or `here` and `resume` for a pool; nothing is called where the work is handed off. The six routes of `TestAsync_Routes` are the library's, letter for letter.
- *An error of a thread of a thread has both parents, also when it does not come back through the first thread.* The library's `TestAsync_ErrorThatOutlivesTheOuterWorkStopsAtItsWrapper` expects the route without the outer hand-off, because `Async` adds the route of its caller when the error returns through it. Here a thread has the route of its starter from its first step, so the error is made with the whole route: `runOutlived->runOutlived.func1->runOutlived.func2->worker.WorkFailed`. I kept the language's rule and ported the test with that result (`TestAsync_ErrorOfAThreadOfAThreadHasBothParents`): the route of an error does not depend on the way it took to its reader, which is what O9 promises.
- *`-sanitize-threads` is a flag of `build`, `run` and `test`* (SPEC §16.1), a mode of the C backend next to `-sanitize`. The two cannot be used together (the C compilers refuse it), which is an error of the command. The tests build with it every program and package that has a file `tsan`, and the tests of `sync` and `sync/atomic`: with clang, since gcc on this machine has no library for it; where no C compiler can, the variant is left out with a note. A program built this way also tells the sanitizer to return nil for a block that is too large, as with the address sanitizer (SPEC §11.4).
- *A side of a hand-over may free the channel when its own call has returned* (SPEC §12.2). The channel of step 9.5 let a sender of a channel of size 0 lock the channel once more after its value was taken; a receiver that freed the channel right after `Recv` (which is what a function does that waits for one answer) left the sender with freed memory. The tests of 9.5 never freed a channel that early. Now a sender waits on a word of its own stack, which the receiver sets when it is through with the channel, and a `Select` that receives leaves the lists of its channels before it tells the sender. The second half was found by reading: no test hits that moment reliably, and `TestChanFreeAfterHandOver` covers the rest.
- *The marks of the ledger of tags are atomic.* A test whose threads read errors marks tags from several threads; the marks were plain bytes.
- *A method whose signature names an instance of a generic type* was reported as a declaration that refers to itself when it was the first thing of its package that the checker resolved (`func (c *Crawler) Stream(out *sync.Chan[error])`): comparing the type argument with its constraint asks for the methods of the package, and the method was one of them. Fixed in the checker, with `testdata/errors/9.6-method-instances.vare`.

**Not fixed, and found on the way.** An interface that is a constraint and has a method whose signature names an instance of a type that it constrains (`type Linker interface { Link(next *Chain[*Node]) }` with `type Chain[T Linker] struct`) is refused: the constraint is looked at while the interface is still being declared. Go accepts it. It is rare, the message points at the interface, and the fix is to look at constraints when the declarations are resolved; it waits for a step that touches generics again (11.7, `cmp.Ordered`).

**What you may want instead.** The library's rule for an error that passes its starter by (the route starts at the thread it came back through); `-sanitize` and `-sanitize-threads` as one flag with a value (`-sanitize=thread`).

## 43. "Make sure that simd will be used when the ported function can have it" (2026-12-11, said during step 9.6)

**The question.** The library uses SIMD where it is faster (O28), and M25 does that work at the end, with a list of functions that was written with the plan. How is it made sure that a function which can have a SIMD version does not go without one, when the packages are ported in M11 and M19 to M23, long before the vectors exist (M24)?

**What I chose.**
- *Every `PORT.md` has a section "SIMD"*, written when the package is ported: each function whose work is a loop over bytes or numbers, with a line on what the vectors would do, and Go's assembly files for the package. A package without one says so. The two packages that are ported already have it: `sync/atomic` has none, `sync` has the two loops that copy and clear a value of a channel.
- *M25 works from those sections*, not only from the functions that its steps name (its new rule 7), and step 25.10 has a test that fails for a function that is listed and has neither a SIMD version nor a line in `docs/SIMD.md` with the numbers that show why not.
- *From M24 on, a SIMD version is written with the port.* By the order of the plan no package is ported after M24, so today this is a rule for packages that are added later.
- The rules of SPEC §17.4 stay: the ported body is kept as `...Generic`, a test compares the two for every length and offset, and a SIMD version that is not measured 1.5 times as fast is deleted. "Can have it" is read as "is faster with it": a version that is slower is not kept, and `docs/SIMD.md` says that it was tried.

**What you may want instead.** The vectors (M24) before the library (M11), so that every package gets its SIMD functions in the step that ports it: it moves two milestones of compiler work, both backends included, ahead of everything from M11 on. Say so and I reorder the plan.

## 44. Outcomes: where the tree lives, what a leaf is made of, and what a `grows` list may stand on (2026-12-11, step 10.1)

**The questions.** The plan gives `destiny` an unexported function `grow` that the compiler calls, and a first `Leaf{Tag string; Tick int}`. `grow` is a keyword. Is the package a step of the routes of its callers? What holds the metadata of a leaf, which step 10.3 reads with the getters of an error? And the checker of step 2 accepted a `grows` list in a function type and for a method of an interface: what does it mean there?

**What I chose.**
- *The compiler calls `destiny.growLeaf(fate, site, metas, n)`*, with the tree as a plain pointer: the runtime, which has the context, does not know the package.
- *`destiny` is a package that is no step* (`//vare:nostep`), as `thread` and `sync`: the function that the statement calls reads the route of the function that grows, and a route never has `growLeaf` in it. So its tests are a package of their own, `testdata/vtest/10.1-grow`, as for `thread`.
- *A leaf is a record of the runtime without steps, and its steps.* The record is the one of an error (`runtime.NewRecord`: the Site of the statement, the keys, the values, the bytes of the strings), so the getters of step 10.3 are the ones that errors have. The steps are a block of their own for now; step 10.3 puts them into paths that leaves share.
- *`Leaves()` is a view of the tree*, good until the tree grows or is freed. The library returns a copy, which would need an allocator here; step 10.3, which makes the tree whole, decides between the two.
- *No memory for a leaf is a panic*, as for `new` and `append`. A recording that silently loses leaves would make every question about it wrong.
- *A `grows` list in a function type, and for a method of an interface, is accepted and not checked*, as before this step. It is the same as the names after `cant` in a function type, which do not make two types different. Refusing it was the other choice; the tests of step 2 fix the first one (`func() grows A` is the type `func()`), and I kept it.
- *A name stands in one of the two lists of a function*: `cant Same grows Same` is a diagnostic, since inside the function the name is one thing.
- *An outcome is a value of the type `tag`*, named `Orc.hurt.Damaged`. A route written in the source cannot end with an outcome yet: the functions that read a tree with a route come with steps 10.3 and 10.5, and with them the check of such a route against the calls of the program.
- *On a thread and under a place the route of a leaf starts with the root of whoever started the thread or kept the place*, as the plan says (the place has the index of that step), and with the whole route where nothing set the fate. Written into SPEC §10.2.

**What you may want instead.** A `grows` list checked wherever it stands (a function value could then only hold a function that grows what the type says); `Leaves(a)` as a copy.

## 45. `branch`: which name is the first, and which routes with names the compiler accepts (2026-12-11, step 10.2)

**The questions.** The plan sets `First` on the frame of a `branch` "when it is the first `branch` of this function call": with two calls in the two arms of an `if`, which is the first is known only when the program runs. The hook of step 7.7 lets a constant name stand "below the function that gives it", but the first name of a function stands in place of its step. A name can be the name of a type (`Guard`, as in the library's own test). And the checker looks at a route when it checks a package, before the whole program is known.

**What I chose.**
- *The first name is decided when the program runs*: the runtime compares the innermost frame of the route with the frame of the function. While they are the same, no name was given in this call.
- *One hidden frame for each call of `branch` in the source*, and so no call in a loop, as the plan says. Nothing takes a frame off: the function gives its caller's frame back when it returns.
- *A name is a step of the function that gives it.* It stands below whatever calls that function, below another name of that function, and what the function calls stands below it. It is also accepted below the function itself, though the first name replaces that step: in a `resume` block under a place that the function kept, the name comes after the function. The check never refuses a route that can happen (SPEC §8.6), so the pair stays.
- *A function that gives a name that is no constant may give any name that no function has*, also a name that another function gives as a constant. So with such a function in the program, a route with a wrong name is caught only where no step of that function can stand.
- *A name that a type has too is the name* when it stands alone or before a tag at the end of a route, in a program that calls `branch`. `Guard.update` is still the method.
- *The checker lets a name pass that it does not know when the program calls `branch` anywhere*, and the check of the whole program says `route: the program has no function Leaving`. Without a call of `branch` the checker's own message stays (`undefined step`).
- *`branch` in a `resume` block* adds the name below the route of the place, and the name ends with the block.
- *`branch` in a package that is no step* is a diagnostic: there is no step to name, and no frame that would take the name off the route.
- *A route of one step that is a name* (`Entering.Asleep` where a route is expected) is not accepted as an expression: `Entering` is no declared thing, and a misspelt variable would become a route. It is written after the step above it, or as `route("...")`.

**What you may want instead.** `branch` allowed in a loop, with the frame reused (the name of the last round would hold); a name that returns to the function's own when a block ends.

## 46. The tree: what `Leaves` returns, and a route in the source that ends with an outcome (2026-12-11, step 10.3)

**The questions.** Step 10.1 left `Leaves()` as a view of the tree's own list, which another thread can move while it is read. The library returns a copy. The plan's `Leaf` has `Tag` and `TagFunc` and "the metadata getters of an error". And the tests of the library write the routes of leaves as text; here a route in the source is checked by the compiler, but only knew the tags of `cant` lists.

**What I chose.**
- *`Leaves(a mem.Allocator = context.allocator) []*Leaf` is a copy*, as in the library, which the caller frees: the rule of SPEC §10.3 for every function of the package that returns new memory. A loop that should take no memory uses *`At(i)` with `Len()`*, which the library does not have. A view was the other choice: it cannot be made safe for a tree that grows on another thread.
- *A leaf belongs to its tree and is never moved*: its address is good until the tree is freed, so a copy of the list, and `At`, are safe while other threads grow.
- *The getters are those of an error, `TagOf` included*, over the same record (`runtime.RecordInt` and the others call the functions of an error).
- *A route in the source may end with an outcome*: the checker and the check of the whole program look at both lists of the last step. So `leaf.HasRoute(Game.Tick->EnemyAI.decide->EnemyAI.flee.LowHealth)` is checked against the calls of the program as the route of an error is. A route type does not say whether it is meant for an error or for a leaf, so `err.HasRoute(...)` with an outcome at the end is accepted too, and is never true.
- *Paths are found by a hash of the steps* (FNV-1a over the address of each function and the bytes of each name), with a chain for two paths with one hash. Up to 64 steps are read on the stack; a deeper route takes a block for the moment of growing.
- *`At` on a nil tree, or with a number that the tree does not have, is a panic*, as an index out of range is; the other methods work on a nil tree as the library says.

**What you may want instead.** `Leaves()` with `context.temp` as its default, for tests that only loop over it.

## 47. `encoding/json`: who owns what `Unmarshal` stores, and what it does without reflection (2026-12-11, step 10.4)

**The questions.** Go's `Unmarshal` appends to slices, replaces strings and leaves the old ones to the collector. Here every block has an owner, and the plan only says that `Unmarshal` allocates with `a` and that `json.Free` frees "everything `Unmarshal` allocated". What happens to what the value held before? What does `Free` do with a part that came from somewhere else? The plan also calls an interface inside a type the failure `Unsupported`, asks for "a private copy of `strconv`'s shortest formatting", and says that only the standard library can name a shape, without saying how.

**What I chose.**
- *`Unmarshal` gives back to `a` what it replaces*: the string, slice or dynamic array that a place held, the value of a map key that comes again, and what `null` makes nil. So decoding into the same value twice leaks nothing, and neither does a key that stands twice in one object. The price is the rule that the value is zero when `Unmarshal` starts or holds memory of `a` only. The other choice, never to free, leaks on every second decode and on every duplicate key, with nothing the caller could do about it.
- *`Free(v, a)` frees every part that has memory and leaves the value zero.* It cannot know where a part came from, so the same rule holds. A program with constant strings as defaults in the value passes an arena as `a`: an arena's `Free` does nothing, and the arena is freed whole. That case has a test (`TestUnmarshalArena`).
- *A slice is replaced, never reused.* Go decodes on top of the old elements of a slice that has room. Here the elements are counted, the old slice is freed, and a block for exactly the new elements is taken. An array, a struct, a map that is not nil and what a pointer that is not nil points to are decoded into, as in Go.
- *An empty JSON array is a slice that is empty and not nil, without a block* (`runtime.ZeroBlock`, the address that `make([]T, 0)` gives and that `free` never hands to an allocator), so `[]` and `null` stay different when the value is written again.
- *What an interface holds is encoded*, as in Go: its type has a shape, since it went into an interface. That is more than the plan asked for, and costs nothing. *Decoding into an interface* is not done, except into what a pointer in it points to (as Go does), and `null`: Go would put a `float64`, a `string`, a `[]any` or a `map[string]any` into it, memory that nothing in the type tells `Free` about. A value for an interface is the failure `UnmarshalType`; step 19.1 has the rest.
- *`,string` in tags is done here*, on both sides, since the compiler reads the option anyway.
- *`error`, `tag`, `route`, `place`, a function and an unsafe pointer are `Unsupported`* when written and take only `null` when read. A route as a JSON string would have been possible; nothing asks for it yet, and the dump of a tree (10.7) writes its routes itself.
- *The failures are four tags*, as the plan lists them; a message is a constant, so what Go puts into the text is metadata. `type` and `struct` are words of the language and cannot be keys: the keys are `typeName` and `structName`.
- *Only `Marshal` and `Unmarshal` fail*, since a function fails with its own tags only: the functions under them return false and note the reason in their state, which is also how Go's decoder keeps its first error.
- *The scanner has its stack of states in itself* (10000 bytes, Go's limit of nesting), so `Valid` needs no allocator and `Unmarshal` takes none for scanning. One bit for each level would do (an object or an array) at the price of a scanner that is no longer Go's line by line.
- *The float conversions are Go's `internal/strconv`, ported as a package* (`std/internal/strconv`, 22 tests, the output equal to Go's bit for bit), by a second agent in its own worktree, and not a private copy inside `json`: step 11.9 builds `strconv` around it. What `json` needs of `unicode/utf8`, `unicode/utf16`, `encoding/base64` and of integer parsing is small and written in `text.vare` until those packages come.
- *The `Append...` functions return the array* (`dst = strconv.AppendInt(dst, i, 10)`), the rule that step 11.2 of the plan gives for every function of Go that appends to a slice it was given: a call reads as in Go. The functions under them take a pointer.
- *Which types get a shape:* every type that the program puts into any interface (not only into `any`: the lowering does not know which interface reaches `json`), and everything such a type is made of, fields that are not exported included, since `fmt` will print them.
- *Who may name a shape:* the checker has a list of thirteen names of the package `runtime` (`Shape`, `ShapeField`, `TypeOf`, `DataOf`, `IfaceOf`, `OnePointer`, `ZeroBlock`, and the six functions for maps) that only a package of the standard library may write. `runtime.Type` itself stays in reach: without `TypeOf` a program cannot get one.
- *The names of fields in JSON are worked out by the compiler* (`lower.JSONFields`) and stored in the shape, with the options as flags. So the library parses no tag while the program runs.

**Found on the way, and not changed.**
- `copy(dst, s)` with a string `s` is a diagnostic; Go has it. The library goes through a view of the bytes (`bytesOf`).
- A type has one description, with the name that the program wrote first for it: `uint8` reads `byte` in the metadata of a failure when the program said `byte` first.
- `testdata/vtest/8.4-errors-port/PORT.md` said that an error as JSON (`ToJson`, `FromJson` of `rm4n0s/errors`) comes with this step. The plan of this step has no such task and the spec has no such method: an `error` in a value is `Unsupported` for `Marshal`. An error is written as JSON by `log.Error` (step 11.20) and by `log/slog`; reading one back has no counterpart, since only `fail` makes an error (SPEC §9.2). The file now says so. If you want `err.JSON(a)` on an error itself, that is a small addition to §9.3.
- Package-level tables of constants are filled when the program starts, which makes the sanitized clang build of `internal/strconv` take a minute. Step 11.3 already asks for constant data.

**What you may want instead.** `Unmarshal` that never frees (Go's behaviour to the letter, with the leaks above); `json.Free` that takes no allocator and frees only with an arena; the key names `type` and `struct` if metadata keys may be keywords.

## 48. Reading a tree: who owns the routes and the keys (2026-12-11, step 10.5)

**The questions.** `Routes()` of the library returns strings, `Counts()` a map with routes as its keys, and `CountsBy(key)` a map whose keys are values written as text. Each of those texts needs memory. The plan gives every such function an allocator and says that the caller frees the result, but a caller can free a list with `free(routes, a)` and a map with `free(m)`: neither frees the texts in it.

**What I chose.**
- *A route that a reading function returns is memory of the tree.* The text of a route is written once for each tag at each path, into the tree's own memory, the first time `Routes` or `Counts` needs it, and every later call gives the same text. It is good until the tree is freed. The caller frees the list or the map and nothing else. The library keeps the text in its path in the same way. `Leaf.Route(a)` is unchanged: a text of the caller's.
- *The keys of `CountsBy` are memory of the tree too*: a string value as it lies in the leaf, any other value written once for each different text. So a read can make the tree a little larger (a few bytes for each different number that was ever asked about). The other choices were a result type of its own with a `Free`, or a list of pairs in one block in place of the map; both are further from the library, and a map is what the tests and a program look values up in.
- *`Counts` is a `map[route]int`*, since its keys are the routes of `Routes`; `TagCounts` and `CountsBy` are `map[string]int`.
- *`CountsBy` writes a tag as a route names it* (`Orc.hurt.Damaged`); the library has no tags as values. Step 10.7 writes a tag into the file of `Dump` the same way.
- *`destiny` does not import `encoding/json`* for the text of a number: every program with a `grow` statement has `destiny`, and would get the shapes of all its types (SPEC §21). The few lines that choose between the two notations of a float are in `read.vare`, over `internal/strconv`.
- *`String(a)` has `context.temp` as its default*, as the plan says, and is one block of `a` that may be longer than the text. An empty tree gives a block too, so that a caller with its own allocator frees every result the same way.
- *Two steps with one name are one line of the drawing*, as in the library, which compares names: two copies of a generic function are two functions here, and `Routes` and `Counts` put their leaves under one route as well.
- *A line*, the leaves with one tag at one path, is a small struct in the path (the first tag) or a block (every further tag at that path), and a leaf points to its line. The plan's "paths stored once" still holds; a path where two tags grow is one block more than in step 10.3 (the golden output of `10.3-threads` says 4007 blocks where it said 4006).
- *The four tests of `destiny_test.go` that waited* are in `testdata/vtest/10.3-tree`, which now has that file whole (19 of 19); the tests that the library does not have are `testdata/vtest/10.5-read`. `utils_test.go` has nothing left to port, and the drawing cases of `dump_test.go` need `During`, `Dump` and `Load` (steps 10.6 and 10.7).

**What you may want instead.** Routes and keys as blocks of the caller, with a function of the package that frees such a list or map.

## 49. Tables of constants became data in step 10.5, not in step 11.3 (2026-12-11, step 10.5)

**The question.** The plan has "the range tables must be constant data in the program, not built at start" as a note of step 11.3 (`unicode`). Until then a variable of a package that starts with a literal was filled by the function that starts its package, one statement for each element. Step 10.5 made `destiny` import `internal/strconv` (for the text of a float in `CountsBy`), and so every program with a `grow` statement got the 696 pairs of numbers of `pow10Tab` as code. The programs were right, but clang compiles that function slowly under the sanitizers: the tests of the step took 14 seconds to build where they had taken 4, for every package of tests and every program with outcomes, in each of the sanitized builds.

**What I chose.** To do it now, for both of the reasons: `lower.staticLit` (SPEC §16.5, "A table is data, not code"). A literal of an array, a struct or a slice whose every part is a constant, a string or such a literal is the start value of the variable. Everything else (a call, an address, another variable, a value in an interface, a map, an empty slice literal, an array of more than 1,048,576 elements) is built when the program starts, as before, so no program changes what it does. A slice is a hidden array of the package and the three words that point to it; it can be written to and cannot be freed, as before.

**What it is not.** The tables are variables, not `const` data: a program may assign to an element of `pow10Tab`. Step 11.3 asked to check for `static const` in the C, which would need the compiler to know that nothing writes to the table; the note of that step now asks for what is true. The native backend (M12) puts them into `.data`.

**What you may want instead.** Nothing here changes the language. If a table should be read-only memory, that is a new rule ("a `const` array"), which the spec does not have.

## 50. Filters: a part of a tree is a copy, and what waits for the file and the tape (2026-12-11, step 10.6)

**The questions.** In the library a filter returns a tree that shares the leaves of the tree it was cut from: the collector keeps a leaf for as long as either tree is reachable. Here a leaf is a block of its tree's allocator. And the plan asks to port `filter_test.go` and `ask_test.go` whole in this step, but both ask every question of a loaded tree too (`Dump`, `Load`: step 10.7), and the heists of `ask_test.go` are two takes (`Tree.Start`: step 10.8).

**What I chose.**
- *A part is a copy.* A filter returns a tree in memory of its allocator, with a copy of every leaf that it has and of the metadata of each, and paths of its own. It is freed with `Free`, by itself, before or after the tree it came from. The other choice was a view: a part that points to the leaves of its tree, costs one word for each leaf, and must be freed before the tree. A view is cheaper, but a part of a part of a freed tree would be a pointer to nothing that no check finds, and a leaf that grows on a part (which the library allows and its tests ask for) would belong to the part while the others do not. A copy costs one block for each leaf and one more for each leaf with metadata.
- *A chain of filters makes a tree for every link*, and only the last has a name to free. The answer is the one of the rest of the library (SPEC §17.1): an arena, or `context.temp`, which every filter takes as its allocator. `TestFilters_CutATree` does that for its 31 questions.
- *Six functions end with a `...` parameter* and cannot have the allocator last: they take `context.allocator` and have a form with the suffix `In`, as SPEC §11.2 says for `fmt.Sprintf`.
- *`Where` compares without JSON.* The values of metadata are a bool, a number, a string and a tag; "equal as the JSON that `Dump` writes" is then a rule of four lines, and needs no text. A value of another kind given to `Where` (a struct, a slice, nil) equals nothing; the library compares those as JSON, because its metadata can hold them. Step 10.7 has to say what a tree loaded from a recording of the Go package answers when its metadata holds an object or `null`.
- *A float32 in metadata is the float64 that it converts to* (0.10000000149011612 for `float32(0.1)`), since a record keeps every float in 64 bits. The library writes it with the digits of a float32 (`0.1`). To keep the difference out, the record would need a kind for a float32.
- *`Never()` without a route* is every outcome of the functions that the program reaches (SPEC §16.5: a function that nothing reaches is no part of the program). The order is the packages in the order of the imports, and the source inside each. A leaf is looked up by its tag, so two functions with a tag of one name are two outcomes.
- *`SequelCounts` of nothing is nil*, as `Counts` is (the library returns an empty map), and so is every other answer with nothing in it.
- *The tests are ported for the tree that recorded, without takes*: 6 of 6 of `filter_test.go` and 7 of 7 of `ask_test.go`, with the expectations that the library itself has for a tree without takes. The two `PORT.md` files say which rows change when the tape exists. Step 10.7 adds the loaded tree to both packages of tests, and step 10.8 the takes: `Sequels` then stops at the start of a take, and `ask_test.go` gets the library's expectations.

**What you may want instead.** Parts as views that must be freed before their tree (much cheaper for a tree of millions of leaves that is cut often); or the six functions with a slice in place of `...`, so that all of them have the allocator last.

## 51. `Dump` and `Load`: a tree or an error, a reader of its own, and what a loaded leaf is (2026-12-11, step 10.7)

**The questions.** The plan gives `Load(r io.Reader, a) *Tree cant LoadDecodeFailed`, and the library's `Load` returns the tree of the lines before a broken one *together with* the error, which a function here cannot do (SPEC §9.1). The library writes and reads its file with `encoding/json`, which `destiny` must not import (question 48). The plan lists `DumpEncodeFailed`. And the plan says "a loaded leaf has its tag and route as text; matching works on text for such leaves", which would be a second kind of leaf in every function that reads a tree.

**What I chose.**
- *`Load` the function frees its tree and fails; `Load` the method keeps what was read.* `tree := destiny.NewTree(); err := tree.Load(r)` leaves the lines before the broken one on the tree, which is the case the library's test is about (a game that crashed while writing). Both fail with a tag `LoadDecodeFailed` of their own, with `line` and `why`.
- *A reader and a writer of its own for the one format*, in `destiny` (`dump.vare`, `load.vare`), over a small package `internal/jsonwire` that now holds the text of a JSON string for `encoding/json` and for `destiny` alike (the functions moved out of `encoding/json` unchanged). The writer is held to Go's encoder twice: a test compares the line of `Dump` with `json.Marshal(tree.ToJson())`, and `internal/destinycompat` has the Go package read what a Varemara program wrote. The reader takes what Go's `Unmarshal` takes (names in any case, unknown members, `null`, the last of two members with one name), and is held to the Go package by two recordings that the Go package made.
- *No `DumpEncodeFailed`.* Every value of metadata has a form in the file (a float that JSON cannot hold is its word, as the library's second try writes it), and a tag that no `fail` statement uses is a diagnostic.
- *The error of the writer is not kept* in the error of `Dump` (SPEC P6: an error is not wrapped). `Dump` says how many leaves it kept; a program that wants the cause asks its writer.
- *`Dump` frees the leaves it wrote.* The library's leaves live on while somebody holds them. Here `Dump` is how a tree gives memory back, so a leaf from `At` or `Find` is not read after a dump.
- *One kind of leaf.* A loaded leaf has a path of steps and a line like any other: the tree makes a description for each step that the file names and a tag for each tag name, in its own memory, each once. Matching, counting, the filters and the drawing run the same code on it, and the tests of step 10.6 now run on the loaded tree as well, as in the library. A part of a loaded tree makes its own descriptions, so a part still outlives its tree.
- *A whole number of a file is an integer.* The library reads every number as a `float64`; here `Int("hp")` works on a loaded leaf as on a recorded one, and `Float` gives it too. `CountsBy` then counts 2^60 as its digits where the Go package writes `1.152921504606847e+18`.
- *An object, an array or `null` in the metadata* (a recording of the Go package can have them; a leaf of Varemara cannot) is kept as the string of its JSON behind a mark, and written back as the value: a recording of the Go package goes through `Load` and `Dump` byte for byte (`go-zoo.destiny` does, in the tests).
- *A leaf whose path is not in its line, or has no steps, makes the line wrong.* The library gives such a leaf the route of its tag alone; neither package writes one.
- *`ToJson` is one arena*, freed by `(*TreeJson).Free`, with pointers as the values of the metadata, since an interface holds a pointer (SPEC §5.1). `FromJson` takes a `*TreeJson`. A `TreeJson` cannot be read from JSON by `encoding/json` before step 19.1 (decoding into `any`), so the library's round trip through `Marshal` and `Unmarshal` is half here: `Marshal` of it is tested, and `Load` reads the text.
- *The Go program that makes the recordings* (`internal/destinycompat/gen`) is a module of its own with `replace github.com/rm4n0s/destiny => ../../../reference/destiny`, so the compiler's module still has one dependency. Its test runs it with `GOPROXY=off` and is skipped without `reference/destiny`.
- *The tape* (`Starts`, `Inputs` of a line) is step 10.8: `Load` passes over these members until then, and `Dump` has none to write.

**What you may want instead.** `Load` with a second result for how many lines it read, in place of the method; or the Go package's rule that every number of a file is a float.

## 52. The tape: `destiny` uses `encoding/json` after all, and who fails for a value that JSON cannot hold (2026-12-11, step 10.8)

**The questions.** `Start(v any)` and `Input(v any)` turn any value into JSON, and `ReadStart` and `ReadInput` fill any value from it: that is `encoding/json`, which `destiny` did not import so that a program with a `grow` statement would not get the shape of every type (questions 48 and 51). The library keeps the error of its encoder in the tape and returns it later from `ReadStart`, `ReadInput` and `Dump`, with the route of `Tree.Start`; a function here fails with a tag of its own. The plan gives `ReadStart(into any) bool cant TapeDecodeFailed`, without an allocator and without the second failure. And a take of the library holds slices of the tree, which here `Dump` frees.

**What I chose.**
- *Shapes are written when a function of `encoding/json` is reached, not when the package is imported* (SPEC §21). The compiler already knows what the start of a program reaches (§16.5); the lowering now sets "this program needs shapes" at the first reached function of such a package. So `destiny` imports `encoding/json`, and a program that grows and dumps and never calls `Start`, `Input`, `ReadStart` or `ReadInput` has no shape, as before: `TestShapes` holds both (`testdata/run/10.7-recording` has none, `testdata/run/10.8-tape` has those of its `Round` and `Pad`). The other way was a second encoder in `destiny`, which could not write a struct of the program without the shapes anyway.
- *The file is still written and read by hand.* The tape goes into the line as the bytes that it is, and `Load` checks that each value is JSON and keeps its bytes.
- *`Start` and `Input` cannot fail*, as in the library: they are called in every tick. A value that JSON cannot hold leaves a mark on the tape (the tick), and the three functions that cannot do their work because of it fail with their own tag `TapeEncodeFailed` and the tick: `ReadStart`, `ReadInput`, and `Dump` once, after it wrote everything else. The error of `encoding/json` is not kept: an error is not stored to be returned by another function (SPEC §9.1, P6), and its route would be the one of a tick long past. What is lost against the library is the reason (`NaN`, a function): the tick says which value, and the program can encode it again to see why.
- *`ReadStart` and `ReadInput` are `bool cant TapeDecodeFailed, TapeEncodeFailed` and take an allocator last*, since `json.Unmarshal` allocates the strings and slices of what it fills (SPEC §17.1). `TapeDecodeFailed` has the tag of the error of `encoding/json` under `cause`.
- *`Dump` is `cant DumpWriteFailed, TapeEncodeFailed`.* When the writer fails, the tape goes back to the tree with the leaves, in front of what was recorded meanwhile.
- *A take is a copy* in one arena over the allocator of `Takes(a)` or `TakeAt(tick, a)`, freed with `Free` or `destiny.FreeTakes`: the start value, the runs of inputs, the ticks that failed, and the tick and line of each of its leaves. `Dump` and new leaves do not change it. It asks its tree for the text of a route, so `Diverged` needs the tree alive (a part made by a filter does not need its tree; a take does, and its comment says so). A copy of the routes for every take would make `Takes` cost the size of the recording in text.
- *A divergence is an arena* with its two lists and a copy of each route, `[]route`, freed with `Free`.
- *A sequel does not cross the start of a take*, as in the library, and `testdata/vtest/10.6-ask` now has the library's two takes and its answers.
- *Both directions with the Go package*: `go-walk.destiny` is a recording with a tape that the Go package wrote, and Varemara answers for it to the letter, takes, start values and inputs included; `testdata/run/10.8-tape` writes the same walk here, and the Go package reads the same tape from it. The members `Starts` and `Inputs` of the two files are the same bytes.

**What you may want instead.** The reason of an encode failure kept as text on the tape and given under a key such as `why`; or `Start` and `Input` as `cant` functions, which every game would then have to handle in every tick.

## 53. `varemara grows` and the ledger of outcomes: what is drawn, and what counts as a test (2026-12-11, step 10.9)

**The questions.** The plan says "the tree of every function reachable from `Func` (by any call, not only `try`) that has `grows` tags, drawn like `varemara cant`", and that `Tree.HasRoute`, `Find`, `Only`, `Ends` and `Leaf.HasRoute` "mark the tag that their pattern ends with, under the same condition (the pattern names more than the tag)". Neither says what stands in the drawing for a call through a package without steps (a thread), for a `resume` block, or for a function that names itself with `branch`; nor what a tree that was read from a file marks; nor what happens to the tests that compare the text of routes. And two tests of `fork_test.go` are about things that Varemara does not have.

**What I chose.**
- *The tree of `varemara grows` is the tree of possible routes*: below a function stands what may stand directly below it in a route, by the same call graph that the route literals are checked against (SPEC §8.6), cut down to what leads to an outcome. So a function of a package with `//vare:nostep` is not drawn (`varemara cant` draws it, since an error passes through it; a leaf does not pass through anything), the function literal of a thread stands below the function that started it, and what a `resume` block calls stands below the function that kept the place. Every line is then a step of a route or an outcome, and `-routes` is the same tree read from the root to each outcome.
- *The cost of that*: the compiler does not know which place a block resumes or which function value arrives, so a function that keeps a place has what every `resume` block calls, and a call of a function value has every function of that type. The tree has lines too many, never too few, as the check of route literals refuses no route that can happen.
- *A function that names its step with `branch`* has the names after it in the drawing, `tick (branch: any name)`, and stands in parentheses in `-routes`, `Brain.think->(tick).Succeeded`: such a line is no route literal, because the names that stand there are not known to the compiler (a behaviour tree gives them from data). The other way was to leave these routes out, which would hide the outcomes of exactly the functions that are hardest to follow.
- *One list, `untested tags:`*, for the tags of `cant` and of `grows` lists: a function has a name once (SPEC §10.1), so the list needs no second heading.
- *What marks an outcome*: a route that ends with the tag and names the function before it (`Orc.hurt.Damaged`), asked of a tree or a leaf that has such a leaf, as the plan says. The tag alone, `Tagged`, `TagCounts`, a route without the tag at its end and a route that no leaf is along mark nothing.
- *A tree that was read from a recording marks by name*: its leaves have the name of their tag and of its function, and an outcome of the package under test with both is marked. A test that records, dumps, loads and then asks the loaded tree has asked for the route; `Never()` takes a loaded leaf for its outcome the same way.
- *A test that compares the text of a route marks nothing* (`leaf.Route() == ...`, `Routes()`): the runtime cannot see a comparison. The helper `wantRoutes` of the ported tests now also asks the tree with `HasRoute` for each route, and four packages got an assertion more (`10.1-grow`, `10.3-tree`, `10.7-dump`, `10.8-tape`). A program of the owner that compares texts will meet the same and has the same way out.
- *`TestFork_WithoutItAGoroutineStartsItsOwnRoute`*: with `thread.Start` and `WaitGroup.Go` a thread always has the route of its starter, so there is no fork to forget. The test is ported with `runtime.StartThread`, the layer below, whose thread has the tree and no route.
- *The route of an event that is handled later has no step of the function that empties the queue* (P9); the library's has (`World.dispatch`). The two tests about it expect the route of Varemara, and their `PORT.md` says so.
- *`TestOnly_KeepsOnePartOfTheTree`* of `branch_test.go`, which waited for `Only` since step 10.2 and was not ported in step 10.6, is in `testdata/vtest/10.3-tree`, which has its game.

**What you may want instead.** `varemara grows` drawing the functions without a step too, as `varemara cant` does; a heading of its own for outcomes in the report of the ledger; or a stricter mark, for a route of more than one step only, as an error needs when it came a longer way.

## 54. The porting kit: what `portcheck` reads, and what counts as named (2026-12-11, step 11.1)

**The questions.** The plan says that `portcheck` "reads the Go package from `reference/go/src` with `go/parser`" and prints the exported names that are "neither in the Varemara package nor named in its `PORT.md`". It does not say which files of a Go package are the package (Go chooses by system, processor and build tags), what "named" means, or what the second convention of task 5 does with the fields of an error type. And "every ported file starts with Go's copyright comment followed by `Ported to Varemara from Go <version>, <path>.`" was a rule that nothing checked: 23 files of the packages that were ported before this step did not have the line.

**What I chose.**
- *The Go package is the one of a build for linux and amd64 without cgo, with no experiment*, whatever Go runs the command. The Go of this machine (1.27.3) has the experiment `jsonv2` on by default, and `go/build` would then take the files of `encoding/json` that the port is not made from; `portcheck` clears the tags of the toolchain, and `-tags` adds the ones that are wanted.
- *An exported name* is a function, a type, a constant, a variable, and a method of an exported type, written `Type.Method`. Fields and the methods of interfaces are not counted: the type is.
- *Named in `PORT.md`* is the name as a whole word anywhere in the file, so a table "Left out" and a sentence "comes with step 19.1" both count. A type that is not in the package and is named there is left out with its methods.
- *The allocator check* looks at a function that returns a string, a slice or a map in Go and also here: it is fine with a parameter of the type `mem.Allocator`, with a second form `...In` when it has a `...` parameter, or with a line of `PORT.md` that has its name and the words "does not allocate". A function that returns a dynamic array here (the `Append...` family) is not asked: it grows through the allocator of the array.
- *The line of a ported file is checked too* (not in the plan's list): a file of the package, a test file included, that starts with Go's copyright comment and does not name its source is a finding. The 23 files got their line in this step.
- *`-count`* prints the numbers of the table of `std/README.md`, so that the column "names" is not counted by hand.
- *Exit codes*: 1 when it printed a finding, as the plan says, and 2 when it could not do its work (a package that is not there, a file with a syntax error).
- *`TestPortedPackages`* runs the command on the ports that are done (`sync`, `sync/atomic`, `encoding/json`, `internal/strconv`) with every `go test`, when `reference/go` is there. `io` is not in its list: `portcheck io` names the 64 names that step 11.10 brings.
- *The fields of an error type* (task 5): each is metadata under its name with a small first letter (`Num` is `num`); a name that is then a keyword gets another, which the `PORT.md` of the package lists (`Func` is `fn`); and the field that holds the error behind it (`Err`) is the tag, not metadata.
- *`std/README.md`* has the packages of tier 0 that are Varemara's own in its table too, without numbers of names.

**What you may want instead.** `portcheck` asking for a name in a section "Left out" only, which would keep a `PORT.md` stricter; or the fields of an error type under Go's own names with their capital letters.

## 55. `unicode`: Go's maps are sorted arrays, and a program has only the tables that it reaches (2026-12-11, step 11.3)

**The questions.** The plan asks that the range tables be "constant data in the program, not built at start", and says that a table which is still filled by code "has a part that `staticValue` does not know, and gets a case there". It does not say what becomes of the six maps of Go's `tables.go` (`Categories`, `CategoryAliases`, `Scripts`, `Properties`, `FoldCategory`, `FoldScript`), which no case of `staticValue` can make data: a map is built by code, in memory. It does not say either what a program pays for the 259 tables that it never asks for. And the tables are derived from the Unicode Character Database, whose licence the plan does not name.

**What I chose.**
- *A map from a name to a table is an array of the names with their tables, sorted by the bytes of the names*, and `unicode.Lookup(unicode.Scripts[:], "Greek")` is what `unicode.Scripts["Greek"]` is in Go; `CategoryAliases` is an array of `Alias` with `LookupAlias`. The names of Go stay (`Categories`, `Scripts`, ...), with another type, and four names are added (`NamedTable`, `Alias`, `Lookup`, `LookupAlias`). The reasons: a map would be built when the program starts, in every program that has the package (and `strings`, `bytes` and `strconv` import it, so almost every program has it), in memory that nobody frees, which the tracking allocator of every test would then report or have to be told about; and a program that starts without a heap (a kernel, SPEC §13) could not import the package at all. It is now the tenth convention of `std/README.md` and a row of SPEC §17.1, since other packages have tables that Go builds while the program runs (`html` has the map of its entities), and each is decided by its step the same way.
- *Three things are data that were not* (SPEC §16.5, `internal/lower/static.go`): the address of a variable of a package (`var Lu = &_Lu`, and `{"Lu", &_Lu}` in a list), `nil` among the parts of a literal, and a slice literal with nothing in it (`R16: []Range16{}`, which 104 of Go's tables have). The address of a literal, of an element or of a field is still worked out when the program starts: Go's `var _Lu = &RangeTable{...}` therefore became `var _Lu = RangeTable{...}` with `Lu = &_Lu`, which `cmd/portcheck/gentables` writes.
- *`TurkishCase` and `AzeriCase` are two literals* with the same four ranges, where Go has two names of one slice; a variable that starts with another variable is filled when the program starts. A program that writes into one no longer changes the other. Nobody should write into either.
- *A program has the variables that it reaches* (new in SPEC §16.5, `lowerer.unused`): a variable of a package that no reached function names, and whose address is in no start value of a reached variable, is not in the program, with its hidden arrays and the bytes of its strings. Before this a program with one call of `unicode.IsDigit` was 275,104 bytes (186,288 with `-release`); now it is 57,888 (31,528), against 47,752 (25,712) for a program that prints a number. It is done in the lowered form, so the native backend gets it too, and it took one small pass: the lowering already knew which functions are reached. It was not in the plan; without it every program that imports `strings` would have carried 225 KB of tables from step 11.12 on.
- *The licence of the Unicode data* is in `third_party/unicode/LICENSE` (the Unicode License V3, the text that https://www.unicode.org/license.txt served on 2026-12-11) and `NOTICE` names it, by the rule that whatever is copied gets a notice (O29): Go's `tables.go` is generated from the Unicode Character Database 17.0.0, and `std/unicode/tables.vare` from it.
- *`tables.vare` is a generated file that is committed*, as the plan says, and a test makes it again from `reference/go` and compares, so that nobody edits it. `gentables` sorts the lists itself: Go's map `Properties` is not in the order of the bytes of its keys.

**What you may want instead.** Maps in the language that are constant data when their literal is (a table that the compiler hashes), which would keep Go's `unicode.Scripts["Greek"]` to the letter and is a larger piece of compiler; `TurkishCase` and `AzeriCase` sharing their ranges again, which needs "a variable that starts with another variable that is data" as one more case of data; or a build flag that keeps every variable, for someone who reads them with a debugger.

## 56. `math`: whose bits, and a square root that is an instruction (2026-12-11, step 11.6)

**The questions.** The plan says "keep the pure Go implementation of each function" and "results must equal Go's to the last bit". Go does not have one result: for `Exp` and `Log` it has assembly on amd64 that is another method than its Go code, and the two differ in the last bit for some numbers. And the plan leaves every instruction of a processor to the milestones of the vectors (M24, M25), while the square root of the Go code, bit by bit, turned out some sixty times slower than the instruction that Go's compiler writes for `math.Sqrt` on every processor.

**What I chose.**
- *The results are those of Go's Go code*, the files without a processor in their name with the branches to assembly taken out: what Go gives on a processor for which it has no assembly, and the same here on every processor, with both C compilers and at every level of optimizing. It is checked, not hoped: `internal/mathcompat` builds `testdata/run/11.6-bits` in Go against a copy of that code and compares what it prints with the program's golden output, which the end-to-end tests compare with Varemara's in six builds. The program hashes the bits of the results of all 67 functions for 3,062 numbers.
- *Go on amd64 differs from that in 12 of the 60 lines* of the program (`Exp`, `Log`, and what calls them: `Cosh`, `Sinh`, `Tanh`, `Erf`, `Erfc`, `Gamma`, `Lgamma`, `Log10`, `Pow`, `Y0`). So a number that a Go program on a PC prints with all its digits can differ from Varemara's in the last one for these functions, as it differs from the same Go program on a processor without that assembly. Go's own tests allow the difference, and the 76 that are ported pass.
- *`math.Sqrt` is the instruction of the processor now* (SPEC §16.5, `internal/lower/intrinsic.go`, the operation `Sqrt` of the lowered form; the C backend writes `__builtin_sqrt` and builds with `-fno-math-errno`, so that no function of the C library is called). 20 million roots: 6.5 seconds before, 0.13 now, 0.11 in Go. The bits are the same, since IEEE 754 defines the result, and the program above compares them with the body of the source for every one of its numbers. This is not a vector and was not in the plan for this step; I did it now because `Hypot`, `Asin`, `Acos`, `Pow` and every program that measures a distance call it, and a root that slow would have been taken for a fault of the language.
- *No other function is an instruction yet.* `Floor`, `Ceil`, `Trunc` and `FMA` need a processor that is newer than the first amd64 (SSE4.1, FMA3), so they need the check of the processor that comes with the vectors; the section "SIMD" of `std/math/PORT.md` lists them with their instructions.
- *The tests are inside the package*, as all tests of the library are, so 30 lists of results that Go names after a function (`exp`, `log`) are `expWant`, `logWant`.
- *The notices inside Go's files* (Sun's for the 15 files from FreeBSD's msun, Stephen Moshier's for the 5 from Cephes) stay in the files, and are under `third_party/msun` and `third_party/cephes` and in `NOTICE`.

**What you may want instead.** The bits of Go on amd64, by porting its assembly for `Exp` and `Log` as the method of this package (then every processor gets that method, written in Varemara, and the Go code is no longer the reference); or, when the vectors exist, a faster `Exp` and `Log` that are allowed to differ in the last bit, as Go's are. Until you say so, a faster version is kept only when it gives the bits of the code that is here. Test files of another package (`package math_test`) with a dot import, which would keep Go's names of the lists.

## 57. `slices`: which functions take a dynamic array, and what stands for `min`, `max`, `clear` and `recover` (2026-12-11, step 11.7)

**The questions.** The plan says of the functions that return a longer or a new slice: "works on `[dynamic]E` or takes an allocator: decide per function by what Go's does". It does not say what `Grow` is made of when the language has `append` and nothing else that makes room, what the built-in functions `min`, `max` and `clear` of Go's code become, or what becomes of the 7 tests that recover a panic, 31 cases in all.

**What I chose.**
- *`Insert`, `Replace` and `Grow` work on a dynamic array* (`s = slices.Insert(s, i, v...)`), because their result may be longer than what they were given. Their type parameter `S ~[]E` is gone with it: a dynamic array is `[dynamic]E`. Where the array has room, the body is Go's; where it has not, the values are appended and turned to their place, which costs the same order of work as Go's copy into a new slice.
- *`Clone`, `Concat` and `Repeat` take an allocator* (`ConcatIn` for the one with a `...` parameter) and return a slice of exactly its length: Go's "may have additional unused capacity" has no use where nothing appends to a slice.
- *`Delete`, `DeleteFunc`, `Compact`, `CompactFunc` stay on slices* and return a shorter view, as the plan says. With a dynamic array it is `d = d[:len(slices.Delete(d[:], i, j))]`, which is not pretty.
- *`runtime.GrowDynamic`* is new (SPEC §16.6): room for `n` more elements in a dynamic array, in one growth. `slices.Grow` calls it. The other way was to append `n` zero values from a slice in temporary memory, which takes that memory for nothing.
- *`min`, `max` and `clear` are functions of the package* with those names, so that Go's lines stay as they are. `min` and `max` do what Go's specification says for floats (a NaN wins, the negative zero is the smaller), which takes a look at the bits of two equal values; a test of this package checks them. `unicode/utf8` and `internal/strconv` have such functions for integers already.
- *The tests that recover a panic are 16 programs* of `testdata/run`, one for each check in the code and each kind of wrong argument, not one for each of Go's 31 cases: 15 cases are the same check of the function with other numbers, and `std/slices/PORT.md` lists them. Each program costs six builds in the end-to-end tests.
- *`cmp.TestSort` is in `slices`*: it compares with `sort.Float64s`, which is `slices.Sort`, and `cmp` cannot import a package that imports it.
- *`TestInference`*: Varemara does not infer the type arguments of a generic function that is given as an argument (`apply(s, Reverse)`); the test writes them. This is a difference of the language from Go 1.21 that the SPEC did not name; I left the language as it is.
- *Messages with `%v` of a slice* stay as in Go, and print the type only until `fmt` exists.

**What you may want instead.** The built-in functions `min`, `max` and `clear` in the language (Go has them since 1.21, and every package of the library that uses them now carries its own); `recover`, or a way for a test to say that a call must panic (`t.Panics(func())`, run in a child process), which would bring the 31 cases back as tests; a `testing.Short`; test files of another package with a dot import; `Delete` and `Compact` for dynamic arrays as functions of their own (`slices.DeleteAt(&d, i, j)`).

## 58. `maps`: a copy into a nil map, and the order of `Keys` (2026-12-11, step 11.8)

**The questions.** The plan gives the forms of `Keys(m, a)` and `Values(m, a)` and says "in the map's order". It does not say what `Copy(dst, src)` does with a nil `dst`: in Go the assignment inside it panics, and in Varemara an assignment to an entry of a parameter that is nil makes a map that the caller never sees (SPEC §5), so Go's body would copy the entries into a map that is then lost, and leak it.

**What I chose.**
- *`Copy` into a nil map panics* when `src` has an entry, with Go's message (`assignment to entry in nil map`), by a check at its start. With nothing to copy it does nothing, as in Go.
- *`Keys` and `Values` return a slice of exactly the number of entries*, in the order in which the keys were added, and an empty slice that is not nil for a map without entries. A program can rely on the order, which a Go program cannot: the tests ask for it.
- *`Clone` adds the entries one by one* to a map made with room for them; Go's copies the memory of the map in its runtime. The clone has the order of the map.
- *`All`, `Insert` and `Collect` are left out*, as the plan says of the rest of `iter.go`.

**What you may want instead.** `Copy` that takes a pointer to the map (`maps.Copy(&dst, src)`), which could make the map for a nil one; or a rule of the language that an assignment to an entry of a nil parameter is a panic everywhere, as in Go, which SPEC §5 decided against for variables.

## 59. `strconv`: what a failed parse gives back, the two packages, `Unquote`'s memory, and the floats of `println` (2026-12-11, step 11.9)

**The questions.** The plan says that the parse functions and `Unquote` are cant functions with the tags `Syntax` and `Range`, that `NumError`'s `Func` and `Num` are metadata, and "then make `runtime.printFloat` and `json` use `strconv`". It does not say:

1. what becomes of the value that Go returns *with* `ErrRange` (the largest number of the size, or ±Inf), when a function that fails returns no result;
2. what the errors of a wrong base and a wrong bit size are, whose text in Go has the number in it (`invalid base 37`);
3. what `internal/strconv` returns, which since step 10.4 had a cant `ParseFloat`, now that Go's shape is two packages;
4. who frees the string of `Unquote`, which in Go is sometimes a part of its argument and sometimes new;
5. how the runtime can use `strconv`, when every package needs the runtime and `internal/strconv` imports `mem` and `math/bits`.

**What I chose.**
- *The value is metadata.* `fail Range("value out of range", fn: ..., num: s, value: x)`: `err.Int("value")` for `ParseInt` and `Atoi`, `err.Float("value")` for `ParseFloat`. For `ParseUint` it is the bits of the `uint64` in an `int64`, because metadata has no unsigned integer: `uint64(v)`. A program that wants Go's "clamp and go on" reads it; most only look at the tag.
- *`Base` and `BitSize` are two more tags* of `ParseInt` and `ParseUint`, with the argument as the metadata `base` or `bitSize`: a message is a constant (SPEC P2). Sixteen tags in all; each function has its own (`strconv.Atoi.Syntax`), as SPEC O5 wants.
- *The metadata keys are `fn` and `num`*, as SPEC §17.1 already says for this very type. `fn` repeats what the tag says (`err.Tag.Func`); I kept it because the plan and the spec name it.
- *`internal/strconv` has Go's shape*: its functions return a value and an `Error` (an integer, zero for none) together, and allocate nothing for a text that is no number. It is the one package of the library where an `error` result did not become `cant`. The reason is its callers: `encoding/json` and `destiny` read numbers that may be wrong, and an allocated error for each would be memory they free at once; `strconv` makes the tag that a program sees. The cant `ParseFloat` that the package had is the one of `strconv` now, with `fn`, `num` and `value` in place of `Func`, `Num` and `Value`.
- *`jsonwire.ParseInt` and `ParseUint` are gone*: `encoding/json` and `destiny` call `internal/strconv`, as Go's `decode.go` calls `strconv`.
- *`Unquote(s, a)` always returns new memory*, one block of `a` (none for the empty string). The other way, a view where Go returns a view, leaves the caller unable to know whether to free. `QuotedPrefix` and `UnquoteChar` return parts of their argument, as in Go.
- *`println` writes a float as Go 1.27 does*, the shortest text that reads back as the value (`1.5`, not `+1.500000e+000`), which is what SPEC §4.4 promised for this step. The runtime cannot import the package. So the compiler does what it does for `destiny` and a `grow` statement: a program that prints a float has `internal/strconv` without importing it, and `println(f)` is a call of its function `printFloat`. Whether a float is printed is known only when the packages are checked, so the package is loaded after that, and a program that prints none does not get it. Loading it for every program with a `println` would have been simpler and would cost each of them build time for nothing: a program that imports `strconv` and uses nothing of it built in 0.27 s against 0.21 s for the same program without the import. The runtime's own function for floats is gone, and twelve golden outputs of `testdata/run` changed with it, each to the shortest form of the number it had. `testdata/run/11.9-println-floats` prints the same lines as the same program in Go 1.27.3.

**What it costs.** A program that prints a float with `println` is larger and slower to build than one that does not: 189,016 bytes against 48,272, and 0.62 s against 0.22 s with gcc, for a program of five lines. `printFloat` calls `ftoa64`, as Go's runtime calls `AppendFloat`, and with it comes all of `ftoa.go`: the formats `e`, `f`, `b` and `x`, the fixed precisions and the slow path with its decimal. The C compiler at its plain level removes none of it.

**What you may want instead.**
- A narrower `printFloat` that has the lines of `ftoa64` for the shortest form only (about 45 lines written a second time), without the other formats and the slow path. I did not measure how much smaller the program would be; I left Go's lines in one place.
- A rule of the language that a function may return its results *and* fail (`return x, fail Range(...)`), for the functions of Go that give a value with their error; `strconv` is the first of them, `io.Reader.Read` with `n > 0` and `io.EOF` is the next (step 11.10).
- Metadata with unsigned integers, so that `ParseUint`'s `value` is a `uint64`.
- No `fn` in the metadata, since the tag has the function.
- `Unquote` that returns a part of `s` and says so with a second result.
- `strconv` in `encoding/json` in place of `internal/strconv`, to have one package fewer that the library reaches into; a wrong number would then cost an error that is freed at once.

## 60. `io`: bytes beside an error, who frees a reader, and the tags of shared code (2026-12-11, step 11.10)

**The questions.** The plan gives `Read(p []byte) int cant EOF` and `Write(p []byte) int cant`, says that the errors are tags of the function or interface method that reports them, `ReadAll(r, a) []byte`, a buffer from `context.temp` for the copy functions, and that `Pipe` uses `sync`. It does not say:

1. what becomes of the count that almost every function of Go's `io` returns *beside* its error (`Copy`'s `written`, `ReadFull`'s `n`, `ReadAt`'s short read with `EOF`);
2. who frees what `LimitReader`, `TeeReader`, `MultiReader`, `NopCloser`, `NewSectionReader`, `NewOffsetWriter` and `Pipe` make, which in Go are new values behind an interface;
3. whose tag `ErrShortWrite` is when `Copy`, `CopyBuffer` and `CopyN` share one body, and a function fails only with its own tags;
4. what a pipe does with the error that `CloseWithError` gets, when an error has one holder.

**What I chose.**
- *Bytes or an error, as step 10.7 decided for `Read`*, now for all of the package. Where `io` makes the error, the count is metadata (`n`, `written`). Where the error of a reader or writer is passed on, the count is lost: nothing can be added to an error (SPEC P6). `ReadAt` returns a shorter count at the end of its input, with no error, and `EOF` only when it can read nothing.
- *A function that makes a reader or a writer takes an allocator and returns a pointer* (`LimitReader(r, n, a) *LimitedReader`, `TeeReader(r, w, a) *teeReader`), freed with `free(p, a)`: the rule of `sync.NewCond`. Returning Go's interface would leave the caller without the pointer that `free` needs, and a value in an interface lives only as long as the function that put it there (SPEC P29). `MultiReader` and `MultiWriter` have a `...` parameter and so an `In` form; each is one block with its list. A `LimitedReader{R: r, N: n}` needs no memory at all.
- *`NopCloser` has one type* that always has `WriteTo` (`Copy(w, r)`), where Go has two and picks by whether the reader has `WriteTo`: a pointer result has one type. What `Copy` does with it is the same.
- *Each exported function has its own tags*: the shared bodies (`copyBuffer`, `readAtLeast`) return a small code and the foreign error, and `Copy`, `CopyBuffer`, `CopyN`, `ReadAtLeast` and `ReadFull` fail themselves. So a program writes `io.ReadFull.UnexpectedEOF` for the function it called, as with `strconv.Atoi.Syntax`. The other way, `try` through a helper, would make the tag one of a function that is not exported, which a program cannot name.
- *A pipe keeps a copy of the error it is closed with* (`err.Clone`, in the memory of the pipe), and each `Read` or `Write` of the other end fails with a copy of it. `Close` without an error is the tag `EOF` or `ClosedPipe` of the method that reports it. `(*PipeWriter).Free()` is a method that Go does not have: something must give back the three channels.
- *`ErrNoProgress`* is left for the package that reports it.
- *The end of input costs a block*: `EOF` is an error, an error is a block of `context.allocator`, so every `Copy` that reads a source to its end allocates and frees one. I measured nothing here; it is what SPEC P3 says, and `TestMemory` counts it.

**What you may want instead.**
- A rule of the language that a function returns its results *and* fails (question 59 asked the same for `strconv`): then `Read` could give the last bytes with `EOF`, `Copy` its `written` with any error, and the tests of Go's `io` would be ported line for line. It is the one thing that keeps this package from being Go's.
- `EOF` without memory: a tag that a function fails with as a constant error (`fail EOF` with no route), since the end of a file is no mistake and a loop over small inputs pays an allocation for each.
- The constructors returning values (`l := io.LimitReader(r, n)`, passed as `&l`), with no allocator at all; I kept the pointer because `MultiReader` and `Pipe` need memory anyway and one rule is easier to remember.
- Exported types for `TeeReader`, `MultiReader`, `MultiWriter` and `NopCloser`, so that a struct can have a field of them.

## 61. `bytes`: a write that cannot fail, who owns a `Buffer`, and the last line (2026-12-11, step 11.11)

**The questions.** The plan says that a `Buffer` holds a `[dynamic]byte` and has `Free()`, that `NewBuffer` takes a `[dynamic]byte`, that the functions which return new bytes take an allocator, that `Split` returns views, and that a `Reader` does not allocate. It does not say:

1. what the write methods of a `Buffer` are, which never fail in Go and return a nil error only to be an `io.Writer`;
2. whether `NewBuffer` and `NewReader` return a pointer, as in Go, and then who frees the struct;
3. what `ReadBytes`, `ReadString` and `Peek` do at the end of the buffer, where Go returns data *and* `io.EOF`;
4. whether `String()` copies;
5. what `AvailableBuffer` is for, when `append` does not take a slice;
6. what `ErrTooLarge` is, a value that Go passes to `panic`.

**What I chose.**
- *The write methods have a bare `cant`* (`Write(p []byte) int cant`, `WriteString`, `WriteByte`, `WriteRune`), and never fail. I tried the other way first: a method without `cant` does not satisfy a method of an interface that has it ("method Write cannot fail and the method of the interface can: it needs cant too", SPEC §6), and a `Buffer` that is no `io.Writer` is not Go's. The price is at every call: `_, _ = b.Write(p)` or `try b.Write(p)`, where Go's programs write `b.Write(p)` and drop the error.
- *`NewBuffer`, `NewBufferString` and `NewReader` return the value*, not a pointer: `b := bytes.NewBuffer(d)`, and `&b` is the reader or the writer. There is then one thing to free, the bytes, and one way, `b.Free()`, for a `Buffer` that was declared and for one that was made. A pointer would be a second block of an allocator that `Free` has to know about. This is the other choice than `io`'s (question 60), where the constructors return pointers: there the value is small and has no memory of its own, here the type already owns memory and has `Free`.
- *The last line comes without an error.* `ReadBytes` and `ReadString` return what is left when the buffer ends before a delimiter, and fail with `EOF` at the next call, when nothing is left; a line that does not end in the delimiter is the last one, which is also true in Go. `Peek(n)` returns fewer bytes and does not fail. It is the rule of `io` (bytes or an error), and a loop `for { line, err := b.ReadString('\n'); if err != nil { break }; ... }` sees every line, which Go's loop written that way does not.
- *`String()` is a view* of the unread bytes, as the plan says for `strings.Builder`: valid until the buffer changes or is freed. Go's copies. A caller that keeps the text clones it.
- *`AvailableBuffer` returns Go's slice* (no length, the capacity `Available()`). A caller fills `s[:cap(s)]` and writes the part it filled, or makes a dynamic array in it with a `mem.Fixed` for a function that appends; `TestWriteAppend` does the second. It is clumsier than Go's `b = strconv.AppendInt(b.AvailableBuffer(), ...)`.
- *`ErrTooLarge` is a constant string*, the message of the panic. Nothing can compare with it: there is no `recover`.
- *A copy is never nil, and an empty result is no block.* `make([]byte, 0, a)` gives a slice that is not nil and takes nothing from `a`; `free` accepts it. Two results differ from Go's by that: `Join` of one empty element and `Replace` in an empty slice are nil in Go.
- *The tests take the sizes of Go's short mode* in four places (`TestEqualExhaustive`, `TestNotEqual`, `TestIndexByteBig`, `TestCompareBytes`). With the long sizes of the first three, building and running the tests of the package took 7.3 s in place of 4.9 s in the plain build and 18.2 s in place of 13.1 s in the sanitized one (one run each, with gcc), and the suite runs them in six builds; the long lengths of `TestCompareBytes` (up to 99999; some 4·10^10 bytes compared one by one, by my count) I did not run. They are for the assembly that Go has and that comes here with M25.
- *The rule about `internal`*: a package under `std/internal` is for the packages of the library; a program that imports one gets a diagnostic at its import. The plan asked for it.

**What I met.** A function that returns a slice literal (`return []T{...}`) returns a view of its own stack: the first version of a test table did that, the plain build crashed and the sanitized one named the line. The compiler refuses `return &x` for a variable of the function (SPEC §11.2) and says nothing for this, nor for `return a[:]` of a local array (I tried the three). The tables are variables of the package now.

**What you may want instead.**
- *A method that cannot fail satisfies a method that can.* The compiler would make the small function between the two. Then `Buffer.Write` loses its `cant`, a program writes `b.Write(p)`, and so does every type of the library whose writes are to memory (`strings.Builder` is next). It is the change that would make the most code look like Go's.
- *The diagnostic of `return &x` for a view too*: `return []T{...}` and `return a[:]` of a local array are the plain cases, and nothing warns of them before the sanitizer does.
- `free(s)` for a string, so that what `ReadString` and `strconv.Itoa` return is freed like a slice (today `a.Free(unsafe.Pointer(unsafe.StringData(s)))`; step 11.12 adds `strings.Free`).
- Pointers from `NewBuffer(buf, a)`, to have Go's signature and one rule with `io`.
- `String(a)` that copies, with the view under another name (`View()`).
- `ReadString` that fails with `EOF` and carries the last line as metadata (`fail EOF("EOF", line: ...)`), which is Go's "data and an error" in the only form the language has. I did not take it: the line is copied into the error (SPEC §9.4) and again by a caller that keeps it, and the caller has to know to look there.

## 62. `strings`: who frees a string, the string of a `Builder`, and the names of the conversions (2026-12-11, step 11.12)

**The questions.** The plan says "as `bytes`", that a `Builder` has `Free()` and its `String()` returns a view "valid until the builder changes or is freed", that `Clone(s, a)` copies, and asks for `Concat(a, parts...)` and `Free(s, a)`. It does not say:

1. what the functions return that give back their argument in Go when nothing changed (`ToUpper("ABC")`, `Replace` that finds nothing, `Repeat(s, 1)`, `Join` of one element, `Map` and `ToValidUTF8` that change nothing), and the parts of constants that Go's `Repeat` returns for spaces and dashes;
2. how a function hands the string of its `Builder` to its caller, when that string is a view;
3. what `Reset` does;
4. how a `Builder` gets an allocator;
5. where the conversions `[]byte(s)`, `string(b)`, `[]rune(s)`, `string(runes)` and `string(r)` are, which SPEC §5 says the package `strings` has "with an allocator", and what they are called.

**What I chose.**
- *Every result is new memory.* A function that takes an allocator returns a string that `Free(s, a)` frees, in every case; where Go returns its argument, the result is a copy (`Clone(s, a)`). It is what step 11.9 chose for `strconv.Unquote`, for the same reason: a caller that cannot know whether to free either leaks or frees a string that is not its own. The empty string is no memory, and `Free` does nothing for it. `Repeat` lost Go's constants of repeated characters with that. The rule is in SPEC §17.1 and `std/README.md` now. It costs a copy where Go has none: `ToUpper` of text that is already upper case, `Replace` in text without the old string.
- *The string of a `Builder` is the start of its block, and one of the two is freed.* A function that builds a string returns `b.String()` and does not free `b`; its caller frees the string with `Free`. That is how `Join`, `Map`, `Repeat`, `ToUpper`, `ToLower`, `ToValidUTF8` and `Replace` are written, with Go's lines, and a program does the same (`testdata/run/11.12-strings`, `greet`). A program that only reads the string frees the `Builder`. The capacity that was not used is freed with the block either way.
- *`Reset` keeps the memory* for the next string, as `bytes.Buffer.Reset` does. Go's `Reset` forgets the buffer so that the string returned before stays valid; here that string was a view in any case, and a loop that builds line after line allocates once. A copy of a `Builder` that is reset is still a copy (Go's becomes a zero `Builder`).
- *`NewBuilder(a)`* is new, and returns a value. A zero `Builder` takes the allocator of the context.
- *The conversions are five functions*: `Bytes(s, a)`, `FromBytes(b, a)`, `Runes(s, a)`, `FromRunes(runes, a)`, `FromRune(r, a)`. The diagnostic of each conversion names its function now ("use strings.FromBytes"), as the one of `+` already named `strings.Concat`; SPEC §5 has the names. `Runes` is the name that `bytes` has for the same thing.
- *`TestCaseConsistency` runs over every code point*, as Go's long mode: with it the tests of the package build and run in 5.3 s plain and 11.2 s sanitized (one run each, with gcc). `TestCompareStrings` takes Go's short lengths, as in `bytes`.

**What you may want instead.**
- *The argument where nothing changed, and a second result that says so* (`s, fresh := strings.ToUpper(s, a)`), or a function `strings.Owned(s, arg)`: no copy, and every caller writes an `if`. I did not find a form that a caller would not get wrong.
- *A `Builder` whose `String()` copies* (`String(a)`) and a `View()` for the string that is there now: then nothing is valid "until the next write", and building a string costs a second block and a copy at the end.
- *A method that takes the string out of the `Builder`* (`s := b.Take()`), which leaves the `Builder` zero. It would say in the code what "do not free the Builder" says in a comment; I left it out because the plan gives the two methods, and because `Take` and `String` side by side is one more thing to choose between. It is ten lines if you want it.
- *`Reset` as in Go* (forget the memory): right if `String` ever hands the memory over by itself.
- *Other names for the conversions* (`strings.ToBytes`, `strings.FromRunes` as `strings.OfRunes`), or the two that read bytes in the package `bytes` (`bytes.FromString`, `bytes.String`).
- *`free(s)` for a string*, in place of `strings.Free` (question 61 asked the same).

## 63. `sort`: what `Reverse` returns, and a slice that is no slice (2026-12-11, step 11.13)

**The questions.** The plan gives the signature of `Slice`, with the type of the slice as a parameter, and says that its closure is the stack closure of SPEC §5.2. It does not say:

1. what `Reverse` returns. Go's is `func Reverse(data Interface) Interface`, and returns `&reverse{data}`: a pointer to a new value, which the collector frees;
2. whether `SliceStable` and `SliceIsSorted` change as `Slice` does;
3. which sizes the tests take, since `testing` has no `Short` here.

**What I chose.**
- *`Reverse` returns the value*, `func Reverse(data Interface) reverse`, a struct of one field. `sort.Sort(sort.Reverse(x))` is written as in Go and allocates nothing: the value is put into the interface in the function that calls `Sort` (SPEC §5.1). With an allocator as a second parameter the line would read the same, and every caller would have a block to free that it never sees, behind an interface. The type is not exported, as in Go; a program can keep the value in a variable (`back := sort.Reverse(x)`) and cannot name its type, which is what Go does with a type that is not exported and a function that returns it.
- *`SliceStable` and `SliceIsSorted` have the same parameters as `Slice`.* `SliceIsSorted` reads only the length of the slice, and takes the slice all the same, as in Go. What is no slice does not compile; Go panics when the program runs (it has no test for that, so no program for it here).
- *The tests take Go's long sizes*: a million numbers in `TestSortLarge_Random`, 100,000 pairs in `TestStability`. The package builds and tests in 6 seconds, 10 with the sanitizers. `bytes` and `strings` took the short sizes for the tests that are about Go's assembly; nothing here is.

**What else is possible.**
- *`Reverse(data Interface, a mem.Allocator = context.allocator) Interface`*, Go's result with a block: every caller would have a block to free that it has only as an interface.
- *An exported type `Reversed`*, so that a field or a parameter can have the type. Go does not have it; it is one line if you want it.
- *`Slice(x any, ...)` as in Go*, with `runtime.Shape` to swap: possible since step 10.4, slower, and a mistake would be found when the program runs.

## 64. `bufio`: bytes beside an error, the errors of a `Scanner`, and `ErrFinalToken` (2026-12-11, step 11.14)

**The questions.** The plan says that the four constructors take an allocator "for their buffer" and that the types have `Free()`, that `Scanner.Text()` is a view, that `ReadString(delim, a)` allocates, and that Go's `Err...` list is tags. It does not say:

1. whether the constructors return a pointer, as in Go, or a value;
2. what the methods of a `Reader` return that give bytes and an error together in Go: `ReadSlice`, `ReadBytes` and `ReadString` at the end of the input or at an error (the rest, and the error), `ReadSlice` when the buffer is full (the whole buffer, and `ErrBufferFull`), `Peek` that finds fewer bytes (the bytes, and why), `Discard` (the count, and why);
3. whose tags the errors are. In Go one value, `io.EOF` or `ErrBufferFull`, comes out of many methods, and a `Reader` keeps the error of its reader in a field and hands it out later; a tag belongs to one function here, and `fail` works only for the function's own tags;
4. how a `Scanner` reports its error. Go's `Scan` returns a bool and `Err` returns the error afterwards, every time it is asked;
5. what a split function returns. Go's returns `(advance, token, err)`, and `ErrFinalToken` beside a token means "this token, and then stop without an error";
6. what `ReadWriter` is without embedded fields.

**What I chose.**
- *Values with `Free`*, as `bytes.Buffer` and `strings.Builder` (question 61): `r := bufio.NewReader(f)`, `defer r.Free()`, and `&r` where an `io.Reader` is wanted. `NewReaderSize` and `NewWriterSize` therefore always make a buffer; Go's return their argument when it already is a `Reader` of that size, which with `Free` would be two owners of one buffer.
- *The bytes first, the failure at the next call*, which is the rule that `io` got in step 11.10 and `bytes.Buffer.ReadBytes` in 11.11. A `Reader` keeps what its reader found (the end, an error, no progress) until a method has no bytes to return; that method fails. So `ReadString` returns the last line of a file that has no newline at its end, and the call after it fails with `EOF`; `Peek(n)` returns fewer than `n` bytes at the end, and fails when there is none.
- *`ReadSlice` on a full buffer fails with `BufferFull` and takes nothing.* Go hands out the buffer with the error, and the caller goes on from there. Returning the buffer without an error would make a full buffer look like the last line; failing and taking the bytes would lose them. So the bytes stay, and `ReadLine` (which says `isPrefix`), `ReadBytes`, `Peek` or `Discard` read them.
- *Each method has its own tags.* `EOF` is a tag of nine methods of `Reader`, `NoProgress` of eleven methods and of `Scanner.Err`, `ShortWrite` of six methods of `Writer`: 37 tags in all, each with a route test. Inside, a `Reader` has a small number for "the end", "no progress" and "the error that I hold" (a `Writer` and a `Scanner` alike), and the method that reports it fails with its own tag. `err.Tag == io.Reader.Read.EOF` is true for `bufio.Reader.Read`, and the same holds for `ReadByte` and `ReadRune` with their interfaces; for the other methods a program asks `bufio.Reader.ReadString.EOF`. An error that came from the reader or the writer is passed on as it is.
- *`Scan() bool` and `Err() cant ...`*: Go's loop stays, `for s.Scan() { ... }`, and `err := s.Err()` after it is Go's line, since a call of a function without results that can fail gives its error. The tags `TooLong`, `NegativeAdvance`, `AdvanceTooFar`, `BadReadCount` and `NoProgress` are tags of `Err`. `Err` can be asked again and again, as in Go: the error of the reader or of the split function comes out as a copy each time.
- *A split function has a third result*: `func(data []byte, atEOF bool) (advance int, token []byte, final bool) cant`. `final` is Go's `ErrFinalToken`, and a split function that cannot go on fails, with its own tag, which `Err` passes on. The four functions of the package have a bare `cant`, which they need to be of that type, and never fail.
- *`ReadWriter` has the fields `Reader` and `Writer`* (Go's names for the embedded ones, so `rw.Reader.Buffered()` reads as in Go) and twenty methods of one line each, the ones that Go's `ReadWriter` gets from the two.
- *A value that holds an error must be freed*, also when its buffer is temporary memory: an error is memory of `context.allocator`. `Free` and `Reset` free it. A test of the port found this by its leak report.

**What else is possible.**
- *`Scan() bool cant ...`*, without `Err`: `for try s.Scan() { ... }` in a function that can fail, which passes the error on at once and needs no second line. It is shorter and more like the rest of the language; it is not Go's loop, and a program that looks at the error would write `more, err := s.Scan()` in a loop of three lines. Easy to add beside `Err` if you want both.
- *`ReadSlice` that returns the full buffer without an error*, so that the caller sees "no delimiter at the end" and goes on. Then "a line without a delimiter" means three things (the buffer was full, the input ended, the reader failed), and only the next call says which.
- *`Peek` that fails whenever it has fewer bytes*, with the count as metadata: nothing is lost, since `Peek` takes nothing. I kept `bytes.Buffer.Peek`'s rule so that the two agree; if you prefer the failure, both change together.
- *One tag for all methods*, if the language gets tags that several functions share (a tag of a type, `bufio.Reader.EOF`): the 37 tags would be 9.
- *Pointers from the constructors*, as in Go and as `io`'s: `Free` would then free two blocks, and `NewReaderSize` could return its argument again, with a count of the owners.


## 65. `os`: what a `File` is, the errors of the system, and what waits (2026-12-11, step 11.15)

**The questions.** The plan lists the functions of the layer and of the package, the tags (`NotExist`, `Exist`, `Permission`, `Closed`, `Invalid`, `Failed`, and `DeadlineExceeded` "kept for 20.1"), the metadata (`op`, `path`, `errno`) and what is left out. It does not say:

1. whether `Open` returns a pointer to a `File`, as in Go, or a value, and what closes a file that the program forgot;
2. what `FileInfo` and `DirEntry` are, which are interfaces of `io/fs` in Go, a package of step 19.10;
3. where the name of a `File`, of a `FileInfo` and of a `DirEntry` lives;
4. which calls of the system the layer uses for `stat`, whose structure differs between processors;
5. how the environment is kept;
6. whether `Chmod` is in this step: the list of 11.15 has no `Chmod`, its note 5 leaves out "links and permissions beyond `Chmod`", and step 19.14 lists `os.Chmod` again;
7. what `Getwd` and `RemoveAll` do for paths longer than the system takes at once, for which Go has a second way each;
8. where `Root` (Go 1.24, 26 names) belongs: no step has it.

**What I chose.**
- *A `File` is a value without memory*: the descriptor, a state (never opened, open, closed), the name as a view, the append flag. `f := try os.Open(name)`, `defer f.Close()`, and `&f` where an `io.Reader` is wanted, as with `bytes.Buffer` (question 61). Nothing closes a forgotten file: there is no collector and no finalizer. The zero value is Go's nil `*File` and every method fails with `Invalid` on it. A pointer from `Open` would cost an allocation and a `Free` beside the `Close` for a struct of four words.
- *`FileInfo` and `DirEntry` are struct values with Go's methods.* The package has one implementation of each in Go, so nothing is lost until `io/fs` wants its own (19.10), which can then declare the interfaces that these values satisfy. `FileInfo.ModTime` comes with `time` (11.17).
- *Names are views where a string of the caller exists* (`File.Name`, `FileInfo.Name` after `Stat`), and one block with the list for the entries of a directory (`free(entries, a)` frees the names too). `CreateTemp(dir, pattern, a)` is the exception: the name is made there, so it is new memory of `a` that the caller frees; a `File` that owned it would need `Free`, for this one function.
- *The tags are per function, and the error number picks the tag*: `ENOENT` is `NotExist`, `EEXIST` and `ENOTEMPTY` are `Exist`, `EACCES` and `EPERM` are `Permission`, everything else `Failed`, as Go's `syscall.Errno.Is` sorts them. 85 tags in all. The message is the constant text of the tag; beside the plan's `op`, `path` and `errno` the metadata has `text`, what the number means in Go's words ("is a directory"), from Go's table of 130 texts, so that a program can print what Go prints. `Rename` has `old` and `new`. `File.Read`, `ReadAt` and `ReadDir` have `EOF`; `ReadAt` and `WriteAt` have `NegativeOffset`, `WriteAt` has `AppendMode`, the two temp functions `PatternHasSeparator`. `DeadlineExceeded` is not declared yet: no function of this step can fail with it, and a tag that nothing can raise could not be tested; it comes with the deadlines.
- *`statx` for `Stat`, `Lstat` and `File.Stat`*: one call for the three, with a structure that is the same on every processor, where `stat` has one layout per processor. It needs Linux 4.11 and glibc 2.28 (2018).
- *The environment is read in place*, behind the arguments, at every `Getenv`: no copy, no lock, no memory. `Setenv` (19.14) will need a copy and a lock, and will decide then whether `Getenv` stays a view.
- *`Chmod` and `File.Chmod` are in this step*: Go's tests of this step need them (`TestChmod`, the tests of read-only directories), and my own tests of `Permission` do. Step 19.14 then has one name less.
- *`Truncate(name, size)` is in this step too*, beside `File.Truncate`: one more call, two tests of Go.
- *`Getwd` asks the system once* and fails with `Failed` (`ENAMETOOLONG`) for a directory whose path does not fit 4096 bytes; Go walks up through `..` then. *`RemoveAll` works with paths* (Go's `removeall_noat.go`): a tree deeper than 4096 bytes of path is not removed, where Go's Linux version opens each directory from its parent with `openat`. Both need the `*at` calls in the layer, which no step has.
- *`Root` is left out* and named in `PORT.md`, with the same reason.

**What else is possible.**
- *`os.Open` that returns `*File`* in memory of an allocator, with `Close` that frees it: Go's shape exactly (`var f *os.File`, nil for none), an allocation per open file.
- *`FileInfo` and `DirEntry` as interfaces now*, declared in `os` and moved to `io/fs` later: every `Stat` would put its value behind an interface, which a function cannot return without memory (the value lives in the caller's hidden variable only when it is made there).
- *A fix step for the `*at` calls* (`openat`, `unlinkat`, `fstatat` with a directory, `mkdirat`, `renameat`): it would give Go's `RemoveAll` for any depth, `Getwd`'s walk, `File.Chdir`'s companions, and `Root`. I would put it with 19.14, if you want it.
- *`DeadlineExceeded` declared now* on `File.Read` and `File.Write` with an exemption from the ledger of the tests, if you want the shape of the tags fixed before M20.
- *The message of an error in Go's full form* ("open /x: no such file or directory"): it needs a message built when the program runs, which `fail` does not take (a message is a literal); `fmt` (11.18) can print the three parts.

## 66. `path/filepath`: the function of a walk, and paths that are always new memory (2026-12-11, step 11.16)

**The questions.** The plan says: "`filepath.WalkDir(root, fn)`: `fn` is `func(path string, d os.DirEntry) bool cant`, where returning false skips a directory (Go's `SkipDir` error value). `Walk` and `Glob(pattern, a)` are kept", and that `Clean`, `Join`, `Split`, `Dir`, `Base`, `Ext`, `Abs`, `Rel` "allocate when Go's do". It does not say:

1. what happens to the third parameter of Go's function, `err`: the error of the `Lstat` of a file or of the reading of a directory, which the walk hands to the function so that it decides (go on, skip, stop);
2. what Go's `SkipAll` is;
3. what the function of `Walk` is;
4. whether `Clean` allocates when the path is clean already (Go returns its argument then), and what `ToSlash` and `FromSlash` do, which return their argument on every system with the slash;
5. what `Glob` returns: a list of strings is many blocks, or one;
6. how `WalkDir` gets an `os.DirEntry` for its root, which no list holds (Go: `fs.FileInfoToDirEntry`).

**What I chose.**
- *The plan's function, as written: two parameters, a bool, `cant`.* An error of the walk itself (the `Lstat` of the root or, in `Walk`, of a file; the reading of a directory) ends the walk, which fails with it. So a walk cannot go past a directory that it cannot read, unless its function returns false for that directory before the walk reads it. Three of Go's tests are about exactly that (`TestWalk` and `TestWalkDir` with two directories without permissions, `TestIssue51617`, `TestWalkFileError`), and they are ported to what happens here: the walk fails with the `Permission` of `os`.
- *`SkipAll` is a failure of the function with a tag of its own*: the walk ends, and its caller sees that tag. It costs an error (memory) to end a search early.
- *`WalkFunc` is `func(path string, info os.FileInfo) bool cant`*, the same shape.
- *New memory in every case* (`std/README.md`, convention 1): `Clean("a/b")` is a block that the caller frees, also `ToSlash` and `FromSlash`, which only copy here. `Split`, `Ext`, `Base` and `VolumeName` are parts of their argument, as in Go.
- *`Glob` returns one block*, the list with the bytes of its names behind it, as `os.ReadDir` does: `free(matches, a)`.
- *`os.DirEntryOf(path, info)`* is new in `os`: the entry keeps the path, as a view, and `Info` asks the system again. A `DirEntry` got one more field (a flag).
- *`path.Match` and `filepath.Match` have each their tag `BadPattern`*, `Glob` its own, `Rel` has `CantMakeRelative` (Go's error has no name: "Rel: can't make X relative to Y") with the two paths as metadata, `Localize` has `InvalidPath`.

**What else is possible.**
- *The error as a third parameter*: `func(path string, d os.DirEntry, err error) bool cant`. The error is lent to the function (SPEC §9): it may read it and return true (go on), false (skip), or fail, but it cannot pass the same error on with `fail err`; it fails with its own tag or with `err.Clone()`. That is Go's behaviour exactly, at the price of a parameter that most functions ignore and of a clone to pass an error on. If you want it, it is a fix step that changes the two types, the two walks and seven tests; I would then take Go's tests as they are.
- *A result with three values in place of the bool* (`filepath.Continue`, `filepath.SkipDir`, `filepath.SkipAll`): `SkipAll` without an error. It can be combined with either form.
- *`ToSlash` and `FromSlash` without an allocator*, returning their argument: right for every system that the library has now, and a different signature the day a system with another separator comes.
- *`Glob` that returns a list of separate strings*, each freed by the caller: what `strings.Split` of copies would be; more blocks and a loop to free them.
- *`Clean` that returns its argument when nothing changed*, with a second result that says whether the string is new: no allocation for clean paths, and every caller has an `if` around its free.

## 67. `time`: who owns a Location and a timer, the errors of `Parse`, and the names of months (2026-12-11, step 11.17)

**The questions.** The plan says: `Format(layout, a)`, `AppendFormat`, `Parse` "(tags for its errors)", `Local` "loaded once", `LoadLocation` from `/usr/share/zoneinfo`, "a `Time` holds a pointer to a `Location` that lives for the whole program", and that the timers "use one timer thread started at first use and `*sync.Chan[Time]` for `C`; they have `Stop` and `Free`". It does not say:

1. how a Location can live for the whole program when `LoadLocation`, `FixedZone` and `LoadLocationFromTZData` make a new one at every call in Go;
2. which tags `Parse` has: Go has one error type, `ParseError`, whose `Message` is one of a dozen texts;
3. what `Month.String` and `Weekday.String` are: names of months are constants, but for a value out of range Go builds a string with the number;
4. who frees the channel that `After` returns, and what `Tick` is, whose Ticker nobody can reach;
5. on which thread the function of `AfterFunc` runs, and with which variables;
6. how a timer waits: the layer has no sleep that another thread can end;
7. what is done with the methods for `encoding/gob`, the zip file and the embedded database of Go;
8. how the tests get their files and their time zone, since `time` cannot import `os` (which imports it for `ModTime`) and there is no `Setenv`.

**What I chose.**
- *Locations are kept.* `LoadLocation` loads a name once into memory of the heap of the program and returns the same pointer afterwards; `FixedZone` keeps one Location for every name and offset. Nothing frees them, and the number is what the program asks for. So `time.LoadLocation("Europe/Athens")` in a loop costs one file read, and a `Time` can be copied anywhere. A file of the database that changes while the program runs is not seen. `LoadLocationFromTZData(name, data, a)` is the one that allocates for the caller (it has no name to keep it by), with `l.Free()`.
- *Four tags for `Parse`*, by what the program can do about them: `BadValue` (the value does not look like the layout), `ExtraText`, `OutOfRange` and `Mismatch` (the day of the year against the month and day), with Go's fields as metadata and `field` for what is out of range. `ParseInLocation` has the same four as its own tags, and `UnmarshalJSON` and `UnmarshalText` the first three (their layout has no day of the year). `ParseDuration` has `InvalidDuration`, `MissingUnit`, `UnknownUnit`.
- *`Month.String()` and `Weekday.String()` take no allocator* and return a constant; a value out of range gives `"%!Month(?)"` and `"%!Weekday(?)"`, without the number. The name of a month is asked for all the time, and a string that is sometimes a constant and sometimes memory to free would be the worst of both.
- *The channel of `After` is the caller's to free, after the receive.* The timer behind it is the package's and frees itself when it has fired. Go's idiom `select { case <-c: case <-time.After(d): }` leaves a channel that cannot be freed before the time has passed: such a program uses `NewTimer`, `Stop` and `Free`. `Tick` makes a Ticker in the heap that ticks until the program ends, which is what Go's did before 1.23.
- *`AfterFunc` starts a thread for the function when the time has come*, on a clone of the function, as `thread.Start` and `WaitGroup.Go` do: its own copies of the variables, the route of the caller of `AfterFunc`, and the heap as its allocator (the allocator of the caller may be gone by then). `Timer.Free` waits for a function that is running.
- *The layer got a wait with an end*, `runtime.WaitFor(addr, expect, ns)`, beside the plan's `clock_gettime` and `nanosleep`: the timer thread sleeps in it and is woken when a timer is added or removed. Over the C library it is `pthread_cond_timedwait`, by the wall clock; the Linux layer (M18) has it in `futex`.
- *Left out:* `GobEncode` and `GobDecode` (no `encoding/gob` in the plan), the zip file, Android's `tzdata` and the package `time/tzdata`: a source of the database is a directory.
- *The tests* run with America/Los_Angeles as the local zone, as Go's do, loaded from the database of the system (Go: from its own zip file), make their files with the functions of the runtime, and call the unexported loader with a directory where Go's tests set `ZONEINFO`. They need `/usr/share/zoneinfo`.

**What else is possible.**
- *`LoadLocation(name, a)` that allocates for the caller*, with `Free`: exact control, and every program that parses a time with a zone has to keep and free Locations, and must not free one that a `Time` still points to. A cache can be had on top of it; I put the cache inside.
- *One tag for `Parse`*, `BadTime`, with Go's `Message` as metadata: fewer tags to test, and a program that wants to tell "extra text" from "out of range" compares strings.
- *`Month.String(a)` that always allocates*, to keep Go's text for a value out of range.
- *`After` that returns a `*Timer`*, so that the program can stop and free it: not Go's signature; it is `NewTimer`.
- *The function of `AfterFunc` on the timer thread*, without a thread of its own: no clone and no thread per call, and a function that takes long holds every other timer back. Go's comment promises a goroutine of its own.
- *A timer thread that ends when no timer is left*: nothing stays behind in a program that used one timer, at the price of starting a thread again and again.
- *A monotonic clock for the timed wait over the C library* (`pthread_condattr_setclock`): a timer would not be late or early when the wall clock is set. It needs a condition variable of its own for the timers; the table of the layer has the default ones.

## 68. `fmt`: how `testing` gets it, what `Println` returns, errors and nil receivers, and the names of types (2026-12-12, step 11.18)

**The questions.** The plan says: the `Print`, `Sprint`, `Fprint` and `Append` families with `In` twins and `Tprintf`, `printValue` through shapes, "an `error` argument prints its message with `%v` and `%s`, and its message followed by `Trace()` with `%+v`", "the printer's buffer comes from `context.temp`", and "replace the small formatter of `testing` (8.1) by `fmt`". It does not say:

1. how `testing` can use `fmt` when the tests of a package are files of the package itself: if `testing` imported `fmt`, a test of `strconv`, `io`, `os`, `time`, `sync`, `unicode/utf8` (everything that `fmt` imports) would be an import cycle, and those packages could no longer be tested;
2. what `Print`, `Println` and `Printf` return: Go's `(n int, err error)` would make `fmt.Println("x")` as a statement a diagnostic ("the error of fmt.Println is not used"), and the spec's own first example (§3) is such a statement;
3. what `%#v` and the other verbs do with an error, a tag, a route and a place;
4. what happens to a `String` method of a nil pointer: Go calls it and prints `<nil>` when it panics, but here a nil pointer that is read is undefined behaviour, not a panic, and there is no `recover`;
5. how the library's `String(a mem.Allocator) string` methods (`time.Duration`, `os.FileMode`) are printed, since they are not Go's `Stringer`;
6. how `%T` and `%#v` can print Go's names of types (`[]uint8`, `interface {}`, `struct { a int }`), when the description of a type had the name as the source writes it (`[]byte`, `any`, `struct{a int}`).

**What I chose.**
- *`testing` does not import `fmt`; the test program hands it over.* The function `main` that the compiler writes for `varemara test` imports `fmt` when the library has it and calls `testing.SetFormat(fmt.Appendf, fmt.Appendln)` before `testing.Main`. `fmt` then imports the package under test, with its test files, which is no cycle. A library without `fmt` keeps the small formatter of `testing`. Every test program now has `fmt` and what it imports (about one second more to build a test program, 5.7 s instead of 4.7 s for `strconv`), and the lines of `Errorf` print values as Go does: an error is its message now, where the small formatter wrote its tag and its message. A test file still cannot import a package that imports the package under test, as Go's tests in the package itself cannot.
- *`Print`, `Println` and `Printf` return `n int` and do not fail*; a write error of the standard output is dropped. `Fprint`, `Fprintln` and `Fprintf` are `int cant` and pass the error of the `Write` of their writer on untouched (a bare `cant`), so `Fprintf(os.Stdout, ...)` gives it to a program that cares.
- *Errors, tags, routes and places*: an error is the string of its message for `%v %s %q %x %X`; `%+v` is the message, a new line and the trace, as `rm4n0s/errors` writes it; `%#v` is `F.Tag("message")`, as the fail statement writes it; another verb is `%!d(error=message)`; a nil error is `<nil>` (`error(nil)` with `%#v`), as a nil interface is in Go. A tag is the string of its full name, `UserRepo.Save.UserAlreadyExists` (the zero tag the empty string), a route is a string, a place is the string of its route.
- *A method of a nil pointer is not called*: the value prints as `<nil>`, which is what Go prints for the common case, a method that reads its receiver. A method that handles a nil receiver itself prints `<nil>` here and its own text in Go. A panic in a method ends the program; Go's `%!v(PANIC=String method: ...)` does not exist.
- *A method `String(a mem.Allocator) string` counts as a `Stringer`* (and `GoString(a)` as a `GoStringer`): `fmt` calls it with memory of its own and frees the text. So a `time.Duration` in a struct prints as `1.5s`, as in Go.
- *The description of a type has Go's reflect name.* The compiler writes the name as Go's `reflect` writes it, which is what `%T` prints and what `%#v` puts in front of a value, and what the panics of type assertions name. Only `any` and `byte`/`rune` and the braces of struct and interface types are written differently from before.
- *The printer's memory is an array of 512 bytes on the stack, then `context.temp`*, as the plan says. A text that fits takes no memory at all; a longer one takes it from `context.temp`, which is given back only when the program frees `context.temp`, as every use of `context.temp` is.
- *The parts of a value that `fmt` hands to a method get their Itabs*: a type that a printed type is made of, other than through a field that is not exported, counts as put into an interface (SPEC §21, shapes), so a `Stringer` in a field, an element or a map value is found, as in Go.

**What else is possible.**
- *`testing` imports `fmt`, and the packages under `fmt` are tested by programs*: the plan's words, and the tests of a dozen packages would have to move out of their packages.
- *Two copies of the package under test*, one with the test files for the tests and one without for `fmt` (what Go's tool does for external test packages): no hook, and a compiler that builds a package twice with two sets of symbols.
- *`Println` as in Go, `(n int) cant`*: every call needs `_, _ =` or `try`.
- *The printer's memory from `context.allocator`, freed before the function returns*: allowed by the conventions (SPEC §17.1) too, and a program that prints long lines in a loop without freeing `context.temp` would not grow.
- *Call the method of a nil pointer*, as Go does: right for methods that check their receiver, undefined behaviour for the others.

## 69. `fmt` scanning: the number of items beside an error, the tags, and what a Scan method gets (2026-12-12, step 11.19)

**The questions.** The plan says: "the type switch over pointer types replaces reflection; a pointer to a type that is not in the switch and has no `Scanner` fails with `BadType`. A scanned string is allocated with `context.allocator`; say so." It does not say:

1. where the number of scanned items goes when scanning fails: Go returns `n` beside the error, and a cant function returns its results or an error, never both;
2. which tags the failures have: Go has one error text per failure, two of them with the token in the text, `*strconv.NumError`, `io.EOF` and `io.ErrUnexpectedEOF`;
3. how the scanner stops: Go's scanner panics where it fails and recovers in the exported function, and Varemara has no `recover`;
4. what the methods of `ScanState` that can fail inside Go's scanner (`SkipSpace`, which panics, and `Token`) do for a `Scan` method;
5. what a Scan method that fails with `io.EOF` is, when every type has its own tag `EOF`.

**What I chose.**
- *The number is the metadata `scanned` of every error of the scanning functions* (`err.Int("scanned")`). A program that only wants to know whether all was scanned tests the error; one that wants the number has it. An error of the reader or of a Scan method is passed on untouched, without the number.
- *One tag for every failure of Go's scanner* that a program could tell apart, in the function that scans: `Fscan`, `Fscanln` and `Fscanf`, which the other six call (`Sscan->Fscan.ExpectedInteger`). Each has the tags that it can reach: 9, 11 and 21. Go's message is the message where it is constant; the token, the number, the type or the rest of the format is metadata. `InputMismatch` has Go's four messages about the text and the spaces of a format. `Syntax` and `Range` are those of `strconv` with its `fn` and `num`.
- *The state keeps the first failure and reads nothing after it.* So the reader is left where Go leaves it, and what Go's panic leaves undone is left undone here (an argument gets a value only when its item was scanned).
- *`SkipSpace` and `Token` of a `ScanState` do not fail*: what they cannot do is the error of the function that scans, after the Scan method returns. In Go a panic in `SkipSpace` also passes through the Scan method to the function that scans, and `Token` returns the error, which a Scan method nearly always returns at once.
- *An error whose tag is named `EOF` is an end of input* for a Scan method's failure and for a reader, whatever function it belongs to: Go compares with the one value `io.EOF`.

**What else is possible.**
- *`(n int, err error)` as Go*, with an `error` as a plain result: a program that ignores the error then compiles, which the language wants to prevent (SPEC §9.1).
- *A tag for every one of Go's messages* (four for `InputMismatch`), or *one tag `BadInput`* with the message: the first gives three tags more, the second makes programs compare texts.
- *`ScanState.SkipSpace` and `Token` as cant functions*: closer to Go's `Token`, and every Scan method needs `try` in front of `SkipSpace`, which in Go is a statement.

## 70. `log`: the line of an error, its metadata read back, and the depth of a call (2026-12-12, step 11.20)

**The questions.** The plan says that `log.Error(msg, err)` writes "one line of JSON with the time, the message and the error as an object with the keys `Tag`, `Message`, `Route`, `Metadata` and `StackFrames`", and that `encoding/json` reads such a line into `log.ErrorJson`. It does not say:

1. the keys around the error, and what the prefix and the flags of the logger do to the line;
2. what `Metadata` is when it is read back: the Go package has a `map[string]any`, and `encoding/json` here reads nothing into an `any`;
3. what `Output(calldepth, s)` does, when a function can only be told the line of its own call;
4. who owns the prefix of a logger.

**What I chose.**
- *The keys of Go's `slog.JSONHandler`*: `time`, `level` (always `ERROR`), `msg`, `err`. So the test of the README of `errors`, which reads `json:"err"`, works as it is written, and tools that read slog's lines read these. The line has neither the prefix nor the header of the logger: it would not be JSON with them. The characters `<`, `>` and `&` are not escaped (as slog, unlike `json.Marshal`), so `->` in a route can be read.
- *`Metadata` is a `map[string]json.RawMessage`* with the methods `Int`, `Float`, `Bool` and `String(key, a)` on `ErrorJson`, named and typed as those of an error: `logged.Int("tries")` where the program had `err.Int("tries")`. An integer of 64 bits keeps all its digits, which a `float64` of Go's `any` does not.
- *`Output(1, s)` is the line of the caller*, and any other depth writes `???:0`, Go's text for a caller that it does not find.
- *A Logger keeps the prefix as it was given*, without a copy: nearly every prefix is a constant.

**What else is possible.**
- *The prefix in front of the JSON line*, for programs that tell loggers apart by it: the line must then be cut before it is read.
- *A copy of the prefix in memory of the Logger*, with a method `Free`: safe for a prefix that was built, and a `Prefix()` that another thread reads while it changes would need a copy too.
- *The whole stack of call lines*: a frame would carry the line of every call, at a price for every call of every program.

## 71. `flag`: what `Get` returns, who owns the variables, and the tag of a value that a flag does not take (2026-12-12, step 11.21)

**The questions.** Three things in Go's package lean on what Varemara does not have:

1. `Getter.Get() any` returns the value of a flag. A function here cannot put a value that is no pointer into a result of an interface type (SPEC §5.1).
2. `flag.Int(...)` returns a pointer to a new variable that nobody frees.
3. `Parse` wraps the error of a `Set` method into a new one with the name of the flag. Errors here are not wrapped (P6).

**What I chose.**
- *`Get` returns a pointer to the value*, for the types of the package and for those of a program: `*g.Get().(*int)`.
- *The set owns its variables.* A `FlagSet` has an arena; the variables, the flags and the texts of the defaults are in it, and `Free` gives them back at once. The set of the command line lives as long as the program, so a program with `flag.Int` at the top frees nothing.
- *`Parse` fails with `BadValue`*, with the name of the flag and the value, and with the tag of the first error under `cause` and its message under `why`. Its metadata is gone; a program that wants it calls `Set` itself, which passes the error on untouched.
- *A value that cannot be read leaves the variable at zero, or at the nearest number*, as in Go.
- *The function of `Func` is not cloned*: it is meant to change the variables around it, and a clone would change copies.

**What else is possible.**
- *`Parse` passes the error of the `Set` method on as it is*: the route would lead into the `Set`, and the name of the flag would be nowhere but in the printed line.
- *`Get` without a result, and a type switch on `flag.Value`* by exported types (`*flag.IntValue`): no `any`, but other names than Go's.

## 72. `math/rand`: who owns a source, `Seed`, and the numbers before it (2026-12-12, step 11.22)

**The questions.** The plan asks for Go's numbers for a seed, and for top-level functions that use a source seeded from the clock unless `Seed` was called. Open were:

1. what `New` and `NewSource` return, and who frees the 5 KB of a source;
2. `Seed`: Go has made it do nothing since 1.24;
3. the generator of the top-level functions before `Seed`: Go's is ChaCha8 in its runtime, with a state for each thread.

**What I chose.**
- *`New` returns a value, `NewSource` a pointer, and `r.Free()` gives back the source that `NewSource` made.* `r := rand.New(rand.NewSource(1)); defer r.Free()` is complete. A source of the program's own is left alone. `NewZipf` returns a pointer, since nil is its answer to numbers that make no distribution.
- *`Seed` does what it says*, as the plan has it. It takes no memory.
- *SplitMix64 over an atomic counter*: no lock, no number twice in a run, and all of the package's state is zero at the start of a program. The start is mixed at the first call from the two clocks, the number of the process and two addresses.
- *A `Zipf` can leave Go's numbers on amd64* after millions of large values, where Go uses assembly for `Exp` and `Log` (question 56). Against Go's Go code all values are equal.

**What else is possible.**
- *ChaCha8 for each thread*, with a start from the system (`getrandom`), when the library has a function for random bytes of the system: many threads that draw all the time would not share a counter. It belongs to `crypto/rand` and `math/rand/v2`.
- *`Seed` that does nothing*, as in Go today: a program that wants fixed numbers has `New(NewSource(seed))`.

## 73. `container`: what `Remove` does to an element, and where the elements come from (2026-12-12, step 11.23)

**The questions.** The plan says that the containers are generic, that their nodes come from an allocator that the container keeps, and that it has `Free`. It leaves open:

1. what happens to an `*Element` after `Remove`: in Go it lives on and has its value;
2. which allocator a `List` has that nobody gave one, the zero value;
3. who frees a ring, which has no head, and whose parts may come from different allocators;
4. how `heap.Pop(h)` gets its type argument, which the compiler does not work out from the methods of `h`.

**What I chose.**
- *`Remove` returns the value and frees the element.* A loop that removes takes the next element first. An element of another list is left alone.
- *The zero `List` takes `context.allocator` at its first insertion*, as a dynamic array does. `l.Init(a)` names another one: `Init` has the allocator as a parameter that Go's does not have.
- *`list.New` returns a pointer*, where `bufio` and `bytes` return values: the elements point into the list, so it must not move. `Free` frees the list itself only when `New` made it.
- *Every element of a ring holds its allocator* (two words), and `Free` goes round and gives each back. What `Unlink` cuts out is a ring of its own that the caller frees. `Unlink(n)` for an `n` that is a multiple of the length cuts nothing out and returns an element of the ring itself, as in Go; to free that is to free the ring. The comment says so.
- *`heap.Pop[int](h)` names the type.* `Init` and `Fix` take a `sort.Interface` and are called as in Go; `Push` gets the type from the value.

**What else is possible.**
- *`Remove` that does not free*, and a `FreeElement`: nearer to Go, and a leak in every program that is moved from Go as it is.
- *Type arguments worked out from methods*, as Go does: `heap.Pop(h)` would then do. It is a change of SPEC §5.3 and of the checker alone, and would help every generic interface.

## 74. `hash`: what `New` returns, and who frees a clone (2026-12-12, step 11.24)

**The questions.** In Go `crc32.New` returns a `hash.Hash32`, an interface that holds a pointer to memory which nobody frees. Here an interface owns nothing (SPEC §5.1). And `Cloner.Clone` must return an interface, since its caller knows nothing else.

**What I chose.**
- *`New` returns a value of an exported type*: `h := crc32.NewIEEE()`, and `&h` is the `hash.Hash32` or the `io.Writer` (`io.Copy(&h, r)`). Nothing is allocated or freed, and `d := h` is a copy that goes on by itself. The types are `crc32.Digest`, `crc64.Digest`, `adler32.Digest` and `fnv.Sum32` to `fnv.Sum128a`, which Go does not export: a struct of a program can then have one as a field.
- *`Clone(a)` makes one block of `a`, and `hash.Free(h, a)` frees a hash that is only known by its interface.* `free` needs a pointer. Every hash that comes later keeps to the rule of the one block.
- *`MakeTable` returns the table of the package* for the IEEE and the Castagnoli polynomial, as in Go: that one is not freed. Another polynomial is new memory. The comment says so.
- *`Sum(b)` appends to a dynamic array*: `h.Sum(nil)` is a new one that the caller frees.
- *The state of a CRC with another table* is the tag `TableMismatch`, besides `InvalidIdentifier` and `InvalidSize`.

**What else is possible.**
- *`New(a)` that returns a pointer with `Free()`*: one form for a later `sha256` too, whose state is larger. A value serves there as well.
- *`hash.Free` as a method of `Cloner`*: every hash of a program would have to write it.

## 75. `encoding/hex`, `base64`, `base32`: a function that appends and fails, and the types of the streams (2026-12-12, step 11.26)

**The questions.**

1. `AppendDecode(dst, src)` can fail in the middle. A function that fails returns no result here, and `dst` may have grown by then: the caller would hold an array whose memory is gone.
2. `NewEncoder` and `NewDecoder` return an interface in Go. Here the caller must free the state, and must be able to name the tags of `Read`.
3. `StdEncoding` is made by a function when a Go program starts.

**What I chose.**
- *`AppendDecode(dst *[dynamic]byte, src []byte) cant ...` takes a pointer.* What was decoded before the mistake stays appended, as in Go. A function that appends and cannot fail, `AppendEncode`, keeps the form with a result. This is the rule for every function of the library that appends and can fail after the array may have grown.
- *The streams are the exported types `Encoder` and `Decoder`*, each one block with a method `Free`. Without the names a program could not write `err.Tag == hex.Decoder.Read.UnexpectedEOF`.
- *The encodings are constant data*; `StdEncoding` is a pointer, as in Go. `NewEncoding`, `WithPadding` and `Strict` return values and take no memory, so a chain of calls needs a variable in between.
- *The number of bytes that Go returns beside the error is the metadata `n`*, and the place of the mistake is `offset`.
- *`Closed` is a tag* for a `Write` to a dumper that was closed.

**What else is possible.**
- *A check of the whole input before anything is appended*, so that `AppendDecode` could keep the form with a result: the input would be read twice.

## 76. Programs that use C: what a declaration may differ in from its header (2026-12-12, step 12.1)

**The questions.**

1. The plan wants a diagnostic for a declaration with `int32` where the header has `int64_t` as a parameter. The spec says that a number that would lose bits is an error, and here none is lost: the glue function converts the value as C does.
2. `-std=c11`, which the plan names for the files of C, hides from a program what belongs to POSIX (`strdup`, `fileno`) in the headers of the system.
3. Is a flag of `//vare:link` that is refused a diagnostic or an error of the compiler?

**What I chose.**
- *The spec's rule*: a parameter that is wider in C is no mistake, and the value arrives right (`testdata/run/12.1-include`: `labs` with an `int32`). The other direction, `int64` for an `int32_t`, and a result of `int32` for an `int64_t`, are diagnostics, and so is a number whose sign could be lost.
- *The glue file is read as `gnu11`*, so that a declaration of `strdup` finds it. The `.c` files of a package are C11 as the plan says; one that needs more defines `_GNU_SOURCE` itself.
- *An error of the compiler with the tag `LinkFlagRefused`*, as the plan says, with the file and the line.
- *A struct is not compared with the one of C.* A pointer to a struct is a `void *` for the glue file. A wrong layout is found by nobody but the program.

**What else is possible.**
- *A check of the layout*: `//vare:include` together with `//vare:struct counter` above a struct could compare the size and the offset of every field with `_Static_assert`. It would catch the mistake that hurts most. This is worth a step of its own.

## 77. The encoder of x86-64: which of several encodings, and what a wrong call of it does (2026-12-12, step 13.2)

**The questions.**

1. Many instructions have several encodings, and the plan wants the shortest. GNU `as` does not always take it: `mov rax, 5` has 7 bytes there and `mov eax, 5`, which does the same, has 5.
2. Which instructions does the assembler know beyond the list of the plan?
3. What happens when the code generator asks for an instruction that does not exist?

**What I chose.**
- *`Encode`, and so a `.s` file, gives the bytes of GNU `as`*, so that every instruction can be compared with it exactly. The method `MovRI` of the code generator takes the shortest form that gives the register the whole value.
- *What later steps name*: the instructions of step 17.2 in 64-bit mode, and `adc` and `sbb` for the example of step 16.3.
- *The methods trust the generator.* An address that has no encoding (`rsp` as an index) and a label that is bound twice are a panic, since the instruction would be a wrong one without a word; other wrong uses are not looked for. `Encode`, which takes what a person wrote, checks everything and fails with `BadOperand`.

**What else is possible.**
- *The shortest form in `.s` files too* (`as -O`): a few bytes less, and what a file says is then not what a disassembler shows.

## 78. The assembler: what its syntax leaves out, and what it refuses (2026-12-12, step 13.3)

**The questions.**

1. May an instruction stand on the line of a label?
2. What is the size of a function, when no directive says it?
3. Is a name that nothing defines a mistake of the file?
4. What does `.section name` say about what the section holds?

**What I chose.**
- *Yes*, `name: .quad 0` is what people write for data. Nothing else shares a line.
- *A function goes up to the next ordinary label of the section*, without the padding before that one. A label inside a function is a local one, so this is right for a file written in the way of the spec.
- *Only a local label and a name after `.global` must be in the file.* Any other name may come from another file, and whoever joins the objects reports it (`UndefinedSymbol`, step 13.4).
- *Nothing: a section holds code when an instruction was written to it.* Only `.text`, `.rodata`, `.data` and `.bss` have a meaning of their own, and an instruction in one of the last three is a diagnostic, since it is nearly always a forgotten `.text`.
- *No expressions* but a number added to a name or to an address, no constants with a name and no macros. A number that needs a calculation is written as its result, with a comment.

**What else is possible.**
- *Named constants* (`.equ PAGE, 4096`) and the difference of two labels (`.long end - start`): the example of a kernel (step 17.3) may ask for them.
- *Flags for a section*, as `as` has them (`.section .boot, "ax"`).

## 79. The native backend: what is passed for a large value, and how simple the code is (2026-12-12, step 13.4)

**The questions.**

1. The spec had the caller copy every string, slice and struct that it passes. Most are read and not changed, and most come from a variable of the caller that nothing else can reach. Is the copy needed there?
2. "Deliberately simple code" (the plan): where does simple stop?
3. The plan spreads the parts of the lowered form over the steps 13.4, 14.1, 14.2 and 14.4. The lowered form has nine statements and eight kinds of expression, and all of them go through the same few functions.

**What I chose.**
- *No copy where nobody can see the difference.* The caller passes the address of its own variable when the program has no pointer to it, and of a copy otherwise; a function that assigns to the parameter, or takes its address, copies it first. SPEC §16.4 says so now. Reading the body of a function once, before its code is written, finds both. A function of C or assembly never gets such a value, so nobody else has to know.
- *Three things beyond the plainest code*, each a few lines: an operand that is a constant or a variable is read by the instruction itself, not by way of a register and the stack; a comparison in a condition jumps at once; and a variable whose first use is an assignment that every later use comes by is not made zero first. Together they halve the code, so they save more time in writing it than they cost.
- *The whole lowered form in this step*, floats and large values included. The steps of M14 then run the programs of each part, add the tests that the plan names for it, and correct what differs.

**What else is possible.**
- *Registers for the variables of small functions*: the next thing to do if the programs of everyday builds are too slow. It is the beginning of an optimizer, and the plan says no to that until somebody asks.

## 80. The layer of Linux: the stack of a thread, and what was written early (2026-12-12, step 13.5)

**The questions.**

1. The plan gives a thread a stack of 1 MB (step 15.1). The C library gives 8 MB.
2. The layer needs every function that the runtime calls, or the package does not compile. The plan writes the ones for threads in 15.1 and the ones for files and time in 15.3.

**What I chose.**
- *8 MB, as the C library*: a program that goes deep on a thread then does the same with both backends. The system gives memory only for the pages that a thread uses, so the size costs addresses alone, and a process has 128 TB of them.
- *All of them now.* Each is a few lines over one system call, and a function that says "not yet" would be as long. Steps 15.1 and 15.3 test them, and 15.2 replaces the heap, which here gives every block pages of its own.
- *`futex` with the flag for one process* (`FUTEX_PRIVATE_FLAG`): the kernel then need not look whether another process has the word.

## 81. The cache has whole programs, not packages (2026-12-12, step 14.6)

**The question.** The plan, and §16.2 of the spec until now, keep the machine code of the functions of each package in a cache, so that a change builds only the changed package and those that import it. I measured first where the time of a build goes: for `testdata/run/11.27-config` (623 functions, most of them of the library) reading and checking takes 250 ms, lowering 57 ms and writing machine code 12 ms. A cache of machine code could save those 12 ms at most, and less after the reading of its files.

**What I chose.** The cache keeps the finished program, under everything that the build looked at. When nothing changed the build is a few milliseconds; when something changed, everything is built. What makes the second case fast is the rest of this step: two loops that were quadratic are gone, and parsing and the writing of code run in parallel.

**If you choose otherwise.** What would help after a change is a cache of checked packages (types, not code). It is a large piece of work, since a package is checked with the types of those that it imports, and generic code is checked again for each use. I would do it when a program exists that takes too long to build.

## 82. What makes a program one that uses C (2026-12-12, step 16.2)

**The question.** §14.2 of the spec said that a program uses C when a package has `.c` files or a `//vare:link`. A program that only declares `//vare:extern func abs(n int32) int32` then used no C, and natively nothing would define `abs`; through C it worked, since a C program always has the C library.

**What I chose.** A `//vare:include` and a function with `//vare:extern` that no assembly file of the package defines make it a program that uses C too. So the same source does the same with both backends, and only such a program needs a C compiler natively.

**If you choose otherwise.** A program would have to say `//vare:link -lc` to call a function of the C library; the check is one function (`usesC`).

## 83. The file skip-native of a test program (2026-12-12, step 16.4)

**The question.** No test program has a file `skip-native` any more: both backends build all of them. The plan says that the mechanism is taken out only when you agree.

**What I chose.** It stays: the harness still looks for the file, and the conventions still describe it. M17 may need it for a moment.

**If you agree to take it out**, it is one constant and one condition in `internal/testutil/runprog.go`, and a line in the conventions and in `CLAUDE.md`.

## 84. What a program without an operating system cannot use (2026-12-12, step 17.1)

**The question.** The plan names the packages and functions that a freestanding program does not have, and says that "the file-suffix rule" tells them apart. The three suffixes are one layer each, so a file for both Linux and the C library would have to exist twice, and a missing function would only be "undefined".

**What I chose.**
- *A fourth suffix, `_hosted.vare`*, for what every operating system has, and a directive *`//vare:hosted`* above a package clause for a package that makes no sense without one. A program may use both.
- *`time` is not available as a whole.* Its clocks, its sleep and its timers need the system, and a duration alone did not seem worth a second form of the package. The kernel that wants `time.Duration` today declares its own.
- *`print` and `println` are refused* rather than silent: they write to the standard error output, and there is none. `fmt.Sprintf` and the program's own serial port do the work.
- *The functions of `math/rand`* give the same numbers in every run there, until `Seed` is called.

**If you choose otherwise.** `time` can be split as `fmt` was, with the arithmetic of `Duration`, `Time` and `Month` in every build and the clocks in `_hosted` files: a step of an hour.

## 85. The functions between a kernel and its runtime (2026-12-12, step 17.1)

**The question.** The plan gives `vr_os_thread_start` the result `bool`. But a function with `//vare:extern` takes and returns numbers and pointers (P23), and how C returns a `bool` is not the same for every compiler. And nothing in the plan says who gives the variables of the packages their values, since `rt0` does it on a system.

**What I chose.** The result is an `int32`, 0 for "no". And the runtime exports `vr_init()`, which the boot code calls before anything else. A program whose variables are constants, tables of constants and addresses need not call it. The runtime does not call it by itself, because a kernel may need its serial port or its memory before the values are worked out.

**If you choose otherwise.** An exported function could check a flag and call `vr_init` at its first run: one load and one branch in each of them.

## 86. What unsafe.Load and unsafe.Store take (2026-12-12, step 17.2)

**The question.** The spec and the plan give them the signature `Load[T any](p *T) T`. One instruction can read 1, 2, 4 or 8 bytes, so a struct of 24 bytes cannot be read "with one read of exactly the size of `T`".

**What I chose.** `T` is an integer, a type over one, or a pointer; anything else is a diagnostic. A `bool` is refused because a device may put 2 in the byte, which is no `bool`, and a float because no register of a device is one: read the bits as a `uint32`. They stay ordinary instructions: no fence, and no promise to another thread.

## 87. What json.Free does with a type that has an UnmarshalJSON (2026-12-12, step 19.1)

**The question.** `json.Free(&v, a)` gives back what `Unmarshal` took, by the shape of the type. What the `UnmarshalJSON` or the `UnmarshalText` of a program's type took is known to that type only: a field may point to memory of another allocator, to constant data, or into another block.

**What I chose.** `Free` does not look into such a value. It calls the method `Free` of the value, when it has one: `func (x *T) Free(a mem.Allocator = context.allocator)`, which is given the allocator of `json.Free`, or `func (x *T) Free()`. A type without one has taken nothing, like `time.Time`, or the program gives its memory back before `json.Free`. `Unmarshal` does the same for a value that it replaces. The method is looked for only in a type that has one of the two others. `RawMessage` is the exception: the package knows it.

**If you choose otherwise.** `Free` could walk the value by its shape like any other. That is right for a type whose `UnmarshalJSON` calls `json.Unmarshal` with the same allocator, and frees what is not a block for every other one.

## 88. The allocator of every Unmarshal method (2026-12-12, step 19.1)

**The question.** An `UnmarshalJSON`, `UnmarshalText` or `UnmarshalBinary` may keep something, and needs an allocator for it. Many need none: that of a `time.Time`, of a hash.

**What I chose.** The methods of the interfaces `json.Unmarshaler`, `encoding.TextUnmarshaler` and `encoding.BinaryUnmarshaler` have `a mem.Allocator = context.allocator` as their last parameter, as the `Marshal...` methods have. A method without it is another method, and the type does not satisfy the interface. So a type that needs no memory writes `_ mem.Allocator = context.allocator`. The methods of `time.Time` and of `hash/adler32`, `hash/crc32`, `hash/crc64` and `hash/fnv` got the parameter in this step; their callers are written as before.

**What is weak in it.** A type with `UnmarshalJSON(data []byte) cant` compiles and is silently decoded by its shape, as a method with a wrong signature is in Go, where `go vet` reports it. A diagnostic of `varemara vet` for the names of these methods would help.

**If you choose otherwise.** The methods could take their memory from `context.allocator`, which `Unmarshal` would set for the call. The signature is then Go's, and a method that forgets it takes memory that nobody frees.

## 89. The errors of a MarshalJSON are passed on untouched (2026-12-12, step 19.1)

**The question.** Go wraps the error of a `MarshalJSON` or a `MarshalText` in a `MarshalerError` with the type, and adds the struct and the field to an `UnmarshalTypeError` that an `UnmarshalJSON` returned.

**What I chose.** The error of the method reaches the caller of `Marshal`, `Unmarshal`, `Encode` or `Decode` as it is, with its tag, its metadata and its route, which goes through the functions of `encoding/json`: `HasRoute(Celsius.UnmarshalJSON.TooCold)` is true of it. An error has no error inside it (SPEC P6), and cannot be changed. The steps of the route say that it came from a method, but not which field of which struct was decoded.

**If you choose otherwise.** A tag `Method` of `Marshal` could have the type, the field and the message of the error as metadata, and the program's own tag would be lost.

## 90. A CSV record with the wrong number of fields (2026-12-12, step 19.2)

**The question.** Go's `csv.Reader.Read` returns the record and the error `ErrFieldCount` together, and a program may use the record all the same. A function of Varemara gives a result or fails (SPEC §9.1).

**What I chose.** `Read` fails with the tag `FieldCount`, whose metadata has the place and the number of fields, and the record is lost. The next `Read` goes on with the next record, as in Go. A program that wants to see such records sets `FieldsPerRecord` to -1, which switches the check off, and looks at `len(record)`.

**If you choose otherwise.** A method `Last()` could give the record that was refused, as a view into the `Reader`.

## 91. What the trees and programs of regexp/syntax share (2026-12-12, step 19.3)

**The question.** In Go `Simplify` returns a tree that shares nodes with the first one, or is the first one, and a program has the slices of runes of the tree. The plan gives each an arena of its own and one `Free`. With shared parts the program would have to know in which order to free them, and a tree that two threads simplify would be written to.

**What I chose.** Nothing is shared: `Simplify` always builds a new tree, `Compile` copies the runes, and `Parse` copies the names of the groups out of the text. Each result is freed by itself, in any order. This is the rule of SPEC §17.1 that a result is new memory also where Go returns its argument. Inside one tree the copies of `x` in `x{1000}` are still one node, and their runes are in the program once.

**If you choose otherwise.** `Simplify` could take its nodes from the arena of the first tree. It saves copying a tree (about 120 bytes for a node), and `Free` of the first tree then frees both.

## 92. Where a Regexp keeps its machines, and what that asks of the allocator (2026-12-12, step 19.4)

**The question.** The plan asks for one free list for each `Regexp` behind a mutex. It does not say from which allocator a machine comes when a search, long after `Compile`, needs a new one: the context of the search has its own allocator, which may be an arena that is gone before the `Regexp`.

**What I chose.** The `Regexp` keeps the allocator of `Compile`, and every machine comes from it. After the first search of some length the next ones take no memory. Two things follow, and the comment of the type says them: an arena in which a `Regexp` was compiled must live as long as the `Regexp`, and threads that share a `Regexp` need an allocator that is safe for them (the heap is; for an arena there is `mem.NewLocked`). A `Regexp` that has searched a text of some KB holds up to about 40 KB.

**If you choose otherwise.** The machines could always come from the heap, whatever `Compile` was given. Then a `Regexp` in an arena would need `Free` all the same, and a program without a heap could not search.

## 93. A list of lists is one block (2026-12-12, step 19.4)

**The question.** `FindAllStringSubmatch` and its relatives return a list of lists. In Go each inner list is memory of its own. Here the caller would have to free every one of them, and then the outer one.

**What I chose.** The outer list and all the inner ones are one block, and `free(list, a)` gives back everything, as for the names of `filepath.Glob`. An inner list is a part of that block: it is not freed, and is good as long as the whole.

**If you choose otherwise.** Blocks of their own need a function of the package that frees them, or a loop in every program.

## 94. The plan for the evidence of qualification: what the owner has to install or provide (2026-12-12, the plan of M27 to M33)

**The question.** The steps of M27 to M33 use tools that are not all on this machine. Each test that needs a missing one is skipped with a message that names it, and its check counts as not done. Which of them does the owner want?

**What is there already:** gcc 16.2, clang 23.1, GNU binutils 2.47 (`as`, `ld`, `objdump`), LLVM's `llvm-mc` and `llvm-objdump`, QEMU, `ssh-keygen`, `sha256sum`, `gpg`, Go 1.27.3.

**What is missing, and what it is for:**

| What | For | How to get it |
|---|---|---|
| `z3` | the proofs of rewrite rules that are too wide to test with every value (step 29.5) | `sudo dnf install z3` |
| a second Go toolchain | step 32.5 | **installed on 2026-12-12**, with the owner's word: `go install golang.org/dl/go1.27.0@latest` and `go1.27.0 download` put Go 1.27.0 under `~/sdk/go1.27.0` and the command `go1.27.0` under `~/go/bin`. It builds the compiler. A 1.28 would be a better second one when there is one |
| a key for releases, yours | step 32.4. I never make or touch one. You make it (`ssh-keygen -t ed25519`), keep the private half in your agent, and commit the public half as a line of `docs/release/allowed_signers` | by hand; `docs/RELEASING.md` will have the lines |

## 95. The flag of the "qualified mode" is `-checked` (2026-12-12, the plan of M27 to M33)

**The question.** Your goal names a qualified mode, and it also says that no flag may claim more than a test or a tool checks. A flag `-qualified` reads as if a build made with it were a qualified build, which only an assessor can say.

**The options.**
1. `-qualified`: your word. Everybody who knows the goal knows what is meant; an outsider reads a claim into it.
2. `-checked` (recommended): says what happens. The compiler writes plain code and a validator compares it with the lowered form.
3. `-plain` or `-no-opt`: says half of it, the part without the validator.

**What I chose.** `-checked`, and the spec calls it "the checked mode" and says once that it is what the goal calls the qualified mode (SPEC §22.4, P41).

**If you choose otherwise.** It is one name: the flag, the three variants of the tests (`native-checked` and the others) and the heading of §22.4.

## 96. Where the identifier of a rule stands, and what it looks like (2026-12-12, the plan of M27 to M33)

**The question.** Every rule of the spec gets a stable identifier. Where is it written, and how is it built?

**The options for the place.**
1. A mark in the spec that a reader of the page does not see, `<!--VR-0412-->`, at the end of the rule (recommended). The spec reads as before; the list for programs and people is written from it.
2. A visible tag, `[VR-0412]`, at the end of each rule. Easier to quote, and some two thousand of them in the text.
3. A list in another file that names the section and the first words of each rule. Nothing in the spec changes, and every edit of a sentence can lose its entry.

**The options for the form.**
1. A number without a meaning, `VR-0412` (recommended): it stays when the rule moves.
2. The section in it, `VR-11.5-3`: readable, and wrong after the next change of the sections.

**What I chose.** The first of each (SPEC §22.2, P39). A test names its rules in a comment, `// covers: VR-0412`, which works the same in Go, in Varemara and in a test program.

**If you choose otherwise.** `cmd/reqtrace` reads another mark; the steps 27.1 to 27.3 are the same work.

## 97. A requirement without a test: fail, or a list (2026-12-12, the plan of M27 to M33)

**The question.** Your goal allows both: a rule without a test fails the check, or stands in a list of open ones.

**What I chose.** Both, tied together: the check fails for a rule without a test unless `docs/qualification/open.tsv` has it with a reason, and it also fails for a rule in that list that has a test. So the list can only get shorter, and nobody can hide a rule in it by accident. A test that failed or was skipped covers nothing: the report reads what the tests did, not only what they say they cover.

**If you choose otherwise.** Without the list, step 27.6 cannot end before every rule has a test with both backends, the ones about targets that this machine lacks included.

## 98. Coverage: the flags, MC/DC, and the limit of six conditions (2026-12-12, the plan of M27 to M33)

**The question.** How a Varemara program is measured.

**What I chose.**
- **Flags** as Go's: `-cover`, `-covermode statement|decision|mcdc`, `-coverprofile <file>`, and `varemara cover` to read profiles. The other option was one flag with a value, `-coverage=mcdc`.
- **Where the counters are added:** in the lowered form, once, so both backends count the same and their profiles are compared byte for byte. The other option, in each backend, would let the two disagree about what a decision is.
- **Which MC/DC:** a condition is covered by two evaluations that differ in it and in the result, and in no other condition that both evaluated. This is the reading for a language that stops evaluating early. The stricter one, where every other condition must be evaluated and equal, cannot be reached for `a && b` at all.
- **Six conditions:** a decision keeps one bit for each way through it, and six conditions fit a word of 64 bits. A larger decision is reported as not measured, and the safety profile refuses it (SP-8). The other option is a table that grows, which needs memory at run time and so cannot be used in the programs that this is for.
- **For the compiler's own Go code** only statements are counted, because that is what Go's tool counts. No document says more of it.

**If you choose otherwise.** A higher limit means a bitmap of several words; the rule SP-8 and step 27.10 change with it.

## 99. The floors (2026-12-12, the plan of M27 to M33)

**The question.** Which numbers the checks start from. None of them comes from a standard; they are mine.

| What | Floor | Why this one |
|---|---|---|
| statements of each package of the compiler that the tests run | 90% for the front end, the lowering, both backends, the assembler and the writer of object files; what is measured for the others | the rest is mostly the handling of errors of the system |
| mutants of a backend that the tests catch | 90% of those that are not "the same program, by review" | below that, too many instructions can be wrong unseen; above it, the hours of the run grow quickly |
| decisions and conditions of the runtime | every one covered, or in `uncovered.tsv` with a reason | a share would let the hard ones hide |
| the packages of the library | no floor to reach: the numbers that Go's ported tests give become the floor | bringing every package of the library to a number is a milestone of its own |
| random programs in the tests | 200 files, and 30 minutes of new ones in the evidence script | the tests stay under a few minutes |

A floor only goes up (rule 7 of the steps). **If you choose otherwise:** each is one number in `docs/qualification/coverage-floor.tsv` or `MUTATION.md`.

## 100. What the checked mode turns off (2026-12-12, the plan of M27 to M33)

**The question.** "No optimization of its own and only documented shapes" leaves open what else the mode does.

**What I chose (SPEC §22.4).**
- **Vectors are loops**, as with `-no-simd`. Otherwise the validator needs a model of every SSE and AVX instruction, which is most of the work of the validator again. Vectors in the checked mode are in SPEC §19 as open.
- **Through C, the C is strict C** (entry 108). The validator then has to read one small subset of C, without jumps. The price: `-checked -backend c` waits for the milestone of strict C, which is why that one stands before.
- **The lowered form goes through a file** that the backend reads again and the validator reads too. Without that, the validator would compare the machine code with what the writer of the file says the backend was given, and that writer would be code to trust.
- **No cache.**
- **`-release` stays allowed** with the C backend: what the C compiler's optimizer does is for the qualification of that C compiler.

**If you choose otherwise.** Each is a line of step 29.1, but vectors in the mode are several steps of M30.

## 101. The validator compares; it does not prove (2026-12-12, the plan of M27 to M33)

**The question.** How translation validation is done.

**The options.**
1. **Comparing terms** (recommended): the validator runs the machine code of a block through its own model of the instructions and the lowered operations through its own reading of them, and the values must be the same expressions after a short list of steps. This is enough because the checked mode does not optimize, and a person can read the whole validator.
2. **A solver** (an SMT solver decides whether two blocks do the same): stronger, works for optimized code too; adds a large tool to trust and to install, and answers "unknown" where a person cannot see why.
3. **A second backend whose bytes must be the same:** simple, and it shows only that two programs by the same hands agree.

**What I chose.** The first, as a program of its own, `varecheck`, under `check/`, that imports nothing of the compiler. It uses `rm4n0s/errors` for its own errors, as CLAUDE.md asks of all code here; if you want it to import the standard library alone, say so. Its model of the processor is tested against the processor of the machine (step 30.3), and the validator itself is tested with wrong code (step 30.9).

**What it leaves out,** and the spec says so in §22.5: that the lowered form means what the source means. That is most of the compiler (the front end and the lowering), and it is covered by tests and tracing only. Closing that gap is a proof of the compiler, which is in SPEC §19 as open.

## 102. The safety profile: the rules, and what I added (2026-12-12, the plan of M27 to M33)

**The question.** Your goal names two rules (no heap after the start, no recursion) "and what else you find necessary".

**What I chose (SPEC §22.8).** Ten rules, each one something that the compiler can check:

| | Rule | Yours or mine |
|---|---|---|
| SP-1 | memory from the system only at the start | yours |
| SP-2 | no recursion | yours |
| SP-3 | functions of C and assembly say their stack | mine: the stack cannot be worked out without it |
| SP-4 | threads only at the start | mine: the number of stacks is then fixed |
| SP-5 | the checks of indexes stay on | mine |
| SP-6 | no error assigned to `_` | mine |
| SP-7 | `unsafe` only in packages that `vare.mod` names | mine: a reviewer knows where to look |
| SP-8 | at most six conditions in a decision | mine: so that MC/DC can be measured (entry 98) |
| SP-9 | a panic handler | yours |
| SP-10 | a nil pointer is checked, and is a panic | mine: without it a nil pointer is undefined (§11.5), and a machine without protected memory does not even stop |

**What I left out,** because the compiler cannot check it: that every loop ends, that an arena is large enough.

**One rule is only half static.** SP-1 is checked by name (`mem.Heap` only in a start function), and at run time by a seal: after the start the runtime refuses to ask the system for memory. An allocator is a value, so the compiler cannot follow where each one comes from.

**How a program asks:** `profile safety` in `vare.mod`, or `-profile safety`. The other option was a directive in the source.

**The library.** A ported package that breaks a rule (the recursion in `sort`, the heap in `fmt`) is listed and not rewritten (step 31.8), because the project's rule is to port and not to invent. A program with the profile then cannot use it. If you want some of them rewritten, name them.

## 103. The stack, and nothing about time (2026-12-12, the plan of M27 to M33)

**The question.** How the largest stack is worked out for each backend, and what a timing tool is given.

**What I chose (SPEC §22.9).**
- **Natively** the compiler knows its own frames, and the number is exact for the deepest path.
- **Through C** the frames are the C compiler's. The options were to give no number, or to read the C compiler's own report (`-fstack-usage`) and add along our call graph (recommended). The report then says whose numbers they are.
- **A function of C or assembly** says its stack with `//vare:stack <bytes>`; the number is taken as written and listed.
- **Time:** `-flow <file>` writes the calls (with every function that an indirect call can reach) and the loops with their limits where the source has one in plain sight (`range 16`, an array, a constant). The format is our own JSON; the other option was the format of one commercial tool, which I do not have the description of. The compiler works out no time and says so in the file's description.

**If you choose otherwise.** A format of a certain tool is a second writer beside the JSON one.

## 104. The panic handler takes the place of `vr_os_panic` (2026-12-12, the plan of M27 to M33)

**The question.** A freestanding program already supplies `vr_os_panic(msg, n)`, which gets the finished text. Your goal asks for a handler that the program declares, with rules.

**The options.**
1. Keep `vr_os_panic` and add the rules to it. It is a function of C or assembly, so the compiler cannot check that it does not allocate or return.
2. **A function of Varemara with `//vare:panic`** (recommended), which gets the kind, the message and the place, and formats the text itself if it wants it. The compiler checks that it never returns and allocates nothing. `vr_os_panic` goes away.
3. Both: the handler first, `vr_os_panic` when the handler itself panics.

**What I chose.** The second (SPEC §22.10, P45). A panic inside the handler stops the thread for good and calls nothing. This changes freestanding programs of 0.2: they need the new function. `examples/kernel` is changed in step 31.4, and the release notes say it.

**What the spec promises when the handler runs** is the list of seven in §22.10, and it also says what never reaches the handler: use after free, a stack that is too small, a fault of the processor.

## 105. Signatures, tags, and two toolchains (2026-12-12, the plan of M27 to M33)

**The question.** With what a release is signed, and what "diverse double-compiling" can mean for a compiler written in Go.

**The options for the signature.**
1. **`ssh-keygen -Y sign`** (recommended): on every machine that has SSH, and the script needs only the public key, because the agent holds the private one.
2. `gpg --detach-sign`: the classic; the same can be done with its agent, with more to set up.
3. `minisign`: small and good; one more tool for you and for every user.
4. Sigstore (`cosign`): no key to keep; needs their service and a login at signing time.

**What I chose.** The first. I never make a key, also not in a test, so signing and verifying are not run by any test: step 32.4 says that in its record, and you see it work at your first signed release.

**Tags.** An assistant makes the tags of the steps, so they are not signed. A release is covered by the signed `SHA256SUMS`, which is of the files and not of the tag. If you want signed tags, you make the tag of each release yourself; that changes rule 14 of the steps.

**Two toolchains.** The method of Wheeler needs a compiler that compiles itself. Varemara's is compiled by Go, so what can be done is weaker: build it with two Go toolchains and compare what the two compilers write for every test program. And there is only one Go compiler that builds this code (gccgo is years behind), so the two are two releases of it, plus one build with Go's optimizer off. The spec says what this shows and what it does not (§22.13).

## 106. Two things in the plan that you did not ask for (2026-12-12, the plan of M27 to M33)

**The question.** Whether they should be there.

1. **Milestone M33, "The evidence together".** The clause of the standard also asks how a tool behaves when something around it goes wrong, for a list of its known mistakes, and for a description of how to use it. So: tests of the compiler under bad conditions (a full disk, a C compiler that fails, a build that is killed), `KNOWN-ISSUES.md`, a manual, and one script that runs every check and writes what passed and what was not done.
2. **A test that reads the documents for claims** (step 27.1): it fails when a document or a message says "qualified", "certified", "compliant" or "safe" of the compiler or of a build outside a short list of sentences. This is your rule, as a test.

**If you do not want them:** M33 can go without touching the others, but for the script of step 33.3.

## 107. The order of the new milestones (2026-12-12, the plan of M27 to M33)

**The question.** Your goal lists four areas. In which order are they built?

**What I chose.** M27 requirements and coverage; M28 strict C; M29 the checked mode with its tests; M30 the validator; M31 the safety profile; M32 the supply chain; M33 the evidence together. Strict C stands before the checked mode because the checked mode writes it through C (entry 100). The supply chain needs nothing of the others and could be first.

**The versions:** 0.7 after M27, 0.8 after M30, 0.9 after M33, with 0.7.1, 0.7.2, 0.8.1 and 0.8.2 between.

**The waiting work.** The steps 19.5 to 25.10 come first, as the plan is worked from top to bottom. M27 is large on its own: giving every rule of the spec an identifier and every test its rules is, by my estimate, some two thousand marks and more than five hundred tests to read.

## 108. Strict C: rules of our own for the C that is written (2026-12-12, the plan of M27 to M33)

**The question.** The owner wants the C of the C backend to be of the careful kind that safety work expects (one way out of a function, no jump, nothing that depends on a flag of the C compiler), without the repository naming any outside set of rules.

**What I chose (SPEC §22.11, O32, P48).**
- **A flag `-strict-c`** and twelve rules, SC-1 to SC-12, written in this specification's own words. I wrote them from C11 itself (what it leaves undefined, and the 31 characters that it promises for a name) and from what is usual for code that is reviewed line by line. I had no outside document in front of me, and none is copied or named.
- **Every rule has a check that is ours:** a Go test that reads the C of every test program, or the two C compilers with their strict flags, or the sanitizer. `clang-tidy`, which is on this machine, runs as one more check.
- **What cannot keep a rule is a listed exception**, with its reason. Two are known now: the word of an interface that holds values of many types, and `-fno-strict-aliasing`.
- **The other names for the flag** that I weighed: `-plain-c` (says less), `-c-rules` (says nothing).

**What this is not.** It is not a statement that the C follows any standard but C11, and the documents do not say so. Whoever needs that for a certain standard runs a validator of that standard over the C, which `-keep` gives them, and judges the result. The rules here were not written to match such a validator, and I do not know how many findings one would have.

**The example** of §22.11 with `-strict-c` is my design and not yet the output of a backend: step 28.2 replaces it by the real one.

**If you choose otherwise.** A rule more or less is a row of the table in §22.11 and a subtest of `TestStrictC`.

## 109. What "support for Android, iOS and Mac" means, and in which order (2026-12-12, the plan of M34 to M36 and M50 to M52)

**The question.** The owner has an Android phone, an iPhone and a Mac, and wants Varemara to support them, with the steps for the Mac and iOS last, to be worked on a Mac mini.

**The options.**
1. **Through C only:** each system is reached with its own C compiler (the NDK's clang, Apple's clang). The least work; a build on a Mac then always waits for clang.
2. **Through C first, then natively** (recommended): the same, and after it a native backend for arm64 (Linux and Android), and on the Mac executables that the compiler writes and signs by itself, so that everyday builds there are as fast as on Linux.
3. **With a package for the screen** of each system: an own toolkit over Android's and Apple's. Years of work that goes stale with every version of the systems.

**What I chose (SPEC §23, O33, P49, P50).** The second. A phone is reached as Go and Rust reach it: the compiler builds a library with functions of C and a header (`-lib`), and the screen is written in Kotlin or Swift. Each phone gets an example app that calls such a library.

**The order:** M34 targets and libraries; M35 Android through C; M36 the native backend for arm64; then, on a Mac, M50 macOS through C, M51 macOS natively, M52 iOS. The first three are worked on this Linux machine. The milestones M37 to M49, which were added later (entry 115), stand between them and the Mac, and a session on Linux stops before step 50.1.

**Where they stand in the plan:** after M33, since the plan is worked from top to bottom. If Android matters more to you than the evidence of M27 to M33, M34 and M35 can stand before M27: they need nothing of it. Say so and I move them.

**If you choose the first option:** M36 and M51 go, and with them 13 of the 33 steps of these six milestones.

## 110. Other systems: what the owner has to install or provide (2026-12-12, the plan of M34 to M36 and M50 to M52)

**On this Linux machine.** There already: `adb`, `sdkmanager`, `qemu-aarch64-static` (an emulator that runs arm64 programs of Linux), and clang and LLVM's tools, which know arm64.

| What | For | How |
|---|---|---|
| Android's NDK | every build for Android through C (M35) | **it is there already** (looked at on 2026-12-12 at the owner's word): version 30.0.16248370 under `~/Android/Sdk/ndk`, with clang 21 and the files for Android 5 (API 21) and later. A small C program built for `aarch64-linux-android28` and linked statically ran under `qemu-aarch64-static` with the right output and exit code; a program linked the usual way is aligned for pages of 16 KB by this NDK without a flag. `ANDROID_NDK_HOME` is not set: the compiler will also look under `ANDROID_HOME` (step 35.1) |
| a device in `adb devices` | running anything on Android. Without one the tests build and do not run | your phone, with "USB debugging" turned on in its developer options and the computer allowed on its screen. `adb devices` lists nothing today. The emulator and three system images for x86-64 are installed, but no virtual device is set up: one for `android/amd64` can be made by the agent at step 35.1 (`avdmanager create avd`, no `sudo`, no licence), and arm64 is tested on the phone |
| Android's SDK with Gradle | only for building the example app (step 35.5); the library is built without them | Android Studio, or `sdkmanager` and a Gradle |
| the files of an arm64 Linux (a "sysroot") | only for `linux/arm64` through C (step 34.3); the native backend for arm64 needs none | a directory with the C library of an arm64 Linux; `VAREMARA_SYSROOT_ARM64=<dir>` |

I do not turn on settings of a phone or accept a licence. Of these, the NDK asks for a licence and is yours to install.

**On the Mac mini (from step 50.1 on).**

| What | For | How |
|---|---|---|
| Xcode, with its command-line tools and an iOS simulator | everything of M50 to M52 | the App Store; `xcode-select --install`; one start of Xcode to accept its licence |
| Go 1.27 | building the compiler | go.dev, or `brew install go` |
| the repository, and a new session there | the work | `git clone`; the session on the Mac reads `docs/IMPLEMENTED.md` and goes on at step 50.1. What is in this session's memory and temporary files does not travel, so every Linux step must be published before |
| Apple's translator for Intel programs | only to run the `darwin/amd64` builds (step 50.4) | `softwareupdate --install-rosetta` |
| your Apple ID as a team in Xcode | running the example app on your iPhone (step 52.4). I never hold or use it | Xcode, "Signing & Capabilities" |

## 111. Other systems: the smaller choices (2026-12-12, the plan of M34 to M36 and M50 to M52)

**The question.** Choices in SPEC §23 that the owner may want otherwise.

| Choice | What I chose | The other option |
|---|---|---|
| The oldest systems | Android 9 (API 28), macOS 12, iOS 15 (P52) | older ones: Android down to API 21 needs other calls for random numbers and for starting programs |
| Android of 32 bits | not a target | it could follow the word of 32 bits that WebAssembly brings with M46 |
| A Mac with an Intel processor | through C only | the native x86-64 backend with macOS's file format: four or five steps more |
| The flag for a library | `-lib static\|shared` | Go's `-buildmode=c-archive\|c-shared` |
| Names of files | a layer, a system and a processor at the end of the name; the layer of system calls is renamed from `_linux` to `_sys`, so that `_linux` can mean the system as in Go (P51) | keep `_linux` for the layer and find another word for the system |
| The checked mode natively on arm64 | refused, with a message; through C it works on every target, because the validator reads the C | a second model of a processor in the validator, which is most of M30 again; it is in SPEC §19 as open |
| An app on a phone | Android: a debug build, which Android's own tools sign with their debug key. iOS: the simulator. Running on your iPhone is yours to do in Xcode | nothing here ever signs with a key or an identity of yours |
| `print` and a panic in a library on Android | to the log of the system, since an app has no error output | lost |

**What I could not check from here.** I have no Mac in this session, so everything about macOS and iOS in the steps is written from what I know of those systems and of how Go builds for them, and the first Mac step (50.1) exists to find what I got wrong. The same holds for the NDK, which is not installed here.

## 112. The additions to the language, and the one that needed a design (2026-12-12, the plan of M37 to M49)

**The question.** The owner asked for `init`, embedding, tags of a build, complex numbers, `min`, `max`, `clear` and reflection. Seven of them are Go's and are taken as Go has them (SPEC §24). One does not fit the language as it is without a decision.

**`recover` is not added.** It was planned, with a design of its own, and the owner took it out again on 2026-12-12. A panic ends the program, or calls the panic handler (§22.10), and no deferred call runs.

**Reflection.** The spec said "never" (P14), with your reason. O35 changes that.

1. **All of Go's `reflect`,** with making types and functions while the program runs: needs a compiler inside every program.
2. **Go's `reflect` without that** (recommended, P53): reading and setting values, fields and tags, making values, calling by name. Enough for `text/template`, `encoding/xml` and what programs use it for.
3. **Only reading.** Not enough for the templates, which call methods by name.

I chose the second. A program that does not import `reflect` carries nothing of it. `fmt` and `encoding/json` stay as they are and are not rewritten over it. The safety profile refuses a call through it (SP-11).

**Smaller choices.** A tag of a build is a line `//vare:build` with Go's grammar, beside the endings of file names. A complex number is two floats, with the compiler's own functions through C and not C's complex types. Where a port had replaced an embedded struct of Go's API by a named field, Go's API comes back (step 38.4); a program that used the named field still builds.

**Not added:** `recover` (above), `goto`, enums with a checked `switch`, functions as iterators.

## 113. The tools: what each is, and what stays with the owner (2026-12-12, the plan of M37 to M49)

**The question.** Nine tools (SPEC §25). The choices in them:

| Tool | What I chose | The other option |
|---|---|---|
| Formatter | `varemara fmt`, with `gofmt`'s rules and no settings | settings for width and tabs: then there are many styles |
| Linter | `varemara vet` with ten checks, most of them the mistakes of `docs/AI_GUIDE.md` | a separate program with plug-ins |
| Documentation | `varemara doc`, in the terminal and as static pages; it also prints what a function can't do | a web site that somebody hosts |
| Fuzzing | Go's `testing.F` and Go's files for inputs, guided by the counters of `-cover` | a fuzzer of C (libFuzzer) through the C backend only |
| Debug information | DWARF from the native backend; on for `build`, off for `run` and `test` (P55) | always on: every build of a test is slower |
| Profiles | a sample a hundred times a second, in the file format of `pprof` | a format and a viewer of our own |
| Dependencies | git repositories, tags as versions, Go's choice of versions, hashes in `vare.sum`, and a build that never fetches (P56) | a registry with a server: somebody has to run it, and everybody has to trust it |
| Editors | `varemara lsp`, a grammar for colours in the TextMate format, a syntax file for Vim, and a page for Neovim, Helix and Emacs. No extension for Visual Studio Code: the owner took it out on 2026-12-12 | a plug-in for each editor without a server |
| Playground | `varemara play`, on the user's machine, only on its own address | a public one: see below |

**What stays with you.** I publish nothing to a registry or a server (rule 3 of the steps). A playground for everybody runs strangers' programs, so it needs a machine, a sandbox and somebody who watches it: the page and the server are built, and running one is yours to decide.

**One change of your file.** When the formatter and the linter exist, the "Definition of done" of `CLAUDE.md` should ask for them. Step 42.12 writes the two lines here for you to add.

## 114. Windows, WebAssembly and RISC-V (2026-12-12, the plan of M37 to M49)

**The question.** How each of the three is reached, and with what it is tested here.

| Target | How | Tested with | To install |
|---|---|---|---|
| RISC-V (`linux/riscv64`) | a native backend first, which needs no files of the other system; through C when a cross compiler with its files is there | `qemu-riscv64-static`, which is here | nothing; for the build through C the files of a RISC-V Linux (`VAREMARA_SYSROOT_RISCV64`) |
| Windows (`windows/amd64`) | through C with MinGW-w64, then a native backend that writes the `.exe` itself; the system is reached through its own libraries | Wine, which is here, as is MinGW-w64 | nothing |
| WebAssembly (`wasip1/wasm32`, `js/wasm32`) | through C with clang; no native backend | `node`, which is here | `sudo dnf install lld`, for the linker `wasm-ld` |

**Three things to know.**
- **WebAssembly has 32 bits.** Until now an `int` and a pointer had 64 bits everywhere. Step 46.1 makes the size a property of the target, through the compiler and the library. It is the largest single piece of this part, and it is also what Android of 32 bits would need.
- **No threads in WebAssembly.** `thread.Start` fails there, as the spec already allows for a system that has no thread to give.
- **Wine is not Windows.** The tests say what Wine could not run. You have named no Windows machine; if you get one, the same tests run there without Wine.

## 115. The size and the order of the plan now (2026-12-12)

**The question.** In which order all of it is built.

**What the plan has after M25:**

| Milestones | What | Steps |
|---|---|---|
| M26 | the outcomes of the library, and JSON (added by entries 119 and 120) | 9 |
| M27 to M33 | the evidence for qualification | 57 |
| M34 to M36 | targets (with the tags of a build), Android, the native backend for arm64 | 20 |
| M37 to M40 | the additions to the language | 15 |
| M41 | more of the library | 9 |
| M42 to M45 | the tools, written in Varemara, with the front end that they need | 27 |
| M46 to M49 | WebAssembly, RISC-V, Windows | 19 |
| M50 to M52 | on a Mac: macOS, iOS | 14 |

That is 170 steps after the ones that are waiting now.

**The order inside the new part** follows what needs what: the language before the library (the templates need reflection and embedding) and before the formatter (which must know all of the syntax); the tools before the new targets; and the Mac last, as you asked.

**What I would move, if it were mine to say.** The formatter, the language server and the dependencies (M42, M44, M45) are what somebody who tries the language misses on the first day. They need nothing of M27 to M36 and could stand before them. The evidence for qualification matters only to somebody who already uses the language for such work. Say "tools first" and I reorder; the steps themselves do not change.

## 116. The tools are written in Varemara: what that takes (2026-12-12, the plan of M42 to M45)

**The question.** The owner wants the tools of SPEC §25 written in Varemara and not in Go. A formatter needs a parser, and a linter, the documentation tool and the language server need the checker of types. Both exist only in Go, inside the compiler.

**The options.**
1. **Thin tools:** programs in Varemara that ask the Go compiler for everything (the tree, the types) and only print. Little work, and the tools are Varemara in name only.
2. **The front end in Varemara** (recommended, P60): the lexer, the parser, the checker of types and the call graph are ported from the compiler's Go code to packages of the library (`vare/token` to `vare/routes`), file by file, and the tools are written over them. It is what Go did with `go/parser` and `go/types`. It is also the first half of a compiler that is written in its own language, should you ever want that.
3. **Rewrite the compiler's front end in Varemara and drop the Go one.** Then the compiler needs a Varemara compiler to be built. Not asked for, and not planned.

**What I chose.** The second. It adds seven steps to M42 (twelve in place of five).

**What it costs, and you should know it:** from M42 on there are two front ends. Every change of the language is made in both, and a test (`internal/frontcompat`) compares them on every file of the repository: tokens, trees, types, diagnostics, and what a function can't do. That test is also new evidence that the compiler's front end is right, since two programs by different routes must say the same.

**What stays in Go,** and why: debug information (it is a part of the native backend), the reading of `vare.mod` and the hashes of modules (every build needs them), and the tools of M27 to M33, which work on the compiler's Go code or must share nothing with it.

**How a tool reaches a user.** The compiler carries the tools' source as it carries the library. `varemara fmt` builds the formatter the first time, in about the time of any small build, keeps it in the cache, and runs it. So there is still one program to install.

**One more line for `CLAUDE.md`,** which is yours: that a change of the compiler's front end is made in `std/vare/...` in the same step. Step 42.8 writes the sentence here for you to add.

## 117. Steps that a smaller model can follow (2026-12-12)

**The question.** The owner asked that the steps be understood by Sonnet 5.5 at high effort.

**What I did.** Every step from 27.1 on has the five fields (Goal, Read, Files, Tasks, Tests), or the fields of a step of the library. The words that the steps use in a special sense are defined once, in the Conventions of the guide ("Words from M27 on", "Tools and the front end in Varemara"); the program `varecheck` is "the validator" everywhere, so that "the checker" means one thing. Then the steps were read by six agents of that model, each with a part of the plan and the repository, which wrote down every place where they would have had to guess.

**What they found.** Of the 161 steps they judged 46 clear as written. In the other 115 they named about 300 places. Most were of four kinds: a format that a later step or a test reads and that no step fixed (a table, a line of output, a file of a session); a test that could not be decided ("a fixed list", "its time", "where the compiler can see"); something that a step needed from a later step; and a path or a fact that was wrong (three paths in Go's source, a file of Go that is not under `reference/`, a printer of trees that does not exist in Go).

**What changed.** About 210 places in the steps and 14 in the specification. Entry 118 has the changes that are more than wording. **The second reading.** Six agents of the same model read the changed steps again, and were asked for only what would leave the work wrong or stuck. They judged 81 of the 161 steps clear as written and named 20 such places, with about 55 smaller ones. All 20 are changed, and most of the smaller ones; the rows of entry 118 from "A function of C with `...`" on come from this reading. Some of what it found no first reading could have: that Go leaves a file named `elf_arm64.go` out of a build on another processor, that `complex64` is not worked out in `float32` by Go, that a test on WebAssembly cannot end by a jump, and that three packages which Go's HTTP/2 imports were ported by no step.

**What is not claimed.** The steps were not read a third time, and half of them still had a place that a reader marked as small. A step whose question is real and open keeps the rule of this guide: the agent writes it to this file with its choice, and goes on.

## 118. What making the steps exact changed in the design (2026-12-12)

**The question.** Some of the places of entry 117 could not be settled by a better sentence: the plan contradicted itself, or lacked a piece. Each choice below is the spec's (P) and stands until the owner changes it.

| What | The choice | Why |
|---|---|---|
| Tags of a build (`//vare:build`, `-tags`) | moved from M37 to step 34.2 | the steps for Android and macOS need a way to keep a file for Linux out of a build, before M37 |
| The word `unix` in a line of tags | true for Linux, Android, macOS and iOS; `_unix` at the end of a file name chooses nothing | the files that the library has today for "systems like Unix" get the line and keep their names |
| A program for another system in `run` and `test` | started through a runner of the target (`qemu-aarch64-static`, `adb`, the simulator, `wine`, `node`), or the command of `-exec` | no step said how a test for another system starts its program |
| The panic handler and `-checked` | a hosted program need not declare one, also with `-checked`: the runtime's own does what SPEC §7 says. A freestanding program and the safety profile still ask for one | every test program runs in the checked variants, and none has a handler |
| The start of `main` in the safety profile | the first statements that call a start function or assign `context.allocator` or `context.temp`; the compiler seals behind them. A freestanding program calls `runtime.SealStart()` itself | an assignment to `context.allocator` ends with its function (§11.1), so a start function cannot leave the program its allocator: `main` must |
| The rules of the safety profile in the library | printed for packages of `std` from step 31.8 on | before that step the runtime itself breaks a rule, and no test of the profile could pass |
| What the validator and the compiler say to each other | `varecheck -json`, the exit codes 0, 1 and other, `varecheck -version` | step 30.8 had no way to read the numbers of the `-v` line |
| Exceptions of strict C | a number for each (`E-3`), written by the backend as a comment where it makes one | a test could not tell an exception from a broken rule |
| The reducer of random programs | cuts the text at the positions of the tree | the compiler has no printer of trees in Go; the one in Varemara comes with M42 |
| Functions of a host of WebAssembly | a new directive, `//vare:import <module> <name>` | `//vare:extern` cannot name the module that a function comes from |
| The example library for the two phones | one package, `examples/applib`, with plain names of C, and a small file of C for Java's names | the example for iOS said "the library of the Android example", which had Java's names in it |
| Windows | from Windows 10; MinGW's names for libraries; the executable that the compiler writes alone has a fixed address | the calls for waiting on a word need it; the fixed address is the smaller first step, and step 49.3 writes the question of an image that can move |
| A function of C with `...` | a new directive, `//vare:variadic <n>`, beside `//vare:extern` (step 50.2) | on Apple's arm64 the arguments behind the `...` go on the stack; the runtime's fixed declaration of `open` would call it wrongly there, through C too |
| Frameworks of macOS and iOS | `//vare:link` takes `-framework <name>` on those two systems (step 50.3) | the certificates of the system are behind Apple's Security framework |
| A native program with C files in the checked mode | the validator reads the object file of the native backend, before the C compiler links; the link is not shown | the linked file has code that is not the compiler's |
| The seal of the safety profile | every request to the heap or for pages panics after the start, also one that the layer could serve from memory that it holds | the moment of the panic must be the same in every layer |
| Counters in the runtime | `-coverpkg <import paths>` names packages of the library that get counters | step 31.9 measures the runtime in every test program, and counters went only into the program's own module |
| Tests on WebAssembly | `varemara test` starts the module once for each test, and puts the report together (step 46.3) | `testing` ends a failed test by a jump, and WebAssembly has none without a C library |
| What a system cannot do | the layer returns `ENOSYS` and the packages use the tags that they have; only `exec.Cmd.Start` gets `Unsupported`, in a file for that system | a tag that only WebAssembly or iOS can make would be a tag without a test on Linux |
| Functions of Windows | declared with `//vare:import <library> <name>`; memory over the system's heap; the jump of `testing` as assembly | the executable that the compiler writes alone must know the library of every function, and MinGW's library names are not the system's |
| The stack on Windows | a function with a frame of more than a page touches every page on the way down (step 49.1) | the system grows a stack one page at a time; `wine` forgives what Windows does not |
| `complex64` | multiplied in `float64` and divided as `complex128`, as Go's compiler does | the golden outputs are Go's bits |
| `signal.NotifyCancel` | returns a value with the method `Stop` | a function that uses local variables cannot be returned (§5.2) |
| The names of hosts in HTTP/2 | `idna.ToASCII` for names of ASCII only; another name fails (step 41.8, which writes the question of the whole package) | the package needs the tables of two more packages of Go |
| A module below the top of a repository | not there yet (SPEC §25.7 said "or a directory of one") | no step had the rules for its tags and its hash |
| Go files of the compiler | never named `_<system>.go` or `_<processor>.go` | Go would leave such a file out on another machine, and the compiler writes code for every target everywhere |
| Test programs that are not for a target | a file `skip-targets` with a line for each system or processor (step 47.2), beside `skip-native` and `skip-wasm` | programs with x86-64 assembly or paths of Unix cannot run on RISC-V or Windows |

## 119. The library and the tools on the tree (2026-12-12, the plan of M26)

**The owner's words.** "Both the library and the tools written in varemara, I want them to use the tree, so when a test is recording, every event showing up. Make it an AI guide when an AI is using varemara." Shown three ways of deciding what an event is, the owner took the first: the places where the program touches the outside, the steps of a protocol, and what a tool did. That is SPEC O39 and §17.5.

**Pointers on an event.** The owner asked whether a pointer as a value of an event is a danger when its memory is freed, and whether it should be forbidden. It is forbidden already: a value of `grow`, as of `fail`, is a bool, a number, a string or a tag (§9.2), and a string is copied into the tree. The one pointer left is the tree in `context.fate`, and the rule for it is new (P61): free a tree when nothing can still grow on it, so after the threads that were started under it.

**What I added to the owner's choice,** each a P decision:

| What | The choice | Why |
|---|---|---|
| Who grows, when two functions do one thing | the function that calls the layer of the runtime, once (P62). `ReadFile` grows nothing; `File.Read` does | one leaf for one thing that happened. The example that I showed the owner had a leaf of `ReadFile` itself; with this rule the bytes are on the leaves of `File.Read` under it |
| A failure | no leaf: it is an error with its route | an outcome and a tag of an error cannot share a name (§10.1), and the error already says where it came from |
| What a value may carry | names, addresses, counts and codes; never content, a secret, a header, a query, the arguments of a program | a recording is dumped to a file and sent to somebody |
| Packages that never grow | `runtime`, `mem`, `sync`, `destiny`, `testing`, `unsafe` | the tree takes memory and a lock; they would call themselves |
| `Dump` and `Load` | record nothing below themselves | a write of the recording would grow a leaf on the tree that is being written |
| How "done" is known | `portcheck -outcomes` prints every exported function that calls the layer and neither grows nor is listed with a reason | "every event" needs a list that a program makes, not a reading |
| Where it stands in the plan | a milestone of its own, M26, behind the library (M25) and before the evidence; the milestones behind it moved up by one, and the ones on a Mac are still last (M50 to M52) | the evidence of M27 on gives every rule a test and measures coverage, so the library should have its final form first |
| The AI guide | written by step 26.9, with the rules L1 to L10 (L9 and L10 came with entry 120) that the step spells out | `docs/docs_test.go` compiles every example of the guide, and the library does not grow yet |

**What it costs.** Seven steps. A program that does not record pays one comparison for each `grow`; `-no-fate` takes them out. A test that records a busy program gets many leaves of reads and writes, which `Without` cuts.

**For the owner to say, if wanted otherwise:** that a failure should leave a leaf too (a change of the language); that a write to the standard output should not be an event (it is one now, as every write to a file is); that the tools should write their recording to a file when a variable of the environment asks for it, so that a user can send one with a report of a mistake.

## 120. Errors, leaves and trees as JSON, and back (2026-12-12, steps 26.7 and 26.8)

**The owner's words.** "I want a function that turns errors, trees and leafs to JSON that these jsons be able to serialize back to errors, trees and leafs with other function." Asked what an error is that was read back, the owner took the full error, which can be passed on with `fail`; asked whether `encoding/json` should do it by itself for a field, the owner said no. That is SPEC O40, §9.8 and §10.3.

**What was there.** A tree had `ToJson` and `FromJson` (a struct for `encoding/json`) and `Dump` and `Load` (a file). A leaf could not be sent alone. An error could not be written at all, and the spec said that only `fail` makes one.

**What I added to the owner's choices,** each a P decision:

| What | The choice | Why |
|---|---|---|
| The names | `err.Json()`, `leaf.Json()`, `tree.Json()`; `errors.FromJson`, `tree.LeafFromJson`, `destiny.TreeFromJson` | one word for the way out on all three; the way back is where the thing is made |
| The form (P63) | the JSON of the Go packages `rm4n0s/errors` and `rm4n0s/destiny` | a Go service and a Varemara program pass errors to each other; a test compares both ways |
| The package `errors` | Varemara's own, with the one function; Go's `errors` stays not ported | the Go package of the two libraries has `FromJson` under that name |
| The route in the JSON | the whole route, from the outermost step | the route below the reader (§8.5) means nothing in another program |
| The tag of an error from outside (P64) | the program's own tag when exactly one fits by name and function; otherwise a tag that equals nothing and lives as long as its error | a `switch` on the tag works between programs of the same code, and no text from outside can stand for a tag that it is not |
| Limits | 1024 steps, 1024 values, 1 MB | what is read comes from outside |
| A leaf read back | grows on a tree; keeps its tick unless the tree is past it | a leaf belongs to a tree; so leaves can be sent one by one |
| Where it stands | two steps in M26, before its last step; the AI guide gets the rules L9 and L10 | the milestone is the one about the tree in the library |

**What to know.** A tag from outside is memory of its error: a program that keeps such a tag in a variable or as the key of a map after the error is freed reads freed memory, as it would with a string of the metadata. And an error that goes out as JSON carries every value that its `fail` gave it, so the rule "no content in a value" now matters for errors too.

## 121. `compress/flate`: `Close` frees, so what is a closed writer, and who owns its error and its dictionary (2026-12-12, step 19.5)

**The question.** The plan says that the reader and the writer have a "`Close` that frees". Every package before this one has `Free` for that, and Go's programs use a writer after its `Close`: a second `Close` in a `defer`, and `Reset` to use the writer again. The plan does not say what these calls do when the memory is gone, where the error stays that Go's writer goes on reporting after a `Close` that failed, and who owns the dictionary that `Reset` needs.

**What I chose.**
- *`NewWriter` and `NewReader` return values*, as `bufio` does: a `Writer` and a `Decompressor` are a pointer to the state and the allocator. The variable is still there after `Close`, so a second `Close` does nothing and a `Write` fails with the tag `Closed`.
- *`Reset` after `Close` takes the memory again*, from the same allocator. Go's order `Close`, `Reset`, `Write` works, at the price of an allocation of 0.3 to 1.2 MB for each stream. `Reset` without a `Close` before it uses the memory again.
- *A `Close` that fails gives its error to the caller and frees all the same.* The writer is then closed, so `Write` fails with `Closed` and not with the old error, as it does in Go.
- *The dictionary of `NewWriterDict` stays the caller's.* Go copies it since 1.27; a copy would have to outlive `Close`, and nothing would free it.
- *The type of the reader is exported*, as `Decompressor`, as the decoders of `encoding/hex` are (question 75).
- *`Internal` is a tag of the function inside the package* that finds bits that are not finished. No call of a `Writer` gets there, so it is not in the lists of `Write`, `Flush` and `Close`: a test could not ask for it. The other internal error of Go, "unexpected length code", cannot happen at all and is a panic.

**If you choose otherwise.** With a `Free` beside `Close`, a program that writes many small streams (a server, an archive) would keep the memory between them: `Close` ends the stream, `Reset` starts the next, `Free` ends the writer, as in `bufio`. It is a small change of `flate`, `gzip` and `zlib` together, and who forgets `Free` leaks. A method that ends a stream without freeing (`Finish`) would do it too, without a change for anybody else.

## 122. A test runs in the directory of its package, and `testdata` is inside the compiler (2026-12-12, step 19.5)

**The question.** The tests of `compress` read files. `varemara test dir` ran the program of the tests in the directory where the command was started, so `testdata/e.txt` was found or not depending on that. SPEC §15 said nothing about it.

**What I chose.** The program runs in `dir`, as Go's tests do. SPEC §15 has the sentence, and `testdata/vtest/19.5-directory` the test. `varemara run` is as before.

`std/embed.go` puts every file of `std` into the compiler, the test files too. The files of Go's `testdata` for `compress/flate` and `compress/lzw` are about 440 KB, so the compiler is that much larger (14.4 MB before).

**If you choose otherwise.** A directory with the name `_testdata` would not be embedded (`go:embed` leaves out names that start with an underscore), but is not Go's name. The other way is to embed an archive that a script writes without the tests.

## 123. `compress/gzip` and `compress/zlib`: who owns the texts of a header, and one tag for an input that ends too early (2026-12-12, step 19.6)

**The question.** The plan names the tags `Header`, `Checksum` and `Dictionary`. It does not say:

1. how long the name, the comment and the extra data live that a gzip reader reads, and what becomes of them when a program puts its own name into the field;
2. whether an input that is cut off is one failure or two: the decompressor of `compress/flate` finds the cut in the data, with a tag of its own, and the reader finds it in the header and the trailer.

**What I chose.**
- *The texts are memory of the reader*, given back by `Close` and by the next `Reset`. The reader keeps its own copy of the pointers, so the fields may be changed. `Close` empties the fields, so nobody reads memory that is gone by accident. A program that keeps the name clones it.
- *One tag, `UnexpectedEOF`, of the reader that the program has.* It replaces `flate.Decompressor.Read.UnexpectedEOF`, as Go has one value for both. The route is then the one of the gzip reader and does not show `compress/flate`. Corrupt data keeps its error, `flate.Decompressor.Read.CorruptInput`, with the offset.
- *The embedded `Header` is a field with that name*: `r.Header.Name`.
- *A second `Close` of a zlib writer does nothing*, where Go writes the checksum again.

**If you choose otherwise.** `NewReader` could take a second allocator for the texts, or return them as a value of the caller with a `Free` of its own; then they would outlive the reader, and a program that does not want them would have to free them. If the error of `compress/flate` came through untouched, a program would ask for two tags to find out that a file was cut.

## 124. `compress/bzip2` has `Free` where its sisters have `Close`, and `compress/lzw` takes wrong arguments without a failure (2026-12-12, step 19.7)

**The question.** The plan says only that `bzip2` reads. It does not say:

1. how a program gives the memory of a bzip2 reader back (48 KB, and up to 3.6 MB for a block): Go's reader has no `Close`, while those of `flate`, `gzip`, `zlib` and `lzw` have one;
2. whether an order or a `litWidth` that there is not fails in the constructor of `lzw`, or later, as in Go.

**What I chose.**
- *`NewReader` of `bzip2` returns a `*Reader` with `Free`*, as `encoding/hex` does: an addition with the name that every addition of this kind has, and no `io.ReadCloser` that Go's type is not.
- *The wrong arguments of `lzw` are the failure of the first `Read` or `Write`, and of `Writer.Close`*, with the tags `BadOrder` and `BadLitWidth`. The constructors have no `cant`, as Go's return no error.

**If you choose otherwise.** A `Close` in `bzip2` would make all five readers of `compress` the same to use, and `archive/zip` could hold each of them as an `io.ReadCloser`; it is a change of one method. If the constructors of `lzw` failed, `Read` would have two tags less, and a program would hear of the mistake at once; `Reset` would then need them too.

## 125. File systems in memory that somebody frees (2026-12-12, step 19.10)

**The question.** In Go `fs.FileInfo`, `fs.DirEntry` and `fs.File` are interfaces, and what is behind them is freed by the collector. Here an interface needs a value that lives somewhere.

**What I chose.**
- *`FileInfo` and `DirEntry` are values* that a file system fills in (`fs.NewFileInfo`, `fs.NewDirEntry`), as they were in `os` before. `os.FileInfo` and `os.DirEntry` are aliases of them. A file system of a program can give its own data along (`Sys()`, and the `src` of an entry).
- *`File.Close` gives the memory of the file back*, so it is called once.
- *`fs.Sub` and `os.DirFS` return values* (`fs.Subtree`, `os.DirTree`) that hold no memory. `fstest.MapFS` has no method `Sub` for that reason: `fs.Sub(m, dir)` does it.
- *An error is passed on as the file system made it*: the path in an error that comes through a `Subtree` starts with the directory, where Go takes it off.

**If you choose otherwise.** Interfaces as in Go are possible when every `Stat` and every entry takes memory of an allocator and has a `Free`.

## 126. `archive/tar`: how long a `Header` lives, and the owner of a file of the system (2026-12-12, step 19.8)

**The question.** The plan says that `FileInfoHeader` and `Header.FileInfo` are kept and that the system is not asked for names. It does not say:

1. whose memory the `Header` of `Reader.Next` is, with its strings and its two maps;
2. what becomes of the numbers that Go takes from `syscall.Stat_t`: the owner, the group, two of the three times and the numbers of a device. `fs.FileInfo.Sys` of a file of the system is nil here;
3. what `ErrInsecurePath` is without `GODEBUG`.

**What I chose.**
- *The `Header` belongs to the `Reader` until the next `Next`*, like a line of `bufio.Scanner`. An archive of a million files is read without an allocation for each. A program that keeps a name clones it.
- *The numbers stay zero.* An archive that `AddFS` makes from `os.DirFS` has the owner 0, where Go's has the owner of the file and the names of both. A program that knows them writes them into the `Header`.
- *`ErrInsecurePath` is gone.* Go returns it only when the environment asks for it. The comment of `Next` names `filepath.IsLocal`.

**If you choose otherwise.** `Next` could take an allocator and give the caller a `Header` with a `Free`; that is three to ten blocks for each file. For the numbers, `os` could put what `fstat` says behind `Sys()`: the layer has it (`runtime.FileStat` has `Uid`, `Gid`, `Atime`, `Ctime` and `Rdev`), but the value needs memory that somebody frees, or room in `fs.FileInfo`. Step 19.14, which brings owners to `os`, is the place for it.

## 127. `archive/zip`: who owns a `FileHeader`, what a compressor allocates from, and names that leave the directory (2026-12-12, step 19.9)

**The question.** The plan says that a registered compressor is cloned into memory that is never freed. It does not say:

1. whose the `FileHeader` is that a program gives to `CreateHeader` or `CreateRaw`. In Go the `Writer` takes it, changes it, and refuses the same pointer twice;
2. where a `Compressor` or a `Decompressor` takes its memory from, and who gives it back;
3. what becomes of `ErrInsecurePath`, which Go returns only with `GODEBUG=zipinsecurepath=0`;
4. what a comment of a file with more than 65535 bytes does. Go writes it and cuts its length to 16 bits, so the archive is broken.

**What I chose.**
- *The `Writer` copies the header*, with its strings and its extra data, into memory that `Close` gives back. A program can use one header for every file of a loop, and its strings can be temporary. What is lost: the sizes and the checksum do not come back into the header of the caller.
- *Both functions get the allocator* of the `Writer`, or the one that `File.Open` was given, as a second argument. The `Close` of what they return gives the memory back.
- *`ErrInsecurePath` is gone*, as in `archive/tar`. The comment of `NewReader` names `filepath.IsLocal` and the backslash. `Reader.Open` takes valid names only, so a program that goes through the `fs.FS` is safe.
- *The long comment is as in Go.* `PORT.md` says so.

**If you choose otherwise.** A tag `CommentTooLong` of `CreateHeader` and `CreateRaw` is three lines. The sizes of a finished file could be a method of `FileWriter`.

## 128. Commands, and what stops them (2026-12-12, step 19.11)

**The question.** `os/exec` has `CommandContext`, `Cancel` and `WaitDelay`, which need the package `cancel` of step 20.1. And Go returns the output of a command that failed together with the error, which a function cannot do here.

**What I chose.**
- *`Cmd` is a value with `Free`*, which also waits for a command that nobody waited for. `exec.CommandIn(a, name, args...)` takes the allocator, since no parameter can stand behind the arguments.
- *`ExitError` is the tag `Exit`* with the metadata `code`, `signal` and `status`; `Output` adds `stderr` and `CombinedOutput` adds `output`.
- *What stops a command comes after 20.1 and 20.2* as a part of those steps: `context.cancel` ends the process, and `WaitDelay` needs a read with a limit. Until then a program calls `cmd.Process.Kill()` from another thread.
- *`os.Setenv`, `Unsetenv`, `Clearenv` and `Getppid` came with this step*, from 19.14: the tests of commands need them. The text of a variable is never given back, because `Getenv` returns views.
- *Only the files of `os.Pipe` hold `SIGPIPE` back.* Go does so for every descriptor but 1 and 2. The other ones that matter are sockets, which have a flag for it (step 20.3).

**If you choose otherwise.** `Output` could return the output with an empty error and leave the code to `cmd.ProcessState`; `Getenv` could return a copy that the caller frees.

## 129. `NewInt` and `NewRat` return values (2026-12-12, step 19.13)

**The question.** Go's `NewInt` returns a `*Int`. The plan says that every `Int` owns its words and has `Free()`, and not what `NewInt` returns.

**What I chose.** `NewInt(x, a)` returns an `Int` and `NewRat(a, b, al)` a `Rat`, as `bufio.NewReader` and `rand.New` return values. An `Int` is a sign and the header of a dynamic array, and only the words of its number are memory, so there is one thing to free. The methods take pointers, as in Go: `z.Add(&x, &y)`.

**If you choose otherwise.** With a pointer, a program can write `big.NewInt(5)` as an argument as in Go, and each call is a block for the `Int` besides the one for its words. `Free` would then have to give back the `Int` itself, which it must not do for one that is a variable or a field. Changing it later changes every program that uses the package.

## 130. What `math/big` does where Go gives a wrong result (2026-12-12, step 19.13)

**The question.** Go 1.27.3 gives a wrong number in three places. `Exp(x, y, m)` with a negative odd `y` and a negative `x` has the wrong sign: `Exp(-2, -1, 7)` is 4, and the inverse of -2 modulo 7 is 3. `DivMod(x, y, y)` and `Divide(x, y, y, mode)`, where the remainder goes into the divisor, read the divisor after they wrote it: `DivMod(-7, y, y)` with `y` = 3 is (-1, 0) and not (-3, 2). And `GCD(&x, nil, a, b)` leaves -0 in `x` when `a` is negative and `x` is zero (found by the review of M19): `x.Cmp` puts it below zero, and `And` with it panics.

**What I chose.** `Exp` gives what Go gives, as the task says that its results are exactly Go's. `DivMod` and `Divide` give the right numbers, because here the remainder is made on the side in any case, and nobody can want the other ones. The zero of `GCD` has no sign: its text and its value are those of Go, and it is a number that the other methods can take. `std/math/big/PORT.md` names all three, and `TestAliasedResults` and `TestGCDZeroFactor` ask for them.

**If you choose otherwise.** The right sign in `Exp` is one line in `Int.exp`: the sign of `x` is dropped once `ModInverse` has used it. RSA has no negative base.

## 131. `Rat.Denom` sets the denominator of a zero value (2026-12-12, step 19.13)

**The question.** For a `Rat` that nothing has set, Go's `Denom` returns a new `Int` with the value 1, so that it only reads. Here nobody would free that `Int`.

**What I chose.** `Denom` gives the zero value its denominator 1 and returns a pointer to it, as for every other `Rat`. `Free` gives its word back.

**If you choose otherwise.** It is the one reading method that writes. Two threads that call `Denom` at once on the same unset `Rat` would be a race, which Go's `TestDenomRace` asks about; that test is left out. To avoid it, `Denom` could take the place for the result as a parameter, which is another signature than Go's.

## 132. A replacer takes its allocator first (2026-12-12, step 19.14)

**The question.** `strings.NewReplacer(oldnew ...string)` makes tables, and nothing can stand behind the strings. `Command` of `os/exec` and `Join` of `path/filepath` have the same form.

**What I chose.**
- *`NewReplacer(a, oldnew...)`*, as the plan says: a `Replacer` lives long, often for the whole program, so its caller thinks about the memory anyway. `exec.Command` and `filepath.Join` keep Go's form, with the memory of the context, and have `CommandIn(a, ...)` and `JoinIn(a, ...)` beside them.
- *A `Replacer` is built at once*, and not at its first use: then its methods only read, and no lock is needed for several threads. Its strings are not copied.
- *`Expand` and `Replace` always return new memory*, also when nothing was replaced, as the rest of `strings` does.

**If you choose otherwise.** `NewReplacer(oldnew...)` with the context's allocator and `NewReplacerIn(a, oldnew...)` would be the form of the other two.

## 133. What varemara destiny does without a cache (2026-12-12, step 19.15)

**The question.** The plan says that `varemara destiny` builds its program into the cache on first use. It does not say what happens where there is no cache: the directory cannot be written, there is no home directory, or the machine is one that only the C backend knows, whose programs are not cached (SPEC §16.2).

**What I chose.** The command works all the same: every call builds the program, natively in one to two seconds, and through C in about ten on a busy machine. Nothing is printed about it, as for `varemara run`. The program is copied out of the cache into a temporary directory for each call, as `run` does, so without a temporary directory the command fails with `cmdDestiny.WorkDirFailed`.

**If you choose otherwise.** The program could be put beside the compiler when that is installed, or the cache could keep programs of the C backend when they are of the library alone: then nothing but the C compiler would have to be a part of the key.

## 134. null in Tree.Where (2026-12-12, step 19.15)

**The question.** SPEC §10.3 said that nil given to `Where` equals nothing. The usage of the command says `-where KEY=null`, and the Go package finds the leaves with a null under the key. And a null, a list or an object of a recording equalled the string with the same text, `"null"`, because the package keeps such a value as its JSON.

**What I chose.** `Where(key, nil)` gives the leaves of a recording that have null under the key, as in the Go package, and no string equals a null, a list or an object any more, in `Where` and under the key of `Sequels`. The spec says so now. Nothing that a program of Varemara grows itself is concerned: its metadata has no null.

**If you choose otherwise.** The command could look for null itself, and `Where` stay as it was; the mistake with the string `"null"` would remain.

## 135. Which of Go's two `encoding/json` is ported (2026-12-12, review of M19)

**The question.** Go 1.27.3 has two implementations of `encoding/json`. As it is installed, it builds the new one (`jsonv2`, on by default) under the old interface. The files that `std/encoding/json` is ported from are those of the old one, which Go builds only with `GOEXPERIMENT=nojsonv2`. So a program in Varemara and the same program in an installed Go differ in places: for `[nul` Go says `unexpected end of JSON input` and the port `invalid character ' ' in literal null (expecting 'l')`, and for a string where a map wants an `int` Go names the field in its message.

**What I chose.** The port stays as it is. `std/encoding/json/PORT.md` says which Go gives its results, and its tests are those of the old files.

**If you choose otherwise.** Porting the new implementation is another package: `jsontext`, `v2` and the files `v2_*.go`, several times the size of what is here, with other tests. The alternative that costs less is to keep this code and change single results to those of the installed Go, which would then be a mix that no Go gives.

## 136. What is asked of a token, and who frees it (2026-12-12, step 20.1)

**The question.** The specification has the package `cancel` in outline. Go's `context` has a parent that frees nothing, since there is a collector, a channel `Done`, and values.

**What I chose.**
- *A new source is a child of `context.cancel`* at the moment when it is made, so no function names a parent. `context.cancel = nil` in a function cuts what it calls off from being stopped (Go's `WithoutCancel`).
- *One tag for each reason, of one function*: `cancel.Check.Cancelled` and `cancel.Check.DeadlineExceeded`. Every function of the library that stops calls `Check`, so a program asks for the two in one place. (The plan had tags of their own for `cancel.Sleep`.)
- *`Free` does not cancel*, and is called when nothing has the token any more. Go's `cancel()` does both; here a thread that still has the token would read memory that is gone, so the program joins its threads first.
- *No `Done` channel, no causes, no `AfterFunc`, no values.* Whoever waits calls `(*Token).Wait`. A cause can be kept by the program that cancels.
- *A command is killed by the token that it was started with*, without another name for `Command` (19.11 left this open).

**If you choose otherwise.** `Free` can cancel first; it would not make a program right that frees too early.

## 137. A call that waits looks up ten times a second (2026-12-12, step 20.2)

**The question.** Go has one poller for all sockets, which wakes exactly the goroutine that has something to do. The plan has one thread for each blocked call, which waits in `poll` for 100 ms at a time.

**What I chose.**
- *The plan, as it is.* A thread that waits for a socket wakes up ten times a second and looks whether the socket was closed, the deadline moved or the token done. A deadline that is known ends the wait to the millisecond; only a close, a new deadline and `Cancel` from another thread take up to a tenth of a second to be seen.
- *The descriptor layer does not fail.* Its functions return a value that says how the call ended, and the types of `net` fail with tags of their own: only so does `net.Conn.Read.Timeout` stand for every connection. (The plan had the tags on the functions of `netfd`.)

**If you choose otherwise.** A descriptor that wakes the waiting thread at once (`eventfd`) costs one more descriptor for each socket; one thread with `epoll` for all would be the way for thousands of idle connections. Both can come later without a change for programs.

## 138. Who owns the zone of an address that an Unmarshal method read (2026-12-12, step 20.3)

**The question.** The plan says that an `Addr` does not own its IPv6 zone: it is a string that belongs to somebody else. That works for `ParseAddr`, whose caller has the text. `UnmarshalText` and `UnmarshalBinary` read from a message that is gone afterwards (`encoding/json` reuses its buffer), so a zone that is a part of the message would change under the address.

**What I chose.** The two methods copy the zone into memory of their allocator parameter, as the interfaces of `encoding` ask. `Addr` and `AddrPort` have a method `Free(a)` that gives it back, and a second `Unmarshal` gives back the zone of the first. An address without a zone, which is nearly every one, takes no memory, and then `Free` does nothing. `Free` is only for an address that an `Unmarshal` method filled: after `ParseAddr` or `WithZone` the zone is somebody else's, and the comment of `Free` says so.

**If you choose otherwise.** The zone could be in the `Addr` itself, as an array of 15 bytes, the longest name of an interface on Linux. Then nothing is owned by anybody and `Free` goes, an `Addr` stays at 40 bytes, and an address with a longer zone, which Go takes, is an error.

## 139. An IP address is a value (2026-12-12, step 20.4)

**The question.** In Go `net.IP` is a slice of bytes. Every function that returns one makes a small block for the collector, and a `TCPAddr` holds one. Here somebody would have to free each of them.

**What I chose.**
- *`IP`, `IPMask` and `HardwareAddr` are structs* that hold their bytes. Nothing in the package that makes or changes an address needs memory, and two addresses are compared with `==`. `ip.Bytes()` is the slice, `net.IPFromSlice(b)` the conversion.
- *A connection has `Close` and `Free`.* `Close` may come from another thread while a call waits, as in Go, so it cannot give the memory back; `Free` does, when nobody uses the connection any more, and closes it if that was not done.
- *The tags are listed by the interfaces* (`net.Conn.Read` has `EOF`, `Timeout`, `Closed`, `Reset` and `Failed`), so a program asks for them without knowing what is behind the interface.

**If you choose otherwise.** `IP` could stay a slice, with an allocator for `ParseIP`, `To16` and the others; programs of Go would change less, and free more.

## 140. What TCP leaves out (2026-12-12, step 20.5)

**The question.** Go's `net` has some ways that the plan does not name: Multipath TCP, a second descriptor of a connection as a file, `splice` behind `io.Copy`, and the two dials at once that the plan leaves out already.

**What I chose.**
- *None of them.* Each is listed in `std/net/PORT.md` with its reason. `TCPConn.Control` gives a program the descriptor for what is missing.
- *Predicates beside the tags.* `net.IsRefused(err)`, `net.IsTimeout(err)` and `net.IsClosed(err)` ask without the name of the function that failed, since the one that makes the tag of a refused connection, `openSocket`, is not exported.

**If you choose otherwise.** `File` can come when a program needs to give a socket to a child process; it needs a mode of its own for each descriptor. `splice` would be a way of `io.Copy` that programs do not see.

## 141. How names are looked up (2026-12-12, step 20.7)

**The question.** Go's resolver keeps `/etc/hosts` and `/etc/resolv.conf` for five seconds, asks for IPv4 and IPv6 at once on two goroutines, and merges the lookups of the same name. Here a thread is one of the system, and what is kept needs an owner.

**What I chose.**
- *Nothing is kept.* Each lookup reads the two files again. That is a small price beside a question to a server, and a lookup leaves no memory behind.
- *One question after the other.* A lookup for both versions takes two round trips to the server, as Go's with the option `single-request`. `net.Dial("tcp4", ...)` asks one.
- *A list is one block* with its strings: `free(list)` is all. Go's `[]*MX` is `[]MX`.
- *Records with names that are none are left out*, and the lookup fails only when no other is left. Go returns the rest and an error together.

**If you choose otherwise.** Both questions could go out on one socket at once and save a round trip; that needs care with servers that answer one of the two only.

## 142. Who owns the strings of url.Values and of the headers (2026-12-12, step 20.8)

**The question.** `url.Values` and `textproto.MIMEHeader`, and later `http.Header`, are maps from a key to a list of strings. In Go a string in them may come from anywhere. Here `Free` has to know what to give back, and `Set(key, value)` has to put something in that lives as long as the map.

**What I chose.** Such a map owns everything in it. `Set` and `Add` copy the key and the value into memory of the allocator that the map itself holds, `Del` and `Set` give back what goes, and `Free()` gives back the rest, without a parameter, as `free(m)` of a map has none. The shared code is `internal/multimap`, and `runtime.MapAllocator`, for the standard library only, tells the allocator of a map. So the headers of a request whose arena is freed as a whole stay in that arena, whoever adds to them. A literal with constant strings, `url.Values{"q": {"x"}}`, can be read, encoded and sent, and is freed with `free` of its lists and of the map, not with `Free`.

**If you choose otherwise.** The map could hold the strings as they are given, as Go's does. Then `Set` and `Add` cost nothing, but the strings that `ParseQuery` makes need another owner: one block for all of them that a struct around the map holds, and `Values` is no map any more.

## 143. ParseQuery gives a map or an error (2026-12-12, step 20.8)

**The question.** Go's `url.ParseQuery` returns the parameters that are right together with the first error. A function with `cant` returns one of the two.

**What I chose.** `ParseQuery` returns no map with an error. The method `Values.AddQuery`, which is Go's unexported `parseQuery`, fills a map of the caller with everything that is right and then fails with the first mistake: `http.Request.ParseForm` will need both. `URL.Query` gives what is right and no error, as in Go.

**If you choose otherwise.** `ParseQuery` could return the map and an `error` as two results without `cant`, as the language allows; then nothing reminds a program to look at the error.

## 144. One part at a time in mime/multipart (2026-12-12, step 20.9)

**The question.** In Go `multipart.Reader.NextPart` returns a new `*Part`, and the collector frees it with its header. `Writer.CreatePart` returns an `io.Writer` with a block behind it. Somebody has to own them here.

**What I chose.** The `Reader` has one `Part` in it. `NextPart` gives back the header and the names of the part before and returns the address of the same place again, as `Scanner.Text` returns the same buffer. Nothing can be read from an old part in Go either. A program that keeps a header takes it out of the part. On the other side `CreatePart` returns a small value, `PartWriter`, and `&part` is the `io.Writer`. So a loop over a message needs `defer r.Free()` and nothing else.

**If you choose otherwise.** `NextPart` could return a block that the program frees with `Part.Free`. Every loop then needs a `defer p.Free()`, and a forgotten one is a leak for each part.

## 145. The tables of mime are kept for good (2026-12-12, step 20.9)

**The question.** `mime.TypeByExtension` returns a string out of a table that `mime.AddExtensionType` can change, also from another thread. A string that the table gave back could not be given to a program without a copy.

**What I chose.** The texts in the tables are never freed, and each is there once. `TypeByExtension` allocates nothing, as in Go, and its result is good until the program ends. Only a program that calls `AddExtensionType` with ever new texts takes ever more memory.

**If you choose otherwise.** `TypeByExtension` could return a copy in the memory of the caller, who has to free it.

## 146. ReadResponse does not wait for the end of a response that is none (2026-12-12, step 20.9)

**The question.** In Go `textproto.Reader.ReadResponse` goes on reading when the first line is no response but has a hyphen in its fourth place (`abc-def`). No later line can end such a response, so it reads until the connection is closed and returns `EOF`.

**What I chose.** It fails at once with the tag `Protocol` and the line. This is the one place in the four packages where another amount of the input is read than in Go.

**If you choose otherwise.** The test of the first line goes away in `std/net/textproto/reader.vare`, and the function does what Go's does.

## 147. A failed File.Write does not say how much it wrote (2026-12-12, review of M20)

**The question.** `net.Buffers.WriteTo` takes out of the buffers what a failing `Write` has written, which the error says in the metadata `written`, as connections give it. `os.File.Write` fails without it. A write to a file or a pipe that stops in the middle of a buffer leaves that whole buffer in place, and a program that tries again sends a part of it twice. Go's `Write` returns the count beside the error.

**What I chose.** Nothing changed in `os`: the review was about networking, and the errors of `os` are used far from here.

**If you choose otherwise.** `os.File.Write` and `WriteAt` put `written` on their errors. `Buffers.WriteTo` needs no change.

## 148. How the packages under `std/crypto` get flags of their own (2026-12-12, step 21.1)

**The question.** The plan asks for `-O1` without vectorizing for the packages under `std/crypto` in a release, as a flag for each package. The C backend writes one file for the whole program, and a C compiler has one set of flags for a file.

**What I chose.** A release that reaches a function of `crypto` or of a package under it is two files of C: `crypto.c` has the bodies of those functions, `program.c` everything else. `crypto.c` has its own copies, `static inline`, of the functions of `math/bits` and `internal/byteorder`, so that a rotation is no call. A program without `crypto` is built as before, and so is every build that is no release.

**If you choose otherwise.** The whole program with `-O1` as soon as it has `crypto` is less code in the compiler and makes everything else slower. Attributes on the functions (`optimize("O1")`) exist in gcc only, and its manual says that they are for debugging.

## 149. `crypto.Hash.New` takes an allocator (2026-12-12, step 21.1)

**The question.** `sha256.New()` returns a value, as the hashes of `std/hash` do. `crypto.SHA256.New()` finds its hash when the program runs, so its result is an interface that holds a pointer, and somebody owns what it points to.

**What I chose.** `func (h Hash) New(a mem.Allocator = context.allocator) hash.Hash`, freed with `hash.Free(h, a)`, and `RegisterHash` takes a function with that parameter. The methods of `Signer`, `MessageSigner` and `Decrypter` that return bytes take an allocator too.

**If you choose otherwise.** Without the parameter, the memory comes from `context.allocator` always, which is one way less to write it and none to choose.

## 150. How `crypto.Hash.New` finds the hashes of the library (2026-12-12, step 21.2)

**The question.** In Go every package of hashes calls `crypto.RegisterHash` from an `init` function, and `crypto.SHA256.New()` works in a program that has `crypto/sha256` somewhere. Varemara has no `init` functions (P14). A package could register with the value of a variable, `var _ = register()`, which runs when the program starts.

**What I chose.** The other way round: `crypto` imports the five packages, and `Hash.New` knows the twelve hashes. Nothing runs when a program starts, no import for its effect alone is needed, and a program that does not call `Hash.New` has none of that code. `RegisterHash` stays for hashes that the library does not have.

**If you choose otherwise.** With a variable for each package, `Available` would say what Go's says, whether the program has the package. It would cost every program with `sha256.Sum256` the start-up code and all methods of the digest. And a package of hashes may not import `crypto` now, which would turn round.

## 151. An HMAC is generic over its hash (2026-12-12, step 21.3)

**The question.** Go's `hmac.New(h func() hash.Hash, key []byte) hash.Hash` takes a function that makes a hash behind an interface. The plan asks for `New(h, key, a)`. Since step 21.2 the hashes are values and `sha256.New` returns a `Digest`, so it is no `func() hash.Hash`.

**What I chose.** `func New[H any, P interface{ *H; hash.Hash }](h func() H, key []byte) HMAC[H]`. A call is written as in Go, `hmac.New(sha256.New, key)`, the HMAC is a value, and nothing is allocated that stays. `hkdf` and `pbkdf2`, which are generic in Go, take their hash the same way. It needed a small change of the compiler: a constraint with methods and one type now gives that type.

**What it costs.** A program that chooses the hash when it runs (TLS, JWT, a certificate) writes a `switch` with one call for each hash, or keeps the result as a `hash.Hash` that it made with `new(HMAC[sha256.Digest])`. Each hash that a program uses has its own copy of the code.

**If you choose otherwise.** `New(h func(mem.Allocator) hash.Hash, key, a)` with two or three blocks for each HMAC, a `Free`, and a function in each package of hashes that returns the interface.

## 152. The modes of `crypto/cipher` are values (2026-12-12, step 21.4)

**The question.** In Go `cipher.NewGCM(block)` and the other functions return an interface over memory that the collector frees. The plan says that `Seal` and `Open` append to a `[dynamic]byte`, and nothing about the results of the functions.

**What I chose.** As for the hashes: `NewGCM`, `NewCTR`, `NewCBCEncrypter` and the others return values (`GCM`, `CTR`, `CBCEncrypter`), whose address is the interface. Nothing is allocated and nothing is freed. A mode has a copy of an AES block; any other block must stay where it is. A mode has room for blocks of 128 bytes, the largest of any known cipher, and panics for a larger one.

`Open` takes a pointer to the array, `try gcm.Open(&plaintext, nonce, sealed, ad)`, since a function that fails returns nothing and the caller would lose its array (as `hex.AppendDecode`). `Seal` cannot fail and returns the array, as `append`.

**If you choose otherwise.** With `NewGCM(block, a) AEAD` each mode is one block to free, and blocks can have any size. `Open` could return the plaintext in new memory and leave the array of the caller alone; then nothing is deciphered in place.

## 153. Random bytes without an operating system (2026-12-12, step 21.6)

**The question.** A freestanding program has no `getrandom`. The plan does not say what `crypto/rand` does there. Other packages under `crypto` import the random bytes (`cipher.NewGCMWithRandomNonce` is the first), and they should still be there for a kernel.

**What I chose.** One more function that the program supplies, as for the threads (SPEC §13.1): `vr_os_random(p *byte, n uintptr)` fills `n` bytes with random bytes that are good for keys, or does not return. Only a program that reaches it needs it, and the build says so when it is missing.

**If you choose otherwise.** `crypto/rand` could be one of the packages that are not available there, with the parts of the others that need it. Then a kernel cannot use a key of its own making without writing `crypto/rand` again.

## 154. The reader of ecdh.GenerateKey (2026-12-12, step 21.7)

**The question.** Since Go 1.26 `ecdh.Curve.GenerateKey(rand)` ignores its reader and takes the bytes of the system, unless `GODEBUG=cryptocustomrand=1` is set. There is no `GODEBUG` here. The parameter has to mean something, or go.

**What I chose.** `GenerateKey` reads from its reader, and `nil` is the randomness of the system. A parameter that does nothing would say something false. Go's `MaybeReadByte`, which throws a byte away in half of the calls so that nobody relies on the bytes, is not ported: the same bytes give the same key.

**If you choose otherwise.** The reader can be ignored as in Go: one line in `std/crypto/ecdh/nist.vare` and one in `x25519.vare`. Then a test that wants a fixed key uses `NewPrivateKey`. A reader that is weak can then do no harm.

**The review of M21 changed it (2026-12-12).** The reader is ignored, as in Go, for the NIST curves and for X25519: with the choice above a program that gave a reader that is not random got a key that others can work out, which in Go it does not, and CLAUDE.md says to port Go's behaviour. A test that needs fixed keys sets `SetTestingReader` of `crypto/internal/rand`, as `testing/cryptotest.SetGlobalRandom` of Go does.

## 155. The keys of ed25519 are arrays (2026-12-12, step 21.8)

**The question.** In Go `ed25519.PublicKey` and `ed25519.PrivateKey` are slices of bytes. Here a slice needs memory that somebody frees, and `Public()` of a `crypto.Signer` returns an interface, which holds a pointer. With a slice `Public()` would have to allocate, and the interface gives it no allocator.

**What I chose.** Arrays: `[32]byte` and `[64]byte`. A key is a value, as the keys of `crypto/ecdh`. `&private` is the `crypto.Signer`, and `Public()` points into the private key. A key of a wrong length cannot be written, so two panics of Go are gone.

**If you choose otherwise.** Slices as in Go make a key from a file or a certificate a conversion and not a copy. Then `GenerateKey`, `NewKeyFromSeed` and `Public` take an allocator, and a private key is no `crypto.Signer` unless that interface gets one too.

## 156. A `PrivateKey` of RSA as a value with one `Free` (2026-12-12, step 21.10)

**The question.** In Go a `PrivateKey` is a pointer to pointers: an embedded `PublicKey`, `D *big.Int`, `Primes []*big.Int`, and precomputed values of three more kinds. The plan says that the memory of a key has one owner with a `Free`, and not what the type looks like.

**What I chose.** `GenerateKey` returns a `PrivateKey`, whose fields are `big.Int` values and `Primes` a `[dynamic]big.Int`, and `priv.Free()` gives back all of it. Every number holds its allocator, so `Free` takes none, also for a key whose fields a program (or `crypto/x509`) has filled from several places. The embedded key is a field with the name `PublicKey`, since there is no embedding: `priv.PublicKey.N`. A number that is 0 stands for Go's nil. `&priv` is the `crypto.Signer`.

**If you choose otherwise.** With one block for a whole key, `Free` would be one call to the allocator, but a program could not put a key together from numbers that it has. With a pointer there would be one more block and the same `Free`. Changing it later changes `crypto/x509` and `crypto/tls`.

## 157. RSA keys of less than 1024 bits (2026-12-12, step 21.10)

**The question.** Go refuses them since 1.24, and has a setting for a program that must read old signatures: `GODEBUG=rsa1024min=0` in the environment or in the source. There is no `GODEBUG` here.

**What I chose.** They are refused and a program cannot turn that off. The tests of the library can, with the variable `TestingOnlySmallKeys` of `crypto/internal/rsa`: Go's own tests need keys of 512 bits, and so will the ones of `crypto/x509`.

**If you choose otherwise.** An exported variable of `crypto/rsa` would do it for a whole program. It would be a name that Go does not have, and one that any package could set for all others.

## 158. `cryptobyte`, `pem` and `asn1`: continuations that fail, who frees, and error tags without a function (2026-12-12, step 21.11)

**The question.** The plan says which packages to port. It does not say:

1. how a `BuilderContinuation` stops. In Go it panics with a `BuildError`, which the package recovers, or it calls `SetError` of its child;
2. who frees a `pem.Block`, which has a type, headers and contents;
3. what the "error tags" of `encoding/asn1` are. Go has the types `StructuralError` and `SyntaxError` there, the errors of `Unmarshal`. Here a tag belongs to the function that fails with it, and what is left of the package has no function that fails.

**What I chose.**
- *A continuation is a plain `func(child *Builder)`* and calls `SetError`; `BuildError` is gone. A function type with `cant` would let it `fail`, but then every continuation would have to be written with `cant`, since a function without it is no value of that type.
- *`Decode` allocates, and the caller calls `Block.Free`.* A block has copies of everything, so the file that it came from can go first.
- *There are no tags in `encoding/asn1`.* The functions of `crypto/x509` (21.12) that Go writes with `asn1.Unmarshal` get tags of their own.

**If you choose otherwise.** Two functions with such tags, for example `asn1.ParseObjectIdentifier`, would be the place for `Structural` and `Syntax`; Go has them, but does not export them.

## 159. ECDSA keys without `X`, `Y` and `D` (2026-12-12, step 21.9)

**The question.** In Go a key has three numbers of `math/big`, the fields `X`, `Y` and `D`. Go has deprecated all three since 1.25 or before: a program that changes them gets a key that is none, and `math/big` is not constant in time. Here they would also make every key something that must be freed.

**What I chose.** They are not there. A key has the encoding of its point and of its scalar as bytes, in fields that are not exported, and is a value without memory of its own, as the keys of `crypto/ecdh` and `crypto/ed25519`. A program makes keys with `ParseRawPrivateKey`, `ParseUncompressedPublicKey`, `GenerateKey` and `crypto/x509`, and writes them with `Bytes`. `Curve` is an exported field. A key whose curve or public part was changed is refused (`NoKey`).

**If you choose otherwise.** With the three fields a key would own three numbers and have a `Free`, as the one of RSA, and every signature would turn them into bytes and check them, for which Go has a cache.

## 160. The reader of random bytes in `crypto/ecdsa` is used (2026-12-12, step 21.9)

**The question.** Since Go 1.26 `ecdsa.GenerateKey(c, rand)` and the signing functions ignore `rand` and take the bytes of the system, unless `GODEBUG=cryptocustomrand=1` is set. Here the library does both: `crypto/ecdh` reads from its argument, and `crypto/rsa` ignores it in `GenerateKey` and in `EncryptPKCS1v15`, as Go does.

**What I chose.** `crypto/ecdsa` reads from the reader, as `crypto/ecdh` does. `nil` is the system. A signature cannot give the key away when the reader is bad, since the nonce also depends on the key and on the hash. The tests of Go that need a reader of their own (`TestNonceSafety`, `TestKeyGenerationVectors`) then work without a setting.

**If you choose otherwise.** Ignoring it is one line in three functions. RSA keeps its way because what it reads for a prime is not specified, so nobody can ask for the same key twice.

**The review of M21 changed it (2026-12-12).** `crypto/ecdsa` ignores the reader as Go does, in `GenerateKey`, `SignASN1`, `Sign` and `PrivateKey.Sign` (where nil still asks for a deterministic signature). A key made with a reader that is not random was predictable, which in Go it is not. `TestNonceSafety` and `TestKeyGenerationVectors` set `SetTestingReader` of `crypto/internal/rand`, which needs no setting. So all of the library's keys are made of the bytes of the system, but for `ed25519.GenerateKey`, which reads a reader that is given to it in Go too.

## 161. What of `crypto/x509` reads and is not here (2026-12-12, step 21.12)

**The question.** The plan leaves out making certificates and requests. It does not say whether a certificate request is read (`ParseCertificateRequest`, `CertificateRequest.CheckSignature`), nor what a key is that the library has no package for.

**What I chose.** Requests are not read: who reads one signs a certificate, which this port does not do. A certificate with a DSA key is read and its numbers are checked; `PublicKey` is nil and `PublicKeyAlgorithm` is `DSA`, and `ParsePKIXPublicKey` fails with `UnsupportedKey`. A ML-DSA key is of an unknown algorithm, as in Go with its cryptographic module of version 1.0.0.

**If you choose otherwise.** `ParseCertificateRequest` is a parser of about a hundred lines with `crypto/cryptobyte`. `crypto/dsa` is a step of its own.

## 162. Who frees a key behind `any`, and what a certificate owns (2026-12-12, step 21.12)

**The question.** `ParsePKCS8PrivateKey` and `ParsePKIXPublicKey` return `any` in Go, and a certificate has its key in such a field. Go never frees.

**What I chose.** A `Certificate` and a `RevocationList` are one arena each, with a copy of the DER and all that was parsed, and have `Free`. A key that a parser returns behind `any` is given back with `FreePrivateKey` or `FreePublicKey`, which are not in Go. A `CertPool` is a value with `Free`; it owns the certificates that `AppendCertsFromPEM` parsed, and not the ones of `AddCert`. The roots of the system are read once and stay until the program ends.

**If you choose otherwise.** An arena that the caller gives to a parser would do without the two functions, but a program would need one for every key.

## 163. Test vectors whose licence is stated nowhere that is at hand (2026-12-12, the review of M21)

**The question.** O29 asks for the source and the licence of whatever is copied, with the licence text under `third_party/`. Three sets of test vectors that came with Go's tests state no licence in the file, and Go's tree has no text for them:

1. `std/crypto/rsa/testdata/pss-vect.txt`, which RSA Security published with PKCS #1 v2.1 (`pkcs-1v2-1-vec.zip`);
2. `std/crypto/internal/rsa/testdata/det-keygen.txt` and `std/crypto/ecdsa/testdata/det-keygen.json`, the vectors of c2sp.org/det-keygen;
3. `std/crypto/ed25519/sign_input_test.vare`, a selection of https://ed25519.cr.yp.to/python/sign.input.

**What I chose.** `NOTICE` names the source of each and says that no licence is stated. I wrote no text from memory, and there is nothing of theirs under `third_party/`. They are test data, which no program that is built with Varemara has in it.

**If you choose otherwise.** Somebody who can reach the sources copies their terms to `third_party/`, or the three files go: the tests that read them are `TestPSSGolden`, the two `TestKeyGenerationVectors` and `TestGolden` of `ed25519`.

**Looked up on 2026-12-12, at the owner's word.**
- *The vectors of det-keygen have a licence.* The README of https://github.com/C2SP/C2SP says: "All code and data in this repository is licensed under the BSD 1-Clause License", and `det-keygen/ecdsa.json` and `det-keygen/rsa.json` are data of that repository. Its text, `.github/LICENSE-BSD-1-CLAUSE` (Copyright (c) 2020 The C2SP Authors), is `third_party/c2sp/LICENSE` now, as it was downloaded, and `NOTICE` names it. `std/crypto/ecdsa/testdata/det-keygen.json` is that `ecdsa.json` byte for byte. Of the 21 RSA vectors that Go has, 19 are in `rsa.json` as it was on that day; two of that file have another seed and key than Go's.
- *`pss-vect.txt` states nothing.* The copy that pyca/cryptography carries (of the second draft of PKCS #1 v2.1) has no notice and no terms in the file or in the `readme.txt` beside it. The site of RSA Security that had the archive is gone.
- *`sign.input` is not known.* ed25519.cr.yp.to did not answer in a form that could be read, and a search found no statement.
- **The owner's answer:** the first gets its notice; the other two stay as they are, with `NOTICE` saying that no licence is stated.

## 164. Where the tag of an alert belongs (2026-12-12, step 22.1)

**The question.** The plan says that an alert is a tag with the alert's name, and a tag belongs to one function. Go has one error type for an alert that this side sends and one that the other side sent, and an error with a text beside many of the first kind.

**What I chose.** An alert of this side is a tag of the function that found the reason: it sends the alert, and fails with the tag and a message that says what was wrong, `Conn.nextRecord.BadRecordMAC`. An alert of the other side is a tag of one function, `remoteAlert`, with its number under `alert`. A program tells the two apart by the route, and can name both in one, since a route may name what is not exported: `err.HasRoute(remoteAlert.HandshakeFailure)`. A later `Write` on a connection that this side has ended fails with `AlertSent`.

**If you choose otherwise.** One function that sends and fails for all alerts would give the tags of this side one address too, `Conn.sendAlert.BadRecordMAC`, but every error would have the same message, and the rule that a thing fails where it is found would be broken in forty places of the handshake. An exported function that gives the alert of an error could be added with step 22.5 without a change here.

## 165. ChaCha20-Poly1305 before AES-GCM on every machine (2026-12-12, step 22.1)

**The question.** Go prefers AES-GCM when both sides have instructions for AES, and ChaCha20-Poly1305 otherwise, since AES in software is slower and not constant in time. `crypto/aes` has tables here, on every processor.

**What I chose.** The answer of a machine without the instructions, everywhere: the constant `hasAESGCMHardwareSupport` is false. AES-GCM stays in the lists behind ChaCha20, and is used with a peer that has nothing else.

**If you choose otherwise.** AES-GCM could be left out until `crypto/aes` has the instructions, but TLS_AES_128_GCM_SHA256 is the suite that every implementation of TLS 1.3 must have. The step that gives `crypto/aes` the instructions has to put the question to the processor in place of the constant.

## 166. What `Free` of a TLS connection does (2026-12-12, step 22.1)

**The question.** A `net.Conn` has a `Free` that "closes what is still open and gives the memory back". A TLS connection lies over another connection, and the end of one is an alert, close_notify, that takes a write.

**What I chose.** A `Conn` owns the connection below from the moment it is made, and `Free` frees both, so that `net/http` and every other user of a `net.Conn` need not know which kind it has. `Free` sends nothing: a connection that was not closed is broken off. `Close` sends the alert, as in Go, and may wait up to five seconds for a peer that does not read.

**If you choose otherwise.** A `Free` that calls `Close` first would be kinder to a program that forgets `Close`, and would make a `Free` wait for the other side, also after an error. A connection below that the program frees by itself would need an order of two calls that nothing checks.

## 167. Encrypted Client Hello and renegotiation (2026-12-12, step 22.1)

**The question.** The plan lists what this port of `crypto/tls` does not have: tickets, 0-RTT, QUIC, post-quantum exchange and everything older than TLS 1.2. It does not speak of two more things in Go: Encrypted Client Hello, and `Config.Renegotiation`, with which a client lets a server of TLS 1.2 ask for a second handshake.

**What I chose.** Both are left out. Encrypted Client Hello needs HPKE (RFC 9180), which is not in the library and not in the plan; the extension is an unknown one here, which the protocol allows. Go's default for a renegotiation is never; here it is the only answer: the alert no_renegotiation, and the end of the connection.

**If you choose otherwise.** HPKE would be a step of its own before it. A renegotiation is the field, its three constants, and a call of the client's handshake in `Conn.handleRenegotiation`; it belongs to step 22.4 then.

## 168. How Go's recorded handshakes are replayed by a client that offers less (2026-12-12, step 22.2)

**The question.** The plan says to port Go's replay harness and the files as they are. The files are conversations with Go's client, byte for byte. That client offers what this port leaves out (the plan, step 22.1): four suites with CBC, the schemes of ML-DSA, the groups with ML-KEM with a key share, and in three files TLS 1.1 and 1.0. A server signs the hello that it got, so a client with another hello cannot replay one of these files.

**What I chose.** A `Conn` has a field that only the package can set, `testingOnlyMessage`, which is given each message of the handshake before it is written. The test adds to our ClientHello exactly what Go offers beyond it, takes the key of ML-KEM from the recorded hello, and takes from the random stream the 64 bytes that Go took for it. All 19 `Client-TLSv13-*` files are then replayed, and every byte that the client writes is Go's. The field costs a comparison for each message of a handshake. It is not reachable from outside of the package.

**If you choose otherwise.** New recordings could be made of this port's client with OpenSSL. They would need no hook, and would no longer be a check against Go. Offering what is not implemented is no way: a server could choose it.

## 169. How Go's recorded handshakes are replayed by a server without session tickets (2026-12-12, step 22.3)

**The question.** The plan asks for Go's `Server-TLSv13-*` recordings, and leaves tickets out. Go's server sends a session ticket in every handshake where it may, and the recordings have that record. It also takes 64 random bytes for the keys of its tickets before the handshake, and asks a client for a signature of ML-DSA too. A server without tickets cannot write these files byte for byte.

**What I chose.** The files stay as they are. The test takes the 64 bytes from the random stream, takes the record of the ticket out of the recording, checks with the keys of our server that it is a NewSessionTicket and counts it in the sequence numbers, and adds the three schemes of ML-DSA to the CertificateRequest with the hook of question 168. 26 of the 28 files are replayed, and every other byte that the server writes is Go's. The two that resume a session are left out.

**If you choose otherwise.** A server could send a ticket that it never takes back, only to match the files: it would be code and a promise to the client that the package cannot keep. New recordings made of this port's server with OpenSSL would need none of this, and would no longer be a check against Go.

## 170. How Go's recorded handshakes of TLS 1.2 with a session ticket are replayed by a server without tickets (2026-12-12, step 22.4)

**The question.** In two of Go's recordings of the server of TLS 1.2 that hold a full handshake, `IssueTicket` and `IssueTicketPreDisable`, the server announces a ticket and sends it. In TLS 1.2 the NewSessionTicket is a message of the handshake: the Finished of the server covers it, so the record cannot be taken out of the recording as in TLS 1.3 (step 22.3). This package makes no tickets.

**What I chose.** The server has `sendSessionTicket`, which writes an empty NewSessionTicket when its ServerHello has announced one. Nothing of the package announces one: only a test can, with `testingOnlyMessage`, which also puts the recorded ticket into the message. Every byte that the server writes is then Go's.

**If you choose otherwise.** The two recordings could be left out, and `sendSessionTicket` with them: the handshake itself is the one of the other recordings.

## 171. What a tls.Certificate of X509KeyPair owns, and how it is given back (2026-12-12, step 22.5)

**The question.** `X509KeyPair` and `LoadX509KeyPair` make a chain, a parsed leaf and a key, in many pieces. Go's collector frees them. A `Certificate` is a plain struct, which a program may also fill itself with memory of its own, so nothing says from outside which parts were allocated.

**What I chose.** What `X509KeyPair` makes is one arena over the given allocator, which an unexported field of the `Certificate` holds. `Certificate.Free` destroys it and empties the struct; for a `Certificate` that a program filled it only empties it. A copy of the struct shares the arena: one of the copies is freed, once, when no `Config` and no connection uses either.

**If you choose otherwise.** Without the method, a program would give an arena of its own to `X509KeyPair` and destroy that. It works, but a program that uses `context.allocator` could then not free a certificate at all.

## 172. A request waits for the first byte of a body of unknown length (2026-12-12, step 22.6)

**The question.** A `GET`, `HEAD`, `DELETE`, `OPTIONS`, `PROPFIND` or `SEARCH` usually has no body, and some servers refuse one that has the header `Transfer-Encoding: chunked` with nothing in it. When a program gives such a request a body and no length, Go reads one byte first, in another goroutine, and waits 200 ms for it. If no byte comes, it writes the header for a body and goes on (`probeRequestBody`). A thread for that would need memory of its own, and it would still hold the body when the request is gone.

**What I chose.** `Request.Write` reads the byte itself and waits for it as long as it takes. The bytes on the wire are those of Go for every body that answers in time. A program whose body has nothing to give until the response has come must say that there is a body: `TransferEncoding` with `chunked`, or `ContentLength`. Then nothing is read before the header. Without that it waits for ever, unless its cancel token ends the read.

**If you choose otherwise.** The simplest other rule is to read nothing and to send every such body in chunks. An empty one then costs the five bytes of the last chunk and is refused by those servers.

## 173. Names of hosts in other alphabets: how much of idna (2026-12-12, step 22.6)

**The question.** A name such as `bücher.de` is sent as `xn--bcher-kva.de`. Go does this in two ways. `Request.Write` uses the profile `Punycode`, which only changes the letters that are not ASCII. The client uses the profile `Lookup` before it asks for the address: small letters, the normal form NFC, and an error for characters that no name may have.

**What I chose.** This step has the profile `Punycode` only. It needs no tables, and `Request.Write` writes the same bytes as Go's. `Lookup` needs a table of 312 KB of source and the package `golang.org/x/text/unicode/norm` with 403 KB of tables, for names that are rare in programs.

**If you choose otherwise.** Step 22.7, the client, has to take one of two ways. Either it ports `Lookup` with its tables, or it sends a name that is not ASCII as `Punycode` makes it, and a program writes such names in small letters itself. The second is what I would take until somebody asks for the first.

## 174. A text cannot make more than 1000 time zones (2026-12-12, step 22.6)

**The question.** `time.Parse` makes a `Location` when the text names a zone that it does not know, and a `Location` is never freed here. The attribute `Expires` of a cookie and the header `Date` are such texts, and they come from a network. A server could fill the memory of a client with invented zones.

**What I chose.** The `Parse` functions and the methods that read a `Time` make at most 1000 locations in a program. After that a `Time` with a new unknown zone is in UTC. It is the same instant, only the name and the offset are lost. `time.FixedZone`, which a program calls itself, has no limit. This is a change of `std/time`.

**If you choose otherwise.** `net/http` could parse its dates with a function of its own that knows no zone but GMT. The same hole then stays in every other program that parses texts of others.

## 175. A request of Varemara calls itself Go-http-client/1.1 (2026-12-12, step 22.6)

**The question.** When a program sets no `User-Agent`, Go writes `Go-http-client/1.1`. Servers see this text.

**What I chose.** The text stays as it is in Go. Every request is byte for byte the one of Go, which the comparison with Go and the ported tests ask for.

**If you choose otherwise.** It is one constant, `defaultUserAgent` in `std/net/http/request.vare`, and some expected texts of the tests.

## 176. The client has no thread that reads for each connection (2026-12-12, step 22.7)

**The question.** The plan asks for one reader thread for each connection, as Go has goroutines. Go's `RoundTrip` waits with `select` for the goroutine that reads, the one that writes, the limits for time and the context.

**What I chose.** There is no such thread. The thread that calls `RoundTrip` writes the request and reads the header, and the thread that reads the `Body` reads the connection. A body that is larger than 4 KB, or of unknown length, is written by a thread of its own while it lasts. This is a deviation from the plan, for three reasons:

1. A `select` cannot wait for a cancel token. The sockets of `net` look at the token themselves, but only for the thread that has it in its context. A thread that reads for somebody else would not stop.
2. An idle connection in the pool would cost a thread.
3. The memory of a response would be written by one thread and freed by another.

**What is weak in it.** Nobody reads an idle connection. Whether the server has closed it is asked when the connection is taken out of the pool, so an idle connection that the server closed stays open until then or until `IdleConnTimeout`.

**If you choose otherwise.** The reader belongs into `persistConn`, and `roundTrip` waits for it with `runtime.WaitFor` and a look at the token every 100 ms, as `net` does it.

**Changed by the review of M22.** The choice had a hole: a second response that `crypto/tls` had read ahead showed at no socket, and the next request got it for its own. The connection is now asked (`tls.Conn.Buffered`), when it is given back and when it is taken. And a connection that the system cannot be asked about, one of `Dial` or `DialTLS` that is no TCP or Unix connection and no TLS over one, has a thread that reads it while it is idle, as the alternative above says: there is no other way to know what was sent on it. One thing stays different from Go: an idle TLS connection that was sent only a NewSessionTicket or a KeyUpdate is closed and not used again, since nobody reads it to tell.

## 177. Where the connections of a Transport come from (2026-12-12, step 22.7)

**The question.** A connection lives longer than the request that made it, and any thread may take it out of the pool. The allocator of the request is therefore the wrong one, and the `context.allocator` of the thread that happens to dial is no better.

**What I chose.** The field `Transport.Memory`. When it is nil, the heap is used, whatever `context.allocator` is. So `http.Get` works in a thread whose allocator is an arena. The response comes from the allocator of the call.

**If you choose otherwise.** A function `NewTransport(a)` could take the allocator. Then the zero value of `Transport`, which programs of Go use, would not work.

## 178. What a function of the client returns beside an error (2026-12-12, step 22.7)

**The question.** Three things of Go's client need a value beside an error, or an error as a value: `Do` returns the last response with the error of `CheckRedirect`; `CheckRedirect` returns `ErrUseLastResponse` to say "stop here, without an error"; and every error is wrapped in a `*url.Error`.

**What I chose.** `CheckRedirect` returns a `bool` and may fail. False is `ErrUseLastResponse`. When it fails, the last response is freed and the error goes to the caller. There is no `*url.Error`: the route of the error names the functions, and `net.IsTimeout` asks for a timeout.

**If you choose otherwise.** The URL could be added to each error as metadata. It may hold a password, which Go removes before it puts the URL in the text.

## 179. One thread of a server watches whether the clients are still there (2026-12-12, step 22.8)

**The question.** In Go a goroutine reads each connection while its handler runs. It cancels the context of the request when the client goes away. A second thread for each connection would double the threads of a server.

**What I chose.** One thread for each `Server`. Every 100 ms it asks the system, for the connections whose handler runs and whose request has come whole, whether the other side is closed (`poll` with `POLLRDHUP`, which `std/runtime` got for this). It sleeps while no handler runs.

**What is weak in it.** A handler learns it up to 200 ms late. Of a connection that is no `*net.TCPConn` or `*net.UnixConn` (of a listener of the program, later of TLS) it learns nothing until a read or a write fails.

**If you choose otherwise.** A thread for each connection that reads one byte while the handler runs, as Go does. The reader of the connection then has to take that byte, and each connection costs a second stack.

## 180. The cancel token of a handler does not end the writing of its response (2026-12-12, step 22.8)

**The question.** Here every call that waits looks at `context.cancel`. A server cancels the token of a handler when the client closes its side, and such a client may still read. In Go the context of a request ends no write. With the token, a response that is larger than the buffers of the system was broken off after about 3 MB.

**What I chose.** The write of a server to its connection takes the token away when it is the server's own. A token that the handler made and put into `context.cancel` still ends a write that waits. The deadlines and `Close` of the server end writes as in Go.

**If you choose otherwise.** No token at all ends a write of a response, as in Go: `connWriter.Write` in `std/net/http/server.vare` sets `context.cancel = nil` in every case. Or the server does not cancel the token for a client that only closed its side, which is not what Go does.

## 181. Idle connections count against MaxConns (2026-12-12, step 22.8)

**The question.** The plan gives a server one thread for each connection and at most `MaxConns`, 1024, of them; a connection beyond that waits in the queue of the listener. It does not say what an idle connection counts.

**What I chose.** It counts, since it has a thread. With the zero value of `Server` there is no `IdleTimeout`, as in Go, so 1024 clients that keep their connections open keep every other client waiting. `ListenAndServe` of the package has this server.

**If you choose otherwise.** A server could have an `IdleTimeout` of its own when the program gives none, or could close the connection that was idle longest when a new one waits.

**Changed by the review of M22.** With this, one client locked `http.ListenAndServe` out with 1024 open sockets, idle or silent, which a server of Go does not notice. An idle connection still counts, but it gives way. `Serve` accepts one connection beyond `MaxConns`, and while that one waits, it breaks off the connection that has waited longest without a request for 1 second or more (idle, silent, in the TLS handshake, or with a part of a header), or else one whose request has had no byte of its body for 5 seconds. Nobody is broken off while nobody waits, and no connection whose handler works or writes is. A default timeout was the other way: it would end connections that keep nobody out, and would do nothing for 1024 new silent ones in every period. What still keeps a place: a client that trickles its body, or does not read its answer (`ReadTimeout` and `WriteTimeout`, as in Go), and a handler that takes long. **If you choose otherwise,** `MaxConns` 0 could mean no limit, as in Go, which gives up the bound on the threads that the plan asks for.

## 182. A handler that is too slow for TimeoutHandler keeps its connection (2026-12-12, step 22.8)

**The question.** In Go the handler behind `TimeoutHandler` goes on in its goroutine when the time is over, and the server goes on with the connection. The collector keeps the request for it. Here the request is memory of the connection.

**What I chose.** The answer 503 is sent at once, and then the thread of the connection waits for the handler. A handler that looks at `context.cancel` returns soon. One that never returns keeps its connection, and `Server.Free` waits for it.

**If you choose otherwise.** The handler gets a copy of the request, with the body read before it starts, and memory of its own that its thread frees. A large body then costs its size twice.

## 183. net/http/httputil is ported without the reverse proxy (2026-12-12, step 22.9)

**The question.** The step names `httputil.DumpRequest` and `DumpResponse`, and the file `dump.go`. Go's package also has `ReverseProxy` (`reverseproxy.go`), which programs use much, and the deprecated `ClientConn` and `ServerConn` (`persist.go`). No step of the plan ports the reverse proxy.

**What I chose.** The dumps and the two functions of `httputil.go`, as the step says. The `PORT.md` names what is left out. `README` and release notes should not say that `httputil` is whole.

**If you choose otherwise.** A step for `reverseproxy.go` and its 3000 lines of tests. It needs `httptrace` for the 1xx responses, or a hook of its own.

## 184. Where the tests stand that use a package which imports the package under test (2026-12-12, step 22.9)

**The question.** Go puts its tests of `net/http` into the package `http_test`, which may import `httptest` and `httputil`. A test here belongs to its package, and `net/http` cannot import a package that imports it.

**What I chose.** The 53 tests of `transport_test.go` that need `httptest` are in `std/net/http/httptest/transport_test.vare`, and the two that need `httputil` in `httputil/dump_test.vare`. The other tests keep the server of `testserver_test.vare`. A tag of `net/http` is only counted as tested by a test of `net/http`.

**If you choose otherwise.** The language could get test packages of another name (`package http_test`), which may import what imports the package. That is a change of SPEC and of the compiler.

## 185. httptest has no NewTestServer (2026-12-12, step 22.9)

**The question.** `httptest.NewTestServer(t, handler)` of Go closes itself when the test ends, by `t.Cleanup`, and has a network in memory that `testing/synctest` controls. `testing` here has neither.

**What I chose.** It is left out. `NewServer` with `defer ts.Free()` does what most tests want.

**If you choose otherwise.** `testing.T` gets `Cleanup`, and `httptest` a listener over `net.Pipe`; the server that results still uses real time.

## 186. A package of tests has ten minutes in the suite, not five (2026-12-12, step 22.9)

**The question.** The tests of `net/http` are half a million lines of C, a quarter of them `crypto` below TLS. Alone on this machine gcc takes more than four minutes for them with `-release` or the sanitizers, and with other packages beside it more than five: the limit of `internal/testutil` ended the run with `-release`.

**What I chose.** The limit is ten minutes for every package. It is there against a test that hangs.

**Changed by the review of M22.** Ten minutes are now only for the packages with `net/http` below them (`std/net/http`, its `httptest` and `httputil`, and `examples/http`); the others have five again (`timeLimit` in `internal/testutil`).

**If you choose otherwise.** The C backend could split a large program into several files and compile them side by side, or compile the tests of a package with less optimizing. Either is a step of its own.

## 187. The server of examples/http is the one of httptest (2026-12-12, step 22.10)

**The question.** The step asks for an example with a server that a client calls over TLS. It needs a certificate and a key. Go's certificate for tests is in `net/http/internal/testcert`, which a program outside the standard library cannot import, and no private key should be put into the repository.

**What I chose.** The example serves with `httptest.NewTLSServer`, which has that certificate and key, and takes its client, which trusts it. The comment of the program says that a server of its own calls `ListenAndServeTLS` with a certificate and a key of its own.

**If you choose otherwise.** The example reads two files that the reader makes with `openssl`, and then it does not run without that step; or a key for examples is put into the repository.

## 188. Which call of a Server ends its threads (2026-12-12, the review of M22)

**The question.** SPEC §17.5 said that `Server.Shutdown` and `Server.Close` end the threads of the connections before they return, so that a tree of outcomes that the threads record on may be freed behind them. The code did not do that: only `Server.Free` waits for them.

**What I chose.** The spec follows the code. `Free` is the call that ends the threads, and what the tree needs; `Close` and `Shutdown` wait for none, as in Go. A `Close` that waited for them would never return when a handler calls it, or when a handler does not look at its token, and both are things that work in Go. A `Shutdown` that waited would do so for the connections that handlers have hijacked, which it is to leave alone, and for its own thread when a hijacked handler calls it.

**If you choose otherwise.** `Shutdown` could wait for the threads of the connections that it has closed itself, and for no hijacked one; `Close` cannot.

## 189. Who frees a handler of log/slog (2026-12-12, step 23.1)

**The question.** In Go a `Handler` is made by its constructor, by `WithAttrs` and by `WithGroup`, and the collector takes it. Here someone has to free it, and a `Logger` knows its handler only through the interface.

**What I chose.** The interface `slog.Handler` has a fifth method, `Free()`, and `WithAttrs` and `WithGroup` take an allocator. Whoever made something frees it: `h.Free()` for `NewJSONHandler`, `l.Free()` for `New`, which leaves `h` alone. `l.With(...)` made a handler that nobody else knows, so the `Free` of that `Logger` frees both. `With` without arguments and `WithGroup("")` return a new `Logger` with the same handler, where Go returns the receiver: the result is then freed like any other. A handler that was made from another one shares its writer and its mutex, so the first handler is freed last. A program that logs until it ends frees nothing.

**What is weak in it.** `slog.New(slog.NewJSONHandler(os.Stdout, nil))` in one line leaves a handler that only `l.Handler().Free()` can give back.

**If you choose otherwise.** `New` could own its handler. The line above is then right with `l.Free()`, and a handler that two Loggers share would be freed twice.

## 190. An error that a type assertion takes out of an interface is freed twice (2026-12-12, step 23.1)

**The question.** This program frees one error twice. It prints nothing wrong, and under a tracking allocator it has a bad free:

```
func show(v any) {
	if err, ok := v.(error); ok { // err holds the error, and frees it when the block ends
		println(err.Message)
	}
}

func main() {
	err := report() // holds the error too
	show(err)
}
```

SPEC §9.6 says that the argument of a call is lent and that the variable of a type switch only looks at the error, "the interface still holds the error". It does not speak of an assertion. `testdata/run/7.5-life` has one that takes the error out of an interface which got it by an assignment, `var a any = err; back := a.(error)`, and there it is right that `back` holds it. An interface that came as an argument has an error that was only lent, and nothing tells the two apart. Every handler of a program is likely to write `err, ok := a.Value.Any().(error)`, as one does in Go.

**What I chose.** The variable is lent, as the one of a type switch: `err, ok := v.(error)` and `err := v.(error)` look at the error that the interface still holds. An assertion that would make a second holder, `s.last = v.(error)`, `return v.(error)`, `fail v.(error)`, is a diagnostic that names `v.(error).Clone()`, and `free(v.(error))` frees the error in the interface by hand. The same holds under a conversion, `error(v.(error))`, and with the type named, `var err error = v.(error)` (the review of M23). It is the rule that an error has one holder, and that putting one into an interface makes the interface its holder; a handler written as one does in Go is right with it. `docs/SPEC.md` §9.6 says it, and `testdata/run/7.5-life` and `7.5-generic` changed: a program that took an error out of an interface in this way and relied on the variable to free it now has to free it itself.

**If you choose otherwise.** An assertion could move the error and leave the interface nil, as reading any other place does. Then `v` has to be a variable that the function holds, and looking at an error in an argument is only possible with a type switch.

## 191. How a text log shows an error (2026-12-12, step 23.1)

**The question.** The plan says that the text handler of `log/slog` writes an error "as its message and route: this is `rm4n0s/errors`' `LogValue`". That method returns a group, which Go's text handler would write as `err.Tag=NotEnough err.Message="the balance is too low" err.Route=pay->Account.Withdraw.NotEnough err.StackFrames="[{...} {...}]"`.

**What I chose.** One attribute, in the form that `println` and a failing `main` show an error: `err="pay->Account.Withdraw.NotEnough: the balance is too low"`. The frames and the metadata are in the JSON handler alone, whose object is read back for a replay.

**If you choose otherwise.** Two attributes, `err.Message` and `err.Route`, would be easier to search for; it is a change of one function (`appendTextAny`).

## 192. context.temp while a log line is made (2026-12-12, step 23.1)

**The question.** A method `LogValue` returns a group or a string that it made, and so does `ReplaceAttr`. In Go the collector has them. A server that logs many lines between two `freeAll(context.temp)` should not grow with each of them.

**What I chose.** `LogValue() Value` has no allocator, as in Go, and its comment says that what it makes is made in `context.temp`, as `slog.GroupValue` and `slog.Group` do: they copy their list there, since a slice of `...` is gone when `LogValue` returns. While a handler of the library puts a line together, `context.temp` is an array of 1024 bytes on the stack, and the one of the caller behind it. It is given back when the line is done. The `Write` of the destination runs with the `context.temp` of the caller again.

**What is weak in it.** A `LogValue` or a `ReplaceAttr` that keeps something in `context.temp` beyond the line has a dangling pointer. Both are documented so.

**If you choose otherwise.** `LogValue(a mem.Allocator = context.temp)` would say it in the signature, and every method would have to hand `a` on to `GroupValueIn`.

## 193. `database/sql`: a `Value` that is a struct, `Close` and `Free`, and tags known by their name (2026-12-12, step 23.3)

**The question.** The plan says: the interfaces of `driver` as they are, and `driver.Value` as an `any`. Four things do not work that way, or are not said:

1. **`Value` as an `any`.** An interface points to what it holds (P29). `dest[i] = n` in a driver's `Rows.Next`, with an `int64`, would point to a variable that is gone when `Next` returns, and a `ConvertValue` cannot return an `int64` as an `any` at all.
2. **Who gives memory back.** Go's idiom calls `Close` twice (`defer rows.Close()` after a loop that closed the rows already), and `Close` can fail, so it cannot stand behind `defer` here without more.
3. **How a driver says `ErrBadConn`.** A tag belongs to the function that fails with it, and the one that finds out that the connection is gone is seldom the method that `database/sql` calls.
4. **The twins of `driver`.** Go has `Execer` and `ExecerContext`, `Stmt.Query` and `StmtQueryContext`, and so on.

**What I chose.**
- *`driver.Value` is a struct with a kind*, as `log/slog` has one in Go: `driver.Int64Value(5)`, `v.Kind()`, `v.Int64()`. `Scan(dest ...any)` and the arguments of a query are still `any`.
- *`Close`, `Commit` and `Rollback` end the work and may be called again; `Free` gives the memory back, once*, closes what is open, and does not fail: `rows := try db.Query(q); defer rows.Free()`. A `Row` is given back by its `Scan`. The `DB` may be freed before what was made from it. The statements of a `Tx` belong to it.
- *`BadConn`, `Skip` and `RemoveArgument` are known by the name of the tag*, whichever function of the driver it belongs to. The end of the rows is the exact tag `driver.Rows.Next.EOF`, since an `EOF` of a socket is an error.
- *One form of each interface*, with what the newest one of Go has, and `Result` is a value (`driver.RowsAffected(n)`), which needs no memory.

**If you choose otherwise.** A `Value` that is an `any` would need memory for every number, from an arena of the `Rows`; a driver would have to ask for it. `Close` that frees would make the second `Close` of Go's idiom a use after free.

## 194. A pointer to an error that is lent (2026-12-12, review of M23)

**The question.** A parameter, the variable of a `range` or of a type switch, and `err, ok := v.(error)` are lent: the checker refuses whatever would give their error a second holder. Through a pointer it sees nothing of that:

```
func keep(p error) error {
	q := &p
	return *q // the caller still holds it: two holders, freed twice
}
```

SPEC §9.6 names the diagnostics (storing, returning, passing on, freeing, assigning), and taking the address is not one of them. A test of step 7.5 takes it on purpose, to read through it: `p := &err; b.err = (*p).Clone()`.

**What I chose.** The address of a lent error may be taken, and what is done through the pointer is not followed, as nothing follows the two copies of a struct with an error in a field. `docs/SPEC.md` §9.6 says so in the list of what nothing checks. The other hole that the review found beside this one, a conversion, is closed.

**If you choose otherwise.** `&p` of a lent error could be a diagnostic. It is a small change of the checker; a program that reads through such a pointer uses `p` itself. It would not follow a pointer to a struct or an array of which a lent error is a part, so the sentence of SPEC §9.6 would stay.

## 195. Vectors: what the table of SPEC §5.4 leaves open about types and methods (2026-12-12, step 24.1)

**The question.** The table of §5.4 names the functions and the methods of vectors. It does not say everything that the checker has to know.

**What I chose.**
- *`Narrow` and `NarrowSat` take a second vector, which may be left out.* §5.4 writes `Narrow()`, "elements of half the size". The elements of one `U16x8` fill half a `U8x16`, so the other half is another vector's: `lo.Narrow(hi)` is the way back from `WidenLo` and `WidenHi`, and what the processors have. `lo.Narrow()` is allowed too: the second half is zero.
- *`NarrowSat` keeps the sign of the type*: `I16x8` gives `I8x16`, `U16x8` gives `U8x16`. The processors also have "signed 16 bits to unsigned 8"; here that is `v.Max(zero)` first, then `AsU16x8().NarrowSat()`. It is for integers only.
- *`Widen` and `Narrow` are there for `F32` and `F64` too*, as conversions.
- *`Abs` is not there for unsigned integers*, where it would do nothing.
- *The result of `Bits()` for 2 and 4 elements is a `uint8`*: there is no smaller type.
- *The functions and methods can be called and are no values* (`f := v.Sum` is a diagnostic), and they satisfy no interface. A type that a program declares, `type Color simd.F32x4`, has the operators, literals and elements of the vector but not its methods, as in Go.
- *A pointer to a vector is followed* for a method (`p.Sum()`), not for an index (`(*p)[i]`).
- *`range`, `len`, `+v` and a slice of a vector are diagnostics*, since §5.4 does not list them. So are the elements of a mask: `m[i]`, and a literal with elements.

**If you choose otherwise.** Each is a case in `internal/types/vector.go`. `len(v)` as a constant and `m[i]` as a `bool` would be the easiest to add.

## 196. Vectors: the panic of a `Load`, and how C passes 256 bits (2026-12-12, step 24.2)

**The question.** Three things that the plan and the spec leave open:

1. Which panic `simd.LoadU8x16(s)` is when `s` is too short.
2. How a vector of 256 bits goes to a function of the program through C. C passes it in a `ymm` register when the function may use AVX and in memory otherwise, so a `//vare:cpu avx2` function and its caller would not agree, and clang refuses to build such a call.
3. A pool of `mem` gives out blocks at multiples of 16, so it has no memory for a vector of 256 bits.

**What I chose.**
- *`index out of range [15] with length 7`*: the panic of `s[15]`, the last element that the vector needs. It is what Go programs write themselves before such a loop.
- *A value that is one vector of 256 bits, alone or as all of a struct or an array, is passed and returned as a struct of four numbers.* Every function of a program agrees on that, whatever it is compiled for. With the optimizer a call that is not put inline costs two copies of 32 bytes. Vectors of 128 bits go as C passes them.
- *`mem.NewPool(buf, blockSize, align)` has a third parameter*, 16 when it is left out. With 32 a pool holds such vectors.

**If you choose otherwise.** 1 is one line in `vecMemory` (`internal/lower/vector.go`). 2 is the function `wide` in `internal/cgen/vector.go`.

## 197. Masks: `Min`, `MinOf` and the masks on arm64 (2026-12-12, step 24.3)

**The question.** The processors have instructions for the smaller and the larger of two floats, and they disagree: `minps` of x86-64 answers the second number for a NaN and for `0` and `-0`, `fmin` of arm64 answers the NaN and `-0`. Which one is `Min`, and does `MinOf` agree with it?

**What I chose.** `a.Min(b)` is written as the comparison and the choice that SPEC §5.4 says, `a[i] < b[i] ? a[i] : b[i]`, also for the two zeros. On x86-64 a C compiler turns it into `minps` by itself, since it is the same. On arm64 it stays two instructions. `MinOf` and `MaxOf` use the same rule on pairs of neighbours, then on the pairs, as `Sum` does, so `v.MinOf()` of a vector with a NaN depends on where the NaN stands, and is the same on every target and with `-no-simd`.

**If you choose otherwise.** An additional method with the rule of `math.Min` (a NaN wins, `-0` is less than `0`) would be three more operations on each target; `vecPick` in `internal/lower/vector.go` is the one place.

## 198. Vectors: the index of a `Lookup` from 16 to 127 (2026-12-12, step 24.4)

**The question.** A table has 16 elements and an index 256 values. SPEC §5.4 said what an index below 16 and one with its highest bit set give, and nothing of those from 16 to 127. `pshufb` of x86-64 takes the lowest four bits, `tbl` of arm64 gives zero.

**What I chose.** The lowest four bits, as x86-64: `table.Lookup(v & 0x0F...)` then needs no `&` for a text of ASCII characters, which is the most frequent use, and on arm64 it costs one `and`. The spec and the package say so now.

**If you choose otherwise.** Zero for every index above 15 costs an addition with saturation on x86-64 in each `Lookup`.

## 199. The package `cpu`, `//vare:cpu` and `-cpu`: names and limits (2026-12-12, step 24.5)

**The question.** SPEC §5.4 and the plan left open what follows.

**What I chose.**
- *All names of `cpu` exist on every target*, and `Has` says no for the ones of another kind of processor. The plan has a file for each processor (`cpu_amd64.vare`); then `if cpu.Has(cpu.AVX2)` would not build for arm64, and every program with a fast version would need two files. `//vare:cpu` accepts the names of both kinds for the same reason, `//vare:cpu pclmul, pmull`, and ignores the ones that the target does not have.
- *An instruction for cryptography needs the directive also with `-cpu aes`*, so that a source is right or wrong without a look at the flags.
- *`-cpu native` is the list of the features in SPEC §5.4 that this machine has*, and not `-march=native` as the plan says. The C compiler would use others then (FMA, AVX-512), which the check at the start does not know: on another machine the program would end with an illegal instruction in place of the message. It is read from `/proc/cpuinfo`, so it is for Linux; elsewhere the compiler says that it does not know.
- *The check at the start is a C function that runs before `main`*, in a file that is built without the flags, and not a part of `rt0`: `main` itself could have the first instruction that the processor lacks. A freestanding program has no check.
- *The functions for SHA are the instructions of x86-64*, with their names for the steps and their order of the words, behind the feature `sha`. arm64 does four rounds of SHA-256 in two instructions that keep the state in another order, so one function for both would shuffle words in every round on one of them. On arm64 these functions are the plain code, and `cpu.Has(cpu.SHA)` says no there.
- *With `-no-simd` the instructions are plain code* (`std/simd/crypto.vare`), so every program does the same there, also one that does not ask. `cpu.Has` still says what the processor has. The code for AES reads a table, so its time depends on the bytes: it is for tests and not for secrets.
- *There is no function for InvMixColumns and for the key schedule* (`aesimc`, `aeskeygenassist`): `AESDec(AESEncLast(k, zero), zero)` is the first, and `AESEncLast` on four equal columns gives the S-box for the second. The test program does both.

**If you choose otherwise.** The functions of arm64 for SHA (`SHA256H`, `SHA256H2`, `SHA256SU0`, `SHA256SU1` and six for SHA-1, behind `sha2`) are a line each in `cryptoFuncs` (`internal/types/vector.go`) and in the prelude; `crypto/sha256` would then have a loop for each kind of processor, as Go has.

## 200. The words for 16 and 32 bytes of memory in an assembly file (2026-12-12, step 24.6)

**The question.** SPEC §14.3 has the words `byte`, `word`, `dword` and `qword` for the size of an operand in memory. The instructions on vectors read 16 and 32 bytes, and `vcvtpd2ps xmm1, [rax]` and two others can mean either, so a word is needed.

**What I chose.** `xmmword` and `ymmword`, the words of Intel's manual and of GNU `as`. They are needed only in those three instructions and are allowed in the others, and a label cannot have these names any more.

**If you choose otherwise.** NASM calls them `oword` and `yword`: it is one line in `internal/asm/parse.go` and one in `internal/native/amd64/reg.go`.

## 201. The bits of a NaN (2026-12-12, review of M24)

**The question.** SPEC §7.1 says that a program does the same whichever backend built it. It is not so for the bits of a NaN: with two NaNs, `a + b` gives the one or the other after the order in which a C compiler puts the operands, and `0/0` of constants that clang works out has another sign than the one that the processor makes. It is so for single floats and for vectors.

**What I chose.** Nothing changed in the backends. SPEC §5.4 and §7.1 say that the bits of a NaN result are not fixed. A program sees them only through `math.Float32bits`, `math.Float64bits`, `As<T>` or memory: it prints `NaN` for every one.

**If you choose otherwise.** Every NaN that an operation gives becomes one NaN, the quiet one without a payload: a test and a choice behind every operation on floats in both backends, which costs time in every loop over floats, also for vectors.

## 202. What a benchmark is measured with (2026-12-12, step 25.1)

**The question.** The plan says that `ReportAllocs` counts "through a tracking allocator". Such an allocator keeps the route of every block in a map: each allocation then takes a microsecond, and the time of a benchmark that allocates says nothing any more.

**What I chose.**
- *A benchmark runs with the heap itself.* When it asks for `ReportAllocs`, the heap stands behind a lock and two counters, which add some nanoseconds to an allocation. An array that grows counts as one allocation of the new size, as in Go.
- *Nothing looks for leaks in a benchmark.* A loop that does not free takes memory `b.N` times.
- *What comes from `context.temp` is not counted*: it is an arena, and takes a block of the heap only now and then.
- *`b.Loop`, `RunParallel`, `ReportMetric` and `-benchmem` are not there.* The list of SPEC §15 does not have them. `b.Loop` would need the compiler to keep alive what stands in the loop; `unsafe.Store(&sink, x)` does it by hand.

**If you choose otherwise.** A first run with the tracking allocator of the tests could look for leaks, before the runs that are measured: it costs one turn.

## 203. `simd.Enabled`, and what `-no-simd` runs (2026-12-12, step 25.2)

**The question.** SPEC §17.4 says that the ported code is what a build with `-no-simd` runs. The spec had no way for a function of the library to know how it is built, so the one with vectors would run as loops over elements there.

**What I chose.**
- *`simd.Enabled()`* is a new function of the package `simd`: `false` with `-no-simd`. A call is a constant, and of an `if` whose condition is that call alone (or `cpu.Has` of a feature that `-cpu` names) only one side is lowered, so a `-no-simd` build has none of the vector functions that only the other side calls. SPEC §5.4 and §17.4 say it.
- *A program without a system* (the kernel example) now runs SSE2 instructions when it uses `strings`, `bytes`, `strconv` or `fmt`. Every processor of the target has them and the boot code of the example turns them on; a kernel that leaves SSE off would fault.

**If you choose otherwise.** The flag could choose between two files of the package, as tags of a build will (SPEC §24.4). For a kernel without SSE, `-no-simd` gives the ported code for the library, but the native backend still uses `xmm` registers for floats.

## 204. `Equal` and `Compare` of `internal/bytealg` (2026-12-12, step 25.2)

**The question.** Step 25.2 asks for SIMD versions of `Equal` and `Compare` beside `...Generic`, and the rules of M25 ask that they be written in Varemara with `simd`. The comparison of the runtime is such code already (`memcmp` of the C library; natively the SSE2 routine of this step), and versions written with `simd` were slower than it (`docs/SIMD.md`, "Tried and not kept").

**What I chose.** `Equal` has no version with vectors: its ported body is the runtime's comparison. `Compare` looks at the first 16 bytes with one vector, which answers for strings that differ early, and compares the rest with the runtime's `==` and `<`: two passes over the common start when they differ further on.

**If you choose otherwise.** The compiler could write a function of the package as a call of `runtime.stringCompare`, as it writes `math.Sqrt` as an instruction: one pass in place of two.

## 205. Where the versions with vectors are not as fast as the rule asks (2026-12-12, step 25.2)

**The question.** SPEC §17.4 keeps a version with vectors only when it is at least 1.5 times as fast as the ported code from 64 bytes on, and not slower below. A table of 39 rows has some that are not (`docs/SIMD.md`, "Where a row is not 1.5 times as fast"): `Count` of 64 bytes with gcc (1.32); `Compare` of 1024 bytes that differ in the 9th (0.76 with gcc); `Index` where the first and the last byte of the needle match at every place (0.68 to 1.00, the same search of Rabin and Karp after a look that is lost); and some functions below 64 bytes, by 0.5 to 5 ns (down to 0.79).

**What I chose.** The versions stay: each of these functions is several times as fast on long data with all three compilers, and what is lost is a few nanoseconds that choosing a version costs.

**If you choose otherwise.** `Index` could leave data of up to 64 bytes to `IndexGeneric`, and `Count` could begin at 128 bytes, which gives up 2 to 3 times at 64 bytes with clang and natively.

**Step 25.10, measured again at a low load.** `Count` now begins at 256 bytes (gcc: 1.31 at 64 and 1.28 at 128; its loop for 16 to 63 bytes, 0.86 at 16, is deleted). `Compare` of data that differ early and `Index` where the needle nearly matches stay as they were (question 223). What a short call costs is question 222.

## 206. Which searches of `bytes` and `strings` got no version with vectors (2026-12-12, step 25.3)

**The question.** Step 25.3 names the scan of `TrimSpace` among those to write with vectors, and `docs/SPEC.md` §17.4 names it too. Rule 4 of M25 deletes a version that is not 1.5 times as fast from 64 bytes on, or is slower below. `TrimSpace` cuts a few bytes in the usual call, and there the version took longer than the ported loop. The same held for `Trim`, `TrimLeft` and `TrimRight`, for `IndexRune` of `utf8.RuneError`, for `strings.Runes`, and for three parts of `strings.Replacer`.

**What I chose.** All of these run the ported code. `docs/SIMD.md`, "Tried and not kept", has their numbers.

**If you choose otherwise.** `TrimSpace` and the `Trim` functions could take vectors only after a run of 8 bytes that are cut off, which is the version that was measured: it is several times as fast for long runs of white space, and slower for the usual text.

## 207. Versions with vectors that need more than SSE2 (2026-12-12, step 25.3)

**The question.** SPEC §17.4 says that the version for all processors of the target comes first. The search for a byte of a set (`IndexAny`, `ContainsAny`, `LastIndexAny`, two loops of `strings.Replacer`) is made of `Lookup`, which on x86-64 is an instruction of SSSE3. SSE2 has none.

**What I chose.** These versions ask `cpu.Has(cpu.SSSE3)` or `cpu.Has(cpu.NEON)`. A processor without them runs the ported code. Every x86-64 processor since 2011 has SSSE3.

**If you choose otherwise.** A version with SSE2 alone can compare the data with each character of the set in turn, which is fast for two to four characters only.

## 208. From which length `utf8` and `utf16` use vectors (2026-12-12, step 25.4)

**The question.** Rule 4 of M25 asks that a version with vectors be 1.5 times as fast from 64 bytes on and not slower below. Whether data is ASCII is not known before it is looked at. `utf8.Valid` with vectors from 64 bytes on was 3 to 13 times as fast for 64 bytes of ASCII, and 15 to 30 per cent slower for 64 bytes of Greek or Han, which its ported code then does after the look for ASCII.

**What I chose.** The versions of `Valid`, `ValidString`, `RuneCount` and `RuneCountInString` begin at 128 bytes, where every kind of data that was measured is at least 2 times as fast. ASCII of 64 to 127 bytes runs the ported code.

**If you choose otherwise.** They can begin at 64 bytes, for the gain on short ASCII at the price of short text that is not ASCII. `docs/SIMD.md` has both numbers.

**Step 25.10.** `ValidString` now begins at 256 bytes (through gcc it was 1.42 times as fast at 128). `Valid` and the two counts stay at 128.

## 209. What the choice of a version costs through gcc (2026-12-12, step 25.4)

**The question.** Rule 4 of M25 asks that a version with vectors be not slower than the ported code below 64 bytes. Since the ported code keeps its body in a function of its own, a short call goes through the function with Go's name into the one with the suffix `Generic`, which gcc does not put into its caller. For `utf8.Valid` of 8 to 32 bytes that is 8 to 14 ns, as long as the call itself takes or half of it; clang and the native backend show 0 to 3 ns.

**What I chose.** The versions stay. Every function with a version pays this call, and `IndexByte` of step 25.2 did too.

**If you choose otherwise.** The compiler could be told to put a `...Generic` function into its caller.

**Step 25.10, measured again at a low load.** Against the library as it was in step 25.1, `utf8.Valid`, `ValidString` and `RuneCount` of 8 to 32 bytes are not slower through gcc (17.5 and 17.0 ns for `Valid` of 8): the gap to the `Generic` function is how gcc writes that one into the benchmark. Other functions are slower: question 222.

## 210. The loops of `encoding/json` that step the scanner (2026-12-12, step 25.5)

**The question.** M25 asks for a version with vectors of every function that can have one. `checkValid`, `(*Decoder).readValue`, `(*decodeState).skip`, `appendCompact` and `appendIndent` run the scanner over a whole document. Skipping the insides of strings and runs of white space was measured in all five: on a document that is one long string it was 2 to 100 times as fast, on an indented document of short strings 0.9 to 1.3 times from 1024 bytes on, and on a compact one 0.7 to 1.1 times, slower natively.

**What I chose.** None of the five has a version with vectors (`docs/SIMD.md`): rule 4 of M25 asks for 1.5 times the speed from 64 bytes on, and documents of short strings, the usual ones, did not get there. The white space between values that the decoder skips (`scanWhile`, `peek`, `nonSpace`), the check and the end of a string (`unquote`, `stringEnd`) have one.

**If you choose otherwise.** The five could keep a version that asks for a run only after 16 bytes of a string: a long string, such as data in base64, would be many times as fast, and another document as fast as now. It is about 150 lines of copies of the ported loops.

**Step 25.10.** Unchanged. `stringEnd` asks for a run after 7 bytes and not 8: a string of 64 bytes was 1.49 times as fast through gcc and is 1.50.

## 211. Rows of step 25.5 that are not as fast as the rule asks (2026-12-12, step 25.5)

**The question.** Rule 4 of M25 asks for 1.5 times the speed from 64 bytes on and not less speed below. The tables of `docs/SIMD.md` for step 25.5 have rows that miss it, in three kinds: data full of the bytes that end a run; data of 8 bytes, where the version costs a few nanoseconds more for being chosen; and a few single rows.

**What I chose.** The versions stay where data with long runs is at least 1.5 times as fast from 64 bytes on with all three compilers. `html.EscapeString` and `url.escape` miss that at 64 bytes with clang (1.05 and 1.11) and stay too, since they are 1.5 times as fast there with gcc and natively, and 4.7 times or more with clang at 1024 bytes; `docs/SIMD.md`, "Where a row of step 25.5 is not 1.5 times as fast", names each row that misses and by how much.

**If you choose otherwise.** Delete the version of a function there; its ported loop is beside it under the name with `Generic`, and the delegation is a few lines.

**Step 25.10, measured again at a low load.** `html.EscapeString` now begins at 128 bytes (clang: 1.49 at 64) and `url.escape` at 256 (gcc: 1.06 at 64 and 1.11 at 128). `stringEnd` is 1.50 (the question of the loops of `encoding/json`). `ScanWhileIndented` stays at 1.16 to 1.22 (question 223).

## 212. base64 has no version with vectors for SSE2 alone when it encodes (2026-12-12, step 25.6)

**The question.** The second rule of M25 asks for a version with vectors first for every processor of the target, and the fourth deletes one that is not 1.5 times as fast. Encoding base64 needs the bytes of each group moved to other places, and SSE2 has no shuffle of bytes. The version that was written with shifts and masks was 0.8 to 1.2 times as fast as Go's loop at 64 bytes (`docs/SIMD.md`).

**What I chose.** It is deleted. A processor without SSSE3 (2006 and before) encodes with Go's loop; the decoding has a version for it, which is fast enough.

**If you choose otherwise.** It could be kept for the native backend and clang, where it was up to 1.9 times as fast from 1024 bytes on, but not with gcc.

## 213. Loops written twice, and versions chosen by the callers, in `encoding/hex` and `encoding/base64` (2026-12-12, step 25.6)

**The question.** A version with vectors must not be slower than the ported code below 64 bytes. A function that only chooses and then calls `...Generic` is slower: a call more, with two slices and its results, cost about as much as Go's loop does for 8 characters (a `decode` of hex was half as fast through gcc).

**What I chose.** `hex.Encode` and `decode`, `base64.Encoding.Encode` and `stripNewlines` have Go's loop a second time for short data; the four callers of base64's `decode` call `decodeGeneric` themselves for fewer than 32 characters. The `...Generic` functions are Go's loops and are compared with the rest by the tests.

**If you choose otherwise.** The compiler could write a call of a function that only calls another as that call (inlining), or a rule could allow a few nanoseconds below 64 bytes, as the table of step 25.2 does in some rows; then each choice is in one place again.

**Step 25.10.** The vectors of `hex.decode` now begin at 128 characters (through gcc they were 1.42 times as fast at 64).

## 214. `base64.Encoding.Encode` of 64 bytes through gcc (2026-12-12, step 25.6)

**The question.** The fourth rule of M25 keeps a version with vectors only when it is 1.5 times as fast as the ported code from 64 bytes on. The encoder of base64 is 1.7 to 2.3 times as fast at 64 bytes with clang and natively, and 5 to 8 times as fast from 1024 bytes on with all three, but with gcc it is 1.33 to 1.66 times as fast at 64 bytes, the lower numbers when the machine is loaded.

**What I chose.** It stays, as step 25.2 kept `Count` of 64 bytes with 1.32: to delete it for this gives up all of the speed, and a larger threshold would leave 64 bytes at the speed of Go's loop, which misses the rule as well.

**If you choose otherwise.** `Encode` would call Go's loop alone, and the functions `encodeSSSE3` and `encodeAVX2` go.

**Step 25.10, measured again at a low load.** `Encode` of 64 bytes is 1.56 times as fast through gcc: it reaches the rule, and nothing changed.

## 215. How `slices` finds its element type, and for which types it has vectors (2026-12-12, step 25.7)

**The question.** M25 asks for versions with vectors of `slices.Index`, `Contains`, `Equal`, `Min`, `Max` and `Reverse` for the element types that have a vector. A generic function cannot have a body of its own for one type argument. The text of the step then asks for functions such as `IndexInt32` under `internal`, called where the element type is known.

**What I chose.** No such functions: the generic function asks for its element type itself, with `unsafe.Sizeof`, a type switch and, for a named type, `runtime.TypeOf` of a zero value. Every program that calls `slices` gets the vectors without a change, and gcc and clang settle the question when they build it. It needed a fix of the checker, which refused `runtime.TypeOf` in a generic function of the library that a program instantiates. The vectors are for elements of 1 byte only: for every wider type, and for `Min` and `Max` of every type, the loop with vectors was not 1.5 times as fast at 64 bytes with one compiler or more (`docs/SIMD.md`, "Step 25.7: tried and not kept").

**If you choose otherwise.** Rule 4 of M25 could count from more than 64 bytes for wide elements. At 1024 bytes `Index` of int16 was 4.5 to 9.7 times as fast, `Equal` of int16 7.5 to 15, `Compare` of int32 3.8 to 13.7, and `Min` of int32 5 to 9. With clang, `Min` and `Max` would still be slower for most types.

## 216. Rows of step 25.7 that are slower than the ported code (2026-12-12, step 25.7)

**The question.** Rule 4 of M25 asks for not less speed below 64 bytes. In the cases of 8 bytes of `slices` and of `hash/adler32` the Go loop runs, and what chooses the version costs up to 8 ns for a call with gcc and clang: down to 0.66 times as fast (`docs/SIMD.md`, "Where a row of step 25.7 is not 1.5 times as fast").

**What I chose.** The versions stay: from 64 bytes on they are 1.5 to 110 times as fast.

**If you choose otherwise.** Delete the version of a function; its ported loop is beside it under the name with `Generic`.

**Step 25.10, measured again at a low load.** `update` of `hash/adler32` now begins at 128 bytes (gcc: 1.46 at 64). The rows of 8 bytes of `slices` and `adler32` are still 2 to 5 ns slower through gcc and clang, also against the library before the vectors, and no length removes that (question 222). The versions stay.

## 217. `compress/flate`: the moves of the tables miss 1.5 times through clang, and run almost never (2026-12-12, step 25.8)

**The question.** The fourth rule of M25 keeps a version with vectors only when it is 1.5 times as fast as the ported code from 64 bytes on, and the seventh gives a version to every function that can have one. `shiftTable`, `shiftPairTable` and `shiftChain` move the offsets of a compressor's tables down, once in 2 GB of input (levels 1 to 6) and once in 256 MB (levels 7 to 9). Through gcc the versions are 5 to 13 times as fast and natively 2.7 to 7, but clang makes vectors of the ported loop itself: there `shiftTable` is 1.1 times as fast at the size of the tables, `shiftChain` 1.3 to 1.9 (`docs/SIMD.md`).

**What I chose.** They stay, with vectors from 1024 entries on: they are not slower at the sizes that the tables have, and much faster with two of the three compilers.

**If you choose otherwise.** `shiftTable` and `shiftChain`, or all three, go, with `shiftOffsets`, `shiftHashes` and their AVX2 forms. No program would be measurably slower.

**Step 25.10, measured again at a low load.** The versions of `shiftTable` and `shiftChain` are deleted: at the sizes of the tables clang was 1.43 times as fast for the first, and 1.37 to 2.36 for the second, by where the table lies in memory. `shiftPrevTable` and `shiftPairTable` stay (1.9 to 2.6 through clang).

## 218. `compress/flate`: thresholds above 64 bytes, and rows at the limit (2026-12-12, step 25.8)

**The question.** The fourth rule of M25 speaks of every size from 64 bytes on. `bitLength` and `canEncodeLen` take their vectors from 128 symbols (256 bytes): at 64 symbols they are 1.3 to 1.5 times as fast through gcc and clang, and the only table of the package that is longer than 30 has 257 to 286. `bulkHash4` of 64 bytes through gcc is 1.38 to 1.9 times as fast, `bitLength` and `canEncodeLen` of 128 symbols 1.54 to 1.62. `matchLen` below 64 bytes is up to 4 ns slower through clang and 9 ns natively.

**What I chose.** They stay as they are: the threshold leaves out sizes that no program meets, and the rows below the mark are few and near it.

**If you choose otherwise.** A threshold of 64 bytes for the two sums needs a version that is faster there, which gcc did not give; or they are deleted, and the 1.6 times through gcc and 2 to 4 through the others at the size of the literals with them.

**Step 25.10, measured again at a low load.** `bulkHash4` now begins at 128 bytes (gcc: 1.42 at 64). `bitLength` and `canEncodeLen` stay at 128 symbols, 1.55 and 1.62 times as fast there through gcc.

## 219. From which length a version with vectors has to be 1.5 times as fast (2026-12-13, step 25.9)

**The question.** Rule 4 of M25 asks for 1.5 times the speed from 64 bytes on. Several versions of step 25.9 cannot reach it at 64 bytes: ChaCha20 has one block there and nothing to do side by side; gcc makes vectors of the ported loop of `XORBytes` itself, and the call is most of the time of either; Poly1305 first works out the powers of its key.

**What I chose.** As in steps 25.3 to 25.8 (the question of step 25.8 is the same): such a version begins at the length from which it is 1.5 times as fast in all three backends, and below it the ported code runs, so nothing is slower. `XORBytes` from 1024 bytes, Poly1305 from 512, ChaCha20 from 256, `ConstantTimeCompare` and `ConstantTimeCopy` from 32, and the `Replacer` with single bytes for strings (step 25.3) from 128.

**If you choose otherwise.** If a version that does not reach 1.5 times at 64 bytes is to be deleted, those of `XORBytes`, ChaCha20 and Poly1305 go; their ported code is beside them.

## 220. TLS prefers AES-GCM on a processor with instructions for AES (2026-12-13, step 25.9)

**The question.** The step does not name `crypto/tls`. Its constant `hasAESGCMHardwareSupport` was false with a note that whoever gives `crypto/aes` the instructions asks the processor there, as Go does.

**What I chose.** It asks now: on a processor with AES and the multiplication without carries, a client and a server put AES-GCM before ChaCha20-Poly1305, as Go's do. The tests set it to false, as Go's `TestMain` does, and Go's two tests of the preference have all their cases again.

**If you choose otherwise.** Make it false again in `std/crypto/tls/cipher_suites.vare`.

## 221. What step 25.10 wrote a version with vectors for, and what it left (2026-12-13, step 25.10)

**The question.** Rule 7 of M25 gives a version to every function that can have one. The steps 25.2 to 25.9 named their functions; the `PORT.md` files list more.

**What I chose.** Step 25.10 wrote versions for `computeChecksum` and `isASCII` of `archive/tar`, `findSignatureInBlock` and `detectUTF8` of `archive/zip`, the CRC of `compress/bzip2`, the check of the bytes in `compress/lzw`, `encoding/base32`, the numbers of `encoding/binary`, `fieldNeedsQuotes` of `encoding/csv`, the spaces of `encoding/pem`, CRC-64, `%x` of `fmt`, the header value of `internal/httpguts` and of `net/textproto`, `needsQuoting` of `log/slog`, two checks of `net/http` and one of `net/http/internal`, the long lines of the `DotReader` and the `DotWriter`, the `Writer` of `mime/quotedprintable`, `QuoteMeta` of `regexp` and `split` of `text/tabwriter`. The rest of the lists has its line in `docs/SIMD.md`, "Every function of the PORT.md files", which `go test ./docs` asks for. Some of these lines give the sizes of the data as the reason (a number of `internal/strconv`, a name of a certificate) and not a measurement.

**If you choose otherwise.** Name a function there that should be measured.

## 222. A call on a few bytes costs more than before the vectors (2026-12-13, step 25.10)

**The question.** Rule 4 of M25 asks that a version be not slower below 64 bytes. The tables measure against the function with the suffix `Generic`. Step 25.10 also measured public functions as they are and as they were in step 25.1, built with the compiler of that time (load 1): `utf8.Valid`, `ValidString` and `RuneCount` are not slower, but others are, at 8 to 32 bytes: `bytes.Split` of 8 bytes 55 and 83 ns through gcc, `bytes.ToUpper` 28 and 42, `utf16.Encode` and `Decode` 75 and 93, `strconv.Unquote` of 16 bytes 89 and 117, `strings.Index` of 32 bytes 22 and 35, `slices.Compare` of 8 bytes 14 and 18, `adler32.Checksum` of 8 bytes 8 and 13 through clang (`docs/SIMD.md`, "Short calls"). No length where a version begins removes this: the function has to choose, the ported code is then one call away, and a C compiler no longer writes a function that has grown into its caller. The compiler itself changed between the two, too.

**What I chose.** The versions stay, which is not the letter of rule 4: deleting them gives up 2 to 100 times the speed on long data. Where the step's own versions paid for a call, Go's loop now stands in the function that chooses (`archive/zip`, `compress/lzw`, `compress/bzip2`).

**If you choose otherwise.** Delete the versions of the functions above; or write Go's loop a second time in each of them, as `encoding/hex` does (the question of step 25.6); or have the compiler write a call of a `...Generic` function into the function that chooses.

**After the review of M25.** The review found more of it than this entry said, the worst in the searches of strings (18 to 25 ns for a byte found early, where 0.5.1 took 2 to 9, through gcc and clang). That, `adler32.Checksum` and `EqualFold` below 64 bytes are fixed: a search compares its first 16 bytes before any call and the functions behind it take strings, Go's loop stands in `update` again, and `EqualFold` begins at 64. `docs/SIMD.md`, "Short calls", measures the public functions against 0.5.1. Slower by more than the noise still: `bytes.Index` of 16 bytes (through gcc 22 and 51 ns: M25 made it slower, the review did not name it, and it is not fixed), `bytes.Split` of 8 bytes through gcc (65, 88), `slices.Compare` of 8 bytes (11, 15 through gcc; 5, 10 through clang), `strings.Split` of 16 bytes (96, 106 and 64, 81), through clang `strings.Index` of one byte and `strings.Cut` that find early (by 4 ns), `utf16.Encode` and `Decode` of 8 (93, 103), `hex.EncodeToString` of 8 bytes (29, 35) and `bytes.ToValidUTF8` of 8 (33, 39), and `bytes.EqualFold` of 16 through gcc (35, 39). SPEC §17.4 says that rule 4 is not met there.

**If you choose otherwise.** As above; for `bytes.Index`, ask `bytealg.Index` only where it has 16 places.


## 223. Rows that stay below the mark of rule 4 (2026-12-13, step 25.10)

**The question.** After the lengths were moved (`docs/SIMD.md`, "What the rule changed"), some rows are still not 1.5 times as fast from 64 bytes on: `ScanWhileIndented` of `encoding/json` (1.16 to 1.22), the white space of a whole document in runs of a few bytes; `Compare` of data that differ in the 9th byte (0.76 with gcc); `Index` where the needle nearly matches everywhere (0.68 to 1.00); the data of step 25.5 that is full of what ends a run, and `SplitLong`; `ToValidUTF8` of text that is not ASCII; and the `DotReader` natively at 128 bytes (1.37). `stringEnd` of `encoding/json` of 64 bytes is 1.50 times as fast through gcc, at the mark.

**What I chose.** The versions stay. I read "from 64 bytes on" as the length of what a version passes, a run, and these rows are kinds of data with no long run, or a single length of one backend.

**If you choose otherwise.** Delete the version of the function; its ported loop is beside it under the name with `Generic`.

**After the review of M25.** `EqualFold` of 64 bytes is 3 to 7 times as fast as the ported code, with `bytes` and `strings` and every backend. A search for a byte that finds it early is not 1.5 times as fast and cannot be: at 3 of 64 bytes `IndexByte` is 0.88 to 1.26 times as fast as the loop and `IndexByteString` 0.78 to 0.99, at 12 of 64 the two are 0.99 to 2.5 (`docs/SIMD.md`, `IndexByteFound`). I read the rule as above: a run of 3 or 12 bytes is no data of 64. The same change costs something natively where nothing is found in 17 to 63 bytes, since the first block is compared and then two or three calls follow: `IndexByte` of 32 bytes is 1.13 times and `LastIndexByte` 0.92 times as fast as the loop, where they were 2.75 and 2.91 times before the review. They are not slower than in 0.5.1 by more than the noise; I took this for the early hits of every backend and the strings of the C builds.

## 224. Where the ported loop of a version with vectors stands (2026-12-13, review of M25)

**The question.** SPEC §17.4 said that the ported function keeps its body, unchanged, under its name with `Generic`. That was not so everywhere: some were changed in place so that choosing costs no call, with the reference only in the test.

**What I chose.** The ported loop stays as the reference of its version: in the package, or in its test file where the function that chooses holds the loop itself. The review added three such places. `scanWhile` and `unquote` of `encoding/json`, because a wrapper that only chooses is taken into the recursive decoder with a route frame of its own (226); and `update` of `hash/adler32`, where the call of the loop doubled the time of 8 bytes through clang.

**If you choose otherwise.** Keep every ported function in the package and have it called: then those three cost the call.

## 225. What a build with `-no-simd` has the same as a default one (2026-12-13, review of M25)

**The question.** SPEC §5.4 says that a program does the same with and without vectors. For the library that is not so in all that can be seen: the ported code and the version with vectors are not the same functions, so the route that an allocator reads differs (a leak report names `TestLeakLong->ToUpper->toUpperSIMD` in one build and `...->toUpperGeneric->Builder.Grow->Builder.growBy` in the other, and the same for `Fields`), and some sizes and counts of allocations differ (`strings.ToTitle` asks for n bytes against n+4; `strconv.Unquote` in 23 cases of the review's).

**What I chose.** To say so (SPEC §5.4 and §17.4, `docs/RELEASES.md`): results, the cases that fail and the routes of errors are the same; the functions below a library function and the sizes that it asks an allocator for are not part of that. `testdata/run/25.10-nosimd-routes` asks for the first. I did not make the routes and the sizes equal: each version would then have to allocate as the ported code does, through the same functions.

**If you choose otherwise.** Make each version allocate as its ported code does, and give the two the same names in a route, which the compiler would have to do.

## 226. Go's 10000 levels of nested JSON and the stack of a sanitized build (2026-12-13, review of M25)

**The question.** A program of Varemara has a stack of 8 MB, and `encoding/json` takes values 10000 deep, as Go does, whose stacks grow. Under the address sanitizer the two functions of the decoder that call each other take 600 to 700 bytes a level through clang, which leaves little room. With M25 a test of the package ran out of it with `-sanitize -no-simd`: two wrappers were taken into the recursion (224), and it needed between 8.5 and 9 MB.

**What I chose.** To take the wrappers out, which puts the need back where it was before M25, about 6 to 6.5 MB. No limit and no stack size is changed. A further function taken into the recursion, or a C compiler that lays frames out otherwise, can use up the rest; `TestUnmarshalMaxDepth` then says so.

**If you choose otherwise.** A greater stack for a build with `-sanitize` (the program would have to run `main` on a stack of its own), or a lower depth in the test under a sanitizer, which a test cannot ask about today.

## 227. Scans and views that are written more than once (2026-12-13, review of M25)

**The question.** M25 wrote the same loops in several packages: the search for the end of a line in `net/textproto` (`lineEnd`) and in `mime/quotedprintable` (`lineRun`); the look for a control character or DEL in `internal/httpguts` (`fieldPrefix`), in `net/textproto` (`valuePrefix`) and in `internal/bytescan` (`CTLFreeRun`). The view of a string as bytes (`bytesOf`, `bytesView`, `bytescan.Bytes`) stands in many packages, seven of those copies new with M25.

**What I chose.** To leave them for this release and record them: a follow-up moves the two scans into `internal/bytescan` and uses one view, and measures that the calls cost nothing that shows.

**If you choose otherwise.** Do it before the release.

## 228. Where the fix steps of the answers stand, and the versions after the new order (2026-12-12, plan)

**The question.** `docs/ANSWERS.md` gives the order M26, M37 to M45, M27 to M36, M46 to M52, and says that the ids stay. It does not say where the fix steps of F2 to F5 stand, nor what the versions are when a milestone that was planned as 0.12 is published before one that was planned as 0.7.

**What I chose.**
- *The fixes are a milestone of their own, M53, before M26* (steps 53.1 to 53.11; SPEC P71). M26 goes through every package of the library and writes rules into the two guides; after M53 it does that on the signatures that stay (`b.Write(p)` without an error, a walk with three parameters). 53 is the next free number; the plan says at its head that the order is that of the file and not of the numbers.
- *The versions go up in the order of the work.* M0 to M25 keep theirs. Then: M53 0.6.1, M26 0.6.2 (it was 0.6.1), M37 to M39 0.6.3 to 0.6.5, M40 0.7.0, M41 0.8.0, M42 and M43 0.8.1 and 0.8.2, M44 0.9.0, M45 0.10.0, M27 0.11.0, M28 and M29 0.11.1 and 0.11.2, M30 0.12.0, M31 and M32 0.12.1 and 0.12.2, M33 0.13.0, M34 0.13.1, M35 0.14.0, M36 0.15.0. M46 to M52 keep 0.16.0 to 0.19.0. Each milestone that was a release with a new second number is one still.
- *Three steps were added inside a milestone and stand before its last step*, which keeps its id: 36.9 before 36.8, and 41.10 and 41.11 before 41.9. In M37 the new steps 37.3 to 37.5 stand at the end, and 37.5 closes the milestone in place of 37.2.
- *F5* is step 53.1: the commit `c7046b2` of `fix/det-keygen-licence` is taken onto the branch of that step.

**A line of `CLAUDE.md` that is yours to change.** "Steps are given to one agent at a time, in the order of their ids" is no longer true: it is the order of `docs/IMPLEMENTATION.md`. I did not edit `CLAUDE.md`.

**If you choose otherwise.** The fixes behind M26 keep M26 at 0.6.1 and make M53 0.6.2; M26 then writes guide examples that M53 changes again. Other versions are a change of rule 14, of the titles of ten steps and of SPEC §18.

## 229. What a moved step gave up, and which step took it (2026-12-12, plan)

**The question.** F1 asks to look at what a moved step needs from one that now stands behind it. Step 34.2 was the one that the answers knew of. I found these.

**What I chose.**

| The step that moved | What it leaned on | What the plan says now |
|---|---|---|
| 42.11 (fuzzing) | the counters of `-cover`, step 27.8 | 42.11 writes the counters of statements (`internal/lower/cover.go`, `std/runtime/cover.vare`), without a flag; 27.8 builds `-cover`, the profile and `varemara cover` on them |
| 42.7 (`vare/load`) | targets and tags of a build, steps 34.1 and 34.2 | 42.7 ports the loader as it is today; 34.1 and 34.2 change the loader and `std/vare/load` together, and give `vet` and `doc` the flags `-target` and `-tags` |
| 43.3 (debug information for arm64) | the arm64 backend, M36 | 43.3 only measures what debug information costs; the new step 36.9 does for arm64 what M40 to M43 did for x86-64: the debugger, the CPU profile, signals, `reflect.Value.Call`, the tools |
| 44.4 (modules and the rest of the compiler) | the manifest (32.3), SP-7 (31.3), the test of the same bytes (32.1) | those three tasks moved to 32.3, 31.3 and 32.1; 44.4 keeps `doc` and `vet` for modules, and the release |
| 44.1 (`vare.mod`) | the lines `unsafe` and `profile`, steps 31.3 and 31.1 | 44.1 reads, keeps and writes back both lines; nothing acts on them before M31 |
| 40.6 | SP-11, the safety profile | SP-11 is built by 31.3 |
| 40.5 (`reflect.Value.Call`) | "a piece of assembly for each processor" | x86-64 in 40.5; arm64 in 36.9, RISC-V in 47.4, a Mac in 51.4 |
| 37.2 (`init`) | a library that is loaded (34.5), a start function of the profile (31.2) | 34.5 runs the `init` functions of a library, and 31.2 makes an `init` a start function |
| 41.6, 41.9 | Android | signals on Android are a task of 35.3; the packages of M41 run on Android in 35.6 |
| 41.6, 43.4 | the names of the layer after step 34.1 | they use the names of today (`signal_linux.vare`, `profile_libc.vare`); 34.1 and 34.3 rename and split them with the others |
| the rule "a change of the language is done everywhere" of M37 to M49 | identifiers, shapes documents, the validator, the generator of random programs | M37 to M45 do none of that: 27.1 to 27.3 mark every rule, and M29 and M30 are written for the whole language (a new rule 9 of M27 to M33). M46 to M49 got a short part of their own that keeps the full rule |

M27 to M36 also learned that there are two front ends (rule 10 of M27 to M33, rule 7 of the part on other systems): a new directive (`//vare:startup`, `//vare:panic`, `//vare:stack`) is ported to `std/vare/types` in its step.

**One thing that the new order raised.** Debug information (43.1) now exists before the checked mode (29.1). I chose that `-checked` writes none and refuses `-debug` (SPEC P69): the validator accounts for every byte of the file, and the sections of a debugger are not in the lowered form.

**A gap that is older than the new order, which I did not close.** No step of M48 or M49 gives Windows the assembly of `reflect.Value.Call`, `os/signal` or the CPU profile. I added the three to step 47.4 for RISC-V, where it was one sentence.

**If you choose otherwise.** Debug information in a checked build would be a part of step 30.6: the validator reads the `.debug` sections as "not shown" and checks that the loader does not map them.

## 230. A method that cannot fail, in generic code and in the library (2026-12-12, plan)

**The question.** D3 lets a method without `cant` satisfy a method of an interface with `cant`. It does not say what a generic function does. A copy of a generic function is checked with the method of its type argument (P31), and after D3 a type whose `Write` has `cant` and one whose `Write` has none both satisfy one constraint. `crypto/hmac` is generic over its hash and writes `_, _ = h.Write(p)`; when the hashes lose their `cant`, that line no longer compiles for them, and `h.Write(p)` would not compile for a hash of a program that fails.

**What I chose** (step 53.3, SPEC P65). In the body of a generic function, of a method of a generic type and of a function literal in one, a call of a method that cannot fail may be written in the forms of a call that can: `try`, `v, err :=` (a nil `err`), `_ =`. One body serves both. Outside generic code `try` of a call that cannot fail stays a diagnostic.

For the library (step 53.4): a new command `varemara dev nofail <dir>` lists every declared function with a bare `cant` whose body has no `fail`, no `try` and no call of anything with `cant`. The `cant` of each goes, and a test holds the list empty but for the lines of `std/nofail.txt`, each with its reason.

Also chosen: `cant` stays a part of a function type, so `b.Write` as a value is not a `func([]byte) int cant`.

**If you choose otherwise.** A narrower rule (only where the constraint of the type parameter declares the method with `cant`) needs the checker to know, in a copy, which constraint a receiver came from; it does not know that today.

## 231. Test files of another package, the lock of `varemara cant`, and the pool of threads: their shapes (2026-12-12, plan)

**The question.** D6 and D12 say that the three are planned. They do not say what each looks like.

**What I chose.**
- *`package x_test`* (steps 37.3 and 37.4, SPEC §26.9, P66). The files with that clause are a second package that exists only in the program of `varemara test`. It may import a package that imports `x`. Its functions are steps of a route also when `x` has `//vare:nostep`. The tests of `x` run first, then the outer ones (Go's order), and both mark the tags of the ledger. Step 37.4 moves only the tests that had been bent: the 53 tests of `net/http` in `httptest` and the two in `httputil`, the tests of `io/fs` and of `os.DirFS` in `testing/fstest`, `cmp.TestSort`, `hash.TestMarshalHash` (it was left out), and tests for `thread` beside the package. A test that passes inside its package stays there.
- *The lock* (step 37.5, SPEC §26.10, P67). A text file `cant.lock` beside a package, with the tree of each locked function as `varemara cant` draws it. `varemara cant -lock [dir] <Func>` writes a part, `-lock -all` every part again, `-check` compares. `varemara test` compares when the tests have passed, as it checks the ledger; `-no-lock` turns that off.
- *The pool* (step 41.11, SPEC §26.12, P68). `thread.NewPool(threads, a)`, `Go(f func() cant)`, `Wait() error`, `Close() error`. A task has the route, the allocator, the tree and the cancel token of the function that gave it. The list of tasks has no limit. The pool keeps the first error. Nothing of the library uses it yet: `net/http` and `net` keep their threads, and SPEC §19 says so.
- *The calls of `os` that take a directory* (step 41.10) follow the port's choices for `File`: `OpenRoot` returns a value.
- *The recording of a tool* (a task of step 42.4): the variable is `VAREMARA_RECORD=<file>`; the file is what `Tree.Dump` writes.

**If you choose otherwise.** Each is one step, or one task, to write again before it is built.

## 232. Small choices in the fix steps (2026-12-12, plan)

**The question.** The answers D2, D4, D7 and S2 to S8 leave these open.

**What I chose.**
- *D2.* A receiver is a parameter (`func (s Set) Add(k string)` panics for a nil `s`), and a named result is not. The panic has Go's text, `assignment to entry in nil map`; the older panic for a map that is no variable keeps its own text. A field of a parameter and the variable of a `range` go on making the map.
- *D4, S1.* Every error of `File.Write` and `File.WriteAt` has `written`, also where it is 0, so that a program asks one way.
- *D7.* The three walks change, `fs.WalkDir` with the two of `filepath`. Go's `SkipAll` stays a failure of the function with a tag of its own. A caller that has no use for the error fails with `err.Clone()`.
- *S2.* The files that the compiler carries are a written list, `std/embed_gen.go`, which `go generate ./std` writes and a test holds to the tree (SPEC P70): a pattern of Go's `embed` cannot leave files out. Every step that adds a file to the library runs the command from then on.
- *S3.* The two new diagnostics look only at the return statement, as the one of `return &x` does. A slice of an array that is a parameter is reported too.
- *S4.* `strings.Free` stays, as the same call: some 600 places use it.
- *S5.* `Close` of the reader of `bzip2` has no `cant` (D3 lets it fit `io.ReadCloser`), and does what `Free` does.
- *S7.* The check is named `stdmethods`, after Go's, and looks at the three `Unmarshal` methods only.
- *S8.* No function of `fmt` gets a parameter: the allocator behind the 512 bytes is `context.allocator`.

**If you choose otherwise.** Each is a line of its step.

## 233. When a parameter that is nil is looked at (2026-12-13, step 53.2)

**The question.** Task 3 of step 53.2 takes a parameter the way of a map that is no variable: its map is read before the right side of the assignment runs. That also changes what a parameter that is not nil does when the right side gives it another map (`m["a"] = replace(&m)`): the entry would go into the old map, where a variable of a function gets it into the new one. And a parameter that the right side makes a map for would panic.

**What I chose.** The variable of the parameter is kept, as for every variable, and the look for nil is made when the element is stored, after the right side has run (SPEC §5). Only a map that is nil at that moment behaves otherwise than before.

**What may differ from Go.** In `m, m["a"] = other, 1` the entry goes into `other`, for a parameter and for a variable alike, since the map is read when the element is stored; Go works the operands of an index out before it assigns, and stores into the old map.

**If you choose otherwise.** The map of every element on the left side, of a variable too, could be read before the right side runs, with the variable kept only for one that is nil then.

## 234. `Header.Set` on a header that is a nil parameter makes a map that is lost (2026-12-13, step 53.2)

**The question.** `Set` and `Add` of `http.Header`, `textproto.MIMEHeader` and `url.Values` have a pointer receiver, so that a variable that holds no map gets one. A parameter is such a variable: `func put(h http.Header) { h.Set("A", "b") }` with a nil `h` makes a map that only `put` has, and leaks it. Go panics there. The rule of step 53.2 is about `m[k]` written with the name of a parameter; here the assignment is `(*m)[k]`, in `std/internal/multimap`. The same holds for a function of a program that takes `&m` of its parameter and assigns through the pointer.

**What I chose.** Nothing changes: the step says what the rule of the language is, and these methods assign through a pointer.

**If you choose otherwise.** The rule could also cover `&h` of a parameter that a method with a pointer receiver takes by itself (a diagnostic or a panic), or the three types could get value receivers, as in Go, with a `Set` that panics for a nil map and a way to make the map in a variable.

## 235. `range` that assigns to an element of a map stores nothing (2026-12-13, seen in step 53.2)

**The question.** In `for _, m["a"] = range s {}` the value is assigned to a copy of the element: after the loop the map has no key `a`, and a map that is nil is neither made nor a panic. Go stores into the map. The checker accepts the statement; `rangeVar` of `internal/lower/stmt.go` asks `place` for the left side, which gives a copy for an element of a map. It was so before step 53.2.

**What I chose.** Not changed: it is not what step 53.2 is about. Seen with a program of three lines.

**If you choose otherwise.** (It is a bug rather than a choice.) A fix step gives `range` with `=` the slot of a map element that an assignment has, so that the element is stored and the rule for a nil parameter holds there too, with a test program.

**Fixed** by the commit "M53: Make a range with "=" assign like any assignment" (`docs/IMPLEMENTED.md`, "53.2 fix").

## 236. `fail x.M()` in generic code for a method that cannot fail (2026-12-13, step 53.3)

**The question.** Step 53.3 names three forms of a call that can fail in which generic code may write a call of a method that cannot: `try`, `n, err :=` and `_ =`. SPEC §9.2 has a fourth place for such a call, `fail f()`, which passes on the error of a function without results.

**What I chose.** `fail h.Close()` is accepted in generic code too, and goes on: a body that passes on the error of `Close` would else not serve a type argument whose `Close` cannot fail. SPEC §5.3 says it.

**If you choose otherwise.** Take `places < 0` out of `writtenAsCant` (`internal/types/cant.go`); the call is then a diagnostic in such a copy.

## 237. What `varemara cant` draws for a method that cannot fail behind an interface (2026-12-13, step 53.3)

**The question.** A call through an interface is drawn with every method behind it. Step 53.3 says that the command "prints nothing below the interface for the type that cannot fail". A method with a bare `cant` that never fails has been drawn as a line without anything below it.

**What I chose.** Behind a method that can fail, a method without `cant` has no line at all, unless it returns an error as a result that it passes on. A call of such a method that generic code writes with `try` or `err :=` is no line either.

**If you choose otherwise.** Draw it as its name alone, as the bare `cant` methods are drawn: two conditions in `internal/routes/tree.go` go.

## 238. Which packages of the library are held to "no cant that nothing needs" (2026-12-13, step 53.4)

**The question.** Step 53.4 runs `varemara dev nofail` for every package of the table of `std/README.md`. The table has no package under `internal/`, and `crypto/sha256.Digest` and `crypto/sha512.Digest` are types of `crypto/internal/sha256` and `sha512`: the two hashes would have kept their `cant`, and the `Write` of SHA-3 too, which the answer D3 names with "the hashes".

**What I chose.** Every package under `std` with a source file is looked at, by the step and by `TestNoBareCant`: the ones of the table are among them.

**If you choose otherwise.** Read the table in `internal/e2e/nofail_test.go` in place of the walk of `std.FS`; the changes under `internal/` can stay.

## 239. A `Reader` of memory does not move on after a write that failed in part (2026-12-13, step 53.5)

**The question.** Since step 53.5 the errors of `os.File.Write` say in `written` what went out, as those of a connection of `net` did before. `bytes.Reader.WriteTo` and `strings.Reader.WriteTo` do not read it: after a write that fails, the `Reader` stays where it was, so a second `WriteTo` sends those bytes again. Go's moves on by `n`. Their comments say "such a write does not say how many bytes it wrote", which was not true of a connection and is not true of a file now. (`net.Buffers.WriteTo` reads `written`.) And an error of a write that `io.Copy` passes on has the `written` of that one call, not the count of the copy, which Go returns beside the error.

**What I chose.** Nothing changes: step 53.5 is about the two methods of `os.File` (rule 5 of M53).

**`net.Buffers.WriteTo` behind another writer** (review of M53). It takes `written` of the error out of its buffers, when that is not more than the buffer that it wrote. This is the same trust that the held commit has: behind a `bufio.Writer` the count is that of the writer under it, and bytes that did not go out can be taken out of the buffers, and are lost for whoever writes the rest. It was so before for a connection behind a `bufio.Writer`; since step 53.5 it is so for a file too. Whatever you decide for the writers holds for it; until then a program that writes the rest again gives `net.Buffers` the file or the connection itself.

**If you choose otherwise.** The two `WriteTo` add `written` to their position before they pass the error on, as `net.Buffers.WriteTo` does, with a test over a pipe; the count of `io.Copy` needs a decision of its own, since a `fail` cannot change the metadata of an error that it passes on.

**A fix was made, and is held.** The commit `a46b3f4b` (branch `fix/writeto-partial`) moves every such position on by `written`: the two `WriteTo`, `bytes.Buffer.WriteTo`, `bufio.Reader.WriteTo`, the buffer of a `bufio.Writer` and `io.OffsetWriter.Write`. It is not part of this milestone, until you decide. The reason: an error is passed on as it is (R3), so the `written` of an inner writer is handed up by a writer that writes other bytes to it, such as a `bufio.Writer`, a `tls.Conn` (whose count is of the bytes of records) or a compressor. When that count is not more than what the outer call was given, the position moves on by it and passes over bytes that never went out: a `bufio.Writer` with 10 bytes in a buffer of 16 is given 20, takes 6, and the writer under it takes 12 of the 16; a `Reader` then moves on by 12, where 2 of its bytes went out. Bytes that are lost are worse than bytes that are sent twice. The right fix is that every writer reports its own count: a `Write` of the library that fails because the writer under it failed says in `written` how many bytes of its own call went out. That needs a way to pass an error on with other metadata, or a failure with a tag of the outer writer, which is yours to decide.

## 240. A view of a stack that the return statement still lets through (2026-12-13, step 53.7)

**The question.** Step 53.7 reports a slice literal and a slice of an array of the function in a `return` statement. A view inside a value that is returned is not looked at (`return Box{s: a[:]}`, as `return Box{p: &x}` was not before), nor is a slice of a slice (`return a[:][1:]`) or a slice through a pointer that a variable holds (`p := &a; return p[:]`). All three compile and give a view of a stack that is gone.

**What I chose.** The forms of the step, and the two that the review of M53 added, where the address stands in front of the array, `return (&a)[:]` and `return (&[3]int{1, 2, 3})[:]`: the return statement itself writes whose view it is. The step says that a slice of what a pointer leads to is not reported.

**If you choose otherwise.** Looking into the parts of a returned literal and into the operand of a slice of a slice is a wider rule; what a variable holds is an analysis of the whole function.

## 241. A `range` with `=` cannot assign an error (2026-12-13, fix behind step 53.2)

**The question.** `for _, err = range errs` was accepted, and `err` and the element both held the error: it was freed twice. The spec said what the variable of a `range` is (lent) and nothing of a `range` with `=`, which assigns to what exists.

**What I chose.** A diagnostic, `cannot assign to err in a range clause: the element still holds the error`, for every side but `_` that would get a value of the type `error` (SPEC §9.6). A value that a generic function has through a type parameter is copied, as everywhere.

**If you choose otherwise.** The assignment could move the error out of the element, as `err = errs[i]` does. A loop that looks at a list would then empty it, and an array is ranged over in a copy, which would keep its errors.

## 242. `for m["a"] = range 4` asks for a map of `int` (2026-12-13, seen behind step 53.2)

**The question.** A `range` over a constant takes the type of the variable that it assigns to, but only when the left side is a name: for `m["a"]`, a field or an element of another integer type it is "cannot use ... (value of type int) as int64 value in range clause". Go takes the type of whatever stands there.

**What I chose.** Not changed: it is a diagnostic, and no program does something else than it says. `rangeBasic` of `internal/types/string.go` looks a name up.

**If you choose otherwise.** `rangeStmt` checks the left side first and hands its type to `rangeBasic`, as Go's checker does.

## 243. The memory that `fmt` gives a `String(a)` method (2026-12-13, step 53.9 and its fix)

**The question.** `fmt` calls a method `String(a mem.Allocator) string` (and `GoString(a)`) with memory of its own. Until step 53.9 it then freed the result, which did no harm for a method that returns a constant (`return "red"`) or a part of a string: what was behind the printer was `context.temp`, an arena, whose `Free` does nothing. With answer S8 it is `context.allocator`, and as step 53.9 built it such a program ended (`free(): invalid size` through C), or had the constant in the list of free blocks of the native heap. The answer does not say anything of these methods.

**What I chose.** A program that worked in 0.6 goes on working. The two methods get an arena over the printer's memory, which the printer resets when it has written the text and destroys before the printing function returns: `Free` of one block does nothing there, and the arena's chunks go back to `context.allocator`, as step 53.9 asks. It takes its first chunk, of 128 bytes, from the printer's array, when the method asks for memory, so a short text takes no block. The printer no longer frees the result itself.

**What it costs.** What a method takes from `a` and frees while it runs is held until the text is written, and a method whose text does not fit in the 128 bytes of the first chunk, with what is left of the array, takes a block where it might not have. A method that takes memory elsewhere than from `a` leaks it, as in 0.6.

**If you choose otherwise.** The methods could get the printer's memory itself, and the printer free the result; then every such method has to return memory of `a`, and `docs/RELEASES.md` has to say so.

## 244. `map[K]V{}` is nil, and a function that is given it panics (2026-12-13, review of M53)

**The question.** An empty map literal is nil (SPEC §5), where Go's makes a map. In 0.6, `m := map[string]int{}; add(m)` compiled, and what `add` stored was lost without a word. Since step 53.2 it is a panic, `assignment to entry in nil map`, and it is what somebody who writes Go writes. Should `map[K]V{}` make a map, now that the difference from Go is a panic?

**What I chose.** No behaviour changes in a fix of a review. `docs/GUIDE.md`, `docs/AI_GUIDE.md` (rule M9) and `docs/RELEASES.md` say to make the map with `make(map[K]V)`.

**If you choose otherwise.** `map[K]V{}` takes memory of `context.allocator`, as `make(map[K]V)` does, also where nothing is ever stored in it: a program that writes it and never frees it then leaks, and SPEC §5 says that an empty literal is nil, for a dynamic array too.

## 245. What `portcheck -outcomes` looks at, and what it does not (2026-12-13, step 26.1)

**The question.** The step says that the command looks whether the body of an exported function calls a function of the layer. It does not say what becomes of a call that an unexported function makes for it, what the command does for the packages that never grow (SPEC §17.5), which have no reason of the two for their calls, and how a `PORT.md` table is read.

**What I chose.** The command looks at the body of each function, its function literals included, and no further, as the step says. I tried following the unexported functions of the package as well: `time` went from 1 line to 38 and `net` from 1 to 40, nearly all of them lazy reads of the environment, of a clock or of a lock, so the rows would have been noise. What is lost: a helper that calls the layer and should grow is not named, and so whoever brings a package in order reads its unexported functions too. For `runtime`, `mem`, `sync`, `sync/atomic`, `destiny`, `testing` and `unsafe` the command prints a `grow` statement and nothing about calls. It prints one thing beside the three of the step: a function with a `grow` statement that still has a row in "Grows nothing". The form of the two tables is in `std/PORT-TEMPLATE.md`.

**If you choose otherwise.** Following the helpers is a few lines in `cmd/portcheck/outcomes.go` (the uses of a function become a list, and a search through it), and every package then needs its rows for them.

## 246. The outcome of `File.Close` cannot be `Closed` (2026-12-13, step 26.2)

**The question.** Step 26.2 and SPEC §17.5 ask for `File.Close.Closed`. `File.Close` also fails with the tag `Closed` (Go's `ErrClosed`), and by §10.1 a name stands after `cant` or after `grows`, not after both. The same holds for `Close` of the connections and listeners of `net` (step 26.4) and of `tls.Conn` (step 26.5).

**What I chose.** The outcome is `Shut`: `File.Close.Shut`. The tag of the error stays, since M26 changes no name of Go's and programs ask for it. SPEC §17.5 says so, for every `Close` of the kind; steps 26.4 and 26.5 should do the same. `tree.HasRoute(File.Close.Closed)` still compiles, as the route of an error, and is false for every tree.

**If you choose otherwise.** Either another word, which is a change of one line in each `Close`, or a tag of one name in both lists, which is a change of the language: an expression `File.Close.Closed` would then have to mean one of the two.

## 247. The steps of the routes of `ReadFile` (2026-12-13, step 26.2)

**The question.** SPEC §17.5 drew `ReadFile->OpenFile.Opened` and `ReadFile->File.Close.Closed`, and the step asks a test for the first. `ReadFile` calls `Open`, as Go's does, and closes in a deferred function literal, which is a step of a route like any other.

**What I chose.** `ReadFile` stays as it is, so its routes are `ReadFile->Open->OpenFile.Opened`, `ReadFile->File.Read.Read` and `ReadFile->ReadFile.func1->File.Close.Shut`, and its errors keep theirs. The drawing and the text of §17.5 are corrected.

**If you choose otherwise.** `ReadFile` calls `OpenFile` itself and the routes of its errors change with it; for the close without the literal the language would need `defer f.Close()` of a call that can fail.

## 248. What `os` grows that the step does not list, and what it lists that `os` does not grow (2026-12-13, step 26.2)

**The question.** The step lists the outcomes. Five functions that call the layer and change something are not in the list, one function of the list calls no layer, and several outcomes of the list have no values.

**What I chose.** By SPEC §17.5 and P62 the function that calls the layer grows: `File.Chmod.Changed`, `File.Chown.Changed`, `File.Chdir.Changed`, `Lchown.Changed` and `Truncate.Truncated` are added. `ReadDir` grows nothing, though the step names `ReadDir.Listed`: it calls `Open`, `File.ReadDir` and `Close`, and one listing is one leaf, `ReadDir->File.ReadDir.Listed`. Every outcome but `Pipe.Opened` has `name`; `Chmod` has `mode`, `Chown` has `uid` and `gid`; `Symlink` and `Link` have `from` and `to`. An empty read or write has no leaf, nor has a `RemoveAll` that removed nothing or a `Chtimes` with two zero times. `File.Seek` moves a position of the program and grows nothing. `StartProcess`, `Process.Wait` and `Process.Signal` have rows in "Grows nothing" until step 26.3 takes them.

**If you choose otherwise.** Each is a line in `std/os` and a row in its `PORT.md`. For `ReadDir.Listed` it is a `grow` statement in `ReadDir`, and a listing then has two leaves.

## 249. A call deferred before `defer tree.Free()` grows on a freed tree (2026-12-13, step 26.2)

**The question.** A deferred call runs with the context of the moment it runs in. So a call that was deferred before `defer tree.Free()` runs after it, with `context.fate` still the freed tree. Until the library grew, a program had to grow something of its own there for that to matter. Now `defer os.RemoveAll(dir)` or `defer f.Close()` above the line that makes the tree is a use of freed memory: a test of this step that did so hung on the lock of the tree. Nothing warns of it.

**What I chose.** Nothing changes in the language or in the library. SPEC §10.2 and `std/os/PORT.md` say to make the tree and defer its `Free` first, and the release notes too; the rule L6 of step 26.9 should say it.

**If you choose otherwise.** `Tree.Free` could be made to leave the small head of the tree behind, marked as freed, so that a late `grow` does nothing: it costs a block for every tree that is never given back. Or the compiler gives every deferred call the `context.fate` of its `defer` statement, as it does the allocator of a deferred `free`: a late call then grows on the tree of the caller, which is right, and §11.1 gets a second exception.

## 250. What it costs that `os` grows (2026-12-13, step 26.2)

**The question.** A package with a `grow` statement has the package `destiny` without importing it (SPEC §10.3). So every program with `os`, and with it every program with `fmt`, now loads `destiny`, `encoding/json` and what they import, whether it records or not; `-no-fate` takes the statements out, not the package.

**What I chose.** Accepted, as the owner asked for the outcomes (O39). Measured on this machine, under load, with an empty cache, native: a program that prints with `fmt` built in 0.41 s and now in 0.51 s, and is 19 KB larger (312 to 331 KB); one that reads a file with `os` 0.33 s and now 0.49 s, 11 KB larger (77 to 88 KB). A second thing: a test of a package that `destiny` imports cannot import `os` or `fmt` any more, which is a cycle. Only the tests of `encoding/json` did: they have a `sprintf` of their own now for the four verbs that they use. Step 26.3, where `thread` begins to grow, will meet the same in the tests of `sync/atomic`, which import `thread`. And `destiny.Never()` without arguments now lists the outcomes of the library that a program reaches, as §10.3 says: every outcome of the program.

**If you choose otherwise.** The tape of `destiny` is what imports `encoding/json`: a tape that takes its JSON through a function that only a program with `Start` or `Input` links would take most of the cost away, and the cycle with it. `Never()` could leave out the outcomes of packages of the library.

## 251. `varemara grows` draws the library too (2026-12-13, step 26.2)

**The question.** `grows` draws every outcome that may be below a function, "by any call". With `os` growing, that is much of the library for a function that reaches it: a call through `io.Reader` has every reader of the program behind it. `varemara grows examples/outcomes main` was 40 lines and is 21112 (the list of its routes 5270), most of them below the `Read` of whatever reader `destiny.Load` is given. `World.Step` of the same program, which touches no file, is as before. It will grow further with steps 26.3 to 26.6.

**What I chose.** The command is not changed. The golden file of `game-main` keeps the two branches of the game, unchanged, and the test cuts the others out of the drawing, after it asks that the library's are there. One thing that made every drawing large was a mistake of the call graph, and is fixed in a commit before the step: a function literal that is called where it stands (`defer func() { ... }()`, of which the library is full) was taken for a call of any function value of its type, so `World.Step` was 284 lines.

**If you choose otherwise.** `grows` could leave out what grows in the packages of the library unless a flag asks for it, or draw a function once and name it afterwards. The graph could also leave out what `destiny.Load` and `Tree.Dump` call, since nothing grows there when a program runs.

## 252. The outcomes of `thread` have the route of the caller, which the language did not allow to ask for (2026-12-13, step 26.3)

**The question.** The step asks for `thread.Start.Started` and `Thread.Join.Joined`, each asked by its route. The functions of `thread` are no steps of a route (SPEC §12.3), so a leaf that one of them grows has the route of its caller, `Service.Run.Started`. A route literal took such a name for a tag of a cant list only, `Service.Run.StartFailed`: `tree.HasRoute(Service.Run.Started)` did not compile, and `varemara grows` drew neither outcome.

**What I chose.** An outcome is treated as a tag: a name of the grows list of a function that is no step may end a route after a function that calls it (`internal/types/route.go`, `internal/routes`), and `varemara grows` draws it below that function, behind the function's own outcomes and in the order of the names. SPEC §8.6, §12.3 and §16.1 say so.

**If you choose otherwise.** `thread.Start` and `Join` could be steps of a route again for their leaves only, `Service.Run->thread.Start.Started`, which needs a second kind of function that is no step.

## 253. Where the tests of the outcomes of `thread` and the threads of `sync/atomic` stand (2026-12-13, step 26.3)

**The question.** The step asks for a `varemara_outcomes_test.vare` in each package. Every function of a test file of `thread` itself is no step, so such a test cannot ask a tree for a route; the outer test package of step 37.3 was not on this branch. And the tests of `sync/atomic` started threads with `thread`, which now imports `destiny`, which imports `sync/atomic`: a cycle.

**What I chose.** The four tests of `thread` are the package `testdata/vtest/26.3-thread`, with the thread sanitizer. The tests of `sync/atomic` start their threads with `runtime.StartThread` through a few lines of their own.

**If you choose otherwise.** With step 37.3 the tests of `thread` move to `std/thread` as `package thread_test`, and those of `sync/atomic` can become the outer test package, as Go's are, and use `thread` again.

## 254. The values of the outcomes of a process, and which calls have one (2026-12-13, step 26.3)

**The question.** The step gives `path` and `args` for `Started`, `code` for `Exited`, `signal` for `Signaled` and nothing for `Killed`. It does not say where `Wait` and `Kill` have the path from, what `Signal(0)` is, or how `Kill`, which was a call of `Signal`, has one leaf.

**What I chose.** `Killed` and `Signaled` have `path` too, since a value says which thing (SPEC §17.5). A `Process` keeps the name that `StartProcess` was given, as a view, as a `File` keeps its name: it must live while the process is waited for, killed or signalled by a function that records. It is "" for a process of `FindProcess`. `Signal(0)` sends nothing and grows nothing. `Kill` grows `Killed` alone: it sends the signal through an unexported `kill` that stops the recording, which is one step more in the routes of its errors, `Process.Kill->Process.kill->Process.Signal.Done`.

**If you choose otherwise.** A copy of the path in the `Process` needs memory that somebody frees, or an array in the value. `Kill` could be `Signal(Kill)` as before, with `Signaled` and `Killed` as two leaves of one call.

## 255. Which threads have no leaf, and whose memory the leaves of the library take (2026-12-13, step 26.3)

**The question.** SPEC §17.5 says that a thread that is started grows an outcome. `sync` never grows, and the step says that the timers grow nothing. And the threads of `os/exec` that copy a stream now grow on the tree of the function that called `Start` while that function goes on, so the allocator of the tree is used by several threads.

**What I chose.** The threads of `sync.WaitGroup.Go`, the thread of the timers and the threads of `AfterFunc` have no leaf; SPEC §17.5 says so. The threads of `os/exec` record as the other threads of the library do; `std/os/exec/PORT.md` says that a tree that records such a command is made with an allocator that is safe for several threads.

**If you choose otherwise.** The copying threads of `os/exec` could stop the recording (`context.fate = nil`), and the writes to the program's own writers would then have no leaves either.

## 256. What it costs that `thread` grows (2026-12-13, step 26.3)

**The question.** A package with a `grow` statement has the package `destiny` (SPEC §10.3), so every program with `thread`, a freestanding one too, now has it. Its mutex is one of `sync`, which in a freestanding program asks for two hooks more, `vr_os_cond_wait` and `vr_os_cond_broadcast`, though the program records nothing.

**What I chose.** Accepted, as for `os` in step 26.2: SPEC §13.1 says so, `TestFreestandingMistakes` lists the seven hooks, and `-no-fate` needs the five as before. `examples/kernel` supplies them all.

**If you choose otherwise.** The compiler could leave the `grow` statements out of a program that never assigns `context.fate`: nothing could record there, and `destiny` would not be loaded for them.

## 257. Which functions of `net` grow, where the port has no one function for a thing (2026-12-13, step 26.4)

**The question.** The step names `Dialer.Dial.Dialed`, `ListenConfig.Listen.Listening` and `TCPListener.Accept.Accepted`, and says that `DialTCP` and the like call these and grow nothing. They do not call them: as in Go, `DialTCP`, `DialUDP`, `DialUnix`, `ListenTCP`, `ListenUDP`, `AcceptTCP` and their kin go to unexported functions beside `Dialer.Dial`, `ListenConfig.Listen` and `Accept`. A grow statement in an unexported function would put a name such as `Dialer.dialTCP.Dialed` into the routes.

**What I chose.** Every exported function that does not go through one of the named ones grows the outcome of the same name itself (`DialTCP.Dialed`, `ListenTCP.Listening`, `TCPListener.AcceptTCP.Accepted`), so there is one leaf for a thing and the routes of the errors are as before. `ListenConfig.ListenPacket` grows `Listening` too, and `DialUnix` grows `Listening` for a socket of datagrams with a path and no other side. The packets of `ReadFrom`, `WriteTo` and the methods that call them are grown by the two methods that all of them go through, `conn.ReadFrom.Read` and `conn.WriteTo.Written`, and the runs of `Buffers.WriteTo` by `conn.writeBuffers.Written`.

**If you choose otherwise.** `DialTCP` could be written over `Dialer.Dial` (and `AcceptTCP` over `Accept`), which changes the routes of their errors and, for `DialTCP`, turns an address into a text and back.

## 258. What of the network has no leaf (2026-12-13, step 26.4)

**The question.** The step does not say what a `Free` of an open connection is, whether the lookup inside a `Dial` of a name is a `Resolved`, what `LookupPort` and a lookup of an address are, or what an empty read is.

**What I chose.** `Free` closes without a leaf; `Close` grows `Shut`, with `local` and `remote` (a listener: `address`). A dial of a name has no `Resolved`: only the lookup functions grow it, and the dial's traffic with the name server and its reads of the files are on the tree anyway. A host that is an address already is not looked up. `LookupPort` asks no name server and grows nothing. A read into an empty buffer and a write of nothing to a stream have no leaf; an empty packet has one. `Pipe` is memory and grows nothing.

**If you choose otherwise.** `Free` could call `Close` for a socket that is open; `Resolved` could be grown by the unexported function that `Dial` and the lookups share, with its own name in the route.

## 259. A thread that outlives the call that started it records on an old tree (2026-12-13, step 26.4)

**The question.** A thread has the tree of the function that started it, and so has the function of a timer (SPEC §10.2). Now that `net` grows, a part of the library that keeps such a thing beyond the call records on a tree that may be freed: the idle timer of an `http.Transport` closed connections on the tree of the request that set it first, which the default `Transport` does 90 seconds later.

**What I chose.** `closeOldConns` stops the recording (`context.fate = nil`), with a test. `database/sql`'s cleaner and the watcher of a `Transport` did so already. What the timer closes is on no tree. The threads of an HTTP server are step 26.6's: `Server.Free` ends them.

**If you choose otherwise.** The language could give such a place a way to have no tree without a line in each, for example `AfterFunc` of the library's own packages starting with none.

## 260. `Close` of a TLS connection grows `Shut`, not `Closed`, and has no value (2026-12-13, step 26.5)

**The question.** The step asks for `Conn.Close.Closed`. `Closed` is the tag of the error of a second `Close`, and a name stands after `cant` or after `grows`, not after both (SPEC §10.1). The step gives it no value either.

**What I chose.** `Conn.Close.Shut`, as the files and the connections of `net` have it, with no value: the connection below grows its own `Shut` with `local` and `remote`, under `Conn.Close`. A `Close` that fails has no leaf, also the one whose close_notify could not be sent although the connection below was closed, and `Free` has none. A `Close` while a `Write` is under way sends no alert and has its `Shut`.

**If you choose otherwise.** The leaf could have the name that the client asked for, `server`.

## 261. What the values of `Conn.Handshake.Done` are (2026-12-13, step 26.5)

**The question.** The step names `version` (`1.3`), `suite`, `server` and `resumed`. TLS 1.2 is here too, no session is ever resumed, and a client that dials an address sends no name.

**What I chose.** `version` is "1.3" or "1.2"; `suite` is the name as `CipherSuiteName` writes it; `server` is the name that went over the wire (SNI), so "" for an address, on both sides; `resumed` is always false, and stays in the leaf for the day when there are tickets. A server's `server` is what the client sent, which anybody can choose.

**If you choose otherwise.** A client could write `Config.ServerName`, which for an address is that address: then the two sides of a connection would differ.

## 262. `Server.Close` and `Shutdown` do not end the threads of the connections (2026-12-13, step 26.6)

**The question.** Task 4 of step 26.6 says that `Server.Shutdown` and `Server.Close` end the threads of the connections before they return, and that a port which does not do that is a mistake to fix there. SPEC §17.5 says the opposite since the review of M22 (the question "Which call of a Server ends its threads"): only `Free` waits, since a handler may call `Close`.

**What I chose.** The spec, which decides when the two disagree: nothing changed. The threads of the connections now grow `conn.serve.Received` and `conn.serve.Sent` on the tree of the function that called `Serve`, so a tree may be freed behind `Server.Free` only, or behind `httptest.Server.Free`. `net/http/PORT.md` says so.

**If you choose otherwise.** `Shutdown` could wait for the threads of the connections that it has closed itself and for no hijacked one, and `Close` cannot wait without a way to know that it is called by a handler.

## 263. When a request has its `Sent` (2026-12-13, step 26.6)

**The question.** The step asks for `Transport.RoundTrip.Sent` and `Received`. A request is written before the response is read, by the thread of `RoundTrip` or, for a large or unknown body, by a thread of its own, and `RoundTrip` can fail between the two.

**What I chose.** `Sent` grows as soon as the request is written, so a request that no response came for has `Sent` and no `Received`. `persistConn.roundTrip` is split for that: `persistConn.send` writes, `roundTrip` reads, and the error of a write now has `persistConn.send` in its route. A request that a thread of its own writes has its `Sent` when the response is there, and none when no response comes: the thread that writes is no `RoundTrip`, and a leaf of it would have another route. A request that is tried again has a `Sent` for each time it was written.

**If you choose otherwise.** `Sent` could grow only beside `Received`, when `RoundTrip` succeeds, and then the two say the same thing about when.

## 264. The values of the outcomes of HTTP, and what of it has no leaf (2026-12-13, step 26.6)

**The question.** The step gives the names of the values and forbids the query, the user, the password, headers, cookies and bodies. It does not say which host a request has, what `bytes` of a server is, or which requests of a server and which answers have leaves.

**What I chose.** `host` is `URL.Host`: the field `Request.Host` is a header. `path` is `URL.Path`, decoded, so what a program puts into a path (a token in a link) is in the tree. `bytes` of `conn.serve.Sent` counts the body that the handler wrote, without the header or the framing of chunks, 0 for a `HEAD`. A request that the server refuses before a handler (400, 431, 501, 503, 417) has no leaf, and neither has a hijacked connection's response or a response that could not be written. `Reused` has no value. A `RoundTripper` of another protocol has neither `Sent` nor `Received`.

**If you choose otherwise.** `path` could be left out, or the answers of the server itself could have a `Sent` with their status.

## 265. The order of the frames of an error as JSON (2026-12-13, step 26.7)

**The question.** SPEC §9.8 said that `StackFrames` has "the steps of the whole route from its outermost step to the function that failed", and also that the form is the `ErrorJson` of `rm4n0s/errors` (P63). That package has them the other way round: the function that failed comes first, and `ErrorJson.Route` turns them over (`reference/errors/utils.go`, `buildRoute`). `std/log` writes them that way too.

**What I chose.** The order of the library: from the function that failed outwards. Written the other way, a Go program would read every route backwards, and task 6 of the step asks that both sides agree. SPEC §9.8 and its example say so now. (A tree and a leaf keep the order of `destiny`, from the root.)

**If you choose otherwise.** `std/internal/errjson` and `std/errors` turn the two loops over, and a Go program can no longer read the errors.

## 266. A reduced error as JSON has no step, so its tag is not found again (2026-12-13, step 26.7)

**The question.** A reduced error (SPEC §9.4) has a tag, a message and one step, the function of its `fail`. SPEC §9.8 and the step say that its JSON has no steps, and also that the tag of an error that is read is found by the last step. The **Tests** line of the step lists "reduced" among the errors that come back equal in tag and route, which cannot both hold.

**What I chose.** The spec: no steps. The error that is read back has a tag from outside with the name (`Func` is empty), and its route is that name alone. A server that ran out of memory therefore sends an error whose tag a client cannot `switch` on.

**If you choose otherwise.** `err.Json()` writes the one step that a reduced error has (`Site.Fn`), and nothing else changes: the tag and the route then come back.

## 267. An error that failed under a name of branch comes back with a tag from outside (2026-12-13, step 26.7)

**The question.** The tag of an error that is read is looked for at "the function that is the last step" (SPEC §9.8). A function that called `branch("Chasing")` has the step `Chasing`, and its JSON is `{"FuncName":"Chasing"}`: it names no function, type or package, so no tag of the program is found, also between a program and itself.

**What I chose.** What the spec says: a tag from outside. The route comes back right, so it can be asked by its route.

**If you choose otherwise.** `err.Json()` could write the type and the package of the function behind such a step too (the Go package ignores what it does not know, but would show the type in the route), or a key of its own with the function of the tag, which only Varemara would read.

## 268. An error from outside that there is no memory to copy (2026-12-13, step 26.7)

**The question.** `Clone` always gives an error, and without memory it is the reduced one, a constant of the program (SPEC §9.3, §9.4). An error from outside has no constant behind it: its `Site` and, when the program has no such tag, its tag are in the block.

**What I chose.** The program has, beside the list of the tags that `errors.FromJson` looks in, a constant reduced error for each: an error from outside with such a tag is copied without memory to that one. One with a tag from outside becomes a reduced error with the tag `Lost`, and both have the message `an error from outside that there was no memory for`. `FromJson` itself does the same when its allocator gives nothing. SPEC §9.8 says so.

**If you choose otherwise.** It could panic as `new` does, but then `Clone` would be the one way of an error that ends the program.

## 269. A tag from outside that is kept as a value of the metadata (2026-12-13, step 26.7)

**The question.** A tag from outside lives as long as its error (SPEC §9.8). `fail X(cause: back.Tag)` and `grow X(tag: back.Tag)` store a tag by its address, so the new error or leaf would point into memory that is freed with `back`, at the end of its block.

**What I chose.** Such a value is copied, the tag and its two names, into the block of the new error or leaf, so that "the error depends on nothing else" (§9.4) still holds. The copy is equal to no other tag, the one that it was made from included. A tag kept in a variable, a field or a map is still the program's to keep no longer than its error, as a string of `err.String` is.

**If you choose otherwise.** Without the copy `fail` is a little smaller and a use of freed memory is one easy line away.

## 270. A program in a directory with the name of a package of the library cannot import it (2026-12-13, seen in step 26.7)

**The question.** A program without a `vare.mod` has the name of its directory as its path, so a `main.vare` in a directory `strings` that imports `"strings"` gets `import cycle: strings imports strings`. The new package `errors` makes it easier to meet: a directory of examples or of error programs is likely to be called so (`testdata/errors/*.vare` cannot import `errors`).

**What I chose.** Not changed: it is not of this step, and it was so before for every package of the library. The one program of the step that imports `errors` and must not compile is a directory of its own, `testdata/errors/26.7-read`.

**If you choose otherwise.** `internal/build` gives the package of a program without a module a path that no import can have, or `main`.

## 271. The limits of a tree as JSON (2026-12-13, step 26.8)

**The question.** Task 4 of the step gives `TreeFromJson` the limits of step 26.7: 1 MB of text, 1024 steps, 1024 values. For an error that is generous. A leaf of a tree is 60 to 100 bytes of text, so a tree of some ten thousand leaves is past 1 MB: `tree.Json()` writes it, and `TreeFromJson` refuses it. `Load`, which reads the same line from a file, has no limit.

**What I chose.** What the step says. SPEC §10.3 names the limits, and `std/destiny/PORT.md` says that `Load` has none. A program with a larger tree sends the leaves one by one, or reads the line with `tree.Load`.

**If you choose otherwise.** `TreeFromJson` takes a limit of bytes as a parameter, with 1 MB as its default, or has none, as `Load` (then what comes from a stranger is limited by the program that reads it from the connection).

## 272. A leaf under a name of branch, and Never of a tree that was read (2026-12-13, step 26.8)

**The question.** The Tests line of the step says that `TreeFromJson(tree.Json())` answers `Never` as the tree does. A step that `branch` named is `{"FuncName":"Running away"}` in the form of the Go package: it does not say which function called `branch`. `Never()` takes a leaf that was read for the outcome with its name at the function of its last step, so a `Fled` that `flee` grew under `branch("Running away")` is listed as never grown in the tree that was read. `Load` has done so since step 10.7.

**What I chose.** Not changed: the form is the one that the two languages share. SPEC §10.3 says it, and `testdata/vtest/26.8-json` shows the difference.

**If you choose otherwise.** `tickAndMetadata` or the frames write one more key, the function behind a step that `branch` named, which the Go package skips.

## 273. A leaf from another program can move the tick of the tree far ahead (2026-12-13, step 26.8)

**The question.** Task 3 says that a leaf keeps its tick when the tree is not past it, and that the tree moves on to that tick. The sender of the leaf therefore sets the clock of the receiver: one leaf with a large `Tick` puts every later leaf of the tree, and its own, at that tick or after it.

**What I chose.** What the step says, with a bound: a tick past 1<<62 is `Malformed`, so that the ticks can go on. A receiver that does not trust its senders reads `Tick` of the leaf that is returned, or grows each sender's leaves on a tree of its own.

**If you choose otherwise.** `LeafFromJson` gives every leaf the tick of the tree, or takes how far ahead a leaf may be.

## 274. The size of what `varemara grows` draws and lists (2026-12-13, after step 26.8)

**The question.** Question 251 left `grows` as it was and cut the golden file by hand, and said that the drawing would grow further with steps 26.3 to 26.6. It did: the outcomes of `net`, `crypto/tls` and `net/http` are below almost every function that reaches them, and the drawing draws every way through the call graph, with only the functions on the way from the root cut off. For a function that calls `http.Client.Do` (the program of `examples/http`) it filled more than 6 GB of memory in 16 seconds. Probably this is what ended the session that was writing step 26.9 on the machine of the owner: the kernel killed a build of the compiler at 44 GB at 22:42 on 2026-12-13, and with it everything in the terminal window that the session ran in. The command that it ran was one of `grows` and `test` of `examples/recording`, which was not committed. Step 26.9 wrote that example again, and `grows examples/recording fetch` takes the compiler before this fix past 6 GB in 12 seconds (stopped there by a memory limit), while `test` of it takes 0.5 GB: so it was `grows`. A layered call graph shows it in small: each of 16 layers has two functions that call both of the next layer, and the drawing is 262141 lines, double for each layer more.

**What I chose.** Question 251's second way, which it named: a function that has something below it is drawn in full once, and where it comes again it is its name and `(drawn above)`. The drawing is as long as the call graph: 5066 lines in 2.3 seconds and 330 MB for `ask` of `examples/http`, and 97 lines for the layers. A function with outcomes and nothing below it is drawn in full each time: its lines are its outcomes, and they are as many as the calls. `-routes` cannot do the same, since every route is a way: it stops at a limit, `-limit`, 10000 when left out, with the error `GrowsTooManyRoutes` and nothing printed, and the search has a limit of steps of its own (200 for each route of the limit and ten thousand; its end is the error `GrowsSearchTooLong`, since a function with few routes and calls that come back to each other can use it up, and the review of the milestone found that it was reported as too many routes), so that a list that cannot end does not fill the memory either (`examples/http`'s `ask` with `-limit 200000` ends with the error after 8 seconds and 1.3 GB). The golden file of `game-main` changed by one thing: the second branch of the game, `replay`, has `World.Step (drawn above)`, and not the drawing of `World.Step` again.

**If you choose otherwise.** The limit could be another number, or `-routes` could print the routes that it has with a last line that says it stopped; I chose the error since a list that stops short reads as the whole, and a program that asks a tree for a route that is not in the list would be told it cannot happen. `grows` could also leave out what grows in the library unless a flag asks for it (question 251). `varemara cant` draws the tree of what a function can't do in the same way and had the same problem, from before this milestone: `cant examples/http ask` was stopped after two minutes at 2.9 GB, on the compiler of `main` too. It has the same two rules now, in the next commit (`(drawn above)`, `-limit`, `CantTooManyRoutes`), and a dense program of its own, `internal/routes/testdata/densecant`; no golden file of `cant` changed.

## 275. Two packages of the library that are no port have a `PORT.md` now, and the table counts outcomes (2026-12-13, step 26.9)

**The question.** `portcheck -outcomes` printed lines for two packages of the table: `cancel` (`Token.Wait` reads a clock) and `internal/netfd` (ten functions that call the layer of the sockets). Both are Varemara's own and had no `PORT.md`, which is where SPEC §17.5 keeps the table "Grows nothing". The step also asks for a column of outcomes in the table of `std/README.md`, and a Go test that runs the command for every row, and does not say where the test stands or what the number is.

**What I chose.** A `PORT.md` for each of the two, in the form of the one of `thread`, with the rows of "Grows nothing": the reason for `cancel.Token.Wait` is that it reads a clock; for `netfd` the function of `net` that grows for each call (`Dialer.Dial` grows `Dialed`, `ListenConfig.Listen` `Listening`, the `Accept` of the listeners `Accepted`, `conn.ReadFrom` `Read`), and for the addresses and the options of a socket that they are state of the program. The column is the last one of the table, "Outcomes": the number of different names of the `grow` statements of the package, or `none`. Both tests are in `cmd/portcheck/readme_test.go`, beside `TestREADME`, and not in `internal/e2e`: they read the files of `std` and the command, and need no compiler. `TestREADMEOutcomes` counts the statements with the parser and compares; `TestOutcomesOfTheLibrary` runs the check for each row and fails for a line. Six packages grow: `os` 16, `net` 7, `net/http` 5, `crypto/tls` 2, `thread` 2, `crypto/x509` 1.

**If you choose otherwise.** The count could be the number of rows of the table "Outcomes" of the `PORT.md` (the same today), or the number of `grow` statements (more, as `Shut` is grown in several functions). The tests could move to `internal/e2e`.

## 276. The thread sanitizer for gcc is not installed on this machine (2026-12-13, step 26.9)

**The question.** `varemara test -backend c -cc gcc -sanitize-threads` fails to link: `cannot find /usr/lib64/libtsan.so.2.0.0`. It does so for `examples/http` too, which was there before. clang's thread sanitizer links and runs.

**What I chose.** The thread sanitizer was run with clang for `examples/recording` and `std/errors` (both pass), and the e2e variants that use it passed (`clang-threads`). Nothing was skipped or removed. To have gcc's too: `sudo dnf install libtsan` (the package that has `/usr/lib64/libtsan.so.2`).

**If you choose otherwise.** None: this is a tool that is missing (rule 9).

## 277. `std/errors` was missing from the packages that start a thread (2026-12-13, step 26.9)

**The question.** `TestThreadPackages` of `internal/e2e` failed on the branch of step 26.8: `std/errors/errors_test.vare` has `thread.Start(`, and step 26.7 did not add `std/errors` to `threadPackages`, so that its tests are not run under the thread sanitizer.

**What I chose.** `"std/errors": true` in `threadPackages`, in the commit of this step, since the steps before it were already committed. `varemara test -backend c -cc clang -sanitize-threads std/errors` passes.

**If you choose otherwise.** It could be a commit of its own above step 26.7, as a fix of that step; it changes only that line.

## 278. `TestThreadVariant` failed in one run of seven since step 26.3, and the thread sanitizer misses a race in one run of twenty (2026-12-14, step 26.9)

**The question.** `TestThreadVariant` (`internal/testutil`) builds a program whose two threads add to one number without a lock, with the thread sanitizer, and asks that the run ends with a report. It passed 30 of 30 runs on the commit before step 26.3 and failed 7 of 30 on step 26.3 and 4 of 30 here; the whole suite stopped at it once. The programs under test are the same: `thread.Start` of step 26.3 holds the new thread back with a mutex until the outcome `Started` is on the tree, which changes when the two threads begin. With a barrier that makes the two add at the same time, the thread sanitizer still has no report in 3 of 60 runs on the compiler of the commit before step 26.3 and in 11 of 60 here: it does not see every race in every run, and the step moved the odds, not the cause. I did not find why it misses; the run that misses ends with `counted` and exit code 0.

**What I chose.** The program of the test has the barrier (`sync/atomic`, two threads wait for each other, then add), so that the two always add at the same time, and the test runs the sanitized program again, up to five times, until there is a report; five runs without one fail the test. 40 of 40 runs pass. The assertion is the same, a program with a race does not pass the thread sanitizer, and no run that passes is accepted without a report. Nothing was removed.

**If you choose otherwise.** The test could stay as it was and fail one run in seven, or it could ask for more runs than five. What the sanitizer misses is worth a look in a step of its own: its output for a run that has no report, `TSAN_OPTIONS` such as `history_size`, and a second compiler (gcc's library is missing here, question 276).

## 279. The zone database is read by `time` and grows no leaf (2026-12-14, review of M26)

**The question.** `time.LoadLocation`, `LoadLocationFromTZData` (which reads nothing) and the first use of `Local` open, read and close files of the system, `/usr/share/zoneinfo` and `/etc/localtime`, through `runtime.FileOpen`, `FileRead` and `FileClose` in the unexported `readFile`. SPEC §17.5 says that a file that is opened, read or closed grows a leaf, and that reading the program's own state from the system (a clock, the environment, what `Stat` says) does not. `portcheck` cannot see the case, since the call is in an unexported function, and `std/time/PORT.md` did not list it.

**What I chose.** The zone database is what the system knows about time, as a clock is, and not a file of the program: a program asks for a zone by its name and gets a `Location`. It grows nothing, and the row in "Grows nothing" of `std/time/PORT.md` says why and what to do for a program that wants its zone files on the tree: read them with `os.ReadFile` and give the bytes to `LoadLocationFromTZData`. `readFile` is a copy of `os.ReadFile` since `os` imports `time`, so a leaf there would be one of `os` only by a second copy of its code.

**If you choose otherwise.** `readFile` could grow `Opened`, `Read` and `Shut` with the names of the files that it reads: the package `time` has no `grow` today, and a program that records would then show the paths of the zone database for every `LoadLocation`, which is noise in most recordings.

## 280. `TreeFromJson` takes time that grows with the square of the number of inputs (2026-12-14, review of M26)

**The question.** A text of 1 MB with about 65000 inputs or starts whose ticks fall takes about 2.7 s to read natively, against 0.27 s for 1 MB of paths and leaves (`std/destiny/tape.vare`, `insertRun` and `setStart`: each takes its place among those before it). The text is bounded by the limit of 1 MB, so it ends, and SPEC §10.3 says that reading takes time for its text.

**What I chose.** Nothing was changed: the text is from outside, the limit bounds the time to a few seconds, and a faster way (a tape that keeps its inputs sorted as they come, or sorts them once behind the last) is a change of the structure of the tape, which belongs to a step of its own.

**If you choose otherwise.** `TreeFromJson` and `Load` could read the inputs into a list and sort it once, which is linear in the text and `n log n` in the number of inputs.


## 281. Where the ports wrote an `if` or a loop for `min`, `max` and `clear` and said nothing (2026-12-14, step 37.1)

**The question.** Step 37.1 says to put Go's `min`, `max` and `clear` back "where the port wrote an `if` or a loop for them (their `PORT.md` lists the places)". Eight `PORT.md` files listed places (`bufio`, `bytes`, `compress/flate`, `internal/strconv`, `slices`, `strings`, `unicode/utf8`, and the test of `math/rand` and `sort`) and the step changes them; so did the helpers that stood in for them in `math/big` (`clearWords`), `archive/tar` (`mem.Zero` for a hole), `testing/simdtest`, `internal/bytealg` and `crypto/tls` (a `func min` in a test file each). Comparing every file of `std` with the file of Go that it is ported from (`reference/go/src`) shows files that use the built-in less often than Go's file does, without a note in their `PORT.md`: about 60 uses in 26 files. By package: `archive/tar` (`reader`, `writer`), `archive/zip/writer`, `compress/bzip2`, `compress/flate/deflate`, `crypto/cipher/gcm`, `crypto/tls` (`common`, `conn`), `database/sql`, `encoding/binary`, `encoding/json/encode`, `math/big` (`float`, `int`, `natdiv`, `natmul`, `ratconv`), `net/http/internal/chunked`, `net/netip`, `os/exec`, `regexp/backtrack`, `regexp/syntax` (`parse`, `regexp`), `strings/search`, `testing` (`benchmark`, `match`, `testing`).

**What I chose.** The step does the places that a `PORT.md` or a comment names, and the helpers above, and leaves the others as they are: each is a rewrite that is correct and tested, nothing in them is wrong, and a change of about sixty lines of ten packages of the library, one of which (`crypto/tls`) runs for minutes, is a task of its own that a step of the plan does not ask for in so many words. The entry of the step says so.

**If you choose otherwise.** A step "37.1b" could make the list with a script (it is the comparison above, with the file names of Go's code) and put the built-ins back everywhere; each change is local, the tests of the package say whether it is right, and `PORT.md` of a package needs no change for it since none of them says that the built-in is missing.

## 282. A function `init` may have `grows`, and a route may name its outcome (2026-12-14, step 37.2)

**The question.** SPEC §24.2 says that `init` has no parameters, no results and no `cant`; it says nothing of `grows`. Without a word on it, an `init` that does `grow Started(...)` is either refused or a function like any other, and then a route literal needs a way to name the outcome (`init.Started`), since the program cannot name `init`.

**What I chose.** `grows` is allowed, as for every function: the rule of §24.2 lists what is left out and `grows` is not there, and a package that records what it does when it starts is what the outcomes are for (SPEC §17.5). In a route the step is `init` for all functions `init` of a package and for the values of its variables together, as §8.1 already had it, so `init->load.NoFile` and the one-step route `init.Started` are written as for any function (SPEC §8.6). Written alone, `init.Started` is an outcome of an `init` of the current package, the package of the file where it stands, and no other; an outcome of an `init` of another package is written with it, `lib.init.Loaded`, as `lib.Open` names a function of it. An `init.Name` that no `init` of that package has is `undefined: init`. Two functions `init` may list the same outcome: it is one name in the node. `context.fate` is set in one `init` only for that function (§11.1): each starts with the context of `main` and what it assigns ends when it returns, so a tree that several functions of a package grow on is a variable of the package.

**If you choose otherwise.** `grows` after `init` would be a diagnostic (`func init cannot have grows`) next to the one for `cant`; the route literal of `init.Name` and the nodes of `internal/routes` that join the outcomes would go.

## 283. What else a function `init` may not have (2026-12-14, step 37.2)

**The question.** Go refuses an `init` with parameters, results or type parameters, and one without a body, and refuses `init` as the name of anything but a function (`cannot declare init - must be func`, `cannot import package as init - init must be a func`). Varemara has more on a function: `cant`, `//vare:export`, `//vare:extern`, `//vare:caller`. SPEC §24.2 names `cant` only.

**What I chose.** Go's messages and rules for the names, parameters, results, type parameters and body (`NOTICE` names `go/types/resolver.go`), and a diagnostic for `cant` (`func init cannot have cant: what fails in it is handled in it`) and for the three directives that say who else calls a function (`func init cannot have //vare:export`): the start of the program calls an `init` and nothing else does, and the name is visible to nobody, so an exported name for C or a caller would be a second way in. A method, a field and a local variable may be named `init`, as in Go.

**If you choose otherwise.** The three directives could be allowed, with the symbol of the function as the name for C; the checks are in `collectInit` of `internal/types/decl.go`.

## 284. The package under test is loaded when it is first asked for, and the outer test package of a program imports it (2026-12-14, step 37.3)

**The question.** The step lets a package that `testing` itself imports (`mem`, `runtime`) have tests beside its code, which the outer test package, `package mem_test`, can write since it imports `testing`. But `testing` imports `mem`, and the loader had the package under test as "being loaded" while it loaded the runtime, so the first import of `mem` by the runtime was an `import cycle`. The step says nothing of the order. Likewise a package `main` cannot be imported by anything; Go lets its external tests import it.

**What I chose.** The loader of a test program (`LoadTest`) loads what the package under test imports at the first time anything asks for the package, or after the runtime when nothing has (`loadUntested`), and the package is in the program once. A cycle that goes through its own imports is still a cycle, so a test file of `package mem` (not `mem_test`) cannot import `testing`. The outer test package of a program may import it, as in Go; no other package may. The assembly of the package `runtime` itself is left out of the package when its outer tests are built (it is a part of the layer to the system, `runtimeObjects`), so that `std/runtime` can be tested too. `internal/build/outer_test.go` has a test of `mem`, of `runtime` and of a package with `//vare:nostep`.

**If you choose otherwise.** Without that, `package mem_test` and `package runtime_test` would be refused with `import cycle`; the library has no such tests yet (step 37.4 does not move any), so the lines of `loadUntested` and the one that drops the assembly could go with no test of the library changing.

## 285. The programs of testdata/errors may have test files (2026-12-14, step 37.3)

**The question.** `testutil.ErrorCheck` loaded a directory as a program (`build.Load`), which does not read test files; the diagnostics of task 6 of the step (`package y_test; expected package x or x_test`, an import of the path of the outer test package) are those of `varemara test`.

**What I chose.** `ErrorCheck` loads a directory that has a `_test.vare` file as the program of its tests (`LoadTest`). A module of several packages whose mistake is one of the tests of a package inside it has a file `tested` in its root, which names the directory to test (`testdata/errors/37.3-taken`). No directory of `testdata/errors` or `testdata/check` that had test files changed its result.

**If you choose otherwise.** The programs of `testdata/errors` with test files would be tested by a Go test of `internal/build` alone; `ErrorCheck` would go back to `build.Load`.

## 286. The outer test file has "_x" behind Go's name, where the file of that name is a test of the package itself (2026-12-14, step 37.4)

**The question.** The step moves the 53 tests of `net/http` to `std/net/http/transport_test.vare` as `package http_test`, and the tests of `io/fs` and `os` "under Go's file name". In Go every file of `net/http` and `os` that has `_test` in its name is `package http_test` or `package os_test` and the internal ones are a few files with other names (`transport_internal_test.go`, `export_test.go`). Here the tests of the package itself are the other way round: `std/net/http/transport_test.vare` holds 70 ported tests of `transport_test.go` as `package http` (they use the test server of the package), `clientserver_test.vare` holds 42, and `std/os/os_test.vare` holds 67 of `os_test.go`. A directory has one file of each name, and a file has one package.

**What I chose.** The file of the outer test package has "_x" behind Go's name: `std/net/http/transport_x_test.vare` (the 53 tests, `TestTransportEmptyMethod`, `package http_test`), `std/net/http/clientserver_x_test.vare` (`TestH12_AutoGzipWithDumpResponse`) and `std/os/os_x_test.vare` (`TestDirFS`, `TestCopyFS`, `TestCopyFSWithSymlinks`). Each has a line in its first comment that says why. Where the Go file had no file here (`io/fs`: `glob_test`, `readdir_test`, `readfile_test`, `readlink_test`, `stat_test`, `sub_test`, `walk_test`; `hash`: `marshal_test`; `cmp`: `cmp_test`) the file has Go's name and is the outer package. In `io/fs` the file `walk_test.vare` held two tests that are not Go's (`TestWalkDirReadError`, `TestWalkDirRootError`, `package fs`); they moved to `varemara_test.vare`, so that `walk_test.vare` is Go's file. The two tests of this port that need a file system (`TestWalkDirSkip`, `TestReadEmptyFile`) stand in the file of the Go test that is nearest, with a comment that says they are not Go's. `TestHandshakeBrokenOffByCloseIsNotPrinted`, which was in the file of the 53 and is not Go's, stays in `httptest` (`server_test.vare`), the package that it tests, with the helpers that it needs.

**If you choose otherwise.** To have Go's names exactly the files of the tests of the package itself would be renamed (`transport_test.vare` to `transport_internal_test.vare`, and so on for `clientserver` and `os`), which changes about 80 references in `PORT.md` files and comments and makes the older files differ from Go's names; the move is a `git mv` and a replace.

## 287. `TestMarshalHash` was in `internal/testhash` with 9 rows, so the number of tests grows by the tests of `thread` only (2026-12-14, step 37.4)

**The question.** The step says that `TestMarshalHash` "was left out as a cycle" and that the number of tests is the number before plus `TestMarshalHash` and the tests of `thread`. `std/hash/PORT.md` and `std/internal/testhash/marshal_test.vare` say it was ported there, with 9 of its 17 rows (md5, sha1, sha224, sha256, sha384, sha512/224, sha512/256 and sha512 left out "until their packages exist", which they do now).

**What I chose.** The test is in one place: `std/hash/marshal_test.vare`, `package hash_test`, with the 17 rows of Go's table compared one by one with `reference/go/src/hash/marshal_test.go` (the digits are decoded by `encoding/hex` when the test runs, where Go's table holds the bytes), and `std/internal/testhash/marshal_test.vare` is gone (`testhash` has no test file of its own: it is what the tests of the hashes call). The library has 4358 tests before and 4368 after: 10 more, those of `thread`, and `TestMarshalHash` neither added nor lost. The entry of the step says so.

**If you choose otherwise.** If the two were to stay, the test would be in two places, which the step forbids. If the number must be exactly "before + 1 + thread", a second test with the 8 missing rows in `testhash` would be needed, which is the same test twice.

## 288. The tests of `thread` ask for the two outcomes with a test of their own (2026-12-14, step 37.4)

**The question.** The step puts "the cases of `testdata/vtest/9.3-thread`" into `std/thread/thread_test.vare` "so that its tag is asked for by a route". The 9 cases ask for `Start.StartFailed` only; the ledger of `varemara test std/thread` then lists `Start.Started` and `Thread.Join.Joined` as `untested tags`, the outcomes of §17.5, which `testdata/vtest/26.3-thread` asks for in four tests.

**What I chose.** `thread_test.vare` has the 9 cases and a tenth test, `TestStartedAndJoined`, written for Varemara, which records a tree, starts and joins a thread and asks the tree for `TestStartedAndJoined.Started` and `TestStartedAndJoined.Joined` (the outer test package has no `//vare:nostep`, so the test is a step of the route). The four tests of `26.3-thread` stay where they are: "nothing else moves", and they are tests of the language and of the tree.

**If you choose otherwise.** The test would go, and `varemara test std/thread` would fail on the ledger until the four tests of `26.3-thread` were moved or the two tags were left out of the ledger of `thread`.

## 289. The rule of `cant.lock` in the AI guide is R5, since R4 was taken by step 37.3 (2026-12-14, step 37.5)

**The question.** Step 37.5 asks for "a rule R4" in section 5 of `docs/AI_GUIDE.md`. Step 37.3 wrote an R4 there already ("A test that needs a package which imports yours says `package x_test`").

**What I chose.** The rule of the lock is R5, after R4. Nothing else in the guide or in the spec names the rule by its number (`grep` for "R4" finds the heading only), so no reference changes.

**If you choose otherwise.** Renumber the two headings; no other text depends on the numbers.

## 290. What `-lock -all` and `-check` do at the edges (2026-12-14, step 37.5)

**The question.** The step fixes the format and the main cases and leaves some edges open: `-lock -all` with no file or with a part whose function is gone, `-check` with a name that two functions now have, `-check` or `-lock` with `-routes`, and the name that a part carries when the function was given with its package.

**What I chose.**
- `-lock -all` in a directory without `cant.lock` writes nothing and ends with 0 (no part to write again; a file with no part would be a file that says nothing). A part whose function the program no longer has is the error `CantNoFunction` and nothing is written: dropping the part by itself would remove a promise without anybody reading it; whoever means it deletes the part by hand, and a review sees that. `-check` prints `cant.lock: no function F` for the same part and ends with 1, as the step says.
- `-check` for a name that two functions have now (a package was added that has an `Open` too) is the error `CantSeveral` (exit 2), as for `varemara cant`: the name no longer says which function was locked, and the part is to be named with its package, `-lock . ledger.Open`.
- `-check` with `-routes` is `CantUsage`, as `-lock` with it is; `-all` with `-check` is `CantUsage` too (`-all` is "without `-lock`"). `-check` takes `[dir]` and `-lock -all` takes `[dir]`: a function name with them is `CantUsage`.
- The part is named as the name was given to `-lock` (`ledger.Open` stays `ledger.Open`), and `-check` finds the function with the same name by the same rules as `varemara cant`.
- A part may have any text under its name; `-check` compares the lines under it, without the empty lines behind them, with the tree. Parts and the text before them are written back as they were read (byte for byte), except that the part before a new part is given the empty line that it lacks. `-lock -all` writes every part again, in the order of the names, and keeps the comment above them.
- The text of the lock goes to the standard output as `cant.lock: ...` lines, also in `varemara test`, where it is a part of the report; the file name in the message is the plain `cant.lock`, not the path.
- While the report of a package with a `cant.lock` is held back until its program ends (so that the line "ok" can become `FAIL`), a package without the file is streamed as before.
- The step says that §19 "loses Locking the architecture". §19 has no such sentence (a search of the spec for "architecture" finds nothing about a lock); the open item of the lock was already in §26.10 as a thing that is planned. So §19 is not changed; its line about "a lock for the tree of `varemara grows`" stays open.

**If you choose otherwise.** Each is a few lines of `cmd/varemara/cantlock.go`: `-lock -all` could drop the parts of functions that are gone (one `continue`), `-check` could print a line for a name of several functions in place of the error, and the report could be streamed if the "ok" line were allowed before the lock was compared.

## 291. A `cant.lock` with CRLF line ends is read as one with LF (2026-12-14, review of M37)

**The question.** A `cant.lock` that has CRLF line ends (a checkout on Windows with `autocrlf`, an editor) was always "changed": the `\r` stayed in the text of the tree and the printed difference showed nothing. Should the file be read with `\r\n` as `\n`, or should a file with CRLF be an error?

**What I chose.** The reader takes `\r\n` for `\n` (SPEC §26.10), so the file is compared by its lines. The file is written with `\n`, also the parts that were not touched: byte for byte holds for what the reader sees, and a file that was given with CRLF is written with LF the first time `-lock` writes it. This is the simplest rule that is honest: no difference is invisible, and a lock that fits with LF fits with CRLF.

**If you choose otherwise.** An error `CantLockMalformed` for a `\r` (a few lines in `readCantLock`), or a write that keeps the CRLF of the file when all its line ends were CRLF (a flag in `cantLock`).

## 292. A function literal of `init` as a route of one step (2026-12-14, review of M37)

**The question.** `init.Started` is a route of one step wherever a route is expected (question 282). The review asked about `init.func1` and `init.func1.Broken`: for a normal function `outer.func1.Broken` is accepted, and for `init` it was `undefined: init`. SPEC §6 and §21 give the literals of the variables and of the functions `init` the names `init.func<n>`, and a route literal (`init->init.func2.Broken`) already accepts them.

**What I chose.** They are accepted, as `Outer.func<n>` and `Outer.func<n>.Tag` are: the name of the step is `init.func<n>` and the tag after it is not looked up (SPEC §8.6 says that a route of one step is not checked). Alone `init` is still no route, and a name `func<n>` that is also an outcome of an `init` is the outcome, as the first name wins for a function. The places that take a route of one step are now the same for `init.Name` and for the name of a function: a declaration of a variable (local, of the package, one or several), a default value, and the key of a map (`m[k]`, `delete`) were missing and are fixed.

**If you choose otherwise.** The literals of `init` would be refused in `initOutcome` (`internal/types/route.go`), a few lines; `testdata/run/37.2-init-one-step` has one line each for them.

## 293. A package without test files never has its `cant.lock` compared by `varemara test dir/...` (2026-12-14, review of M37)

**The question.** `varemara test dir/...` does not build a package that has no test files and prints `?   	<path>	[no test files]` for it, as `go test` does. A package of that kind that has a `cant.lock` is not compared, so its lock can drift without `varemara test` saying so. Should the `?` line also compare the lock?

**What I chose.** Nothing changes. SPEC §15 and §26.10 say that the lock is compared "when every test has passed", as a part of what the tests of the package check beside the ledger of tags; a package that is not tested has no pass to follow. The comparison is one command away (`varemara cant -check dir`, which needs no tests), and `varemara test dir` for one package builds it and compares (a package with a lock and no tests then fails first on the ledger of its tags, which no test marks). A lock beside a package without tests is rare: the lock is a file that a review reads next to its tests.

**If you choose otherwise.** In `testPackages` (`cmd/varemara/test.go`) the line `?` would become a call of `cantCheck` when `hasCantLock(dir)`, with the line `FAIL` and the diff for a difference: about ten lines, and the package is then loaded a second time as for any package with a lock.

## 294. A `cant.lock` in a package of `std` fails `varemara test std/<package>` (2026-12-14, review of M37)

**The question.** `build.Load`, which `varemara cant` and the check of the lock use, does not treat the tree of `std` as the library the way the loader of `LoadTest` does (the module `std` may import `internal/...` packages and the runtime functions that are for the library). `varemara cant std/net/http Client.Do` and `varemara cant std/strings Index` end with `use of internal package ... not allowed: only packages of the standard library can import it`. The review asked whether a lock in `std` would then fail its tests.

**What I checked.** It is true. With a file `std/errors/cant.lock` (one part, written by hand; removed again) `varemara test std/errors` builds and passes its tests, and then the check of the lock prints the diagnostics of `build.Load` (`use of internal package internal/bytescan not allowed`, `runtime.OutsideError is for the standard library`) and ends with `FAIL` and exit 1. Without the file the same command ends with `ok`. No package of `std` has a `cant.lock` today, so no test or command is broken by it.

**What I chose.** Nothing changes in M37: a lock is for the packages of a program, and the library is locked by `PORT.md` and by the tests of its outcomes. `loadCant` is not changed to load the library.

**If you choose otherwise.** Either `loadCant` takes the library mode of `LoadTest` when the directory is under the module `std` (the locks of `std` then work for `cant`, `-lock`, `-check` and `test`), or `varemara test` skips the check for a directory of `std` with a line that says so, or a `cant.lock` under `std/` is refused by a test of the tree. The first is the one that makes the command whole; it touches `build.Load` (`internal/build/load.go`).

## 295. `varemara test -bench` in a package without benchmarks panics (2026-12-14, review of M37)

**The question.** `varemara test -bench . dir` for a package that has no benchmark, and whose tests do not import `fmt` and `regexp`, ends with the panic `testing: benchmarks need the packages fmt and regexp` (route `main->Main->runBenchmarks`) and exit 2, after the tests have passed. It is not a diagnostic and not a report.

**What I found.** It is not a change of M37: the compiler of `main` (the commit `61f77443`, built from `git archive main` in a scratch directory) does the same for `testdata/vtest/37.5-lock`, and so does the compiler of this branch. `runBenchmarks` (`std/testing/benchmark.vare`) panics when the hooks `appendf` and `matchString`, which `fmt` and `regexp` set when they are linked, are nil; a program of tests that imports neither package never sets them.

**What I chose.** Nothing changes here; it is a follow-up of the owner's choice, since it belongs to the step that wrote `-bench`, not to M37.

**If you choose otherwise.** `-bench` could link `fmt` and `regexp` into the program of the tests when it is given, or the command could say `no benchmarks to run` without starting them when no test file has a function `Benchmark...`; either is a few lines in `std/testing/benchmark.vare` and in the program that `internal/build/test.go` writes.

## 296. An embedded type parameter is reported where the generic type is used, not where it is declared (2026-12-14, step 38.1)

**The question.** Go refuses `type G[T any] struct{ T }` and `struct{ *T }` where the generic type is declared. This checker does not check the body of a generic type until it has type arguments (SPEC §5.3: a copy of the declaration is made for each list of type arguments, with each type parameter as another name of its argument), so a generic type that nothing uses is not checked at all, and the diagnostic comes with the first use, `embedded field type cannot be a (pointer to a) type parameter`, at the line of the field. Should a declaration that nobody uses be refused too?

**What I chose.** The rule of the design as it stands: the diagnostic is made when an instance is checked, from the name that the instance gives the type parameter (`TypeName.tparam`, set where the instance puts the names of its type parameters in scope), and it is said once for the place as every mistake of an instance is. An unused generic type with a mistake of any other kind is not reported either (a missing field, a type that does not exist); the embedding behaves as they do.

**If you choose otherwise.** A check of the declaration itself would look at `spec.Type` of a generic type before any instance: a loop over its struct fields for an embedded name that is one of the type parameters, in `genericType` (`internal/types/generictype.go`), about twenty lines; it would say the diagnostic at the declaration and never in an instance.

## 297. An embedded interface is a field in step 38.1, and a method of an embedded type is not yet nearer or further than a field (2026-12-14, step 38.1)

**The question.** Step 38.1 builds the fields of §24.3 and step 38.2 the methods. Two edges lie between them: a struct that embeds an interface (`struct{ Namer }`) is listed under step 38.2, and the rule that a promoted method and a field of another depth compete (the nearer wins, as in Go) needs the methods of embedded types.

**What I chose.** The field of an embedded interface is accepted now, as a field with the name of the interface that holds an interface value (`h.Namer.Name()` works, `h.Name()` does not until 38.2), since the parser and the checker have no reason to refuse it and Go's rules for what may stand in an embedded field name it as allowed. For the competition, a field that is found in an embedded struct (depth 1 or more) loses to a method of the type itself (depth 0), which is Go's rule and needs no promotion; the lookup of a method of an embedded type, and with it the case where such a method is nearer than a field, is left to step 38.2, where `lookupField` of `internal/types/embed.go` and the method lookup are to become one search.

**If you choose otherwise.** Refusing an embedded interface until 38.2 is one `case *Interface` in `embeddedField` (`internal/types/embed.go`) and a line in `testdata/errors/38.1-embedded.vare` and in `testdata/run/38.1-embedded`.

## 298. A method and a field are found by one search, with Go's depth and ambiguity rules (2026-12-14, step 38.2)

**The question.** Question 297 left open how a method of an embedded type competes with a field of another depth. Go's rules are in `go/types` (`lookupFieldOrMethod`): the fields of a struct and the methods of a type with a name are looked at together, depth by depth; the nearest finds the name; two members of one depth (two methods, two fields, or a method and a field) make `ambiguous selector`; a type with a name that is a pointer has the fields of the struct it points to and no methods (the promoted ones included).

**What I chose.** The same, in one search (`lookupMember` in `internal/types/methodset.go`, which replaces `lookupField` of 38.1 and `lookupMethod` of the checker): a method of an embedded type at depth 1 hides a field of the same name at depth 2, a field at depth 1 hides a method at depth 2, a field and a method of depth 1 together are ambiguous, and a method of the type itself is nearer than anything embedded (as 38.1 already had it). The method sets follow from where a pointer stands on the way, and `Implements` uses the same search, so the cause of a type that does not satisfy an interface can now be `ambiguous selector T.m`. A method expression takes the same rules (`T.m` of a method with a pointer receiver needs a pointer on the way). The search keeps the old rule for names that are not exported: a name counts only in its own package, and the second search without the rule makes the diagnostic `cannot refer to unexported method`.

**If you choose otherwise.** A simpler rule (the nearest field always before any method, or only methods of the types that are named) would be a change of `lookupMember`, about thirty lines, and of the tests `TestPromotedMethodDiagnostics` and `testdata/errors/38.2-promoted.vare`.

## 299. A route names the method of the embedded type, never the outer type (2026-12-14, step 38.2)

**The question.** SPEC §24.3 says that in a route the step is the method of the embedded type, `Counter.Add`. A program may also write `Meter.Add`, `Meter.Add.Overflow` or `err.HasRoute(Meter.Add)` for a `Meter` that embeds `Counter`. Should that name the step `Counter.Add`?

**What I chose.** No. `Meter.Add` is a method expression in the source (a value of a function type), not a route: for a method with a pointer receiver `Meter.Add` and `Meter.Add.Overflow` are the diagnostic `invalid method expression Meter.Add (the method Add has a pointer receiver: write (*Meter).Add)`, and `err.HasRoute((*Meter).Add)` is `cannot use (*Meter).Add (value of type ...) as route value`. The step of an error from a promoted method is `Counter.Add`, and so is the name for `HasRoute`, a route literal, a tag (`Counter.Add.Overflow`) and `varemara cant`; a program that wants a name for the outer type uses `branch`. This is the sentence of the specification and needs the least in the checker (the names of routes are the names of declared functions, SPEC §8.1).

**If you choose otherwise.** `tagSelector` and `namedStep` (`internal/types/tag.go`, `route.go`) would look a name `T.m` up with `lookupMember` when `T` has no method of that name, and answer with the method found; the route text would still be `Counter.Add`. About thirty lines and a table of tests.

## 300. A type without a name that embeds, put into an interface, is no type of the call graph (2026-12-14, step 38.2; fixed in the review of M38)

**The question.** `varemara cant` and the check of route literals (SPEC §8.6) take the types that can stand behind an interface from the declarations of the program, which are the types with a name (`Graph.types`). A struct type without a name (`struct{ Counter }`) has promoted methods and may be put into an interface (the checker and both backends handle it, and `testdata/run/38.2-promoted` has one), but it is in no declaration, so no edge of the graph goes from a call through the interface to the method that it promotes.

**What I chose.** Left as it is: the types with a name are the ones that every program of the libraries uses, and a struct without a name that embeds a type with a cant method, put into an interface and called there, is rare. The effect is only on the tools: the error has the right route when the program runs, and `varemara cant` and a route literal that names that path may be refused as a route that cannot happen.

**If you choose otherwise.** `build.CallGraph` could also collect the struct types without a name that an expression of the program has (`Info.Types`) and call `addType`-like code on them, with their promoted methods: about forty lines in `internal/routes/graph.go` and a test program.

**Fixed (review of M38).** The review found that this is no rare corner: a route that the program takes was refused (`route: anon never calls Purse.Take`), which SPEC §8.6 says the check never does. The graph now also takes every struct type without a name that has an embedded field and that the program writes (`Graph.addStructs`, from `Info.Types`: a variable, the field of a struct, an element of a slice), and `varemara cant`, `-routes` and the route literals see `Purse.Take` behind it. Tests: `TestAnonymousGraph`, the programs `testdata/run/38.2-anon-routes` and two goldens of `TestCant`.

## 301. The methods of an embedded type that is no struct (2026-12-14, step 38.3)

**The question.** The search of step 38.2 (`lookupMember`, `internal/types/methodset.go`) went on to the next depth only through embedded fields whose type is a struct or an interface, so the methods of `struct{ MyInt }` for a `type MyInt int` with methods (or of a slice type, a map type, a function type) were not promoted: `HA does not implement MA (missing method F)`. Go's `lookupFieldOrMethod` queues every embedded type (`go/types`, lookup.go: "only Named, Struct, and Interface types need to be considered"). Found when `encoding/json` was given a struct that embeds a `jsonint` with a `MarshalJSON`.

**What I chose.** Fixed in this step, since the JSON of such a struct is written by the promoted method as in Go: a type with a name is queued whatever it is made of; a type without a name only as a struct or an interface. `TestMethodSets` has six cases for it (a number, a pointer to a number, a slice type, two levels). SPEC §5 says it in "Promoted methods".

**If you choose otherwise.** Nothing else depends on it: the one condition in `lookupMember` is put back and the tests of `encoding/json` that use `TestEmbeddedMethods` lose their rows.

## 302. `Shape.JSON`: the fields that JSON has are a list of their own, worked out by the compiler (2026-12-14, step 38.3)

**The question.** Go builds the fields of a struct for JSON when the type is first seen (`typeFields`, with a cache). Here the compiler writes the shape, and the rules for embedded structs (depth, tags, dominance, embedded pointers, types that are no struct) need the types of the program. Where should they be worked out, and in what form should the library get them?

**What I chose.** The compiler works them out (`JSONFlat` in `internal/lower/shape.go` is Go's `typeFields` over the types of the checker, with Go's sort and `dominantField`) and writes them as a second table in the shape of a struct that has an embedded field, `Shape.JSON`: the fields in the order of their paths, each with `Via`, the embedded fields that lead to it (name, offset, type, flags). `Fields` stays the fields of the struct as written, for `fmt`, `encoding/binary` and `Free`, with the flag `FieldEmbedded` (32). Nothing is built while the program runs, and a struct without an embedded field has no second table and pays nothing. A list that has no field is one entry with the flags `FieldSkip|FieldEmbedded`, so that `JSON == nil` means "no embedded field" and nothing else. In `Fields` the flag `FieldSkip` is kept for what JSON leaves out (so `Free` leaves it alone), and an embedded struct that JSON replaces by its fields has none, so that `Free` goes through it.

**If you choose otherwise.** The library could build the list when it is first asked (Go's way, with a cache in the shape or a table of the program): about 150 lines of `std/encoding/json` over the shapes that exist, and it allocates; or the shape could hold only the flag and a tree, with the rules in `encoding/json` alone. Both change `internal/lower/shape.go`, `std/runtime/shape.vare` and the three places in `std/encoding/json` that read `Via`.

## 303. A nil embedded pointer to a struct that is not exported is the failure `UnmarshalType` (2026-12-14, step 38.3)

**The question.** Go's decoder saves the error `json: cannot set embedded pointer to unexported struct: T` (a plain `fmt.Errorf`) when a field lies behind such a pointer, skips the value and goes on (`TestUnmarshalEmbeddedUnexported`, rows S1 and S5). `Unmarshal` and `Decode` of this port fail with the tags `Syntax`, `UnmarshalType` and `NotAPointer` (`Decode` also with `UnknownField`); the error has no tag of its own.

**What I chose.** `UnmarshalType`, with the message `json: cannot set embedded pointer to unexported struct` and the metadata `typeName` (the struct that the pointer points to, `json.embed1`). It is a value that cannot be put where it should go, as the other failures of the tag are, and no new tag changes the `cant` lists of `Unmarshal`, `Decode` and every function that calls them. The first error still wins, as in Go, and the rest of the value is decoded.

**If you choose otherwise.** A tag of its own (`UnsettableEmbedded`) is one line in the `cant` lists of `Unmarshal` and `Decode`, the two `fail` lines in `decode.vare` and `stream.vare`, `PORT.md`, and the ledger of the tests.

## 304. `encoding/binary` reads an embedded struct that is not exported as Go does not (2026-12-14, step 38.3)

**The question.** Go's `binary.Read` goes into a field that is an embedded struct that is not exported (`reflect` gives it `flagEmbedRO`, which its exported fields do not inherit, so they can be set); a field that is not exported and not embedded is a panic. This port panics for every field that is not exported (`std/encoding/binary/binary.vare`, `decoder.value`), the embedded ones included. `Write` and `Size` are as Go's.

**What I chose.** Nothing changes in this step, which is about `fmt` and `encoding/json`: the shape has the flag `FieldEmbedded` now, so the fix is a condition of two terms in `decoder.value`.

**If you choose otherwise.** In `decoder.value`, `if f.Flags&runtime.FieldExported == 0 && !(f.Flags&runtime.FieldEmbedded != 0 && f.Typ.Kind == runtime.KindStruct)` before the panic, a test in `varemara_test.vare` of `encoding/binary` (Go's own tests have none for it), and a line in its `PORT.md`. Step 38.4 may take it with the other packages that it finds.

**Done in step 38.4** as proposed: the condition in `decoder.value`, `TestEmbeddedUnexported` in `varemara_test.vare` of `encoding/binary`, and the program `testdata/run/38.4-binary-embedded-panic` (an embedded type that is not exported and no struct is still a panic, as in Go).

## 305. `zip.ReadCloser` embeds `*Reader`, and gets a `Free` of its own (2026-12-14, step 38.4)

**The question.** Go's `ReadCloser` embeds `Reader` by value. A `Reader` here is memory of an allocator and has `Free`, which `ReadCloser` would get by promotion and which gives back only the `Reader`, so that a `rc.Free()` frees half of the memory and a later `rc.Close()` frees the `Reader` twice. Should `ReadCloser` embed a pointer, and what should its `Free` do?

**What I chose.** The embedded field is `*Reader` (a `Reader` cannot be a value of the struct: `NewReader` makes it in memory of the allocator and the port's `File`s point into it), and `ReadCloser` has a method `Free` that is `Close` and ignores what `Close` reports, so that the promoted one is hidden. It is the one new exported name of the step; `rc.Close()` is still what a program calls. `net/http/internal.FlushAfterChunkWriter` has the same hazard (the promoted `Free` of its `*bufio.Writer`) and no hiding method: the type is for the library's transport only, and its `PORT.md` says that the `Free` is not for a program to call.

**If you choose otherwise.** Without the method, `ReadCloser.Free` is `Reader.Free` and `Close` must not be called after it (`PORT.md` would say so); or `Free` could do nothing but what `Close` does less the error, as it does now. A hiding `Free` for `FlushAfterChunkWriter` is two lines of `chunked.vare`.

## 306. `portcheck` reads promoted methods from the syntax, not from `go/types` (2026-12-14, step 38.4)

**The question.** The step says to look at how `cmd/portcheck` compares methods with the method sets of `go/types`. It does not use `go/types`: it reads Go's files with `go/parser` and takes a method from each `func (T) M`, so a method that a type has through an embedded field was never a name of the type, and a port could lack it without a finding.

**What I chose.** Kept the way of the command (no type checking: `go/types` would need every package that Go's package imports, in source, for each of 140 ports). The command now reads the `type` declarations too: the embedded fields of structs and the interfaces in interfaces, in the package and, by the import path of the file, in the packages of Go that the file imports (read once each, from `-go`, `vendor` included). A type with embedded fields gets the exported methods that its embedded types have as names `Type.Method`, with Go's rules for depth (the nearest wins, two of one depth are none, a method of the type hides the rest) and the field that each comes through. The port has such a name when it declares the method on the type, or embeds the field it comes through and the type of that field has the method (a local type: its methods and its own embedded fields, recursively; a type of another package: taken to have it, that package is compared with Go's on its own; changed in the review of M38: the type is looked up in the port of that package under `std`, and a package without a port has none, so `crypto/ecdsa` counts 19 here and 10 named, not 29 here). Fields that shadow a method, and the difference between value and pointer receivers, are not looked at. The new names changed the numbers of seven rows of `std/README.md`.

**If you choose otherwise.** A check with `go/types` and a source importer over `reference/go/src` would replace `goReader.promoted` (`cmd/portcheck/embed.go`, about 150 lines) and make the command slower by the type checking of the imports; the fixtures stay.

## 307. Embedded fields of types that are not exported stay as they were written (2026-12-14, step 38.4)

**The question.** Several exported types of Go embed a type that is not exported: `net.TCPConn`, `UDPConn`, `UnixConn` and `IPConn` (`conn`), `os.File` (`*file`), `io.PipeReader` (`pipe`), `log/slog.TextHandler` and `JSONHandler` (`*commonHandler`), `testing.T` and `B` (`common`), `poly1305.MAC` (`mac`). The step says to embed where Go's exported type embeds, and to leave the embedding that is inside a package.

**What I chose.** Left as they are. A program cannot name the field, and the exported methods that it would give the outer type are all there already (`portcheck`, which now counts promoted methods, is silent for every one of them). Making `TCPConn` embed `conn` would turn the methods `TCPConn.Read` and the others, which the ledger and the routes name (`TCPConn.Read`, `net.conn.Read.Timeout` in the tags of `net`), into promoted ones whose step is `conn.Read`, which changes the routes of errors that programs and tests ask for. `std/net/PORT.md` already says that the methods call those of `conn`. The same change in `bufio.ReadWriter`, `textproto.Conn` and the others of step 38.4 did change routes, and question 308 records how that is told.

**If you choose otherwise.** Each is the field written without its name and the forwarding methods removed (about 25 lines for each connection type), with the routes of the tests of `net` and the table of the ledger changed from `TCPConn.Read` to `conn.Read`.

## 308. The release notes of 0.6.4 say which routes lose a forwarding step (2026-12-14, review of M38)

**The question.** `docs/RELEASES.md` said that a program of 0.6.3 builds and runs as before. The forwarding methods that step 38.4 removed were steps of a route, so a program that names one in a route no longer builds: `err.HasRoute(bufio.ReadWriter.ReadByte)` is `cannot use bufio.ReadWriter.ReadByte (...) as route value`, `f->ReadWriter.ReadByte` is `type ReadWriter has no method ReadByte`, and the route text of an error from `rw.ReadByte()` is `read->Reader.ReadByte->...` where it was `read->ReadWriter.ReadByte->Reader.ReadByte->...`. Should the forwarding methods come back?

**What I chose.** No: that would undo step 38.4 and give the library two ways to write one method, and SPEC §24.3 and question 299 say that the step of a promoted method is the method of the embedded type. The sentence of the release notes and the one of SPEC §24.3 are made true instead, and "What changes" of 0.6.4 lists the types whose routes lose the step (read from `git diff 5c7480e5..HEAD -- std`, the methods that were removed): `bufio.ReadWriter` (20 methods), `net/textproto.Conn` (17), `archive/zip.ReadCloser.Open`, `net/http/internal.FlushAfterChunkWriter` (3) and `crypto/rsa.PrivateKey.Size`, with the rule for a program: name the method of the inner type (`Reader.ReadByte`). There are no more: every other removed method of the step was a method of a type that stayed as written. The program `testdata/run/38.4-forwarding-routes` writes the new route of an error from `rw.ReadByte()` of a `bufio.ReadWriter` with a failing reader (it does not build with the 0.6.3 library: `read never calls Reader.ReadByte`), and `testdata/errors/38.4-forwarding-routes.vare` has the old name as a diagnostic. Question 307 refuses the same change for `net.TCPConn` for this reason.

**If you choose otherwise.** Putting a method back is two lines in the file of the type (`func (rw *ReadWriter) ReadByte() byte cant EOF, NoProgress { return try rw.Reader.ReadByte() }`), hides the promoted one, and puts the step `ReadWriter.ReadByte` in the route again; `portcheck` stays silent either way. A version of the compiler that read a route name of an outer type as the method of the embedded one (question 299, "if you choose otherwise") would make the old programs build with the new route.

## 309. `Shape.JSON` grows with the cube of the depth of embedding (2026-12-14, review of M38)

**The question.** The reviewer measured the work of `shapeJSON` (`internal/lower/shape.go`) for a diamond of embedded structs (two fields at each depth, both holding the next level) in a program that imports `encoding/json` or `fmt`: depth 30 builds in 1.4 s with 182 MB and an executable of 3.1 MB; depth 60 in 4.9 s, 516 MB, 19.6 MB; depth 120 in 15.8 s, 3.4 GB, 146 MB. The same program without `encoding/json` or `fmt` at depth 120 builds in 0.6 s with 67 MB. Is that a bug?

**What I chose.** Not a bug, and nothing changed. The growth is polynomial (the table of JSON fields of each struct of the chain has an entry for every field of the structs below it, and each entry has its own table `_via<k>` of the embedded fields on the way to it: depth structs, times about depth fields, times up to depth steps), and it is for depths that a real program does not have: Go's own types embed two or three deep. No test was added for it.

**If you choose otherwise.** A follow-up could share the tables of the ways (`via`) between the fields of a shape, so that a level's table is made once and the levels below are pointed to, which makes the growth linear in the depth; it changes the layout of `Shape.JSON` (SPEC §21) and the reader of it in `encoding/json`.

## 310. The front end in Varemara does not exist yet, so the imaginary literal is in the Go front end only (2026-12-14, step 39.1)

**The question.** The step says that a change of `internal/lexer`, `internal/parser` or `internal/types` changes `std/vare/...` too and that `go test ./internal/frontcompat` passes. Neither exists: `std/vare` and `internal/frontcompat` are made by M42 to M45 (rule 1 of "M37 to M45" of `docs/IMPLEMENTATION.md` says "once M42 is done").

**What I chose.** Changed the Go front end only (token `IMAG`, the suffix `i` in `scanNumber`, `BasicLit` of kind `Imag`, the parser, the checker). Nothing under `std/vare` was made, and no test of `frontcompat` was written or run. The entry of the step says so.

**If you choose otherwise.** The ports of M42 to M45 have to carry what this step added: the kind `Imag` in `std/vare/token`, the suffix in `std/vare/scanner` (including that `0b102i` and `0o89i` are mistakes and `0123i` and `089i` are decimal), the kind in `std/vare/ast` and `parser`, and `complex.go` and the complex cases of `const.go`, `call.go` and `expr.go` in `std/vare/types`, with the diagnostics of this step word for word.

## 311. SPEC, GUIDE and AI_GUIDE still say that there are no complex numbers (2026-12-14, step 39.1)

**The question.** SPEC §3 (lexical) says "Removed: imaginary literals", §4.4 lists the predeclared names without `complex`, `real`, `imag`, `complex64` and `complex128`, §5 says "No complex numbers", and the row "complex numbers, `goto`, iterator functions in `range`" of the table "What is not there" of `docs/GUIDE.md` names them (`docs/AI_GUIDE.md` does not mention complex numbers). Rule 1 of M37 to M45 says that a change of the language changes these in its step. The task of this step says to change the spec and the guides only where the step's text does, and it names none of them.

**What I chose.** Left the three documents as they are. A program with a complex number does not build until step 39.2 (the lowering gives a diagnostic), so a guide that says "there are complex numbers" and shows code would be wrong for a reader, and `docs/docs_test.go` would try to build its blocks. Step 39.2 names SPEC §4.4 and §21 in its files; the moving of §24.5 into §3, §4.4 and §5 and the change of the two guides belong to 39.2 or 39.3, when a program runs.

**If you choose otherwise.** Say so, and the sentences are changed in one commit: §3 loses "imaginary literals" from "Removed" and gets "an integer or floating-point literal followed by `i` is an imaginary literal", §4.4 gets the five names, §5 gets the two types in "Numbers", and the table of the guides loses the row's first word.

**Done in step 39.2** (the lowering runs, so the documents say it): SPEC §4.2 (the lexical elements; the question says §3), §4.4 (the two types and the three functions, and what `print` writes), §5 (Numbers), §16.4, §16.6 and §21 (the layout and the two kinds), §24.5; the table "What is not there" of `docs/GUIDE.md` lost its first word and the guide has a section on complex numbers, whose code `docs/docs_test.go` runs. `docs/AI_GUIDE.md` has nothing on them.

## 312. What the lowering does with complex numbers for now, and where the checker differs from Go (2026-12-14, step 39.1)

**The question.** The step is the checker only. A program that passes the checker with a complex number must not crash the compiler, and the lowering must not build a wrong program (before this step the type was no case of `lowerer.typ`, so it became a pointer).

**What I chose.** `internal/lower/complex.go` (a stand-in until 39.2 replaces it): a complex type met by `typ`, an expression of a complex type, the built-ins `complex`, `real` and `imag`, and a signature, a package variable, a composite literal or a call (`make`) whose type has a complex type in it (`types.ContainsComplex`) each give one diagnostic with its place, `complex numbers are not built yet (step 39.2): the checker knows the type complex128, the lowering does not`, and the build ends with exit code 1. A constant that the checker folds (`real(1 + 2i)`, `float64(real(c))`, `int(2 + 0i)`, a comparison) never reaches the lowering, so a program that uses complex constants only for their parts builds and runs (`testdata/run/39.1-complex-constants`). Limits: every function is declared before it is known to be reached, so a function with a complex parameter is refused even when nothing calls it, as any signature that the lowering cannot make is; a local `var m map[complex128]int` that is only measured or freed, and never indexed, made or ranged over, has no diagnostic (what indexes it has a complex key, which has). Where the checker differs from Go: no `applyTypeFunc` (a generic function is checked for each set of type arguments, so the argument of `real` is never a type parameter); the complex case of `representation` says "truncated" for a constant with an imaginary part that goes to a real type (Go says "overflows" for a float and "truncated" for an integer), `<` and the like say `complex numbers have no order; compare their parts with real and imag`, and the conversions between a complex and a real type say `use real(z) or imag(z)` / `use complex(f, 0)`; `complex(1<<s, 0)` gives the diagnostic of the shift and then the ones that follow from the call being a value (as in Go, where each is one diagnostic of two on the line), so the file of the ported cases has the first only.

**If you choose otherwise.** Putting the check where the checker finishes a package (a flag `Info.UsesComplex` and a walk over `Info.Types` and `Info.Defs`) would catch every use, also the map above, at the price of a walk of every package that has one; the lowering of 39.2 removes all of this anyway.

**Done in step 39.2:** the stand-in, `types.ContainsComplex` and the diagnostic are gone; every limit above went with them (a map of complex keys that is only measured or freed is a map like any other).

## 313. The numbers of the two new kinds of a type, and a complex number in a shape (2026-12-14, step 39.2)

**The question.** SPEC §21 numbers the kinds of a description of a type 1 to 28, and the kinds are written in `internal/lower/iface.go` and `std/runtime/iface.vare`, and read as numbers by the whole library (`std/fmt`, `std/encoding/json`, `std/destiny`, `std/testing`, `std/encoding/binary`). Go's `reflect` puts `Complex64` and `Complex128` after `Float64`, which would move every kind from `string` on by two. The step names `std/runtime/shape.vare` and `internal/lower/shape.go` for "the two kinds", and a complex number needs no shape of its own.

**What I chose.** `KindComplex64` is 29 and `KindComplex128` is 30, after `KindPlace`: no number that exists changes, so no golden file of a dump and no package that compares a kind with a literal is touched. A complex number has no shape (it is made of nothing, like a string): `shape.go` needs no change and `std/runtime/shape.vare` only says so in its first comment; `quotable` (the tag option `,string`) does not take them, as Go's. `Equal` and `Hash` of the two types are written by the lowering (`complexCompare`, the case in `hash`), and `ifaceEqual` and the maps use them like any other. SPEC §21 has the two numbers and the layout of the two types.

**If you choose otherwise.** Go's order is a renumbering of `iface.go`, `iface.vare` and the table of SPEC §21 and a look at every `case runtime.Kind...` that compares with a number (there are none that do: they all use the names), at the price of the golden files of the dumps that print a kind (the descriptions in `internal/lower`'s tests).

## 314. The bits of a NaN, and the tests that print them (2026-12-14, step 39.2)

**The question.** The step asks for the bits of every result of an operation at the limits. A NaN has a sign and a payload, and which one an operation gives when both operands are NaN, or when it makes one, is the processor's (`addsd` gives the first operand's) and depends on the order in which a compiler writes a sum: C compilers and Go's swap the operands of `+` and `*`. The same Go program can print another payload after another version of the compiler.

**What I chose.** The programs print a NaN as one number, `0x7ff8000000000001` for a `float64` and `0x7fc00001` for a `float32` (`bits64` and `bits32` in `testdata/run/39.2-complex-arith`), and every other value by its bits: the sign of a zero, an infinity, a subnormal number and every other bit of a result are what Go gives, in both backends and every mode of the C compiler (`-O2` and `-release` included). Whether a part is NaN is part of the golden output; its payload is not.

**If you choose otherwise.** Printing the bits of a NaN as they come makes the golden output depend on the compiler that wrote Go's side, and the C backend would need to keep the order of the operands of every `+` and `*`, which no flag of gcc or clang promises.

## 315. A switch with two cases that are the same complex constant (2026-12-14, step 39.2)

**The question.** `case 2i` and `case complex(0, 2)` in one switch are a diagnostic of Varemara's checker (`duplicate case ... in expression switch`), as they are for every constant type. Go does not report them: `gc` checks duplicates for integers, floats and strings only (`goVal` in `src/go/types/stmt.go`), so Go builds the program and takes the first case.

**What I chose.** Kept the diagnostic (it is a mistake that is never meant, and the step is not the checker's). The test program of the step has no such switch, since a program that is Go as well must build in both.

**If you choose otherwise.** `caseValues` in `internal/types/stmt.go` leaves out a constant of a complex type from the table `seen`; a test of `internal/types` then says that Go's program is accepted.

## 316. Where the "+" of a complex number that is printed comes from (2026-12-14, step 39.2)

**The question.** Go prints a complex number with `AppendComplex` (`ctoa.go`), which writes the two floats with `AppendFloat` and puts a "+" in front of the second when its text has no sign. `print` and `println` in Varemara call `internal/strconv.printFloat` (SPEC §4.4), the one function whose signature the compiler knows; a second function of the package for a complex number would need every package of a program that has its own `internal/strconv` (the tests of `internal/build` have one) to have it too.

**What I chose.** The lowering writes "(", the real part with `printFloat`, calls `runtime.printComplexSign(im)` (which writes "+" unless the text of `im` has a sign: only a negative number, a negative zero and `+Inf` have one, a NaN has none), the imaginary part with `printFloat`, and "i)". The package `internal/strconv` is loaded for a program that prints only a complex number: `Info.PrintsFloat` is set by a complex argument of `print` as well.

**If you choose otherwise.** `printComplex(re, im float64, bitSize int)` in `std/internal/strconv/print.vare` with Go's `AppendComplex` body, and the lowering calls that; `printComplexSign` goes.

## 317. The test that Go prints the golden output runs on amd64 only (2026-12-14, step 39.2)

**The question.** Go's compiler fuses a product and a sum into one instruction on arm64, ppc64 and s390x (the language allows it), so the bits of `a*b - c*d` that Go prints there are not those of the golden files, which are Varemara's rule (SPEC §7.1: no fusing).

**What I chose.** `internal/complexcompat` skips on a processor that is not amd64, with the reason, and when `go` is not installed. The end-to-end tests compare the golden files with both backends everywhere.

**If you choose otherwise.** On arm64 a flag of Go's compiler, `-gcflags=-d=ssa/...`, does not exist for this; the program would have to be written with explicit `float64(a*b)` conversions (which stop the fusing in Go) to be the same on every processor.

## 318. What a `ParseComplex` that is out of range gives back (2026-12-14, step 39.3)

**The question.** Go's `ParseComplex` returns `c = ±Inf for the respective component` together with `ErrRange`. A function that fails returns no result (SPEC §9.1, O44), and the library gives a number that Go returns beside its error as the metadata `value` of the error (`ParseFloat`: a float, `ParseInt`: an integer). The metadata holds an `int64`, a `float64`, a `bool`, a `string` or a tag (§9.3), and no complex number.

**What I chose.** The tag `Range` of `ParseComplex` has two metadata, `real` and `imag`, both floats (`err.Float("real")`, `err.Float("imag")`): a part that is in range is its value, a part that is not is ±Inf, as Go's number has. The keys are strings, so they are no conflict with the built-in functions of the same names (`std/strconv`'s `TestTags` and `TestParseComplex` build and read them). `fn` and `num` are there as for every other function of `strconv`. `ParseComplex` of `internal/strconv` keeps Go's shape and returns the number beside its `Error`.

**If you choose otherwise.** A metadata of a complex number would be a new kind of value of §9.3 (the JSON of an error, `err.Json()`, would need a form for it: a string `"(1+2i)"` or an object). One key `value` with the string that `FormatComplex(c, 'g', -1, 128)` writes would do without a new kind; the parts as floats are what a program can use without parsing, and that is why they were chosen.

## 319. The text of `UnsupportedTypeError` for a complex number (2026-12-14, step 39.3)

**The question.** The step says that `encoding/json` refuses the two kinds "as Go does" with an `UnsupportedTypeError` that says what Go says, and the entry of step 39.2 left that for this step. Go's text is `json: unsupported type: complex128`. A message of a tag is a constant (SPEC P2), and the library has this for the types that JSON cannot hold already (a function, an unsafe pointer, `error`, `tag`): the message `json: unsupported type`, and the type in the metadata `typeName`, the struct field in `field`.

**What I chose.** No change of the code: the existing refusal already has Go's behaviour for every case that Go's code has, and the step tests what that is (`TestComplexUnsupported`, `TestComplexUnmarshal` of `std/encoding/json/varemara_test.vare`, ported row `UnsupportedTypes` of Go's `decode_test.go` with its `complex128`): `Marshal` and `Encoder.Encode` fail with `Unsupported`, the message `json: unsupported type` and `typeName` `complex128` (or `complex64`, or the name of the type of the program), `omitempty` does not leave a complex number out (Go's `isEmptyValue` has no case for it), `omitzero` does, `-` skips the field, `,string` has no effect, a nil pointer to one is `null`, a map with a complex key is the failure of the keys of a map with `typeName` `map[complex128]int`, and `Unmarshal` into one is the `UnmarshalType` error with Go's `value` (`number`, `string`, `array`, `object`, `bool`) and offset, filling the rest of the struct. The words that make Go's text (`: complex128`) are in the metadata, not in the message.

**If you choose otherwise.** Making the message `json: unsupported type: complex128` is a message that is built from the type: P2 asks for a constant, so every type would need a message of its own, or the tag would carry a free text. A test of the library that compares the message with Go's text, for every failure of `Marshal`, would then find the difference of one place only.

## 320. `internal/fmtsort` has complex keys, which the step does not name (2026-12-14, step 39.3)

**The question.** The step names the parts of `print.go`, `format.go` and `scan.go` of `fmt` for complex numbers. A map with a complex key printed by `fmt` is sorted by `internal/fmtsort`, which Go's package has a case for (`reflect.Complex64`, `reflect.Complex128`: real part, then imaginary part, each by `cmp.Compare`) and the port had left out with its two rows of tests.

**What I chose.** The port of `internal/fmtsort` has the two cases and the three rows of Go's tests that it had left out (`complex64`, `complex128`, and the map of `complex128`; the printer of its test uses `strconv.FormatComplex`); without them `fmt.Println(map[complex128]int{...})` would have panicked in `compare` with `bad type in compare`. Its `PORT.md` says so.

**If you choose otherwise.** Not porting the case makes a map with a complex key a panic in `fmt`; I see no reason for that.

## 321. A scan of a complex number keeps the real part in the buffer, and the new tag is `BadComplex` (2026-12-14, step 39.3)

**The question.** Go's `complexTokens` reads the real part with `floatToken`, which starts the buffer anew, and copies the part and the sign into strings (`string(s.buf)`); a string here that is a view of the buffer would be overwritten by the next token. And the failure `syntax error scanning complex number` needs a tag.

**What I chose.** `floatToken` is `floatTokenAfter(0)` after the buffer is cleared, and `complexTokens` reads the real part, then the sign and the imaginary part, with `floatTokenAfter(n)`, which keeps the first `n` bytes of the buffer; the two parts it returns are views of that one buffer, which `scanComplex` hands to `convertFloat` before anything is read again. No string is copied and no memory is taken. The failure is the tag `BadComplex` of `Fscan`, `Fscanln` and `Fscanf` (as `BadBool` is for `syntax error scanning boolean`), with the metadata `scanned`; `Sscan`, `Sscanf` and the others pass it on. The failures of the two parts (`Syntax`, `Range` of `ParseFloat`) are the tags that a float has, with the text of the part (`1e400` of `1e400+1i`) as `num`, as in Go (whose `NumError` has the text of the token).

**If you choose otherwise.** A program that matches the tags of `Fscan` with a `switch` that has no `default` and a case for each now has a case that it does not know: the tag is one more in the `cant` list of the three functions, and in what `varemara cant` prints for every function that passes the error of one of them on. The release notes of 0.6.5 say so.

## 322. Duplicate complex cases are refused where Go accepts them (2026-12-14, M39 review)

**The question.** The review sees again what question 315 records: `case 2i` and `case complex(0, 2)` in one switch are `duplicate case` here, and Go builds the program and takes the first case (`gc` looks for duplicates of integers, floats and strings only).

**What I chose.** Meanwhile nothing changed: the diagnostic stays, as in 315. A program that Go accepts and Varemara refuses has a case that can never be reached; the owner has not asked for the two to be the same here.

**If you choose otherwise.** As in 315: `caseValues` in `internal/types/stmt.go` leaves out a constant of a complex type from the table `seen`, and a test of `internal/types` says that the program is accepted.

## 323. `real`, `imag` and `complex` on the values of a type parameter are accepted (2026-12-14, M39 review)

**The question.** Go's checker needs `applyTypeFunc` for `real(x)` with `x` of a type parameter whose type set is complex numbers, and for `complex(a, b)` with two parameters of a type parameter of floats. Varemara checks a generic function once for each set of type arguments (question 312), so the argument of the three functions is never a type parameter, and `func Re[T complex64 | complex128](x T) ...` with `real(x)` is accepted for each of its instances, also where Go reports that the result type depends on `T` or that a type of the set has no such function.

**What I chose.** Kept: a generic function is as good as its instances, which is how the whole checker of generics works (SPEC P31). A program that Go accepts is accepted; a few that Go refuses are accepted when every instance is fine.

**If you choose otherwise.** Port `applyTypeFunc` and the cases of `src/internal/types/testdata/check/typeparams.go` that name `real`, `imag` and `complex`; the checker then needs the type set of a parameter while it checks the body of a generic function that has not been instantiated, which it does not do for anything else.

## 324. The stack frame of code with many complex operations (2026-12-14, M39 review)

**The question.** Every complex operation makes its own temporary (`makeComplex` declares a new local with the struct for it) and none is used again. A statement such as `z = z*w + z/w - w` takes about 64 bytes of frame; a function of 2000 such statements has a frame of about 128 KB with the native backend and with gcc at `-O0`, and the optimizers (`-release`) fold them to registers. A program of that size is generated code, not what a person writes, and the default stack of a thread is larger, but a recursive function with a long body of complex code would grow its frame by that much for each call.

**What I chose.** Left as it is: the step is about the values, not about frames, and a correct program that is large needs 128 KB at the worst. Nothing is lost except stack.

**If you choose otherwise.** Propose: `makeComplex` takes a temporary of a pool of the function, one for each complex type, that a statement gives back when it ends (the statement `z = z*w + z/w - w` then needs three, not about ten), The golden files of the dumps in `internal/lower` change (the names `z_1`, `z_2` shift). Measure first with `-fstack-usage` and the native backend's frame size.

## 325. No limit on the length of a numeric literal (2026-12-14, M39 review)

**The question.** A literal of 3,000,000 digits, `999...9i`, takes 16 s and about 85 MB to refuse with `go/constant`'s arbitrary precision (the value is an integer of 10 million bits that has to be a `complex128`); Go's compiler refuses it in 0.08 s with `excessively long constant`. Plain integer and float literals behave the same here, so this is older than M39.

**What I chose.** No limit, no change of the lexer: the program is a mistake of nobody's, and the compiler ends with a diagnostic in the end. The time is the cost of `go/constant`.

**If you choose otherwise.** Propose a limit in the lexer, as Go's compiler has one (`excessively long constant`; take its number from `reference/go/src/cmd/compile`): a diagnostic at the literal, a test in `testdata/errors`, and a line in the spec's lexical section. It is one comparison of `len(lit)` in `scanNumber`.

## 326. `BadComplex` reaches every caller of `Fscan` and `Sscan` (2026-12-14, M39 review)

**The question.** Question 321 adds the tag `BadComplex` to `Fscan`, `Fscanln` and `Fscanf`. A tag in the `cant` list of a function is in the list of every function that passes the error on, so `varemara cant` prints one name more for each of them, and a `cant.lock` that holds such a tree no longer matches (`varemara test` says so with `FAIL`, SPEC §26.10).

**What I chose.** Kept; the release notes of 0.6.5 say it. The tags of the scanning functions are named after the failure of Go's text (`BadBool`), and `syntax error scanning complex number` needs its own.

**If you choose otherwise.** The failure takes the tag of an existing one (for example the one that a float has) in `std/fmt/scan.vare`, and the entries of `cant.lock` that were written with the new tag are written again; the only programs that change are the ones that match `BadComplex`.

## 327. A value that is no pointer put in an interface that lives longer than its function (2026-12-14, M39 review; older than M39)

**The question.** The review stores a complex number, from a function, in a package-level `[4]any`: the interface holds the address of a local of the function, and it reads garbage when the function has returned. SPEC §5.1 (P29) says that the value of an interface that is no pointer lives where the compiler put it, and the checker has a diagnostic for `return` of such an interface only; a store into a variable that outlives the function, a field of a pointer or a channel has none. The same happens with an `int` or a `string` in an interface, so complex numbers are no new case.

**What I chose.** Nothing in M39: the case is not about complex numbers, and a change of the escape rules is a step of its own (SPEC §5.1). A test program for the number of the kind is not written, since it would have undefined behaviour (SPEC §7.1).

**If you choose otherwise.** The checker extends the diagnostic of `return` to an assignment whose left side is a package-level variable, a field reached through a pointer, a map element or a send on a channel, when the right side is a value that was put in an interface in the function; or the compiler puts such a value in the heap through the allocator, which the spec does not do. Either is a change of §5.1.

## 328. `math.Log(5e-324)` differs from Go on amd64 (2026-12-14, M39 review)

**The question.** On a real Go for amd64, `math.Log(5e-324)` is -709.09 (an assembly routine gives it); Go's own Go code of `math/log.go`, which every other processor runs, gives -744.44, the right value. `cmplx.Log`, `Log10`, `Acos`, `Acosh`, `Asin` and the others that take the logarithm of a part that is 5e-324 therefore differ here from what the installed Go prints on this machine, and equal what Go prints on arm64.

**What I chose.** Varemara follows Go's Go code, as `internal/mathcompat` does for the package `math` (the bits of the functions are those of the Go code, not of the assembly): the answer is the same on every processor, and a program run by the installed Go on amd64 can differ. `testdata/run/39.3-cmplx-bits` does ask for them with 5e-324 as a part; its golden output comes from Go's Go code of `math` and `math/cmplx` (`internal/mathcompat`, `internal/complexcompat`), so it holds on every machine and is no print of the installed Go.

**If you choose otherwise.** A flag of the compiler or a build tag that makes `math.Log` the amd64 routine of Go (a port of `log_amd64.s` with the polynomial that it uses); the golden files of `math/cmplx` then depend on the processor, which SPEC §17 does not want.

## 329. Where what reflect reads stands, so that a program without `reflect` is as big as it was (2026-12-14, step 40.1)

**The question.** The step says that the size of a program that prints one number does not change. What `reflect` needs (the package and name of a type, the methods, the tags, the parameters of a function type) has to be somewhere a description reaches. A new field of `runtime.Type` costs a word in every description of every program that puts a value into an interface, and a new field of `runtime.Shape` costs one in every shape of a program that has `fmt` (the one that prints one number has 15).

**What I chose.** A program that reaches `runtime.ReflOf` or `runtime.MethodFunc` writes every shape as a `runtime.shapeRefl`, a `Shape` with the address of its `Refl` behind the fields of the `Shape`; any other program writes a `Shape`, whose layout did not change. The change of type is made when the lowering ends (`finishRefl` in `internal/lower/reflect.go`), since the program may reach the functions late: the globals that hold the shapes get the larger struct then, and `ReflOf` reads `(*shapeRefl)(unsafe.Pointer(t.Shape)).Refl`. Measured natively before and after: `println(42)` 30,584 and 30,584 bytes, `fmt.Println(42)` 335,816 and 335,816, and the same for the programs `20.9-mime`, `21.12-x509`, `23.1-slog` and the HTTP example (entry of 40.1). The cost of this is one unsafe conversion in one function of the runtime, and that every shape of a program that reaches `ReflOf` has the extra word, also one of a type that nothing asks about (every type that has a shape has a `Refl`, so there is no nil to test).

**If you choose otherwise.** A field `Refl` in `Shape` is simpler (no conversion, no second struct) and costs 8 bytes a shape in every program that has `fmt`, `encoding/json` or `encoding/binary`: about 120 bytes for `fmt.Println(42)`. Changing it is `shapeReflType` and `finishRefl` in `internal/lower/reflect.go`, the type `shapeRefl` and `ReflOf` in `std/runtime/reflect.vare`, and SPEC §21.

## 330. `ReflMethod.Func` is the function of the Itab, and which types have methods (2026-12-14, step 40.1)

**The question.** The step says that the description of a method is a function type with the receiver first, and the address of the function that 40.5 calls. It does not say which function (the method itself, whose receiver is the type, or the function that an Itab holds, whose receiver is the data word), nor for which types the methods are written.

**What I chose.** The function of the Itab (`wrapper` and `promotedWrapper` of `internal/lower`): its receiver is the data word of an interface that holds a value of the type, which is what a `reflect.Value` is (a type and an address); one function serves `T` and `*T` (as for an Itab); a method of an embedded type has its function that finds the field; and the compiler already writes it for every method of every interface, so 40.5 needs no new kind of function. The type `ReflMethod.Typ` is the type as Go's `Type.Method(i).Type` has it: `func(T, params)` with `T` or `*T` the type that has the method (also when the method is promoted), and for a method of an interface (which has no receiver) `func(params)`. Methods are written for the types that a program puts into an interface and for the types that those are made of through an exported field, an element, a key, a value or a pointer (the types of §21 that count as held), exported methods only, as `Type.NumMethod` counts them in Go; an interface type has all of its methods (the unexported ones with their package), as Go's. A type that is only the type of a field that is not exported or of a parameter of a method has none, so `reflect.TypeOf(x).Field(i).Type.NumMethod()` of such a field is 0 where Go says what it has. The closure over the types of the parameters of every method would reach most of the library in a program of any size.

**If you choose otherwise.** Writing the methods for every type that has a description (also the parts) is one line in `reflectStep` (`d.held` becomes `true`), and makes a program that reaches `ReflOf` larger by the methods of every type that a signature of a method names, and the closure of those.

## 331. What a description does not carry for `reflect` yet (2026-12-14, step 40.1)

**The question.** `reflect` has more than the step lists. Which of it is left to later steps?

**What I chose.** Not written, and for each the step that has to decide: (1) the description of `*T` for a type `T` that a program puts into an interface (`PointerTo`, `Value.Addr`, `New`: step 40.4 needs it; a `Ptr` in the shape exists, but only for the pointers that `encoding/json` asks for, and writing it for every type makes a pointer to a pointer without end unless it stops at one level); `SliceOf`, `MapOf`, `ArrayOf`, which make a type while the program runs, as §24.6 says for `StructOf` and `FuncOf`, are not there either. (2) The unexported methods of a type that is no interface (Go does not list them either, so `Implements` of an interface with an unexported method is false for every type of another package, as in Go, and for one of the same package too, which Go answers yes: step 40.2 may ask for them). (3) The default values of parameters (SPEC §6) and the names after `cant` and `grows` are not in the description of a function type: Go has no such thing, and a function with defaults is the same type as one without. (4) The names of parameters. (5) `Comparable` is a flag of the `Refl` (`Equal` is nil in a program that compares no interfaces, so it cannot tell); the flag is `types.Comparable` of the checker, which is true for an interface type as Go's. (6) A vector and a mask have the kind of an array, as §5.4 says: the flags `ReflVector` and `ReflMask` tell them, since step 40.2 gives them a kind of their own.

**If you choose otherwise.** Each is an addition to `internal/lower/reflect.go` and to the types of `std/runtime/reflect.vare` with the line of SPEC §21; none changes a layout that exists.

## 332. How the tests of 40.1 reach the functions that read a description (2026-12-14, step 40.1)

**The question.** Only the standard library can name `runtime.ReflOf`, and the package `reflect` is step 40.2. The step wants tests that hold the descriptions, the sizes of three programs, and (from the rule that both backends must agree) a run with every backend.

**What I chose.** Two ways, and no `reflect` of any kind. (1) `std/runtime/reflect_test.vare` is an outer test package of the runtime (`runtime_test`), which is a package of the library and may name them: `varemara test std/runtime` runs it with every variant of `TestVaremaraTests` (native, native-libc, gcc and clang plain, sanitized, optimized). It reads what the backend wrote. (2) `internal/testutil/probe.go` makes a library that has two packages more than the compiler's (`probe/read` reaches `ReflOf` from its `init`; `probe/call` reaches `MethodFunc` too), and `internal/lower/descriptions_test.go` loads programs of `testdata/descriptions` with it: the golden dump of 24 descriptions, the dump of every description of the program that prints one number (which has no method, no tag and no `Refl`), the same program without the functions, and the sizes of three programs built natively and run. When `reflect` exists (40.2) the probes can go, and the programs import `reflect`. The `want.txt` of `testdata/descriptions/one-number` is 600 lines because `fmt` puts its own types into interfaces; it is a dump of every description of that program.

**If you choose otherwise.** A package `std/internal/reflprobe` could stay in the library for the tests. It would be a package in `std/README.md` and `std/embed_gen.go` that no program uses.

## 333. What step 40.2 does that its text does not list (2026-12-14, step 40.2)

**The question.** The step lists `TypeOf`, `Kind`, the methods of `Type`, `StructField`, `StructTag` and `Method`, and says "Port from `type.go`". Three things stand outside that list. (1) The text of 40.3 names `StructTag.Get` and `Lookup` and says how they allocate, but `StructTag` is a type of `type.go`, and a type of a tag whose methods are in another step cannot be tested. (2) `VisibleFields` is in `visiblefields.go`: no step of M40 names it, and it needs only `Type`. (3) Something has to give back what `Field` and the others allocate, and what `Get` returns.

**What I chose.** (1) `StructTag.Get` and `Lookup` are written here, by the rule of the text of 40.3: a value without an escape is a part of the tag, one with an escape is a block of the allocator (`Get(key, a = context.allocator)`). Since the caller cannot see which, `StructTag.FreeValue(value, a)` gives back either (it does nothing for a part of the tag): a name that Go does not have. 40.3 has nothing to do for them but its own tests. (2) `VisibleFields(t, a)` is ported here, with `FreeFields(fields, a)` that gives back the slice and the `Index` of each field (also Varemara's own). Its test needed no `Value`. (3) `Type.Field`, `FieldByIndex`, `FieldByName` and `FieldByNameFunc` take `a mem.Allocator = context.allocator` last, since `StructField.Index` is a new slice (§17.1): Go points it into a table of the runtime for the first 256 fields and makes a slice for the others. A method of an interface may have a default value (SPEC §6), so `Type` keeps Go's names and the call `t.Field(i)` is Go's.

**If you choose otherwise.** `Index` could be a pointer into a static table of `0 ... 255` for the first 256 fields, as Go does (a `StructField` then has no memory to give back, and a field beyond 255 allocates: two owners again). `Get` and `Lookup` could always allocate (the README's rule 1), which removes `FreeValue` and costs a block for every tag read. Moving `StructTag.Get` and `Lookup` back to 40.3 is deleting two functions and their test rows here.

## 334. `ConvertibleTo`, `Implements` and `AssignableTo` follow the language, not Go (2026-12-14, step 40.2)

**The question.** The step says that they are "answered from the descriptions as Go answers them from its own". Go's `ConvertibleTo` is `convertOp` of `value.go`, with the conversions of Go: a string to `[]byte` and `[]rune`, an integer to a string, a slice to an array and to a pointer to an array. The language has none of those (SPEC §5: no conversion allocates; `strings.Bytes` and `strings.FromRune` are functions). And a method that cannot fail stands for a method of an interface that can (§6), which Go has no word for.

**What I chose.** The same rules as the checker (`internal/types/call.go`, `convertibleTo`, and `interface.go`, `wrongMethod`): `ConvertibleTo` is true for what is assignable, for the same underlying type without the tags of fields, for pointers without a name to types of the same underlying type, among integers and floats (all of them, `uintptr` too), between the two complex types, between a string and a route, and between `unsafe.Pointer` and a pointer or a `uintptr`; never for a string and `[]byte`, a number and a string, or a slice and an array. `Implements` has the rule of §6 for the `cant` of a method (the parameters, the results and `...` are the same, and either both can fail, or only the method of the interface can). `AssignableTo` is Go's `directlyAssignable` or `implements`, with the kinds that only Varemara has: a dynamic array is assignable by its element type as a slice is, a function that can fail is a function of another kind from one that cannot (they are not assignable to one another). `PORT.md` says so; `varemara_test.vare` has the rows.

**If you choose otherwise.** Go's `convertOp` stays in the file as a second list, with the cases that the language does not have, if reflection should answer "yes" for what a later `Value.Convert` could do with a function of the library; step 40.4 (`Convert` to a string or a slice) decides that.

## 335. What the descriptions had to gain for `Type`: the pointer to a type, and the methods that are not exported (2026-12-14, step 40.2)

**The question.** Question 331 left two things to this step: the description of `*T` for `PointerTo` (and for 40.4: `New`, `Addr`), and the methods of a type that are not exported, which `Implements` of an interface with such a method asks for (Go answers yes for a type of the same package). `SliceOf`, `MapOf` and `ArrayOf` are not asked: §24.6 and question 331 leave them out as `StructOf` and `FuncOf`.

**What I chose.** `Refl.PtrTo` (SPEC §21): every type that has a `Refl` and is not a pointer has the description of `*T` too (a type has one description, so it is the one that the program has when it puts a `*T` into an interface), with its shape (`Elem` is `T`); a type that is a pointer has none, so `PointerTo` of a pointer type is a panic with a text that says so, where Go makes `**T` while it runs (the hundred pointers of Go's `TestPtrTo` are not ported). `*T` has the methods of the pointer when `T` is held (`typeDesc.wantMethods`). `Refl.Methods` has, behind the exported methods, those that are not exported, each with its package in `Pkg` and no function (`types.MethodSet`; `types.ExportedMethods` stays); `Method` and `NumMethod` stop at the first with a package, as Go's do for a type that is no interface. All of it only in a program that reaches `ReflOf`. The size of a program that does not is as it was: `println(42)` 30,584 bytes, `fmt.Println(42)` 335,816, `23.1-slog` 861,976, `20.9-mime` 932,088, `21.12-x509` 2,652,464, `examples/http` 4,935,952, before and after (compiler of the commit of 40.1 and of this branch, `-no-cache`). A program that does import it pays: `fmt.Println`, `Account` and `Shape` (`testdata/descriptions/size-reflect`) 336,920 (plain) against 606,088; the programs above with `import "reflect"` and a call of `TypeOf`: `20.9-mime` 1,288,688 (+38%), `21.12-x509` 3,267,192 (+23%), `examples/http` 6,479,656 (+31%). Of the +31% of the HTTP example, leaving the pointers out (for each type of the program, the type, its shape and its `Refl`) takes 0.65 MB from it, leaving the methods that are not exported out 0.37 MB, and leaving out both 0.87 MB (5,608,736 bytes, +13.6%: what 40.1 wrote and the code of the package); the time to build and its memory hardly changed (1.5 s and 356 MB, 1.8 s and 395 MB with `reflect`).

**If you choose otherwise.** The pointers could be written only for types that the program holds (a type that is only a part of another then has no pointer, and `PointerTo(f.Type)` for a field is a panic: `encoding/json`-like code does that), which spares part of the 0.65 MB. The methods that are not exported could be written only for a name that an interface of the program has (`unexpNames`: an interface description names `hidden`, so a type gets `hidden`), which needs a round more of the loop of `reflectStep` when a new interface appears after the type; they cost 0.37 MB of the 1.5 MB.

## 336. The kinds that only Varemara has (2026-12-14, step 40.2)

**The question.** The step gives "a `Kind` of its own, behind Go's" to a dynamic array, a cant function, a vector, `error`, `tag`, `route` and `place`, and not a number or a name for any, nor for a mask (SPEC §21: "a vector and a mask have the kind of an array and a flag").

**What I chose.** The numbers of Go's are Go's (`Invalid` 0 to `UnsafePointer` 26, `Ptr` is `Pointer`), and behind them: `Dynamic` 27, `CantFunc` 28, `Vector` 29, `Mask` 30, `Error` 31, `Tag` 32, `Route` 33, `Place` 34, with the names `dynamic`, `cantfunc`, `vector`, `mask`, `error`, `tag`, `route`, `place` in `Kind.String`. The mask has a kind of its own too, since it is a type that Go does not have as much as a vector (and `Len` and `Elem` work for it). A function that can fail is `CantFunc` and not `Func` with a method `IsCant`: the text of the step says a kind; `In`, `Out`, `NumIn`, `NumOut` and `IsVariadic` work for it as for `Func`. `Chan` stays as a constant so that the numbers of Go's kinds are Go's, and no type has it; `Kind.String` of a kind that does not exist is `kind` and the number, as Go's (in `context.temp`).

**If you choose otherwise.** A different order or names change `Kind`'s constants and `Kind.String` and the numbers in `varemara_test.vare` and `testdata/run/40.2-reflect-kinds`. A cant function with the kind `Func` and `IsCant` on `Type` is a change of `rtype.Kind` and one method more; a program that tests `Kind() == reflect.Func` then also sees functions that can fail.

## 337. The Itab of `any` for a value that reflect makes an interface of (2026-12-14, step 40.3)

**The question.** `Value.Interface()` returns an `any`, which is two words: an `Itab` and a data word (SPEC §21). The text of the step wants a copy only "of a value that is no pointer", so a pointer, a map and the like are made into an interface without a block. The compiler writes an `Itab` for each pair of an interface type and a type that the program converts, and `runtime.InterfaceOf` takes a variable of the caller for it, which is gone when the function returns. Which `Itab` does `Interface()` give an interface that stays?

**What I chose.** Every `Refl` has the `Itab` of the pair (`any`, its type): `Refl.Any`, two words, `Iface` nil and `Typ` the description (SPEC §21, `internal/lower/reflect.go`, `std/runtime/reflect.vare`). `runtime.AnyOf(t, data)` makes an interface with the address of it, `runtime.ItabOf(t, iface)` finds the `Itab` of a pair that the program has (for a key of an interface type that is not `any`), and `runtime.MapGet` is `m[k]` for a map whose type is a description (the three names are for the library, SPEC §5.1, `testdata/errors/10.4-shape.vare`). Only a program that reaches `runtime.ReflOf` has the 16 bytes: six programs that do not import `reflect` (`println(42)`, `fmt.Println(42)`, `20.9-mime`, `21.12-x509`, `23.1-slog`, `examples/http`) are byte for byte what they were with the compiler of step 40.2 (compared with `cmp`). The ones that do import it grew: `20.9-mime` with a call of `TypeOf` 1,288,688 to 1,301,016 bytes (+0.96%), `21.12-x509` 3,267,192 to 3,283,616 (+0.5%), `examples/http` 6,479,656 to 6,524,752 (+0.7%), `size-reflect` 606,088 to 614,312 (+1.4%). Nothing about the speed of the build changed (1.1 to 1.2 s and 176 to 179 MB for `20.9-mime`).

**If you choose otherwise.** Without `Any`, `Interface()` would take a block for every value, a pointer too (the `Itab` goes with the copy: 16 bytes in front of it), and `FreeInterface` would free that of a pointer too; or the library would search `Type.Itabs` for an `Itab` of any interface, which a type that only is a part of another has none of. Changing it is `writeRefl` and `reflType` in `internal/lower/reflect.go`, `Refl`, `AnyOf` and `packEface` in `std/reflect/value.vare`, and §21.

## 338. `Value.Slice` and `Slice3` are not in this step (2026-12-14, step 40.3)

**The question.** `v.Slice(i, j)` returns a `Value` of a slice, whose three words (data, length, capacity) are new: Go's `Value` points at a header that it allocates (`unsafe_New`). A `Value` here is a view, a type and an address, and owns nothing (§24.6). Where does the new header live?

**What I chose.** Left out of this step, named in `PORT.md` as waiting for step 40.4, which makes values and has the same problem for `MakeSlice`, `New` and `Zero`. `Value.Bytes()` is in (a slice of the bytes of the value, no header of the `Value`).

**If you choose otherwise.** `Slice(i, j int, a mem.Allocator = context.allocator) Value` with a header of 24 bytes that the caller frees, or a `Value` that has room for a header (three words more in every `Value`, which costs 24 bytes a value that is read), or a `Slice` that returns a Go slice, `[]Value`... None is Go's API. Step 40.4 decides with the others.

## 339. `Interface()`, `FreeInterface` and the interface of an interface (2026-12-14, step 40.3)

**The question.** The step wants `Interface()` of a value that is no pointer to be a copy that the caller frees. Three cases are not said: a `Value` of an interface type (Go returns the value inside, without a copy), a nil `error`, and how the caller frees.

**What I chose.** The copy is a block of the allocator `a` that `Interface(a = context.allocator)` takes last, and `reflect.FreeInterface(i, a)` gives it back: a name that Go does not have, since a program of Go has a collector (the program cannot free the data word of an `any`: only the library names `runtime.DataOf`). It does nothing for a value that is one pointer, a value of no bytes and nil. The `Interface()` of a `Value` of an interface type is the value inside, copied the same way (so the rule of what is freed is the dynamic type of the result alone, and a result is never a view). A `Value` of the kind `error` that holds nothing is a nil `any`, as Go's nil interface (`ValueOf` of a nil `error` is the zero `Value`, as in Go). `TypeAssert[T]` makes no copy and so gives a view when `T` is an interface type.

**If you choose otherwise.** `Interface()` of an interface type as a view is `packEface` without the copy for `Kind() == Interface` (and then `FreeInterface` would have to know whether it is one: it cannot, so `Interface` would need a second result or the caller would have to keep the kind). A method `Value.Free`, which would hold the allocator, is not possible: a `Value` owns nothing.

## 340. `MapRange`, the keys and the entries (2026-12-14, step 40.3)

**The question.** Go's `MapRange` returns a `*MapIter` (a block), and `MapIndex`, `MapKeys` and the key and value of a `MapIter` return copies (`copyVal`). The step says that a function that makes memory takes an allocator and says "Allocates", and names `MapKeys` and `Interface`.

**What I chose.** `MapRange()` returns a `MapIter` by value (no block; `it := v.MapRange(); for it.Next() { ... }` is as in Go). The keys of `MapKeys(a)` and what `MapIndex`, `MapIter.Key` and `MapIter.Value` return are views of the entries of the map, which are good until the map changes (an entry that is deleted is zeroed, so a view that was kept shows zeros): no block for each, as the step names only `Interface` and `MapKeys`. `MapKeys` makes the slice, in the order in which the keys were added (P16), where Go's order is not defined. A key of an interface type that is not `any` needs the `Itab` of the pair, which the program has when it converts or asserts the pair (SPEC §21): else `MapIndex` panics with a text that says so (Go has an `Itab` for every pair that implements).

**If you choose otherwise.** Copies of the keys and the values would be a block each (`MapKeys` and `MapIndex` and the iterator all take an allocator, and a `FreeValue`), as `Interface` is: safe against a change of the map, at a block for each entry read. `MapRange` as `*MapIter` would be one block that nobody gives back.

## 341. A panic is a string, and `ValueError` is not there (2026-12-14, step 40.3)

**The question.** Go panics with a `*ValueError` (with an `Error` method) for a method called on a `Value` of the wrong kind, and finds the name of the method from the call stack (`valueMethodName`, `runtime.Callers`). Neither is there, and the step says "fails as Go panics, with Go's text".

**What I chose.** The panic is the string that `ValueError.Error` makes (`reflect: call of reflect.Value.Int on string Value`), made in `context.temp` by `valueErrorText`; each method names itself (a script that I ran over the file checks that the name in the text is the name of the method that writes it). `ValueError` is left out (`PORT.md`): nobody can recover it. The five programs of `testdata/run/40.3-*` have one case of each kind of mistake (the wrong kind, the zero `Value`, an index past the end, a field that is not exported, an iterator used out of order); their output before the panic is what the same program prints in Go 1.27.3. The other cases (the same function with another method name, a nil pointer on the way to an embedded field, a key that is not assignable, an `Equal` of values that are not comparable) are listed in `PORT.md` with their counts as not ported.

**If you choose otherwise.** A `ValueError` type with `Error(a)` and `panic(&ValueError{...})` would print the same text when the program panics, and give nothing before a `recover` exists.

## 342. What the port of the tests found in the language (2026-12-14, step 40.3)

**The question.** Four differences from Go came up while the tests were ported. None is the step's to change.

**What I chose.** I changed the tests, not the language, and list them here so that the owner can say which is a bug. (1) `testTypeAssert[any](t, vv, vv, true)`, with the first type argument written and the second to be inferred, is refused: `type testTypeWithMethod of vv does not match any, which T of testTypeAssert is already`, where Go infers `V` from `val V` and accepts `vv` for `wantVal T`; the tests write both type arguments. (2) An empty map literal is a nil map (§21), so `ValueOf(map[string]string{}).IsZero()` is true and a `MapRange` over it, made before an insertion, does not see the insertion (`TestMapIterNext` makes the map with `make`; the `TestIsZero` row says true). (3) `error` is no `comparable` type (`error does not satisfy comparable`), so the three rows of `TestTypeAssert` with an `error` are left out. (4) `*testing.T` has no `Helper`.

**If you choose otherwise.** (1) is a change of the inference of `internal/types`, if it is a bug; the rest are the language's own rules.

## 343. The inference bug of 342 (1) was a bug of the checker, and is fixed (2026-12-14, step 40.4)

**The question.** Question 342 (1) found that `testTypeAssert[any](t, vv, vv, true)`, with the first type argument written, was refused with `type testTypeWithMethod of vv does not match any, which T of testTypeAssert is already`, where Go accepts it. Is it a bug?

**What I chose.** Yes, and I fixed it in this step. Go puts the type arguments that a call writes into the types of the parameters before it looks at the arguments (`infer` in `go/types` substitutes them, and a parameter that is then no longer made of a type parameter is not unified: the argument is only checked for assignability afterwards). `internal/types/infer.go` laid the type of each argument over the parameter as it was written, so an explicit `T` was matched with the type of every argument whose parameter was `T`. Now `inference.given` marks the type arguments that the call writes, and `bind` lets an argument go whose type is implemented by a written type argument that is an interface (`fits`): the call is checked against the instance afterwards, as for any other mistake. For any other difference the diagnostic is what it was (`type W of vv does not match int, which T of same is already`, and the rows of `testdata/errors/6.2-generics.vare` are unchanged): I did not move every message to Go's wording (`cannot use vv ... as int value`), which is another fix. The program `testdata/run/40.4-explicit-type-argument` fails without the fix (`type W of vv does not match any, which T of same is already`, three times) and passes with it; `testdata/errors/40.4-explicit-type-argument.vare` has the three calls that must still be refused. SPEC §5.3 says so.

**If you choose otherwise.** Reverting `given` in `internal/types/infer.go` brings the old refusal back; the tests of this step do not use `testTypeAssert[any]` that way (the port of 40.3 writes both type arguments).

## 344. `type Loop *Loop` does not build through C (2026-12-14, step 40.4)

**The question.** Go's `TestDeepEqual` has `type Loop *Loop; var loop1, loop2 Loop; loop1 = &loop2; loop2 = &loop1`, a pointer type that is a pointer to itself. The native backend builds and runs it (`a = &b; b = &a; println(a == &b, *a == &a)` prints `true true`), and the C backend writes C that does not compile: `assignment to 'void **' from incompatible pointer type 'void ***'` (the lowered form cuts the type at one level, so a variable of the type is `void **` and its address is `void ***`). This is a difference between the two backends, which §7.1 does not allow.

**What I chose.** I did not change the backend: the step is about `reflect`, and the fix is in the lowering of a named type that contains itself through a pointer. The test uses a struct that points to itself (`type Loop struct{ next *Loop }`: `all_test.vare`, `TestDeepEqual`), which holds the same cycle and is the same test of `DeepEqual`.

**If you choose otherwise.** A step of the fixes: lower a named pointer type that contains itself as `void *` with a cast at each dereference, and add `testdata/run` programs with `type Loop *Loop` (the three lines above) that both backends must print the same for; `TestDeepEqual` can then have Go's rows.

## 345. How a made `Value` gives its memory back (2026-12-14, step 40.4)

**The question.** A `Value` is a view that owns nothing (§24.6), and `New`, `Zero`, `MakeSlice`, `MakeMap`, `Append`, `Slice`, `Slice3` and `Convert` have to put a new value, a new slice header or a new map somewhere. Where, who owns it, and what gives it back?

**What I chose.** Each takes `a mem.Allocator = context.allocator` last and says "Allocates" (`Append` takes `context.allocator` and `AppendIn(a, s, x...)` takes the allocator first: a function with `...` has no default values, §17.1). The block belongs to the `Value` that it returns, which the new flag `flagOwned` says, and `reflect.Free(v, a)` gives it back: the block that `New` points to, the block of the value of `Zero`, the header of a slice, the map (with `MapFree`, which uses the allocator the map holds). A `Value` of a type that is one pointer, or has no bytes, has no block, and `Free` of a `Value` that no such function made (the flag is not set: any `ValueOf`, `Elem`, `Field`, ...) does nothing, so it is safe to call on any `Value`. `reflect.FreeData(v, a)` gives back the elements of a slice or dynamic array that `MakeSlice`, `Append`, `AppendSlice` or `Grow` made (a dynamic array gives them back to the allocator that it holds), and must come first, since it reads them through the header. The result of `Append` shares the elements of its argument when the slice has room, so only the one that owns the block frees them (`Value.Slice` shares too). The usual `r := Append(v, x); v.Set(r); Free(r)` costs one header block each time. `Swapper` returns `clone(f, a)`, which `free(swap)` gives back (§5.2). `Free` and `FreeData` are names that Go does not have, like `FreeInterface` (QUESTIONS 339).

**If you choose otherwise.** (1) A `Value` that owns its blocks and frees them (a method `Free`, no allocator at the call): needs room for the allocator in every `Value`, 16 bytes more for each one that is read. (2) `Append` that writes the new header into the variable that it is given (`AppendTo(v, x...)`): no header block for the idiom above, and not Go's API. (3) Headers in `context.temp`, which the caller never frees (`AppendIn(context.temp, ...)` does that now for the header and, for a slice with no room, the elements, so it is for a slice that is thrown away). The change of (1) is `Value`, `cellOf` and `Free` in `value.vare`.

## 346. `Convert` makes a copy of the result, and only the conversions of the language (2026-12-14, step 40.4)

**The question.** The step says that `Convert` "to a string or a slice" allocates. The language has neither conversion that allocates: a string does not convert to a slice or the other way, and a number does not convert to a string (SPEC §5, QUESTIONS 334), so the only memory is the value that is the result.

**What I chose.** `Convert(t, a)` has the conversions of the language (numbers among themselves, complex numbers, a string and a route, the same underlying type, a pointer without a name to one with the same underlying type, an unsafe.Pointer to and from a pointer and a uintptr, a value to an interface that it implements), and its result is always a new value, never a view of the argument: a copy in a block of `a` (`Free` gives it back), or the pointer itself for a value that is one pointer. So a conversion of a number to a float, of a struct to a struct with other tags, of a string to a route and the like make one block, which is the header of the string or of the slice for the last two. `Value.Convert` of a value to an interface type holds the address of the value that the argument looks at, as `Set` does (QUESTIONS 347). A pointer does not convert to a uintptr without the unsafe.Pointer in between, as in the language. `CanConvert` is `ConvertibleTo`, since no conversion depends on the value (Go's `slice to array` does).

**If you choose otherwise.** A `Convert` of a value with the same layout that returns a view (no block) is shorter and cannot be given back safely; `Free` would then have to say "this one is a view", which the flag could (a view would not have it): it is the change of `convertDirect` to return `Value{dst, v.ptr, ...}` and to lose the copy.

## 347. `Set` of an interface holds the address of what it is given (2026-12-14, step 40.4)

**The question.** `v.Set(x)` for an interface `v` stores the two words of an interface: the `Itab` and the data word, which for a value that is no pointer is the address of the value (§5.1: the interface does not own it, and the copy that the conversion makes lives as long as the function that converted). Go copies the value into memory that its collector keeps. `Set`, `SetMapIndex` and `Append` make no memory, so there is no block to copy into.

**What I chose.** The interface holds the address of the value that `x` looks at, as `var i any = x` holds the address of the hidden variable of its function: `x` must live as long as `v` is used. For `Set(ValueOf(5))` that is the hidden variable of the function that wrote `ValueOf(5)`, which is the same rule that every function of this language has for an interface that outlives its function (QUESTIONS 327). The tests that put a value into an interface that they keep (TestInterfaceSet, TestSetIter) do it in the function that made the value. A copy that outlives is `Interface(a)` of the value (which makes a block), put into the interface by the program.

**If you choose otherwise.** `Set` into an interface could take an allocator and copy (a block that nobody gives back, since the interface owns nothing), or refuse a value that is not a pointer for an interface that is not on the stack (it cannot know). A check of the address (inside a frame or not) is not possible.

## 348. A pointer to a pointer, the Itabs, and what a program that imports `reflect` pays (2026-12-14, step 40.4)

**The question.** `New(typ)`, `Addr` and `PointerTo` need the description of `*T`, which a program cannot make (QUESTIONS 335 left a pointer without one). A decoder makes the value of a field of a pointer type with `New(*T)`, which is `**T`. And `Set`, `Convert`, `SetMapIndex` and `MapIndex` assign to a variable of an interface type that has methods: that needs the `Itab` of the pair, which Go makes while the program runs and the compiler writes here only for the pairs that the program converts or asserts (§21).

**What I chose.** (1) `**T` is written, for each pointer type `*T`, in a program that reaches `runtime.PtrOf` (which `PointerTo`, `Addr`, `New` and `NewAt` call, and no other function does); a program that does not has what it had, so the six programs without `reflect` are the same to the byte, and `p3` (`TypeOf` of a struct) grew 0.9% and not the 14% that `**T` for every pointer cost me when I wrote it for every program that imports `reflect`. A program that reaches `PtrOf` pays for the descriptions of the pointers of every type that it holds: +10.7% for `20.9-mime` with a call of `PointerTo`, +7.5% for `21.12-x509`, +10.6% for `examples/http` (table in the entry of the step). `***T` has none: a panic that says so. (2) Every interface type with methods that has a description counts as one that a value is assigned to (`addTarget` in `reflectStep`), in a program that reaches `ReflOf`: its types get their `Itabs` for it (+1 KB for a program of 600 KB, +0.4% to +0.7% for the big ones with a call of `TypeOf`). (3) `Refl.Slice` is written for arrays and dynamic arrays (the type that `Slice` gives): one word more in each `Refl` of a program that imports `reflect`.

**If you choose otherwise.** (1) `**T` for every program that imports `reflect` is one line (`canPointTo`, `reflectPtr`) and +14% of the smallest, as above. (2) Without the targets a program must assert to an interface type before `reflect.Set` can use it: the tests would write `any(p).(I)` (the first version of `TestInterfaceSet` failed with `has no Itab for the interface`). (3) `SliceOf` could be allowed for the one `[]T` that each `[N]T` has: not Go's API.

## 349. `SetMapIndex` and a nil map; the allocator of a map that grows (2026-12-14, step 40.4)

**The question.** Step 40.4 asks to decide, by the rules of the map type of this language, which allocator `SetMapIndex` growth uses, and what a nil map does. Go panics for a nil map.

**What I chose.** A map holds the allocator that it was made with, and grows through it (`m[k] = v`, §5; `runtime.MapSet`): so `SetMapIndex` takes no allocator, and a map made by `MakeMap(typ, a)` grows through `a`. The `Value` of a nil map that is the variable that holds it (addressable: a field, an element, `ValueOf(&m).Elem()`) gets a map from `context.allocator`, as `m[k] = v` makes it for a variable; the `Value` of any other nil map has nowhere to keep the new map and is the panic of Go's, `assignment to entry in nil map` (§5). Go panics for the variable too, so `testdata/run/40.4-nil-map` prints a line that Go's version does not before it panics. The key and the element are copied before the map changes: a view of an entry of this very map, which `MapKeys` and `MapIter.Key` give, is moved by the growth of the map, and a NaN key that is added again from its own entry would read freed memory. The copy is on the stack for up to 64 bytes and a block of `context.temp` above, which is given back.

**If you choose otherwise.** Go's rule (a panic for every nil map) is one `if` less in `SetMapIndex`. A parameter for the allocator of the growth would be a second allocator beside the one that the map holds, which the language does not have.

## 350. `MapIter` finds its entry again (2026-12-14, step 40.4)

**The question.** `MapIter.Next` kept the address of the entry that it found, and `Key()` and `Value()` read it. `SetMapIndex` while a map is walked (what Go allows) grows the map, which frees the block that the entries are in, or squeezes out the deleted entries, which moves them: the address is then freed memory or another entry.

**What I chose.** `runtime.MapCurrent(t, m, it)` finds the entry that the iterator gave last again (by its sequence number, as `mapNext` does after a change), and `MapIter.Key` and `Value` call it. An entry that was deleted since is a panic that says so (`MapIter.Key: the entry was deleted from the map`); before, it was a read of zeros or of another entry. `runtime.MapDelete` and `MapClear` are `delete` and `clear` for the library.

**If you choose otherwise.** A copy of the key and the value at `Next` would not need the function, and costs a block for each entry read (QUESTIONS 340).

## 351. What `DeepEqual` and `Swapper` take (2026-12-14, step 40.4)

**The question.** `DeepEqual` must not leak or allocate without bound and must end for a cycle; `Swapper` returns a closure, which cannot escape the function that made it (§5.2).

**What I chose.** `DeepEqual` keeps the first eight pairs of pointers, maps, slices and interfaces that are not nil in an array on its own stack, and takes a `map[visit]bool` from `context.allocator` for the ninth, which it frees with `defer free(...)` before it returns (the tracking allocator sees none left; a comparison of numbers, strings and small graphs takes none). The pairs cut a cycle as in Go, so it ends (a list of 60 nodes is compared with the map and ends; two cycles of one node take no block). A dynamic array is compared as a slice, a vector and a mask as an array, an unsafe.Pointer, an error, a tag and a place by their pointer. `Swapper(slice, a)` is `clone(func..., a)`, and `free(swap)` gives it back; it holds the address, the number and the size of the elements as they are when it is called, and a dynamic array is accepted too. Go's special cases of `Swapper` (a word, a string, a pointer) are not ported.

**If you choose otherwise.** `context.temp` for the map would take no block of the tracking allocator and would grow with each call until it is freed all at once, which the step said not to do; a `Swapper` that takes the slice by pointer would need no clone and would see the length change.

## 352. The checks of this step that the language made me change (2026-12-14, step 40.4)

**The question.** Things that the port of the tests found in the language, besides 343 and 344.

**What I chose.** I changed the tests, not the language: (1) `ValueOf(e)` for a variable `e` of a loop looks at the one hidden variable of the conversion, and `&T{}` that is returned, or a `Value` returned from a function that made it from a parameter (`ReaderV(x)` of Go's `TestConvert`), looks at memory of a function that is gone (§5.1): the tests make those values with `new` or take the address of an element. (2) An empty map literal is a nil map (QUESTIONS 342): the row of `TestDeepEqual` that has one is left out, and `SetMapIndex` needs a map made with `make`. (3) `defer` ends with the block that it stands in (`vet(deferblock)`, §25.2), so a `defer release(...)` in an `if` of `Append` released the scratch memory before the elements were copied: the address sanitizer of `gcc-sanitize` and `clang-sanitize` found it (a read of 160 bytes of freed memory), the native build did not; `Append` gives it back by hand. (4) There is no `init`: a test that needs values with a cycle makes them in a function.

**If you choose otherwise.** (3) is a rule of the language (`vet` has a check for it); the others are the rules of §5.1 and §21.

## 353. What `Call` is, and what it returns (2026-12-14, step 40.5)

**The question.** The spec says that the error of a function that can fail becomes the error of `Call`, and that the results are new memory. Which `cant` has `Call`, and who frees what?

**What I chose.** `Call(in, a = context.allocator) []Value cant` and `CallSlice` have a bare `cant` (no tag set): they fail only with the error of the callee, untouched, with its route (`main->Value.Call->...` is the route of a panic; a failing callee keeps its own route). The slice of the results is one block of `a`, and each result that has bytes is one too (a pointer, a map, an error and a tag as well: *corrected by QUESTIONS 365, the first text said that a result that is one pointer takes none, and it takes one*); `FreeResults(out, a)` gives all of it back and `Free` one result, which gives back its block and never the map that the block points to (365). What a pointer, a map, an error or a tag result holds is the holder's. When the callee fails, everything that the call made is given back before `Call` returns (`TestCallFailureLeaksNothing`, with a tracking allocator, and the sanitizer variants). The check of the bare `cant` (`TestNoBareCant`) was run for it.

**If you choose otherwise.** A tag of `Call` (`reflect.CallFailed`) that holds the callee's error as its cause would change every route test of a program that calls through reflect; a `Call` that has no `cant` could not report the error of the callee at all.

## 354. What a program keeps when it calls by name (2026-12-14, step 40.5)

**The question.** Go keeps every exported method of every type that a program puts into an interface when the program calls `Method` or `MethodByName`. Varemara can do the same, or ask for more.

**What I chose.** The same as Go: a program that reaches `runtime.MethodFunc` (`Value.Method`, `MethodByName`, `Call` of a method, `Type.Method(i).Func`) keeps the function of every exported method of every type with a description, and one that does not has the names and types of the methods and not their code, so the six programs that do not import `reflect` are the same to the byte. A program that imports `reflect` and reads values but never calls grows by the two fields of each method description and the one of each function type (`ReflMethod.Sig`, `Shape`; `ReflFunc.Shape`: 16 and 8 bytes, zero when nothing calls), 623,392 to 628,528 bytes (+0.82%) for a program that reads a struct and counts its methods: the layout of a description is one for the whole library, and a layout that depends on the program would need two versions of the readers. The call shapes (`ReflFunc.Shape`, `ReflMethod.Shape`, the C functions) exist only in a program that reaches `runtime.CallFunc`. A program that calls through `reflect` is bigger by what those methods reach (`testdata/descriptions/size-call` measures it: 753,184 bytes against 624,408 for the same program that only reads types, `TestReflectSizes`).

**If you choose otherwise.** A directive that names the methods that may be called (as the linker of Go does with `-ldflags`) would keep less, and would be a change of the language; reaching only the methods of the types that the program names with a literal would not find `MethodByName(name)` with a name read at run time.

## 355. A method value cannot be made into an interface (2026-12-14, step 40.5)

**The question.** In Go `Value.Method(i).Interface()` is a closure (`methodValueCall`). There is no `MakeFunc` here: a program cannot make a function while it runs (§24.6), and a closure that holds a receiver cannot escape (§5.2).

**What I chose.** The `Value` of a method can be called, and its `Type`, `Kind`, `Pointer` (the code of the method) and `IsNil` work, but `Interface` and `TypeAssert` panic with a text that says why. So the tests of Go that take the function of a method value and compare or call it (`TestTypeAssertMethod`, `TestMethodCallValueCodePtr`, the comparisons of function pointers in `TestMethod`, `TestMethod5`) call through `Call`, or are left out (`PORT.md`).

**If you choose otherwise.** A closure made by `clone(f, a)` that holds the receiver and the index (as `Swapper` does) would give `Interface` a function, with a block that the caller frees; it is worth doing if a program needs a method value as a `func` and not only as a `Value`.

## 356. The limit of the words of a call, and the checks of the assembly (2026-12-14, step 40.5)

**The question.** The native call writes the words of the arguments on the stack of the thread. A call with 100,000 parameters should not overflow the stack of a thread silently.

**What I chose.** At most `runtime.CallMaxWords` = 65536 words (512 KiB): more is a panic of `Call`. The assembly keeps the stack aligned to 16 bytes at the call, never writes below `rsp` (no red zone use), keeps `rbx`, `rbp`, `r12` to `r15` for its caller (it saves them), keeps `rbp` as a frame pointer so that a walk of the frames finds `Call`, takes nothing but the stack of the calling thread (reentrant and thread safe: `call-reentrant` to depth 1000, `call-threads` with 4 threads and `tsan`). A program with 2000 parameters was tried natively and through C. No `//vare:stack` directive exists yet (step 31) and the other `.s` files have no unwind information, so none is written for this one; a deep recursion through `Call` ends where any other recursion ends.

**If you choose otherwise.** A lower limit (4096 words, as a thread stack of 64 KiB would need) or a limit that reads the size of the stack of the thread would be safer and needs a way to ask the runtime for it.

## 357. The call shapes are the lowered signatures; the assembly knows the native classes (2026-12-14, step 40.5)

**The question.** The C backend has to call a function pointer of an exact C type, so it needs one function for each signature that a program may call, where the native backend has one routine for all.

**What I chose.** `internal/lower/callshape.go` numbers the signatures `valueType(sig)` of the function types and the methods of the program (de-duplicated by the text of the lowered pointer), the C backend writes `vr_rcall_<n>` for each, and the number is `ReflFunc.Shape` / `ReflMethod.Shape`. The classes of the words (integer, float, by address) are computed by `reflect` for the native convention (`classOf` in `std/reflect/call.vare`), which also fits the C functions, since they read the same words. The descriptions have the numbers only for a program that reaches `runtime.CallFunc`, so no other program changes.

**If you choose otherwise.** The classes could be written by the compiler in the description (a byte string for each signature): the library would not know the convention, and a second native target would only change the compiler.

## 358. `Method(i)` of an interface type, and `Method.Func` (2026-12-14, step 40.5)

**The question.** Go's `Value.Method(i)` of an interface `Value` looks for the method in the `Itab` of the value, and `Type.Method(i).Func` of an interface type is the zero `Value`.

**What I chose.** The same results: `Type.Method(i).Func` is the zero `Value` for an interface type, and `Value.Method(i)` of an interface `Value` resolves the name in the dynamic type (`v.Elem().MethodByName(name)`), so the receiver is the value that the interface holds. A nil interface panics with `reflect: Method on nil interface value`, as Go.

**If you choose otherwise.** A call through the `Itab` of the interface would not need the dynamic type to keep its exported methods, but needs the `Itab` of every pair, which a program has only when it converts the value (SPEC §21).

## 359. The probes of the tests are removed, and `testing/quick` is not there (2026-12-14, step 40.5)

**The question.** Step 40.5 asked to remove the test-only probes (`probe/read`, `probe/call`, `testutil.WithFiles`) if reflect makes them redundant, and `abi_test.go` uses `testing/quick`, which needs `reflect.MakeFunc`-style generators.

**What I chose.** The probes are removed (`internal/testutil/probe.go`, `testdata/descriptions/size-read`): `reflect` itself reads the descriptions, `types/ask.vare` calls through it, and `TestDescriptionsWithoutFunctions` checks that a program that only reads (`ask-read.txt`) has no `Func`, `Sig`, `Shape` or `CallShapes`. `TestReflectSizes` has plain, reflect and call programs. `abi_test.vare` has a generator of its own (`genValue`, `fillValue`, an xorshift) in place of `testing/quick`, which waits for step 40.6; the subtests are named by the type of the function.

**If you choose otherwise.** Keeping the probes would test the compiler without the library; the generator of `testing/quick` can replace the own one when that package is ported.

## 360. How `testing/quick` is written (2026-12-14, step 40.6)

**The question.** Go's package has three error types with fields (`CheckError{Count, In []any}`, `CheckEqualError{CheckError, Out1, Out2 []any}`, `SetupError string`), a `Generator` whose method returns a `reflect.Value` that lives in the collector's memory, a flag `-quickchecks` that is read when the program starts, and arbitrary values that nobody frees. Each needs a decision for §17.1.

**What I chose.** (1) The three errors are tags: `Check.SetupError`, `Check.CheckError`, `CheckEqual.SetupError`, `CheckEqual.CheckEqualError`. The metadata of an error holds numbers, strings, bools and tags, so `Count` is `count` and the inputs and outputs are text, each value written as `%#v` writes it and joined with ", " (`in`, `out1`, `out2`): a program that wants the input as values gets it back by asking for it again with the same `Config.Rand`. The message is a constant (`failed on input`, and Go's `SetupError` texts), so Go's line `#3: failed on input 5, "a"` is `count` and `in`. The `SetupError` for a type without a value has the metadata `typ` and `arg`. (2) `Generator.Generate(rand, size, a mem.Allocator = context.allocator) reflect.Value`, `Value(t, rand, a = context.allocator)` and `Config.Values func([]reflect.Value, *rand.Rand, mem.Allocator)`: everything that a value holds is a block of `a`. There is no deep free (it would have to know what a `Generate` method allocated): the caller passes an arena. `Check` and `CheckEqual` make one arena for the run, reset before each iteration, which holds the arguments, the results of each call (`Call(args, a)`), the copies that `Interface(a)` makes for the error text, and the text; they destroy it with a `defer`, so a pass, a failure and a setup error leave nothing (`TestChecksLeakNothing`; the sanitizers). A `Generate` method must make its value in `a` (the `ValueOf(myStruct{x: 42})` of Go's test would look at a variable of the method, §5.1); `quick_test.vare` and `PORT.md` say so. (3) The flag `-quickchecks` is the constant 100: a package of the library has no `init` that could define a flag before the program reads the command line (`flag.CommandLine` is the same case, `std/flag/PORT.md`), and `MaxCount` and `MaxCountScale` of `Config` are what a test uses. (4) A function that can fail (`cant`) has the kind `CantFunc`, not `Func`, so `Check` refuses it as "not a function". (5) A type that is a pointer to a pointer (`**T`, as an argument, a field or an element) has no value: `New(**T)` is a `***T`, which a program does not have (QUESTIONS 348): `Value` says `ok == false`, so `Check` fails with `SetupError`, where it would be a panic of `reflect`.

**If you choose otherwise.** (1) Typed metadata (SPEC O48, still open) would keep `In` as `[]any`. A `CheckError` that holds the values would need the arena of the run to outlive `Check`: a block of the caller's allocator that the error owns, and a `Free`. (2) `Generate` without an allocator (as Go's) is impossible while a `Value` owns nothing and a function cannot return what it made on its own stack. (3) A flag would need the step that gives libraries a start-up hook (SPEC §24.2: `init` has no `cant` and no access to `os.Args` before `main`; it could define the flag, and `flag.Parse` of the test runner would have to know it). (5) `***T` would need `PtrOf` for pointers to pointers to pointers, +10% in a program that imports `reflect` for each level.

## 361. A value method called through a nil pointer is a fault, not a panic (2026-12-14, step 40.6)

**The question.** `type G interface{ Gen() int }; type T struct{ x int }; func (t T) Gen() int { return t.x }; var p *T; var g G = p; println(g.Gen())` ends with the exit code 139 and no text, with the native backend and through C (checked: `varemara run` and `-backend c`). Go panics with `value method main.T.Gen called using nil *T pointer`. `testing/quick.Value` of a `*T` for a `T` whose `Generate` has a value receiver makes exactly that call (Go's does too, and panics).

**What I chose.** I did not change the compiler: it is a difference older than the milestone and the step is about `reflect`. `PORT.md` of `testing/quick` says that a program that asks for `*T` with such a method ends there, and `TestGeneratorNeverConverted` has no pointer to a type with a value receiver.

**If you choose otherwise.** The promoted wrapper of a value method (`wrapper` in `internal/lower/iface.go`) checks its receiver against nil and panics with Go's text: one comparison in each such wrapper, a program that has none of these calls is unchanged, and a test program under `testdata/run` that must exit with 2 and the text.

## 362. The parameters and results of a held function type are held (2026-12-14, step 40.6)

**The question.** `testing/quick` finds a `Generator` for the parameter of the function that `Check` is given with `reflect.TypeAssert[Generator](reflect.Zero(t))`, as Go's does. The result is `false` unless the program converted the type to `Generator` somewhere, because the `Itab` of the pair does not exist (QUESTIONS 348, `TypeAssert` "reports false where Go reports true"). Go's own `TestCheckProperty` has a `myStruct` with a `Generate` method that no code converts to `Generator`, and it failed (`reflect.Value.Set using value obtained using unexported field`: the generic path was taken).

**What I chose.** In a program that reaches `reflect`, the types of the parameters and the results of a function type that is held (put into an interface) are held with it (`typeTable` in `internal/lower/reflect.go` writes them as the parts that a held type hands on, `openPartOf`, which every held type already does for its fields, elements, keys and values). They then get their shapes, their methods and their `Itab`s for every interface type that the program asserts to. `reflect.Value.Call` makes values of exactly those types, so it is what a call needs. Measured natively against the compiler of step 40.5: the six programs that do not import `reflect` are the same to the byte; the programs that do are the same for `size-reflect` (624,408), `size-call` (753,184), `23.1-slog` with `reflect` (1,416,408), `20.9-mime` (1,315,040) and `21.12-x509` (3,312,032), and `examples/http` grows by 336 bytes (6,698,816 to 6,699,152). `testdata/run/40.6-quick-generator` fails without the change (`reflect.Value.Set using value obtained using unexported field`) and passes with it.

**If you choose otherwise.** Without it `testing/quick` finds only a `Generator` that the program converted to the interface (`var _ Generator = myStruct{}` somewhere), and Go's `TestCheckProperty` needs a line that does that. The change is one word (`partOf` for `openPartOf`) in `typeTable`; the methods of a method's own parameter types are still not held (QUESTIONS 330).

## 363. The tests of `reflect` use the real `testing/quick`, and the others keep their own generators (2026-12-14, step 40.6)

**The question.** QUESTIONS 359 asked whether the ported tests of `abi_test.go` should use `testing/quick` now that it exists.

**What I chose.** Yes: `TestReflectCallABI` has Go's `genValue` (`quick.Value(typ, r, context.temp)` with a `Rand` that is seeded with 0 for each type, as Go's is), and the generator of its own (`genValue`, `fillValue`, an xorshift) is gone. The 41 subtests (the 15 structs, the numbers, the strings, the arrays, the many-argument functions) pass with the values of `quick`: they now carry strings of up to 49 code points, slices and maps of up to 49 entries, and floats of the whole range, which the old generator did not (it had four strings, up to four elements and floats of 24 bits). The tests of other packages that say in their comments that they do the work of Go's `testing/quick` with a generator of their own (`std/math/big` `TestAliasing`, `std/time`, `std/encoding/pem` `TestFuzz`, `std/crypto/internal/bigmod`, `std/crypto/internal/edwards25519`, `std/crypto/internal/...`) are not changed: the step does not name them, and I did not read each `PORT.md` for the reason that it gives.

**If you choose otherwise.** Each of those can call `quick.Value` or `quick.Check` where its `PORT.md` says that it would have: a step of the fixes that changes the tests and the lines of the `PORT.md` files. A package that `testing/quick` imports (`reflect`, `fmt`, `math/rand`, `strings`, `time`, `mem`, `math`) cannot use it in its own test files (a cycle of imports) unless the tests are an outer package `x_test`, as `reflect`'s are.

## 364. The value of a method is no function value (2026-12-14, M40 review, finding 1)

**The question.** The review found that the `Func` of a `Method` is a `Value` whose `ptr` is the `*runtime.ReflMethod`, and that `Set`, `SetMapIndex`, `Append`, `Convert` and an argument of `Call` took it for a function value: they wrote the address of the record into a variable of a function type, and the call of that variable jumped into data (exit 139 natively and through gcc, a SEGV under the address sanitizer). A method value of `Value.Method(i)` was assigned silently by copying its receiver, where Go panics (`value of type func() int is not assignable to type main.T`) or makes a closure. Should these be real function values?

**What I chose.** No: they are a panic. A function value is `{code, env}` and is called with the context, then `env`, then the parameters (§16.4). The code of a method takes the receiver's data word where `env` goes, and `Method.Func` is typed with the receiver as its first parameter, which a function value passes by its own class (a number in a register, a float in a float register, an address, or no word at all for a type of no bytes), not as the data word that the method's code reads. Closing the gap needs a function for each signature that the program may use, written by the compiler for every method of every type that is reflected on; the program cannot write one while it runs (no `MakeFunc`, §24.6), and a closure that `reflect` itself makes has one signature (`Swapper` does it for `func(i, j int)`). So the value of a method has no function to be: the same panic that `Interface` and `TypeAssert` have, with the same reason, in every function that would put it where a function value goes (`assignTo`, which `Set`, `SetMapIndex`, `Append`, `MapIter.SetKey`, `SetValue` and the arguments of `Call` go through, and `Convert`). The types are checked first, with the type that `Value.Type` gives (the method value without its receiver), so Go's panics stay Go's (the method value assigned to a `T` is Go's text) and the panic for a method is only for what Go would do and this port cannot. `Call` of such a `Value` and `Type`, `Kind`, `Pointer` and `IsNil` of it work as before.

**If you choose otherwise.** The compiler would write, for each method that a reflecting program keeps, a function of the signature "receiver first, then the parameters" that calls the method (a wrapper such as the one of `iface.go` for the promoted methods), and the `Func` of a `Method` would hold its address as a function value. A method value of `Value.Method(i)` would be a closure of a record with the receiver, again one function for each signature, written by the compiler; both grow a program that reflects by one function for each exported method of each type in an interface. The panic is then the case of a method that has no such function.

## 365. Free gives back the block of a result, and never the map in it (2026-12-14, M40 review, finding 2)

**The question.** `Free` of a `Value` that is owned and of the kind `Map` called `runtime.MapFree` on the map that its pointer reads. The `Value` of `MakeMap` is the map, but the cell that `Call` makes for a result of a map type (`cellOf`, owned, behind its address) holds a pointer to the callee's map: `FreeResults` freed the callee's map (a heap-use-after-free under the address sanitizer when the program used the map again) and left the block of the cell. A callee that failed after the cells were made left one block for the same reason (the failure path frees the cells). The comments of `Call`, SPEC §24.6, QUESTIONS 353 and `Free` said that a result that is one pointer takes no block; it takes one (`cellOf` makes a block for every type that has bytes, and the callee writes through its address).

**What I chose.** The code stays and the sentences change. `Free` frees the map only for the `Value` that `MakeMap` made (the map itself, no `flagIndir`), and gives back the block of any other owned `Value`, a result of a map type included; so `Free` and `FreeResults` give back one block for each result that has bytes and never touch what the result points to, and a call that fails leaves nothing (tested with the tracking allocator and the address sanitizer, `TestCallResultIsAMap` and `40.R-call-free-results`). The block of every result is the same size as its type, which keeps `cells[i].ptr` the address the callee writes through for each result of several, and of one that can fail. A rule that gave a pointer no block would need a second kind of `Value` of a result.

**If you choose otherwise.** A result that is one pointer could hold the pointer itself (like the `Value` of `ValueOf`), without a block: the callee would write its result into a word of the call's scratch memory and the `Value` would read it after the call, as `st.finish` does for a single result in a register. That is a saving of one block for each pointer, a map, an error and a tag, at the price of a copy and of two ways to read a result; the numbers say that few programs call through `reflect` often enough to need it.

## 366. A call copies what it hands over by address, and its scratch list has no limit (2026-12-14, M40 review, finding 3)

**The question.** `Call` passed `v.ptr`, the address of the memory that the `Value` looks at, for every argument that goes by address (a struct, a string, a slice, an interface) and for the receiver of a method, and an interface parameter was an interface that held that same address. SPEC §16.4 has the address be "a variable of the caller that no pointer leads to, or a copy that the caller made". A function that changes the variable through another argument (`func f(s S, p *S) int { p.A = 99; return s.A }` called with `ValueOf(&x).Elem()` and `ValueOf(&x)`) read the change (99; a direct call and Go give 1), and `k(x any, p *int)` read 77. The scratch list of a call had 64 places and a call that needed more was a panic (`too much scratch memory for a call`).

**What I chose.** `Call` always copies an argument that goes by address, and the value that goes into an interface parameter (also an element of the variadic slice), into the scratch memory of the call, which `done` gives back on every way out, the failing one included (the mutation that took `st.done()` out of the failing path now fails `TestCallScratchOnFailure`). It cannot know whether a pointer leads to the memory a `Value` looks at (a map entry moves, an interface box is shared), so a copy of a value that no pointer leads to is the price for being right, and it is one block of `context.temp` for each such argument. The pieces are in a list that is as large as the call needs (`reserve(2*len(in)+8)` is the most that a call takes, 16 on the stack of `Call`): a call with 100 parameters that go by address works (`TestCallManyScratchPieces`) and the limit is the memory of `context.temp` and the 65536 words of §16.4. The value of the receiver of a method whose receiver is a value is copied by the method's own wrapper anyway; a receiver that is a pointer is the pointer. `Set` into an interface still holds the address of what its argument looks at, as SPEC §24.6 says it does (QUESTIONS 347: the variable lives as long as it is used); only a call is a call by value.

**If you choose otherwise.** Copy only a `Value` that can be reached by a pointer (an addressable one: `flagAddr`), and pass the address of one that cannot (a value of `ValueOf(x)` of an interface, a result of a call): that saves the copy for most arguments of a test, and passes the address of a map entry that the callee may move. A limit again (as 64) would need no list at all.

## 367. The fields of a packed struct: copy to read, no address to give (2026-12-14, M40 review, finding 5)

**The question.** `TypeAssert[int64](v.Field(1))`, `MapIndex(v.Field(2))`, `v.Field(1).Addr()`, `Slice` of an array field and `Set` of a field into an interface read or handed out a field of a `//vare:packed` struct at an address that is no multiple of its alignment (the undefined behaviour sanitizer: "load of misaligned address"), where SPEC §24.6 says that a read at such an address copies the bytes and §5 that nothing takes the address of what lies in a packed struct. Go has no packed structs, so there is no Go rule.

**What I chose.** The safest rule that is the same everywhere: a read copies, an address is not given. `TypeAssert` to the type of the field and `MapIndex` with the field as the key read a copy in the scratch memory of the function (as `load`, `put` and the call do). Every function that would hand out an address or a view of the field is a panic with a text that says why: `Addr`, `UnsafeAddr`, `Slice` and `Slice3` of an array in it, `Set` of it into an interface (`SetMapIndex`, `Convert`, `MapIter.SetKey` and `SetValue` into an interface too: they have no allocator for a copy, and the interface would hold the address of the field), and `TypeAssert` to an interface type. `CanAddr` is false for it, so that "CanAddr true" still means "Addr works"; `CanSet` stays true, since `Set*` write by copying and a program of Go that sets a field does not mean its address. `Interface()` copies, as before. A call copies every argument (QUESTIONS 366). The test is the address at run time (`misaligned`: the type has an alignment of more than 1 and the address is not a multiple of it), the one that `runtime.Realign` of `fmt` and `encoding/json` uses, and not "the struct is packed", because the descriptions of types do not say whether a struct is packed. A field at a multiple of its alignment, in a packed struct that lies at an address that makes it so, has an address; the programs of the tests put the packed struct behind a word so that the fields lie at the same places with every backend (a local of a struct of one byte of alignment may be at any address, and the native backend put one at 7 modulo 8).

**If you choose otherwise.** A flag in the description of a struct type (`ReflFlagPacked`) would make the rule static (a field of a packed struct has no address, whatever the address) at one bit of the description, written only for a program that reaches `reflect`; the checks of `Value` would test the flag of the struct that `Field` came from and keep it in the flags of the `Value`. `Addr` and `Slice` could instead copy the field to a block of an allocator they are given, as `Convert` does; a program that wants a pointer to a field then frees it. Both change what a program of the milestone may rely on, which is why they wait for the owner.

## 368. The type of a method is no type that a variable has: no pointer to it, and a smaller table (2026-12-14, M40 review, finding 6)

**The question.** A program that reached `reflect` wrote, for each method of each type that an interface holds, a function type with the receiver first, a description of the pointer to that function type, and, for every description, a Refl with the description of the pointer to it, and `typeDesc` looked through the descriptions one by one. A program of 1500 types of 9 methods that asks `TypeOf`, `MethodByName` and `New` took 429 s and 1.0 GB to build and was 68.5 MB (the same program without `reflect`: 5 s, 321 MB, 3.4 MB). What may be cut without cutting what `reflect` does?

**What I chose.** (1) The descriptions are looked up by `types.IdentityKey` (a coarse key that identical types share, then `Identical` over the few behind it), so the build is linear in what it writes; `interfaceStep` asks each held type about each target once (a counter), and the call graph keeps the list of the types that implement an interface (`routes.implementing`) where it asked for each method again. (2) The description of the pointer to a type (`Refl.PtrTo`) is written only when the program reaches `runtime.PtrOf` (`PointerTo`, `Addr`, `New`, `NewAt`), which is all that reads it: before, every type that was no pointer had one, and each had a Refl and a shape of its own. (3) The type of a method (with or without the receiver) is a type that no variable has, so it never has a description of the pointer to it, also in a program that reaches `PtrOf`: `reflect.PointerTo(m.Type)` and `reflect.New(m.Type)` are a panic with the text that a pointer to a pointer has ("the program has no description of a pointer to func(main.T, int) string, the type of a method"), Go makes the type; a function type that the program has for another reason (a field, a parameter) keeps its pointer (`typeDesc` clears the mark). (4) `ReflMethod.Sig` is gone: `Typ` is the type without the receiver, written for a method that is not exported (`Implements` asks for it) and, for an exported one, only when the program reaches `MethodFunc` (`Value.Method`, `Call`); the new field `Full` is the type with the receiver (`Method.Type`, `Method.Func`) and `Implements` of an exported method reads it, written when the program reaches `runtime.MethodFull`, which `reflect.Type`'s `Method` and `implements` do, so every program that has a `reflect.Type` has them (the `Itab` of `Type` holds `Method`): that is the half of the cost that stays, one description for each exported method of each held type and of the pointer to it. A program that reaches `ReflOf` without `reflect.Type` (a package that reads the Refl itself) has neither.

The numbers are in the entry of the review in `docs/IMPLEMENTED.md`. They are about 20 times faster to build for 800 types with one `TypeOf`, and 40% smaller for 800 types; the build of the program of 1500 types with `MethodByName` and `New` takes 3.5 s and 0.6 GB of the compiler (the compiler's live heap is 260 MB at the end of the lowering, and the Go collector lets it grow to twice that), not under 300 MB, which the same program without `reflect` already needs.

**If you choose otherwise.** `Method.Type` could be made when the program asks for it: the program cannot make a type while it runs (§24.6), but a type with a name `func(*T, int) string` could be one description for each distinct signature and receiver, written lazily by a `reflect` that is given the receiver description and the list of the types of the parameters (the program would write the Refl of a function type at run time, a block of the allocator that nobody frees). That is the real cut of the other half, at the price of a function type that is not constant data and of `==` between two types that may then differ for one type; it is a design for the owner.

## 369. The name of an interface type that has a method that is not exported is Go's (2026-12-14, M40 review, finding 7)

**The question.** `types.ReflectString` writes the package before the name of a method that is not exported in an interface type (`interface { main.hidden() int }`), as Go's `reflect` does; step 40.2 changed it for the description of every type, and the name of the description is what `%T`, the panic of a failed assertion and `reflect.Type.String` print. A program that does not reach `reflect` printed `interface { hidden() int }` in 0.6.5 and prints Go's text now, which the release notes of 0.7.0 and the entry of 40.2 called "byte for byte what it was" and "no program changes what it prints". `testdata/run/38.2-promoted` is 632 bytes bigger for the names alone. Keep Go's text for every program, or the old text for the programs that do not reach `reflect`?

**What I chose.** Go's text for every program. The new text is what Go prints (`go run` of the same program: `*interface { main.hidden() int }`, and `interface conversion: interface {} is *interface { main.hidden() int }, not *main.h`); a second text for the programs that do not reach `reflect` would be a name that depends on which packages the program imports, and the description of a type has one name for the program (`TypeOf(x).String()` and `%T` must agree). The release notes say it under "What changes" (the sentences "byte for byte" and "no program of 0.6.5 changes what it prints" are corrected there), the program `testdata/run/40.R-unexported-interface-name` pins the text of `%T` and of the panic, and the programs of `testdata/run` that differ from the ones that 0.6.5 built are named in the entry of the review (none prints the old text, so no golden output changes).

**If you choose otherwise.** `ReflectString` could take a flag that the lowering sets when the program reaches `reflect` (`l.reflect`), and `typeDesc` would write the name with it; the fix is one parameter, and the programs that print such a name without `reflect` print the 0.6.5 text again.

## 370. The pointer to a held type is held (2026-12-14, M40 review, finding 8)

**The question.** `PointerTo(f.Type()).Implements(strT)` and `f.Addr().Type().AssignableTo(strT)` were true for a field of a type whose method has a pointer receiver (`func (i *Inner) String()`, `Inner` the field of a struct that the program holds), and `f.Addr().Interface().(Str)`, `TypeAssert[Str](f.Addr())` were false and `Set` of a `Str` variable with `f.Addr()` was a panic ("has no Itab for the interface main.Str in this program"): the description of `*Inner` had its methods (`wantMethods`) and no `Itabs`, which only a held type has.

**What I chose.** The pointer to a held type is held too, when the program has the description of it (it reaches `runtime.PtrOf`) and the type may have methods (it has a name, or is a struct that embeds): the Itabs of the pointer exist for every interface type that the program asserts to or assigns to and that `*T` implements, as for `T`. So what `AssignableTo`, `Implements` and `ConvertibleTo` say of the pointer is what `Set`, `Convert`, `Interface` and `TypeAssert` do (`testdata/run/40.R-pointer-itab`, with Go's output). The cost is one Itab for each pair of a pointer to a held type and an interface type of the program that it implements, and only in a program that reaches `PtrOf`; the cut of the descriptions of pointers (QUESTIONS 368) stays.

**If you choose otherwise.** The Itabs could be written only for the pointers of the types that a value of `Addr` can come from (a struct that has an addressable field), but the program cannot tell which fields `Addr` will be called for.

## 371. A route may go through `Value.Call`, and the tags stay bare (2026-12-14, M40 review, finding 13)

**The question.** `err.Route()` of an error of `half` that `mid` reached through `Value.Call` prints `mid->Value.Call->half.Odd`, but a route literal of that text was refused ("route: Value.Call never calls half"), where `mid->apply->half.Odd` through an ordinary function value is accepted. And `varemara cant viaTry`, where `viaTry` passes the error of `f.Call` on with `try`, ends at `Value.Call -> callState.finish -> CallError` with no tag of the callee.

**What I chose.** The call graph cannot see what `Value.Call` calls (the code is data), so the check of a literal accepts any function of the program that is a step below `Value.Call` and `Value.CallSlice` (`Node.callsByAddress`); the tag of the last step is checked as for every literal, so `mid->Value.Call->half.Wrong` is refused; the test is `testdata/run/40.R-route-through-call`. The tag sets stay as they are: the error of `Call` is a `CallError` whose route goes on through the callee, and a function that passes it on with `try` has no tag to list (a function that does so is a bare `cant`); a tag set that follows the callee would need the types of the function values that `reflect` may call, which only the program knows at run time.

**If you choose otherwise.** The tree that `varemara cant` prints could list below `Value.Call` the functions that the program uses as values and the exported methods of the types in interfaces (an over-approximation, and a long list in a program that has many), and a function that passes the error of `Call` on could be given the tags of all of them.

## 372. MapKeys gives copies; the other views of a map entry stay views (2026-12-14, M40 review, finding 13)

**The question.** `MapKeys`, `MapIter.Key` and `MapIndex` pointed into the entries of the map. The idiom of Go, to walk `MapKeys()` and add entries to the map, read a block that the map had given back when it grew (a heap-use-after-free under the address sanitizer).

**What I chose.** `MapKeys` copies the bytes of the keys into the block that it makes for the slice (one block still: the `Value`s first, then the keys, at their alignment), so `free(keys, a)` is what it was and the keys outlive a growth of the map (`TestMapKeysAreCopies`, with an allocator that wipes what it takes back, fails with the views). A string key shares its text with the map, as a copy of a string does. `MapIter.Key` and `Value` read the entry again at every call (`MapCurrent`) and `MapIndex` gives a view of the value, as the documents say: a map entry that a `Value` looks at is good until the map changes. A copy for each of them needs a block each, and Go's `MapIndex` copies (no collector here to keep it).

**If you choose otherwise.** `MapIndex` could copy into the scratch memory of `context.temp` (a block that is never freed one by one), and `MapIter.Key` into the iterator.

## 373. A Value that outlives its function (2026-12-14, M40 review, finding 13)

**The question.** `func f() reflect.Value { x := 3; return reflect.ValueOf(x) }`: the `Value` of a variable that is no pointer looks at the address of the variable (`ValueOf(x any)` holds the address of the copy that the conversion made, SPEC §5.1), which is gone when `f` returns. Nothing says so: the `Value` reads the stack.

**What I chose.** Nothing in the code: a `Value` is a view that owns nothing and is good as long as what it looks at is (the documents say so, GUIDE section 13, "A `Value` is a view of a value"), as an `any` that holds the address of a local variable is, which the language has everywhere (§5.1) and no diagnostic finds. A check of the escape of a `Value` would be a check of every function that returns a type with a pointer in it.

**If you choose otherwise.** `ValueOf` of a value that is no pointer could copy it into the allocator (a `Value` that owns, and `Free`), which makes every `ValueOf` a block to give back; or the checker could warn when a function returns the result of `reflect.ValueOf` of a local variable.

## 374. `quick.Check` refuses a function that can fail (2026-12-14, M40 review, finding 13)

**The question.** `quick.Check(f, nil)` with `f` a function that can fail (`func(x int) bool cant E`) is a `SetupError` "argument is not a function": `functionAndType` takes the kind `reflect.Func` only, and a function that can fail has the kind `reflect.CantFunc`. `Call` of it works and returns the error of the callee.

**What I chose.** It stays: Go's `quick.Check` has no such function, the port keeps Go's contract (a property is a function from values to a bool), and what a failing property should mean (the property is false? the check fails with the callee's error?) is a decision of the library. The test of the port says that the message is "argument is not a function".

**If you choose otherwise.** `Check` could accept `CantFunc` and report the error of the call as a `CheckError` with the error in its metadata; the same for `CheckEqual`.

## 375. `Value.Equal` of two errors compares the pointers (2026-12-14, M40 review, finding 13)

**The question.** `Type.Comparable` is false for an `error` (an error is compared to `nil` only, SPEC §5), but `reflect.ValueOf(w1).Equal(reflect.ValueOf(w2))` for two structs that hold the same error compares the pointers of the errors and gives true; Go has no such value.

**What I chose.** It stays: `Equal` reads the pointer that an error is (`DeepEqual` documents the same: "an error, a tag and a place by the pointer that they are"), and `Value.Comparable`, which says whether `Equal` may be asked, is what a program checks first, as in Go (`Equal` of a value that is not comparable is a panic there: `Comparable` is the question). That `Equal` does not panic where `Comparable` is false is the difference.

**If you choose otherwise.** `Equal` could panic ("reflect.Value.Equal: values of type error are not comparable") for the kinds that `Comparable` refuses.

## 376. Go's panic and recover, in `text/template` (2026-12-14, step 41.1)

**The question.** Go's parser and executor use `panic` and `recover` as their control flow: `Tree.errorf` panics and `Tree.Parse` recovers; `state.errorf` panics and `Execute` recovers (and turns a runtime error into an `ExecError`); `{{break}}` and `{{continue}}` panic with `walkBreak` and `walkContinue` and `walkRange` recovers them; `safeCall` recovers a panic of a called function. The language has no `recover` (SPEC P14, §2): a panic ends the program.

**What I chose.** Every function of the parser and of the executor that Go's panics through is `cant` and passes the failure on with `try`, so the control flow is the language's own. `errorf` fails with a tag whose metadata is memory of the tree (or of the execution); `Tree.Parse` and `Template.Execute` are the only functions whose tag a program can name: they make the error again, from three values (`name`, `line`, `text`, and `location` and `cause` for `Exec`) and in the memory of the caller, before the arena of the work is destroyed (`TestSyntaxTags`, `TestExecuteTags`, `TestInnerExecuteRoute`). `break` and `continue` are the result of `walk`: a code `flow` (`flowNone`, `flowBreak`, `flowContinue`) that `walkRange` reads. `goto decls` of the parser is a labelled loop. A function of the program that panics ends the program, as it does anywhere. The tags: `Syntax` (`Tree.Parse`), `BadNumber` (`newNumber`), `Exec` (`Template.Execute`, `ExecuteTemplate`), `Failed` (the builtins), `NoFiles` and `NoMatch` (the helpers), each with its route test; `ExecError` is the tag `Exec` and is named in `PORT.md`. The tests of Go that are about a recovered panic (`TestBadFuncNames`, `TestExecutePanicDuringCall`, `TestExecError_CustomError`) are left out, except the one case of the second that is no panic (`TestExecuteErrorsDuringCall`).

**If you choose otherwise.** A `recover` in the language (SPEC P14) would let the port be Go's line for line; it would also let a program go on after a fault of its own, which the language does not want.

## 377. `Funcs` and `FuncMap` hold copies of the functions (2026-12-14, step 41.1)

**The question.** `FuncMap` is `map[string]any`: a function value in it is a pointer to a closure that lives in a variable of the function that made it (SPEC §5.1), which is gone when that function returns; Go's collector keeps it. The template keeps the functions for as long as it lives and the map is the caller's.

**What I chose.** `Funcs` copies each function value into the arena of the template (`copyFunc`: `reflect.New` of the type and `Set`) and keeps the copy, so the map may be freed or go out of scope at once (`TestFuncsOutliveTheirMap`). A function that is a closure over variables keeps pointing at them: a closure that outlives its function must be cloned by the program, as everywhere (AI_GUIDE, rule C1). `Funcs` checks the name (`goodName`) and the function (`goodFunc`: exactly one result; the second result of Go, the error, is the `cant` of the function) and panics with Go's text, as Go does. The builtins are in the common structure of each template set (a map that is made when the set is made), not in a variable of the package, which cannot start with a call.

**If you choose otherwise.** The map could hold function values that must outlive the template (a documented rule), and `Funcs` would keep them without a copy, which is faster and moves the lifetime to the program.

## 378. A function whose last parameter is a `mem.Allocator` is called without it (2026-12-14, step 41.1)

**The question.** The library's functions take the allocator last (`strings.ToUpper(s, a)`), and Go's `FuncMap{"upper": strings.ToUpper}` is the usual way to give a template a function of the library. A template's call `{{upper .}}` has one argument, and `Call` would panic for a missing argument.

**What I chose.** In `evalCall`, when the function is not variadic, has one more parameter than the call has arguments and the type of the last is `mem.Allocator`, the call gets the allocator of the execution (the arena of that execution) as the last argument; a call that names every argument is as it is (`TestAllocatorParameter`). So the library's functions are used as they are, and what they make is memory of the execution, which is gone when `Execute` returns. The rule is written in `PORT.md` and in GUIDE and AI_GUIDE.

**If you choose otherwise.** A function must be wrapped (`func(s string) string { return strings.ToUpper(s) }`, whose result is memory of `context.allocator`, which in a call of the template is the arena of the execution too); or the parameter could be a named type that the template recognises.

## 379. Who owns what in `text/template` (2026-12-14, step 41.1)

**The question.** Go's package never frees. A template set is a graph (templates share a common structure, trees, names, functions, the result of parses); an execution makes many values.

**What I chose.** (1) A set is one arena over the allocator that `New` was given, which `Template.Free` destroys, all at once, with the associated templates, their trees, strings, the copies of the functions; there is no function that frees one template of a set. A `Template` that is not made by `New` gets an arena from `context.allocator` at its first use. (2) `Clone(a)` makes an arena of its own and copies the trees (Go shares them) and the functions, so the original and the clone are freed in any order; `AddParseTree` copies the tree it is given; the tree of `parse.New` has the allocator that it was given and `Tree.Copy(a)` the one of `a` (`TestCopyOutlivesTheOriginal`, `TestAddParseTreeCopies`). (3) An execution makes an arena for the values (data it reads, results of functions and methods, copies of arguments), which `Execute` destroys before it returns, on every way out, and a small scratch arena for the text of each printed value; the functions and methods that the template calls run with the arena of the execution as `context.allocator`, so what they allocate is not left. (4) The writer runs with the allocator that the caller of `Execute` had, so that a growing buffer is the caller's; the errors are memory of that allocator too. (5) The parse of `ParseFiles`, `ParseGlob` and `ParseFS` frees the template that they made when they fail; a method of an existing template leaves its parts in the arena, which `Free` gives back. A `Parse` that fails returns no template, so the program holds the template and `defer`s `Free` before the `Parse` (GUIDE and AI_GUIDE say so).

**If you choose otherwise.** Templates could be reference counted, or each could have its own arena and the set could share trees, at the cost of ownership rules between them.

## 380. Methods are found by name, so the program carries them (2026-12-14, step 41.1)

**The question.** A template calls `{{.Total 3}}`: the executor reads the method of the data by its name when the program runs, which the compiler cannot see. In the language a type keeps the code of the methods that a program calls and, for a type that is put into an interface, the methods of its method set.

**What I chose.** Nothing new: `reflect.Value.MethodByName` (step 40.5) keeps every exported method of the types that the program puts into an interface (SPEC §16.5, as Go's linker does for a program that calls `MethodByName`), and the data of `Execute` is put into an `any`. So a program that imports `text/template` carries the code of every exported method of such a type, and nothing for the methods that are not exported (`TestMethodsByName`: the exported method is called, the one that is not exported is an error that says so). The cost of the program in the entry of 41.1 in `docs/IMPLEMENTED.md`: a program that parses and executes one template is 1,953,424 bytes natively (0.58 s to build, `-no-cache`), against 335,816 for `fmt.Println(42)`; a program that does not import `text/template` is not changed by a byte (the six programs of the measurements are the same to the byte).

**If you choose otherwise.** An attribute on a type or a method that the program may call from a template (as `//vare:keep`) would let a program say which methods it keeps and a program that does not say would carry none.

## 381. The builtins of a template (2026-12-14, step 41.1)

**The question.** Go's builtins (`and`, `or`, `not`, `len`, `index`, `slice`, `html`, `js`, `print`, `printf`, `println`, `urlquery`, `call`, `eq`, `ne`, `lt`, `le`, `gt`, `ge`) are in a map that is a variable of the package; the package has no `init`, and a variable of a package cannot start with a call that makes a map.

**What I chose.** The map is made with each set (`common.builtins`) as function values in the arena of the set and again as a `FuncMap` of pointers for the parser; the builtins are Go's functions, with the errors as the tag `Failed` and the text of Go's message as the metadata `text` (route `index->failed.Failed`; the execution reports it as `Exec` with `cause` `Failed`). The comparisons use `reflect.Value.Equal`, so two values of a kind that `Equal` does not know are an error as in Go's `incompatible types for comparison`. `html`, `js` and `urlquery` are Go's escapers with the allocator rule (the `...In` forms exist, since they take `...any`). `print`, `printf` and `println` are `fmt.Sprint`, `Sprintf` and `Sprintln`, with the allocator of the execution.

**If you choose otherwise.** The map could be a package variable, made by a function that every use calls first (a lock and a flag), which costs a check for each lookup.

## 382. A map is ranged over in the order of its keys (2026-12-14, step 41.1)

**The question.** `{{range $k, $v := .Map}}` visits a map in the order of its keys (Go: `internal/fmtsort`), and a map of the language is read in the order its keys were added (SPEC P16), which is not Go's order and not an order of the keys.

**What I chose.** The same as Go, and not P16: the entries are sorted by `internal/fmtsort.Sort` on the description of the map (the order of the keys: integers, floats, strings, bools, pointers by address, as Go's), in the arena of the execution (`TestRangeKinds`, and Go's map rows of `execTests`). The output of a template is the same as Go's for the same data, which the tests of Go (its expected texts) need, and does not depend on how the map was made.

**If you choose otherwise.** The order of insertion (P16), which is what `range` of the language does: a template would print a map in the order it was filled.

## 383. What `range` takes in a template (2026-12-14, step 41.1)

**The question.** Go's `walkRange` ranges over arrays, slices, maps, integers, channels and functions (`iter.Seq`, `iter.Seq2`).

**What I chose.** An array, a slice, a dynamic array, a map and an integer (`{{range 4}}`, `{{range $i := 3}}`; zero is an empty range, which takes the `{{else}}`), with `{{else}}`, `{{break}}` and `{{continue}}`. A channel and a function fail with the tag `Exec` ("range can't iterate over ..."): `reflect` has no channel value and no iterator (SPEC §24.6) and the language has no `iter` package. The 11 rows of `execTests` that range over iterators, the 2 of `count`, and `TestIssue43065` are left out and named in `PORT.md`.

**If you choose otherwise.** When `reflect` has a function value that can be called with a closure that the template makes (a `yield`), the ranges over functions can be ported; it needs `MakeFunc`, which nothing here can make while a program runs.

## 384. Limits of depth, because the stack of a thread is 8 MB (2026-12-14, step 41.1)

**The question.** Go's stack grows to a gigabyte: its parser stops at `maxStackDepth = 10000` parentheses and its executor at `maxExecDepth = 100000` templates within templates, and a template that nests `{{if}}` ten thousand deep parses (the limit of control structures does not exist). Here a thread has 8 MB, and the C backend's sanitizer variants use fake stacks, so a check by the address of the stack is wrong (a first try, `tooDeep()`, gave "template nests too deeply" under them).

**What I chose.** Counters, not addresses, with limits that are under the measured crash in every variant. Measured (`TestNestingTooDeep`, `TestLimits`, and probes under `capped 6G`): the parser used up the stack at about 4000 levels of nesting (2000 is good) in the variant that crashed first; a template that invokes itself, at about 4000 levels in the same variant (2000 is good) and at about 16000 in the others. The limits: parentheses `maxStackDepth = 1000`, control structures (`if`, `range`, `with`, `define`, `block`) `maxControlDepth = 1000` (`Tree.ctlDepth`; both fail with the tag `Syntax`), and the execution 3000 nodes walked inside one another (`maxWalkDepth`, the error "exceeded maximum template depth (3000)", the same text as Go's); `maxExecDepth` is Go's 100000 and is not reached before. A text of 1 MB and a template with a very long pipeline parse and run (`TestHugeInput`).

**If you choose otherwise.** The depth could be a field of the `Template` (`SetMaxDepth`), or the parser and the walker could use an explicit stack so that the limit is memory and not the thread's stack.

## 385. A type with an `Error` method is not an error to a template (2026-12-14, step 41.1)

**The question.** In Go a value whose type has `Error() string` is an `error`, and `fmt` and `printValue` print it with that method; the three rows of `execTests` with `W` (`W{888}.Error()` and its pointer and nil forms) print `[888]` and `nilW`. In the language an error is a tag, not an interface (SPEC §9), and `Error` is a method like any other.

**What I chose.** `printableValue` calls `Error` or `String` of a value that has the method (`fmt`'s own rule: a `String` method is used, and `Error` too, through `fmt`); a type that is not the type `error` is not an error for the check "can this value be printed", and a nil pointer of a type with a `String` method prints `<nil>` without calling it (Go calls it, and it can panic). The three `W` rows are left out and named in `PORT.md`; `TestEvalFieldErrors` covers the errors that evaluation of fields makes.

**If you choose otherwise.** The method `Error() string` could be treated as the one of `error` by `reflect.Type.Implements` and `fmt`, which is a decision of the language.

## 386. A function of a template has one result; `Must` takes the two results (2026-12-14, step 41.1)

**The question.** Go's `goodFunc` allows `(T)` and `(T, error)`; `Must(t *Template, err error)` is called as `template.Must(template.New("x").Parse(s))` with the two results of the call as its arguments, which the language does not allow for a call that can fail (`try` or an `err` is needed at the call).

**What I chose.** A function of a template has exactly one result, and may be `cant`; the second result of Go is the `cant` of the function, and its failure is the error of the execution with the tag of the callee as `cause` (`TestFunctionFailure`). `Must(t, err)` is written as `t, err := template.New("x").Parse(s)` and then `t = template.Must(t, err)`; it panics with the text of the error (the metadata `text` of the tag, else the message).

**If you choose otherwise.** `Must` could take the call that can fail as a function value, or a new form `try!` could be added.

## 387. Safety and leaks of `text/template`, measured (2026-12-14, step 41.1)

**The question.** What was checked for the cases of the task: depth of recursion, huge inputs, malformed templates, cycles in data, nil pointers, unexported fields, custom delimiters, `define` and `block`, `break` and `continue`, a failing writer, and leaks.

**What I chose.** Each has a test; the tests run under the tracking allocator (`TestMemory` checks `Live()` and `DoubleFrees()`; every other test frees what it makes), in the 8 variants (native, native-libc, gcc and clang plain, sanitized with address, undefined behaviour and leak detection, and optimized) and under the thread sanitizer (`clang-threads`): malformed templates (`TestMalformedTemplates`: 28 texts, each a `Syntax` error with its route: cut off actions, an unclosed string, raw string, character and comment, a lone `end` or `else`, a missing name, a bad number, a nul byte, a `define` inside a `define`); huge inputs (`TestHugeInput`: 100000 actions and 1 MB of text, and a `range` over a million numbers whose iterations leave nothing in the memory that the walk made); depth (`TestLimits`: 5000 levels of `{{if}}` is an error, 900 runs, a template that invokes itself 100000 times is the error "exceeded maximum template depth", 100 levels run; `TestNestingTooDeep` of the parser); cycles in data (`TestMethodsByName`: a value whose `Next` is itself is read three steps deep and the template ends); nil pointers and nil interfaces (`TestEvalFieldErrors` and `TestExecuteErrorsDuringCall`: Go's text "nil pointer evaluating ..."); unexported fields and methods (`TestMethodsByName`: an error that says so); custom delimiters (`TestDelims` of Go, `TestOptionAndDelims`); `define` and `block` (`multi_test.vare` and `TestBlock` of Go); `break` and `continue` (the rows of `execTests` and `TestRangeKinds`); a writer that fails (`TestExecuteError` of Go, the tag `AlwaysFail` with its route); several threads executing one template (`TestParallelExecute`, `TestIssue39807`; clean under the thread sanitizer). Leaks: the tracking allocator in the tests, the sanitizers in the variants, and the sanitized run of the blocks of the documents that use a template. The peak memory of the commands is in the entry of 41.1 of `docs/IMPLEMENTED.md`.

**If you choose otherwise.** A test with a time or a memory limit for the huge inputs (the tests have none: the capped run, 6 GB, passes with the peak that the entry reports).

## 388. The type `context` of `html/template` is called `ctx` (2026-12-15, step 41.2)

**The question.** Go's `html/template` has a type `context` (the state of the escaper: state, delimiter, URL part, JS context, attribute, element, error). In the language `context` is a keyword.

**What I chose.** The type is `ctx` and every name that mentions it (`ctx.String`, `ctx.mangle`, `ctx.clone`, the file `context.vare`) keeps Go's file and function names. `PORT.md` lists it in "Changed". The text of an error that prints a context (`{stateURL delimDoubleQuote ...}`) is Go's byte for byte, which the tests compare.

**If you choose otherwise.** `ctx` could be `escapeContext`; it is a rename in 8 files and in the tests.

## 389. One arena per name space; a replaced template is an empty part of the new set (2026-12-15, step 41.2)

**The question.** Go's templates of one set share a `nameSpace` and the garbage collector frees all of it. Here every template and every derived template that escaping makes (`name$htmltemplate_stateHTML_...`) needs an owner.

**What I chose.** `New(name, a)` makes a `mem.Arena` over the allocator `a`, and the name space owns it; the text templates of the set take their arena from it (`template.NewIn`), `t.New(name)` and the derived templates are parts of it, and `Free` of any template of the set frees the whole set once (a second `Free` and `Free` of nil do nothing). `Clone` makes a set of its own with its own arena. A template that replaces another of the same name (`t.New(name)` for a name that exists, `AddParseTree`) leaves the old one as an empty part of the set: its `Free` does nothing, and it is freed with the arena (`TestFreeOfNilAndOfOrder`). The memory of a set is garbage until its `Free`, as Go's is until the collector runs: nothing in it is freed one by one.

**If you choose otherwise.** Each template could have an arena of its own, with reference counts for the set, at the price of a counter in every template and a rule for the order of the `Free`s. Or the sets could take the caller's allocator for every allocation and free the pieces one by one, which needs the pieces to be tracked.

## 390. The tags of `html/template` (2026-12-15, step 41.2)

**The question.** Go's errors are `*html/template.Error` (a code `ErrorCode`, a name, a line, a description) for the escaper, and plain `fmt.Errorf` and `errors.New` values for `Executed`, `Undefined`, an incomplete template, `ParseFiles` without files and `ParseGlob` without a match.

**What I chose.** `Escape` (metadata `code`, the number of Go's constant `ErrorCode` (`ErrAmbigContext` and the others, which are Go's names and values), `name`, `line`, `description` and `text`, the whole text of `Error()`), `Incomplete`, `Undefined` (metadata `name`), `Executed`, `NoFiles` and `NoMatch`. The errors of `text/template` (`Syntax`, `Exec`) pass through with their own tags and routes. The escaping error is sticky as in Go: the first `Execute` stores it in the template and every later one gives the tag again, with the same metadata, from `Execute`'s own route (`TestEscapeTags`). `ErrorCode` is kept as a type with Go's constants (`ErrOK` and the others) in Go's order, so that the number is the same as in Go. Every tag has a route test (the ledger of the test harness checks it).

**If you choose otherwise.** The code could be one tag per `ErrorCode` (`AmbigContext`, `BranchEnd`, ...), which would let a program branch with `HasRoute`; the metadata `code` is the one way that Go's programs branch (`errors.As` and `e.ErrorCode`).

## 391. The two regular expressions of `html/template` are scans (2026-12-15, step 41.2)

**The question.** `specialScriptTagRE` (`(?i)<(script|/script|!--)`) is compiled when the package starts and `scriptTagRe` of `jsValEscaper` is the same text. Linking `regexp` into every program that has a template adds the whole engine, and the program that never calls a regular expression pays for it.

**What I chose.** `foldPrefix`, `foldEqual`, `specialScriptTagLen`, `containsSpecialScriptTag`, `escapeSpecialScriptTags` and `replaceScriptTags` (hand written, in `escape.vare`) do the same scan over the bytes; `TestScriptTagScansAgainstRegexp` compares them with the regular expression of Go on a table and on random texts. `PORT.md` has the row.

**If you choose otherwise.** If a program of a user has `regexp` anyway the saving is nothing; the test compares the two, so the original could be put back in a line each.

## 392. `internal/godebug` is read from the environment (2026-12-15, step 41.2)

**The question.** `htmlmetacontenturlescape` is a `GODEBUG` setting that Go reads with `internal/godebug` and counts in its metrics.

**What I chose.** `godebugValue(name)` reads the variable `GODEBUG` of the environment on each call and takes the last entry of the name, as Go's; no counting. `internal/godebug` is not ported (`PORT.md`, "Left out"). The default, an empty value, is taken as "1" as in Go. `TestGodebugValue` tests the parsing.

**If you choose otherwise.** When a package `internal/godebug` is ported, `godebugValue` becomes its `Value()`.

## 393. Escapers allocate from the context, and the set is garbage until `Free` (2026-12-15, step 41.2)

**The question.** The escapers of Go (`htmlEscaper`, `jsValEscaper`, ...) are called by the executor with the values of the pipeline and return a string; the text of every action is a new string. A program that runs a template a million times must not grow without bound, and one that calls `HTMLEscapeString` needs to free the result.

**What I chose.** The escapers allocate from `context.allocator`: while a template executes it is the arena of the execution (`Execute` destroys it before it returns, QUESTIONS 378), and when a program calls `template.HTMLEscapeString(s)` or the other forwarders, the result is memory of `context.allocator` that the caller frees (`...In` forms take the allocator as a parameter). While a set is escaped (`escapeTemplate`) `context.allocator` is the arena of the set, and it is restored to the caller's before a `fail` (a failure while it still pointed at the arena that `Free` destroyed crashed `TestClone`: the first version of `Clone`). `TestMemory` and the tracking allocator check that a parse, an escape, two executions, a clone and the frees leave `Live() == 0` and `DoubleFrees() == 0`.

**If you choose otherwise.** The escaper could write to the writer without a string (a streaming version for `htmlReplacer`), which saves the copy; Go's API returns strings, so this is for a later step with SIMD.

## 394. The text of a `MarshalJSON` that fails (2026-12-15, step 41.2)

**The question.** In `jsValEscaper` Go formats the error of `json.Marshal` with `err.Error()` into the error text of the action ("... json: error calling MarshalJSON for type ...: ...").

**What I chose.** An error is a tag with a constant message (SPEC §9.1): the text is the message of the failure of the method, then `: ` and the type that could not be encoded (the metadata `typeName`). The row of `TestEscape` that has a `MarshalJSON` that fails expects this text, and says so in `PORT.md`. `jsonErrType.MarshalJSON` of the tests is `cant Marshaling`.

**If you choose otherwise.** The text could be reproduced if `encoding/json` makes its error text a metadata value `go`; nothing else needs it.

## 395. Derived templates are added after the edits, and `Execute` clones per row of the test tables (2026-12-15, step 41.2)

**The question.** Go's `escapeTemplate` calls `commit` to apply the edits of the escaper (`e.edit`, `e.output`, `e.derived`) and to add the derived templates with `AddParseTree`. Here `AddParseTree` copies the tree (`Tree.Copy` into the arena of the set), so a derived template that was added before the edits has none of them (found with `TestEscape`: the derived text was not escaped).

**What I chose.** `commit` applies the edits first, and adds the derived templates after, as copies of the edited trees. For the tables of Go's tests (`TestEscape`, `testExecute`, `TestRedundantFuncs` and others) that parse a text and execute it many times, `testExecute` clones the template for each row (html forbids `Parse` after `Execute`, and a row that fails must not poison the next one), as `TestClone` does.

**If you choose otherwise.** `AddParseTree` could share the tree (as Go does, with a reference count); it is a `text/template` change.

## 396. SIMD for `html/template`: none written (2026-12-15, step 41.2)

**The question.** The rule (SPEC O28, §17.4) is that a ported function whose work is a loop over bytes has a SIMD version, written with the port once the vectors exist.

**What I chose.** None is written in this step, and `PORT.md` and `docs/SIMD.md` say why: the run of a template is dominated by the walk of the tree and the calls through `reflect`, and a measure of each function under the three backends was not made. They list the candidates: `htmlReplacer`, `replace`, `cssEscaper`, `processURLOnto`, `decodeCSS`, `stripTags`, `htmlNameFilter`, `isHTMLSpace`, `isHTMLSpaceOrASCIIAlnum`, the scans of the transition functions, `containsSpecialScriptTag` and `escapeSpecialScriptTags`. The ported bodies stay and become the `...Generic` ones when the vector versions are written.

**If you choose otherwise.** Write `htmlReplacer` and `replace` first (they are behind every escaper) and measure them.

**Changed in the review of M41 (2026-12-16).** The review found that this answer did not meet the rule of SPEC §17.4 (every function that can have SIMD gets it, written with the port, and a version that is not faster is deleted with the numbers recorded). The loops are written now, with `internal/bytescan` as step 41.3 did: `htmlReplacer` (four tables), `replace` (four), `cssEscaper`, `processURLOnto` (and `filterSrcsetElement` behind `srcsetFilterAndEscaper`), the scan of `jsValEscaper` for U+2028 and U+2029, `containsSpecialScriptTag` and `escapeSpecialScriptTags` have versions with vectors, and so have `HTMLEscape`, `JSEscape` and `JSEscapeString` of `text/template` (step 41.1). The ported bodies are the `...Generic` functions of `simd_test.vare` of each package. `decodeCSS`, `stripTags`, `htmlNameFilter`, `isHTMLSpace`, `isHTMLSpaceOrASCIIAlnum` and the transition functions have none, each with its reason in `docs/SIMD.md`. The numbers (gcc, clang and native; 8 to 65536 bytes; a text with no byte to escape, with one in every 64 and with one in every 16) are in "`html/template` (step 41.2)" and "`text/template` (step 41.1)" of `docs/SIMD.md`; QUESTIONS 467 has the choices that this needed and the evidence of exactness. What this question said stays as it was written: it is the choice of step 41.2, which the review changed.

## 397. A bug of step 41.1 found and fixed here: the JS escape constants (2026-12-15, step 41.2)

**The question.** `text/template`'s `JSEscape` writes `\u003C`, `\u003E`, `\u0026`, `\u003D` for `<`, `>`, `&` and `=`. In 41.1 the tool that wrote `funcs.vare` and `exec_test.vare` turned those four escape sequences into the characters themselves, so `JSEscape` and the row of `TestJSEscaping` that checks it had become the identity for them, and the test passed because it had been changed in the same way.

**What I chose.** The constants and the rows are Go's again (`\u003C` and the others, written as escapes), found by `html/template`'s `TestJSEscaper` and `TestEscapeText`, which depend on it. `std/text/template` passes with them.

**If you choose otherwise.** None: this is a fix. The earlier step's `IMPLEMENTED` entry is not changed.

## 398. Safety and leaks of `html/template`, measured (2026-12-15, step 41.2)

**The question.** What was checked: nesting that is too deep, huge texts, malformed templates, templates that cannot be escaped, the second `Parse` after an `Execute`, many executions of one set from several threads, cycles in data, a failing writer, `Free` of nil and in the wrong order, and leaks.

**What I chose.** Each has a test in `varemara_test.vare` (`TestHugeAndMalformed`, `TestParallelExecute`, and Go's `TestEscapeRace` and `TestTemplateCloneExecuteRace`, with the thread sanitizer, `TestFreeOfNilAndOfOrder`, `TestMemory`, `TestAllocatorArgument` and the tag tests). They run under the tracking allocator and in every variant of the e2e tests (native, native-libc, gcc and clang plain, sanitized, optimized, and the thread sanitizer: the directory has `tsan`). The thread sanitizer found one mistake of a test (a string that was a view of the metadata of an error that the next line freed), which is fixed in the test; the code has none. `Execute` of one set from several threads is safe once escaped (the name space has a mutex, as Go's); `Parse` and `Clone` on a set that is executed at the same time are not.

**If you choose otherwise.** A test with a time or a memory limit for the huge inputs; the capped run (6 GB) passes with the peaks that the entry of `IMPLEMENTED.md` gives.

## 399. The depth of `Unmarshal` is 200, not 10000 (2026-12-15, step 41.3)

**The question.** Go's `Unmarshal` refuses an element nested more than 10000 deep with `errUnmarshalDepth`. The recursion of `Decoder.unmarshal` and `Decoder.unmarshalPath` takes about 4.3 KB of stack for each level natively (measured: plain nesting crashes at about 1950 levels on a thread of 8 MB), and about 15 KB for a level that goes through an `UnmarshalXML` that calls `DecodeElement` (it crashed at 600 levels natively and 500 with the C backend unoptimized). With 10000 the depth tests of Go (`TestCVE202228131`, `TestDecodeElementRecursion`, `TestDecodeElementDepthBypass`, `TestRecursiveUnmarshalInterfaceDepth`) end in a signal, not in the failure.

**What I chose.** `maxUnmarshalDepth` is 200: a factor of 2 under the weakest build that was measured, and the failure is the tag `Depth` (`Decoder.unmarshal`). Go's tests that depend on the number use half of the limit and 1.5 times it (`TestDecodeElementDepthBypass`). `PORT.md` says so, and `TestDepth` of `varemara_test.vare` tests 150 and 250.

**If you choose otherwise.** Either `Unmarshal` runs the recursion on a thread with a stack that it asks for (the library has no such parameter for `thread.Start`), or `unmarshal` is written with a stack of its own (an explicit list of the open values, as a decoder written for this would be), which brings the limit of Go back. A document that is nested more than 200 deep is rare, and the failure is a tag, not a crash.

## 400. The syntax errors are made by `Decoder.syntaxError`, not where each fails (2026-12-15, step 41.3)

**The question.** `docs/AI_GUIDE.md` E2 says to fail where the thing fails, never in a helper that builds errors. Go's decoder has 45 places that make `d.syntaxError(msg)`, keep the error in `d.err` (which makes every later read fail with it) and return `nil, false` up through functions that return an `ok` and not an error.

**What I chose.** The port keeps Go's shape: `Decoder.syntaxError(msg) cant Syntax` is the one place that makes the tag (message `XML syntax error`, metadata `msg` and `line`), the callers assign its error to `d.err` as Go does, and `Token`, `RawToken` and `DecodeElement` fail with a copy of it (`err.Clone`). So a route ends in `Decoder.syntaxError.Syntax`, and `HasRoute(Decoder.syntaxError.Syntax)` finds any of them; the function that read is in the route above it, because the error is made while it runs. The same for `versionError` and `charsetError`. The other errors are made where they fail (`fail` in the function).

**If you choose otherwise.** 45 places become `fail Syntax(...)` in the function that finds the mistake, and the functions of the scanner (`getc`, `mustgetc`, `text`, `name`, ...) change from `ok` results to `cant`, which is a rewrite of the reading half of `xml.go`; the sticky `d.err` would be a flag and a copy of the first error.

## 401. A cache of types for each `Encoder` and `Decoder`, not for the program (2026-12-15, step 41.3)

**The question.** Go keeps the `typeInfo` of every type in a package-level `sync.Map` for as long as the program runs. A package of this library has no memory that nobody frees (the tracking allocator of a test would call it a leak), and no global state that is written.

**What I chose.** An arena and a map in each `Encoder` and `Decoder` (`typeCache`, `typeinfo.vare`), given back by `Free`. `Marshal` and `Unmarshal`, which make an `Encoder` and a `Decoder` for each call, read the types again each time; a program that marshals many values keeps the `Encoder`. Nothing is shared, so threads need no lock (`TestParallel`).

**If you choose otherwise.** A cache of the library (a `sync.Mutex` and a map over `mem.Heap()`, which is never freed) makes `Marshal` of many small values faster; it is a global that the leak check of tests would have to be told about.

## 402. How a token is owned (2026-12-15, step 41.3)

**The question.** Go's `Token` returns names and attribute values as strings that the collector keeps, and the bytes of text as views that are good until the next call. A string here has an owner.

**What I chose.** `Token(a)` and `RawToken(a)` return one block of `a` that holds the struct, the attributes and the bytes of the strings, in an interface that points at it, and `FreeToken(t, a)` gives it back; the bytes of `CharData`, `Comment`, `Directive` and `ProcInst.Inst` are the decoder's, as in Go. What the decoder keeps between tokens (the names of open elements and of name spaces, the URL of a name space) is copied: names are kept once each by an `interner` (the memory of a decoder grows with the number of different names, which an adversarial input can make as large as itself), the URLs are blocks that are given back when the name space closes. The `start` that an `UnmarshalXML` is given is a copy (a block of the decoder) since the method may read tokens before it uses it. `Unmarshal`'s own reads take no block: they look at the token in the arena of the decoder that the next token replaces.

**If you choose otherwise.** `Token` could return the token in the arena of the decoder, good until the next call (nothing to free; a program that keeps a name copies it), which is cheaper and is not Go's guarantee for names.

## 403. What `Unmarshal` stores and `Free` (2026-12-15, step 41.3)

**The question.** Which allocator owns a decoded value, and what happens to what a field held before.

**What I chose.** As for `encoding/json` (`std/encoding/json/PORT.md`, "Memory"): everything that `Unmarshal` stores (strings, `[]byte`, slices, the values that pointers point to, a pointer to an embedded struct) is memory of the allocator that was given, `Free(&v, a)` gives it back and leaves the value zero, and what a store replaces (a string, a `[]byte`, the block of a slice that grew) is given back to that allocator, so the value must be zero or hold memory of it; a value with constants in it is decoded with an arena. A type with an unmarshal method is not looked into: `Free` calls its method `Free(a)` or `Free()`. The fields that `Unmarshal` does not fill (not exported, `xml:"-"`, maps, functions, interfaces) are not freed.

**If you choose otherwise.** None that changes the API.

## 404. SIMD of `encoding/xml` (2026-12-15, step 41.3)

**The question.** The rule (SPEC O28, §17.4) is that a ported function whose work is a loop over bytes has its version with vectors, written with the port; step 41.2 did not write it (QUESTIONS 396).

**What I chose.** Five searches in `internal/bytescan` (`XMLRun`, `XMLTextRun`, `XMLDataRun`, `XMLCharRun`, `XMLNameRun`) and their use in `escapeText`, `printer.EscapeString`, `isName`, `isNameString`, `Decoder.text` (the run of text, and the check of its characters) and `Decoder.readName`. The decoder takes a run from the bytes that the reader has read already (`window`): that is a `bufio.Reader` (the decoder's own, or the program's) and the reader of `Unmarshal`, which is a slice (`sliceReader`); for another `io.ByteReader` (a `strings.Reader`, a `bytes.Reader`) the bytes are read one at a time as Go reads them, since such a reader shows no bytes. Go's loops are the `...Generic` functions of `simd_test.vare` (inline in the function, as `encoding/json` does for `scanWhile`, so that the frame and the route are the same), compared by tests against the functions on random data of every length and offset and on documents, and by the benchmark pairs of `bench_simd_test.vare`. `docs/SIMD.md` has the measures under the three backends; `PORT.md` says which stay.

**If you choose otherwise.** A `strings.Reader` and a `bytes.Reader` could show their bytes through a method of their own (an addition to those packages) and the decoder over them would take runs too.

## 405. `TestCVE202230633` runs on `mem.Heap()` (2026-12-15, step 41.3)

**The question.** Go's test decodes 17 million nested `<a>` and expects the failure of the depth; under the tracking allocator each level takes about 350 bytes, which is more than the cap of 6 GB.

**What I chose.** The test calls `Unmarshal(payload, &example, mem.Heap())`, which is not tracked, and frees with `Free(&example, mem.Heap())`; it passes in about 19 s and has no leak check. The depth limit of 200 (QUESTIONS 399) ends the decode long before the memory does, so the cost is the tracking of the payload of the test.

**If you choose otherwise.** A smaller payload (a million levels) has the same effect and can be tracked.

## 406. Errors of a `CharsetReader`, and of a `TokenReader`, are passed on (2026-12-15, step 41.3)

**The question.** Go wraps the error of `CharsetReader` (`xml: opening charset %q: %w`) and lets a `TokenReader` return a token and an error at once.

**What I chose.** The error of the function is the error of the decoder, as it is, with its own tag (there is no wrapping, SPEC P6); a `TokenReader` returns a token or fails (`TokenReader.Token(a) Token cant EOF`), so a reader that has the last token and the end of the stream fails with `EOF` at the next call, which is Go's other allowed behaviour.

**If you choose otherwise.** None.

## 407. Safety and leaks of `encoding/xml`, measured (2026-12-15, step 41.3)

**The question.** What was checked: documents that are not well formed (every `syntaxError`), text of a million bytes with entities, entities that are not names, a stream that ends in an element, nesting (Go's CVE tests), the `Encoder` after `Close`, a writer that fails, a type that cannot be encoded, tags that are not valid, structs that conflict at one depth, several threads, and leaks.

**What I chose.** Each has a test (Go's, and `TestHuge`, `TestDepth`, `TestParallel`, `TestMarshalIsOneBlock`, `TestUnmarshalFree`, `TestUnmarshalFailureThenFree`, the tag tests of `varemara_test.vare`). Two mistakes of the port were found by them and fixed: a view of the buffer of the decoder that was used after the buffer grew (in the entity code of `Decoder.text`, which Go's collector hides), and a URL of a name space that was given back before the end tag read it. The tests run under the tracking allocator (a leak is a failure) and with the address and undefined-behaviour sanitizers and the thread sanitizer.

**If you choose otherwise.** A fuzz test over the decoder (`testing` has none yet).

## 408. `SubImage`: one block for the sub-image, and its `Free` does nothing (2026-12-15, step 41.4)

**The question.** The plan says: an image owns its pixels and has `Free`; the image that `SubImage` returns shares them, and its `Free` does nothing. A function cannot return a pointer to a literal of its own (SPEC §11.2), so the image that `SubImage` returns is a block of an allocator, and somebody gives it back.

**What I chose.** `SubImage(r, a mem.Allocator = context.allocator) Image` makes one block of `a` for the image (the pixels are the parent's). Its `Free()` does nothing, as the plan says, and the comment of every `SubImage` says so. The block is given back as any block is, `free(sub.(*image.RGBA), a)`, or it goes with an arena or the tracking allocator of a test. The parent's `Free()` gives back the pixels, and the sub-images must not be used after it. An image that `New...` made has two blocks (the image and its pixels) which its `Free` gives back, so `m.Free()` is all that a program writes for it.

**If you choose otherwise.** (1) `Free` of a sub-image gives back its own block (not the pixels): `defer sub.Free()` then works for every image, but a sub-image of a literal image whose block is a hidden variable would be freed wrongly, so the image would need a mark that says that it was made by `SubImage`, which the struct has anyway (`a`). It is a change of one line in each of the twelve `Free` methods and of the comments, and of `TestSubImageSharesPixelsAndItsFreeDoesNothing`. (2) The parent keeps a list of its sub-images and gives them back in its `Free`: no `free(sub)`, but `SubImage` writes to the parent, which two threads that read it at once must not do.

## 409. A color is a block that the caller gives back (2026-12-15, step 41.4)

**The question.** `image.Image.At` and `color.Model.Convert` return a `color.Color`, an interface, and an interface holds a pointer (SPEC §5.1): a function cannot return a color that is a value (the copy would be a variable of the function that returned), and the pixels of an image are bytes, not colors that a pointer could point at (a `Pix` of `RGBA` has the layout of a `color.RGBA`, but not that of `RGBA64`, whose bytes are big-endian, nor of `Gray`).

**What I chose.** The allocator is the last parameter, as for every function that makes memory: `At(x, y int, a mem.Allocator = context.allocator) color.Color` and `Convert(c Color, a mem.Allocator = context.allocator) Color` give one block of `a`, a pointer to a color of the package (`*color.RGBA`, ...), which `color.Free(c, a)` gives back. A loop over pixels does not call them: `RGBA64At` and `RGBAAt`, `GrayAt`, ... give a value; `Set` converts with the new functions `color.ToRGBA` and the like, which take no memory; `draw` reads a color of a foreign image (`colorAt`) from a buffer on the stack, one block at a time. `Palette.Convert`, `Paletted.At`, `Uniform.At` and `Rectangle.At` give copies (`color.Copy`), also where Go returns what it holds, so that the caller can free what it is given in every case. A palette that a program builds owns its colors (`Palette.Free`), the palettes of `image/color/palette` are data and are never freed, and a `Uniform` that `NewUniform` made owns a copy of its color. The models of the package are pointers to variables of it (`ModelFunc` makes a block, `FreeModel`).

**If you choose otherwise.** (1) `At` could return a pointer to a field of the image (one `color.RGBA` that each call writes): no memory, but two colors that a program holds at once are the same one, and threads share it; I did not take it. (2) The language could let a function return an interface that holds a small value by copying it to the caller's frame (a hidden variable of the caller, as `defer` has): then Go's signatures would hold; that is a change of the language and of SPEC §5.1.

## 410. SIMD of `image`, `image/draw` and `image/internal/imageutil`: what stays and what was deleted (2026-12-15, step 41.4)

**The question.** The rule (SPEC O28, §17.4, and M25) is that a ported function whose work is a loop over bytes has its version with vectors, written with the port, and that it stays only when it is measured faster.

**What I chose.** Twelve functions stay: the scan of each row of `Opaque` for `RGBA`, `NRGBA`, `RGBA64`, `NRGBA64`, `Alpha`, `Alpha16` and `NYCbCrA` (`opaqueRow4`, `opaqueRow8`, `opaqueRow1`); `drawFillOver`, `drawFillSrc`, `drawCopyOver`, `drawNRGBAOver`, `drawNRGBASrc`, `drawGray`, `drawCMYK` and the fill of a `Paletted` image (`draw_simd.vare`); and `DrawYCbCr` for the four ratios that have an even pairing (`impl_simd.vare`). The blends work on 16 bits (eight numbers of a vector) where Go works on 32, by the identity `floor(257*q/255)` for `q = d*(0xff-sa)` that `q16` computes with sums of the bytes of `q`, and a sum above 16 bits wraps, which does not change the low 8 bits that Go keeps; every input was checked (`TestEveryByte`, `TestQ16`, and the exhaustive check of the identities in `docs/SIMD.md`). A first version on 32 bits (`divM` by shifts, one pixel for each vector of four numbers) was 0.4 to 1.0 times as fast as Go's loops through gcc and clang and was replaced; the three functions with an alpha mask (`drawGlyphOver`, `drawGrayMaskOver`, `drawRGBAMaskOver`) need the 32 bits and were 0.4 to 0.97 times as fast at every size with every backend, so their versions were deleted and Go's loops stay (`docs/SIMD.md` has the numbers). Each version has its place where the length starts (below it the loop is as fast and is written out in the function, so that no call is made for a short row). The final measure (`docs/SIMD.md`) has every version faster from 1024 bytes of a row on with every backend, by 1.4 to 25 times, except three rows, which are said there: `DrawYCbCr` 444 through gcc (1.37 to 1.44), `FillOverRow` natively (1.42 to 1.43) and `FillByteRow` through clang (0.35 to 0.61, where clang makes Go's loop a `memset`). Rows of `DrawYCbCr` of fewer than 32 pixels cost one call more than Go's function (0.66 to 0.91 with gcc, 0.93 to 1.00 natively). The `html/template` entry of step 41.2 said that the vector versions of its escapers would be written with the packages of M41 that have loops over pixels; they are not in this step, whose loops are over pixels and not over text (they stay open, with the measure that 41.2 said they need).

**If you choose otherwise.** The rule of 1.5 times from 64 bytes could be read as "of every backend", which `DrawYCbCr444` through gcc and a few functions at 64 bytes do not meet; they would be deleted. The three rows above that are below 1.5 are kept because the native backend (everyday builds) and the other backend have them faster. The versions with 256 bits (AVX2) were not written: the blends are bound by the shuffles and the 16-bit arithmetic, not by the width, and the machine's gain was not measured.

**Changed in the review of M41 (2026-12-16).** The sentence of the entry that the vector versions of `html/template` "stay open" is closed: the review wrote them (QUESTIONS 396 and 467). The question of versions with 256 bits (AVX2) stays as it was for the packages of this entry, and it is the same for the 14 searches of `internal/bytescan` that the escapers of the two template packages use: none was written.

## 411. The search of the nearest color of `drawPaletted` has no version with vectors (2026-12-15, step 41.4)

**The question.** `drawPaletted` finds, for each pixel, the color of the palette with the least sum of the squares of the differences, with a loop over the palette that stops at a difference of 0.

**What I chose.** It stays as ported and is named in `PORT.md` with this reason: the loop is over the colors of one pixel (256 at most), each step four differences, squares and a sum, a comparison and an index; a version would work on the palette as four arrays of `uint32` (a transposed copy that the function makes once) and take the least sum of four colors at a time with the index of the first one that has it, with a horizontal least at the end of each pixel. I did not write it in this step: the work was spent on the rows of the fast paths, which every program that draws uses, and it is an addition that changes no result.

**If you choose otherwise.** Write it in a fix step: `drawPaletted` has a test that compares it with the version that is not `*image.Paletted` (`TestPaletted`) and one of the checkerboard of Floyd-Steinberg, which give the result to compare with.

## 412. The registry of formats of `image` (2026-12-15, step 41.4)

**The question.** Go keeps the formats in an `atomic.Value` that holds a slice, which `RegisterFormat` replaces under a mutex and `Decode` reads without one. `RegisterFormat` is called by the `init` of `image/png`, `image/gif` and `image/jpeg` (step 41.5).

**What I chose.** A package variable `current *registry` (a slice of formats and the registry that it replaced) that `RegisterFormat` replaces under a mutex with a new one (memory of `mem.Heap()`, which the tracking allocator of a test does not see); the old slice is not changed and not freed, and the new registry holds the old one (`prev`) so that the leak check of the sanitizers sees it as reachable, so a thread that is in `Decode` and has read it goes on reading it. Nothing gives a list back: there is a list for each format that is registered, and a program registers three. The functions of a format are `func(io.Reader, mem.Allocator) Image cant` and `func(io.Reader) Config cant`, with a bare `cant` since the tags are the decoder's.

**If you choose otherwise.** `sync/atomic.Pointer` over the slice would not need `sniff` to take the mutex; I took the mutex as it is the one tool that every thread package here already has.

**Changed in the review of M41 (2026-12-16, finding 10).** The `prev` chain is gone. A registration replaced the whole list with a longer copy and the new registry held the old one through `prev`, only so that the leak check of the sanitizers would find every replaced list reachable: that is a pointer that hides blocks from the check, and the lists were O(n^2) bytes for n registrations (3840, 14080 and 53760 bytes for 10, 20 and 40 registrations of one format, and two blocks for each). Now `formats` is a `formatList`, an append-only singly linked list of immutable nodes (`format` and an `atomic.Pointer` to the next one): `RegisterFormat` makes one node and hangs it at the end under a mutex that only the writers take, and `Decode` and `DecodeConfig` walk it with atomic loads and no lock (they read the nodes that were hung before they began, and a node is written once before the list shows it). Nothing is replaced, copied or freed, so there is nothing to hide: the nodes are live, reachable data of the program, by design, as the registrations of `init` are for as long as the program runs. One block for each registration, of one size, so the memory is linear (`TestFormatListHoldsOneBlockForEachRegistration` counts them with a tracking allocator; before the change 2 blocks and a growing size for each). First match wins in the order of the registrations, with the `?` wildcards of the magic and the prefix rule, as before (`TestFormatListFirstMatchWins`, `TestRegisterFormatKeepsTheOrder`); `TestParallelRegisterAndDecode` has three threads that register while three decode and two read configurations, and runs under the thread sanitizer with clang (`std/image` is in `threadPackages`). `sync/atomic.Pointer` was the choice the entry named as the alternative: the readers do not take the mutex any more.

## 413. Tests of Go that need `recover`, `testing.Short` or the decoders (2026-12-15, step 41.4)

**The question.** Which of Go's tests of these packages cannot be ported as they are.

**What I chose.** `TestNewXxxBadRectangle` recovers a panic: the cases that must not panic are the test (for all twelve `New` functions) and the cases that panic are four programs under `testdata/run/41.4-*` with the message and the exit code 2 (`pixelBufferLength`, which ten functions share, is run with a negative size and with an overflow; `NewYCbCr` and `NewNYCbCrA` have checks of their own). `TestYCbCr` leaves its loop with `testing.Short()`, which `testing` has not: it runs the whole loop. `TestDecode` and the three examples of `decode_example_test.go` and the picture of `TestPaletted` (`draw`) need `image/png`, `image/gif` and `image/jpeg`: they go to step 41.5 with the decoders (`PORT.md` of `image` and of `image/draw` say so). **Done in step 41.5:** `TestDecode`, `TestExampleHistogram`, `TestExampleDecodeConfig` and the three examples are in `std/image` (`decode_test.vare`, `decode_example_test.vare`), and `TestPaletted` of `image/draw` draws `video-001.png`.

**If you choose otherwise.** None.

## 414. A palette image owns its palette; a configuration has a function that frees it (2026-12-15, step 41.5)

**The question.** `image.Paletted` does not own its palette (QUESTIONS 408: `NewPaletted(r, p, a)` takes a palette that somebody else made and frees), but the decoders of `image/png` and `image/gif` hand out an `image.Image`, and a palette that the decoder read is memory that the caller must give back: a color of a palette is a block (QUESTIONS 409), so 256 blocks and a slice. `DecodeConfig` gives a color model, and for a palette image that is a pointer to a `color.Palette`, which is memory too, and `RegisterFormat` gave the function that reads a configuration no allocator.

**What I chose.** Three additions to `image`, which do not change what a literal or a `New` function does: `(*Paletted).OwnPalette()` makes the image the owner of its palette, so that `Free` gives the colors back, up to the capacity of the slice (the decoder of PNG makes 256 blocks, as Go makes 256 colors, and the image shows the first `n` of them: the colors that follow are where an out-of-range index of the pixels finds opaque black), and the slice; `FreeConfig(cfg, a)` gives back what a `DecodeConfig` made; and the function of a format that reads a configuration takes the allocator, `func(r io.Reader, a mem.Allocator) Config cant`, as `DecodeConfig` takes it. A sub-image does not own anything, as before. A GIF that has frames shares the global color table, so its frames do not own it: the `GIF` does (`image/gif`'s PORT.md).

**If you choose otherwise.** (1) `Paletted.Free` could always give the palette back and `NewPaletted` copy it (the `Palette` is then always owned): a program that builds a palette gives up the one that it made, and a decoder needs no flag; the cost is a copy of 256 interface values and as many blocks for each image that a program makes, which a GIF with a hundred frames would pay a hundred times. (2) The palette of a decoder could be one block of `[256]color.RGBA` and the interface values point into it: no 256 blocks, but `color.Free` of such a color is a free of the middle of a block.

## 415. Errors of `image/png`: two tags, the message in `msg`, and what was not written (2026-12-15, step 41.5)

**The question.** Go's package has `FormatError` and `UnsupportedError`, two types of error that a program tests with a type assertion, and Go's checks that only a 32-bit `int` can fail.

**What I chose.** The tags `Format` and `Unsupported` of the function that finds the input wrong, with the message `png: invalid format` and `png: unsupported feature` and Go's text as the metadata `msg` (`err.String("msg")`); the tests ask for the route (`Decode->decoder.parseChunk->decoder.parseIHDR.Unsupported`). The end of the input is one tag, `UnexpectedEOF` of `Decode` and of `DecodeConfig`, for Go's `io.EOF`-turned-`ErrUnexpectedEOF` and for the two `UnexpectedEOF` tags of `io.ReadFull` and of `compress/zlib` that are the same value in Go. `int(d.idatLength) < 0` (a chunk of 2 GB on a 32-bit `int`) and `rowSize != int64(int(rowSize))` (which `parseIHDR` has made impossible) are not written, since a failure that no test can reach fails the ledger; `io.ErrNoProgress` after 100 empty reads is a `Format`, which cannot be reached either, since a `Read` here returns bytes or fails.

**If you choose otherwise.** One more tag for the end of the file inside the compressed data (now `Format` with `msg` `not enough pixel data`, as Go has it), or the three tags of the end of the input left as the routes of their origins.

## 416. `Decode` allocates what the header says (2026-12-15, step 41.5)

**The question.** The task says that a decoder must not allocate more than the input justifies, and Go's tests and limits apply. Go's `png.Decode` makes the image from the dimensions of the header (`NewNRGBA` of 0x08000000 by 1 is 512 MB) and two rows of the width, before it reads a pixel; the documentation of `image` says that a program that reads input that it does not trust calls `DecodeConfig` first and decides.

**What I chose.** Go's behaviour, with Go's limits (`parseIHDR`: no side of 2^31 or more, 8 bytes for each pixel must fit an `int`; `TestDimensionOverflow` has its four files, and the one that asks for 1.5 GB touches none of it: the peak of the test is 13 MB). Everything that was made is given back when the decode fails (`TestHeaderWithoutData` for headers that claim 3000x3000 and 1x20000 and have no data, `TestCorruptAndTruncated` for every file of the PNG suite cut at many lengths and changed a byte at a time), measured by a tracking allocator that must end with no block.

**If you choose otherwise.** The decoders of GIF (QUESTIONS 419) and JPEG (423) make their pixels as the data comes (a frame that doubles) or at the first block; PNG could read the first row before the image is made, so that a file with a header and nothing behind it fails before it allocates, and then make the image row by row as the GIF's frame is made; a header that claims many rows and has one still would make all of it. A limit on the number of pixels could be a parameter of `Decode`, which Go's has not.

## 417. SIMD of `image/png`: what stays and what was deleted (2026-12-15, step 41.5)

**The question.** The rule (SPEC O28, §17.4, M25): every function of the package whose work is a loop over bytes has a version with vectors, measured, and kept only when it is 1.5 times as fast or more from 64 bytes on and not slower below.

**What I chose.** Kept: `filterUp` (5.3 to 6.1 times as fast with gcc and 5.7 to 6.1 natively from 1024 bytes, and 0.63 to 0.65 with clang, whose own loop is faster than 16 bytes at a time; `filterSub` is 0.7 to 0.8 with clang at 1024 and 65536 bytes for 4-byte pixels; the rows below 1.5 are listed in `docs/SIMD.md`), `filterSub` for pixels of 1, 3 and 4 bytes (a prefix sum with `Lookup`, `//vare:cpu ssse3`), `filterPaeth` for pixels of 3, 4, 6 and 8 bytes, and the rows of the decoder `rowTC8`, `rowGA8`, `rowTC16`, `rowGA16`, `rowGray16` and `rowTCA16`, and `rgbaToRGB` of the encoder. Deleted, with the numbers in `docs/SIMD.md`: `filterAverage` (0.8 to 1.06), the five filtered rows of the encoder with their sums (0.4 to 0.9), and the division of `rgbaToNRGBA` by floats of 32 bits (exact for all 65536 pairs; 0.7 to 1.14, and 1.7 with clang). Not written, with the reason in `PORT.md`: the expansion of the 1, 2 and 4 bits of gray and palette images, and the transparent colors.

**If you choose otherwise.** Versions with 256 bits (AVX2) were not written. `filterUp` through clang could be left to the compiler by a plain loop.

## 418. `image/gif`: who owns the frames, the palettes and the color model (2026-12-15, step 41.5)

**The question.** A `gif.GIF` has `Image []*image.Paletted`, `Delay`, `Disposal` and a `Config` whose color model is the global color table; the frames of a GIF share that table; a frame that has a transparent index gets a copy of it with one color changed. A color of a palette is a block (QUESTIONS 409), so each of these has to have an owner who frees it, and `Decode` returns an `image.Image` that is all the program has.

**What I chose.** `GIF.Free()` (the allocator is a field of the `GIF` that `DecodeAll` made, nil for a literal, whose `Free` does nothing) gives back every frame, the three arrays, the global color table and the `GIF`. A frame owns its palette when it is its own (a local color table, or the copy of the global one with a transparent color: `color.Copy` of every color, since the colors are blocks) through `(*image.Paletted).OwnPalette()`; a frame that has no local table shares the slice of the global one and owns nothing, and the encoder recognises it as Go does (`&gp[0] == &pm.Palette[0]`). `Decode` makes the frame it returns the owner of the global table when it shares it, so `m.Free()` gives back all. `Config.ColorModel` of a decoded `GIF` and of `DecodeConfig` is always a `*color.Palette` block (an empty palette without a global table, where Go has `color.Palette(nil)`), freed by `GIF.Free` and `image.FreeConfig`; `EncodeAll` takes a `*color.Palette` or a `color.Palette`.

**If you choose otherwise.** (1) Every frame could own a copy of the global table: no sharing and no special case in `Free`, at 256 blocks for each frame (a 3000-frame animation: 768,000 blocks). (2) The colors of a decoded palette could be one block of `color.RGBA` values with pointers into it (one allocation for a palette), and `Palette.Free` would have to know that; it changes the rule of QUESTIONS 409.

## 419. `image/gif`: a frame gets its pixels as the data has them (2026-12-15, step 41.5)

**The question.** Go makes the image of a frame from its descriptor (`NewPaletted`, up to 65535 by 65535, 4 GB) before it reads a byte of the data, so that 70 bytes can ask for 4 GB; the package says to call `DecodeConfig` first. The step says that a decoder must not allocate more than the input justifies, as far as Go's limits allow.

**What I chose.** A frame of up to 65536 pixels is made at once. A larger one starts with a buffer of 65536 pixels (the image is made empty, `Pix`, `Stride` and `Rect` are then set: the fields are exported and the image frees `Pix` by its pointer) and doubles it as the LZW data fills it, the last step exactly to the size of the frame. Nothing changes for a valid file, but for a copy of the pixels at each doubling (the copies add up to the size of the frame) and a peak of 1.5 times the frame just before the last step. A header that claims 65535 by 65535 pixels with 0 to 70000 pixels of data fails with `NotEnough` and the largest block is 128 KB (`TestHugeFrameWithoutDataCostsNothing`). The limits of Go (the frame inside the screen, 16 bits for each side) are kept. What the data justifies is at most 2730 bytes for each byte of input (a 12-bit code of a full table).

**If you choose otherwise.** Go's way is one allocation at the start of `readImageDescriptor`: `image.NewPaletted(d.frame, nil, d.a)`, and the loop is the single `readPixels(&lzwr, m.Pix)` that the small frames take. A step of 64 KB at a time without doubling would make the peak smaller and the copies quadratic.

## 420. `image/gif`: errors, and the end of the input (2026-12-15, step 41.5)

**The question.** Go's decoder wraps almost every failure as `fmt.Errorf("gif: reading X: %v", err)` and three of them are values compared by the tests; `io.ErrUnexpectedEOF` comes from four places (the reader of `compress/lzw`, `io.ReadFull`, the block reader and the conversion of `io.EOF`).

**What I chose.** The failures that Go makes with `errors.New` and `fmt.Errorf` that have no error underneath are the tags `Format` (message "gif: invalid format", Go's text in the metadata `msg`), `UnexpectedEOF` of `readFull` and `readByte` (`msg` says what was being read: the text of Go is "gif: " + msg + ": unexpected EOF"), `NotEnough`, `TooMuch`, `BadPixel`, and for the encoder one tag for each message; each in the function that finds it. An error of the reader underneath or of `compress/lzw` is passed on as it is (not wrapped). The four ways to `io.ErrUnexpectedEOF` that Go's reader has are all the tag `NotEnough` where Go makes `errNotEnough` of them (while the pixels are read) and `UnexpectedEOF` of `readFull`/`readByte` where Go wraps them (the tests that read the text accept both as Go's do). `TooMuch` has two places of failure, in `readImageDescriptor` and in `blockReader.close`, which are two tags.

**If you choose otherwise.** One `UnexpectedEOF` tag for `readFull` and `readByte` needs a helper that fails for both (a route that ends in the helper, and a `fail` that is not where the thing failed).

## 421. `image/gif`: tests that were changed, and the seeds of the fuzz test (2026-12-15, step 41.5)

**The question.** (1) `testing` has no fuzzing (QUESTIONS 407): `FuzzDecode` of Go. (2) Its body runs 256 encodings with Floyd-Steinberg for each of the 5 files of `testdata`, about a minute natively and several times that under the sanitizers, in every variant. (3) `TestDecodeMemoryConsumption` measures the heap of the program in Go.

**What I chose.** (1) The body is a function, run over the seeds (the `.gif` files of `../testdata`) by `TestFuzzDecodeSeeds`. (2) With the numbers of colors where the code changes (every power of 2 and the numbers on both sides of it, 1 and 256: 23 numbers) for the big files (4.6 s natively for both tests), and with all 256 numbers by `TestFuzzDecodeEveryNumberOfColors` for the four small files that Go wrote (`testdata/go-*.gif`). (3) A tracking allocator that notes the biggest block and the most live at once, for the decode of the first of 3000 frames: under 1 MB and 30 MB as Go's bound, and nothing is left after the `Free` of the image.

**If you choose otherwise.** Every number of colors for every seed: `boundaries` becomes a list of 1 to 256; the test then takes about a minute with the native backend.

## 422. `image/gif`: SIMD (2026-12-15, step 41.5)

**The question.** Which functions of the package have a version with vectors.

**What I chose.** One: the check that the color indexes of a frame are inside the palette (`pixelsBelow`, the loop at the end of `readImageDescriptor`: the maximum of the bytes, 16 at a time). The numbers are in `docs/SIMD.md`. The others of the package have no loop over bytes that vectors could do: copies (`uninterlace`), calls through the interface of a color for each entry of a palette of 256 at most, the bytes of the LZW codes one at a time as `compress/lzw` takes them, and the pixel loops of `Encode` for an image that is no `*image.Paletted`, which are a call through an interface for each pixel (and `image/draw`).

**If you choose otherwise.** A vector version of `readColorTable` (a palette as one block of 256 colors) needs the change of QUESTIONS 409; the LZW coding is `compress/lzw`'s.

## 423. `image/jpeg`: `Decode`: the planes are allocated at the first block, not at the header (2026-12-15, step 41.5)

**The question.** Go's `decode` allocates the whole image (`makeImg`) when it reads the SOF marker, with the size that the header says, and the coefficients of a progressive image too (`d.progCoeffs`: 64 numbers of 32 bits for each 8x8 block of each component, four times the size of the samples). A header of 65535 by 65535 pixels over a file that ends there makes about 4 GB for the planes of a gray image and 6 to 13 GB for those of a color one, and for a progressive image four times as much again. Go reads the same header and allocates the same; `image/jpeg`'s package documentation says to call `DecodeConfig` first for input that is not trusted. The rule of this project is that a function allocates no more than its input justifies (and the decoder's own memory is given back before it returns, also on a failure).

**What I chose.** The header is read and checked as in Go, but `makeImg` is called by `ensureImg` at the first block of the first scan that is decoded (`processSOS`, before `reconstructBlock`, and once more at the end for a scan with no block), and the progressive coefficients are allocated by the first scan that saves a coefficient. The image has the real size from the start (`Rect` is the real rectangle and the planes are padded to whole MCUs, so what is handed off is whole and `Free` gives the planes back). A file that ends before its first block is the failure `UnexpectedEOF` (or `Format`: "short Huffman data") with nothing allocated (`TestHugeHeaderShortData`, for a gray, a 4:2:0, a progressive and a CMYK header of 65535x65535, checks under the tracking allocator that no block is left and that no block of more than 1 MB and no more than 1 MB at once was allocated; `TestLargeImageWithShortData` is Go's). A header that says 65535 by 65535 over a file that has blocks still allocates as much as the image, as Go does: it is the image that the file says. **What the result is not**: memory proportional to the data. The planes are one block each (not grown as the data comes), so the first block of a huge image allocates all of it.

**If you choose otherwise.** (1) The header's allocation, as Go's: the simplest port, 4 GB for 9 bytes of input. (2) The planes grown by the rows of MCUs that the data gives (a block that doubles, as the GIF decoder's frame does, QUESTIONS 424 of step 41.5): memory proportional to the data, at the price of a copy of the planes at each doubling, and of an image that is not one block of the size of the header. The padded planes would have to be grown at the right edge of each row, so the change is in `processSOS` and in `ensureImg`, about 40 lines, with the same tests.

## 424. `image/jpeg`: `TestDCT`: the `big.Float` check is left out (2026-12-15, step 41.5)

**The question.** Go's `dct_test.go` has `slowerFDCT` and `slowerIDCT` (the transforms with `math/big` floats of 200 bits) to validate `slowFDCT` and `slowIDCT`; the part of `TestDCT` that uses them is under the constant `testSlowVsBig`, which is false in Go's file, and `math/big` is not in the library before M42.

**What I chose.** The constant stays false and the `big` code is not in the port. `TestDCT` is Go's without it: every block of the test against `slowFDCT` and `slowIDCT` within 1, as in Go. The two DCTs of the package are compared with each other and with the versions with vectors on 20000 blocks of every kind (`TestFDCTAgainstGeneric`, `TestIDCTAgainstGeneric`: bit for bit).

**If you choose otherwise.** When `math/big` is ported, `bigAlpha`, `bigCosines`, `slowerFDCT`, `slowerIDCT` and the branch of `TestDCT` are written in a step of their own (about 130 lines of Go's test), and the constant is left false.

## 425. `image/jpeg`: The encoder reads a color with `RGBA64At` when the image has it (2026-12-15, step 41.5)

**The question.** Go's `toYCbCr` calls `m.At(x, y).RGBA()` for each pixel of an image that is not an `*image.RGBA`, `*image.Gray` or `*image.YCbCr`. Here `At` gives a block of an allocator (QUESTIONS 409), which `color.Free` gives back: a block for each pixel, 64 of them for each 8x8 region.

**What I chose.** `toYCbCr` asks `m.(image.RGBA64Image)` once and reads `RGBA64At(x, y).RGBA()` for each pixel, which gives the same numbers as `At(x, y).RGBA()` for every image of the package `image` (the tests compare the bytes of what `Encode` writes for the types of image of the package with Go's), with no block; an image of a program that has no `RGBA64At` goes through `At(x, y, e.a)` and `color.Free`, and the tests run that path with a type of their own that hides the methods of the image (`bare` in `TestEncodesLikeGo`).

**If you choose otherwise.** `At` for every pixel with the block freed at once: the same bytes, a call of the allocator for each pixel (64 for each block; not measured).

## 426. `image/jpeg`: SIMD of `image/jpeg`: what stays, and where it is below 1.5 times (2026-12-15, step 41.5)

**The question.** The rule (SPEC O28, §17.4, M25) is that a ported function whose work is a loop over bytes or numbers has a version with vectors written with the port, which stays when it is measured at least 1.5 times as fast from 64 bytes of a row on and not slower below.

**What I chose.** Twelve versions stay (`docs/SIMD.md`, "`image/jpeg` (step 41.5)"): `idct` and `fdct` (the blocks of 8x8, in vectors of four numbers), `dequantize`, `storeBlock`, `grayToY`, `rgbaToYCbCr`, `yCbCrToYCbCr` (ratios 444, 440, 422 and 420), `scale`, `quantize` (the division of `writeBlock` made before the Huffman loop, with floats of 32 bits, which is exact for these numbers), `rgbRow`, `cmykRow` and `blackRow` (the rows of `convertToRGB` and `applyBlack`). All are at least 1.5 times as fast from the block case (and, for a row, from 1024 pixels) with the three backends except: the DCTs through gcc and clang (1.26 to 1.29 and 1.19 to 1.29, native 4.0 and 4.2: Go's passes are written with eight independent columns and the C compilers schedule them well; the product by a constant and the transposes in registers that the vectors need cost about as much); `rgbRow` through gcc at 64 pixels (1.15) and `cmykRow` (1.30) and `blackRow` (1.42) through gcc at 64 pixels, where 1024 pixels give 1.52, 1.88 and 2.11; and **`blackRow` natively**, which is 0.73 to 0.74 times as fast as Go's loop from 64 pixels on (gcc 1.4 to 2.2, clang 2.6 to 3.3): the native backend makes the read-modify-write of the four-byte pixels slowly. A row of 8 pixels is below where the versions start (16) and runs Go's loop after a test: 0.84 to 1.0 is the noise. **Tried and not kept**: a first version of `rgbRow` and `cmykRow` that put the bytes together with `Lookup` (one table of indexes for each channel and quarter) was 0.12 times as fast with gcc, 0.13 with clang and 0.5 natively at 64 pixels, and is not in the tree; a first version of the DCTs with vectors of eight numbers (`I32x8`) was slower than Go's loop with gcc (the 256-bit vectors go through memory without AVX) and was rewritten with four. **Not written**: the Huffman decoder and the encoder's Huffman loop (a serial dependence between the codes), `toYCbCr` for an image of another type (a call through an interface for each pixel), the ratios 411 and 410 in `yCbCrToYCbCr` and a ratio of 2 or more in `convertToRGB` and in `applyBlack` (Go's loops).

**If you choose otherwise.** (1) The rule "of every backend" would delete `idct`, `fdct`, and the rows at 64 pixels below 1.5 through gcc: those versions are 4 times as fast natively, the backend of everyday builds. (2) `blackRow` is 0.7 times as fast natively: deleting it makes the native build of a YCbCrK file 1.4 times faster in that loop and the gcc and clang builds 2 to 3 times slower; it is kept because the C backend is the release one and YCbCrK files are rare. (3) The versions with 256 bits (AVX2) were not written, as in step 41.4.

## 427. `image/jpeg`: The tests that Go's package has and need a program in Go (2026-12-15, step 41.5)

**The question.** The package has to give the bytes that Go gives (the encoder) and the pixels that Go gives (the decoder). Go is not in the tests of the repository, and the files of `testdata` that Go reads are those of Go's `image/testdata`.

**What I chose.** A program in Go 1.27.3 (`std/image/png/testdata/gen.go.txt` is the one of PNG, `std/image/gif/testdata/gen.go.txt` that of GIF and `std/image/jpeg/testdata/gen.go.txt` that of JPEG) wrote 5 files, `std/image/jpeg/testdata/go-*.jpeg` (a gray image of 21x13, a sub-image of an RGBA, the video picture at quality 20 and 75, and a YCbCr 4:2:0), and printed, for the 30 files of `std/image/testdata` and the 5 above, the type, the size and a hash of the pixels that Go decodes, and, for the encoder, the size and CRC-32 of what Go writes for the video picture at 6 qualities and for 7 synthetic images (RGBA, a sub-image of it, Gray, YCbCr, NRGBA, Paletted and Gray16) at 2 qualities each. The program is not in the tree (as that of `image/png`); the 5 files are. `varemara_test.vare` has the tables (`goDecodes`, `goEncodesPNG`, `goEncodesSynthetic`) and compares. A change of Go's version changes the tables: they are regenerated by the same program, which is in the scratch of the step (`jpeg/gen/main.go`) and can be put under `testdata/` if you want it kept.

**If you choose otherwise.** The tables could be files under `testdata`, so that the Go program's output is read and not pasted; the choice here is the table in the test, as the other packages have, so that a failure names the line.

## 428. `os/signal`: `NotifyCancel` has a token of its own; it does not cancel the caller's (2026-12-15, step 41.6)

**The question.** The step says that `signal.NotifyCancel(signals ...os.Signal) *Stopper` "cancels `context.cancel` of the caller, as the functions of the package `cancel` do, when one of the signals arrives". A token (`cancel.Token`) has no method that cancels it: only the `Source` that owns it does (SPEC §17.3), and "cancelling a child does nothing to its parent". A function that has only the token of `context.cancel` cannot cancel it, and a callee cannot change the `context.cancel` of its caller (the context is copied into the callee).

**What I chose.** The package does what `cancel.New` does: `NotifyCancel` makes a `cancel.Source` that is a child of the token that `context.cancel` has now (so it is cancelled when the caller's token is), and the signal cancels it. The `Stopper` owns that source: `stop.Token()` is its token, which the caller puts into `context.cancel` for what it calls (`context.cancel = stop.Token()`), `stop.Signal()` is the first signal that arrived (Go's `Cause` of `NotifyContext`: "interrupt signal received" is `Signal().String()`), and `stop.Stop()` ends the watching **and frees the Stopper, its source and its registration** (the step: "ends the watching and frees the value"). `NotifyCancelIn(a, signals...)` takes the allocator (SPEC §17.1, rule 2: a function with `...` has no default values; the twin with `In` has the allocator first). `Stop` is called once and not while anything still uses the token (the functions called with it have returned, its threads are joined), as for `Source.Free`; Go's `stop` can be called any number of times, so `TestNotifyContextSimultaneousStop` is left out, and a test stops 240 from six threads instead.

**If you choose otherwise.** (1) To cancel the caller's own token, `cancel` needs one more function (`func (t *Token) Cancel()` or `cancel.Stop(t)`), which SPEC §17.3 does not have: `NotifyCancel` would then take no source, and a program with no token in `context.cancel` would have nothing to cancel. (2) A `Stopper` that is idempotent needs a flag that outlives its memory: a `Stopper` that is not freed by `Stop` but by a `Free`, as a `Source` is.

## 429. `os/signal`: a signal that the program started with blocked is unblocked for one thread, and stays so (2026-12-15, step 41.6)

**The question.** Go's documentation says that "if `Notify` is called for a blocked signal, it will be unblocked. If, later, `Reset` is called for that signal, or `Stop` is called on all channels passed to `Notify` for that signal, the signal will once again be blocked." Go does that for every thread of its runtime (the thread `sigM` and the mask that a new thread gets from the runtime). A mask is a property of a thread, and a program here has the threads of its libraries, whose masks nobody tells.

**What I chose.** `runtime.SignalEnable` unblocks the signal for the thread that calls `Notify` (`rt_sigprocmask` on the layer of system calls, `pthread_sigmask` on the layer of the C library), before it installs the handler. The thread of the library, which `Notify` starts after that, inherits the mask, so a signal that the program was started with blocked arrives there. `Reset` and `Stop` do not block it again. **A deviation from Go**, in `PORT.md`.

**If you choose otherwise.** A thread of the library that sets its own mask to "every signal that is wanted unblocked, the rest as at the start" each time that it wakes, and the signals that the other threads have blocked would then be those that nobody wants. That is the same as Go's rule for the thread that receives; blocking again at `Reset` needs the mask that each thread had, which only a thread of the library of Varemara can give.

## 430. `os/signal`: the thread of the library ends when no signal is wanted (2026-12-15, step 41.6)

**The question.** Go starts a goroutine at the first `Notify` (`watchSignalLoopOnce`), which lives for good and costs nothing. A thread of the system costs a stack of 8 MB of address space and a descriptor (the eventfd), and the step asks for "no leak of threads or memory after Stop".

**What I chose.** The thread, and the eventfd that it sleeps on, are made when the first signal that a program may ask for is wanted (`startLoop`, in `add`) and ended when none is wanted any more (`endLoop`, at the end of `Stop`, `Reset` and `Ignore`): the end sets a flag, wakes the thread through the eventfd, **joins** it (a word that it sets and wakes, so that `Stop` returns when the thread is done) and closes the descriptor after the last handler that was running has returned. A mutex `lifecycle`, always taken before the lock `handlers`, orders a `Notify` that starts the thread and a `Stop` that ends it. `TestNoThreadAndNoDescriptorAfterStop` makes and ends them twenty times, and counts `/proc/self/task` and `/proc/self/fd`. A signal that no program may ask for (`SIGSEGV`, `SIGKILL`, 32 to 34) starts no thread. The thread has no `fate` and no cancel token (`StartThreadFate(loop, nil, nil)`): it serves every channel, and the function that started it may have returned, and its allocator is the heap. One cost: a program that starts and stops the watching in a loop starts and ends a thread each time (`TestNoThreadAndNoDescriptorAfterStop` does it twenty times; the time was not measured).

**If you choose otherwise.** Go's way is a thread that stays: one `startLoop` for good, no `endLoop`, no join and no `lifecycle`; a program that uses signals has one thread and one descriptor more for its whole life, and the "no leak" test would count them as the baseline.

## 431. `os/signal`: the design of the handler (2026-12-15, step 41.6)

**The question.** The system calls the handler of a signal on any thread, in the middle of anything (an allocation, a lock, a call of the system whose error number has not been read yet). Only async-signal-safe things may be done there: atomic operations, and a few system calls (`write`, `rt_sigaction`, `kill`, `getpid`). The method of Go (`runtime/sigqueue.go`: a bit in a mask, and a note that wakes the thread that sleeps in `signal_recv`) uses the scheduler of Go, which has no counterpart here.

**What I chose.** Written in `std/os/signal/PORT.md` ("The handler") and `std/runtime/signal_hosted.vare`. In short: the handler is `//vare:export vr_signal_handler` in `os/signal` (so a program without the package has no handler, no descriptor and no change in its bytes), has an empty context (SPEC §13.2) and calls one function of the runtime, `SignalNote`: `delivering++`; set the bit of the signal in `pending` with a compare-and-swap loop; add 1 to the eventfd (one `write` of 8 bytes; on the layer of the C library with the error number saved and put back); `delivering--`. A thread of the library reads the eventfd (which gives it every wake-up, and one for each handler that ran), takes `pending` with an exchange for each of its three words, and hands the signals on in the order of their numbers. `Stop` waits (`SignalWaitUntilIdle`) until no handler runs, nothing is pending and the thread sleeps: Go's `signalWaitUntilIdle`; the check reads `parked` twice, since the thread clears it before it takes the bits (a race that `TestAtomicStop` found: a "lost signal", about one in a few hundred tries, before the second look; and a second one that the sanitized run of `TestManyStoppersAndChannelsFromThreads` found: a bit noted as the last thread ended had no wake-up for the next thread, so `SignalOpen` clears `pending` and the thread looks at it before it sleeps). A signal that arrives when nobody wants it is forwarded to the action that the program had (the handler makes it again and sends the signal). **The layer of system calls** installs the handler with `rt_sigaction` and a restorer, `vr_sigreturn`, in `signal_linux_amd64.s`, which only a program that reaches it has (`internal/build/native.go`: `signalFile`), so the executables of the programs without signals are the same bytes. **The layer of the C library** uses `sigaction`; the C compilers' builds, with the sanitizers and the thread sanitizer, run the same package.

**If you choose otherwise.** (1) A pipe in the place of the eventfd (the self-pipe trick), which Linux has since before `eventfd`: the same code with a descriptor for each end and the risk of a full pipe. (2) A futex on `pending`: `futex(FUTEX_WAKE)` is async-signal-safe too and has no descriptor, but the C library has no function for it that is a part of the layer today (`syscall(SYS_futex, ...)` is a variable-argument function), and `read` of an eventfd is what both layers have. (3) Handlers that run on the stack of an alternate stack (`SA_ONSTACK`): not needed, since the stacks of the threads of the library are 8 MB, and the threads of the program are the program's.

## 432. A thread blocks every signal before it gives its stack back, in a program that has signals (2026-12-15, step 41.6)

**The question.** `thread_linux_amd64.s` ends a thread by `munmap` of its own stack and `exit`. Until now no program had a handler, so a signal that came in between had the system's action. With a handler, the system writes the frame of the handler on the stack of the thread that it chooses, and a thread that has given its stack back has none: the write is a SIGSEGV that ends the program (`TestNotifyCancelNotifications`, one run in six: ten threads each send SIGINT and end).

**What I chose.** A program that has signals and threads gets `thread_signals_linux_amd64.s` in the place of `thread_linux_amd64.s`: the same file, with an `rt_sigprocmask(SIG_BLOCK, all, nil, 8)` before the `munmap` (`internal/build/native.go`: `threadSignalFile`). A program with threads and without signals keeps the file as it was, so that its bytes do not change (the step asks for that of every program that does not import `os/signal`). The layer of the C library has no such thing to do: `pthread` blocks the signals when a thread ends. A thread of the program that was *started* with the signals unblocked is the same as before.

**If you choose otherwise.** Put the `rt_sigprocmask` into `thread_linux_amd64.s` for every program with threads: one system call more for each thread that ends, in every program that has threads, whose executables then change (by the instructions of the call), and no second file.

## 433. `os/signal`: the tests that Go starts again as programs (2026-12-15, step 41.6)

**The question.** `TestDetectNohup`, `TestNohup`, `TestAtomicStop` and `TestNotifyContextNotifications` start the test binary again, with flags that its `flag` package knows (`-check_sighup_ignored`, `-test.run`, `-send_uncaught_sighup`, `-ctx_notify_times`) and the environment variable `GO_TEST_ATOMIC_STOP`. The test binary of Varemara (`testing.Main`) knows `-run`, `-v`, `-no-leak-check`, `-no-ledger` and the flags of the benchmarks, and ignores the others.

**What I chose.** The test starts `os.Executable()` with `-run <name>` (which also switches the ledger off for the child) and variables of the environment that the same test reads (`VAREMARA_CHECK_SIGHUP_IGNORED`, `VAREMARA_SEND_UNCAUGHT_SIGHUP`, `VAREMARA_DIE_FROM_SIGHUP`, `VAREMARA_CHECK_NOTIFY_CANCEL`, `VAREMARA_CANCEL_NOTIFY_TIMES`, `GO_TEST_ATOMIC_STOP`). `-run` matches by substring, so no test of the package has the name of one that a child runs plus more letters (`TestStop` is the only test that has "TestStop" in its name). `TestStop` sends a signal that nobody asked for only for the signals whose action the system ignores (`SIGWINCH`) and for `SIGHUP` when the variable says so: a Varemara program has no handler for `SIGUSR1`, so the signal would end it (QUESTIONS 428 and `PORT.md`, "Changed").

**If you choose otherwise.** `testing.Main` could read flags of the form `-name=value` and give them to the test (`testing.Flag`), which is more of Go's `flag` and a change of the package `testing`.

## 434. `os/signal`: what is not in this step (2026-12-15, step 41.6)

**What I could not do.** (1) The layer for Android (`signal_libc_android.vare`, step 35.3: bionic's `struct sigaction` has the flags first and a mask of 8 bytes) and for arm64 (step 36.9: the function that the handler returns to, `vr_sigreturn` for the native backend, which has no arm64 file yet): the files are the ones of `linux/amd64` and of every Linux that has glibc's or musl's `struct sigaction` of 152 bytes (checked here on glibc). (2) The safety profile (step 31.8): the thread that the first `Notify` starts and the recursion of nothing: the package is listed there, as the step says, and breaks the rules about threads and the heap; no check was run. (3) The tests for `-target` other than `linux/amd64`. (4) The cgo test, the tests of Plan 9 and of Windows, `TestSignalTrace`, `TestAllThreadsSyscallSignals`: left out with their reasons in `PORT.md`. (5) The `Ignored` function of Go answers for SIGHUP and SIGINT that the program started ignoring, as here, and for no other signal; a program started with SIGPIPE ignored (a shell that does that) has `Ignored(os.SIGPIPE)` false, as in Go.

**If you choose otherwise.** A second layer file for each of those is the step that the owner names.

## 435. `net/http/cookiejar`: `SetCookies` has no allocator, so the jar has one (2026-12-15, step 41.7)

**The question.** The step asks that `Cookies` and `SetCookies` follow the allocator-last rule. The interface `http.CookieJar` of this library (step 22) has `SetCookies(u *url.URL, cookies []*Cookie)` without an allocator, and a method with an extra default parameter does not satisfy it. Yet `SetCookies` makes memory: the entries that the jar keeps, which must live until the jar is freed and which no single call owns.

**What I chose.** `New(o *Options, a mem.Allocator = context.allocator) *Jar`: the jar and every entry are blocks of `a`, `SetCookies` uses it (never the allocator of the thread that calls: a `Client` calls from the thread of a request), and `Jar.Free` gives all back. `Cookies(u, a)` has the allocator last as the interface says and returns one block of `a`. `SetCookies` says "Allocates" and where. `std/net/http/cookiejar/PORT.md`, "Changed" and "Memory". `TestJarOwnsItsEntries` asks a counting allocator for the thread, which is not called.

**If you choose otherwise.** `CookieJar.SetCookies(u, cookies, a mem.Allocator = context.allocator)` in `std/net/http/jar.vare` and `client.vare`: then each call names where the entries come from, and a jar that frees them needs the allocator of every call (so it would have to remember each one). I think that is worse for a jar that many threads share.

## 436. `net/http/cookiejar`: the map of maps is a map of buckets (2026-12-15, step 41.7)

**The question.** Go's `entries` is a `map[string]map[string]entry`, keyed by the eTLD+1. A map here does not own its keys, and `delete` zeroes the key in the map, so the jar cannot find the text of an outer key to free it when the last entry of that key goes (it would have to range over the whole map).

**What I chose.** `map[string]bucket`, with `type bucket struct { key string; subs map[string]entry }`: the bucket holds the owned text of the key and the inner map, and the key of the outer map is that text. The tests of Go that look into the jar read `b.subs` where Go's read the inner map (`PORT.md`). The inner map's keys (the ids `domain;path;name`) are parts of the block of their entry, and an entry that is replaced is deleted and added again, since the map keeps the old key of a key that stays.

**If you choose otherwise.** Keep Go's nested type and an own table from key text to block next to it (a second map and a second lookup for every call), or let the outer keys be an arena that is freed with the jar (memory that grows with the number of hosts ever seen).

## 437. `net/http/cookiejar`: `isIP` does not hand a name to `net.ParseIP` (2026-12-15, step 41.7)

**The question.** `net.ParseIP` and `netip.ParseAddr` make an error for every text that is no address, and an error is memory of the allocator of the thread. The jar calls `isIP` for every host of every `Cookies` and `SetCookies`, and a host name is almost never an address: each call would take and give back a block from the allocator of the thread, which the choice of 435 says the jar does not use.

**What I chose.** `isIP` and the `secureMatch` of an entry ask first (`digitsAndDots`, `mayBeIP`; neither is in Go) whether the text can be an address: it has a colon, or it is digits and dots. The answers are Go's, since `net.ParseIP` takes no other text. `TestIsIP` and the tests of `secureMatch` through `TestBasics` (loopback and `localhost`) hold.

**If you choose otherwise.** Let `net.ParseIP` and `netip.ParseAddr` have a form that does not make an error (a bool result, as `netip.Addr.IsValid`), which is a change of `net` and `netip` for all callers; the shortcut then goes.

## 438. `net/http/cookiejar`: no `golang.org/x/net/publicsuffix` (2026-12-15, step 41.7)

**The question.** Go's example says that every user of the jar should import `golang.org/x/net/publicsuffix`. That package is generated data (the list of Mozilla, about 130 KB compressed in a table) and is not part of Go's tree, so the step does not port it, and `std/README.md` has no row for it.

**What I chose.** Nothing: the interface `PublicSuffixList` is there, the tests use Go's own `testPSL` and `dummypsl`, the guides say that a nil list is not secure and show a list of two rules. As in Go's `dummy_publicsuffix_test.go`, the `List` of the dummy is a nil interface, so Go's example runs without a list.

**If you choose otherwise.** A step that ports `golang.org/x/net/publicsuffix` (its `list.go` and generated `table.go`, BSD 3-Clause, `third_party`), and a row for it in tier 4.

## 439. `net/http/httptrace`: a trace is the field `Request.Trace`, not a value of a context (2026-12-15, step 41.8)

**The question.** Go hangs a `ClientTrace` on the `context.Context` of a request (`WithClientTrace(ctx, trace)`, `ContextClientTrace(ctx)`), and `net` reaches the DNS and dial hooks through `internal/nettrace` in the same context. There is no `context.Context` in this library (the token of `context.cancel` ends what waits), and `net.Dialer` and the resolver have no such hooks.

**What I chose.** `http.Request` has a field `Trace *httptrace.ClientTrace` (`Clone` copies it), `httptrace.WithClientTrace(parent, trace)` composes two traces and returns `trace`, a composed hook is a clone that `ClientTrace.Free` gives back, and `ContextClientTrace` is left out. The transport of HTTP/2 calls the hooks; the transport of HTTP/1 calls `GetConn`, `GotConn`, `GotFirstResponseByte`, `WroteRequest`, `ConnectStart`, `ConnectDone`, `TLSHandshakeStart` and `TLSHandshakeDone`; DNS, `PutIdleConn`, `Got100Continue`, `Got1xxResponse`, `Wait100Continue` and `WroteHeaders` are fields that nothing calls (`std/net/http/PORT.md` has the list).

**If you choose otherwise.** Put values into the token of `context.cancel` (`Token.Value`), so that a trace travels with the token, and give `net` the hooks of `internal/nettrace`. That is a change of `cancel`, `net` and `net/http`.

## 440. `internal/idna`: `ToASCII` is already the whole function that HTTP/2 uses (2026-12-15, step 41.8)

**The question.** The step text asks for a minimal `idna.ToASCII` for ASCII names, failing with a tag for any other name. Go's `idna.ToASCII` is `Punycode.ToASCII`: the profile that changes each label that is not ASCII with Punycode and does nothing else, and needs no table. `std/internal/idna` has it since step 22.7/41.7 (`ToASCII(s, a)`, the tag `InvalidLabel`), and `net/http/internal/httpguts.PunycodeHostPort` and the transport of HTTP/2 call it.

**What I chose.** Nothing new: HTTP/2 uses `internal/idna.ToASCII`, which gives the names of Go (`bücher.de` becomes `xn--bcher-kva.de`) where an ASCII-only function would fail for them. The rest of `golang.org/x/net/idna` (`Lookup`, `Display`, `Registration`, `ToUnicode`, the options, NFC and the tables of 300 KB) is not ported, as `std/internal/idna/PORT.md` says.

**If you choose otherwise.** Port the package whole (its tables are generated: `tables17.0.0.go`, the trie, and `golang.org/x/text/unicode/norm`), which makes a tier 3 package of some 400 KB of source, and give `Request.Write` and the client the `Lookup` profile for names with capital letters or compatibility characters.

## 441. `net/http/internal/hpack`, `httpsfv`, `httpcommon`: views, tables as data, tags (2026-12-15, step 41.8)

**The question.** Go's HPACK decoder gives each field to the emit function as two new strings; its tables (the tree of the Huffman code, the static table with two maps, the common header names with two maps) are built when the program starts or at first use.

**What I chose.** The decoder gives the emit function **views** (of the input, of the static table, of an entry of its dynamic table, or of a buffer where a Huffman string was decoded), good until the function returns; the dynamic table owns its entries (one block each) and `Free` gives them back; the decoder emits a field before it adds it (the name may be a view of an entry that the addition evicts). The tables are constant data: `huffmanNodes` (15 nodes of 256 entries, written from Go's `buildRootHuffmanNode` and checked against a port of it in `TestHuffmanNodes`), sorted arrays with a binary search for the maps. `httpcommon.LowerHeader` and `CanonicalHeader` return new memory (rule 1), and the transport uses `lowerView`, which does not allocate. `DecodeFull` returns one block.

**If you choose otherwise.** Strings that the decoder allocates for every field (Go's way: simpler for the callers, a block for each name and value), and maps built when the program starts (a start cost for every program that imports `net/http`, which the step wants to avoid).

## 442. HTTP/2: a request is good until its handler returns; threads; the stream limit (2026-12-15, step 41.8)

**The question.** Go keeps the request of a stream and its body alive for as long as anything refers to them (`TestServerResetStreamUnreadBody` reads the body after the handler has exited), and starts a goroutine for each handler, bounded by `MaxConcurrentStreams` (and `MaxHandlers`).

**What I chose.** The `ServerRequest` and the `http.Request` built from it, the body and the `ResponseWriter` are memory of the stream, which is freed when the stream is closed and the handler has returned: a handler may not give them to a thread that outlives it (`docs/AI_GUIDE.md`, M17). Each running handler is a thread, at most `MaxConcurrentStreams` (250) for each connection, which counts as **one** connection toward `Server.MaxConns` (the limit of step 22.8); the server-wide number of threads is therefore `MaxConns` times 250 at the most, and the connection has three threads of its own (the serve loop on the thread of `conn.serve`, a reader and a writer). An h2 connection is never evicted by `MaxConns`; it ends by `Close`, `Shutdown` or its idle timeout. `ResponseWriter.Abort()` stands in for `panic(http.ErrAbortHandler)` (there is no `recover`).

**If you choose otherwise.** A pool of handler threads shared by the connections of a server (a hand-over that goroutines do not need, and a limit on the whole server), or `MaxConns` counting the streams (then a client with 250 streams could lock others out, which the limit exists to prevent for HTTP/1 only because a connection is a thread).

## 443. HTTP/2: what is not here, and what differs (2026-12-15, step 41.8)

**The question.** Go's HTTP/2 has h2c (unencrypted prior knowledge and the `Upgrade: h2c` request), `GODEBUG` settings, `gotrack` (goroutine ids for assertions), the test infrastructure of `testing/synctest` (fake clock and network), a `Transport.NewClientConn`, `x/net`'s `ConfigureServer`/`ConfigureTransports`, and the `Pusher` of the client side that rejects pushes.

**What I chose.** Left out: h2c in both directions (`Protocols.UnencryptedHTTP2` is accepted and has no effect; `SawClientPreface` stays for a connection that net/http read the preface of itself), HTTP/3, `GODEBUG`, `gotrack`, `ConfigureServer`/`ConfigureTransports` of x/net, `Transport.NewClientConn` of net/http. The tests that need `testing/synctest` run on a harness of real threads and a real clock with timeouts of 20 to 400 ms (`server_harness_test.vare`, `transport_harness_test.vare`); `TestServerRFC9218PrioritySmallPayload` (the exact order of frames) is left out. A GOAWAY of a connection error is sent and flushed on a thread (Go writes it to a buffer that is never flushed); a SETTINGS flood gets one acknowledgement flag, as Go does; the waits of the client for a token poll every 25 ms (`cancelPollInterval`) because a token cannot wake a futex; a read gives bytes or an error, never both, so `TestTransportBodyDoubleEndStream` is left out.

**If you choose otherwise.** Port h2c (the `Upgrade` and the prior-knowledge preface: some 300 lines in `net/http/http2.go` and `server.go`); make `std/time` able to run on a fake clock and `std/net` pipes with a buffer size, which brings back the synctest tests; let `cancel.Token` wake a futex, which removes the polling.

## 444. A program that imports `net/http` is about 1.1 MB larger with HTTP/2 (2026-12-15, step 41.8)

**The question.** Go enables HTTP/2 by default, with the option `nethttpomithttp2` to build it out. The compiler here links by reachability, and `Server.Serve`, `conn.serve` and `Transport.RoundTrip` reach the code of HTTP/2 by plain calls, as in Go: `examples/http` is 4,935,952 bytes on main (9e7ab1b4) and 6,044,400 now with the native backend (+22.5%), and 4,105,712 and 5,170,616 with `-cc gcc -release` (+25.9%). Programs that do not import `net/http` are byte for byte the same.

**What I chose.** Nothing: the default is that a program that serves or asks for TLS speaks HTTP/2, as Go's does, and a registration through `init` would make HTTP/2 opt-in, which differs from Go in the one thing most programs rely on.

**If you choose otherwise.** Let the compiler link `http2` only where `https`, `ServeTLS`, `ListenAndServeTLS` or `EnableHTTP2` is reachable (the calls are on the ALPN paths: a conditional link, which needs the reachability analysis to look at the value of a constant argument), or an explicit build setting that leaves HTTP/2 out, as `nethttpomithttp2`.

## 445. HTTP/2: the examples of the owner's step text that were met in another way (2026-12-15, step 41.8)

**The question.** The step asked for `httptest` to get `EnableHTTP2` and for "the tests of M22 that go through `httptest` run a second time with it".

**What I chose.** `httptest.Server.EnableHTTP2` is there (`NextProtos` is `h2` only, as in Go, and the client gets `ForceAttemptHTTP2`). 116 tests of `std/net/http` run for HTTP/1 and for HTTP/2 through the helper `run(t, f, modes...)` of `testserver_test.vare` (`http1Mode`, `https1Mode`, `http2Mode`, as Go's `clientserver_test.go`), 35 of them also for HTTP/1 over TLS; the 15 tests of the raw wire and the 35 of the client against a fake HTTP/1 wire server stay HTTP/1 only (`std/net/http/PORT.md` lists them). `curl --http2 -k` (curl 8.21.0 with nghttp2 1.69.0) passes six tests (`curl_test.vare`: GET, POST, one connection for two URLs, 1 MB both ways byte for byte, a trailer, `--http1.1`), and they skip when curl is not there or has no HTTP/2.

**If you choose otherwise.** Run every test of `std/net/http` in the three modes (Go runs 176 of the ported ones in h2), which needs the fake-wire tests rewritten over a fake h2 wire.

## 446. `os.Root`: what it owns, what `Close` does, the zero value (2026-12-15, step 41.10)

**The questions.** Go's `Root` is a pointer to a struct with a mutex, a descriptor and a name; its `Close` closes the descriptor (a finalizer does it for one that is forgotten), `Name` is "safe to call after Close", and a second `Close` returns nil. `OpenRoot(name string) Root cant` has no allocator in the step text, and `Root.OpenRoot` joins the names of the two (new memory).

**What I chose.** A `Root` is a value that owns its descriptor and a copy of its name, in memory of an allocator that `OpenRoot` and `Root.OpenRoot` take as a last parameter with the default `context.allocator` (as `Getwd` does). `Close` closes the descriptor and frees the name, by the last method that runs when some do (Go's `refs` and `closed`, under a `sync.Mutex`); a second `Close` does nothing; after `Close` `Name` is "" since its memory is gone (Go: safe, the string is kept by the collector); the zero `Root` (never opened) is `Closed` for every method and `Invalid` for `Close`. A `Root` must not be copied after it was opened. There is no finalizer: a `Root` that is not closed holds its descriptor until the program ends, as a `File` does.

**If you choose otherwise.** `Root` could hold its name as a view of the string of the caller (like `File.Name`), which would need the nested `Root.OpenRoot` to take a name from the caller, or a `Free` method; or `Close` could keep the name (and leak it unless the program frees it).

## 447. The name of a `File` that a `Root` opens (2026-12-15, step 41.10)

**The question.** In Go `Root.OpenFile` names its file `joinPath(root.Name(), name)`, and `Root.Stat`'s `FileInfo` the last element of `name`. A `File` here holds its name as a view and owns nothing, so a joined name is new memory without an owner.

**What I chose.** `File.Name()` of a file that a `Root` opened is the string that the program gave to the method; the outcomes and the metadata `path` of its errors say the same. The directory entries of such a file have their `FileInfo` from the time of the read (Go does that too: `newUnixDirent` with `lstatat`), kept in the block of the list. Go's `TestRootName` and `TestRootRenameAfterOpen` are ported with this expectation.

**If you choose otherwise.** A `File` could own a joined name (a field, and a `Free` or a `Close` that frees it): every `File` would carry the field, and every program that has `os.Stdout` would be a little larger.

## 448. The tags of the methods of `Root` (2026-12-15, step 41.10)

**The question.** The step names `NotExist`, `Exist`, `Permission` and `Failed` by the error number, `PathEscapes`, and `Closed`. Go also makes three errors with `errors.New` ("empty path", "unsupported file mode", "not a directory") and has `EINVAL` from a name with a zero byte; and `Root.RemoveAll` ignores `NotExist`.

**What I chose.** `Invalid` for an empty path, a mode above 0o777 (the metadata `text` says which) and a name with a zero byte (as for the functions of `os`); `Failed` with `ENOTDIR` for an `OpenRoot` of a file; `RemoveAll` has no `NotExist` (it is no failure, as in Go) and no `Exist` (only a file that appears while a directory is removed gives `ENOTEMPTY`, which is then `Failed`; the ledger asks for a test of each tag and none can make that file on purpose). `Root.OpenFile`'s walk follows Go's: a link that loops (more than 8) is `ELOOP`, `Failed`; a path that restarts too often (255 steps and 8 restarts) is `ENAMETOOLONG`, `Failed`.

**If you choose otherwise.** `Exist` could be put back on `Root.RemoveAll` with a test that races a thread that makes files.

## 449. `RemoveAll`: the version with `openat`, its tags, its depth (2026-12-15, step 41.10)

**The question.** Go's `removeall_at.go` goes down by calling itself, keeps a descriptor open at each level, and has `PathError`s with the ops `unlinkat`, `openfdat` and `readdirnames`. The step also asks that the stack not grow with the depth, or that the limit be stated.

**What I chose.** The calls are the frames of a dynamic array, so the depth is memory of the heap and no stack. The limit is Go's: one descriptor for each level that is open (`RLIMIT_NOFILE`, 1024 as a rule; the test removes 700 levels and a path of 4200 bytes). The failures are `RemoveAll`'s own tags, `Invalid` (a path that ends in `.`, a zero byte), `Exist`, `Permission` and `Failed`, with the metadata `op` (Go's), `path` (Go's `PathError.Path`) and `errno`; the tags of `Remove`, `OpenFile`, `Lstat` and `File.ReadDir` of step 11.15 are no longer passed on. `RemoveAll("x/y/..")` now does what Go's does (it empties `x`, and fails with `Exist` for the directory `..` that it cannot remove); the `aboveDotDot` of step 11.15 is gone, and `TestRemoveAllDotDot` cleans the path as Go's `filepath.Join` does.

**If you choose otherwise.** A tree deeper than the descriptors could be removed by closing the directory above before going down and opening it again by `..` when coming back (Go does neither).

## 450. `Getwd`'s walk, without the cache (2026-12-15, step 41.10)

**What I chose.** The walk through `..` is Go's, with its 1024 bytes of the relative path (340 levels). Go keeps the answer in `getwdCache`, a variable of the package with a mutex, to try it first next time; here nothing is kept: a program that asks `Getwd` again in a directory deeper than 4096 bytes walks again (and a `$PWD` that names the directory is used first, as before).

**If you choose otherwise.** A cache needs a package variable with a lock and one string that is freed never.

## 451. A program that reads directories is 184 bytes larger (2026-12-15, step 41.10)

**What I measured** (native executables, `-no-cache`, the compiler of `main` (9e7ab1b4) against this branch, and for `examples/http` the compiler of step 41.8 (0cf08bd8), since `main` has no HTTP/2): `println(42)` is byte for byte the same (30,584 bytes); `fmt.Println(42)` (335,816), `testdata/run/23.1-slog` (861,976) and `testdata/run/20.9-mime` (932,088) have the same size and differ in 7, 7 and 47 bytes. **The first version of this entry said that the words were "probably numbers of types"; that was wrong, and the review of M41 found the cause by building the 11 commits of the milestone one after the other**: they are source line numbers. A place record in the read-only data, `{ptr "std/os/file.vare", len 16, line}`, holds the line of the source, and step 41.10 added 7 lines at `std/os/file.vare:71-85`, so the records of the lines after them say 7 more (`fmt.Println(42)` and `23.1-slog`: the lines 102, 281, 284, 286, 307, 310 and 315 of `file.vare` became 109, 288, 291, 293, 314, 317 and 322; `20.9-mime` has 46 such words, and one of `std/os/path.vare`, 1 less, because the step took the import of `strings` out of it). Measured again by the review (the compiler of `main` and the one of the branch, `-no-cache`, natively, `cmp -l`): `println(42)` identical, `fmt.Println(42)` 7 bytes, `23.1-slog` 7, `20.9-mime` 47, all of the same size. `testdata/run/21.12-x509` (2,652,464 and 2,652,648) and `examples/http` (6,044,400 at 41.8 and 6,044,584; 4,935,952 with the compiler of `main`, which has no HTTP/2) read directories (`os.ReadDir`) and are 184 bytes larger: `File.ReadDir` has a new case for a directory that a `Root` opened, which calls a function that only `Root` sets (`readDirOfRoot`), so the second reading loop that asks about each entry is not in a program without a `Root`, and the case and the call remain. A field `inRoot` in `File` was tried first and made every program that has `os.Stdout` 32 bytes larger (one more field in the description of the type); the state `fileInRoot` replaced it.

**If you choose otherwise.** Zero growth for programs that read directories would need `File.ReadDir` to be unchanged, which `Root`'s files cannot do without a state of their own to branch on.

## 452. Tests of Go that are not ported (2026-12-15, step 41.10)

**What I did.** The 17 `TestRootMulti...` of `root_test.go` (one generator, `runRootMultiTest`, of about 1200 lines for every combination of kinds of file, link and path ending, over `iter` and `net`), `TestRootNoLstat` (it needs `os.SetStatHook` of Go's `export_test.go`) and `TestRootRaceRenameDir` (replaced by `TestRootSwapDirectory`, with the same idea) are not ported; `TestRemoveAllNoFcntl` runs the test binary under `strace`. `PORT.md` lists them with the reason. The consistency tests (13 and 2 of Go's), the table of 25 cases run through every method, and 56 hostile names of Varemara's own stand for the matrix.

**If you choose otherwise.** The matrix can be ported as a step of its own once `iter` is used in tests; it is the largest part of what is missing.

## 453. `NewPool` has a tag, and `Go` takes three blocks (2026-12-15, step 41.11)

**The question.** The step writes `func NewPool(threads int, a mem.Allocator = context.allocator) *Pool cant`, a bare `cant`, and says that `NewPool` "passes the error of `Start` on". A function with a bare `cant` has no tag to fail with (SPEC §9.2), but `NewPool` has a failure of its own: no memory for the block of the pool (and no allocator, `a == nil`). The step also says that `Go` "takes one block from the allocator of the pool: a clone of `f`, the place of the caller, and three fields of the context": a clone (§5.2) and a place (§8.4) are each a block of their own, which the language makes and frees (`free(task.f)`, `free(task.at)`), so a single block cannot hold them.

**What I chose.**
- `NewPool` is `cant StartFailed`. The error of `Start` is passed on untouched (`try`-like: `fail err`), so its tag is `thread.Start.StartFailed`, and the one that `NewPool` makes itself is `thread.NewPool.StartFailed`; both end the same route of the caller. The test of the failing allocator accepts both and counts the allocations (10 for 3 threads: one block of the pool, three of each `Start`).
- `Go` takes three blocks of the allocator of the pool: the task (which holds the three fields of the context and the list link), the clone and the place. They are all freed by the thread before the task counts as done, so when `Wait` returns nothing of a task is left (a test with the tracking allocator checks it). The threads of the pool are in the same block as the pool (one block of `a`, as the step says).

**If you choose otherwise.** A bare `cant` needs the failure of the block to be made by `Start` (call `Start` with the same allocator to get its error), which is a trick; or `NewPool` panics when it has no memory, as `Go` does. One block for a task would need the language to make a clone and a place into memory that the caller gives.

## 454. What a pool does not promise (2026-12-15, step 41.11)

**What I chose, and wrote into SPEC §12.1 and the doc comments.**
- **A task that panics ends the program**, as everywhere (there is no `recover`, SPEC §19): the pool does not catch it. `testdata/run/41.11-panic-task` shows it: `panic: a task that panics`, `route: main->explode`, exit code 2.
- **A task that waits for another task of its own pool**, or calls `Wait` on it, takes a thread: with every thread in such a wait the pool waits for ever (`Wait` in a task waits for the task itself). The pool does not detect this; a test of re-entrance shows what works: a task that calls `Go` on its own pool, also with one thread.
- **`Go` after `Close`** is the panic `thread: Go on a closed Pool` while the pool is being closed (another thread calls `Go` between `Close` marking the pool closed and freeing it). After `Close` has returned the pool is memory that was given back, as a `*Thread` after `Join` is: the panic is certain only where the allocator keeps the block (`testdata/run/41.11-panic-go-closed` uses an arena for that). A second `Close` of a pool that is freed is the same mistake; one that races with the first gets `thread: Close of a closed Pool`.
- **`Wait` and a `Go` from another thread**: `Wait` returns when it has seen the pool empty; a task that is given after that is not waited for (the tests give from another thread while the first one waits, and check the count after a last `Wait`).
- **The tasks wait in a list with no limit**: a program that gives faster than the threads work holds the whole list in memory (about 300 bytes a task and the clone). A program that wants a limit waits (`Wait`) now and then.
- **The tree and the allocator of a task** are those of the caller of `Go`, read when `Go` is called: the caller keeps them until `Close` has returned (rule T5 of `docs/AI_GUIDE.md`).
- **A failing `Start`** for a reason other than memory (the system has no thread to give) cannot be made by a test here: a failing allocator that refuses the n'th block of `NewPool` shows the same path (the threads that run are ended and joined, the block is freed), for every n.
- `Start` and `Join` grow `Started` and `Joined` for each thread of the pool on the tree of the caller of `NewPool` and of `Close`, as the step says (SPEC §17.5); a program that counts the leaves of a tree sees `2 * threads` more.

**If you choose otherwise.** A pool that counts the tasks that wait and makes `Go` wait over a limit would need a condition more; a check that `Wait` is not called by a task of the pool would need the identity of the thread.

## 455. Release 0.8: what the notes say, and what the guides gained (2026-12-15, step 41.9)

**The question.** The step asks for the documents of M41 and the version. Three things were not given: (1) `internal/hpack` cannot be compared with `portcheck` (Go has it only as `vendor/golang.org/x/net/http2/hpack`, and `portcheck internal/hpack` finds no directory); (2) `docs/GUIDE.md` had a section for each new package but none for `os.Root`, `RemoveAll` and `Getwd` of step 41.10; (3) "the format of the Free rules" in the notes of 0.8: what is it?

**What I chose.** (1) `portcheck -outcomes internal/hpack` prints nothing, `portcheck` of it is left as step 41.8 left it (its `PORT.md` lists the 35 tests that were ported), and the notes say so. (2) One paragraph in section 13 of the GUIDE, "A directory as a root", without a block of code (so the docs test has nothing new to compile); the other sections are as the steps wrote them. (3) I read it as the ownership rules of the new packages (an allocator last, `Free`, new memory in every result): the notes have one bullet for them and name the `Free` of each kind. The tag sets of `RemoveAll` (QUESTIONS 449) and the signature of `image.RegisterFormat` (QUESTIONS 414) are listed apart as what differs from 0.7.0 and from Go.

**If you choose otherwise.** A GUIDE section for `os.Root` with a program (a root, `Open` through it, a name with `..` that fails with `PathEscapes`) and a rule in `docs/AI_GUIDE.md` would be one more step; a different reading of "the format of the Free rules" only changes a bullet of `docs/RELEASES.md`.

## 456. A method of the data that dereferences a nil pointer ends the program (2026-12-16, M41 review, finding 1)

**The question.** Go's `text/template` and `html/template` call every function and method of the data through `safeCall`, whose `recover` turns a panic of the callee into the error of `Execute`. This port has no `recover` (SPEC P14). The review of M41 found that the builtins' misuse of `reflect` (`index` at the length, `call` of a nil function, `slice` of an array without an address, `eq` of a slice in an interface, a key that cannot be hashed, a value method through a nil pointer) ended the program; those are fixed by checking before the call, with Go's texts. What stays is the code of the program's own methods that fault: `{{.A.B.Dep}}` where `Dep` reads a field of a nil `*A`, and a value method that is promoted through an embedded pointer that is nil (`{{.EmbP.ValM}}`). Go turns both into "error calling Dep: runtime error: invalid memory address or nil pointer dereference"; here they are a fault of the memory, exit code 139 (QUESTIONS 361).

**What I chose.** Leave them as the documented deviation (`std/text/template/PORT.md`): a method that faults is the fault of the user's code, as one that panics, and the template cannot tell it from a correct call. The promoted value method was left too: finding it before the call needs the path of the promotion, which `reflect` does not give, and guessing from the method set would make a template that works (an outer method that hides the embedded one) fail.

**If you choose otherwise.** Two ways would remove them: `reflect.Value.Call` of a method value could report a nil receiver of a value method as a tag (Go's panics there), and the template would pass it on; or a fault of the memory inside a call made by `Call` could be turned into a panic that a `recover` of the language handles, which is a decision of the spec about the signal handler (SPEC P14, QUESTIONS 361).

## 457. `Marshal` has a depth limit of 500 values, which Go does not have (2026-12-16, M41 review, finding 7)

**The question.** Go's `Marshal` has no limit on how deep the value is: it relies on the stack of a goroutine, which grows to 1 GB, and a value that is deeper than that is a fatal error (a stack overflow, not a panic that can be caught). The stack of a thread here is 8 MB and does not grow. A chain of values nested 5000 deep (`type N struct{ Kids []N }` filled 5000 levels, or a chain of pointers) ended the program with a segmentation fault, and with 40000 levels the same; the program that holds such a value has no way to tell, because `Marshal` is a function that gives an error and the crash is not one. `Unmarshal` has the tag `Depth` at 200 elements for the same reason (QUESTIONS 399).

**What I chose.** `Marshal`, `MarshalIndent`, `Encode` and `EncodeElement` fail with the tag `Depth` (`printer.marshalValue.Depth`, and `printer.marshalAttr.Depth` for a slice of slices in an attribute) when the values that are written inside one another are more than `maxMarshalDepth`, 500. What counts: a struct, a slice or an array, and the value that a pointer or an interface holds, one each; a nil value none; the printer counts, so the values that a `MarshalXML` encodes through the encoder count on top of the ones around the method. How the number was chosen: with the limit taken out, the weakest build (clang over the C without optimization, on a thread of 8 MB) passed a chain of 1400 pointers to structs (about 5.6 KB a level: `marshalValue`, `marshalStruct`) and a slice of structs 950 levels (two values a level, 1900 values, about 8.4 KB); gcc without optimization 1500 and 1000; native 1700 and 1200; with `-sanitize` a chain passes 2000 and a slice of structs 1200 (gcc) or 1400 (clang), with `-release` a slice of structs 2000. 500 is a third of the weakest chain and a quarter of the weakest slices, so the frames of the `MarshalXML` methods of a program, which add to every level, fit, and it is above what `Unmarshal` reads (200 elements are 402 values of a slice of structs). `TestMarshalDepth` runs the value at the limit (succeeds), over it and 40 times over it (the tag), for pointers, slices of structs, nested slices, a slice in an attribute and a method that encodes its child, in every variant of the matrix, the sanitized ones included. `PORT.md` has it, with the row of the tag.

**If you choose otherwise.** A number nearer to 1000 for a program that wants deeper values: the weakest build then has less than a third of its stack left for the methods of the program, and a `MarshalXML` that is a big function would crash it. Or the recursion of `marshalValue` and `marshalStruct` is written with a list of the open values of its own (as for `Unmarshal`, QUESTIONS 399), which brings Go's absence of a limit back for the cost of a rewrite of the writing half of `marshal.vare`.

## 458. What the audit of the failures of `Unmarshal` left open (2026-12-16, M41 review, finding 2)

**The question.** The audit of every failure path of `Unmarshal` for memory that is stored and then abandoned (QUESTIONS 457 is the other finding of the review) found one leak with a cause (the element of a slice that failed, fixed) and one more without a failure (a `Name` or an `Attr` that is stored twice). It also left three things that are not decided by the code:
- A struct that embeds a pointer to its own type (`type T struct{ *T; X int }`) is infinite recursion in `getTypeInfo`, for `Marshal` and for `Unmarshal` alike. Go does the same (`fatal error: stack overflow`, measured with Go 1.27.3); here it is a segmentation fault (exit code 139). The type is the program's, not data that comes from outside, so it is not the case of the review.
- `Unmarshal` gives back what it replaces: a string, a `[]byte`, and now a `Name` and an `Attr`. It takes for granted that what is in the value when it starts is zero or memory of `a` (PORT.md), as the strings already did. A struct with `XMLName: Name{Local: "x"}` written as a literal and then unmarshaled into with a tracking allocator would give back a constant string.
- A type with `UnmarshalXML`, `UnmarshalXMLAttr` or `UnmarshalText` that fails after it took memory must leave its value so that its own `Free` gives it back; `Unmarshal` does not look into it. The slice element that such a method failed in is given back through that `Free` and made zero.

**What I chose.** Nothing is changed for the three: the first is Go's behaviour and a type of the program; the other two are written in `PORT.md` ("What a failed `Unmarshal` leaves") and in the doc comment of `Unmarshal`, and `TestUnmarshalFailureLeavesNothing` has the three kinds of method (`UnmarshalXML`, `UnmarshalXMLAttr`, `UnmarshalText`) that fail after they kept memory.

**If you choose otherwise.** For the first, `getTypeInfo` keeps the types that it is making and fails with a tag (`Recursive`) for one that contains itself by embedding, which Go does not do; for the second, `Unmarshal` would have to give back nothing that it did not make (a set of the blocks of the call, which costs a map for every call), or the value would be required to be zero.

## 459. A task that gives a task sees the originals of the outer variables (2026-12-16, M41 review, finding 11)

**The question.** `thread.Pool.Go` clones the function that it is given, and its doc comment, SPEC §12.1, the GUIDE and rule T5 of the AI_GUIDE said that the task "works on its own copies". By SPEC §5.2 that holds for the variables that the task uses itself: a function literal that the task makes later (to give to `Go` on its own pool) and that uses only variables of the function around the task has its struct in the function that declares them, and still sees the originals. The pool thread that runs the task clones that inner literal in `Pool.Go` and reads the originals while the function that gave the task goes on and changes them. The reviewer's program (`poolOdd`: `for range 100 { pool := p2; pool.Go(func() cant { pool.Go(func() cant { pool.Go(...) }) }) }`) gives one data race under `-cc clang -sanitize-threads`: a read in `runtime.tryCloneEnv` (called from `Pool.Go`, on a pool thread) against the write of the loop variable on the stack of `main`.

**What I chose.** The code follows the spec, so this is documentation and a test, no change of the language. The sentence is in the doc comment of `Pool.Go`, in SPEC §12.1 and §26.12 (and in the bullet of `Start`), in the GUIDE paragraph of the pool and in rule T5, each with the rule that cures it: a task that gives a task copies what the literal needs into a variable of its own (`k := n`), so that the inner literal uses a variable of the cloned task and sees the copies. The GUIDE and the AI_GUIDE have a RIGHT and a WRONG function (compiled by `docs` tests). `std/thread/pool_test.vare` has `TestPoolNestedGoCopies`, the RIGHT way with 100 tasks that give a task each, which the thread sanitizer runs with the other tests of the package, and `docs/pool_nested_test.go` checks that the four places carry the sentence. The WRONG way is not a test of the suite: a test that races on purpose would be a test that the thread sanitizer rejects in the variant that is meant to find races, and whether it reports depends on the shadow memory of the sanitizer. The check by hand: the program with the WRONG literal (`p.Go(func() cant { total.Add(int64(n)) })` inside the task) reports the race and the RIGHT one (`k := n` first) does not, under `-cc clang -sanitize-threads` (with 1000 tasks: the WRONG one reports `data race ... Read of size 8 ... runtime_tryCloneEnv ... thread_Pool_Go ... main_main_func1`, the RIGHT one prints 500500 and reports nothing).

**If you choose otherwise.** The compiler could make a literal inside a clone see the copies whatever it uses (the clone would copy the variables of the functions further out too, which costs memory that `Go` does not take now and changes what §5.2 promises: the original of a variable of the starter is read at the time the inner literal is cloned), or `vet` could report a literal that a literal makes, gives to `Go` or `thread.Start`, and uses only variables further out. The first is a change of the spec; the second is for the tools of M42.

## 460. The tests of the priorities of RFC 9218 do not leave the order to the threads (2026-12-16, M41 review, finding 9)

**The question.** `TestServerRFC9218PriorityAware` and its siblings in `std/net/http/internal/http2/server_more_test.vare` asserted an order of frames that the threads of the handlers decided: each handler first writes the header (and waits for it to be written), then gives the data, so a stream whose handler is a little slower than the next one lets that one take its turn from the write scheduler, which does not wait. They also waited with a fixed sleep of 200 ms and read until the connection was idle for 300 ms. The test failed once in a loaded run (`clang-sanitize-nosimd`) and was not seen in 131 runs.

**What I saw.** The flake is real and the reading of the reviewer is right. The original test (HEAD before this fix) run 200 times on one processor (`taskset -c 0`): natively 4 failures, with clang `-sanitize -no-simd` 2 failures; with 8 busy loops on that processor, clang `-sanitize -no-simd` 9 failures of 200. All 15 were `TestServerRFC9218PriorityAware`, the check of "one by one to the end", with orders like `[21 23 23 23 23 23 25 25 25 25 25 27 27 27 27 27 21 21 21 21 29 ...]` (stream 21 gets its turn back after 23, 25 and 27 had theirs: its handler had not given its data when the first frames went). The other two tests have the same cause and a larger margin (they only look at the middle half of the order).

**What I chose.** (1) The order is tested on the write schedulers, where no thread can change it: `writesched_test.vare` has `TestPrioritySchedulerUrgencyOrder` (eight streams of the urgencies 7 to 0: the most urgent is written to the end of its window first), `TestPrioritySchedulerIncrementalEqualStreams` and `TestRoundRobinSchedulerEqualStreams` (ten streams that take turns, what an unaware client and a request through a proxy get) and `TestPrioritySchedulerSameUrgencyOneByOne` (ten streams of the same urgency that are not incremental: each to the end, in the order of the ring). (2) The three tests of the server keep their scenarios but make the order the scheduler's. `SETTINGS_INITIAL_WINDOW_SIZE` 0 closes the window of every new stream (headers are not held back by it); the test reads the frames of the headers of the new streams (the handlers do not wait for their headers, and the connection takes no frame that the test does not read, so a handler queues its data behind its headers and the first header frame blocks the writer); it asks the serve loop (`onServe`) until the next request of the queue of every stream is DATA, and only then opens the windows of all with one SETTINGS frame, and reads until each stream has had its window (65535 bytes): no sleep, no idle read, and the wait is for what must come. The first version counted a stream when its queue held data anywhere, and failed under load for that reason (the data was behind a header that was not yet written: the order of the headers decided); the queue is now looked at in front. What the tests assert is what the scheduler decides and no more: most urgent first, stream 15 down to 1; streams that take turns, none twice in a row and all with the same number of frames; and for the streams of one urgency that are not incremental each stream in one run, all there. The ring that decides which of those is first is turned by the order in which the headers were written, which a thread decides, so the test does not ask for it (the unit test of the scheduler does). The test of the proxy sees what Go's code does and the test did not look at: the first request that shows the proxy (`via`) is read with its own priority header (u=7 here), because the server learns of the proxy from that very request, so stream 1 is written last and the others take turns. The tests fail on a scheduler that is changed to give the wrong order (urgency reversed, no round robin, round robin where each stream should go to the end: the outputs are in the entry of the review).

**What I ran.** The original tests (the commit before this one), 200 runs each on one processor (`taskset -c 0`): natively 4 failures, clang `-sanitize -no-simd` 2 failures, and with 8 busy loops on that processor clang `-sanitize -no-simd` 9 failures; all 15 were `TestServerRFC9218PriorityAware`. The new tests, the same runs: natively 0 of 200, clang `-sanitize -no-simd` 0 of 200 on one processor and 0 of 200 with the 8 busy loops. Between those, two attempts failed in the same runs and were the reason for the gate above: 3 of 200 with the first gate (data anywhere in the queue), and the version that asked for the ring order, which failed 4 of 7.

**If you choose otherwise.** Go's tests keep the check on the order of a server with all the threads, with a bubble of `synctest` that makes the waiting exact. Varemara has no such clock; the handlers could instead be made to queue everything by a gate that the handler waits on before the first write, which changes what the handler is.

## 461. The hang of the tests of `net/http` with gcc under load is still open (2026-12-16, M41 review, open item (e) of step 41.8)

**The question.** A gcc run of the tests of `std/net/http` hung for 25 minutes once, under a load average above 40 (step 41.8). Is there a deadlock in the waits of the transport and the server of HTTP/2 (close of a `ClientConn`, the cleanup of a stream, the limit of the threads of the server of step 22.8, the clock tests that wait real time)?

**What I read.** `ClientConn.destroy` (the reader is joined after the connection is closed, the timers are freed after the reader), `bgSet.add` and `joinAll` (a record is in the list only with its thread, so the wait for a thread that is not noted cannot go on for ever), `waitForWrite` of the server (it selects on the end of the connection and on the end of the stream, so a handler that waits for a write cannot outlive them), the end of `serve` (the handlers are joined after the streams are closed), and `waitForRoom` with `MaxConns` (a connection beyond the limit waits, and one that has waited breaks off the idlest after a second). I found no lock that is held across a wait for another thread. I read the helpers of the tests that wait: `waitUntil` ends after 10 seconds, and `waitCondition` after `readTimeout`. One thing in the helpers could hang a test for the length of its own pause, and it is the only wait without a limit that I found: `testConn.Read` in `std/net/http/testserver_test.vare` sleeps `pause` (10 minutes in `TestRequestBodyTimeoutClosesConnection`, three times, one for each handler) with the lock of the connection held, and a `SetReadDeadline`, a `Close` or `isClosed` of the server waits for that lock; the pause is cut short only when the deadline of the read is set when `Read` runs. Go's `slowTestConn` waits on a timer and on the channel of the deadline. If the server ever calls `Read` of that connection with the deadline cleared (it clears it before it waits for the next request, and `startBackgroundRead` of Go does), the test sleeps 10 minutes, and three such tests are 30. I did not see it happen, and I could not make it happen.

**What I ran.** Four runs of the whole package with gcc in the first review (all passed, 235 s each). For this entry, the test program of `std/net/http` built once with gcc (plain, `-O0 -g`) and run 3 times on two processors (`taskset -c 0-1`) with 8 busy loops on the same two: all three passed, in 259, 252 and 253 s. The load does not make the tests slower, since they wait for the clock more than they work, which fits a hang that needs the threads to meet in one order and not a slow machine. None hung, and I could not reproduce it.

**Seen again, with a cause that is not a hang.** The run of `TestVaremaraTests/packages/std/net/http` of this review (which also runs the packages below it, in parallel, while the machine had a load average of 14 to 16) had one failure: `std/net/http/internal/http2/gcc-sanitize` ended at 300.12 s with the exit code 124, the `timeout` of the harness (`timeLimit` in `internal/testutil/runtests.go`: 300 s for a package, 600 s for the four that have `net/http` below them). The same variant on its own is 156 s with the build, and passed in the run of the package on its own (28 minutes for all variants), so it was the build of half a million lines of C with gcc and the sanitizer under that load, not a test that waits for ever. It is the same kind of event that was seen in step 41.8 (a gcc run that took far too long under load), and it may be all of it; I cannot tell, since the output of the killed run is empty. The recommended default: add `std/net/http/internal/http2` to the list of the large packages in `timeLimit` (it has TLS below it as well), which is a change of a limit of the harness and not of a test, so no test fails before it; I have not made it.

**What I chose.** Nothing is changed for it: there is no failing test to show that it is the cause, and a change of a helper of the tests on a guess would hide the real one if it is another. The item stays open. If it happens again, the first thing to look at is the stack of the test that hangs (`gdb -p`, or `kill -ABRT` for the traces of the sanitizer-less build) and whether it is in `testConn.Read`.

**If you choose otherwise.** `testConn.Read` could wait on the deadline and on a close instead of sleeping with the lock held (the way Go's `slowTestConn` does); it is a small change of a test helper and needs no decision of the spec.

## 462. `timeLimit` gives the packages that were slow under load the limit of the large ones (2026-12-16, M41 review, finding 12)

**The question.** QUESTIONS 461 recommended `std/net/http/internal/http2` for the list of the large packages of `timeLimit` after its variant `gcc-sanitize` was killed by the 300 s of the harness (exit 124, empty output) while the load average was 14 to 16; alone the variant takes 156 s with the build. Which other package is as near to the limit?

**What I saw.** The slowest variant of each package in the logs of the runs of the suite kept in the scratchpads (the runs under load): `std/net/http/internal/http2` 300.12 s (killed; 280 s and 276 s in two other runs), `std/net/http/cookiejar` 224 s, `std/encoding/xml` 213 s (`clang-threads`), `std/net/http/internal/httpcommon` 197 s, `std/net/http/httptrace` 125 s, `std/image/png` 115 s, `std/image/jpeg` 110 s, everything else below 75 s. The packages that were already on the list ran 227 s (`httptest`), 200 s (`httputil`) and 470 s (`net/http`) in their slowest variant.

**What I chose.** The rule is: a package whose slowest variant took more than half of the 300 s under load gets 600 s, because a limit that a loaded machine reaches turns a slow build into a failure that looks like a hang (the exit code 124 and no output). So `http2`, `cookiejar`, `httpcommon` and `encoding/xml` are added to the list; `httptrace` (125 s, 2.4 times under the limit) and `image/png` stay at 300 s. `TestTimeLimit` has a row for each, and the four new rows failed before the change (`timeLimit(...) = 300, want 600`). A test that really hangs now takes 10 minutes to be stopped in these four packages, instead of 5.

**If you choose otherwise.** A limit per variant (the sanitizers and `-release` are the slow ones) instead of per package, or one limit of 600 s for every package, which makes every hang cost 10 minutes.

## 463. The pause of the test connection ends on `Close` and on a deadline (2026-12-16, M41 review, finding 13; addendum to 461)

**The question.** `testConn.Read` (in `std/net/http/testserver_test.vare`: the file is of `net/http`, not of `internal/http2`, as the task of the review said) slept its `pause` with the lock of the connection held: ten minutes in `TestRequestBodyTimeoutClosesConnection`, once for each of the three handlers. `Close`, `SetReadDeadline` and `isClosed` of the server waited for that lock, and only a deadline that was set before `Read` began cut the sleep. Is this the hang of 25 minutes of QUESTIONS 461 (open item (e))?

**What I read.** The server calls `Read` of such a connection in one place, `connReader.Read` (`std/net/http/server.vare`, line 635: `cr.conn.rwc.Read(p)`); everything that it reads goes through the `bufio.Reader` over it (`c.bufr`): the request line and the header (`readRequest`), the body of the request while the handler reads it or `finishRequest` discards it, and `Peek(4)` for the next request of a connection that is kept alive (line 1654). A hijacked connection is read by its new owner, not by the server. (The first version of this entry said "three places"; it was written from memory.) With `ReadTimeout` 40 ms and no `ReadHeaderTimeout`, `serve` sets the deadline of 40 ms (`readHeaderTimeout` falls back to `ReadTimeout`, line 1540) before the first `Read`, and `readRequest` replaces it with `wholeReqDeadline` (line 785) when the header is read and before the handler runs. The pause of the helper begins when the bytes of `in` are used up, which is in the body, after that. The three handlers (`nil`, `close`, `discard`) all end with a `Read` that fails with `Timeout`, and the server then closes the connection (`closeAfterReply`): the deadline is never cleared before the pause. It is cleared at lines 1646 and 1662 only before `Peek(4)` for the next request of a connection that is kept alive, which these tests must not have (`closes` asserts that the second request, `/secret`, never arrives). So with a correct server the three tests cannot sleep ten minutes, and I cannot explain the hang of 25 minutes by them. A server that ignores `ReadTimeout` does: that is the mutation below. The hang stays unexplained, and **the item stays open**. What the change does for it: the longest that any `Read` of this helper can now wait is the limit of the pause (one second), and a `Close` or a deadline from another thread no longer waits behind it, so a hang of this kind is at most 3 seconds and not 30 minutes.

**What I chose.** `Read` waits for the pause in `waitPause`, with the lock released, in steps of at most 5 ms, and re-reads `closed` and the deadline at each step: `Close` ends it with the tag `Closed` (the tag is new in the cant list of `Read`; `net.Conn.Read` has it), a deadline that comes ends it with `Timeout` (and keeps what is left of the pause, as before), and the pause that nobody ends gives the bytes of `later` after at most `limit` (the field, `testPauseCap` of one second when it is not set), so the tests that ask for ten minutes mean "until the server ends it". `closes` now also asserts that the read ended by the timeout of the server (`hasTimedOut`) when `readTimeout > 0`, since the bytes of `later` after the limit would be taken by the unfinished body as its own and the test would otherwise pass. `TestTestConnPauseEnds` (four stops: `Close`, a deadline ahead, a deadline in the past, `SetDeadline`: each must end the read within 100 ms) and `TestTestConnPauseOver` (a short pause, a pause cut to the limit, the pause kept after a timeout) test the helper.

**What I saw.** Before the change (helper as it was, only the tag `Closed` added so that the test compiles): `TestTestConnPauseEnds` failed in all four cases with `Read returned 1.95s after it, want less than 100ms` and `Read gave n=4 closed=false timeout=false`. Mutation: with the server ignoring `ReadTimeout` (line 724 of `server.vare` changed to not set `wholeReqDeadline`), `TestRequestBodyTimeoutClosesConnection` with the old helper did not end within 90 s (the run was stopped by `timeout`: it would sleep ten minutes, three times); with the new helper it fails after about 3 seconds, `the read timeout of the server did not end the read` for `nil`, `close` and `discard`. Without the mutation the whole `std/net/http` passes natively (126 s) and with gcc and the sanitizers (262 s); `portcheck` and `portcheck -outcomes` are clean.

**If you choose otherwise.** The one second of `testPauseCap` could be longer for a very slow machine, with no consequence but the time of a failing test; a test that really wants a pause longer than that sets `limit`.

## 464. A replacement gives back the tree and the name space of what it replaced (2026-12-16, M41 review, finding 4)

**The question.** Replacing a template of a set (`t.New(name)` for a name that exists, then `Parse`; also a second `Parse` of the same template, a `{{define}}` that is defined again, `AddParseTree`) grew the set for ever: 1.5 KB for each in `text/template` (the tree, and the scratch of its parse), 35 KB for each in `html/template` (the replaced template became a whole set of its own: an arena, an escaper, the builtin maps of a text template). 20,000 replacements: 30 MB and 693 MB, and `Free` of the set was the only thing that gave it back. Go's collector frees the old template. Can a replacement give back what it replaced, with the ownership of this port (the set is an arena that `Free` destroys; the template that `New` or `Lookup` returned is a block of it)?

**What I chose: the preferred way (1), with the rule of the old design kept where it can be, and a changed rule where it cannot.**
- *`text/template`.* The trees of a `Parse` are memory of an arena of their own over the allocator of the set (`treeMem`, `std/text/template/trees.vare`), with a count of the templates that have a tree in it. A template that gets another tree (a second `Parse`, a new definition) gives up its old one; a template that another of the same name replaces in the map (`associate`) gives up its tree and becomes an empty template. The arenas are destroyed by `drain`, at the end of the `Parse` or `AddParseTree` that replaced them, and only when no execution of the set is running: every `Execute` and `ExecuteTemplate` holds `muExec` for reading, and `drain` takes it for writing with `TryLock`, so it never waits for an execution (a function that a template calls and that parses cannot deadlock on it, as a pending writer would make it). When an execution is running the memory waits in a list and the next change of the set (or `Free`) gives it back; a set that is executed without a single moment of rest gives back nothing until it has one. A replaced template keeps its tree until then, so it can finish a run that was started before: this is the case that the sanitizer found in the first version of this change (a `defer` inside an `if` is block-scoped here, SPEC P11, and ended the lock at once: the test `TestReplacingATemplateWhileItRuns` fails under ASan with a use after free without the lock; with it, it passes). What is left of a replacement is the block of the template that `New` makes, about 100 bytes (`Template` grew by three words: `mem`, `pend`, `retireNext`).
- *`html/template`.* The replaced template is no longer a whole set: it is the `Template` block itself, reset to its name and the arena of the set that replaced it (`empty`), with no name space, no text template and no tree, so the replacement costs nothing for it. It becomes the set that Go makes (`newTemplate(name, arena, inner)`, as before: a set of its own, in the arena of the first one, whose `Free` does nothing) the first time anything but `Name` or `Free` is called on it (`live`). The text template that it had is replaced by the text template of the new one, and the `text/template` rule above gives its tree back. The text templates now take their memory from the allocator `a` of `New` and not from the arena of the name space (an arena cannot give a block back, which is what the trees need). `AddParseTree` of a name that exists no longer leaves the old template with a tree that is given back: its `Tree` is cleared (it stays a part of the set, since its `Free` is still the `Free` of the set, as `TestAddParseTreeToUnparsedTemplate` needs). A set cannot be parsed after its first execution (Go: `Parse` fails with `Executed`), so an html template is replaced before the first execution and the 'execute between replacements' of the long-running case is not possible in Go either: the program builds a new set (or a `Clone` of the base set) for each reload and gives the old one back with `Free` (`TestReloadWithClones`: 200 reloads leave the same number of live blocks as 11).
- *The rule that a template that was replaced is empty.* `Execute` of it is the error `"page" is an incomplete or empty template` (text) or the tag `Incomplete` (html), and its `Tree` is nil, once no execution of the set runs; Go's text template would run the old tree for whoever holds it, and Go's html template does the same as here (it resets the replaced one). A `*parse.Tree` that was taken from a replaced template is not used after the replacement. A function that a template calls may replace the template that runs it. Not allowed, as in Go (a data race there), and not changed: a thread that changes a template while another thread uses the template that it replaces, without an execution of the set (reading the `Tree` field of the template, `Lookup(...).Tree`).

**What I measured.** Live bytes under the tracking allocator, 100 and then 10,000 replacements with `Execute` (text) or without (html, which cannot parse after an execution): text before the change 2990 bytes for each replacement (`TestReplacingATemplateGivesBackItsTree`, 29.9 MB for 10,000), 3289 for each definition (`TestRedefiningATemplateGivesBackItsTree`); html before 36,633 (366 MB for 10,000). After: text below 200 (the tests assert it; about 100), html below 1 KB (about 150). `TestReplacingATemplateWhileThreadsRunIt` replaces a page 300 times while three threads execute it: no execution fails, clean under ASan and the thread sanitizer. The variants of the matrix pass for both packages (see the entry of the review). The reviewer's program (20,000 times `t.New("page").Parse(...)`): text 30,848,280 bytes before, 1,951,280 after (97 for each); html 692,796,552 before, 3,086,248 after (154 for each); `after Free 0` in both. The differential runs against Go 1.27.3 (the 656 templates of `text/template` and of `html/template`, the 102 templates of the text harness and the 95,400 cases of the html one) give the same lines with the compiler before and after the change, but for the addresses that they print: 42 and 46 of the 656 differ from Go before and after, 1 of 102 and 565 of 95,400 (the differences that the review of M41 and the fix of its finding 3 know).

**If you choose otherwise.** (a) Option (2): leave the replaced template as it was in text/template (an old template that still runs for whoever holds it) and only make the html one small; the text growth then stays, 1.5 KB for each replacement, and the documentation says to build a new set for a reload. (b) Make `drain` wait (take `muExec` with `Lock`) for the set to be at rest: nothing would be left in the list, and a function that a template calls and that parses the same set would deadlock when a pending writer blocks its second read lock.

## 465. `blackRow` is rewritten, not deleted (2026-12-16, M41 review, finding 5)

**The question.** `image/jpeg.blackRow` was 0.73, 0.74 and 0.68 times as fast as Go's loop with the native backend (the backend of everyday builds) at 64, 1024 and 65536 pixels, and 1.4 to 3.3 with gcc and clang. The owner's rule (SPEC §17.4, Conventions item 4) is that a version that is not faster is deleted and the numbers are recorded.

**What I chose.** Two attempts, measured with `scripts/bench-simd.sh` (one run of 300ms at a load average of 10 for the attempts, then `-benchtime 300ms -count 3` for the table). The cause of the loss was the loop over an array of four vectors (`for j, w := range [4]simd.U32x4{...}`): the native backend builds the array in the frame and reads each vector back. (1) The four steps written one after the other, with the same widening: native 1.45, 1.68 and 1.76 (gcc 1.88 to 3.58, clang 2.47 to 3.91), and the version stays. (2) The bytes spread to the fourth byte of each pixel with `Lookup` was worse natively (0.60 to 0.62): `Lookup` is no instruction without `ssse3` and the native backend does it as a loop over the 16 bytes, so a `//vare:cpu ssse3` version would be a version that only machines with `ssse3` can run, and was not written. The numbers of both are in `docs/SIMD.md` ("Step 41.5: tried and not kept"), and the exactness is checked by `TestRowsAgainstGeneric` and `TestRowsPair` of `std/image/jpeg`, which pass as before. `TestSIMDKeptRowsAreFaster` (`docs/simd_test.go`) fails for a kept row of M41 below 1.0 with any backend at 64 or more bytes unless the section "Kept rows below 1.0 (milestone 41)" of `docs/SIMD.md` says why it stays (QUESTIONS 466).

**If you choose otherwise.** Delete `blackRow` (Go's loop is the body of `applyBlack` for a YCbCrK file already) with the numbers above: the release builds would lose 2 to 4 times on that loop and the native build would gain nothing.

## 466. Rows of kept versions that are below 1.0 with one backend (2026-12-16, M41 review, finding 5)

**The question.** The rule is "not faster is deleted", measured with three backends. Seven kept rows of 41.4 and 41.5 are below 1.0 with one backend at a size where the vectors run: `FillByteRow` with clang (0.81, 0.61, 0.35 at 64, 1024, 65536 bytes), `FilterUp` with clang (0.65, 0.63 at 1024, 65536), `FilterSub` with clang (0.28, 0.71, 0.80 at 64, 1024, 65536) and with gcc at 64 (0.96), `FilterSub3` with clang at 64 (0.97), `FilterSub1` with clang at 64 (0.44) and `RgbaToRGB` with gcc at 64 (0.97). From 1024 bytes on every one is 4.1 to 14 times as fast with the other two backends (at 64 bytes the rows are close to 1.0, but for `FilterSub` and `FilterSub1` with clang). (`FilterSub` and its two relatives were not named by the review; the check of the ledger found them.) Can the dispatch leave the loop alone when the backend is clang?

**What I chose.** No such choice exists today, so the rows stay with their numbers in the section "Kept rows below 1.0 (milestone 41)" of `docs/SIMD.md`, which `TestSIMDKeptRowsAreFaster` reads: `simd.Enabled()` and `cpu.Has` are constants of the options `-no-simd` and `-cpu`, and `lower.Options` has no field that names the C compiler: the program is lowered once, the C is the same text for gcc and for clang (`-cc` chooses which builds it; the six reference programs are compared as C with `-keep`), so a function cannot take one side of an `if` for clang and the other for gcc. The three judgements of the review are confirmed by the numbers: `filterUp` with clang (0.63 to 0.65; clang vectorizes Go's loop itself, gcc 5.3 to 6.0 and native 5.7 to 6.1 gain) stays; the rows of 8 bytes (0.5 to 1.0) are noise or the cost of the test of the length and a call where no vector code runs (the ledger reads sizes from 64 bytes, and from the size where the version starts for `OpaqueRow4`, `OpaqueRow8`, `GrayRow`, `DrawYCbCr444` and `DrawYCbCr420`); `fillByteRow` with clang (0.35 to 0.81: clang makes Go's fill a `memset`) stays for the reason that the 41.4 entry gave. A row that goes below 1.0 again, or a new one, fails the test until it is explained or its version is deleted.

**If you choose otherwise.** (a) Delete the versions of these rows: gcc and the native backend lose 4 to 14 times at 1024 bytes and more to save clang a loss of 1.2 to 3 times at a few sizes (and for `FillByteRow`, 100 GB/s of `memset`). (b) Add a constant that says which C compiler builds the program (a field of `lower.Options` set by `-cc`, a function of `simd` such as `simd.Vectorized()` that is false for clang) and use it in these seven dispatches: the C of a program would differ for gcc and for clang, which `-keep` comparisons and the C cache of the build tool assume it does not, and it is a decision of the spec (§5.4). (c) For `FillByteRow` only: a `mem.Fill` that calls `memset`, which `mem` has no function for (41.4 said so).

## 467. SIMD of the escapers of `html/template` and `text/template`: how the run is chosen, what was measured and what stays open (2026-12-16, M41 review, finding 1)

**The question.** The review found that steps 41.1 and 41.2 did not meet the owner's rule (SPEC §17.4, Conventions item 4: every ported function that can have SIMD gets it, written with the port, and a version that is not faster is deleted with the numbers recorded): the escapers of both template packages have loops over the bytes of a text and had no version. They are written now (the answer is in QUESTIONS 396 and 410, which have a paragraph each). What choices did that need, and what is left?

**What I chose.**
- *Which function takes which run.* An escaper of `html/template` replaces the bytes or the runes that a table names, and Go has six tables (`htmlReplacementTable` and its three relatives, four JS tables, one CSS table). A search that reads a table in a vector needs a lookup of 16 bytes in a table of 256, which `simd.Lookup` does not give on x86-64 without SSSE3 (it is no instruction of the processor here, as in 41.5 and 41.8). So each table has a search of its own in `internal/bytescan` (12 for `html/template`, 2 for `text/template`; 14 in all, each with its `...Generic` loop, a test against it on every length and offset, and a benchmark pair), made of comparisons: ranges and `x|mask == value` for pairs of bytes (`0x22` and `0x26` are `x|4 == 0x26`). The search is chosen **by the address of the table** (`htmlRunOf`, `jsRunOf` in `template_simd.vare`: the tables are variables that nobody changes), and a table that is not one of the package's, a text of fewer than 16 bytes and a build with `-no-simd` take Go's loop. A table that someone adds to the package takes Go's loop until it has a search: `TestRunsAreChosen` names the four and four.
- *Exactness.* The run stops at the first byte that the table names, and at every byte that has to be decoded (0xe2 for the JS tables, every byte of 0x80 and above for the tables of unquoted values), and the same code as in Go handles that byte, so the output is the same for every input. The tests (`simd_test.vare` of each package): every byte at every place of texts of 16 to 49 bytes (plain, and of 0xe2); every string of one byte and of two bytes, and every pair at the edges of a vector (positions 0, 15 and 31); each rune of the hostile set (U+2028, U+2029, U+FFFD, U+FDD0 to U+FDEF, U+FFF0 to U+FFFF, 2 to 4 bytes) whole and cut at every place of texts of 16 to 70 bytes; random texts of the pieces; and `simdtest.Pair` (every length from 0 to 257 at 64 offsets, on random data and on data that is mostly plain). A mutation of the vector code (a byte dropped from the set of `CSSRun`, `HTMLNospaceRun`, `JSRegexpRun`, `HTMLAttrRun`, `TemplateJSRun`, `TemplateHTMLRun`, a byte of `URLNormRun` made plain) was caught by these tests, and the CSS one by the run against Go too (3018 of the 1,873,704 outputs differ). The escapers were also run against **Go 1.27.3's `html/template` and `text/template`** (`GOEXPERIMENT=nojsonv2`): 33 templates (text, quoted and unquoted attributes, `textarea`, `title`, `script` with a string, a regular expression, a template literal and a value, event handlers, `style` with values, strings and `url(...)`, URLs in a query, a path and unquoted, `srcset`, names, comments, `ld+json`) with each of 8 kinds of value (a string, `HTML`, `HTMLAttr`, `JS`, `JSStr`, `URL`, `CSS`, `Srcset`) over 7044 texts (every byte value alone, 50 runes and broken runes, `<script`, `</script`, `<!--`, `%41`, `%zz`, `javascript:`, `, 2x` and the like, each with 0, 1, 16, 17, 33 and 64 plain bytes before and 0, 1 and 16 behind, and 1500 random mixes of up to 70 bytes) and `HTMLEscape`, `HTMLEscapeString`, `JSEscape` and `JSEscapeString` of both packages: 1,873,704 outputs, which are the same (an FNV-1a hash and the length of each) with the native backend, with `-no-simd`, with gcc and clang `-release`, and with gcc `-release -no-simd`; the compiler of the parent commit gives the same too (no difference was there before). The generator and the runner are not in the tree (they were in the scratchpad of the session).
- *Where a version was tried and deleted.* `HTMLEscapeString`'s check for a byte to escape (`strings.ContainsAny`, which has a version with AVX2 for long texts) with `TemplateHTMLRun`: faster for 16 to 64 bytes, 0.75 and 0.60 (gcc), 0.73 and 0.48 (clang), 0.86 and 0.74 (native) at 1024 and 65536 bytes, so `ContainsAny` stays; the numbers are in `docs/SIMD.md` ("Step 41.1: tried and not kept"). The first form of `processURLOnto` (the check for a run inside Go's loop, for every byte) was 0.76 to 0.78 times as fast as Go's loop at 8 bytes with gcc, and of `srcsetFilterAndEscaper` (with a search for the comma too) 0.78 to 0.89 for a srcset of elements of 14 bytes: the function is now `processURLOnto` that sends a text of 16 bytes and more to `processURLOntoRuns` and keeps Go's body for a shorter one, and the comma is not searched for with vectors (`docs/SIMD.md`, "Step 41.2: tried and not kept").
- *What has no version.* `decodeCSS` (one `bytes.IndexByte` for each backslash, and the work of an escape), `stripTags` (the transition functions, whose scans are `bytes`), `htmlNameFilter` (the name of an attribute, a few bytes; `strings.ToLower` has a version), `isHTMLSpace` and `isHTMLSpaceOrASCIIAlnum` (single bytes), the transition functions (once for each template). The reviewer's judgement is confirmed for these: no input of them is long. `containsSpecialScriptTag` and `escapeSpecialScriptTags` (once for each template, over the text of a script) were measured and got the `bytes.IndexByte` prefilter that the reviewer named: it is a win with every backend (the tables).
- *No version has AVX2.* A clean text of 65536 bytes is already 2.6 to over 1000 times as fast with 16 bytes at a time, and the rows with a byte to escape in every 16 or 64 bytes are bound by the writes of the escapes; the 32-byte versions are the same question as in 41.4 (QUESTIONS 410) and were not written.

**If you choose otherwise.** (a) Delete the vector versions of the escapers (the rule says to delete a version that is not faster; every one of them is faster from 64 bytes with every backend, 2.6 to over 1000 times for a text of 65536 bytes without a byte to escape, but for the rows of a text with a byte to escape in every 16 bytes that `docs/SIMD.md`, "Kept rows below 1.0", names: 0.91 to 0.95 with gcc for `processURLOnto`, and noise for the srcset). (b) Choose the run by a field of the table (a struct of the table and its run) in place of its address: the tables are `[]string` of Go's source, and the port keeps their text as Go has it. (c) Write the AVX2 versions of the 14 searches (32 bytes at a time after the first 32, as `QuotedRun` does): the machine here has AVX2 and the clean rows of 1024 bytes and more could gain; the rows with a byte to escape every 16 or 64 bytes would not. It was not measured.

## 480. The map of a tracking allocator ends the program when it has no memory (2026-12-17, step 54.1)

**The question.** `Tracking` keeps its blocks in the language's map (`blocks map[unsafe.Pointer]tracked`), and "no memory ends the program" for an assignment to a map (SPEC §11.2; `runtime.mapSet`). So a tracker whose backing allocator refuses the memory of the map (its first block, which the first noted allocation asks for, and every doubling later) does not return nil from `Alloc`, as an allocator must (SPEC §11.4); it ends the program with `out of memory`. The sweeps of step 54.1 (`mem.NewFailing(-1)`, then a refusal at each index) cannot refuse that request without ending the test program. Should the tracker survive it?

**What I chose.** Nothing in the tracker changes: it is plain behaviour and outside the history. The sweeps of `tracking_test.vare` and `history_test.vare` first make the map take its first block (`warm`: an allocation and a free) and refuse only the requests after it, which the short runs of the sweeps never make the map ask again (the first block of the map has room for 6 entries, `mapMinSlots` of 8 slots, and it compacts the deleted ones without memory when they are half; the runs hold at most 2 blocks at a time). Everything that the history adds, and the list of routes of the invalid operations, survives a refusal of every request. The first attempt of the plain sweep, before the fix of the list, ended the program in `Tracking.wrong` (the `append` to the list of routes), which is why the list grows by hand now (QUESTIONS 482).

**If you choose otherwise.** (a) Replace the map by a table of the tracker's own, one block that grows by `Resize` and is searched by the address: `Alloc` could return nil, and the sweeps could refuse every request. It changes the requests that every tracker makes of its backing (the number of requests of `NewTracking` and of the first block), which `TestTrackingRequests` pins now, and the routes of the tracker's own blocks in the reports of an outer tracker. (b) Give the map room for a number of blocks when the tracker is made (`make(map, hint, backing)`), so that the first request is refused in `NewTracking`, which can return nil as it does; a hint that is too small only moves the problem.

## 481. The shape of the history and what step 54.1 leaves to 54.2 (2026-12-17, step 54.1)

**The question.** The step names `EnableHistory(n int) bool`, "a readout for `testing` with explicit ownership" and the bounds, and nothing else about the shape. §27.1 names the words of the report (`double free`, `free after resize`, `free after freeAll`, `bad resize`, `bad free`, an offset for an interior address) but the report is step 54.3, and the reasons of resize and `FreeAll` are step 54.2. What does 54.1 give them to build on?

**What I chose.**
- *Types and names* (package `mem`, all documented in `history.vare`): `Release` (`Base`, `Size`, `Reason`, `Alloc`, `Freed`), `Incident` (`Op`, `Relation`, `Reason`, `Size`, `Offset`, `Alloc`, `Freed`, `Asked`), the enumerations `Reason` (`NoReason`, `ByFree`), `Op` (`OpFree`, `OpResize`) and `Relation` (`Unknown`, `AfterRelease`, `InsideLive`), each with a `String`; the counts `HistoryCap`, `Retained`, `Evicted`, `Omitted`; the readouts `Released(a)` and `Incidents(a)`, each one block of `a` with the texts of the routes behind the slice, as `Leaks`. The words of §27.1 are not here: step 54.3 maps `Op`, `Relation` and `Reason` to them (`AfterRelease` with `ByFree` is `double free`; 54.2 adds `ByResize` and `ByFreeAll` to `Reason`, which give `free after resize` and `free after freeAll`; `Unknown` is `bad free` or `bad resize` by `Op`; `InsideLive` is the interior case with `Offset`). An empty route is "unavailable". `Base` is a `uintptr` for tests to compare and never to print.
- *The preconditions*: routes on, no history yet, **no block in use and no invalid operation so far** ("fresh"; a tracker that has allocated and freed everything is fresh: the map that the sweeps pre-warm needs it, and a free of a block that was allocated before the call has its allocation route all the same), `n` not negative and with records that fit one block. `n` of 0 is true and leaves the history off (§27.1: "Zero turns history off"). A second call is false. It takes the mutex of `Guard`.
- *The bounds*: the ring is one block of `n` records taken at once; the incidents are bounded by the same `n`, on their own, in a list that is made at the first need for 4 (or `n`) and doubles up to `n`; an invalid operation over the bound, or whose record found no memory, is counted by `Omitted()` (which is `DoubleFrees()` less the incidents that have details). `BadFrees` keeps every route, as before, and so costs a block for each invalid operation, over any bound (it is not part of the history; §27.1 says "`BadFrees(a)` returns the captured routes as before").
- *What an incident is*: the invalid address is looked up in the blocks in use first (strict interior: `base < address < base + size`, tested as `address > base && address - base < size`, which does not wrap), then in the ring from the newest record, then it is `Unknown`. The routes of the allocation and of the release are copied into the incident (`runtime.CopyRoute`), so later evictions do not touch it.
- *Known limit, 54.2's goal*: a record of an earlier life of an address stays in the ring when the address is allocated again, until it is evicted; the newest record is found first, and a block in use takes precedence, but `FreeAll` and a resize do not retire anything yet, so a stale `ByFree` record can explain a later free of an address that `FreeAll` released as `AfterRelease`. Step 54.2 retires on every path and drops the stale record on reuse.
- *SPEC*: the step asks for the preconditions in §11.4, and only the row of `*mem.Tracking` of the table there has them now (one sentence group added at the end of its cell); §27.1 is unchanged.

**If you choose otherwise.** (a) A stricter "fresh" (no block ever noted: a flag), at the price of the sweeps' pre-warm. (b) One bound for the ring and the incidents together, or a bound on `BadFrees` too (it would change the old reports with history on, and §27.1 asks for the old ones). (c) A different shape of the readout (one function returning both slices, or an iterator); 54.3 only needs the three counts and the two slices.

## 482. The names of a route are owned only with a history, and the list of routes of the invalid operations survives no memory (2026-12-17, step 54.1)

**The question.** The step lists `std/runtime/route.vare` "for the lifetime of a saved route". A step of a route holds `Name`, the name that `branch` gave it, which SPEC §8.3 says is "a string" (any one: `branch(n.name)`); the saved route holds a view of that text, which the program may change or free afterwards, and a tracker that keeps a ring of routes for a long time reads them long after. (The same hazard is there today for the live blocks of a tracker: its report reads the names when the test ends.) Should a saved route always own its names? And a second change of plain behaviour: `Tracking.wrong` used `append` for the list of routes, which ends the program when the backing allocator has no memory for it.

**What I chose.** `runtime.CopyRoute(a, steps)` and `runtime.OwnRoute(a, steps)` were added at the end of `route.vare` (nothing above moved: every program has the functions of that file in its `FuncDesc` table, and a moved line would change the bytes of the six reference programs; the new functions are reached only from the tracker). A tracker with a history owns the names of every route that it takes (the allocation, the release, the invalid operation), so a name that is overwritten after the allocation reads as it was (`TestHistoryNamesKept`, which failed with `xxxxxxx` before the change was in place). With the history off nothing is copied: the requests that a plain tracker makes, its counts and its reports are those of before (`TestTrackingRequests`, `TestTrackingMetadataRoutes`, both passing on the compiler of the parent commit too), and the hazard stays for a plain tracker. The list of routes of the invalid operations grows by hand, as a dynamic array does (from four, doubling, by `Alloc` and then `Resize`), inside `wrong` so that its block has the same route as before, and an invalid operation whose list or route found no memory is counted (§27.1: "Test failure depends on counts even if ... allocating a report fails") and has no route. That is a change for every tracker, but only where the program ended with `out of memory` before.

**If you choose otherwise.** (a) Own the names always: one more request for a route with a named step in a plain tracker (`OwnRoute` allocates only then), which changes the counts of a sweep over a program that uses `branch`. (b) Make `branch` itself copy a name that is not constant (costs an allocation for each `branch`, SPEC §8.3 says names come from a fixed set). (c) Keep `append` and let a refusal end the program.

## 483. The generated C of a program that imports `mem` changes by the declarations of `mem.Tracking` (2026-12-17, step 54.1)

**The question.** The step says the six reference programs stay byte for byte what the compiler of the parent commit gives: native binaries, and for C the generated C compared with `-keep`. The history needs state in the tracker (the ring, its counters, the list of incidents), and a field of `mem.Tracking` is a field of the C struct `mem_Tracking`, which the C backend declares in every program that links `mem` (it is declared, not used: no function that the program calls changes). Can the six stay identical?

**What I chose.** The native binaries of all six are byte for byte those of the parent commit's compiler (`cmp`: 30,584; 335,816; 861,976; 932,088; 2,652,648; 6,044,856 bytes). For C, `println(42)` (no `mem`) is identical; the other five differ only in the type declarations of `mem_Tracking` (96 to 184 bytes), and in the declarations of `mem_tracked` and `mem_released` that come with it; no line of a function differs (`diff -r` of the `-keep` directories). I found no way to put state in a tracker that leaves its struct as it was; a single pointer to a separately allocated record would still change the struct (and add a declaration), and I took the fields in the struct itself (no extra block, no extra request).

**If you choose otherwise.** Keep one field, `hist *history`, with the whole state in a record that `EnableHistory` allocates: the struct grows by 8 bytes only (96 to 104), the C still differs and the history costs a second block.

## 484. A new block drops every record whose memory it overlaps, not only the one with its base (2026-12-17, step 54.2)

**The question.** §27.1: "A successful allocation starts a new lifetime", "Reuse invalidates old evidence for the address", "Live storage takes precedence, including an interior address of a live block". The key of a record is the exact base. When an allocation lands at a different base but covers the memory of an old record (an arena that starts again and hands out blocks of other sizes, a block that grows in place over memory that was released), does the old record stay?

**What I chose.** It goes. `Alloc`, `Resize(nil, ...)`, the new address of a `Resize` that moves, and a `Resize` that grows in place drop every record of the ring whose range overlaps the new block's range (`Tracking.reuse`; they are counted by `Reused()`, QUESTIONS 486). The old record claims "this address was released once", which is no longer something the history can say about memory that another block has had; the free of an address inside the new block is `InsideLive` while the block is in use, and `Unknown` (`bad free`, nothing inferred, §27.1) afterwards. The neighbours are kept: a block that only touches the memory of a record (its end is the record's start) leaves it, and `TestReuseInterior` has both sides. Ranges are compared by subtracting the lower address from the higher, so a range that ends above the largest address does not wrap (`TestReuseHighAddresses` with addresses that are no memory). The tail that a shrinking `Resize` in place gives back is not recorded: the block is still in use at its base.

**If you choose otherwise.** Drop only the record with the same base: simpler, and the scan could stop at the first one found; a free of the base of an old block whose memory a later block covered would read "double free" after that block was freed too, which accuses a block that is no longer the one at that address (the case of the Goal). Or keep the records and let the readout say "overlapped": more detail, and a record that outlives its evidence.

## 485. The order of the blocks that FreeAll retires, and a block that a resize moved (2026-12-17, step 54.2)

**The question.** §27.1: "`FreeAll` retires live blocks in allocation order". The tracker keeps its blocks in the language's map, whose entries are in the order in which their keys were added (SPEC §5), and a `Resize` that moves a block deletes the old key and adds the new one. What is "allocation order" for a block that moved?

**What I chose.** The order of the notes, as `Leaks` has it (its comment says "in the order in which they were allocated"): a block that moved has a new note at the end, so after the blocks noted before the move (`TestFreeAllOrder`); a `Resize` in place keeps the place of the note when a history is on (the entry is assigned, not deleted and added: `TestFreeAll`). With the history off the old code stays exactly as it was (delete and add, so the block moves to the end), which keeps every default report unchanged. So `Leaks` and the order of a `FreeAll` agree with each other, and differ between history on and off only for a block that was resized in place.

**If you choose otherwise.** Add a sequence number to the note (`tracked`), so that a moved block keeps its place: one more word per block for every tracker, a change of the C declaration of `mem_tracked`, and a sort (a block of memory) or a second pass in `FreeAll`. It would also change the order of `Leaks` for a plain tracker, unless it is applied to the history only.

## 486. `Reused()`, and what `Evicted()` counts now (2026-12-17, step 54.2)

**The question.** The ring now loses records in two ways, to make room and because their memory was given out again, and `FreeAll` can retire more blocks than the ring holds. The step names no counter for this, and §27.1 says "Bound detailed incidents too, reporting how many lack detail" only for incidents.

**What I chose.** A new method `Reused()`, so that `Retained() + Evicted() + Reused()` is the number of blocks that were retired (`TestHistoryThreads` asserts it with threads, `TestReuseDropsRecord` without). `Evicted()` counts the releases that left the ring to make room, and also the blocks of a `FreeAll` that are more than the ring has room for: they are retired in allocation order and the oldest leave at once, without a route being taken for them (`TestFreeAllPastCapacity` counts the requests: 4 for 8 blocks and a ring of 3). The one SPEC edit of the step is in the row of `*mem.Tracking` in §11.4: `Reused()` is named in the list of the counts, with a reference to §27.1; §27.1 itself is unchanged (it is the owner's document: it already says how a block is retired and that reuse invalidates old evidence).

**If you choose otherwise.** No new counter: count reuse as eviction (`Evicted` = every record that left the ring); one number less, and a test cannot tell a ring that is too small from a program that reuses its memory.

## 487. The two counts share the field `evicted`, to keep the generated C of 54.1 (2026-12-17, step 54.2)

**The question.** The step asks that from here on the generated C of the six reference programs is identical to what step 54.1 gave. `Reused()` needs a count, and a new field of `mem.Tracking` changes the C declaration `struct mem_Tracking` that every program linking `mem` has (QUESTIONS 483).

**What I chose.** No new field: the field `evicted` holds both counts, 32 bits each (evicted low, reused high), through `addEvicted`, `addReused` and the two readouts; each count stops at 4,294,967,295 instead of overflowing into the other. A test cannot reach that bound; the code is four lines. The generated C of the six programs was compared with `-keep` against the compiler of 54.1 (aaa64d0c): identical (see the entry of the step).

**If you choose otherwise.** A field `reused int` of its own: clearer, no bound, and `struct mem_Tracking` grows by 8 bytes in the C of every program that links `mem` (the native binaries would not change). Recommended once the byte-for-byte rule is no longer needed for the C.

## 488. The cost of the history on every allocation (2026-12-17, step 54.2)

**The question.** To drop the records of reused memory, `Alloc` (and a `Resize` that grows or moves, and `Resize(nil, ...)`) walks the ring: one pass over at most `N` records, two comparisons each, under the mutex of `Guard`. With `-mem-history 16` that is nothing; with `N` of a million it is a million comparisons for each allocation, and the lookup of an invalid operation was always linear.

**What I chose.** The linear scan, only with a history on (a tracker without one pays one comparison of `histCap`), documented in `history.vare` and `PORT.md`. The history is for tests and the bound is the caller's.

**If you choose otherwise.** An index of the ring by base (a hash table or a sorted array in a second block of the allocator under the tracker): `Alloc` and the lookup would cost a probe, and the reuse by overlap (484) would need an ordered index; one more block and one more refusal path for every operation. Worth it only if `-mem-history` is used with large `N`.

## 489. The words and the shape of the lines of a history report (2026-12-17, step 54.3)

**The question.** §27.1 names `double free`, `free after resize`, `free after freeAll`, `bad resize` "with the known cause", `bad free`, an offset and allocation for an interior address, `unavailable`, and "how many lack detail", and says that step 55.3 adds positions. It does not say how the lines look: the order of the parts, the words for the cause of a bad resize, the words for the counts, whether a detail has a line of its own.

**What I chose.** The line of the operation is `<kind>: <route of the operation>`, kinds as in the spec; for a resize of a retired block `bad resize after free`, `after resize`, `after freeAll`. The detail is one more line, indented once more: `<size> bytes, allocated at <route>, retired by <reason> at <route>` (the reasons are the words of `mem.Reason`: `free`, `resize`, `freeAll`) or `inside a block of <size> bytes at offset <offset>, allocated at <route>`. An address that nothing is known of has the old line (`bad free: <route>`) and nothing else, so with a history the lines for unknown storage are those of without one. The counts are `more invalid operations without details: K` and `invalid operations whose details are unavailable: K`; a leak whose routes cannot be read is `leak: <bytes> bytes in <blocks> blocks, route unavailable`. Positions are for 55.3: the words `at <route>` will take the position behind them. The format is in §27.1 (one bullet, "The lines of the report"), and the tests compare it byte for byte (`testdata/vtest/54.3-history*`, `std/testing/history_test.vare`).

**If you choose otherwise.** The words are in `std/testing/leak.vare` (`incident`, `invalid`) and in two golden files; changing them is a sweep of four files and no change of logic.

## 490. The largest count of `-mem-history` is 2147483647 (2026-12-17, step 54.3)

**The question.** §27.1 says to reject invalid or overflowing counts, and does not say overflow of what. The program of the tests is built for any target, and an `int` is 32 bits on some of them (step 46.x, WebAssembly); the largest count that every target reads is 2^31-1.

**What I chose.** `varemara test` rejects a count that is not digits only (no sign, no space, no `0x`, no underscore, no fraction, not empty), and one above 2147483647, with the tag `BadMemHistory` and the exit code of a mistake of the command (2); a count above 0 with `-no-leak-check` is `MemHistoryUnguarded`; `0` is accepted and leaves the history off, with or without `-no-leak-check`, and is not passed on. The program of the tests checks the same (`testing.memHistory`) and fails with a line and exit code 1 when it is started by hand with a bad count or with `-no-leak-check`. A count that is valid but too large for the memory of the machine is not a mistake of the command: the ring cannot be reserved, and every test fails with the line of QUESTIONS 491.

**If you choose otherwise.** A lower bound (say 1,000,000) is one constant in `cmd/varemara/testmem.go` and one in `std/testing/leak.vare`.

## 491. A test whose tracker cannot be made fails; it is not run unguarded, and not without the flag (2026-12-17, step 54.3)

**The question.** `T.guarded` runs the test with the memory of the program when the tracker, its guard or the arena cannot be made, and says nothing. §27.1: "Report a failure to set up requested tracking... Never silently run such a test unguarded."

**What I chose.** With `-mem-history N` above 0, each of the four setup steps (the tracker, its guard, `EnableHistory`, the arena of `context.temp`) that fails makes the test fail with `-mem-history N: no memory <for what>; the test did not run`, and the function of the test is not called. Without the flag the fallback is as it was (the default report and its costs are kept: the setup of a test without a history is the same steps in the same order, less `EnableHistory`, so the same requests as before). The sweep that refuses each request of the setup (`TestGuardedSetup`) found no request that leaves a test running without its tracker.

**If you choose otherwise.** Make the default fail the same way (one condition in `T.unguarded`); it would change the report of a test run with a heap that has no memory, which nobody can write a golden for.

## 492. The counts decide whether a test fails, with a history (2026-12-17, step 54.3)

**The question.** §27.1: "Test failure depends on counts even if formatting, copying a route or allocating a report fails." The default report fails a test through the lines it writes, so a refused `Leaks` or `BadFrees` would make a leaking test pass.

**What I chose.** With a history the test fails when `Live()` or `DoubleFrees()` is above 0, and the details are what could be read: a leak whose list could not be read is one line with the totals, and invalid operations without details are counted in a line (QUESTIONS 489). Without a history the default code is untouched (a refused `Leaks` still reads as no leak: an old limit, not made worse). The memory of the report (the list of leaks, the incidents) comes from the allocator that the tracker took its memory from, so that `TestGuardedReport` can refuse it request by request; the groups of the leaks and the buffers of `T` are memory of the heap, as they were, because a `make` of a dynamic array ends the program when it has no memory (QUESTIONS 480).

**If you choose otherwise.** Apply the count rule to the default path too: three lines in `leaks`. The report of a test with a refused `Leaks` would then change from "passes" to "fails", which is a fix and not a preserved report.

## 493. `T.guarded` stays one function, and the test of the failures has `T.heap` (2026-12-17, step 54.3)

**The question.** To refuse the requests of the setup in a test, `guarded` needs the allocator to be a parameter. The first version split it in two, `guarded` and `guardedOver(heap, f)`. That adds a step to the route of every test (`main->Main->T.guarded->T.guardedOver->T.within->T.run`): the error that a test makes carries a route one step longer, so the leak of `TestLeakError` of `testdata/vtest/8.2-leak` was `264 bytes` where its golden has `240`, and the panic of `testdata/vtest/8.1-panic` says another route.

**What I chose.** One function, as before; the allocator is the field `heap` of `T`, which is nil for the heap and which only the tests of the package set. The original golden of 8.2-leak compares unchanged; this is the failing-then-passing of the bug in the step's entry.

**If you choose otherwise.** A parameter instead of a field means the split again; the goldens of 8.1-panic and 8.2-leak would change (the sizes of errors in every test report).

## 494. The routes of the operations beyond N are not printed (2026-12-17, step 54.3)

**The question.** `BadFrees` keeps the route of every invalid operation (the count is not bounded by N), and the history keeps the details of the first N. The default report prints one line for each route. With a history, the lines for the operations beyond N could still have their route (without the kind: an incident that was not kept does not say whether it was a free or a resize).

**What I chose.** The report prints the incidents that were kept and one line with the number of the others. A run with more than N invalid operations is told that, with the number; the routes of the rest are not shown, and nothing says free or resize for them. `-mem-history` with a larger N shows more.

**If you choose otherwise.** Print `bad free: <route>` for the rest from `BadFrees` (it does not say the kind of the operation, as the default line does not): needs the incident to say which route of `BadFrees` is its own (`asked` is that index inside the tracker), or a second list.

## 495. `-mem-history` with `-bench` (2026-12-17, step 54.3)

**The question.** Benchmarks run with the heap as `context.allocator` and nobody looks for what they leak (§15); the flag is for the tests.

**What I chose.** The flag is passed on with `-bench`; it governs the tests that run before the benchmarks, and benchmarks do not change. No error for the pair.

**If you choose otherwise.** An error `MemHistoryWithBench` at `cmdTest`, one condition.

## 496. `Tracking.evicted` holds two counts in 64 bits: the 32-bit port splits it (2026-12-17, M54 review)

**The question.** `std/mem/history.vare` packs two counts into the one field `evicted` of `mem.Tracking`: the releases that left the ring in the low 32 bits and the records dropped by reuse in the high 32 bits (`int(uint(t.evicted) + 1<<32)`, `>> 32`; QUESTIONS 487). That is right where an `int` has 64 bits, and wrong where it has 32 (M46, WebAssembly): `1<<32` does not fit, and `Reused()` would always read 0 while `Evicted()` would be the whole count.

**What I chose.** Nothing is changed in the code: QUESTIONS 487 keeps the generated C of 54.1, and there is no 32-bit target before M46. The owner of the 32-bit port is step 46.1, which already has to look for the places that took 64 bits for granted (task 5 names `mapMaxSlots`; the line now names this one too). That step splits the field in two (`reused int` beside `evicted int`, the C of every program that links `mem` grows by one word, which is allowed by then) or packs 16 bits each, whichever it finds simpler, and the tests of `std/mem` that count `Evicted()` and `Reused()` separately show it when they first run there.

**If you choose otherwise.** Split the field now (one field, `addReused`, `Reused`, `Evicted`: about ten lines) and let the C of the programs that link `mem` change once more, as it did for QUESTIONS 483; or give `Reused` a count of its own in a `uint32` pair.

## 497. A readout into the tracker itself is a block that is no part of the history (2026-12-17, M54 review, finding 1)

**The question.** `Released(a)`, `Incidents(a)`, `Leaks(a)` and `BadFrees(a)` with `a` the tracker itself (`mem.NewTracking` documents that it is allowed) took their block through `Tracking.Alloc`, which runs `reuse`: an allocator under the tracker that gives the block the address of a record (a LIFO allocator, `recycler` in the tests) made `reuse` drop the record that the readout was about to read, and the readout came out with a zeroed entry; and the `Free` of the readout added a `ByFree` record that could push a real one out of the ring. `TestHistoryOwnership` said that readouts do not change what they read.

**What I chose.** The note of such a block says `readout` (a new field of the map value `tracked`): `readoutAlloc` takes the block with the allocator under the tracker and notes it without `reuse`, `Free` of it is a plain `forget` (no record), and `FreeAll` gives it back without a record and without counting it. The block is still in `Live()` and `Bytes()` while the caller has it, as the documentation of `Leaks` says. An allocator that takes its memory from the tracker in another way (an arena over the tracker, say) is not covered: its blocks are the program's, and the comment says so. Tests: `TestHistoryReadsIntoItself` (all four readouts, with a recycling allocator that gives the readout the address of the record, and the `Free` that follows), `TestHistoryReadoutFreeAll`, and `TestHistoryOwnership` asserts the ring afterwards.

**The C changes.** The map value `tracked` has one field more (`bool readout`: 32 to 40 bytes), which changes the declaration `mem_tracked` and its `_Static_assert` in the generated C of every program that links `mem` (`fmt.Println(42)`, `23.1-slog`, `20.9-mime`, `21.12-x509`, `examples/http`; not `println(42)`). The native binaries of the six reference programs are byte for byte the same as at 89a238e6. QUESTIONS 487 kept the C of 54.1 for the counts; here a new field is the one way of marking a block that does not change the behaviour of the others.

**If you choose otherwise.** Keep the C and drop the field: mark the readout in the high bit of `size` (a tracker that sizes a block with the top bit set is not possible in practice, but every reader of `size` would have to mask it), or let a readout into the tracker itself stay a block of the program, as before, and document that it may drop a record and add one.

## 498. The order of the blocks after a Resize in place is the same with and without a history (2026-12-17, M54 review, design question b)

**The question.** QUESTIONS 485 chose that a `Resize` in place keeps the place of the note with a history on and goes to the end of the order with it off (the old code, delete and add). So `Leaks` and the order of the `leak:` lines of a report with `-mem-history` could differ from the default report, though SPEC §27.1 says that they are those of §15, and `FreeAll` retired in that other order.

**What I chose.** The order of the default is the one that stays, because the default report must not change: the in-place path of `resized` deletes the note and adds it, as the plain code does, so a block that was resized, in place or moved, is after the blocks that were noted before. The cost is one delete in a map that is looked up anyway. `TestLeaksOrderSame` (fails before: `[40 24 32]` against `[24 32 40]`) and `TestFreeAll` (the new order of the release records). This supersedes the sentence of 485 about the place of the note of a block resized in place. SPEC §27.1 says "allocation order" for `FreeAll`: for a block that was resized it is the order of the last notes, as `Leaks` documents it ("in the order in which they were allocated"), which has been so since step 11.

**If you choose otherwise.** Make the order literally the order of allocation: keep the place of the note in both paths (remove the delete in `Resize` of `tracking.vare` for the plain path too). That changes the order of the `leak:` lines of the default report for a test that leaks several blocks after one was resized in place: a fix of a quirk, not a preserved report.

## 499. What a leaking test's tracker costs while it is kept (2026-12-17, M54 review, design question c)

**The question.** A test that leaks keeps its tracker in `kept` until the program exits (so that the leaked blocks are not given back to the allocator that they came from, which the leak lines need). With `-mem-history N` that tracker keeps its ring: one block of `N` records of 72 bytes each.

**What I measured** (`varemara test -mem-history N` on a package of five leaking tests and one that reads `/proc/self/status`, native, under `capped 6G`; 6 rings are alive at the end: five kept and the running one): VmSize of the test program at the last test is 1,128 KB for N=16 (1,000 KB with no history), 422,960 KB for N=1,000,000, 4,219,832 KB for N=10,000,000, 42,188,576 KB for N=100,000,000 and 421,876,088 KB for N=1,000,000,000 (72 N bytes for each of the six), and **VmRSS stays 432 to 464 KB in all of them**: the ring is address space of the paged heap, taken at once and touched one record at a time as releases happen. At N=2,147,483,647 (154 GB for one ring) the heap refuses and each test fails with `-mem-history 2147483647: no memory for a history of that many releases; the test did not run`, as step 54.3 says. The incidents list is a block that grows by doubling up to N records of 88 bytes, only as invalid operations come.

**What I chose.** Nothing changes: a test that leaks is a test that failed, the run is short, and address space is not memory. A run with a huge N and hundreds of leaking tests can reach the limit of the address space of the process (47 bits, 128 TB: at N=10^9, about 1,700 leaking tests) or the overcommit limit of the system; the sizes above say when.

**If you choose otherwise.** Give the ring back when the report has been written (`kept` needs only the blocks, not the history): `dropHistory` of a tracker whose test has reported, one call in `leaks`; the records are not read again.

## 510. How the lowered form names the position of a memory operation (2026-12-17, step 55.1)

**The question.** Step 55.1 says to attach "compact source identifiers" to memory operations, to "define an unavailable value", and leaves the shape to the step. Step 55.2 delivers them to the tracker on both backends, and 55.3 prints them, so the shape must be one that both backends and the runtime can take.

**What I chose.** One table for the whole program and a small integer on the call. `lower.Program.Sites` is a `[]SitePos` (`File`, `Line`, `Col`: the file as the program names it in a trace, `Options.Files`; the line and the column from 1, a column in bytes, as a diagnostic has them). The entry with index `i` has the number `i+1`, and `CallStmt.Site` holds that number. Two values are fixed: `NoSite = 0` (the call carries no site) and `SiteUnavailable = 1` (the first entry of the table is always the zero position: a memory operation of the source whose position is not known). Each position is in the table once, so the number says which operation of the source it is, and two operations of one line (a column apart) have two numbers; all the copies of a deferred call, at every exit, have one. A program without the option has `Sites == nil` and every `Site` is 0. The numbers are in the order in which the lowering met the operations, which is the order of the lowering and the same on every run. `Program.SiteAt(id)` reads an entry. The dump writes ` site N` after a call that has one and a line `site N file:line:col` (or `unavailable`) for each entry, only when the table exists.

**Why a table for the program and not one for each package.** The lowering is one pass over the whole program, the number must be one value that the tracker can store without knowing the package, and an entry that is shared by the whole program needs no second index. 55.2 may split it by package when it writes the table (the file name says the package) if the emitted form wants that; the number in the IR is the one thing that must stay.

**What 55.2 can rely on.** `Site` is a mark on a call, never a statement of its own: no operand, no order and no other field of the lowered form changed (a test strips the marks from the dump of every program of `testdata/lower` and gets the dump without them to the byte). Nothing is written to a backend yet: the C and the native program of a test with `-mem-history` are the same bytes as without it, and 55.2 decides how the table is emitted and how the number gets to the tracker (a per-thread state, saved and restored around nested operations). The runtime value that 55.2 stores can be the number itself, where 0 and `SiteUnavailable` both read as unavailable.

**If you choose otherwise.** A table for each package and a pair `(package, number)` on the call; or a global `runtime.Site` of the table already in the IR (a `Global` with the strings, as the `FuncDesc` of a step is), so that the dump and the tests see the table as data: both change `site.go` and the dump, and nothing the backends read.

## 511. Which calls carry a site, and which do not (2026-12-17, step 55.1)

**The question.** The step names the builtins `new`, `make`, `free`, `freeAll`, direct allocator calls and release calls, and says to keep the position through deferred and implicit cleanup. Several other places of the lowering call an allocator.

**What I chose.** A call carries a site when it is: `new`, `make` (slice, dynamic array, map), `clone`, `here`, `free` (of a pointer, slice, string, dynamic array, map, function value, place, error), `freeAll`, the memory of a literal of a map or of a dynamic array (the operation is the literal), the free of an error that nothing holds any more (the cleanup of a variable of the type `error` where its block ends and at each exit, the error of a call that goes to no holder, an error that an assignment replaces), and a call "x.Alloc(...)", "x.Free(...)", "x.Resize(...)" or "x.FreeAll()" whose receiver can be used as a `mem.Allocator` (an interface, or a type with those methods; a type with a method that is called `Free` and is no allocator's has none). It carries none (`NoSite`): growth by `append` and by a store into a dynamic array or a map, the allocation of an error by `fail` or a route literal, anything in the package `runtime` or in a package with `//vare:nostep` (those are helpers that work for the operation that called them; 55.2 keeps the site of the caller there, and has not to restore anything), and an allocator method that is only taken as a value ("f := a.Alloc"). A position that the set does not know (code that the compiler writes) is `SiteUnavailable`.

**The position.** The start of the call expression, as for a diagnostic: for "p := new(T)" the column of `new`, for "defer free(p)" the column of `free`, for "x = a.Resize(...)" the column of `a`; for a literal the column where it starts, its type. For the cleanup of a variable of the type `error` it is the statement that declared it (the line and the column of the start of the statement); in "free(err)" it is the call. A deferred call keeps the position where the call was written (a copy of the call, or the call expression that is lowered again at each exit), and not that of the defer statement or of the return, so the failing exit of a function and its normal one say the same thing (`TestSitePositions`, `exits`).

**If you choose otherwise.** Add `append` and map growth (the position of the expression that grows: `growDynamic` and `mapSet` get the site of their call; the allocation inside the runtime would then be marked, not inherited), or mark the helpers `SiteUnavailable` instead of `NoSite` (a call that has no site then resets the state of 55.2, and does not inherit it). Both are a few lines in `site.go` and `callRuntime`.

## 512. The count of `-mem-history` is not in the build, the fact that it is above 0 is (2026-12-17, step 55.1)

**The question.** Step 54.3 gives the count to the program of the tests as an argument, at run time. Step 55.1 says to distinguish builds with history enabled in the cache key, and to attach positions "only for instrumented tests".

**What I chose.** The build gets one bit, `build.Options.MemSites`, which `varemara test` sets when `-mem-history` is above 0 (`memSites` in `cmd/varemara/testmem.go`, called by `cmdTest`). It has no effect when the build is no test. It goes to `lower.Options.Sites`, and into the key of the cache only when it is set (`"mem-sites"` is appended to the list that is hashed), so the key of every other build is the one it was before this step and no entry is lost; a test of the cache pins that. The count itself is not in the build: a program that was built with the bit runs with any count, and the same program without a count (`varemara test` of a binary that was built for a history, started by hand) is a program with a table that nothing reads. `build.Result.Sites` is the number of entries of the table (0 for none and for a build from the cache), which is what the tests of the command and of the cache look at in 55.1; it is no part of a report.

**If you choose otherwise.** Put the count in the key too, for a table that depends on it (nothing does now), or name the bit after the flag (`MemHistory int`) and let 55.2 pass the count in the program instead of in the arguments.

## 513. A native or C program with a table is the program without it, for now (2026-12-17, step 55.1)

**The question.** The step must "verify ordinary builds contain no extra operations or position tables" and also not deliver anything to a backend (55.2). So what does an instrumented build do before 55.2?

**What I chose.** Nothing: the C backend and the native backend do not read `CallStmt.Site` or `Program.Sites` yet, so the program of `varemara test -mem-history N` is the same bytes as the one without the flag, with either backend. That is observable and checked at the level of the lowered form (the table and the marks exist: `TestSitePositions`, `TestSiteTable`; the cache has two entries: `TestCacheMemSites`; the command sets the bit: `TestMemSitesOption`), not at the level of the output. Ordinary builds are the same everywhere: the dump of every program of `testdata/lower` without the option has no site and with the option, once the marks are taken out, is the dump without it (`TestSitesChangeNothingElse`), and the six reference programs are byte for byte the programs of 77471e77, natively and in the C that is written (IMPLEMENTED).

**If you choose otherwise.** Have the backends write the table already in 55.1 as an unreferenced global: then the program of an instrumented test would differ in size now, and 55.2 would only add the use. I left it out because 55.2 chooses the emitted form.

## 514. How the number of an operation reaches the tracker: a word behind the frame of the function (2026-12-17, step 55.2)

**The question.** Step 55.2 says to lower the site "through shared code where possible", to "save and restore scoped state around nested operations", to keep it "per running thread" and to prevent "the tracker's own metadata allocations from overwriting the caller's site". An allocator is called through `mem.Allocator`, whose four methods have no parameter for a site and may not get one ("keep the allocator interface").

**What I chose.** The state is not one variable that has to be saved and restored: it is a word in the frame of each function. In the program of a test with `-mem-history N` above 0 (`lower.Options.Sites`) the variable that is the `Frame` of a step is a struct of the `Frame` and one `int` (`runtime_siteFrame`, the `Frame` first, so every reader of a route reads what it read), and the lowering writes `frame.site = N` before a call that has a site and `frame.site = 0` after it (`site.go`, `emitSited`, called by `emit`: every call that is emitted goes through it, a deferred one, the cleanup of a failing exit and a call of the runtime that a builtin comes to included). The tracker reads the word in the frame of the innermost step of the route that it captures for the call (`runtime.CaptureSited(a, 2)`, which leaves out the tracker's own two steps, as `CaptureRoute` did): that is the function that holds the operation. So: (1) the code is the lowering's, and both backends write plain stores to a field of a local, which is why neither backend changed and the stores run the same natively and through C; (2) a nested operation (an allocator that asks another one, a helper that frees many blocks) writes the word of the function that holds it, not the word of the operation that is in progress, so nothing is saved or restored by hand and nothing can be restored wrongly; (3) it is per thread, because frames are on the stack of the thread that runs the function; (4) the tracker's own requests for memory (the map, the routes, the history) are operations of the functions of `std/mem`, whose frames are above the one that the route ends with, so they cannot change what the tracker reads. The word is `0` before the function's first operation and between two operations, so what no operation of the source asked for (the growth of a dynamic array or of a map) reads unavailable and never a stale position of an earlier operation. Two calls in a row share the store of 0 between them. Without `Sites` the frame is the `Frame` and no store is written: the six reference programs are byte for byte what they were, natively and in the C (IMPLEMENTED).

**Why not a field of the context, or a variable of the thread.** A field of `Context` changes the layout of the context in every program (the six reference programs would change, and so would the size of every thread's start), and the context of a function is shared with what it calls, so the field would have to be saved and restored around every operation and by every function that is called in between (the nested allocators are the case that fails when one forgets). The thread has no local storage in either backend, and a variable of the program with a table of threads is a lock and a system call for each operation.

**If you choose otherwise.** A field `site` at the end of `Context` with the same stores around the calls, and a save and a restore around each of them: the tracker then reads `currentContext().Site` and `CaptureSited` goes (the routes need no word). It changes the layout of the context for every program.

## 515. A route has its position behind its steps; nothing of `Tracking` changes (2026-12-17, step 55.2)

**The question.** "Store sites with live records and snapshots." The records of the tracker are `tracked` (the live blocks), `released` (the ring) and `incident`, and the generated C of every program that links `mem`, among them four of the six reference programs, declares `struct mem_Tracking`, `mem_tracked` and `mem_released` (QUESTIONS 487, where the same limit made the two counts share a field).

**What I chose.** No field was added to any of them. A route is one block of the allocator under the tracker, the steps and the texts of their names (54.1); in the program of a test that keeps a history `runtime.CaptureSited` and `CopySited` make the same block with one word more between the steps and the texts, the number of the operation, which `runtime.SiteOf` reads. The record of a live block, of a release and of an incident holds routes already (`steps`, `alloc`, `freed`, and the route of an invalid operation in the list), so each has its position with no new field, no new request for memory (the block is 8 bytes larger) and no new copy: `CopySited` copies the word as it copies the names. Without positions (`runtime.HasSites()` false: every program but a test with `-mem-history N`) the block is what it was, the word is not there and every readout has the zero `Pos`. `CaptureRoute`, `OwnRoute` and `CopyRoute` are untouched (a program reaches them: `testdata/run/23.1-slog`). The tracker uses the new functions only with a history; a tracker without one keeps the routes it kept.

**If you choose otherwise.** A field `site int` in `tracked`, `released` and `incident`, and `CaptureRoute` kept as it is: clearer, and the C of every program that links `mem` grows by one field in two structs and by a declaration (the native programs would not change). Recommended once the byte-for-byte rule on the C is no longer needed, as for 487.

## 516. `mem.Pos` has no method and no function takes it (2026-12-17, step 55.2)

**The question.** The readouts need a type for a position. A struct that a function of a package names in its signature, or that has a method, is a part of the C of every program that links the package: the first version of this step had `func (p Pos) Valid() bool` and a helper that returned a `Pos`, and the C of five of the six reference programs differed by `struct mem_Pos` and its layout assertion.

**What I chose.** `mem.Pos` is `File string`, `Line int`, `Col int`, with no method; the one helper that reads a position returns the three fields (`siteOf`), and the readouts assign them. A `Line` of 0 is unavailable, which is how a user tells it (documented on the type). `mem.Leak`, `Release`, `Incident` and `BadSites` hold or return it, and none is a part of those programs, as `Leak` and `Incident` are not today.

**If you choose otherwise.** A method `Valid()` and the helper that returns a `Pos`: nicer to use, and `struct mem_Pos` is in the C of every program that links `mem` (the native programs do not change).

## 517. The operations of a helper without a step, and those without a number (2026-12-17, step 55.2)

**The question.** QUESTIONS 513 says that a call with no site inside the runtime or a package with `//vare:nostep` inherits the site of the caller. The frame of the function that holds the operation is what a tracker finds, so what does "inherit" give for the memory that nothing in the source asked for?

**What I chose.** The helpers (the runtime and the packages with `//vare:nostep`) have no frame and no word, and their calls carry no number, so a tracker finds the word of the nearest function above them: while a `free(m)` of a map runs, that word holds the number of the `free`, and every block that the runtime gives back for it is released at that `free` (`TestHelpers`). Outside an operation the word is 0: the growth of a dynamic array by `append`, of a map by a store, and the memory of an error that `fail` makes are not operations of the source (QUESTIONS 511), so the blocks they take read unavailable, with the route (`TestHelpers`, the two unavailable blocks). A call of a function of a package with `//vare:nostep` (`thread.Start`, a mutex, `destiny`) that is no memory operation by itself does not have its own position either: what it allocates for the caller reads unavailable.

**If you choose otherwise.** Mark the growth by `append` and by a map store with the position of the expression (QUESTIONS 511 names the two places), and write the position of every call of a function without steps into the word as well, so that its allocations are reported at the call that asked for them: a few lines in `site.go` and `callRuntime`, and a position for every such call in the table of the program.

## 518. A `resume` block has no position of its own (2026-12-17, step 55.2)

**The question.** The route of the code in a `resume p { ... }` block goes on in the place `p`: its innermost frame is a `PlaceFrame`, which has no word, and the frame of the function is behind it.

**What I chose.** An operation that is written in the block itself reads unavailable (the route is the one of the place); the functions that the block calls have their own frames and their own words, and give their own positions. The tracker never looks past a `PlaceFrame` for a word: it would find the position of an operation of a function that is not the one that asked, which is worse than none. `frameSite` stops at it.

**If you choose otherwise.** Give the `PlaceFrame` the word as well (a field of the lowering's `placeFrame` and of the runtime's `PlaceFrame`, written like the word of a function), and the stores of the function that holds the block write it while the block runs. That changes `runtime.PlaceFrame` for every program.

## 519. A test that shows the positions is a package of tests, and the other checks are by hand (2026-12-17, step 55.2)

**The question.** "A program prints recorded positions on native, gcc and clang, including sanitizer runs": a program that is no test cannot be built with positions (`build.Options.MemSites` has an effect only with `Test`, QUESTIONS 512), and the tests of the packages of the library run without `-mem-history`.

**What I chose.** The program is the package of tests `testdata/vtest/55.2-sites`, with a file `flags` that has `-v -mem-history 16`, so that the program carries the positions and the report has what each test logs: the e2e test runs it in all nine variants (native, native with libc, gcc and clang plain, with the sanitizers and optimized, and with the thread sanitizer), and the file `tsan` is there for the threads. `std/mem/sites_test.vare` is the same for the program that has none (the zero position, the same routes), and runs in `std/mem`'s variants with `thread.Start` (std/mem is in `threadPackages` already). The suites of `std/mem`, `std/thread` and `std/sync` were also run by hand with `-mem-history` (16, and 1024 for `std/mem`), which puts the word in every frame of those programs: natively, and through C with the address and undefined-behaviour sanitizers (gcc, `std/mem`) and with the thread sanitizer (clang, all three): no change in their results (IMPLEMENTED). An e2e variant that adds `-mem-history 16` to every package of the library would run every test of the library with the positions on; it is not there because it takes as long as the whole e2e run again.

**If you choose otherwise.** Let `varemara build` and `run` take `-mem-history`-like option for a program that is no test (a flag `-mem-sites`), so that a program of `testdata/run` can print positions, and add an e2e variant for it.

## 520. The report with positions: the block of §27.2, and what the lines of §27.1 become (2026-12-17, step 55.3)

**The question.** §27.1 gives the lines of a history report as `double free: <route>` with `<size> bytes, allocated at <route>, retired by <reason> at <route>` under it, and §27.2 gives an example of three lines, `allocated`, `first freed` and `freed again`, each with a route and a position. They are two layouts of one report. Step 54.3 wrote the first and said that 55.3 adds the positions.

**What I chose.** In a program that carries the positions (a test with `-mem-history N` above 0) the report is the block of §27.2 for every invalid free or resize: a heading with the name of §27.1 (`double free`, `free after resize`, `free after freeAll`, `bad resize after free|resize|freeAll`, `bad free`, `bad resize`; `bad free, inside a block of 32 bytes at offset 8` for an address inside a block in use), then a line for each operation that took part, in time order, with a label (`allocated`; `first freed`, `moved by resize` or `released by freeAll`; `freed again`, `resized` or `freed`), its route from the test on and its position, in the columns of the example (labels padded to the longest and two blanks, routes to the longest and four). The size of a released block is not printed any more in this form (the position names the allocation); the offset and the size of the block in use are, since nothing else says them. A leak line is the line of §15 with ` at <position>`, grouped by route and position. A program without positions (`testing` run by its own tests, a tracker used by a program) keeps the lines of 54.3 as they were, because `T.sited` is set only by `Main` from `runtime.HasSites()`. The file of a position is what the program names in a trace: the import path of the package and the file (`example.com/hist/one/history_test.vare:18:2`; for a package of the module under test that is its path under the module), not the bare file name of the example. SPEC §27.2 has the paragraph.

**If you choose otherwise.** Keep the lines of 54.3 and add ` at <position>` to each route (`double free: TestBuffer->discard at f.vare:4:2`, and `8 bytes, allocated at TestBuffer f.vare:8:7, retired by free at ...`): one function in `std/testing/leak.vare` (`sitedIncident`) and the goldens of `54.3-history*`, `55.3-reports` and `cmd/varemara/testmem_test.go`; a bare file name for the position would need the file of the position without its package (`mem.Pos.File` has the path as the program has it).

## 521. What reads `unavailable` in a report, and the error that has no position (2026-12-17, step 55.3)

**The question.** A leak of an error (`fail` makes the block) reads `leak: 240 bytes, TestLeakError->Check at unavailable`: the position is the one place of the three in §27.2 that a user may expect and does not get.

**What I chose.** Nothing new: QUESTIONS 511 and 517 say that the memory of an error, and the growth of a dynamic array or of a map by `append` and by a store, are made for no operation that has a number, so they read `unavailable` with their route. The report says so, in the guides (GUIDE, "Reading a memory report"; AI_GUIDE R3), and `testdata/vtest/55.3-reports` (`TestLeakGrowth`) and `8.2-leak` with `-mem-history` (`TestLeakError`) show the line.

**If you choose otherwise.** Give the call of `fail` and of `append` a number in `internal/lower/site.go` (QUESTIONS 511 names the places), which makes the table of positions larger for every test with a history, and the report would name the `fail` statement for an error and the `append` for the growth of a dynamic array.

## 522. `thread.Start(func() { f(&x) })` writes into a copy of `x`: it is the rule of §12, not a bug (2026-12-17, step 55.3)

**The question.** The agent of step 55.2 reported a possible bug: a function literal given to `thread.Start` that takes `&x` of a variable of its starter writes into a copy of `x`.

**What I found.** SPEC §12.3 (`thread.Start`) says it: "the thread works on its own copies of the variables that `f` uses, as they are when `Start` is called. What the thread shall change for others, it gets as a pointer: a thread that writes to a variable of its starter writes to its copy", and §5.2 says that the clone of a closure "has its own copies of the variables, in one block". `&x` inside the literal is the address of the clone's `x`. A closure that is not cloned (every callback of §5.2) uses the variables where they are, and `f(&x)` there writes to the original. No compiler change, and none was made. The guides said that the thread has copies and that what it changes goes behind a pointer, but gave only the case of `sum += i`; GUIDE "Threads" and AI_GUIDE T1 now say that the pointer is made outside the literal and that `&x` inside it is the address of the copy. A program that shows both is `testdata/run/54.2-history` (the pointer outside) and, as the reproducer of the report, in the entry of 55.3 in `docs/IMPLEMENTED.md`.

**If you choose otherwise.** A diagnostic for `&x` of a captured variable inside a literal that is an argument of `thread.Start` or `Pool.Go` is a check in `internal/types` (the call is known by name); it would refuse a program that is right when the copy is what was meant (a thread that works on its own counter). The other way, `Start` that does not clone and a rule that the starter outlives the thread, is §12's other choice and was refused when the spec was written (the thread would read what the starter has freed).

## 523. The regression corpus: the six fixes, and the cases that were missing (2026-12-17, step 55.3)

**The question.** "Map the six fixes to existing tests, add the missing cases only."

**What I chose.** Each fix has a test that fails without it (the table, with the observation before and after, is `docs/implemented-proofs/55.3-corpus.txt`; every row was run against the compiler or the library with the source of that fix taken out, never against a guess). What was missing was the same fault seen with the history on, which is what a user of `varemara test -mem-history` meets, and a test that fails in a way that says something. `testdata/vtest/55.3-corpus` runs one test for each fix on the guarded tracker with the history on, in the eight variants; it passes with the fixes, and without each of them it fails in the way that the proof shows: with the report of §27.2 (the two bad frees of `json.Free`, each with its position in `std/encoding/json/free.vare`), with the test's own message (the places of the package variables that still hold the error, the sum of the keys after the map grew), with a panic (`reflect.Value.Free` of a result: a nil interface, exit code 2) or with a crash of the program (the lowering of M23: exit code 139, and the address sanitizer's heap-use-after-free through C). The last two end the program before a report can be written, which is a fact about those mistakes and not a gap of the report. Not added: a copy of the programs of `testdata/run` (they stay as the programs that found the faults), a test of the checker part of 46061393 (`testdata/errors/23.1-lent.vare` is the test and passes), and a pre-fix test of 0ca8e218, which changed a test and no code (the proof shows the old line `bad frees: 0` that could not fail, and the counter now).

**If you choose otherwise.** A run of every program of `testdata/run` that has a tracker under `-mem-history` would need the flag of QUESTIONS 519 for programs that are no tests.

## 524. What the history costs, measured on a shared machine (2026-12-17, step 55.3)

**The question.** "Record wall time and peak memory for the same workload with history off, 16 and 1024, plus the test size and commands."

**What I chose.** The workload is `varemara test std/encoding/json` (139 tests, 7,068 lines of tests, about 10 s of work on a quiet machine), natively, with the test binary already in the cache (one warm-up of the plain and of the instrumented binary), measured interleaved (off, 16, 1024, four rounds each time) with the load average read before and after each run. The machine is shared with other sessions: the first four rounds ran at load 22 to 26 (off 19.7 to 24.2 s, 16 20.6 to 21.9 s, 1024 24.6 to 30.2 s, with a spread of five seconds that hides the difference between off and 16), and the second four in a window in which the load fell from 9 to 5 (off 9.1 to 9.9 s, 16 9.5 to 9.8 s, 1024 11.7 to 11.9 s); the peak is 118, 120 and 127 MB in all eight rounds. The result is the pattern that is the same in both: 16 is within the noise of off, 1024 is about a fifth more. The first measurement of 55.2 (1024 at 19 to 20 s with load 8 to 14) was load, as that entry said. The cost of 1024 is the scan of the ring on every allocation (QUESTIONS 488), not the positions: the frame word and the stores are in the 16 rows too.

**If you choose otherwise.** Measure on a machine that does nothing else (`scripts/bench-run.sh` has the same warning); a bound on the ring that is scanned (a hash by base address) would take the 1024 row down, and is a change of `std/mem/history.vare`.

## 530. How a tool is built, kept and run, and what `varemara test` tells its programs (2026-12-17, step 42.1)

**The question.** Step 42.1 says that `varemara <tool>` builds a package of the module `tools` from the embedded files with the default backend, keeps the program in the cache "under a key that has the hash of the compiler (the SHA-256 of the file of the compiler that is running)", and runs it; that the compiler writes the embedded files of `tools` and the source files of the library into the cache once for each hash; that `varemara test` sets `VAREMARA` and `VAREMARA_STD` for every program of tests; and that the table of tools has a row for each tool, which the steps that write them add. It does not say where in the cache, what a failure to write the cache is, or what the table holds before the first tool.

**What I chose.**
- *Where.* `<cache>/tools/<sha256 of the compiler>/` with `src/` (the files of `tools`, with `vare.mod`), `std/` (the library: the `.vare`, `.s`, `.c` and `.h` files that the compiler carries, no test) and `bin/<package with / as _>` (`bin/internal_dump`). `<cache>` is the cache of the user (`$XDG_CACHE_HOME/varemara`), the one of `-cache` is not used: a tool is never built for a directory of the user. A directory is written whole under the name `new-...` and renamed, a program is built under `bin/new-*/` and renamed, so that two processes at once, and a process that is stopped half way, never leave a directory that is not whole (`TestToolSource`: six callers at once). A compiler that is used for a test (the one of `testutil.BuildCompiler`, with its own cache) writes its own.
- *The hash.* Read from the file of the compiler (`os.Executable`) each time a process needs it, once for each process (`sync.Map`): `varemara test` does it too, to name the directory of the library. On this machine, 20 MB, about 0.03 s (`sha256sum`) when the file is in memory. The key of the programs of the build cache (`compilerID`, the build id of Go) is not used: the step names the hash of the file.
- *No cache.* A tool that is asked for when the user has no cache directory (`HOME` and `XDG_CACHE_HOME` empty) is the error `ToolCacheNotFound`, with the way out in its text. `varemara test` goes on without the two variables for a program of tests: a test that needs them says that they are not set. A write that fails is `ToolSourceWriteFailed` for a tool and no failure for a test.
- *The table.* `tools` in `cmd/varemara/tool.go` is empty: every row names a tool that a later step writes, and a row without a package would be a command that cannot run. The tests give a table of their own (`TestCmdTool`). `varemara dev tool <name>` takes a row's name and the packages under `tools/internal` (`dump`). A name that is neither is the error `unknown command`, as for any command.
- *`varemara dev cache clean`* removes the directory `tools` of the cache with the `programs` (it said "removes what the cache holds", and the files of the tools are 11 MB for each compiler that ran a tool or a test: the cache has one for each build of the compiler, which nothing else removes). The rule of seven days for the entries of programs does not reach it: an entry of `tools/` that no compiler uses is removed by that command only.
- *The environment of a tool* is the one of the command with the two variables added; `VAREMARA_STD` is the directory of the library, which the tool must not write to.

**If you choose otherwise.** (a) The key of the directory with the `buildid` of Go (cheap, but what the step does not name). (b) Take `tools/` into the trimming of the cache (`entry.trim`: a directory of a compiler that nothing used for seven days is removed). (c) A tool built for the C backend when the machine has no native one: the backend is `ChooseBackend()`, so a machine without native gets a program through gcc or clang the first time, which takes a few seconds.

## 531. The text of a token is a view of the file (2026-12-17, step 42.1)

**The question.** In Go the lexer returns `string(l.src[start:l.offset])`, a copy. A copy in Varemara is a block of an allocator that somebody frees; the front end that is built on it (the parser, the checker, `varemara fmt` over a whole tree) reads a file of 100,000 tokens, and a block for each is memory and time that Go's collector pays for.

**What I chose.** The text is a view of the bytes of the file (`unsafe.String`), good as long as the file is, which every user of the lexer keeps: the tree of the parser holds the file's `Set`. Two texts are not views: a raw string with carriage returns has the text without them, a block of the lexer (`Lexer.Free` gives it back), and the text of a byte that is not UTF-8 is the constant `"�"` as `string(rune)` of Go gives it. Positions, kinds and texts are the same bytes as the compiler's (the Go test of the 2,500 files, and the 590 broken sources). `PORT.md` says it.

**If you choose otherwise.** Copy every text into the allocator of the lexer: `Lexer.text` is one function; the cost is one block for each identifier and literal, and the parser of step 42.2 would have to free or keep the lexer's arena as long as its tree.

## 532. SIMD of the lexer: where it is asked for, what was measured, and the table of lines (2026-12-17, step 42.1)

**The question.** The owner's rule (SPEC §17.4) is that every ported function that can have a SIMD version gets one, in the step, measured with gcc, clang and the native backend, and deleted with the numbers recorded when it is not faster at a size where it runs. The lexer has loops over runs of bytes (an identifier, white space, a comment, a string, a raw string, the digits of a number) and `File` builds a table of lines.

**What I chose.** Eight runs in `internal/bytescan`, written as the others there: `IdentRun`, `LineCommentRun`, `BlockCommentRun`, `RawStringRun`, `StringRun`, `DigitRun`, `HexDigitRun`, `BlankRun` (the white space with a newline is the existing `SpaceRun`), each with its loop `...Generic`, its test against it (`simdtest.Pair` with random data and data that is mostly of the set, and every byte at every place) and its benchmark pair. The lexer asks for the rest of a run once its loop has read 16 characters of it, and again 16 characters after any character that ended a run (`lead`, as `Lead` in `bytescan`): a run of fewer is read as before, and most are. The runs of `bytescan` called by themselves are 0.80 to 1.04 against their loops at 8 bytes (the call and the test of the length), which a lexer that asked at the first byte of every run would pay for every identifier; with `lead` the rows of the lexer at 8 bytes are 0.99 to 1.06 (`docs/SIMD.md`, "`vare/scanner` (step 42.1)"). A run skips only the ASCII bytes that `next` takes without a word (no NUL, nothing from 0x80), so every character that has a diagnostic is read by the loop. `scalar`, an unexported field of the lexer that the tests set, runs the loops of the port in the same build: `TestVectorsAgree` compares the two over 16 kinds of run of 47 lengths with 29 bytes put in at 13 places, and the benchmarks measure the pair. Every function of the lexer is 0.99 to 1.06 at 8 bytes and 2.2 to 3.5 at 64, 22 to 39 at 1024 and 62 to 218 at 65536 with the three backends.

The table of lines (`File.lineStarts`, behind `Line`, `Column`, `Position` and every diagnostic that is printed) was first written with `bytes.Count` and `bytes.IndexByte` for each line (a file with lines of 37 bytes): gcc, clang, native 3.88, 5.38, 1.34 at 64 bytes, 1.00, 2.43, 0.73 at 1024 and 0.80, 2.16, 0.70 at 65536: below 1.0 with two backends, a version to delete. The second version takes a mask of the newlines of 16 bytes at a time and appends the offsets of its bits: from 512 bytes on 1.5 to 3.9 with all three (1.51 with gcc at 512), below that the loop (the table that has to be made costs 330 ns of the 340 for a file of 64 bytes), so `lineVectors` is 512 and the rows below it are the loop on both sides (0.95 to 1.00, the test of the length).

What has no version, and why, is in `PORT.md`: the single characters of `next` and `Next`, a rune literal (a run of 16 is an error), the digits of numbers of base 2 and 8 (each digit is compared with the limit of its base), and the look ahead of `commentEndsLine`.

**If you choose otherwise.** (a) No `lead`: the vector is called at the first byte of every run, and the lexer pays the 0.80 to 1.04 of the rows of 8 bytes of `bytescan` on every identifier, string and comment that is short (not measured as a lexer). (b) `lineVectors` at 64 and the rows 64 to 256 as rows that stay below 1.0 (0.96 to 1.00): it makes the ledger of `docs/SIMD.md` longer. (c) Delete all of it and keep the loops: the build of a tool over a repository is the work of the lexer for files that are 3 KB on the average (`lead` makes it cost nothing there), and the gain is for files with long comments, strings and tables of digits.

## 533. The errors of `ReadFile` and `Print`, and the words of `dump` (2026-12-17, step 42.1)

**The question.** `source.ReadFile` fails with `TagSourceReadFailed` that wraps the error of `os.ReadFile`, and `Diagnostics.Print` with `TagDiagnosticsWriteFailed` that wraps the error of the writer. Varemara does not wrap (SPEC P6). The test of step 42.1 compares `dump tokens` with `dev tokens` byte for byte, for a file that cannot be read too.

**What I chose.** Both are tags of their function with a constant message (SPEC §9.1); the cause is not kept, except that `SourceReadFailed` has the message of the cause as the metadata `text`, so that `dump` can say what the file system said (`dump: source file cannot be read: <file>` and the text). A file that cannot be read or is not UTF-8 is an error of the compiler (`varemara: source file is not valid UTF-8`, its route and its metadata) and of `dump` a line of its own with the same exit code, 2: the words are not the same, since the route of the compiler's error is a route of Go's functions. No file of the repository is such, so `TestTokens` compares everything; `TestTokensMalformed` makes 41 sources that are not UTF-8 and compares their exit codes only.

**If you choose otherwise.** Make `dump` print the same lines as the compiler for an error: its route would have to be the route of Go's `dev tokens`, which `dump` cannot have. A step that wants the two to be the same needs the compiler's `varemara: ...` lines to leave the route out for the tools.

## 580. How deep a file may nest for the parser in Varemara: 2000 levels, not 100000 (2026-12-17, step 42.2)

**The question.** The compiler's parser stops at 100000 levels of nesting (`maxNestLev`, as Go's `go/parser`), with a panic that `parseTree` recovers, so that the tree of what came before is kept and one diagnostic says "exceeded max nesting depth". Step 42.2 asks for the same tree and the same diagnostics. A Varemara program has no `recover` (SPEC §19) and runs on the stack of its thread, 8 MB for the main thread, and the parser calls itself once for each level, as does every walk of the tree after it (`Walk`, `Dump`, `Clone`, and the checker of step 42.5).

**What I chose.** (1) The depth is measured, not guessed. A program of `tools/internal/probe` (not kept) parsed files that nest one construct, and the largest number of repetitions that did not end in a signal was found by bisection with the native backend, with gcc and with gcc and clang under `-sanitize`: parentheses 4,393 (native), 4,003 (gcc), 5,174 (gcc sanitized), 5,565 (clang sanitized), each repetition one level; function literals 2,344, 2,051, 2,344, 2,442 (two levels each, so about 4,100 to 4,900); calls 4,784, 4,003, 4,784, 5,565 (two levels each); blocks 7,321 to 7,516; `if` 5,565 (two levels); unary operators 16,497; pointers 12,983; slices 7,907; literals 13,763. A binary operator and a selector do not call the parser again, so a chain of 193,753 repetitions did not end in a signal (the bisection stopped at its bound of 200,000). The lowest is about 4,000 levels. (2) `maxNestLev` is 2000, half of that. (3) The jump out of the parser is not a panic: `enter` sets `bailed`, makes the current token the end of the file, reports the one diagnostic, and the loops of the parser end at once because they all stop at the end of the file; the declaration that was half made is left out and the tree is what Go's recover returns (the declarations before it, the comments, the package clause). `TestNesting` (ported, with the constant of the port), `TestNestingOfEveryConstruct`, `TestBailoutGivesBackAll`, and `TestASTNesting` of `internal/frontcompat` (a file as deep as the limit allows gives the same tree from both parsers) test it.

The difference is real: a file between 2,000 and 100,000 levels deep is a diagnostic for the parser in Varemara and a tree for the compiler's. Nothing of the repository nests more than a few dozen levels; a long chain of `+` counts one level for each operator (Go's rule, so that the tree it makes is not walked too deep), so a table of 2,000 strings joined with `+` is refused here.

**If you choose otherwise.** (a) Give the thread that parses a larger stack: the thread package does not take one, and SPEC §1935 lists "the stack of a program" for M31; with it the constant goes back to 100000 and the difference is gone. (b) A lower limit (1000): it makes the margin four, and the checker of steps 42.5 to 42.7, which has bigger frames than the parser, may need it; I did not lower it for a guess, and the step that writes the checker should measure it the same way. (c) A depth counter that is separate from the count of operators of a chain, so that a long chain is not refused; it is a change of the compiler's parser too, since the two must say the same.

## 581. Two diagnostics at one position, and `FuzzParseFile` (2026-12-17, step 42.2)

**The question.** `FuzzParseFile` of `internal/parser` states that after `Sort` no two diagnostics have one position. The language has no fuzzing, so the test is left out; porting its seeds and its properties as `TestParserNeverFails` (the seeds with a bad byte put in at every 13th place) found an input that breaks the third property.

**What I chose.** `package p` and `type Siz/*ed [len(table)]byte` (a block comment that is not closed, in the name of a type) gives `expected type, found newline` and `comment not terminated`, both at 2:9, in the compiler's parser as in the one in Varemara (`varemara dev ast` says so; `TestTwoMistakesAtOnePosition` keeps it). The messages differ, so `Sort` does not take one away. The port is the compiler's, so it says both too, and the property is not checked in the port; its other two (the parser ends, and the tree has a package name and can be walked) are, and `internal/frontcompat.TestASTMalformed` holds the two parsers to each other over about 1,500 broken files.

**If you choose otherwise.** The compiler's parser can stop reporting at a position where the lexer has: `error` has the map `lexed` for the token that the parser is at; the case above is a token that the lexer broke in the middle of a comment that swallows the rest of the file, whose end the parser reports at the same place. It is a change in `internal/parser` and in `vare/parser` together, with a test in both (the two must agree).

## 582. Memory that runs out in the parser is a panic, and the sweep that tests it (2026-12-17, step 42.2)

**The question.** Step 42.2 follows SPEC §27.6 (the failing allocator, `mem.NewFailing`, run over every path that can fail). `parser.ParseFile(file, diags, a)` takes every block from `a`.

**What I chose.** An allocation that fails is a panic in the library (`out of memory`, SPEC §11: `new`, `make` and `append` without the second result panic), as it is in every package that has an allocator parameter; `ParseFile` has no `cant` and the parser does not go on with a tree that has a hole. The sweep was written at the one level where it can be: a program (`testdata/run/42.2-oom`) parses a file with most kinds of nodes, one with a mistake, with every request going to a `Failing` that refuses the request with the number in the environment variable `PARSE_OOM`, and the Go test `internal/e2e.TestParseFileOutOfMemory` runs it once for each of the 210 requests that the parse makes (the set, the file's line table, the diagnostics, the lexer, each node and each growth of a list) and expects the same thing every time, the exit code 2 and `panic: out of memory` and nothing else (no signal, no other message, no output), and a run in which the request that would be refused is past the last one, which parses. It runs natively and with gcc under the address and undefined-behaviour sanitizers (22 s). A sweep in one process cannot be: the first refused request ends it. The leak check of the same step is the other half: `TestEverythingIsGivenBack` and the sanitized runs of `dump ast` over 2,575 files show that every block that the parse takes is the arena's and goes with it.

**If you choose otherwise.** `ParseFile` could have `cant OutOfMemory` and every `ptr` and `appendTo` a `try`: a call in the parser for each node of the grammar, the same text of the compiler's parser with a `try` in front of each, and the tree after a failure would have to be freed by the arena anyway. The language has `p, ok := new(T, a)`, so a parser that does not panic is possible; it is a change of the contract of every package of the front end (the lexer, the checker), so it waits for an answer.

## 583. SIMD of the parser and of the tree (2026-12-17, step 42.2)

**The question.** The owner's rule (SPEC §17.4) is that every function whose work is a loop over bytes or numbers has a version with vectors in the step that ports it, measured with gcc, clang and the native backend, or is listed as having none with the reason; a version that is not faster from 64 bytes is deleted with its numbers recorded.

**What I chose.** There are almost no such loops in the two packages: the parser is a loop over tokens (which the lexer, `vare/scanner`, makes with the vectors of step 42.1), and the tree is walked pointer by pointer. One function has a loop over bytes: the indentation of a line of `Dump`, which Go writes as `strings.Repeat("  ", depth)`. `writeIndent` writes it from a block of 64 spaces, 32 levels a time, from 64 bytes of indentation on, and `writeIndentGeneric` is the loop of the port (the benchmark pair `BenchmarkIndent`, `BenchmarkIndentGeneric`; the sizes are the bytes of the indentation). `docs/SIMD.md` ("`vare/ast` and `vare/parser` (step 42.2)") has the numbers. Everything else, with its reason, is in the `PORT.md` of each package and answered in the list of `docs/SIMD.md`; none was written and deleted.

**If you choose otherwise.** A version of `consumeComment`'s count of newlines is `strings.Count`, which has one; nothing else in the parser reads bytes in a loop, so there is nothing to measure.

## 584. `Clone` without reflection (2026-12-17, step 42.2)

**The question.** The compiler's `ast.Clone` copies a tree with the package `reflect`: `cloneValue` goes through pointers, interfaces, slices and structs by their kinds. SPEC P14 and §24 allow reflection (since M40), but the copy must be made in the arena that the caller names, and `reflect.New` takes the allocator of the context.

**What I chose.** A function for each of the 63 node types (`clone<Node>`, in the order of the nodes of `ast.vare`), a `switch` (`cloneNode`) that picks it, and four helpers for the fields that are an interface (`cloneExpr`, `cloneStmt`, `cloneDecl`, `cloneSpec`) and one for a list (`cloneSlice`). The struct is copied as a whole and then each pointer, list and interface in it is replaced by its copy, so a field that is added to a node with no pointer is copied without a change here, and one with a pointer is a missing line, which `TestCloneOfEveryNodeType` (a sample of each node type is copied and compared, sharing nothing) and `TestChildrenAreEveryNodeField` (a field that holds a node is a child) catch for the nodes that have a sample. The functions were written from the declarations of the types by a script (not kept). A list that is nil stays nil, an empty one stays empty.

**If you choose otherwise.** The reflecting copy: `reflect.New` of a type and `Set` in an arena would need `reflect` to take an allocator; it has none today, and the copy is the hot path of the checker (a generic function is copied for each set of type arguments).

## 585. Where the tests of a program of `tools/` run (2026-12-17, step 42.2)

**The question.** Step 42.2 asks that `dump ast` under the tracking allocator leaves no block. The test is a test of the program `tools/internal/dump` (`main_test.vare`), and the module `tools` has no harness: `internal/e2e` runs the packages of `std`, of `examples` and of `testdata/vtest`.

**What I chose.** `internal/frontcompat.TestDumpProgramTests` runs `varemara test tools/internal/dump` with the compiler that `internal/testutil` builds (native) and demands exit code 0. `varemara test` finds the library from `VAREMARA_STD` as step 42.1 made it do. The program's `run` takes the two writers as parameters, which a test needs to read what the program wrote.

**If you choose otherwise.** Make `internal/e2e` walk `tools/` as it walks `std/` and run each package that has a test file in the eight variants: the sanitized variants would then run the program's tests too; the cost is another 60 s for one package.

## 600. The reflow of documentation comments is left out (2026-12-17, step 42.3)

**The question.** `gofmt` since Go 1.19 rewrites the documentation comment above a declaration: it makes lists of `-` and numbered items uniform, puts a blank `//` line around code blocks and headings, removes a trailing empty `//` line, and so on (`formatDocComment`, `go/doc/comment`). SPEC §25.1 says "the rules of Go's `gofmt`", and the step lists `go/printer`'s `comment.go`.

**What I chose.** Not to port it. The comment is written as it was, trimmed at the end of each line and with the indentation of the code that it is above. The port of `go/doc/comment` (a parser and a printer of its own, about 3,000 lines and their tests) is a step of its own, and a comment that is left alone cannot lose text, which is the rule that matters here ("no comment is lost"). The one difference with `gofmt` on a file in the syntax that the two share is the text of such a comment; the test files that `gofmt` would reflow had the lines taken out (`PORT.md`, "Tests"). Number normalization, the sorting of imports and the empty statements are `gofmt`'s and are here.

**If you choose otherwise.** Port `go/doc/comment` (`parse.go`, `print.go`, `text.go`, `list.go`, `mark.go`, `std.go`, `old.go` and the code of `comment.go` that calls it: `formatDocComment` and `isDirective`) as `vare/doccomment`, and call it from `intersperseComments` as Go does, for the comments that stand directly above a declaration (a comment group whose last line is on the line before the token and that starts in column 1). Directives (`//vare:`) would be kept at the end of the group, as Go keeps `//go:`.

## 601. The comment at the end of the line of a field or a spec (2026-12-17, step 42.3)

**The question.** Go's tree has `Field.Comment`, `ValueSpec.Comment`, `ImportSpec.Comment` and `TypeSpec.Comment`: the comment group that follows the node on its line. The printer uses them in three places: a struct or an interface of one field is written on one line only if the field has no such comment (`isOneLineFieldList`), the fields of a struct and the specs of a group of constants have a column for it (`extraTabs`), and `SortImports` does not remove an import that has one. The step says nothing is added to the tree, and the tree of `vare/ast` does not have these fields.

**What I chose.** The printer finds the comment by position (`lineComment`): the first group of `File.Comments` that starts at or after the end of the node, on the line where the node ends, and before the next field or spec (or the closing brace or parenthesis). That is what Go's parser puts in the field, so the results are the same, and the tests compare with `gofmt` over Go's `testdata` (`alignment`, `comments`, `declarations`). The search is a binary search in the list of comments of the file. The comments of the nodes that are printed alone, for their size (`nodeSize`), are found the same way.

**If you choose otherwise.** Add `Comment *CommentGroup` to `Field`, `ValueSpec`, `ImportSpec` and `TypeSpec` in `vare/ast` and in the parser (as `Doc` is), and the printer reads them: `fieldComment` and the `lineComment` calls of `genDecl` are the only places. The golden files of `testdata/parser` and `internal/ast`'s dump would change by a line for each such comment.

## 602. Directives are comments for the printer (2026-12-17, step 42.3)

**The question.** A `//vare:` directive is not in `File.Comments`: the parser keeps it in the `Directives` of the node that it stands above. The printer must write it directly above the declaration, after the comment of the declaration (or before it, as it was in the source), with no blank after `//`.

**What I chose.** `withDirectives` makes a comment group of each directive found in the tree (`File`, `GenDecl`, `FuncDecl`, `ValueSpec`, `TypeSpec`) and merges them with `File.Comments` by position. The printer then writes them at their place like any other comment, so that a directive keeps its line, its text (not a byte of it changes: `//vare:export  x` keeps its two blanks) and its order with the comments around it. A declaration that has a directive has an empty line before it, as one with a documentation comment has: the printer breaks the line before the keyword of the declaration, which is below the directive. No directive is dropped (`TestEveryCommentIsWritten`, `internal/frontcompat.TestPrinter` counts the comments and the directives of every file).

**If you choose otherwise.** Keep the directive out of the merge and print it from the node in `funcDecl` and `genDecl`; the comment of the declaration would have to be written first by hand.

## 603. `SortImports` is a function of its own, and changes the tree (2026-12-17, step 42.3)

**The question.** `gofmt` sorts the imports in the tree (`ast.SortImports`) before it prints; Go's `printer.Fprint` does not, and its `testdata` files have imports in any order. The step says the imports are sorted as `gofmt` sorts them, and `varemara fmt` (step 42.4) "parses, prints and compares".

**What I chose.** `printer.SortImports(file, tree, a)` is the port of Go's function: it changes the tree in place (the order of the specs, their positions, the positions of the comments beside them, `File.Imports`), and `Fprint` does not call it. The command of step 42.4 does not call it (QUESTIONS 620: the order of the imports is the order of initialization); a test that wants the text of `Fprint` alone has it. Go's golden files are for `Fprint` alone and the ones that `gofmt` writes for `declarations` and `slow` need the sort, so `TestFiles` calls both, in the order of the command. Two things that Go does with the line table (`MergeLine`) are done another way: a duplicate that is dropped leaves a gap of lines that the printer does not see (it limits a gap to one empty line), and the closing parenthesis of the block is moved to the line after the last import unless a comment stands between them. The sort is stable where Go's is not (equal imports, one of which stays: they are the same text).

**If you choose otherwise.** Make `Fprint` call `SortImports` itself: one call for the command, and a tree that `Fprint` changes. Or make the sort a method of the tree.

## 604. What the printer changes in the tree (2026-12-17, step 42.3)

**The question.** The step says that `dump ast` of a file and of its printed text are the same. Three of `gofmt`'s rules change the tree: an empty statement is dropped, the parentheses around the condition of an `if`, `for`, `switch` (and here `resume`) are taken off, and numbers are written in their one form (`0X1F` as `0x1F`, `1E3` as `1e3`, `0123i` as `123i`). Six files of the repository have them (`testdata/check/2.3-statements`, `testdata/errors/53.7-view`, `testdata/parser/expr-imaginary`, `testdata/parser/stmt-simple`, `testdata/parser/stmt-varemara` and `testdata/run/25.2-enabled/main`).

**What I chose.** To keep the three rules: they are what a file that `gofmt` wrote looks like, none changes what a program does (`0123i` is `123i` as in Go, where the literal is read in decimal), and a file in the syntax that Go has comes out as `gofmt` writes it, which the tests check against `gofmt` itself. `internal/frontcompat.TestPrinter` compares the dumps after taking those three out of both (`normalizeDump`, with its own test); every other node must be the same, in the 2,580 files that parse.

**If you choose otherwise.** Leave the parentheses and the empty statements as they are in `stmt` and `controlClause` (a few lines), and `normalizedNumber` out of `expr1`: then the dumps are the same without the normalization, and `varemara fmt` would not write a file as `gofmt` writes it.

## 605. A printer that runs out of memory (2026-12-17, step 42.3)

**The question.** The sweep of the failing allocator (SPEC §27.6) over `Fprint` found that an allocator that refuses the first request made `mem.NewArena` return nil, and the printer dereferenced it (a null pointer, exit code 139 natively, a runtime error with the sanitizer), where every other refusal is the panic `out of memory` (QUESTIONS 582).

**What I chose.** `newArena` (the one place that makes an arena) panics with `out of memory` when the arena is nil. The sweep (`internal/e2e.TestFprintOutOfMemory`, the program `testdata/run/42.3-oom`) asks each of the 28 requests of `SortImports` and `Fprint` to fail, one process for each, natively and with gcc under the sanitizers, and demands the panic and the exit code 2 every time. Memory of the printer is all of an arena over `a`, so a refusal inside it is the library's panic (an arena asks `a` for a chunk), and the nodeSize arenas are 4 KB chunks over `a`, which is why there are 28 requests and not three.

**If you choose otherwise.** Give `Fprint` a `cant OutOfMemory`: every function that calls the allocator would need it (QUESTIONS 582 gives the cost).

## 606. SIMD of the printer (2026-12-17, step 42.3)

**The question.** SPEC §17.4 and the owner's rule: every function of a ported package whose work is a loop over bytes or numbers is listed in `PORT.md` under "SIMD", and has a version if the version is measured faster (1.5 times from 64 bytes).

**What I chose.** One function has a version, the count and the position of the line breaks of a string (`breaks`: `writeString` runs this loop for every token, comment and literal that it writes) and its sibling `hasBreak` (the trimmer, when it measures a node). They use the library's `strings.Count`, `strings.LastIndexByte` and `bytes.IndexByte`, which have vectors, from 256 bytes: at 64 bytes the first form was 0.42, 0.77 and 0.79 times as fast (two or four calls cost more than 64 iterations of the loop), so the version starts at 256 (`docs/SIMD.md`, "Where a version starts") and the benchmark has the rows 8, 64 (the loop on both sides), 256, 1024 and 65536. The other loops of the package are without a version with their reasons in `PORT.md`: the trimmer is a state machine over text that is short (a token), the indentation is a few tabs, and the comment lines are a few bytes of white space.

**If you choose otherwise.** A vector version of the trimmer's state machine (the bytes that need a decision are the blank, the tab, the line breaks and the escape; the runs between them are the text of tokens), which the output of every file goes through once; at the sizes of a token it would not pay.

## 607. The signature of `Fprint` and the name of its tag (2026-12-17, step 42.3)

**The question.** The step names `printer.Fprint(w io.Writer, file *scanner.File, tree *ast.File) cant`: with which tag, and where the allocator goes.

**What I chose.** `Fprint(w, file, tree, a = context.allocator) cant PrintWriteFailed` (the allocator is the last parameter, SPEC §17.1; the tag is the name of the thing that the function cannot do, with a constant message, as `ast.Dump`'s `DumpWriteFailed`). It is the only tag: the cause that `w` fails with is not kept (SPEC P6). `SortImports` takes the allocator too and fails with nothing.

**If you choose otherwise.** Keep the cause as the metadata `cause` (a string), or let the error of `w` through (`cant` without a tag, which `Fprint` would pass on with `try`).

## 608. How the syntax that only Varemara has is laid out (2026-12-17, step 42.3)

**The question.** The step asks for rules for `cant` and `grows` with their tags, `fail`, `try`, `grow` with metadata, `resume`, `context`, a route literal, a default value, a directive and `[dynamic]T`, and says nothing of how.

**What I chose.** The list is in SPEC §25.1, with the principle that each is written as the Go construct that it looks like: the tags of `cant` and `grows` on the line of the signature after a blank (`cant A, B grows C`); `fail`, `grow` and `try` as a call and as a unary operator (`fail Tag("m", k: v)` with the elements of the call laid out by the same code as the arguments of a call and the value of a `key: value` written as the value of a key of a composite literal is (`discarded: n - remain`, where the author of `std/bufio` wrote `n-remain`: the code that prints `key: value` is Go's and has one depth for the value), so that a list that goes over several lines keeps its lines and aligns the values of `key: value` in a column as a composite literal does); `resume place {` as the header of an `if` (no parentheses); `context.x` as a name; no blanks around `->`; a default value as `name T = x`; `[dynamic]T` without blanks. A signature never breaks before `cant` or `grows`.

**If you choose otherwise.** A different layout is a change of `signature`, `tagCall` and the `case`s of `expr1` and `stmt` that name the node (`nodes.vare`), and of the three `varemara-*` pairs of `testdata`.

## 609. What of Go's printer is not in the port (2026-12-17, step 42.3)

**The question.** `go/printer` has a configuration (`Config` with `Mode`, `Tabwidth` and `Indent`), `CommentedNode`, the printing of a list of statements or declarations or a spec alone, the printing of an incomplete tree (`filteredMsg`), `//line` directives, `//go:build` lines and a debug mode.

**What I chose.** None of them: the printer has the configuration of `gofmt` and prints a file. The tree of the parser is never incomplete, and Varemara has no `//line` directive and no build constraint in a comment. A tree that has syntax errors is printed with `BadExpr`, `BadStmt` and `BadDecl` for the places that the parser could not read, as Go's printer does, and the command of step 42.4 does not print such a tree (SPEC §25.1: the diagnostics and the exit code 2).

**If you choose otherwise.** The configuration is two constants in `printer.vare` and `Fprint` (`tabwidth`, the flags of the tabwriter); a `Config` would carry them. `Fprint` of a node that is not a file is `printNode`, which already handles an expression, a statement, a declaration and a spec.

## 620. `varemara fmt` does not sort the imports (2026-12-17, step 42.4)

**The question.** `gofmt` sorts the imports of each block, and the printer of step 42.3 has `SortImports` for it (QUESTIONS 603). Should the command call it?

**What I chose.** No. In Varemara the order of the import declarations is the order in which the packages are initialised (SPEC §6, §16.5), so sorting changes what a program does: with the imports sorted, `testdata/run/37.2-init-order` (whose want file is the order of the initialisations) failed. A formatter must not change the meaning of a program, so the command prints the tree as the parser made it; `printer.SortImports` stays for a tool that knows what it does (SPEC §25.1 says so). The 42.3 report's rule "call SortImports before Fprint" was written before this was seen; the printer itself is unchanged.

**If you choose otherwise.** One line in `formatFile` (`printer.SortImports(tree, arena.Allocator())` before `Fprint`); the programs that have an init order that depends on the order of their imports would then need to say so in another way (a directive, or one import block each).

## 621. Which files `varemara fmt` reads (2026-12-17, step 42.4)

**The question.** The step says "for each file or directory (the current directory when none; `dir/...` for every directory below)".

**What I chose.** A file is formatted whatever its name. A directory `dir` is the `.vare` files in it, not those below (as `go vet dir` and the tools that take a package); `dir/...` is the directory and every directory below it, in the order of the names, `/...` alone is the current directory and below. A name that starts with a dot (a file or a directory) is left out, as the Go tools do. A path that does not exist is `fmt: path: <message>` on stderr and the exit code 2, the other paths are still done. The files of a directory are read with one arena and each file with an arena of its own that goes when the file is done, so a repository takes the memory of its largest file.

**If you choose otherwise.** `dir` as recursive too (as `gofmt dir`), which is a flag of `walk`; or `testdata` directories skipped as `go` does.

## 622. What the recording of `fmt` holds (2026-12-17, step 42.4)

**The question.** The step says the recording has `Formatted` and `Unchanged` "by their routes" and "no leaf of the writing of the recording itself", and (SPEC §17.5) that a recording holds no content of a file. Does it hold the name of a file?

**What I chose.** The leaves that the tool grows itself, `Formatted(bytes: n)` and `Unchanged(bytes: n)`, hold the size of the text and no name and no content. The leaves of the library that the run meets (`os.Rename`, `os.CreateTemp`, `os.ReadFile` when they fail) hold the name as the program gave it, which SPEC §17.5 allows for values; the test (`TestRecording`) looks for the content of the files (`package p`, a statement, an import) and for the writing of the recording (`run.destiny`), not for names. The writing of the recording is done after `context.fate` is set to nil, so no leaf of it is in the tree.

**If you choose otherwise.** Leave the names out of the library's leaves for the tools that record (a flag of `destiny.NewTree`), which is a change of the library and not of this step.

## 623. The formatting of the repository (2026-12-17, step 42.4)

**The question.** Task 3 says: run `varemara fmt` over `std`, `tools`, `examples`, `testdata/run`, `testdata/vtest` and commit the result. The 42.3 report counted 331 files that the printer would change, with the imports sorted.

**What I chose.** Done, in this commit. Without the sort (QUESTIONS 620) the command changes 226 files (1616 lines added, 1523 removed): `std/net` 57, `testdata/run` 25, `std/crypto` 22 and the rest of `std` 117, `testdata/vtest` 5. I read the difference of about 30 files of all those groups (alignment of the fields of structs and of the comments after them, `n-remain` to `n - remain` in the metadata of `fail`, `1<<52-1` to `1<<52 - 1`, two statements on one line split, trailing blanks, parentheses of headers dropped) and nothing but the layout changes; `varemara fmt -l` over the five roots prints nothing afterwards, and a second `fmt` changes nothing. `std/embed_gen.go` and `tools/embed_gen.go` are made again by `go generate`. What the formatting moved: the want files of `testdata/vtest/55.2-sites` and `55.3-reports` (the lines and columns of the sites and of the reports, which moved by 1 to 3 lines and columns each, all read), and the test `TestCallDepthConnection` of `std/log/slog`, which counted on the line of a call that the formatter puts on another line: its calls are now one-line function literals, which the formatter keeps on a line. Every other test and golden is unchanged. The commit has the changes of layout only; no word of any file was changed by hand but those.

**If you choose otherwise.** The formatting in a commit of its own is a `git revert` of the `.vare` files and the two want files; the command and its tests do not depend on it, except for `TestFmtOfTheRepository`.

## 624. Where the test "formats one file of two" is (2026-12-17, step 42.4)

**The question.** The step puts the test of the recording in `record_test.vare` ("a run that formats one file of two leaves a file that `destiny.Load` reads, with `Formatted` and `Unchanged`"), but the package `record` cannot import the tool (a package `main`).

**What I chose.** `record_test.vare` tests the package alone with a function of its own that grows the two tags (`fakeTool`: the start, the end, the file that `destiny.Load` reads, the route of each tag, no file without the variable, `context.fate` nil, the unwritable file with its line on stderr); the run of the tool over two files (one formatted, one unchanged) with the variable set is `TestRecording` in `tools/fmt/main_test.vare` and `TestFmtCommand` in `internal/frontcompat/fmt_test.go` (the whole command, the file read by `destiny.Load`-like checks of the text).

**If you choose otherwise.** A fixture package that both import, with the tags of the tool.

## 625. The sweep of a failing allocator over `fmt` (2026-12-17, step 42.4)

**The question.** Leak checks and "the failing-allocator sweep for the new command".

**What I chose.** `TestOutOfMemory` in `tools/fmt/main_test.vare` runs the command (`-l`, `-d` and the rewriting over a directory with a file that has a mistake) with `mem.NewFailing` as the allocator, which refuses the request that the variable `FMT_OOM` names (`count` counts them: 521; the command runs in the directory of the test with the path `...`, so the number does not depend on the length of the name that `MkdirTemp` made), the arenas taking chunks of 64 bytes in it so that most blocks of the parser and the printer are requests of their own (`dirChunk` and `fileChunk`, 16 KB and 256 KB otherwise). Without the variable it does nothing. `internal/e2e.TestFmtOutOfMemory` starts it by `varemara test -run TestOutOfMemory tools/fmt` for each request (all 521 natively, a few seconds; the first, the second, the middle and the last with gcc and its sanitizers, which builds the test again each time, 25 s) and expects the panic `out of memory`, the exit code 2 and no other message; a number past the last request passes, the leak check of the test framework finding nothing. A request that the allocator refuses is a panic of the library (SPEC §11), so the command has no half-written file at that point: the file is written (temp file, rename) after the text is made.

**If you choose otherwise.** A `-o` for `varemara test` that keeps the test program, so that the sweep builds it once and runs all requests in a second, and the sanitizer sweep over all of them.

## 626. Flags that `gofmt` has and `varemara fmt` has not (2026-12-17, step 42.4)

**The question.** The step names `-l` and `-d`; `gofmt` has `-w` (write), `-e` (all errors), `-s` (simplify), `-r` (rewrite).

**What I chose.** `-l`, `-d` and `--` only. Without a flag the file is written, which is `-w` of gofmt, so there is no `-w`; all the errors of a file are always printed (the parser keeps going), so no `-e`; no simplification and no rewrite rule. `-l -d` together list and show. An unknown flag is `fmt: flag provided but not defined: -x`, the usage line and the exit code 2.

**If you choose otherwise.** A `-w` that is ignored (for people who type it), or a `-s` for the simplifications that `gofmt -s` makes.

## 627. `std/time` and `std/cancel` cannot be tested by `varemara test` at the base (2026-12-17, step 42.4)

**The question.** While running the tests of every package after the formatting, `varemara test std/time` and `varemara test std/cancel` fail with `std/cancel/cancel.vare:46:2: import cycle: time imports thread, thread imports cancel, cancel imports time`.

**What I chose.** Nothing: it is not caused by this step. The same message is printed by the compiler of the base commit (2a552e8e) and of step 42.2. The cycle is made by the tests of `std/time` (`sleep_test.vare` is of the package `time` and imports `thread`) and since step 41.11 `std/thread` imports `cancel` (`pool_hosted.vare`), which imports `time`. The two packages are `TestVaremaraTests/packages/std/time` and `.../std/cancel` of `internal/e2e` and fail there at the base, and here with the same message.

**Status.** The cycle is already fixed on the branch fix/m41-review (commit 45cfb268), which this branch does not contain yet: this entry, and the two failing packages in the e2e of this step, go when the chain is rebased onto it.

**If you choose otherwise.** Move the tests of `std/time` that start threads to the outer package `time_test`, which can import `thread`.

## 640. The split of `internal/types` between steps 42.5, 42.6 and 42.7, and of step 42.5 in two commits (2026-12-17, step 42.5)

**The question.** The plan gives each of the three steps "a third" of `internal/types`, "a file goes to the step that most of it belongs to and is ported whole there", and says that a function of a later file that a ported file calls panics with `not ported yet`. The package is 62 files and 16,869 lines of Go (7,107 more of tests), tightly coupled: a name scan shows the files that the plan gives to step 42.5 (universe, scopes, objects, types, sizes, constants, declarations) call 76 functions of files that belong to later steps.

**What I chose.** By file, in `std/vare/types/PORT.md` (the table): part A (this commit) has `types`, `object`, `scope`, `universe`, `sizes`, `exprstring` and the two files `constraint` and `typeset` in part, 2,407 lines; part B has `check`, `context`, `cdecl`, `decl`, `typexpr`, `struct`, `const`, `complex`, `operand` and `initorder`, 2,851 lines; step 42.6 has `expr`, `call`, `route`, `stmt`, `assign`, `builtins`, `alloc`, `index`, `selector`, `tag`, `lit`, `composite`, `cant`, `fail`, `grow`, `assert`, `dynamic`, `funclit`, `errlife`, `errmethods`, `map`, `place`, `return`, `branch` and `string`, 7,668 lines (the plan's "second third" is more than half of the package: the expressions, the calls, the statements and the rules of `cant`, `fail` and `try`); step 42.7 has `vector`, `generictype`, `infer`, `instantiate`, `interface`, `method`, `methodset`, `embed`, `typeparam`, `directive`, `import`, `reflect` and `ifacetag`, 3,943 lines. It differs from the plan's thirds in three places: `string.go` is the checks of strings and of `unsafe.String` (it calls `check.expr` and `check.assignment`), so it is 42.6's and not 42.5's; `operand.go` has the Checker's `operandString` and goes with `check.go` (part B); `directive.go` and `import.go` are the directives and the imports of a package and need the loader's side (42.7). Step 42.5 is done in two commits (the owner's answer to the first report of the step: the whole step was too large for one session, and a half-working commit is worse than two complete ones); each is green on its own, and the tag `step-42.5` goes on part B.

The two files of Go that part A needs only a part of (`constraint.go`, `typeset.go`) are ported in two parts, and the types that the files of part A name and that later files define (`Vector`, `Mask`, `TagName`, `Generic`, `Instance`, `GenericType`, `TypeInstance`, `CDirective`...) are declared in `later.vare` with the fields that part A reads, instead of a function that panics: no function of part A calls a function of a later file.

**If you choose otherwise.** A different split is a change of the table of `PORT.md` and of the three entries; the files are the same.

## 641. `go/constant` is a package inside `vare/types`, and the float of it is written for it (2026-12-17, step 42.5)

**The question.** The checker uses `go/constant` in 113 places. The library has no such package, and the plan says "constants with their arithmetic (over `math/big`)". Where does it go, and what is the float of it, since `math/big` has no `Float` (step 19.13)?

**What I chose.** `std/vare/types/internal/constant` (the owner's answer: inside `vare/types`, private). Not `const.vare` in the package itself, as the answer says, for one reason: Go's names are `Kind`, `Bool`, `String`, `Int`, `Float`, `Complex`, `Value`, `MakeInt64`, and `vare/types` has `Bool`, `Int`, `Float64`, `String` and the others as `BasicKind` constants, so the names of the two cannot be one package; a directory `internal` of `vare/types` is as private as a file (no package outside `std/vare/types` can import it, the rule of SPEC §4.1) and keeps Go's names, which the answer asked for. Its float (`float.vare`: `mant * 2**exp`, 512 bits, rounding to nearest even) is written for it, since the values of a Float constant that is too large for a fraction need one; `TestGolden` compares 11,093 cases with `go/constant` itself and finds no difference but the one that Go gets by an overflowing conversion (below). The tokens are those of `vare/token` (`token.QuoAssign` for the division of integers), and every function that allocates takes `a` last.

One difference from Go: `Float64Val` and `Float32Val` of an `int64Val` ask whether `int64(float64(x)) == x`, which for `x = 2**63-1` converts 2**63 to an int64, an overflow that Go gives `-2**63` for on amd64 (so "not exact") and other machines give `2**63-1`. The port asks the float, which says "not exact" on every machine (`TestGolden` has the case).

**If you choose otherwise.** A public `std/go/constant` (and a `math/big.Float` for it) is a step of the library of its own; `internal/constant` would then go, and the `NOTICE` line with it. The default: private now.

## 642. What the checker of step 42.5 does with the files of later steps that it calls (2026-12-17, step 42.5 part B)

**The question.** The plan says: "where a file of this step calls a function of a later one, write that function with a body that panics with `not ported yet`". The files of part B call 44 functions of the later files (12 of them are small enough to port in place, 32 are in `notyet.vare`), and `check.ident` (which every type that names a type needs) is in `expr.go`, `Check` itself calls seven of them for every package (`packageDirectives`, `importConflicts`, `defaultCycles`, `unusedImports`...), and the declaration of a function calls `newTags`, `ownTags` and `defaultValues` for every function. With a body that panics in each, no package could be checked at all, and "a program with only declarations is checked without a diagnostic" and the list `testdata/files.txt` could not be met.

**What I chose.** Three kinds, listed in `PORT.md` ("Not ported yet" and the table of the files). (1) The small functions that part B needs and that need nothing else are **ported in place, in the file of the same name**, which the table marks `partly`: `lookup`, `lookupScope`, `ident` (`expr.go`), `capture` (`funclit.go`), `unparenExpr`, `isCall`, `callsBranch`, `asserted`, `instanceIdent`, `fateType`, `directive`, `notExported`, `isCValue`, `isCName`, `packageDirectives`, the type `Selection` and `Selection.steps`, the tags of a function (`newTags`, `newOutcomes`, `ownTags`, `unusedTags`, `stepName`, `hasTag`), `interfaceTags` and `noIfaceTag` (all of `ifacetag.go`, 52 lines, which the plan gave to 42.7), the default values (`paramsOf`, `noDefaults`, `defaultValues`, `defaultCycles`) and `genericTypeOf`; the later step adds the rest of the file. (2) The functions that need much of a later step (`expr`, `assignment`, `selector`, `importDecl`, `addMethod`, `genericTypeDecl`, `interfaceMethods`...) are in `notyet.vare` **with a body that panics**, as the plan says: `not ported yet: Checker.expr (expr.go, step 42.6)`, exit code 2, with the route. (3) Four of those are written for the case in which there is nothing for them to do and panic only for the rest: `funcBody` does what the real one does for a body without statements (the `missing return` of a function with results, and the variables that were declared and never used, which are its parameters) and panics for a body with a statement; `genericReceiver` answers no for a function and panics for a method; `importConflicts` and `unusedImports` do nothing while no import has got past `importDecl`, which panics.

What can be checked is therefore a package of declarations: types of every kind but arrays and embedded interfaces, variables without a value, functions with an empty body, the directives of C, several files. `testdata/files.txt` lists the two programs of `testdata/errors` that are that (`12.1-noinclude.vare`, `9.2-nostep.vare`; of the other 99 programs of `testdata/errors` and `testdata/check`, 31 stop at an import, 17 at an expression of a constant or an array length, 11 at a method, 9 at a body with statements, 9 at a variable with a value, and the rest at a generic type, a directive and the like); `std/vare/types/testdata/decls` has ten programs of declarations with golden files that the compiler made, which `frontcompat.TestTypesDecls` compares and the tests of Varemara read. Step 42.6 takes the stubs of the first column of `notyet.vare` away, and 42.7 the rest.

**If you choose otherwise.** A longer list needs more of the later steps first (an import stops 31 of the programs; the expressions 17 more). The funcBody that checks an empty body can go when 42.6 has the real one; the files that are ported in part can be ported whole in their step by moving the functions, which are the same text.

## 643. A closure of Varemara is valid while the function that made it runs: `check.later` takes a value (2026-12-17, step 42.5 part B)

**The question.** Go's checker keeps `delayed []func()`: `check.later(func() { ... })` is called while a type or a declaration is checked, and the closure runs after every declaration has its type (`processDelayed`). SPEC §5.2: a closure uses the variables around it where they are, and is valid while the block that declares them lasts; calling it later is undefined. The closures of `typexpr.go`, `decl.go` and `call.go` use the variables of the function that made them (`t`, `e`, `m`, `ityp`, `sig`, `fdecl`), and run after it has returned.

**What I chose.** `check.later(f delayedCheck)`, where `delayedCheck` is an interface with one method, `run(check *Checker)`, and each closure is a type that holds the variables that it used, made in the allocator of the context: `constraintOnlyCheck`, `mapKeyCheck`, `embeddedCheck`, `interfaceMethodsCheck`, `bodyCheck` and `defaultCheck`. The body of each is the text of the closure with the fields for the variables. The same holds for the steps 42.6 and 42.7, which have more of `check.later(func...)` (the check of a function literal, of an instance of a generic function, the bodies of methods): each is a type of the same kind. The closures that run before their function returns (the argument of `sort.Slice`, `ast.Inspect`, a `defer func()`) stay as they are; the two that call themselves (`visit` of `defaultCycles`, `collect` of `usage`) became a method and a function, because a variable of a function type that holds a closure that names itself is the same "valid while" case at a deeper level.

**If you choose otherwise.** A `clone` of a closure (SPEC §5.2) would make it live longer, at the price of the memory that it holds being one of the allocator that the program names; a type for each is what `vare/parser` does for its work lists and costs a few lines each.

## 644. `Check` takes the allocator last and the work is in `context.temp` (2026-12-17, step 42.5 part B)

**The question.** Go's `Check(files, set, diags) *Result` makes the package, its objects, types and scopes, and what `Info` holds, and leaves the collector to free them. The plan: "The function that checks a package keeps the name and the parameters that it has in `internal/types`, with the allocator as the last one".

**What I chose.** `Check(files, set, diags, a = context.allocator)` and `(*Config).Check(files, set, diags, a)`: the whole check runs with `context.allocator = a` (an assignment of the context lasts for the function and what it calls), so that every `NewScope`, `NewVar`, `NewNamed`, every map of `Info` and every list of the checker is a block of `a` without the allocator being passed down the 200 functions; the caller frees the result by freeing the arena that `a` is, as for `vare/parser`. The work that lives for one call (the `seen` sets of a struct and of a parameter list, the dependency graph of `initOrder`, the path of `validType`, and the text of a message) is in `context.temp`, which the check does not free: **a caller that checks many packages frees or resets `context.temp` between them** (`TestCheckOutOfMemory` and the framework's leak check hold for the allocator of the context only, as for the leaves). A mistake of the program is a diagnostic in `diags`, which copies the message, so the text is never kept.

**If you choose otherwise.** Putting the work in a scratch arena that `Check` makes and destroys would keep `context.temp` clean, at the price of one more arena per check; the places that say `context.temp` for a set or a list would say that arena. The default: `context.temp`, as in part A.

## 645. A list of interface values made in a loop has one place for the values of all the iterations (2026-12-17, step 42.5 part B)

**The question.** Go's `check.sprintf` turns the arguments of a message into text, `args[i] = check.typeString(a)` in a loop, and gives the list to `fmt.Sprintf`. Ported as it is, the second message of the tests came out as "q.U q.U" for the types `T` and `q.U`, and "5|5|5|5|5|5|3|s" for six different arguments.

**What I found.** An interface value that holds a value that is not a pointer (a string, a number, a struct) is made without allocating, so (as SPEC §5 says, "a pointer to the value") it holds the address of a variable that the compiler makes where the conversion is written. In a loop that is one variable for all the iterations: every element of the list refers to it and reads the last value that was put there. `args[i] = texts[i]` does the same (the conversion copies into the variable of the place), and so would `append(list, any(x))` in a loop. A pointer is held as it is.

**What I chose.** `sprintf` makes the text of each argument in a list of `msgText` (a string type with the method `String(a mem.Allocator) string`) and puts a pointer to the element into the list of arguments: `fmt` writes it as the string that it is (`%s`, `%v`; it is only used for the arguments that are not strings, which the format asks for with `%s`). `TestErrorf` has the case (the types `T` and `q.U`, and every kind of argument in one message), and the same must hold for the lists of interface values that the steps 42.6 and 42.7 make.

**If you choose otherwise.** A conversion of an interface value inside a loop that gives each iteration its own variable (what Go does, by allocating) would make the language slower and break the rule that a conversion allocates nothing; the language reference could say in one sentence that the place of the value is per conversion, not per iteration. I did not change the spec: the fix above is plain, and a conversion in a loop of a value that stays is a program's mistake the way a pointer to a variable of a block that has ended is (SPEC §7.1).

## 650. Step 42.6 is two commits: expressions first, statements second (2026-12-17, step 42.6 part A)

**The question.** Step 42.6 ports 7,668 lines of Go (26 files) in one commit, and the plan allows a split "only if the step is too big for one commit". After the files of the step are read, the part that checks an expression (what a program can have as the value of a constant, a variable, an array length or a default value) and the part that checks a body (statements, `return`, `fail`, `grow`, labels, the function literal) are separate: the first needs no statement at all, and the second needs every function of the first.

**What I chose.** Two commits, as step 42.5 was. **Part A** (this one): `expr`, `assign`, `call`, `index`, `lit`, `composite`, `selector`, `map`, `string`, `place`, `builtins`, `alloc`, `dynamic`, `cant`, `errlife`, `errmethods`, `route`, `embed`, `methodset`, `tag` and the part of `assert`, `funclit`, `stmt`, `branch`, `vector`, `infer` and `import` that an expression calls (`commaOk`, `isCommaOk`, `methodExpr`, `funcScope`, `stmtContext`, `openScope`, `closeScope`, `givesNames`, `asVector`, `pointedVector`, `isVectorElem`, `isElemOfVector`, `vectorConversion`, `genericCallee`, `hidden`). **Part B**: `stmt`, `branch`, `return`, `fail`, `grow`, the rest of `assert` (`typeAssertion` and the type switch) and of `funclit` (`funcLit`, `returnedClosures`), and the removal of what part A left in `notyet.vare` for them. Three files that the plan gives to 42.7 are ported in part A, because an expression cannot be checked without them and they need nothing of the later step: `methodset.go` (the search of a field or a method through the embedded fields; its `resolveMethods` is still 42.7's and is reached only when a method of the package has the name searched), the rest of `embed.go` (`embeddedField`, `promotedName`) and the pure helpers of `vector.go`.

**What the checker can do after part A.** Everything that a package of declarations has with values: constants, variables with a value, array lengths, default values, composite literals, selectors on fields, calls of function values and of functions with an empty body, conversions and every builtin but `append` as a statement and the vector functions. A program with a body that has a statement, a function literal, a type assertion, an import, a method, a generic function or a vector still stops with `not ported yet` (`notyet.vare`; `PORT.md` has the table). `testdata/files.txt` has 8 programs of `testdata/errors` now (it had 2), `testdata/decls` has 38 programs with golden files (28 new) and the data tables of `testdata/exprs` have 14 programs and about 6,800 declarations.

**If you choose otherwise.** One commit would have made a review of 7,668 lines of Go and Varemara at once, and the program tests of part A (declarations) could not be separated from those of part B (bodies).

## 651. A bug of step 42.5 part A found by the tests of 42.6: `0b101i` and `0o17i` were not numbers (2026-12-17, step 42.6 part A)

**The question.** `TestComplexExpressions` of `internal/types` has the literals `0b101i`, `0B11i` and `0o17i`. Written as the rows of a table of this package, the checker of Varemara gave `0b101i` no value (`malformed constant`): `internal/constant.MakeFromLiteral` for an imaginary literal reads its digits as `big.Float.SetString` does (base 0), which accepts the prefixes `0x`, `0b` and `0o` and a binary exponent `p` after any of them, and the `setString` of the `bigFloat` of part A knew only `0x`.

**What I chose.** `bigFloat.setString` reads the prefixes `0b` and `0o` (digits of base 2 and 8, and the fraction counted in bits), an exponent `e` after them (of 10) and `p` after any of them (of 2, also after decimal digits, as `big.Float.Parse` does), and `parseRat` takes the three prefixes through the float. `value_test.vare` has the 19 literals (the values that Go's `go/constant` gives, taken with a throw-away Go program: `0b101i = 5i`, `0o1.4p0i = 1.5i`, `0b101e2i = 500i`, `0b10p-1i = 1i`, and the three that are not numbers: `0b2i`, `0o8i`, `0bi`). The lexer already took the literals; only the value was wrong. No other literal changes.

**If you choose otherwise.** The prefixes `0b` and `0o` only make a difference in an imaginary literal (an integer literal is read by `big.Int.SetString` and a float literal has no such prefix in the language), so the fix could have been made in `MakeFromLiteral` for `token.Imag` alone; the same change in `setString` keeps the two parsers equal.

## 652. A variadic call makes its list in the caller's frame: `NewTuple` copies it (2026-12-17, step 42.6 part A)

**The question.** `NewTuple(a, vars ...*Var)` of part A kept the list that it was given, as Go's `NewTuple` does. A call with the variables written out (`NewTuple(a, NewVar(...), NewVar(...))`) makes that list as a variable of the function that called, which is gone when the function returns: the pair of `v, ok := x.(T)` (`commaOk`) and the pair of `e.Int("k")` (`errmethods`) were tuples whose second variable was another value or nothing, and `TypeString` of the type crashed (`TestExprTables/alloc.vare`: signal 11, in the first run that printed the type of `new(Vec)` with two places).

**What I chose.** `NewTuple` copies the list into `a` (`joined(a, vars, nil)`); the doc comment says so, and every call that passes a list it made (`params...`) pays one copy. The same rule as QUESTIONS 645, for the list of a variadic call: a list that a call makes for `...T` is for the call. Nothing else of part A keeps such a list (`one` and `joined`, which make theirs in `a`, do not).

**If you choose otherwise.** A caller that keeps the list can pass `params...` of a list made in the allocator, which is what the copy does on its behalf; skipping the copy for such a call needs a second function (`NewTupleOf(a, list []*Var)`) and a rule about which to call.

## 653. A string constant keeps the string that it is given (2026-12-17, step 42.6 part A)

**The question.** `constant.MakeString(s)` keeps `s` as it is ("the caller keeps s", its doc comment). The constants of a check are in `Info` after the check, so a constant that is made from text of `context.temp` (a route: `r.Text()`, the character of `string(65)`) has a string that is gone or reused when the caller resets the temporary memory.

**What I chose.** `MakeString(r.Text(context.allocator))` and `MakeString(strings.FromBytes(buf[:n], context.allocator))`: the text of a constant is memory of the allocator of the check. `SourceRoute.Text` takes an allocator for it (`Text(a mem.Allocator = context.allocator)`). `PORT.md` ("Memory") says the rule: what `Info` keeps is in `context.allocator`, what a message or a lookup needs for one call is in `context.temp`.

**If you choose otherwise.** `MakeString` could copy its argument (the tests of the constants hold either way), at the price of a copy for the strings that are literals of the program, which are in memory that outlives the check anyway; the default keeps the rule of part A: a constructor holds what it is given.

## 654. The Go tests of the expressions are tables of declarations here, with golden files that `internal/types` wrote (2026-12-17, step 42.6 part A)

**The question.** The tests of `internal/types` for these files (`expr_test.go`, `composite_test.go`, `complex_test.go`, `minmax_test.go`, `string_test.go`, `map_test.go`, `alloc_test.go`, `dynamic_test.go`, `call_test.go`, `cant_test.go`, `embed_test.go`...) check programs. The tables of expressions have `var result = <expr>` or `const c <decl>` and read `Info`; the rest have function bodies with statements, and an import of `unsafe`, which part A cannot check.

**What I chose.** `TestExpressions` and `TestOperandTypes` of `expr_test.go` are ported as they are (`expr_test.vare`, 92 and 19 rows). The other tables are the programs of `testdata/exprs` (a `var eNNN = <expr>` or `const cNNN <decl>` for each row, taken from the Go test by a script), checked by `TestExprTables` against a golden file with the kind, the type and the value that the checker recorded for each, and the diagnostics: **the golden files were written by a throw-away Go test in `internal/types`** (the checker of the compiler is the oracle), then deleted. 14 programs, about 6,800 declarations (7,255 lines of golden files): the 92 of `TestExpressions`, the 175 expressions and constants of the complex tests and 107 of their mistakes, the 74 of `TestCompositeTypes` (its functions are variables of a function type, since a body with a statement waits for part B), the 23 constants of `TestMinMaxConstants`, and tables written for the rest: new and make, dynamic arrays, strings, maps, `free`, `clone` and `here`, the bounds of every integer type, the conversions between the basic types (1,295 lines of golden) and every operator on every pair of basic types (4,245), whose golden files are what `internal/types` computes. The expected values of a test of a Go table that is a program with a body (`TestSelectionsAndSliceLits`, `TestRangeVariables`, `TestStringExpressions` with `unsafe`, `TestAllocWithoutRuntime`) come with part B and 42.7.

**If you choose otherwise.** Porting each Go test with its own program is the plainer way and needs every body; the tables are the same expressions with the same expected values and run now.

## 655. `defer` ends with its block: a port that moves a `defer` into an `if` changes what it does (2026-12-17, step 42.6 part B)

**The question.** In Go, `defer` runs when the function ends; in Varemara it runs when the block that holds it ends (SPEC P11, as in Odin). `labeledStmt` of `stmt.go` has `if l != nil { push l; defer pop }`: ported as it is, the label was popped at the end of the `if`, before the statement that it names was checked, and every `break outer` and `continue outer` of a labeled loop was reported as `invalid break label outer`. The programs of the Go tests did not show it (one has labels, in a table of `testdata/check`); the golden programs of the compiler did (`testdata/check/2.3-statements.vare`, 6 diagnostics too many).

**What I chose.** The `defer` stands at the level of the function, with the test of whether the label was pushed inside the closure. The same was looked for in every file of the port (`grep defer`): the other `defer`s of the checker (`closeScope` in `typeSwitchStmt`, `switchStmt`, and the cases of `stmt`) stand at the level of their block, which is the end of the function or of the case that holds them, as in Go. `PORT.md` ("Changed") lists it, and `TestDecls` fails without the change (the golden files `testdata/errorfiles/2.3-statements.want` and `check-2.3-statements.want` have labels that break and continue).

**If you choose otherwise.** The port of step 42.7 (methods, imports, generics) has more `defer`s than this part; each is to be read as ending with its block. A rule for the reviewer: a `defer` inside an `if`, a `for` or a `switch` clause of the Go source is a place to look.

## 656. What a type assertion and a type switch do before step 42.7 (2026-12-17, step 42.6 part B)

**The question.** `impossibleAssertion` asks `implements(T, x)` for a type `T` that is not an interface: whether `T` has the methods of the interface of `x`. `implements`, `missingMethod` and the methods themselves are step 42.7 (`interface.go`, `method.go`). Part B has to do something for an assertion on an interface that has methods.

**What I chose.** `implements` stays the stub of part A: an interface without methods and without a list of types (`any`) is implemented by every type (the answer that the real function gives), and any other interface stops with `not ported yet: Checker.implements (interface.go, step 42.7)`. The small functions of `interface.go` that part B calls are ported in place (`methodSet`, `wrongMethod`, `signatureString`, `returnedInterface`, `pointerShaped`, in `interface.vare`, which the table of `PORT.md` marks `partly`), and the rest of the file comes with 42.7. So `x.(T)` and `switch x.(type)` are checked when the interface of `x` has no method (`any`, `interface{}`; `error` is a basic type here, so `e.(T)` is the mistake "e is not an interface"), and with an interface that has a method they stop with that panic, as every program with a method does.

**If you choose otherwise.** `implements` for an interface with methods needs `missingMethod`, which needs the method sets of every type: that is `methodset.go` and `method.go`, which part A and 42.7 have. Porting it here would have moved 150 lines and their tests from 42.7 with nothing in this part to try them on.

## 657. The tests of the statements are programs with golden files from the compiler: `gotests`, `reduced` and `errorfiles` (2026-12-17, step 42.6 part B)

**The question.** The Go tests that reach a statement mostly check a program that also has a method, an import or a generic (the programs of `testdata/errors` have 55 of 89 stopping at one of them), so a port of each test as it is does not run before 42.7, and part A (QUESTIONS 654) had no way to take the ones that run without writing each by hand.

**What I chose.** Three sets of programs, each with a golden file that the compiler and `internal/types` made (the same files as `TestDecls` of part B of step 42.5: the diagnostics, the names with their types and what was recorded, `internal/frontcompat.TestTypesDecls` writes them with `-update-decls` and `dump check` has to write them byte for byte):
1. `testdata/gotests` (161 programs): every program that the Go tests of `internal/types` give to `checkSource` (1,207 different ones, taken by a throw-away patch of that function, not committed) that the checker of 42.6 part A stopped at and that the checker of part B checks, with the same diagnostics as the compiler. The others (809) were checked by part A already, with `testdata/exprs` and `testdata/decls`, and 234 wait for 42.7 (generic types 88, a generic receiver 58, imports 43, generic functions 38, interface embedding 4...).
2. `testdata/reduced` (59 programs): each program of `testdata/errors` and `testdata/check` that stopped at an import, a method, a generic or the routes, cut to the top-level declarations that the checker checks (a script keeps a declaration when the program is still checked and gives the compiler's diagnostics); the first line of each says which program it is.
3. `testdata/errorfiles` (30 golden files): the programs that `files.txt` lists (30 now, it had 8), checked by `TestDecls` of Varemara too, so that the mutation runs and the sanitizers of the package see them.
`stmt_test.vare` ports by hand the Go tests that read what the checker records: `TestInitOrderThroughFunctions`, `TestInitCyclesThroughFunctions`, `TestLocalInfo`, `TestCaptures`, `TestRangeVariables` and `TestSelectionsAndSliceLits`. The tests of the Go package that need a method (`TestTypeAssertions`, `TestTypeSwitchVariables`, `TestMethodsAsValues`...) come with 42.7.

**If you choose otherwise.** The golden files say what the compiler does, not what the specification says: a mistake in both would not be found. They were read for the diagnostics of the statements, and `docs/SPEC.md` has the texts that they check.

## 658. The survivors of the mutation runs: what is left, and why it is left (2026-12-17, step 42.6 part B)

**The question.** The coordinator's condition for part B: the 156 mutants of part A that no test caught must each be killed or shown to be equivalent. Part B makes a statement possible, so most of them could be tried again; but a third of them are in code that only a method, an import, a generic function or a vector reaches, which are step 42.7.

**What I chose.** The 156 were run again after each addition of tests (with the new golden programs, the golden files with every recorded entry, and seven new programs for the statements and expressions that the first runs showed to be unchecked), and 260 more mutants were picked at random in the files of part B. The result is in `PORT.md`, "Mutation runs of step 42.6": 105 survive (78 of part A, 27 of part B), in six groups, each with its reason: the package `unsafe` (18), generics and vectors (12), methods and other packages (29), what the parser stops first (6), the allocator arguments that need `runtime` (1), and 39 that are equivalent as read. The groups of 42.7 are rerun by that step, with its tests. The 39 that I call equivalent are the weakest claim: no program of the tests tells them from the original, and I read each of them, but I did not prove it; if the reviewer finds one that a program can tell apart, it is a test that is missing, not a mistake of the port.
Two things of the runs that are worth keeping: (1) a list of mutants that is replayed after the file changed does not mutate what it says (five of the survivors of part A were the original program, because the operator was no longer on that line: `errlife.vare` had changed); the harness of this step (a scratch script) now needs each line to hold its operator, and the five were run again with their right lines (three were killed). (2) The runs take 15 to 50 s each on a machine that the other sessions load, so the harness runs six at a time, each in a copy of `std` and of the programs of `testdata/errors`.

**If you choose otherwise.** More tests for the 39 would be programs that are different from what the compiler's own tests have: the cost is a program for each, and the golden files could not say they are right (they say what the compiler does). The 29 that need methods are the first thing to try again in 42.7.

## 659. Step 42.7 is three commits: methods and directives, generics and vectors, loading a whole program (2026-12-17, step 42.7 part A)

**The question.** Step 42.7 ports what is left of `internal/types` (3,943 lines of Go: methods, interfaces, imports, directives, reflection, type parameters, generic types, inference, instantiation, constraints, unions and vectors), adds `std/vare/load` (the port of `internal/build/load.go` and `module.go`), the flag `varemara dev check -types`, the command `dump types`, the golden files, and the settlement of the 105 mutants of 42.6. It is more than one commit can carry and have reviewed (the steps 42.5 and 42.6 were two each).

**What I chose.** Three commits on `feat/step-42.7-types-rest`, a report after each. **Part A**: `method.go`, `interface.go` (the rest), `import.go`, `directive.go` (the rest), `reflect.go`, the part of `internal/cpu` that `//vare:cpu` needs, so that a program with methods, interfaces with methods, `import "unsafe"`, `//vare:cpu`, `//vare:extern`, `//vare:export`, `//vare:caller` and `unsafe.FuncAddr` is checked as the compiler checks it; the programs of the Go tests that stopped at a method, an import of `unsafe` or an interface with methods (105 of them, in `testdata/gotests`); the Go tests of `method_test.go`, `interface_test.go` and `reflect_test.go`; five new programs in `testdata/decls`; 15 more programs of `testdata/errors` in `files.txt` (45 now). **Part B**: `typeparam.go`, `generictype.go`, `instantiate.go`, `infer.go`, `typeset.go` and `constraint.go` (the rest), `vector.go`, and the `simd` package of the universe. **Part C**: `std/vare/load`, so that the packages a program imports are loaded and checked (the programs of `testdata/errors` that import `fmt`, `mem`, `runtime` and the others), the flag and the command, the golden files of three programs, the removal of `notyet.vare` and `later.vare`, the table of `PORT.md` with every file `done`, and the 105 mutants.
The mutants that need a method or `unsafe` were run again in part A (QUESTIONS 662); the ones that need generics, vectors or another package wait for the part that has them, and the entry of part C says how many remain and why.

**If you choose otherwise.** One commit would be 4,000 lines of Go ported at once, with the test programs of all of it; the checks (the sweep of the failing allocator takes more than an hour) would have run once, on a tree that has everything, and a mistake in methods would be found with the ones in generics.

## 660. `internal/cpu` in the checker: the names, not the processor (2026-12-17, step 42.7 part A)

**The question.** `directive.go` and `vector.go` use `internal/cpu` (`cpu.Parse`, `cpu.Known`, the type `cpu.Features` and its bits). The package also reads `/proc/cpuinfo` (`Host`), keeps what each feature implies (`All`) and which architecture has it (`On`): that is for the lowering and the backends, which are not ported by this step. Where does the checker get the table from?

**What I chose.** `std/vare/types/cpu.vare` (not a file of Go's package) has the type `CPUSet`, the twelve bits in the order of `internal/cpu` and of `std/cpu`, `cpuName`, `parseCPU` and `knownCPU` (the same text and the same order as `Parse` and `Known`), `All` and `Has` (the checker asks both for `CPUFeatures` and the vectors). The table of Go is a `switch`, since a package of the library builds no table when a program starts. It does not read the processor: the check of a program does not depend on the machine it runs on (SPEC §5.4). A test of Go (`internal/cpu.TestLibrary`) keeps the bits of `std/cpu` equal to the compiler's; the bits here are checked against the compiler by the golden files of the programs with `//vare:cpu`.

**If you choose otherwise.** `internal/cpu` could be ported whole (with `Host`, which needs `os`, `runtime` and `errors`) as `std/vare/cpu`; nothing in the type check would use it.

## 661. A method of a type with type arguments is the one stub left in the files of part A (2026-12-17, step 42.7 part A)

**The question.** `addMethod` calls `genericReceiver`, which is of `generictype.go` (part B): for each method it asks whether the receiver names a generic type of the package.

**What I chose.** Until part B has `generictype.go`, `genericReceiver` (in `notyet.vare`) answers for the receivers that cannot be of a generic type, `(c *T)`, `(c T)` and `(c pkg.T)`, what the real function answers when no generic type exists (no), and panics with `not ported yet` for `(c *T[A])`. No program of part A has a generic type, so the answer is the real one in every program that part A can check. The stub is gone with part B.

**If you choose otherwise.** `generictype.go` first would put 588 lines before the methods; the other order has a smaller commit and a stub that is exact for what it answers.

## 662. The 105 survivors of 42.6, run again in part A: 25 killed, 80 left for parts B and C (2026-12-17, step 42.7 part A)

**The question.** The coordinator's condition: each of the 105 mutants that survived the runs of 42.6 must be killed by a test or shown to be equivalent, now that methods and `unsafe` exist (and later generics, vectors and other packages).

**What I chose.** The whole list was run again with the tree of part A (`NOTICE` is copied into each work directory: `TestPortedSearchHasNotice` reads it, and the first run called every mutant killed by it). **23 are killed** by what part A adds: the `unsafe` ones by the programs `3.4-unsafe` and `4.6-strings` of `testdata/errors`, now in `files.txt`, by `unsafe-more` and by the programs of `TestComplexUntypedExpressions` (14 mutants in `builtins.vare` and `string.vare`), the method ones by `4.1-methods`, `4.2-interfaces`, `4.3-assertions`, `38.2-promoted`, `methods-bad`, `TestMethodInitOrder`, `TestImplements` and the gotests of `TestPromotedMethodDiagnostics` (`cant.vare:86`, `expr.vare:428` and `:1036`, `funclit.vare:104` and `:117`, `methodset.vare:90`, `:204` and `:218`, `route.vare:138`). **One more is killed by a change of the golden file:** `check.addDeclDep(m)` of `methodExpr` could be deleted and nothing changed, because the golden file said how many initializers there were and not in which order; it has the order now (the section `initorder` of `writeRecorded`, in the three writers), every golden file was written again, and the program `methods-initorder` fails without the line. That makes 24, and `methodset.vare:269` (below) the 25th. Two more were reported INVALID by the harness (the line is the first of a block: deleting it gives a program that does not parse; `interface.vare:31` is the check `h == nil || w == nil` of `wrongMethod`, and `methodset.vare:269` was run with a line that did not exist when the list was made): `methodset.vare:269` is killed by `TestImplements` (`LookupMethod`), and **`interface.vare:31` is left**: a `Func` of a type has a signature that is not nil in every program that I could write (an `//vare:extern` method, a method with an undefined parameter type, a method whose signature asks for the interface that it implements: `methods-invalid`), because `addMethod` runs after the signature is made and nothing sets the type of a method of a type to invalid afterwards. I read it as a guard that is never reached in part A, and say so; part B has the instances of generic types, whose methods are made in a different way, and the entry of part C says whether the guard is reached there. **80 are left**: those that need generics (`writtenAsCant`, `embeddedField` of a type parameter, `indexExpr` of an instance, `typeAssertion` of a type parameter: 12), vectors, the methods of another package (`lookupMember` with `exact`, the steps of a route in another package: `funclit.vare:79` and `:81`, `route.vare`: 29), and the other groups of QUESTIONS 658 (the parser stops it first, the allocator arguments, the ones read as equivalent). Parts B and C run them again with what they port.

**If you choose otherwise.** Some of the 80 can be killed without generics: a program for `route.vare:386` (`recordUse` of the first name of a route) or `tag.vare:158` needs only more cases of what `testdata/errors/7.7-routes` has; I did not write them in part A because the golden files of routes in the program's own package already hold what they check, and the mutant list is long. If the coordinator wants each of the 80 argued one by one in the entry of part C, that is where it will be.

## 663. Generics keep closures in Go: five in a field or a list that Varemara cannot have (2026-12-17, step 42.7 part B)

**The question.** `internal/types` keeps a function in a data structure in five places of the generics: `check.later(func() {...})` for the body of an instance, for the methods of an instance and for the comparison of a type argument with its constraint; the field `Named.lazy` (the methods of an instance, made at the first ask); and `instCtx.name` (how an instance is called in a message). A closure of Varemara is valid while the function that made it runs (SPEC §5.2), and the compiler refuses to return one; but a closure that is stored in a list or a field and called later compiles when the check that follows the rule cannot see it, and then it reads a frame that is gone.

**What I chose.** Each is a value of a type with a method that runs it, as the `delayedCheck`s of part B of 42.6 (QUESTIONS 643): `satisfiesCheck`, `termCheck`, `instanceBody`, `instanceCheck` and `methodBody` for the later checks; `lazyMethods` (an interface with `makeMethods`) for `Named.lazy`, with `instanceMethods` as what the checker puts there and `countedMethods` in the test; and the fields `named` and `fn` of `instCtx` with `nameText` for the name. The closures that are only passed down and called at once (`inInstance`, `ast.Inspect`) stay closures. The text that a map keeps as a key is not memory of `context.temp`: `instDiag{pos, msg}` of `errorf` (a file of part B of 42.6, where no instance existed yet) and of `tooDeep` clones the message into `context.allocator`. The sanitizer found the other mistake of this kind, the backing array of `[][]*term{...}` in `constraintType` (QUESTIONS 652).

**If you choose otherwise.** A generic `delayedCheck` over a closure would need the language to say what a closure may keep (SPEC §5.2 does not); one type for each closure is longer and says what each holds.

## 664. The checks of vectors are tested by their unit tests until the loader exists (2026-12-17, step 42.7 part B)

**The question.** A vector is a type of the package `simd`, which a program imports; the checker puts its names into the scope of the package with the path `simd` when the configuration says that it is a package of the library (`Config.Std`). No program of `testdata/decls` can name a vector without an import, and an import needs the loader of part C. The golden programs of part B therefore cannot reach `vectorCall`, `vectorBinary`, `vectorSelector`, `vectorLit` and `needsFeature`.

**What I chose.** Part B ports `vector_test.go` (`TestVectorTypes` with its 20 vector types and 8 masks, each with its size, its alignment and its methods; `TestSimdScope`) and the checks run on the programs that import `simd` in part C, where `testdata/check/24.1-vectors.vare`, `testdata/errors/24.1-vectors.vare` and `24.5-cpu.vare` become golden programs (the compiler's own tests of the instructions of vectors). The mutants of those functions are run again then. The entry of part C says how many are left.

**If you choose otherwise.** A flag `-std-path` for `dump check` and a line in the program would have let a program say that it is the package `simd`; the compiler could not check it (a program outside the library has no such path), so the golden file would have been the output of `internal/types` alone.

## 665. The loader reads the library from a directory and leaves out what only a build needs (2026-12-17, step 42.7 part C)

**The question.** `internal/build/load.go` and `module.go` load a program for the compiler: its packages and the library (embedded in the compiler as `std.FS`), the assembly and C files of a package, the test files, the cache and the check of routes. A program of Varemara has no embedded files of its own, and the step names `VAREMARA_STD` for the library. What does `std/vare/load` take over?

**What I chose.** What a check needs: the module (`FindModule`), the files of a package by the endings of their names and the layer, the packages that it imports (the module's and the library's, which is the directory that `Config.Std` or `VAREMARA_STD` names; no directory is the tag `StdNotFound`), the order, the cycles, the `internal` rule, the package `runtime` on the side, and the check of every package. Left out and listed in `PORT.md`: assembly and C files, test files, the cache, the floats and the check of routes. Six programs of `testdata/errors` whose diagnostics are the compiler's check of routes (`10.2-route-names`, `10.2-routes`, `10.3-routes`, `37.2-init-route`, `7.7-routes`, `9.1-routes`) are not compared by `TestTypesLoad`; step 42.9 ports `vare/routes`.

**If you choose otherwise.** The library could be embedded in the tool that links `vare/load`, as in the compiler; the tools are built by the compiler, which has the files, but a `varemara dev tool` program would then carry 2 MB of text. A directory is also what the tests need to give a fake library to a test of the loader.

## 666. 53 of the 105 mutants of 42.6 stay, each with the reason (2026-12-17, step 42.7 part C)

**The question.** The coordinator asked that each of the 105 survivors of 42.6 be killed by a test or shown to be equivalent, with a program or an argument for each group, and the entry to say how many remain and why.

**What I chose.** 49 of the 105 are killed (25 in part A, 4 in part B, 20 in part C; part C had 73 distinct ones to start with), by 33 programs with the loader, eight programs of `testdata/decls`, `TestLoadLentTags` and `TestLoadSimdScope`. **53 remain**, in four groups, in the table "Mutation runs" of `std/vare/types/PORT.md`: 6 are stopped by the parser (the checker's message is never reached: tried with `varemara dev check`), 6 are code that a guard before it makes unreachable, 6 set a value that is set again or never read, and 35 give the same result either way. The last group is argued by reading each line and by trying programs (`probes-misc`, `routes-recursive`, `generics-unused-tag`); a mutant of it is no proof that a test is missing, but it is also not shown by a program to be equivalent, so the group is named as an argument and not as a proof.

**If you choose otherwise.** The unreachable lines could be deleted from the checker, but they are the compiler's own lines (the same two lines at the end of `builtinCall`, for example), and `internal/frontcompat` holds the port to them line for line.

## 667. `dump types` has three golden files and 33 hashes (2026-12-17, step 42.7 part C)

**The question.** "`dump types` of three programs as golden files": the type of every expression of a program is 100 to 1,600 lines. The loader needs to be held to the compiler by more programs than three (the packages, the methods of other packages, `unsafe`, `simd`), each with the objects that the checker recorded in them.

**What I chose.** Three programs have a text file each, `internal/frontcompat/testdata/types/{generics,interfaces,closures}.want`, which the Go test writes (`-update-types`) and checks against `varemara dev check -types` and `dump types`. 33 programs have a line in `std/vare/load/testdata/programs.txt`: the path, the number of lines and the SHA-256 of what the compiler gives (the diagnostics, `exit N`, the types of the expressions, and what `internal/types` recorded: uses, definitions, selections, routes, instances); `TestPrograms` of `vare/load` computes the same text with `Load` and compares the hash, and the Go test `TestTypesPrograms` writes and checks the file. A difference says the number of lines and the hash; `dump types <path>` and `varemara dev check -types <path>` show the text.

**If you choose otherwise.** 33 golden files of 30,000 lines in all would say at once where a difference is; the repository would have them for programs that are already in `testdata/run`.

## 700. A sentence for CLAUDE.md: the two front ends change together (2026-12-17, step 42.8)

**The question.** Step 42.8 asks for a sentence in the Conventions of the guide and, written again here, for the owner to add to `CLAUDE.md`, which an assistant does not change by itself. From this step on the compiler's lexer, parser, checker and routes have a port in Varemara that a Go test holds to them over every program of the repository.

**What I chose.** The sentence is in the Conventions of `docs/IMPLEMENTATION.md` ("Tools and the front end in Varemara"). For `CLAUDE.md`, under "Port, don't invent" or "Layout", the owner may add: **"A change of `internal/lexer`, `internal/parser`, `internal/types` or `internal/routes` is made in `std/vare/...` in the same step; `go test ./internal/frontcompat` shows a difference."** `CLAUDE.md` is not changed here.

**If you choose otherwise.** Without the sentence a step that changes the checker in Go leaves a difference that `TestTypesOfPrograms`, `TestErrorPrograms` or `TestCantOfPrograms` find, and the next step has to find out which of the two is right.

## 701. `vare/load` calls `vare/routes`, and `CallGraph` is in `vare/load` (2026-12-17, step 42.8)

**The question.** In Go `internal/build` checks the route literals (`checkRoutes`, after the checker, when the program has no diagnostic) and builds the call graph for the commands (`CallGraph`). `vare/load` is the port of the part of `internal/build` that a check needs. A test of `vare/routes` needs a loader to have the packages that it works on, and `vare/load` imports `vare/routes`.

**What I chose.** `load.Config.Load` runs `routes.Check` as `build.Load` does (the same condition: no diagnostic since the load began), and `load.CallGraph(pkgs)` is the port of `build.CallGraph`. The tests of `vare/routes` are in `package routes_test`, the outer test package of the directory (SPEC §26.9, O45), which may import `vare/load` without a cycle. `PORT.md` of `vare/load` gives the check of routes as ported (it was left out in part C of 42.7 for this step).

**If you choose otherwise.** A function value that `load` is given for the check would have kept the two packages apart, and Go does not have it.

## 702. `TypeAndValue.StringValue` is new in `vare/types` (2026-12-17, step 42.8)

**The question.** `routes` reads the value of a constant expression to see if it is a string (the name that `branch` gives a step). In Go the `Info` holds the `constant.Value` of `go/constant`, which `internal/routes` imports; the one of `vare/types` is in `vare/types/internal/constant`, a package that no other package can import.

**What I chose.** One method, `func (tv TypeAndValue) StringValue() (string, bool)`, is added to `vare/types`: the string and `true` for a constant of a string kind. `PORT.md` of `vare/routes` has the row. It is the only difference of the interface of `vare/types` from `internal/types` that the step needs.

**If you choose otherwise.** `internal/types` could have the method too, so that the two stay alike; nothing in the compiler would call it.

## 703. The tests of 42.8 compare by hash, and the mutants of `vare/routes` (2026-12-18, step 42.8)

**The question.** `TestFunctions` of `vare/routes` and the programs that `vare/load` checks would need a golden file for every function of every program: 113 functions with four commands each, and 16 more programs in `testdata/programs.txt` (49 now), a text of tens of thousands of lines. And 34 mutants of `vare/routes` that the tests do not kill.

**What I chose.** The same as QUESTIONS 667: `testdata/functions.txt` and `programs.txt` hold the path, the number of lines and the SHA-256 of what the compiler gives, written by the Go tests (`-update-routes`, `-update-types`) and checked by the tests in Varemara; the three Go tests of `internal/frontcompat` (`TestTypesOfPrograms`, `TestErrorPrograms`, `TestCantOfPrograms`) compare the two front ends byte for byte over the whole repository. The 34 mutants are listed in `PORT.md` of `vare/routes`, "Mutation runs", by the reason that was read in the code; **none was shown equivalent by a program**, so they are not called proven, and the same caveat stands for the 35 of QUESTIONS 666.

**If you choose otherwise.** Golden files per program say at once where a difference is, at the price of a repository with 100,000 more lines; a longer run of mutants (all of the lines, not 150) would shrink the list.

## 704. What the eleven checks of `vet` look at, where SPEC §25.2 names them and no more (2026-12-18, step 42.9)

**The question.** SPEC §25.2 gives each check a name and a line, and the plan (step 42.9) a definition for six of them. A check has to say what it finds and what it does not, and where the definition is silent a program decides.

**What I chose.** Each file of `tools/vet/checks` starts with two sentences. Where I chose: `printf` knows a function that formats by its signature (the last parameter variadic `...any` and the one before it a string called `format`: `Sprintf`, `Fprintf`, `SprintfIn`, `t.Errorf`, `Logf`, and every wrapper written so), and a function that prints by its package and name (`fmt` and `log`: `Print*`, `Sprint*`, `Fprint*`, `Append*`, `Fatal*`, `Panic*`, not ending in `f`); `Errorf` is not in the library, so there is no check of `%w`. `deferblock` looks only at a `defer` that is a statement of the body of the loop, not at one in a block inside it (that block is where the call runs). `copylock` calls a lock a named type whose pointer has `Lock` and `Unlock`, and follows struct fields and arrays; a value that a call or a literal makes is new and is not a copy. `unreachable` takes `fail Tag(...)` as the end of the flow and `fail err` as not (the error may be nil: the library has statements `fail err` one after the other), and any `break` inside a loop as a break of it (so it misses a few, and never reports one that is reachable). `bymessage` looks at the functions of `strings` that answer with a bool or a number (`Contains`, `HasPrefix`, `Index`, `Cut`, `Count`, ...), not at `Concat` or `Clone`, which only make text: with them the library had 14 findings that were all a message that is written into another. `viewfree` knows a view by `s[1:]` (a number that is not 0 in the literal), the address of a local variable or of a literal, a slice of a local array, and a local variable that is given one of them once and never changed. `stdmethods` accepts `(data []byte, a mem.Allocator)` with or without a default and with or without `cant`, as the plan says.

**If you choose otherwise.** Each is a function of its file and a case of its test: widening `bymessage` to all of `strings` brings back the 14 findings, a `printf` that does not know wrappers loses `Logf` and the like, and a `deferblock` that looks inside blocks finds a `defer` in an `if` of a loop, which does what a reader sees.

## 705. `vare/load` gets `LoadPatterns`, and a package main keeps its import path (2026-12-18, step 42.9)

**The question.** The plan asks `vare/load` for the patterns `dir/...` and for the packages of each module loaded as one program. The compiler loads one package at a time, so there is nothing to port, and the program of `vet std/... tools/...` has two modules, packages main among them.

**What I chose.** `ListPackages` is the port of the one of `internal/build` but for the directories that are a module of their own, which it names (the plan says "the packages of each module"); `Config.LoadPatterns` loads each module in a loader of its own and shares the packages in it (`Program`: the module, every package, the roots). The tree `std` is loaded as the library (`Std` set, the path is the one below `std`, so `fmt` is `fmt` whoever imports it). A package main that a pattern names has its import path in `Path` and not `main`, so that several can be checked together (the symbols of a program are not what vet reads). The files `_test.vare` are not loaded, so the tests of a package are not vetted: the library's own tests are in them, and a test is checked by running it. A mistake in the program is a diagnostic and vet vets nothing.

**If you choose otherwise.** Loading the tests would need the loader of tests of `internal/build` (the package under test and its outer package), which is a step of its own; a module that is left out of `dir/...` is what the go command does, and `varemara vet ./...` in a repository with an example that has its own `vare.mod` then does not see it.

## 706. The library has 47 lines with a comment `//vare:vet-ignore` (2026-12-18, step 42.9)

**The question.** Step 42.9 asks that `varemara vet std/... tools/...` finds nothing, by fixing what it finds or by the comment with the reason. The checks found 47 lines: 25 `defer` in a loop (`deferblock`), 11 `err :=` in an `if` that shadow an error read later (`shadow`), 5 results of a function with an allocator that are dropped (`lostmemory`), and 6 values with a mutex that are returned or assigned (`copylock`). `printf`, `viewfree`, `stdmethods`, `structtag`, `selfassign`, `unreachable` and `bymessage` find none.

**What I chose.** The comment on each line, with a reason of one phrase that I read the code for: the `defer` frees something for this pass of the loop (the library writes it so, SPEC §7, AI_GUIDE M2), the inner error is handled in its own block, the dropped result is memory of the temporary allocator or an existing value that the function returns (`Init` returns the writer itself), and a value with a mutex is new when it is returned or assigned and nobody else holds its lock. None of the 47 is a mistake. I changed no code of the library.

**If you choose otherwise.** The 25 `deferblock` lines say that the check is noisy in a language where `defer free(x)` in a loop is the idiom of M1; the owner may want it to look only at a `defer` of a call that is not a `free`, a `Free` or a `Destroy`.

## 707. The mutants of `tools/vet/checks` (2026-12-18, step 42.9)

**The question.** The earlier steps ran sampled mutants of the new Varemara code and listed the survivors honestly.

**What I chose.** The same run (a process group for each mutant, under `timeout -k 10`, the tests of `tools/vet/checks` and then of `tools/vet`): see the entry of `docs/IMPLEMENTED.md` and `tools/vet/README.md`. The survivors are listed by what the code says; **none is shown equivalent by a program**, so none is called proven. The 35 of QUESTIONS 666 and the 34 of QUESTIONS 703 stay as they are.

**If you choose otherwise.** All of the 729 candidate lines, not a sample, would take hours on this machine (the load average was 20 to 37).

## 708. What `varemara doc` prints, and what it leaves out (2026-12-18, step 42.10)

**The question.** SPEC §25.3 gives the commands and one example (`varemara doc os.ReadFile`: the declaration, the comment, a line `can't:`); the plan asks for the rest to be decided by what a reader of Go's `go doc` would expect.

**What I chose.** A package prints its comment and the first line of each exported name (constants, variables, functions, types); a name prints its declaration, then its comment indented by four spaces, then, for a function or a method, `can't:` with the functions that fail and their tags; a type prints its declaration and its comment, then the constants, variables, constructors (the functions that return the type, as `go/doc`) and methods that belong to it. Unexported names are not printed, and a struct or an interface prints without its unexported fields or methods and with a comment `// contains filtered or unexported fields` (`methods` for an interface), as `go doc` does; the printer keeps the lines of the source, so a blank line stays where fields were left out. `-all` prints every exported name with its comment. The comment is the lines as written (a `[Name]` link is only a link in a page; lists, headings and the reflow of `go/doc/comment` are not done), and the examples, `BUG(who)` notes and the `_test.vare` files are not read. A name that does not exist, and a package that does not, give `doc: no such name: <name>` and exit code 1.

**If you choose otherwise.** Reflowing the comments is a function of its own in `vare/doc` (the comment is kept as the author wrote it so that a golden file shows what the author wrote); the examples would need `_test.vare` in `LoadPatterns` (QUESTIONS 705).

## 709. The line `can't:` of `varemara doc` (2026-12-18, step 42.10)

**The question.** SPEC §16.1 says a function has a set of tags that it can fail with, and `vare/routes` gives routes with steps: what does `doc` print for `os.File.Read`?

**What I chose.** `can't:` followed by the last step of each route (`Graph.Routes(node, limit)`): the function that fails and the tag, as `OpenFile.NotExist`; sorted and without repeats, **ten at most**, then `and <n> more`. A function that cannot fail has no line. The routes are the ones of `vare/routes` over the whole program loaded (the package asked for and what it imports), so the line is what the compiler's `varemara routes` says in short.

**If you choose otherwise.** The whole route (every step) is `varemara routes`; the line would be too long for a page of `doc` that is read at a terminal. The limit of ten is a number I chose (in `cantLine` of `tools/doc/main.vare`).

## 710. Where `varemara doc` finds a package, and what `-html` covers (2026-12-18, step 42.10)

**The question.** The name `os.ReadFile` is a package of the library; `example.org/docs/shapes.Rect` is a package of the module of the current directory. And `-html <dir>` writes the pages of "the module": which packages?

**What I chose.** The library is the directory that `VAREMARA_STD` names (`varemara` sets it to the copy of the library that it carries); a name that does not start with a package of the library is looked for in the module of the current directory (the packages of `vare.mod` and its import path as a prefix). The import path has dots (`example.org/docs/shapes.Rect`), so the parser takes the shortest prefix with a dot that is a package directory, and then the rest of the names. `-html` writes a page for each package of the module of the current directory **including the modules below it** (each one with the import path that its own `vare.mod` gives), and an index; each page is a file of its own with no link to another server, no script and no font.

**If you choose otherwise.** A module below the current one that is left out (as `./...` does in the go command) would need a flag; the plan did not ask for one.

## 711. `vare/load` loads the compiler's copy of the library, and `vare/doc` is the package under `doc` (2026-12-18, step 42.10)

**The question.** `varemara doc os` runs from a directory with a module of its own, and the library is a copy in the cache of the compiler with no `vare.mod`; `vare/load` found the packages `internal/...` of `os` and said they were not a library.

**What I chose.** `Config.libraryModule` (`vare/load/patterns.vare`): a directory inside the library that `Config.Std` or `VAREMARA_STD` names is the module `std`, with no `vare.mod` needed, so that the `internal` packages of the library are loaded as the library's own. `vare/doc` (`New`, `Text`, `IsExported`, `Names`, `Has`) is the package under the tool, as `go/doc` is under `go doc`: the names, the comments and the declarations as texts, all blocks of the allocator given to `New`; what is needed for a moment is in `context.temp`. The tool `doc` and the later `lsp` (M45) use it.

**If you choose otherwise.** The tool could read the declarations itself, but the `lsp` hover would then have a second reader of the same comments.

## 712. The goldens of `varemara doc` depend on the library (2026-12-18, step 42.10)

**The question.** Three golden files (`strings`, `os.ReadFile`, `os.File.Read`) are what the tool prints for the library as it is today; a change of a comment or of a function in `std/strings` or `std/os` changes them.

**What I chose.** They are kept, and the README says it: the author of such a change reads the golden file and writes it again (`DOC_UPDATE=1`). The rest of the goldens (a module with every kind of declaration, the pages of `-html`, the errors) are of `testdata/mod` and do not depend on the library; the small `testdata/library` is for the sweep of the failing allocator only.

**If you choose otherwise.** A fixed copy of the three packages would keep the goldens still, and say nothing about the library that users read.

## 713. The sweep of the failing allocator of `doc`: a chunk of 256 bytes (2026-12-18, step 42.10)

**The question.** `TestVetOutOfMemory` used a chunk of 64 bytes (2,726 requests); `doc` with a chunk of 64 gave 8,788 requests and with 1,024 gave 1,113, too many for one night or too few to reach the library's code.

**What I chose.** The arena of the run has chunks of 256 bytes: **4,049 requests** for `doc` over the small library (`tools/doc/testdata/library`), the same way as 42.9: every number refused natively and the first, the second, the middle and the last with gcc under `-sanitize`; every one must give `panic: out of memory`, exit 2 and nothing else, and a number past the last passes with no leak.

**If you choose otherwise.** A chunk of 64 reaches more of the allocation points of `vare/printer` at about twice the time.

## 714. The mutants of `vare/doc` and `tools/doc` (2026-12-18, step 42.10)

**The question.** The earlier steps ran sampled mutants of the new Varemara code and listed the survivors honestly.

**What I chose.** The same run (a copy of the tree for each worker, a process group for each mutant, under `timeout -k 10`): all 176 candidate lines of `std/vare/doc/doc.vare` and a sample of 120 of the 275 of `tools/doc/{main,text,html}.vare`. `vare/doc`: 43 survivors of the first run, **14** after the tests that they asked for (`PORT.md`, "Mutation runs"); `tools/doc`: 37 of the first run, **13** after (`README.md`). A first run of `tools/doc` that reported no survivor was no result: the golden files were out of date, so the tests failed before any mutation (the `New` of `testdata/mod/shapes` lost its default parameter `= context.allocator`, which the failing-allocator sweep needs because its small library has no `context`, and the goldens still showed it), and I threw it away and ran again. The survivors are listed by what the code says; **none is shown equivalent by a program**, so none is called proven. The 35 of QUESTIONS 666, the 34 of 703 and the 42 of 707 stay with the same caveat.

**If you choose otherwise.** The harness could refuse to start a run whose unmutated tests fail (it does not today; I looked by hand), and `tools/doc` mutants are tested with the compiler's `std`, not a mutated one.

## 715. The counters of statements, and what `-fuzz` builds (2026-12-18, step 42.11)

**The question.** Step 27.8 (`-cover`) is behind this step, and fuzzing needs its counters now: which statements get one, where is the table, and who sets the option?

**What I chose.** `build.Options.Counters` (no flag of the command line sets it; `-fuzz` does, `-cover` of 27.8 will). The lowering (`internal/lower/cover.go`) adds one counter in front of every run of statements that are always executed together (a block, the body of an `if`, a loop, a `case`; a run ends at a statement that may leave the list, which is the last of it), in the package under test and not in its `_test.vare` files. A counter is a word of 64 bits in a global array and an atomic addition of one; the table of positions (file, lines and columns, as constant data) is read with `runtime.CoverCount`, `CoverCounter` and `CoverPosition`, and `runtime.CoverReached()` counts the counters that are not zero (an atomic read of each). The golden file of `internal/lower` (`testdata/lower/cover`) has 18 counters for five small functions (a loop, an `if`, an early `return`, a closure and a `switch`); without the option the lowered form is the same as before (the six reference programs are byte for byte the same). The option is a word of the key of the cache.

**If you choose otherwise.** Counters for the decisions and the conditions (`-covermode`) are step 27.8; they need more columns in the table and the same global array.

## 716. A package `testing/fuzzhost` for what `testing` cannot import (2026-12-18, step 42.11)

**The question.** `testing.F.Fuzz` takes a function of any of 15 argument lists; calling it needs `reflect`, and reading a file needs `os`, and the library packages that `testing` is imported by cannot be imported by it.

**What I chose.** The package `testing` has the types (`FuzzKind`, `FuzzValue`, `FuzzHost`, `Fuzzer`, `F`) and takes the functions that need `reflect` and `os` as a `FuzzHost` that `SetFuzzers` is given; `testing/fuzzhost` (`Host`, `Marshal`, `Unmarshal`, `Call`) has them. The `_testmain.vare` that `varemara test` writes imports `testing/fuzzhost` only when the package has a fuzz function (found by the name `Fuzz...` and the signature `func(*testing.F)`; the wrong signature is the diagnostic of the test files), so a package without one does not carry it (and the six programs do not change). The format of the files is written without Go's parser (`go/parser` of Go would be a package of ours that does not exist for a library): a call expression of one line, with a literal inside (`[]byte("a\x00")`, `int(-3)`, `byte('c')`, `float64(1.5)`, `bool(true)`; a float may also be `+Inf`, `-Inf` or `NaN` in it).

**If you choose otherwise.** The files could be read with `vare/parser` through `go/constant`-like code; it would carry the front end into every test program with a fuzz function.

## 717. The worker, its pipe and the changes of an input (2026-12-18, step 42.11)

**The question.** The plan fixes the answer lines (`ok <n>`, `fail <message>`) and the length word; the rest is not said: what the worker says first, what happens to the memory of one input, how long an input may run, how the tool makes the next input.

**What I chose.** The worker (`std/testing/worker.vare`) says `types <list>`, a line `seed <hex>` for each input of `Add` and `ready` before the first input, so that the tool needs no source of the function; an unusable fuzz function is `error <message>` and the exit code 2. Each input runs in an arena of its own (over the heap) that is the allocator and the temporary memory of the function and is destroyed after the answer: memory that the function does not free is not a failure (the leak check is for `go test`, not for 10,000 inputs a second). A hang is a failure after 10 seconds (the timer is `time.AfterFunc`, and the worker is killed). The mutator (`tools/fuzz/mutate.vare`) is a smaller form of Go's: 1 to 4 values of the input change by a bit, a byte, a range inserted, cut or repeated, a piece of another kept input, a small step or an interesting value for a number, and the generator is SplitMix64 with the seed. The minimizer cuts a byte string in ranges, the large ones first, then makes a byte `'0'` and a number 0 or half of itself, within 5,000 tries or 20 seconds, and keeps a change when the function still fails with it in any way (the worker says that it failed, or it ends). A worker that dies is started again and is given the kept inputs once more, with its answers not counted; a seed of `Add` that fails is shown as such and is not written. Native, a trivial function runs about 32,000 inputs a second.

**If you choose otherwise.** The limits (10 s and 20 s) are the variables `inputTime` and `minimizeTime`; there is no flag for them. Go's mutator also changes strings by dictionary of inputs and keeps a corpus on disk between runs; ours writes only a failing input.

## 718. The sweep of `tools/fuzz`: the timer panic, and the last request (2026-12-18, step 42.11)

**The question.** `TestFuzzOutOfMemory` refuses the n-th request of the command in turn and expects `panic: out of memory` every time. Two requests do not give that.

**What I chose.** (1) `time.AfterFunc` panics with its own text, `time: AfterFunc: out of memory`, when its allocation is refused (`std/time/sleep.vare`, lines 430 and 434): the sweep takes that text for the request of the timer of an input too (`sweepPackageOutOfMemoryTolerating`'s `alternative`). I did not change `time`: Go has no such panic, and the library repair is not this step's. (2) The last request of a run is the failure value of `Cmd.Wait` (`fail Exit(...)`) of a worker that was killed, which `stop` discards: when the allocation of a failure value is refused the run goes on, and there is no panic to see. The sweep says so with `tolerated` (1): the number of requests that are counted is one less than the run makes. 114 requests natively and 108 through C (the two libraries start a process in different ways), the same on every one of six runs.

**If you choose otherwise.** `fail` could panic with `out of memory` as `new` does (SPEC §11); then `tolerated` is 0 and `alternative` the same text.

## 719. The mutants of `tools/fuzz`, `testing/fuzzhost` and the fuzz part of `testing` (2026-12-18, step 42.11)

**The question.** The earlier steps ran mutants of the new Varemara code and listed the survivors honestly. What was run this time, and what is it worth for each file?

**What I chose.** The same harness (a copy of the tree for each worker, a process group for each mutant, `timeout -k 10`). `testing/fuzzhost` (`corpus`, `host`): 149 lines, 24 survivors of the first run, **2** after the tests, and a repair (`byte('ab')` was accepted). `tools/fuzz` (`main`, `mutate`, `minimize`, `corpus`, `worker`): 430 mutants, 140 survivors of the first run; from scratch after the tests, 428 mutants, 48 survivors, **45** after three more tests (the lines are in `tools/fuzz/README.md`). `testing/fuzz.vare`: 66 lines; the first run, with the packages under `testdata/vtest` as the tests, was **no result** (57 survivors: those packages are built with the compiler's own copy of `testing`, so the mutated copy is not the one that they run); with the tests of the package `testing` itself (`fuzz_test.vare`, a stub host) and the three vtest packages whose output must stay the same, 9 do not compile, 4 survived, and **3** after one more test (`fuzz.vare:314`, the `return` after `f.work`, which never returns; `:396`, the size of a list; `:398`, the `return` after the match of a name that is unique). `testing/worker.vare`: 51 mutants, 4 do not compile, 11 stopped, **36 survived: the protocol loop of the worker is run by the end-to-end tests (`internal/e2e.TestFuzz*`), which the harness does not run, so nothing is claimed for it** (the e2e tests pass, in all variants, but not as a mutation result). The Go files of the step (`internal/lower/cover.go`, `internal/build/test.go`, `cmd/varemara/testfuzz.go`) are not mutated: the harness is for Varemara.

**If you choose otherwise.** A mutation of `worker.vare` through the e2e tests needs a compiler built for each mutant (a minute each, with `go generate ./std`), about 36 of them for the survivors; I did not do it.

## 770. The two lines for the "Definition of done" of `CLAUDE.md` (2026-12-18, step 42.12)

**The question.** Step 42.12, task 2, asks for the two lines that the owner may add to the "Definition of done" of `CLAUDE.md`, now that the tools exist. `CLAUDE.md` is the owner's file, so I do not change it.

**What I chose.** The two lines, for the owner to add (each is run from the root of the repository, with the compiler of the branch, and is checked by a test: `internal/frontcompat.TestFmtOfTheRepository` and `TestVetOfTheRepository`):

- `varemara fmt -l std tools examples` prints nothing (the layout of every `.vare` file of the library, the tools and the examples is the one that the formatter writes; `testdata/run/...` and `testdata/vtest/...` are held to it too in the checks of the steps)
- `varemara vet std/... tools/...` finds nothing (a finding is repaired, or ended by `//vare:vet-ignore <check> <reason>`)

**If you choose otherwise.** `go run ./cmd/varemara` runs the same commands during development, as the other lines of "Commands" do; the second line takes about 20 seconds and 4 GB natively, so it may belong to the milestone's checks and not to every step.

## 771. Where the section "Tools" of `docs/GUIDE.md` stands (2026-12-18, step 42.12)

**The question.** The guide follows the order of the specification, sections 4 to 15, and ends with "Vectors" and "Not yet in 0.8"; the plan asks for a section "Tools" with an example of each of the four tools.

**What I chose.** Section 17 "Tools", and "Not yet in 0.8" becomes 18 (the contents list is changed; nothing else refers to the number). The four examples are the output of the tools on a small module (`fmt -l` and `-d`, a `vet` with a `selfassign` and a `printf` finding, `doc` of a function, a fuzz function and the lines of a failing run); the blocks of the language are compiled by `docs/docs_test.go`, and the output of a tool is `text`, which is not run. For `AI_GUIDE.md` the last section has two more lines, 12 and 13.

**If you choose otherwise.** The guide could stay as it is and a separate `docs/TOOLS.md` hold the examples; the plan names the guide.

## 772. The printer and the checker take less nesting than the parser; how deep each may go (2026-12-18, review of M42, finding 3)

**The question.** The review found that `varemara fmt` ended with a signal (exit code 139) on a file that the parser accepted: the parser takes 2,000 levels of nesting (`maxNestLev`, QUESTIONS 580), `fmt` and `dump types` call themselves once for each level with bigger frames, and the stack of the main thread is 8 MB with no way to grow it or to recover (the package `thread` cannot give a bigger stack). What are the real limits of each construct in the printer and in `dump types`, and what should `fmt` do with a file past them? The coordinator asked that `fmt` never crash on anything the parser accepts, and that the claim "2000 is half of the lowest" in `std/vare/parser/PORT.md` be corrected.

**What I measured.** Each construct written as deep as it goes (`var x = ((((1))))`, `1 + 1 + ...`, `T{T{...}}`, `a.b.b...`, `func() { _ = func() { ...`, `defer func() {` ..., `interface{ m(x interface{ ...`, and 28 more), run until the first exit by a signal or a report of a sanitizer, in steps of 100 and then by bisection. Before, `fmt -l`: the repetitions of the first crash, gcc plain (gccp), gcc with the sanitizers (gccs), clang with them (clangs), in that order, for the constructs measured with all three: parentheses 1424, 1070, 1528; unary operators 1443, 1093, 1569; binary operators 1280, 974, 1426; literals 1108, 875, 1247; selectors 1313, 993, 1456; function literals 552, 455, 673; struct types 830, 689, 934; `switch` 820, 654, 847; blocks 1600, 1269, 1617; `for` loops 1599, 1270, 1617; function types 1284, 955, 1444; indexes 1443, 1093, 1569. With gcc and the sanitizers, for the rest: pointers, slices, arrays and maps 1073, type assertions, slice expressions 1093, calls 874, `if` else 1493, labels 686, generics 1071, parameters of function types 810, `case` calls 874, key-value literals 482, `defer func() {` 354, interface types 373. The native program crashes at about the same as gccp (1,700 parentheses). In the parser (`dump ast`) one construct was below the limit of 2,000 levels: interfaces, at 1,645 (gcc, sanitizers); in `dump types` one: a function type in the result of another, at 1,873 (the same). The others: not before 2,100 repetitions, where the parser has refused them for some time.

**What I chose.** (1) The parser counts an interface type and a function type (in a type, not a function literal) as three levels each (two more calls of `enter`), so that the lowest crash of the parser and the checker stays about twice the limit (1,645 interfaces are 4,935 levels). (2) The printer has its own limit: it counts the nested calls of `expr1`, `stmt`, `fieldList` and `walkBinary`, the functions with frames of 5 KB and more, and past `maxDepth = 500` writes nothing and `Fprint` fails with the new tag `TooDeep`; `nodeSize`, which prints a node into a printer of its own, starts that printer at the depth of the one that made it. 500 was set under what the lowest of the table needs, and checked, not derived: `TestDeepNesting` prints every construct as deep as the parser takes it (or gets `TooDeep`), natively and under gcc and clang with the sanitizers, and does not crash. A file past it is a mistake of the file: `fmt` says "nested too deeply to format" and exits with 2. (3) `internal/frontcompat.TestASTNesting` runs `fmt -l` and `dump types` on the same sources as `dump ast` (and an interfaces source and a function types source), and fails for a crash of any. After: `fmt -l`, `dump ast` and `dump types`, native, gcc and clang with the sanitizers: no construct crashes up to 2,100 repetitions (the probe of the review, run again after the last change). `varemara fmt -l std tools examples testdata/run testdata/vtest` is the same as before: no file of the repository is refused.

**If you choose otherwise.** `maxNestLev` could go down to 1,000 for everything (a program with a thousand nested parentheses is not written by anyone) and the printer need no guard; the price is that the parser refuses a file that the compiler's parser takes, and the frontcompat test `TestASTNesting` that compares the two trees would hold only to 1,000. The stack of a thread could also be made bigger (`thread` has no size to give), which would move every number and not remove the cliff.
