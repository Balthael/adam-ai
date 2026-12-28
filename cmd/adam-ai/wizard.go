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
	hadDaybreak   bool         // the settings already asked for it
	user, project *agentSetup
	path, note    string // project directory, or why it is not offered
	userPlan      setupPlan
	projectPlan   setupPlan
	panel         *mcpPanel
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
	routeOption = iota
	daybreakOption
	archiveOption // only when started inside a folder
)

const (
	daybreakStep = "OpenAI Daybreak Blue"
	archiveStep  = "Evidence archive in this folder"
)

type wizardItem struct {
	label string
	on    bool
}

type wizardStep struct{ name, state, detail string }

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
	w.hadDaybreak = w.user.daybreak != nil && w.user.daybreak()
	w.items = append(w.items, w.route(true),
		wizardItem{"OpenAI Daybreak Blue with " + daybreakModel + " — only if OpenAI approved you", w.hadDaybreak})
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
	w.panel, w.projectPlan = nil, setupPlan{}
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
	state := func(p setupPlan) string {
		switch {
		case p.conflict != "":
			return "blocked"
		case p.apply == nil:
			return "up to date"
		case p.managed:
			return "update"
		}
		return "install"
	}
	lines := []string{"Review and confirm",
		"Adam for your user: " + state(w.userPlan) + "  /  " + w.short(w.userPlan.workspace)[0]}
	if w.withProject() {
		lines = append(lines, archiveStep+": "+state(w.projectPlan)+"  /  "+w.short(w.path)[0])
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
	switch {
	case w.option(daybreakOption):
		lines = append(lines, "OpenAI: requests to "+daybreakModel+" will ask for Daybreak Blue, in every folder. It grants no access: OpenAI must have approved your account.")
	case w.hadDaybreak:
		lines = append(lines, "OpenAI: Daybreak Blue stays in your OpenCode settings. To stop using it, remove it there.")
	}
	lines = append(lines, "Your settings are kept. Adam adds only its own entries and a small plugin.")
	for _, p := range []setupPlan{w.userPlan, w.projectPlan} {
		lines = append(lines, p.migrations...)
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
	w.steps = []wizardStep{{name: "Adam agent and skills"}}
	if w.withProject() {
		w.steps = append(w.steps, wizardStep{name: archiveStep})
	}
	_, names := w.integrations()
	for _, name := range names {
		w.steps = append(w.steps, wizardStep{name: name})
	}
	if w.option(daybreakOption) {
		w.steps = append(w.steps, wizardStep{name: daybreakStep})
	}
}

func (w *wizard) set(name, state, detail string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.steps {
		if w.steps[i].name == name {
			w.steps[i].state, w.steps[i].detail = state, detail
		}
	}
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
		w.set(name, "ok", "")
		return true
	}
	if ctx.Err() != nil || !apply("Adam agent and skills", w.user, w.userPlan) || ctx.Err() != nil {
		return
	}
	if w.withProject() {
		w.refreshProject()
		apply(archiveStep, w.project, w.projectPlan)
	}
	if ids, _ := w.integrations(); len(ids) != 0 && ctx.Err() == nil {
		w.runServers(ctx, ids)
	}
	// Last: the servers' plan expects the settings it reviewed.
	if w.option(daybreakOption) && ctx.Err() == nil {
		w.set(daybreakStep, "running", "")
		if err := w.user.enableDaybreak(); err != nil {
			w.set(daybreakStep, "failed", err.Error())
		} else {
			w.set(daybreakStep, "ok", "")
		}
	}
}

func (w *wizard) runServers(ctx context.Context, ids []int) {
	w.panel.step = func(i int, state, detail string) { w.set(integrationNames[i], state, detail) }
	w.panel.apply(ctx)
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
	done, stopped, finished := w.done, w.stopped, 0
	for _, s := range w.steps {
		if s.state == "ok" || s.state == "failed" {
			finished++
		}
	}
	total := len(w.steps)
	w.mu.Unlock()
	if !done {
		const width = 30
		filled := width * finished / total
		title := "Installing"
		if stopped {
			title = "Cancelling: the current step is finishing"
		}
		f.lines = append([]string{title,
			fmt.Sprintf("%s%s  %d / %d", strings.Repeat("█", filled), strings.Repeat("░", width-filled), finished, total)}, w.stepLines()...)
		return
	}
	title := "Done! Adam is ready."
	if n := w.failures(); n != 0 {
		title = fmt.Sprintf("Completed with errors: %d of %d not installed", n, total)
		if stopped {
			title = fmt.Sprintf("Installation cancelled: %d of %d not installed", n, total)
		}
	}
	f.show("wiz-done", append([]string{title}, w.stepLines()...)...)
	if w.panel != nil && len(w.panel.kept) != 0 {
		f.lines = append(f.lines, "Your existing registrations were kept as they are: "+strings.Join(w.panel.kept, ", "))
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
