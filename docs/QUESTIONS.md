# Questions for the owner

Work never stops for a question (SPEC O25). Each one is written here with the choice that was made meanwhile. Answer under the entry, or in a message; an answer that changes a choice becomes a fix step.

## Entry format

```markdown
## <date> · step <id> · <short title>

- **Question:** what is not decided.
- **Chosen meanwhile:** what was done, and why that was the most reasonable choice.
- **If the owner chooses otherwise:** what would have to change.
- **Answer:** (the owner's, when there is one)
```

---

<!-- Entries start below this line. -->

## 2026-12-11 · before step 0.1 · What "implement the section 19" covers

- **Question:** The owner wrote "Yes implement the section 19". Section 19 of the spec lists everything that is still open. In the message before, only two of its items had been put to the owner as waiting for an answer: `err.Full()` and `//vare:include`. Does the "yes" mean those two, or every item of the section (locking the architecture, listing the callees of a pass-through function, typed metadata per tag, native backends for arm64, macOS and Windows, debug information, a pool of threads, struct embedding, `recover`, `goto`, `init` functions, HTTP/2, `encoding/xml`, making certificates)?
- **Chosen meanwhile:** the two that were asked about. They are now decisions O23 and O24 of the spec, with tasks in steps 7.4, 12.1, 16.2 and 17.3. The other items stay in section 19 as open: several of them are design decisions with more than one reasonable answer (how the architecture is locked, whether metadata is typed), and others are whole backends.
- **If the owner chooses otherwise:** each remaining item needs a decision in the spec and its own steps after M23, or inside the milestone it belongs to.
- **Answer:**

## 2026-12-11 · step 1.3 · What "push to branch, merge when the branch is finished" means

- **Question:** The owner wrote "commit each step and push to branch, and then when branch finish merge it to main". Is "the branch" one branch per step (as the process had), or one branch per milestone that collects the commits of its steps?
- **Chosen meanwhile:** one branch per step, as before. Each is pushed to `origin` when its commit exists, merged into `main` by a fast-forward when the step is finished, and `main` is pushed with the step's tag. The step branches stay on `origin`.
- **If the owner chooses otherwise:** with a branch per milestone, the steps would be commits on `feat/m<n>-...`, and `main` would move only at the end of a milestone. The many `feat/step-...` branches on `origin` can be deleted at any time; every one of them is merged.
- **Answer:**
