package intake

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

const autoinvokeLine = "  opencode/autoinvoke: false\n"

// staticSites are the resources whose installed text never depends on the
// operator's models or paths.
func staticSites(t *testing.T, mode string) (Site, []Site) {
	t.Helper()
	lab := labSite(t)
	s, err := NewUserSite(lab.home, "", "")
	want := 19 // Seven documentary skills, ten web skills, the scan tools and the HTTP shortcut.
	if mode == "project" {
		s, err = NewProjectSite(lab.workspace, lab.home, "")
		want += 4 // The document plugin.
	}
	if err != nil {
		t.Fatal(err)
	}
	all, err := s.coreSites(CoreConfig{})
	if err != nil {
		t.Fatal(err)
	}
	var static []Site
	for _, x := range all {
		if x.resource.agent.ID == "" && !x.resource.localConfig {
			static = append(static, x)
		}
	}
	if len(static) != want {
		t.Fatalf("%s: %d static resources, expected %d", mode, len(static), want)
	}
	return s, static
}

func TestReleasedTextsAreListed(t *testing.T) {
	_, static := staticSites(t, "project") // Project files are the embedded text.
	for _, x := range static {
		if !slices.Contains(releasedTexts[x.resource.id], managedownership.Hash([]byte(x.resource.body))) {
			t.Errorf("%s changed: append its new hash to releasedTexts and keep the old ones", x.resource.id)
		}
	}
	// Published from v0.1.0-preview to v0.1.5-preview, and unknown to every
	// v0.1.6 preview up to .5.
	for id, hash := range map[string]string{
		"adam-document-tui":      "797fe09c8ef401c15a789753fc7b2448e0f0dcc4d0a2e931b9a1058eb1b2b7b3",
		"adam-document-operator": "b88af7300d9ef05feaf9ef405f6c2483f8c57220289ebf10277b0cffed5e9c97",
	} {
		if !slices.Contains(releasedTexts[id], hash) {
			t.Errorf("%s: a published text is no longer recognized", id)
		}
	}
}

const earlierText = "\nEarlier text.\n"

// earlierSites lists, as the only known release of each resource, its text
// before a change. The files differ between modes; the listed hash does not.
func earlierSites(t *testing.T, mode string) (Site, []Site) {
	t.Helper()
	_, embedded := staticSites(t, "project")
	current := releasedTexts
	t.Cleanup(func() { releasedTexts = current })
	releasedTexts = map[string][]string{}
	for _, x := range embedded {
		releasedTexts[x.resource.id] = []string{managedownership.Hash([]byte(x.resource.body + earlierText))}
	}
	return staticSites(t, mode)
}

func installText(t *testing.T, x Site, text string) {
	t.Helper()
	x.resource.body = text
	if err := x.install(preview(t, x, false)); err != nil {
		t.Fatal(err)
	}
}

// A text that changed after a release must still be recognized, or the update
// and the withdrawal stop on a file Adam itself installed.
func TestEarlierTextsUpgradeAndWithdraw(t *testing.T) {
	for _, mode := range []string{"user", "project"} {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/remove=%v", mode, remove), func(t *testing.T) {
				s, static := earlierSites(t, mode)
				for _, x := range static {
					installText(t, x, x.resource.body+earlierText)
				}
				p := corePreview(t, s, CoreConfig{}, remove)
				if updated, added, current := p.Files(); !remove && (len(updated) != len(static) || len(added)+current != len(p.resources)-len(static) || !slices.Contains(updated, "Web Recon")) {
					t.Errorf("updated %v, new %v, current %d", updated, added, current)
				}
				coreApply(t, s, p)
				if updated, added, current := corePreview(t, s, CoreConfig{}, false).Files(); !remove && (len(updated)+len(added) != 0 || current != len(p.resources)) {
					t.Errorf("after the update: %v, %v, %d", updated, added, current)
				}
				for _, x := range static {
					if remove {
						assertAbsent(t, x.target())
						assertAbsent(t, x.receipt())
						continue
					}
					if b, err := os.ReadFile(x.target()); err != nil || string(b) != x.resource.body {
						t.Errorf("%s was not upgraded: %v", x.resource.id, err)
					}
				}
				if remove {
					return
				}
				if p := corePreview(t, s, CoreConfig{}, false); !p.Verified || p.Changes() {
					t.Error("the upgrade did not settle")
				}
			})
		}
	}
}

// Recognizing an earlier text never extends to a file the operator edited, nor
// to the other mode's text, even with a receipt that matches it.
func TestUnlistedTextsArePreserved(t *testing.T) {
	const skill = "adam-web-recon"
	for _, tt := range []struct {
		mode, id string
		edited   bool
	}{
		{"user", skill, true}, {"user", httpReviewID, true}, {"project", skill, true}, {"project", documentTUIID, true},
		{"user", skill, false}, {"project", skill, false},
	} {
		t.Run(fmt.Sprintf("%s/%s/edited=%v", tt.mode, tt.id, tt.edited), func(t *testing.T) {
			s, static := earlierSites(t, tt.mode)
			i := slices.IndexFunc(static, func(x Site) bool { return x.resource.id == tt.id })
			x := static[i]
			want := x.resource.body + earlierText
			if tt.edited {
				installText(t, x, want)
				want += "\nOperator edit\n"
				write(t, x.target(), want)
			} else {
				if tt.mode == "user" {
					want = strings.Replace(want, autoinvokeLine, "", 1)
				} else {
					want = strings.Replace(want, "\nmetadata:\n", "\nmetadata:\n"+autoinvokeLine, 1)
				}
				if want == x.resource.body+earlierText {
					t.Fatal("both modes write the same text")
				}
				installText(t, x, want)
			}
			for _, remove := range []bool{false, true} {
				part, err := x.previewCorePart(remove, "")
				if err != nil || !strings.Contains(part.Conflict, "unrecognized ownership record") {
					t.Errorf("remove=%v: unexpected plan: %q, %v", remove, part.Conflict, err)
				}
				p := corePreview(t, s, CoreConfig{}, remove)
				if p.Conflict == "" || s.ApplyCore(p, true) == nil {
					t.Errorf("remove=%v: accepted a text this installation never wrote", remove)
				}
			}
			if b, err := os.ReadFile(x.target()); err != nil || string(b) != want {
				t.Error("the file changed", err)
			}
		})
	}
}
