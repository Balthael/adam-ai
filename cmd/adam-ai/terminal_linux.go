package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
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
	m := menu{observed: o, width: 80, height: 24}
	env := []string{} // Non-nil even if no color hints are set: do not inherit the full environment.
	for _, name := range []string{"TERM", "COLORTERM", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "TERM_PROGRAM"} {
		if value, set := os.LookupEnv(name); set {
			env = append(env, name+"="+value)
		}
	}
	_, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out), tea.WithEnvironment(env),
		tea.WithColorProfile(colorprofile.Env(env)), tea.WithContext(ctx), tea.WithoutSignalHandler()).Run()
	if ctx.Err() != nil && errors.Is(err, tea.ErrProgramKilled) {
		return true, nil
	}
	return true, err
}
