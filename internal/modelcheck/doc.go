// Package modelcheck holds the model-layer evals of the domain model:
// TASK-0079 context coverage (GLOSSARY-MAP.md against plan v2 §2.1/§2.1.1 and
// the execution breakdown); TASK-0080 will add glossary completeness. The
// markdown readers in md.go are shared. Stdlib only.
//
// What the eval derives and what it hard-codes. Derived from the source
// documents on every run: the capability ids and names (breakdown headings),
// the contexts, kinds and their capability mappings (plan §2.1 table), and
// the six relationship names and pattern names (plan §2.1.1 relationship
// table); a changed or missing plan row breaks the eval. Hard-coded, because
// the plan carries it only as ASCII art or prose: the eleven labelled diagram
// edges (diagramEdges in check.go) and the "second instance" requirement that
// the first relationship's Terms name SecObserve → Application Domain
// (requiredTerms). A change to the plan's ASCII diagram is therefore NOT
// detected; the edge list is reviewed by eye against §2.1.1.
package modelcheck
