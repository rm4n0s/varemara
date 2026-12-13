# `cancel`

Varemara's own (SPEC §17.3), in the place of Go's `context`: it is no port of a package of Go, so it lacks nothing and changes nothing. Its tests are in `cancel_test.vare` and the program `testdata/run/20.1-cancel`.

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
