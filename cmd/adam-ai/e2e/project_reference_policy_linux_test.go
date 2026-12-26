package adampreview_test

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
	"golang.org/x/sys/unix"
)

func TestProjectReferenceConsentDuringReview(t *testing.T) {
	f := newNativeReferenceFixture(t, "a")
	a := f.root + "/a"
	f.configure(t, a, "OFF", "ON", "Installation complete")
	f.request(t, a, "locate", "", 0, nativeReply{Status: "no-intact-references"})
	f.request(t, a, "initialize-demo", "", 0, nativeDraft)

	expectNoPublication := func(t *testing.T) {
		t.Helper()
		requireNativeStoreAbsent(t, f.db(a))
		requireNativeStoreAbsent(t, f.projectData(a)+"/engagements/demo/evidence")
	}
	expectNoPublication(t)
	for _, policy := range [][2]string{{"ON", "OFF"}, {"OFF", "ON"}} {
		t.Run(policy[0]+" to "+policy[1], func(t *testing.T) {
			f.request(t, a, "select inventory demo", "confirm", 1, nativeReply{Status: "installation-changed"}, func() {
				f.configure(t, a, policy[0], policy[1], "Installation complete")
			})
			expectNoPublication(t)
		})
	}
	t.Run("busy project refuses both operations", func(t *testing.T) {
		dir, err := os.Open(a)
		mustReferenceFixture(t, err)
		defer dir.Close()
		mustReferenceFixture(t, unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB))
		f.request(t, a, "select inventory demo", "confirm", 1, nativeReply{Status: "installation-changed"})
		f.configure(t, a, "ON", "OFF", "project busy; review a new plan")
		expectNoPublication(t)
	})

	step, wait := f.setup(t, a, "1")
	step("\r", "Engram references: ON")
	step("\r", "No changes needed.")
	step("q", "\x1b[?1049l")
	wait()

	first := *f.request(t, a, "select inventory demo", "confirm", 0, nativeSaved).Receipt
	second := *f.request(t, a, "select inventory demo", "confirm", 0, nativeSaved).Receipt
	matches := f.request(t, a, "locate", "", 0, nativeReply{Status: "located", Matches: make([]projectdocs.Receipt, 2)}).Matches
	if first == second || !((matches[0] == first && matches[1] == second) || (matches[0] == second && matches[1] == first)) {
		t.Fatal("persisted consent did not allow both distinct receipts")
	}
}

func TestProjectReferenceProvisioningAndLocalBinding(t *testing.T) {
	f := newNativeReferenceFixture(t, "a", "b")
	a, b := f.root+"/a", f.root+"/b"
	f.configure(t, a, "OFF", "ON", "Installation complete")
	f.request(t, a, "initialize-demo", "", 0, nativeDraft)
	first := *f.request(t, a, "select inventory demo", "confirm", 0, nativeSaved).Receipt
	located := nativeReply{Status: "located", Matches: make([]projectdocs.Receipt, 1)}
	f.request(t, a, "locate", "", 0, located)

	db := f.db(a)
	before := snapshot(t, db)
	for _, raw := range before {
		for _, excluded := range []string{a, f.home, f.root, evidencestore.InventoryFixtureText[:24], "inventory.txt"} {
			if strings.Contains(raw, excluded) {
				t.Fatal("the reference store contains more than reference metadata")
			}
		}
	}
	unchanged := func(t *testing.T) {
		t.Helper()
		if !maps.Equal(before, snapshot(t, db)) {
			t.Fatal("the populated reference store changed")
		}
	}
	unavailable := nativeReply{Status: "references-unavailable"}
	t.Run("unexpected store file", func(t *testing.T) {
		foreign := db + "/notes.txt"
		mustReferenceFixture(t, os.WriteFile(foreign, []byte("fixture"), 0600))
		withForeign := snapshot(t, db)
		f.request(t, a, "locate", "", 0, unavailable)
		if !maps.Equal(withForeign, snapshot(t, db)) {
			t.Fatal("rejected access changed the store")
		}
		mustReferenceFixture(t, os.Rename(foreign, f.root+"/notes.txt"))
		unchanged(t)
	})

	for _, variant := range []string{"writable binary", "non-private parent", "symlink", "not ELF", "missing"} {
		t.Run(variant, func(t *testing.T) {
			dist := f.distribution
			switch variant {
			case "writable binary":
				mustReferenceFixture(t, os.Chmod(dist, 0700))
				defer func() { mustReferenceFixture(t, os.Chmod(dist, 0500)) }()
			case "non-private parent":
				parent := filepath.Dir(dist)
				mustReferenceFixture(t, os.Chmod(parent, 0750))
				defer func() { mustReferenceFixture(t, os.Chmod(parent, 0700)) }()
			default:
				provisioned := dist + ".provisioned"
				mustReferenceFixture(t, os.Rename(dist, provisioned))
				defer func() { mustReferenceFixture(t, os.Rename(provisioned, dist)) }()
				if variant == "symlink" {
					mustReferenceFixture(t, os.Symlink(provisioned, dist))
				}
				if variant == "not ELF" {
					mustReferenceFixture(t, os.WriteFile(dist, []byte("non-ELF fixture"), 0500))
				}
			}
			f.request(t, a, "locate", "", 0, unavailable)
			if variant == "missing" {
				local := nativeSaved
				local.References = "unconfirmed"
				receipt := f.request(t, a, "select inventory demo", "confirm", 0, local).Receipt
				local.References = ""
				if receipt.EvidenceID == first.EvidenceID ||
					*f.request(t, a, "verify "+receipt.EvidenceID, "", 0, local).Receipt != *receipt {
					t.Fatal("a missing dependency prevented local publication or verification")
				}
			}
			unchanged(t)
		})
	}
	if f.request(t, a, "locate", "", 0, located).Matches[0] != first {
		t.Fatal("the store did not recover after provisioning was restored")
	}

	t.Run("foreign reference database confers no local authority", func(t *testing.T) {
		f.configure(t, b, "OFF", "ON", "Installation complete")
		f.request(t, b, "initialize-demo", "", 0, nativeDraft)
		raw, err := os.ReadFile(db + "/engram.db")
		mustReferenceFixture(t, err)
		mustReferenceFixture(t, os.MkdirAll(f.db(b), 0700))
		mustReferenceFixture(t, os.WriteFile(f.db(b)+"/engram.db", raw, 0600))
		f.request(t, b, "locate", "", 0, nativeReply{Status: "no-intact-references"})
		requireNativeStoreAbsent(t, f.projectData(b)+"/engagements/demo/evidence")
		unchanged(t)
	})

	t.Run("editing consent is not approval", func(t *testing.T) {
		binding := filepath.Join(f.state, "adam-ai/projects", first.ProjectKey, "document-operator.json")
		original, err := os.ReadFile(binding)
		mustReferenceFixture(t, err)
		edited := bytes.Replace(original, []byte(`,"References":true`), nil, 1)
		if bytes.Equal(edited, original) {
			t.Fatal("the fixture was not opted in")
		}
		mustReferenceFixture(t, os.WriteFile(binding, edited, 0600))
		f.request(t, a, "locate", "", 1, nativeReply{})
		mustReferenceFixture(t, os.WriteFile(binding, original, 0600))
		f.request(t, a, "locate", "", 1, nativeReply{})
		unchanged(t)
	})
}

func TestProjectReferenceWithdrawal(t *testing.T) {
	f := newNativeReferenceFixture(t, "a")
	a := f.root + "/a"
	f.configure(t, a, "OFF", "ON", "Installation complete")
	f.request(t, a, "initialize-demo", "", 0, nativeDraft)
	f.request(t, a, "select inventory demo", "confirm", 0, nativeSaved)
	before := snapshot(t, f.projectData(a))
	step, wait := f.setup(t, a, "3")
	step("\r", "All required managed files verified.")
	step("r", "Removal Plan")
	step("\r", "Human approval")
	step("y", "Removal complete")
	step("q", "\x1b[?1049l")
	wait()
	f.request(t, a, "locate", "", 1, nativeReply{})
	if !maps.Equal(before, snapshot(t, f.projectData(a))) {
		t.Fatal("withdrawal changed evidence or the reference database")
	}
}

func mustReferenceFixture(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
