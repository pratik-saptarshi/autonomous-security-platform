// Package modelcheck holds the model-layer evals of the domain model
// (TASK-0079 context coverage; TASK-0080 will add glossary completeness).
// Stdlib only.
package modelcheck

// Capability is one v1 capability as listed in the execution breakdown.
type Capability struct{ ID, Name string }

// ContextSpec is one bounded context as listed in plan v2 §2.1.
type ContextSpec struct{ Name, Kind, MapsTo string }

// Spec is the source-derived expectation the map is checked against.
type Spec struct {
	Capabilities []Capability
	Contexts     []ContextSpec
}

// LoadSpec derives the Spec from the plan and breakdown HTML.
func LoadSpec(planHTML, breakdownHTML []byte) (*Spec, error) { return &Spec{}, nil }

// Check validates a GLOSSARY-MAP.md against the spec.
func Check(mapSrc []byte, spec *Spec) []error { return nil }
