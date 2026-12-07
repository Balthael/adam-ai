package evidencestore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

func TestPreviewAndImportDoNotChangeOriginalTimestamps(t *testing.T) {
	f := isolatedLab(t)
	path := filepath.Join(f.workspace, "sample")
	must(t, os.WriteFile(path, sample, 0600))
	must(t, os.Chtimes(path, time.Unix(100, 0), time.Unix(200, 0)))
	var original, after unix.Stat_t
	must(t, unix.Stat(path, &original))
	p, err := f.store.Preview(engagement, "sample", declaration)
	must(t, err)
	fixtureImport(t, f.store, p)
	must(t, unix.Stat(path, &after))
	if original.Atim != after.Atim || original.Mtim != after.Mtim || original.Ctim != after.Ctim {
		t.Fatal("preview or import changed timestamps on the original")
	}
}

func TestRequiresFixedLabWithoutFollowingLayoutSubstitutions(t *testing.T) {
	f := isolatedLab(t)
	for _, roots := range [][4]string{
		{"/lab", "/lab/home", "/lab/workspace", "/lab/home/.local/share"},
		{f.lab, f.home, f.workspace, ""},
		{f.lab, f.home, f.workspace, f.home + "/data"},
		{f.lab, f.home, f.workspace + "/extra", f.data},
		{f.lab, f.workspace, f.workspace, f.workspace + "/.local/share"},
		{f.lab + "/../lab", f.home, f.workspace, f.data},
	} {
		if s, err := New(roots[0], roots[1], roots[2], roots[3]); err == nil || s != nil {
			t.Errorf("accepted invalid lab layout %q", roots)
		}
	}
	p := fixturePreview(t, f, engagement, "sample", sample)
	must(t, os.Symlink(f.workspace, filepath.Join(f.home, ".local")))
	if got, err := f.store.Import(p); err == nil || got != (core.Evidence{}) {
		t.Fatalf("unsafe store ancestor accepted: %+v, %v", got, err)
	}
	if _, err := f.store.List(engagement); err == nil {
		t.Fatal("unsafe store ancestor treated as empty")
	}
	expectState(t, f.store, engagement, p.Evidence.ID, "unverifiable")
	expectBytes(t, filepath.Join(f.workspace, p.Source), sample)
	if _, err := os.Stat(filepath.Join(f.workspace, "share")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("wrote through storage symlink: %v", err)
	}
}

func TestMetadataMustBindToTheActualRecord(t *testing.T) {
	f := isolatedLab(t)
	e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "sample", sample))
	path := filepath.Join(filepath.Dir(e.ManagedPath), metadataName)
	for _, tc := range []struct {
		name string
		edit func(*core.Evidence)
	}{
		{"wrong engagement", func(m *core.Evidence) { m.EngagementID = "other" }},
		{"wrong evidence ID", func(m *core.Evidence) { m.ID = "11111111111111111111111111111111" }},
		{"wrong managed path", func(m *core.Evidence) { m.ManagedPath = filepath.Join(f.workspace, "sample") }},
		{"terminal control", func(m *core.Evidence) { m.Name = "sample\u202e" }},
		{"traversal name", func(m *core.Evidence) { m.Name = ".." }},
		{"invalid digest", func(m *core.Evidence) { m.SHA256 = "unknown" }},
		{"invalid size", func(m *core.Evidence) { m.Size = MaxArtifactSize + 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forged := e
			tc.edit(&forged)
			b, err := json.Marshal(envelope{1, forged})
			must(t, err)
			must(t, os.WriteFile(path, b, 0600))
			if got, err := f.store.Describe(engagement, e.ID); got != (core.Evidence{}) || err == nil {
				t.Fatalf("Describe accepted invalid metadata: %+v, %v", got, err)
			}
			expectState(t, f.store, engagement, e.ID, "invalid_metadata")
			expectList(t, f.store, engagement, e.ID)
		})
	}
}

func TestImportDoesNotPublishWhenSourceDirectoryChangesDuringStaging(t *testing.T) {
	f := isolatedLab(t)
	group := filepath.Join(f.workspace, "synthetic")
	must(t, os.Mkdir(group, 0700))
	p := fixturePreview(t, f, engagement, "synthetic/sample", sample)
	f.store.syncFile = func(step string, file *os.File) error {
		if step == "record" {
			if err := os.Rename(group, group+".original"); err != nil {
				return err
			}
			if err := os.Symlink(group+".original", group); err != nil {
				return err
			}
		}
		return file.Sync()
	}
	if got, err := f.store.Import(p); got != (core.Evidence{}) || !errors.Is(err, errSourceChanged) {
		t.Fatalf("Import did not reject changed path: %+v, %v", got, err)
	}
	expectList(t, f.store, engagement)
	expectState(t, f.store, engagement, p.Evidence.ID, "missing")
	expectBytes(t, filepath.Join(group+".original", "sample"), sample)
}

func TestPublicationPreservesRestrictiveUmask(t *testing.T) {
	f := isolatedLab(t)
	p := fixturePreview(t, f, engagement, "sample", sample)
	old := unix.Umask(0777)
	defer unix.Umask(old)
	e := fixtureImport(t, f.store, p)
	if mask := unix.Umask(0777); mask != 0777 {
		t.Fatalf("Import changed the process umask to %o", mask)
	}
	expectState(t, f.store, engagement, e.ID, "intact")
}
