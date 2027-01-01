# `cancel`

Varemara's own (SPEC §17.3), in the place of Go's `context`: it is no port of a package of Go, so it lacks nothing and changes nothing. Its tests are in `cancel_test.vare`, `thread_test.vare` (`TestThread` and `TestSimultaneousCancels`, in the outer test package `cancel_test`, because the package `thread` imports `cancel` since step 41.11 and a test file of `cancel` that imports it is an import cycle; `export_test.vare` has the one name they read) and the program `testdata/run/20.1-cancel`.

## Outcomes

The package grows nothing (SPEC §17.5): a token that is done is the state of the program, and what a function of the library does when it stops is an error with its route (SPEC §9), which is no outcome.

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Token.Wait` | `runtime.Nanotime` | it reads a clock, the program's own state (SPEC §17.5), and sleeps until the token is done or the time has passed; waiting is no outcome |

## SIMD

Nothing: the package has no loop over bytes or numbers.

## Loop notification

A Notification links a token to the private wake descriptor of a loop.
Watch, Detach, cancellation and source removal use the same lock within
a tree. Roots rotate among 64 locks. Descendants keep their lock after a
parent goes away. A notification retains its lock index through Detach so
a concurrent source removal cannot leave it pointing at a freed token.
Detach returns after any signal in flight. No callback into application
code runs under the lock. Expired distinguishes a deadline from an explicit
cancellation. A source must still outlive every use of its token.

TryNew links a child exactly as New does. Allocation failure returns
nil and false before linking the token. This lets a bounded worker pool
return capacity without cancelling a sibling or calling the job.
