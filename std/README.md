The standard library, in Varemara. See SPEC §17.

A package that is ported from Go has a `PORT.md` next to it: what differs, what is left out and why, and which of Go's tests are ported.

| Package | Tier | From | Tests |
|---|---|---|---|
| `sync/atomic` | 0 | Go 1.27.3 | 85 |
| `sync` | 0 | Go 1.27.3, and channels of its own | 32 |
| `destiny` | 0 | `rm4n0s/destiny` v0.6.2, a first part (milestone M10) | 108, in `testdata/vtest/10.1-grow`, `10.2-branch`, `10.3-tree`, `10.5-read`, `10.6-filter`, `10.6-ask`, `10.7-dump`, `10.7-compat` and `10.8-tape` |
| `internal/strconv` | 1 | Go 1.27.3, the conversions of floats (the rest with `strconv`, step 11.9) | 22 |
| `encoding/json` | 2 | Go 1.27.3, its core: `Marshal`, `Unmarshal`, `Valid`, `RawMessage`, and `Free` (the rest with step 19.1) | 53 |
| `internal/jsonwire` | 1 | Go 1.27.3: the text of a string of JSON, shared by `encoding/json` and `destiny` | 4 |
| `io` | 1 | Go 1.27.3, a first part: `Reader` and `Writer` (the rest with step 11.10) | none of its own |
