# Browser events

Build the WebAssembly library and run the offline browser fixture from
the repository root. Set BROWSER to your Chromium executable if needed.

```sh
VAREMARA=varemara BROWSER=chromium-browser examples/async-host/browser/check.sh
```

The check uses Node and a fresh browser profile. It exercises promises, a
timer, an EventTarget, a data URL and a ReadableStream. The module polls one
completion per call and checks that shutdown releases every handle before
initializing a replacement loop. See [the host guide](../../std/ASYNC.md).
