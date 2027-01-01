import { useState } from 'react'
import type { Point } from '../backend/types'
import { areaPath, linePath, type Place } from '../lib/chart'
import { t } from '../lib/lang'
import { TRAIL } from '../lib/live'
import { useWidth } from './useWidth'

export interface Line {
  name?: string
  of: (point: Point) => number
}

interface Props {
  points: Point[]
  lines: Line[]
  /** The value at the top. */
  top: number
  format: (value: number) => string
  height: number
}

/** The last minute and a half of something. The newest value is at the end, where new ones come in. */
export function Trend({ points, lines, top, format, height }: Props) {
  const [frame, width] = useWidth<HTMLDivElement>()
  const [at, setAt] = useState<number>()
  const start = TRAIL - points.length
  const x = (i: number): number => (start + i) / (TRAIL - 1)
  const chosen = at === undefined ? undefined : points[at]
  return (
    <div
      ref={frame}
      className="trend"
      style={{ height }}
      onPointerMove={(event) => {
        const { left } = event.currentTarget.getBoundingClientRect()
        const i = Math.round(((event.clientX - left) / width) * (TRAIL - 1)) - start
        setAt(points[i] ? i : undefined)
      }}
      onPointerLeave={() => setAt(undefined)}
    >
      <svg width={width} height={height} aria-hidden>
        {lines.map(({ of }, i) => {
          const places: Place[] = points.map((point, k) => [x(k), Math.min(1, of(point) / top) * 0.96])
          return (
            <g key={i} data-series={i + 1}>
              {i === 0 && <path className="trend-area" d={areaPath(places, width, height)} />}
              <path className="trend-line" d={linePath(places, width, height - 1)} />
            </g>
          )
        })}
      </svg>
      {chosen && (
        <>
          <i className="cross" style={{ left: x(at!) * width }} />
          <div className="tip" style={{ left: Math.min(Math.max(x(at!) * width, 60), width - 60) }}>
            {lines.map(({ name, of }, i) => (
              <span key={i} data-series={i + 1}>
                {name && <i />}
                <strong>{format(of(chosen))}</strong> {name}
              </span>
            ))}
            <small>{t('{0} s ago', Math.max(0, Math.round((points.at(-1)!.at - chosen.at) / 1000)))}</small>
          </div>
        </>
      )}
    </div>
  )
}
