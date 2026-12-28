package widget

import (
	"github.com/moond4rk/ccstatus/internal/config"
)

// GitWorktreeWidget displays the current git worktree name.
type GitWorktreeWidget struct{}

// Render returns the worktree name if in a linked worktree, empty otherwise.
// workspace.git_worktree covers every linked git worktree; worktree.name also
// names a worktree session whose directory a hook created without git.
func (w *GitWorktreeWidget) Render(_ *config.WidgetItem, ctx RenderContext, _ *config.Settings) string {
	if ctx.Data == nil {
		return ""
	}
	if ws := ctx.Data.Workspace; ws != nil && ws.GitWorktree != "" {
		return ws.GitWorktree
	}
	if wt := ctx.Data.Worktree; wt != nil {
		return wt.Name
	}
	return ""
}

// DefaultColor returns the default foreground color.
func (w *GitWorktreeWidget) DefaultColor() string { return "magenta" }

// Description returns what this widget shows.
func (w *GitWorktreeWidget) Description() string { return "Current git worktree name" }
