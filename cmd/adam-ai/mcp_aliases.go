package main

import (
	"slices"
	"strings"
)

// Project only native registration names; command lines, URLs, environment
// and authentication settings are never part of the inventory.
type aliasInventory map[string]string

func safeAlias(s string) bool {
	return len(s) > 0 && len(s) <= 80 && strings.IndexFunc(s, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.')
	}) == -1
}

func (a aliasInventory) observe(name string, raw any, legacy bool) {
	entry, ok := raw.(map[string]any)
	if !ok || !safeAlias(name) || (entry["type"] != "local" && entry["type"] != "remote") {
		return
	}
	label := "Registered; connection not checked"
	if (!legacy && entry["disabled"] == true) || (legacy && entry["enabled"] == false) {
		label = "Registered / Disabled; connection not checked"
	}
	if prior, found := a[name]; found && prior != label {
		label = "Registered in multiple settings; effective state not checked"
	}
	a[name] = label
}

func (a aliasInventory) lines() []string {
	var out []string
	for name, label := range a {
		out = append(out, name+": "+label)
	}
	slices.Sort(out)
	return out
}
