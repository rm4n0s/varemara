# `net/http/cookiejar`, ported

Source: Go 1.27.3, `reference/go/src/net/http/cookiejar` (`jar.go`, `punycode.go`, and the tests `jar_test.go`, `punycode_test.go`, `example_test.go` and `dummy_publicsuffix_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

An in-memory cookie jar after RFC 6265: the `Jar` that a `net/http.Client` has as its `Jar` (the interface `http.CookieJar` is in `net/http`), with the public suffix list that decides which domains a server may set a cookie for, and the Punycode of RFC 3492 that makes the name of a host ASCII. All of Go's package is here. The list of public suffixes itself, `golang.org/x/net/publicsuffix`, is a package of its own that this library does not have.

`go run ./cmd/portcheck net/http/cookiejar` is silent. `punycode.go` is here as Go has it: step 41.8 (HTTP/2) brings a small `idna` and does not take it over.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. What is the port's own is in the files `memory.vare` (the memory that Go's collector has: the stack scratch, the block of a list of cookies) and `simd.vare` (the loops with vectors, below), and in the tests that are named below.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(o *Options) (*Jar, error)` | `func New(o *Options, a mem.Allocator = context.allocator) *Jar` | the jar is one block of `a`, and so are its entries; Go's `New` never fails, so it has no `cant` |
| `func (j *Jar) Cookies(u *url.URL) (cookies []*http.Cookie)` | `func (j *Jar) Cookies(u *url.URL, a mem.Allocator = context.allocator) (cookies []*http.Cookie)` | new memory: the list is one block of `a`, see "Memory". It is the method of the interface `http.CookieJar` of this library |
| `func (j *Jar) SetCookies(u *url.URL, cookies []*http.Cookie)` | the same | it has no allocator: the method of the interface `http.CookieJar` has none, and the jar copies what it keeps into blocks of the allocator of `New` |
| | `func (j *Jar) Free()` | not in Go, where the collector frees |
| `type PublicSuffixList interface { PublicSuffix(domain string) string; String() string }` | the same | the two methods allocate nothing: a text that they return is a part of `domain`, a constant, or belongs to the list (`fmt.Stringer`'s rule). The jar neither copies nor frees it |
| `func (j *Jar) domainAndType(host, domain string) (string, bool, error)` | `func (j *Jar) domainAndType(host, domain string, a mem.Allocator = context.allocator) (string, bool) cant IllegalDomain, MalformedDomain` | the domain is memory of `a`, also when it is `host` |
| `func (j *Jar) newEntry(c *http.Cookie, now time.Time, defPath, host string) (e entry, remove bool, err error)` | `func (j *Jar) newEntry(c *http.Cookie, now time.Time, defPath, host string, a mem.Allocator) (e entry, remove bool) cant` | `e.Domain` is memory of `a`; the error is that of `domainAndType` |
| `func canonicalHost(host string) (string, error)` | `func canonicalHost(host string, a mem.Allocator = context.allocator) string cant` | new memory; the error is that of `net.SplitHostPort` or of `encode`, passed on |
| `func (e *entry) id() string` | `func (e *entry) id(a mem.Allocator) string` | new memory |
| `func encode(prefix, s string) (string, error)` | `func encode(prefix, s string, a mem.Allocator = context.allocator) string cant InvalidLabel` | new memory |
| `func toASCII(s string) (string, error)` | `func toASCII(s string, a mem.Allocator = context.allocator) (t string, owned bool) cant` | `t` is `s` itself when `s` is ASCII, as in Go, and then `owned` is false and nothing was allocated; otherwise it is a block of `a` |

How the package works, where that is not as in Go:

- **A `Jar` is made by `New`.** Go's zero `Jar` panics at the first cookie it keeps (its map is nil); here a `Jar` that `New` did not make has no allocator, and nothing works with it.
- **A `bucket` stands in the place of the inner map.** Go's `entries` is a `map[string]map[string]entry`. A key of a map here is not owned by the map, and the jar has to give back the text of the key (the eTLD+1) when the last entry of that key is gone, so the map is `map[string]bucket`, with the text of the key and the inner map in the bucket. The tests of Go that look into the jar (`jarTest.run`) read `b.subs` where Go's read the inner map.
- **An entry owns one block.** The `Name`, `Value`, `Domain` and `Path` of an entry are parts of one block of the allocator of the jar, which holds `domain;path;name` (the id, which is also the key of the entry in its map) and then the value; `SameSite` is a constant. A replaced entry is deleted and the new one added: the map keeps the key of an entry that stays, and the old key is a part of a block that is given back. The entry that replaces another keeps its `Creation` and its `seqNum`, so its place among the others stays.
- **`isIP` asks `digitsAndDots` first.** A text with a letter in it, without a colon and a percent sign, is no address, and `net.ParseIP` would only make an error to say so; an error is memory of the allocator of the thread (and one that `SetCookies`, with its allocator of the jar, does not touch). `secureMatch` does the same for the name of a domain before it asks `netip.ParseAddr` (`mayBeIP`). The answers are Go's: `net.ParseIP` takes no other text than a colon text and an IPv4 text of digits and dots. Neither function is in Go.
- **The scratch of a call.** What `Cookies` and `SetCookies` need while they run (the canonical host, the ids, the lower case domains, the selected entries) is a `scratch`: 1 KB of the stack, then the allocator of the call (`a` for `Cookies`, the jar's for `SetCookies`). It is given back before the function returns. `context.temp`, which nobody empties in a program that runs for ever, is not touched.
- **Names that Go makes with `fmt`** are `strings.Concat` (`id`), `errors.New` is `fail`, `sync.Mutex` is `sync.Mutex`, and `slices.SortFunc` sorts a dynamic array through a slice of it.
- **A `PublicSuffixList` that the jar keeps is kept as an interface.** A value that goes into an interface is copied to a variable of the function that does it; the list that a program passes is a pointer to a list that lives as long as the jar (`&list`), as the interface `Handler` of a `Server` is.

## Left out

| What | Why |
|---|---|
| `errIllegalDomain`, `errMalformedDomain` (not exported) | the tags `IllegalDomain` and `MalformedDomain` of `Jar.domainAndType` |
| the error of `New` | it is always nil in Go |
| the `fmt.Errorf` of `encode` | the tag `InvalidLabel` |

Nothing that Go exports is left out.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `errIllegalDomain`, "cookiejar: illegal cookie domain attribute" | the tag `IllegalDomain` of `Jar.domainAndType` | |
| `errMalformedDomain`, "cookiejar: malformed cookie domain attribute" | the tag `MalformedDomain` of `Jar.domainAndType` | |
| `fmt.Errorf("cookiejar: invalid label %q", s)` | the tag `InvalidLabel` of `encode` (two places of Go's loop make it: the arithmetic of the algorithm goes beyond an `int32`; both are this tag) | `label` |
| the errors of `net.SplitHostPort` | passed on by `canonicalHost`: `MissingPort`, `TooManyColons`, `MissingBracket`, `UnexpectedBracket` | those of `SplitHostPort` |

None of the exported functions fails: `Cookies` and `SetCookies` do nothing for a host that cannot be made canonical (Go's `canonicalHost` error is dropped there as well), and a cookie whose domain is refused is not kept. `canonicalHost`, `toASCII` and `encode` are the functions that fail, with the routes `canonicalHost->toASCII->encode.InvalidLabel` and `canonicalHost->SplitHostPort.MissingBracket`. Go's `panic("cookiejar: internal error in punycode encoding")` is a `panic`.

## Memory

- `New(o, a)` allocates the `Jar` (one block of `a`) and the map of its entries; `Jar.Free()` gives back every entry, every bucket, the map and the jar itself. Nobody may use the jar after `Free`, and no thread may be inside one of its methods. The jar uses `a` for everything that it keeps, also when `SetCookies` is called by a thread whose `context.allocator` is another one: `TestJarOwnsItsEntries` asks a counting allocator for the thread, which is not called.
- `SetCookies(u, cookies)` allocates: a new entry is one block of the allocator of the jar (`own`), a new key of `entries` another (`bucket.key`), and a new inner map. It copies every text that it keeps, so the cookies and the URL stay the caller's (`TestSetCookiesCopies` changes the bytes of a cookie after the call). An entry that is replaced gives its block back, and so does one that is deleted by `MaxAge` below 0 or by an `Expires` in the past, and the bucket goes when its last entry does. `TestManyCookies` replaces one cookie 20000 times without a new block, and deletes the 1800 entries of 300 hosts, whose buckets are gone then.
- `Cookies(u, a)` allocates: the list with its cookies and their names and values is one block of `a`, which the caller frees with `free(cookies, a)` (as the lists of `Request.Cookies` and `Response.Cookies` are). The texts are copies: the list is good when the jar changes and when it is freed (`TestCookiesOutliveTheJar`). A list without a cookie is nil and takes no memory (`TestCookiesIsOneBlock` counts the blocks). The client of `net/http` gives an arena of its own and empties it as soon as it has put the cookies into the request.
- The entries that `Cookies` finds expired are deleted and given back by it, as Go deletes them from its map.
- `canonicalHost` allocates the host (or returns `""` with no memory: the host has a byte that is not printable); `toASCII`, `encode`, `entry.id`, `Jar.domainAndType` and `Jar.newEntry` allocate as the signatures above say, and their callers free it before they return.
- `New`, `Free`, `hasPort`, `jarKey`, `isIP`, `defaultPath`, `hasDotSuffix`, `isLocalhost`, `entry.shouldSend`, `entry.domainMatch`, `entry.pathMatch` and `entry.secureMatch` do not allocate (`jarKey` and `defaultPath` return a part of their argument, and `isIP` asks `net.ParseIP` only for a text that can be an address).

The jar is one mutex and the maps behind it: it is safe for several threads (`Cookies`, `SetCookies` and the others hold `j.mu`), as the interface of `net/http` demands. `Free` takes the lock too, but it ends the jar: it is for one thread when the others are done.

## SIMD

Go has no assembly for this package. The work on bytes is a few loops over a host name, which is a few dozen bytes long; each version has a length that it begins at, and below it the loop of the port runs (`docs/SIMD.md`, "`net/http/cookiejar`", has the numbers).

| Function | With vectors |
|---|---|
| `encode` | `encodeRuns` for a label of 64 bytes or more: the runs of ASCII are copied to the output at once in the first loop, and passed over in the other two (an ASCII rune is below `n`, so it adds 1 to `delta` and is never the smallest rune that is `n` or more); the first byte that is not ASCII is found with `bytealg.IndexNonASCII` |
| `toASCII` | `isASCII` (in the place of Go's `ascii.Is`) asks `bytealg.IndexNonASCII` for a text of 64 bytes or more |
| `isIP`, `mayBeIP`, `secureMatch` | `digitsAndDots` (not in Go) takes 16 bytes at a time from 16 bytes on |
| `canonicalHost` | none of its own: `ascii.ToLower` is a loop over the host and a call of `strings.ToLower`, which `net/http/internal/ascii` and `strings` answer for |
| `hasPort` | `strings.Count`, which has a version from 256 bytes |
| `jarKey`, `defaultPath`, `isLocalhost` | `strings.LastIndex` of one byte, which has a version |
| `hasDotSuffix`, `entry.domainMatch`, `entry.pathMatch` | none: they compare the end or the start of two strings, which is a call of `memcmp` |
| `entry.id`, `Jar.own`, `textBlock.own`, `newCookieList` | none: copies of a few dozen bytes, `copy` |
| `Jar.cookies`, `Jar.setCookies` | none: they go over the entries of one key, each decided by a few comparisons of strings; the sort of the selected entries is `slices.SortFunc` |

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `jar_test.go` | 16 | 16 | |
| `punycode_test.go` | 1 | 1 | |
| `example_test.go` | 1 example | 1 (`TestExampleNew`, `package cookiejar_test`: it writes through `printf` into a `strings.Builder` and compares it with the text of the `// Output:` comment) | |
| `dummy_publicsuffix_test.go` | the helper `dummypsl` | 1 (`package cookiejar_test`, as in Go) | |

All of Go's tests are here. What changed in them: `New` has no error result; the maps of the tests (`canonicalHostTests`, `hasPortTests`, `jarKeyTests`, `jarKeyNilPSLTests`, `isIPTests`, `defaultPathTests`) are slices of structs, since a map with a literal is memory that nobody frees, and so the order of the cases is the one that they are written in; the `wantErr` of `domainAndTypeTests` is the name of the tag (`""`, `"IllegalDomain"`, `"MalformedDomain"`); `jarTest.run` reads `b.subs` of the buckets, and gets its cookies from `Header.Add` and `Response.Cookies` as Go does, in an arena of the test; `testPSL` is kept by the jar as `&theTestPSL`; the tables `updateAndDeleteTests` and `chromiumDeletionTests`, which are written with `expiresIn` and `+` on strings, stand inside their tests, which build the texts with `strings.Concat`; a test frees its jar. `dummypsl` is Go's: its field `List` is a nil `PublicSuffixList`, so `publicsuffix.List` of the example is no list at all (a domain attribute that the host matches is taken). The test of the dummy as the list itself, which Go does not have, is `TestDummyList`.

The tests of this port: 22 (the 40 tests of the package are Go's 16 and 1, its example, and these 22). In `varemara_test.vare` (13): the tags with their routes (`TestTagsOfDomainAndType` for 12 domains, `TestTagOfEncode`, `TestCanonicalHostFails`), a host that cannot be made canonical (`TestBadHostHasNoCookies`), `toASCII` and `encode` and their blocks (`TestToASCIIMemory`), `Cookies` as one block (`TestCookiesIsOneBlock`), the cookies after the jar changed and was freed (`TestCookiesOutliveTheJar`), what `SetCookies` copies (`TestSetCookiesCopies`), who owns what, with a counting allocator for the thread and a tracking one for the jar (`TestJarOwnsItsEntries`), expiry with the clock as the parameter `now`, to the instant, with the blocks that expired entries and buckets give back (`TestExpiry`), the place that a replaced cookie keeps (`TestReplacedKeepsItsPlace`), 1800 + 3000 cookies, 20000 replaced ones and all deleted, with the blocks counted (`TestManyCookies`), and eight threads that share one jar (`TestConcurrentUse`, also under the thread sanitizer). In `varemara_x_test.vare` (4, `package cookiejar_test`): `*Jar` as an `http.CookieJar`, the dummy list as the list, the nil list of the example, and a `Client` with a `Jar` against an `httptest` server (a redirect that sets cookies, one `Secure` that goes to a loopback address, a cookie that is cleared). In `simd_test.vare` (5): the three versions against their loops with `simdtest` and on texts that have the bytes that matter, the overflow of the arithmetic of `encode` at the lengths where it begins, and the route of its failure. And 6 benchmarks in `bench_simd_test.vare`, as 3 pairs (the numbers are in `docs/SIMD.md`).

A refused allocation ends the program (`make` and `new` have no way to fail), so no test refuses one: the blocks are counted with `mem.NewFailing(-1)` and `mem.Tracking` instead.
