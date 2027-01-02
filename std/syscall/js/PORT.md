# `syscall/js`, ported

Ported from Go 1.27.3 src/syscall/js/js.go, func.go and js_test.go. The host
in misc/wasm/varemara.js is written for the Varemara ABI. The Go
source is BSD 3-Clause, third_party/go/LICENSE.

## Changed

The value API is for js/wasm32. On other targets the same operations
report Unsupported without importing any browser functions. Use
ValueOf for nil, a primitive scalar or an existing Value. Set, SetIndex,
Invoke, Call and New take Values. They borrow the arguments.
Call binds the receiver. The zero Value is undefined. Null is distinct.
Type.String does not allocate. The Go name CopyBytesToGo means copying
into a Varemara slice. Both directions accept Uint8Array and
Uint8ClampedArray and stop at the shorter length.

## Left out

- `Error` and `ValueError` and their methods become tagged failures.
- FuncOf takes a synchronous callback with a cant result. It returns no JavaScript value.
- No implicit conversion of maps and slices, garbage collector or
  blocking wait for an asynchronous JavaScript result.

## Errors and their tags

InvalidValue rejects a foreign owner or a retired generation. TypeMismatch
rejects an unsupported conversion, receiver or argument. Exception reports
a JavaScript throw. Unsupported indicates an absent host. Exhausted means
the host table has no free slot. InvalidCallback rejects a nil function. NoMemory reports string or registration allocation failure. The Is predicates inspect these tags.
The existing module exit exception still reaches run or load.

## Memory

Release every returned Value exactly once. Copies share a reference.
ValueOf applied to a Value creates an independent reference. Undefined
and Null use no slots. A property holds the JavaScript value independently
of its reference. Value.String allocates with its last allocator and the
caller uses strings.Free. LiveValues reports this module's outstanding
references. The host recreates memory views for each call and retains no
borrowed pointer across calls. A 63-bit handle carries 21 bits each of
owner, generation and slot. Slots retire before generation wrap.

FuncOf clones the closure. Keep borrowed captures and the allocator alive
until the last invocation returns. The receiver and argument references
belong to the current invocation. Retain them with ValueOf if needed.
Remove the listener with its original function before Func.Release.
A queued call to that function becomes a no-op, even after slot reuse.
A failed callback throws a JavaScript Error carrying its tag. The host
function dispose(lib) retires the remaining registrations and references.
Use load for callbacks that outlive the initial call. The run host cleans
up when main returns.

## Outcomes

None. The value operations return their result synchronously.

## SIMD

The host copies bytes with typed array operations. There is no byte or
numeric array conversion loop in the port. The callback loop borrows each argument through a separate host call.

## Tests

TestPageValues builds a program and a shared library. Node checks run,
load, receiver binding, exceptions, Unicode and NUL, numeric, Boolean and
array conversions, missing properties, stale and foreign handles and
short copies across memory growth. A WASI build checks the absence of
page imports. TestZeroValue, TestStatus, TestStringAllocation and TestNoPage cover type names,
the two sentinels, failure routes and the unsupported target path.

TestFuncOf checks registration failures. TestPageCallbacks exercises
nested delivery and slot reuse in Node and a real button in Chromium.

### Browser completion queue

EventLoop is a js/wasm32 addition. It uses FuncOf and owned Value clones.
Host callbacks enqueue one event. Poll transfers ownership and disconnects
both handlers. Cancel removes pending delivery and queued results. Free
retires the queue without resetting its serial numbers. The offline fixture
in examples/async-host/browser checks DOM, timer, promise, fetch and stream
delivery, limits, late callbacks and disposal in Node and Chromium.
