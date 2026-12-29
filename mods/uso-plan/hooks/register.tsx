import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register, SessionRateLimit } from 'claude-code'

import type { Limit, Plan } from '../types'

const plan = atom({ plugin: 'uso-plan', key: 'plan' } as const, {})

const REFRESH_MS = 5 * 60_000

// "/usage" is resolved locally, without calling the model. With no settings or MCP it starts in ~2 s.
const USAGE_ARGS = [
  '-p',
  '/usage',
  '--output-format',
  'json',
  '--setting-sources=',
  '--strict-mcp-config',
  '--no-session-persistence',
]

function parseLimit(text: string, label: string): Limit | undefined {
  const line = text.split('\n').find(l => l.startsWith(`${label}:`))
  const percent = line?.match(/([\d.]+)% used/)?.[1]
  if (line === undefined || percent === undefined) return undefined
  const resets = line.match(/resets ([^(]+)/)?.[1]?.trim()
  return { percent: Number(percent), ...(resets ? { resets } : {}) }
}

function fromWindows(old: Plan, limits: readonly SessionRateLimit[]): Plan {
  const next = { ...old }
  for (const { kind, percentUsed } of limits) {
    if (kind === 'five_hour') next.fiveHour = { ...old.fiveHour, percent: percentUsed }
    if (kind === 'seven_day') next.week = { ...old.week, percent: percentUsed }
  }
  return next
}

let checkedAt = 0
let isStopped = false

async function refresh($: EngineInterface) {
  const now = await $.clock.now()
  if (isStopped || now - checkedAt < REFRESH_MS) return
  checkedAt = now

  // The session that opens the query does not query again.
  if (await $.env.get('USO_PLAN_CHILD')) {
    isStopped = true
    return
  }

  try {
    const exe = await $.env.get('CLAUDE_CODE_EXECPATH')
    const isWindows = (await $.env.get('OS')) === 'Windows_NT'
    const command = exe ? [exe] : isWindows ? ['cmd.exe', '/c', 'claude'] : ['claude']
    // From the home: cmd.exe searches the current folder first and a repo could bring its own claude.cmd
    const home = (await $.env.get('USERPROFILE')) ?? (await $.env.get('HOME'))
    if (!home) return
    const { stdout } = await $.process.run([...command, ...USAGE_ARGS], {
      cwd: home,
      env: { USO_PLAN_CHILD: '1' },
      timeoutMs: 60_000,
    })
    const answer = JSON.parse(stdout.slice(stdout.indexOf('{')))

    // If it stopped being a local command, it would be a request to the model: it is not repeated.
    if (answer.local_command !== 'usage') {
      isStopped = true
      $.ui.toast('/usage ya no responde local; dejo de consultar.')
      return
    }

    const text = String(answer.result)
    const fiveHour = parseLimit(text, 'Current session')
    const week = parseLimit(text, 'Current week (all models)')
    const fable = parseLimit(text, 'Current week (Fable)')
    await update($, plan, old => ({
      ...old,
      ...(fiveHour && { fiveHour }),
      ...(week && { week }),
      ...(fable && { fable }),
    }))
  } catch (error) {
    $.ui.log(`no se pudo leer /usage: ${String(error)}`, { to: 'debug' })
  }
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    const { rateLimits } = await $.session.usage()
    await update($, plan, old => fromWindows(old, rateLimits))
    void refresh($)
    return started
  })

  on('session.measure', async ($, e, next) => {
    await update($, plan, old => fromWindows(old, e.rateLimits))
    void refresh($)
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    if (e.props.hasSurvey) return next(e)

    const { fiveHour, week, fable } = await read($, plan)
    const { Box, Text } = $.ui.resolve(e)

    const meter = (label: string, limit: Limit | undefined) => {
      if (limit === undefined) {
        return (
          <Text size="caption" dimColor>
            {label} –
          </Text>
        )
      }
      const percent = Math.round(limit.percent)
      const color = percent >= 90 ? 'error' : percent >= 70 ? 'warning' : 'success'
      return (
        <Box gap={1} alignItems="center">
          <Text size="caption" dimColor>
            {label}
          </Text>
          <Box width={6} height={e.surface === 'terminal' ? 1 : 0.3} backgroundColor="promptBorder">
            <Box width={`${Math.min(percent, 100)}%`} height="100%" backgroundColor={color} />
          </Box>
          <Text size="caption" tabular>
            {percent}%
          </Text>
          {limit.resets ? (
            <Text size="caption" dimColor>
              ({limit.resets})
            </Text>
          ) : null}
        </Box>
      )
    }

    return (
      <Box gap={2} flexWrap="wrap" alignItems="center">
        {meter('Sesión (5 h)', fiveHour)}
        {meter('Semana', week)}
        {fable ? meter('Fable', fable) : null}
      </Box>
    )
  })
}
