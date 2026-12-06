package engagementstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

func record(t *testing.T) core.Engagement {
	t.Helper()
	scope, err := core.NewScope([]string{"app.example"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	w := core.Window{Start: now, End: now.Add(time.Hour)}
	return core.Engagement{ID: "demo", Name: "Synthetic", Client: "Example", Objectives: "Review", Status: "draft", Authorization: "absent", Scope: scope, Window: w, Created: now, Updated: now, Rules: core.Rules{Work: w, Allowed: []string{"review"}, Prohibited: []string{}, Restrictions: []string{}, Limits: []string{}, Approvals: []string{}}}
}

func TestCreateRejectsLossyOffset(t *testing.T) {
	s, lab := location(t)
	e := record(t)
	e.Created = e.Created.In(time.FixedZone("synthetic", 30))
	if err := s.Create(e); err == nil {
		t.Fatal("published a timestamp rounded by JSON encoding")
	}
	if _, err := os.Stat(lab + "/home/state"); !os.IsNotExist(err) {
		t.Fatal("lossy timestamp touched state", err)
	}
}

func TestUmaskCannotPublishUnreadableRecord(t *testing.T) {
	s, _ := location(t)
	e := record(t)
	if err := s.Create(e); err != nil {
		t.Fatal(err)
	}
	old := syscall.Umask(0277)
	defer syscall.Umask(old)
	e.ID = "masked"
	if err := s.Create(e); err != nil {
		t.Fatal("failed to publish new private file", err)
	}
	if _, err := s.Get(e.ID); err != nil {
		t.Fatal("published an unreadable record", err)
	}
}

func TestFirstSaveUnderUmask(t *testing.T) {
	for _, mask := range []int{0002, 0022, 0077, 0277} {
		t.Run(fmt.Sprintf("%04o", mask), func(t *testing.T) {
			s, lab := location(t)
			e := record(t)
			old := syscall.Umask(mask)
			defer syscall.Umask(old)
			if err := s.Create(e); err != nil {
				t.Fatal(err)
			}
			dir := lab + "/home/state"
			for p, m := range map[string]os.FileMode{dir: 0700, dir + "/adam-ai": 0700, dir + "/adam-ai/engagements": 0700, dir + "/adam-ai/engagements/demo.json": 0600} {
				st, err := os.Lstat(p)
				if err != nil || st.Mode().Perm() != m {
					t.Errorf("unexpected permissions at %s: %v, %v", p, st, err)
				}
			}
			if _, err := s.Get(e.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Check effective access, not UID: a container can retain or drop individual
// DAC capabilities. Skip only assertions whose denial cannot be demonstrated.
func requireDirectoryDenial(t *testing.T, write bool) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chmod(dir, 0700); err != nil {
			t.Error(err)
		}
	}()
	var f *os.File
	var err error
	if write {
		f, err = os.OpenFile(filepath.Join(dir, "permission-probe"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	} else {
		f, err = os.Open(dir)
	}
	if err == nil {
		f.Close()
		t.Skipf("cannot demonstrate directory denial: runner bypasses mode bits (write=%t, euid=%d)", write, os.Geteuid())
	}
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("permission precondition failed unexpectedly: %v", err)
	}
}

func TestNeverRepairExistingParent(t *testing.T) {
	s, lab := location(t)
	state := lab + "/home/state"
	if err := os.Mkdir(state, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(state, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(state, 0700)
	t.Run("write denied", func(t *testing.T) {
		requireDirectoryDenial(t, true)
		if s.Create(record(t)) == nil {
			t.Fatal("reported success below read-only parent")
		}
	})
	st, err := os.Stat(state)
	if err != nil || st.Mode().Perm() != 0500 {
		t.Fatal("changed existing parent", err)
	}
	if err = os.Chmod(state, 0750); err != nil {
		t.Fatal(err)
	}
	if err = s.Create(record(t)); err != nil {
		t.Fatal(err)
	}
	st, err = os.Stat(state)
	if err != nil || st.Mode().Perm() != 0750 {
		t.Fatal("normalized pre-existing parent", err)
	}
}

func TestFailedFirstDirectoryIsRetryable(t *testing.T) {
	requireDirectoryDenial(t, false)
	s, lab := location(t)
	e := record(t)
	old := syscall.Umask(0777)
	defer syscall.Umask(old)
	if s.Create(e) == nil {
		t.Fatal("expected inability to open new directory")
	}
	syscall.Umask(old)
	entries, err := os.ReadDir(lab + "/home")
	if err != nil || len(entries) != 0 {
		t.Fatalf("partially published state: %v, %v", entries, err)
	}
	if err = s.Create(e); err != nil {
		t.Fatal("could not retry", err)
	}
}

func location(t *testing.T) (Store, string) {
	t.Helper()
	lab := t.TempDir()
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"home", "workspace"} {
		if err := os.Mkdir(filepath.Join(lab, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(lab, lab+"/home", lab+"/workspace", lab+"/home/state")
	if err != nil {
		t.Fatal(err)
	}
	return s, lab
}
func TestPrivateCreationAndConsultation(t *testing.T) {
	s, lab := location(t)
	entries, err := s.List()
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	if _, err := os.Stat(lab + "/home/state"); !os.IsNotExist(err) {
		t.Fatal("listing created state")
	}
	e := record(t)
	if err = s.Create(e); err != nil {
		t.Fatal(err)
	}
	reopened, err := New(lab, lab+"/home", lab+"/workspace", lab+"/home/state")
	if err != nil {
		t.Fatal(err)
	}
	items, err := reopened.List()
	if err != nil || len(items) != 1 || items[0].ID != "demo" {
		t.Fatal(items, err)
	}
	got, err := reopened.Get(e.ID)
	if err != nil || got.Scope.Version != e.Scope.Version || got.Name != e.Name {
		t.Fatal(got, err)
	}
	dir := lab + "/home/state/adam-ai/engagements"
	path := dir + "/demo.json"
	for p, mode := range map[string]os.FileMode{dir: 0700, path: 0600} {
		st, err := os.Stat(p)
		if err != nil || st.Mode().Perm() != mode {
			t.Fatal(p, err)
		}
	}
	before, _ := os.ReadFile(path)
	e.Name = "Changed"
	if s.Create(e) == nil {
		t.Fatal("overwrote existing ID")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("changed existing bytes")
	}
	for _, bad := range []string{`{}`, `{"Schema":1}`, string(before) + "{}", `{"Schema":2}`, `{"Record":null}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Get(e.ID); err == nil {
			t.Fatal("accepted corrupt state")
		}
		if _, err := s.List(); err == nil {
			t.Fatal("hid corrupt state")
		}
	}
}
func TestForeignPaths(t *testing.T) {
	s, lab := location(t)
	outside := t.TempDir()
	if _, err := New(lab, lab+"/home", lab+"/workspace", outside); err == nil {
		t.Fatal("accepted external XDG")
	}
	if err := os.Symlink(outside, lab+"/home/state"); err != nil {
		t.Fatal(err)
	}
	if s.Create(record(t)) == nil {
		t.Fatal("followed ancestor symlink")
	}
	files, _ := os.ReadDir(outside)
	if len(files) > 0 {
		t.Fatal("wrote outside")
	}
	if _, err := s.Get("../outside"); err == nil {
		t.Fatal("traversal accepted")
	}
}

func TestExistingForeignLeafIsPreserved(t *testing.T) {
	s, lab := location(t)
	e := record(t)
	if err := s.Create(e); err != nil {
		t.Fatal(err)
	}
	dir := lab + "/home/state/adam-ai/engagements"
	foreign := filepath.Join(t.TempDir(), "foreign")
	if err := os.WriteFile(foreign, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	for id, link := range map[string]func(string, string) error{"symlink": os.Symlink, "hardlink": os.Link} {
		if err := link(foreign, dir+"/"+id+".json"); err != nil {
			t.Fatal(err)
		}
		e.ID = id
		if s.Create(e) == nil {
			t.Fatal("overwrote link")
		}
		if _, err := s.Get(id); err == nil {
			t.Fatal("read linked file")
		}
	}
	b, err := os.ReadFile(foreign)
	if err != nil || string(b) != "preserve" {
		t.Fatal("changed unrelated file")
	}
	if err := os.Chmod(dir+"/demo.json", 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("demo"); err == nil {
		t.Fatal("read non-private record")
	}
}
