import { rtl, say, sayName } from '../lib/lang'
import { NeedsPermission } from './permission'
import type { AppState, Backend, Live } from './types'

const named = <Thing extends { name: string }>(thing: Thing): Thing => ({ ...thing, name: sayName(thing.name) })
const live = (now: Live): Live => ({ ...now, apps: now.apps.map(named) })
const state = (now: AppState): AppState => ({
  ...now, live: live(now.live), alerts: now.alerts.map((alert) => ({ ...alert, title: say(alert.title), detail: say(alert.detail) })),
})

const fail = (reason: unknown): never => {
  const text = say((reason as Error).message)
  throw reason instanceof NeedsPermission ? new NeedsPermission(text) : new Error(text)
}

/** What fails says so in the language of the page. */
function failing(backend: Backend): Backend {
  const calls = Object.entries(backend).map(([name, call]: [string, (...values: unknown[]) => unknown]) => {
    const wrapped = (...values: unknown[]): unknown => {
      const answer = call(...values)
      return answer instanceof Promise ? answer.catch(fail) : answer
    }
    return [name, wrapped] as const
  })
  return Object.fromEntries(calls) as unknown as Backend
}

/** The engine speaks English. This is the one place where its texts get the language of the page. */
export function inWords(english: Backend): Backend {
  if (!rtl) return english
  const backend = failing(english)
  return {
    ...backend,
    state: async () => state(await backend.state()),
    onState: (listener) => backend.onState((now) => listener(state(now))),
    onLive: (listener) => backend.onLive((now) => listener(live(now))),
    details: async (app) => {
      const details = await backend.details(app)
      return { ...details, known: say(details.known) }
    },
    timeline: async (...values) => {
      const view = await backend.timeline(...values)
      return { ...view, spikes: view.spikes.map((spike) => ({ ...spike, app: named(spike.app) })) }
    },
    moment: async (...values) => (await backend.moment(...values)).map(named),
    networkApps: async (span) => (await backend.networkApps(span)).map(named),
    advanced: async () => {
      const advanced = await backend.advanced()
      return { ...advanced, sensors: { ...advanced.sensors, problem: say(advanced.sensors.problem) } }
    },
  }
}
