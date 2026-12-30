package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// These are vendor distributions, not commands from a registry or project.
// Extract only after verifying the complete archive. Never run package scripts.
type mcpArchive struct {
	url, digest, prefix, only, dest string
	skipLinks                       bool // ignore aliases inside a pinned tar; never create links
}

var mcpPackages = [][]mcpArchive{
	{{"https://github.com/Gentleman-Programming/engram/releases/download/v3.7.2/engram_3.7.2_linux_amd64.tar.gz", "8db9d5db1c1574b8b830aac4ffbe86c024014aed6b9a3f0406ac3361a152cdf0", "", "engram", "", false}},
	{{"https://github.com/colbymchenry/codegraph/releases/download/v1.6.2/codegraph-linux-x64.tar.gz", "ef0af416092128fb1ccc723786000b7edf4a6971fe604acd08bf966e4f37b828", "codegraph-linux-x64/", "", "", false}},
	{
		{"https://nodejs.org/dist/v24.12.0/node-v24.12.0-linux-x64.tar.gz", "6159227e0af7d7c3c6bb2fa900452b04a6cb8841a702a79acc613209d70b04d0", "node-v24.12.0-linux-x64/", "bin/node", "", false},
		{"https://registry.npmjs.org/@playwright/mcp/-/mcp-0.0.88.tgz", "65a5a2034dadf3f21950a132027e93d8b88f18237caee0f34eee3d347b09c4a7", "package/", "", "node_modules/@playwright/mcp", false},
		{"https://registry.npmjs.org/playwright/-/playwright-1.67.0-alpha-2026-12-17.tgz", "63f4d0babb0b7669fb53ff5155dab1557f8ca33bee17bb0478d4771d0bfd8931", "package/", "", "node_modules/playwright", false},
		{"https://registry.npmjs.org/playwright-core/-/playwright-core-1.67.0-alpha-2026-12-17.tgz", "4cd0cba24275f0d7fbda71e441642005e8f7f0fc937f09ed7bf3d53c5ed899f1", "package/", "", "node_modules/playwright-core", false},
		{"https://cdn.playwright.dev/builds/firefox/1588/firefox-ubuntu-24.04.zip", "04df2e3b01c26f1a279c6ec133130f00206e37a7e156c0b9cf4040d9c020a762", "firefox/", "", "browser", false},
	},
	nil, // Burp runs its own server; see burpEndpoint.
	interactshPackages,
}

var bundleNames = []string{"engram-3.7.2", "codegraph-1.6.2", "playwright-0.0.88", "", "interactsh-0.1.1"}
var bundleExecutables = []string{"engram", "bin/codegraph", "bin/node", "", "bin/python3.12"}

type fetchArchive func(context.Context, mcpArchive) (io.ReadCloser, error)

// sized is a download whose length the server announced.
type sized struct {
	io.ReadCloser
	size int64
}

// meter reports how much of a download was read.
type meter struct {
	io.ReadCloser
	read, size int64
	report     func(read, size int64)
}

func (m *meter) Read(b []byte) (int, error) {
	n, err := m.ReadCloser.Read(b)
	m.read += int64(n)
	m.report(m.read, m.size)
	return n, err
}

// metered counts the archives of one package and the bytes of each.
func metered(fetch fetchArchive, archives int, report func(part float64, detail string)) fetchArchive {
	started := 0
	return func(ctx context.Context, a mcpArchive) (io.ReadCloser, error) {
		src, err := fetch(ctx, a)
		if err != nil {
			return nil, err
		}
		done, size := started, int64(0)
		started++
		if s, ok := src.(sized); ok {
			size = s.size
		}
		return &meter{src, 0, size, func(read, size int64) {
			part, detail := 0.0, fmt.Sprintf("downloading %d of %d", done+1, archives)
			if size > 0 {
				part = min(1, float64(read)/float64(size))
			}
			if size >= 1<<20 {
				detail += fmt.Sprintf(", %d of %d MB", read>>20, size>>20)
			} else if size <= 0 {
				detail += fmt.Sprintf(", %d MB", read>>20)
			}
			report((float64(done)+part)/float64(archives), detail)
		}}, nil
	}
}

func publicArchive(ctx context.Context, a mcpArchive) (io.ReadCloser, error) {
	client := http.Client{Timeout: 20 * time.Minute, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		u := r.URL
		origin, _ := url.Parse(a.url)
		if len(via) > 4 || u.Scheme != "https" || u.User != nil || (u.Host != origin.Host && !(origin.Host == "github.com" && u.Host == "release-assets.githubusercontent.com")) {
			return errors.New("unexpected archive redirect")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", a.url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("public archive unavailable")
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("public archive: HTTP %d", resp.StatusCode)
	}
	return sized{resp.Body, resp.ContentLength}, nil
}

func unpackMCP(ctx context.Context, root string, a mcpArchive, fetch fetchArchive) error {
	src, err := fetch(ctx, a)
	if err != nil {
		return err
	}
	defer src.Close()
	f, err := os.CreateTemp(root, ".download-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(src, 140<<20+1))
	if err != nil {
		if diskFull(root, err) {
			return err
		}
		return errors.New("download interrupted; run the installation again")
	}
	if n > 140<<20 || fmt.Sprintf("%x", h.Sum(nil)) != a.digest {
		return errors.New("archive integrity check failed")
	}
	if strings.HasSuffix(a.url, ".zip") || strings.HasSuffix(a.url, ".whl") {
		z, err := zip.NewReader(f, n)
		if err != nil {
			return err
		}
		var size uint64
		for _, entry := range z.File {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if entry.FileInfo().IsDir() {
				continue
			}
			name, ok := strings.CutPrefix(entry.Name, a.prefix)
			if !ok || !filepath.IsLocal(name) || path.Clean(name) != name || !entry.Mode().IsRegular() || entry.UncompressedSize64 > 384<<20 {
				return errors.New("unexpected browser archive member")
			}
			size += entry.UncompressedSize64
			if size > 512<<20 {
				return errors.New("browser archive too large")
			}
			dest := filepath.Join(root, a.dest, name)
			if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
				return err
			}
			src, err := entry.Open()
			if err != nil {
				return err
			}
			mode := os.FileMode(0600)
			if entry.Mode()&0111 != 0 {
				mode = 0700
			}
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
			if err != nil {
				src.Close()
				return err
			}
			n, err := io.Copy(out, io.LimitReader(src, int64(entry.UncompressedSize64)+1))
			src.Close()
			cerr := out.Close()
			if err != nil || n != int64(entry.UncompressedSize64) {
				return errors.New("incomplete browser archive")
			}
			if cerr != nil {
				return cerr
			}
		}
		return nil
	}
	if _, err = f.Seek(0, 0); err != nil {
		return err
	}
	g, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer g.Close()
	tr := tar.NewReader(io.LimitReader(g, 512<<20))
	count := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ent, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if !strings.HasPrefix(ent.Name, a.prefix) {
			continue
		}
		name := strings.TrimPrefix(ent.Name, a.prefix)
		if name == "" || (a.only != "" && name != a.only) || ent.Typeflag == tar.TypeDir {
			continue
		}
		if a.skipLinks && (ent.Typeflag == tar.TypeSymlink || ent.Typeflag == tar.TypeLink) {
			continue
		}
		if ent.Typeflag != tar.TypeReg || !filepath.IsLocal(name) || path.Clean(name) != name || ent.Size > 256<<20 || count >= 15000 {
			return errors.New("unexpected archive member")
		}
		target := filepath.Join(root, a.dest, name)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0600)
		if ent.Mode&0111 != 0 {
			mode = 0700
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.CopyN(out, tr, ent.Size)
		closeErr := out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		count++
	}
	if count == 0 {
		return errors.New("empty distribution")
	}
	return nil
}

func installedBundle(base string, i int) bool {
	root := filepath.Join(base, bundleNames[i])
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return false
	}
	marker, err := readMCPFile(root, ".adam-version")
	if err != nil || string(marker) != mcpPackages[i][0].digest {
		return false
	}
	exe, err := os.Lstat(filepath.Join(root, bundleExecutables[i]))
	return err == nil && exe.Mode().IsRegular() && exe.Mode().Perm()&0100 != 0
}

// packageChange says what installMCP is about to do with one package.
func packageChange(base string, i int) (version, did string) {
	at := strings.LastIndex(bundleNames[i], "-") + 1
	version = bundleNames[i][at:]
	if installedBundle(base, i) {
		return version, upToDate
	}
	if earlier, _ := filepath.Glob(filepath.Join(base, bundleNames[i][:at]+"*")); len(earlier) != 0 {
		return version, "updated"
	}
	return version, "installed"
}

// diskFull also looks at the file system: some extraction errors do not carry
// their cause.
func diskFull(dir string, err error) bool {
	var st unix.Statfs_t
	return errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) ||
		unix.Statfs(dir, &st) == nil && st.Bavail*uint64(st.Bsize) < 4<<20
}

func installMCP(ctx context.Context, base string, i int, fetch fetchArchive) error {
	if installedBundle(base, i) {
		return nil
	}
	dest := filepath.Join(base, bundleNames[i])
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return errors.New("unrecognized dependency directory; preserved")
	}
	tmp, err := os.MkdirTemp(base, ".provision-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, a := range mcpPackages[i] {
		if err := unpackMCP(ctx, tmp, a, fetch); err != nil {
			if diskFull(base, err) {
				return errors.New("not enough disk space; free about 1 GB and run the installation again")
			}
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, ".adam-version"), []byte(mcpPackages[i][0].digest), 0600); err != nil {
		return err
	}
	return unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE)
}
