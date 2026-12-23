package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectdocs"
)

// workReply carries the engagement-work verbs. Every value is produced by the
// helper from the local stores; nothing here is accepted back as approval.
type workReply struct {
	Status       string                          `json:"status"`
	Detail       string                          `json:"detail,omitempty"`
	Engagements  []engagementstore.Summary       `json:"engagements,omitempty"`
	Files        []evidencestore.WorkFile        `json:"files,omitempty"`
	Truncated    bool                            `json:"truncated,omitempty"`
	Records      []projectdocs.Record            `json:"records,omitempty"`
	Registration *projectdocs.RegistrationReview `json:"registration,omitempty"`
	Engagement   *engagementstore.Summary        `json:"engagement,omitempty"`
	Archive      *projectdocs.ArchiveReview      `json:"archive,omitempty"`
	Record       *projectdocs.Record             `json:"record,omitempty"`
	Resume       *projectdocs.ResumeReview       `json:"resume,omitempty"`
	Directory    string                          `json:"directory,omitempty"`
}

// workVerb reports whether a first request line belongs to the work protocol.
func workVerb(request string) bool {
	for _, verb := range []string{"engagements\n", "candidates\n", "register\n"} {
		if request == verb {
			return true
		}
	}
	return strings.HasPrefix(request, "records ") || strings.HasPrefix(request, "archive ") || strings.HasPrefix(request, "resume ")
}

// serveWork answers one work request. Two-step verbs keep the plan in this
// process and accept only a fixed confirmation line from the operator UI.
func serveWork(svc *projectdocs.Service, recheck func() bool, request string, r *bufio.Reader, out io.Writer) int {
	reply := json.NewEncoder(out)
	send := func(v workReply, code int) int {
		if reply.Encode(v) != nil {
			return 1
		}
		return code
	}
	fail := func(status string, err error) int {
		v := workReply{Status: status}
		if err != nil {
			v.Detail = err.Error()
		}
		return send(v, 1)
	}
	if !recheck() {
		return fail("installation-changed", nil)
	}
	fields := strings.Fields(strings.TrimSuffix(request, "\n"))
	if fields[0] == "archive" {
		// The path is the remainder and may contain spaces.
		fields = strings.SplitN(strings.TrimSuffix(request, "\n"), " ", 4)
	}
	switch fields[0] {
	case "engagements":
		list, err := svc.Engagements()
		if err != nil {
			return fail("engagements-unavailable", err)
		}
		return send(workReply{Status: "engagements", Engagements: list}, 0)
	case "candidates":
		files, truncated, err := svc.Candidates()
		if err != nil {
			return fail("candidates-unavailable", err)
		}
		return send(workReply{Status: "candidates", Files: files, Truncated: truncated}, 0)
	case "records":
		if len(fields) != 2 {
			return fail("invalid-request", nil)
		}
		records, err := svc.Records(fields[1])
		if err != nil {
			return fail("records-unavailable", err)
		}
		return send(workReply{Status: "records", Records: records}, 0)
	}

	session := projectdocs.NewSession()
	var plan *projectdocs.Plan
	var err error
	var first workReply
	switch fields[0] {
	case "register":
		var review projectdocs.RegistrationReview
		plan, review, err = svc.SelectRegistration(session)
		first = workReply{Status: "registration", Registration: &review}
		defer func() { _ = svc.CancelWork(session, plan) }()
		if err != nil {
			return fail("registration-unavailable", err)
		}
		if reply.Encode(first) != nil {
			return 1
		}
		line, ok := decision(r, "confirm approved\n", "confirm draft\n")
		if !ok {
			return fail("invalid-request", nil)
		}
		if line == "" {
			return send(workReply{Status: "cancelled"}, 0)
		}
		if !recheck() {
			return fail("installation-changed", nil)
		}
		e, err := svc.ConfirmRegistration(session, plan, review, line == "confirm approved\n")
		if err != nil {
			return fail("registration-failed", err)
		}
		summary := engagementstore.Summary{ID: e.ID, Name: e.Name, Client: e.Client, Status: e.Status}
		return send(workReply{Status: "registered", Engagement: &summary}, 0)
	case "archive":
		if len(fields) != 4 {
			return fail("invalid-request", nil)
		}
		var review projectdocs.ArchiveReview
		plan, review, err = svc.SelectArchive(session, projectdocs.Archive{EngagementID: fields[1], Kind: projectdocs.Kind(fields[2]), Path: fields[3]})
		defer func() { _ = svc.CancelWork(session, plan) }()
		if err != nil {
			return fail(archiveStatus(err), err)
		}
		if reply.Encode(workReply{Status: "archive-review", Archive: &review}) != nil {
			return 1
		}
		line, ok := decision(r, "confirm\n")
		if !ok {
			return fail("invalid-request", nil)
		}
		if line == "" {
			return send(workReply{Status: "cancelled"}, 0)
		}
		if !recheck() {
			return fail("installation-changed", nil)
		}
		rec, err := svc.ConfirmArchive(session, plan, review)
		if errors.Is(err, projectdocs.ErrDurability) {
			return send(workReply{Status: "durability-unconfirmed", Record: &rec}, 1)
		}
		if err != nil {
			return fail("archive-failed", err)
		}
		records, err := svc.Records(rec.EngagementID)
		for _, check := range records {
			if err == nil && check.EvidenceID == rec.EvidenceID && check.Integrity == core.IntegrityIntact && check.SHA256 == review.SHA256 {
				return send(workReply{Status: "archived", Record: &check}, 0)
			}
		}
		return send(workReply{Status: "published-unverified", Record: &rec}, 1)
	case "resume":
		if len(fields) != 2 {
			return fail("invalid-request", nil)
		}
		var review projectdocs.ResumeReview
		plan, review, err = svc.SelectResume(session, fields[1])
		defer func() { _ = svc.CancelWork(session, plan) }()
		if err != nil {
			return fail("resume-unavailable", err)
		}
		if reply.Encode(workReply{Status: "resume-review", Resume: &review}) != nil {
			return 1
		}
		line, ok := decision(r, "confirm\n")
		if !ok {
			return fail("invalid-request", nil)
		}
		if line == "" {
			return send(workReply{Status: "cancelled"}, 0)
		}
		if !recheck() {
			return fail("installation-changed", nil)
		}
		dir, err := svc.ConfirmResume(session, plan, review)
		if err != nil {
			return fail("resume-failed", err)
		}
		return send(workReply{Status: "resumed", Directory: dir}, 0)
	}
	return fail("invalid-request", nil)
}

// decision reads the operator's second line: one of the accepted lines,
// "cancel" or disconnect (both returned as ""). Anything else is invalid.
func decision(r *bufio.Reader, accepted ...string) (string, bool) {
	line, err := r.ReadSlice('\n')
	if errors.Is(err, io.EOF) && len(line) == 0 || err == nil && string(line) == "cancel\n" {
		return "", true
	}
	if err != nil || r.Buffered() != 0 {
		return "", false
	}
	for _, a := range accepted {
		if string(line) == a {
			return a, true
		}
	}
	return "", false
}

func archiveStatus(err error) string {
	switch {
	case errors.Is(err, projectdocs.ErrNotApproved):
		return "engagement-not-approved"
	case errors.Is(err, projectdocs.ErrRecordLimit):
		return "record-limit"
	case errors.Is(err, projectdocs.ErrSource):
		return "source-refused"
	case errors.Is(err, projectdocs.ErrEngagement):
		return "engagement-unavailable"
	}
	return "archive-unavailable"
}
