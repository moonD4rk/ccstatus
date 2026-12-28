import type { AgentInfo, Color, Register, Timer } from 'claude-code'

type Part = { text: string; color?: Color; isDim?: boolean }

const STATUS_COLOR: Partial<Record<AgentInfo['status'], Color>> = {
  running: 'warning',
  completed: 'success',
  failed: 'error',
}
const BLOCKS = '▁▂▃▄▅▆▇█'
const GROWTH_WIDTH = 10

export const register: Register = on => {
  let tick: Timer | undefined

  on('ui.render', { component: 'AgentRow' }, async ($, e) => {
    // Claude Code redraws a row only when its data changes, which would leave the running time standing still.
    if (e.props.status === 'running') {
      tick ??= $.clock.every(1000, async () => {
        const agents = await $.agent.list()
        if (agents.some(agent => agent.status === 'running')) {
          $.ui.invalidate('ui.render')
        } else {
          tick?.cancel()
          tick = undefined
        }
      })
    }

    const { Text } = $.ui.resolve(e)
    const groups = rowGroups(e.props, await $.clock.now())

    return (
      <Text wrap="truncate-end">
        {groups.map((parts, group) => (
          <Text key={`${group}`}>
            {group > 0 && <Text dimColor> | </Text>}
            {parts.map((part, i) => (
              <Text key={`${i}`} color={part.color} dimColor={part.isDim}>
                {i > 0 ? ` ${part.text}` : part.text}
              </Text>
            ))}
          </Text>
        ))}
      </Text>
    )
  })
}

function rowGroups(agent: AgentInfo, now: number): Part[][] {
  const isRunning = agent.status === 'running'
  const model = [agent.model && modelName(agent.model), agent.effort && String(agent.effort)]
  const groups: Part[][] = [
    [
      { text: agent.name ?? agent.type, color: 'suggestion' },
      { text: agent.status, color: STATUS_COLOR[agent.status], isDim: !STATUS_COLOR[agent.status] },
      { text: isRunning ? duration(now - agent.startTime) : '' },
    ],
    [
      { text: model.filter(Boolean).join(' · '), color: 'suggestion' },
      { text: agent.tokenCount > 0 ? tokens(agent.tokenCount) : '' },
      { text: contextShare(agent), isDim: true },
      { text: isRunning && agent.tokenCount > 0 ? growth(agent.tokenSamples) : '', color: 'suggestion' },
      { text: cost(agent.cost?.usd ?? 0) },
    ],
    [{ text: agent.label.replace(/\s+/g, ' ').trim() }],
  ]

  return groups.map(parts => parts.filter(part => part.text)).filter(parts => parts.length > 0)
}

function duration(ms: number): string {
  const seconds = Math.max(Math.floor(ms / 1000), 0)
  const minutes = Math.floor(seconds / 60)
  if (minutes < 1) return `${seconds}s`
  return minutes < 60 ? `${minutes}m${seconds % 60}s` : `${Math.floor(minutes / 60)}h${minutes % 60}m`
}

function modelName(id: string): string {
  const [, family, major, minor] = /claude-([a-z]+)-(\d+)(?:-(\d{1,2}))?(?!\d)/.exec(id) ?? []
  if (!family || !major) return id
  return `${family.charAt(0).toUpperCase()}${family.slice(1)} ${minor ? `${major}.${minor}` : major}`
}

function tokens(count: number): string {
  if (count < 1000) return String(count)
  return count < 999_950 ? `${(count / 1000).toFixed(1)}k` : `${(count / 1_000_000).toFixed(1)}M`
}

function contextShare({ tokenCount, contextWindowSize }: AgentInfo): string {
  return tokenCount > 0 && contextWindowSize ? `${Math.round((tokenCount / contextWindowSize) * 100)}%` : ''
}

function growth(samples: readonly number[]): string {
  // The step up from 0 is the context an agent starts with. It would dwarf what the agent adds.
  const counts = samples.filter(count => count > 0)
  const steps = counts.map((count, i) => Math.max(count - (counts[i - 1] ?? count), 0)).slice(-GROWTH_WIDTH)
  const top = Math.max(...steps, 1)
  const bars = steps.map(step => BLOCKS.charAt(Math.ceil((step / top) * (BLOCKS.length - 1))))
  return bars.join('').padStart(GROWTH_WIDTH, BLOCKS.charAt(0))
}

function cost(usd: number): string {
  if (usd <= 0) return ''
  return usd < 0.005 ? '<$0.01' : `~$${usd.toFixed(2)}`
}
