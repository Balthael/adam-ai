package evidencememory

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

const (
	engagement = "fixture-one"
	evidenceID = "0123456789abcdef0123456789abcdef"
	digest     = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

type labFixture struct {
	lab, home, work, xdg string
}

func makeLab(t *testing.T) labFixture {
	t.Helper()
	lab, err := os.MkdirTemp("/tmp", "adam-evidence-memory-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(lab); err != nil {
			t.Errorf("clean synthetic lab: %v", err)
		}
	})
	f := labFixture{lab, filepath.Join(lab, "home"), filepath.Join(lab, "workspace"), filepath.Join(lab, "home", ".local", "share")}
	for _, dir := range []string{f.home, f.work} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f labFixture) bridge(t *testing.T) *Bridge {
	t.Helper()
	b, err := New(f.lab, f.home, f.work, f.xdg)
	if err != nil || b == nil {
		t.Fatalf("New = %v, %v; want configured bridge", b, err)
	}
	return b
}

func wantRecall(t *testing.T, b *Bridge, project, id, hash string, want bool, wantError string) {
	t.Helper()
	got, err := b.Recall(project, id, hash)
	if got != want || errorText(err) != wantError {
		t.Errorf("Recall = (%v, %q); want (%v, %q)", got, errorText(err), want, wantError)
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestRejectsNonLabRoots(t *testing.T) {
	f := makeLab(t)
	alias := filepath.Join(f.work, "alias")
	if err := os.Symlink(f.lab, alias); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, lab, home, work, xdg string
	}{
		{"dirty-lab", f.lab + "/.", f.home, f.work, f.xdg},
		{"different-home", f.lab, f.work, f.work, f.xdg},
		{"different-workspace", f.lab, f.home, f.lab, f.xdg},
		{"different-xdg", f.lab, f.home, f.work, f.lab + "/data"},
		{"linked-lab", alias, alias + "/home", alias + "/workspace", alias + "/home/.local/share"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b, err := New(tt.lab, tt.home, tt.work, tt.xdg)
			if b != nil || errorText(err) != "evidence memory requires an isolated lab HOME, workspace and XDG data directory" {
				t.Errorf("New = %v, %v; want rejected roots", b, err)
			}
		})
	}
}

func TestRejectsInvalidReferenceBeforeAnyStorage(t *testing.T) {
	f := makeLab(t)
	b := f.bridge(t)
	for _, tt := range []struct {
		name, owner, id, hash, message string
	}{
		{"engagement", "../lab", evidenceID, digest, "invalid engagement ID"},
		{"evidence", engagement, strings.ToUpper(evidenceID), digest, "invalid evidence ID"},
		{"digest", engagement, evidenceID, digest + "a", "invalid evidence SHA-256"},
		{"path", engagement, "fixture-path", digest, "invalid evidence ID"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := b.Save(tt.owner, tt.id, tt.hash); errorText(err) != tt.message {
				t.Errorf("Save error = %v; want %q", err, tt.message)
			}
			wantRecall(t, b, tt.owner, tt.id, tt.hash, false, tt.message)
		})
	}
	if _, err := os.Lstat(f.xdg); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("rejected references created storage or could not be checked: %v", err)
	}
}

func TestMissingEngramIsNotAnUnregisteredReference(t *testing.T) {
	f := makeLab(t)
	b := f.bridge(t)
	b.binary = filepath.Join(f.lab, "missing-engram")
	want := "Engram is unavailable: the lab executable is missing"
	wantRecall(t, b, engagement, evidenceID, digest, false, want)
	if err := b.Save(engagement, evidenceID, digest); errorText(err) != want {
		t.Errorf("Save error = %v; want %q", err, want)
	}
	if _, err := os.Lstat(f.xdg); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing Engram created storage or could not be checked: %v", err)
	}
}

func TestRealEngramManualReference(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	const marker = "synthetic fixture bytes not sent to Engram"
	if err := os.WriteFile(filepath.Join(f.work, "synthetic-input"), []byte(marker), 0600); err != nil {
		t.Fatal(err)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(marker)))
	wantRecall(t, b, engagement, evidenceID, hash, false, "")
	if err := b.Save(engagement, evidenceID, hash); err != nil {
		t.Fatalf("first native Save: %v", err)
	}
	for _, name := range []string{namespace, namespace + "/" + engagement, namespace + "/" + engagement + "/run", namespace + "/" + engagement + "/data"} {
		info, err := os.Lstat(filepath.Join(f.xdg, name))
		if err != nil || info.Mode() != os.ModeDir|0700 {
			t.Errorf("%s is not a private 0700 directory: %v, %v", name, info, err)
		}
	}
	b = f.bridge(t)
	wantRecall(t, b, engagement, evidenceID, hash, true, "")
	wantRecall(t, b, engagement, evidenceID, digest, false, "")
	wantRecall(t, b, "fixture-two", evidenceID, hash, false, "")
	if _, err := os.Lstat(filepath.Join(f.xdg, namespace, "fixture-two")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("recalling absent engagement modified storage: %v", err)
	}
	if err := b.Save("fixture-two", evidenceID, digest); err != nil {
		t.Fatalf("second engagement native Save: %v", err)
	}
	wantRecall(t, b, "fixture-two", evidenceID, digest, true, "")
	wantRecall(t, b, "fixture-two", evidenceID, hash, false, "")
	wantRecall(t, b, engagement, evidenceID, digest, false, "")
	before, stored := inspectReference(t, f, engagement)
	if err := b.Save(engagement, evidenceID, hash); err != nil {
		t.Fatalf("repeat of confirmed native Save: %v", err)
	}
	after, _ := inspectReference(t, f, engagement)
	if !bytes.Equal(before, after) {
		t.Fatal("repeat save changed the confirmed observation")
	}
	for _, private := range []string{marker, f.work, "synthetic-input"} {
		if bytes.Contains(stored, []byte(private)) {
			t.Fatal("native export contains the artifact bytes, path or name")
		}
	}
}

func inspectReference(t *testing.T, f labFixture, owner string) ([]byte, []byte) {
	t.Helper()
	scopeDir := filepath.Join(f.xdg, namespace, owner)
	got, err := nativePipeExport(filepath.Join(scopeDir, "run"), filepath.Join(scopeDir, "data"), "adam-evidence-"+owner)
	if err != nil {
		t.Fatalf("independent native export of synthetic lab: %v", err)
	}
	var export struct {
		Observations []json.RawMessage `json:"observations"`
		Prompts      []json.RawMessage `json:"prompts"`
	}
	if err := json.Unmarshal(got, &export); err != nil || len(export.Observations) != 1 || len(export.Prompts) != 0 {
		t.Fatalf("native observations=%d, prompts=%d, decode=%v; want 1/0/nil", len(export.Observations), len(export.Prompts), err)
	}
	return export.Observations[0], got
}

func TestRealEngramFailedRecoveryIsNotAbsence(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	data := filepath.Join(f.xdg, namespace, engagement, "data")
	prepareScope(t, data)
	database := filepath.Join(data, "engram.db")
	payload := []byte(strings.Repeat("synthetic corrupt database ", 200))
	if err := os.WriteFile(database, payload, 0600); err != nil {
		t.Fatal(err)
	}
	want := "Engram is unavailable: evidence references could not be verified"
	wantRecall(t, b, engagement, evidenceID, digest, false, want)
	if err := b.Save(engagement, evidenceID, digest); errorText(err) != want {
		t.Errorf("Save error = %v; want %q", err, want)
	}
	if got, err := os.ReadFile(database); err != nil || !bytes.Equal(got, payload) {
		t.Errorf("corrupt synthetic database was not preserved: %v", err)
	}
}

func TestRealEngramRejectsPartialReferenceMatches(t *testing.T) {
	requireNativeRunner(t)
	ref := newReference(engagement, evidenceID, digest)
	for _, tt := range []struct {
		name, title, content string
	}{
		{"wrong title", ref.title() + " suffix", ref.content()},
		{"matching substring", ref.title(), ref.content() + " suffix"},
		{"additional field", ref.title(), strings.TrimSuffix(ref.content(), "}") + `,"extra":"fixture"}`},
		{"different owner in content", ref.title(), newReference("fixture-two", evidenceID, digest).content()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := makeLab(t)
			b := f.bridge(t)
			dir := filepath.Join(f.xdg, namespace, engagement)
			run, data := filepath.Join(dir, "run"), filepath.Join(dir, "data")
			prepareScope(t, data)
			cmd, cancel := nativeCommand(run, data, "save", tt.title, tt.content, "--project", ref.project())
			defer cancel()
			if err := cmd.Run(); err != nil {
				t.Fatalf("inject synthetic record: %v", err)
			}
			want := "Engram is unavailable: evidence references could not be verified"
			wantRecall(t, b, engagement, evidenceID, digest, false, want)
			if err := b.Save(engagement, evidenceID, digest); errorText(err) != want {
				t.Errorf("Save error = %v; want %q", err, want)
			}
			inspectReference(t, f, engagement) // Still one observation: Save did not overwrite or append.
		})
	}
}

func TestUnsafeMemoryPathsDoNotTouchExternalEntries(t *testing.T) {
	requireNativeRunner(t)
	for _, tt := range []struct {
		name string
		link func(string, string) error
	}{
		{"database symlink", os.Symlink},
		{"database hard link", os.Link},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := makeLab(t)
			b := f.bridge(t)
			data := filepath.Join(f.xdg, namespace, engagement, "data")
			prepareScope(t, data)
			external := filepath.Join(f.work, "untouched")
			const marker = "synthetic control file"
			if err := os.WriteFile(external, []byte(marker), 0600); err != nil {
				t.Fatal(err)
			}
			if err := tt.link(external, filepath.Join(data, "engram.db")); err != nil {
				t.Fatal(err)
			}
			want := "Engram is unavailable: the lab memory directory is unsafe or inaccessible"
			wantRecall(t, b, engagement, evidenceID, digest, false, want)
			if err := b.Save(engagement, evidenceID, digest); errorText(err) != want {
				t.Errorf("Save error = %v; want %q", err, want)
			}
			if got, err := os.ReadFile(external); string(got) != marker || err != nil {
				t.Errorf("external control file changed: %v", err)
			}
		})
	}
}

func prepareScope(t *testing.T, data string) {
	t.Helper()
	for _, path := range []string{data, filepath.Join(filepath.Dir(data), "run")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
}

func requireNativeRunner(t *testing.T) {
	t.Helper()
	tmp := os.Getenv("TMPDIR")
	var scratchFS unix.Statfs_t
	privateTmp := tmp == "/tmp" && unix.Statfs(tmp, &scratchFS) == nil && scratchFS.Type == unix.TMPFS_MAGIC
	if testing.Short() || os.Getenv("HOME") != "/lab/home" || (tmp != "/lab/tmp" && !privateTmp) {
		t.Skip("requires the isolated U6 runner")
	}
	area, areaErr := os.Lstat("/lab/tmp")
	binary, binaryErr := os.Lstat("/engram")
	var mount unix.Statfs_t
	if areaErr != nil || !area.IsDir() || binaryErr != nil || !binary.Mode().IsRegular() ||
		unix.Statfs("/engram", &mount) != nil || mount.Flags&unix.ST_RDONLY == 0 {
		t.Skip("isolated runner area or read-only /engram unavailable")
	}
}

func nativeCommand(dir, data string, args ...string) (*exec.Cmd, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	cmd := exec.CommandContext(ctx, "/engram", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"HOME=" + dir, "XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir,
		"XDG_STATE_HOME=" + dir, "XDG_CACHE_HOME=" + dir, "TMPDIR=" + dir,
		"ENGRAM_DATA_DIR=" + data, "ENGRAM_NO_UPDATE_CHECK=1",
	}
	return cmd, cancel
}

func TestRealEngramColdExportContract(t *testing.T) {
	requireNativeRunner(t)
	dir, data := t.TempDir(), t.TempDir()
	_, err := nativePipeExport(dir, data, "adam-evidence-"+engagement)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("cold scoped export returned %v; want exit status 1", err)
	}
	got, err := nativePipeExport(dir, data, "")
	if err != nil {
		t.Fatalf("cold physical store export: %v", err)
	}
	found, err := containsReference(got, newReference(engagement, evidenceID, digest))
	if found || err != nil {
		t.Fatalf("verified cold physical export = (%v, %v); want (false, nil)", found, err)
	}

	// A physical DB can contain the scoped record even when the unscoped
	// export still says empty. That export cannot authorize a retry.
	ref := newReference(engagement, evidenceID, digest)
	cmd, cancel := nativeCommand(dir, data, "save", ref.title(), ref.content(), "--project", ref.project())
	defer cancel()
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		project string
		found   bool
	}{{"", false}, {ref.project(), true}} {
		raw, err := nativePipeExport(dir, data, tt.project)
		if err != nil {
			t.Fatal(err)
		}
		if found, err := containsReference(raw, ref); found != tt.found || err != nil {
			t.Errorf("project %q: (%v, %v); want (%v, nil)", tt.project, found, err, tt.found)
		}
	}
}

func nativePipeExport(dir, data, project string) ([]byte, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	defer w.Close()
	if err := r.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, err
	}
	args := []string{"export", "/proc/self/fd/3"}
	if project != "" {
		args = append(args, "--project", project)
	}
	cmd, cancel := nativeCommand(dir, data, args...)
	defer cancel()
	cmd.ExtraFiles = []*os.File{w}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	w.Close()
	got, readErr := io.ReadAll(io.LimitReader(r, 4097))
	r.Close()
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	if len(got) > 4096 {
		return nil, errors.New("synthetic native export above test limit")
	}
	return got, readErr
}
