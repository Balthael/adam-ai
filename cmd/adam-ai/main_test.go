package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{[]string{"--help"}, 0, "adam-ai [preview]"},
		{[]string{"--version"}, 0, "Adam-AI v0.1.6-preview.12\n"},
		{[]string{"install"}, 2, "no admitidos"},
		{[]string{"sync"}, 2, "no admitidos"},
		{[]string{"preview", "--yes"}, 2, "no admitidos"},
		{[]string{"--version", "shell"}, 2, "no admitidos"},
	} {
		t.Run(strings.Join(tc.args, "_"), func(t *testing.T) {
			var out, errs bytes.Buffer
			code := run(tc.args, &out, &errs)
			primary, other := out.String(), errs.String()
			if tc.code != 0 {
				primary, other = other, primary
			}
			if code != tc.code || other != "" || !strings.Contains(primary, tc.text) || strings.Contains(primary, "Detectado:") {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, &out, &errs)
			}
		})
	}
}

func TestCorePreview(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux preview")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	bin := filepath.Join(dir, "opencode")
	for _, tc := range []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"absent", 0, "No se encontró"},
		{"not executable", 0644, "No se encontró"},
		{"executable", 0755, "encontrado en PATH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mode != 0 {
				if err := os.WriteFile(bin, []byte("not a runnable program\n"), tc.mode); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(bin, tc.mode); err != nil {
					t.Fatal(err)
				}
			}
			var out, errs, defaultOut bytes.Buffer
			if run([]string{"preview"}, &out, &errs) != 0 || run(nil, &defaultOut, &errs) != 0 || errs.Len() != 0 || out.String() != defaultOut.String() {
				t.Fatalf("stdout=%q default=%q stderr=%q", &out, &defaultOut, &errs)
			}
			for _, want := range []string{"Adam-AI", "Linux", runtime.GOARCH, tc.want, "Core previsto", "Engram", "Analyst", "Reviewer", "Engagement Intake", "Evidence Review", "No verificado", "ninguno"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q in %q", want, &out)
				}
			}
		})
	}
}
