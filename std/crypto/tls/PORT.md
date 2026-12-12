# `crypto/tls`, ported

Source: Go 1.27.3, `reference/go/src/crypto/tls` (`alert.go`, `cipher_suites.go`, `common.go`, `common_string.go`, `conn.go`, `defaults.go`, `handshake_messages.go`, `key_schedule.go`, `prf.go`, one function of `auth.go`, and the tests `conn_test.go`, `handshake_messages_test.go`, `key_schedule_test.go`, `prf_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. The two packages under it are `std/crypto/internal/tls12` and `std/crypto/internal/tls13`, each with its own PORT.md.

Ported from audited code; this port itself has not been audited.

**The package is not finished: a program cannot make a connection with it yet.** Step 22.1 brought what is below a handshake: the records with their encryption and the alerts, the messages of the handshake, the key schedule of TLS 1.3 and the pseudo-random function of TLS 1.2. `Conn` is here with all that it does after a handshake; `Client` and `Server`, which run one, come with the steps 22.2 to 22.5 (section "What the next steps add").

`go run ./cmd/portcheck crypto/tls` prints nothing for this package.

The scope is TLS 1.3 with its three cipher suites, and TLS 1.2 with ECDHE and AES-GCM or ChaCha20-Poly1305.

## Constant time

Nothing here branches on a secret or uses one as an index, with these exceptions, which are Go's:

- **AES.** The AES of the library reads tables at places that depend on the key (`std/crypto/aes/PORT.md`). So `hasAESGCMHardwareSupport` is false on every machine, and ChaCha20-Poly1305 stands before AES-GCM in every list of preference, as in Go on a machine without instructions for AES. When `crypto/aes` gets the instructions, that constant is where it is said.
- **The padding of a TLS 1.3 record** is counted from the end, after the record was authenticated. Its length shows in the time, as in Go.

A record that cannot be opened is `BadRecordMAC`, whatever is wrong with it: a changed bit, the wrong sequence number, or no room for the tag or the nonce. There is one `fail` statement for all of them, without metadata, and one alert. `TestChangedBit` changes every bit of a record for every suite and compares.

## Errors and their tags

**An alert is a tag with its name** (the plan, step 22.5).

- **An alert that this side sends** is a tag of the function that found the reason: it sends the alert and fails. Go has one error for all of them, `local error: tls: unexpected message`; here the message says what was wrong, and the route where. The steps for the handshake do the same: where Go writes `c.sendAlert(alertIllegalParameter)` and returns an error with a text, the function sends the alert and fails with its tag `IllegalParameter` and that text.
- **An alert that the other side sent** is a tag of `remoteAlert`, with the number under `alert`. No other error of the package has that key.

A program names both in a route, where a function need not be exported: `err.HasRoute(remoteAlert.HandshakeFailure)`. `testdata/run/22.1-names` has such a route.

| Go | Here | Metadata |
|---|---|---|
| `net.OpError{Op: "remote error", Err: alert}` | the 33 tags of `remoteAlert`, from `UnexpectedMessage` to `ECHRequired`, and `UnknownAlert` | `alert` |
| `net.OpError{Op: "local error", Err: alert}`, and the errors with a text after an alert | `ProtocolVersion`, `RecordOverflow`, `BadRecordMAC`, `UnexpectedMessage`, `DecodeError`, `InternalError` of `Conn.nextRecord`; `UnexpectedMessage` and `DecodeError` of `Conn.unmarshalHandshakeMessage`; `InternalError` of `Conn.readHandshake`, `Conn.handleKeyUpdate` and `Conn.writeRecordLocked`; `UnexpectedMessage` of `Conn.handlePostHandshakeMessage`, `Conn.handleRenegotiation` and `Conn.setReadTrafficSecret`; `NoRenegotiation` of `Conn.handleRenegotiation` | what was got and wanted: `got`, `want`, `length`, `limit`, `typ`, `level`, `message`; nothing for `BadRecordMAC` |
| the same error from a later `Write` | `AlertSent` of `Conn.Write` | `sent`: the name of the alert |
| `RecordHeaderError` | `ProtocolVersion` and `RecordOverflow`; `NotTLS` for a first record that does not look like TLS, the one case where Go's error has a `Conn`: nothing was sent, and `Conn.NetConn` gives the connection | `recordHeader`: the five bytes |
| `io.EOF` after a close_notify | `EOF` of `Conn.Read`, and `CloseNotify` of `Conn.nextRecord` in the middle of a handshake | |
| `io.EOF` without one, `io.ErrUnexpectedEOF` | the `EOF` of the connection below; `UnexpectedEOF` of `Conn.readFromUntil` | `got`, `want` |
| `net.ErrClosed` | `Closed` of `Conn.Write` and of `Conn.Close`, so that `net.IsClosed` knows it | `op`, `net` |
| `tls: protocol is shutdown` | `Shutdown` of `Conn.Write` | |
| `tls: CloseWrite called before handshake complete` | `EarlyCloseWrite` of `Conn.CloseWrite` | |
| `invalid value length: expected %d, got %d` | `InvalidLength` of `sizedBytes.Marshal` | `want`, `got` |
| the errors of `ExportKeyingMaterial` | `Unavailable`, `ReservedLabel`, `ContextTooLong` of `exporter.export` | `label`, `size` |
| `tls: unsupported key exchange` | `UnsupportedKeyExchange` of `keyExchangeForCurveID` | `curve` |
| `unsupported signature algorithm: %v` | `UnsupportedSignatureAlgorithm` of `typeAndHashFromSignatureScheme` | `scheme` |

Everything else comes from below, untouched: the errors of the `net.Conn`, of the `KeyLogWriter`, of `cryptobyte.Builder` and of `crypto/ecdh`.

**An error is the end.** As in Go, a connection whose `Read` has failed fails with the same error again, and so do a `Write` that has failed and a handshake. A `Read` whose deadline has passed is no end, and neither is one that the token of `context.cancel` stopped: what has come stays, and the next `Read` goes on there. Of the errors of `handlePostHandshakeMessage` Go keeps only some, though an alert has gone out for nearly all; here every one is kept.

## Changed

| Go | Here | Why |
|---|---|---|
| `func CipherSuites() []*CipherSuite` | `func CipherSuites() []CipherSuite` | a table of the package |
| `func CipherSuiteName(id uint16) string`, `func VersionName(version uint16) string`, `func (i CurveID) String() string`, `func (i SignatureScheme) String() string` | with `a mem.Allocator = context.allocator` | new memory |
| `func (cs *ConnectionState) ExportKeyingMaterial(label string, context []byte, length int) ([]byte, error)` | with `a`, and `cant` | new memory |
| `Conn` has no `Free` | `func (c *Conn) Free()` | it is a `net.Conn`, which has one |
| `c.Handshake()`, `c.HandshakeContext(ctx)` | `c.Handshake()` | the token of `context.cancel` stops it (P33). Go closes the connection then; here the handshake fails, and so does every later call |
| `c.Read` returns the last bytes with `io.EOF` when the close_notify has come | `c.Read` returns the bytes, and the next call fails with `EOF` | a function gives a result or an error |

- **Who owns what.** A `Conn` owns the connection below from the moment it is made. `Free` frees both. It sends nothing and does not wait: `Close` is what tells the other side. `Config` is a plain struct, and belongs to whoever filled it.
- **`ConnectionState.ekm` and the `ekm` of a `Conn` are an `exporter`**, a value with the secrets that it needs, where Go has a function value. A function that keeps variables would be one more block to free.
- **`readRecordOrCCS` is a loop over `nextRecord`**, where Go's function calls itself for a record that is dropped. It is the one place where the error of a read is kept.
- **A record is opened in place, in the dynamic array of the input** (`inputBuffer`, where Go has a `bytes.Buffer`): the AEAD appends to an array, so `decrypt` works with places in it. What is read ahead behind the record stays as it is.
- **The AEADs of a connection**, `prefixNonceAEAD` and `xorNonceAEAD`, are generic over the AEAD that they hold by value. Each is one block of the allocator of the connection, which the next change of keys frees.
- **The nonce of AES-GCM is not checked** for going up, as Go's `gcm.NewGCMForTLS12` and `gcm.NewGCMForTLS13` do for FIPS 140-3. The sequence number goes up by one with every record, and the program ends with Go's panic `TLS: sequence number wraparound` before it begins again. No test reaches that panic: it takes the package itself to set the number. It was looked at once by hand.
- **`supportedVersions`** are parts of one table, so `Config.supportedVersions` needs no memory. `curvePreferences`, `cipherSuites` and the lists of signature algorithms are new memory of a parameter.
- **The functions for TLS 1.2 have no parameter for the version**, and the messages no `hasSignatureAlgorithm`: there is one version that uses them. `finishedHash` has one hash and not four.
- **`ecdhKeyExchange` is used as it is**, without Go's interface `keyExchange`, whose other types are those with ML-KEM.

## The messages

A message is a struct, and its strings and slices of bytes are views of the bytes that came. They and its lists are memory of one arena, the one of the handshake. `Conn.Handshake` makes it, every function that reads or writes a message takes it as its last parameter, and it goes when the handshake is over. So a message has no function that frees it, and what the connection keeps of one is copied. A message that comes after the handshake has an arena of its own, until it has been handled.

Every message of Go's list is written and read with every field, except:

| Field or message | Here | Why |
|---|---|---|
| `clientHelloMsg.quicTransportParameters`, `encryptedExtensionsMsg.quicTransportParameters` | left out | QUIC is not in this port. The extension is an unknown one, which a peer skips |
| `encryptedClientHello` of both hellos, `encryptedExtensionsMsg.echRetryConfigs`, and the form of a ClientHello inside another one | left out | Encrypted Client Hello is not in this port, and the extension is an unknown one |
| `endOfEarlyDataMsg` | left out | only who has accepted early data may get it. It is an unknown message, with the alert that Go sends for it: unexpected_message |
| `certificateRequestMsg.hasSignatureAlgorithm`, `certificateVerifyMsg.hasSignatureAlgorithm` | always as if set | they are false for TLS 1.0 and 1.1 |
| `sessionTicket`, `ticketSupported`, `pskModes`, `pskIdentities`, `pskBinders`, `selectedIdentity`, `earlyData`, `newSessionTicketMsg`, `newSessionTicketMsgTLS13` | here | nothing in this port asks for a ticket, a pre-shared key or early data, but a peer may send them, and the handshake has to see that nobody asked: Go refuses a `selected_identity` without an offer, for one. A server may send tickets whenever it likes: they are read and dropped |
| `SessionState` | left out | it is the content of a ticket, and no message |

`clientHelloMsg.clone`, `marshalWithoutBinders` and `updateBinders` are for Encrypted Client Hello and for tickets, and are left out with them.

## What the next steps add

| What | Step |
|---|---|
| `Config.Certificates`, `Config.RootCAs`, `Config.ServerName`, `Config.NextProtos`, `Config.InsecureSkipVerify`, `Config.GetClientCertificate`, `Config.VerifyPeerCertificate`, `Config.VerifyConnection` | 22.2 |
| `Certificate.PrivateKey`, `Certificate.SupportedSignatureAlgorithms`, `Certificate.Leaf` | 22.2 |
| `ConnectionState.PeerCertificates`, `ConnectionState.VerifiedChains`, `ConnectionState.SignedCertificateTimestamps`, `ConnectionState.OCSPResponse`, `ConnectionState.LocalCertificate`; `Conn.VerifyHostname`, `Conn.OCSPResponse` | 22.2 |
| `CertificateRequestInfo`, `CertificateRequestInfo.SupportsCertificate`, `CertificateVerificationError`; the rest of `auth.go` | 22.2 |
| `Config.ClientAuth` with `ClientAuthType`, `ClientAuthType.String`, `NoClientCert`, `RequestClientCert`, `RequireAnyClientCert`, `VerifyClientCertIfGiven`, `RequireAndVerifyClientCert`; `Config.ClientCAs`, `Config.GetCertificate`, `Config.GetConfigForClient`; `ClientHelloInfo`, `ClientHelloInfo.SupportsCertificate` | 22.3 |
| the key agreement of a `cipherSuite` | 22.4 |
| `Client`, `Server`, `Dial`, `DialWithDialer`, `Dialer`, `Dialer.Dial`, `Listen`, `NewListener`, `LoadX509KeyPair`, `X509KeyPair` | 22.2, 22.3 and 22.5 |

The handshake of step 22.2 is a function `func(c *Conn, a mem.Allocator) cant` that `newConn` is given. It sets `c.vers`, `c.haveVers` and the `version` of `c.in` and `c.out`, keeps what `ConnectionState` shows in memory of `c.alloc`, and sets `c.isHandshakeComplete` at the end. `testHandshake` in `conn_test.vare` is the smallest one.

## Left out

| What | Why |
|---|---|
| TLS 1.0 and 1.1 and SSL 3.0 | the plan. Their constants are here to name what a peer asks for |
| `TLS_RSA_WITH_RC4_128_SHA`, `TLS_ECDHE_ECDSA_WITH_RC4_128_SHA`, `TLS_ECDHE_RSA_WITH_RC4_128_SHA` | RC4 is broken |
| `TLS_RSA_WITH_3DES_EDE_CBC_SHA`, `TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA` | 3DES has blocks of 64 bits |
| `TLS_RSA_WITH_AES_128_CBC_SHA`, `TLS_RSA_WITH_AES_256_CBC_SHA`, `TLS_RSA_WITH_AES_128_CBC_SHA256`, `TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA`, `TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA`, `TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256`, `TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA`, `TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA`, `TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256` | no suite with CBC: their padding is a source of oracles |
| `TLS_RSA_WITH_AES_128_GCM_SHA256`, `TLS_RSA_WITH_AES_256_GCM_SHA384` | no key exchange with RSA: it has no forward secrecy |
| `InsecureCipherSuites` | there is none |
| `X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024`, `MLKEM1024` | no post-quantum key exchange in this port |
| `MLDSA44`, `MLDSA65`, `MLDSA87` | ML-DSA is not in the library |
| session tickets and resumption: `ClientSessionCache`, `NewLRUClientSessionCache`, `ClientSessionState`, `ClientSessionState.ResumptionState`, `NewResumptionState`, `SessionState`, `SessionState.Bytes`, `ParseSessionState`, `Config.SetSessionTicketKeys`, `Config.EncryptTicket`, `Config.DecryptTicket`, `Config.SessionTicketsDisabled`, `Config.SessionTicketKey`, `Config.ClientSessionCache`, `Config.UnwrapSession`, `Config.WrapSession`, `ConnectionState.DidResume` | the plan: no tickets in this port |
| early data (0-RTT) | the plan. Go has it for QUIC only |
| QUIC: `QUICConn`, `QUICConn.Close`, `QUICConn.ConnectionState`, `QUICConn.HandleData`, `QUICConn.NextEvent`, `QUICConn.SendSessionTicket`, `QUICConn.SetTransportParameters`, `QUICConn.Start`, `QUICConn.StoreSession`, `QUICClient`, `QUICServer`, `QUICConfig`, `QUICEncryptionLevel`, `QUICEncryptionLevel.String`, `QUICEncryptionLevelInitial`, `QUICEncryptionLevelEarly`, `QUICEncryptionLevelHandshake`, `QUICEncryptionLevelApplication`, `QUICEvent`, `QUICEventKind`, `QUICNoEvent`, `QUICSetReadSecret`, `QUICSetWriteSecret`, `QUICWriteData`, `QUICTransportParameters`, `QUICTransportParametersRequired`, `QUICRejectedEarlyData`, `QUICHandshakeDone`, `QUICResumeSession`, `QUICStoreSession`, `QUICErrorEvent`, `QUICSessionTicketOptions` | the plan: no hooks for QUIC in this port |
| `AlertError`, `AlertError.Error` | it is how an alert gets to QUIC; here an alert is a tag |
| Encrypted Client Hello: `EncryptedClientHelloKey`, `ECHRejectionError`, `ECHRejectionError.Error`, the fields of `Config` with `EncryptedClientHello` in their names, `ConnectionState.ECHAccepted` | it needs HPKE, which is not in the library, and the plan does not have it |
| renegotiation: `RenegotiationSupport`, `RenegotiateNever`, `RenegotiateOnceAsClient`, `RenegotiateFreelyAsClient`, `Config.Renegotiation` | Go's default is never, which is what this port does: the alert no_renegotiation, and the end. A server that asks for a second handshake on a connection is rare, and TLS 1.3 has none |
| `Conn.HandshakeContext`, `Dialer.DialContext`, `ClientHelloInfo.Context`, `CertificateRequestInfo.Context` | P33: the token travels in the context |
| `RecordHeaderError`, `RecordHeaderError.Error`, `CertificateVerificationError.Error`, `CertificateVerificationError.Unwrap` | errors are tags |
| `Config.Clone` | a copy of the struct is one |
| `Config.NameToCertificate`, `Config.BuildNameToCertificate`, `Config.PreferServerCipherSuites`, `ConnectionState.NegotiatedProtocolIsMutual` | deprecated in Go |
| the mode of FIPS 140-3, boring, and the settings of `GODEBUG` (`tlsmlkem`, `tlssha1`, `tlsunsafeekm` and others) | as in the rest of `crypto` |

## Memory

- **A connection** is one block of the allocator it is made with, and has two buffers that grow to the size of the largest record that came and went: at most 18949 and 16645 bytes. Go has the second one in a pool for all connections. `Conn.Read` and `Conn.Write` do not allocate once the buffers are there (`TestNoMemoryPerRecord`). A change of keys is one new block and one that is freed. `Conn.Free` gives all of it back.
- The allocator of a connection is used by the threads that read and that write, so it is one that is safe for several threads.
- What is kept for long has room in the struct itself: the traffic secrets, the Finished messages of tls-unique, and the secrets of the exporter.
- `CipherSuites` does not allocate: it returns a table of the package.
- `CipherSuiteName(id, a)`, `VersionName(version, a)`, `CurveID.String(a)` and `SignatureScheme.String(a)` allocate the name, which the caller frees with `strings.Free(s, a)`.
- `ConnectionState.ExportKeyingMaterial(label, ctx, length, a)` allocates the material, which the caller frees with `free(b, a)`. A `ConnectionState` is a value, whose strings and slices are views that are good until `Conn.Free`.

Free zeroes nothing, here as in Go. The arena of a handshake has secrets in it when it goes, and so has the block of a connection.

## SIMD

Nothing of its own. The work of a record is in `crypto/aes` with GCM, ChaCha20 and Poly1305, and the one of a handshake in SHA-2 and the curves. The scan for the padding in `halfConn.decrypt` is a loop over bytes, which ends at the first one that is not zero: one step for a record without padding, which is nearly every record.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `handshake_messages_test.go` | 6 | 5 | `TestECHRemoveOuterPSK` (Encrypted Client Hello); the case `SessionState` of the others |
| `key_schedule_test.go` | 2 | 2 | |
| `prf_test.go` | 2 | 1 | `TestSplitPreMasterSecret` (TLS 1.0). The vectors of `TestKeysFromPreMasterSecret` are those of TLS 1.0 with RC4: here are ones for TLS 1.2, made with Go's functions |
| `conn_test.go` | 11 | 5 | `TestRoundUp`, `TestRemovePadding`, `TestDynamicRecordSizingWithStreamCipher`, `TestDynamicRecordSizingWithCBC` (CBC and RC4); `TestCertificateSelection`, `TestBrokenCertificateSkipped` (they need `crypto/x509`, step 22.3) |

The other test files of Go are about handshakes.

- The tests of `conn_test.go` run with `testHandshake`, which gives both sides the same keys without a message: there is no handshake yet.
- Go compares messages with `reflect.DeepEqual`; here they are compared as `fmt` prints them, with all fields. Go starts `TestMarshalUnmarshal` with the time; here it starts with a constant, so that every run is the same.

31 tests are of this port, in `varemara_test.vare`: 44 in all. Among them, for each of the nine suites: both directions of a connection over `net.Pipe` at once (`TestRecordsOverPipe`); records in pieces (`TestFragments`); every bit of a record changed (`TestChangedBit`); records that are repeated, missing and out of order (`TestSequence`); sequence numbers over the places where a byte is full (`TestSequenceRunsOn`); and the records that Go makes of the same keys (`TestRecordVectors`, for six of the nine: the others differ in their number only). `TestRFC8448Messages` reads the ClientHello and the ServerHello of RFC 8448, Section 3, and derives the keys of the server from them.

`testdata/run/22.1-names` uses the exported names from a program.

Beyond the tests, the messages were compared once with Go's package over 71199 inputs, natively and under the sanitizers: messages of all fourteen kinds, as they are, with up to eleven changes each, cut short, and with extensions that repeat. Both packages accept the same 38192 of them, and write each of those again with the same bytes.
