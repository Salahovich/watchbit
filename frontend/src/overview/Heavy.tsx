import type { AppState } from '../backend/types'
import { t } from '../lib/lang'
import { SQUEEZED, weightOf } from '../lib/live'
import { wholeOf } from '../lib/load'
import type { Metric } from '../lib/page'
import { AppIcon } from '../ui/AppIcon'
import { Cell } from '../ui/Cell'
import { METRIC_KEYS, METRICS } from '../ui/metrics'
import { useSteady } from '../ui/useSteady'

const COUNT = 6

/** The few apps that matter now, each with the reason. */
export function Heavy({ state: { live, self, machine }, onApps }: { state: AppState; onApps: (by: Metric, app?: string) => void }) {
  const { order, hold } = useSteady(
    live.apps.filter(({ id }) => id !== self && id !== SQUEEZED),
    (a, b) => weightOf(b, live) - weightOf(a, live),
    'weight',
  )
  const whole = wholeOf(live, machine)
  return (
    <section>
      <div className="heavy" role="table" aria-label={t('Uses the most right now')} {...hold}>
        <div className="app-line app-heads" role="row">
          <h2 role="columnheader">{t('Uses the most right now')}</h2>
          {METRIC_KEYS.map((key) => {
            const { name, note } = METRICS[key]
            return (
              <button key={key} role="columnheader" title={note} onClick={() => onApps(key)}>
                {name}
              </button>
            )
          })}
        </div>
        {order.slice(0, COUNT).map((app) => (
          <button key={app.id} className="row app-line" role="row" onClick={() => onApps('cpu', app.id)}>
            <span className="app-name" role="cell">
              <AppIcon id={app.id} size={22} />
              <span title={app.name}>{app.name}</span>
              {app.processes > 1 && <small>{app.processes}</small>}
            </span>
            {METRIC_KEYS.map((metric) => (
              <Cell key={metric} metric={metric} load={app} whole={whole} />
            ))}
          </button>
        ))}
      </div>
    </section>
  )
}
