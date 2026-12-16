package projectdocs

import (
	"encoding/hex"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

// VerifyInventory resolves an operator-held receipt ID for the one supported
// fixture. It does not enumerate evidence or return bytes, even after reopen.
func (s *Service) VerifyInventory(id string) (Receipt, core.IntegrityState) {
	if _, err := hex.DecodeString(id); len(id) != 32 || err != nil || strings.ToLower(id) != id {
		return Receipt{}, core.IntegrityUnverifiable
	}
	st := s.state
	st.mu.Lock()
	if st.roots == nil {
		st.mu.Unlock()
		return Receipt{}, core.IntegrityUnverifiable
	}
	key := st.roots.Key()
	st.mu.Unlock()
	return s.Verify(Reference{ProjectKey: key, EngagementID: DemoEngagement, EvidenceID: id,
		SHA256: managedownership.Hash([]byte(evidencestore.InventoryFixtureText))})
}
