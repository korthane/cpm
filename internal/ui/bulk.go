package ui

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/korthane/cpm/internal/claudecli"
	"github.com/korthane/cpm/internal/model"
)

// maxPromptNames caps the plugin names the update-all prompt lists.
const maxPromptNames = 10

// bulkStep is one CLI update of a bulk run: a marketplace when marketplace is
// set, otherwise plugin.
type bulkStep struct {
	plugin      claudecli.PluginID
	marketplace string
}

// bulkStepMsg reports a finished step; unlike a plain actionDoneMsg it does
// not release the column, which may have more steps queued.
type bulkStepMsg actionDoneMsg

// bulkPlan is what a bulk key would do: one queue of steps per column, and
// what it leaves out. skipped counts known installs (or marketplaces) cpm must
// not touch; notLoaded and unknownMarkets count profiles about which too
// little is known to call anything up to date.
type bulkPlan struct {
	queues         [][]bulkStep
	skipped        int
	notLoaded      int
	unknownMarkets int
}

// bulkRun is a plan in progress. Columns run their queues in parallel, each
// queue one step at a time, so a config dir never has two writers.
type bulkRun struct {
	bulkPlan
	// what describes the whole run in the progress and prompt texts. target
	// is the one plugin or marketplace it updates, empty for several.
	what    string
	target  string
	total   int
	updated int
	failed  int
	// firstFailure describes the first failed step for the summary.
	firstFailure string
	// reload marks columns with a step that changed, or may have changed,
	// the profile.
	reload []bool
}

func newBulkRun(plan bulkPlan, what, target string) *bulkRun {
	return &bulkRun{
		bulkPlan: plan,
		what:     what,
		target:   target,
		total:    plan.steps(),
		reload:   make([]bool, len(plan.queues)),
	}
}

func (p bulkPlan) steps() int {
	n := 0
	for _, q := range p.queues {
		n += len(q)
	}
	return n
}

func (p bulkPlan) profiles() int {
	n := 0
	for _, q := range p.queues {
		if len(q) > 0 {
			n++
		}
	}
	return n
}

// leftOut lists the non-zero counts of what the plan does not cover.
func (p bulkPlan) leftOut() []string {
	var parts []string
	if p.skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", p.skipped))
	}
	if p.notLoaded > 0 {
		parts = append(parts, plural(p.notLoaded, "profile")+" not loaded")
	}
	return parts
}

// emptyText is the status for a plan without steps. settled is the claim to
// make when the plan covers everything; with gaps, those of the plan and the
// caller's own, only the gaps are reported.
func (p bulkPlan) emptyText(settled string, gaps ...string) string {
	parts := append(p.leftOut(), gaps...)
	if p.unknownMarkets > 0 {
		parts = append(parts, unknownMarketsText(p.unknownMarkets))
	}
	if len(parts) == 0 {
		return settled
	}
	return "nothing to update: " + strings.Join(parts, ", ")
}

func (r *bulkRun) progress() string {
	return fmt.Sprintf("updating %s… %d/%d", r.what, r.updated+r.failed, r.total)
}

func (r *bulkRun) summary() message {
	lead := fmt.Sprintf("updated %d", r.updated)
	if r.target != "" {
		lead = fmt.Sprintf("updated %s in %s", r.target, plural(r.updated, "profile"))
	}
	parts := []string{lead}
	if r.failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", r.failed))
	}
	text := strings.Join(append(parts, r.leftOut()...), ", ")
	if r.failed > 0 {
		text += ": " + r.firstFailure
	}
	return message{text: text, isErr: r.failed > 0}
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func unknownMarketsText(n int) string {
	return "marketplaces of " + plural(n, "profile") + " unknown"
}

// unknownMarkets counts the loaded profiles whose marketplace list failed:
// their own catalogs went unread, so nothing proves their plugins current.
func (m Model) unknownMarkets() int {
	n := 0
	for i := range m.columns {
		if m.columns[i].status == statusLoaded && m.columns[i].plugins.MarketplacesUnknown {
			n++
		}
	}
	return n
}

func (m Model) newBulkPlan() bulkPlan {
	plan := bulkPlan{queues: make([][]bulkStep, len(m.columns))}
	for i := range m.columns {
		if m.columns[i].status != statusLoaded {
			plan.notLoaded++
		}
	}
	return plan
}

// planPluginUpdates covers every outdated install in rows. It applies the same
// limits as the single update: user scope, an idle profile, no flag-like name.
func (m Model) planPluginUpdates(rows []model.PluginRow) bulkPlan {
	plan := m.newBulkPlan()
	plan.unknownMarkets = m.unknownMarkets()
	for _, row := range rows {
		for i, cell := range row.Cells {
			if !cell.Outdated {
				continue
			}
			userScope := cell.Scope == "" || cell.Scope == "user"
			if !userScope || m.columns[i].busy || strings.HasPrefix(row.ID.String(), "-") {
				plan.skipped++
				continue
			}
			plan.queues[i] = append(plan.queues[i], bulkStep{plugin: row.ID})
		}
	}
	return plan
}

// planMarketplaceUpdates covers every profile that has the marketplace.
func (m Model) planMarketplaceUpdates(row model.MarketplaceRow) bulkPlan {
	plan := m.newBulkPlan()
	for i, cell := range row.Cells {
		col := m.columns[i]
		switch {
		case col.status != statusLoaded:
		case col.plugins.MarketplacesUnknown:
			plan.skipped++
		case !cell.Configured:
		case col.busy || strings.HasPrefix(row.Name, "-"):
			plan.skipped++
		default:
			plan.queues[i] = []bulkStep{{marketplace: row.Name}}
		}
	}
	return plan
}

// incomparableInstalls counts the profiles whose installed version says nothing
// about being current.
func incomparableInstalls(row model.PluginRow) int {
	n := 0
	for _, cell := range row.Cells {
		if cell.State != model.Absent && !model.IsComparableVersion(cell.Version) {
			n++
		}
	}
	return n
}

// startUpdateEverywhere updates the selected plugin or marketplace in every
// profile that has it (and, for a plugin, is behind).
func (m Model) startUpdateEverywhere() (tea.Model, tea.Cmd) {
	if m.bulk != nil {
		m.refuseDuringBulk("an update is in progress")
		return m, nil
	}
	sel, ok := m.selectedPluginRef()
	if !ok {
		return m, nil
	}
	group := sel.groups[sel.ref.group]
	var plan bulkPlan
	var target, settled string
	var gaps []string
	if sel.ref.kind == rowMarketplace {
		plan = m.planMarketplaceUpdates(group.Marketplace)
		target = "marketplace " + group.Marketplace.Name
		settled = target + " is not configured in any profile"
	} else {
		row := group.Plugins[sel.ref.plugin]
		plan = m.planPluginUpdates([]model.PluginRow{row})
		target = row.ID.String()
		settled = target + " is already up to date in all profiles"
		if row.LatestVersion == "" {
			settled = "the latest version of " + target + " is unknown"
		} else if n := incomparableInstalls(row); n > 0 {
			gaps = append(gaps, fmt.Sprintf("installed version of %s unknown in %s",
				target, plural(n, "profile")))
		}
	}
	if plan.steps() == 0 {
		m.setStatus(plan.emptyText(settled, gaps...), false)
		return m, nil
	}
	return m.startBulk(newBulkRun(plan,
		fmt.Sprintf("%s in %s", target, plural(plan.profiles(), "profile")), target))
}

// confirmUpdateAll arms the prompt for updating every outdated plugin the
// filters keep. It reads the groups, not the visible rows: folded and
// scrolled-off plugins count.
func (m Model) confirmUpdateAll() (tea.Model, tea.Cmd) {
	if m.bulk != nil {
		m.refuseDuringBulk("an update is in progress")
		return m, nil
	}
	groups, _ := m.pluginGroups()
	var rows []model.PluginRow
	for _, g := range groups {
		rows = append(rows, g.Plugins...)
	}
	plan := m.planPluginUpdates(rows)
	if plan.steps() == 0 {
		m.setStatus(plan.emptyText("no outdated plugins to update"), false)
		return m, nil
	}
	names := plan.pluginNames(rows)
	m.pending = &pendingAction{
		verb: "update",
		bulk: newBulkRun(plan,
			fmt.Sprintf("%s in %s", plural(len(names), "plugin"), plural(plan.profiles(), "profile")), ""),
		names: names,
	}
	return m, nil
}

// pluginNames lists the planned plugins in the order of rows, by bare name
// unless two of them share it.
func (p bulkPlan) pluginNames(rows []model.PluginRow) []string {
	planned := map[claudecli.PluginID]bool{}
	for _, q := range p.queues {
		for _, s := range q {
			planned[s.plugin] = true
		}
	}
	sameName := map[string]int{}
	for id := range planned {
		sameName[id.Name]++
	}
	names := make([]string, 0, len(planned))
	for _, row := range rows {
		switch {
		case !planned[row.ID]:
		case sameName[row.ID.Name] > 1:
			names = append(names, row.ID.String())
		default:
			names = append(names, row.ID.Name)
		}
	}
	return names
}

// startBulk occupies every column with work and fires its first step.
func (m Model) startBulk(run *bulkRun) (tea.Model, tea.Cmd) {
	m.bulk = run
	var cmds []tea.Cmd
	for i, q := range run.queues {
		if len(q) == 0 {
			continue
		}
		m.columns[i].busy = true
		cmds = append(cmds, m.runBulkStep(i, q[0]))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) runBulkStep(index int, step bulkStep) tea.Cmd {
	dir := m.columns[index].profile.Path
	action := runPluginAction(m.runner, index, dir, step.plugin, "update")
	if step.marketplace != "" {
		action = runMarketplaceAction(m.runner, index, dir, "update", step.marketplace, "")
	}
	return func() tea.Msg { return bulkStepMsg(action().(actionDoneMsg)) }
}

// finishBulkStep records a step's result and fires the column's next step.
// The last step of a column releases and reloads it; the last one of the run
// leaves the summary.
func (m Model) finishBulkStep(msg bulkStepMsg) (tea.Model, tea.Cmd) {
	run := m.bulk
	col := &m.columns[msg.index]
	if msg.err != nil {
		run.failed++
		if run.firstFailure == "" {
			run.firstFailure = col.profile.Label + ": " + failureReason(msg.err)
			// The summary of a single target names it already; a second time
			// would push the error off the line.
			if run.target == "" {
				run.firstFailure = msg.target + " in " + run.firstFailure
			}
		}
		// Only a timed-out step may have written before it failed.
		run.reload[msg.index] = run.reload[msg.index] || msg.uncertain
	} else {
		run.updated++
		run.reload[msg.index] = true
	}

	run.queues[msg.index] = run.queues[msg.index][1:]
	if queue := run.queues[msg.index]; len(queue) > 0 {
		return m, m.runBulkStep(msg.index, queue[0])
	}

	col.busy = false
	var cmd tea.Cmd
	if run.reload[msg.index] {
		cmd = m.reloadColumn(msg.index,
			col.latest.Stale && !refreshedAllCatalogs(actionDoneMsg(msg), *col))
	}
	if run.steps() == 0 {
		m.bulk = nil
		m.summary = run.summary()
		if m.statusFromBulk {
			m.setStatus("", false)
		}
	}
	return m, cmd
}

// failureReason shortens a CLI error to its cause: the summary names the target
// already and is cut at the terminal width.
func failureReason(err error) string {
	if runErr, ok := errors.AsType[*claudecli.RunError](err); ok {
		return runErr.Reason()
	}
	return err.Error()
}

// refuseDuringBulk sets a refusal that is only true while the bulk run lasts,
// so the end of the run drops it instead of leaving it behind the summary.
func (m *Model) refuseDuringBulk(text string) {
	m.setStatus(text, true)
	m.statusFromBulk = m.bulk != nil
}

// packNames renders names as a comma-separated list of at most rows lines of
// at most width cells. It lists up to maxPromptNames and counts the others as
// `+N more`, dropping names from the end until the list fits. A width of 0
// means unknown and does not limit the lines.
func packNames(names []string, width, rows int) []string {
	for n := min(maxPromptNames, len(names)); n > 0; n-- {
		items := slices.Clone(names[:n])
		if rest := len(names) - n; rest > 0 {
			items = append(items, fmt.Sprintf("+%d more", rest))
		}
		if lines, ok := wrapItems(items, width, rows); ok {
			return lines
		}
	}
	return []string{fmt.Sprintf("+%d more", len(names))}
}

func wrapItems(items []string, width, rows int) ([]string, bool) {
	lines := []string{""}
	for i, item := range items {
		if i < len(items)-1 {
			item += ","
		}
		last := &lines[len(lines)-1]
		joined := item
		if *last != "" {
			joined = *last + " " + item
		}
		if width <= 0 || lipgloss.Width(joined) <= width {
			*last = joined
			continue
		}
		if *last == "" || lipgloss.Width(item) > width || len(lines) == rows {
			return nil, false
		}
		lines = append(lines, item)
	}
	return lines, true
}
