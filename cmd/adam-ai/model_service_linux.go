package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

var errCatalog = errors.New("local OpenCode catalog unavailable")

// The V2 client's read-only discovery contract is a private XDG registration
// and GET /api/info. Do not implement Service.ensure or open provider stores.
// https://github.com/anomalyco/opencode/blob/dev/packages/client/src/effect/service.ts
type serviceRegistration struct {
	URL, Version, Password string
	PID                    int
}

func activeCatalog(home, state string) func(context.Context, string) ([]string, error) {
	return activeServiceRead(home, state, false)
}

// Both inventory readers use the same authenticated local service. Neither
// starts OpenCode, connects an MCP or dispatches a tool.
func activeServiceRead(home, state string, mcpStatus bool) func(context.Context, string) ([]string, error) {
	return func(ctx context.Context, project string) ([]string, error) {
		root := state
		if root == "" {
			root = filepath.Join(home, ".local", "state")
		}
		if !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return nil, errCatalog
		}
		fd, err := unix.Openat2(unix.AT_FDCWD, filepath.Join(root, "opencode", "service.json"), &unix.OpenHow{
			Flags: unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS,
		})
		if err != nil {
			return nil, errCatalog
		}
		file := os.NewFile(uintptr(fd), "opencode registration")
		defer file.Close()
		var st unix.Stat_t
		if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&0077 != 0 ||
			st.Uid != uint32(os.Geteuid()) || st.Nlink != 1 {
			return nil, errCatalog
		}
		var service serviceRegistration
		if err := boundedJSON(file, 8192, &service); err != nil || service.PID <= 0 {
			return nil, errCatalog
		}
		u, err := url.Parse(service.URL)
		if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
			u.Port() == "" || (u.Path != "" && u.Path != "/") {
			return nil, errCatalog
		}
		host := u.Hostname()
		if host == "localhost" {
			host = "127.0.0.1" // never resolve an advertised hostname via DNS
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
			return nil, errCatalog
		}
		base := "http://" + net.JoinHostPort(ip.String(), u.Port())
		tr := &http.Transport{DisableCompression: true, DialContext: service.dialLocal}
		defer tr.CloseIdleConnections()
		client := http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		get := func(path string, dest any, limit int64) error {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
			if err != nil {
				return errCatalog
			}
			if service.Password != "" {
				req.SetBasicAuth("opencode", service.Password)
			}
			resp, err := client.Do(req)
			if err != nil {
				return errCatalog // never expose credentials, response bodies or transport errors
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return errCatalog
			}
			return boundedJSON(resp.Body, limit, dest)
		}
		var info struct {
			PID     int
			Version string
		}
		if get("/api/info", &info, 65536) != nil || info.PID != service.PID || !strings.HasPrefix(info.Version, "2.") ||
			(service.Version != "" && info.Version != service.Version) {
			return nil, errCatalog
		}
		path := "/api/model"
		if mcpStatus {
			path = "/api/mcp"
		}
		if project != "" {
			path += "?" + url.Values{"location[directory]": {project}}.Encode()
		}
		if mcpStatus {
			var result struct {
				Location struct{ Directory string }
				Data     []struct {
					Name   string
					Status struct{ Status string }
				}
			}
			if project == "" || get(path, &result, maxCatalogBytes) != nil || result.Location.Directory != project || result.Data == nil {
				return nil, errCatalog
			}
			var refs []string
			for _, row := range result.Data {
				switch row.Status.Status {
				case "connected", "disabled", "failed", "pending", "needs_auth":
					refs = append(refs, row.Name+"="+row.Status.Status)
				}
			}
			return refs, nil
		}
		// A newly loaded location can return an empty snapshot before its
		// plugins settle. Retry only genuinely empty snapshots, not errors.
		for attempt := 0; ; attempt++ {
			var snapshot modelSnapshot
			if get(path, &snapshot, maxCatalogBytes) != nil || !filepath.IsAbs(snapshot.Location.Directory) ||
				(project != "" && snapshot.Location.Directory != project) {
				return nil, errCatalog
			}
			refs, err := snapshot.references()
			if err != nil || len(snapshot.Data) != 0 || attempt == 3 {
				return refs, err
			}
			select {
			case <-ctx.Done():
				return nil, errCatalog
			case <-time.After(200 * time.Millisecond << attempt):
			}
		}
	}
}

func boundedJSON(r io.Reader, limit int64, dest any) error {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(b)) > limit || json.Unmarshal(b, dest) != nil {
		return errCatalog
	}
	return nil
}

// A stale port must not disclose the private password to another local user.
// Check the connected server-side socket before any URL, header or credential
// is written, even on reconnect. The health response then binds PID/version.
func (s serviceRegistration) dialLocal(parent context.Context, network, addr string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	c, err := (&net.Dialer{}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, errCatalog
	}
	return &catalogConn{Conn: c}, nil
}

type catalogConn struct {
	net.Conn
	verified bool
}

func (c *catalogConn) Write(p []byte) (int, error) {
	if c.verified || len(p) == 0 {
		return c.Conn.Write(p)
	}
	if p[0] != 'G' {
		return 0, errCatalog
	}
	// TCP_DEFER_ACCEPT (used by Bun) does not expose an accepted socket
	// until data arrives. Send only the constant first byte of GET.
	n, err := c.Conn.Write([]byte{'G'})
	if err != nil || n != 1 {
		return n, errCatalog
	}
	local, remote := c.LocalAddr().(*net.TCPAddr).AddrPort(), c.RemoteAddr().(*net.TCPAddr).AddrPort()
	until := time.Now().Add(time.Second)
	for {
		if sameUserConnection(remote, local) {
			c.verified = true
			written, err := c.Conn.Write(p[1:])
			return 1 + written, err
		}
		if time.Now().After(until) {
			c.Close()
			return 1, errCatalog
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func procAddr(ap netip.AddrPort, ipv6 bool) string {
	var ip []byte
	if ipv6 {
		v := ap.Addr().As16()
		ip = v[:]
	} else {
		v := ap.Addr().Unmap().As4()
		ip = v[:]
	}
	var b strings.Builder
	for len(ip) > 0 {
		fmt.Fprintf(&b, "%08X", binary.NativeEndian.Uint32(ip[:4]))
		ip = ip[4:]
	}
	fmt.Fprintf(&b, ":%04X", ap.Port())
	return b.String()
}

func sameUserConnection(server, client netip.AddrPort) bool {
	for _, table := range []string{"tcp", "tcp6"} {
		v6 := table == "tcp6"
		if !v6 && !server.Addr().Unmap().Is4() {
			continue
		}
		f, err := os.Open("/proc/net/" + table)
		if err != nil {
			continue
		}
		l, r := procAddr(server, v6), procAddr(client, v6)
		scan := bufio.NewScanner(f)
		found := false
		for scan.Scan() {
			col := strings.Fields(scan.Text())
			if len(col) >= 10 && col[1] == l && col[2] == r && col[3] == "01" &&
				col[7] == strconv.Itoa(os.Geteuid()) && col[9] != "0" {
				found = true
				break
			}
		}
		f.Close()
		if found {
			return true
		}
	}
	return false
}
