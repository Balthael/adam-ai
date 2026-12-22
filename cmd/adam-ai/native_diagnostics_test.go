package main

import (
	"strings"
	"testing"
)

func TestManageToolStatusIsPassive(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	f := setupFlow{screen: "manage", agents: &agentSetup{}}
	if !f.coreKey("t") || f.screen != "verify" {
		t.Fatal("missing passive diagnostics")
	}
	text := strings.Join(f.lines, "\n")
	if !strings.Contains(text, "Burp Suite: not installed in PATH; Adapter pending; compatibility not verified") ||
		strings.Count(text, "not installed in PATH") != 7 || strings.Count(text, "Adapter pending") != 6 {
		t.Fatal(text)
	}
	t.Log("\n" + text)
}
