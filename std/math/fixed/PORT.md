# `math/fixed`, ported

Ported from `golang.org/x/image/math/fixed` v0.47.0,
commit c437a9130dcb43e6df402a034160826e29fd29b8 in `reference/x-image`.
Its BSD 3-Clause licence matches `third_party/go/LICENSE`.

## Changed

String takes a final allocator. All arithmetic follows upstream. A coordinate
is an int32 counting sixty-fourths. Scalar multiplication uses int64, adds
32, shifts right six and narrows. Round adds 32 and Ceil adds 63 in int32
before the shift, including overflow near the maximum. Ties go up, so
negative one half rounds to zero. Point multiplication and division use
int32 intermediate products and truncate toward zero. Bounds include Min
and exclude Max.

## Left out

SPEC §17.9 calls for 26.6 only. The separate 52.12 representation and
its operations are outside this port.

- `Int52_12`, `Int52_12.String`, `Int52_12.Floor`, `Int52_12.Round`, `Int52_12.Ceil`, `Int52_12.Mul`
- `Point52_12`, `Point52_12.Add`, `Point52_12.Sub`, `Point52_12.Mul`, `Point52_12.Div`, `Point52_12.In`
- `Rectangle52_12`, `Rectangle52_12.Add`, `Rectangle52_12.Sub`, `Rectangle52_12.Intersect`, `Rectangle52_12.Union`, `Rectangle52_12.Empty`, `Rectangle52_12.In`

## Errors and their tags

No tags. Division by zero and allocation failure panic.

## Memory

String returns one owned string even for the minimum value. Free it with
the supplied allocator. Arithmetic and geometry allocate nothing.

## Outcomes

None.

## SIMD

There are no loops over bytes or numbers. Operations take one scalar,
one point or one rectangle at a time.

## Tests

All eight scalar and twelve product cases from fixed_test.go, plus the
63 powers of two multiplied by 63/64. Upstream tests of alternative
test-only multipliers and 52.12 are omitted. Additional tests cover
geometry, memory, allocation failure, bounds and advances. To recreate
the golden, change the fixture import to `golang.org/x/image/math/fixed`
and run the resulting Go source from `reference/x-image`.
