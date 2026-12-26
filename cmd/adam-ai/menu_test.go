package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gentleman-programming/gentle-ai/v5/internal/catalog"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

func TestMenuViewports(t *testing.T) {
	observed := observation{system.PlatformIdentity{OS: "linux", Arch: "amd64", Distribution: "arch"}, true, catalog.AdamCorePreview()}
	for _, size := range [][2]int{{90, 28}, {42, 15}, {24, 8}, {18, 6}} {
		w, h := size[0], size[1]
		m := menu{}
		for i, name := range options {
			frame := ansi.Strip(m.view(observed, w, h))
			lines := strings.Split(frame, "\n")
			if len(lines) > h {
				t.Fatalf("%dx%d: too many rows: %q", w, h, frame)
			}
			for _, line := range lines {
				if lg.Width(line) > w {
					t.Fatalf("%dx%d: %q is too wide", w, h, line)
				}
			}
			if !strings.Contains(frame, fmt.Sprintf("> %d. %s", i+1, strings.Fields(name)[0])) {
				t.Fatalf("selection %d not visible at %dx%d: %q", i, w, h, frame)
			}
			m.input("down")
		}
	}
}

func TestConfiguratorSurface(t *testing.T) {
	m := menu{}
	want := []string{"Start installation", "Advanced setup", "Manage installation", "Advanced diagnostics", "About", "Quit"}
	if !slices.Equal(m.names(), want) {
		t.Fatalf("normal navigation: got %q, want %q", m.names(), want)
	}
	if m.input("8") || m.page != 0 || m.eng.screen != "" {
		t.Fatal("a lab-only shortcut opened a product page")
	}
	if !m.input("6") {
		t.Fatal("Quit did not exit")
	}
}

func TestMenuReadOnlyPages(t *testing.T) {
	o := observation{system.PlatformIdentity{OS: "linux", Arch: "arm64", Distribution: "kali"}, false, []catalog.Component{{ID: "example", Name: "Example catalog entry"}}}
	for i, want := range []string{"OpenCode", "OpenCode", "Manage installation", "kali", "MIT"} {
		m := menu{}
		if m.input(string(rune('1' + i))) {
			t.Fatal("navigation exited")
		}
		view := m.view(o, 90, 28)
		if !strings.Contains(view, want) || !strings.Contains(view, "CONFIGURATOR") {
			t.Errorf("page %d: %q", i+1, view)
		}
		m.input("back")
		if m.page != 0 {
			t.Fatal("back did not return to menu")
		}
	}
}

func TestHomeShowsLiveContext(t *testing.T) {
	o := observation{system.PlatformIdentity{OS: "linux", Arch: "amd64", Distribution: "arch"}, false, catalog.AdamCorePreview()}
	m := menu{}
	first := m.view(o, 90, 28)
	if !strings.Contains(first, "NAVIGATION") || !strings.Contains(first, "CONTEXT") || !strings.Contains(first, "Start installation") {
		t.Fatalf("missing navigation or setup context: %s", first)
	}
	m.input("down")
	m.input("down")
	next := m.view(o, 90, 28)
	if next == first || !strings.Contains(next, "owned") || strings.Contains(next, "Review one plan") {
		t.Fatalf("moving focus did not replace the context with the observed platform: %s", next)
	}
}

func TestScrollReversesImmediatelyAtEnd(t *testing.T) {
	var model tea.Model = menu{observed: observation{core: catalog.AdamCorePreview()}}
	send := func(msg tea.Msg) {
		t.Helper()
		next, cmd := model.Update(msg)
		if cmd != nil {
			t.Fatal("reading a page must not start a command")
		}
		model = next
	}
	send(tea.WindowSizeMsg{Width: 24, Height: 8})
	press := func(r rune) { send(tea.KeyPressMsg{Code: r, Text: string(r)}) }
	press('4')
	for range 50 {
		press('j')
	}
	bottom := model.View().Content
	press('k')
	if model.View().Content == bottom {
		t.Fatal("one up key at the end must scroll back immediately")
	}
}
