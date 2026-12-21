# `vare/load`, ported

Source: `internal/build/load.go` and `internal/build/module.go` of this repository (the compiler's Go package: 855 and 138 lines), step 42.7, part C. It is a port of the project's own code, not of Go's library, which has no package to compare with: `cmd/portcheck` has nothing to say about it (`std/README.md`). Only what a check needs is here; the rest of the two files belongs to the build and is left out (below). Step 42.8 added the check of routes (`checkRoutes`, run when the program has no mistake) and `CallGraph`, with `vare/routes`. Step 42.9 added `patterns.vare`: `ListPackages` (the port of `ListPackages` of `internal/build/list.go`: the directories that `dir/...` names) and `Config.LoadPatterns`, which loads the packages that several patterns name as one program for each module (`Program`: the module, every package, and the roots that the patterns named). A package main that a pattern names keeps its import path in its `Path` (it is not renamed `main`, which two of them in one program could not share); the tree of the standard library, the module `std` with the package `runtime` in it, is loaded as the library (`Std` is set, and a path is the directory below `std`). `loadRoot`, `newLoader` and `isStdModule` are the Varemara side of what `internal/build` does in `Load` and `LoadProgram`; the compiler itself loads the packages of a pattern one at a time (`cmd/varemara`), so there is nothing to compare these with but their tests (`TestListPackages`, `TestLoadPatterns`, `TestLoadPatternsStd`) and the use that `tools/vet` makes of them. Step 42.10 added `Config.libraryModule`: a directory inside the library that `Config.Std` or `VAREMARA_STD` names is the module `std` even with no `vare.mod`, which is how the copy of the library that the compiler carries is made (`TestLoadPatternsStdCopy`; `tools/doc` loads `os` and the rest of the library so).

Finding and reading a program for the front end (SPEC §4.1, §4.2, §16.6, §25): from a directory, or one source file, the module (the nearest `vare.mod` above it, or the directory itself under its own name), the files of each package by the endings of their names, the packages that they import (those of the module, and those of the standard library in the directory that `VAREMARA_STD` names), the order in which the packages start, and the check of every package with `vare/types`. A mistake of the program is a diagnostic in the `scanner.Diagnostics` that the caller gives, never a failure of the loader.

**What holds the two to each other.** `internal/frontcompat.TestTypesLoad` runs `dump check -load <path>` (the program `tools/internal/dump`, which loads with this package) and `varemara dev check <path>` over the programs of `testdata/errors` (files and directories), `testdata/check`, every seventh program of `testdata/run` and the examples, and requires the same diagnostics and the same exit code; for each of them without a diagnostic it runs `dump types <path>` and `varemara dev check -types <path>` and requires the same text, the type of every expression of the packages of the module, one in each line. Six programs of `testdata/errors` are left out, whose diagnostics are those of the check of routes (SPEC §8.6), which step 42.9 ports: `10.2-route-names`, `10.2-routes`, `10.3-routes`, `37.2-init-route`, `7.7-routes` and `9.1-routes`. `TestTypesGolden` writes (`-update-types`) and checks `internal/frontcompat/testdata/types/{generics,interfaces,closures}.want`, the text of `dump types` of three of the examples (what the compiler writes, and what the checker of Varemara writes, byte for byte). `TestTypesPrograms` writes and checks `testdata/programs.txt` of this package: 31 programs of `testdata/run` (all that have several packages, the package `unsafe` or the package `simd`), the two written for it, and 16 more of step 42.8 that have route literals, with and without mistakes (49 in all), each with the number of lines and the SHA-256 of what `varemara dev check -types` writes for it; `TestPrograms` here computes the same text with `Load` and `Package.TypeLines` and compares.

## The exported names

`a` is the allocator that the function takes its memory from (`context.allocator` when it is left out).

| Name | Signature | Does |
|---|---|---|
| `Config` | `type Config struct{ Std, Layer, Compiler string; Overlay map[string]string; Cache Cache; IDE bool }` | where the library is (`Std`, the directory; the one of `VAREMARA_STD` when empty), the layer to the system of the build (`Layer`; `LayerLibc` when empty), and the compiler that says where the modules of a build lie (`Compiler`; the one of `VAREMARA` when empty, step 44.4); for an editor (step 45.1, `Config.Load` only): the texts that stand in for files on the disk (`Overlay`), what an earlier load made (`Cache`), and the mode of an editor (`IDE`: the parser's `EmptySelector`, the packages checked though a file has a mistake of syntax, the checker's mode `IDE`, no check of the route literals) |
| `Cache` | `interface { Reuse(importPath string) *Package; Memory(importPath string) mem.Allocator; Made(importPath string, p *Package) }` | for `tools/internal/ide` (step 45.1): `Reuse` gives back a package of an earlier load, which is taken with what it imports and not changed; any other package is made in the allocator of `Memory`, and given to `Made`; everything that a package holds is that memory, the keys of its `Imports` too (step 45.2), so that a later load reads it after the load that made it is gone. New: the compiler loads a program once |
| `Config.Deps`, `Dep` | `func (c *Config) Deps(m *Module) []Dep cant` | the modules of the build of the program of `m` but its own, as `varemara dev modgraph` lists them (path, version, directory, missing); none for a module that requires nothing (step 44.4) |
| `Config.Load` | `func (c *Config) Load(path string, set *scanner.Set, diags *scanner.Diagnostics, a mem.Allocator = context.allocator) []*Package cant` | parses and checks the package at `path` (a directory or one file) and what it imports; the packages in the order in which they start, the one at `path` last; fails with the tags of `FindModule`, `NoSourceFiles`, `StdNotFound` and `PackageReadFailed`; allocates: every package, file and result is a block of `a` |
| `Config.LoadTest` | `func (c *Config) LoadTest(dir string, set *scanner.Set, diags *scanner.Diagnostics, a mem.Allocator = context.allocator) *Program cant` | the program of the tests of the package in `dir` (step 63.7): the package with its test files, and its outer test package; `Program.Roots` has them in this order; allocates as `Config.Load` |
| `Package.Tests`, `IsTestFile` | `func (p *Package) Tests(set *scanner.Set, a mem.Allocator = context.allocator) []*ast.FuncDecl` | the functions `TestXxx` and `FuzzXxx` of the test files of the package, in the order of the source; whether a file is a test file |
| `FindModule` | `func FindModule(dir string, set *scanner.Set, diags *scanner.Diagnostics) *Module cant ModuleNotFound` | the module of a directory: the nearest `vare.mod` above it, or the directory under its own name; a mistake in the file is a diagnostic |
| `Module` | `type Module struct{ Path, Dir string; Requires bool }` | the import path of the root and its directory, and whether its `vare.mod` has a line `require` or `replace` |
| `Package` | `type Package struct{ Path, Name, Dir string; Std bool; Files []*ast.File; Imports map[string]*Package; Result *types.Result }` | one package of the program, parsed and checked |
| `Package.TypeLines` | `func (p *Package) TypeLines(set *scanner.Set, a mem.Allocator = context.allocator) string` | the type of every expression of the files of the package, one in each line `<file>:<line>:<column>`, a tab and the type: the text of `dev check -types` |
| `ModFile`, `SourceExt`, `TestSuffix`, `StdModule`, `EnvStd`, `EnvCompiler`, `LayerLibc`, `LayerLinux`, `LayerFreestanding` | constants | the names of SPEC §4.1, §16.6 and §25 |

## Changed

| Go (`internal/build`) | Here | Why |
|---|---|---|
| `LoadTest` writes the package main that runs the tests, and loads `testing`, `fmt` and the packages of benchmarks and profiles for it | `Config.LoadTest` (`tests.vare`) has no package main, and loads what the files import | it is for reading the tests and not for running them; a function with the name of a test and another signature is a mistake that the build reports |
| `Config.Load`, `Load`, `LoadPackage`, `LoadProgram` (a program, a package, and one that is built for a test) | `Config.Load` only | a check needs the one; the others are for the builds (below) |
| `error` results (`*errors.Error` with a tag) | `cant` with the tags `ModuleNotFound`, `NoSourceFiles`, `StdNotFound` and `PackageReadFailed` (`ModuleNotFound`, `NoSourceFiles` and `PackageReadFailed` are those of Go's `TagModuleNotFound`, `TagNoSourceFiles` and `TagPackageReadFailed`; `StdNotFound` is new), the metadata as `key: value` pairs | SPEC §9, §17.1 |
| the standard library is embedded in the compiler (`std.FS`; `Config.Std` is an `fs.FS`) | the directory that `Config.Std` or `VAREMARA_STD` names, and the files are named `std/<path>/<file>` in a diagnostic as the compiler names them | a program of Varemara has no embedded files of its own; the directory is the repository's `std` |
| `&Package{...}`, `&loader{...}`, `append`, `make(map)` | `ptr(a, Package{...})`, `appendTo(list, a, x)`, `make(map[K]V, a)` (`memory.vare`, the helpers of `vare/types` and `vare/parser`) | every package, file and list is a block of `a`, and the result is freed with the arena that `a` is |
| `loader.stack` as a slice that grows and shrinks, `ld.cycle` with `append` | the same, with `appendTo`, `joined` and `one` | the allocator is explicit; a variadic or a slice literal is memory of the caller's frame, so each is copied |
| the closure that visits the nodes in `usesContext` | the same closure, called while the function runs | a closure is valid only while its function runs (SPEC §9.7): it is never stored |

**Modules (step 44.4).** `vare.mod` is read with `vare/mod.ParseModFile`, so a line that is wrong is the compiler's diagnostic. A module whose file requires or replaces others asks the compiler once where the modules of the build lie (`$VAREMARA dev modgraph <root>`), and an import path is read from the module that has it, the longest path that is it or starts it, as the compiler's loader (`internal/build/deps.go`) chooses; a module that is not on the machine is the compiler's diagnostic `module <path> <version> is not on this machine: run varemara mod download`. The choice of versions is not ported: the compiler makes it. The hashes of `vare.sum` are not checked: a check of the source does not need them, and a build checks them.

## Left out

What the build needs and a check does not, with the step that has it:

| What | Why |
|---|---|
| assembly files (`.s`) and the object files of `asm`, C files and `//vare:c` headers (`Package.Asm`, `Package.C`, `fileKey`) | the check does not read them; the build (step 43) |
| test files and the packages that tests need (`tests bool`, `loadUntested`) | a check of a program is of its source files; a `_test.vare` file is a program of its own (step 42.9, `varemara test`) |
| the cache (`Package.Hash`, `importer`) and the floats (`floats`, `also`: the packages that the runtime needs for floating point) | the build |
| `ParsePackage`, `tagOf` | the one parses files for `varemara fmt` and the other writes errors of the build; neither is a part of loading |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `TagModuleNotFound` | the tag `ModuleNotFound` of `FindModule` | `dir`, `file` and `text` for a `vare.mod` that cannot be read |
| `TagNoSourceFiles` | the tag `NoSourceFiles` of `needFiles` (called by `loader.parse`) | `path` |
| (none: Go's `Config.Std` is an `fs.FS`, the embedded library when nil) | the tag `StdNotFound` of `loader.needStd`: no directory is known for the library | `variable` (`VAREMARA_STD`) |
| `TagPackageReadFailed` | the tag `PackageReadFailed` of `loader.sources` (a directory) and of `loader.readSource` (a file) | `path`, and `text` for a file |
| (none: the compiler makes the list itself) | the tags `NoCompiler` and `ModGraphFailed` of `modGraph` (step 44.4): no compiler is named, or it cannot list the modules | `dir`, and `text` with what the compiler said |

`TestLoadFails`, `TestLoadUnreadable`, `TestFindModuleFails`, `TestLoadDiagnostics` and `TestLoadModulesFails` give each of them a route.

## Memory

- `Config.Load(path, set, diags, a)` allocates: the packages, their file lists and the maps of their imports, the tree of every file (the parser's own arena behind `a`), the result of the checker of every package, the strings of the import paths and the directories: all blocks of `a`; the caller frees them by freeing the arena. What the call needs only while it runs (the names of directories, the lines of `vare.mod`, the chain of a cycle) is in `context.temp`.
- `FindModule(dir, set, diags)` allocates the module and its two strings in `context.allocator`.
- `Package.TypeLines(set, a)` allocates the text, one block of `a`; the types that it writes are in `context.temp`.
- A test of this package makes an arena for what it loads and destroys it, and the framework looks for what the arena does not hold: every test passes the leak check, and the sanitizers (below).

## SIMD

The functions whose work is a loop over bytes or numbers, and the answer for each: none has a version. `validImportPath` and `modulePath` go over the characters of a path and the lines of a file of a few lines (a name has at most a few dozen bytes); `ofLayer` and `wanted` compare the end of a name with three layers; `loader.sources`, `parseStd` and `listDir` go over the entries of a directory, one system call at a time; `internalRule` goes over the elements of an import path; `Package.TypeLines` goes over the nodes of a tree and sorts a list of positions with `sort.SliceStable` (the library's); `cycle` and `display` build one line of text. The scanner and the parser that read the files have their versions (`docs/SIMD.md`, "`vare/scanner` (step 42.1)").

## Tests

Written for Varemara, in `load_test.vare` (Go's `internal/build` has tests that need the whole compiler, the assembler and the C compiler): `TestFindModule` (the module of a directory at six depths, the comments and the blank lines of `vare.mod`, its mistakes), `TestFindModuleInvalidPath`, `TestFindModuleFails`, `TestLoadFiles` (which files are the package, by the three layers, the order of the packages), `TestLoadPath` (a directory, a directory of the module, a file), `TestLoadFails`, `TestLoadUnreadable` (files that cannot be read), `TestLoadStd` (a fake library of three packages), `TestLoadDiagnostics` (an import that is not found, a cycle, an invalid path, an `internal` directory from inside and from outside, a syntax error, no library), `TestLoadMainIsNotImported`, `TestLoadChecks`, `TestInternalRule`, `TestValidImportPath`, `TestPrograms` (above). Each makes its tree of files in a directory that it removes.
