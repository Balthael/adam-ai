package intake

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func labSite(t *testing.T) Site {
	t.Helper()
	lab := t.TempDir()
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"workspace", "home"} {
		if err := os.Mkdir(filepath.Join(lab, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	s, err := NewSite(lab, lab+"/home", lab+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func preview(t *testing.T, s Site, remove bool) Plan {
	t.Helper()
	p, err := s.Preview(remove)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func mustApply(t *testing.T, s Site, remove bool) {
	t.Helper()
	if err := s.Apply(preview(t, s, remove), true); err != nil {
		t.Fatal(err)
	}
}
func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestReversibleProjectInstall(t *testing.T) {
	s := labSite(t)
	other := s.workspace + "/.opencode/keep"
	write(t, other, "operator")
	p := preview(t, s, false)
	for _, want := range []string{s.target(), s.receipt(), "absent", "SHA-256", "OpenCode", "Backup"} {
		if !strings.Contains(strings.Join(p.Lines(), "\n"), want) {
			t.Fatal(want, p.Lines())
		}
	}
	if err := s.Apply(p, false); err == nil {
		t.Fatal("cancelled approval accepted")
	}
	for _, path := range []string{s.workspace + "/.opencode/skills", s.home + "/.local"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("preview/cancel wrote to", path)
		}
	}
	mustApply(t, s, false)
	for _, p := range []string{s.target(), s.receipt()} {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != 0600 {
			t.Fatal(p, fi, err)
		}
	}
	got, err := os.ReadFile(s.target())
	if err != nil || string(got) != skill {
		t.Fatal("wrong content", err)
	}
	before, _ := os.Stat(s.receipt())
	mustApply(t, s, false)
	after, _ := os.Stat(s.receipt())
	if !os.SameFile(before, after) {
		t.Fatal("repeated installation replaced state")
	}
	r := preview(t, s, true)
	if err := s.Apply(r, false); err == nil {
		t.Fatal("unapproved removal")
	}
	mustApply(t, s, true)
	for _, p := range []string{s.target(), s.receipt(), s.workspace + "/.opencode/skills"} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatal("not removed", p)
		}
	}
	if b, _ := os.ReadFile(other); string(b) != "operator" {
		t.Fatal("other config changed")
	}
}
func TestRefuseForeignOrChangedResources(t *testing.T) {
	for _, tc := range []string{"foreign identical", "appeared", "symlink parent", "symlink file", "state symlink", "state changed", "operator edit", "replacement", "directory replaced", "outside XDG"} {
		t.Run(tc, func(t *testing.T) {
			s := labSite(t)
			p := preview(t, s, false)
			switch tc {
			case "foreign identical":
				write(t, s.target(), skill)
				p = preview(t, s, false)
			case "appeared":
				write(t, s.target(), "later")
			case "symlink parent", "symlink file", "state symlink":
				path := s.workspace + "/.opencode"
				if tc == "symlink file" {
					path = s.target()
				}
				if tc == "state symlink" {
					path = s.home + "/.local"
				}
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(t.TempDir(), path); err != nil {
					t.Fatal(err)
				}
			case "outside XDG":
				if _, err := NewSite(s.lab, s.home, s.workspace, s.lab+"/outside"); err == nil {
					t.Fatal("outside accepted")
				}
				return
			case "directory replaced":
				path := s.workspace + "/.opencode"
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
				p = preview(t, s, false)
				if err := os.Rename(path, path+".old"); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			case "state changed", "operator edit", "replacement":
				mustApply(t, s, false)
				p = preview(t, s, true)
				if tc == "state changed" {
					write(t, s.receipt(), "{")
				} else if tc == "operator edit" {
					write(t, s.target(), "operator")
				} else {
					if err := os.Rename(s.target(), s.target()+".old"); err != nil {
						t.Fatal(err)
					}
					write(t, s.target(), skill)
				}
			}
			if err := s.Apply(p, true); err == nil {
				t.Fatal("unsafe plan allowed")
			}
			if tc == "operator edit" {
				if b, _ := os.ReadFile(s.target()); string(b) != "operator" {
					t.Fatal("lost edit")
				}
			}
		})
	}
}
func TestRecoverFailedWrites(t *testing.T) {
	for _, name := range []string{"skill", "state"} {
		t.Run(name, func(t *testing.T) {
			s := labSite(t)
			s.writeBytes = func(path string, f *os.File, b []byte) error {
				if (name == "state" && path == s.receipt()) || (name == "skill" && path == s.target()) {
					_, _ = f.Write(b[:2])
					return errors.New("injected short write")
				}
				_, err := f.Write(b)
				return err
			}
			if err := s.Apply(preview(t, s, false), true); err == nil {
				t.Fatal("reported success")
			}
			for _, p := range []string{s.workspace + "/.opencode", s.home + "/.local"} {
				if _, err := os.Stat(p); !os.IsNotExist(err) {
					t.Fatal("incomplete rollback", p, err)
				}
			}
		})
	}
}

func TestReceiptAndPartialRemovalRecovery(t *testing.T) {
	s := labSite(t)
	mustApply(t, s, false)
	var r record
	b, e := os.ReadFile(s.receipt())
	if e != nil || json.Unmarshal(b, &r) != nil {
		t.Fatal("invalid receipt", e)
	}
	if r.Host != "OpenCode" || r.Component != id || r.Prior != "absent" || r.Hash != r.File.Hash || r.Path != s.target() || r.Verification != "SHA-256 verified" || r.Workspace != s.workspace || r.Version != version {
		t.Fatalf("incomplete receipt: %+v", r)
	}
	for dir := range r.Directories {
		fi, e := os.Stat(dir)
		if e != nil || fi.Mode().Perm() != 0700 {
			t.Fatal(dir, fi, e)
		}
	}
	// A prior interrupted removal did not finish unregistering ownership.
	if e := os.Remove(s.target()); e != nil {
		t.Fatal(e)
	}
	shared := s.workspace + "/.opencode/skills/operator/SKILL.md"
	write(t, shared, "keep")
	if p := preview(t, s, false); p.Conflict == "" {
		t.Fatal("silent repair of missing file")
	}
	mustApply(t, s, true)
	if b, e := os.ReadFile(shared); e != nil || string(b) != "keep" {
		t.Fatal("shared directory lost")
	}
}

func TestPreserveInterruptedWithdrawal(t *testing.T) {
	s := labSite(t)
	mustApply(t, s, false)
	p := preview(t, s, true)
	hold := s.target() + ".adam-withdraw"
	write(t, hold, "foreign")
	if err := s.Apply(p, true); err == nil {
		t.Fatal("stale approval ignored recovery resource")
	}
	if preview(t, s, true).Conflict == "" {
		t.Fatal("did not disclose conflict")
	}
	for _, path := range []string{hold, s.target(), s.receipt()} {
		if _, e := os.Stat(path); e != nil {
			t.Fatal(path, e)
		}
	}
}
