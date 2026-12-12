# Implementer brief — TASK-0002 (bootstrap protocol; run 1 of ≤4)

Process: follow docs/sdd/TEMPLATE-implementer.md exactly. Anchor: CAP-0 → FEAT-0.1 → TASK-0002 (INTERNAL; task fixtures stand in for story criteria). Report goes in docs/sdd/TASK-0002/report.md.

## Task card (verbatim from the breakdown)
 TASK-0002 Fixture corpus layout, manifest schema, and corpus integrity check 
 CAP-0 · FEAT-0.1 · FN-0.1.1  |  Size M  |  Language Go  |  Milestone M0 · Release R0  |  Depends on: TASK-0001 
 Acceptance criteria Corpus lives at testdata/ with per-format dirs (sarif/, cyclonedx/, vex/, in-toto/, snapshots/, policies/, receipts/) Every fixture carries a manifest entry: id, format, sha256, expected outcome (accept/reject + pinned normalized output), provenance note CI fails when a fixture file and its manifest entry disagree on hash or expected outcome 
 Eval first — authored before any implementation eval/corpus/manifest-integrity · go test ./internal/evalcorpus -run TestManifestIntegrity Asserts: Every fixture on disk has exactly one manifest entry and vice versa; hashes match 
 TDD posture 
 RED: implement the eval above and watch it fail because manifest check passes — it fails while fixtures exist without manifest entries.   GREEN: smallest implementation that makes the eval pass — nothing beyond it.   REFACTOR: clean up with the eval (and the full suite) green.   Commit: Conventional Commit, eval + implementation in the same PR, per-task review gate (§8). 
 Subtasks SUB-0002.1 Manifest schema + loader — done when: loader rejects a manifest with a duplicate fixture id (fixture asserts) SUB-0002.2 Corpus integrity test — done when: tamper fixture: one flipped byte in a copy → check fails SUB-0002.3 Seed fixtures: one valid + one malformed document per format — done when: each seed's expected outcome is pinned in the manifest 
 Definition of done: the §1.6 standard checklist, plus — Corpus README explains how to add a fixture in ≤5 steps 

## Independently stated RED reason (D4: do not trust the card's RED text)
`go test ./internal/evalcorpus -run TestManifestIntegrity` fails before implementation because **no manifest schema, loader or integrity check exists** (the package is absent, so the run fails to find/compile it); once a skeleton exists but the seed fixtures lack manifest entries, it must fail on "fixture without manifest entry". Record which of the two failures you actually observed.

## Task-specific notes
- `./internal/evalcorpus` is the path from the repo root. The existing Go workspace modules are `kernel`, `control-plane`, `gateway` (see go.work). Add the smallest structure that lets `go test ./internal/evalcorpus` run from the repo root (e.g. a root-level module added to go.work); record the decision in the report. Keep **stdlib only, zero third-party dependencies**; manifest format = JSON (schema is the contract: TASK-0004's Rust reader must later agree with it, so document the schema in the corpus README and keep it simple and versioned).
- `testdata/commit-subjects/` already exists from TASK-0001 and holds plain-text fixtures for the ciguard eval: it must not break the new integrity check. Decide explicitly (and document) whether it is a non-corpus fixture dir excluded by name, or is brought under the manifest; do not silently skip it.
- Required corpus dirs: sarif/, cyclonedx/, vex/, in-toto/, snapshots/, policies/, receipts/ with one valid + one malformed seed per format and expected outcomes pinned in the manifest (SUB-0002.3). Manifest entry fields: id, format, sha256, expected outcome (accept/reject + pinned normalized output reference), provenance note. Loader rejects duplicate fixture ids (SUB-0002.1). Tamper test: one flipped byte in a copy fails the check (SUB-0002.2). Corpus README: how to add a fixture in ≤5 steps (DoD).
- Seed documents are test data only: keep them small and hand-written; do not fabricate scanner output that claims to be from a real tool. The 'pinned normalized output' for seeds can be a placeholder reference file recorded as such (parsers do not exist yet: TASK-0011+); state this honestly in the manifest provenance notes.
- Extend `scripts/eval/bootstrap.sh` (or add a sibling eval script and say so in the report) so the new eval runs as part of the full suite; the full suite must stay at 0 failures.
- Entry-gate notes from earlier work: TASK-0001 ledger notes (toolchain pinning is TASK-0007's job, not yours); no network.
