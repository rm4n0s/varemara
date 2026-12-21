# The audit of the standard library

The record of milestone 64 (SPEC §28.8): what every package of `std` was checked with, what was found, and what became of it. It is evidence for the builds, the inputs and the paths that it names, and no promise about others.

- **Step 64.1** made the baseline below, before any repair.
- Steps 64.2 to 64.4 repair what it found, and each changes the state of its issues here.
- Step 64.5 repeats everything on the repaired library and puts its results beside these.

## The baseline

| | |
|---|---|
| Revision | `5e2df9811b4f` (step 63.9) for every mode, and `210c7033c3fe` (step 63.10, which changed what a route of an outcome is) for a second run of the five modes of routes. The library of the two differs in `vare/routes` alone |
| Compiler | built from that revision |
| Machine | Linux 7.3.9, x86-64, 16 processors, 61 GB |
| C compilers | gcc 16.2.1, clang 23.1.6 |
| Sanitizers | address and undefined behaviour with both; threads with clang alone: gcc has no `libtsan` here |
| Limits | 1800 s (900 s in the second run) and 8 GB for each command, four at a time |
| Command | `scripts/audit-std.sh -memory 8 -jobs 4`, and with `-modes routes-native,routes-gcc,routes-clang,routes-gcc-asan,routes-clang-asan -timeout 900` |

The results of each command (its log, its state, its exit code, its time, its memory and for routes its JSON) are kept outside the repository, in a directory for each revision that no later run writes into.

### What was looked at

188 packages are found from the source files. The loader names the same 188, and all that have a source file besides tests are embedded in the compiler. 172 have tests and 16 have none; 45 use threads (the baseline counted 46: `vare/routes` had the word in the text of a program that a test reads, which step 63.10 moved to a file). `runtime` is the one package with a file for each layer to the system; its files for a program without an operating system are compiled by the tests of the freestanding target and by no mode of this audit. The audit ran on Linux on x86-64, the one target that there is.

### Results

| Mode | Command | Passed | Failed | Out of time | Out of memory | No tests | Does not apply | Not possible here |
|---|---|---|---|---|---|---|---|---|
| native | `varemara test -backend native` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| gcc | `... -backend c -cc gcc` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| clang | `... -backend c -cc clang` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| native-history | `... -backend native -mem-history 1024` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| gcc-asan | `... -sanitize -cc gcc` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| clang-asan | `... -sanitize -cc clang` | 172 | 0 | 0 | 0 | 16 | 0 | 0 |
| gcc-asan-history | `... -sanitize -cc gcc -mem-history 1024` | 171 | 1 | 0 | 0 | 16 | 0 | 0 |
| clang-asan-history | `... -sanitize -cc clang -mem-history 1024` | 171 | 1 | 0 | 0 | 16 | 0 | 0 |
| gcc-tsan | `... -sanitize-threads -cc gcc` | 0 | 0 | 0 | 0 | 0 | 142 | 46 |
| clang-tsan | `... -sanitize-threads -cc clang` | 46 | 0 | 0 | 0 | 0 | 142 | 0 |
| vet | `varemara vet` | 188 | 0 | 0 | 0 | 0 | 0 | 0 |
| vet-ownership | `varemara vet -checks missingownership,ownership` | 15 | 173 | 0 | 0 | 0 | 0 | 0 |
| routes-native | `varemara routes -backend native` | 168 | 2 | 1 | 1 | 16 | 0 | 0 |
| routes-gcc | `... -backend c -cc gcc` | 169 | 1 | 1 | 1 | 16 | 0 | 0 |
| routes-clang | `... -backend c -cc clang` | 169 | 1 | 1 | 1 | 16 | 0 | 0 |
| routes-gcc-asan | `... -sanitize -cc gcc` | 169 | 1 | 1 | 1 | 16 | 0 | 0 |
| routes-clang-asan | `... -sanitize -cc clang` | 169 | 1 | 1 | 1 | 16 | 0 | 0 |

Every package has a result for every mode: 188 in each line. The routes are those of the second run; the first had the same 16 failures.

### Issues

| # | Package | Where | What was seen | Responsible | Next step | State |
|---|---|---|---|---|---|---|
| 1 | `encoding/json` | `decode.vare`, `decodeState.object` and `value`; `TestDeepValues` | stack overflow at 9999 nested objects with the address sanitizer and the history together, with gcc and clang; each alone passes | the library: a function that calls itself for each level has results of several values, around each of which the sanitizer puts room | 64.2 | repaired in 64.2: the functions that call themselves have one result each, and the deepest value needs less than 8 MB in every build (`TestDeepJSON`) |
| 2 | `os/signal` | `std/runtime/evidence_hosted.vare`, `EvidenceOpen` | `varemara routes` cannot read the evidence, with every backend: a test starts its own program, which writes a second stream into the file of the first | the runtime | 64.2 | repaired in 64.2: the channel of the evidence is closed for the programs that a test starts (`TestEvidenceOfChildren`) |
| 3 | `runtime` | `tools/routes/main.vare`, `loadSelection` | `varemara routes -backend native` refuses the evidence as one of other files: the tool reads the files of the C library's layer for every backend | the tool | 64.2 | repaired in 64.2: the tool reads the files of the layer that the backend has (`layers` in the tests of `tools/routes`) |
| 4 | `text/template`, `text/template/parse` | `evidenceExit` of the runtime and `Merge.openOf` of `tools/routes` | `varemara routes` goes past 8 GB, and does not end in 1800 s: a test nests 5000 levels deep, and each function that the error leaves writes the rest of its route | the runtime and the tool | 64.2 | repaired in 64.2: a route of more than 64 steps is written once, and what follows says how much of it is left (`TestEvidenceOfARecursion`); 40 s and 0.8 GB, and 17 s and 0.6 GB |
| 5 | 16 packages | the column "Tests" below | no test of their own | the library | 64.2 | 64.2: six have tests now (`cpu`, `crypto/cryptobyte/asn1`, `crypto/internal/constanttime`, `crypto/internal/hkdf`, `database/sql/internal`, `net/http/internal/testcert`); the other ten are run by the tests named in its entry |
| 6 | 173 packages | the column "Ownership" below | 12,046 parameters and results without a declaration of ownership: 8,752 parameters and 3,294 results. No declaration that there is is broken, and the default checks of `vet` find nothing | the library | 64.3 | 64.3: 9,000 declared, 3,136 listed with a reason (below) |
| 7 | 70 packages | the columns "Errors" and "Outcomes" below | 1,067 routes of errors and 98 of outcomes that a test ran and none checked; 11,565 and 18,343 that none ran | the library | 64.4 | 64.4: 5,285 routes of errors and 746 of outcomes checked, and every end that a test can make but six (below, "Routes after step 64.4"); two bugs found and repaired |
| 8 | 30 packages | `unmatched` of their JSON | 174 routes that ran and that no search found | to be found out: the library or `vare/routes` | 64.4 | 64.4: neither is wrong. Of the 1,144 now, 943 go through a function a second time (a recursion, which the inventory cuts at its first repetition), and the others end in a type of a test or a function that a test passes in |
| 9 | `encoding/xml`, `net/textproto` | the limit of a stream, 1,048,576 records | 3,214,163 and 1,849,094 records left out: their evidence is partial | the options of the audit | 64.4 | repaired in 64.4: a record that a run repeats is written once, and no package has partial evidence |
| 10 | `crypto/tls`, `log`, `maps`, `net/http`, `net/http/httptest`, `net/http/httputil`, `net/http/internal/http2`, `net/textproto`, `testing`, `testing/fstest` | `limitations` of their JSON | 116 calls whose function the source does not say, so the count of the possible routes is partial | to be found out, for each call | 64.4 | 64.4: each is a function that the program gives (a hook of a `Dialer`, of a `Server` or of a TLS `Config`, a function of `maps` or `testing`), whose errors are the program's: a limitation of the count, recorded (118 now) |
| 11 | `database/sql`, `net`, `net/http`, `net/http/internal/http2` | 56 routes | they ran with one backend and not with another. The checked routes are the same with all five builds: what differs is which of two threads was first | the tests, where a route can be made certain | 64.4 | 64.4: the checked routes are the same with the three builds (5,285); what ran without a check differs by up to three routes, in the order of threads. A route that depends on that order is asked for through what holds in every order (below) |
| 12 | the 45 packages with threads | gcc | the thread sanitizer of gcc is not installed on this machine; clang's ran | the machine | none | recorded |

## Ownership after step 64.3

Every parameter and result of the baseline was decided from its body and its documentation: 9,000 have a declaration now, which `vet` holds the library and its callers to (`ownership`: no finding), and 3,136 stay on the list of `varemara vet -checks missingownership std/...` (3,140 with the files of the layers that this command does not read). Each of these has its reason in `docs/implemented-proofs/64.3-gaps.tsv`, and each group a test of `testdata/vtest/64.3-lifetimes` that shows whose the memory is.

| Group | Slots | Why there is no clause | For example | Test |
|---|---|---|---|---|
| A | 632 parameters | the result is the argument, a view of it or holds it, on some ways or in a field: a borrow would say that nothing of it is kept | `os.Open(name)`: the `File` has the name; `strings.Split(s)`: the parts are parts of `s` | `TestHeldByTheResult`, `TestWhatABlockHolds` |
| B | 444 parameters | it is kept: by the receiver, by what another argument leads to, or by a variable of the package | `flag.IntVar(p)`, `bytes.Reader.Reset(b)`, `list.List.Remove(e)` | `TestLinkedByTheReceiver` |
| C | 196 parameters | it is given to a function value or to a method of an interface, whose contract nobody can read | `slog.Info(msg)`, `os.Expand(s)` | `TestGivenToAFunction` |
| D | 28 parameters | it is given back on some ways only: when it grows, or by the last of those who count on it | the streams of `net/http/internal/http2` | `TestNewOnSomeWays` |
| E | 644 results | a view of the receiver or a part of it, and a contract has no name for the receiver | `bytes.Buffer.Bytes` | `TestViewOfTheReceiver` |
| F | 246 results | one of many blocks of an arena, which are given back all at once | the nodes of `text/template/parse`, the types of `vare/types` | `TestOneOfManyBlocks` |
| G | 58 results | it belongs to something else, which gives it back | `flag.Int`, `Template.New`, `Request.BasicAuth`, `Tx.Prepare` | `TestKeptByTheSet` |
| H | 300 results | new memory on some ways only | `csv.Reader.Read` with `ReuseRecord`, the `append` of a slice | `TestNewOnSomeWays` |
| I | 292 results | nobody frees it: a constant, a variable of the package, `context.temp` | `time.Month.String` | `TestNobodyFrees` |
| J | 186 results | a part of an argument that has no clause, or a value that holds one | `mime`'s rest of a text | `TestWhatABlockHolds` |
| K | 114 results | the body does not say: it comes from an interface, a function value or the system | `reflect`, `runtime` | `TestGivenToAFunction` |

What the declarations found: ten functions dropped a block on a way out (`html/template`: the filters of CSS and of names and the context of a tag; `text/template/parse.useVar`; `vare/{doc,printer,types}`), all of them in memory that an arena takes back, so nothing grew. They give it back now, or do not make it. In `tools`, one name of a file was not freed. Of 584 programs of `testdata/run` and the examples, `vet` names eight results that a test program never frees, and all eight are right.

## Routes after step 64.4

Every route that a test ran is checked whole where it can be, and every end that a test can reach has a test that checks it whole: the function that fails or grows, with its tag, through at least one of its callers. The numbers are those of `scripts/audit-routes.py` over the reports of `varemara routes -json` of every package (`scripts/audit-std.sh -modes routes-native,routes-gcc,routes-clang -memory 8 -jobs 4 -timeout 900`), with the native backend; gcc and clang check the same routes.

| | Baseline (64.1) | After 64.4 |
|---|---|---|
| Packages with a report | 168, 3 of them partial | 181, none partial |
| Routes of errors: checked / ran, not checked / not run | 1,890 / 1,067 / 11,565 | 5,285 / 124 / 11,143 |
| Ends of errors: checked / ran, not checked / not run | 1,609 / 165 / 35 | 2,001 / 4 / 7 |
| Routes of outcomes: checked / ran, not checked / not run | 109 / 98 / 18,343 | 746 / 25 / 17,904 |
| Ends of outcomes: checked / ran, not checked / not run | 96 / 20 / 20 | 126 / 8 / 7 |
| Ran and in no route of the inventory | 174 | 1,144, 943 of them through a recursion |

**What is left, and why.** A route that is not checked and whose end is checked is a way to the same statement through another caller, a loop of the library that catches the error, a recursion that the inventory cuts, or an order of two threads: 10,873 of errors and 10,327 of outcomes. `net/http/internal/http2` alone has 7,439 routes to the one `Join` of a stream that the server frees, one for every frame after which the stream may end. A test asks for the ways that its every run takes, and for what holds in every order: each thread that was started is joined, each file that was opened is closed (`internal/testoutcomes`: `Grown`, `Whole`, `Joined`, `Closed`); the harnesses of `net/http` and of its HTTP/2 ask that in every test. The ends that no test checks:

| End | State | Why |
|---|---|---|
| `crypto/x509` `Certificate.buildChains.SignatureLimit` | not run | a recursion: a test makes it (`Certificate.buildChains->Certificate.buildChains.SignatureLimit`, in Go's chains of the same subject and key) and checks it, on a route that the inventory cuts at its first repetition |
| `encoding/xml` `Decoder.unmarshal.Depth`, `printer.marshalValue.Depth`, `printer.marshalAttr.Depth` | ran or not run | a recursion: the tests make each one, at a depth that the inventory does not follow, and check its tag and the function that fails |
| `runtime/pprof` `StartCPUProfile.NoMemory`, `WriteHeapBlocks.NoMemory` | not run | memory of the system, which no allocator of a test gives |
| `net/http/internal/http2` `Transport.dialTLS.UnexpectedProtocol` | not run | it fails in the thread of a dial (`getStartDialLocked.func1`), which the inventory does not follow: `TestPoolDialUnexpectedProtocol` makes it and checks it there |
| `os/exec` `Cmd.Start.StartFailed`, `net/http/httputil` `DumpRequestOut.StartFailed` | not run | the threads take their blocks from the heap on purpose (others still write when the caller gives its memory back), and a test cannot make the heap refuse them |
| `net/http` `startHandler.StartFailed` | ran | `TimeoutHandler` answers 503 and keeps the error to itself: `TestNoThreadForTheTimeoutHandler` checks the answer |
| `net/http` `Server.Serve.Failed` | ran | the error of a listener of a test, which `Serve` passes on; checked for the listeners of the library |
| `os/signal` `Ignore->ignoreSignal.Silenced` | not run | not a way: `Ignore` gives `ignoreSignal` to `cancel` as a value, and the route that a program takes (`Ignore->cancel->cancel.func1->ignoreSignal.Silenced`) is checked |
| the starts and joins of threads of `net/http` and `net/http/internal/http2` (15) | ran or not run | which thread ends first, or whether a connection is still there for the next request; `Joined` checks that each one is joined |

**What it found.** A `Dialer` without a resolver, and so `net.Dial`, ignored a `DefaultResolver` that the program had replaced (repaired, `TestWholeOfSocketsByName`). The thread that reads a connection of the HTTP/2 client, and those that write its PING and GOAWAY, recorded on the tree of the request that started them, which the program frees before the connection ends: a use after free (repaired, `TestConnectionOutlivesTheTree`). The whole run of M63 had found a third, in HTTP/2 as well (`docs/QUESTIONS.md`, 914). The new tests made mistakes of their own, which the sanitizers found: a race on an arena, two frees of the same block, a block on the stack that outlived its test; and one test asked for routes that only files of earlier runs made. All are repaired.

## The final run (step 64.5)

Everything of the baseline was run again on the repaired library, from one revision, with the same options; a fix that a run asked for started the run again.

| | |
|---|---|
| Revision | `9bf1796c973c` (step 64.5, its fixes of the library included) for every mode and every package. It differs from the last commit of the step in the test files of `net/http`, a line of `std/nofail.txt`, a golden file of a test program and the documentation of `testing.T.FailNow` (the fixes 4 to 7 below): `net/http` and `testing` were run again in every mode on `2399e79eab37`, with the same results: every mode passes but the audit of ownership, with the same 166 and 29 slots, and the routes of the two check what they checked before (5,286 of errors and 746 of outcomes over the library) |
| Compiler | built from that revision, `varemara 0.8.13` |
| Machine, C compilers, sanitizers | as in the baseline: Linux 7.3.9, x86-64, 16 processors, 61 GB; gcc 16.2.1, clang 23.1.6; threads with clang alone |
| Limits | 1800 s and 8 GB for each command, four at a time |
| Command | `scripts/audit-std.sh -memory 8 -jobs 4`: the 17 modes of the baseline, the five of routes among them, in one run (3 h 37 min); `-only '^(net/http\|testing)$' -jobs 2` for the second |
| Comparison | each report of routes of the five builds against the one of the same package and build of the baseline (`210c7033`): `varemara routes ... -baseline <baseline> -fail-on-regression -json ... -html ... .` in the directory of the package |

The results (the log, the state, the exit code, the time, the memory, and for routes the JSON and the page of each package and build) are kept outside the repository with those of the baseline, in a directory for each revision. A first final run, on `6c61496e5e5b`, found the race of fix 1 below; its other results were those of this one.

### Results

| Mode | Passed | Failed | Out of time | Out of memory | No tests | Does not apply | Not possible here |
|---|---|---|---|---|---|---|---|
| native, gcc, clang | 181 each | 0 | 0 | 0 | 10 | 0 | 0 |
| native-history, gcc-asan, clang-asan | 181 each | 0 | 0 | 0 | 10 | 0 | 0 |
| gcc-asan-history, clang-asan-history | 181 each | 0 | 0 | 0 | 10 | 0 | 0 |
| gcc-tsan | 0 | 0 | 0 | 0 | 0 | 144 | 47 |
| clang-tsan | 47 | 0 | 0 | 0 | 0 | 144 | 0 |
| vet | 191 | 0 | 0 | 0 | 0 | 0 | 0 |
| vet-ownership | 67 | 124 | 0 | 0 | 0 | 0 | 0 |
| routes-native, routes-gcc, routes-clang, routes-gcc-asan, routes-clang-asan | 181 each | 0 | 0 | 0 | 10 | 0 | 0 |

191 packages: the 188 of the baseline and the three helpers of tests of step 64.4 (`internal/testfaults`, `internal/testoutcomes`, `internal/testroutes`). 181 have tests; the ten without them are `crypto/internal/sha256`, `crypto/internal/sha512`, `destiny`, `internal/errjson`, `internal/filepathlite`, `internal/testhash`, `log/internal`, `simd`, `testing/simdtest` and `unsafe`, each tested by the packages that import it (step 64.2). 47 use threads. Every package has a result for every mode. The audit of ownership fails for each package with a slot that has no declaration: the 3,138 below, which are no defects.

### What the final runs found

| # | Package | What was seen | Found by | Repaired |
|---|---|---|---|---|
| 13 | `net/http` | a race: `ServeTLS` read the error of the configuration of HTTP/2 without the lock, while `Server.Free` took it | the thread sanitizer of clang, in the first final run | the error is read under the lock (`TestSetupHTTP2WhileFreed`: two races without it) |
| 14 | `io/fs`, `tools/doc` | a test file not as `varemara fmt` writes it; the golden files of `varemara doc os` without the contracts of step 64.3 | the whole run of the repository, before the final run | written again |
| 15 | `internal/testfaults` | `Stuck.Read` has `cant` and cannot fail | `TestNoBareCant` | its line in `std/nofail.txt`: it is an `io.Reader` |
| 16 | `testing/simdtest` | the lines of the failures that `testdata/vtest/25.2-simdtest` expects moved with the contracts of step 64.3 | `TestVaremaraTests` | the lines written again |
| 17 | `net/http` | two tests that the order of threads failed: the headers of HTTP/2 queued behind the reset of a deadline (as in Go), and a fake server whose reset threw away an answer that the client had not read | `TestVaremaraTests`, one build each | each failed every time with a delay put into the server or the client, and passes with it |
| 18 | `net/http` | a use after free in `TestH2ConcurrentStreamsLimit` under gcc with the history: a request thread ended the test with `t.Fatalf`, and the test freed what the other threads still used. Behind it: a request that took a third stream before the client read the SETTINGS of the server, and wrote its headers after it acknowledged them, was refused with `PROTOCOL_ERROR`, as with Go | the rerun of `net/http` | four tests ask on their threads with `getInThread`, which does not end the test, and the test makes one request first; with delays put into the client the old test failed in two runs of three and the new one passes in five of five. `testing.T.FailNow` says that it is called on the thread of the test |
| 19 | `net`, `runtime` | two slots without a declaration of ownership that step 64.4 added: the result of `Dialer.resolver` (the Resolver of the receiver or `DefaultResolver`, group E) and the parameter `rec` of `evidenceGroupStart` (kept by the group of the evidence, group B) | the audit of ownership | listed with their reasons |

None of the library's own code was wrong in 14 to 17 and 19; 13 and 18 are a race of the library and a fault of a test. The issues 1 to 12 keep the state above.

### Routes: the final counts beside the baseline

With the native backend, by `scripts/audit-routes.py`:

| | Baseline (64.1) | After 64.4 | Final (64.5) |
|---|---|---|---|
| Packages with a report | 168, 3 of them partial | 181, none partial | 181, none partial |
| Routes of errors: checked / ran, not checked / not run | 1,890 / 1,067 / 11,565 | 5,285 / 124 / 11,143 | 5,286 / 125 / 11,188 |
| Ends of errors: checked / ran, not checked / not run | 1,609 / 165 / 35 | 2,001 / 4 / 7 | 2,001 / 4 / 7 |
| Routes of outcomes: checked / ran, not checked / not run | 109 / 98 / 18,343 | 746 / 25 / 17,904 | 746 / 27 / 17,904 |
| Ends of outcomes: checked / ran, not checked / not run | 96 / 20 / 20 | 126 / 8 / 7 | 126 / 8 / 7 |
| Ran and in no route of the inventory | 174 | 1,144, 943 of them through a recursion | 1,146, 945 of them through a recursion |

The searches stopped at 166 recursions of errors and 349 of outcomes, and could not follow 118 calls of a function value (28 of errors, 90 of outcomes, issue 10): the counts of possible routes are partial there, and say so. The five builds check the same ends of both kinds. They check 5,284 (clang with the sanitizer) to 5,286 (native) routes of errors and 746 of outcomes: three routes through a writer that a test passes in run in some builds and not in others (`os/exec`, which of two writers fails first; `net/http/internal/http2`, whether the reset comes before the write) and are checked where they run. The ends that no test checks are those of the table of step 64.4, with the same reasons. 64 ends of errors and one of outcomes are tags of test files: errors that a test makes to see that the library passes them on.

### The comparison with the baseline

Of the 169 packages that have a report in both, 156 pass `-fail-on-regression` with each of the five builds; no route that the baseline checked lost its check in any package and any build, and no function with a tag that a test reached is unreached now. The 13 others:

- `database/sql` (failed, the comparison is whole): one to four routes ran in the baseline and not now, each a deadline or a cancellation that a test met or not by the time it took (`ctxDriverStmtQuery->Check.DeadlineExceeded`, `ctxDriverPrepare->Check.Cancelled`, ...). None was checked; their ends are.
- `net/http` and `net/http/internal/http2` (incomplete): both reports are partial (issue 10), and one to four routes ran in the baseline and not now: the dial whose deadline passed in `openSocket` on a busy machine (a test of 63.10 that the fix of M63 gave more time), a client that went away, a stream that was closed, a cancelled request. None was checked.
- `crypto/tls`, `log`, `maps`, `net/http/httptest`, `net/http/httputil`, `testing`, `testing/fstest` (incomplete): a report of either side is partial, for the calls of function values of issue 10, which the gate cannot judge. Nothing ran before that does not now.
- `encoding/xml`, `net/textproto`, `html/template` (incomplete): the evidence of the baseline was not whole (issue 9, and two records outside a test in `html/template`); the final one is.

A gate that cannot pass for a partial report stays as it is: the 118 calls are functions that the program gives, whose errors are the program's.

### Ownership

3,138 slots have no declaration, 1,300 parameters and 1,838 results in 124 packages: the 3,136 of step 64.3 and the two of issue 19, each with its group and reason in `docs/implemented-proofs/64.5-gaps.tsv` (A 631, B 445, C 196, D 28, E 645, F 246, G 58, H 300, I 290, J 185, K 114). The default checks of `vet` find nothing in any package, and `ownership` finds no broken contract. The checks that fail on purpose, run on a copy of the library and removed with it: a borrowed parameter that is freed (`vet -checks ownership`), a block freed twice (`vet`, the native build stops, and gcc's address sanitizer reports a use after free), a lost check of an error and a lost check of an outcome (`-fail-on-regression` against the report of the library as it is: 20 routes checked before and not now, each time); the library as it is again passes (`docs/implemented-proofs/64.5-final.txt`).

### Acceptance (§28.8)

- **Tests and ledgers:** every package with tests passes in the eight modes of tests and the five of routes, with its ledger and lock, and every package with threads under clang's thread sanitizer.
- **Memory, ownership and races:** no defect is open. The two that the final runs found (13, 18) are repaired, each with its test; the audit of ownership lists slots, no broken contract.
- **Gaps:** every end that no test checks has its reason (step 64.4); every route that no test checks has its end checked or is one of them; every package without tests is tested by those that import it.
- **Not checked here:** the thread sanitizer of gcc (not installed: the 47 packages with threads are "not possible here", not passed); the files of the runtime for a program without an operating system, which the tests of the freestanding target compile; targets other than Linux on x86-64; the calls of function values (118) and the recursions beyond their first repetition, which the searches cannot follow.

This is evidence for these builds, these inputs and these paths. It is no promise about other programs, other inputs or other machines.

### Keeping the baseline

The final reports are the baseline of the next change of the library: the JSON and the page of each package with each of the five builds of routes, and the results of every mode, of revision `9bf1796c973c`, kept outside the repository like those of 64.1. A change compares like with like, in the directory of a package:

```text
varemara routes -backend native -baseline <final>/routes-native/<package>.json -fail-on-regression .
```

and the same with `-backend c -cc gcc`, `-cc clang` and `-sanitize` against their own reports; `scripts/audit-std.sh -out <dir>` repeats the matrix, and `scripts/audit-routes.py` and `scripts/audit-table.sh` sum it up. A run that changed the options is refused by the comparison (`docs/ROUTES.md`). A report that a later step makes whole where this one is partial passes the gate from then on.

## The packages at the baseline (step 64.1)

- **Tests:** the modes of tests that passed, of the eight without the thread sanitizer. `none`: the package has no test.
- **Threads:** the thread sanitizer of clang; `-` for a package that uses no threads.
- **Ownership:** the parameters and results without a declaration.
- **Errors, Outcomes:** the routes that a test checks / that one ran and none checked / that none ran / whose function no test reaches, with the native backend. `?`: there was no report.
- **Not passed:** the modes that did not pass, each with its state. The audit of ownership is not among them: it fails for each package with a number in its column.

| Package | Files | Tests | Threads | vet | Ownership | Errors | Outcomes | Not passed |
|---|---|---|---|---|---|---|---|---|
| `archive/tar` | 12 | 8/8 | - | pass | 124 | 20/17/62/0 | 0/0/0/0 | - |
| `archive/zip` | 12 | 8/8 | pass | pass | 62 | 38/10/98/0 | 0/0/4/0 | - |
| `bufio` | 7 | 8/8 | - | pass | 28 | 39/2/2/0 | 0/0/0/0 | - |
| `bytes` | 10 | 8/8 | pass | pass | 211 | 22/0/0/0 | 0/0/0/0 | - |
| `c` | 2 | 8/8 | - | pass | 6 | 0/0/0/0 | 0/0/0/0 | - |
| `cancel` | 4 | 8/8 | pass | pass | 6 | 4/0/0/0 | 0/0/0/0 | - |
| `cmp` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `compress/bzip2` | 8 | 8/8 | - | pass | 24 | 3/0/0/0 | 0/0/0/0 | - |
| `compress/flate` | 24 | 8/8 | - | pass | 131 | 11/0/0/0 | 0/0/0/0 | - |
| `compress/gzip` | 5 | 8/8 | - | pass | 9 | 16/3/5/0 | 0/0/0/0 | - |
| `compress/lzw` | 7 | 8/8 | pass | pass | 5 | 12/1/1/0 | 0/0/0/0 | - |
| `compress/zlib` | 5 | 8/8 | pass | pass | 8 | 17/5/6/0 | 0/0/0/0 | - |
| `container/heap` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `container/list` | 3 | 8/8 | - | pass | 29 | 0/0/0/0 | 0/0/0/0 | - |
| `container/ring` | 3 | 8/8 | - | pass | 8 | 0/0/0/0 | 0/0/0/0 | - |
| `cpu` | 1 | none | - | pass | 0 | - | - | - |
| `crypto` | 2 | 8/8 | - | pass | 4 | 2/0/1/0 | 0/0/0/0 | - |
| `crypto/aes` | 4 | 8/8 | - | pass | 1 | 1/0/1/0 | 0/0/0/0 | - |
| `crypto/chacha20` | 5 | 8/8 | - | pass | 31 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/chacha20poly1305` | 5 | 8/8 | - | pass | 31 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/cipher` | 16 | 8/8 | - | pass | 62 | 9/1/2/0 | 0/0/0/0 | - |
| `crypto/cryptobyte` | 6 | 8/8 | - | pass | 64 | 5/0/0/0 | 0/0/0/0 | - |
| `crypto/cryptobyte/asn1` | 1 | none | - | pass | 0 | - | - | - |
| `crypto/ecdh` | 5 | 8/8 | - | pass | 23 | 6/0/0/0 | 0/0/0/0 | - |
| `crypto/ecdsa` | 5 | 8/8 | - | pass | 37 | 18/0/88/0 | 0/0/0/0 | - |
| `crypto/ed25519` | 5 | 8/8 | - | pass | 28 | 9/1/1/0 | 0/0/0/0 | - |
| `crypto/elliptic` | 3 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/hkdf` | 3 | 8/8 | - | pass | 10 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/hmac` | 3 | 8/8 | - | pass | 6 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/aes` | 9 | 8/8 | - | pass | 90 | 1/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/aes/gcm` | 6 | 8/8 | - | pass | 66 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/alias` | 4 | 8/8 | - | pass | 5 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/bigmod` | 3 | 8/8 | - | pass | 88 | 6/2/0/0 | 0/0/0/0 | - |
| `crypto/internal/constanttime` | 1 | none | - | pass | 0 | - | - | - |
| `crypto/internal/cryptotest` | 7 | 8/8 | - | pass | 32 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/drbg` | 2 | 8/8 | - | pass | 2 | 1/1/0/0 | 0/0/0/0 | - |
| `crypto/internal/ecdh` | 2 | 8/8 | - | pass | 15 | 3/0/18/0 | 0/0/0/0 | - |
| `crypto/internal/ecdsa` | 4 | 8/8 | - | pass | 49 | 16/1/34/0 | 0/0/0/0 | - |
| `crypto/internal/edwards25519` | 12 | 8/8 | - | pass | 121 | 6/0/1/0 | 0/0/0/0 | - |
| `crypto/internal/edwards25519/field` | 6 | 8/8 | - | pass | 49 | 1/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/hkdf` | 1 | none | - | pass | 13 | - | - | - |
| `crypto/internal/nistec` | 12 | 8/8 | - | pass | 152 | 17/4/0/0 | 0/0/0/0 | - |
| `crypto/internal/nistec/fiat` | 13 | 8/8 | - | pass | 188 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/poly1305` | 5 | 8/8 | - | pass | 23 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/rand` | 2 | 8/8 | - | pass | 2 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/rsa` | 8 | 8/8 | - | pass | 95 | 34/19/84/0 | 0/0/0/0 | - |
| `crypto/internal/sha256` | 4 | none | - | pass | 18 | - | - | - |
| `crypto/internal/sha3` | 6 | 8/8 | - | pass | 27 | 5/0/4/0 | 0/0/0/0 | - |
| `crypto/internal/sha512` | 3 | none | - | pass | 14 | - | - | - |
| `crypto/internal/subtle` | 6 | 8/8 | - | pass | 28 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/sysrand` | 4 | 8/8 | pass | pass | 3 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/tls12` | 2 | 8/8 | - | pass | 11 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/tls13` | 2 | 8/8 | - | pass | 26 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/md5` | 5 | 8/8 | - | pass | 15 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/pbkdf2` | 3 | 8/8 | - | pass | 5 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/rand` | 7 | 8/8 | pass | pass | 3 | 1/2/0/0 | 0/0/0/0 | - |
| `crypto/rsa` | 9 | 8/8 | - | pass | 67 | 30/30/787/0 | 0/0/0/0 | - |
| `crypto/sha1` | 7 | 8/8 | - | pass | 17 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/sha256` | 4 | 8/8 | - | pass | 2 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/sha3` | 3 | 8/8 | - | pass | 19 | 6/0/3/0 | 0/0/0/0 | - |
| `crypto/sha512` | 3 | 8/8 | - | pass | 4 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/subtle` | 6 | 8/8 | - | pass | 7 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/tls` | 31 | 8/8 | pass | pass | 290 | 78/232/2055/0 | 4/3/147/0 | - |
| `crypto/x509` | 28 | 8/8 | - | pass | 225 | 60/67/275/0 | 1/0/27/0 | - |
| `crypto/x509/pkix` | 3 | 8/8 | - | pass | 17 | 0/0/0/0 | 0/0/0/0 | - |
| `database/sql` | 9 | 8/8 | pass | pass | 140 | 43/117/313/0 | 0/0/197/0 | - |
| `database/sql/driver` | 4 | 8/8 | - | pass | 12 | 11/1/0/0 | 0/0/0/0 | - |
| `database/sql/internal` | 1 | none | - | pass | 0 | - | - | - |
| `destiny` | 15 | none | - | pass | 185 | - | - | - |
| `destiny/cmd/destiny` | 2 | 8/8 | - | pass | 23 | 6/3/9/0 | 0/0/4/0 | - |
| `encoding` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `encoding/asn1` | 3 | 8/8 | - | pass | 3 | 0/0/0/0 | 0/0/0/0 | - |
| `encoding/base32` | 6 | 8/8 | pass | pass | 40 | 8/0/0/0 | 0/0/0/0 | - |
| `encoding/base64` | 6 | 8/8 | - | pass | 49 | 7/0/0/0 | 0/0/0/0 | - |
| `encoding/binary` | 8 | 8/8 | - | pass | 47 | 12/2/2/0 | 0/0/0/0 | - |
| `encoding/csv` | 7 | 8/8 | - | pass | 14 | 10/0/9/0 | 0/0/0/0 | - |
| `encoding/hex` | 5 | 8/8 | - | pass | 55 | 12/0/0/0 | 0/0/0/0 | - |
| `encoding/json` | 19 | 6/8 | - | pass | 186 | 22/1/9/0 | 0/0/0/0 | gcc-asan-history fail, clang-asan-history fail |
| `encoding/pem` | 5 | 8/8 | - | pass | 22 | 1/5/3/0 | 0/0/0/0 | - |
| `encoding/xml` | 14 | 8/8 | pass | pass | 96 | 6/23/302/0 | 0/0/0/0 | - |
| `errors` | 2 | 8/8 | pass | pass | 31 | 2/0/0/0 | 0/0/0/0 | - |
| `flag` | 4 | 8/8 | - | pass | 187 | 17/4/2/0 | 0/0/0/0 | - |
| `fmt` | 15 | 8/8 | - | pass | 102 | 59/4/36/0 | 0/0/0/0 | - |
| `hash` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `hash/adler32` | 5 | 8/8 | - | pass | 8 | 2/0/0/0 | 0/0/0/0 | - |
| `hash/crc32` | 7 | 8/8 | pass | pass | 26 | 3/0/0/0 | 0/0/0/0 | - |
| `hash/crc64` | 5 | 8/8 | - | pass | 28 | 3/0/0/0 | 0/0/0/0 | - |
| `hash/fnv` | 3 | 8/8 | - | pass | 20 | 12/0/0/0 | 0/0/0/0 | - |
| `html` | 7 | 8/8 | - | pass | 12 | 0/0/0/0 | 0/0/0/0 | - |
| `html/template` | 34 | 8/8 | pass | pass | 208 | 17/3/1137/0 | 0/0/24/0 | - |
| `image` | 14 | 8/8 | pass | pass | 31 | 2/1/1/0 | 0/0/0/0 | - |
| `image/color` | 5 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/color/palette` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/draw` | 9 | 8/8 | pass | pass | 78 | 0/0/0/0 | 0/0/0/0 | - |
| `image/gif` | 9 | 8/8 | - | pass | 20 | 34/31/146/0 | 0/0/0/0 | - |
| `image/internal/imageutil` | 5 | 8/8 | - | pass | 16 | 0/0/0/0 | 0/0/0/0 | - |
| `image/jpeg` | 16 | 8/8 | - | pass | 113 | 22/16/128/0 | 0/0/0/0 | - |
| `image/png` | 13 | 8/8 | pass | pass | 62 | 18/35/112/0 | 0/0/0/0 | - |
| `internal/bytealg` | 19 | 8/8 | - | pass | 109 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/byteorder` | 2 | 8/8 | - | pass | 12 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/bytescan` | 4 | 8/8 | - | pass | 135 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/dnsmessage` | 3 | 8/8 | - | pass | 42 | 4/13/9/0 | 0/0/0/0 | - |
| `internal/errjson` | 1 | none | - | pass | 11 | - | - | - |
| `internal/errno` | 2 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/filepathlite` | 3 | none | - | pass | 30 | - | - | - |
| `internal/fmtsort` | 2 | 8/8 | - | pass | 4 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/hpack` | 10 | 8/8 | - | pass | 22 | 13/4/24/0 | 0/0/0/0 | - |
| `internal/httpguts` | 5 | 8/8 | - | pass | 16 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/httpproxy` | 2 | 8/8 | - | pass | 23 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/idna` | 3 | 8/8 | - | pass | 14 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/jsonwire` | 4 | 8/8 | - | pass | 10 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/multimap` | 2 | 8/8 | - | pass | 11 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/netfd` | 2 | 8/8 | pass | pass | 37 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/strconv` | 23 | 8/8 | - | pass | 48 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/stringslite` | 2 | 8/8 | - | pass | 25 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/testhash` | 1 | none | - | pass | 14 | - | - | - |
| `io` | 7 | 8/8 | pass | pass | 38 | 32/7/21/0 | 0/0/0/0 | - |
| `io/fs` | 19 | 8/8 | - | pass | 51 | 15/4/26/0 | 0/0/0/0 | - |
| `log` | 4 | 8/8 | pass | pass | 39 | 2/1/2/0 | 0/0/0/0 | - |
| `log/internal` | 1 | none | - | pass | 0 | - | - | - |
| `log/slog` | 22 | 8/8 | pass | pass | 134 | 5/0/11/0 | 0/0/0/0 | - |
| `maps` | 2 | 8/8 | - | pass | 2 | 0/0/0/0 | 0/0/0/0 | - |
| `math` | 49 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/big` | 30 | 8/8 | pass | pass | 542 | 14/4/10/0 | 0/0/0/0 | - |
| `math/bits` | 6 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/cmplx` | 17 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/rand` | 13 | 8/8 | pass | pass | 12 | 0/0/0/0 | 0/0/0/0 | - |
| `mem` | 17 | 8/8 | pass | pass | 20 | 0/0/0/0 | 0/0/0/0 | - |
| `mime` | 10 | 8/8 | pass | pass | 76 | 14/5/32/0 | 0/0/20/0 | - |
| `mime/multipart` | 7 | 8/8 | pass | pass | 53 | 28/13/92/0 | 0/0/7/0 | - |
| `mime/quotedprintable` | 7 | 8/8 | - | pass | 9 | 5/2/4/0 | 0/0/0/0 | - |
| `net` | 31 | 8/8 | pass | pass | 352 | 105/96/2179/0 | 44/55/402/0 | - |
| `net/http` | 62 | 8/8 | pass | pass | 544 | 181/100/1685/0 | 5/25/11817/0 | - |
| `net/http/cookiejar` | 12 | 8/8 | pass | pass | 56 | 7/2/2/0 | 0/0/0/0 | - |
| `net/http/httptest` | 7 | 8/8 | pass | pass | 19 | 2/2/202/0 | 0/0/1771/0 | - |
| `net/http/httptrace` | 3 | 8/8 | - | pass | 4 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/httputil` | 3 | 8/8 | pass | pass | 13 | 3/2/221/0 | 0/0/3027/0 | - |
| `net/http/internal` | 5 | 8/8 | pass | pass | 28 | 11/0/9/0 | 0/0/0/0 | - |
| `net/http/internal/ascii` | 2 | 8/8 | - | pass | 6 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/internal/http2` | 46 | 8/8 | pass | pass | 338 | 121/89/627/0 | 0/0/625/0 | - |
| `net/http/internal/httpcommon` | 6 | 8/8 | - | pass | 29 | 11/1/0/0 | 0/0/0/0 | - |
| `net/http/internal/httpsfv` | 4 | 8/8 | - | pass | 54 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/internal/testcert` | 1 | none | - | pass | 3 | - | - | - |
| `net/netip` | 9 | 8/8 | - | pass | 42 | 15/0/0/0 | 0/0/0/0 | - |
| `net/textproto` | 11 | 8/8 | pass | pass | 57 | 0/12/88/0 | 0/0/13/0 | - |
| `net/url` | 6 | 8/8 | - | pass | 99 | 15/2/7/0 | 0/0/0/0 | - |
| `os` | 42 | 8/8 | pass | pass | 238 | 281/25/224/0 | 50/5/38/0 | - |
| `os/exec` | 6 | 8/8 | pass | pass | 34 | 26/13/148/0 | 5/10/79/0 | - |
| `os/signal` | 8 | 8/8 | pass | pass | 19 | ? | ? | routes-clang-asan fail, routes-clang fail, routes-gcc-asan fail, routes-gcc fail, routes-native fail |
| `path` | 4 | 8/8 | - | pass | 25 | 1/0/0/0 | 0/0/0/0 | - |
| `path/filepath` | 8 | 8/8 | - | pass | 69 | 6/5/9/0 | 0/0/9/0 | - |
| `reflect` | 15 | 8/8 | - | pass | 112 | 1/0/0/0 | 0/0/0/0 | - |
| `regexp` | 13 | 8/8 | pass | pass | 181 | 6/10/82/0 | 0/0/0/0 | - |
| `regexp/syntax` | 13 | 8/8 | - | pass | 168 | 14/0/0/0 | 0/0/0/0 | - |
| `runtime` | 65 | 8/8 | - | pass | 484 | ? | ? | routes-native fail |
| `runtime/pprof` | 6 | 8/8 | pass | pass | 22 | 3/0/30/0 | 0/0/0/0 | - |
| `simd` | 2 | none | - | pass | 1 | - | - | - |
| `slices` | 9 | 8/8 | - | pass | 57 | 0/0/0/0 | 0/0/0/0 | - |
| `sort` | 8 | 8/8 | - | pass | 17 | 0/0/0/0 | 0/0/0/0 | - |
| `strconv` | 10 | 8/8 | - | pass | 50 | 18/0/0/0 | 0/0/0/0 | - |
| `strings` | 19 | 8/8 | pass | pass | 236 | 12/7/13/0 | 0/0/0/0 | - |
| `sync` | 15 | 8/8 | pass | pass | 28 | 0/0/0/0 | 0/0/0/0 | - |
| `sync/atomic` | 4 | 8/8 | pass | pass | 45 | 0/0/0/0 | 0/0/0/0 | - |
| `testing` | 15 | 8/8 | - | pass | 108 | 0/0/0/0 | 0/0/0/0 | - |
| `testing/fstest` | 5 | 8/8 | - | pass | 67 | 11/2/12/0 | 0/0/0/0 | - |
| `testing/fuzzhost` | 3 | 8/8 | - | pass | 30 | 0/0/0/0 | 0/0/12/0 | - |
| `testing/quick` | 3 | 8/8 | - | pass | 14 | 4/0/0/0 | 0/0/0/0 | - |
| `testing/simdtest` | 1 | none | - | pass | 14 | - | - | - |
| `testing/slogtest` | 3 | 8/8 | - | pass | 6 | 2/0/0/0 | 0/0/0/0 | - |
| `text/tabwriter` | 4 | 8/8 | - | pass | 8 | 3/1/20/0 | 0/0/0/0 | - |
| `text/template` | 12 | 8/8 | pass | pass | 130 | ? | ? | routes-clang-asan memory, routes-clang memory, routes-gcc-asan memory, routes-gcc memory, routes-native memory |
| `text/template/parse` | 7 | 8/8 | - | pass | 220 | ? | ? | routes-clang-asan timeout, routes-clang timeout, routes-gcc-asan timeout, routes-gcc timeout, routes-native timeout |
| `thread` | 4 | 8/8 | pass | pass | 4 | 0/0/0/0 | 0/0/0/0 | - |
| `time` | 20 | 8/8 | pass | pass | 119 | 35/0/0/0 | 0/0/0/0 | - |
| `unicode` | 11 | 8/8 | - | pass | 15 | 0/0/0/0 | 0/0/0/0 | - |
| `unicode/utf16` | 5 | 8/8 | - | pass | 28 | 0/0/0/0 | 0/0/0/0 | - |
| `unicode/utf8` | 4 | 8/8 | - | pass | 34 | 0/0/0/0 | 0/0/0/0 | - |
| `unsafe` | 1 | none | - | pass | 0 | - | - | - |
| `vare/ast` | 9 | 8/8 | - | pass | 211 | 2/0/0/0 | 0/0/0/0 | - |
| `vare/doc` | 3 | 8/8 | - | pass | 52 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/load` | 7 | 8/8 | - | pass | 114 | 8/1/39/0 | 0/0/117/0 | - |
| `vare/parser` | 10 | 8/8 | - | pass | 74 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/printer` | 9 | 8/8 | - | pass | 83 | 2/0/0/0 | 0/0/0/0 | - |
| `vare/routes` | 15 | 8/8 | pass | pass | 223 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/scanner` | 12 | 8/8 | - | pass | 33 | 3/0/0/0 | 0/0/3/0 | - |
| `vare/token` | 3 | 8/8 | - | pass | 5 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/types` | 67 | 8/8 | - | pass | 846 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/types/internal/constant` | 5 | 8/8 | - | pass | 87 | 0/0/0/0 | 0/0/0/0 | - |

## The packages after step 64.5

- **Tests:** the modes of tests that passed, of the eight without the thread sanitizer. `none`: the package has no test.
- **Threads:** the thread sanitizer of clang; `-` for a package that uses no threads.
- **Ownership:** the parameters and results without a declaration.
- **Errors, Outcomes:** the routes that a test checks / that one ran and none checked / that none ran / whose function no test reaches, with the native backend.
- **Not passed:** the modes that did not pass, each with its state. The audit of ownership is not among them: it fails for each package with a number in its column.

| Package | Files | Tests | Threads | vet | Ownership | Errors | Outcomes | Not passed |
|---|---|---|---|---|---|---|---|---|
| `archive/tar` | 12 | 8/8 | - | pass | 59 | 46/0/53/0 | 0/0/0/0 | - |
| `archive/zip` | 13 | 8/8 | pass | pass | 17 | 81/0/65/0 | 4/0/0/0 | - |
| `bufio` | 7 | 8/8 | - | pass | 13 | 41/0/2/0 | 0/0/0/0 | - |
| `bytes` | 10 | 8/8 | pass | pass | 21 | 22/0/0/0 | 0/0/0/0 | - |
| `c` | 2 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `cancel` | 4 | 8/8 | pass | pass | 2 | 4/0/0/0 | 0/0/0/0 | - |
| `cmp` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `compress/bzip2` | 8 | 8/8 | - | pass | 5 | 3/0/0/0 | 0/0/0/0 | - |
| `compress/flate` | 24 | 8/8 | - | pass | 16 | 11/0/0/0 | 0/0/0/0 | - |
| `compress/gzip` | 5 | 8/8 | - | pass | 3 | 22/0/2/0 | 0/0/0/0 | - |
| `compress/lzw` | 7 | 8/8 | pass | pass | 0 | 13/0/1/0 | 0/0/0/0 | - |
| `compress/zlib` | 5 | 8/8 | pass | pass | 1 | 25/0/3/0 | 0/0/0/0 | - |
| `container/heap` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `container/list` | 3 | 8/8 | - | pass | 26 | 0/0/0/0 | 0/0/0/0 | - |
| `container/ring` | 3 | 8/8 | - | pass | 7 | 0/0/0/0 | 0/0/0/0 | - |
| `cpu` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto` | 2 | 8/8 | - | pass | 1 | 2/0/1/0 | 0/0/0/0 | - |
| `crypto/aes` | 4 | 8/8 | - | pass | 0 | 1/0/1/0 | 0/0/0/0 | - |
| `crypto/chacha20` | 5 | 8/8 | - | pass | 0 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/chacha20poly1305` | 5 | 8/8 | - | pass | 0 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/cipher` | 16 | 8/8 | - | pass | 0 | 9/1/2/0 | 0/0/0/0 | - |
| `crypto/cryptobyte` | 6 | 8/8 | - | pass | 7 | 5/0/0/0 | 0/0/0/0 | - |
| `crypto/cryptobyte/asn1` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/ecdh` | 5 | 8/8 | - | pass | 5 | 6/0/0/0 | 0/0/0/0 | - |
| `crypto/ecdsa` | 5 | 8/8 | - | pass | 2 | 18/0/88/0 | 0/0/0/0 | - |
| `crypto/ed25519` | 5 | 8/8 | - | pass | 1 | 11/0/0/0 | 0/0/0/0 | - |
| `crypto/elliptic` | 3 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/hkdf` | 3 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/hmac` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/aes` | 9 | 8/8 | - | pass | 0 | 1/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/aes/gcm` | 6 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/alias` | 4 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/bigmod` | 3 | 8/8 | - | pass | 31 | 8/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/constanttime` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/cryptotest` | 7 | 8/8 | - | pass | 7 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/drbg` | 2 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/ecdh` | 2 | 8/8 | - | pass | 3 | 16/0/5/0 | 0/0/0/0 | - |
| `crypto/internal/ecdsa` | 4 | 8/8 | - | pass | 6 | 29/0/25/0 | 0/0/0/0 | - |
| `crypto/internal/edwards25519` | 12 | 8/8 | - | pass | 41 | 6/0/1/0 | 0/0/0/0 | - |
| `crypto/internal/edwards25519/field` | 6 | 8/8 | - | pass | 18 | 1/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/hkdf` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/nistec` | 12 | 8/8 | - | pass | 45 | 21/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/nistec/fiat` | 13 | 8/8 | - | pass | 36 | 4/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/poly1305` | 5 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/rand` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/rsa` | 8 | 8/8 | - | pass | 2 | 53/0/84/0 | 0/0/0/0 | - |
| `crypto/internal/sha256` | 4 | none | - | pass | 0 | - | - | - |
| `crypto/internal/sha3` | 6 | 8/8 | - | pass | 0 | 8/0/1/0 | 0/0/0/0 | - |
| `crypto/internal/sha512` | 3 | none | - | pass | 0 | - | - | - |
| `crypto/internal/subtle` | 6 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/sysrand` | 4 | 8/8 | pass | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/tls12` | 2 | 8/8 | - | pass | 3 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/internal/tls13` | 2 | 8/8 | - | pass | 5 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/md5` | 5 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/pbkdf2` | 3 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/rand` | 7 | 8/8 | pass | pass | 0 | 3/0/0/0 | 0/0/0/0 | - |
| `crypto/rsa` | 9 | 8/8 | - | pass | 3 | 407/0/440/0 | 0/0/0/0 | - |
| `crypto/sha1` | 7 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `crypto/sha256` | 4 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/sha3` | 3 | 8/8 | - | pass | 0 | 8/0/1/0 | 0/0/0/0 | - |
| `crypto/sha512` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/subtle` | 6 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `crypto/tls` | 32 | 8/8 | pass | pass | 65 | 833/8/1524/0 | 15/0/139/0 | - |
| `crypto/x509` | 28 | 8/8 | - | pass | 29 | 241/0/161/0 | 28/0/0/0 | - |
| `crypto/x509/pkix` | 3 | 8/8 | - | pass | 7 | 0/0/0/0 | 0/0/0/0 | - |
| `database/sql` | 12 | 8/8 | pass | pass | 34 | 293/19/155/0 | 21/0/180/0 | - |
| `database/sql/driver` | 4 | 8/8 | - | pass | 8 | 12/0/0/0 | 0/0/0/0 | - |
| `database/sql/internal` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `destiny` | 15 | none | - | pass | 41 | - | - | - |
| `destiny/cmd/destiny` | 3 | 8/8 | - | pass | 10 | 11/0/7/0 | 4/0/2/0 | - |
| `encoding` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `encoding/asn1` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `encoding/base32` | 6 | 8/8 | pass | pass | 2 | 8/0/0/0 | 0/0/0/0 | - |
| `encoding/base64` | 6 | 8/8 | - | pass | 2 | 7/0/0/0 | 0/0/0/0 | - |
| `encoding/binary` | 8 | 8/8 | - | pass | 12 | 15/0/1/0 | 0/0/0/0 | - |
| `encoding/csv` | 7 | 8/8 | - | pass | 5 | 17/0/2/0 | 0/0/0/0 | - |
| `encoding/hex` | 5 | 8/8 | - | pass | 0 | 12/0/0/0 | 0/0/0/0 | - |
| `encoding/json` | 19 | 8/8 | - | pass | 31 | 27/0/5/0 | 0/0/0/0 | - |
| `encoding/pem` | 5 | 8/8 | - | pass | 3 | 6/0/3/0 | 0/0/0/0 | - |
| `encoding/xml` | 15 | 8/8 | pass | pass | 26 | 202/0/232/0 | 0/0/0/0 | - |
| `errors` | 2 | 8/8 | pass | pass | 10 | 2/0/0/0 | 0/0/0/0 | - |
| `flag` | 4 | 8/8 | - | pass | 138 | 22/0/1/0 | 0/0/0/0 | - |
| `fmt` | 15 | 8/8 | - | pass | 23 | 92/0/7/0 | 0/0/0/0 | - |
| `hash` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `hash/adler32` | 5 | 8/8 | - | pass | 0 | 2/0/0/0 | 0/0/0/0 | - |
| `hash/crc32` | 7 | 8/8 | pass | pass | 3 | 3/0/0/0 | 0/0/0/0 | - |
| `hash/crc64` | 5 | 8/8 | - | pass | 2 | 3/0/0/0 | 0/0/0/0 | - |
| `hash/fnv` | 3 | 8/8 | - | pass | 0 | 12/0/0/0 | 0/0/0/0 | - |
| `html` | 7 | 8/8 | - | pass | 3 | 0/0/0/0 | 0/0/0/0 | - |
| `html/template` | 35 | 8/8 | pass | pass | 86 | 44/0/1113/0 | 18/0/6/0 | - |
| `image` | 14 | 8/8 | pass | pass | 6 | 3/0/1/0 | 0/0/0/0 | - |
| `image/color` | 5 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/color/palette` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/draw` | 9 | 8/8 | pass | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/gif` | 9 | 8/8 | - | pass | 1 | 95/0/116/0 | 0/0/0/0 | - |
| `image/internal/imageutil` | 5 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `image/jpeg` | 16 | 8/8 | - | pass | 0 | 56/0/110/0 | 0/0/0/0 | - |
| `image/png` | 13 | 8/8 | pass | pass | 3 | 82/5/78/0 | 0/0/0/0 | - |
| `internal/bytealg` | 19 | 8/8 | - | pass | 2 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/byteorder` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/bytescan` | 4 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/dnsmessage` | 3 | 8/8 | - | pass | 23 | 17/0/8/0 | 0/0/0/0 | - |
| `internal/errjson` | 1 | none | - | pass | 4 | - | - | - |
| `internal/errno` | 2 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/filepathlite` | 3 | none | - | pass | 3 | - | - | - |
| `internal/fmtsort` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/hpack` | 10 | 8/8 | - | pass | 6 | 33/0/8/0 | 0/0/0/0 | - |
| `internal/httpguts` | 5 | 8/8 | - | pass | 0 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/httpproxy` | 2 | 8/8 | - | pass | 3 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/idna` | 3 | 8/8 | - | pass | 2 | 1/0/0/0 | 0/0/0/0 | - |
| `internal/jsonwire` | 4 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/multimap` | 2 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/netfd` | 2 | 8/8 | pass | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/strconv` | 23 | 8/8 | - | pass | 3 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/stringslite` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/testfaults` | 3 | 8/8 | pass | pass | 0 | 4/0/0/0 | 0/0/0/0 | - |
| `internal/testhash` | 1 | none | - | pass | 4 | - | - | - |
| `internal/testoutcomes` | 2 | 8/8 | pass | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `internal/testroutes` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `io` | 7 | 8/8 | pass | pass | 1 | 59/0/1/0 | 0/0/0/0 | - |
| `io/fs` | 19 | 8/8 | - | pass | 22 | 40/0/6/0 | 0/0/0/0 | - |
| `log` | 4 | 8/8 | pass | pass | 9 | 5/0/0/0 | 0/0/0/0 | - |
| `log/internal` | 1 | none | - | pass | 0 | - | - | - |
| `log/slog` | 22 | 8/8 | pass | pass | 53 | 15/0/1/0 | 0/0/0/0 | - |
| `maps` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math` | 49 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/big` | 30 | 8/8 | pass | pass | 98 | 18/0/10/0 | 0/0/0/0 | - |
| `math/bits` | 6 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/cmplx` | 17 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `math/rand` | 13 | 8/8 | pass | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `mem` | 17 | 8/8 | pass | pass | 7 | 0/0/0/0 | 0/0/0/0 | - |
| `mime` | 11 | 8/8 | pass | pass | 24 | 39/0/12/0 | 20/0/0/0 | - |
| `mime/multipart` | 8 | 8/8 | pass | pass | 8 | 60/0/73/0 | 8/0/0/0 | - |
| `mime/quotedprintable` | 7 | 8/8 | - | pass | 3 | 11/0/0/0 | 0/0/0/0 | - |
| `net` | 31 | 8/8 | pass | pass | 74 | 500/7/1959/0 | 276/0/284/0 | - |
| `net/http` | 65 | 8/8 | pass | pass | 166 | 352/40/1612/0 | 32/10/11807/0 | - |
| `net/http/cookiejar` | 12 | 8/8 | pass | pass | 14 | 11/0/0/0 | 0/0/0/0 | - |
| `net/http/httptest` | 8 | 8/8 | pass | pass | 5 | 4/0/202/0 | 33/3/1748/0 | - |
| `net/http/httptrace` | 3 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/httputil` | 4 | 8/8 | pass | pass | 5 | 4/1/221/0 | 4/0/3023/0 | - |
| `net/http/internal` | 5 | 8/8 | pass | pass | 8 | 17/0/3/0 | 0/0/0/0 | - |
| `net/http/internal/ascii` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/internal/http2` | 48 | 8/8 | pass | pass | 127 | 184/42/620/0 | 10/14/609/0 | - |
| `net/http/internal/httpcommon` | 6 | 8/8 | - | pass | 6 | 12/0/0/0 | 0/0/0/0 | - |
| `net/http/internal/httpsfv` | 4 | 8/8 | - | pass | 14 | 0/0/0/0 | 0/0/0/0 | - |
| `net/http/internal/testcert` | 2 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `net/netip` | 9 | 8/8 | - | pass | 18 | 15/0/0/0 | 0/0/0/0 | - |
| `net/textproto` | 12 | 8/8 | pass | pass | 16 | 34/0/66/0 | 1/0/12/0 | - |
| `net/url` | 6 | 8/8 | - | pass | 32 | 17/0/7/0 | 0/0/0/0 | - |
| `os` | 43 | 8/8 | pass | pass | 47 | 393/0/137/0 | 88/0/9/0 | - |
| `os/exec` | 6 | 8/8 | pass | pass | 12 | 67/2/128/0 | 56/0/38/0 | - |
| `os/signal` | 8 | 8/8 | pass | pass | 9 | 0/0/0/0 | 5/0/2/0 | - |
| `path` | 4 | 8/8 | - | pass | 3 | 1/0/0/0 | 0/0/0/0 | - |
| `path/filepath` | 9 | 8/8 | - | pass | 18 | 11/0/9/0 | 9/0/0/0 | - |
| `reflect` | 15 | 8/8 | - | pass | 40 | 1/0/0/0 | 0/0/0/0 | - |
| `regexp` | 13 | 8/8 | pass | pass | 56 | 89/0/9/0 | 0/0/0/0 | - |
| `regexp/syntax` | 13 | 8/8 | - | pass | 86 | 14/0/0/0 | 0/0/0/0 | - |
| `runtime` | 65 | 8/8 | - | pass | 64 | 0/0/0/0 | 0/0/0/0 | - |
| `runtime/pprof` | 6 | 8/8 | pass | pass | 4 | 3/0/30/0 | 0/0/0/0 | - |
| `simd` | 2 | none | - | pass | 0 | - | - | - |
| `slices` | 9 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `sort` | 8 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `strconv` | 10 | 8/8 | - | pass | 8 | 18/0/0/0 | 0/0/0/0 | - |
| `strings` | 19 | 8/8 | pass | pass | 22 | 19/0/13/0 | 0/0/0/0 | - |
| `sync` | 15 | 8/8 | pass | pass | 12 | 0/0/0/0 | 0/0/0/0 | - |
| `sync/atomic` | 4 | 8/8 | pass | pass | 6 | 0/0/0/0 | 0/0/0/0 | - |
| `testing` | 15 | 8/8 | - | pass | 29 | 0/0/0/0 | 0/0/0/0 | - |
| `testing/fstest` | 5 | 8/8 | - | pass | 17 | 13/0/12/0 | 0/0/0/0 | - |
| `testing/fuzzhost` | 4 | 8/8 | - | pass | 15 | 0/0/0/0 | 6/0/6/0 | - |
| `testing/quick` | 3 | 8/8 | - | pass | 2 | 4/0/0/0 | 0/0/0/0 | - |
| `testing/simdtest` | 1 | none | - | pass | 1 | - | - | - |
| `testing/slogtest` | 3 | 8/8 | - | pass | 2 | 2/0/0/0 | 0/0/0/0 | - |
| `text/tabwriter` | 4 | 8/8 | - | pass | 2 | 4/0/20/0 | 0/0/0/0 | - |
| `text/template` | 14 | 8/8 | pass | pass | 52 | 45/0/1642/0 | 18/0/9/0 | - |
| `text/template/parse` | 7 | 8/8 | - | pass | 130 | 94/0/49/0 | 0/0/0/0 | - |
| `thread` | 4 | 8/8 | pass | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `time` | 20 | 8/8 | pass | pass | 39 | 35/0/0/0 | 0/0/0/0 | - |
| `unicode` | 11 | 8/8 | - | pass | 2 | 0/0/0/0 | 0/0/0/0 | - |
| `unicode/utf16` | 5 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `unicode/utf8` | 4 | 8/8 | - | pass | 0 | 0/0/0/0 | 0/0/0/0 | - |
| `unsafe` | 1 | none | - | pass | 0 | - | - | - |
| `vare/ast` | 9 | 8/8 | - | pass | 68 | 2/0/0/0 | 0/0/0/0 | - |
| `vare/doc` | 3 | 8/8 | - | pass | 17 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/load` | 8 | 8/8 | - | pass | 54 | 9/0/39/0 | 87/0/30/0 | - |
| `vare/parser` | 10 | 8/8 | - | pass | 62 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/printer` | 9 | 8/8 | - | pass | 25 | 2/0/0/0 | 0/0/0/0 | - |
| `vare/routes` | 15 | 8/8 | - | pass | 112 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/scanner` | 13 | 8/8 | - | pass | 21 | 3/0/0/0 | 3/0/0/0 | - |
| `vare/token` | 3 | 8/8 | - | pass | 1 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/types` | 67 | 8/8 | - | pass | 365 | 0/0/0/0 | 0/0/0/0 | - |
| `vare/types/internal/constant` | 5 | 8/8 | - | pass | 32 | 0/0/0/0 | 0/0/0/0 | - |
