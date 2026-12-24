# A controller with the safety profile

A program for a machine without an operating system that asks for the rules of the safety profile ([SPEC §22.8](../../docs/SPEC.md)) with the line `profile safety` in its `vare.mod`. It reads the pressure in a vessel from a sensor, a line of text for each reading, takes the median of the last five, and opens a valve at 3000 and closes it at 2500. A line that is no reading is an error with its route; after the third in a row the valve opens, since the pressure is not known any more.

```
examples/safety/run.sh
```

The script builds the program with the native backend and starts it with `qemu-system-x86_64`. The compiler is the one in `$VAREMARA`, or `varemara`. The lines of `readings.txt`, or of the file in `$READINGS`, are what the sensor sends, and a dot alone ends the run. The valve is the lowest bit of the parallel port: the file in `$VALVE`, if there is one, gets a byte each time that it is set. `run-c.sh` does the same through C, with the compiler in `$CC` or `gcc`, and gives the program its place with `ld` and `linker.ld`. Both write the same bytes.

What the controller decides is in the package `control`, which knows nothing of the machine, so its tests run on yours:

```
varemara test examples/safety/control
varemara test -covermode mcdc examples/safety/control
```

| File | What is in it |
|---|---|
| `vare.mod` | the line `profile safety` |
| `safety.vare` | `kmain` with the start of the program, one step for each reading, and the panic handler |
| `control/control.vare` | when the valve is open, and what a line of the sensor means |
| `control/filter.vare` | the median of the last readings |
| `control/control_test.vare` | the tests |
| `io.vare`, `io_amd64.s` | the serial line, the port of the valve, and the three functions of assembly with their `//vare:stack` |
| `boot_amd64.s`, `linker.ld` | the way from the emulator to `kmain`, as in [`examples/kernel`](../kernel) |

## The rules in this program

- **The memory** (SP-1) is one array of 4096 bytes. `makeMemory`, a function with `//vare:startup`, divides it: the filter gets its slices for good, and an arena gets what one reading needs. `kmain` calls it, sets `context.allocator` and ends the start with `runtime.SealStart()`, which a program without a `main` calls itself. After each reading the arena starts again.
- **The stack** (SP-2, SP-3). No function calls itself, so the stack has a limit. The scripts build with it, and a build that could need more ends with a diagnostic:

  | Backend | What `varemara stack` says of `kmain` | `-stack-limit` |
  |---|---|---|
  | native | 6072 | 6144 |
  | C, gcc 16.2.1 | 9016 | 9216 |

  The command is `varemara stack -target freestanding/amd64 -checked -backend native examples/safety`, or with `-backend c -cc gcc`. The limit is the number rounded up to the next 1024. Another version of the C compiler has other frames, and with them another number. The stack that `boot_amd64.s` sets aside has 16384 bytes.
- **Errors** (SP-6) are looked at where they arrive: `step` reports them and goes on, and `control.Valve` counts them.
- **The panic handler** (SP-9) opens the valve before anything else. Then it writes the text of the panic into an array that was there before, sends it, and stops the processor. To see it, make `cycleBytes` 16: the arena has no room for a line.
- **No `fmt`.** The package breaks rules of the profile, so `printNumber` writes the digits. No package of this program imports `unsafe`, so `vare.mod` has no line for it (SP-7).

The scripts build with `-checked` too (SPEC §22.4). With `-flow <file>`, an absolute path, they also write what a tool needs that works out times (SPEC §22.9).

The rules do not show that the program does the right thing, that the arena is large enough, or that a loop ends: `get` waits for the sensor as long as it takes, and a real controller has a clock that ends the wait.
