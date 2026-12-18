export type Limit = { percent: number; resets?: string }
export type Plan = { fiveHour?: Limit; week?: Limit; fable?: Limit }

declare module 'claude-code' {
  interface PluginState {
    'uso-plan': { plan: Plan }
  }
}
