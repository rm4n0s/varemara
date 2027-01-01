# A one-shot button

From this directory run
`varemara build -target js/wasm32 -lib shared -o event.wasm .`.
Serve this directory over HTTP and open index.html. The first click
changes the label and unregisters the listener. Subsequent clicks have
no effect. The page disposes the module when it leaves.

The browser owns the DOM. The callback borrows the button, releases
its registration during delivery and reads its captured label before
returning. The host releases the capture only after the call completes.
