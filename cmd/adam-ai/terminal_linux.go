package main

import (
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/agentcontext"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/routing"
)

// Only the no-argument branch may run a Tea program. Never reopen /dev/tty
// when either descriptor belongs to a pipe or redirection.
func interactive(in *os.File, output io.Writer, o observation) (bool, error) {
	out, ok := output.(*os.File)
	if !ok || !term.IsTerminal(out.Fd()) || !term.IsTerminal(in.Fd()) {
		return false, nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTSTP)
	defer stop()
	m := menu{observed: o} // Size is unknown until Bubble Tea reports the terminal dimensions.
	if lab := os.Getenv("ADAM_AI_LAB"); lab != "" {
		if os.Getenv("ADAM_AI_U4_LAB") == "1" {
			cwd, err := os.Getwd()
			if err != nil {
				return true, err
			}
			store, err := engagementstore.New(lab, os.Getenv("HOME"), cwd, os.Getenv("XDG_STATE_HOME"))
			if err != nil {
				return true, err
			}
			m.eng = engagementFlow{store: store, now: time.Now}
			if os.Getenv("ADAM_AI_U5_LAB") == "1" {
				m.eng.cards = new(cardLab)
			}
			if os.Getenv("ADAM_AI_U6_LAB") == "1" {
				m.eng.evidence, err = openEvidenceLab(lab, os.Getenv("HOME"), cwd, os.Getenv("XDG_DATA_HOME"))
				if err != nil {
					return true, err
				}
			}
			m.eng.display = &reviewDisplay{size: func() (int, int, error) { return term.GetSize(out.Fd()) }}
			output = reviewOutput{out, m.eng.display}
		}
		planFor := func(id, model string, remove bool) (setupPlan, error) {
			cwd, e := os.Getwd()
			if e != nil {
				return setupPlan{}, e
			}
			s, e := intake.NewSite(lab, os.Getenv("HOME"), cwd, os.Getenv("XDG_STATE_HOME"))
			if e != nil {
				return setupPlan{}, e
			}
			if id != "" {
				s, e = s.ForResource(id, model)
				if e != nil {
					return setupPlan{}, e
				}
			}
			p, e := s.Preview(remove)
			if e != nil {
				return setupPlan{}, e
			}
			info := p.Overview()
			view := setupPlan{lines: p.Lines(), inspection: p.Inspection(), workspace: info.Workspace,
				present: info.Present, managed: info.Managed, verified: info.Verified, conflict: p.Conflict}
			if p.Changes() {
				view.apply = func() error { return s.Apply(p, true) }
			}
			return view, nil
		}
		m.setup.review = func(remove bool) (setupPlan, error) { return planFor("", "", remove) }
		if m.eng.evidence != nil && os.Getenv("ADAM_AI_U7_LAB") == "1" {
			cwd, err := os.Getwd()
			if err != nil {
				return true, err
			}
			s, err := intake.NewSite(lab, os.Getenv("HOME"), cwd, os.Getenv("XDG_STATE_HOME"))
			if err != nil {
				return true, err
			}
			a := m.eng.evidence
			st, ok := a.store.(*evidencestore.Store)
			if !ok {
				return true, errors.New("unexpected evidence store in U7 laboratory")
			}
			r := &roleLab{service: agentcontext.New(m.eng.store, st, a.memory)}
			r.quote = func(role agentcontext.Role) (routeQuote, error) { return inboxRoute(s, role) }
			probe, catalog := offlineRoutedHost(s, r.resolve)
			r.probe = probe
			a.roles = r
			m.setup.agents = coreSetup(s, cwd, probe, catalog)
		}
	} else {
		m.setup.agents = ecosystemSetup(os.Getwd, os.Getenv("HOME"), os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME"))
	}
	env := []string{} // Non-nil even if no color hints are set: do not inherit the full environment.
	for _, name := range []string{"TERM", "COLORTERM", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "TERM_PROGRAM"} {
		if value, set := os.LookupEnv(name); set {
			env = append(env, name+"="+value)
		}
	}
	_, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(output), tea.WithEnvironment(env),
		tea.WithColorProfile(colorprofile.Env(env)), tea.WithContext(ctx), tea.WithoutSignalHandler()).Run()
	if ctx.Err() != nil && errors.Is(err, tea.ErrProgramKilled) {
		return true, nil
	}
	return true, err
}

// This is an offline inbox check, not a general phase dispatcher.
func inboxRoute(s intake.Site, role agentcontext.Role) (routeQuote, error) {
	var phase string
	switch role {
	case agentcontext.Analyst:
		phase = "Vulnerability Analysis"
	case agentcontext.Reviewer:
		phase = "Validation & Review"
	default:
		return routeQuote{}, errors.New("unsupported inbox role")
	}
	cfg, err := s.ReadCoreConfig()
	if err != nil {
		return routeQuote{}, err
	}
	p, err := s.PreviewCore(cfg, false)
	if err != nil || p.Conflict != "" || !p.Verified {
		return routeQuote{}, errors.New("Core ownership or dependency check failed")
	}
	ref := (routing.Preferences{Common: cfg.Common, Overrides: cfg.Overrides}).Preferred(phase)
	return routeQuote{role: role, phase: phase, ref: ref}, nil
}

func coreSetup(site intake.Site, cwd string, probe hostCheck, catalog func() ([]string, error)) *agentSetup {
	memory := "isolated Engram unavailable"
	memoryReady := func() bool {
		st, err := os.Lstat("/engram")
		return err == nil && st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0
	}
	if memoryReady() {
		memory = "existing isolated Engram; references only"
	}
	a := &agentSetup{workspace: cwd, memory: memory, probe: probe, catalog: catalog}
	a.read = func() (routing.Preferences, error) {
		cfg, err := site.ReadCoreConfig()
		return routing.Preferences{Common: cfg.Common, Overrides: cfg.Overrides}, err
	}
	ready := func(cfg routing.Preferences) error {
		if !memoryReady() {
			return errors.New("required lab dependency unavailable: isolated Engram executable")
		}
		if catalog == nil || probe == nil {
			return errors.New("required lab dependency unavailable: verified OpenCode host")
		}
		live, err := catalog()
		if err != nil {
			return err
		}
		if len(live) == 0 {
			return errors.New("no enabled models in the verified host catalog; installation was not approved")
		}
		return cfg.Validate(live)
	}
	a.review = coreReview(site, ready, nil)
	return a
}

// Both destinations use the same single-use plan adapter and U7 transaction.
func coreReview(site intake.Site, ready func(routing.Preferences) error, references func() intake.DocumentReferencePolicy) func(routing.Preferences, bool) (setupPlan, error) {
	return func(cfg routing.Preferences, remove bool) (setupPlan, error) {
		cfg.Overrides = maps.Clone(cfg.Overrides)
		if !remove {
			if err := ready(cfg); err != nil {
				return setupPlan{}, err
			}
		}
		input := intake.CoreConfig{Common: cfg.Common, Overrides: cfg.Overrides}
		if references != nil && !remove {
			input.References = references()
		}
		p, err := site.PreviewCore(input, remove)
		if err != nil {
			return setupPlan{}, err
		}
		v := setupPlan{kind: "core", lines: p.Lines, migrations: p.Migrations, workspace: p.Workspace, conflict: p.Conflict, present: p.Present, managed: p.Managed, verified: p.Verified}
		v.updated, v.added, v.current = p.Files()
		if p.Changes() {
			v.apply = func() error {
				if !remove {
					if err := ready(cfg); err != nil {
						return err
					}
				}
				return site.ApplyCore(p, true)
			}
		}
		return v, nil
	}
}
