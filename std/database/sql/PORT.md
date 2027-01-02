# `database/sql`, ported

Source: Go 1.27.3, `reference/go/src/database/sql` (`sql.go`, `convert.go`, `closemu.go`, `ctxutil.go`, `internal/sql.go`, and the tests `sql_test.go`, `convert_test.go`, `closemu_test.go`, `fakedb_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The whole package: `DB` with its pool of connections, `Conn`, `Tx`, `Stmt`, `Rows`, `Row`, `Result`, the `Null...` types and `Null[T]`, `Register` and `Open`. There is no driver in the library; `testdata/run/23.3-driver` is a small one that a program writes for itself. What a driver implements is `database/sql/driver`, with a `PORT.md` of its own. `database/sql/internal` is Go's package of the same name: the state that a driver with `RowsColumnScanner` passes through; it has the index of the column too, for the error.

`go run ./cmd/portcheck database/sql` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `Close` of a `DB`, `Conn`, `Stmt`, `Rows`, and `Commit` and `Rollback` of a `Tx` end the work, and the collector takes the memory | the same methods do the same, and may be called again; each type has a method `Free()` besides, which closes what is open and gives the memory back | there is no collector. `Free` cannot fail, so it stands behind `defer`, where a call with an error cannot stand |
| `func (db *DB) ExecContext(ctx context.Context, query string, args ...any) (Result, error)` and the other methods with `Context` | `func (db *DB) Exec(query string, args ...any) Result cant` | the token is `context.cancel` (P33) |
| `func (db *DB) BeginTx(ctx context.Context, opts *TxOptions) (*Tx, error)`, `func (db *DB) Conn(ctx context.Context) (*Conn, error)` | without `ctx`; `Begin()` is `BeginTx(nil)` | P33 |
| `func Open(driverName, dataSourceName string) (*DB, error)`, `func OpenDB(c driver.Connector) *DB` | with `a mem.Allocator = context.allocator` last | the `DB` keeps the allocator, and everything that is made from it has its memory there |
| `type Result interface` | `type Result = driver.Result`, a value | nothing to free, so a program may throw it away |
| `func (r *Row) Scan(dest ...any) error` | the same, and it gives the `Row` back, whether it fails or not. `Row.Free` is for a `Row` without a `Scan` | `try db.QueryRow(q).Scan(&name)` leaves nothing behind |
| `func (rs *Rows) ColumnTypes() ([]*ColumnType, error)` | `func (rs *Rows) ColumnTypes(a mem.Allocator = context.allocator) []ColumnType cant` | one block |
| `func (rs *Rows) Err() error`, `func (r *Row) Err() error` | `Err() cant` | `try rows.Err()`, as `bufio.Scanner.Err` |
| `ConvertAssign(ctx driver.ScanContext, dest any, src driver.Value) error` | the same; its tags are those of every failing conversion | |
| `Null[T].V` and the fields of the other `Null` types | the same; `Scan` allocates the string of a `NullString` | |
| an init function of a driver calls `Register` | the program calls it, or a function of the driver that does | the port was written before `init` functions existed (SPEC §24.2) and stays as it is |

- **A `driver.Value` is a struct** and not an `any` (the reason is in `driver/PORT.md`). A program does not see it, unless it scans into a `*driver.Value`.
- **`Scan` into an `*any`** stores one block of `context.allocator` that has the value and behind it the bytes of a string or a `[]byte`: an interface only points to what it holds. `FreeAny(v, a)` gives it back.
- **The connection opener is gone.** Go has a goroutine for each `DB` that opens the connections which the waiting calls need after a bad one was dropped. Here a call that waits sleeps on a token of its own, below the one of `context.cancel` (`cancel.New`); whoever has a connection for it, or the permission to open one, or closes the `DB`, writes that into the request and cancels the token. So a waiting call needs no thread, and a cancelled token, a deadline and an answer wake it the same way. It opens the connection itself, with its own token.
- **The connection cleaner is a thread** that starts with the first connection that comes back after `SetConnMaxLifetime` or `SetConnMaxIdleTime` gave it work, and stays until `DB.Free`, which joins it. Go's goroutine ends when there are no connections and starts again. As in Go it looks at most once in a second.
- **A `Tx` and a `Rows` under a token have a thread** that waits for it, as Go's `awaitDone`, and `Free` joins it. Without a token there is none. A `Rows` of a `Tx` under the same token has none either: the one of the `Tx` closes it. `Commit` and `Rollback` close the open `Rows` of the `Tx` themselves, where Go's goroutines do it.
- **Every statement of a connection is listed there**, also one that a `Conn` or a `Tx` prepared, so that a driver sees its statements closed before their connection. Go leaves such a statement to the `Stmt`. The statement of a `Conn` or a `Tx` with a `Rows` that is still open is closed after the `Rows`, as Go does it for a `Stmt` of a `DB`.
- **A cursor in a row that the program did not scan is closed** with the row, and a `Scan` into a `Rows` variable that holds a cursor closes that one first. Go leaves both to the collector. The cursors of a `Rows` are closed before it.
- **RawBytes** of a value that is no `[]byte` have memory of an arena of the `Rows`, used again by the next `Scan`. Go appends to one buffer, whose old block the collector keeps for the columns before.
- **The error of a conversion names the column by its metadata** (`column`, `name`), and so does one of a driver that scans itself with `ConvertAssign`. The error of a `Scanner`, of a `Valuer` or of a converter of the driver is passed on as it is, with its route: an error cannot be wrapped.
- **A connection that is dropped as it is taken** from the pool, because it is too old or its session does not reset, is marked as in use and never given back. What a closed `Stmt` had prepared on it, and left there to be closed when it comes back, is closed before the connection is; Go leaves it to the collector.
- **A `Stmt` of `Tx.Stmt` that could not be prepared** fails in `Exec` and `Query`, as in Go; its `Close` does not fail.
- **`Tx.Free` without a `Commit`** rolls back.
- A `nil` pointer as an argument is NULL, also when its type has a method `Value` with a pointer receiver, which Go would call.
- `driverConn`, `driverStmt`, `Stmt`, `Conn`, `Rows` and `DB` count who still points to them, where Go has the map `dep` and the collector. The comments say who that is.
- Test hooks that Go loads from an `atomic.Value` are plain variables.

## Left out

| What | Why |
|---|---|
| `DB.ExecContext`, `DB.PingContext`, `DB.PrepareContext`, `DB.QueryContext`, `DB.QueryRowContext`, `Conn.ExecContext`, `Conn.PingContext`, `Conn.PrepareContext`, `Conn.QueryContext`, `Conn.QueryRowContext`, `Tx.ExecContext`, `Tx.PrepareContext`, `Tx.QueryContext`, `Tx.QueryRowContext`, `Tx.StmtContext`, `Stmt.ExecContext`, `Stmt.QueryContext`, `Stmt.QueryRowContext` | merged with the method without `Context` (P33). A `Conn` has only those in Go, so it has `Exec`, `Ping`, `Prepare`, `Query` and `QueryRow` here |
| `ErrNoRows`, `ErrTxDone`, `ErrConnDone` | tags, below |
| `ColumnType.ScanType` | a `reflect.Type` |
| `Scan` into a pointer to a type with a name of its own, to a pointer, and to any other type that is not listed at `Rows.Scan` | reflection: the tag `UnsupportedScan`. A `Null` type takes the place of a pointer to a pointer; a program makes a type of its own a `Scanner` |
| `uuid.UUID` as an argument and a destination | the package `uuid` is not ported |
| the interfaces `decimalDecompose` and `decimalCompose` | for decimal types outside the library, which do not exist |
| the fields `_NamedFieldsRequired` | they are for `go vet` |
| what happens when a driver or the function of `Raw` panics | a panic ends the program |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrNoRows` | `Row.Scan.NoRows` | |
| `ErrTxDone` | the tag `TxDone` of `Tx.Commit`, `Tx.Rollback`, `Tx.Exec`, `Tx.Query`, `Tx.Prepare`, `Stmt.Exec` and `Stmt.Query` | |
| `ErrConnDone` | the tag `ConnDone` of `Conn.Close`, `Conn.Ping`, `Conn.Exec`, `Conn.Query`, `Conn.Prepare`, `Conn.Raw`, `Conn.BeginTx`, `Stmt.Exec` and `Stmt.Query` | |
| `ctx.Err()` | the error of `cancel.Check`: `Cancelled` or `DeadlineExceeded` | |
| `sql: unsupported Scan, storing driver.Value type %T into type %T`, in `Scan error on column index %d, name %q: %w` | `ConvertAssign.UnsupportedScan` | `column`, `name`, `source`, `dest` |
| `converting NULL to %s is unsupported` | `ConvertAssign.IsNull` | `column`, `name`, `dest` |
| `converting driver.Value type %T (%q) to a %s: invalid syntax`, `couldn't convert %q into type bool` | `ConvertAssign.Syntax` | `column`, `name`, `value`, `source`, `dest` |
| `...: value out of range` | `ConvertAssign.Range` | the same |
| `destination pointer is nil` | `ConvertAssign.NilPointer` | `column`, `name`, `dest` |
| `destination not a pointer` | `ConvertAssign.NotAPointer` | `column`, `name`, `dest` |
| `invalid context to convert cursor rows, missing parent *Rows` | `ConvertAssign.NoParentRows` | |
| `sql: Scan called without calling Next` | `Rows.Scan.NextNotCalled` | |
| `sql: expected %d destination arguments in Scan, not %d` | `Rows.Scan.WrongCount` | `expected`, `got` |
| `sql: Rows are closed` | the tag `RowsClosed` of `Rows.Scan`, `Rows.Columns` and `Rows.ColumnTypes` | |
| `sql: no Rows available` | the tag `NotAvailable` of `Rows.Columns` and `Rows.ColumnTypes` | |
| `sql: RawBytes isn't allowed on Row.Scan` | `Row.Scan.RawBytesDest` | |
| `sql: unknown driver %q (forgotten import?)` | `Open.UnknownDriver` | `name` |
| `sql: database is closed` | `DB.conn.Closed`, a step of every call that needs a connection | |
| `sql: statement is closed` | `Stmt.connStmt.StmtClosed` | |
| `sql: Tx.Stmt: statement from different database used` | the tag `OtherDatabase` of `Stmt.Exec` and `Stmt.Query` | |
| `sql: expected %d arguments, got %d` | `driverArgsConnLocked.ArgumentCount` | `expected`, `got` |
| `name %q does not begin with a letter` | `driverArgsConnLocked.BadName` | `name` |
| `sql: converting argument %s type: unsupported type %T` | `driverArgsConnLocked.UnsupportedArgument` | `ordinal`, `name`, `typeName` |
| `non-subset type %T returned from Value`, `driver ColumnConverter error converted %T to unsupported type %T` | `checker.checkColumn.Unsupported` | `typeName` |
| `driver.ErrBadConn` inside the pool | `DB.conn.BadConn`, `discard.BadConn` | |
| `sql: driver does not support non-default isolation level` and the like | the driver's own errors: it sees the options and the names | |
| `sql: duplicate driverConn close` | gone: a connection is closed once | |

A column is -1 when `ConvertAssign` does not work for a `Rows`. Registering a driver twice, or nil, is a panic, as in Go.

## Memory

- `Open` and `OpenDB` allocate the `DB` from `a`; `DB.Free` gives it back. `DB.Query`, `DB.Prepare`, `DB.Begin`, `DB.BeginTx`, `DB.Conn`, `DB.QueryRow` and the methods of the same names of the other types allocate what they return from the allocator of the `DB`; `Free` of each gives it back, and for a `Row` its `Scan`. The `DB` may be freed before the others: its memory goes with the last of them.
- The statements of a `Tx` are given back by `Tx.Free`, so `tx.Stmt(s).Exec(...)` leaves nothing behind; `Stmt.Free` does it earlier.
- `Rows.Scan`, `Row.Scan` and `ConvertAssign` allocate for a `*string`, a `*NullString`, a `*[]byte`, a `*any` and a `*driver.Value`: one block of `context.allocator` each, which the caller frees with `strings.Free`, `free`, `FreeAny` and `Value.Free`. What the variable held before is not freed, as with `fmt.Sscan`.
- `Drivers(a)` and `Rows.ColumnTypes(a)` allocate a list, which the caller frees with `free(list, a)`. `IsolationLevel.String(a)` allocates the string.
- `Rows.Columns` does not allocate: the list is the driver's. Neither does `ColumnType.Name` (it does not allocate: a view) or `ColumnType.DatabaseTypeName` (it does not allocate: a view).
- The arguments of a query, and what their converters need, stand in 1 KB of the stack of the function, and beyond that in memory of the `DB`; all of it is given back when the driver has returned.
- `Register` keeps its map in memory of the heap that is never given back.

## SIMD

Nothing: the work is done by the driver and by `strconv` (`ParseInt`, `ParseFloat`), which lists its own loops. Go has no assembly for the package.

## Tests

134 tests. Most run three times, with drivers that have none, most and all of the optional interfaces.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sql_test.go` | 112 | 106 | `TestDriverPanic`, `TestBadDriver` (`recover`), `TestQueryExecContextOnly` (there is one form of each interface), `TestCursorDoubleRowsPointer` (a pointer to a pointer), `TestNullUUIDParam` (`uuid`); `TestNullTypeScanNil` is a part of `TestNullTypeScanErrorConsistency` |
| `convert_test.go` | 8 | 6 | `TestDecimal`, `TestUserDefinedBytes` (the types that are left out) |
| `closemu_test.go` | 4 | 3 | `TestClosingMutexPanics` (`recover`) |
| `fakedb_test.go` | 1 | 1 | |
| the benchmarks and the examples | | | all |

What changed in them: the fake driver has its memory from the `DB` and gives it back when it is closed, so every test that leaves something open leaks; its `PANIC` command is gone. Go's tests run with a clock of their own and `synctest`. Here a connection is made older by changing its time (`TestConnMaxLifetime`, `TestMaxIdleTime`, `TestConnExpiresFreshOutOfPool`), and what another thread has to do is waited for (`waitUntil`). The queries of a batch of `TestMaxOpenConns` and `TestStmtCloseDeps` meet in the fake driver before they sleep: none goes on until all 50 are there or wait for a connection, which Go has from its clock. `TestMaxIdleTime` cannot ask for the exact time of the next look of the cleaner, and takes what is up to 30 minutes short of it. `TestClosingMutex` sees that one of its two readers sleeps, not both. The hooks of Go's tests that fail a test when a connection does not close count the failures, since connections close in other threads; `testCloseConnBeforeStmts` holds the connection that it looks at after its last user. `testRowsColumnTypes` has a table of its own for what a column says of itself, and scans the rows of Go's into variables named here, since `ScanType` is left out; `testCursorNull` expects `UnsupportedScan`, since there is no pointer to a pointer. `TestConcurrency` makes 200 requests on 4 threads for each of its 9 kinds, where Go makes 500. `TestTypedString` and a part of `TestPointerParamsAndScans` expect the failure `UnsupportedScan`. `TestNamedValueChecker` has a driver that converts its own types to a `Value`, since nothing can scan them back.

18 tests are written for this port: a `Stmt` on a connection that is dropped as it is taken, the tags that no test of Go asks for by their routes, the order of `Free`, `Close` after `Close`, the threads of a `Tx` and a `Rows`, deadlines, what wakes a waiting call, who closes a cursor, the memory of an `any`. The programs `testdata/run/23.3-driver` (a driver outside the library) and `23.3-panic-register`.

The tests pass under the thread sanitizer too.

### Asynchronous submissions

ConnAsync, PingAsync, PrepareAsync, ExecAsync and QueryAsync on DB use a
caller-provided async.Pool. Conn and Stmt expose the operations they support.
The worker uses the same connection wait list, argument conversion and retry
policy. The loop retains handles, text, argument slices and destinations through
Check. Keep argument values alive and unchanged, including data reachable
through interfaces. Use a thread-safe DB allocator and keep the query's parent
token alive until Rows.Free. A successful Check transfers ownership of a
connection, statement or rows. Free it as for the synchronous call.

### Rows and transactions

BeginAsync keeps its source until Tx.Free. Reserve each Tx and Rows
exclusively through Check. A second submission on the same object is
refused. Commit and rollback retain the driver's final outcome, including
an uncertain effect if cancellation races commit. Never replay that write.

NextAsync and NextResultSetAsync return one or zero in Completion.N.
ReadAsync invokes the visitor on the worker for up to the requested row
count. Scan there. A false result closes early. N counts successful visits
before any error. RawBytes loans expire before advancing and at visitor
return. Scan into a byte slice for a separately allocated copy. CloseAsync
releases the driver resources. Free after the last completion releases the
wrapper and any token watcher. A cancelled queued operation may never run.

### Driver shutdown

NewWorkers keeps a separate discard thread so a late connection can be
returned when all query workers need one. Control handles CloseAsync on
DB, Conn, Stmt or Rows and RollbackAsync on Tx. Stop producing calls and
retain a free loop slot for shutdown. Validation, reset and driver locking
remain in DB. BadConn before initiation can retry. Once an optional request
has started, Finish cannot cause redispatch. Never record query text,
parameters or row data in outcomes. TestAsyncRetry checks a serialized
recording containing real thread outcomes.
