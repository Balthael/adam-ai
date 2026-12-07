package evidencestore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

// treeDigest hashes names, modes and bytes below root (nil when absent).
func treeDigest(t *testing.T, root string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s|%v|", strings.TrimPrefix(p, root), info.Mode())
		if info.Mode().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h.Write(b)
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return "absent"
	}
	must(t, err)
	return hex.EncodeToString(h.Sum(nil))
}

// S3 · L1 §§4,8: every rejected source leaves the store byte-identical.
func TestIndependentU6RejectedSourcesLeaveStoreUnchanged(t *testing.T) {
	f := isolatedLab(t)
	keep := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "keep.bin", sample))
	w := f.workspace
	must(t, os.WriteFile(filepath.Join(w, "linked"), sample, 0600))
	must(t, os.Link(filepath.Join(w, "linked"), filepath.Join(w, "hardlink")))
	must(t, syscall.Mkfifo(filepath.Join(w, "fifo"), 0600))
	l, err := net.Listen("unix", filepath.Join(w, "sock"))
	must(t, err)
	defer l.Close()
	must(t, os.Symlink("/dev/null", filepath.Join(w, "devlink")))
	must(t, os.Mkdir(filepath.Join(w, "real"), 0700))
	must(t, os.WriteFile(filepath.Join(w, "real", "x"), sample, 0600))
	must(t, os.Symlink("real", filepath.Join(w, "dirlink")))
	must(t, os.WriteFile(filepath.Join(w, "open"), sample, 0666))
	must(t, os.Chmod(filepath.Join(w, "open"), 0666))
	must(t, os.WriteFile(filepath.Join(w, "big"), make([]byte, MaxArtifactSize+1), 0600))
	must(t, os.Mkdir(filepath.Join(w, "dir"), 0700))
	before := treeDigest(t, f.data)
	for _, src := range []string{"hardlink", "fifo", "sock", "devlink", "dirlink/x", "open", "big", "dir",
		"missing", "./keep.bin", "real/../keep.bin", "/etc/passwd", "../home/x", "a\x1b[2Jb", "a‮b"} {
		t.Run(fmt.Sprintf("%q", src), func(t *testing.T) {
			done := make(chan error, 1)
			go func() { _, err := f.store.Preview(engagement, src, declaration); done <- err }()
			select {
			case err := <-done:
				if err == nil {
					t.Fatalf("Preview accepted %q", src)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("Preview blocked on %q", src)
			}
		})
	}
	for _, decl := range []core.EvidenceDeclaration{{Kind: "", Provenance: "p"}, {Kind: "k", Provenance: " "},
		{Kind: "k", Provenance: "p", Target: "x\x07"}, {Kind: "k", Provenance: strings.Repeat("p", 1025)}} {
		if _, err := f.store.Preview(engagement, "keep.bin", decl); err == nil {
			t.Errorf("declaration accepted: %+v", decl)
		}
	}
	if _, err := f.store.Preview("../other", "keep.bin", declaration); err == nil {
		t.Error("unsafe engagement accepted")
	}
	if after := treeDigest(t, f.data); after != before {
		t.Fatal("store changed after rejected previews")
	}
	expectState(t, f.store, engagement, keep.ID, core.IntegrityIntact)
}

// S3 · L1 §4: inclusive limit and empty file.
func TestIndependentU6SizeBoundaries(t *testing.T) {
	f := isolatedLab(t)
	for _, n := range []int{0, MaxArtifactSize} {
		e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, fmt.Sprintf("n%d", n), make([]byte, n)))
		if e.Size != int64(n) {
			t.Fatalf("size %d recorded as %d", n, e.Size)
		}
		expectState(t, f.store, engagement, e.ID, core.IntegrityIntact)
	}
}

// S3/S5 · origin changed between preview and confirmation; nothing published.
func TestIndependentU6SourceChangeBetweenPreviewAndImport(t *testing.T) {
	cases := map[string]func(t *testing.T, path string){
		"same-size-content-and-mtime-restored": func(t *testing.T, path string) {
			info, _ := os.Stat(path)
			must(t, os.WriteFile(path, []byte{1, 2, 3, 4, 5, 6, 7}, 0600))
			must(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
		},
		"replaced-by-rename": func(t *testing.T, path string) {
			must(t, os.WriteFile(path+".new", sample, 0600))
			must(t, os.Rename(path+".new", path))
		},
		"removed": func(t *testing.T, path string) { must(t, os.Remove(path)) },
		"replaced-by-symlink": func(t *testing.T, path string) {
			must(t, os.Remove(path))
			must(t, os.Symlink("/dev/zero", path))
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := isolatedLab(t)
			p := fixturePreview(t, f, engagement, "src", sample)
			before := treeDigest(t, f.data)
			change(t, filepath.Join(f.workspace, "src"))
			if e, err := f.store.Import(p); err == nil || e.ID != "" {
				t.Fatalf("import accepted changed source: %+v %v", e, err)
			}
			if after := treeDigest(t, f.data); after != before && after != "absent" {
				// engagement directories may be prepared; no record may exist.
				expectList(t, f.store, engagement)
			}
		})
	}
}

// S3 · source rewritten after the copy, before publication (injected at stage sync).
func TestIndependentU6SourceRewrittenDuringStagingIsNotPublished(t *testing.T) {
	f := isolatedLab(t)
	p := fixturePreview(t, f, engagement, "src", sample)
	f.store.syncFile = func(step string, file *os.File) error {
		if step == "metadata" {
			must(t, os.WriteFile(filepath.Join(f.workspace, "src"), []byte("tampered"), 0600))
		}
		return file.Sync()
	}
	if e, err := f.store.Import(p); err == nil || e.ID != "" {
		t.Fatalf("published after source rewrite: %+v %v", e, err)
	}
	expectList(t, f.store, engagement)
	entries, err := os.ReadDir(filepath.Join(f.data, "adam-ai", "evidence", engagement))
	must(t, err)
	if len(entries) != 0 {
		t.Fatalf("staging left behind: %v", entries)
	}
}

// S3 · L1 §4: re-importing the same reviewed preview never overwrites.
func TestIndependentU6DoubleConfirmationDoesNotOverwrite(t *testing.T) {
	f := isolatedLab(t)
	p := fixturePreview(t, f, engagement, "src", sample)
	first := fixtureImport(t, f.store, p)
	meta := filepath.Join(filepath.Dir(first.ManagedPath), metadataName)
	before := treeDigest(t, f.data)
	b, _ := os.ReadFile(meta)
	if _, err := f.store.Import(p); err == nil {
		t.Fatal("second import of the same preview succeeded")
	}
	after, _ := os.ReadFile(meta)
	if string(after) != string(b) || treeDigest(t, f.data) != before {
		t.Fatal("record overwritten or store changed")
	}
}

// S3 · L1 §§4,9: concurrent imports into a new engagement.
func TestIndependentU6ConcurrentImportsIntoNewEngagement(t *testing.T) {
	f := isolatedLab(t)
	const n = 12
	previews := make([]Preview, n)
	for i := range previews {
		previews[i] = fixturePreview(t, f, "fresh-engagement", fmt.Sprintf("s%d", i), []byte(fmt.Sprintf("synthetic %d", i)))
	}
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range previews {
		wg.Add(1)
		go func(i int) { defer wg.Done(); _, errs[i] = f.store.Import(previews[i]) }(i)
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		}
	}
	ids, err := f.store.List("fresh-engagement")
	must(t, err)
	if ok != n || len(ids) != n {
		t.Fatalf("successes=%d listed=%d errs=%v", ok, len(ids), errs)
	}
	entries, _ := os.ReadDir(filepath.Join(f.data, "adam-ai", "evidence"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".pending-") {
			t.Fatalf("leftover staging %s", e.Name())
		}
	}
	for _, id := range ids {
		expectState(t, f.store, "fresh-engagement", id, core.IntegrityIntact)
	}
}

// S3 · L1 §5: tampering classifications on the managed copy.
func TestIndependentU6TamperedRecordsFailClosed(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, dir string)
		want   core.IntegrityState
	}{
		{"truncated", func(t *testing.T, d string) { must(t, os.Truncate(filepath.Join(d, artifactName), 1)) }, core.IntegrityModified},
		{"grown-over-limit", func(t *testing.T, d string) {
			must(t, os.Truncate(filepath.Join(d, artifactName), MaxArtifactSize+10))
		}, core.IntegrityModified},
		{"same-size-flip", func(t *testing.T, d string) {
			b, _ := os.ReadFile(filepath.Join(d, artifactName))
			b[0] ^= 1
			must(t, os.WriteFile(filepath.Join(d, artifactName), b, 0600))
		}, core.IntegrityModified},
		{"artifact-symlink", func(t *testing.T, d string) {
			must(t, os.Remove(filepath.Join(d, artifactName)))
			must(t, os.Symlink("/etc/hostname", filepath.Join(d, artifactName)))
		}, core.IntegrityUnverifiable},
		{"artifact-fifo", func(t *testing.T, d string) {
			must(t, os.Remove(filepath.Join(d, artifactName)))
			must(t, syscall.Mkfifo(filepath.Join(d, artifactName), 0600))
		}, core.IntegrityUnverifiable},
		{"artifact-world-readable", func(t *testing.T, d string) { must(t, os.Chmod(filepath.Join(d, artifactName), 0644)) }, core.IntegrityUnverifiable},
		{"artifact-removed", func(t *testing.T, d string) { must(t, os.Remove(filepath.Join(d, artifactName))) }, core.IntegrityMissing},
		{"metadata-removed", func(t *testing.T, d string) { must(t, os.Remove(filepath.Join(d, metadataName))) }, core.IntegrityInvalidMetadata},
		{"metadata-trailing-space", func(t *testing.T, d string) {
			b, _ := os.ReadFile(filepath.Join(d, metadataName))
			must(t, os.WriteFile(filepath.Join(d, metadataName), append(b, ' '), 0600))
		}, core.IntegrityInvalidMetadata},
		{"metadata-garbage", func(t *testing.T, d string) {
			must(t, os.WriteFile(filepath.Join(d, metadataName), []byte("{"), 0600))
		}, core.IntegrityInvalidMetadata},
		{"metadata-sha-swapped", func(t *testing.T, d string) {
			b, err := os.ReadFile(filepath.Join(d, metadataName))
			must(t, err)
			var env envelope
			must(t, json.Unmarshal(b, &env))
			env.Record.SHA256 = strings.Repeat("0", 64)
			b, err = json.Marshal(env)
			must(t, err)
			must(t, os.WriteFile(filepath.Join(d, metadataName), b, 0600))
		}, core.IntegrityModified},
		{"record-dir-open-mode", func(t *testing.T, d string) { must(t, os.Chmod(d, 0755)) }, core.IntegrityUnverifiable},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			f := isolatedLab(t)
			e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "src", sample))
			tt.mutate(t, filepath.Dir(e.ManagedPath))
			if _, got := f.store.Verify(engagement, e.ID); got != tt.want {
				t.Fatalf("state %s; want %s", got, tt.want)
			}
			expectBytes(t, filepath.Join(f.workspace, "src"), sample)
		})
	}
}

// S3/S4 · L1 §§6,8: records cannot be read across engagements, even when moved.
func TestIndependentU6CrossEngagementRecordIsNotAdopted(t *testing.T) {
	f := isolatedLab(t)
	a := fixtureImport(t, f.store, fixturePreview(t, f, "engagement-a", "src", sample))
	fixtureImport(t, f.store, fixturePreview(t, f, "engagement-b", "other", []byte("b")))
	if _, st := f.store.Verify("engagement-b", a.ID); st != core.IntegrityMissing {
		t.Fatalf("foreign ID state %s", st)
	}
	if _, err := f.store.Describe("engagement-b", a.ID); err == nil {
		t.Fatal("foreign ID described")
	}
	root := filepath.Join(f.data, "adam-ai", "evidence")
	must(t, os.Rename(filepath.Join(root, "engagement-a", a.ID), filepath.Join(root, "engagement-b", a.ID)))
	if _, st := f.store.Verify("engagement-b", a.ID); st != core.IntegrityInvalidMetadata {
		t.Fatalf("moved foreign record state %s", st)
	}
}

// S3 · L1 §4: restrictive permissions even with umask 0.
func TestIndependentU6PermissionsUnderPermissiveUmask(t *testing.T) {
	f := isolatedLab(t)
	old := unix.Umask(0)
	defer unix.Umask(old)
	e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "src", sample))
	var modes []string
	for p := filepath.Dir(e.ManagedPath); p != f.data; p = filepath.Dir(p) {
		info, err := os.Stat(p)
		must(t, err)
		modes = append(modes, fmt.Sprintf("%s=%o", filepath.Base(p), info.Mode().Perm()))
		if info.Mode().Perm() != 0700 {
			t.Errorf("%s mode %o", p, info.Mode().Perm())
		}
	}
	for _, n := range []string{artifactName, metadataName} {
		info, err := os.Stat(filepath.Join(filepath.Dir(e.ManagedPath), n))
		must(t, err)
		if info.Mode().Perm() != 0600 {
			t.Errorf("%s mode %o", n, info.Mode().Perm())
		}
	}
	sort.Strings(modes)
	t.Log(modes)
}
