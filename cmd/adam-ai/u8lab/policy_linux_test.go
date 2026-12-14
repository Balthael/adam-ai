package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

func TestRejectedBeforeStart(t *testing.T) {
	now := time.Now()
	for _, test := range []string{"changed-provider", "no-provider", "outside", "excluded", "role", "task", "permission", "missing", "cancelled", "denied", "expired", "replayed", "version", "no-tool", "wrong-host", "wrong-distro", "limit", "changed-engagement", "cancelled-context", "arbitrary-argument"} {
		t.Run(test, func(t *testing.T) {
			e := syntheticEngagement(now)
			r := fixedRequest("trial")
			id := checkedIdentity()
			p, err := preview(e, r, id, now)
			if err != nil {
				t.Fatal(err)
			}
			decision := "approve"
			switch test {
			case "changed-provider":
				r.Provider = "Nmap"
			case "no-provider":
				r.Capability = "tls.assessment"
			case "outside":
				e.Scope, _ = core.NewScope([]string{"other.invalid"}, nil)
			case "excluded":
				e.Scope, _ = core.NewScope([]string{target}, []string{target})
			case "role":
				r.Role = "agent"
			case "task":
				r.Task = "other"
			case "permission":
				e.Rules.Prohibited = []string{method}
			case "missing":
				decision = ""
			case "cancelled":
				decision = "cancel"
			case "denied":
				decision = "deny"
			case "version":
				id.Version = "0.0"
			case "no-tool":
				id.Digest = ""
			case "wrong-host":
				id.Host = "another"
			case "wrong-distro":
				id.Distribution = "unknown"
			case "limit":
				r.MaxBytes++
			case "changed-engagement":
				e.Reference = "changed"
			case "arbitrary-argument":
				r.Operation = "--config"
			}
			at := now
			if test == "expired" {
				at = now.Add(time.Hour)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if test == "cancelled-context" {
				cancel()
			}
			if test == "replayed" {
				if err := p.consume(ctx, e, r, id, now, "approve"); err != nil {
					t.Fatal(err)
				}
			}
			starts := 0
			if err := p.consume(ctx, e, r, id, at, decision); err == nil {
				starts++
			}
			if starts != 0 {
				t.Fatal("would have started the native tool")
			}
			t.Log("authority denied; admission count = 0")
		})
	}
}

func TestResolutionIsDeterministicAndSingleUse(t *testing.T) {
	now := time.Now()
	e, r, id := syntheticEngagement(now), fixedRequest("trial"), checkedIdentity()
	p, err := preview(e, r, id, now)
	if err != nil {
		t.Fatal(err)
	}
	q, err := preview(e, r, id, now)
	if err != nil || p.subject != q.subject {
		t.Fatal("unstable resolution", err)
	}
	if err := p.consume(context.Background(), e, r, id, now, "approve"); err != nil {
		t.Fatal(err)
	}
	if err := p.consume(context.Background(), e, r, id, now, "approve"); err == nil || !strings.Contains(err.Error(), "used") {
		t.Fatal(err)
	}
}
