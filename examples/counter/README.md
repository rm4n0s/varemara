# A counter without a window

Run `varemara run ./examples/counter` from the repository root.
A single activation increments the count and renders a label and a
four-colour icon. No display, toolkit or GPU is needed.

[The model](model/model.vare) keeps the count across frames. Each render
uses a temporary arena to decode the embedded 2 × 2 BMP, scale to 4 × 4
and find directional runs in `A אב`. The two ranges are inclusive rune
indices. Each rune advances the pen by 48 units of 1/64 pixel. These are
synthetic advances. A text engine still has to shape glyphs and measure
their actual widths. The frame keeps copies of the positions and pixels.

Run `go test -count=1 ./internal/e2e -run '^TestHeadlessCounter$'` on Linux
amd64 with a C compiler, Clang, wasm-ld and Node. The [C host](driver/main.c)
loads the [application mailbox](../applib) and links the renderer. It
copies the frame into a mapping before shutdown, checks it afterwards,
unmaps the pixels and closes both pipe descriptors. The [page host](driver/check.mjs)
delivers a JavaScript event and waits until the next turn before checking
the frame. It removes the listener before releasing the registration and
replays a queued event after the next startup. Both hosts check ten cycles.
