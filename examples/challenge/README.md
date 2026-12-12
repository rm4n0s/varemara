# The Error Handling Challenge

One function fails in two ways and is reached by two others, so there are four errors. `main` tells them apart by their routes; the functions between do nothing but `try`.

```
varemara run examples/challenge
varemara run examples/challenge -- -seed 3
varemara cant examples/challenge f4
```
