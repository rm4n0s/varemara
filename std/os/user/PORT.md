# `os/user`, ported

Ported from Go 1.27.3, `reference/go/src/os/user` (user.go, lookup.go,
cgo_lookup_unix.go, lookup_windows.go and user_test.go), BSD 3-Clause,
see third_party/go/LICENSE.

## Changed

| Go | Here | Why |
|---|---|---|
| Current() (*User, error) | Current(a mem.Allocator = context.allocator) User cant | Fresh snapshot owned by the caller |
| Process cache | User.Free() | Different calls can use different allocator lifetimes |

On desktop Linux and macOS use getpwuid_r for the real user ID. Native
programs also link libc. Uid and Gid are decimal numbers. Username is
the login, Name the first GECOS entry and HomeDir the account directory.
On Windows use the process token for both SID strings and the profile
directory. Username is the SAM name. Name falls back to Username if
the display name is unavailable. For an impersonating thread resolve
the process SID directly and use its SAM name for both fields. The
display name and home directory may be empty. No directory is tested
for existence. This package makes no font or configuration decisions.

## Left out

Only the current account is in §17.9. Other users and groups are outside
the scope of this port.

- `Lookup`, `LookupId`, `Group`, `LookupGroup`, `LookupGroupId`, `User.GroupIds`
- `UnknownGroupError`, `UnknownGroupError.Error`, `UnknownGroupIdError`, `UnknownGroupIdError.Error`, `UnknownUserError`, `UnknownUserError.Error`
- `UnknownUserIdError`, `UnknownUserIdError.Error` become a failure tag.

## Errors and their tags

UnknownUserId means no matching account or login. LookupFailed carries
the platform status in code, including a retry beyond the 1 MiB scratch
limit. NoMemory denotes an allocation refusal. Current reports Unsupported
on mobile and WebAssembly.

## Memory

Scratch space doubles from 1 KiB on a short buffer and is released on
every path. Unix ID formatting uses context.temp. All five result fields
borrow one block owned by User. Keep the allocator alive through Free.
Free is idempotent on the same variable. Never free a copy.

## Outcomes

None. The lookup only reads the process identity and account.

## SIMD

There are five fields. Bulk copies use mem.Copy. The GECOS split uses
strings.Cut. ID formatting and UTF-16 conversion use existing primitives.
There are no new loops over bytes or numbers.

## Tests

Go's TestCurrent with a one-byte initial buffer, plus consistency,
injected errors and retries, missing fields, non-ASCII text, independent
lifetimes and failing allocators. The host comparison in internal/e2e
checks all five fields against Go without logging their contents. Tests
of other accounts or groups are omitted with their APIs.
