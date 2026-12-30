# `crypto/x509`, ported

Source: Go 1.27.3, `reference/go/src/crypto/x509` (`x509.go`, `parser.go`, `verify.go`, `constraints.go`, `cert_pool.go`, `root.go`, `root_unix.go`, `root_linux.go`, `root_darwin.go`, `pkcs1.go`, `pkcs8.go`, `sec1.go`, `oid.go`, `x509_string.go`, and the tests that the table at the end names), BSD 3-Clause, see `third_party/go/LICENSE`. The files `testdata/policy_*.pem` and the cases that use them are BoringSSL's, taken by Go: see `third_party/boringssl/LICENSE`.

Ported from audited code; this port itself has not been audited.

What reads and verifies: certificates and revocation lists, chains with name constraints, policies, key usages and host names, pools of certificates, Linux system roots and macOS trust settings, private and public keys, and signatures. A part of Go's package: what makes certificates, requests, lists and the encodings of keys is not here (SPEC §19).

`go run ./cmd/portcheck crypto/x509` prints nothing for this package.

	block, _ := pem.Decode(text)
	defer block.Free()
	cert := try x509.ParseCertificate(block.Bytes)
	defer cert.Free()
	chains := try cert.Verify(x509.VerifyOptions{DNSName: "example.com"})
	defer free(chains)

Compared once with Go, natively, with programs that are not kept:

- 60,814 encodings (814 certificates of Go's tests, of the NIST suite and of a Fedora system, and 60,000 damaged copies of them): the same are refused and the others give the same fields. The differences are the ones of "Changed": the algorithm of a ML-DSA key, the number of a list without one, and the texts of errors.
- 15,240 calls of `Verify` with certificates of those suites picked at random: the same chains, and the same text of every error, put together from the message and the metadata.
- 30,021 keys, all but 21 of them damaged, with each of the five functions that parse keys: the same numbers, and the same are refused, but for the one case that "Changed" had then. The review of M21 found that bytes behind the element inside an explicit wrapper were taken where Go refuses them; the parsers refuse all of them now, which is the second case there.

`testdata/run/21.12-x509` prints what the same program prints in Go.

## Changed

| Go | Here | Why |
|---|---|---|
| `ParseCertificate(der []byte) (*Certificate, error)` | `(der []byte, a mem.Allocator = context.allocator) *Certificate cant`, and `Certificate.Free` | a certificate is one arena with a copy of its bytes and everything that was parsed from them |
| `ParseCertificates(der []byte) ([]*Certificate, error)` | the same, with `a` | the list is one more block; each certificate has its own `Free` |
| `ParseRevocationList(der []byte) (*RevocationList, error)` | the same, with `a`, and `RevocationList.Free` | the same |
| `Certificate.SerialNumber *big.Int`, `RevocationList.Number`, `RevocationListEntry.SerialNumber` | `big.Int` | a number is a value; a list without a number has 0 where Go has nil |
| `PermittedIPRanges`, `ExcludedIPRanges []*net.IPNet` | `[]net.IPNet` | one block for the list |
| `Certificate.PublicKey` holds `*dsa.PublicKey` | nil for a DSA key, with `PublicKeyAlgorithm` `DSA` | there is no `crypto/dsa`; the numbers are still checked |
| `ed25519.PublicKey` as a value in `PublicKey` | `*ed25519.PublicKey` | the key is a block of the certificate |
| ML-DSA keys, and `PublicKeyAlgorithm` `MLDSA` for them | `UnknownPublicKeyAlgorithm` and no key | there is no `crypto/mldsa`; Go does the same with its cryptographic module of version 1.0.0 |
| `ParsePKCS1PrivateKey(der) (*rsa.PrivateKey, error)`, `ParsePKCS1PublicKey(der) (*rsa.PublicKey, error)` | `rsa.PrivateKey`, `rsa.PublicKey` as values, with `a`; their `Free` | new memory |
| `ParseECPrivateKey(der) (*ecdsa.PrivateKey, error)` | `ecdsa.PrivateKey` as a value | it has no memory of its own |
| `ParsePKCS8PrivateKey(der) (any, error)` | with `a`, and `FreePrivateKey(key, a)` | a key behind `any` needs a function that gives it back |
| `ParsePKIXPublicKey(der) (any, error)` | with `a`, and `FreePublicKey(key, a)`; a DSA key is the tag `UnsupportedKey` | the same; there is no `crypto/dsa` |
| the parsers of keys use `asn1.Unmarshal` | they read with `crypto/cryptobyte` | there is no reflection (SPEC §17.2). What `Unmarshal` skips is skipped, an element with a tag number above 30 and one that is cut off behind the fields included. Two cases are stricter, both about an explicit wrapper (`[0]` and `[1]` of an EC key, `[0]` to `[3]` of the parameters of RSA-PSS): a wrapper whose own length is wrong is refused, where `Unmarshal` looks only at the length of what is in it; and bytes behind the element inside a wrapper are refused, where `Unmarshal` reads them as the next field and takes the input when that lets it (behind the last field everything is skipped) |
| `NewCertPool() *CertPool`, `SystemCertPool() (*CertPool, error)`, `CertPool.Clone() *CertPool` | a `CertPool` as a value, with `a`, and `CertPool.Free` | a pool has lists of its own. The certificates of `AddCert` stay the caller's, the ones of `AppendCertsFromPEM` are the pool's |
| `AddCertWithConstraint(cert, func([]*Certificate) error)` | `func(chain []*Certificate) cant` | SPEC §17.1 |
| `Verify(opts) ([][]*Certificate, error)` | with `a`; the chains are one block | new memory |
| `OID()`, `ParseOID`, `OIDFromInts`, `OIDFromASN1OID`, `OID.MarshalText`, `OID.MarshalBinary` | with `a`, and `OID.Free(a)` | new memory |
| `String()` of `SignatureAlgorithm`, `PublicKeyAlgorithm`, `KeyUsage`, `ExtKeyUsage`, `OID` | with `a`: the string is a copy | new memory |
| `matchHostnames` splits into labels, `packChains` and `reasonText` are not in Go | | no list is made to compare two names; the chains are one block; `reasonText` puts the values of an error back into the text that an `UnknownAuthority` carries |
| the GODEBUG settings `x509rsacrt`, `x509negativeserial`, `x509usefallbackroots`, `x509usepolicies`, `x509sslcertoverrideplatform`, `x509sha256skid` | none; each has its default | Varemara has no GODEBUG |

The texts of errors are constant in Varemara (SPEC §9.2). Where Go's text has a value in it, the value is in the metadata.

## Left out

| What | Why |
|---|---|
| `CreateCertificate`, `CreateCertificateRequest`, `CreateRevocationList`, `Certificate.CreateCRL` | making certificates is not ported (SPEC §19) |
| `MarshalECPrivateKey`, `MarshalPKCS1PrivateKey`, `MarshalPKCS1PublicKey`, `MarshalPKCS8PrivateKey`, `MarshalPKIXPublicKey` | writing keys is not ported (SPEC §19) |
| `CertificateRequest`, `CertificateRequest.CheckSignature`, `ParseCertificateRequest` | a request is read by who makes certificates |
| `ParseCRL`, `ParseDERCRL`, `Certificate.CheckCRLSignature` | deprecated in Go: `ParseRevocationList` and `RevocationList.CheckSignatureFrom` |
| `DecryptPEMBlock`, `EncryptPEMBlock`, `IsEncryptedPEMBlock`, `IncorrectPasswordError`, `PEMCipher`, `PEMCipherDES`, `PEMCipher3DES`, `PEMCipherAES128`, `PEMCipherAES192`, `PEMCipherAES256` | deprecated in Go, and not secure (`pem_decrypt.go`) |
| `CertificateInvalidError`, `CertificateInvalidError.Error`, `InvalidReason`, `ConstraintViolationError`, `ConstraintViolationError.Error`, `HostnameError`, `HostnameError.Error`, `InsecureAlgorithmError`, `InsecureAlgorithmError.Error`, `SystemRootsError`, `SystemRootsError.Error`, `SystemRootsError.Unwrap`, `UnhandledCriticalExtension.Error`, `UnknownAuthorityError`, `UnknownAuthorityError.Error`, `ErrUnsupportedAlgorithm` | tags, below |
| `NotAuthorizedToSign`, `Expired`, `CANotAuthorizedForThisName`, `TooManyIntermediates`, `IncompatibleUsage`, `NameMismatch`, `NoValidChains`, `UnhandledCriticalExtension` | the reasons of `CertificateInvalidError`: tags of the same names |
| `NameConstraintsWithoutSANs`, `UnconstrainedName`, `TooManyConstraints`, `CANotAuthorizedForExtKeyUsage` | reasons that Go 1.27.3 no longer returns |

On Android (step 35.3) the roots come from the directories that `root_linux.go` adds there, `/system/etc/security/cacerts` and `/data/misc/keychain/certs-added`; the lists for it are in `root_android.vare`, where Go has an `init` that appends them. The certificates that Android 14 and later keep in `/apex/com.android.conscrypt/cacerts` are not read, as in Go: the directory of the system is there too.

The roots of other systems (`root_bsd.go`, `root_darwin.go`, `root_windows.go` and the rest) and the verifier of a platform are not ported.

## System trust on macOS

`SystemCertPool` represents the system trust settings. `Verify` uses the Security and CoreFoundation frameworks to build and check a chain for that pool. With `SSL_CERT_FILE` or `SSL_CERT_DIR` set, it uses the configured certificate files. Explicit roots added to a system pool are tried if the system rejects the chain. Callers still set the verification time, server name and key usages through `VerifyOptions`.

Go skips `TestSystemRootsError` on macOS because its platform verifier does not use a file-based system pool. Here the test sets both certificate environment variables and exercises the explicit file override. `TestDarwinSystemPool` checks the default system verifier separately.

The Darwin tests exercise a locally trusted chain, an expired chain, an untrusted chain and allocation failures. Each test configures its own trust object and leaves the keychain untouched. The checked-in fixtures are public certificates with a fixed verification date.

**On Windows** the roots are the certificates of the store `ROOT` (`root_windows.vare`), and the chain is verified by this package; Go hands the chain to `CertGetCertificateChain`. So the same rules hold on every system, and a chain that needs a root which Windows would fetch from the network at that moment fails with `UnknownAuthority`: Windows has a list of roots, and puts one into the store when a program asks it to verify a chain with it. `SSL_CERT_FILE` and `SSL_CERT_DIR` (its names separated by `;`) take the place of the store when they are set, as elsewhere. `TestStoreRoots` (`root_windows_test.vare`) asks whether the store is read.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `CertificateInvalidError` with `Expired` | `Expired` of `Certificate.isValid` | `now`, and `notBefore` or `notAfter` |
| the same with `NotAuthorizedToSign`, `NameMismatch` | `NotAuthorizedToSign`, `NameMismatch` of `Certificate.isValid` | |
| the same with `TooManyIntermediates` | `TooManyIntermediates` of `Certificate.isValid` | `intermediates`, `limit` |
| `UnhandledCriticalExtension` | `UnhandledCriticalExtension` of `Certificate.isValid` | `oid` |
| `CertificateInvalidError` with `CANotAuthorizedForThisName`, `NoValidChains` | the tags of the same names of `Certificate.Verify` | `detail` |
| the same with `IncompatibleUsage` | `IncompatibleUsage` of `Certificate.Verify` | |
| `UnknownAuthorityError` | `UnknownAuthority` of `Certificate.buildChains` | `reason`, `candidate`, when a certificate with the right name was looked at |
| the error of too many signature checks | `SignatureLimit` of `Certificate.buildChains` | `limit` |
| `HostnameError` | `HostnameMismatch` of `Certificate.VerifyHostname` | `host`, `detail` (the text of Go's error) |
| `SystemRootsError` | `NoSystemRoots` of `Certificate.Verify`, `Unavailable` of `SystemCertPool` | `reason` |
| `x509: missing ASN.1 contents` | `NotParsed` of `Certificate.Verify` | |
| `ConstraintViolationError` | `ConstraintViolation` of `Certificate.CheckSignatureFrom` and `RevocationList.CheckSignatureFrom` | |
| `ErrUnsupportedAlgorithm` | `UnsupportedAlgorithm` of those two and of `checkSignature` | |
| `InsecureAlgorithmError` | `InsecureAlgorithm` of `checkSignature` | `algorithm` |
| the errors of a signature that is wrong | `Verification` of `checkSignature`, with Go's text | |
| a key of another algorithm | `WrongKeyType` of `checkSignature` | `algorithm`, `key` |
| the errors of `ParseCertificate` | `Malformed`, `UnsupportedVersion`, `NegativeSerialNumber`, `AlgorithmMismatch`, `DuplicateExtension` of `parseCertificateInto` (`Malformed` also of `parseCertificate`), `TrailingData` of `ParseCertificate` | `version`, `oid`, `size` |
| its errors of a name | `InvalidName` of `parseName`, `InvalidValue` of `readASN1Any`, `InvalidString` of `parseASN1String` | `tag` of an unsupported string |
| of an algorithm, a time, an extension | `MalformedAlgorithm` of `parseAI`, `MalformedTime` of `readASN1Time`, `MalformedExtension` of `parseExtension` | |
| of what is in an extension | `InvalidExtension` of the function that reads it, `InvalidSAN` of `parseSANExtension`, `InvalidConstraint` of `parseSubtrees` | `uri`, `reason`, `size`, `mask`, `name` |
| of a public key | `InvalidPublicKey` and `UnknownAlgorithm` of `parsePublicKey`; the errors of `ecdsa` and `ecdh` are passed on | |
| the errors of `ParseRevocationList` | `MalformedCRL`, `UnsupportedCRLVersion`, `AlgorithmMismatch` | `version` |
| the errors of the parsers of keys, and of `asn1.Unmarshal` in them | `OtherFormat`, `Malformed`, `TrailingData`, `UnsupportedVersion`, `NotPositive`, `ExponentTooLarge`, `UnknownAlgorithm`, `UnknownCurve`, `InvalidLength`, `UnsupportedKey`; the errors of `rsa` and `ecdsa` are passed on | `size`, `version`, `exponent`, `oid` |
| the errors of an OID | `InvalidOID` of `ParseOID`, `OIDFromInts`, `OID.UnmarshalText`, `OID.UnmarshalBinary`; `NegativeComponent` of `OIDFromASN1OID` | `oid`, `components`, `size`, `component` |

Name constraints have no tags: `checkChainConstraints` returns a text, "" for none, and `Verify` fails with it.

## Memory

- `ParseCertificate` and `ParseRevocationList` allocate one arena over `a`, which `Free` of the result destroys. Every slice, string and pointer in it is good until then.
- `ParseCertificates` allocates an arena for each certificate and the list: `Free` each, then `free(list, a)`.
- `Verify` allocates the chains, one block of `a`: `free(chains, a)`. A chain from the portable verifier borrows the certificate that was verified and the certificates of the pools. For a chain from the macOS trust verifier, the returned block also owns the parsed certificates. What it needs while it runs is in an arena of its own.
- A `CertPool` is freed with `Free`, with the certificates that it parsed. `Clone` and `SystemCertPool` share the certificates, and have lists of their own to free.
- The certificate roots loaded from files are read once, from the heap, and stay until the program ends. On macOS, the calls to the Security framework release the trust objects when verification ends.
- A key of `ParsePKCS1PrivateKey` or `ParsePKCS1PublicKey` is freed with its `Free`; one of `ParsePKCS8PrivateKey` with `FreePrivateKey`, one of `ParsePKIXPublicKey` with `FreePublicKey`. No `Free` overwrites a key.
- `ParseECPrivateKey` does not allocate. `CheckSignature`, `CheckSignatureFrom` and `VerifyHostname` keep nothing.
- `CertPool.AppendCertsFromPEM` allocates from the allocator of the pool.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for a chain of certificates that was checked (SPEC §17.5). A chain that is refused is an error with its route and no leaf. Reading the roots of the system, which the first `Verify` of a program without `Roots` does, is on the tree as any reading of files is, below that `Verify`; a later one has them and reads nothing.

The value is the name that a certificate gives itself, never its bytes and never a key.

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Certificate.Verify` | `Verified` | `subject`: the common name of the certificate that was asked about, "" when it has none; `chains`: how many chains to a root there are |

## SIMD

Go has no assembly for this package. The hashes, the signatures and the arithmetic of the keys are in other packages. The loops over bytes here are over names, which are mostly shorter than 64 bytes:

- `isPrintable` in `parseASN1String`, and the loop for `NumericString`: a check of ranges of 16 bytes at a time.
- `isIA5String`: the test of the high bit of 16 bytes at a time.
- `domainNameValid`: the check of the range and the search for dots, 16 bytes at a time.
- `validHostname`: the same check, label by label.
- `equalASCII`: folding and comparing 16 bytes at a time.
- `dnsCompare` and `dnsHasSuffix`: comparing from the end, 16 bytes at a time.
- `parseASN1String` of a `T61String` or a `BMPString`: the conversion to UTF-8 of runs of ASCII.
- `parseRFC2821Mailbox`: the search for the end of an atom.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

104 tests, 4 of them in `pkix` and one in `varemara_outcomes_test.vare`, which records a `Verify` and asks the tree for the route and the values. The certificates that Go's tests make when they run, this port cannot make: `internal/x509testgen`, a program in Go, makes them once and writes them with Go's answers to `testdata/*.json.gz`, which the tests read.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `x509_test.go` | 88, 2 benchmarks | those that read, several in one test (`TestParsePEMs`, `TestInsecureSignatures`, `TestParseCases`) | the tests of what makes certificates, requests and lists, of `ParseCRL`, of gob and of the imports; the benchmarks |
| `verify_test.go` | 17 | 14 | `TestSystemVerify` and `TestIssue51759` (the verifier of a platform), `TestSystemRootsErrorUnwrap` (no error wraps another) |
| `name_constraints_test.go` | 5 | 5 | |
| `parser_test.go` | 7, 1 fuzz | 7 | the fuzz test |
| `parser_fips140v1.0_test.go` | 2 | 1, in `TestMLDSAUnavailable` | the other is of requests |
| `oid_test.go` | 7, 1 benchmark | 7 | the benchmark |
| `pkcs8_test.go`, `sec1_test.go` | 4 | 4 | what writes a key and reads it again compares the numbers |
| `pkits_test.go`, `cert_pool_test.go` | 2 | 2 | |
| `root_test.go`, `root_linux_test.go` | 7 | 4 | `TestFallbackPanic` recovers a panic: the program `testdata/run/21.12-panic-roots`; `TestSSLCertEnvOverride` sets GODEBUG; `TestSetFallbackRoots` mounts an empty `/etc` in a namespace of its own |
| `pem_decrypt_test.go` | 3 | 0 | left out with its file |
| `platform_test.go`, `hybrid_pool_test.go`, `x509limbo_test.go` | 3 | 0 | the verifier of a platform, TLS to the outside, and vectors of a module that is not here |
| `example_test.go` | 3 examples | | `varemara test` has no example tests |

Added: `varemara_test.vare` has the route of every tag, the memory, and what differs here (the wrappers of RSA-PSS parameters and of EC keys, with the certificates of `testdata/varemara_pss_wrapper.pem`, which were made for Varemara with Go); `testdata_test.vare` reads the files of `internal/x509testgen`. The tests run under the tracking allocator: no leak.

### iOS

The Darwin implementation and tests are shared with iOS, following Go's crypto/x509/root_darwin.go. Security checks the chain. Simulator tests exercise local certificates and explicit anchors without installing a root.
