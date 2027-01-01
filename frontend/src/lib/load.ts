import type { App, Live, Load, Machine, Point } from '../backend/types'
import { formatBytes, formatPercent, formatRate } from './format'
import { isolate } from './lang'
import type { Metric } from './page'

/** How much there is of everything. */
export interface Whole {
  memory: number
  gpuMemory: number
  link: number
  /** How busy the disk is, in percent, and all that the apps read and write meanwhile. */
  disk: number
  moved: number
}

export const wholeOf = ({ memoryAll, link, now, apps }: Live, { graphicsMemory }: Machine): Whole => ({
  memory: memoryAll, gpuMemory: graphicsMemory, link, disk: now.disk, moved: apps.reduce((sum, { disk }) => sum + disk, 0),
})

/** A value of Load as a part of what this computer has, in percent. The disk time is shared by who moves how much. */
export function partOf(key: keyof Load, value: number, whole: Whole): number {
  const of = (all: number): number => (all > 0 ? Math.min(100, (100 * value) / all) : 0)
  switch (key) {
    case 'cpu': case 'gpu': return value
    case 'memory': return of(whole.memory)
    case 'gpuMemory': return of(whole.gpuMemory)
    case 'disk': case 'read': case 'wrote': return (of(whole.moved) * whole.disk) / 100
    default: return of(whole.link)
  }
}

/** A value as text. The processor and the graphics card only have percent. */
export function textOf(key: keyof Load, value: number, whole: Whole, percent: boolean): string {
  if (percent || key === 'cpu' || key === 'gpu') return formatPercent(partOf(key, value, whole))
  if (key !== 'memory' && key !== 'gpuMemory') return formatRate(value)
  return value > 0 ? formatBytes(value) : isolate('0 MB')
}

export type Level = 'none' | 'low' | 'mid' | 'high'

const KB = 1024
const MB = 1024 ** 2
/** From where on a value is worth showing, is a lot, and is very much. Rates are in bytes, the others in percent. */
const ONE: Record<Metric, [number, number, number]> = {
  cpu: [0.05, 10, 30], memory: [0.02, 5, 15], gpu: [0.05, 15, 50], gpuMemory: [0.02, 10, 30], disk: [KB, 5 * MB, 50 * MB], network: [KB, 300 * KB, 3 * MB],
}
/** The same for many apps together. */
const MANY: Record<Metric, [number, number, number]> = {
  cpu: [0.05, 40, 75], memory: [0.02, 60, 85], gpu: [0.05, 50, 85], gpuMemory: [0.02, 60, 85], disk: [KB, 20 * MB, 100 * MB], network: [KB, MB, 5 * MB],
}

/** How much a value is: a colour for the eye. It does not depend on how the value is written. */
export function levelOf(key: Metric, value: number, whole: Whole, many = false): Level {
  const amount = key === 'disk' || key === 'network' ? value : partOf(key, value, whole)
  const [some, mid, high] = (many ? MANY : ONE)[key]
  return amount >= high ? 'high' : amount >= mid ? 'mid' : amount >= some ? 'low' : 'none'
}

/** All apps together. They share the graphics card and the network, so they cannot use more than is used of it. */
export function sumOf(apps: App[], { gpu, down, up }: Point): Load {
  const sum: Load = { cpu: 0, memory: 0, gpu: 0, gpuMemory: 0, disk: 0, read: 0, wrote: 0, network: 0, down: 0, up: 0 }
  for (const app of apps) for (const key of Object.keys(sum) as (keyof Load)[]) sum[key] += app[key]
  const part = { cpu: Math.min(100, sum.cpu), gpu: Math.min(gpu, sum.gpu), down: Math.min(down, sum.down), up: Math.min(up, sum.up) }
  return { ...sum, ...part, network: part.down + part.up }
}
