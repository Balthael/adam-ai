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

func (s *scope) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, s.binary, args...)
	dir := s.run.Name()
	cmd.Dir = dir
	cmd.Env = []string{
		"HOME=" + dir, "XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir,
		"XDG_STATE_HOME=" + dir, "XDG_CACHE_HOME=" + dir, "XDG_RUNTIME_DIR=" + dir,
		"TMPDIR=" + dir, "ENGRAM_DATA_DIR=" + s.data.Name(), "ENGRAM_NO_UPDATE_CHECK=1",
	}
	// No stdin, stdout or stderr from Engram is exposed to the caller.
	return cmd
}

func (s *scope) save(ref reference) error {
	if _, err := s.checkFiles(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	if s.command(ctx, "save", ref.title(), ref.content(), "--project", ref.project()).Run() != nil {
		return errors.New("Engram could not complete the evidence reference save")
	}
	return nil
}

func (s *scope) contains(ref reference) (bool, error) {
	empty, err := s.checkFiles()
	if err != nil || empty {
		return false, err
	}
	raw, err := s.export(ref.project())
	if err != nil {
		return false, err
	}
	return containsReference(raw, ref)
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
	cmd := s.command(ctx, "export", "/proc/self/fd/3", "--project", project)
	cmd.ExtraFiles = []*os.File{write}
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
