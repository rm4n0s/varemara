# `tools/fuzz`

What `varemara test -fuzz <regexp>` starts (SPEC §25.4, step 42.11). It is no command of the user: the row `fuzz` of the table of tools (`cmd/varemara/tool.go`) is marked `internal`, so `varemara fuzz` is `unknown command`. The compiler builds the program of the tests with the counters of statements (SPEC §22.3), asks it which fuzz functions it has (`-fuzz-list`), and calls

```
fuzz -program <path> -func <Name> -dir <directory of the package> -fuzztime <time> -fuzzseed <n> [-pkg <import path>]
```

`-fuzztime` is a time (`10s`) or a number of inputs (`1000x`). The exit code is 0 when no input failed, 1 when one did (`--- FAIL: <Name>`, the message, `Failing input written to testdata/fuzz/<Name>/<hash>`, `FAIL`), and 2 for a wrong call or a worker that cannot work.

| File | What it is |
|---|---|
| `main.vare` | the command line, the session (the seeds, the loop of inputs, the line `fuzz: elapsed: ...` every three seconds), and the report of a failure |
| `worker.vare` | the program of the tests as a worker: the start (`VAREMARA_FUZZ_WORKER`), the lines `types`, `seed` and `ready`, the input as four bytes of length and a file in Go's format, the answer `ok <n>` or `fail <message>` (on the file descriptor 3 of the worker, a pipe of the protocol alone: what the code under test prints to its standard output goes nowhere), the timer of an input (10 seconds), and what a dead worker says (its standard error output, the exit status) |
| `tail.vare` | where the standard error output of a worker goes while it runs: the last 64 KB of it, read on the thread that os/exec copies on, so a worker that prints a lot is never stopped by a full pipe (M42 review, finding 1) |
| `mutate.vare` | the random numbers (SplitMix64 with `-fuzzseed`) and the changes of an input: the bytes of a string, the numbers, the floats, the booleans |
| `minimize.vare` | the making of a failing input small: ranges of a byte string, then simpler bytes and numbers, within 5,000 tries or 20 seconds |
| `corpus.vare` | the files of `testdata/fuzz/<Name>`: reading them (a file that is not Go's, or has other types, is named and left out), the name of a new one (the first eight hexadecimal digits of the SHA-256 of its contents), writing it |
| `memory.vare` | `appendTo`, `appendAll` and `ptr`, for the lists that the tool grows |
| `main_test.vare` | the parts: the line of the command, the random numbers, the wrapping of the integers, the changes, the names, the inputs of a directory, the shrinking of bytes and of numbers, and whole runs against the fake worker (a failure that is found and made small, a worker that dies, one that hangs, one that prints, one that says it cannot work, one that never fails) |
| `race_test.vare` | the timer of an input against the thread of the tool (`internal/e2e.TestFuzzToolRace` runs it under the thread sanitizer, with clang) |
| `oom_test.vare` | the failing allocator (`internal/e2e.TestFuzzOutOfMemory`): the command three times against the fake worker, once for every request |
| `testdata/fakeworker` | a program that speaks the protocol without being a test program: modes `Find`, `Die`, `Hang`, `Print`, `Broken`, `Clean`, `NoSeed` and `Late`, picked by the name of the function |

The programs that really fuzz a function are those of `testdata/fuzzrun` (a panic behind three conditions of the input, a function that cannot fail, one that starts threads, one with every type of argument), run by `internal/e2e.TestFuzz*` with both backends and the sanitizers. `worker.vare` is exercised by those and by the fake worker, which is not the program that a test is built into: `varemara test tools/fuzz` does not run the worker's side of the protocol (`std/testing/worker.vare`), the e2e tests do.

The tool has no recording (`tools/internal/record`): it is not a command of a user (SPEC §25).

## Mutation runs

Each run changes one line of a file (an operator, a condition, the deletion of a statement), tests the package `tools/fuzz` (`varemara test`), and says whether a test failed; every mutant runs in a process group of its own under `timeout -k 10`, in a copy of the tree.

- First run, over `main`, `mutate`, `minimize`, `corpus` and `worker` (430 mutants): 69 do not compile, 221 were stopped by a test, **140 survived**. The survivors asked for tests: `props_test.vare` (the numbers of SplitMix64, each change of a byte string, a number and a float one at a time with the property that it has, how many values a change touches, the pieces of another input, the details of the making of an input small down to the number of tries, and the line of the state), `TestRunModes` (a worker that is given the directory, says a seed that is no file, answers `error`, answers `ok` with no number, ends with the code 0 or by a signal, has no seed and fails, that does not say anything at the start, and an input that cannot be written; the line of the state at the start, every three seconds and at the end; no process is left), `TestParseMore`, `TestWorkerText`, and more files in `TestInputs`. Three pieces of code were found to be dead or redundant and were taken out: a branch of `zeroInput` that set a float to 0, the parameter `baseline` of `progress`, and `path = ""` after a failed write.
- Final run, over the same five files, from scratch (428 mutants): 74 do not compile, 306 were stopped, **48 survived**; three of those were then stopped by `TestShrinkStops`, `TestMutateTouches` and `TestRandomBytes`: **45 survivors**.

The 45 are listed by what the code says, with the lines of the last run; **none was shown equivalent by a program**, so none is called proven:

- The size of a block and nothing else: `corpus.vare:112`, `mutate.vare:57` and `:58` (the copy of the bytes of a value, which `mutateBytes` makes again), `worker.vare:89` and `:160` (the first size of a list).
- The same answer by another way: `corpus.vare:45` (a directory that cannot be read gives no inputs, and so does the loop over none), `corpus.vare:88` (the `MkdirAll` that fails is followed by a `WriteFile` that fails with the same words), `minimize.vare:96` (the copy of an empty text), `minimize.vare:153` and `:173` (a candidate that equals the number: it never does for a number that is not 0), `mutate.vare:35`, `:116`, `:126`, `:250`, `:266` (three), `:268`, `:274`, `:285` (two) (a range or a count of 0 or 1 that the code takes the same either way, the 64 bits that need no wrapping, a swap of one byte, a cut of nothing), `mutate.vare:205` and `:208` (a coin with the same chance for each side, and a byte 0 that is one of the bytes that matter), `worker.vare:201` (a blank line that the callers ignore), `:217` (`watched` is set again by `startWorker`), `:221` (a failed write and the end of the input give the same answer), `:258` (four mutants, the text of the standard error output of a worker that left none), and `:278` (`dead` after `stop`, which nobody reads).
- Memory and time: `main.vare:131` (the allocator of the arena: the same behaviour with another memory), `main.vare:138` (the start line is always written), `:197`, `:215`, `:222` and `:229` (how often the line of the state is looked at, and comparisons of times that are never equal), `minimize.vare:43` (a fifth pass over a value that did not change in the fourth).
- Not reachable by a program: `worker.vare:81`, `:84`, `:87` and `:91` (the system that refuses a pipe).

