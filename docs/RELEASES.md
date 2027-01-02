# Releases

After quick checks and focused regressions, new product milestones receive a `vX.Y.Z-alpha.YYYYMMDDHHMMSS` tag. The timestamp is in UTC. Alphas are experimental and await full validation. Plain version tags issued under [rule 14](IMPLEMENTATION.md#rules) require full validation on the tagged commit. Earlier tags retain their original status.

## 0.30.0

This candidate includes the async library work, the compiler and library
optimizations through M91, and the Linux RISC-V retirement in M92. The
compiler and validator both report 0.30.0. Full qualification is pending.
The alpha notes below describe the changes and development checks.

## 0.30.0-alpha.20270102102225

**Experimental. Full qualification is pending for the stable candidate.**

Retire the Linux RISC-V target from both backends and remove its qualification tasks. Retire the one-time Windows validation batch while keeping regular Windows checks. Linux amd64 and arm64 remain supported. Old _riscv64 source files stay excluded from builds. Releases now include five host archives and their checksums.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.30.0-alpha.20270102095341

**Experimental. Full qualification is pending for the stable candidate.**

Reduce worker wakeups for joined HTTP requests, temporary work in TLS 1.3 handshakes and allocation during child process launch. Combine eligible Linux io_uring submissions and waits, and simplify HTTP/2 header lookup. No new dependencies. The TLS changes have not been independently audited.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.30.0-alpha.20270102090928

**Experimental. Full qualification is pending for the stable candidate.**

Accelerate fresh TLS handshakes on Linux amd64 CPUs with ADX and BMI2. The standard library builds X25519 and P-256 routines from source adapted from AWS-LC 5.16.0. Other CPUs keep the existing implementations. Both backends use the shared assembler. See NOTICE for attribution. The port has no independent audit.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.30.0-alpha.20270102083250

**Experimental. Full qualification is pending for the stable candidate.**

Batch Linux socket writes, cut unnecessary wakeups and reduce HTTP client and child process overhead. Use the Go amd64 field multiplication routine for X25519 and Ed25519 on Linux amd64, retaining the portable path on other architectures. The port has not been independently audited. No new dependencies are required.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.30.0-alpha.20270102073908

**Experimental. Full qualification is pending for the stable candidate.**

Run varemara --help for the command overview and build examples. Reusable process capture on Linux can watch both pipes, child exit and cancellation together. Worker pools deliver results independently to each loop. Async TLS uses fewer temporary allocations and can transfer complete encrypted buffers directly to a pending send.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.30.0-alpha.20270102065701

**Experimental. Full qualification is pending for the stable candidate.**

Run database operations and streaming consumers on bounded workers. Drive native and browser event queues, inspect the selected I/O path and review async coverage with portcheck. The mixed workload checks progress during stalled calls with recording enabled and disabled.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.29.0-alpha.20270102060014

**Experimental. Full qualification is pending until after the 0.30 alpha.**

Submit file operations, bounded copies, directory walks, process waits and system services to worker pools. Receive channel, timer, signal and thread events on the loop. Dispatch callbacks on an existing host thread and reuse command pumps across child processes.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.28.0-alpha.20270102045739

**Experimental. Full qualification is pending until after the 0.30 alpha.**

Use async UDP, local sockets, resolution and dialing. Submit HTTP requests to a bounded pool and handle response headers, body reads and close separately. Inline HTTP/1 handlers can join outbound calls or forward a response one chunk at a time.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.27.0-alpha.20270102032829

**Experimental. Full qualification is pending until after the 0.30 alpha.**

Stream HTTP request and response bodies with bounded buffers. Use worker handlers for full duplex and inline continuations for event streams. HTTP/1 upgrades can transfer TCP or TLS connections. Async listeners can now serve HTTP/2 over TLS or explicit cleartext prior knowledge. HTTP/2 workers can handle CONNECT while other streams continue.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.26.0-alpha.20270102000750

**Experimental. Full qualification is pending until after the 0.30 alpha.**

Serve HTTP/1.1 over TLS on asynchronous loops with the same handler as plain HTTP. TCP, TLS and test listeners share server limits. Async clients and servers can also use TLS directly. The completion loop supports bounded workers, timers and cancellation. Use `varemara --version` or `varemara -version` for a single line.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.20270101223330

**Experimental. Full qualification is pending for 0.25.0.**

Alpha versions now use a UTC timestamp so new alphas sort chronologically by name. Existing numbered tags remain available.

Built with Go 1.27.3. Quick checks and focused release and version tests ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.13

**Experimental. Full qualification is pending for 0.25.0.**

Refresh the Linux safety profile table using the compiler's current diagnostics for cancel, net/http, net/http/internal and internal/httpguts.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.12

**Experimental. Full qualification is pending for 0.25.0.**

Keep Unix account-service calls in os/user. The core runtime no longer depends on the system account-service dispatcher, whose stack usage depends on the installed provider.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.11

**Experimental. Full qualification is pending for 0.25.0.**

Generate only the hash routines needed by concrete calls to the runtime map hash helper. Keys containing interfaces still use dynamic dispatch. This removes a recursion report from unrelated boxed types.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.10

**Experimental. Full qualification is pending for 0.25.0.**

Run the Windows target smoke test inside the isolated Wine environment already used by the cross-target matrix. Continue checking the program's stdout, stderr and exit code.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.9

**Experimental. Full qualification is pending for 0.25.0.**

Refresh the strict C inventory for libc calls already used by the runtime. The list includes epoll, account lookup, thread identification and the Linux variadic syscall wrapper.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.8

**Experimental. Full qualification is pending for 0.25.0.**

Use the same example target selection in checked builds and reproducibility tests. Keep the desktop dynlib example hosted and exercise the real freestanding kernel and safety examples on both backends.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.7

**Experimental. Full qualification is pending for 0.25.0.**

The async HTTP/1.1 server now parses headers directly in the receive buffer. It keeps header values alive through handler completion, reuses common field names and checks fields during parsing. Nonblocking I/O defers cancellation registration when a transfer can finish immediately. The handler API and server defaults are unchanged.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.6

**Experimental. Full qualification is pending for 0.25.0.**

Select checked-build targets from the example sources. Keep desktop examples with a main function hosted even when they have a run script. Use the freestanding target for the kernel and safety examples.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.5

**Experimental. Full qualification is pending for 0.25.0.**

Set a host temporary directory for the Android libc smoke test that runs on Linux. All os/exec cases now exercise their normal temporary file paths.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.4

**Experimental. Full qualification is pending for 0.25.0.**

Verify manifest hashes for standard library files read for their build constraints. Include the reactor fallback when the Linux or macOS build selects its own driver. This corrects the third failure from the first qualification attempt.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.3

**Experimental. Full qualification is pending for 0.25.0.**

Check desktop-only Unix source constraints on Android, iOS and the iOS simulator. The loader and account lookup stay on desktop systems. The manifest test still needs a correction.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.2

**Experimental. Full qualification is pending for 0.25.0.**

Check each variadic runtime declaration against its platform ABI. The Linux and Android syscall wrappers take one fixed parameter. The previous qualification test omitted it. The Unix source selection and manifest tests still need corrections.

Built with Go 1.27.3. Development checks ran on Linux amd64. Other hosts have not been tested for this revision.

## 0.25.0-alpha.1

**Experimental. Full qualification is pending for 0.25.0.**

- Native applications can identify the calling thread, load desktop libraries, transfer Unix descriptors and use Linux wakeups and polling. The mobile examples link through the C ABI.
- Embed files at build time. Use fixed-point coordinates, bidirectional text runs, image scaling and BMP, WebP and TIFF decoding. The library adds seeded PCG, map hashing and desktop account lookup.
- On js/wasm32, use explicit JavaScript references and removable callbacks. The headless counter shares its model across native and browser hosts.
- Go 1.27.3. Quick and focused checks ran on Linux amd64 with the native and C backends. Selected tests ran under QEMU and Wine. Node exercised WebAssembly and Chromium delivered a DOM event. Android libraries cross-compiled. iOS checks stopped at C export. Native Windows, Apple, mobile device and simulator runs remain outstanding. Full race, coverage and randomized campaigns are pending.

## 0.24.0-alpha.1

**Experimental. Full qualification is pending for 0.25.0.**

- Use `io/async` for caller-owned TCP loops with bounded completion queues, cancellation and deadlines. Linux tries io_uring and falls back to epoll at initialization.
- Opt into plain HTTP/1 over TCP with `Server.Async`. Configure body limits for buffered requests. The default server retains TLS and HTTP/2. Both modes support `ServeMux.HandleCant` and a shared `Server.ErrorHandler`.
- With 32 idle keep-alives the example used 12 threads instead of 39. The async server used more allocator memory and handled fewer short requests per second on this machine.
- Go 1.27.3. Development checks ran on Linux amd64 with the native and C backends. Selected socket tests ran under QEMU on Linux arm64 and riscv64 and under Wine for Windows amd64. Apple and Android checks were limited to type or build checks. Device tests and native Windows tests remain outstanding. WASI lacks TCP sockets.

## 0.23.0-alpha.3

**Experimental. Qualification of 0.23.0 was cancelled.** The next full qualification will cover all accumulated changes in the 0.25.0 candidate.

- Clang 23 builds now preserve stores to write-only private globals. Strict C checks recognize unions, and Mach-O assembly retains custom sections.
- Windows directory rewinds pick up changes to the directory. WASI directory iteration handles removed entries and coverage output can use a preopened directory.
- Strict and checked C tests read one expanded source file at a time to reduce peak memory use. The large HTTP and recording examples still need a complete run together.
- [Download the compiler and matching validator](https://github.com/rm4n0s/varemara/releases/tag/v0.23.0-alpha.3) for Linux, macOS or Windows. Choose the archive for your CPU and verify it against `SHA256SUMS`.

## 0.23.0-alpha.2

**C union support · experimental**

- Use `//vare:union` for overlapping fields and pass unions to C by pointer. Both backends use the C layout. Packages with `//vare:include` check size and alignment against the corresponding C type.
- The README points to the versioned packages on GitHub Releases. GitHub Actions compiles the compiler and validator for six platforms.
- Quick checks and focused union tests passed.

## 0.23.0-alpha.1

**Checked C projects (M71) · experimental**

- All C builds now compile per source, including strict and checked builds, WebAssembly and freestanding objects. Native defaults are unchanged. The standalone CMake export remains for hosted targets.
- Use `-manifest` to inspect generated paths, hashes and flags. Replace scripts that read a combined C file with [the project workflow](GUIDE.md#editing-an-exported-c-project). Use the matching `varecheck` with the full checked directory, `project.json` and the lowered file with its `.units` layout.
- Focused Apple silicon checks cover reproducible trees and manifests, a moved offline CMake edit, native, strict and checked program output, WASI and JavaScript WebAssembly. A checked x86-64 kernel object was built without booting it.
- Pending work includes GNU GCC and Linux checks, other target and device runs, full race, sanitizer, qualification and evidence campaigns, and the original [speed targets](C-PERFORMANCE.md). This is a source alpha.

## 0.22.0-alpha.1

**Per-file C releases (M70) · experimental**

- Hosted `-release` builds compile each selected source separately. Ordinary release units use `-O2`. Crypto and CPU detection retain their optimization limits.
- Add `-lto` to `-release` for optional link-time optimization on supported hosted executables and shared libraries. Exports probe the compiler and linker at CMake configuration time. Apple targets use ThinLTO.
- The [performance comparison](C-PERFORMANCE.md) reports the original budgets and the costs of both modes separately. Misses stay open under O59.
- Native defaults are unchanged. Strict and checked builds, WebAssembly and freestanding targets still use the earlier path. Full validation and cross-platform qualification remain pending.

## 0.21.0-alpha.1

**Incremental C builds (M69) · experimental**

- Ordinary hosted C builds, tests, runs, libraries and sanitizers use one C file per selected source. `-j N` caps parallel jobs. `-keep` retains the generated files. `-timings` shows stage times, unit counts and cache reuse.
- See [the development comparison](C-PERFORMANCE.md) for the cost of clean and incremental builds. The owner selected the per-source alpha default with missed speed targets still open (O59).
- Native defaults are unchanged. Release, strict and checked C retain the previous path at this step. Full validation and cross-platform qualification are pending.

## 0.20.0-alpha.1

**Standalone C projects (M66–M68) · experimental**

- `varemara transpile -o out .` writes one editable C file per selected source, packaged with the runtime, headers, support code, local inputs, notices and an offline CMake recipe. The [walkthrough](GUIDE.md#editing-an-exported-c-project) shows how to edit and rebuild a function.
- `sources.json` connects generated files to source positions. `-line` adds source directives. Use `-lib` for C libraries. Existing compiler builds still use their earlier layout.
- Focused validation covers macOS arm64 with Apple Clang 21 and CMake 4.5.2. Cross-target execution, GNU GCC and full validation remain pending. WebAssembly and freestanding exports are unsupported. iOS export is limited to static libraries.

## 0.19.0-alpha.1

**iOS on Apple silicon (M52) · experimental**

- Run programs with `-target ios-simulator/arm64`. Xcode supplies the SDK and the simulator. The minimum iOS version defaults to 15.0.
- Build static libraries through C or the native backend for the simulator and `ios/arm64`. Use `scripts/xcframework.sh` to bundle both with their headers. The [SwiftUI example](../examples/ios/README.md) calls the library and displays the route of an error.
- The [Apple library notes](../std/README.md#apple-systems) cover app directories, time zones, network services and the restriction on starting subprocesses.

`TestIOSLibraries` and `TestIOSApp` exercised the simulator with Xcode 27.3 and iOS 27.2. The [target table](GUIDE.md#other-systems) records the other focused checks. **Not shown** are a signed app on a phone, execution for the targets marked build only, or full validation under [rule 14](IMPLEMENTATION.md#rules).

## 0.18.0-alpha.1

**Native macOS on Apple silicon (M51) · experimental**

The alpha uses quick checks and focused macOS backend, linker, debugger and library tests. The full race suite, coverage, randomized comparisons, mutation runs and release evidence remain pending.

- `build`, `run` and `test` now default to native code on Apple silicon. The compiler writes and ad hoc signs Mach-O executables. You can also build them from another host with `-target darwin/arm64`.
- Use Apple clang on a Mac for C and framework linking, libraries, Intel builds and `-release`. For checked builds use `-backend c -checked`.
- Native builds include debug information for LLDB and support CPU profiles, signals, reflection and vector instructions. Run CPU profiles without the thread sanitizer.
- The program cache defaults to `~/Library/Caches/varemara` on macOS. Set `XDG_CACHE_HOME` to override it.
- The playground now measures its own address space before running submitted code on macOS. The HTTP/2 client keeps a complete response if the peer stops the upload before its writer thread can start. See [KI-32 and KI-33](qualification/KNOWN-ISSUES.md#ki-32-a-playground-program-on-macos-could-exceed-its-memory-allowance).

## 0.17.2-alpha.2

**Native Android ARM64 (step 36.6) · experimental**

- Use `-target android/arm64 -backend native` to build standalone programs with no C dependencies without installing the NDK. The default Android backend remains C. Android x86-64 uses C only.
- The native backend also emits ARM64 objects for app libraries. NDK Clang links them and builds the JNI bridge. Programs using C or the Android system resolver in `net` need the NDK.
- [The app example](../examples/android/README.md) accepts `VAREMARA_ANDROID_ARM64=native`. Standalone programs ran under QEMU. Android linking, the APK, execution on a device and full validation remain pending.

## 0.17.2-alpha.1

**Android through C (M35) · experimental**

- Cross-compile for `android/arm64` or `android/amd64` with the Android NDK. The default is API 28. Use `-ndk` or `ANDROID_NDK_HOME` to select the NDK and `ANDROID_SERIAL` to select an adb device.
- Build shared libraries for Kotlin or Java with `-lib shared`. See [the example app](../examples/android/README.md) for a JNI bridge, callbacks and error routes. Shared libraries send printed lines to the Android log.
- Android uses the system resolver and certificate directories. Local time defaults to UTC. Native Android code generation is a separate step.
- This source alpha has quick checks and focused Linux tests. The integrated build still needs NDK linking, an APK build, Android device testing and full validation. See [the validation policy](VALIDATION.md) for release assets.

## 0.17.1

**macOS through C (M50)**

- Build and run programs on Apple silicon and Intel Macs with Apple's clang. The default minimum is macOS 12. Use `-min-os` to raise it.
- Use `-target darwin/arm64` or `-target darwin/amd64` to choose a processor. Rosetta lets an Apple silicon Mac run Intel binaries when installed.
- Build a static archive with `-lib static` or a dynamic library with `-lib shared`. Both come with a C header. The [guide](GUIDE.md) describes how to link a library and combine the two architectures.
- The standard library uses Darwin's resolver and system trust settings. The module cache still uses `$XDG_CACHE_HOME` or `$HOME/.cache` so the tools find the same modules as the compiler.
- The compiler and validator both report `0.17.1`. The C backend supports `-strict-c` and `-checked` on macOS.

Apple's thread sanitizer interferes with CPU sampling. Run CPU profiles without `-sanitize-threads` on macOS.

## 0.17.0 (date)

Windows without another tool, SPEC §16.4 (milestone M49): the native backend writes programs for Windows on x86-64.

**What is new**

- **`varemara build -target windows/amd64` writes the `.exe` itself** (steps 49.1 to 49.3), on any machine, with no C compiler, no linker and nothing to install. The program calls the libraries of Windows and no others. A program that uses C still needs MinGW-w64, whose gcc then links it.
- **Debug information in it** (step 49.4), in the DWARF format, as MinGW's tools write it: `gdb` reads the lines, the functions, the variables and the types.
- **Libraries** (`-lib`) are built natively too; the C compiler of MinGW links them.

**What changes**

- **`varemara version` prints `0.17.0`.**
- **The native backend is the default for `windows/amd64`.** Before, such a build went through C. `-release`, `-cc` and `-backend c` choose C, as for Linux. `-checked` needs `-backend c` there now, and says so.
- A program that the compiler writes for Windows lies at one address, 0x140000000: it has no table for moving it, which MinGW's linker writes (`docs/QUESTIONS.md`, 1803).

**What was not done.** No program ran on Windows itself: the tests run under Wine 11.23. Wine forgives a function with a large frame that does not touch its stack page after page, so that this is right was seen in the code alone.

## 0.16.2 (not released yet)

Windows on x86-64 through C, SPEC §23 (milestone M48).

**What is new**

- **`-target windows/amd64`** builds programs for Windows 10 and later with the gcc of MinGW-w64, or with clang and MinGW's files (`-cc clang`). The program is one file, `hello.exe`, and needs no library but those of Windows. `run` and `test` start it with `wine` on Linux.
- **The library is there for Windows:** files with the paths and the links of Windows, the console in UTF-8, the clocks and the local time zone, processes (`os/exec` with `PATHEXT`), the network with IPv4, IPv6 and `unix` sockets, TLS with the certificates that Windows trusts, and `os/signal` for the keys of the console. `std/README.md` has a column with what each package does not do there.
- **Libraries** (step 48.5): `-lib shared` writes `tally.dll` with its import library `libtally.dll.a`, and `-lib static` writes `libtally.a`.
- **Files for one system:** `x_windows.vare`, and `windows` and `unix` in `//vare:build`. `//vare:import kernel32.dll GetTickCount64` declares a function of a library of Windows.
- **`-strict-c` and `-checked`** (through C) work for Windows.

**What changes**

- **`varemara version` prints `0.16.2`.**

**What is not there:** the native backend for Windows, which is the next milestone; the sanitizers, which MinGW's gcc does not have; `-profile safety`, `-stack` and `-stack-limit`, since nobody has measured the stack that the functions of Windows take. The tests ran under Wine and not on Windows.

## 0.16.1 (not released yet)

Linux on RISC-V, SPEC §23 (milestone M47).

**What is new**

- **`-target linux/riscv64`** builds programs for Linux on RISC-V with 64 bits (`rv64gc` boards, and every other processor with the extensions M, A, F and D). `-backend native` writes the machine code and the executable by itself, from any machine and without other tools (steps 47.1 to 47.4); through C the target needs a cross compiler, which `-cc` names, or clang with a sysroot (`-sysroot`, `VAREMARA_SYSROOT_RISCV64`). `run` and `test` start the program in `qemu-riscv64-static`, or through the command of `-exec`.
- **Everything of the language and the library is there:** threads, C in both directions, libraries (`-lib`), `reflect.Value.Call`, `os/signal`, the CPU and the memory profile. A vector of `simd` is worked out in a loop: the extension for vectors is not on every board, and is not used.
- **Files of assembly for RISC-V** (step 47.2) have the names and the instructions of its manual, the destination first and an address in brackets, as SPEC §14.3 has it for the other processors.
- **Debug information, `varemara stack` and `-flow`** (step 47.5) for native programs for RISC-V. `gdb` reads the first over the stub of the emulator or on the machine.

**What changes**

- **`varemara version` prints `0.16.1`.**

**What was tried, and where.** The native program suite, debugger fixtures and runtime tests ran under `qemu-riscv64-static` on x86-64. C calls and libraries were tested with Zig and musl under the same emulator. RISC-V hardware testing is pending.

**What stays out**

- **`-checked` with the native backend** knows x86-64 only. Through C (`-backend c`) the checked mode is there for every target.

## 0.16.0 (not released yet)

WebAssembly, SPEC §23.1 (milestone M46): modules for a runtime with WASI and for a web page.

**What is new**

- **`-target wasip1/wasm32`** (steps 46.1 to 46.3) builds a module through C, with clang and `wasm-ld`. It has files, the arguments, the environment, the clocks and random bytes of WASI. `run` and `test` start it in `wasmtime`, or in `node` when the machine has no `wasmtime`.
- **`-target js/wasm32`** (step 46.4) builds a module for a web page and writes `varemara.js` beside it, which starts a program (`run`) or a library (`load`). `examples/web` is a page with its library, and the playground has a button that runs a program in the page.
- **`-lib shared`** builds a module for both targets that shows the exported functions.
- **A word of 32 bits.** For these targets an `int` and a pointer have 4 bytes. The tags `wordsize32` and `wordsize64`, and the ending `_wasm32` of the name of a file, tell the two apart.
- **`//vare:import <module> <name>`** declares a function that the host of a module gives it.
- **`-checked` for a module** (step 46.5), through C: `varecheck` compares the C of a module with its lowered form.
- **`varemara test -skip names`** leaves tests out by their names (step 46.3).
- `std/README.md` has a column that says of each package whether it works in a module, and `docs/GUIDE.md` a section "WebAssembly".

**What changes**

- **`varemara version` prints `0.16.0`.**

**What is not there:** threads, sockets, other programs, signals, the sanitizers, libraries of C and a native backend for WebAssembly. No module was run in `wasmtime` before this release, since the machine that it was made on has none.

## 0.15.0 (2026-12-25)

Native programs for Linux on arm64, SPEC §23.5 (milestone M36): the native backend writes them itself, from any machine.

**What is new**

- **`-target linux/arm64 -backend native`** (steps 36.1 to 36.5) writes the machine code and the executable for arm64, without a C compiler, an assembler or a linker. `run` and `test` start the program in `qemu-aarch64-static`, or through the command of `-exec`. `varemara version -targets` says `linux/arm64: native`.
- **C and libraries** (step 36.6): a program that uses C, and `-lib static` and `-lib shared`, are an object file that the C compiler for arm64 links (`-cc`, or clang with `-sysroot`).
- **Vectors with NEON** (step 36.7): a type of `simd` uses the vector registers, which every arm64 processor has, also in a build through C. `-cpu` and `cpu.Has` know the features `aes`, `sha1`, `sha2` and `pmull`, and `simd.AESEnc` and `simd.CLMul` are instructions in a function that may use them.
- **Files of assembly for arm64** (step 36.2) have the names and the instructions of Arm's manual, the destination first and an address in brackets.
- **`-debug`, `os/signal`, `reflect.Value.Call` and the CPU profile** (step 36.9) for native programs for arm64. `gdb` reads the first over the stub of the emulator or on the machine.
- **`varemara stack`, `-stack-limit` and `-flow`** (step 36.8) for native programs for arm64: the most stack that a program can use, and the calls and loops with their addresses.
- **The evidence** (step 36.8): `docs/qualification/TRACE.md` has a column for arm64, the random programs run natively for it, `docs/qualification/MUTATION.md` has what the tests notice of changes in its code generator, and `scripts/repro-hashes.sh` writes the hashes of thirty programs for a comparison with another machine.

**What was tried, and where.** Every test program and every package of the library ran in the emulator `qemu-aarch64-static` on x86-64. Nothing ran on an arm64 processor. No time of a program for arm64 was measured, and so no version with vectors either: each begins at the length that was measured on x86-64.

**What changes**

- **`varemara version` prints `0.15.0`.**

**What stays out**

- **`-checked` with the native backend** knows x86-64 only. Through C (`-backend c`) the checked mode is there for arm64.
- Android (`android/arm64`) natively, which waits for M35.

## 0.13.1 (part of 0.15.0, without a tag)

The ground for other systems, SPEC §23.1 to §23.3 (milestone M34): programs for Linux on arm64, files for one system, and libraries for an app.

**What is new**

- **`-target linux/arm64`** (step 34.4) builds programs for Linux on arm64 through C, with clang and `-sysroot`, or with a cross compiler that `-cc` names. `run` and `test` start them in the emulator of QEMU, or through the command of `-exec`. `varemara version -targets` lists every target, with what builds it on this machine or what it needs; those of Android, macOS and iOS come with later versions.
- **Files for one system and one processor** (steps 34.1 to 34.3): a name can end in a layer, a system and a processor, and a line `//vare:build` before the package clause has the grammar of Go's `//go:build`. `-tags` names words of your own.
- **`-lib static` and `-lib shared`** (step 34.5) build a library for a program in C or for an app, with a header beside it. With `-manifest` the header is an output like the library.
- `docs/GUIDE.md` has a section "Other systems", with a library and the program in C that uses it.

**What changes**

- **`varemara version` prints `0.13.1`.**
- **A file `x_linux.vare` belongs to every build for Linux now.** Before, the ending `_linux` meant the layer of system calls: the file belonged to a native build without a C library alone. **Rename such a file to `x_sys_linux.vare`**, which means what `x_linux.vare` did. A file that stays `x_linux.vare` beside an `x_libc.vare` with the same functions gives the diagnostic that a name is declared twice. The same holds for `x_linux_amd64.vare` and for assembly files: `x_sys_linux_amd64.s`.
- A name whose endings stand in another order, such as `x_amd64_linux.vare`, is a mistake; before, it was a file for every build or for one processor.

## 0.13.0 (part of 0.15.0, without a tag)

The evidence together, SPEC §22.14 (milestone M33).

This version has the evidence of SPEC §22, made by one script, `scripts/evidence.sh`: what was checked of the compiler, by which test or tool, with what each one printed. It is not a qualified or certified compiler. The ones who use a tool qualify it, for their use of it, and no assessor has looked at this evidence.

**What is new**

- **`scripts/evidence.sh`** (step 33.3) runs every check of §22 on your machine and writes a directory with what each printed, the versions of the tools and a summary, in which what was not done stands first. It takes hours, and days with `-full`.
- **`docs/qualification/KNOWN-ISSUES.md`** (step 33.2) lists every known mistake that made a program do something else than the specification says, with the versions that had it. Read it for the version that you use, also an older one.
- **`docs/qualification/SAFETY-MANUAL.md`** (step 33.2) is for somebody who builds software for a product: the flags that the evidence is for, what is checked, what is not shown, and what is left for you to do.
- **The compiler under bad conditions** (step 33.1): a full disk, a file that changes or goes away, a tool that fails or is killed, a signal. It says what went wrong, ends with an exit code of its own, and leaves nothing behind. A program gets its name only when it is whole, so a build that fails leaves the program of the last one as it was.

**What changes**

- **`varemara version` prints `0.13.0`.**
- A type that contains itself through a pointer alone (`type Loop *Loop`) builds through C, and natively in the places in which the compiler ended with a panic.
- A type argument is accepted for an interface that names an instance of the type which has the interface as its constraint, as in Go.

## 0.12.2 (part of 0.15.0, without a tag)

The supply chain, SPEC §22.12 and §22.13 (milestone M32): what a program and the compiler are made of, and how to find out.

**What is new**

- **The same inputs give the same bytes** (step 32.1), wherever the program lies, whoever builds it and when, with an empty or a full cache. A native program is the same byte for byte, the C of the C backend too, and what gcc and clang make of it as far as they repeat themselves.
- **`scripts/build.sh`** (step 32.2) builds the compiler with the same bytes from the same commit and the same Go toolchain, and **`varemara version -v`** says which commit, which toolchain, and the hashes of the file and of the library in it.
- **`varemara build -manifest <file>`** (step 32.3) writes every input, tool, module and output of a build with its hash, and the command that makes it again; **`varemara manifest check <file>`** builds again and says what differs. With `-checked` the manifest has what the validator showed.
- **Releases with checksums** (step 32.4): `scripts/release.sh` builds the compiler and `varecheck` for five targets from the tag, each twice, and writes `SHA256SUMS`. This is the first release that the script builds. **It has no signature**: the owner has not put a key into the repository yet, and `docs/RELEASING.md` says what that means. The files for arm64, macOS and Windows were built and not run.
- **Two toolchains** (step 32.5): `scripts/ddc.sh` builds the compiler with two Go toolchains and compares what both write for every test program and every example.
- `docs/GUIDE.md` has a section "What built this".

**What changes**

- **`varemara version` prints `0.12.2`.**
- A program that `varemara run` takes from its cache is built again when a module that it needs asks for another version of a third one; before, the program of the last build ran.
- The files of a program have one name in everything that a build writes, their place in the module: the `#line` lines of the C, the lowered form, the debug information and the reports of the sanitizers. Before, they were named from the directory that the compiler was started in.

## 0.12.1 (part of 0.15.0, without a tag)

The safety profile, SPEC §22.8 to §22.10 (milestone M31): a set of rules that the compiler checks for a program that asks for them, and what a program does when it cannot go on.

**What is new**

- **The safety profile** (steps 31.1 to 31.3): the line `profile safety` in the `vare.mod` of a program, or `-profile safety`, has the compiler check the rules SP-1 to SP-11, in the packages of the library too: the system gives memory and threads only while the program starts, no recursion, a stack with a limit, no error that is dropped, `unsafe` only where the program names it, decisions of at most six conditions, a panic handler, a check of each pointer before it is followed, and no call through `reflect`. The name is that of the set of rules.
- **`//vare:startup`** (step 31.2) marks the functions that run while the program starts. Behind the start the runtime refuses memory of the system; a program without an operating system says where that is with `runtime.SealStart()`.
- **The panic handler** (step 31.4): `func onPanic(p *runtime.Panic)` with `//vare:panic` runs once when the program cannot go on, with the kind, the message, the numbers, the line and the route of the panic, and memory of its own. The compiler checks that it never returns and asks for no memory. `//vare:noreturn` is for a function without a body that does not return.
- **`varemara stack`** and **`-stack-limit <bytes>`** (steps 31.5 and 31.6): the most stack that `main`, each thread and each exported function can use, with the deepest path, natively and through gcc and clang. `//vare:stack <bytes>` says it for a function of C or of assembly.
- **`-flow <file>`** (step 31.7) writes the functions, the calls and the loops of a program for a tool that works out times. `docs/qualification/FLOW.md` is the format.
- **The packages of the library in the profile** (step 31.8): `runtime`, `mem`, `unsafe`, `sync/atomic`, `math/bits`, `cmp` and `unicode/utf8` keep every rule. `std/README.md` has a column that says it for each package, and which rule the others break.
- **The coverage of the runtime** (step 31.9): its decisions and conditions are measured with both backends and for each layer to the system, and what no test reaches is listed with its reason in `docs/qualification/uncovered.tsv`.
- **An example** (step 31.10): `examples/safety`, a controller for a machine without an operating system, with its tests. The two guides have a section "The safety profile".

**What changes**

- **`varemara version` prints `0.12.1`.**
- **A freestanding program needs a panic handler** (step 31.4): a function `func onPanic(p *runtime.Panic)` with `//vare:panic` in the package `main`. It takes the place of the exported function `vr_os_panic(msg *byte, n uintptr)` of version 0.2, which nothing calls any more: `n := p.Text(buf[:])` gives the same text in a buffer of the program. A program without a handler is not built, and the diagnostic says what to write.
## 0.12.0 (2026-12-24)

Translation validation, SPEC §22.4 and §22.5 (milestone M30): a second program compares what a backend wrote with the lowered form of the same build.

**What is new**

- **`varecheck`** (steps 30.1 to 30.7), the validator: a program of its own under `check/`, which imports nothing of the compiler and was written from its documents. It reads the lowered form and an executable, an object file or the C of one build, and says for each function and each table of data that it is shown equal to the lowered form, or which block, instruction or line is not. `docs/qualification/VALIDATION.md` says what is shown, what is not, and what is taken for granted.
- **`-checked` runs it** (step 30.8): `varemara build`, `run` and `test` with `-checked` compile, start the `varecheck` beside the compiler or the one that `-validator <file>` names, and leave no program when something is not shown. `-v` prints the counts.
- **How much wrong code it reports** is measured (step 30.9): `scripts/check-faults.sh` changes the machine code of thirty programs one instruction at a time, and `scripts/mutants.sh -test` the backends. The numbers are in `VALIDATION.md`.
- `docs/GUIDE.md` says in "The checked mode" how a build uses it.

**What changes**

- **`varemara version` prints `0.12.0`.**
- A type larger than 2^50 bytes is an error. The size of `[1 << 62]int` wrapped around to 0, so `new` gave a block without room for it and said that it went well.
- The C of a release with `-checked` is one file, also with functions of the packages under `std/crypto`.
- `html/template` refuses more than 500 nodes inside one another, over all the templates that call each other, with an error; six templates of 500 nested `{{if}}` each ended the stack.
- A page that comes from another server cannot send a program to `varemara play` any more: the answer is 403.
- `varemara fmt` leaves a file as it is when the text that it would write does not parse.

**What was wrong**

The code of the compiler, the library and the tools was reviewed for this release. These are the repairs that a program or its author can have met:

- **Wrong results.** Through gcc 16.2 with the optimizer, a program that compared the same two floats twice took another way when one of them was a NaN. The constant `-9223372036854775808 / -1` was the least integer again. A constant that a function reads could change the order in which the variables of a package get their values. `{{continue}}` in the `{{else}}` of a `range` of a template went on behind the inner range and not with the next element of the outer one.
- **Memory.** The errors that a literal holds were not given back when a `try` left it unfinished, nor some that a `return`, a deferred call or a package variable only looked at. A response of HTTP/2 could point into a connection that had been given back, and a `Close` of a statement of `database/sql` could take it from a `Tx.Stmt` in another thread.
- **Deep values.** `fmt` prints a value of 10000 levels, the deepest that `encoding/json` reads, in every kind of build; it ended the stack at about 4000. `text/tabwriter` formats lines of 50000 cells.
- **Files and signals.** `http.FS` and `http.Dir` lost the last files of a directory that is read in pieces, and `os.ReadDir` and `os.RemoveAll` passed over a file with the number 0. A signal that came just before `signal.Stop` could be lost, and one that came while another program was started ran the handler of this one in it. `Shutdown` of an HTTP/2 server could wait for a connection that had just begun.
- **The commands.** `varemara build -o out` removed an empty directory `out`. A build did not notice that the program had got a directory `vendor`, and `mod vendor` removed the old one before the new one was whole. `varemara prof` was an unknown command. A signal left files of a build among the temporary files. The language server ended at a file that stops in the middle of a declaration, and a rename could change what other names mean.

## 0.11.2 (2026-12-24)

The backends checked, SPEC §22.4 to §22.7 (milestone M29): a build whose output a second program can compare with what the compiler worked from, and the ways to look for mistakes that no test was written for.

**What is new**

- **`-checked`** (step 29.1) for `build`, `run` and `test`: the backends write only the shapes of code that a table lists, without the optimizations that change them, and the build can keep the lowered form that both backends read, as a text file. `docs/qualification/LOWERED.md` is the grammar of that file and says what each statement means, `SHAPES-native.md` and `SHAPES-c.md` (steps 29.2 and 29.3) list the shapes. The validator that compares the two comes with 0.12.
- **Every form of every instruction is compared with the tools of GNU and of LLVM** (step 29.4): their assemblers write the bytes that the native backend and the assembler of the compiler write, but for three listed choices between two encodings of one instruction, and their disassemblers read them back as what was meant.
- **The rewrite rules are a table with proofs** (step 29.5): a place in the compiler that replaces an operation by a cheaper one asks `internal/rewrite`; an SMT solver proves 33 of the 41 rules, and the other 8, which are about truth values, are tried with every value. `docs/qualification/REWRITES.md` lists them.
- **`cmd/varesmith`** (steps 29.6 to 29.8) writes random programs that have one meaning by the specification, and `scripts/smith.sh` runs each with every backend, plain, optimized, sanitized, strict and checked, and compares what they print. **`cmd/varereduce`** (step 29.9) makes a program with a difference small.
- **`cmd/mutants`** (steps 29.10 and 29.11) changes the code of the backends one place at a time and says which changes no test notices. `docs/qualification/MUTATION.md` has the numbers; the floor is 90%.

**What changes**

- **`varemara version` prints `0.11.2`.**
- The native backend reaches the parts of a struct or an array that lie two gigabytes and more behind its start; before, the program read and wrote another place. A function with more than a gigabyte of variables is an error of the native backend, which `-backend c` builds.
- The assembler refuses a section of more than 1 GB before it takes the memory for it.

## 0.11.1 (2026-12-22)

Strict C, SPEC §22.11 (milestone M28): C that is written to be read.

**What is new**

- **`-strict-c`** (steps 28.1 to 28.6) for `build`, `run` and `test`: the C backend writes plain C11 that keeps the rules SC-1 to SC-12 of the specification, but for the listed exceptions, for the test programs of this repository. `docs/qualification/strict-c/` has the rules with what checks each, the 19 exceptions with their reasons, and the functions of the C library that a program calls.
- `-keep` with `-strict-c` leaves `symbols.tsv`, with both names of each symbol that got a shorter one.
- `docs/GUIDE.md` has a section "Strict C".

**What changes**

- **`varemara version` prints `0.11.1`.**
- A program that passes a literal without a size, such as `[0]int32{}`, to a function is built through C with clang; before, clang refused it.

## 0.11.0 (2026-12-22)

Requirements and coverage, SPEC §22.2 and §22.3 (milestone M27): every rule of the specification has an identifier and the tests that cover it, for each backend that it needs, and a Varemara program counts what it runs.

**What is new**

- **The rules have identifiers** (steps 27.1 to 27.6): `docs/SPEC.md` marks each rule `VR-nnnn` with the backends that it needs, and each package of the library has a rule `VL-nnnn`; `docs/qualification/requirements.tsv` lists them. Tests name the rules that they cover in a line `// covers:`, and `scripts/trace.sh` writes `docs/qualification/TRACE.md`, which rule has which tests that passed, with the front end, the native backend and the C backend; it fails for a rule without a test that is not in `docs/qualification/open.tsv` with its reason.
- **The coverage of the compiler's own code** (step 27.7): `scripts/coverage.sh` runs every test of the repository with Go's counters, the compiler of the end-to-end tests included, and fails for a package below its floor in `docs/qualification/coverage-floor.tsv`.
- **`-cover`** (steps 27.8 to 27.10) for `build`, `run` and `test`, with `-covermode statement`, `decision` or `mcdc`, `-coverpkg` and `-coverprofile`: the program counts its statements, the two values of each decision, the cases of each switch, and the ways through each decision of two to six conditions, and writes its profile when it ends, also after a panic and `os.Exit`. The counters are added in the lowered form, so both backends write the same profile. `varemara test -cover` prints `coverage: 87.5% of statements` (and of decisions and conditions) for each package. **`varemara cover`** adds profiles up and prints the shares of each file, with `-func` of each function, and with `-uncovered` what was not covered: a run of statements that never ran, a decision that was never true or never false, a case never taken, a condition not shown to decide alone.
- **A program without an operating system** (step 27.11) has its counters between `vr_cover_start` and `vr_cover_end`; `runtime.CoverBytes()` gives it them, and `varemara cover -raw <bytes> <executable>` makes a profile of what it sent out. `examples/kernel` sends them over its serial port when it is built with `-cover`.
- **The coverage of the library** (step 27.11): `scripts/coverage-std.sh` runs the tests of every package of `std` with `-covermode mcdc` and keeps the three shares of each as its floors in `coverage-floor.tsv`.
- `docs/GUIDE.md` has a section "Coverage".

**What changes**

- **`varemara version` prints `0.11.0`.**
- A program without `-cover` calls an empty function where its end would write the profile (`runtime.coverEnd`); nothing else of it changed.

## 0.10.0 (2026-12-21)

Editors and the playground, SPEC §25.8 and §25.9 (milestone M45): what an editor needs to know Varemara, and a page that runs a program.

**What is new**

- **`varemara lsp`** (steps 45.1 to 45.4), the language server, a tool written in Varemara over the Language Server Protocol 3.17: the mistakes of the front end and the findings of `vet` while a file is typed, formatting, hover with the declaration, its comment and the line `can't:`, definitions (into the library too), references in every program of the module, the symbols of a file and of the module, completion after a dot and elsewhere, the signature of a call, and renaming, which renames the routes and the tags that name a function or a method as well. It checks again only the package that changed and the ones that import it. `tools/internal/ide` is what it asks.
- **`editors/`** (step 45.5): a grammar in the TextMate format for GitHub, VS Code and other editors, with a test that applies it to annotated files; the colours and the file type for Vim and Neovim; and the configuration of Neovim, Helix and Emacs for `varemara lsp`.
- **`varemara play`** (step 45.6), the playground: a page with an editor and the buttons Run, Format and Vet, served on `127.0.0.1:8080`. A program runs with a limit of 10 seconds, 1 MB of output and 512 MB of memory, and is stopped with what it started, also at a Ctrl-C. Another address with `-addr` gets a warning first. The page loads nothing from another server.
- `docs/GUIDE.md` has a section "Editors and the playground".

**What changes**

- **`varemara version` prints `0.10.0`.**
- `vare/load` keeps the path of an import in the memory of the package that imports it; before, a program that loaded packages again (as the language server does) could read the path after it was freed.

## 0.9.0 (2026-12-21)

Dependencies, SPEC §25.7 (milestone M44): a program uses modules of others, at versions that it names, and every machine builds it from the same files.

**What is new**

- **Modules** (step 44.1). `vare.mod` has `require <path> <version>` (a line or a block) and `replace <path> => <directory>`; a build takes, for each module, the highest version that the program or any of its modules asks for (Go's minimal version selection), reads its files from `varemara/mod` of the cache directory of the user, and checks their hash against `vare.sum`. A build never fetches anything and never starts `git`: a module that is not on the machine is an error that names the command to run. A module of version 2 or more ends its path with `/v2`.
- **`varemara get`, `varemara mod download`, `tidy`, `verify` and `vendor`** (steps 44.2 and 44.3), tools written in Varemara: `get` adds or changes a `require` and fetches the module with `git`, `download` fetches every module of the build that is missing, `tidy` makes `vare.mod` and `vare.sum` fit the imports, `verify` checks the hashes, and `vendor` copies the modules into `vendor/`, which a build then reads. `vare/mod` is the package that they are written with.
- **`varemara doc` and `varemara vet` read the modules of a build** (step 44.4): `varemara doc <path>.<Name>` of a package of a module, and `vet` of a program that imports one. `vare/load` asks the compiler where each module lies (`varemara dev modgraph`).
- `docs/GUIDE.md` has a section "Dependencies".

**What changes**

- **`varemara version` prints `0.9.0`.**
- `vare.mod` takes the lines `require` and `replace`, and keeps `unsafe` and `profile` for the safety profile, which nothing acts on yet; 0.8.13 refused every line but `module`. Programs without `require` build as in 0.8.13.

## 0.8.13 (2026-12-21)

The audit of the standard library, SPEC §28.8 (milestone M64): every package was tested with every backend, with the history of memory, with each sanitizer, under `vet` and its audit of ownership, and through `varemara routes`, before and after the repairs. `docs/STD_AUDIT.md` has every result, every issue and what became of it.

In the final run every one of the 181 packages with tests passes with each backend, with the history of memory, with the address sanitizers of gcc and clang, and, for the 47 that use threads, with the thread sanitizer of clang. Its tests check 5,286 routes of errors and 746 of outcomes (1,890 and 109 at the start), and every end that a test can make but the 26 that `docs/STD_AUDIT.md` lists with their reasons; no check of the start was lost. The thread sanitizer of gcc was not there to run.

**What is new**

- **The library declares who owns what** (step 64.3). 9,000 parameters and results have a contract of ownership in their documentation, which `vet` holds the library and its callers to: a program that drops a string that the library made for it, or frees one that it only lent, hears of it. The 3,138 that have none are listed, each with its reason.
- **`vet` reads the result of a call that can fail** (step 64.5). `v := try f()` and `v, err := f()` give `v` the contract of `f`; where `err` is not nil, `v` is nil. Before, only calls that cannot fail did, which left out most of the library.
- **Helpers of tests count** (step 64.4). A check of a route in a file that imports `testing` counts for `varemara routes` as one of the test that calls it, so helpers in a package of their own work. A run that repeats the same record writes it once, so a test that makes an error a million times no longer cuts its evidence short.
- **Deep recursions** (step 64.2). `varemara routes` of a test whose error leaves 5000 levels took more than 8 GB and did not end in half an hour: a route of more than 64 steps is written once now, and the test takes 0.8 GB and 40 s. `varemara routes -backend native` reads the files of the runtime that its backend has.

**What was repaired in the library**

- `encoding/json` decodes 9999 nested values with the sanitizer and the history of memory, which overflowed the stack (step 64.2).
- A program that a test starts no longer writes into the evidence of the test (step 64.2).
- `html/template`, `text/template/parse` and `vare/*` dropped blocks of an arena on a way out; `text/template` dropped the slice of the results of a function that a template calls (steps 64.3 and 64.5). Nothing of it grew.
- `net.Dial` and a `Dialer` without a resolver used the resolver of the start, and not a `DefaultResolver` that the program had replaced (step 64.4).
- `Server.ServeTLS` and `Serve` read the error of the configuration of HTTP/2 without the lock that `Server.Free` takes: a race (step 64.5).
- The client of HTTP/2 recorded the outcomes of the thread that reads a connection, and of those that write its PING and GOAWAY, on the tree of the request that dialed it, which the program may have freed: a use after free (step 64.4).

**What changes**

- **`varemara version` prints `0.8.13`.**
- `vet` reports more: the owned results of calls that can fail. Programs, tests and the other commands are as in 0.8.12.

## 0.8.12 (2026-12-20)

`varemara routes`, SPEC §28 (milestone M63): which ways of an error or an outcome the tests checked, which they only ran, and which none of them took. This release ends the work of 0.8.9 to 0.8.12, which were published together. What 0.8.11 calls rows, items, executed and asserted is replaced by what is below.

```text
$ varemara routes -unasserted examples/routes-errors
TestBadNumberInALine (examples/routes-errors/main_test.vare:43:6)
  ran       Parse->parseLine->parseValue.BadNumber  examples/routes-errors/main.vare:65:3  not checked

4 routes: 3 checked, 1 ran but not checked, 0 not run.
  from main, counted apart: 5 routes: 0 checked, 0 ran but not checked, 5 not run
```

**What is new**

- **Routes start where a run starts** (steps 63.5 and 63.7). A route starts at the function that a test enters, and the routes from `main` are counted apart, each with what a test ran of it. The functions with a tag that no test reaches are a list of their own.
- **Routes end where the source stops saying what is called** (step 63.6). A call that several functions may stand behind, through an interface or a function that was passed in, ends the route of an error with `*`. What the tests ran through it stands below. `archive/zip` has 150 routes, where the first version of the tool found more than 400,000.
- **The events of what is passed in are yours to choose** (step 63.10). A function that writes to an `io.Writer` does not know which events the writer has, so they are not listed and not counted. The report names the functions that make such a call, and shows the events that your tests ran there.
- **Reports for a reader and for an editor** (step 63.8). The text has one line for each route, below its test, with a place `file:line:column` that an editor opens. `-json` has the same for a program, with `docs/ROUTES.md` for every field, and `-html` as a page. The reports are written one route at a time: 100,000 routes take 330 MB.
- **Thresholds** (step 63.1). `-min-errors P` and `-min-outcomes P` require that P percent of the routes of a kind are checked, compared by exact counts (2 of 3 does not meet 66.67). A tag that no test reaches counts as a route that did not run. A run that is not whole (filtered, failed tests, evidence that was cut, a search that stopped) cannot meet a threshold of its kind.
- **Comparison and regressions** (steps 63.2 and 63.3). `-baseline FILE` compares the run with the JSON of an earlier one of the same selection and build. `-fail-on-regression` fails when a route is not checked or does not run any more, when no test reaches a function any more, or when a share fell, whatever was gained elsewhere. A test that was taken away is found this way. `docs/ROUTES.md` has a workflow for CI.
- **Backends and costs** (steps 63.4 and 63.9). The report is the same with every backend, compiler and sanitizer, but for the build it names; an ordinary program carries nothing of the evidence; `docs/BENCHMARKS.md` has what the command costs, on small packages and on six of the library, and `docs/ROUTES.md` what it cannot see.

**What changes**

- **`varemara version` prints `0.8.12`.**
- Programs, tests and the other commands are as in 0.8.11.

## 0.8.11 (2026-12-19)

Coverage reports, SPEC §28.4 and §28.5 (milestone M62): the third part of route coverage, and the first that a user runs. `varemara routes` counts the routes of the inventory of 0.8.9 with the evidence of 0.8.10, and writes the counts as text, JSON and a page. 0.8.12 was published with it and changes the command and its reports: read that one.

**What is new**

- **`varemara routes`** (step 62.1). It loads the selected packages once, runs the tests of each package with test files once through `varemara test -evidence`, with the flags of the build of `varemara test` (`-backend`, `-cc`, `-sanitize`, `-sanitize-threads`, `-run`) and `-limit N`, and prints four rows for the selection and for each package: error tags, error routes, outcome tags and outcome routes, each with its possible, executed and asserted items and two percentages. The exit code is that of the tests: 0, 1 when a test, the ledger or the lock failed (the report is written all the same), 2 when nothing can be counted.
- **Details** (step 62.2). The rows of each function; `-errors`, `-outcomes`, `-missing` and `-unasserted` list the items one by one with their status, their places, the tests that executed them and the checks that asserted them; `-func Name` shows one function. The limitations of the searches and the paths that ran outside the inventory follow. None of these flags changes a count.
- **JSON** (step 62.3). `-json FILE` and `-json -` write schema 1, documented field by field in `docs/ROUTES.md`: identical inputs give identical bytes, with no absolute path, message or value of the tested program in it.
- **A page** (step 62.4). `-html FILE` writes one page that works offline: the rows and every item in elements that open without a script, a search, filters by kind and evidence, keys, and every label escaped.
- **Outcomes and examples** (step 62.5). With `VAREMARA_RECORD` the tool records an `Analysed` for each package and a `Written` for each report; the tests that it runs are not recorded with it. The examples `routes-errors` and `routes-events` each show a route that a test runs without asserting, and the line that asserts it; the guides say how (GUIDE §17, AI_GUIDE R6).

**What changes**

- **`varemara version` prints `0.8.11`.**
- Programs, tests and the other commands are as in 0.8.10.

## 0.8.10 (2026-12-19)

Test evidence, SPEC §28.3 (milestone M61): the second part of route coverage. `varemara test -evidence` writes what each test did, so that the routes of the inventory of 0.8.9 can be counted as executed and as asserted, test by test.

**What is new**

- **A channel of evidence** (step 61.1). `varemara test -evidence FILE` (or a directory, for `dir/...`) builds the program of the tests with evidence and writes a stream of lines: the build, the hash of the sources of the package, the runs of the tests and of their cases with their parents and occurrences, and what each run did, attributed through threads, `here` and `resume`. `-evidence-limit N` bounds it. A program built without the flag has no probe and writes nothing.
- **Errors** (step 61.2). Each `fail` writes its tag and the whole route it was made under; each function that an error made below it leaves writes the route from it, after its deferred calls.
- **Outcomes** (step 61.3). Each leaf that a grow statement adds to the tree of the context is written with its path from the step that set the fate; the copies of a filter and the leaves of a recording read back are no new outcomes.
- **Checks** (step 61.4). A check in a test file that finds its route (`err.HasRoute`, a route case of `switch err`, and `HasRoute`, `Find`, `Only` and `Ends` of `destiny`) writes its place, what it asked and what it found: the error with the steps it saw, or each leaf. The package's own handling of its errors and trees is no check.
- **The merge** (step 61.5). `tools/routes/internal/evidence` reads the streams, refuses one of another version, build or program, and adds to the inventory the tests that executed each item and the checks that asserted it, from the runs that passed in a hierarchy that passed. The evidence of failed and unfinished runs, the paths that ran outside the inventory and what makes the evidence incomplete are kept apart. The rows are counted overall, by package and by function.

**What changes**

- **`varemara version` prints `0.8.10`.**
- Every context has one word more, the run of the test that it works for: a context is 80 bytes.
- Ordinary builds and ordinary test runs give the same output, the same dumps and the same requests to their allocators as before.

## 0.8.9 (2026-12-19)

Possible routes, SPEC §28.1 and §28.2 (milestone M60): the first part of route coverage. The compiler and the front end in Varemara can now list every route of errors and of outcomes of a selection of packages by the declarations it goes through, with the places of its calls and of its `fail` or `grow`, and say what they could not see. Nothing counts a test yet (M61) and there is no command `varemara routes` yet (M62): this release is the inventory that they will count against. A program of 0.8.8 builds and runs as before. **The number is the one that the plan gives M60 (`docs/IMPLEMENTATION.md`, rule 14).**

**What is new**

- **The inventory** (step 60.1). `tools/routes/internal/model` holds the four rows of §28.1 (error tags, error routes, outcome tags, outcome routes) by structural keys: the kind, the declarations of the steps with the import paths of their packages, and the tag, never a line or a printed name. `testdata/coverage/basic` is the example that the tag ledger misses: its tests pass `varemara test`, while its inventory, written by hand, has routes that no test runs and routes that a test runs without asserting.
- **Error routes by their declarations** (step 60.2). `EachRoute` of the call graph gives every route of `cant -routes` with its steps, the places of its calls and the fails of its tag; two routes that `cant -routes` prints alike through two declarations are two. `inventory.Errors` builds the error rows of a selection of packages, those without tests and private functions included.
- **Outcome routes and dynamic edges** (step 60.3). `EachGrowsRoute` does the same for `grows -routes`, with the kind of every edge (a call, a literal, a function value, an interface, a function with no step, a resume block); a route that only a candidate edge or a computed `branch` gives is `uncertain`, with its reasons.
- **Bounds and limitations** (step 60.4). A search stops at its limit of routes and at its budget of steps; a recursion is reported once at the call that leads back, and a call that nothing stands behind (an interface that no type has, a function value of a type that no function is a value of) as unresolved; each is a limitation of its root and kind, and a row is `partial` only for limitations of its own kind that hide routes.

**What changes**

- **`varemara version` prints `0.8.9`.**
- `varemara grows` and `grows -routes` work out which functions lead to an outcome once for a program, and not once for each function that they draw: the same output, faster on a large program.
- `cant`, `grows` and their routes print what they printed, and fail with the same tags.

**What it costs**

- The search of the inventory in Varemara keeps its way on stacks: a dense graph that runs the search out of its 2,010,000 steps takes 115 MB in all (the program loaded, the library and the search), where copying the way at every step took 4.5 GB (`docs/implemented-proofs/60.4-dense.txt`).

## 0.8.8 (2026-12-18)

Debuggers and profiles, SPEC §25.5 and §25.6 (milestone M43). A program that `varemara build` writes can be stopped, read and stepped in `gdb` and `lldb`, and the time and the memory of a program can be measured with the tool that Go programmers know: `varemara test -cpuprofile` and `-memprofile` write files in the format of `pprof`, `varemara prof` prints them, and `go tool pprof` reads them too. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.7 builds and runs as before. **The number is the one that the plan gives M43 (`docs/IMPLEMENTATION.md`, rule 14); M43 is published after M42 and the milestones M56 to M59, so the final number is fixed when it is, if the order changes.**

**What is new**

- **Lines and functions** (step 43.1). The native backend writes DWARF 5 sections for a debugger: one compile unit, a subprogram for every function that has code (named as a route prints it: `main.add`, `mod/text.Width`), the table of lines with `prologue_end` at the first statement, and the table of frames for every instruction of every function, so that `break main.add`, `break file:line`, `backtrace` and `finish` work from any instruction. `varemara build` writes it; `run` and `test` do not. `-debug` and `-no-debug` say otherwise.
- **Variables and types** (step 43.2). Every parameter, receiver, named result and variable has its name, its type and its place in the frame, visible where its block is; the types of §21 (a string, a slice, a dynamic array, an interface, a map, an error, a function value) are the structs that the spec gives. `scripts/gdb/varemara.py` prints them the way a person reads them.
- **What it costs** (step 43.3). `scripts/bench-compile.sh -debug` measures the size and the time of a build with and without the information; `docs/BENCHMARKS.md` has six measurements, with the load of the machine for each and a verdict on which rows are noise.
- **The CPU profile** (step 43.4). `pprof.StartCPUProfile(w)` and `StopCPUProfile()`: a timer that counts the processor time of all threads sends `SIGPROF` a hundred times a second, and the handler walks the frames of the thread that it interrupted (it allocates nothing and takes no lock). `varemara test -cpuprofile file` profiles the tests and benchmarks of one package. A program that does not import `runtime/pprof` is the same bytes as before; one that imports it and never starts a CPU profile has only the handler of the signal (see "What it costs").
- **The memory profile** (step 43.5). `pprof.WriteHeapProfile(w, t)` writes the blocks that the tracking allocator `t` still holds, one sample for each route that allocated them, with the number of blocks and their bytes (`inuse_objects`, `inuse_space`); `pprof.WriteHeapBlocks(w, blocks)` does it for a list of blocks. `varemara test -memprofile file` keeps, for every test, the size and the route of the blocks that it left, and writes them all when the tests end: the file shows what the tests leaked, test by test, and has no sample when nothing leaked. It is for one package, needs the leak check, and can be given with `-cpuprofile`.
- **`varemara prof [-n rows] file`** (steps 43.4 and 43.5): `flat`, `flat%` and `cum%` for each function. For a CPU profile `flat` is seconds; for a memory profile it is bytes, with the unit that fits (`4kB`, `1.43MB`, `300B`). The numbers are those of `go tool pprof -top`.

**What is not there**

- `varemara prof` as a command of the program `varemara`: the tools of M42 are not in this milestone, so the tool is run as `varemara run tools/prof -- file` until they are (`docs/QUESTIONS.md`, 750).
- Debug information through C beyond the C compiler's own `-g`; other systems than Linux on x86-64 (step 36.9); a debugger that reads the stack of a thread that is not the one that stopped.
- Go's other profiles (goroutines, locks, the scheduler), the labels, and the allocations of all time: a tracking allocator knows what it holds and not what it gave out.
- The profile of memory of a program that has no tracking allocator: the profile reads one that the program holds.

**What it costs**

- A program that does not profile is the same to the byte, natively, as it was (the six reference programs, `docs/IMPLEMENTED.md`, steps 43.4 and 43.5). One that imports `runtime/pprof` links the exported handler of the signal (`runtime.ProfileNote`) even when it never starts a CPU profile; nothing else of the CPU profile is in it: no table of functions, no timer, no frame pointer in the C.
- A CPU profile costs a signal and a walk of at most 64 frames a hundred times a second; `fib(40)` takes the same processor time with and without it, inside the noise (about 2.0 s). The samples are a buffer of 8 MB.
- A memory profile of `n` blocks of `r` routes takes, at the moment it is written, four blocks of memory: a copy of the blocks, the names of the steps of the `r` routes, the locations of one sample and the message, which the compressor then packs. It is given back before the function returns.
- Debug information is more bytes in the file: natively +38% for the programs of the measurement (+27% to +47% for the six reference programs of `docs/IMPLEMENTED.md`, step 43.2), through `gcc -O0` +76% and through `gcc -O2` +230%; and a few percent more time to build natively (4% to 8%), a fifth of the time of the C compiler through C with `-release`. See `docs/BENCHMARKS.md` for the numbers and for which of them are noise.

**What changes**

- **`varemara version` prints `0.8.8`.**
- **The files that `varemara build` writes are larger**, by the numbers above, because `build` writes debug information by default (SPEC §25.5); `-no-debug` writes none, and `run` and `test` write none by default. A release is made with `-no-debug`, or the file is stripped (`strip`).
- `varemara test` takes `-memprofile file`, and the program of the tests that it builds has `runtime/pprof` and `os` for it; the key of the cache of a test program with the flag is another one.
- `docs/GUIDE.md` has a section 18, "Profiles and debuggers", after 17, "Tools" (the section "Not yet in 0.8" is 19).

**Known limits**

- A name of a function with `->` in it is two functions in a memory profile: the route of the tracking allocator is a text.
- A memory profile written by `go tool pprof` shows "Main binary filename not available": it has no addresses to look up.
- A CPU profile of more than about 15 minutes at 100 Hz loses its last samples and says so (`runtime/pprof.lostProfileEvent`).
- A function that the C compiler of a release puts into its caller has no row of its own in a CPU profile.
## 0.8.7 (2026-12-19)

Ownership contracts, SPEC §27.5 (milestone M59). A function or a method can say in its documentation comment what it does with a pointer, a slice or a string that it is given, and what its results are; `varemara vet` holds the function and every caller to it. Nothing changes for the compiler: the contracts are comments, and a program of 0.8.6 builds, runs and vets as before. Linux on x86-64 is the one system, as in 0.8.

**What is new**

- **Contracts** (step 59.1): `// vet:borrow p`, `// vet:own p`, `// vet:result n own` and `// vet:result n borrow p`, one per line of the documentation comment. The check `ownership`, one of the default checks of `vet`, reports a contract that is wrong at its line (no such parameter, a type that is not a pointer, a slice or a string, a bad index, a duplicate, a contradiction, a borrowed result of a parameter that is not borrowed). `varemara fmt` keeps them.
- **The function is held to its contract** (step 59.2): a borrowed parameter that it frees, keeps in a global or in what a parameter leads to, gives to an owner or gives back undeclared; an owned parameter that it neither frees nor gives on before a return, a fail, a failing `try` or its end; a result that is not what its clause says.
- **Its callers are held to it** (step 59.3): what an owned result gives is the caller's to free or give on; what an owned parameter takes is gone (a use, a free or a second transfer of it, through any copy, is a finding, also after the call failed); a borrowed result is a view of its argument, which `viewfree`, `useafterfree` and `lostmemory` now know too. A contract takes the place of the guess of `lostmemory` from an allocator parameter.
- **The library** (step 59.3): `strings.Clone` (`vet:result 1 own`) and `bytes.TrimSpace` (`vet:result 1 borrow s`) have contracts.
- **The audit** (step 59.4): `varemara vet -checks missingownership dir/...` lists each parameter and result that a contract could name and that none does. It is not in the default set; `-checks missingownership,ownership` runs both.
- **The evidence** (step 59.5): `docs/implemented-proofs/59.5-evidence.txt` has the six memory regressions of the past with what finds and what misses each, the false alarms, the costs and the recommendation of QUESTIONS 889.

**What is not there**

- A contract describes the outer block only: what a block holds (fields, elements, entries), a result that is new on one way and the argument on another, a transfer only on success, a result of several values, the receiver of a method and a variadic parameter have no clause. A call through a function value or an interface is not resolved. An owned block that the code gives anywhere the walk cannot follow (an unknown call, a field, a literal, a closure) is not looked at again.
- A general borrow checker: not proposed (QUESTIONS 889).

**What it costs**

- `varemara vet std/... tools/...` takes 5% more CPU than with 0.8.6 (17.6 s against 16.5 to 16.8 s of user time, alternated), with the same peak (1.48 GB): the table of contracts is read for each package, and each call of the walk looks for a contract. The audit of `std/...` takes 20.8 s and 1.13 GB.

**What changes**

- **`varemara version` prints `0.8.7`.**
- `varemara vet` has a sixteenth default check, `ownership`; it is silent on code without contracts that calls no function with one. `checks.Optional` lists the checks that run only when named.
- `viewfree` names the block of a `strings.Clone` in its message ("inside the block allocated at ..." where it said "inside its block").

**Known limits**

- The audit of the library lists 11,856 slots without a contract in 172 packages: the work that is left, not mistakes. A result that is a view of the receiver (`Builder.String`) has no clause and stays on the list.

## 0.8.6 (2026-12-19)

Allocator-aware sanitizing, SPEC §27.4 (milestone M58). Under `-sanitize` (the C backend with gcc or clang and their address sanitizer) the allocators of the runtime and of `mem` tell the sanitizer which of their memory is not given out, and a test that keeps a history explains a read of freed memory with the routes and positions of the block. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.5 builds and runs as before; only the reports of the sanitizer are new.

**What is new**

- **Arenas** (step 58.2): after `Reset`, `FreeAll` or `freeAll(context.temp)` a read or a write of a block that the arena gave out before is a report of the sanitizer at the access (`use-after-poison`), also in the chunk that the arena keeps. So is a read past the end of a block into the free part of a chunk, and past the new end of a block that `Resize` shrank. What the arena gives out again is zero and can be used.
- **Pools and fixed buffers, when asked** (step 58.3): `pool.BeginCheck()` and at once `defer pool.EndCheck()` on a `mem.Pool`, a `mem.Fixed` or a `mem.StackFallback` that has given out nothing yet: until `EndCheck` a freed pool block (with its link), the last block of a `Fixed` after its free, a shrunk tail and everything after `Reset` or `FreeAll` are reported at the access; after `EndCheck` the buffer, on the stack or on the heap, is the caller's again. A misuse panics.
- **Routes of a stale access** (step 58.4): `varemara test -sanitize -mem-history N` follows the report of the sanitizer with `use after free` (`resize`, `freeAll`) and the lines `allocated`, `released` and `accessed`, each with its route and position. A block that the history does not know alone reads `use after release` and `unavailable`, never another block.
- **Lines of C** (step 58.4): the C backend writes a `#line` directive before every further line of C that one line of the source becomes, so the frames of a sanitizer and of a debugger name the line of their statement, not a later one.
- `runtime.Poison`, `runtime.Unpoison` and `runtime.Sanitized` (step 58.1) are what the allocators call; a program's own allocator can call them too.

**What is not there**

- A column for the access (the sanitizer gives the column of the C), the route of a frame that the C compiler put inline into another (it is named by its own function), and the check of a pool or a `Fixed` without `BeginCheck`. An allocator of a program that gives memory out again does not tell the snapshot, so it should call `runtime.Unpoison` and use only what it gives out. The native backend has no sanitizer: there all of this does nothing.

**What it costs** (`varemara test std/encoding/json`, the input of 0.8.2, three rounds interleaved with the compiler of 0.8.5, load 3 to 7; the run is the wall time less the build)

- Native: 9.1 to 9.4 s against 9.2 to 9.6 s, peak 118 MB for both. A native program that uses an arena is 216 bytes larger, the code of the hooks, which it never runs: the arena jumps over it.
- `-sanitize` with gcc: the run takes 9.8 s with both compilers, the build 27 s, the peak 0.9 GB.
- `-sanitize -mem-history 16`: the run takes 18.2 to 18.6 s against 15.5 to 15.6 s (+18%: the snapshot of the history), the peak 1.0 to 1.2 GB for both.
- The C that the backend writes has 30% more lines (the `#line` directives); the build of `examples/http` takes as long as before.

**What changes**

- **`varemara version` prints `0.8.6`.**
- A test that read memory of an arena after `Reset`, or `context.temp` after `freeAll`, and passed under `-sanitize`, now fails there: it was reading memory that the next allocation gets. The library has no such read: the tests of `std`, of `examples` and of `testdata` pass under `-sanitize` in the run of the milestone.
- The tests of `encoding/json` overflow the 8 MB stack under `-sanitize -mem-history 16`, as with 0.8.5 (QUESTIONS 884): `ulimit -s 65536` runs them.

**Known limits**

- Memory that an allocator gives out again is valid again: an old pointer into it is not reported. A block's last granule of eight bytes is shared with what follows it, and its spare bytes stay readable until the next reset. A chunk that an arena gives back is its backing allocator's to check.
- A record leaves the history when its tracker evicts it, and then the access reads `unavailable`.

## 0.8.5 (2026-12-18)

Control flow and aliases in the checks of memory, SPEC §27.3 (milestone M57). The checks of 0.8.4 follow a function through its branches, its loops, the ways out of its blocks and the allocators that take their blocks back. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.4 builds and runs as before: the checks have no effect on `build`, `run` and `test`.

**What is new**

- **Views and aliases** (step 57.1): the address of a field or of an element of a block (`&p.n`, `&p.arr[i]`, `&s[i]`) and a slice of an array field (`p.arr[:]`) are views of the block and stale when it is freed. A rebound name, a swap and a copied pointer follow the block, not the name.
- **Branches and loops** (step 57.2): what holds after an `if`, a `switch` or a type switch is what holds at the end of every arm that reaches it, so a free on both arms is a free after the statement and an arm that ends in `return`, `fail`, `panic`, `break` or `continue` counts for nothing. After `p, ok := new(T)` the arms of an `if` on `ok` or on `p == nil` are told whether `p` is a block. Code that cannot be reached (after a `for` with no `break`, in an arm that its condition makes impossible) is not looked at, which takes away findings that were false.
- **Cleanup on every exit** (step 57.3): the deferred frees of the blocks that a `break`, a `continue`, a `fallthrough`, a `fail` and a failing `try` leave run, last first, and a deferred free of a block that is gone is reported at its `defer`.
- **Allocators that take their blocks back** (step 57.4): the blocks of an arena that is reset, freed all (`FreeAll`, `freeAll`) or destroyed, and of a tracker, a pool and a fixed buffer that is freed all, are stale, for every name and view of them: `p.n` after `ar.Reset()` is a finding (`p was allocated at main.vare:9:7 and released by ar.Reset() at main.vare:10:2`). A block made after the reset, the blocks of another arena and the individual free of a block of an arena (it does nothing) are not.
- **Limits** (the review of M57 corrected the first texts): a loop body is followed a second time only from the releases of blocks that were made before the loop (`for { free(p) }` is a double free if the loop turns twice; a block that the body makes in each turn is a new block each time, and a loop that provably turns once is not walked again). A `fallthrough` goes on in the next case from the state at its end; an `else if` chain is one statement (1,000 arms and 1,000 variables took 1.1 GB of memory for the walk, and take 7.5 MB). `context.temp` is followed like `context.allocator`, and a deferred `ar.Reset()`, `ar.Destroy()` or `freeAll(a)` takes the blocks back when its block ends (`defer ar.Destroy()` with `return p` of a block of `ar` is a `stackescape`). `free(m)` of a map or a dynamic array leaves nil only the variable that it names: a copy (`m2 := m`) is stale, and a use or a free of it is a finding. A fixed buffer is no more asked for a double free than an arena is (its Free does nothing for a block that is not the last); a pool is. The copies for the branches that are open hold at most `checks.FactBudget` (50,000) facts, and past it a branch finds nothing. Time grows with the deferred frees times the ways out of a function.
- `varemara vet std/... tools/...` finds nothing, and takes 2.1 GB.

**What is not there**

- Aliases through calls, fields and containers, the contracts of M59 (`vet:borrow`, `vet:own`) and the sanitizer routes of M58. The memory checks do not see a variable declared in a generic function (QUESTIONS 834).

**What it costs**

- The six reference programs are the same to the byte, natively and in the C.

**What changes**

- **`varemara version` prints `0.8.5`.**
- A finding that `vet` did not give before may appear in a program that has the mistake: `defer free(q)` after a `free(q)` that a `break` leaves, a use of a block after `ar.Reset()`, `free(p); free(p)` after an `if ok`.

**Known limits**

- The same as 0.8.4: a finding is evidence on one path, and no finding is no proof. A call through an interface, a closure that captures the pointer or the arena, `unsafe` and a block that is handed to another thread are not followed, and the walk says nothing about them.

## 0.8.4 (2026-12-18)

Local memory checks, SPEC §27.3 (milestone M56). `varemara vet` reads the code of a function and says where a block is freed twice, used after its free, freed through the wrong allocator, freed when it is no block, or given back although it is gone. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.2 builds and runs as before: the checks have no effect on `build`, `run` and `test`.

**What is new**

- **Four checks** (steps 56.2 and 56.3): `doublefree`, `useafterfree`, `wrongallocator` and `stackescape`, with the messages that name the earlier sites of the block (`q aliases p allocated at main.vare:4:7 and freed at main.vare:6:2`). They are selected by `-checks`, silenced by `//vare:vet-ignore <check> <reason>`, ordered by file, line, column and check, end with the exit code 1 when they find something, and each finding is one `Found` of the recording.
- **The origins of local values** (step 56.1): `viewfree` and `lostmemory` follow a local variable through the statements of a function: `p := &x; free(p)`, `v := data[1:]; free(v)` and `_ = new(T)` are found, and `free(s[i:])`, nil, an empty string and a value of no bytes are not. `GUIDE.md` ("Checking memory before you run") has the table of the checks and their limits.
- `varemara vet std/... tools/...` finds nothing, and takes 2.1 GB of memory (3.9 GB in the step before): each check runs in a scratch arena.

**What is not there**

- Joins of the facts at an `if`, loops followed twice, aliases through calls and fields, the contracts of M59 (`vet:borrow`, `vet:own`) and the sanitizer routes of M58.
- A variable declared in a generic function is not seen (QUESTIONS 834); `vare/types` does not give its object.

**What it costs**

- The six reference programs are the same to the byte, natively and in the C. `varemara vet` itself is a program in Varemara and is built when it is first used.

**What changes**

- **`varemara version` prints `0.8.4`.**
- A finding that `vet` did not give before may appear in a program that has the mistake: a second `free` of a block, a `defer free(p)` followed by `return p`.

**Known limits**

- A finding is evidence on one path, and no finding is no proof: the checks say nothing when they are not sure (a parameter, the result of a call, a free in one arm of an `if`, a variable that a closure captures).
- Two allocators are provably different only when one is an object that the function made and the other is older; the one name that is read is `mem.New...` for the constructors of the library.

## 0.8.3 (2026-12-18)

Tools for source code, SPEC §25 (milestone M42). Four tools are programs in Varemara, built on the first call and kept in the cache: `varemara fmt`, `varemara vet`, `varemara doc` and `varemara test -fuzz`. They stand on the front end of the compiler written again in the library (`vare/token` to `vare/doc`), which a program can import as it imports `go/parser`. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.2 builds and runs as before; the tests report as before unless `-fuzz` is given.

**What is new**

- **The front end in Varemara** (steps 42.1 to 42.8). `vare/token`, `vare/scanner`, `vare/ast`, `vare/parser`, `vare/printer`, `vare/types`, `vare/load` and `vare/routes` are ports of the compiler's own packages, and a test runs both front ends over every source file of the repository and compares the tokens, the trees, the type of every expression, the diagnostics and what each function can fail with (`internal/frontcompat`). A tool is a package `main` of the module `tools`, which the compiler carries inside itself; `varemara dev tool <name>` builds one.
- **`varemara fmt [-l] [-d] [path ...]`** (step 42.4, SPEC §25.1). One layout, the one of `gofmt`, with every comment kept. `-l` lists the files that it would change (exit 1 when there are some), `-d` prints the diff, and no flag writes the files. `varemara fmt -l std tools examples` prints nothing.
- **`varemara vet [-checks a,b] [pattern ...]`** (step 42.9, SPEC §25.2). `printf`, `lostmemory`, `deferblock`, `copylock`, `unreachable`, `selfassign`, `structtag`, `shadow`, `bymessage`, `viewfree` and `stdmethods`, one line for each finding, ended by a comment `//vare:vet-ignore <check> <reason>`. `varemara vet std/... tools/...` finds nothing.
- **`varemara doc [-all] <name>` and `varemara doc -html <dir>`** (step 42.10, SPEC §25.3). The comment and the declaration of a package, a name or a method, and for a function the last line `can't:` with the tags it can fail with; the pages of a module as files, with links and no script.
- **Fuzzing** (step 42.11, SPEC §25.4). `testing.F` (`Add`, `Fuzz`), Go's files of inputs (`testdata/fuzz/<Name>/`), and `varemara test -fuzz <regexp> [-fuzztime 10s|1000x] [-fuzzseed n]`: the compiler builds the tests with counters of statements and a hidden tool sends inputs to the program as a worker, keeps the ones that reach a counter that was zero, makes a failing input small and writes it under `testdata/fuzz`. A panic behind three conditions of the input is found in under a second with `-fuzzseed 1`. The counters (`build.Options.Counters`, `std/runtime/cover.vare`) are the ones that `-cover` will stand on.
- **The guides.** `docs/GUIDE.md` has a section "Tools" with an example of each tool, and the last section of `docs/AI_GUIDE.md` ("Before you say that it is done") has `varemara fmt -l` and `varemara vet`.

**What is not there**

- The checks of memory of `vet` (M56 to M59), the language server and the playground (M45), `-cover` and `varemara cover` (step 27.8), and a flag that turns the counters on outside `-fuzz`.
- `varemara doc` does not reflow comments and has no examples or notes.

**What it costs**

- A program without a fuzz function does not carry `testing/fuzzhost`, and the counters exist only for `-fuzz`: the six reference programs are the same to the byte, natively and in the C (but for the paths in the `#line` lines of the C).
- The first call of a tool builds it and keeps the program in the cache of the user; the next calls run it.

**What changes**

- **`varemara version` prints `0.8.3`.**
- The routes of the panic of a test are what they were: `Main` is the same loop, and the fuzz functions come after the tests.

**Known limits**

- The mutation runs of the new Varemara code leave survivors, listed in the READMEs of the packages (`tools/fuzz`, `std/testing/fuzzhost`) and in QUESTIONS 714 and 719, **none shown equivalent by a program**; `std/testing/worker.vare` was not mutated at all (its loop is run by the end-to-end tests only).
- A fuzz function that panics ends the program (no `recover`): the report is the panic and its route. Each input runs in an arena that is destroyed after it, so a leak of one input is not a failure.
- The front ends agree on every file of the repository, but the checker of `vare/types` has no object for a name inside the body of a generic function (`Info.ObjectOf` is nil there): a known gap of the checker that the review of the milestone has.

## 0.8.2 (2026-12-17)

Memory source locations, SPEC §27.2 (milestone M55). With `varemara test -mem-history N` a report says where: the file, the line and the column of the call that allocated a block, of the call that released it and of the call that was wrong, on the native backend and through C, with the sanitizers too. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.1 builds and runs as before; the tests report as before unless the flag is given.

**What is new**

- **Positions in the history report** (steps 55.1 to 55.3). In a test with `-mem-history N` above 0 the compiler gives each memory operation of the source (`new`, `make`, `clone`, `here`, `free`, `freeAll`, the free of an error that nothing holds any more, and a call of `Alloc`, `Free`, `Resize` or `FreeAll` of an allocator) a number in a table of positions, writes it into one word of the frame of the function that holds the operation, and the tracking allocator keeps it behind each route. `mem.Pos`, `Leak.Site`, `Release.AllocSite`, `Release.FreedSite`, `Incident.AllocSite`, `Incident.FreedSite`, `Incident.AskedSite` and `Tracking.BadSites` read them. Two operations of one line have two columns; a deferred call has the position where it was written; a block that no operation of the source asked for (the growth of a dynamic array or of a map, the memory of an error) reads `unavailable` with its route.
- **The report** (step 55.3). A double free says where the block was allocated, where it was first freed and where it was freed again, and a leak line ends with the position of its allocation:

  ```text
  --- FAIL: TestBuffer (0.00s)
      double free
          allocated    TestBuffer             55.3-reports/buffer_test.vare:8:7
          first freed  TestBuffer->discard    55.3-reports/buffer_test.vare:3:2
          freed again  TestBuffer->discard    55.3-reports/buffer_test.vare:4:2
  ```

  A leak line ends with the position of its allocation, `leak: 24 bytes in 3 blocks, TestLeakSites at 55.3-reports/leaks_test.vare:19:7`, and leaks are grouped by route and by position: two allocations of one function on two lines are two lines. `GUIDE.md` ("Reading a memory report") and `AI_GUIDE.md` (R3) say how to read it and how to measure what it costs. The report of a test without the flag is unchanged to the byte (`testdata/vtest/8.2-leak`).
- **The regression corpus** (step 55.3). The six memory fixes of the reviews of M23, M38, M40 and M53 each have a test that fails without the fix; `testdata/vtest/55.3-corpus` runs them with the history on, and `docs/implemented-proofs/55.3-corpus.txt` shows each one without and with the fix and has the table that step 59.5 reads.

**What is not there**

- A position for the memory of an error (`fail`, and the copy of `err.Clone`) and for the growth by `append` and by a map store: they read `unavailable` (QUESTIONS 511, 517, 521).
- Checks of memory by `varemara vet`, the sanitizer routes and ownership contracts (M56 to M59).
- Positions for a program that is no test: only `varemara test -mem-history` builds a program with them (QUESTIONS 519).

**What it costs**

- A program that is not a test of `-mem-history` behaves as it did, and the six reference programs are the same to the byte, natively and in the C. It is not always the same program: one that reaches `Tracking.note` (a `mem.NewTracking(..., true)`, with or without a history) links the functions that read the word of a site (`runtime.CaptureSited`, `CopySited`, `SiteOf`, `SiteAt`, `frameSite`, `siteWord`) and the tests of a package link `runtime.HasSites` through `testing.Main`. None of them runs for it: the code that reads a word is behind `histCap > 0`, a program without a table has no word and `siteWord` says 0. `testdata/run/8.2-tracking-routes` grew from 86,552 to 91,016 bytes natively (+4,464) and from 181,472 to 188,776 through C (+7,304).
- A test with `-mem-history N` has one word more in the frame of every step, a table of positions as constant data, and 8 bytes behind each route that the tracker keeps. The time of the history is the scan of its ring on each allocation and each resize (QUESTIONS 488); a release does not scan. `varemara test std/encoding/json` (139 tests, 7,068 lines of tests, native, the test binary in the cache), measured interleaved (off, 16, 1024, four rounds), first on a machine that was loaded by other work (load 22 to 26) and then in a quiet window (load 9 falling to 5): at load 22 to 26 history off 19.7 to 24.2 s, 16 20.6 to 21.9 s, 1024 24.6 to 30.2 s; at load 5 to 9 history off 9.1 to 9.9 s, 16 9.5 to 9.8 s, 1024 11.7 to 11.9 s. Peak memory 118 MB off, 120 MB at 16 and 127 MB at 1024 in every round but the first of the loaded machine, whose first runs after the warm-up (off and 16) had 155 and 158 MB and did not come back. So 16 costs nothing that the noise does not hide, and 1024 costs about two seconds in ten (a fifth) on this test; the loaded numbers say the same with a spread of five seconds, and the larger first measurement of step 55.2 for 1024 (19 to 20 s at load 8 to 14) was load. The table, with the load next to each number, is in the entry of step 55.3 of `docs/IMPLEMENTED.md`.

**What changes**

- **`varemara version` prints `0.8.2`.**
- The lines of a history report are those of SPEC §27.2 in a test that carries positions (the lines of 0.8.1 had routes only, and the size of the block); a tool that read them has to read the new ones.

**Known limits**

- The history is for tests: positions add a word to each frame of a test program, and the scan of the ring makes `-mem-history 1024` dearer than 16.
- The report is the one of what the tracker sees (calls of allocators); a read through a freed pointer calls no allocator, and the address sanitizer is what reports it.
- `thread.Start(func() cant { work(&x) })` writes into the thread's copy of `x`, by §12.3; make the pointer outside the literal (QUESTIONS 522).

## 0.8.1 (2026-12-17)

Memory diagnostics, SPEC §27.1 (milestone M54). A tracking allocator can keep what it knew of the blocks it released, and `varemara test -mem-history N` uses that to tell a second release of a block from a free of storage that never was a block. Linux on x86-64 is the one system, as in 0.8. A program of 0.8.0 builds and runs as before; the tests report as before unless the flag is given.

**What is new**

- **`mem.Tracking.EnableHistory(n)`** (steps 54.1 and 54.2). On a fresh tracking allocator made with routes, a ring of the last `n` released blocks: the size, the route that allocated the block, the route that released it and why (`ByFree`, `ByResize` for the old address of a block that a `Resize` moved, `ByFreeAll`). An invalid `Free` or `Resize` is never passed on to the allocator under the tracker; it is counted by `DoubleFrees()` as before, and the first `n` of them are explained (`Incidents`): the base of a release that is kept, an address inside a block in use (with its offset and allocation), or nothing that is known. `Released`, `Incidents`, `HistoryCap`, `Retained`, `Evicted`, `Reused` and `Omitted` read it. A new block drops the records of the memory it takes, so evidence of an old block never explains a free of a later one; everything is done under the lock of `Guard`, and everything goes back with `Destroy`.
- **`varemara test -mem-history N`** (step 54.3). Each test runs with the guarded tracking allocator of §15 and a history of `N` releases; `dir/...` passes the count to every package. With it the report says `double free`, `free after resize`, `free after freeAll`, `bad resize after free`, or `bad free` with the offset and the allocation of an address inside a block in use, each with the route of the operation and the routes of the allocation and of the release, and counts the invalid operations beyond `N`. `N` is a decimal integer from 0 to 2147483647; 0 is off; a positive count with `-no-leak-check` is an error. A test whose tracker cannot be made fails and is not run unguarded. The cases of `t.Run` share their test's tracker. Without the flag, the report, its costs and its routes are what they were, to the byte.

**What is not there**

- Source positions (file, line and column) in the report: they are step 55.3 (M55). The lines have routes only.
- Any check of memory by `varemara vet`, the sanitizer routes and ownership contracts (M56 to M59).

**What it costs**

- A program that links `mem` has the larger C declaration of `mem.Tracking` in the C that the C backend writes (QUESTIONS 483); the native binaries of the six reference programs are the same to the byte as with 0.8.0. A tracker without a history pays one comparison in `Alloc`, `Free` and `Resize`; with one, each pays a scan of the ring (at most `N` records).
- The test runner is linked only into programs of tests, so no other program differs.

**What changes**

- **`varemara version` prints `0.8.1`.**

**Known limits**

- The history is for tests: a scan of `N` records for each allocation under the lock (QUESTIONS 488). The tracker's map still ends the program when it has no memory (QUESTIONS 480).
- A count of the invalid operations beyond `N` is all the report says of them (QUESTIONS 494).
- The review of the milestone is `docs/IMPLEMENTED.md`, "M54 review", when it is done.

## 0.8.0 (2026-12-15)

More of the library, SPEC §17.2 tier 4: templates, XML, images, signals, a cookie jar, HTTP/2, a directory as a root and a pool of threads. Linux on x86-64 is the one system, as it was in 0.7: nothing in this release is tested on another. A program of 0.7.0 builds and runs as before; the changes that it can see are under "What changes", and the first of them is that a program that imports `net/http` is bigger.

**What is new**

- **`text/template` and `text/template/parse`** (step 41.1). Go's packages over `reflect`: `New`, `Parse`, `Execute`, `Funcs`, `Clone`, `Lookup`, `Delims`, `Option`, `ParseFiles`, `ParseGlob`, `ParseFS` and the builtins. A template and the templates associated with it are one arena over the allocator of `New`, and `Free` gives it back; an execution has an arena of its own, destroyed before `Execute` returns. The errors are tags (`Syntax`, `BadNumber`, `Exec` with `name`, `location`, `line`, `text` and `cause`, `Failed`, `NoFiles`, `NoMatch`); there is no `panic` and no `recover`: a function of a template that panics ends the program, and one that can fail is `cant`. A map is ranged over in the order of its keys, as in Go.
- **`html/template`** (step 41.2). Go's contextual autoescaper over the template above, with its escapers, and the same arena for a name space (the derived templates that escaping makes included). The errors are the tags `Escape` (with `code`, `name`, `line`, `description` and `text`), `Incomplete`, `Undefined`, `Executed`, `NoFiles` and `NoMatch`; `Syntax` and `Exec` of `text/template` pass through. The two regular expressions of Go's package are scans, so a program that has an HTML template does not link `regexp`.
- **`encoding/xml`** (step 41.3). `Marshal`, `MarshalIndent`, `Unmarshal`, `Encoder`, `Decoder` with its name spaces, `Strict`, `AutoClose`, `Entity` and `CharsetReader`, the tokens, `EscapeText`, the field tags of Go and the interfaces `Marshaler`, `Unmarshaler` and their text and attribute forms. A token is one block of the allocator that `Token(a)` is given (`FreeToken` gives it back), what `Unmarshal` stores is memory of the allocator and `Free(&v, a)` gives all of it back, and the error types of Go are tags with their numbers as metadata.
- **`image`, `image/color`, `image/color/palette`, `image/draw`** (step 41.4, with `image/internal/imageutil` for `DrawYCbCr`) and **`image/png`, `image/gif`, `image/jpeg`** (step 41.5). An image owns its pixels: the `New` functions take the allocator last, `Free` gives back the header and `Pix`, a literal owns nothing, and the image that `SubImage` returns shares its parent's pixels. A color is an interface, so a color that `At` or `Convert` gives is a block that `color.Free` gives back. The three codecs register themselves with `image.RegisterFormat`; the bytes that `png.Encode`, `gif.Encode`, `gif.EncodeAll` and `jpeg.Encode` write are, byte for byte, what Go 1.27.3 writes (compared on 14 kinds of image at 4 levels for PNG, 16 files for GIF, and 6 qualities of one picture and 7 synthetic images at 2 qualities for JPEG), and the files that Go wrote decode to the pixels that Go decodes. A decoder hands out an image that owns its pixels (and, for a palette image, its palette on request: `OwnPalette`), and `image.FreeConfig` gives back what `DecodeConfig` made.
- **`os/signal`** (step 41.6). `Notify`, `Stop`, `Reset`, `Ignore` and `Ignored` over a `*sync.Chan[os.Signal]` that is sent to without waiting (a full channel drops the signal), `NotifyCancel` in the place of `NotifyContext` (a `*Stopper` whose token a signal cancels), and the 35 numbers of the signals of Linux as constants of `os` (`os.SIGHUP`, `os.SIGUSR1`, ...). The handler that the system calls does only what is async-signal-safe (an atomic bit and one `write` to an `eventfd`); a thread of the library, started by the first wanted signal and ended and joined by the last `Stop`, `Reset` or `Ignore`, hands the signals on.
- **`net/http/cookiejar`** (step 41.7). `Jar`, `New`, `Options` and `PublicSuffixList`, with the rules of RFC 6265 as Go has them and the Punycode of RFC 3492; `*Jar` is the `http.CookieJar` of `net/http` and is safe for several threads. A jar owns its entries (`Jar.Free`), and `Cookies(u, a)` returns one block of `a`. `golang.org/x/net/publicsuffix` is not ported: a program that wants public suffixes gives its own `PublicSuffixList`.
- **HTTP/2** (step 41.8). Client and server, RFC 9113 with the priorities of RFC 9218, wired into `net/http` as Go does it: the server offers `h2` and `http/1.1` in the handshake and hands a connection that chose `h2` to the HTTP/2 server, the transport goes to the HTTP/2 pool when the handshake chose `h2` (`Response.Proto` is `HTTP/2.0`), and `Protocols`, `ForceAttemptHTTP2` and `TLSNextProto["h2"]` are Go's. New packages: `net/http/httptrace` (a trace is the field `Request.Trace`), `internal/hpack`, `net/http/internal/httpsfv`, `net/http/internal/httpcommon` and `net/http/internal/http2`. `httptest.Server.EnableHTTP2` makes a TLS server that speaks `h2` only. One thread serves each side of a connection and each running handler (at most `MaxConcurrentStreams`); a request and its body are good until the handler returns.
- **`os`** (step 41.10). `os.Root`, with all of its 26 names (`OpenRoot`, `OpenInRoot` and the methods), `Root.FS()`, Go's `RemoveAll` of any depth (it goes down with `openat` one name at a time, so the length of a path does not count) and the walk of `Getwd` through `..` for a path that the system refuses. A name that leaves a root fails with the tag `PathEscapes`. The layer of the runtime has the eleven calls that take a directory first (`Openat`, `Mkdirat`, `Unlinkat`, `Renameat`, `Fstatat`, `Readlinkat`, `Symlinkat`, `Linkat`, `Fchmodat`, `Fchownat`, `Utimensat`).
- **`thread.Pool`** (step 41.11, Varemara's own: Go has none). `NewPool(threads, a)` starts a fixed number of threads, `Go(f)` gives them a function (with the allocator, the tree and the cancel token of the caller), `Wait()` waits and hands over the first error, and `Close()` waits, ends and joins the threads and frees the pool.
- **Vectors where they are measured faster** (SPEC §17.4, `docs/SIMD.md`). `encoding/xml` has five searches in `internal/bytescan` (the text and the names of the decoder, the escaping of the encoder); `image` and `image/draw` have the scan of `Opaque` and the rows of the fast paths of `Draw` and `DrawYCbCr`; `image/png`, `image/gif` and `image/jpeg` have the filters and rows of PNG, the check of the indexes of a GIF frame, and the transforms and rows of JPEG; `net/http/cookiejar` has `encode`; `http2`, `httpsfv` and `httpcommon` have a few checks of bytes; and the escapers of `text/template` and `html/template` skip the plain runs of their text 16 bytes at a time (14 searches in `internal/bytescan`, chosen by the table that an escaper reads; added by the review of M41, QUESTIONS 467: 2.5 to over 1000 times as fast for a clean text of 64 bytes and more, and the same output as Go's for every input). Each keeps Go's loop as `...Generic`, the two are compared by a test, and versions that were measured and were not faster were deleted with the numbers (`docs/QUESTIONS.md` 410, 417, 422, 426, 467). Nine functions that stay are below 1.0 with one of the three backends at some size, because the dispatch cannot choose by C compiler; each is named with its reason in `docs/SIMD.md`, "Kept rows below 1.0 (milestone 41)", and a test fails for a new one (QUESTIONS 465 and 466).
- **The guides** have a section for each of the new packages (`docs/GUIDE.md`, section 13, and the rules M11 to M17 and T5 of `docs/AI_GUIDE.md`) with programs that the tests compile and run.

**What is not there**

- **`text/template`**: `range` over a channel or over a function (`reflect` has neither); `ExecError` (it is the tag `Exec`); the tests of Go that need `recover`.
- **`html/template`**: the 9 examples of Go (the guides have a compiled block instead), the tests of Go that need `recover`, and no AVX2 version of the vector searches of the escapers of either package (QUESTIONS 467); `decodeCSS`, `stripTags`, `htmlNameFilter` and the transition functions have no vector version, since none of their inputs is long (`docs/SIMD.md`).
- **`encoding/xml`**: the depth of `Unmarshal` is 200, not Go's 10000, and `Marshal` fails with the tag `Depth` for values that are nested more than 500 deep, where Go has no limit (QUESTIONS 399 and 457); the row of Go's tests with a `chan bool`; a fuzz test needs a `testing` that has none.
- **`image`**: no version with AVX2 in any of the packages, and no vector search of a palette (`drawPaletted`).
- **`image/png`, `image/gif`, `image/jpeg`**: no vector version of the expanding of 1, 2 and 4 bits of PNG, of the palette loops of GIF or of the Huffman steps of JPEG; the fuzz tests of Go are tests over seeds; a frame of 65536 pixels or more of a valid GIF costs the copies of the doublings of its buffer, which Go does not.
- **`os/signal`**: the layers for Android (step 35.3) and for arm64 (step 36.9), the safety profile (step 31.8, which lists the thread of the package), and a test of the handler under a signal that arrives on a thread that the program did not start (C code).
- **HTTP/2**: h2c in both directions (`Protocols.UnencryptedHTTP2` does nothing), HTTP/3, `GODEBUG`, `gotrack`, `ConfigureServer` and `ConfigureTransports` of `golang.org/x/net`, the DNS and dial hooks of `httptrace`, `golang.org/x/net/idna` (the `ToASCII` that was there is used), and the 48 tests that need `testing/synctest` (they run in another form or are left out: `PORT.md` of `net/http/internal/http2`). 116 tests of `net/http` that go through `httptest` run in three modes (HTTP/1, HTTP/1 over TLS, HTTP/2), the others in one.
- **`os`**: 17 `TestRootMulti...` tests, `TestRootNoLstat`, `TestRootRaceRenameDir` and `TestRemoveAllNoFcntl` of Go.
- **The thread sanitizer of gcc**: its library (`libtsan`) is not installed on the machine that built this release, so the packages that start threads (the pool, `os/signal`, the jar, HTTP/2, the templates, `encoding/xml`, `image/png`) are run under the thread sanitizer of clang only. Each of them is also run natively, natively with the C library, with gcc and clang plain, sanitized (address, leak, undefined behaviour) and optimized.
- **Other systems**: nothing here is tested on a system but Linux on x86-64. Android runs these packages with every other in step 35.6.

**What it costs**

- A program that imports `net/http` is about 1.1 MB larger, because the compiler links by reachability and `Server.Serve` and `Transport.RoundTrip` reach the code of HTTP/2 (QUESTIONS 444): `examples/http` is 4,935,952 bytes with the compiler of 0.7.0 and 6,044,856 with this one natively (+22.5%), and 4,105,712 and 5,171,072 with `-cc gcc -release` (+25.9%). A program that does not import `net/http` does not grow for it.
- A program that reads directories (`os.ReadDir`) is 184 bytes larger (`testdata/run/21.12-x509`: 2,652,464 and 2,652,648), for the case of `File.ReadDir` that a `Root` needs (QUESTIONS 451).
- A program that links `os.File` is **not the same to the byte** as with 0.7.0, though it is not larger: what moves is source line numbers. The errors of a function carry a place record in the read-only data, `{ptr "std/os/file.vare", len 16, line}`, and step 41.10 added 7 lines at `std/os/file.vare:71-85`, so the records of the lines after them say 7 more. Measured natively, `-no-cache`, with the compiler of 0.7.0 and with this one (`cmp -l`): `println(42)` is identical (30,584); `fmt.Println(42)` differs in 7 bytes (335,816 both: the lines 102, 281, 284, 286, 307, 310 and 315 of `file.vare` are 109, 288, 291, 293, 314, 317 and 322); `testdata/run/23.1-slog` in 7 (861,976 both); `testdata/run/20.9-mime` in 47 (932,088 both: 46 words of `file.vare`, each 7 more, and one of `std/os/path.vare`, 1 less, since the step took the import of `strings` out of it). Nothing else of these three differs.
- A program that imports `text/template` carries what `reflect` carries: about 1.9 MB natively for a small one (`fmt.Println(42)`: 0.34 MB); with `html/template` about 2.6 MB, with `encoding/xml` about 2 MB, with `image` about 0.6 MB.
- A program that imports none of the new packages, does not read a directory and does not link `os.File` is as it was in 0.7.0, to the byte; one that links `os.File` differs only in the line numbers above. The measure of the six reference programs is in the entries of steps 41.9 and 41.10 of `docs/IMPLEMENTED.md` and in QUESTIONS 451.

**What changes**

- **`os.RemoveAll`** (step 41.10) has its own tags: `Invalid` (a path that ends in `.`, a zero byte), `Exist`, `Permission` and `Failed`, with the metadata `op` (Go's `unlinkat`, `openfdat`, `readdirnames`), `path` and `errno`. The tags of `Remove`, `OpenFile`, `Lstat` and `File.ReadDir` that step 11.15 passed on are no longer passed on, so a program that matched on one of them for a failure of `RemoveAll` sees another tag, and the tag sets that `varemara cant` lists for it change. `RemoveAll("x/y/..")` does what Go's does (it empties `x` and fails with `Exist`) where step 11.15 removed `x`. `Getwd` keeps no cache of its answer.
- **`image.RegisterFormat`** is not Go's (steps 41.4 and 41.5): the function of a format that reads a configuration takes the allocator, `func(io.Reader, mem.Allocator) Config cant`, and the functions of a format are `cant`, with the tags of their decoder. The formats are an append-only list of blocks, one for each registration, added under a mutex and read without a lock; nothing is replaced, so nothing is kept reachable behind it (QUESTIONS 412, and the review of M41). The package is new in 0.8, so no program of 0.7.0 is changed by this.
- **A `Root` owns a copy of its name** (QUESTIONS 446): `Close` frees it and `Name` is `""` afterwards (Go: safe to call), and a file that a `Root` opens has the name that the program gave, not Go's joined name.
- **The pool's threads** grow `Started` and `Joined` on the trees of the callers of `NewPool` and `Close`: a program that counts the leaves of a tree sees `2 * threads` more.
- **A signal that nobody asked for** has the system's action (`SIGUSR1` ends the program, where Go ignores it).
- **The owned memory of the new packages** follows the rules of the library (an allocator last, `Free`, the result is new memory): an image, a color from `At`, a token of `encoding/xml`, a template set, a jar and a `Root` each have the `Free` that the guides show, and the tests of every package run under the tracking allocator and the leak check of the sanitizers.
- **The builtins of `text/template` and `html/template` return errors where they ended the program** (the review of M41). A page with `{{index .Items 0}}` over an empty list stopped the program, where Go's `safeCall` turns the panic of `reflect` into the error of `Execute`. Each of these is now an error of the tag `Failed` (reported as `Exec`) with Go's text, found before the call: `index` at or past the length of a slice, an array, a string or a dynamic array; `slice` and `Slice3` of an array that has no address; `len` of nil; a call of a nil function; `eq` and `ne` that reach a slice, a map or a function inside an interface, an array or a struct; `index` of a map with a key that cannot be hashed; a method with a value receiver that is called through a nil pointer. `range` over a `uint64` above `MaxInt64` ran no iteration and runs now.
- **A template that a new one replaces is empty, and its memory is given back** (QUESTIONS 464). `t.New(name)` for a name that exists and then `Parse`, a second `Parse`, a `{{define}}` that is defined again and `AddParseTree` grew the set for ever (20,000 replacements: 30.8 MB for `text/template`, 692.8 MB for `html/template`, until `Free` of the set); they now cost about 100 and 150 bytes each. **This differs from Go**, where the old template still runs its old tree for whoever holds it: here `Execute` of the replaced template fails (`"page" is an incomplete or empty template` in text, the tag `Incomplete` in html), its `Tree` is nil, and a `*parse.Tree` taken from it is not used after the replacement. An execution that is running when the template is replaced finishes with the old tree, and the memory is given back at the next change or at `Free`. A program that reloads templates builds a new set for each reload and frees the old one.
- **`Template.Free` is called exactly once** for a set. `Free` of a second copy of the pointer that `New` or `Clone` returned reads memory that the first one destroyed; the guard that seemed to protect a second call worked only for a variable of the program and hid the mistake, and is gone (a nil template and a variable that was never used may be freed as often as wanted). It is in the doc comments and both `PORT.md` files; no program that follows the contract changes.
- **A failed `xml.Unmarshal` leaves nothing that `Free` cannot reach.** The element of a slice that failed (a bad entity, a byte that is not UTF-8, a mismatched end tag) kept what it had stored past the length of the slice, so a large document that failed leaked its size; it is given back and made zero, and so are the strings of a `Name` or an `Attr` that a document stores twice. What a failed call leaves and what `Free` gives back is the contract in `PORT.md` and the doc comment (QUESTIONS 458). **`xml.Marshal`, `MarshalIndent`, `Encode` and `EncodeElement` fail with the tag `Depth`** for values that are nested more than 500 deep (a chain of pointers, a slice of structs, a `MarshalXML` that encodes its child); a value 5000 deep ended the program with a segmentation fault (QUESTIONS 457).
- **`httpcommon.EncodeHeaders`** (used by the HTTP/2 client) used the request URI after it freed it; it frees it at the end.
- **`thread.Pool.Go`** clones the function that it is given and no more: a function literal that the task makes and that uses only variables of the function around the task reads the originals, on the thread of the pool, which is a data race when that function goes on and changes them. The doc comment, SPEC §12.1, the guide and rule T5 say so, with the way that cures it (copy what the literal needs into a variable of the task) (QUESTIONS 459).
- **`varemara version` prints `0.8.0`.**

**Known limits**

- A template that nests control structures or parentheses more than 1000 deep, or invokes itself more than 3000 levels deep, is an error and not a crash (the stack of a thread is 8 MB).
- `Funcs` copies each function into the arena of the template, so a closure over variables must be cloned by the program (QUESTIONS 377).
- `os.Root`: a descriptor stays open for each level that `RemoveAll` is in, so a tree is as deep as `RLIMIT_NOFILE` allows; `Fchmodat` without following a link on a kernel before 6.6 needs `/proc`; the test that swaps a link while a call runs is a race and cannot prove that no escape exists, so the check is the port of Go's algorithm and the tests of each of its branches.
- `thread.Pool`: a task that panics ends the program, a task that waits for its own pool can wait for ever, `Go` after `Close` is a certain panic only while the pool is being closed, and the list of tasks has no limit (QUESTIONS 454).
- HTTP/2: a wait with a cancel token wakes every 25 ms (a token cannot wake a futex). A run of the tests of `net/http` with gcc hung once for 25 minutes under a load average above 40, and its cause was not found; it was not seen again.
- `text/template` and `html/template`: a method of the data that dereferences a nil pointer in its own code (`{{.A.B.Dep}}` where `Dep` reads a field of a nil `*A`, or a value method promoted through an embedded pointer that is nil) still ends the program with a fault of the memory, where Go's `safeCall` makes it an error (QUESTIONS 456, SPEC P14).
- `encoding/xml`: a type that embeds a pointer to its own type (`type T struct{ *T }`) overflows the stack in `Marshal` and `Unmarshal`, as it does in Go, but as a segmentation fault; a value that is unmarshaled into must hold zero or memory of the allocator (QUESTIONS 458).
- A run of the tests of `net/http` with gcc has hung once, under load, for 25 minutes; the review read the code that waits, found one wait without a limit in a helper of the tests (fixed) and could not make it happen again (QUESTIONS 461 and 463).
- The review of the milestone is `docs/IMPLEMENTED.md`, "M41 review"; its open items are there.

## 0.7.0 (2026-12-14)

Reflection, SPEC §24.6: the package `reflect` (types, values that read, set and make, and calling a function or a method by its name), the descriptions of types that it reads, and `testing/quick` over it. A program of 0.6.5 builds and runs as before, and a program that does not import `reflect` is as big as it was, to the byte but for the name of an interface type that has a method that is not exported (measured below); the changes that a program of 0.6.5 can see are the first three under "What changes".

**What is new**

- **What a program carries for `reflect`** (step 40.1, SPEC §21). A program that reaches the functions of `reflect` that read a description has, for every type that has a shape, the package and the name of the type, its methods (name and type as a function with the receiver first; an interface has all of them, the ones that are not exported with their package), the tag in full and the package of each field of a struct, the parameters and results of a function type with the flags variadic and `cant`, and the flags comparable, vector and mask. One that also asks for a method by its name or calls one keeps the function of every exported method of every type that it puts into an interface, as Go's linker does. Any other program has not a byte of it: the descriptions of its types are written as they were.
- **`reflect.Type`** (step 40.2). `TypeOf`, `TypeFor`, `PointerTo`, the interface `Type` with its methods (`Kind`, `Name`, `PkgPath`, `Size`, `Elem`, `Key`, `Len`, `Field`, `FieldByName`, `FieldByIndex`, `FieldByNameFunc`, `Method`, `MethodByName`, `NumMethod`, `In`, `Out`, `IsVariadic`, `Implements`, `AssignableTo`, `ConvertibleTo`, `Comparable`, `Overflow*`, ...), `Kind` with Go's numbers, `Method`, `StructField`, `StructTag` with `Get` and `Lookup`, and `VisibleFields`. Two types are equal when they are the same description, so a `Type` is a key of a map. A type that Go does not have has a kind behind Go's: `Dynamic` (`[dynamic]T`), `CantFunc` (a function type with `cant`), `Vector`, `Mask`, `Error`, `Tag`, `Route` and `Place`. `Implements`, `AssignableTo` and `ConvertibleTo` follow the rules of the language, not Go's: a method that cannot fail stands for a method of an interface that can (§6), and a string does not convert to `[]byte` nor a number to a string (§5). 20 of Go's tests of types are ported.
- **`reflect.Value`, reading** (step 40.3). `ValueOf` and the methods that read: the kind and the numbers, strings and bools, `Field`, `Index`, `Len`, `Cap`, `Elem`, `Interface`, `IsNil`, `IsZero`, `Equal`, `Comparable`, `TypeAssert`, and the entries of a map (`MapIndex`, `MapKeys`, `MapRange`, in the order in which the keys were added, P16). A `Value` is a view of a value and owns nothing. A wrong use is a panic with Go's text; it ends the program, there is no `recover`. `Interface(a)` of a value that is no pointer is a copy from the allocator, which `reflect.FreeInterface` gives back; `MapKeys(a)` makes its slice.
- **`reflect.Value`, setting and making** (step 40.4). When a value can be set is Go's rule, and so are `Set` and its relatives, `SetMapIndex` (a map grows through the allocator that it holds), `Clear`, `Grow`, `Addr`, `Slice`, `Slice3`, `Convert`, `Copy`, `New`, `NewAt`, `Zero`, `MakeSlice`, `MakeMap`, `Append`, `AppendSlice`, `DeepEqual` and `Swapper`. Each function that makes memory takes the allocator last and says "Allocates" (`Append` takes `context.allocator`, and `AppendIn` takes one first, as every function with `...` does, §17.1); a made `Value` owns its block, and `reflect.Free` and `reflect.FreeData` give it back, `free` the function that `Swapper` returns. `Convert` has the conversions of the language.
- **Calling by name** (step 40.5). `Value.Call` and `CallSlice` (`(in []Value, a mem.Allocator = context.allocator) []Value cant`), `Method`, `MethodByName`, `NumMethod`, and `Method.Func` of a `Type`. The arguments are checked and converted as Go does, and a wrong call is a panic with Go's text. The results are new memory (`reflect.FreeResults` gives them back), the context of the caller is the context of the callee, and the error of a function that can fail is the error of `Call`, untouched, with its route. Natively the call is made by one piece of assembly (`std/runtime/call_amd64.s`: reentrant, thread safe, aligned stack, no red zone, callee-saved registers kept); through C, by one small function for each signature that the program may call. At most 65536 words of arguments (`runtime.CallMaxWords`), and a call with more is a panic.
- **`testing/quick`** (step 40.6). Go's package: `Check`, `CheckEqual`, `Value`, `Config` and `Generator`, with the ranges of Go's values (the whole range of every number, strings of up to 49 code points, slices and maps of up to 49 entries, pointers that are sometimes nil, a size that goes down so that a recursive type ends). The values are memory of an allocator that the caller gives (`Value(t, rand, a)`, `Generate(rand, size, a)`); `Check` and `CheckEqual` make those of an iteration in an arena and reset it before the next, so nothing is left. The three error types of Go are tags with their numbers and texts as metadata: `Check.SetupError`, `Check.CheckError` (`count`, `in`), `CheckEqual.SetupError` and `CheckEqual.CheckEqualError` (`count`, `in`, `out1`, `out2`; the values are text as `%#v` writes them). Go's 8 tests are ported, and 11 more are added. The tests of `reflect` that Go draws arguments for with this package (`TestReflectCallABI`) use it.
- **`fmt` and `encoding/json` stay on the descriptions of the compiler**, as they were: they do not import `reflect` and are not rewritten over it. A `fmt.Println` of a `reflect.Value` prints `v.String()`, `<int Value>`, where Go prints the value that it holds: write `v.Interface()`.
- **The guides** have a section on when not to reach for `reflect` (`docs/GUIDE.md`, section 13, and rule M10 of `docs/AI_GUIDE.md`), with programs that the tests compile and run.

**What `reflect` does not do**

`ArrayOf`, `ChanOf`, `FuncOf`, `MapOf`, `SliceOf`, `StructOf` and `MakeFunc` are not there and never will be: a program cannot make a type or a function while it runs (that needs a compiler inside it). Neither is anything for channels (a channel is a type of the package `sync`), the iterators of Go 1.23 (`Type.Methods`, `Value.Seq`, ...: the language has no functions as iterators), `ValueError` (a panic is a string), and `fmt`'s knowledge of a `Value`. `PORT.md` of the package has every name with its reason, and the tests of Go that it leaves out. The limits that a program can run into:

- A pointer to a type exists as a description only in a program that reaches `PointerTo`, `Addr`, `New` or `NewAt`; a pointer to a pointer to a pointer never, and neither does the type of a method (`Method.Type`, with the receiver first, or the type of `Value.Method`): `New` of a pointer to a pointer and `PointerTo` or `New` of the type of a method are a panic that says so. `testing/quick.Value` of a type that is a pointer to a pointer gives `ok == false`.
- A method value (`v.Method(i)`, `MethodByName`) can be called and its type read, but has no `Interface()`: there is no closure to make while the program runs.
- `TypeAssert` and `Set` into an interface type that has methods find the `Itab` of the pair only for a type that the program holds (puts into an interface, or that such a type is made of, or that is a parameter or a result of a function type that it holds); a type that implements an interface and is none of those gives `false` where Go gives true.
- `Interface()` of a value that is no pointer, and `Set` into an interface variable, hold the address of a value (§5.1): the value must live as long as the interface is used.
- `type Loop *Loop` builds natively and does not build through C (QUESTIONS 344); not new in 0.7, found by `TestDeepEqual`.
- Natively the call is written for x86-64, the one processor that the native backend has; the other processors get their piece with their targets (arm64 in step 36.9, RISC-V in 47.4, a Mac in 51.4). Through C every target has it.

**What it costs**

A program that does not import `reflect` is **what it was in 0.6.5, to the byte, but for the name of an interface type that has a method that is not exported** (the third change below): `println(42)` 30,584 bytes, `fmt.Println(42)` 335,816, `testdata/run/23.1-slog` 861,976, `20.9-mime` 932,088, `21.12-x509` 2,652,464, `examples/http` 4,935,952 (native executables, compared with `cmp`); of the 499 programs of `testdata/run` that were built natively with the compiler of 0.6.5 and with this one, one differs, `38.2-promoted` (632 bytes: the name `interface { lib.hidden() int }` in the data of the program moves the rest), and six differ from one build to the next with either compiler (`12.1-clib`, `12.1-include`, `12.1-link`, `17.2-callback`, `20.2-layout`, `3.4-extern`: they link C, whose output has the names of temporary files). The time and the memory of the build of such a program are the same. A program that does import `reflect` carries what it reads. Measured natively, `-no-cache`, with this version:

| program | without `reflect` | with `reflect` |
|---|---|---|
| a program with `fmt.Println`, a struct with methods and an interface (`testdata/descriptions/size-plain`) | 336,920 | 536,872 when it asks for the type of a value (+59%), 663,224 when it also calls a method by its name (+97%) |
| `testdata/run/23.1-slog` | 861,976 | 1,166,392 (+35%) |
| `testdata/run/20.9-mime` | 932,088 | 1,190,392 (+28%) |
| `testdata/run/21.12-x509` | 2,652,464 | 3,042,680 (+15%) |
| `examples/http` | 4,935,952 | 5,889,992 (+19%) |

The last four have a variable `reflect.TypeOf(0)` added to them: most of the cost is the descriptions and the methods of what the program puts into an interface, and the code of `reflect` that it reaches. (The first version of 0.7.0 was +85% and +124% for the first two and +25% to +64% for the others; the review of the milestone took the description of the pointer to every type out of a program that does not ask for a pointer, and the one of the pointer to the type of a method out of every program, and wrote the type of a method once and not twice, QUESTIONS 368.) A program that calls `PointerTo`, `Addr`, `New` or `NewAt` also holds the description of a pointer to each type that is no method's, and of a pointer to each pointer type. A program that calls by name keeps every exported method of the types in its interfaces and what they reach. Building such a program takes about the same time and a little more memory (`examples/http`, a build without the cache: 1.4 s and 352 MB without `reflect`, 1.5 s and 383 MB with it; the machine's noise is of the order of a second).

The cost of a program of many types grows with the number of types and methods, not with its square (the first version of 0.7.0 looked through all the descriptions to find one): a program of 800 structs with 9 methods each that puts a pointer to each into an interface and asks for one `reflect.TypeOf` builds in 1.6 s and 339 MB (20 s and 484 MB before the review; 1.0 s and 193 MB without `reflect`), and its executable is 14.4 MB (22.6 MB before; 2.2 MB without). One of 1500 that also calls `MethodByName` and `reflect.New` builds in 3.3 s and 660 MB (205 s and 831 MB before; 2.0 s and 316 MB without `reflect`) and is 30.2 MB (56.5 MB before; 3.4 MB without). The table is in the entry of the review in `docs/IMPLEMENTED.md`.

**What changes**

- **The checker accepts calls that it refused** (step 40.4). A call that writes a type argument that is an interface (`same[any](t, vv, vv)`) now checks each argument against the instance, as Go does, where the checker laid the type of every argument over the parameter and refused `type W of vv does not match any, which T of same is already`. No program that built before builds differently; a program that was refused for this reason builds now. The same calls with a type argument that is not an interface give the diagnostics they gave (`testdata/errors/6.2-generics.vare` is unchanged), and `testdata/errors/40.4-explicit-type-argument.vare` has the three that stay refused.
- **The names of `runtime` that `reflect` reads are for the standard library** (steps 40.1 to 40.5). `Refl`, `ReflMethod`, `ReflField`, `ReflFunc`, `ReflOf`, `MethodFunc`, `PtrOf`, `AnyOf`, `ItabOf`, `MapGet`, `MapDelete`, `MapClear`, `MapCurrent`, `CallFrame`, `CallFunc`, `CallError`, `CallInt`, `CallFloat` and `CallMaxWords` are new, and in any other package each is the diagnostic `runtime.X is for the standard library: a program has no reflection (SPEC §5.1)`: the program that used them did not build before either (the names did not exist). SPEC §21 has the new fields of the descriptions.
- **New tags.** `reflect.Value.FieldByIndexErr` fails with `NilEmbedded` (metadata `typ`); `Value.Call` and `CallSlice` have a bare `cant` that passes on the error of the function that they call; `testing/quick` has the four above. No function of 0.6.5 has a new tag, so no `cant.lock` of a program and no `varemara cant` tree of it changes, unless the program calls the new packages.
- **The name of an interface type that has a method that is not exported is Go's** (step 40.2; the review of the milestone found that the notes of 0.7.0 said otherwise). `fmt.Printf("%T", p)`, the text of a failed assertion and `reflect.Type.String` write the package before such a method, as Go does: `*interface { main.hidden() int }`, where 0.6.5 wrote `*interface { hidden() int }`, also in a program that does not import `reflect` (the name of a type is one text in a program: QUESTIONS 369). A program of 0.6.5 that printed such a name prints Go's text now (no program of the repository does), and the executable of one that has such a type in an interface differs by the name; `testdata/run/40.R-unexported-interface-name` has the text.
- **Apart from that name, no program of 0.6.5 changes what it prints, builds, allocates or returns**, and none changes its route or the tags that `varemara cant` lists for it. The tests of the library that the milestone ported (`reflect`, `testing/quick`) are new packages, and the other packages are as they were: the only file of an existing package that the milestone touched is `std/runtime`, which gains the names above and `call_amd64.s`, in programs that reach them.
- **A program that imports `reflect` has more descriptions than one that does not**, so the checks that are about the size of an executable (a test that pins a size) see the numbers above.
- **`varemara version` prints `0.7.0`.**

## 0.6.5 (2026-12-14)

Complex numbers, SPEC §24.5: the types `complex64` and `complex128`, the literal that ends in `i`, the built-in functions `complex`, `real` and `imag`, the operators that Go gives them, and in the library `math/cmplx`, `strconv.ParseComplex` and `FormatComplex`, and complex numbers in `fmt`. A program of 0.6.4 builds and runs as before: no program of 0.6.4 could use the new names (see "What changes" for the one case where a name of a program meets one of them), and what a program of 0.6.4 printed, parsed or encoded is the same.

**What is new**

- **The types, the literals and the built-in functions** (step 39.1). `complex64` (size 8, alignment 4) and `complex128` (size 16, alignment 8) are types of the universe, and `complex`, `real` and `imag` are functions of it, with Go's rules: `complex(f32, f32)` is a `complex64`, `complex(f64, f64)` a `complex128`, an untyped constant gives an untyped complex constant, `real(1 + 2i)` is an untyped float constant. A literal that ends in `i` is an imaginary literal (`1i`, `2.5i`, `0x1p-2i`, `1e3i`, `0b101i`, `0o17i`; a leading 0 without a prefix is decimal, so `0123i` is `123i`, and `0b102i` is a mistake). Constants are exact, and a complex constant fits a real type when its imaginary part is 0 (`var i int = 2 + 0i`, `float64(1 + 0i)`). `+ - * /` and unary `+ -` work on two values of one type, with `++`, `--` and the assignment forms, and `==` and `!=`; `% & | ^ &^ << >> ! && ||` do not. There is no order: `<`, `<=`, `>`, `>=`, `min` and `max` of complex numbers are a diagnostic (`complex numbers have no order; compare their parts with real and imag`). A conversion goes from one complex type to the other only; a conversion to or from a float or an integer is a diagnostic that says `use real(z) or imag(z)` or `use complex(f, 0)`. A division of a constant by a constant zero is `division by zero`, as in Go; a division whose dividend is a variable (`z / 0`) is worked out when the program runs, as is one by a variable that is zero, and gives infinities and NaN, with no panic. The imaginary literal is in the Go front end only: `std/vare/...` (M42 to M45) does not exist yet and must carry it (question 310).
- **Complex numbers run, with both backends and every variant** (step 39.2). In the lowered form a complex number is a struct of two floats, the real part first, so no backend has a new kind of value: it is stored, passed, returned, copied, compared, put in an interface and sent over a channel as a struct is. The bits are Go's: a `complex64` is multiplied in `float64` and narrowed, and divided as a `complex128` (`runtime.complex128div`, ported from Go's `runtime/complex.go`) and narrowed; `+`, `-` and negation work in the size of the type; a product and a sum are never fused (SPEC §7.1). `==` is the two part comparisons, a map key hashes its two parts (the two zeros are one key, a NaN is never found), a complex number is the new kinds 29 (`KindComplex64`) and 30 (`KindComplex128`) of the descriptions of types (SPEC §21; none of the 28 that exist changed number) and has no shape, `print` and `println` write `(1+2i)` as Go's runtime does, and a function of C (`//vare:extern`, `//vare:export`) takes no complex number. The golden output of `testdata/run/39.2-complex-*` is what the same programs print in Go (`internal/complexcompat`).
- **`math/cmplx`** (step 39.3). Go's package, all 26 functions, with Go's files to the letter (`internal/mathcompat` compares them) and Go's 24 tests ported; the program `testdata/run/39.3-cmplx-bits` hashes the bits of every result for 3,841 numbers and prints what the same program prints in Go built without the assembly that Go has for `Exp` and `Log`, with the native backend and with gcc and clang, plain, sanitized and optimized. No function takes memory.
- **`strconv.ParseComplex` and `FormatComplex`** (step 39.3), ported from `internal/strconv`'s `atoc.go` and `ctoa.go` with their tests. `ParseComplex(s, bitSize)` fails with the tags `Syntax` and `Range`, as `ParseFloat` does, with the metadata `fn` and `num`; Go returns a number with `ErrRange` and a function that fails returns none here, so the two parts of the number out of range are the metadata `real` and `imag`, floats (`err.Float("real")`). `FormatComplex(c, fmt, prec, bitSize, a)` takes the allocator as its last parameter, as `FormatFloat` does, and a `bitSize` that is neither 64 nor 128 panics, as in Go. `internal/strconv` has `ParseComplex`, `FormatComplex` and `AppendComplex`.
- **`fmt` prints and scans complex numbers** (step 39.3). Every verb of a float (`%v %b %e %E %f %F %g %G %x %X`) with width, precision and the flags, as `(r+ji)`, for `complex64` and `complex128`, in a slice, a struct, a map (the keys of a map are sorted by real part, then imaginary part, by `internal/fmtsort`) or an interface, and a verb that a complex number has not is `%!d(complex128=(1+1i))`. `Sscan`, `Sscanf`, `Sscanln` and the rest read `(N+Ni)` into a `*complex64`, `*complex128` and a pointer to a type made of one, as Go's do, with the verbs `%v %b %e %E %f %F %g %G`; a text that is no complex number fails with the new tag `BadComplex` (Go's `syntax error scanning complex number`) of `Fscan`, `Fscanln` and `Fscanf`. The 91 rows of `fmtTests` and the rows of the scan tests that Go has for complex numbers are ported, and the programs `testdata/run/39.3-complex-fmt` (409 lines) and `39.3-complex-parse` (302 lines) print what the same programs print in Go.
- **`encoding/json` has no form for a complex number, as Go's has none** (step 39.3). `Marshal` and `Encoder.Encode` fail with `Unsupported`, Go's `UnsupportedTypeError`: the message is `json: unsupported type`, and the metadata `typeName` (`complex128`) and `field` say what Go's text `json: unsupported type: complex128` says; a map with a complex key is refused as a map with a key that is no string, integer or `TextMarshaler`; `omitempty` does not leave a complex number out (it is never empty), `omitzero` leaves a zero out, `-` skips the field, `,string` has no effect on it, and a nil pointer to one is `null`. `Unmarshal` into one is an `UnmarshalType` error with the value `number`, `string`, `array`, `object` or `bool`, as in Go, and the rest of the value is decoded.

**What changes**

- **Five names of the universe that a program may have used.** `complex`, `real`, `imag`, `complex64` and `complex128` are names of the universe now, as in Go. A program of 0.6.4 that declares one of them (a variable `real := 5`, a function `func imag()`, a type `complex128`) keeps its meaning: a declaration shadows the universe in its scope, as it does for `len` or `int` (a package that declares `real` at the top level has its own in every file of the package). A program that had *used* one of them without declaring it did not build before. `testdata/run/39.3-complex-*` and the tests of the library, which have local variables `real` and `imag` (`fmt`'s scan, `strconv`'s tests), build as before.
- **A number followed by an `i` is one token.** `1i`, `0x1p-2i` and `3e2i` were a number followed by a name (a syntax error) in 0.6.4: no valid program of 0.6.4 has one.
- **The tags of `fmt.Fscan`, `Fscanln` and `Fscanf` have one more, `BadComplex`.** A function of a program that passes the error of one of them on (`try`, a bare `cant`) has the tag in what `varemara cant` lists for it, and a file `cant.lock` that holds the list of such a function is out of date until `varemara cant -lock` writes it again (no file of the repository, not even `examples/service`, called them). A `switch` on the tags that has a case for each of them and a `default` is the same.
- **A struct that has a complex field has no JSON.** It could not be written in 0.6.4.
- **`internal/strconv` is loaded for a program that prints only a complex number**, as it is for a float (`print`, `println`), since the runtime asks it for the digits.
- **`varemara version` prints `0.6.5`.**

## 0.6.4 (2026-12-14)

Embedding, SPEC §24.3: a struct may hold a type without giving it a name, the fields and the methods of that type are the struct's, and the library has the embedded fields that Go's exported types have. A program of 0.6.3 builds and runs as before, with the changes below, except one that names in a route a method that the library no longer has of its own (the second item under "What changes" lists them); the ones that a program can see are that one and the last three.

**What is new**

- **Embedded fields** (step 38.1). A field written as a type `T` or a pointer `*T` to one (`pkg.T` and `T[A]` too, with a tag if it likes) has the name of the type, and the fields of an embedded struct are fields of the outer struct. A name is found at the nearest depth, through embedded pointers too; two fields of one depth with one name make `ambiguous selector x.f`. Go's rules say what may stand there (no pointer to a pointer, no pointer to an interface, no type parameter, no `unsafe.Pointer`). A literal names the embedded field (`Meter{Counter: Counter{n: 1}}`), never a promoted one. The layout is that of a field with a name, and `unsafe.Offsetof` of a promoted field is the sum along the path. An embedded pointer owns nothing: who frees what does not change. The checker reports an embedded type parameter where the generic type is used, since a generic type is checked in its instances (question 296).
- **Promoted methods and the interfaces they satisfy** (step 38.2). The methods of an embedded type are methods of the outer type, with Go's rules for values and pointers (the method set of `S` and of `*S` with `T` and `*T` embedded), and the method of the type itself or of a nearer depth hides the other. A call, a method value, a method expression (`S.m`, `(*S).m`) and `defer` work, and so does an interface: the compiler writes a small function that follows the fields and calls on, which is no step of a route, so the route of an error from a promoted method names the inner type (`Counter.Add`) and `varemara cant` draws it. A struct may embed an interface (a nil one is the panic of a nil interface); an interface that embeds interfaces has its test. A struct type without a name has promoted methods too. The methods of an embedded type that is no struct (a number, a slice) are promoted too (question 301).
- **Shapes, `fmt` and `encoding/json`** (step 38.3). The description of a struct says which fields are embedded (`FieldEmbedded`), and has a list of the fields that JSON sees, worked out by the compiler with Go's rules (`Shape.JSON`, SPEC §21). `fmt` prints an embedded field by the name of its type, as Go does, and hands the exported fields of an embedded field that is not exported to the methods that print, as reflect does. `encoding/json` writes and reads the fields of an embedded struct as fields of the outer one, with Go's rules for names that two structs have, for tags, for embedded pointers (the decoder makes a nil one, from its allocator) and for embedded types that are no struct; an embedded pointer to a struct that is not exported fails with `UnmarshalType` where Go saves its own error (question 303). 31 tests of Go's `encoding/json` and `fmt` for embedded fields are ported.
- **The library has its embedded fields back** (step 38.4). Where Go's exported type embeds another, so does the port: `bufio.ReadWriter` (`*Reader`, `*Writer`), `archive/zip` (`File` has `FileHeader`, `ReadCloser` has `*Reader`), `compress/gzip` (`Reader` and `Writer` have `Header`), `crypto/ecdsa` (`PublicKey` has `elliptic.Curve`, `PrivateKey` has `PublicKey`), `crypto/rsa` (`PrivateKey` has `PublicKey`), `net/textproto` (`Conn` has `Reader`, `Writer` and `Pipeline`) and `net/http/internal` (`FlushAfterChunkWriter` has `*bufio.Writer`). A program written for Go's API fits: `zr.Name`, `f.Mode()`, `priv.N`, `priv.Params()`, `conn.ReadLine()`. The forwarding methods that the ports had in place of the embedding are gone. The ports where the embedding is inside the package (`sort.reverse`, `io`'s `pipe` and `nopCloser`, `regexp`'s `onePassInst`, `compress/flate`, `fmt`, the test types of `encoding/hex` and `bytes`), or is of a type that is not exported and has no method that the outer type lacks (`net.TCPConn` and the other connections, `os.File`, `log/slog`'s handlers, `testing.T` and `B`, `poly1305.MAC`), stay as they were written.
- **`portcheck` knows promoted methods.** A method that Go's exported struct type has through an embedded field is a name of the type, `Type.Method`, and the port has it when its type has the method written out or embeds the same field whose type has it. The numbers of `std/README.md` for the seven packages above, and the names that `ecdsa` leaves out (the deprecated `Add`, `Double`, `IsOnCurve`, `ScalarBaseMult` and `ScalarMult` that Go's keys have through the embedded `elliptic.Curve`), follow from it.

**What changes**

- **A field without a name is no diagnostic.** Programs of 0.6.3 that had `embedded fields are not supported` as their expected diagnostic have none; a struct type that has an embedded field is a different type from the struct with the same field written with a name, as in Go.
- **A route names the method of the embedded type, not the forwarding method that the library had.** Before step 38.4 these types had methods of their own that called the method of the field, and the route of an error went through them (`read->ReadWriter.ReadByte->Reader.ReadByte->...`). The methods are gone and the ones of the field are promoted (SPEC §24.3, question 299), so the step of the outer type is gone from the route: `read->Reader.ReadByte->...`. The route text of an error changes, and a route that names the removed method is a diagnostic: `err.HasRoute(bufio.ReadWriter.ReadByte)` is `cannot use bufio.ReadWriter.ReadByte (value of type func(bufio.ReadWriter) byte cant EOF, NoProgress) as route value`, and `err.HasRoute(f->ReadWriter.ReadByte)` is `type ReadWriter has no method ReadByte`. A call such as `rw.ReadByte()` builds and runs as before. The types, with the methods that were steps of a route:
  - `bufio.ReadWriter` (20): `Peek`, `Discard`, `Read`, `ReadByte`, `UnreadByte`, `ReadRune`, `UnreadRune`, `ReadSlice`, `ReadLine`, `ReadBytes`, `ReadString` and `WriteTo` (now of `Reader`), `Flush`, `Available`, `AvailableBuffer`, `Write`, `WriteByte`, `WriteRune`, `WriteString` and `ReadFrom` (now of `Writer`).
  - `net/textproto.Conn` (17): `ReadLine`, `ReadLineBytes`, `ReadContinuedLine`, `ReadContinuedLineBytes`, `ReadCodeLine`, `ReadResponse`, `DotReader`, `ReadDotBytes`, `ReadDotLines` and `ReadMIMEHeader` (now of `Reader`), `PrintfLine` and `DotWriter` (of `Writer`), `Next`, `StartRequest`, `EndRequest`, `StartResponse` and `EndResponse` (of `Pipeline`).
  - `archive/zip.ReadCloser` (1): `Open` (now of `Reader`).
  - `net/http/internal.FlushAfterChunkWriter` (3): `Write`, `WriteString` and `Flush` (now of `*bufio.Writer`).
  - `crypto/rsa.PrivateKey` (1): `Size` (now of `PublicKey`).

  The rule for a program: name the method of the inner type in a route, `Reader.ReadByte` where it had `ReadWriter.ReadByte`, `Reader.ReadLine` where it had `Conn.ReadLine` of a `textproto.Conn`, `Pipeline.Next` for `Conn.Next`. `testdata/run/38.4-forwarding-routes` shows the route of an error from `rw.ReadByte()` and `testdata/errors/38.4-forwarding-routes.vare` the old name as a diagnostic. The routes of `net.TCPConn` and the other connections are not changed for this reason: their embedded type is not exported and they stay as written (question 307).
- **The library's types that embed are the same fields as before.** The embedded field has the name of its type, which the named field had: `rw.Reader`, `zr.Header`, `f.FileHeader`, `priv.PublicKey`, `conn.Reader` and `rc.Reader` still build and mean the same. What is new is that the inner fields and methods are found through the outer value.
- **`json.Marshal` and `Unmarshal` of a value of these types change**, as they do in Go, since JSON puts the fields of an embedded struct at the level of the outer one: `json.Marshal(&zip.File{...})` writes `{"Name":"x.txt",...}` where 0.6.3 wrote `{"FileHeader":{"Name":"x.txt",...}}`, and the same holds for the `PublicKey` of an `rsa.PrivateKey` and of an `ecdsa.PrivateKey` and for the `Header` of a `gzip.Reader` and a `gzip.Writer`. `fmt` with `%+v` is the same as before, since it prints an embedded field by the name of its type.
- **New names that a program may call by mistake.** `zip.ReadCloser` has `Free`, which is `Close` and ignores what `Close` reports (without it the `Free` of its embedded `*Reader` would give half of the memory back); a `net/http/internal.FlushAfterChunkWriter` has the `Free` of its `*bufio.Writer`, which gives that writer back and is not for a program to call. `bufio.ReadWriter` has none of `Size`, `Reset`, `Buffered` and `Free`, which its `Reader` and its `Writer` both have: call them on the field. `rsa.PrivateKey.Size` and `ecdsa.PublicKey.Params` are promoted, as in Go.
- **`encoding/binary.Read` goes into an embedded struct whose type is not exported**, as Go's does (a program of 0.6.3 got a panic). A field that is not exported and not such an embedded struct is a panic still (question 304).
- **`varemara version` prints `0.6.4`.**

## 0.6.3 (2026-12-14)

Small things of the language and of its tests: `min`, `max` and `clear`, functions `init`, test files of another package, and a file that locks what a function can't do. A program of 0.6.2 builds and runs as before, with the changes below (a name `init` that was a variable, a type or a constant is a diagnostic now).

**What is new**

- **`min`, `max` and `clear`** (SPEC §4.4). `min(a, b, ...)` and `max(a, b, ...)` take one or more values of one ordered type (integers, floats, strings), with Go's rules for constants and for types: constants give a constant, a constant next to a value takes its type, and `min(f())` spreads the results of a call. A NaN gives NaN, and of the two zeros `min` gives the negative one and `max` the positive. `clear(m)` empties a map and `clear(s)` zeroes the elements of a slice or of a dynamic array; it frees nothing, and the memory of a map stays with the map. An array, a pointer to one and every other type is a diagnostic. A function or a variable of your own with one of these names shadows the built-in, as in Go. Ported packages use the built-ins where Go's code does and the port had written an `if` or a loop; about 60 other places of `std` still do (question 281).
- **`func init()`** (SPEC §6, §8.1, §13.1). A package may have any number of functions `init`, in one file or several. They have no parameters, results, type parameters or `cant`; the program cannot call one or name it. Each package runs its `init` functions right after its own variables have their values: the files in the order of their names, the functions of a file from top to bottom, and the packages in the order of their imports, before `main`; a package imported only with `_` runs them too, and a freestanding program runs them in `vr_init()`. An error that a function called from `init` makes is handled there, and a panic in `init` ends the program with the route that begins with `init`; in a route literal `init` is a step. Before, a function with the name was a diagnostic.
- **Test files of another package** (SPEC §15, §26.9). A file that ends in `_test.vare` in the directory of the package `x` starts with `package x` or with `package x_test`. The files with `package x_test` are the outer test package: it imports `x` by its import path, sees what `x` exports, may import a package that imports `x`, and exists only in the program of `varemara test`. A test file with `package x` may export a name for it, as Go's `export_test.go` does. The tests of `x` run first, then those of the outer package, each in the order of the source, and the report, the leak check and the ledger are those of one program. `varemara test dir/...` counts a directory with outer test files alone as one with tests. A test file with a third name is `package y_test; expected package x or x_test`.
- **The tests that waited for it are where Go has them.** The 53 tests of `net/http` that were in `net/http/httptest`, the tests of `io/fs` and `os` that were in `testing/fstest`, `TestSort` of `cmp`, `TestMarshalHash` of `hash` (17 rows of Go's table) and the tests of `thread` (9 cases of the test of the language and `TestStartedAndJoined`, so `varemara test std/thread` has tests and every tag of the package is asked for by a route) are outer tests of their packages. The library has 4368 tests of the kind `func Test...`, 10 more than in 0.6.2, which are those of `thread`; no test is in two places. Nothing changes for a program.
- **The lock of `varemara cant`** (SPEC §15, §16.1, §26.10). A file `cant.lock` beside a package holds the tree of what each locked function can't do, as `varemara cant` draws it. `varemara cant -lock [dir] <Func>` writes the part of a function, `-lock -all [dir]` writes every part of the file again, and `varemara cant -check [dir]` compares the file with the program: for a tree that changed it prints the lines of the file behind `- ` and those of the program behind `+ `, and ends with 1; for a function that is gone, `cant.lock: no function F`. `varemara test` compares the file, when there is one, once every test has passed (not with `-run`, and not after a failed test); a difference is printed, then `FAIL`, and the exit code is 1. `-no-lock` turns it off. The tree is the one of `varemara cant`, which draws each function once, so a lock is as long as the call graph and has no `-limit`. `examples/service` has a `cant.lock` for `UserService.CreateUser`, and `docs/GUIDE.md` and `docs/AI_GUIDE.md` (rule R5 of section 5) say when to lock a function: for the failures that are a promise to the callers, and never to write the file again to make a test pass.

**What changes**

- **`init` is a name for functions only.** A variable, a constant, a type or an import with the name `init` is a diagnostic (`cannot declare init - must be func`, `cannot import package as init - init must be a func`), as in Go. A method, a field and a local variable may have it.
- **`varemara cant` takes `-lock`, `-all` and `-check`**; `-lock` with `-check`, either with `-routes`, and `-all` without `-lock` are usage errors. `varemara test` takes `-no-lock`.
- **`varemara version` prints `0.6.3`.**

## 0.6.2 (2026-12-13)

The library records what a program does to the outside, and errors, leaves and trees can be written as JSON and read back. A program of 0.6.1 builds and runs as before, with the changes below: a tree that it records has more leaves, every program with `os` or `fmt` is a little larger, and two commands draw differently.

**What is new**

- **What a program does to the outside is on the tree.** A program whose context has a tree (`context.fate`) gets a leaf behind every call of the library that reached the outside, with nothing written for it (SPEC §17.5): a file or a directory (`os`: `Opened`, `Read`, `Written`, `Shut`, `Synced`, `Truncated`, `Created`, `Removed`, `Renamed`, `Linked`, `Changed`, `Listed`; the standard streams are files like any other), a program or a thread (`Started`, `Exited`, `Killed`, `Signaled`; `thread.Start.Started`, `Thread.Join.Joined`), a connection or a lookup (`net`: `Dialed`, `Listening`, `Accepted`, `Read`, `Written`, `Shut`, `Resolved`, and `Removed` for the file of a Unix socket that a listener removes), a handshake and a chain of certificates (`crypto/tls`: `Done`, `Shut`; `crypto/x509`: `Verified`) and a request or a response of HTTP (`net/http`: `Reused`, `Sent`, `Received`, `Redirected`, `Serving`). A test sees them without anything else, and asks the tree for a route in place of a fake of the files or of the network. Without a tree a `grow` is one comparison with nil.
- **A value says which thing and how much**, and never what was read or written: a name, an address, a number of bytes, a status. No key, no password, no header, no cookie, no query of a URL, no arguments of a program.
- **A failure is no leaf.** A call that fails is an error with its route, as before.
- **JSON.** `err.Json()`, `leaf.Json()` and `tree.Json()` write an error, a leaf and a tree, in the forms of `rm4n0s/errors` and `rm4n0s/destiny`; `errors.FromJson`, `tree.LeafFromJson` and `destiny.TreeFromJson` read them back and refuse what is too large or malformed. An error that was read back is an error: it is asked, cloned, freed and passed on with `fail`. The Go package `destiny` loads what `tree.Json` writes, and the other way round.
- **`go run ./cmd/portcheck -outcomes <import path>`** says what of SPEC §17.5 a package does not keep, and the table of `std/README.md` has the column "Outcomes". A test runs it for every package of the table.
- **The guides.** `docs/AI_GUIDE.md`, section 6, has the ten rules L1 to L10 for code that records and for its tests, and `docs/GUIDE.md`, section 8, the part "What the library records". `examples/recording` is a program that reads a file, asks a server over HTTP and writes a file, with a test that records and asks three routes.

**What changes**

- **`varemara grows` and `varemara cant` draw each function once.** A function with something below it that was drawn before is its name and `(drawn above)`, and not drawn again. Before, a drawing had a line for every way through the call graph, which doubles with each layer of calls that two functions share: `varemara grows` of a function that calls `http.Get` filled more than 6 GB of memory, and `varemara cant examples/http ask` ran for minutes. Now they take seconds and under 400 MB (SPEC §16.1).
- **`-routes` lists at most `-limit` routes, 10000 when `-limit` is left out.** More is an error, `GrowsTooManyRoutes` or `CantTooManyRoutes`, with nothing printed: name a function lower down, draw the tree, or raise `-limit`. A function whose calls come back to each other has very many ways through them and few routes, and a search that uses its steps first (200 for each route of the limit and ten thousand) ends with `GrowsSearchTooLong` or `CantSearchTooLong`.
- **A tree that records has more leaves.** The library's: `Len`, `Routes` and `String` of a tree show them, a write to the standard output (`fmt.Println`, a `File.Write` to `os.Stdout`) is a leaf, a thread that is started and joined has `Started` and `Joined`, and `destiny.Never()` lists the outcomes of the library that did not happen too (question 250). A test that counts the leaves of a tree, or compares its drawing with a text, changes.
- **Every program with `os` or `fmt` has the package `destiny` and `encoding/json` in it**, whether it records or not (`-no-fate` takes the statements out, not the package): a program that prints with `fmt` was built in 0.41 s and is 312 KB, and is built in 0.51 s and is 331 KB (question 250).
- **A function literal that is called where it stands** (`defer func() { ... }()`) is taken for no value of its type: a route literal that the program could never take is a diagnostic now, and `varemara grows` has fewer lines that cannot happen. One that a `resume` block calls runs under the place, as the other calls of the block do.
- **Fixes that came with it.** `Close` of a file of `os.DirFS` or `http.Dir` no longer frees the name that the file inside views before it closes it, which copied freed memory into the error. A function of `time.AfterFunc` has the tree of the caller that made it (and no cancel token, as its comment says), and not that of whoever made the first timer. `destiny.Load` of a recording with a large `Repeat` no longer loops tick by tick without end, and a negative tick no longer crashes `Takes`: the ticks of a recording that may come from anywhere are checked.

## 0.6.1 (2026-12-13)

What the owner's answers to the open questions change in what 0.6 published: fixes of the language and of the library, and a few small additions. A program of 0.6 may have to change (below).

**What is new**

- **A method that cannot fail fits an interface whose method can.** `func (b *Buffer) Write(p []byte) int` satisfies `io.Writer`: on the value it is a plain call, through the interface a call whose error is nil. In generic code `try h.Write(p)` and `n, err := h.Write(p)` work for a type argument whose method can fail and for one whose method cannot.
- **The methods of the library that never fail have no `cant`:** the writes of `bytes.Buffer` and `strings.Builder`, `Write` and `Clone` of the hashes, `Close` of the two ends of an `io.Pipe`, `Read` of a `rand.Rand`, the `Marshal...` and `Append...` methods of types that cannot fail to be written, and more: `b.Write(p)` is written as in Go. Each is still an `io.Writer`, an `io.Closer` and so on.
- **A write to a file says how far it came.** An error of `os.File.Write` and of `WriteAt` has the metadata `written`, the number of bytes of the call that went out before the failure, as an error of a connection of `net` has. `net.Buffers.WriteTo` to a file that it is given itself takes them out of its buffers, so a second call does not send them again. Behind another writer, such as a `bufio.Writer`, the count is that of the writer below and what is taken out can be wrong ([question 239](QUESTIONS.md)).
- **`free` takes a string**: `free(s)` and `free(s, a)` free a string that a function made, as they free a slice. `strings.Free(s, a)` stays and is the same call.
- **All five readers of `compress` are an `io.ReadCloser`:** the reader of `bzip2` has `Close` beside `Free`; a program calls one of the two.
- **`fmt` gives back what it takes.** A printed text of more than 512 bytes takes memory of `context.allocator`, which is given back before the function that prints returns. It came from `context.temp`, so a program that printed long lines and never emptied `context.temp` grew. A `String(a)` or `GoString(a)` method of your own has nothing to change: what it takes from `a` is taken back whole, and it may return a constant. The scanning functions still take `context.temp` for a long token.

**What to change in a program of 0.6**

- **A nil map that is a parameter.** `m[k] = v`, `m[k] += v`, `m[k]++` and `append` to an element now panic with `assignment to entry in nil map`, as in Go, when `m` is the name of a parameter or of a receiver and the map is nil. Before, they made a map that only the function had. Make the map at the caller with `make(map[K]V)` (`map[K]V{}` is nil, as `var m map[K]V` is, and a function that is given it panics), or pass a pointer to the variable and write `(*p)[k]`. A variable of a function or of a package, a named result and a field get a map as before. A method with a pointer receiver on a map type is not covered: `Set` of an `http.Header`, a `textproto.MIMEHeader` or a `url.Values`, or such a method of your own, called on a nil parameter still makes a map that is lost, where Go panics ([question 234](QUESTIONS.md)).
- A type that has a method without `cant` with the name, the parameters and the results of a method with `cant` of an interface now satisfies that interface, also where the program or the library asks at run time (`x.(json.Marshaler)`, `io.Copy` looking for `io.WriterTo`): the method is called where 0.6 passed it by. Rename the method if it was not meant for that.
- `try b.Write(p)` and `_, _ = b.Write(p)` of such a method are diagnostics now: write `b.Write(p)`. `n, err := b.Write(p)` is `n := b.Write(p)`, and the code that looked at `err` goes; `_ = r.Close()` is `r.Close()`; the method as a value is a `func([]byte) int`, without `cant`. Through an interface (`io.Writer`, `hash.Hash`) and in generic code the calls are written as before.
- **The function of a walk** (`filepath.WalkDir`, `filepath.Walk`, `fs.WalkDir`) has a third parameter, `err error`, as in Go, and is handed the errors of the walk, which ended it before. A function that has no use for the error begins with `if err != nil { fail err.Clone() }` and behaves as before. One that only adds the parameter goes on past a directory that it cannot read, and a walk of a root that is not there then does not fail.
- **A view of a stack that is gone does not compile**: `return []T{...}` (the empty literal too), `return a[:]` of an array of the function and a slice of an array literal are diagnostics, as `return &x` is. Take the memory from an allocator with `make`; a function that returned `[]T{}` for no elements returns `make([]T, 0, a)`, which takes nothing from `a`.
- **An error in a `range` with `=`.** `for _, err = range errs` is a diagnostic: the element still holds the error, and `err` would be a second holder, which freed it twice. Use `:=`, and `Clone()` to keep one.
- **`e, ok := m[k]` of a map of errors** moves the error, as `e := m[k]` does: the map has nil under the key. To look only, ask `m[k] != nil`, with `_, ok := m[k]` for whether the key is there.
- **A variable of a package that is given an error from a place** takes it, as a variable of a function does (`var last error = byName["a"]`, a field, an element, `var e, ok = m[k]`): the place is nil afterwards. In 0.6 the place kept the error too, and freeing both freed it twice.
- **A `range` with `=`** stores into an element of a map (before, nothing was stored), and works out where each value goes before it stores one: `for i, a[i] = range x` writes to the element of the `i` of before, as in Go.
- **A comment of a file in a zip archive** has at most 65535 bytes: `CreateHeader` and `CreateRaw` fail with `CommentTooLong` for a longer one, where 0.6 wrote a broken archive.

## 0.6.0 (2026-12-13)

The library is faster on long data: its functions use vectors (SIMD) and the instructions of the processor where that is measured faster. A call on a few bytes can be slower than in 0.5 (below). A program changes nothing for it, and gets the same results as before.

**What is new**

- **Text:** searching, comparing, splitting and changing the case in `bytes` and `strings`; checking and converting UTF-8 and UTF-16; quoting in `strconv`, the strings of JSON, escaping in `html` and `net/url`; `%x` of long data.
- **Encodings:** hex, base32, base64, numbers in `encoding/binary`, quoted-printable, the lines of `net/textproto`.
- **Cryptography and checksums:** AES with the instructions of the processor, which is then constant in time; GCM; ChaCha20 and Poly1305; SHA-1 and SHA-256 with the SHA instructions; CRC-32, CRC-64, Adler-32 and the CRC of bzip2.
- **The rest:** `compress/flate`, `slices` for elements of one byte, the headers of tar and zip.
- **Benchmarks:** `varemara test -bench <regexp>` runs the `Benchmark` functions of a package and prints Go's lines.
- **`testing/simdtest`** compares a version with vectors with the plain one, for a program that writes its own.
- **`cpu.Hide`** takes a feature of the processor out of what `cpu.Has` says, for a test.

**What to know**

- [SIMD.md](SIMD.md) has the numbers for gcc, clang and the native backend, what was tried and deleted, and every function that has no version with the reason.
- Short data mostly runs the code that was ported from Go. A version starts where it is at least 1.5 times as fast; SIMD.md names the rows that are below that.
- A call on a few bytes can cost more than in 0.5, since the function has to choose its code first: `bytes.Index` in 16 bytes (22 ns before through gcc, 51 now), `bytes.Split` of 8 bytes (65, 88), and by 4 to 16 ns `strings.Split` of 16 bytes, `slices.Compare` of 8, and through clang `strings.Cut` and `strings.Index` of one byte that find early, `utf16.Encode` and `hex.EncodeToString` of a few values. SIMD.md, "Short calls", has them.
- The numbers are of x86-64. A build takes longer and is larger than in 0.5: a program that imports `fmt` and `strings` compiles in 0.31 s natively (0.28 before) and in 3.72 s with gcc and `-release` (2.76).
- `-no-simd` builds a program in which the library runs its plain code. The library gives the same results with it and without it, fails in the same cases and with the same routes of errors. What it does below one of its functions is not the same: a route that an allocator reads there, as in a leak report, and the sizes that it asks an allocator for can differ.
- TLS now puts AES-GCM before ChaCha20-Poly1305 on a processor with instructions for AES, as Go does.
- Without the instructions for AES, the AES of the library still reads tables at places that depend on the key.

**What it has not:** another system than Linux.

## 0.5.1 (2026-12-12)

Vectors (SIMD), with both backends. They add no keyword and no predeclared name.

**What is new**

- **The package `simd`:** vectors of 128 and 256 bits of integers and floats, such as `simd.U8x16` and `simd.F32x8`. The operators work element by element, a comparison gives a mask, and there are functions and methods to read and write slices, to rearrange and to convert ([the guide](GUIDE.md#16-vectors), [SPEC §5.4](SPEC.md)).
- **The same result everywhere.** A program uses the instructions that every processor of its target has, and `-no-simd` makes a loop of every operation.
- **Newer processors:** the package `cpu` says what the processor has, `//vare:cpu avx2` above a function lets it use the instructions, and `-cpu` raises what the whole program assumes.
- **Instructions for cryptography:** rounds of AES, SHA-1 and SHA-256, and multiplication without carries.
- **Three examples**, each with the plain code beside the one with vectors: [`simd-sum`](../examples/simd-sum), [`simd-find`](../examples/simd-find) and [`simd-gray`](../examples/simd-gray).

**Fixed**

- A comparison of an address with nil, `&x != nil`, did not build with gcc.
- `fmt`, `encoding/json` and `encoding/binary` read and write the fields of a `//vare:packed` struct where they could not be read, which `-sanitize` reported.

**What to know**

- The native backend does not turn a loop into vectors by itself, and the functions of the library are not written with them yet: that is 0.6.
- A call of a function with `//vare:cpu` on a processor without the features is not defined: ask `cpu.Has` first.
- The bits of a NaN that an operation on floats gives are not fixed: they may differ between the backends and the C compilers.

## 0.5.0 (2026-12-12)

The rest of tier 3 of the library. A program of 0.4 may have to change where it takes an error out of an interface, or converts one (below).

**What is new**

- **`log/slog`**: loggers with attributes and groups, as text and as JSON. An error as a value is written with its tag, its metadata and its route. An ordinary line takes no memory. `testing/slogtest` checks a handler of your own.
- **`database/sql`** with its pool, transactions, prepared statements and the `Null` types, and **`database/sql/driver`** for the ones who write a driver. The library has no driver.
- **`html`**: escaping and unescaping.
- **The list of what is not ported**, every package of Go with the reason, is in [`std/README.md`](../std/README.md).

**What to know**

- The variable of `err, ok := v.(error)`, `err := v.(error)` and `var err error = v.(error)` is lent: the interface still holds the error, and the variable no longer frees it when its block ends. A program of 0.4 that counted on that, `back := a.(error)` in a block, still compiles and now leaks the error. The compiler says nothing there; `free(a.(error))` frees it, and a test finds the leak.
- What would give such an error a second holder no longer compiles: `return v.(error)`, `s.last = v.(error)`, `fail v.(error)` and keeping the variable. `v.(error).Clone()` is the error to keep, and the one in the interface is freed by whoever holds the interface.
- A conversion makes no error. `error(err)` and `any(err)` now move `err` as `err` itself would be moved, where 0.4 freed the error twice, and `return error(p)` of a parameter, which compiled and did the same, is a diagnostic.

**What it has not:** another system than Linux, vectors (0.5.1).

## 0.4.0 (2026-12-12)

The network, cryptography, TLS and HTTP.

**What is new**

- **TLS 1.3 and 1.2,** client and server: `crypto/tls` with `Dial`, `Listen` and `LoadX509KeyPair`. Where a recorded connection of Go's tests is replayed, every byte that is written is Go's. Where `openssl` is installed, the tests talk to it in both directions.
- **HTTP/1.1,** client and server, both also over TLS: `net/http` with `Client` and its pool of connections, proxies, redirects, cookies and gzip; `Server`, `ServeMux` with the patterns of methods and wildcards, `FileServer` and `TimeoutHandler`. With it `net/http/httptest`, and the dumps of `net/http/httputil`.
- **The network:** `net` with TCP, UDP, Unix sockets and a DNS client, `net/netip`, `net/url`, `mime`, `mime/multipart`, `mime/quotedprintable` and `net/textproto`.
- **Cryptography:** the hashes, HMAC, HKDF and PBKDF2, AES and ChaCha20-Poly1305, ECDH, Ed25519, ECDSA and RSA, random numbers, certificates that are read and verified (`crypto/x509`), and `encoding/pem`.
- **`context.cancel`** with the package `cancel`, in the place of Go's `context`: a time limit or a call of `Cancel` ends a dial, a read of a connection and a request.
- **An example,** [`examples/http`](../examples/http): a server with three routes, a client that calls it over TLS, and a handler that chooses the status by the route of an error.

**What to know**

- The packages under `crypto` are ported from audited code; the port itself has not been audited. The AES of the library reads tables at places that depend on the key, so it is not constant in time.
- TLS 1.2 is there with ECDHE and AES-GCM or ChaCha20-Poly1305 only. There are no session tickets, no 0-RTT and no post-quantum key exchange.
- Certificates cannot be made: `crypto/x509` reads and verifies them, so a server needs a certificate and a key that another tool wrote.
- There is no HTTP/2, no reverse proxy and no jar for cookies. A panic in a handler ends the program, since there is no `recover`.

**What it has not:** another system than Linux, `log/slog` and `database/sql` (0.5), vectors (0.5.1).

## 0.3.0 (2026-12-12)

The second tier of the library.

**What is new**

- **`encoding/json`, all of it:** values in an `any`, types that write and read themselves, streams, tokens, indenting, `Number`, and `json.Free`.
- **`regexp`**, with the same matches as Go's and in time that grows with the text, whatever the expression.
- **`compress/flate`, `gzip`, `zlib`, `bzip2` and `lzw`, `archive/tar` and `archive/zip`.** A file that Go compressed is read here, and the other way round, byte for byte the same.
- **`io/fs`, `os.DirFS`, `os.CopyFS`, `testing/fstest`**, and what was missing in `os`: processes, pipes, owners, times, links, the directories of the user.
- **`os/exec`**: commands with their input, their output and their pipes. A process that fails is the tag `Exit` with its code.
- **`math/big`** with `Int` and `Rat`, **`encoding/csv`**, **`text/tabwriter`**, **`strings.Replacer`**, **`filepath.EvalSymlinks`**, and the interfaces of **`encoding`**.
- **`varemara destiny`** prints what is in a recording of outcomes: which routes grew, how often, and why.

**What a program of 0.2 may have to change**

- `os.FileInfo`, `os.DirEntry` and `os.FileMode` are other names of the types of `io/fs`, and stay values. `filepath.WalkDirFunc` is `fs.WalkDirFunc`, as in Go, and `os.DirEntryOf` is gone: use `fs.FileInfoToDirEntry`.
- The methods `UnmarshalText`, `UnmarshalBinary` and `UnmarshalJSON` have an allocator as their last parameter, with the one of the context as its default value. A call stays as it is; a type of the program that wants to be one for `encoding/json` has the parameter.

**What to know**

- The packages are ported from Go's code without its assembly. `compress/flate` and `math/big` are therefore slower than Go's; build with `-release` what must be fast. Vectors come with 0.5.1.
- Each package lists in its `PORT.md` what is left out. The larger parts are `math/big.Float` and embedded structs in JSON, which the language does not have.

**What it has not:** another system than Linux, `context.cancel`, networking, cryptography and HTTP (0.4), `log/slog` and `database/sql` (0.5), vectors (0.5.1).

## 0.2.0 (2026-12-12)

A backend of its own, and programs without an operating system. No program of 0.1 has to change.

**What is new**

- **The native backend.** On Linux on x86-64 `build`, `run` and `test` write machine code and the executable themselves, without a C compiler, an assembler or a linker. A program of 10,000 functions is built in a second, where `gcc -O0` takes 18 and `gcc -O2` 57 ([BENCHMARKS.md](BENCHMARKS.md)). `-release` and the sanitizers go through C as before; `-backend c` does it by hand.
- **A cache.** A program that did not change is not built again, and is there in a few milliseconds.
- **Assembly files** in a package, `name_amd64.s`, in a syntax of Varemara's own that the compiler assembles.
- **Functions that C calls**: `//vare:export`, `unsafe.FuncAddr`.
- **Programs without an operating system**: `-target freestanding/amd64`, with `unsafe.Load` and `unsafe.Store` for the registers of devices. [`examples/kernel`](../examples/kernel) starts in an emulator, has threads, and prints the route of an error before it has any memory.
- `-timings`, `-v` for `build` and `run`, `varemara dev cache clean`.

**What it needs:** Linux on x86-64, and Go 1.27 to build the compiler. gcc or clang only for `-release`, the sanitizers, and programs that use C.

**What to know**

- `-cc` without `-backend` chooses the C backend, and `-keep` keeps what the backend wrote: for the C, add `-backend c`.
- A program that the native backend wrote is about as fast as C without an optimizer. Build with `-release` what must be fast.
- The stack of a thread has 8 MB with both backends.

**What it has not:** another system than Linux, the second tier of the library (0.3), networking, cryptography and HTTP (0.4), vectors (0.5.1).

## 0.1.0 (2026-12-12)

The first release: the whole language over a backend that writes C, with the first tier of the library.

**What it has**

- The language of [SPEC.md](SPEC.md), sections 4 to 12 and 15: Go's syntax and types, dynamic arrays and maps that know their allocator, closures without memory, generic functions and types, the context with its allocators, errors with `cant`, `fail` and `try`, routes that the compiler checks, outcomes with `grows` and `grow`, places with `here` and `resume`.
- The commands `build`, `run`, `test`, `cant`, `grows` and `version`. `varemara test` finds leaks, tags and outcomes without a test, and tests every package below a directory.
- Programs that use C: `.c` files in a package, `//vare:link`, and declarations that are compared with a C header.
- The library, ported from Go 1.27.3: `bufio`, `bytes`, `cmp`, `container/heap`, `container/list`, `container/ring`, `encoding/base32`, `encoding/base64`, `encoding/binary`, `encoding/hex`, `encoding/json` (its core), `flag`, `fmt`, `hash` with `adler32`, `crc32`, `crc64` and `fnv`, `io`, `log`, `maps`, `math`, `math/bits`, `math/rand`, `os`, `path`, `path/filepath`, `slices`, `sort`, `strconv`, `strings`, `sync`, `sync/atomic`, `time`, `unicode`, `unicode/utf8`, `unicode/utf16`; and Varemara's own `c`, `destiny`, `mem`, `testing` and `thread`.
- Eight examples, a guide for somebody who knows Go, and a guide for AI coding assistants.

**What it needs:** Linux on x86-64, Go 1.27 to build the compiler, and gcc or clang to build programs.

**What it has not**

- A backend of its own: every build runs a C compiler, which takes most of its time. This is 0.2.
- Programs without an operating system, functions that C calls (`//vare:export`), and assembly files. This is 0.2 too.
- Another system than Linux.
- Networking, cryptography, HTTP, processes, regular expressions, compression, the rest of `encoding/json`, `log/slog`, vectors, benchmarks.
- A package manager.

**What to know**

- A pointer to memory that was freed is not found by the language. Build with `-sanitize` while you work.
- The language may still change before 1.0. A change is described here.
