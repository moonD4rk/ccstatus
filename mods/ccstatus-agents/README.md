# ccstatus-agents

A [mod](https://code.claude.com/docs/en/plugins/mods/overview) for Claude Code that redraws the subagent rows of the agent panel with what Claude Code's own rows leave out: the state, model, effort, context share, token growth and cost of each agent.

```
reviewer running 1m23s | Sonnet 5.5 · high 45.2k 5% ▁▁▁▁▁▁▇▁▆█ ~$0.12 | Reading internal/auth/session.go
```

## Install

It needs Claude Code v2.1.326 or later. In a session:

```
/plugin install ccstatus-agents --marketplace moonD4rk/ccstatus
```

Or from a shell:

```bash
claude plugin install ccstatus-agents --marketplace moonD4rk/ccstatus
```

`claude plugin update ccstatus-agents@ccstatus` updates it and `claude plugin uninstall ccstatus-agents@ccstatus` removes it. It works without the `ccstatus` binary, and `ccstatus` works without it.

## What a Row Shows

| Part | Example | Meaning |
| --- | --- | --- |
| Name | `reviewer` | The agent's name, else its type, such as `Explore` |
| State | `running` | `pending`, `running`, `waiting`, `idle`, `completed`, `failed` or `killed` |
| Running time | `1m23s` | Shown while the agent runs |
| Model and effort | `Sonnet 5.5 · high` | The effort is left out when the agent takes the session's |
| Tokens | `45.2k` | The input of its latest request and all of its output |
| Context | `5%` | Those tokens as a share of the model's context window. Claude Code compacts an agent before the window is full: by default at about 367K tokens on a 1M model, which is 37% |
| Growth | `▁▁▁▁▁▁▇▁▆█` | The tokens added in each of the last ten readings, about five seconds apart, shown while the agent runs. The context it starts with does not count |
| Cost | `~$0.12` | An estimate at API prices, as `/cost` makes, or `<$0.01`. A subscription does not charge it |
| Task | `Reading internal/auth/session.go` | The latest progress summary, else the task's description, cut at the edge of the panel |

What Claude Code does not know yet is left out. The mod only reads what Claude Code already knows about each agent: it runs no command, opens no file and makes no request.

## Develop

```bash
# Try it in one session; saving a file reloads it
claude --plugin-dir ./mods/ccstatus-agents

# Check the manifest and the types, then run the tests (no login needed)
claude plugin validate --strict mods/ccstatus-agents
claude plugin test mods/ccstatus-agents
```

Installed copies change only when `version` in `.claude-plugin/plugin.json` goes up.
