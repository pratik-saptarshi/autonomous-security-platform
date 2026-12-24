# Glossary — Policy Domain

This glossary belongs to the Policy Domain context. The canonical terms are shared across all contexts and are identical in every glossary.

## Canonical terms

| Term | Definition (canonical) | Not this |
|---|---|---|
| Finding | A single, identified assertion that a specific thing (component version, or first-party code location) has a specific weakness, produced by a named producer, joined on the canonical entity key. A finding has exactly one home domain (Component or Application) and exactly one writer. | Not an "alert", "issue", or "vulnerability" in the abstract — a CVE is reference data; a finding is that CVE (or rule) instantiated against an identified thing we own. |
| Disposition | The technical judgement recorded against a finding by its home domain's sole writer: e.g. confirmed, false-positive, not-applicable (with reason). The only thing that can clear the hard floor is a signed disposition from the sole-writer store (D4). | Not an exception. A disposition says "this is not (or is) a real problem"; an exception says "it is real and we accept it for a time". Conflating them was Brief A's suppression channel. |
| Exception | A time-boxed, scoped, approved business acceptance of a confirmed finding, granted only by the Exception Domain, bounded by TTL and the exception budget. An expired exception does not exist, whatever any tool still displays. | Not a suppression, mute, or ignore flag in a scanner or store. Native-tool suppressions are advisory evidence only; the gate ignores them as exceptions by construction. |
| VEX statement | A signed statement about a finding's applicability (e.g. component present but code path not reachable), with specificity: it names the product, the vulnerability, and the justification. Evidence, owned by the finding's home domain. | Not an exception and not a disposition shortcut. A specificity-less VEX statement is refused at assembly, with a named reason. |
| Receipt | The signed, canonical-serialised record of one gate evaluation: outcome, reason codes, profile, bundle digest, input digests, snapshot versions, evaluation time, evidence ages, and any floor-clearing disposition. Byte-identical for identical inputs (determinism, P9). | Not a log line and not a scan report. A receipt is the only artifact that proves a gate decision happened as recorded. |
| Snapshot | A signed, versioned, point-in-time assembly of one domain's state, in the canonical contract, consumed by Policy. Snapshots are monotonic: a consumer never accepts a version older than the newest it has seen. | Not a live query and not a database dump. If it isn't signed and versioned, it isn't a snapshot, and Policy must not eat it. |
| Revocation | A signed, short-lived feed entry withdrawing something previously granted — an exception, a key, a disposition — effective inside its freshness bound (15 minutes) regardless of the bulk snapshot's age. | Not an edit and not a deletion. History is never rewritten; a revocation is a new fact that supersedes an old one. |
| Coverage Attestation | A signed statement, produced per run, of which required producers ran, which produced parseable output, and which finding classes each covers. A required input to Policy: missing, failed, or uncovered ⇒ INDETERMINATE. | Not a scanner's exit code and not a green checkmark. A partial scan may not masquerade as a complete one by omitting what didn't run. |
| Hard Floor | The non-tunable policy rule: a KEV-listed or unaccepted Critical finding blocks release regardless of any score, ordering, or exception-free path — clearable only by a signed sole-writer disposition (D4). There is no composite score anywhere in the platform; prioritisation is lexicographic. | Not a threshold on a score (there is no score), and not tunable by bundle edits outside policy governance (D6). |

## Context terms

| Term | Definition | Not this |
|---|---|---|
| Policy bundle | The versioned set of policy rules the gate evaluates under. Its author is never its approver. Its age limits evaluation (a warning beyond 90 days, a block beyond 180 days); verifying old evidence under an old bundle never ages out. | Not a score configuration, and not editable outside policy governance. |
| Evaluation | One run of the gate over signed, fresh-enough snapshots and a Coverage Attestation. A missing, stale or unverifiable required input yields INDETERMINATE. | Not a best-effort answer. |
| Outcome | The result of an evaluation; there are exactly five: ALLOW, DENY, REVIEW, INDETERMINATE and EXECUTION_ERROR. | Not a score, and there is no outcome that means proceed despite missing evidence. |
| Gate | The release decision point at which an evaluation yields exactly one outcome and fails closed. | Not a report, a dashboard or an advisory check. |
| Freshness | The bound on the age of a required input beyond which it is stale: four hours for a snapshot and fifteen minutes for the revocation feed. | Not a preference: a stale required input yields INDETERMINATE. |
| KEV listing | A vulnerability's presence on the known-exploited-vulnerabilities list. It is reference data about the vulnerability, not a finding. | Not a score input: a KEV-listed finding without a signed disposition is blocked by the hard floor. |

## Sharpening notes

| Term | Sharpening note |
|---|---|
