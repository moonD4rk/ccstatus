import type { AgentInfo, RenderPropsOf } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'

const RUNNING: AgentInfo = {
  id: 'a1',
  kind: 'local_agent',
  type: 'general-purpose',
  name: 'reviewer',
  description: 'Review the auth changes',
  label: 'Reading internal/auth/session.go',
  status: 'running',
  taskStatus: 'running',
  startTime: 0,
  cwd: '/repo',
  model: 'claude-sonnet-5-5',
  effort: 'high',
  contextWindowSize: 1_000_000,
  tokenCount: 45_200,
  tokenSamples: [0, 9000, 21_000, 21_000, 30_000, 45_200],
  cost: { usd: 0.1249 },
  hasRow: true,
}

const ROW = { plugin: 'ccstatus-agents', component: 'AgentRow', requestId: 'a1' } as const

function props(agent: Partial<AgentInfo> = {}): RenderPropsOf['AgentRow'] {
  return { ...RUNNING, ...agent, rowIds: ['a1'], isHidden: false }
}

test('a running agent shows every column on every surface', async ($, on) => {
  mock.clock(on, { now: 83_000 })
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...ROW, surface, props: props() })
    expect((await ui.find({ type: 'Text' }))?.text).toBe(
      'reviewer running 1m23s | Sonnet 5.5 · high 45.2k 5% ▁▁▁▁▁▁▇▁▆█ ~$0.12 | Reading internal/auth/session.go',
    )
    await ui.unmount()
  }
})

test('what is not known yet, or no longer moves, is left out', async ($, on) => {
  mock.clock(on, { now: 3_723_000 })
  const unknown = { name: undefined, model: undefined, effort: undefined, contextWindowSize: undefined, cost: undefined }
  const cases: [Partial<AgentInfo>, string][] = [
    [
      { ...unknown, status: 'pending', tokenCount: 0, tokenSamples: [] },
      'general-purpose pending | Reading internal/auth/session.go',
    ],
    [
      { status: 'completed' },
      'reviewer completed | Sonnet 5.5 · high 45.2k 5% ~$0.12 | Reading internal/auth/session.go',
    ],
    [
      { tokenSamples: [45_200], cost: { usd: 0.004 } },
      'reviewer running 1h2m | Sonnet 5.5 · high 45.2k 5% ▁▁▁▁▁▁▁▁▁▁ <$0.01 | Reading internal/auth/session.go',
    ],
    [
      { tokenSamples: Array.from({ length: 16 }, (_, i) => i * 3000), effort: undefined, cost: undefined, label: '' },
      'reviewer running 1h2m | Sonnet 5.5 45.2k 5% ██████████',
    ],
    [
      { status: 'idle', effort: undefined, tokenCount: 1_250_000, cost: { usd: 0 }, label: '' },
      'reviewer idle | Sonnet 5.5 1.3M 125%',
    ],
    [
      { status: 'failed', label: ' Two\n\n  lines ' },
      'reviewer failed | Sonnet 5.5 · high 45.2k 5% ~$0.12 | Two lines',
    ],
  ]
  for (const [agent, want] of cases) {
    const ui = await $.ui.mount({ ...ROW, surface: 'terminal', props: props(agent) })
    expect((await ui.find({ type: 'Text' }))?.text).toBe(want)
    await ui.unmount()
  }
})

test('a model ID reads as a name, whatever a provider wraps around it', async ($, on) => {
  mock.clock(on)
  const names = {
    'claude-opus-5-6[1m]': 'Opus 5.6',
    'us.anthropic.claude-haiku-5-5-20260110-v1:0': 'Haiku 5.5',
    'claude-fable-5-2@20261101': 'Fable 5.2',
    'claude-opus-4-20250514': 'Opus 4',
    'gateway/custom-model': 'gateway/custom-model',
  }
  for (const [model, want] of Object.entries(names)) {
    const agent = { status: 'idle', model, effort: undefined, tokenCount: 0, cost: undefined, label: '' } as const
    const ui = await $.ui.mount({ ...ROW, surface: 'terminal', props: props(agent) })
    expect((await ui.find({ type: 'Text' }))?.text).toBe(`reviewer idle | ${want}`)
    await ui.unmount()
  }
})

test('the running time moves on its own until no agent runs', async ($, on) => {
  const clock = mock.clock(on, { now: 83_000 })
  let agents = [RUNNING]
  let asked = 0
  on('agent.list', () => {
    asked += 1
    return { value: agents }
  })

  const ui = await $.ui.mount({ ...ROW, surface: 'terminal', props: props() })
  await clock.advance(2000)
  expect((await ui.find({ type: 'Text' }))?.text).toMatch(/^reviewer running 1m25s /)

  agents = [{ ...RUNNING, status: 'completed' }]
  await clock.advance(1000)
  const last = asked
  await clock.advance(10_000)
  expect(asked).toBe(last)
  await ui.unmount()
})
