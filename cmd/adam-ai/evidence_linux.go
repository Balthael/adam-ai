package main

import (
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencememory"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

func newEvidenceLab(store *evidencestore.Store, memory evidenceMemory) *evidenceLab {
	return &evidenceLab{store: store, memory: memory, prepare: func(eng, src string, decl core.EvidenceDeclaration) (importPlan, error) {
		p, err := store.Preview(eng, src, decl)
		if err != nil {
			return importPlan{}, err
		}
		return importPlan{p.Evidence, func() (core.Evidence, error) { return store.Import(p) }}, nil
	}}
}

func openEvidenceLab(lab, home, workspace, data string) (*evidenceLab, error) {
	s, err := evidencestore.New(lab, home, workspace, data)
	if err != nil {
		return nil, err
	}
	// A missing memory component must never prevent working with artifacts.
	var memory evidenceMemory
	if b, err := evidencememory.New(lab, home, workspace, data); err == nil {
		memory = b
	}
	return newEvidenceLab(s, memory), nil
}
