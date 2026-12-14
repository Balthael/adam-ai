// This operator laboratory is not importable by an agent or a tool registry.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/native"
)

const (
	target    = "fixture.invalid"
	method    = "get-fixture"
	bodyLimit = 1024
	timeout   = 2 * time.Second
)

type identity struct{ Host, OS, Arch, Distribution, Version, Digest string }

// Version/features were measured for these exact bytes, not inferred from
// PATH or package metadata. A package update requires a new qualification.
func checkedIdentity() identity {
	return identity{"operator-lab", "linux", "amd64", "ubuntu", native.CurlVersion, native.CurlDigest}
}

type request struct {
	ID, Engagement, Task, Requester, Role, Capability, Provider, Target, Method, Operation string
	MaxBytes, TimeoutMillis                                                                int
}

func fixedRequest(id string) request {
	return request{id, "u8-synthetic", "read-fixture", "local-operator", "lab-operator",
		native.FixtureCapability, "curl", target, method, "GET /fixture", bodyLimit, int(timeout.Milliseconds())}
}

func syntheticEngagement(now time.Time) core.Engagement {
	scope, _ := core.NewScope([]string{target}, nil)
	window := core.Window{Start: now.Add(-time.Second), End: now.Add(10 * time.Minute)}
	return core.Engagement{ID: "u8-synthetic", Name: "U8 fixture", Client: "Synthetic", Objectives: "Read one fixed fixture",
		Authorization: "declared", Reference: "synthetic-laboratory-only", Status: "approved", Window: window, Scope: scope,
		Rules:   core.Rules{Allowed: []string{method}, Prohibited: []string{}, Restrictions: []string{}, Limits: []string{}, Approvals: []string{}, Work: window},
		Created: now, Updated: now}
}

func resolve(e core.Engagement, r request, provider identity, now time.Time) (string, error) {
	if r.Capability != native.FixtureCapability || r.Provider != "curl" {
		return "", errors.New("no implemented provider for the requested capability and provider")
	}
	if provider.Digest == "" {
		return "", errors.New("curl unavailable or not verified")
	}
	if provider != checkedIdentity() {
		return "", errors.New("incompatible platform or unqualified curl executable")
	}
	scope := core.Evaluate(&e, core.Request{EngagementID: r.Engagement, Target: r.Target, Method: r.Method}, now)
	if scope.Result != "in_scope_only" {
		return "", fmt.Errorf("scope: %s", scope.Reason)
	}
	if !core.ValidID(r.ID) || r != fixedRequest(r.ID) {
		return "", errors.New("request outside the fixture permission policy")
	}
	s := core.FixtureReviewSubject(e, struct {
		Request  request
		Provider identity
	}{r, provider})
	if s == "" {
		return "", errors.New("unverifiable request")
	}
	return s, nil
}

// A private review belongs to the single operator loop. No serialized token,
// cross-process authority or retry queue exists.
type review struct {
	decisionAt      time.Time
	decisionRecord  string
	subject         string
	opened, expires time.Time
	used            bool
}

func preview(e core.Engagement, r request, id identity, now time.Time) (*review, error) {
	s, err := resolve(e, r, id, now)
	if err != nil {
		return nil, err
	}
	return &review{subject: s, opened: now, expires: now.Add(time.Minute)}, nil
}

func (p *review) consume(ctx context.Context, e core.Engagement, r request, id identity, now time.Time, decision string) error {
	if p == nil || p.used {
		return errors.New("absent or used review")
	}
	p.used = true
	if decision != "approve" || ctx.Err() != nil || now.Before(p.opened) || !now.Before(p.expires) {
		return errors.New("approval absent, cancelled, denied or expired")
	}
	s, err := resolve(e, r, id, now)
	if err != nil {
		return err
	}
	if s != p.subject {
		return errors.New("material change since preview")
	}
	return nil
}
