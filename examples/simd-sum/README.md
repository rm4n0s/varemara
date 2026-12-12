# The sum of many numbers

Four numbers in one instruction, eight on a processor that can (`cpu.Has`, `//vare:cpu avx2`), and the end of the data with `LoadPart`. The plain code stands beside the one with vectors, and the test compares the two.

```
varemara run examples/simd-sum
varemara test examples/simd-sum
```
