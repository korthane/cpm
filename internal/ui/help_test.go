package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/korthane/cpm/internal/claudecli"
)

const (
	generalHelp = "←/→/h/l ↑/↓/j/k: select  tab: switch  /: filter  r: reload  q: quit"
	updateHelp  = "f: outdated  u: update (U: all profiles, A: all outdated)"
)

// lastLines returns the last n lines of the view.
func lastLines(m Model, n int) []string {
	lines := strings.Split(m.View(), "\n")
	return lines[len(lines)-n:]
}

func TestHelpLinesPerRowKind(t *testing.T) {
	m := modelWithCells(t, &claudecli.FakeRunner{}, installedFoo(true))
	want := []string{generalHelp, updateHelp, "i: add  x: remove  enter: fold"}
	if got := lastLines(m, 3); !slices.Equal(got, want) {
		t.Errorf("marketplace row help = %q, want %q", got, want)
	}
	m, _ = press(t, m, "down")
	want[2] = "e: enable  d: disable  x: uninstall  i: install"
	if got := lastLines(m, 3); !slices.Equal(got, want) {
		t.Errorf("plugin row help = %q, want %q", got, want)
	}

	input, _ := press(t, m, "/")
	if got := lastLines(input, 2); got[1] != "enter: apply  esc: clear" || got[0] != "" {
		t.Errorf("focused input help = %q, want one line", got)
	}
	m, _ = press(t, m, "tab")
	if got := lastLines(m, 3); !slices.Equal(got, []string{"", generalHelp, "x: remove"}) {
		t.Errorf("MCP help = %q, want two lines", got)
	}
}

// With every conditional hint on, the help is complete at 80 columns and cut,
// not wrapped, below that.
func TestHelpFitsTerminal(t *testing.T) {
	m := typeKeys(t, outdatedFooModel(t, fooSource, installedSHA), "/", "f", "o", "o", "enter", "down")
	full := []string{
		"←/→/h/l ↑/↓/j/k: select  tab: switch  /: filter (esc: clear)  r: reload  q: quit",
		updateHelp + "  o: open changes",
		"e: enable  d: disable  x: uninstall  i: install",
	}
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := lastLines(m, 3); !slices.Equal(got, full) {
		t.Errorf("help at 80 columns = %q, want %q", got, full)
	}

	m, _ = update(t, m, tea.WindowSizeMsg{Width: 30, Height: 24})
	for i, line := range lastLines(m, 3) {
		if w := lipgloss.Width(line); w > 30 || line == full[i] {
			t.Errorf("help line %q is %d wide, want it cut to 30", line, w)
		}
	}
}

// The renderer drops lines from the top of a view taller than the terminal,
// and it counts an empty line after a trailing newline too.
func TestViewNeverTallerThanTerminal(t *testing.T) {
	var installed []claudecli.InstalledPlugin
	var servers []claudecli.MCPServer
	for i := range 30 {
		installed = append(installed, at(fmt.Sprintf("plug%02d", i), "1.0.0"))
		servers = append(servers, claudecli.MCPServer{Name: fmt.Sprintf("plug%02d", i), Target: "url"})
	}
	for _, tt := range []struct {
		name string
		keys []string
		// others is the number of lines beside the table rows.
		others int
	}{
		{"plugins", nil, 12},
		{"name filter", []string{"/", "p", "enter"}, 13},
		{"outdated view", []string{"f"}, 13},
		{"both filters", []string{"f", "/", "p", "enter"}, 13},
		{"focused input", []string{"/"}, 11},
		{"update-all prompt", []string{"A"}, 12},
		{"uninstall prompt", []string{"down", "x"}, 12},
		{"mcp", []string{"tab"}, 11},
		{"mcp, outdated view on", []string{"f", "tab"}, 11},
		{"mcp, name filter", []string{"tab", "/", "p", "enter"}, 12},
		{"mcp, focused input", []string{"tab", "/"}, 11},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := behindModel(t, &claudecli.FakeRunner{}, having(installed...))
			m, _ = update(t, m, mcpLoadedMsg{index: 0, servers: servers})
			m.mcpStarted = true
			m = typeKeys(t, m, tt.keys...)
			for height := tt.others + 1; height < 30; height++ {
				m, _ = update(t, m, tea.WindowSizeMsg{Width: 60, Height: height})
				if got := len(strings.Split(m.View(), "\n")); got != height {
					t.Fatalf("view has %d lines in a terminal of %d:\n%s", got, height, m.View())
				}
			}
		})
	}
}
