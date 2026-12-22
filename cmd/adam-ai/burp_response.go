package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

var evidenceLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// Read only an operator-supplied header section. Neither the parser's error
// strings nor arbitrary header names/values are safe to print.
func burpCookieEvidence(id, name string, in io.Reader, out, errs io.Writer) int {
	if !evidenceLabel.MatchString(id) || !evidenceLabel.MatchString(name) {
		fmt.Fprintln(errs, "Adam-AI: ID o nombre de cookie no admitido.")
		return 2
	}
	line, ok := selectedCookieField(in, name)
	if !ok {
		fmt.Fprintln(errs, "Adam-AI: se requiere una respuesta HTTP/1.x con cabeceras completas y un único campo de cookie compatible.")
		return 1
	}
	if _, err := fmt.Fprintf(out, "%s: Set-Cookie: %s\n", id, line); err != nil {
		fmt.Fprintln(errs, "Adam-AI: no se pudo escribir la salida.")
		return 1
	}
	return 0
}

func selectedCookieField(in io.Reader, name string) (string, bool) {
	// Do not parse or drain the message body. The bound also covers a missing
	// terminator, including an accidentally supplied project or history export.
	reader := bufio.NewReader(io.LimitReader(in, 64<<10))
	var header strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			return "", false
		}
		if line == "\r\n" || line == "\n" {
			header.WriteString(line)
			break
		}
		if header.Len() != 0 {
			// A malformed name must not disappear from the duplicate-field check.
			key, _, ok := strings.Cut(line, ":")
			if !ok || strings.ContainsAny(key, " \t") {
				return "", false
			}
		}
		header.WriteString(line)
	}
	r, err := http.ReadResponse(bufio.NewReader(strings.NewReader(header.String())), nil)
	if err != nil {
		return "", false
	}
	defer r.Body.Close()
	if r.ProtoMajor != 1 || r.StatusCode < 200 || r.StatusCode > 599 {
		return "", false
	}
	var selected string
	for _, raw := range r.Header.Values("Set-Cookie") {
		c, err := http.ParseSetCookie(raw)
		if err != nil {
			return "", false
		}
		parts := strings.Split(raw, ";")
		// A comma-joined cookie field can hide another cookie with the same
		// name. A well-formed Expires date is the supported comma exception.
		for _, p := range parts {
			if strings.Contains(p, ",") {
				k, v, _ := strings.Cut(strings.TrimSpace(p), "=")
				if _, err := http.ParseTime(v); err != nil || !strings.EqualFold(k, "Expires") {
					return "", false
				}
			}
		}
		if c.Name != name {
			continue
		}
		if selected != "" {
			return "", false
		}
		selected = name + "=[redacted]"
		seen := map[string]bool{}
		for _, p := range parts[1:] {
			k, v, hasValue := strings.Cut(strings.TrimSpace(p), "=")
			key := strings.ToLower(k)
			if seen[key] {
				return "", false
			}
			seen[key] = true
			switch key {
			case "secure", "httponly", "partitioned":
				if hasValue {
					return "", false
				}
			case "path", "domain", "samesite", "max-age", "expires", "priority":
				if !hasValue || strings.TrimSpace(v) == "" {
					return "", false
				}
			default:
				return "", false // Never silently omit an attribute or echo unknown text.
			}
			selected += "; " + k
			if hasValue {
				selected += "=[redacted]"
			}
		}
	}
	return selected, selected != ""
}
