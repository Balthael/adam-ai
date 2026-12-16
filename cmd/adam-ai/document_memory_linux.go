package main

import (
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencememory"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

const maxDocumentMatches = 16

type documentReferences interface {
	Save(engagement, id, digest string) error
	List(engagement string) ([]evidencememory.Reference, error)
}

type documentMemory struct {
	lock  func(func()) bool  // Serialize with changes to the verified installation.
	store documentReferences // Nil unless the verified project policy is on.
}

func (m documentMemory) locate(svc *projectdocs.Service) documentReply {
	if m.store == nil {
		return documentReply{Status: "references-off"}
	}
	result := documentReply{Status: "references-unavailable"}
	m.lock(func() {
		refs, err := m.store.List(projectdocs.DemoEngagement)
		if err != nil || len(refs) > maxDocumentMatches {
			return
		}
		result.Status = "no-intact-references"
		for _, ref := range refs {
			receipt, integrity := svc.VerifyInventory(ref.EvidenceID)
			if integrity == core.IntegrityIntact && receipt.EngagementID == ref.EngagementID &&
				receipt.EvidenceID == ref.EvidenceID && receipt.SHA256 == ref.SHA256 {
				result.Status = "located"
				result.Matches = append(result.Matches, receipt)
			}
		}
	})
	return result
}

type projectDocumentReferences struct{ binding intake.DocumentBinding }

func (p projectDocumentReferences) use(fn func(*evidencememory.Bridge) error) error {
	d := p.binding
	roots, err := projectpaths.Open(d.Workspace, d.Home, d.Data, d.State)
	if err != nil {
		return err
	}
	defer roots.Close()
	return fn(evidencememory.ForProject(roots))
}

func (p projectDocumentReferences) Save(engagement, id, digest string) error {
	return p.use(func(b *evidencememory.Bridge) error { return b.Save(engagement, id, digest) })
}

func (p projectDocumentReferences) List(engagement string) (refs []evidencememory.Reference, err error) {
	err = p.use(func(b *evidencememory.Bridge) error {
		found, err := b.List(engagement)
		refs = found
		return err
	})
	return refs, err
}
