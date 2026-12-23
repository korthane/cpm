package model_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/korthane/cpm/internal/claudecli"
	"github.com/korthane/cpm/internal/model"
)

func group(marketplace string, plugins ...string) model.PluginGroup {
	g := model.PluginGroup{Marketplace: model.MarketplaceRow{Name: marketplace}}
	for _, p := range plugins {
		g.Plugins = append(g.Plugins, model.PluginRow{
			ID: claudecli.PluginID{Name: p, Marketplace: marketplace},
		})
	}
	return g
}

// shape renders groups as marketplace/plugin names so a filter result can be
// compared without spelling out the whole struct.
func shape(groups []model.PluginGroup) []string {
	out := []string{}
	for _, g := range groups {
		out = append(out, g.Marketplace.Name)
		for _, p := range g.Plugins {
			out = append(out, "  "+p.ID.Name)
		}
	}
	return out
}

func TestFilterPluginGroups(t *testing.T) {
	t.Parallel()

	groups := []model.PluginGroup{
		group("alpha-market", "foo-bar", "zebra"),
		group("beta-market", "Foo-Baz", "quux"),
		group("empty-market"),
	}

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{
			name:  "empty query is identity",
			query: "",
			want: []string{
				"alpha-market", "  foo-bar", "  zebra",
				"beta-market", "  Foo-Baz", "  quux",
				"empty-market",
			},
		},
		{
			name:  "subsequence match keeps only matching plugins",
			query: "fb",
			want: []string{
				"alpha-market", "  foo-bar",
				"beta-market", "  Foo-Baz",
			},
		},
		{
			name:  "match is case-insensitive both ways",
			query: "FOOBAZ",
			want:  []string{"beta-market", "  Foo-Baz"},
		},
		{
			name:  "marketplace name match keeps the whole group",
			query: "alpha",
			want:  []string{"alpha-market", "  foo-bar", "  zebra"},
		},
		{
			name:  "plugin-less marketplace matches on its own name",
			query: "empty",
			want:  []string{"empty-market"},
		},
		{
			name:  "no match anywhere returns empty",
			query: "nothinghere",
			want:  []string{},
		},
		{
			name:  "order is preserved, never re-ranked by score",
			query: "a",
			want: []string{
				"alpha-market", "  foo-bar", "  zebra",
				"beta-market", "  Foo-Baz", "  quux",
				"empty-market",
			},
		},
		{
			name:  "metacharacters are literal text, not patterns",
			query: ".*",
			want:  []string{},
		},
		{
			name:  "surrounding whitespace is trimmed, not matched literally",
			query: "  alpha ",
			want:  []string{"alpha-market", "  foo-bar", "  zebra"},
		},
		{
			name:  "whitespace-only query is identity",
			query: "   ",
			want: []string{
				"alpha-market", "  foo-bar", "  zebra",
				"beta-market", "  Foo-Baz", "  quux",
				"empty-market",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := shape(model.FilterPluginGroups(groups, tt.query))
			if !slices.Equal(got, tt.want) {
				t.Errorf("FilterPluginGroups(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestFilterPluginGroupsDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	groups := []model.PluginGroup{group("alpha-market", "foo-bar", "zebra")}
	model.FilterPluginGroups(groups, "foo")

	want := []string{"alpha-market", "  foo-bar", "  zebra"}
	if got := shape(groups); !slices.Equal(got, want) {
		t.Errorf("input mutated: %v, want %v", got, want)
	}
}

// TestFilterPluginGroupsCountsHiddenPlugins pins the signal the UI needs to
// warn that a narrowed group's marketplace actions reach plugins the filter
// dropped. A marketplace-name match keeps the group whole, so it hides nothing.
func TestFilterPluginGroupsCountsHiddenPlugins(t *testing.T) {
	t.Parallel()

	groups := []model.PluginGroup{
		group("alpha-market", "foo-bar", "zebra", "quux"),
		group("beta-market", "foo-baz"),
	}

	tests := []struct {
		name  string
		query string
		want  map[string]int
	}{
		{
			name:  "plugin match hides the rest of its group",
			query: "foo",
			want:  map[string]int{"alpha-market": 2, "beta-market": 0},
		},
		{
			name:  "marketplace match keeps the group whole",
			query: "alpha",
			want:  map[string]int{"alpha-market": 0},
		},
		{
			name:  "empty query hides nothing",
			query: "",
			want:  map[string]int{"alpha-market": 0, "beta-market": 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := map[string]int{}
			for _, g := range model.FilterPluginGroups(groups, tt.query) {
				got[g.Marketplace.Name] = g.HiddenPlugins
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("FilterPluginGroups(%q) hidden counts = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestFilterMCPRows(t *testing.T) {
	t.Parallel()

	rows := []model.MCPRow{
		{Name: "context7"},
		{Name: "Playwright"},
		{Name: "postgres"},
	}

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{name: "empty query is identity", query: "", want: []string{"context7", "Playwright", "postgres"}},
		{name: "subsequence match", query: "pgs", want: []string{"postgres"}},
		{name: "case-insensitive", query: "PLAY", want: []string{"Playwright"}},
		{name: "order preserved", query: "t", want: []string{"context7", "Playwright", "postgres"}},
		{name: "no match", query: "zzz", want: []string{}},
		{name: "surrounding whitespace is trimmed", query: " play ", want: []string{"Playwright"}},
		{
			name:  "whitespace-only query is identity",
			query: "  ",
			want:  []string{"context7", "Playwright", "postgres"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := []string{}
			for _, r := range model.FilterMCPRows(rows, tt.query) {
				got = append(got, r.Name)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("FilterMCPRows(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

// The counter and the filter must agree on what a match is: every count below
// is the number of entries FilterPluginGroups keeps as matches, not the number
// of rows it renders.
func TestCountPluginMatches(t *testing.T) {
	t.Parallel()

	groups := []model.PluginGroup{
		group("alpha-market", "foo-bar", "zebra"),
		group("beta-market", "quux"),
		group("empty-market"),
	}

	if got, want := model.CountPluginEntries(groups), 6; got != want {
		t.Errorf("CountPluginEntries() = %d, want %d", got, want)
	}

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"empty query counts every entry", "", 6},
		{"whitespace-only query counts every entry", "  ", 6},
		{"plugin match excludes the header kept to hold it", "zebra", 1},
		{"marketplace match takes its whole group", "alpha", 3},
		{"plugin-less marketplace match still counts", "empty", 1},
		{"no match", "nothing", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := model.CountPluginMatches(groups, tt.query); got != tt.want {
				t.Errorf("CountPluginMatches(%q) = %d, want %d", tt.query, got, tt.want)
			}
		})
	}
}

// A plugin id without `@marketplace` lands in a synthetic group whose name is
// empty, which no query can match — so it must not count as an entry.
func TestCountPluginEntriesSkipsUnnamedMarketplace(t *testing.T) {
	t.Parallel()

	groups := []model.PluginGroup{group("", "solo")}

	if got, want := model.CountPluginEntries(groups), 1; got != want {
		t.Errorf("CountPluginEntries() = %d, want %d", got, want)
	}
	if got, want := model.CountPluginMatches(groups, "solo"), 1; got != want {
		t.Errorf("CountPluginMatches(%q) = %d, want %d", "solo", got, want)
	}
}

func TestFilterOutdatedGroups(t *testing.T) {
	t.Parallel()

	mixed := group("mixed", "zeta", "alpha", "beta")
	// Outdated in one profile is enough, whichever it is.
	mixed.Plugins[0].Cells = []model.PluginCell{{}, {Outdated: true}}
	mixed.Plugins[1].Cells = []model.PluginCell{{}, {}}
	mixed.Plugins[2].Cells = []model.PluginCell{{Outdated: true}, {}}
	current := group("current", "gamma")
	current.Plugins[0].Cells = []model.PluginCell{{}, {}}
	groups := []model.PluginGroup{mixed, current, group("empty")}

	got := model.FilterOutdatedGroups(groups)
	if want := []string{"mixed", "  zeta", "  beta"}; !slices.Equal(shape(got), want) {
		t.Errorf("groups = %v, want %v", shape(got), want)
	}
	if got[0].HiddenPlugins != 1 {
		t.Errorf("HiddenPlugins = %d, want 1", got[0].HiddenPlugins)
	}
	if model.CountPlugins(got) != 2 || model.CountPlugins(groups) != 4 {
		t.Errorf("CountPlugins = %d of %d, want 2 of 4", model.CountPlugins(got), model.CountPlugins(groups))
	}

	// The name filter hides alpha, the outdated one eta; the counts add up.
	three := group("three", "zeta", "alpha", "eta")
	three.Plugins[0].Cells = []model.PluginCell{{Outdated: true}}
	three.Plugins[1].Cells = []model.PluginCell{{Outdated: true}}
	both := model.FilterOutdatedGroups(model.FilterPluginGroups([]model.PluginGroup{three}, "eta"))
	if want := []string{"three", "  zeta"}; !slices.Equal(shape(both), want) || both[0].HiddenPlugins != 2 {
		t.Errorf("both filters = %v hiding %d, want %v hiding 2", shape(both), both[0].HiddenPlugins, want)
	}

	if len(groups[0].Plugins) != 3 || groups[0].HiddenPlugins != 0 {
		t.Error("FilterOutdatedGroups changed its input")
	}
}
