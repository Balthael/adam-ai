package native

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPassiveDiscovery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	marker := filepath.Join(dir, "ran")
	for _, name := range []string{"curl", "netexec", "burpsuite"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n: > '"+marker+"'\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a, b := Discover(context.Background()), Discover(context.Background())
	if len(a) != 7 || !reflect.DeepEqual(a, b) {
		t.Fatalf("unstable inventory: %#v", a)
	}
	for _, item := range a {
		want := item.Provider == "curl" || item.Provider == "NetExec" || item.Provider == "Burp Suite"
		if item.Provider == "Burp Suite" && (item.Operation != "none" || item.Permission != "none" || item.Approval != "Not approvable") {
			t.Fatal("detecting Burp must not offer an operation")
		}
		if item.Detected != want || item.Compatibility != "not verified" || item.Available ||
			item.Pending != (item.Provider != "curl") {
			t.Fatalf("%+v", item)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("passive inventory executed a program")
	}
}

func TestQualifiedStatesAreDistinct(t *testing.T) {
	o := Observation{Capability: Catalog()[0], Detected: true, Compatibility: "not verified"}
	for _, tc := range []struct {
		platform, digest string
		ready            bool
		want             string
	}{
		{"unsupported", CurlDigest, false, "not compatible"},
		{"linux/amd64/ubuntu", "other", false, "not compatible"},
		{"linux/amd64/ubuntu", CurlDigest, false, "compatible; isolated lab required"},
		{"linux/amd64/ubuntu", CurlDigest, true, "available for controlled execution"},
	} {
		got := o.classify(tc.platform, tc.digest, tc.ready)
		if !strings.Contains(got.Status(), tc.want) || got.Available != tc.ready {
			t.Fatalf("got %s; want %s", got.Status(), tc.want)
		}
	}
}
