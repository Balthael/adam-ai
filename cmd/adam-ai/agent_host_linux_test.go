package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/agentcontext"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
)

func TestU7HostProofRequiresCurrentCompleteReply(t *testing.T) {
	const complete = `{"request":"current","host":"opencode v2.4.3","discovered":false,"configured":false,"denied":false,"queued":false,"modelRun":false}`
	for _, tc := range []struct {
		line, id string
		ok       bool
	}{
		{complete, "current", true},
		{complete, "previous", false},
		{`{"request":"current","host":"opencode v2.4.3"}`, "current", false},
		{`{`, "current", false},
	} {
		if _, err := readHostProof([]byte(tc.line), tc.id); (err == nil) != tc.ok {
			t.Fatalf("unexpected result for %q: %v", tc.line, err)
		}
	}
}

func coreHostTestSite(t *testing.T) intake.Site {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"/home", "/workspace"} {
		if err := os.Mkdir(dir+name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	site, err := intake.NewSite(dir, dir+"/home", dir+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	return site
}

func installCoreHostTestRole(t *testing.T, site intake.Site, role string) {
	t.Helper()
	resource, err := site.ForResource(role, "")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := resource.Preview(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := resource.Apply(plan, true); err != nil {
		t.Fatal(err)
	}
}

func TestCoreHostRejectsOrReportsInternalsWithoutContactingHost(t *testing.T) {
	const analyst, reviewer = string(agentcontext.Analyst), string(agentcontext.Reviewer)
	for _, tc := range []struct {
		name, id, installed, want, wantErr string
		packet                             *agentcontext.Package
	}{
		{"installed Analyst diagnostic", analyst, analyst, "Verified private/local, not loaded in the isolated host.", "", nil},
		{"installed Reviewer diagnostic", reviewer, reviewer, "Verified private/local, not loaded in the isolated host.", "", nil},
		{"absent Analyst diagnostic", analyst, "", "Absent locally; not loaded in the isolated host.", "", nil},
		{"absent Reviewer diagnostic", reviewer, "", "Absent locally; not loaded in the isolated host.", "", nil},
		{"delivery without resolver", reviewer, reviewer, "", "private delivery requires an approved route resolver", &agentcontext.Package{Role: agentcontext.Reviewer}},
		{"delivery to primary", "adam-orchestrator", "adam-orchestrator", "", "packet must select a matching internal role", &agentcontext.Package{Role: "adam-orchestrator"}},
		{"delivery to wrong internal", analyst, analyst, "", "packet must select a matching internal role", &agentcontext.Package{Role: agentcontext.Reviewer}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			site := coreHostTestSite(t)
			if tc.installed != "" {
				installCoreHostTestRole(t, site, tc.installed)
			}
			ui, probe := net.Pipe()
			defer probe.Close()
			observed := make(chan error, 1)
			go func() {
				defer probe.Close()
				var req json.RawMessage
				observed <- json.NewDecoder(probe).Decode(&req)
			}()
			check, _ := coreHostChannel(site, ui, nil)
			got, err := check(tc.id, tc.packet)
			ui.Close()
			if readErr := <-observed; !errors.Is(readErr, io.EOF) {
				t.Errorf("unexpected channel traffic: %v", readErr)
			}
			if tc.wantErr != "" {
				if got != "" || err == nil || err.Error() != tc.wantErr {
					t.Errorf("check = %q, %v; want only %q", got, err, tc.wantErr)
				}
			} else if got != tc.want || err != nil {
				t.Errorf("check = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestCoreHostResolvesBeforeSendingPacketOnSameChannel(t *testing.T) {
	site := coreHostTestSite(t)
	const role = string(agentcontext.Reviewer)
	installCoreHostTestRole(t, site, role)
	packet := &agentcontext.Package{Role: agentcontext.Reviewer, EngagementID: "synthetic"}
	packetBytes, err := json.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	refs := []string{"fixture/child", "fixture/child#u7-effort", "fixture/parent"}
	for _, tc := range []struct {
		name, route, wantError string
		before, after          error
		drift                  bool
	}{
		{name: "explicit", route: refs[1]},
		{name: "inherit"},
		{name: "resolver refused", before: agentcontext.ErrStale, wantError: agentcontext.ErrStale.Error()},
		{name: "unavailable", route: "fixture/child#missing", wantError: "resolved model is not in the isolated host catalog"},
		{name: "expired during catalog", route: refs[1], after: agentcontext.ErrStale, wantError: agentcontext.ErrStale.Error()},
		{name: "changed model during catalog", route: refs[1], drift: true, wantError: "reviewed route changed during catalog lookup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui, probe := net.Pipe()
			defer ui.Close()
			defer probe.Close()
			if err := probe.SetDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			checked, done := make(chan struct{}), make(chan struct{})
			count := 0
			check, _ := coreHostChannel(site, ui, func(id string, got *agentcontext.Package) (string, error) {
				if id != role || got != packet {
					t.Error("resolver did not receive the selected packet")
				}
				count++
				if count == 1 {
					return tc.route, tc.before
				}
				close(checked)
				if tc.drift {
					return refs[2], nil
				}
				return tc.route, tc.after
			})
			go func() {
				defer close(done)
				defer probe.Close()
				dec, enc := json.NewDecoder(probe), json.NewEncoder(probe)
				var req map[string]string
				err := dec.Decode(&req)
				if tc.before != nil {
					if !errors.Is(err, io.EOF) {
						t.Errorf("invalid approval reached the host: %#v, %v", req, err)
					}
					return
				}
				if err != nil || len(req) != 2 || req["operation"] != "catalog" {
					t.Errorf("first request disclosed unexpected data: %#v, %v", req, err)
					return
				}
				if err := enc.Encode(map[string]any{
					"host": isolatedHostVersion, "request": req["request"], "catalog": refs,
				}); err != nil {
					t.Error(err)
					return
				}
				req = nil
				err = dec.Decode(&req)
				if tc.wantError != "" {
					if !errors.Is(err, io.EOF) {
						t.Errorf("resolver refusal sent a second request: %#v, %v", req, err)
					}
					return
				}
				select {
				case <-checked:
				default:
					t.Error("packet sent before resolver ran")
				}
				if err != nil || len(req) != 6 || req["operation"] != "deliver" || req["id"] != role || req["route"] != tc.route ||
					req["packet"] != string(packetBytes) || req["content"] == "" {
					t.Errorf("unexpected delivery request: %#v, %v", req, err)
					return
				}
				model := hostModel{"fixture", "parent", "default"}
				if tc.route != "" {
					model = hostModel{"fixture", "child", "u7-effort"}
				}
				if err := enc.Encode(map[string]any{
					"host": isolatedHostVersion, "request": req["request"], "role": role, "mode": "subagent",
					"discovered": true, "configured": true, "denied": true, "queued": true,
					"modelRun": false, "sessionModel": model,
				}); err != nil {
					t.Error(err)
				}
			}()
			text, err := check(role, packet)
			ui.Close()
			<-done
			if tc.wantError != "" {
				if text != "" || err == nil || err.Error() != tc.wantError {
					t.Fatalf("check = %q, %v; want %q and no output", text, err, tc.wantError)
				}
				return
			}
			model := tc.route
			if model == "" {
				model = refs[2]
			}
			want := "Discovered and configured in isolated host. Model: " + model + ". Permission checks: denied. Inference: not tested."
			if text != want || err != nil {
				t.Fatalf("check = %q, %v; want %q", text, err, want)
			}
		})
	}
}

func TestCoreHostNoCatalogBeforeLocalAuthorization(t *testing.T) {
	site := coreHostTestSite(t)
	const role = string(agentcontext.Reviewer)
	installCoreHostTestRole(t, site, role)
	ui, host := net.Pipe()
	defer host.Close()
	observed := make(chan []string, 1)
	go func() {
		var ops []string
		dec := json.NewDecoder(host)
		for {
			var req map[string]string
			if dec.Decode(&req) != nil {
				observed <- ops
				return
			}
			ops = append(ops, req["operation"])
			_ = json.NewEncoder(host).Encode(map[string]any{
				"host": isolatedHostVersion, "request": req["request"], "catalog": []string{},
			})
		}
	}()
	check, _ := coreHostChannel(site, ui, func(string, *agentcontext.Package) (string, error) {
		return "", agentcontext.ErrStale
	})
	_, err := check(role, &agentcontext.Package{Role: agentcontext.Reviewer})
	ui.Close()
	ops := <-observed
	if !errors.Is(err, agentcontext.ErrStale) || len(ops) != 0 {
		t.Fatalf("invalid authorization: error=%v, host messages=%v; want stale and zero messages", err, ops)
	}
}

type localFixture string

func (v localFixture) ReadAgentFixture(_, _, _ string) ([]byte, error) { return []byte(v), nil }

func TestCoreReviewRejectsWithoutAnyWireBytes(t *testing.T) {
	s := coreHostTestSite(t)
	cfg := intake.CoreConfig{Common: "fixture/review"}
	p, err := s.PreviewCore(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyCore(p, true); err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"cancel", "unseen approval", "no grant", "invalid scope", "expired", "route changed"} {
		t.Run(reason, func(t *testing.T) {
			now := time.Date(2031, 1, 1, 0, 0, 0, 0, time.UTC)
			e, err := sampleForm(now).build(now)
			if err != nil {
				t.Fatal(err)
			}
			e.Status, e.Authorization = "approved", "declared"
			records := &cardRecords{e: e}
			const bytes = localFixture("synthetic input")
			r := &roleLab{service: agentcontext.New(records, bytes, nil)}
			r.quote = func(role agentcontext.Role) (routeQuote, error) { return inboxRoute(s, role) }
			ui, host := net.Pipe()
			defer ui.Close()
			received := make(chan int, 1)
			go func() {
				defer host.Close()
				var b [1]byte
				n, _ := host.Read(b[:])
				received <- n
			}()
			r.probe, _ = coreHostChannel(s, ui, r.resolve)
			const w, h = 96, 48
			f := engagementFlow{store: records, record: e, screen: "ev-status", now: func() time.Time { return now },
				display:  &reviewDisplay{size: func() (int, int, error) { return w, h, nil }},
				evidence: &evidenceLab{roles: r, id: strings.Repeat("0", 32), row: core.Evidence{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(bytes)))}}}
			if !f.roleKey("r", w, h) || f.screen != "ev-role-review" {
				t.Fatalf("local review failed: %s %s", f.screen, f.evidence.message)
			}
			if reason != "unseen approval" {
				_, title := f.frame(w, h)
				out := reviewOutput{new(frameFile), f.display}
				if _, err := out.Write([]byte(ansi.SetWindowTitle(title))); err != nil || !f.reviewPresented(w, h) {
					t.Fatalf("review not presented: %v", err)
				}
			}
			switch reason {
			case "cancel":
				f.roleKey("esc", w, h)
				if f.screen != "ev-status" {
					t.Fatal("cancel did not return to evidence")
				}
			case "no grant":
				_, err := r.probe(string(r.role), &agentcontext.Package{Role: r.role})
				if !errors.Is(err, agentcontext.ErrStale) {
					t.Fatal("channel accepted a packet without an active grant", err)
				}
			default:
				switch reason {
				case "invalid scope":
					records.e.Scope.Version = "stale"
				case "expired":
					now = r.plan.Review().Expires
				case "route changed":
					updated, err := s.PreviewCore(intake.CoreConfig{Common: "fixture/other"}, false)
					if err != nil {
						t.Fatal(err)
					}
					if err := s.ApplyCore(updated, true); err != nil {
						t.Fatal(err)
					}
				}
				f.roleKey("y", w, h)
				if reason == "unseen approval" && f.screen != "ev-role-review" ||
					reason != "unseen approval" && (f.screen != "ev-role-result" || strings.Contains(f.evidence.message, "native inbox")) {
					t.Fatalf("unexpected review outcome: %s %s", f.screen, f.evidence.message)
				}
			}
			ui.Close()
			if n := <-received; n != 0 || r.approved != nil {
				t.Fatalf("observed wire bytes=%d or retained approval", n)
			}
			t.Log("delivery channel: 0 bytes, 0 messages")
		})
	}
}

func TestCoreHostCatalogUsesPrivateRequestAndSafeReferences(t *testing.T) {
	for _, tc := range []struct {
		name, reply, errorText string
	}{
		{"enabled IDs", `["fixture/child","fixture/child#u7-effort","fixture/parent"]`, ""},
		{"empty", `[]`, ""},
		{"missing", `null`, "incomplete native model catalog"},
		{"unsafe", `["fixture/model#contains space"]`, "invalid native model reference"},
		{"duplicate", `["fixture/child","fixture/child"]`, "invalid native model reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui, probe := net.Pipe()
			defer ui.Close()
			defer probe.Close()
			_, catalog := coreHostChannel(intake.Site{}, ui, nil)
			requests := make(chan map[string]string, 1)
			go func() {
				defer probe.Close()
				var req map[string]string
				if json.NewDecoder(probe).Decode(&req) != nil {
					requests <- nil
					return
				}
				requests <- req
				_ = json.NewEncoder(probe).Encode(map[string]any{
					"host": "opencode v2.4.3", "request": req["request"], "catalog": json.RawMessage(tc.reply),
				})
			}()
			got, err := catalog()
			req := <-requests
			if len(req) != 2 || req["operation"] != "catalog" || req["request"] == "" {
				t.Fatalf("unexpected catalog wire request: %#v", req)
			}
			if tc.errorText != "" {
				if got != nil || err == nil || err.Error() != tc.errorText {
					t.Fatalf("catalog: got %v, %v; want rejection %q", got, err, tc.errorText)
				}
				return
			}
			var want []string
			if err := json.Unmarshal([]byte(tc.reply), &want); err != nil {
				t.Fatal(err)
			}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("catalog: got %v, %v; want %v", got, err, want)
			}
		})
	}
}
