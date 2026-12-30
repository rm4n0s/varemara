# A kernel

A program for a machine without an operating system ([SPEC §3.6 and §13](../../docs/SPEC.md)). It starts in an emulator, writes to the first serial port, mounts a file system that is not there, and prints the error: once without an allocator, with the tag, the message and the function that failed, and once with one, with the whole route and the metadata. Then it raises an interrupt, which an exported function handles, and at last it runs a shell on a thread. One of the commands fails, and the route of that error starts at `boot`, the function that started the thread.

```
examples/kernel/run.sh
```

The script builds the kernel with the native backend, which needs no assembler, no linker and no C compiler, and starts it with `qemu-system-x86_64`. The compiler is the one in `$VAREMARA`, or `varemara`.

`run-c.sh` builds the same kernel through C, with the compiler in `$CC` or `gcc` (`run-c.sh -release` with its optimizer), and gives it its place with the linker in `$LD`, or `ld`, and `linker.ld`. Both write the same bytes to the serial port.

**Coverage.** `run.sh -cover` (or `run-c.sh -cover`, or `-covermode decision` or `mcdc`) builds the kernel with the counters of SPEC §22.3. At its end the kernel sends them over the serial port, behind a line `--- cover <n> bytes ---`: `runtime.CoverBytes()` gives it the memory between `vr_cover_start` and `vr_cover_end`, which is empty without `-cover`, so that its output is then what it was. With `KERNEL_ELF=<file>` the scripts keep a copy of the executable, and `varemara cover -raw <bytes> <file>` makes a profile of the n bytes behind that line.

| File | What is in it |
|---|---|
| `boot_amd64.s` | from the 32-bit mode, in which the emulator hands the machine over, to 64 bits: page tables, SSE, a stack, `kmain` |
| `io_amd64.s`, `io.vare` | the ports, `hlt`, the table of interrupts, and the code that an interrupt enters |
| `serial.vare` | the serial port, an `io.Writer` |
| `pool.vare` | the memory of the kernel: a `mem.Pool` over an array |
| `interrupts.vare` | the table of interrupts and the handler of `int 3` |
| `vfs.vare` | a file system whose disk has the wrong number in its super block |
| `sched.vare`, `switch_amd64.s` | eight threads that take turns, each with a stack of 32 KB, and the functions `vr_os_...` that the package `thread` needs |
| `shell.vare` | three commands |
| `linker.ld` | where `ld` puts the parts of the object file that the C backend makes |
| `kernel.vare` | `kmain`, the report of an error, and what happens with a panic |

**How it is started.** QEMU's `-kernel` takes an ELF file of 64 bits with a PVH note: the section `.note.pvh`, an ELF note of the owner `Xen` with the type 18, whose value is the address to jump to. The compiler puts sections named `.note.*` where a loader looks for them, and sections named `.boot` in front of all code. The multiboot way is not used: QEMU refuses a 64-bit file for it.

**What it does without.** There is no heap, so `context.allocator` is the pool, which `kmain` sets first. There is no standard error output, so `println` does not exist and a panic goes to the panic handler of the kernel, `onPanic` with `//vare:panic` in `kernel.vare`. An exported function starts with an empty context, the handler of the interrupt too.
