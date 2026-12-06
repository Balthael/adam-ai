package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type frameFile struct {
	*os.File
	buf   bytes.Buffer
	short bool
	fail  bool
}

func (f *frameFile) Write(p []byte) (int, error) {
	if f.fail {
		return 0, errors.New("terminal closed")
	}
	if f.short {
		return len(p) - 1, nil
	}
	return f.buf.Write(p)
}

// Render via the menu, then deliver its per-frame title as the renderer does.
// Unit tests can choose not to flush, or to deliver a stale or partial write.
func presentReview(t *testing.T, f *engagementFlow, w, h int) {
	t.Helper()
	f.display = &reviewDisplay{size: func() (int, int, error) { return w, h, nil }}
	v := (menu{eng: *f, width: w, height: h}).View()
	if !strings.Contains(v.Content, "Y Save draft") {
		t.Fatal("expected single-frame review:", v.Content)
	}
	out := reviewOutput{new(frameFile), f.display}
	if _, err := out.Write([]byte(ansi.SetWindowTitle(v.WindowTitle))); err != nil {
		t.Fatal(err)
	}
}

func TestReviewRequiresDeliveredRows(t *testing.T) {
	w, h := 35, 9
	d := &reviewDisplay{size: func() (int, int, error) { return w, h, nil }}
	file := new(frameFile)
	out := reviewOutput{file, d}
	first := reviewPage{"material", w, h, 0, 3, 8}
	last := reviewPage{"material", w, h, 5, 8, 8}
	write := func(title string) { t.Helper(); _, _ = out.Write([]byte(ansi.SetWindowTitle(title))) }
	old, _ := d.propose(first)
	tag, offer := d.propose(last)
	write(old)
	write(tag)
	if offer || d.scrollLimit() != 0 || d.allowed(last) {
		t.Fatal("queued or discontiguous frame counted")
	}
	tag, _ = d.propose(first)
	file.short = true
	write(tag)
	file.short = false
	file.fail = true
	write(tag)
	file.fail = false
	h--
	write(tag)
	h++
	if d.scrollLimit() != 0 {
		t.Fatal("partial, failed or mismatched write counted")
	}
	write(tag)
	middle := first
	middle.first, middle.past = 2, 6
	tag, _ = d.propose(middle)
	write(tag)
	tag, offer = d.propose(last)
	if !offer || d.allowed(last) {
		t.Fatal("confirmation not bound to delivery of the final frame")
	}
	write(tag)
	if !d.allowed(last) {
		t.Fatal("all rows delivered")
	}
	last.rows = "edited material"
	if d.allowed(last) {
		t.Fatal("changed content retained approval")
	}
	d.reset()
	write(tag)
	if d.allowed(last) || d.scrollLimit() != 0 {
		t.Fatal("old frame survived reset")
	}
}

// Beyond the layout's 96-column cap, the receipt still binds the physical TTY.
func TestReviewWideTerminalNeedsDeliveredFrame(t *testing.T) {
	store := new(testRecords)
	f := engagementFlow{store: store, now: func() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }}
	f.list()
	key := func(r rune) { f.key(tea.KeyPressMsg{Code: r, Text: string(r)}, 120, 48) }
	for _, r := range "cra" {
		key(r)
	}
	if len(store.entries) != 0 {
		t.Fatal("approved before any delivered frame")
	}
	presentReview(t, &f, 120, 48)
	key('a')
	if len(store.entries) != 1 || store.entries[0].Status != "approved" {
		t.Fatal("delivered wide review not accepted")
	}
}
