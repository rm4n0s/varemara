# `database/sql/driver`, ported

Source: Go 1.27.3, `reference/go/src/database/sql/driver` (`driver.go`, `types.go`, and the test `types_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. `value.vare` is written for this package, after the type `Value` of Go's `log/slog`.

The interfaces that a driver implements, the type `Value`, and the converters between values. The library has no driver.

`go run ./cmd/portcheck database/sql/driver` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `type Value any` | a struct with a kind: `Int64Value(5)`, `StringValue(s)`, `v.Kind()`, `v.Int64()`, `v.Text()`, and `AnyValue(v)` for what a driver knows beyond that | below |
| `Conn.Begin() (Tx, error)` and `ConnBeginTx.BeginTx(ctx, opts TxOptions) (Tx, error)` | `Conn.Begin(opts TxOptions) Tx cant BadConn` | there is one form of each interface, and it has what the newest one of Go has: the token is `context.cancel` (P33) |
| `Stmt.Exec(args []Value)`, `StmtExecContext.ExecContext(ctx, args []NamedValue)` | `Stmt.Exec(args []NamedValue) Result cant BadConn` | the same |
| `Stmt.Query`, `Execer.Exec`, `Queryer.Query`, `Conn.Prepare` and their `Context` twins | the same way | the same |
| `type Result interface` | a struct that a driver makes with `RowsAffected(n)` or `NewResult(id, n)` | a value that needs no memory; a function cannot return a value that is no pointer as an interface (SPEC §5.1) |
| `type RowsAffected int64` | `func RowsAffected(n int64) Result` | a driver writes the same: `return driver.RowsAffected(1)` |
| `ValueConverter.ConvertValue(v any) (Value, error)`, `Valuer.Value() (Value, error)`, `NamedValueChecker.CheckNamedValue(*NamedValue) error` | the same with `cant` | |
| `driver.Bool`, `driver.Int32`, `driver.String`, `driver.DefaultParameterConverter` returned as a `ValueConverter` | `&driver.Bool` and so on | SPEC §5.1 |

- **Why `Value` is a struct.** An interface points to what it holds, and a value that is no pointer is copied to a variable of the function that puts it there (P29). `dest[i] = n` in `Rows.Next`, with a `dest []any` and an `int64`, would compile and point to a variable that is gone when `Next` returns; a `ConvertValue` that returns an `int64` would not compile. Every number would need memory that outlives the call. A struct that holds the value itself is right in both directions, needs no memory, and is what `log/slog` does in Go. `IsValue` and `Scanner.Scan` still take an `any`: what goes into a call is good until it returns.
- **Memory is the driver's, and has an end.** What ends a value gives back its memory: `Close` of a `Conn`, `Stmt`, `Rows` and `Connector`, and `Commit` or `Rollback` of a `Tx`. `database/sql` calls it once, whether a call before it failed or not, and in the order rows, statement, transaction, connection. The package comment says the whole rule.
- **What a driver keeps it copies.** The query and the arguments are good until `Prepare`, `Exec` or `Query` returns (`Value.Clone`).
- **`ValueOf`**, `Value.Clone`, `Value.Free`, `Value.String`, `Value.IsNull` and the type `Kind` are what a struct needs that an `any` does not.
- **`String`**, the converter, writes a number, a bool and a time; Go writes every value with `fmt.Sprintf("%v")`.
- **`DefaultParameterConverter`** converts a value whose type has a name of its own by its underlying type, as Go does, when that is a number, a bool or a string. A named `[]byte`, and a pointer to a named type, are not converted: the description of a type does not say what it is made of in every program.

## Left out

| What | Why |
|---|---|
| `ConnPrepareContext`, `ConnBeginTx`, `ExecerContext`, `QueryerContext`, `StmtExecContext`, `StmtQueryContext` | merged with the interface without `Context` |
| `ErrBadConn`, `ErrSkip`, `ErrRemoveArgument` | tags, below |
| `RowsAffected.LastInsertId`, `RowsAffected.RowsAffected` | the methods of `Result` |
| `RowsColumnTypeScanType` | a `reflect.Type` |
| `uuid.UUID` and decimal types as arguments | see `database/sql` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrBadConn` | a tag with the name `BadConn`, of any function of the driver | |
| `ErrSkip` | a tag with the name `Skip` | |
| `ErrRemoveArgument` | a tag with the name `RemoveArgument` | |
| `io.EOF` of `Rows.Next`, `NextRow` and `NextResultSet` | the tag `EOF` of that method: `driver.Rows.Next.EOF` | |
| `no LastInsertId available after DDL statement`, `LastInsertId is not supported by this driver` | `Result.LastInsertId.NoLastInsertId` | |
| `no RowsAffected available after DDL statement` | `Result.RowsAffected.NoRowsAffected` | |
| `sql/driver: couldn't convert %v (%T) into type bool` | the tag `NotBool` of `Bool.ConvertValue` | `value`, `typeName` |
| `sql/driver: value %d overflows int32` | the tag `Overflow` of `Int32.ConvertValue` | `value` |
| `sql/driver: value %q can't be converted to int32`, `unsupported value %v (type %T) converting to int32` | the tag `NotInt32` of `Int32.ConvertValue` | `value`, `typeName` |
| `nil value not allowed` | `NotNull.ConvertValue.IsNull` | |
| `non-Value type %T returned from Value` | the tag `NotValue` of `DefaultParameterConverter.ConvertValue` | `typeName` |
| `uint64 values with high bit set are not supported` | `HighBit` there | |
| `unsupported type %T, a %s` | `Unsupported` there | `typeName` |

`BadConn`, `Skip` and `RemoveArgument` are known by their name, because the function that finds out that a connection is gone is seldom the method that `database/sql` calls: a helper that writes to the connection fails with `BadConn`, and the methods pass it on with `try`. The interfaces list the three where they are looked at, so `driver.Conn.Prepare.BadConn` can be compared too. The end of the rows is known by the exact tag: a `Next` that reads from a connection passes on an `EOF` of that connection, which is an error.

## Memory

- `Value.Clone(a)` allocates the bytes of a string or a `[]byte`, which `Value.Free(a)` gives back. `Value.String(a)` allocates the text.
- `String.ConvertValue` allocates the text of a number, a bool or a time from `context.allocator`; `database/sql` gives it an arena that ends with the query.
- `Value.Bytes` does not allocate, and neither does `Value.Text`: they are views. `Kind.String` does not allocate: the names are constants.

## SIMD

Nothing: there is no loop over bytes. Go has no assembly for the package.

## Tests

6 tests. The additional test covers wrapped integers and the upper bound of a signed 64-bit value.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `types_test.go` | 1 | 1: `TestValueConverters`, with more cases for the converters and without the decimal type | |

Added: `TestTags` (each tag by its route), `TestResult`, `TestIsValue`, `TestValueClone`. The program `testdata/run/23.3-panic-value` reads a `Value` as another kind. The interfaces are tested by `database/sql`.

### Optional nonblocking requests

AsyncExecer and AsyncQueryer extend the corresponding connection interfaces
for submissions. Initiate the request without waiting. The SQL worker calls
Finish on PendingExec or PendingQuery exactly once with the connection locked,
converted arguments live and the same cancellation token. Finish must retire
physical work before returning. Use Skip only before issuing a command. Report
BadConn only when retrying is safe. Existing drivers keep their current path.

Start may refuse a request with BadConn before dispatch. A BadConn from
Finish retires the connection and propagates unchanged. SQL cannot tell
whether that command took effect and makes no second attempt.
