# `tools/prof`

`varemara prof [-n rows] file`, SPEC §25.6 (steps 43.4 and 43.5): reads a profile of the format of the tool `pprof` (`profile.proto`, packed with gzip, or the message alone) and prints the functions in which the program spent its time, or, for a memory profile, the functions that hold the memory.

```
      flat  flat%   cum%  function
     1.82s  41.2%  41.2%  bytes.IndexByte
     0.95s  21.5%  62.7%  parse.Reader.next
```

`flat` is the time of the samples whose innermost frame is in the function (the bytes that the function allocated and that are still held, in a memory profile: `varemara test -memprofile` and `pprof.WriteHeapProfile` write one, and the table counts the last of its kinds of values, `inuse_space`, with the unit that fits, `4kB`, `1.43MB`, `300B`; a function that holds nothing is no row), `flat%` its share of all of them, and `cum%` the sum of the shares from the first row down to this one. The rows are sorted by `flat`, and by name when two are equal. `-n` gives the number of rows (20 when it is not given, all of them for 0).

| File | What it is |
|---|---|
| `main.vare` | the command: the flags, the table, the exit codes (0, and 2 for a call that is wrong, a file that cannot be read and a file that is no profile) |
| `read.vare` | the reader of the format: the wire types, the messages that the table needs (the kinds of values, the samples, the locations, the functions, the string table), packed and not packed lists of numbers |
| `main_test.vare` | the tables of the two golden files, the units of bytes, the flags, the usage, files that are no profile (cut in every place that the reader looks at), the message without gzip |
| `testdata/golden.prof` | the profile of the document, written by `testdata/gen_golden.py` (an encoder of its own, so that the tool is not tested with the writer of `runtime/pprof`); `go tool pprof -top` reads it and gives the same numbers |
| `testdata/want.txt`, `testdata/want-n3.txt` | the table, and the table of `-n 3` |
| `testdata/heap.prof`, `testdata/want-heap.txt` | a memory profile with the four kinds of values of Go's (`alloc_objects`, `alloc_space`, `inuse_objects`, `inuse_space`), written by `gen_golden.py` too, and its table in bytes; `go tool pprof -top -unit=B` gives the same numbers |

Until the tools of M42 are in the branch with this one the command is run as `varemara run tools/prof -- file` (`docs/QUESTIONS.md`, 750).
