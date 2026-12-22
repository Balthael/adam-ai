package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// No kernel socket has these endpoints. A deferred listener may receive the
// public prefix, never the request path or private header if the check fails.
type unverifiedSocket struct {
	net.Conn
	sent bytes.Buffer
}

func (c *unverifiedSocket) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 1}
}
func (c *unverifiedSocket) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(192, 0, 2, 2), Port: 2}
}
func (c *unverifiedSocket) Write(p []byte) (int, error) { return c.sent.Write(p) }
func (*unverifiedSocket) Close() error                  { return nil }

func TestCatalogWithholdsHeadersFromUnverifiedPeer(t *testing.T) {
	socket := new(unverifiedSocket)
	c := &catalogConn{Conn: socket}
	n, err := c.Write([]byte("GET /api/model HTTP/1.1\r\nAuthorization: fixture-only\r\n\r\n"))
	if err == nil || n != 1 || socket.sent.String() != "G" {
		t.Fatal("unverified connection was not refused at the public prefix")
	}
}

func TestActiveCatalog(t *testing.T) {
	for _, tc := range []string{"global", "project", "empty", "settling", "deferred-accept", "wrong-project", "wrong-pid", "redirect", "private-file", "link", "remote-url", "cancelled"} {
		t.Run(tc, func(t *testing.T) {
			home := t.TempDir()
			project := home + "/a b&c"
			if tc == "global" {
				project = ""
			}
			var requests []string
			redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("a redirected request reached a second listener")
			}))
			defer redirect.Close()
			host := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.URL.Path)
				if u, p, ok := r.BasicAuth(); !ok || u != "opencode" || p != "test-only" || r.Method != "GET" {
					t.Error("invalid local service request")
				}
				switch r.URL.Path {
				case "/api/info":
					if tc == "redirect" {
						http.Redirect(w, r, redirect.URL, http.StatusFound)
						return
					}
					pid := os.Getpid()
					if tc == "wrong-pid" {
						pid++
					}
					fmt.Fprintf(w, `{"version":"2.4.3","pid":%d}`, pid)
				case "/api/model":
					dir := r.URL.Query().Get("location[directory]")
					if dir != project || (tc == "global" && r.URL.RawQuery != "") {
						t.Error("incorrect catalog location")
					}
					if dir == "" || tc == "wrong-project" {
						dir = "/default"
					}
					model := projectModel
					if tc == "empty" || (tc == "settling" && len(requests) == 2) {
						model = ""
					}
					fmt.Fprintf(w, `{"location":{"directory":%q},"data":[%s]}`, dir, model)
				default:
					t.Error("unexpected operation")
				}
			}))
			if tc == "deferred-accept" {
				lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
					var sockErr error
					if err := c.Control(func(fd uintptr) {
						sockErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_DEFER_ACCEPT, 5)
					}); err != nil {
						return err
					}
					return sockErr
				}}
				ln, err := lc.Listen(t.Context(), "tcp4", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				host.Listener.Close()
				host.Listener = ln
			}
			host.Start()
			defer host.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc == "cancelled" {
				cancel()
			}
			state := filepath.Join(home, "state")
			dir := filepath.Join(state, "opencode")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "service.json")
			url := host.URL
			if tc == "remote-url" {
				url = "http://192.0.2.1:4096"
			}
			b, _ := json.Marshal(serviceRegistration{URL: url, Version: "2.4.3", PID: os.Getpid(), Password: "test-only"})
			if err := os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			if tc == "private-file" {
				if err := os.Chmod(path, 0644); err != nil {
					t.Fatal(err)
				}
			}
			if tc == "link" {
				if err := os.Rename(path, path+".private"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path+".private", path); err != nil {
					t.Fatal(err)
				}
			}
			got, err := activeCatalog(home, state)(ctx, project)
			host.Close() // all handlers have finished before examining the trace
			wantRequests := []string{"/api/info", "/api/model"}
			switch tc {
			case "project", "global", "deferred-accept", "settling":
				if tc == "settling" {
					wantRequests = append(wantRequests, "/api/model")
				}
				if err != nil || !slices.Equal(got, []string{"fixture/alias", "fixture/alias#high"}) {
					t.Fatal(got, err)
				}
			case "empty":
				wantRequests = append(wantRequests, "/api/model", "/api/model", "/api/model")
				if err != nil || len(got) != 0 {
					t.Fatal(got, err)
				}
			default:
				if err == nil || len(got) != 0 {
					t.Fatal("expected unavailable")
				}
				if tc == "wrong-pid" || tc == "redirect" {
					wantRequests = wantRequests[:1]
				} else if tc != "wrong-project" {
					wantRequests = nil
				}
			}
			if !slices.Equal(requests, wantRequests) {
				t.Fatalf("requests %v want %v", requests, wantRequests)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != string(b) {
				t.Fatal("registration changed")
			}
		})
	}
}
