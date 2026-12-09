package main

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
)

type records interface {
	List() ([]core.Summary, error)
	Get(string) (core.Engagement, error)
	Create(core.Engagement) error
}
type engagementFlow struct {
	store                             records
	display                           *reviewDisplay
	cards                             *cardLab
	evidence                          *evidenceLab
	now                               func() time.Time
	screen, notice, input, target     string
	index, scroll                     int
	more                              bool
	items                             []core.Summary
	form                              engagementForm
	record                            core.Engagement
	result                            core.Decision
	saveTitle, saveAction, saveDetail string
}

func visualReview(screen string) bool {
	return screen == "review" || screen == "card-review" || screen == "ev-review" || screen == "ev-role-review"
}

func (f *engagementFlow) show(screen string) {
	if visualReview(f.screen) || visualReview(screen) {
		f.display.reset()
	}
	f.screen, f.notice, f.scroll = screen, "", 0
}
func (f *engagementFlow) list() {
	f.show("list")
	f.index = 0
	items, err := f.store.List()
	f.items = items
	var rejected engagementstore.RejectedEntries
	if errors.As(err, &rejected) {
		f.notice = rejected.Error()
		return
	}
	if err != nil {
		f.items = nil
		f.show("error")
		f.notice = "Cannot read private engagement state. No record was selected."
	}
}
func (f *engagementFlow) load(id string) bool {
	e, err := f.store.Get(id)
	if err != nil {
		f.record = core.Engagement{}
		f.show("error")
		f.notice = "Record unavailable or invalid. Evaluation denied."
		return false
	}
	f.record = e
	return true
}
func (f engagementFlow) editing() bool {
	return f.screen == "edit" || f.screen == "target" || f.screen == "method" || f.screen == "ev-input"
}

func (f *engagementFlow) appendText(s string) {
	if s == "" {
		return
	}
	if len(s) > 1024-len(f.input) || !utf8.ValidString(s) || strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		f.notice = "Input rejected: use one printable line of up to 1024 bytes."
		return
	}
	f.input += s
	f.notice = ""
}

func (f *engagementFlow) editKey(v tea.KeyPressMsg) {
	switch v.String() {
	case "esc":
		if f.screen == "ev-input" {
			f.show("ev-form")
		} else if f.screen == "edit" {
			f.show("form")
		} else {
			f.show("record")
		}
	case "ctrl+u":
		f.input = ""
	case "backspace":
		_, n := utf8.DecodeLastRuneInString(f.input)
		f.input = f.input[:len(f.input)-n]
	case "enter":
		switch f.screen {
		case "ev-input":
			f.evidence.form[f.evidence.field] = f.input
			f.show("ev-form")
		case "edit":
			f.form.fields[f.index] = f.input
			f.show("form")
		case "target":
			f.target = f.input
			f.input = ""
			f.show("method")
		case "method":
			if f.load(f.record.ID) {
				f.result = core.Evaluate(&f.record, core.Request{EngagementID: f.record.ID, Target: f.target, Method: f.input}, f.now())
				f.show("decision")
			}
		}
	default:
		f.appendText(v.Text)
	}
}
func (f *engagementFlow) key(v tea.KeyPressMsg, w, h int) bool {
	k := v.String()
	if k == "ctrl+c" || k == "ctrl+d" {
		return true
	}
	if f.editing() {
		f.editKey(v)
		return false
	}
	if k == "q" {
		return true
	}
	if f.evidence != nil && f.evidenceKey(k, w, h) {
		return false
	}
	if f.cards != nil && f.cardKey(k, w, h) {
		return false
	}
	if k == "esc" {
		switch f.screen {
		case "list", "error", "save-error":
			f.show("")
		case "form", "review", "record":
			f.list()
		case "details", "decision":
			f.show("record")
		}
		return false
	}
	if k == "up" || k == "down" || k == "j" || k == "k" {
		d := 1
		if k == "up" || k == "k" {
			d = -1
		}
		switch f.screen {
		case "form":
			f.index = max(0, min(f.count()-1, f.index+d))
		case "list":
			f.index = max(0, min(len(f.items)-1, f.index+d))
		case "review":
			f.notice = ""
			f.scroll = max(0, min(f.maxScroll(w, h), f.display.scrollLimit(), f.scroll+d))
		default:
			f.scroll = max(0, min(f.maxScroll(w, h), f.scroll+d))
		}
		return false
	}
	switch f.screen {
	case "list":
		switch {
		case k == "c":
			f.form = sampleForm(f.now())
			f.index = 0
			f.more = false
			f.show("form")
		case k == "enter" && len(f.items) > 0:
			if f.load(f.items[f.index].ID) {
				f.show("record")
			}
		}
	case "form":
		switch k {
		case "enter":
			f.input = f.form.fields[f.index]
			f.show("edit")
		case "d":
			f.more = !f.more
			f.index = min(f.index, f.count()-1)
		case "r":
			e, err := f.form.build(f.now())
			if err != nil {
				f.notice = err.Error()
				return false
			}
			f.record = e
			f.show("review")
		}
	case "review":
		if k == "b" {
			f.show("form")
			return false
		}
		if k != "a" && k != "y" {
			return false
		}
		if !f.reviewPresented(w, h) {
			f.notice = reviewHint
			return false
		}
		e := f.record
		if k == "a" {
			if e.Reference == "" {
				f.notice = "Approval needs an authorization reference."
				return false
			}
			e.Status = "approved"
			e.Authorization = "declared"
		}
		if err := f.store.Create(e); err != nil {
			f.show("save-error")
			f.saveTitle, f.saveAction = "Save failed", "No pending cleanup reported. Check the cause before retrying."
			switch {
			case errors.Is(err, engagementstore.ErrCleanupPending):
				f.saveTitle, f.saveAction = "Save failed: cleanup due", "Inspect the named resource before retrying."
			case errors.Is(err, engagementstore.ErrSyncUnconfirmed):
				f.saveTitle, f.saveAction = "Save unconfirmed", "Inspect the private state before retrying; a resource was published but its durability is uncertain."
			}
			f.saveDetail = strings.Map(func(r rune) rune {
				if r == '\n' || unicode.IsPrint(r) {
					return r
				}
				return '�'
			}, err.Error())
			return false
		}
		f.record = e
		f.show("record")
		f.notice = "Engagement saved"
	case "record":
		switch k {
		case "d":
			f.show("details")
		case "e":
			f.input = ""
			f.show("target")
		}
	case "decision":
		if k == "e" {
			f.input = ""
			f.show("target")
		}
	}
	return false
}
func (f engagementFlow) count() int {
	if f.more {
		return fieldCount
	}
	return restrictField
}
