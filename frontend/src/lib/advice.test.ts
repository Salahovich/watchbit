import { describe, expect, it } from 'vitest'
import type { Advanced } from '../backend/types'
import { adviceOf, formatRunning } from './advice'
import { formatDelay, formatHeat } from './format'
import { delayText, heatLevel, heatText } from './heat'

const GB = 1024 ** 3
const DAY = 86_400_000
const now = 2_000 * DAY

const good: Advanced = {
  memory: { kind: 'DDR4', count: 2, slots: 4, speed: 3600, rated: 3600 }, screens: [{ width: 1920, height: 1080, rate: 143, best: 144 }],
  driver: { version: '1', date: now - 30 * DAY }, started: now - 5 * DAY, battery: { there: false, level: 0, charging: false, health: 0, cycles: 0 },
  disks: [{ name: 'SSD', letters: 'C:', spins: false, heat: 40, worn: 5, tells: true, failing: false }],
  volumes: [{ letter: 'C:', name: '', free: 25 * GB, size: 205 * GB, system: true }], sensors: { heat: 'off', frames: true, problem: '' },
}
const ids = (more: Partial<Advanced>): string[] => adviceOf({ ...good, ...more }, now).map(({ id }) => id)

describe('advice', () => {
  it('says nothing about a good computer', () => {
    expect(ids({})).toEqual([])
    // What is not known is no reason to worry.
    expect(ids({ memory: { kind: '', count: 0, slots: 0, speed: 0, rated: 0 }, screens: [], driver: { version: '', date: 0 }, disks: [], volumes: [] })).toEqual([])
  })
  it('finds what could be better', () => {
    expect(ids({ memory: { ...good.memory, speed: 2133 } })).toEqual(['memory'])
    expect(ids({ screens: [good.screens[0]!, { width: 1, height: 1, rate: 60, best: 144 }] })).toEqual(['screen 1'])
    expect(ids({ driver: { version: '', date: now - 400 * DAY }, started: now - 15 * DAY })).toEqual(['driver', 'restart'])
    expect(ids({ battery: { ...good.battery, there: true, health: 50 } })).toEqual(['battery'])
    expect(ids({ volumes: [{ ...good.volumes[0]!, free: 15 * GB }, { ...good.volumes[0]!, letter: 'R:', free: 0, size: GB }] })).toEqual(['room C:'])
  })
  it('puts what can be lost first', () => {
    const list = adviceOf({ ...good, memory: { ...good.memory, speed: 2133 }, disks: [{ ...good.disks[0]!, failing: true }] }, now)
    expect(list.map(({ id, serious }) => [id, serious])).toEqual([['failing SSD', true], ['memory', undefined]])
  })
  it('says how long Windows runs', () => {
    expect([formatRunning(3 * 3_600_000), formatRunning(16.5 * DAY)]).toEqual(['3 h', '16 days'])
  })
})

describe('heat', () => {
  it('knows what is normal for each part', () => {
    expect([0, 53, 82, 96].map((heat) => heatLevel('cpu', heat))).toEqual(['none', 'low', 'mid', 'high'])
    expect([heatLevel('disk', 74), heatLevel('gpu', 74)]).toEqual(['high', 'low'])
    expect(heatText('gpu', 53)).toBe('Normal. It is warm from 80 °C on.')
    expect([0, 53.4].map(formatHeat)).toEqual(['–', '53 °C'])
  })
})

describe('delay', () => {
  it('has words', () => {
    expect([-1, 0, 0.4, 46.6].map(formatDelay)).toEqual(['No answer', '–', '< 1 ms', '47 ms'])
    expect(new Set([-1, 0, 10, 50, 100, 300].map(delayText)).size).toBe(6)
  })
})
