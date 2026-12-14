package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
)

// S3: operator prompt accepts only the exact single-request token.
func TestProbeAskTokenGate(t *testing.T) {
	r := fixedRequest("r-abc")
	tok := "APROBAR " + r.ID
	cases := []struct{ name, input, want string }{
		{"exact", tok + "\n", "approve"},
		{"surrounding-space", "  " + tok + " \n", "cancel"},
		{"other-request", "APROBAR r-zzz\n", "cancel"},
		{"lowercase", strings.ToLower(tok) + "\n", "cancel"},
		{"details-then-approve", "DETALLES\n" + tok + "\n", "approve"},
		{"eof-no-newline", tok, "cancel"},
		{"empty", "\n", "cancel"},
		{"overlong", strings.Repeat("A", 300) + "\n", "cancel"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rd, wr, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stdin
			os.Stdin = rd
			defer func() { os.Stdin = old; rd.Close() }()
			_, _ = wr.WriteString(c.input)
			wr.Close()
			p := &review{subject: "s", opened: time.Now(), expires: time.Now().Add(5 * time.Second)}
			if got := ask(context.Background(), p, r, checkedIdentity()); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
	for _, c := range []struct{ name, want string }{{"cancelled-ctx", "cancel"}, {"expired", "expired"}} {
		t.Run(c.name, func(t *testing.T) {
			rd, wr, _ := os.Pipe()
			defer wr.Close()
			old := os.Stdin
			os.Stdin = rd
			defer func() { os.Stdin = old }()
			ctx, cancel := context.WithCancel(context.Background())
			exp := time.Now().Add(5 * time.Second)
			if c.name == "cancelled-ctx" {
				cancel()
			} else {
				defer cancel()
				exp = time.Now().Add(50 * time.Millisecond)
			}
			p := &review{subject: "s", opened: time.Now(), expires: exp}
			if got := ask(ctx, p, r, checkedIdentity()); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

// S1/S3: approval is bound to the concrete request and to the full engagement.
func TestProbeBindingAndBarriers(t *testing.T) {
	now := time.Now()
	id := checkedIdentity()
	t.Run("other-request-id", func(t *testing.T) {
		e := syntheticEngagement(now)
		p, err := preview(e, fixedRequest("r-one"), id, now)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.consume(context.Background(), e, fixedRequest("r-two"), id, now, "approve"); err == nil {
			t.Fatal("approval transferred to another request")
		}
	})
	t.Run("consistent-retarget", func(t *testing.T) {
		e := syntheticEngagement(now)
		e.Scope, _ = core.NewScope([]string{"other.invalid"}, nil)
		r := fixedRequest("r-one")
		r.Target = "other.invalid"
		if _, err := preview(e, r, id, now); err == nil {
			t.Fatal("in-scope but non-fixture target accepted")
		}
	})
	for _, name := range []string{"pending-approvals", "restriction", "draft", "no-authorization"} {
		t.Run(name, func(t *testing.T) {
			e := syntheticEngagement(now)
			switch name {
			case "pending-approvals":
				e.Rules.Approvals = []string{"client sign-off"}
			case "restriction":
				e.Rules.Restrictions = []string{"business hours"}
			case "draft":
				e.Status = "draft"
			case "no-authorization":
				e.Authorization, e.Reference = "absent", ""
			}
			if _, err := preview(e, fixedRequest("r-one"), id, now); err == nil {
				t.Fatal("previewed despite engagement gate")
			}
		})
	}
	t.Run("invalid-id", func(t *testing.T) {
		if _, err := preview(syntheticEngagement(now), fixedRequest("R-UPPER"), id, now); err == nil {
			t.Fatal("invalid request id accepted")
		}
	})
	t.Run("window-closed-before-consume", func(t *testing.T) {
		e := syntheticEngagement(now)
		p, err := preview(e, fixedRequest("r-one"), id, now)
		if err != nil {
			t.Fatal(err)
		}
		p.expires = now.Add(time.Hour)
		if err := p.consume(context.Background(), e, fixedRequest("r-one"), id, now.Add(11*time.Minute), "approve"); err == nil {
			t.Fatal("executed outside engagement window")
		}
	})
	t.Run("failed-consume-burns-review", func(t *testing.T) {
		e := syntheticEngagement(now)
		p, _ := preview(e, fixedRequest("r-one"), id, now)
		_ = p.consume(context.Background(), e, fixedRequest("r-one"), id, now, "deny")
		if err := p.consume(context.Background(), e, fixedRequest("r-one"), id, now, "approve"); err == nil {
			t.Fatal("review usable after a denial")
		}
	})
}

// Output bound boundary.
func TestProbeLimitedBoundary(t *testing.T) {
	stopped := 0
	b := &limited{stop: func() { stopped++ }}
	b.Write([]byte(strings.Repeat("x", bodyLimit)))
	if b.overflow || stopped != 0 || b.Len() != bodyLimit {
		t.Fatal("exact limit flagged")
	}
	b.Write([]byte("y"))
	if !b.overflow || stopped != 1 || b.Len() != bodyLimit {
		t.Fatal("overflow not bounded")
	}
}

// S2/S4/S5: decoy in PATH is never used; mid-run cancellation is recorded, not retried.
func TestProbeDecoyAndMidRunCancel(t *testing.T) {
	if err := isolated(); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	os.WriteFile(filepath.Join(dir, "curl"), []byte("#!/bin/sh\n: > "+marker+"\n"), 0700)
	t.Setenv("PATH", dir)
	file, id, err := qualifiedCurl()
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	entered := make(chan struct{}, 1)
	f, err := serveFixture(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-r.Context().Done()
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer f.close()
	now := time.Now()
	e, r := syntheticEngagement(now), fixedRequest("r-mid")
	p, err := preview(e, r, id, now)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	observed := make(chan bool, 1)
	go func() {
		select {
		case <-entered:
			observed <- true
		case <-time.After(timeout):
			observed <- false
		}
		cancel()
	}()
	c, out, diag, err := f.execute(ctx, p, e, r, "approve")
	if hit := <-observed; err != nil || !c.Started || c.State != "incomplete" || !hit {
		t.Fatalf("%+v hit=%t err=%v", c, hit, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("decoy from PATH executed")
	}
	base := t.TempDir()
	os.Chmod(base, 0700)
	work, home := base+"/workspace", base+"/home"
	os.Mkdir(work, 0700)
	os.Mkdir(home, 0700)
	s, err := evidencestore.New(base, home, work, home+"/.local/share")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := saveCapture(s, work, &c, out, diag)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	b, _ := os.ReadFile(rec.ManagedPath)
	json.Unmarshal(b, &got)
	if got["State"] != "incomplete" || got["Started"] != true || rec.EngagementID != "u8-synthetic" {
		t.Fatalf("receipt %s", b)
	}
	t.Logf("mid-run cancel: state=%s exit=%v receipt=%s engagement=%s", c.State, *c.ExitCode, rec.ID, rec.EngagementID)
	if p.consume(context.Background(), e, r, id, time.Now(), "approve") == nil {
		t.Fatal("retry possible")
	}
}
