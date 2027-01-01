# `image/bmp`, ported

Ported from golang.org/x/image/bmp v0.47.0, commit
c437a9130dcb43e6df402a034160826e29fd29b8 in `reference/x-image`
(reader.go and reader_test.go). BSD 3-Clause, third_party/go/LICENSE.

## Changed

Decode and DecodeConfig take the last allocator and use cant. Import
the package to register both with image. Decode accepts uncompressed
1-, 2-, 4- and 8-bit indexed rows, 24-bit BGR and 32-bit BGRA. It
recognizes 40-, 108- and 124-byte DIB headers and the upstream set of
32-bit bitfield masks. Rows are padded to four-byte boundaries.
A negative height means top down. The old 40-byte header forces alpha
to 255. As upstream, a 32-bit config reports color.RGBAModel and the
decoded image is an NRGBA.

## Left out

- `Encode` is outside the decoding scope of §17.9.
- `ErrUnsupported` becomes the Unsupported tag.

## Errors and their tags

Format indicates a bad signature. Unsupported indicates dimensions
that would overflow a four-byte grid or an unsupported header, offset,
depth, palette length or compression. InvalidPaletteIndex rejects an
index outside a short palette. An empty header read becomes UnexpectedEOF.
Other short reads and reader errors pass through.

## Memory

The caller frees an image with its concrete Free method. The palette
moves into a Paletted result. Use image.FreeConfig for the separately
allocated config palette. Temporary rows and partial images are
released even on failure. As for image/png, inspect DecodeConfig and
apply a memory limit before decoding untrusted dimensions.

## Outcomes

None. All input goes through the supplied io.Reader.

## SIMD

`unpack` expands sixteen indices at a time for output rows of at least
64 bytes. `unpackGeneric` handles shorter rows and tails. The permutations
for `bgrGeneric` and `bgraGeneric` did not reach the threshold at 64 bytes.
Palette construction calls color.Copy separately for each owned color.
No upstream assembly.

## Tests

The shared testdata/images comparison replaces TestDecode's PNG
comparison with a byte-for-byte comparison of the nine BMP files
against Go. TestDecodeConstructed and TestEOF include all five upstream
constructed cases and the empty stream. Test every short prefix, invalid
headers, both APIs, orientation, row padding, alpha and palette cleanup.
TestRows compares indexed expansion for 258 lengths and 64 offsets.
