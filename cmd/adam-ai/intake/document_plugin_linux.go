package intake

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

const (
	documentPluginDir  = ".opencode/plugins/adam-document"
	documentBindingID  = "adam-document-binding"
	documentServerID   = "adam-document-server"
	documentTUIID      = "adam-document-tui"
	documentPackageID  = "adam-document-package"
	documentOperatorID = "adam-document-operator"
	documentManifest   = "document-operator.json"
	maxDocumentHelper  = 128 << 20
)

//go:embed document_plugin/*.ts document_plugin/package.json
var documentPlugin embed.FS

func documentResources() []resource {
	items := []resource{documentBindingResource()}
	for _, f := range [...]struct{ id, file, name string }{
		{documentPackageID, "package.json", "Document plugin declaration"},
		{documentOperatorID, "operator.ts", "Local document helper adapter"},
		{documentTUIID, "tui.ts", "Human document selection and approval"},
		{documentServerID, "index.ts", "Inert Adam document proposal"},
	} {
		body, err := documentPlugin.ReadFile("document_plugin/" + f.file)
		if err != nil {
			panic(err) // required build asset, not a runtime option
		}
		items = append(items, resource{id: f.id, name: f.name, path: documentPluginDir + "/" + f.file, body: string(body)})
	}
	return items
}

func documentBindingResource() resource {
	return resource{id: documentBindingID, name: "Private document helper binding",
		path: documentManifest, localConfig: true, documentBinding: true}
}

// DocumentBinding is private installation state, never a prompt or public
// plugin option. Key authenticates tool-result metadata between local plugins;
// it cannot approve a plan.
type DocumentBinding struct {
	Workspace, Home, Data, State string
	Executable, SHA256, Key      string
	Device, Inode                string
	References                   bool `json:",omitempty"`
}

type DocumentReferencePolicy string

const (
	ReferencesOff DocumentReferencePolicy = "OFF"
	ReferencesOn  DocumentReferencePolicy = "ON"
)

func (d DocumentBinding) ReferencePolicy() DocumentReferencePolicy {
	if d.References {
		return ReferencesOn
	}
	return ReferencesOff
}

func (d DocumentBinding) content() string {
	data, _ := json.Marshal(d) // only strings
	return string(data) + "\n"
}

func (s Site) validDocumentBinding(d DocumentBinding) bool {
	hex256 := func(value string) bool {
		_, err := hex.DecodeString(value)
		return len(value) == 64 && strings.ToLower(value) == value && err == nil
	}
	return d.Workspace == s.workspace && d.Home == s.home && filepath.Join(d.State, "adam-ai", "projects", filepath.Base(s.state)) == s.state &&
		projectPath(d.State) && projectPath(d.Data) && !within(d.Data, s.workspace) && !within(s.workspace, d.Data) &&
		projectPath(d.Executable) && !within(d.Executable, s.workspace) && hex256(d.SHA256) && hex256(d.Key) &&
		deviceNumber(d.Device) && deviceNumber(d.Inode)
}

func deviceNumber(value string) bool {
	n, err := strconv.ParseUint(value, 10, 64)
	return err == nil && strconv.FormatUint(n, 10) == value
}

func (s Site) currentDocumentBinding() (DocumentBinding, error) {
	data := s.documentData
	if data == "" {
		data = filepath.Join(s.home, ".local", "share")
	}
	path, err := os.Executable()
	if err != nil {
		return DocumentBinding{}, err
	}
	d := DocumentBinding{Workspace: s.workspace, Home: s.home, Data: data,
		State: filepath.Dir(filepath.Dir(filepath.Dir(s.state))), Executable: path, Key: s.documentKey}
	if !projectPath(path) || within(path, s.workspace) {
		return DocumentBinding{}, errors.New("run the configurator from a trusted executable outside the project")
	}
	d.SHA256, d.Device, d.Inode, err = s.measureDocumentHelper(path)
	if err != nil {
		return DocumentBinding{}, err
	}
	if !s.validDocumentBinding(d) {
		return DocumentBinding{}, errors.New("document storage must be absolute and separate from the project")
	}
	return d, nil
}

func (s Site) measureDocumentHelper(path string) (digest, device, inode string, err error) {
	dirs := map[string]node{}
	parent := filepath.Dir(path)
	for _, dir := range append([]string{"/"}, directoryChain("/", parent)...) {
		n, err := s.inspectProjectDirectory(dir, dirs)
		if err != nil {
			return "", "", "", fmt.Errorf("the configurator executable needs trusted, non-symlink parents: %v", err)
		}
		if !n.exists() {
			return "", "", "", errors.New("the configurator executable needs trusted, non-symlink parents")
		}
		dirs[dir] = n
	}
	fd, err := openApprovedProjectDir(parent, dirs)
	if err != nil {
		return "", "", "", err
	}
	defer unix.Close(fd)
	n, err := unix.Openat(fd, filepath.Base(path), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", "", "", err
	}
	f := os.NewFile(uintptr(n), path)
	defer f.Close()
	var before, after unix.Stat_t
	if err := unix.Fstat(n, &before); err != nil || before.Mode&unix.S_IFMT != unix.S_IFREG ||
		(before.Uid != 0 && before.Uid != uint32(os.Geteuid())) || before.Mode&06022 != 0 ||
		before.Mode&0111 == 0 || before.Nlink != 1 || before.Size < 1 || before.Size > maxDocumentHelper {
		return "", "", "", errors.New("unsafe configurator executable")
	}
	var running unix.Stat_t
	if err := unix.Stat("/proc/self/exe", &running); err != nil ||
		before.Dev != running.Dev || before.Ino != running.Ino {
		return "", "", "", errors.New("the configurator executable changed; restart from the trusted copy")
	}
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(f, maxDocumentHelper+1))
	if err != nil || size != before.Size || unix.Fstat(n, &after) != nil || before.Ctim != after.Ctim {
		return "", "", "", errors.New("the configurator executable changed during measurement")
	}
	return hex.EncodeToString(h.Sum(nil)), strconv.FormatUint(uint64(before.Dev), 10), strconv.FormatUint(before.Ino, 10), nil
}

// TrustedExecutable resolves the running configurator before a user-scoped
// stdio registration retains its path beyond this setup process.
func (s Site) TrustedExecutable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	if !projectPath(path) {
		return "", errors.New("unexpected configurator executable path")
	}
	_, _, _, err = s.measureDocumentHelper(path)
	return path, err
}

func (s Site) previewCorePart(remove bool, policy DocumentReferencePolicy) (Plan, error) {
	part, err := s.Preview(remove)
	if s.production() && s.resource.id == core.OrchestratorID && errors.Is(err, errUnrecognizedReceipt) {
		// Verify each shipped generation with its recorded model, original
		// permissions and body. A matching collection of IDs is not ownership.
		legacy, lookupErr := s.ForResource(s.resource.id, s.model)
		if lookupErr != nil {
			return part, lookupErr
		}
		type drafts int
		const (
			noDrafts drafts = iota
			drafts016
			currentDrafts
		)
		type mcpRules int
		const (
			noMCP mcpRules = iota
			mcp0163
			currentMCP
		)
		type generation struct {
			proposal, contextual bool
			body                 string
			skills               []string
			review               bool // review description and objective, from v0.1.4
			drafts               drafts
			mcp                  mcpRules
		}
		allSkills, baseSkills := documentarySkillIDs(), projectSkillIDs[:]
		userBody, projectBody := userReviewBody(), projectReviewBody()
		description, objective := legacy.resource.description, legacy.resource.agent.Objective
		previous := []generation{
			// v0.1.6-preview.4, .2 and .3; then v0.1.4 to v0.1.6-preview.1.
			{contextual: true, body: userBody, skills: allSkills, review: true, mcp: currentMCP},
			{contextual: true, body: userBody, skills: allSkills, review: true, mcp: mcp0163},
			{contextual: true, body: userBody, skills: allSkills, review: true},
			{contextual: true, body: previousUserIntro + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions, skills: allSkills},
		}
		if s.project {
			previous = []generation{
				// v0.1.6-preview.4, .2 and .3, v0.1.6-preview.1, v0.1.6-preview, then v0.1.4 and v0.1.5.
				{proposal: true, contextual: true, body: projectBody, skills: allSkills, review: true, drafts: currentDrafts, mcp: currentMCP},
				{proposal: true, contextual: true, body: projectBody, skills: allSkills, review: true, drafts: currentDrafts, mcp: mcp0163},
				{proposal: true, contextual: true, body: projectBody, skills: allSkills, review: true, drafts: currentDrafts},
				{proposal: true, contextual: true, body: projectBody, skills: allSkills, review: true, drafts: drafts016},
				{proposal: true, contextual: true, body: projectBody, skills: allSkills, review: true},
				{proposal: true, contextual: true, body: previousProjectIntro + "\n" + projectInstructions + "\n" + httpReviewInstructions + "\n" + httpRetestInstructions, skills: allSkills},
				{proposal: true, contextual: true, body: orchestratorBody + "\n" + projectInstructions + "\n" + previousHTTPReview + "\n" + httpRetestInstructions, skills: allSkills},
				{proposal: true, contextual: true, body: orchestratorBody + "\n" + projectInstructions + "\n" + previousHTTPReview, skills: allSkills},
				{proposal: true, contextual: true, body: orchestratorBody + "\n" + projectInstructions, skills: baseSkills},
				{proposal: true, body: orchestratorBody + "\n" + previousProjectInstructions, skills: baseSkills},
				{proposal: true, body: orchestratorBody, skills: baseSkills},
				{body: orchestratorBody, skills: baseSkills},
			}
		}
		for _, prior := range previous {
			legacy.resource.agent.Skills = prior.skills
			legacy.resource.contextualSkills = prior.contextual
			legacy.resource.documentProposal, legacy.resource.body = prior.proposal, prior.body
			legacy.resource.workDrafts, legacy.resource.workDraftsV016 = prior.drafts != noDrafts, prior.drafts == drafts016
			legacy.resource.mcpTools, legacy.resource.mcpToolsV0163 = prior.mcp != noMCP, prior.mcp == mcp0163
			legacy.resource.description, legacy.resource.agent.Objective = description, objective
			if prior.review {
				legacy.resource.description, legacy.resource.agent.Objective = reviewDescription, reviewObjective
			}
			old, oldErr := legacy.Preview(true)
			if errors.Is(oldErr, errUnrecognizedReceipt) {
				continue
			}
			if oldErr != nil || old.Conflict != "" || remove {
				return old, oldErr
			}
			if old.managed == nil || !old.Overview().Verified {
				break
			}
			old.remove, old.migrating, old.resource, old.model, old.content = false, true, part.resource, part.model, part.content
			old.Status = "Update verified owned Adam-Orchestrator instructions"
			return old, nil
		}
	}
	if errors.Is(err, errUnrecognizedReceipt) {
		part, err = s.previewPreviousStaticResource(part, remove)
	}
	part, err = coreReceiptConflict(part, err)
	if err != nil || remove || !s.resource.documentBinding || part.Conflict != "" {
		return part, err
	}
	if part.managed != nil {
		s.documentKey = part.managed.Config.Document.Key
	} else {
		s, err = s.newDocumentInstall()
		if err != nil {
			return part, err
		}
	}
	d, err := s.currentDocumentBinding()
	if err != nil {
		return part, err
	}
	if part.managed != nil {
		old := *part.managed.Config.Document
		d.References = old.References
		// An approved upgrade may reconcile the measured image at the same
		// path, never silently rebind to another executable or storage tree.
		if d.Executable != old.Executable || d.Data != old.Data {
			part.Conflict = "helper executable or storage changed; remove the verified installation before reinstalling"
			return part, nil
		}
		if policy != "" {
			d.References = policy == ReferencesOn
		}
		if d != old && part.Overview().Verified {
			part.migrating = true
			part.Status = "Update verified owned " + s.resource.name
		}
	} else {
		d.References = policy == ReferencesOn
	}
	if d.References {
		roots, err := projectpaths.Open(d.Workspace, d.Home, d.Data, d.State)
		if err != nil {
			return part, errors.New("Engram references require private storage outside Git and the project")
		}
		roots.Close()
	}
	part.document, part.content = &d, d.content()
	return part, nil
}

// Only exact released static assets can be upgraded. Re-enter
// the ownership verifier with that release's content; matching bytes alone
// never authorize an update or withdrawal.
func (s Site) previewPreviousStaticResource(part Plan, remove bool) (Plan, error) {
	var previous []string
	switch s.resource.id {
	case documentTUIID:
		previous = []string{"597fbb160b0c73b21157738ba3b0b4800c44b10f3483b58495ece895515c1f1f", "273072095cf654d2756ce9b98f8513b9d634d40a6e8a2c6fe208ff93c146b394"}
	case documentOperatorID:
		previous = []string{"12c7be507ddb301f5e1e7d2a7cd8a63cd06a830ef5a61df3ddc0299c0c367c08", "d3f0ea00d149d782303318d803923bb2020e13c0eb32e878c6e57c539744f60f"}
	case httpReviewID:
		previous = []string{"76385486142f73840abc19f7ea11c0ee05ff9d9c792f047e0fcdfa8102d4e876"}
	case cookieReviewID:
		previous = []string{"c6b1a278fda878e65f8c2365b3c6e28b678ce0079882422d0142f03f8fa15556"}
	case httpTransportID:
		previous = []string{"a67c2fa9be9ca93bf95ab8edbe9115af1d6c2a860870cd69ec02db712eb8cd53"}
	default:
		return part, errUnrecognizedReceipt
	}
	n, bytes, err := inspectPlanned(s.target(), true, part.nodes)
	if err != nil || !slices.Contains(previous, n.Hash) {
		return part, errUnrecognizedReceipt
	}
	legacy := s
	legacy.resource.body = string(bytes)
	old, err := legacy.Preview(true)
	if err != nil || old.managed == nil || old.Conflict != "" || !old.Overview().Verified {
		return part, errUnrecognizedReceipt
	}
	if !remove {
		old.remove, old.migrating, old.resource, old.content = false, true, part.resource, part.content
		old.Status = "Upgrade verified owned " + s.resource.name
	}
	return old, nil
}

// ReadDocumentReferences consults the same owned private binding as the
// helper. An installation that predates the field (or the binding) is off.
func (s Site) ReadDocumentReferences() (bool, error) {
	if !s.project {
		return false, errors.New("document references require a project")
	}
	s.resource = documentBindingResource()
	p, err := s.Preview(true)
	switch {
	case err != nil:
		return false, err
	case p.Conflict != "":
		return false, errors.New(p.Conflict)
	case p.managed == nil:
		return false, nil
	case !p.Overview().Verified:
		return false, errors.New("document binding is missing or not verified")
	}
	return p.managed.Config.Document.References, nil
}

func (p *CorePlan) checkDocumentCollision(remove bool) {
	if !p.project || remove {
		return
	}
	dir := filepath.Join(p.Workspace, documentPluginDir)
	for _, part := range p.resources {
		if part.resource.id != documentPackageID || !part.nodes[dir].exists() {
			continue
		}
		if part.managed == nil || !part.Overview().Verified {
			p.Conflict, p.Verified = "document plugin directory already exists; never adopted", false
			return
		}
		fd, err := openApprovedProjectDir(dir, part.nodes)
		if err != nil {
			p.Conflict, p.Verified = "document plugin directory changed; review a new plan", false
			return
		}
		f := os.NewFile(uintptr(fd), dir)
		names, err := f.Readdirnames(9)
		f.Close()
		for _, name := range names {
			if name != "index.ts" && name != "tui.ts" && name != "operator.ts" && name != "package.json" {
				p.Conflict, p.Verified = "unexpected file in the document plugin directory; preserved", false
				return
			}
		}
		if err != nil && !errors.Is(err, io.EOF) {
			p.Conflict, p.Verified = "could not check document plugin directory", false
		}
		return
	}
}

// VerifiedDocumentBinding is for the local executable after its TUI parent
// has checked and pinned it. The entire project installation must still be
// present, verified and bound to this running image and data location.
func (s Site) VerifiedDocumentBinding() (DocumentBinding, error) {
	p, err := s.verifiedDocumentPlan()
	if err != nil {
		return DocumentBinding{}, err
	}
	return *p.document, nil
}

// WithVerifiedDocumentBinding serializes local approval and reference access
// with the existing configurator transaction, including changes to consent.
func (s Site) WithVerifiedDocumentBinding(binding DocumentBinding, use func()) error {
	p, err := s.verifiedDocumentPlan()
	if err != nil {
		return err
	}
	return s.withSiteLock(p.nodes, func() error {
		fresh, err := s.VerifiedDocumentBinding()
		if err != nil || fresh != binding {
			return errors.New("document adapter installation changed")
		}
		use()
		return nil
	})
}

func (s Site) verifiedDocumentPlan() (Plan, error) {
	if !s.project {
		return Plan{}, errors.New("document adapter requires a verified project")
	}
	cfg, err := s.ReadCoreConfig()
	if err != nil {
		return Plan{}, err
	}
	p, err := s.PreviewCore(cfg, false)
	if err != nil || !p.Verified || p.Changes() {
		return Plan{}, errors.New("document adapter installation is not verified")
	}
	for _, part := range p.resources {
		if part.document != nil {
			return part, nil
		}
	}
	return Plan{}, errors.New("missing document helper binding")
}
