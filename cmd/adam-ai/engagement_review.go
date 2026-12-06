package main

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// Offsets are meaningful only for these exact rows and terminal dimensions.
type reviewPage struct {
	rows                     string
	w, h, first, past, count int
}

type reviewDisplay struct {
	mu      sync.Mutex
	size    func() (int, int, error)
	page    reviewPage
	through int // contiguous prefix delivered to the terminal
	serial  uint64
	title   string
}

func (d *reviewDisplay) reset() {
	if d != nil {
		d.mu.Lock()
		d.page, d.title, d.through = reviewPage{}, "", 0
		d.mu.Unlock()
	}
}

func (d *reviewDisplay) propose(p reviewPage) (title string, offer bool) {
	if d == nil {
		return "", false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.page != p {
		if p.rows != d.page.rows || p.w != d.page.w || p.h != d.page.h {
			d.through = 0
		}
		d.page = p
		d.serial++
		d.title = fmt.Sprintf("Adam-AI · Review %d", d.serial)
	}
	return d.title, p.first <= d.through && max(p.past, d.through) == p.count
}

func (d *reviewDisplay) sameSize() bool {
	w, h, err := d.size()
	return err == nil && w == d.page.w && h == d.page.h
}

func (d *reviewDisplay) allowed(p reviewPage) bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return p.count > 0 && d.page == p && d.through == p.count && d.sameSize()
}

func (d *reviewDisplay) scrollLimit() int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.through
}

// Bubble Tea can replace a pending View without flushing it. Its per-view
// title is emitted with the screen diff in the same write. Only acknowledge
// that identified frame, not arbitrary output, timers, or input events.
type reviewOutput struct {
	term.File
	display *reviewDisplay
}

func (out reviewOutput) Write(b []byte) (int, error) {
	d := out.display
	d.mu.Lock()
	defer d.mu.Unlock()
	tagged := d.title != "" && bytes.Contains(b, []byte(ansi.SetWindowTitle(d.title))) && d.sameSize()
	n, err := out.File.Write(b)
	if tagged && err == nil && n == len(b) && d.sameSize() && d.page.first <= d.through {
		d.through = max(d.through, d.page.past)
	}
	return n, err
}
