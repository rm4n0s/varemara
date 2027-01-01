# applib

The part of an app that is written in Varemara, as a library with a header of C ([SPEC](../../docs/SPEC.md) §23.3). It includes three text functions.

| Function of C | What it shows |
|---|---|
| `int32_t applib_count(uint8_t *text)` | a text goes in and a number comes out: how many words it has |
| `int32_t applib_check(uint8_t *text, uint8_t *route, int32_t size)` | something fails inside: the text is no setting such as `width = 80`, and the caller gets the route of the error, `parseSetting.NoEquals` |
| `int32_t applib_each(uint8_t *text, void *f, void *with)` | the library calls a function of C that it is given, once for every word. A pointer to a function of C is an address in Varemara, so `call.c` has the line that calls it |

Each function that C calls has the directive `//vare:export`, and starts with an empty context: it says itself which allocator it has.

The callback passed to `applib_each` has the signature
`void (*)(void *with, const char *word, int32_t index)`. The word is valid
for the duration of the callback.

```
varemara test ./examples/applib
varemara build -lib shared -o libapplib.so ./examples/applib
varemara build -lib shared -target android/arm64 -o libapplib.so ./examples/applib
```

The second and the third line write `libapplib.so` and `applib.h`. [`examples/android`](../android) is an app that loads it.

The [iPhone app](../ios) imports the generated header as a Swift module. Its test builds and links a static XCFramework for the simulator.

The event example uses one 32-byte mailbox. Register the UI thread with
`applib_start()`. A positive handle accepts posts until shutdown. Pass
it and a nonempty byte buffer to `applib_post` on any thread. It returns
1 after copying, 0 when full and −1 for invalid input. On the owner thread
`applib_take` returns the number of bytes, 0 for an empty mailbox or −1
for an invalid handle, short buffer or wrong thread. Stop the producers,
join outstanding callbacks and drain the mailbox. Then `applib_stop`
returns 1 on the owner thread. Never use a function pointer after unload.
See [the C host](../../testdata/e2e/76.3-host/main.c) for both link modes.
