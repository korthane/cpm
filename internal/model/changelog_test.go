package model

import (
	"fmt"
	"strings"
	"testing"
)

func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

func TestChangelogExcerptPlain(t *testing.T) {
	t.Parallel()
	text := lines(
		"# Changelog",
		"",
		"## Unreleased",
		"- pending work",
		"",
		"## v1.3.0 - 2026-03-01",
		"- three",
		"### Fixed",
		"- a fix",
		"",
		"## 1.2.0",
		"- two",
		"",
		"### [1.1.0]",
		"- one",
		"",
		"## [1.0.0](https://example.com/compare/a...b) (2026-01-01)",
		"- zero",
	)
	tests := []struct {
		name, installed, latest, want string
	}{
		{
			name: "range with sub-heading kept", installed: "1.1.0",
			latest: "1.3.0",
			want: lines("## v1.3.0 - 2026-03-01", "- three", "### Fixed",
				"- a fix", "", "## 1.2.0", "- two"),
		},
		{
			name: "latest inclusive installed exclusive", installed: "1.2.0",
			latest: "1.3.0",
			want: lines("## v1.3.0 - 2026-03-01", "- three", "### Fixed",
				"- a fix"),
		},
		{
			name: "bracketed headings", installed: "1.0.0", latest: "1.1.0",
			want: lines("### [1.1.0]", "- one"),
		},
		{
			name: "linked heading runs to EOF", installed: "0.9.0",
			latest: "1.0.0",
			want: lines("## [1.0.0](https://example.com/compare/a...b)"+
				" (2026-01-01)", "- zero"),
		},
		{
			name: "v prefix mismatch", installed: "v1.1.0", latest: "v1.2.0",
			want: lines("## 1.2.0", "- two"),
		},
		{
			name: "missing segment equals zero", installed: "1.1",
			latest: "1.2",
			want:   lines("## 1.2.0", "- two"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ChangelogExcerpt(text, "widget", tt.installed, tt.latest)
			if !ok {
				t.Fatalf("ok = false, want true")
			}
			if got != tt.want {
				t.Errorf("excerpt:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestChangelogExcerptScoped(t *testing.T) {
	t.Parallel()
	interleaved := lines(
		"# Changelog",
		"## widget 2.0.0",
		"- widget two",
		"## helper 9.0.0",
		"- helper nine",
		"## widget v1.5.0 - 2026-02-01",
		"- widget one five",
		"## helper 8.0.0",
		"- helper eight",
		"## widget 1.0.0",
		"- widget one",
	)
	tests := []struct {
		name, text, plugin, installed, latest, want string
		ok                                          bool
	}{
		{
			name: "next plugin heading ends section", text: interleaved,
			plugin: "widget", installed: "1.5.0", latest: "2.0.0",
			want: lines("## widget 2.0.0", "- widget two"), ok: true,
		},
		{
			name: "other plugin sections skipped", text: interleaved,
			plugin: "widget", installed: "1.0.0", latest: "2.0.0",
			want: lines("## widget 2.0.0", "- widget two",
				"## widget v1.5.0 - 2026-02-01", "- widget one five"),
			ok: true,
		},
		{
			name: "other plugin", text: interleaved,
			plugin: "helper", installed: "8.0.0", latest: "9.0.0",
			want: lines("## helper 9.0.0", "- helper nine"), ok: true,
		},
		{
			name: "scoped name ignores case", text: interleaved,
			plugin: "Widget", installed: "1.5.0", latest: "2.0.0",
			want: lines("## widget 2.0.0", "- widget two"), ok: true,
		},
		{
			name: "other plugin latest never matches plain", text: interleaved,
			plugin: "gadget", installed: "8.0.0", latest: "9.0.0",
		},
		{
			name: "mixed plain and scoped, scoped mode",
			text: lines(
				"## 3.0.0", "- app three",
				"## widget 2.0.0", "- widget two",
				"## 2.5.0", "- app two five",
				"## widget 1.0.0", "- widget one",
			),
			plugin: "widget", installed: "1.0.0", latest: "2.0.0",
			want: lines("## widget 2.0.0", "- widget two"), ok: true,
		},
		{
			name: "mixed plain and scoped, plain mode",
			text: lines(
				"## 2.0.0", "- two",
				"## helper 9.0.0", "- helper nine",
				"## 1.5.0", "- one five",
				"## 1.0.0", "- one",
			),
			plugin: "widget", installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "## 1.5.0", "- one five"),
			ok:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ChangelogExcerpt(tt.text, tt.plugin, tt.installed,
				tt.latest)
			if ok != tt.ok || got != tt.want {
				t.Errorf("got (%q, %v), want (%q, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestChangelogExcerptEdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, installed, latest, want string
		ok                                  bool
	}{
		{
			name:      "latest heading missing",
			text:      lines("## 1.0.0", "- one"),
			installed: "1.0.0", latest: "2.0.0",
		},
		{
			name:      "empty latest",
			text:      lines("## 1.0.0", "- one"),
			installed: "0.9.0",
		},
		{
			name: "installed heading missing stops at first lower",
			text: lines("## 2.0.0", "- two", "## 1.2.0", "- one two",
				"## 1.0.0", "- one"),
			installed: "1.1.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "## 1.2.0", "- one two"),
			ok:   true,
		},
		{
			name:      "installed below every heading runs to EOF",
			text:      lines("## 2.0.0", "- two", "## 1.0.0", "- one"),
			installed: "0.1.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "## 1.0.0", "- one"),
			ok:   true,
		},
		{
			name:      "CRLF line endings",
			text:      "## 2.0.0\r\n- two\r\n## 1.0.0\r\n- one\r\n",
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two"), ok: true,
		},
		{
			name:      "trailing blank lines trimmed",
			text:      lines("## 2.0.0", "- two", "", "", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two"), ok: true,
		},
		{
			name:      "pre-release below release",
			text:      lines("## 2.0.0", "- two", "## 2.0.0-rc1", "- rc"),
			installed: "2.0.0-rc1", latest: "2.0.0",
			want: lines("## 2.0.0", "- two"), ok: true,
		},
		{
			name: "heading newer than latest skipped",
			text: lines("## 3.0.0", "- three", "## 2.0.0", "- two",
				"## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two"), ok: true,
		},
		{
			name:      "four hashes is not a version heading",
			text:      lines("## 2.0.0", "#### 1.0.0", "- deep", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "#### 1.0.0", "- deep"), ok: true,
		},
		{
			name:      "up to three spaces indent, four is code",
			text:      lines("   ## 2.0.0", "- two", "    ## 1.5.0", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("   ## 2.0.0", "- two", "    ## 1.5.0"), ok: true,
		},
		{
			name:      "hash without space is not a heading",
			text:      lines("##2.0.0", "- two"),
			installed: "1.0.0", latest: "2.0.0",
		},
		{
			name:      "bare number is not a version",
			text:      lines("## 2", "- two"),
			installed: "1", latest: "2",
		},
		{
			name: "backtick fence hides headings",
			text: lines("## 2.0.0", "- two", "```", "# 1.0.0", "```",
				"- after", "## 1.0.0", "- one"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "```", "# 1.0.0", "```",
				"- after"),
			ok: true,
		},
		{
			name:      "fenced latest does not count",
			text:      lines("```markdown", "## 2.0.0", "```", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
		},
		{
			name: "tilde fence hides headings",
			text: lines("## 2.0.0", "~~~~", "# 1.0.0", "```", "~~~",
				"# 1.5.0", "~~~~", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "~~~~", "# 1.0.0", "```", "~~~",
				"# 1.5.0", "~~~~"),
			ok: true,
		},
		{
			name:      "fenced tilde latest does not count",
			text:      lines("~~~", "## 2.0.0", "~~~", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
		},
		{
			name: "inline code span is not a fence",
			text: lines("```example```", "", "## 2.0.0", "- two",
				"## 1.0.0", "- one"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two"), ok: true,
		},
		{
			name: "tilde fence info string may hold backticks",
			text: lines("## 2.0.0", "- two", "~~~ `info`", "## 1.0.0",
				"~~~", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "~~~ `info`", "## 1.0.0",
				"~~~"),
			ok: true,
		},
		{
			name: "newer heading after latest skipped",
			text: lines("## 2.0.0", "- two", "## 3.0.0", "- three",
				"## 1.5.0", "- one five", "## 1.0.0"),
			installed: "1.0.0", latest: "2.0.0",
			want: lines("## 2.0.0", "- two", "## 1.5.0", "- one five"),
			ok:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ChangelogExcerpt(tt.text, "widget", tt.installed,
				tt.latest)
			if ok != tt.ok || got != tt.want {
				t.Errorf("got (%q, %v), want (%q, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestChangelogExcerptTruncates(t *testing.T) {
	t.Parallel()
	body := make([]string, 0, 300)
	body = append(body, "## 2.0.0")
	for i := range 299 {
		body = append(body, fmt.Sprintf("- item %d", i))
	}
	body = append(body, "## 1.0.0")
	got, ok := ChangelogExcerpt(lines(body...), "widget", "1.0.0", "2.0.0")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	want := lines(append(body[:changelogMaxLines:changelogMaxLines],
		"… (truncated)")...)
	if got != want {
		t.Errorf("got %d lines, want %d\ngot tail: %q\nwant tail: %q",
			strings.Count(got, "\n"), strings.Count(want, "\n"),
			got[max(0, len(got)-60):], want[max(0, len(want)-60):])
	}
}

func TestChangelogExcerptExactlyAtCap(t *testing.T) {
	t.Parallel()
	body := []string{"## 2.0.0"}
	for i := range changelogMaxLines - 1 {
		body = append(body, fmt.Sprintf("- item %d", i))
	}
	got, ok := ChangelogExcerpt(lines(body...), "widget", "1.0.0", "2.0.0")
	if !ok || got != lines(body...) {
		t.Errorf("excerpt at the cap must not be truncated")
	}
}

func TestChangelogExcerptHeadingForms(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, want string
	}{
		{
			name: "version word is not a scope",
			text: lines("## Version 2.0.0", "- two", "## Version 1.0.0"),
			want: lines("## Version 2.0.0", "- two"),
		},
		{
			name: "release word and v prefix",
			text: lines("## Release v2.0.0", "- two", "## release 1.0.0"),
			want: lines("## Release v2.0.0", "- two"),
		},
		{
			name: "lone v before the version",
			text: lines("## v 2.0.0", "- two", "## v 1.0.0"),
			want: lines("## v 2.0.0", "- two"),
		},
		{
			name: "scope with marketplace suffix",
			text: lines("## widget@example-market 2.0.0", "- two",
				"## helper@example-market 2.0.0", "- other",
				"## widget@example-market 1.0.0"),
			want: lines("## widget@example-market 2.0.0", "- two"),
		},
		{
			name: "build metadata, latest and installed",
			text: lines("## [2.0.0+5]", "- two", "## 1.0.0+1", "- old"),
			want: lines("## [2.0.0+5]", "- two"),
		},
		{
			name: "build metadata after a pre-release",
			text: lines("## 2.0.0", "- two", "## 1.0.0-rc.1+build.7", "- old"),
			want: lines("## 2.0.0", "- two"),
		},
		{
			name: "scoped with build metadata",
			text: lines("## widget 2.0.0+a-b", "- two",
				"## helper 2.0.0+1", "- other", "## widget 1.0.0+1"),
			want: lines("## widget 2.0.0+a-b", "- two"),
		},
		{
			name: "plus without metadata is not a version",
			text: lines("## 2.0.0", "- two", "## 1.5.0+", "- text", "## 1.0.0"),
			want: lines("## 2.0.0", "- two", "## 1.5.0+", "- text"),
		},
		{
			name: "hashes then a lone space is not a heading",
			text: lines("## 2.0.0", "- two", "## ", "#\t1.5.0", "- tab",
				"## 1.0.0"),
			want: lines("## 2.0.0", "- two", "## ", "#\t1.5.0", "- tab"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ChangelogExcerpt(tt.text, "widget", "1.0.0", "2.0.0")
			if !ok || got != tt.want {
				t.Errorf("got (%q, %v), want (%q, true)", got, ok, tt.want)
			}
		})
	}
}

func TestChangelogExcerptAscendingOrder(t *testing.T) {
	t.Parallel()
	text := lines("# Changelog", "## 1.0.0", "- one", "## 1.5.0",
		"- one five", "## 2.0.0", "- two", "## 3.0.0", "- three")
	got, ok := ChangelogExcerpt(text, "widget", "1.0.0", "2.0.0")
	want := lines("## 2.0.0", "- two", "## 1.5.0", "- one five")
	if !ok || got != want {
		t.Errorf("got (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestChangelogExcerptEmptyInstalledRunsToEOF(t *testing.T) {
	t.Parallel()
	text := lines("## 3.0.0", "- three", "## 2.0.0", "- two", "## 1.0.0",
		"- one")
	got, ok := ChangelogExcerpt(text, "widget", "", "2.0.0")
	want := lines("## 2.0.0", "- two", "## 1.0.0", "- one")
	if !ok || got != want {
		t.Errorf("got (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestChangelogExcerptUnreleasedEndsSection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, want string
	}{
		{
			name: "oldest first with trailing unreleased",
			text: lines("## 1.0.0", "- old", "## 2.0.0", "- released",
				"## Unreleased", "- pending"),
			want: lines("## 2.0.0", "- released"),
		},
		{
			name: "keep a changelog link form",
			text: lines("## [1.0.0]", "- old", "## [2.0.0]", "- released",
				"## [Unreleased](https://example.com/compare)", "- pending"),
			want: lines("## [2.0.0]", "- released"),
		},
		{
			name: "scoped unreleased",
			text: lines("## widget 1.0.0", "- old", "## widget 2.0.0",
				"- released", "## widget Unreleased", "- pending"),
			want: lines("## widget 2.0.0", "- released"),
		},
		{
			name: "scoped unreleased alone does not switch to scoped mode",
			text: lines("## widget unreleased", "- pending", "## 2.0.0",
				"- released", "## 1.0.0"),
			want: lines("## 2.0.0", "- released"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ChangelogExcerpt(tt.text, "widget", "1.0.0", "2.0.0")
			if !ok || got != tt.want {
				t.Errorf("got (%q, %v), want (%q, true)", got, ok, tt.want)
			}
		})
	}
}
