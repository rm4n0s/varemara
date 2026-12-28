# The file for a tool that works out times

This file has no time in it, and it promises none: not of a function, not of a loop, not of a program. It says where the calls and the loops of a program are in its machine code, what each call can call and how often some of the loops run, so that a tool that knows the processor can work out times from the executable (SPEC §22.9). What such a tool finds is the tool's.

`varemara build -flow <file>` writes it, beside the program. The program is the same with and without the flag, and two builds of the same source write the same file.

## An example

Two functions of `testdata/build/flow`, built natively:

```json
{
 "flow": 1,
 "backend": "native",
 "checked": false,
 "addresses": "executable",
 "cycles": [
  [
   "main_down"
  ]
 ],
 "functions": [
  {
   "name": "main.calls",
   "symbol": "main_calls",
   "address": "0x405b80",
   "size": 398,
   "file": "flow/main.vare",
   "line": 30,
   "calls": [
    {
     "kind": "interface",
     "address": "0x405c2c",
     "line": 32,
     "to": [
      "main_counter_next_iface_1",
      "main_fixed_next_iface_1"
     ]
    }
   ]
  },
  {
   "name": "main.counts",
   "symbol": "main_counts",
   "address": "0x406130",
   "size": 364,
   "file": "flow/main.vare",
   "line": 65,
   "loops": [
    {
     "start": "0x40617c",
     "back": [
      "0x4061b1"
     ],
     "line": 67,
     "limit": 10
    }
   ]
  }
 ]
}
```

## The fields

The file is one object of JSON. A field that has nothing to say is left out, unless the table says otherwise. An address is a string, in base 16.

| Field | What it is |
|---|---|
| `flow` | the version of this format: 1. A change that a reader of the old format would misunderstand has another number |
| `backend` | `native` or `c` |
| `checked` | whether the program was built in the checked mode, whose machine code follows the source statement by statement (SPEC §22.4) |
| `addresses` | what the addresses are: `executable`, those of the symbol table of the program; `object`, places in the section `.text` of the object file that the build gave, or that is in the static library, before the linker of the user; `none`, there are none, since a C compiler wrote the machine code |
| `cycles` | the groups of functions that can all call each other, by their symbols; always there, and empty for a program without recursion |
| `functions` | every function that the program reaches, those of the runtime and the library too; always there |

A function:

| Field | What it is |
|---|---|
| `name` | its name with its package, as a route has it. The instances of a generic function have one name, and symbols of their own |
| `symbol` | its name in the symbol table, or in the C. Every other place of the file names a function by it |
| `external` | true for a function without a body, which is in an assembly file or in C. Its calls and loops are not known |
| `address`, `size` | where its code starts, and how many bytes it has. The checks that fail stand at the end of it |
| `file`, `line` | where the source declares it: the import path of the package, and the name of the file. A function that the compiler writes itself has the place of what it wrote it for |
| `calls`, `loops` | what follows; natively in the order of the addresses, through C in that of the statements |

A call:

| Field | What it is |
|---|---|
| `kind` | `name`: a call of one function by its name, a deferred one too; `value`: one of a function value; `interface`: one of a method of an interface; `check`: one of the function of the runtime that ends the program, for a check that failed or a pointer that is nil; `backend`: one that the native backend writes for an operation |
| `address` | where the call instruction starts. On RISC-V a call of a function by its name is two instructions, `auipc` and `jalr`, and this is the first. A call of a function of a shared library goes to the entry of that function in the table of the linker |
| `line` | the line of the statement, in the file of the function; not there for the kind `backend` |
| `to` | the symbols of the functions that it can call, always there: one for the kinds `name`, `check` and `backend`; for the other two every function that the program has as a value of that type, or puts into that interface with the method (as rule SP-2 counts them, SPEC §22.8). An empty list is a call that the program never comes to |

A loop:

| Field | What it is |
|---|---|
| `start` | where the instruction starts that the loop goes back to |
| `back` | where each jump starts that goes back to it. On RISC-V one of more than 1 MB is two instructions as well |
| `line` | the line of the statement, in the file of the function. A loop without it is one that the native backend writes for an operation: an atomic operation that is tried again until no other thread comes between, or one on a vector |
| `limit` | the most times that the body runs each time that the program comes to the loop, where the source has one (below). The test in front of the body may run once more |

## The limits of the loops

A limit is given for three forms, and for no other:

- `for i := range n`, where `n` is a constant;
- `for i, x := range a`, where `a` is an array or a pointer to an array;
- `for i := a; i < b; i += c`, where `a`, `b` and `c` are constants: with `<`, `<=`, `>` or `>=`, and with `i++`, `i--`, `i += c` or `i -= c`. The body assigns nothing to a variable with the name of `i`, does not take its address and calls no method of it, in a function literal neither.

A `break` or a `return` in the body makes a loop shorter, never longer. For every other loop, a `range` over a slice or a string among them, the user of the tool says how often it runs.

## What the file does not say

- **An instruction that repeats itself.** To copy or to clear a large value the native backend writes one instruction for x86-64, `rep movs` or `rep stos`, which is no loop of the file. For RISC-V it writes a loop, which is one.
- **What an external function does**: the assembly of the runtime, a function of C. The kernel and the C library are not in it at all.
- **A thread.** The function that a thread runs is not called by the one that starts it: it is a `value` that `runtime.threadMain` leads to.
- **Which way the program takes.** A path that cannot happen is not marked.
