# A byte in a file

A comparison gives a mask, and the mask says where the byte is and how often it is there. Without a file the program looks at a text of its own. The plain code stands beside the one with vectors, and the test compares the two.

```
varemara run examples/simd-find
varemara run examples/simd-find -- docs/SPEC.md
varemara test examples/simd-find
```
