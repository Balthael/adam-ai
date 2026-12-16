// Package evidencememory registers inert references in offline Engram stores.
// It neither opens evidence nor authorizes access to it. Callers must first
// verify the managed copy and bind the reference to the selected engagement.
package evidencememory

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

const (
	namespace      = "adam-evidence-memory-v1"
	engramPath     = "/engram"
	contextMessage = "Manual reference to a verified managed evidence copy."
)

var (
	errLab        = errors.New("evidence memory requires an isolated lab HOME, workspace and XDG data directory")
	errReadback   = errors.New("Engram is unavailable: evidence references could not be verified")
	errUnverified = errors.New("Engram save could not be verified")
)

type Bridge struct {
	lab, home, workspace, root, binary string
	roots                              *projectpaths.Roots
}

// New configures the lab location without creating storage or starting Engram.
func New(lab, home, workspace, xdgData string) (*Bridge, error) {
	if !strings.HasPrefix(lab, "/tmp/") || lab != filepath.Clean(lab) ||
		strings.IndexFunc(lab, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 ||
		home != lab+"/home" || workspace != lab+"/workspace" || xdgData != home+"/.local/share" {
		return nil, errLab
	}
	b := &Bridge{lab: lab, home: home, workspace: workspace, root: xdgData + "/" + namespace, binary: engramPath}
	if !b.safeLab() {
		return nil, errLab
	}
	return b, nil
}

// Save inserts a reference only if it is not already confirmed. A successful
// write is followed by a fresh read of the complete record.
func (b *Bridge) Save(engagementID, evidenceID, sha256 string) error {
	_, err := b.reference(engagementID, evidenceID, sha256, true)
	return err
}

// Recall returns (false, nil) only for an unregistered reference, not when
// the bridge cannot establish its status.
func (b *Bridge) Recall(engagementID, evidenceID, sha256 string) (bool, error) {
	return b.reference(engagementID, evidenceID, sha256, false)
}

func (b *Bridge) reference(owner, id, hash string, save bool) (bool, error) {
	if !core.ValidID(owner) {
		return false, errors.New("invalid engagement ID")
	}
	if !lowerHex(id, 32) {
		return false, errors.New("invalid evidence ID")
	}
	if !lowerHex(hash, 64) {
		return false, errors.New("invalid evidence SHA-256")
	}
	scope, err := b.open(owner, save)
	if err != nil || scope == nil {
		return false, err
	}
	defer scope.close()
	ref := newReference(owner, id, hash)
	// Scoped export rejects a project that does not yet exist. Only a
	// physically empty store (under this lock), not a CLI failure, proves
	// absence before the first save.
	found, err := scope.contains(ref)
	if err != nil || found || !save {
		return found, err
	}
	if err := scope.save(ref); err != nil {
		return false, err
	}
	if found, err := scope.contains(ref); err != nil || !found {
		return false, errUnverified
	}
	return true, nil
}

type reference struct {
	Schema     int    `json:"schema"`
	Engagement string `json:"engagement_id"`
	Evidence   string `json:"evidence_id"`
	SHA256     string `json:"sha256"`
	Context    string `json:"context"`
}

func newReference(owner, id, hash string) reference {
	return reference{1, owner, id, hash, contextMessage}
}

func (r reference) title() string   { return "Adam AI evidence reference " + r.Evidence }
func (r reference) project() string { return "adam-evidence-" + r.Engagement }
func (r reference) content() string {
	encoded, _ := json.Marshal(r) // A fixed struct of strings and an int cannot fail.
	return string(encoded)
}

func lowerHex(s string, size int) bool {
	return len(s) == size && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f')
	}) == -1
}

type observation struct {
	Project string `json:"project"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func containsReference(blob []byte, expected reference) (bool, error) {
	refs, err := readReferences(blob, expected.Engagement)
	_, found := refs[expected]
	return found, err
}

func readReferences(blob []byte, owner string) (map[reference]struct{}, error) {
	var exported struct {
		Version      string          `json:"version"`
		Observations []observation   `json:"observations"`
		Prompts      json.RawMessage `json:"prompts"`
	}
	var prompts []json.RawMessage
	if json.Unmarshal(blob, &exported) != nil || exported.Version != "0.2.0" || exported.Observations == nil ||
		json.Unmarshal(exported.Prompts, &prompts) != nil || len(prompts) != 0 {
		return nil, errReadback
	}
	expectedProject := newReference(owner, "", "").project()
	seen := make(map[reference]struct{}, len(exported.Observations))
	for _, obs := range exported.Observations {
		var got reference
		if obs.Project != expectedProject || json.Unmarshal([]byte(obs.Content), &got) != nil ||
			got.Engagement != owner || !lowerHex(got.Evidence, 32) || !lowerHex(got.SHA256, 64) ||
			obs.Title != got.title() || obs.Content != newReference(got.Engagement, got.Evidence, got.SHA256).content() {
			return nil, errReadback
		}
		if _, duplicate := seen[got]; duplicate {
			return nil, errReadback
		}
		seen[got] = struct{}{}
	}
	return seen, nil
}
