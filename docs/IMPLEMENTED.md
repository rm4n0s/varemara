# Implemented steps

This is the log of finished steps from `docs/IMPLEMENTATION.md`, newest at the bottom. An agent adds an entry on the step's branch, as part of the step's commit (`docs/IMPLEMENTATION.md`, rules 12–14). The next step to do is the first step in `docs/IMPLEMENTATION.md` that has no entry here.

## Entry format

Copy this block, fill it in, and keep every heading. Write "none" where something doesn't apply.

```markdown
## <id> <step title>

- **Date:** YYYY-MM-DD
- **Branch:** feat/step-<id>-<slug>
- **Summary:** 2–4 sentences on what now exists and works.
- **Main files:** the packages or files created or changed.
- **Tests:** what was added; the number of test cases ported from `rm4n0s/errors` or `rm4n0s/destiny` (and from which files).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang ✅/none · sanitizers ✅/none · native backend gives the same ✅/none
- **Proof:** `docs/implemented-proofs/<id>-<name>.txt`, with one sentence describing what it shows, as you verified it by reading it. Or "none".
- **Deviations and follow-ups:** differences from SPEC or from the two libraries (also recorded in the spec), and TODOs left for later steps.
```

---

<!-- Entries start below this line. -->

## 0.1 Module and package layout

- **Date:** 2026-12-11
- **Branch:** feat/step-0.1-module-layout
- **Summary:** The Go module `github.com/rm4n0s/varemara` (go 1.27) exists with every package directory of SPEC §16.7, each with a `doc.go` that says what it does and which part of the spec it implements. `cmd/varemara` is an empty `main`.
- **Main files:** `go.mod`, `internal/*/doc.go`, `cmd/varemara/main.go`, `.gitignore`, `.golangci.yml`, `NOTICE`, `std/README.md`, `examples/README.md`, `scripts/README.md`.
- **Tests:** none (no code yet).
- **Checks:** gofmt ✅ · go vet ✅ · golangci-lint ✅ · go test -race ✅ · C backend with gcc and clang none · sanitizers none · native backend gives the same none
- **Proof:** none
- **Deviations and follow-ups:** none.
