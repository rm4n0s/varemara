# `net`, ported

Source: Go 1.27.3, `reference/go/src/net` (`net.go`, `ip.go`, `mac.go`, `ipsock.go`, `parse.go`, `port.go`, `dial.go`, `tcpsock.go`, `tcpsock_posix.go`, `tcpsockopt_unix.go`, `sock_posix.go`, `sock_linux.go`, `sockopt_posix.go`, `sockopt_linux.go`, `sockopt_bsd.go`, `ipsock_posix.go`, `udpsock.go`, `udpsock_posix.go`, `sockoptip4_linux.go`, `sockoptip6_posix.go`, `unixsock.go`, `unixsock_posix.go`, `pipe.go`, `iprawsock.go` (the address), `lookup.go`, `lookup_unix.go`, `port_unix.go`, `dnsclient.go`, `dnsclient_unix.go`, `dnsconfig.go`, `dnsconfig_unix.go`, `hosts.go`, `addrselect.go`, and the tests `ip_test.go`, `mac_test.go`, `parse_test.go`, `port_test.go`, `dial_test.go`, `tcpsock_test.go`, `protoconn_test.go`, `udpsock_test.go`, `unixsock_test.go`, `unixsock_linux_test.go`, `pipe_test.go`, `writev_test.go`, `dnsclient_test.go`, `dnsclient_unix_test.go`, `dnsconfig_unix_test.go`, `dnsname_test.go`, `hosts_test.go`, `addrselect_test.go`, `lookup_test.go`, and cases of `net_test.go`, `timeout_test.go`, `listen_test.go`, `error_test.go`), and the tests of every connection of `golang.org/x/net/nettest` (`reference/go/src/vendor/golang.org/x/net/nettest/conntest.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package is the network: addresses and their texts, connections over TCP, UDP and Unix sockets, and the names of hosts. It came in four steps: the addresses and the interfaces (20.4), TCP (20.5), UDP and Unix sockets (20.6), and the client of the DNS (20.7).

## Changed

On Unix, ReadMsgUnix hands all received descriptors to the caller, even on
truncation. UnixConn.ReadUnixRights receives one rights-only message, checks
the limit and close-on-exec flags, and closes all received descriptors on a
rejected transfer. InvalidRights covers bad limits, truncation, missing or
unusable descriptors and other records. NoMemory covers both the input
buffer and the returned slice. A close failure takes precedence after all
closes are attempted. Free the result with its final allocator and close
each file separately. Each descriptor needs its own system call to inspect
the flags. No new numeric transformation is performed here.

**An address is a value.** Go's `IP`, `IPMask` and `HardwareAddr` are slices of bytes, which the collector frees. Here they hold their bytes (an `IP` is 17 bytes, as an array with its length), so `IPv4`, `ParseIP`, `To4`, `To16`, `Mask`, `CIDRMask`, `ParseCIDR` and `ParseMAC` need no memory, and a `TCPAddr` with an `IP` in it belongs to nobody.

| Go | Here | Why |
|---|---|---|
| `type IP []byte`, `type IPMask []byte`, `type HardwareAddr []byte` | structs | see above |
| `net.IP(b)`, `net.IPMask(b)`, `net.HardwareAddr(b)` | `IPFromSlice(b) (IP, bool)`, `IPMaskFromSlice(b) (IPMask, bool)`, `HardwareAddrFromSlice(b) (HardwareAddr, bool)` | false for a length that is none: 4 and 16 for an address, up to 20 for a hardware address |
| `ip == nil`, `len(ip)`, `ip[i]` | `ip.Len() == 0`, `ip.Len()`, `ip.Bytes()[i]` | `Bytes` is a view of the variable. The zero value is what nil is in Go |
| | `ip == x` | true for the same bytes in the same form; `Equal` as in Go |
| `func (ip IP) String() string`, and `String` of `IPMask`, `IPNet`, `HardwareAddr` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (ip IP) AppendText(b []byte) ([]byte, error)`, `MarshalText() ([]byte, error)` | `AppendText(b [dynamic]byte) [dynamic]byte`, `MarshalText(a) []byte` | they cannot fail here: an `IP` of another length does not exist |
| `func (ip *IP) UnmarshalText(text []byte) error` | `UnmarshalText(text []byte, _ mem.Allocator = context.allocator) cant InvalidIP` | the form of the package `encoding` |
| `func ParseCIDR(s string) (IP, *IPNet, error)` | `func ParseCIDR(s string) (IP, IPNet) cant InvalidCIDR` | a value |
| `func ParseMAC(s string) (hw HardwareAddr, err error)` | `func ParseMAC(s string) (hw HardwareAddr) cant InvalidMAC` | |
| `func SplitHostPort(hostport string) (host, port string, err error)` | `func SplitHostPort(hostport string) (host, port string) cant MissingPort, TooManyColons, MissingBracket, UnexpectedBracket` | a tag for each message |
| `func JoinHostPort(host, port string) string` | the same with `a` | new memory |

**The interfaces** `Conn`, `PacketConn` and `Listener` list tags, so that `net.Conn.Read.Timeout` stands for the tag of every connection (SPEC §9.2), and have a method `Free`: `Close` ends the connection, also from another thread and while a call waits, and `Free` gives the memory back when nobody uses it any more. `Listener.Accept` takes the allocator of the connection. The address that `PacketConn.ReadFrom` returns belongs to the connection and is good until the next `ReadFrom`.

`IsTimeout(err)`, `IsClosed(err)` and `IsRefused(err)` are what `err.(net.Error).Timeout()`, `errors.Is(err, net.ErrClosed)` and `errors.Is(err, syscall.ECONNREFUSED)` are in Go.

**Connections** (`sock.vare`, `tcpsock.vare`, `dial.vare`)

| Go | Here | Why |
|---|---|---|
| `TCPAddr` made by `&TCPAddr{...}` and `ResolveTCPAddr(...) (*TCPAddr, error)`, `TCPAddrFromAddrPort(...) *TCPAddr` | values | `*TCPAddr` is the `Addr` still; the ones of `LocalAddr`, `RemoteAddr` and `Listener.Addr` belong to the connection |
| `Dial(network, address string) (Conn, error)`, `DialTimeout`, `DialTCP`, `Dialer.Dial`, `Listen`, `ListenTCP`, `ListenConfig.Listen`, `Accept`, `AcceptTCP` | the same with a last parameter `a mem.Allocator = context.allocator` | the connection is one block of `a`, and its `Free` gives it back |
| `Dialer.DialContext(ctx, network, address)`, `ListenConfig.Listen(ctx, network, address)` | `Dialer.Dial(network, address)`, `ListenConfig.Listen(network, address)` | the token of `context.cancel` stops a `Dial`, an `Accept`, a `Read` and a `Write` that wait (SPEC §17.3) |
| `Dialer.Control func(network, address string, c syscall.RawConn) error`, `ListenConfig.Control` | `func(network, address string, fd int) cant` | a `RawConn` is there for the descriptor |
| `c.SyscallConn()` and its `Control(f func(fd uintptr))` | `c.Control(do func(fd int)) cant` | the same |

| `UDPAddr`, `UnixAddr`, `ResolveUDPAddr`, `ResolveUnixAddr`, `UDPAddrFromAddrPort` | values, as `TCPAddr` | |
| `c.ReadFromUDP(b) (int, *UDPAddr, error)`, `c.ReadMsgUDP` | the address is a value | `c.ReadFrom(b)` gives an address that belongs to the connection, until the next read: threads that read at once call `ReadFromUDP` |
| `c.ReadFromUnix(b) (int, *UnixAddr, error)`, `c.ReadMsgUnix` | the same, the address belongs to the connection until the next read | its name is in the memory of the connection; nil for a socket without a name |
| `ListenMulticastUDP(network string, ifi *Interface, gaddr *UDPAddr)` | `ifi string`, the name of the interface, "" for the one of the system | see `Interface` under "Left out" |
| `Pipe() (Conn, Conn)` | with `a` | one block of memory for both, given back by the second `Free` |

- **The name of a Unix socket without one is empty.** Go shows it as `@`, since it reads the zero byte at its place; a name in no directory keeps all of its bytes here, and Go cuts it at its first zero.
- **A `Write` to a pipe whose other end is closed fails with `Reset`**, as a connection does; in Go it is `io.ErrClosedPipe`, as for an end that this program closed.
- **`Buffers`** go out with `sendmsg` in runs of 32, with the same lock and deadline as a `Write`; Go's `writev` takes 1024.
- **Addresses are tried one after the other**, the time of the deadline divided between them as Go does. Go dials an address of IPv6 and one of IPv4 at once ("Happy Eyeballs").
- `TCPConn.Read` and the other methods call those of `conn`, the part that every kind of connection has, as in Go; the tags are made there: `net.conn.Read.Timeout`. A program asks for the tag of the interface, `net.Conn.Read.Timeout`, or with `IsTimeout`.
- A `Read` at the end fails with `EOF` as every `io.Reader` does; a connection that was broken off with `Reset` (`ECONNRESET`, and `EPIPE` for a `Write`).

In `parse.vare` a file is read at once, and its lines are views; `nextField` has the work of `getFields` and `foreachField`.

**Names** (`lookup.vare`, `dnsclient.vare`, `dnsconfig.vare`, `hosts.vare`, `addrselect.vare`)

| Go | Here | Why |
|---|---|---|
| `LookupHost(host) ([]string, error)`, `LookupIP`, `LookupNetIP`, `LookupIPAddr`, `LookupCNAME`, `LookupTXT`, `LookupAddr` | the same with `a` | the list and its strings are one block |
| `LookupMX(name) ([]*MX, error)`, `LookupNS() []*NS`, `LookupSRV() (string, []*SRV, error)` | lists of values: `[]MX`, `[]NS`, `[]SRV` | one block again |
| the methods of `Resolver` with a first parameter `ctx` | without it | the token of `context.cancel` ends a lookup |
| records with invalid names are left out and an error says so beside the rest | they are left out; `InvalidNames` when none is left | a function gives a result or an error |
| `Resolver.Dial func(ctx, network, address string) (Conn, error)` | `func(network, address string) Conn cant` | |

- **Only the files and the DNS are asked**, in this order: `/etc/hosts`, then the servers of `/etc/resolv.conf`. Go reads `/etc/nsswitch.conf` too, and may ask the C library.
- Android builds declare `//vare:link -lc` so the native backend loads the bionic implementation of `runtime.HostLookup` for the system resolver (step 36.6).
- **On Android the names of hosts are asked of the system** (step 35.3, `lookup_android.vare`), as Go does there (`conf.go`: "DNS requests don't work on Android"): there is no `/etc/resolv.conf`, and `getaddrinfo` of the C library asks the service of the system. That holds for the addresses of a host (`LookupHost`, `LookupIP`, `LookupNetIP`, `LookupIPAddr`, `Dial`) and for `LookupCNAME`; a host that the system does not know is `NoSuchHost`, and what else goes wrong `LookupFailed`, with the number of the error (`code`, or `errno`). The call cannot be broken off: a token of `context.cancel` that is cancelled meanwhile is seen when it returns. In Go a goroutine of its own waits for it, and stays until it is done. The other kinds of names (`LookupTXT`, `LookupMX`, `LookupSRV`, `LookupNS`, `LookupAddr`) ask servers, as in Go, and find none unless the `Resolver` has a `Dial`.
- **`/etc/hosts` and `/etc/resolv.conf` are read again by each lookup**, as the C library does with the first. Go keeps them for five seconds. So nothing is kept between two lookups, and a change counts at once. On macOS, ordinary host-address lookups fall through to `getaddrinfo` after consulting the hosts file. An explicit DNS transport or cancellation token keeps the lookup on the cancellable DNS path.
- **The two questions of a lookup, for IPv4 and for IPv6, go out one after the other**, as Go does with the option `single-request`; otherwise Go asks them at once on two goroutines. A lookup for one version asks one question.
- Two threads that look the same name up both ask. Go merges them.
- The answers are sorted as RFC 6724 says, so that the address that a `Dial` tries first is one that this machine has a way to. As in Go, `LookupHost` does not sort what the file of hosts has: it gives the addresses in the order of the file and as `netip` writes them.
- The length of an address is Go's: 4 bytes for one of an A record, 16 for every other, one of the file of hosts and one that was given as text included. So `LookupNetIP` gives `::ffff:127.0.0.1` for the latter, as Go does.
- `LookupPort` looks into the built-in table first and then into `/etc/services`. In Go the file comes first.
- A name that must not be asked for (`.onion`) is `NoSuchHost`. In Go it is an empty list without an error for an address.
- The ID of a query comes from the system (`getrandom`).

**On Windows** the sockets are those of `ws2_32.dll` (`std/runtime/net_libc_windows.vare`), which do not block; a thread that waits does so in `WSAPoll`, where Go has a completion port. `sys_windows.vare` has what the package has of its own there, after `dnsconfig_windows.go`, `hook_windows.go`, `sockopt_windows.go` and `sockoptip_windows.go`:

- Names are looked up by the client of this package (`dnsclient.vare`), whose servers are those of the adapters that are up (`GetAdaptersAddresses`, Go's `dnsReadConfig` for Windows); the files are `%SystemRoot%\System32\drivers\etc\hosts` and `services`. Go asks `GetAddrInfoW` and `DnsQuery` unless a program sets `PreferGo`. So a name that only Windows itself can find (by NetBIOS or LLMNR) is not found.
- A listener does not get `SO_REUSEADDR`, as in Go: on Windows another program could take its port.
- Of the sockets of Unix Windows has the streams (`unix`), from its release 1803 on; `unixgram` and `unixpacket` are `Failed`. `WriteMsgUnix` hands no descriptor over.
- A write of less than what a socket has room for never waits; a write of more is made in parts of 128 KB, each of which waits (Go gives the whole to the system).
- The error of a message that is longer than the buffer (`WSAEMSGSIZE`) is no error here: the rest is lost, as on Unix.

Under Wine 11.23 every test of the package runs but those that Windows itself does not have. `sys_windows_test.vare` has `TestLingerWindows` and `TestLongWriteWindows`, for the struct and the parts above.

## Left out

| What | Why |
|---|---|
| `Error`, `ErrClosed`, `ErrWriteToConnected`, `AddrError`, `OpError`, `ParseError`, `InvalidAddrError`, `UnknownNetworkError`, `DNSError`, `DNSConfigError` and their methods | they are tags, with what they hold as metadata |
| `Dialer.DualStack`, `Dialer.FallbackDelay`, `Dialer.Cancel`, `Dialer.ControlContext`, `Dialer.DialContext` | see "Connections" |
| `Dialer.DialTCP`, `Dialer.DialUDP`, `Dialer.DialIP`, `Dialer.DialUnix` | `Dial` with a `LocalAddr`, whose result is asserted to the type |
| `Dialer.MultipathTCP`, `Dialer.SetMultipathTCP`, `ListenConfig.MultipathTCP`, `ListenConfig.SetMultipathTCP`, `TCPConn.MultipathTCP` | Multipath TCP is an option of one kernel that few servers have; a `Control` cannot turn it on, the kind of socket is another |
| `TCPConn.SyscallConn`, `TCPListener.SyscallConn`, `UDPConn.SyscallConn`, `UnixConn.SyscallConn`, `UnixListener.SyscallConn` | `Control`; a listener has its `ListenConfig.Control` |
| `Resolver.PreferGo`, the environment `GODEBUG=netdns=` | there is one resolver |
| `IPConn`, `DialIP`, `ListenIP`, `IPConn.Read` and its other methods | packets of IP itself are for programs of the administrator, and the networks `ip4:icmp` with them |
| `Interface`, `Interfaces`, `InterfaceByIndex`, `InterfaceByName`, `InterfaceAddrs`, `Interface.Addrs`, `Interface.MulticastAddrs`, `Flags`, `Flags.String`, `FlagUp`, `FlagBroadcast`, `FlagLoopback`, `FlagPointToPoint`, `FlagMulticast`, `FlagRunning` | the list of the network interfaces is a protocol of its own (netlink) that no package of the library needs; the zone of an address asks for one name |
| `TCPConn.ReadFrom`, `TCPConn.WriteTo` | they are `splice` and `sendfile` of Linux, for `io.Copy` from a file or another socket; `io.Copy` works without them |
| `TCPListener.File`, `TCPConn.File`, `UDPConn.File`, `UnixConn.File`, `UnixListener.File`, `FileConn`, `FileListener`, `FilePacketConn` | a second descriptor of the same socket shares its mode (blocking or not) with the first, so one of the two would wait wrongly |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `AddrError{"missing port in address"}` and the other messages of `SplitHostPort` | `MissingPort`, `TooManyColons`, `MissingBracket` ("missing ']' in address"), `UnexpectedBracket` ("unexpected '[' in address", "unexpected ']' in address") | `addr` |
| `ParseError{"CIDR address"}` | `InvalidCIDR` of `ParseCIDR` | `text` |
| `ParseError{"IP address"}` | `InvalidIP` of `IP.UnmarshalText` | `text` |
| `AddrError{"invalid MAC address"}` | `InvalidMAC` of `ParseMAC` | `addr` |

| `OpError{Op: "dial", ...}` with the error number | `Timeout`, `Refused`, `Unreachable`, `AddrInUse`, `Permission`, `NotExist`, `Failed` of `openSocket`, for every function that dials or listens | `op`, `net`, `addr`, `call`, `errno`, `text` |
| `OpError{Op: "read", ...}` and `"write"`, `"accept"`, `"close"`, `"set"` | `Timeout`, `Closed`, `Reset`, `Failed` | `op`, `net`, `addr`, and `errno`, `text` for an error of the system; `written` of a `Write` |
| `UnknownNetworkError` | `UnknownNetwork` of `parseNetwork` and `LookupPort` | `net` |
| `errMissingAddress` | `MissingAddress` of `Dialer.Dial` and `DialTCP` | `op`, `net` |
| `errTimeout` for a lookup that `Dialer.Timeout` or `Dialer.Deadline` ends | `Timeout` of `Dialer.Dial` | `op`, `net`, `addr`, `call`, which is `lookup` |
| `AddrError{"mismatched local address type"}`, `errNoSuitableAddress` | `MismatchedLocalAddr`, `NoSuitableAddress` | `addr` |
| `ErrWriteToConnected`, `EAFNOSUPPORT` of `WriteTo` | `WriteToConnected`, `WrongAddress`, `MissingAddress` of `conn.WriteTo`, for every method that sends a packet | `op`, `net` |
| `io.ErrClosedPipe`, `os.ErrDeadlineExceeded` of a pipe | `Closed`, `Reset`, `Timeout` of `pipe.Read` and `pipe.Write` | `op`, `net`, `addr`, `written` |
| `AddrError{"non-IPv4 address"}` and the one for IPv6 | `WrongFamily` of `endpoint.sockaddr` | |
| `DNSError{"no such host"}` | `NoSuchHost` of `answer.check`, `Resolver.lookup` and `Resolver.lookupIPs`; `IsNotFound(err)` asks for it | `name`, `server` |
| on Android, what `getaddrinfo` says | `NoSuchHost` (`EAI_NONAME`, `EAI_NODATA`) and `LookupFailed` (anything else) of `systemSaid` | `name`; `code`, or `errno` for `EAI_SYSTEM` |
| `DNSError{"server misbehaving"}` with `IsTemporary` | `ServerFailure` of `answer.check` | `name`, `server` |
| `DNSError` with "server misbehaving", "lame referral", "invalid DNS response", "cannot unmarshal DNS message", "no answer from DNS server" | `BadAnswer` of `answer.check`; of `answer.read` for a record behind the first that is damaged, with `why` "cannot unmarshal DNS message" | `why`, `name`, `server`, `rcode` |
| `DNSError` around an error of the connection | that error itself: `IsTimeout`, `IsRefused` | those of the connection |
| `DNSError{"DNS response contained records which contain invalid names"}` | `InvalidNames` of `someLeft` | `name` |
| `DNSError{"unrecognized address"}` | `InvalidIP` of `Resolver.LookupAddr` | `name` |
| `DNSError{"unknown port"}`, `AddrError{"invalid port"}` | `UnknownPort`, `InvalidPort` of `LookupPort` | `service` |

## Memory

TCPConn.MoveSocket is the standard library bridge for io/async.Loop.Adopt. It transfers one idle descriptor without copying or closing it. Free the original TCPConn separately.

- A connection and a listener are one block of the allocator that their function was given. Reading and writing allocate nothing (`TestTCPReadWriteAllocs`, `TestUDPAllocs`, `TestUnixAllocs`).
- `IP.String(a)`, `IPMask.String(a)`, `IPNet.String(a)`, `HardwareAddr.String(a)` and `JoinHostPort(host, port, a)` allocate the string, which the caller frees with `strings.Free(s, a)`. `IP.MarshalText(a)` allocates the text, freed with `free(text, a)`.
- `SplitHostPort` does not allocate: its strings are parts of the argument.
- `LookupHost(host, a)`, `LookupTXT`, `LookupAddr`, `LookupMX`, `LookupNS`, `LookupSRV`, `LookupIP`, `LookupNetIP` and `Resolver.LookupIPAddr` allocate the list, one block of `a` with its strings, freed with `free(list, a)`. `LookupCNAME(host, a)` and the first result of `LookupSRV` are strings of their own.
- A lookup works in an arena and some blocks of `context.allocator`, and frees them before it returns.
- The method `Network` of each address (`IPAddr.Network`, `IPNet.Network`, `TCPAddr.Network`, `UDPAddr.Network`, `UnixAddr.Network`) does not allocate: it returns a constant or a part of the value. `IPAddr.String(a)`, `TCPAddr.String(a)`, `UDPAddr.String(a)` and `UnixAddr.String(a)` allocate.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for what the package did on the network (SPEC §17.5): a connection that was dialed, accepted, read, written or closed, a socket that listens, and a name that was looked up. A leaf grows behind the call that succeeded; a call that fails grows nothing, and so does a wait that a deadline or the token of `context.cancel` ends, which is a failure with its route. A value is an address as `String` writes it, the name of a network or of what was looked up, or a number; never what was sent.

The functions that only call others are steps in the routes of the leaves: `Dial`, `DialTimeout`, `Listen`, `ListenPacket`, the package's `Lookup...`, `ReadFromUDP` and the others. So `Dial` grows `Dial->Dialer.Dial.Dialed`, and a server grows `Listen->ListenConfig.Listen.Listening`. `DialTCP`, `DialUDP`, `DialUnix`, `ListenTCP`, `ListenUDP` and the like, `AcceptTCP` and `AcceptUnix` do not go through `Dialer.Dial`, `ListenConfig.Listen` or `Accept`, as Go's do not, and grow outcomes of their own with the same names.

**Close, not Free.** `Close` grows `Shut` (`Closed` is the tag of the error of a second `Close`, and a name stands after `cant` or after `grows`, SPEC §10.1). `Free` of a connection or a listener that was not closed closes it and grows nothing: a program that wants the end on the tree calls `Close`.

**A lookup inside a dial** has no `Resolved`: `Dial("tcp", "example.com:80")` grows the reads of `/etc/hosts` and of the configuration, the connections to the name server with their writes and reads, and `Dialed` with the address that was reached.

`Pipe` is memory of the program and grows nothing. Without a tree nothing is worked out for a leaf, and reading and writing allocate nothing; with one, the texts of the addresses are taken from `context.allocator` and given back at once.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Dialer.Dial`, `DialTCP`, `DialUDP`, `DialUnix` | `Dialed` | `network`: "tcp", "udp4", "unix"; `address`: the address that was reached |
| `ListenConfig.Listen`, `ListenConfig.ListenPacket`, `ListenTCP`, `ListenUDP`, `ListenMulticastUDP`, `ListenUnix`, `ListenUnixgram`, `DialUnix` | `Listening` | `network`; `address`: the address that the socket has, with the port that the system gave. `DialUnix` grows it for a socket of datagrams with a path and no other side |
| `TCPListener.Accept`, `TCPListener.AcceptTCP`, `UnixListener.Accept`, `UnixListener.AcceptUnix` | `Accepted` | `local`; `remote` ("" for a Unix socket without a path) |
| `TCPConn.Read`, `UDPConn.Read`, `UnixConn.Read`, `conn.ReadFrom` | `Read` | `remote`: the other side, for `ReadFrom` the sender of the packet; `bytes`. A read into an empty buffer has no leaf |
| `TCPConn.Write`, `UDPConn.Write`, `UnixConn.Write`, `conn.WriteTo`, `conn.writeBuffers` | `Written` | `remote`: the other side, for `WriteTo` the address that it was sent to; `bytes`. A write of nothing to a stream has no leaf; an empty packet has one |
| `TCPConn.Close`, `UDPConn.Close`, `UnixConn.Close` | `Shut` | `local`; `remote`, "" for a socket that is not connected |
| `TCPListener.Close`, `UnixListener.Close` | `Shut` | `address` |
| `UnixListener.unlink` | `Removed` | `name`: the name of the file of the socket as the program gave it. `UnixListener.Close` and `UnixListener.Free` call it, and the first of them that removes the file has the leaf; one that does not remove it (`SetUnlinkOnClose(false)`, a name that starts with `@`, a file that is gone) has none |
| `Resolver.LookupHost`, `Resolver.LookupIPAddr`, `Resolver.LookupIP`, `Resolver.LookupNetIP`, `Resolver.LookupCNAME`, `Resolver.LookupSRV`, `Resolver.LookupMX`, `Resolver.LookupNS`, `Resolver.LookupTXT`, `Resolver.LookupAddr` | `Resolved` | `name`: what was asked for (of `LookupSRV` the whole name, "_service._proto.name"); `answers`: how many, not which. A host that is an address already is not looked up and has no leaf |

`LookupPort` asks no name server: it reads the list of the package or a file of the system, which is on the tree as any file.

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `UnixConn.ReadUnixRights` | `runtime.DescriptorFlags` | Observes flags. ReadMsgUnix records the message. Rejected descriptors close through os.File.Close. |
| `TCPConn.SetLinger` | `runtime.Setsockopt` | an option of a socket is state of the program: nothing goes over the network |
| `TCPConn.SetNoDelay`, `TCPConn.SetKeepAlive`, `TCPConn.SetKeepAlivePeriod`, `TCPConn.SetKeepAliveConfig`, `TCPConn.SetReadBuffer`, `TCPConn.SetWriteBuffer`, `UDPConn.SetReadBuffer`, `UDPConn.SetWriteBuffer`, `UnixConn.SetReadBuffer`, `UnixConn.SetWriteBuffer` | none directly: `internal/netfd` | the same |
| `TCPConn.SetDeadline`, `TCPConn.SetReadDeadline`, `TCPConn.SetWriteDeadline`, `UDPConn.SetDeadline`, `UDPConn.SetReadDeadline`, `UDPConn.SetWriteDeadline`, `UnixConn.SetDeadline`, `UnixConn.SetReadDeadline`, `UnixConn.SetWriteDeadline`, `TCPListener.SetDeadline`, `UnixListener.SetDeadline` | none directly: `internal/netfd` | a deadline is state of the program |
| `TCPConn.CloseRead`, `TCPConn.CloseWrite`, `UnixConn.CloseRead`, `UnixConn.CloseWrite` | none directly: `internal/netfd` | it shuts one direction of a connection; `Close` grows `Shut` |
| `TCPConn.Control`, `UDPConn.Control`, `UnixConn.Control` | none directly: `internal/netfd` | the function of the program does what it does |

## SIMD

Nothing here is a loop over many bytes: an address has sixteen, and the bytes of a connection are moved by the system.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ip_test.go` | 16 | 15 | `TestLookupWithIP`, which needs a server of the internet. The cases with an address of a wrong length do not exist here |
| `mac_test.go`, `port_test.go` | 2 | 2 | |
| `parse_test.go` | 2 | 2 | `TestReadLine` writes its file |
| `tcpsock_test.go` | 10 | 5 | `TestIPv6LinkLocalUnicastTCP` needs an interface with such an address, and `TestTCPListenerName` a network outside the machine; `TestTCPStress` and `TestTCPBig` are `TestTCPBig` with 32 MiB; `TestCopyPipeIntoTCP` is for `ReadFrom`; `TestDialTCPDefaultKeepAlive` is `TestDefaultKeepAlive`; `TestTCPListenAfterClose` is a part of `TestClosed` |
| `dial_test.go` | 18 | 6 | what is about two dials at once, host names (20.7), or `context.Context` |
| `protoconn_test.go` | 6 | 1 | the methods of the other types are parts of the tests of the types; `IPConn` is left out |
| `net_test.go`, `timeout_test.go`, `listen_test.go`, `error_test.go` | | 9 | their cases for TCP, without those that repeat them for a number of processors; `TestDeadlines` and `TestAcceptTimeout` have the ones of `timeout_test.go` |
| `udpsock_test.go` | 14 | 12 | `TestIPv6LinkLocalUnicastUDP` needs an interface with such an address; `TestWriteToUDP` is two tests, `TestAllocs` is `TestUDPAllocs`, two tests of `WriteMsgUDPAddrPort` are one, and `TestUDPZeroByteBuffer` is a part of `TestUDPReadSizeError` |
| `unixsock_test.go`, `unixsock_linux_test.go` | 12 | 10 | the cases of `TestUnixUnlink` with `FileListener`; the tests of empty datagrams are parts of `TestReadUnixgramWithUnnamedSocket` |
| `pipe_test.go`, `writev_test.go` | 6 | 6 | `TestWritevError` is a part of `TestBuffersErrors` |
| `dnsconfig_unix_test.go`, `hosts_test.go`, `dnsname_test.go`, `dnsclient_test.go`, `addrselect_test.go` | 17 | 15 | `TestHostCacheModification`: there is no cache; `TestWeighting` is a part of `TestDNSSRVUniformity`; `TestRFC6724ClassifyScope`, `TestRFC6724CommonPrefixLength` and the tables of the policy are one test, `TestRFC6724PolicyTable` |
| `dnsclient_unix_test.go`, `lookup_test.go` | 77 | 17 | as fewer tests with the same cases: a server inside the test, as Go's. Left out: what asks servers of the internet, the caching of the file (`TestUpdateResolvConf`, `TestDNSConfigNoReload` and others), the merging of lookups, values of a context, and the order of the files and the DNS |
| `nettest/conntest.go` | 11 | 11 | as 8 tests, each for TCP, the two kinds of Unix sockets and the pipe |

Added by step 35.3, for Android: `TestSystemSaid`, `TestSystemIPs`. The thirteen tests that make a Unix socket with a name in the file system end at once there (`noUnixSockets`), as Go's do (`supportsUnixSocket`): the system refuses such a socket to a program of `adb shell`. Added by step 20.7: `TestLookupServiceFile`, `TestDialName`, `TestDefaultResolver`, `TestBadAnswers`, `TestLookupFromFile`. Added by step 20.6: `TestUDPErrors`, `TestUDPClosed`, `TestListenMulticastUDP`, `TestUnixRights`, `TestUnixErrors`, `TestUnixAllocs`, `TestResolveUnixAddr`, `TestBuffersErrors`. Added by step 20.5: `TestEcho`, `TestConnAddrs`, `TestReset`, `TestFailed`, `TestCancelWaiting`, `TestDialErrors`, `TestListenErrors`, `TestOpenErrors`, `TestPathTooLong`, `TestTCPAddrString`, `TestWildcardListener`. Added by step 20.4: `TestSlices`, `TestHostPortTags`, `TestNextField`, `TestText`. Added after the review of the milestone: `TestCancelBehindAnother`, `TestZeroValues`, `TestUDPCancelBehindAnother`, `TestUDPManyReaders`, `TestUDPReadNothing`, `TestUnixCancelBehindAnother`, `TestPipeSecondWrite`, `TestPipeFarDeadline`, `TestBuffersWriteToPartly`, `TestDialTimeoutLookup`, `TestZoneOfALiteral`, `TestStrictErrorsOfAClosedStream`, `TestLookupForms`, `TestDamagedRecords`. `netip_test.vare` holds `TestNetipParsesAsIP`, the comparison of Go's `FuzzParse` in `net/netip`. Added by step 26.4: the 9 tests of `varemara_outcomes_test.vare`, which record and ask the tree for every outcome by its route and its values, and one for what grows nothing (a call that fails, a wait that a deadline or a cancelling ends, an option).

### iOS

The Darwin files serve both Apple targets. They use the system resolver, as in Go's net/conf.go. Go skips external resolver configuration tests because iOS has no resolv.conf, and TestUDPZeroBytePayload because of Go issue 29225. The latter is in zero_test.vare on other targets. The simulator test runner supplies a temporary directory short enough for Darwin socket addresses.

## Loop admission

TCPListener.MoveListener, ReleaseListener and AcceptedSocket implement the
handoff to io/async.AdoptListener. The listener remains the caller's memory.
Close interrupts admission while the loop owns the descriptor. As with
TCPConn.MoveSocket, set deadlines through cancellation on the new owner.

TakeTCPStream wraps an idle connected descriptor returned by io/async
without resetting its socket options. Applications use Loop.TryDetach.

### Moving UDP sockets to a loop

UDPConn.MoveSocket hands an idle descriptor to io/async.Loop.AdoptUDP.
Address values belong to the old wrapper. Free that wrapper separately.
The moved socket keeps multicast memberships and buffer settings.

UnixConn.MoveSocket and TakeUnixSocket exchange an idle descriptor with
io/async. UnixListener.MoveListener, AcceptedSocket and ReleaseListener
preserve Close and SetUnlinkOnClose. On Unix, CloseUnixRights releases
descriptors in ancillary data the receiver does not keep.

Resolver.WithLookupFiles selects the host and resolver configuration files
on a copy. WithDNSDial selects the DNSStream transport used by io/async.
A custom Resolver.Dial still wins. The parser, search list, checks for
unrelated responses, truncation fallback and typed results are shared.

ListenConfig.Resolver optionally selects the TCP or UDP listener resolver.
DialDeadline, AttemptDeadline and Dialer.TCPCandidates expose the existing
time splitting, host and service lookup and local address policy to io/async.
PrepareTCP leaves the configured descriptor ready to connect. ConfigureTCP
applies connection options to the winner. The synchronous Dial order is
unchanged.
