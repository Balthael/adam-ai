package intake

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUserCoreLifecycle(t *testing.T) {
	home := t.TempDir()
	if err := os.Chmod(home, 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(home, "custom-config")
	root := filepath.Join(config, "opencode")
	foreign := filepath.Join(root, "agents", "gentle-orchestrator.md")
	if err := os.MkdirAll(filepath.Dir(foreign), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	site, err := NewUserSite(home, config, "")
	if err != nil {
		t.Fatal(err)
	}
	reconcile := func(cfg CoreConfig, remove bool) {
		t.Helper()
		p, err := site.PreviewCore(cfg, remove)
		if err != nil || p.Conflict != "" {
			t.Fatalf("preview: %v %s", err, p.Conflict)
		}
		if err := site.ApplyCore(p, true); err != nil {
			t.Fatal(err)
		}
	}
	cfg := CoreConfig{Overrides: map[string]string{"Reporting": "example/report"}}
	reconcile(cfg, false)
	p, err := site.PreviewCore(cfg, false)
	if err != nil || !p.Verified || p.Changes() {
		t.Fatal("not an idempotent installation", err, p.Conflict)
	}
	agent := filepath.Join(root, "agents", "adam-orchestrator.md")
	body, err := os.ReadFile(agent)
	if err != nil || strings.Contains(string(body), "adam_propose_document") ||
		!strings.Contains(string(body), `"action":"*","resource":"*","effect":"deny"`) {
		t.Fatal("invalid permissions", err)
	}
	cfg.Common = "example/shared"
	reconcile(cfg, false)
	loaded, err := site.ReadCoreConfig()
	if err != nil || loaded.Common != cfg.Common || loaded.Overrides["Reporting"] != "example/report" {
		t.Fatal("preferences lost", err)
	}
	reconcile(cfg, true)
	if _, err := os.Stat(agent); !os.IsNotExist(err) {
		t.Fatal("owned agent survived removal", err)
	}
	if b, err := os.ReadFile(foreign); err != nil || string(b) != "unchanged" {
		t.Fatal("foreign agent changed")
	}
	if err := os.WriteFile(agent, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	p, err = site.PreviewCore(cfg, false)
	if err != nil || p.Conflict == "" || site.ApplyCore(p, true) == nil {
		t.Fatal("unowned destination not protected", err)
	}
}

func TestUserCoreRefusesScopeCollisions(t *testing.T) {
	for _, tc := range []struct{ file, contents string }{
		{"opencode.jsonc", "{\n// operator profile\n\"agents\":{\"adam-orchestrator\":{}},\n}"},
		{"skills/adam-finding-review/SKILL.md", "unmanaged procedure"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			home := t.TempDir()
			if err := os.Chmod(home, 0700); err != nil {
				t.Fatal(err)
			}
			site, err := NewUserSite(home, "", "")
			if err != nil {
				t.Fatal(err)
			}
			p, err := site.PreviewCore(CoreConfig{}, false)
			if err != nil || p.Conflict != "" {
				t.Fatal(err, p.Conflict)
			}
			path := filepath.Join(site.UserConfigRoot(), tc.file)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			if err := site.ApplyCore(p, true); err == nil {
				t.Fatal("stale plan applied")
			}
			fresh, err := site.PreviewCore(CoreConfig{}, false)
			if err != nil || fresh.Conflict == "" || fresh.Changes() {
				t.Fatal("expected conflict", err, fresh.Conflict)
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != tc.contents {
				t.Fatal("collision changed operator file")
			}
			if _, err := os.Stat(filepath.Join(home, ".local/state/adam-ai")); !os.IsNotExist(err) {
				t.Fatal("refused plan created state")
			}
		})
	}
}

func TestUserConfigConflictExplainsHostFile(t *testing.T) {
	for _, tc := range []struct{ name, cause, recovery string }{
		{"mode", "writable by group or others", "restrict write permissions"},
		{"link", "symbolic link", "regular file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			if err := os.Chmod(home, 0700); err != nil {
				t.Fatal(err)
			}
			site, err := NewUserSite(home, "", "")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(site.UserConfigRoot(), 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(site.UserConfigRoot(), "opencode.json")
			file := path
			if tc.name == "link" {
				file = filepath.Join(home, "dotfile.json")
				if err := os.Symlink(file, path); err != nil {
					t.Fatal(err)
				}
			}
			const contents = `{"agents":{"operator":{}}}`
			if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.name == "mode" {
				if err := os.Chmod(path, 0664); err != nil {
					t.Fatal(err)
				}
			}
			p, err := site.PreviewCore(CoreConfig{}, false)
			if err != nil || !strings.Contains(p.Conflict, path) || !strings.Contains(p.Conflict, tc.cause) ||
				!strings.Contains(p.Conflict, tc.recovery) || p.Changes() || site.ApplyCore(p, true) == nil {
				t.Fatalf("expected actionable refusal: %v, %q", err, p.Conflict)
			}
			if b, err := os.ReadFile(file); err != nil || string(b) != contents {
				t.Fatal("operator file changed")
			}
			if tc.name == "link" {
				if dst, err := os.Readlink(path); err != nil || dst != file {
					t.Fatal("operator link changed")
				}
			} else if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0664 {
				t.Fatal("operator mode changed")
			}
		})
	}
}
