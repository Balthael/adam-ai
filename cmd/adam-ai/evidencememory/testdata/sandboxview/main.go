// sandboxview emits only boolean checks of its own synthetic sandbox view.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

func main() {
	if slices.Equal(os.Args[1:], []string{"version"}) {
		return
	}
	env := os.Environ()
	wantEnv := []string{
		"HOME=/run", "XDG_CONFIG_HOME=/run", "XDG_DATA_HOME=/run", "XDG_STATE_HOME=/run",
		"XDG_CACHE_HOME=/run", "XDG_RUNTIME_DIR=/run", "TMPDIR=/run", "PWD=/run",
		"ENGRAM_DATA_DIR=/data", "ENGRAM_NO_UPDATE_CHECK=1",
	}
	slices.Sort(env)
	slices.Sort(wantEnv)
	entries, rootErr := os.ReadDir("/")
	var root []string
	for _, entry := range entries {
		root = append(root, entry.Name())
	}
	var mount unix.Statfs_t
	info, statErr := os.Stat("/adam-engram")
	marker, markerErr := os.ReadFile("/data/fixture")
	checks := map[string]bool{
		"arguments":     slices.Equal(os.Args[1:], []string{"export", "/proc/self/fd/0"}),
		"environment":   slices.Equal(env, wantEnv),
		"root":          rootErr == nil && slices.Equal(root, []string{"adam-engram", "data", "dev", "proc", "run"}),
		"descriptors":   privateDescriptors(),
		"loopback_only": onlyLoopback(),
		"unprivileged":  unprivileged(),
		"readonly_binary": statErr == nil && info.Mode().IsRegular() && info.Mode().Perm() == 0500 &&
			unix.Statfs("/adam-engram", &mount) == nil && mount.Flags&unix.ST_RDONLY != 0,
		"data": markerErr == nil && string(marker) == "sandbox fixture",
	}
	if err := json.NewEncoder(os.Stdout).Encode(checks); err != nil {
		os.Exit(1)
	}
}

func privateDescriptors() bool {
	dir, err := os.Open("/proc/self/fd")
	if err != nil {
		return false
	}
	defer dir.Close()
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return false
	}
	own := fmt.Sprint(dir.Fd())
	for _, name := range names {
		target, err := os.Readlink("/proc/self/fd/" + name)
		if err != nil {
			return false
		}
		switch name {
		case "0", "1", "2":
			if target != "/dev/null" && !strings.HasPrefix(target, "pipe:[") {
				return false
			}
		case own:
			// The probe opened this descriptor itself.
		default:
			if target != "anon_inode:[eventpoll]" && target != "anon_inode:[eventfd]" {
				return false
			}
		}
	}
	return true
}

func onlyLoopback() bool {
	raw, err := os.ReadFile("/proc/net/dev")
	lines := strings.Split(string(raw), "\n")
	if err != nil || len(lines) < 3 {
		return false
	}
	var interfaces []string
	for _, line := range lines[2:] {
		if name, _, ok := strings.Cut(line, ":"); ok {
			interfaces = append(interfaces, strings.TrimSpace(name))
		}
	}
	return slices.Equal(interfaces, []string{"lo"})
}

func unprivileged() bool {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return false
	}
	var caps, noNewPrivs string
	for _, line := range strings.Split(string(raw), "\n") {
		name, value, _ := strings.Cut(line, ":")
		switch name {
		case "CapEff":
			caps = strings.TrimSpace(value)
		case "NoNewPrivs":
			noNewPrivs = strings.TrimSpace(value)
		}
	}
	return caps == "0000000000000000" && noNewPrivs == "1"
}
