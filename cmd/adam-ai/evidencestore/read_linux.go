package evidencestore

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

var errSizeLimit = errors.New("file exceeds the 4 MiB evidence limit")

type fileStamp struct {
	device, inode, links uint64
	uid, mode            uint32
	size                 int64
	changed, modified    unix.Timespec
}

func stampOf(st unix.Stat_t) fileStamp {
	return fileStamp{uint64(st.Dev), st.Ino, uint64(st.Nlink), st.Uid, st.Mode, st.Size, st.Ctim, st.Mtim}
}

func fdPath(f *os.File) string {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(f.Fd()), 10)
}

// Pin the inode with O_PATH before opening it for I/O. A file-type check
// followed by openat of the name could still open a replacement device.
func openRegular(parent *os.File, name string, private bool) (*os.File, fileStamp, error) {
	node, err := openChild(parent, name, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC)
	if err != nil {
		return nil, fileStamp{}, err
	}
	defer node.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(node.Fd()), &st); err != nil {
		return nil, fileStamp{}, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 || st.Uid != uint32(os.Geteuid()) ||
		st.Mode&0022 != 0 || private && st.Mode&07777 != 0600 || st.Size < 0 {
		return nil, fileStamp{}, errUnsafeEntry
	}
	want := stampOf(st)
	// This is a kernel-generated link to our live descriptor, not a link
	// supplied by the source or metadata. Without procfs, fail closed.
	// The owner check above permits reading without altering the timestamps.
	fd, err := unix.Open(fdPath(node), unix.O_RDONLY|unix.O_NOATIME|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fileStamp{}, fmt.Errorf("cannot reopen pinned regular file: %v", err)
	}
	f := os.NewFile(uintptr(fd), name)
	if err := checkFile(f, parent, name, want); err != nil {
		f.Close()
		return nil, fileStamp{}, err
	}
	return f, want, nil
}

func checkFile(file, parent *os.File, name string, want fileStamp) error {
	var st unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &st); err != nil {
		return err
	}
	if stampOf(st) != want {
		return errSourceChanged
	}
	if err := unix.Fstatat(int(parent.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return errSourceChanged
	}
	if stampOf(st) != want {
		return errSourceChanged
	}
	return nil
}

type artifactReader struct {
	file, parent *os.File
	name         string
	stamp        fileStamp
}

func (s *Store) openSource(path string) (artifactReader, error) {
	if s.project != nil {
		return s.openProjectSource(path)
	}
	lab, err := s.openLab()
	if err != nil {
		return artifactReader{}, err
	}
	d, err := openDirectory(lab, "workspace", true)
	lab.Close()
	if err != nil {
		return artifactReader{}, err
	}
	parts := strings.Split(path, "/")
	for _, name := range parts[:len(parts)-1] {
		next, err := openDirectory(d, name, false)
		d.Close()
		if err != nil {
			return artifactReader{}, err
		}
		d = next
	}
	name := parts[len(parts)-1]
	f, stamp, err := openRegular(d, name, false)
	if err != nil {
		d.Close()
		return artifactReader{}, err
	}
	return artifactReader{f, d, name, stamp}, nil
}

func (a artifactReader) close() {
	a.file.Close()
	a.parent.Close()
}

func (a artifactReader) digest(out io.Writer) (string, error) {
	if a.stamp.size > MaxArtifactSize {
		return "", errSizeLimit
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, hash), io.LimitReader(a.file, MaxArtifactSize+1))
	if err != nil {
		return "", err
	}
	if n != a.stamp.size {
		return "", errSourceChanged
	}
	if err := checkFile(a.file, a.parent, a.name, a.stamp); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *Store) checkSource(path string, want fileStamp) error {
	fresh, err := s.openSource(path)
	if err != nil {
		return errSourceChanged
	}
	defer fresh.close()
	if fresh.stamp != want {
		return errSourceChanged
	}
	return nil
}
