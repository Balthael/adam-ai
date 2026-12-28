package main

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
)

// Playwright can send its traffic through Burp. The operator's choice is one
// line beside the user packages, read each time the browser starts.
const (
	burpProxy        = "127.0.0.1:8080" // Burp's default proxy listener.
	browserProxyFile = "playwright-proxy"
	directBrowser    = "direct"
)

var errBrowserProxy = errors.New("the browser route in mcp-tools/" + browserProxyFile + " is not valid; write " + burpProxy + " or " + directBrowser + ", or run Start installation")

// readBrowserProxy returns the chosen address, or "" for a direct connection.
// A damaged choice is an error: traffic must not avoid Burp unnoticed. Only
// this machine is accepted, because the browser trusts the proxy's certificates.
func readBrowserProxy(dir string) (address string, chosen bool, err error) {
	b, err := readMCPFile(dir, browserProxyFile)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, errBrowserProxy
	}
	text := strings.TrimSpace(string(b))
	if text == directBrowser {
		return "", true, nil
	}
	a, err := netip.ParseAddrPort(text)
	if err != nil || !a.Addr().Is4() || !a.Addr().IsLoopback() || a.Port() == 0 {
		return "", false, errBrowserProxy
	}
	return a.String(), true, nil
}

// saveBrowserProxy records an approved choice and keeps an address the
// operator had written, such as another port.
func saveBrowserProxy(dir string, through bool) error {
	current, chosen, err := readBrowserProxy(dir)
	if err == nil && chosen && through == (current != "") {
		return nil
	}
	want := directBrowser
	if through {
		want = burpProxy
	}
	tmp, err := os.CreateTemp(dir, ".adam-proxy-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(want + "\n")
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, browserProxyFile))
}

// savedBrowserProxy reads the choice of an earlier installation, if any.
func savedBrowserProxy(home, data string) (string, bool, error) {
	store, err := projectpaths.UserMCP(home, data, true)
	if err != nil {
		return "", false, err
	}
	defer store.Close()
	dir, err := store.Open(nil)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer dir.Close()
	return readBrowserProxy(fmt.Sprintf("/proc/self/fd/%d", dir.Fd()))
}

// proxyListens reports whether something accepts connections there. It does
// not identify Burp.
func proxyListens(address string) bool {
	c, err := net.DialTimeout("tcp4", address, 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}
