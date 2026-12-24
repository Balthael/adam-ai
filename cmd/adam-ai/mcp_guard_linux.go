package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

//go:embed adam-mcp-guard.ts
var mcpGuard string

const mcpGuardFile = "adam-mcp-guard.ts"

var errMCPGuard = errors.New("plugins/" + mcpGuardFile + " could not be installed, or was changed; existing file preserved")

// installMCPGuard publishes the plugin beside the user settings. It must be in
// place before any server is enabled, and it never replaces a different file.
func installMCPGuard(config *os.File) error {
	if err := unix.Mkdirat(int(config.Fd()), "plugins", 0700); err != nil && err != unix.EEXIST {
		return errMCPGuard
	}
	fd, err := unix.Openat(int(config.Fd()), "plugins", projectpaths.DirectoryFlags, 0)
	if err != nil {
		return errMCPGuard
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Uid != uint32(os.Geteuid()) || st.Mode&0022 != 0 {
		return errors.New("the OpenCode plugins directory is writable by others; restrict it and reopen the plan")
	}
	dir := fmt.Sprintf("/proc/self/fd/%d", fd)
	if err := publishMCP(dir, mcpGuardFile, []byte(mcpGuard)); err != nil && !errors.Is(err, os.ErrExist) {
		return errMCPGuard
	}
	if b, err := readMCPFile(dir, mcpGuardFile); err != nil || string(b) != mcpGuard {
		return errMCPGuard
	}
	return nil
}
