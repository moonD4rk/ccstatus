package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moond4rk/ccstatus/internal/config"
)

func TestInstallHideVimIndicatorHint(t *testing.T) {
	const hint = "add a vim-mode widget"

	tests := []struct {
		name     string
		args     []string
		lines    [][]config.WidgetItem
		wantHint bool
	}{
		{name: "hiding with the default layout", args: []string{"--hide-vim-indicator"}, wantHint: true},
		{
			name:  "hiding with a vim-mode widget",
			args:  []string{"--hide-vim-indicator"},
			lines: [][]config.WidgetItem{{{Type: "model"}}, {{Type: "vim-mode"}}},
		},
		{name: "unhiding", args: []string{"--hide-vim-indicator=false"}},
		{name: "flag not given", args: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			if tt.lines != nil {
				s := config.DefaultSettings()
				s.Lines = tt.lines
				require.NoError(t, config.Save(&s))
			}

			_, errOut, err := execRoot(t, "", append([]string{"install"}, tt.args...)...)
			require.NoError(t, err)
			assert.Contains(t, errOut, "ccstatus installed successfully")
			if tt.wantHint {
				assert.Contains(t, errOut, hint)
				assert.Contains(t, errOut, config.Path())
			} else {
				assert.NotContains(t, errOut, hint)
			}
		})
	}
}

func TestInstallMarginHint(t *testing.T) {
	const claudeWithPadding = `{"statusLine": {"type": "command", "command": "ccstatus", "padding": 3}}`

	tests := []struct {
		name   string
		args   []string
		claude string // Claude Code's settings.json before the install
		margin int
		want   string
	}{
		{name: "no padding", margin: 4},
		{
			name: "padding the default margin does not cover", args: []string{"--padding", "2"}, margin: 4,
			want: `Note: Claude Code adds 2 columns of padding on each side; set "margin" to 8 in `,
		},
		{name: "a margin that covers the padding", args: []string{"--padding", "2"}, margin: 8},
		{
			name: "padding set by hand before", claude: claudeWithPadding, margin: 8,
			want: `Note: Claude Code adds 3 columns of padding on each side; set "margin" to 10 in `,
		},
		{name: "padding removed", args: []string{"--padding", "0"}, claude: claudeWithPadding, margin: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("CLAUDE_CONFIG_DIR", dir)
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			if tt.claude != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.json"), []byte(tt.claude), 0o600))
			}
			s := config.DefaultSettings()
			s.Margin = tt.margin
			require.NoError(t, config.Save(&s))

			_, errOut, err := execRoot(t, "", append([]string{"install"}, tt.args...)...)
			require.NoError(t, err)
			if tt.want == "" {
				assert.NotContains(t, errOut, "Note:")
				return
			}
			assert.Contains(t, errOut, tt.want+config.Path())
		})
	}
}

func TestInstallWarnsWhenNotOnPath(t *testing.T) {
	const warning = "Warning: ccstatus is not on PATH"

	// onPath makes PATH a directory holding an executable named ccstatus.
	onPath := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		bin := filepath.Join(dir, "ccstatus")
		require.NoError(t, os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755)) //nolint:gosec // the test needs an executable
		t.Setenv("PATH", dir)
		return bin
	}

	t.Run("warns and says how to fix it", func(t *testing.T) {
		claudeDir := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
		t.Setenv("PATH", t.TempDir())

		_, errOut, err := execRoot(t, "", "install")
		require.NoError(t, err, "the install still succeeds")
		assert.Contains(t, errOut, "ccstatus installed successfully")
		assert.Contains(t, errOut, warning)
		assert.Contains(t, errOut, "install keeps an absolute path")
		assert.Contains(t, errOut, filepath.Join(claudeDir, "settings.json"))
	})

	t.Run("quiet when ccstatus is on PATH", func(t *testing.T) {
		t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
		onPath(t)

		_, errOut, err := execRoot(t, "", "install")
		require.NoError(t, err)
		assert.NotContains(t, errOut, warning)
	})

	t.Run("quiet when the command is an absolute path", func(t *testing.T) {
		claudeDir := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
		bin := onPath(t)
		t.Setenv("PATH", t.TempDir()) // off PATH again, but named in full below
		settings := filepath.Join(claudeDir, "settings.json")
		require.NoError(t, os.WriteFile(settings, []byte(`{"statusLine": {"type": "command", "command": "`+bin+` dump"}}`), 0o600))

		_, errOut, err := execRoot(t, "", "install")
		require.NoError(t, err)
		assert.NotContains(t, errOut, warning)
		data, err := os.ReadFile(settings)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"command": "`+bin+`"`)
	})
}

func TestInstallEndsSubagentRows(t *testing.T) {
	const notice = "Removed the subagentStatusLine block"
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	path := filepath.Join(dir, "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{
  "statusLine": {"type": "command", "command": "ccstatus"},
  "subagentStatusLine": {"type": "command", "command": "ccstatus subagent"}
}`), 0o600))

	_, errOut, err := execRoot(t, "", "install")
	require.NoError(t, err)
	assert.Contains(t, errOut, notice)
	assert.Contains(t, errOut, "claude plugin install ccstatus-agents --marketplace moonD4rk/ccstatus")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "subagentStatusLine")

	_, errOut, err = execRoot(t, "", "install")
	require.NoError(t, err)
	assert.NotContains(t, errOut, notice, "nothing left to remove")
}

func TestUninstallReport(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	_, _, err := execRoot(t, "", "install")
	require.NoError(t, err)

	_, errOut, err := execRoot(t, "", "uninstall")
	require.NoError(t, err)
	assert.Contains(t, errOut, "ccstatus uninstalled (statusLine)")

	_, errOut, err = execRoot(t, "", "uninstall")
	require.NoError(t, err)
	assert.Contains(t, errOut, "ccstatus is not installed")
}
