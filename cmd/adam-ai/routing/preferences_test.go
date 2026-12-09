package routing

import "testing"

func TestPreferencePrecedenceAndUnavailableOverrides(t *testing.T) {
	catalog := []string{"lab/common", "lab/exact#deep"}
	p := Preferences{Common: catalog[0], Overrides: map[string]string{"Enumeration": catalog[1]}}
	for _, phase := range Phases() {
		want := catalog[0]
		if phase == "Enumeration" {
			want = catalog[1]
		}
		got, err := p.Resolve(phase, catalog)
		if err != nil || got != want {
			t.Fatalf("%s: %q %v", phase, got, err)
		}
	}
	if got, err := p.Resolve("Enumeration", catalog[:1]); err == nil || got != "" {
		t.Fatal("silent fallback", got, err)
	}
	if got, err := (Preferences{}).Resolve("Reporting", nil); err != nil || got != "" {
		t.Fatal("explicit inheritance", got, err)
	}
	if err := (Preferences{Overrides: map[string]string{"Cloud": "lab/common"}}).Validate(catalog); err == nil {
		t.Fatal("domain accepted as phase")
	}
	if len(Phases()) != 8 || !Reserved("Exploitation") || !Reserved("Post-Exploitation") || Reserved("Enumeration") {
		t.Fatal("incorrect phase catalog")
	}
}
