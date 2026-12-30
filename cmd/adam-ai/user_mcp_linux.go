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
	p := &mcpPanel{global: true, directory: cfg.Path(), aliases: aliases.lines(), guard: guardChange(cfg.Path())}
	if _, e := os.Stat("/usr/bin/bwrap"); e != nil {
		p.missing = "bubblewrap is missing, so only Burp can be registered. Run: sudo apt install bubblewrap"
	}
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
		p.rows = append(p.rows, mcpRow{selected: true, state: status, ready: i == burpMCP || installedBundle(store.Path(), i)})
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
		p.failed, p.kept, p.guard, p.refused, p.changed, p.updated = "", nil, "", "", false, false
		stop := func(reason string) []string {
			p.failed = reason
			return append(out, reason)
		}
		step := func(i int, state, detail string) {
			if p.step != nil {
				p.step(i, state, detail)
			}
		}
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
			return stop("Pinned distributions require Linux amd64.")
		}
		if _, _, e := snap.merge(ids, exe); e != nil {
			return stop(e.Error())
		}
		// Core may have created the config directory after plan review.
		// Re-open it safely and compare both files before publishing.
		c, e := projectpaths.UserMCP(home, config, false)
		if e != nil {
			return stop(e.Error())
		}
		defer c.Close()
		configFD, e := c.Open(privateMkdir)
		if e != nil {
			return stop(e.Error())
		}
		defer configFD.Close()
		cur, e := readUserSettings(configFD)
		if e != nil || cur != snap {
			return stop("User settings changed; reopen the plan. Nothing registered.")
		}
		s, e := projectpaths.UserMCP(home, data, true)
		if e != nil {
			return stop(e.Error())
		}
		defer s.Close()
		fd, e := s.Open(privateMkdir)
		if e != nil {
			return stop(e.Error())
		}
		defer fd.Close()
		if e := unix.Flock(int(fd.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
			return stop("User package installation busy.")
		}
		base := fmt.Sprintf("/proc/self/fd/%d", fd.Fd())
		var ready []int
		fresh := 0
		done := map[int]string{}
		for _, i := range ids {
			_, kept := found[userID(i)]
			kept = kept && !snap.migrates(i)
			registered := func(version, did string) {
				ready = append(ready, i)
				state := "already registered"
				if kept {
					p.kept = append(p.kept, integrationNames[i])
				} else {
					fresh++
					state = "registered"
				}
				p.changed, p.updated = p.changed || !kept || did != upToDate, p.updated || did == "updated"
				switch {
				case version == "":
				case did == upToDate && !kept:
					state = version + ", registered"
				default:
					state = version + ", " + did
				}
				if strings.Contains(p.rows[i].state, " / Disabled") {
					state += "; turned off in your settings"
				}
				done[i] = state
				step(i, "ok", state)
			}
			step(i, "running", "")
			if i == burpMCP {
				registered("", upToDate)
				out = append(out, integrationNames[i]+": no package needed; Adam registers "+burpEndpoint,
					"In Burp: Extensions > BApp Store > MCP Server > Install, then check Enabled in the MCP tab.")
				continue
			}
			var e error
			version, did := packageChange(base, i)
			if ctx.Err() != nil {
				e = errors.New("cancelled")
			} else if p.missing != "" {
				e = errors.New(p.missing)
			} else {
				e = installMCP(ctx, base, i, metered(fetch, len(mcpPackages[i]), func(part float64, detail string) {
					if p.load != nil {
						p.load(i, part, detail)
					}
				}))
			}
			if e != nil {
				out = append(out, integrationNames[i]+": not provisioned — "+e.Error())
				step(i, "failed", e.Error())
				continue
			}
			registered(version, did)
			out = append(out, integrationNames[i]+": package installed")
		}
		if ctx.Err() != nil {
			return stop("Installation cancelled; no servers were registered.")
		}
		if len(ready) == 0 {
			return stop("No registrations added.")
		}
		if c.Check() != nil || s.Check() != nil {
			return stop("User paths changed; no registrations added.")
		}
		if e := p.installPlugin(configFD); e != nil {
			return stop("Not registered: " + e.Error())
		}
		if p.proxy != nil && slices.Contains(ready, playwrightMCP) {
			before, chosen, _ := readBrowserProxy(base)
			if e := saveBrowserProxy(base, *p.proxy); e != nil {
				return stop("Not registered: the browser route could not be saved: " + e.Error())
			}
			if now, _, _ := readBrowserProxy(base); !chosen || now != before {
				p.changed = true
				route := "connects directly, not through Burp"
				if now != "" {
					route = "goes through Burp at " + now
				}
				step(playwrightMCP, "ok", done[playwrightMCP]+"; it now "+route)
			}
		}
		if e := snap.publish(configFD, ready, exe); e != nil {
			return stop("Not registered: " + e.Error())
		}
		if len(p.kept) != 0 {
			out = append(out, "Existing registrations and their rules left unchanged: "+strings.Join(p.kept, ", "))
		}
		if fresh == 0 {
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
