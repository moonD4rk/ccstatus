package widget

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/moond4rk/ccstatus/internal/config"
	"github.com/moond4rk/ccstatus/internal/git"
	"github.com/moond4rk/ccstatus/internal/status"
)

// countingGit wraps fakeGit and counts calls, safely under concurrent prefetch.
type countingGit struct {
	fakeGit
	branchCalls, changesCalls, diffCalls atomic.Int32
}

func (c *countingGit) Branch() string     { c.branchCalls.Add(1); return c.fakeGit.Branch() }
func (c *countingGit) Changes() int       { c.changesCalls.Add(1); return c.fakeGit.Changes() }
func (c *countingGit) Diff() git.DiffStat { c.diffCalls.Add(1); return c.fakeGit.Diff() }

func TestPrefetchGit(t *testing.T) {
	settings := config.DefaultSettings()
	lines := [][]config.WidgetItem{
		{{Type: "git-branch"}, {Type: "lines-added"}, {Type: "lines-removed"}},
		{{Type: "model"}},
	}

	t.Run("each needed lookup runs once, unused ones never", func(t *testing.T) {
		p := &countingGit{fakeGit: fakeGit{branch: "main", diff: git.DiffStat{Added: 3, Removed: 1}}}
		ctx := RenderContext{Data: &status.Session{}, Git: NewGitCacheWithProvider(p)}

		PrefetchGit(lines, ctx)
		var out []string
		for _, line := range lines {
			for i := range line {
				out = append(out, Get(line[i].Type).Render(&line[i], ctx, &settings))
			}
		}

		assert.Equal(t, []string{"main", "+3", "-1", ""}, out)
		assert.Equal(t, int32(1), p.branchCalls.Load())
		assert.Equal(t, int32(1), p.diffCalls.Load())
		assert.Equal(t, int32(0), p.changesCalls.Load())
	})

	t.Run("nil cache is a no-op", func(t *testing.T) {
		assert.NotPanics(t, func() { PrefetchGit(lines, RenderContext{}) })
	})
}
