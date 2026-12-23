package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/korthane/cpm/internal/claudecli"
)

// viewData holds one outdated plugin (beta) of three in mp, and a current one
// in the marketplace zz.
func viewData() claudecli.PluginData {
	other := at("gamma", "2.0.0")
	other.ID.Marketplace = "zz"
	return having(at("alpha", "2.0.0"), at("beta", "1.0.0"), at("delta", "2.0.0"), other)
}

func TestOutdatedViewKeepsOnlyOutdatedPlugins(t *testing.T) {
	// beta is outdated in p1 only; its row keeps the cells of both profiles.
	p0 := viewData()
	p0.Installed[1].Version = "2.0.0"
	m := behindModel(t, &claudecli.FakeRunner{}, p0, viewData())
	all := m.View()
	m = typeKeys(t, m, "down", "down", "f")

	view := m.View()
	for _, gone := range []string{"alpha", "delta", "gamma", "zz"} {
		if strings.Contains(view, gone) {
			t.Errorf("outdated view shows %s:\n%s", gone, view)
		}
	}
	if line := viewLine(t, view, "beta"); !strings.Contains(line, "v2.0.0 ") || !strings.Contains(line, "v1.0.0 ↑") {
		t.Errorf("beta row lacks a profile's cell: %q", line)
	}
	for _, want := range []string{"(+2 hidden)", "outdated only (1/4)", "f: show all"} {
		if !strings.Contains(view, want) {
			t.Errorf("outdated view lacks %q:\n%s", want, view)
		}
	}
	if m.selRow != 0 {
		t.Errorf("selection = %d, want the first row", m.selRow)
	}

	// Off must reset the selection too, so it starts away from the first row.
	m, _ = press(t, m, "down")
	if m, _ = press(t, m, "f"); m.View() != all || m.selRow != 0 {
		t.Errorf("f did not restore the full table:\n%s", m.View())
	}
}

// The drawn selection and the action target must come from the same rows.
func TestOutdatedViewActionTargetsHighlightedRow(t *testing.T) {
	forceANSI(t)
	runner := &claudecli.FakeRunner{}
	m := typeKeys(t, behindModel(t, runner, viewData()), "f", "down")
	if line := viewLine(t, m.View(), "beta"); !strings.Contains(line, "\x1b[7m") {
		t.Errorf("beta is not the highlighted row: %q", line)
	}
	_, cmd := press(t, m, "u")
	drain(t, cmd)
	if got := updateCalls(runner); len(got) != 1 || got[0] != "/h/p0 beta@mp" {
		t.Errorf("updates = %v, want beta", got)
	}
}

func TestOutdatedViewCombinesWithNameFilter(t *testing.T) {
	data := viewData()
	data.Installed[0].Version = "1.0.0"
	m := typeKeys(t, behindModel(t, &claudecli.FakeRunner{}, data), "f", "/", "b", "e", "enter")
	view := m.View()
	if strings.Contains(view, "alpha") || !strings.Contains(view, "beta") {
		t.Errorf("filters are not combined:\n%s", view)
	}
	if !strings.Contains(view, "(+2 hidden)") {
		t.Errorf("header does not count the plugins hidden by both filters:\n%s", view)
	}
	if !strings.Contains(view, "outdated only, filter: be (1/4)") {
		t.Errorf("indicator does not name both filters:\n%s", view)
	}

	m, _ = press(t, m, "esc")
	if view := m.View(); !strings.Contains(view, "outdated only (2/4)") || !strings.Contains(view, "alpha") {
		t.Errorf("esc did not clear only the name filter:\n%s", view)
	}
}

func TestOutdatedViewSuspendsFolds(t *testing.T) {
	m := behindModel(t, &claudecli.FakeRunner{}, viewData())
	m = typeKeys(t, m, "enter", "f")
	if view := m.View(); !strings.Contains(view, "beta") || strings.Contains(view, "enter: fold") {
		t.Errorf("fold not suspended in the outdated view:\n%s", view)
	}
	m = typeKeys(t, m, "enter", "f")
	if view := m.View(); strings.Contains(view, "beta") || !strings.Contains(view, "enter: fold") {
		t.Errorf("fold state not restored:\n%s", view)
	}
}

func TestOutdatedViewSurvivesTabsAndReload(t *testing.T) {
	m := typeKeys(t, behindModel(t, &claudecli.FakeRunner{}, viewData()), "f", "tab")
	if view := m.View(); strings.Contains(view, "outdated only") {
		t.Errorf("MCP tab shows the outdated view:\n%s", view)
	}
	m = typeKeys(t, m, "tab", "r")
	if line := viewLine(t, m.View(), "outdated only"); strings.TrimSpace(line) != "outdated only" {
		t.Errorf("indicator while loading = %q, want no counts", line)
	}
	if strings.Contains(m.View(), "no outdated") {
		t.Errorf("empty-view line shown while loading:\n%s", m.View())
	}

	// The update landed: beta leaves, and the view says nothing is left.
	data := viewData()
	data.Installed[1].Version = "2.0.0"
	m, _ = update(t, m, profileLoadedMsg{index: 0, gen: m.columns[0].gen, plugins: data, latest: m.columns[0].latest})
	view := m.View()
	if strings.Contains(view, "beta") {
		t.Errorf("updated plugin still in the view:\n%s", view)
	}
	if line := viewLine(t, view, "no outdated"); strings.TrimSpace(line) != "no outdated plugins" {
		t.Errorf("empty-view line = %q", line)
	}
	if !strings.Contains(view, "outdated only (0/4)") {
		t.Errorf("indicator lacks settled counts:\n%s", view)
	}
}

func TestEmptyOutdatedViewText(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		for _, query := range []string{"", "gam"} {
			t.Run(fmt.Sprintf("unknown=%v query=%q", unknown, query), func(t *testing.T) {
				data := having(at("gamma", "2.0.0"))
				data.MarketplacesUnknown = unknown
				m := typeKeys(t, behindModel(t, &claudecli.FakeRunner{}, data), "f")
				want := "no outdated plugins"
				if query != "" {
					m = typeKeys(t, m, "/", "g", "a", "m", "enter")
					want += ` match "gam"`
				}
				if unknown {
					want += " (marketplaces of 1 profile unknown)"
				}
				if line := strings.TrimSpace(viewLine(t, m.View(), "no outdated")); line != want {
					t.Errorf("line = %q, want %q", line, want)
				}
			})
		}
	}
}

func TestFocusedFilterInputNamesOutdatedView(t *testing.T) {
	m := typeKeys(t, behindModel(t, &claudecli.FakeRunner{}, viewData()), "f")
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 40, Height: 24})
	mcp := typeKeys(t, m, "tab", "/")
	if line := viewLine(t, mcp.View(), filterPrompt); strings.Contains(line, "outdated") {
		t.Errorf("MCP input names the outdated view: %q", line)
	}

	m = typeKeys(t, m, append([]string{"/"}, strings.Split("abcdefghijklmnopqrstuvwxyz", "")...)...)
	check := func(width int) {
		t.Helper()
		line := strings.TrimSuffix(viewLine(t, m.View(), filterPrompt), "\n")
		if !strings.HasPrefix(line, "outdated only, filter: ") || !strings.Contains(line, "xyz") {
			t.Errorf("input at width %d = %q, want the prefix and the query's tail", width, line)
		}
		if w := lipgloss.Width(line); w > width {
			t.Errorf("input is %d wide at width %d", w, width)
		}
	}
	check(40)
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 32, Height: 24})
	check(32)
}

// The cursor is a character in reverse video. Cutting the line keeps the escape
// codes but drops the character, so an empty pair is a hidden cursor.
func TestFilterInputKeepsCursorVisibleOnResize(t *testing.T) {
	forceANSI(t)
	base := typeKeys(t, behindModel(t, &claudecli.FakeRunner{}, viewData()), "f")
	base, _ = update(t, base, tea.WindowSizeMsg{Width: 80, Height: 24})
	base = typeKeys(t, base, append([]string{"/"}, strings.Split(strings.Repeat("abcdefgh", 5), "")...)...)
	for back := range 41 {
		for _, width := range []int{50, 30, 120} {
			m := base
			for range back {
				m, _ = press(t, m, "left")
			}
			m, _ = update(t, m, tea.WindowSizeMsg{Width: width, Height: 24})
			line := viewLine(t, m.View(), filterPrompt)
			if !strings.Contains(line, "\x1b[7m") || strings.Contains(line, "\x1b[7m\x1b") {
				t.Errorf("cursor %d from the end is hidden at width %d: %q", back, width, line)
			}
		}
	}
}

// Before the first size message the terminal width is unknown, not zero.
func TestFilterInputBeforeFirstSizeShowsWholeQuery(t *testing.T) {
	m := typeKeys(t, New(&claudecli.FakeRunner{}, testProfiles), "/", "d", "e", "l", "t", "a")
	if line := viewLine(t, m.View(), filterPrompt); !strings.Contains(line, "delta") {
		t.Errorf("input = %q, want the whole query", line)
	}
}
