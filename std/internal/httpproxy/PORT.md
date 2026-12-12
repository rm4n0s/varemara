# `internal/httpproxy`, ported

Source: Go 1.27.3, `reference/go/src/vendor/golang.org/x/net/http/httpproxy/proxy.go`, BSD 3-Clause, see `third_party/go/LICENSE`. It is a package that Go's standard library has in its `vendor` directory. Here only `net/http` imports it.

Which proxy a request goes through, as the environment variables `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY` say. All of the package is here. `portcheck` does not know packages of the `vendor` directory, so it does not check this one.

## Changed

| Go | Here | Why |
|---|---|---|
| `func FromEnvironment() *Config` | `func FromEnvironment() Config` | a value; its strings are views of the environment |
| `func (cfg *Config) ProxyFunc() func(reqURL *url.URL) (*url.URL, error)` | `func (cfg *Config) ProxyFunc(a mem.Allocator = context.allocator) *Proxies`, with `ProxyForURL(reqURL *url.URL) *url.URL cant CGI` and `Free()` | the settings that were parsed are one arena, and somebody has to free it |

- A name in `NO_PROXY` or in a URL that is not ASCII is compared as Punycode. Go folds it to small letters first, see `std/internal/idna/PORT.md`.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `refusing to use HTTP_PROXY value in CGI environment; see golang.org/s/cgihttpproxy` | the tag `CGI` of `Proxies.ProxyForURL` | |

An address of a proxy that is none counts as no proxy, as in Go.

## Memory

`ProxyFunc` allocates an arena, which `Proxies.Free` gives back. The URL that `ProxyForURL` returns belongs to it. `ProxyForURL` takes and frees two strings of `context.allocator`.

## SIMD

Nothing: the lists are short.

## Tests

Go's copy in the `vendor` directory comes without its tests. They are from the module `golang.org/x/net` v0.62.0, which has the same licence.

| File of the module | Tests there | Ported | Left out |
|---|---|---|---|
| `http/httpproxy/proxy_test.go` | 8, 1 benchmark | 8 | the benchmark |

`TestFromEnvironmentUpperAndLowerCase` expects the variable with large letters to win, as in the copy of Go 1.27.3. The module has the other order by now.
