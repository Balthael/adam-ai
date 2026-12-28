package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
)

func TestDaybreakIsOptionalAndGlobal(t *testing.T) {
	const option = "OpenAI Daybreak Blue"
	x := newWizardFixture(t, 0)
	path := filepath.Join(x.home, ".config/opencode/opencode.jsonc")
	settings := func() (string, string) {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		program, _ := userSettings{1: {raw: string(b), ino: 1}}.daybreak()
		return string(b), program
	}
	run := func(toggle bool) {
		t.Helper()
		if toggle {
			x.choose(option)
		}
		x.choose("Continue")
		x.approve()
		x.want("Done!")
	}
	x.enter()
	x.want("[ ] " + option)
	run(false)
	if _, program := settings(); program != "" {
		t.Fatal("enabled without being chosen:", program)
	}
	x.choose("Main menu")
	x.choose("Start installation")
	run(true)
	raw, program := settings()
	if program != "daybreak_blue" || !strings.Contains(raw, "// retain user settings") || !strings.Contains(raw, "demo/keep") || !strings.Contains(raw, userID(playwrightMCP)) {
		t.Fatal("wrong or destructive change:", raw)
	}
	x.choose("Main menu")
	x.choose("Start installation")
	x.want("[x] " + option)
	run(false)
	if again, _ := settings(); again != raw {
		t.Fatal("a second run rewrote the settings")
	}
	x.choose("Main menu")
	x.choose("Start installation")
	run(true) // Turned off: the operator's settings are not undone.
	if again, _ := settings(); again != raw {
		t.Fatal("turning it off edited the settings")
	}
}

func TestDaybreakKeepsTheOperatorsChoice(t *testing.T) {
	home := mcpFixtureRoot(t)
	config := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(config, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(config, "opencode.json")
	for body, ok := range map[string]bool{
		`{"providers":{"openai":{"models":{"gpt-6-sol":{"disabled":true}}}}}`:                                                false,
		`{"providers":{"openai":{"models":{"gpt-6-sol":{"body":{"access_programs":{"cyber":"standard"}}}}}}}`:                false,
		`{"providers":{"openai":{"headers":{"X-Team":"a"},"models":{"gpt-6-sol":{"settings":{"reasoningEffort":"high"}}}}}}`: true,
		`{"model":"demo/keep"}`: true,
	} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		err := enableDaybreak(home, "")
		b, _ := os.ReadFile(path)
		if !ok {
			if err == nil || string(b) != body {
				t.Fatal("replaced an explicit value:", err, string(b))
			}
			continue
		}
		if err != nil || !userDaybreak(home, "") {
			t.Fatal(err, string(b))
		}
		doc, err := filemerge.UnmarshalJSONObject(b)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(body, "X-Team") && (!strings.Contains(string(b), "X-Team") || !strings.Contains(string(b), "reasoningEffort")) || strings.Contains(body, "demo/keep") && doc["model"] != "demo/keep" {
			t.Fatal("lost a setting:", string(b))
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := enableDaybreak(home, ""); err != nil || !userDaybreak(home, "") {
		t.Fatal("no settings file yet:", err)
	}
}
