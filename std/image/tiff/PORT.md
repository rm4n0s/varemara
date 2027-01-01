# `image/tiff`, ported

Ported from golang.org/x/image v0.47.0 at
c437a9130dcb43e6df402a034160826e29fd29b8, BSD 3-Clause,
third_party/go/LICENSE. Sources in reference/x-image are tiff/reader.go,
consts.go, buffer.go, compress.go, lzw/reader.go and ccitt/reader.go
and its decode tables in table.go.

## Changed

Decode and DecodeConfig take the last allocator and use cant. Import
the package to register both byte orders with image. Read the first
directory, strips or padded tiles. Handle 1-, 8- and 16-bit grayscale
and palette indexes, 8- and 16-bit RGB, associated or unassociated alpha
and the horizontal predictor. Use compress/zlib for both Deflate tags.
TIFF LZW changes widths one code earlier than compress/lzw. Its MSB
reader, PackBits and the Group 3 and Group 4 CCITT decoders are private.

## Left out

- `Encode`, `Options`, `CompressionType`, `Uncompressed`, `Deflate`, `LZW`, `CCITTGroup3` and `CCITTGroup4` belong to encoding.
- `FormatError`, `FormatError.Error`, `UnsupportedError` and `UnsupportedError.Error` become tags.

The upstream reader omits JPEG compression, additional directories,
floating-point samples and color spaces such as CMYK. The CCITT subset
reads a known height with no byte alignment as in x/image/tiff.

## Errors and their tags

Format covers invalid headers, offsets, dimensions, compression data,
short pixel rows and palette indexes. Unsupported covers unsupported
types, bit depths, predictors, sample formats and compression. Reader
and zlib failures propagate. A short physical read can report EOF.

## Memory

Release the image with its concrete Free method. Paletted owns its
palette. Release a separate configuration with image.FreeConfig.
Directory data and any prefix buffered from a sequential reader use a
per-call arena. A second arena resets between strips or tiles. Read
large ranges progressively. Check products and table lengths before
allocation. A partial image is freed on failure. As with the other
decoders, use DecodeConfig to apply a size limit to untrusted input.

## Outcomes

None. All input is through the supplied io.Reader.

## SIMD

`gray` expands packed bits and normalizes grayscale rows. `words` swaps
byte order and inverts 16-bit samples as needed. `grayGeneric` and
`wordsGeneric` handle tails and short rows. `highBitsGeneric` stays
scalar on measurement. The horizontal predictor, dictionary expansion,
run decoding and fax mode changes depend on prior output. Palette
index checks use the bit reader. RGB triplets require strided expansion,
like the BMP rows below threshold. Straight row copies use copy.
No assembly.

## Tests

The comparison checks the upstream strip, tile, grayscale, alpha,
palette, compression and missing-tag cases, including all 13 tiled
padding files. Four upstream invalid files must fail. Constructed cases
exercise both byte orders, single-byte reads, every short prefix, invalid
offsets and tables, large dimensions, compression errors, PackBits
limits and ownership. CCITT tests check rollback, packing and all
8192 prefixes of each of the three decode tables. TestRows compares
scalar and vector paths for 258 lengths and 64 offsets.
