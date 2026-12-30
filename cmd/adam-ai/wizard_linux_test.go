package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
	"golang.org/x/sys/unix"
)

// wizardFixture drives the product through Bubble Tea with arrow keys, Enter
// and Esc only, on the smallest common terminal.
type wizardFixture struct {
	t             *testing.T
	m             menu
	home, project string
}

func newWizardFixture(t *testing.T, group os.FileMode) *wizardFixture {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", "") // Never the operator's own choices.
	pace := stepPace
	stepPace = 0
	t.Cleanup(func() { stepPace = pace })
	root := mcpFixtureRoot(t)
	home, config, _ := globalMCPFixture(t, root, "/opt/fixture-adam")
	project := filepath.Join(home, "engagement")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{config: 0755, filepath.Join(config, "opencode.jsonc"): 0644, project: 0755} {
		if err := os.Chmod(path, mode|group); err != nil {
			t.Fatal(err)
		}
	}
	x := &wizardFixture{t: t, home: home, project: project}
	setup := func() *agentSetup {
		a := ecosystemSetup(func() (string, error) { return project, nil }, home, "", "")
		a.openUserMCP = func() (*mcpPanel, error) { return globalPanelOrError(home) }
		return a
	}
	x.m.setup.agents = setup()
	x.m.setup.agents.fresh = setup
	x.m.observed.found = true
	x.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	return x
}

const archiveChoice = "Add the evidence archive to this folder"

func globalPanelOrError(home string) (*mcpPanel, error) {
	return inspectUserMCP(home, "", "", "", "/opt/fixture-adam", func() (string, error) { return "", errors.New("no active project") }, failFetch)
}

func (x *wizardFixture) send(msg tea.Msg) {
	x.t.Helper()
	next, cmd := x.m.Update(msg)
	x.m = next.(menu)
	for n := 0; cmd != nil && n < 1000; n++ {
		out := cmd()
		if _, quit := out.(tea.QuitMsg); quit || out == nil {
			return
		}
		next, cmd = x.m.Update(out)
		x.m = next.(menu)
	}
}

func (x *wizardFixture) frame() string {
	x.t.Helper()
	s := ansi.Strip(x.m.View().Content)
	lines := strings.Split(s, "\n")
	if len(lines) > 24 {
		x.t.Fatalf("%d rows on a 24-row terminal:\n%s", len(lines), s)
	}
	for _, line := range lines {
		if lg.Width(line) > 80 {
			x.t.Fatalf("line wider than 80 columns: %q", line)
		}
	}
	return s
}

func (x *wizardFixture) want(parts ...string) string {
	x.t.Helper()
	s := x.frame()
	for _, p := range parts {
		if !strings.Contains(s, p) {
			x.t.Fatalf("missing %q in:\n%s", p, s)
		}
	}
	return s
}

func (x *wizardFixture) enter() { x.t.Helper(); x.send(tea.KeyPressMsg{Code: tea.KeyEnter}) }

// choose moves down to an option by its text and presses Enter.
func (x *wizardFixture) choose(label string) {
	x.t.Helper()
	for range 20 {
		for _, line := range strings.Split(x.frame(), "\n") {
			for _, cursor := range []string{"▸ ", "> "} {
				if i := strings.Index(line, cursor); i >= 0 && strings.Contains(line[i:], label) {
					x.enter()
					return
				}
			}
		}
		x.send(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	x.t.Fatalf("no option %q in:\n%s", label, x.frame())
}

// approve reads the whole plan before confirming it.
func (x *wizardFixture) approve() {
	x.t.Helper()
	for range 10 {
		if !strings.Contains(x.frame(), "Show more") {
			break
		}
		x.choose("Show more")
	}
	x.choose("Install")
}

func TestGuidedInstallWithArrowsAndEnter(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.want("Start installation")
	x.enter()
	x.want("Engram", "CodeGraph", "Playwright", "Burp", "Interactsh", "~/engagement", "▸ Continue")
	agent := filepath.Join(x.home, ".config/opencode/agents/adam-orchestrator.md")
	x.choose(archiveChoice)
	x.choose("Continue")
	x.want("Review")
	if _, err := os.Lstat(agent); !os.IsNotExist(err) {
		t.Fatal("written before approval")
	}
	x.approve()
	x.want("Done! Adam "+release+" is installed.", strings.Repeat("█", 30)+"  8 / 8  100%", "files installed",
		"✓ Engram: 3.7.2, registered", "✓ Burp Suite MCP: registered", "✓ "+guardStep+": installed", "MCP Server", "adam-orchestrator")
	for _, path := range []string{agent, filepath.Join(x.project, ".opencode/agents/adam-orchestrator.md"),
		filepath.Join(x.home, ".config/opencode/plugins", mcpGuardFile)} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range integrationNames {
		if !strings.Contains(string(raw), `"`+userID(i)+`"`) {
			t.Fatal("not registered:", userID(i))
		}
	}
	// A second run finds everything in place and changes nothing.
	x.choose("Main menu")
	x.choose("Start installation")
	x.choose("Continue")
	x.want("up to date")
	x.approve()
	s := x.want("Done! Adam "+release+" was already installed and nothing", "✓ Burp Suite MCP: already registered", "8 / 8  100%", "files, already up to date",
		"✓ Engram: 3.7.2, already up to date", "✓ "+guardStep+": already up to date")
	if strings.Contains(s, "kept as they are") || strings.Contains(s, "Updated:") || strings.Contains(s, "New:") {
		t.Fatal("an unchanged installation is not clear:\n" + s)
	}
	if again, _ := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc")); string(again) != string(raw) {
		t.Fatal("second run rewrote the settings")
	}
}

// An update says which files it replaced, which it added and which were current.
func TestGuidedUpdateNamesWhatChanged(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	released, err := os.ReadFile("testdata/adam-mcp-guard-v0.1.6-preview.11.ts")
	if err != nil {
		t.Fatal(err)
	}
	guard := filepath.Join(x.home, ".config/opencode/plugins", mcpGuardFile)
	if err := os.WriteFile(guard, released, 0600); err != nil {
		t.Fatal(err)
	}
	// This skill did not exist in the earlier version.
	skill := filepath.Join(x.home, ".config/opencode/skills/adam-scan-tools.md")
	var receipts []string
	_ = filepath.WalkDir(x.home, func(path string, _ os.DirEntry, _ error) error {
		if filepath.Base(path) == "adam-scan-tools.json" {
			receipts = append(receipts, path)
		}
		return nil
	})
	if len(receipts) != 1 {
		t.Fatal("receipts:", receipts)
	}
	for _, path := range append(receipts, skill) {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	x.choose("Main menu")
	x.choose("Start installation")
	x.choose("Continue")
	x.want("Adam for your user: update to "+release, "New: Scan Tools", guardStep+": update to "+release)
	w := x.m.setup.wiz
	w.userPlan.updated, w.userPlan.current = []string{"Web Assessment"}, w.userPlan.current-1
	x.approve()
	x.want("Done! Adam is updated to "+release+".", "7 / 7  100%", "✓ Adam agent and skills: 1 updated, 1 new, ", " unchanged",
		"✓ "+guardStep+": updated", "✓ Engram: 3.7.2, already up to date", "Updated: Web Assessment", "New: Scan Tools")
	if b, err := os.ReadFile(guard); err != nil || string(b) != mcpGuard {
		t.Fatal("the plugin was not updated", err)
	}
	if _, err := os.Stat(skill); err != nil {
		t.Fatal(err)
	}
}

// Found by an independent review: each of these changed something, or did not,
// and the result said otherwise.
func TestResultNeverHidesAChange(t *testing.T) {
	const nothing = "nothing needed a change"
	const route = "Send Playwright through Burp"
	old, err := os.ReadFile("testdata/adam-mcp-guard-v0.1.6-preview.11.ts")
	if err != nil {
		t.Fatal(err)
	}
	// run installs, changes the plugin or the settings, toggles some options and
	// installs again.
	run := func(t *testing.T, prepare func(x *wizardFixture, guard string), toggle ...string) (*wizardFixture, string) {
		x := newWizardFixture(t, 0)
		x.enter()
		x.choose("Continue")
		x.approve()
		x.want("Done!")
		if prepare != nil {
			prepare(x, filepath.Join(x.home, ".config/opencode/plugins", mcpGuardFile))
		}
		x.choose("Main menu")
		x.choose("Start installation")
		for _, name := range toggle {
			x.choose(name)
		}
		x.choose("Continue")
		x.approve()
		return x, strings.Join(x.m.setup.lines, "\n")
	}
	write := func(body string) func(*wizardFixture, string) {
		return func(x *wizardFixture, guard string) {
			if err := os.WriteFile(guard, []byte(body), 0600); err != nil {
				x.t.Fatal(err)
			}
		}
	}
	for _, tt := range []struct {
		name    string
		prepare func(*wizardFixture, string)
		toggle  []string
		want    []string
		not     []string
		plugin  string
	}{
		{"the plugin without servers", write(string(old)), integrationNames, []string{"Done! Adam is updated to " + release, "✓ " + guardStep + ": updated"}, []string{nothing}, mcpGuard},
		{"the plugin with an unsafe package folder", func(x *wizardFixture, guard string) {
			write(string(old))(x, guard)
			tools := filepath.Join(x.home, ".local/share/adam-ai/mcp-tools")
			if os.Rename(tools, tools+"-moved") != nil || os.Symlink(tools+"-moved", tools) != nil {
				x.t.Fatal("no link")
			}
		}, integrationNames, []string{"Done! Adam is updated to " + release, "✓ " + guardStep + ": updated"}, []string{nothing}, mcpGuard},
		{"the plugin with settings that cannot be read", func(x *wizardFixture, guard string) {
			write(string(old))(x, guard)
			if err := os.WriteFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc"), []byte(`{"mcp":{"servers":[]}}`), 0600); err != nil {
				x.t.Fatal(err)
			}
		}, integrationNames, []string{"Done! Adam is updated to " + release, "✓ " + guardStep + ": updated"}, []string{nothing}, mcpGuard},
		{"the route with an edited plugin", write("// mine"), []string{route}, []string{"Completed with errors", "✗ Playwright: Not registered: plugins/"}, nil, "// mine"},
		{"an edited plugin without servers", write("// mine"), integrationNames, []string{guardStep + ": changed since it was installed: it is kept"}, []string{"updated"}, "// mine"},
		{"an edited plugin", write("// mine"), nil, []string{"Completed with errors", "✗ " + guardStep + ": plugins/" + mcpGuardFile}, []string{guardStep + ": " + notReached}, "// mine"},
		{"the route", nil, []string{route}, []string{"Done! Your changes were applied to Adam " + release, "already up to date; it now connects directly, not through Burp"}, []string{nothing, "updated to"}, mcpGuard},
		{"the archive alone", nil, []string{archiveChoice}, []string{"Done! Your changes were applied to Adam " + release, "✓ " + archiveStep}, []string{nothing, "updated to"}, mcpGuard},
		{"a server turned off by the operator", func(x *wizardFixture, _ string) {
			path := filepath.Join(x.home, ".config/opencode/opencode.jsonc")
			raw, err := os.ReadFile(path)
			if err != nil {
				x.t.Fatal(err)
			}
			at := strings.Index(string(raw), `"`+userID(burpMCP)+`"`)
			at += strings.Index(string(raw)[at:], "{") + 1
			if err := os.WriteFile(path, []byte(string(raw)[:at]+`"disabled": true,`+strings.Replace(string(raw)[at:], `"disabled": false,`, "", 1)), 0600); err != nil {
				x.t.Fatal(err)
			}
		}, nil, []string{"✓ Burp Suite MCP: already registered; turned off in your settings"}, nil, mcpGuard},
	} {
		t.Run(tt.name, func(t *testing.T) {
			x, s := run(t, tt.prepare, tt.toggle...)
			for _, part := range tt.want {
				if !strings.Contains(s, part) {
					t.Errorf("missing %q in:\n%s", part, s)
				}
			}
			for _, part := range tt.not {
				if strings.Contains(s, part) {
					t.Errorf("false %q in:\n%s", part, s)
				}
			}
			if b, err := os.ReadFile(filepath.Join(x.home, ".config/opencode/plugins", mcpGuardFile)); err != nil || string(b) != tt.plugin {
				t.Error("wrong plugin on disk", err)
			}
			// The route is beside the packages, so that folder has to be safe.
			if saved, _, err := savedBrowserProxy(x.home, ""); !strings.Contains(tt.name, "unsafe") && ((tt.name == "the route") == (saved == burpProxy) || err != nil) {
				t.Errorf("wrong route: %q %v", saved, err)
			}
		})
	}
}

// The bar also moves inside a long download.
func TestProgressCountsTheDownload(t *testing.T) {
	x := newWizardFixture(t, 0)
	if err := os.RemoveAll(filepath.Join(x.home, ".local/share/adam-ai/mcp-tools", bundleNames[0])); err != nil {
		t.Fatal(err)
	}
	body := strings.Repeat("x", 3<<20)
	p, err := inspectUserMCP(x.home, "", "", "", "/opt/fixture-adam", func() (string, error) { return "", errors.New("none") },
		func(context.Context, mcpArchive) (io.ReadCloser, error) {
			return sized{io.NopCloser(strings.NewReader(body)), int64(len(body))}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	last := 0.0
	p.load = func(i int, part float64, detail string) {
		if i != 0 || part < last || part > 1 {
			t.Fatal("wrong progress", i, part, last)
		}
		last = part
		seen = append(seen, detail)
	}
	p.apply(t.Context())
	if last != 1 || seen[len(seen)-1] != "downloading 1 of 1, 3 of 3 MB" {
		t.Fatal(last, seen[len(seen)-1])
	}
	failed := setupFlow{wiz: &wizard{steps: []wizardStep{{state: "ok"}, {state: "failed"}, {}}}}
	if failed.wizardProgress(); !strings.Contains(failed.lines[1], "1 / 3  33%") {
		t.Fatal("a failure counts as progress:", failed.lines[1])
	}
	f := setupFlow{wiz: &wizard{steps: []wizardStep{{name: "a", state: "ok"}, {name: "b", state: "running", part: .5, detail: "downloading"}, {name: "c"}}}}
	f.wizardProgress()
	if want := strings.Repeat("█", 15) + strings.Repeat("░", 15) + "  1 / 3  50%"; f.lines[1] != want {
		t.Fatalf("%q, expected %q", f.lines[1], want)
	}
}

func TestGuidedInstallHonorsTheSelection(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose("Interactsh")
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	raw, _ := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc"))
	if strings.Contains(string(raw), userID(interactshMCP)) || !strings.Contains(string(raw), userID(0)) {
		t.Fatal("selection ignored:", string(raw))
	}
	if _, err := os.Lstat(filepath.Join(x.project, ".opencode")); !os.IsNotExist(err) {
		t.Fatal("unselected project changed", err)
	}
}

func TestGuidedInstallCancelWritesNothing(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose("Continue")
	x.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	x.want("Continue")
	x.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	x.want("Start installation")
	for _, path := range []string{filepath.Join(x.home, ".config/opencode/agents"), filepath.Join(x.home, ".config/opencode/plugins"), filepath.Join(x.project, ".opencode")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("cancelled run wrote", path)
		}
	}
}

// umask 0002, the default for accounts with their own group, leaves these
// writable by that group.
func TestGuidedInstallOffersToFixGroupWrite(t *testing.T) {
	x := newWizardFixture(t, 0020)
	config := filepath.Join(x.home, ".config/opencode")
	modes := func() (out []os.FileMode) {
		for _, p := range []string{config, filepath.Join(config, "opencode.jsonc"), x.project} {
			st, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, st.Mode().Perm())
		}
		return
	}
	x.enter()
	x.choose(archiveChoice)
	x.choose("Continue")
	if !soleGroupMember(t) {
		x.want("writable by group")
		return
	}
	x.want("permissions", "~/.config/opencode  775 → 755", "opencode.jsonc  664 → 644", "~/engagement  775 → 755")
	x.choose("Back")
	if !slices.Equal(modes(), []os.FileMode{0775, 0664, 0775}) {
		t.Fatal("changed before approval", modes())
	}
	x.choose("Continue")
	x.choose("Fix")
	if !slices.Equal(modes(), []os.FileMode{0755, 0644, 0755}) {
		t.Fatal(modes())
	}
	x.approve()
	x.want("Done!")
}

func TestNoLetterIsOfferedAsAnAction(t *testing.T) {
	// Each path is the option opened on every screen, from the main menu.
	for want, path := range map[string][]string{
		"wiz-select":       {"Start installation"},
		"wiz-review":       {"Start installation", "Continue"},
		"core-host":        {"Advanced setup"},
		"mcp-list":         {"Advanced setup", "Project MCP"},
		"mcp-plan":         {"Advanced setup", "Project MCP", "Continue"},
		"core-scope":       {"Advanced setup", "Use OpenCode"},
		"core-start":       {"Advanced setup", "Use OpenCode", "Global"},
		"core-phases":      {"Advanced setup", "Use OpenCode", "Global", "Phase preferences"},
		"plan":             {"Advanced setup", "Use OpenCode", "Global", "Review plan"},
		"confirm":          {"Advanced setup", "Use OpenCode", "Global", "Review plan", "Install"},
		"result":           {"Advanced setup", "Use OpenCode", "Global", "Review plan", "Install", "Cancel"},
		"core-destination": {"Advanced setup", "Use OpenCode", "Project"},
		"manage":           {"Manage installation", "Use OpenCode", "Global"},
	} {
		t.Run(want, func(t *testing.T) {
			x := newWizardFixture(t, 0)
			for _, label := range path {
				x.choose(label)
			}
			if x.m.setup.screen != want {
				t.Fatalf("reached %q", x.m.setup.screen)
			}
			s := x.frame()
			for _, bad := range []string{"[Y]", "[N]", "[D]", "[T]", "[P]", "[M]", "[E]", "[I]", "[R]", "[V]", "Press Y", "Resize"} {
				if strings.Contains(s, bad) {
					t.Fatalf("%s offered:\n%s", bad, s)
				}
			}
		})
	}
}

// Before, a plan taller than the terminal could not be approved at all.
func TestAdvancedPlanIsApprovableOnASmallTerminal(t *testing.T) {
	x := newWizardFixture(t, 0)
	for _, label := range []string{"Advanced setup", "Use OpenCode", "Global", "Review plan", "Install"} {
		x.choose(label)
	}
	if x.m.setup.screen != "confirm" {
		t.Fatal(x.m.setup.screen)
	}
	agent := filepath.Join(x.home, ".config/opencode/agents/adam-orchestrator.md")
	x.want("Show more")
	x.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if _, err := os.Lstat(agent); !os.IsNotExist(err) {
		t.Fatal("approved before the whole plan was shown")
	}
	x.approve()
	x.want("User MCP installation result")
	if _, err := os.Stat(agent); err != nil {
		t.Fatal(err)
	}
}

func TestGuidedInstallReportsEachFailure(t *testing.T) {
	for _, tt := range []struct {
		name, want string
		change     func(*wizardFixture)
	}{
		{"download", "Playwright: unexpected download", func(x *wizardFixture) {
			if err := os.RemoveAll(filepath.Join(x.home, ".local/share/adam-ai/mcp-tools", bundleNames[2])); err != nil {
				t.Fatal(err)
			}
		}},
		{"no bubblewrap", "sudo apt install bubblewrap", func(x *wizardFixture) {
			fresh := x.m.setup.agents.fresh
			x.m.setup.agents.fresh = func() *agentSetup {
				a := fresh()
				a.openUserMCP = func() (*mcpPanel, error) {
					p, err := globalPanelOrError(x.home)
					if err == nil {
						p.missing = "bubblewrap is missing. Run: sudo apt install bubblewrap"
					}
					return p, err
				}
				return a
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			x := newWizardFixture(t, 0)
			tt.change(x)
			x.enter()
			x.choose("Continue")
			x.approve()
			x.want("Completed with errors", tt.want, "Try again")
			raw, _ := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc"))
			if !strings.Contains(string(raw), userID(burpMCP)) {
				t.Fatal("one failure stopped the servers that could be registered")
			}
			if strings.Contains(string(raw), userID(2)) {
				t.Fatal("registered a server that was not installed")
			}
			x.choose("Try again")
			x.want("Select components")
		})
	}
}

func TestGuidedInstallStopsOnAConflict(t *testing.T) {
	x := newWizardFixture(t, 0)
	foreign := filepath.Join(x.project, ".opencode/agents/adam-orchestrator.md")
	if err := os.MkdirAll(filepath.Dir(foreign), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	x.enter()
	x.choose("Continue")
	for strings.Contains(x.frame(), "Show more") {
		x.choose("Show more")
	}
	x.want("turn the evidence archive off")
	if strings.Contains(x.frame(), "▸ Install") {
		t.Fatal("a blocked plan can be approved")
	}
	x.choose("Back")
	x.choose(archiveChoice)
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	if b, _ := os.ReadFile(foreign); string(b) != "mine" {
		t.Fatal("foreign agent replaced")
	}
}

// One installation serves every folder: by default it writes nothing in the one
// where it runs, and an earlier installation there is kept up to date.
func TestGuidedInstallIsForEveryFolder(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	// Five servers, the browser route and the archive. The operator chooses the
	// model and its provider in OpenCode, not here.
	if s := x.want("[ ] " + archiveChoice); strings.Count(s, "[x] ")+strings.Count(s, "[ ] ") != len(integrationNames)+2 {
		t.Fatal("unexpected options:\n" + s)
	}
	x.choose("Continue")
	x.approve()
	x.want("Done!", "Run opencode in any folder")
	x.missing(filepath.Join(x.project, ".opencode"))
	b, err := os.ReadFile(filepath.Join(x.home, ".config/opencode/agents/adam-orchestrator.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`{"action":"edit","resource":"adam-work/*","effect":"ask"}`, `{"action":"adam_start_assessment","resource":"*","effect":"ask"}`} {
		if !strings.Contains(string(b), want) {
			t.Error("the user agent lacks", want)
		}
	}
	if raw, err := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc")); err != nil || strings.Contains(string(raw), `"providers"`) {
		t.Fatal("the installation changed a provider:", err, string(raw))
	}
	x.choose("Main menu")
	x.choose("Start installation")
	x.choose(archiveChoice)
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	x.choose("Main menu")
	x.choose("Start installation")
	x.want("[x] " + archiveChoice)
}

func (x *wizardFixture) missing(paths ...string) {
	x.t.Helper()
	for _, p := range paths {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			x.t.Fatal("written:", p, err)
		}
	}
}

// Cancelling while Core is being installed ends that transaction and starts
// nothing else.
func TestCancellingStopsTheInstallation(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose("Continue")
	w := x.m.setup.wiz
	apply := w.userPlan.apply
	w.userPlan.apply = func() error {
		err := apply()
		w.stop()
		return err
	}
	x.approve()
	x.want("Installation cancelled: 6 of 7", "✓ Adam agent and skills", "Engram: cancelled", "Try again")
	x.missing(filepath.Join(x.project, ".opencode"), filepath.Join(x.home, ".config/opencode/plugins"))
	raw, _ := os.ReadFile(filepath.Join(x.home, ".config/opencode/opencode.jsonc"))
	if strings.Contains(string(raw), "adam_user_") {
		t.Fatal("registered after cancelling")
	}
}

func TestCancellingADownloadRegistersNothing(t *testing.T) {
	x := newWizardFixture(t, 0)
	if err := os.RemoveAll(filepath.Join(x.home, ".local/share/adam-ai/mcp-tools", bundleNames[2])); err != nil {
		t.Fatal(err)
	}
	var w *wizard
	fresh := x.m.setup.agents.fresh
	x.m.setup.agents.fresh = func() *agentSetup {
		a := fresh()
		a.openUserMCP = func() (*mcpPanel, error) {
			return inspectUserMCP(x.home, "", "", "", "/opt/fixture-adam", func() (string, error) { return "", errors.New("none") },
				func(ctx context.Context, _ mcpArchive) (io.ReadCloser, error) {
					w.stop()
					return nil, ctx.Err()
				})
		}
		return a
	}
	x.enter()
	x.choose("Continue")
	w = x.m.setup.wiz
	x.approve()
	if s := x.want("Installation cancelled"); strings.Contains(s, "BApp Store") {
		t.Fatal("asks to set up Burp, which was not registered")
	}
	x.missing(filepath.Join(x.home, ".config/opencode/plugins"))
}

// Every approval needs the last row on screen, also with the hidden key and
// after the terminal changes size.
func TestNothingIsApprovedUnread(t *testing.T) {
	t.Run("permissions", func(t *testing.T) {
		if !soleGroupMember(t) {
			t.Skip("this account shares its group")
		}
		x := newWizardFixture(t, 0)
		var dirs []string
		for _, root := range []string{filepath.Join(x.home, ".config/opencode"), filepath.Join(x.project, ".opencode")} {
			for _, name := range []string{"agents", "skills", "commands", "plugins"} {
				dirs = append(dirs, filepath.Join(root, name))
			}
		}
		dirs = append(dirs, filepath.Join(x.home, ".local"), filepath.Join(x.home, ".local/share"), filepath.Join(x.home, ".config"), x.project)
		for _, dir := range dirs {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
		}
		for _, dir := range dirs {
			if err := os.Chmod(dir, 0775); err != nil {
				t.Fatal(err)
			}
		}
		x.enter()
		x.choose(archiveChoice)
		x.choose("Continue")
		if s := x.want("Fix folder permissions", "Show more"); strings.Contains(s, "Fix permissions and continue") {
			t.Fatal("approvable before every path was shown:", s)
		}
		x.choose("Show more")
		x.choose("Fix permissions")
		x.want("Review and confirm")
	})
	t.Run("server plan", func(t *testing.T) {
		x := newWizardFixture(t, 0)
		for _, label := range []string{"Manage installation", "Use OpenCode", "Global", "User MCP", "Continue"} {
			x.choose(label)
		}
		if x.m.setup.screen != "mcp-plan" {
			t.Fatal(x.m.setup.screen)
		}
		x.send(tea.WindowSizeMsg{Width: 80, Height: 20})
		if s := x.want("Show more"); strings.Contains(s, "Install selected") {
			t.Fatal(s)
		}
		x.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
		if x.m.setup.screen != "mcp-plan" {
			t.Fatal("approved unread")
		}
	})
	t.Run("resize", func(t *testing.T) {
		x := newWizardFixture(t, 0)
		for _, label := range []string{"Advanced setup", "Use OpenCode", "Global", "Review plan", "Install", "Show more"} {
			x.choose(label)
		}
		x.send(tea.WindowSizeMsg{Width: 80, Height: 23})
		if x.m.scroll != 0 {
			t.Fatal("the plan is not read again after its rows moved")
		}
	})
}

func TestResourcesChangedAfterTheReviewAreReported(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose(archiveChoice)
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	x.choose("Main menu")
	x.choose("Start installation")
	x.choose("Continue")
	if err := os.WriteFile(filepath.Join(x.project, ".opencode/agents/adam-orchestrator.md"), []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	x.approve()
	x.want("Completed with errors", archiveStep+": changed after the review")
}

// An explicit model saved earlier is not a new selection: updating must work
// without a running OpenCode service, and must keep it.
func TestGuidedUpdateKeepsConfiguredModels(t *testing.T) {
	x := newWizardFixture(t, 0)
	for _, choose := range []func(*agentSetup) (string, error){
		func(a *agentSetup) (string, error) { return a.selectUser() },
		func(a *agentSetup) (string, error) { return a.selectProject() },
	} {
		a := x.m.setup.agents.fresh()
		if _, err := choose(a); err != nil {
			t.Fatal(err)
		}
		a.detected = []string{"test/keep"}
		plan, err := a.review(routing.Preferences{Common: "test/keep"}, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := plan.apply(); err != nil {
			t.Fatal(err)
		}
	}
	x.enter()
	x.choose("Continue")
	x.approve()
	x.want("Done!")
	for _, root := range []string{filepath.Join(x.home, ".config/opencode"), filepath.Join(x.project, ".opencode")} {
		b, err := os.ReadFile(filepath.Join(root, "agents/adam-orchestrator.md"))
		if err != nil || !strings.Contains(string(b), `model: "test/keep"`) {
			t.Fatal("model lost in", root, err)
		}
	}
	// A new explicit model still needs the detected catalog.
	a := x.m.setup.agents.fresh()
	if _, err := a.selectProject(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.review(routing.Preferences{Common: "test/other"}, false); err == nil {
		t.Fatal("undetected model accepted")
	}
}

func TestHomeAndReadingPagesShowOnlyArrows(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}} {
		for _, page := range []string{"", "Advanced diagnostics", "About"} {
			x := newWizardFixture(t, 0)
			if page != "" {
				x.choose(page)
			}
			x.m.width, x.m.height = size[0], size[1]
			s := x.frame()
			for _, bad := range []string{"/k", "/j", "q quit", "b back", " q"} {
				if strings.Contains(s, bad) {
					t.Fatalf("%q offered on %q:\n%s", bad, page, s)
				}
			}
		}
	}
}

func TestLaboratoryApprovalTitleIsUnchanged(t *testing.T) {
	f := setupFlow{agents: &agentSetup{}}
	f.corePlan(setupPlan{workspace: "/workspace"}, false, true)
	if f.lines[0] != "Installation Plan  /  Human approval" {
		t.Fatal(f.lines[0])
	}
}

func TestTryAgainKeepsTheSelection(t *testing.T) {
	x := newWizardFixture(t, 0)
	if err := os.RemoveAll(filepath.Join(x.home, ".local/share/adam-ai/mcp-tools", bundleNames[2])); err != nil {
		t.Fatal(err)
	}
	x.enter()
	x.choose("Interactsh")
	x.choose("Continue")
	x.approve()
	x.want("Completed with errors")
	x.choose("Try again")
	x.want("[ ] Interactsh", "[x] Engram", "▸ Continue")
}

func TestContinueIsFocusedOnAShortTerminal(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.send(tea.WindowSizeMsg{Width: 60, Height: 12})
	x.enter()
	x.want("▸ Continue")
	x.enter()
	if x.m.setup.screen != "wiz-review" {
		t.Fatal(x.m.setup.screen)
	}
}

type fullDisk struct{}

func (fullDisk) Read([]byte) (int, error) { return 0, unix.ENOSPC }
func (fullDisk) Close() error             { return nil }

func TestAPackageSaysWhetherItIsNewOrUpdated(t *testing.T) {
	base := t.TempDir()
	check := func(want string) {
		t.Helper()
		if version, did := packageChange(base, playwrightMCP); version != "0.0.88" || did != want {
			t.Fatalf("%s %s, expected %s", version, did, want)
		}
	}
	check("installed")
	if err := os.Mkdir(filepath.Join(base, "playwright-0.0.80"), 0700); err != nil {
		t.Fatal(err)
	}
	check("updated")
}

func TestAFullDiskIsNamed(t *testing.T) {
	err := installMCP(t.Context(), t.TempDir(), playwrightMCP, func(context.Context, mcpArchive) (io.ReadCloser, error) { return fullDisk{}, nil })
	if err == nil || !strings.Contains(err.Error(), "disk space") {
		t.Fatal(err)
	}
	if diskFull(t.TempDir(), errors.New("incomplete browser archive")) {
		t.Fatal("another failure blamed on the disk")
	}
}

func TestTheResultIsReadBeforeLeaving(t *testing.T) {
	x := newWizardFixture(t, 0)
	x.enter()
	x.choose(archiveChoice)
	x.choose("Continue")
	x.approve()
	x.send(tea.WindowSizeMsg{Width: 80, Height: 20})
	x.want("▸ Show more")
	x.enter()
	x.want("Choose the adam-orchestrator agent.", "▸ Exit")
}

func failFetch(context.Context, mcpArchive) (io.ReadCloser, error) {
	return nil, errors.New("unexpected download")
}

func soleGroupMember(t *testing.T) bool {
	t.Helper()
	return projectpaths.PrivateGroup()
}
