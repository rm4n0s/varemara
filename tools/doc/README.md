# `tools/doc`

`varemara doc [-all] [-target system/processor] [-tags a,b] <name>` and `varemara doc [-target system/processor] [-tags a,b] -html <dir>`, SPEC §25.3 (step 42.10; `-target` and `-tags`, which choose the files of the packages by the endings of their names, SPEC §23.2, and their lines `//vare:build`, §24.4, in steps 34.1 and 34.2): what a package says about itself, and what only Varemara can say about a function.

| File | What it is |
|---|---|
| `main.vare` | the command: the flags, the name (a package, a name in it, or a method), where the package is (the library that `VAREMARA_STD` names, or the module of the current directory), the loading, the line `can't:` (`cantLine`) and the outcome `Shown` |
| `text.vare` | the text of a package (the comment and the first line of each name), of a name, of a type with what belongs to it, and of `-all` |
| `html.vare` | `-html`: the page of each package of the module and the index, with links between names; the outcome `Written` |
| `main_test.vare` | the golden outputs (`testdata/*.golden`, written again with `DOC_UPDATE=1`), the exit codes, the line `can't:`, the recording and the failing allocator; `TestSmallModules` and `TestFailures` (modules made in a temporary directory: packages with one kind of name, a comment with brackets, ten and twelve tags, and the failures of `-html` and of a name) |
| `testdata/mod` | a module (`example.org/docs`) with every kind of declaration, in the packages `shapes` and `geom` |
| `testdata/library` | a library of one package, for the sweep of the failing allocator |

The comment above a declaration is its documentation, as in Go, and the four spaces in front of it are the ones of `go doc`. For a function or a method the last line is `can't:` and the functions that fail with their tags, as a route ends (`OpenFile.NotExist`, `File.Read.Closed`): sorted, ten at most, then `and <n> more`; a function that cannot fail has no such line. A name that does not exist (also a package that does not) is `doc: no such name: <name>` and the exit code 1; a program with a mistake is the exit code 2 with its diagnostics.

The golden files of `strings`, `os.ReadFile` and `os.File.Read` are of the library as it is: a change of one of their comments is a change of the golden file, which the author of the change reads.

The `main` has the lines of every tool (`tools/internal/record`): with `VAREMARA_RECORD=<file>` each name that was printed is a `Shown` (whether `-all`) and each page a `Written`, with no name and no text.

## Mutation runs

Each run changes one line of `main.vare`, `text.vare` or `html.vare` (an operator, a condition, the deletion of a statement), tests the package `tools/doc`, and says whether a test failed; every mutant runs in a process group of its own under `timeout -k 10`, in a copy of the tree. A first run of a sample reported no survivor, and it was no result: the golden files were out of date, so the tests failed before any mutation (the harness now needs a green start, which I checked by hand); it was thrown away. The sample that counts is 120 of the 275 candidate lines (the seed 5 of the harness):

- First run, tests as they were: 61 stopped by a test, 22 that do not compile (a `return` that is removed), **37 survive**.
- The survivors asked for tests (`TestSmallModules`, `TestFailures`): packages with only constants and only functions (a page and a summary with no list of functions or types), a comment with brackets that are no links (`[Big a]`, `[Missing]`, `[unclosed`, `[consts.Big.x y]`), a function with twelve tags and one with ten, `-html` in a directory with no package, with a mistake, with a `vare.mod` that cannot be read, below a file and over a directory that has the name of a page, names in a directory with no source, in one that cannot be read, in a file, with `..` and from the root, and a source file that cannot be read. Replaying the 37 over several rounds: 24 more are stopped, **13 survive** (11%).

The 13 are listed by what the code says, with their lines as they were in the last run; **none was shown equivalent by a program**, so none is called proven:

- Where the code goes on with the same answer: `html.vare:54` (`len(program.Roots) == 0`: a module with no package has no program at all, so the first part of the `||` is what answers), `main.vare:170` (a `return false` after `ReadDir` fails, and the loop over no entries returns false), `text.vare:38` (the `return false` after a type with no such method: the search of the functions that follows finds no name with a dot), `main.vare:230` (`at >= 0`: no route starts with `->`), `main.vare:247` (`1 + len(unique) > 10` for ten tags: `more` is `len(unique) - 10`, which is 0 and prints nothing).
- Conditions that need a source that I do not have: `main.vare:207` (a directory that makes more than one package or a package with no root), `main.vare:202` (the diagnostics cannot be written to the standard error output), and `main.vare:76` (the allocator of the run is the arena: the tests set it before).
- The loops over a text, where an extra pass has nothing to write: `html.vare:260` twice (`len(text) > 0` against `>= 0`: an empty text writes nothing), `:267` (`closing < 0` against `<= 0`: `closing` is never 0 because the text starts at `[`), `:212` (a `.` at the very end of a declaration: no declaration ends with one) and `:202` (the `continue` after a character that starts no name: without it the text `...Rect` links `Rect`, which the code does not; I left that).

The survivors of the package `vare/doc` that the tool is built on are in its `PORT.md`. The harness changes the tools and not `std` for this run. The 35 of QUESTIONS 666, the 34 of 703 and the 42 of 707 stay with the same caveat.
