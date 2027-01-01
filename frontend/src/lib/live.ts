import type { App, AppState, Live, Load, Point } from '../backend/types'
import type { Sort } from './page'

/** How many points the small charts show, which is as many seconds. */
export const TRAIL = 90

/** Numbers that jump every second cannot be read, so each one is mixed with the one before. */
const SOFT = 0.45

/** Where Windows keeps memory of others. It is never the one to blame. */
export const SQUEEZED = 'memcompression'

const JUMPY: (keyof Load)[] = ['cpu', 'gpu', 'disk', 'read', 'wrote', 'network', 'down', 'up']

const mix = (now: number, before: number): number => before + (now - before) * SOFT

/** Adds a new look to the state. Memory does not jump, so it stays exact. */
export function advance(state: AppState, live: Live): AppState {
  const before = new Map(state.live.apps.map((app) => [app.id, app]))
  const apps = live.apps.map((app) => {
    const old = before.get(app.id)
    if (!old) return app
    const soft = { ...app }
    for (const key of JUMPY) soft[key] = mix(app[key], old[key])
    return soft
  })
  return { ...state, live: { ...live, apps }, points: [...state.points, live.now].slice(-TRAIL) }
}

/** The average of the last points. */
export function lately(points: Point[], of: (point: Point) => number, count = 8): number {
  const last = points.slice(-count)
  return last.length ? last.reduce((sum, point) => sum + of(point), 0) / last.length : 0
}

/** Equal apps always have the same order, so they do not jump. */
export const bySort =
  ({ by, up }: Sort) =>
  (a: App, b: App): number => {
    const names = a.name.localeCompare(b.name)
    if (by === 'name') return up ? names : -names
    return (up ? a[by] - b[by] : b[by] - a[by]) || b.memory - a.memory || names
  }

/** A second click on a column turns it around. Names begin with A, and numbers with the biggest. */
export const turned = (sort: Sort, by: Sort['by']): Sort => ({ by, up: by === sort.by ? !sort.up : by === 'name' })

/**
 * How much an app matters now, from any side. A share of the memory counts like the same share of
 * the processor. What it reads and writes only matters as far as the disk is really busy.
 */
export const weightOf = (app: App, { memoryAll, now }: Live): number =>
  Math.max(app.cpu * 1.5, app.gpu * 0.8, (100 * app.memory) / (memoryAll || 1), (Math.min(60, app.disk / 2e6) * now.disk) / 100)
