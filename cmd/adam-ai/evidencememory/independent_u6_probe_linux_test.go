package evidencememory

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const otherEvidence = "fedcba9876543210fedcba9876543210"

func scopeData(f labFixture, owner string) string {
	return filepath.Join(f.xdg, namespace, owner, "data")
}

// S4 · L1 §6: a reference never crosses engagements (real Engram).
func TestIndependentU6RealEngramCrossEngagement(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	if err := b.Save("engagement-a", evidenceID, digest); err != nil {
		t.Fatal(err)
	}
	wantRecall(t, b, "engagement-a", evidenceID, digest, true, "")
	wantRecall(t, b, "engagement-b", evidenceID, digest, false, "")
	wantRecall(t, b, "engagement-a", otherEvidence, digest, false, "")
	wantRecall(t, b, "engagement-a", evidenceID, strings.Repeat("f", 64), false, "")
	if _, err := os.Lstat(filepath.Join(f.xdg, namespace, "engagement-b")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("recall created a foreign scope: %v", err)
	}
}

// S4 · foreign memory in the scoped project fails closed; other projects are ignored.
func TestIndependentU6RealEngramForeignMemory(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	if err := b.Save("engagement-a", evidenceID, digest); err != nil {
		t.Fatal(err)
	}
	run := filepath.Join(f.xdg, namespace, "engagement-a", "run")
	native := func(project, title, content string) {
		cmd, cancel := nativeCommand(run, scopeData(f, "engagement-a"), "save", title, content, "--project", project)
		defer cancel()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("native save: %v %s", err, out)
		}
	}
	native("unrelated-project", "unrelated synthetic note", "synthetic")
	got, err := b.Recall("engagement-a", evidenceID, digest)
	if err != nil || !got {
		t.Fatalf("unrelated project hid a registered reference: %v, %v", got, err)
	}
	native("adam-evidence-engagement-a", "Adam AI evidence reference "+otherEvidence,
		`{"schema":1,"engagement_id":"engagement-b","evidence_id":"`+otherEvidence+`","sha256":"`+digest+`","context":"x"}`)
	if got, err := b.Recall("engagement-a", evidenceID, digest); got || err == nil {
		t.Fatalf("foreign record in scope accepted: %v, %v", got, err)
	}
	if err := b.Save("engagement-a", otherEvidence, digest); err == nil {
		t.Fatal("save succeeded over foreign memory")
	}
}

// S4 · L1 §6: failures are never reported as success or as absence.
func TestIndependentU6InjectedEngramFailures(t *testing.T) {
	requireNativeRunner(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	fake := func(name string) string { return filepath.Join(wd, "testdata", "independent-u6-"+name+".sh") }
	for _, name := range []string{"fail", "silent", "garbage"} {
		t.Run("empty-store-"+name, func(t *testing.T) {
			f := makeLab(t)
			b := f.bridge(t)
			b.binary = fake(name)
			if err := b.Save("engagement-a", evidenceID, digest); err == nil {
				t.Fatal("save reported success")
			}
		})
		t.Run("populated-store-"+name, func(t *testing.T) {
			f := makeLab(t)
			b := f.bridge(t)
			if err := b.Save("engagement-a", evidenceID, digest); err != nil {
				t.Fatal(err)
			}
			b.binary = fake(name)
			got, err := b.Recall("engagement-a", evidenceID, digest)
			if err == nil {
				t.Fatalf("failing Engram reported a definite status: %v", got)
			}
			b.binary = engramPath
			wantRecall(t, b, "engagement-a", evidenceID, digest, true, "")
		})
	}
	t.Run("writable-binary", func(t *testing.T) {
		f := makeLab(t)
		b := f.bridge(t)
		copyPath := filepath.Join(f.lab, "engram")
		raw, err := os.ReadFile(fake("silent"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(copyPath, raw, 0700); err != nil {
			t.Fatal(err)
		}
		b.binary = copyPath
		if err := b.Save("engagement-a", evidenceID, digest); err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Fatalf("writable executable accepted: %v", err)
		}
	})
}

// S4 · L1 §§6,9: concurrent registration never duplicates nor reports false success.
func TestIndependentU6RealEngramConcurrentSave(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func(i int) { defer wg.Done(); errs[i] = b.Save("engagement-a", evidenceID, digest) }(i)
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if !strings.Contains(err.Error(), "busy") {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok == 0 {
		t.Fatal("no save succeeded")
	}
	wantRecall(t, b, "engagement-a", evidenceID, digest, true, "")
	if err := b.Save("engagement-a", evidenceID, digest); err != nil {
		t.Fatalf("idempotent save: %v", err)
	}
	wantRecall(t, b, "engagement-a", evidenceID, digest, true, "")
}

// S4: Engram may record its own run directory, not the artifact's source.
func TestIndependentU6RealEngramStoresOnlyReference(t *testing.T) {
	requireNativeRunner(t)
	f := makeLab(t)
	b := f.bridge(t)
	if err := b.Save("engagement-a", evidenceID, digest); err != nil {
		t.Fatal(err)
	}
	for name, raw := range snapshotDir(t, scopeData(f, "engagement-a")) {
		for _, needle := range []string{f.work, filepath.Join(f.home, ".local/share/adam-ai/evidence"), "sample.txt"} {
			if bytes.Contains(raw, []byte(needle)) {
				t.Errorf("artifact path or name found in %s", name)
			}
		}
	}
	entries, _ := os.ReadDir(filepath.Join(f.xdg, namespace, "engagement-a", "run"))
	if len(entries) != 0 {
		t.Fatalf("Engram left files in its HOME: %v", entries)
	}
}

func snapshotDir(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = raw
	}
	return out
}
