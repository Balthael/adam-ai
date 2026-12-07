package evidencestore

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"golang.org/x/sys/unix"
)

const engagement = "synthetic-engagement"

var declaration = core.EvidenceDeclaration{Kind: "sample", Provenance: "operator-declared fixture", Target: "example.test"}
var sample = []byte{0x50, 0x4b, 0x03, 0x04, 0, 0xff, 0x0a}

type labFixture struct {
	lab, home, workspace, data string
	store                      *Store
}

func isolatedLab(t *testing.T) labFixture {
	t.Helper()
	t.Setenv("TMPDIR", "/tmp")
	lab := t.TempDir()
	must(t, os.Chmod(lab, 0700))
	f := labFixture{
		lab: lab, home: filepath.Join(lab, "home"), workspace: filepath.Join(lab, "workspace"),
		data: filepath.Join(lab, "home", ".local", "share"),
	}
	must(t, os.Mkdir(f.home, 0700))
	must(t, os.Mkdir(f.workspace, 0700))
	var err error
	f.store, err = New(f.lab, f.home, f.workspace, f.data)
	must(t, err)
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixturePreview(t *testing.T, f labFixture, group, name string, data []byte) Preview {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(f.workspace, name), data, 0600))
	p, err := f.store.Preview(group, name, declaration)
	must(t, err)
	return p
}

func fixtureImport(t *testing.T, s *Store, p Preview) core.Evidence {
	t.Helper()
	e, err := s.Import(p)
	must(t, err)
	return e
}

func expectList(t *testing.T, s *Store, group string, want ...string) {
	t.Helper()
	ids, err := s.List(group)
	must(t, err)
	if !slices.Equal(ids, want) {
		t.Fatalf("List(%q) = %q; want %q", group, ids, want)
	}
}

func expectState(t *testing.T, s *Store, group, id string, want core.IntegrityState) core.Evidence {
	t.Helper()
	e, state := s.Verify(group, id)
	if state != want {
		t.Fatalf("Verify = %q; want %q", state, want)
	}
	return e
}

func expectBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	if !bytes.Equal(data, want) {
		t.Fatalf("%q has wrong bytes", path)
	}
}

func TestPreviewIsReadOnlyAndImportMakesAnIndependentCopy(t *testing.T) {
	f := isolatedLab(t)
	expectList(t, f.store, engagement)
	p := fixturePreview(t, f, engagement, "synthetic.zip", sample)
	expectList(t, f.store, engagement)
	if _, err := os.Stat(f.data); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview created storage: %v", err)
	}
	e := p.Evidence
	if p.Source != "synthetic.zip" || e.Name != "synthetic.zip" || e.EngagementID != engagement ||
		e.Size != int64(len(sample)) || e.SHA256 != fmt.Sprintf("%x", sha256.Sum256(sample)) || e.Declared != declaration ||
		!regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(e.ID) || !e.ImportedAt.IsZero() ||
		!strings.HasPrefix(e.ManagedPath, f.data+string(os.PathSeparator)) {
		t.Fatalf("unexpected preview: %+v", p)
	}
	saved := fixtureImport(t, f.store, p)
	e.ImportedAt = saved.ImportedAt
	if saved != e || saved.ImportedAt.IsZero() || gotPathIsSource(saved, f, p.Source) {
		t.Fatalf("unexpected saved record: %+v", saved)
	}
	expectList(t, f.store, engagement, saved.ID)
	if got := expectState(t, f.store, engagement, saved.ID, "intact"); got != saved {
		t.Fatalf("fresh record: %+v; want %+v", got, saved)
	}
	expectBytes(t, saved.ManagedPath, sample)
	source := filepath.Join(f.workspace, p.Source)
	expectBytes(t, source, sample)
	originalInfo, err := os.Stat(source)
	must(t, err)
	dataInfo, err := os.Stat(saved.ManagedPath)
	must(t, err)
	if os.SameFile(originalInfo, dataInfo) || dataInfo.Mode().Perm() != 0600 {
		t.Fatal("managed artifact must be a private copy")
	}
	record := filepath.Dir(saved.ManagedPath)
	for path, want := range map[string]os.FileMode{
		record: 0700, filepath.Dir(record): 0700, filepath.Dir(filepath.Dir(record)): 0700,
		filepath.Join(record, metadataName): 0600,
	} {
		info, err := os.Stat(path)
		must(t, err)
		if info.Mode().Perm() != want {
			t.Errorf("%q mode: %o; want %o", path, info.Mode().Perm(), want)
		}
	}
	must(t, os.WriteFile(source, []byte("edited synthetic source"), 0600))
	expectState(t, f.store, engagement, saved.ID, "intact")
	expectBytes(t, saved.ManagedPath, sample)
}

func gotPathIsSource(e core.Evidence, f labFixture, source string) bool {
	return e.ManagedPath == filepath.Join(f.workspace, source)
}

func TestVerificationDistinguishesCurrentStates(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, core.Evidence)
		state  core.IntegrityState
	}{
		{"equal-size modification", func(t *testing.T, e core.Evidence) {
			must(t, os.WriteFile(e.ManagedPath, bytes.Repeat([]byte("S"), len(sample)), 0600))
		}, "modified"},
		{"absent", func(t *testing.T, e core.Evidence) {
			must(t, os.Rename(e.ManagedPath, e.ManagedPath+".absent"))
		}, "missing"},
		{"unreadable layout", func(t *testing.T, e core.Evidence) {
			must(t, os.Rename(e.ManagedPath, e.ManagedPath+".original"))
			must(t, unix.Mkfifo(e.ManagedPath, 0600))
		}, "unverifiable"},
		{"unsafe mode", func(t *testing.T, e core.Evidence) {
			must(t, os.Chmod(e.ManagedPath, 0644))
		}, "unverifiable"},
		{"symlink", func(t *testing.T, e core.Evidence) {
			must(t, os.Rename(e.ManagedPath, e.ManagedPath+".original"))
			must(t, os.Symlink(e.ManagedPath+".original", e.ManagedPath))
		}, "unverifiable"},
		{"above read limit", func(t *testing.T, e core.Evidence) {
			must(t, os.Truncate(e.ManagedPath, MaxArtifactSize+1))
		}, "modified"},
		{"invalid metadata", func(t *testing.T, e core.Evidence) {
			must(t, os.WriteFile(filepath.Join(filepath.Dir(e.ManagedPath), "metadata.json"), []byte("not JSON"), 0600))
		}, "invalid_metadata"},
		{"FIFO metadata", func(t *testing.T, e core.Evidence) {
			path := filepath.Join(filepath.Dir(e.ManagedPath), "metadata.json")
			must(t, os.Rename(path, path+".original"))
			must(t, unix.Mkfifo(path, 0600))
		}, "invalid_metadata"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := isolatedLab(t)
			e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "sample", sample))
			expectState(t, f.store, engagement, e.ID, "intact")
			tc.change(t, e)
			expectList(t, f.store, engagement, e.ID)
			got := expectState(t, f.store, engagement, e.ID, tc.state)
			if tc.state == "invalid_metadata" {
				if got != (core.Evidence{}) {
					t.Fatalf("returned untrusted metadata: %+v", got)
				}
			} else if got != e {
				t.Fatalf("lost valid metadata: %+v", got)
			}
		})
	}
}

func TestDescribeChecksMetadataWithoutReadingArtifact(t *testing.T) {
	f := isolatedLab(t)
	e := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "artifact", sample))
	must(t, os.Rename(e.ManagedPath, e.ManagedPath+".original"))
	must(t, unix.Mkfifo(e.ManagedPath, 0600))
	got, err := f.store.Describe(engagement, e.ID)
	must(t, err)
	if got != e {
		t.Fatalf("Describe got %+v; want %+v", got, e)
	}
	expectState(t, f.store, engagement, e.ID, "unverifiable")
	if got, err := f.store.Describe("other", e.ID); !errors.Is(err, os.ErrNotExist) || got != (core.Evidence{}) {
		t.Fatalf("foreign Describe got %+v, %v", got, err)
	}
	must(t, os.WriteFile(filepath.Join(filepath.Dir(e.ManagedPath), "metadata.json"), []byte("not JSON"), 0600))
	if got, err := f.store.Describe(engagement, e.ID); err == nil || got != (core.Evidence{}) {
		t.Fatalf("invalid metadata from Describe: %+v, %v", got, err)
	}
	expectList(t, f.store, engagement, e.ID)
}

func TestPreviewRejectsUnsafeInputWithoutWriting(t *testing.T) {
	f := isolatedLab(t)
	orig := filepath.Join(f.workspace, "regular")
	must(t, os.WriteFile(orig, sample, 0600))
	must(t, os.Symlink("regular", filepath.Join(f.workspace, "link")))
	must(t, os.WriteFile(filepath.Join(f.workspace, "linked-regular"), sample, 0600))
	must(t, os.Link(filepath.Join(f.workspace, "linked-regular"), filepath.Join(f.workspace, "hardlink")))
	must(t, os.Symlink(f.home, filepath.Join(f.workspace, "ancestor")))
	must(t, os.Mkdir(filepath.Join(f.workspace, "directory"), 0700))
	must(t, unix.Mkfifo(filepath.Join(f.workspace, "fifo"), 0600))
	socket, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(f.workspace, "socket"), Net: "unix"})
	must(t, err)
	t.Cleanup(func() { _ = socket.Close() })
	for _, source := range []string{
		"", orig, "../home/artifact", "./regular", "directory/../regular", "directory//regular",
		"regular\x1b", "regular\u202e", "link", "hardlink", "ancestor/file", "directory", "fifo", "socket",
	} {
		if got, err := f.store.Preview(engagement, source, declaration); err == nil || got.Evidence != (core.Evidence{}) {
			t.Errorf("unsafe source %q returned a preview: %+v, %v", source, got, err)
		}
	}
	for _, decl := range []core.EvidenceDeclaration{
		{Provenance: "fixture"}, {Kind: "sample"}, {Kind: "sample", Provenance: "fixture", Provider: "tool\n"},
		{Kind: "sample", Provenance: "fixture", Task: "task\u0085"},
	} {
		if _, err := f.store.Preview(engagement, "regular", decl); err == nil {
			t.Errorf("unsafe declaration accepted: %+v", decl)
		}
	}
	if _, err := f.store.Preview("../home", "regular", declaration); err == nil {
		t.Fatal("unsafe engagement accepted")
	}
	expectList(t, f.store, engagement)
	expectBytes(t, orig, sample)
}

func TestArtifactSizeLimit(t *testing.T) {
	f := isolatedLab(t)
	for _, size := range []int64{0, MaxArtifactSize, MaxArtifactSize + 1} {
		name := fmt.Sprintf("fixture-%d", size)
		artifact, err := os.OpenFile(filepath.Join(f.workspace, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(t, err)
		must(t, artifact.Truncate(size))
		must(t, artifact.Close())
		p, err := f.store.Preview(engagement, name, declaration)
		if size > MaxArtifactSize {
			if err == nil {
				t.Fatal("oversize preview accepted")
			}
			continue
		}
		must(t, err)
		e := fixtureImport(t, f.store, p)
		if e.Size != size {
			t.Fatalf("saved size = %d; want %d", e.Size, size)
		}
		expectState(t, f.store, engagement, e.ID, "intact")
	}
}

func TestImportRejectsStaleAlteredAndForeignPreviews(t *testing.T) {
	f := isolatedLab(t)
	p := fixturePreview(t, f, engagement, "source", sample)
	source := filepath.Join(f.workspace, p.Source)
	for _, altered := range []Preview{
		{Evidence: p.Evidence, Source: p.Source},
		changed(p, func(p *Preview) { p.Source = "../home/other" }),
		changed(p, func(p *Preview) { p.Evidence.ID = "../other" }),
		changed(p, func(p *Preview) { p.Evidence.EngagementID = "other-engagement" }),
		changed(p, func(p *Preview) { p.Evidence.ManagedPath = source }),
		changed(p, func(p *Preview) { p.Evidence.SHA256 = strings.Repeat("a", 64) }),
		changed(p, func(p *Preview) { p.Evidence.Declared.Target = "other.example.test" }),
	} {
		if got, err := f.store.Import(altered); err == nil || got != (core.Evidence{}) {
			t.Fatalf("altered preview accepted: %+v", altered)
		}
	}
	other, err := New(f.lab, f.home, f.workspace, f.data)
	must(t, err)
	if _, err := other.Import(p); err == nil {
		t.Fatal("preview from another store accepted")
	}
	must(t, os.Rename(source, source+".old"))
	must(t, os.WriteFile(source, sample, 0600))
	if _, err := f.store.Import(p); err == nil {
		t.Fatal("replacement with identical bytes accepted")
	}
	p, err = f.store.Preview(engagement, "source", declaration)
	must(t, err)
	must(t, os.WriteFile(source, bytes.Repeat([]byte("X"), len(sample)), 0600))
	if _, err := f.store.Import(p); err == nil {
		t.Fatal("edited source accepted")
	}
	expectList(t, f.store, engagement)
	expectList(t, f.store, "other-engagement")
}

func changed(p Preview, change func(*Preview)) Preview {
	change(&p)
	return p
}

func TestPublicationDoesNotReplaceAndKeepsEngagementsSeparate(t *testing.T) {
	f := isolatedLab(t)
	p := fixturePreview(t, f, engagement, "artifact", sample)
	first := fixtureImport(t, f.store, p)
	got, err := f.store.Import(p)
	if !errors.Is(err, os.ErrExist) || got != (core.Evidence{}) {
		t.Fatalf("collision: got %+v, %v", got, err)
	}
	second := fixtureImport(t, f.store, fixturePreview(t, f, "other", "artifact", []byte("other")))
	expectList(t, f.store, engagement, first.ID)
	expectList(t, f.store, "other", second.ID)
	expectState(t, f.store, "other", first.ID, "missing")
	expectState(t, f.store, engagement, first.ID, "intact")
	expectBytes(t, first.ManagedPath, sample)
}

func TestPersistenceFailureBeforeAndAfterPublication(t *testing.T) {
	for _, stage := range []string{"artifact", "metadata", "record", "parent"} {
		t.Run(stage, func(t *testing.T) {
			f := isolatedLab(t)
			first := fixtureImport(t, f.store, fixturePreview(t, f, engagement, "keep", sample))
			p := fixturePreview(t, f, engagement, "new", sample)
			injected := errors.New("synthetic sync failure")
			f.store.syncFile = func(at string, file *os.File) error {
				if at == stage {
					return injected
				}
				return file.Sync()
			}
			got, err := f.store.Import(p)
			if !errors.Is(err, injected) {
				t.Fatalf("failure not reported: %+v, %v", got, err)
			}
			if stage == "parent" {
				if !errors.Is(err, ErrSyncUnconfirmed) || got.ID != p.Evidence.ID {
					t.Fatalf("uncertain publication not reported: %+v, %v", got, err)
				}
				ids := []string{first.ID, p.Evidence.ID}
				slices.Sort(ids)
				expectList(t, f.store, engagement, ids...)
				expectState(t, f.store, engagement, p.Evidence.ID, "intact")
			} else {
				if errors.Is(err, ErrSyncUnconfirmed) || got != (core.Evidence{}) {
					t.Fatalf("unpublished record returned: %+v, %v", got, err)
				}
				expectList(t, f.store, engagement, first.ID)
				expectState(t, f.store, engagement, p.Evidence.ID, "missing")
				entries, err := os.ReadDir(filepath.Dir(filepath.Dir(first.ManagedPath)))
				must(t, err)
				if len(entries) != 1 {
					t.Fatalf("left an unpublished staging entry: %v", entries)
				}
			}
			expectState(t, f.store, engagement, first.ID, "intact")
			expectBytes(t, filepath.Join(f.workspace, p.Source), sample)
		})
	}
}
