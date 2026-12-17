# `tools/fmt`

`varemara fmt [-l] [-d] [path ...]`, SPEC §25.1 (step 42.4): writes the source files of Varemara in the one way of the language, which `vare/printer` writes.

| File | What it is |
|---|---|
| `main.vare` | the command: the flags, the walk of the paths, `formatFile` (parse, print (the imports keep their order: it is the order of initialization), compare, and list, show or write), and the outcomes `Formatted` and `Unchanged` |
| `diff.vare` | the unified diff that `-d` writes, ported from Go's `internal/diff` (a line in `NOTICE`) |
| `main_test.vare` | the flags and the exit codes with small files in a temporary directory, the difference, the file that is written again, the file with a mistake that is left alone, the directories, and the recording of a run |

A path is a file, a directory (the `.vare` files in it) or `dir/...` (the files in it and in every directory below). Exit codes: 0, 1 when `-l` or `-d` found a file that differs, 2 for a file with a mistake (its diagnostics are printed and the file is not changed), a path that is not there, or a file that cannot be read or written.

The `main` has the lines of every tool (`tools/internal/record`): with `VAREMARA_RECORD=<file>` the run is recorded in the format of `Tree.Dump`, and `varemara destiny <file>` reads it.
