package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
func userEntry(i int, exe string) any {
	if i == burpMCP {
		return remoteMCP{Type: "remote", URL: burpEndpoint}
	}
	entry := localMCP{Type: "local", Command: []string{exe, "--user-mcp", mcpIDs[i]}}
	if mcpIDs[i] == "codegraph" {
		// It indexes the project before serving, for up to 90 seconds; the
		// host gives up after 30 by default.
		entry.Timeout = map[string]int{"startup": 120_000}
	}
	return entry
}

// mcpDeny hides a server's tools from every agent without its own later rule.
// Agent rules are evaluated after these, so Adam's definition can ask instead.
// A tool.use policy could not express that: it overrides every agent. A
// project can lift this rule, so installMCPGuard enforces it as well.
func mcpDeny(name string) map[string]string {
	return map[string]string{"action": name + "_*", "resource": "*", "effect": "deny"}
}

// priorPolicy is the hard denial written by v0.1.3 to v0.1.6-preview.1.
func priorPolicy(name string) map[string]any {
	return map[string]any{"action": "tool.use", "resource": name + "_*:*", "effect": "deny"}
}

// migrates reports an unedited registration from those versions: its exact
// disabled entry together with its exact policy, both in the file Adam writes.
// Anything else, including a server disabled by the operator, is preserved.
func (snap userSettings) migrates(i int) bool { return snap.priorIn(snap.target(), i) }

func (snap userSettings) priorIn(file, i int) bool {
	doc, e := filemerge.UnmarshalJSONObject([]byte(snap[file].raw))
	if e != nil || i >= projectMCPs {
		return false
	}
	name := userID(i)
	policies, _ := doc["policies"].([]any)
	if !containsRule(policies, priorPolicy(name)) {
		return false
	}
	mcp, _ := doc["mcp"].(map[string]any)
	servers, _ := mcp["servers"].(map[string]any)
	entry, _ := servers[name].(map[string]any)
	command, _ := entry["command"].([]any)
	if len(entry) != 4 || entry["type"] != "local" || entry["codemode"] != false || len(command) != 3 {
		return false
	}
	_, known := entry["disabled"].(bool)
	return known && command[1] == "--user-mcp" && command[2] == mcpIDs[i]
}

// target prefers opencode.jsonc, unless only opencode.json holds an earlier
// registration to enable. One update never spans both files.
func (snap userSettings) target() int {
	if snap[1].ino == 0 {
		return 0
	}
	for _, file := range []int{1, 0} {
		for i := range projectMCPs {
			if snap.priorIn(file, i) {
				return file
			}
		}
	}
	return 1
}

func containsRule(rules []any, want map[string]any) bool {
	return slices.ContainsFunc(rules, func(rule any) bool { return reflect.DeepEqual(rule, want) })
}

func ruleList(doc map[string]any, key string) ([]any, error) {
	raw, ok := doc[key]
	if !ok {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected %s; preserved", key)
	}
	return list, nil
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
	target := snap.target()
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
	policies, e := ruleList(doc, "policies")
	if e != nil {
		return 0, nil, e
	}
	permissions, e := ruleList(doc, "permissions")
	if e != nil {
		return 0, nil, e
	}
	servers := map[string]any{}
	migrated := false
	for _, i := range ids {
		name := userID(i)
		if _, ok := found[name]; ok {
			if !snap.migrates(i) {
				continue
			}
			migrated = true
			policies = slices.DeleteFunc(slices.Clone(policies), func(rule any) bool {
				return reflect.DeepEqual(rule, priorPolicy(name))
			})
		}
		servers[name] = userEntry(i, exe)
		for other := range found {
			normalized := strings.Map(func(r rune) rune {
				if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
					return r
				}
				return '_'
			}, other)
			if other != name && normalized == name || strings.HasPrefix(normalized, name+"_") {
				return 0, nil, errors.New("user MCP tool namespace already occupied; existing permissions preserved")
			}
		}
		deny := map[string]any{}
		for k, v := range mcpDeny(name) {
			deny[k] = v
		}
		// The last match wins, so an earlier copy may no longer be effective.
		permissions = append(slices.DeleteFunc(slices.Clone(permissions), func(rule any) bool {
			return reflect.DeepEqual(rule, deny)
		}), deny)
	}
	if len(servers) == 0 {
		return target, nil, nil
	}
	if target == 0 && snap[1].ino != 0 {
		// OpenCode reads opencode.jsonc after opencode.json, so its rules could
		// lift the denials written here.
		later, e := filemerge.UnmarshalJSONObject([]byte(snap[1].raw))
		if e != nil {
			return 0, nil, e
		}
		if later["permissions"] != nil || later["permission"] != nil {
			return 0, nil, errors.New("opencode.json holds earlier Adam registrations but opencode.jsonc sets permissions; merge both files, then reopen the plan")
		}
	}
	settings := map[string]any{"mcp": map[string]any{"servers": servers}, "permissions": permissions}
	if migrated {
		settings["policies"] = policies
	}
	overlay, e := json.Marshal(settings)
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
	return snap.write(dir, target, b)
}

// write replaces one settings file after checking that neither changed. The
// caller holds the lock.
func (snap userSettings) write(dir *os.File, target int, b []byte) error {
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
	current, e := readUserSettings(dir)
	if e != nil || current != snap {
		return errors.New("user settings changed; review again")
	}
	return os.Rename(f.Name(), filepath.Join(path, name))
}
