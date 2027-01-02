# HTTP with a shared error policy

Run `varemara run examples/http` and `varemara test examples/http`. The first
server sets `ts.Config.Async` before `ts.StartTLS()` and uses the loopback
certificate and trusted client from `net/http/httptest`. To serve those routes
on your own address, set `Addr`, `Handler` and `Async` on an `http.Server`
and call `ListenAndServeTLS("cert.pem", "key.pem")`.
Try `varemara cant examples/http Stand.take` to see which failures can reach
the handler. The server logs their routes and sends a 404 for an unknown fruit
or 409 for an empty bin.

Then two plain HTTP/1 servers use the same mux setup. Both serve
`GET /health`, extract a parameter from `POST /buy/{fruit}` and copy the
request body for `POST /echo`. One uses the default thread per connection.
The other shares eight handler threads across two I/O loops. Neither the
routing code nor the error policy depends on the thread count.

See [the guide](../../docs/GUIDE.md#asynchronous-http) for limits and shutdown.
On Linux, `scripts/proof.sh 73.6-http examples/http -script=proof.sh` runs the
comparison in [Measurements](../../docs/BENCHMARKS.md#http-servers-step-736).
The Python driver controls the example's `measure` mode over standard input.

[The event stream](events.vare) sends three server-sent events. The inline
handler transfers an owned counter to ContinueResponse and returns. Each
timer starts after the previous write finishes. Release frees the counter
on completion or disconnect. A rejected registration leaves the handler
responsible for freeing the counter.

[Outbound calls](outbound.vare) shows two ways to return from an inline
HTTP/1 handler while the server keeps working. The summary joins two
responses in order. The stream relays one response with backpressure.
Run `varemara test -run TestOutbound examples/http` to try both locally.
