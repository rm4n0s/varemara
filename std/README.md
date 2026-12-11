The standard library, in Varemara. See SPEC §17.

A package that is ported from Go has a `PORT.md` next to it: what differs, what is left out and why, and which of Go's tests are ported.

| Package | Tier | From | Tests |
|---|---|---|---|
| `sync/atomic` | 0 | Go 1.27.3 | 85 |
| `sync` | 0 | Go 1.27.3, and channels of its own | 30 |
