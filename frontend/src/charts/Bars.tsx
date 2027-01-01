import { useState } from 'react'
import type { Amount } from '../backend/types'
import { roundUp } from '../lib/chart'
import { formatBytes, formatTime, roundText } from '../lib/format'
import { isolate, locale, t } from '../lib/lang'

const nameOf = (at: number, hours: boolean): string =>
  hours ? formatTime(at) : new Date(at).toLocaleDateString(locale, { weekday: 'short', day: 'numeric', month: 'short' })

/** What came in and went out in each hour or day, on top of each other. */
export function Bars({ steps, hours }: { steps: Amount[]; hours: boolean }) {
  const [chosen, setChosen] = useState<number>()
  const top = roundUp(Math.max(...steps.map(({ down, up }) => down + up), 1), true)
  const every = Math.ceil(steps.length / 8)
  const now = Date.now()
  const it = chosen === undefined ? undefined : steps[chosen]
  return (
    <figure className="bars" onPointerLeave={() => setChosen(undefined)}>
      <figcaption>
        <span data-series="1">
          <i /> {t('Downloaded')}
        </span>
        <span data-series="2">
          <i /> {t('Uploaded')}
        </span>
      </figcaption>
      <div className="bars-plot">
        {[1, 0.5].map((part) => (
          <div key={part} className="bars-grid" style={{ bottom: `${part * 100}%` }}>
            <span>{roundText(formatBytes(top * part))}</span>
          </div>
        ))}
        <ol>
          {steps.map(({ at, down, up }, i) => (
            <li
              key={at}
              tabIndex={0}
              aria-label={t('{0}: {1} down, {2} up', nameOf(at, hours), formatBytes(down), formatBytes(up))}
              data-chosen={chosen === i || undefined}
              data-ahead={at > now || undefined}
              onPointerEnter={() => setChosen(i)}
              onFocus={() => setChosen(i)}
              onBlur={() => setChosen(undefined)}
            >
              {up > 0 && <i data-series="2" style={{ height: `${(100 * up) / top}%` }} />}
              {down > 0 && <i data-series="1" style={{ height: `${(100 * down) / top}%` }} />}
            </li>
          ))}
        </ol>
        {it && (
          <div className="tip" style={{ left: `clamp(76px, ${((chosen! + 0.5) / steps.length) * 100}%, calc(100% - 76px))` }}>
            <span data-series="1">
              <i />
              <strong>{formatBytes(it.down)}</strong> {t('down')}
            </span>
            <span data-series="2">
              <i />
              <strong>{formatBytes(it.up)}</strong> {t('up')}
            </span>
            <small>{nameOf(it.at, hours)}</small>
          </div>
        )}
      </div>
      <div className="bars-names" aria-hidden>
        {steps.map(({ at }, i) => (
          <span key={at}>{i % every === 0 && isolate(hours ? new Date(at).toLocaleTimeString(locale, { hour: 'numeric' }) : new Date(at).toLocaleDateString(locale, { day: 'numeric', month: 'short' }))}</span>
        ))}
      </div>
    </figure>
  )
}
