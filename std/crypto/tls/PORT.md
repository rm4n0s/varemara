# `crypto/tls`, ported

Source: Go 1.27.3, `reference/go/src/crypto/tls` (`alert.go`, `auth.go`, `cipher_suites.go`, `common.go`, `common_string.go`, `conn.go`, `defaults.go`, `handshake_client.go`, `handshake_client_tls13.go`, `handshake_messages.go`, `handshake_server.go`, `handshake_server_tls13.go`, `key_agreement.go`, `key_schedule.go`, `prf.go`, `tls.go`; the tests `auth_test.go`, `certificates_test.go`, `conn_test.go`, `handshake_client_test.go`, `handshake_messages_test.go`, `handshake_server_test.go`, `handshake_test.go`, `key_schedule_test.go`, `prf_test.go`, `tls_test.go`; and the recordings `testdata/Client-TLSv1[23]-*` and `testdata/Server-TLSv1[23]-*`), BSD 3-Clause, see `third_party/go/LICENSE`. The two packages under it are `std/crypto/internal/tls12` and `std/crypto/internal/tls13`, each with its own PORT.md.

Ported from audited code; this port itself has not been audited.

Step 22.1 brought what is below a handshake: the records with their encryption and the alerts, the messages of the handshake, the key schedule of TLS 1.3 and the pseudo-random function of TLS 1.2. Steps 22.2 and 22.3 brought the client and the server of TLS 1.3, step 22.4 those of TLS 1.2, and step 22.5 the API of `tls.go`: `Dial`, `Listen` and the key pairs.

`go run ./cmd/portcheck crypto/tls` prints nothing for this package.

The scope is TLS 1.3 with its three cipher suites, and TLS 1.2 with ECDHE and AES-GCM or ChaCha20-Poly1305.

## Constant time

Nothing here branches on a secret or uses one as an index, with these exceptions, which are Go's. This comes from reading the code: no tool has checked it.

- **AES.** On a processor without instructions for AES the AES of the library reads tables at places that depend on the key (`std/crypto/aes/PORT.md`). There `hasAESGCMHardwareSupport` is false, and ChaCha20-Poly1305 stands before AES-GCM in every list of preference; on a processor with AES and the multiplication without carries it is true, and AES-GCM stands first, as in Go (step 25.9).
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
| the same, from the handshake of a client | `UnexpectedMessage` and `IllegalParameter` of `Conn.clientHandshake`; `ProtocolVersion` of `Conn.pickTLSVersion`; `DecodeError` and `BadCertificate` of `Conn.parsePeerCertificates`; `UnsupportedCertificate` of `Conn.verifyServerCertificate`; `InternalError` of `clientHandshakeStateTLS13.handshake`; the tags with the names of their alerts of `checkServerHelloOrHRR`, `processHelloRetryRequest`, `processServerHello`, `establishHandshakeKeys`, `readServerParameters`, `readServerCertificate` and `readServerFinished` of `clientHandshakeStateTLS13` | `got`, `want`, `version`, `group`, `suite`, `scheme`, `reason` (the text of the error from below) |
| the same, from the handshake of a server | `UnexpectedMessage` and `ProtocolVersion` of `Conn.readClientHello`; `CertificateRequired` and `UnsupportedCertificate` of `Conn.processCertsFromClient`; `IllegalParameter`, `HandshakeFailure`, `UnsupportedExtension` and `NoApplicationProtocol` of `serverHandshakeStateTLS13.processClientHello`; `MissingExtension` of `pickCertificate`, `UnexpectedMessage` and `IllegalParameter` of `doHelloRetryRequest`, `UnexpectedMessage`, `IllegalParameter` and `DecryptError` of `readClientCertificate`, `UnexpectedMessage` and `DecryptError` of `readClientFinished`, all of `serverHandshakeStateTLS13` | `got`, `want`, `version`, `methods`, `offered`, `shares`, `group`, `length`, `scheme`, `reason` |
| the same, from a client of TLS 1.2 | `IllegalParameter` of `clientHandshakeState.handshake`, `processServerHello` and `readSessionTicket`; `HandshakeFailure` of `pickCipherSuite`, `processServerHello` and `readFinished`; `UnsupportedExtension` of `processServerHello`; `UnexpectedMessage` of `doFullHandshake` and `readFinished`; `InternalError` of `doFullHandshake` | `got`, `want`, `suite`, `method`, `reason` |
| `tls: server offered only incompatible point formats`, which Go sends no alert for | `IncompatiblePointFormats` of `clientHandshakeState.processServerHello` | `formats` |
| the same error, from a server of TLS 1.2 | `IllegalParameter`, `HandshakeFailure`, `NoApplicationProtocol` and `InternalError` of `serverHandshakeState.processClientHello`; `HandshakeFailure` and `InappropriateFallback` of `pickCipherSuite`; `UnexpectedMessage`, `IllegalParameter` and `DecryptError` of `doFullHandshake`; `UnexpectedMessage` and `HandshakeFailure` of `readFinished` | `got`, `want`, `offered`, `version`, `scheme`, `reason` |
| `errServerKeyExchange`, `errClientKeyExchange` and the errors with a text of the key agreement | `HandshakeFailure` of `ecdheKeyAgreement.generateServerKeyExchange`; `IllegalParameter` of `processClientKeyExchange` and `processServerKeyExchange`; `InternalError` of `generateClientKeyExchange`. The handshake sends the alert of the tag and passes the error on | `offered`, `length`, `curve`, `curveType`, `scheme`, `reason` |
| `tls: client offered only incompatible point formats` | `IncompatiblePointFormats` of `supportsECDHE` | `formats` |
| `tls: neither Certificates, GetCertificate, nor GetConfigForClient set in Config` | `NoCertificates` of `Listen` | |
| the errors with a text of `X509KeyPair` | `NoPEMData`, `KeyAsCertificate`, `NoCertificateBlock`, `CertificateAsKey`, `NoKeyBlock`, `KeyTypeMismatch`, `KeyMismatch`, `UnknownPublicKeyAlgorithm` of `X509KeyPair` | `input`, `skipped`, `want` |
| `tls: found unknown private key type in PKCS#8 wrapping` | `UnknownKeyType` of `parsePrivateKey` | |
| `tls: failed to parse private key` | the error of `x509.ParsePKCS8PrivateKey`, when none of the three parsers reads the key | |
| the timeout of a `Dialer` of `net` in `DialWithDialer` | `DeadlineExceeded` of `cancel.Check`, which `net.IsTimeout` knows | |
| the errors of `getCertificate` and of a certificate without a leaf | `NoCertificates` of `Config.getCertificate`, `NoCertificate` of `Certificate.leaf` | |
| the errors of `ClientHelloInfo.SupportsCertificate` | `NoMutualVersion`, `NoECDHE`, `UnsupportedCurve`, `UnsupportedCertificate` and `NoCipherSuite` of `ClientHelloInfo.SupportsCertificate`, and those of `selectSignatureScheme` and of `x509` | `offered`, `reason`, `curve` |
| the errors of `makeClientHello` | `NoServerName`, `InvalidNextProtos`, `NoSupportedVersions`, `NoSupportedCurves` of `Conn.makeClientHello` | `length`, `min`, `max` |
| `CertificateVerificationError`, and the errors of the callbacks of a `Config` | the errors of `x509.Certificate.Verify` and of the callbacks, as they are: the route has `Conn.verifyServerCertificate` in a client, and `Conn.processCertsFromClient`, `Conn.readClientHello`, `Config.getCertificate` or `readClientCertificate` in a server | |
| the errors of `verifyHandshakeSignature` | `HashUnavailable`, `WrongKeyType`, `Verification`, `UnknownSignatureType`, and those of `crypto/rsa` | `hash`, `want`, `sigType` |
| the errors of `selectSignatureScheme` and `unsupportedCertificateError` | `UnsupportedCertificate`, `MissingSignatureAlgorithms`, `NoSignatureAlgorithm` of `selectSignatureScheme` | `reason`, `offered` |
| `tls: chain is not signed by an acceptable CA` | `UnacceptableCA` of `CertificateRequestInfo.SupportsCertificate` | `chain` |
| the errors of `VerifyHostname` | `NotClient`, `NoHandshake`, `NotVerified` of `Conn.VerifyHostname`, and those of `x509.Certificate.VerifyHostname` | |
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

Everything else comes from below, untouched: the errors of the `net.Conn`, of the `KeyLogWriter`, of `cryptobyte.Builder`, of `crypto/ecdh`, of `crypto/x509` and of a key that signs.

**An error is the end.** As in Go, a connection whose `Read` has failed fails with the same error again, and so do a `Write` that has failed and a handshake. A `Read` whose deadline has passed is no end, and neither is one that the token of `context.cancel` stopped: what has come stays, and the next `Read` goes on there. Of the errors of `handlePostHandshakeMessage` Go keeps only some, though an alert has gone out for nearly all; here every one is kept.

## Changed

| Go | Here | Why |
|---|---|---|
| `func CipherSuites() []*CipherSuite` | `func CipherSuites() []CipherSuite` | a table of the package |
| `func CipherSuiteName(id uint16) string`, `func VersionName(version uint16) string`, `func (i CurveID) String() string`, `func (i SignatureScheme) String() string` | with `a mem.Allocator = context.allocator` | new memory |
| `func (cs *ConnectionState) ExportKeyingMaterial(label string, context []byte, length int) ([]byte, error)` | with `a`, and `cant` | new memory |
| `Conn` has no `Free` | `func (c *Conn) Free()` | it is a `net.Conn`, which has one |
| | `func (c *Conn) Buffered() int` | not in Go, where the `Transport` of `net/http` reads each connection all the time. It says how many bytes `c` has read ahead, so that the `Transport` here does not use again a connection on which something waits |
| `c.Handshake()`, `c.HandshakeContext(ctx)` | `c.Handshake()` | the token of `context.cancel` stops it (P33). Go closes the connection then; here the handshake fails, and so does every later call |
| `c.Read` returns the last bytes with `io.EOF` when the close_notify has come | `c.Read` returns the bytes, and the next call fails with `EOF` | a function gives a result or an error |
| `Client`, `Server`, `Dial`, `DialWithDialer`, `Dialer.Dial`, `Listen`, `NewListener`, `LoadX509KeyPair`, `X509KeyPair` | with `a mem.Allocator = context.allocator` | new memory |
| `(*listener).Accept()` | `Accept(a)`, as of every `net.Listener`, and `Free`, which also frees the listener below | `NewListener` owns the listener that it is given |
| `DialWithDialer` gives the handshake a `context.Context` with the timeout and the deadline of the dialer | a token in `context.cancel` | P33. `Dialer.Dial` is `DialContext`, too: the token of the caller stops it |
| `Certificate` has no `Free` | `func (c *Certificate) Free()` | what `X509KeyPair` makes is one arena, which goes with it |
| `X509KeyPair` sets `Leaf` unless `GODEBUG=x509keypairleaf=0` | it always sets it | no settings of `GODEBUG` |

- **Who owns what.** A `Conn` owns the connection below from the moment it is made. `Free` frees both. It sends nothing and does not wait: `Close` is what tells the other side. `Config` is a plain struct, and belongs to whoever filled it.
- **`ConnectionState.ekm` and the `ekm` of a `Conn` are an `exporter`**, a value with the secrets that it needs, where Go has a function value. A function that keeps variables would be one more block to free.
- **`readRecordOrCCS` is a loop over `nextRecord`**, where Go's function calls itself for a record that is dropped. It is the one place where the error of a read is kept.
- **A record is opened in place, in the dynamic array of the input** (`inputBuffer`, where Go has a `bytes.Buffer`): the AEAD appends to an array, so `decrypt` works with places in it. What is read ahead behind the record stays as it is.
- **The AEADs of a connection**, `prefixNonceAEAD` and `xorNonceAEAD`, are generic over the AEAD that they hold by value. Each is one block of the allocator of the connection, which the next change of keys frees.
- **`Certificate.PrivateKey` is a pointer to a key** that is a `crypto.Signer`, as the keys of `x509.ParsePKCS8PrivateKey` are. An Ed25519 public key is `*ed25519.PublicKey`, where Go has a slice.
- **`getClientCertificate` takes a nil from `GetClientCertificate` as no certificate.** Go's code takes a nil for a mistake and panics.
- **A check that cannot be reached is not there:** Go looks after `supportedSignatureAlgorithms` once more whether the scheme of a CertificateVerify is of PKCS #1 v1.5 or SHA-1.
- **What a peer sends and nobody asked for, of QUIC and of Encrypted Client Hello, is skipped** where Go sends an alert: these extensions are unknown here.
- **There is no cache of parsed certificates** (`cache.go`): each connection parses the chain of its peer.
- **A server sends no session ticket and announces none.** In TLS 1.3 it writes nothing behind the Finished of the client: Go works out what that Finished has to hold in `sendSessionTickets`, here `serverHandshakeStateTLS13.expectClientFinished` does. In TLS 1.2 `serverHandshakeState.sendSessionTicket` writes a NewSessionTicket when the ServerHello has announced one, which only a test can bring about, with `testingOnlyMessage`: it is what writes the bytes of a recording where Go's server gave a ticket.
- **A client asks for no ticket in TLS 1.2,** so `clientHandshakeState.readSessionTicket` reads none: it refuses a ServerHello that announces one, as Go does when it has not asked.
- **The check of `TLS_FALLBACK_SCSV` is not in the handshake of TLS 1.3:** a server that has chosen TLS 1.3 has chosen its newest version, so Go's check never fails there.
- **A server writes the downgrade canary of TLS 1.2 only:** it speaks nothing older. Go's variable `testingOnlyForceDowngradeCanary` is not there; a test writes the canary with `testingOnlyMessage`.
- **`ClientHelloInfo.SupportsCertificate` does not fall back to a key exchange with RSA,** which this package has not, and `serverHandshakeState.cipherSuiteOk` asks for ECDHE with every suite. A key that only decrypts is not looked at.
- **The key agreement of TLS 1.3 is in `key_schedule.go`;** `key_agreement.go` has that of TLS 1.2. `ecdheKeyAgreement` is used as it is, without Go's interface `keyAgreement`, whose other type is the key exchange with RSA. Its methods take no version, and `processClientKeyExchange` no `Config` and no certificate.
- **`certificateRequestInfoFromMsg` has no case for a request without signature schemes,** which is one of TLS 1.0 or 1.1.
- **`testingOnlyMessage` of a `Conn`** is given every message of the handshake before it is written. The tests use it to send what this package does not offer; a program cannot reach it. Go has variables whose names start with `testingOnly` for the same end.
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
| `CertificateVerificationError` | errors are tags: the error of `Verify` comes as it is, with its route. The certificates that were not verified are not in it |
| `Config.Clone` | a copy of the struct is one |
| `Config.NameToCertificate`, `Config.BuildNameToCertificate`, `Config.PreferServerCipherSuites`, `ConnectionState.NegotiatedProtocolIsMutual` | deprecated in Go |
| the mode of FIPS 140-3, boring, and the settings of `GODEBUG` (`tlsmlkem`, `tlssha1`, `tlsunsafeekm` and others) | as in the rest of `crypto` |

## Memory

- **A connection** is one block of the allocator it is made with, and has two buffers that grow to the size of the largest record that came and went: at most 18949 and 16645 bytes. Go has the second one in a pool for all connections. `Conn.Read` and `Conn.Write` do not allocate once the buffers are there (`TestNoMemoryPerRecord`). A change of keys is one new block and one that is freed. `Conn.Free` gives all of it back.
- The allocator of a connection is used by the threads that read and that write, so it is one that is safe for several threads.
- What is kept for long has room in the struct itself: the traffic secrets, the Finished messages of tls-unique, and the secrets of the exporter.
- **What a connection keeps of its handshake** is in one arena of the connection, over its allocator: the certificates of the peer, the verified chains, the staple and the timestamps, and the chain of its own that it sent. `ConnectionState` gives views of it, which are good until `Conn.Free`. The messages, the hello and the transcript are memory of the arena of the handshake.
- **A `Config` owns nothing.** Its certificates, keys, pools and lists are the caller's, and are there for as long as a connection uses the `Config`. A `ConnectionState` that a callback is given, and a `CertificateRequestInfo`, are good while the callback runs.
- **What a server gives its callbacks** is good while the callback runs: the `ClientHelloInfo`, with what it points to, is memory of the handshake. What `GetConfigForClient` and `GetCertificate` return stays the caller's, for as long as the connection uses it. `SupportsCertificate` frees what it parses before it returns.
- **A `Certificate` of `X509KeyPair` or `LoadX509KeyPair`** has an arena of its own, over the allocator it was made with: the chain, the leaf and the key. `Certificate.Free` gives it back, when no `Config` and no connection uses the certificate any more; a copy of the struct has the same memory. `X509KeyPair` keeps nothing of its inputs.
- **A connection of `Dial`** without a `ServerName` in the `Config` owns a copy of the struct, with the name of the host; `Conn.Free` gives it back. What the copy points to is still the caller's.
- **A listener** is one block. It owns the listener below it, not the `Config`. A connection that it accepts is made with the allocator given to `Accept`.
- `Conn.OCSPResponse` does not allocate: it returns a view of what the connection keeps.
- `CipherSuites` does not allocate: it returns a table of the package.
- `CipherSuiteName(id, a)`, `VersionName(version, a)`, `CurveID.String(a)` and `SignatureScheme.String(a)` allocate the name, which the caller frees with `strings.Free(s, a)`.
- `ConnectionState.ExportKeyingMaterial(label, ctx, length, a)` allocates the material, which the caller frees with `free(b, a)`. A `ConnectionState` is a value, whose strings and slices are views that are good until `Conn.Free`.

Free zeroes nothing, here as in Go. The arena of a handshake has secrets in it when it goes, and so has the block of a connection.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for the two things that this package ends: a handshake and a connection (SPEC §17.5). `Done` grows in `Conn.Handshake`, behind the handshake that succeeded, once for a connection, on the client as on the server, whoever asked for it: `Handshake`, the first `Read` or `Write`, `Dial` or `DialWithDialer`. So the leaf of a `Dial` has the route `Dial->DialWithDialer->dial->Conn.Handshake.Done`, and the one of a server that only reads `Conn.Read->Conn.Handshake.Done`. A handshake that fails grows nothing, and so does every later call of it. The chain that was checked is the `Verified` of `x509`, below `Conn.verifyServerCertificate` in a client and `Conn.processCertsFromClient` in a server.

No value is content: the version, the name of the suite, the name that the client asked for, which travels in the clear, and whether a session was resumed. Never a key, a secret, a ticket, a certificate or a random number of the handshake; `internal/e2e` reads the recording of a handshake for them.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Conn.Handshake` | `Done` | `version`: "1.3" or "1.2"; `suite`: the name of the cipher suite, as `CipherSuiteName` writes it; `server`: the name that the client asked for, "" when it asked for none, as for an address; `resumed`: false, since no session is resumed here |
| `Conn.Close` | `Shut` | none: the connection below grows its own `Shut` with the addresses, below `Conn.Close`. Not `Closed`, which is the tag of the error of a second `Close`, and a name stands after `cant` or after `grows` (SPEC §10.1). A `Close` that fails, also one whose close_notify could not be sent, has no leaf, and `Free` has none |

### Grows nothing

`Read` and `Write` of a connection of TLS reach the network through the `net.Conn` below, which grows what went over the wire, with the bytes of it, records included.

| Function | Calls | Why |
|---|---|---|
| `Conn.Read` | the `Read` of the connection below | another function grows for it: that `Read`, `TCPConn.Read.Read` for a connection of TCP |
| `Conn.Write` | the `Write` of the connection below | another function grows for it: that `Write`, `TCPConn.Write.Written` for a connection of TCP |

## SIMD

Nothing of its own. The work of a record is in `crypto/aes` with GCM, ChaCha20 and Poly1305, and the one of a handshake in SHA-2 and the curves. The scan for the padding in `halfConn.decrypt` is a loop over bytes, which ends at the first one that is not zero: one step for a record without padding, which is nearly every record. The loops of a handshake, as the one of `illegalClientHelloChange`, go over the lists of a ClientHello, which are short.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `handshake_messages_test.go` | 6 | 5 | `TestECHRemoveOuterPSK` (Encrypted Client Hello); the case `SessionState` of the others |
| `key_schedule_test.go` | 2 | 2 | |
| `prf_test.go` | 2 | 1 | `TestSplitPreMasterSecret` (TLS 1.0). The vectors of `TestKeysFromPreMasterSecret` are those of TLS 1.0 with RC4: here are ones for TLS 1.2, made with Go's functions |
| `conn_test.go` | 11 | 7 | `TestRoundUp`, `TestRemovePadding`, `TestDynamicRecordSizingWithStreamCipher`, `TestDynamicRecordSizingWithCBC` (CBC and RC4). Of `TestBrokenCertificateSkipped` the case of `BuildNameToCertificate` |
| `auth_test.go` | 3 | 2 | `TestLegacyTypeAndHash` (TLS 1.0 and 1.1); in the cases of `TestSignatureSelection`, those of ML-DSA and of GODEBUG tlssha1=1 |
| `handshake_client_test.go` | 57 | 40 | `TestHandshakeClientRSARC4` (RC4); `TestHandshakeClientRSAAES128GCM`, `TestHandshakeClientRSAAES256GCM` (key exchange with RSA); `TestHandshakeClientECDHERSAAES`, `TestHandshakeClientECDHEECDSAAES`, `TestHandshakeClientAES128CBCSHA256`, `TestHandshakeClientECDHERSAAES128CBCSHA256`, `TestHandshakeClientECDHEECDSAAES128CBCSHA256` (CBC); `TestResumption`, `TestLRUClientSessionCache`, `TestResumptionKeepsOCSPAndSCT` (tickets); `TestRenegotiateOnce`, `TestRenegotiateTwice`, `TestRenegotiateTwiceRejected` (renegotiation); `TestTLS13ECHRejectionCallbacks`, `TestECHTLS12Server` (Encrypted Client Hello); `TestClientHandshakeContextCancellation` (P33) |
| `handshake_server_test.go` | 61 | 50 | `TestHandshakeServerRSARC4`, `TestHandshakeServerRSA3DES`, `TestHandshakeServerRSAAES` (suites that are not here); `TestTLS12OnlyCipherSuites` (TLS 1.1); `TestCrossVersionResume`, `TestHandshakeChainExpiryResumption`, `TestHandshakeGetConfigForClientDifferentClientCAs`, `TestHandshakeChangeRootCAsResumption` (resumption); `TestHandshakeContextHierarchy`, `TestServerHandshakeContextCancellation` (P33); `TestCloneHash` (the function is for pre-shared keys) |
| `handshake_test.go` | 5 | 4 | `TestMain`, which starts the recording of new flows |
| `tls_test.go` | 34 | 22 | `TestRealResumption` and `TestVerifyHostname` of the servers of the internet (the test of this name here is another one); `TestCloneFuncFields`, `TestCloneNonFuncFields`, `TestCloneNilConfig` (no `Clone`), `TestConnectionStateMarshal` (it marshals the struct), `TestBuildNameToCertificate_doesntModifyCertificates`, `TestHandshakeMLKEM`, `TestSupportedSignatureAlgorithmsMLDSAGating`, `TestHandshakeMLDSA`, `TestECH`, `TestLocalCertificateResumption` |

The 4 tests of `varemara_outcomes_test.vare` are not from Go: they record handshakes over a pipe and over the loopback address, one that fails and the two forms of `Close`, and ask the tree for the routes and the values.

A Go test with several cases may be cases of a table here, under another name. Where a test of Go runs with TLS 1.0 and 1.1 too, those runs are left out. `TestCertificateSelection` expects for `foo.example.com` the certificate of the wildcard, which stands before the one of that name: there is no `NameToCertificate`. `TestAESCipherReorderingTLS13` and `TestAESCipherReordering` have the cases whose outcome a server without AES in its processor has, `TestHandshakeRace` 8 connections and not 32.

### The recordings

`testdata` has Go's recordings as they are, and all of them are replayed: the client writes every byte that Go's client wrote, and the server every byte that Go's server wrote, but for one record of TLS 1.3. For that the test gives each side what Go's tests give theirs: the keys and certificates of `certificates_test.go` (`testcert_test.vare`), the time, and the random bytes of `testing/cryptotest.SetGlobalRandom` (the first 1024 of them are a constant in `handshake_test.vare`).

| Recordings | Of Go | Here | Left out |
|---|---|---|---|
| `Client-TLSv13-*` | 19 | 19 | |
| `Server-TLSv13-*` | 28 | 26 | 2 that resume a session: `Resume`, `Resume-HelloRetryRequest` |
| `Client-TLSv12-*` | 33 | 19 | 8 with a suite with CBC: `AES128-SHA256`, `ECDHE-ECDSA-AES`, `ECDHE-ECDSA-AES128-SHA256`, `ECDHE-RSA-AES`, `ECDHE-RSA-AES128-SHA256`, `ClientCert-ECDSA-RSA`, `ClientCert-Ed25519-RSA`, `ClientCert-RSA-RSA`; 2 with the key exchange with RSA: `AES128-GCM-SHA256`, `AES256-GCM-SHA384`; 1 with RC4: `RSA-RC4`; 3 with a renegotiation: `RenegotiateOnce`, `RenegotiateTwice`, `RenegotiateTwiceRejected` |
| `Server-TLSv12-*` | 28 | 24 | 1 with RC4: `RSA-RC4`; 1 with 3DES: `RSA-3DES`; 1 with a suite with CBC: `RSA-AES`; 1 that resumes a session: `Resume` |

The recordings of TLS 1.0 and 1.1 are left out with these versions.

Go's server of TLS 1.3 differs from this one in three ways, which the test makes up for:

- It takes 64 random bytes for the keys of its tickets before anything else: the test takes them too. It does so in TLS 1.2 as well.
- It sends a session ticket. The test takes that record out of the recording, opens it with the keys of this server to see that it is a NewSessionTicket, and counts it in the sequence numbers.
- It asks a client for a signature of ML-DSA too: the test adds the three schemes to the CertificateRequest.

In `Server-TLSv12-IssueTicket` and `IssueTicketPreDisable` the ticket is part of the handshake, and the Finished of the server covers it. The test has the server announce it in the ServerHello and send the bytes of the recorded ticket.

**Go's client offers what this package does not have,** and the server signs the hello that it got. So the test adds to the hello of this package the four suites with CBC, the three schemes of ML-DSA, the three groups with ML-KEM with the key share of X25519MLKEM768 (its key of ML-KEM is copied from the recording, and the 64 bytes that Go took for it are taken from the random stream), and, in the recordings where Go's `Config` allows TLS 1.0, the versions 1.1 and 1.0. Everything else of the hello and of what follows is this package's.

`handshake_errors_test.vare` uses the recordings of TLS 1.3 as a server that lies: it changes one message on the way, seals it with the key that the client has, and asks for the route of the failure.

- The tests of `conn_test.go` run with `testHandshake`, which gives both sides the same keys without a message: they test the records with every suite, also with those of TLS 1.2.
- Go compares messages with `reflect.DeepEqual`; here they are compared as `fmt` prints them, with all fields. Go starts `TestMarshalUnmarshal` with the time; here it starts with a constant, so that every run is the same.

In `handshake_errors_test.vare` are the failures of a client of TLS 1.3, each with its route, and in `handshake_tls12_test.vare` the failures of both sides of TLS 1.2, with every suite and curve: one side changes what it sends, or writes a message of its own in front of one, to make the other one fail. 32 tests are of the records and the messages, in `varemara_test.vare`, and 173 are in the package in all. Among those 32, for each of the nine suites: both directions of a connection over `net.Pipe` at once (`TestRecordsOverPipe`); records in pieces (`TestFragments`); every bit of a record changed (`TestChangedBit`); records that are repeated, missing and out of order (`TestSequence`); sequence numbers over the places where a byte is full (`TestSequenceRunsOn`); and the records that Go makes of the same keys (`TestRecordVectors`, for six of the nine: the others differ in their number only). `TestRFC8448Messages` reads the ClientHello and the ServerHello of RFC 8448, Section 3, and derives the keys of the server from them. `TestBuffered` asks `Buffered` for what a `Read` has left.

In `handshake_pair_test.vare` a client of this package talks to a server of this package over the loopback address: handshakes that succeed, of both versions, with both sides asked for the same state and the same exported secrets, and the failures of a server of TLS 1.3, each with its route. Go's tests that have both sides are there.

In the ported tests of `tls_test.go`, a test that makes a certificate takes one of the tests instead, since this library cannot make certificates: `TestLargeCertMsg` repeats a certificate in the chain until the message is large enough. `TestPKCS1OnlyCert` has its own name for Go's `brokenSigner`. `TestClientHelloInfo_SupportsCertificate` expects a failure where Go takes a certificate with its key exchange with RSA.

`openssl_test.vare` runs a client of this package against `openssl s_server`, and `openssl s_client` against a server of this package, with TLS 1.2 and 1.3, with keys of ECDSA, RSA and Ed25519, and with a client certificate; the client also with ALPN and a HelloRetryRequest. The certificates are made by the test with `openssl`, in a temporary directory, and everything is on the loopback address. Without the programs `openssl` and `timeout` the two tests say so and do nothing.

`testdata/run/22.1-names` uses the exported names from a program.

Beyond the tests, the messages were compared once with Go's package, with programs that are not kept, over 71199 inputs, natively and under the sanitizers: messages of all fourteen kinds, as they are, with up to eleven changes each, cut short, and with extensions that repeat. Both packages accept the same 38192 of them, and write each of those again with the same bytes.

## Asynchronous records

Adopt moves an idle negotiated client or server TCP session into an
io/async loop. It preserves keys, record counters and buffered plaintext.
The caller retains ownership on failure. Keep the configuration alive.
Read and Write may overlap with disjoint storage. Each needs a slot for
its result and another for the underlying transfer. Check the returned
ProviderDone before reusing the buffer or starting the same direction.
Write counts completed plaintext batches. An interrupted transmission
can leave a partial record on the wire and the connection must be closed.

The same record reader handles fragments, coalescing, alerts and
truncation. NeedInput is internal to the nonblocking transport.
An active direction returns Busy for a second submission. Closed rejects
operations after shutdown. Check active operations before Close. Check
Close before Free, or drain the owning loop first. Session buffers and
the two staging buffers belong to the connection. Each application
write stages at most one plaintext batch of 16 KiB plus record overhead.

## Asynchronous handshakes

AsyncClient and AsyncServer take a loop, its connected TCP or Unix stream handle, a
configuration and a bounded pool. Keep the configuration and pool alive.
Submit Handshake and call Check before submitting application data.
HandshakeRequired rejects an early read or write. InvalidConfig reports
a missing loop, pool or configuration. NoMemory rejects an adapter that
could not be allocated. A failed handshake permits only close and cleanup.

A silent server-side peer starts with a receive. At each input boundary
the worker returns the handshake state to the owner. The owner submits
the pending send or receive. Only the next active flight needs a new job.
The handshake arena survives these changes of worker. The original
protocol functions retain the transcript, message order, signature checks,
certificate policy, verification callbacks and ALPN. Timeouts use the
same submission token across all waits. A callback that ignores a stop
request must still return before the result is available. The final loop
drain joins private jobs before freeing protocol state.

Reserve ordinary slots for each handshake and its next child. Pool byte
accounting includes the borrowed receive buffer and buffered output at
dispatch. The handshake arena, session state and application allocations
inside callbacks are separate from that loan.

ListenerTransport borrows the listener and config of NewListener. The
server keeps the original listener alive and performs its own handshakes
on accepted streams. A custom listener cannot be unwrapped this way.

TryDetach consumes an established, idle AsyncConn only on success. The
returned Conn retains the negotiated session and unread records. No new
handshake runs. The caller owns the connection and frees it once.

### Async buffer ownership

On the first write of a batch, the adapter can take the entire encrypted
record or handshake flight. The encoder receives a different buffer so
a concurrent read can still produce an alert. Further records append
in order. Reclaim a completed send only after checking its transport
result. A short application write that completes immediately takes one
turn. An active handshake uses an 8 KiB arena chunk for temporary values.
Idle peers still wait for input before acquiring handshake storage.
TestAsyncHandshakeStorage checks repeated verified sessions and short
writes on both sides of a transfer spanning multiple records.
