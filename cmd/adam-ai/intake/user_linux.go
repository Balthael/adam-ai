package intake

import (
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"golang.org/x/sys/unix"
)

// Same ID, different native source: do not silently combine the operator's
// inline agent/command or directory skill with our Markdown definitions.
// Never resolve config substitutions, load providers, or write host settings.
func (s Site) checkUserConflicts(p *CorePlan) {
	if p.Conflict != "" {
		return
	}
	for _, part := range p.resources {
		if !strings.HasPrefix(part.resource.path, ".opencode/skills/") {
			continue
		}
		path := filepath.Join(s.userRoot, "skills", part.resource.id)
		n, err := s.inspectProjectDirectory(path, part.nodes)
		if err != nil || n.exists() {
			p.Conflict, p.Verified = "alternate skill directory; preserved: "+path, false
			return
		}
	}
	for _, part := range p.resources {
		if part.resource.id != core.OrchestratorID {
			continue
		}
		for _, name := range []string{"opencode.json", "opencode.jsonc"} {
			path := filepath.Join(s.userRoot, name)
			n, b, err := inspectPlanned(path, true, part.nodes)
			if err == nil && !n.exists() {
				continue
			}
			// Report only metadata from the no-follow inspection. Never echo
			// config contents, follow a dotfile link or change its permissions.
			if err != nil {
				switch {
				case n.Mode&unix.S_IFMT == unix.S_IFLNK:
					p.Conflict = "symbolic link preserved: " + path + ". Use a trusted profile with a regular file; Adam will not follow the link."
				case n.Mode&unix.S_IFMT == unix.S_IFREG && n.Mode&0022 != 0:
					p.Conflict = "configuration writable by group or others; preserved: " + path + ". Only for your own non-shared file, restrict write permissions and review a new plan; otherwise use a private profile."
				default:
					p.Conflict = "cannot verify user configuration; preserved: " + path
				}
				p.Verified = false
				return
			}
			cfg, err := filemerge.UnmarshalJSONObject(b)
			if err != nil {
				p.Conflict, p.Verified = "cannot verify user configuration; preserved: "+path, false
				return
			}
			for _, key := range []string{"agents", "agent", "commands", "command"} {
				table, _ := cfg[key].(map[string]any)
				id := httpReviewID
				if strings.HasPrefix(key, "agent") {
					id = core.OrchestratorID
				}
				if _, exists := table[id]; exists {
					p.Conflict, p.Verified = "inline definition of "+id+"; preserved: "+path, false
					return
				}
			}
		}
	}
}
