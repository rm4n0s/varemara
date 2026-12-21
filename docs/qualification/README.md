# Evidence for the qualification of the compiler

The documents of SPEC §22. Nothing here makes the compiler qualified or certified (SPEC §22.1): each document says what was checked, by which test or tool, and what was not. Every number and every list in this directory is written by a command; what is typed by hand is a reason.

| Document | What it is | The command that writes it again |
|---|---|---|
| `requirements.tsv` | the rules of `docs/SPEC.md` and the packages of the library with their identifiers (SPEC §22.2) | `go run ./cmd/reqtrace list` |
| `claims-allowed.tsv` | the sentences that have one of the words of SPEC §22.1 and claim nothing, each with its reason | by hand: `go test ./docs -run TestClaims` lists the sentences that it lacks |

## `requirements.tsv`

A line for each rule, after a line with the names of the columns, sorted by identifier, the columns separated by a tab:

1. **identifier**: `VR-` and four digits for a rule of the specification, `VL-` and four digits for a package of the library. It means nothing and is never used again.
2. **section**: the number of the heading above the mark, `11.5`.
3. **need**: which backends the rule needs a test with: `front` for a rule about a diagnostic or a tool, `native` or `c` for a rule of one backend, `both` for a rule about what a program does.
4. **state**: `in force`, or `withdrawn` and the version that took the rule away (`withdrawn 0.13.0`).
5. **text**: the text that the mark ends, with the marks taken out and the spaces made one.

`go run ./cmd/reqtrace mark -next` prints the next free identifier. `go test ./cmd/reqtrace` fails when the file is not what the command writes, when an identifier stands twice, and when a rule of the file is gone from the specification without being withdrawn.

The rules `VL-` stand in the last column of the table of the packages of `std/README.md`, `` `VL-0042`: does what Go's package does, but for what its `PORT.md` lists `` or `` `VL-0001`: does what SPEC §16.6 says ``, numbered in the order of the table. Their section is the one that the text names, and 17.1 for a port of Go's; their need is `both`; their text is the package and what the column says. A row of that table without a rule is an error (`LibraryRowWithoutRule`), and `go test ./cmd/reqtrace` fails when a package of `std` that a program can import has no rule or a rule names no package (`TestLibraryRules`).

### How a mark is read

- A mark is an HTML comment at the end of the text that it names: `<!--VR-0412-->`, or `<!--VR-0412 front-->` with the need (`front`, `native`, `c`; `both` without a word). It is written behind the full stop of a sentence, and in a table row inside the last cell.
- A mark between backquotes or in a block of code is text, and no mark.
- Each paragraph, list item and table row of the specification is one line. A line that goes on below one, without a blank line between, is part of it.
- A mark in a table row takes the whole row, without its outer bars. A row has one mark at most.
- The one mark of a list item, at its end, takes the whole item, without the items below it.
- Any other mark takes the sentence that it ends: the text starts behind the last full stop, question mark or colon before the mark that a space follows and that is not between backquotes, or behind the mark before it in the same block, or at the start of the block. So a mark behind a semicolon splits a sentence that says two things into two rules without changing a word of it: `it is a panic;<!--VR-0001--> the message is ...<!--VR-0002-->`.
- `<!--no rule-->` at the end of an item or a row says that it is a reason or an example and has no rule. In a chapter whose rules are marked every list item and every table row but the first of a table, which names the columns, has a mark or `<!--no rule-->` (`TestEveryItemHasAMark` of `cmd/reqtrace`), so that no rule is forgotten; the chapters are listed in that test. A paragraph needs neither: a sentence without a mark is a reason, an example or an introduction.
- A rule is withdrawn by hand: its mark is taken out of the specification and the state of its line becomes `withdrawn <version>`. `list` keeps that line as it is and writes every other one anew.

Errors of the command, each with its tag: a mark that stands twice (`MarkTwice`), a mark without text before it (`MarkWithoutText`), a comment that starts like a mark and is none (`BadMark`), two marks in a row (`TwoMarksInRow`), a mark in the first row of a table (`MarkInHeader`), a rule of the list that is gone from the specification without being withdrawn (`RuleGone`), a withdrawn rule whose mark stands again (`WithdrawnMarkBack`), and a line of the list that is not five columns (`BadListLine`).

## `claims-allowed.tsv`

`file`, `sentence`, `reason`, separated by a tab. `docs/claims_test.go` reads every Markdown file of the repository, every string of the Go files under `cmd/` and of the `.vare` files under `tools/`, and every file under `scripts/`, without `reference/`, `third_party/` and `testdata/`. A hit is a sentence (a string is one) that has one of the words of SPEC §22.1 or `compliance` or `conformant` as a whole word, in any case, together with `compiler`, `Varemara`, `build`, `program`, `executable` or `backend`. The test fails for a hit that the file does not list, and for a line of the file whose sentence is gone.
