# `internal/netfd`

Varemara's own, in the place of Go's `internal/poll`: it is no port of a package of Go, so it lacks nothing and changes nothing. Its tests are in `netfd_test.vare` and the program `testdata/run/20.2-layout`.

## Outcomes

FD.Move transfers an open descriptor only when its reference count is zero. It clears the source atomically and leaves failed transfers untouched.

The sockets of the package `net` stand on this package, and the functions of `net` that a program calls grow what happened: `Dialed`, `Listening`, `Accepted`, `Read`, `Written` and `Shut` (SPEC §17.5, and the table of `net`). A function of this package that calls the layer of the runtime grows nothing of its own, since the one that calls it does: where two layers of the library do the same thing, one of them grows, and that is `net`, which knows the address that the program meant and the leaf's values (`network`, `address`, `remote`, `bytes`).

### Outcomes

| Function | Outcome | Values |
|---|---|---|

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `FD.Open` | `runtime.Socket` | another function grows for it: `Dialer.Dial` grows `Dialed` and `ListenConfig.Listen` grows `Listening`, once the socket is connected or listens |
| `FD.Bind` | `runtime.Bind` | another function grows for it: `ListenConfig.Listen` grows `Listening` behind it |
| `FD.Listen` | `runtime.Listen` | another function grows for it: `ListenConfig.Listen` grows `Listening` behind it |
| `FD.TryConnect`, `FD.FinishConnect` | `runtime.GetsockoptInt`, `runtime.Getpeername`, `runtime.Connect` | another function grows for it: `Dialer.Dial` grows `Dialed` behind it |
| `FD.TryAccept` | `runtime.Accept` | another function grows for it: `TCPListener.Accept` and `UnixListener.Accept` grow `Accepted` behind it |
| `FD.TryRecv` | `runtime.Recv` | the connection records the successful read once |
| `FD.TryReadMsg` | `runtime.Recvmsg` | the loop owns the final packet completion across retries |
| `FD.Pair` | `runtime.SocketPair` | reserve two local endpoints without transmitting data |
| `FD.TrySend` | `runtime.Send` | the connection records the complete write, including any short transfers |
| `FD.ReadMsg` | `runtime.Recvmsg` | another function grows for it: `conn.ReadFrom` grows `Read` behind it, with the sender and the number of bytes |
| `FD.Shutdown` | `runtime.Shutdown` | it shuts one direction of a connection, which `net` does in `CloseRead` and `CloseWrite`; `Close` grows `Shut` |
| `FD.LocalAddr`, `FD.RemoteAddr` | `runtime.Getsockname`, `runtime.Getpeername` | it reads the program's own state: the address that a socket has |
| `FD.SetOption` | `runtime.SetsockoptInt` | an option of a socket is state of the program: nothing goes over the network |

## SIMD

Nothing: the bytes of a connection are moved by the system.

TryReadMsg and TryWriteMsg perform one nonblocking message transfer for
the loop owner. ReadMsg and WriteMsg use the same receive and send
attempts with the synchronous wait and deadline rules.

FD.Pair creates two nonblocking local descriptors through runtime.SocketPair
where supported. Both ends are closed on configuration failure.
