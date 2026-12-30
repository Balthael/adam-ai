package main

import (
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

//go:embed adam-mcp-guard.ts
var mcpGuard string

const mcpGuardFile = "adam-mcp-guard.ts"

// releasedMCPGuards are the plugins of v0.1.6-preview.2 to .7, of .8 and .9,
// of .10 and of .11. Only those exact bytes are replaced; add a hash when a release changes it.
var releasedMCPGuards = []string{
	"ab6d67d93ee9b0d73bbfaa341b44630a84c009aae39c14e87cf62dbea7a7f964",
	"6b5706423cb076145cc5aae2109c1a3058b29f061c8382203acb29e19691c6ee",
	"175a941a58df03d6ec2f5663cd243d7a74e210bed8bbac833bd72a513f5a7c91",
	"1ede2cf71dc5c736b3a79566cae98dba7c6338aac0642cef851da548d83d713a",
}

var errMCPGuard = errors.New("plugins/" + mcpGuardFile + " could not be installed, or was changed; existing file preserved")

// installMCPGuard publishes the plugin beside the user settings. It must be in
// place before any server is enabled, and it never replaces an edited file.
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
	if b, err := readMCPFile(dir, mcpGuardFile); err == nil && slices.Contains(releasedMCPGuards, fmt.Sprintf("%x", sha256.Sum256(b))) {
		if err := replaceMCPGuard(dir); err != nil {
			return errMCPGuard
		}
	} else if err := publishMCP(dir, mcpGuardFile, []byte(mcpGuard)); err != nil && !errors.Is(err, os.ErrExist) {
		return errMCPGuard
	}
	if b, err := readMCPFile(dir, mcpGuardFile); err != nil || string(b) != mcpGuard {
		return errMCPGuard
	}
	return nil
}

// replaceMCPGuard renames a complete new file over the released one, so the
// tools are never offered without a plugin.
func replaceMCPGuard(dir string) error {
	tmp, err := os.CreateTemp(dir, ".adam-mcp-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(mcpGuard)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, mcpGuardFile))
}
