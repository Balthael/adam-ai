package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkProbeWorkHelperEdges(t *testing.T) {
	svc, ws := workService(t)
	put(t, filepath.Join(ws, "adam-work", "engagement.json"), helperDraft)
	if r, code := talk(t, svc, true, "register\n", "confirm approved\n"); code != 0 || r[len(r)-1].Status != "registered" {
		t.Fatalf("register: %+v %d", r, code)
	}
	put(t, filepath.Join(ws, "adam-work", "findings", "h 01.md"), "# H\n")
	cases := []struct{ first, second, want string }{
		{"archive acme-web finding adam-work/findings/h 01.md\n", "confirm\nextra\n", "invalid-request"},
		{"archive acme-web finding adam-work/findings/h 01.md\n", "CONFIRM\n", "invalid-request"},
		{"archive acme-web finding adam-work/findings/h 01.md\n", "confirm approved\n", "invalid-request"},
		{"archive acme-web finding adam-work/findings/h 01.md\n", "cancel\n", "cancelled"},
		{"archive demo evidence adam-work/findings/h 01.md\n", "", "engagement-unavailable"},
		{"archive acme-web finding ../etc/passwd\n", "", "source-refused"},
		{"archive acme-web\n", "", "invalid-request"},
		{"records\n", "", "invalid-request"},
		{"records acme-web extra\n", "", "invalid-request"},
		{"resume acme-web extra\n", "", "invalid-request"},
		{"records demo\n", "", "records-unavailable"},
		{"register extra\n", "", "invalid-request"},
		{"archive acme-web finding adam-work/" + strings.Repeat("a", 600) + ".md\n", "", "invalid-request"},
	}
	for _, c := range cases {
		r, code := talk(t, svc, true, c.first, c.second)
		if len(r) == 0 || r[len(r)-1].Status != c.want {
			t.Errorf("%q/%q: %+v %d", c.first, c.second, r, code)
		}
	}
	// Nothing was archived by any of the above.
	if r, _ := talk(t, svc, true, "records acme-web\n", ""); len(r) != 1 || len(r[0].Records) != 0 {
		t.Fatalf("records after refusals: %+v", r)
	}
	// Installation changed before the request is served.
	if r, _ := talk(t, svc, false, "archive acme-web finding adam-work/findings/h 01.md\n", "confirm\n"); len(r) != 1 || r[0].Status != "installation-changed" {
		t.Fatalf("recheck before review: %+v", r)
	}
	// Installation changed between the review and the confirmation.
	calls := 0
	r, code := talkWith(t, svc, func() bool { calls++; return calls == 1 }, "archive acme-web finding adam-work/findings/h 01.md\n", "confirm\n")
	if code != 1 || len(r) != 2 || r[0].Status != "archive-review" || r[1].Status != "installation-changed" {
		t.Fatalf("recheck after review: %+v %d", r, code)
	}
	if r, _ := talk(t, svc, true, "records acme-web\n", ""); len(r) != 1 || len(r[0].Records) != 0 {
		t.Fatalf("archived despite changed installation: %+v", r)
	}
	// Space path archives.
	r, code = talk(t, svc, true, "archive acme-web finding adam-work/findings/h 01.md\n", "confirm\n")
	if code != 0 || r[len(r)-1].Status != "archived" || r[len(r)-1].Record.Name != "h 01.md" {
		t.Fatalf("archive: %+v %d", r, code)
	}
	if _, err := os.Stat(filepath.Join(ws, "adam-work", "resume")); err == nil {
		t.Fatal("resume created without resume")
	}
}
