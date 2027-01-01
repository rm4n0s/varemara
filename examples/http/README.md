# A server and its client over TLS

A web server with three routes and a client that calls it over TLS on the loopback address. One route can fail. The server’s `ErrorHandler` chooses the status by a `switch` on the route of the error, and the client gets the status and the message, not the route.

The server is one of `net/http/httptest`, which serves with the certificate of Go's tests and gives a client that trusts it, so there is no key to make.

```
varemara run examples/http
varemara test examples/http
varemara cant examples/http Stand.take
```
