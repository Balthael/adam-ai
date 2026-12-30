package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

// The guided installation follows the classic order: select components,
// review and confirm, progress, result. It reuses the same single-use plans
// as the advanced screens; nothing is written before the confirmation.
type wizard struct {
	items         []wizardItem // one per integration, then the options below
	proxy         string       // address of the browser route
	routeUnread   bool         // the earlier route could not be read yet
	user, project *agentSetup
	path, note    string // project directory, or why it is not offered
	userPlan      setupPlan
	projectPlan   setupPlan
	panel         *mcpPanel // nil when there is nothing to do for the servers or the plugin
	edited        bool      // no server is selected and the plugin is not a released one
	narrow        []string

	mu      sync.Mutex
	steps   []wizardStep
	done    bool
	started bool
	stopped bool
	frame   int
	cancel  context.CancelFunc
}

// Options after the integrations. Everything but the archive is for the user
// and serves every folder.
const (
	routeOption   = iota
	archiveOption // only when started inside a folder
)

const (
	coreStep    = "Adam agent and skills"
	archiveStep = "Evidence archive in this folder"
	guardStep   = "Approval plugin"
	upToDate    = "already up to date"
)

// Each step stays on screen for a moment, also when it has little to do.
var stepPace = 350 * time.Millisecond

type wizardItem struct {
	label string
	on    bool
}

type wizardStep struct {
	name, state, detail string
	part                float64 // done of a running step
	since               time.Time
}

type wizardTick struct{ w *wizard }

const (
	wizardLimit = time.Hour
	// Shown as the reason when a step before it failed.
	notReached = "not attempted: an earlier step failed"
	cancelled  = "cancelled"
)

var integrationNotes = []string{"memory for each project", "code index for each project", "visible browser, uses the internet",
	"needs its extension inside Burp", "out-of-band callbacks, uses the internet"}

func (f *setupFlow) wizardStart() {
	a := f.agents
	w := &wizard{user: a.fresh(), project: a.fresh()}
	f.wiz = w
	path, err := w.user.selectUser()
	if err != nil {
		f.wizardProblem(err)
		return
	}
	w.user.workspace, w.user.userScope = path, true
	for i, name := range integrationNames {
		w.items = append(w.items, wizardItem{name + " — " + integrationNotes[i], true})
	}
	w.items = append(w.items, w.route(true))
	if w.path, err = w.project.selectProject(); err == nil {
		w.project.workspace = w.path
		// An earlier installation here has its own definition of Adam, which wins
		// over the user's: keep it up to date.
		_, installed := os.Lstat(filepath.Join(w.path, ".opencode", "agents", "adam-orchestrator.md"))
		w.items = append(w.items, wizardItem{"Add the evidence archive to this folder: " + w.short(w.path)[0], installed == nil})
	} else {
		w.note = "Adam works in every folder. To add the evidence archive to one, start adam-ai inside it."
	}
	f.wizardSelect()
}

func (f *setupFlow) wizardSelect() {
	f.show("wiz-select", "Select components", "Adam-AI Core (agent and skills) is always included. Enter turns a component on or off.")
	if f.wiz.note != "" {
		f.lines = append(f.lines, f.wiz.note)
	}
	f.choice = len(f.wiz.items) // Continue: the default selection is complete.
}

// short writes HOME as ~ so that paths stay readable on small terminals.
func (w *wizard) short(paths ...string) (out []string) {
	for _, p := range paths {
		if rest, ok := strings.CutPrefix(p, w.user.home+"/"); ok && w.user.home != "" {
			p = "~/" + rest
		}
		out = append(out, p)
	}
	return
}

func (w *wizard) selected(i int) bool { return i < len(w.items) && w.items[i].on }
func (w *wizard) option(n int) bool   { return w.selected(len(integrationNames) + n) }
func (w *wizard) withProject() bool   { return w.option(archiveOption) }

// route is the option for the browser's traffic. The earlier choice stands; a
// browser never configured goes through Burp. A damaged choice is replaced on
// approval.
func (w *wizard) route(on bool) wizardItem {
	w.proxy, w.routeUnread = burpProxy, false
	if w.user.browserProxy != nil {
		saved, chosen, err := w.user.browserProxy()
		w.routeUnread = err != nil
		if saved != "" {
			w.proxy = saved
		} else if chosen {
			on = false
		}
	}
	return wizardItem{"Send Playwright through Burp — proxy " + w.proxy + ", keep Burp open", on}
}

// throughBurp needs both servers: without Burp the browser connects directly.
func (w *wizard) throughBurp() bool {
	return w.option(routeOption) && w.selected(playwrightMCP) && w.selected(burpMCP)
}

func (w *wizard) integrations() (ids []int, names []string) {
	for i, name := range integrationNames {
		if w.selected(i) {
			ids, names = append(ids, i), append(names, name)
		}
	}
	return
}

func (f *setupFlow) wizardChoices() []choice {
	w := f.wiz
	switch f.screen {
	case "wiz-select":
		var out []choice
		for i, item := range w.items {
			out = append(out, choice{checkbox(item.on) + item.label, toggleAction + strconv.Itoa(i)})
		}
		return append(out, choice{"Continue", "wiz-continue"}, choice{"Back", "back"})
	case "wiz-permissions":
		return []choice{{"Fix permissions and continue", "wiz-fix"}, {"Back", "back"}}
	case "wiz-review":
		out := []choice{{"View details", "d"}, {"Back", "back"}}
		if w.userPlan.conflict == "" && w.projectPlan.conflict == "" {
			out = append([]choice{{"Install", "wiz-install"}}, out...)
		}
		return out
	case "wiz-problem":
		return []choice{{"Back", "back"}}
	case "wiz-done":
		out := []choice{{"Exit", "quit"}, {"Main menu", "wiz-home"}}
		if w.failures() != 0 {
			out = append([]choice{{"Try again", "wiz-retry"}}, out...)
		}
		return out
	}
	return nil
}

func (f *setupFlow) wizardProblem(err error) {
	lines := []string{err.Error()}
	if recovery := f.agents.projectRecovery; recovery != nil {
		if better := recovery(err); len(better) != 0 {
			lines = better
		}
	}
	f.show("wiz-problem", append([]string{"Adam cannot continue yet"}, append(lines, "Nothing was installed.")...)...)
}

func (f *setupFlow) wizardKey(key string) bool {
	w := f.wiz
	if w == nil || !strings.HasPrefix(f.screen, "wiz-") {
		return false
	}
	switch key {
	case "wiz-continue":
		w.narrow = nil
		if w.user.permissions != nil {
			narrow, err := w.user.permissions(w.withProject(), nil)
			if err != nil {
				f.wizardProblem(err)
				return true
			}
			w.narrow = narrow
		}
		if len(w.narrow) != 0 {
			f.show("wiz-permissions", append([]string{"Fix folder permissions",
				"Your account's group can write here, so Adam will not trust these paths yet. No other account belongs to that group."},
				append(w.short(w.narrow...), "Only group write is removed. Contents stay the same. Go back if you share them on purpose.")...)...)
			return true
		}
		f.wizardReview()
	case "wiz-fix":
		if _, err := w.user.permissions(w.withProject(), w.narrow); err != nil {
			f.wizardProblem(err)
			return true
		}
		if i := len(integrationNames) + routeOption; w.routeUnread {
			w.items[i] = w.route(w.items[i].on) // Readable now.
		}
		f.wizardReview()
	case "wiz-install":
		if f.screen != "wiz-review" || w.userPlan.conflict != "" || w.projectPlan.conflict != "" {
			return true
		}
		f.show("wiz-install")
		w.plan()
	case "wiz-retry":
		f.wizardStart()
		if len(f.wiz.items) == len(w.items) {
			copy(f.wiz.items, w.items) // Keep what the operator had turned off.
		}
	case "back":
		switch f.screen {
		case "wiz-permissions", "wiz-review", "wiz-problem":
			if len(w.items) == 0 {
				return false
			}
			f.wizardSelect()
		case "wiz-install":
		default:
			return false
		}
	default:
		return f.screen == "wiz-install"
	}
	return true
}

// wizardReview builds every plan before anything is approved.
func (f *setupFlow) wizardReview() {
	w := f.wiz
	w.panel, w.projectPlan, w.edited = nil, setupPlan{}, false
	var err error
	load := func(a *agentSetup) (setupPlan, error) {
		if a.cfg, err = a.read(); err != nil {
			return setupPlan{}, err
		}
		if a.readReferences != nil {
			if a.references, err = a.readReferences(); err != nil {
				return setupPlan{}, err
			}
		}
		return a.review(a.cfg, false)
	}
	if w.userPlan, err = load(w.user); err != nil {
		f.wizardProblem(err)
		return
	}
	if w.withProject() {
		if w.projectPlan, err = load(w.project); err != nil {
			f.wizardProblem(err)
			return
		}
	}
	ids, names := w.integrations()
	if len(ids) != 0 {
		if w.panel, err = w.user.openUserMCP(); err != nil {
			f.wizardProblem(err)
			return
		}
		for i := range w.panel.rows {
			w.panel.rows[i].selected = w.selected(i)
		}
		if w.selected(playwrightMCP) {
			through := w.throughBurp()
			w.panel.proxy = &through
		}
	}
	if len(ids) == 0 && w.user.openPlugin != nil {
		// An earlier plugin is updated also without servers.
		panel, err := w.user.openPlugin()
		if err != nil {
			f.wizardProblem(err)
			return
		}
		if w.edited = panel.guard == guardEdited; panel.guard == guardUpdate {
			w.panel = panel
		}
	}
	state := func(p setupPlan) string {
		switch {
		case p.conflict != "":
			return "blocked"
		case p.apply == nil:
			return "up to date"
		case p.managed:
			return "update to " + release
		}
		return "install " + release
	}
	files := func(p setupPlan) (out []string) {
		if p.managed && len(p.updated) != 0 {
			out = append(out, "To update: "+strings.Join(p.updated, ", "))
		}
		if p.managed && len(p.added) != 0 {
			out = append(out, "New: "+strings.Join(p.added, ", "))
		}
		return
	}
	lines := append([]string{"Review and confirm",
		"Adam for your user: " + state(w.userPlan) + "  /  " + w.short(w.userPlan.workspace)[0]}, files(w.userPlan)...)
	if w.withProject() {
		lines = append(append(lines, archiveStep+": "+state(w.projectPlan)+"  /  "+w.short(w.path)[0]), files(w.projectPlan)...)
	}
	if w.panel != nil {
		lines = append(lines, guardStep+": "+w.panel.guard)
	} else if w.edited {
		lines = append(lines, guardStep+": "+guardEdited)
	}
	details := slices.Concat([]string{"User plan"}, w.userPlan.lines)
	if w.withProject() {
		details = slices.Concat(details, []string{"", "Project plan"}, w.projectPlan.lines)
	}
	if len(ids) == 0 {
		lines = append(lines, "MCP servers: none")
	} else {
		lines = append(lines, "MCP servers: "+strings.Join(names, ", "),
			"They connect when OpenCode starts, in every folder. Only Adam gets their tools: it asks once for each assessment, or for each call.")
		download := false
		details = append(details, "", "MCP servers")
		for _, i := range ids {
			details = append(details, integrationNames[i]+": "+w.panel.rows[i].state)
			download = download || !w.panel.rows[i].ready
		}
		if download {
			lines = append(lines, "Downloads missing packages, up to 900 MB in total, and checks their SHA-256.")
		}
		if w.selected(playwrightMCP) {
			lines = append(lines, "Playwright opens a visible browser with network access. A hostile page that took it over could control your desktop: use a test VM.")
			if w.throughBurp() {
				lines = append(lines, "Its traffic goes through Burp at "+w.proxy+", and it accepts Burp's certificates. With Burp closed no page loads.")
				if !proxyListens(w.proxy) {
					lines = append(lines, "Attention: nothing listens on "+w.proxy+" now. Open Burp before you use Adam.")
				}
			} else {
				lines = append(lines, "It connects directly: Burp will not see its traffic.")
			}
		}
		if w.selected(interactshMCP) {
			lines = append(lines, "Interactsh is a community server and uses public oast.* hosts unless you set your own.")
		}
		if w.panel.missing != "" {
			lines = append(lines, "Attention: "+w.panel.missing)
		}
	}
	if !w.selected(playwrightMCP) {
		lines = append(lines, "Playwright is not selected: its route, through Burp or direct, stays as it was.")
	}
	lines = append(lines, "Adam can use your terminal. It asks before each command, except its scanners inside an assessment you approve.")
	lines = append(lines, "Your settings are kept. Adam adds only its own entries and a small plugin.")
	for _, p := range []setupPlan{w.userPlan, w.projectPlan} {
		for _, line := range p.migrations {
			if !strings.Contains(line, " verified owned ") { // Named above.
				lines = append(lines, line)
			}
		}
		if p.conflict != "" {
			lines = append(lines, "Conflict: "+p.conflict)
		}
	}
	if w.userPlan.conflict == "" && w.projectPlan.conflict != "" {
		lines = append(lines, "Go back and turn the evidence archive off to install the rest.")
	}
	if f.hostMissing {
		lines = append(lines, "Attention: OpenCode was not found in PATH. Install it to use Adam.")
	}
	f.show("wiz-review", lines...)
	f.advanced = details
}

func (w *wizard) plan() {
	w.steps = []wizardStep{{name: coreStep}}
	if w.withProject() {
		w.steps = append(w.steps, wizardStep{name: archiveStep})
	}
	_, names := w.integrations()
	for _, name := range names {
		w.steps = append(w.steps, wizardStep{name: name})
	}
	if w.panel != nil {
		w.steps = append(w.steps, wizardStep{name: guardStep})
	}
}

func (w *wizard) set(name, state, detail string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.steps {
		s := &w.steps[i]
		if s.name != name {
			continue
		}
		if state == "running" {
			s.since = time.Now()
		} else if wait := stepPace - time.Since(s.since); wait > 0 && !w.stopped {
			w.mu.Unlock()
			time.Sleep(wait)
			w.mu.Lock()
		}
		s.state, s.detail = state, detail
	}
}

// summary says what installing the plan does with its files.
func (p setupPlan) summary() string {
	switch {
	case len(p.updated)+len(p.added) == 0:
		return fmt.Sprintf("%d files, %s", p.current, upToDate)
	case len(p.updated)+p.current == 0:
		return fmt.Sprintf("%d files installed", len(p.added))
	}
	return fmt.Sprintf("%d updated, %d new, %d unchanged", len(p.updated), len(p.added), p.current)
}

// outcome is the title of an installation without failures.
func (w *wizard) outcome() string {
	updated := len(w.userPlan.updated)+len(w.userPlan.added)+len(w.projectPlan.updated) != 0 || w.panel != nil && w.panel.updated
	switch {
	case !w.userPlan.managed:
		return "Done! Adam " + release + " is installed."
	case updated:
		return "Done! Adam is updated to " + release + "."
	case len(w.projectPlan.added) != 0 || w.panel != nil && w.panel.changed:
		return "Done! Your changes were applied to Adam " + release + "."
	}
	return "Done! Adam " + release + " was already installed and nothing needed a change."
}

func (w *wizard) failures() (n int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, s := range w.steps {
		if s.state == "failed" {
			n++
		}
	}
	return
}

func (w *wizard) installed(name string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.ContainsFunc(w.steps, func(s wizardStep) bool { return s.name == name && s.state == "ok" })
}

func (w *wizard) coreFailed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.steps[0].state == "failed"
}

// run applies the approved plans once. Each part is a transaction of its own;
// a failure is reported beside its name instead of hiding the others.
func (w *wizard) run(ctx context.Context) {
	defer func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		why := notReached
		if ctx.Err() != nil {
			why = cancelled
		}
		for i := range w.steps {
			if w.steps[i].state == "" {
				w.steps[i].state, w.steps[i].detail = "failed", why
			}
		}
		w.done = true
	}()
	apply := func(name string, a *agentSetup, p setupPlan) bool {
		w.set(name, "running", "")
		var err error
		if p.apply != nil {
			err = p.apply()
		} else if now, e := a.review(a.cfg, false); e != nil {
			err = e
		} else if now.apply != nil || now.conflict != "" {
			err = errors.New("changed after the review; nothing was replaced")
		}
		if err != nil {
			w.set(name, "failed", err.Error())
			return false
		}
		w.set(name, "ok", p.summary())
		return true
	}
	if ctx.Err() != nil || !apply(coreStep, w.user, w.userPlan) || ctx.Err() != nil {
		return
	}
	if w.withProject() {
		w.refreshProject()
		apply(archiveStep, w.project, w.projectPlan)
	}
	ids, _ := w.integrations()
	if w.panel == nil || ctx.Err() != nil {
		return
	}
	plugin := func() {
		if w.panel.refused != "" {
			w.set(guardStep, "failed", w.panel.refused)
		} else if w.panel.guard != "" {
			w.set(guardStep, "ok", w.panel.guard)
		}
	}
	if len(ids) == 0 {
		w.set(guardStep, "running", "")
		if err := w.panel.refresh(); err != nil {
			w.panel.refused = err.Error()
		}
		plugin()
		return
	}
	w.panel.step = func(i int, state, detail string) { w.set(integrationNames[i], state, detail) }
	w.panel.load = func(i int, part float64, detail string) {
		w.mu.Lock()
		defer w.mu.Unlock()
		for n := range w.steps {
			if s := &w.steps[n]; s.name == integrationNames[i] && s.state == "running" {
				s.part, s.detail = part, detail
			}
		}
	}
	w.panel.apply(ctx)
	plugin()
	if w.panel.failed != "" {
		for _, i := range ids {
			w.mu.Lock()
			for n := range w.steps {
				if w.steps[n].name == integrationNames[i] && w.steps[n].state != "failed" {
					w.steps[n].state, w.steps[n].detail = "failed", w.panel.failed
				}
			}
			w.mu.Unlock()
		}
	}
}

// Installing for the user creates state directories that the project plan had
// listed too, which expires it. Plan it again and accept only a plan whose
// every line was already approved.
func (w *wizard) refreshProject() {
	approved := w.projectPlan
	if approved.apply == nil {
		return
	}
	fresh, err := w.project.review(w.project.cfg, false)
	if err == nil && fresh.conflict == "" && !slices.ContainsFunc(slices.Concat(fresh.lines, fresh.migrations), func(line string) bool {
		return !slices.Contains(approved.lines, line) && !slices.Contains(approved.migrations, line)
	}) {
		w.projectPlan = fresh
	}
}

func (w *wizard) next() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg { return wizardTick{w} })
}

func (w *wizard) begin() tea.Cmd {
	w.started = true
	ctx, cancel := context.WithTimeout(context.Background(), wizardLimit)
	w.cancel = cancel
	go func() {
		defer cancel()
		w.run(ctx)
	}()
	return w.next()
}

// stop asks the installation to end. A step that already started finishes its
// own transaction; nothing after it begins, and no server is registered.
func (w *wizard) stop() {
	w.mu.Lock()
	w.stopped = true
	w.mu.Unlock()
	w.cancel()
}

func (w *wizard) stepLines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for _, s := range w.steps {
		icon := "·"
		switch s.state {
		case "ok":
			icon = "✓"
		case "failed":
			icon = "✗"
		case "running":
			icon = string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[w.frame%10])
		}
		line := icon + " " + s.name
		if s.detail != "" {
			line += ": " + s.detail
		}
		out = append(out, line)
	}
	return out
}

func (f *setupFlow) wizardProgress() {
	w := f.wiz
	w.frame++
	w.mu.Lock()
	done, stopped, finished, part := w.done, w.stopped, 0, 0.0
	for _, s := range w.steps {
		switch s.state {
		case "ok":
			finished++
		case "running":
			part = s.part
		}
	}
	total := len(w.steps)
	w.mu.Unlock()
	const width = 30
	percent := (float64(finished) + part) / float64(total)
	filled := int(width * percent)
	bar := fmt.Sprintf("%s%s  %d / %d  %d%%", strings.Repeat("█", filled), strings.Repeat("░", width-filled), finished, total, int(100*percent))
	if !done {
		title := "Installing Adam " + release
		if w.userPlan.managed {
			title = "Updating Adam to " + release
		}
		if stopped {
			title = "Cancelling: the current step is finishing"
		}
		f.lines = append([]string{title, bar}, w.stepLines()...)
		return
	}
	title := w.outcome()
	if n := w.failures(); n != 0 {
		title = fmt.Sprintf("Completed with errors: %d of %d not installed", n, total)
		if stopped {
			title = fmt.Sprintf("Installation cancelled: %d of %d not installed", n, total)
		}
	}
	f.show("wiz-done", append([]string{title, bar}, w.stepLines()...)...)
	for i, p := range []setupPlan{w.userPlan, w.projectPlan} {
		if !p.managed || !w.installed([]string{coreStep, archiveStep}[i]) {
			continue // A first installation needs no list.
		}
		where := []string{"", " in this folder"}[i]
		if len(p.updated) != 0 {
			f.lines = append(f.lines, "Updated"+where+": "+strings.Join(p.updated, ", "))
		}
		if len(p.added) != 0 {
			f.lines = append(f.lines, "New"+where+": "+strings.Join(p.added, ", "))
		}
	}
	if w.edited {
		f.lines = append(f.lines, guardStep+": "+guardEdited)
	}
	if w.userPlan.managed {
		f.lines = append(f.lines, "Your own settings and models stay as you had them.")
	}
	f.lines = append(f.lines, "", "Next steps")
	if w.coreFailed() {
		f.lines = append(f.lines, "Adam is not ready. Fix the cause above, then choose Try again.")
		return
	}
	n := 0
	add := func(s string) { n++; f.lines = append(f.lines, fmt.Sprintf("%d. %s", n, s)) }
	if w.installed(integrationNames[burpMCP]) {
		add("In Burp: Extensions > BApp Store > MCP Server > Install. Leave Burp open.")
	}
	add("Close OpenCode if it is open. Run opencode in any folder.")
	add("Choose the adam-orchestrator agent.")
}
