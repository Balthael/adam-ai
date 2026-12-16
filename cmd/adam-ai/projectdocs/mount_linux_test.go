package projectdocs_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
	"github.com/gentleman-programming/gentle-ai/v5/internal/managedownership"
)

const (
	probeHome = "/home/demo"
	probeWork = probeHome + "/work"
	probeData = probeHome + "/.local/share"
)

// Opt in with a statically linked test binary and an explicit bwrap path.
// Only the test binary and the synthetic input are bound from the host;
// the sandboxed process starts with a cleared environment.
func TestProjectDocumentMountNamespace(t *testing.T) {
	bwrap := os.Getenv("ADAM_DOC_TEST_BWRAP")
	if testing.Short() || bwrap == "" {
		t.Skip("mount probe requires ADAM_DOC_TEST_BWRAP and an isolated namespace")
	}
	if !filepath.IsAbs(bwrap) {
		t.Fatal("ADAM_DOC_TEST_BWRAP must be an absolute executable path")
	}
	bin, err := os.Executable()
	must(t, err)
	key := managedownership.Hash([]byte(probeWork))
	evidence := filepath.Join(probeData, "adam-ai", "projects", key, "engagements", "demo", "evidence")
	src := filepath.Join(t.TempDir(), "inventory.txt")
	must(t, os.WriteFile(src, []byte(fixture), 0600))
	for _, tt := range []struct {
		name, homeFlag, homeMode, child string
	}{
		{"same mount", "--dir", "0755", "TestProjectDocumentRoundTrip"},
		{"separate home mount", "--tmpfs", "0755", "TestProjectDocumentRoundTrip"},
		{"writable home mount", "--tmpfs", "0775", "TestProjectDocumentSubmountProbe"},
		{"mounted source file", "--tmpfs", "0755", "TestProjectDocumentSubmountProbe"},
		{"mounted evidence directory", "--tmpfs", "0755", "TestProjectDocumentSubmountProbe"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := []string{
				"--unshare-all", "--die-with-parent", "--clearenv", "--proc", "/proc", "--dev", "/dev",
				"--perms", tt.homeMode, tt.homeFlag, "/home",
				"--perms", "0700", "--dir", probeHome,
				"--perms", "0700", "--dir", probeHome + "/tmp",
				"--perms", "0700", "--dir", probeWork,
			}
			switch tt.name {
			case "mounted source file":
				args = append(args, "--ro-bind", src, filepath.Join(probeWork, "inventory.txt"))
			case "mounted evidence directory":
				dir := probeData
				for _, part := range []string{"adam-ai", "projects", key, "engagements", "demo"} {
					dir = filepath.Join(dir, part)
					args = append(args, "--perms", "0700", "--dir", dir)
				}
				args = append(args, "--perms", "0700", "--tmpfs", evidence)
			}
			args = append(args,
				"--ro-bind", bin, "/roundtrip.test", "--chdir", probeHome,
				"--setenv", "HOME", probeHome, "--setenv", "TMPDIR", probeHome+"/tmp",
				"--setenv", "ADAM_DOC_MOUNT_CASE", tt.name,
				"--", "/roundtrip.test", "-test.v", "-test.run", "^"+tt.child+"$",
			)
			out, err := exec.Command(bwrap, args...).CombinedOutput()
			if err != nil {
				t.Fatalf("namespace probe: %v\n%s", err, out)
			}
			t.Logf("%s", out)
		})
	}
}

func TestProjectDocumentSubmountProbe(t *testing.T) {
	mode := os.Getenv("ADAM_DOC_MOUNT_CASE")
	if mode == "" {
		t.Skip("only run as a child of the mount namespace test")
	}
	bin, err := os.Executable()
	must(t, err)
	if bin != "/roundtrip.test" || os.Getenv("HOME") != probeHome || os.Getenv("TMPDIR") != probeHome+"/tmp" {
		t.Fatal("not the synthetic mount fixture")
	}
	state := filepath.Join(t.TempDir(), "state")
	must(t, os.Chmod(filepath.Dir(state), 0700))
	cfg := projectdocs.Config{Workspace: probeWork, Home: probeHome, State: state}
	if mode == "writable home mount" {
		before := tree(t, probeHome)
		if s, err := projectdocs.Open(cfg); s != nil || !errors.Is(err, projectdocs.ErrRoots) {
			t.Fatalf("group-writable /home was accepted: %v", err)
		}
		if !reflect.DeepEqual(before, tree(t, probeHome)) {
			t.Fatal("unsafe anchor rejection wrote to HOME")
		}
		return
	}

	switch mode {
	case "mounted evidence directory":
		must(t, os.WriteFile(filepath.Join(probeWork, "inventory.txt"), []byte(fixture), 0600))
	case "mounted source file":
		// bwrap bind-mounted the exact valid fixture, not a missing file.
	default:
		t.Fatalf("unknown mount probe %q", mode)
	}
	s, err := projectdocs.Open(cfg)
	must(t, err)
	defer s.Close()
	must(t, s.InitializeDemo())
	key := managedownership.Hash([]byte(probeWork))
	record := filepath.Join(state, "adam-ai", "projects", key, "engagements", "demo.json")
	registry, err := os.ReadFile(record)
	must(t, err)
	stateTree := tree(t, state)
	want := projectdocs.ErrSelection
	var before map[string]os.FileMode
	if mode == "mounted evidence directory" {
		before = tree(t, probeData)
		want = projectdocs.ErrRoots
	}
	if p, r, err := s.Select(projectdocs.NewSession(), pick()); p != nil || r != (projectdocs.Review{}) || !errors.Is(err, want) {
		t.Fatalf("mount crossing: plan=%v review=%+v error=%v; want %v", p, r, err, want)
	}
	if mode == "mounted source file" {
		absent(t, probeData)
	} else if !reflect.DeepEqual(before, tree(t, probeData)) {
		t.Fatal("rejected crossing wrote to evidence storage")
	}
	after, err := os.ReadFile(record)
	must(t, err)
	if string(after) != string(registry) || !reflect.DeepEqual(stateTree, tree(t, state)) {
		t.Fatal("rejected crossing changed the engagement registry")
	}
}
