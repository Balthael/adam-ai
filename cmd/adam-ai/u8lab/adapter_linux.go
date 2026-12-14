package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

type capture struct {
	ReviewSubject, DecisionEvidence                            string
	DecisionAt                                                 time.Time
	Schema, Provenance, State                                  string
	Request                                                    request
	Provider                                                   identity
	Started                                                    bool
	Start, End                                                 time.Time
	ExitCode                                                   *int
	HTTPStatus                                                 int
	StdoutSHA256, StderrSHA256, StdoutEvidence, StderrEvidence string
}

type limited struct {
	bytes.Buffer
	overflow bool
	stop     context.CancelFunc
}

func (b *limited) Write(p []byte) (int, error) {
	n := min(len(p), bodyLimit-b.Len())
	b.Buffer.Write(p[:n])
	if n < len(p) {
		b.overflow = true
		b.stop()
	}
	return len(p), nil
}

// No command, option, URL, socket name or process runner is accepted here.
// The file descriptor inspected by qualifiedCurl is the image passed to exec.
func (f *fixture) execute(ctx context.Context, p *review, e core.Engagement, r request, decision string) (capture, []byte, []byte, error) {
	var c capture
	file, id, err := qualifiedCurl()
	if err != nil {
		if p != nil {
			p.used = true
		}
		return c, nil, nil, err
	}
	defer file.Close()
	admittedAt := time.Now().UTC()
	if err = p.consume(ctx, e, r, id, admittedAt, decision); err != nil {
		return c, nil, nil, err
	}
	run, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, diag := &limited{stop: cancel}, &limited{stop: cancel}
	cmd := exec.CommandContext(run, "/proc/self/fd/3", "--disable", "--silent", "--show-error", "--include",
		"--proto", "=http", "--no-location", "--max-redirs", "0", "--noproxy", "*", "--max-time", "2",
		"--unix-socket", f.socket, "--request", "GET", "--url", "http://fixture.invalid/fixture")
	cmd.ExtraFiles = []*os.File{file}
	cmd.Env = []string{"LC_ALL=C"}
	cmd.Dir = "/"
	// Hide bytes.Buffer.ReadFrom: all bytes, including the first copy, must
	// pass through the bounded writer.
	cmd.Stdout = struct{ io.Writer }{out}
	cmd.Stderr = struct{ io.Writer }{diag}
	cmd.WaitDelay = 250 * time.Millisecond
	c = capture{Schema: "adam.fixture-http/v1", Provenance: "Measured by the U8 adapter; pinned curl; private synthetic Unix HTTP service", Request: r, Provider: id, Start: time.Now().UTC(), State: "failed"}
	c.ReviewSubject, c.DecisionEvidence, c.DecisionAt = p.subject, p.decisionRecord, p.decisionAt
	if c.DecisionAt.IsZero() {
		c.DecisionAt = admittedAt
	} // In-memory synthetic tests.
	if err = cmd.Start(); err != nil {
		c.End = time.Now().UTC()
		return c, nil, nil, nil
	}
	c.Started = true
	err = cmd.Wait()
	c.End = time.Now().UTC()
	if cmd.ProcessState != nil {
		code := cmd.ProcessState.ExitCode()
		c.ExitCode = &code
	}
	switch {
	case out.overflow || diag.overflow:
		c.State = "truncated"
	case c.ExitCode == nil:
		c.State = "unverifiable"
	case run.Err() != nil || *c.ExitCode == 18 || *c.ExitCode == 28:
		c.State = "incomplete"
	case err != nil:
		c.State = "failed"
	default:
		response, parseErr := http.ReadResponse(bufio.NewReader(bytes.NewReader(out.Bytes())), nil)
		if parseErr != nil {
			c.State = "unverifiable"
			break
		}
		defer response.Body.Close()
		c.HTTPStatus = response.StatusCode
		body, bodyErr := io.ReadAll(io.LimitReader(response.Body, bodyLimit+1))
		switch {
		case c.HTTPStatus >= 300 && c.HTTPStatus < 400:
			c.State = "redirect-blocked"
		case bodyErr != nil:
			c.State = "incomplete"
		case c.HTTPStatus != 200 || string(body) != sample:
			c.State = "unverifiable"
		default:
			c.State = "complete"
		}
	}
	return c, out.Bytes(), diag.Bytes(), nil
}
