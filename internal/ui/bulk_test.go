package ui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/korthane/cpm/internal/claudecli"
)

// at installs name@mp at version in user scope.
func at(name, version string) claudecli.InstalledPlugin {
	return claudecli.InstalledPlugin{
		ID:      claudecli.PluginID{Name: name, Marketplace: "mp"},
		Version: version, Enabled: true, Scope: "user",
	}
}

func having(installed ...claudecli.InstalledPlugin) claudecli.PluginData {
	return claudecli.PluginData{Installed: installed}
}

// behindModel is modelWithCells where version 2.0.0 is the latest of every
// installed plugin, except those named "unversioned".
func behindModel(t *testing.T, runner *claudecli.FakeRunner, perProfile ...claudecli.PluginData) Model {
	t.Helper()
	latest := claudecli.LatestVersions{Versions: map[claudecli.PluginID]string{}}
	for _, data := range perProfile {
		for _, p := range data.Installed {
			if p.ID.Name != "unversioned" {
				latest.Versions[p.ID] = "2.0.0"
			}
		}
	}
	m := modelWithCells(t, runner, perProfile...)
	for i, data := range perProfile {
		loaded, _ := m.Update(profileLoadedMsg{index: i, plugins: data, latest: latest})
		m = loaded.(Model)
	}
	return m
}

func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

// stepMsgs runs cmd and returns the bulk results it produced.
func stepMsgs(t *testing.T, cmd tea.Cmd) []bulkStepMsg {
	t.Helper()
	var steps []bulkStepMsg
	for _, msg := range drain(t, cmd) {
		if s, ok := msg.(bulkStepMsg); ok {
			steps = append(steps, s)
		}
	}
	return steps
}

// runSteps applies bulk results, and those of the steps they start, until the
// run ends. Reloads are left in flight.
func runSteps(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	queue := stepMsgs(t, cmd)
	for len(queue) > 0 {
		next, more := update(t, m, queue[0])
		m = next
		queue = append(queue[1:], stepMsgs(t, more)...)
	}
	return m
}

func updateCalls(runner *claudecli.FakeRunner) []string {
	var calls []string
	for _, c := range pluginCalls(runner, "update") {
		calls = append(calls, c.ProfileDir+" "+c.Args[4])
	}
	slices.Sort(calls)
	return calls
}

func wantStatus(t *testing.T, m Model, want string) {
	t.Helper()
	if got := renderedStatus(m); got != want {
		t.Errorf("status line = %q, want %q", got, want)
	}
}

// exitCode is the error of a process that ended with that code.
type exitCode int

func (c exitCode) Error() string { return fmt.Sprintf("exit status %d", int(c)) }
func (c exitCode) ExitCode() int { return int(c) }

func fails(calls ...string) *claudecli.FakeRunner {
	r := &claudecli.FakeRunner{ResponsesByDir: map[string]map[string]claudecli.FakeResponse{}}
	for _, c := range calls {
		dir, id, _ := strings.Cut(c, " ")
		if r.ResponsesByDir[dir] == nil {
			r.ResponsesByDir[dir] = map[string]claudecli.FakeResponse{}
		}
		r.ResponsesByDir[dir]["plugin update --scope user "+id] = claudecli.FakeResponse{Err: errors.New("boom")}
	}
	return r
}

func TestUpdateEverywhereTouchesOnlyOutdatedInstalls(t *testing.T) {
	runner := &claudecli.FakeRunner{}
	disabled := at("foo", "1.0.0")
	disabled.Enabled = false
	m := behindModel(t, runner,
		having(at("foo", "1.0.0")), having(disabled), having(at("foo", "2.0.0")), having(at("bar", "1.0.0")))
	// The selected column holds no foo: the key acts on the row.
	m = typeKeys(t, m, "down", "down", "right", "right", "right")

	m, cmd := press(t, m, "U")
	wantStatus(t, m, "updating 0/2: foo@mp in 2 profiles…")
	m = runSteps(t, m, cmd)

	if got, want := updateCalls(runner), []string{"/h/p0 foo@mp", "/h/p1 foo@mp"}; !slices.Equal(got, want) {
		t.Errorf("updates = %v, want %v", got, want)
	}
	wantStatus(t, m, "updated foo@mp in 2 profiles")
}

func TestUpdateEverywhereWithNothingToDo(t *testing.T) {
	project := at("foo", "1.0.0")
	project.Scope = "project"
	unknown := having(at("foo", "2.0.0"))
	unknown.MarketplacesUnknown = true
	const versionUnknown = "nothing to update: installed version of foo@mp unknown in 1 profile"

	tests := []struct {
		name  string
		data  claudecli.PluginData
		setup func(*Model)
		want  string
	}{
		{"current", having(at("foo", "2.0.0")), nil, "foo@mp is already up to date in all profiles"},
		{"latest unknown", having(at("unversioned", "1.0.0")), nil, "the latest version of unversioned@mp is unknown"},
		{"installed unknown", having(at("foo", "")), nil, versionUnknown},
		{"installed commit hash", having(at("foo", "0a1b2c3d4e5f")), nil, versionUnknown},
		{"project scope", having(project), nil, "nothing to update: 1 skipped"},
		{"flag-like name", having(at("-foo", "1.0.0")), nil, "nothing to update: 1 skipped"},
		{"busy", having(at("foo", "1.0.0")), func(m *Model) { m.columns[0].busy = true }, "nothing to update: 1 skipped"},
		{"other profile errored", having(at("foo", "2.0.0")), func(m *Model) { m.columns[1].status = statusError },
			"nothing to update: 1 profile not loaded"},
		{"latest unknown, other profile loading", having(at("unversioned", "1.0.0")),
			func(m *Model) { m.columns[1].status = statusLoading }, "nothing to update: 1 profile not loaded"},
		{"marketplaces unknown", unknown, nil, "nothing to update: marketplaces of 1 profile unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &claudecli.FakeRunner{}
			m := behindModel(t, runner, tt.data, claudecli.PluginData{})
			m, _ = press(t, m, "down")
			if tt.setup != nil {
				tt.setup(&m)
			}

			m, cmd := press(t, m, "U")
			if cmd != nil || m.bulk != nil {
				t.Fatalf("U started a run without steps")
			}
			wantStatus(t, m, tt.want)

			m, _ = press(t, m, "A")
			if m.pending != nil {
				t.Fatalf("A opened a prompt without steps")
			}
			want := tt.want
			if want == versionUnknown || !strings.HasPrefix(want, "nothing to update") {
				want = "no outdated plugins to update"
			}
			wantStatus(t, m, want)
		})
	}
}

func TestBulkRunPossibleAfterEmptyPlan(t *testing.T) {
	m := behindModel(t, &claudecli.FakeRunner{}, having(at("bar", "2.0.0"), at("foo", "1.0.0")))
	m = typeKeys(t, m, "down", "U", "down")
	if _, cmd := press(t, m, "U"); cmd == nil {
		t.Error("U on an outdated plugin did nothing after an empty plan")
	}
}

func TestBulkRunIsSequentialPerProfileAndParallelAcross(t *testing.T) {
	runner := fails("/h/p0 bar@mp")
	two := having(at("bar", "1.0.0"), at("foo", "1.0.0"))
	m := behindModel(t, runner, two, two)

	m, _ = press(t, m, "A")
	m, cmd := press(t, m, "y")
	first := stepMsgs(t, cmd)
	if got, want := updateCalls(runner), []string{"/h/p0 bar@mp", "/h/p1 bar@mp"}; !slices.Equal(got, want) {
		t.Fatalf("first wave = %v, want %v", got, want)
	}

	// The failed first step of p0 must not stop its second one.
	m, cmd = update(t, m, first[0])
	if !m.columns[0].busy || m.columns[0].status != statusLoaded {
		t.Error("p0 was released or reloaded between its steps")
	}
	wantStatus(t, m, "updating 1/4: 2 plugins in 2 profiles…")
	second := stepMsgs(t, cmd)
	if len(second) != 1 || second[0].target != "foo@mp" || second[0].index != 0 {
		t.Fatalf("after p0's first step came %+v, want foo@mp in p0", second)
	}
	m, _ = update(t, m, second[0])
	if m.columns[0].busy || m.columns[0].status != statusLoading {
		t.Error("p0 is not reloading after its last step")
	}
	m, cmd = update(t, m, first[1])
	m = runSteps(t, m, cmd)

	if m.bulk != nil {
		t.Error("run still active after its last step")
	}
	wantStatus(t, m, "1 failed: bar@mp in p0: boom; updated 3")
	if !m.summary.isErr {
		t.Error("summary of a failed run is not styled as an error")
	}
}

func TestBulkRunReloadsOnlyChangedProfiles(t *testing.T) {
	m := behindModel(t, fails("/h/p0 foo@mp", "/h/p1 foo@mp"),
		having(at("foo", "1.0.0")), having(at("foo", "1.0.0")), having(at("foo", "1.0.0")))
	m, _ = press(t, m, "down")
	m, cmd := press(t, m, "U")
	for _, s := range stepMsgs(t, cmd) {
		s.uncertain = s.index == 1
		m, _ = update(t, m, s)
	}

	for i, want := range []loadStatus{statusLoaded, statusLoading, statusLoading} {
		if got := m.columns[i].status; got != want {
			t.Errorf("p%d status = %v, want %v", i, got, want)
		}
		if m.columns[i].busy {
			t.Errorf("p%d still busy", i)
		}
	}
	wantStatus(t, m, "2 failed: foo@mp in p0: boom; updated 1")
}

func TestBulkStepDerivesUncertainFromTimeout(t *testing.T) {
	old := cmdTimeout
	cmdTimeout = 10 * time.Millisecond
	t.Cleanup(func() { cmdTimeout = old })
	m := modelWithCells(t, &claudecli.FakeRunner{}, installedFoo(true))
	m.runner = ctxWaitRunner{}

	for _, step := range []bulkStep{{plugin: fooID}, {marketplace: "mp"}} {
		if msg := m.runBulkStep(0, step)().(bulkStepMsg); msg.err == nil || !msg.uncertain {
			t.Errorf("timed-out step %+v = %+v, want err and uncertain", step, msg)
		}
	}
}

func TestBulkSummaryCountsWhatWasLeftOut(t *testing.T) {
	project := at("foo", "1.0.0")
	project.Scope = "project"
	m := behindModel(t, &claudecli.FakeRunner{},
		having(at("foo", "1.0.0")), having(project), having(at("foo", "1.0.0")), claudecli.PluginData{})
	m, _ = press(t, m, "down")
	m.columns[2].busy = true
	m.columns[3].status = statusError

	m, cmd := press(t, m, "U")
	m = runSteps(t, m, cmd)
	wantStatus(t, m, "updated foo@mp in 1 profile, 2 skipped, 1 profile not loaded")
}

func TestBulkRunGatesItsProfiles(t *testing.T) {
	runner := &claudecli.FakeRunner{}
	m := behindModel(t, runner, having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
	m, _ = press(t, m, "down")
	m, cmd := press(t, m, "U")

	for _, key := range []string{"U", "A"} {
		m, _ = press(t, m, key)
		wantStatus(t, m, "an update is in progress")
		if m.pending != nil {
			t.Errorf("%s armed a prompt during a run", key)
		}
	}
	m, _ = press(t, m, "d")
	wantStatus(t, m, "p0 has an action in progress")

	// r reloads the idle profile only.
	m, _ = press(t, m, "r")
	if m.columns[0].status != statusLoaded || m.columns[1].status != statusLoading {
		t.Errorf("reload during a run: p0 %v, p1 %v, want only p1 loading", m.columns[0].status, m.columns[1].status)
	}

	m, _ = press(t, m, "U")
	m = runSteps(t, m, cmd)
	m, _ = press(t, m, "k")
	wantStatus(t, m, "")
}

func TestBulkSummarySurvivesPrompt(t *testing.T) {
	for _, answer := range []string{"y", "n"} {
		t.Run(answer, func(t *testing.T) {
			m := behindModel(t, fails("/h/p0 foo@mp"), having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
			m, _ = press(t, m, "down")
			m, cmd := press(t, m, "U")
			m = typeKeys(t, m, "right", "x")
			m = runSteps(t, m, cmd)
			wantStatus(t, m, "uninstall foo@mp from p1? y/n")

			m, _ = press(t, m, answer)
			wantStatus(t, m, "1 failed: foo@mp in p0: boom; updated 0")
		})
	}
}

func TestOtherResultWaitsBehindBulkSummary(t *testing.T) {
	start := func(t *testing.T) Model {
		m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
		m, _ = press(t, m, "down")
		m, cmd := press(t, m, "U")
		return runSteps(t, m, cmd)
	}
	failure := actionDoneMsg{index: 1, verb: "disable", target: "foo@mp", err: errors.New("bang")}
	const text = "disable foo@mp in p1 failed: bang"

	t.Run("navigation", func(t *testing.T) {
		m, _ := update(t, start(t), failure)
		wantStatus(t, m, "updated foo@mp in 1 profile")
		m, _ = press(t, m, "j")
		wantStatus(t, m, text)
		m, _ = press(t, m, "j")
		wantStatus(t, m, "")
	})
	t.Run("arrived during the run, after a refusal", func(t *testing.T) {
		m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
		m, _ = press(t, m, "down")
		m, cmd := press(t, m, "U")
		m, _ = press(t, m, "U")
		m, _ = update(t, m, failure)
		m = runSteps(t, m, cmd)
		wantStatus(t, m, "updated foo@mp in 1 profile")
		m, _ = press(t, m, "j")
		wantStatus(t, m, text)
	})
	for _, key := range []string{"tab", "o", "enter"} {
		t.Run(key+" in the filter input", func(t *testing.T) {
			m, _ := press(t, start(t), "/")
			// The key that opened the input dismissed the first summary.
			m.summary = message{text: "updated 1"}
			m, _ = update(t, m, failure)
			m, _ = press(t, m, key)
			wantStatus(t, m, text)
		})
	}
}

func TestBulkProgressNeverReplacesMessage(t *testing.T) {
	m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0")),
		having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
	m, _ = press(t, m, "down")
	m, cmd := press(t, m, "U")
	steps := stepMsgs(t, cmd)
	m, _ = update(t, m, actionDoneMsg{index: 2, verb: "disable", target: "foo@mp", err: errors.New("bang")})
	m, _ = update(t, m, steps[0])
	wantStatus(t, m, "disable foo@mp in p2 failed: bang")
	m, _ = press(t, m, "right")
	wantStatus(t, m, "updating 1/2: foo@mp in 2 profiles…")
}

func TestUpdateMarketplaceEverywhere(t *testing.T) {
	runner := &claudecli.FakeRunner{}
	with := withMarketplace(claudecli.PluginData{}, "mp", "a1b2c3", "2026-06-28")
	other := withMarketplace(claudecli.PluginData{}, "zz", "a1b2c3", "2026-06-28")
	unknown := claudecli.PluginData{MarketplacesUnknown: true}
	m := behindModel(t, runner, with, with, with, other, unknown)
	m.columns[0].latest.Stale = true
	m.columns[1].busy = true

	m, cmd := press(t, m, "U")
	wantStatus(t, m, "updating 0/2: marketplace mp in 2 profiles…")
	m = runSteps(t, m, cmd)

	var dirs []string
	for _, c := range marketplaceCalls(runner, "update") {
		dirs = append(dirs, c.ProfileDir+" "+strings.Join(c.Args[3:], " "))
	}
	slices.Sort(dirs)
	if want := []string{"/h/p0 mp", "/h/p2 mp"}; !slices.Equal(dirs, want) {
		t.Errorf("marketplace updates = %v, want %v", dirs, want)
	}
	wantStatus(t, m, "updated marketplace mp in 2 profiles, 2 skipped")
}

func TestUpdateOnlyMarketplaceEverywhereClearsStale(t *testing.T) {
	one := withMarketplace(claudecli.PluginData{}, "mp", "a1b2c3", "2026-06-28")
	two := withMarketplace(one, "zz", "a1b2c3", "2026-06-28")
	m := behindModel(t, okRunner(), one, two)
	m.columns[0].latest.Stale, m.columns[1].latest.Stale = true, true

	m, cmd := press(t, m, "U")
	for _, s := range stepMsgs(t, cmd) {
		next, reload := update(t, m, s)
		m = next
		for _, msg := range drain(t, reload) {
			if _, tick := msg.(spinner.TickMsg); !tick {
				m, _ = update(t, m, msg)
			}
		}
	}
	if m.columns[0].latest.Stale || !m.columns[1].latest.Stale {
		t.Errorf("stale = %v, %v; want cleared only for the profile's only marketplace",
			m.columns[0].latest.Stale, m.columns[1].latest.Stale)
	}
}

func TestUpdateMarketplaceEverywhereWithNothingToDo(t *testing.T) {
	flag := withMarketplace(claudecli.PluginData{}, "--mp", "a1b2c3", "2026-06-28")
	orphan := having(at("foo", "2.0.0"))
	unknown := having(at("foo", "2.0.0"))
	unknown.MarketplacesUnknown = true
	for _, tt := range []struct {
		name string
		data claudecli.PluginData
		want string
	}{
		{"configured nowhere", orphan, "marketplace mp is not configured in any profile"},
		{"flag-like name", flag, "nothing to update: 1 skipped"},
		{"state unknown", unknown, "nothing to update: 1 skipped"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, cmd := press(t, behindModel(t, &claudecli.FakeRunner{}, tt.data), "U")
			if cmd != nil {
				t.Error("U started an update")
			}
			wantStatus(t, m, tt.want)
		})
	}
}

func TestBulkKeysOutsidePluginsTabNavigation(t *testing.T) {
	for _, key := range []string{"U", "A", "f"} {
		t.Run(key, func(t *testing.T) {
			m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0")))
			mcp, _ := press(t, m, "tab")
			before := mcp.View()
			got, cmd := press(t, mcp, key)
			if cmd != nil || got.pending != nil || got.outdatedOnly || got.View() != before {
				t.Errorf("%s acted on the MCP tab", key)
			}

			for _, base := range []Model{m, mcp} {
				typed := typeKeys(t, base, "/", key)
				if typed.filterInput.Value() != key {
					t.Errorf("filter input = %q, want %q", typed.filterInput.Value(), key)
				}
				if typed.pending != nil || typed.bulk != nil || typed.outdatedOnly {
					t.Errorf("%s acted while the filter input is focused", key)
				}
			}
		})
	}
}

func TestUpdateAllCoversFilteredRows(t *testing.T) {
	data := having(at("alpha", "1.0.0"), at("beta", "1.0.0"), at("current", "2.0.0"))
	for _, tt := range []struct {
		name string
		keys []string
		want []string
	}{
		{"no filter", nil, []string{"/h/p0 alpha@mp", "/h/p0 beta@mp"}},
		{"name filter", []string{"/", "b", "e", "enter"}, []string{"/h/p0 beta@mp"}},
		{"outdated view", []string{"f"}, []string{"/h/p0 alpha@mp", "/h/p0 beta@mp"}},
		{"folded group", []string{"enter"}, []string{"/h/p0 alpha@mp", "/h/p0 beta@mp"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runner := &claudecli.FakeRunner{}
			m := typeKeys(t, behindModel(t, runner, data), tt.keys...)
			m, cmd := press(t, m, "A")
			if cmd != nil || m.pending == nil {
				t.Fatal("A did not wait for a confirmation")
			}
			m, cmd = press(t, m, "y")
			m = runSteps(t, m, cmd)
			if got := updateCalls(runner); !slices.Equal(got, tt.want) {
				t.Errorf("updates = %v, want %v", got, tt.want)
			}
			wantStatus(t, m, fmt.Sprintf("updated %d", len(tt.want)))
		})
	}
}

func TestUpdateAllPrompt(t *testing.T) {
	names := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf",
		"hotel", "india", "juliett", "kilo", "lima", "mike"}
	var installed []claudecli.InstalledPlugin
	for _, n := range names {
		installed = append(installed, at(n, "1.0.0"))
	}
	runner := &claudecli.FakeRunner{}
	m := behindModel(t, runner, having(installed...), having(installed[0]))
	idle := strings.Count(m.View(), "\n")

	m, _ = press(t, m, "A")
	view := m.View()
	for _, want := range []string{
		"update 13 plugins in 2 profiles (14 updates)? y/n",
		"alpha, bravo, charlie, delta, echo, foxtrot, golf, hotel, india, juliett, +3 more",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("prompt lacks %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "q: quit") || strings.Contains(view, "i: add") {
		t.Errorf("prompt still shows key hints:\n%s", view)
	}
	if got := strings.Count(view, "\n"); got != idle {
		t.Errorf("prompt changed the view height from %d to %d lines", idle, got)
	}

	cancelled, cmd := press(t, m, "n")
	if cmd != nil || cancelled.bulk != nil {
		t.Error("n started the update")
	}
	wantStatus(t, cancelled, "update cancelled")

	if _, cmd = press(t, m, "ctrl+c"); !quits(t, cmd) {
		t.Error("ctrl+c did not quit from the prompt")
	}
	if len(updateCalls(runner)) != 0 {
		t.Errorf("updates ran without a confirmation: %v", updateCalls(runner))
	}
}

func TestUpdateAllPromptDisambiguatesNames(t *testing.T) {
	other := at("foo", "1.0.0")
	other.ID.Marketplace = "zz"
	m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0"), at("bar", "1.0.0"), other))
	m, _ = press(t, m, "A")
	if view := m.View(); !strings.Contains(view, "bar, foo@mp, foo@zz") {
		t.Errorf("prompt does not tell the two foo plugins apart:\n%s", view)
	}

	// The second foo is in the table but not in the plan.
	other.Scope = "project"
	m = behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0"), at("bar", "1.0.0"), other))
	m, _ = press(t, m, "A")
	if view := m.View(); !strings.Contains(view, "bar, foo@mp") {
		t.Errorf("prompt does not say which foo it updates:\n%s", view)
	}
}

func TestPackNames(t *testing.T) {
	names := make([]string, 13)
	for i := range names {
		names[i] = fmt.Sprintf("plugin-%02d", i)
	}
	for _, tt := range []struct {
		name  string
		names []string
		width int
		want  []string
	}{
		{"all fit", names[:2], 80, []string{"plugin-00, plugin-01"}},
		{"width unknown", names[:2], 0, []string{"plugin-00, plugin-01"}},
		{"exactly ten", names[:10], 0, []string{strings.Join(names[:10], ", ")}},
		{"wraps", names[:3], 21, []string{"plugin-00, plugin-01,", "plugin-02"}},
		{"narrow drops names", names, 22, []string{
			"plugin-00, plugin-01,", "plugin-02, plugin-03,", "plugin-04, +8 more"}},
		{"name wider than the line", names[:2], 8, []string{"+2 more"}},
		{"later name wider than the line", []string{"foo", "a-very-long-name"}, 12, []string{"foo, +1 more"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := packNames(tt.names, tt.width, 3)
			if !slices.Equal(got, tt.want) {
				t.Errorf("packNames = %q, want %q", got, tt.want)
			}
			for _, line := range got {
				if tt.width > 0 && lipgloss.Width(line) > tt.width {
					t.Errorf("line %q is wider than %d", line, tt.width)
				}
			}
		})
	}
}

// One change is enough to make the shown data old, wherever it is in the queue.
func TestProfileReloadsWhenOnlyAnEarlierStepChangedIt(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		t.Run(fmt.Sprintf("first step timed out=%v", timeout), func(t *testing.T) {
			m := behindModel(t, fails("/h/p0 foo@mp"), having(at("bar", "1.0.0"), at("foo", "1.0.0")))
			m, _ = press(t, m, "A")
			m, cmd := press(t, m, "y")
			first := stepMsgs(t, cmd)[0]
			if timeout {
				first.err, first.uncertain = errors.New("timed out"), true
			}

			m, cmd = update(t, m, first)
			last := stepMsgs(t, cmd)
			if len(last) != 1 || last[0].target != "foo@mp" || last[0].err == nil {
				t.Fatalf("after the first step came %+v, want a failed foo@mp", last)
			}
			m, _ = update(t, m, last[0])
			if m.columns[0].status != statusLoading {
				t.Error("p0 is not reloading although its first step changed it")
			}
		})
	}
}

// The latest version is merged over all profiles, so an update can succeed
// against a catalog that does not have it yet.
func TestBulkUpdateFromOlderCatalogKeepsMarker(t *testing.T) {
	m := behindModel(t, &claudecli.FakeRunner{}, having(at("foo", "1.0.0")), having(at("foo", "2.0.0")))
	m, _ = press(t, m, "down")
	m, cmd := press(t, m, "U")
	m = runSteps(t, m, cmd)
	m, _ = update(t, m, profileLoadedMsg{index: 0, gen: m.columns[0].gen, plugins: having(at("foo", "1.5.0"))})
	if line := viewLine(t, m.View(), "foo"); !strings.Contains(line, "v1.5.0 ↑") {
		t.Errorf("row = %q, want v1.5.0 still marked outdated", line)
	}
}

// The plugin, the profile and the CLI's own reason come first: only the counts
// may fall off the line.
func TestFailedUpdateEverywhereFitsTerminal(t *testing.T) {
	p := at("alpha-lsp", "1.0.0")
	p.ID.Marketplace = "example-market"
	args := []string{"plugin", "update", "--scope", "user", p.ID.String()}
	runner := &claudecli.FakeRunner{Default: claudecli.FakeResponse{
		Err: &claudecli.RunError{Args: args, Stderr: "no network", Err: exitCode(1)},
	}}
	m := behindModel(t, runner, having(p), claudecli.PluginData{})
	m.columns[1].status = statusError
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m, _ = press(t, m, "down")
	m, cmd := press(t, m, "U")
	narrow, _ := update(t, m, tea.WindowSizeMsg{Width: 30, Height: 24})
	wantStatus(t, narrow, "updating 0/1: alpha-lsp@examp…")
	m = runSteps(t, m, cmd)
	wantStatus(t, m, "1 failed: alpha-lsp@example-market in p0: no network; updated 0, 1 profile not …")
}

// An outdated cell usually has a change link, so the link must give way.
func TestBulkProgressTakesPrecedenceOverChangeLink(t *testing.T) {
	m := outdatedFooModel(t, fooSource, installedSHA)
	if got := renderedStatus(m); !strings.HasPrefix(got, "changes: ") {
		t.Fatalf("status line = %q, want a change link before the run", got)
	}
	m, _ = press(t, m, "U")
	wantStatus(t, m, "updating 0/1: foo@mp in 1 profile…")
}

// Every refusal that the run caused stops being true when it ends.
func TestRefusalsAreDroppedWhenBulkRunEnds(t *testing.T) {
	const busy = "p0 has an action in progress"
	for _, tt := range []struct {
		name string
		keys []string
		want string
	}{
		{"second U", []string{"U"}, "an update is in progress"},
		{"A", []string{"A"}, "an update is in progress"},
		{"plugin action", []string{"d"}, busy},
		{"marketplace action", []string{"up", "u"}, busy},
		{"MCP action", []string{"tab", "x"}, busy},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data := withMarketplace(having(at("foo", "1.0.0")), "mp", "a1b2c3", "2026-06-28")
			m := behindModel(t, &claudecli.FakeRunner{}, data)
			m, _ = update(t, m, mcpLoadedMsg{index: 0, servers: []claudecli.MCPServer{{Name: "srv", Target: "url"}}})
			m.mcpStarted = true
			m, _ = press(t, m, "down")
			m, cmd := press(t, m, "U")

			m = typeKeys(t, m, tt.keys...)
			wantStatus(t, m, tt.want)
			m = runSteps(t, m, cmd)
			m, _ = press(t, m, "k")
			wantStatus(t, m, "")
		})
	}
}

func TestUpdateAllStartsWhatThePromptCounted(t *testing.T) {
	runner := &claudecli.FakeRunner{}
	data := having(at("foo", "1.0.0"))
	m := behindModel(t, runner, data, data)
	latest := m.columns[1].latest
	m.columns[1].status = statusLoading
	m, _ = press(t, m, "A")
	m, _ = update(t, m, profileLoadedMsg{index: 1, gen: m.columns[1].gen, plugins: data, latest: latest})

	m, cmd := press(t, m, "y")
	runSteps(t, m, cmd)
	if got := updateCalls(runner); !slices.Equal(got, []string{"/h/p0 foo@mp"}) {
		t.Errorf("updates = %v, want only the profile the prompt counted", got)
	}
}

func TestUpdateAllCoversRowsOutsideTheScrollWindow(t *testing.T) {
	var installed []claudecli.InstalledPlugin
	for i := range 20 {
		installed = append(installed, at(fmt.Sprintf("plug%02d", i), "1.0.0"))
	}
	runner := &claudecli.FakeRunner{}
	m := behindModel(t, runner, having(installed...))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 120, Height: 17})
	m, _ = press(t, m, "A")
	m, cmd := press(t, m, "y")
	runSteps(t, m, cmd)
	if got := len(updateCalls(runner)); got != 20 {
		t.Errorf("%d updates ran, want 20", got)
	}
}

func TestBulkKeysInEmptyTable(t *testing.T) {
	m := modelWithCells(t, &claudecli.FakeRunner{}, claudecli.PluginData{})
	for key, want := range map[string]string{"U": "", "A": "no outdated plugins to update"} {
		got, cmd := press(t, m, key)
		if cmd != nil || got.pending != nil {
			t.Errorf("%s acted on an empty table", key)
		}
		wantStatus(t, got, want)
	}
}

func TestBulkSummaryStyle(t *testing.T) {
	forceANSI(t)
	for _, tt := range []struct {
		runner *claudecli.FakeRunner
		want   string
	}{
		{fails("/h/p0 foo@mp"), errStyle.Render("1 failed: foo@mp in p0: boom; updated 0")},
		{&claudecli.FakeRunner{}, statusStyle.Render("updated foo@mp in 1 profile")},
	} {
		m := behindModel(t, tt.runner, having(at("foo", "1.0.0")))
		m, _ = press(t, m, "down")
		m, cmd := press(t, m, "U")
		if m = runSteps(t, m, cmd); !strings.Contains(m.View(), tt.want) {
			t.Errorf("view lacks %q:\n%q", tt.want, m.View())
		}
	}
}

// `claude mcp list` is slow, so only a tab that was opened reloads.
func TestBulkUpdateReloadsMCPOnlyWhenOpened(t *testing.T) {
	for _, opened := range []bool{false, true} {
		runner := &claudecli.FakeRunner{}
		m := behindModel(t, runner, having(at("foo", "1.0.0")))
		m.mcpStarted = opened
		m, _ = press(t, m, "down")
		m, cmd := press(t, m, "U")
		for _, s := range stepMsgs(t, cmd) {
			_, reload := update(t, m, s)
			drain(t, reload)
		}
		listed := slices.ContainsFunc(runner.Calls, func(c claudecli.FakeCall) bool { return c.Args[0] == "mcp" })
		if listed != opened {
			t.Errorf("MCP tab opened = %v, but MCP servers listed = %v", opened, listed)
		}
	}
}
