package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

func inspectUserMCP(home, config, data, state, exe string, cwd func() (string, error), fetch fetchArchive) (*mcpPanel, error) {
	if !filepath.IsAbs(exe) || strings.ContainsAny(exe, "{}\n\r") {
		return nil, errors.New("cannot register this executable path")
	}
	cfg, e := projectpaths.UserMCP(home, config, false)
	if e != nil {
		return nil, e
	}
	defer cfg.Close()
	store, e := projectpaths.UserMCP(home, data, true)
	if e != nil {
		return nil, e
	}
	defer store.Close()
	if pathOverlap(cfg.Path(), store.Path()) {
		return nil, errors.New("OpenCode config and tool packages need separate directories")
	}
	var snap userSettings
	dir, e := cfg.Open(nil)
	if e == nil {
		snap, e = readUserSettings(dir)
		dir.Close()
	}
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	aliases := aliasInventory{}
	found, e := snap.registrationIndex(aliases)
	if e != nil {
		return nil, e
	}
	p := &mcpPanel{global: true, directory: cfg.Path(), aliases: aliases.lines()}
	for i := range integrationNames {
		status := "Not installed in user tool storage"
		switch {
		case i == burpMCP:
			status = "Not registered; Burp serves it at " + burpEndpoint
		case installedBundle(store.Path(), i):
			status = "Installed; not registered"
		}
		if v, ok := found[userID(i)]; ok {
			status = "Existing registration preserved"
			if m, ok := v.(map[string]any); ok && m["disabled"] == true {
				status += " / Disabled"
			}
			if snap.migrates(i) {
				status = "Registered by an earlier Adam version; this plan enables it"
			}
		}
		if i == burpMCP {
			status += ". Extension: " + burpInventory(home)
		}
		p.rows = append(p.rows, mcpRow{true, status})
	}
	p.check = func(ctx context.Context) []string {
		location, e := cwd()
		if e != nil {
			return []string{"Current OpenCode location unavailable."}
		}
		return checkMCPStatus(ctx, home, state, location, len(mcpIDs), userID)
	}
	p.apply = func(ctx context.Context) []string {
		out := []string{"User MCP installation result"}
		var ids []int
		for i, r := range p.rows {
			if !r.selected {
				continue
			}
			ids = append(ids, i)
		}
		if len(ids) == 0 {
			return append(out, "No operational components selected. Nothing written.")
		}
		if runtime.GOARCH != "amd64" {
			return append(out, "Pinned distributions require Linux amd64.")
		}
		if _, e := os.Stat("/usr/bin/bwrap"); e != nil && !slices.Equal(ids, []int{burpMCP}) {
			return append(out, "Missing /usr/bin/bwrap; no unsandboxed fallback.")
		}
		if _, _, e := snap.merge(ids, exe); e != nil {
			return append(out, e.Error())
		}
		// Core may have created the config directory after plan review.
		// Re-open it safely and compare both files before publishing.
		c, e := projectpaths.UserMCP(home, config, false)
		if e != nil {
			return append(out, e.Error())
		}
		defer c.Close()
		configFD, e := c.Open(privateMkdir)
		if e != nil {
			return append(out, e.Error())
		}
		defer configFD.Close()
		cur, e := readUserSettings(configFD)
		if e != nil || cur != snap {
			return append(out, "User settings changed; reopen the plan. Nothing registered.")
		}
		s, e := projectpaths.UserMCP(home, data, true)
		if e != nil {
			return append(out, e.Error())
		}
		defer s.Close()
		fd, e := s.Open(privateMkdir)
		if e != nil {
			return append(out, e.Error())
		}
		defer fd.Close()
		if e := unix.Flock(int(fd.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
			return append(out, "User package installation busy.")
		}
		base := fmt.Sprintf("/proc/self/fd/%d", fd.Fd())
		var ready []int
		var kept []string
		for _, i := range ids {
			if _, ok := found[userID(i)]; ok && !snap.migrates(i) {
				kept = append(kept, integrationNames[i])
			}
			if i == burpMCP {
				ready = append(ready, i)
				out = append(out, integrationNames[i]+": no package needed; Adam registers "+burpEndpoint,
					"In Burp: Extensions > BApp Store > MCP Server > Install, then check Enabled in the MCP tab.")
				continue
			}
			if e := installMCP(ctx, base, i, fetch); e != nil {
				out = append(out, integrationNames[i]+": not provisioned — "+e.Error())
				continue
			}
			ready = append(ready, i)
			out = append(out, integrationNames[i]+": package installed")
		}
		if len(ready) == 0 {
			return append(out, "No registrations added.")
		}
		if c.Check() != nil || s.Check() != nil {
			return append(out, "User paths changed; no registrations added.")
		}
		if e := installMCPGuard(configFD); e != nil {
			return append(out, "Not registered: "+e.Error())
		}
		if e := snap.publish(configFD, ready, exe); e != nil {
			return append(out, "Not registered: "+e.Error())
		}
		if len(kept) != 0 {
			out = append(out, "Existing registrations and their rules left unchanged: "+strings.Join(kept, ", "))
		}
		if len(kept) == len(ready) {
			return append(out, "Nothing new to register.")
		}
		return append(out, "New registrations are enabled. Restart OpenCode to connect them.",
			"Only Adam is offered their tools, and it asks you before a call. Update Core to give Adam the rules.")
	}
	return p, nil
}

func pathOverlap(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}
