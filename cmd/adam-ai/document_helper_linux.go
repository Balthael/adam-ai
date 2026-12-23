package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

const maxDocumentRequest = 512

type documentReply struct {
	Status     string                `json:"status"`
	Review     *projectdocs.Review   `json:"review,omitempty"`
	Receipt    *projectdocs.Receipt  `json:"receipt,omitempty"`
	Integrity  core.IntegrityState   `json:"integrity,omitempty"`
	References string                `json:"references,omitempty"`
	Matches    []projectdocs.Receipt `json:"matches,omitempty"`
}

func runDocumentHelper(in *os.File, stdout, stderr io.Writer) int {
	out, ok := stdout.(*os.File)
	if !ok || !documentPipe(in) || !documentPipe(out) {
		fmt.Fprintln(stderr, "Adam-AI: el auxiliar de documentos requiere tuberías privadas.")
		return 2
	}
	expiry := time.AfterFunc(150*time.Second, func() { os.Exit(1) })
	defer expiry.Stop()
	workspace, err := os.Getwd()
	if err != nil {
		return 1
	}
	site, err := intake.NewProjectSite(workspace, os.Getenv("HOME"), os.Getenv("XDG_STATE_HOME"))
	if err != nil {
		return 1
	}
	site = site.WithDocumentData(os.Getenv("XDG_DATA_HOME"))
	binding, err := site.VerifiedDocumentBinding()
	if err != nil {
		return 1
	}
	svc, err := projectdocs.Open(projectdocs.Config{Workspace: binding.Workspace, Home: binding.Home,
		Data: binding.Data, State: binding.State})
	if err != nil {
		return 1
	}
	defer svc.Close()
	recheck := func() bool {
		fresh, err := site.VerifiedDocumentBinding()
		return err == nil && fresh == binding
	}
	memory := documentMemory{lock: func(use func()) bool {
		return site.WithVerifiedDocumentBinding(binding, use) == nil
	}}
	if binding.References {
		memory.store = projectDocumentReferences{binding}
	}
	return serveDocument(svc, recheck, in, out, memory)
}

func documentPipe(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&(os.ModeNamedPipe|os.ModeSocket) != 0
}

func serveDocument(svc *projectdocs.Service, recheck func() bool, in io.Reader, out io.Writer, memory documentMemory) int {
	r := bufio.NewReaderSize(in, maxDocumentRequest)
	reply := json.NewEncoder(out)
	send := func(result documentReply, code int) int {
		if reply.Encode(result) != nil {
			return 1
		}
		return code
	}
	fail := func(status string) int { return send(documentReply{Status: status}, 1) }
	line, err := r.ReadSlice('\n')
	if err != nil || r.Buffered() != 0 {
		return fail("invalid-request")
	}
	switch request := string(line); {
	case workVerb(request):
		return serveWork(svc, recheck, request, r, out)
	case request == "initialize-demo\n":
		if !recheck() || svc.InitializeDemo() != nil {
			return fail("draft-unavailable")
		}
		return send(documentReply{Status: "draft-ready"}, 0)
	case request == "select inventory demo\n":
		// Selection and confirmation share this process and this one plan.
	case request == "locate\n":
		return send(memory.locate(svc), 0)
	case strings.HasPrefix(request, "verify "):
		receipt, integrity := svc.VerifyInventory(strings.TrimSuffix(strings.TrimPrefix(request, "verify "), "\n"))
		if integrity != core.IntegrityIntact {
			return send(documentReply{Status: "unverified", Integrity: integrity}, 1)
		}
		return send(documentReply{Status: "verified", Receipt: &receipt, Integrity: integrity}, 0)
	default:
		return fail("invalid-request")
	}

	session := projectdocs.NewSession()
	plan, review, err := svc.Select(session, projectdocs.Selection{
		Document: projectdocs.Inventory, EngagementID: projectdocs.DemoEngagement,
	})
	if errors.Is(err, projectdocs.ErrEngagement) {
		return fail("draft-unavailable")
	}
	if err != nil {
		return fail("selection-unavailable")
	}
	defer func() { _ = svc.Cancel(session, plan) }()
	if reply.Encode(documentReply{Status: "review", Review: &review}) != nil {
		return 1
	}
	line, err = r.ReadSlice('\n')
	if errors.Is(err, io.EOF) && len(line) == 0 || err == nil && string(line) == "cancel\n" {
		return send(documentReply{Status: "cancelled"}, 0)
	}
	if err != nil || string(line) != "confirm\n" || r.Buffered() != 0 {
		return fail("invalid-request")
	}
	var saved documentReply
	code := 1
	if !memory.lock(func() {
		saved, code = confirmDocument(svc, session, plan, review, recheck, memory)
	}) {
		return fail("installation-changed")
	}
	return send(saved, code)
}

func confirmDocument(svc *projectdocs.Service, session *projectdocs.Session, plan *projectdocs.Plan,
	review projectdocs.Review, recheck func() bool, memory documentMemory) (documentReply, int) {
	receipt, err := svc.Confirm(session, plan, review)
	if err != nil && !errors.Is(err, projectdocs.ErrDurability) {
		return documentReply{Status: "approval-unavailable"}, 1
	}
	checked, integrity := svc.Verify(receipt.Reference)
	if integrity != core.IntegrityIntact || checked != receipt {
		return documentReply{Status: "published-unverified", Receipt: &receipt, Integrity: integrity}, 1
	}
	if errors.Is(err, projectdocs.ErrDurability) {
		return documentReply{Status: "durability-unconfirmed", Receipt: &checked, Integrity: integrity}, 1
	}
	result := documentReply{Status: "verified", Receipt: &checked, Integrity: integrity}
	if memory.store != nil {
		result.References = "unconfirmed"
		if recheck() {
			if again, state := svc.Verify(checked.Reference); state == core.IntegrityIntact && again == checked &&
				time.Now().Before(review.ExpiresAt) &&
				memory.store.Save(checked.EngagementID, checked.EvidenceID, checked.SHA256) == nil {
				result.References = "confirmed"
			}
		}
	}
	return result, 0
}
