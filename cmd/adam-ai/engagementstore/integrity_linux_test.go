package engagementstore

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func probeLab(t *testing.T) (Store, string, string) {
	t.Helper()
	s, lab := location(t)
	return s, lab, lab + "/home/state/adam-ai/engagements"
}

// snapshot hashes every entry under root (lstat, no follow) so rejected
// operations can be proved byte-identical.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var lines []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			lines = append(lines, p+" ERR")
			return nil
		}
		info, _ := os.Lstat(p)
		line := p + " " + info.Mode().String()
		if info.Mode().IsRegular() {
			b, _ := os.ReadFile(p)
			line += fmt.Sprintf(" %x", sha256.Sum256(b))
		}
		if info.Mode()&os.ModeSymlink != 0 {
			l, _ := os.Readlink(p)
			line += " -> " + l
		}
		lines = append(lines, line)
		return nil
	})
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func TestVerifyProbeNoReplaceAndForeignPreserved(t *testing.T) {
	s, lab, dir := probeLab(t)
	e := record(t)
	if err := s.Create(e); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/notes.txt", []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, lab)
	e2 := record(t)
	e2.Name = "Overwrite attempt"
	if err := s.Create(e2); err == nil {
		t.Fatal("duplicate ID replaced existing record")
	}
	if _, err := s.List(); err == nil {
		t.Fatal("foreign entry listed silently")
	}
	if got, _ := s.Get("demo"); got.Name != "Synthetic" {
		t.Fatalf("record changed: %+v", got)
	}
	if after := snapshot(t, lab); after != before {
		t.Fatalf("lab changed\n%s\n---\n%s", before, after)
	}
}

func TestVerifyProbeSymlinksRejected(t *testing.T) {
	for _, tc := range []struct{ name, link string }{
		{"engagements dir", "home/state/adam-ai/engagements"},
		{"adam-ai dir", "home/state/adam-ai"},
		{"state dir", "home/state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, lab, _ := probeLab(t)
			outside := t.TempDir()
			os.WriteFile(outside+"/keep", []byte("x"), 0600)
			os.MkdirAll(filepath.Dir(lab+"/"+tc.link), 0700)
			if err := os.Symlink(outside, lab+"/"+tc.link); err != nil {
				t.Fatal(err)
			}
			b1, b2 := snapshot(t, lab), snapshot(t, outside)
			if err := s.Create(record(t)); err == nil {
				t.Fatal("created through symlink")
			}
			if _, err := s.List(); err == nil {
				t.Fatal("listed through symlink")
			}
			if snapshot(t, lab) != b1 || snapshot(t, outside) != b2 {
				t.Fatal("state changed through symlink")
			}
		})
	}
	t.Run("record symlink", func(t *testing.T) {
		s, lab, dir := probeLab(t)
		outside := t.TempDir() + "/foreign.json"
		os.WriteFile(outside, []byte("foreign"), 0600)
		os.MkdirAll(dir, 0700)
		os.Symlink(outside, dir+"/demo.json")
		b := snapshot(t, lab)
		if err := s.Create(record(t)); err == nil {
			t.Fatal("replaced symlink")
		}
		if _, err := s.Get("demo"); err == nil {
			t.Fatal("read through symlink")
		}
		if got, _ := os.ReadFile(outside); string(got) != "foreign" || snapshot(t, lab) != b {
			t.Fatal("foreign target changed")
		}
	})
}

func TestVerifyProbeUnsafeFilesAndDirs(t *testing.T) {
	cases := map[string]func(t *testing.T, lab, dir string){
		"record mode 0644":       func(t *testing.T, lab, dir string) { os.Chmod(dir+"/demo.json", 0644) },
		"record hardlink":        func(t *testing.T, lab, dir string) { os.Link(dir+"/demo.json", lab+"/workspace/copy") },
		"dir group-writable":     func(t *testing.T, lab, dir string) { os.Chmod(dir, 0770) },
		"dir 0755":               func(t *testing.T, lab, dir string) { os.Chmod(dir, 0755) },
		"state world-writable":   func(t *testing.T, lab, dir string) { os.Chmod(lab+"/home/state", 0777) },
		"home 0755":              func(t *testing.T, lab, dir string) { os.Chmod(lab+"/home", 0755) },
		"lab 0755":               func(t *testing.T, lab, dir string) { os.Chmod(lab, 0755) },
		"record replaced by dir": func(t *testing.T, lab, dir string) { os.Remove(dir + "/demo.json"); os.Mkdir(dir+"/demo.json", 0700) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s, lab, dir := probeLab(t)
			if err := s.Create(record(t)); err != nil {
				t.Fatal(err)
			}
			mutate(t, lab, dir)
			if _, err := s.Get("demo"); err == nil {
				t.Fatal("unsafe state read")
			}
			if _, err := s.List(); err == nil {
				t.Fatal("unsafe state listed")
			}
		})
	}
}

func TestVerifyProbeCorruptRecords(t *testing.T) {
	s, lab, dir := probeLab(t)
	if err := s.Create(record(t)); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(dir + "/demo.json")
	edit := func(f func(rec map[string]any)) []byte {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m["Record"].(map[string]any))
		b, _ := json.Marshal(m)
		return b
	}
	variants := map[string][]byte{
		"empty":           {},
		"truncated":       good[:len(good)/2],
		"trailing space":  append(bytes.Clone(good), ' '),
		"pretty":          func() []byte { var b bytes.Buffer; json.Indent(&b, good, "", " "); return b.Bytes() }(),
		"schema 2":        bytes.Replace(good, []byte(`{"Schema":1`), []byte(`{"Schema":2`), 1),
		"unknown key":     bytes.Replace(good, []byte(`{"Schema":1`), []byte(`{"Extra":1,"Schema":1`), 1),
		"null record":     []byte(`{"Schema":1,"Record":null}`),
		"scope widened":   bytes.Replace(good, []byte(`"Value":"app.example"`), []byte(`"Value":"bpp.example"`), 1),
		"id mismatch":     bytes.Replace(good, []byte(`"ID":"demo"`), []byte(`"ID":"other"`), 1),
		"missing exclude": edit(func(r map[string]any) { delete(r["Scope"].(map[string]any), "Exclude") }),
		"null rules list": edit(func(r map[string]any) { r["Rules"].(map[string]any)["Prohibited"] = nil }),
		"status upper":    bytes.Replace(good, []byte(`"Status":"draft"`), []byte(`"Status":"Approved"`), 1),
		"offset time":     bytes.Replace(good, []byte(`"Created":"2030-01-01T00:00:00Z"`), []byte(`"Created":"2030-01-01T00:00:00+00:00"`), 1),
	}
	for name, b := range variants {
		t.Run(name, func(t *testing.T) {
			if bytes.Equal(b, good) {
				t.Fatalf("variant %s did not mutate", name)
			}
			os.Remove(dir + "/demo.json")
			if err := os.WriteFile(dir+"/demo.json", b, 0600); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, lab)
			if _, err := s.Get("demo"); err == nil {
				t.Fatal("corrupt record accepted")
			}
			if _, err := s.List(); err == nil {
				t.Fatal("corrupt record listed")
			}
			if snapshot(t, lab) != before {
				t.Fatal("read mutated state")
			}
		})
	}
}

func TestVerifyProbeAbsentRootsNotCreated(t *testing.T) {
	lab := t.TempDir()
	os.Chmod(lab, 0700)
	s, err := New(lab, lab+"/home", lab+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Create(record(t)); err == nil {
		t.Fatal("created missing HOME")
	}
	if entries, _ := os.ReadDir(lab); len(entries) != 0 {
		t.Fatalf("lab mutated: %v", entries)
	}
	if items, err := s.List(); err != nil || len(items) != 0 {
		t.Fatal(items, err)
	}
}

func TestEveryDiskTimestampUsesStrictGrammar(t *testing.T) {
	s, lab, dir := probeLab(t)
	e := record(t)
	// Give every slot a distinct nanosecond so replacements target exactly one.
	e.Created = e.Created.Add(1)
	e.Updated = e.Updated.Add(2)
	e.Window.Start = e.Window.Start.Add(3)
	e.Window.End = e.Window.End.Add(4)
	e.Rules.Work.Start = e.Rules.Work.Start.Add(5)
	e.Rules.Work.End = e.Rules.Work.End.Add(6)
	if err := s.Create(e); err != nil {
		t.Fatal(err)
	}
	path := dir + "/demo.json"
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 6; i++ {
		digits := fmt.Sprintf(".%09d", i)
		b := bytes.Replace(good, []byte(digits+"Z"), []byte(digits+"+00:60"), 1)
		if bytes.Equal(b, good) || validWireTimes(b, nil) {
			t.Fatalf("invalid offset accepted in slot %d", i)
		}
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		before := snapshot(t, lab)
		if _, err := s.Get(e.ID); err == nil {
			t.Fatal("invalid timestamp read")
		}
		items, err := s.List()
		if len(items) != 0 || err == nil {
			t.Fatal("invalid timestamp listed")
		}
		if snapshot(t, lab) != before {
			t.Fatal("rejected file modified")
		}
	}
}

func TestVerifyProbeNewRejectsForeignRoots(t *testing.T) {
	lab := "/tmp/lab"
	for _, args := range [][4]string{
		{"/var/lab", "/var/lab/home", "/var/lab/workspace", ""},
		{"/tmp/lab/", "/tmp/lab//home", "/tmp/lab//workspace", ""},
		{lab, "/tmp/other/home", lab + "/workspace", ""},
		{lab, lab + "/home", lab + "/ws", ""},
		{lab, lab + "/home", lab + "/workspace", lab + "/workspace/state"},
		{lab, lab + "/home", lab + "/workspace", lab + "/home"},
		{lab, lab + "/home", lab + "/workspace", lab + "/home/../x"},
		{lab, lab + "/home", lab + "/workspace", "state"},
		{lab, lab + "/home", lab + "/workspace", lab + "/home/st\x01"},
		{"/tmp/../etc", "/tmp/../etc/home", "/tmp/../etc/workspace", ""},
	} {
		if _, err := New(args[0], args[1], args[2], args[3]); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestVerifyProbeCreatedPermissions(t *testing.T) {
	s, lab, dir := probeLab(t)
	if err := s.Create(record(t)); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{lab + "/home/state": 0700, lab + "/home/state/adam-ai": 0700, dir: 0700, dir + "/demo.json": 0600} {
		info, err := os.Lstat(p)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v %v", p, info.Mode(), err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("leftover temp files: %v", entries)
	}
	if _, err := os.Stat(lab + "/workspace/.opencode"); !os.IsNotExist(err) {
		t.Fatal("touched workspace")
	}
}
