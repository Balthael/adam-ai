package adampreview_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The traced process is the built product, not the Go toolchain. Build and
// trace output stay outside the fixture so they cannot mask product writes.
func TestPassiveExecutable(t *testing.T) {
	root := repoRoot(t)
	scratch := t.TempDir()
	binary := filepath.Join(scratch, "adam-ai")
	goTool := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = filepath.Join(root, "cmd/adam-ai")
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go %v: %v: %s", args, err, &stderr)
		}
		return string(out)
	}
	goTool("build", "-buildvcs=false", "-mod=readonly", "-o", binary, ".")
	// Local replacements are limited to the shared root and Adam's color patch.
	packages := goTool("list", "-buildvcs=false", "-mod=readonly", "-deps", "-f",
		`{{if not .Standard}}{{if .Module.Main}}{{.Dir}}{{else if .Module.Replace}}{{.Dir}}|{{.Module.Replace.Dir}}{{else}}{{.ImportPath}}@{{.Module.Version}}{{end}}{{end}}`, ".")
	allowed := map[string]bool{
		"cmd/adam-ai": true, "internal/model": true, "internal/catalog": true, "internal/system": true, "internal/copilotconfig": true,
		"internal/tui/layout": true,
		"cmd/adam-ai/intake":  true, "internal/managedownership": true, "internal/pipeline": true,
		"cmd/adam-ai/core": true, "cmd/adam-ai/engagementstore": true,
		// Linked for U6's explicit interactive lab, never active in passive mode.
		"cmd/adam-ai/evidencestore": true, "cmd/adam-ai/evidencememory": true,
		"cmd/adam-ai/agentcontext": true, // U7 opt-in only; not an agent runtime.
		"cmd/adam-ai/native":       true, // Passive tool descriptors. u8lab must remain outside this graph.
		// Core's portable preferences and dependency graph; passive preview
		// must still pass the runtime no-I/O checks below.
		"cmd/adam-ai/routing": true, "internal/planner": true,
		// The private document helper is an explicit pipe-only entrypoint.
		"cmd/adam-ai/projectdocs": true, "cmd/adam-ai/projectpaths": true,
		// Comment-preserving JSONC merge for the approval-bound user MCP
		// registration (linked since v0.1.1). versions holds pinned constants
		// only and is reached solely through filemerge.
		"internal/components/filemerge": true, "internal/versions": true,
	}
	visualDeps, err := os.ReadFile("charm_linux_deps.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range strings.Fields(string(visualDeps)) {
		allowed[pkg] = true
	}
	for _, pkg := range strings.Split(strings.TrimSpace(packages), "\n") {
		if dir, replacement, ok := strings.Cut(pkg, "|"); ok {
			if dir == filepath.Join(root, "cmd/adam-ai/third_party/colorprofile") && replacement == dir {
				continue // Sole approved, module-local passive color patch.
			}
			if replacement != root {
				t.Fatalf("unexpected local replacement: %s", replacement)
			}
			pkg = dir
		}
		if filepath.IsAbs(pkg) {
			pkg, err = filepath.Rel(root, pkg)
			if err != nil {
				t.Fatal(err)
			}
		}
		if !allowed[pkg] {
			t.Fatalf("unexpected dependency: %s", pkg)
		}
	}
	home, path := filepath.Join(scratch, "home"), filepath.Join(scratch, "bin")
	write := func(name, text string, mode fs.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	for file, data := range map[string]string{
		".gentle-ai/state.json":          `{"pending_sync":true}`,
		".config/opencode/opencode.json": `{"fixture":"not for preview"}`,
		".ssh/id_fixture":                "fake credential", ".engram/user": "fixture",
		".atl/skill-registry.md": "fixture", ".netrc": "fixture",
	} {
		write(filepath.Join(home, file), data, 0600)
	}
	target := filepath.Join(home, ".config", "opencode", "unrelated")
	if err := os.Symlink("../not-owned", target); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, home)
	probe := filepath.Join(path, "opencode")
	canary := "#!/bin/sh\n: > \"$HOME/PROGRAM_RAN\"\n"
	for _, name := range []string{"engram", "git", "gh", "npm", "gentle-ai", "tmux", "curl", "nmap", "whatweb", "nuclei", "testssl.sh", "nxc"} {
		write(filepath.Join(path, name), canary, 0700)
	}
	tracer, err := exec.LookPath("strace")
	if err != nil {
		t.Fatalf("strace is required to verify absence of attempted side effects: %v", err)
	}
	for i, tc := range []struct {
		args    []string
		want    string
		code    int
		preview bool
	}{
		{nil, "No se encontró", 0, true},
		{[]string{"preview"}, "encontrado en PATH", 0, true},
		{nil, "encontrado en PATH", 0, true},
		{[]string{"--version"}, releaseVersion(t, root), 0, false},
		{[]string{"--help"}, "adam-ai [preview]", 0, false},
		{[]string{"install"}, "no admitidos", 2, false},
	} {
		if i == 1 {
			write(probe, canary, 0700)
		}
		prefix := filepath.Join(scratch, fmt.Sprintf("trace%d", i))
		args := []string{"-ff", "-qq", "-y", "-s", "4096", "-o", prefix, "-e", "trace=%file,%process,%network,fchmod,fchown,ftruncate", "--", binary}
		cmd := exec.Command(tracer, append(args, tc.args...)...)
		cmd.Dir = home
		cmd.Env = []string{"PATH=" + path, "HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
			"GENTLE_AI_HOME=" + filepath.Join(home, ".gentle-ai"), "GITHUB_TOKEN=fixture-only", "SSH_AUTH_SOCK=" + filepath.Join(home, "fake.sock"),
			"ADAM_AI_U6_LAB=1", "ENGRAM_DATA_DIR=" + filepath.Join(home, ".engram")}
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		err := cmd.Run()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code {
			t.Fatalf("%v: %v stdout=%q stderr=%q", tc.args, err, &out, &errs)
		}
		result, other := out.String(), errs.String()
		if tc.code != 0 {
			result, other = other, result
		}
		if !strings.Contains(result, tc.want) || other != "" {
			t.Fatalf("%v: stdout=%q stderr=%q", tc.args, &out, &errs)
		}
		checkTrace(t, prefix, binary, home, probe, tc.preview)
		if after := snapshot(t, home); !reflect.DeepEqual(before, after) {
			t.Fatalf("%v changed the existing home", tc.args)
		}
	}
	testTerminal(t, tracer, binary, home, path)
	testStaticRedirects(t, binary, home, path)
	if after := snapshot(t, home); !reflect.DeepEqual(before, after) {
		t.Fatal("terminal sessions changed the existing home")
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// releaseVersion is the exact report of the executable install.sh pins.
func releaseVersion(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^version=(v[0-9]+\.[0-9]+\.[0-9]+-preview(\.[0-9]+)?)$`).FindSubmatch(b)
	if m == nil {
		t.Fatal("install.sh does not pin an Adam-AI preview version")
	}
	return "Adam-AI " + string(m[1]) + "\n"
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	result := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var data string
		switch {
		case info.Mode().IsRegular():
			var b []byte
			b, err = os.ReadFile(path)
			data = string(b)
		case info.Mode()&os.ModeSymlink != 0:
			data, err = os.Readlink(path)
		}
		result[path] = info.Mode().String() + ":" + data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func checkTrace(t *testing.T, prefix, binary, home, probe string, preview bool) {
	t.Helper()
	files, err := filepath.Glob(prefix + ".*")
	if err != nil || len(files) == 0 {
		t.Fatalf("missing strace output at %s: %v", prefix, err)
	}
	execs, osRelease, hostLookup := 0, false, false
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			call, _, ok := strings.Cut(line, "(")
			if !ok {
				continue
			}
			switch call {
			case "execve", "execveat":
				execs++
				if call != "execve" || !strings.HasPrefix(line, fmt.Sprintf("execve(%q,", binary)) {
					t.Fatalf("unexpected executable: %s", line)
				}
			case "clone", "clone3":
				if !strings.Contains(line, "CLONE_THREAD") {
					t.Fatalf("unexpected child process: %s", line)
				}
			// This preview never needs to change its working directory. Reject
			// changes instead of reconstructing shared cwd history across threads.
			case "chdir", "fchdir", "socket", "socketpair", "connect", "sendto", "sendmsg", "sendmmsg", "bind", "listen",
				"fork", "vfork", "creat", "rename", "renameat", "renameat2", "mkdir", "mkdirat", "rmdir",
				"unlink", "unlinkat", "symlink", "symlinkat", "link", "linkat", "truncate", "ftruncate",
				"chmod", "fchmod", "fchmodat", "fchmodat2", "chown", "lchown", "fchown", "fchownat",
				"utime", "utimes", "utimensat", "mknod", "mknodat", "setxattr", "removexattr":
				t.Fatalf("forbidden side effect: %s", line)
			case "open", "openat", "openat2":
				for _, flag := range []string{"O_WRONLY", "O_RDWR", "O_CREAT", "O_TRUNC", "O_TMPFILE"} {
					if strings.Contains(line, flag) {
						t.Fatalf("attempted filesystem write: %s", line)
					}
				}
			}
			if privatePathAccess(line, home) {
				t.Fatalf("private path accessed: %s", line)
			}
			osRelease = osRelease || strings.Contains(line, `"/etc/os-release"`)
			hostLookup = hostLookup || strings.Contains(line, fmt.Sprintf("%q", probe))
		}
	}
	if execs != 1 || osRelease != preview || hostLookup != preview {
		t.Fatalf("execs=%d os-release=%t PATH lookup=%t (preview=%t)", execs, osRelease, hostLookup, preview)
	}
}

// Read-only path syscalls take a pathname or a dirfd followed by a pathname.
// -y supplies the kernel's descriptor paths, including successful open results.
var tracePath = regexp.MustCompile(`^[^(]+\((?:(AT_FDCWD|-?\d+)(?:<([^>]+)>)?, )?("(?:\\.|[^"\\])*")`)

// The child's initial cwd is home. strace cannot observe lookups of environment
// variables already in process memory; a dummy token is not proof of non-use.
func privatePathAccess(line, home string) bool {
	private := func(path string) bool {
		return path == home || strings.HasPrefix(path, home+"/") || path == "/proc/self/environ"
	}
	_, result, _ := strings.Cut(line, " = ")
	if strings.Contains(result, "<"+home+"/") || strings.Contains(result, "<"+home+">") {
		return true // Includes an open via a symlink outside home.
	}
	m := tracePath.FindStringSubmatch(line)
	if m == nil {
		return strings.Contains(line, home+"/") || strings.Contains(line, `"/proc/self/environ"`)
	}
	dirfd, dirPath, quotedPath := m[1], m[2], m[3]
	path, err := strconv.Unquote(quotedPath)
	if err != nil {
		return true
	}
	if !filepath.IsAbs(path) {
		base := dirPath
		if base == "" && (dirfd == "" || dirfd == "AT_FDCWD") {
			base = home
		}
		if !filepath.IsAbs(base) {
			return true // An unresolved dirfd cannot prove a relative read safe.
		}
		path = base + "/" + path
	}
	if private(filepath.Clean(path)) {
		return true
	}
	resolved, err := filepath.EvalSymlinks(path)
	return err == nil && private(resolved)
}

func TestPrivatePathAccess(t *testing.T) {
	const home = "/fixture/home"
	for _, tc := range []struct {
		name, line string
		private    bool
	}{
		{"absolute", `open("/fixture/home/.netrc", O_RDONLY) = 3`, true},
		{"relative", `open(".netrc", O_RDONLY) = 3`, true},
		{"cwd relative attempt", `openat(AT_FDCWD</fixture/home>, ".netrc", O_RDONLY) = -1 ENOENT`, true},
		{"dirfd relative attempt", `openat(7</fixture>, "home/.netrc", O_RDONLY) = -1 ENOENT`, true},
		{"dirfd traversal", `newfstatat(7</fixture/bin>, "../home/.netrc", {}, 0) = 0`, true},
		{"unresolved dirfd", `openat(7, ".netrc", O_RDONLY) = -1 EBADF`, true},
		{"public sibling", `openat(7</fixture/home-other>, ".netrc", O_RDONLY) = -1 ENOENT`, false},
		{"absolute ignores dirfd", `openat(7</fixture/home/.ssh>, "/etc/os-release", O_RDONLY) = 3</etc/os-release>`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := privatePathAccess(tc.line, home); got != tc.private {
				t.Errorf("privatePathAccess(%s) = %t, want %t", tc.line, got, tc.private)
			}
		})
	}
}

func TestTracedRelativeRead(t *testing.T) {
	const marker = "ADAM_TEST_RELATIVE_READ"
	const file = "private-fixture"
	if os.Getenv(marker) == "1" {
		data, err := os.ReadFile(file)
		if err != nil || string(data) != "fixture" {
			t.Fatalf("relative fixture read did not return the expected marker: %v", err)
		}
		return
	}
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, file), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	// Trace a real reader, not Adam-AI. No real credentials enter the child.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "strace", "-f", "-qq", "-y", "-e", "trace=%file", self, "-test.run=^TestTracedRelativeRead$")
	cmd.Dir, cmd.Env = home, []string{"HOME=" + home, marker + "=1"}
	trace, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("strace fixture: %v\n%s", err, trace)
	}
	for _, line := range strings.Split(string(trace), "\n") {
		if strings.Contains(line, strconv.Quote(file)) && privatePathAccess(line, home) {
			return
		}
	}
	t.Fatal("the checker missed the traced relative fixture read")
}
