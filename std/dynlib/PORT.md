# dynlib

Varemara's own desktop loader (SPEC §17.8). On Linux and macOS the package
requires a C linker and calls dlopen with RTLD_NOW and RTLD_LOCAL. On Windows
the runtime converts paths to UTF-16 for LoadLibraryExW and uses the DLL
directory and default safe directories for dependencies. Fixed system
imports remain independent. On mobile and WebAssembly Open reports Unsupported. Freestanding programs cannot import this package.

## Memory

Open returns a value owning one loader reference. Do not copy it. Use a
trusted absolute path. Open and Lookup allocate and immediately release a
terminated name with the allocator passed to Open. Keep that allocator alive.
Lookup returns a borrowed pointer, possibly nil for a zero-valued Unix
symbol. Call through a typed C adapter with the exact native prototype.
Stop callbacks, join all callers and close each successful open once. If
the loader refuses Close, the reference remains with the caller.

## Errors and their tags

Open rejects relative, empty and embedded-zero paths with InvalidPath.
Lookup rejects a closed library with Closed and an empty or embedded-zero
name with InvalidName. Both report NoMemory on name allocation failure.
OpenFailed includes path, LookupFailed includes name. Loader failures
include code (Windows error or Unix close status) and text (Unix dlerror).
CloseFailed also covers a zero or closed library.

## Outcomes

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `Open` | `Opened` | none |
| `Library.Close` | `Closed` | none |

Lookup observes a symbol without acquiring a new reference.

## SIMD

Name checks use internal/bytealg.IndexByteString. mem.Copy moves the
terminated name's bytes. There are no additional byte or numeric loops.
