import { expect, mock, test } from 'claude-code/testing'

const BAND = {
  plugin: 'uso-plan',
  component: 'AbovePrompt',
  props: {
    hasSurvey: false,
    isCollapsed: false,
    isWorking: false,
    maxRows: 10,
    bodyColumns: 100,
    scroll: { offset: 0, bodyRows: 10 },
    view: {},
  },
} as const

const USAGE = [
  'Current session: 50% used · 3h 35m of 5h · resets Dec 18, 2:10pm (America/Argentina/Buenos_Aires)',
  'Current week (all models): 38% used · day 5 of 7 · resets Dec 21, 9am (America/Argentina/Buenos_Aires)',
  'Current week (Fable): 34% used · resets Dec 21, 9am (America/Argentina/Buenos_Aires)',
].join('\n')

for (const local of [true, false]) {
  test(local ? 'muestra los tres porcentajes' : 'si no es comando local, no vuelve a consultar', async ($, on) => {
    const clock = mock.clock(on)
    mock.env(on, { CLAUDE_CODE_EXECPATH: 'claude.exe', HOME: '/home/x' })
    let runs = 0
    const usage = { startedAt: 0, context: { windowTokens: 200000 }, rateLimits: [], cost: { usd: 1.234 } }
    on('session.usage', () => ({ value: usage }) as never)
    on('session.start', (_, e) => ({ cwd: e.cwd }))
    on('session.measure', (_, e) => ({ changed: e.changed }))
    on('ui.toast', () => ({ value: undefined }) as never)
    on('process.run', () => {
      runs += 1
      const stdout = JSON.stringify({ result: USAGE, ...(local && { local_command: 'usage' }) })
      return { value: { exitCode: 0, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
    })

    await clock.advance(10 * 60_000)
    await $.session.start({ cwd: '/', surface: 'vscode', isInteractive: true })
    await clock.advance(10 * 60_000)
    await $.session.measure({ ...usage, changed: ['cost'] } as never)
    await clock.advance(1)
    expect(runs).toBe(local ? 2 : 1)

    const ui = await $.ui.mount({ ...BAND, surface: 'vscode' })
    expect(await ui.find({ type: 'Text', text: /US\$/ })).toBeUndefined()
    if (local) {
      expect(await ui.find({ type: 'Text', text: /Sesión \(5 h\)/ })).toBeDefined()
      for (const text of [/^50%$/, /^38%$/, /^34%$/]) {
        expect(await ui.find({ type: 'Text', text })).toBeDefined()
      }
    }
    await ui.unmount()
  })
}
