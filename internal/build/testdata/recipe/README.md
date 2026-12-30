# C project for linux/amd64

Use CMake 3.20 or later, a C11 compiler (Clang or GCC), an assembler, the target SDK and its system libraries. Configure on the target or pass a matching CMake toolchain file. All project sources are local.

Link requirements are `-lm`. Set `CMAKE_PREFIX_PATH` for additional installed libraries.

```sh
cmake -S . -B build
cmake --build build --parallel
```

Run `./build/program` on the target.

Edit the C files in place and rerun the build command. See `sources.json` for the original source paths, spans, compile flags and support files. The notices are in `notices/`.
