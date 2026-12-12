# `net`, ported

Source: Go 1.27.3, `reference/go/src/net` (`net.go`, `ip.go`, `mac.go`, `ipsock.go`, `parse.go`, `port.go`, and the tests `ip_test.go`, `mac_test.go`, `parse_test.go`, `port_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package is the network: addresses and their texts, connections over TCP, UDP and Unix sockets, and the names of hosts. It comes in four steps: the addresses and the interfaces (20.4), TCP (20.5), UDP and Unix sockets (20.6), and the client of the DNS (20.7). What is missing until then is under "Left out" with its step.

## Changed

**An address is a value.** Go's `IP`, `IPMask` and `HardwareAddr` are slices of bytes, which the collector frees. Here they hold their bytes (an `IP` is 17 bytes, as an array with its length), so `IPv4`, `ParseIP`, `To4`, `To16`, `Mask`, `CIDRMask`, `ParseCIDR` and `ParseMAC` need no memory, and a `TCPAddr` with an `IP` in it belongs to nobody.

| Go | Here | Why |
|---|---|---|
| `type IP []byte`, `type IPMask []byte`, `type HardwareAddr []byte` | structs | see above |
| `net.IP(b)`, `net.IPMask(b)`, `net.HardwareAddr(b)` | `IPFromSlice(b) (IP, bool)`, `IPMaskFromSlice(b) (IPMask, bool)`, `HardwareAddrFromSlice(b) (HardwareAddr, bool)` | false for a length that is none: 4 and 16 for an address, up to 20 for a hardware address |
| `ip == nil`, `len(ip)`, `ip[i]` | `ip.Len() == 0`, `ip.Len()`, `ip.Bytes()[i]` | `Bytes` is a view of the variable. The zero value is what nil is in Go |
| | `ip == x` | true for the same bytes in the same form; `Equal` as in Go |
| `func (ip IP) String() string`, and `String` of `IPMask`, `IPNet`, `HardwareAddr` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (ip IP) AppendText(b []byte) ([]byte, error)`, `MarshalText() ([]byte, error)` | `AppendText(b [dynamic]byte) [dynamic]byte cant`, `MarshalText(a) []byte cant` | they cannot fail here: an `IP` of another length does not exist |
| `func (ip *IP) UnmarshalText(text []byte) error` | `UnmarshalText(text []byte, _ mem.Allocator = context.allocator) cant InvalidIP` | the form of the package `encoding` |
| `func ParseCIDR(s string) (IP, *IPNet, error)` | `func ParseCIDR(s string) (IP, IPNet) cant InvalidCIDR` | a value |
| `func ParseMAC(s string) (hw HardwareAddr, err error)` | `func ParseMAC(s string) (hw HardwareAddr) cant InvalidMAC` | |
| `func SplitHostPort(hostport string) (host, port string, err error)` | `func SplitHostPort(hostport string) (host, port string) cant MissingPort, TooManyColons, MissingBracket, UnexpectedBracket` | a tag for each message |
| `func JoinHostPort(host, port string) string` | the same with `a` | new memory |

**The interfaces** `Conn`, `PacketConn` and `Listener` list tags, so that `net.Conn.Read.Timeout` stands for the tag of every connection (SPEC §9.2), and have a method `Free`: `Close` ends the connection, also from another thread and while a call waits, and `Free` gives the memory back when nobody uses it any more. `Listener.Accept` takes the allocator of the connection. The address that `PacketConn.ReadFrom` returns belongs to the connection and is good until the next `ReadFrom`.

`IsTimeout(err)` and `IsClosed(err)` are what `err.(net.Error).Timeout()` and `errors.Is(err, net.ErrClosed)` are in Go.

In `parse.vare` a file is read at once, and its lines are views; `nextField` has the work of `getFields` and `foreachField`.

## Left out

| What | Why |
|---|---|
| `Error`, `ErrClosed`, `ErrWriteToConnected`, `AddrError`, `OpError`, `ParseError`, `InvalidAddrError`, `UnknownNetworkError`, `DNSError`, `DNSConfigError` and their methods | they are tags, with what they hold as metadata |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `AddrError{"missing port in address"}` and the other messages of `SplitHostPort` | `MissingPort`, `TooManyColons`, `MissingBracket` ("missing ']' in address"), `UnexpectedBracket` ("unexpected '[' in address", "unexpected ']' in address") | `address` |
| `ParseError{"CIDR address"}` | `InvalidCIDR` of `ParseCIDR` | `text` |
| `ParseError{"IP address"}` | `InvalidIP` of `IP.UnmarshalText` | `text` |
| `AddrError{"invalid MAC address"}` | `InvalidMAC` of `ParseMAC` | `address` |

## Memory

- `IP.String(a)`, `IPMask.String(a)`, `IPNet.String(a)`, `HardwareAddr.String(a)` and `JoinHostPort(host, port, a)` allocate the string, which the caller frees with `strings.Free(s, a)`. `IP.MarshalText(a)` allocates the text, freed with `free(text, a)`.
- `SplitHostPort` does not allocate: its strings are parts of the argument.
- `IPNet.Network` does not allocate.

## SIMD

Nothing here is a loop over many bytes: an address has sixteen.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ip_test.go` | 16 | 14 | `TestLookupWithIP` (step 20.7); `TestIPAppendTextNoAllocs` is a part of `TestIPString`. The cases with an address of a wrong length do not exist here |
| `mac_test.go`, `port_test.go` | 2 | 2 | |
| `parse_test.go` | 2 | 2 | `TestReadLine` writes its file |

Added: `TestSlices`, `TestHostPortTags`, `TestNextField`, `TestText`.
