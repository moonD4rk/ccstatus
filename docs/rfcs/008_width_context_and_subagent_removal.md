# RFC 008: Row Width, Context Semantics and Subagent Removal

- Status: Completed
- Author: @moond4rk
- Date: 2026-12-28

## Summary

A review of ccstatus against the current status line docs and Claude Code v2.1.358 (RFC 006 covered v2.1.319) found the payload still fully parsed, but three designs that changes in Claude Code have overtaken: the width of a row, what the context percentage is a percentage of, and the subagent rows. Three PRs, each building on the one before:

1. Row width: one `margin` setting replaces the flex modes.
2. Context: percentages follow the auto-compact window, fallbacks for old Claude Code versions and duplicate widgets go, and three displays use data the payload already carries.
3. Subagent rows move from the binary to a mod.

All three break settings. Rendering stays lenient, and `validate` names each change.

## Motivation

| Finding | Before |
| --- | --- |
| Claude Code gives a row the terminal width less 4 columns, in its classic and its fullscreen renderer, and moves a notification that does not fit beside the row below it | The default leaves 10 columns free, and 40 from 90% context on: in a 100-column terminal the second line is cut at 60 |
| Those 4 columns are never available | `flexMode: "exact"` fills them, so Claude Code cuts the end of every full row |
| `used_percentage` counts against the auto-compact window since v2.1.336, by default 400K tokens on a 1M model | `context-percentage-usable` still takes 80% of the model's window: at 360K of 400K tokens it reads 45% and `context-percentage` 90% |
| Auto-compact runs about 33K tokens before its window is full: at 367K of 400K, which is 92% | Context % turns red at 90%, right before it is compacted away; in a 200K window it would be compacted at 83% and never turn red |
| The tokens a cold prompt cache costs (`recache_tokens_if_cold`) are in the payload | Parsed, but no widget shows them |
| `tokens-input` equals `context-length`, and `current-usage-output` equals `tokens-output`, by the docs' definition of the fields | Two widgets for each number |
| Claude Code v2.1.358 says `subagentStatusLine` is "deprecated in favor of mods and will stop working in a future release", and its documentation is gone | A command, two settings, 11 widgets and about 1,100 lines, tests included |

## Design

### PR 1: Row width

- `margin` (int, default `4`) is how many columns a row stays short of the terminal width: where it is cut and how far a `flex-separator` fills. It replaces `flexMode` and `compactThreshold`. 4 is what Claude Code's own spacing takes, so `validate` and the JSON Schema reject less.
- Claude Code adds the `padding` of its `statusLine` block on both sides and does not count it in `COLUMNS`. ccstatus does not see it either, so `install` prints the `margin` that covers it when the settings leave less.
- Go 1.27.5: CI fails on 1.27.3, whose JSON decoder has a known vulnerability (GO-2026-7038).

### PR 2: Context, cleanup, displays

- `context-percentage` and `remaining-percentage` show the payload's values and nothing else: the fallback computed a share of the model's window, which is now a different number. `context-percentage-usable` is removed; `context-percentage` is what it tried to estimate.
- Context % turns white at 50%, yellow at 70% and red at 80%, so red shows before the conversation is compacted in every window size. Rate limits keep 30/60/90.
- Fallbacks for versions before v2.1.251 go: a plain string as `model`, the `[1m]` model suffix, the last request's cache reads as the hit rate, and `git rev-parse` for the worktree name.
- `tokens-input` and `current-usage-output` are removed in favor of `context-length` and `tokens-output`. `validate` names the replacement of a removed widget.
- `context-length` gains `display: "window"`: `46.4k/1M`, the share of the full window that the percentage no longer tells.
- `prompt-cache` says what the next message costs once the cache is cold: `cold · 46.4k to recache`.
- `rate-limit-5h`, `rate-limit-7d` and `rate-limits` gain `display: "forecast"`: `19% → 36%`, the usage now and, at this pace, when the window resets. It comes from `used_percentage` and `resets_at` alone. The first tenth of a window shows no forecast, since a few requests would swing it. Thresholds follow the forecast.
- Current module versions.

### PR 3: Subagent rows

- `ccstatus subagent`, `subagentLine`, `subagentHideStatuses`, the `task-*` widgets and the `--subagent` flags of `install`, `preview` and `dump` are removed.
- `install` and `uninstall` remove a `subagentStatusLine` block that runs ccstatus, which also ends Claude Code's deprecation notice. `install` then names the mod.
- `mods/ccstatus-agents` is a Claude Code mod that draws the rows through the `AgentRow` render site, in what was the default `subagentLine` layout plus the cost of each agent, which the old payload did not carry.
- The mod draws from what Claude Code hands it and does not run `ccstatus`. Running it would keep custom layouts, at the price of the Go code above, a process every few seconds and two things to install.
- The context share has no warning colors. Claude Code compacts an agent at an auto-compact window the mod is not told, by default at 37% of a 1M model's window.
- `.claude-plugin/marketplace.json` makes the repository the marketplace the mod is installed from. CI validates and tests the mod on the current Claude Code.

## Out of Scope

- Options for the mod: it draws one layout.
- Reading Claude Code's `padding` from its settings files on every render.
- A forecast for the gateway spend limit.

## Verification

```bash
go build ./... && go vet ./... && go test -race ./...
golangci-lint run

# PR 1: a row fills 96 of 100 columns, whatever the context percentage
ccstatus preview --width 100

# Every PR: lists what an older settings file has to change
ccstatus validate

# PR 3: the mod's types and tests, then its rows in a session that starts a subagent
claude plugin validate --strict mods/ccstatus-agents && claude plugin test mods/ccstatus-agents
claude --plugin-dir ./mods/ccstatus-agents
```

The width was measured by running a status line that prints rows of known widths in Claude Code v2.1.358: a row of `COLUMNS - 4` is shown whole, one of `COLUMNS - 3` ends in `…`, with `"tui": "fullscreen"` and without.

## References

- Status line documentation: https://code.claude.com/docs/en/statusline
- Auto-compact window: https://code.claude.com/docs/en/model-config#default-auto-compact-thresholds
- Mod render sites: https://code.claude.com/docs/en/plugins/mods/reference#render-sites
- RFC 007 (previous plan)
