import type { Past } from '../backend/types'
import { areaPath, linePath, type Place } from '../lib/chart'

export interface LaneLine {
  name?: string
  /** Nothing for a place where it is not known. */
  of: (point: Past) => number | undefined
  /** Only a faint line behind, such as the highest value. */
  faint?: boolean
}

interface Props {
  name: string
  points: Past[]
  lines: LaneLine[]
  top: number
  /** What the top stands for. */
  topName: string
  format: (value: number) => string
  width: number
  height: number
  /** The point under the pointer, or the one that was chosen. */
  at?: number
}

/** One row of the timeline. All of them have the same time below each other. */
export function Lane({ name, points, lines, top, topName, format, width, height, at }: Props) {
  const last = Math.max(1, points.length - 1)
  // A faint line has the colour of the first one, and does not take one of its own.
  const series = (i: number): number => Math.max(1, lines.slice(0, i + 1).filter(({ faint }) => !faint).length)
  const valueOf = (value?: number): string => (value === undefined ? '–' : format(value))
  const point = at === undefined ? undefined : points[at]
  return (
    <div className="lane">
      <header>
        <h3>{name}</h3>
        {point?.known ? (
          <p>
            {lines.map(({ name: line, of, faint }, i) =>
              faint ? null : (
                <span key={i} data-series={series(i)}>
                  {line && <i />}
                  <strong>{valueOf(of(point))}</strong> {line}
                </span>
              ),
            )}
          </p>
        ) : (
          <p>{topName}</p>
        )}
      </header>
      <svg width={width} height={height} aria-hidden>
        <line className="lane-ground" x1={0} x2={width} y1={height - 0.5} y2={height - 0.5} />
        {lines.map(({ of, faint }, i) => {
          const places: Place[] = points.map((one, k) => {
            const value = one.known ? of(one) : undefined
            return value === undefined ? undefined : [k / last, Math.min(1, value / top)]
          })
          return (
            <g key={i} data-series={series(i)} data-faint={faint || undefined}>
              {!faint && i === lines.findIndex((line) => !line.faint) && <path className="trend-area" d={areaPath(places, width, height)} />}
              <path className="trend-line" d={linePath(places, width, height - 1)} />
            </g>
          )
        })}
      </svg>
    </div>
  )
}
