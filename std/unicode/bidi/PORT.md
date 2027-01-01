# `unicode/bidi`, ported

Ported from golang.org/x/text v0.43.0, ac40b0f06c159afb5bfca4d1860f8b4b60dbc160
in `reference/x-text/unicode/bidi`. The BSD 3-Clause licence matches
`third_party/go/LICENSE`. Unicode 17.0.0 matches both std/unicode and
the go1.27 table in this revision. See NOTICE and third_party/unicode/LICENSE.

## Changed

Direction follows the first resolved run, as upstream. An empty ordering
has no runs and direction Neutral. Options are values. DefaultDirection
selects the same base as upstream, with the last option winning. A reset
discards old options. SetBytes and SetString count bytes through the first
paragraph separator and omit it and subsequent text from the runs. Line
takes a half-open interval of rune indices and resolves it independently.
RunAt takes a rune index. Pos gives inclusive rune indices in the original
paragraph, including for lines. Each invalid input byte consumes one byte
and becomes a replacement rune. RunAt outside the ordered text is empty.

Question 2543 lists corrections to the pinned source. In particular,
RunAt stops at the containing run and the bracket algorithm matches
opening and closing identities including canonical equivalents.
The core uses a single array of records with links across isolates.

## Left out

All 59 exported names are present. No separate Unicode 15 build.
No shaping, glyph mirroring for display or higher-level line breaking.

## Errors and their tags

NoMemory reports failure to store a paragraph or ordering. InvalidRange
reports an invalid line with start and end. Failed replacement preserves
the paragraph. Infallible text conversions panic on allocation failure.

## Memory

SetString and SetBytes use context.allocator. Their In forms take the
allocator first. The paragraph owns the runes and its boundary index.
Order and Line take a final allocator and free scratch storage on return.
Each result owns a run index. Free each ordering before resetting or
freeing the paragraph. Do not copy owners. A run borrows text until the
ordering is freed or replaced. A RunAt view expires on paragraph reset
or release. String, Bytes and ReverseString return one caller-owned
block each when nonempty. AppendReverse uses a dynamic byte array.

## Outcomes

None. The package has no system input.

## SIMD

`paragraphSize` accelerates the printable ASCII prefix. `Paragraph.SetStringIn`,
`Run.Bytes` and `AppendReverse` decode or encode variable-width text.
`reverse` maps brackets. `firstStrong`, `explicitLevels`, `resolve`,
`sequence` and `paired` are stateful scans of linked records.
`Paragraph.order` builds run boundaries. `Paragraph.RunAt` searches by halves.

## Tests

The thirteen public tests in bidi_test.go are grouped into eight tests.
Additional cases cover source offsets, reset, invalid ranges, failures,
UTF-8 widths, bracket mapping, cleanup and SIMD. The 75.5-bidi golden
comes from the same program in Go with the upstream import and no Free.

Run the commands in scripts/README.md for deterministic regeneration and
conformance. Both backends passed every Unicode 17 BidiTest case (770,241
including the requested base levels) and BidiCharacterTest case (91,707).
The driver checks resolved levels, base where given and L2 reordering
after X9 removal. It omits no cases. L3 and L4 are outside these files.
