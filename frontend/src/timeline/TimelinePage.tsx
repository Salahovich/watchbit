import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import type { AppState, Spike } from '../backend/types'
import { formatDay, formatTime } from '../lib/format'
import { comma, t } from '../lib/lang'
import { Nothing } from '../ui/Nothing'
import { Segments } from '../ui/Setting'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { usePulse } from '../ui/usePulse'
import { Lanes } from './Lanes'
import { Moment } from './Moment'
import { Spikes } from './Spikes'

const SPANS = { '3600': t('1 hour'), '21600': t('6 hours'), '86400': t('24 hours'), '604800': t('7 days') }
const POINTS = 240

/** Goes back to any time, and tells what the computer was busy with. */
export function TimelinePage({ state }: { state: AppState }) {
  const [span, setSpan] = useState<keyof typeof SPANS>('3600')
  /** The end of what is shown, in seconds, or nothing for now. */
  const [end, setEnd] = useState<number>()
  const [chosen, setChosen] = useState<{ from: number; to: number }>()
  const pulse = usePulse(10, end === undefined)
  const long = Number(span)
  const { answer: view } = useAsk(() => {
    const to = end ?? Math.ceil(Date.now() / 1000)
    return backend.timeline(to - long, to, POINTS)
  }, `${span} ${end} ${pulse}`)
  const move = (way: number): void => {
    const next = (end ?? Date.now() / 1000) + way * long
    setChosen(undefined)
    setEnd(next >= Date.now() / 1000 ? undefined : Math.round(next))
  }
  const known = view?.points.some((point) => point.known)
  const last = view?.points.findLast((point) => point.known)
  const moment = chosen ?? (view && last && { from: last.at, to: last.at + view.step })
  const pick = ({ from, to }: Spike): void => setChosen({ from, to })
  return (
    <>
      <Titlebar title={t('Timeline')} />
      <div className="scroll">
        <div className="page">
          <div className="tools">
            <Segments
              label={t('How much')}
              options={SPANS}
              value={span}
              onChange={(next) => {
                setSpan(next)
                setChosen(undefined)
              }}
            />
            <span className="tools-times">
              <button className="icon-button" aria-label={t('Earlier')} title={t('Earlier')} onClick={() => move(-1)}>
                <ChevronLeft size={17} />
              </button>
              <button className="icon-button" aria-label={t('Later')} title={t('Later')} disabled={end === undefined} onClick={() => move(1)}>
                <ChevronRight size={17} />
              </button>
            </span>
            {end !== undefined && (
              <button className="text-button" onClick={() => move(Infinity)}>
                {t('Back to now')}
              </button>
            )}
            {view && (
              <span className="tools-end">
                {formatDay(view.from * 1000) + comma + formatTime(view.from * 1000)} – {formatDay(view.to * 1000) !== formatDay(view.from * 1000) && formatDay(view.to * 1000) + comma}
                {formatTime(view.to * 1000)}
              </span>
            )}
          </div>
          {view && !known && (
            <Nothing title={t('Nothing was written down')}>
              {end === undefined ? t('The timeline has just begun. The first part of it is here in some seconds.') : t('Watchbit did not run at this time.')}
            </Nothing>
          )}
          {view && known && (
            <>
              <Lanes view={view} memoryAll={state.live.memoryAll} chosen={moment} onChoose={setChosen} />
              <div className="timeline-below">
                {moment && <Moment {...moment} />}
                <Spikes spikes={view.spikes} chosen={chosen} onChoose={pick} />
              </div>
            </>
          )}
        </div>
      </div>
    </>
  )
}
