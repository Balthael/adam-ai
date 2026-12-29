package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

func privateMkdir(parent *os.File, name string) error {
	return unix.Mkdirat(int(parent.Fd()), name, 0700)
}

// The native host supplies the project cwd on explicit connection. Adam only
// resolves the same sandbox argv as project setup, then execs it in place.
// This path cannot provision packages or change host configuration.
func runUserMCP(id string, stderr io.Writer) int {
	i := slices.Index(mcpIDs, id)
	if i < 0 || i == burpMCP { // Burp is a remote registration, not a process.
		fmt.Fprintln(stderr, "Unknown user MCP integration.")
		return 2
	}
	source, e := os.Readlink("/proc/self/cwd")
	home, he := os.UserHomeDir()
	if e == nil {
		e = he
	}
	if e == nil {
		e = startUserMCP(i, source, home, os.Getenv("XDG_DATA_HOME"), os.Getenv("XDG_STATE_HOME"), unix.Exec)
	}
	if e != nil {
		fmt.Fprintln(stderr, "User MCP not started:", e)
		if errors.Is(e, projectpaths.ErrUnsafe) {
			fmt.Fprintln(stderr, "Check the project before connecting: adam-ai --check-mcp-workspace")
		}
		return 1
	}
	return 0
}

func startUserMCP(i int, source, home, data, state string, launch func(string, []string, []string) error) error {
	if i == interactshMCP {
		return startInteractsh(home, data, launch)
	}
	r, e := projectpaths.OpenPersonal(source, home, data, state)
	if e != nil {
		return e
	}
	defer r.Close()
	packages, e := projectpaths.UserMCP(home, data, true)
	if e != nil {
		return e
	}
	defer packages.Close()
	pkg, e := packages.Open(nil)
	if e != nil {
		return e
	}
	defer pkg.Close()
	if !installedBundle(fmt.Sprintf("/proc/self/fd/%d", pkg.Fd()), i) {
		return errors.New("missing verified user package; review the global installation plan")
	}
	base, e := r.Data("mcp-v013")
	if e != nil {
		return e
	}
	defer base.Close()
	entry := isolatedMCP(i, source, packages.Path(), base.Path(), r.Key())
	if i == 0 {
		entry.Command[slices.Index(entry.Command, projectMemoryTools)] = userMemoryTools
	}
	if i == playwrightMCP {
		// Unlike the project registration, this browser has network and a window.
		proxy, _, e := readBrowserProxy(fmt.Sprintf("/proc/self/fd/%d", pkg.Fd()))
		if e != nil {
			return e
		}
		if proxy != "" && !proxyListens(proxy) {
			fmt.Fprintf(os.Stderr, "Adam browser: nothing listens on %s. Open Burp: until then no page will load.\n", proxy)
		}
		desktop := desktopArguments(home)
		if desktop == nil {
			fmt.Fprintln(os.Stderr, "Adam browser: no local desktop session found; running without a window.")
		}
		entry.Command = browserCommand(filepath.Join(packages.Path(), bundleNames[i]), desktop, proxy)
	}
	if i != 2 {
		part := []string{"memory", "index"}[i]
		tree, e := r.Data("mcp-v013", part)
		if e != nil {
			return e
		}
		defer tree.Close()
		dir, e := tree.Open(privateMkdir)
		if e != nil {
			return e
		}
		defer dir.Close()
		if i == 1 {
			if e := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); e != nil {
				return errors.New("project index is busy")
			}
			args := slices.Clone(entry.Command[1:slices.Index(entry.Command, "serve")])
			action := "sync"
			if _, e := os.Lstat(filepath.Join(tree.Path(), "codegraph.db")); os.IsNotExist(e) {
				action = "init"
				args = append(args, action, "-y")
			} else if e != nil {
				return e
			} else {
				args = append(args, action)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, entry.Command[0], append(args, "/work")...)
			cmd.Env = []string{}
			cmd.WaitDelay = time.Second
			if e := cmd.Run(); e != nil {
				return fmt.Errorf("private CodeGraph indexing: %w", e)
			}
		}
		if i == 0 {
			registerMemory(entry.Command, "adam-"+r.Key())
		}
		if e := tree.Check(); e != nil {
			return e
		}
	}
	if e := r.Check(); e != nil {
		return e
	}
	if e := packages.Check(); e != nil {
		return e
	}
	return launch(entry.Command[0], entry.Command, []string{})
}

// registerMemory makes a folder known to its own memory. Until then Engram
// answers every read of a new folder with an error. It runs in the server's
// sandbox and changes nothing in a memory that already has the folder. On a
// failure the server still starts, and its first save registers the folder.
func registerMemory(command []string, project string) {
	folder, err := json.Marshal(map[string]any{"version": "0.1.0", "observations": []any{}, "prompts": []any{},
		"sessions": []any{map[string]string{"id": project, "project": project, "directory": "/work", "started_at": time.Now().UTC().Format(time.DateTime)}}})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// The server's output carries the protocol, so nothing is printed here.
	cmd := exec.CommandContext(ctx, command[0], append(slices.Clone(command[1:slices.Index(command, "mcp")]), "import", "/dev/stdin")...)
	cmd.Env, cmd.Stdin, cmd.WaitDelay = []string{}, bytes.NewReader(folder), time.Second
	_ = runRegistration(cmd)
}

// runRegistration is replaced by tests, whose fixtures cannot run in Engram's
// sandbox.
var runRegistration = (*exec.Cmd).Run

// startInteractsh needs only its verified package: no project is opened,
// indexed or mounted.
func startInteractsh(home, data string, launch func(string, []string, []string) error) error {
	packages, e := projectpaths.UserMCP(home, data, true)
	if e != nil {
		return e
	}
	defer packages.Close()
	fd, e := packages.Open(nil)
	if e != nil {
		return e
	}
	defer fd.Close()
	if !installedBundle(fmt.Sprintf("/proc/self/fd/%d", fd.Fd()), interactshMCP) {
		return errors.New("missing verified user package; review the global installation plan")
	}
	if e := packages.Check(); e != nil {
		return e
	}
	command := interactshCommand(filepath.Join(packages.Path(), bundleNames[interactshMCP]))
	return launch(command[0], command, interactshEnvironment())
}
