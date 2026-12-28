package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"golang.org/x/sys/unix"
)

type localMCP struct {
	Type     string   `json:"type"`
	Command  []string `json:"command"`
	Disabled bool     `json:"disabled"`
	CodeMode bool     `json:"codemode"`
	// Milliseconds, only where the host default is too short.
	Timeout map[string]int `json:"timeout,omitempty"`
}

// The first three also exist per project. Burp and Interactsh are registered
// once per user.
var mcpIDs = []string{"engram", "codegraph", "playwright", "burp", "interactsh"}

const (
	projectMCPs   = 3
	burpMCP       = 3
	interactshMCP = 4
	playwrightMCP = 2

	// burpEndpoint is the default Streamable HTTP address of PortSwigger's
	// MCP extension. Adam never starts Burp or loads the extension.
	burpEndpoint = "http://127.0.0.1:9876/mcp"
)

type remoteMCP struct {
	Type     string `json:"type"`
	URL      string `json:"url"`
	OAuth    bool   `json:"oauth"`
	Disabled bool   `json:"disabled"`
	CodeMode bool   `json:"codemode"`
}

// The user server also recovers context, corrects entries, settles conflicts and
// leaves a summary. A project registration stores its arguments in the settings
// and keeps the earlier list.
const (
	projectMemoryTools = "--tools=mem_save,mem_search,mem_get_observation"
	userMemoryTools    = projectMemoryTools + ",mem_context,mem_session_summary,mem_update,mem_judge"
)

func serverID(i int, key string) string { return "adam_" + mcpIDs[i] + "_" + key[:12] }

func nativeMCP(i int, source, base, key string) localMCP {
	return isolatedMCP(i, source, base, base, key)
}

func isolatedMCP(i int, source, packages, base, key string) localMCP {
	cmd := []string{"/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
		"--setenv", "PATH", "/usr/bin", "--setenv", "HOME", "/tmp", "--tmpfs", "/tmp", "--dev", "/dev", "--proc", "/proc"}
	pkg := filepath.Join(packages, bundleNames[i])
	if i != 0 {
		cmd = append(cmd, "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin")
	}
	switch i {
	case 0:
		cmd = append(cmd, "--ro-bind", filepath.Join(pkg, "engram"), "/engram", "--bind", filepath.Join(base, "memory"), "/memory",
			"--setenv", "ENGRAM_DATA_DIR", "/memory", "--setenv", "ENGRAM_NO_UPDATE_CHECK", "1", "--dir", "/work", "--chdir", "/work",
			"/engram", "mcp", projectMemoryTools, "--project", "adam-"+key)
	case 1:
		cmd = append(cmd, "--ro-bind", pkg, "/tool", "--overlay-src", source, "--tmp-overlay", "/work", "--bind", filepath.Join(base, "index"), "/work/.codegraph",
			"--setenv", "CODEGRAPH_NO_DAEMON", "1", "--setenv", "CODEGRAPH_TELEMETRY", "0", "--chdir", "/work", "/tool/bin/codegraph", "serve", "--mcp", "--no-watch", "--path", "/work")
	case 2:
		cmd = append(cmd, "--ro-bind", pkg, "/tool", "--dir", "/work",
			"--ro-bind-try", "/etc/fonts", "/etc/fonts", "--chdir", "/work", "/tool/bin/node", "/tool/node_modules/@playwright/mcp/cli.js",
			"--browser", "firefox", "--headless", "--isolated", "--executable-path", "/tool/browser/firefox")
	}
	return localMCP{Type: "local", Command: cmd}
}

// Detect the official BApp entry point, not a running listener or burpsuite
// on PATH. No extension class is loaded. Nonstandard installations can name
// a JAR explicitly; the only inspected data is its ZIP directory.
func burpInventory(home string) string {
	f := os.Getenv("ADAM_BURP_MCP_JAR")
	if f == "" {
		f = filepath.Join(home, ".BurpSuite", "bapps", "9952290f04ed4f628e624d0aa9dccebc", "burp-mcp-all.jar")
	}
	if !filepath.IsAbs(f) {
		return "Pending verification: JAR path is not absolute"
	}
	fd, err := unix.Openat2(unix.AT_FDCWD, f, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS})
	if errors.Is(err, os.ErrNotExist) {
		return "Not installed at the inspected BApp path; built-in Burp MCP not checked"
	}
	if err != nil {
		return "Pending verification: JAR unavailable"
	}
	in := os.NewFile(uintptr(fd), "BApp")
	defer in.Close()
	st, err := in.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 64<<20 {
		return "Pending verification: unexpected JAR"
	}
	z, err := zip.NewReader(in, st.Size())
	if err == nil {
		for _, f := range z.File {
			if f.Name == "net/portswigger/mcp/ExtensionBase.class" {
				return "Installed: extension artifact detected; activation unknown"
			}
		}
	}
	return "Pending verification: extension class not found"
}

// Publish complete bytes without replacing anything. All calls are relative
// to a checked private directory or the held project-root descriptor.
func publishMCP(dir, name string, b []byte) error {
	tmp, err := os.CreateTemp(dir, ".adam-mcp-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(b); err == nil {
		err = tmp.Sync()
	}
	cerr := tmp.Close()
	if err != nil {
		return err
	}
	if cerr != nil {
		return cerr
	}
	return os.Link(tmp.Name(), filepath.Join(dir, name))
}

func readMCPFile(dir, name string) ([]byte, error) {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return nil, errors.New("not a bounded regular settings file")
	}
	return io.ReadAll(io.LimitReader(f, 1<<20+1))
}

// Match only exact server IDs in this project's two native settings layers.
// Read at most four bounded files; never search a parent or a user profile.
func existingMCP(root *os.File) (map[string]map[string]any, error) {
	return projectRegistrations(root, nil)
}

func projectRegistrations(root *os.File, aliases aliasInventory) (map[string]map[string]any, error) {
	found := map[string]map[string]any{}
	dirs := []string{fmt.Sprintf("/proc/self/fd/%d", root.Fd())}
	fd, err := unix.Openat(int(root.Fd()), ".opencode", projectpaths.DirectoryFlags, 0)
	if err == nil {
		defer unix.Close(fd)
		dirs = append(dirs, fmt.Sprintf("/proc/self/fd/%d", fd))
	} else if !errors.Is(err, unix.ENOENT) {
		return nil, err
	}
	for _, d := range dirs {
		for _, file := range []string{"opencode.json", "opencode.jsonc"} {
			b, e := readMCPFile(d, file)
			if os.IsNotExist(e) {
				continue
			}
			if e != nil {
				return nil, e
			}
			if e = filemerge.RejectDuplicateJSONKeys(b); e != nil {
				return nil, e
			}
			doc, e := filemerge.UnmarshalJSONObject(b)
			if e != nil {
				return nil, e
			}
			mcp, _ := doc["mcp"].(map[string]any)
			native, _ := mcp["servers"].(map[string]any)
			for name, raw := range mcp {
				if aliases != nil && name != "servers" {
					aliases.observe(name, raw, true)
				}
				if strings.HasPrefix(name, "adam_") {
					found[name] = nil
				}
			}
			for name, raw := range native {
				if aliases != nil {
					aliases.observe(name, raw, false)
				}
				if strings.HasPrefix(name, "adam_") {
					entry, _ := raw.(map[string]any)
					found[name] = entry
				}
			}
		}
	}
	return found, nil
}

// Never rewrite foreign JSON/JSONC, permissions, model choices or skills. Use
// a vacant native config layer, or reuse exactly the same bytes idempotently.
func projectMCPFile(root *os.File, content []byte) (string, error) {
	base := fmt.Sprintf("/proc/self/fd/%d", root.Fd())
	slot := func(dir, name string) (bool, error) {
		for _, file := range []string{"opencode.json", "opencode.jsonc"} {
			b, err := readMCPFile(dir, file)
			if err == nil && file == name && bytes.Equal(b, content) {
				return true, nil
			}
			if !os.IsNotExist(err) {
				return false, nil
			}
		}
		return true, publishMCP(dir, name, content)
	}
	if ok, err := slot(base, "opencode.json"); ok {
		return "opencode.json", err
	}
	// Existing direct project settings remain byte-for-byte unchanged.
	if err := unix.Mkdirat(int(root.Fd()), ".opencode", 0700); err != nil && err != unix.EEXIST {
		return "", err
	}
	fd, err := unix.Openat(int(root.Fd()), ".opencode", projectpaths.DirectoryFlags, 0)
	if err != nil {
		return "", err
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Uid != uint32(os.Geteuid()) || st.Mode&0022 != 0 {
		return "", errors.New("unsafe .opencode directory")
	}
	if ok, err := slot(fmt.Sprintf("/proc/self/fd/%d", fd), "opencode.json"); ok {
		return ".opencode/opencode.json", err
	}
	return "", errors.New("both native config locations are occupied; no existing settings replaced")
}

func inspectMCP(dir, home, state string) (*mcpPanel, error) {
	return inspectMCPWith(dir, home, state, publicArchive)
}

func inspectMCPWith(dir, home, state string, fetch fetchArchive) (*mcpPanel, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if strings.ContainsAny(dir+home+state+data, "{}") {
		return nil, errors.New("paths cannot contain OpenCode substitution markers")
	}
	roots, err := projectpaths.Open(dir, home, data, state)
	if err != nil {
		return nil, err
	}
	defer roots.Close()
	tree, err := roots.Data("mcp-v013")
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	key, base := roots.Key(), tree.Path()
	w, err := roots.Workspace()
	if err != nil {
		return nil, err
	}
	reviewed, err := w.Stat()
	aliases := aliasInventory{}
	configured, settingsErr := projectRegistrations(w, aliases)
	w.Close()
	if err != nil {
		return nil, err
	}
	p := &mcpPanel{directory: dir}
	if settingsErr == nil {
		p.aliases = aliases.lines()
	} else {
		p.aliases = []string{"Registration inventory unavailable: local settings unreadable or ambiguous."}
	}
	for i := range integrationNames {
		label := "Not installed in this project's tool store"
		switch {
		case i == 3:
			label = "Registered once per user, in the global plan"
		case i == 4:
			label = "Registered once per user, in the global plan"
		case settingsErr == nil && configured[serverID(i, key)] != nil:
			label = "Configured; connection not checked"
			if off, _ := configured[serverID(i, key)]["disabled"].(bool); off {
				label = "Configured / Disabled; connection not checked"
			}
			if !installedBundle(base, i) {
				label += "; Adam dependency not installed"
			}
		case installedBundle(base, i):
			label = "Installed; host connection not checked"
		}
		p.rows = append(p.rows, mcpRow{selected: true, state: label})
	}
	p.check = func(ctx context.Context) []string {
		return checkMCPStatus(ctx, home, state, dir, projectMCPs, func(i int) string { return serverID(i, key) })
	}
	p.apply = func(ctx context.Context) []string {
		out := []string{"Project integration result"}
		var selected []int
		for i, r := range p.rows {
			if !r.selected {
				continue
			}
			if i >= 3 {
				out = append(out, integrationNames[i]+": "+r.state)
				continue
			}
			selected = append(selected, i)
		}
		if len(selected) == 0 {
			return append(out, "No operational components selected. Nothing written.")
		}
		if runtime.GOARCH != "amd64" {
			return append(out, "Pinned distributions require Linux amd64; nothing written.")
		}
		if _, err := os.Stat("/usr/bin/bwrap"); err != nil {
			return append(out, "Missing /usr/bin/bwrap. No unsandboxed fallback.")
		}
		r, err := projectpaths.Open(dir, home, data, state)
		if err != nil {
			return append(out, "Project roots changed; reopen.")
		}
		defer r.Close()
		ws, err := r.Workspace()
		if err != nil {
			return append(out, "Project changed; reopen.")
		}
		defer ws.Close()
		if cur, e := ws.Stat(); e != nil || !os.SameFile(cur, reviewed) {
			return append(out, "Project changed; reopen.")
		}
		t, err := r.Data("mcp-v013")
		if err != nil {
			return append(out, "Private project store unavailable.")
		}
		defer t.Close()
		store, err := t.Open(func(parent *os.File, n string) error { return unix.Mkdirat(int(parent.Fd()), n, 0700) })
		if err != nil {
			return append(out, "Cannot create private project store.")
		}
		defer store.Close()
		pinned := fmt.Sprintf("/proc/self/fd/%d", store.Fd())
		if err := unix.Flock(int(store.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
			return append(out, "Another integration install is active.")
		}
		servers := map[string]localMCP{}
		for _, i := range selected {
			if err := installMCP(ctx, pinned, i, fetch); err != nil {
				out = append(out, integrationNames[i]+": not configured — "+err.Error())
				continue
			}
			entry := nativeMCP(i, dir, base, key)
			sub := []string{"memory", "index", ""}[i]
			subpath := filepath.Join(pinned, sub)
			if sub != "" {
				if err := os.Mkdir(subpath, 0700); err != nil && !os.IsExist(err) {
					out = append(out, integrationNames[i]+": private state unavailable")
					continue
				}
				if st, err := os.Lstat(subpath); err != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
					out = append(out, integrationNames[i]+": unsafe private state; preserved")
					continue
				}
			}
			if i == 1 {
				if err := r.Check(); err != nil {
					return append(out, "Project changed; reopen.")
				}
				{
					args := entry.Command[1:slices.Index(entry.Command, "serve")]
					action := []string{"sync", "/work"}
					if _, e := os.Lstat(filepath.Join(subpath, "codegraph.db")); os.IsNotExist(e) {
						action = []string{"init", "-y", "/work"}
					}
					cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
					cmd := exec.CommandContext(cctx, entry.Command[0], append(slices.Clone(args), action...)...)
					cmd.Env = []string{}
					cmd.WaitDelay = time.Second
					err := cmd.Run()
					cancel()
					if err != nil {
						out = append(out, "CodeGraph: installed; isolated indexing did not finish")
						continue
					}
				}
			}
			servers[serverID(i, key)] = entry
			out = append(out, integrationNames[i]+": installed")
		}
		if len(servers) == 0 {
			return out
		}
		if r.Check() != nil || t.Check() != nil {
			return append(out, "Project changed; no settings published.")
		}
		current, err := existingMCP(ws)
		if err != nil {
			return append(out, "Local settings unreadable or ambiguous. Dependencies retained; no settings changed.")
		}
		for _, i := range selected {
			name := serverID(i, key)
			if _, ok := current[name]; ok {
				delete(servers, name)
				out = append(out, integrationNames[i]+": existing native or legacy registration preserved; host status not verified")
			}
		}
		if len(servers) == 0 {
			return out
		}
		// Connecting is not authorization to call tools. Deny these exact
		// server names for every agent; Adam's definition asks per call.
		var permissions []map[string]string
		for i := range projectMCPs {
			name := serverID(i, key)
			if _, ok := servers[name]; ok {
				permissions = append(permissions, mcpDeny(name))
			}
		}
		raw, err := json.Marshal(map[string]any{"mcp": map[string]any{"servers": servers}, "permissions": permissions})
		if err == nil {
			raw, err = filemerge.MergeOpenCodeJSONCObjects([]byte("{}"), raw)
		}
		if err != nil {
			return append(out, "Could not encode OpenCode settings.")
		}
		where, err := projectMCPFile(ws, raw)
		if err != nil {
			return append(out, "Installed dependencies retained; not configured: "+err.Error())
		}
		return append(out, "Registered and enabled: "+where, "OpenCode connects them when it starts. These settings deny their tools to other agents; Adam asks before a call.")
	}
	return p, nil
}

func checkMCPStatus(ctx context.Context, home, state, dir string, count int, id func(int) string) []string {
	out := []string{"OpenCode status  /  " + dir}
	if roots, err := projectpaths.OpenPersonal(dir, home, os.Getenv("XDG_DATA_HOME"), state); err != nil {
		out = append(out, "Workspace not ready for Adam MCP: "+err.Error(), "From that directory run adam-ai --check-mcp-workspace.")
	} else {
		roots.Close()
	}
	statuses, err := activeServiceRead(home, state, true)(ctx, dir)
	if err != nil {
		return append(out, "Connection not verified. No OpenCode service was started.")
	}
	labels := map[string]string{"connected": "Connected", "disabled": "Configured / Disabled", "pending": "Configured / Pending", "failed": "Configured / Connection failed", "needs_auth": "Configured / Authentication required"}
	reported := aliasInventory{}
	for _, pair := range statuses {
		name, status, ok := strings.Cut(pair, "=")
		if ok && safeAlias(name) && labels[status] != "" {
			reported[name] = labels[status]
		}
	}
	for i := range count {
		status := "Not reported by host"
		if label, ok := reported[id(i)]; ok {
			status = label
			delete(reported, id(i))
		}
		out = append(out, integrationNames[i]+": "+status)
	}
	out = append(out, reported.lines()...)
	return append(out, "Host states are not tool grants or proof of vendor identity. No tool was called.")
}
