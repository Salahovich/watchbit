import type { Past } from '../backend/types'
import { ticksOf } from './chart'

/** The point that a time belongs to. The points are in order, but not with the same time between them. */
export function indexAt(points: Past[], at: number): number {
  let [low, high] = [0, points.length - 1]
  while (low < high) {
    const middle = Math.ceil((low + high) / 2)
    if (points[middle]!.at <= at) low = middle
    else high = middle - 1
  }
  return low
}

/** Where a time is, from 0 to 1. */
export function placeAt(points: Past[], at: number): number {
  const i = indexAt(points, at)
  const [here, next] = [points[i], points[i + 1]]
  const part = here && next ? Math.min(1, Math.max(0, (at - here.at) / (next.at - here.at))) : 0
  return (i + part) / Math.max(1, points.length - 1)
}

export interface Mark {
  at: number
  /** From 0 to 1. */
  place: number
  /** It is on another day than the one before. */
  day: boolean
}

/** The times to write below a chart, with some room between them. Where it goes on after a break comes first. */
export function marksOf(points: Past[], step: number, room: number): Mark[] {
  const [first, last] = [points[0], points.at(-1)]
  if (!first || !last) return []
  const begins = points.filter((point, i) => point.known && i > 0 && !points[i - 1]!.known).map(({ at }) => at)
  const round = ticksOf(first.at, last.at + step, points.filter(({ known }) => known).length * step).filter((at) => points[indexAt(points, at)]!.known)
  const chosen: { at: number; place: number }[] = []
  // The first one begins at the edge, so all of it is on one side.
  for (const at of [first.at, ...begins, ...round]) {
    const place = placeAt(points, at)
    if (place <= 1 - room / 2 && chosen.every((one) => Math.abs(one.place - place) >= (one.place === 0 ? room * 1.5 : room))) chosen.push({ at, place })
  }
  chosen.sort((a, b) => a.at - b.at)
  const dayOf = (at: number): string => new Date(at * 1000).toDateString()
  return chosen.map((one, i) => ({ ...one, day: dayOf(one.at) !== (i ? dayOf(chosen[i - 1]!.at) : new Date().toDateString()) }))
}
