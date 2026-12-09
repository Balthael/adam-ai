package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/agentcontext"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/intake"
)

type hostProof struct {
	Host, Request, Error, Role, Mode                 string
	Discovered, Configured, Denied, Queued, ModelRun *bool
	Model, SessionModel                              *hostModel
	Catalog                                          []string
}

type hostModel struct{ ProviderID, ID, Variant string }

func (m *hostModel) ref() string {
	if m == nil {
		return ""
	}
	ref := m.ProviderID + "/" + m.ID
	if m.Variant != "" {
		ref += "#" + m.Variant
	}
	return ref
}

const isolatedHostVersion = "opencode v2.4.3"

func readNativeReply(line []byte, request string) (hostProof, error) {
	var r hostProof
	if json.Unmarshal(line, &r) != nil || r.Request != request {
		return r, errors.New("unbound native reply")
	}
	if r.Error != "" {
		return r, fmt.Errorf("isolated probe: %s", r.Error)
	}
	if r.Host != isolatedHostVersion {
		return r, errors.New("unexpected isolated host")
	}
	return r, nil
}

func readHostProof(line []byte, request string) (hostProof, error) {
	r, err := readNativeReply(line, request)
	if err != nil {
		return r, err
	}
	if r.Discovered == nil || r.Configured == nil || r.Denied == nil ||
		r.Queued == nil || r.ModelRun == nil || *r.ModelRun {
		return r, errors.New("incomplete native proof")
	}
	return r, nil
}

var safeHostModelRef = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*(#[A-Za-z0-9][A-Za-z0-9._-]*)?$`)

func readHostCatalog(line []byte, request string) ([]string, error) {
	r, err := readNativeReply(line, request)
	if err != nil {
		return nil, err
	}
	if r.Catalog == nil {
		return nil, errors.New("incomplete native model catalog")
	}
	for i, ref := range r.Catalog {
		if len(ref) > 128 || !safeHostModelRef.MatchString(ref) || (i > 0 && r.Catalog[i-1] >= ref) {
			return nil, errors.New("invalid native model reference")
		}
	}
	return r.Catalog, nil
}

// Only the fixed U7 launcher supplies fd 3. Never discover an ambient
// OpenCode service or open a user-provided host address. Both operations
// share this single adopted connection and its request/response stream.
func offlineCoreHost(site intake.Site) (hostCheck, func() ([]string, error)) {
	return offlineRoutedHost(site, nil)
}

func offlineRoutedHost(site intake.Site, resolve func(string, *agentcontext.Package) (string, error)) (hostCheck, func() ([]string, error)) {
	if os.Getenv("ADAM_U7_PRIVATE_CHANNEL") != "1" {
		return nil, nil
	}
	syscall.CloseOnExec(3)
	ch := os.NewFile(3, "isolated-u7-probe")
	if ch == nil {
		return nil, nil
	}
	conn, err := net.FileConn(ch)
	ch.Close()
	if err != nil {
		return nil, nil
	}
	return coreHostChannel(site, conn, resolve)
}

func offlineHost(site intake.Site) hostCheck {
	check, _ := offlineCoreHost(site)
	return check
}

func coreHostChannel(site intake.Site, conn net.Conn, resolve func(string, *agentcontext.Package) (string, error)) (hostCheck, func() ([]string, error)) {
	reader := bufio.NewReaderSize(conn, 256*1024)
	var mu sync.Mutex
	exchange := func(req map[string]string) ([]byte, string, error) {
		mu.Lock()
		defer mu.Unlock()
		request := rand.Text()
		req["request"] = request
		failed := errors.New("private verification channel unavailable")
		if err := conn.SetDeadline(time.Now().Add(40 * time.Second)); err != nil {
			return nil, "", failed
		}
		if err := json.NewEncoder(conn).Encode(req); err != nil {
			conn.Close()
			return nil, "", failed
		}
		line, err := reader.ReadSlice('\n')
		if err != nil {
			conn.Close()
			return nil, "", errors.New("private verification channel interrupted; reopen the lab")
		}
		return append([]byte(nil), line...), request, nil
	}
	catalog := func() ([]string, error) {
		line, request, err := exchange(map[string]string{"operation": "catalog"})
		if err != nil {
			return nil, err
		}
		return readHostCatalog(line, request)
	}
	check := func(id string, packet *agentcontext.Package) (string, error) {
		role := agentcontext.Role(id)
		internal := role == agentcontext.Analyst || role == agentcontext.Reviewer
		if packet != nil {
			if !internal || packet.Role != role {
				return "", errors.New("packet must select a matching internal role")
			}
			if resolve == nil {
				return "", errors.New("private delivery requires an approved route resolver")
			}
		}
		selected := site
		if id != "adam-engagement-intake" {
			var err error
			selected, err = site.ForResource(id, "")
			if err != nil {
				return "", err
			}
		}
		content, model, err := selected.Projection()
		if err != nil {
			return "", err
		}
		if internal && packet == nil {
			// Diagnostics exercise local ownership only, not native discovery.
			if content == "" {
				return "Absent locally; not loaded in the isolated host.", nil
			}
			return "Verified private/local, not loaded in the isolated host.", nil
		}
		req := map[string]string{"id": id, "content": content}
		route := ""
		var refs []string
		if packet != nil {
			if content == "" {
				return "", errors.New("selected role is not installed and verified")
			}
			route, err = resolve(id, packet)
			if err != nil {
				return "", err
			}
			refs, err = catalog()
			if err != nil {
				return "", err
			}
			if route != "" && !slices.Contains(refs, route) {
				return "", errors.New("resolved model is not in the isolated host catalog")
			}
			// Catalog I/O may outlive approval or local ownership. Never send
			// the original bytes on the strength of the earlier check alone.
			latest, currentModel, err := selected.Projection()
			if err != nil || latest != content || currentModel != model {
				return "", errors.New("reviewed role changed during catalog lookup")
			}
			currentRoute, err := resolve(id, packet)
			if err != nil {
				return "", err
			}
			if currentRoute != route {
				return "", errors.New("reviewed route changed during catalog lookup")
			}
			b, err := json.Marshal(packet)
			if err != nil {
				return "", err
			}
			req["operation"] = "deliver"
			req["packet"] = string(b)
			req["route"] = route
		}
		line, request, err := exchange(req)
		if err != nil {
			return "", err
		}
		r, err := readHostProof(line, request)
		if err != nil {
			return "", err
		}
		if *r.Discovered != (content != "") || *r.Queued != (packet != nil) {
			return "", errors.New("native verification unavailable or inconsistent")
		}
		if !*r.Discovered {
			return "Absent from the isolated host projection. Positive control discovered.", nil
		}
		mode := ""
		switch id {
		case "adam-orchestrator":
			mode = "primary"
		case "adam-analyst", "adam-reviewer":
			mode = "subagent"
		}
		if mode == "" {
			return "Skill discovered in the isolated host projection. No tool executed.", nil
		}
		if r.Role != id || r.Mode != mode || !*r.Configured || !*r.Denied || r.Model.ref() != model {
			return "", errors.New("host configuration did not match the selected agent, model or permissions")
		}
		label := model
		if packet != nil {
			effective := r.SessionModel.ref()
			if !strings.Contains(route, "#") {
				effective = strings.TrimSuffix(effective, "#default")
			}
			if !slices.Contains(refs, effective) || (route != "" && effective != route) {
				return "", errors.New("host did not verify the queued session model")
			}
			label = effective
		} else if label == "" {
			label = "host default (not resolved)"
		}
		return fmt.Sprintf("Discovered and configured in isolated host. Model: %s. Permission checks: denied. Inference: not tested.", label), nil
	}
	return check, catalog
}
