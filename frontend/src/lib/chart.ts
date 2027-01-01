/** A place in a chart, both from 0 to 1, or nothing where there is a gap. */
export type Place = [x: number, y: number] | undefined

/** Draws a line through the places, and begins again after a gap. */
export function linePath(places: Place[], width: number, height: number): string {
  let path = ''
  let on = false
  places.forEach((place, i) => {
    if (!place) {
      on = false
      return
    }
    const [x, y] = [place[0] * width, (1 - place[1]) * height]
    // One alone would not be seen, so it becomes a short line.
    const alone = !on && !places[i + 1]
    path += `${on ? 'L' : 'M'}${x.toFixed(1)} ${y.toFixed(1)}${alone ? `h1` : ''}`
    on = true
  })
  return path
}

/** The same line, filled down to the ground. */
export function areaPath(places: Place[], width: number, height: number): string {
  let path = ''
  let start = 0
  const close = (end: number): void => {
    const run = places.slice(start, end) as [number, number][]
    if (run.length > 1)
      path += `${linePath(run, width, height)}L${(run.at(-1)![0] * width).toFixed(1)} ${height}L${(run[0]![0] * width).toFixed(1)} ${height}Z`
  }
  places.forEach((place, i) => {
    if (place) return
    close(i)
    start = i + 1
  })
  close(places.length)
  return path
}

/** The next round number at or above a value: 1, 2 or 5 with zeros, in steps of 1024 for bytes. */
export function roundUp(value: number, bytes = false): number {
  if (value <= 0) return 1
  const unit = bytes ? 1024 ** Math.max(0, Math.floor(Math.log(value) / Math.log(1024))) : 1
  const rest = value / unit
  const ten = 10 ** Math.floor(Math.log10(rest))
  const step = [1, 2, 5, 10].find((one) => one * ten >= rest - 1e-9)!
  // After 500 MB comes 1 GB.
  return (bytes && step * ten > 500 ? 1024 : step * ten) * unit
}

/** Whole minutes, hours or days inside of a time, not more than about eight when it is as long as said. Times are in seconds. */
export function ticksOf(from: number, to: number, long = to - from): number[] {
  const step = [60, 120, 300, 600, 1800, 3600, 7200, 10_800, 21_600, 86_400, 172_800, 604_800].find((one) => long / one <= 8) ?? 2_592_000
  const midnight = new Date(from * 1000).setHours(0, 0, 0, 0) / 1000
  const ticks: number[] = []
  for (let at = midnight; at < to; at += step) if (at > from + long * 0.02 && at < to - long * 0.02) ticks.push(at)
  return ticks
}
