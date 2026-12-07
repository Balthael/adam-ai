package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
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
		m.setup.review = func(remove bool) (setupPlan, error) {
			cwd, e := os.Getwd()
			if e != nil {
				return setupPlan{}, e
			}
			s, e := intake.NewSite(lab, os.Getenv("HOME"), cwd, os.Getenv("XDG_STATE_HOME"))
			if e != nil {
				return setupPlan{}, e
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
