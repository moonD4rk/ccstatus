package render

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/moond4rk/ccstatus/internal/color"
	"github.com/moond4rk/ccstatus/internal/config"
	"github.com/moond4rk/ccstatus/internal/status"
	"github.com/moond4rk/ccstatus/internal/widget"
)

func intPtr(v int) *int { return &v }

func TestRenderLine(t *testing.T) {
	tests := []struct {
		name          string
		items         []config.WidgetItem
		settings      config.Settings
		data          *status.Session
		terminalWidth int
		check         func(t *testing.T, result string)
	}{
		{
			name: "single model widget",
			items: []config.WidgetItem{
				{Type: "model", Color: "cyan"},
			},
			settings: config.Settings{ColorLevel: 2, DefaultPadding: " "},
			data: &status.Session{
				Model: status.ModelField{ID: "claude-sonnet-4-5", DisplayName: "Sonnet"},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				stripped := color.StripANSI(result)
				assert.Equal(t, "Sonnet", stripped)
			},
		},
		{
			name: "model and separator and version",
			items: []config.WidgetItem{
				{Type: "model", Color: "cyan"},
				{Type: "separator"},
				{Type: "version", Color: "brightBlack"},
			},
			settings: config.Settings{ColorLevel: 2, DefaultSeparator: "|", DefaultPadding: " "},
			data: &status.Session{
				Model:   status.ModelField{ID: "claude-sonnet-4-5", DisplayName: "Sonnet"},
				Version: "1.0.80",
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				stripped := color.StripANSI(result)
				assert.Equal(t, "Sonnet | 1.0.80", stripped)
			},
		},
		{
			name: "empty widgets are skipped with separators cleaned",
			items: []config.WidgetItem{
				{Type: "model", Color: "cyan"},
				{Type: "separator"},
				{Type: "version"},
				{Type: "separator"},
				{Type: "custom-text", CustomText: "hello"},
			},
			settings: config.Settings{ColorLevel: 2, DefaultSeparator: "|", DefaultPadding: " "},
			data: &status.Session{
				Model: status.ModelField{DisplayName: "Sonnet"},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				stripped := color.StripANSI(result)
				assert.Equal(t, "Sonnet | hello", stripped)
			},
		},
		{
			name: "all empty produces empty string",
			items: []config.WidgetItem{
				{Type: "version"},
				{Type: "separator"},
				{Type: "version"},
			},
			settings: config.Settings{ColorLevel: 2, DefaultSeparator: "|", DefaultPadding: " "},
			data:     &status.Session{},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Empty(t, result)
			},
		},
		{
			name: "color level 0 produces no ANSI codes",
			items: []config.WidgetItem{
				{Type: "model", Color: "cyan"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data: &status.Session{
				Model: status.ModelField{DisplayName: "Sonnet"},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "Sonnet", result)
			},
		},
		{
			name: "unknown widget type is skipped",
			items: []config.WidgetItem{
				{Type: "model", Color: "cyan"},
				{Type: "separator"},
				{Type: "nonexistent-widget"},
			},
			settings: config.Settings{ColorLevel: 2, DefaultSeparator: "|", DefaultPadding: " "},
			data: &status.Session{
				Model: status.ModelField{DisplayName: "Sonnet"},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				stripped := color.StripANSI(result)
				assert.Equal(t, "Sonnet", stripped)
			},
		},
		{
			name: "truncation when terminal width is small",
			items: []config.WidgetItem{
				{Type: "custom-text", CustomText: "This is a very long status line text"},
			},
			settings:      config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data:          &status.Session{},
			terminalWidth: 10,
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.LessOrEqual(t, color.VisibleWidth(result), 10)
				assert.Contains(t, result, "...")
			},
		},
		{
			name: "token widgets render formatted values with default prefix",
			items: []config.WidgetItem{
				{Type: "tokens-input"},
				{Type: "separator"},
				{Type: "context-percentage"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultSeparator: "|", DefaultPadding: " "},
			data: &status.Session{
				ContextWindow: &status.ContextWindow{
					TotalInputTokens: intPtr(50_000),
					UsedPercentage:   func() *float64 { v := 25.0; return &v }(),
				},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "In: 50.0k | Ctx: 25%", result)
			},
		},
		{
			name: "default prefix applied automatically",
			items: []config.WidgetItem{
				{Type: "context-percentage"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data: &status.Session{
				ContextWindow: &status.ContextWindow{
					UsedPercentage: func() *float64 { v := 25.0; return &v }(),
				},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "Ctx: 25%", result)
			},
		},
		{
			name: "widget with suffix and default prefix",
			items: []config.WidgetItem{
				{Type: "tokens-input", Suffix: " tok"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data: &status.Session{
				ContextWindow: &status.ContextWindow{
					TotalInputTokens: intPtr(50_000),
				},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "In: 50.0k tok", result)
			},
		},
		{
			name: "an empty prefix removes the default prefix",
			items: []config.WidgetItem{
				{Type: "context-percentage", Prefix: new("")},
				{Type: "tokens-input", Prefix: new(""), Suffix: " in"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data: &status.Session{
				ContextWindow: &status.ContextWindow{
					UsedPercentage:   func() *float64 { v := 25.0; return &v }(),
					TotalInputTokens: intPtr(50_000),
				},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "25% 50.0k in", result)
			},
		},
		{
			name: "user prefix overrides default prefix",
			items: []config.WidgetItem{
				{Type: "tokens-input", Prefix: new("Input: "), Suffix: " tokens"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data: &status.Session{
				ContextWindow: &status.ContextWindow{
					TotalInputTokens: intPtr(50_000),
				},
			},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "Input: 50.0k tokens", result)
			},
		},
		{
			name: "empty widget does not show prefix or suffix",
			items: []config.WidgetItem{
				{Type: "version", Prefix: new("V: "), Suffix: "!"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data:     &status.Session{},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Empty(t, result)
			},
		},
		{
			name: "flex separator expands to fill width",
			items: []config.WidgetItem{
				{Type: "custom-text", CustomText: "L"},
				{Type: "flex-separator"},
				{Type: "custom-text", CustomText: "R"},
			},
			settings:      config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data:          &status.Session{},
			terminalWidth: 20,
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, 20, color.VisibleWidth(result))
				assert.Equal(t, byte('L'), result[0])
				assert.Equal(t, byte('R'), result[len(result)-1])
			},
		},
		{
			name: "flex separator without terminal width uses single space",
			items: []config.WidgetItem{
				{Type: "custom-text", CustomText: "L"},
				{Type: "flex-separator"},
				{Type: "custom-text", CustomText: "R"},
			},
			settings: config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data:     &status.Session{},
			check: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "L R", result)
			},
		},
		{
			name: "two flex separators both expand (left/center/right)",
			items: []config.WidgetItem{
				{Type: "custom-text", CustomText: "L"},
				{Type: "flex-separator"},
				{Type: "custom-text", CustomText: "M"},
				{Type: "flex-separator"},
				{Type: "custom-text", CustomText: "R"},
			},
			settings:      config.Settings{ColorLevel: 0, DefaultPadding: " "},
			data:          &status.Session{},
			terminalWidth: 21,
			check: func(t *testing.T, result string) {
				t.Helper()
				// width 21, content "LMR" (3) => 18 free split evenly: 9 + 9.
				assert.Equal(t, 21, color.VisibleWidth(result))
				assert.Len(t, result, 21) // no ANSI at colorLevel 0
				assert.Equal(t, byte('L'), result[0])
				assert.Equal(t, byte('M'), result[10])
				assert.Equal(t, byte('R'), result[20])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := widget.RenderContext{Data: tt.data, TerminalWidth: tt.terminalWidth}
			result := RenderLine(tt.items, &tt.settings, ctx)
			tt.check(t, result)
		})
	}
}

func TestPostProcess(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "replaces spaces with NBSP and prepends reset",
			input: "hello world",
			want:  "\x1b[0mhello\u00A0world",
		},
		{
			name:  "empty visible text returns empty",
			input: "\x1b[0m\x1b[36m\x1b[0m",
			want:  "",
		},
		{
			name:  "whitespace only returns empty",
			input: "   ",
			want:  "",
		},
		{
			name:  "colored text gets NBSP and reset",
			input: "\x1b[36mSonnet\x1b[0m | \x1b[35mmain\x1b[0m",
			want:  "\x1b[0m\x1b[36mSonnet\x1b[0m\u00A0|\u00A0\x1b[35mmain\x1b[0m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PostProcess(tt.input))
		})
	}
}

func TestCleanSeparators(t *testing.T) {
	sep := segment{text: "|", item: &config.WidgetItem{Type: "separator"}, isSep: true}
	w1 := segment{text: "A", item: &config.WidgetItem{Type: "model"}, isSep: false}
	w2 := segment{text: "B", item: &config.WidgetItem{Type: "version"}, isSep: false}
	empty := segment{text: "", item: &config.WidgetItem{Type: "version"}, isSep: false}
	flex := segment{text: "flex-separator", item: &config.WidgetItem{Type: "flex-separator"}, isSep: false}

	tests := []struct {
		name     string
		input    []segment
		wantText []string
	}{
		{
			name:     "normal: widget sep widget",
			input:    []segment{w1, sep, w2},
			wantText: []string{"A", "|", "B"},
		},
		{
			name:     "removes trailing separator",
			input:    []segment{w1, sep},
			wantText: []string{"A"},
		},
		{
			name:     "removes leading separator",
			input:    []segment{sep, w1},
			wantText: []string{"A"},
		},
		{
			name:     "removes empty non-separators and cleans seps",
			input:    []segment{w1, sep, empty, sep, w2},
			wantText: []string{"A", "|", "B"},
		},
		{
			name:     "all empty produces empty",
			input:    []segment{empty, sep, empty},
			wantText: nil,
		},
		{
			name:     "consecutive separators reduced",
			input:    []segment{w1, sep, sep, sep, w2},
			wantText: []string{"A", "|", "B"},
		},
		{
			name:     "flex separator preserved",
			input:    []segment{w1, flex, w2},
			wantText: []string{"A", "flex-separator", "B"},
		},
		{
			name:     "empty widgets around flex are cleaned",
			input:    []segment{w1, flex, empty},
			wantText: []string{"A", "flex-separator"},
		},
		{
			name:     "separators beside a flex separator are dropped",
			input:    []segment{w1, sep, flex, sep, w2},
			wantText: []string{"A", "flex-separator", "B"},
		},
		{
			name:     "a widget that renders empty leaves no separator beside the flex",
			input:    []segment{w1, sep, empty, flex, empty, sep, w2},
			wantText: []string{"A", "flex-separator", "B"},
		},
		{
			name:     "each flex group is cleaned on its own",
			input:    []segment{sep, w1, sep, sep, w2, sep, flex, sep, w1, sep, w2, sep},
			wantText: []string{"A", "|", "B", "flex-separator", "A", "|", "B"},
		},
		{
			name:     "a flex separator survives alone",
			input:    []segment{sep, flex, sep},
			wantText: []string{"flex-separator"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanSeparators(tt.input)
			var texts []string
			for _, s := range result {
				texts = append(texts, s.text)
			}
			assert.Equal(t, tt.wantText, texts)
		})
	}
}

func TestRowWidth(t *testing.T) {
	tests := []struct {
		name          string
		terminalWidth int
		margin        int
		want          int
	}{
		{"leaves the margin free", 100, 4, 96},
		{"no margin", 100, 0, 100},
		{"a terminal as wide as the margin still truncates", 4, 4, 1},
		{"a terminal narrower than the margin still truncates", 3, 12, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, RowWidth(tt.terminalWidth, tt.margin))
		})
	}
}

// TestRenderLineFillsTheMargin covers the context percentages at which the row
// used to give up another 30 columns.
func TestRenderLineFillsTheMargin(t *testing.T) {
	settings := config.Settings{ColorLevel: 0, DefaultPadding: " ", Margin: config.MinMargin}
	flex := []config.WidgetItem{text("L"), {Type: "flex-separator"}, text("R")}
	long := []config.WidgetItem{text(strings.Repeat("x", 120))}
	for _, pct := range []float64{0, 50, 90, 100} {
		ctx := contextAt(pct)
		ctx.TerminalWidth = 100
		assert.Equal(t, 96, color.VisibleWidth(RenderLine(flex, &settings, ctx)), "flex at %v%%", pct)
		assert.Equal(t, strings.Repeat("x", 93)+"\x1b[0m...", RenderLine(long, &settings, ctx), "cut at %v%%", pct)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		maxWidth int
		want     string
	}{
		{
			name:     "no truncation needed",
			line:     "hello",
			maxWidth: 10,
			want:     "hello",
		},
		{
			name:     "exact fit",
			line:     "hello",
			maxWidth: 5,
			want:     "hello",
		},
		{
			name:     "truncates with suffix",
			line:     "hello world",
			maxWidth: 8,
			want:     "hello...",
		},
		{
			name:     "very small width",
			line:     "hello world",
			maxWidth: 2,
			want:     "..",
		},
		{
			name:     "zero width",
			line:     "hello",
			maxWidth: 0,
			want:     "",
		},
		{
			name:     "preserves ANSI codes in truncated output",
			line:     "\x1b[36mhello world\x1b[0m",
			maxWidth: 8,
			want:     "\x1b[36mhello\x1b[0m...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Truncate(tt.line, tt.maxWidth)
			visible := color.VisibleWidth(result)
			assert.LessOrEqual(t, visible, tt.maxWidth)
			if tt.maxWidth > 0 {
				stripped := color.StripANSI(result)
				expectedStripped := color.StripANSI(tt.want)
				assert.Equal(t, expectedStripped, stripped)
			}
		})
	}
}

func TestTruncateClosesHyperlinks(t *testing.T) {
	const linkOpen = "\x1b]8;;https://example.com/pull/1234\x07"
	tests := []struct {
		name     string
		line     string
		maxWidth int
		want     string
	}{
		{
			name:     "cut inside a link closes it before the suffix",
			line:     "Opus " + linkOpen + "#1234" + hyperlinkClose + " pending",
			maxWidth: 9,
			want:     "Opus " + linkOpen + "#" + hyperlinkClose + "\x1b[0m...",
		},
		{
			name:     "cut after a closed link adds no extra close",
			line:     linkOpen + "#1" + hyperlinkClose + " pending review",
			maxWidth: 8,
			want:     linkOpen + "#1" + hyperlinkClose + " pe\x1b[0m...",
		},
		{
			name:     "ST-terminated link is tracked too",
			line:     "\x1b]8;;https://example.com\x1b\\linktext\x1b]8;;\x1b\\",
			maxWidth: 5,
			want:     "\x1b]8;;https://example.com\x1b\\li" + hyperlinkClose + "\x1b[0m...",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Truncate(tt.line, tt.maxWidth))
		})
	}
}

func FuzzTruncate(f *testing.F) {
	f.Add("Opus \x1b]8;;https://example.com/pull/1\x07#1234\x1b]8;;\x07 pending", 9)
	f.Add("\x1b[36m中文宽字符 and emoji \x1b[0m tail", 7)
	f.Add("plain text that is long enough to be cut", 12)
	f.Add("warn \u26a0\ufe0f\u26a0\ufe0f\u26a0\ufe0f\u26a0\ufe0f flag \U0001F1E9\U0001F1EA family \U0001F468\u200d\U0001F469\u200d\U0001F467", 9)
	f.Add("e\u0301e\u0301e\u0301e\u0301e\u0301e\u0301", 4)
	f.Fuzz(func(t *testing.T, line string, maxWidth int) {
		if maxWidth < 0 || maxWidth > 500 {
			return
		}
		out := Truncate(line, maxWidth)
		if w := color.VisibleWidth(out); w > maxWidth {
			t.Fatalf("width %d exceeds %d: %q", w, maxWidth, out)
		}
		if color.VisibleWidth(line) > maxWidth && strings.Contains(line, "\x1b]8;") {
			if _, opens := lastHyperlinkState(out); opens {
				t.Fatalf("truncated output leaves a hyperlink open: %q", out)
			}
		}
	})
}

// lastHyperlinkState reports whether s contains an OSC 8 sequence and whether
// the last one opens a link.
func lastHyperlinkState(s string) (found, opens bool) {
	for i := 0; i < len(s); {
		if s[i] != '\x1b' {
			i++
			continue
		}
		j := color.ScanEscape(s, i)
		if isLink, o := hyperlinkState(s[i:j]); isLink {
			found, opens = true, o
		}
		i = j
	}
	return found, opens
}
