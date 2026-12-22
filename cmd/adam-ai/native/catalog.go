// Package native describes local tools. Inventory entries are data, not launchers.
package native

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

const FixtureCapability = "fixture.http.read"

type Capability struct {
	ID, Description, Operation, Provider        string
	Requires, Restriction, Permission, Approval string
	Names                                       []string
	Pending                                     bool
}

func Catalog() []Capability {
	return []Capability{
		{FixtureCapability, "Read the laboratory's fixed HTTP response", "get-fixture", "curl", "Pinned executable with HTTP and UnixSockets", "Private synthetic service only", "lab-operator", "One request, one use", []string{"curl"}, false},
		pending("network.inventory", "Network inventory", "Nmap", "nmap"),
		pending("web.identification", "Web identification", "WhatWeb", "whatweb"),
		pending("template.assessment", "Template assessment", "Nuclei", "nuclei"),
		pending("tls.assessment", "TLS assessment", "TestSSL", "testssl.sh", "testssl"),
		pending("network.assessment", "Network assessment", "NetExec", "nxc", "netexec", "NetExec"),
		pending("web.response.evidence", "Review operator-selected HTTP response excerpts", "Burp Suite", "burpsuite"),
	}
}

func pending(id, description, provider string, names ...string) Capability {
	return Capability{id, description, "none", provider, "No implemented provider", "Inventory only", "none", "Not approvable", names, true}
}

type Observation struct {
	Capability
	Detected, Available bool
	Compatibility       string
}

// Discover never invokes a found executable, even to ask for its version.
func Discover(ctx context.Context) []Observation {
	catalog := Catalog()
	var names []string
	for _, item := range catalog {
		names = append(names, item.Names...)
	}
	found := system.DetectTools(ctx, names)
	var out []Observation
	for _, item := range catalog {
		o := Observation{Capability: item, Compatibility: "not verified"}
		for _, name := range item.Names {
			o.Detected = o.Detected || found[name].Installed
		}
		if !item.Pending && o.Detected {
			// An unrelated PATH entry remains unverified even when a system
			// copy is present. Never open or run the PATH entry itself.
			if p, err := filepath.EvalSymlinks(found["curl"].Path); err == nil && p == systemCurl {
				f, state, _ := InspectCurl(false)
				if f != nil {
					f.Close()
				}
				o.Compatibility = state.Compatibility
			}
		}
		out = append(out, o)
	}
	return out
}

func Diagnostics() []string {
	lines := []string{"Native tools  /  passive diagnostics", "No executable was run. No installation or execution is offered here."}
	for _, o := range Discover(context.Background()) {
		lines = append(lines, fmt.Sprintf("%s: %s", o.Provider, o.Status()))
	}
	return lines
}
