package core

import "time"

// EvidenceDeclaration is supplied by the operator, not verified by Adam.
type EvidenceDeclaration struct {
	Kind, Provenance, Target, Task, Provider string
}

// Evidence describes a manually imported artifact, not a tool execution.
type Evidence struct {
	ID, EngagementID, Name, ManagedPath, SHA256 string
	Size                                        int64
	ImportedAt                                  time.Time
	Declared                                    EvidenceDeclaration
}

// IntegrityState is the result of a fresh verification, never stored metadata.
type IntegrityState string

const (
	IntegrityIntact          IntegrityState = "intact"
	IntegrityModified        IntegrityState = "modified"
	IntegrityMissing         IntegrityState = "missing"
	IntegrityInvalidMetadata IntegrityState = "invalid_metadata"
	IntegrityUnverifiable    IntegrityState = "unverifiable"
)
