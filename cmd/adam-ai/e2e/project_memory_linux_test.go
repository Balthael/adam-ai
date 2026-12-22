package adampreview_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencememory"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

const nativeDistribution = "/home/linuxbrew/.linuxbrew/Cellar/engram/3.7.2/bin/engram"
const nativeScope = "adam-evidence-memory-v1/demo/data"

type nativeReferenceFixture struct {
	root, home, state, data, bin, distribution string
	env                                        []string
}

func newNativeReferenceFixture(t *testing.T, projects ...string) nativeReferenceFixture {
	t.Helper()
	if os.Getenv("ADAM_TEST_NATIVE_REFERENCES") != "1" {
		t.Skip("opt in with ADAM_TEST_NATIVE_REFERENCES=1 and the distribution Engram fixture")
	}
	if _, err := os.Lstat("/adam-engram"); !os.IsNotExist(err) {
		t.Fatal("the HOME provisioning test requires a host without /adam-engram")
	}
	root := t.TempDir()
	home, state, data := root+"/home", root+"/state", root+"/data"
	distribution := home + "/.local/lib/adam-ai/engram"
	for _, dir := range []string{filepath.Dir(distribution), state, data} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	executable, err := os.ReadFile(nativeDistribution)
	if err != nil {
		t.Fatalf("distribution fixture unavailable: %v", err)
	}
	if err := os.WriteFile(distribution, executable, 0500); err != nil {
		t.Fatal(err)
	}
	for _, name := range projects {
		project := filepath.Join(root, name)
		if err := os.Mkdir(project, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(project+"/inventory.txt", []byte(evidencestore.InventoryFixtureText), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return nativeReferenceFixture{
		root: root, home: home, state: state, data: data, distribution: distribution, bin: buildProjectConfigurator(t),
		env: []string{"HOME=" + home, "XDG_STATE_HOME=" + state, "XDG_DATA_HOME=" + data},
	}
}

func (f nativeReferenceFixture) setup(t *testing.T, dir, menu string) (func(string, string) string, func()) {
	t.Helper()
	step, wait := launchProjectConfigurator(t, f.bin, dir, append(append([]string{}, f.env...), "TERM=xterm-256color"), 96, 50)
	step("", "Configure ecosystem")
	step(menu, "Select compatible host")
	step("\r", "Select installation destination")
	step("p", "To choose a different project")
	return step, wait
}

func (f nativeReferenceFixture) configure(t *testing.T, dir, before, after, result string) {
	t.Helper()
	step, wait := f.setup(t, dir, "1")
	step("\r", "Engram references: "+before)
	if before != after {
		step("e", after[len(after)-1:])
	}
	step("\r", "Installation Plan")
	step("\r", "Human approval")
	step("y", result)
	step("q", "\x1b[?1049l")
	wait()
}

func (f nativeReferenceFixture) projectData(dir string) string {
	return filepath.Join(f.data, "adam-ai/projects", managedownership.Hash([]byte(dir)))
}

func (f nativeReferenceFixture) db(dir string) string {
	return filepath.Join(f.projectData(dir), nativeScope)
}

func requireNativeStoreAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("unexpected store: %v", err)
	}
}

func (f nativeReferenceFixture) request(t *testing.T, dir, request, decision string, wantExit int, want nativeReply, beforeDecision ...func()) nativeReply {
	t.Helper()
	got, exit := nativeDocumentRequest(t, f.bin, dir, f.env, request, decision, beforeDecision...)
	// Receipt and matches are asserted in the scenario that requested them.
	if exit != wantExit || got.Status != want.Status || got.Integrity != want.Integrity ||
		got.References != want.References || (got.Receipt == nil) != (want.Receipt == nil) ||
		len(got.Matches) != len(want.Matches) || got.Review != nil {
		t.Fatalf("%s: exit=%d status=%s integrity=%s references=%s (%d matches, receipt=%t)",
			request, exit, got.Status, got.Integrity, got.References, len(got.Matches), got.Receipt != nil)
	}
	return got
}

var (
	nativeDraft = nativeReply{Status: "draft-ready"}
	nativeSaved = nativeReply{Status: "verified", Integrity: core.IntegrityIntact, References: "confirmed", Receipt: &projectdocs.Receipt{}}
)

func TestProjectNativeReferences(t *testing.T) {
	f := newNativeReferenceFixture(t, "a", "b")
	a, b := f.root+"/a", f.root+"/b"
	configure := func(dir, before, after string) {
		t.Helper()
		f.configure(t, dir, before, after, "Installation complete")
	}
	run := func(dir, request, decision string, wantExit int, want nativeReply) nativeReply {
		t.Helper()
		return f.request(t, dir, request, decision, wantExit, want)
	}
	configure(a, "OFF", "OFF")
	configure(a, "OFF", "ON")
	db, distribution := f.db, f.distribution
	located := nativeReply{Status: "located", Matches: make([]projectdocs.Receipt, 1)}
	run(a, "initialize-demo", "", 0, nativeDraft)
	run(a, "select inventory demo", "cancel", 0, nativeReply{Status: "cancelled"})
	requireNativeStoreAbsent(t, db(a))
	first := *run(a, "select inventory demo", "confirm", 0, nativeSaved).Receipt
	if got := run(a, "locate", "", 0, located).Matches[0]; got != first {
		t.Fatal("new helper did not locate the confirmed receipt")
	}
	checkNativeExport(t, distribution, db(a), first)

	// Pressing confirm again is not a new approval. A direct retry of the
	// same bridge tuple also leaves exactly one native observation.
	run(a, "confirm", "", 1, nativeReply{Status: "invalid-request"})
	roots, err := projectpaths.Open(a, f.home, f.data, f.state)
	if err != nil {
		t.Fatal(err)
	}
	defer roots.Close()
	if err := evidencememory.ForProject(roots).Save("demo", first.EvidenceID, first.SHA256); err != nil {
		t.Fatal(err)
	}
	checkNativeExport(t, distribution, db(a), first)
	artifact := filepath.Join(f.projectData(a), "engagements/demo/evidence", first.EvidenceID, "artifact")
	mutate := func(raw string) {
		t.Helper()
		if err := os.WriteFile(artifact, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	mutate("X" + evidencestore.InventoryFixtureText[1:])
	run(a, "locate", "", 0, nativeReply{Status: "no-intact-references"})
	run(a, "verify "+first.EvidenceID, "", 1, nativeReply{Status: "unverified", Integrity: core.IntegrityModified})
	mutate(evidencestore.InventoryFixtureText)

	configure(b, "OFF", "OFF")
	run(b, "initialize-demo", "", 0, nativeDraft)
	local := nativeSaved
	local.References = ""
	earlier := *run(b, "select inventory demo", "confirm", 0, local).Receipt
	requireNativeStoreAbsent(t, db(b))
	configure(b, "OFF", "ON")
	run(b, "locate", "", 0, nativeReply{Status: "no-intact-references"})
	requireNativeStoreAbsent(t, db(b))
	second := *run(b, "select inventory demo", "confirm", 0, nativeSaved).Receipt
	if second.ProjectKey == first.ProjectKey || second.EvidenceID == earlier.EvidenceID ||
		run(b, "locate", "", 0, located).Matches[0] != second {
		t.Fatal("B located a foreign or pre-consent receipt")
	}
	aDB, errA := os.Stat(db(a) + "/engram.db")
	bDB, errB := os.Stat(db(b) + "/engram.db")
	if errA != nil || errB != nil || os.SameFile(aDB, bDB) {
		t.Fatalf("expected two physical databases (%v / %v)", errA, errB)
	}
	checkNativeExport(t, distribution, db(b), second)

	before := snapshot(t, db(a))
	configure(a, "ON", "OFF")
	run(a, "locate", "", 0, nativeReply{Status: "references-off"})
	run(a, "select inventory demo", "confirm", 0, local)
	if run(a, "verify "+first.EvidenceID, "", 0, local).Receipt.EvidenceID != first.EvidenceID ||
		!reflect.DeepEqual(before, snapshot(t, db(a))) {
		t.Fatal("disabling references changed the earlier copy or database")
	}
	if raw, err := os.ReadFile(artifact); err != nil || string(raw) != evidencestore.InventoryFixtureText {
		t.Fatalf("the original local copy was not preserved: %v", err)
	}
	bBefore := snapshot(t, db(b))
	if err := os.Link(distribution, f.home+"/linked-engram"); err != nil {
		t.Fatal(err)
	}
	run(b, "locate", "", 0, nativeReply{Status: "references-unavailable"})
	if !reflect.DeepEqual(bBefore, snapshot(t, db(b))) {
		t.Fatal("a rejected distribution file affected the existing database")
	}
	t.Log("Verified native A/B round trips in separate helpers, one observation and zero prompts per database")
}

type nativeReply struct {
	Status     string
	Integrity  core.IntegrityState
	References string
	Review     *projectdocs.Review
	Receipt    *projectdocs.Receipt
	Matches    []projectdocs.Receipt
}

func nativeDocumentRequest(t *testing.T, bin, dir string, env []string, request, decision string, beforeDecision ...func()) (nativeReply, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--document-helper")
	cmd.Dir, cmd.Env = dir, env
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	send := func(line string) {
		t.Helper()
		if _, err := io.WriteString(in, line+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	decode := json.NewDecoder(io.LimitReader(out, 8192))
	decode.DisallowUnknownFields()
	send(request)
	if decision != "" {
		var review nativeReply
		if err := decode.Decode(&review); err != nil || review.Status != "review" || review.Review == nil || review.Receipt != nil {
			t.Fatalf("review: status=%s decode=%v", review.Status, err)
		}
		for _, before := range beforeDecision {
			before()
		}
		send(decision)
	}
	_ = in.Close()
	var reply nativeReply
	readErr := decode.Decode(&reply)
	extraErr := decode.Decode(new(nativeReply))
	waitErr := cmd.Wait()
	if readErr == io.EOF && extraErr == io.EOF && diagnostics.Len() == 0 && cmd.ProcessState.ExitCode() == 1 {
		return nativeReply{}, 1 // Unverified installation: no response at all.
	}
	if readErr != nil || extraErr != io.EOF || diagnostics.Len() != 0 {
		t.Fatalf("helper response: decode=%v end=%v wait=%v stderr bytes=%d", readErr, extraErr, waitErr, diagnostics.Len())
	}
	return reply, cmd.ProcessState.ExitCode()
}

func checkNativeExport(t *testing.T, distribution, db string, want projectdocs.Receipt) {
	t.Helper()
	sink, err := os.Create(filepath.Join(t.TempDir(), "export"))
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session",
		"--clearenv", "--cap-drop", "ALL", "--proc", "/proc", "--dev", "/dev", "--perms", "0700", "--dir", "/run",
		"--ro-bind", distribution, "/adam-engram", "--bind", db, "/data", "--chdir", "/run",
		"--setenv", "HOME", "/run", "--setenv", "ENGRAM_DATA_DIR", "/data", "--setenv", "ENGRAM_NO_UPDATE_CHECK", "1",
		"--", "/adam-engram", "export", "/proc/self/fd/0", "--project", "adam-evidence-demo")
	cmd.Dir, cmd.Env, cmd.Stdin = "/", []string{}, sink
	if err := cmd.Run(); err != nil {
		t.Fatalf("independent export of fixture database: %v", err)
	}
	if _, err := sink.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	var snap struct {
		Observations []struct{ Project, Title, Content string }
		Prompts      []json.RawMessage
	}
	if err := json.NewDecoder(io.LimitReader(sink, 1<<20)).Decode(&snap); err != nil ||
		len(snap.Observations) != 1 || len(snap.Prompts) != 0 {
		t.Fatalf("native DB: %d observations, %d prompts, decode=%v", len(snap.Observations), len(snap.Prompts), err)
	}
	got := snap.Observations[0]
	content := `{"schema":1,"engagement_id":"demo","evidence_id":"` + want.EvidenceID + `","sha256":"` +
		want.SHA256 + `","context":"Manual reference to a verified managed evidence copy."}`
	if got.Project != "adam-evidence-demo" || got.Title != "Adam AI evidence reference "+want.EvidenceID || got.Content != content {
		t.Fatal("native export did not contain exactly the canonical reference")
	}
}
