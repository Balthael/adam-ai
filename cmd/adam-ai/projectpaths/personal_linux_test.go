package projectpaths

import (
	"os"
	"path/filepath"
	"testing"
)

// A folder made with umask 0002 works at once for the user's servers, but only
// inside HOME and when nobody else belongs to the account's group.
func TestOpenPersonalAcceptsNewFolders(t *testing.T) {
	alone := accountGroup
	t.Cleanup(func() { accountGroup = alone })
	for _, tc := range []struct {
		name             string
		home, client, ws os.FileMode
		alone, want      bool
	}{
		{"umask 0002", 0700, 0775, 0775, true, true},
		{"umask 0022", 0755, 0755, 0755, false, true},
		{"private", 0700, 0700, 0700, false, true},
		{"group with other members", 0700, 0755, 0775, false, false},
		{"parent shared with a group", 0700, 0775, 0755, false, false},
		{"writable by everyone", 0700, 0755, 0777, true, false},
		{"set-group-ID folder", 0700, 0755, 0775 | os.ModeSetgid, true, false},
		{"HOME stays strict", 0775, 0755, 0755, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, err := os.MkdirTemp("/tmp", "adam-personal-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(home) })
			ws := filepath.Join(home, "clients", "acme")
			if err := os.MkdirAll(ws, 0700); err != nil {
				t.Fatal(err)
			}
			for path, mode := range map[string]os.FileMode{home: tc.home, filepath.Dir(ws): tc.client, ws: tc.ws} {
				if err := os.Chmod(path, mode); err != nil {
					t.Fatal(err)
				}
			}
			accountGroup = func() bool { return tc.alone }
			r, err := OpenPersonal(ws, home, "", "")
			if err == nil {
				if err := r.Check(); err != nil {
					t.Error("changed without a change:", err)
				}
				r.Close()
			}
			if (err == nil) != tc.want {
				t.Fatal("OpenPersonal:", err)
			}
			strict, err := Open(ws, home, "", "")
			if err == nil {
				strict.Close()
			}
			if wide := (tc.home|tc.client|tc.ws)&0022 != 0; (err == nil) == wide {
				t.Fatal("Open must stay strict:", err)
			}
		})
	}
}
