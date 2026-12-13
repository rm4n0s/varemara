# `done`

## Errors and their tags

| Go | Here |
|---|---|
| `Join` | `Nothing`: a table of another section is not read |

## Outcomes

The outcomes of the package.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Open` | `Opened` | `name`: the name of the file |
| `File.Close` | `Closed` | |
| `File.serve` | `Served` | |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `File.Stat` | `runtime.Nanotime` | it reads the program's own state |

## SIMD

| Function | Why |
|---|---|
| `File.Nothing` | another section |
