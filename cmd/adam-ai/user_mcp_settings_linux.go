package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"golang.org/x/sys/unix"
)

var userSettingsNames = [2]string{"opencode.json", "opencode.jsonc"}

type userSetting struct {
	raw      string
	mode     os.FileMode
	ino, dev uint64
}
type userSettings [2]userSetting

func readUserSettings(dir *os.File) (userSettings, error) {
	var snap userSettings
	for n, name := range userSettingsNames {
		fd, e := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return snap, e
		}
		f := os.NewFile(uintptr(fd), name)
		defer f.Close()
		var st unix.Stat_t
		if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&07022 != 0 || st.Uid != uint32(os.Geteuid()) || st.Nlink != 1 || st.Size > 1<<20 {
			return snap, errors.New("unsafe user settings; preserved")
		}
		b, e := io.ReadAll(io.LimitReader(f, 1<<20+1))
		if e != nil || len(b) > 1<<20 {
			return snap, errors.New("user settings exceed read limit")
		}
		if e := filemerge.RejectDuplicateJSONKeys(b); e != nil {
			return snap, errors.New("ambiguous user settings; preserved")
		}
		if _, e := filemerge.UnmarshalJSONObject(b); e != nil {
			return snap, errors.New("invalid user settings; preserved")
		}
		snap[n] = userSetting{string(b), os.FileMode(st.Mode & 0777), st.Ino, uint64(st.Dev)}
	}
	return snap, nil
}

func userID(i int) string { return "adam_user_" + mcpIDs[i] }
func userEntry(i int, exe string) localMCP {
	return localMCP{Type: "local", Disabled: true, Command: []string{exe, "--user-mcp", mcpIDs[i]}}
}

// Preserve every existing registration (including a user's edits to Adam's
// defaults). Never append or change a policy for a foreign registration.
func (snap userSettings) registrations() (map[string]any, error) {
	return snap.registrationIndex(nil)
}

func (snap userSettings) registrationIndex(aliases aliasInventory) (map[string]any, error) {
	found := map[string]any{}
	for _, file := range snap {
		if file.ino == 0 {
			continue
		}
		doc, e := filemerge.UnmarshalJSONObject([]byte(file.raw))
		if e != nil {
			return nil, e
		}
		raw, ok := doc["mcp"]
		if !ok {
			continue
		}
		m, ok := raw.(map[string]any)
		if !ok {
			return nil, errors.New("unexpected mcp settings; preserved")
		}
		for k, v := range m {
			found[k] = v
			if aliases != nil && k != "servers" {
				aliases.observe(k, v, true)
			}
		}
		if raw, ok = m["servers"]; ok {
			servers, ok := raw.(map[string]any)
			if !ok {
				return nil, errors.New("unexpected mcp.servers settings; preserved")
			}
			for k, v := range servers {
				found[k] = v
				if aliases != nil {
					aliases.observe(k, v, false)
				}
			}
		}
	}
	return found, nil
}

func (snap userSettings) merge(ids []int, exe string) (int, []byte, error) {
	target := 0
	if snap[1].ino != 0 {
		target = 1
	}
	base := []byte(snap[target].raw)
	if snap[target].ino == 0 {
		base = []byte("{}")
	}
	found, e := snap.registrations()
	if e != nil {
		return 0, nil, e
	}
	doc, e := filemerge.UnmarshalJSONObject(base)
	if e != nil {
		return 0, nil, e
	}
	var policies []any
	if raw, ok := doc["policies"]; ok {
		policies, ok = raw.([]any)
		if !ok {
			return 0, nil, errors.New("unexpected policies; preserved")
		}
	}
	servers := map[string]localMCP{}
	for _, i := range ids {
		name := userID(i)
		if _, ok := found[name]; ok {
			continue
		}
		servers[name] = userEntry(i, exe)
		for other := range found {
			normalized := strings.Map(func(r rune) rune {
				if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
					return r
				}
				return '_'
			}, other)
			if normalized == name || strings.HasPrefix(normalized, name+"_") {
				return 0, nil, errors.New("user MCP tool namespace already occupied; existing permissions preserved")
			}
		}
		rule := map[string]any{"action": "tool.use", "resource": name + "_*:*", "effect": "deny"}
		exists := false
		for _, old := range policies {
			if reflect.DeepEqual(old, rule) {
				exists = true
				break
			}
		}
		if !exists {
			policies = append(policies, rule)
		}
	}
	if len(servers) == 0 {
		return target, nil, nil
	}
	overlay, e := json.Marshal(map[string]any{"mcp": map[string]any{"servers": servers}, "policies": policies})
	if e != nil {
		return 0, nil, e
	}
	b, e := filemerge.MergeOpenCodeJSONCObjects(base, overlay)
	if e != nil {
		return target, nil, fmt.Errorf("cannot safely merge %s; existing comments and settings preserved", userSettingsNames[target])
	}
	return target, b, nil
}

func (snap userSettings) publish(dir *os.File, ids []int, exe string) error {
	if e := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
		return errors.New("user settings busy; review again")
	}
	defer unix.Flock(int(dir.Fd()), unix.LOCK_UN)
	target, b, e := snap.merge(ids, exe)
	if e != nil {
		return e
	}
	current, e := readUserSettings(dir)
	if e != nil || current != snap {
		return errors.New("user settings changed; review again")
	}
	if b == nil {
		return nil
	}
	path := fmt.Sprintf("/proc/self/fd/%d", dir.Fd())
	name := userSettingsNames[target]
	if snap[target].ino == 0 {
		return publishMCP(path, name, b)
	}
	f, e := os.CreateTemp(path, ".adam-user-mcp-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, e = f.Write(b); e != nil {
		return e
	}
	if e = f.Chmod(snap[target].mode); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	current, e = readUserSettings(dir)
	if e != nil || current != snap {
		return errors.New("user settings changed; review again")
	}
	return os.Rename(f.Name(), filepath.Join(path, name))
}
