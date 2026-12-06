package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
)

var probeANSI = regexp.MustCompile(`\x1b\[[0-9;:]*[A-Za-z]`)

func probeStore(t *testing.T) (engagementstore.Store, string) {
	t.Helper()
	lab := t.TempDir()
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{lab + "/home", lab + "/workspace"} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	s, err := engagementstore.New(lab, lab+"/home", lab+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, lab
}

func plainRows(f engagementFlow, w, h int) string {
	_, rows, _, _, _ := f.layout(w, h)
	return probeANSI.ReplaceAllString(strings.Join(rows, "\n"), "")
}

func press(f *engagementFlow, k tea.KeyPressMsg, w, h int) { f.key(k, w, h) }
func rk(r rune) tea.KeyPressMsg                            { return tea.KeyPressMsg{Code: r, Text: string(r)} }

// S9: confirmation shows the exact canonical UTC window, the persisted bytes
// carry the same text, a reopened record shows it again, and bounds hold.
func TestProbeS9ZonesFractionsRoundTrip(t *testing.T) {
	now := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name               string
		start, end, ws, we string
		wS, wE, wWS, wWE   string
	}{
		{"half-hour offset and 1ns", "2030-01-01T15:30:00.000000001+05:30", "2030-01-01T15:30:00.5+05:30", "", "",
			"2030-01-01T10:00:00.000000001Z", "2030-01-01T10:00:00.5Z", "2030-01-01T10:00:00.000000001Z", "2030-01-01T10:00:00.5Z"},
		{"negative offset crosses date", "2029-12-31T22:00:00.123-14:00", "2030-01-01T23:59:59.999999999Z", "2030-01-01T12:00:00.123000001Z", "2030-01-01T12:00:00.123000002Z",
			"2030-01-01T12:00:00.123Z", "2030-01-01T23:59:59.999999999Z", "2030-01-01T12:00:00.123000001Z", "2030-01-01T12:00:00.123000002Z"},
		{"comma decimal and trailing zeros", "2030-01-01T10:00:00,250Z", "2030-01-01T10:00:00.5000000000Z", "", "",
			"2030-01-01T10:00:00.25Z", "2030-01-01T10:00:00.5Z", "2030-01-01T10:00:00.25Z", "2030-01-01T10:00:00.5Z"},
		{"plus zero offset", "2030-01-01T10:00:00+00:00", "2030-01-01T10:00:01-00:00", "", "",
			"2030-01-01T10:00:00Z", "2030-01-01T10:00:01Z", "2030-01-01T10:00:00Z", "2030-01-01T10:00:01Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, lab := probeStore(t)
			f := engagementFlow{store: s, now: func() time.Time { return now }}
			f.list()
			press(&f, rk('c'), 96, 48)
			f.form.fields[startField], f.form.fields[endField] = tc.start, tc.end
			f.form.fields[workStartField], f.form.fields[workEndField] = tc.ws, tc.we
			press(&f, rk('r'), 96, 48)
			if f.screen != "review" {
				t.Fatalf("review not reached: %q", f.notice)
			}
			eng := "Engagement: " + tc.wS + " to " + tc.wE
			work := "Work: " + tc.wWS + " to " + tc.wWE
			for _, size := range [][2]int{{96, 48}, {35, 9}} {
				g := f
				all := ""
				for g.scroll = 0; ; g.scroll++ {
					all += probeANSI.ReplaceAllString(g.view(size[0], size[1]), "") + "\n"
					if g.scroll >= g.maxScroll(size[0], size[1]) {
						break
					}
				}
				for _, want := range []string{tc.wS, tc.wE, tc.wWS, tc.wWE} {
					if !strings.Contains(all, want) {
						t.Fatalf("%v: confirmation lacks %s:\n%s", size, want, all)
					}
				}
			}
			review := plainRows(f, 96, 48)
			if !strings.Contains(review, eng) || !strings.Contains(review, work) {
				t.Fatalf("review rows:\n%s", review)
			}
			presentReview(t, &f, 96, 48)
			press(&f, rk('a'), 96, 48)
			if f.screen != "record" {
				t.Fatalf("not saved: %q", f.notice)
			}
			b, err := os.ReadFile(lab + "/home/.local/state/adam-ai/engagements/" + f.record.ID + ".json")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{`"Start":"` + tc.wS + `"`, `"End":"` + tc.wE + `"`, `"Start":"` + tc.wWS + `"`, `"End":"` + tc.wWE + `"`} {
				if !strings.Contains(string(b), want) {
					t.Fatalf("persisted bytes lack %s: %s", want, b)
				}
			}
			press(&f, tea.KeyPressMsg{Code: tea.KeyEscape}, 96, 48)
			press(&f, tea.KeyPressMsg{Code: tea.KeyEnter}, 96, 48)
			press(&f, rk('d'), 96, 48)
			details := plainRows(f, 96, 48)
			if f.screen != "details" || !strings.Contains(details, eng) || !strings.Contains(details, work) {
				t.Fatalf("readback differs (%s):\n%s", f.screen, details)
			}
			got := f.record
			type at struct {
				t    time.Time
				want string
			}
			cases := []at{{got.Window.Start.Add(-time.Nanosecond), "outside_window"}, {got.Window.End, "outside_window"}}
			if got.Rules.Work.Start.After(got.Window.Start) {
				cases = append(cases, at{got.Rules.Work.Start.Add(-time.Nanosecond), "outside_work_window"})
			}
			if got.Rules.Work.End.Before(got.Window.End) {
				cases = append(cases, at{got.Rules.Work.End, "outside_work_window"})
			}
			cases = append(cases, at{got.Rules.Work.Start, "scope_match"}, at{got.Rules.Work.End.Add(-time.Nanosecond), "scope_match"})
			for _, c := range cases {
				d := core.Evaluate(&got, core.Request{EngagementID: got.ID, Target: "app.example", Method: "review"}, c.t)
				if d.Reason != c.want {
					t.Errorf("at %s: got %+v want %s", c.t.Format(time.RFC3339Nano), d, c.want)
				}
			}
		})
	}
}

// S9: unrepresentable precision and missing zones never reach confirmation.
func TestProbeS9RejectsAmbiguousTimes(t *testing.T) {
	now := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	for _, v := range []string{"2030-01-01T10:00:00,1234567891Z", "2030-01-01T10:00:00.0000000001+01:00",
		"2030-01-01T10:00:00.123456789000001Z", "2030-01-01T10:00:00.5", "2030-01-01 10:00:00Z", "2030-01-01T10:00:00.Z"} {
		f := engagementFlow{store: new(testRecords), now: func() time.Time { return now }}
		f.list()
		press(&f, rk('c'), 96, 48)
		f.form.fields[startField] = v
		press(&f, rk('r'), 96, 48)
		if f.screen != "form" || f.notice == "" {
			t.Errorf("%s reached %s", v, f.screen)
		}
	}
}
