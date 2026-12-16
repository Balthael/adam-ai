package evidencememory

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"
)

const (
	commandTimeout = 5 * time.Second
	exportLimit    = 1 << 20
)

func (s *scope) command(ctx context.Context, args ...string) (*exec.Cmd, error) {
	dir, data := "/run", "/data"
	if s.sandbox == nil {
		dir, data = s.run.Name(), s.data.Name()
	}
	env := privateEnvironment(dir, data)
	if s.sandbox != nil {
		return s.sandbox.command(ctx, s.data, env, args...)
	}
	cmd := exec.CommandContext(ctx, s.binary, args...)
	cmd.Dir, cmd.Env = dir, env
	// No stdin, stdout or stderr from Engram is exposed to the caller.
	return cmd, nil
}

func privateEnvironment(dir, data string) []string {
	return []string{
		"HOME=" + dir, "XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir,
		"XDG_STATE_HOME=" + dir, "XDG_CACHE_HOME=" + dir, "XDG_RUNTIME_DIR=" + dir,
		"TMPDIR=" + dir, "ENGRAM_DATA_DIR=" + data, "ENGRAM_NO_UPDATE_CHECK=1",
	}
}

func (s *scope) save(ref reference) error {
	if _, err := s.checkFiles(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd, err := s.command(ctx, "save", ref.title(), ref.content(), "--project", ref.project())
	if err != nil || cmd.Run() != nil {
		return errors.New("Engram could not complete the evidence reference save")
	}
	return nil
}

func (s *scope) contains(ref reference) (bool, error) {
	refs, err := s.references(ref.Engagement)
	_, found := refs[ref]
	return found, err
}

func (s *scope) references(owner string) (map[reference]struct{}, error) {
	empty, err := s.checkFiles()
	if err != nil || empty {
		return nil, err
	}
	raw, err := s.export(newReference(owner, "", "").project())
	if err != nil {
		return nil, err
	}
	if _, err := s.checkFiles(); err != nil {
		return nil, err
	}
	return readReferences(raw, owner)
}

func (s *scope) export(project string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	read, write, err := os.Pipe()
	if err != nil {
		return nil, errReadback
	}
	defer read.Close()
	defer write.Close()
	deadline, _ := ctx.Deadline()
	if read.SetReadDeadline(deadline) != nil {
		return nil, errReadback
	}
	// Export to a bounded pipe, never a persistent or operator-chosen file.
	destination := "/proc/self/fd/3"
	if s.sandbox != nil {
		destination = "/proc/self/fd/0"
	}
	cmd, err := s.command(ctx, "export", destination, "--project", project)
	if err != nil {
		return nil, errReadback
	}
	if s.sandbox == nil {
		cmd.ExtraFiles = []*os.File{write}
	} else {
		// A dedicated output pipe survives the sandbox on standard fd 0
		// (write end only); Engram's informational stdout stays discarded.
		cmd.Stdin = write
	}
	if cmd.Start() != nil {
		return nil, errReadback
	}
	write.Close()
	raw, err := io.ReadAll(io.LimitReader(read, exportLimit+1))
	if err != nil || len(raw) > exportLimit {
		cancel()
		read.Close()
	}
	if waitErr := cmd.Wait(); err != nil || waitErr != nil || len(raw) > exportLimit {
		return nil, errReadback
	}
	return raw, nil
}
