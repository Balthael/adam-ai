// Package core describes engagements and evaluates declarations offline.
// It has no host adapter, persistence, system clock, or execution interface.
package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

type Target struct{ Kind, Value string }
type Scope struct {
	Version          string
	Include, Exclude []Target
}

var label = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
var tld = regexp.MustCompile(`^[a-z]{2,63}$`)

func ParseTarget(raw string) (Target, error) {
	if len(raw) > 253 || raw == "" {
		return Target{}, errors.New("expected one IP, network or exact domain")
	}
	if strings.ContainsRune(raw, '*') {
		return Target{}, errors.New("wildcards are not supported; enter an exact domain")
	}
	if p, err := netip.ParsePrefix(raw); err == nil {
		if p != p.Masked() || p.Addr().Is4In6() {
			return Target{}, errors.New("use a canonical network without host bits or mapped addresses")
		}
		return Target{"cidr", p.String()}, nil
	}
	if ip, err := netip.ParseAddr(raw); err == nil {
		if ip.Zone() != "" || ip.Is4In6() {
			return Target{}, errors.New("scoped or mapped addresses are not supported")
		}
		return Target{"ip", ip.String()}, nil
	}
	for _, r := range raw {
		if r > 127 {
			return Target{}, errors.New("only ASCII domains are supported")
		}
	}
	name := strings.ToLower(raw)
	parts := strings.Split(name, ".")
	if len(parts) < 2 || !tld.MatchString(parts[len(parts)-1]) {
		return Target{}, errors.New("expected one exact domain, IP or canonical CIDR; patterns and ranges are not supported")
	}
	for _, part := range parts {
		if !label.MatchString(part) {
			return Target{}, errors.New("invalid domain label")
		}
	}
	return Target{"domain", name}, nil
}

func NewScope(include, exclude []string) (Scope, error) {
	s := Scope{Include: []Target{}, Exclude: []Target{}}
	if len(include) == 0 || len(include) > 64 || len(exclude) > 64 {
		return Scope{}, errors.New("provide 1–64 inclusions and at most 64 exclusions")
	}
	parse := func(entries []string, dst *[]Target) error {
		for _, entry := range entries {
			target, err := ParseTarget(entry)
			if err != nil {
				return err
			}
			if slices.Contains(*dst, target) {
				return errors.New("duplicate scope entry")
			}
			*dst = append(*dst, target)
		}
		slices.SortFunc(*dst, func(a, b Target) int { return strings.Compare(a.Value, b.Value) })
		return nil
	}
	if err := parse(include, &s.Include); err != nil {
		return Scope{}, err
	}
	if err := parse(exclude, &s.Exclude); err != nil {
		return Scope{}, err
	}
	s.Version = s.identity()
	return s, nil
}

func (s Scope) identity() string {
	h := sha256.New()
	for i, entries := range [][]Target{s.Include, s.Exclude} {
		for _, t := range entries {
			fmt.Fprintf(h, "%d:%s:%s\n", i, t.Kind, t.Value)
		}
	}
	return "v1:" + hex.EncodeToString(h.Sum(nil))
}

func (s Scope) valid() bool {
	if len(s.Include) == 0 || s.Exclude == nil || len(s.Include) > 64 || len(s.Exclude) > 64 {
		return false
	}
	for _, entries := range [][]Target{s.Include, s.Exclude} {
		for i, t := range entries {
			p, err := ParseTarget(t.Value)
			if err != nil || p != t || i > 0 && entries[i-1].Value >= t.Value {
				return false
			}
		}
	}
	return s.Version == s.identity()
}

func matches(entries []Target, t Target) bool {
	for _, entry := range entries {
		if entry == t {
			return true
		}
		if entry.Kind == "cidr" && t.Kind == "ip" && netip.MustParsePrefix(entry.Value).Contains(netip.MustParseAddr(t.Value)) {
			return true
		}
	}
	return false
}
