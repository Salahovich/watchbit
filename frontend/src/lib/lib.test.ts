import { describe, expect, it } from 'vitest'
import type { App, AppState, Live, Past, Point } from '../backend/types'
import { indexAt, marksOf, placeAt } from './axis'
import { areaPath, linePath, roundUp, ticksOf } from './chart'
import { formatBytes, formatLong, formatPercent, formatRate } from './format'
import { advance, bySort, TRAIL, turned } from './live'
import { levelOf, partOf, sumOf, textOf, type Whole } from './load'
import { verdictOf } from './verdict'

const app = (id: string, more: Partial<App> = {}): App => ({
  id, name: id, kind: 'app', processes: 1, cpu: 0, memory: 0, gpu: 0, gpuMemory: 0, disk: 0, read: 0, wrote: 0, network: 0, down: 0, up: 0, calm: false, stays: false, ...more,
})
const point = (more: Partial<Point> = {}): Point => ({ at: 0, cpu: 0, memory: 0, gpu: 0, disk: 0, read: 0, wrote: 0, down: 0, up: 0, ...more })
const look = (now: Partial<Point>, ...apps: App[]): Pick<AppState, 'live' | 'points'> => ({
  live: { now: point(now), memoryAll: 100, gpuMemory: 0, link: 1000, disks: [], apps, processes: 1, heats: { cpu: 0, gpu: 0, disk: 0 }, free: 0, system: '', game: '', ping: 0, router: 0 }, points: Array.from({ length: 10 }, () => point(now)),
})

describe('verdict', () => {
  it('names who has caused it', () => {
    expect(verdictOf(look({ cpu: 90 }, app('a', { cpu: 60 }), app('b', { cpu: 5 }))).title).toBe('The processor is busy with a')
    expect(verdictOf(look({ cpu: 90 }, app('a', { cpu: 12 }), app('b', { cpu: 11 }))).title).toBe('The processor is busy with many apps')
    expect(verdictOf(look({ memory: 95 }, app('memcompression', { memory: 60 }), app('a', { memory: 9 }))).app?.id).toBe('a')
    expect(verdictOf(look({ disk: 95 }, app('a'), app('b', { disk: 9e6 }))).app?.id).toBe('b')
  })
  it('says the worst first', () => {
    expect(verdictOf(look({ cpu: 99, memory: 95 }, app('a', { memory: 50 }))).metric).toBe('memory')
  })
  it('does not worry about a short jump', () => {
    const calm = look({ cpu: 5 }, app('a', { cpu: 2 }))
    calm.points[9] = point({ cpu: 100 })
    expect(verdictOf(calm).mood).toBe('calm')
    expect(verdictOf({ ...look({}), points: [] }).mood).toBe('calm')
  })
})

describe('live', () => {
  it('softens what jumps, and keeps memory exact', () => {
    const state = { ...look({}, app('a', { cpu: 0, memory: 1 })) } as AppState
    const live: Live = { ...state.live, apps: [app('a', { cpu: 100, memory: 9 }), app('new', { cpu: 100 })] }
    const next = advance(state, live)
    expect(next.live.apps.map(({ cpu, memory }) => [Math.round(cpu), memory])).toEqual([[45, 9], [100, 0]])
    let long = state
    for (let i = 0; i < 200; i++) long = advance(long, live)
    expect(long.points).toHaveLength(TRAIL)
  })
  it('sorts the same way for equal apps', () => {
    expect([app('b'), app('a'), app('c', { cpu: 1 })].sort(bySort({ by: 'cpu', up: false })).map(({ id }) => id)).toEqual(['c', 'a', 'b'])
  })
})

describe('sort', () => {
  it('turns around with a second click', () => {
    const cpu = turned({ by: 'name', up: true }, 'cpu')
    expect([cpu, turned(cpu, 'cpu'), turned(cpu, 'name')]).toEqual([{ by: 'cpu', up: false }, { by: 'cpu', up: true }, { by: 'name', up: true }])
    const ids = (sort: Parameters<typeof bySort>[0]): string => [app('b', { cpu: 2 }), app('a', { cpu: 3 }), app('c')].sort(bySort(sort)).map(({ id }) => id).join('')
    expect([ids({ by: 'cpu', up: true }), ids({ by: 'cpu', up: false }), ids({ by: 'name', up: true }), ids({ by: 'name', up: false })]).toEqual(['cba', 'abc', 'abc', 'cba'])
  })
})

describe('load', () => {
  const whole: Whole = { memory: 16 * 1024 ** 3, gpuMemory: 8 * 1024 ** 3, link: 125e6, disk: 50, moved: 4e6 }
  it('is a part of what the computer has', () => {
    expect([partOf('memory', 4 * 1024 ** 3, whole), partOf('read', 1e6, whole), partOf('down', 12.5e6, whole), partOf('gpuMemory', 1, { ...whole, gpuMemory: 0 })]).toEqual([25, 12.5, 10, 0])
    expect([textOf('memory', 4 * 1024 ** 3, whole, true), textOf('memory', 4 * 1024 ** 3, whole, false), textOf('cpu', 7, whole, false)]).toEqual(['25%', '4.00 GB', '7.0%'])
  })
  it('gets the colour of its amount', () => {
    expect([0, 3, 12, 40].map((cpu) => levelOf('cpu', cpu, whole))).toEqual(['none', 'low', 'mid', 'high'])
    expect([0, 5e4, 1e6, 9e6].map((rate) => levelOf('network', rate, whole))).toEqual(['none', 'low', 'mid', 'high'])
    expect(levelOf('cpu', 40, whole, true)).toBe('mid')
  })
  it('adds up, but not to more than there is', () => {
    const sum = sumOf([app('a', { cpu: 70, gpu: 20, down: 1 }), app('b', { cpu: 60, gpu: 20, down: 2 })], point({ gpu: 30, down: 9 }))
    expect([sum.cpu, sum.gpu, sum.down]).toEqual([100, 30, 3])
  })
})

describe('charts', () => {
  it('leave gaps', () => {
    const places = [[0, 0], [0.5, 1], undefined, [1, 0.5]] as Parameters<typeof linePath>[0]
    expect(linePath(places, 10, 10)).toBe('M0.0 10.0L5.0 0.0M10.0 5.0h1')
    expect(areaPath(places, 10, 10)).toBe('M0.0 10.0L5.0 0.0L5.0 10L0.0 10Z')
    expect(areaPath([], 10, 10)).toBe('')
  })
  it('have round ends', () => {
    expect([0, 0.3, 7, 10, 11, 99].map((value) => roundUp(value))).toEqual([1, 0.5, 10, 10, 20, 100])
    expect([3 * 1024, 700 * 1024 ** 2, 1.5 * 1024 ** 3].map((value) => roundUp(value, true))).toEqual([5 * 1024, 1024 ** 3, 2 * 1024 ** 3])
  })
  it('have few ticks', () => {
    for (const long of [3600, 6 * 3600, 86_400, 7 * 86_400, 30 * 86_400]) {
      const ticks = ticksOf(1_790_000_123, 1_790_000_123 + long)
      expect(ticks.length).toBeGreaterThan(2)
      expect(ticks.length).toBeLessThan(10)
    }
  })
})

describe('axis', () => {
  const past = (at: number, known = true): Past => ({ at, known, cpu: 0, peak: 0, memory: 0, gpu: 0, disk: 0, down: 0, up: 0, cpuHeat: 0, gpuHeat: 0 })
  // Ten minutes, a break of a day, and ten more minutes.
  const points = [...Array.from({ length: 11 }, (_, i) => past(i * 60)), past(660, false), ...Array.from({ length: 11 }, (_, i) => past(86_400 + i * 60))]
  it('finds times on both sides of a break', () => {
    expect([0, 119, 86_400, 86_461, 1e9].map((at) => indexAt(points, at))).toEqual([0, 1, 12, 13, 22])
    expect([placeAt(points, 0), placeAt(points, 300), placeAt(points, 87_000)]).toEqual([0, 5 / 22, 1])
  })
  it('names the beginning and the end of a break, with room between', () => {
    const marks = marksOf(points, 60, 0.15)
    expect(marks[0]?.at).toBe(0)
    expect(marks.some(({ at, day }) => at === 86_400 && day)).toBe(true)
    marks.slice(1).forEach(({ place }, i) => expect(place - marks[i]!.place).toBeGreaterThanOrEqual(0.15))
  })
})

describe('formats', () => {
  it('are short', () => {
    expect([0, 0.04, 3.21, 9.96, 55.5].map(formatPercent)).toEqual(['0%', '0%', '3.2%', '10%', '56%'])
    expect([formatBytes(1536), formatRate(3), formatRate(700), formatRate(2.5 * 1024 ** 2)]).toEqual(['1.50 KB', '0 KB/s', '1 KB/s', '2.5 MB/s'])
    expect([40, 125, 3600, 7500].map(formatLong)).toEqual(['40 s', '2 min', '1 h', '2 h 5 min'])
  })
})
