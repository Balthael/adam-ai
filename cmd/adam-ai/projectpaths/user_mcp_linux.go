package projectpaths

import "path/filepath"

// UserMCP opens only the fixed config or package destination, without
// consulting or creating a project. Mutable server data still uses Roots.Data.
func UserMCP(home, xdg string, packages bool) (*Tree, error) {
	if !canonical(home) {
		return nil, ErrUnsafe
	}
	h, err := capture(policy{path: home, ownedFrom: home})
	if err != nil {
		return nil, err
	}
	defer h.Close()
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
		if packages {
			xdg = filepath.Join(home, ".local", "share")
		}
	}
	if !canonical(xdg) || within(home, xdg) {
		return nil, ErrUnsafe
	}
	parent := filepath.Dir(xdg)
	if within(xdg, home) {
		parent = home
	}
	p := policy{path: filepath.Join(xdg, "opencode"), ownedFrom: xdg, mayCreateUnder: parent, outsideGit: true}
	if packages {
		p.privateFrom = filepath.Join(xdg, "adam-ai")
		p.path = filepath.Join(p.privateFrom, "mcp-tools")
	}
	return capture(p)
}
