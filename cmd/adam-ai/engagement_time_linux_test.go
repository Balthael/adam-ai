package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
)

func TestReviewedTimesSurvivePersistence(t *testing.T) {
	now := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	f := sampleForm(now)
	f.fields[startField] = "2030-01-01T12:00:00.123456789+02:00"
	f.fields[endField] = "2030-01-01T12:00:00.987654321+02:00"
	e, err := f.build(now)
	if err != nil {
		t.Fatal(err)
	}
	lab := t.TempDir()
	for _, p := range []string{lab + "/home", lab + "/workspace"} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(lab, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := engagementstore.New(lab, lab+"/home", lab+"/workspace", "")
	if err != nil {
		t.Fatal(err)
	}
	flow := engagementFlow{screen: "review", record: e}
	_, rows, _, _ := flow.content()
	want := "2030-01-01T10:00:00.123456789Z to 2030-01-01T10:00:00.987654321Z"
	for _, prefix := range []string{"Engagement: ", "Work: "} {
		if !strings.Contains(strings.Join(rows, "\n"), prefix+want) {
			t.Fatalf("confirmation omitted exact %swindow: %v", prefix, rows)
		}
	}
	e.Status, e.Authorization = "approved", "declared"
	if err = s.Create(e); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(e.ID)
	if err != nil || got.Window != e.Window || got.Rules.Work != e.Rules.Work {
		t.Fatalf("stored windows differ: %+v, %v", got, err)
	}
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{e.Window.Start.Add(-time.Nanosecond), "denied"}, {e.Window.Start, "in_scope_only"},
		{e.Window.End.Add(-time.Nanosecond), "in_scope_only"}, {e.Window.End, "denied"},
	} {
		d := core.Evaluate(&got, core.Request{EngagementID: e.ID, Target: "app.example", Method: "review"}, tc.at)
		if d.Result != tc.want {
			t.Errorf("at %s: %+v", tc.at, d)
		}
	}
}

func TestUnrepresentableFractionDoesNotWidenWindow(t *testing.T) {
	now := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	f := sampleForm(now)
	f.fields[startField] = "2030-01-01T10:00:00.1234567891Z"
	if _, err := f.build(now); err == nil {
		t.Fatal("lost fractional precision before review")
	}
}
