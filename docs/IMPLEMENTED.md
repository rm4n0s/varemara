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
