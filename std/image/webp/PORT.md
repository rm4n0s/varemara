# `image/webp`, ported

Ported from golang.org/x/image v0.47.0 at
c437a9130dcb43e6df402a034160826e29fd29b8, BSD 3-Clause,
third_party/go/LICENSE. Sources in reference/x-image are webp/decode.go,
riff/riff.go, vp8/*.go and vp8l/*.go.

## Changed

Decode and DecodeConfig take the last allocator and use cant. Import
the package to register both with image. The RIFF chunk walker and the
VP8 and VP8L codecs are private to the package. Decode accepts VP8 key
frames, VP8L lossless images and extended files with raw or compressed
alpha. DecodeConfig stops at the extended header when present. As in Go
this can give a YCbCr model for a file with a later VP8L chunk.

## Left out

No public names omitted. The upstream decoder handles still images.
It has no animation playback, video reference frames, metadata output,
ICC conversion or encoder. Unknown chunks are skipped with padding.
The RIFF code handles only the top-level WebP list.

## Errors and their tags

Format covers invalid headers, unsupported features and invalid codec
data. The internal bitstream readers return a static detail in msg for
invalid codec data. UnexpectedEOF indicates a short partition or missing
bits. Other reader errors pass through. The canvas limit is 2^31-1
pixels, and each codec dimension fits its 14-bit field. Check the actual
frame size against the extended header before decoding pixels.

## Memory

Release a decoded *image.YCbCr, *image.NYCbCrA or *image.NRGBA with
Free. The first two own whole padded macroblocks with the visible Rect.
The configuration owns nothing. A per-call arena backed by the supplied
allocator holds partitions, coefficient state, trees, transform pixels
and alpha scratch. Lossless output is copied into its own image. Partial
VP8 output and scratch are released on error. Use DecodeConfig to apply
a size limit before decoding untrusted images.

## Outcomes

None. All input is through the supplied io.Reader.

## SIMD

`extractAlpha` narrows green lanes in groups of 16 with
`extractAlphaGeneric` for the tail. The vertical filter
`addAboveGeneric` and the lossless transform `inverseSubtractGreenGeneric`
stay scalar on measurement. Horizontal and gradient filtering need the
previous result. The other transforms predict from adjacent pixels,
change coefficients by tile or index a palette. Huffman, bitstream and
copy loops depend on earlier symbols, offsets or overlapping pixels.
VP8 prediction, deblocking, IDCT and Walsh transforms work on short
strided blocks of at most 16 samples per row. No upstream assembly.

## Tests

All eight upstream WebP tests and the RIFF short-chunk matrix are
represented. The three pixel tests use testdata/images to compare 17
upstream files including all loop filters and lossless palette depths.
Constructed cases cover direct and registered calls at each prefix, odd
chunk padding, both alpha encodings, dimensions, duplicate headers, the
partition limit, missing residuals and an invalid first LZ77 distance.
TestRows compares 258 lengths and 64 offsets.
