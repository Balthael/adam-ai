package engagementstore

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
)

func probeDefaultLab(t *testing.T) (Store, string) {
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
	s, err := New(lab, lab+"/home", lab+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, lab
}

func pendingLeft(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasPrefix(d.Name(), ".pending") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	st, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

// S10: new resources are private under every mask; pre-existing parents and
// their foreign contents keep their modes and bytes.
func TestProbeS10MasksKeepPreexisting(t *testing.T) {
	for _, mask := range []int{0002, 0022, 0077, 0277, 0377} {
		t.Run(fmt.Sprintf("%04o", mask), func(t *testing.T) {
			s, lab := probeDefaultLab(t)
			local := lab + "/home/.local"
			if err := os.Mkdir(local, 0751); err != nil {
				t.Fatal(err)
			}
			os.Chmod(local, 0751)
			if err := os.WriteFile(local+"/foreign", []byte("synthetic"), 0644); err != nil {
				t.Fatal(err)
			}
			os.Chmod(local+"/foreign", 0644)
			old := syscall.Umask(mask)
			err := s.Create(record(t))
			syscall.Umask(old)
			if err != nil {
				t.Fatal(err)
			}
			if m := mode(t, local); m != 0751 {
				t.Fatalf("pre-existing parent changed to %o", m)
			}
			if b, _ := os.ReadFile(local + "/foreign"); string(b) != "synthetic" || mode(t, local+"/foreign") != 0644 {
				t.Fatal("foreign file changed")
			}
			for p, want := range map[string]os.FileMode{local + "/state": 0700, local + "/state/adam-ai": 0700, local + "/state/adam-ai/engagements": 0700, local + "/state/adam-ai/engagements/demo.json": 0600} {
				if m := mode(t, p); m != want {
					t.Errorf("%s = %o want %o", p, m, want)
				}
			}
			if left := pendingLeft(t, lab); len(left) != 0 {
				t.Fatalf("residual: %v", left)
			}
			if _, err := s.Get("demo"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// S10: an existing store accepts a new record even under 0777, and the
// previous record keeps its bytes, mode and mtime.
func TestProbeS10ExistingRecordUntouchedUnderMask(t *testing.T) {
	s, lab := probeDefaultLab(t)
	if err := s.Create(record(t)); err != nil {
		t.Fatal(err)
	}
	p := lab + "/home/.local/state/adam-ai/engagements/demo.json"
	before, _ := os.ReadFile(p)
	st0, _ := os.Stat(p)
	old := syscall.Umask(0777)
	e := record(t)
	e.ID = "second"
	err := s.Create(e)
	syscall.Umask(old)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(p)
	st1, _ := os.Stat(p)
	if string(before) != string(after) || st1.ModTime() != st0.ModTime() || st1.Mode() != st0.Mode() {
		t.Fatal("existing record changed")
	}
	if mode(t, filepath.Dir(p)+"/second.json") != 0600 {
		t.Fatal("new record not 0600")
	}
}

// S10: unopenable new directories are removed so a retry succeeds.
func TestProbeS10RetryAfterMaskFailure(t *testing.T) {
	requireDirectoryDenial(t, false)
	for _, mask := range []int{0577, 0700, 0777} {
		t.Run(fmt.Sprintf("%04o", mask), func(t *testing.T) {
			s, lab := probeDefaultLab(t)
			old := syscall.Umask(mask)
			err := s.Create(record(t))
			syscall.Umask(old)
			if err == nil {
				t.Fatal("expected failure")
			}
			if entries, _ := os.ReadDir(lab + "/home"); len(entries) != 0 {
				t.Fatalf("residual after failure: %v (%v)", entries, err)
			}
			if err := s.Create(record(t)); err != nil {
				t.Fatal("retry failed", err)
			}
		})
	}
}

// S10: an existing final directory with a broader mode is refused, never repaired.
func TestProbeS10ExistingBroadStoreNotRepaired(t *testing.T) {
	s, lab := probeDefaultLab(t)
	dir := lab + "/home/.local/state/adam-ai/engagements"
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	os.Chmod(dir, 0750)
	old := syscall.Umask(0277)
	err := s.Create(record(t))
	syscall.Umask(old)
	if err == nil || mode(t, dir) != 0750 {
		t.Fatalf("broad store accepted or repaired: %v %o", err, mode(t, dir))
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("wrote into refused store: %v", entries)
	}
}

// S10: concurrent first saves race on directory publication.
func TestProbeS10ConcurrentFirstSave(t *testing.T) {
	s, lab := probeDefaultLab(t)
	old := syscall.Umask(0277)
	defer syscall.Umask(old)
	var wg sync.WaitGroup
	errs := make([]error, 16)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := record(t)
			e.ID = fmt.Sprintf("r%02d", i)
			errs[i] = s.Create(e)
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("creator %d: %v", i, err)
		}
	}
	syscall.Umask(old)
	if left := pendingLeft(t, lab); len(left) != 0 {
		t.Fatalf("residual: %v", left)
	}
	items, err := s.List()
	if err != nil || len(items) != 16 {
		t.Fatalf("list: %d %v", len(items), err)
	}
	for _, p := range []string{"/home/.local", "/home/.local/state", "/home/.local/state/adam-ai", "/home/.local/state/adam-ai/engagements"} {
		if m := mode(t, lab+p); m != 0700 {
			t.Errorf("%s = %o", p, m)
		}
	}
}

// S10: same ID concurrently: one winner, no replacement, no residue.
func TestProbeS10ConcurrentSameID(t *testing.T) {
	s, lab := probeDefaultLab(t)
	var wg sync.WaitGroup
	errs := make([]error, 16)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := record(t)
			e.Name = fmt.Sprintf("Writer %02d", i)
			errs[i] = s.Create(e)
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("winners: %d %v", ok, errs)
	}
	if left := pendingLeft(t, lab); len(left) != 0 {
		t.Fatalf("residual: %v", left)
	}
	if _, err := s.Get("demo"); err != nil {
		t.Fatal(err)
	}
}
