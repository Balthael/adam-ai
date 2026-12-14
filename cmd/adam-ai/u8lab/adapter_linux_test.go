package main

import (
	"context"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

func TestNativeFixtureOnly(t *testing.T) {
	if err := isolated(); err != nil {
		t.Skip("isolated operator laboratory required:", err)
	}
	file, id, err := qualifiedCurl()
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	t.Setenv("ALL_PROXY", "http://127.0.0.1:1")
	t.Setenv("HOME", t.TempDir())
	if err := os.WriteFile(os.Getenv("HOME")+"/.curlrc", []byte("location\noutput = /tmp/unapproved-output\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"success", "redirect", "overflow", "timeout", "partial", "closed", "cancelled", "denied", "reused", "expired", "substituted", "excluded", "role", "arbitrary"} {
		t.Run(mode, func(t *testing.T) {
			var hits atomic.Int32
			f, err := serveFixture(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				switch mode {
				case "redirect":
					http.Redirect(w, r, "http://other.invalid/outside", http.StatusFound)
				case "overflow":
					_, _ = w.Write([]byte(strings.Repeat("x", bodyLimit*2)))
				case "timeout":
					<-r.Context().Done()
				case "partial":
					w.Header().Set("Content-Length", "100")
					_, _ = w.Write([]byte("partial"))
				default:
					fixtureResponse(w, r)
				}
			}))
			if err != nil {
				t.Fatal(err)
			}
			defer f.close()
			now := time.Now()
			e, r := syntheticEngagement(now), fixedRequest("test")
			p, err := preview(e, r, id, now)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "closed" {
				f.close()
			}
			d := "approve"
			switch mode {
			case "denied":
				d = "deny"
			case "expired":
				p.expires = now
			case "reused":
				p.used = true
			case "substituted":
				r.Provider = "another"
			case "excluded":
				e.Scope, _ = core.NewScope([]string{target}, []string{target})
			case "role":
				r.Role = "agent"
			case "arbitrary":
				r.Operation = "--location"
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "cancelled" {
				cancel()
			}
			result, stdout, _, err := f.execute(ctx, p, e, r, d)
			switch mode {
			case "denied", "expired", "reused", "substituted", "excluded", "role", "arbitrary", "cancelled":
				if result.Started || err == nil || hits.Load() != 0 {
					t.Fatalf("rejected: %+v hits=%d err=%v", result, hits.Load(), err)
				}
				t.Log("rejected: process starts=0; service requests=0")
			default:
				want := map[string]string{"success": "complete", "redirect": "redirect-blocked", "overflow": "truncated", "timeout": "incomplete", "partial": "incomplete", "closed": "failed"}[mode]
				if err != nil || !result.Started || result.State != want || result.ExitCode == nil || len(stdout) > bodyLimit || hits.Load() > 1 {
					t.Fatalf("result=%+v hits=%d err=%v", result, hits.Load(), err)
				}
				t.Logf("starts=1 requests=%d state=%s exit=%d", hits.Load(), result.State, *result.ExitCode)
			}
		})
	}
}
