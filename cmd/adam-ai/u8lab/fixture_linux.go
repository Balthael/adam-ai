package main

import (
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/native"
)

const sample = "Synthetic HTTP fixture for Adam-AI U8.\n"

func isolated() error {
	parent := os.Getenv("ADAM_U8_PARENT_NETNS")
	ns, err := os.Readlink("/proc/self/ns/net")
	if err != nil || !strings.HasPrefix(parent, "net:[") || ns == parent {
		return errors.New("a separate laboratory network namespace is required")
	}
	ifaces, err := net.Interfaces()
	if err != nil || len(ifaces) != 1 || ifaces[0].Name != "lo" || ifaces[0].Flags&net.FlagLoopback == 0 {
		return errors.New("external network interfaces are not allowed")
	}
	return nil
}

func qualifiedCurl() (*os.File, identity, error) {
	if err := isolated(); err != nil {
		return nil, identity{}, err
	}
	f, _, err := native.InspectCurl(true)
	if err != nil {
		return nil, identity{}, err
	}
	return f, checkedIdentity(), nil
}

type fixture struct {
	socket, dir string
	server      *http.Server
}

func fixtureResponse(w http.ResponseWriter, r *http.Request) {
	if r.Host != target || r.Method != http.MethodGet || r.URL.RequestURI() != "/fixture" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = io.WriteString(w, sample)
}

func serveFixture(handler http.Handler) (*fixture, error) {
	if err := isolated(); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("/tmp", "u8-service-")
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "http.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		os.Remove(dir)
		return nil, err
	}
	s := &http.Server{Handler: handler, ReadHeaderTimeout: timeout, MaxHeaderBytes: 4096}
	go s.Serve(l)
	return &fixture{path, dir, s}, nil
}

func (f *fixture) close() { _ = f.server.Close(); _ = os.Remove(f.socket); _ = os.Remove(f.dir) }
