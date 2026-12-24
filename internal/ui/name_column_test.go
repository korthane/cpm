package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/korthane/cpm/internal/claudecli"
	"github.com/korthane/cpm/internal/config"
)

const (
	official    = "claude-plugins-official"
	longPath    = "/home/somebody/profiles/a-very-long-profile-name"
	longVersion = "1.4.0-beta.2+20261223"
)

// row is a plugin installed in version 1.0.0 with the given latest version.
type row struct{ market, name, latest string }

func nameColumnModel(t *testing.T, width int, stale bool, rows ...row) Model {
	t.Helper()
	latest := claudecli.LatestVersions{Versions: map[claudecli.PluginID]string{}, Stale: stale}
	var data claudecli.PluginData
	for _, r := range rows {
		p := at(r.name, "1.0.0")
		p.ID.Marketplace = r.market
		data.Installed = append(data.Installed, p)
		latest.Versions[p.ID] = r.latest
	}
	m := New(&claudecli.FakeRunner{}, []config.Profile{{Path: "/h/p0", Label: "p0"}})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: width, Height: 24})
	m, _ = update(t, m, profileLoadedMsg{index: 0, plugins: data, latest: latest})
	return m
}

// nameColumn returns the text right of the separator in each table line.
func nameColumn(view string) []string {
	var lines []string
	for line := range strings.Lines(view) {
		if i := strings.LastIndex(line, pinnedSeparator); i >= 0 {
			lines = append(lines, strings.TrimRight(line[i+len(pinnedSeparator):], "\n"))
		}
	}
	return lines
}

func wantLines(t *testing.T, m Model, want ...string) {
	t.Helper()
	view := m.View()
	got := nameColumn(view)
	for _, w := range want {
		found := false
		for _, line := range got {
			found = found || line == w
		}
		if !found {
			t.Errorf("name column lacks %q:\n%s", w, view)
		}
	}
}

func wantFits(t *testing.T, view string, width int) {
	t.Helper()
	for line := range strings.Lines(view) {
		if w := lipgloss.Width(strings.TrimRight(line, "\n")); w > width {
			t.Errorf("line of %d cells in %d columns: %q", w, width, line)
		}
	}
}

func TestNameColumnSharesItsWidth(t *testing.T) {
	name10, name30, name36, name53 := strings.Repeat("n", 10), strings.Repeat("n", 30),
		strings.Repeat("n", 36), strings.Repeat("n", 53)
	market50 := strings.Repeat("m", 50)
	version60 := "1." + strings.Repeat("2", 58)
	tests := []struct {
		name  string
		width int
		rows  []row
		key   string
		want  []string
	}{
		{
			"hidden plugins", 80,
			[]row{{official, "gopls-lsp", "2.0.0"}, {official, "other", "1.0.0"}, {official, "third", "1.0.0"}},
			"f",
			[]string{
				chevronUnfolded + " " + official + " (+2 hidden)",
				"marketplace / plugin  latest",
				"  gopls-lsp           v2.0.0",
			},
		},
		{
			"folded group", 80,
			[]row{{official, "a", "2.0.0"}, {official, "b", "2.0.0"}, {official, "c", "2.0.0"}, {"zz", "open", "2.0.0"}},
			"enter",
			[]string{
				chevronFolded + " " + official + " (3 plugins)",
				"marketplace / plugin  latest",
				"  open                v2.0.0",
			},
		},
		{
			"long name", 80, []row{{"mp", name53, "1.2.3"}}, "",
			[]string{"  " + name53[:29] + "…  v1.2.3"},
		},
		{
			"short name, long version", 80, []row{{"mp", name10, longVersion}}, "",
			[]string{"  " + name10 + "      v" + longVersion},
		},
		{
			"short name, extremely long version", 80, []row{{"mp", name10, version60}}, "",
			[]string{"  " + name10 + "  v" + version60[:24] + "…"},
		},
		{
			"long name, extremely long version", 80, []row{{"mp", name36, version60}}, "",
			[]string{"  " + name36[:15] + "…  v" + version60[:18] + "…"},
		},
		{
			"long marketplace, hidden plugins", 80,
			[]row{{market50, "a", "2.0.0"}, {market50, "b", "1.0.0"}, {market50, "c", "1.0.0"}},
			"f",
			[]string{chevronUnfolded + " " + market50[:25] + "… (+2 hidden)", "  a                   v2.0.0"},
		},
		{
			"long marketplace, folded", 80,
			[]row{{market50, "a", "2.0.0"}, {market50, "b", "2.0.0"}, {market50, "c", "2.0.0"}},
			"enter",
			[]string{chevronFolded + " " + market50[:25] + "… (3 plugins)"},
		},
		{
			// 16 cells are the narrowest column that still names the count.
			"count just fits", 32,
			[]row{{official, "a", "2.0.0"}, {official, "b", "1.0.0"}, {official, "c", "1.0.0"}},
			"f", []string{chevronUnfolded + " c… (+2 hidden)"},
		},
		{
			"count does not fit", 30,
			[]row{{official, "a", "2.0.0"}, {official, "b", "1.0.0"}, {official, "c", "1.0.0"}},
			"f", []string{chevronUnfolded + " " + official[:12] + "…"},
		},
		{
			"exactly fitting name", 80, []row{{"mp", name30, "1.2.3"}}, "",
			[]string{"  " + name30 + "  v1.2.3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := nameColumnModel(t, tt.width, false, tt.rows...)
			if tt.key != "" {
				m, _ = press(t, m, tt.key)
			}
			wantLines(t, m, tt.want...)
			for _, line := range nameColumn(m.View()) {
				if w := lipgloss.Width(line); w > tt.width/2 {
					t.Errorf("name column line of %d cells, limit %d: %q", w, tt.width/2, line)
				}
			}
		})
	}
}

func TestStaleMarkTakesNoSpace(t *testing.T) {
	name10, name30 := strings.Repeat("n", 10), strings.Repeat("n", 30)
	indent := func(n int) string { return strings.Repeat(" ", n) }
	tests := []struct {
		name  string
		width int
		row   row
		want  []string
	}{
		{"inline", 80, row{"mp", "nn", "1.2.3"}, []string{"marketplace / plugin  latest (stale)"}},
		{"inline, exact fit", 72, row{"mp", "nn", "1.2.3"}, []string{"marketplace / plugin  latest (stale)"}},
		{"above, one cell short", 70, row{"mp", "nn", "1.2.3"}, []string{
			indent(22) + "(stale)", "marketplace / plugin  latest",
		}},
		{"above", 80, row{"mp", name30, "1.2.3"}, []string{
			indent(33) + "(stale)", "marketplace / plugin" + indent(14) + "latest",
		}},
		{"inline beside a long version", 80, row{"mp", name10, longVersion}, []string{
			"marketplace / p…  latest (stale)",
		}},
		{"above a cut version", 40, row{"mp", name10, longVersion}, []string{
			indent(10) + "(stale)", "marketp…  latest",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stale := nameColumnModel(t, tt.width, true, tt.row)
			wantLines(t, stale, tt.want...)
			fresh := viewLine(t, nameColumnModel(t, tt.width, false, tt.row).View(), "  nn")
			if viewLine(t, stale.View(), "  nn") != fresh {
				t.Errorf("the stale mark changed the row, fresh %q:\n%s", fresh, stale.View())
			}
		})
	}
}

// A terminal can be this narrow while the user resizes it.
func TestTinyTerminalDoesNotPanic(t *testing.T) {
	for width := range 40 {
		m := nameColumnModel(t, width, true, row{official, "gopls-lsp", longVersion})
		_ = m.View()
		m, _ = press(t, m, "enter")
		_ = m.View()
	}
}

func TestScrollingKeepsNameColumn(t *testing.T) {
	short := func(rows ...row) []row {
		for i := range 20 {
			rows = append(rows, row{"zz", fmt.Sprintf("plug%02d", i), "2.0.0"})
		}
		return rows
	}
	tests := []struct {
		name string
		rows []row
		gone string
	}{
		{"widest marketplace", short(row{official + "-and-more", "a", "2.0.0"}), official},
		{"widest version", short(row{"mp", "a", longVersion}), longVersion},
		{"longest name", short(row{"mp", strings.Repeat("n", 30), "2.0.0"}), "nnn"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := nameColumnModel(t, 80, false, tt.rows...)
			layout := func(m Model) string {
				view := m.View()
				return viewLine(t, view, "latest") + viewLine(t, view, "───")
			}
			before := layout(m)
			for range len(tt.rows) {
				m, _ = press(t, m, "down")
			}
			if strings.Contains(m.View(), tt.gone) {
				t.Fatalf("%q did not scroll away:\n%s", tt.gone, m.View())
			}
			if after := layout(m); after != before {
				t.Errorf("name column moved from\n%s to\n%s", before, after)
			}
		})
	}
}

func TestLongProfilePathLeavesNameColumn(t *testing.T) {
	const server = "plugin:playwright:playwright"
	foo := at("foo", "1.0.0")
	for _, width := range []int{40, 60, 80} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m := New(&claudecli.FakeRunner{}, []config.Profile{{Path: longPath, Label: "long"}, {Path: "/h/b", Label: "b"}})
			m, _ = update(t, m, tea.WindowSizeMsg{Width: width, Height: 24})
			for i := range 2 {
				m, _ = update(t, m, profileLoadedMsg{index: i, plugins: having(foo),
					latest: claudecli.LatestVersions{Versions: map[claudecli.PluginID]string{foo.ID: "1.2.3"}}})
			}
			view := m.View()
			wantFits(t, view, width)
			if width == 60 {
				wantLines(t, m, "marketplace / plugin  latest", "  foo                 v1.2.3")
			}
			if strings.Contains(view, longPath) || !strings.Contains(view, longPath[:12]) {
				t.Errorf("profile path is not cut:\n%s", view)
			}

			m, _ = switchToMCP(t, m)
			for i := range 2 {
				m, _ = update(t, m, mcpLoadedMsg{index: i, gen: m.columns[i].mcpGen,
					servers: []claudecli.MCPServer{{Name: server, Target: "npx @playwright/mcp@latest"}}})
			}
			wantFits(t, m.View(), width)
			if width == 60 {
				wantLines(t, m, server)
			}
		})
	}
}
