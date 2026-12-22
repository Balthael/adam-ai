package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBurpResponseEvidence(t *testing.T) {
	const response = "HTTP/1.1 200 OK\r\nX-Private: sensitive\r\n"
	const field = "Set-Cookie: demo=sensitive; Path=/private; Secure"
	for _, tc := range []struct{ name, input, want string }{
		{"before", response + field + "\r\n\r\nsensitive body", "B1: Set-Cookie: demo=[redacted]; Path=[redacted]; Secure\n"},
		{"after", response + field + "; HttpOnly\r\n\r\n", "B1: Set-Cookie: demo=[redacted]; Path=[redacted]; Secure; HttpOnly\n"},
		{"duplicate", response + field + "\r\n" + field + "; HttpOnly\r\n\r\n", ""},
		{"malformed field name", response + field + "\r\nSet-Cookie : demo=other\r\n\r\n", ""},
		{"empty attribute value", response + field + "; SameSite=\r\n\r\n", ""},
		{"truncated", response + field + "\r\n", ""},
		{"request not response", "GET / HTTP/1.1\r\n" + field + "\r\n\r\n", ""},
		{"missing cookie", response + "\r\n", ""},
		{"unrecognized attribute", response + field + "; sensitive\r\n\r\n", ""},
		{"joined fields", response + field + ", demo=sensitive; HttpOnly\r\n\r\n", ""},
		{"case-insensitive duplicate field", response + field + "\r\nset-cookie: demo=sensitive\r\n\r\n", ""},
		{"folded field", response + field + ";\r\n HttpOnly\r\n\r\n", ""},
		{"duplicate attribute", response + field + "; secure\r\n\r\n", ""},
		{"http2 rendering", "HTTP/2 200\r\n" + field + "\r\n\r\n", ""},
		{"other cookies excluded", response + "Set-Cookie: other=sensitive\r\n" + field + "\r\n\r\n", "B1: Set-Cookie: demo=[redacted]; Path=[redacted]; Secure\n"},
		{"oversized headers", response + "X-Large: " + strings.Repeat("x", 65536) + "\r\n" + field + "\r\n\r\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "response.http")
			if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			old := os.Stdin
			os.Stdin = f
			defer func() { os.Stdin = old }()
			var out, errs bytes.Buffer
			code := run([]string{"--burp-cookie-evidence", "B1", "demo"}, &out, &errs)
			if out.String() != tc.want || (tc.want == "" && (code != 1 || errs.Len() == 0)) ||
				(tc.want != "" && (code != 0 || errs.Len() != 0)) || strings.Contains(errs.String(), "sensitive") {
				t.Fatalf("unexpected output or status: code %d, stdout %q, stderr %q", code, out.String(), errs.String())
			}
		})
	}
}
