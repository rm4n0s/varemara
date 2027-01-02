# The exceptions of strict C

The places where the C that `-strict-c` writes does not keep a rule of SPEC §22.11, each with its reason. `RULES.tsv`, beside this file, has the rules with what checks each; `internal/testutil` reads both (`ParseRules`, `ParseExceptions`), and `TestStrictC` of `internal/e2e` holds the C of every test program to them.

The file has two parts. The first is the list of the functions of the C library that a hosted program calls (SC-11), a line `` - `name` `` for each; a freestanding program calls none. The second has a heading `### E-<number>: <rule>, <where>` for each exception, numbered from 1, where `<where>` is the function of the backend that writes it, or the flag; the reason stands below it. Where the backend writes an exception into the C, the line has the comment `/* E-<number> */`; an exception that is a flag of the C compiler has its comment in the first lines of the file, beside the line that names the flags.

## The functions of the C library

The functions that the library of Varemara declares for a program that stands on a C library (`std/runtime/*_libc*.vare`, `std/c`), and those of `threads.c`. The list includes the Darwin resolver in `std/net` and the Security and CoreFoundation functions used by `std/crypto/x509`. A program has the prototypes of the ones that it calls. What a program itself declares with `//vare:extern` is its own and not on the list.

- `CFArrayAppendValue`
- `CFArrayCreateMutable`
- `CFArrayGetCount`
- `CFArrayGetValueAtIndex`
- `CFDataCreate`
- `CFDataGetBytePtr`
- `CFDataGetLength`
- `CFDateCreate`
- `CFErrorGetCode`
- `CFRelease`
- `CFStringCreateWithBytes`
- `SecCertificateCopyData`
- `SecCertificateCreateWithData`
- `SecPolicyCreateSSL`
- `SecTrustCopyCertificateChain`
- `SecTrustCreateWithCertificates`
- `SecTrustEvaluateWithError`
- `SecTrustSetVerifyDate`
- `_NSGetExecutablePath`
- `__errno_location`
- `__error`
- `_exit`
- `_setjmp`
- `abort`
- `accept`
- `accept4`
- `bind`
- `calloc`
- `chdir`
- `chmod`
- `chown`
- `clock_gettime`
- `close`
- `connect`
- `epoll_create1`
- `epoll_ctl`
- `epoll_wait`
- `eventfd`
- `exit`
- `faccessat`
- `fchdir`
- `fchmod`
- `fchmodat`
- `fchown`
- `fchownat`
- `fcntl`
- `free`
- `freeaddrinfo`
- `fstat`
- `fstat$INODE64`
- `fstatat`
- `fstatat$INODE64`
- `fsync`
- `ftruncate`
- `gai_strerror`
- `getaddrinfo`
- `getattrlistbulk`
- `getcwd`
- `getdents64`
- `getegid`
- `getentropy`
- `getenv`
- `geteuid`
- `getgid`
- `getgroups`
- `getpeername`
- `getpid`
- `getppid`
- `getpwuid_r`
- `getrandom`
- `getsockname`
- `getsockopt`
- `getuid`
- `if_indextoname`
- `if_nametoindex`
- `ioctl`
- `kevent`
- `kill`
- `kqueue`
- `lchown`
- `link`
- `linkat`
- `listen`
- `longjmp`
- `lseek`
- `mach_vm_read_overwrite`
- `malloc`
- `memcmp`
- `memmove`
- `memset`
- `mkdir`
- `mkdirat`
- `mmap`
- `munmap`
- `msync`
- `nanosleep`
- `open`
- `openat`
- `pipe`
- `pipe2`
- `poll`
- `posix_memalign`
- `posix_spawn`
- `posix_spawn_file_actions_addchdir_np`
- `posix_spawn_file_actions_addclose`
- `posix_spawn_file_actions_adddup2`
- `posix_spawn_file_actions_addinherit_np`
- `posix_spawn_file_actions_addopen`
- `posix_spawn_file_actions_destroy`
- `posix_spawn_file_actions_init`
- `pread`
- `proc_pidpath`
- `process_vm_readv`
- `pthread_attr_destroy`
- `pthread_attr_getstacksize`
- `pthread_attr_init`
- `pthread_attr_setdetachstate`
- `pthread_attr_setstacksize`
- `pthread_cond_broadcast`
- `pthread_cond_destroy`
- `pthread_cond_init`
- `pthread_cond_signal`
- `pthread_cond_timedwait`
- `pthread_cond_wait`
- `pthread_create`
- `pthread_mutex_destroy`
- `pthread_mutex_init`
- `pthread_mutex_lock`
- `pthread_mutex_trylock`
- `pthread_mutex_unlock`
- `pthread_self`
- `pthread_sigmask`
- `pwrite`
- `read`
- `readlink`
- `readlinkat`
- `realloc`
- `recvfrom`
- `recvmsg`
- `rename`
- `renameat`
- `rmdir`
- `sched_yield`
- `sendmsg`
- `sendto`
- `setitimer`
- `setjmp`
- `setsockopt`
- `shutdown`
- `sigaction`
- `sigaddset`
- `sigemptyset`
- `sigfillset`
- `sigismember`
- `sigtimedwait`
- `socket`
- `socketpair`
- `statx`
- `strlen`
- `symlink`
- `symlinkat`
- `syscall`
- `sysconf`
- `task_self_trap`
- `truncate`
- `uname`
- `unlink`
- `unlinkat`
- `utimensat`
- `wait4`
- `waitid`
- `write`

## The exceptions

A pointer may become a `void *` everywhere: C11 defines it for a pointer to any object, and nothing is claimed of what lies there. E-1 to E-11 and E-17 are the places where a `void *`, a pointer to another type or a number becomes a pointer.

### E-1: SC-6, convert (WhyInterface)

An interface holds values of many types in one word, the address of the value or the value itself, so the word is a `void *`. The code that takes the value out has compared the description of its type before, or was chosen by the Itab of that type: a method called through an interface, a type assertion, the functions `Hash` and `Equal` of a description. The Itab itself is a table of words, a description and then a function for each method.

### E-2: SC-6, convert (WhyFunction)

Two function values of one type may be different functions with different captured variables, so a function value is a word for the code and a word for what it captured (`env`). The caller gives the code the type of the function value; the code gives `env` the struct that the literal was compiled with.

### E-3: SC-6, convert (WhyBlock)

An allocator gives memory for values of any type, and so do the functions of the runtime for maps and dynamic arrays: they get the size and the alignment, and return a `void *`. It becomes a pointer to the type whose size they got, on the line that has the type.

### E-4: SC-6, convert (WhySource)

The program says it: a conversion through `unsafe.Pointer` (SPEC §14.4). The library has them where it works with the system, with memory and with the representation of values.

### E-5: SC-6, convert and strictAddress (WhyRuntime)

The compiler knows a context, a step of the route and the tables of constants as structs of its own, and the package `runtime` declares the same structs in its source. The two have the same fields, which the compiler checks (SPEC §21). The context holds the tree of `destiny` and the token of `cancel` as words, since the runtime knows neither package.

### E-6: SC-6, convert (WhyBytes)

The bytes of a value are read as another type of the same size: a struct converted to another struct type with the same fields (SPEC §5), a vector as one with elements of another width, a float as the integer with its bits in the metadata of an error, a pointer of a type that contains itself (`type Loop *Loop`), whose C type has an end somewhere.

### E-7: SC-6, convert (WhyArray)

A slice of an array that is reached through a pointer: the address of the array becomes the one of its first element, which C11 defines (6.7.2.1). Written as the address of the element it would read through a pointer that may be nil.

### E-8: SC-6, reflectCall and callShape

A call through `reflect` has its arguments in a table of words, and the address of the function as a word. The function that makes the call was written for the signature that the description of the function names (SPEC §16.5).

### E-9: SC-6, AsanHooks

What the program and the address sanitizer tell each other, in a program built with `-sanitize`: the address of a range of memory, rounded to the eight bytes that the sanitizer works with, and the text of a report, which C has as `const char *` and the runtime as bytes.

### E-10: SC-6, strictAtomic

An operation of `sync/atomic` works on memory that the rest of the program uses as a plain number or pointer, and C11 has atomic operations only on objects of an atomic type. So the pointer becomes one to the atomic type of the same number. C11 lets the two differ in size and alignment; the file asserts that they do not (`_Static_assert`), and gcc and clang give both the same bytes.

### E-11: SC-6, plainAddress (WhyNothing)

A struct without fields and an array without elements have no size in Varemara, and C11 has no such type. A field or an element of one is left out of the C, and its address, which a program may take, is worked out from the address of what it is a part of. Nothing is read or written there.

### E-12: SC-1, strictTypeDef

`//vare:packed` asks for a struct without padding (SPEC §5), for the bytes that a device or a file has. C11 has no way to ask for it; gcc and clang have the attribute `packed`. The file asserts the size of the struct and the place of every field.

### E-13: SC-1, foreignFunc

The tests of a package end a test at once by a jump back (SPEC §15). C11 has the macro `setjmp`, whose value may only be compared where it stands, and not kept. The runtime calls the function `_setjmp` of the C library by its name and keeps the value. On Windows it calls `vr_jump_save`. The C backend marks the generated result and control flags and the scalar locals that are accessed directly as `volatile` to preserve their values when the call returns again. A local whose address is taken keeps its pointer type.

### E-14: SC-1, -fno-strict-aliasing -fno-finite-loops

Two flags take away what C11 lets a compiler take for granted. C11 lets a compiler take it for granted that two pointers to different types point to different objects. The runtime looks at the same memory as bytes and as values, and so may a program with `unsafe.Pointer` (SPEC §14.4). The first flag takes that licence away. C11 also lets a compiler take it for granted that a loop comes to an end when its condition is no constant and it does no input, no output and no access that is volatile or atomic (6.8.5, paragraph 6). A loop of a program that never ends does not end (SPEC §7.1), and strict C leaves every loop through its condition (SC-4). Clang 23.1 at `-O2` leaves such a loop out in both C modes. The second flag preserves those loops in optimized builds and in strict C.

### E-15: SC-1, -ffp-contract=off

C11 lets a compiler work out a product and a sum as one operation, with one rounding in place of two. Varemara rounds each (SPEC §7.1). C11 has a line for it, `#pragma STDC FP_CONTRACT OFF`, which gcc does not know. With `-std=c11` the flag is the default of gcc and not of clang.

### E-16: SC-1, -fno-builtin

The functions of the C library are declared with the types that the source of the runtime has: `uint8_t` for `char`, `uint64_t` for `size_t`, `void *` for a struct of the system, and no `const`. C11 (7.1.4) wants the types of the header. The two are the same to a call on every target. With this flag the compiler takes none of the functions for one that it knows, so it neither compares the declarations nor leaves out a call: a block of memory that nothing uses is still asked for (SPEC §11.4). A release uses `-fno-aggressive-loop-optimizations` where available so that gcc does not infer a loop bound from an unreachable type switch case. It also uses `-fno-optimize-crc` where gcc knows it: the pass that it turns off makes a wrong program of right C (gcc 16.2). With the optimizer gcc also gets `-fno-inline-functions-called-once`: every function is `static`, and gcc would put one with a single caller into it, so that functions that call each other need many times the stack for each level. The object file of a freestanding program is built with `-fno-tree-loop-distribute-patterns`, so that gcc does not write a loop that copies memory as a call of `memcpy`, and with flags for the machine code that a kernel needs (SPEC §13.1). `-g` and `-fno-omit-frame-pointer` are for a debugger, for the CPU profile and for the reports of a sanitizer. None of these changes what the C means.

### E-17: SC-6, functionWord

The code of a function value, a method in an Itab and the function that a route names stand in words that hold addresses of any kind (SPEC §21), and C11 has no conversion between a pointer to a function and one to an object. It has one of either to `uintptr_t` and back, whose result it leaves to the compiler; the systems that Varemara knows give the same address (POSIX asks for it, for `dlsym`). The word becomes a pointer to a function again on a line with the number of the reason that it was a word for.

### E-18: SC-8, threads.c

Threads, mutexes and condition variables are those of pthreads, which every system that Varemara knows has; C11's own, `<threads.h>`, are a part that a C library may leave out (`__STDC_NO_THREADS__`). The types of `<pthread.h>` are the header's, so the one file that starts a thread and knows their sizes includes it, and the file of the program does not.

### E-19: SC-1, StrictWarnings

Four warnings are off in every build, since they are about what the program does and not about its C, and the rules of Varemara allow it: a function that calls itself on every path (`-Wno-infinite-recursion`), and the step of the route of a function that ends the program with a panic, which stays where the context names it (`-Wno-dangling-pointer`); and a comparison that the numbers around it decide, as `(x &^ x) > (x * x)` of two `uint16` (`-Wno-type-limits`, `-Wno-tautological-compare`): the backend takes out the ones that a constant or the type of one value decides, and no list of rules has all that a C compiler finds. With the optimizer, which a release and a sanitizer have, gcc and clang also say what they find on one path of a program, whether or not it is ever taken: a write through a pointer that is nil there, an index past the end, the address of a variable of a function that has returned (`-Wno-stringop-overflow`, `-Wno-stringop-overread`, `-Wno-array-bounds`, `-Wno-nonnull`, `-Wno-return-local-addr`, `-Wno-return-stack-address`). The checks of SPEC §7.1 stand in the C, and the program ends there. `-Wno-unknown-warning-option` is for clang, which does not know all of them. No file turns a warning off for itself.

### E-20: SC-9, checkedFlags

The C of the checked mode (SPEC §22.4) has everything that the lowered form has, and all helper functions, whether or not anything uses them, and it does what the lowered form says also where that is nothing: a variable that is assigned to itself. So the file starts with one text for every program, and nobody has to show that what is left out is not needed. Both compilers warn about it, and `-Wno-unused`, `-Wno-unused-parameter` and `-Wno-self-assign` turn that off. The C of `-strict-c` is built without the three flags.

### E-21: SC-1, exceptionNames

The counters of a freestanding program that is built with `-cover`, the table of their places and the mode have names that a debugger or an emulator finds in the object file: `vr_cover_start`, `vr_cover_end`, `vr_cover_table`, `vr_cover_mode` (SPEC §22.3). Two of them are names of one variable, for its first byte and for the place behind its last one. In C11 an address behind an object has no name, and a variable has one. So the C has a line of assembly for each, `.set`, which makes a name and no instruction. No other program has such a line.

### E-22: SC-1, exceptionHost

A module of WebAssembly gets the functions of its host under the name of a module and a name of their own (SPEC §14.6), and C11 has one name for a function. clang has the attributes `import_module` and `import_name` for the two. The memory of a module is made longer, copied and cleared by instructions that C11 has no operation for: the runtime has a function for each, whose body is `__builtin_wasm_memory_grow`, `__builtin_memmove` or `__builtin_memset`, with the attribute `unused`, since a program may call none of them. The functions of the C library that a compiler calls by itself are written over the last two. One more function that clang calls by itself, the product of two numbers of 128 bits, has the name `__multi3`, which C11 keeps for the compiler, and the attribute `optnone`: clang would make a call of it out of its body.

### E-23: SC-1, exceptionShown

A shared library of Windows has a list of the names that it shows, and a file of C says which of its functions belong to it (SPEC §23.3). C11 has no word for that; every C compiler for Windows has `__declspec(dllexport)`, which stands in the prototype of a function that the library shows. Without it in any file the linker would show every function. No other program has the word.

### E-24: SC-1, foreignFunc

A system may have a function under a name for the linker that is no name of C: the headers of macOS give `readdir` the name `readdir$INODE64` on an Intel processor, since the function called `readdir` there is one for old programs (SPEC §14.1). C11 has no `$` in a name and no way to say another one for the linker. gcc and clang have `__asm__` behind a prototype, which makes a name and no instruction. No function without a `$` has it.
