# Call a desktop library

From the repository root on Linux or macOS run `examples/dynlib/run.sh`.
It builds [the fixture](../../testdata/dynlib/library.c) in a temporary
directory and passes its absolute path to the program. To use a build of
your own with the same exports, run `varemara run examples/dynlib -- /absolute/path/to/library`.

Each symbol is borrowed until the library closes. The adapter in
[calls.c](calls.c) must use exactly the function's C signature. The example
checks each result against a direct call, including pointer identity and the
value written to an output parameter. A missing symbol leaves the library
open, so the caller closes it on both paths.

[The callback program](../../testdata/run/74.3-callback/main.vare) uses the
same library's dispatcher. It unregisters the recipient and joins a foreign
thread before returning the user data to its allocator and closing the library.
