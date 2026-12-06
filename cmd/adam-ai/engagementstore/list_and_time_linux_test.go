package engagementstore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// S13: each persisted timestamp is checked with the same strict grammar; no
// alternative decode path admits an invalid date. Rejected reads never modify disk.
func TestDiskTimestampsStrict(t *testing.T) {
	invalid := []string{"2030-01-01T00:00:00+00:60", "2031-02-29T00:00:00Z", "2030-01-01T24:00:00Z",
		"2030-01-01T00:00:00z", "2030-01-01T00:00:00", "2030-01-01T00:00:00,5Z", "2030-01-01T00:00:00.5000000000Z",
		"2030-01-01T00:00:60Z", "2030-01-01T00:00:00-24:00", "2030-01-01T00:00:00.1234567891Z"}
	fields := []string{"Created", "Updated", "Window.Start", "Window.End", "Work.Start", "Work.End"}
	for fi := range fields {
		for _, bad := range invalid {
			t.Run(fields[fi]+"/"+bad, func(t *testing.T) {
				s, lab, dir := probeLab(t)
				if err := s.Create(record(t)); err != nil {
					t.Fatal(err)
				}
				p := dir + "/demo.json"
				b, _ := os.ReadFile(p)
				// Replace the fi-th occurrence of the canonical timestamp string.
				needles := []string{`"Created":"2030-01-01T00:00:00Z"`, `"Updated":"2030-01-01T00:00:00Z"`, `"Window":{"Start":"2030-01-01T00:00:00Z"`, `"End":"2030-01-01T01:00:00Z"},"Scope"`, `"Work":{"Start":"2030-01-01T00:00:00Z"`, `"End":"2030-01-01T01:00:00Z"}},"Created"`}
				old := needles[fi]
				if !bytes.Contains(b, []byte(old)) {
					t.Fatalf("layout changed: %s", b)
				}
				ts := "2030-01-01T00:00:00Z"
				if fi == 3 || fi == 5 {
					ts = "2030-01-01T01:00:00Z"
				}
				nb := bytes.Replace(b, []byte(old), []byte(strings.Replace(old, ts, bad, 1)), 1)
				if err := os.WriteFile(p, nb, 0600); err != nil {
					t.Fatal(err)
				}
				before := snapshot(t, lab)
				if _, err := s.Get("demo"); err == nil {
					t.Fatalf("Get accepted %s=%q", fields[fi], bad)
				}
				items, err := s.List()
				var rej RejectedEntries
				if len(items) != 0 || !errors.As(err, &rej) || rej != 1 {
					t.Fatalf("List: %v %v", items, err)
				}
				if snapshot(t, lab) != before {
					t.Fatal("rejected read modified state")
				}
			})
		}
	}
}

// S15: valid records stay listed; every unverifiable entry is counted, never adopted.
func TestMixedListing(t *testing.T) {
	s, lab, dir := probeLab(t)
	for _, id := range []string{"alpha", "beta", "linked"} {
		e := record(t)
		e.ID = id
		if err := s.Create(e); err != nil {
			t.Fatal(err)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Symlink(dir+"/alpha.json", dir+"/sym.json"))
	must(os.Mkdir(dir+"/sub.json", 0700))
	must(syscall.Mkfifo(dir+"/pipe.json", 0600))
	b, _ := os.ReadFile(dir + "/beta.json")
	must(os.WriteFile(dir+"/wide.json", bytes.Replace(b, []byte(`"ID":"beta"`), []byte(`"ID":"wide"`), 1), 0644))
	must(os.Chmod(dir+"/wide.json", 0644))
	must(os.WriteFile(dir+"/other.json", b, 0600)) // ID mismatch
	must(os.WriteFile(dir+"/Upper.json", b, 0600))
	must(os.WriteFile(dir+"/.pending-crash", []byte("x"), 0600))
	must(os.Link(dir+"/linked.json", lab+"/home/hardlink-copy")) // Nlink 2 -> linked.json unverifiable
	before := snapshot(t, lab)
	items, err := s.List()
	var rej RejectedEntries
	if !errors.As(err, &rej) || rej != 8 {
		t.Fatalf("want 8 rejected, got %v", err)
	}
	if len(items) != 2 || items[0].ID != "alpha" || items[1].ID != "beta" {
		t.Fatalf("items: %+v", items)
	}
	if !strings.Contains(err.Error(), "8 unverified entries omitted") {
		t.Fatal(err)
	}
	for _, id := range []string{"sym", "wide", "other", "linked", "pipe"} {
		if _, err := s.Get(id); err == nil {
			t.Errorf("Get(%s) adopted an unverifiable entry", id)
		}
	}
	if snapshot(t, lab) != before {
		t.Fatal("listing modified state")
	}
}

// S15: an untrusted directory is an error, never a partial listing with a warning.
func TestDirectoryErrorIsNotMixedWarning(t *testing.T) {
	cases := map[string]func(t *testing.T, lab, dir string){
		"broad mode": func(t *testing.T, lab, dir string) { os.Chmod(dir, 0750) },
		"symlinked store": func(t *testing.T, lab, dir string) {
			os.Rename(dir, lab+"/home/moved")
			os.Symlink(lab+"/home/moved", dir)
		},
		"broad parent": func(t *testing.T, lab, dir string) { os.Chmod(filepath.Dir(dir), 0777) },
		"regular file": func(t *testing.T, lab, dir string) {
			os.Rename(dir, lab+"/home/moved")
			os.WriteFile(dir, []byte("x"), 0600)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s, lab, dir := probeLab(t)
			e := record(t)
			e.ID = "alpha"
			if err := s.Create(e); err != nil {
				t.Fatal(err)
			}
			mutate(t, lab, dir)
			before := snapshot(t, lab)
			items, err := s.List()
			var rej RejectedEntries
			if err == nil || errors.As(err, &rej) || items != nil {
				t.Fatalf("expected hard error, got %v %v", items, err)
			}
			if _, err := s.Get("alpha"); err == nil {
				t.Fatal("Get trusted an unsafe directory")
			}
			if snapshot(t, lab) != before {
				t.Fatal("state modified")
			}
		})
	}
}
