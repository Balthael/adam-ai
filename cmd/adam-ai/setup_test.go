package main

import (
	"errors"
	"strings"
	"testing"
)

// A conflict or an empty plan must never reach confirmation, even if keys
// arrive twice. An application failure must not render the success screen.
func TestSetupApprovalIsBoundToOneConfirmation(t *testing.T) {
	m := menu{width: 80, height: 24}
	var calls int
	fail := false
	m.setup.review = func(bool) (setupPlan, error) {
		return setupPlan{apply: func() error {
			calls++
			if fail {
				return errors.New("plan changed")
			}
			return nil
		}}, nil
	}
	press := func(keys ...string) {
		for _, k := range keys {
			m.input(k)
		}
	}
	press("1", "select", "select", "y", "select", "back")
	if calls != 0 {
		t.Fatal("approved before confirmation or on back")
	}
	press("1", "select", "select", "select", "y", "y")
	if calls != 1 || m.setup.lines[0] != "Installation complete" {
		t.Fatal(calls, m.setup.lines)
	}
	fail = true
	press("back", "1", "select", "select", "select", "y")
	if calls != 2 || m.setup.lines[0] != "Not completed" {
		t.Fatal(calls, m.setup.lines)
	}
	for _, plan := range []setupPlan{
		{lines: []string{"No owned resources to remove."}},
		{conflict: "foreign", apply: func() error { calls++; return nil }},
	} {
		m.setup.review = func(bool) (setupPlan, error) { return plan, nil }
		press("back", "6", "r", "select", "y")
		if calls != 2 || strings.Contains(strings.Join(m.setup.lines, "\n"), "review confirmation") {
			t.Fatal("empty or conflicting plan offered approval", m.setup.lines)
		}
	}
}
