import type { Plan } from '../backend/types'
import { formatBytes, formatDay, formatPercent } from '../lib/format'
import { t } from '../lib/lang'

/** How much of the internet plan is used, and whether it lasts. */
export function PlanCard({ plan, onSettings }: { plan: Plan; onSettings: () => void }) {
  if (!plan.limit)
    return (
      <div className="plan plan-none">
        <p>{t('Does your internet have a limit? Watchbit then tells when it runs out.')}</p>
        <button className="button" onClick={onSettings}>
          {t('Set the plan')}
        </button>
      </div>
    )
  const part = plan.used / plan.limit
  const mood = part >= 1 ? 'over' : plan.empty ? 'short' : 'fine'
  return (
    <div className="plan" data-mood={mood}>
      <header>
        <h2>
          {mood === 'over' ? t('The plan is used up') : mood === 'short' ? t('Runs out on {0}', formatDay(plan.empty)) : t('Lasts until it starts again')}
        </h2>
        <button className="text-button" onClick={onSettings}>
          {t('Change')}
        </button>
      </header>
      <div className="plan-bar" role="img" aria-label={t('{0} used', formatPercent(part * 100))}>
        <i style={{ width: `${Math.min(100, part * 100)}%` }} />
        {plan.end > plan.used && <b style={{ insetInlineStart: `${Math.min(100, part * 100)}%`, width: `${Math.max(0, Math.min(100, (100 * plan.end) / plan.limit) - Math.min(100, part * 100))}%` }} />}
      </div>
      <p>
        <strong>{t('{0} of {1}', formatBytes(plan.used), formatBytes(plan.limit))}</strong>{' '}
        {t('used by this computer. Like this, it will be {0} on {1}. Other devices are not counted.', formatBytes(plan.end), formatDay(plan.to))}
      </p>
    </div>
  )
}
