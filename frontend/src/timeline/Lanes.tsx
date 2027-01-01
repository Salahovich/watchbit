import { type KeyboardEvent, useState } from 'react'
import type { Past, View } from '../backend/types'
import { Lane, type LaneLine } from '../charts/Lane'
import { useWidth } from '../charts/useWidth'
import { indexAt, marksOf, placeAt } from '../lib/axis'
import { roundUp } from '../lib/chart'
import { formatBytes, formatDay, formatHeat, formatLong, formatPercent, formatRate, formatTime, roundText } from '../lib/format'
import { comma, t } from '../lib/lang'

interface Props {
  view: View
  memoryAll: number
  chosen?: { from: number; to: number }
  onChoose: (part: { from: number; to: number }) => void
}

/** How much room the name of a time needs, in pixels. */
const ROOM = 110

/** The rows of the timeline, with one time for all of them. A click stays on a moment. */
export function Lanes({ view, memoryAll, chosen, onChoose }: Props) {
  const { points, from, to, step, spikes } = view
  const [frame, width] = useWidth<HTMLDivElement>()
  const [under, setUnder] = useState<number>()
  const last = Math.max(1, points.length - 1)
  const placeOf = (at: number): number => placeAt(points, at) * width
  const middle = chosen && indexAt(points, (chosen.from + chosen.to - 1) / 2)
  const at = under ?? middle
  const fastest = roundUp(Math.max(64 * 1024, ...points.map(({ down, up }) => Math.max(down, up))), true)
  const choose = (i: number): void => {
    const point = points[i]
    if (point?.known) onChoose({ from: point.at, to: point.at + step })
  }
  const keyDown = (event: KeyboardEvent): void => {
    const way = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
    if (!way) return
    event.preventDefault()
    const next = (middle ?? last) + way
    // Over a break in one step.
    choose(points[next]?.known === false ? next + way : next)
  }
  // Only what a sensor has told in this time has a line.
  const heats: LaneLine[] = [
    { name: t('processor'), of: ({ cpuHeat }: Past) => cpuHeat || undefined },
    { name: t('graphics card'), of: ({ gpuHeat }: Past) => gpuHeat || undefined },
  ].filter(({ of }) => points.some(of))
  const same = { points, width, height: 54, at }
  return (
    <div
      ref={frame}
      className="lanes"
      tabIndex={0}
      role="slider"
      aria-label={t('Moment')}
      aria-valuemin={from}
      aria-valuemax={to}
      aria-valuenow={chosen?.from ?? to}
      aria-valuetext={at === undefined ? undefined : formatTime(points[at]!.at * 1000)}
      onKeyDown={keyDown}
      onPointerMove={(event) => {
        const { left } = event.currentTarget.getBoundingClientRect()
        const i = Math.min(last, Math.max(0, Math.round(((event.clientX - left) / width) * last)))
        setUnder(i)
        if (event.buttons === 1) choose(i)
      }}
      onPointerDown={() => under !== undefined && choose(under)}
      onPointerLeave={() => setUnder(undefined)}
    >
      {points.map((point, i) =>
        point.known || !points[i + 1] ? null : (
          <i key={point.at} className="lane-break" title={t('Watchbit did not run for {0}', formatLong(points[i + 1]!.at - point.at))} style={{ left: (Math.max(0, i - 1) / last) * width, width: ((i + 1 - Math.max(0, i - 1)) / last) * width }} />
        ),
      )}
      {spikes.map((spike) => (
        <i key={`${spike.kind}${spike.from}`} className="lane-spike" style={{ left: placeOf(spike.from), width: Math.max(3, placeOf(spike.to) - placeOf(spike.from)) }} />
      ))}
      <Lane
        {...same} name={t('Processor')} top={100} topName="100%" format={formatPercent}
        lines={[{ of: ({ peak }) => peak, faint: true }, { of: ({ cpu }) => cpu }]}
      />
      <Lane {...same} name={t('Memory')} top={memoryAll || 1} topName={formatBytes(memoryAll)} format={formatBytes} lines={[{ of: ({ memory }) => memory }]} />
      <Lane {...same} name={t('GPU')} top={100} topName="100%" format={formatPercent} lines={[{ of: ({ gpu }) => gpu }]} />
      {heats.length > 0 && <Lane {...same} name={t('Temperature')} top={100} topName={formatHeat(100)} format={formatHeat} lines={heats} />}
      <Lane {...same} name={t('Disk')} top={100} topName="100%" format={formatPercent} lines={[{ of: ({ disk }) => disk }]} />
      <Lane
        {...same} name={t('Network')} top={fastest} topName={roundText(formatRate(fastest))} format={formatRate}
        lines={[{ name: t('down'), of: ({ down }) => down }, { name: t('up'), of: ({ up }) => up }]}
      />
      {middle !== undefined && <i className="cross cross-chosen" style={{ left: (middle / last) * width }} />}
      {under !== undefined && <i className="cross" style={{ left: (under / last) * width }} />}
      <div className="lane-times" aria-hidden>
        {marksOf(points, step, ROOM / (width || 1)).map(({ at: time, place, day }) => (
          <span key={time} data-first={place === 0 || undefined} style={{ left: place * width }}>
            {day && formatDay(time * 1000) + comma}
            {formatTime(time * 1000)}
          </span>
        ))}
      </div>
    </div>
  )
}
