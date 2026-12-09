package main

import (
	"reflect"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

type evidenceFiles interface {
	List(string) ([]string, error)
	Describe(string, string) (core.Evidence, error)
	Verify(string, string) (core.Evidence, core.IntegrityState)
}

type evidenceMemory interface {
	Save(string, string, string) error
	Recall(string, string, string) (bool, error)
}

type importPlan struct {
	subject core.Evidence
	copy    func() (core.Evidence, error)
}

type evidenceLab struct {
	roles   *roleLab
	store   evidenceFiles
	memory  evidenceMemory
	prepare func(string, string, core.EvidenceDeclaration) (importPlan, error)
	plan    importPlan
	form    [6]string
	field   int
	items   []string
	names   []string // only the current page
	at      int
	id      string
	row     core.Evidence
	state   core.IntegrityState
	message string
}

const evidencePage = 8

func (f *engagementFlow) evidenceList() {
	a := f.evidence
	f.show("ev-list")
	a.plan, a.row, a.id, a.message = importPlan{}, core.Evidence{}, "", ""
	ids, err := a.store.List(f.record.ID)
	if err != nil {
		f.evidenceError("Cannot list this engagement's private evidence.")
		return
	}
	a.items, a.at = ids, 0
	f.evidenceNames()
}

func (f *engagementFlow) evidenceNames() {
	a := f.evidence
	a.names = nil
	start := a.at / evidencePage * evidencePage
	for _, id := range a.items[start:min(len(a.items), start+evidencePage)] {
		row, err := a.store.Describe(f.record.ID, id)
		label := "Unavailable metadata"
		if err == nil {
			label = row.Name + "  /  " + row.Declared.Kind
		}
		a.names = append(a.names, label)
	}
}

func (f *engagementFlow) evidenceError(message string) {
	f.evidence.plan = importPlan{}
	f.evidence.id = ""
	f.show("ev-error")
	f.evidence.message = message
}

// Verify from the selected engagement and ID, never a path from memory.
func (f *engagementFlow) evidenceCheck() bool {
	if !f.load(f.record.ID) {
		return false
	}
	a := f.evidence
	a.row, a.state = a.store.Verify(f.record.ID, a.id)
	return true
}

func (f *engagementFlow) memoryStatus(save bool) {
	if !f.evidenceCheck() {
		return
	}
	a := f.evidence
	f.show("ev-memory")
	a.message = "Memory unavailable. Evidence stays in the local store."
	if a.state != "intact" {
		a.message = "Reference not checked: local evidence did not pass verification."
		return
	}
	if a.memory == nil {
		return
	}
	eng, id, sha := f.record.ID, a.id, a.row.SHA256
	if save && a.memory.Save(eng, id, sha) != nil {
		a.message = "Memory write unconfirmed. Evidence was not changed."
		return
	}
	found, err := a.memory.Recall(eng, id, sha)
	if err == nil {
		a.message = "No matching reference registered."
		if found {
			a.message = "Reference recovered and matched to the verified local copy."
		}
	}
}

func (f *engagementFlow) evidenceKey(key string, w, h int) bool {
	a := f.evidence
	k := strings.ToLower(key)
	if a.roles != nil && f.roleKey(k, w, h) {
		return true
	}
	if f.screen == "record" && k == "v" {
		if f.load(f.record.ID) {
			f.evidenceList()
		}
		return true
	}
	if !strings.HasPrefix(f.screen, "ev-") {
		return false
	}
	if k == "esc" {
		switch f.screen {
		case "ev-list":
			f.show("record")
		case "ev-details", "ev-memory":
			if f.evidenceCheck() {
				f.show("ev-status")
			}
		default:
			f.evidenceList()
		}
		return true
	}
	if k == "up" || k == "down" || k == "j" || k == "k" {
		d := 1
		if k == "up" || k == "k" {
			d = -1
		}
		switch f.screen {
		case "ev-list":
			prev := a.at / evidencePage
			a.at = max(0, min(len(a.items)-1, a.at+d))
			if prev != a.at/evidencePage {
				f.evidenceNames()
			}
		case "ev-form":
			a.field = max(0, min(len(a.form)-1, a.field+d))
		default:
			limit := f.maxScroll(w, h)
			if f.screen == "ev-review" {
				limit = min(limit, f.display.scrollLimit())
			}
			f.scroll = max(0, min(limit, f.scroll+d))
		}
		return true
	}
	switch f.screen {
	case "ev-list":
		switch k {
		case "i":
			a.form = [6]string{"sample.txt", "Document", "Operator-supplied synthetic artifact"}
			a.field = 0
			f.show("ev-form")
		case "enter":
			if len(a.items) > 0 {
				a.id = a.items[a.at]
				if f.evidenceCheck() {
					f.show("ev-status")
				}
			}
		}
	case "ev-form":
		switch k {
		case "enter":
			f.input = a.form[a.field]
			f.show("ev-input")
		case "r":
			if f.load(f.record.ID) {
				var err error
				a.plan, err = a.prepare(f.record.ID, a.form[0], core.EvidenceDeclaration{
					Kind: a.form[1], Provenance: a.form[2], Target: a.form[3], Task: a.form[4], Provider: a.form[5],
				})
				if err != nil {
					f.notice = "Preview refused. Check the file, size, access and declared fields."
				} else {
					f.show("ev-review")
				}
			}
		}
	case "ev-review":
		if k == "b" {
			a.plan = importPlan{}
			f.show("ev-form")
		}
		if k != "y" || a.plan.copy == nil || !f.reviewPresented(w, h) {
			break
		}
		before := f.record
		if !f.load(before.ID) {
			a.plan = importPlan{}
			break
		}
		if !reflect.DeepEqual(before, f.record) || a.plan.subject.EngagementID != f.record.ID {
			f.evidenceError("Engagement changed. Review again; no copy was made.")
			break
		}
		row, err := a.plan.copy()
		a.plan = importPlan{}
		if err != nil {
			f.evidenceError("Import not confirmed. Inspect the evidence list before retrying.")
			if row.ID != "" {
				a.id = row.ID
				a.message = "Copy published, but durability is unconfirmed. Inspect this record before retrying."
			}
			break
		}
		a.id = row.ID
		if f.evidenceCheck() {
			f.show("ev-status")
		}
	case "ev-status":
		switch k {
		case "d", "v":
			if f.evidenceCheck() && k == "d" {
				f.show("ev-details")
			}
		case "m":
			f.memoryStatus(false)
		}
	case "ev-memory":
		if k == "s" || k == "r" {
			f.memoryStatus(k == "s")
		}
	case "ev-error":
		if k == "d" && a.id != "" && f.evidenceCheck() {
			f.show("ev-details")
		}
	}
	return true
}
